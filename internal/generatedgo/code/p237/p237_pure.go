package p237

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p236"
	"sync/atomic"
	p "unsafe"
)

func Fn796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var J, e, K, s, L, n, j, N, O, f, o, P, t, b, g, q i
	var w, Q, R, x, y, z, k, h, l, S, A, T, C, D, U, c i
	var V, W, X, r, E, Y, Z, F, aa, ab, ac, ad, ae, af, ag, G i
	var ah, d i
	J = m.G0
	e = J - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	s = K + 68
	if l1&384 != 0 {
		goto h
	}
	n = 2
i:
	j = 1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	O = *I(p.Add(a, u(s)))
	f = O
	o = 0
j:
	if N != o {
		goto k
	}
	b = 0
l:
	if b == 0 {
		d = j
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	q = l1 & 2048
	w = *I(p.Add(a, v(u(l0))+12))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 116, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 40, 4)))
	x = R & 8
	if q|x != 0 {
		goto m
	}
	y = *I(p.Add(a, u(w)))
	h = base.B2i32(771 < y) & base.B2i32(y != 65536)
d:
	l = 0
	if g&8 != 0 {
		goto n
	}
	S = *I(p.Add(a, v(u(l0))+36))
	if S == 768 {
		c = l
		goto c
	}
n:
	if i(u(g)>>4)&h != 0 {
		c = l
		goto c
	}
	A = g & 32
	if base.B2i32(A == 0)|i(u(l1&128)>>7)|h != 1 {
		c = l
		goto c
	}
	if A == 0 {
		goto o
	}
	T = *I(p.Add(a, v(u(l0))+60))
	C = 0
	if h|base.B2i32(T == C) == C {
		c = l
		goto c
	}
o:
	D = 0
	U = *I(p.Add(a, v(u(l0))+936))
	c = base.B2i32(g&64 == D) | base.B2i32(U == D)
c:
	if c == 0 {
		d = j
		goto b
	}
	if l1&1792 == 0 {
		goto e
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 1))))
	if V&2 != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2573(m, 522018, 141, 382547)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = 0
	E = 110
	Fn863(m, l0, E, E, r, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = r
b:
	m.G0 = e + 16
	return d
h:
	L = *I(p.Add(a, v(u(l0))+60))
	n = base.B2i32(L != 0)
	goto i
k:
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	if l2 != P {
		goto f
	}
	if n == 2 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	if n == t {
		goto g
	}
	if t != 2 {
		goto f
	}
g:
	b = f
	goto l
f:
	f = f + 36
	o = o + 1
	goto j
m:
	z = i(u(q) >> 11)
	if g&4 == 0 {
		h = z
		goto d
	}
	k = 0
	if base.B2i32(q != k)&base.B2i32(x == k) == k {
		c = k
		goto c
	}
	h = z
	goto d
e:
	if l1&16512 == 0 {
		goto p
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(b))+12)) = Z | 1
p:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if F == 0 {
		d = j
		goto b
	}
	aa = *I(p.Add(a, v(u(l0))+32))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	ac = m.T0[F].(func(*base.Module, i, i, i, i, i, i, i, i, i) i)(m, aa, l2, l1, l3, l4, l5, l6, e+12, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if 0 < ac {
		d = j
		goto b
	}
	Fn2571(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn2573(m, 522018, 162, 382547)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, v(u(e))+12))
	G = 0
	Fn863(m, l0, ag, 110, G, G)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		d = 0
		goto b
	}
a:
	return 0
}
func Fn1244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, D, E, F, n, f, r, h, c, G, H, J, K, w, s i
	var o, g, x, t, q, j, L, e, N, y, O, P, Q, z, A, R i
	var S, k, T, B, U, V, W, C, d i
	l = 0
	if l1 == l {
		d = l
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if b == 0 {
		d = l
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if D == 0 {
		d = l
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = E & -16
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	n = l1
	f = l2
	r = 0
	h = F
c:
	if h == 0 {
		s = n
		o = f
		g = r
		goto d
	}
	if h < f {
		goto e
	}
	c = f
f:
	if c == 0 {
		goto g
	}
	G = *I(p.Add(a, v(u(b))+8))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	base.MemoryCopy(m, n, G+H, c)
g:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, v(u(b))+16)) = J + c
	K = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(b))+12)) = K - c
	w = c + r
	if f <= h {
		d = w
		goto a
	}
	s = n + c
	o = f - c
	g = w
d:
	x = *I(p.Add(a, u(b)))
	if o <= x {
		goto h
	}
	t = s
	q = o
	j = g
i:
	L = *I(p.Add(a, v(u(l0))+44))
	e = Fn1271(m, L, t, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if 0 < e {
		goto j
	}
	y = *I(p.Add(a, v(u(l0))+44))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	*I(p.Add(a, v(u(l0))+32)) = O
	P = *I(p.Add(a, v(u(l0))+28))
	Q = *I(p.Add(a, v(u(y))+28))
	*I(p.Add(a, v(u(l0))+28)) = P | Q&15
	if -1 < e {
		d = j
		goto a
	}
	if 0 < j {
		goto k
	}
	z = e
l:
	return z
a:
	return d
e:
	c = h
	goto f
h:
	R = *I(p.Add(a, v(u(l0))+44))
	S = *I(p.Add(a, v(u(b))+8))
	k = Fn1271(m, R, S, x)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if 0 < k {
		goto m
	}
	B = *I(p.Add(a, v(u(l0))+44))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 32, 4)))
	*I(p.Add(a, v(u(l0))+32)) = U
	V = *I(p.Add(a, v(u(l0))+28))
	W = *I(p.Add(a, v(u(B))+28))
	*I(p.Add(a, v(u(l0))+28)) = V | W&15
	if -1 < k {
		d = g
		goto a
	}
	if 0 < g {
		goto n
	}
	C = k
o:
	d = C
	goto a
j:
	A = e + j
	if q == e {
		d = A
		goto a
	}
	t = t + e
	q = q - e
	j = A
	goto i
b:
	return 0
k:
	z = j
	goto l
m:
	*I(p.Add(a, v(u(b))+12)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 0
	n = s
	f = o
	r = g
	h = k
	goto c
n:
	C = g
	goto o
}
func Fn1627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, e, l, n, o, q, r, s, b, w, d, x, y, z, A, B i
	var C, D, E, h, F, G, j, H, J, t, k, K, L, N, O, c i
	var P, f i
	g = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	o = *I(p.Add(a, v(u(e))+12))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 68, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if l == 0 {
		f = g
		goto c
	}
	if n == 0 {
		f = g
		goto c
	}
	b = Fn3798(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b == 0 {
		f = g
		goto c
	}
	d = 0
	x = Fn3806(m, b, 253066, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		c = d
		goto b
	}
	z = Fn3806(m, b, 356819, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		c = d
		goto b
	}
	if o == 0 {
		goto d
	}
	B = Fn3806(m, b, 239128, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		c = d
		goto b
	}
d:
	if 1 <= q {
		goto e
	}
	h = 4
f:
	if r == 0 {
		j = h
		goto g
	}
	F = Fn3806(m, b, 532576, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		c = d
		goto b
	}
	j = h | 2
g:
	if s == 0 {
		t = j
		goto h
	}
	H = Fn3806(m, b, 43428, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 0 {
		c = d
		goto b
	}
	t = j | 1
h:
	k = Fn3811(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if k == 0 {
		c = d
		goto b
	}
	L = m.T0[l2].(func(*base.Module, i, i, i) i)(m, l1, t, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn3882(m, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = L
b:
	Fn3799(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = c
c:
	return f
a:
	return 0
e:
	D = Fn3805(m, b, 294488, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		c = d
		goto b
	}
	h = 132
	goto f
}
func Fn5123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, c, e, o, d, q, j, f, r, s, t, b, k, w, x, y i
	var z, A, B, C, D, l, E, F, G, H, J, K, L, g, N, h i
	n = m.G0
	c = n - 16
	m.G0 = c
	e = Fn5124(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	d = 0
g:
	if l2 != 0 {
		goto h
	}
	j = -1
i:
	if j <= d {
		h = e
		goto d
	}
	f = 0
	if l2 == f {
		b = f
		goto b
	}
	if d < 0 {
		b = f
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if r <= d {
		b = 0
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+d<<2)), 0, 4)))
	b = t
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	w = Fn9471(m, k, 12235)
	a = m.M
	if w != 0 {
		goto j
	}
	x = Fn5301(m, b, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto c
	}
e:
	Fn5125(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = 0
d:
	m.G0 = c + 16
	return h
f:
	Fn2571(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn2573(m, 523431, 65, 792749)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 34, 524301, g, g)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		h = g
		goto d
	}
a:
	return 0
k:
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 523431, 77, 792749)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 34, 106, l, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = G
	*I(p.Add(a, v(u(c))+8)) = 1019130
	*I(p.Add(a, v(u(c))+4)) = F
	*I(p.Add(a, u(c))) = 1019199
	Fn2568(m, 4, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
h:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = q
	goto i
c:
	d = d + 1
	goto g
j:
	z = Fn9471(m, k, 294348)
	a = m.M
	if z != 0 {
		goto k
	}
	A = Fn5302(m, b, e+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto e
	}
	goto c
	goto c
}
func Fn5908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, c, Y, l, Z, x, y, aa, ab, z, A, ac, ad, w, ae, C i
	var af, ag, ah, ai, aj, r, ak, D i
	var al, am, an, ao, E, d, e, F, f, n, g, o, h, q, G, H j
	var K, L, N, k, O, P, s, Q, R, S, T, U, V, W, t, ap j
	var aq, ar, as j
	X = m.G0
	c = X - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 16
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	l = Fn3068(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
	D = 0
d:
	m.G0 = c + 32
	return D
c:
	if u(l3) < 16 {
		goto e
	}
	x = 0
	y = l3 + -16
	aa = Fn3073(m, l, l2, y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		r = x
		goto b
	}
	z = 16
	A = l2 + y
	al = *J(p.Add(a, base.MemoryEA(m, v(u(A+8)), 0, 8)))
	am = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = al ^ am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	ao = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = an ^ ao
	ac = Fn3073(m, l, c+z, z)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		r = x
		goto b
	}
f:
	ah = Fn3074(m, l, l1, c+12, 16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, v(u(c))+12))
	r = base.B2i32(ah != 0) & base.B2i32(aj == 16)
b:
	Fn3067(m, l)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		D = r
		goto d
	}
a:
	return 0
e:
	w = c + 24
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = E
	if l3 == 0 {
		goto g
	}
	base.MemoryCopy(m, c+16, l2, l3)
g:
	ae = 128
	*B(p.Add(a, base.MemoryEA(m, v(u(c+16+l3)), 0, 1))) = b(ae)
	d = *J(p.Add(a, v(u(l0))+8))
	e = 56
	F = d << (uint(e) % 64)
	f = 65280
	n = 40
	g = 16711680
	o = 24
	h = 4278190080
	q = 8
	G = d&g<<(uint(o)%64) | d&h<<(uint(q)%64)
	H = F | d&f<<(uint(n)%64) | G
	K = H | (j(v(d)>>(uint(q)%64))&h | j(v(d)>>(uint(o)%64))&g | (j(v(d)>>(uint(n)%64))&f | j(v(d)>>(uint(e)%64))))
	L = 1
	N = K << (uint(L) % 64)
	k = *J(p.Add(a, u(l0)))
	O = k << (uint(e) % 64)
	P = 63
	s = N ^ O>>(uint(P)%64)&135
	Q = 7
	R = 23
	S = 39
	*J(p.Add(a, v(u(l0))+8)) = s<<(uint(e)%64) | s&f<<(uint(n)%64) | (s&g<<(uint(o)%64) | s&h<<(uint(q)%64)) | (j(v(K)>>(uint(Q)%64))&h | j(v(G)>>(uint(R)%64))&g | (j(v(H)>>(uint(S)%64))&f | j(v(N)>>(uint(e)%64))))
	T = k&g<<(uint(o)%64) | k&h<<(uint(q)%64)
	U = O | k&f<<(uint(n)%64) | T
	V = U | (j(v(k)>>(uint(q)%64))&h | j(v(k)>>(uint(o)%64))&g | (j(v(k)>>(uint(n)%64))&f | j(v(k)>>(uint(e)%64))))
	W = V << (uint(L) % 64)
	t = W | j(v(F)>>(uint(P)%64))
	*J(p.Add(a, u(l0))) = t<<(uint(e)%64) | t&f<<(uint(n)%64) | (t&g<<(uint(o)%64) | t&h<<(uint(q)%64)) | (j(v(V)>>(uint(Q)%64))&h | j(v(T)>>(uint(R)%64))&g | (j(v(U)>>(uint(S)%64))&f | j(v(W)>>(uint(e)%64))))
	ap = *J(p.Add(a, u(w)))
	aq = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, u(w))) = ap ^ aq
	ar = *J(p.Add(a, v(u(c))+16))
	as = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(c))+16)) = ar ^ as
	C = 16
	af = Fn3073(m, l, c+C, C)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto f
	}
	r = 0
	goto b
}
func Fn6842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, c, o, q, r, h, s, t, f, w, d, x, y, j, e, z i
	var A, B, k, l, C, D, E, F, G, H, J, K, g, L, b i
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	switch o {
	case 0:
		goto d
	case 1:
		goto e
	default:
		b = 0
	}
b:
	m.G0 = c + 16
	return b
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if l1 != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = h
	b = 1
	goto b
d:
	q = Fn6843(m, l0, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = q
		goto b
	}
a:
	return 0
f:
	if u(h) <= u(l3) {
		goto g
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 527889, 578, 368752)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 57, 106, f, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = f
	goto b
g:
	d = 0
	x = Fn6843(m, l0, d, c+12, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		b = d
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = Fn3739(m, j, 527889, 583)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == 0 {
		b = d
		goto b
	}
	A = Fn6843(m, l0, e, c+12, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(c))+12))
	if A != 0 {
		goto h
	}
	g = 0
c:
	Fn3742(m, e, k, 527889, 600)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	b = g
	goto b
h:
	l = 0
	C = *I(p.Add(a, v(u(l0))+32))
	D = *I(p.Add(a, v(u(l0))+24))
	E = *I(p.Add(a, v(u(l0))+28))
	F = *I(p.Add(a, v(u(l0))+20))
	G = *I(p.Add(a, u(l0)))
	H = Fn3327(m, l1, C, e, k, D, E, F, G, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 0 {
		g = l
		goto c
	}
	K = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = K
	g = 1
	goto c
}
func Fn7003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32) int32 {
	a := m.M
	var l, n, o, q, r, s, t, w, x, y, z, A, C, D, g, E i
	var F, G, H, J, K, L, N, h, b, j, k, c, O, P, Q, R i
	var d, e, S, T, U, V, W, X, Y, Z, f i
	if l1 == 0 {
		goto f
	}
	l = Fn3780(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto d
	}
b:
	return 0
d:
	r = Fn6995(m, l0, -1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	if l13 == 0 {
		goto g
	}
	t = Fn6989(m, l0, 3, l13, l14)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
g:
	if l11 == 0 {
		goto h
	}
	x = Fn6989(m, l0, 2, l11, l12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
h:
	if l15 == 0 {
		goto i
	}
	z = Fn6990(m, l0, 2, l15)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
i:
	if l9 == 0 {
		goto j
	}
	C = Fn6989(m, l0, 1, l9, l10)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
j:
	if l7 == 0 {
		goto k
	}
	g = 0
	E = Fn6989(m, l0, g, l7, l8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		f = g
		goto e
	}
k:
	if l5 == 0 {
		goto l
	}
	G = Fn6986(m, l0, -1, l5, l6)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
l:
	J = Fn6995(m, l0, -1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	L = Fn6990(m, l0, -1, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	if l16 == 0 {
		goto m
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		c = h
		goto n
	}
	b = 0
	j = *I(p.Add(a, u(l0)))
	if j == b {
		d = b
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if k == 0 {
		d = b
		goto c
	}
	c = k
n:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if O&1 == 0 {
		goto o
	}
	P = *I(p.Add(a, v(u(l0))+16))
	Q = *I(p.Add(a, v(u(l0))+8))
	e = c + P - Q
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l16)), 0, 4))) = e
	if e == 0 {
		goto b
	}
m:
	S = Fn6986(m, l0, -1, l3, l4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn6996(m, l0, -1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn6996(m, l0, -1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		f = 0
		goto e
	}
	Y = Fn3789(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = base.B2i32(Y != 0)
e:
	return f
f:
	o = Fn3784(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	goto d
a:
	return 0
c:
	e = d
	goto p
o:
	R = *I(p.Add(a, v(u(l0))+8))
	d = c + R
	goto c
}
func Fn7546(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, t, w, b, x, c, h, y, z, k, f, A, B, C, l, D i
	var g, E, F, G, H, n, o, K, q, L, r, N, O, d i
	var s j
	_ = B
	e = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 4)))
	if t != 0 {
		d = e
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 356, 4)))
	if w != 0 {
		d = e
		goto c
	}
	b = Fn3750(m, l0, 364, 528320, 637)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b == 0 {
		d = e
		goto c
	}
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = s
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 4))) = c
	*J(p.Add(a, v(u(b))+332)) = s
	h = *I(p.Add(a, v(u(l0))+8))
	if h == c {
		k = c
		goto e
	}
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(32), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < y) == 0 {
		goto b
	}
	z = *I(p.Add(a, v(u(l0))+8))
	k = z
e:
	*I(p.Add(a, v(u(b))+8)) = k
	f = *I(p.Add(a, v(u(l0))+332))
	if f == 0 {
		l = c
		goto f
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if A != 0 {
		goto g
	}
	B = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4))), base.Ui32(i(1))))
g:
	C = *I(p.Add(a, v(u(l0))+332))
	l = C
f:
	*I(p.Add(a, v(u(b))+332)) = l
	D = *I(p.Add(a, v(u(l0))+336))
	if D == 0 {
		goto h
	}
	g = Fn2607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+336)) = g
	if g == 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(l0))+336))
	G = Fn2621(m, g, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
h:
	n = *I(p.Add(a, v(u(l0))+4))
	if n == 0 {
		goto i
	}
	o = Fn3747(m, n, 528320, 659)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = o
	if o == 0 {
		goto b
	}
i:
	q = *I(p.Add(a, v(u(l0))+344))
	if q == 0 {
		goto d
	}
	L = *I(p.Add(a, v(u(l0))+348))
	r = Fn3750(m, q, L, 528320, 662)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+344)) = r
	if r != 0 {
		goto d
	}
b:
	Fn7545(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = 0
c:
	return d
d:
	return b
a:
	return 0
}
func Fn8104(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, d, r, s, e, t, w, x, y, z, A, c i
	var C, f, D, g, E, F, G, H, K, L, N, O, h, P, Q, k i
	var R, S i
	var T, U, V, W j
	_, _ = n, z
	l = m.G0
	b = l - 32
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = -1
	*J(p.Add(a, u(l0))) = 0
	n = Fn8096(m, b+31, l1, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if q != 1 {
		goto b
	}
	d = 8
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+-12)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1+s)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	m.T0[w].(func(*base.Module, i, i, j, i, i))(m, b+d, e, 0, 1, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	V = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(l0))) = V
	W = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = W
	h = 0
d:
	P = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+-12)), 0, 4)))
	k = l1 + Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	Fn8069(m, k, R|h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	y = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	if y != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = b
	z = Fn9042(m, i(T))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = C + -12
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = l1 + D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	*I(p.Add(a, v(u(g))+16)) = E | c
	F = *I(p.Add(a, u(f)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+F)), 20, 1))))
	if G&c == 0 {
		goto e
	}
	Fn9045(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9043(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = c
	goto d
f:
	K = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		{
			m.ExcTag = u(K)
			m.ExcVals[0] = v(U)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8135(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, l, c, n, o, q, r, g, d, e, s, t, w, x, y, z i
	var A, h, k, C, D, E, F, G, H, J, K, L, N, O, P, Q i
	var R, S, T, U i
	var V, W, X j
	_, _, _, _ = n, F, J, T
	f = l1
	l = m.G0
	c = l - 16
	m.G0 = c
	n = Fn8111(m, c+8, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	if q != 1 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(r+-12)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 24, 4)))
	if d == 0 {
		h = g
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if e == s {
		goto f
	}
	*I(p.Add(a, v(u(d))+24)) = e + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(f)
b:
	T = Fn8112(m, c+8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	return l0
c:
	H = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	if H == 0 {
		goto h
	}
	m.ExcPending = 1
a:
	return 0
e:
	E = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	F = Fn8112(m, c+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto c
d:
	k = l0 + h
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	Fn8069(m, k, C|1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	goto b
f:
	t = *I(p.Add(a, u(d)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 52, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, d, f&255)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	if x != -1 {
		goto b
	}
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+-12)), 0, 4)))
	h = A
	goto d
h:
	m.G0 = c
	J = Fn9042(m, i(W))
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+-12)), 0, 4)))
	Fn8073(m, l0+N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto i
	}
	Fn9043(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto g
i:
	P = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		{
			m.ExcTag = u(P)
			m.ExcVals[0] = v(X)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8815(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, d, o, q, r, e, f, K, L, s, t, w, N, O, P, c i
	var Q, R, S, T, U, V, W, x, g, y, z, A, C, k, l, X i
	var D, E, F, G, Y, Z i
	var aa j
	_ = N
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(d+10) <= u(o) {
		s = n
		t = d
		goto c
	}
	q = o << 1
	r = d + 1002
	if u(r) < u(q) {
		goto d
	}
	e = r
e:
	*I(p.Add(a, v(u(l1))+8)) = e
	f = Fn9061(m, n, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = f
	if f == 0 {
		goto b
	}
	L = *I(p.Add(a, v(u(l1))+4))
	s = f
	t = L
c:
	w = s + t
	N = 0
	aa = *J(p.Add(a, base.MemoryEA(m, 0, 1522131, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = aa
	O = i(*H(p.Add(a, base.MemoryEA(m, 0, 1522139, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 2))) = h(O)
	P = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = P + 10
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4)))
	m.T0[R].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if T&192 == 64 {
		goto f
	}
	U = *I(p.Add(a, u(c)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 20, 4)))
	m.T0[V].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
f:
	x = *I(p.Add(a, u(l1)))
	g = *I(p.Add(a, v(u(l1))+4))
	y = g + 1
	z = *I(p.Add(a, v(u(l1))+8))
	if u(y) <= u(z) {
		E = y
		F = x
		G = g
		goto g
	}
	A = z << 1
	C = g + 993
	if u(C) < u(A) {
		goto h
	}
	k = C
i:
	*I(p.Add(a, v(u(l1))+8)) = k
	l = Fn9061(m, x, k)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = l
	if l == 0 {
		goto b
	}
	D = *I(p.Add(a, v(u(l1))+4))
	E = D + 1
	F = l
	G = D
g:
	*I(p.Add(a, v(u(l1))+4)) = E
	Y = 59
	*B(p.Add(a, base.MemoryEA(m, v(u(F+G)), 0, 1))) = b(Y)
	return
b:
	Fn9185(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = q
	goto e
a:
	return
h:
	k = A
	goto i
}
func Fn8817(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, d, o, q, r, e, f, K, L, s, t, w, N, O, P, c i
	var Q, R, S, T, U, V, W, x, g, y, z, A, C, k, l, X i
	var D, E, F, G, Y, Z i
	var aa j
	_ = N
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(d+10) <= u(o) {
		s = n
		t = d
		goto c
	}
	q = o << 1
	r = d + 1002
	if u(r) < u(q) {
		goto d
	}
	e = r
e:
	*I(p.Add(a, v(u(l1))+8)) = e
	f = Fn9061(m, n, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = f
	if f == 0 {
		goto b
	}
	L = *I(p.Add(a, v(u(l1))+4))
	s = f
	t = L
c:
	w = s + t
	N = 0
	aa = *J(p.Add(a, base.MemoryEA(m, 0, 1513764, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = aa
	O = i(*H(p.Add(a, base.MemoryEA(m, 0, 1513772, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 2))) = h(O)
	P = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = P + 10
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4)))
	m.T0[R].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if T&192 == 64 {
		goto f
	}
	U = *I(p.Add(a, u(c)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 20, 4)))
	m.T0[V].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
f:
	x = *I(p.Add(a, u(l1)))
	g = *I(p.Add(a, v(u(l1))+4))
	y = g + 1
	z = *I(p.Add(a, v(u(l1))+8))
	if u(y) <= u(z) {
		E = y
		F = x
		G = g
		goto g
	}
	A = z << 1
	C = g + 993
	if u(C) < u(A) {
		goto h
	}
	k = C
i:
	*I(p.Add(a, v(u(l1))+8)) = k
	l = Fn9061(m, x, k)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = l
	if l == 0 {
		goto b
	}
	D = *I(p.Add(a, v(u(l1))+4))
	E = D + 1
	F = l
	G = D
g:
	*I(p.Add(a, v(u(l1))+4)) = E
	Y = 59
	*B(p.Add(a, base.MemoryEA(m, v(u(F+G)), 0, 1))) = b(Y)
	return
b:
	Fn9185(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = q
	goto e
a:
	return
h:
	k = A
	goto i
}
func Fn8921(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, d, n, o, q, e, f, D, E, r, s, t, F, G, c, K i
	var L, N, O, P, Q, R, w, g, x, y, z, h, k, S, T, A i
	var C, U, V, W i
	var X, Y j
	_ = F
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(d+13) <= u(n) {
		r = l
		s = d
		goto c
	}
	o = n << 1
	q = d + 1005
	if u(q) < u(o) {
		goto d
	}
	e = q
e:
	*I(p.Add(a, v(u(l1))+8)) = e
	f = Fn9061(m, l, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = f
	if f == 0 {
		goto b
	}
	E = *I(p.Add(a, v(u(l1))+4))
	r = f
	s = E
c:
	t = r + s
	F = 0
	X = *J(p.Add(a, base.MemoryEA(m, 0, 747414, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = X
	Y = *J(p.Add(a, base.MemoryEA(m, 0, 747419, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+5)), 0, 8))) = Y
	G = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = G + 13
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	m.T0[L].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if O&192 == 64 {
		goto f
	}
	P = *I(p.Add(a, u(c)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 20, 4)))
	m.T0[Q].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	w = *I(p.Add(a, u(l1)))
	g = *I(p.Add(a, v(u(l1))+4))
	x = *I(p.Add(a, v(u(l1))+8))
	if u(g+1) <= u(x) {
		A = w
		C = g
		goto g
	}
	y = x << 1
	z = g + 993
	if u(z) < u(y) {
		goto h
	}
	h = z
i:
	*I(p.Add(a, v(u(l1))+8)) = h
	k = Fn9061(m, w, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = k
	if k == 0 {
		goto b
	}
	T = *I(p.Add(a, v(u(l1))+4))
	A = k
	C = T
g:
	U = 93
	*B(p.Add(a, base.MemoryEA(m, v(u(A+C)), 0, 1))) = b(U)
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = V + 1
	return
b:
	Fn9185(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = o
	goto e
a:
	return
h:
	h = y
	goto i
}
func Fn8950(m *base.Module, l0 int32) {
	var k u
	a := m.M
	var l, c, f, n, d, o, q, g, r, s, t, w, x, y, z, A i
	var C, h, e, D, E, j, F, G i
	_ = E
	l = m.G0
	c = l - 48
	m.G0 = c
	f = 17641964
	n = i(*B(p.Add(a, base.MemoryEA(m, 17641964, 0, 1))))
	if n&15 != 0 {
		goto b
	}
	d = 0
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if o == d {
		g = d
		goto c
	}
b:
	q = Fn9547(m, f, 0)
	a = m.M
	g = q
c:
	if g != 0 {
		goto d
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	s = 0
	*B(p.Add(a, v(u(l0))+1)) = b(s)
	t = Fn9550(m, 17641964)
	a = m.M
	if t == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 67943
	Fn8984(m, 34987, c+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 67943
	Fn8984(m, 66605, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 67943
	Fn8984(m, 35014, c+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if r&4 == 0 {
		goto h
	}
	y = 17641988
	z = *I(p.Add(a, base.MemoryEA(m, 17641988, 0, 4)))
	if z != 0 {
		goto i
	}
	A = Fn9521(m, y, -1)
	a = m.M
	j = A
j:
	if j != 0 {
		goto g
	}
h:
	m.G0 = c + 48
	return
f:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	C = *I(p.Add(a, base.MemoryEA(m, 17641988, 12, 4)))
	if C == 0 {
		goto k
	}
	h = 17641996
l:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	e = *I(p.Add(a, base.MemoryEA(m, 17641996, 0, 4)))
	D = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(e), base.Ui32(e+1)))
	if e != D {
		goto l
	}
	E = Fn9368(m, h, 2147483647)
	a = m.M
k:
	j = 0
	goto j
}
func Fn9649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, c, n, b, o, q, f, r, h, s, k, e, t, w, x, y i
	var z, A, B, C, g, D, E, d i
	var F, G j
	_ = r
	l = m.G0
	c = l - 32
	m.G0 = c
	if l3 == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if 3 < u(n+-271) {
		goto b
	}
	b = Fn9782(m, c+12, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	r = base.B2i32(f < 0)
	if f < 0 {
		goto e
	}
	h = f
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = h
	s = *I(p.Add(a, u(b)))
	if f < 0 {
		goto g
	}
	k = b
h:
	*I(p.Add(a, v(u(c))+24)) = k
	F = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = F
	e = Fn20468(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto i
	}
	A = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < A {
		goto j
	}
	B = *I(p.Add(a, u(b)))
	C = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, B, C&2147483647)
	a = m.M
j:
	if e != 0 {
		goto k
	}
	g = 0
	if l3 == g {
		d = g
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 8
	d = g
a:
	m.G0 = c + 32
	return d
b:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	d = E
	goto a
c:
	return 0
e:
	h = q
	goto f
g:
	k = s
	goto h
i:
	w = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < x {
		goto l
	}
	y = *I(p.Add(a, u(b)))
	z = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, y, z&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto c
k:
	D = *I(p.Add(a, v(u(l2))+4))
	switch D + -271 {
	case 0:
		goto m
	case 1:
	case 2:
		goto n
	case 3:
		goto o
	default:
		goto b
	}
	d = e + 1208
	goto a
o:
	d = e + 1200
	goto a
n:
	d = e + 1192
	goto a
m:
	d = e + 1184
	goto a
}
func Fn9751(m *base.Module) {
	var d u
	a := m.M
	var ae, c, D, af, E, ag, ah, ai, aj, x, o, ak, F, al, am, G i
	var f, an, ao, ap, aq, ar, H, K, y, q, as, L, at, au, N, h i
	var av, aw, O, P, z, r, ax, Q, ay, az, R, l, aA, aB, T, V i
	var aC, W, X, s, Y, aD, Z, A, e, aE, t, aF, aa, aG, ab, g i
	var aH, C, aI, n, aJ, aK, ac, aL, aM, aN, aO i
	var aP, w, ad, aQ, aR, aS j
	_, _, _, _, _, _, _, _, _, _, _ = ah, ak, as, ax, aC, aF, aJ, aK, aL, aO, aR
	ae = m.G0
	c = ae - 32
	m.G0 = c
	D = 17820884
	af = i(*B(p.Add(a, base.MemoryEA(m, 17820884, 0, 1))))
	if af&15 != 0 {
		goto e
	}
	E = 0
	ag = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, D, i(4), 4))), base.Ui32(E), base.Ui32(i(10))))
	if ag == E {
		goto f
	}
e:
	ah = Fn9547(m, D, 0)
	a = m.M
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 9722616
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20556(m, ai, c+20)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto g
	}
	x = 0
h:
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x<<2, i(18541104), 4)))))
	if o == 0 {
		goto b
	}
	ak = 68
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(68), 4)))))
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(68), 4)))))
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(72), 4)))))
	G = al + am*896
	if u(G) <= u(F) {
		goto b
	}
	f = F
i:
	an = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f+436, i(0), 4)))))
	if an&3 != 2 {
		goto j
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(f+804)), 0, 4)))
	ap = Fn62157(m, 18541648, ao)
	a = m.M
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(f+808)), 0, 4)))
	ar = Fn61787(m, 18542340, aq)
	a = m.M
	Fn61621(m, f, ap, ar)
	a = m.M
j:
	H = f + 896
	if u(H) < u(G) {
		f = H
		goto i
	}
b:
	K = x + 1
	if K != 128 {
		x = K
		goto h
	}
	y = 0
k:
	d++
	if d&4095 == 0 {
		base.SpinRelax()
	}
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y<<2, i(18541796), 4)))))
	if q == 0 {
		goto c
	}
	as = 68
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(68), 4)))))
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(68), 4)))))
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(72), 4)))))
	N = at + au*576
	if u(N) <= u(L) {
		goto c
	}
	h = L
l:
	d++
	if d&8191 == 0 {
		base.SpinRelax()
	}
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h+436, i(0), 4)))))
	if av&3 != 2 {
		goto m
	}
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h+32)), 0, 1))) = b(aw)
	base.MemoryFill(m, h+40, i(0), i(392))
m:
	O = h + 576
	if u(O) < u(N) {
		h = O
		goto l
	}
c:
	P = y + 1
	if P != 128 {
		y = P
		goto k
	}
	z = 0
n:
	d++
	if d&4095 == 0 {
		base.SpinRelax()
	}
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z<<2, i(18542488), 4)))))
	if r == 0 {
		goto d
	}
	ax = 68
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(68), 4)))))
	ay = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(68), 4)))))
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(72), 4)))))
	R = ay + az*768
	if u(R) <= u(Q) {
		goto d
	}
	l = Q
o:
	d++
	if d&8191 == 0 {
		base.SpinRelax()
	}
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l+436, i(0), 4)))))
	if aA&3 != 2 {
		goto p
	}
	aB = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l+32)), 0, 1))) = b(aB)
	base.MemoryFill(m, l+40, i(0), i(392))
p:
	T = l + 768
	if u(T) < u(R) {
		l = T
		goto o
	}
d:
	V = z + 1
	if V != 128 {
		z = V
		goto n
	}
	aC = 0
	W = *I(p.Add(a, base.MemoryEA(m, 0, 17906800, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, 0, 17906804, 4)))
	if u(X) <= u(W) {
		goto q
	}
	s = W
r:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s+8)), 0, 4)))
	if Y == 22 {
		goto s
	}
	if Y != 3 {
		goto t
	}
s:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(s+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = 0
t:
	Z = s + 16
	if u(Z) < u(X) {
		s = Z
		goto r
	}
q:
	A = *I(p.Add(a, k[0]))
	if A == 14775904 {
		goto a
	}
	if A == 0 {
		goto a
	}
	e = A
u:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 19, 1))))
	aF = base.B2i32(t < 0)
	if t < 0 {
		goto v
	}
	aa = t
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = aa
	aG = *I(p.Add(a, v(u(e))+8))
	if t < 0 {
		goto x
	}
	ab = e + 8
y:
	*I(p.Add(a, v(u(c))+24)) = ab
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	aP = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = aP
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if aH != 1 {
		goto z
	}
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 1224, 8))) = w
	*I(p.Add(a, v(u(g))+1216)) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g+1232)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(g+1240)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(g+1248)), 0, 8))) = w
z:
	C = *I(p.Add(a, v(u(e))+4))
	if C == 14775904 {
		goto a
	}
	if C != 0 {
		e = C
		goto u
	}
a:
	aI = m.G0
	n = aI - 16
	m.G0 = n
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = 0
	ad = 1000000000
	aJ = Fn9115(m, 0, ad, n+8)
	a = m.M
	aQ = *J(p.Add(a, v(u(n))+8))
	aR = base.I64_div_u_s(aQ, ad)
	m.G0 = n + 16
	aK = Fn9550(m, 17820884)
	a = m.M
	ac = 17823660
	aL = Fn9546(m, ac)
	a = m.M
	aM = 0
	aN = *I(p.Add(a, k[1]))
	*I(p.Add(a, k[2])) = aN
	aS = Fn9095(m, aM)
	a = m.M
	*U(p.Add(a, k[3])) = u(aS)
	aO = Fn9550(m, ac)
	a = m.M
	m.G0 = c + 32
	return
g:
	return
v:
	aa = aE
	goto w
x:
	ab = aG
	goto y
}
func Fn11538(m *base.Module, l0 int32) int64 {
	a := m.M
	var D, e, E, l, F, G, H, n, J, o, q, K, L, N, O, P i
	var r, Q, R i
	var c, k, d, s, f, t, w, g, x, y, z, A, C, h j
	D = m.G0
	e = D - 16
	m.G0 = e
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 132, 4)))
	c = m.T0[G].(func(*base.Module, i) j)(m, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+116))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(o)
	k = 0
	if o != 0 {
		h = k
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 132, 4)))
	d = m.T0[L].(func(*base.Module, i) j)(m, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(l0))+116))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(r)
	if r != 0 {
		h = k
		goto b
	}
	if c < 1 {
		goto c
	}
	s = 100
	f = base.I64_div_u_s(c, s)
	t = c - f*s
	if v(t+-13) < 18446744073709551604 {
		goto c
	}
	if d < 1 {
		goto c
	}
	w = 100
	g = base.I64_div_u_s(d, w)
	x = d - g*w
	if v(x+-1) < 12 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 358274
	Fn52178(m, 1210, 0, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(R)
	h = k
b:
	m.G0 = e + 16
	return h
a:
	return 0
d:
	if v(c) < 10000 {
		goto e
	}
	y = f
f:
	if v(c) < 7000 {
		goto g
	}
	z = y
h:
	if v(d) < 10000 {
		goto i
	}
	A = g
j:
	if v(d) < 7000 {
		goto k
	}
	C = A
l:
	h = t - x + (z-C)*12
	goto b
e:
	y = f + 1900
	goto f
g:
	z = f + 2000
	goto h
i:
	A = g + 1900
	goto j
k:
	C = g + 2000
	goto l
}
func Fn13244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var L, c, r, s, d, f, t, w, x, N, O, P, y, e, z, Q i
	var A, h, R, S, j, l, T, C, U, V, W, X, Y, Z, aa, D i
	var ab, ac, n, o, g, E, q, ad, F, ae, G, H, af, ag, ah, ai i
	var aj, J, K, ak i
	L = m.G0
	c = L - 32
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 136, 4)))
	s = *I(p.Add(a, v(u(l3))+132))
	if l4 == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 148, 4))) = l1
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 148, 4))) = l1
	if l2 == l1 {
		goto b
	}
	d = l2
g:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 524, 4)))
	t = i(*B(p.Add(a, v(u(d))+488)))
	if t&1 != 0 {
		goto c
	}
	w = 246
	x = 1
	N = t&w | x
	*B(p.Add(a, v(u(d))+488)) = b(N)
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 1))))
	P = O&w | x
	*B(p.Add(a, v(u(f))+56)) = b(P)
	y = *I(p.Add(a, v(u(f))+12))
	if y == 0 {
		goto c
	}
	e = y
h:
	if e == d {
		goto d
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 488, 1))))
	if z&9 != 0 {
		goto d
	}
	Q = z | 8
	*B(p.Add(a, v(u(e))+488)) = b(Q)
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 520, 4)))
	if A != 0 {
		e = A
		goto h
	}
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if h == 0 {
		goto b
	}
	if h != l1 {
		d = h
		goto g
	}
b:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 1168, 4)))
	if S == 0 {
		goto i
	}
	if r != 0 {
		goto j
	}
	j = 9359917
k:
	if s != 0 {
		goto l
	}
	l = 9359917
m:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 524, 4)))
	C = Fn13247(m, T, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	X = m.T0[W].(func(*base.Module, i) i)(m, C)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		D = l1
		goto n
	}
	Z = *I(p.Add(a, v(u(l1))+524))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 4)))
	D = aa
n:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 52, 4)))
	n = 1276
	o = 0
	g = -40
o:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[4]))), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[5]))), 0, 4)))
	if n < q {
		goto e
	}
	if E+q <= n {
		goto e
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	F = 2
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+(n-q)<<(uint(F)%32)+o<<(uint(F)%32))), 0, 4)))
	H = ae
p:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	ah = *I(p.Add(a, v(u(l3))+140))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 372, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 372, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = aj
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = ai
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = ah
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = j
	*I(p.Add(a, u(c))) = l
	if ag != 0 {
		goto q
	}
	J = 9359917
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = J
	if af != 0 {
		goto s
	}
	K = 9359917
t:
	*I(p.Add(a, v(u(c))+4)) = K
	Fn25222(m, l0, 0, 1276, H, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
i:
	m.G0 = c + 32
	return
j:
	j = r
	goto k
l:
	l = s
	goto m
a:
	return
u:
	H = 433701
	goto p
e:
	G = g + 4
	if G != 0 {
		o = E + o
		g = G
		goto o
	}
	goto u
q:
	J = 1409169
	goto r
s:
	K = 1409169
	goto t
}
func Fn13257(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, g, h, j, k, d, l, s, t, w, x, n, y, z, A, B i
	var C, o, q, D, b, E, F, e, G, f, H, J, K, c, L, N i
	var O i
	r = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if g != l0 {
		goto c
	}
	*I(p.Add(a, u(l1))) = 0
c:
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if k == 0 {
		b = h
		goto d
	}
	d = k
	l = j
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 116, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 11 {
		goto f
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 212, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 80, 4)))
	B = m.T0[A].(func(*base.Module, i, i, i) i)(m, n, y, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B != 0 {
		goto a
	}
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if q != 0 {
		d = q
		l = o
		goto e
	}
	D = *I(p.Add(a, v(u(l1))+4))
	b = D
d:
	E = m.G1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+380)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = *I(p.Add(a, v(u(e))+4))
	if u(G-f) < 8 {
		goto g
	}
	*I(p.Add(a, v(u(e))+4)) = f + 8
	c = f
h:
	if c != 0 {
		goto i
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 0
a:
	return 0
b:
	return 0
g:
	H = Fn52150(m, e, 8)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		c = H
		goto h
	}
	m.ExcPending = 0
	m.G0 = r
	Fn8954(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l0
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	*I(p.Add(a, v(u(b))+4)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = c
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = O + 1
	goto a
}
func Fn13891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, q, f, r, c, g, d, s, t, w, x, y, z, A, C i
	var D, E, e, F, G, H, J, K, L, N, O, P, Q, h, R, S i
	var k, T, U, V, W, X, Y, Z, aa, ab, ac, ad, l i
	var ae j
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 188, 4)))
	ae = m.T0[o].(func(*base.Module, i) j)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if base.B2i32(ae&-2305843009213693953 == 0) != 0 {
		return l0
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if f == 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(l1))+4))
	c = r
	g = f << 4
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if l2 == 0 {
		goto e
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 109, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 109, 1))))
	if s != t {
		goto c
	}
	w = *I(p.Add(a, u(d)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 280, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 280, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if y != D {
		goto c
	}
	e = Fn27330(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	G = i(*B(p.Add(a, v(u(l0))+109)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 109, 1))) = b(G)
	return e
a:
	return 0
b:
	return 0
c:
	l = g + -16
	if l != 0 {
		c = c + 16
		g = l
		goto d
	}
	goto b
e:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 280, 4)))
	K = m.T0[J].(func(*base.Module, i) i)(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 280, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if K == P {
		goto f
	}
	h = *I(p.Add(a, u(c)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 280, 4)))
	k = m.T0[S].(func(*base.Module, i) i)(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 280, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 80, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i, i) i)(m, k, W, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto c
	}
f:
	ac = Fn27330(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return ac
}
func Fn14583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var k, l, n, e, o, f, q, d, r, s, t, w, g, x, y i
	var z, A, h, c, C j
	k = l3
	l = l6
	n = l7
	e = 0
	o = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = z
	f = l2 + 8
	A = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = A
	h = 0
	*J(p.Add(a, u(f))) = h
	*J(p.Add(a, u(l2))) = h
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 38, 1))) = b(n)
	*B(p.Add(a, v(u(l0))+37)) = b(l)
	*B(p.Add(a, v(u(l0))+36)) = b(e)
	*I(p.Add(a, v(u(l0))+32)) = e
	*J(p.Add(a, v(u(l0))+24)) = l5
	*B(p.Add(a, v(u(l0))+20)) = b(k)
	q = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, u(l2))) = q
	base.MemoryFill(m, l0+40, i(0), i(34))
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+92)), 0, 1))) = b(d)
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+84)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 8))) = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 1))) = b(d)
	*I(p.Add(a, v(u(l0))+108)) = 80
	*I(p.Add(a, v(u(l0))+104)) = 15060140
	*I(p.Add(a, v(u(l0))+96)) = l0 + 113
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 8))) = c
	*I(p.Add(a, v(u(l0))+100)) = d
	*J(p.Add(a, v(u(l0))+196)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+201)), 0, 8))) = c
	r = Fn14584(m, l0, l4, l8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		t = i(m.ExcTag)
		C = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = o
		w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 1))))
		if w != 1 {
		} else {
			g = 0
			*I(p.Add(a, v(u(l0))+108)) = g
			*B(p.Add(a, v(u(l0))+112)) = b(g)
			x = *I(p.Add(a, v(u(l0))+96))
			Fn9058(m, x)
			a = m.M
			*J(p.Add(a, v(u(l0))+96)) = 0
		}
		y = *I(p.Add(a, v(u(l0))+12))
		if y == 0 {
		} else {
			*I(p.Add(a, v(u(l0))+12)) = 0
		}
		{
			m.ExcTag = u(t)
			m.ExcVals[0] = v(C)
			m.ExcPending = 1
		}
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4))) = r
	return l0
}
func Fn15012(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, d, e, f, h, k, c, y, z, A, B, l, g, n i
	var o, q, C, D, E, F, r, s, G, H, K, L i
	var t, N j
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	d = x + 1
	*I(p.Add(a, v(u(l0))+32)) = d
	e = l0 + l1<<3
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = f
	if f == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = l2 + 4
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4))) = e
	*I(p.Add(a, u(e))) = l2
	h = *I(p.Add(a, v(u(l0))+24))
	if u(d) < u(h) {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if d != h {
		goto e
	}
	if k != 0 {
		goto c
	}
	c = Fn9012(m, 20)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 1065353216
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = t
	z = *I(p.Add(a, v(u(l0))+28))
	Fn15013(m, c, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	r = l0 + 36
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(r))) = c
	if s == 0 {
		goto c
	}
	G = Fn15014(m, s)
	a = m.M
	Fn9018(m, G, 20)
	a = m.M
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l0
	Fn15016(m, l0, 0, b+4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15016(m, l0, 1, b+4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15016(m, l0, 2, b+4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = D
	*I(p.Add(a, v(u(b))+8)) = l2
	*I(p.Add(a, v(u(b))+4)) = l1
	E = Fn15015(m, k, b+12, b+4)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	return
f:
	B = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if l == 0 {
		goto g
	}
	g = l
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9018(m, g, 20)
	a = m.M
	if n != 0 {
		g = n
		goto h
	}
g:
	o = *I(p.Add(a, u(c)))
	q = 0
	*I(p.Add(a, u(c))) = q
	if o == q {
		goto i
	}
	C = *I(p.Add(a, v(u(c))+4))
	Fn9018(m, o, C<<2)
	a = m.M
i:
	Fn9018(m, c, 20)
	a = m.M
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
}
func Fn15068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, f, z, Z, A, aa, ab, ac, B, ad, d, C, g, h, D, c i
	var E, F, G, j, q, ae, b, H, J, af, r, K, L, ag, N, s i
	var t, ah, w, O, P, ai, aj, ak, al, l, Q, R, S, T, n, U i
	var V, o, x, am, e, W, X, an, y i
	_, _ = ae, am
	Y = m.G0
	f = Y - 16
	m.G0 = f
	z = 1
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 17821776, 4)))
	A = Fn15069(m, Z, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	if A == 0 {
		y = z
		goto d
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = ab
	ac = *I(p.Add(a, k[6]))
	B = Fn15069(m, ac, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	if B == 0 {
		y = z
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = d
	C = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17821780, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	D = *I(p.Add(a, u(l2)))
	c = h + D*272
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if E == C {
		l = h
		goto a
	}
	F = c + 4
	G = F
	j = E
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	ae = base.B2i32(u(q) < u(d))
	if u(q) < u(d) {
		goto f
	}
	b = j
g:
	if u(q) < u(d) {
		goto h
	}
	H = 0
i:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(j+H)), 0, 4)))
	if J != 0 {
		G = b
		j = J
		goto e
	}
	if b == F {
		l = h
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if u(d) < u(af) {
		l = h
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = K
	ag = *I(p.Add(a, v(u(g))+8))
	*I(p.Add(a, v(u(g))+8)) = ag + -1
	Fn9018(m, r, 24)
	a = m.M
	N = *I(p.Add(a, v(u(b))+4))
	if N != 0 {
		goto j
	}
	s = b
k:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if s != ah {
		s = t
		goto k
	}
	P = t
l:
	ai = *I(p.Add(a, u(c)))
	if ai != b {
		goto m
	}
	*I(p.Add(a, u(c))) = P
m:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(c))+8)) = aj + -1
	ak = *I(p.Add(a, v(u(c))+4))
	Fn15374(m, ak, b)
	a = m.M
	Fn9018(m, b, 24)
	a = m.M
	al = *I(p.Add(a, v(u(g))+12))
	l = al
a:
	Q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = Q
	*I(p.Add(a, v(u(f))+8)) = D
	R = l + d*272
	S = R + 12
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	if T == Q {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4)))
	U = R + 16
	V = U
	o = T
n:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	am = base.B2i32(u(x) < u(n))
	if u(x) < u(n) {
		goto o
	}
	e = o
p:
	if u(x) < u(n) {
		goto q
	}
	W = 0
r:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o+W)), 0, 4)))
	if X != 0 {
		V = e
		o = X
		goto n
	}
	if e == U {
		goto b
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if u(n) < u(an) {
		goto b
	}
	Fn15070(m, S, e)
	a = m.M
	Fn9018(m, e, 24)
	a = m.M
b:
	y = C
d:
	m.G0 = f + 16
	return y
c:
	return 0
f:
	b = G
	goto g
h:
	H = 4
	goto i
j:
	w = N
s:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if O != 0 {
		w = O
		goto s
	}
	P = w
	goto l
o:
	e = V
	goto p
q:
	W = 4
	goto r
}
func Fn15249(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, c, k, l, n, o, d, q, r, s, t, w, x i
	var y, z, e, A, B, C, D, E, F i
	var G, H j
	f = m.G0
	b = f - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	Fn15072(m, b+16, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17821776, 4)))
	c = Fn15069(m, h, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+12)) = 9967756
	*I(p.Add(a, v(u(b))+8)) = 8676
	*I(p.Add(a, u(b))) = b + 28
	Fn15096(m, c+20, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	z = *I(p.Add(a, v(u(b))+12))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if e == 0 {
		goto c
	}
	A = *I(p.Add(a, u(b)))
	m.T0[e].(func(*base.Module, i))(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
c:
	D = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < D {
		goto f
	}
	E = *I(p.Add(a, v(u(b))+16))
	F = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, E, F&2147483647)
	a = m.M
f:
	m.G0 = b + 32
	return
a:
	return
b:
	t = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < w {
		goto g
	}
	x = *I(p.Add(a, v(u(b))+16))
	y = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, x, y&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto a
d:
	n = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if d == 0 {
		goto h
	}
	q = *I(p.Add(a, u(b)))
	m.T0[d].(func(*base.Module, i))(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto i
	}
h:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto b
i:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, x f
	var O, c, y, z, A, P, Q, b, B, R, e, T, g, C, h, j i
	var n, d, U, o, k, D, V, q, r, W, s, E, X, G, Y, H i
	var Z, J, K, L, t, N, l i
	w = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	O = *I(p.Add(a, v(u(l0))+20))
	x = base.F32_convert_i32_u(O + 1)
	c = *I(p.Add(a, v(u(l0))+4))
	if c == 0 {
		goto d
	}
	if base.F32_lt(base.F32_mul(w, base.F32_convert_i32_u(c)), x) == 0 {
		b = c
		goto e
	}
d:
	y = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	z = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(x, w)))
	if u(z) < u(y) {
		goto f
	}
	A = z
g:
	Fn15387(m, l0, A)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto h
	}
	Q = *I(p.Add(a, v(u(l0))+4))
	b = Q
e:
	B = base.I32_popcnt(b)
	if 1 < u(B) {
		goto i
	}
	e = (b + -1) & l1
b:
	T = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(T+e<<2)), 0, 4)))
	if g != 0 {
		goto j
	}
	return 0
f:
	A = y
	goto g
h:
	return 0
i:
	if u(l1) < u(b) {
		e = l1
		goto b
	}
	R = base.I32_rem_u_s(l1, b)
	e = R
	goto b
j:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if C == 0 {
		l = g
		goto a
	}
	h = 0
	j = g
	n = C
k:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if 1 < u(B) {
		goto l
	}
	o = d & (b + -1)
c:
	if o != e {
		l = j
		goto a
	}
	if d != l1 {
		K = 0
		goto m
	}
	k = n + 8
	D = 0
	V = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if q < D {
		goto n
	}
	r = q
o:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if s < 0 {
		goto p
	}
	E = s
q:
	if r != E {
		J = D
		goto r
	}
	X = *I(p.Add(a, u(k)))
	if q < 0 {
		goto s
	}
	G = k
t:
	Y = *I(p.Add(a, u(l2)))
	if s < 0 {
		goto u
	}
	H = l2
v:
	Z = Fn9463(m, G, H, r)
	a = m.M
	J = base.B2i32(Z == 0)
r:
	K = J
m:
	L = base.B2i32(K != h&1)
	if h&L != 0 {
		l = j
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if N != 0 {
		h = h | L
		j = t
		n = N
		goto k
	}
	l = t
a:
	return l
l:
	if u(d) < u(b) {
		o = d
		goto c
	}
	U = base.I32_rem_u_s(d, b)
	o = U
	goto c
n:
	r = V
	goto o
p:
	E = W
	goto q
s:
	G = X
	goto t
u:
	H = Y
	goto v
}
func Fn15395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, x f
	var O, c, y, z, A, P, Q, b, B, R, e, T, g, C, h, j i
	var n, d, U, o, k, D, V, q, r, W, s, E, X, G, Y, H i
	var Z, J, K, L, t, N, l i
	w = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	O = *I(p.Add(a, v(u(l0))+20))
	x = base.F32_convert_i32_u(O + 1)
	c = *I(p.Add(a, v(u(l0))+4))
	if c == 0 {
		goto d
	}
	if base.F32_lt(base.F32_mul(w, base.F32_convert_i32_u(c)), x) == 0 {
		b = c
		goto e
	}
d:
	y = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	z = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(x, w)))
	if u(z) < u(y) {
		goto f
	}
	A = z
g:
	Fn15397(m, l0, A)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto h
	}
	Q = *I(p.Add(a, v(u(l0))+4))
	b = Q
e:
	B = base.I32_popcnt(b)
	if 1 < u(B) {
		goto i
	}
	e = (b + -1) & l1
b:
	T = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(T+e<<2)), 0, 4)))
	if g != 0 {
		goto j
	}
	return 0
f:
	A = y
	goto g
h:
	return 0
i:
	if u(l1) < u(b) {
		e = l1
		goto b
	}
	R = base.I32_rem_u_s(l1, b)
	e = R
	goto b
j:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if C == 0 {
		l = g
		goto a
	}
	h = 0
	j = g
	n = C
k:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if 1 < u(B) {
		goto l
	}
	o = d & (b + -1)
c:
	if o != e {
		l = j
		goto a
	}
	if d != l1 {
		K = 0
		goto m
	}
	k = n + 8
	D = 0
	V = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if q < D {
		goto n
	}
	r = q
o:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if s < 0 {
		goto p
	}
	E = s
q:
	if r != E {
		J = D
		goto r
	}
	X = *I(p.Add(a, u(k)))
	if q < 0 {
		goto s
	}
	G = k
t:
	Y = *I(p.Add(a, u(l2)))
	if s < 0 {
		goto u
	}
	H = l2
v:
	Z = Fn9463(m, G, H, r)
	a = m.M
	J = base.B2i32(Z == 0)
r:
	K = J
m:
	L = base.B2i32(K != h&1)
	if h&L != 0 {
		l = j
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if N != 0 {
		h = h | L
		j = t
		n = N
		goto k
	}
	l = t
a:
	return l
l:
	if u(d) < u(b) {
		o = d
		goto c
	}
	U = base.I32_rem_u_s(d, b)
	o = U
	goto c
n:
	r = V
	goto o
p:
	E = W
	goto q
s:
	G = X
	goto t
u:
	H = Y
	goto v
}
func Fn15495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r f
	var C, c, s, t, w, D, E, b, x, G, e, H, g, y, h, l i
	var j, d, J, n, K, L, z, A, o, B, k i
	q = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	C = *I(p.Add(a, v(u(l0))+12))
	r = base.F32_convert_i32_u(C + 1)
	c = *I(p.Add(a, v(u(l0))+4))
	if c == 0 {
		goto e
	}
	if base.F32_lt(base.F32_mul(q, base.F32_convert_i32_u(c)), r) == 0 {
		b = c
		goto f
	}
e:
	s = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	t = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(r, q)))
	if u(t) < u(s) {
		goto g
	}
	w = t
h:
	Fn15497(m, l0, w)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *I(p.Add(a, v(u(l0))+4))
	b = E
f:
	x = base.I32_popcnt(b)
	if 1 < u(x) {
		goto i
	}
	e = (b + -1) & l1
c:
	H = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(H+e<<2)), 0, 4)))
	if g != 0 {
		goto j
	}
	return 0
g:
	w = s
	goto h
b:
	return 0
i:
	if u(l1) < u(b) {
		e = l1
		goto c
	}
	G = base.I32_rem_u_s(l1, b)
	e = G
	goto c
j:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if y == 0 {
		k = g
		goto a
	}
	h = 0
	l = y
	j = g
k:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if 1 < u(x) {
		goto l
	}
	n = d & (b + -1)
d:
	if n != e {
		k = j
		goto a
	}
	if d != l1 {
		z = 0
		goto m
	}
	K = Fn15110(m, l+8, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	z = K
m:
	A = base.B2i32(z != h&1)
	if h&A != 0 {
		k = j
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if B != 0 {
		h = h | A
		l = B
		j = o
		goto k
	}
	k = o
a:
	return k
l:
	if u(d) < u(b) {
		n = d
		goto d
	}
	J = base.I32_rem_u_s(d, b)
	n = J
	goto d
}
func Fn16125(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, c, k, l, n, o, d, q, r, s, t, w, e, x, y i
	var z, A, B, C, D, E, F, G, H, K, L, N, f, g i
	var O, P, Q, R, T j
	b = m.G0
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if h < 0 {
		goto b
	}
	O = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = O
	c = 8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = k
c:
	d = l0 + 12
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	if q < 0 {
		goto d
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = P
	f = 20
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))) = r
e:
	e = l0 + 24
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 35, 1))))
	if x < 0 {
		goto f
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = Q
	g = 32
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 4))) = y
g:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = N
	return l0
b:
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, l0, l, n)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto c
	}
h:
	return 0
a:
	G = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < H {
		goto i
	}
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto h
d:
	s = *I(p.Add(a, v(u(l1))+12))
	t = *I(p.Add(a, v(u(l1))+16))
	Fn7948(m, d, s, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto e
f:
	z = *I(p.Add(a, v(u(l1))+24))
	A = *I(p.Add(a, v(u(l1))+28))
	Fn7948(m, e, z, A)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto g
	}
	C = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < D {
		goto j
	}
	E = *I(p.Add(a, v(u(l0))+12))
	F = *I(p.Add(a, v(u(l0))+20))
	Fn9018(m, E, F&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto a
}
func Fn16244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, h, q, r, s, t, c, k, w, x, l, n, y i
	var z, o, A, C, D, E, F, G, H, K i
	var L, N j
	_, _ = D, H
	d = 0
	e = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = d
	f = 9687192
	*I(p.Add(a, v(u(l0))+64)) = f
	g = 9687172
	*I(p.Add(a, v(u(l0))+8)) = g
	h = *I(p.Add(a, base.MemoryEA(m, 8, 9687200, 4)))
	*I(p.Add(a, u(l0))) = h
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h+-12)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, 12, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 4))) = r
	*I(p.Add(a, v(u(l0))+4)) = d
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-12)), 0, 4)))
	c = l0 + t
	k = l0 + 12
	Fn8070(m, c, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(x)
	*J(p.Add(a, v(u(c))+72)) = -4294967296
	l = *I(p.Add(a, base.MemoryEA(m, 16, 9687200, 4)))
	*I(p.Add(a, v(u(l0))+8)) = l
	n = -12
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l+n)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, 20, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8+y)), 0, 4))) = z
	o = *I(p.Add(a, base.MemoryEA(m, 4, 9687200, 4)))
	*I(p.Add(a, u(l0))) = o
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o+n)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, 24, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+A)), 0, 4))) = C
	*I(p.Add(a, v(u(l0))+64)) = f
	*I(p.Add(a, u(l0))) = 9687152
	*I(p.Add(a, v(u(l0))+8)) = g
	D = Fn16245(m, k, l1, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	return l0
a:
	G = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	H = Fn8075(m, l0+64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
c:
	return 0
b:
	F = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto a
}
func Fn16887(m *base.Module, l0 int32) int64 {
	a := m.M
	var x, c, k, y, l, z, A, C, D, E, F, n, G, H, K, o i
	var L, N, O, P, Q, R i
	var S, T, U, f, q, d, g, r, s, t, w, V, W, e, h j
	x = m.G0
	c = x - 16
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	S = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 288, 8)))
	T = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 304, 8)))
	if S == T {
		goto d
	}
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8)))
	h = U
b:
	m.G0 = c + 16
	return h
d:
	y = *I(p.Add(a, v(u(l0))+116))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 244, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto e
	}
	E = 1
	*B(p.Add(a, v(u(l0))+106)) = b(E)
f:
	h = 0
	goto b
e:
	F = *I(p.Add(a, v(u(l0))+116))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 132, 4)))
	f = m.T0[H].(func(*base.Module, i) j)(m, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	o = *I(p.Add(a, v(u(l0))+164))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 240, 8)))
	d = base.I64_div_s(q, f)
	g = q - d*f
	if base.B2i32(g|d == 0) == 0 {
		goto h
	}
	e = 1
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8))) = e
	h = e
	goto b
a:
	return 0
g:
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 664, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = O
	Fn52178(m, 1210, 0, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(R)
	goto f
h:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 304, 8)))
	s = r + -1
	t = d + 1
	w = g * t
	if !(r <= w) {
		V = base.I64_div_s(s-w, d)
		e = g + V + 1
		goto c
	}
	W = base.I64_div_s(s, t)
	e = W + 1
	goto c
}
func Fn17393(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, l, c, n, d, o, q, r, g, s, t, w, x, y, z, A i
	var C, D, E, F, G, h, H, K, k, L, e i
	var N, O, P j
	_ = w
	f = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(f)
	*I(p.Add(a, v(u(c))+24)) = f
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = Fn17311(m, n, 0, c+12, 32836, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	h = l0 + 105
e:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(H)
	K = i(*B(p.Add(a, v(u(c))+28)))
	if K != 1 {
		e = d
		goto b
	}
	k = 0
	*I(p.Add(a, v(u(c))+24)) = k
	*B(p.Add(a, v(u(c))+28)) = b(k)
	L = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, L)
	a = m.M
	e = d
b:
	m.G0 = c + 32
	return e
c:
	q = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if r != 1 {
		goto f
	}
	g = 0
	*I(p.Add(a, v(u(c))+24)) = g
	*B(p.Add(a, v(u(c))+28)) = b(g)
	s = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, s)
	a = m.M
f:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	t = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	if t == 0 {
		goto g
	}
	m.ExcPending = 1
a:
	return 0
g:
	m.G0 = c
	w = Fn9042(m, i(O))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn25232(m, 32836)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto h
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(D)
	Fn9043(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = 1
	goto b
h:
	z = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		{
			m.ExcTag = u(z)
			m.ExcVals[0] = v(P)
			m.ExcPending = 1
		}
		goto a
	}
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
d:
	F = *I(p.Add(a, v(u(l0))+116))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	h = G + 106
	goto e
}
func Fn17569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, z, A, l, C, g, D, n, E, o, F, q, G, K, f, L i
	var k, N, O, P, Q, r, R, c, S, s, T, t, U, V, w i
	var d, x, y, W j
	e = 0
	z = m.G0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = d
	A = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+A)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(l0))+44)) = l
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = l
	*I(p.Add(a, v(u(l0))+28)) = e
	*J(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, u(l0))) = 9948048
	C = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(C)
	*H(p.Add(a, v(u(l0))+96)) = h(e)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = d
	g = 1
	*B(p.Add(a, v(u(l0))+76)) = b(g)
	*J(p.Add(a, v(u(l0))+68)) = d
	*B(p.Add(a, v(u(l0))+64)) = b(g)
	*J(p.Add(a, v(u(l0))+56)) = d
	D = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if D&4096 != 0 {
		goto a
	}
	n = 3
b:
	*I(p.Add(a, v(u(l0))+52)) = n
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = x
	E = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = F
	*I(p.Add(a, v(u(o))+8)) = l0
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = y
	q = 1
	*I(p.Add(a, v(u(l0))+136)) = q
	*B(p.Add(a, v(u(l0))+132)) = b(q)
	*I(p.Add(a, u(l0))) = 9915788
	*I(p.Add(a, v(u(l0))+112)) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = y
	G = m.G1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G+380)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	k = *I(p.Add(a, v(u(f))+4))
	if u(L-k) < 16 {
		goto c
	}
	*I(p.Add(a, v(u(f))+4)) = k + 16
	c = k
d:
	if c != 0 {
		goto e
	}
	w = 0
f:
	*I(p.Add(a, v(u(l0))+128)) = w
	*I(p.Add(a, v(u(l0))+116)) = c
	return l0
a:
	n = g
	goto b
c:
	N = Fn52150(m, f, 16)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		c = N
		goto d
	}
	P = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = z
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9948048
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if Q != 1 {
		goto g
	}
	r = 0
	*I(p.Add(a, v(u(l0))+36)) = r
	*B(p.Add(a, v(u(l0))+40)) = b(r)
	R = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, R)
	a = m.M
	*J(p.Add(a, v(u(l0))+24)) = 0
g:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	return 0
e:
	S = 0
	*B(p.Add(a, v(u(l0))+111)) = b(S)
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 111, 1))))
	*B(p.Add(a, v(u(l0))+111)) = b(s)
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 111, 1))))
	t = s | T
	*B(p.Add(a, v(u(l0))+111)) = b(t)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l3
	*I(p.Add(a, v(u(c))+4)) = l2
	*I(p.Add(a, u(c))) = l1
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 111, 1))))
	V = U | t
	*B(p.Add(a, v(u(l0))+111)) = b(V)
	w = 3
	goto f
}
func Fn17606(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, b, t, g, c, w, x, k, d, L, y, N, z, A, O, e i
	var P, B, l, Q, R, n, C, S, T, U, V, W, o, q, r, D i
	var E, F, X, Y, f i
	var Z, G, s, aa j
	K = m.G0
	b = K - 32
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if t == 0 {
		f = l1
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+12))
	c = l1
	w = t
	x = g
	k = 0 - g
	d = g
e:
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 2))))
	switch L&7 + -3 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	if l2 != 0 {
		goto h
	}
	f = 0
a:
	m.G0 = b + 32
	return f
c:
	D = 24
	E = d + D
	if E != r+q*D {
		c = o
		w = q
		x = r
		k = k + -24
		d = E
		goto e
	}
	f = o
	goto a
g:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	if s == -1 {
		goto b
	}
	aa = *J(p.Add(a, u(c)))
	if v(aa) <= v(s) {
		goto b
	}
	W = *I(p.Add(a, v(u(c))+16))
	o = W + base.I32_wrap_i64(s)*24
	q = w
	r = x
	goto c
f:
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = Z
	N = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 22, 2))) = h(N)
	if y != 0 {
		goto i
	}
	z = 10036784
j:
	*I(p.Add(a, v(u(b))+16)) = z
	A = *I(p.Add(a, v(u(c))+16))
	O = *I(p.Add(a, u(c)))
	if O == 0 {
		n = A
		goto d
	}
	e = A
k:
	P = Fn17640(m, b, e)
	a = m.M
	if P != 0 {
		n = e
		goto d
	}
	B = 48
	l = e + B
	Q = *I(p.Add(a, v(u(c))+16))
	R = *I(p.Add(a, u(c)))
	if l != Q+R*B {
		e = l
		goto k
	}
	n = l
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = n
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	S = *I(p.Add(a, v(u(c))+16))
	T = *I(p.Add(a, u(c)))
	if C == S+T*48 {
		goto b
	}
	U = *I(p.Add(a, v(u(l0))+16))
	V = *I(p.Add(a, v(u(l0))+12))
	o = C + 24
	q = U
	r = V
	goto c
i:
	z = y
	goto j
h:
	F = 0
	X = *I(p.Add(a, v(u(l0))+12))
	Y = base.I32_div_s(F-(X+k), i(24))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = Y
	f = F
	goto a
}
func Fn17946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) {
	a := m.M
	var o, b, f, g, q, c, r, s, t, w, k, x, y, z, l, A i
	var B, C, D, E, F, G, K, L, n, N, O, P, Q, R, S i
	var d, T, e, V, W, X j
	_, _, _, _, _, _ = r, t, C, F, K, Q
	o = m.G0
	b = o - 80
	m.G0 = b
	f = b + 56
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = d
	g = b + 48
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = d
	q = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 62, 2))) = h(q)
	c = l0 + 168
	r = Fn17672(m, c, b+40)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn17561(m, b+40)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = Fn17707(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, v(u(b))+24)) = y
	T = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*J(p.Add(a, v(u(b))+32)) = T
	e = 0
	*J(p.Add(a, u(g))) = e
	*J(p.Add(a, u(f))) = e
	*J(p.Add(a, v(u(b))+40)) = e
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = l4 & 4294967295
	if l3 != 0 {
		goto b
	}
	l = 10036784
c:
	*I(p.Add(a, v(u(b))+64)) = l
	Fn17600(m, b+40, b+64, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, v(u(l0))+4))
	C = Fn17708(m, c, b+24, b+40, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	K = Fn17561(m, b+40)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = Fn17949(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = O
	W = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*J(p.Add(a, v(u(b))+16)) = W
	X = j(*U(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4))))
	P = *I(p.Add(a, v(u(l0))+4))
	Q = Fn17950(m, c, b+8, X, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn17709(m, l0, l1, l2)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 80
		return
	}
a:
	return
b:
	l = l3
	goto c
d:
	E = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = Fn17561(m, b+40)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
}
func Fn18187(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, t, w, x, f, y, z, A, C, g, D, E, h, F, G, H i
	var J, K, L, N, O, P, Q, R, k, S, T, l, U, V, n, W i
	var c, X, Y, Z, aa, ab, o, d i
	var q, r, s j
	e = 1
	t = Fn12006(m, l0, l1, 0, 3, e, 15)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		d = e
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	f = l0 + 44
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 664, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 1
	D = Fn13022(m, f, A, x, g, 11, g, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		d = 1
		goto b
	}
	h = 1
	F = *I(p.Add(a, v(u(l0))+116))
	G = Fn11992(m, l1, f, F+4, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		d = h
		goto b
	}
	J = *I(p.Add(a, v(u(l0))+116))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	L = *I(p.Add(a, v(u(l0))+44))
	N = Fn18181(m, K, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+116))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	R = *I(p.Add(a, v(u(l0))+44))
	k = Fn18181(m, Q, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if 1 < u(k) {
		goto d
	}
	q = 1
e:
	T = *I(p.Add(a, v(u(l0))+44))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 88, 4)))
	r = q * base.I64_extend_i32_u(N) * base.I64_extend_i32_u(l)
	if v(r) < 16777217 {
		s = r
		goto f
	}
	U = 1
	*B(p.Add(a, v(u(l0))+105)) = b(U)
	s = 16777216
f:
	V = 31
	*B(p.Add(a, v(u(l0))+104)) = b(V)
	n = base.I32_wrap_i64(s)
	W = base.I32_rem_u_s(n, l)
	c = n - W
	*I(p.Add(a, v(u(l0))+80)) = c
	if 65535 < u(c) {
		goto g
	}
	X = 15
	*B(p.Add(a, v(u(l0))+98)) = b(X)
c:
	aa = i(*B(p.Add(a, v(u(l0))+105)))
	if aa != 0 {
		o = 1
		goto h
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1504, 4)))
	o = base.B2i32(u(ab) < u(c))
h:
	*B(p.Add(a, v(u(l0))+105)) = b(o)
	d = 0
b:
	return d
a:
	return 0
d:
	q = base.I64_extend_i32_u(k) + -1
	goto e
g:
	if !(16777215 < u(c)) {
		Y = 250
		*B(p.Add(a, v(u(l0))+98)) = b(Y)
		goto c
	}
	Z = 251
	*B(p.Add(a, v(u(l0))+98)) = b(Z)
	goto c
}
func Fn19314(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, d, c, w, f, x, y, z, A, g, C, h, D, E, F, l i
	var G, H, n, o, q, K, L, N, O, P, Q, R, e, r, S, T i
	var U, s i
	var V j
	_ = D
	t = m.G0
	d = t - 16
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4)))
	if w != 0 {
		goto c
	}
	f = 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	z = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 468, 4)))
	g = m.T0[A].(func(*base.Module, i, i, i) i)(m, c, y, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	h = 0
	*I(p.Add(a, v(u(c))+260)) = h
	*B(p.Add(a, v(u(c))+177)) = b(h)
	*I(p.Add(a, v(u(c))+288)) = 1
c:
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 10117344, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4))) = E
	V = *J(p.Add(a, k[7]))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = V
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 408, 4)))
	if F&-2 != 2 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 10937
e:
	l = *I(p.Add(a, v(u(l0))+52))
	if l == 0 {
		goto b
	}
	G = *I(p.Add(a, v(u(l0))+28))
	H = *I(p.Add(a, v(u(l0))+24))
	n = 3
	o = i(u((G-H)>>(uint(n)%32)+7) >> (uint(n) % 32))
	if o == 0 {
		goto b
	}
	base.MemoryFill(m, l, i(0), o)
b:
	q = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, v(u(l0))+28))
	L = *I(p.Add(a, v(u(l0))+24))
	N = *I(p.Add(a, v(u(l0))+20))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 108, 4)))
	Q = m.T0[P].(func(*base.Module, i, i, i, i, i, i) i)(m, q, d, l0, (K-L)>>3, N, l0+40)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = base.B2i32(Q != 0)
f:
	m.G0 = d + 16
	return s
d:
	e = 0
	*I(p.Add(a, v(u(c))+260)) = e
	*B(p.Add(a, v(u(c))+177)) = b(e)
	r = *I(p.Add(a, v(u(l0))+12))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 48, 4)))
	m.T0[T].(func(*base.Module, i, i, i))(m, r, g, e)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		s = f
		goto f
	}
a:
	return 0
}
func Fn19464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, d, D, n, o, q, E, F, c, G, r, K, L, s, t, N i
	var O, P, w, f, Q, R, g, S, x, k, y, T, l i
	var e, U, V, z, A j
	C = m.G0
	d = C - 32
	m.G0 = d
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	o = *I(p.Add(a, v(u(l3))+24))
	if n == o {
		goto a
	}
	if u(n-o) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = D
	q = 0
	Fn52178(m, 1582, q, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	l = q
c:
	m.G0 = d + 32
	return l
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 168, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if c == 0 {
		l = c
		goto c
	}
	r = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	K = *I(p.Add(a, v(u(l3))+20))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	t = *I(p.Add(a, v(u(l3))+24))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+L<<(uint(s)%32)+i(u(t)>>6)&67108860)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+t&255<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = U
	P = 12
	V = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 8))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	w = 15060140
	*I(p.Add(a, v(u(c))+44)) = w
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = w
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	Q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(Q)
	R = 256
	*H(p.Add(a, v(u(c))+96)) = h(R)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
	*J(p.Add(a, v(u(c))+56)) = e
	S = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if S&4096 != 0 {
		goto e
	}
	x = 3
f:
	*I(p.Add(a, v(u(c))+52)) = x
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = z
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = A
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	y = 0
	*I(p.Add(a, v(u(c))+112)) = y
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(y)
	*I(p.Add(a, v(u(c))+120)) = O
	T = 8
	*B(p.Add(a, v(u(c))+98)) = b(T)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, u(c))) = 9794556
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = A
	l = c
	goto c
b:
	return 0
e:
	x = g
	goto f
}
func Fn19468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, C, n, o, q, D, E, c, F, r, G, K, s, t, L i
	var N, O, w, g, P, Q, k, R, x, f, S, l i
	var e, T, U, y, z j
	A = m.G0
	d = A - 32
	m.G0 = d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	o = *I(p.Add(a, v(u(l3))+24))
	if n == o {
		goto a
	}
	if u(n-o) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = C
	q = 0
	Fn52178(m, 1582, q, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	l = q
c:
	m.G0 = d + 32
	return l
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 168, E, 9685386)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if c == 0 {
		l = c
		goto c
	}
	r = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	G = *I(p.Add(a, v(u(l3))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	t = *I(p.Add(a, v(u(l3))+24))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(G+K<<(uint(s)%32)+i(u(t)>>6)&67108860)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+t&255<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	T = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = T
	O = 12
	U = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	w = 15060140
	*I(p.Add(a, v(u(c))+44)) = w
	g = 0
	*B(p.Add(a, v(u(c))+40)) = b(g)
	*I(p.Add(a, v(u(c))+36)) = g
	*I(p.Add(a, v(u(c))+32)) = w
	*I(p.Add(a, v(u(c))+28)) = g
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	P = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(P)
	Q = 256
	*H(p.Add(a, v(u(c))+96)) = h(Q)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	k = 1
	*B(p.Add(a, v(u(c))+76)) = b(k)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(k)
	*J(p.Add(a, v(u(c))+56)) = e
	R = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if R&4096 != 0 {
		goto e
	}
	x = 3
f:
	*I(p.Add(a, v(u(c))+52)) = x
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = y
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = z
	f = 1
	*I(p.Add(a, v(u(c))+136)) = f
	*B(p.Add(a, v(u(c))+132)) = b(f)
	*I(p.Add(a, v(u(c))+128)) = f
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = N
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(f)
	*I(p.Add(a, u(c))) = 9793784
	S = 8
	*B(p.Add(a, v(u(c))+98)) = b(S)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = z
	l = c
	goto c
b:
	return 0
e:
	x = k
	goto f
}
func Fn19974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, d, F, G, K, o, L, N, c, O, q, P, Q, g, r, k i
	var s, t, R, w, S, f, x, T, U, V, y, l, W, X, Y, z i
	var A, Z, n i
	var e, aa, ab, C, D j
	E = m.G0
	d = E - 32
	m.G0 = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	K = *I(p.Add(a, v(u(l3))+24))
	if G-K == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = F
	o = 0
	Fn52178(m, 1582, o, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = o
b:
	m.G0 = d + 32
	return n
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, N, 9685386)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c == 0 {
		n = c
		goto b
	}
	q = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	P = *I(p.Add(a, v(u(l3))+20))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = 2
	r = P + Q<<(uint(g)%32)
	k = *I(p.Add(a, v(u(l3))+24))
	s = 6
	t = 67108860
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(k)>>(uint(s)%32))&t)), 0, 4)))
	w = 255
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+k&w<<(uint(g)%32))), 0, 4)))
	f = 1
	x = k + f
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(x)>>(uint(s)%32))&t)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+x&w<<(uint(g)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aa
	V = 12
	ab = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+V)), 0, 8))) = ab
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	y = 15060140
	*I(p.Add(a, v(u(c))+44)) = y
	l = 0
	*B(p.Add(a, v(u(c))+40)) = b(l)
	*I(p.Add(a, v(u(c))+36)) = l
	*I(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, v(u(c))+28)) = l
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	W = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(W)
	X = 256
	*H(p.Add(a, v(u(c))+96)) = h(X)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = e
	Y = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if Y&4096 != 0 {
		goto e
	}
	z = 3
f:
	*I(p.Add(a, v(u(c))+52)) = z
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = C
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = D
	A = 1
	*I(p.Add(a, v(u(c))+136)) = A
	*B(p.Add(a, v(u(c))+132)) = b(A)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = U
	*I(p.Add(a, v(u(c))+120)) = S
	Z = 11
	*B(p.Add(a, v(u(c))+98)) = b(Z)
	*I(p.Add(a, u(c))) = 9813600
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = D
	n = c
	goto b
a:
	return 0
e:
	z = f
	goto f
}
func Fn20010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, d, D, n, o, q, E, F, c, G, r, K, L, s, t, N i
	var O, P, w, f, Q, R, g, S, x, k, y, T, l i
	var e, U, V, z, A j
	C = m.G0
	d = C - 32
	m.G0 = d
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	o = *I(p.Add(a, v(u(l3))+24))
	if n == o {
		goto a
	}
	if u(n-o) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = D
	q = 0
	Fn52178(m, 1582, q, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	l = q
c:
	m.G0 = d + 32
	return l
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 168, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if c == 0 {
		l = c
		goto c
	}
	r = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	K = *I(p.Add(a, v(u(l3))+20))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	t = *I(p.Add(a, v(u(l3))+24))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+L<<(uint(s)%32)+i(u(t)>>6)&67108860)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+t&255<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = U
	P = 12
	V = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 8))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	w = 15060140
	*I(p.Add(a, v(u(c))+44)) = w
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = w
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	Q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(Q)
	R = 256
	*H(p.Add(a, v(u(c))+96)) = h(R)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
	*J(p.Add(a, v(u(c))+56)) = e
	S = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if S&4096 != 0 {
		goto e
	}
	x = 3
f:
	*I(p.Add(a, v(u(c))+52)) = x
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = z
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = A
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	y = 0
	*I(p.Add(a, v(u(c))+112)) = y
	*I(p.Add(a, v(u(c))+120)) = O
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(y)
	*I(p.Add(a, u(c))) = 9793784
	T = 8
	*B(p.Add(a, v(u(c))+98)) = b(T)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = A
	l = c
	goto c
b:
	return 0
e:
	x = g
	goto f
}
func Fn20659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, t, c, w, e, x, y, z, A, d, C, D, f, k, l, g i
	var E, F, n, G, h, H, o, j, J, q, r, K i
	_, _, _ = x, z, E
	s = l4
	t = m.G0
	c = t - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(s)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if w != 0 {
		goto e
	}
	if l3 == 0 {
		goto f
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e == 0 {
		goto c
	}
	if l1 == 0 {
		goto g
	}
	x = Fn14572(m, e, l1, 1378229)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	*I(p.Add(a, v(u(h))+4)) = H + 1
	o = *I(p.Add(a, u(h)))
	if o == 0 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if j == 0 {
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	*I(p.Add(a, v(u(j))+4)) = J + 1
b:
	q = l0 + 16
	r = Fn20662(m, l0+20, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if r != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = l2
h:
	m.G0 = c + 16
	return r
e:
	if l3 == 0 {
		goto b
	}
	goto c
f:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	C = *I(p.Add(a, v(u(l0))+104))
	if 340 < u(d-C) {
		goto d
	}
	if d != 0 {
		goto i
	}
	f = 1024
j:
	k = *I(p.Add(a, v(u(l0))+92))
	if u(k) < 9 {
		goto d
	}
	l = k + -9
	if u(f) < u(l) {
		goto k
	}
	g = l
l:
	if u(g) < u(d) {
		goto d
	}
	E = Fn28751(m, l0+100, g, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	n = 0
	Fn20661(m, l0, l1, c+15, 1, n, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
g:
	z = Fn20660(m, e, 1378229)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto c
	}
a:
	return 0
i:
	D = base.I32_div_u_s(d*15, i(10))
	f = D
	goto j
k:
	g = f
	goto l
}
func Fn20684(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, N, e, O, j, P, k, l, b, Q, f, R, n, S, s, c i
	var t, w, x, y, z, A, C, T, U, V, W, o, X, D, Y, d i
	var Z, aa, ab, ac, ad, ae, E, g, F, af, ag, ah, ai, h, G, J i
	var q, K, L i
	_, _ = O, R
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	N = *I(p.Add(a, v(u(l0))+12))
	e = *I(p.Add(a, v(u(l0))+4))
	O = base.B2i32(e < 0)
	if e < 0 {
		goto g
	}
	j = e
h:
	if j == 0 {
		L = r
		goto i
	}
	P = *I(p.Add(a, v(u(l0))+8))
	if e < 0 {
		goto j
	}
	k = l0 + 8
k:
	l = r
	b = k
l:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	f = *I(p.Add(a, v(u(b))+8))
	R = base.B2i32(f < 0)
	if f < 0 {
		goto m
	}
	n = f
n:
	if n == 0 {
		q = l
		goto o
	}
	S = *I(p.Add(a, v(u(b))+12))
	if f < 0 {
		goto p
	}
	s = b + 12
q:
	c = s
	t = l
	w = n << 3
r:
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	switch y {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19:
		goto c
	case 20:
		h = x
		goto a
	default:
	}
	z = y + -243
	if 12 < u(z) {
		goto d
	}
	A = i(1) << (uint(z) % 32)
	if A&3130 != 0 {
		goto c
	}
	if A&5060 != 0 {
		goto e
	}
	h = x
a:
	G = h + t
	J = w + -8
	if J != 0 {
		c = c + 8
		t = G
		w = J
		goto r
	}
	q = G
o:
	K = b + 80
	if K != k+j*80 {
		l = q
		b = K
		goto l
	}
	L = q
i:
	return L
g:
	j = N
	goto h
j:
	k = P
	goto k
m:
	n = Q
	goto n
p:
	s = S
	goto q
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 132, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, F)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto f
	}
	h = ah
	goto a
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 156, 4)))
	D = 0
	Y = *I(p.Add(a, v(u(o))+4))
	d = Y + D
	Z = *I(p.Add(a, v(u(o))+156))
	switch Z + -1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	default:
		E = D
	}
w:
	g = E
b:
	h = X + g
	goto a
c:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 376, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, C)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto f
	}
	if V == 0 {
		goto d
	}
	goto e
f:
	return 0
v:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	E = ae
	goto w
u:
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	g = ac | ad<<16
	goto b
t:
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	g = ab
	goto b
s:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	g = aa
	goto b
}
func Fn20689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, G, c, f, K, g, r, s, t, L, d, N, O, P, k, w i
	var Q, R, l, n, x, S, o, T, y, z, A, U, C, D, E, V i
	var F, e, W j
	_ = N
	q = 0
	G = m.G0
	c = G - 48
	m.G0 = c
	if l3 == q {
		g = q
		goto b
	}
	f = Fn9013(m, 24, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if f == 0 {
		g = 0
		goto b
	}
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = 0
	*I(p.Add(a, v(u(f))+16)) = l4
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = F
	g = f
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = l2
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	s = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 2))) = h(s)
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = e
	t = 24
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = e
	*I(p.Add(a, v(u(l0))+8)) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+30)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(s)
	L = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(c))+40)) = L
	d = l0 + 16
	N = Fn20690(m, d, c+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	m.G0 = c + 48
	return l0
a:
	return 0
c:
	P = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if k == w {
		goto d
	}
	Q = *I(p.Add(a, u(d)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	l = k
	n = k * 40
e:
	x = base.I32_div_u_s(l, i(25))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(Q+R<<2+x<<2)), 0, 4)))
	o = S + (n - x*1000)
	T = *I(p.Add(a, base.MemoryEA(m, v(u(o+16)), 0, 4)))
	y = 1
	z = i(u(T) >> (uint(y) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+12)), 0, 4))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 4))) = z
	A = l + y
	if w != A {
		l = A
		n = n + 40
		goto e
	}
d:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	C = i(u(U) >> 1)
	*I(p.Add(a, v(u(d))+8)) = C
	*I(p.Add(a, v(u(d))+4)) = C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	E = 0
	*I(p.Add(a, u(l0))) = E
	if D == E {
		goto f
	}
	Fn20692(m, l0, D)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
f:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto a
}
func Fn22048(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, q, d, r, s, t, w, x, y, z, A, B, C i
	var D, E, F, G, e, H, J, f, K, L, N, O, P, Q, R, g i
	var c, h, S, T, U, k i
	var V j
	_, _, _, _, _, _, _, _ = q, z, B, D, F, H, K, P
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+-12)), 0, 4)))
	q = Fn8422(m, b+12, l2+o+28)
	a = m.M
	d = Fn8427(m, b+12, 17640416)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, d, 10)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	B = Fn8423(m, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn8135(m, l2, w)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn8097(m, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if l1 < 1 {
		goto c
	}
	e = l1
d:
	H = Fn9639(m, l2, 1555544, 2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = e + -1
	if f != 0 {
		e = f
		goto d
	}
c:
	K = Fn9639(m, l2, 317531, 11)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn22039(m, l0, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 4)))
	if O == 0 {
		goto e
	}
	P = Fn9639(m, l2, 156551, 16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	Fn22040(m, l0, l1, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+528))
	if g == 0 {
		goto f
	}
	c = g
g:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 36, 4)))
	m.T0[T].(func(*base.Module, i, i, i))(m, h, l1+1, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	k = *I(p.Add(a, u(c)))
	if k != 0 {
		c = k
		goto g
	}
f:
	m.G0 = b + 16
	return
b:
	y = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn8423(m, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
a:
	return
}
func Fn22902(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, s, c, f, g, o, l, d, t, w, x, y, z, A, C, q i
	var D, n, E, F, G, K, L, N, O, r, P i
	var e, Q, R, S j
	_, _ = z, K
	k = 0
	s = m.G0
	c = s - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(k)
	*I(p.Add(a, v(u(c))+24)) = k
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	f = k
e:
	if u(f) < 6 {
		goto f
	}
	g = *I(p.Add(a, v(u(c))+16))
	if 251 <= u(g) {
		goto g
	}
	l = 1
c:
	d = Fn22387(m, l2, l, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = base.I64_extend_i32_u(g)
	if 250 < v(e) {
		goto h
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(e)
b:
	z = Fn28763(m, l2, c+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = i(*B(p.Add(a, v(u(c))+28)))
	if C != 1 {
		goto i
	}
	q = 0
	*I(p.Add(a, v(u(c))+24)) = q
	*B(p.Add(a, v(u(c))+28)) = b(q)
	D = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, D)
	a = m.M
i:
	m.G0 = c + 32
	return
d:
	f = f + 1
	goto e
a:
	N = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if O != 1 {
		goto j
	}
	r = 0
	*I(p.Add(a, v(u(c))+24)) = r
	*B(p.Add(a, v(u(c))+28)) = b(r)
	P = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, P)
	a = m.M
j:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
	return
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0+f<<2)), 0, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 5, 1))))
	if E != 1 {
		goto d
	}
	F = *I(p.Add(a, u(n)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	K = m.T0[G].(func(*base.Module, i, i, i) i)(m, n, l1, c+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
g:
	if !(65536 <= u(g)) {
		l = 3
		goto c
	}
	if u(g) < 16777216 {
		goto k
	}
	o = 9
l:
	l = o
	goto c
k:
	o = 4
	goto l
h:
	if !(65535 < v(e)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 2))) = h(e)
		w = 252
		*B(p.Add(a, u(d))) = b(w)
		goto b
	}
	if !(16777215 < v(e)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(e)
		x = 253
		*B(p.Add(a, u(d))) = b(x)
		Q = j(v(e) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(Q)
		R = j(v(e) >> 8)
		*B(p.Add(a, v(u(d))+2)) = b(R)
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 8))) = e
	y = 254
	*B(p.Add(a, u(d))) = b(y)
	goto b
}
func Fn23582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, A, o, C, D, d, q, r, f, g, h, e, E, s i
	var t, F, G, H, w, J, K, L, x, N, O, P, y, Q, R, S i
	var T, j, z, U, V, W, c i
	_ = C
	k = 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	n = l + 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if u(A) < u(n) {
		c = k
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(l2))) = n
	if o == 0 {
		c = k
		goto a
	}
	C = Fn9813(m, l1, 40)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	d = 1
	q = o
c:
	r = *I(p.Add(a, u(l2)))
	f = r + 5
	g = *I(p.Add(a, v(u(l2))+4))
	if u(g) < u(f) {
		c = d
		goto a
	}
	*I(p.Add(a, u(l2))) = f
	h = r + 9
	if u(g) < u(h) {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(l2))) = h
	if e == 0 {
		c = d
		goto a
	}
	if u(i(u(g-h)>>4)) < u(e) {
		c = d
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	s = *I(p.Add(a, v(u(l1))+4))
	t = e*53 + s + 2
	if u(t) <= u(E) {
		w = s
		goto d
	}
	F = Fn28751(m, l1, t, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		c = d
		goto a
	}
	H = *I(p.Add(a, v(u(l1))+4))
	w = H
d:
	J = *I(p.Add(a, u(l1)))
	K = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(J+w)), 0, 1))) = b(K)
	L = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = L + 1
	x = 0
	Fn23504(m, l1, e, l2, x, x)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *I(p.Add(a, u(l1)))
	P = *I(p.Add(a, v(u(l1))+4))
	y = -1
	Q = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(O+P+y)), 0, 1))) = b(Q)
	R = *I(p.Add(a, u(l1)))
	S = *I(p.Add(a, v(u(l1))+4))
	T = 44
	*B(p.Add(a, base.MemoryEA(m, v(u(R+S)), 0, 1))) = b(T)
	j = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = j + 1
	z = q + y
	if z != 0 {
		q = z
		goto c
	}
	*I(p.Add(a, v(u(l1))+4)) = j
	U = *I(p.Add(a, u(l1)))
	V = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(U+j)), 0, 1))) = b(V)
	W = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = W + 1
	c = 0
a:
	return c
b:
	return 0
}
func Fn25104(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, e, f, r, j, s, t, k, w, x, l, n, b, c, y i
	var z, A, C, D, E, F, G, o, H, J, K, L, N, O, g, q i
	var P, Q, R, S, T, U, V i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if u(e) <= u(h) {
		goto f
	}
	f = h
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if r != 0 {
		goto h
	}
	j = f + 4
	if u(j) < u(e) {
		f = j
		goto g
	}
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = *I(p.Add(a, v(u(d))+8))
	if s&(t^-1) == 0 {
		goto c
	}
h:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 364, 4)))
	if w == 0 {
		goto d
	}
	x = m.G1
	l = 0
	n = k
	b = l
	c = l
i:
	y = *I(p.Add(a, v(u(l0))+20))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(u(b)>>3))), 0, 1))))
	if i(u(A)>>(uint(b&7)%32))&1 == 0 {
		g = n
		goto e
	}
	C = *I(p.Add(a, v(u(l0))+4))
	switch C {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
a:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(x+384)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8964, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 72, 4)))
	if N != 3 {
		goto l
	}
	return 1
c:
	return 0
d:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 4)))
	if Q == 0 {
		goto c
	}
	Fn28205(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 364, 4)))
	U = Fn28182(m, l1, S, 0, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	return U
e:
	q = b + 1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 364, 4)))
	if u(q) < u(P) {
		n = g
		b = q
		c = c + 4
		goto i
	}
	goto d
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(G+c)), 0, 4)))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 107, 1))))
	if H&4 == 0 {
		goto a
	}
	Fn11614(m, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
j:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+c)), 0, 4)))
	Fn10656(m, E)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto a
	}
b:
	return 0
l:
	O = *I(p.Add(a, u(l1)))
	g = O
	goto e
}
func Fn25344(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, f, L, o, q, g, r, s, N, O, c, P, k, Q, t, R i
	var l, S, w, T, x, V, y, W, X, z, Y, d, Z, aa, ab, A i
	var C, ac, ad, D, ae, af, ag, ah, ai, aj, n i
	var ak, e, E, F, G j
	K = m.G0
	f = K - 16
	m.G0 = f
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = L
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	r = 0
	s = base.B2i32(g != r)
	if g == r {
		n = s
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	switch N {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
c:
	n = 1
b:
	m.G0 = f + 16
	return n
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = A
	C = *I(p.Add(a, v(u(g))+4))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 604, 4)))
	D = m.T0[ad].(func(*base.Module, i) i)(m, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6340, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	ai = m.T0[ah].(func(*base.Module, i, i, i, i) i)(m, D, l1, af, f+12)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		o = q
		goto f
	}
	n = s
	goto b
h:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	z = Fn9693(m, 128, X, 9685386)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6056, 8)))
	d = Fn12990(m, z)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 8))) = F
	*I(p.Add(a, u(d))) = 9948728
	Z = 8
	*B(p.Add(a, v(u(d))+98)) = b(Z)
	*I(p.Add(a, v(u(d))+80)) = 21
	if F < G {
		goto e
	}
	aa = i(*B(p.Add(a, v(u(d))+107)))
	if aa&1 != 0 {
		goto e
	}
	*I(p.Add(a, v(u(d))+80)) = 22
e:
	ab = 1
	*B(p.Add(a, v(u(d))+103)) = b(ab)
	A = d
	goto d
g:
	ak = j(*U(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4))))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 128, O, 9685386)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	k = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = e
	Q = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+Q)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	t = 15060140
	*I(p.Add(a, v(u(c))+44)) = t
	*B(p.Add(a, v(u(c))+40)) = b(k)
	*I(p.Add(a, v(u(c))+36)) = k
	*I(p.Add(a, v(u(c))+32)) = t
	*I(p.Add(a, v(u(c))+28)) = k
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	R = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(R)
	*H(p.Add(a, v(u(c))+96)) = h(k)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	l = 1
	*B(p.Add(a, v(u(c))+76)) = b(l)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(l)
	*J(p.Add(a, v(u(c))+56)) = e
	S = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if S&4096 != 0 {
		goto i
	}
	w = 3
j:
	*I(p.Add(a, v(u(c))+52)) = w
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = E
	T = m.G1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(T+384)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = V
	*I(p.Add(a, v(u(x))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = ak
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*J(p.Add(a, v(u(c))+112)) = 0
	y = 1
	*B(p.Add(a, v(u(c))+107)) = b(y)
	W = 8
	*B(p.Add(a, v(u(c))+98)) = b(W)
	*B(p.Add(a, v(u(c))+103)) = b(y)
	*I(p.Add(a, v(u(c))+80)) = 10
	*I(p.Add(a, u(c))) = 9928940
	A = c
	goto d
a:
	return 0
i:
	w = l
	goto j
}
func Fn26119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, e, f, g, l, E, n, d, o, q, r, s, F, G, K i
	var t, w, L, x, N, O, y, P, Q, R, z, S, T, A i
	var C, U j
	_ = F
	D = m.G0
	c = D - 176
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 944, 4)))
	if 1023 < u(f) {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 948, 4)))
	if u(l2) <= u(67108864-g) {
		goto d
	}
c:
	l = 0
	Fn52178(m, 4169, l, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	A = 1
e:
	m.G0 = c + 176
	return A
d:
	*I(p.Add(a, v(u(e))+948)) = g + l2
	*I(p.Add(a, v(u(e))+944)) = f + 1
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+148)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 8))) = C
	*I(p.Add(a, v(u(c))+136)) = 919
	n = 0
	*H(p.Add(a, v(u(c))+8)) = h(n)
	d = c + 144
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if o == n {
		goto f
	}
	Fn9058(m, o)
	a = m.M
	*I(p.Add(a, u(d))) = 0
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if q == 0 {
		goto g
	}
	Fn9058(m, q)
	a = m.M
	*I(p.Add(a, v(u(d))+4)) = 0
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if r == 0 {
		goto h
	}
	Fn9058(m, r)
	a = m.M
	*I(p.Add(a, v(u(d))+8)) = 0
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 8))) = 12884901889
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = s
	*B(p.Add(a, v(u(c))+168)) = b(s)
	F = Fn25465(m, c+12, l0, l1, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	K = *I(p.Add(a, v(u(l0))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 940, 4))) = l3
	t = 0
	*I(p.Add(a, v(u(c))+132)) = t
	*B(p.Add(a, v(u(c))+111)) = b(t)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6384, 4)))
	*I(p.Add(a, v(u(l0))+v(k[8]))) = c + 8
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 102, 1))))
	*B(p.Add(a, v(u(c))+110)) = b(L)
	x = Fn24171(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+v(k[8]))) = w
	if x != 0 {
		goto i
	}
	R = *I(p.Add(a, v(u(c))+172))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = R
i:
	z = *I(p.Add(a, u(d)))
	if z == 0 {
		goto j
	}
	Fn9058(m, z)
	a = m.M
	S = *I(p.Add(a, v(u(d))+4))
	Fn9058(m, S)
	a = m.M
	T = *I(p.Add(a, v(u(d))+8))
	Fn9058(m, T)
	a = m.M
j:
	A = x
	goto e
a:
	return 0
b:
	O = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if y == 0 {
		goto k
	}
	Fn9058(m, y)
	a = m.M
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn9058(m, P)
	a = m.M
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn9058(m, Q)
	a = m.M
k:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
}
func Fn26606(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, o, b, q, r, s, t, w, x, y, z, A, C, D, E, f i
	var k, g, l, F, G, H, J, K, c, L, N, O, P, Q, R, S i
	var T, U, h, n, V, W, X, Y, d i
	var Z, aa j
	_ = H
	e = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 116, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 2 {
		d = e
		goto b
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 672, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 1 {
		d = e
		goto b
	}
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 668, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		d = e
		goto b
	}
	f = 0
	k = f
	g = f
	l = f
d:
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 668, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(K+g)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 188, 4)))
	Z = m.T0[N].(func(*base.Module, i) j)(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if Z&4611686018427387904 != 0 {
		goto e
	}
	Fn26607(m, b+14, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if Q != 0 {
		goto c
	}
	R = i(*B(p.Add(a, v(u(b))+14)))
	h = R
f:
	n = l + 1
	V = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 668, 4)))
	X = m.T0[W].(func(*base.Module, i) i)(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if u(n) < u(X) {
		k = h
		g = g + 4
		l = n
		goto d
	}
	d = h
b:
	m.G0 = b + 16
	return d & 1
a:
	return 0
c:
	d = 0
	goto b
e:
	S = *I(p.Add(a, u(c)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 188, 4)))
	aa = m.T0[T].(func(*base.Module, i) j)(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if aa&2305843009213693951 == 0 {
		h = k
		goto f
	}
	goto c
	goto c
}
func Fn26888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var S, c, q, r, b, f, T, s, t, w, U, V, W, x, y, z i
	var g, A, C, X, D, E, Y, l, F, n, d, o, h, G, H, J i
	var K, j, k, L, N, Z, O, aa, P, ab, Q, R, e i
	_ = V
	S = m.G0
	c = S - 16
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if q == 0 {
		goto b
	}
	r = 1
	b = l1
	f = q
g:
	T = Fn9471(m, f, l3)
	a = m.M
	if T != 0 {
		goto h
	}
	s = 8
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b+s)), 0, 4)))
	if t != s {
		y = b
		z = t
		goto i
	}
	w = b
j:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	V = m.T0[U].(func(*base.Module, i, i, i) i)(m, l0, c, l4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if x == 8 {
		w = c
		goto j
	}
	y = c
	z = x
i:
	g = 1
	if l5 == g {
		goto k
	}
	A = 17704448
l:
	C = Fn26889(m, l0, l0, y, l5, z, A, l7, l4, l6, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	if C == l4 {
		e = g
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	if D == 0 {
		e = g
		goto a
	}
	E = D + 1
	if E == 0 {
		e = g
		goto a
	}
	base.MemoryCopy(m, l4, C, E)
	e = g
a:
	m.G0 = c + 16
	return e
b:
	e = 0
	goto a
h:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	if Y != 7 {
		goto e
	}
	l = Fn9478(m, f)
	a = m.M
	if l != 0 {
		goto m
	}
	O = 0
n:
	if O != 0 {
		goto e
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	P = Fn26888(m, l0, aa, 1, l3+r+l, l4, l5, l6, l7)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	if P|(l2^r) == 0 {
		goto f
	}
	e = P
	goto a
c:
	return 0
k:
	A = l0 + 2024
	goto l
f:
	Q = b + 16
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if R != 0 {
		b = Q
		f = R
		goto g
	}
	goto b
e:
	if l2 == 0 {
		goto b
	}
	goto f
m:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if F != 0 {
		goto o
	}
	L = l3
	N = 0
p:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	O = N - Z
	goto n
o:
	n = f + 1
	d = l3
	o = l + -1
	h = F
q:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if h&255 != G {
		j = d
		k = h
		goto d
	}
	if G == 0 {
		j = d
		k = h
		goto d
	}
	if o == 0 {
		j = d
		k = h
		goto d
	}
	H = 1
	J = d + H
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if K != 0 {
		n = n + H
		d = J
		o = o + -1
		h = K
		goto q
	}
	j = J
	k = 0
d:
	L = j
	N = k & 255
	goto p
}
func Fn26904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, A, g, h, b, C, D, k, E, F, c, l, n, G i
	var H, o, J, q, K, L, N, O, P, r, Q, s, R, S, T, V i
	var W, t, X, w, Y, Z, aa, ab, ac, x, ad, ae, af, ag, ah, ai i
	var y, z i
	var aj, ak j
	_, _, _, _ = O, V, aa, af
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 4)))
	if f == d {
		g = d
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = A
b:
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	C = *I(p.Add(a, v(u(e))+68))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 228, 4)))
	k = Fn23912(m, l0, D, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if k == 0 {
		F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6323, 1))))
		return F
	}
	c = k
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 304, 4)))
	if n == 0 {
		goto d
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	H = *I(p.Add(a, v(u(l))+128))
	base.MemoryCopy(m, G, H, n)
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	K = Fn9478(m, o)
	a = m.M
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4)))
	O = m.T0[N].(func(*base.Module, i, i, i, i) i)(m, q, o, K, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Q = *I(p.Add(a, v(u(b))+48))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	R = Fn9478(m, r)
	a = m.M
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 24, 4)))
	V = m.T0[T].(func(*base.Module, i, i, i, i) i)(m, s, r, R, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	t = 1
	X = *I(p.Add(a, v(u(b))+48))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	aj = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 32, 4)))
	aa = m.T0[Z].(func(*base.Module, i, j, i) i)(m, w, aj, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(b))+48))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 4)))
	ak = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 32, 4)))
	af = m.T0[ae].(func(*base.Module, i, j, i) i)(m, x, ak, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn26892(m, l0, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		z = t
		goto e
	}
	y = *I(p.Add(a, u(c)))
	if y != 0 {
		c = y
		goto c
	}
	z = 0
e:
	return z
a:
	return 0
}
func Fn27131(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, c, g, h, b, k, D, E, l, F, G, H, K, d, L, n i
	var o, q, r, N, s, e, O, P, Q, t, R, w, x, y i
	var z, S, f, A j
	C = m.G0
	c = C - 16
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if h == 0 {
		goto f
	}
	b = h
	k = g
g:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if D == 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if E != 255 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 168, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if H != 255 {
		goto a
	}
	d = *I(p.Add(a, v(u(b))+72))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 1))))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 224, 8)))
	q = base.I32_wrap_i64(j(v(z) >> 32))
	r = q & 255
	if o != r {
		goto c
	}
	if q&1 == 0 {
		goto c
	}
	N = *I(p.Add(a, v(u(b))+100))
	if N != base.I32_wrap_i64(z) {
		goto d
	}
a:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if x != 0 {
		b = x
		k = w
		goto g
	}
f:
	y = 1
h:
	m.G0 = c + 16
	return y
b:
	return 0
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 372, 4)))
	if s == 0 {
		goto a
	}
	S = *J(p.Add(a, v(u(d))+56))
	e = 4
	f = 0
i:
	if j(v(S)>>(uint(f)%64))&1 == 0 {
		goto e
	}
	O = *I(p.Add(a, v(u(n))+120))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+e)), 1, 1))))
	if P&4 == 0 {
		goto e
	}
	Q = *I(p.Add(a, v(u(d))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = Q
	t = 0
	Fn52178(m, 3644, t, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	y = t
	goto h
c:
	if o == r {
		goto a
	}
	goto d
e:
	A = f + 1
	if base.I64_extend_i32_u(s) != A {
		e = e + 112
		f = A
		goto i
	}
	goto a
	goto a
}
func Fn27428(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, w, d, h, x, y, k, z, A, e, f, B, C, D, E i
	var F, G, l, H, K, L, n, g, N, o, O, P, q, Q, R, S i
	var T, c i
	var r, s j
	t = m.G0
	b = t - 32
	m.G0 = b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 68, 4)))
	h = 1
	x = Fn26700(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		c = h
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 336, 4)))
	if k == 0 {
		goto c
	}
	z = Fn26702(m, l1, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		c = h
		goto b
	}
c:
	e = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1016, 4))) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 568, 4)))
	if f == 0 {
		goto d
	}
	r = 4294967680
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = r
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 300, 4)))
	*J(p.Add(a, v(u(b))+16)) = r
	D = m.T0[C].(func(*base.Module, i, i, i, i) i)(m, f, b+16, 1, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		c = e
		goto b
	}
d:
	F = Fn26718(m, l1, l0+40, 4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		c = e
		goto b
	}
	l = 1
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	K = Fn26718(m, l1, H, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		c = l
		goto b
	}
	n = d + 144
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if g == 0 {
		goto f
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	s = 4294967680
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = s
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 300, 4)))
	*J(p.Add(a, v(u(b))+8)) = s
	q = 1
	Q = m.T0[P].(func(*base.Module, i, i, i, i) i)(m, o, b+8, q, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		n = g
		goto e
	}
	c = q
b:
	m.G0 = b + 32
	return c
a:
	return 0
f:
	*I(p.Add(a, v(u(l1))+1016)) = 1
	S = Fn26703(m, d, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = S
	goto b
}
func Fn28680(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, l, n, o, q, r, s, b, t, w, x, j, y, d, z i
	var A, B, C, D, E, e, F, G, f i
	_, _ = o, D
	c = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 704, 4)))
	if g == c {
		f = c
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4)))
	if l == 1 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+80)) = 2014
	n = *I(p.Add(a, base.MemoryEA(m, 0, 14841880, 4)))
	o = Fn9465(m, l0+85, n)
	a = m.M
	q = 0
	r = i(*H(p.Add(a, k[9])))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+601)), 0, 2))) = h(r)
	s = *I(p.Add(a, k[10]))
	*I(p.Add(a, v(u(l0))+597)) = s
	return q
c:
	Fn9058(m, b)
	a = m.M
	return 0
b:
	return f
d:
	b = Fn52206(m, g<<2+64, 48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b == 0 {
		f = c
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b + 64
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 884, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = w
	x = *I(p.Add(a, v(u(l0))+704))
	j = Fn52206(m, x<<2+4, 16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = j
	if j == 0 {
		goto c
	}
	d = Fn52206(m, 40, 48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = d
	if d != 0 {
		goto e
	}
	A = *I(p.Add(a, v(u(b))+32))
	Fn9058(m, A)
	a = m.M
	goto c
a:
	return 0
e:
	B = *I(p.Add(a, v(u(l0))+648))
	*I(p.Add(a, v(u(b))+8)) = B
	C = *I(p.Add(a, v(u(l0))+652))
	D = Fn15824(m, d, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = e
	*I(p.Add(a, v(u(b))+36)) = e
	*I(p.Add(a, v(u(b))+24)) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 892, 4))) = b + 53
	*I(p.Add(a, v(u(l0))+848)) = 2
	*I(p.Add(a, v(u(l0))+648)) = e
	F = *I(p.Add(a, v(u(l0))+704))
	*I(p.Add(a, v(u(b))+44)) = F
	G = *I(p.Add(a, v(u(l0))+852))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = G
	f = b
	goto b
}
func Fn28878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, c, d, l, n, o, q, r, s, e, t, w, x, y, z, f i
	var A, C, D, E, F, g, G, H, J, K, L, h, N, O, P i
	var Q j
	k = m.G0
	c = k - 64
	m.G0 = c
	d = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))) = b(d)
	*B(p.Add(a, v(u(c))+36)) = b(d)
	*I(p.Add(a, v(u(c))+32)) = l1
	*B(p.Add(a, v(u(c))+24)) = b(d)
	*B(p.Add(a, v(u(c))+4)) = b(d)
	*I(p.Add(a, u(c))) = l2
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = Fn28912(m, c+32, c, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	E = i(*B(p.Add(a, v(u(c))+24)))
	if E != 1 {
		goto b
	}
	F = i(*B(p.Add(a, v(u(c))+4)))
	if F&1 != 0 {
		goto b
	}
	g = *I(p.Add(a, u(c)))
	if g == 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	m.T0[H].(func(*base.Module, i))(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	K = i(*B(p.Add(a, v(u(c))+56)))
	if K != 1 {
		goto c
	}
	L = i(*B(p.Add(a, v(u(c))+36)))
	if L&1 != 0 {
		goto c
	}
	h = *I(p.Add(a, v(u(c))+32))
	if h == 0 {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	m.T0[O].(func(*base.Module, i))(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	m.G0 = c + 64
	return i(u(n) >> 31)
f:
	q = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if r != 1 {
		goto d
	}
	s = i(*B(p.Add(a, v(u(c))+4)))
	if s&1 != 0 {
		goto d
	}
	e = *I(p.Add(a, u(c)))
	if e == 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	m.T0[w].(func(*base.Module, i))(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))))
	if y != 1 {
		goto e
	}
	z = i(*B(p.Add(a, v(u(c))+36)))
	if z&1 != 0 {
		goto e
	}
	f = *I(p.Add(a, v(u(c))+32))
	if f == 0 {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	m.T0[C].(func(*base.Module, i))(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn29106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var o u
	a := m.M
	var q, c, r, g, s, t, w, x, y, z, A, C, D, h, E, F i
	var G, k, H, K, L, N, d, O, P, Q, e, f, R, S, T, V i
	var l, n j
	_, _, _, _, _, _ = x, F, L, P, S, V
	q = m.G0
	c = q - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l4
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 76, 4)))
	g = r & -2
	if g != 2 {
		goto c
	}
	s = *I(p.Add(a, u(l4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	m.T0[t].(func(*base.Module, i))(m, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+44)) = 0
d:
	z = 78174
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4))), u(z))
	A = 222
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(120), 4))), u(A))
	C = 1
	base.AtomicStore32_8(m, l0, i(137), C)
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if D&15 != 0 {
		goto e
	}
	h = 0
	E = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if E == h {
		goto f
	}
e:
	F = Fn9547(m, l0, 0)
	a = m.M
f:
	G = 9359917
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4))), u(G))
	k = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(120), 4))), u(k))
	base.AtomicStore32_8(m, l0, i(137), k)
	H = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 1))) = b(H)
	*I(p.Add(a, v(u(l0))+112)) = 222
	*I(p.Add(a, v(u(l0))+124)) = 78174
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(c))+32)) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = n
	*J(p.Add(a, v(u(c))+16)) = l
	*J(p.Add(a, v(u(c))+24)) = n
	Fn29107(m, l0, c+16, c+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g == 2 {
		goto b
	}
	L = Fn29103(m, l0+80, c+44)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = l0 + 28
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if O != 0 {
		goto g
	}
	P = Fn9521(m, d, -1)
	a = m.M
b:
	T = 0
	*B(p.Add(a, v(u(l0))+136)) = b(T)
	*I(p.Add(a, v(u(l0))+116)) = 233
	*I(p.Add(a, v(u(l0))+128)) = 78174
	V = Fn9550(m, l0)
	a = m.M
	m.G0 = c + 48
	return
c:
	x = Fn29082(m, l4, l1)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto d
	}
a:
	return
g:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if Q == 0 {
		goto h
	}
	e = l0 + 36
i:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	R = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(f), base.Ui32(f+1)))
	if f != R {
		goto i
	}
	S = Fn9368(m, e, 2147483647)
	a = m.M
h:
	goto b
}
func Fn29762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var K, o, L, q, N, O, r, g, s, P, t, Q, w, x, y, R i
	var b, S, T, z, l, h, A, U, c, V, W, B, C, E, X, e i
	var Y, Z, F, n, k, G, aa, f, ab, ac, H, I i
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as j
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE j
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU d
	_ = N
	K = m.G0
	o = K - 64
	m.G0 = o
	L = m.G0
	q = L - 48
	m.G0 = q
	N = Fn29760(m, l0, l1, l2, l5)
	a = m.M
	O = Fn29759(m, l3, l2)
	a = m.M
	if O == 0 {
	} else {
		ad = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		ae = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		*J(p.Add(a, u(l2))) = ae
		r = 8
		g = l2 + r
		af = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
		s = l3 + r
		ag = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
		*J(p.Add(a, u(g))) = ag
		*J(p.Add(a, u(l3))) = ad
		*J(p.Add(a, u(s))) = af
		P = Fn29759(m, l2, l1)
		a = m.M
		if P == 0 {
		} else {
			ah = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			ai = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l1))) = ai
			t = l1 + 8
			aj = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
			ak = *J(p.Add(a, u(g)))
			*J(p.Add(a, u(t))) = ak
			*J(p.Add(a, u(l2))) = ah
			*J(p.Add(a, u(g))) = aj
			Q = Fn29759(m, l1, l0)
			a = m.M
			if Q == 0 {
			} else {
				al = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				am = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = am
				w = 8
				x = l0 + w
				an = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
				y = l1 + w
				ao = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
				*J(p.Add(a, u(x))) = ao
				*J(p.Add(a, u(l1))) = al
				*J(p.Add(a, u(y))) = an
			}
		}
	}
	m.G0 = q + 48
	R = m.G0
	b = R - 16
	m.G0 = b
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = aF
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, u(b))) = aG
	S = Fn29370(m, b+8, b)
	a = m.M
	if S == 0 {
		aH = *D(p.Add(a, v(u(b))+8))
		aI = *D(p.Add(a, u(b)))
		z = base.F64_lt(aH, aI)
	} else {
		T = Fn29770(m, l4, l3)
		a = m.M
		z = T
	}
	m.G0 = b + 16
	if z == 0 {
	} else {
		ap = *J(p.Add(a, u(l3)))
		aq = *J(p.Add(a, u(l4)))
		*J(p.Add(a, u(l3))) = aq
		l = 8
		h = l3 + l
		ar = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
		A = l4 + l
		as = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
		*J(p.Add(a, u(h))) = as
		*J(p.Add(a, u(l4))) = ap
		*J(p.Add(a, u(A))) = ar
		U = m.G0
		c = U - 16
		m.G0 = c
		aJ = *D(p.Add(a, u(l3)))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aJ
		aK = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		*D(p.Add(a, u(c))) = aK
		V = Fn29370(m, c+l, c)
		a = m.M
		if V == 0 {
			aL = *D(p.Add(a, v(u(c))+8))
			aM = *D(p.Add(a, u(c)))
			B = base.F64_lt(aL, aM)
		} else {
			W = Fn29770(m, l3, l2)
			a = m.M
			B = W
		}
		m.G0 = c + 16
		if B == 0 {
		} else {
			at = *J(p.Add(a, u(l2)))
			au = *J(p.Add(a, u(l3)))
			*J(p.Add(a, u(l2))) = au
			C = 8
			E = l2 + C
			av = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
			aw = *J(p.Add(a, u(h)))
			*J(p.Add(a, u(E))) = aw
			*J(p.Add(a, u(l3))) = at
			*J(p.Add(a, u(h))) = av
			X = m.G0
			e = X - 16
			m.G0 = e
			aN = *D(p.Add(a, u(l2)))
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aN
			aO = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			*D(p.Add(a, u(e))) = aO
			Y = Fn29370(m, e+C, e)
			a = m.M
			if Y == 0 {
				aP = *D(p.Add(a, v(u(e))+8))
				aQ = *D(p.Add(a, u(e)))
				F = base.F64_lt(aP, aQ)
			} else {
				Z = Fn29770(m, l2, l1)
				a = m.M
				F = Z
			}
			m.G0 = e + 16
			if F == 0 {
			} else {
				ax = *J(p.Add(a, u(l1)))
				ay = *J(p.Add(a, u(l2)))
				*J(p.Add(a, u(l1))) = ay
				n = 8
				k = l1 + n
				az = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
				G = l2 + n
				aA = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
				*J(p.Add(a, u(k))) = aA
				*J(p.Add(a, u(l2))) = ax
				*J(p.Add(a, u(G))) = az
				aa = m.G0
				f = aa - 16
				m.G0 = f
				aR = *D(p.Add(a, u(l1)))
				*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = aR
				aS = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				*D(p.Add(a, u(f))) = aS
				ab = Fn29370(m, f+n, f)
				a = m.M
				if ab == 0 {
					aT = *D(p.Add(a, v(u(f))+8))
					aU = *D(p.Add(a, u(f)))
					H = base.F64_lt(aT, aU)
				} else {
					ac = Fn29770(m, l1, l0)
					a = m.M
					H = ac
				}
				m.G0 = f + 16
				if H == 0 {
				} else {
					aB = *J(p.Add(a, u(l0)))
					aC = *J(p.Add(a, u(l1)))
					*J(p.Add(a, u(l0))) = aC
					I = l0 + 8
					aD = *J(p.Add(a, base.MemoryEA(m, v(u(I)), 0, 8)))
					aE = *J(p.Add(a, u(k)))
					*J(p.Add(a, u(I))) = aE
					*J(p.Add(a, u(l1))) = aB
					*J(p.Add(a, u(k))) = aD
				}
			}
		}
	}
	m.G0 = o + 64
	return
}
func Fn30200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, d, o, q, r, e, b, f, s, t, g, w, x, h, c, k i
	var y, z, l i
	var A, B, C, D, E, F, G, H, I, K, L, N, O, P, Q, R j
	n = m.G0
	d = n - 64
	m.G0 = d
	Fn30199(m, l0, l1, l2, l3, l5)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn30197(m, l4, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, u(l3))) = B
	e = 8
	b = l3 + e
	C = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	f = l4 + e
	D = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(b))) = D
	*J(p.Add(a, u(l4))) = A
	*J(p.Add(a, u(f))) = C
	s = Fn30197(m, l3, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	F = *J(p.Add(a, u(l3)))
	*J(p.Add(a, u(l2))) = F
	g = l2 + 8
	G = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	H = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(g))) = H
	*J(p.Add(a, u(l3))) = E
	*J(p.Add(a, u(b))) = G
	w = Fn30197(m, l2, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	I = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	K = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(l1))) = K
	h = 8
	c = l1 + h
	L = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	k = l2 + h
	N = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(c))) = N
	*J(p.Add(a, u(l2))) = I
	*J(p.Add(a, u(k))) = L
	y = Fn30197(m, l1, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	P = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = P
	l = l0 + 8
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	R = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(l))) = R
	*J(p.Add(a, u(l1))) = O
	*J(p.Add(a, u(c))) = Q
b:
	m.G0 = d + 64
	return
a:
	return
}
func Fn30246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, k, l, c, n, L, N, O, P, b, o, Q, R, S, f, q i
	var T, U, V, r, W, X, Y, Z, aa, g, ab, s, t, e, w, x i
	var ac, ad, ae, af, ag, ah, y, ai, z, A, aj, B, C i
	var ak, al, am, an, ao, ap, aq, ar j
	var as, at, E, au, av, F, aw, ax, G, ay, az, H, K, aA d
	_, _, _, _, _, _, _, _, _ = ab, ac, ad, ae, af, ag, ah, ai, aj
	h = Fn29606(m, l3+64, l3+120)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 6
	k = l3 + h<<4
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*J(p.Add(a, u(l2))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = al
	l = 56
	c = l3 + h*l
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+64)), 0, 8))) = an
	n = 72
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+n)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+120)), 0, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+128)), 0, 8))) = ar
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	O = Fn30270(m, l5)
	a = m.M
	P = Fn30271(m, l5)
	a = m.M
	b = Fn30039(m, l5, N, O, P)
	a = m.M
	o = *I(p.Add(a, v(u(l5))+16))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	S = Fn30271(m, l5)
	a = m.M
	f = Fn30039(m, l5, Q, R, S)
	a = m.M
	q = *I(p.Add(a, v(u(l5))+16))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	V = Fn30270(m, l5)
	a = m.M
	r = Fn30039(m, l5, T, U, V)
	a = m.M
	if f != r {
		goto a
	}
	W = *I(p.Add(a, v(u(l5))+16))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	Y = Fn30271(m, l5)
	a = m.M
	Z = Fn30270(m, l5)
	a = m.M
	aa = Fn30039(m, l5, X, Y, Z)
	a = m.M
	if aa*b != -1 {
		goto b
	}
	g = 1
	ab = base.B2i32(b == g)
	if b == g {
		goto c
	}
	s = g
d:
	*I(p.Add(a, v(u(l2))+88)) = s
	if b == g {
		goto e
	}
	t = 2
f:
	*I(p.Add(a, v(u(l2))+32)) = t
	return
a:
	if r*f == -1 {
		goto g
	}
	ai = base.B2i32(b == -1)
	if b == -1 {
		goto h
	}
	z = 2
i:
	*I(p.Add(a, v(u(l2))+88)) = z
	if b == -1 {
		goto j
	}
	A = 1
k:
	*I(p.Add(a, v(u(l2))+32)) = A
	return
b:
	if b != 0 {
		goto a
	}
	e = 2
	w = Fn30268(m, l0, e)
	a = m.M
	as = *D(p.Add(a, u(l2)))
	at = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	E = base.F64_sub(as, at)
	au = *D(p.Add(a, v(u(l2))+8))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 8)))
	F = base.F64_sub(au, av)
	*D(p.Add(a, v(u(l2))+80)) = base.F64_add(base.F64_mul(E, E), base.F64_mul(F, F))
	x = Fn30268(m, l1, e)
	a = m.M
	aw = *D(p.Add(a, u(l2)))
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	G = base.F64_sub(aw, ax)
	ay = *D(p.Add(a, v(u(l2))+8))
	az = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
	H = base.F64_sub(ay, az)
	K = base.F64_add(base.F64_mul(G, G), base.F64_mul(H, H))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 136, 8))) = K
	aA = *D(p.Add(a, v(u(l2))+80))
	if base.F64_lt(aA, K) == 0 {
		goto l
	}
	ac = Fn30268(m, l1, 1)
	a = m.M
	ad = Fn30268(m, l1, e)
	a = m.M
	ae = Fn30268(m, l0, e)
	a = m.M
m:
	y = 4
	*I(p.Add(a, v(u(l2))+88)) = y
	*I(p.Add(a, v(u(l2))+32)) = y
	return
c:
	s = 2
	goto d
e:
	t = 1
	goto f
l:
	af = Fn30268(m, l0, 1)
	a = m.M
	ag = Fn30268(m, l0, e)
	a = m.M
	ah = Fn30268(m, l1, e)
	a = m.M
	goto m
g:
	aj = base.B2i32(f == -1)
	if f == -1 {
		goto n
	}
	B = 2
o:
	*I(p.Add(a, v(u(l2))+88)) = B
	if f == -1 {
		goto p
	}
	C = 1
q:
	*I(p.Add(a, v(u(l2))+32)) = C
	return
h:
	z = 1
	goto i
j:
	A = 2
	goto k
n:
	B = 1
	goto o
p:
	C = 2
	goto q
}
func Fn30966(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var b, B, w, C, l, D, E, f, F i
	var G, H, K, L j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = F
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	b = Fn30968(m, g+12, k, i(u(k)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn30978(m, b, w, (C-w)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn30977(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, D-l)
	a = m.M
h:
	E = *I(p.Add(a, v(u(l0))+8))
	f = E
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn30967(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var b, B, w, C, l, D, E, f, F i
	var G, H, K, L j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = F
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	b = Fn30968(m, g+12, k, i(u(k)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn30978(m, b, w, (C-w)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn30977(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, D-l)
	a = m.M
h:
	E = *I(p.Add(a, v(u(l0))+8))
	f = E
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn30996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var W, b, X, Y, o, t, Z, c, q, f, w, x, y, z, aa, ab i
	var ac, ad, A, ae, g, B, C, D, E, af, ag, ah, r, ai, e, h i
	var F, k, G, H, K, L, aj, N, s, ak, al, am, O, an, d, ao i
	var l, ap i
	var aq, P, Q, ar, as, at, R, au, av, aw, ax, ay, az, n, S, T j
	var U, V j
	_ = ap
	W = m.G0
	b = W - 96
	m.G0 = b
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if X != Y {
		P = *J(p.Add(a, u(l1)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = P
		Q = *J(p.Add(a, u(l2)))
		*J(p.Add(a, v(u(b))+32)) = Q
		*J(p.Add(a, v(u(b))+40)) = P
		*J(p.Add(a, v(u(b))+80)) = Q
		o = b + 40
		t = 32
		Z = m.G0
		c = Z - t
		m.G0 = c
		q = Fn30985(m, b+t, o)
		a = m.M
		if q < 2 {
		} else {
			f = i(u(q+-2) >> 1)
			for {
				if f < 0 {
					break
				}
				ar = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = ar
				Fn30990(m, c+16, o, f)
				a = m.M
				as = *J(p.Add(a, v(u(c))+24))
				*J(p.Add(a, v(u(c))+8)) = as
				at = *J(p.Add(a, v(u(c))+16))
				*J(p.Add(a, u(c))) = at
				Fn31010(m, c+8, l4, q, c)
				a = m.M
				f = f + -1
				continue
				break
			}
		}
		m.G0 = c + 32
		w = *I(p.Add(a, v(u(l2))+4))
		x = *I(p.Add(a, v(u(l1))+4))
		if w != x {
			y = *I(p.Add(a, u(l2)))
			z = *I(p.Add(a, u(l1)))
			aa = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
			ab = base.I32_div_s(w-aa, i(168))
			ac = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
			ad = base.I32_div_s(x-ac, i(-168))
			A = i(u(y-z)>>2)*24 + ab + ad
		} else {
			A = 0
		}
		R = *J(p.Add(a, u(l2)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = R
		ae = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
		g = base.I32_wrap_i64(j(v(R) >> 32))
		for {
			if g == ae {
				break
			}
			B = *I(p.Add(a, v(u(l1))+4))
			C = 44
			D = g + C
			E = B + C
			af = Fn29683(m, D, E)
			a = m.M
			if af == 0 {
				ag = Fn29684(m, D, E)
				a = m.M
				if ag != 0 {
					ah = Fn31003(m, g, B)
					a = m.M
					r = ah
				} else {
					r = 0
				}
			} else {
				r = 1
			}
			if r == 0 {
			} else {
				ai = m.G0
				e = ai - 176
				m.G0 = e
				h = *I(p.Add(a, v(u(l1))+4))
				F = e + 168
				k = *I(p.Add(a, v(u(l0))+4))
				G = k + 16
				au = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = au
				av = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 8))) = av
				H = k + 24
				base.MemoryCopy(m, e+8, H, i(144))
				K = h + 16
				aw = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
				*J(p.Add(a, u(G))) = aw
				ax = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
				*J(p.Add(a, v(u(k))+8)) = ax
				L = h + 24
				base.MemoryCopy(m, H, L, i(144))
				ay = *J(p.Add(a, u(F)))
				*J(p.Add(a, u(K))) = ay
				az = *J(p.Add(a, v(u(e))+160))
				*J(p.Add(a, v(u(h))+8)) = az
				base.MemoryCopy(m, L, e+8, i(144))
				m.G0 = e + 176
				n = *J(p.Add(a, u(l1)))
				*J(p.Add(a, v(u(b))+72)) = n
				*J(p.Add(a, v(u(b))+64)) = n
				*J(p.Add(a, v(u(b))+24)) = n
				*J(p.Add(a, v(u(b))+16)) = n
				Fn31010(m, b+24, l4, A, b+16)
				a = m.M
			}
			aj = *I(p.Add(a, v(u(l0))+4))
			N = aj + 168
			*I(p.Add(a, v(u(l0))+4)) = N
			s = *I(p.Add(a, u(l0)))
			ak = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
			if N-ak != 4032 {
			} else {
				*I(p.Add(a, u(l0))) = s + 4
				al = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
				*I(p.Add(a, v(u(l0))+4)) = al
			}
			am = *I(p.Add(a, v(u(l0))+4))
			g = am
			continue
			break
		}
		S = *J(p.Add(a, u(l1)))
		*J(p.Add(a, v(u(b))+56)) = S
		T = *J(p.Add(a, u(l2)))
		*J(p.Add(a, u(b))) = T
		*J(p.Add(a, v(u(b))+8)) = S
		*J(p.Add(a, v(u(b))+48)) = T
		O = b + 8
		an = m.G0
		d = an - 32
		m.G0 = d
		ao = Fn30985(m, b, O)
		a = m.M
		l = ao
		for {
			if 1 < l {
				U = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = U
				V = *J(p.Add(a, u(b)))
				*J(p.Add(a, u(d))) = V
				*J(p.Add(a, v(u(d))+8)) = U
				*J(p.Add(a, v(u(d))+16)) = V
				Fn31012(m, d+8, d, l4, l)
				a = m.M
				ap = Fn30987(m, b)
				a = m.M
				l = l + -1
				continue
			}
			break
			break
		}
		m.G0 = d + 32
	} else {
		aq = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = aq
	}
	m.G0 = b + 96
	return
}
func Fn31088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, d, C, r, s, D, c, e, E, l, n, F, f, G, H, K i
	var t, L, N, O, P, Q, g, R, S, T, U, V, W, X, Y, Z i
	var aa, ab, w, h, ac, x, k, y, ad, o, q, ae, z i
	var af j
	_ = Y
	A = m.G0
	d = A - 80
	m.G0 = d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	Fn31805(m, l4, C)
	a = m.M
	*I(p.Add(a, u(l4))) = l4 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 8))) = 0
	r = 4
	s = d + 64
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	c = D
e:
	if c == l3+r {
		goto f
	}
	e = c + 16
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	l = l2 + 4
	n = Fn31806(m, l2, e, E, l)
	a = m.M
	if n == l {
		goto g
	}
	F = Fn31465(m, e, n+16)
	a = m.M
	if F == 0 {
		f = n
		goto h
	}
g:
	f = l
h:
	if f != l2+r {
		goto i
	}
	t = 0
j:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	switch L {
	case 0:
		goto k
	case 1:
		goto l
	default:
		g = t
	}
c:
	R = *I(p.Add(a, u(e)))
	if g&1 == base.B2i32(R == 0) {
		goto a
	}
	S = Fn31796(m, d, c+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	V = g & base.B2i32(U == 1)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 1))) = b(V)
	W = Fn30633(m, l4, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	Y = Fn31797(m, W, S)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	ac = m.G0
	x = 16
	k = ac - x
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = s
	Fn31816(m, k+12)
	a = m.M
	m.G0 = k + x
a:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if y == 0 {
		goto m
	}
	ad = Fn31424(m, y)
	a = m.M
	z = ad
n:
	c = z
	goto e
f:
	m.G0 = d + 80
	return
i:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 1))))
	if G&1 != 0 {
		goto a
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 29, 1))))
	if H&1 != 0 {
		goto a
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 30, 1))))
	t = K
	goto j
l:
	P = Fn31795(m, c+40, l1, l0, l5)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	g = base.B2i32(0 < P)
	goto c
k:
	N = Fn31795(m, c+40, l0, l1, l5)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		g = base.B2i32(0 < N)
		goto c
	}
b:
	return
d:
	aa = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ab = m.G0
	w = 16
	h = ab - w
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = s
	Fn31816(m, h+12)
	a = m.M
	m.G0 = h + w
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto b
m:
	o = c
o:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if o != ae {
		o = q
		goto o
	}
	z = q
	goto n
}
func Fn31174(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var b, B, w, C, l, D, E, f, F i
	var G, H, K, L j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = F
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	b = Fn31176(m, g+12, k, i(u(k)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn31186(m, b, w, (C-w)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn31185(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, D-l)
	a = m.M
h:
	E = *I(p.Add(a, v(u(l0))+8))
	f = E
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn31175(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var b, B, w, C, l, D, E, f, F i
	var G, H, K, L j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = F
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	b = Fn31176(m, g+12, k, i(u(k)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn31186(m, b, w, (C-w)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn31185(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, D-l)
	a = m.M
h:
	E = *I(p.Add(a, v(u(l0))+8))
	f = E
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn31678(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var b, B, w, C, l, D, E, f, F i
	var G, H, K, L j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = F
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	b = Fn31680(m, g+12, k, i(u(k)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn31690(m, b, w, (C-w)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn31689(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, D-l)
	a = m.M
h:
	E = *I(p.Add(a, v(u(l0))+8))
	f = E
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn31679(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var b, B, w, C, l, D, E, f, F i
	var G, H, K, L j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = F
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	b = Fn31680(m, g+12, k, i(u(k)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn31690(m, b, w, (C-w)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn31689(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, D-l)
	a = m.M
h:
	E = *I(p.Add(a, v(u(l0))+8))
	f = E
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn31702(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, R, S, T, o, U, q, r, V, W, s, t, w, X, Y i
	var x, y, z, Z, aa, A, B, C, ab, ac, D, f, ad, h, ae, af i
	var g, E, F, G, ag, H, K, L, N, ah, O, P, ai, aj, k, l i
	var d, e, ak, al, n, am, c, an, ao, ap i
	var aq j
	Q = m.G0
	b = Q - 32
	m.G0 = b
	R = Fn31677(m, l0)
	a = m.M
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = R - (S + T)
	if u(l1) <= u(o) {
		goto b
	}
	Fn31785(m, l0, l1-o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
b:
	q = b + 24
	r = *I(p.Add(a, v(u(l0))+4))
	V = *I(p.Add(a, v(u(l0))+16))
	W = *I(p.Add(a, v(u(l0))+20))
	s = V + W
	t = base.I32_div_u_s(s, i(170))
	w = r + t<<2
	X = *I(p.Add(a, v(u(l0))+8))
	if X != r {
		goto d
	}
	x = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = x
	*I(p.Add(a, u(q))) = w
	y = b + 8
	z = *I(p.Add(a, v(u(l0))+4))
	Z = *I(p.Add(a, v(u(l0))+16))
	aa = *I(p.Add(a, v(u(l0))+20))
	A = Z + aa
	B = base.I32_div_u_s(A, i(170))
	C = z + B<<2
	ab = *I(p.Add(a, v(u(l0))+8))
	if ab != z {
		goto f
	}
	D = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = D
	*I(p.Add(a, u(y))) = C
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = aq
	f = b + 16
	if l1 == 0 {
		goto h
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	h = *I(p.Add(a, u(f)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	af = base.I32_div_s(ad-ae, i(24))
	g = af + l1
	if g < 1 {
		goto i
	}
	E = 170
	F = base.I32_div_u_s(g, E)
	G = h + F<<2
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	O = ag + (g-F*E)*24
	P = G
j:
	*I(p.Add(a, v(u(f))+4)) = O
	*I(p.Add(a, u(f))) = P
h:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	aj = *I(p.Add(a, v(u(b))+24))
	k = *I(p.Add(a, v(u(b))+20))
	l = *I(p.Add(a, v(u(b))+16))
	d = aj
	e = ai
a:
	if e == k {
		goto k
	}
	ak = base.B2i32(d == l)
	if ak == 0 {
		goto l
	}
	n = k
m:
	am = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	c = e
n:
	if c == n {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10843180
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = am
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = 10843264
	c = c + 24
	goto n
c:
	return
d:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = Y + (s-t*170)*24
	goto e
f:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	D = ac + (A-B*170)*24
	goto g
i:
	H = 169 - g
	K = 170
	L = base.I32_div_u_s(H, K)
	N = h - L<<2
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = (L*K-H)*24 + ah + 4056
	P = N
	goto j
k:
	m.G0 = b + 32
	return
l:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = al + 4080
	goto m
o:
	an = *I(p.Add(a, v(u(l0))+20))
	ao = base.I32_div_s(n-e, i(24))
	*I(p.Add(a, v(u(l0))+20)) = an + ao
	if d == l {
		d = l
		e = k
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	d = d + 4
	e = ap
	goto a
}
func Fn31754(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var b, B, w, C, l, D, E, f, F i
	var G, H, K, L j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = F
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	b = Fn31756(m, g+12, k, i(u(k)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn31766(m, b, w, (C-w)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn31765(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, D-l)
	a = m.M
h:
	E = *I(p.Add(a, v(u(l0))+8))
	f = E
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn31755(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var b, B, w, C, l, D, E, f, F i
	var G, H, K, L j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = F
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	b = Fn31756(m, g+12, k, i(u(k)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn31766(m, b, w, (C-w)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn31765(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, D-l)
	a = m.M
h:
	E = *I(p.Add(a, v(u(l0))+8))
	f = E
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn31940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, d, C, r, s, D, c, e, E, l, n, F, f, G, H, K i
	var t, L, N, O, P, Q, g, R, S, T, U, V, W, X, Y, Z i
	var aa, ab, w, h, ac, x, k, y, ad, o, q, ae, z i
	var af j
	_ = Y
	A = m.G0
	d = A - 80
	m.G0 = d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	Fn31805(m, l4, C)
	a = m.M
	*I(p.Add(a, u(l4))) = l4 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 8))) = 0
	r = 4
	s = d + 64
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	c = D
e:
	if c == l3+r {
		goto f
	}
	e = c + 16
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	l = l2 + 4
	n = Fn31806(m, l2, e, E, l)
	a = m.M
	if n == l {
		goto g
	}
	F = Fn31465(m, e, n+16)
	a = m.M
	if F == 0 {
		f = n
		goto h
	}
g:
	f = l
h:
	if f != l2+r {
		goto i
	}
	t = 0
j:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	switch L {
	case 0:
		goto k
	case 1:
		goto l
	default:
		g = t
	}
c:
	R = *I(p.Add(a, u(e)))
	if g&1 == base.B2i32(R == 0) {
		goto a
	}
	S = Fn31796(m, d, c+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	V = g & base.B2i32(U == 1)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 1))) = b(V)
	W = Fn30633(m, l4, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	Y = Fn31797(m, W, S)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	ac = m.G0
	x = 16
	k = ac - x
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = s
	Fn31816(m, k+12)
	a = m.M
	m.G0 = k + x
a:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if y == 0 {
		goto m
	}
	ad = Fn31424(m, y)
	a = m.M
	z = ad
n:
	c = z
	goto e
f:
	m.G0 = d + 80
	return
i:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 1))))
	if G&1 != 0 {
		goto a
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 29, 1))))
	if H&1 != 0 {
		goto a
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 30, 1))))
	t = K
	goto j
l:
	P = Fn32106(m, c+40, l1, l0, l5)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	g = base.B2i32(0 < P)
	goto c
k:
	N = Fn32105(m, c+40, l0, l1, l5)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		g = base.B2i32(0 < N)
		goto c
	}
b:
	return
d:
	aa = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ab = m.G0
	w = 16
	h = ab - w
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = s
	Fn31816(m, h+12)
	a = m.M
	m.G0 = h + w
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto b
m:
	o = c
o:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if o != ae {
		o = q
		goto o
	}
	z = q
	goto n
}
func Fn32412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, d, C, r, s, D, c, e, E, l, n, F, f, G, H, K i
	var t, L, N, O, P, Q, g, R, S, T, U, V, W, X, Y, Z i
	var aa, ab, w, h, ac, x, k, y, ad, o, q, ae, z i
	var af j
	_ = Y
	A = m.G0
	d = A - 80
	m.G0 = d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	Fn31805(m, l4, C)
	a = m.M
	*I(p.Add(a, u(l4))) = l4 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 8))) = 0
	r = 4
	s = d + 64
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	c = D
e:
	if c == l3+r {
		goto f
	}
	e = c + 16
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	l = l2 + 4
	n = Fn31806(m, l2, e, E, l)
	a = m.M
	if n == l {
		goto g
	}
	F = Fn31465(m, e, n+16)
	a = m.M
	if F == 0 {
		f = n
		goto h
	}
g:
	f = l
h:
	if f != l2+r {
		goto i
	}
	t = 0
j:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	switch L {
	case 0:
		goto k
	case 1:
		goto l
	default:
		g = t
	}
c:
	R = *I(p.Add(a, u(e)))
	if g&1 == base.B2i32(R == 0) {
		goto a
	}
	S = Fn31796(m, d, c+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	V = g & base.B2i32(U == 1)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 1))) = b(V)
	W = Fn30633(m, l4, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	Y = Fn31797(m, W, S)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	ac = m.G0
	x = 16
	k = ac - x
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = s
	Fn31816(m, k+12)
	a = m.M
	m.G0 = k + x
a:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if y == 0 {
		goto m
	}
	ad = Fn31424(m, y)
	a = m.M
	z = ad
n:
	c = z
	goto e
f:
	m.G0 = d + 80
	return
i:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 1))))
	if G&1 != 0 {
		goto a
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 29, 1))))
	if H&1 != 0 {
		goto a
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 30, 1))))
	t = K
	goto j
l:
	P = Fn32105(m, c+40, l1, l0, l5)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	g = base.B2i32(0 < P)
	goto c
k:
	N = Fn32106(m, c+40, l0, l1, l5)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		g = base.B2i32(0 < N)
		goto c
	}
b:
	return
d:
	aa = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ab = m.G0
	w = 16
	h = ab - w
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = s
	Fn31816(m, h+12)
	a = m.M
	m.G0 = h + w
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto b
m:
	o = c
o:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if o != ae {
		o = q
		goto o
	}
	z = q
	goto n
}
func Fn32602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, d, C, r, s, D, c, e, E, l, n, F, f, G, H, K i
	var t, L, N, O, P, Q, g, R, S, T, U, V, W, X, Y, Z i
	var aa, ab, w, h, ac, x, k, y, ad, o, q, ae, z i
	var af j
	_ = Y
	A = m.G0
	d = A - 80
	m.G0 = d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	Fn31805(m, l4, C)
	a = m.M
	*I(p.Add(a, u(l4))) = l4 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 8))) = 0
	r = 4
	s = d + 64
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	c = D
e:
	if c == l3+r {
		goto f
	}
	e = c + 16
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	l = l2 + 4
	n = Fn31806(m, l2, e, E, l)
	a = m.M
	if n == l {
		goto g
	}
	F = Fn31465(m, e, n+16)
	a = m.M
	if F == 0 {
		f = n
		goto h
	}
g:
	f = l
h:
	if f != l2+r {
		goto i
	}
	t = 0
j:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	switch L {
	case 0:
		goto k
	case 1:
		goto l
	default:
		g = t
	}
c:
	R = *I(p.Add(a, u(e)))
	if g&1 == base.B2i32(R == 0) {
		goto a
	}
	S = Fn31796(m, d, c+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	V = g & base.B2i32(U == 1)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 1))) = b(V)
	W = Fn30633(m, l4, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	Y = Fn31797(m, W, S)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	ac = m.G0
	x = 16
	k = ac - x
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = s
	Fn31816(m, k+12)
	a = m.M
	m.G0 = k + x
a:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if y == 0 {
		goto m
	}
	ad = Fn31424(m, y)
	a = m.M
	z = ad
n:
	c = z
	goto e
f:
	m.G0 = d + 80
	return
i:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 1))))
	if G&1 != 0 {
		goto a
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 29, 1))))
	if H&1 != 0 {
		goto a
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 30, 1))))
	t = K
	goto j
l:
	P = Fn32721(m, c+40, l1, l0, l5)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	g = base.B2i32(0 < P)
	goto c
k:
	N = Fn32721(m, c+40, l0, l1, l5)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		g = base.B2i32(0 < N)
		goto c
	}
b:
	return
d:
	aa = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ab = m.G0
	w = 16
	h = ab - w
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = s
	Fn31816(m, h+12)
	a = m.M
	m.G0 = h + w
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto b
m:
	o = c
o:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if o != ae {
		o = q
		goto o
	}
	z = q
	goto n
}
func Fn33000(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var b, B, w, C, l, D, E, f, F i
	var G, H, K, L j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = F
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	b = Fn33002(m, g+12, k, i(u(k)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn33012(m, b, w, (C-w)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn33011(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, D-l)
	a = m.M
h:
	E = *I(p.Add(a, v(u(l0))+8))
	f = E
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn33001(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var b, B, w, C, l, D, E, f, F i
	var G, H, K, L j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = F
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	b = Fn33002(m, g+12, k, i(u(k)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn33012(m, b, w, (C-w)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn33011(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, D-l)
	a = m.M
h:
	E = *I(p.Add(a, v(u(l0))+8))
	f = E
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn33028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var W, b, X, Y, o, t, Z, c, q, f, w, x, y, z, aa, ab i
	var ac, ad, A, ae, g, B, C, D, E, af, ag, ah, r, ai, e, h i
	var F, k, G, H, K, L, aj, N, s, ak, al, am, O, an, d, ao i
	var l, ap i
	var aq, P, Q, ar, as, at, R, au, av, aw, ax, ay, az, n, S, T j
	var U, V j
	_ = ap
	W = m.G0
	b = W - 96
	m.G0 = b
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if X != Y {
		P = *J(p.Add(a, u(l1)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = P
		Q = *J(p.Add(a, u(l2)))
		*J(p.Add(a, v(u(b))+32)) = Q
		*J(p.Add(a, v(u(b))+40)) = P
		*J(p.Add(a, v(u(b))+80)) = Q
		o = b + 40
		t = 32
		Z = m.G0
		c = Z - t
		m.G0 = c
		q = Fn33017(m, b+t, o)
		a = m.M
		if q < 2 {
		} else {
			f = i(u(q+-2) >> 1)
			for {
				if f < 0 {
					break
				}
				ar = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = ar
				Fn33022(m, c+16, o, f)
				a = m.M
				as = *J(p.Add(a, v(u(c))+24))
				*J(p.Add(a, v(u(c))+8)) = as
				at = *J(p.Add(a, v(u(c))+16))
				*J(p.Add(a, u(c))) = at
				Fn33042(m, c+8, l4, q, c)
				a = m.M
				f = f + -1
				continue
				break
			}
		}
		m.G0 = c + 32
		w = *I(p.Add(a, v(u(l2))+4))
		x = *I(p.Add(a, v(u(l1))+4))
		if w != x {
			y = *I(p.Add(a, u(l2)))
			z = *I(p.Add(a, u(l1)))
			aa = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
			ab = base.I32_div_s(w-aa, i(168))
			ac = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
			ad = base.I32_div_s(x-ac, i(-168))
			A = i(u(y-z)>>2)*24 + ab + ad
		} else {
			A = 0
		}
		R = *J(p.Add(a, u(l2)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = R
		ae = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
		g = base.I32_wrap_i64(j(v(R) >> 32))
		for {
			if g == ae {
				break
			}
			B = *I(p.Add(a, v(u(l1))+4))
			C = 44
			D = g + C
			E = B + C
			af = Fn29683(m, D, E)
			a = m.M
			if af == 0 {
				ag = Fn29684(m, D, E)
				a = m.M
				if ag != 0 {
					ah = Fn33035(m, g, B)
					a = m.M
					r = ah
				} else {
					r = 0
				}
			} else {
				r = 1
			}
			if r == 0 {
			} else {
				ai = m.G0
				e = ai - 176
				m.G0 = e
				h = *I(p.Add(a, v(u(l1))+4))
				F = e + 168
				k = *I(p.Add(a, v(u(l0))+4))
				G = k + 16
				au = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = au
				av = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 8))) = av
				H = k + 24
				base.MemoryCopy(m, e+8, H, i(144))
				K = h + 16
				aw = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
				*J(p.Add(a, u(G))) = aw
				ax = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
				*J(p.Add(a, v(u(k))+8)) = ax
				L = h + 24
				base.MemoryCopy(m, H, L, i(144))
				ay = *J(p.Add(a, u(F)))
				*J(p.Add(a, u(K))) = ay
				az = *J(p.Add(a, v(u(e))+160))
				*J(p.Add(a, v(u(h))+8)) = az
				base.MemoryCopy(m, L, e+8, i(144))
				m.G0 = e + 176
				n = *J(p.Add(a, u(l1)))
				*J(p.Add(a, v(u(b))+72)) = n
				*J(p.Add(a, v(u(b))+64)) = n
				*J(p.Add(a, v(u(b))+24)) = n
				*J(p.Add(a, v(u(b))+16)) = n
				Fn33042(m, b+24, l4, A, b+16)
				a = m.M
			}
			aj = *I(p.Add(a, v(u(l0))+4))
			N = aj + 168
			*I(p.Add(a, v(u(l0))+4)) = N
			s = *I(p.Add(a, u(l0)))
			ak = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
			if N-ak != 4032 {
			} else {
				*I(p.Add(a, u(l0))) = s + 4
				al = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
				*I(p.Add(a, v(u(l0))+4)) = al
			}
			am = *I(p.Add(a, v(u(l0))+4))
			g = am
			continue
			break
		}
		S = *J(p.Add(a, u(l1)))
		*J(p.Add(a, v(u(b))+56)) = S
		T = *J(p.Add(a, u(l2)))
		*J(p.Add(a, u(b))) = T
		*J(p.Add(a, v(u(b))+8)) = S
		*J(p.Add(a, v(u(b))+48)) = T
		O = b + 8
		an = m.G0
		d = an - 32
		m.G0 = d
		ao = Fn33017(m, b, O)
		a = m.M
		l = ao
		for {
			if 1 < l {
				U = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = U
				V = *J(p.Add(a, u(b)))
				*J(p.Add(a, u(d))) = V
				*J(p.Add(a, v(u(d))+8)) = U
				*J(p.Add(a, v(u(d))+16)) = V
				Fn33044(m, d+8, d, l4, l)
				a = m.M
				ap = Fn33019(m, b)
				a = m.M
				l = l + -1
				continue
			}
			break
			break
		}
		m.G0 = d + 32
	} else {
		aq = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = aq
	}
	m.G0 = b + 96
	return
}
func Fn33120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, d, C, r, s, D, c, e, E, l, n, F, f, G, H, K i
	var t, L, N, O, P, Q, g, R, S, T, U, V, W, X, Y, Z i
	var aa, ab, w, h, ac, x, k, y, ad, o, q, ae, z i
	var af j
	_ = Y
	A = m.G0
	d = A - 80
	m.G0 = d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	Fn33717(m, l4, C)
	a = m.M
	*I(p.Add(a, u(l4))) = l4 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 8))) = 0
	r = 4
	s = d + 64
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	c = D
e:
	if c == l3+r {
		goto f
	}
	e = c + 16
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	l = l2 + 4
	n = Fn31806(m, l2, e, E, l)
	a = m.M
	if n == l {
		goto g
	}
	F = Fn31465(m, e, n+16)
	a = m.M
	if F == 0 {
		f = n
		goto h
	}
g:
	f = l
h:
	if f != l2+r {
		goto i
	}
	t = 0
j:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	switch L {
	case 0:
		goto k
	case 1:
		goto l
	default:
		g = t
	}
c:
	R = *I(p.Add(a, u(e)))
	if g&1 == base.B2i32(R == 0) {
		goto a
	}
	S = Fn33710(m, d, c+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	V = g & base.B2i32(U == 1)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 1))) = b(V)
	W = Fn30573(m, l4, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	Y = Fn33711(m, W, S)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	ac = m.G0
	x = 16
	k = ac - x
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = s
	Fn31816(m, k+12)
	a = m.M
	m.G0 = k + x
a:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if y == 0 {
		goto m
	}
	ad = Fn31424(m, y)
	a = m.M
	z = ad
n:
	c = z
	goto e
f:
	m.G0 = d + 80
	return
i:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 1))))
	if G&1 != 0 {
		goto a
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 29, 1))))
	if H&1 != 0 {
		goto a
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 30, 1))))
	t = K
	goto j
l:
	P = Fn33709(m, c+40, l1, l0, l5)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	g = base.B2i32(0 < P)
	goto c
k:
	N = Fn33709(m, c+40, l0, l1, l5)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		g = base.B2i32(0 < N)
		goto c
	}
b:
	return
d:
	aa = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ab = m.G0
	w = 16
	h = ab - w
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = s
	Fn31816(m, h+12)
	a = m.M
	m.G0 = h + w
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto b
m:
	o = c
o:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if o != ae {
		o = q
		goto o
	}
	z = q
	goto n
}
func Fn33203(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var b, B, w, C, l, D, E, f, F i
	var G, H, K, L j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = F
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	b = Fn33205(m, g+12, k, i(u(k)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn33215(m, b, w, (C-w)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn33214(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, D-l)
	a = m.M
h:
	E = *I(p.Add(a, v(u(l0))+8))
	f = E
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn33204(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var b, B, w, C, l, D, E, f, F i
	var G, H, K, L j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = F
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	b = Fn33205(m, g+12, k, i(u(k)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn33215(m, b, w, (C-w)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn33214(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, D-l)
	a = m.M
h:
	E = *I(p.Add(a, v(u(l0))+8))
	f = E
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn33613(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var b, B, w, C, l, D, E, f, F i
	var G, H, K, L j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = F
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	b = Fn33615(m, g+12, k, i(u(k)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn33625(m, b, w, (C-w)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn33624(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, D-l)
	a = m.M
h:
	E = *I(p.Add(a, v(u(l0))+8))
	f = E
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn33614(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var b, B, w, C, l, D, E, f, F i
	var G, H, K, L j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = F
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	b = Fn33615(m, g+12, k, i(u(k)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn33625(m, b, w, (C-w)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn33624(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, D-l)
	a = m.M
h:
	E = *I(p.Add(a, v(u(l0))+8))
	f = E
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn33630(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, R, S, T, o, U, q, r, V, W, s, t, w, X, Y i
	var x, y, z, Z, aa, A, B, C, ab, ac, D, f, ad, h, ae, af i
	var g, E, F, G, ag, H, K, L, N, ah, O, P, ai, aj, k, l i
	var d, e, ak, al, n, am, c, an, ao, ap i
	var aq j
	Q = m.G0
	b = Q - 32
	m.G0 = b
	R = Fn33612(m, l0)
	a = m.M
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = R - (S + T)
	if u(l1) <= u(o) {
		goto b
	}
	Fn33700(m, l0, l1-o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
b:
	q = b + 24
	r = *I(p.Add(a, v(u(l0))+4))
	V = *I(p.Add(a, v(u(l0))+16))
	W = *I(p.Add(a, v(u(l0))+20))
	s = V + W
	t = base.I32_div_u_s(s, i(170))
	w = r + t<<2
	X = *I(p.Add(a, v(u(l0))+8))
	if X != r {
		goto d
	}
	x = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = x
	*I(p.Add(a, u(q))) = w
	y = b + 8
	z = *I(p.Add(a, v(u(l0))+4))
	Z = *I(p.Add(a, v(u(l0))+16))
	aa = *I(p.Add(a, v(u(l0))+20))
	A = Z + aa
	B = base.I32_div_u_s(A, i(170))
	C = z + B<<2
	ab = *I(p.Add(a, v(u(l0))+8))
	if ab != z {
		goto f
	}
	D = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = D
	*I(p.Add(a, u(y))) = C
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = aq
	f = b + 16
	if l1 == 0 {
		goto h
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	h = *I(p.Add(a, u(f)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	af = base.I32_div_s(ad-ae, i(24))
	g = af + l1
	if g < 1 {
		goto i
	}
	E = 170
	F = base.I32_div_u_s(g, E)
	G = h + F<<2
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	O = ag + (g-F*E)*24
	P = G
j:
	*I(p.Add(a, v(u(f))+4)) = O
	*I(p.Add(a, u(f))) = P
h:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	aj = *I(p.Add(a, v(u(b))+24))
	k = *I(p.Add(a, v(u(b))+20))
	l = *I(p.Add(a, v(u(b))+16))
	d = aj
	e = ai
a:
	if e == k {
		goto k
	}
	ak = base.B2i32(d == l)
	if ak == 0 {
		goto l
	}
	n = k
m:
	am = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	c = e
n:
	if c == n {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10843444
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = am
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = 10843528
	c = c + 24
	goto n
c:
	return
d:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = Y + (s-t*170)*24
	goto e
f:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	D = ac + (A-B*170)*24
	goto g
i:
	H = 169 - g
	K = 170
	L = base.I32_div_u_s(H, K)
	N = h - L<<2
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = (L*K-H)*24 + ah + 4056
	P = N
	goto j
k:
	m.G0 = b + 32
	return
l:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = al + 4080
	goto m
o:
	an = *I(p.Add(a, v(u(l0))+20))
	ao = base.I32_div_s(n-e, i(24))
	*I(p.Add(a, v(u(l0))+20)) = an + ao
	if d == l {
		d = l
		e = k
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	d = d + 4
	e = ap
	goto a
}
func Fn33680(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var b, B, w, C, l, D, E, f, F i
	var G, H, K, L j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = F
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	b = Fn33682(m, g+12, k, i(u(k)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn33692(m, b, w, (C-w)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn33691(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, D-l)
	a = m.M
h:
	E = *I(p.Add(a, v(u(l0))+8))
	f = E
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn33681(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var b, B, w, C, l, D, E, f, F i
	var G, H, K, L j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = F
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	b = Fn33682(m, g+12, k, i(u(k)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn33692(m, b, w, (C-w)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn33691(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, D-l)
	a = m.M
h:
	E = *I(p.Add(a, v(u(l0))+8))
	f = E
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn33890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, d, C, r, s, D, c, e, E, l, n, F, f, G, H, K i
	var t, L, N, O, P, Q, g, R, S, T, U, V, W, X, Y, Z i
	var aa, ab, w, h, ac, x, k, y, ad, o, q, ae, z i
	var af j
	_ = Y
	A = m.G0
	d = A - 80
	m.G0 = d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	Fn33717(m, l4, C)
	a = m.M
	*I(p.Add(a, u(l4))) = l4 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 8))) = 0
	r = 4
	s = d + 64
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	c = D
e:
	if c == l3+r {
		goto f
	}
	e = c + 16
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	l = l2 + 4
	n = Fn31806(m, l2, e, E, l)
	a = m.M
	if n == l {
		goto g
	}
	F = Fn31465(m, e, n+16)
	a = m.M
	if F == 0 {
		f = n
		goto h
	}
g:
	f = l
h:
	if f != l2+r {
		goto i
	}
	t = 0
j:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	switch L {
	case 0:
		goto k
	case 1:
		goto l
	default:
		g = t
	}
c:
	R = *I(p.Add(a, u(e)))
	if g&1 == base.B2i32(R == 0) {
		goto a
	}
	S = Fn33710(m, d, c+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	V = g & base.B2i32(U == 1)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 1))) = b(V)
	W = Fn30573(m, l4, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	Y = Fn33711(m, W, S)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	ac = m.G0
	x = 16
	k = ac - x
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = s
	Fn31816(m, k+12)
	a = m.M
	m.G0 = k + x
a:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if y == 0 {
		goto m
	}
	ad = Fn31424(m, y)
	a = m.M
	z = ad
n:
	c = z
	goto e
f:
	m.G0 = d + 80
	return
i:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 1))))
	if G&1 != 0 {
		goto a
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 29, 1))))
	if H&1 != 0 {
		goto a
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 30, 1))))
	t = K
	goto j
l:
	P = Fn34056(m, c+40, l1, l0, l5)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	g = base.B2i32(0 < P)
	goto c
k:
	N = Fn34055(m, c+40, l0, l1, l5)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		g = base.B2i32(0 < N)
		goto c
	}
b:
	return
d:
	aa = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ab = m.G0
	w = 16
	h = ab - w
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = s
	Fn31816(m, h+12)
	a = m.M
	m.G0 = h + w
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto b
m:
	o = c
o:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if o != ae {
		o = q
		goto o
	}
	z = q
	goto n
}
func Fn34400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, d, C, r, s, D, c, e, E, l, n, F, f, G, H, K i
	var t, L, N, O, P, Q, g, R, S, T, U, V, W, X, Y, Z i
	var aa, ab, w, h, ac, x, k, y, ad, o, q, ae, z i
	var af j
	_ = Y
	A = m.G0
	d = A - 80
	m.G0 = d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	Fn33717(m, l4, C)
	a = m.M
	*I(p.Add(a, u(l4))) = l4 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 8))) = 0
	r = 4
	s = d + 64
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	c = D
e:
	if c == l3+r {
		goto f
	}
	e = c + 16
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	l = l2 + 4
	n = Fn31806(m, l2, e, E, l)
	a = m.M
	if n == l {
		goto g
	}
	F = Fn31465(m, e, n+16)
	a = m.M
	if F == 0 {
		f = n
		goto h
	}
g:
	f = l
h:
	if f != l2+r {
		goto i
	}
	t = 0
j:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	switch L {
	case 0:
		goto k
	case 1:
		goto l
	default:
		g = t
	}
c:
	R = *I(p.Add(a, u(e)))
	if g&1 == base.B2i32(R == 0) {
		goto a
	}
	S = Fn33710(m, d, c+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	V = g & base.B2i32(U == 1)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 1))) = b(V)
	W = Fn30573(m, l4, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	Y = Fn33711(m, W, S)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	ac = m.G0
	x = 16
	k = ac - x
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = s
	Fn31816(m, k+12)
	a = m.M
	m.G0 = k + x
a:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if y == 0 {
		goto m
	}
	ad = Fn31424(m, y)
	a = m.M
	z = ad
n:
	c = z
	goto e
f:
	m.G0 = d + 80
	return
i:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 1))))
	if G&1 != 0 {
		goto a
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 29, 1))))
	if H&1 != 0 {
		goto a
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 30, 1))))
	t = K
	goto j
l:
	P = Fn34055(m, c+40, l1, l0, l5)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	g = base.B2i32(0 < P)
	goto c
k:
	N = Fn34056(m, c+40, l0, l1, l5)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		g = base.B2i32(0 < N)
		goto c
	}
b:
	return
d:
	aa = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ab = m.G0
	w = 16
	h = ab - w
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = s
	Fn31816(m, h+12)
	a = m.M
	m.G0 = h + w
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto b
m:
	o = c
o:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if o != ae {
		o = q
		goto o
	}
	z = q
	goto n
}
func Fn34586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, d, C, r, s, D, c, e, E, l, n, F, f, G, H, K i
	var t, L, N, O, P, Q, g, R, S, T, U, V, W, X, Y, Z i
	var aa, ab, w, h, ac, x, k, y, ad, o, q, ae, z i
	var af j
	_ = Y
	A = m.G0
	d = A - 80
	m.G0 = d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	Fn33717(m, l4, C)
	a = m.M
	*I(p.Add(a, u(l4))) = l4 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 8))) = 0
	r = 4
	s = d + 64
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	c = D
e:
	if c == l3+r {
		goto f
	}
	e = c + 16
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	l = l2 + 4
	n = Fn31806(m, l2, e, E, l)
	a = m.M
	if n == l {
		goto g
	}
	F = Fn31465(m, e, n+16)
	a = m.M
	if F == 0 {
		f = n
		goto h
	}
g:
	f = l
h:
	if f != l2+r {
		goto i
	}
	t = 0
j:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	switch L {
	case 0:
		goto k
	case 1:
		goto l
	default:
		g = t
	}
c:
	R = *I(p.Add(a, u(e)))
	if g&1 == base.B2i32(R == 0) {
		goto a
	}
	S = Fn33710(m, d, c+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	V = g & base.B2i32(U == 1)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 1))) = b(V)
	W = Fn30573(m, l4, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	Y = Fn33711(m, W, S)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	ac = m.G0
	x = 16
	k = ac - x
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = s
	Fn31816(m, k+12)
	a = m.M
	m.G0 = k + x
a:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if y == 0 {
		goto m
	}
	ad = Fn31424(m, y)
	a = m.M
	z = ad
n:
	c = z
	goto e
f:
	m.G0 = d + 80
	return
i:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 1))))
	if G&1 != 0 {
		goto a
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 29, 1))))
	if H&1 != 0 {
		goto a
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 30, 1))))
	t = K
	goto j
l:
	P = Fn34705(m, c+40, l1, l0, l5)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	g = base.B2i32(0 < P)
	goto c
k:
	N = Fn34705(m, c+40, l0, l1, l5)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		g = base.B2i32(0 < N)
		goto c
	}
b:
	return
d:
	aa = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ab = m.G0
	w = 16
	h = ab - w
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = s
	Fn31816(m, h+12)
	a = m.M
	m.G0 = h + w
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto b
m:
	o = c
o:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if o != ae {
		o = q
		goto o
	}
	z = q
	goto n
}
func Fn35364(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var b, B, w, C, l, D, E, f, F i
	var G, H, K, L j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = F
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	b = Fn35366(m, g+12, k, i(u(k)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn35376(m, b, w, (C-w)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn35375(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, D-l)
	a = m.M
h:
	E = *I(p.Add(a, v(u(l0))+8))
	f = E
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn35365(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var b, B, w, C, l, D, E, f, F i
	var G, H, K, L j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = F
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	b = Fn35366(m, g+12, k, i(u(k)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn35376(m, b, w, (C-w)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn35375(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, D-l)
	a = m.M
h:
	E = *I(p.Add(a, v(u(l0))+8))
	f = E
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn35554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var k, l, n, c, o, X, Y, Z, aa, b, q, ab, ac, ad, f, r i
	var ae, af, ag, s, ah, ai, aj, ak, al, g, am, t, w, e, x, y i
	var z, an, ao, ap, A, B, aq, ar, as, C, E, h, F, G, at, H i
	var K, au, L, N i
	var av, aw, ax, ay, az, aA, aB, aC j
	var aD, aE, O, aF, aG, P, aH, aI, Q, aJ, aK, R, S, aL, T, U d
	var V, W d
	_, _, _ = am, at, au
	k = Fn29606(m, l3+64, l3+120)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 6
	l = l3 + k<<4
	av = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, u(l2))) = av
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = aw
	n = 56
	c = l3 + k*n
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8))) = ax
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+64)), 0, 8))) = ay
	o = 72
	az = *J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 8))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 8))) = aA
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+120)), 0, 8))) = aB
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+128)), 0, 8))) = aC
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4)))
	Z = Fn35579(m, l5)
	a = m.M
	aa = Fn35580(m, l5)
	a = m.M
	b = Fn29558(m, Y, Z, aa)
	a = m.M
	q = *I(p.Add(a, v(u(l5))+4))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	ad = Fn35580(m, l5)
	a = m.M
	f = Fn29558(m, ab, ac, ad)
	a = m.M
	r = *I(p.Add(a, v(u(l5))+4))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	ag = Fn35579(m, l5)
	a = m.M
	s = Fn29558(m, ae, af, ag)
	a = m.M
	if f != s {
		goto a
	}
	ah = *I(p.Add(a, v(u(l5))+4))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 12, 4)))
	aj = Fn35580(m, l5)
	a = m.M
	ak = Fn35579(m, l5)
	a = m.M
	al = Fn29558(m, ai, aj, ak)
	a = m.M
	if al*b != -1 {
		goto c
	}
	g = 1
	am = base.B2i32(b == g)
	if b == g {
		goto d
	}
	t = g
e:
	*I(p.Add(a, v(u(l2))+88)) = t
	if b == g {
		goto f
	}
	w = 2
g:
	*I(p.Add(a, v(u(l2))+32)) = w
	return
a:
	if s*f == -1 {
		goto h
	}
	at = base.B2i32(b == -1)
	if b == -1 {
		goto i
	}
	H = 2
j:
	*I(p.Add(a, v(u(l2))+88)) = H
	if b == -1 {
		goto k
	}
	K = 1
l:
	*I(p.Add(a, v(u(l2))+32)) = K
	return
c:
	if b != 0 {
		goto a
	}
	e = 2
	x = Fn35445(m, l0, e)
	a = m.M
	aD = *D(p.Add(a, u(l2)))
	aE = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	O = base.F64_sub(aD, aE)
	aF = *D(p.Add(a, v(u(l2))+8))
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
	P = base.F64_sub(aF, aG)
	*D(p.Add(a, v(u(l2))+80)) = base.F64_add(base.F64_mul(O, O), base.F64_mul(P, P))
	y = Fn35445(m, l1, e)
	a = m.M
	aH = *D(p.Add(a, u(l2)))
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	Q = base.F64_sub(aH, aI)
	aJ = *D(p.Add(a, v(u(l2))+8))
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 8)))
	R = base.F64_sub(aJ, aK)
	S = base.F64_add(base.F64_mul(Q, Q), base.F64_mul(R, R))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 136, 8))) = S
	aL = *D(p.Add(a, v(u(l2))+80))
	if base.F64_lt(aL, S) == 0 {
		goto m
	}
	z = 1
	an = Fn35445(m, l1, z)
	a = m.M
	ao = Fn35445(m, l1, e)
	a = m.M
	ap = Fn35445(m, l0, e)
	a = m.M
	T = Fn30739(m, an, ao, ap, l6)
	a = m.M
	U = d(0)
	A = base.F64_gt(T, U)
	if A|base.F64_lt(T, U) != z {
		goto b
	}
	h = A
n:
	if h != 0 {
		goto o
	}
	F = 1
p:
	*I(p.Add(a, v(u(l2))+88)) = F
	if h != 0 {
		goto q
	}
	G = 2
r:
	*I(p.Add(a, v(u(l2))+32)) = G
s:
	return
d:
	t = 2
	goto e
f:
	w = 1
	goto g
b:
	E = 4
	*I(p.Add(a, v(u(l2))+88)) = E
	*I(p.Add(a, v(u(l2))+32)) = E
	goto s
m:
	B = 1
	aq = Fn35445(m, l0, B)
	a = m.M
	ar = Fn35445(m, l0, e)
	a = m.M
	as = Fn35445(m, l1, e)
	a = m.M
	V = Fn30739(m, aq, ar, as, l6)
	a = m.M
	W = d(0)
	C = base.F64_lt(V, W)
	if base.F64_gt(V, W)|C == B {
		h = C
		goto n
	}
	goto b
o:
	F = 2
	goto p
q:
	G = 1
	goto r
h:
	au = base.B2i32(f == -1)
	if f == -1 {
		goto t
	}
	L = 2
u:
	*I(p.Add(a, v(u(l2))+88)) = L
	if f == -1 {
		goto v
	}
	N = 1
w:
	*I(p.Add(a, v(u(l2))+32)) = N
	return
i:
	H = 1
	goto j
k:
	K = 2
	goto l
t:
	L = 1
	goto u
v:
	N = 2
	goto w
}
func Fn35584(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var b, B, w, C, l, D, E, f, F i
	var G, H, K, L j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = F
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	b = Fn35586(m, g+12, k, i(u(k)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn35596(m, b, w, (C-w)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn35595(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, D-l)
	a = m.M
h:
	E = *I(p.Add(a, v(u(l0))+8))
	f = E
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn35585(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var b, B, w, C, l, D, E, f, F i
	var G, H, K, L j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = F
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	b = Fn35586(m, g+12, k, i(u(k)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn35596(m, b, w, (C-w)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn35595(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, D-l)
	a = m.M
h:
	E = *I(p.Add(a, v(u(l0))+8))
	f = E
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn35763(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var b, B, w, C, l, D, E, f, F i
	var G, H, K, L j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = F
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	b = Fn35765(m, g+12, k, i(u(k)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn35775(m, b, w, (C-w)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn35774(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, D-l)
	a = m.M
h:
	E = *I(p.Add(a, v(u(l0))+8))
	f = E
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn35764(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var b, B, w, C, l, D, E, f, F i
	var G, H, K, L j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = F
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	b = Fn35765(m, g+12, k, i(u(k)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn35775(m, b, w, (C-w)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn35774(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, D-l)
	a = m.M
h:
	E = *I(p.Add(a, v(u(l0))+8))
	f = E
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn35924(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var b, B, w, C, l, D, E, f, F i
	var G, H, K, L j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = F
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	b = Fn35926(m, g+12, k, i(u(k)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn35936(m, b, w, (C-w)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn35935(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, D-l)
	a = m.M
h:
	E = *I(p.Add(a, v(u(l0))+8))
	f = E
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn35925(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var b, B, w, C, l, D, E, f, F i
	var G, H, K, L j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = F
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	b = Fn35926(m, g+12, k, i(u(k)>>2), l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+8))
	Fn35936(m, b, w, (C-w)>>2)
	a = m.M
	G = *J(p.Add(a, u(l0)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = H
	*J(p.Add(a, u(b))) = G
	K = *J(p.Add(a, v(u(l0))+8))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	*J(p.Add(a, v(u(b))+8)) = K
	Fn35935(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, D-l)
	a = m.M
h:
	E = *I(p.Add(a, v(u(l0))+8))
	f = E
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn37985(m *base.Module, l0 int32) {
	a := m.M
	var J, h, n, K, L, N, O, P, Q, o, R, c, q, S, T, r i
	var s, U, t, j, V, W, X, Y, w, f, Z, aa, ab, ac, x, ad i
	var y, g, z, k, l, A, ae, e, af, ag, C, ah, ai, aj, ak, al i
	var am, an, E, F, G, H d
	_, _ = ah, aj
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if J != 0 {
		goto d
	}
	h = l0 + 12
	n = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 44, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn37562(m, h, N<<1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))) = b(Q)
	o = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	c = R
	q = o
e:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if c != S {
		goto f
	}
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 10, 1))) = b(T)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if r == s {
		goto g
	}
	U = m.G0
	t = 16
	j = U - t
	m.G0 = j
	Fn29801(m, r, s, j+15)
	a = m.M
	m.G0 = j + t
	V = *I(p.Add(a, v(u(l0))+12))
	W = *I(p.Add(a, v(u(l0))+16))
	X = 0
	Y = m.G0
	w = 16
	f = Y - w
	m.G0 = f
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 15, 1))) = b(X)
	Fn37989(m, l0, V, W, f+15)
	a = m.M
	Z = i(*B(p.Add(a, v(u(f))+15)))
	m.G0 = f + w
	*B(p.Add(a, v(u(l0))+10)) = b(Z)
g:
	aa = 1
	*B(p.Add(a, v(u(l0))+8)) = b(aa)
d:
	return
a:
	return
f:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 44, 4)))
	x = m.T0[ac].(func(*base.Module, i) i)(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	y = 1
	*B(p.Add(a, v(u(l0))+9)) = b(y)
	if x == y {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	z = 8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 4)))
	l = k + -24
	A = 0
	ae = m.G0
	e = ae - 16
	m.G0 = e
	am = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = am
	an = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*D(p.Add(a, u(e))) = an
	af = Fn29370(m, e+z, e)
	a = m.M
	if af == A {
		C = A
		goto h
	}
	ag = Fn29440(m, g, l)
	a = m.M
	C = ag
h:
	m.G0 = e + 16
	if C != 0 {
		goto b
	}
	E = *D(p.Add(a, v(u(g))+8))
	if base.F64_ne(E, E) != 0 {
		goto c
	}
	F = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	if base.F64_ne(F, F) != 0 {
		goto c
	}
	ah = Fn32201(m, h, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	G = *D(p.Add(a, base.MemoryEA(m, v(u(k+-16)), 0, 8)))
	if base.F64_ne(G, G) != 0 {
		goto b
	}
	H = *D(p.Add(a, base.MemoryEA(m, v(u(k+-8)), 0, 8)))
	if base.F64_ne(H, H) != 0 {
		goto b
	}
	aj = Fn32201(m, h, l)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	al = *I(p.Add(a, u(l0)))
	c = c + 20
	q = al
	goto e
}
func Fn38314(m *base.Module, l0 int32) {
	a := m.M
	var F, h, k, G, H, J, K, L, N, l, O, c, n, P, Q, o i
	var q, R, S, T, U, V, r, e, W, X, Y, Z, s, aa, t, g i
	var j, w, ab, x, f, y, ac, ad, ae, af, ag, ah i
	var z, A, C, E d
	_, _ = ad, af
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if F != 0 {
		goto d
	}
	h = l0 + 12
	k = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 44, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn38315(m, h, J<<1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))) = b(N)
	l = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	c = O
	n = l
e:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if c != P {
		goto f
	}
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 10, 1))) = b(Q)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if o == q {
		goto g
	}
	Fn30375(m, o, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(l0))+12))
	T = *I(p.Add(a, v(u(l0))+16))
	U = 0
	V = m.G0
	r = 16
	e = V - r
	m.G0 = e
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))) = b(U)
	Fn38317(m, l0, S, T, e+15)
	a = m.M
	W = i(*B(p.Add(a, v(u(e))+15)))
	m.G0 = e + r
	*B(p.Add(a, v(u(l0))+10)) = b(W)
g:
	X = 1
	*B(p.Add(a, v(u(l0))+8)) = b(X)
d:
	return
a:
	return
f:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 44, 4)))
	s = m.T0[Z].(func(*base.Module, i) i)(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	t = 1
	*B(p.Add(a, v(u(l0))+9)) = b(t)
	if s == t {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	w = j + -24
	ab = m.G0
	x = 32
	f = ab - x
	m.G0 = f
	y = f + 16
	Fn29839(m, g, y)
	a = m.M
	Fn29839(m, w, f)
	a = m.M
	ac = Fn29840(m, y, f)
	a = m.M
	m.G0 = f + x
	if ac != 0 {
		goto b
	}
	z = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	if base.F64_ne(z, z) != 0 {
		goto c
	}
	A = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	if base.F64_ne(A, A) != 0 {
		goto c
	}
	ad = Fn34160(m, h, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	C = *D(p.Add(a, base.MemoryEA(m, v(u(j+-16)), 0, 8)))
	if base.F64_ne(C, C) != 0 {
		goto b
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(j+-8)), 0, 8)))
	if base.F64_ne(E, E) != 0 {
		goto b
	}
	af = Fn34160(m, h, w)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	ah = *I(p.Add(a, u(l0)))
	c = c + 20
	n = ah
	goto e
}
func Fn38841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ah, h, b, ai, c, aj, ak, al, j, k, l, am, an, n, o, q i
	var ao, ap, r, s, aq, t, w, ar, x, as, d, y, z, A, at, au i
	var B, C, D, av, aw, E, F, ax, G, H, ay, J, az, e, K, L i
	var N, aA, aB, O, P, Q, aC, aD, R, S, aE, T, U, aF, V, aG i
	var f, W, X, Y, aH, aI, Z, aa, ab, aJ, aK, ac, ad, aL, ae, af i
	var aM, ag, aN, g i
	ah = m.G0
	h = 160
	b = ah - h
	m.G0 = b
	ai = m.G0
	c = ai - h
	m.G0 = c
	Fn38843(m, l0, l1, l2)
	a = m.M
	aj = Fn38839(m, l3, l2)
	a = m.M
	if aj == 0 {
		goto b
	}
	base.MemoryCopy(m, c, l2, i(160))
	base.MemoryCopy(m, l2, l3, i(160))
	base.MemoryCopy(m, l3, c, i(160))
	ak = Fn38839(m, l2, l1)
	a = m.M
	if ak == 0 {
		goto b
	}
	base.MemoryCopy(m, c, l1, i(160))
	base.MemoryCopy(m, l1, l2, i(160))
	base.MemoryCopy(m, l2, c, i(160))
	al = Fn38839(m, l1, l0)
	a = m.M
	if al == 0 {
		goto b
	}
	base.MemoryCopy(m, c, l0, i(160))
	base.MemoryCopy(m, l0, l1, i(160))
	base.MemoryCopy(m, l1, c, i(160))
b:
	m.G0 = c + 160
	j = 100
	k = l4 + j
	l = l3 + j
	am = Fn29683(m, k, l)
	a = m.M
	if am == 0 {
		goto k
	}
	d = 1
c:
	if d == 0 {
		goto a
	}
	base.MemoryCopy(m, b, l3, i(160))
	base.MemoryCopy(m, l3, l4, i(160))
	base.MemoryCopy(m, l4, b, i(160))
	y = 100
	z = l3 + y
	A = l2 + y
	at = Fn29683(m, z, A)
	a = m.M
	if at == 0 {
		goto l
	}
	e = 1
d:
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, b, l2, i(160))
	base.MemoryCopy(m, l2, l3, i(160))
	base.MemoryCopy(m, l3, b, i(160))
	K = 100
	L = l2 + K
	N = l1 + K
	aA = Fn29683(m, L, N)
	a = m.M
	if aA == 0 {
		goto m
	}
	f = 1
e:
	if f == 0 {
		goto a
	}
	base.MemoryCopy(m, b, l1, i(160))
	base.MemoryCopy(m, l1, l2, i(160))
	base.MemoryCopy(m, l2, b, i(160))
	W = 100
	X = l1 + W
	Y = l0 + W
	aH = Fn29683(m, X, Y)
	a = m.M
	if aH == 0 {
		goto n
	}
	g = 1
f:
	if g == 0 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, l1, i(160))
	base.MemoryCopy(m, l1, b, i(160))
a:
	m.G0 = b + 160
	return
k:
	an = Fn29684(m, k, l)
	a = m.M
	if an == 0 {
		d = 0
		goto c
	}
	n = 120
	o = l4 + n
	q = l3 + n
	ao = Fn29687(m, o, q)
	a = m.M
	if ao == 0 {
		goto g
	}
	ap = Fn29651(m, l4, l3)
	a = m.M
	if ap == 0 {
		goto g
	}
	r = -1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 96, 4)))
	if 5 < u(s) {
		t = r
		goto o
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(s<<2)), 10889172, 4)))
	t = aq
o:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 96, 4)))
	if 5 < u(w) {
		x = r
		goto p
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(w<<2)), 10889172, 4)))
	x = ar
p:
	d = base.B2i32(t < x)
	goto c
g:
	as = Fn29606(m, o, q)
	a = m.M
	d = as
	goto c
l:
	au = Fn29684(m, z, A)
	a = m.M
	if au == 0 {
		e = 0
		goto d
	}
	B = 120
	C = l3 + B
	D = l2 + B
	av = Fn29687(m, C, D)
	a = m.M
	if av == 0 {
		goto h
	}
	aw = Fn29651(m, l3, l2)
	a = m.M
	if aw == 0 {
		goto h
	}
	E = -1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 96, 4)))
	if 5 < u(F) {
		G = E
		goto q
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(F<<2)), 10889172, 4)))
	G = ax
q:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if 5 < u(H) {
		J = E
		goto r
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(H<<2)), 10889172, 4)))
	J = ay
r:
	e = base.B2i32(G < J)
	goto d
h:
	az = Fn29606(m, C, D)
	a = m.M
	e = az
	goto d
m:
	aB = Fn29684(m, L, N)
	a = m.M
	if aB == 0 {
		f = 0
		goto e
	}
	O = 120
	P = l2 + O
	Q = l1 + O
	aC = Fn29687(m, P, Q)
	a = m.M
	if aC == 0 {
		goto i
	}
	aD = Fn29651(m, l2, l1)
	a = m.M
	if aD == 0 {
		goto i
	}
	R = -1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if 5 < u(S) {
		T = R
		goto s
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(S<<2)), 10889172, 4)))
	T = aE
s:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(U) {
		V = R
		goto t
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(U<<2)), 10889172, 4)))
	V = aF
t:
	f = base.B2i32(T < V)
	goto e
i:
	aG = Fn29606(m, P, Q)
	a = m.M
	f = aG
	goto e
n:
	aI = Fn29684(m, X, Y)
	a = m.M
	if aI == 0 {
		g = 0
		goto f
	}
	Z = 120
	aa = l1 + Z
	ab = l0 + Z
	aJ = Fn29687(m, aa, ab)
	a = m.M
	if aJ == 0 {
		goto j
	}
	aK = Fn29651(m, l1, l0)
	a = m.M
	if aK == 0 {
		goto j
	}
	ac = -1
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(ad) {
		ae = ac
		goto u
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(ad<<2)), 10889172, 4)))
	ae = aL
u:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if 5 < u(af) {
		ag = ac
		goto v
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(af<<2)), 10889172, 4)))
	ag = aM
v:
	g = base.B2i32(ae < ag)
	goto f
j:
	aN = Fn29606(m, aa, ab)
	a = m.M
	g = aN
	goto f
}
func Fn39091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ah, h, b, ai, c, aj, ak, al, j, k, l, am, an, n, o, q i
	var ao, ap, r, s, aq, t, w, ar, x, as, d, y, z, A, at, au i
	var B, C, D, av, aw, E, F, ax, G, H, ay, J, az, e, K, L i
	var N, aA, aB, O, P, Q, aC, aD, R, S, aE, T, U, aF, V, aG i
	var f, W, X, Y, aH, aI, Z, aa, ab, aJ, aK, ac, ad, aL, ae, af i
	var aM, ag, aN, g i
	ah = m.G0
	h = 160
	b = ah - h
	m.G0 = b
	ai = m.G0
	c = ai - h
	m.G0 = c
	Fn39093(m, l0, l1, l2)
	a = m.M
	aj = Fn39089(m, l3, l2)
	a = m.M
	if aj == 0 {
		goto b
	}
	base.MemoryCopy(m, c, l2, i(160))
	base.MemoryCopy(m, l2, l3, i(160))
	base.MemoryCopy(m, l3, c, i(160))
	ak = Fn39089(m, l2, l1)
	a = m.M
	if ak == 0 {
		goto b
	}
	base.MemoryCopy(m, c, l1, i(160))
	base.MemoryCopy(m, l1, l2, i(160))
	base.MemoryCopy(m, l2, c, i(160))
	al = Fn39089(m, l1, l0)
	a = m.M
	if al == 0 {
		goto b
	}
	base.MemoryCopy(m, c, l0, i(160))
	base.MemoryCopy(m, l0, l1, i(160))
	base.MemoryCopy(m, l1, c, i(160))
b:
	m.G0 = c + 160
	j = 100
	k = l4 + j
	l = l3 + j
	am = Fn29683(m, k, l)
	a = m.M
	if am == 0 {
		goto k
	}
	d = 1
c:
	if d == 0 {
		goto a
	}
	base.MemoryCopy(m, b, l3, i(160))
	base.MemoryCopy(m, l3, l4, i(160))
	base.MemoryCopy(m, l4, b, i(160))
	y = 100
	z = l3 + y
	A = l2 + y
	at = Fn29683(m, z, A)
	a = m.M
	if at == 0 {
		goto l
	}
	e = 1
d:
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, b, l2, i(160))
	base.MemoryCopy(m, l2, l3, i(160))
	base.MemoryCopy(m, l3, b, i(160))
	K = 100
	L = l2 + K
	N = l1 + K
	aA = Fn29683(m, L, N)
	a = m.M
	if aA == 0 {
		goto m
	}
	f = 1
e:
	if f == 0 {
		goto a
	}
	base.MemoryCopy(m, b, l1, i(160))
	base.MemoryCopy(m, l1, l2, i(160))
	base.MemoryCopy(m, l2, b, i(160))
	W = 100
	X = l1 + W
	Y = l0 + W
	aH = Fn29683(m, X, Y)
	a = m.M
	if aH == 0 {
		goto n
	}
	g = 1
f:
	if g == 0 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, l1, i(160))
	base.MemoryCopy(m, l1, b, i(160))
a:
	m.G0 = b + 160
	return
k:
	an = Fn29684(m, k, l)
	a = m.M
	if an == 0 {
		d = 0
		goto c
	}
	n = 120
	o = l4 + n
	q = l3 + n
	ao = Fn29687(m, o, q)
	a = m.M
	if ao == 0 {
		goto g
	}
	ap = Fn30112(m, l4, l3)
	a = m.M
	if ap == 0 {
		goto g
	}
	r = -1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 96, 4)))
	if 5 < u(s) {
		t = r
		goto o
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(s<<2)), 10889172, 4)))
	t = aq
o:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 96, 4)))
	if 5 < u(w) {
		x = r
		goto p
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(w<<2)), 10889172, 4)))
	x = ar
p:
	d = base.B2i32(t < x)
	goto c
g:
	as = Fn29606(m, o, q)
	a = m.M
	d = as
	goto c
l:
	au = Fn29684(m, z, A)
	a = m.M
	if au == 0 {
		e = 0
		goto d
	}
	B = 120
	C = l3 + B
	D = l2 + B
	av = Fn29687(m, C, D)
	a = m.M
	if av == 0 {
		goto h
	}
	aw = Fn30112(m, l3, l2)
	a = m.M
	if aw == 0 {
		goto h
	}
	E = -1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 96, 4)))
	if 5 < u(F) {
		G = E
		goto q
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(F<<2)), 10889172, 4)))
	G = ax
q:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if 5 < u(H) {
		J = E
		goto r
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(H<<2)), 10889172, 4)))
	J = ay
r:
	e = base.B2i32(G < J)
	goto d
h:
	az = Fn29606(m, C, D)
	a = m.M
	e = az
	goto d
m:
	aB = Fn29684(m, L, N)
	a = m.M
	if aB == 0 {
		f = 0
		goto e
	}
	O = 120
	P = l2 + O
	Q = l1 + O
	aC = Fn29687(m, P, Q)
	a = m.M
	if aC == 0 {
		goto i
	}
	aD = Fn30112(m, l2, l1)
	a = m.M
	if aD == 0 {
		goto i
	}
	R = -1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if 5 < u(S) {
		T = R
		goto s
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(S<<2)), 10889172, 4)))
	T = aE
s:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(U) {
		V = R
		goto t
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(U<<2)), 10889172, 4)))
	V = aF
t:
	f = base.B2i32(T < V)
	goto e
i:
	aG = Fn29606(m, P, Q)
	a = m.M
	f = aG
	goto e
n:
	aI = Fn29684(m, X, Y)
	a = m.M
	if aI == 0 {
		g = 0
		goto f
	}
	Z = 120
	aa = l1 + Z
	ab = l0 + Z
	aJ = Fn29687(m, aa, ab)
	a = m.M
	if aJ == 0 {
		goto j
	}
	aK = Fn30112(m, l1, l0)
	a = m.M
	if aK == 0 {
		goto j
	}
	ac = -1
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(ad) {
		ae = ac
		goto u
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(ad<<2)), 10889172, 4)))
	ae = aL
u:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if 5 < u(af) {
		ag = ac
		goto v
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(af<<2)), 10889172, 4)))
	ag = aM
v:
	g = base.B2i32(ae < ag)
	goto f
j:
	aN = Fn29606(m, aa, ab)
	a = m.M
	g = aN
	goto f
}
func Fn39408(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, w, x, h, y, j, z, A, C, k, D, e, E, F, G i
	var f, l, n, o, H, J, K, L, N, O, P, Q, g, R, S, T i
	var q, U, V, r, W, c, X, Y, d i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if u(w) < 2 {
		d = 1
		goto b
	}
	h = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if y == 15 {
		d = h
		goto b
	}
	j = 1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, v(u(l0))+8))
	k = Fn30703(m, z, A, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	if k < 1 {
		goto e
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if 246 < u((E+-58)&255) {
		f = j
		goto d
	}
	F = 49
	*B(p.Add(a, u(e))) = b(F)
	f = j
d:
	l = *I(p.Add(a, v(u(l0))+16))
	n = l | f
	*I(p.Add(a, v(u(l0))+16)) = n
	o = 12
	if l&o == o {
		c = n
		goto c
	}
	H = *I(p.Add(a, v(u(l0))+12))
	J = *I(p.Add(a, v(u(l1))+4))
	K = Fn29384(m, H, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto f
	}
	N = *I(p.Add(a, v(u(l0))+12))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	P = Fn29384(m, N, O+-24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto g
	}
f:
	g = *I(p.Add(a, v(u(l0))+4))
	if k < 1 {
		goto h
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))))
	if 245 < u((R+-58)&255) {
		goto i
	}
	S = 48
	*B(p.Add(a, v(u(g))+3)) = b(S)
i:
	T = *I(p.Add(a, v(u(l0))+16))
	q = T | 4
	*I(p.Add(a, v(u(l0))+16)) = q
	c = q
c:
	if c == 15 {
		d = h
		goto b
	}
	X = *I(p.Add(a, v(u(l0))+4))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 9, 1))))
	d = Y ^ 1
b:
	return d & 1
a:
	return 0
e:
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 9, 1))) = b(G)
	f = 2
	goto d
g:
	W = *I(p.Add(a, v(u(l0))+16))
	c = W
	goto c
h:
	U = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 9, 1))) = b(U)
	V = *I(p.Add(a, v(u(l0))+16))
	r = V | 8
	*I(p.Add(a, v(u(l0))+16)) = r
	c = r
	goto c
}
func Fn39433(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, w, x, h, y, j, z, A, C, k, D, e, E, F, G i
	var f, l, n, o, H, J, K, L, N, O, P, Q, g, R, S, T i
	var q, U, V, r, W, c, X, Y, d i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if u(w) < 2 {
		d = 1
		goto b
	}
	h = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if y == 15 {
		d = h
		goto b
	}
	j = 1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, v(u(l0))+8))
	k = Fn30711(m, z, A, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	if k < 1 {
		goto e
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if 246 < u((E+-58)&255) {
		f = j
		goto d
	}
	F = 49
	*B(p.Add(a, u(e))) = b(F)
	f = j
d:
	l = *I(p.Add(a, v(u(l0))+16))
	n = l | f
	*I(p.Add(a, v(u(l0))+16)) = n
	o = 12
	if l&o == o {
		c = n
		goto c
	}
	H = *I(p.Add(a, v(u(l0))+12))
	J = *I(p.Add(a, v(u(l1))+4))
	K = Fn29384(m, H, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto f
	}
	N = *I(p.Add(a, v(u(l0))+12))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	P = Fn29384(m, N, O+-24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto g
	}
f:
	g = *I(p.Add(a, v(u(l0))+4))
	if k < 1 {
		goto h
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))))
	if 245 < u((R+-58)&255) {
		goto i
	}
	S = 48
	*B(p.Add(a, v(u(g))+3)) = b(S)
i:
	T = *I(p.Add(a, v(u(l0))+16))
	q = T | 4
	*I(p.Add(a, v(u(l0))+16)) = q
	c = q
c:
	if c == 15 {
		d = h
		goto b
	}
	X = *I(p.Add(a, v(u(l0))+4))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 9, 1))))
	d = Y ^ 1
b:
	return d & 1
a:
	return 0
e:
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 9, 1))) = b(G)
	f = 2
	goto d
g:
	W = *I(p.Add(a, v(u(l0))+16))
	c = W
	goto c
h:
	U = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 9, 1))) = b(U)
	V = *I(p.Add(a, v(u(l0))+16))
	r = V | 8
	*I(p.Add(a, v(u(l0))+16)) = r
	c = r
	goto c
}
func Fn39540(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, w, x, h, y, j, z, A, C, k, D, e, E, F, G i
	var f, l, n, o, H, J, K, L, N, O, P, Q, g, R, S, T i
	var q, U, V, r, W, c, X, Y, d i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if u(w) < 2 {
		d = 1
		goto b
	}
	h = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if y == 15 {
		d = h
		goto b
	}
	j = 1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, v(u(l0))+8))
	k = Fn29357(m, z, A, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	if k < 1 {
		goto e
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if 246 < u((E+-58)&255) {
		f = j
		goto d
	}
	F = 49
	*B(p.Add(a, u(e))) = b(F)
	f = j
d:
	l = *I(p.Add(a, v(u(l0))+16))
	n = l | f
	*I(p.Add(a, v(u(l0))+16)) = n
	o = 12
	if l&o == o {
		c = n
		goto c
	}
	H = *I(p.Add(a, v(u(l0))+12))
	J = *I(p.Add(a, v(u(l1))+4))
	K = Fn29337(m, H, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto f
	}
	N = *I(p.Add(a, v(u(l0))+12))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	P = Fn29337(m, N, O+-24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto g
	}
f:
	g = *I(p.Add(a, v(u(l0))+4))
	if k < 1 {
		goto h
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))))
	if 245 < u((R+-58)&255) {
		goto i
	}
	S = 48
	*B(p.Add(a, v(u(g))+3)) = b(S)
i:
	T = *I(p.Add(a, v(u(l0))+16))
	q = T | 4
	*I(p.Add(a, v(u(l0))+16)) = q
	c = q
c:
	if c == 15 {
		d = h
		goto b
	}
	X = *I(p.Add(a, v(u(l0))+4))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 9, 1))))
	d = Y ^ 1
b:
	return d & 1
a:
	return 0
e:
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 9, 1))) = b(G)
	f = 2
	goto d
g:
	W = *I(p.Add(a, v(u(l0))+16))
	c = W
	goto c
h:
	U = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 9, 1))) = b(U)
	V = *I(p.Add(a, v(u(l0))+16))
	r = V | 8
	*I(p.Add(a, v(u(l0))+16)) = r
	c = r
	goto c
}
func Fn39565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, w, x, h, y, j, z, A, C, k, D, e, E, F, G i
	var f, l, n, o, H, J, K, L, N, O, P, Q, g, R, S, T i
	var q, U, V, r, W, c, X, Y, d i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if u(w) < 2 {
		d = 1
		goto b
	}
	h = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if y == 15 {
		d = h
		goto b
	}
	j = 1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, v(u(l0))+8))
	k = Fn30373(m, z, A, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	if k < 1 {
		goto e
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if 246 < u((E+-58)&255) {
		f = j
		goto d
	}
	F = 49
	*B(p.Add(a, u(e))) = b(F)
	f = j
d:
	l = *I(p.Add(a, v(u(l0))+16))
	n = l | f
	*I(p.Add(a, v(u(l0))+16)) = n
	o = 12
	if l&o == o {
		c = n
		goto c
	}
	H = *I(p.Add(a, v(u(l0))+12))
	J = *I(p.Add(a, v(u(l1))+4))
	K = Fn29337(m, H, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto f
	}
	N = *I(p.Add(a, v(u(l0))+12))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	P = Fn29337(m, N, O+-24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto g
	}
f:
	g = *I(p.Add(a, v(u(l0))+4))
	if k < 1 {
		goto h
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))))
	if 245 < u((R+-58)&255) {
		goto i
	}
	S = 48
	*B(p.Add(a, v(u(g))+3)) = b(S)
i:
	T = *I(p.Add(a, v(u(l0))+16))
	q = T | 4
	*I(p.Add(a, v(u(l0))+16)) = q
	c = q
c:
	if c == 15 {
		d = h
		goto b
	}
	X = *I(p.Add(a, v(u(l0))+4))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 9, 1))))
	d = Y ^ 1
b:
	return d & 1
a:
	return 0
e:
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 9, 1))) = b(G)
	f = 2
	goto d
g:
	W = *I(p.Add(a, v(u(l0))+16))
	c = W
	goto c
h:
	U = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 9, 1))) = b(U)
	V = *I(p.Add(a, v(u(l0))+16))
	r = V | 8
	*I(p.Add(a, v(u(l0))+16)) = r
	c = r
	goto c
}
func Fn40040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var W, ak, l, al, n, am, an, K, ao, ap, L, X, Y, z, o, A i
	var N, Z, aa, B, q, C, aq, ab, ac, O, P, ar, r, Q, as, at i
	var s, R, au, av, aw, ax, ay i
	var az, aA, aB, aC, aD, aE, ad, f, aF, ae, t, aG, aH, aI, w, aJ d
	var S, e, g, x, aK, aL, aM, y, aN, T, b, E, af, ag, ah, c d
	var aO, F, G, aP, aQ, aR, aS, h, aT, aU, H, J, aV, aW, aX, aY d
	var k, aZ d
	var ai, U, aj, V j
	_, _, _ = ao, av, ax
	W = 0
	ak = m.G0
	l = ak - 32
	m.G0 = l
	al = m.G0
	n = al - 16
	m.G0 = n
	az = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = az
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*D(p.Add(a, u(n))) = aA
	am = Fn29370(m, n+8, n)
	a = m.M
	if am == W {
		K = W
		goto i
	}
	an = Fn37154(m, l2, l3)
	a = m.M
	K = an
i:
	m.G0 = n + 16
	if K != 0 {
		goto f
	}
	ao = Fn32201(m, l5, l2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto e
	}
	aB = *D(p.Add(a, v(u(l2))+8))
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	aD = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	aE = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	f = base.F64_sub(aE, ad)
	aF = *D(p.Add(a, v(u(l3))+8))
	ae = *D(p.Add(a, v(u(l1))+8))
	t = base.F64_sub(aF, ae)
	if base.F64_eq(t, t)&base.F64_eq(f, f) != 0 {
		goto j
	}
	e = base.F64_add(f, t)
a:
	g = base.F64_sub(aC, ad)
	x = base.F64_sub(aB, ae)
	if base.F64_eq(x, x)&base.F64_eq(g, g) != 0 {
		goto k
	}
	b = base.F64_add(g, x)
b:
	E = e
l:
	if base.F64_gt(E, b) == 0 {
		goto m
	}
	E = base.F64_add(E, d(-6.283185307179586))
	goto l
f:
	m.G0 = l + 32
	return K ^ 1
e:
	return 0
j:
	ai = base.I64_reinterpret_f64(t)
	L = base.I32_wrap_i64(j(v(ai) >> 32))
	X = base.I32_wrap_i64(ai)
	if L+-1072693248|X == 0 {
		aG = Fn11980(m, f)
		a = m.M
		e = aG
		goto a
	}
	Y = i(u(L)>>30) & 2
	U = base.I64_reinterpret_f64(f)
	z = Y | base.I32_wrap_i64(j(v(U)>>63))
	o = base.I32_wrap_i64(j(v(U)>>32)) & 2147483647
	if o|base.I32_wrap_i64(U) != 0 {
		goto n
	}
	switch z {
	default:
		S = f
	case 2:
		goto o
	case 3:
		goto p
	}
g:
	e = S
	goto a
n:
	A = L & 2147483647
	if A|X != 0 {
		goto q
	}
	e = base.F64_copysign(d(1.5707963267948966), f)
	goto a
p:
	e = d(-3.141592653589793)
	goto a
o:
	e = d(3.141592653589793)
	goto a
q:
	if A != 2146435072 {
		goto r
	}
	if o == 2146435072 {
		aH = *D(p.Add(a, base.MemoryEA(m, v(u(z<<3)), 9826144, 8)))
		e = aH
		goto a
	}
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(z<<3)), 9826176, 8)))
	S = aJ
	goto g
r:
	if o == 2146435072 {
		goto s
	}
	if u(o) <= u(A+67108864) {
		goto t
	}
s:
	e = base.F64_copysign(d(1.5707963267948966), f)
	goto a
t:
	if Y == 0 {
		goto u
	}
	if u(o+67108864) < u(A) {
		w = d(0)
		goto v
	}
u:
	aI = Fn11980(m, base.F64_abs(base.F64_div(f, t)))
	a = m.M
	w = aI
v:
	switch z {
	default:
		S = w
		goto g
	case 1:
		goto w
	case 2:
		goto x
	case 3:
	}
	e = base.F64_add(base.F64_add(w, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
x:
	e = base.F64_sub(d(3.141592653589793), base.F64_add(w, d(-1.2246467991473532e-16)))
	goto a
w:
	e = base.F64_neg(w)
	goto a
k:
	aj = base.I64_reinterpret_f64(x)
	N = base.I32_wrap_i64(j(v(aj) >> 32))
	Z = base.I32_wrap_i64(aj)
	if N+-1072693248|Z == 0 {
		aK = Fn11980(m, g)
		a = m.M
		b = aK
		goto b
	}
	aa = i(u(N)>>30) & 2
	V = base.I64_reinterpret_f64(g)
	B = aa | base.I32_wrap_i64(j(v(V)>>63))
	q = base.I32_wrap_i64(j(v(V)>>32)) & 2147483647
	if q|base.I32_wrap_i64(V) != 0 {
		goto y
	}
	switch B {
	default:
		T = g
	case 2:
		goto z
	case 3:
		goto A
	}
h:
	b = T
	goto b
y:
	C = N & 2147483647
	if C|Z != 0 {
		goto B
	}
	b = base.F64_copysign(d(1.5707963267948966), g)
	goto b
A:
	b = d(-3.141592653589793)
	goto b
z:
	b = d(3.141592653589793)
	goto b
B:
	if C != 2146435072 {
		goto C
	}
	if q == 2146435072 {
		aL = *D(p.Add(a, base.MemoryEA(m, v(u(B<<3)), 9826144, 8)))
		b = aL
		goto b
	}
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(B<<3)), 9826176, 8)))
	T = aN
	goto h
C:
	if q == 2146435072 {
		goto D
	}
	if u(q) <= u(C+67108864) {
		goto E
	}
D:
	b = base.F64_copysign(d(1.5707963267948966), g)
	goto b
E:
	if aa == 0 {
		goto F
	}
	if u(q+67108864) < u(C) {
		y = d(0)
		goto G
	}
F:
	aM = Fn11980(m, base.F64_abs(base.F64_div(g, x)))
	a = m.M
	y = aM
G:
	switch B {
	default:
		T = y
		goto h
	case 1:
		goto H
	case 2:
		goto I
	case 3:
	}
	b = base.F64_add(base.F64_add(y, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto b
I:
	b = base.F64_sub(d(3.141592653589793), base.F64_add(y, d(-1.2246467991473532e-16)))
	goto b
H:
	b = base.F64_neg(y)
	goto b
m:
	af = base.F64_sub(b, E)
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ab = base.I32_trunc_sat_f64_u(base.F64_ceil(base.F64_div(base.F64_mul(af, base.F64_convert_i32_u(aq)), d(6.283185307179586))))
	ac = 1
	if u(ac) < u(ab) {
		goto J
	}
	O = ac
K:
	ag = base.F64_abs(aD)
	P = O + -1
	ah = b
L:
	if P == 0 {
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = 10841320
	c = base.F64_sub(ah, base.F64_div(af, base.F64_convert_i32_u(O)))
	ar = m.G0
	r = ar - 16
	m.G0 = r
	Q = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(Q) {
		goto N
	}
	if u(Q) < 1044816030 {
		h = d(1)
		goto c
	}
	aO = Fn11982(m, c, d(0))
	a = m.M
	h = aO
c:
	m.G0 = r + 16
	aT = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8))) = base.F64_add(base.F64_mul(ag, h), aT)
	at = m.G0
	s = at - 16
	m.G0 = s
	R = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(R) {
		goto O
	}
	if u(R) < 1045430272 {
		k = c
		goto d
	}
	aU = Fn11985(m, c, d(0), 0)
	a = m.M
	k = aU
d:
	m.G0 = s + 16
	aZ = *D(p.Add(a, v(u(l1))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = base.F64_add(base.F64_mul(ag, k), aZ)
	av = Fn32201(m, l5, l+8)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto e
	}
	P = P + -1
	ah = c
	goto L
J:
	O = ab
	goto K
M:
	ax = Fn32201(m, l5, l3)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto e
	}
	goto f
N:
	if !(u(Q) < 2146435072) {
		h = base.F64_sub(c, c)
		goto c
	}
	as = Fn11984(m, c, r)
	a = m.M
	F = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	G = *D(p.Add(a, u(r)))
	switch as & 3 {
	default:
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	}
	aP = Fn11982(m, G, F)
	a = m.M
	h = aP
	goto c
R:
	aS = Fn11985(m, G, F, 1)
	a = m.M
	h = aS
	goto c
Q:
	aR = Fn11982(m, G, F)
	a = m.M
	h = base.F64_neg(aR)
	goto c
P:
	aQ = Fn11985(m, G, F, 1)
	a = m.M
	h = base.F64_neg(aQ)
	goto c
O:
	if !(u(R) < 2146435072) {
		k = base.F64_sub(c, c)
		goto d
	}
	au = Fn11984(m, c, s)
	a = m.M
	H = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	J = *D(p.Add(a, u(s)))
	switch au & 3 {
	default:
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	}
	aV = Fn11985(m, J, H, 1)
	a = m.M
	k = aV
	goto d
U:
	aY = Fn11982(m, J, H)
	a = m.M
	k = base.F64_neg(aY)
	goto d
T:
	aX = Fn11985(m, J, H, 1)
	a = m.M
	k = base.F64_neg(aX)
	goto d
S:
	aW = Fn11982(m, J, H)
	a = m.M
	k = aW
	goto d
}
func Fn41022(m *base.Module, l0 int32) {
	a := m.M
	var E, R, f, d, F, r, S, l, T, s, U, G, J, t, w, K i
	var c, e, V, L, N, g, j, W, X, x, O, Y, Z, y, n, o i
	var P, aa, z, Q, ab, ac, A, k, q, ad, ae, af, C, D, ag, ah i
	var ai, aj, ak i
	E = 0
	R = m.G0
	f = R - 16
	m.G0 = f
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 14, 2))) = h(E)
	d = E
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, u(l0)))
	S = base.I32_div_s(F-r, i(80))
	if u(S) <= u(d) {
		goto i
	}
	l = r + d*80
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	if T != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 4)))
	if 1 < u(s) {
		goto a
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+14+s)), 0, 1))))
	if U != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l))+24))
	J = F
	t = r
	w = 1
	K = d
	c = G
	e = G
j:
	V = base.I32_div_s(J-t, i(80))
	L = K
k:
	N = L + 1
	if u(N) < u(V) {
		goto l
	}
	g = 0
m:
	j = t + g*80
	W = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 56, 4)))
	if W != s {
		L = g
		goto k
	}
	X = *I(p.Add(a, v(u(j))+24))
	if (base.B2i32(X == e)|w)&1 != 0 {
		goto f
	}
	x = e + -1
	O = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, v(u(l0))+4))
	Z = base.I32_div_s(Y-O, i(80))
	y = Z
	n = O + 48
n:
	if y == 0 {
		goto o
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+-24)), 0, 4)))
	if x < c {
		goto p
	}
	if o < c {
		goto b
	}
	if o <= x {
		goto c
	}
b:
	y = y + -1
	n = n + 80
	goto n
i:
	m.G0 = f + 16
	return
a:
	d = d + 1
	goto h
q:
	aj = *I(p.Add(a, v(u(l))+56))
	ak = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f+14+aj)), 0, 1))) = b(ak)
	goto a
l:
	g = N
	goto m
f:
	if g == d {
		goto q
	}
	ae = *I(p.Add(a, v(u(j))+40))
	switch ae {
	case 0:
		goto r
	case 1:
		goto s
	default:
		C = w
		D = c
	}
g:
	ag = *I(p.Add(a, v(u(l0))+4))
	ah = *I(p.Add(a, u(l0)))
	ai = *I(p.Add(a, v(u(j))+24))
	J = ag
	t = ah
	w = C
	K = g
	c = D
	e = ai
	goto j
o:
	z = c + 1
	Q = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, v(u(l0))+4))
	ac = base.I32_div_s(ab-Q, i(80))
	A = ac
	k = Q + 48
t:
	if A == 0 {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(k+-24)), 0, 4)))
	if e < z {
		goto u
	}
	if q < z {
		goto d
	}
	if q <= e {
		goto e
	}
d:
	A = A + -1
	k = k + 80
	goto t
c:
	P = n + -4
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, u(P))) = aa + 1
	goto b
p:
	if c <= o {
		goto c
	}
	if x < o {
		goto b
	}
	goto c
e:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, u(k))) = ad + 1
	goto d
u:
	if z <= q {
		goto e
	}
	if e < q {
		goto d
	}
	goto e
s:
	C = 0
	D = c
	goto g
r:
	af = *I(p.Add(a, v(u(j))+24))
	C = 1
	D = af
	goto g
}
func Fn41023(m *base.Module, l0 int32) {
	a := m.M
	var q, r, P, h, d, b, j, k, e, A, B, s, t, w, x, f i
	var C, g, c, Q, l, R, S, T, D, n, y, E, F, G, o, U i
	var H, V, J, W, K, z, L, N, O i
	q = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_div_s(P-r, i(80))
	d = q
	b = r + 48
	j = h + 1
	k = q
	e = q
	for {
		if h != k {
			o = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
			U = *I(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 4)))
			if U != 1 {
				z = j
			} else {
				H = 1
				V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				if u(H) < u(V) {
					J = o + H
				} else {
					J = j
				}
				W = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
				if u(W) < 2 {
					K = J
				} else {
					K = j
				}
				z = K
			}
			if e < o {
				L = o
			} else {
				L = e
			}
			if d != 0 {
				N = d
			} else {
				N = k
			}
			if o == z {
				O = N
			} else {
				O = d
			}
			d = O
			b = b + 80
			j = z
			k = k + 1
			e = L
			continue
		}
		break
		break
	}
	A = 0
	B = e + 1
	s = d
	t = h
	w = A
	x = A
	f = B
	for {
		if t == 0 {
			break
		}
		C = s + 1
		g = r + s*80
		c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
		if c == x {
			y = w
			E = x
			F = f
		} else {
			Q = base.B2i32(c == f)
			if c == f {
				l = B
			} else {
				l = f
			}
			R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
			if R != 1 {
				n = l
			} else {
				S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
				if 1 < u(S) {
					n = l
				} else {
					T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
					if u(T) < 2 {
						n = l
					} else {
						if c < e {
							D = c + 1
						} else {
							D = 0
						}
						n = D
					}
				}
			}
			y = w + Q
			E = c
			F = n
		}
		if C == h {
			G = 0
		} else {
			G = C
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4))) = y
		s = G
		t = t + -1
		w = y
		x = E
		f = F
		continue
		break
	}
	return
}
func Fn41106(m *base.Module, l0 int32) {
	a := m.M
	var E, R, f, d, F, r, S, l, T, s, U, G, J, t, w, K i
	var c, e, V, L, N, g, j, W, X, x, O, Y, Z, y, n, o i
	var P, aa, z, Q, ab, ac, A, k, q, ad, ae, af, C, D, ag, ah i
	var ai, aj, ak i
	E = 0
	R = m.G0
	f = R - 16
	m.G0 = f
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 14, 2))) = h(E)
	d = E
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, u(l0)))
	S = base.I32_div_s(F-r, i(80))
	if u(S) <= u(d) {
		goto i
	}
	l = r + d*80
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	if T != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 4)))
	if 1 < u(s) {
		goto a
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+14+s)), 0, 1))))
	if U != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l))+24))
	J = F
	t = r
	w = 1
	K = d
	c = G
	e = G
j:
	V = base.I32_div_s(J-t, i(80))
	L = K
k:
	N = L + 1
	if u(N) < u(V) {
		goto l
	}
	g = 0
m:
	j = t + g*80
	W = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 56, 4)))
	if W != s {
		L = g
		goto k
	}
	X = *I(p.Add(a, v(u(j))+24))
	if (base.B2i32(X == e)|w)&1 != 0 {
		goto f
	}
	x = e + -1
	O = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, v(u(l0))+4))
	Z = base.I32_div_s(Y-O, i(80))
	y = Z
	n = O + 48
n:
	if y == 0 {
		goto o
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+-24)), 0, 4)))
	if x < c {
		goto p
	}
	if o < c {
		goto b
	}
	if o <= x {
		goto c
	}
b:
	y = y + -1
	n = n + 80
	goto n
i:
	m.G0 = f + 16
	return
a:
	d = d + 1
	goto h
q:
	aj = *I(p.Add(a, v(u(l))+56))
	ak = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f+14+aj)), 0, 1))) = b(ak)
	goto a
l:
	g = N
	goto m
f:
	if g == d {
		goto q
	}
	ae = *I(p.Add(a, v(u(j))+40))
	switch ae {
	case 0:
		goto r
	case 1:
		goto s
	default:
		C = w
		D = c
	}
g:
	ag = *I(p.Add(a, v(u(l0))+4))
	ah = *I(p.Add(a, u(l0)))
	ai = *I(p.Add(a, v(u(j))+24))
	J = ag
	t = ah
	w = C
	K = g
	c = D
	e = ai
	goto j
o:
	z = c + 1
	Q = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, v(u(l0))+4))
	ac = base.I32_div_s(ab-Q, i(80))
	A = ac
	k = Q + 48
t:
	if A == 0 {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(k+-24)), 0, 4)))
	if e < z {
		goto u
	}
	if q < z {
		goto d
	}
	if q <= e {
		goto e
	}
d:
	A = A + -1
	k = k + 80
	goto t
c:
	P = n + -4
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, u(P))) = aa + 1
	goto b
p:
	if c <= o {
		goto c
	}
	if x < o {
		goto b
	}
	goto c
e:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, u(k))) = ad + 1
	goto d
u:
	if z <= q {
		goto e
	}
	if e < q {
		goto d
	}
	goto e
s:
	C = 0
	D = c
	goto g
r:
	af = *I(p.Add(a, v(u(j))+24))
	C = 1
	D = af
	goto g
}
func Fn41107(m *base.Module, l0 int32) {
	a := m.M
	var q, r, P, h, d, b, j, k, e, A, B, s, t, w, x, f i
	var C, g, c, Q, l, R, S, T, D, n, y, E, F, G, o, U i
	var H, V, J, W, K, z, L, N, O i
	q = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_div_s(P-r, i(80))
	d = q
	b = r + 48
	j = h + 1
	k = q
	e = q
	for {
		if h != k {
			o = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
			U = *I(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 4)))
			if U != 1 {
				z = j
			} else {
				H = 1
				V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				if u(H) < u(V) {
					J = o + H
				} else {
					J = j
				}
				W = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
				if u(W) < 2 {
					K = J
				} else {
					K = j
				}
				z = K
			}
			if e < o {
				L = o
			} else {
				L = e
			}
			if d != 0 {
				N = d
			} else {
				N = k
			}
			if o == z {
				O = N
			} else {
				O = d
			}
			d = O
			b = b + 80
			j = z
			k = k + 1
			e = L
			continue
		}
		break
		break
	}
	A = 0
	B = e + 1
	s = d
	t = h
	w = A
	x = A
	f = B
	for {
		if t == 0 {
			break
		}
		C = s + 1
		g = r + s*80
		c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
		if c == x {
			y = w
			E = x
			F = f
		} else {
			Q = base.B2i32(c == f)
			if c == f {
				l = B
			} else {
				l = f
			}
			R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
			if R != 1 {
				n = l
			} else {
				S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
				if 1 < u(S) {
					n = l
				} else {
					T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
					if u(T) < 2 {
						n = l
					} else {
						if c < e {
							D = c + 1
						} else {
							D = 0
						}
						n = D
					}
				}
			}
			y = w + Q
			E = c
			F = n
		}
		if C == h {
			G = 0
		} else {
			G = C
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4))) = y
		s = G
		t = t + -1
		w = y
		x = E
		f = F
		continue
		break
	}
	return
}
func Fn41806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, b, o, q, r, g, h, s, c, e, k, t, w, x, y, z i
	var A, l, f, B, C, E, F, G, H, J, K, L, N i
	var O, P d
	var Q, R j
	_, _, _ = y, B, F
	n = m.G0
	b = n - 32
	m.G0 = b
	if l4 == l5 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 4)))
	m.T0[q].(func(*base.Module, i))(m, l5)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	h = *I(p.Add(a, v(u(l4))+4))
	s = base.I32_div_s(g-h, i(24))
	c = h
	e = 0
c:
	if c == g {
		goto b
	}
	if u(s) <= u(e) {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	k = 8
	O = *D(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = O
	P = *D(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = P
	t = *I(p.Add(a, u(l5)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4)))
	m.T0[w].(func(*base.Module, i, i))(m, l5, b+k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = c + 24
	e = e + 1
	goto c
b:
	y = Fn41850(m, l0, l1, l2, l3, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
e:
	m.G0 = b + 32
	return
a:
	return
d:
	A = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	if A != 0 {
		m.ExcPending = 1
		goto a
	}
	l = i(Q)
	m.G0 = b
	f = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = 10891452
	*I(p.Add(a, u(f))) = 0
	B = Fn9026(m, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	F = Fn9042(m, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if E != 2 {
		goto f
	}
	Fn9043(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
f:
	Fn9045(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	K = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		{
			m.ExcTag = u(K)
			m.ExcVals[0] = v(R)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn41812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, b, o, q, r, g, h, s, c, e, k, t, w, x, y, z i
	var A, l, f, B, C, E, F, G, H, J, K, L, N i
	var O, P d
	var Q, R j
	_, _, _ = y, B, F
	n = m.G0
	b = n - 32
	m.G0 = b
	if l4 == l5 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 4)))
	m.T0[q].(func(*base.Module, i))(m, l5)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	h = *I(p.Add(a, v(u(l4))+4))
	s = base.I32_div_s(g-h, i(24))
	c = h
	e = 0
c:
	if c == g {
		goto b
	}
	if u(s) <= u(e) {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	k = 8
	O = *D(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = O
	P = *D(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = P
	t = *I(p.Add(a, u(l5)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4)))
	m.T0[w].(func(*base.Module, i, i))(m, l5, b+k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = c + 24
	e = e + 1
	goto c
b:
	y = Fn41849(m, l0, l1, l2, l3, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
e:
	m.G0 = b + 32
	return
a:
	return
d:
	A = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	if A != 0 {
		m.ExcPending = 1
		goto a
	}
	l = i(Q)
	m.G0 = b
	f = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = 10891352
	*I(p.Add(a, u(f))) = 0
	B = Fn9026(m, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	F = Fn9042(m, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if E != 2 {
		goto f
	}
	Fn9043(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
f:
	Fn9045(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	K = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		{
			m.ExcTag = u(K)
			m.ExcVals[0] = v(R)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn41823(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, y, f, l, z, n, b, e, o, q, A, g, h, B, j, r i
	var C, s, E, t, F, w, x, c i
	var G, H, J, K, L, N, O, P, Q, R, T, U, V, W, X, Y d
	var Z, aa, ab, ac, ad, ae, af, ag d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 228, 4)))
	if k != y {
		goto a
	}
	G = *D(p.Add(a, v(u(l0))+56))
	H = *D(p.Add(a, v(u(l1))+56))
	if base.F64_ne(G, H) != 0 {
		goto a
	}
	J = *D(p.Add(a, v(u(l0))+48))
	K = *D(p.Add(a, v(u(l1))+48))
	if base.F64_gt(base.F64_abs(base.F64_sub(J, K)), d(5e-11)) != 0 {
		goto a
	}
	switch k + -1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
		c = 1
	}
b:
	return c
a:
	return 0
e:
	f = *I(p.Add(a, v(u(l0))+220))
	l = *I(p.Add(a, v(u(l0))+216))
	z = *I(p.Add(a, v(u(l1))+220))
	n = *I(p.Add(a, v(u(l1))+216))
	if f-l != z-n {
		c = 0
		goto b
	}
	b = l
	e = n
f:
	o = base.B2i32(b == f)
	if b == f {
		c = o
		goto b
	}
	q = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if g < q {
		goto g
	}
	h = g
h:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if j < 0 {
		goto i
	}
	r = j
j:
	if h != r {
		w = q
		goto k
	}
	C = *I(p.Add(a, u(b)))
	if g < 0 {
		goto l
	}
	s = b
m:
	E = *I(p.Add(a, u(e)))
	if j < 0 {
		goto n
	}
	t = e
o:
	F = Fn9463(m, s, t, h)
	a = m.M
	w = base.B2i32(F == 0)
k:
	if w == 0 {
		c = o
		goto b
	}
	x = 12
	b = b + x
	e = e + x
	goto f
d:
	T = *D(p.Add(a, v(u(l0))+160))
	U = *D(p.Add(a, v(u(l1))+160))
	if base.F64_ne(T, U) != 0 {
		goto a
	}
	V = *D(p.Add(a, v(u(l0))+168))
	W = *D(p.Add(a, v(u(l1))+168))
	if base.F64_ne(V, W) != 0 {
		goto a
	}
	X = *D(p.Add(a, v(u(l0))+176))
	Y = *D(p.Add(a, v(u(l1))+176))
	if base.F64_ne(X, Y) != 0 {
		goto a
	}
	Z = *D(p.Add(a, v(u(l0))+184))
	aa = *D(p.Add(a, v(u(l1))+184))
	if base.F64_ne(Z, aa) != 0 {
		goto a
	}
	ab = *D(p.Add(a, v(u(l0))+192))
	ac = *D(p.Add(a, v(u(l1))+192))
	if base.F64_ne(ab, ac) != 0 {
		goto a
	}
	ad = *D(p.Add(a, v(u(l0))+200))
	ae = *D(p.Add(a, v(u(l1))+200))
	if base.F64_ne(ad, ae) != 0 {
		c = 0
		goto b
	}
	af = *D(p.Add(a, v(u(l0))+208))
	ag = *D(p.Add(a, v(u(l1))+208))
	c = base.F64_eq(af, ag)
	goto b
c:
	L = *D(p.Add(a, v(u(l0))+160))
	N = *D(p.Add(a, v(u(l1))+160))
	if base.F64_ne(L, N) != 0 {
		goto a
	}
	O = *D(p.Add(a, v(u(l0))+168))
	P = *D(p.Add(a, v(u(l1))+168))
	if base.F64_ne(O, P) != 0 {
		c = 0
		goto b
	}
	Q = *D(p.Add(a, v(u(l0))+176))
	R = *D(p.Add(a, v(u(l1))+176))
	return base.F64_eq(Q, R)
g:
	h = A
	goto h
i:
	r = B
	goto j
l:
	s = C
	goto m
n:
	t = E
	goto o
}
func Fn41853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, b, r, s, t, g, h, w, c, e, k, x, y, z, A, B i
	var C, l, f, n, E, F, G, H, J, K, L, N, O, P, o i
	var Q, R d
	var S, T j
	_, _ = E, H
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 4)))
	m.T0[s].(func(*base.Module, i))(m, l5)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	h = *I(p.Add(a, v(u(l4))+4))
	w = base.I32_div_s(g-h, i(24))
	c = h
	e = 0
c:
	if c == g {
		goto b
	}
	if u(w) <= u(e) {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	k = 8
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = Q
	R = *D(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = R
	x = *I(p.Add(a, u(l5)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 4)))
	m.T0[y].(func(*base.Module, i, i))(m, l5, b+k)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		c = c + 24
		e = e + 1
		goto c
	}
a:
	return 0
b:
	A = Fn41854(m, l0, l1, l2, l3, l5)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	o = A
e:
	m.G0 = b + 32
	return o
d:
	C = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	if C != 0 {
		m.ExcPending = 1
		goto a
	}
	l = i(S)
	m.G0 = b
	f = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = 10891512
	n = 0
	*I(p.Add(a, u(f))) = n
	E = Fn9026(m, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	H = Fn9042(m, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if G != 2 {
		goto f
	}
	Fn9043(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = n
	goto e
f:
	Fn9045(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	N = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		{
			m.ExcTag = u(N)
			m.ExcVals[0] = v(T)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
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
func Fn41855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, b, r, s, t, g, h, w, c, e, k, x, y, z, A, B i
	var C, l, f, n, E, F, G, H, J, K, L, N, O, P, o i
	var Q, R d
	var S, T j
	_, _ = E, H
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 4)))
	m.T0[s].(func(*base.Module, i))(m, l5)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	h = *I(p.Add(a, v(u(l4))+4))
	w = base.I32_div_s(g-h, i(24))
	c = h
	e = 0
c:
	if c == g {
		goto b
	}
	if u(w) <= u(e) {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	k = 8
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = Q
	R = *D(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = R
	x = *I(p.Add(a, u(l5)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 4)))
	m.T0[y].(func(*base.Module, i, i))(m, l5, b+k)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		c = c + 24
		e = e + 1
		goto c
	}
a:
	return 0
b:
	A = Fn41852(m, l0, l1, l2, l3, l5)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	o = A
e:
	m.G0 = b + 32
	return o
d:
	C = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	if C != 0 {
		m.ExcPending = 1
		goto a
	}
	l = i(S)
	m.G0 = b
	f = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = 10891552
	n = 0
	*I(p.Add(a, u(f))) = n
	E = Fn9026(m, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	H = Fn9042(m, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if G != 2 {
		goto f
	}
	Fn9043(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = n
	goto e
f:
	Fn9045(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	N = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		{
			m.ExcTag = u(N)
			m.ExcVals[0] = v(T)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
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
func Fn42077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var K, e, L, N, O, P, Q, R, o, S, T, U, V, W, w, A i
	var B, q, k, r, X, l, x, Y i
	var Z, aa, ab, h, C, ac, ad, f, E, F, c, ae, af, ag, n, ah d
	var y, b, ai, s, t, aj, ak, al, am, g, G d
	var an, H, z j
	_, _ = V, W
	K = m.G0
	e = K - 32
	m.G0 = e
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	L = base.AtomicLoad32_8u(m, i(0), i(18372720))
	if L&1 != 0 {
		goto d
	}
	N = Fn8947(m, 18372720)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if N == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372712, 8))) = 4609753056924675352
	Fn8949(m, 18372720)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
d:
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 8)))
	h = base.F64_sub(ab, Z)
	C = Fn33775(m, aa, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	ac = *D(p.Add(a, v(u(l0))+304))
	ad = *D(p.Add(a, v(u(l0))+296))
	f = base.F64_sub(base.F64_add(ac, ad), C)
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = f
	E = base.F64_abs(f)
	R = 0
	F = *D(p.Add(a, base.MemoryEA(m, 0, 18372712, 8)))
	if base.F64_gt(E, F) == R {
		goto f
	}
	o = Fn41819(m, e+16, -20)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 412316860565
	*I(p.Add(a, v(u(e))+4)) = 573538
	*I(p.Add(a, u(e))) = 245850
	Fn41820(m, o, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
f:
	if base.F64_le(base.F64_abs(base.F64_sub(E, F)), d(1e-10)) != 0 {
		G = d(0)
		goto h
	}
	c = *D(p.Add(a, u(l2)))
	if base.F64_eq(h, h)&base.F64_eq(c, c) != 0 {
		goto i
	}
	b = base.F64_add(c, h)
a:
	X = m.G0
	l = X - 16
	m.G0 = l
	x = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(x) {
		goto j
	}
	if u(x) < 1044816030 {
		g = d(1)
		goto b
	}
	ai = Fn11982(m, f, d(0))
	a = m.M
	g = ai
b:
	m.G0 = l + 16
	G = base.F64_div(base.F64_mul(C, b), g)
h:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = G
	m.G0 = e + 32
	return
g:
	U = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 10891920
	V = Fn8971(m, o+8)
	a = m.M
	W = Fn8959(m, o)
	a = m.M
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto c
i:
	H = base.I64_reinterpret_f64(h)
	w = base.I32_wrap_i64(j(v(H) >> 32))
	A = base.I32_wrap_i64(H)
	if w+-1072693248|A == 0 {
		ae = Fn11980(m, c)
		a = m.M
		b = ae
		goto a
	}
	B = i(u(w)>>30) & 2
	z = base.I64_reinterpret_f64(c)
	q = B | base.I32_wrap_i64(j(v(z)>>63))
	k = base.I32_wrap_i64(j(v(z)>>32)) & 2147483647
	if k|base.I32_wrap_i64(z) != 0 {
		goto k
	}
	switch q {
	default:
		y = c
	case 2:
		goto l
	case 3:
		goto m
	}
e:
	b = y
	goto a
k:
	r = w & 2147483647
	if r|A != 0 {
		goto n
	}
	b = base.F64_copysign(d(1.5707963267948966), c)
	goto a
m:
	b = d(-3.141592653589793)
	goto a
l:
	b = d(3.141592653589793)
	goto a
n:
	if r != 2146435072 {
		goto o
	}
	if k == 2146435072 {
		af = *D(p.Add(a, base.MemoryEA(m, v(u(q<<3)), 9826144, 8)))
		b = af
		goto a
	}
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(q<<3)), 9826176, 8)))
	y = ah
	goto e
o:
	if k == 2146435072 {
		goto p
	}
	if u(k) <= u(r+67108864) {
		goto q
	}
p:
	b = base.F64_copysign(d(1.5707963267948966), c)
	goto a
q:
	if B == 0 {
		goto r
	}
	if u(k+67108864) < u(r) {
		n = d(0)
		goto s
	}
r:
	ag = Fn11980(m, base.F64_abs(base.F64_div(c, h)))
	a = m.M
	n = ag
s:
	switch q {
	default:
		y = n
		goto e
	case 1:
		goto t
	case 2:
		goto u
	case 3:
	}
	b = base.F64_add(base.F64_add(n, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
u:
	b = base.F64_sub(d(3.141592653589793), base.F64_add(n, d(-1.2246467991473532e-16)))
	goto a
t:
	b = base.F64_neg(n)
	goto a
j:
	if !(u(x) < 2146435072) {
		g = base.F64_sub(f, f)
		goto b
	}
	Y = Fn11984(m, f, l)
	a = m.M
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	t = *D(p.Add(a, u(l)))
	switch Y & 3 {
	default:
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	}
	aj = Fn11982(m, t, s)
	a = m.M
	g = aj
	goto b
x:
	am = Fn11985(m, t, s, 1)
	a = m.M
	g = am
	goto b
w:
	al = Fn11982(m, t, s)
	a = m.M
	g = base.F64_neg(al)
	goto b
v:
	ak = Fn11985(m, t, s, 1)
	a = m.M
	g = base.F64_neg(ak)
	goto b
}
func Fn42414(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32, l4 int32) {
	a := m.M
	var L, N, O, P, Q, e, q, R, S, T, g, h, r, y, z, c i
	var k, A, B i
	var U, f, V, l, n, W, X, Y, Z, b, aa, C, o, E, s, F d
	var t, G, H, J, K, w, x d
	L = base.AtomicLoad32_8u(m, i(0), i(18374496))
	if L&1 != 0 {
		goto c
	}
	N = Fn8947(m, 18374496)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == 0 {
		goto c
	}
	U = Fn41901(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	f = base.F64_mul(U, d(30))
	Q = m.G0
	e = Q - 16
	m.G0 = e
	q = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(q) {
		goto f
	}
	if u(q) < 1044816030 {
		b = d(1)
		goto a
	}
	V = Fn11982(m, f, d(0))
	a = m.M
	b = V
a:
	m.G0 = e + 16
	*D(p.Add(a, base.MemoryEA(m, 0, 18374488, 8))) = b
	Fn8949(m, 18374496)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
c:
	T = 0
	aa = *D(p.Add(a, base.MemoryEA(m, 0, 18374488, 8)))
	C = base.F64_div(l1, aa)
	o = d(0.5)
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	s = base.F64_div(base.F64_sub(l2, base.F64_mul(C, o)), E)
	F = base.F64_floor(base.F64_add(s, o))
	g = base.I32_trunc_sat_f64_s(F)
	t = base.F64_div(C, E)
	G = base.F64_floor(base.F64_add(t, o))
	h = base.I32_trunc_sat_f64_s(G)
	H = base.F64_sub(base.F64_neg(t), s)
	J = base.F64_floor(base.F64_add(H, o))
	r = g + h + base.I32_trunc_sat_f64_s(J)
	if r == T {
		c = h
		k = g
		goto d
	}
	K = base.F64_abs(base.F64_sub(J, H))
	w = base.F64_abs(base.F64_sub(G, t))
	x = base.F64_abs(base.F64_sub(F, s))
	if base.F64_ge(w, x) == 0 {
		goto e
	}
	if base.F64_ge(w, K) == 0 {
		goto e
	}
	c = h - r
	k = g
d:
	if c < 0 {
		goto g
	}
	A = 1
	B = 0 - (k + i(u(c+A)>>(uint(A)%32)))
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = B
	return
b:
	return
f:
	if !(u(q) < 2146435072) {
		b = base.F64_sub(f, f)
		goto a
	}
	R = Fn11984(m, f, e)
	a = m.M
	l = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	n = *D(p.Add(a, u(e)))
	switch R & 3 {
	default:
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	}
	W = Fn11982(m, n, l)
	a = m.M
	b = W
	goto a
k:
	Z = Fn11985(m, n, l, 1)
	a = m.M
	b = Z
	goto a
j:
	Y = Fn11982(m, n, l)
	a = m.M
	b = base.F64_neg(Y)
	goto a
i:
	X = Fn11985(m, n, l, 1)
	a = m.M
	b = base.F64_neg(X)
	goto a
e:
	if base.F64_ge(x, K) != 0 {
		goto l
	}
	y = 0
m:
	if base.F64_ge(x, w) != 0 {
		goto n
	}
	z = 0
o:
	c = h
	k = g - z
	goto d
l:
	y = r
	goto m
n:
	z = y
	goto o
g:
	B = i(u(0-c)>>1) - k
	goto h
}
func Fn42479(m *base.Module, l0 float64, l1 int32, l2 int32) {
	a := m.M
	var Z, b, aa, w, x, ab, ac, ad, ae, c, af, ag, ah, U, y, ai d
	var aj, z, A, ak, al, am, an, e, ao, ap, J, K, B, L, V, aq d
	var N, W, X, O, k, ar, C, E, as, at, au, av, f, aw, l, ax d
	var F, G, ay, az, aA, aB, g, aC, aD, Y, n, aE, H, I, aF, aG d
	var aH, aI, h, aJ, aK d
	var aL, aM, o, P, aN, aO, q, Q, aP, aQ, r, R, aR, aS, s, S i
	var aT, aU, t, T, aV i
	Z = Fn41901(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		return
	}
	b = base.F64_mul(l0, Z)
	aM = m.G0
	o = aM - 16
	m.G0 = o
	P = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(P) {
		if u(P) < 2146435072 {
			aN = Fn11984(m, b, o)
			a = m.M
			w = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
			x = *D(p.Add(a, u(o)))
			switch aN & 3 {
			default:
				ab = Fn11985(m, x, w, 1)
				a = m.M
				c = ab
			case 1:
				ac = Fn11982(m, x, w)
				a = m.M
				c = ac
			case 2:
				ad = Fn11985(m, x, w, 1)
				a = m.M
				c = base.F64_neg(ad)
			case 3:
				ae = Fn11982(m, x, w)
				a = m.M
				c = base.F64_neg(ae)
			}
		} else {
			c = base.F64_sub(b, b)
		}
	} else {
		if u(P) < 1045430272 {
			c = b
		} else {
			aa = Fn11985(m, b, d(0), 0)
			a = m.M
			c = aa
		}
	}
	m.G0 = o + 16
	af = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8)))
	ag = *D(p.Add(a, v(u(l2))+40))
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 8)))
	U = *D(p.Add(a, v(u(l2))+72))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 8)))
	ai = *D(p.Add(a, v(u(l2))+80))
	aO = m.G0
	q = aO - 16
	m.G0 = q
	Q = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(Q) {
		if u(Q) < 2146435072 {
			aP = Fn11984(m, b, q)
			a = m.M
			z = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
			A = *D(p.Add(a, u(q)))
			switch aP & 3 {
			default:
				ak = Fn11982(m, A, z)
				a = m.M
				e = ak
			case 1:
				al = Fn11985(m, A, z, 1)
				a = m.M
				e = base.F64_neg(al)
			case 2:
				am = Fn11982(m, A, z)
				a = m.M
				e = base.F64_neg(am)
			case 3:
				an = Fn11985(m, A, z, 1)
				a = m.M
				e = an
			}
		} else {
			e = base.F64_sub(b, b)
		}
	} else {
		if u(Q) < 1044816030 {
			e = d(1)
		} else {
			aj = Fn11982(m, b, d(0))
			a = m.M
			e = aj
		}
	}
	m.G0 = q + 16
	ao = *D(p.Add(a, v(u(l2))+16))
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	J = base.F64_mul(c, c)
	K = d(1)
	B = base.F64_add(base.F64_mul(ag, J), K)
	L = base.F64_add(base.F64_mul(af, J), K)
	V = base.F64_mul(base.F64_sqrt(base.F64_div(B, L)), base.F64_sub(base.F64_div(L, base.F64_mul(B, B)), base.F64_mul(U, ah)))
	aq = *D(p.Add(a, v(u(l2))+48))
	N = base.F64_mul(base.F64_mul(e, base.F64_mul(U, ai)), base.F64_sqrt(base.F64_div(base.F64_add(base.F64_mul(aq, J), K), base.F64_mul(L, B))))
	W = base.F64_mul(N, N)
	X = base.F64_sqrt(base.F64_add(base.F64_mul(y, y), W))
	O = base.F64_div(base.F64_mul(ap, base.F64_sub(base.F64_mul(y, V), W)), X)
	*D(p.Add(a, v(u(l2))+16)) = base.F64_add(ao, O)
	k = base.F64_add(b, b)
	aQ = m.G0
	r = aQ - 16
	m.G0 = r
	R = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(R) {
		if u(R) < 2146435072 {
			aR = Fn11984(m, k, r)
			a = m.M
			C = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
			E = *D(p.Add(a, u(r)))
			switch aR & 3 {
			default:
				as = Fn11982(m, E, C)
				a = m.M
				f = as
			case 1:
				at = Fn11985(m, E, C, 1)
				a = m.M
				f = base.F64_neg(at)
			case 2:
				au = Fn11982(m, E, C)
				a = m.M
				f = base.F64_neg(au)
			case 3:
				av = Fn11985(m, E, C, 1)
				a = m.M
				f = av
			}
		} else {
			f = base.F64_sub(k, k)
		}
	} else {
		if u(R) < 1044816030 {
			f = d(1)
		} else {
			ar = Fn11982(m, k, d(0))
			a = m.M
			f = ar
		}
	}
	m.G0 = r + 16
	aw = *D(p.Add(a, u(l2)))
	*D(p.Add(a, u(l2))) = base.F64_add(base.F64_mul(O, f), aw)
	l = base.F64_mul(b, d(4))
	aS = m.G0
	s = aS - 16
	m.G0 = s
	S = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l))>>32)) & 2147483647
	if 1072243195 < u(S) {
		if u(S) < 2146435072 {
			aT = Fn11984(m, l, s)
			a = m.M
			F = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
			G = *D(p.Add(a, u(s)))
			switch aT & 3 {
			default:
				ay = Fn11982(m, G, F)
				a = m.M
				g = ay
			case 1:
				az = Fn11985(m, G, F, 1)
				a = m.M
				g = base.F64_neg(az)
			case 2:
				aA = Fn11982(m, G, F)
				a = m.M
				g = base.F64_neg(aA)
			case 3:
				aB = Fn11985(m, G, F, 1)
				a = m.M
				g = aB
			}
		} else {
			g = base.F64_sub(l, l)
		}
	} else {
		if u(S) < 1044816030 {
			g = d(1)
		} else {
			ax = Fn11982(m, l, d(0))
			a = m.M
			g = ax
		}
	}
	m.G0 = s + 16
	aC = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, v(u(l2))+8)) = base.F64_add(base.F64_mul(O, g), aC)
	aD = *D(p.Add(a, u(l1)))
	Y = base.F64_div(base.F64_mul(base.F64_add(y, V), base.F64_mul(N, aD)), X)
	n = base.F64_mul(b, d(3))
	aU = m.G0
	t = aU - 16
	m.G0 = t
	T = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if 1072243195 < u(T) {
		if u(T) < 2146435072 {
			aV = Fn11984(m, n, t)
			a = m.M
			H = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
			I = *D(p.Add(a, u(t)))
			switch aV & 3 {
			default:
				aF = Fn11982(m, I, H)
				a = m.M
				h = aF
			case 1:
				aG = Fn11985(m, I, H, 1)
				a = m.M
				h = base.F64_neg(aG)
			case 2:
				aH = Fn11982(m, I, H)
				a = m.M
				h = base.F64_neg(aH)
			case 3:
				aI = Fn11985(m, I, H, 1)
				a = m.M
				h = aI
			}
		} else {
			h = base.F64_sub(n, n)
		}
	} else {
		if u(T) < 1044816030 {
			h = d(1)
		} else {
			aE = Fn11982(m, n, d(0))
			a = m.M
			h = aE
		}
	}
	m.G0 = t + 16
	aJ = *D(p.Add(a, v(u(l2))+32))
	*D(p.Add(a, v(u(l2))+32)) = base.F64_add(base.F64_mul(Y, h), aJ)
	aK = *D(p.Add(a, v(u(l2))+24))
	*D(p.Add(a, v(u(l2))+24)) = base.F64_add(base.F64_mul(Y, e), aK)
	return
}
func Fn43226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, d, o, q, r, e, b, f, s, t, g, w, x, h, c, k i
	var y, z, l i
	var A, B, C, D, E, F, G, H, I, K, L, N, O, P, Q, R j
	n = m.G0
	d = n - 64
	m.G0 = d
	Fn43225(m, l0, l1, l2, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn30197(m, l4, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, u(l3))) = B
	e = 8
	b = l3 + e
	C = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	f = l4 + e
	D = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(b))) = D
	*J(p.Add(a, u(l4))) = A
	*J(p.Add(a, u(f))) = C
	s = Fn30197(m, l3, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	F = *J(p.Add(a, u(l3)))
	*J(p.Add(a, u(l2))) = F
	g = l2 + 8
	G = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	H = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(g))) = H
	*J(p.Add(a, u(l3))) = E
	*J(p.Add(a, u(b))) = G
	w = Fn30197(m, l2, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	I = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	K = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(l1))) = K
	h = 8
	c = l1 + h
	L = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	k = l2 + h
	N = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(c))) = N
	*J(p.Add(a, u(l2))) = I
	*J(p.Add(a, u(k))) = L
	y = Fn30197(m, l1, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	P = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = P
	l = l0 + 8
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	R = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(l))) = R
	*J(p.Add(a, u(l1))) = O
	*J(p.Add(a, u(c))) = Q
b:
	m.G0 = d + 64
	return
a:
	return
}
func Fn43332(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, k, l, c, e, f, D, E, n, F, o, q, g, G, H, J i
	var K, h, r, s, L, N, O, t, w, j, x, P, Q, R, y, z i
	var A, S, T, C, U i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = 6
	if d&k == k {
		goto a
	}
	l = 0
	c = l1
	e = l
	f = l
c:
	if c == l2 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch D + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		j = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((G+-58)&255) {
		h = g
		r = d
		goto h
	}
	H = 50
	*B(p.Add(a, u(g))) = b(H)
	J = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, v(u(l0))+20))
	h = J
	r = K
h:
	s = r | 1
	*I(p.Add(a, v(u(l0))+20)) = s
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 6, 1))))
	if 247 < u((L+-58)&255) {
		t = s
		goto i
	}
	N = 50
	*B(p.Add(a, v(u(h))+6)) = b(N)
	O = *I(p.Add(a, v(u(l0))+20))
	t = O
i:
	w = t | 4
	*I(p.Add(a, v(u(l0))+20)) = w
	j = w
g:
	if f&1 == 0 {
		A = j
		goto j
	}
	x = *I(p.Add(a, v(u(l0))+12))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 2, 1))))
	if 247 < u((P+-58)&255) {
		y = j
		goto k
	}
	Q = 50
	*B(p.Add(a, v(u(x))+2)) = b(Q)
	R = *I(p.Add(a, v(u(l0))+20))
	y = R
k:
	z = y | 2
	*I(p.Add(a, v(u(l0))+20)) = z
	A = z
j:
	if A == 7 {
		C = 1
		goto l
	}
	S = *I(p.Add(a, v(u(l0))+12))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 9, 1))))
	C = T
l:
	U = C & 1
	*B(p.Add(a, v(u(l0))+8)) = b(U)
	goto a
b:
	c = c + 144
	e = o
	f = q
	goto c
e:
	n = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if F != n {
		goto a
	}
	o = e
	q = n
	goto b
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if E == 2 {
		o = 1
		q = f
		goto b
	}
	goto a
	goto a
}
func Fn43336(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, k, l, c, e, f, D, E, n, F, o, q, g, G, H, J i
	var K, h, r, s, L, N, O, t, w, j, x, P, Q, R, y, z i
	var A, S, T, C, U i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = 6
	if d&k == k {
		goto a
	}
	l = 0
	c = l1
	e = l
	f = l
c:
	if c == l2 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch D + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		j = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((G+-58)&255) {
		h = g
		r = d
		goto h
	}
	H = 50
	*B(p.Add(a, u(g))) = b(H)
	J = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, v(u(l0))+20))
	h = J
	r = K
h:
	s = r | 1
	*I(p.Add(a, v(u(l0))+20)) = s
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))))
	if 247 < u((L+-58)&255) {
		t = s
		goto i
	}
	N = 50
	*B(p.Add(a, v(u(h))+2)) = b(N)
	O = *I(p.Add(a, v(u(l0))+20))
	t = O
i:
	w = t | 4
	*I(p.Add(a, v(u(l0))+20)) = w
	j = w
g:
	if f&1 == 0 {
		A = j
		goto j
	}
	x = *I(p.Add(a, v(u(l0))+12))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 6, 1))))
	if 247 < u((P+-58)&255) {
		y = j
		goto k
	}
	Q = 50
	*B(p.Add(a, v(u(x))+6)) = b(Q)
	R = *I(p.Add(a, v(u(l0))+20))
	y = R
k:
	z = y | 2
	*I(p.Add(a, v(u(l0))+20)) = z
	A = z
j:
	if A == 7 {
		C = 1
		goto l
	}
	S = *I(p.Add(a, v(u(l0))+12))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 9, 1))))
	C = T
l:
	U = C & 1
	*B(p.Add(a, v(u(l0))+8)) = b(U)
	goto a
b:
	c = c + 144
	e = o
	f = q
	goto c
e:
	n = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if F != n {
		goto a
	}
	o = e
	q = n
	goto b
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if E == 2 {
		o = 1
		q = f
		goto b
	}
	goto a
	goto a
}
func Fn43344(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, k, l, c, e, f, D, E, n, F, o, q, g, G, H, J i
	var K, h, r, s, L, N, O, t, w, j, x, P, Q, R, y, z i
	var A, S, T, C, U i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = 6
	if d&k == k {
		goto a
	}
	l = 0
	c = l1
	e = l
	f = l
c:
	if c == l2 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch D + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		j = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((G+-58)&255) {
		h = g
		r = d
		goto h
	}
	H = 50
	*B(p.Add(a, u(g))) = b(H)
	J = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, v(u(l0))+20))
	h = J
	r = K
h:
	s = r | 1
	*I(p.Add(a, v(u(l0))+20)) = s
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 6, 1))))
	if 247 < u((L+-58)&255) {
		t = s
		goto i
	}
	N = 50
	*B(p.Add(a, v(u(h))+6)) = b(N)
	O = *I(p.Add(a, v(u(l0))+20))
	t = O
i:
	w = t | 4
	*I(p.Add(a, v(u(l0))+20)) = w
	j = w
g:
	if f&1 == 0 {
		A = j
		goto j
	}
	x = *I(p.Add(a, v(u(l0))+12))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 2, 1))))
	if 247 < u((P+-58)&255) {
		y = j
		goto k
	}
	Q = 50
	*B(p.Add(a, v(u(x))+2)) = b(Q)
	R = *I(p.Add(a, v(u(l0))+20))
	y = R
k:
	z = y | 2
	*I(p.Add(a, v(u(l0))+20)) = z
	A = z
j:
	if A == 7 {
		C = 1
		goto l
	}
	S = *I(p.Add(a, v(u(l0))+12))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 9, 1))))
	C = T
l:
	U = C & 1
	*B(p.Add(a, v(u(l0))+8)) = b(U)
	goto a
b:
	c = c + 144
	e = o
	f = q
	goto c
e:
	n = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if F != n {
		goto a
	}
	o = e
	q = n
	goto b
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if E == 2 {
		o = 1
		q = f
		goto b
	}
	goto a
	goto a
}
func Fn43348(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, k, l, c, e, f, D, E, n, F, o, q, g, G, H, J i
	var K, h, r, s, L, N, O, t, w, j, x, P, Q, R, y, z i
	var A, S, T, C, U i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = 6
	if d&k == k {
		goto a
	}
	l = 0
	c = l1
	e = l
	f = l
c:
	if c == l2 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch D + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		j = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((G+-58)&255) {
		h = g
		r = d
		goto h
	}
	H = 50
	*B(p.Add(a, u(g))) = b(H)
	J = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, v(u(l0))+20))
	h = J
	r = K
h:
	s = r | 1
	*I(p.Add(a, v(u(l0))+20)) = s
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))))
	if 247 < u((L+-58)&255) {
		t = s
		goto i
	}
	N = 50
	*B(p.Add(a, v(u(h))+2)) = b(N)
	O = *I(p.Add(a, v(u(l0))+20))
	t = O
i:
	w = t | 4
	*I(p.Add(a, v(u(l0))+20)) = w
	j = w
g:
	if f&1 == 0 {
		A = j
		goto j
	}
	x = *I(p.Add(a, v(u(l0))+12))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 6, 1))))
	if 247 < u((P+-58)&255) {
		y = j
		goto k
	}
	Q = 50
	*B(p.Add(a, v(u(x))+6)) = b(Q)
	R = *I(p.Add(a, v(u(l0))+20))
	y = R
k:
	z = y | 2
	*I(p.Add(a, v(u(l0))+20)) = z
	A = z
j:
	if A == 7 {
		C = 1
		goto l
	}
	S = *I(p.Add(a, v(u(l0))+12))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 9, 1))))
	C = T
l:
	U = C & 1
	*B(p.Add(a, v(u(l0))+8)) = b(U)
	goto a
b:
	c = c + 144
	e = o
	f = q
	goto c
e:
	n = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if F != n {
		goto a
	}
	o = e
	q = n
	goto b
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if E == 2 {
		o = 1
		q = f
		goto b
	}
	goto a
	goto a
}
func Fn43349(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, d, e, r, k, s, f, l, t, w, x, y, z, c, A, C i
	var D, g, E, n, F, G, H, o, J, K, L, h, N, O, q, P i
	if l1 < l2 {
		goto b
	}
	j = l1
c:
	d = l1
	e = l1 * 24
d:
	if j == d {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r == 7 {
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	if -1 < d {
		goto f
	}
	f = k + 4
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if l == t {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, v(u(l0))+16))
	y = Fn30373(m, l, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	c = *I(p.Add(a, v(u(l0))+12))
	if y < 1 {
		goto i
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if 247 < u((A+-58)&255) {
		g = c
		goto j
	}
	C = 50
	*B(p.Add(a, u(c))) = b(C)
	D = *I(p.Add(a, v(u(l0))+12))
	g = D
j:
	E = *I(p.Add(a, v(u(l0))+20))
	n = E | 1
	*I(p.Add(a, v(u(l0))+20)) = n
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	if 247 < u((F+-58)&255) {
		o = n
		goto k
	}
	G = 50
	*B(p.Add(a, v(u(g))+2)) = b(G)
	H = *I(p.Add(a, v(u(l0))+20))
	o = H
k:
	h = o | 4
l:
	*I(p.Add(a, v(u(l0))+20)) = h
	if h == 7 {
		q = 1
		goto m
	}
	N = *I(p.Add(a, v(u(l0))+12))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 9, 1))))
	q = O
m:
	P = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(P)
a:
	d = d + 1
	e = e + 24
	goto d
b:
	j = l2
	goto c
e:
	return
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	f = s + e
	goto g
h:
	return
i:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
	if 247 < u((J+-58)&255) {
		goto n
	}
	K = 50
	*B(p.Add(a, v(u(c))+6)) = b(K)
n:
	L = *I(p.Add(a, v(u(l0))+20))
	h = L | 2
	goto l
}
func Fn43379(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, k, l, c, e, f, D, E, n, F, o, q, g, G, H, J i
	var K, h, r, s, L, N, O, t, w, j, x, P, Q, R, y, z i
	var A, S, T, C, U i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = 6
	if d&k == k {
		goto a
	}
	l = 0
	c = l1
	e = l
	f = l
c:
	if c == l2 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch D + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		j = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((G+-58)&255) {
		h = g
		r = d
		goto h
	}
	H = 50
	*B(p.Add(a, u(g))) = b(H)
	J = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, v(u(l0))+20))
	h = J
	r = K
h:
	s = r | 1
	*I(p.Add(a, v(u(l0))+20)) = s
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 6, 1))))
	if 247 < u((L+-58)&255) {
		t = s
		goto i
	}
	N = 50
	*B(p.Add(a, v(u(h))+6)) = b(N)
	O = *I(p.Add(a, v(u(l0))+20))
	t = O
i:
	w = t | 4
	*I(p.Add(a, v(u(l0))+20)) = w
	j = w
g:
	if f&1 == 0 {
		A = j
		goto j
	}
	x = *I(p.Add(a, v(u(l0))+12))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 2, 1))))
	if 247 < u((P+-58)&255) {
		y = j
		goto k
	}
	Q = 50
	*B(p.Add(a, v(u(x))+2)) = b(Q)
	R = *I(p.Add(a, v(u(l0))+20))
	y = R
k:
	z = y | 2
	*I(p.Add(a, v(u(l0))+20)) = z
	A = z
j:
	if A == 7 {
		C = 1
		goto l
	}
	S = *I(p.Add(a, v(u(l0))+12))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 9, 1))))
	C = T
l:
	U = C & 1
	*B(p.Add(a, v(u(l0))+8)) = b(U)
	goto a
b:
	c = c + 144
	e = o
	f = q
	goto c
e:
	n = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if F != n {
		goto a
	}
	o = e
	q = n
	goto b
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if E == 2 {
		o = 1
		q = f
		goto b
	}
	goto a
	goto a
}
func Fn43380(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, d, e, r, k, s, f, l, t, w, x, y, z, c, A, C i
	var D, g, E, n, F, G, H, o, J, K, L, h, N, O, q, P i
	if l1 < l2 {
		goto b
	}
	j = l1
c:
	d = l1
	e = l1 * 24
d:
	if j == d {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r == 7 {
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	if -1 < d {
		goto f
	}
	f = k + 4
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if l == t {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, v(u(l0))+16))
	y = Fn30373(m, l, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	c = *I(p.Add(a, v(u(l0))+12))
	if y < 1 {
		goto i
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if 247 < u((A+-58)&255) {
		g = c
		goto j
	}
	C = 50
	*B(p.Add(a, u(c))) = b(C)
	D = *I(p.Add(a, v(u(l0))+12))
	g = D
j:
	E = *I(p.Add(a, v(u(l0))+20))
	n = E | 1
	*I(p.Add(a, v(u(l0))+20)) = n
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6, 1))))
	if 247 < u((F+-58)&255) {
		o = n
		goto k
	}
	G = 50
	*B(p.Add(a, v(u(g))+6)) = b(G)
	H = *I(p.Add(a, v(u(l0))+20))
	o = H
k:
	h = o | 4
l:
	*I(p.Add(a, v(u(l0))+20)) = h
	if h == 7 {
		q = 1
		goto m
	}
	N = *I(p.Add(a, v(u(l0))+12))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 9, 1))))
	q = O
m:
	P = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(P)
a:
	d = d + 1
	e = e + 24
	goto d
b:
	j = l2
	goto c
e:
	return
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	f = s + e
	goto g
h:
	return
i:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	if 247 < u((J+-58)&255) {
		goto n
	}
	K = 50
	*B(p.Add(a, v(u(c))+2)) = b(K)
n:
	L = *I(p.Add(a, v(u(l0))+20))
	h = L | 2
	goto l
}
func Fn43383(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, k, l, c, e, f, D, E, n, F, o, q, g, G, H, J i
	var K, h, r, s, L, N, O, t, w, j, x, P, Q, R, y, z i
	var A, S, T, C, U i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = 6
	if d&k == k {
		goto a
	}
	l = 0
	c = l1
	e = l
	f = l
c:
	if c == l2 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch D + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		j = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((G+-58)&255) {
		h = g
		r = d
		goto h
	}
	H = 50
	*B(p.Add(a, u(g))) = b(H)
	J = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, v(u(l0))+20))
	h = J
	r = K
h:
	s = r | 1
	*I(p.Add(a, v(u(l0))+20)) = s
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))))
	if 247 < u((L+-58)&255) {
		t = s
		goto i
	}
	N = 50
	*B(p.Add(a, v(u(h))+2)) = b(N)
	O = *I(p.Add(a, v(u(l0))+20))
	t = O
i:
	w = t | 4
	*I(p.Add(a, v(u(l0))+20)) = w
	j = w
g:
	if f&1 == 0 {
		A = j
		goto j
	}
	x = *I(p.Add(a, v(u(l0))+12))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 6, 1))))
	if 247 < u((P+-58)&255) {
		y = j
		goto k
	}
	Q = 50
	*B(p.Add(a, v(u(x))+6)) = b(Q)
	R = *I(p.Add(a, v(u(l0))+20))
	y = R
k:
	z = y | 2
	*I(p.Add(a, v(u(l0))+20)) = z
	A = z
j:
	if A == 7 {
		C = 1
		goto l
	}
	S = *I(p.Add(a, v(u(l0))+12))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 9, 1))))
	C = T
l:
	U = C & 1
	*B(p.Add(a, v(u(l0))+8)) = b(U)
	goto a
b:
	c = c + 144
	e = o
	f = q
	goto c
e:
	n = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if F != n {
		goto a
	}
	o = e
	q = n
	goto b
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if E == 2 {
		o = 1
		q = f
		goto b
	}
	goto a
	goto a
}
func Fn43389(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, k, l, c, e, f, D, E, n, F, o, q, g, G, H, J i
	var K, h, r, s, L, N, O, t, w, j, x, P, Q, R, y, z i
	var A, S, T, C, U i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = 6
	if d&k == k {
		goto a
	}
	l = 0
	c = l1
	e = l
	f = l
c:
	if c == l2 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch D + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		j = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((G+-58)&255) {
		h = g
		r = d
		goto h
	}
	H = 50
	*B(p.Add(a, u(g))) = b(H)
	J = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, v(u(l0))+20))
	h = J
	r = K
h:
	s = r | 1
	*I(p.Add(a, v(u(l0))+20)) = s
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 6, 1))))
	if 247 < u((L+-58)&255) {
		t = s
		goto i
	}
	N = 50
	*B(p.Add(a, v(u(h))+6)) = b(N)
	O = *I(p.Add(a, v(u(l0))+20))
	t = O
i:
	w = t | 4
	*I(p.Add(a, v(u(l0))+20)) = w
	j = w
g:
	if f&1 == 0 {
		A = j
		goto j
	}
	x = *I(p.Add(a, v(u(l0))+12))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 2, 1))))
	if 247 < u((P+-58)&255) {
		y = j
		goto k
	}
	Q = 50
	*B(p.Add(a, v(u(x))+2)) = b(Q)
	R = *I(p.Add(a, v(u(l0))+20))
	y = R
k:
	z = y | 2
	*I(p.Add(a, v(u(l0))+20)) = z
	A = z
j:
	if A == 7 {
		C = 1
		goto l
	}
	S = *I(p.Add(a, v(u(l0))+12))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 9, 1))))
	C = T
l:
	U = C & 1
	*B(p.Add(a, v(u(l0))+8)) = b(U)
	goto a
b:
	c = c + 144
	e = o
	f = q
	goto c
e:
	n = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if F != n {
		goto a
	}
	o = e
	q = n
	goto b
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if E == 2 {
		o = 1
		q = f
		goto b
	}
	goto a
	goto a
}
func Fn43390(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, d, e, r, k, s, f, l, t, w, x, y, z, c, A, C i
	var D, g, E, n, F, G, H, o, J, K, L, h, N, O, q, P i
	if l1 < l2 {
		goto b
	}
	j = l1
c:
	d = l1
	e = l1 * 24
d:
	if j == d {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r == 7 {
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	if -1 < d {
		goto f
	}
	f = k + 4
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if l == t {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, v(u(l0))+16))
	y = Fn29357(m, l, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	c = *I(p.Add(a, v(u(l0))+12))
	if y < 1 {
		goto i
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if 247 < u((A+-58)&255) {
		g = c
		goto j
	}
	C = 50
	*B(p.Add(a, u(c))) = b(C)
	D = *I(p.Add(a, v(u(l0))+12))
	g = D
j:
	E = *I(p.Add(a, v(u(l0))+20))
	n = E | 1
	*I(p.Add(a, v(u(l0))+20)) = n
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6, 1))))
	if 247 < u((F+-58)&255) {
		o = n
		goto k
	}
	G = 50
	*B(p.Add(a, v(u(g))+6)) = b(G)
	H = *I(p.Add(a, v(u(l0))+20))
	o = H
k:
	h = o | 4
l:
	*I(p.Add(a, v(u(l0))+20)) = h
	if h == 7 {
		q = 1
		goto m
	}
	N = *I(p.Add(a, v(u(l0))+12))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 9, 1))))
	q = O
m:
	P = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(P)
a:
	d = d + 1
	e = e + 24
	goto d
b:
	j = l2
	goto c
e:
	return
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	f = s + e
	goto g
h:
	return
i:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	if 247 < u((J+-58)&255) {
		goto n
	}
	K = 50
	*B(p.Add(a, v(u(c))+2)) = b(K)
n:
	L = *I(p.Add(a, v(u(l0))+20))
	h = L | 2
	goto l
}
func Fn43393(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, k, l, c, e, f, D, E, n, F, o, q, g, G, H, J i
	var K, h, r, s, L, N, O, t, w, j, x, P, Q, R, y, z i
	var A, S, T, C, U i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = 6
	if d&k == k {
		goto a
	}
	l = 0
	c = l1
	e = l
	f = l
c:
	if c == l2 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch D + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		j = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((G+-58)&255) {
		h = g
		r = d
		goto h
	}
	H = 50
	*B(p.Add(a, u(g))) = b(H)
	J = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, v(u(l0))+20))
	h = J
	r = K
h:
	s = r | 1
	*I(p.Add(a, v(u(l0))+20)) = s
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))))
	if 247 < u((L+-58)&255) {
		t = s
		goto i
	}
	N = 50
	*B(p.Add(a, v(u(h))+2)) = b(N)
	O = *I(p.Add(a, v(u(l0))+20))
	t = O
i:
	w = t | 4
	*I(p.Add(a, v(u(l0))+20)) = w
	j = w
g:
	if f&1 == 0 {
		A = j
		goto j
	}
	x = *I(p.Add(a, v(u(l0))+12))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 6, 1))))
	if 247 < u((P+-58)&255) {
		y = j
		goto k
	}
	Q = 50
	*B(p.Add(a, v(u(x))+6)) = b(Q)
	R = *I(p.Add(a, v(u(l0))+20))
	y = R
k:
	z = y | 2
	*I(p.Add(a, v(u(l0))+20)) = z
	A = z
j:
	if A == 7 {
		C = 1
		goto l
	}
	S = *I(p.Add(a, v(u(l0))+12))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 9, 1))))
	C = T
l:
	U = C & 1
	*B(p.Add(a, v(u(l0))+8)) = b(U)
	goto a
b:
	c = c + 144
	e = o
	f = q
	goto c
e:
	n = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if F != n {
		goto a
	}
	o = e
	q = n
	goto b
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if E == 2 {
		o = 1
		q = f
		goto b
	}
	goto a
	goto a
}
func Fn43394(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, d, e, r, k, s, f, l, t, w, x, y, z, c, A, C i
	var D, g, E, n, F, G, H, o, J, K, L, h, N, O, q, P i
	if l1 < l2 {
		goto b
	}
	j = l1
c:
	d = l1
	e = l1 * 24
d:
	if j == d {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r == 7 {
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	if -1 < d {
		goto f
	}
	f = k + 4
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if l == t {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, v(u(l0))+16))
	y = Fn29357(m, l, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	c = *I(p.Add(a, v(u(l0))+12))
	if y < 1 {
		goto i
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if 247 < u((A+-58)&255) {
		g = c
		goto j
	}
	C = 50
	*B(p.Add(a, u(c))) = b(C)
	D = *I(p.Add(a, v(u(l0))+12))
	g = D
j:
	E = *I(p.Add(a, v(u(l0))+20))
	n = E | 1
	*I(p.Add(a, v(u(l0))+20)) = n
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	if 247 < u((F+-58)&255) {
		o = n
		goto k
	}
	G = 50
	*B(p.Add(a, v(u(g))+2)) = b(G)
	H = *I(p.Add(a, v(u(l0))+20))
	o = H
k:
	h = o | 4
l:
	*I(p.Add(a, v(u(l0))+20)) = h
	if h == 7 {
		q = 1
		goto m
	}
	N = *I(p.Add(a, v(u(l0))+12))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 9, 1))))
	q = O
m:
	P = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(P)
a:
	d = d + 1
	e = e + 24
	goto d
b:
	j = l2
	goto c
e:
	return
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	f = s + e
	goto g
h:
	return
i:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
	if 247 < u((J+-58)&255) {
		goto n
	}
	K = 50
	*B(p.Add(a, v(u(c))+6)) = b(K)
n:
	L = *I(p.Add(a, v(u(l0))+20))
	h = L | 2
	goto l
}
func Fn43411(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, k, l, c, e, f, D, E, n, F, o, q, g, G, H, J i
	var K, h, r, s, L, N, O, t, w, j, x, P, Q, R, y, z i
	var A, S, T, C, U i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = 6
	if d&k == k {
		goto a
	}
	l = 0
	c = l1
	e = l
	f = l
c:
	if c == l2 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch D + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		j = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((G+-58)&255) {
		h = g
		r = d
		goto h
	}
	H = 50
	*B(p.Add(a, u(g))) = b(H)
	J = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, v(u(l0))+20))
	h = J
	r = K
h:
	s = r | 1
	*I(p.Add(a, v(u(l0))+20)) = s
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 6, 1))))
	if 247 < u((L+-58)&255) {
		t = s
		goto i
	}
	N = 50
	*B(p.Add(a, v(u(h))+6)) = b(N)
	O = *I(p.Add(a, v(u(l0))+20))
	t = O
i:
	w = t | 4
	*I(p.Add(a, v(u(l0))+20)) = w
	j = w
g:
	if f&1 == 0 {
		A = j
		goto j
	}
	x = *I(p.Add(a, v(u(l0))+12))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 2, 1))))
	if 247 < u((P+-58)&255) {
		y = j
		goto k
	}
	Q = 50
	*B(p.Add(a, v(u(x))+2)) = b(Q)
	R = *I(p.Add(a, v(u(l0))+20))
	y = R
k:
	z = y | 2
	*I(p.Add(a, v(u(l0))+20)) = z
	A = z
j:
	if A == 7 {
		C = 1
		goto l
	}
	S = *I(p.Add(a, v(u(l0))+12))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 9, 1))))
	C = T
l:
	U = C & 1
	*B(p.Add(a, v(u(l0))+8)) = b(U)
	goto a
b:
	c = c + 144
	e = o
	f = q
	goto c
e:
	n = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if F != n {
		goto a
	}
	o = e
	q = n
	goto b
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if E == 2 {
		o = 1
		q = f
		goto b
	}
	goto a
	goto a
}
func Fn43415(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, k, l, c, e, f, D, E, n, F, o, q, g, G, H, J i
	var K, h, r, s, L, N, O, t, w, j, x, P, Q, R, y, z i
	var A, S, T, C, U i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = 6
	if d&k == k {
		goto a
	}
	l = 0
	c = l1
	e = l
	f = l
c:
	if c == l2 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch D + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		j = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((G+-58)&255) {
		h = g
		r = d
		goto h
	}
	H = 50
	*B(p.Add(a, u(g))) = b(H)
	J = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, v(u(l0))+20))
	h = J
	r = K
h:
	s = r | 1
	*I(p.Add(a, v(u(l0))+20)) = s
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))))
	if 247 < u((L+-58)&255) {
		t = s
		goto i
	}
	N = 50
	*B(p.Add(a, v(u(h))+2)) = b(N)
	O = *I(p.Add(a, v(u(l0))+20))
	t = O
i:
	w = t | 4
	*I(p.Add(a, v(u(l0))+20)) = w
	j = w
g:
	if f&1 == 0 {
		A = j
		goto j
	}
	x = *I(p.Add(a, v(u(l0))+12))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 6, 1))))
	if 247 < u((P+-58)&255) {
		y = j
		goto k
	}
	Q = 50
	*B(p.Add(a, v(u(x))+6)) = b(Q)
	R = *I(p.Add(a, v(u(l0))+20))
	y = R
k:
	z = y | 2
	*I(p.Add(a, v(u(l0))+20)) = z
	A = z
j:
	if A == 7 {
		C = 1
		goto l
	}
	S = *I(p.Add(a, v(u(l0))+12))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 9, 1))))
	C = T
l:
	U = C & 1
	*B(p.Add(a, v(u(l0))+8)) = b(U)
	goto a
b:
	c = c + 144
	e = o
	f = q
	goto c
e:
	n = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if F != n {
		goto a
	}
	o = e
	q = n
	goto b
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if E == 2 {
		o = 1
		q = f
		goto b
	}
	goto a
	goto a
}
func Fn43422(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, k, l, c, e, f, D, E, n, F, o, q, g, G, H, J i
	var K, h, r, s, L, N, O, t, w, j, x, P, Q, R, y, z i
	var A, S, T, C, U i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = 6
	if d&k == k {
		goto a
	}
	l = 0
	c = l1
	e = l
	f = l
c:
	if c == l2 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch D + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		j = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((G+-58)&255) {
		h = g
		r = d
		goto h
	}
	H = 50
	*B(p.Add(a, u(g))) = b(H)
	J = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, v(u(l0))+20))
	h = J
	r = K
h:
	s = r | 1
	*I(p.Add(a, v(u(l0))+20)) = s
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 6, 1))))
	if 247 < u((L+-58)&255) {
		t = s
		goto i
	}
	N = 50
	*B(p.Add(a, v(u(h))+6)) = b(N)
	O = *I(p.Add(a, v(u(l0))+20))
	t = O
i:
	w = t | 4
	*I(p.Add(a, v(u(l0))+20)) = w
	j = w
g:
	if f&1 == 0 {
		A = j
		goto j
	}
	x = *I(p.Add(a, v(u(l0))+12))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 2, 1))))
	if 247 < u((P+-58)&255) {
		y = j
		goto k
	}
	Q = 50
	*B(p.Add(a, v(u(x))+2)) = b(Q)
	R = *I(p.Add(a, v(u(l0))+20))
	y = R
k:
	z = y | 2
	*I(p.Add(a, v(u(l0))+20)) = z
	A = z
j:
	if A == 7 {
		C = 1
		goto l
	}
	S = *I(p.Add(a, v(u(l0))+12))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 9, 1))))
	C = T
l:
	U = C & 1
	*B(p.Add(a, v(u(l0))+8)) = b(U)
	goto a
b:
	c = c + 144
	e = o
	f = q
	goto c
e:
	n = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if F != n {
		goto a
	}
	o = e
	q = n
	goto b
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if E == 2 {
		o = 1
		q = f
		goto b
	}
	goto a
	goto a
}
func Fn43427(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, d, e, r, k, s, f, l, t, w, x, y, z, c, A, C i
	var D, g, E, n, F, G, H, o, J, K, L, h, N, O, q, P i
	if l1 < l2 {
		goto b
	}
	j = l1
c:
	d = l1
	e = l1 * 24
d:
	if j == d {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r == 7 {
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	if -1 < d {
		goto f
	}
	f = k + 4
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if l == t {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, v(u(l0))+16))
	y = Fn30711(m, l, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	c = *I(p.Add(a, v(u(l0))+12))
	if y < 1 {
		goto i
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if 247 < u((A+-58)&255) {
		g = c
		goto j
	}
	C = 50
	*B(p.Add(a, u(c))) = b(C)
	D = *I(p.Add(a, v(u(l0))+12))
	g = D
j:
	E = *I(p.Add(a, v(u(l0))+20))
	n = E | 1
	*I(p.Add(a, v(u(l0))+20)) = n
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	if 247 < u((F+-58)&255) {
		o = n
		goto k
	}
	G = 50
	*B(p.Add(a, v(u(g))+2)) = b(G)
	H = *I(p.Add(a, v(u(l0))+20))
	o = H
k:
	h = o | 4
l:
	*I(p.Add(a, v(u(l0))+20)) = h
	if h == 7 {
		q = 1
		goto m
	}
	N = *I(p.Add(a, v(u(l0))+12))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 9, 1))))
	q = O
m:
	P = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(P)
a:
	d = d + 1
	e = e + 24
	goto d
b:
	j = l2
	goto c
e:
	return
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	f = s + e
	goto g
h:
	return
i:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
	if 247 < u((J+-58)&255) {
		goto n
	}
	K = 50
	*B(p.Add(a, v(u(c))+6)) = b(K)
n:
	L = *I(p.Add(a, v(u(l0))+20))
	h = L | 2
	goto l
}
func Fn43457(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, d, e, r, k, s, f, l, t, w, x, y, z, c, A, C i
	var D, g, E, n, F, G, H, o, J, K, L, h, N, O, q, P i
	if l1 < l2 {
		goto b
	}
	j = l1
c:
	d = l1
	e = l1 * 24
d:
	if j == d {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r == 7 {
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	if -1 < d {
		goto f
	}
	f = k + 4
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if l == t {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, v(u(l0))+16))
	y = Fn30711(m, l, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	c = *I(p.Add(a, v(u(l0))+12))
	if y < 1 {
		goto i
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if 247 < u((A+-58)&255) {
		g = c
		goto j
	}
	C = 50
	*B(p.Add(a, u(c))) = b(C)
	D = *I(p.Add(a, v(u(l0))+12))
	g = D
j:
	E = *I(p.Add(a, v(u(l0))+20))
	n = E | 1
	*I(p.Add(a, v(u(l0))+20)) = n
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6, 1))))
	if 247 < u((F+-58)&255) {
		o = n
		goto k
	}
	G = 50
	*B(p.Add(a, v(u(g))+6)) = b(G)
	H = *I(p.Add(a, v(u(l0))+20))
	o = H
k:
	h = o | 4
l:
	*I(p.Add(a, v(u(l0))+20)) = h
	if h == 7 {
		q = 1
		goto m
	}
	N = *I(p.Add(a, v(u(l0))+12))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 9, 1))))
	q = O
m:
	P = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(P)
a:
	d = d + 1
	e = e + 24
	goto d
b:
	j = l2
	goto c
e:
	return
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	f = s + e
	goto g
h:
	return
i:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	if 247 < u((J+-58)&255) {
		goto n
	}
	K = 50
	*B(p.Add(a, v(u(c))+2)) = b(K)
n:
	L = *I(p.Add(a, v(u(l0))+20))
	h = L | 2
	goto l
}
func Fn43467(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, d, e, r, k, s, f, l, t, w, x, y, z, c, A, C i
	var D, g, E, n, F, G, H, o, J, K, L, h, N, O, q, P i
	if l1 < l2 {
		goto b
	}
	j = l1
c:
	d = l1
	e = l1 * 24
d:
	if j == d {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r == 7 {
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	if -1 < d {
		goto f
	}
	f = k + 4
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if l == t {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, v(u(l0))+16))
	y = Fn30703(m, l, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	c = *I(p.Add(a, v(u(l0))+12))
	if y < 1 {
		goto i
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if 247 < u((A+-58)&255) {
		g = c
		goto j
	}
	C = 50
	*B(p.Add(a, u(c))) = b(C)
	D = *I(p.Add(a, v(u(l0))+12))
	g = D
j:
	E = *I(p.Add(a, v(u(l0))+20))
	n = E | 1
	*I(p.Add(a, v(u(l0))+20)) = n
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6, 1))))
	if 247 < u((F+-58)&255) {
		o = n
		goto k
	}
	G = 50
	*B(p.Add(a, v(u(g))+6)) = b(G)
	H = *I(p.Add(a, v(u(l0))+20))
	o = H
k:
	h = o | 4
l:
	*I(p.Add(a, v(u(l0))+20)) = h
	if h == 7 {
		q = 1
		goto m
	}
	N = *I(p.Add(a, v(u(l0))+12))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 9, 1))))
	q = O
m:
	P = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(P)
a:
	d = d + 1
	e = e + 24
	goto d
b:
	j = l2
	goto c
e:
	return
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	f = s + e
	goto g
h:
	return
i:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	if 247 < u((J+-58)&255) {
		goto n
	}
	K = 50
	*B(p.Add(a, v(u(c))+2)) = b(K)
n:
	L = *I(p.Add(a, v(u(l0))+20))
	h = L | 2
	goto l
}
func Fn43471(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, d, e, r, k, s, f, l, t, w, x, y, z, c, A, C i
	var D, g, E, n, F, G, H, o, J, K, L, h, N, O, q, P i
	if l1 < l2 {
		goto b
	}
	j = l1
c:
	d = l1
	e = l1 * 24
d:
	if j == d {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r == 7 {
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	if -1 < d {
		goto f
	}
	f = k + 4
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if l == t {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, v(u(l0))+16))
	y = Fn30703(m, l, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	c = *I(p.Add(a, v(u(l0))+12))
	if y < 1 {
		goto i
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if 247 < u((A+-58)&255) {
		g = c
		goto j
	}
	C = 50
	*B(p.Add(a, u(c))) = b(C)
	D = *I(p.Add(a, v(u(l0))+12))
	g = D
j:
	E = *I(p.Add(a, v(u(l0))+20))
	n = E | 1
	*I(p.Add(a, v(u(l0))+20)) = n
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	if 247 < u((F+-58)&255) {
		o = n
		goto k
	}
	G = 50
	*B(p.Add(a, v(u(g))+2)) = b(G)
	H = *I(p.Add(a, v(u(l0))+20))
	o = H
k:
	h = o | 4
l:
	*I(p.Add(a, v(u(l0))+20)) = h
	if h == 7 {
		q = 1
		goto m
	}
	N = *I(p.Add(a, v(u(l0))+12))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 9, 1))))
	q = O
m:
	P = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(P)
a:
	d = d + 1
	e = e + 24
	goto d
b:
	j = l2
	goto c
e:
	return
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	f = s + e
	goto g
h:
	return
i:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
	if 247 < u((J+-58)&255) {
		goto n
	}
	K = 50
	*B(p.Add(a, v(u(c))+6)) = b(K)
n:
	L = *I(p.Add(a, v(u(l0))+20))
	h = L | 2
	goto l
}
func Fn44881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o f
	var A, c, q, r, s, B, C, b, t, D, e, E, w, g, k, h i
	var d, G, l, x, y, z i
	var H, K j
	n = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	A = *I(p.Add(a, v(u(l0))+20))
	o = base.F32_convert_i32_u(A + 1)
	c = *I(p.Add(a, v(u(l0))+4))
	if c == 0 {
		goto d
	}
	if base.F32_lt(base.F32_mul(n, base.F32_convert_i32_u(c)), o) == 0 {
		b = c
		goto e
	}
d:
	q = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	r = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(o, n)))
	if u(r) < u(q) {
		goto f
	}
	s = r
g:
	Fn44873(m, l0, s)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto h
	}
	C = *I(p.Add(a, v(u(l0))+4))
	b = C
e:
	t = base.I32_popcnt(b)
	if 1 < u(t) {
		goto i
	}
	e = (b + -1) & l1
a:
	E = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(E+e<<2)), 0, 4)))
	if w != 0 {
		goto j
	}
	return 0
f:
	s = q
	goto g
h:
	return 0
i:
	if u(l1) < u(b) {
		e = l1
		goto a
	}
	D = base.I32_rem_u_s(l1, b)
	e = D
	goto a
j:
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	g = 0
	k = w
k:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if h == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if 1 < u(t) {
		goto l
	}
	l = d & (b + -1)
c:
	if l != e {
		goto b
	}
	if d != l1 {
		x = 0
		goto m
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	x = base.B2i32(K == H)
m:
	y = 1
	z = base.B2i32(x != g&y)
	if g&z != y {
		g = g | z
		k = h
		goto k
	}
b:
	return k
l:
	if u(d) < u(b) {
		l = d
		goto c
	}
	G = base.I32_rem_u_s(d, b)
	l = G
	goto c
}
func Fn45353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, f, c, g, h, k, l, d, n, o, q, r, s, e, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L i
	var N, O, P, Q, R j
	b = m.G0
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if f < 0 {
		goto b
	}
	N = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = N
	c = 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = g
c:
	d = l0 + 12
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if n < 0 {
		goto d
	}
	O = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = O
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4))) = o
e:
	e = l0 + 24
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if t < 0 {
		goto f
	}
	P = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = P
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 4))) = w
g:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = L
	return l0
b:
	h = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, l0, h, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
h:
	return 0
a:
	E = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < F {
		goto i
	}
	G = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto h
d:
	q = *I(p.Add(a, u(l2)))
	r = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, d, q, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
f:
	x = *I(p.Add(a, u(l3)))
	y = *I(p.Add(a, v(u(l3))+4))
	Fn7948(m, e, x, y)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto g
	}
	A = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < B {
		goto j
	}
	C = *I(p.Add(a, v(u(l0))+12))
	D = *I(p.Add(a, v(u(l0))+20))
	Fn9018(m, C, D&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto a
}
func Fn46751(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, J, K, h, L, n, o, b, N, O, P, q, e, Q, r i
	var s, R, S, j, T, t, w, c, U, k, x, V, W, X, l, Y i
	var y, z, d, Z, aa, ab, A, f, ac, B, C, D, g, ad, E, F i
	_, _, _ = Q, ac, ad
	G = Fn46756(m, l1, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 144, 4)))
	h = m.T0[K].(func(*base.Module, i) i)(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if n == o {
		goto c
	}
	b = n
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	O = Fn46757(m, l1, N+4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto b
	}
	q = b + 4
	e = *I(p.Add(a, v(u(h))+4))
	Q = base.B2i32(b == e)
	if b == e {
		goto e
	}
	r = q
f:
	if b == e {
		goto g
	}
	s = q
h:
	if s != o {
		b = r
		goto d
	}
c:
	R = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 156, 4)))
	j = m.T0[S].(func(*base.Module, i) i)(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if t != w {
		goto i
	}
	return 0
b:
	return 1
a:
	return 0
e:
	r = b
	goto f
g:
	s = e
	goto h
i:
	c = t
j:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = U + 32
	x = Fn46756(m, l1, k)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if x != 0 {
		goto k
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 144, 4)))
	l = m.T0[X].(func(*base.Module, i) i)(m, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if y == z {
		goto l
	}
	d = y
m:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aa = Fn46757(m, l1, Z+4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto b
	}
	A = d + 4
	f = *I(p.Add(a, v(u(l))+4))
	ac = base.B2i32(d == f)
	if d == f {
		goto n
	}
	B = A
o:
	if d == f {
		goto p
	}
	C = A
q:
	if C != z {
		d = B
		goto m
	}
l:
	D = c + 4
	g = *I(p.Add(a, v(u(j))+4))
	ad = base.B2i32(c == g)
	if c == g {
		goto r
	}
	E = D
s:
	if c == g {
		goto t
	}
	F = D
u:
	if F != w {
		c = E
		goto j
	}
k:
	return x
n:
	B = d
	goto o
p:
	C = f
	goto q
r:
	E = c
	goto s
t:
	F = g
	goto u
}
func Fn47100(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	a := m.M
	var s, c, t, w, g, h, x, y, k, l, n, z, A, d, C, D i
	var o, E, F, G, H, J, e, K, L, q, N, O, P, Q, R, T i
	var U, V, r, W, X, Y, Z, aa, ab, f i
	var ac j
	_, _ = R, aa
	s = m.G0
	c = s - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 0
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < t {
		goto d
	}
	w = *I(p.Add(a, u(l3)))
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(g)
	*I(p.Add(a, v(u(l3))+4)) = g
e:
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(l4)), 11, 1))))
	if -1 < x {
		goto f
	}
	y = *I(p.Add(a, u(l4)))
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(k)
	*I(p.Add(a, v(u(l4))+4)) = k
g:
	n = 1
	z = Fn47092(m, l0, l1, l2, c+12, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		f = n
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if d == 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+-148)), 0, 4)))
	o = d + D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 48, 4)))
	ac = m.T0[F].(func(*base.Module, i) j)(m, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn46900(m, l0, ac, c+8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		f = n
		goto b
	}
	e = *I(p.Add(a, v(u(c))+8))
	if e == 0 {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+-48)), 0, 4)))
	q = e + L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn12400(m, l3, P)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, u(d)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+-48)), 0, 4)))
	r = d + V
	W = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 20, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, r)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn12400(m, l4, Y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	f = 0
b:
	m.G0 = c + 16
	return f
d:
	h = 0
	*B(p.Add(a, v(u(l3))+11)) = b(h)
	*B(p.Add(a, u(l3))) = b(h)
	goto e
f:
	l = 0
	*B(p.Add(a, v(u(l4))+11)) = b(l)
	*B(p.Add(a, u(l4))) = b(l)
	goto g
a:
	return 0
}
func Fn47941(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, b, h, k, l, n, o, q, r, s, t, w, x, d, y i
	var e, z, f, A, B, C, D, E, F, G, H, K, L, N, O i
	var P, Q j
	_, _, _, _, _ = y, A, E, K, N
	g = m.G0
	c = g - 160
	m.G0 = c
	b = Fn23158(m, c+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	k = Fn8127(m, b+8, P)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9639(m, k, 1028868, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	r = Fn8119(m, n, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn9639(m, r, 1028868, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 47, 1))))
	y = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	e = l1 + 36
d:
	z = *I(p.Add(a, v(u(l1))+40))
	if d < 0 {
		goto e
	}
	f = d
f:
	A = Fn9639(m, t, e, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn23159(m, l0, b+12, c+159)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	G = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < G {
		goto g
	}
	H = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, H)
	a = m.M
g:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	K = Fn8423(m, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = Fn8075(m, b+64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	m.G0 = c + 160
	return
a:
	D = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = Fn23160(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
b:
	return
c:
	e = x
	goto d
e:
	f = z
	goto f
}
func Fn47949(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, t, g, f, w, x, y, z, A, C, h, D, d, E, j, F i
	var k, G, H, J, K, L, N, l, O, e, P, n, Q, o, R, T i
	var U, V, W, q, c, X, r, s, Y, Z i
	_, _, _, _ = E, J, P, U
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = t + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 4))) = g
	*I(p.Add(a, v(u(b))+340)) = g
	f = *I(p.Add(a, v(u(b))+4))
	if f == 0 {
		goto b
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1706, 1))))
	if w&1 == 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 152, 4)))
	m.T0[y].(func(*base.Module, i))(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = *I(p.Add(a, v(u(b))+48))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(A+C<<2)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	E = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	j = l0 + 12
d:
	F = *I(p.Add(a, v(u(l0))+16))
	if d < 0 {
		goto e
	}
	k = d
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 4)))
	J = m.T0[H].(func(*base.Module, i, i, i, i) i)(m, h, j, k, 15060140)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(b))+48))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(L+N<<2)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 39, 1))))
	P = base.B2i32(e < 0)
	if e < 0 {
		goto g
	}
	n = l0 + 28
h:
	Q = *I(p.Add(a, v(u(l0))+32))
	if e < 0 {
		goto i
	}
	o = e
j:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 24, 4)))
	U = m.T0[T].(func(*base.Module, i, i, i, i) i)(m, l, n, o, 15060140)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(b))+160))
	q = *I(p.Add(a, v(u(l0))+4))
	c = Fn9013(m, 3084, 9685386)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3080, 4))) = 3
	*I(p.Add(a, v(u(c))+3072)) = q
	r = W + q*112
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(c))+3076)) = s
	Y = *I(p.Add(a, v(u(b))+56))
	Fn16211(m, c, Y, r, s)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		return c
	}
a:
	return 0
c:
	j = D
	goto d
e:
	k = F
	goto f
g:
	n = O
	goto h
i:
	o = Q
	goto j
}
func Fn51314(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, c, w, x, f, y, k, l, b, g, z, A, n, o, B, C i
	var D, E, d, F, G, H, K, h, L, N, O, P, Q, R, q, e i
	var S, r, s i
	var T j
	_ = S
	t = m.G0
	c = t - 16
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 364, 4)))
	f = m.T0[x].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if k == l {
		goto c
	}
	b = k
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if g != 0 {
		goto e
	}
	n = 0
f:
	o = Fn52206(m, 176, 16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	D = Fn8999(m, n, 11105116, 11107924, -1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	d = Fn51638(m, o, D, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H+-160)), 0, 4)))
	h = d + K
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = -1
	L = *I(p.Add(a, u(h)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 56, 4)))
	m.T0[N].(func(*base.Module, i))(m, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 4)))
	Q = *I(p.Add(a, v(u(l0))+388))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = (P-Q)>>2 + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = d
	Fn46127(m, l0+388, c+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	q = b + 4
	e = *I(p.Add(a, v(u(f))+4))
	S = base.B2i32(b == e)
	if b == e {
		goto h
	}
	r = q
i:
	if b == e {
		goto j
	}
	s = q
k:
	if s != l {
		b = r
		goto d
	}
c:
	m.G0 = c + 16
	return
a:
	return
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+-164)), 0, 4)))
	n = g + A
	goto f
g:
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
b:
	G = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, o)
	a = m.M
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
h:
	r = b
	goto i
j:
	s = e
	goto k
}
func Fn52396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, c, e, q, b, r, s, t, w, x, y, z, f, A, g, C i
	var k, D, E, F, h, j, G, l, H, J, K, L, N, O, P, n i
	var Q, R, d i
	_ = A
	o = m.G0
	c = o - 16
	m.G0 = c
	e = 1
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if q != e {
		d = e
		goto b
	}
	if l4 == 0 {
		goto d
	}
	base.MemoryFill(m, l3, i(0), l4)
d:
	b = Fn3357(m, 1036, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		d = e
		goto b
	}
	s = Fn2921(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if 0 < s {
		goto e
	}
	Fn3351(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	x = Fn3374(m, b, 9491600)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x <= 0 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	A = base.B2i32(f < 0)
	if f < 0 {
		goto f
	}
	g = f
g:
	if g == 0 {
		goto h
	}
	C = *I(p.Add(a, v(u(l0))+12))
	if f < 0 {
		goto i
	}
	k = l0 + 12
j:
	D = Fn3375(m, b, k, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D <= 0 {
		goto c
	}
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 35, 1))))
	if h < 0 {
		goto k
	}
	j = h
l:
	if j == 0 {
		goto m
	}
	G = *I(p.Add(a, v(u(l0))+24))
	if h < 0 {
		goto n
	}
	l = l0 + 24
o:
	H = Fn3377(m, b, l, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H <= 0 {
		goto c
	}
m:
	K = Fn3376(m, b, l1, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K <= 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l4
	N = Fn2925(m, b, l3, c+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N < 1 {
		n = 1
		goto p
	}
	P = *I(p.Add(a, v(u(c))+12))
	if P != l4 {
		d = 1
		goto b
	}
	n = 0
p:
	Fn3351(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = n
b:
	m.G0 = c + 16
	return d
a:
	return 0
c:
	Fn3351(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = e
	goto b
f:
	g = z
	goto g
i:
	k = C
	goto j
k:
	j = F
	goto l
n:
	l = G
	goto o
}
func Fn52806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, e, w, x, j, y, z, g, A, C, r, c, k, l, f, D i
	var n, o, s, d, E, q i
	t = m.G0
	e = t - 8208
	m.G0 = e
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2<<2)), 18390048, 4)))
	j = Fn65624(m, e+16, 8192, w, l0, l1, x, e+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	switch l4 {
	case 0:
		q = l4
		goto c
	case 1, 2:
		g = 0
		goto b
	case 3:
		goto g
	default:
	}
	C = 39
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(C)
	if j != 0 {
		goto h
	}
	d = 1
a:
	E = 39
	*H(p.Add(a, base.MemoryEA(m, v(u(l3+d)), 0, 2))) = h(E)
	q = d + 2
c:
	m.G0 = e + 8208
	return q
f:
	return 0
b:
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3+g)), 0, 1))) = b(A)
	q = g | 1
	goto c
g:
	if j != 0 {
		g = 0
		goto b
	}
	z = 10023
	*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 2))) = h(z)
	g = 2
	goto b
h:
	r = j
	c = 1
	k = e + 16
i:
	l = l4 - c
	if l == 2 {
		d = c
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if f == 92 {
		goto d
	}
	if f == 39 {
		goto d
	}
	if f != 0 {
		n = c
		goto e
	}
	if u(l) < 4 {
		d = c
		goto a
	}
	D = 12380
	*H(p.Add(a, base.MemoryEA(m, v(u(l3+c)), 0, 2))) = h(D)
	o = c + 2
j:
	s = r + -1
	if s != 0 {
		r = s
		c = o
		k = k + 1
		goto i
	}
	d = o
	goto a
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(l3+n)), 0, 1))) = b(f)
	o = n + 1
	goto j
d:
	if u(l) < 4 {
		d = c
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l3+c)), 0, 1))) = b(f)
	n = c + 1
	goto e
}
func Fn52947(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, c, F, G, H, J, f, K, L, r, N, O, P, Q, R, S i
	var T, U, g, h, d, s, j, V, t, W, w, x, X, Y, Z, aa i
	var ab, ac, ad, ae, af, ag, ah, ai, l, n, e, y, o, aj, z, ak i
	var A, C, al, D, am, an, ao, ap, aq, q i
	_, _ = ac, aq
	E = m.G0
	c = E - 32
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	G = Fn52861(m, F, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		q = 207
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))) = b(f)
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(f)
	L = *I(p.Add(a, v(u(l0))+12))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 64, 4)))
	if r == f {
		goto b
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if N == 0 {
		goto b
	}
	O = *I(p.Add(a, v(u(l0))+16))
	if O == 0 {
		goto b
	}
	P = Fn52939(m, l0, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto g
	}
	R = *I(p.Add(a, u(l0)))
	S = 0
	T = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 52, 4)))
	g = 1618
	h = S
	d = -40
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[4]))), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[5]))), 0, 4)))
	if g < j {
		goto d
	}
	if s+j <= g {
		goto d
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	t = 2
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+(g-j)<<(uint(t)%32)+h<<(uint(t)%32))), 0, 4)))
	x = W
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 750884
	Fn25222(m, R, 1, 1618, x, c+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = Y & -65
b:
	ad = *I(p.Add(a, v(u(l0))+12))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 68, 4)))
	if ae == 0 {
		goto j
	}
	af = *I(p.Add(a, u(l0)))
	ag = 0
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 52, 4)))
	l = 1618
	n = ag
	e = -40
k:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[4]))), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[5]))), 0, 4)))
	if l < o {
		goto e
	}
	if y+o <= l {
		goto e
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	z = 2
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj+(l-o)<<(uint(z)%32)+n<<(uint(z)%32))), 0, 4)))
	C = ak
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 750754
	Fn25222(m, af, 1, 1618, C, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
j:
	D = 0
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if am != 1 {
		q = D
		goto c
	}
	an = *I(p.Add(a, v(u(l0))+24))
	ao = *I(p.Add(a, v(u(l0))+12))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 24, 4)))
	aq = Fn9466(m, an, ap, 191)
	a = m.M
	q = D
c:
	m.G0 = c + 32
	return q
a:
	return 0
g:
	Z = *I(p.Add(a, v(u(l0))+20))
	aa = *I(p.Add(a, v(u(l0))+12))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 64, 4)))
	ac = Fn9466(m, Z, ab, 511)
	a = m.M
	goto b
m:
	x = 433701
	goto i
d:
	w = d + 4
	if w != 0 {
		h = s + h
		d = w
		goto h
	}
	goto m
f:
	C = 433701
	goto l
e:
	A = e + 4
	if A != 0 {
		n = y + n
		e = A
		goto k
	}
	goto f
	goto f
}
func Fn52985(m *base.Module, l0 int32) int32 {
	a := m.M
	var Y, b, w, Z, aa, x, ab, ac, ad, ae, af, ag, e, ah, y, ai i
	var z, A, aj, ak, al, am, an, ao, ap, c, B, h, C, D, aq, ar i
	var f, E, F, G, k, l, H, K, n, as, L, at, N, au, av, d i
	var O, o, P, Q, aw, ax, g, R, S, T, q, r, U, V, s, ay i
	var W, az, X i
	var t, aA j
	_, _, _, _ = ao, at, au, az
	Y = m.G0
	b = Y - 96
	m.G0 = b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 40, 4)))
	x = m.T0[aa].(func(*base.Module, i) i)(m, w)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 232, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, x)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		X = 0
		goto e
	}
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = t
	ag = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 1028, 4)))
	*I(p.Add(a, v(u(b))+16)) = e
	base.MemoryFill(m, b+20, i(0), i(40))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 4)))
	*I(p.Add(a, v(u(b))+60)) = ah
	*I(p.Add(a, v(u(e))+184)) = b + 16
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	z = 0
	A = Fn54184(m, e, ai, z, y, 1, z, b+64)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if A == 10 {
		N = 0
		goto f
	}
	ak = *I(p.Add(a, u(l0)))
	al = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, u(b))) = al
	Fn25222(m, ak, 1, 150, 1141504, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	N = A
f:
	au = Fn46843(m, b+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = b + 64
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = 0
	O = *I(p.Add(a, v(u(d))+8))
	o = *I(p.Add(a, v(u(d))+4))
	P = (O - o) >> 2
	if u(P) < 3 {
		q = O
		r = o
		U = P
		goto g
	}
	Q = o
h:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	Fn9058(m, aw)
	a = m.M
	ax = *I(p.Add(a, v(u(d))+4))
	g = ax + 4
	*I(p.Add(a, v(u(d))+4)) = g
	R = *I(p.Add(a, v(u(d))+8))
	S = 2
	T = (R - g) >> (uint(S) % 32)
	if u(S) < u(T) {
		Q = g
		goto h
	}
	q = R
	r = g
	U = T
g:
	switch U + -1 {
	case 0:
		V = 512
		goto c
	case 1:
		goto i
	default:
	}
j:
	if r == q {
		goto k
	}
	s = r
l:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn9058(m, ay)
	a = m.M
	W = s + 4
	if W != q {
		s = W
		goto l
	}
k:
	az = Fn52881(m, d)
	a = m.M
	X = N
e:
	m.G0 = b + 96
	return X
a:
	return 0
b:
	an = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ao = Fn46843(m, b+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	c = b + 64
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 0
	B = *I(p.Add(a, v(u(c))+8))
	h = *I(p.Add(a, v(u(c))+4))
	C = (B - h) >> 2
	if u(C) < 3 {
		k = B
		l = h
		H = C
		goto m
	}
	D = h
n:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	Fn9058(m, aq)
	a = m.M
	ar = *I(p.Add(a, v(u(c))+4))
	f = ar + 4
	*I(p.Add(a, v(u(c))+4)) = f
	E = *I(p.Add(a, v(u(c))+8))
	F = 2
	G = (E - f) >> (uint(F) % 32)
	if u(F) < u(G) {
		D = f
		goto n
	}
	k = E
	l = f
	H = G
m:
	switch H + -1 {
	case 0:
		K = 512
		goto d
	case 1:
		goto o
	default:
	}
p:
	if l == k {
		goto q
	}
	n = l
r:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn9058(m, as)
	a = m.M
	L = n + 4
	if L != k {
		n = L
		goto r
	}
q:
	at = Fn52881(m, c)
	a = m.M
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto a
d:
	*I(p.Add(a, v(u(c))+16)) = K
	goto p
o:
	K = 1024
	goto d
c:
	*I(p.Add(a, v(u(d))+16)) = V
	goto j
i:
	V = 1024
	goto c
}
func Fn53259(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, c, y, g, h, d, k, z, l, n, o, q, b, A, e, B i
	var r, s, C, D, t, E, F, G, H, K, f, w, L, N, O, P i
	var Q, R j
	_, _ = G, O
	x = m.G0
	c = x - 32
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, u(l0)))
	h = base.I32_div_s(y-g, i(12))
	d = h + 1
	if 357913942 <= u(d) {
		goto b
	}
	k = 12
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = base.I32_div_s(z-g, k)
	n = l << 1
	if u(d) < u(n) {
		goto c
	}
	o = d
d:
	if u(l) < 178956970 {
		goto e
	}
	q = 357913941
f:
	b = Fn53255(m, c+k, q, h, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = B
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8))) = Q
	*I(p.Add(a, u(l1))) = 0
	*J(p.Add(a, v(u(l1))+4)) = 0
	*I(p.Add(a, v(u(b))+8)) = e + 12
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(b))+4))
	D = base.I32_div_s(s-r, i(-12))
	t = C + D*12
	Fn53256(m, l0, r, s, t)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto g
	}
	f = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = f
	*I(p.Add(a, u(l0))) = t
	w = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = f
	*I(p.Add(a, v(u(l0))+4)) = w
	L = *I(p.Add(a, v(u(l0))+8))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = N
	*I(p.Add(a, v(u(b))+12)) = L
	*I(p.Add(a, u(b))) = f
	O = Fn53257(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.G0 = c + 32
	return w
b:
	Fn53258(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = n
	goto d
e:
	q = o
	goto f
a:
	return 0
g:
	F = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	G = Fn53257(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto a
}
func Fn53401(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, c, T, E, j, d, k, F, U, w, V, G, H, q, r, W i
	var z, X, K, g, Y, e, Z, L, N, l, f, n, O, aa, x, ab i
	var P, Q, s, t, ac, A, ad, R, h, y, ae, C, af, ag, D, ah i
	var ai, aj, o i
	S = m.G0
	c = S - 48
	m.G0 = c
	if l1 != 0 {
		goto k
	}
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18406000, 4)))
	e = T
f:
	if e == 0 {
		goto e
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	if Z != 0 {
		o = e
		goto a
	}
	L = i(*B(p.Add(a, v(u(e))+73)))
	if 4 < u(L) {
		o = e
		goto a
	}
	if i(1)<<(uint(L)%32)&22 == 0 {
		o = e
		goto a
	}
	if l1 == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l1
	N = l0 + 4
	l = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if f == l {
		h = l
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	O = base.I32_popcnt(f)
	if 1 < u(O) {
		goto m
	}
	x = (f + -1) & n
g:
	ab = *I(p.Add(a, u(N)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(ab+x<<2)), 0, 4)))
	if P == 0 {
		h = l
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if Q == 0 {
		h = l
		goto b
	}
	s = Q
n:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if n == t {
		goto o
	}
	if 1 < u(O) {
		goto p
	}
	A = t & (f + -1)
h:
	if A != x {
		h = l
		goto b
	}
q:
	R = *I(p.Add(a, u(s)))
	if R != 0 {
		s = R
		goto n
	}
	h = l
b:
	if h == 0 {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if y == 0 {
		goto e
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 80, 4)))
	C = *I(p.Add(a, v(u(y))+76))
	if ae-C != 96 {
		goto r
	}
	af = Fn53402(m, l0, C)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	if af == 0 {
		o = 0
		goto a
	}
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = D
	*J(p.Add(a, v(u(c))+36)) = 0
	*I(p.Add(a, v(u(c))+20)) = D
	*B(p.Add(a, v(u(c))+16)) = b(D)
	*J(p.Add(a, v(u(c))+8)) = 4294967808
	Fn53403(m, l0, C, c+8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	o = y
a:
	m.G0 = c + 48
	return o
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l1
	E = l0 + 4
	j = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if d == j {
		g = j
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	F = base.I32_popcnt(d)
	if 1 < u(F) {
		goto s
	}
	w = (d + -1) & k
i:
	V = *I(p.Add(a, u(E)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(V+w<<2)), 0, 4)))
	if G == 0 {
		g = j
		goto c
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if H == 0 {
		g = j
		goto c
	}
	q = H
t:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if k == r {
		goto u
	}
	if 1 < u(F) {
		goto v
	}
	z = r & (d + -1)
j:
	if z != w {
		g = j
		goto c
	}
w:
	K = *I(p.Add(a, u(q)))
	if K != 0 {
		q = K
		goto t
	}
	g = j
c:
	if g == 0 {
		e = 0
		goto f
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	e = Y
	goto f
s:
	if u(k) < u(d) {
		w = k
		goto i
	}
	U = base.I32_rem_u_s(k, d)
	w = U
	goto i
u:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if X != k {
		goto w
	}
	g = q
	goto c
v:
	if u(r) < u(d) {
		z = r
		goto j
	}
	W = base.I32_rem_u_s(r, d)
	z = W
	goto j
e:
	o = 0
	goto a
r:
	Fn58989(m, 1468965, 512239, 3434)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn58989(m, 951401, 512239, 3426)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if u(n) < u(f) {
		x = n
		goto g
	}
	aa = base.I32_rem_u_s(n, f)
	x = aa
	goto g
o:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if ad != n {
		goto q
	}
	h = s
	goto b
p:
	if u(t) < u(f) {
		A = t
		goto h
	}
	ac = base.I32_rem_u_s(t, f)
	A = ac
	goto h
d:
	return 0
}
func Fn53416(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, z, j, f, d, A, g, h, C, l, D, c, n, o, q i
	var e, E, F, G, H, J, r, s, K, t, L, N, O, w, x, P i
	var Q, R, S, T, V, W, X i
	_, _ = N, W
	y = m.G0
	b = y - 160
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4))) = l1
	Fn53366(m, l0, 3713)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if j == 0 {
		goto d
	}
	f = j
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 73, 1))))
	switch A + -1 {
	case 0, 1:
		c = 1
		goto b
	default:
	case 3:
		goto f
	}
	c = 0
b:
	n = c
g:
	if n != 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 4)))
	if o == q {
		goto c
	}
	e = o
h:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 1))))
	if E != 1 {
		goto i
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	s = F
j:
	K = *I(p.Add(a, v(u(b))+156))
	if u(s+10) <= u(K) {
		goto k
	}
	t = Fn53417(m, b+4, 2, 12109, l2, b+156)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 11150336
	N = Fn59015(m, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
k:
	w = e + 96
	if w != q {
		e = w
		goto h
	}
c:
	x = *I(p.Add(a, u(f)))
	if x != 0 {
		f = x
		goto e
	}
d:
	Q = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(Q))
	R = base.AtomicLoad32_8u(m, l0, i(116))
	if R != 1 {
		goto l
	}
	S = 0
	base.AtomicStore32_8(m, l0, i(116), S)
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 0
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[11])) = X + 1
l:
	m.G0 = b + 160
	return
a:
	return
m:
	Fn58989(m, 0, 512239, 3728)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = 0
	h = *I(p.Add(a, v(u(d))+20))
	if h == g {
		c = g
		goto b
	}
	if u(h+50800016) < 50800000 {
		c = g
		goto b
	}
	C = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if l == C {
		c = 1
		goto b
	}
	D = Fn53277(m, l, h)
	a = m.M
	n = D ^ 1
	goto g
i:
	G = Fn53386(m, l0, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto m
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	r = J + 1
	*I(p.Add(a, u(l2))) = r
	s = r
	goto j
}
func Fn53484(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, j, q, O, y, P, l, Q, r, s, z, A, R, B, C, D i
	var E, F, t, S, T, n, G, d, b, e, H, V, o, W, J, K i
	var g, h, X, w, Y, L, c, Z, x, f, aa, ab, ac, ad, ae, af i
	var ag, ah i
	_ = ag
	N = m.G0
	j = N - 16
	m.G0 = j
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	if 50799999 < u(l0+50800016) {
		goto f
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(O+l0&3<<2)), 256, 4)))
	Fn53366(m, y, 7409)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	n = y
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4))) = l0
	G = n + 4
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if b == d {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j+12)), 0, 4)))
	H = base.I32_popcnt(b)
	if 1 < u(H) {
		goto h
	}
	o = (b + -1) & e
c:
	W = *I(p.Add(a, u(G)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(W+o<<2)), 0, 4)))
	if J == 0 {
		c = d
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if K == 0 {
		c = d
		goto a
	}
	g = K
i:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if e == h {
		goto j
	}
	if 1 < u(H) {
		goto k
	}
	w = h & (b + -1)
d:
	if w != o {
		c = d
		goto a
	}
l:
	L = *I(p.Add(a, u(g)))
	if L != 0 {
		g = L
		goto i
	}
	c = d
a:
	if c != 0 {
		goto m
	}
	x = 0
	f = n
e:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 116, 4)))
	ab = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(88), 4))), u(ab))
	ac = base.AtomicLoad32_8u(m, f, i(116))
	if ac != 1 {
		goto n
	}
	ad = 0
	base.AtomicStore32_8(m, f, i(116), ad)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 92, 4)))
	Fn57688(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = 0
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[11])) = ah + 1
n:
	m.G0 = j + 16
	return aa
f:
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if l != 0 {
		goto o
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	F = Q + l0&63<<2
p:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	Fn53366(m, t, 7409)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if l0 != 0 {
		n = t
		goto g
	}
	T = *I(p.Add(a, k[12]))
	x = T
	f = t
	goto e
b:
	return 0
o:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	s = *I(p.Add(a, u(l)))
	if r != s {
		goto q
	}
	B = 0
r:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	D = 2
	if B != 0 {
		goto s
	}
	E = C + l0&63<<(uint(D)%32)
t:
	F = E
	goto p
q:
	z = Fn9494(m, s, l0, (r-s)>>2)
	a = m.M
	if z != 0 {
		goto u
	}
	A = r
v:
	R = *I(p.Add(a, v(u(l))+4))
	B = base.B2i32(A != R)
	goto r
u:
	A = z
	goto v
s:
	E = C + l0&3<<(uint(D)%32) + 256
	goto t
m:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	x = Z
	f = n
	goto e
h:
	if u(e) < u(b) {
		o = e
		goto c
	}
	V = base.I32_rem_u_s(e, b)
	o = V
	goto c
j:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if Y != e {
		goto l
	}
	c = g
	goto a
k:
	if u(h) < u(b) {
		w = h
		goto d
	}
	X = base.I32_rem_u_s(h, b)
	w = X
	goto d
}
func Fn53506(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, h, k, b, l, e, n, o, q, r, s, t, w, x, y i
	var z, c, A, f, B, C, D, E, F, G, H, J, K, L i
	var N, O j
	_, _ = y, K
	g = m.G0
	d = g - 16
	m.G0 = d
	h = Fn57601(m, l0, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = Fn9646(m, d+4, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = Fn53436(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < t {
		goto c
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
c:
	if e == 0 {
		goto d
	}
	y = Fn57601(m, e, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn9058(m, e)
	a = m.M
d:
	c = Fn9646(m, d+4, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = Fn53437(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < G {
		goto f
	}
	H = *I(p.Add(a, u(c)))
	J = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, H, J&2147483647)
	a = m.M
f:
	if f == 0 {
		goto g
	}
	K = Fn57601(m, f, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn9058(m, f)
	a = m.M
g:
	m.G0 = d + 16
	return h
a:
	return 0
b:
	o = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < q {
		goto h
	}
	r = *I(p.Add(a, u(b)))
	s = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
e:
	C = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < D {
		goto i
	}
	E = *I(p.Add(a, u(c)))
	F = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn53742(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, h, l, n, o, q, r, s, t, w, x, y, z, A i
	var B, C, D, d, E, F, G, e, H, K, L, N, O, P, Q, c i
	var R j
	_, _, _, _, _ = n, s, x, B, E
	f = m.G0
	b = f - 16
	m.G0 = b
	g = base.AtomicLoad32_8u(m, l1, i(20))
	if g == 0 {
		goto d
	}
	h = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h+376)), 0, 4)))
	n = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, l2, i(20), 4))), base.Ui32(l)))
	o = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(0), 4))), base.Ui32(i(1))))
	if o|268435456 == -1 {
		goto e
	}
	c = 0
b:
	m.G0 = b + 16
	return c
c:
	P = 0
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[11])) = Q + 1
	c = P
	goto b
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(16), 4))), base.Ui32(i(1))))
	t = m.G1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+376)), 0, 4)))
	x = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, l2, i(20), 4))), base.Ui32(w)))
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(0), 4))), base.Ui32(i(1))))
	if y|268435456 != -1 {
		goto g
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	Fn57688(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[11])) = C + 1
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 5543
	*I(p.Add(a, v(u(b))+8)) = 513838
	R = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = R
	Fn52839(m, l0+32, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = 1
	E = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l1, i(16), 4))), base.Ui32(d)))
	F = Fn53745(m, b, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		c = d
		goto b
	}
	e = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(32), 4))), u(e))
	H = base.AtomicLoad32_8u(m, l0, i(60))
	if H != 1 {
		c = e
		goto b
	}
	K = 0
	base.AtomicStore32_8(m, l0, i(60), K)
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Fn57688(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	Fn57688(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
f:
	return 0
}
func Fn54147(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, e, n, o, f, q, c, r, s, t, w, x, y, z i
	var A, B, C, D, g, E, F, h, G, d, H, J, K, L, N, O i
	var P, Q, R, T i
	var U, V j
	_ = L
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 280, 4)))
	f = m.T0[o].(func(*base.Module, i) i)(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	c = Fn11138(m, b+4, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, f, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < B {
		goto f
	}
	C = *I(p.Add(a, u(c)))
	Fn9058(m, C)
	a = m.M
f:
	if w == 0 {
		goto c
	}
	D = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 280, 4)))
	h = m.T0[F].(func(*base.Module, i) i)(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	d = Fn11138(m, b+4, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 44, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, h, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto g
	}
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < R {
		goto c
	}
	T = *I(p.Add(a, u(d)))
	Fn9058(m, T)
	a = m.M
c:
	m.G0 = b + 16
	return
e:
	y = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < z {
		goto h
	}
	A = *I(p.Add(a, u(c)))
	Fn9058(m, A)
	a = m.M
h:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
a:
	return
b:
	goto a
g:
	O = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < P {
		goto i
	}
	Q = *I(p.Add(a, u(d)))
	Fn9058(m, Q)
	a = m.M
i:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
d:
	goto a
}
func Fn54233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, c, d, r, e, f, g, s, t, w, x, h, y, z, A, C i
	var k, l, n, D, E, F, G, o, H, K i
	var L, N j
	q = m.G0
	c = q - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = -1
	d = Fn54129(m, l0, 1, c+24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(c))+24))
	if d != 0 {
		goto c
	}
	f = -1
d:
	g = Fn7955(m, c+12, l0, 3, f, c+31)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if -1 < t {
		goto e
	}
	w = *I(p.Add(a, u(l2)))
	x = *I(p.Add(a, v(u(l2))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
e:
	L = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(l2))) = L
	h = 8
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+h)), 0, 4))) = y
	if l1 == 0 {
		goto f
	}
	Fn54134(m, l2, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < A {
		goto g
	}
	C = *I(p.Add(a, u(l3)))
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(k)
	*I(p.Add(a, v(u(l3))+4)) = k
h:
	if d == 0 {
		goto b
	}
	n = Fn7955(m, c+12, l0, e+4, -1, c+31)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = i(*S(p.Add(a, v(u(l3))+11)))
	if -1 < E {
		goto i
	}
	F = *I(p.Add(a, u(l3)))
	G = *I(p.Add(a, v(u(l3))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
i:
	N = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(l3))) = N
	o = 8
	H = *I(p.Add(a, base.MemoryEA(m, v(u(n+o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3+o)), 0, 4))) = H
	if l1 == 0 {
		goto b
	}
	Fn54134(m, l3, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
a:
	return
c:
	f = e + -3
	goto d
g:
	l = 0
	*B(p.Add(a, v(u(l3))+11)) = b(l)
	*B(p.Add(a, u(l3))) = b(l)
	goto h
}
func Fn54242(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, D, b, e, h, q, E, r, s, F, t, w, f, j, G, g i
	var x, k, y, l, n, z, H, A, B, o, C, J, d, K i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c != D {
		d = c
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(b) <= u(e) {
		goto b
	}
	h = c - b
	q = 2
	E = base.I32_div_s((b-e)>>(uint(q)%32)+1, i(-2))
	r = E << (uint(q) % 32)
	s = b + r
	if c == b {
		t = b
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, s, b, h)
d:
	F = *I(p.Add(a, v(u(l0))+4))
	t = F
c:
	*I(p.Add(a, v(u(l0))+4)) = t + r
	d = s + h
a:
	*I(p.Add(a, v(u(l0))+8)) = d + 4
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = K
	return
b:
	w = 1
	if c == e {
		goto e
	}
	f = (c - e) >> (uint(w) % 32)
f:
	j = Fn54245(m, l0, f, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto g
	}
	g = j + f&-4
	x = *I(p.Add(a, v(u(l0))+8))
	k = *I(p.Add(a, v(u(l0))+4))
	if x == k {
		o = g
		goto h
	}
	y = x - k
	l = k
	n = g
	z = y
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = H
	A = 4
	B = z + -4
	if B != 0 {
		l = l + A
		n = n + A
		z = B
		goto i
	}
	o = g + y
h:
	*I(p.Add(a, v(u(l0))+12)) = j + f<<2
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l0))+4)) = g
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = j
	if C == 0 {
		d = o
		goto a
	}
	Fn9058(m, C)
	a = m.M
	J = *I(p.Add(a, v(u(l0))+8))
	d = J
	goto a
e:
	f = w
	goto f
g:
	return
}
func Fn54244(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, D, b, e, h, q, E, r, s, F, t, w, f, j, G, g i
	var x, k, y, l, n, z, H, A, B, o, C, J, d, K i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c != D {
		d = c
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(b) <= u(e) {
		goto b
	}
	h = c - b
	q = 2
	E = base.I32_div_s((b-e)>>(uint(q)%32)+1, i(-2))
	r = E << (uint(q) % 32)
	s = b + r
	if c == b {
		t = b
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, s, b, h)
d:
	F = *I(p.Add(a, v(u(l0))+4))
	t = F
c:
	*I(p.Add(a, v(u(l0))+4)) = t + r
	d = s + h
a:
	*I(p.Add(a, v(u(l0))+8)) = d + 4
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = K
	return
b:
	w = 1
	if c == e {
		goto e
	}
	f = (c - e) >> (uint(w) % 32)
f:
	j = Fn54245(m, l0, f, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto g
	}
	g = j + f&-4
	x = *I(p.Add(a, v(u(l0))+8))
	k = *I(p.Add(a, v(u(l0))+4))
	if x == k {
		o = g
		goto h
	}
	y = x - k
	l = k
	n = g
	z = y
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = H
	A = 4
	B = z + -4
	if B != 0 {
		l = l + A
		n = n + A
		z = B
		goto i
	}
	o = g + y
h:
	*I(p.Add(a, v(u(l0))+12)) = j + f<<2
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l0))+4)) = g
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = j
	if C == 0 {
		d = o
		goto a
	}
	Fn9058(m, C)
	a = m.M
	J = *I(p.Add(a, v(u(l0))+8))
	d = J
	goto a
e:
	f = w
	goto f
g:
	return
}
func Fn54246(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, D, b, e, h, q, E, r, s, F, t, G, w, f, j, H i
	var g, x, k, y, l, n, z, J, A, B, o, C, K, d, L i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c != D {
		d = c
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(b) <= u(e) {
		goto b
	}
	h = c - b
	q = 2
	E = base.I32_div_s((b-e)>>(uint(q)%32)+1, i(-2))
	r = E << (uint(q) % 32)
	s = b + r
	if c == b {
		t = b
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, s, b, h)
d:
	F = *I(p.Add(a, v(u(l0))+4))
	t = F
c:
	*I(p.Add(a, v(u(l0))+4)) = t + r
	d = s + h
a:
	*I(p.Add(a, v(u(l0))+8)) = d + 4
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = L
	return
b:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	w = 1
	if c == e {
		goto e
	}
	f = (c - e) >> (uint(w) % 32)
f:
	j = Fn54245(m, G, f, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	g = j + f&-4
	x = *I(p.Add(a, v(u(l0))+8))
	k = *I(p.Add(a, v(u(l0))+4))
	if x == k {
		o = g
		goto h
	}
	y = x - k
	l = k
	n = g
	z = y
i:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = J
	A = 4
	B = z + -4
	if B != 0 {
		l = l + A
		n = n + A
		z = B
		goto i
	}
	o = g + y
h:
	*I(p.Add(a, v(u(l0))+12)) = j + f<<2
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l0))+4)) = g
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = j
	if C == 0 {
		d = o
		goto a
	}
	Fn9058(m, C)
	a = m.M
	K = *I(p.Add(a, v(u(l0))+8))
	d = K
	goto a
e:
	f = w
	goto f
g:
	return
}
func Fn55239(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, D, b, e, h, q, E, r, s, F, t, w, f, j, G, g i
	var x, k, y, l, n, z, H, A, B, o, C, J, d, K i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c != D {
		d = c
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(b) <= u(e) {
		goto b
	}
	h = c - b
	q = 2
	E = base.I32_div_s((b-e)>>(uint(q)%32)+1, i(-2))
	r = E << (uint(q) % 32)
	s = b + r
	if c == b {
		t = b
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, s, b, h)
d:
	F = *I(p.Add(a, v(u(l0))+4))
	t = F
c:
	*I(p.Add(a, v(u(l0))+4)) = t + r
	d = s + h
a:
	*I(p.Add(a, v(u(l0))+8)) = d + 4
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = K
	return
b:
	w = 1
	if c == e {
		goto e
	}
	f = (c - e) >> (uint(w) % 32)
f:
	j = Fn55242(m, l0, f, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto g
	}
	g = j + f&-4
	x = *I(p.Add(a, v(u(l0))+8))
	k = *I(p.Add(a, v(u(l0))+4))
	if x == k {
		o = g
		goto h
	}
	y = x - k
	l = k
	n = g
	z = y
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = H
	A = 4
	B = z + -4
	if B != 0 {
		l = l + A
		n = n + A
		z = B
		goto i
	}
	o = g + y
h:
	*I(p.Add(a, v(u(l0))+12)) = j + f<<2
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l0))+4)) = g
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = j
	if C == 0 {
		d = o
		goto a
	}
	Fn9058(m, C)
	a = m.M
	J = *I(p.Add(a, v(u(l0))+8))
	d = J
	goto a
e:
	f = w
	goto f
g:
	return
}
func Fn55241(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, D, b, e, h, q, E, r, s, F, t, w, f, j, G, g i
	var x, k, y, l, n, z, H, A, B, o, C, J, d, K i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c != D {
		d = c
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(b) <= u(e) {
		goto b
	}
	h = c - b
	q = 2
	E = base.I32_div_s((b-e)>>(uint(q)%32)+1, i(-2))
	r = E << (uint(q) % 32)
	s = b + r
	if c == b {
		t = b
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, s, b, h)
d:
	F = *I(p.Add(a, v(u(l0))+4))
	t = F
c:
	*I(p.Add(a, v(u(l0))+4)) = t + r
	d = s + h
a:
	*I(p.Add(a, v(u(l0))+8)) = d + 4
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = K
	return
b:
	w = 1
	if c == e {
		goto e
	}
	f = (c - e) >> (uint(w) % 32)
f:
	j = Fn55242(m, l0, f, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto g
	}
	g = j + f&-4
	x = *I(p.Add(a, v(u(l0))+8))
	k = *I(p.Add(a, v(u(l0))+4))
	if x == k {
		o = g
		goto h
	}
	y = x - k
	l = k
	n = g
	z = y
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = H
	A = 4
	B = z + -4
	if B != 0 {
		l = l + A
		n = n + A
		z = B
		goto i
	}
	o = g + y
h:
	*I(p.Add(a, v(u(l0))+12)) = j + f<<2
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l0))+4)) = g
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = j
	if C == 0 {
		d = o
		goto a
	}
	Fn9058(m, C)
	a = m.M
	J = *I(p.Add(a, v(u(l0))+8))
	d = J
	goto a
e:
	f = w
	goto f
g:
	return
}
func Fn55243(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, D, b, e, h, q, E, r, s, F, t, G, w, f, j, H i
	var g, x, k, y, l, n, z, J, A, B, o, C, K, d, L i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c != D {
		d = c
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(b) <= u(e) {
		goto b
	}
	h = c - b
	q = 2
	E = base.I32_div_s((b-e)>>(uint(q)%32)+1, i(-2))
	r = E << (uint(q) % 32)
	s = b + r
	if c == b {
		t = b
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, s, b, h)
d:
	F = *I(p.Add(a, v(u(l0))+4))
	t = F
c:
	*I(p.Add(a, v(u(l0))+4)) = t + r
	d = s + h
a:
	*I(p.Add(a, v(u(l0))+8)) = d + 4
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = L
	return
b:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	w = 1
	if c == e {
		goto e
	}
	f = (c - e) >> (uint(w) % 32)
f:
	j = Fn55242(m, G, f, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	g = j + f&-4
	x = *I(p.Add(a, v(u(l0))+8))
	k = *I(p.Add(a, v(u(l0))+4))
	if x == k {
		o = g
		goto h
	}
	y = x - k
	l = k
	n = g
	z = y
i:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = J
	A = 4
	B = z + -4
	if B != 0 {
		l = l + A
		n = n + A
		z = B
		goto i
	}
	o = g + y
h:
	*I(p.Add(a, v(u(l0))+12)) = j + f<<2
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l0))+4)) = g
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = j
	if C == 0 {
		d = o
		goto a
	}
	Fn9058(m, C)
	a = m.M
	K = *I(p.Add(a, v(u(l0))+8))
	d = K
	goto a
e:
	f = w
	goto f
g:
	return
}
func Fn55974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, g, s, c, h, t, k, w, x, y, z, l, A, B, d i
	var C, e, n, D, E, o, F, G, H, J, q, K, L, N, O, P i
	var Q, R, S, T, f i
	var U, V j
	_, _, _, _ = x, S, U, V
	r = m.G0
	b = r - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	g = Fn55972(m, l0, l2, b+28)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g != 10 {
		f = g
		goto b
	}
	c = *I(p.Add(a, v(u(b))+28))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	*I(p.Add(a, v(u(h))+16)) = t | 1
	k = Fn55937(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k == 10 {
		goto c
	}
	x = Fn55920(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = k
b:
	m.G0 = b + 32
	return f
a:
	return 0
c:
	z = *I(p.Add(a, v(u(c))+40))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 100, 4)))
	B = *I(p.Add(a, v(u(l))+52))
	d = Fn55959(m, A, i(u(B)>>10)&1023)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	e = 0
	n = Fn55936(m, c, d, e, e, e, e, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if n != 10 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if F&16777215 != 1030 {
		q = o
		goto f
	}
	U = Fn55943(m, d, 0, b+8, 4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(d))+12))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	q = J
f:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 36, 4)))
	if K&16777215 != 2054 {
		goto g
	}
	V = Fn55943(m, d, 1, b+16, 8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn55975(m, N, b+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn55938(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 1502 {
		goto d
	}
e:
	Fn55935(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn55920(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = n
	goto b
}
func Fn56081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aU, h, o, aV, aW, aX, q, ad, aY, j, ae, r, af, s, t, ag i
	var w, x, ah, y, ai, z, aj, ak, al, am, an, aZ, a0, ao, A, C i
	var ap, D, aq, E, ar, as, k, a1, e, a2, a3, a4, a5, at, a6, a7 i
	var au, a8, a9, f, ba, c, g, bb, F, bc, G, H, bd, av, l, aw i
	var be, bf, J, bg, ax, K, L, ay, N, az, O, aA, aB, aC, n, P i
	var aD, Q, R, aE, S, aF, T, aG, aH, bh, bi, U, V, aI, W, aJ i
	var X, aK, aL, Y, Z, aM, aa, aN, ab, aO, aP, d, bj, aQ, bk, aR i
	var bl, bm, bn, bo, bp, aS, bq, aT, br, bs, ac i
	_ = br
	aU = m.G0
	h = aU - 16
	m.G0 = h
	o = l0 + 552
	aV = Fn22199(m, o)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	if aV == 0 {
		goto k
	}
	ac = -5
d:
	m.G0 = h + 16
	return ac
k:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 564, 4)))
	q = aX + 132
	ad = 0
	aY = m.G0
	j = aY - 16
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if u(r) <= u(ae) {
		an = ad
		goto e
	}
	af = 0
	s = ae
	t = -1
l:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if ag == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = ag
	w = 0
	x = j + 8
n:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if ah == 0 {
		goto o
	}
	y = 0
	ai = t - w
p:
	z = 1
	aj = ai + z
	if i(u(ah)>>(uint(y)%32))&z == 0 {
		y = y + z
		ai = aj
		goto p
	}
	k = aj
f:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	if u(a1) <= u(k) {
		goto g
	}
	e = k
q:
	a2 = *I(p.Add(a, v(u(l0))+504))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 32, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4+e<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a2)), 4, 4))) = a5
	at = Fn53015(m, l0, l1, l2)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if at != 0 {
		aQ = at
		goto h
	}
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	if a7&66 == 0 {
		goto r
	}
	au = Fn22197(m, o, e, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	if au != 0 {
		aQ = au
		goto h
	}
r:
	a9 = *I(p.Add(a, v(u(l0))+564))
	f = a9 + 132
	ba = m.G0
	c = ba - 16
	g = e + 1
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if u(bb) <= u(g) {
		d = -1
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	bc = *I(p.Add(a, u(f)))
	G = i(u(g) >> 5)
	H = bc + G<<2
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = bd
	av = 3
	l = i(u(g)>>(uint(av)%32)) & av
	if l == 0 {
		goto i
	}
	if l == 0 {
		goto i
	}
	base.MemoryFill(m, c+8, i(0), l)
i:
	aw = c + 8 | l
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	bf = be & (i(255) << (uint(g&7) % 32))
	*B(p.Add(a, u(aw))) = b(bf)
	J = *I(p.Add(a, v(u(c))+8))
	if H != F {
		goto s
	}
	bg = *I(p.Add(a, v(u(f))+8))
	ax = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = J & (bg ^ ax)
	K = 0
	L = g&-32 + ax
t:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+K)), 0, 1))))
	if ay == 0 {
		goto u
	}
	N = 0
	az = L
v:
	O = 1
	aA = az + O
	if i(u(ay)>>(uint(N)%32))&O == 0 {
		N = N + O
		az = aA
		goto v
	}
	d = aA
a:
	bj = *I(p.Add(a, v(u(l0))+572))
	if u(bj) <= u(d) {
		goto g
	}
	e = d
	goto q
b:
	return 0
g:
	ac = 0
	goto d
j:
	k = -1
	goto f
e:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	a0 = *I(p.Add(a, v(u(q))+8))
	ao = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4))) = aZ & (a0 ^ ao)
	A = ad
	C = an + ao
w:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+12+A)), 0, 1))))
	if ap == 0 {
		goto x
	}
	D = 0
	aq = C
y:
	E = 1
	ar = aq + E
	if i(u(ap)>>(uint(D)%32))&E == 0 {
		D = D + E
		aq = ar
		goto y
	}
	k = ar
	goto f
z:
	an = al << 5
	goto e
m:
	al = af + 1
	am = s + 4
	if u(am) < u(r) {
		af = al
		s = am
		t = t + 32
		goto l
	}
	goto z
o:
	ak = w + -8
	if ak != -32 {
		w = ak
		x = x + 1
		goto n
	}
	goto j
x:
	as = A + 1
	if as != 4 {
		A = as
		C = C + 8
		goto w
	}
	goto j
h:
	bk = i(*B(p.Add(a, v(u(l0))+569)))
	if bk != 0 {
		goto A
	}
	aR = 213641
B:
	bl = *I(p.Add(a, v(u(l0))+8))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 232, 4)))
	bn = *I(p.Add(a, v(u(l0))+4))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 196, 4)))
	bp = *I(p.Add(a, v(u(l0))+688))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 28, 4)))
	if aS != 0 {
		goto C
	}
	aT = 0
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = aT
	br = Fn22198(m, o, l1, 256, 213874, bo, bm, 321415, aR, h)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	ac = aQ
	goto d
c:
	d = -1
	goto a
s:
	if J != 0 {
		goto E
	}
	aC = H
	n = G<<5 | 31
F:
	P = aC + 4
	if u(F) <= u(P) {
		goto G
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if aD == 0 {
		aC = P
		n = n + 32
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aD
	Q = 0
	R = n
H:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+Q)), 0, 1))))
	if aE == 0 {
		goto I
	}
	S = 0
	aF = R
J:
	T = 1
	aG = aF + T
	if i(u(aE)>>(uint(S)%32))&T == 0 {
		S = S + T
		aF = aG
		goto J
	}
	d = aG
	goto a
u:
	aB = K + 1
	if aB != 4 {
		K = aB
		L = L + 8
		goto t
	}
	goto c
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = J
	Y = 0
	Z = G<<5 + -1
K:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+Y)), 0, 1))))
	if aM == 0 {
		goto L
	}
	aa = 0
	aN = Z
M:
	ab = 1
	aO = aN + ab
	if i(u(aM)>>(uint(aa)%32))&ab == 0 {
		aa = aa + ab
		aN = aO
		goto M
	}
	d = aO
	goto a
G:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	bi = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = bh & (bi ^ -1)
	U = 0
	V = c + 12
N:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if aI == 0 {
		goto O
	}
	W = 0
	aJ = n - U
P:
	X = 1
	aK = aJ + X
	if i(u(aI)>>(uint(W)%32))&X == 0 {
		W = W + X
		aJ = aK
		goto P
	}
	d = aK
	goto a
I:
	aH = Q + 1
	if aH != 4 {
		Q = aH
		R = R + 8
		goto H
	}
	goto c
O:
	aL = U + -8
	if aL != -32 {
		U = aL
		V = V + 1
		goto N
	}
	goto c
L:
	aP = Y + 1
	if aP != 4 {
		Y = aP
		Z = Z + 8
		goto K
	}
	goto c
A:
	aR = 213610
	goto B
C:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(aS+e<<2)), 0, 4)))
	aT = bq
	goto D
}
func Fn56518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, h, l, n, o, q, r, s, t, c, w, d, x, y i
	var e, z, A, B, C, D, E, F, G, H i
	var K, L, N j
	_, _, _ = l, s, G
	f = m.G0
	b = f - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = l0
	g = Fn15245(m, l0, 256)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
	l = Fn52812(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn52798(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	s = Fn54080(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18515120, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 192
	*I(p.Add(a, v(u(b))+56)) = 339256
	K = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, v(u(b))+24)) = K
	Fn52839(m, c+16, b+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+60)) = b + 32
	*I(p.Add(a, v(u(b))+56)) = b + 36
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	L = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, v(u(b))+16)) = L
	Fn56543(m, b+48, x, d, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+52)) = b + 32
	*I(p.Add(a, v(u(b))+48)) = b + 36
	e = *I(p.Add(a, v(u(c))+8))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	N = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(b))+8)) = N
	Fn56543(m, b+40, z, e, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(16), 4))), u(B))
	C = base.AtomicLoad32_8u(m, c, i(44))
	if C != 1 {
		goto b
	}
	D = 0
	base.AtomicStore32_8(m, c, i(44), D)
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	Fn57688(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[11])) = H + 1
b:
	m.G0 = b + 64
	return 0
a:
	return 0
}
func Fn56815(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, c, P, d, q, r, s, t, Q, R, w, e, f, S, T, U i
	var x, V, W, X, Y, y, k, z, Z, A, aa, l, C, ab, D, g i
	var E, F, ac, ad, ae, af, n, G, K, L, N, o i
	var ag, ah j
	_ = W
	O = m.G0
	c = O - 32
	m.G0 = c
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 48, 4)))
	q = 24
	r = 65280
	s = 8
	t = d<<(uint(q)%32) | d&r<<(uint(s)%32) | (i(u(d)>>(uint(s)%32))&r | i(u(d)>>(uint(q)%32)))
	if t != -1 {
		goto c
	}
	o = 0
b:
	m.G0 = c + 32
	return o
c:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 24, 4)))
	w = t
	e = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = w
	*I(p.Add(a, v(u(c))+16)) = R
	f = c + 8
	S = *I(p.Add(a, v(u(l0))+8))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 20, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 48, 4)))
	x = i(u(U)>>1) & 15
	if x != 0 {
		goto e
	}
	ag = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = ag
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 258
	*I(p.Add(a, v(u(c))+24)) = 503626
	ah = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = ah
	l = 0
	C = Fn53750(m, c+16, c+8, 2, l, l, c, l1, l)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 184, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 2))))
	F = 8
	switch (E<<(uint(F)%32)|i(u(E)>>(uint(F)%32)))&65535 + -26 {
	case 0:
		goto g
	default:
		n = e
	case 2:
		o = e
		goto b
	}
h:
	G = 24
	K = 65280
	L = 8
	N = g<<(uint(G)%32) | g&K<<(uint(L)%32) | (i(u(g)>>(uint(L)%32))&K | i(u(g)>>(uint(G)%32)))
	if N != -1 {
		w = N
		e = n
		goto d
	}
	o = n
	goto b
e:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = V&-131072 | i(512)<<(uint(x)%32)&130048
	W = 0
	X = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	Y = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	y = (X | Y<<16) & 131071
	if y != 0 {
		goto i
	}
	k = 147456
j:
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 2))) = h(k)
	z = c + 14
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	A = 16
	aa = i(u(Z<<(uint(A)%32)&16515072|k) >> (uint(A) % 32))
	*B(p.Add(a, u(z))) = b(aa)
	goto f
i:
	k = y | 131072
	goto j
a:
	return 0
g:
	ac = *I(p.Add(a, v(u(l0))+8))
	Fn54452(m, ac, C, -1, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, u(l0)))
	Fn57541(m, ae+48, -1, 4, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	n = e + 1
	goto h
}
func Fn56899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, g, f, r, s, c, e, t, w, x, y, z, A, C, E i
	var F, G, H, K i
	var L, h, N, l, O, n, P, o d
	var Q j
	_, _ = y, H
	q = m.G0
	b = q - 64
	m.G0 = b
	g = l0 | 32
	if l0&256 != 0 {
		goto c
	}
	f = Fn56898(m, g, l1, l4, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 49, 1))))
	if s&32 == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 4)))
	L = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	if base.F64_gt(L, h) == 0 {
		goto d
	}
	*D(p.Add(a, u(c))) = h
d:
	N = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_gt(N, l) == 0 {
		goto e
	}
	*D(p.Add(a, v(u(c))+16)) = l
e:
	O = *D(p.Add(a, v(u(c))+8))
	n = *D(p.Add(a, v(u(e))+8))
	if base.F64_lt(O, n) == 0 {
		goto f
	}
	*D(p.Add(a, v(u(c))+8)) = n
f:
	P = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if base.F64_lt(P, o) == 0 {
		goto b
	}
	*D(p.Add(a, v(u(c))+24)) = o
b:
	m.G0 = b + 64
	return
c:
	t = Fn56903(m, b+16, l2, l1, 0, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 403
	*I(p.Add(a, v(u(b))+8)) = 505535
	Q = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = Q
	Fn52839(m, l3, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn56952(m, t, l3, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l3, i(0), 4))), u(A))
	C = base.AtomicLoad32_8u(m, l3, i(28))
	if C != 1 {
		goto b
	}
	E = 0
	base.AtomicStore32_8(m, l3, i(28), E)
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	Fn57688(m, F)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		H = 0
		K = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
		*I(p.Add(a, k[11])) = K + 1
		goto b
	}
a:
	return
}
func Fn57506(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, U, b, E, g, F, G, z, V, W, A, H, h, f, K, X i
	var k, Y, L, Z, l, aa i
	var c, N, O, P, Q, R, S, T, d, n, o, q, r, s, t, w j
	var e, x, y, C j
	D = 0
	U = m.G0
	b = U - 48
	m.G0 = b
	E = l1 + 18
	if u(l2) < u(E) {
		h = D
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = 24
	G = 65280
	z = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = g<<(uint(F)%32) | g&G<<(uint(z)%32) | (i(u(g)>>(uint(z)%32))&G | i(u(g)>>(uint(F)%32)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	N = 56
	O = 65280
	P = 40
	Q = 16711680
	R = 24
	S = 4278190080
	T = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c<<(uint(N)%64) | c&O<<(uint(P)%64) | (c&Q<<(uint(R)%64) | c&S<<(uint(T)%64)) | (j(v(c)>>(uint(T)%64))&S | j(v(c)>>(uint(R)%64))&Q | (j(v(c)>>(uint(P)%64))&O | j(v(c)>>(uint(N)%64))))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))))
	A = E + V<<(uint(z)%32) + W
	H = A + 16
	if u(l2) < u(H) {
		h = D
		goto c
	}
	d = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	n = 56
	o = 65280
	q = 40
	r = 16711680
	s = 24
	t = 4278190080
	w = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = d<<(uint(n)%64) | d&o<<(uint(q)%64) | (d&r<<(uint(s)%64) | d&t<<(uint(w)%64)) | (j(v(d)>>(uint(w)%64))&t | j(v(d)>>(uint(s)%64))&r | (j(v(d)>>(uint(q)%64))&o | j(v(d)>>(uint(n)%64))))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = e<<(uint(n)%64) | e&o<<(uint(q)%64) | (e&r<<(uint(s)%64) | e&t<<(uint(w)%64)) | (j(v(e)>>(uint(w)%64))&t | j(v(e)>>(uint(s)%64))&r | (j(v(e)>>(uint(q)%64))&o | j(v(e)>>(uint(n)%64))))
	h = H
c:
	if h == 0 {
		goto a
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	C = *J(p.Add(a, v(u(b))+16))
	if C == 0 {
		goto d
	}
	if C != 10000 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = f
	K = b + 28
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = K
	Fn57504(m, b+40, l0+84, K, 9958345, b+36, b+35)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 8))) = x
	*J(p.Add(a, v(u(k))+40)) = y
	*J(p.Add(a, v(u(k))+32)) = 0
	*I(p.Add(a, v(u(k))+24)) = f
	Fn57507(m, l0, f, 10000, y, x)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
a:
	m.G0 = b + 48
	return h
e:
	Fn57507(m, l0, f, C, y, x)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto a
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = f
	L = b + 28
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = L
	Fn57504(m, b+40, l0+84, L, 9958345, b+36, b+35)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 8))) = x
		*J(p.Add(a, v(u(l))+40)) = y
		*J(p.Add(a, v(u(l))+32)) = 0
		*I(p.Add(a, v(u(l))+24)) = f
		goto a
	}
b:
	return 0
}
func Fn57572(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, d, b, l, f, n, o, e, q, r, s, t, w, x, y i
	var z, A, C, D, E i
	var F, g, G, H j
	_, _ = A, D
	h = m.G0
	c = h - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *J(p.Add(a, v(u(l0))+8))
	g = *J(p.Add(a, u(l0)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 80
	*I(p.Add(a, v(u(c))+8)) = 500527
	G = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = G
	Fn53641(m, b+240, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = g
c:
	if d != 0 {
		goto d
	}
	e = 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = e
	H = *J(p.Add(a, v(u(b))+48))
	if H != 0 {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	r = i(*B(p.Add(a, v(u(b))+23)))
	Fn54921(m, q+r*9120, b, F)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	t = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(240), 4))), u(t))
	w = base.AtomicLoad32_8u(m, b, i(256))
	if w != 1 {
		goto f
	}
	x = 0
	base.AtomicStore32_8(m, b, i(256), x)
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 244, 4)))
	Fn57688(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[11])) = C + 1
f:
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18471548, 4)))
	*I(p.Add(a, k[13])) = E + 1
	m.G0 = c + 16
	return
a:
	return
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	if f == 0 {
		e = d
		goto b
	}
	if f == d {
		e = d
		goto b
	}
	Fn58989(m, 216401, 340107, 1348)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57624(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var l, a, c, d, n, f, o, q, r, s, t, g, h, w, x, y i
	var z, j, A, C, D, e i
	_, _, _ = q, x, C
	l = m.G0
	a = l - 4544
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4540, 4))) = l0
	base.MemoryFill(m, a+472, i(0), i(4064))
	c = 1
	d = Fn57622(m, l0, a+472, c, l1)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d == 10 {
		goto d
	}
	if d == 1504 {
		e = c
		goto b
	}
	if d != 1000 {
		goto e
	}
	f = Fn53089(m, a+320, 1, 12883, a+4540)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150416
	q = Fn59015(m, f)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	e = 0
b:
	m.G0 = a + 4544
	return e
f:
	j = Fn53089(m, a+12, 1, 12885, a+4540)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(j)), 0, 4))) = 11150416
	C = Fn59015(m, j)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
e:
	Fn58989(m, 956365, 515009, 5900)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	s = *I(p.Add(b, v(u(a))+v(k[14])))
	if s != 5 {
		goto f
	}
	t = i(*B(p.Add(b, v(u(a))+v(k[15]))))
	if t != 0 {
		e = c
		goto b
	}
	if l1 != 0 {
		goto g
	}
	g = 373614
h:
	*I(p.Add(b, v(u(a))+316)) = g
	h = Fn52846(m, a+164, 1, 12884, a+4540, a+316)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150416
	x = Fn59015(m, h)
	b = m.M
	y = m.ExcPending
	if y == 0 {
		goto c
	}
a:
	return 0
g:
	g = 492509
	goto h
}
func Fn58362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, c, f, l, n, e, o, q, r, s, g, t, w, h, x, y i
	var z, A, d i
	var C j
	_, _ = x, z
	k = m.G0
	c = k - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 3408
	*I(p.Add(a, v(u(c))+8)) = 512284
	C = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = C
	f = Fn54335(m, l1, 1, l3, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(f)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	switch n + -1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
		d = 1
	}
b:
	m.G0 = c + 16
	return d
c:
	return 0
a:
	d = 1
	goto b
d:
	z = Fn56607(m, l1, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	goto a
e:
	t = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	w = *I(p.Add(a, v(u(l1))+8))
	h = (t + -1) & w
	switch h + -99 {
	case 0, 2:
		d = 1
		goto b
	default:
	}
	if l2 != 0 {
		goto a
	}
	if h&-5 == 112 {
		goto a
	}
	x = Fn54338(m, l1, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	goto a
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	switch o + -2 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		d = 1
		goto b
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4))) = 3
	goto e
f:
	e = f ^ 1
	if l2 == 0 {
		d = e
		goto b
	}
	if e == 0 {
		d = e
		goto b
	}
	goto d
j:
	if l2 == 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	s = *I(p.Add(a, v(u(l1))+8))
	g = (r + -1) & s
	switch g + -99 {
	case 0, 2:
		d = 1
		goto b
	default:
	}
	if g&-5 != 112 {
		goto d
	}
	goto a
i:
	*I(p.Add(a, v(u(l1))+128)) = 3
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 4)))
	if q == 2 {
		goto e
	}
	goto a
	goto a
}
func Fn58574(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, l, n, o, q, r, s, t, w, x, c, y, d, z i
	var e, A, B, C, D, E, F, G, H, K, f, L, N, O, P, Q i
	var R, T i
	var U, V, W j
	_, _, _, _, _ = n, q, y, A, N
	g = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	l = i(*S(p.Add(a, base.MemoryEA(m, 0, 18515119, 1))))
	if l < g {
		goto b
	}
	n = 0
	o = *I(p.Add(a, k[18]))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = o
	U = *J(p.Add(a, k[16]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = U
c:
	Fn58575(m, b+4, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	y = base.B2i32(c < 0)
	if c < 0 {
		goto d
	}
	d = b + 4
e:
	z = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto f
	}
	e = c
g:
	A = Fn7953(m, l0, d, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto h
	}
	G = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < G {
		goto i
	}
	H = *I(p.Add(a, v(u(b))+4))
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, H, K&2147483647)
	a = m.M
i:
	f = *I(p.Add(a, k[19]))
	L = Fn9478(m, f)
	a = m.M
	N = Fn7953(m, l0, f, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.G0 = b + 16
	return
b:
	q = 0
	r = *I(p.Add(a, k[16]))
	s = *I(p.Add(a, k[17]))
	Fn7948(m, l0, r, s)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto c
	}
j:
	return
a:
	P = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < Q {
		goto k
	}
	R = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, R, T&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto j
h:
	C = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < D {
		goto l
	}
	E = *I(p.Add(a, v(u(b))+4))
	F = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, E, F&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
d:
	d = x
	goto e
f:
	e = z
	goto g
}
func Fn58930(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, r, s, k, l, t, w, x, d, e, y, n, o, q, z, A i
	var f i
	var c, g, C j
	h = 0
	r = m.G0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 1))) = b(h)
	*I(p.Add(a, v(u(l0))+56)) = h
	*I(p.Add(a, v(u(l0))+8)) = l1
	c = 0
	*J(p.Add(a, u(l0))) = c
	*J(p.Add(a, v(u(l0))+32)) = c
	*J(p.Add(a, v(u(l0))+12)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+45)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = c
	if 511 < u(l1) {
		goto b
	}
	Fn58989(m, 1415503, 339501, 60)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return l0
a:
	A = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = r
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if f == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = f
	Fn9058(m, f)
	a = m.M
e:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return 0
b:
	k = 0
	*B(p.Add(a, v(u(l0))+60)) = b(k)
	*I(p.Add(a, v(u(l0))+56)) = k
	l = l0 + 32
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+45)), 0, 8))) = g
	Fn53123(m, l, 74, 503479, 386)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	if w == 0 {
		goto f
	}
	Fn58989(m, 203314, 339501, 64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
f:
	d = *I(p.Add(a, v(u(l0))+8))
	e = Fn9060(m, 1, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = e
	*I(p.Add(a, v(u(l0))+4)) = e
	*I(p.Add(a, u(l0))) = e + d&-512
	n = d >> 9
	o = 16
	if u(n) < u(o) {
		goto g
	}
	q = o
h:
	Fn58925(m, l0, q)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
g:
	q = n
	goto h
}
func Fn59495(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, g, r, b, c, d, s, t, w, k, x, y, z, l, e, n i
	var A, B, C, D, E, F, G i
	var f, o j
	_ = F
	q = m.G0
	g = q - 16
	m.G0 = g
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < r {
		goto d
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = f
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = c
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 536, 2))) = h(c)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d+36)), 0, 8))) = f
	*I(p.Add(a, v(u(d))+8)) = c
	*I(p.Add(a, v(u(d))+24)) = -1
	s = *I(p.Add(a, u(l2)))
	if c < s {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	k = m.T0[w].(func(*base.Module, i, i, i, i) i)(m, l0+16, l1, 0, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *I(p.Add(a, u(l2)))
	if 0 < y {
		goto a
	}
	if k != 0 {
		goto e
	}
	*I(p.Add(a, u(l2))) = 7
a:
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 8))) = o
	l = 11254696
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+180)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = l
	e = *I(p.Add(a, v(u(l0))+164))
	n = l0 + 168
	if e == n {
		goto c
	}
	if e == 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	m.T0[B].(func(*base.Module, i))(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
c:
	*I(p.Add(a, v(u(l0))+164)) = n
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
d:
	m.G0 = g + 16
	return
b:
	return
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	*I(p.Add(a, v(u(k))+8)) = z & -9
	goto a
}
func Fn60404(m *base.Module) int32 {
	a := m.M
	var j, l, n, c, o, f, q, r, s, d, t, g, v, w, x, e i
	var y, h, z, A, b i
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18527468, 4)))
	Fn60048(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	*I(p.Add(a, k[20])) = n
	c = *I(p.Add(a, k[21]))
	if c == 11206224 {
		goto b
	}
	o = 0
	f = *I(p.Add(a, k[27]))
	if f == o {
		goto e
	}
	q = *I(p.Add(a, k[28]))
	m.T0[f].(func(*base.Module, i, i))(m, q, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = 0
	*I(p.Add(a, k[21])) = s
	d = *I(p.Add(a, k[22]))
	if d == 11206224 {
		goto c
	}
	t = 0
	g = *I(p.Add(a, k[27]))
	if g == t {
		goto f
	}
	v = *I(p.Add(a, k[28]))
	m.T0[g].(func(*base.Module, i, i))(m, v, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = 0
	*I(p.Add(a, k[22])) = x
	e = *I(p.Add(a, k[23]))
	if e == 11206224 {
		goto d
	}
	y = 0
	h = *I(p.Add(a, k[27]))
	if h == y {
		goto g
	}
	z = *I(p.Add(a, k[28]))
	m.T0[h].(func(*base.Module, i, i))(m, z, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	b = 0
	*I(p.Add(a, k[24])) = b
	*I(p.Add(a, k[23])) = b
	*I(p.Add(a, k[25])) = b
	*I(p.Add(a, k[26])) = b
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(18527460), 4))), u(b))
	return 1
a:
	return 0
e:
	Fn9058(m, c)
	a = m.M
	goto b
f:
	Fn9058(m, d)
	a = m.M
	goto c
g:
	Fn9058(m, e)
	a = m.M
	goto d
}
func Fn60510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, e, d, al, Q, R, S, f, T, U, l, n, V, o, am, an i
	var q, r, W, s, t, g, w, ao, ap, X, Y, Z, x, aa, ab, y i
	var z, ac, A, aq, ar, B, C, ad, D, E, h, ae, F, af, as, ag i
	var at, ah, ai, G, J, K, j, L, au, av, N, aj, O, P, k, ak i
	var aw, b i
	c = -1
	if l3 == 0 {
		b = c
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if e == 0 {
		b = c
		goto a
	}
	d = l1 & 268435455
	switch i(u(l1)>>28) + -2 {
	case 0:
		goto b
	default:
		b = c
	case 2:
		goto c
	case 3:
		goto d
	}
a:
	return b
c:
	if d == 0 {
		b = c
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ah = at + d<<2
	ai = ah + 4
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if G < 1 {
		goto e
	}
	J = G
	K = 0
f:
	j = i(u(K+J) >> 1)
	L = *I(p.Add(a, base.MemoryEA(m, v(u(ai+j<<2)), 0, 4)))
	if L < 0 {
		goto g
	}
	au = *I(p.Add(a, v(u(l0))+4))
	N = au + L
h:
	aj = Fn9471(m, e, N)
	a = m.M
	if 0 <= aj {
		goto i
	}
	O = j
	P = K
j:
	if P < O {
		J = O
		K = P
		goto f
	}
e:
	k = -1
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = k
	if k < 0 {
		b = c
		goto a
	}
	ak = 2
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(ai+G<<(uint(ak)%32)+k<<(uint(ak)%32))), 0, 4)))
	b = aw
	goto a
d:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	X = 1
	Y = ap + d<<(uint(X)%32)
	Z = Y + 2
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 2))))
	if x < X {
		goto l
	}
	aa = 0
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	y = x
	z = aa
m:
	ac = z + y
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(Z+ac&-2)), 0, 2))))
	if ab <= A {
		goto n
	}
	aq = *I(p.Add(a, v(u(l0))+4))
	B = aq + A
o:
	C = i(u(ac) >> 1)
	ad = Fn9471(m, e, B)
	a = m.M
	if 0 <= ad {
		goto p
	}
	D = C
	E = z
q:
	if E < D {
		y = D
		z = E
		goto m
	}
l:
	h = -1
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = h
	if h < 0 {
		b = c
		goto a
	}
	ae = 1
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(Z+h<<(uint(ae)%32)+x<<(uint(ae)%32))), 0, 2))))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if F < af {
		ag = F
		goto s
	}
	as = *I(p.Add(a, v(u(l0))+28))
	ag = F - af + as
s:
	return ag | 1610612736
b:
	if d == 0 {
		b = c
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Q = 2
	R = al + d<<(uint(Q)%32)
	S = R + Q
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 2))))
	if f < 1 {
		goto t
	}
	T = 0
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	l = f
	n = T
u:
	V = n + l
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(S+V&-2)), 0, 2))))
	if U <= o {
		goto v
	}
	am = *I(p.Add(a, v(u(l0))+4))
	q = am + o
w:
	r = i(u(V) >> 1)
	W = Fn9471(m, e, q)
	a = m.M
	if 0 <= W {
		goto x
	}
	s = r
	t = n
y:
	if t < s {
		l = s
		n = t
		goto u
	}
t:
	g = -1
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = g
	if g < 0 {
		b = c
		goto a
	}
	w = 1
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(S+f<<(uint(w)%32)+(f^-1)&w<<(uint(w)%32)+g<<2)), 0, 4)))
	return ao
A:
	*I(p.Add(a, u(l3))) = q
	g = r
	goto z
v:
	an = *I(p.Add(a, v(u(l0))+12))
	q = an + o + (T - U)
	goto w
x:
	if W == 0 {
		goto A
	}
	s = l
	t = r + 1
	goto y
B:
	*I(p.Add(a, u(l3))) = B
	h = C
	goto r
n:
	ar = *I(p.Add(a, v(u(l0))+12))
	B = ar + A + (aa - ab)
	goto o
p:
	if ad == 0 {
		goto B
	}
	D = y
	E = C + 1
	goto q
C:
	*I(p.Add(a, u(l3))) = N
	k = j
	goto k
g:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	N = av + L&2147483647
	goto h
i:
	if aj == 0 {
		goto C
	}
	O = J
	P = j + 1
	goto j
}
func Fn60904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, q, g, r, h, s, t, c, w, x, y, z, A, B, j i
	var C, E, e, k, F, f, l, G, H i
	var n, K, L, N d
	_ = y
	o = m.G0
	b = o - 16
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	g = *I(p.Add(a, v(u(l1))+4))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4)))
	h = (r<<4 + 23) & -16
	if u(q-g) < u(h) {
		goto c
	}
	*I(p.Add(a, v(u(l1))+4)) = g + h
	c = g
d:
	if c == 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	w = *I(p.Add(a, v(u(l0))+276))
	*I(p.Add(a, v(u(b))+4)) = w
	*I(p.Add(a, u(b))) = c
	x = *I(p.Add(a, u(l0)))
	y = Fn52318(m, l0, x, 25216, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn52310(m, l0, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, u(b)))
	j = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4))) = j
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if C == j {
		goto b
	}
	E = *I(p.Add(a, v(u(b))+4))
	n = base.F64_convert_i32_u(E)
	K = *D(p.Add(a, v(u(b))+8))
	e = c + 16
f:
	k = e + -8
	L = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*D(p.Add(a, u(k))) = base.F64_mul(base.F64_div(L, K), n)
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if F != 0 {
		e = e + 16
		goto f
	}
	f = c + 16
g:
	l = f + -8
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*D(p.Add(a, u(l))) = base.F64_div(N, base.F64_add(base.F64_mul(n, d(0.0115)), d(1)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if G != 0 {
		f = f + 16
		goto g
	}
b:
	m.G0 = b + 16
	return c
c:
	s = Fn52150(m, l1, h)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		c = s
		goto d
	}
a:
	return 0
e:
	Fn52310(m, l0, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn61136(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var C, d, e, D, E, n, F, G, K, L, N, O, o, P, Q, R i
	var g, S, T, f, U, V i
	var h, k, W, q, c, r, s, t, w, x, y, z, l, A j
	C = m.G0
	d = C - 16
	m.G0 = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 4)))
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 2))))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(D+E<<3)), 0, 8)))
	if h != -1 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 8)))
	W = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 232, 8)))
	q = j(*H(p.Add(a, v(u(l1))+10)))
	if v(k) < v(W-q) {
		goto d
	}
	F = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(F+496)), 0, 4))) = 136
	A = -1
e:
	m.G0 = d + 16
	return A
a:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 200, 1))))
	V = U | 32
	*B(p.Add(a, v(u(f))+200)) = b(V)
	A = l
	goto e
c:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 464, 4)))
	K = Fn60877(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 556, 4)))
	o = 8
	P = i(*H(p.Add(a, v(u(l1))+10)))
	Q = Fn52101(m, G, K, O, h, l2, d+o, o, P, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	g = *I(p.Add(a, u(l0)))
	if Q != 0 {
		goto f
	}
	f = g
	l = -1
	goto a
d:
	*J(p.Add(a, v(u(n))+32)) = k + q
	f = e
	l = k
	goto a
b:
	return 0
f:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 128, 4)))
	T = i(*H(p.Add(a, v(u(l1))+20)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	r = 56
	s = 65280
	t = 40
	w = 16711680
	x = 24
	y = 4278190080
	z = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(S+T<<3)), 0, 8))) = c<<(uint(r)%64) | c&s<<(uint(t)%64) | (c&w<<(uint(x)%64) | c&y<<(uint(z)%64)) | (j(v(c)>>(uint(z)%64))&y | j(v(c)>>(uint(x)%64))&w | (j(v(c)>>(uint(t)%64))&s | j(v(c)>>(uint(r)%64))))
	f = g
	l = h
	goto a
}
func Fn62719(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, e, q, f, r, s, t, c, d, g i
	var k j
	l = m.G0
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+380)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = *I(p.Add(a, v(u(e))+4))
	if u(q-f) < 2488 {
		goto a
	}
	*I(p.Add(a, v(u(e))+4)) = f + 2488
	c = f
b:
	if c == 0 {
		goto c
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = k
	d = 0
	*I(p.Add(a, v(u(c))+12)) = d
	*J(p.Add(a, v(u(c))+4)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 532, 4))) = d
	*I(p.Add(a, v(u(c))+40)) = 827964
	*I(p.Add(a, u(c))) = 11552184
	g = 1
	*H(p.Add(a, v(u(c))+48)) = h(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1824, 4))) = d
	*I(p.Add(a, v(u(c))+540)) = 768276
	*I(p.Add(a, v(u(c))+36)) = 11547456
	*H(p.Add(a, v(u(c))+548)) = h(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2484, 4))) = d
	*B(p.Add(a, v(u(c))+1840)) = b(g)
	*I(p.Add(a, v(u(c))+1832)) = 928361
	*I(p.Add(a, v(u(c))+536)) = 11547572
	*I(p.Add(a, v(u(c))+24)) = c + 1828
	*I(p.Add(a, v(u(c))+20)) = c + 536
	*I(p.Add(a, v(u(c))+16)) = c + 36
	*I(p.Add(a, v(u(c))+1828)) = 11552320
	*B(p.Add(a, v(u(c))+1841)) = b(d)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 4))) = c
	return 0
a:
	r = Fn52150(m, e, 2488)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = r
		goto b
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn62829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, e, q, f, r, s, t, c, d, g i
	var k j
	l = m.G0
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+380)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = *I(p.Add(a, v(u(e))+4))
	if u(q-f) < 2488 {
		goto a
	}
	*I(p.Add(a, v(u(e))+4)) = f + 2488
	c = f
b:
	if c == 0 {
		goto c
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = k
	d = 0
	*I(p.Add(a, v(u(c))+12)) = d
	*J(p.Add(a, v(u(c))+4)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 532, 4))) = d
	*I(p.Add(a, v(u(c))+40)) = 827964
	*I(p.Add(a, u(c))) = 11553828
	g = 1
	*H(p.Add(a, v(u(c))+48)) = h(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1824, 4))) = d
	*I(p.Add(a, v(u(c))+540)) = 768276
	*I(p.Add(a, v(u(c))+36)) = 11547456
	*H(p.Add(a, v(u(c))+548)) = h(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2484, 4))) = d
	*B(p.Add(a, v(u(c))+1840)) = b(g)
	*I(p.Add(a, v(u(c))+1832)) = 928361
	*I(p.Add(a, v(u(c))+536)) = 11547572
	*I(p.Add(a, v(u(c))+24)) = c + 1828
	*I(p.Add(a, v(u(c))+20)) = c + 536
	*I(p.Add(a, v(u(c))+16)) = c + 36
	*I(p.Add(a, v(u(c))+1828)) = 11552320
	*B(p.Add(a, v(u(c))+1841)) = b(d)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 632, 4))) = c
	return 0
a:
	r = Fn52150(m, e, 2488)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = r
		goto b
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn62935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, e, q, f, r, s, t, c, d, g i
	var k j
	l = m.G0
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+380)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = *I(p.Add(a, v(u(e))+4))
	if u(q-f) < 2488 {
		goto a
	}
	*I(p.Add(a, v(u(e))+4)) = f + 2488
	c = f
b:
	if c == 0 {
		goto c
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = k
	d = 0
	*I(p.Add(a, v(u(c))+12)) = d
	*J(p.Add(a, v(u(c))+4)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 532, 4))) = d
	*I(p.Add(a, v(u(c))+40)) = 827964
	*I(p.Add(a, u(c))) = 11555204
	g = 1
	*H(p.Add(a, v(u(c))+48)) = h(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1824, 4))) = d
	*I(p.Add(a, v(u(c))+540)) = 768276
	*I(p.Add(a, v(u(c))+36)) = 11547456
	*H(p.Add(a, v(u(c))+548)) = h(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2484, 4))) = d
	*B(p.Add(a, v(u(c))+1840)) = b(g)
	*I(p.Add(a, v(u(c))+1832)) = 928361
	*I(p.Add(a, v(u(c))+536)) = 11547572
	*I(p.Add(a, v(u(c))+24)) = c + 1828
	*I(p.Add(a, v(u(c))+20)) = c + 536
	*I(p.Add(a, v(u(c))+16)) = c + 36
	*I(p.Add(a, v(u(c))+1828)) = 11552320
	*B(p.Add(a, v(u(c))+1841)) = b(d)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 552, 4))) = c
	return 0
a:
	r = Fn52150(m, e, 2488)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = r
		goto b
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn63180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, e, q, f, r, s, t, c, d, g i
	var k j
	l = m.G0
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+380)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = *I(p.Add(a, v(u(e))+4))
	if u(q-f) < 2488 {
		goto a
	}
	*I(p.Add(a, v(u(e))+4)) = f + 2488
	c = f
b:
	if c == 0 {
		goto c
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = k
	d = 0
	*I(p.Add(a, v(u(c))+12)) = d
	*J(p.Add(a, v(u(c))+4)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 532, 4))) = d
	*I(p.Add(a, v(u(c))+40)) = 827964
	*I(p.Add(a, u(c))) = 11559228
	g = 1
	*H(p.Add(a, v(u(c))+48)) = h(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1824, 4))) = d
	*I(p.Add(a, v(u(c))+540)) = 768276
	*I(p.Add(a, v(u(c))+36)) = 11547456
	*H(p.Add(a, v(u(c))+548)) = h(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2484, 4))) = d
	*B(p.Add(a, v(u(c))+1840)) = b(g)
	*I(p.Add(a, v(u(c))+1832)) = 928361
	*I(p.Add(a, v(u(c))+536)) = 11547572
	*I(p.Add(a, v(u(c))+24)) = c + 1828
	*I(p.Add(a, v(u(c))+20)) = c + 536
	*I(p.Add(a, v(u(c))+16)) = c + 36
	*I(p.Add(a, v(u(c))+1828)) = 11552320
	*B(p.Add(a, v(u(c))+1841)) = b(d)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4))) = c
	return 0
a:
	r = Fn52150(m, e, 2488)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = r
		goto b
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn63280(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var at, d, z, au, av, aw, R, ax, S, T, U, ay, az, V, aA, W i
	var X, aB, aC, c, f, b i
	var e, A, B, Y, Z, g, aa, aD, h, aE, C, ab, ac, k, ad, aF j
	var l, aG, D, ae, af, n, ag, aH, o, ah, E, F, aI, aJ, aK, aL j
	var q, G, r, H, ai, aj, ak, al, am, aM, aN, K, s, L, t, N j
	var an, ao, ap, aq, ar, aO, w, O, as, P, Q, x, aP, y j
	at = m.G0
	d = at - 128
	m.G0 = d
	z = l1 + 24
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 4)))
	if au != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = z
a:
	X = 128
g:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(z+X)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = aB
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d+56)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d+80)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d+88)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d+120)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = e
	*I(p.Add(a, u(d))) = 11545680
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = e
	A = -1
	*J(p.Add(a, v(u(d))+24)) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 8))) = e
	*J(p.Add(a, v(u(d))+64)) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8))) = e
	*J(p.Add(a, v(u(d))+104)) = A
	Fn62243(m, l1, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto h
	}
	c = l0 + 32
	f = *I(p.Add(a, v(u(l0))+12))
	b = d + 8
	B = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = B
	if B == 0 {
		goto b
	}
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	if v(Z) < v(Y) {
		goto b
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = g * Z
	*J(p.Add(a, v(u(c))+16)) = g * Y
	aa = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, v(u(c))+8)) = g * aa
	aD = base.I64_div_u_s(aa, B)
	*J(p.Add(a, v(u(c))+24)) = g * aD
i:
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = aE
	C = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = C
	if C == 0 {
		goto c
	}
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
	if v(ac) < v(ab) {
		goto c
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = k * ac
	*J(p.Add(a, v(u(c))+64)) = k * ab
	ad = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(c))+56)) = k * ad
	aF = base.I64_div_u_s(ad, C)
	*J(p.Add(a, v(u(c))+72)) = k * aF
j:
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = aG
	D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = D
	if D == 0 {
		goto d
	}
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8)))
	af = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8)))
	if v(af) < v(ae) {
		goto d
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = n * af
	*J(p.Add(a, v(u(c))+112)) = n * ae
	ag = *J(p.Add(a, v(u(b))+88))
	*J(p.Add(a, v(u(c))+104)) = n * ag
	aH = base.I64_div_u_s(ag, D)
	*J(p.Add(a, v(u(c))+120)) = n * aH
k:
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8))) = ah
	E = *J(p.Add(a, u(b)))
	if base.B2i32(E == 0) == 0 {
		goto l
	}
	F = 0
	q = F
	G = F
	r = -1
	H = F
m:
	ai = *J(p.Add(a, v(u(b))+40))
	if ai == 0 {
		K = E
		s = q
		L = G
		t = r
		N = H
		goto n
	}
	aj = *J(p.Add(a, v(u(b))+64))
	if v(aj) < v(q) {
		goto o
	}
	ak = aj
p:
	al = *J(p.Add(a, v(u(b))+56))
	if v(r) < v(al) {
		goto q
	}
	am = al
r:
	aM = *J(p.Add(a, v(u(b))+72))
	aN = *J(p.Add(a, v(u(b))+48))
	K = ai + E
	s = ak
	L = aM + G
	t = am
	N = aN + H
n:
	an = *J(p.Add(a, v(u(b))+80))
	if an == 0 {
		w = K
		O = s
		as = L
		P = t
		Q = N
		goto s
	}
	ao = *J(p.Add(a, v(u(b))+104))
	if v(ao) < v(s) {
		goto t
	}
	ap = ao
u:
	aq = *J(p.Add(a, v(u(b))+96))
	if v(t) < v(aq) {
		goto v
	}
	ar = aq
w:
	aO = *J(p.Add(a, v(u(b))+88))
	w = an + K
	O = ap
	as = L + ah
	P = ar
	Q = aO + N
s:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = w
	if w == 0 {
		goto e
	}
	if v(O) < v(P) {
		goto e
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = x * O
	*J(p.Add(a, v(u(c))+160)) = x * P
	*J(p.Add(a, v(u(c))+152)) = x * Q
	aP = base.I64_div_u_s(Q, w)
	*J(p.Add(a, v(u(c))+168)) = x * aP
x:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = as
	m.G0 = d + 128
	return
f:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	aw = m.G1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aw+384)), 0, 4)))
	if R != 0 {
		goto y
	}
	S = 0
z:
	T = *I(p.Add(a, v(u(l1))+156))
	if u(S+-1) < u(av) {
		goto A
	}
	U = z
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = U
	if T == 0 {
		goto a
	}
	ay = *I(p.Add(a, v(u(l1))+164))
	az = m.G1
	V = *I(p.Add(a, base.MemoryEA(m, v(u(az+384)), 0, 4)))
	if V != 0 {
		goto C
	}
	W = 0
D:
	if u(W+-1) < u(ay) {
		X = 136
		goto g
	}
	goto a
y:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 1968, 4)))
	S = ax
	goto z
A:
	U = T
	goto B
C:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 1968, 4)))
	W = aA
	goto D
h:
	return
b:
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = h
	goto i
c:
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+112)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+96)), 0, 8))) = l
	goto j
d:
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+160)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+144)), 0, 8))) = o
	goto k
l:
	aI = *J(p.Add(a, v(u(b))+32))
	aJ = *J(p.Add(a, v(u(b))+24))
	aK = *J(p.Add(a, v(u(b))+16))
	aL = *J(p.Add(a, v(u(b))+8))
	q = aJ
	G = aI
	r = aK
	H = aL
	goto m
o:
	ak = q
	goto p
q:
	am = r
	goto r
t:
	ap = s
	goto u
v:
	ar = t
	goto w
e:
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+208)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+200)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+192)), 0, 8))) = y
	goto x
}
func Fn63511(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, e, q, f, r, s, t, c, d, g i
	var k j
	l = m.G0
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+380)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = *I(p.Add(a, v(u(e))+4))
	if u(q-f) < 2488 {
		goto a
	}
	*I(p.Add(a, v(u(e))+4)) = f + 2488
	c = f
b:
	if c == 0 {
		goto c
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = k
	d = 0
	*I(p.Add(a, v(u(c))+12)) = d
	*J(p.Add(a, v(u(c))+4)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 532, 4))) = d
	*I(p.Add(a, v(u(c))+40)) = 827964
	*I(p.Add(a, u(c))) = 11563424
	g = 1
	*H(p.Add(a, v(u(c))+48)) = h(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1824, 4))) = d
	*I(p.Add(a, v(u(c))+540)) = 768276
	*I(p.Add(a, v(u(c))+36)) = 11547456
	*H(p.Add(a, v(u(c))+548)) = h(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2484, 4))) = d
	*B(p.Add(a, v(u(c))+1840)) = b(g)
	*I(p.Add(a, v(u(c))+1832)) = 928361
	*I(p.Add(a, v(u(c))+536)) = 11547572
	*I(p.Add(a, v(u(c))+24)) = c + 1828
	*I(p.Add(a, v(u(c))+20)) = c + 536
	*I(p.Add(a, v(u(c))+16)) = c + 36
	*I(p.Add(a, v(u(c))+1828)) = 11552320
	*B(p.Add(a, v(u(c))+1841)) = b(d)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 460, 4))) = c
	return 0
a:
	r = Fn52150(m, e, 2488)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = r
		goto b
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn63894(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, e, q, f, r, s, t, c, d, g i
	var k j
	l = m.G0
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+380)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = *I(p.Add(a, v(u(e))+4))
	if u(q-f) < 2328 {
		goto a
	}
	*I(p.Add(a, v(u(e))+4)) = f + 2328
	c = f
b:
	if c == 0 {
		goto c
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = k
	d = 0
	*I(p.Add(a, v(u(c))+12)) = d
	*J(p.Add(a, v(u(c))+4)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1324, 4))) = d
	*I(p.Add(a, v(u(c))+40)) = 768276
	*I(p.Add(a, u(c))) = 11569388
	g = 1
	*H(p.Add(a, v(u(c))+48)) = h(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1824, 4))) = d
	*I(p.Add(a, v(u(c))+1332)) = 827964
	*I(p.Add(a, v(u(c))+36)) = 11547572
	*H(p.Add(a, v(u(c))+1340)) = h(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2324, 4))) = d
	*B(p.Add(a, v(u(c))+1840)) = b(g)
	*I(p.Add(a, v(u(c))+1832)) = 932096
	*I(p.Add(a, v(u(c))+1328)) = 11547456
	*I(p.Add(a, v(u(c))+24)) = c + 1828
	*I(p.Add(a, v(u(c))+20)) = c + 1328
	*I(p.Add(a, v(u(c))+16)) = c + 36
	*I(p.Add(a, v(u(c))+1828)) = 11569488
	*B(p.Add(a, v(u(c))+1841)) = b(d)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 496, 4))) = c
	return 0
a:
	r = Fn52150(m, e, 2328)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = r
		goto b
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn64025(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var at, d, z, au, av, aw, R, ax, S, T, U, ay, az, V, aA, W i
	var X, aB, aC, c, f, b i
	var e, A, B, Y, Z, g, aa, aD, h, aE, C, ab, ac, k, ad, aF j
	var l, aG, D, ae, af, n, ag, aH, o, ah, E, F, aI, aJ, aK, aL j
	var q, G, r, H, ai, aj, ak, al, am, aM, aN, K, s, L, t, N j
	var an, ao, ap, aq, ar, aO, w, O, as, P, Q, x, aP, y j
	at = m.G0
	d = at - 128
	m.G0 = d
	z = l1 + 24
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 4)))
	if au != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = z
a:
	X = 128
g:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(z+X)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = aB
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d+56)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d+80)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d+88)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d+120)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = e
	*I(p.Add(a, u(d))) = 11545624
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = e
	A = -1
	*J(p.Add(a, v(u(d))+24)) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 8))) = e
	*J(p.Add(a, v(u(d))+64)) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8))) = e
	*J(p.Add(a, v(u(d))+104)) = A
	Fn62245(m, l1, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto h
	}
	c = l0 + 32
	f = *I(p.Add(a, v(u(l0))+12))
	b = d + 8
	B = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = B
	if B == 0 {
		goto b
	}
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	if v(Z) < v(Y) {
		goto b
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = g * Z
	*J(p.Add(a, v(u(c))+16)) = g * Y
	aa = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, v(u(c))+8)) = g * aa
	aD = base.I64_div_u_s(aa, B)
	*J(p.Add(a, v(u(c))+24)) = g * aD
i:
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = aE
	C = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = C
	if C == 0 {
		goto c
	}
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
	if v(ac) < v(ab) {
		goto c
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = k * ac
	*J(p.Add(a, v(u(c))+64)) = k * ab
	ad = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(c))+56)) = k * ad
	aF = base.I64_div_u_s(ad, C)
	*J(p.Add(a, v(u(c))+72)) = k * aF
j:
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = aG
	D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = D
	if D == 0 {
		goto d
	}
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8)))
	af = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8)))
	if v(af) < v(ae) {
		goto d
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = n * af
	*J(p.Add(a, v(u(c))+112)) = n * ae
	ag = *J(p.Add(a, v(u(b))+88))
	*J(p.Add(a, v(u(c))+104)) = n * ag
	aH = base.I64_div_u_s(ag, D)
	*J(p.Add(a, v(u(c))+120)) = n * aH
k:
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8))) = ah
	E = *J(p.Add(a, u(b)))
	if base.B2i32(E == 0) == 0 {
		goto l
	}
	F = 0
	q = F
	G = F
	r = -1
	H = F
m:
	ai = *J(p.Add(a, v(u(b))+40))
	if ai == 0 {
		K = E
		s = q
		L = G
		t = r
		N = H
		goto n
	}
	aj = *J(p.Add(a, v(u(b))+64))
	if v(aj) < v(q) {
		goto o
	}
	ak = aj
p:
	al = *J(p.Add(a, v(u(b))+56))
	if v(r) < v(al) {
		goto q
	}
	am = al
r:
	aM = *J(p.Add(a, v(u(b))+72))
	aN = *J(p.Add(a, v(u(b))+48))
	K = ai + E
	s = ak
	L = aM + G
	t = am
	N = aN + H
n:
	an = *J(p.Add(a, v(u(b))+80))
	if an == 0 {
		w = K
		O = s
		as = L
		P = t
		Q = N
		goto s
	}
	ao = *J(p.Add(a, v(u(b))+104))
	if v(ao) < v(s) {
		goto t
	}
	ap = ao
u:
	aq = *J(p.Add(a, v(u(b))+96))
	if v(t) < v(aq) {
		goto v
	}
	ar = aq
w:
	aO = *J(p.Add(a, v(u(b))+88))
	w = an + K
	O = ap
	as = L + ah
	P = ar
	Q = aO + N
s:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = w
	if w == 0 {
		goto e
	}
	if v(O) < v(P) {
		goto e
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = x * O
	*J(p.Add(a, v(u(c))+160)) = x * P
	*J(p.Add(a, v(u(c))+152)) = x * Q
	aP = base.I64_div_u_s(Q, w)
	*J(p.Add(a, v(u(c))+168)) = x * aP
x:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = as
	m.G0 = d + 128
	return
f:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	aw = m.G1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aw+384)), 0, 4)))
	if R != 0 {
		goto y
	}
	S = 0
z:
	T = *I(p.Add(a, v(u(l1))+156))
	if u(S+-1) < u(av) {
		goto A
	}
	U = z
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = U
	if T == 0 {
		goto a
	}
	ay = *I(p.Add(a, v(u(l1))+164))
	az = m.G1
	V = *I(p.Add(a, base.MemoryEA(m, v(u(az+384)), 0, 4)))
	if V != 0 {
		goto C
	}
	W = 0
D:
	if u(W+-1) < u(ay) {
		X = 136
		goto g
	}
	goto a
y:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 1968, 4)))
	S = ax
	goto z
A:
	U = T
	goto B
C:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 1968, 4)))
	W = aA
	goto D
h:
	return
b:
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = h
	goto i
c:
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+112)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+96)), 0, 8))) = l
	goto j
d:
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+160)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+144)), 0, 8))) = o
	goto k
l:
	aI = *J(p.Add(a, v(u(b))+32))
	aJ = *J(p.Add(a, v(u(b))+24))
	aK = *J(p.Add(a, v(u(b))+16))
	aL = *J(p.Add(a, v(u(b))+8))
	q = aJ
	G = aI
	r = aK
	H = aL
	goto m
o:
	ak = q
	goto p
q:
	am = r
	goto r
t:
	ap = s
	goto u
v:
	ar = t
	goto w
e:
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+208)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+200)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+192)), 0, 8))) = y
	goto x
}
func Fn64249(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aX, e, ao, r, aY, ap, aq, w, ar, as, x, aZ, at, au, Y, a0 i
	var av, aw, ax, a1, ay, a2, c, g, d, Z, a3, aa i
	var f, y, z, ab, ac, A, ad, a4, n, az, aA, a5, a6, a7, o, h j
	var k, q, ae, aB, aC, C, aD, a8, D, af, aE, aF, E, aG, a9, F j
	var ag, aH, aI, G, aJ, ba, H, ah, aK, bb, bc, bd, K, ai, L, aL j
	var aM, aN, aO, aP, be, N, aj, ak, O, aQ, aR, aS, aT, aU, bf, s j
	var l, P, t, aV, aW, Q, al, am, an, R, bg, S, T, bh, V, W j
	var bi, X j
	_ = a3
	aX = m.G0
	e = aX - 160
	m.G0 = e
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	r = l0 + 24
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(aY)
	ap = l0 + 28
	aq = l1 + 12
	if ap == aq {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 204, 4)))
	if 191 < u(w+-1) {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 196, 4))) = w
	if w == 0 {
		goto a
	}
	base.MemoryCopy(m, ap, aq, w)
a:
	ar = l0 + 224
	as = l1 + 208
	if ar == as {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 400, 4)))
	if 191 < u(x+-1) {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 392, 4))) = x
	if x == 0 {
		goto b
	}
	base.MemoryCopy(m, ar, as, x)
b:
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e+48)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e+56)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e+112)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e+120)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = f
	*I(p.Add(a, u(e))) = 11545480
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = f
	y = -1
	*J(p.Add(a, v(u(e))+32)) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8))) = f
	*J(p.Add(a, v(u(e))+64)) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 8))) = f
	*J(p.Add(a, v(u(e))+96)) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8))) = f
	*J(p.Add(a, v(u(e))+128)) = y
	aZ = 0
	*B(p.Add(a, v(u(e))+8)) = b(aZ)
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 404, 4)))
	if 63 < u(at+-1) {
		goto m
	}
	au = at
	Y = l1 + 420
n:
	a0 = 0
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Y, i(0), 4)))))
	if av == a0 {
		goto o
	}
	Fn61849(m, e+8, av+200)
	a = m.M
o:
	aw = au + -1
	if aw != 0 {
		au = aw
		Y = Y + 4
		goto n
	}
m:
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(676), 4)))))
	if ax == 0 {
		goto p
	}
	Fn61849(m, e+8, ax+200)
	a = m.M
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 4))) = l1
	*I(p.Add(a, v(u(e))+148)) = 11546964
	*I(p.Add(a, v(u(e))+152)) = e
	Fn62249(m, 18565084, e+148)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto q
	}
	ay = 134
	if ao&3 != 2 {
		aa = ay
		goto c
	}
	a2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	if ao != a2 {
		aa = ay
		goto c
	}
	c = l0 + 424
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = e + 8
	z = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = z
	if z == 0 {
		goto d
	}
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
	if v(ac) < v(ab) {
		goto d
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 8))) = A * ac
	*J(p.Add(a, v(u(c))+136)) = A * ab
	ad = *J(p.Add(a, v(u(d))+16))
	*J(p.Add(a, v(u(c))+128)) = A * ad
	a4 = base.I64_div_u_s(ad, z)
	*J(p.Add(a, v(u(c))+144)) = A * a4
	o = z
	h = ab
	k = ac
	q = ad
	Z = 0
e:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = ae
	if ae == 0 {
		goto f
	}
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8)))
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8)))
	if v(aC) < v(aB) {
		goto f
	}
	C = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = C * aC
	*J(p.Add(a, v(u(c))+176)) = C * aB
	aD = *J(p.Add(a, v(u(d))+48))
	*J(p.Add(a, v(u(c))+168)) = C * aD
	a8 = base.I64_div_u_s(aD, ae)
	*J(p.Add(a, v(u(c))+184)) = C * a8
r:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = af
	if af == 0 {
		goto g
	}
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 8)))
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 8)))
	if v(aF) < v(aE) {
		goto g
	}
	E = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 8))) = E * aF
	*J(p.Add(a, v(u(c))+216)) = E * aE
	aG = *J(p.Add(a, v(u(d))+80))
	*J(p.Add(a, v(u(c))+208)) = E * aG
	a9 = base.I64_div_u_s(aG, af)
	*J(p.Add(a, v(u(c))+224)) = E * a9
s:
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 8))) = ag
	if ag == 0 {
		goto h
	}
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 8)))
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 8)))
	if v(aI) < v(aH) {
		goto h
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 272, 8))) = G * aI
	*J(p.Add(a, v(u(c))+256)) = G * aH
	aJ = *J(p.Add(a, v(u(d))+112))
	*J(p.Add(a, v(u(c))+248)) = G * aJ
	ba = base.I64_div_u_s(aJ, ag)
	*J(p.Add(a, v(u(c))+264)) = G * ba
t:
	ah = *J(p.Add(a, v(u(d))+40))
	if base.B2i32(ah == 0) == 0 {
		goto u
	}
	aK = 0
	K = -1
	ai = aK
	L = aK
v:
	aL = *J(p.Add(a, v(u(d))+72))
	if aL == 0 {
		N = K
		aj = ah
		ak = ai
		O = L
		goto w
	}
	aM = *J(p.Add(a, v(u(d))+96))
	if v(aM) < v(L) {
		goto x
	}
	aN = aM
y:
	aO = *J(p.Add(a, v(u(d))+88))
	if v(K) < v(aO) {
		goto z
	}
	aP = aO
A:
	be = *J(p.Add(a, v(u(d))+80))
	N = aP
	aj = aL + ah
	ak = be + ai
	O = aN
w:
	aQ = *J(p.Add(a, v(u(d))+104))
	if aQ == 0 {
		s = N
		l = aj
		P = ak
		t = O
		goto B
	}
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 8)))
	if v(aR) < v(O) {
		goto C
	}
	aS = aR
D:
	aT = *J(p.Add(a, v(u(d))+120))
	if v(N) < v(aT) {
		goto E
	}
	aU = aT
F:
	bf = *J(p.Add(a, v(u(d))+112))
	s = aU
	l = aQ + aj
	P = bf + ak
	t = aS
B:
	a3 = base.B2i32(l == 0)
	if l == 0 {
		Q = o
		al = k
		am = h
		an = q
		goto G
	}
	if v(t) < v(k) {
		goto H
	}
	aV = t
I:
	if v(h) < v(s) {
		goto J
	}
	aW = s
K:
	Q = l + o
	al = aV
	am = aW
	an = P + q
G:
	*J(p.Add(a, v(u(c))+40)) = o
	if Z|base.B2i32(v(k) < v(h)) != 0 {
		goto L
	}
	R = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(a, v(u(c))+72)) = R * k
	*J(p.Add(a, v(u(c))+56)) = R * h
	*J(p.Add(a, v(u(c))+48)) = R * q
	bg = base.I64_div_u_s(q, o)
	*J(p.Add(a, v(u(c))+64)) = R * bg
M:
	*J(p.Add(a, v(u(c))+80)) = l
	if l == 0 {
		goto i
	}
	if v(t) < v(s) {
		goto i
	}
	T = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(a, v(u(c))+112)) = T * t
	*J(p.Add(a, v(u(c))+96)) = T * s
	*J(p.Add(a, v(u(c))+88)) = T * P
	bh = base.I64_div_u_s(P, l)
	*J(p.Add(a, v(u(c))+104)) = T * bh
N:
	*J(p.Add(a, u(c))) = Q
	if Q == 0 {
		goto j
	}
	if v(al) < v(am) {
		goto j
	}
	W = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(a, v(u(c))+32)) = W * al
	*J(p.Add(a, v(u(c))+16)) = W * am
	*J(p.Add(a, v(u(c))+8)) = W * an
	bi = base.I64_div_u_s(an, Q)
	*J(p.Add(a, v(u(c))+24)) = W * bi
O:
	aa = 0
c:
	m.G0 = e + 160
	return aa
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 196, 4))) = 0
	goto a
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 392, 4))) = 0
	goto b
q:
	return 0
d:
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+576)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+568)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+560)), 0, 8))) = n
	az = *J(p.Add(a, v(u(d))+8))
	if base.B2i32(az == n) != 0 {
		aA = 0
		o = n
		h = -1
		k = aA
		q = aA
		Z = 1
		goto e
	}
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
	a6 = *J(p.Add(a, v(u(d))+24))
	a7 = *J(p.Add(a, v(u(d))+16))
	o = az
	h = a6
	k = a5
	q = a7
	Z = 0
	goto e
f:
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+616)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+608)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+600)), 0, 8))) = D
	goto r
g:
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+656)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+648)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+640)), 0, 8))) = F
	goto s
h:
	H = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 8))) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+696)), 0, 8))) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+688)), 0, 8))) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+680)), 0, 8))) = H
	goto t
u:
	bb = *J(p.Add(a, v(u(d))+64))
	bc = *J(p.Add(a, v(u(d))+56))
	bd = *J(p.Add(a, v(u(d))+48))
	K = bc
	ai = bd
	L = bb
	goto v
x:
	aN = L
	goto y
z:
	aP = K
	goto A
C:
	aS = O
	goto D
E:
	aU = N
	goto F
H:
	aV = k
	goto I
J:
	aW = h
	goto K
L:
	S = 0
	*J(p.Add(a, v(u(c))+48)) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+496)), 0, 8))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+488)), 0, 8))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+480)), 0, 8))) = S
	goto M
i:
	V = 0
	*J(p.Add(a, v(u(c))+88)) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+536)), 0, 8))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+528)), 0, 8))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+520)), 0, 8))) = V
	goto N
j:
	X = 0
	*J(p.Add(a, v(u(c))+8)) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+456)), 0, 8))) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+448)), 0, 8))) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+440)), 0, 8))) = X
	goto O
}
func Fn64386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, D, c, k, l, n, E, F, o, q, r, f, s, t, w, x i
	var y, G, H, z, K, L i
	var e, d, A, C, g, N j
	h = 0
	e = 0
	D = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = e
	*I(p.Add(a, v(u(l0))+8)) = h
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = 9958364
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = e
	*I(p.Add(a, v(u(l0))+36)) = h
	*I(p.Add(a, v(u(l0))+32)) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = e
	base.MemoryFill(m, l0+80, i(0), i(36))
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+136)), 0, 4))) = c
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8))) = d
	*I(p.Add(a, v(u(l0))+280)) = 8
	*J(p.Add(a, v(u(l0))+272)) = 274877907008
	*B(p.Add(a, v(u(l0))+264)) = b(c)
	*I(p.Add(a, v(u(l0))+260)) = c
	*B(p.Add(a, v(u(l0))+257)) = b(c)
	*I(p.Add(a, v(u(l0))+248)) = c
	*I(p.Add(a, v(u(l0))+240)) = c
	*I(p.Add(a, v(u(l0))+220)) = c
	*J(p.Add(a, v(u(l0))+144)) = -4616189618054758400
	*J(p.Add(a, v(u(l0))+284)) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+292)), 0, 1))) = b(c)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 4))) = c
	*J(p.Add(a, v(u(l0))+392)) = d
	*I(p.Add(a, v(u(l0))+384)) = c
	*I(p.Add(a, v(u(l0))+368)) = c
	*J(p.Add(a, v(u(l0))+360)) = d
	*I(p.Add(a, v(u(l0))+304)) = 64
	base.MemoryFill(m, l0+312, i(0), i(44))
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 468, 4))) = k
	*B(p.Add(a, v(u(l0))+464)) = b(k)
	*J(p.Add(a, v(u(l0))+456)) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4))) = 0
	*I(p.Add(a, u(l0))) = 11577324
	l = *I(p.Add(a, v(u(l0))+8))
	if l == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 4)))
	if n != 0 {
		o = n
		goto b
	}
a:
	E = m.G1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	o = F
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 6208, 4)))
	r = q & 16383 << 6
	A = base.I64_extend_i32_u(q)
	C = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, r, i(22939136), 8))), base.Ui64(j(-1)), base.Ui64(A)))
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 493, 1))) = b(f)
	g = 0
	*J(p.Add(a, v(u(l0))+480)) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+488)), 0, 1))) = b(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 496, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+504)), 0, 8))) = g
	*I(p.Add(a, v(u(l0))+280)) = 4
	s = r + 21890560
	if C == A {
		goto c
	}
	t = f
d:
	if C == -1 {
		goto e
	}
	w = t
f:
	*I(p.Add(a, v(u(l0))+476)) = w
	x = *I(p.Add(a, v(u(l0))+8))
	if x == 0 {
		goto g
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 44, 4)))
	if y != 0 {
		z = y
		goto h
	}
g:
	G = m.G1
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+384)), 0, 4)))
	z = H
h:
	Fn27270(m, z, l1, 21890560)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		return l0
	}
	L = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = D
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9958364
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	return 0
c:
	t = s
	goto d
e:
	w = s
	goto f
}
func Fn65110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, c, q, r, s, h, t, d, w, x, j, y, k, z, A, f i
	var C, l, D, E, F, G, H, g, K, n, L, e i
	o = m.G0
	c = o - 32
	m.G0 = c
	if l0 != 0 {
		h = l0
		goto d
	}
	q = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+384)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 6340, 4)))
	h = s
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t+l1<<2)), 0, 4)))
	if d != 0 {
		goto e
	}
	e = 1
a:
	m.G0 = c + 32
	return e
c:
	K = i(*B(p.Add(a, v(u(c))+28)))
	if K != 1 {
		e = g
		goto a
	}
	n = 0
	*I(p.Add(a, v(u(c))+24)) = n
	*B(p.Add(a, v(u(c))+28)) = b(n)
	L = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, L)
	a = m.M
	e = g
	goto a
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = E
	H = *I(p.Add(a, v(u(f))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = H
	g = 0
	goto c
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 244, 4)))
	j = m.T0[x].(func(*base.Module, i) i)(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(j)
	if j != 0 {
		e = 0
		goto a
	}
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(k)
	*I(p.Add(a, v(u(c))+24)) = k
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	z = *I(p.Add(a, u(d)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 144, 4)))
	f = m.T0[A].(func(*base.Module, i, i) i)(m, d, c+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	l = 1
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if D == l {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
		g = l
		goto c
	}
	E = Fn9694(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto f
g:
	return 0
}
func Fn65137(m *base.Module, l0 int32) int64 {
	var a j
	switch l0 {
	case 0:
		a = 1
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 6:
		goto g
	case 7:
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
	case 15:
		goto p
	case 16:
		goto q
	case 17:
		goto r
	case 18:
		goto s
	case 19:
		goto t
	case 20:
		goto u
	default:
	}
	switch l0 + -244 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	case 7:
		goto C
	case 8:
		goto D
	case 9:
		goto E
	case 10:
		goto F
	case 11:
		goto G
	default:
	}
	a = 2097152
a:
	return a
G:
	return 8589934592
F:
	return 4294967296
E:
	return 2147483648
D:
	return 1073741824
C:
	return 536870912
B:
	return 268435456
A:
	return 134217728
z:
	return 67108864
y:
	return 33554432
x:
	return 16777216
w:
	return 8388608
v:
	return 4194304
u:
	return 1048576
t:
	return 524288
s:
	return 262144
r:
	return 131072
q:
	return 65536
p:
	return 32768
o:
	return 16384
n:
	return 8192
m:
	return 4096
l:
	return 2048
k:
	return 1024
j:
	return 512
i:
	return 256
h:
	return 128
g:
	return 64
f:
	return 32
e:
	return 16
d:
	return 8
c:
	return 4
b:
	return 2
}
func Fn65140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, ak, d, al, T, e, V, o, am, an, ao, ap, A, C, aq, ar i
	var bn, W, q, bo, as, at, X, f, Y, r, au, av, aw, ax, D, E i
	var ay, az, bp, aA, bq, aB, aC, Z, g, aa, s, aD, aE, aF, aG, F i
	var G, aH, aI, br, aJ, bs, aK, aL, ab, h, ac, t, aM, aN, aO, aP i
	var H, K, aQ, aR, bt, aS, bu, bv, aT, aU, aV, ad, k, ae, w, aW i
	var aX, aY, aZ, L, N, a0, a1, bw, a2, bx, a3, a4, af, l, ag, x i
	var a5, a6, a7, a8, O, P, a9, ba, by, bb, bz, ah, bc, bd, ai, n i
	var aj, y, be, bf, bg, bh, Q, R, bi, bj, bA, bk, bl, bm, z i
	var bB j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ak = 13037
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if d != 0 {
		goto j
	}
	W = 0
k:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if q != 0 {
		goto l
	}
	if W != 0 {
		goto m
	}
	bo = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = bo
a:
	z = 0
b:
	return z
j:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if al != 0 {
		goto n
	}
	aq = ak
	ar = 0
o:
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	W = ar - bn
	goto k
n:
	T = c + 1
	e = ak
	V = d + -1
	o = al
p:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if o&255 != am {
		A = e
		C = o
		goto c
	}
	if am == 0 {
		A = e
		C = o
		goto c
	}
	if V == 0 {
		A = e
		C = o
		goto c
	}
	an = 1
	ao = e + an
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if ap != 0 {
		T = T + an
		e = ao
		V = V + -1
		o = ap
		goto p
	}
	A = ao
	C = 0
c:
	aq = A
	ar = C & 255
	goto o
l:
	if W != 0 {
		goto q
	}
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 200, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = u(bB)
	goto a
m:
	as = 101672
	if d != 0 {
		goto r
	}
	aA = 0
s:
	if aA == 0 {
		bq = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = bq
		goto a
	}
	aB = 306887
	if d != 0 {
		goto t
	}
	aJ = 0
u:
	if aJ != 0 {
		goto v
	}
	bs = i(*B(p.Add(a, v(u(l0))+8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(bs)
	goto a
r:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if at != 0 {
		goto w
	}
	ay = as
	az = 0
x:
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	aA = az - bp
	goto s
w:
	X = c + 1
	f = as
	Y = d + -1
	r = at
y:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if r&255 != au {
		D = f
		E = r
		goto d
	}
	if au == 0 {
		D = f
		E = r
		goto d
	}
	if Y == 0 {
		D = f
		E = r
		goto d
	}
	av = 1
	aw = f + av
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if ax != 0 {
		X = X + av
		f = aw
		Y = Y + -1
		r = ax
		goto y
	}
	D = aw
	E = 0
d:
	ay = D
	az = E & 255
	goto x
v:
	aK = 403332
	if d != 0 {
		goto z
	}
	aS = 0
A:
	if aS != 0 {
		z = 1
		goto b
	}
	bu = *I(p.Add(a, v(u(l0))+12))
	bv = i(*S(p.Add(a, v(u(l0))+23)))
	if bv < 0 {
		goto B
	}
	aT = l0 + 12
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = aT
	return 0
t:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if aC != 0 {
		goto D
	}
	aH = aB
	aI = 0
E:
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	aJ = aI - br
	goto u
D:
	Z = c + 1
	g = aB
	aa = d + -1
	s = aC
F:
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if s&255 != aD {
		F = g
		G = s
		goto e
	}
	if aD == 0 {
		F = g
		G = s
		goto e
	}
	if aa == 0 {
		F = g
		G = s
		goto e
	}
	aE = 1
	aF = g + aE
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if aG != 0 {
		Z = Z + aE
		g = aF
		aa = aa + -1
		s = aG
		goto F
	}
	F = aF
	G = 0
e:
	aH = F
	aI = G & 255
	goto E
z:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if aL != 0 {
		goto G
	}
	aQ = aK
	aR = 0
H:
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 1))))
	aS = aR - bt
	goto A
G:
	ab = c + 1
	h = aK
	ac = d + -1
	t = aL
I:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if t&255 != aM {
		H = h
		K = t
		goto f
	}
	if aM == 0 {
		H = h
		K = t
		goto f
	}
	if ac == 0 {
		H = h
		K = t
		goto f
	}
	aN = 1
	aO = h + aN
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	if aP != 0 {
		ab = ab + aN
		h = aO
		ac = ac + -1
		t = aP
		goto I
	}
	H = aO
	K = 0
f:
	aQ = H
	aR = K & 255
	goto H
B:
	aT = bu
	goto C
q:
	aU = 101672
	if d != 0 {
		goto J
	}
	a2 = 0
K:
	if a2 == 0 {
		bx = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 92, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = bx
		goto a
	}
	a3 = 306887
	if d != 0 {
		goto L
	}
	bb = 0
M:
	if bb != 0 {
		goto N
	}
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 88, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(bz)
	goto a
J:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if aV != 0 {
		goto O
	}
	a0 = aU
	a1 = 0
P:
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 1))))
	a2 = a1 - bw
	goto K
O:
	ad = c + 1
	k = aU
	ae = d + -1
	w = aV
Q:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if w&255 != aW {
		L = k
		N = w
		goto g
	}
	if aW == 0 {
		L = k
		N = w
		goto g
	}
	if ae == 0 {
		L = k
		N = w
		goto g
	}
	aX = 1
	aY = k + aX
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if aZ != 0 {
		ad = ad + aX
		k = aY
		ae = ae + -1
		w = aZ
		goto Q
	}
	L = aY
	N = 0
g:
	a0 = L
	a1 = N & 255
	goto P
N:
	ah = 1
	bc = 403332
	if d != 0 {
		goto R
	}
	bk = 0
S:
	if bk != 0 {
		z = ah
		goto b
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 96, 4)))
	if bl == 0 {
		z = ah
		goto b
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 16, 4)))
	if bm == 0 {
		z = ah
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = bm
	goto a
L:
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if a4 != 0 {
		goto T
	}
	a9 = a3
	ba = 0
U:
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 1))))
	bb = ba - by
	goto M
T:
	af = c + 1
	l = a3
	ag = d + -1
	x = a4
V:
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if x&255 != a5 {
		O = l
		P = x
		goto h
	}
	if a5 == 0 {
		O = l
		P = x
		goto h
	}
	if ag == 0 {
		O = l
		P = x
		goto h
	}
	a6 = 1
	a7 = l + a6
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	if a8 != 0 {
		af = af + a6
		l = a7
		ag = ag + -1
		x = a8
		goto V
	}
	O = a7
	P = 0
h:
	a9 = O
	ba = P & 255
	goto U
R:
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if bd != 0 {
		goto W
	}
	bi = bc
	bj = 0
X:
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 1))))
	bk = bj - bA
	goto S
W:
	ai = c + 1
	n = bc
	aj = d + -1
	y = bd
Y:
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if y&255 != be {
		Q = n
		R = y
		goto i
	}
	if be == 0 {
		Q = n
		R = y
		goto i
	}
	if aj == 0 {
		Q = n
		R = y
		goto i
	}
	bf = 1
	bg = n + bf
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	if bh != 0 {
		ai = ai + bf
		n = bg
		aj = aj + -1
		y = bh
		goto Y
	}
	Q = bg
	R = 0
i:
	bi = Q
	bj = R & 255
	goto X
}
func Fn65359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var g, f, o, e, q, h, j, H, J, r, s, k, l, n, c, d i
	var K, L, t, N, O, w, P, Q, x, R, S, y, T, U, z, V i
	var W, A, X, Y, C, Z, aa, D, E, F, G, ab, ac i
	if u(l3) < u(l2) {
		g = l3
	} else {
		g = l2
	}
	if u(g) < u(l5) {
		f = g
	} else {
		f = l5
	}
	o = l4 + f
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	q = f & 7
	if q != 0 {
		h = l4
		j = l1
		for {
			H = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
			J = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+H)), 0, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(J)
			r = 1
			s = j + r
			k = h + r
			if u(k) < u(l4+q) {
				h = k
				j = s
				continue
			}
			break
			break
		}
		l = k
		n = s
	} else {
		l = l4
		n = l1
	}
	if u(o) <= u(l) {
		G = n
	} else {
		c = l
		d = n
		for {
			K = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
			L = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+K)), 0, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(L)
			t = 1
			N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 1))))
			O = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+N)), 0, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(d+t)), 0, 1))) = b(O)
			w = 2
			P = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 1))))
			Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+P)), 0, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(d+w)), 0, 1))) = b(Q)
			x = 3
			R = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 1))))
			S = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+R)), 0, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(d+x)), 0, 1))) = b(S)
			y = 4
			T = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 1))))
			U = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+T)), 0, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(d+y)), 0, 1))) = b(U)
			z = 5
			V = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 1))))
			W = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+V)), 0, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(d+z)), 0, 1))) = b(W)
			A = 6
			X = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+A)), 0, 1))))
			Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+X)), 0, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 1))) = b(Y)
			C = 7
			Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+C)), 0, 1))))
			aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+Z)), 0, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(d+C)), 0, 1))) = b(aa)
			D = 8
			E = d + D
			F = c + D
			if u(F) < u(o) {
				c = F
				d = E
				continue
			}
			break
			break
		}
		G = E
	}
	ab = Fn65360(m, l0, l1, G, l1+l2, l3-f, l6)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		return 0
	}
	return ab
}
func Fn65582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.M
	var t, n, F, f, a, j, o, w, q, x, r, y, z, g, l, G i
	var A, J, e, h, K, s, L, C, k, D, E, c i
	if l2 == 0 {
		c = l3
		goto a
	}
	t = l3 + l4
	n = l1 + l2
	F = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 64, 4)))
	f = l1
	a = l3
f:
	j = i(*S(p.Add(d, base.MemoryEA(m, v(u(f)), 0, 1))))
	o = j & 255
	if j <= -1 {
		goto g
	}
	g = o
	l = 1
b:
	G = *I(p.Add(d, base.MemoryEA(m, v(u(F)), 4, 4)))
	A = *I(p.Add(d, base.MemoryEA(m, v(u(G+i(u(g)>>6)&1020)), 0, 4)))
	if A == 0 {
		e = g
		goto h
	}
	J = *I(p.Add(d, base.MemoryEA(m, v(u(A+g&255*12)), 0, 4)))
	e = J
h:
	if u(a) < u(t) {
		goto i
	}
	k = -101
c:
	if k < 1 {
		c = a
		goto a
	}
	D = a + k
	E = f + l
	if u(E) < u(n) {
		f = E
		a = D
		goto f
	}
	c = D
a:
	return c - l3
g:
	if 4294967263 < u(j) {
		goto j
	}
	if u(j) < 4294967234 {
		c = a
		goto a
	}
	if u(n) < u(f+2) {
		c = a
		goto a
	}
	w = i(*B(p.Add(d, base.MemoryEA(m, v(u(f)), 1, 1))))
	if w&192 != 128 {
		c = a
		goto a
	}
	g = w&63 | o<<6&1984
	l = 2
	goto b
j:
	if 4294967279 < u(j) {
		c = a
		goto a
	}
	if u(n) < u(f+3) {
		c = a
		goto a
	}
	q = i(*H(p.Add(d, base.MemoryEA(m, v(u(f)), 1, 2))))
	if q&49344 != 32896 {
		c = a
		goto a
	}
	x = o << 12 & 61440
	r = x | q<<6&4032
	if u(r) < 2048 {
		c = a
		goto a
	}
	y = r | i(u(q)>>8)&63
	z = 3
	if u(r) < 55296 {
		g = y
		l = z
		goto b
	}
	if u(x) < 57344 {
		c = a
		goto a
	}
	g = y
	l = z
	goto b
i:
	if 128 <= u(e) {
		goto k
	}
	h = 1
d:
	if u(a+h) <= u(t) {
		goto l
	}
	k = -100 - h
	goto c
k:
	if !(2048 <= u(e)) {
		h = 2
		goto d
	}
	if !(u(e) <= 65535) {
		k = 0
		goto c
	}
	h = 3
	goto d
l:
	switch h + -1 {
	default:
		C = e
	case 1:
		s = e
		goto e
	case 2:
		goto m
	}
n:
	*B(p.Add(d, base.MemoryEA(m, v(u(a)), 0, 1))) = b(C)
	k = h
	goto c
e:
	L = s&63 | 128
	*B(p.Add(d, base.MemoryEA(m, v(u(a)), 1, 1))) = b(L)
	C = i(u(s)>>6) | 192
	goto n
m:
	K = e&63 | 128
	*B(p.Add(d, base.MemoryEA(m, v(u(a)), 2, 1))) = b(K)
	s = i(u(e)>>6) | 2048
	goto e
}
func Fn65583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.M
	var t, n, F, f, a, j, o, w, q, x, r, y, z, g, l, G i
	var A, J, e, h, K, s, L, C, k, D, E, c i
	if l2 == 0 {
		c = l3
		goto a
	}
	t = l3 + l4
	n = l1 + l2
	F = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 64, 4)))
	f = l1
	a = l3
f:
	j = i(*S(p.Add(d, base.MemoryEA(m, v(u(f)), 0, 1))))
	o = j & 255
	if j <= -1 {
		goto g
	}
	g = o
	l = 1
b:
	G = *I(p.Add(d, base.MemoryEA(m, v(u(F)), 4, 4)))
	A = *I(p.Add(d, base.MemoryEA(m, v(u(G+i(u(g)>>6)&1020)), 0, 4)))
	if A == 0 {
		e = g
		goto h
	}
	J = *I(p.Add(d, base.MemoryEA(m, v(u(A+g&255*12)), 4, 4)))
	e = J
h:
	if u(a) < u(t) {
		goto i
	}
	k = -101
c:
	if k < 1 {
		c = a
		goto a
	}
	D = a + k
	E = f + l
	if u(E) < u(n) {
		f = E
		a = D
		goto f
	}
	c = D
a:
	return c - l3
g:
	if 4294967263 < u(j) {
		goto j
	}
	if u(j) < 4294967234 {
		c = a
		goto a
	}
	if u(n) < u(f+2) {
		c = a
		goto a
	}
	w = i(*B(p.Add(d, base.MemoryEA(m, v(u(f)), 1, 1))))
	if w&192 != 128 {
		c = a
		goto a
	}
	g = w&63 | o<<6&1984
	l = 2
	goto b
j:
	if 4294967279 < u(j) {
		c = a
		goto a
	}
	if u(n) < u(f+3) {
		c = a
		goto a
	}
	q = i(*H(p.Add(d, base.MemoryEA(m, v(u(f)), 1, 2))))
	if q&49344 != 32896 {
		c = a
		goto a
	}
	x = o << 12 & 61440
	r = x | q<<6&4032
	if u(r) < 2048 {
		c = a
		goto a
	}
	y = r | i(u(q)>>8)&63
	z = 3
	if u(r) < 55296 {
		g = y
		l = z
		goto b
	}
	if u(x) < 57344 {
		c = a
		goto a
	}
	g = y
	l = z
	goto b
i:
	if 128 <= u(e) {
		goto k
	}
	h = 1
d:
	if u(a+h) <= u(t) {
		goto l
	}
	k = -100 - h
	goto c
k:
	if !(2048 <= u(e)) {
		h = 2
		goto d
	}
	if !(u(e) <= 65535) {
		k = 0
		goto c
	}
	h = 3
	goto d
l:
	switch h + -1 {
	default:
		C = e
	case 1:
		s = e
		goto e
	case 2:
		goto m
	}
n:
	*B(p.Add(d, base.MemoryEA(m, v(u(a)), 0, 1))) = b(C)
	k = h
	goto c
e:
	L = s&63 | 128
	*B(p.Add(d, base.MemoryEA(m, v(u(a)), 1, 1))) = b(L)
	C = i(u(s)>>6) | 192
	goto n
m:
	K = e&63 | 128
	*B(p.Add(d, base.MemoryEA(m, v(u(a)), 2, 1))) = b(K)
	s = i(u(e)>>6) | 2048
	goto e
}
func Fn65627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var t, b, g, w, x, h, y, d, n, z, A, j, B, o, C, e i
	var D, f, k, E, F, l, G, q, r, s, c i
	t = m.G0
	b = t - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 0
	if u(l2) <= u(l1) {
		f = l1
		goto b
	}
	g = l1
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 4)))
	h = m.T0[x].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, g, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if 0 < h {
		goto g
	}
	c = base.B2i32(h != 0)
a:
	m.G0 = b + 16
	return c
b:
	if u(f) < u(l2) {
		goto h
	}
	c = 1
	goto a
i:
	f = e
	goto b
g:
	d = g + h
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if n == l4 {
		f = d
		goto b
	}
	if n != l3 {
		e = d
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+108))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 4)))
	j = m.T0[A].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, d, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if 0 < j {
		goto j
	}
	if j != 0 {
		goto k
	}
	c = 0
	goto a
c:
	return 0
d:
	D = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = D + 1
	if u(e) < u(l2) {
		g = e
		goto f
	}
	goto i
j:
	e = d + j
	goto d
k:
	o = 1
	C = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = C + o
	c = o
	goto a
h:
	k = f
l:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 32, 4)))
	l = m.T0[F].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, k, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if 0 < l {
		goto m
	}
	c = base.B2i32(l != 0)
	goto a
e:
	c = r
	goto a
m:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	r = base.B2i32(q == l4)
	if q != l4 {
		c = r
		goto a
	}
	s = k + l
	if u(s) < u(l2) {
		k = s
		goto l
	}
	goto e
	goto e
}
func Fn66178(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, z, A, k, c, o, f, C, D, E, g, q, h, d, r i
	var F, s, G, H, e, K, L, t, N, l, w, O, n i
	var x j
	y = m.G0
	b = y - 32
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = -4294967296
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	A = *I(p.Add(a, v(u(l0))+4))
	k = (A + -1) & l1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(z+k<<2)), 0, 4)))
	if c == l2 {
		h = k
		d = c
		goto b
	}
	if c == 0 {
		goto c
	}
	if c&1 != 0 {
		goto c
	}
	o = c
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if f == l2 {
		goto e
	}
	if f != 0 {
		o = f
		goto d
	}
e:
	if f != 0 {
		h = k
		d = c
		goto b
	}
c:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 1))))
	Fn66177(m, b+24, l0, C&1, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto f
	}
	E = *I(p.Add(a, v(u(l0))+16))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(E+g<<2)), 0, 4)))
	if q&1 != 0 {
		goto g
	}
	h = g
	d = q
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if d != l2 {
		goto h
	}
	s = r
i:
	G = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(G+h<<2)), 0, 4))) = s
	e = h
j:
	K = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = K + -1
	L = *I(p.Add(a, v(u(l0))+12))
	if e != L {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+4))
	if u(t) <= u(e) {
		goto a
	}
	N = *I(p.Add(a, v(u(l0))+16))
	l = N + e<<2
	w = e
k:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if O != 0 {
		goto a
	}
	n = w + 1
	*I(p.Add(a, v(u(l0))+12)) = n
	if t != n {
		l = l + 4
		w = n
		goto k
	}
a:
	m.G0 = b + 32
	return
g:
	x = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = x
	*J(p.Add(a, u(b))) = x
	Fn66250(m, l0, g, b)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		e = g
		goto j
	}
f:
	return
h:
	F = Fn66217(m, l2, r)
	a = m.M
	*I(p.Add(a, u(d))) = F
	s = d
	goto i
}
func Fn66205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64) int32 {
	a := m.M
	var b, d, c, r, s, e, f, g, t, w, x, y, z, A, h, k i
	var B, C, D, E, F, G, l, K, n, o, q, L i
	var N j
	_ = C
	b = l4 + base.I32_wrap_i64(j(v(l3)>>32))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 10, 2))))
	c = d & 48
	if c != 32 {
		goto d
	}
	r = Fn66154(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
d:
	e = base.I32_wrap_i64(l3)
	f = e & 7
	g = d & 448
	if g != 192 {
		goto e
	}
	if f == 1 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i, j, i, j) i)(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return w
	}
a:
	return 0
b:
	if c == 48 {
		goto f
	}
	if c != 16 {
		goto c
	}
	h = *I(p.Add(a, v(u(b))+4))
	k = l0 + i(u(h)>>3)&536870908
	B = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, u(k))) = i(j(i(1)<<(uint(h)%32)) | j(B))
c:
	E = Fn66153(m, l0, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, u(b)))
	l = E + G
	if g != 192 {
		goto g
	}
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = N
	n = 8
h:
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	if o == 0 {
		goto i
	}
	q = l0 + o
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, u(q))) = L | base.I32_wrap_i64(l5)
i:
	return l1 + n
e:
	if f == 5 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i, j, i, j) i)(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return z
f:
	C = Fn66152(m, l4, b, i(u(e)>>3), l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
g:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = K
	n = 4
	goto h
}
