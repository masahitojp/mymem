package p247

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p246"
	"sync/atomic"
	p "unsafe"
)

func Fn99(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, l, c, n, o, q, r, s, t, w, x, y, z, a i
	var f, g, e, h, k j
	d = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	if l0 == d {
		a = d
		goto a
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if n != 0 {
		a = d
		goto a
	}
	switch l1 + -73 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	switch l1 + -120 {
	case 0:
		goto e
	case 1:
		a = 256
		goto a
	default:
	}
	if l1 == 17 {
		goto f
	}
	x = Fn149(m, l0, l1, l2, l3)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	a = x
a:
	m.G0 = c + 16
	return a
e:
	if l2 < 256 {
		a = 0
		goto a
	}
	w = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 924, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 280, 4))) = l2
	a = 1
	goto a
d:
	s = Fn101(m, l0)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	a = s
	goto a
c:
	o = Fn100(m, l0, c+8)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o == 0 {
		a = 0
		goto a
	}
	f = *J(p.Add(b, base.MemoryEA(m, v(u(c)), 8, 8)))
	g = f + 999
	if v(g) < v(f) {
		goto g
	}
	e = g
h:
	h = 1000000000
	k = base.I64_div_u_s(e, h)
	*J(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 8))) = k
	r = base.I32_div_u_s(base.I32_wrap_i64(e-k*h), i(1000))
	*J(p.Add(b, base.MemoryEA(m, v(u(l3)), 8, 8))) = base.I64_extend_i32_u(r)
	a = 1
	goto a
b:
	return 0
g:
	e = -1
	goto h
f:
	if l2 < 208 {
		a = 0
		goto a
	}
	z = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 924, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 284, 4))) = l2
	a = l2
	goto a
}
func Fn465(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, b, c, e, g, o, w, h, f, k, l, q, d, r i
	var n, x, y, z j
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 784, 4)))
	if s == 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l1))+780))
	if t == 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(l1))+784))
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l1))+780))
	if c == 0 {
		goto a
	}
	e = l0 + 32
	g = l0 + 36
	if b != g {
		goto d
	}
	if c != e {
		goto e
	}
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = o
c:
	*I(p.Add(a, v(u(l1))+784)) = 0
	*J(p.Add(a, v(u(l1))+776)) = 0
a:
	h = l0 + 32
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if f != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = l1
	*I(p.Add(a, v(u(l0))+32)) = l1
	*I(p.Add(a, v(u(l1))+780)) = h
	*I(p.Add(a, v(u(l1))+784)) = l0 + 36
b:
	*I(p.Add(a, v(u(l1))+776)) = l0
	return
d:
	if c != e {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 780, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = b
	goto c
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 784, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = c
	goto c
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 780, 4))) = c
	w = *I(p.Add(a, v(u(l1))+780))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 784, 4))) = b
	goto c
f:
	n = *J(p.Add(a, v(u(l1))+696))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 696, 8)))
	if !(v(n) < v(x)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 780, 4))) = l1
		*I(p.Add(a, v(u(l1))+784)) = f
		*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = l1
		*I(p.Add(a, v(u(l1))+780)) = h
		goto b
	}
	k = l0 + 36
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 696, 8)))
	if !(v(y) <= v(n)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l)), 784, 4))) = l1
		*I(p.Add(a, v(u(l1))+780)) = l
		*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = l1
		*I(p.Add(a, v(u(l1))+784)) = k
		goto b
	}
	q = f
h:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 784, 4)))
	if d == k {
		goto b
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 696, 8)))
	if v(n) < v(z) {
		q = d
		goto h
	}
	*I(p.Add(a, v(u(l1))+784)) = d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 780, 4)))
	*I(p.Add(a, v(u(l1))+780)) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 784, 4))) = l1
	*I(p.Add(a, v(u(d))+780)) = l1
	goto b
}
func Fn560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, w, b, l, n, x, y, o, z, A, C, D, E, q, F, G i
	var g, J, K, L, r, N, O, h, j, s, P, Q, R, S, c, k i
	var T, U, t, f, V, W, d i
	e = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if n == e {
		o = e
		goto e
	}
	x = Fn4140(m, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	o = x
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 560, 4)))
	C = Fn3267(m, l3, z, o, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C < 1 {
		d = e
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if E != 0 {
		goto f
	}
	q = 2252
g:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 1))))
	if F == 2 {
		goto c
	}
	if l2 == 0 {
		d = e
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 716, 4)))
	if G == 0 {
		goto c
	}
	g = 0
	J = Fn5427(m, l2, b+12, b+8, g, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 0 {
		d = g
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 724, 4)))
	r = 0
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	h = L
	j = r
h:
	if h == 0 {
		d = r
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+4))
	P = *I(p.Add(a, v(u(l0))+716))
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(P+j)), 0, 2))))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 828, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 836, 4)))
	c = S
	k = R
i:
	if k != 0 {
		goto j
	}
	f = 0
k:
	if f == 0 {
		goto d
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if O != V {
		goto d
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	if N == W {
		goto c
	}
d:
	h = h + -1
	j = j + 2
	goto h
b:
	return 0
a:
	m.G0 = b + 16
	return d
c:
	d = 1
	goto a
f:
	q = 2254
	goto g
j:
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 2))))
	if T != Q {
		goto l
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
	if U != 0 {
		goto m
	}
	t = 0
n:
	f = t
	goto k
l:
	c = c + 60
	k = k + -1
	goto i
m:
	t = c
	goto n
}
func Fn1438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, e, ab, ac, C, ad, ae, af, D, E, F, G, ag, b, c, d i
	var h, l, j, f, H, J, K, L, N, O, P, Q, R, n, S, o i
	var T, q, U, r, V, s, W, t, X, w, x, y, z, A, k, ah i
	var Y, Z, aa, B i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if -1 < g-e {
		goto c
	}
	Fn2571(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn2573(m, 530509, 142, 532567)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	C = 0
	Fn2574(m, 3, 100, C, C)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return 0
c:
	ae = Fn1370(m, l0, g)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto d
	}
	return 0
a:
	return 0
d:
	D = 0
	if g == D {
		B = D
		goto b
	}
	E = *I(p.Add(a, u(l1)))
	F = e << 2
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ag = *I(p.Add(a, u(l2)))
	if 1 <= e {
		goto e
	}
	X = 0
f:
	w = F + G + -4
	x = X
	y = e - g
	z = E + F
g:
	if y != 0 {
		goto h
	}
	A = w
	k = g
i:
	if k != 0 {
		goto j
	}
	B = 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*I(p.Add(a, v(u(l0))+4)) = B
	return 1
e:
	b = G
	c = E
	d = ag
	h = 0
	l = e
k:
	if 3 < u(l) {
		goto l
	}
	j = h
	f = 0
m:
	if e&3<<2 == f {
		X = j
		goto f
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 4)))
	J = H - j
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 4))) = J - K
	j = base.B2i32(u(J) < u(K)) + base.B2i32(u(H) < u(j))
	f = f + 4
	goto m
l:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	N = L - h
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = N - O
	if u(L) < u(h) {
		goto n
	}
	P = 0
o:
	Q = 4
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c+Q)), 0, 4)))
	n = P - base.B2i32(u(N) < u(O)) + R
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d+Q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4))) = n - S
	o = 8
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 4)))
	q = T - base.B2i32(u(n) < u(S)) - base.B2i32(u(R) < u(n))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 4))) = q - U
	r = 12
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c+r)), 0, 4)))
	s = V - base.B2i32(u(q) < u(U)) - base.B2i32(u(T) < u(q))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d+r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 4))) = s - W
	t = 16
	b = b + t
	c = c + t
	d = d + t
	h = base.B2i32(u(V) < u(s)) + base.B2i32(u(s) < u(W))
	l = l + -4
	goto k
n:
	P = -1
	goto o
h:
	Y = 4
	Z = w + Y
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = aa - x
	w = Z
	x = base.B2i32(aa == 0) & x
	y = y + 1
	z = z + Y
	goto g
j:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if ah != 0 {
		B = k
		goto b
	}
	A = A + -4
	k = k + -1
	goto i
}
func Fn1691(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, l, b, n, o, d, q, r, s, e, t, w, x, f i
	var y, z, A, g, B, h i
	j = m.G0
	c = j - 16
	m.G0 = c
	k = Fn1692(m, l0, c+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
	h = 0
c:
	m.G0 = c + 16
	return h
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if b&1 == 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 526715, 37, 37780)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 5, 117, d, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	if b&8 == 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 526715, 39, 37780)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 5, 120, e, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	if b&128 == 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 526715, 41, 37780)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 5, 126, f, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	if b&256 == 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 526715, 43, 37780)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 5, 103, g, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
g:
	h = base.B2i32(b == 0)
	goto c
a:
	return 0
}
func Fn1699(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, F, c, G, H, J, K, L, N, O, P, h, Q, R, S, d i
	var T, b, U, x, V, W, X, e, y, s, j, Y, k, z, A, l i
	var B, C, Z, D, aa, E, n, t, w, f, o, q, ab, ac, ad, ae i
	var g i
	r = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = r
	*I(p.Add(a, v(u(c))+8)) = r
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if G == r {
		g = l1
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if H == 0 {
		g = l1
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if J == 0 {
		g = l1
		goto b
	}
	K = *I(p.Add(a, v(u(l0))+68))
	if K == 0 {
		g = l1
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn4004(m, L, c+12, c+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(c))+12))
	P = *I(p.Add(a, v(u(c))+8))
	h = Fn4005(m, O, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	Fn4008(m, h, 786174, 890277)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(l0))+100))
	d = Fn1416(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	b = Fn1365(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if b != 0 {
		goto h
	}
	x = 0
	f = x
	o = d
	q = x
d:
	Fn1363(m, q)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn1420(m, o)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn4009(m, h, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn4007(m, h)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	g = f
b:
	m.G0 = c + 16
	return g
a:
	return 0
f:
	w = 0
	f = w
	o = w
	q = w
	goto d
h:
	V = *I(p.Add(a, v(u(l0))+72))
	W = Fn1711(m, d, l0, V, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		f = 0
		o = d
		q = b
		goto d
	}
	e = *I(p.Add(a, v(u(l0))+68))
	if b == 0 {
		goto i
	}
	if e != 0 {
		goto j
	}
i:
	if b != 0 {
		goto k
	}
	y = base.B2i32(e != 0)
l:
	t = y
g:
	f = base.B2i32(t == 0)
	o = d
	q = b
	goto d
j:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if s != 0 {
		goto m
	}
	j = 1
n:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if s != Y {
		n = j
		goto c
	}
	k = *I(p.Add(a, v(u(b))+4))
	z = *I(p.Add(a, v(u(e))+4))
	if z < k {
		n = j
		goto c
	}
	if s != 0 {
		goto o
	}
	A = -1
p:
	if k < z {
		goto e
	}
	l = k<<2 + -4
	B = k + 1
q:
	C = B + -1
	if 1 <= C {
		goto r
	}
	t = 0
	goto g
k:
	y = -1
	goto l
m:
	j = -1
	goto n
c:
	t = n
	goto g
o:
	A = 1
	goto p
e:
	n = A
	goto c
r:
	Z = *I(p.Add(a, u(b)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(Z+l)), 0, 4)))
	aa = *I(p.Add(a, u(e)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aa+l)), 0, 4)))
	if u(E) < u(D) {
		n = j
		goto c
	}
	if u(E) <= u(D) {
		l = l + -4
		B = C
		goto q
	}
	goto e
	goto e
}
func Fn1766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, e, k, l, n, o, q, b, s, d, t, w, x, y, z, A i
	var B, C, h, D, E, r, j, F, G, H, J, c, K, f i
	g = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	n = *I(p.Add(a, v(u(e))+12))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 68, 4)))
	if k == 0 {
		f = g
		goto c
	}
	if n == 0 {
		f = g
		goto c
	}
	if l == 0 {
		f = g
		goto c
	}
	b = Fn3798(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b == 0 {
		f = g
		goto c
	}
	d = 0
	t = Fn3806(m, b, 253066, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		c = d
		goto b
	}
	x = Fn3806(m, b, 239128, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		c = d
		goto b
	}
	z = Fn3806(m, b, 356819, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		c = d
		goto b
	}
	if o != 0 {
		goto d
	}
	h = 4
e:
	if q == 0 {
		r = h
		goto f
	}
	D = Fn3806(m, b, 43428, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		c = d
		goto b
	}
	r = h | 1
f:
	j = Fn3811(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if j == 0 {
		c = d
		goto b
	}
	G = m.T0[l2].(func(*base.Module, i, i, i) i)(m, l1, r, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn3882(m, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = G
b:
	Fn3799(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = c
c:
	return f
a:
	return 0
d:
	B = Fn3806(m, b, 532576, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		c = d
		goto b
	}
	h = 6
	goto e
}
func Fn1971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, aI, W, aJ, X, aK, aL, g, h, Y, G, n, aM, o, Z, aa i
	var q, ab, ac, aN, ad, aO, ae, r, H, j, k, af, J, s, aP, t i
	var ag, ah, w, ai, aj, aQ, ak, aR, al, x, K, L, aS, b, am, aT i
	var N, d, aU, e, aV, f, aW, c, aX, aY, aZ, a0, a1, an, O, y i
	var a2, z, ao, ap, A, aq, ar, a3, as, a4, at, B, P, au, Q, C i
	var a5, D, av, aw, E, ax, ay, a6, az, a7, aA, F, R, l, aB, a8 i
	var aC, a9, S, aD, aE, aF, T, U, ba, bb, aG, bc, V i
	aH = Fn2069(m, l0, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	W = Fn2069(m, l0, l2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aH == 0 {
		goto t
	}
	return base.B2i32(W == 0)
a:
	return 0
t:
	X = 1
	if W != 0 {
		V = X
		goto g
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if aK == 0 {
		goto h
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if aL == 0 {
		goto h
	}
	g = *I(p.Add(a, v(u(l1))+8))
	h = *I(p.Add(a, v(u(l2))+8))
	if g == 0 {
		goto u
	}
	if h != 0 {
		goto v
	}
u:
	if g != 0 {
		goto w
	}
	Y = base.B2i32(h != 0)
x:
	H = Y
i:
	if H != 0 {
		V = X
		goto g
	}
	j = *I(p.Add(a, v(u(l1))+12))
	k = *I(p.Add(a, v(u(l2))+12))
	if j == 0 {
		goto y
	}
	if k != 0 {
		goto z
	}
y:
	if j != 0 {
		goto A
	}
	af = base.B2i32(k != 0)
B:
	K = af
j:
	return base.B2i32(K != 0)
g:
	return V
h:
	if l3 != 0 {
		b = l3
		am = 0
		goto k
	}
	L = Fn1417(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if L != 0 {
		b = L
		am = L
		goto k
	}
	return -1
v:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if G != 0 {
		goto C
	}
	n = 1
D:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if G != aM {
		r = n
		goto b
	}
	o = *I(p.Add(a, v(u(g))+4))
	Z = *I(p.Add(a, v(u(h))+4))
	if Z < o {
		r = n
		goto b
	}
	if G != 0 {
		goto E
	}
	aa = -1
F:
	if o < Z {
		goto l
	}
	q = o<<2 + -4
	ab = o + 1
G:
	ac = ab + -1
	if 1 <= ac {
		goto H
	}
	H = 0
	goto i
w:
	Y = -1
	goto x
C:
	n = -1
	goto D
b:
	H = r
	goto i
E:
	aa = 1
	goto F
l:
	r = aa
	goto b
H:
	aN = *I(p.Add(a, u(g)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aN+q)), 0, 4)))
	aO = *I(p.Add(a, u(h)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(aO+q)), 0, 4)))
	if u(ae) < u(ad) {
		r = n
		goto b
	}
	if u(ae) <= u(ad) {
		q = q + -4
		ab = ac
		goto G
	}
	goto l
z:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	if J != 0 {
		goto I
	}
	s = 1
J:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if J != aP {
		x = s
		goto c
	}
	t = *I(p.Add(a, v(u(j))+4))
	ag = *I(p.Add(a, v(u(k))+4))
	if ag < t {
		x = s
		goto c
	}
	if J != 0 {
		goto K
	}
	ah = -1
L:
	if t < ag {
		goto m
	}
	w = t<<2 + -4
	ai = t + 1
M:
	aj = ai + -1
	if 1 <= aj {
		goto N
	}
	K = 0
	goto j
A:
	af = -1
	goto B
I:
	s = -1
	goto J
c:
	K = x
	goto j
K:
	ah = 1
	goto L
m:
	x = ah
	goto c
N:
	aQ = *I(p.Add(a, u(j)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aQ+w)), 0, 4)))
	aR = *I(p.Add(a, u(k)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(aR+w)), 0, 4)))
	if u(al) < u(ak) {
		x = s
		goto c
	}
	if u(al) <= u(ak) {
		w = w + -4
		ai = aj
		goto M
	}
	goto m
k:
	Fn1421(m, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	N = -1
	d = Fn1423(m, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	e = Fn1423(m, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	f = Fn1423(m, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	c = Fn1423(m, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if c == 0 {
		l = N
		goto d
	}
	aY = Fn2068(m, l0, l1, d, e, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		l = N
		goto d
	}
	a0 = Fn2068(m, l0, l2, f, c, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		l = N
		goto d
	}
	if d == 0 {
		goto O
	}
	if f != 0 {
		goto P
	}
O:
	if d != 0 {
		goto Q
	}
	an = base.B2i32(f != 0)
R:
	P = an
n:
	if P != 0 {
		l = 1
		goto d
	}
	if e == 0 {
		goto S
	}
	if c != 0 {
		goto T
	}
S:
	if e != 0 {
		goto U
	}
	au = base.B2i32(c != 0)
V:
	R = au
o:
	l = base.B2i32(R != 0)
d:
	if b == 0 {
		goto p
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if aB == 0 {
		goto W
	}
	*I(p.Add(a, v(u(b))+36)) = aB + -1
X:
	Fn1420(m, am)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	V = l
	goto g
P:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if O != 0 {
		goto Y
	}
	y = 1
Z:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if O != a2 {
		B = y
		goto e
	}
	z = *I(p.Add(a, v(u(d))+4))
	ao = *I(p.Add(a, v(u(f))+4))
	if ao < z {
		B = y
		goto e
	}
	if O != 0 {
		goto aa
	}
	ap = -1
ab:
	if z < ao {
		goto q
	}
	A = z<<2 + -4
	aq = z + 1
ac:
	ar = aq + -1
	if 1 <= ar {
		goto ad
	}
	P = 0
	goto n
Q:
	an = -1
	goto R
Y:
	y = -1
	goto Z
e:
	P = B
	goto n
aa:
	ap = 1
	goto ab
q:
	B = ap
	goto e
ad:
	a3 = *I(p.Add(a, u(d)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(a3+A)), 0, 4)))
	a4 = *I(p.Add(a, u(f)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(a4+A)), 0, 4)))
	if u(at) < u(as) {
		B = y
		goto e
	}
	if u(at) <= u(as) {
		A = A + -4
		aq = ar
		goto ac
	}
	goto q
T:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if Q != 0 {
		goto ae
	}
	C = 1
af:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if Q != a5 {
		F = C
		goto f
	}
	D = *I(p.Add(a, v(u(e))+4))
	av = *I(p.Add(a, v(u(c))+4))
	if av < D {
		F = C
		goto f
	}
	if Q != 0 {
		goto ag
	}
	aw = -1
ah:
	if D < av {
		goto r
	}
	E = D<<2 + -4
	ax = D + 1
ai:
	ay = ax + -1
	if 1 <= ay {
		goto aj
	}
	R = 0
	goto o
U:
	au = -1
	goto V
ae:
	C = -1
	goto af
f:
	R = F
	goto o
ag:
	aw = 1
	goto ah
r:
	F = aw
	goto f
aj:
	a6 = *I(p.Add(a, u(e)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(a6+E)), 0, 4)))
	a7 = *I(p.Add(a, u(c)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(a7+E)), 0, 4)))
	if u(aA) < u(az) {
		F = C
		goto f
	}
	if u(aA) <= u(az) {
		E = E + -4
		ax = ay
		goto ai
	}
	goto r
p:
	goto X
W:
	a8 = *I(p.Add(a, v(u(b))+24))
	aC = a8 + -1
	*I(p.Add(a, v(u(b))+24)) = aC
	a9 = *I(p.Add(a, v(u(b))+20))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(a9+aC<<2)), 0, 4)))
	aD = *I(p.Add(a, v(u(b))+32))
	if u(aD) <= u(S) {
		goto s
	}
	aE = *I(p.Add(a, v(u(b))+12))
	aF = S - aD
	*I(p.Add(a, v(u(b))+12)) = aE + aF
	T = aF
	U = (aE + -1) & 15
ak:
	if T == 0 {
		goto s
	}
	if U != 0 {
		goto al
	}
	ba = *I(p.Add(a, v(u(b))+4))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = bb
	aG = 15
am:
	T = T + 1
	U = aG
	goto ak
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = S
	goto p
al:
	aG = U + -1
	goto am
}
func Fn2091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, n, d, o, b, e, q, r, s, f, t, w, x, g, h, j i
	var c, y, z, k, A, C, D, E, F, G, H, J, K i
	if l1 != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 523090, 78, 96653)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 16, 786690, d, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
d:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	if e != 0 {
		goto c
	}
	q = i(*B(p.Add(a, u(b))))
	if q&1 != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 523090, 83, 96653)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 16, 786689, f, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return 0
	}
a:
	return 0
c:
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if w != x {
		c = 0
		goto b
	}
	g = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if h == 0 {
		c = g
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if j == 0 {
		c = g
		goto b
	}
	c = base.B2i32(h == j)
b:
	if c != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 523090, 87, 96653)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 16, 101, k, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
e:
	C = i(*B(p.Add(a, u(b))))
	if C&1 == 0 {
		goto f
	}
	D = *I(p.Add(a, v(u(b))+4))
	if D != 406 {
		goto g
	}
	E = Fn2133(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return E
f:
	J = m.T0[e].(func(*base.Module, i, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return J
g:
	G = Fn2087(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return G
}
func Fn2202(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, e, f, d, g, h i
	var o, q, r, s, k, t, w, x, l, y, z, n, A, C j
	b = 0
	for {
		if b == 64 {
			break
		}
		o = *J(p.Add(a, base.MemoryEA(m, v(u(l2+b)), 0, 8)))
		q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 8))) = o + q
		b = b + 8
		continue
		break
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	k = j(v(s) >> 56)
	*J(p.Add(a, v(u(l0))+32)) = r + k
	c = 0
	for {
		if c == -56 {
			break
		}
		e = l0 + c
		f = e + 56
		t = j(*B(p.Add(a, base.MemoryEA(m, v(u(e+55)), 0, 1))))
		w = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
		*J(p.Add(a, u(f))) = t + w&72057594037927935
		c = c + -8
		continue
		break
	}
	x = *J(p.Add(a, u(l0)))
	l = x&72057594037927935 + k
	*J(p.Add(a, u(l0))) = l
	y = *J(p.Add(a, v(u(l0))+32))
	z = *J(p.Add(a, v(u(l0))+56))
	n = j(v(z) >> 56)
	*J(p.Add(a, v(u(l0))+32)) = y + n
	d = 0
	for {
		if d == -56 {
			break
		}
		g = l0 + d
		h = g + 56
		A = j(*B(p.Add(a, base.MemoryEA(m, v(u(g+55)), 0, 1))))
		C = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
		*J(p.Add(a, u(h))) = A + C&72057594037927935
		d = d + -8
		continue
		break
	}
	*J(p.Add(a, u(l0))) = l&72057594037927935 + n
	return
}
func Fn3373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, b, k, l, n, f, o, q, r, s, t, e, w, c, x, y i
	var z, d i
	var g, A, B j
	h = m.G0
	b = h - 80
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k&l3 != 0 {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 531420, 998, 348671)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 6, 147, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = -2
b:
	m.G0 = b + 80
	return d
d:
	if l1 == 0 {
		goto e
	}
	q = Fn3368(m, l0, -1, l3, l4, l6, l5)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		d = q
		goto b
	}
a:
	return 0
e:
	if -1 < l6 {
		goto f
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 531420, 1009, 348671)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 6, 221, e, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = e
	goto b
f:
	c = b + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = -1
	*I(p.Add(a, v(u(c))+12)) = l6
	*I(p.Add(a, v(u(c))+8)) = l5
	*I(p.Add(a, v(u(c))+4)) = 5
	*I(p.Add(a, u(c))) = l2
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = g
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = x
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = A
	B = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = B
	y = Fn3361(m, l0, b+32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = y
	goto b
}
func Fn3673(m *base.Module) {
	var a, b, c, d, e, f, g, h, j, k, l, n, o, q, r, s i
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I i
	var J, K, L, M, N, O i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a, c, e, g, j, l, o, r, t, v, x, z, B, D, F, H
	_, _, _ = J, L, N
	a = Fn3094(m, 9513832)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn3094(m, 9490676)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn4123(m, 1047431, 32769, 1047563)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn3094(m, 9513964)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn3094(m, 9490808)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn4123(m, 1071238, 32769, 1072115)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn4123(m, 1068766, 32769, 1072073)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn3094(m, 9490940)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn3094(m, 9491072)
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn3094(m, 9491468)
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn3094(m, 9491600)
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn3094(m, 9491204)
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn3094(m, 9491336)
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn3094(m, 9491732)
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn3094(m, 9491864)
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn3094(m, 9491996)
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn3094(m, 9492128)
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn3094(m, 9492260)
	M = m.ExcPending
	if M != 0 {
		goto a
	}
	N = Fn3094(m, 9492392)
	O = m.ExcPending
	if O == 0 {
		return
	}
a:
	return
}
func Fn4045(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b2, b3, ck, aI, bn, b4, aJ, cl, cm, cn, co, b, bo, aK, ab, q i
	var b5, bp, bq, br, bs, bt, bu, bv, h, ac, aL, ad, k, ae, aM, af i
	var ag, bw, bx, by, ah, ai, aj, ak, bz, bA, bB, al, am, an, ao, bC i
	var bD, bE, ap, r, s, d, t, aN, w, l, x, aO, y, z, A, B i
	var C, D, E, F, G, H, aq, bF, bG, b6, e, aP, aQ, aR, aS, aT i
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, cp, b7, bH, cq, b8, b9, cr i
	var ca, cs, cb, a3, J, ct, cu, cv, cw, cx, c, bI, a4, ar, K, cc i
	var bJ, bK, bL, bM, bN, bO, bP, j, as, a5, at, n, au, a6, av, aw i
	var bQ, bR, bS, ax, ay, az, aA, bT, bU, bV, aB, aC, aD, aE, bW, bX i
	var bY, aF, L, N, f, O, a7, P, o, Q, a8, R, S, T, U, V i
	var W, X, Y, Z, aa, aG, bZ, b0, cd, g, a9, ba, bb, bc, bd, be i
	var bf, bg, bh, bi, bj, bk, bl, bm, cy, ce, b1, cz, cf, cg, cA, ch i
	var cB, ci, cj, aH i
	if l2 == 0 {
		goto a
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b3 = b2 + l2<<3
	*I(p.Add(a, v(u(l0))+16)) = b3
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = ck + base.B2i32(u(b3) < u(b2)) + i(u(l2)>>29)
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if aI == 0 {
		a3 = l1
		J = l2
		goto b
	}
	bn = l0 + 24
	b4 = bn + aI
	if u(aI+l2|l2) < 64 {
		goto e
	}
	aJ = 64 - aI
	if aJ == 0 {
		goto f
	}
	base.MemoryCopy(m, b4, l1, aJ)
f:
	cl = *I(p.Add(a, v(u(l0))+12))
	cm = *I(p.Add(a, v(u(l0))+8))
	cn = *I(p.Add(a, v(u(l0))+4))
	co = *I(p.Add(a, u(l0)))
	b = bn
	bo = 1
	aK = cl
	ab = cm
	q = cn
	b5 = co
g:
	if bo == 0 {
		goto h
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4)))
	h = 3
	ac = base.I32_rotl(bs+((ab^aK)&q^aK+b5), h)
	aL = 7
	ad = base.I32_rotl(bq+aK+(ac&(q^ab)^ab), aL)
	k = 11
	ae = base.I32_rotl(br+ab+(ad&(ac^q)^q), k)
	aM = 19
	af = base.I32_rotl(bp+q+(ae&(ad^ac)^ac), aM)
	ag = base.I32_rotl(bv+ac+(af&(ae^ad)^ad), h)
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
	ah = base.I32_rotl(by+ad+(ag&(af^ae)^ae), aL)
	ai = base.I32_rotl(bx+ae+(ah&(ag^af)^af), k)
	aj = base.I32_rotl(bw+af+(ai&(ah^ag)^ag), aM)
	ak = base.I32_rotl(bu+ag+(aj&(ai^ah)^ah), h)
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
	al = base.I32_rotl(bB+ah+(ak&(aj^ai)^ai), aL)
	am = base.I32_rotl(bA+ai+(al&(ak^aj)^aj), k)
	an = base.I32_rotl(bz+aj+(am&(al^ak)^ak), aM)
	ao = base.I32_rotl(bt+ak+(an&(am^al)^al), h)
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 4)))
	ap = base.I32_rotl(bE+al+(ao&(an^am)^am), aL)
	r = base.I32_rotl(bD+am+(ap&(ao^an)^an), k)
	s = base.I32_rotl(bC+an+(r&(ap^ao)^ao), aM)
	d = 1518500249
	t = base.I32_rotl(bs+ao+(s&(r|ap)|r&ap)+d, h)
	aN = 5
	w = base.I32_rotl(bv+ap+(t&(s|r)|s&r)+d, aN)
	l = 9
	x = base.I32_rotl(bu+r+(w&(t|s)|t&s)+d, l)
	aO = 13
	y = base.I32_rotl(bt+s+(x&(w|t)|w&t)+d, aO)
	z = base.I32_rotl(bq+t+(y&(x|w)|x&w)+d, h)
	A = base.I32_rotl(by+w+(z&(y|x)|y&x)+d, aN)
	B = base.I32_rotl(bB+x+(A&(z|y)|z&y)+d, l)
	C = base.I32_rotl(bE+y+(B&(A|z)|A&z)+d, aO)
	D = base.I32_rotl(br+z+(C&(B|A)|B&A)+d, h)
	E = base.I32_rotl(bx+A+(D&(C|B)|C&B)+d, aN)
	F = base.I32_rotl(bA+B+(E&(D|C)|D&C)+d, l)
	G = base.I32_rotl(bD+C+(F&(E|D)|E&D)+d, aO)
	H = base.I32_rotl(bp+D+(G&(F|E)|F&E)+d, h)
	aq = base.I32_rotl(bw+E+(H&(G|F)|G&F)+d, aN)
	bF = base.I32_rotl(bz+F+(aq&(H|G)|H&G)+d, l)
	bG = base.I32_rotl(bC+G+(bF&(aq|H)|aq&H)+d, aO)
	b6 = bG ^ bF
	e = 1859775393
	aP = base.I32_rotl(bs+H+(b6^aq)+e, h)
	aQ = base.I32_rotl(bu+aq+(b6^aP)+e, l)
	aR = base.I32_rotl(bv+bF+(aP^bG^aQ)+e, k)
	aS = 15
	aT = base.I32_rotl(bt+bG+(aQ^aP^aR)+e, aS)
	aU = base.I32_rotl(br+aP+(aR^aQ^aT)+e, h)
	aV = base.I32_rotl(bA+aQ+(aT^aR^aU)+e, l)
	aW = base.I32_rotl(bx+aR+(aU^aT^aV)+e, k)
	aX = base.I32_rotl(bD+aT+(aV^aU^aW)+e, aS)
	aY = base.I32_rotl(bq+aU+(aW^aV^aX)+e, h)
	aZ = base.I32_rotl(bB+aV+(aX^aW^aY)+e, l)
	a0 = base.I32_rotl(by+aW+(aY^aX^aZ)+e, k)
	a1 = base.I32_rotl(bE+aX+(aZ^aY^a0)+e, aS)
	a2 = base.I32_rotl(bp+aY+(a0^aZ^a1)+e, h)
	cp = *I(p.Add(a, u(l0)))
	b7 = a2 + cp
	*I(p.Add(a, u(l0))) = b7
	bH = base.I32_rotl(bz+aZ+(a1^a0^a2)+e, l)
	cq = *I(p.Add(a, v(u(l0))+12))
	b8 = bH + cq
	*I(p.Add(a, v(u(l0))+12)) = b8
	b9 = base.I32_rotl(bw+a0+(a2^a1^bH)+e, k)
	cr = *I(p.Add(a, v(u(l0))+8))
	ca = b9 + cr
	*I(p.Add(a, v(u(l0))+8)) = ca
	cs = *I(p.Add(a, v(u(l0))+4))
	cb = base.I32_rotl(bC+a1+(bH^a2^b9)+e, aS) + cs
	*I(p.Add(a, v(u(l0))+4)) = cb
	b = b + 64
	bo = bo + -1
	aK = b8
	ab = ca
	q = cb
	b5 = b7
	goto g
a:
	return 1
c:
	if aH == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+88)) = aH
	if aH == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+24, cj, aH)
	goto a
i:
	cu = *I(p.Add(a, v(u(l0))+12))
	cv = *I(p.Add(a, v(u(l0))+8))
	cw = *I(p.Add(a, v(u(l0))+4))
	cx = *I(p.Add(a, u(l0)))
	c = a3
	bI = i(u(J) >> 6)
	a4 = cu
	ar = cv
	K = cw
	cc = cx
j:
	if bI == 0 {
		goto d
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	j = 3
	as = base.I32_rotl(bM+((ar^a4)&K^a4+cc), j)
	a5 = 7
	at = base.I32_rotl(bK+a4+(as&(K^ar)^ar), a5)
	n = 11
	au = base.I32_rotl(bL+ar+(at&(as^K)^K), n)
	a6 = 19
	av = base.I32_rotl(bJ+K+(au&(at^as)^as), a6)
	aw = base.I32_rotl(bP+as+(av&(au^at)^at), j)
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4)))
	ax = base.I32_rotl(bS+at+(aw&(av^au)^au), a5)
	ay = base.I32_rotl(bR+au+(ax&(aw^av)^av), n)
	az = base.I32_rotl(bQ+av+(ay&(ax^aw)^aw), a6)
	aA = base.I32_rotl(bO+aw+(az&(ay^ax)^ax), j)
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
	aB = base.I32_rotl(bV+ax+(aA&(az^ay)^ay), a5)
	aC = base.I32_rotl(bU+ay+(aB&(aA^az)^az), n)
	aD = base.I32_rotl(bT+az+(aC&(aB^aA)^aA), a6)
	aE = base.I32_rotl(bN+aA+(aD&(aC^aB)^aB), j)
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4)))
	aF = base.I32_rotl(bY+aB+(aE&(aD^aC)^aC), a5)
	L = base.I32_rotl(bX+aC+(aF&(aE^aD)^aD), n)
	N = base.I32_rotl(bW+aD+(L&(aF^aE)^aE), a6)
	f = 1518500249
	O = base.I32_rotl(bM+aE+(N&(L|aF)|L&aF)+f, j)
	a7 = 5
	P = base.I32_rotl(bP+aF+(O&(N|L)|N&L)+f, a7)
	o = 9
	Q = base.I32_rotl(bO+L+(P&(O|N)|O&N)+f, o)
	a8 = 13
	R = base.I32_rotl(bN+N+(Q&(P|O)|P&O)+f, a8)
	S = base.I32_rotl(bK+O+(R&(Q|P)|Q&P)+f, j)
	T = base.I32_rotl(bS+P+(S&(R|Q)|R&Q)+f, a7)
	U = base.I32_rotl(bV+Q+(T&(S|R)|S&R)+f, o)
	V = base.I32_rotl(bY+R+(U&(T|S)|T&S)+f, a8)
	W = base.I32_rotl(bL+S+(V&(U|T)|U&T)+f, j)
	X = base.I32_rotl(bR+T+(W&(V|U)|V&U)+f, a7)
	Y = base.I32_rotl(bU+U+(X&(W|V)|W&V)+f, o)
	Z = base.I32_rotl(bX+V+(Y&(X|W)|X&W)+f, a8)
	aa = base.I32_rotl(bJ+W+(Z&(Y|X)|Y&X)+f, j)
	aG = base.I32_rotl(bQ+X+(aa&(Z|Y)|Z&Y)+f, a7)
	bZ = base.I32_rotl(bT+Y+(aG&(aa|Z)|aa&Z)+f, o)
	b0 = base.I32_rotl(bW+Z+(bZ&(aG|aa)|aG&aa)+f, a8)
	cd = b0 ^ bZ
	g = 1859775393
	a9 = base.I32_rotl(bM+aa+(cd^aG)+g, j)
	ba = base.I32_rotl(bO+aG+(cd^a9)+g, o)
	bb = base.I32_rotl(bP+bZ+(a9^b0^ba)+g, n)
	bc = 15
	bd = base.I32_rotl(bN+b0+(ba^a9^bb)+g, bc)
	be = base.I32_rotl(bL+a9+(bb^ba^bd)+g, j)
	bf = base.I32_rotl(bU+ba+(bd^bb^be)+g, o)
	bg = base.I32_rotl(bR+bb+(be^bd^bf)+g, n)
	bh = base.I32_rotl(bX+bd+(bf^be^bg)+g, bc)
	bi = base.I32_rotl(bK+be+(bg^bf^bh)+g, j)
	bj = base.I32_rotl(bV+bf+(bh^bg^bi)+g, o)
	bk = base.I32_rotl(bS+bg+(bi^bh^bj)+g, n)
	bl = base.I32_rotl(bY+bh+(bj^bi^bk)+g, bc)
	bm = base.I32_rotl(bJ+bi+(bk^bj^bl)+g, j)
	cy = *I(p.Add(a, u(l0)))
	ce = bm + cy
	*I(p.Add(a, u(l0))) = ce
	b1 = base.I32_rotl(bT+bj+(bl^bk^bm)+g, o)
	cz = *I(p.Add(a, v(u(l0))+12))
	cf = b1 + cz
	*I(p.Add(a, v(u(l0))+12)) = cf
	cg = base.I32_rotl(bQ+bk+(bm^bl^b1)+g, n)
	cA = *I(p.Add(a, v(u(l0))+8))
	ch = cg + cA
	*I(p.Add(a, v(u(l0))+8)) = ch
	cB = *I(p.Add(a, v(u(l0))+4))
	ci = base.I32_rotl(bW+bl+(b1^bm^cg)+g, bc) + cB
	*I(p.Add(a, v(u(l0))+4)) = ci
	c = c + 64
	bI = bI + -1
	a4 = cf
	ar = ch
	K = ci
	cc = ce
	goto j
e:
	if l2 == 0 {
		goto k
	}
	base.MemoryCopy(m, b4, l1, l2)
k:
	ct = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = ct + l2
	goto a
b:
	if 64 <= u(J) {
		goto i
	}
	cj = a3
	aH = J
	goto c
h:
	base.MemoryFill(m, bn, i(0), i(68))
	a3 = l1 + aJ
	J = l2 - aJ
	goto b
d:
	cj = a3 + J&-64
	aH = J & 63
	goto c
	goto d
}
func Fn4049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cO, cP, c4, bG, cJ, cQ, bH, c5, c6, c7, c8, b, cK, bI, at, f i
	var cR, au, bJ, bK, bL, bM, bN, bO, av, bP, aw, bQ, bR, h, ax, bS i
	var bT, j, bU, k, bV, l, n, bW, bX, o, q, r, s, bY, bZ, t i
	var w, x, y, b0, b1, ay, z, A, b2, B, b3, C, b4, D, E, F i
	var G, H, J, K, L, N, O, P, az, b5, cS, aA, aB, b6, aC, aD i
	var b7, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, d, b8 i
	var aR, b9, aS, ca, aT, cb, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 i
	var c9, cT, cc, da, cU, cL, db, cV, dc, cW, cd, Q, dd, de, df, dg i
	var dh, c, cM, ce, a4, g, cX, a5, cf, cg, ch, ci, cj, ck, a6, cl i
	var a7, cm, cn, R, a8, co, cp, S, cq, T, cr, U, V, cs, ct, W i
	var X, Y, Z, cu, cv, aa, ab, ac, ad, cw, cx, a9, ae, af, cy, ag i
	var cz, ah, cA, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, ba, cB i
	var cY, bb, bc, cC, bd, be, cD, bf, bg, bh, bi, bj, bk, bl, bm, bn i
	var bo, bp, bq, br, e, cE, bs, cF, bt, cG, bu, cH, bv, bw, bx, by i
	var bz, bA, bB, bC, bD, bE, di, cZ, cI, dj, c0, cN, dk, c1, dl, c2 i
	var c3, bF i
	if l2 == 0 {
		goto a
	}
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	cP = cO + l2<<3
	*I(p.Add(a, v(u(l0))+16)) = cP
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = c4 + base.B2i32(u(cP) < u(cO)) + i(u(l2)>>29)
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if bG == 0 {
		cd = l1
		Q = l2
		goto b
	}
	cJ = l0 + 24
	cQ = cJ + bG
	if u(bG+l2|l2) < 64 {
		goto e
	}
	bH = 64 - bG
	if bH == 0 {
		goto f
	}
	base.MemoryCopy(m, cQ, l1, bH)
f:
	c5 = *I(p.Add(a, v(u(l0))+12))
	c6 = *I(p.Add(a, v(u(l0))+8))
	c7 = *I(p.Add(a, v(u(l0))+4))
	c8 = *I(p.Add(a, u(l0)))
	b = cJ
	cK = 1
	bI = c5
	at = c6
	f = c7
	cR = c8
g:
	if cK == 0 {
		goto h
	}
	au = 16
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(b+au)), 0, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 4)))
	av = 4
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(b+av)), 0, 4)))
	aw = 20
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(b+aw)), 0, 4)))
	bR = 7
	h = base.I32_rotl(bM+(cR+((at^bI)&f^bI))+-680876936, bR) + f
	ax = 12
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(b+ax)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	j = base.I32_rotl(bI+bP+(h&(f^at)^at)+-389564586, ax) + h
	bU = 17
	k = base.I32_rotl(at+bT+(j&(h^f)^f)+606105819, bU) + j
	bV = 22
	l = base.I32_rotl(f+bS+(k&(j^h)^h)+-1044525330, bV) + k
	n = base.I32_rotl(bJ+h+(l&(k^j)^j)+-176418897, bR) + l
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	o = base.I32_rotl(j+bQ+(n&(l^k)^k)+1200080426, ax) + n
	q = base.I32_rotl(k+bX+(o&(n^l)^l)+-1473231341, bU) + o
	r = base.I32_rotl(l+bW+(q&(o^n)^n)+-45705983, bV) + q
	s = base.I32_rotl(bK+n+(r&(q^o)^o)+1770035416, bR) + r
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4)))
	t = base.I32_rotl(o+bN+(s&(r^q)^q)+-1958414417, ax) + s
	w = base.I32_rotl(bZ+q+(t&(s^r)^r)+-42063, bU) + t
	x = base.I32_rotl(bY+r+(w&(t^s)^s)+-1990404162, bV) + w
	y = base.I32_rotl(bL+s+(x&(w^t)^t)+1804603682, bR) + x
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4)))
	ay = base.I32_rotl(bO+t+(y&(x^w)^w)+-40341101, ax) + y
	z = base.I32_rotl(b1+w+(ay&(y^x)^x)+-1502002290, bU) + ay
	A = base.I32_rotl(b0+x+(z&(ay^y)^y)+1236535329, bV) + z
	b2 = 5
	B = base.I32_rotl(bP+y+((A^z)&ay^z)+-165796510, b2) + A
	b3 = 9
	C = base.I32_rotl(bX+ay+((B^A)&z^A)+-1069501632, b3) + B
	b4 = 14
	D = base.I32_rotl(bY+z+((C^B)&A^B)+643717713, b4) + C
	E = base.I32_rotl(bM+A+((D^C)&B^C)+-373897302, aw) + D
	F = base.I32_rotl(bQ+B+((E^D)&C^D)+-701558691, b2) + E
	G = base.I32_rotl(bZ+C+((F^E)&D^E)+38016083, b3) + F
	H = base.I32_rotl(b0+D+((G^F)&E^F)+-660478335, b4) + G
	J = base.I32_rotl(bJ+E+((H^G)&F^G)+-405537848, aw) + H
	K = base.I32_rotl(bN+F+((J^H)&G^H)+568446438, b2) + J
	L = base.I32_rotl(b1+G+((K^J)&H^J)+-1019803690, b3) + K
	N = base.I32_rotl(bS+H+((L^K)&J^K)+-187363961, b4) + L
	O = base.I32_rotl(bK+J+((N^L)&K^L)+1163531501, aw) + N
	P = base.I32_rotl(bO+K+((O^N)&L^N)+-1444681467, b2) + O
	az = base.I32_rotl(bT+L+((P^O)&N^O)+-51403784, b3) + P
	b5 = base.I32_rotl(bW+N+((az^P)&O^P)+1735328473, b4) + az
	cS = b5 ^ az
	aA = base.I32_rotl(bL+O+(cS&P^az)+-1926607734, aw) + b5
	aB = base.I32_rotl(bQ+P+(cS^aA)+-378558, av) + aA
	b6 = 11
	aC = base.I32_rotl(bK+az+(aA^b5^aB)+-2022574463, b6) + aB
	aD = base.I32_rotl(bY+b5+(aB^aA^aC)+1839030562, au) + aC
	b7 = 23
	aE = base.I32_rotl(b1+aA+(aC^aB^aD)+-35309556, b7) + aD
	aF = base.I32_rotl(bP+aB+(aD^aC^aE)+-1530992060, av) + aE
	aG = base.I32_rotl(bJ+aC+(aE^aD^aF)+1272893353, b6) + aF
	aH = base.I32_rotl(bW+aD+(aF^aE^aG)+-155497632, au) + aG
	aI = base.I32_rotl(bZ+aE+(aG^aF^aH)+-1094730640, b7) + aH
	aJ = base.I32_rotl(bO+aF+(aH^aG^aI)+681279174, av) + aI
	aK = base.I32_rotl(bM+aG+(aI^aH^aJ)+-358537222, b6) + aJ
	aL = base.I32_rotl(bS+aH+(aJ^aI^aK)+-722521979, au) + aK
	aM = base.I32_rotl(bX+aI+(aK^aJ^aL)+76029189, b7) + aL
	aN = base.I32_rotl(bN+aJ+(aL^aK^aM)+-640364487, av) + aM
	aO = base.I32_rotl(bL+aK+(aM^aL^aN)+-421815835, b6) + aN
	aP = base.I32_rotl(b0+aL+(aN^aM^aO)+530742520, au) + aO
	aQ = base.I32_rotl(bT+aM+(aO^aN^aP)+-995338651, b7) + aP
	d = -1
	b8 = 6
	aR = base.I32_rotl(bM+aN+(aQ|(aO^d)^aP)+-198630844, b8) + aQ
	b9 = 10
	aS = base.I32_rotl(bW+aO+(aR|(aP^d)^aQ)+1126891415, b9) + aR
	ca = 15
	aT = base.I32_rotl(b1+aP+(aS|(aQ^d)^aR)+-1416354905, ca) + aS
	cb = 21
	aU = base.I32_rotl(bQ+aQ+(aT|(aR^d)^aS)+-57434055, cb) + aT
	aV = base.I32_rotl(bL+aR+(aU|(aS^d)^aT)+1700485571, b8) + aU
	aW = base.I32_rotl(bS+aS+(aV|(aT^d)^aU)+-1894986606, b9) + aV
	aX = base.I32_rotl(bZ+aT+(aW|(aU^d)^aV)+-1051523, ca) + aW
	aY = base.I32_rotl(bP+aU+(aX|(aV^d)^aW)+-2054922799, cb) + aX
	aZ = base.I32_rotl(bK+aV+(aY|(aW^d)^aX)+1873313359, b8) + aY
	a0 = base.I32_rotl(b0+aW+(aZ|(aX^d)^aY)+-30611744, b9) + aZ
	a1 = base.I32_rotl(bX+aX+(a0|(aY^d)^aZ)+-1560198380, ca) + a0
	a2 = base.I32_rotl(bO+aY+(a1|(aZ^d)^a0)+1309151649, cb) + a1
	a3 = base.I32_rotl(bJ+aZ+(a2|(a0^d)^a1)+-145523070, b8) + a2
	c9 = *I(p.Add(a, u(l0)))
	cT = a3 + c9
	*I(p.Add(a, u(l0))) = cT
	cc = base.I32_rotl(bY+a0+(a3|(a1^d)^a2)+-1120210379, b9) + a3
	da = *I(p.Add(a, v(u(l0))+12))
	cU = cc + da
	*I(p.Add(a, v(u(l0))+12)) = cU
	cL = base.I32_rotl(bT+a1+(cc|(a2^d)^a3)+718787259, ca) + cc
	db = *I(p.Add(a, v(u(l0))+8))
	cV = cL + db
	*I(p.Add(a, v(u(l0))+8)) = cV
	dc = *I(p.Add(a, v(u(l0))+4))
	cW = cL + dc + base.I32_rotl(bN+a2+(cL|(a3^d)^cc)+-343485551, cb)
	*I(p.Add(a, v(u(l0))+4)) = cW
	b = b + 64
	cK = cK + d
	bI = cU
	at = cV
	f = cW
	cR = cT
	goto g
a:
	return 1
c:
	if bF == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+88)) = bF
	if bF == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+24, c3, bF)
	goto a
i:
	de = *I(p.Add(a, v(u(l0))+12))
	df = *I(p.Add(a, v(u(l0))+8))
	dg = *I(p.Add(a, v(u(l0))+4))
	dh = *I(p.Add(a, u(l0)))
	c = cd
	cM = i(u(Q) >> 6)
	ce = de
	a4 = df
	g = dg
	cX = dh
j:
	if cM == 0 {
		goto d
	}
	a5 = 16
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(c+a5)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4)))
	a6 = 4
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(c+a6)), 0, 4)))
	a7 = 20
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(c+a7)), 0, 4)))
	cn = 7
	R = base.I32_rotl(ci+(cX+((a4^ce)&g^ce))+-680876936, cn) + g
	a8 = 12
	co = *I(p.Add(a, base.MemoryEA(m, v(u(c+a8)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	S = base.I32_rotl(ce+cl+(R&(g^a4)^a4)+-389564586, a8) + R
	cq = 17
	T = base.I32_rotl(a4+cp+(S&(R^g)^g)+606105819, cq) + S
	cr = 22
	U = base.I32_rotl(g+co+(T&(S^R)^R)+-1044525330, cr) + T
	V = base.I32_rotl(cf+R+(U&(T^S)^S)+-176418897, cn) + U
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	W = base.I32_rotl(S+cm+(V&(U^T)^T)+1200080426, a8) + V
	X = base.I32_rotl(T+ct+(W&(V^U)^U)+-1473231341, cq) + W
	Y = base.I32_rotl(U+cs+(X&(W^V)^V)+-45705983, cr) + X
	Z = base.I32_rotl(cg+V+(Y&(X^W)^W)+1770035416, cn) + Y
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4)))
	aa = base.I32_rotl(W+cj+(Z&(Y^X)^X)+-1958414417, a8) + Z
	ab = base.I32_rotl(cv+X+(aa&(Z^Y)^Y)+-42063, cq) + aa
	ac = base.I32_rotl(cu+Y+(ab&(aa^Z)^Z)+-1990404162, cr) + ab
	ad = base.I32_rotl(ch+Z+(ac&(ab^aa)^aa)+1804603682, cn) + ac
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4)))
	a9 = base.I32_rotl(ck+aa+(ad&(ac^ab)^ab)+-40341101, a8) + ad
	ae = base.I32_rotl(cx+ab+(a9&(ad^ac)^ac)+-1502002290, cq) + a9
	af = base.I32_rotl(cw+ac+(ae&(a9^ad)^ad)+1236535329, cr) + ae
	cy = 5
	ag = base.I32_rotl(cl+ad+((af^ae)&a9^ae)+-165796510, cy) + af
	cz = 9
	ah = base.I32_rotl(ct+a9+((ag^af)&ae^af)+-1069501632, cz) + ag
	cA = 14
	ai = base.I32_rotl(cu+ae+((ah^ag)&af^ag)+643717713, cA) + ah
	aj = base.I32_rotl(ci+af+((ai^ah)&ag^ah)+-373897302, a7) + ai
	ak = base.I32_rotl(cm+ag+((aj^ai)&ah^ai)+-701558691, cy) + aj
	al = base.I32_rotl(cv+ah+((ak^aj)&ai^aj)+38016083, cz) + ak
	am = base.I32_rotl(cw+ai+((al^ak)&aj^ak)+-660478335, cA) + al
	an = base.I32_rotl(cf+aj+((am^al)&ak^al)+-405537848, a7) + am
	ao = base.I32_rotl(cj+ak+((an^am)&al^am)+568446438, cy) + an
	ap = base.I32_rotl(cx+al+((ao^an)&am^an)+-1019803690, cz) + ao
	aq = base.I32_rotl(co+am+((ap^ao)&an^ao)+-187363961, cA) + ap
	ar = base.I32_rotl(cg+an+((aq^ap)&ao^ap)+1163531501, a7) + aq
	as = base.I32_rotl(ck+ao+((ar^aq)&ap^aq)+-1444681467, cy) + ar
	ba = base.I32_rotl(cp+ap+((as^ar)&aq^ar)+-51403784, cz) + as
	cB = base.I32_rotl(cs+aq+((ba^as)&ar^as)+1735328473, cA) + ba
	cY = cB ^ ba
	bb = base.I32_rotl(ch+ar+(cY&as^ba)+-1926607734, a7) + cB
	bc = base.I32_rotl(cm+as+(cY^bb)+-378558, a6) + bb
	cC = 11
	bd = base.I32_rotl(cg+ba+(bb^cB^bc)+-2022574463, cC) + bc
	be = base.I32_rotl(cu+cB+(bc^bb^bd)+1839030562, a5) + bd
	cD = 23
	bf = base.I32_rotl(cx+bb+(bd^bc^be)+-35309556, cD) + be
	bg = base.I32_rotl(cl+bc+(be^bd^bf)+-1530992060, a6) + bf
	bh = base.I32_rotl(cf+bd+(bf^be^bg)+1272893353, cC) + bg
	bi = base.I32_rotl(cs+be+(bg^bf^bh)+-155497632, a5) + bh
	bj = base.I32_rotl(cv+bf+(bh^bg^bi)+-1094730640, cD) + bi
	bk = base.I32_rotl(ck+bg+(bi^bh^bj)+681279174, a6) + bj
	bl = base.I32_rotl(ci+bh+(bj^bi^bk)+-358537222, cC) + bk
	bm = base.I32_rotl(co+bi+(bk^bj^bl)+-722521979, a5) + bl
	bn = base.I32_rotl(ct+bj+(bl^bk^bm)+76029189, cD) + bm
	bo = base.I32_rotl(cj+bk+(bm^bl^bn)+-640364487, a6) + bn
	bp = base.I32_rotl(ch+bl+(bn^bm^bo)+-421815835, cC) + bo
	bq = base.I32_rotl(cw+bm+(bo^bn^bp)+530742520, a5) + bp
	br = base.I32_rotl(cp+bn+(bp^bo^bq)+-995338651, cD) + bq
	e = -1
	cE = 6
	bs = base.I32_rotl(ci+bo+(br|(bp^e)^bq)+-198630844, cE) + br
	cF = 10
	bt = base.I32_rotl(cs+bp+(bs|(bq^e)^br)+1126891415, cF) + bs
	cG = 15
	bu = base.I32_rotl(cx+bq+(bt|(br^e)^bs)+-1416354905, cG) + bt
	cH = 21
	bv = base.I32_rotl(cm+br+(bu|(bs^e)^bt)+-57434055, cH) + bu
	bw = base.I32_rotl(ch+bs+(bv|(bt^e)^bu)+1700485571, cE) + bv
	bx = base.I32_rotl(co+bt+(bw|(bu^e)^bv)+-1894986606, cF) + bw
	by = base.I32_rotl(cv+bu+(bx|(bv^e)^bw)+-1051523, cG) + bx
	bz = base.I32_rotl(cl+bv+(by|(bw^e)^bx)+-2054922799, cH) + by
	bA = base.I32_rotl(cg+bw+(bz|(bx^e)^by)+1873313359, cE) + bz
	bB = base.I32_rotl(cw+bx+(bA|(by^e)^bz)+-30611744, cF) + bA
	bC = base.I32_rotl(ct+by+(bB|(bz^e)^bA)+-1560198380, cG) + bB
	bD = base.I32_rotl(ck+bz+(bC|(bA^e)^bB)+1309151649, cH) + bC
	bE = base.I32_rotl(cf+bA+(bD|(bB^e)^bC)+-145523070, cE) + bD
	di = *I(p.Add(a, u(l0)))
	cZ = bE + di
	*I(p.Add(a, u(l0))) = cZ
	cI = base.I32_rotl(cu+bB+(bE|(bC^e)^bD)+-1120210379, cF) + bE
	dj = *I(p.Add(a, v(u(l0))+12))
	c0 = cI + dj
	*I(p.Add(a, v(u(l0))+12)) = c0
	cN = base.I32_rotl(cp+bC+(cI|(bD^e)^bE)+718787259, cG) + cI
	dk = *I(p.Add(a, v(u(l0))+8))
	c1 = cN + dk
	*I(p.Add(a, v(u(l0))+8)) = c1
	dl = *I(p.Add(a, v(u(l0))+4))
	c2 = cN + dl + base.I32_rotl(cj+bD+(cN|(bE^e)^cI)+-343485551, cH)
	*I(p.Add(a, v(u(l0))+4)) = c2
	c = c + 64
	cM = cM + e
	ce = c0
	a4 = c1
	g = c2
	cX = cZ
	goto j
e:
	if l2 == 0 {
		goto k
	}
	base.MemoryCopy(m, cQ, l1, l2)
k:
	dd = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = dd + l2
	goto a
b:
	if 64 <= u(Q) {
		goto i
	}
	c3 = cd
	bF = Q
	goto c
h:
	base.MemoryFill(m, cJ, i(0), i(68))
	cd = l1 + bH
	Q = l2 - bH
	goto b
d:
	c3 = cd + Q&-64
	bF = Q & 63
	goto c
	goto d
}
func Fn4528(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, h, b, j, k, l, d, n, o, q, g, r, s, t, w, x i
	var y, z, A, B, C, D, E, F, G, e, H, J, K, L, N, c i
	f = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	j = Fn4523(m, l1, b+8, b+4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		c = f
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	d = Fn4557(m, l, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if 0 < d {
		goto c
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 527326, 157, 429537)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 4, 524301, g, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(b))+8))
	Fn1071(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = 0
b:
	m.G0 = b + 16
	return c
a:
	return 0
c:
	w = *I(p.Add(a, v(u(l1))+8))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	y = Fn4136(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(b))+4))
	B = *I(p.Add(a, v(u(b))+8))
	C = *I(p.Add(a, v(u(b))+12))
	D = Fn1089(m, l0, y, 0, A, B, C, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		c = 1
		goto b
	}
	Fn2571(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn2573(m, 527326, 164, 429537)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 4, 524301, e, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, v(u(b))+8))
	Fn1071(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(b))+12))
	Fn3736(m, L, d, 527326, 166)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = e
	goto b
}
func Fn4740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, n, d, g, k, e, f, b, o, l, c i
	if l2 == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = h + l2<<3
	*I(p.Add(a, v(u(l0))+20)) = j
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(l0))+24)) = n + base.B2i32(u(j) < u(h)) + i(u(l2)>>29)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if d == 0 {
		f = l1
		b = l2
		goto b
	}
	g = l0 + 28
	k = g + d
	if u(d+l2|l2) < 64 {
		goto c
	}
	e = 64 - d
	if e == 0 {
		goto d
	}
	base.MemoryCopy(m, k, l1, e)
d:
	Fn4741(m, l0, g, 1)
	a = m.M
	base.MemoryFill(m, g, i(0), i(68))
	f = l1 + e
	b = l2 - e
b:
	if 64 <= u(b) {
		goto e
	}
	l = f
	c = b
f:
	if c == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+92)) = c
	if c == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+28, l, c)
a:
	return 1
e:
	Fn4741(m, l0, f, i(u(b)>>6))
	a = m.M
	l = f + b&-64
	c = b & 63
	goto f
c:
	if l2 == 0 {
		goto g
	}
	base.MemoryCopy(m, k, l1, l2)
g:
	o = *I(p.Add(a, v(u(l0))+92))
	*I(p.Add(a, v(u(l0))+92)) = o + l2
	goto a
}
func Fn4750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dn, do, fF, cb, cK, dp, cc, fG, b, fH, fI, fJ, fK, fL, fM, fN i
	var fO, h, cL, cM, bU, bJ, R, cN, bV, bB, K, cd, d, k, e, dq i
	var fP, cO, fQ, fR, fS, dr, fT, fU, fV, fW, ds, fX, fY, fZ, f0, dt i
	var ce, du, cf, dv, cg, dw, ch, dx, ci, dy, cj, dz, ck, dA, cl, dB i
	var cm, dC, cn, dD, co, dE, cp, dF, s, t, w, x, y, z, dG, ad i
	var aN, dH, ae, aO, dI, af, aP, dJ, ag, aQ, dK, ah, aR, dL, ai, aS i
	var dM, aj, aT, dN, ak, aU, dO, al, aV, dP, am, aW, dQ, an, aX, dR i
	var ao, aY, dS, ap, aZ, dT, bC, bK, dU, bW, bX, dV, q, L, S, bD i
	var T, bY, bL, cP, cQ, bZ, dW, cR, dX, A, N, dY, dZ, cq, a0, U i
	var a1, f1, f2, cr, V, W, n, bM, f3, cS, cs, d0, d1, d2, f4, f5 i
	var cT, d3, d4, d5, cU, d6, f6, f7, cV, d7, d8, d9, cW, f8, f9, cX i
	var ea, eb, ga, cY, cZ, ec, ed, gb, c0, c1, ee, ef, gc, c2, c3, eg i
	var a2, a3, a4, a5, a6, gd, eh, aq, ge, a7, ei, ar, gf, a8, ej, as i
	var gg, a9, ek, at, gh, ba, el, au, gi, bb, em, bE, gj, bN, en, b0 i
	var gk, b1, eo, ep, eq, er, es, et, eu, ev, ew, ct, bO, gl, gm, c i
	var gn, gp, gq, gr, gs, gt, gu, gv, j, c4, c5, b2, bP, X, c6, b3 i
	var bF, O, cu, f, l, g, ex, gw, c7, gx, gy, gz, ey, gA, gB, gC i
	var gD, ez, gE, gF, gG, gH, eA, cv, eB, cw, eC, cx, eD, cy, eE, cz i
	var eF, cA, eG, cB, eH, cC, eI, cD, eJ, cE, eK, cF, eL, cG, eM, C i
	var D, E, F, G, H, eN, av, bc, eO, aw, bd, eP, ax, be, eQ, ay i
	var bf, eR, az, bg, eS, aA, bh, eT, aB, bi, eU, aC, bj, eV, aD, bk i
	var eW, aE, bl, eX, aF, bm, eY, aG, bn, eZ, aH, bo, e0, bG, bQ, e1 i
	var b4, b5, e2, r, P, Y, bH, Z, b6, bR, c8, c9, b7, e3, da, e4 i
	var J, Q, e5, e6, cH, bp, aa, bq, gI, gJ, cI, ab, ac, o, bS, gK i
	var db, cJ, e7, e8, e9, gL, gM, dc, fa, fb, fc, dd, fd, gN, gO, de i
	var fe, ff, fg, df, gP, gQ, dg, fh, fi, gR, dh, di, fj, fk, gS, dj i
	var dk, fl, fm, gT, dl, dm, fn, br, bs, bt, bu, bv, gU, fo, aI, gV i
	var bw, fp, aJ, gW, bx, fq, aK, gX, by, fr, aL, gY, bz, fs, aM, gZ i
	var bA, ft, bI, g0, bT, fu, b8, g1, b9, fv, fw, fx, fy, fz, fA, fB i
	var fC, fD, fE, ca i
	if l2 == 0 {
		goto a
	}
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	do = dn + l2<<3
	*I(p.Add(a, v(u(l0))+32)) = do
	fF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, v(u(l0))+36)) = fF + base.B2i32(u(do) < u(dn)) + i(u(l2)>>29)
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if cb == 0 {
		ct = l1
		bO = l2
		goto b
	}
	cK = l0 + 40
	dp = cK + cb
	if u(cb+l2|l2) < 64 {
		goto d
	}
	cc = 64 - cb
	if cc == 0 {
		goto e
	}
	base.MemoryCopy(m, dp, l1, cc)
e:
	fG = m.G0
	b = fG - 64
	fH = *I(p.Add(a, v(u(l0))+28))
	fI = *I(p.Add(a, v(u(l0))+24))
	fJ = *I(p.Add(a, v(u(l0))+20))
	fK = *I(p.Add(a, v(u(l0))+16))
	fL = *I(p.Add(a, v(u(l0))+12))
	fM = *I(p.Add(a, v(u(l0))+8))
	fN = *I(p.Add(a, v(u(l0))+4))
	fO = *I(p.Add(a, u(l0)))
	h = cK
	cL = 1
	cM = fH
	bU = fI
	bJ = fJ
	R = fK
	cN = fL
	bV = fM
	bB = fN
	K = fO
f:
	if cL == 0 {
		goto g
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	d = 24
	k = 65280
	e = 8
	dq = cd<<(uint(d)%32) | cd&k<<(uint(e)%32) | (i(u(cd)>>(uint(e)%32))&k | i(u(cd)>>(uint(d)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = dq
	fP = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 5, 1))))
	cO = 16
	fQ = i(*B(p.Add(a, v(u(h))+4)))
	fR = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 6, 1))))
	fS = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 7, 1))))
	dr = fP<<(uint(cO)%32) | fQ<<(uint(d)%32) | fR<<(uint(e)%32) | fS
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = dr
	fT = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 9, 1))))
	fU = i(*B(p.Add(a, v(u(h))+8)))
	fV = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 10, 1))))
	fW = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	ds = fT<<(uint(cO)%32) | fU<<(uint(d)%32) | fV<<(uint(e)%32) | fW
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = ds
	fX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 13, 1))))
	fY = i(*B(p.Add(a, v(u(h))+12)))
	fZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 14, 1))))
	f0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 15, 1))))
	dt = fX<<(uint(cO)%32) | fY<<(uint(d)%32) | fZ<<(uint(e)%32) | f0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = dt
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	du = ce<<(uint(d)%32) | ce&k<<(uint(e)%32) | (i(u(ce)>>(uint(e)%32))&k | i(u(ce)>>(uint(d)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = du
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	dv = cf<<(uint(d)%32) | cf&k<<(uint(e)%32) | (i(u(cf)>>(uint(e)%32))&k | i(u(cf)>>(uint(d)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = dv
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	dw = cg<<(uint(d)%32) | cg&k<<(uint(e)%32) | (i(u(cg)>>(uint(e)%32))&k | i(u(cg)>>(uint(d)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = dw
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	dx = ch<<(uint(d)%32) | ch&k<<(uint(e)%32) | (i(u(ch)>>(uint(e)%32))&k | i(u(ch)>>(uint(d)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = dx
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	dy = ci<<(uint(d)%32) | ci&k<<(uint(e)%32) | (i(u(ci)>>(uint(e)%32))&k | i(u(ci)>>(uint(d)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = dy
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 36, 4)))
	dz = cj<<(uint(d)%32) | cj&k<<(uint(e)%32) | (i(u(cj)>>(uint(e)%32))&k | i(u(cj)>>(uint(d)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = dz
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	dA = ck<<(uint(d)%32) | ck&k<<(uint(e)%32) | (i(u(ck)>>(uint(e)%32))&k | i(u(ck)>>(uint(d)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = dA
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 44, 4)))
	dB = cl<<(uint(d)%32) | cl&k<<(uint(e)%32) | (i(u(cl)>>(uint(e)%32))&k | i(u(cl)>>(uint(d)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = dB
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 4)))
	dC = cm<<(uint(d)%32) | cm&k<<(uint(e)%32) | (i(u(cm)>>(uint(e)%32))&k | i(u(cm)>>(uint(d)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = dC
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	dD = cn<<(uint(d)%32) | cn&k<<(uint(e)%32) | (i(u(cn)>>(uint(e)%32))&k | i(u(cn)>>(uint(d)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = dD
	co = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 4)))
	dE = co<<(uint(d)%32) | co&k<<(uint(e)%32) | (i(u(co)>>(uint(e)%32))&k | i(u(co)>>(uint(d)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = dE
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 60, 4)))
	dF = cp<<(uint(d)%32) | cp&k<<(uint(e)%32) | (i(u(cp)>>(uint(e)%32))&k | i(u(cp)>>(uint(d)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = dF
	s = 30
	t = 19
	w = 10
	x = 26
	y = 21
	z = 7
	dG = base.I32_rotl(R, x) ^ base.I32_rotl(R, y) ^ base.I32_rotl(R, z) + cM + ((bJ^bU)&R ^ bU) + dq + 1116352408
	ad = (bV^bB)&K ^ bV&bB + (base.I32_rotl(K, s) ^ base.I32_rotl(K, t) ^ base.I32_rotl(K, w)) + dG
	aN = dG + cN
	dH = bU + ((R^bJ)&aN ^ bJ) + (base.I32_rotl(aN, x) ^ base.I32_rotl(aN, y) ^ base.I32_rotl(aN, z)) + dr + 1899447441
	ae = base.I32_rotl(ad, s) ^ base.I32_rotl(ad, t) ^ base.I32_rotl(ad, w) + (ad&(bB^K) ^ bB&K) + dH
	aO = dH + bV
	dI = bJ + ds + ((aN^R)&aO ^ R) + (base.I32_rotl(aO, x) ^ base.I32_rotl(aO, y) ^ base.I32_rotl(aO, z)) + -1245643825
	af = base.I32_rotl(ae, s) ^ base.I32_rotl(ae, t) ^ base.I32_rotl(ae, w) + (ae&(ad^K) ^ ad&K) + dI
	aP = dI + bB
	dJ = R + dt + ((aO^aN)&aP ^ aN) + (base.I32_rotl(aP, x) ^ base.I32_rotl(aP, y) ^ base.I32_rotl(aP, z)) + -373957723
	ag = base.I32_rotl(af, s) ^ base.I32_rotl(af, t) ^ base.I32_rotl(af, w) + (af&(ae^ad) ^ ae&ad) + dJ
	aQ = dJ + K
	dK = aN + du + ((aP^aO)&aQ ^ aO) + (base.I32_rotl(aQ, x) ^ base.I32_rotl(aQ, y) ^ base.I32_rotl(aQ, z)) + 961987163
	ah = base.I32_rotl(ag, s) ^ base.I32_rotl(ag, t) ^ base.I32_rotl(ag, w) + (ag&(af^ae) ^ af&ae) + dK
	aR = dK + ad
	dL = aO + dv + ((aQ^aP)&aR ^ aP) + (base.I32_rotl(aR, x) ^ base.I32_rotl(aR, y) ^ base.I32_rotl(aR, z)) + 1508970993
	ai = base.I32_rotl(ah, s) ^ base.I32_rotl(ah, t) ^ base.I32_rotl(ah, w) + (ah&(ag^af) ^ ag&af) + dL
	aS = dL + ae
	dM = aP + dw + ((aR^aQ)&aS ^ aQ) + (base.I32_rotl(aS, x) ^ base.I32_rotl(aS, y) ^ base.I32_rotl(aS, z)) + -1841331548
	aj = base.I32_rotl(ai, s) ^ base.I32_rotl(ai, t) ^ base.I32_rotl(ai, w) + (ai&(ah^ag) ^ ah&ag) + dM
	aT = dM + af
	dN = aQ + dx + ((aS^aR)&aT ^ aR) + (base.I32_rotl(aT, x) ^ base.I32_rotl(aT, y) ^ base.I32_rotl(aT, z)) + -1424204075
	ak = base.I32_rotl(aj, s) ^ base.I32_rotl(aj, t) ^ base.I32_rotl(aj, w) + (aj&(ai^ah) ^ ai&ah) + dN
	aU = dN + ag
	dO = aR + dy + ((aT^aS)&aU ^ aS) + (base.I32_rotl(aU, x) ^ base.I32_rotl(aU, y) ^ base.I32_rotl(aU, z)) + -670586216
	al = base.I32_rotl(ak, s) ^ base.I32_rotl(ak, t) ^ base.I32_rotl(ak, w) + (ak&(aj^ai) ^ aj&ai) + dO
	aV = dO + ah
	dP = aS + dz + ((aU^aT)&aV ^ aT) + (base.I32_rotl(aV, x) ^ base.I32_rotl(aV, y) ^ base.I32_rotl(aV, z)) + 310598401
	am = base.I32_rotl(al, s) ^ base.I32_rotl(al, t) ^ base.I32_rotl(al, w) + (al&(ak^aj) ^ ak&aj) + dP
	aW = dP + ai
	dQ = aT + dA + ((aV^aU)&aW ^ aU) + (base.I32_rotl(aW, x) ^ base.I32_rotl(aW, y) ^ base.I32_rotl(aW, z)) + 607225278
	an = base.I32_rotl(am, s) ^ base.I32_rotl(am, t) ^ base.I32_rotl(am, w) + (am&(al^ak) ^ al&ak) + dQ
	aX = dQ + aj
	dR = dB + aU + ((aW^aV)&aX ^ aV) + (base.I32_rotl(aX, x) ^ base.I32_rotl(aX, y) ^ base.I32_rotl(aX, z)) + 1426881987
	ao = base.I32_rotl(an, s) ^ base.I32_rotl(an, t) ^ base.I32_rotl(an, w) + (an&(am^al) ^ am&al) + dR
	aY = dR + ak
	dS = dC + aV + ((aX^aW)&aY ^ aW) + (base.I32_rotl(aY, x) ^ base.I32_rotl(aY, y) ^ base.I32_rotl(aY, z)) + 1925078388
	ap = base.I32_rotl(ao, s) ^ base.I32_rotl(ao, t) ^ base.I32_rotl(ao, w) + (ao&(an^am) ^ an&am) + dS
	aZ = dS + al
	dT = dD + aW + ((aY^aX)&aZ ^ aX) + (base.I32_rotl(aZ, x) ^ base.I32_rotl(aZ, y) ^ base.I32_rotl(aZ, z)) + -2132889090
	bC = base.I32_rotl(ap, s) ^ base.I32_rotl(ap, t) ^ base.I32_rotl(ap, w) + (ap&(ao^an) ^ ao&an) + dT
	bK = dT + am
	dU = dE + aX + ((aZ^aY)&bK ^ aY) + (base.I32_rotl(bK, x) ^ base.I32_rotl(bK, y) ^ base.I32_rotl(bK, z)) + -1680079193
	bW = base.I32_rotl(bC, s) ^ base.I32_rotl(bC, t) ^ base.I32_rotl(bC, w) + (bC&(ap^ao) ^ ap&ao) + dU
	bX = dU + an
	dV = dF + aY + ((bK^aZ)&bX ^ aZ) + (base.I32_rotl(bX, x) ^ base.I32_rotl(bX, y) ^ base.I32_rotl(bX, z)) + -1046744716
	q = 31
	L = base.I32_rotl(bW, s) ^ base.I32_rotl(bW, t) ^ base.I32_rotl(bW, w) + (bW&(bC^ap) ^ bC&ap) + dV
	S = 9588800
	bD = bW
	T = dV + ao
	bY = bK
	bL = bX
	cP = aZ
	cQ = ap
	bZ = bC
h:
	dW = q + -15
	if 63 < u(dW) {
		goto i
	}
	cR = 8
	dX = dW & cR
	A = 2
	N = b + dX<<(uint(A)%32)
	dY = 9
	dZ = b + (q+-14)&dY<<(uint(A)%32)
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(dZ)), 0, 4)))
	a0 = 25
	U = 14
	a1 = 3
	f1 = *I(p.Add(a, base.MemoryEA(m, v(u(b+(q+-6)&dY<<(uint(A)%32))), 0, 4)))
	f2 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(b+(q+-1)&U<<(uint(A)%32))), 0, 4)))
	V = 15
	W = 13
	n = 10
	bM = base.I32_rotl(cq, a0) ^ base.I32_rotl(cq, U) ^ i(u(cq)>>(uint(a1)%32)) + f1 + f2 + (base.I32_rotl(cr, V) ^ base.I32_rotl(cr, W) ^ i(u(cr)>>(uint(n)%32)))
	*I(p.Add(a, u(N))) = bM
	f3 = *I(p.Add(a, base.MemoryEA(m, v(u(b+(q+-5)&n<<(uint(A)%32))), 0, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(b+q&V<<(uint(A)%32))), 0, 4)))
	d0 = cq + f3 + (base.I32_rotl(cS, a0) ^ base.I32_rotl(cS, U) ^ i(u(cS)>>(uint(a1)%32))) + (base.I32_rotl(cs, V) ^ base.I32_rotl(cs, W) ^ i(u(cs)>>(uint(n)%32)))
	*I(p.Add(a, u(dZ))) = d0
	d1 = b + (q+-13)&n<<(uint(A)%32)
	d2 = 11
	f4 = *I(p.Add(a, base.MemoryEA(m, v(u(b+(q+-4)&d2<<(uint(A)%32))), 0, 4)))
	f5 = *I(p.Add(a, base.MemoryEA(m, v(u(d1)), 0, 4)))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	d3 = f4 + (base.I32_rotl(bM, V) ^ base.I32_rotl(bM, W) ^ i(u(bM)>>(uint(n)%32))) + f5 + (base.I32_rotl(cT, a0) ^ base.I32_rotl(cT, U) ^ i(u(cT)>>(uint(a1)%32)))
	*I(p.Add(a, u(d1))) = d3
	d4 = b + (q+-12)&d2<<(uint(A)%32)
	d5 = N + 16
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(d5)), 0, 4)))
	d6 = 12
	f6 = *I(p.Add(a, base.MemoryEA(m, v(u(b+(q+-3)&d6<<(uint(A)%32))), 0, 4)))
	f7 = *I(p.Add(a, base.MemoryEA(m, v(u(d4)), 0, 4)))
	cV = *I(p.Add(a, v(u(N))+4))
	d7 = base.I32_rotl(cU, a0) ^ base.I32_rotl(cU, U) ^ i(u(cU)>>(uint(a1)%32)) + f6 + f7 + (base.I32_rotl(cV, V) ^ base.I32_rotl(cV, W) ^ i(u(cV)>>(uint(n)%32)))
	*I(p.Add(a, u(d4))) = d7
	d8 = b + (q+-11)&d6<<(uint(A)%32)
	d9 = N + 20
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(d9)), 0, 4)))
	f8 = *I(p.Add(a, base.MemoryEA(m, v(u(b+(q+-2)&W<<(uint(A)%32))), 0, 4)))
	f9 = *I(p.Add(a, base.MemoryEA(m, v(u(d8)), 0, 4)))
	cX = *I(p.Add(a, v(u(N))+8))
	ea = base.I32_rotl(cW, a0) ^ base.I32_rotl(cW, U) ^ i(u(cW)>>(uint(a1)%32)) + f8 + f9 + (base.I32_rotl(cX, V) ^ base.I32_rotl(cX, W) ^ i(u(cX)>>(uint(n)%32)))
	*I(p.Add(a, u(d8))) = ea
	eb = b + (q+-10)&W<<(uint(A)%32)
	ga = *I(p.Add(a, base.MemoryEA(m, v(u(eb)), 0, 4)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(N+24)), 0, 4)))
	cZ = *I(p.Add(a, v(u(N))+12))
	ec = cr + ga + (base.I32_rotl(cY, a0) ^ base.I32_rotl(cY, U) ^ i(u(cY)>>(uint(a1)%32))) + (base.I32_rotl(cZ, V) ^ base.I32_rotl(cZ, W) ^ i(u(cZ)>>(uint(n)%32)))
	*I(p.Add(a, u(eb))) = ec
	ed = b + (q+-9)&U<<(uint(A)%32)
	gb = *I(p.Add(a, base.MemoryEA(m, v(u(ed)), 0, 4)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(N+28)), 0, 4)))
	c1 = *I(p.Add(a, u(d5)))
	ee = cs + gb + (base.I32_rotl(c0, a0) ^ base.I32_rotl(c0, U) ^ i(u(c0)>>(uint(a1)%32))) + (base.I32_rotl(c1, V) ^ base.I32_rotl(c1, W) ^ i(u(c1)>>(uint(n)%32)))
	*I(p.Add(a, u(ed))) = ee
	ef = b + (q+-8)&V<<(uint(A)%32)
	gc = *I(p.Add(a, base.MemoryEA(m, v(u(ef)), 0, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(b+(dX^cR)<<(uint(A)%32))), 0, 4)))
	c3 = *I(p.Add(a, u(d9)))
	eg = gc + bM + (base.I32_rotl(c2, a0) ^ base.I32_rotl(c2, U) ^ i(u(c2)>>(uint(a1)%32))) + (base.I32_rotl(c3, V) ^ base.I32_rotl(c3, W) ^ i(u(c3)>>(uint(n)%32)))
	*I(p.Add(a, u(ef))) = eg
	a2 = 30
	a3 = 19
	a4 = 26
	a5 = 21
	a6 = 7
	gd = *I(p.Add(a, base.MemoryEA(m, v(u(S+64)), 0, 4)))
	eh = cP + (base.I32_rotl(T, a4) ^ base.I32_rotl(T, a5) ^ base.I32_rotl(T, a6)) + ((bL^bY)&T ^ bY) + gd + bM
	aq = base.I32_rotl(L, a2) ^ base.I32_rotl(L, a3) ^ base.I32_rotl(L, n) + (L&(bD^bZ) ^ bD&bZ) + eh
	ge = *I(p.Add(a, base.MemoryEA(m, v(u(S+68)), 0, 4)))
	a7 = eh + cQ
	ei = ge + bY + ((T^bL)&a7 ^ bL) + (base.I32_rotl(a7, a4) ^ base.I32_rotl(a7, a5) ^ base.I32_rotl(a7, a6)) + d0
	ar = base.I32_rotl(aq, a2) ^ base.I32_rotl(aq, a3) ^ base.I32_rotl(aq, n) + (aq&(L^bD) ^ L&bD) + ei
	gf = *I(p.Add(a, base.MemoryEA(m, v(u(S+72)), 0, 4)))
	a8 = ei + bZ
	ej = gf + bL + d3 + ((a7^T)&a8 ^ T) + (base.I32_rotl(a8, a4) ^ base.I32_rotl(a8, a5) ^ base.I32_rotl(a8, a6))
	as = base.I32_rotl(ar, a2) ^ base.I32_rotl(ar, a3) ^ base.I32_rotl(ar, n) + (ar&(aq^L) ^ aq&L) + ej
	gg = *I(p.Add(a, base.MemoryEA(m, v(u(S+76)), 0, 4)))
	a9 = ej + bD
	ek = gg + T + d7 + ((a8^a7)&a9 ^ a7) + (base.I32_rotl(a9, a4) ^ base.I32_rotl(a9, a5) ^ base.I32_rotl(a9, a6))
	at = base.I32_rotl(as, a2) ^ base.I32_rotl(as, a3) ^ base.I32_rotl(as, n) + (as&(ar^aq) ^ ar&aq) + ek
	gh = *I(p.Add(a, base.MemoryEA(m, v(u(S+80)), 0, 4)))
	ba = ek + L
	el = gh + a7 + ea + ((a9^a8)&ba ^ a8) + (base.I32_rotl(ba, a4) ^ base.I32_rotl(ba, a5) ^ base.I32_rotl(ba, a6))
	au = base.I32_rotl(at, a2) ^ base.I32_rotl(at, a3) ^ base.I32_rotl(at, n) + (at&(as^ar) ^ as&ar) + el
	gi = *I(p.Add(a, base.MemoryEA(m, v(u(S+84)), 0, 4)))
	bb = el + aq
	em = gi + a8 + ec + ((ba^a9)&bb ^ a9) + (base.I32_rotl(bb, a4) ^ base.I32_rotl(bb, a5) ^ base.I32_rotl(bb, a6))
	bE = base.I32_rotl(au, a2) ^ base.I32_rotl(au, a3) ^ base.I32_rotl(au, n) + (au&(at^as) ^ at&as) + em
	gj = *I(p.Add(a, base.MemoryEA(m, v(u(S+88)), 0, 4)))
	bN = em + ar
	en = gj + a9 + ee + ((bb^ba)&bN ^ ba) + (base.I32_rotl(bN, a4) ^ base.I32_rotl(bN, a5) ^ base.I32_rotl(bN, a6))
	b0 = base.I32_rotl(bE, a2) ^ base.I32_rotl(bE, a3) ^ base.I32_rotl(bE, n) + (bE&(au^at) ^ au&at) + en
	gk = *I(p.Add(a, base.MemoryEA(m, v(u(S+92)), 0, 4)))
	b1 = en + as
	eo = gk + ba + eg + ((bN^bb)&b1 ^ bb) + (base.I32_rotl(b1, a4) ^ base.I32_rotl(b1, a5) ^ base.I32_rotl(b1, a6))
	q = q + cR
	L = base.I32_rotl(b0, a2) ^ base.I32_rotl(b0, a3) ^ base.I32_rotl(b0, n) + (b0&(bE^au) ^ bE&au) + eo
	S = S + 32
	bD = b0
	T = eo + at
	bY = bN
	bL = b1
	cP = bb
	cQ = au
	bZ = bE
	goto h
a:
	return 1
c:
	if ca == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+104)) = ca
	if ca == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+40, fE, ca)
	goto a
j:
	gm = m.G0
	c = gm - 64
	gn = *I(p.Add(a, v(u(l0))+28))
	gp = *I(p.Add(a, v(u(l0))+24))
	gq = *I(p.Add(a, v(u(l0))+20))
	gr = *I(p.Add(a, v(u(l0))+16))
	gs = *I(p.Add(a, v(u(l0))+12))
	gt = *I(p.Add(a, v(u(l0))+8))
	gu = *I(p.Add(a, v(u(l0))+4))
	gv = *I(p.Add(a, u(l0)))
	j = ct
	c4 = i(u(bO) >> 6)
	c5 = gn
	b2 = gp
	bP = gq
	X = gr
	c6 = gs
	b3 = gt
	bF = gu
	O = gv
k:
	if c4 == 0 {
		goto l
	}
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	f = 24
	l = 65280
	g = 8
	ex = cu<<(uint(f)%32) | cu&l<<(uint(g)%32) | (i(u(cu)>>(uint(g)%32))&l | i(u(cu)>>(uint(f)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = ex
	gw = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 5, 1))))
	c7 = 16
	gx = i(*B(p.Add(a, v(u(j))+4)))
	gy = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 6, 1))))
	gz = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 7, 1))))
	ey = gw<<(uint(c7)%32) | gx<<(uint(f)%32) | gy<<(uint(g)%32) | gz
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = ey
	gA = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 9, 1))))
	gB = i(*B(p.Add(a, v(u(j))+8)))
	gC = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 10, 1))))
	gD = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	ez = gA<<(uint(c7)%32) | gB<<(uint(f)%32) | gC<<(uint(g)%32) | gD
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = ez
	gE = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 13, 1))))
	gF = i(*B(p.Add(a, v(u(j))+12)))
	gG = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 14, 1))))
	gH = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 15, 1))))
	eA = gE<<(uint(c7)%32) | gF<<(uint(f)%32) | gG<<(uint(g)%32) | gH
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = eA
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	eB = cv<<(uint(f)%32) | cv&l<<(uint(g)%32) | (i(u(cv)>>(uint(g)%32))&l | i(u(cv)>>(uint(f)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = eB
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	eC = cw<<(uint(f)%32) | cw&l<<(uint(g)%32) | (i(u(cw)>>(uint(g)%32))&l | i(u(cw)>>(uint(f)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = eC
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 24, 4)))
	eD = cx<<(uint(f)%32) | cx&l<<(uint(g)%32) | (i(u(cx)>>(uint(g)%32))&l | i(u(cx)>>(uint(f)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = eD
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	eE = cy<<(uint(f)%32) | cy&l<<(uint(g)%32) | (i(u(cy)>>(uint(g)%32))&l | i(u(cy)>>(uint(f)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = eE
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 32, 4)))
	eF = cz<<(uint(f)%32) | cz&l<<(uint(g)%32) | (i(u(cz)>>(uint(g)%32))&l | i(u(cz)>>(uint(f)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = eF
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 36, 4)))
	eG = cA<<(uint(f)%32) | cA&l<<(uint(g)%32) | (i(u(cA)>>(uint(g)%32))&l | i(u(cA)>>(uint(f)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = eG
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 40, 4)))
	eH = cB<<(uint(f)%32) | cB&l<<(uint(g)%32) | (i(u(cB)>>(uint(g)%32))&l | i(u(cB)>>(uint(f)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = eH
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 44, 4)))
	eI = cC<<(uint(f)%32) | cC&l<<(uint(g)%32) | (i(u(cC)>>(uint(g)%32))&l | i(u(cC)>>(uint(f)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = eI
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 48, 4)))
	eJ = cD<<(uint(f)%32) | cD&l<<(uint(g)%32) | (i(u(cD)>>(uint(g)%32))&l | i(u(cD)>>(uint(f)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = eJ
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 52, 4)))
	eK = cE<<(uint(f)%32) | cE&l<<(uint(g)%32) | (i(u(cE)>>(uint(g)%32))&l | i(u(cE)>>(uint(f)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = eK
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 56, 4)))
	eL = cF<<(uint(f)%32) | cF&l<<(uint(g)%32) | (i(u(cF)>>(uint(g)%32))&l | i(u(cF)>>(uint(f)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = eL
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 60, 4)))
	eM = cG<<(uint(f)%32) | cG&l<<(uint(g)%32) | (i(u(cG)>>(uint(g)%32))&l | i(u(cG)>>(uint(f)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = eM
	C = 30
	D = 19
	E = 10
	F = 26
	G = 21
	H = 7
	eN = base.I32_rotl(X, F) ^ base.I32_rotl(X, G) ^ base.I32_rotl(X, H) + c5 + ((bP^b2)&X ^ b2) + ex + 1116352408
	av = (b3^bF)&O ^ b3&bF + (base.I32_rotl(O, C) ^ base.I32_rotl(O, D) ^ base.I32_rotl(O, E)) + eN
	bc = eN + c6
	eO = b2 + ((X^bP)&bc ^ bP) + (base.I32_rotl(bc, F) ^ base.I32_rotl(bc, G) ^ base.I32_rotl(bc, H)) + ey + 1899447441
	aw = base.I32_rotl(av, C) ^ base.I32_rotl(av, D) ^ base.I32_rotl(av, E) + (av&(bF^O) ^ bF&O) + eO
	bd = eO + b3
	eP = bP + ez + ((bc^X)&bd ^ X) + (base.I32_rotl(bd, F) ^ base.I32_rotl(bd, G) ^ base.I32_rotl(bd, H)) + -1245643825
	ax = base.I32_rotl(aw, C) ^ base.I32_rotl(aw, D) ^ base.I32_rotl(aw, E) + (aw&(av^O) ^ av&O) + eP
	be = eP + bF
	eQ = X + eA + ((bd^bc)&be ^ bc) + (base.I32_rotl(be, F) ^ base.I32_rotl(be, G) ^ base.I32_rotl(be, H)) + -373957723
	ay = base.I32_rotl(ax, C) ^ base.I32_rotl(ax, D) ^ base.I32_rotl(ax, E) + (ax&(aw^av) ^ aw&av) + eQ
	bf = eQ + O
	eR = bc + eB + ((be^bd)&bf ^ bd) + (base.I32_rotl(bf, F) ^ base.I32_rotl(bf, G) ^ base.I32_rotl(bf, H)) + 961987163
	az = base.I32_rotl(ay, C) ^ base.I32_rotl(ay, D) ^ base.I32_rotl(ay, E) + (ay&(ax^aw) ^ ax&aw) + eR
	bg = eR + av
	eS = bd + eC + ((bf^be)&bg ^ be) + (base.I32_rotl(bg, F) ^ base.I32_rotl(bg, G) ^ base.I32_rotl(bg, H)) + 1508970993
	aA = base.I32_rotl(az, C) ^ base.I32_rotl(az, D) ^ base.I32_rotl(az, E) + (az&(ay^ax) ^ ay&ax) + eS
	bh = eS + aw
	eT = be + eD + ((bg^bf)&bh ^ bf) + (base.I32_rotl(bh, F) ^ base.I32_rotl(bh, G) ^ base.I32_rotl(bh, H)) + -1841331548
	aB = base.I32_rotl(aA, C) ^ base.I32_rotl(aA, D) ^ base.I32_rotl(aA, E) + (aA&(az^ay) ^ az&ay) + eT
	bi = eT + ax
	eU = bf + eE + ((bh^bg)&bi ^ bg) + (base.I32_rotl(bi, F) ^ base.I32_rotl(bi, G) ^ base.I32_rotl(bi, H)) + -1424204075
	aC = base.I32_rotl(aB, C) ^ base.I32_rotl(aB, D) ^ base.I32_rotl(aB, E) + (aB&(aA^az) ^ aA&az) + eU
	bj = eU + ay
	eV = bg + eF + ((bi^bh)&bj ^ bh) + (base.I32_rotl(bj, F) ^ base.I32_rotl(bj, G) ^ base.I32_rotl(bj, H)) + -670586216
	aD = base.I32_rotl(aC, C) ^ base.I32_rotl(aC, D) ^ base.I32_rotl(aC, E) + (aC&(aB^aA) ^ aB&aA) + eV
	bk = eV + az
	eW = bh + eG + ((bj^bi)&bk ^ bi) + (base.I32_rotl(bk, F) ^ base.I32_rotl(bk, G) ^ base.I32_rotl(bk, H)) + 310598401
	aE = base.I32_rotl(aD, C) ^ base.I32_rotl(aD, D) ^ base.I32_rotl(aD, E) + (aD&(aC^aB) ^ aC&aB) + eW
	bl = eW + aA
	eX = bi + eH + ((bk^bj)&bl ^ bj) + (base.I32_rotl(bl, F) ^ base.I32_rotl(bl, G) ^ base.I32_rotl(bl, H)) + 607225278
	aF = base.I32_rotl(aE, C) ^ base.I32_rotl(aE, D) ^ base.I32_rotl(aE, E) + (aE&(aD^aC) ^ aD&aC) + eX
	bm = eX + aB
	eY = eI + bj + ((bl^bk)&bm ^ bk) + (base.I32_rotl(bm, F) ^ base.I32_rotl(bm, G) ^ base.I32_rotl(bm, H)) + 1426881987
	aG = base.I32_rotl(aF, C) ^ base.I32_rotl(aF, D) ^ base.I32_rotl(aF, E) + (aF&(aE^aD) ^ aE&aD) + eY
	bn = eY + aC
	eZ = eJ + bk + ((bm^bl)&bn ^ bl) + (base.I32_rotl(bn, F) ^ base.I32_rotl(bn, G) ^ base.I32_rotl(bn, H)) + 1925078388
	aH = base.I32_rotl(aG, C) ^ base.I32_rotl(aG, D) ^ base.I32_rotl(aG, E) + (aG&(aF^aE) ^ aF&aE) + eZ
	bo = eZ + aD
	e0 = eK + bl + ((bn^bm)&bo ^ bm) + (base.I32_rotl(bo, F) ^ base.I32_rotl(bo, G) ^ base.I32_rotl(bo, H)) + -2132889090
	bG = base.I32_rotl(aH, C) ^ base.I32_rotl(aH, D) ^ base.I32_rotl(aH, E) + (aH&(aG^aF) ^ aG&aF) + e0
	bQ = e0 + aE
	e1 = eL + bm + ((bo^bn)&bQ ^ bn) + (base.I32_rotl(bQ, F) ^ base.I32_rotl(bQ, G) ^ base.I32_rotl(bQ, H)) + -1680079193
	b4 = base.I32_rotl(bG, C) ^ base.I32_rotl(bG, D) ^ base.I32_rotl(bG, E) + (bG&(aH^aG) ^ aH&aG) + e1
	b5 = e1 + aF
	e2 = eM + bn + ((bQ^bo)&b5 ^ bo) + (base.I32_rotl(b5, F) ^ base.I32_rotl(b5, G) ^ base.I32_rotl(b5, H)) + -1046744716
	r = 31
	P = base.I32_rotl(b4, C) ^ base.I32_rotl(b4, D) ^ base.I32_rotl(b4, E) + (b4&(bG^aH) ^ bG&aH) + e2
	Y = 9588800
	bH = b4
	Z = e2 + aG
	b6 = bQ
	bR = b5
	c8 = bo
	c9 = aH
	b7 = bG
m:
	e3 = r + -15
	if 63 < u(e3) {
		goto n
	}
	da = 8
	e4 = e3 & da
	J = 2
	Q = c + e4<<(uint(J)%32)
	e5 = 9
	e6 = c + (r+-14)&e5<<(uint(J)%32)
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(e6)), 0, 4)))
	bp = 25
	aa = 14
	bq = 3
	gI = *I(p.Add(a, base.MemoryEA(m, v(u(c+(r+-6)&e5<<(uint(J)%32))), 0, 4)))
	gJ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(c+(r+-1)&aa<<(uint(J)%32))), 0, 4)))
	ab = 15
	ac = 13
	o = 10
	bS = base.I32_rotl(cH, bp) ^ base.I32_rotl(cH, aa) ^ i(u(cH)>>(uint(bq)%32)) + gI + gJ + (base.I32_rotl(cI, ab) ^ base.I32_rotl(cI, ac) ^ i(u(cI)>>(uint(o)%32)))
	*I(p.Add(a, u(Q))) = bS
	gK = *I(p.Add(a, base.MemoryEA(m, v(u(c+(r+-5)&o<<(uint(J)%32))), 0, 4)))
	db = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(c+r&ab<<(uint(J)%32))), 0, 4)))
	e7 = cH + gK + (base.I32_rotl(db, bp) ^ base.I32_rotl(db, aa) ^ i(u(db)>>(uint(bq)%32))) + (base.I32_rotl(cJ, ab) ^ base.I32_rotl(cJ, ac) ^ i(u(cJ)>>(uint(o)%32)))
	*I(p.Add(a, u(e6))) = e7
	e8 = c + (r+-13)&o<<(uint(J)%32)
	e9 = 11
	gL = *I(p.Add(a, base.MemoryEA(m, v(u(c+(r+-4)&e9<<(uint(J)%32))), 0, 4)))
	gM = *I(p.Add(a, base.MemoryEA(m, v(u(e8)), 0, 4)))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	fa = gL + (base.I32_rotl(bS, ab) ^ base.I32_rotl(bS, ac) ^ i(u(bS)>>(uint(o)%32))) + gM + (base.I32_rotl(dc, bp) ^ base.I32_rotl(dc, aa) ^ i(u(dc)>>(uint(bq)%32)))
	*I(p.Add(a, u(e8))) = fa
	fb = c + (r+-12)&e9<<(uint(J)%32)
	fc = Q + 16
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(fc)), 0, 4)))
	fd = 12
	gN = *I(p.Add(a, base.MemoryEA(m, v(u(c+(r+-3)&fd<<(uint(J)%32))), 0, 4)))
	gO = *I(p.Add(a, base.MemoryEA(m, v(u(fb)), 0, 4)))
	de = *I(p.Add(a, v(u(Q))+4))
	fe = base.I32_rotl(dd, bp) ^ base.I32_rotl(dd, aa) ^ i(u(dd)>>(uint(bq)%32)) + gN + gO + (base.I32_rotl(de, ab) ^ base.I32_rotl(de, ac) ^ i(u(de)>>(uint(o)%32)))
	*I(p.Add(a, u(fb))) = fe
	ff = c + (r+-11)&fd<<(uint(J)%32)
	fg = Q + 20
	df = *I(p.Add(a, base.MemoryEA(m, v(u(fg)), 0, 4)))
	gP = *I(p.Add(a, base.MemoryEA(m, v(u(c+(r+-2)&ac<<(uint(J)%32))), 0, 4)))
	gQ = *I(p.Add(a, base.MemoryEA(m, v(u(ff)), 0, 4)))
	dg = *I(p.Add(a, v(u(Q))+8))
	fh = base.I32_rotl(df, bp) ^ base.I32_rotl(df, aa) ^ i(u(df)>>(uint(bq)%32)) + gP + gQ + (base.I32_rotl(dg, ab) ^ base.I32_rotl(dg, ac) ^ i(u(dg)>>(uint(o)%32)))
	*I(p.Add(a, u(ff))) = fh
	fi = c + (r+-10)&ac<<(uint(J)%32)
	gR = *I(p.Add(a, base.MemoryEA(m, v(u(fi)), 0, 4)))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(Q+24)), 0, 4)))
	di = *I(p.Add(a, v(u(Q))+12))
	fj = cI + gR + (base.I32_rotl(dh, bp) ^ base.I32_rotl(dh, aa) ^ i(u(dh)>>(uint(bq)%32))) + (base.I32_rotl(di, ab) ^ base.I32_rotl(di, ac) ^ i(u(di)>>(uint(o)%32)))
	*I(p.Add(a, u(fi))) = fj
	fk = c + (r+-9)&aa<<(uint(J)%32)
	gS = *I(p.Add(a, base.MemoryEA(m, v(u(fk)), 0, 4)))
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(Q+28)), 0, 4)))
	dk = *I(p.Add(a, u(fc)))
	fl = cJ + gS + (base.I32_rotl(dj, bp) ^ base.I32_rotl(dj, aa) ^ i(u(dj)>>(uint(bq)%32))) + (base.I32_rotl(dk, ab) ^ base.I32_rotl(dk, ac) ^ i(u(dk)>>(uint(o)%32)))
	*I(p.Add(a, u(fk))) = fl
	fm = c + (r+-8)&ab<<(uint(J)%32)
	gT = *I(p.Add(a, base.MemoryEA(m, v(u(fm)), 0, 4)))
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(c+(e4^da)<<(uint(J)%32))), 0, 4)))
	dm = *I(p.Add(a, u(fg)))
	fn = gT + bS + (base.I32_rotl(dl, bp) ^ base.I32_rotl(dl, aa) ^ i(u(dl)>>(uint(bq)%32))) + (base.I32_rotl(dm, ab) ^ base.I32_rotl(dm, ac) ^ i(u(dm)>>(uint(o)%32)))
	*I(p.Add(a, u(fm))) = fn
	br = 30
	bs = 19
	bt = 26
	bu = 21
	bv = 7
	gU = *I(p.Add(a, base.MemoryEA(m, v(u(Y+64)), 0, 4)))
	fo = c8 + (base.I32_rotl(Z, bt) ^ base.I32_rotl(Z, bu) ^ base.I32_rotl(Z, bv)) + ((bR^b6)&Z ^ b6) + gU + bS
	aI = base.I32_rotl(P, br) ^ base.I32_rotl(P, bs) ^ base.I32_rotl(P, o) + (P&(bH^b7) ^ bH&b7) + fo
	gV = *I(p.Add(a, base.MemoryEA(m, v(u(Y+68)), 0, 4)))
	bw = fo + c9
	fp = gV + b6 + ((Z^bR)&bw ^ bR) + (base.I32_rotl(bw, bt) ^ base.I32_rotl(bw, bu) ^ base.I32_rotl(bw, bv)) + e7
	aJ = base.I32_rotl(aI, br) ^ base.I32_rotl(aI, bs) ^ base.I32_rotl(aI, o) + (aI&(P^bH) ^ P&bH) + fp
	gW = *I(p.Add(a, base.MemoryEA(m, v(u(Y+72)), 0, 4)))
	bx = fp + b7
	fq = gW + bR + fa + ((bw^Z)&bx ^ Z) + (base.I32_rotl(bx, bt) ^ base.I32_rotl(bx, bu) ^ base.I32_rotl(bx, bv))
	aK = base.I32_rotl(aJ, br) ^ base.I32_rotl(aJ, bs) ^ base.I32_rotl(aJ, o) + (aJ&(aI^P) ^ aI&P) + fq
	gX = *I(p.Add(a, base.MemoryEA(m, v(u(Y+76)), 0, 4)))
	by = fq + bH
	fr = gX + Z + fe + ((bx^bw)&by ^ bw) + (base.I32_rotl(by, bt) ^ base.I32_rotl(by, bu) ^ base.I32_rotl(by, bv))
	aL = base.I32_rotl(aK, br) ^ base.I32_rotl(aK, bs) ^ base.I32_rotl(aK, o) + (aK&(aJ^aI) ^ aJ&aI) + fr
	gY = *I(p.Add(a, base.MemoryEA(m, v(u(Y+80)), 0, 4)))
	bz = fr + P
	fs = gY + bw + fh + ((by^bx)&bz ^ bx) + (base.I32_rotl(bz, bt) ^ base.I32_rotl(bz, bu) ^ base.I32_rotl(bz, bv))
	aM = base.I32_rotl(aL, br) ^ base.I32_rotl(aL, bs) ^ base.I32_rotl(aL, o) + (aL&(aK^aJ) ^ aK&aJ) + fs
	gZ = *I(p.Add(a, base.MemoryEA(m, v(u(Y+84)), 0, 4)))
	bA = fs + aI
	ft = gZ + bx + fj + ((bz^by)&bA ^ by) + (base.I32_rotl(bA, bt) ^ base.I32_rotl(bA, bu) ^ base.I32_rotl(bA, bv))
	bI = base.I32_rotl(aM, br) ^ base.I32_rotl(aM, bs) ^ base.I32_rotl(aM, o) + (aM&(aL^aK) ^ aL&aK) + ft
	g0 = *I(p.Add(a, base.MemoryEA(m, v(u(Y+88)), 0, 4)))
	bT = ft + aJ
	fu = g0 + by + fl + ((bA^bz)&bT ^ bz) + (base.I32_rotl(bT, bt) ^ base.I32_rotl(bT, bu) ^ base.I32_rotl(bT, bv))
	b8 = base.I32_rotl(bI, br) ^ base.I32_rotl(bI, bs) ^ base.I32_rotl(bI, o) + (bI&(aM^aL) ^ aM&aL) + fu
	g1 = *I(p.Add(a, base.MemoryEA(m, v(u(Y+92)), 0, 4)))
	b9 = fu + aK
	fv = g1 + bz + fn + ((bT^bA)&b9 ^ bA) + (base.I32_rotl(b9, bt) ^ base.I32_rotl(b9, bu) ^ base.I32_rotl(b9, bv))
	r = r + da
	P = base.I32_rotl(b8, br) ^ base.I32_rotl(b8, bs) ^ base.I32_rotl(b8, o) + (b8&(bI^aM) ^ bI&aM) + fv
	Y = Y + 32
	bH = b8
	Z = fv + aL
	b6 = bT
	bR = b9
	c8 = bA
	c9 = aM
	b7 = bI
	goto m
d:
	if l2 == 0 {
		goto o
	}
	base.MemoryCopy(m, dp, l1, l2)
o:
	gl = *I(p.Add(a, v(u(l0))+104))
	*I(p.Add(a, v(u(l0))+104)) = gl + l2
	goto a
b:
	if 64 <= u(bO) {
		goto j
	}
	fE = ct
	ca = bO
	goto c
g:
	base.MemoryFill(m, cK, i(0), i(68))
	ct = l1 + cc
	bO = l2 - cc
	goto b
i:
	ep = cP + cM
	*I(p.Add(a, v(u(l0))+28)) = ep
	eq = bY + bU
	*I(p.Add(a, v(u(l0))+24)) = eq
	er = bL + bJ
	*I(p.Add(a, v(u(l0))+20)) = er
	es = T + R
	*I(p.Add(a, v(u(l0))+16)) = es
	et = cQ + cN
	*I(p.Add(a, v(u(l0))+12)) = et
	eu = bZ + bV
	*I(p.Add(a, v(u(l0))+8)) = eu
	ev = bD + bB
	*I(p.Add(a, v(u(l0))+4)) = ev
	ew = L + K
	*I(p.Add(a, u(l0))) = ew
	h = h + 64
	cL = cL + -1
	cM = ep
	bU = eq
	bJ = er
	R = es
	cN = et
	bV = eu
	bB = ev
	K = ew
	goto f
l:
	fE = ct + bO&-64
	ca = bO & 63
	goto c
n:
	fw = c8 + c5
	*I(p.Add(a, v(u(l0))+28)) = fw
	fx = b6 + b2
	*I(p.Add(a, v(u(l0))+24)) = fx
	fy = bR + bP
	*I(p.Add(a, v(u(l0))+20)) = fy
	fz = Z + X
	*I(p.Add(a, v(u(l0))+16)) = fz
	fA = c9 + c6
	*I(p.Add(a, v(u(l0))+12)) = fA
	fB = b7 + b3
	*I(p.Add(a, v(u(l0))+8)) = fB
	fC = bH + bF
	*I(p.Add(a, v(u(l0))+4)) = fC
	fD = P + O
	*I(p.Add(a, u(l0))) = fD
	j = j + 64
	c4 = c4 + -1
	c5 = fw
	b2 = fx
	bP = fy
	X = fz
	c6 = fA
	b3 = fB
	bF = fC
	O = fD
	goto k
}
func Fn5910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, r, c, k, l, g, n, s, t, w, x, y, z, A, C, d i
	var o, D, E, F, G, e, f i
	var q, H, K, L j
	h = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if k != 0 {
		goto c
	}
	e = h
	f = -1
a:
	*I(p.Add(a, v(u(l0))+44)) = f
	m.G0 = c + 32
	return e
c:
	l = c + 8
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = q
	g = -1
	*I(p.Add(a, v(u(l0))+48)) = k + g
	n = 127
	s = base.I32_wrap_i64(q) & n
	*B(p.Add(a, u(l))) = b(s)
	H = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = H
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	w = t & n
	*B(p.Add(a, v(u(c))+12)) = b(w)
	x = *I(p.Add(a, v(u(l0))+32))
	y = Fn5909(m, x, l2, l1, l3, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 0 {
		e = h
		f = g
		goto a
	}
	A = Fn5908(m, l0, c+16, l2, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if A == 0 {
		e = h
		f = g
		goto a
	}
	d = 0
d:
	if d == 16 {
		goto e
	}
	o = c + 16 + d
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+16+d)), 0, 1))))
	F = D ^ E
	*B(p.Add(a, u(o))) = b(F)
	d = d + 1
	goto d
b:
	return 0
e:
	K = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	L = *J(p.Add(a, v(u(c))+16))
	if base.B2i32(K|L == 0) != 0 {
		e = 1
		f = 0
		goto a
	}
	Fn3737(m, l2, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	e = 0
	f = g
	goto a
}
func Fn5925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ag, ah, ai, aj, aJ, aK, aL, aM, c, e, ak, r, f, g, h, s i
	var t, N, w, O, x, P, al, Q, R, j, q, S, aN, aO, am, aP i
	var aQ, aR, T, aS, an, aT, ao, ap, y, z, A, C, D, aq, E, ar i
	var as, at, au, l, U, k, V, aU, aV, aW, aX, aY, W, X, Y, Z i
	var aZ, av, aw, F, G, H, J, K, ax, L, ay, az, aA, aB, n, aa i
	var d, ab, a0, a1, a2, a3, a4, ac, ad, ae, o, af, a5, a6, a7, a8 i
	var a9, aC, ba, aD, bb, aE, aF, bc, bd, aG, be, bf, aH, bg, bh, aI i
	_ = bf
	if l6 != 0 {
		goto e
	}
	ag = 1911
f:
	if l6 != 0 {
		goto g
	}
	ah = 1913
h:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))))
	if ai&1 != 0 {
		goto i
	}
	aj = ah
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 4))) = aj
	aJ = ai&253 | l6<<1
	*B(p.Add(a, v(u(l0))+80)) = b(aJ)
	if l3 == 0 {
		goto k
	}
	aK = Fn6056(m, l0, l3, l4)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		aI = 0
		goto l
	}
k:
	if l1 == 0 {
		goto m
	}
	aM = *I(p.Add(a, v(u(l0))+60))
	if l2 != aM {
		goto n
	}
	c = l0 + 128
	e = l2 << 3
	ak = i(*B(p.Add(a, v(u(l0))+80)))
	if base.B2i32(ak&64 == 0)^i(u(ak&2)>>1) != 0 {
		goto o
	}
	if l1 == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	if e == 128 {
		goto c
	}
	if e == 256 {
		goto c
	}
	if e == 192 {
		goto c
	}
p:
	aH = 793
q:
	*I(p.Add(a, v(u(l0))+48)) = aH
m:
	bg = Fn5932(m, l0, l5)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aI = bg
l:
	return aI
e:
	ag = 1910
	goto f
g:
	ah = 1912
	goto h
i:
	aj = ag
	goto j
a:
	return 0
o:
	bf = Fn2638(m, l1, e, c)
	a = m.M
	aH = 794
	goto q
n:
	Fn2571(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn2573(m, 524512, 123, 85681)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aG = 0
	Fn2574(m, 57, 105, aG, aG)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	return 0
b:
	goto p
c:
	if e != 128 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = 10
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = 24
	g = 65280
	h = 8
	s = r<<(uint(f)%32) | r&g<<(uint(h)%32) | (i(u(r)>>(uint(h)%32))&g | i(u(r)>>(uint(f)%32)))
	*I(p.Add(a, u(c))) = s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	N = t<<(uint(f)%32) | t&g<<(uint(h)%32) | (i(u(t)>>(uint(h)%32))&g | i(u(t)>>(uint(f)%32)))
	*I(p.Add(a, v(u(c))+4)) = N
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	O = w<<(uint(f)%32) | w&g<<(uint(h)%32) | (i(u(w)>>(uint(h)%32))&g | i(u(w)>>(uint(f)%32)))
	*I(p.Add(a, v(u(c))+8)) = O
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	P = x<<(uint(f)%32) | x&g<<(uint(h)%32) | (i(u(x)>>(uint(h)%32))&g | i(u(x)>>(uint(f)%32)))
	*I(p.Add(a, v(u(c))+12)) = P
	if e != 128 {
		goto s
	}
	al = s
	Q = 9479440
	R = -160
t:
	j = c + R
	q = *I(p.Add(a, base.MemoryEA(m, v(u(j+172)), 0, 4)))
	S = 1020
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>14)&S)), 9475347, 1))))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>6)&S)), 9476370, 1))))
	am = 16
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(q&255<<2)), 9477393, 1))))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>22)&S)), 9478416, 1))))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	T = aN<<24 ^ al ^ aO<<(uint(am)%32) ^ aP<<8 ^ aQ ^ aR
	*I(p.Add(a, base.MemoryEA(m, v(u(j+176)), 0, 4))) = T
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(j+164)), 0, 4)))
	an = aS ^ T
	*I(p.Add(a, base.MemoryEA(m, v(u(j+180)), 0, 4))) = an
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(j+168)), 0, 4)))
	ao = aT ^ an
	*I(p.Add(a, base.MemoryEA(m, v(u(j+184)), 0, 4))) = ao
	*I(p.Add(a, base.MemoryEA(m, v(u(j+188)), 0, 4))) = ao ^ q
	ap = R + am
	if ap != 0 {
		al = T
		Q = Q + 4
		R = ap
		goto t
	}
u:
	goto b
r:
	if e == 192 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = 12
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = 14
	goto d
s:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	z = 24
	A = 65280
	C = 8
	*I(p.Add(a, v(u(c))+16)) = y<<(uint(z)%32) | y&A<<(uint(C)%32) | (i(u(y)>>(uint(C)%32))&A | i(u(y)>>(uint(z)%32)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	aq = D<<(uint(z)%32) | D&A<<(uint(C)%32) | (i(u(D)>>(uint(C)%32))&A | i(u(D)>>(uint(z)%32)))
	*I(p.Add(a, v(u(c))+20)) = aq
	if e != 192 {
		goto v
	}
	E = -168
	ar = s
	as = P
	at = N
	au = O
	l = aq
	U = 9479440
w:
	k = c + E
	V = 1020
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>14)&V)), 9475347, 1))))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>6)&V)), 9476370, 1))))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l&255<<2)), 9477393, 1))))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>22)&V)), 9478416, 1))))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	W = aU<<24 ^ ar ^ aV<<16 ^ aW<<8 ^ aX ^ aY
	*I(p.Add(a, base.MemoryEA(m, v(u(k+192)), 0, 4))) = W
	X = at ^ W
	*I(p.Add(a, base.MemoryEA(m, v(u(k+196)), 0, 4))) = X
	Y = au ^ X
	*I(p.Add(a, base.MemoryEA(m, v(u(k+200)), 0, 4))) = Y
	Z = as ^ Y
	*I(p.Add(a, base.MemoryEA(m, v(u(k+204)), 0, 4))) = Z
	if E == 0 {
		goto u
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(k+184)), 0, 4)))
	av = aZ ^ Z
	*I(p.Add(a, base.MemoryEA(m, v(u(k+208)), 0, 4))) = av
	aw = av ^ l
	*I(p.Add(a, base.MemoryEA(m, v(u(k+212)), 0, 4))) = aw
	E = E + 24
	ar = W
	as = Z
	at = X
	au = Y
	l = aw
	U = U + 4
	goto w
v:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	G = 24
	H = 65280
	J = 8
	*I(p.Add(a, v(u(c))+24)) = F<<(uint(G)%32) | F&H<<(uint(J)%32) | (i(u(F)>>(uint(J)%32))&H | i(u(F)>>(uint(G)%32)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	ax = K<<(uint(G)%32) | K&H<<(uint(J)%32) | (i(u(K)>>(uint(J)%32))&H | i(u(K)>>(uint(G)%32)))
	*I(p.Add(a, v(u(c))+28)) = ax
	if e != 256 {
		goto b
	}
	L = -192
	ay = s
	az = P
	aA = N
	aB = O
	n = ax
	aa = 9479440
x:
	d = c + L
	ab = 1020
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>14)&ab)), 9475347, 1))))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>6)&ab)), 9476370, 1))))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n&255<<2)), 9477393, 1))))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>22)&ab)), 9478416, 1))))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ac = a0<<24 ^ ay ^ a1<<16 ^ a2<<8 ^ a3 ^ a4
	*I(p.Add(a, base.MemoryEA(m, v(u(d+224)), 0, 4))) = ac
	ad = aA ^ ac
	*I(p.Add(a, base.MemoryEA(m, v(u(d+228)), 0, 4))) = ad
	ae = aB ^ ad
	*I(p.Add(a, base.MemoryEA(m, v(u(d+232)), 0, 4))) = ae
	o = az ^ ae
	*I(p.Add(a, base.MemoryEA(m, v(u(d+236)), 0, 4))) = o
	if L == 0 {
		goto b
	}
	af = 1020
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>22)&af)), 9475347, 1))))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(d+208)), 0, 4)))
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>14)&af)), 9476370, 1))))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>6)&af)), 9477393, 1))))
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o&255<<2)), 9478416, 1))))
	aC = a5<<24 ^ a6 ^ a7<<16 ^ a8<<8 ^ a9
	*I(p.Add(a, base.MemoryEA(m, v(u(d+240)), 0, 4))) = aC
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(d+212)), 0, 4)))
	aD = ba ^ aC
	*I(p.Add(a, base.MemoryEA(m, v(u(d+244)), 0, 4))) = aD
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(d+216)), 0, 4)))
	aE = bb ^ aD
	*I(p.Add(a, base.MemoryEA(m, v(u(d+248)), 0, 4))) = aE
	aF = aE ^ n
	*I(p.Add(a, base.MemoryEA(m, v(u(d+252)), 0, 4))) = aF
	L = L + 32
	ay = ac
	az = o
	aA = ad
	aB = ae
	n = aF
	aa = aa + 4
	goto x
}
func Fn6055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, g, h, j, k, l, n, o, e, q, r, s, t, f, w, x i
	var y, z, A, C, D, E, F, d i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))) = c
	g = i(*B(p.Add(a, v(u(l0))+80)))
	h = g&237 | l6<<1
	*B(p.Add(a, v(u(l0))+80)) = b(h)
	if l3 == 0 {
		goto f
	}
	j = *I(p.Add(a, v(u(l0))+56))
	if j == 1 {
		goto a
	}
	k = Fn6056(m, l0, l3, l4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		goto a
	}
	d = c
c:
	return d
a:
	if l1 == 0 {
		goto d
	}
	q = i(*B(p.Add(a, v(u(l0))+80)))
	if q&32 != 0 {
		goto g
	}
	r = *I(p.Add(a, v(u(l0))+60))
	if l2 == r {
		goto e
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn2573(m, 525066, 218, 313040)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	f = 0
	Fn2574(m, 57, 105, f, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	return 0
f:
	n = i(*B(p.Add(a, v(u(l0))+80)))
	if n&4 == 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+56))
	if 2 < u(o+-2) {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+64))
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+32, l0, e)
	goto a
b:
	return 0
d:
	E = Fn6050(m, l0, l5)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	d = E
	goto c
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		d = c
		goto c
	}
	C = i(*B(p.Add(a, v(u(l0))+80)))
	D = C | 8
	*B(p.Add(a, v(u(l0))+80)) = b(D)
	goto d
g:
	*I(p.Add(a, v(u(l0))+60)) = l2
	goto e
}
func Fn7158(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, d, e, n, f, o, q, r, s, t, w, x, y, z, g, A i
	var h, C, D, j, k, E, c i
	l = m.G0
	d = l - 16
	m.G0 = d
	e = 1
	if l1 == 0 {
		c = e
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if n == 0 {
		c = e
		goto a
	}
	f = Fn3819(m, l1, 28007)
	a = m.M
	if f == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + 9
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if o != q {
		goto c
	}
	r = Fn3858(m, f, d+12, 57, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(l0))+68))
	w = *I(p.Add(a, v(u(l0))+72))
	Fn3742(m, t, w, 522553, 451)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+68)) = 0
	y = i(*B(p.Add(a, v(u(l0))+8)))
	z = y | 1
	*B(p.Add(a, v(u(l0))+8)) = b(z)
d:
	g = Fn3819(m, l1, 155499)
	a = m.M
	if g == 0 {
		c = e
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if A != 4 {
		c = 0
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn3734(m, C, 522553, 425)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	j = 0
	*I(p.Add(a, v(u(l0))+4)) = j
	if h == j {
		c = 1
		goto a
	}
	k = Fn3747(m, h, 522553, 428)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = k
	c = base.B2i32(k != 0)
a:
	m.G0 = d + 16
	return c
c:
	c = 0
	goto a
b:
	return 0
}
func Fn7229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, b, n, o, q, d, r, s, t, w, x, e, y, z, f i
	var g, A, C, D, E, F, h, G, H, k i
	var K j
	c = 0
	if l0 == c {
		k = c
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn7208(m, l, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 522500, 482, 295932)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 57, 524345, d, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
b:
	return k
d:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if s&3 == 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if t != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 522500, 491, 295932)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 57, 158, e, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn7209(m, b)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return 0
	}
a:
	return 0
c:
	k = b
	goto b
e:
	f = 16
	g = l0 + f
	A = Fn5709(m, b+f, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		goto f
	}
	Fn7209(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn2573(m, 522500, 504, 295932)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 57, 786691, h, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return 0
f:
	Fn5708(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = K
	*J(p.Add(a, v(u(l0))+8)) = 0
	goto c
}
func Fn7337(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, j, k, d, l, n, o, q, r, s, e, t, w, x i
	var y, z, A, B, f, C, c i
	g = m.G0
	b = g - 48
	m.G0 = b
	base.MemoryFill(m, b, i(0), i(40))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if h != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 528414, 91, 329340)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 57, 199, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = d
b:
	m.G0 = b + 48
	return c
c:
	n = *I(p.Add(a, v(u(l0))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(b))+8)) = l1
	*I(p.Add(a, v(u(b))+4)) = 2
	*I(p.Add(a, u(b))) = 329564
	o = Fn7338(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 528414, 97, 329340)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 57, 201, e, e)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		c = e
		goto b
	}
a:
	return 0
d:
	w = *I(p.Add(a, v(u(l0))+40))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, n, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn7339(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if x != 0 {
		c = 1
		goto b
	}
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 528414, 103, 329340)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 57, 199, f, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = f
	goto b
}
func Fn7876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, q, g, h, c, d, e, f, r, s, j, t, w, k, x i
	var y, l, z, A, C, n, D, E, F i
	o = m.G0
	b = o - 16
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = q
	g = i(*S(p.Add(a, v(u(l0))+80)))
	if g < 0 {
		goto c
	}
	h = l0 + 32
	c = l1
	d = l2
	e = l3
	f = l3 << 3
d:
	if u(e) < 268435456 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	s = i(*B(p.Add(a, v(u(l0))+80)))
	j = 1
	t = *I(p.Add(a, v(u(l0))+48))
	Fn4071(m, d, c, -2147483648, r, h, b+12, i(u(s)>>(uint(j)%32))&j, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	k = 268435456
	c = c + k
	d = d + k
	e = e + -268435456
	f = f + -2147483648
	goto d
a:
	F = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(l0))+108)) = F
	m.G0 = b + 16
	return 1
c:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	n = 1
	D = *I(p.Add(a, v(u(l0))+48))
	Fn4071(m, l2, l1, l3, C, l0+32, b+12, i(u(g)>>(uint(n)%32))&n, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
e:
	if e == 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	y = i(*B(p.Add(a, v(u(l0))+80)))
	l = 1
	z = *I(p.Add(a, v(u(l0))+48))
	Fn4071(m, d, c, f, x, h, b+12, i(u(y)>>(uint(l)%32))&l, z)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto a
	}
b:
	return 0
}
func Fn7949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, q, c, r, f, s, e, g, j, k, l, n, h, t, w i
	var x, y, z i
	_ = q
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	q = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	c = d
d:
	if u(c) < u(l1) {
		goto e
	}
	r = *I(p.Add(a, v(u(l0))+8))
	if d < 0 {
		goto f
	}
	f = 10
g:
	if u(f-c) < u(l3) {
		goto h
	}
	if l3 == 0 {
		goto a
	}
	s = *I(p.Add(a, u(l0)))
	if d < 0 {
		goto i
	}
	e = l0
j:
	if c == l1 {
		n = l2
		goto k
	}
	g = e + l1
	j = c - l1
	if j == 0 {
		goto l
	}
	base.MemoryCopy(m, g+l3, g, j)
l:
	if u(l2) < u(e+c) {
		goto m
	}
	k = 0
n:
	if u(g) <= u(l2) {
		goto o
	}
	l = 0
p:
	n = l2 + l
k:
	if l3 == 0 {
		goto q
	}
	base.MemoryCopy(m, e+l1, n, l3)
q:
	h = c + l3
	t = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < t {
		goto r
	}
	*I(p.Add(a, v(u(l0))+4)) = h
s:
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+h)), 0, 1))) = b(x)
	return l0
e:
	Fn15192(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = o
	goto d
a:
	return l0
h:
	Fn7944(m, l0, f, c+l3-f, c, l1, 0, l3, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
f:
	f = r&2147483647 + -1
	goto g
i:
	e = s
	goto j
m:
	k = l3
	goto n
o:
	l = k
	goto p
r:
	w = h & 127
	*B(p.Add(a, v(u(l0))+11)) = b(w)
	goto s
b:
	return 0
}
func Fn8318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, e, j, s, c, t, w, x, y, z, f, A, l, n, o, g i
	var d, q, C, D, r, E i
	_, _ = x, D
	h = l4
	e = l5
	j = 0
	s = m.G0
	c = s - 128
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(j)
	*B(p.Add(a, v(u(c))+10)) = b(e)
	*B(p.Add(a, v(u(c))+9)) = b(h)
	t = 37
	*B(p.Add(a, v(u(c))+8)) = b(t)
	if e == j {
		goto c
	}
	*B(p.Add(a, v(u(c))+10)) = b(h)
	*B(p.Add(a, v(u(c))+9)) = b(e)
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = Fn9586(m, c+16, 100, c+8, l3, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	*I(p.Add(a, v(u(c))+4)) = c + 16
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = *I(p.Add(a, u(l0)))
	A = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17643488, 4)))
	if f == A {
		goto d
	}
	if f == -1 {
		goto e
	}
	n = f
f:
	*I(p.Add(a, k[0])) = n
d:
	o = -1
	if l != 0 {
		goto g
	}
	g = o
h:
	if g == 17643464 {
		goto i
	}
	d = g
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = d
	q = Fn9297(m, l1, c+4, (z-l1)>>2, c+8)
	a = m.M
	if d == 0 {
		goto b
	}
	C = 0
	D = *I(p.Add(a, k[0]))
	if d == C {
		goto b
	}
	if d == -1 {
		goto k
	}
	r = d
l:
	*I(p.Add(a, k[0])) = r
b:
	if q != -1 {
		goto m
	}
	Fn7942(m, 464845)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	n = 17643464
	goto f
g:
	g = l
	goto h
i:
	d = o
	goto j
k:
	r = 17643464
	goto l
m:
	*I(p.Add(a, u(l2))) = l1 + q<<2
	m.G0 = c + 128
	return
}
func Fn8842(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, g, h, c, d, k, l, e, f, n, o, q, r, s, t i
	var y i
	var w j
	x = m.G0
	b = x - 16
	m.G0 = b
	g = 13
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	switch h {
	default:
	case 1, 2:
		goto e
	case 3:
		c = g
		d = 304063
		goto a
	case 4:
		goto f
	case 5:
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 9
	*I(p.Add(a, u(l0))) = 209448
b:
	m.G0 = b + 16
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 9359917
	*I(p.Add(a, v(u(b))+4)) = 1726
	*I(p.Add(a, u(b))) = 340370
	Fn8984(m, 196563, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	w = *J(p.Add(a, u(l0)))
	if v(w) < 25769803776 {
		goto c
	}
	l = base.I32_wrap_i64(w)
	e = l
	f = 545265
	n = 6
i:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if o != q {
		goto j
	}
	r = 1
	s = n + -1
	if s != 0 {
		e = e + r
		f = f + r
		n = s
		goto i
	}
	t = 0
k:
	if t != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = l + 6
	goto b
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 12
	*I(p.Add(a, u(l0))) = 348934
	if u(h) < 2 {
		goto b
	}
	k = 6
	goto d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	*I(p.Add(a, u(l0))) = d
	k = c + -6
	goto d
g:
	c = 14
	d = 304034
	goto a
f:
	c = g
	d = 304049
	goto a
j:
	t = o - q
	goto k
h:
	return
}
func Fn9043(m *base.Module) {
	a := m.M
	var f, n, d, b, e, g, o, h, q, r, s, c, t, k, w, x i
	var y, z, l, A, C i
	var D, E j
	_ = w
	f = m.G0
	n = m.G1
	d = n + 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b == 0 {
		goto a
	}
	D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	if D&-256 != 4849336966747728640 {
		goto d
	}
	e = *I(p.Add(a, v(u(b))+20))
	if -1 < e {
		goto e
	}
	g = e + 1
	*I(p.Add(a, v(u(b))+20)) = g
	if g != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(b))+16))
	l = o
f:
	*I(p.Add(a, u(d))) = l
a:
	return
c:
	Fn9023(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto g
	}
	goto a
d:
	Fn9028(m, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	l = 0
	goto f
e:
	h = e + -1
	*I(p.Add(a, v(u(b))+20)) = h
	if h != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, u(d))) = q
	E = j(*B(p.Add(a, v(u(b))+48)))
	if E != 1 {
		c = b
		goto h
	}
	r = *I(p.Add(a, v(u(b))+44))
	Fn9023(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = r + -80
h:
	t = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(44), 4))), base.Ui32(i(-1))))
	if t != 1 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if k == 0 {
		goto c
	}
	w = m.T0[k].(func(*base.Module, i) i)(m, c+80)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto i
	}
	goto c
b:
	return
i:
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9702(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, n, o, q, b, r, c, s, d, t, w, x, y, z, A i
	var B, C, D, E, F, f, g, G, h, e, j i
	k = m.G0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if l == n {
		goto b
	}
	Fn29036(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))) = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	Fn9018(m, b, r-b)
	a = m.M
d:
	c = *I(p.Add(a, v(u(l0))+92))
	if c == 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+96)) = c
	s = *I(p.Add(a, v(u(l0))+100))
	Fn9018(m, c, s-c)
	a = m.M
e:
	d = *I(p.Add(a, v(u(l0))+72))
	if d == 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+76)) = d
	t = *I(p.Add(a, v(u(l0))+80))
	Fn9018(m, d, t-d)
	a = m.M
f:
	w = i(*S(p.Add(a, v(u(l0))+67)))
	if -1 < w {
		goto g
	}
	x = *I(p.Add(a, v(u(l0))+56))
	y = *I(p.Add(a, v(u(l0))+64))
	Fn9018(m, x, y&2147483647)
	a = m.M
g:
	z = i(*S(p.Add(a, v(u(l0))+35)))
	if -1 < z {
		goto h
	}
	A = *I(p.Add(a, v(u(l0))+24))
	B = *I(p.Add(a, v(u(l0))+32))
	Fn9018(m, A, B&2147483647)
	a = m.M
h:
	C = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < C {
		goto i
	}
	D = *I(p.Add(a, v(u(l0))+12))
	E = *I(p.Add(a, v(u(l0))+20))
	Fn9018(m, D, E&2147483647)
	a = m.M
i:
	F = *I(p.Add(a, v(u(l0))+8))
	if F == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
	f = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	G = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = g
	if f == l0 {
		goto a
	}
	e = f
j:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn9779(m, e+8)
	a = m.M
	Fn9018(m, e, 32)
	a = m.M
	if j != l0 {
		e = j
		goto j
	}
a:
	return l0
c:
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	return 0
}
func Fn10169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, e, N, n, o, O, P, Q, R, S, g, T, V, q, W, X i
	var r, Y, Z, s, aa, t, ab, ac, ad, ae, h, af, w, x, y, z i
	var k, c, d, l, ag, A, C, ah, D, E, F, f i
	var G, H, ai, K j
	L = m.G0
	e = L - 16
	m.G0 = e
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4)))
	switch N + -1 {
	case 0:
		goto d
	default:
		f = l2
	case 3:
		goto e
	}
a:
	m.G0 = e + 16
	return f
c:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 208, 4)))
	q = m.T0[V].(func(*base.Module, i) i)(m, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *I(p.Add(a, v(u(l0))+116))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 208, 4)))
	s = m.T0[Z].(func(*base.Module, i) i)(m, r)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+116))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 104, 1))))
	ad = *I(p.Add(a, u(t)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 104, 1))))
	h = Fn9693(m, 160, l1, 9685386)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if h == 0 {
		goto f
	}
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = G
	if u(s) < u(q) {
		goto g
	}
	w = s
h:
	x = 255
	y = ae & x
	z = ac & x
	if u(z) < u(y) {
		goto i
	}
	k = z
j:
	H = 0
	c = Fn12992(m, h, e)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = H
	d = 1
	*I(p.Add(a, v(u(c))+136)) = d
	*B(p.Add(a, v(u(c))+132)) = b(d)
	*I(p.Add(a, v(u(c))+128)) = d
	l = 0
	*I(p.Add(a, v(u(c))+112)) = l
	*I(p.Add(a, v(u(c))+120)) = l2
	ag = 246
	*B(p.Add(a, v(u(c))+98)) = b(ag)
	*I(p.Add(a, u(c))) = 9915048
	*B(p.Add(a, v(u(c))+104)) = b(k)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = H
	A = 255
	C = w & A
	ah = i(*B(p.Add(a, v(u(c))+107)))
	D = C + base.B2i32(k&A != l) + base.B2i32(C != l)&(ah^d)
	if u(d) < u(D) {
		goto k
	}
	E = d
l:
	ai = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	K = base.I64_extend_i32_u(E) * ai
	if base.I32_wrap_i64(j(v(K)>>32)) != 0 {
		goto m
	}
	F = base.I32_wrap_i64(K)
n:
	*I(p.Add(a, v(u(c))+80)) = F
f:
	f = h
	goto a
e:
	R = *I(p.Add(a, v(u(l0))+116))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	g = S
	goto c
d:
	n = *I(p.Add(a, v(u(l0))+116))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 104, 1))))
	if 30 < u(O) {
		f = l2
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 104, 1))))
	if u(Q) <= 30 {
		g = o
		goto c
	}
	f = l2
	goto a
b:
	return 0
g:
	w = q
	goto h
i:
	k = y
	goto j
k:
	E = D
	goto l
m:
	F = -1
	goto n
}
func Fn10661(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var Q, c, R, S, y, T, n, U, f, z, k, A, V, o, C, q i
	var W, X, D, E, Y, r, d, Z, s, t, aa, F, w, l, ab, G i
	var ac, J, g i
	var e, K, L, N, x, O, P j
	Q = m.G0
	c = Q - 32
	m.G0 = c
	if -1 < l1 {
		goto b
	}
	if l2 != 0 {
		goto b
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if R&1 == 0 {
		goto b
	}
	Fn10658(m, l0, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	g = 3
a:
	m.G0 = c + 32
	return g
b:
	if l2 != 0 {
		goto e
	}
	y = -10
f:
	T = m.G0
	n = T - 16
	m.G0 = n
	if -1 < l1 {
		e = l1
		f = c
		goto c
	}
	if -1 < y {
		e = l1
		f = c
		goto c
	}
	U = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(U)
	e = 0 - l1
	f = c + 1
c:
	z = Fn65655(m, n+15, e)
	a = m.M
	k = f + z
	if z&1 != 0 {
		goto g
	}
	o = k
	N = e
h:
	if u(o) <= u(f) {
		goto i
	}
	C = o
	x = N
j:
	q = C + -2
	O = 100
	P = base.I64_div_u_s(x, O)
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(x-P*O)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))) = h(W)
	if u(f) < u(q) {
		C = q
		x = P
		goto j
	}
i:
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(X)
	m.G0 = n + 16
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 145, 1))))
	if D != 0 {
		goto k
	}
	E = 0
l:
	Y = *I(p.Add(a, v(u(l0))+96))
	r = E + Y
	d = k - c
	if u(d) <= u(r) {
		goto m
	}
	Fn10658(m, l0, base.B2i32(l1 < 0)&(l2^1))
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		g = 3
		goto a
	}
d:
	return 0
e:
	y = 10
	goto f
g:
	A = k + -1
	K = 10
	L = base.I64_div_u_s(e, K)
	V = base.I32_wrap_i64(e-L*K) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(V)
	o = A
	N = L
	goto h
m:
	s = *I(p.Add(a, v(u(l0))+4))
	if r == d {
		w = s
		goto n
	}
	t = r - d
	if t == 0 {
		goto o
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 146, 1))))
	if aa != 0 {
		goto p
	}
	F = 32
q:
	base.MemoryFill(m, s, F, t)
o:
	w = s + t
n:
	if d == 0 {
		goto r
	}
	base.MemoryCopy(m, w, c, d)
r:
	l = 0
	ab = i(*B(p.Add(a, v(u(l0))+145)))
	if ab == l {
		g = l
		goto a
	}
	G = w + d
	ac = 46
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(ac)
	J = i(*B(p.Add(a, v(u(l0))+145)))
	if J == 0 {
		g = l
		goto a
	}
	base.MemoryFill(m, G+1, i(48), J)
	g = l
	goto a
k:
	E = D ^ -1
	goto l
p:
	F = 48
	goto q
}
func Fn10800(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, c, k, l, n, o, q, r, s, d, t, w, x, b, e i
	var f, y, z, A, g i
	_ = w
	h = m.G1
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h+384)), 0, 4)))
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 408, 4)))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, l0, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn65691(m, l1, j&255, l2, i(u(n&4)>>2))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn27277(m, c, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	if q == 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 136, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if b&16 == 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	return g
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 392, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = z
	goto b
d:
	e = 2
	if b&e != 0 {
		return 3
	}
	if b&1 != 0 {
		g = e
		goto b
	}
	if b&40 != 0 {
		goto e
	}
	f = 0
f:
	return f
e:
	f = 7
	goto f
}
func Fn11008(m *base.Module, l0 int32) {
	a := m.M
	var d, l, c, n, e, o, q, r, s, t, f, w, x, y, z, A i
	var g, C, D, E, h, F, G, k, H i
	var K j
	_, _, _ = q, s, x
	d = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(d)
	*I(p.Add(a, v(u(c))+24)) = d
	*I(p.Add(a, v(u(c))+20)) = 15060140
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = Fn9478(m, e)
	a = m.M
	q = Fn28764(m, c+12, e, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9813(m, c+12, 46)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	w = Fn9478(m, f)
	a = m.M
	x = Fn28764(m, c+12, f, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn11009(m, c+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = z
	g = 0
	*I(p.Add(a, v(u(c))+4)) = g
	*I(p.Add(a, u(c))) = 770359
	Fn52178(m, 3140, g, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	G = i(*B(p.Add(a, v(u(c))+28)))
	if G != 1 {
		goto b
	}
	k = 0
	*I(p.Add(a, v(u(c))+24)) = k
	*B(p.Add(a, v(u(c))+28)) = b(k)
	H = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, H)
	a = m.M
b:
	m.G0 = c + 32
	return
a:
	D = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if E != 1 {
		goto c
	}
	h = 0
	*I(p.Add(a, v(u(c))+24)) = h
	*B(p.Add(a, v(u(c))+28)) = b(h)
	F = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, F)
	a = m.M
c:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	return
}
func Fn11051(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, c, d, y, h, z, l, A, C, n, D, o, f, q, r, E i
	var F, G, K, L, k, s, N, O, P, Q, R, S, T i
	var V, W, X, Y, Z, aa, t, e, ab, ac, g, w j
	_, _ = G, S
	x = m.G0
	c = x - 32
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	switch y + -1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	default:
		t = 0
	case 7:
		goto h
	}
i:
	e = t
a:
	h = l0 + 164
	if h == l1 {
		goto j
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if z != 1 {
		goto k
	}
	l = 0
	*I(p.Add(a, v(u(l1))+12)) = l
	*B(p.Add(a, v(u(l1))+16)) = b(l)
	A = *I(p.Add(a, u(l1)))
	Fn9058(m, A)
	a = m.M
	*J(p.Add(a, u(l1))) = 0
k:
	C = 0
	*B(p.Add(a, v(u(l1))+16)) = b(C)
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, u(l1))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, v(u(l1))+8)) = ac
j:
	if e == 0 {
		goto b
	}
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = n
	D = *I(p.Add(a, v(u(l0))+144))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = D
	g = e
	o = -1
	f = n
l:
	q = o + 1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if u(E) <= u(q) {
		goto b
	}
	if g&1 == 0 {
		goto m
	}
	F = *I(p.Add(a, v(u(l1))+4))
	if F == 0 {
		k = r
		goto n
	}
	G = Fn28767(m, l1, 9768988, 1, 15078284)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	L = *I(p.Add(a, v(u(l0))+160))
	k = L
n:
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(s)
	*I(p.Add(a, v(u(c))+24)) = s
	N = *I(p.Add(a, v(u(l0))+144))
	*I(p.Add(a, v(u(c))+20)) = N
	O = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+f)), 0, 4)))
	*I(p.Add(a, v(u(c))+16)) = P
	Q = *I(p.Add(a, v(u(k))+8))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+f)), 0, 4)))
	*I(p.Add(a, v(u(c))+12)) = R
	S = Fn28763(m, l1, c+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
m:
	w = 1
	if v(w) < v(g) {
		g = j(v(g) >> (uint(w) % 64))
		o = q
		f = f + 4
		goto l
	}
b:
	m.G0 = c + 32
	return l1
h:
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	t = aa
	goto i
g:
	Z = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))))
	e = Z
	goto a
f:
	X = j(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	Y = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	e = X | Y<<16
	goto a
e:
	W = j(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	e = W
	goto a
d:
	V = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	e = V
	goto a
c:
	return 0
}
func Fn11604(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, c, k, f, l, n, o, q, g, r, s, t, w, d, x i
	var y, z, A, C i
	var D j
	_ = A
	e = 0
	h = m.G0
	c = h - 96
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 1))) = b(e)
	*I(p.Add(a, v(u(c))+84)) = e
	*J(p.Add(a, v(u(c))+40)) = 0
	*B(p.Add(a, v(u(c))+48)) = b(e)
	*I(p.Add(a, v(u(c))+32)) = -2
	k = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k+384)), 0, 4)))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 4528, 8)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	if l == 0 {
		goto b
	}
	n = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6326, 1))) = b(n)
b:
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 732, 4)))
	g = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	m.T0[t].(func(*base.Module, i, i, j))(m, g, c, D)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	*I(p.Add(a, v(u(c))+20)) = d
	*I(p.Add(a, v(u(c))+32)) = d
	*J(p.Add(a, v(u(c))+12)) = 0
	*B(p.Add(a, v(u(c))+88)) = b(d)
	x = *I(p.Add(a, u(c)))
	y = *I(p.Add(a, v(u(c))+4))
	z = *I(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+40)) = base.I64_extend_i32_u((x*13+y)<<5|z) << 41
	A = Fn65686(m, c, c+48, d)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		base.MemoryCopy(m, l1, c, i(40))
		m.G0 = c + 96
		return 0
	}
a:
	return 0
}
func Fn12107(m *base.Module, l0 int32) int64 {
	a := m.M
	var o, h, q, r, s, t, k, l, e, w, n, x, f, y, z, A i
	var c, d, g j
	_ = y
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 132, 4)))
	c = m.T0[r].(func(*base.Module, i) j)(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+116))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	if l != 0 {
		g = 0
		goto d
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 107, 1))))
	if v(c) < 9223372036854775809 {
		goto e
	}
	if e&1 == 0 {
		goto e
	}
	w = i(*B(p.Add(a, v(u(l0))+107)))
	if w != 0 {
		goto g
	}
	n = 774777
h:
	Fn13471(m, l0, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	g = 0
d:
	return g
a:
	return 0
e:
	d = j(-9223372036854775807 - 1)
	f = i(*B(p.Add(a, v(u(l0))+107)))
	y = base.B2i32(c != d)
	if c != d {
		goto c
	}
	if e&1 != 0 {
		goto c
	}
	if f&1 != 0 {
		goto c
	}
	Fn13471(m, l0, 774777)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	n = 984066
	goto h
c:
	if c != d {
		goto f
	}
	if e&1 == 0 {
		goto f
	}
	if f&1 == 0 {
		g = d
		goto d
	}
f:
	if c < 1 {
		goto i
	}
	if f&1 != 0 {
		goto j
	}
i:
	return 0 - c
j:
	Fn13471(m, l0, 984066)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12345(m *base.Module, l0 int32) float64 {
	a := m.M
	var c, s, j, k, t, g, l, w, x, y, n, z, A, e, C, D i
	var o, q, E, F, G, H, J, K, L, N i
	var O, P, Q f
	var r, h d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	if c == 0 {
		return d(-1)
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 100, 4)))
	k = *I(p.Add(a, v(u(l0))+164))
	if k == -1 {
		goto c
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1690, 1))))
	if t != 0 {
		return d(0)
	}
c:
	g = l0
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 196, 4)))
	if l != 0 {
		g = l
		goto d
	}
	w = i(*B(p.Add(a, v(u(g))+172)))
	if w == 1 {
		x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
		O = m.T0[y].(func(*base.Module, i) f)(m, c)
		a = m.M
		return base.F64_promote_f32(O)
	}
	if k != -1 {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 144, 4)))
	e = m.T0[A].(func(*base.Module, i, i) i)(m, n, l0+204)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = base.B2i32(e == 0)
	*B(p.Add(a, v(u(l0))+106)) = b(D)
	r = d(0)
	if e == 0 {
		h = r
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if o == 0 {
		h = r
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+188))
	E = *I(p.Add(a, u(e)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	P = m.T0[G].(func(*base.Module, i, i, i) f)(m, q, E, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	return base.F64_promote_f32(P)
a:
	return h
e:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 56, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	Q = m.T0[L].(func(*base.Module, i, i, i) f)(m, c, J, 0)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		h = base.F64_promote_f32(Q)
		goto a
	}
b:
	return d(0)
}
func Fn12370(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, q, c, r, s, t, g, w, x, h, y, d, z, k, l, A i
	var C, D, E, F, G, H, J, n, K, e, L, o, N i
	var O j
	_, _ = D, F
	f = 0
	q = m.G0
	c = q - 112
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(f)
	*I(p.Add(a, v(u(c))+24)) = 80
	*I(p.Add(a, v(u(c))+16)) = f
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = r
	*I(p.Add(a, v(u(c))+12)) = c + 29
	s = Fn12363(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto d
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(g)
	if g != 0 {
		goto b
	}
	w = *I(p.Add(a, v(u(l0))+44))
	x = i(*B(p.Add(a, v(u(l0))+40)))
	if x != 1 {
		goto e
	}
	h = 0
	*I(p.Add(a, v(u(l0))+36)) = h
	*B(p.Add(a, v(u(l0))+40)) = b(h)
	y = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, y)
	a = m.M
e:
	d = 0
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+28)) = d
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = w
	e = l0 + 24
c:
	L = i(*B(p.Add(a, v(u(c))+28)))
	if L != 1 {
		goto f
	}
	o = 0
	*I(p.Add(a, v(u(c))+24)) = o
	*B(p.Add(a, v(u(c))+28)) = b(o)
	N = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, N)
	a = m.M
f:
	m.G0 = c + 112
	return e
b:
	e = 0
	goto c
a:
	H = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if J != 1 {
		goto g
	}
	n = 0
	*I(p.Add(a, v(u(c))+24)) = n
	*B(p.Add(a, v(u(c))+28)) = b(n)
	K = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, K)
	a = m.M
g:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	return 0
d:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if z != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	l = c + 12
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 76, 4)))
	D = m.T0[C].(func(*base.Module, i, i, i) i)(m, k, l, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn28758(m, l1, c+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = l1
	goto c
}
func Fn13002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, s, t, c, w, x, y, z, A, B, C, D, E, F, G i
	var H, j, J, K, e, f, d, l, g, L, n, N, o, q, O, h i
	r = m.G0
	b = r - 528
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 144, 4)))
	c = m.T0[t].(func(*base.Module, i, i) i)(m, l0, l0+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	h = 0
b:
	m.G0 = b + 528
	return h
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	A = Fn28815(m, 22, x, y, z, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		h = l1
		goto b
	}
	C = *I(p.Add(a, u(c)))
	D = *I(p.Add(a, v(u(c))+4))
	E = *I(p.Add(a, v(u(c))+8))
	F = Fn25226(m, b+12, 512, C, D, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 524, 4))) = F
	H = m.G1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(H+384)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 1756, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 52, 4)))
	e = 1292
	f = 0
	d = -40
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[1]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[2]))), 0, 4)))
	if e < g {
		goto c
	}
	if l+g <= e {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	n = 2
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+(e-g)<<(uint(n)%32)+f<<(uint(n)%32))), 0, 4)))
	q = N
g:
	*I(p.Add(a, u(b))) = 882979
	*I(p.Add(a, v(u(b))+4)) = b + 12
	Fn25222(m, j, 1, 1292, q, b)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		h = l1
		goto b
	}
a:
	return 0
d:
	q = 433701
	goto g
c:
	o = d + 4
	if o != 0 {
		f = l + f
		d = o
		goto f
	}
	goto d
	goto d
}
func Fn13043(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, d, E, o, F, G, K, L, N, q, g, O, P, r, Q, s i
	var b, R, S, T, U, t, V, w, x, W, X, y, z, h, l, Y i
	var Z, e, aa, ab, ac, k, c, ad, ae, af, ag, n, ah, ai, aj, ak i
	var al, am, A, an, ao, C, f i
	var ap, aq j
	D = m.G0
	d = D - 32
	m.G0 = d
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if E != o {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	G = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 84, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	if q == 0 {
		goto f
	}
	g = q
g:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(O)), 104, 2))))
	r = 0
	Q = m.G0
	s = 32
	b = Q - s
	m.G0 = b
	R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 524, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 120, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 112, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 72, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = g + s
	Fn13918(m, b+12, b+28)
	a = m.M
	t = *I(p.Add(a, v(u(b))+16))
	V = *I(p.Add(a, v(u(b))+28))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	if t == w {
		c = r
		goto d
	}
	x = *I(p.Add(a, v(u(b))+12))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	y = W + X<<2
	z = *I(p.Add(a, v(u(b))+24))
	h = t
	l = P - U
h:
	if l != 0 {
		goto i
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(y+i(u(h)>>6)&67108860)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+h&255<<2)), 0, 4)))
	c = Z
d:
	m.G0 = b + 32
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 84, 4)))
	af = m.T0[ae].(func(*base.Module, i) i)(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if L != af {
		goto c
	}
	n = 1
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 111, 1))))
	if ah&n != 0 {
		f = n
		goto b
	}
	ai = *I(p.Add(a, u(c)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 188, 4)))
	ap = m.T0[aj].(func(*base.Module, i) j)(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if ap < 0 {
		f = n
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = 0
	*I(p.Add(a, v(u(d))+24)) = 7154
	al = *I(p.Add(a, u(c)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 300, 4)))
	aq = *J(p.Add(a, v(u(d))+24))
	*J(p.Add(a, v(u(d))+8)) = aq
	A = 1
	an = m.T0[am].(func(*base.Module, i, i, i, i) i)(m, c, d+8, A, d+23)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		f = A
		goto b
	}
	C = *I(p.Add(a, v(u(g))+520))
	if C != 0 {
		g = C
		goto g
	}
f:
	f = 0
b:
	m.G0 = d + 32
	return f
c:
	f = 1
	goto b
a:
	return 0
j:
	c = r
	goto d
i:
	e = h + 1
k:
	if z != e {
		goto l
	}
	k = z
m:
	*I(p.Add(a, v(u(b))+16)) = k
	if k != w {
		h = k
		l = l + -1
		goto h
	}
	goto j
e:
	k = e + 0
	goto m
l:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(y+i(u(e)>>6)&67108860)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+e&255<<2)), 0, 4)))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 109, 1))))
	if ac != 0 {
		e = e + 1
		goto k
	}
	goto e
	goto e
}
func Fn13052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, d, t, f, w, g, h, x, l, n, y, z, o, A, C i
	var D, q, E, F, G, r, H, J, e i
	var K j
	s = m.G0
	c = s - 32
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
	if t == 0 {
		goto b
	}
	f = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 172, 4)))
	if w == f {
		e = f
		goto a
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 0
	*I(p.Add(a, v(u(c))+12)) = l1
	*I(p.Add(a, v(u(c))+20)) = 9975944
	g = *I(p.Add(a, v(u(l0))+128))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 1))))
	*B(p.Add(a, v(u(c))+16)) = b(h)
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = x
	if h != 1 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6944, 4)))
	if l == 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+24)) = l
d:
	*I(p.Add(a, v(u(l1))+v(k[3]))) = c + 20
c:
	n = *I(p.Add(a, v(u(l0))+140))
	y = Fn9478(m, n)
	a = m.M
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1016, 4)))
	o = Fn15188(m, l1, d, n, y, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	G = i(*B(p.Add(a, v(u(c))+16)))
	if G != 1 {
		e = o
		goto a
	}
	r = *I(p.Add(a, v(u(c))+12))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 6944, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	*I(p.Add(a, v(u(r))+v(k[3]))) = J
	e = o
a:
	m.G0 = c + 32
	return e
e:
	C = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if D != 1 {
		goto f
	}
	q = *I(p.Add(a, v(u(c))+12))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 6944, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	*I(p.Add(a, v(u(q))+v(k[3]))) = F
f:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	return 0
}
func Fn13311(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, o, q, f, r, s, t, w, g, x, y, z, A, h, C i
	var D, E, k, F, G, l, H, d, e i
	var J j
	n = m.G0
	c = n - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	q = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 16044356
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 9780912
	*I(p.Add(a, v(u(c))+8)) = 5069
	*I(p.Add(a, u(c))) = 5070
	f = 0
	r = Fn28891(m, o, l1, 1, f, q, f, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	A = *I(p.Add(a, v(u(c))+12))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if h == 0 {
		goto d
	}
	C = *I(p.Add(a, u(c)))
	m.T0[h].(func(*base.Module, i))(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
d:
	if r == 0 {
		e = l1
		goto a
	}
	k = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(k)
	if k != 0 {
		e = 0
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+44))
	G = i(*B(p.Add(a, v(u(l0))+40)))
	if G != 1 {
		goto f
	}
	l = 0
	*I(p.Add(a, v(u(l0))+36)) = l
	*B(p.Add(a, v(u(l0))+40)) = b(l)
	H = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, H)
	a = m.M
f:
	d = 0
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+28)) = d
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = F
	e = l0 + 24
a:
	m.G0 = c + 16
	return e
c:
	t = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if g == 0 {
		goto g
	}
	x = *I(p.Add(a, u(c)))
	m.T0[g].(func(*base.Module, i))(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto h
	}
g:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
b:
	return 0
h:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn13600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, c, d, f, g, s, t, h, w, x, k, l, y, z, A i
	var B, n, o, C, D, q, E, F, e i
	var G j
	r = m.G0
	b = r - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, u(l1)))
	if l2&1 == 0 {
		goto d
	}
	f = 1
	g = l0 + c>>(uint(f)%32)
	if c&f == 0 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+d)), 0, 4)))
	h = t
f:
	w = m.T0[h].(func(*base.Module, i, i) i)(m, g, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if k == 0 {
		goto g
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 300, 4)))
	G = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = G
	A = m.T0[z].(func(*base.Module, i, i, i, i) i)(m, l, b, l2, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto b
	}
g:
	if l2&2 != 0 {
		goto h
	}
	e = 0
c:
	m.G0 = b + 16
	return e
b:
	e = 1
	goto c
e:
	h = d
	goto f
a:
	return 0
h:
	n = 1
	o = l0 + c>>(uint(n)%32)
	if c&n == 0 {
		q = d
		goto i
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+d)), 0, 4)))
	q = D
i:
	E = m.T0[q].(func(*base.Module, i, i) i)(m, o, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = E
	goto c
}
func Fn15082(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, l, c, n, o, q, r, s, t, w, x, d, g, y, z, A i
	var e, C, D, E, F, h, G, H, k, K i
	var L j
	_, _ = r, C
	f = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(f)
	*I(p.Add(a, v(u(c))+24)) = f
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn26874(m, c+12, n, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn28764(m, c+12, 1015363, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	Fn26874(m, c+12, t, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(c))+12))
	if d != 0 {
		goto c
	}
	e = 0
b:
	C = Fn9646(m, l0, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	H = i(*B(p.Add(a, v(u(c))+28)))
	if H != 1 {
		goto d
	}
	k = 0
	*I(p.Add(a, v(u(c))+24)) = k
	*B(p.Add(a, v(u(c))+28)) = b(k)
	K = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, K)
	a = m.M
d:
	m.G0 = c + 32
	return
a:
	E = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if F != 1 {
		goto e
	}
	h = 0
	*I(p.Add(a, v(u(c))+24)) = h
	*B(p.Add(a, v(u(c))+28)) = b(h)
	G = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, G)
	a = m.M
e:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	return
c:
	g = *I(p.Add(a, v(u(c))+16))
	y = *I(p.Add(a, v(u(c))+24))
	if u(y) <= u(g) {
		e = d
		goto b
	}
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 1))) = b(z)
	A = *I(p.Add(a, v(u(c))+12))
	e = A
	goto b
}
func Fn15170(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, d, n, g, o, q, e, r, s, c, t, w, f, x i
	var h, y, z, A, b, B, C, D i
	j = m.G0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	if u(n-g) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = g + 8
	e = g
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l1
	r = Fn9478(m, l1)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = m.G1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+380)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	h = *I(p.Add(a, v(u(f))+4))
	if u(x-h) < 8 {
		goto c
	}
	*I(p.Add(a, v(u(f))+4)) = h + 8
	b = h
d:
	if b != 0 {
		goto e
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4))) = 0
f:
	return 0
a:
	o = Fn52150(m, d, 8)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		e = o
		goto b
	}
g:
	return 0
c:
	y = Fn52150(m, f, 8)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		b = y
		goto d
	}
	m.ExcPending = 0
	m.G0 = j
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = e
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(c))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = b
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(c))+8)) = D + 1
	goto f
}
func Fn15172(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, d, n, g, o, q, e, r, s, c, t, w, f, x i
	var h, y, z, A, b, B, C, D i
	j = m.G0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	if u(n-g) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = g + 8
	e = g
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l1
	r = Fn9478(m, l1)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = m.G1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+380)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	h = *I(p.Add(a, v(u(f))+4))
	if u(x-h) < 8 {
		goto c
	}
	*I(p.Add(a, v(u(f))+4)) = h + 8
	b = h
d:
	if b != 0 {
		goto e
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4))) = 0
f:
	return 0
a:
	o = Fn52150(m, d, 8)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		e = o
		goto b
	}
g:
	return 0
c:
	y = Fn52150(m, f, 8)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		b = y
		goto d
	}
	m.ExcPending = 0
	m.G0 = j
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = e
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(c))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = b
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(c))+8)) = D + 1
	goto f
}
func Fn15378(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, h, t, w, x, y, c, b, k, e, n, z, j, A, o, q i
	var f, g, B, l, C, D, r, d i
	s = m.G0
	h = s - 16
	m.G0 = h
	t = Fn12247(m, h+15, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = Fn12247(m, h+14, l1+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	k = 1
	e = i(u(x<<(uint(k)%32)^t) >> (uint(k) % 32))
	n = base.I32_popcnt(b)
	if u(k) < u(n) {
		goto e
	}
	j = (b + -1) & e
c:
	A = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(A+j<<2)), 0, 4)))
	if o == 0 {
		d = c
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if q == 0 {
		d = c
		goto a
	}
	f = q
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == e {
		goto g
	}
	if 1 < u(n) {
		goto h
	}
	l = g & (b + -1)
d:
	if l != j {
		d = c
		goto a
	}
i:
	r = *I(p.Add(a, u(f)))
	if r != 0 {
		f = r
		goto f
	}
	d = c
a:
	m.G0 = h + 16
	return d
b:
	return 0
e:
	if u(e) < u(b) {
		j = e
		goto c
	}
	z = base.I32_rem_u_s(e, b)
	j = z
	goto c
g:
	C = Fn15110(m, f+8, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		l = g
		goto d
	}
	B = base.I32_rem_u_s(g, b)
	l = B
	goto d
}
func Fn15494(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, h, t, w, x, y, c, b, k, e, n, z, j, A, o, q i
	var f, g, B, l, C, D, r, d i
	s = m.G0
	h = s - 16
	m.G0 = h
	t = Fn12247(m, h+15, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = Fn12247(m, h+14, l1+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	k = 1
	e = i(u(x<<(uint(k)%32)^t) >> (uint(k) % 32))
	n = base.I32_popcnt(b)
	if u(k) < u(n) {
		goto e
	}
	j = (b + -1) & e
c:
	A = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(A+j<<2)), 0, 4)))
	if o == 0 {
		d = c
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if q == 0 {
		d = c
		goto a
	}
	f = q
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == e {
		goto g
	}
	if 1 < u(n) {
		goto h
	}
	l = g & (b + -1)
d:
	if l != j {
		d = c
		goto a
	}
i:
	r = *I(p.Add(a, u(f)))
	if r != 0 {
		f = r
		goto f
	}
	d = c
a:
	m.G0 = h + 16
	return d
b:
	return 0
e:
	if u(e) < u(b) {
		j = e
		goto c
	}
	z = base.I32_rem_u_s(e, b)
	j = z
	goto c
g:
	C = Fn15110(m, f+8, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		l = g
		goto d
	}
	B = base.I32_rem_u_s(g, b)
	l = B
	goto d
}
func Fn15514(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, s, c, t, d, w, g, x, h, y, z, A, k, C, e, D i
	var l, E, n, F, o, G, H, K, L, N, q, O, P, r, Q i
	var R j
	_, _, _, _ = w, z, D, H
	f = 0
	s = m.G0
	c = s - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(f)
	*I(p.Add(a, v(u(c))+24)) = f
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	w = base.B2i32(d < 0)
	if d < 0 {
		goto b
	}
	g = l0
c:
	x = *I(p.Add(a, v(u(l0))+4))
	if d < 0 {
		goto d
	}
	h = d
e:
	Fn26874(m, c+12, g, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn9813(m, c+12, 64)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 12
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	D = base.B2i32(e < 0)
	if e < 0 {
		goto f
	}
	l = l0 + k
g:
	E = *I(p.Add(a, v(u(l0))+16))
	if e < 0 {
		goto h
	}
	n = e
i:
	Fn26874(m, c+k, l, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(c))+12))
	G = Fn9478(m, o)
	a = m.M
	H = Fn7953(m, l1, o, G)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	P = i(*B(p.Add(a, v(u(c))+28)))
	if P != 1 {
		goto j
	}
	r = 0
	*I(p.Add(a, v(u(c))+24)) = r
	*B(p.Add(a, v(u(c))+28)) = b(r)
	Q = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, Q)
	a = m.M
j:
	m.G0 = c + 32
	return
a:
	L = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if N != 1 {
		goto k
	}
	q = 0
	*I(p.Add(a, v(u(c))+24)) = q
	*B(p.Add(a, v(u(c))+28)) = b(q)
	O = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, O)
	a = m.M
k:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	return
b:
	g = t
	goto c
d:
	h = x
	goto e
f:
	l = C
	goto g
h:
	n = E
	goto i
}
func Fn15936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	O := m.M
	var P, a, y, j, z, k, l, Q, A, R, e, n, B, f, C, D i
	var g, o, E, q, F, G, b, c, r, H, s, J, K, t, h, w i
	var x, L, N, d i
	P = m.G0
	a = P - 48
	m.G0 = a
	if l1 == l2 {
		d = l3
		goto a
	}
	if l2 != l3 {
		goto d
	}
	d = l1
a:
	*I(p.Add(O, base.MemoryEA(m, v(u(l0)), 4, 4))) = l3
	*I(p.Add(O, u(l0))) = d
	m.G0 = a + 48
	return
d:
	y = l1 + 36
	if y != l2 {
		goto e
	}
	base.MemoryCopy(m, a+12, l1, i(36))
	j = l3 - l2
	if j == 0 {
		goto f
	}
	base.MemoryCopy(m, l1, y, j)
f:
	z = l1 + j
	base.MemoryCopy(m, z, a+12, i(36))
	d = z
	goto a
e:
	if l2+36 != l3 {
		goto g
	}
	k = l3 + -36
	base.MemoryCopy(m, a+12, k, i(36))
	l = k - l1
	Q = base.I32_div_s(l, i(-36))
	A = l3 + Q*36
	if k == l1 {
		goto c
	}
	if l == 0 {
		goto c
	}
	base.MemoryCopy(m, A, l1, l)
c:
	base.MemoryCopy(m, l1, a+12, i(36))
	d = A
	goto a
g:
	R = m.G0
	e = R - 48
	n = l2 - l1
	B = 36
	f = base.I32_div_s(n, B)
	C = l3 - l2
	D = base.I32_div_s(C, B)
	if f == D {
		goto h
	}
	o = D
	q = f
	g = o
	E = q
i:
	F = base.I32_rem_s(E, g)
	if F != 0 {
		o = F
		q = g
		g = o
		E = q
		goto i
	}
	G = l1 + g*36
j:
	b = G + -36
	base.MemoryCopy(m, e+12, b, i(36))
	r = b + n
	s = b
	c = r
	H = s
k:
	base.MemoryCopy(m, H, c, i(36))
	J = 36
	K = base.I32_div_s(l3-c, J)
	if f < K {
		goto l
	}
	t = l1 + (f-K)*J
m:
	if t != b {
		r = t
		s = c
		c = r
		H = s
		goto k
	}
	base.MemoryCopy(m, c, e+12, i(36))
	if b != l1 {
		G = b
		goto j
	}
	N = l1 + C
n:
	d = N
	goto a
h:
	if l1 == l2 {
		goto b
	}
	if l2 == l3 {
		goto b
	}
	h = 0
o:
	w = l1 + h
	base.MemoryCopy(m, e+12, w, i(36))
	x = l2 + h
	base.MemoryCopy(m, w, x, i(36))
	base.MemoryCopy(m, x, e+12, i(36))
	if w+36 == l2 {
		goto b
	}
	L = 36
	if x+L != l3 {
		h = h + L
		goto o
	}
b:
	N = l2
	goto n
l:
	t = c + n
	goto m
}
func Fn16071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, c, o, q, e, h, r, f, k, s, g, l, t, w, x i
	var y, z, A, B, C i
	var d, D j
	_, _, _ = w, z, B
	n = m.G0
	b = n - 32
	m.G0 = b
	if 1804 < l1 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
	d = 13141
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l3
	c = Fn9626(m, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = 0
	h = Fn64572(m, q, 1, e, e)
	a = m.M
	if h == e {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = 1
f:
	r = *I(p.Add(a, u(c)))
	f = 0
	k = Fn64572(m, r, 65536, f, f)
	a = m.M
	if k == f {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = 1
g:
	s = *I(p.Add(a, u(c)))
	g = 0
	l = Fn64572(m, s, 2, g, g)
	a = m.M
	if l == g {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = d
h:
	t = *I(p.Add(a, v(u(b))+28))
	w = Fn15898(m, c, l2, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto i
	}
	B = Fn9629(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	return
j:
	d = 13143
	goto b
e:
	if l1 != 1728 {
		goto c
	}
	d = 13139
	goto b
d:
	if l1 == 1805 {
		goto j
	}
	if l1 != 3009 {
		goto c
	}
	d = 13142
	goto b
a:
	return
i:
	y = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn9629(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
}
func Fn16489(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, t, e, f, g, h, w, x, j, y, z, A, k, C, D, E i
	var F, b, l, G, n, o, H, J, K, L, N, O, P, q, Q, R i
	var S, r, T, s, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	t = *I(p.Add(a, v(u(l0))+12))
	e = *I(p.Add(a, v(u(l0))+8))
	if !(u(d) < u((t-e)>>2)) {
		return -1
	}
	f = d
	g = e
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+f<<2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	j = m.T0[x].(func(*base.Module, i) i)(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j != -1 {
		c = j
		goto b
	}
	z = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, v(u(l0))+20))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(z+A<<2)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 36, 4)))
	m.T0[D].(func(*base.Module, i))(m, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+20))
	b = F + 1
	*I(p.Add(a, v(u(l0))+20)) = b
	l = -1
	G = *I(p.Add(a, v(u(l0))+12))
	n = *I(p.Add(a, v(u(l0))+8))
	if u((G-n)>>2) <= u(b) {
		c = l
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+b<<2)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	K = m.T0[J].(func(*base.Module, i) i)(m, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto e
	}
	return 1
b:
	return c
c:
	c = l
	goto b
a:
	return 0
e:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if N != 1 {
		goto f
	}
	O = *I(p.Add(a, v(u(l0))+8))
	P = *I(p.Add(a, v(u(l0))+20))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(O+P<<2)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 32, 4)))
	m.T0[R].(func(*base.Module, i))(m, q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	r = *I(p.Add(a, v(u(l0))+20))
	T = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, v(u(l0))+8))
	if u(r) < u((T-s)>>2) {
		f = r
		g = s
		goto d
	}
	goto c
	goto c
}
func Fn17251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, o, e, q, r, s, t, w, x, y, z, A, B, C, D i
	var c, E, g, f, h, F, k, G, H, K, L, N, O, P, Q, d i
	var l j
	n = m.G0
	b = n - 32
	m.G0 = b
	if l3 != 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = Fn23985(m, l1, l2, o+32, b+24, b+16, b+28)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e != 0 {
		d = e
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if r != 0 {
		d = e
		goto b
	}
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 116, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 2 {
		c = l2
		goto c
	}
	y = *I(p.Add(a, u(l2)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 672, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 54 {
		c = l2
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 116, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	c = D
c:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = E + 160
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if f == 0 {
		goto f
	}
	h = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 80, 4)))
	K = m.T0[H].(func(*base.Module, i, i, i) i)(m, k, c, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		g = f
		goto e
	}
	d = h
b:
	m.G0 = b + 32
	return d
a:
	return 0
f:
	l = 4294967700
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = l
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 300, 4)))
	*J(p.Add(a, v(u(b))+8)) = l
	P = m.T0[O].(func(*base.Module, i, i, i, i) i)(m, c, b+8, 7, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = P
	goto b
}
func Fn17258(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, q, b, K, n, f, g, c, L, N, r, s, O, P, Q, d i
	var t, R, S, T, o, w, U, x, y, V, W, z, A, h, k, X i
	var Y, C, D, e, Z, aa, ab, l, E i
	var F, G j
	H = m.G0
	q = 32
	b = H - q
	m.G0 = b
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = K + q
	n = b + 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	F = 32
	G = base.I64_extend_i32_u(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = base.I64_extend_i32_u(g)<<(uint(F)%64) | G
	c = *I(p.Add(a, v(u(f))+4))
	*J(p.Add(a, u(n))) = base.I64_extend_i32_u(c)<<(uint(F)%64) | G
	if c == g {
		goto b
	}
	L = *I(p.Add(a, u(f)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	r = 2
	s = L + N<<(uint(r)%32)
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(c)>>6)&67108860)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+c&255<<(uint(r)%32))), 0, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 109, 1))))
	if Q != 1 {
		o = c
		goto a
	}
	d = c + 1
e:
	if g == d {
		goto f
	}
	t = 1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(d)>>6)&67108860)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+d&255<<2)), 0, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 109, 1))))
	if T != t {
		goto g
	}
	d = d + t
	goto e
h:
	w = *I(p.Add(a, v(u(b))+16))
	U = *I(p.Add(a, v(u(b))+28))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	if w == x {
		goto c
	}
	y = *I(p.Add(a, v(u(b))+12))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	z = V + W<<2
	A = *I(p.Add(a, v(u(b))+24))
	h = w
	k = l1
i:
	if k != 0 {
		goto j
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(h)>>6)&67108860)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+h&255<<2)), 0, 4)))
	E = Y
k:
	m.G0 = b + 32
	return E
b:
	goto h
a:
	*I(p.Add(a, v(u(n))+4)) = o
	goto b
g:
	o = d + 0
	goto a
f:
	o = g
	goto a
c:
	E = 0
	goto k
j:
	C = k + -1
	if u(k) < u(C) {
		goto l
	}
	D = C
m:
	e = h + 1
n:
	if A != e {
		goto o
	}
	l = A
p:
	*I(p.Add(a, v(u(b))+16)) = l
	if l != x {
		h = l
		k = D
		goto i
	}
	goto c
l:
	D = 0
	goto m
d:
	l = e + 0
	goto p
o:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(e)>>6)&67108860)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+e&255<<2)), 0, 4)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 109, 1))))
	if ab != 0 {
		e = e + 1
		goto n
	}
	goto d
	goto d
}
func Fn17306(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, j, k, l, n, o, e, q, r, f, s, t, g, w, x i
	var h, y i
	_, _ = j, l
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 940, 4)))
	*I(p.Add(a, v(u(l0))+940)) = c
	if d == c {
		goto b
	}
	j = Fn17294(m, d+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*I(p.Add(a, u(l0))) = 10035672
	l = Fn17278(m, l0+220)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = i(*B(p.Add(a, v(u(l0))+216)))
	if o != 1 {
		goto c
	}
	e = 0
	*I(p.Add(a, v(u(l0))+212)) = e
	*B(p.Add(a, v(u(l0))+216)) = b(e)
	q = *I(p.Add(a, v(u(l0))+200))
	Fn9058(m, q)
	a = m.M
	*J(p.Add(a, v(u(l0))+200)) = 0
c:
	r = i(*B(p.Add(a, v(u(l0))+196)))
	if r != 1 {
		goto d
	}
	f = 0
	*I(p.Add(a, v(u(l0))+192)) = f
	*B(p.Add(a, v(u(l0))+196)) = b(f)
	s = *I(p.Add(a, v(u(l0))+180))
	Fn9058(m, s)
	a = m.M
	*J(p.Add(a, v(u(l0))+180)) = 0
d:
	t = i(*B(p.Add(a, v(u(l0))+176)))
	if t != 1 {
		goto e
	}
	g = 0
	*I(p.Add(a, v(u(l0))+172)) = g
	*B(p.Add(a, v(u(l0))+176)) = b(g)
	w = *I(p.Add(a, v(u(l0))+160))
	Fn9058(m, w)
	a = m.M
	*J(p.Add(a, v(u(l0))+160)) = 0
e:
	*I(p.Add(a, u(l0))) = 9948048
	x = i(*B(p.Add(a, v(u(l0))+40)))
	if x != 1 {
		goto f
	}
	h = 0
	*I(p.Add(a, v(u(l0))+36)) = h
	*B(p.Add(a, v(u(l0))+40)) = b(h)
	y = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, y)
	a = m.M
	*J(p.Add(a, v(u(l0))+24)) = 0
f:
	return l0
a:
	return 0
}
func Fn17389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, e, x, c, y, n, z, A, f, C, o, g, k, D, E, q i
	var r, F, G, s, K i
	var L, N, d, t, w, O j
	l = l3
	e = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = L
	y = 12
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+y)), 0, 8))) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	n = 15060140
	*I(p.Add(a, v(u(l0))+44)) = n
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = n
	*I(p.Add(a, v(u(l0))+28)) = e
	d = 0
	*J(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, u(l0))) = 9948048
	z = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(z)
	A = 256
	*H(p.Add(a, v(u(l0))+96)) = h(A)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = d
	f = 1
	*B(p.Add(a, v(u(l0))+76)) = b(f)
	*J(p.Add(a, v(u(l0))+68)) = d
	*B(p.Add(a, v(u(l0))+64)) = b(f)
	*J(p.Add(a, v(u(l0))+56)) = d
	C = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if C&4096 != 0 {
		goto a
	}
	o = 3
b:
	*I(p.Add(a, v(u(l0))+52)) = o
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = t
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = w
	g = 1
	*I(p.Add(a, v(u(l0))+136)) = g
	*B(p.Add(a, v(u(l0))+132)) = b(g)
	*I(p.Add(a, v(u(l0))+128)) = g
	k = 0
	*I(p.Add(a, v(u(l0))+112)) = k
	*I(p.Add(a, v(u(l0))+120)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4))) = k
	*B(p.Add(a, v(u(l0))+161)) = b(k)
	*B(p.Add(a, v(u(l0))+160)) = b(l)
	*I(p.Add(a, u(l0))) = 10011852
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = w
	Fn17390(m, l0, l, l4, l5, l6)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	m.G0 = c + 16
	return l0
a:
	o = f
	goto b
c:
	E = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	r = 0
	*I(p.Add(a, v(u(l0))+164)) = r
	if q == r {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = q + 8
	Fn12948(m, c+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
d:
	*I(p.Add(a, u(l0))) = 9948048
	G = i(*B(p.Add(a, v(u(l0))+40)))
	if G != 1 {
		goto f
	}
	s = 0
	*I(p.Add(a, v(u(l0))+36)) = s
	*B(p.Add(a, v(u(l0))+40)) = b(s)
	K = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, K)
	a = m.M
	*J(p.Add(a, v(u(l0))+24)) = 0
f:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
e:
	return 0
}
func Fn17608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) {
	a := m.M
	var n, b, e, f, o, g, q, r, s, t, k, w, x, y, l, z i
	var A, B, C, D, E, F, G, K, L i
	var c, N, d, O j
	_, _, _, _, _ = q, s, B, E, G
	n = m.G0
	b = n - 64
	m.G0 = b
	e = b + 40
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = c
	f = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = c
	o = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 46, 2))) = h(o)
	g = l0 + 168
	q = Fn17672(m, g, b+24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn17561(m, b+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = Fn17707(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = x
	N = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*J(p.Add(a, v(u(b))+16)) = N
	d = 0
	*J(p.Add(a, u(f))) = d
	*J(p.Add(a, u(e))) = d
	*J(p.Add(a, v(u(b))+24)) = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = l4 & 4294967295
	if l3 != 0 {
		goto b
	}
	l = 10036784
c:
	*I(p.Add(a, v(u(b))+48)) = l
	Fn17600(m, b+24, b+48, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+4))
	B = Fn17708(m, g, b+8, b+24, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	G = Fn17561(m, b+24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn17709(m, l0, l1, l2)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		m.G0 = b + 64
		return
	}
a:
	return
b:
	l = l3
	goto c
d:
	D = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = Fn17561(m, b+24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto a
}
func Fn19010(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var ac, aC, ad, ae, af, ag, aD, aE, H, bh, K, L, bi, bj, bk, aF i
	var aG, aH, t, w, aI, aJ, ah, bl, h, bm, N, c, ai, aj, bn, k i
	var bo, O, ak, e, al, l, aK, bp, am, n, aL, bq, P, an, br, aM i
	var aN, x, aO, y, aP, Q, R, S, z, bs, aQ, aR, bt, ao, aS, bu i
	var aT, aU, ap, aq, ar, bv, bw, as, aV, b, aW, aX, bx, T, U, by i
	var bz, bA, aY, aZ, a0, A, C, a1, a2, at, bB, o, bC, V, f, au i
	var av, bD, q, bE, W, aw, g, ax, r, a3, bF, ay, s, a4, bG, X i
	var az, bH, a5, a6, E, a7, F, a8, Y, Z, aa, G, bI, a9, ba, bJ i
	var aA, bb, bK, bc, bd, bL, be i
	var aB, bf, bM, bg, ab d
	var bN j
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if aC != 0 {
		goto l
	}
	as = ac
	aV = 0
	b = ac
m:
	aB = d(0)
	if b == as+aV<<7 {
		ab = aB
		goto a
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 1))))
	if aW != aX {
		goto n
	}
	bx = *I(p.Add(a, v(u(b))+4))
	T = 8
	U = 9
	by = base.I32_div_s(bx+T, U)
	bz = *I(p.Add(a, v(u(l1))+4))
	bA = base.I32_div_s(bz+T, U)
	aY = *I(p.Add(a, u(b)))
	aZ = base.I32_div_s(aY+T, U)
	a0 = 2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	a1 = *I(p.Add(a, u(l1)))
	a2 = base.I32_div_s(a1+T, U)
	at = C + a2<<(uint(a0)%32)
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if bB != 0 {
		f = C
		au = a2
		goto o
	}
	if a1 < 1 {
		V = C
		goto d
	}
	o = C + 4
p:
	if u(at) <= u(o) {
		V = o
		goto d
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if bC == 0 {
		o = o + 4
		goto p
	}
	V = o
d:
	f = V
	au = (at - V) >> 2
o:
	av = A + aZ<<(uint(a0)%32)
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if bD != 0 {
		aw = aZ
		g = A
		goto q
	}
	if aY < 1 {
		W = A
		goto e
	}
	q = A + 4
r:
	if u(av) <= u(q) {
		W = q
		goto e
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if bE == 0 {
		q = q + 4
		goto r
	}
	W = q
e:
	aw = (av - W) >> 2
	g = W
q:
	if aw <= au {
		goto s
	}
	aA = 1
f:
	bb = aA
t:
	bK = i(*B(p.Add(a, v(u(l1))+12)))
	if bK == bb {
		goto u
	}
	bc = -1
v:
	bd = bc
w:
	if bd < 0 {
		ab = aB
		goto a
	}
	bL = *I(p.Add(a, v(u(l0))+76))
	be = bL
x:
	bf = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
	if b == be {
		bg = bf
		goto y
	}
	bM = *D(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 8)))
	bg = base.F64_sub(bf, bM)
y:
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8)))
	ab = base.F64_div(bg, base.F64_convert_i64_u(bN))
a:
	return ab
l:
	ad = aC
	ae = ac
z:
	af = i(u(ad) >> 1)
	ag = ae + af<<7
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 68, 1))))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if aD != aE {
		goto A
	}
	H = ag + 56
	bh = *I(p.Add(a, v(u(l1))+4))
	K = 8
	L = 9
	bi = base.I32_div_s(bh+K, L)
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	bk = base.I32_div_s(bj+K, L)
	aF = *I(p.Add(a, u(l1)))
	aG = base.I32_div_s(aF+K, L)
	aH = 2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 4)))
	aI = *I(p.Add(a, u(H)))
	aJ = base.I32_div_s(aI+K, L)
	ah = w + aJ<<(uint(aH)%32)
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if bl != 0 {
		c = w
		ai = aJ
		goto B
	}
	if aI < 1 {
		N = w
		goto g
	}
	h = w + 4
C:
	if u(ah) <= u(h) {
		N = h
		goto g
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if bm == 0 {
		h = h + 4
		goto C
	}
	N = h
g:
	c = N
	ai = (ah - N) >> 2
B:
	aj = t + aG<<(uint(aH)%32)
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if bn != 0 {
		ak = aG
		e = t
		goto D
	}
	if aF < 1 {
		O = t
		goto h
	}
	k = t + 4
E:
	if u(aj) <= u(k) {
		O = k
		goto h
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if bo == 0 {
		k = k + 4
		goto E
	}
	O = k
h:
	ak = (aj - O) >> 2
	e = O
D:
	if ak <= ai {
		goto F
	}
	ao = 1
i:
	aS = ao
G:
	bu = i(*B(p.Add(a, v(u(H))+12)))
	if bu == aS {
		goto H
	}
	aT = -1
I:
	aU = aT
J:
	ap = i(u(aU) >> 31)
K:
	if ap != 0 {
		goto L
	}
	aq = ae
M:
	if ap != 0 {
		goto N
	}
	ar = af
O:
	if ar != 0 {
		ad = ar
		ae = aq
		goto z
	}
	bv = *I(p.Add(a, v(u(l0))+80))
	bw = *I(p.Add(a, v(u(l0))+76))
	as = bw
	aV = bv
	b = aq
	goto m
A:
	ap = base.B2i32(u(aE) < u(aD))
	goto K
F:
	if ak != ai {
		goto j
	}
	al = bk<<2 + -4
P:
	l = ah + al
	aK = base.B2i32(u(l) < u(c))
	if u(l) < u(c) {
		goto Q
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if bp == 0 {
		al = al + -4
		goto P
	}
Q:
	am = bi<<2 + -4
R:
	n = aj + am
	aL = base.B2i32(u(n) < u(e))
	if u(n) < u(e) {
		goto S
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if bq == 0 {
		am = am + -4
		goto R
	}
S:
	if u(c) <= u(l) {
		goto T
	}
	Q = c
	R = e
	S = aK
	z = aL
b:
	if S != 0 {
		goto U
	}
	if z != 0 {
		goto j
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aQ = Q
	aR = bs
V:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	ao = base.B2i32(bt < aR)
	goto i
j:
	aS = 0
	goto G
U:
	if z != 0 {
		goto W
	}
	ao = 1
	goto i
T:
	if u(n) < u(e) {
		Q = c
		R = e
		S = aK
		z = aL
		goto b
	}
	P = c
	an = e
X:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if br != aM {
		aQ = P
		aR = aM
		goto V
	}
	aN = 4
	x = an + aN
	aO = base.B2i32(u(n) < u(x))
	y = P + aN
	aP = base.B2i32(u(l) < u(y))
	if u(l) < u(y) {
		Q = y
		R = x
		S = aP
		z = aO
		goto b
	}
	if u(x) <= u(n) {
		P = y
		an = x
		goto X
	}
	Q = y
	R = x
	S = aP
	z = aO
	goto b
W:
	aU = 0
	goto J
H:
	aT = 1
	goto I
L:
	aq = ag + 128
	goto M
N:
	ar = ad + (af ^ -1)
	goto O
n:
	if u(aX) < u(aW) {
		ab = aB
		goto a
	}
	be = as
	goto x
s:
	if aw != au {
		goto k
	}
	ax = bA<<2 + -4
Y:
	r = at + ax
	a3 = base.B2i32(u(r) < u(f))
	if u(r) < u(f) {
		goto Z
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if bF == 0 {
		ax = ax + -4
		goto Y
	}
Z:
	ay = by<<2 + -4
aa:
	s = av + ay
	a4 = base.B2i32(u(s) < u(g))
	if u(s) < u(g) {
		goto ab
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if bG == 0 {
		ay = ay + -4
		goto aa
	}
ab:
	if u(f) <= u(r) {
		goto ac
	}
	Y = f
	Z = g
	aa = a3
	G = a4
c:
	if aa != 0 {
		goto ad
	}
	if G != 0 {
		goto k
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	a9 = Y
	ba = bI
ae:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	aA = base.B2i32(bJ < ba)
	goto f
k:
	bb = 0
	goto t
ad:
	if G != 0 {
		goto af
	}
	aA = 1
	goto f
ac:
	if u(s) < u(g) {
		Y = f
		Z = g
		aa = a3
		G = a4
		goto c
	}
	X = f
	az = g
ag:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	if bH != a5 {
		a9 = X
		ba = a5
		goto ae
	}
	a6 = 4
	E = az + a6
	a7 = base.B2i32(u(s) < u(E))
	F = X + a6
	a8 = base.B2i32(u(r) < u(F))
	if u(r) < u(F) {
		Y = F
		Z = E
		aa = a8
		G = a7
		goto c
	}
	if u(E) <= u(s) {
		X = F
		az = E
		goto ag
	}
	Y = F
	Z = E
	aa = a8
	G = a7
	goto c
af:
	bd = 0
	goto w
u:
	bc = 1
	goto v
}
func Fn19447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, b, t, w, x, n, y, z, d, A, B, C, c, f, e, g i
	var h, D, k, E, o, F, G, q, H, K, L, N, l i
	var r j
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	x = *I(p.Add(a, v(u(l3))+24))
	if w-x == 3 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = t
	n = 0
	Fn52178(m, 1582, n, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = n
b:
	m.G0 = b + 32
	return l
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = Fn9693(m, 160, z, 9685386)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		l = d
		goto b
	}
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = r
	B = *I(p.Add(a, v(u(l3))+20))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	c = 2
	f = B + C<<(uint(c)%32)
	e = *I(p.Add(a, v(u(l3))+24))
	g = 6
	h = 67108860
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(e)>>(uint(g)%32))&h)), 0, 4)))
	k = 255
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+e&k<<(uint(c)%32))), 0, 4)))
	o = e + 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(o)>>(uint(g)%32))&h)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+o&k<<(uint(c)%32))), 0, 4)))
	q = e + c
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(q)>>(uint(g)%32))&h)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H+q&k<<(uint(c)%32))), 0, 4)))
	L = Fn19406(m, d, b+16, E, G, K)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 10074836
		l = d
		goto b
	}
a:
	return 0
}
func Fn19526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, d, y, l, n, o, z, A, e, C, D, E, F, q, r, G i
	var H, c, g, s, t, K, h, k i
	var f, L, w j
	x = m.G0
	d = x - 32
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	n = *I(p.Add(a, v(u(l3))+24))
	if l == n {
		goto a
	}
	if u(l-n) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = y
	o = 0
	Fn52178(m, 1582, o, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	k = o
c:
	m.G0 = d + 32
	return k
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 168, A, 9685386)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if e == 0 {
		k = e
		goto c
	}
	D = 8
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	E = *I(p.Add(a, v(u(l3))+20))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	q = 2
	r = *I(p.Add(a, v(u(l3))+24))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E+F<<(uint(q)%32)+i(u(r)>>6)&67108860)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+r&255<<(uint(q)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	s = 0
	*I(p.Add(a, v(u(c))+112)) = s
	*I(p.Add(a, v(u(c))+120)) = H
	*B(p.Add(a, v(u(c))+98)) = b(D)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(s)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	L = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	w = L * 21
	if base.I32_wrap_i64(j(v(w)>>32)) != 0 {
		goto e
	}
	t = base.I32_wrap_i64(w)
f:
	*I(p.Add(a, v(u(c))+80)) = t
	K = 8
	*B(p.Add(a, v(u(c))+98)) = b(K)
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(h)
	*B(p.Add(a, v(u(c))+104)) = b(h)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*B(p.Add(a, v(u(c))+106)) = b(h)
	*I(p.Add(a, v(u(c))+80)) = 1
	*I(p.Add(a, u(c))) = 10208460
	k = e
	goto c
b:
	return 0
e:
	t = -1
	goto f
}
func Fn19528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, d, y, l, n, o, z, A, e, C, D, E, F, q, r, G i
	var H, c, g, s, t, K, h, k i
	var f, L, w j
	x = m.G0
	d = x - 32
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	n = *I(p.Add(a, v(u(l3))+24))
	if l == n {
		goto a
	}
	if u(l-n) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = y
	o = 0
	Fn52178(m, 1582, o, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	k = o
c:
	m.G0 = d + 32
	return k
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 168, A, 9685386)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if e == 0 {
		k = e
		goto c
	}
	D = 8
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	E = *I(p.Add(a, v(u(l3))+20))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	q = 2
	r = *I(p.Add(a, v(u(l3))+24))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E+F<<(uint(q)%32)+i(u(r)>>6)&67108860)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+r&255<<(uint(q)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	s = 0
	*I(p.Add(a, v(u(c))+112)) = s
	*I(p.Add(a, v(u(c))+120)) = H
	*B(p.Add(a, v(u(c))+98)) = b(D)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(s)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	L = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	w = L * 21
	if base.I32_wrap_i64(j(v(w)>>32)) != 0 {
		goto e
	}
	t = base.I32_wrap_i64(w)
f:
	*I(p.Add(a, v(u(c))+80)) = t
	K = 8
	*B(p.Add(a, v(u(c))+98)) = b(K)
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(h)
	*B(p.Add(a, v(u(c))+104)) = b(h)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*B(p.Add(a, v(u(c))+106)) = b(h)
	*I(p.Add(a, v(u(c))+80)) = 1
	*I(p.Add(a, u(c))) = 10209236
	k = e
	goto c
b:
	return 0
e:
	t = -1
	goto f
}
func Fn19530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, d, y, l, n, o, z, A, e, C, D, E, F, q, r, G i
	var H, c, g, s, t, K, h, k i
	var f, L, w j
	x = m.G0
	d = x - 32
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	n = *I(p.Add(a, v(u(l3))+24))
	if l == n {
		goto a
	}
	if u(l-n) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = y
	o = 0
	Fn52178(m, 1582, o, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	k = o
c:
	m.G0 = d + 32
	return k
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 168, A, 9685386)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if e == 0 {
		k = e
		goto c
	}
	D = 8
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	E = *I(p.Add(a, v(u(l3))+20))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	q = 2
	r = *I(p.Add(a, v(u(l3))+24))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E+F<<(uint(q)%32)+i(u(r)>>6)&67108860)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+r&255<<(uint(q)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	s = 0
	*I(p.Add(a, v(u(c))+112)) = s
	*I(p.Add(a, v(u(c))+120)) = H
	*B(p.Add(a, v(u(c))+98)) = b(D)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(s)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	L = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	w = L * 21
	if base.I32_wrap_i64(j(v(w)>>32)) != 0 {
		goto e
	}
	t = base.I32_wrap_i64(w)
f:
	*I(p.Add(a, v(u(c))+80)) = t
	K = 8
	*B(p.Add(a, v(u(c))+98)) = b(K)
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(h)
	*B(p.Add(a, v(u(c))+104)) = b(h)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*B(p.Add(a, v(u(c))+106)) = b(h)
	*I(p.Add(a, v(u(c))+80)) = 1
	*I(p.Add(a, u(c))) = 10210012
	k = e
	goto c
b:
	return 0
e:
	t = -1
	goto f
}
func Fn19532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, d, y, l, n, o, z, A, e, C, D, E, F, q, r, G i
	var H, c, g, s, t, K, h, k i
	var f, L, w j
	x = m.G0
	d = x - 32
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	n = *I(p.Add(a, v(u(l3))+24))
	if l == n {
		goto a
	}
	if u(l-n) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = y
	o = 0
	Fn52178(m, 1582, o, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	k = o
c:
	m.G0 = d + 32
	return k
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 168, A, 9685386)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if e == 0 {
		k = e
		goto c
	}
	D = 8
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	E = *I(p.Add(a, v(u(l3))+20))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	q = 2
	r = *I(p.Add(a, v(u(l3))+24))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E+F<<(uint(q)%32)+i(u(r)>>6)&67108860)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+r&255<<(uint(q)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	s = 0
	*I(p.Add(a, v(u(c))+112)) = s
	*I(p.Add(a, v(u(c))+120)) = H
	*B(p.Add(a, v(u(c))+98)) = b(D)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(s)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	L = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	w = L * 21
	if base.I32_wrap_i64(j(v(w)>>32)) != 0 {
		goto e
	}
	t = base.I32_wrap_i64(w)
f:
	*I(p.Add(a, v(u(c))+80)) = t
	K = 8
	*B(p.Add(a, v(u(c))+98)) = b(K)
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(h)
	*B(p.Add(a, v(u(c))+104)) = b(h)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*B(p.Add(a, v(u(c))+106)) = b(h)
	*I(p.Add(a, v(u(c))+80)) = 1
	*I(p.Add(a, u(c))) = 10210796
	k = e
	goto c
b:
	return 0
e:
	t = -1
	goto f
}
func Fn19610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, e, E, F, q, G, r, H, K, g, L, d, s, n, N, t i
	var O, h, P, Q, R, w, x, S, T, c, o, y, V, z, f i
	var k, W, A, l, X, C j
	D = m.G0
	e = D - 32
	m.G0 = e
	if l3 == 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	F = *I(p.Add(a, v(u(l3))+24))
	q = E - F
	if u(q) < 2 {
		goto d
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = G
	r = 0
	Fn52178(m, 1582, r, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	f = r
a:
	m.G0 = e + 32
	return f
e:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	h = Fn9693(m, 160, O, 9685386)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if h == 0 {
		f = h
		goto a
	}
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = l
	Q = *I(p.Add(a, v(u(l3))+20))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	w = 2
	x = *I(p.Add(a, v(u(l3))+24))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(Q+R<<(uint(w)%32)+i(u(x)>>6)&67108860)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+x&255<<(uint(w)%32))), 0, 4)))
	c = Fn12992(m, h, e+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = l
	o = 1
	*I(p.Add(a, v(u(c))+136)) = o
	*B(p.Add(a, v(u(c))+132)) = b(o)
	*I(p.Add(a, v(u(c))+128)) = o
	y = 0
	*I(p.Add(a, v(u(c))+112)) = y
	*I(p.Add(a, v(u(c))+120)) = T
	V = 8
	*B(p.Add(a, v(u(c))+98)) = b(V)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(y)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = l
	X = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	C = X * 21
	if base.I32_wrap_i64(j(v(C)>>32)) != 0 {
		goto f
	}
	z = base.I32_wrap_i64(C)
g:
	*I(p.Add(a, v(u(c))+80)) = z
	*I(p.Add(a, u(c))) = 9914308
	f = h
	goto a
c:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = Fn9693(m, 160, K, 9685386)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if g == 0 {
		f = g
		goto a
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = k
	d = Fn12992(m, g, e+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = k
	s = 1
	*I(p.Add(a, v(u(d))+136)) = s
	*B(p.Add(a, v(u(d))+132)) = b(s)
	n = 0
	*I(p.Add(a, v(u(d))+128)) = n
	*I(p.Add(a, v(u(d))+112)) = n
	N = 8
	*B(p.Add(a, v(u(d))+98)) = b(N)
	*I(p.Add(a, u(d))) = 9918340
	*B(p.Add(a, v(u(d))+104)) = b(n)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*I(p.Add(a, v(u(d))+116)) = d + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = k
	W = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	A = W * 21
	if base.I32_wrap_i64(j(v(A)>>32)) != 0 {
		goto h
	}
	t = base.I32_wrap_i64(A)
i:
	*I(p.Add(a, v(u(d))+80)) = t
	*I(p.Add(a, u(d))) = 9914308
	f = g
	goto a
d:
	if q&1 != 0 {
		goto e
	}
	goto c
b:
	return 0
h:
	t = -1
	goto i
f:
	z = -1
	goto g
}
func Fn20126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, C, n, D, o, E, F, G, K, q, L, N, c, O, r i
	var P, s, g, Q, R, l, S, t, w, x, f i
	var e, T, U, y, z j
	A = m.G0
	d = A - 48
	m.G0 = d
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if C != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l1))+v(k[4])))
	if n == 512 {
		goto a
	}
	if n == 1024 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = D
	o = 0
	Fn52178(m, 3566, o, d+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	f = o
b:
	m.G0 = d + 48
	return f
a:
	if l3 == 0 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	G = *I(p.Add(a, v(u(l3))+24))
	if F == G {
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = K
	q = 0
	Fn52178(m, 1582, q, d)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		f = q
		goto b
	}
c:
	return 0
d:
	N = *I(p.Add(a, v(u(l1))+12))
	c = Fn9693(m, 160, N, 9685386)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if c == 0 {
		f = c
		goto b
	}
	r = d + 40
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	T = *J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = T
	P = 12
	U = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 8))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	s = 15060140
	*I(p.Add(a, v(u(c))+44)) = s
	g = 0
	*B(p.Add(a, v(u(c))+40)) = b(g)
	*I(p.Add(a, v(u(c))+36)) = g
	*I(p.Add(a, v(u(c))+32)) = s
	*I(p.Add(a, v(u(c))+28)) = g
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	Q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(Q)
	R = 256
	*H(p.Add(a, v(u(c))+96)) = h(R)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	l = 1
	*B(p.Add(a, v(u(c))+76)) = b(l)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(l)
	*J(p.Add(a, v(u(c))+56)) = e
	S = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if S&4096 != 0 {
		goto e
	}
	t = 3
f:
	*I(p.Add(a, v(u(c))+52)) = t
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = y
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = z
	w = 1
	*I(p.Add(a, v(u(c))+136)) = w
	*B(p.Add(a, v(u(c))+132)) = b(w)
	x = 0
	*I(p.Add(a, v(u(c))+128)) = x
	*I(p.Add(a, v(u(c))+112)) = x
	*I(p.Add(a, u(c))) = 10102396
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = z
	f = c
	goto b
e:
	t = l
	goto f
}
func Fn20128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, C, n, D, o, E, F, G, K, q, L, N, c, O, r i
	var P, s, g, Q, R, l, S, t, w, x, f i
	var e, T, U, y, z j
	A = m.G0
	d = A - 48
	m.G0 = d
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if C != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l1))+v(k[4])))
	if n == 512 {
		goto a
	}
	if n == 1024 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = D
	o = 0
	Fn52178(m, 3566, o, d+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	f = o
b:
	m.G0 = d + 48
	return f
a:
	if l3 == 0 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	G = *I(p.Add(a, v(u(l3))+24))
	if F == G {
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = K
	q = 0
	Fn52178(m, 1582, q, d)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		f = q
		goto b
	}
c:
	return 0
d:
	N = *I(p.Add(a, v(u(l1))+12))
	c = Fn9693(m, 160, N, 9685386)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if c == 0 {
		f = c
		goto b
	}
	r = d + 40
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	T = *J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = T
	P = 12
	U = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 8))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	s = 15060140
	*I(p.Add(a, v(u(c))+44)) = s
	g = 0
	*B(p.Add(a, v(u(c))+40)) = b(g)
	*I(p.Add(a, v(u(c))+36)) = g
	*I(p.Add(a, v(u(c))+32)) = s
	*I(p.Add(a, v(u(c))+28)) = g
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	Q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(Q)
	R = 256
	*H(p.Add(a, v(u(c))+96)) = h(R)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	l = 1
	*B(p.Add(a, v(u(c))+76)) = b(l)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(l)
	*J(p.Add(a, v(u(c))+56)) = e
	S = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if S&4096 != 0 {
		goto e
	}
	t = 3
f:
	*I(p.Add(a, v(u(c))+52)) = t
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = y
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = z
	w = 1
	*I(p.Add(a, v(u(c))+136)) = w
	*B(p.Add(a, v(u(c))+132)) = b(w)
	x = 0
	*I(p.Add(a, v(u(c))+128)) = x
	*I(p.Add(a, v(u(c))+112)) = x
	*I(p.Add(a, u(c))) = 10103192
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = z
	f = c
	goto b
e:
	t = l
	goto f
}
func Fn20560(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, d, c, s, k, t, w, e, x, f, y, g, z, l, h i
	var n, A, C, D, E, F, G, H, o, J, q i
	var K j
	_, _, _, _ = w, y, G, J
	r = m.G0
	b = r - 16
	m.G0 = b
	d = 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 316
	*I(p.Add(a, v(u(b))+8)) = 509096
	c = l0 + 6408 + d*28
	*I(p.Add(a, v(u(b))+4)) = c
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if s&15 != 0 {
		goto b
	}
	k = 0
	t = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(k), base.Ui32(i(10))))
	if t == k {
		goto c
	}
b:
	w = Fn9547(m, c, 0)
	a = m.M
c:
	e = l0 + d*248
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	f = *I(p.Add(a, v(u(e))+4))
	y = base.B2i32(f < 0)
	if f < 0 {
		goto d
	}
	g = f
e:
	if g == 0 {
		goto f
	}
	z = *I(p.Add(a, v(u(e))+8))
	if f < 0 {
		goto g
	}
	l = e + 8
h:
	h = l
	n = g << 2
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	m.T0[D].(func(*base.Module, i, i))(m, l1, A)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto j
	}
	o = n + -4
	if o != 0 {
		h = h + 4
		n = o
		goto i
	}
f:
	J = Fn9550(m, c)
	a = m.M
	q = d + 1
	if q != 8 {
		d = q
		goto a
	}
	m.G0 = b + 16
	return
d:
	g = x
	goto e
g:
	l = z
	goto h
j:
	F = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	G = Fn12971(m, b+4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto k
	}
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
k:
	return
}
func Fn20623(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, w, c, x, e, l, n, o, f, q, y, d, r, b, z, A i
	var B, C, D, E, F, G, J, K, L, N, g, s, O, P, t i
	_, _ = C, G
	j = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	x = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 2))) = h(x)
	*I(p.Add(a, v(u(c))+4)) = 10213808
	*I(p.Add(a, v(u(c))+8)) = j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6944, 4)))
	if e == j {
		goto b
	}
	*I(p.Add(a, v(u(c))+8)) = e
b:
	*I(p.Add(a, v(u(l1))+v(k[3]))) = c + 4
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l == 0 {
		t = e
		goto c
	}
	n = 0
	o = l
	f = n
	q = n
d:
	y = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(y+f)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if r == 0 {
		g = o
		goto e
	}
	b = *I(p.Add(a, u(d)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	*I(p.Add(a, v(u(b))+4)) = r
	*I(p.Add(a, v(u(d))+4)) = z
	A = *I(p.Add(a, u(b)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	C = m.T0[B].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, u(b)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	G = m.T0[F].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(b))+4))
	L = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, v(u(b))+4)) = L
	*I(p.Add(a, v(u(d))+4)) = K
	N = *I(p.Add(a, v(u(l0))+8))
	g = N
e:
	s = q + 1
	if u(s) < u(g) {
		o = g
		f = f + 4
		q = s
		goto d
	}
	O = *I(p.Add(a, v(u(l1))+v(k[3])))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	t = P
c:
	*I(p.Add(a, v(u(l1))+v(k[3]))) = t
	m.G0 = c + 16
	return
a:
	return
}
func Fn21515(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, c, e, d, o, q, r, s, t, w, x, y, z, A, C, g i
	var D, f, h, E, k, F, G, l i
	var H j
	n = m.G0
	c = n - 160
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		goto c
	}
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(d)
	*I(p.Add(a, v(u(c))+24)) = 128
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+20)) = o
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+12)) = c + 29
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, e, c+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		f = d
		goto b
	}
	w = *I(p.Add(a, v(u(c))+12))
	x = *I(p.Add(a, v(u(c))+16))
	y = Fn21516(m, l0, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		f = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
	f = 1
b:
	h = 1
	E = i(*B(p.Add(a, v(u(c))+28)))
	if E != h {
		goto d
	}
	k = 0
	*I(p.Add(a, v(u(c))+24)) = k
	*B(p.Add(a, v(u(c))+28)) = b(k)
	F = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, F)
	a = m.M
d:
	if f == 0 {
		l = h
		goto e
	}
c:
	G = *I(p.Add(a, u(l0)))
	l = base.B2i32(G == 0)
e:
	m.G0 = c + 160
	return l
a:
	A = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if C != 1 {
		goto f
	}
	g = 0
	*I(p.Add(a, v(u(c))+24)) = g
	*B(p.Add(a, v(u(c))+28)) = b(g)
	D = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, D)
	a = m.M
f:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	return 0
}
func Fn22123(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, k, l, c, n, o, q, r, d, s, t, w, x, y i
	var z, A, C, D, E, F i
	var e, f, G j
	_, _, _, _, _, _ = k, q, w, z, C, E
	g = m.G0
	b = g - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 1))))
	if h != 1 {
		goto c
	}
	k = Fn28764(m, l1, 1080877, 9)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	c = *I(p.Add(a, v(u(l0))+120))
	if c == 0 {
		goto d
	}
	e = 4294967612
	*J(p.Add(a, v(u(b))+20)) = e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 300, 4)))
	*J(p.Add(a, v(u(b))+8)) = e
	q = m.T0[o].(func(*base.Module, i, i, i, i) i)(m, c, b+8, 2, b+28)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	d = *I(p.Add(a, v(u(l0))+124))
	if d == 0 {
		goto e
	}
	f = 4294967612
	*J(p.Add(a, v(u(b))+20)) = f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 300, 4)))
	*J(p.Add(a, u(b))) = f
	w = m.T0[t].(func(*base.Module, i, i, i, i) i)(m, d, b, 2, b+28)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	y = *I(p.Add(a, v(u(b))+28))
	if y != 0 {
		goto f
	}
	z = Fn28764(m, l1, 1081039, 9)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto b
	}
a:
	return
f:
	C = Fn28764(m, l1, 1508659, 4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	G = j(*I(p.Add(a, v(u(b))+28)))
	E = Fn28766(m, l1, G)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22183(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, s, t, c, w, x, e, y, f, g, z, A, k, C, d i
	var D, E, l, F, G, K, L, n, N, O, P i
	var o j
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))) = l1
	*I(p.Add(a, v(u(l0))+8)) = s
	c = *I(p.Add(a, v(u(l0))+12))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 4)))
	x = *I(p.Add(a, v(u(c))+248))
	if x != 0 {
		goto b
	}
	e = 1
c:
	y = *I(p.Add(a, v(u(c))+260))
	f = e * y
	*I(p.Add(a, v(u(l0))+20)) = f
	g = Fn52159(m, l0+112, 0, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	A = *I(p.Add(a, v(u(l0))+116))
	k = i(u(A+31)>>3) & 536870908
	if k == 0 {
		goto e
	}
	C = *I(p.Add(a, v(u(l0))+112))
	base.MemoryFill(m, C, i(0), k)
e:
	d = 0
	*B(p.Add(a, v(u(l0))+108)) = b(d)
	*H(p.Add(a, v(u(l0))+32)) = h(d)
	D = *I(p.Add(a, v(u(l0))+12))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 248, 4)))
	*B(p.Add(a, v(u(l0))+17)) = b(base.B2i32(E != d))
	l = *I(p.Add(a, v(u(l0))+4))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 380, 4)))
	K = m.T0[G].(func(*base.Module, i) i)(m, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+64)) = 7
	*J(p.Add(a, v(u(l0))+36)) = -1
	*B(p.Add(a, v(u(l0))+16)) = b(K)
	n = 0
	*I(p.Add(a, v(u(l0))+52)) = n
	o = 0
	*J(p.Add(a, v(u(l0))+92)) = o
	*B(p.Add(a, v(u(l0))+74)) = b(n)
	*J(p.Add(a, v(u(l0))+44)) = 3
	*J(p.Add(a, v(u(l0))+100)) = o
	*I(p.Add(a, v(u(l0))+84)) = -1
	N = *I(p.Add(a, v(u(l0))+8))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 304, 4)))
	*I(p.Add(a, v(u(l0))+68)) = P
d:
	return g
a:
	return 0
b:
	e = w
	goto c
}
func Fn22506(m *base.Module, l0 int32, l1 int32, l2 int32) float32 {
	a := m.M
	var k, c, C, e, l, n, D, E, o, G, H i
	var q j
	var r, K, g, s, t, w, h, x, y, b, d, z, A f
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = k + -1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 96, 8)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	if e == 0 {
		goto d
	}
	r = *F(p.Add(a, base.MemoryEA(m, v(u(e+c<<2)), 0, 4)))
	if base.F32_ne(r, f(-1)) != 0 {
		g = r
		goto e
	}
d:
	l = *I(p.Add(a, v(u(l1))+60))
	if l == 0 {
		goto b
	}
	n = c << 2
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l+n)), 0, 4)))
	if D == 0 {
		goto b
	}
	K = *F(p.Add(a, base.MemoryEA(m, v(u(e+n)), 0, 4)))
	g = K
e:
	if base.F32_ne(g, f(-1)) != 0 {
		b = g
		goto a
	}
	E = *I(p.Add(a, v(u(l1))+60))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(E+c<<2)), 0, 4)))
	if o != 0 {
		goto f
	}
	s = f(-1)
g:
	b = s
a:
	d = base.F32_mul(base.F32_convert_i64_u(q), f(0.01))
	if base.F32_lt(d, b) != 0 {
		A = b
		goto c
	}
	if u(k) < 2 {
		goto h
	}
	return base.F32_sub(d, base.F32_mul(base.F32_div(base.F32_convert_i32_u(l2+-1), base.F32_convert_i32_u(c)), base.F32_sub(d, b)))
b:
	G = i(*B(p.Add(a, v(u(l1))+8)))
	if G&1 != 0 {
		b = f(1)
		goto a
	}
	t = f(1)
	w = base.F32_div(base.F32_convert_i64_u(q), f(10))
	if base.F32_lt(w, t) != 0 {
		goto i
	}
	h = w
j:
	x = f(10)
	if base.F32_lt(h, x) != 0 {
		goto k
	}
	y = x
l:
	b = y
	goto a
f:
	s = base.F32_convert_i32_u(o)
	goto g
i:
	h = t
	goto j
k:
	y = h
	goto l
c:
	return A
h:
	H = i(*B(p.Add(a, v(u(l1))+8)))
	if H&1 != 0 {
		goto m
	}
	z = d
n:
	A = z
	goto c
m:
	z = f(1)
	goto n
}
func Fn23136(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, c, s, t, w, d, x, j, y, f, g, h, l, n, z, A i
	var C, D, e, o, E, q, F, G, H i
	_ = A
	r = m.G0
	c = r - 208
	m.G0 = c
	switch l0 + -146 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	default:
	}
	if l0 == 131 {
		goto i
	}
f:
	d = c + 80
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(x)
	j = l0 + -120
	if 89 < u(j) {
		goto j
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j<<2)), 11141184, 4)))
	f = d
	g = y
	h = 127
k:
	if h == 0 {
		goto l
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(l)
	n = 1
	if l != 0 {
		f = f + n
		g = g + n
		h = h + -1
		goto k
	}
c:
	C = i(*B(p.Add(a, u(d))))
	if C == 0 {
		goto m
	}
	D = Fn9471(m, d, 276951)
	a = m.M
	if D != 0 {
		goto d
	}
m:
	e = 0
n:
	o = d + e
	if 127 == e {
		goto o
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[5]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(E)
	q = e + 1
	if q != 14 {
		e = q
		goto n
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = d
	*I(p.Add(a, u(c))) = l0
	Fn52178(m, 1015, 0, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = c + 208
	return
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = l1
	Fn52178(m, 1031, 0, c+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 149
	Fn52178(m, 1213, 0, c+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 148
	Fn52178(m, 1207, 0, c+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 146
	Fn52178(m, 1205, 0, c+16)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	return
j:
	A = Fn9475(m, l0, d, 128)
	a = m.M
	goto c
l:
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(z)
	goto c
o:
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(F)
	goto d
}
func Fn23900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var o, b, d, q, C, D, e, f, g, r, s, t, w, x, h, E i
	var c, F, j, k, l, G, H, J, y, K, L, N, O, P, n, z i
	var A, Q i
	_ = N
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if o == 0 {
		goto f
	}
	b = o
	d = l0 + 48
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 192, 4)))
	if C != l2 {
		goto b
	}
	D = *I(p.Add(a, v(u(q))+188))
	e = 0
	if l2 == e {
		h = e
		goto d
	}
	f = D
	g = l1
	r = l2
h:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if s != t {
		goto i
	}
	w = 1
	x = r + -1
	if x != 0 {
		f = f + w
		g = g + w
		r = x
		goto h
	}
	h = e
d:
	if b == l6 {
		goto b
	}
	if h != 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if E != 1 {
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 224, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	j = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 224, 4))) = j
	*I(p.Add(a, v(u(c))+100)) = j
	if l5 == j {
		goto c
	}
	k = *I(p.Add(a, v(u(c))+8))
	l = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = l
	if l != 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6432, 4))) = k
c:
	G = *I(p.Add(a, v(u(l0))+56))
	Fn23142(m, l0, G, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l6 != 0 {
		goto e
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1676, 4)))
	if J == 0 {
		goto e
	}
	y = *I(p.Add(a, v(u(b))+4))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 260, 4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, y, 27)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	Fn23918(m, l0, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = d
k:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if z != 0 {
		b = z
		d = n
		goto g
	}
f:
	if l6 != 0 {
		goto l
	}
	A = 0
	Fn23896(m, l0, A, l3, l4, A)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
l:
	return
b:
	n = b + 8
	goto k
i:
	h = s - t
	goto d
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = k
	goto c
a:
	return
}
func Fn24260(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d i
	var b j
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))) = c
	*I(p.Add(a, v(u(l0))+108)) = c
	b = 0
	*J(p.Add(a, v(u(l0))+100)) = b
	*I(p.Add(a, v(u(l0))+96)) = l1
	*I(p.Add(a, v(u(l0))+92)) = c
	*J(p.Add(a, v(u(l0))+84)) = b
	*I(p.Add(a, v(u(l0))+80)) = l1
	*I(p.Add(a, v(u(l0))+76)) = c
	*J(p.Add(a, v(u(l0))+68)) = b
	*I(p.Add(a, v(u(l0))+64)) = l1
	*I(p.Add(a, v(u(l0))+60)) = c
	*J(p.Add(a, v(u(l0))+52)) = b
	*I(p.Add(a, v(u(l0))+48)) = l1
	*I(p.Add(a, v(u(l0))+44)) = c
	*J(p.Add(a, v(u(l0))+36)) = b
	*I(p.Add(a, v(u(l0))+32)) = l1
	*I(p.Add(a, v(u(l0))+28)) = c
	*J(p.Add(a, v(u(l0))+20)) = b
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+12)) = c
	*J(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, u(l0))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4))) = c
	*I(p.Add(a, v(u(l0))+116)) = l0 + 112
	d = 14814388
	*I(p.Add(a, v(u(l0))+112)) = d
	*J(p.Add(a, v(u(l0))+124)) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+132)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+140)), 0, 8))) = b
	*I(p.Add(a, v(u(l0))+152)) = l0 + 148
	*I(p.Add(a, v(u(l0))+148)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+168)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+176)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+184)), 0, 8))) = b
	return l0
}
func Fn25045(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, k, l, h, n, e, o, q, r, d, c, s, f, t, w, x i
	var b, y, z, A i
	var C j
	g = m.G0
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 1))))
	if k != 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(l0))+60))
	if l == 0 {
		goto a
	}
	h = l0 + 12
	n = *I(p.Add(a, v(u(l0))+20))
	e = *I(p.Add(a, v(u(l0))+16))
	if u(n-e) < 8 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+16)) = e + 8
	d = e
e:
	if d == 0 {
		goto a
	}
	C = *J(p.Add(a, v(u(l0))+56))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = base.I64_rotl(C, j(32))
	c = *I(p.Add(a, v(u(l0))+52))
	s = *I(p.Add(a, v(u(l0))+20))
	f = *I(p.Add(a, v(u(l0))+16))
	if u(s-f) < 8 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+16)) = f + 8
	b = f
g:
	if b != 0 {
		goto h
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = 0
a:
	*I(p.Add(a, v(u(l0))+60)) = 0
c:
	return 0
d:
	o = Fn52150(m, h, 8)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		d = o
		goto e
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
f:
	t = Fn52150(m, h, 8)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		b = t
		goto g
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = d
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(c))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = b
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(c))+8)) = A + 1
	goto a
}
func Fn25485(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, o, f, q, c, r, s, d, g, t, w, h, x, y, z i
	var A, C, e, j, D, k i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 524, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if l != n {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	if o == 0 {
		goto b
	}
	f = 0
	Fn52178(m, 3954, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
b:
	c = Fn25480(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	return 0
a:
	return 0
c:
	s = *I(p.Add(a, v(u(l1))+520))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 520, 4))) = s
	d = 0
	*B(p.Add(a, v(u(c))+288)) = b(d)
	*B(p.Add(a, v(u(c))+280)) = b(d)
	*J(p.Add(a, v(u(c))+268)) = 0
	g = *I(p.Add(a, v(u(l1))+524))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 524, 4))) = g
	t = *I(p.Add(a, v(u(l1))+468))
	*I(p.Add(a, v(u(c))+468)) = t
	*I(p.Add(a, v(u(l1))+520)) = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1016, 4)))
	h = w + 1
	*I(p.Add(a, v(u(l0))+1016)) = h
	*I(p.Add(a, v(u(c))+372)) = h
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 256, 4)))
	*I(p.Add(a, v(u(c))+256)) = y
	*I(p.Add(a, v(u(c))+276)) = c
	z = *I(p.Add(a, v(u(c))+236))
	A = Fn20750(m, z, c+256)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		k = d
		goto d
	}
	e = *I(p.Add(a, v(u(l0))+72))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 532, 4))) = e
	j = l0 + 72
	if e == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 536, 4))) = c + 532
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 536, 4))) = j
	D = 1
	*B(p.Add(a, v(u(c))+288)) = b(D)
	k = c
d:
	return k
}
func Fn26714(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, k, l, n, o, q, r, s, t, w, x i
	var y, z, A, B, C, D, E, F i
	var c, G j
	_, _, _ = t, x, z
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if -1 < e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if -1 < f {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = h
	*I(p.Add(a, v(u(l1))+12)) = g
	k = *I(p.Add(a, v(u(l0))+8))
	l = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l0))+8)) = l
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = r
	*I(p.Add(a, v(u(l1))+8)) = k
	*I(p.Add(a, u(l1))) = n
	*I(p.Add(a, v(u(l1))+16)) = q
b:
	m.G0 = b + 32
	return
a:
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = c
	s = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+8)) = s
	t = Fn26775(m, b+8, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	x = Fn26775(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	z = Fn26775(m, l1, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	E = *I(p.Add(a, v(u(b))+12))
	if -1 < E {
		goto b
	}
	F = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, F)
	a = m.M
	goto b
c:
	return
d:
	B = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if -1 < C {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	Fn9058(m, D)
	a = m.M
e:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto c
}
func Fn26716(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, k, l, n, o, q, r, s, t, w, x i
	var y, z, A, B, C, D, E, F i
	var c, G j
	_, _, _ = t, x, z
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if -1 < e {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if -1 < f {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = h
	*I(p.Add(a, v(u(l1))+12)) = g
	k = *I(p.Add(a, v(u(l0))+8))
	l = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l0))+8)) = l
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = r
	*I(p.Add(a, v(u(l1))+8)) = k
	*I(p.Add(a, u(l1))) = n
	*I(p.Add(a, v(u(l1))+16)) = q
b:
	m.G0 = b + 32
	return
a:
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = c
	s = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+8)) = s
	t = Fn26776(m, b+8, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	x = Fn26776(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	z = Fn26776(m, l1, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	E = *I(p.Add(a, v(u(b))+12))
	if -1 < E {
		goto b
	}
	F = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, F)
	a = m.M
	goto b
c:
	return
d:
	B = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if -1 < C {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	Fn9058(m, D)
	a = m.M
e:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto c
}
func Fn26874(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, c, r, g, s, t, j, w, x, y, l, z, A, d, n, C i
	var D, e, E, f, F, h, G, H, J, K, L, N, o, O, P, Q i
	_, _, _, _, _, _ = w, z, F, H, L, P
	q = m.G0
	c = q - 16
	m.G0 = c
	r = 96
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(r)
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	t = *I(p.Add(a, v(u(l0))+4))
	j = l2<<1 + t + 2
	if u(j) <= u(s) {
		l = g
		goto c
	}
	w = Fn28751(m, l0, j, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, k[6]))
	l = y
c:
	z = Fn28767(m, l0, c+15, 1, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l2 == 0 {
		goto d
	}
	d = l1
e:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 108, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	e = m.T0[D].(func(*base.Module, i, i) i)(m, g, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = 1
	F = base.B2i32(u(f) < u(e))
	if u(f) < u(e) {
		goto f
	}
	h = f
g:
	if n != 96 {
		goto b
	}
	if u(f) < u(e) {
		goto b
	}
	G = *I(p.Add(a, k[6]))
	H = Fn28767(m, l0, c+15, 1, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	K = *I(p.Add(a, k[6]))
	L = Fn28767(m, l0, d, h, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = d + h
	if u(o) < u(l1+l2) {
		d = o
		goto e
	}
d:
	O = *I(p.Add(a, k[6]))
	P = Fn28767(m, l0, c+15, 1, O)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		m.G0 = c + 16
		return
	}
a:
	return
f:
	h = e
	goto g
}
func Fn27377(m *base.Module, l0 int32, l1 int32) int32 {
	var y u
	a := m.M
	var z, f, A, C, g, D, h, E, F, G, H, n, j, J, K, r i
	var L, l, N, O, c, P, s, Q, R, T, d, t, e, V, w, o i
	var x, q, W, X, Y i
	_, _, _ = A, P, X
	z = m.G0
	f = z - 16
	m.G0 = f
	if l1 == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
d:
	A = Fn9563(m, 17906928, 0)
	a = m.M
	C = *I(p.Add(a, base.MemoryEA(m, 0, 17906964, 4)))
	g = Fn9646(m, f+4, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	h = Fn27360(m, C, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < F {
		goto e
	}
	G = *I(p.Add(a, u(g)))
	H = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
e:
	n = 1
	if h == 0 {
		d = n
		goto a
	}
	if l1 == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 1
f:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	if J != 0 {
		d = n
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	if K != 0 {
		d = n
		goto a
	}
	r = 1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 44, 4)))
	if L != r {
		d = r
		goto a
	}
	l = 0
	*I(p.Add(a, v(u(j))+44)) = l
	N = *I(p.Add(a, k[7]))
	O = m.G0
	c = O - 16
	m.G0 = c
	P = *I(p.Add(a, u(h)))
	Fn27381(m, c+4, N, h)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(c))+4)) = l
	if s == l {
		goto g
	}
	Fn27363(m, c+8, s)
	a = m.M
g:
	m.G0 = c + 16
	Q = 0
	R = *I(p.Add(a, k[7]))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 20, 4)))
	*B(p.Add(a, k[8])) = b(base.B2i32(T != Q))
	d = l
a:
	t = 17906928
h:
	y++
	if y&16383 == 0 {
		base.SpinRelax()
	}
	e = *I(p.Add(a, base.MemoryEA(m, 17906928, 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, 17906928, 4, 4)))
	w = 0
	o = e & 2147483647
	if o == 1 {
		goto i
	}
	x = e + -1
j:
	if o == 2147483647 {
		goto k
	}
	q = x
l:
	W = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, t, i(0), 4))), base.Ui32(e), base.Ui32(q)))
	if e != W {
		goto h
	}
	if q != 0 {
		goto c
	}
	if V != 0 {
		goto m
	}
	if -1 < e {
		goto c
	}
m:
	X = Fn9368(m, t, o)
	a = m.M
c:
	m.G0 = f + 16
	return d
b:
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	x = w
	goto j
k:
	q = w
	goto l
n:
	return 0
}
func Fn27450(m *base.Module, l0 int32) {
	a := m.M
	var q, g, r, H, s, h, c, t, j, w, J, x, K, L, N, O i
	var P, Q, R, S, T, U, y, V, e, z, A, C, k, D, W, d i
	var E, X, f, Y, Z, l, F, aa, n, G, o, ab, ac i
	_ = L
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if q == 0 {
		goto c
	}
	g = q
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 100, 4))) = 0
	r = *I(p.Add(a, u(g)))
	if r != 0 {
		g = r
		goto d
	}
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if H == 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+24))
	if s == 0 {
		goto b
	}
	h = 0
	c = h
	t = s
	j = h
	w = h
e:
	J = *I(p.Add(a, v(u(l0))+32))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(J+c)), 0, 4)))
	if x == 0 {
		n = t
		goto f
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	L = Fn13846(m, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(l0))+32))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+c)), 0, 4)))
	Fn27324(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+32))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+c)), 0, 4)))
	Fn27325(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, v(u(l0))+32))
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(U+c)), 0, 4))) = y
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	e = V + j
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if z == y {
		goto g
	}
	A = 0
	C = z
	k = A
	D = A
h:
	W = *I(p.Add(a, v(u(e))+4))
	d = W + k
	E = d + 16
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if X != 1 {
		l = C
		goto i
	}
	f = 0
	*B(p.Add(a, u(E))) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = f
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9058(m, Y)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4))) = f
	*I(p.Add(a, u(d))) = f
	Z = *I(p.Add(a, v(u(e))+8))
	l = Z
i:
	F = D + 1
	if u(F) < u(l) {
		C = l
		k = k + 36
		D = F
		goto h
	}
	*I(p.Add(a, v(u(e))+8)) = 0
g:
	aa = *I(p.Add(a, v(u(l0))+24))
	n = aa
f:
	G = w + 1
	if u(G) < u(n) {
		c = c + 4
		t = n
		j = j + 104
		w = G
		goto e
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = 0
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = o
	*I(p.Add(a, v(u(l0))+40)) = o
	*I(p.Add(a, v(u(l0))+64)) = 14814388
	*I(p.Add(a, v(u(l0))+68)) = l0 + 64
	ab = m.G1
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+384)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 6244, 4))) = o
	return
a:
	return
}
func Fn27730(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v u
	a := m.M
	var w, d, x, y, z, A, C, g, D, h, E, F, G, H, J, K i
	var j, c, L, l, e, n, f, N, O, o, P, q, Q, R, S, T i
	var r, V, s, W, X, Y, t i
	_, _, _, _, _, _ = y, G, H, O, R, X
	w = m.G0
	d = w - 512
	m.G0 = d
	x = *I(p.Add(a, base.MemoryEA(m, 0, 17708032, 4)))
	if x != 0 {
		goto e
	}
	y = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17901532, 4)))
	A = Fn16049(m, d, 2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = Fn52209(m, z, A, 24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, k[10])) = g
	if g == 0 {
		goto f
	}
e:
	h = Fn16046(m, 17823484, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818892, 1))))
	if F != 1 {
		goto g
	}
	G = Fn9550(m, 17820852)
	a = m.M
	if h == 0 {
		goto h
	}
	H = Fn9563(m, 17823484, 0)
	a = m.M
	J = *I(p.Add(a, base.MemoryEA(m, 0, 17823524, 4)))
	Fn16028(m, J+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = 17823484
i:
	v++
	if v&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, 17823484, 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, 17823484, 4, 4)))
	l = 0
	e = c & 2147483647
	if e == 1 {
		goto j
	}
	n = c + -1
k:
	if e == 2147483647 {
		goto l
	}
	f = n
m:
	N = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4))), base.Ui32(c), base.Ui32(f)))
	if c != N {
		goto i
	}
	if f != 0 {
		goto c
	}
	if L != 0 {
		goto n
	}
	if -1 < c {
		goto c
	}
n:
	O = Fn9368(m, j, e)
	a = m.M
c:
	o = 17820852
	P = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if P&15 != 0 {
		goto o
	}
	q = 0
	Q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(4), 4))), base.Ui32(q), base.Ui32(i(10))))
	if Q == q {
		goto b
	}
o:
	R = Fn9547(m, o, 0)
	a = m.M
b:
	Y = 0
	*B(p.Add(a, k[9])) = b(Y)
f:
	t = 1
p:
	m.G0 = d + 512
	return t
d:
	t = 0
	goto p
a:
	return 0
g:
	if h == 0 {
		goto d
	}
	goto b
h:
	S = Fn16047(m, 17823484, 2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = 17820852
	V = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if V&15 != 0 {
		goto q
	}
	s = 0
	W = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(4), 4))), base.Ui32(s), base.Ui32(i(10))))
	if W == s {
		goto r
	}
q:
	X = Fn9547(m, r, 0)
	a = m.M
r:
	if S != 0 {
		goto b
	}
	goto d
j:
	n = l
	goto k
l:
	f = l
	goto m
}
func Fn27731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var w u
	a := m.M
	var x, d, y, h, z, A, C, D, j, E, l, F, G, H, J, K i
	var L, n, c, N, o, e, q, f, O, P, r, Q, s, R, S, T i
	var V, t, W, v, X, Y, Z, g i
	_, _, _, _, _, _ = z, H, J, P, S, Y
	x = m.G0
	d = x - 512
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17708036, 4)))
	if y != 0 {
		goto f
	}
	h = 1
	z = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17901532, 4)))
	C = Fn16049(m, d, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = Fn52209(m, A, C, 24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, k[12])) = j
	if j == 0 {
		g = h
		goto c
	}
f:
	l = Fn16046(m, 17823484, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818893, 1))))
	if G != 1 {
		goto g
	}
	H = Fn9550(m, 17820852)
	a = m.M
	if l == 0 {
		goto h
	}
	J = Fn9563(m, 17823484, 0)
	a = m.M
	K = *I(p.Add(a, base.MemoryEA(m, 0, 17823524, 4)))
	Fn16028(m, K+944)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = 17823484
i:
	w++
	if w&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, 17823484, 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, 17823484, 4, 4)))
	o = 0
	e = c & 2147483647
	if e == 1 {
		goto j
	}
	q = c + -1
k:
	if e == 2147483647 {
		goto l
	}
	f = q
m:
	O = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), base.Ui32(c), base.Ui32(f)))
	if c != O {
		goto i
	}
	if f != 0 {
		goto d
	}
	if N != 0 {
		goto n
	}
	if -1 < c {
		goto d
	}
n:
	P = Fn9368(m, n, e)
	a = m.M
d:
	r = 17820852
	Q = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if Q&15 != 0 {
		goto o
	}
	s = 0
	R = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(4), 4))), base.Ui32(s), base.Ui32(i(10))))
	if R == s {
		goto b
	}
o:
	S = Fn9547(m, r, 0)
	a = m.M
b:
	Z = 0
	*B(p.Add(a, k[11])) = b(Z)
	g = 1
c:
	m.G0 = d + 512
	return g
a:
	return 0
e:
	g = 0
	goto c
g:
	if l == 0 {
		goto e
	}
	goto b
h:
	T = Fn16047(m, 17823484, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = 17820852
	W = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if W&15 != 0 {
		goto p
	}
	v = 0
	X = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, t, i(4), 4))), base.Ui32(v), base.Ui32(i(10))))
	if X == v {
		goto q
	}
p:
	Y = Fn9547(m, t, 0)
	a = m.M
q:
	if T != 0 {
		goto b
	}
	goto e
j:
	q = o
	goto k
l:
	f = o
	goto m
}
func Fn28160(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, w, g, h, x, y, z, A, C, D, E, F, k, l, G, J i
	var K, L, n, c, d, e, N, O, f, P, Q, R, o, S, T, U i
	var q, V, W, X, Y, r, Z, aa, s, ab, ac i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 2))))
	h = w + i(u(g)>>3)
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	y = i(j(x) | j(i(1)<<(uint(g&7)%32)))
	*B(p.Add(a, u(h))) = b(y)
	z = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 376, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		return
	}
	if C == 0 {
	} else {
		E = *I(p.Add(a, v(u(l0))+340))
		F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
		k = i(*H(p.Add(a, v(u(l1))+104)))
		l = F + i(u(k)>>3)
		G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
		J = i(j(G) | j(i(1)<<(uint(k&7)%32)))
		*B(p.Add(a, u(l))) = b(J)
	}
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 364, 4)))
	if L == 0 {
	} else {
		n = 0
		c = n
		d = n
		for {
			e = i(1) << (uint(c&7) % 32)
			N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 4)))
			O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 4)))
			f = i(u(c) >> 3)
			P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+f)), 0, 1))))
			if e&P == 0 {
			} else {
				Q = *I(p.Add(a, v(u(l0))+340))
				R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
				o = R + f
				S = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
				T = i(j(S) | j(e))
				*B(p.Add(a, u(o))) = b(T)
				U = *I(p.Add(a, v(u(l0))+48))
				q = *I(p.Add(a, base.MemoryEA(m, v(u(U+d)), 0, 4)))
				V = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 132, 4)))
				if V == 0 {
				} else {
					W = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 136, 1))))
					if W&1 != 0 {
					} else {
						X = *I(p.Add(a, v(u(l0))+344))
						Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
						r = Y + f
						Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
						aa = i(j(Z) | j(e))
						*B(p.Add(a, u(r))) = b(aa)
					}
				}
			}
			s = c + 1
			ab = *I(p.Add(a, u(l0)))
			ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 364, 4)))
			if u(s) < u(ac) {
				c = s
				d = d + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn28207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, o, q, r, d, s, t, w, e, f, g, b, x, y, z, A i
	var C, D, E, F, G, K, L, N, O, h, P i
	var c, Q, k, R, l, S j
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 372, 4)))
	if o == 0 {
		goto d
	}
	q = m.G1
	c = 0
e:
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	k = j(1) << (uint(c) % 64)
	if Q&k == 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	d = r + base.I32_wrap_i64(c)*112
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(q+384)), 0, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 1394, 1))))
	if w&1 != 0 {
		goto f
	}
	e = 12
g:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 4)))
	if f == 0 {
		goto b
	}
	g = f * 24
	b = s
h:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+18)), 0, 1))))
	if x&4 == 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 100, 4)))
	C = m.T0[A].(func(*base.Module, i, i) i)(m, l1, y)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	if C == 0 {
		goto a
	}
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 2))))
	F = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 308, 4)))
	K = m.T0[G].(func(*base.Module, i) i)(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 88, 4)))
	O = base.I32_div_u_s(E, N)
	if u(l2) <= u(O) {
		goto a
	}
	R = *J(p.Add(a, v(u(l0))+104))
	*J(p.Add(a, v(u(l0))+104)) = R & (k ^ -1)
a:
	h = g + -24
	if h != 0 {
		g = h
		b = b + 24
		goto h
	}
b:
	l = c + 1
	P = *I(p.Add(a, u(l0)))
	S = j(*U(p.Add(a, base.MemoryEA(m, v(u(P)), 372, 4))))
	if v(l) < v(S) {
		c = l
		goto e
	}
d:
	return
f:
	e = 16
	goto g
c:
	return
}
func Fn29065(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, c, n, o, e, q, r, s, f, t, w, g, x, y, z, d i
	var A, C, D, h, E, F, k, G i
	var H j
	l = m.G0
	c = l - 160
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 72, 4)))
	if o == 3 {
		goto b
	}
	e = 120
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = e
	*I(p.Add(a, v(u(c))+16)) = e
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(q)
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+20)) = r
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 103, 1))))
	*I(p.Add(a, v(u(c))+12)) = c + 32
	f = 878768
	if s != 1 {
		d = f
		goto c
	}
	t = *I(p.Add(a, u(l2)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	g = m.T0[w].(func(*base.Module, i, i) i)(m, l2, c+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 0 {
		d = f
		goto c
	}
	y = Fn11009(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = y
c:
	*I(p.Add(a, v(u(c))+4)) = d
	*I(p.Add(a, u(c))) = l1
	Fn52178(m, 1525, 0, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	F = i(*B(p.Add(a, v(u(c))+28)))
	if F != 1 {
		goto b
	}
	k = 0
	*I(p.Add(a, v(u(c))+24)) = k
	*B(p.Add(a, v(u(c))+28)) = b(k)
	G = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, G)
	a = m.M
b:
	m.G0 = c + 160
	return
a:
	C = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if D != 1 {
		goto d
	}
	h = 0
	*I(p.Add(a, v(u(c))+24)) = h
	*B(p.Add(a, v(u(c))+28)) = b(h)
	E = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, E)
	a = m.M
d:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	return
}
func Fn29350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, e, z, A, c, C, D, E, F, G, o, d, f, g, H, J i
	var K, q, L, r, h, k, l, s, t, N, O, n, w, P, x, Q i
	var R, S, T, U i
	var V j
	_, _ = Q, T
	y = m.G0
	e = y - 16
	m.G0 = e
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = Fn30374(m, e+4, z, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn30375(m, D, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = 0
	d = G
	f = o
	g = o
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if d == H {
		goto d
	}
	J = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, v(u(c))+4))
	q = Fn30376(m, J, K, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	r = d + 24
	h = 1
	k = q ^ h | f
	l = g | q
	if l&h == 0 {
		d = r
		f = k
		g = l
		goto c
	}
	if k&1 == 0 {
		d = r
		f = k
		g = l
		goto c
	}
	t = h
e:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if 245 < u((N+-58)&255) {
		goto f
	}
	O = 48
	*B(p.Add(a, u(l2))) = b(O)
f:
	n = 0
	if t&1 == n {
		x = n
		goto g
	}
	w = n
h:
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 9, 1))) = b(P)
	x = w
g:
	Q = Fn30377(m, c)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		m.G0 = e + 16
		return x
	}
b:
	S = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	T = Fn30377(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
a:
	return 0
d:
	s = 1
	if g&s == 0 {
		w = s
		goto h
	}
	t = f
	goto e
}
func Fn29351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, e, z, A, c, C, D, E, F, G, o, d, f, g, H, J i
	var K, q, L, r, h, k, l, s, t, N, O, n, w, P, x, Q i
	var R, S, T, U i
	var V j
	_, _ = Q, T
	y = m.G0
	e = y - 16
	m.G0 = e
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = Fn30374(m, e+4, z, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn30375(m, D, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = 0
	d = G
	f = o
	g = o
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if d == H {
		goto d
	}
	J = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, v(u(c))+4))
	q = Fn30376(m, J, K, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	r = d + 24
	h = 1
	k = q ^ h | f
	l = g | q
	if l&h == 0 {
		d = r
		f = k
		g = l
		goto c
	}
	if k&1 == 0 {
		d = r
		f = k
		g = l
		goto c
	}
	t = h
e:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if 245 < u((N+-58)&255) {
		goto f
	}
	O = 48
	*B(p.Add(a, u(l2))) = b(O)
f:
	n = 0
	if t&1 == n {
		x = n
		goto g
	}
	w = n
h:
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 9, 1))) = b(P)
	x = w
g:
	Q = Fn30377(m, c)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		m.G0 = e + 16
		return x
	}
b:
	S = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	T = Fn30377(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
a:
	return 0
d:
	s = 1
	if g&s == 0 {
		w = s
		goto h
	}
	t = f
	goto e
}
func Fn29397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, e, F, G, c, H, J, K, L, s, h, N, t, d, f, g i
	var O, P, w, Q, k, x, R, l, y, n, o, q, z, A, S, T i
	var r, C, U, D, V, W, X, Y, Z i
	var aa j
	_, _ = V, Y
	E = m.G0
	e = E - 16
	m.G0 = e
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = Fn29796(m, e+4, F, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	L = m.G0
	s = 16
	h = L - s
	m.G0 = h
	Fn29801(m, J, K, h+15)
	a = m.M
	m.G0 = h + s
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = 0
	d = N
	f = t
	g = t
b:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if d == O {
		goto c
	}
	P = *I(p.Add(a, u(c)))
	w = *I(p.Add(a, v(u(c))+4))
	Q = m.G0
	k = Q - 16
	m.G0 = k
	x = Fn29802(m, P, w, d, k+15)
	a = m.M
	if x != w {
		goto d
	}
	l = 0
e:
	m.G0 = k + 16
	y = d + 24
	n = 1
	o = l ^ n | f
	q = g | l
	if q&n == 0 {
		d = y
		f = o
		g = q
		goto b
	}
	if o&1 == 0 {
		d = y
		f = o
		g = q
		goto b
	}
	A = n
f:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if 245 < u((S+-58)&255) {
		goto g
	}
	T = 48
	*B(p.Add(a, u(l2))) = b(T)
g:
	r = 0
	if A&1 == r {
		D = r
		goto h
	}
	C = r
i:
	U = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 9, 1))) = b(U)
	D = C
h:
	V = Fn29799(m, c)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		m.G0 = e + 16
		return D
	}
	X = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Y = Fn29799(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
a:
	return 0
c:
	z = 1
	if g&z == 0 {
		C = z
		goto i
	}
	A = f
	goto f
d:
	R = Fn29593(m, d, x)
	a = m.M
	l = R ^ 1
	goto e
}
func Fn29398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, e, F, G, c, H, J, K, L, s, h, N, t, d, f, g i
	var O, P, w, Q, k, x, R, l, y, n, o, q, z, A, S, T i
	var r, C, U, D, V, W, X, Y, Z i
	var aa j
	_, _ = V, Y
	E = m.G0
	e = E - 16
	m.G0 = e
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = Fn29796(m, e+4, F, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	L = m.G0
	s = 16
	h = L - s
	m.G0 = h
	Fn29801(m, J, K, h+15)
	a = m.M
	m.G0 = h + s
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = 0
	d = N
	f = t
	g = t
b:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if d == O {
		goto c
	}
	P = *I(p.Add(a, u(c)))
	w = *I(p.Add(a, v(u(c))+4))
	Q = m.G0
	k = Q - 16
	m.G0 = k
	x = Fn29802(m, P, w, d, k+15)
	a = m.M
	if x != w {
		goto d
	}
	l = 0
e:
	m.G0 = k + 16
	y = d + 24
	n = 1
	o = l ^ n | f
	q = g | l
	if q&n == 0 {
		d = y
		f = o
		g = q
		goto b
	}
	if o&1 == 0 {
		d = y
		f = o
		g = q
		goto b
	}
	A = n
f:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if 245 < u((S+-58)&255) {
		goto g
	}
	T = 48
	*B(p.Add(a, u(l2))) = b(T)
g:
	r = 0
	if A&1 == r {
		D = r
		goto h
	}
	C = r
i:
	U = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 9, 1))) = b(U)
	D = C
h:
	V = Fn29799(m, c)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		m.G0 = e + 16
		return D
	}
	X = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Y = Fn29799(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
a:
	return 0
c:
	z = 1
	if g&z == 0 {
		C = z
		goto i
	}
	A = f
	goto f
d:
	R = Fn29593(m, d, x)
	a = m.M
	l = R ^ 1
	goto e
}
func Fn29513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, Q, f, s, t, R, S, T, w, U, V, W, X, Y, c, Z i
	var aa, g, x, n, y, o, d, e, ab, ac, ad, ae, af, ag, z, ah i
	var ai, A, aj, ak, C, D, al, am, E, F, G, h, an, ao, H, K i
	var L, N, ap, aq, O, P, q, ar, as, at, k i
	var r j
	l = 0
	Q = m.G0
	f = Q - 32
	m.G0 = f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	if s == l {
		k = l
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 80, 1))))
	if R != 1 {
		goto e
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	T = *I(p.Add(a, v(u(t))+56))
	if S == T {
		goto b
	}
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 80, 1))))
	if U != 1 {
		goto f
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	W = *I(p.Add(a, v(u(w))+56))
	if V == W {
		goto b
	}
f:
	X = Fn29563(m, l0)
	a = m.M
	if X == 2 {
		goto b
	}
	Y = Fn29563(m, l1)
	a = m.M
	if base.B2i32(Y == 2) == 0 {
		k = l
		goto a
	}
b:
	c = f + 8
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	g = l3 + 32
	x = Fn29563(m, l0)
	a = m.M
	n = base.B2i32(x == 2)
	y = Fn29563(m, l1)
	a = m.M
	o = base.B2i32(y == 2)
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = r
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 192, 4)))
	e = *I(p.Add(a, v(u(g))+188))
	ab = *I(p.Add(a, v(u(g))+164))
	ac = *I(p.Add(a, v(u(g))+168))
	if ab|ac != 0 {
		goto g
	}
	ad = *I(p.Add(a, u(g)))
	if ad != 2 {
		goto h
	}
	*I(p.Add(a, u(c))) = 2
	ae = i(*B(p.Add(a, v(u(g))+153)))
	if ae != 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+4)) = 2
	af = Fn29628(m, e, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = af
	ag = Fn29628(m, d, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = ag
	z = l3 + 40
	ah = Fn29538(m, Z, z)
	a = m.M
	*B(p.Add(a, v(u(c))+8)) = b(ah)
	ai = Fn29538(m, aa, z)
	a = m.M
	A = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))) = b(base.B2i32(d != A))
	*B(p.Add(a, v(u(c))+21)) = b(base.B2i32(e != A))
	*B(p.Add(a, v(u(c))+10)) = b(ai)
c:
	ap = Fn29544(m, l0, l1, c, l2, l3, 0, l5)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 185, 1))))
	if ap == 0 {
		q = 0
		goto j
	}
	P = 1
	q = base.B2i32(s == P) | (O ^ P)
j:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if ar == 0 {
		k = q
		goto a
	}
	as = Fn29544(m, l0, l1, f+20, l2, l3, 1, l5)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	k = q | as&(O^1)
a:
	m.G0 = f + 32
	return k & 1
g:
	G = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 1))) = b(base.B2i32(d == G))
	*B(p.Add(a, v(u(c))+8)) = b(base.B2i32(e == G))
	h = 1
	an = base.B2i32(d == h)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(an)
	ao = base.B2i32(e == h)
	*B(p.Add(a, v(u(c))+9)) = b(ao)
	if d == h {
		goto k
	}
	H = h
l:
	if y == 2 {
		goto m
	}
	K = 1
n:
	*I(p.Add(a, v(u(c))+4)) = K
	if e == h {
		goto o
	}
	L = 1
p:
	if x == 2 {
		goto q
	}
	N = 1
r:
	*I(p.Add(a, u(c))) = N
	goto c
h:
	al = Fn29628(m, e, n)
	a = m.M
	*I(p.Add(a, u(c))) = al
	am = Fn29628(m, d, o)
	a = m.M
	E = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 1))) = b(base.B2i32(d == E))
	*B(p.Add(a, v(u(c))+8)) = b(base.B2i32(e == E))
	*I(p.Add(a, v(u(c))+4)) = am
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(base.B2i32(d == F))
	*B(p.Add(a, v(u(c))+9)) = b(base.B2i32(e == F))
	goto c
i:
	aj = Fn29628(m, d, o)
	a = m.M
	*I(p.Add(a, v(u(c))+4)) = aj
	ak = Fn29628(m, e, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 2
	*I(p.Add(a, v(u(c))+12)) = ak
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 1))) = b(base.B2i32(e != C))
	D = -1
	*B(p.Add(a, v(u(c))+21)) = b(base.B2i32(e != D))
	*B(p.Add(a, v(u(c))+11)) = b(base.B2i32(d != D))
	*B(p.Add(a, v(u(c))+8)) = b(base.B2i32(d != C))
	goto c
k:
	H = 3
	goto l
m:
	K = H
	goto n
o:
	L = 3
	goto p
q:
	N = L
	goto r
d:
	return 0
}
func Fn29528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, Q, f, s, t, R, S, T, w, U, V, W, X, Y, c, Z i
	var aa, g, x, n, y, o, d, e, ab, ac, ad, ae, af, ag, z, ah i
	var ai, A, aj, ak, C, D, al, am, E, F, G, h, an, ao, H, K i
	var L, N, ap, aq, O, P, q, ar, as, at, k i
	var r j
	l = 0
	Q = m.G0
	f = Q - 32
	m.G0 = f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	if s == l {
		k = l
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 80, 1))))
	if R != 1 {
		goto e
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	T = *I(p.Add(a, v(u(t))+56))
	if S == T {
		goto b
	}
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 80, 1))))
	if U != 1 {
		goto f
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	W = *I(p.Add(a, v(u(w))+56))
	if V == W {
		goto b
	}
f:
	X = Fn29563(m, l0)
	a = m.M
	if X == 2 {
		goto b
	}
	Y = Fn29563(m, l1)
	a = m.M
	if base.B2i32(Y == 2) == 0 {
		k = l
		goto a
	}
b:
	c = f + 8
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	g = l3 + 32
	x = Fn29563(m, l0)
	a = m.M
	n = base.B2i32(x == 2)
	y = Fn29563(m, l1)
	a = m.M
	o = base.B2i32(y == 2)
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = r
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 192, 4)))
	e = *I(p.Add(a, v(u(g))+188))
	ab = *I(p.Add(a, v(u(g))+164))
	ac = *I(p.Add(a, v(u(g))+168))
	if ab|ac != 0 {
		goto g
	}
	ad = *I(p.Add(a, u(g)))
	if ad != 2 {
		goto h
	}
	*I(p.Add(a, u(c))) = 2
	ae = i(*B(p.Add(a, v(u(g))+153)))
	if ae != 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+4)) = 2
	af = Fn29628(m, e, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = af
	ag = Fn29628(m, d, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = ag
	z = l3 + 40
	ah = Fn29538(m, Z, z)
	a = m.M
	*B(p.Add(a, v(u(c))+8)) = b(ah)
	ai = Fn29538(m, aa, z)
	a = m.M
	A = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))) = b(base.B2i32(d != A))
	*B(p.Add(a, v(u(c))+21)) = b(base.B2i32(e != A))
	*B(p.Add(a, v(u(c))+10)) = b(ai)
c:
	ap = Fn29543(m, l0, l1, c, l2, l3, 0, l5)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 185, 1))))
	if ap == 0 {
		q = 0
		goto j
	}
	P = 1
	q = base.B2i32(s == P) | (O ^ P)
j:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if ar == 0 {
		k = q
		goto a
	}
	as = Fn29543(m, l0, l1, f+20, l2, l3, 1, l5)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	k = q | as&(O^1)
a:
	m.G0 = f + 32
	return k & 1
g:
	G = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 1))) = b(base.B2i32(d == G))
	*B(p.Add(a, v(u(c))+8)) = b(base.B2i32(e == G))
	h = 1
	an = base.B2i32(d == h)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(an)
	ao = base.B2i32(e == h)
	*B(p.Add(a, v(u(c))+9)) = b(ao)
	if d == h {
		goto k
	}
	H = h
l:
	if y == 2 {
		goto m
	}
	K = 1
n:
	*I(p.Add(a, v(u(c))+4)) = K
	if e == h {
		goto o
	}
	L = 1
p:
	if x == 2 {
		goto q
	}
	N = 1
r:
	*I(p.Add(a, u(c))) = N
	goto c
h:
	al = Fn29628(m, e, n)
	a = m.M
	*I(p.Add(a, u(c))) = al
	am = Fn29628(m, d, o)
	a = m.M
	E = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 1))) = b(base.B2i32(d == E))
	*B(p.Add(a, v(u(c))+8)) = b(base.B2i32(e == E))
	*I(p.Add(a, v(u(c))+4)) = am
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(base.B2i32(d == F))
	*B(p.Add(a, v(u(c))+9)) = b(base.B2i32(e == F))
	goto c
i:
	aj = Fn29628(m, d, o)
	a = m.M
	*I(p.Add(a, v(u(c))+4)) = aj
	ak = Fn29628(m, e, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 2
	*I(p.Add(a, v(u(c))+12)) = ak
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 1))) = b(base.B2i32(e != C))
	D = -1
	*B(p.Add(a, v(u(c))+21)) = b(base.B2i32(e != D))
	*B(p.Add(a, v(u(c))+11)) = b(base.B2i32(d != D))
	*B(p.Add(a, v(u(c))+8)) = b(base.B2i32(d != C))
	goto c
k:
	H = 3
	goto l
m:
	K = H
	goto n
o:
	L = 3
	goto p
q:
	N = L
	goto r
d:
	return 0
}
func Fn29818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Y, k, Z, l, aa, n, o, q, r, ab, s, t, w, x, f, y i
	var z, A, B, ac, C, E, F, ad, b, ae, af, G, g, H, I, ag i
	var c, ah, ai, K, L, N, h, O, P, aj, e, ak, al, Q, R, S i
	var T, U, V, W, X i
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB j
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR j
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 d
	Y = m.G0
	k = Y - 64
	m.G0 = k
	Z = m.G0
	l = Z - 112
	m.G0 = l
	aa = Fn29593(m, l1, l0)
	a = m.M
	n = Fn29593(m, l2, l1)
	a = m.M
	if aa != 0 {
		f = l0 + 8
		if n == 0 {
			ay = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
			az = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
			*J(p.Add(a, u(f))) = az
			V = 16
			A = l0 + V
			aA = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
			B = l1 + V
			aB = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
			*J(p.Add(a, u(A))) = aB
			*J(p.Add(a, v(u(l1))+8)) = ay
			*J(p.Add(a, u(B))) = aA
			ac = Fn29593(m, l2, l1)
			a = m.M
			if ac == 0 {
			} else {
				C = l1 + 8
				aC = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
				aD = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
				*J(p.Add(a, u(C))) = aD
				X = 16
				E = l1 + X
				aE = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
				F = l2 + X
				aF = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
				*J(p.Add(a, u(E))) = aF
				*J(p.Add(a, v(u(l2))+8)) = aC
				*J(p.Add(a, u(F))) = aE
			}
		} else {
			au = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
			av = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
			*J(p.Add(a, u(f))) = av
			W = 16
			y = l0 + W
			aw = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
			z = l2 + W
			ax = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
			*J(p.Add(a, u(y))) = ax
			*J(p.Add(a, v(u(l2))+8)) = au
			*J(p.Add(a, u(z))) = aw
		}
	} else {
		if n == 0 {
		} else {
			am = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
			an = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
			*J(p.Add(a, v(u(l1))+8)) = an
			o = 16
			q = l1 + o
			ao = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
			r = l2 + o
			ap = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
			*J(p.Add(a, u(q))) = ap
			*J(p.Add(a, v(u(l2))+8)) = am
			*J(p.Add(a, u(r))) = ao
			ab = Fn29593(m, l1, l0)
			a = m.M
			if ab == 0 {
			} else {
				aq = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
				s = l1 + 8
				ar = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
				*J(p.Add(a, v(u(l0))+8)) = ar
				t = 16
				w = l0 + t
				as = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
				x = l1 + t
				at = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
				*J(p.Add(a, u(w))) = at
				*J(p.Add(a, u(s))) = aq
				*J(p.Add(a, u(x))) = as
			}
		}
	}
	m.G0 = l + 112
	ad = m.G0
	b = ad - 16
	m.G0 = b
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = aS
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, u(b))) = aT
	ae = Fn29370(m, b+8, b)
	a = m.M
	if ae == 0 {
		aU = *D(p.Add(a, v(u(b))+8))
		aV = *D(p.Add(a, u(b)))
		G = base.F64_lt(aU, aV)
	} else {
		af = Fn29595(m, l3, l2)
		a = m.M
		G = af
	}
	m.G0 = b + 16
	if G == 0 {
	} else {
		aG = *J(p.Add(a, v(u(l2))+8))
		aH = *J(p.Add(a, v(u(l3))+8))
		*J(p.Add(a, v(u(l2))+8)) = aH
		g = 16
		H = l2 + g
		aI = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
		I = l3 + g
		aJ = *J(p.Add(a, base.MemoryEA(m, v(u(I)), 0, 8)))
		*J(p.Add(a, u(H))) = aJ
		*J(p.Add(a, v(u(l3))+8)) = aG
		*J(p.Add(a, u(I))) = aI
		ag = m.G0
		c = ag - g
		m.G0 = c
		aW = *D(p.Add(a, v(u(l2))+8))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aW
		aX = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		*D(p.Add(a, u(c))) = aX
		ah = Fn29370(m, c+8, c)
		a = m.M
		if ah == 0 {
			aY = *D(p.Add(a, v(u(c))+8))
			aZ = *D(p.Add(a, u(c)))
			K = base.F64_lt(aY, aZ)
		} else {
			ai = Fn29595(m, l2, l1)
			a = m.M
			K = ai
		}
		m.G0 = c + 16
		if K == 0 {
		} else {
			aK = *J(p.Add(a, v(u(l1))+8))
			L = 8
			N = l2 + L
			aL = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
			*J(p.Add(a, v(u(l1))+8)) = aL
			h = 16
			O = l1 + h
			aM = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
			P = l2 + h
			aN = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
			*J(p.Add(a, u(O))) = aN
			*J(p.Add(a, u(N))) = aK
			*J(p.Add(a, u(P))) = aM
			aj = m.G0
			e = aj - h
			m.G0 = e
			a0 = *D(p.Add(a, v(u(l1))+8))
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = a0
			a1 = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
			*D(p.Add(a, u(e))) = a1
			ak = Fn29370(m, e+L, e)
			a = m.M
			if ak == 0 {
				a2 = *D(p.Add(a, v(u(e))+8))
				a3 = *D(p.Add(a, u(e)))
				Q = base.F64_lt(a2, a3)
			} else {
				al = Fn29595(m, l1, l0)
				a = m.M
				Q = al
			}
			m.G0 = e + 16
			if Q == 0 {
			} else {
				aO = *J(p.Add(a, v(u(l0))+8))
				R = l1 + 8
				aP = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
				*J(p.Add(a, v(u(l0))+8)) = aP
				S = 16
				T = l0 + S
				aQ = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
				U = l1 + S
				aR = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
				*J(p.Add(a, u(T))) = aR
				*J(p.Add(a, u(R))) = aO
				*J(p.Add(a, u(U))) = aQ
			}
		}
	}
	m.G0 = k + 64
	return
}
func Fn29997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, Q, f, s, t, R, S, T, w, U, V, W, X, Y, c, Z i
	var aa, g, x, n, y, o, d, e, ab, ac, ad, ae, af, ag, z, ah i
	var ai, A, aj, ak, C, D, al, am, E, F, G, h, an, ao, H, K i
	var L, N, ap, aq, O, P, q, ar, as, at, k i
	var r j
	l = 0
	Q = m.G0
	f = Q - 32
	m.G0 = f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 4)))
	if s == l {
		k = l
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 80, 1))))
	if R != 1 {
		goto e
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	T = *I(p.Add(a, v(u(t))+56))
	if S == T {
		goto b
	}
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 80, 1))))
	if U != 1 {
		goto f
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	W = *I(p.Add(a, v(u(w))+56))
	if V == W {
		goto b
	}
f:
	X = Fn30044(m, l0)
	a = m.M
	if X == 2 {
		goto b
	}
	Y = Fn30044(m, l1)
	a = m.M
	if base.B2i32(Y == 2) == 0 {
		k = l
		goto a
	}
b:
	c = f + 8
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	g = l3 + 56
	x = Fn30044(m, l0)
	a = m.M
	n = base.B2i32(x == 2)
	y = Fn30044(m, l1)
	a = m.M
	o = base.B2i32(y == 2)
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = r
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 192, 4)))
	e = *I(p.Add(a, v(u(g))+188))
	ab = *I(p.Add(a, v(u(g))+164))
	ac = *I(p.Add(a, v(u(g))+168))
	if ab|ac != 0 {
		goto g
	}
	ad = *I(p.Add(a, u(g)))
	if ad != 2 {
		goto h
	}
	*I(p.Add(a, u(c))) = 2
	ae = i(*B(p.Add(a, v(u(g))+153)))
	if ae != 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+4)) = 2
	af = Fn29628(m, e, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = af
	ag = Fn29628(m, d, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = ag
	z = l3 + 64
	ah = Fn30018(m, Z, z)
	a = m.M
	*B(p.Add(a, v(u(c))+8)) = b(ah)
	ai = Fn30018(m, aa, z)
	a = m.M
	A = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))) = b(base.B2i32(d != A))
	*B(p.Add(a, v(u(c))+21)) = b(base.B2i32(e != A))
	*B(p.Add(a, v(u(c))+10)) = b(ai)
c:
	ap = Fn30025(m, l0, l1, c, l2, l3, 0, l5)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 209, 1))))
	if ap == 0 {
		q = 0
		goto j
	}
	P = 1
	q = base.B2i32(s == P) | (O ^ P)
j:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if ar == 0 {
		k = q
		goto a
	}
	as = Fn30025(m, l0, l1, f+20, l2, l3, 1, l5)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	k = q | as&(O^1)
a:
	m.G0 = f + 32
	return k & 1
g:
	G = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 1))) = b(base.B2i32(d == G))
	*B(p.Add(a, v(u(c))+8)) = b(base.B2i32(e == G))
	h = 1
	an = base.B2i32(d == h)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(an)
	ao = base.B2i32(e == h)
	*B(p.Add(a, v(u(c))+9)) = b(ao)
	if d == h {
		goto k
	}
	H = h
l:
	if y == 2 {
		goto m
	}
	K = 1
n:
	*I(p.Add(a, v(u(c))+4)) = K
	if e == h {
		goto o
	}
	L = 1
p:
	if x == 2 {
		goto q
	}
	N = 1
r:
	*I(p.Add(a, u(c))) = N
	goto c
h:
	al = Fn29628(m, e, n)
	a = m.M
	*I(p.Add(a, u(c))) = al
	am = Fn29628(m, d, o)
	a = m.M
	E = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 1))) = b(base.B2i32(d == E))
	*B(p.Add(a, v(u(c))+8)) = b(base.B2i32(e == E))
	*I(p.Add(a, v(u(c))+4)) = am
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(base.B2i32(d == F))
	*B(p.Add(a, v(u(c))+9)) = b(base.B2i32(e == F))
	goto c
i:
	aj = Fn29628(m, d, o)
	a = m.M
	*I(p.Add(a, v(u(c))+4)) = aj
	ak = Fn29628(m, e, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 2
	*I(p.Add(a, v(u(c))+12)) = ak
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 1))) = b(base.B2i32(e != C))
	D = -1
	*B(p.Add(a, v(u(c))+21)) = b(base.B2i32(e != D))
	*B(p.Add(a, v(u(c))+11)) = b(base.B2i32(d != D))
	*B(p.Add(a, v(u(c))+8)) = b(base.B2i32(d != C))
	goto c
k:
	H = 3
	goto l
m:
	K = H
	goto n
o:
	L = 3
	goto p
q:
	N = L
	goto r
d:
	return 0
}
func Fn30011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, Q, f, s, t, R, S, T, w, U, V, W, X, Y, c, Z i
	var aa, g, x, n, y, o, d, e, ab, ac, ad, ae, af, ag, z, ah i
	var ai, A, aj, ak, C, D, al, am, E, F, G, h, an, ao, H, K i
	var L, N, ap, aq, O, P, q, ar, as, at, k i
	var r j
	l = 0
	Q = m.G0
	f = Q - 32
	m.G0 = f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 4)))
	if s == l {
		k = l
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 80, 1))))
	if R != 1 {
		goto e
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	T = *I(p.Add(a, v(u(t))+56))
	if S == T {
		goto b
	}
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 80, 1))))
	if U != 1 {
		goto f
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	W = *I(p.Add(a, v(u(w))+56))
	if V == W {
		goto b
	}
f:
	X = Fn30044(m, l0)
	a = m.M
	if X == 2 {
		goto b
	}
	Y = Fn30044(m, l1)
	a = m.M
	if base.B2i32(Y == 2) == 0 {
		k = l
		goto a
	}
b:
	c = f + 8
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	g = l3 + 56
	x = Fn30044(m, l0)
	a = m.M
	n = base.B2i32(x == 2)
	y = Fn30044(m, l1)
	a = m.M
	o = base.B2i32(y == 2)
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = r
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 192, 4)))
	e = *I(p.Add(a, v(u(g))+188))
	ab = *I(p.Add(a, v(u(g))+164))
	ac = *I(p.Add(a, v(u(g))+168))
	if ab|ac != 0 {
		goto g
	}
	ad = *I(p.Add(a, u(g)))
	if ad != 2 {
		goto h
	}
	*I(p.Add(a, u(c))) = 2
	ae = i(*B(p.Add(a, v(u(g))+153)))
	if ae != 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+4)) = 2
	af = Fn29628(m, e, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = af
	ag = Fn29628(m, d, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = ag
	z = l3 + 64
	ah = Fn30018(m, Z, z)
	a = m.M
	*B(p.Add(a, v(u(c))+8)) = b(ah)
	ai = Fn30018(m, aa, z)
	a = m.M
	A = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))) = b(base.B2i32(d != A))
	*B(p.Add(a, v(u(c))+21)) = b(base.B2i32(e != A))
	*B(p.Add(a, v(u(c))+10)) = b(ai)
c:
	ap = Fn30024(m, l0, l1, c, l2, l3, 0, l5)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 209, 1))))
	if ap == 0 {
		q = 0
		goto j
	}
	P = 1
	q = base.B2i32(s == P) | (O ^ P)
j:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if ar == 0 {
		k = q
		goto a
	}
	as = Fn30024(m, l0, l1, f+20, l2, l3, 1, l5)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	k = q | as&(O^1)
a:
	m.G0 = f + 32
	return k & 1
g:
	G = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 1))) = b(base.B2i32(d == G))
	*B(p.Add(a, v(u(c))+8)) = b(base.B2i32(e == G))
	h = 1
	an = base.B2i32(d == h)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(an)
	ao = base.B2i32(e == h)
	*B(p.Add(a, v(u(c))+9)) = b(ao)
	if d == h {
		goto k
	}
	H = h
l:
	if y == 2 {
		goto m
	}
	K = 1
n:
	*I(p.Add(a, v(u(c))+4)) = K
	if e == h {
		goto o
	}
	L = 1
p:
	if x == 2 {
		goto q
	}
	N = 1
r:
	*I(p.Add(a, u(c))) = N
	goto c
h:
	al = Fn29628(m, e, n)
	a = m.M
	*I(p.Add(a, u(c))) = al
	am = Fn29628(m, d, o)
	a = m.M
	E = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 1))) = b(base.B2i32(d == E))
	*B(p.Add(a, v(u(c))+8)) = b(base.B2i32(e == E))
	*I(p.Add(a, v(u(c))+4)) = am
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(base.B2i32(d == F))
	*B(p.Add(a, v(u(c))+9)) = b(base.B2i32(e == F))
	goto c
i:
	aj = Fn29628(m, d, o)
	a = m.M
	*I(p.Add(a, v(u(c))+4)) = aj
	ak = Fn29628(m, e, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 2
	*I(p.Add(a, v(u(c))+12)) = ak
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 1))) = b(base.B2i32(e != C))
	D = -1
	*B(p.Add(a, v(u(c))+21)) = b(base.B2i32(e != D))
	*B(p.Add(a, v(u(c))+11)) = b(base.B2i32(d != D))
	*B(p.Add(a, v(u(c))+8)) = b(base.B2i32(d != C))
	goto c
k:
	H = 3
	goto l
m:
	K = H
	goto n
o:
	L = 3
	goto p
q:
	N = L
	goto r
d:
	return 0
}
func Fn30088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var ad, b, y, z, ae, o, af, ag, A, ah, ai, r, aj, h, ak, s i
	var C, al, k, am, E, l, F, G, H i
	var K, t j
	var L, an, N, ao, O, ap, P, Q, R, aq, ar, S, w, e, f, T d
	var c, U, g, V, W, n, X, x, Y, Z, q, aa, ab, ac, as, at d
	var au, av, aw, ax, ay, az, aA, aB d
	ad = m.G0
	b = ad - 32
	m.G0 = b
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = K
	*J(p.Add(a, v(u(b))+16)) = K
	y = b + 24
	z = 16
	ae = m.G0
	o = ae - z
	m.G0 = o
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 117, 1))))
	if af != 1 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = 0
	ag = *I(p.Add(a, v(u(l2))+112))
	Q = base.F64_mul(base.F64_convert_i32_s(ag), d(3.141592653589793))
e:
	*D(p.Add(a, base.MemoryEA(m, v(u(b+z)), 0, 8))) = Q
	r = 1
f:
	m.G0 = o + 16
	if r == 0 {
		goto g
	}
	aj = i(*B(p.Add(a, v(u(l2))+117)))
	if aj != 0 {
		aa = d(0)
		goto h
	}
	R = d(-1)
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8)))
	S = base.F64_div(aq, ar)
	if base.F64_lt(S, R) != 0 {
		goto i
	}
	w = S
j:
	if base.F64_gt(w, d(1)) != 0 {
		goto k
	}
	e = w
l:
	t = base.I64_reinterpret_f64(e)
	h = base.I32_wrap_i64(j(v(t)>>32)) & 2147483647
	if u(h) < 1072693248 {
		goto m
	}
	if h+-1072693248|base.I32_wrap_i64(t) != 0 {
		goto n
	}
	q = base.F64_add(base.F64_mul(e, d(1.5707963267948966)), d(7.52316384526264e-37))
a:
	aa = q
h:
	ab = *D(p.Add(a, u(l2)))
	ak = *I(p.Add(a, v(u(l2))+112))
	ac = base.F64_mul(aa, base.F64_convert_i32_s(ak))
	as = *D(p.Add(a, v(u(b))+24))
	*D(p.Add(a, v(u(b))+8)) = base.F64_add(base.F64_add(ab, ac), as)
	at = *D(p.Add(a, v(u(b))+16))
	*D(p.Add(a, u(b))) = base.F64_add(base.F64_sub(ab, ac), at)
	s = 16
	C = 8
	al = m.G0
	k = al - s
	m.G0 = k
	au = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(b+C)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = base.F64_sub(au, av)
	Fn29844(m, k+C)
	a = m.M
	aw = *D(p.Add(a, v(u(k))+8))
	m.G0 = k + s
	am = m.G0
	E = 16
	l = am - E
	m.G0 = l
	ax = *D(p.Add(a, u(l4)))
	ay = *D(p.Add(a, u(b)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = base.F64_sub(ax, ay)
	Fn29844(m, l+8)
	a = m.M
	az = *D(p.Add(a, v(u(l))+8))
	m.G0 = l + E
	F = base.F64_le(base.F64_abs(aw), base.F64_abs(az))
	if F != 0 {
		goto o
	}
	G = b + s
p:
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8))) = aA
	if F != 0 {
		goto q
	}
	H = b
r:
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = aB
g:
	m.G0 = b + 32
	return r
d:
	if l7 == 0 {
		goto b
	}
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	an = *D(p.Add(a, v(u(l2))+104))
	if base.F64_le(base.F64_abs(base.F64_div(L, an)), d(1)) != 0 {
		goto b
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = base.F64_abs(L)
	A = 0
	ah = Fn29370(m, o+8, l2+104)
	a = m.M
	if ah == A {
		r = A
		goto f
	}
b:
	N = Fn30078(m, l2, l0)
	a = m.M
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 128, 8)))
	ai = *I(p.Add(a, v(u(l2))+112))
	O = base.F64_convert_i32_s(ai)
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = base.F64_mul(base.F64_sub(N, ao), O)
	ap = *D(p.Add(a, v(u(l2))+128))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	Q = base.F64_mul(base.F64_add(base.F64_add(base.F64_sub(d(3.141592653589793), ap), P), base.F64_sub(P, N)), O)
	goto e
i:
	w = R
	goto j
k:
	e = d(1)
	goto l
m:
	if 1071644671 < u(h) {
		goto s
	}
	if u(h+-1048576) < 1044381696 {
		Z = e
		goto c
	}
	f = base.F64_mul(e, e)
	q = base.F64_add(base.F64_mul(e, base.F64_div(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), e)
	goto a
n:
	q = base.F64_div(d(0), base.F64_sub(e, e))
	goto a
c:
	q = Z
	goto a
s:
	T = d(1)
	c = base.F64_mul(base.F64_sub(T, base.F64_abs(e)), d(0.5))
	U = base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), T))
	g = base.F64_sqrt(c)
	if u(h) < 1072640819 {
		goto t
	}
	V = base.F64_add(base.F64_mul(g, U), g)
	x = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(V, V), d(-6.123233995736766e-17)))
u:
	if t < 0 {
		goto v
	}
	Y = x
w:
	Z = Y
	goto c
t:
	W = d(0.7853981633974483)
	n = base.F64_reinterpret_i64(base.I64_reinterpret_f64(g) & -4294967296)
	X = base.F64_div(base.F64_sub(c, base.F64_mul(n, n)), base.F64_add(g, n))
	x = base.F64_add(base.F64_sub(base.F64_sub(W, base.F64_add(n, n)), base.F64_sub(base.F64_mul(base.F64_add(g, g), U), base.F64_sub(d(6.123233995736766e-17), base.F64_add(X, X)))), W)
	goto u
v:
	Y = base.F64_neg(x)
	goto w
o:
	G = b + 24
	goto p
q:
	H = b + 8
	goto r
}
func Fn30397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, s, t, w, x, c, d, e, y, z, f, g, h, k, A i
	var B, l, n, o, q i
	var C, D, E, F, G, H, I, K, L, N, O, P j
	_ = s
	r = m.G0
	b = r - 64
	m.G0 = b
	s = Fn30396(m, l0, l1, l2, l4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn30381(m, l3, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, v(u(l2))+8)) = D
	c = 16
	d = l2 + c
	E = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	e = l3 + c
	F = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(d))) = F
	*J(p.Add(a, v(u(l3))+8)) = C
	*J(p.Add(a, u(e))) = E
	y = Fn30381(m, l2, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	f = l2 + 8
	H = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, v(u(l1))+8)) = H
	g = 16
	h = l1 + g
	I = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	k = l2 + g
	K = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(h))) = K
	*J(p.Add(a, u(f))) = G
	*J(p.Add(a, u(k))) = I
	A = Fn30381(m, l1, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	l = l1 + 8
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = N
	n = 16
	o = l0 + n
	O = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	q = l1 + n
	P = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(o))) = P
	*J(p.Add(a, u(l))) = L
	*J(p.Add(a, u(q))) = O
b:
	m.G0 = b + 64
	return
a:
	return
}
func Fn30883(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, R, o, S, k, T, U, s, t, V, w, W, X, Y, Z, e i
	var b, x, aa, ab, ac, c, y, ad, ae, af, z, ag, A, ah, B, C i
	var ai, f, aj, ak, E, al, am, an, ao, F, G, H, ap, J, aq, K i
	var L, ar, g, as, at, N, au, av, aw, ax, O, j, l, P, q, Q i
	var n, h i
	var ay, az, aA, aB d
	r = 0
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if 1 < u(R+-1) {
		h = r
		goto a
	}
	o = 0
	S = Fn30917(m, l1)
	a = m.M
	if S != 0 {
		e = o
		goto b
	}
	k = l1 + 8
	T = Fn30916(m, k)
	a = m.M
	if T != 0 {
		e = o
		goto b
	}
	U = Fn30918(m, l1)
	a = m.M
	if U == 0 {
		e = o
		goto b
	}
	s = 0
	t = Fn30888(m, k)
	a = m.M
	V = Fn30919(m, k)
	a = m.M
	if t != s-V {
		e = s
		goto b
	}
	if t != 0 {
		e = 1
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	Y = Fn30920(m, k)
	a = m.M
	Z = Fn29555(m, W, X, Y)
	a = m.M
	e = base.B2i32(Z == -1)
b:
	if e == 0 {
		h = r
		goto a
	}
	b = l1 + 8
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	ac = Fn30920(m, b)
	a = m.M
	c = Fn29558(m, aa, ab, ac)
	a = m.M
	y = *I(p.Add(a, v(u(b))+8))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	af = Fn30921(m, b)
	a = m.M
	z = Fn29558(m, ad, ae, af)
	a = m.M
	if -1 < z {
		goto f
	}
	if 0 < c {
		goto e
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 12, 4)))
	C = 0
	ai = m.G0
	f = ai - 16
	m.G0 = f
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = ay
	az = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	*D(p.Add(a, u(f))) = az
	aj = Fn29370(m, f+8, f)
	a = m.M
	if aj == C {
		E = C
		goto g
	}
	ak = Fn29440(m, A, B)
	a = m.M
	E = ak
g:
	m.G0 = f + 16
	if E == 0 {
		goto h
	}
	al = *I(p.Add(a, v(u(b))+8))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 12, 4)))
	an = Fn30921(m, b)
	a = m.M
	ao = Fn30920(m, b)
	a = m.M
	F = Fn29558(m, am, an, ao)
	a = m.M
	j = F & c
	l = base.B2i32(0 < F)
d:
	P = 0
	if j < P {
		goto i
	}
	q = 1
j:
	if l != 0 {
		n = q
		goto c
	}
	if j < 0 {
		n = q
		goto c
	}
	h = P
a:
	return h
c:
	*I(p.Add(a, u(l0))) = n
	h = 1
	goto a
e:
	n = 1
	goto c
h:
	if -1 < c {
		h = 0
		goto a
	}
	n = 2
	goto c
k:
	Q = 0
	if Q < c {
		goto e
	}
	h = Q
	goto a
f:
	G = 0
	H = base.B2i32(G < c)
	if c < G {
		j = c
		l = H
		goto d
	}
	if z == 0 {
		j = c
		l = H
		goto d
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	L = 0
	ar = m.G0
	g = ar - 16
	m.G0 = g
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aA
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	*D(p.Add(a, u(g))) = aB
	as = Fn29370(m, g+8, g)
	a = m.M
	if as == L {
		N = L
		goto l
	}
	at = Fn29440(m, J, K)
	a = m.M
	N = at
l:
	m.G0 = g + 16
	if N == 0 {
		goto k
	}
	au = *I(p.Add(a, v(u(b))+8))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 4)))
	aw = Fn30921(m, b)
	a = m.M
	ax = Fn30920(m, b)
	a = m.M
	O = Fn29558(m, av, aw, ax)
	a = m.M
	j = O
	l = base.B2i32(0 < c) & base.B2i32(0 < O)
	goto d
i:
	q = 2
	goto j
}
func Fn32932(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, D, E, F, b, n, G, H, J, c, o, K, L, N, q, O i
	var P, Q, R, S, r, e, s, T, U, V, W, X, t, w, x, Y i
	var Z, aa, ab, ac, y, f, z, ad, ae, af, ag, ah, A, g, h, B i
	var k, C, j, d i
	l = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if 1 < u(D+-1) {
		d = l
		goto a
	}
	E = Fn32936(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	if E == 0 {
		d = l
		goto a
	}
	b = l1 + 8
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	J = Fn32970(m, b)
	a = m.M
	c = Fn30039(m, b, G, H, J)
	a = m.M
	o = *I(p.Add(a, v(u(b))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	N = Fn32971(m, b)
	a = m.M
	q = Fn30039(m, b, K, L, N)
	a = m.M
	if -1 < q {
		goto f
	}
	if 0 < c {
		goto d
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	S = m.G0
	r = 32
	e = S - r
	m.G0 = e
	s = e + 16
	Fn29839(m, P, s)
	a = m.M
	Fn29839(m, R, e)
	a = m.M
	T = Fn29840(m, s, e)
	a = m.M
	m.G0 = e + r
	if T == 0 {
		goto g
	}
	U = *I(p.Add(a, v(u(b))+20))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	W = Fn32971(m, b)
	a = m.M
	X = Fn32970(m, b)
	a = m.M
	t = Fn30039(m, b, V, W, X)
	a = m.M
	g = t & c
	h = base.B2i32(0 < t)
c:
	B = 0
	if g < B {
		goto h
	}
	k = 1
i:
	if h != 0 {
		j = k
		goto b
	}
	if g < 0 {
		j = k
		goto b
	}
	d = B
a:
	return d
e:
	return 0
b:
	*I(p.Add(a, u(l0))) = j
	d = 1
	goto a
d:
	j = 1
	goto b
g:
	if -1 < c {
		d = 0
		goto a
	}
	j = 2
	goto b
j:
	C = 0
	if C < c {
		goto d
	}
	d = C
	goto a
f:
	w = 0
	x = base.B2i32(w < c)
	if c < w {
		g = c
		h = x
		goto c
	}
	if q == 0 {
		g = c
		h = x
		goto c
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	ac = m.G0
	y = 32
	f = ac - y
	m.G0 = f
	z = f + 16
	Fn29839(m, Z, z)
	a = m.M
	Fn29839(m, ab, f)
	a = m.M
	ad = Fn29840(m, z, f)
	a = m.M
	m.G0 = f + y
	if ad == 0 {
		goto j
	}
	ae = *I(p.Add(a, v(u(b))+20))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	ag = Fn32971(m, b)
	a = m.M
	ah = Fn32970(m, b)
	a = m.M
	A = Fn30039(m, b, af, ag, ah)
	a = m.M
	g = A
	h = base.B2i32(0 < c) & base.B2i32(0 < A)
	goto c
h:
	k = 2
	goto i
}
func Fn35202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, k, X, l, Y, n, o, q, r, Z, s, t, w, x, f, y i
	var z, A, B, aa, C, E, F, ab, G, b, ac, g, H, I, ad, c i
	var ae, K, L, h, N, O, af, e, ag, P, Q, R, S, T, U, V i
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw j
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM j
	var aN, aO, aP, aQ, aR, aS d
	W = m.G0
	k = W - 64
	m.G0 = k
	X = m.G0
	l = X - 112
	m.G0 = l
	Y = Fn35199(m, l1, l0)
	a = m.M
	n = Fn35199(m, l2, l1)
	a = m.M
	if Y != 0 {
		f = l0 + 8
		if n == 0 {
			at = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
			au = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
			*J(p.Add(a, u(f))) = au
			T = 16
			A = l0 + T
			av = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
			B = l1 + T
			aw = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
			*J(p.Add(a, u(A))) = aw
			*J(p.Add(a, v(u(l1))+8)) = at
			*J(p.Add(a, u(B))) = av
			aa = Fn35199(m, l2, l1)
			a = m.M
			if aa == 0 {
			} else {
				C = l1 + 8
				ax = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
				ay = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
				*J(p.Add(a, u(C))) = ay
				V = 16
				E = l1 + V
				az = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
				F = l2 + V
				aA = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
				*J(p.Add(a, u(E))) = aA
				*J(p.Add(a, v(u(l2))+8)) = ax
				*J(p.Add(a, u(F))) = az
			}
		} else {
			ap = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
			aq = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
			*J(p.Add(a, u(f))) = aq
			U = 16
			y = l0 + U
			ar = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
			z = l2 + U
			as = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
			*J(p.Add(a, u(y))) = as
			*J(p.Add(a, v(u(l2))+8)) = ap
			*J(p.Add(a, u(z))) = ar
		}
	} else {
		if n == 0 {
		} else {
			ah = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
			ai = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
			*J(p.Add(a, v(u(l1))+8)) = ai
			o = 16
			q = l1 + o
			aj = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
			r = l2 + o
			ak = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
			*J(p.Add(a, u(q))) = ak
			*J(p.Add(a, v(u(l2))+8)) = ah
			*J(p.Add(a, u(r))) = aj
			Z = Fn35199(m, l1, l0)
			a = m.M
			if Z == 0 {
			} else {
				al = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
				s = l1 + 8
				am = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
				*J(p.Add(a, v(u(l0))+8)) = am
				t = 16
				w = l0 + t
				an = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
				x = l1 + t
				ao = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
				*J(p.Add(a, u(w))) = ao
				*J(p.Add(a, u(s))) = al
				*J(p.Add(a, u(x))) = an
			}
		}
	}
	m.G0 = l + 112
	ab = m.G0
	G = 16
	b = ab - G
	m.G0 = b
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = aN
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, u(b))) = aO
	ac = Fn29584(m, b+8, b)
	a = m.M
	m.G0 = b + G
	if ac == 0 {
	} else {
		aB = *J(p.Add(a, v(u(l2))+8))
		aC = *J(p.Add(a, v(u(l3))+8))
		*J(p.Add(a, v(u(l2))+8)) = aC
		g = 16
		H = l2 + g
		aD = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
		I = l3 + g
		aE = *J(p.Add(a, base.MemoryEA(m, v(u(I)), 0, 8)))
		*J(p.Add(a, u(H))) = aE
		*J(p.Add(a, v(u(l3))+8)) = aB
		*J(p.Add(a, u(I))) = aD
		ad = m.G0
		c = ad - g
		m.G0 = c
		aP = *D(p.Add(a, v(u(l2))+8))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aP
		aQ = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		*D(p.Add(a, u(c))) = aQ
		ae = Fn29584(m, c+8, c)
		a = m.M
		m.G0 = c + g
		if ae == 0 {
		} else {
			aF = *J(p.Add(a, v(u(l1))+8))
			K = 8
			L = l2 + K
			aG = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
			*J(p.Add(a, v(u(l1))+8)) = aG
			h = 16
			N = l1 + h
			aH = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
			O = l2 + h
			aI = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
			*J(p.Add(a, u(N))) = aI
			*J(p.Add(a, u(L))) = aF
			*J(p.Add(a, u(O))) = aH
			af = m.G0
			e = af - h
			m.G0 = e
			aR = *D(p.Add(a, v(u(l1))+8))
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aR
			aS = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
			*D(p.Add(a, u(e))) = aS
			ag = Fn29584(m, e+K, e)
			a = m.M
			m.G0 = e + h
			if ag == 0 {
			} else {
				aJ = *J(p.Add(a, v(u(l0))+8))
				P = l1 + 8
				aK = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
				*J(p.Add(a, v(u(l0))+8)) = aK
				Q = 16
				R = l0 + Q
				aL = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
				S = l1 + Q
				aM = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
				*J(p.Add(a, u(R))) = aM
				*J(p.Add(a, u(P))) = aJ
				*J(p.Add(a, u(S))) = aL
			}
		}
	}
	m.G0 = k + 64
	return
}
func Fn35343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, Q, f, s, t, R, S, T, w, U, V, W, X, Y, c, Z i
	var aa, g, x, n, y, o, d, e, ab, ac, ad, ae, af, ag, z, ah i
	var ai, A, aj, ak, C, D, al, am, E, F, G, h, an, ao, H, K i
	var L, N, ap, aq, O, P, q, ar, as, at, k i
	var r j
	l = 0
	Q = m.G0
	f = Q - 32
	m.G0 = f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	if s == l {
		k = l
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 80, 1))))
	if R != 1 {
		goto e
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	T = *I(p.Add(a, v(u(t))+56))
	if S == T {
		goto b
	}
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 80, 1))))
	if U != 1 {
		goto f
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	W = *I(p.Add(a, v(u(w))+56))
	if V == W {
		goto b
	}
f:
	X = Fn29563(m, l0)
	a = m.M
	if X == 2 {
		goto b
	}
	Y = Fn29563(m, l1)
	a = m.M
	if base.B2i32(Y == 2) == 0 {
		k = l
		goto a
	}
b:
	c = f + 8
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	g = l3 + 32
	x = Fn29563(m, l0)
	a = m.M
	n = base.B2i32(x == 2)
	y = Fn29563(m, l1)
	a = m.M
	o = base.B2i32(y == 2)
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = r
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 192, 4)))
	e = *I(p.Add(a, v(u(g))+188))
	ab = *I(p.Add(a, v(u(g))+164))
	ac = *I(p.Add(a, v(u(g))+168))
	if ab|ac != 0 {
		goto g
	}
	ad = *I(p.Add(a, u(g)))
	if ad != 2 {
		goto h
	}
	*I(p.Add(a, u(c))) = 2
	ae = i(*B(p.Add(a, v(u(g))+153)))
	if ae != 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+4)) = 2
	af = Fn29628(m, e, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = af
	ag = Fn29628(m, d, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = ag
	z = l3 + 40
	ah = Fn29538(m, Z, z)
	a = m.M
	*B(p.Add(a, v(u(c))+8)) = b(ah)
	ai = Fn29538(m, aa, z)
	a = m.M
	A = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))) = b(base.B2i32(d != A))
	*B(p.Add(a, v(u(c))+21)) = b(base.B2i32(e != A))
	*B(p.Add(a, v(u(c))+10)) = b(ai)
c:
	ap = Fn35356(m, l0, l1, c, l2, l3, 0, l5)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 185, 1))))
	if ap == 0 {
		q = 0
		goto j
	}
	P = 1
	q = base.B2i32(s == P) | (O ^ P)
j:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if ar == 0 {
		k = q
		goto a
	}
	as = Fn35356(m, l0, l1, f+20, l2, l3, 1, l5)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	k = q | as&(O^1)
a:
	m.G0 = f + 32
	return k & 1
g:
	G = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 1))) = b(base.B2i32(d == G))
	*B(p.Add(a, v(u(c))+8)) = b(base.B2i32(e == G))
	h = 1
	an = base.B2i32(d == h)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(an)
	ao = base.B2i32(e == h)
	*B(p.Add(a, v(u(c))+9)) = b(ao)
	if d == h {
		goto k
	}
	H = h
l:
	if y == 2 {
		goto m
	}
	K = 1
n:
	*I(p.Add(a, v(u(c))+4)) = K
	if e == h {
		goto o
	}
	L = 1
p:
	if x == 2 {
		goto q
	}
	N = 1
r:
	*I(p.Add(a, u(c))) = N
	goto c
h:
	al = Fn29628(m, e, n)
	a = m.M
	*I(p.Add(a, u(c))) = al
	am = Fn29628(m, d, o)
	a = m.M
	E = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 1))) = b(base.B2i32(d == E))
	*B(p.Add(a, v(u(c))+8)) = b(base.B2i32(e == E))
	*I(p.Add(a, v(u(c))+4)) = am
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(base.B2i32(d == F))
	*B(p.Add(a, v(u(c))+9)) = b(base.B2i32(e == F))
	goto c
i:
	aj = Fn29628(m, d, o)
	a = m.M
	*I(p.Add(a, v(u(c))+4)) = aj
	ak = Fn29628(m, e, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 2
	*I(p.Add(a, v(u(c))+12)) = ak
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 1))) = b(base.B2i32(e != C))
	D = -1
	*B(p.Add(a, v(u(c))+21)) = b(base.B2i32(e != D))
	*B(p.Add(a, v(u(c))+11)) = b(base.B2i32(d != D))
	*B(p.Add(a, v(u(c))+8)) = b(base.B2i32(d != C))
	goto c
k:
	H = 3
	goto l
m:
	K = H
	goto n
o:
	L = 3
	goto p
q:
	N = L
	goto r
d:
	return 0
}
func Fn35347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, Q, f, s, t, R, S, T, w, U, V, W, X, Y, c, Z i
	var aa, g, x, n, y, o, d, e, ab, ac, ad, ae, af, ag, z, ah i
	var ai, A, aj, ak, C, D, al, am, E, F, G, h, an, ao, H, K i
	var L, N, ap, aq, O, P, q, ar, as, at, k i
	var r j
	l = 0
	Q = m.G0
	f = Q - 32
	m.G0 = f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	if s == l {
		k = l
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 80, 1))))
	if R != 1 {
		goto e
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	T = *I(p.Add(a, v(u(t))+56))
	if S == T {
		goto b
	}
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 80, 1))))
	if U != 1 {
		goto f
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	W = *I(p.Add(a, v(u(w))+56))
	if V == W {
		goto b
	}
f:
	X = Fn29563(m, l0)
	a = m.M
	if X == 2 {
		goto b
	}
	Y = Fn29563(m, l1)
	a = m.M
	if base.B2i32(Y == 2) == 0 {
		k = l
		goto a
	}
b:
	c = f + 8
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	g = l3 + 32
	x = Fn29563(m, l0)
	a = m.M
	n = base.B2i32(x == 2)
	y = Fn29563(m, l1)
	a = m.M
	o = base.B2i32(y == 2)
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = r
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 192, 4)))
	e = *I(p.Add(a, v(u(g))+188))
	ab = *I(p.Add(a, v(u(g))+164))
	ac = *I(p.Add(a, v(u(g))+168))
	if ab|ac != 0 {
		goto g
	}
	ad = *I(p.Add(a, u(g)))
	if ad != 2 {
		goto h
	}
	*I(p.Add(a, u(c))) = 2
	ae = i(*B(p.Add(a, v(u(g))+153)))
	if ae != 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+4)) = 2
	af = Fn29628(m, e, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = af
	ag = Fn29628(m, d, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = ag
	z = l3 + 40
	ah = Fn29538(m, Z, z)
	a = m.M
	*B(p.Add(a, v(u(c))+8)) = b(ah)
	ai = Fn29538(m, aa, z)
	a = m.M
	A = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))) = b(base.B2i32(d != A))
	*B(p.Add(a, v(u(c))+21)) = b(base.B2i32(e != A))
	*B(p.Add(a, v(u(c))+10)) = b(ai)
c:
	ap = Fn35355(m, l0, l1, c, l2, l3, 0, l5)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 185, 1))))
	if ap == 0 {
		q = 0
		goto j
	}
	P = 1
	q = base.B2i32(s == P) | (O ^ P)
j:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if ar == 0 {
		k = q
		goto a
	}
	as = Fn35355(m, l0, l1, f+20, l2, l3, 1, l5)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	k = q | as&(O^1)
a:
	m.G0 = f + 32
	return k & 1
g:
	G = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 1))) = b(base.B2i32(d == G))
	*B(p.Add(a, v(u(c))+8)) = b(base.B2i32(e == G))
	h = 1
	an = base.B2i32(d == h)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(an)
	ao = base.B2i32(e == h)
	*B(p.Add(a, v(u(c))+9)) = b(ao)
	if d == h {
		goto k
	}
	H = h
l:
	if y == 2 {
		goto m
	}
	K = 1
n:
	*I(p.Add(a, v(u(c))+4)) = K
	if e == h {
		goto o
	}
	L = 1
p:
	if x == 2 {
		goto q
	}
	N = 1
r:
	*I(p.Add(a, u(c))) = N
	goto c
h:
	al = Fn29628(m, e, n)
	a = m.M
	*I(p.Add(a, u(c))) = al
	am = Fn29628(m, d, o)
	a = m.M
	E = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 1))) = b(base.B2i32(d == E))
	*B(p.Add(a, v(u(c))+8)) = b(base.B2i32(e == E))
	*I(p.Add(a, v(u(c))+4)) = am
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(base.B2i32(d == F))
	*B(p.Add(a, v(u(c))+9)) = b(base.B2i32(e == F))
	goto c
i:
	aj = Fn29628(m, d, o)
	a = m.M
	*I(p.Add(a, v(u(c))+4)) = aj
	ak = Fn29628(m, e, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 2
	*I(p.Add(a, v(u(c))+12)) = ak
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 1))) = b(base.B2i32(e != C))
	D = -1
	*B(p.Add(a, v(u(c))+21)) = b(base.B2i32(e != D))
	*B(p.Add(a, v(u(c))+11)) = b(base.B2i32(d != D))
	*B(p.Add(a, v(u(c))+8)) = b(base.B2i32(d != C))
	goto c
k:
	H = 3
	goto l
m:
	K = H
	goto n
o:
	L = 3
	goto p
q:
	N = L
	goto r
d:
	return 0
}
func Fn35408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, R, o, S, k, T, U, s, t, V, w, W, X, Y, Z, e i
	var b, x, aa, ab, ac, c, y, ad, ae, af, z, ag, A, ah, B, C i
	var ai, f, aj, ak, E, al, am, an, ao, F, G, H, ap, J, aq, K i
	var L, ar, g, as, at, N, au, av, aw, ax, O, j, l, P, q, Q i
	var n, h i
	var ay, az, aA, aB d
	r = 0
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if 1 < u(R+-1) {
		h = r
		goto a
	}
	o = 0
	S = Fn35437(m, l1)
	a = m.M
	if S != 0 {
		e = o
		goto b
	}
	k = l1 + 8
	T = Fn35436(m, k)
	a = m.M
	if T != 0 {
		e = o
		goto b
	}
	U = Fn35438(m, l1)
	a = m.M
	if U == 0 {
		e = o
		goto b
	}
	s = 0
	t = Fn35411(m, k)
	a = m.M
	V = Fn35439(m, k)
	a = m.M
	if t != s-V {
		e = s
		goto b
	}
	if t != 0 {
		e = 1
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	Y = Fn35440(m, k)
	a = m.M
	Z = Fn29555(m, W, X, Y)
	a = m.M
	e = base.B2i32(Z == -1)
b:
	if e == 0 {
		h = r
		goto a
	}
	b = l1 + 8
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	ac = Fn35440(m, b)
	a = m.M
	c = Fn29558(m, aa, ab, ac)
	a = m.M
	y = *I(p.Add(a, v(u(b))+8))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	af = Fn35441(m, b)
	a = m.M
	z = Fn29558(m, ad, ae, af)
	a = m.M
	if -1 < z {
		goto f
	}
	if 0 < c {
		goto e
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 12, 4)))
	C = 0
	ai = m.G0
	f = ai - 16
	m.G0 = f
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = ay
	az = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	*D(p.Add(a, u(f))) = az
	aj = Fn29370(m, f+8, f)
	a = m.M
	if aj == C {
		E = C
		goto g
	}
	ak = Fn29440(m, A, B)
	a = m.M
	E = ak
g:
	m.G0 = f + 16
	if E == 0 {
		goto h
	}
	al = *I(p.Add(a, v(u(b))+8))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 12, 4)))
	an = Fn35441(m, b)
	a = m.M
	ao = Fn35440(m, b)
	a = m.M
	F = Fn29558(m, am, an, ao)
	a = m.M
	j = F & c
	l = base.B2i32(0 < F)
d:
	P = 0
	if j < P {
		goto i
	}
	q = 1
j:
	if l != 0 {
		n = q
		goto c
	}
	if j < 0 {
		n = q
		goto c
	}
	h = P
a:
	return h
c:
	*I(p.Add(a, u(l0))) = n
	h = 1
	goto a
e:
	n = 1
	goto c
h:
	if -1 < c {
		h = 0
		goto a
	}
	n = 2
	goto c
k:
	Q = 0
	if Q < c {
		goto e
	}
	h = Q
	goto a
f:
	G = 0
	H = base.B2i32(G < c)
	if c < G {
		j = c
		l = H
		goto d
	}
	if z == 0 {
		j = c
		l = H
		goto d
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	L = 0
	ar = m.G0
	g = ar - 16
	m.G0 = g
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aA
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	*D(p.Add(a, u(g))) = aB
	as = Fn29370(m, g+8, g)
	a = m.M
	if as == L {
		N = L
		goto l
	}
	at = Fn29440(m, J, K)
	a = m.M
	N = at
l:
	m.G0 = g + 16
	if N == 0 {
		goto k
	}
	au = *I(p.Add(a, v(u(b))+8))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 4)))
	aw = Fn35441(m, b)
	a = m.M
	ax = Fn35440(m, b)
	a = m.M
	O = Fn29558(m, av, aw, ax)
	a = m.M
	j = O
	l = base.B2i32(0 < c) & base.B2i32(0 < O)
	goto d
i:
	q = 2
	goto j
}
func Fn35743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, Q, f, s, t, R, S, T, w, U, V, W, X, Y, c, Z i
	var aa, g, x, n, y, o, d, e, ab, ac, ad, ae, af, ag, z, ah i
	var ai, A, aj, ak, C, D, al, am, E, F, G, h, an, ao, H, K i
	var L, N, ap, aq, O, P, q, ar, as, at, k i
	var r j
	l = 0
	Q = m.G0
	f = Q - 32
	m.G0 = f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 4)))
	if s == l {
		k = l
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 80, 1))))
	if R != 1 {
		goto e
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	T = *I(p.Add(a, v(u(t))+56))
	if S == T {
		goto b
	}
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 80, 1))))
	if U != 1 {
		goto f
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	W = *I(p.Add(a, v(u(w))+56))
	if V == W {
		goto b
	}
f:
	X = Fn30044(m, l0)
	a = m.M
	if X == 2 {
		goto b
	}
	Y = Fn30044(m, l1)
	a = m.M
	if base.B2i32(Y == 2) == 0 {
		k = l
		goto a
	}
b:
	c = f + 8
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	g = l3 + 56
	x = Fn30044(m, l0)
	a = m.M
	n = base.B2i32(x == 2)
	y = Fn30044(m, l1)
	a = m.M
	o = base.B2i32(y == 2)
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = r
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 192, 4)))
	e = *I(p.Add(a, v(u(g))+188))
	ab = *I(p.Add(a, v(u(g))+164))
	ac = *I(p.Add(a, v(u(g))+168))
	if ab|ac != 0 {
		goto g
	}
	ad = *I(p.Add(a, u(g)))
	if ad != 2 {
		goto h
	}
	*I(p.Add(a, u(c))) = 2
	ae = i(*B(p.Add(a, v(u(g))+153)))
	if ae != 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+4)) = 2
	af = Fn29628(m, e, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = af
	ag = Fn29628(m, d, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = ag
	z = l3 + 64
	ah = Fn30018(m, Z, z)
	a = m.M
	*B(p.Add(a, v(u(c))+8)) = b(ah)
	ai = Fn30018(m, aa, z)
	a = m.M
	A = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))) = b(base.B2i32(d != A))
	*B(p.Add(a, v(u(c))+21)) = b(base.B2i32(e != A))
	*B(p.Add(a, v(u(c))+10)) = b(ai)
c:
	ap = Fn35755(m, l0, l1, c, l2, l3, 0, l5)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 209, 1))))
	if ap == 0 {
		q = 0
		goto j
	}
	P = 1
	q = base.B2i32(s == P) | (O ^ P)
j:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if ar == 0 {
		k = q
		goto a
	}
	as = Fn35755(m, l0, l1, f+20, l2, l3, 1, l5)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	k = q | as&(O^1)
a:
	m.G0 = f + 32
	return k & 1
g:
	G = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 1))) = b(base.B2i32(d == G))
	*B(p.Add(a, v(u(c))+8)) = b(base.B2i32(e == G))
	h = 1
	an = base.B2i32(d == h)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(an)
	ao = base.B2i32(e == h)
	*B(p.Add(a, v(u(c))+9)) = b(ao)
	if d == h {
		goto k
	}
	H = h
l:
	if y == 2 {
		goto m
	}
	K = 1
n:
	*I(p.Add(a, v(u(c))+4)) = K
	if e == h {
		goto o
	}
	L = 1
p:
	if x == 2 {
		goto q
	}
	N = 1
r:
	*I(p.Add(a, u(c))) = N
	goto c
h:
	al = Fn29628(m, e, n)
	a = m.M
	*I(p.Add(a, u(c))) = al
	am = Fn29628(m, d, o)
	a = m.M
	E = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 1))) = b(base.B2i32(d == E))
	*B(p.Add(a, v(u(c))+8)) = b(base.B2i32(e == E))
	*I(p.Add(a, v(u(c))+4)) = am
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(base.B2i32(d == F))
	*B(p.Add(a, v(u(c))+9)) = b(base.B2i32(e == F))
	goto c
i:
	aj = Fn29628(m, d, o)
	a = m.M
	*I(p.Add(a, v(u(c))+4)) = aj
	ak = Fn29628(m, e, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 2
	*I(p.Add(a, v(u(c))+12)) = ak
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 1))) = b(base.B2i32(e != C))
	D = -1
	*B(p.Add(a, v(u(c))+21)) = b(base.B2i32(e != D))
	*B(p.Add(a, v(u(c))+11)) = b(base.B2i32(d != D))
	*B(p.Add(a, v(u(c))+8)) = b(base.B2i32(d != C))
	goto c
k:
	H = 3
	goto l
m:
	K = H
	goto n
o:
	L = 3
	goto p
q:
	N = L
	goto r
d:
	return 0
}
func Fn35746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, Q, f, s, t, R, S, T, w, U, V, W, X, Y, c, Z i
	var aa, g, x, n, y, o, d, e, ab, ac, ad, ae, af, ag, z, ah i
	var ai, A, aj, ak, C, D, al, am, E, F, G, h, an, ao, H, K i
	var L, N, ap, aq, O, P, q, ar, as, at, k i
	var r j
	l = 0
	Q = m.G0
	f = Q - 32
	m.G0 = f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 4)))
	if s == l {
		k = l
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 80, 1))))
	if R != 1 {
		goto e
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	T = *I(p.Add(a, v(u(t))+56))
	if S == T {
		goto b
	}
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 80, 1))))
	if U != 1 {
		goto f
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	W = *I(p.Add(a, v(u(w))+56))
	if V == W {
		goto b
	}
f:
	X = Fn30044(m, l0)
	a = m.M
	if X == 2 {
		goto b
	}
	Y = Fn30044(m, l1)
	a = m.M
	if base.B2i32(Y == 2) == 0 {
		k = l
		goto a
	}
b:
	c = f + 8
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	g = l3 + 56
	x = Fn30044(m, l0)
	a = m.M
	n = base.B2i32(x == 2)
	y = Fn30044(m, l1)
	a = m.M
	o = base.B2i32(y == 2)
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = r
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 192, 4)))
	e = *I(p.Add(a, v(u(g))+188))
	ab = *I(p.Add(a, v(u(g))+164))
	ac = *I(p.Add(a, v(u(g))+168))
	if ab|ac != 0 {
		goto g
	}
	ad = *I(p.Add(a, u(g)))
	if ad != 2 {
		goto h
	}
	*I(p.Add(a, u(c))) = 2
	ae = i(*B(p.Add(a, v(u(g))+153)))
	if ae != 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+4)) = 2
	af = Fn29628(m, e, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = af
	ag = Fn29628(m, d, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = ag
	z = l3 + 64
	ah = Fn30018(m, Z, z)
	a = m.M
	*B(p.Add(a, v(u(c))+8)) = b(ah)
	ai = Fn30018(m, aa, z)
	a = m.M
	A = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))) = b(base.B2i32(d != A))
	*B(p.Add(a, v(u(c))+21)) = b(base.B2i32(e != A))
	*B(p.Add(a, v(u(c))+10)) = b(ai)
c:
	ap = Fn35754(m, l0, l1, c, l2, l3, 0, l5)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 209, 1))))
	if ap == 0 {
		q = 0
		goto j
	}
	P = 1
	q = base.B2i32(s == P) | (O ^ P)
j:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if ar == 0 {
		k = q
		goto a
	}
	as = Fn35754(m, l0, l1, f+20, l2, l3, 1, l5)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	k = q | as&(O^1)
a:
	m.G0 = f + 32
	return k & 1
g:
	G = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 1))) = b(base.B2i32(d == G))
	*B(p.Add(a, v(u(c))+8)) = b(base.B2i32(e == G))
	h = 1
	an = base.B2i32(d == h)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(an)
	ao = base.B2i32(e == h)
	*B(p.Add(a, v(u(c))+9)) = b(ao)
	if d == h {
		goto k
	}
	H = h
l:
	if y == 2 {
		goto m
	}
	K = 1
n:
	*I(p.Add(a, v(u(c))+4)) = K
	if e == h {
		goto o
	}
	L = 1
p:
	if x == 2 {
		goto q
	}
	N = 1
r:
	*I(p.Add(a, u(c))) = N
	goto c
h:
	al = Fn29628(m, e, n)
	a = m.M
	*I(p.Add(a, u(c))) = al
	am = Fn29628(m, d, o)
	a = m.M
	E = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 1))) = b(base.B2i32(d == E))
	*B(p.Add(a, v(u(c))+8)) = b(base.B2i32(e == E))
	*I(p.Add(a, v(u(c))+4)) = am
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(base.B2i32(d == F))
	*B(p.Add(a, v(u(c))+9)) = b(base.B2i32(e == F))
	goto c
i:
	aj = Fn29628(m, d, o)
	a = m.M
	*I(p.Add(a, v(u(c))+4)) = aj
	ak = Fn29628(m, e, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 2
	*I(p.Add(a, v(u(c))+12)) = ak
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 1))) = b(base.B2i32(e != C))
	D = -1
	*B(p.Add(a, v(u(c))+21)) = b(base.B2i32(e != D))
	*B(p.Add(a, v(u(c))+11)) = b(base.B2i32(d != D))
	*B(p.Add(a, v(u(c))+8)) = b(base.B2i32(d != C))
	goto c
k:
	H = 3
	goto l
m:
	K = H
	goto n
o:
	L = 3
	goto p
q:
	N = L
	goto r
d:
	return 0
}
func Fn35802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, D, E, F, b, n, G, H, J, c, o, K, L, N, q, O i
	var P, Q, R, S, r, e, s, T, U, V, W, X, t, w, x, Y i
	var Z, aa, ab, ac, y, f, z, ad, ae, af, ag, ah, A, g, h, B i
	var k, C, j, d i
	l = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if 1 < u(D+-1) {
		d = l
		goto a
	}
	E = Fn35804(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	if E == 0 {
		d = l
		goto a
	}
	b = l1 + 8
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	J = Fn35833(m, b)
	a = m.M
	c = Fn30039(m, b, G, H, J)
	a = m.M
	o = *I(p.Add(a, v(u(b))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	N = Fn35834(m, b)
	a = m.M
	q = Fn30039(m, b, K, L, N)
	a = m.M
	if -1 < q {
		goto f
	}
	if 0 < c {
		goto d
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	S = m.G0
	r = 32
	e = S - r
	m.G0 = e
	s = e + 16
	Fn29839(m, P, s)
	a = m.M
	Fn29839(m, R, e)
	a = m.M
	T = Fn29840(m, s, e)
	a = m.M
	m.G0 = e + r
	if T == 0 {
		goto g
	}
	U = *I(p.Add(a, v(u(b))+20))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	W = Fn35834(m, b)
	a = m.M
	X = Fn35833(m, b)
	a = m.M
	t = Fn30039(m, b, V, W, X)
	a = m.M
	g = t & c
	h = base.B2i32(0 < t)
c:
	B = 0
	if g < B {
		goto h
	}
	k = 1
i:
	if h != 0 {
		j = k
		goto b
	}
	if g < 0 {
		j = k
		goto b
	}
	d = B
a:
	return d
e:
	return 0
b:
	*I(p.Add(a, u(l0))) = j
	d = 1
	goto a
d:
	j = 1
	goto b
g:
	if -1 < c {
		d = 0
		goto a
	}
	j = 2
	goto b
j:
	C = 0
	if C < c {
		goto d
	}
	d = C
	goto a
f:
	w = 0
	x = base.B2i32(w < c)
	if c < w {
		g = c
		h = x
		goto c
	}
	if q == 0 {
		g = c
		h = x
		goto c
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	ac = m.G0
	y = 32
	f = ac - y
	m.G0 = f
	z = f + 16
	Fn29839(m, Z, z)
	a = m.M
	Fn29839(m, ab, f)
	a = m.M
	ad = Fn29840(m, z, f)
	a = m.M
	m.G0 = f + y
	if ad == 0 {
		goto j
	}
	ae = *I(p.Add(a, v(u(b))+20))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	ag = Fn35834(m, b)
	a = m.M
	ah = Fn35833(m, b)
	a = m.M
	A = Fn30039(m, b, af, ag, ah)
	a = m.M
	g = A
	h = base.B2i32(0 < c) & base.B2i32(0 < A)
	goto c
h:
	k = 2
	goto i
}
func Fn36558(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, o, b, q, r, s, t, w, d, e, x, f, y, g, z, A i
	var h, B, C, D, k, l, n, E, F, G, H, J i
	var K j
	_, _ = s, H
	c = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = c
	*I(p.Add(a, v(u(b))+24)) = 10845748
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, l1, b+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4))) = 15060140
	w = *I(p.Add(a, v(u(b))+28))
	d = w + 4
	e = Fn36559(m, l2, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	f = 0
	Fn52178(m, 1037, f, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return e
a:
	return 0
c:
	*I(p.Add(a, v(u(l2))+4)) = d
	g = *I(p.Add(a, u(l2)))
	if l0 == 0 {
		k = c
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+-48)), 0, 4)))
	h = l0 + A
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 12, 4)))
	K = m.T0[C].(func(*base.Module, i) j)(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = base.I32_wrap_i64(K)
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = k
	l = 4
	n = g + l
	*I(p.Add(a, v(u(b))+20)) = n
	E = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, v(u(b))+16)) = E
	*I(p.Add(a, v(u(b))+12)) = n
	*I(p.Add(a, v(u(b))+8)) = l0
	*I(p.Add(a, v(u(b))+4)) = 10845952
	F = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	H = m.T0[G].(func(*base.Module, i, i) i)(m, l1, b+l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn36729(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, r, e, s, f, g, t, h, w, k d
	var x, b, l, n, y, o, q, z i
	var A, B, C, E j
	c = d(0)
	x = m.G0
	b = x - 16
	m.G0 = b
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = A | 2199023255552
	l = *I(p.Add(a, v(u(l0))+8))
	if l == 0 {
		e = c
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	e = r
a:
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, v(u(l1))+16)) = B | 2199023255552
	n = *I(p.Add(a, v(u(l1))+8))
	if n == 0 {
		f = c
		goto b
	}
	s = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	f = s
b:
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_add(e, f)
	Fn36668(m, l0, b+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	C = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = C | 2199023255552
	g = d(0)
	o = *I(p.Add(a, v(u(l0))+8))
	if o == 0 {
		h = g
		goto d
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	h = t
d:
	E = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l1))+16)) = E | 2199023255552
	q = *I(p.Add(a, v(u(l1))+8))
	if q == 0 {
		k = g
		goto e
	}
	w = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	k = w
e:
	*D(p.Add(a, v(u(b))+8)) = base.F64_add(h, k)
	Fn36669(m, l0, b+8)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = b + 16
		return
	}
c:
	return
}
func Fn36792(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, n, f, o, q, g, r, s, t, h, w, x, y, z, A i
	var C, D, d, E, F, G, H, J, K, L, N, O, j, P, k, Q i
	var R, S, T, e i
	_, _ = C, S
	l = m.G0
	c = l - 64
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	g = m.T0[q].(func(*base.Module, i, i) i)(m, f, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+116))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(h)
	if h != 0 {
		e = 0
		goto c
	}
	if g != 0 {
		goto d
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 664, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = y
	Fn52178(m, 3037, 0, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	j = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(j)
	if j != 0 {
		k = 0
		goto e
	}
	P = Fn9923(m, l0)
	a = m.M
	k = P
e:
	e = k
c:
	m.G0 = c + 64
	return e
a:
	return 0
f:
	Q = *I(p.Add(a, u(d)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 96, 4)))
	S = m.T0[R].(func(*base.Module, i) i)(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = l1
	goto c
d:
	C = Fn28758(m, l1, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = Fn36690(m, c+32, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 664, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = H
	Fn52178(m, 3037, 0, c+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
g:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	N = Fn36655(m, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto f
	}
	goto b
	goto b
}
func Fn37012(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, r, e, s, f, g, t, h, w, k d
	var x, b, l, n, y, o, q, z i
	var A, B, C, E j
	c = d(0)
	x = m.G0
	b = x - 16
	m.G0 = b
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = A | 2199023255552
	l = *I(p.Add(a, v(u(l0))+8))
	if l == 0 {
		e = c
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	e = r
a:
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, v(u(l1))+16)) = B | 2199023255552
	n = *I(p.Add(a, v(u(l1))+8))
	if n == 0 {
		f = c
		goto b
	}
	s = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	f = s
b:
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_sub(e, f)
	Fn36668(m, l0, b+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	C = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = C | 2199023255552
	g = d(0)
	o = *I(p.Add(a, v(u(l0))+8))
	if o == 0 {
		h = g
		goto d
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	h = t
d:
	E = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l1))+16)) = E | 2199023255552
	q = *I(p.Add(a, v(u(l1))+8))
	if q == 0 {
		k = g
		goto e
	}
	w = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	k = w
e:
	*D(p.Add(a, v(u(b))+8)) = base.F64_sub(h, k)
	Fn36669(m, l0, b+8)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = b + 16
		return
	}
c:
	return
}
func Fn37138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, t, w, x, y, z, A, C, E i
	var F, G, H, J, K, e i
	var f, L, N, g, h d
	var O j
	_ = F
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(r)
d:
	e = 0
e:
	m.G0 = c + 32
	return e
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(A)
	goto d
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto f
a:
	E = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	if E == 0 {
		goto i
	}
	m.ExcPending = 1
	goto b
c:
	if l0 != 0 {
		goto j
	}
	f = d(0)
	g = f
	h = f
k:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = h
	*D(p.Add(a, v(u(c))+16)) = g
	*I(p.Add(a, v(u(c))+8)) = 10888472
	A = Fn37063(m, c+8, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto h
j:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 116, 4)))
	L = m.T0[t].(func(*base.Module, i) d)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 120, 4)))
	N = m.T0[y].(func(*base.Module, i) d)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = L
	h = N
	goto k
i:
	m.G0 = c
	F = Fn9042(m, i(O))
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	Fn25233(m, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	e = 1
	goto e
g:
	return 0
}
func Fn37634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, k, Z, l, aa, n, o, q, r, ab, s, t, w, x, f, y i
	var z, A, B, ac, C, E, F, ad, b, ae, af, G, g, H, I, ag i
	var c, ah, ai, K, L, N, h, O, P, aj, e, ak, al, Q, R, S i
	var T, U, V, W, X i
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB j
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR j
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 d
	Y = m.G0
	k = Y - 64
	m.G0 = k
	Z = m.G0
	l = Z - 112
	m.G0 = l
	aa = Fn29593(m, l1, l0)
	a = m.M
	n = Fn29593(m, l2, l1)
	a = m.M
	if aa != 0 {
		f = l0 + 8
		if n == 0 {
			ay = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
			az = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
			*J(p.Add(a, u(f))) = az
			V = 16
			A = l0 + V
			aA = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
			B = l1 + V
			aB = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
			*J(p.Add(a, u(A))) = aB
			*J(p.Add(a, v(u(l1))+8)) = ay
			*J(p.Add(a, u(B))) = aA
			ac = Fn29593(m, l2, l1)
			a = m.M
			if ac == 0 {
			} else {
				C = l1 + 8
				aC = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
				aD = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
				*J(p.Add(a, u(C))) = aD
				X = 16
				E = l1 + X
				aE = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
				F = l2 + X
				aF = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
				*J(p.Add(a, u(E))) = aF
				*J(p.Add(a, v(u(l2))+8)) = aC
				*J(p.Add(a, u(F))) = aE
			}
		} else {
			au = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
			av = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
			*J(p.Add(a, u(f))) = av
			W = 16
			y = l0 + W
			aw = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
			z = l2 + W
			ax = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
			*J(p.Add(a, u(y))) = ax
			*J(p.Add(a, v(u(l2))+8)) = au
			*J(p.Add(a, u(z))) = aw
		}
	} else {
		if n == 0 {
		} else {
			am = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
			an = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
			*J(p.Add(a, v(u(l1))+8)) = an
			o = 16
			q = l1 + o
			ao = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
			r = l2 + o
			ap = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
			*J(p.Add(a, u(q))) = ap
			*J(p.Add(a, v(u(l2))+8)) = am
			*J(p.Add(a, u(r))) = ao
			ab = Fn29593(m, l1, l0)
			a = m.M
			if ab == 0 {
			} else {
				aq = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
				s = l1 + 8
				ar = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
				*J(p.Add(a, v(u(l0))+8)) = ar
				t = 16
				w = l0 + t
				as = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
				x = l1 + t
				at = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
				*J(p.Add(a, u(w))) = at
				*J(p.Add(a, u(s))) = aq
				*J(p.Add(a, u(x))) = as
			}
		}
	}
	m.G0 = l + 112
	ad = m.G0
	b = ad - 16
	m.G0 = b
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = aS
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, u(b))) = aT
	ae = Fn29370(m, b+8, b)
	a = m.M
	if ae == 0 {
		aU = *D(p.Add(a, v(u(b))+8))
		aV = *D(p.Add(a, u(b)))
		G = base.F64_lt(aU, aV)
	} else {
		af = Fn29595(m, l3, l2)
		a = m.M
		G = af
	}
	m.G0 = b + 16
	if G == 0 {
	} else {
		aG = *J(p.Add(a, v(u(l2))+8))
		aH = *J(p.Add(a, v(u(l3))+8))
		*J(p.Add(a, v(u(l2))+8)) = aH
		g = 16
		H = l2 + g
		aI = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
		I = l3 + g
		aJ = *J(p.Add(a, base.MemoryEA(m, v(u(I)), 0, 8)))
		*J(p.Add(a, u(H))) = aJ
		*J(p.Add(a, v(u(l3))+8)) = aG
		*J(p.Add(a, u(I))) = aI
		ag = m.G0
		c = ag - g
		m.G0 = c
		aW = *D(p.Add(a, v(u(l2))+8))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aW
		aX = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		*D(p.Add(a, u(c))) = aX
		ah = Fn29370(m, c+8, c)
		a = m.M
		if ah == 0 {
			aY = *D(p.Add(a, v(u(c))+8))
			aZ = *D(p.Add(a, u(c)))
			K = base.F64_lt(aY, aZ)
		} else {
			ai = Fn29595(m, l2, l1)
			a = m.M
			K = ai
		}
		m.G0 = c + 16
		if K == 0 {
		} else {
			aK = *J(p.Add(a, v(u(l1))+8))
			L = 8
			N = l2 + L
			aL = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
			*J(p.Add(a, v(u(l1))+8)) = aL
			h = 16
			O = l1 + h
			aM = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
			P = l2 + h
			aN = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
			*J(p.Add(a, u(O))) = aN
			*J(p.Add(a, u(N))) = aK
			*J(p.Add(a, u(P))) = aM
			aj = m.G0
			e = aj - h
			m.G0 = e
			a0 = *D(p.Add(a, v(u(l1))+8))
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = a0
			a1 = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
			*D(p.Add(a, u(e))) = a1
			ak = Fn29370(m, e+L, e)
			a = m.M
			if ak == 0 {
				a2 = *D(p.Add(a, v(u(e))+8))
				a3 = *D(p.Add(a, u(e)))
				Q = base.F64_lt(a2, a3)
			} else {
				al = Fn29595(m, l1, l0)
				a = m.M
				Q = al
			}
			m.G0 = e + 16
			if Q == 0 {
			} else {
				aO = *J(p.Add(a, v(u(l0))+8))
				R = l1 + 8
				aP = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
				*J(p.Add(a, v(u(l0))+8)) = aP
				S = 16
				T = l0 + S
				aQ = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
				U = l1 + S
				aR = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
				*J(p.Add(a, u(T))) = aR
				*J(p.Add(a, u(R))) = aO
				*J(p.Add(a, u(U))) = aQ
			}
		}
	}
	m.G0 = k + 64
	return
}
func Fn37708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, w, c, d, e, x, y, f, g, h, k, z, A i
	var l, n, o, q i
	var B, C, D, E, F, G, H, I, K, L, N, O j
	r = m.G0
	b = r - 64
	m.G0 = b
	Fn37711(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn30381(m, l3, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, v(u(l2))+8)) = C
	c = 16
	d = l2 + c
	D = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	e = l3 + c
	E = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(d))) = E
	*J(p.Add(a, v(u(l3))+8)) = B
	*J(p.Add(a, u(e))) = D
	x = Fn30381(m, l2, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	f = l2 + 8
	G = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, v(u(l1))+8)) = G
	g = 16
	h = l1 + g
	H = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	k = l2 + g
	I = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(h))) = I
	*J(p.Add(a, u(f))) = F
	*J(p.Add(a, u(k))) = H
	z = Fn30381(m, l1, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	l = l1 + 8
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	n = 16
	o = l0 + n
	N = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	q = l1 + n
	O = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(o))) = O
	*J(p.Add(a, u(l))) = K
	*J(p.Add(a, u(q))) = N
b:
	m.G0 = b + 64
	return
a:
	return
}
func Fn37846(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, r, s, t, w, x, y, z, A, B, C, E, F, G, H i
	var c, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y i
	var Z, b i
	var e, f, g, h, j, k, l, n d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	E = *I(p.Add(a, u(l1)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = 0
	if base.F64_lt(f, g) != 0 {
		b = c
		goto b
	}
	h = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	if base.F64_lt(h, e) != 0 {
		b = c
		goto b
	}
	J = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 12, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 8)))
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 8)))
	S = *I(p.Add(a, u(l1)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 8)))
	W = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 20, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if base.F64_lt(k, l) != 0 {
		b = c
		goto b
	}
	n = *D(p.Add(a, base.MemoryEA(m, v(u(Y)), 16, 8)))
	if base.F64_lt(n, j) != 0 {
		b = c
		goto b
	}
	b = base.F64_eq(k, l) | base.F64_eq(n, j) | (base.F64_eq(f, g) | base.F64_eq(h, e))
b:
	return b
a:
	return 0
}
func Fn37847(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, r, s, t, w, x, y, z, A, B, C, E, F, G, H i
	var c, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y i
	var Z, b i
	var e, f, g, h, j, k, l, n d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	E = *I(p.Add(a, u(l1)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = 0
	if base.F64_lt(f, g) != 0 {
		b = c
		goto b
	}
	h = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	if base.F64_lt(h, e) != 0 {
		b = c
		goto b
	}
	J = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 12, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 8)))
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 8)))
	S = *I(p.Add(a, u(l1)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 8)))
	W = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 20, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if base.F64_lt(k, l) != 0 {
		b = c
		goto b
	}
	n = *D(p.Add(a, base.MemoryEA(m, v(u(Y)), 16, 8)))
	if base.F64_lt(n, j) != 0 {
		b = c
		goto b
	}
	b = base.F64_eq(k, l) | base.F64_eq(n, j) | (base.F64_eq(f, g) | base.F64_eq(h, e))
b:
	return b
a:
	return 0
}
func Fn37940(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, d, h, z, l, A, j, n, C, D, E, F, G, c, H, J i
	var o, K, L, N, O, e, P, q, Q, R, S, f, T, U, r, V i
	var W, X, Y, s, Z, aa, ab, g, ac, ad, t, ae, af, ag, w, ah i
	var x, ai, aj, y, ak i
	if l1 < l2 {
		goto e
	}
	k = l1
f:
	d = l1
	h = l1 * 24
g:
	if k == d {
		goto h
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if z == 7 {
		goto a
	}
	l = *I(p.Add(a, u(l0)))
	if -1 < d {
		goto i
	}
	j = l + 4
j:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	if n == C {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, v(u(l0))+16))
	F = Fn30711(m, n, D, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto k
	}
	c = *I(p.Add(a, v(u(l0))+12))
	if F < 1 {
		goto l
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	o = J + -48
	if 22 < u(o) {
		goto b
	}
	if i(1)<<(uint(o)%32)&4194307 == 0 {
		goto b
	}
	K = 1
	*B(p.Add(a, v(u(c))+9)) = b(K)
m:
	O = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = O | 1
	e = *I(p.Add(a, v(u(l0))+12))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 3, 1))))
	if q == 70 {
		goto n
	}
	if q != 48 {
		goto o
	}
n:
	Q = 1
	*B(p.Add(a, v(u(e))+9)) = b(Q)
p:
	f = *I(p.Add(a, v(u(l0))+12))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 6, 1))))
	r = U + -48
	if 22 < u(r) {
		goto c
	}
	if i(1)<<(uint(r)%32)&4194307 == 0 {
		goto c
	}
	V = 1
	*B(p.Add(a, v(u(f))+9)) = b(V)
q:
	w = 4
r:
	ah = *I(p.Add(a, v(u(l0))+20))
	x = ah | w
	*I(p.Add(a, v(u(l0))+20)) = x
	if x == 7 {
		y = 1
		goto s
	}
	ai = *I(p.Add(a, v(u(l0))+12))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 9, 1))))
	y = aj
s:
	ak = y & 1
	*B(p.Add(a, v(u(l0))+8)) = b(ak)
a:
	d = d + 1
	h = h + 24
	goto g
e:
	k = l2
	goto f
h:
	return
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	j = A + h
	goto j
k:
	return
l:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 5, 1))))
	if s == 70 {
		goto t
	}
	if s != 48 {
		goto u
	}
t:
	Z = 1
	*B(p.Add(a, v(u(c))+9)) = b(Z)
v:
	g = *I(p.Add(a, v(u(l0))+12))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 2, 1))))
	t = ad + -48
	if 22 < u(t) {
		goto d
	}
	if i(1)<<(uint(t)%32)&4194307 == 0 {
		goto d
	}
	ae = 1
	*B(p.Add(a, v(u(g))+9)) = b(ae)
w:
	w = 2
	goto r
b:
	L = i(*B(p.Add(a, u(c))))
	if 247 < u((L+-58)&255) {
		goto x
	}
	N = 50
	*B(p.Add(a, u(c))) = b(N)
x:
	goto m
o:
	R = i(*B(p.Add(a, v(u(e))+3)))
	if 246 < u((R+-58)&255) {
		goto y
	}
	S = 49
	*B(p.Add(a, v(u(e))+3)) = b(S)
y:
	goto p
c:
	W = i(*B(p.Add(a, v(u(f))+6)))
	if 247 < u((W+-58)&255) {
		goto z
	}
	X = 50
	*B(p.Add(a, v(u(f))+6)) = b(X)
z:
	goto q
u:
	aa = i(*B(p.Add(a, v(u(c))+5)))
	if 246 < u((aa+-58)&255) {
		goto A
	}
	ab = 49
	*B(p.Add(a, v(u(c))+5)) = b(ab)
A:
	goto v
d:
	af = i(*B(p.Add(a, v(u(g))+2)))
	if 247 < u((af+-58)&255) {
		goto B
	}
	ag = 50
	*B(p.Add(a, v(u(g))+2)) = b(ag)
B:
	goto w
}
func Fn38092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, R, o, S, k, T, U, s, t, V, w, W, X, Y, Z, e i
	var b, x, aa, ab, ac, c, y, ad, ae, af, z, ag, A, ah, B, C i
	var ai, f, aj, ak, E, al, am, an, ao, F, G, H, ap, J, aq, K i
	var L, ar, g, as, at, N, au, av, aw, ax, O, j, l, P, q, Q i
	var n, h i
	var ay, az, aA, aB d
	r = 0
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if 1 < u(R+-1) {
		h = r
		goto a
	}
	o = 0
	S = Fn35437(m, l1)
	a = m.M
	if S != 0 {
		e = o
		goto b
	}
	k = l1 + 8
	T = Fn35436(m, k)
	a = m.M
	if T != 0 {
		e = o
		goto b
	}
	U = Fn35438(m, l1)
	a = m.M
	if U == 0 {
		e = o
		goto b
	}
	s = 0
	t = Fn35411(m, k)
	a = m.M
	V = Fn35439(m, k)
	a = m.M
	if t != s-V {
		e = s
		goto b
	}
	if t != 0 {
		e = 1
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	Y = Fn35440(m, k)
	a = m.M
	Z = Fn29555(m, W, X, Y)
	a = m.M
	e = base.B2i32(Z == -1)
b:
	if e == 0 {
		h = r
		goto a
	}
	b = l1 + 8
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	ac = Fn35440(m, b)
	a = m.M
	c = Fn29558(m, aa, ab, ac)
	a = m.M
	y = *I(p.Add(a, v(u(b))+8))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	af = Fn35441(m, b)
	a = m.M
	z = Fn29558(m, ad, ae, af)
	a = m.M
	if -1 < z {
		goto f
	}
	if 0 < c {
		goto e
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 12, 4)))
	C = 0
	ai = m.G0
	f = ai - 16
	m.G0 = f
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = ay
	az = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	*D(p.Add(a, u(f))) = az
	aj = Fn29370(m, f+8, f)
	a = m.M
	if aj == C {
		E = C
		goto g
	}
	ak = Fn29440(m, A, B)
	a = m.M
	E = ak
g:
	m.G0 = f + 16
	if E == 0 {
		goto h
	}
	al = *I(p.Add(a, v(u(b))+8))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 12, 4)))
	an = Fn35441(m, b)
	a = m.M
	ao = Fn35440(m, b)
	a = m.M
	F = Fn29558(m, am, an, ao)
	a = m.M
	j = F & c
	l = base.B2i32(0 < F)
d:
	P = 0
	if j < P {
		goto i
	}
	q = 1
j:
	if l != 0 {
		n = q
		goto c
	}
	if j < 0 {
		n = q
		goto c
	}
	h = P
a:
	return h
c:
	*I(p.Add(a, u(l0))) = n
	h = 1
	goto a
e:
	n = 1
	goto c
h:
	if -1 < c {
		h = 0
		goto a
	}
	n = 2
	goto c
k:
	Q = 0
	if Q < c {
		goto e
	}
	h = Q
	goto a
f:
	G = 0
	H = base.B2i32(G < c)
	if c < G {
		j = c
		l = H
		goto d
	}
	if z == 0 {
		j = c
		l = H
		goto d
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	L = 0
	ar = m.G0
	g = ar - 16
	m.G0 = g
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aA
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	*D(p.Add(a, u(g))) = aB
	as = Fn29370(m, g+8, g)
	a = m.M
	if as == L {
		N = L
		goto l
	}
	at = Fn29440(m, J, K)
	a = m.M
	N = at
l:
	m.G0 = g + 16
	if N == 0 {
		goto k
	}
	au = *I(p.Add(a, v(u(b))+8))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 4)))
	aw = Fn35441(m, b)
	a = m.M
	ax = Fn35440(m, b)
	a = m.M
	O = Fn29558(m, av, aw, ax)
	a = m.M
	j = O
	l = base.B2i32(0 < c) & base.B2i32(0 < O)
	goto d
i:
	q = 2
	goto j
}
func Fn38400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, D, E, F, b, n, G, H, J, c, o, K, L, N, q, O i
	var P, Q, R, S, r, e, s, T, U, V, W, X, t, w, x, Y i
	var Z, aa, ab, ac, y, f, z, ad, ae, af, ag, ah, A, g, h, B i
	var k, C, j, d i
	l = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if 1 < u(D+-1) {
		d = l
		goto a
	}
	E = Fn35804(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	if E == 0 {
		d = l
		goto a
	}
	b = l1 + 8
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	J = Fn35833(m, b)
	a = m.M
	c = Fn30039(m, b, G, H, J)
	a = m.M
	o = *I(p.Add(a, v(u(b))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	N = Fn35834(m, b)
	a = m.M
	q = Fn30039(m, b, K, L, N)
	a = m.M
	if -1 < q {
		goto f
	}
	if 0 < c {
		goto d
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	S = m.G0
	r = 32
	e = S - r
	m.G0 = e
	s = e + 16
	Fn29839(m, P, s)
	a = m.M
	Fn29839(m, R, e)
	a = m.M
	T = Fn29840(m, s, e)
	a = m.M
	m.G0 = e + r
	if T == 0 {
		goto g
	}
	U = *I(p.Add(a, v(u(b))+20))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	W = Fn35834(m, b)
	a = m.M
	X = Fn35833(m, b)
	a = m.M
	t = Fn30039(m, b, V, W, X)
	a = m.M
	g = t & c
	h = base.B2i32(0 < t)
c:
	B = 0
	if g < B {
		goto h
	}
	k = 1
i:
	if h != 0 {
		j = k
		goto b
	}
	if g < 0 {
		j = k
		goto b
	}
	d = B
a:
	return d
e:
	return 0
b:
	*I(p.Add(a, u(l0))) = j
	d = 1
	goto a
d:
	j = 1
	goto b
g:
	if -1 < c {
		d = 0
		goto a
	}
	j = 2
	goto b
j:
	C = 0
	if C < c {
		goto d
	}
	d = C
	goto a
f:
	w = 0
	x = base.B2i32(w < c)
	if c < w {
		g = c
		h = x
		goto c
	}
	if q == 0 {
		g = c
		h = x
		goto c
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	ac = m.G0
	y = 32
	f = ac - y
	m.G0 = f
	z = f + 16
	Fn29839(m, Z, z)
	a = m.M
	Fn29839(m, ab, f)
	a = m.M
	ad = Fn29840(m, z, f)
	a = m.M
	m.G0 = f + y
	if ad == 0 {
		goto j
	}
	ae = *I(p.Add(a, v(u(b))+20))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	ag = Fn35834(m, b)
	a = m.M
	ah = Fn35833(m, b)
	a = m.M
	A = Fn30039(m, b, af, ag, ah)
	a = m.M
	g = A
	h = base.B2i32(0 < c) & base.B2i32(0 < A)
	goto c
h:
	k = 2
	goto i
}
func Fn39102(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, d, h, z, l, A, j, n, C, D, E, F, G, c, H, J i
	var o, K, L, N, O, e, P, q, Q, R, S, f, T, U, r, V i
	var W, X, Y, s, Z, aa, ab, g, ac, ad, t, ae, af, ag, w, ah i
	var x, ai, aj, y, ak i
	if l1 < l2 {
		goto e
	}
	k = l1
f:
	d = l1
	h = l1 * 24
g:
	if k == d {
		goto h
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if z == 7 {
		goto a
	}
	l = *I(p.Add(a, u(l0)))
	if -1 < d {
		goto i
	}
	j = l + 4
j:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	if n == C {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, v(u(l0))+16))
	F = Fn30373(m, n, D, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto k
	}
	c = *I(p.Add(a, v(u(l0))+12))
	if F < 1 {
		goto l
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	o = J + -48
	if 22 < u(o) {
		goto b
	}
	if i(1)<<(uint(o)%32)&4194307 == 0 {
		goto b
	}
	K = 1
	*B(p.Add(a, v(u(c))+9)) = b(K)
m:
	O = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = O | 1
	e = *I(p.Add(a, v(u(l0))+12))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 3, 1))))
	if q == 70 {
		goto n
	}
	if q != 48 {
		goto o
	}
n:
	Q = 1
	*B(p.Add(a, v(u(e))+9)) = b(Q)
p:
	f = *I(p.Add(a, v(u(l0))+12))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 6, 1))))
	r = U + -48
	if 22 < u(r) {
		goto c
	}
	if i(1)<<(uint(r)%32)&4194307 == 0 {
		goto c
	}
	V = 1
	*B(p.Add(a, v(u(f))+9)) = b(V)
q:
	w = 4
r:
	ah = *I(p.Add(a, v(u(l0))+20))
	x = ah | w
	*I(p.Add(a, v(u(l0))+20)) = x
	if x == 7 {
		y = 1
		goto s
	}
	ai = *I(p.Add(a, v(u(l0))+12))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 9, 1))))
	y = aj
s:
	ak = y & 1
	*B(p.Add(a, v(u(l0))+8)) = b(ak)
a:
	d = d + 1
	h = h + 24
	goto g
e:
	k = l2
	goto f
h:
	return
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	j = A + h
	goto j
k:
	return
l:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 5, 1))))
	if s == 70 {
		goto t
	}
	if s != 48 {
		goto u
	}
t:
	Z = 1
	*B(p.Add(a, v(u(c))+9)) = b(Z)
v:
	g = *I(p.Add(a, v(u(l0))+12))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 2, 1))))
	t = ad + -48
	if 22 < u(t) {
		goto d
	}
	if i(1)<<(uint(t)%32)&4194307 == 0 {
		goto d
	}
	ae = 1
	*B(p.Add(a, v(u(g))+9)) = b(ae)
w:
	w = 2
	goto r
b:
	L = i(*B(p.Add(a, u(c))))
	if 247 < u((L+-58)&255) {
		goto x
	}
	N = 50
	*B(p.Add(a, u(c))) = b(N)
x:
	goto m
o:
	R = i(*B(p.Add(a, v(u(e))+3)))
	if 246 < u((R+-58)&255) {
		goto y
	}
	S = 49
	*B(p.Add(a, v(u(e))+3)) = b(S)
y:
	goto p
c:
	W = i(*B(p.Add(a, v(u(f))+6)))
	if 247 < u((W+-58)&255) {
		goto z
	}
	X = 50
	*B(p.Add(a, v(u(f))+6)) = b(X)
z:
	goto q
u:
	aa = i(*B(p.Add(a, v(u(c))+5)))
	if 246 < u((aa+-58)&255) {
		goto A
	}
	ab = 49
	*B(p.Add(a, v(u(c))+5)) = b(ab)
A:
	goto v
d:
	af = i(*B(p.Add(a, v(u(g))+2)))
	if 247 < u((af+-58)&255) {
		goto B
	}
	ag = 50
	*B(p.Add(a, v(u(g))+2)) = b(ag)
B:
	goto w
}
func Fn39655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, Q, f, s, t, R, S, T, w, U, V, W, X, Y, c, Z i
	var aa, g, x, n, y, o, d, e, ab, ac, ad, ae, af, ag, z, ah i
	var ai, A, aj, ak, C, D, al, am, E, F, G, h, an, ao, H, K i
	var L, N, ap, aq, O, P, q, ar, as, at, k i
	var r j
	l = 0
	Q = m.G0
	f = Q - 32
	m.G0 = f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 4)))
	if s == l {
		k = l
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 80, 1))))
	if R != 1 {
		goto e
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	T = *I(p.Add(a, v(u(t))+56))
	if S == T {
		goto b
	}
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 80, 1))))
	if U != 1 {
		goto f
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	W = *I(p.Add(a, v(u(w))+56))
	if V == W {
		goto b
	}
f:
	X = Fn39690(m, l0)
	a = m.M
	if X == 2 {
		goto b
	}
	Y = Fn39690(m, l1)
	a = m.M
	if base.B2i32(Y == 2) == 0 {
		k = l
		goto a
	}
b:
	c = f + 8
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	g = l3 + 56
	x = Fn39690(m, l0)
	a = m.M
	n = base.B2i32(x == 2)
	y = Fn39690(m, l1)
	a = m.M
	o = base.B2i32(y == 2)
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = r
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 192, 4)))
	e = *I(p.Add(a, v(u(g))+188))
	ab = *I(p.Add(a, v(u(g))+164))
	ac = *I(p.Add(a, v(u(g))+168))
	if ab|ac != 0 {
		goto g
	}
	ad = *I(p.Add(a, u(g)))
	if ad != 2 {
		goto h
	}
	*I(p.Add(a, u(c))) = 2
	ae = i(*B(p.Add(a, v(u(g))+153)))
	if ae != 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+4)) = 2
	af = Fn29628(m, e, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = af
	ag = Fn29628(m, d, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = ag
	z = l3 + 64
	ah = Fn30018(m, Z, z)
	a = m.M
	*B(p.Add(a, v(u(c))+8)) = b(ah)
	ai = Fn30018(m, aa, z)
	a = m.M
	A = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))) = b(base.B2i32(d != A))
	*B(p.Add(a, v(u(c))+21)) = b(base.B2i32(e != A))
	*B(p.Add(a, v(u(c))+10)) = b(ai)
c:
	ap = Fn39677(m, l0, l1, c, l2, l3, 0, l5)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 209, 1))))
	if ap == 0 {
		q = 0
		goto j
	}
	P = 1
	q = base.B2i32(s == P) | (O ^ P)
j:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if ar == 0 {
		k = q
		goto a
	}
	as = Fn39677(m, l0, l1, f+20, l2, l3, 1, l5)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	k = q | as&(O^1)
a:
	m.G0 = f + 32
	return k & 1
g:
	G = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 1))) = b(base.B2i32(d == G))
	*B(p.Add(a, v(u(c))+8)) = b(base.B2i32(e == G))
	h = 1
	an = base.B2i32(d == h)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(an)
	ao = base.B2i32(e == h)
	*B(p.Add(a, v(u(c))+9)) = b(ao)
	if d == h {
		goto k
	}
	H = h
l:
	if y == 2 {
		goto m
	}
	K = 1
n:
	*I(p.Add(a, v(u(c))+4)) = K
	if e == h {
		goto o
	}
	L = 1
p:
	if x == 2 {
		goto q
	}
	N = 1
r:
	*I(p.Add(a, u(c))) = N
	goto c
h:
	al = Fn29628(m, e, n)
	a = m.M
	*I(p.Add(a, u(c))) = al
	am = Fn29628(m, d, o)
	a = m.M
	E = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 1))) = b(base.B2i32(d == E))
	*B(p.Add(a, v(u(c))+8)) = b(base.B2i32(e == E))
	*I(p.Add(a, v(u(c))+4)) = am
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(base.B2i32(d == F))
	*B(p.Add(a, v(u(c))+9)) = b(base.B2i32(e == F))
	goto c
i:
	aj = Fn29628(m, d, o)
	a = m.M
	*I(p.Add(a, v(u(c))+4)) = aj
	ak = Fn29628(m, e, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 2
	*I(p.Add(a, v(u(c))+12)) = ak
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 1))) = b(base.B2i32(e != C))
	D = -1
	*B(p.Add(a, v(u(c))+21)) = b(base.B2i32(e != D))
	*B(p.Add(a, v(u(c))+11)) = b(base.B2i32(d != D))
	*B(p.Add(a, v(u(c))+8)) = b(base.B2i32(d != C))
	goto c
k:
	H = 3
	goto l
m:
	K = H
	goto n
o:
	L = 3
	goto p
q:
	N = L
	goto r
d:
	return 0
}
func Fn39667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, Q, f, s, t, R, S, T, w, U, V, W, X, Y, c, Z i
	var aa, g, x, n, y, o, d, e, ab, ac, ad, ae, af, ag, z, ah i
	var ai, A, aj, ak, C, D, al, am, E, F, G, h, an, ao, H, K i
	var L, N, ap, aq, O, P, q, ar, as, at, k i
	var r j
	l = 0
	Q = m.G0
	f = Q - 32
	m.G0 = f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 4)))
	if s == l {
		k = l
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 80, 1))))
	if R != 1 {
		goto e
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	T = *I(p.Add(a, v(u(t))+56))
	if S == T {
		goto b
	}
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 80, 1))))
	if U != 1 {
		goto f
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	W = *I(p.Add(a, v(u(w))+56))
	if V == W {
		goto b
	}
f:
	X = Fn39690(m, l0)
	a = m.M
	if X == 2 {
		goto b
	}
	Y = Fn39690(m, l1)
	a = m.M
	if base.B2i32(Y == 2) == 0 {
		k = l
		goto a
	}
b:
	c = f + 8
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	g = l3 + 56
	x = Fn39690(m, l0)
	a = m.M
	n = base.B2i32(x == 2)
	y = Fn39690(m, l1)
	a = m.M
	o = base.B2i32(y == 2)
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = r
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 192, 4)))
	e = *I(p.Add(a, v(u(g))+188))
	ab = *I(p.Add(a, v(u(g))+164))
	ac = *I(p.Add(a, v(u(g))+168))
	if ab|ac != 0 {
		goto g
	}
	ad = *I(p.Add(a, u(g)))
	if ad != 2 {
		goto h
	}
	*I(p.Add(a, u(c))) = 2
	ae = i(*B(p.Add(a, v(u(g))+153)))
	if ae != 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+4)) = 2
	af = Fn29628(m, e, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = af
	ag = Fn29628(m, d, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = ag
	z = l3 + 64
	ah = Fn30018(m, Z, z)
	a = m.M
	*B(p.Add(a, v(u(c))+8)) = b(ah)
	ai = Fn30018(m, aa, z)
	a = m.M
	A = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))) = b(base.B2i32(d != A))
	*B(p.Add(a, v(u(c))+21)) = b(base.B2i32(e != A))
	*B(p.Add(a, v(u(c))+10)) = b(ai)
c:
	ap = Fn39676(m, l0, l1, c, l2, l3, 0, l5)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 209, 1))))
	if ap == 0 {
		q = 0
		goto j
	}
	P = 1
	q = base.B2i32(s == P) | (O ^ P)
j:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if ar == 0 {
		k = q
		goto a
	}
	as = Fn39676(m, l0, l1, f+20, l2, l3, 1, l5)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	k = q | as&(O^1)
a:
	m.G0 = f + 32
	return k & 1
g:
	G = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 1))) = b(base.B2i32(d == G))
	*B(p.Add(a, v(u(c))+8)) = b(base.B2i32(e == G))
	h = 1
	an = base.B2i32(d == h)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(an)
	ao = base.B2i32(e == h)
	*B(p.Add(a, v(u(c))+9)) = b(ao)
	if d == h {
		goto k
	}
	H = h
l:
	if y == 2 {
		goto m
	}
	K = 1
n:
	*I(p.Add(a, v(u(c))+4)) = K
	if e == h {
		goto o
	}
	L = 1
p:
	if x == 2 {
		goto q
	}
	N = 1
r:
	*I(p.Add(a, u(c))) = N
	goto c
h:
	al = Fn29628(m, e, n)
	a = m.M
	*I(p.Add(a, u(c))) = al
	am = Fn29628(m, d, o)
	a = m.M
	E = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 1))) = b(base.B2i32(d == E))
	*B(p.Add(a, v(u(c))+8)) = b(base.B2i32(e == E))
	*I(p.Add(a, v(u(c))+4)) = am
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(base.B2i32(d == F))
	*B(p.Add(a, v(u(c))+9)) = b(base.B2i32(e == F))
	goto c
i:
	aj = Fn29628(m, d, o)
	a = m.M
	*I(p.Add(a, v(u(c))+4)) = aj
	ak = Fn29628(m, e, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 2
	*I(p.Add(a, v(u(c))+12)) = ak
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 1))) = b(base.B2i32(e != C))
	D = -1
	*B(p.Add(a, v(u(c))+21)) = b(base.B2i32(e != D))
	*B(p.Add(a, v(u(c))+11)) = b(base.B2i32(d != D))
	*B(p.Add(a, v(u(c))+8)) = b(base.B2i32(d != C))
	goto c
k:
	H = 3
	goto l
m:
	K = H
	goto n
o:
	L = 3
	goto p
q:
	N = L
	goto r
d:
	return 0
}
func Fn40035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, s, t, g, w, h, k, l, n, c, x, o, d, y, q i
	var e, r i
	var z, A, B, C, D, E, F, G j
	if l5 != 0 {
		goto b
	}
	f = 0
c:
	b = Fn39900(m, l0, f, l4^1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn39901(m, l0, b, l3, l4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	h = *I(p.Add(a, v(u(b))+28))
	if h < g {
		goto d
	}
	k = w - h
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(n+-16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 8))) = z
	A = *J(p.Add(a, base.MemoryEA(m, v(u(n+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+208)), 0, 8))) = A
	c = b + 200
	x = *I(p.Add(a, u(b)))
	if x == 5 {
		d = c
		goto f
	}
	o = *I(p.Add(a, v(u(b))+112))
	*I(p.Add(a, v(u(b))+112)) = o + 1
	d = b + o*24 + 72
f:
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = B
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = C
	y = *I(p.Add(a, u(b)))
	if y == 5 {
		e = c
		goto g
	}
	q = *I(p.Add(a, v(u(b))+112))
	*I(p.Add(a, v(u(b))+112)) = q + 1
	e = b + q*24 + 72
g:
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = D
	r = 16
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = E
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+208)), 0, 8))) = F
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = G
	return
b:
	f = 6
	goto c
a:
	return
d:
	k = g
	goto e
}
func Fn40614(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, W, w, x, X, Y, Z, k, l, aa, q, ab, ac, ad, y, z i
	var ae, A, af, ag, ah, ai, e, r, b, C, aj, ak, al, c, E, am i
	var an, ao, F, ap, G, aq, H, J, ar, f, as, at, K, au, av, aw i
	var ax, L, N, O, ay, P, az, Q, R, aA, g, aB, aC, S, aD, aE i
	var aF, aG, T, j, n, U, s, V, o, h i
	var aH, aI, aJ, aK d
	t = 0
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if 1 < u(W+-1) {
		h = t
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 81, 1))))
	if X != 1 {
		goto f
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	Z = *I(p.Add(a, v(u(x))+60))
	if Y+1 < Z {
		goto f
	}
	r = 0
g:
	if r == 0 {
		h = t
		goto a
	}
	b = l1 + 8
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	al = Fn40617(m, b)
	a = m.M
	c = Fn29558(m, aj, ak, al)
	a = m.M
	E = *I(p.Add(a, v(u(b))+8))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	ao = Fn40618(m, b)
	a = m.M
	F = Fn29558(m, am, an, ao)
	a = m.M
	if -1 < F {
		goto i
	}
	if 0 < c {
		goto h
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	J = 0
	ar = m.G0
	f = ar - 16
	m.G0 = f
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = aH
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
	*D(p.Add(a, u(f))) = aI
	as = Fn29370(m, f+8, f)
	a = m.M
	if as == J {
		K = J
		goto j
	}
	at = Fn29440(m, G, H)
	a = m.M
	K = at
j:
	m.G0 = f + 16
	if K == 0 {
		goto k
	}
	au = *I(p.Add(a, v(u(b))+8))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 4)))
	aw = Fn40618(m, b)
	a = m.M
	ax = Fn40617(m, b)
	a = m.M
	L = Fn29558(m, av, aw, ax)
	a = m.M
	j = L & c
	n = base.B2i32(0 < L)
d:
	U = 0
	if j < U {
		goto l
	}
	s = 1
m:
	if n != 0 {
		o = s
		goto c
	}
	if j < 0 {
		o = s
		goto c
	}
	h = U
a:
	return h
f:
	k = 0
	l = l1 + 8
	aa = Fn40609(m, l)
	a = m.M
	if aa != 0 {
		e = k
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 220, 4)))
	ab = *I(p.Add(a, v(u(l1))+196))
	ac = *I(p.Add(a, v(u(l1))+200))
	if ab|ac != 0 {
		goto n
	}
	ad = *I(p.Add(a, v(u(l1))+32))
	if ad != 2 {
		goto o
	}
	if q != -1 {
		goto e
	}
	e = k
b:
	r = e
	goto g
e:
	y = 0
	z = Fn40603(m, l)
	a = m.M
	ae = Fn40616(m, l)
	a = m.M
	if z != y-ae {
		e = y
		goto b
	}
	if z == 0 {
		goto p
	}
	r = 1
	goto g
n:
	if q != 1 {
		e = k
		goto b
	}
	goto e
o:
	if q == 0 {
		goto e
	}
	e = k
	goto b
p:
	A = *I(p.Add(a, v(u(l1))+12))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	ah = Fn40617(m, l)
	a = m.M
	ai = Fn29555(m, af, ag, ah)
	a = m.M
	e = base.B2i32(ai == -1)
	goto b
c:
	*I(p.Add(a, u(l0))) = o
	h = 1
	goto a
h:
	o = 1
	goto c
k:
	if -1 < c {
		h = 0
		goto a
	}
	o = 2
	goto c
q:
	V = 0
	if V < c {
		goto h
	}
	h = V
	goto a
i:
	N = 0
	O = base.B2i32(N < c)
	if c < N {
		j = c
		n = O
		goto d
	}
	if F == 0 {
		j = c
		n = O
		goto d
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 12, 4)))
	R = 0
	aA = m.G0
	g = aA - 16
	m.G0 = g
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aJ
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	*D(p.Add(a, u(g))) = aK
	aB = Fn29370(m, g+8, g)
	a = m.M
	if aB == R {
		S = R
		goto r
	}
	aC = Fn29440(m, P, Q)
	a = m.M
	S = aC
r:
	m.G0 = g + 16
	if S == 0 {
		goto q
	}
	aD = *I(p.Add(a, v(u(b))+8))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	aF = Fn40618(m, b)
	a = m.M
	aG = Fn40617(m, b)
	a = m.M
	T = Fn29558(m, aE, aF, aG)
	a = m.M
	j = T
	n = base.B2i32(0 < c) & base.B2i32(0 < T)
	goto d
l:
	s = 2
	goto m
}
func Fn40864(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, D, E, F, b, n, G, H, J, c, o, K, L, N, q, O i
	var P, Q, R, S, r, e, s, T, U, V, W, X, t, w, x, Y i
	var Z, aa, ab, ac, y, f, z, ad, ae, af, ag, ah, A, g, h, B i
	var k, C, j, d i
	l = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if 1 < u(D+-1) {
		d = l
		goto a
	}
	E = Fn40863(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	if E == 0 {
		d = l
		goto a
	}
	b = l1 + 8
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	J = Fn40867(m, b)
	a = m.M
	c = Fn40738(m, b, G, H, J)
	a = m.M
	o = *I(p.Add(a, v(u(b))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	N = Fn40868(m, b)
	a = m.M
	q = Fn40738(m, b, K, L, N)
	a = m.M
	if -1 < q {
		goto f
	}
	if 0 < c {
		goto d
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	S = m.G0
	r = 32
	e = S - r
	m.G0 = e
	s = e + 16
	Fn29839(m, P, s)
	a = m.M
	Fn29839(m, R, e)
	a = m.M
	T = Fn29840(m, s, e)
	a = m.M
	m.G0 = e + r
	if T == 0 {
		goto g
	}
	U = *I(p.Add(a, v(u(b))+20))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	W = Fn40868(m, b)
	a = m.M
	X = Fn40867(m, b)
	a = m.M
	t = Fn40738(m, b, V, W, X)
	a = m.M
	g = t & c
	h = base.B2i32(0 < t)
c:
	B = 0
	if g < B {
		goto h
	}
	k = 1
i:
	if h != 0 {
		j = k
		goto b
	}
	if g < 0 {
		j = k
		goto b
	}
	d = B
a:
	return d
e:
	return 0
b:
	*I(p.Add(a, u(l0))) = j
	d = 1
	goto a
d:
	j = 1
	goto b
g:
	if -1 < c {
		d = 0
		goto a
	}
	j = 2
	goto b
j:
	C = 0
	if C < c {
		goto d
	}
	d = C
	goto a
f:
	w = 0
	x = base.B2i32(w < c)
	if c < w {
		g = c
		h = x
		goto c
	}
	if q == 0 {
		g = c
		h = x
		goto c
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	ac = m.G0
	y = 32
	f = ac - y
	m.G0 = f
	z = f + 16
	Fn29839(m, Z, z)
	a = m.M
	Fn29839(m, ab, f)
	a = m.M
	ad = Fn29840(m, z, f)
	a = m.M
	m.G0 = f + y
	if ad == 0 {
		goto j
	}
	ae = *I(p.Add(a, v(u(b))+20))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	ag = Fn40868(m, b)
	a = m.M
	ah = Fn40867(m, b)
	a = m.M
	A = Fn40738(m, b, af, ag, ah)
	a = m.M
	g = A
	h = base.B2i32(0 < c) & base.B2i32(0 < A)
	goto c
h:
	k = 2
	goto i
}
func Fn41202(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, S, j, T, U, l, V, q, W, X, Y, t, w, Z, x, aa i
	var ab, ac, ad, e, b, y, ae, af, ag, c, z, ah, ai, aj, A, ak i
	var B, al, C, E, am, f, an, ao, F, ap, aq, ar, as, G, H, J i
	var at, K, au, L, N, av, g, aw, ax, O, ay, az, aA, aB, P, k i
	var n, Q, r, R, o, h i
	var aC, aD, aE, aF d
	s = 0
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if 1 < u(S+-1) {
		h = s
		goto b
	}
	j = 0
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	U = Fn30901(m, T)
	a = m.M
	if U != 0 {
		e = j
		goto a
	}
	l = l1 + 8
	V = Fn41206(m, l)
	a = m.M
	if V != 0 {
		e = j
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 236, 4)))
	W = *I(p.Add(a, v(u(l1))+212))
	X = *I(p.Add(a, v(u(l1))+216))
	if W|X != 0 {
		goto g
	}
	Y = *I(p.Add(a, v(u(l1))+32))
	if Y != 2 {
		goto h
	}
	if q != -1 {
		goto d
	}
	e = j
a:
	if e == 0 {
		h = s
		goto b
	}
	b = l1 + 8
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	ag = Fn41211(m, b)
	a = m.M
	c = Fn29558(m, ae, af, ag)
	a = m.M
	z = *I(p.Add(a, v(u(b))+8))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	aj = Fn41212(m, b)
	a = m.M
	A = Fn29558(m, ah, ai, aj)
	a = m.M
	if -1 < A {
		goto i
	}
	if 0 < c {
		goto f
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 12, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 12, 4)))
	E = 0
	am = m.G0
	f = am - 16
	m.G0 = f
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = aC
	aD = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	*D(p.Add(a, u(f))) = aD
	an = Fn29370(m, f+8, f)
	a = m.M
	if an == E {
		F = E
		goto j
	}
	ao = Fn29440(m, B, C)
	a = m.M
	F = ao
j:
	m.G0 = f + 16
	if F == 0 {
		goto k
	}
	ap = *I(p.Add(a, v(u(b))+8))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4)))
	ar = Fn41212(m, b)
	a = m.M
	as = Fn41211(m, b)
	a = m.M
	G = Fn29558(m, aq, ar, as)
	a = m.M
	k = G & c
	n = base.B2i32(0 < G)
e:
	Q = 0
	if k < Q {
		goto l
	}
	r = 1
m:
	if n != 0 {
		o = r
		goto c
	}
	if k < 0 {
		o = r
		goto c
	}
	h = Q
b:
	return h
d:
	t = 0
	w = Fn41200(m, l)
	a = m.M
	Z = Fn41210(m, l)
	a = m.M
	if w != t-Z {
		e = t
		goto a
	}
	if w != 0 {
		e = 1
		goto a
	}
	x = *I(p.Add(a, v(u(l1))+12))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	ac = Fn41211(m, l)
	a = m.M
	ad = Fn29555(m, aa, ab, ac)
	a = m.M
	e = base.B2i32(ad == -1)
	goto a
g:
	if q != 1 {
		e = j
		goto a
	}
	goto d
h:
	if q == 0 {
		goto d
	}
	e = j
	goto a
c:
	*I(p.Add(a, u(l0))) = o
	h = 1
	goto b
f:
	o = 1
	goto c
k:
	if -1 < c {
		h = 0
		goto b
	}
	o = 2
	goto c
n:
	R = 0
	if R < c {
		goto f
	}
	h = R
	goto b
i:
	H = 0
	J = base.B2i32(H < c)
	if c < H {
		k = c
		n = J
		goto e
	}
	if A == 0 {
		k = c
		n = J
		goto e
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 12, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 4)))
	N = 0
	av = m.G0
	g = av - 16
	m.G0 = g
	aE = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aE
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	*D(p.Add(a, u(g))) = aF
	aw = Fn29370(m, g+8, g)
	a = m.M
	if aw == N {
		O = N
		goto o
	}
	ax = Fn29440(m, K, L)
	a = m.M
	O = ax
o:
	m.G0 = g + 16
	if O == 0 {
		goto n
	}
	ay = *I(p.Add(a, v(u(b))+8))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4)))
	aA = Fn41212(m, b)
	a = m.M
	aB = Fn41211(m, b)
	a = m.M
	P = Fn29558(m, az, aA, aB)
	a = m.M
	k = P
	n = base.B2i32(0 < c) & base.B2i32(0 < P)
	goto e
l:
	r = 2
	goto m
}
func Fn41381(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, D, E, F, b, n, G, H, J, c, o, K, L, N, q, O i
	var P, Q, R, S, r, e, s, T, U, V, W, X, t, w, x, Y i
	var Z, aa, ab, ac, y, f, z, ad, ae, af, ag, ah, A, g, h, B i
	var k, C, j, d i
	l = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if 1 < u(D+-1) {
		d = l
		goto a
	}
	E = Fn41380(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	if E == 0 {
		d = l
		goto a
	}
	b = l1 + 8
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	J = Fn41386(m, b)
	a = m.M
	c = Fn30039(m, b, G, H, J)
	a = m.M
	o = *I(p.Add(a, v(u(b))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	N = Fn41387(m, b)
	a = m.M
	q = Fn30039(m, b, K, L, N)
	a = m.M
	if -1 < q {
		goto f
	}
	if 0 < c {
		goto d
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	S = m.G0
	r = 32
	e = S - r
	m.G0 = e
	s = e + 16
	Fn29839(m, P, s)
	a = m.M
	Fn29839(m, R, e)
	a = m.M
	T = Fn29840(m, s, e)
	a = m.M
	m.G0 = e + r
	if T == 0 {
		goto g
	}
	U = *I(p.Add(a, v(u(b))+20))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	W = Fn41387(m, b)
	a = m.M
	X = Fn41386(m, b)
	a = m.M
	t = Fn30039(m, b, V, W, X)
	a = m.M
	g = t & c
	h = base.B2i32(0 < t)
c:
	B = 0
	if g < B {
		goto h
	}
	k = 1
i:
	if h != 0 {
		j = k
		goto b
	}
	if g < 0 {
		j = k
		goto b
	}
	d = B
a:
	return d
e:
	return 0
b:
	*I(p.Add(a, u(l0))) = j
	d = 1
	goto a
d:
	j = 1
	goto b
g:
	if -1 < c {
		d = 0
		goto a
	}
	j = 2
	goto b
j:
	C = 0
	if C < c {
		goto d
	}
	d = C
	goto a
f:
	w = 0
	x = base.B2i32(w < c)
	if c < w {
		g = c
		h = x
		goto c
	}
	if q == 0 {
		g = c
		h = x
		goto c
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	ac = m.G0
	y = 32
	f = ac - y
	m.G0 = f
	z = f + 16
	Fn29839(m, Z, z)
	a = m.M
	Fn29839(m, ab, f)
	a = m.M
	ad = Fn29840(m, z, f)
	a = m.M
	m.G0 = f + y
	if ad == 0 {
		goto j
	}
	ae = *I(p.Add(a, v(u(b))+20))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	ag = Fn41387(m, b)
	a = m.M
	ah = Fn41386(m, b)
	a = m.M
	A = Fn30039(m, b, af, ag, ah)
	a = m.M
	g = A
	h = base.B2i32(0 < c) & base.B2i32(0 < A)
	goto c
h:
	k = 2
	goto i
}
func Fn41409(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, D, E, F, b, n, G, H, J, c, o, K, L, N, q, O i
	var P, Q, R, S, r, e, s, T, U, V, W, X, t, w, x, Y i
	var Z, aa, ab, ac, y, f, z, ad, ae, af, ag, ah, A, g, h, B i
	var k, C, j, d i
	l = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if 1 < u(D+-1) {
		d = l
		goto a
	}
	E = Fn41416(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	if E == 0 {
		d = l
		goto a
	}
	b = l1 + 8
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	J = Fn41418(m, b)
	a = m.M
	c = Fn30039(m, b, G, H, J)
	a = m.M
	o = *I(p.Add(a, v(u(b))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	N = Fn41419(m, b)
	a = m.M
	q = Fn30039(m, b, K, L, N)
	a = m.M
	if -1 < q {
		goto f
	}
	if 0 < c {
		goto d
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	S = m.G0
	r = 32
	e = S - r
	m.G0 = e
	s = e + 16
	Fn29839(m, P, s)
	a = m.M
	Fn29839(m, R, e)
	a = m.M
	T = Fn29840(m, s, e)
	a = m.M
	m.G0 = e + r
	if T == 0 {
		goto g
	}
	U = *I(p.Add(a, v(u(b))+20))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	W = Fn41419(m, b)
	a = m.M
	X = Fn41418(m, b)
	a = m.M
	t = Fn30039(m, b, V, W, X)
	a = m.M
	g = t & c
	h = base.B2i32(0 < t)
c:
	B = 0
	if g < B {
		goto h
	}
	k = 1
i:
	if h != 0 {
		j = k
		goto b
	}
	if g < 0 {
		j = k
		goto b
	}
	d = B
a:
	return d
e:
	return 0
b:
	*I(p.Add(a, u(l0))) = j
	d = 1
	goto a
d:
	j = 1
	goto b
g:
	if -1 < c {
		d = 0
		goto a
	}
	j = 2
	goto b
j:
	C = 0
	if C < c {
		goto d
	}
	d = C
	goto a
f:
	w = 0
	x = base.B2i32(w < c)
	if c < w {
		g = c
		h = x
		goto c
	}
	if q == 0 {
		g = c
		h = x
		goto c
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	ac = m.G0
	y = 32
	f = ac - y
	m.G0 = f
	z = f + 16
	Fn29839(m, Z, z)
	a = m.M
	Fn29839(m, ab, f)
	a = m.M
	ad = Fn29840(m, z, f)
	a = m.M
	m.G0 = f + y
	if ad == 0 {
		goto j
	}
	ae = *I(p.Add(a, v(u(b))+20))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	ag = Fn41419(m, b)
	a = m.M
	ah = Fn41418(m, b)
	a = m.M
	A = Fn30039(m, b, af, ag, ah)
	a = m.M
	g = A
	h = base.B2i32(0 < c) & base.B2i32(0 < A)
	goto c
h:
	k = 2
	goto i
}
func Fn41498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, w, c, d, e, x, y, f, g, h, k, z, A i
	var l, n, o, q i
	var B, C, D, E, F, G, H, I, K, L, N, O j
	r = m.G0
	b = r - 64
	m.G0 = b
	Fn41501(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn30381(m, l3, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, v(u(l2))+8)) = C
	c = 16
	d = l2 + c
	D = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	e = l3 + c
	E = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(d))) = E
	*J(p.Add(a, v(u(l3))+8)) = B
	*J(p.Add(a, u(e))) = D
	x = Fn30381(m, l2, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	f = l2 + 8
	G = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, v(u(l1))+8)) = G
	g = 16
	h = l1 + g
	H = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	k = l2 + g
	I = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(h))) = I
	*J(p.Add(a, u(f))) = F
	*J(p.Add(a, u(k))) = H
	z = Fn30381(m, l1, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	l = l1 + 8
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = L
	n = 16
	o = l0 + n
	N = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	q = l1 + n
	O = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(o))) = O
	*J(p.Add(a, u(l))) = K
	*J(p.Add(a, u(q))) = N
b:
	m.G0 = b + 64
	return
a:
	return
}
func Fn42198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var E, l, F, n, o, G, H, w, c, e, I, K, L, N, O, f d
	var P, q, b, x, Q, y d
	var R, S, T, U, V, r, W, X, s, z, A, h, g, k i
	var C, t j
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	R = base.AtomicLoad32_8u(m, i(0), i(18373024))
	if R&1 != 0 {
		goto c
	}
	S = Fn8947(m, 18373024)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18373016, 8))) = 4609753056924675352
	Fn8949(m, 18373024)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
c:
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 8)))
	n = base.F64_sub(F, E)
	o = Fn33775(m, l, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if base.F64_eq(o, d(0)) != 0 {
		goto e
	}
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 8)))
	H = *D(p.Add(a, v(u(l0))+312))
	r = base.F64_lt(H, d(0))
	if r != 0 {
		goto f
	}
	w = o
g:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_sub(G, w)
	if r != 0 {
		goto h
	}
	c = l
i:
	if r != 0 {
		goto j
	}
	e = n
k:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 1))))
	if W != 1 {
		goto l
	}
	I = Fn42001(m, l5, l1+24, l0+336)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	*D(p.Add(a, u(l5))) = I
l:
	K = *D(p.Add(a, v(u(l0))+312))
	if base.F64_eq(e, e)&base.F64_eq(c, c) != 0 {
		goto m
	}
	b = base.F64_add(c, e)
a:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(b, K)
	return
b:
	return
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 0
	x = *D(p.Add(a, base.MemoryEA(m, 0, 18373016, 8)))
	Q = *D(p.Add(a, v(u(l0))+312))
	if base.F64_gt(Q, d(0)) != 0 {
		goto n
	}
	y = base.F64_neg(x)
o:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = y
	return
f:
	w = base.F64_neg(o)
	goto g
h:
	c = base.F64_neg(l)
	goto i
j:
	e = base.F64_neg(n)
	goto k
m:
	C = base.I64_reinterpret_f64(e)
	s = base.I32_wrap_i64(j(v(C) >> 32))
	z = base.I32_wrap_i64(C)
	if s+-1072693248|z == 0 {
		L = Fn11980(m, c)
		a = m.M
		b = L
		goto a
	}
	A = i(u(s)>>30) & 2
	t = base.I64_reinterpret_f64(c)
	h = A | base.I32_wrap_i64(j(v(t)>>63))
	g = base.I32_wrap_i64(j(v(t)>>32)) & 2147483647
	if g|base.I32_wrap_i64(t) != 0 {
		goto p
	}
	switch h {
	default:
		q = c
	case 2:
		goto q
	case 3:
		goto r
	}
d:
	b = q
	goto a
p:
	k = s & 2147483647
	if k|z != 0 {
		goto s
	}
	b = base.F64_copysign(d(1.5707963267948966), c)
	goto a
r:
	b = d(-3.141592653589793)
	goto a
q:
	b = d(3.141592653589793)
	goto a
s:
	if k != 2146435072 {
		goto t
	}
	if g == 2146435072 {
		N = *D(p.Add(a, base.MemoryEA(m, v(u(h<<3)), 9826144, 8)))
		b = N
		goto a
	}
	P = *D(p.Add(a, base.MemoryEA(m, v(u(h<<3)), 9826176, 8)))
	q = P
	goto d
t:
	if g == 2146435072 {
		goto u
	}
	if u(g) <= u(k+67108864) {
		goto v
	}
u:
	b = base.F64_copysign(d(1.5707963267948966), c)
	goto a
v:
	if A == 0 {
		goto w
	}
	if u(g+67108864) < u(k) {
		f = d(0)
		goto x
	}
w:
	O = Fn11980(m, base.F64_abs(base.F64_div(c, e)))
	a = m.M
	f = O
x:
	switch h {
	default:
		q = f
		goto d
	case 1:
		goto y
	case 2:
		goto z
	case 3:
	}
	b = base.F64_add(base.F64_add(f, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
z:
	b = base.F64_sub(d(3.141592653589793), base.F64_add(f, d(-1.2246467991473532e-16)))
	goto a
y:
	b = base.F64_neg(f)
	goto a
n:
	y = x
	goto o
}
func Fn42312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, f, z, A, B, C, E, F, h, r, G, H, I, k, s, K i
	var L i
	var N, O, g, P, Q, l, n, R, S, T, U, c, V, t, W, w d
	var b, X, o, q, Y, Z, aa, ab, e, ac, ad d
	var x j
	y = m.G0
	f = y - 16
	m.G0 = f
	z = base.AtomicLoad32_8u(m, i(0), i(18373152))
	if z&1 != 0 {
		goto d
	}
	A = Fn8947(m, 18373152)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if A == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18373144, 8))) = 4614256656552045848
	Fn8949(m, 18373152)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
d:
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = base.F64_div(N, O)
	g = Fn42012(m, f+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = g
	P = *D(p.Add(a, u(l0)))
	F = m.G0
	h = F - 16
	m.G0 = h
	r = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(r) {
		goto e
	}
	if u(r) < 1044816030 {
		c = d(1)
		goto a
	}
	Q = Fn11982(m, g, d(0))
	a = m.M
	c = Q
a:
	m.G0 = h + 16
	V = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	t = base.F64_div(V, base.F64_mul(c, P))
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = t
	H = 0
	W = *D(p.Add(a, base.MemoryEA(m, 0, 18373144, 8)))
	if base.F64_lt(base.F64_abs(t), W) == H {
		goto f
	}
	w = *D(p.Add(a, u(l4)))
	b = base.F64_add(w, w)
	*D(p.Add(a, u(l4))) = b
	I = m.G0
	k = I - 16
	m.G0 = k
	s = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(s) {
		goto g
	}
	if u(s) < 1045430272 {
		e = b
		goto b
	}
	X = Fn11985(m, b, d(0), 0)
	a = m.M
	e = X
b:
	m.G0 = k + 16
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, v(u(f))+8)) = base.F64_div(base.F64_add(b, e), ac)
	ad = Fn42012(m, f+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	*D(p.Add(a, u(l4))) = ad
h:
	m.G0 = f + 16
	return
c:
	return
e:
	if !(u(r) < 2146435072) {
		c = base.F64_sub(g, g)
		goto a
	}
	G = Fn11984(m, g, h)
	a = m.M
	l = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	n = *D(p.Add(a, u(h)))
	switch G & 3 {
	default:
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	}
	R = Fn11982(m, n, l)
	a = m.M
	c = R
	goto a
k:
	U = Fn11985(m, n, l, 1)
	a = m.M
	c = U
	goto a
j:
	T = Fn11982(m, n, l)
	a = m.M
	c = base.F64_neg(T)
	goto a
i:
	S = Fn11985(m, n, l, 1)
	a = m.M
	c = base.F64_neg(S)
	goto a
f:
	x = 9218868437227405312
	*J(p.Add(a, u(l4))) = x
	*J(p.Add(a, u(l3))) = x
	goto h
g:
	if !(u(s) < 2146435072) {
		e = base.F64_sub(b, b)
		goto b
	}
	K = Fn11984(m, b, k)
	a = m.M
	o = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	q = *D(p.Add(a, u(k)))
	switch K & 3 {
	default:
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	}
	Y = Fn11985(m, q, o, 1)
	a = m.M
	e = Y
	goto b
n:
	ab = Fn11982(m, q, o)
	a = m.M
	e = base.F64_neg(ab)
	goto b
m:
	aa = Fn11985(m, q, o, 1)
	a = m.M
	e = base.F64_neg(aa)
	goto b
l:
	Z = Fn11982(m, q, o)
	a = m.M
	e = Z
	goto b
}
func Fn42504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var s, b, t, w, x, y, z, g, A, B, C, E, F, G, f, l i
	var H i
	var K, L, N, O, P, e, Q, h, k, R, S, T, U, c, V, n d
	var o, q, r, W, X, Y d
	var Z j
	_, _ = E, F
	s = m.G0
	b = s - 32
	m.G0 = b
	t = base.AtomicLoad32_8u(m, i(0), i(18375088))
	if t&1 != 0 {
		goto c
	}
	w = Fn8947(m, 18375088)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375080, 8))) = 4609753056924675352
	Fn8949(m, 18375088)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
c:
	K = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	z = 0
	L = *D(p.Add(a, base.MemoryEA(m, 0, 18375080, 8)))
	if base.F64_le(base.F64_abs(base.F64_sub(base.F64_abs(K), L)), d(1e-10)) == z {
		goto d
	}
	g = Fn41819(m, b+16, -20)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 412316860492
	*I(p.Add(a, v(u(b))+4)) = 580978
	*I(p.Add(a, u(b))) = 246601
	Fn41820(m, g, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
d:
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(N, O)
	P = *D(p.Add(a, v(u(l1))+96))
	e = *D(p.Add(a, u(l3)))
	G = m.G0
	f = G - 16
	m.G0 = f
	l = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(l) {
		goto f
	}
	if u(l) < 1045430272 {
		c = e
		goto a
	}
	Q = Fn11985(m, e, d(0), 0)
	a = m.M
	c = Q
a:
	m.G0 = f + 16
	V = *D(p.Add(a, u(l3)))
	n = d(1)
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8)))
	q = base.F64_mul(c, o)
	r = d(0.5)
	W = Fn9793(m, base.F64_div(base.F64_sub(n, q), base.F64_add(q, n)), base.F64_mul(o, r))
	a = m.M
	X = Fn11989(m, base.F64_mul(base.F64_sub(d(1.5707963267948966), V), r))
	a = m.M
	Y = Fn9283(m, base.F64_div(X, W))
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(Y, base.F64_neg(P))
	m.G0 = b + 32
	return
e:
	C = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 10891920
	E = Fn8971(m, g+8)
	a = m.M
	F = Fn8959(m, g)
	a = m.M
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto b
f:
	if !(u(l) < 2146435072) {
		c = base.F64_sub(e, e)
		goto a
	}
	H = Fn11984(m, e, f)
	a = m.M
	h = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	k = *D(p.Add(a, u(f)))
	switch H & 3 {
	default:
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	}
	R = Fn11985(m, k, h, 1)
	a = m.M
	c = R
	goto a
i:
	U = Fn11982(m, k, h)
	a = m.M
	c = base.F64_neg(U)
	goto a
h:
	T = Fn11985(m, k, h, 1)
	a = m.M
	c = base.F64_neg(T)
	goto a
g:
	S = Fn11982(m, k, h)
	a = m.M
	c = S
	goto a
}
func Fn42620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, b, B, C, E, F, f, x, g, y, h, o, q, r i
	var G, H, I, z, s, K, L, N, l, n, O, c, t, e, w, P d
	var Q, R, S d
	var T, U, V, W j
	A = m.G0
	b = A - 48
	m.G0 = b
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	B = base.AtomicLoad32_8u(m, i(0), i(18375376))
	if B&1 != 0 {
		goto a
	}
	C = Fn8947(m, 18375376)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if C == 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375368, 8))) = 4611827089322787762
	Fn8949(m, 18375376)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
a:
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	I = *D(p.Add(a, base.MemoryEA(m, 0, 18375368, 8)))
	z = base.F64_mul(base.F64_sub(G, H), I)
	f = 64
	s = d(-0.00034)
c:
	if f == -8 {
		goto d
	}
	K = *D(p.Add(a, base.MemoryEA(m, v(u(f+i(k[13]))), 0, 8)))
	f = f + -8
	s = base.F64_add(base.F64_mul(z, s), K)
	goto c
b:
	return
d:
	x = b + 24
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = L
	T = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = T
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = base.F64_mul(z, s)
	U = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = U
	g = b + 32
	y = b + 40
	V = *J(p.Add(a, base.MemoryEA(m, 10948616, 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = V
	W = *J(p.Add(a, base.MemoryEA(m, 10948608, 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = W
	N = *D(p.Add(a, u(y)))
	l = *D(p.Add(a, u(b)))
	n = *D(p.Add(a, v(u(b))+8))
	O = *D(p.Add(a, u(g)))
	o = 10948592
	r = 5
	t = N
	w = O
	h = o
	q = r
	c = t
	e = w
e:
	if q < 1 {
		goto f
	}
	P = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8)))
	o = h + -16
	r = q + -1
	t = base.F64_add(base.F64_mul(n, e), base.F64_add(base.F64_mul(l, c), Q))
	w = base.F64_add(base.F64_mul(base.F64_neg(n), c), base.F64_add(P, base.F64_mul(l, e)))
	h = o
	q = r
	c = t
	e = w
	goto e
g:
	R = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	S = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = S
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = R
	m.G0 = b + 48
	return
f:
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = base.F64_add(base.F64_mul(l, c), base.F64_mul(n, e))
	*D(p.Add(a, u(g))) = base.F64_sub(base.F64_mul(l, e), base.F64_mul(n, c))
	goto g
}
func Fn43796(m *base.Module, l0 int32) {
	a := m.M
	var X, b, q, Y, r, s, t, c, w, Z, aa, d, f, x, g, ab i
	var ac, y, z, h, A, e, ad, C, D, E, ae, F, k, af, l, G i
	var H, K, L, N, ag, O, ah, n, o, ai, P, Q, R, S i
	var T, aj, ak, al, U, am, V, W j
	X = m.G0
	b = X - 16
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if q == 0 {
	} else {
		Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		r = Y << 3
		if r == 0 {
		} else {
			base.MemoryFill(m, q, i(0), r)
		}
	}
	s = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, u(l0)))
	if s == t {
	} else {
		c = 0
		for {
			w = b + 8
			Z = *I(p.Add(a, u(l0)))
			T = 0
			aa = m.G0
			d = aa - 16
			m.G0 = d
			aj = *J(p.Add(a, base.MemoryEA(m, v(u(Z+c<<4)), 0, 8)))
			Fn9611(m, d, aj, T, -7046029254386353131, T)
			a = m.M
			ak = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
			al = *J(p.Add(a, u(d)))
			U = ak ^ al
			f = base.I32_wrap_i64(U)&255 | 256
			x = *I(p.Add(a, v(u(l0))+12))
			am = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 30, 1))))
			g = base.I32_wrap_i64(j(v(U) >> (uint(am) % 64)))
			ab = *I(p.Add(a, base.MemoryEA(m, v(u(x+g<<3)), 0, 4)))
			if u(ab) <= u(f) {
				C = f
				D = g
			} else {
				ac = *I(p.Add(a, v(u(l0))+16))
				y = f
				z = g
				for {
					h = y + 256
					A = z + 1
					if A == ac {
						e = 0
					} else {
						e = A
					}
					ad = *I(p.Add(a, base.MemoryEA(m, v(u(x+e<<3)), 0, 4)))
					if u(h) < u(ad) {
						y = h
						z = e
						continue
					}
					break
					break
				}
				C = h
				D = e
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = D
			*I(p.Add(a, u(w))) = C
			m.G0 = d + 16
			E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
			ae = *I(p.Add(a, v(u(l0))+12))
			F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
			k = ae + F<<3
			af = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			if af != 0 {
				l = k
				G = E
				H = F
				K = c
				for {
					V = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
					W = 32
					*J(p.Add(a, u(l))) = base.I64_extend_i32_u(K)<<(uint(W)%64) | base.I64_extend_i32_u(G)
					L = base.I32_wrap_i64(V) + 256
					N = base.I32_wrap_i64(j(v(V) >> (uint(W) % 64)))
					ag = *I(p.Add(a, v(u(l0))+12))
					O = H + 1
					ah = *I(p.Add(a, v(u(l0))+16))
					if O == ah {
						n = 0
					} else {
						n = O
					}
					o = ag + n<<3
					ai = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
					if ai != 0 {
						l = o
						G = L
						H = n
						K = N
						continue
					}
					break
					break
				}
				P = o
				Q = L
				R = N
			} else {
				P = k
				Q = E
				R = c
			}
			*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = base.I64_extend_i32_u(R)<<32 | base.I64_extend_i32_u(Q)
			S = c + 1
			if S != (s-t)>>4 {
				c = S
				continue
			}
			break
			break
		}
	}
	m.G0 = b + 16
	return
}
func Fn44805(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, k, l, n, o, q, r, s, t, c, w, x i
	var y, z, A, B, C, D, E, F i
	var d, G j
	_, _ = x, z
	e = m.G0
	b = e - 80
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if -1 < f {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if -1 < g {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = k
	*I(p.Add(a, v(u(l1))+12)) = h
	l = *I(p.Add(a, v(u(l0))+8))
	n = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l0))+8)) = n
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = s
	*I(p.Add(a, v(u(l1))+8)) = l
	*I(p.Add(a, u(l1))) = o
	*I(p.Add(a, v(u(l1))+16)) = r
b:
	m.G0 = b + 80
	return
a:
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = d
	t = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+8)) = t
	c = Fn44830(m, b+8, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	x = Fn44830(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	z = Fn44830(m, l1, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	E = *I(p.Add(a, v(u(b))+12))
	if -1 < E {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn9058(m, F)
	a = m.M
	goto b
c:
	return
d:
	B = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if -1 < C {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn9058(m, D)
	a = m.M
e:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto c
}
func Fn45023(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, h, e, k, l, n, o, q, c, r, s, t, w, x, y, z i
	var A, C, f, D, E, F, G, g i
	var H j
	d = 0
	h = m.G0
	e = h - 16
	m.G0 = e
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))) = b(d)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i) i)(m, l0, e+15, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 1 {
		goto d
	}
	q = i(*B(p.Add(a, v(u(e))+15)))
	if q != 1 {
		goto e
	}
	c = Fn9012(m, 44)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		f = d
		goto b
	}
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(s)
	*I(p.Add(a, u(c))) = 11013432
	base.MemoryFill(m, c+8, i(0), i(36))
	t = Fn45024(m, c, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		f = c
		goto b
	}
	if t != 0 {
		goto f
	}
	g = c
c:
	m.G0 = e + 16
	return g
b:
	D = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	if f == 0 {
		goto g
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	m.T0[F].(func(*base.Module, i))(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
g:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
a:
	return 0
d:
	Fn45022(m, 283953)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		f = d
		goto b
	}
	g = d
	goto c
e:
	Fn45022(m, 283999)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		f = d
		goto b
	}
	g = d
	goto c
f:
	x = *I(p.Add(a, u(c)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	m.T0[y].(func(*base.Module, i))(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = 0
	goto c
	goto a
}
func Fn45071(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, k, l, n, o, q, r, s, t, c, w, x i
	var y, z, A, B, C, D, E, F i
	var d, G j
	_, _ = x, z
	e = m.G0
	b = e - 144
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if -1 < f {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if -1 < g {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = k
	*I(p.Add(a, v(u(l1))+12)) = h
	l = *I(p.Add(a, v(u(l0))+8))
	n = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l0))+8)) = n
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = s
	*I(p.Add(a, v(u(l1))+8)) = l
	*I(p.Add(a, u(l1))) = o
	*I(p.Add(a, v(u(l1))+16)) = r
b:
	m.G0 = b + 144
	return
a:
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = d
	t = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+8)) = t
	c = Fn45083(m, b+8, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	x = Fn45083(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	z = Fn45083(m, l1, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	E = *I(p.Add(a, v(u(b))+12))
	if -1 < E {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn9058(m, F)
	a = m.M
	goto b
c:
	return
d:
	B = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if -1 < C {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn9058(m, D)
	a = m.M
e:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto c
}
func Fn45254(m *base.Module, l0 int32, l1 int32) int32 {
	var s u
	a := m.M
	var t, d, w, x, y, z, A, C, D, E, F, G, l, J, K, L i
	var N, O, P, n, e, c, Q, o, g, q, j, R, S, f, T, r i
	var V, W, X i
	_, _, _ = J, S, W
	t = m.G0
	d = t - 16
	m.G0 = d
	w = 257
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 5172, 2))) = h(w)
	x = Fn23811(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	z = Fn23812(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 351079
	Fn52178(m, 3190, 0, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = 1
c:
	if l1 == 0 {
		goto f
	}
	Fn23150(m, l0+5852, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
f:
	if f != 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18380752, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if V == 14814388 {
		goto d
	}
	W = Fn45146(m, r, l0, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	m.G0 = d + 16
	return f
b:
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18379848), 4)))))
	if D == 1 {
		goto g
	}
	E = Fn43729(m, 18376512, l0, 0)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		f = E
		goto c
	}
a:
	return 0
g:
	G = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17818740, 4)))
	J = Fn9563(m, l+4, G)
	a = m.M
	K = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(K)
	L = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	N = Fn44963(m, L, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	n = *I(p.Add(a, k[14]))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(P)
	e = n + 4
h:
	s++
	if s&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	o = 0
	g = c & 2147483647
	if g == 1 {
		goto i
	}
	q = c + -1
j:
	if g == 2147483647 {
		goto k
	}
	j = q
l:
	R = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(c), base.Ui32(j)))
	if c != R {
		goto h
	}
	if j != 0 {
		goto e
	}
	if Q != 0 {
		goto m
	}
	if -1 < c {
		goto e
	}
m:
	S = Fn9368(m, e, g)
	a = m.M
e:
	f = base.B2i32(N != 0)
	goto c
i:
	q = o
	goto j
k:
	j = o
	goto l
}
func Fn45386(m *base.Module) int32 {
	a := m.M
	var b, w, h, F, j, x, U, d, G, H, V, W, l, J, y, X i
	var e, K, L, Y, z, Z, f, c, A, N, n, O, g, P, aa, o i
	var Q, q, r, ab, ac, ad, ae, af, s, t, R, C, S, D, E, ag i
	var T i
	_, _ = U, X
	b = 0
	w = *I(p.Add(a, base.MemoryEA(m, 18381844, 4, 4)))
	if w == b {
		goto a
	}
	h = 18381848
	F = h
	j = w
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	U = base.B2i32(x < b)
	if x < b {
		goto f
	}
	d = j
g:
	if x < b {
		goto h
	}
	G = 0
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(j+G)), 0, 4)))
	if H != 0 {
		F = d
		j = H
		goto e
	}
	if d != h {
		goto j
	}
k:
	l = w
	J = h
l:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	X = base.B2i32(y < b)
	if y < b {
		goto m
	}
	e = l
n:
	if y < b {
		goto o
	}
	K = 0
p:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l+K)), 0, 4)))
	if L != 0 {
		l = L
		J = e
		goto l
	}
	if e == h {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if b < Y {
		goto a
	}
	z = e + 24
d:
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 18381848, 4)))
	f = z
	c = Z
q:
	A = 18382896
	if c == 0 {
		o = A
		goto b
	}
	N = 18381848
	n = c
r:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	if O < 0 {
		goto s
	}
	g = n
t:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(O)>>29)&4)), 0, 4)))
	if P != 0 {
		N = g
		n = P
		goto r
	}
	if g == 18381848 {
		o = A
		goto b
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if 0 < aa {
		o = A
		goto b
	}
	o = g + 24
b:
	Q = base.B2i32(f != o)
	if Q == 0 {
		goto u
	}
	q = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	if r == q {
		s = c
		t = q
		goto c
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1710, 1))))
	if ab == 0 {
		s = c
		t = q
		goto c
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 9677, 1))))
	if ac != 1 {
		s = c
		t = q
		goto c
	}
	ad = Fn45385(m, r+1516, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto v
	}
	af = *I(p.Add(a, k[15]))
	s = af
	t = ad
c:
	R = *I(p.Add(a, v(u(f))+4))
	if R == 0 {
		goto w
	}
	C = R
x:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if S != 0 {
		C = S
		goto x
	}
	T = C
y:
	if t == 0 {
		f = T
		c = s
		goto q
	}
u:
	return Q
a:
	z = 18382896
	goto d
f:
	d = F
	goto g
h:
	G = 4
	goto i
j:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if b < V {
		goto k
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	z = W
	goto d
m:
	e = J
	goto n
o:
	K = 4
	goto p
s:
	g = N
	goto t
v:
	return 0
w:
	D = f
z:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if D != ag {
		D = E
		goto z
	}
	T = E
	goto y
}
func Fn45975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, f, d, r, s, t, w, x, c, y, z, A, C, e, D, g i
	var h, j, E, F, G, k, H, J, l, K, L, n, N, o i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 2
	*I(p.Add(a, u(l0))) = l1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = q + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4))) = f
	*I(p.Add(a, v(u(l1))+340)) = f
	d = *I(p.Add(a, v(u(l1))+4))
	if d == 0 {
		goto b
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1706, 1))))
	if r&1 == 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 152, 4)))
	m.T0[t].(func(*base.Module, i))(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if x != 0 {
		o = 1
		goto c
	}
	c = *I(p.Add(a, v(u(l1))+4))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 468, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i) i)(m, c, l2, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A == 0 {
		goto d
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = e
	*B(p.Add(a, v(u(c))+177)) = b(e)
	*B(p.Add(a, v(u(l0))+8)) = b(e)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3084, 4)))
	return D
a:
	return 0
c:
	return o
d:
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = g
	*B(p.Add(a, v(u(c))+177)) = b(g)
	h = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4))) = h
	*B(p.Add(a, v(u(l0))+8)) = b(h)
	j = l0 + 10
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 56, 4)))
	G = *I(p.Add(a, v(u(l1))+160))
	k = G + l2*112
	H = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn16211(m, j, F, k, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 4)))
	n = Fn14719(m, K, L, j, l4, l5)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3084, 4))) = n
	o = n
	goto c
}
func Fn46547(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, c, g, s, t, w, x, y, z, A, B i
	var C, D, h, d, k, e, f, E, F, G, H i
	var J j
	_, _ = z, C
	l = m.G0
	b = Fn11138(m, l0, 9359917)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	Fn46548(m, b, o<<4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l1))+4))
	c = r
b:
	if c == l1+8 {
		goto d
	}
	g = c + 16
	s = *I(p.Add(a, u(l1)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, l1, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto e
	}
	Fn46668(m, b, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn12956(m, b, 1021240, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn46668(m, b, c+28)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn12956(m, b, 1026634, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if h == 0 {
		goto f
	}
	d = h
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if k != 0 {
		d = k
		goto g
	}
	c = d
	goto b
a:
	F = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = l
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < G {
		goto h
	}
	H = *I(p.Add(a, u(b)))
	Fn9058(m, H)
	a = m.M
h:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
c:
	return
d:
	return
f:
	e = c
i:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if base.B2i32(e == E) == 0 {
		e = f
		goto i
	}
	c = f
	goto b
}
func Fn47492(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn47493(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
g:
	if u(g) < 2147483644 {
		goto h
	}
	c = 1073741823
i:
	if c != 0 {
		goto j
	}
	h = 0
k:
	j = h + e
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn47508(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, w, d, D, c, x, y, n, b, z, e, f, g, h, E i
	var o, A, F, B, C, q, k i
	var l, r, G j
	_ = D
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if s == 0 {
		return 0
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	t = l0 + 36
	w = t
	d = s
d:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	D = base.B2i32(v(r) < v(l))
	if v(r) < v(l) {
		goto e
	}
	c = d
f:
	if v(r) < v(l) {
		goto g
	}
	x = 0
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d+x)), 0, 4)))
	if y != 0 {
		w = c
		d = y
		goto d
	}
	n = 0
	if c == t {
		k = n
		goto a
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(l) < v(G) {
		k = n
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if b == 0 {
		k = n
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if z != 0 {
		q = z
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if e == f {
		goto c
	}
	g = 0
i:
	h = e + g
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if E != b {
		goto j
	}
	o = f - e - g + -4
	A = h + 4
	if A != f {
		goto k
	}
	B = 0
l:
	*I(p.Add(a, v(u(l0))+212)) = h + o
	q = B
b:
	*I(p.Add(a, v(u(b))+4)) = q + 1
	k = b
a:
	return k
e:
	c = w
	goto f
g:
	x = 4
	goto h
c:
	q = 0
	goto b
j:
	C = g + 4
	if e+C != f {
		g = C
		goto i
	}
	goto c
k:
	if o == 0 {
		goto m
	}
	base.MemoryCopy(m, h, A, o)
m:
	F = *I(p.Add(a, v(u(b))+4))
	B = F
	goto l
}
func Fn47531(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn47532(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
g:
	if u(g) < 2147483644 {
		goto h
	}
	c = 1073741823
i:
	if c != 0 {
		goto j
	}
	h = 0
k:
	j = h + e
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn47543(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, w, d, D, c, x, y, n, b, z, e, f, g, h, E i
	var o, A, F, B, C, q, k i
	var l, r, G j
	_ = D
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if s == 0 {
		return 0
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	t = l0 + 36
	w = t
	d = s
d:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	D = base.B2i32(v(r) < v(l))
	if v(r) < v(l) {
		goto e
	}
	c = d
f:
	if v(r) < v(l) {
		goto g
	}
	x = 0
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d+x)), 0, 4)))
	if y != 0 {
		w = c
		d = y
		goto d
	}
	n = 0
	if c == t {
		k = n
		goto a
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(l) < v(G) {
		k = n
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if b == 0 {
		k = n
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if z != 0 {
		q = z
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if e == f {
		goto c
	}
	g = 0
i:
	h = e + g
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if E != b {
		goto j
	}
	o = f - e - g + -4
	A = h + 4
	if A != f {
		goto k
	}
	B = 0
l:
	*I(p.Add(a, v(u(l0))+212)) = h + o
	q = B
b:
	*I(p.Add(a, v(u(b))+4)) = q + 1
	k = b
a:
	return k
e:
	c = w
	goto f
g:
	x = 4
	goto h
c:
	q = 0
	goto b
j:
	C = g + 4
	if e+C != f {
		g = C
		goto i
	}
	goto c
k:
	if o == 0 {
		goto m
	}
	base.MemoryCopy(m, h, A, o)
m:
	F = *I(p.Add(a, v(u(b))+4))
	B = F
	goto l
}
func Fn47558(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn47559(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
g:
	if u(g) < 2147483644 {
		goto h
	}
	c = 1073741823
i:
	if c != 0 {
		goto j
	}
	h = 0
k:
	j = h + e
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn47570(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, w, d, D, c, x, y, n, b, z, e, f, g, h, E i
	var o, A, F, B, C, q, k i
	var l, r, G j
	_ = D
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if s == 0 {
		return 0
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	t = l0 + 36
	w = t
	d = s
d:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	D = base.B2i32(v(r) < v(l))
	if v(r) < v(l) {
		goto e
	}
	c = d
f:
	if v(r) < v(l) {
		goto g
	}
	x = 0
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d+x)), 0, 4)))
	if y != 0 {
		w = c
		d = y
		goto d
	}
	n = 0
	if c == t {
		k = n
		goto a
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(l) < v(G) {
		k = n
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if b == 0 {
		k = n
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if z != 0 {
		q = z
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if e == f {
		goto c
	}
	g = 0
i:
	h = e + g
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if E != b {
		goto j
	}
	o = f - e - g + -4
	A = h + 4
	if A != f {
		goto k
	}
	B = 0
l:
	*I(p.Add(a, v(u(l0))+212)) = h + o
	q = B
b:
	*I(p.Add(a, v(u(b))+4)) = q + 1
	k = b
a:
	return k
e:
	c = w
	goto f
g:
	x = 4
	goto h
c:
	q = 0
	goto b
j:
	C = g + 4
	if e+C != f {
		g = C
		goto i
	}
	goto c
k:
	if o == 0 {
		goto m
	}
	base.MemoryCopy(m, h, A, o)
m:
	F = *I(p.Add(a, v(u(b))+4))
	B = F
	goto l
}
func Fn47582(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn47583(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
g:
	if u(g) < 2147483644 {
		goto h
	}
	c = 1073741823
i:
	if c != 0 {
		goto j
	}
	h = 0
k:
	j = h + e
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn47594(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, w, d, D, c, x, y, n, b, z, e, f, g, h, E i
	var o, A, F, B, C, q, k i
	var l, r, G j
	_ = D
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if s == 0 {
		return 0
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	t = l0 + 36
	w = t
	d = s
d:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	D = base.B2i32(v(r) < v(l))
	if v(r) < v(l) {
		goto e
	}
	c = d
f:
	if v(r) < v(l) {
		goto g
	}
	x = 0
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d+x)), 0, 4)))
	if y != 0 {
		w = c
		d = y
		goto d
	}
	n = 0
	if c == t {
		k = n
		goto a
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(l) < v(G) {
		k = n
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if b == 0 {
		k = n
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if z != 0 {
		q = z
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if e == f {
		goto c
	}
	g = 0
i:
	h = e + g
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if E != b {
		goto j
	}
	o = f - e - g + -4
	A = h + 4
	if A != f {
		goto k
	}
	B = 0
l:
	*I(p.Add(a, v(u(l0))+212)) = h + o
	q = B
b:
	*I(p.Add(a, v(u(b))+4)) = q + 1
	k = b
a:
	return k
e:
	c = w
	goto f
g:
	x = 4
	goto h
c:
	q = 0
	goto b
j:
	C = g + 4
	if e+C != f {
		g = C
		goto i
	}
	goto c
k:
	if o == 0 {
		goto m
	}
	base.MemoryCopy(m, h, A, o)
m:
	F = *I(p.Add(a, v(u(b))+4))
	B = F
	goto l
}
func Fn47609(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn47610(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
g:
	if u(g) < 2147483644 {
		goto h
	}
	c = 1073741823
i:
	if c != 0 {
		goto j
	}
	h = 0
k:
	j = h + e
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn47621(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, w, d, D, c, x, y, n, b, z, e, f, g, h, E i
	var o, A, F, B, C, q, k i
	var l, r, G j
	_ = D
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if s == 0 {
		return 0
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	t = l0 + 36
	w = t
	d = s
d:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	D = base.B2i32(v(r) < v(l))
	if v(r) < v(l) {
		goto e
	}
	c = d
f:
	if v(r) < v(l) {
		goto g
	}
	x = 0
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d+x)), 0, 4)))
	if y != 0 {
		w = c
		d = y
		goto d
	}
	n = 0
	if c == t {
		k = n
		goto a
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(l) < v(G) {
		k = n
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if b == 0 {
		k = n
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if z != 0 {
		q = z
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if e == f {
		goto c
	}
	g = 0
i:
	h = e + g
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if E != b {
		goto j
	}
	o = f - e - g + -4
	A = h + 4
	if A != f {
		goto k
	}
	B = 0
l:
	*I(p.Add(a, v(u(l0))+212)) = h + o
	q = B
b:
	*I(p.Add(a, v(u(b))+4)) = q + 1
	k = b
a:
	return k
e:
	c = w
	goto f
g:
	x = 4
	goto h
c:
	q = 0
	goto b
j:
	C = g + 4
	if e+C != f {
		g = C
		goto i
	}
	goto c
k:
	if o == 0 {
		goto m
	}
	base.MemoryCopy(m, h, A, o)
m:
	F = *I(p.Add(a, v(u(b))+4))
	B = F
	goto l
}
func Fn47636(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn47637(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
g:
	if u(g) < 2147483644 {
		goto h
	}
	c = 1073741823
i:
	if c != 0 {
		goto j
	}
	h = 0
k:
	j = h + e
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn47648(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, w, d, D, c, x, y, n, b, z, e, f, g, h, E i
	var o, A, F, B, C, q, k i
	var l, r, G j
	_ = D
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if s == 0 {
		return 0
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	t = l0 + 36
	w = t
	d = s
d:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	D = base.B2i32(v(r) < v(l))
	if v(r) < v(l) {
		goto e
	}
	c = d
f:
	if v(r) < v(l) {
		goto g
	}
	x = 0
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d+x)), 0, 4)))
	if y != 0 {
		w = c
		d = y
		goto d
	}
	n = 0
	if c == t {
		k = n
		goto a
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(l) < v(G) {
		k = n
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if b == 0 {
		k = n
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if z != 0 {
		q = z
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if e == f {
		goto c
	}
	g = 0
i:
	h = e + g
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if E != b {
		goto j
	}
	o = f - e - g + -4
	A = h + 4
	if A != f {
		goto k
	}
	B = 0
l:
	*I(p.Add(a, v(u(l0))+212)) = h + o
	q = B
b:
	*I(p.Add(a, v(u(b))+4)) = q + 1
	k = b
a:
	return k
e:
	c = w
	goto f
g:
	x = 4
	goto h
c:
	q = 0
	goto b
j:
	C = g + 4
	if e+C != f {
		g = C
		goto i
	}
	goto c
k:
	if o == 0 {
		goto m
	}
	base.MemoryCopy(m, h, A, o)
m:
	F = *I(p.Add(a, v(u(b))+4))
	B = F
	goto l
}
func Fn47666(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn47667(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
g:
	if u(g) < 2147483644 {
		goto h
	}
	c = 1073741823
i:
	if c != 0 {
		goto j
	}
	h = 0
k:
	j = h + e
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn47678(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, w, d, D, c, x, y, n, b, z, e, f, g, h, E i
	var o, A, F, B, C, q, k i
	var l, r, G j
	_ = D
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if s == 0 {
		return 0
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	t = l0 + 36
	w = t
	d = s
d:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	D = base.B2i32(v(r) < v(l))
	if v(r) < v(l) {
		goto e
	}
	c = d
f:
	if v(r) < v(l) {
		goto g
	}
	x = 0
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d+x)), 0, 4)))
	if y != 0 {
		w = c
		d = y
		goto d
	}
	n = 0
	if c == t {
		k = n
		goto a
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(l) < v(G) {
		k = n
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if b == 0 {
		k = n
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if z != 0 {
		q = z
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if e == f {
		goto c
	}
	g = 0
i:
	h = e + g
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if E != b {
		goto j
	}
	o = f - e - g + -4
	A = h + 4
	if A != f {
		goto k
	}
	B = 0
l:
	*I(p.Add(a, v(u(l0))+212)) = h + o
	q = B
b:
	*I(p.Add(a, v(u(b))+4)) = q + 1
	k = b
a:
	return k
e:
	c = w
	goto f
g:
	x = 4
	goto h
c:
	q = 0
	goto b
j:
	C = g + 4
	if e+C != f {
		g = C
		goto i
	}
	goto c
k:
	if o == 0 {
		goto m
	}
	base.MemoryCopy(m, h, A, o)
m:
	F = *I(p.Add(a, v(u(b))+4))
	B = F
	goto l
}
func Fn47693(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn47694(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
g:
	if u(g) < 2147483644 {
		goto h
	}
	c = 1073741823
i:
	if c != 0 {
		goto j
	}
	h = 0
k:
	j = h + e
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn47705(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, w, d, D, c, x, y, n, b, z, e, f, g, h, E i
	var o, A, F, B, C, q, k i
	var l, r, G j
	_ = D
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if s == 0 {
		return 0
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	t = l0 + 36
	w = t
	d = s
d:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	D = base.B2i32(v(r) < v(l))
	if v(r) < v(l) {
		goto e
	}
	c = d
f:
	if v(r) < v(l) {
		goto g
	}
	x = 0
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d+x)), 0, 4)))
	if y != 0 {
		w = c
		d = y
		goto d
	}
	n = 0
	if c == t {
		k = n
		goto a
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(l) < v(G) {
		k = n
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if b == 0 {
		k = n
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if z != 0 {
		q = z
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if e == f {
		goto c
	}
	g = 0
i:
	h = e + g
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if E != b {
		goto j
	}
	o = f - e - g + -4
	A = h + 4
	if A != f {
		goto k
	}
	B = 0
l:
	*I(p.Add(a, v(u(l0))+212)) = h + o
	q = B
b:
	*I(p.Add(a, v(u(b))+4)) = q + 1
	k = b
a:
	return k
e:
	c = w
	goto f
g:
	x = 4
	goto h
c:
	q = 0
	goto b
j:
	C = g + 4
	if e+C != f {
		g = C
		goto i
	}
	goto c
k:
	if o == 0 {
		goto m
	}
	base.MemoryCopy(m, h, A, o)
m:
	F = *I(p.Add(a, v(u(b))+4))
	B = F
	goto l
}
func Fn47717(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn47718(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
g:
	if u(g) < 2147483644 {
		goto h
	}
	c = 1073741823
i:
	if c != 0 {
		goto j
	}
	h = 0
k:
	j = h + e
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn47731(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, w, d, D, c, x, y, n, b, z, e, f, g, h, E i
	var o, A, F, B, C, q, k i
	var l, r, G j
	_ = D
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if s == 0 {
		return 0
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	t = l0 + 36
	w = t
	d = s
d:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	D = base.B2i32(v(r) < v(l))
	if v(r) < v(l) {
		goto e
	}
	c = d
f:
	if v(r) < v(l) {
		goto g
	}
	x = 0
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d+x)), 0, 4)))
	if y != 0 {
		w = c
		d = y
		goto d
	}
	n = 0
	if c == t {
		k = n
		goto a
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(l) < v(G) {
		k = n
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if b == 0 {
		k = n
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if z != 0 {
		q = z
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if e == f {
		goto c
	}
	g = 0
i:
	h = e + g
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if E != b {
		goto j
	}
	o = f - e - g + -4
	A = h + 4
	if A != f {
		goto k
	}
	B = 0
l:
	*I(p.Add(a, v(u(l0))+212)) = h + o
	q = B
b:
	*I(p.Add(a, v(u(b))+4)) = q + 1
	k = b
a:
	return k
e:
	c = w
	goto f
g:
	x = 4
	goto h
c:
	q = 0
	goto b
j:
	C = g + 4
	if e+C != f {
		g = C
		goto i
	}
	goto c
k:
	if o == 0 {
		goto m
	}
	base.MemoryCopy(m, h, A, o)
m:
	F = *I(p.Add(a, v(u(b))+4))
	B = F
	goto l
}
func Fn47747(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn47748(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
g:
	if u(g) < 2147483644 {
		goto h
	}
	c = 1073741823
i:
	if c != 0 {
		goto j
	}
	h = 0
k:
	j = h + e
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn47759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, w, d, D, c, x, y, n, b, z, e, f, g, h, E i
	var o, A, F, B, C, q, k i
	var l, r, G j
	_ = D
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if s == 0 {
		return 0
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	t = l0 + 36
	w = t
	d = s
d:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	D = base.B2i32(v(r) < v(l))
	if v(r) < v(l) {
		goto e
	}
	c = d
f:
	if v(r) < v(l) {
		goto g
	}
	x = 0
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d+x)), 0, 4)))
	if y != 0 {
		w = c
		d = y
		goto d
	}
	n = 0
	if c == t {
		k = n
		goto a
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(l) < v(G) {
		k = n
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if b == 0 {
		k = n
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if z != 0 {
		q = z
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if e == f {
		goto c
	}
	g = 0
i:
	h = e + g
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if E != b {
		goto j
	}
	o = f - e - g + -4
	A = h + 4
	if A != f {
		goto k
	}
	B = 0
l:
	*I(p.Add(a, v(u(l0))+212)) = h + o
	q = B
b:
	*I(p.Add(a, v(u(b))+4)) = q + 1
	k = b
a:
	return k
e:
	c = w
	goto f
g:
	x = 4
	goto h
c:
	q = 0
	goto b
j:
	C = g + 4
	if e+C != f {
		g = C
		goto i
	}
	goto c
k:
	if o == 0 {
		goto m
	}
	base.MemoryCopy(m, h, A, o)
m:
	F = *I(p.Add(a, v(u(b))+4))
	B = F
	goto l
}
func Fn47860(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, c, o, q, r, s, e, t, w, f, x, y, g, z, A i
	var B, C, D, E, F, b, G, H, J, K, L, N, h, O, P, Q i
	var R, S, T, U, V, W, k, X, Y, d i
	var Z j
	_, _ = V, X
	l = 0
	n = m.G0
	c = n - 256
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if 3 < o {
		goto d
	}
	q = Fn47844(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn47842(m, q, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = l
c:
	m.G0 = c + 256
	return d
d:
	e = 1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-48)), 0, 4)))
	f = l1 + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	g = m.T0[y].(func(*base.Module, i) i)(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		d = e
		goto c
	}
	E = Fn46702(m, l0, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		d = e
		goto c
	}
	b = Fn47148(m, c+8, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn51272(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	J = Fn47146(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 0 {
		k = 1
		goto e
	}
	L = *I(p.Add(a, u(l1)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+-48)), 0, 4)))
	h = l1 + N
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 32, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = Fn51878(m, Q, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	k = S
e:
	X = Fn47150(m, b)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		d = k
		goto c
	}
a:
	return 0
b:
	U = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = Fn47150(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn49280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, h, b, k, l, n, c, o, q, r, s, t, w, x, d i
	var y, z, A, B, C, D, E, e, F, G, H, J, K, L, N, O i
	var P, Q, R, S i
	var T j
	f = m.G0
	g = *I(p.Add(a, base.MemoryEA32(m, u(l0), 312, 316)))
	h = *I(p.Add(a, base.MemoryEA32(m, u(g), 52, 56)))
	b = m.T0[h].(func(*base.Module, i, i) i)(m, l0+312, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA32(m, u(b), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA32(m, u(l), 28, 32)))
	c = m.T0[n].(func(*base.Module, i) i)(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA32(m, u(c), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA32(m, u(q), 24, 28)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, c, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, base.MemoryEA32(m, u(w), 28, 32)))
	d = m.T0[x].(func(*base.Module, i) i)(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA32(m, u(d), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA32(m, u(z), 32, 36)))
	B = m.T0[A].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto c
	}
	D = *I(p.Add(a, u(b)))
	E = *I(p.Add(a, base.MemoryEA32(m, u(D), 28, 32)))
	e = m.T0[E].(func(*base.Module, i) i)(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA32(m, u(e), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA32(m, u(G), 16, 20)))
	J = m.T0[H].(func(*base.Module, i) i)(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		*I(p.Add(a, base.MemoryEA32(m, u(l3), 0, 4))) = b
		return 0
	}
c:
	*I(p.Add(a, base.MemoryEA32(m, u(l3), 0, 4))) = 0
	Q = *I(p.Add(a, u(b)))
	R = *I(p.Add(a, base.MemoryEA32(m, u(Q), 8, 12)))
	m.T0[R].(func(*base.Module, i))(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	return 1
a:
	L = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	N = *I(p.Add(a, base.MemoryEA32(m, u(b), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA32(m, u(N), 8, 12)))
	m.T0[O].(func(*base.Module, i))(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
b:
	return 0
	goto b
}
func Fn50702(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, t, w, x, y, c, z, A, e, B, C, D, E i
	var f, F, G, H, K, g, L, N, O, n, o, P, h, Q, R, T i
	var k, U, V, W, l, X, Y, Z i
	var aa d
	var ab, ac, ad, ae j
	q = m.G0
	b = q - 48
	m.G0 = b
	Fn50688(m, b+24, l1+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	Fn14737(m, b+36, b+24, 1018652)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	aa = m.T0[w].(func(*base.Module, i) d)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn7988(m, b+12, aa)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = Fn33736(m, b+36, b+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = ae
	*J(p.Add(a, u(c))) = 0
	n = 8
	o = c + n
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+n)), 0, 4))) = P
	*I(p.Add(a, u(o))) = 0
	h = b + 12
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < Q {
		goto e
	}
	R = *I(p.Add(a, u(h)))
	T = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, R, T&2147483647)
	a = m.M
e:
	k = b + 36
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < U {
		goto f
	}
	V = *I(p.Add(a, u(k)))
	W = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, V, W&2147483647)
	a = m.M
f:
	l = b + 24
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < X {
		goto g
	}
	Y = *I(p.Add(a, u(l)))
	Z = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
g:
	m.G0 = b + 48
	return
b:
	return
c:
	K = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	g = b + 24
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < L {
		goto h
	}
	N = *I(p.Add(a, u(g)))
	O = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, N, O&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto b
a:
	E = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	f = b + 36
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < F {
		goto i
	}
	G = *I(p.Add(a, u(f)))
	H = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto c
d:
	A = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	e = b + 12
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < B {
		goto j
	}
	C = *I(p.Add(a, u(e)))
	D = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, C, D&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto a
}
func Fn51307(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, B, e, C, h, j, b, k, f, D, E, c, F, G, l i
	var H, J, g, K, L, N, n, O, P, o, Q, R, q, T, U, r i
	var s, V, W, X, Y, t, d, Z, w, x, y i
	_ = Z
	z = Fn9478(m, l1)
	a = m.M
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 408, 4)))
	e = m.T0[B].(func(*base.Module, i) i)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if h == j {
		goto b
	}
	b = h
c:
	k = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if f == k {
		c = k
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+-164)), 0, 4)))
	c = f + E
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+-48)), 0, 4)))
	l = c + G
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 20, 4)))
	g = m.T0[J].(func(*base.Module, i) i)(m, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if N < 0 {
		goto e
	}
	n = g
f:
	O = *I(p.Add(a, u(c)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+-48)), 0, 4)))
	o = c + P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 4)))
	q = m.T0[R].(func(*base.Module, i) i)(m, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if r < 0 {
		goto g
	}
	s = r
h:
	V = *I(p.Add(a, base.MemoryEA(m, 112, 16043876, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	X = m.T0[W].(func(*base.Module, i, i, i, i, i, i) i)(m, 16043876, l1, z, n, s, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		y = c
		goto i
	}
	t = b + 4
	d = *I(p.Add(a, v(u(e))+4))
	Z = base.B2i32(b == d)
	if b == d {
		goto j
	}
	w = t
k:
	if b == d {
		goto l
	}
	x = t
m:
	if x != j {
		b = w
		goto c
	}
b:
	y = 0
i:
	return y
a:
	return 0
e:
	n = L
	goto f
g:
	s = U
	goto h
j:
	w = b
	goto k
l:
	x = d
	goto m
}
func Fn52995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, z, A, C, k, d, l, D, e, n, o, q, E, r, s, F i
	var G, c, t, H, K, L, w, N, O, P, Q, x, R, f, S, T i
	var U, V, W i
	var g, h, X j
	_ = D
	if l2 == 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 208, 4)))
	g = m.T0[z].(func(*base.Module, i) j)(m, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	C = 0
	k = *I(p.Add(a, base.MemoryEA(m, 0, 18406848, 4)))
	if k == C {
		goto a
	}
	d = k
	l = 18406848
e:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	D = base.B2i32(v(h) < v(g))
	if v(h) < v(g) {
		goto f
	}
	e = d
g:
	if v(h) < v(g) {
		goto h
	}
	n = 0
i:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 4)))
	if o != 0 {
		d = o
		l = e
		goto e
	}
	if e == 18406848 {
		goto a
	}
	X = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if v(g) < v(X) {
		goto a
	}
	q = 0
	Fn52178(m, 1148, q, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	return 138
a:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if r == 0 {
		goto j
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	if s != 0 {
		c = s
		goto k
	}
j:
	F = m.G1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+384)), 0, 4)))
	c = G
k:
	t = Fn52812(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if l2 == 0 {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+-48)), 0, 4)))
	w = l2 + L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == 0 {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	R = m.G0
	f = R - 16
	m.G0 = f
	Fn14679(m, c, 0, x, f+8)
	a = m.M
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 225, 1))))
	if S != 0 {
		goto d
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1442, 1))))
	if T&24 == 0 {
		goto d
	}
	Fn14679(m, c, 1, x, f+8)
	a = m.M
d:
	U = 1
	*B(p.Add(a, v(u(t))+225)) = b(U)
	m.G0 = f + 16
c:
	V = Fn52970(m, c, l1, l2)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		return V
	}
b:
	return 0
f:
	e = l
	goto g
h:
	n = 4
	goto i
}
func Fn53043(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, d, s, t, h, k, g, w, e, x, l, y, z, A, n i
	var C, D, E, F, G, H, J i
	var f, o, q, K j
	r = m.G0
	c = r - 144
	m.G0 = c
	d = Fn52812(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn52818(m, d, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = c + 129
	k = 0
	f = base.I64_extend_i32_u(l2)
d:
	g = h + -1
	o = 36
	q = base.I64_div_u_s(f, o)
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(f-q*o))), 14720596, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(w)
	e = k + 1
	if 35 < v(f) {
		h = g
		k = e
		f = q
		goto d
	}
	if e == 0 {
		goto e
	}
	base.MemoryCopy(m, c, g, e)
e:
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 1))) = b(x)
	l = Fn58788(m, d, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if l != 10 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 432, 4)))
	if z == 0 {
		goto c
	}
	Fn54807(m, d, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
c:
	n = 0
	C = Fn52799(m, l, n, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	Fn52819(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto f
	}
	m.G0 = c + 144
	return C
a:
	return 0
b:
	E = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn52819(m, d)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		{
			m.ExcTag = u(E)
			m.ExcVals[0] = v(K)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53105(m *base.Module, l0 int32) {
	a := m.M
	var c, e, b, f, g, h, k, l, n, o, q, r, s, t, w, x i
	var y, z, A, B, C, D, E i
	var d, F j
	_, _ = h, n
	c = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = c
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = c
	*J(p.Add(a, u(b))) = d
	Fn54231(m, l0, b+16, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 4)))
	h = Fn9696(m, g+12, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+400))
	n = Fn9696(m, l+24, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	z = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < z {
		goto b
	}
	A = *I(p.Add(a, u(b)))
	B = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, A, B&2147483647)
	a = m.M
b:
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < C {
		goto c
	}
	D = *I(p.Add(a, v(u(b))+16))
	E = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, D, E&2147483647)
	a = m.M
c:
	m.G0 = b + 32
	return
a:
	q = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < r {
		goto d
	}
	s = *I(p.Add(a, u(b)))
	t = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
d:
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < w {
		goto e
	}
	x = *I(p.Add(a, v(u(b))+16))
	y = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, x, y&2147483647)
	a = m.M
e:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	return
}
func Fn53703(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, d, h, j, l, n, o, c, e, q, r, s, t, w i
	var x, y, z, A, C i
	_, _, _, _ = j, n, r, z
	f = m.G0
	b = f - 160
	m.G0 = b
	g = i(*B(p.Add(a, base.MemoryEA(m, 0, 18406528, 1))))
	if g != 1 {
		goto c
	}
	d = Fn52838(m, b+8, 2, 13246)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150336
	j = Fn59015(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	o = *I(p.Add(a, k[17]))
	*I(p.Add(a, k[17])) = o & -257
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+-4092)), 0, 4)))
	if e == 32 {
		goto d
	}
	if e != 16 {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[16]))), 0, 4)))
	r = Fn53704(m, c+-4096, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto f
	}
b:
	m.G0 = b + 160
	return
a:
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[16]))), 0, 4)))
	z = Fn53705(m, c+-4096, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto h
	}
	goto b
e:
	Fn58989(m, 426580, 337720, 1465)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto i
	}
	goto g
f:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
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
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53817(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, d, e, n, o, q, r, s, f, t, c, w, x, y, z i
	var A, B, C, h, D, E, F, G i
	var g, k, H j
	_ = E
	l = m.G0
	b = l - 176
	m.G0 = b
	d = 1
	e = 0
d:
	n = base.I32_div_u_s(d, i(500))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 352, 4)))
	q = 0
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if r == q {
		goto b
	}
	if l2 != 0 {
		goto e
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if 4 < s {
		goto b
	}
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 8))) = 10000000
	f = e + 1
	t = m.G0
	c = t - 16
	m.G0 = c
	g = *J(p.Add(a, base.MemoryEA(m, v(u(b+168)), 0, 8)))
	if g < 1 {
		goto c
	}
	k = base.I64_div_u_s(g, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = k
	H = k*3294967296 + g
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = u(H)
	w = m.G1
f:
	x = Fn9094(m, c, c)
	a = m.M
	if x != -1 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(w+28)), 0, 4)))
	if y == 27 {
		goto f
	}
c:
	m.G0 = c + 16
	if n*500+-1 != e {
		goto g
	}
	z = base.I32_div_u_s(f, i(100))
	*I(p.Add(a, v(u(b))+168)) = z
	A = *I(p.Add(a, v(u(l1))+352))
	B = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, A, i(0), 4)))))
	*I(p.Add(a, v(u(b))+12)) = B
	C = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(b))+8)) = C
	h = Fn53818(m, b+16, 1, 12006, b+168, b+12, b+8, l0+20)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150416
	E = Fn59015(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
g:
	if f != 60000 {
		d = d + 1
		e = f
		goto d
	}
	Fn58989(m, 1081386, 518928, 295)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 176
	return
a:
	return
}
func Fn53959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, j, k, l, n, o, q, r, s, t, w, d, e, x, y, z i
	var f, g, h, c, A, C, D i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b&512 == 0 {
		goto c
	}
	j = *I(p.Add(a, v(u(l0))+20))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 48, 1))))
	if k&1 != 0 {
		goto d
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 1))))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-3)), 0, 1))))
	c = i(u(l<<8|n)>>1) & 1023
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	A = Fn57940(m, l1, l0, c, l3, l4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	return A
d:
	Fn58989(m, 1434004, 505635, 3860)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u((o-q)&l1)), 64, 2))))
	if r != 0 {
		goto e
	}
	if b&64 == 0 {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	e = i(u(s) >> 13)
g:
	c = e & 1023
	goto a
e:
	if b&4096 != 0 {
		h = 1
		goto h
	}
	if b&64 == 0 {
		goto i
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	g = i(u(x) >> 13)
j:
	h = g & 1023
h:
	c = h + i(u(b)>>12)&1
	goto a
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if w&4 != 0 {
		goto k
	}
	d = 10
l:
	e = i(u(t) >> (uint(d) % 32))
	goto g
k:
	d = 20
	goto l
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if z&4 != 0 {
		goto m
	}
	f = 10
n:
	g = i(u(y) >> (uint(f) % 32))
	goto j
m:
	f = 20
	goto n
b:
	return 0
}
func Fn54716(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, h, j, k, b, l, n, o, q, r, c, s, t, w i
	var d, x, y, z, A i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	g = Fn58996(m, 16, 23250, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = g
	j = *I(p.Add(a, v(u(l1))+8))
	if j != 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = m.T0[k].(func(*base.Module, i, i) i)(m, l0, 20)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 16
	*I(p.Add(a, u(b))) = l0
	*J(p.Add(a, v(u(b))+8)) = 17179869184
	n = *I(p.Add(a, u(l0)))
	o = m.T0[n].(func(*base.Module, i, i) i)(m, l0, 64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+8)) = b
	*I(p.Add(a, v(u(b))+4)) = o
	r = *I(p.Add(a, v(u(l1))+12))
	c = 0
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+c)), 0, 4)))
	if s != 0 {
		goto e
	}
	t = *I(p.Add(a, v(u(l1))+16))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+c)), 0, 4)))
	if w != 0 {
		goto f
	}
	d = c + 4
	if d == 24 {
		goto g
	}
	c = d
	goto d
e:
	Fn58989(m, 204771, 505868, 498)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 203646, 505868, 492)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 203771, 505868, 486)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	return
h:
	Fn58989(m, 204808, 505868, 499)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto h
}
func Fn54947(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, d, k, e, l, n, c, o, f, q, r, s, t, w, x i
	var y, z, A, g, B, C, D j
	h = m.G0
	b = h - 16
	m.G0 = b
	d = Fn9012(m, 4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = Fn8057(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	c = Fn9012(m, 32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l2
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(c))+4)) = z
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	g = 0
	*J(p.Add(a, v(u(l1))+8)) = g
	*J(p.Add(a, v(u(c))+12)) = A
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, v(u(l1))+16)) = g
	*J(p.Add(a, v(u(c))+20)) = B
	*I(p.Add(a, v(u(b))+12)) = 0
	f = Fn9533(m, l0, 0, 23307, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if f != 0 {
		goto f
	}
	m.G0 = b + 16
	return l0
e:
	n = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, d, 4)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
a:
	return 0
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn53170(m, b+12, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
c:
	s = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	Fn54965(m, b+8, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto b
f:
	Fn8001(m, f, 476932)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn55123(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, c, d, e, l, n, o, q, r, s, t, w, x, f i
	var y, z, A, C, D, E, F, G, H i
	var K j
	_, _ = w, G
	g = m.G0
	b = g - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 1416
	*I(p.Add(a, v(u(b))+24)) = 339915
	K = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = K
	Fn52839(m, l0, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if l2 != 0 {
		e = c
		goto d
	}
	d = c + -1
	*I(p.Add(a, v(u(l1))+20)) = d
	e = d
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if e|l != 0 {
		goto e
	}
	n = i(*B(p.Add(a, u(l1))))
	if n != 1 {
		goto f
	}
e:
	o = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(o))
	q = base.AtomicLoad32_8u(m, l0, i(28))
	if q != 1 {
		goto b
	}
	r = 0
	base.AtomicStore32_8(m, l0, i(28), r)
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57688(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	G = 0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[18])) = H + 1
b:
	m.G0 = b + 32
	return
a:
	return
f:
	w = Fn54974(m, l0+48, b+20)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(b))+20))
	if f == 0 {
		goto g
	}
	y = Fn54975(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn9058(m, y)
	a = m.M
g:
	A = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(A))
	C = base.AtomicLoad32_8u(m, l0, i(28))
	if C != 1 {
		goto b
	}
	D = 0
	base.AtomicStore32_8(m, l0, i(28), D)
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57688(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn55341(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, d, l, n, o, q, e, g, r, s, t, w, x, y i
	var z, A, B i
	var h, c, C j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	if base.B2i32(h&4095 == 0) == 0 {
		goto b
	}
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if c == 0 {
		goto c
	}
	if base.B2i32(c&4095 == 0) == 0 {
		goto d
	}
	f = *I(p.Add(a, v(u(b))+16))
	if f == -1 {
		goto e
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, u(l1)))
	n = Fn54048(m, f, l, base.I32_wrap_i64(c), h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 10 {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = 10
	r = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(g), base.Ui32(i(63))))
	if r != g {
		goto g
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+q<<2)), 0, 4)))
	*I(p.Add(a, v(u(e))+4)) = t
g:
	w = *I(p.Add(a, v(u(d))+8))
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4)))))
	return x
e:
	Fn58989(m, 1467718, 339645, 176)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1086251, 509275, 1547)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1088793, 509275, 1546)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 1451184, 509275, 1543)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	C = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+24)) = C + c
	return 10
a:
	return 0
}
func Fn55389(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, s, t, g, h, c, w, x, y, z, j, d, k, l, e i
	var n, A, B, o, q, C, D, f i
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 84, 4)))
	if t == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g == h {
		goto a
	}
	c = g
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 76, 4)))
	*I(p.Add(a, u(b))) = x
	Fn55390(m, b+4, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	j = c + 4
	if j != h {
		c = j
		goto c
	}
	d = *I(p.Add(a, v(u(b))+4))
	if d == 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = d
	Fn9058(m, d)
	a = m.M
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if k == l {
		goto e
	}
	e = k
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if n == 0 {
		goto g
	}
	A = Fn55329(m, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	Fn9058(m, A)
	a = m.M
g:
	o = e + 4
	if o != l {
		e = o
		goto f
	}
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if q == 0 {
		goto h
	}
	C = Fn55386(m, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	Fn9058(m, C)
	a = m.M
h:
	f = *I(p.Add(a, v(u(l0))+4))
	if f == 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+8)) = f
	Fn9058(m, f)
	a = m.M
i:
	m.G0 = b + 16
	return l0
d:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn55804(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, c, t, w, x, l, d, n, e, o, q, y, z, A, f, g i
	var h, k, C, r, D, E, F, G, H, K, L, N, O i
	var P j
	_ = K
	s = m.G0
	c = s - 48
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	w = Fn59005(m, t, c+40, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = 0
	l = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = e&-8 + 8
	P = j(*U(p.Add(a, v(u(d))+28)))
	if v(base.I64_extend_i32_u(n)+base.I64_extend_i32_u(o)) <= v(P) {
		f = d
		g = n
		h = e
		goto c
	}
	q = Fn59052(m, l, e+1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	A = *I(p.Add(a, v(u(l1))+4))
	f = q
	g = z
	h = A
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4))) = g + o
	k = f + g
	*I(p.Add(a, v(u(c))+8)) = k
	if h == 0 {
		goto d
	}
	C = *I(p.Add(a, u(l1)))
	base.MemoryCopy(m, k, C, h)
d:
	r = *I(p.Add(a, v(u(l1))+4))
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k+r)), 0, 1))) = b(D)
	*J(p.Add(a, v(u(c))+24)) = 0
	*I(p.Add(a, v(u(c))+12)) = r
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(c))+16)) = E
	F = Fn58997(m, 16, 23515)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+20)) = F
	H = *I(p.Add(a, v(u(l0))+200))
	K = Fn59001(m, H, c+40, c+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l1))+4))
	O = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, v(u(l0))+96)) = N + O + 120
b:
	m.G0 = c + 48
	return
a:
	return
}
func Fn56082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aS, g, aT, o, aU, aV, aW, q, ad, aX, h, ae, r, af, s, t i
	var ag, w, x, ah, y, ai, z, aj, ak, al, am, an, aY, aZ, ao, A i
	var C, ap, D, aq, E, ar, as, j, a0, k, at, a1, a2, au, a3, a4 i
	var a5, a6, a7, av, a8, aw, a9, ba, bb, e, bc, c, f, bd, F, be i
	var G, H, bf, ax, l, ay, bg, bh, J, bi, az, K, L, aA, N, aB i
	var O, aC, aD, aE, n, P, aF, Q, R, aG, S, aH, T, aI, aJ, bj i
	var bk, U, V, aK, W, aL, X, aM, aN, Y, Z, aO, aa, aP, ab, aQ i
	var aR, d, bl, ac i
	_ = a9
	aS = m.G0
	g = aS - 16
	m.G0 = g
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	if aT&66 == 0 {
		goto c
	}
	o = l0 + 552
	aU = Fn22199(m, o)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto d
	}
	if aU != 0 {
		ac = -5
		goto e
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 564, 4)))
	q = aW + 132
	ad = 0
	aX = m.G0
	h = aX - 16
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if u(r) <= u(ae) {
		an = ad
		goto f
	}
	af = 0
	s = ae
	t = -1
j:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if ag == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = ag
	w = 0
	x = h + 8
l:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if ah == 0 {
		goto m
	}
	y = 0
	ai = t - w
n:
	z = 1
	aj = ai + z
	if i(u(ah)>>(uint(y)%32))&z == 0 {
		y = y + z
		ai = aj
		goto n
	}
	j = aj
g:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	if u(a0) <= u(j) {
		goto c
	}
	k = j
o:
	at = Fn22197(m, o, k, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto d
	}
	if at == 0 {
		goto p
	}
	a2 = i(*B(p.Add(a, v(u(l0))+569)))
	if a2 != 0 {
		goto q
	}
	au = 213641
r:
	a3 = *I(p.Add(a, v(u(l0))+8))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 232, 4)))
	a5 = *I(p.Add(a, v(u(l0))+4))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 196, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 28, 4)))
	if av != 0 {
		goto s
	}
	aw = 0
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aw
	a9 = Fn22198(m, o, l1, 256, 213874, a6, a4, 215244, au, g)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto d
	}
	ac = at
e:
	m.G0 = g + 16
	return ac
c:
	ac = 0
	goto e
d:
	return 0
h:
	j = -1
	goto g
f:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aZ = *I(p.Add(a, v(u(q))+8))
	ao = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = aY & (aZ ^ ao)
	A = ad
	C = an + ao
u:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+12+A)), 0, 1))))
	if ap == 0 {
		goto v
	}
	D = 0
	aq = C
w:
	E = 1
	ar = aq + E
	if i(u(ap)>>(uint(D)%32))&E == 0 {
		D = D + E
		aq = ar
		goto w
	}
	j = ar
	goto g
x:
	an = al << 5
	goto f
k:
	al = af + 1
	am = s + 4
	if u(am) < u(r) {
		af = al
		s = am
		t = t + 32
		goto j
	}
	goto x
m:
	ak = w + -8
	if ak != -32 {
		w = ak
		x = x + 1
		goto l
	}
	goto h
v:
	as = A + 1
	if as != 4 {
		A = as
		C = C + 8
		goto u
	}
	goto h
p:
	bb = *I(p.Add(a, v(u(l0))+564))
	e = bb + 132
	bc = m.G0
	c = bc - 16
	f = k + 1
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(bd) <= u(f) {
		d = -1
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	be = *I(p.Add(a, u(e)))
	G = i(u(f) >> 5)
	H = be + G<<2
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = bf
	ax = 3
	l = i(u(f)>>(uint(ax)%32)) & ax
	if l == 0 {
		goto i
	}
	if l == 0 {
		goto i
	}
	base.MemoryFill(m, c+8, i(0), l)
i:
	ay = c + 8 | l
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	bh = bg & (i(255) << (uint(f&7) % 32))
	*B(p.Add(a, u(ay))) = b(bh)
	J = *I(p.Add(a, v(u(c))+8))
	if H != F {
		goto y
	}
	bi = *I(p.Add(a, v(u(e))+8))
	az = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = J & (bi ^ az)
	K = 0
	L = f&-32 + az
z:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+K)), 0, 1))))
	if aA == 0 {
		goto A
	}
	N = 0
	aB = L
B:
	O = 1
	aC = aB + O
	if i(u(aA)>>(uint(N)%32))&O == 0 {
		N = N + O
		aB = aC
		goto B
	}
	d = aC
a:
	bl = *I(p.Add(a, v(u(l0))+572))
	if u(d) < u(bl) {
		k = d
		goto o
	}
	goto c
q:
	au = 213610
	goto r
s:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(av+k<<2)), 0, 4)))
	aw = a8
	goto t
b:
	d = -1
	goto a
y:
	if J != 0 {
		goto C
	}
	aE = H
	n = G<<5 | 31
D:
	P = aE + 4
	if u(F) <= u(P) {
		goto E
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if aF == 0 {
		aE = P
		n = n + 32
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aF
	Q = 0
	R = n
F:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+Q)), 0, 1))))
	if aG == 0 {
		goto G
	}
	S = 0
	aH = R
H:
	T = 1
	aI = aH + T
	if i(u(aG)>>(uint(S)%32))&T == 0 {
		S = S + T
		aH = aI
		goto H
	}
	d = aI
	goto a
A:
	aD = K + 1
	if aD != 4 {
		K = aD
		L = L + 8
		goto z
	}
	goto b
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = J
	Y = 0
	Z = G<<5 + -1
I:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+Y)), 0, 1))))
	if aO == 0 {
		goto J
	}
	aa = 0
	aP = Z
K:
	ab = 1
	aQ = aP + ab
	if i(u(aO)>>(uint(aa)%32))&ab == 0 {
		aa = aa + ab
		aP = aQ
		goto K
	}
	d = aQ
	goto a
E:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	bk = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = bj & (bk ^ -1)
	U = 0
	V = c + 12
L:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if aK == 0 {
		goto M
	}
	W = 0
	aL = n - U
N:
	X = 1
	aM = aL + X
	if i(u(aK)>>(uint(W)%32))&X == 0 {
		W = W + X
		aL = aM
		goto N
	}
	d = aM
	goto a
G:
	aJ = Q + 1
	if aJ != 4 {
		Q = aJ
		R = R + 8
		goto F
	}
	goto b
M:
	aN = U + -8
	if aN != -32 {
		U = aN
		V = V + 1
		goto L
	}
	goto b
J:
	aR = Y + 1
	if aR != 4 {
		Y = aR
		Z = Z + 8
		goto I
	}
	goto b
	goto b
}
func Fn56542(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, g, d, h, k, s, t, w, x, y, z, A, C, l, D i
	var E, F, e, G, H, J, K, L, N, O, P, Q, R, S, T, n i
	var U, V, o, q, f i
	var W j
	r = m.G0
	c = r - 16
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if g != -1 {
		goto e
	}
	d = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if h == d {
		goto f
	}
	k = h + d
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	w = s | t
	*B(p.Add(a, u(k))) = b(w)
g:
	f = d
a:
	m.G0 = c + 16
	return f
e:
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l
	*I(p.Add(a, v(u(c))+8)) = l
	D = *I(p.Add(a, v(u(l1))+4))
	E = Fn54096(m, c+8, D, g, c+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == 0 {
		goto h
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	J = G & (H ^ -1)
	*B(p.Add(a, u(e))) = b(J)
c:
	N = *I(p.Add(a, v(u(c))+12))
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 308, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	S = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 24, 4)))
	n = m.T0[T].(func(*base.Module, i, i, i, i) i)(m, l0, E, N, Q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	q = *I(p.Add(a, v(u(c))+8))
	if q == 0 {
		f = n
		goto a
	}
	Fn9058(m, q+-16)
	a = m.M
	f = n
	goto a
f:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if x != 1 {
		goto i
	}
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))) = b(y)
	z = m.G1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+384)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = C
i:
	goto g
b:
	return 0
h:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if K != 1 {
		goto c
	}
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))) = b(L)
	goto c
d:
	V = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if o == 0 {
		goto j
	}
	Fn9058(m, o+-16)
	a = m.M
j:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto b
}
func Fn56948(m *base.Module, l0 int32) {
	a := m.M
	var r, b, e, f, s, g, t, k, l, w, c, n, x, y, d, z i
	var o, A, B, C, h, D, E, F, G, H, J, K, L, N, O, P i
	var Q, R, S, T, q, U, V, W i
	var X j
	_, _, _, _, _, _, _ = A, E, J, L, P, S, V
	r = m.G0
	b = r - 304
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	if s != 2 {
		goto d
	}
	c = 5
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4))) = c
	n = 1
e:
	if n != 0 {
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 232, 4)))
	if 1 < u(y+-1) {
		goto g
	}
	d = Fn52838(m, b+152, 1, 12460)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150416
	o = d + 4
	A = Fn9639(m, o, 1510970, 60)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	h = Fn54261(m, o, C+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = Fn9639(m, h, 1524434, 10)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *I(p.Add(a, v(u(l0))+16))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	J = Fn54262(m, h, H+20)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = Fn9639(m, h, 1553562, 2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	S = Fn59015(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	q = Fn52838(m, b, 1, 15117)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 11150416
	V = Fn59015(m, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
g:
	m.G0 = b + 304
	return
f:
	Fn58989(m, 0, 512797, 1129)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = *I(p.Add(a, v(u(f))+48))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 100, 4)))
	if t == 1 {
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 136, 4))) = e
		c = 4
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 296, 4)))
	if k == 16 {
		goto h
	}
	if k != 10 {
		c = 2
		goto c
	}
h:
	l = 5
	w = *I(p.Add(a, v(u(f))+40))
	if w != l {
		n = 0
		goto e
	}
	c = l
	goto c
a:
	return
b:
	O = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	P = Fn59015(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto a
}
func Fn57093(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var g u
	a := m.M
	var r, b, d, s, h, t, w, x, k, c, l, y, z j
	var n, A, B, o, f, q, C, D, e, E i
	r = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	b = r
	n = 0
b:
	g++
	if g&4095 == 0 {
		base.SpinRelax()
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, u(l0)))
	o = A + (B+-1)&base.I32_wrap_i64(b)<<3
	d = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8)))))
	s = j(*U(p.Add(a, u(l0))))
	if v(d) < v(b+s) {
		goto c
	}
	h = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if h != b {
		b = h
		goto b
	}
c:
	f = 0
	if v(d) <= v(b) {
		e = f
		goto a
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if v(t) < v(b) {
		e = f
		goto a
	}
	w = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(d), base.Ui64(b)))
	if w != d {
		goto d
	}
	x = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if x == b {
		goto e
	}
d:
	q = n + 1
	if u(l2) < u(q) {
		e = f
		goto a
	}
	k = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if k != b {
		b = k
		n = q
		goto b
	}
	e = f
a:
	return e
f:
	Fn58989(m, 1430748, 340055, 389)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, v(u(l0))+4))
	c = d
h:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	l = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, D+(C+-1)&base.I32_wrap_i64(c)<<3, i(0), 8)))))
	if v(l) <= v(c) {
		goto i
	}
	y = *J(p.Add(a, u(l1)))
	if v(c) <= v(y) {
		c = l
		goto h
	}
i:
	z = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if b != z {
		goto f
	}
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8))), v(c))
	e = base.B2i32(c != b)
	goto a
g:
	return 0
}
func Fn57348(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, t, h, w, x, y, z, A, e i
	var d, C, f, g i
	var D, E j
	k = m.G0
	c = k - 16
	m.G0 = c
	Fn57278(m, c+4, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < n {
		goto c
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, v(u(l1))+8))
	Fn9018(m, o, q&2147483647)
	a = m.M
c:
	D = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8)))
	*J(p.Add(a, u(l1))) = D
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4))) = r
	s = *I(p.Add(a, u(l1)))
	t = i(*S(p.Add(a, v(u(l1))+11)))
	if t < 0 {
		goto d
	}
	h = l1
e:
	w = Fn57620(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		g = 1504
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	*J(p.Add(a, v(u(c))+4)) = 0
	y = Fn57294(m, l0, 9359917, c+4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto f
	}
	d = *I(p.Add(a, v(u(c))+4))
	if y != 10 {
		f = 11
		goto g
	}
	C = *I(p.Add(a, v(u(c))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(base.B2i32(d != C))
	f = 10
g:
	if d == 0 {
		g = f
		goto b
	}
	*I(p.Add(a, v(u(c))+8)) = d
	Fn9058(m, d)
	a = m.M
	g = f
b:
	m.G0 = c + 16
	return g
a:
	return 0
d:
	h = s
	goto e
f:
	A = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if e == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = e
	Fn9058(m, e)
	a = m.M
h:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto a
}
func Fn57408(m *base.Module) int32 {
	a := m.M
	var h, r, b, s, t, l, c, d, w, n, x, y, z, A, C, D i
	var E, F, G, o, e i
	var q, g f
	var H, K j
	_, _, _ = z, C, H
	h = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	s = i(*B(p.Add(a, base.MemoryEA(m, 0, 18416197, 1))))
	if s != 0 {
		e = h
		goto b
	}
	t = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18416200, 4)))
	if l == t {
		e = h
		goto b
	}
	c = l
	q = f(600)
d:
	d = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(18411944), 4))), u(d))
	w = base.AtomicLoad32_8u(m, d, i(18411972))
	if w != 1 {
		goto e
	}
	n = 0
	base.AtomicStore32_8(m, n, i(18411972), n)
	x = *I(p.Add(a, k[19]))
	Fn57688(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[18])) = A + 1
e:
	C = Fn57683(m, c, 125000, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	H = Fn57690(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 511
	*I(p.Add(a, v(u(b))+8)) = 518255
	K = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = K
	Fn52839(m, 18411944, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = base.F32_add(q, f(-0.125))
	G = i(*B(p.Add(a, k[20])))
	if G != 0 {
		goto c
	}
	if base.F32_gt(g, f(0)) == 0 {
		goto c
	}
	o = *I(p.Add(a, k[21]))
	if o != 0 {
		c = o
		q = g
		goto d
	}
c:
	e = base.F32_le(g, f(0))
b:
	m.G0 = b + 16
	return e
a:
	return 0
}
func Fn57574(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var k, l, a, d, n, o, q, f, r, s, t, w, g, x, y, z i
	var A, h, C, e i
	var D j
	k = 0
	l = m.G0
	a = l - 32
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4))) = l1
	*B(p.Add(c, v(u(a))+27)) = b(k)
	*I(p.Add(c, v(u(a))+20)) = 11179060
	*I(p.Add(c, v(u(a))+16)) = 24018
	*I(p.Add(c, v(u(a))+8)) = l0
	*I(p.Add(c, v(u(a))+12)) = a + 28
	d = Fn55003(m, 10, 300, 5, a+8, 0, a+27)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	w = *I(p.Add(c, v(u(a))+20))
	g = *I(p.Add(c, base.MemoryEA(m, v(u(w)), 4, 4)))
	if g == 0 {
		goto d
	}
	x = *I(p.Add(c, v(u(a))+8))
	m.T0[g].(func(*base.Module, i))(m, x)
	c = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
d:
	if d != 0 {
		e = d
		goto b
	}
	A = i(*B(p.Add(c, v(u(a))+27)))
	if A&1 == 0 {
		e = d
		goto b
	}
	*I(p.Add(c, u(a))) = 1116492
	h = 1815
	Fn52178(m, h, 0, a)
	c = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = h
b:
	m.G0 = a + 32
	return e
c:
	o = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	q = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 20, 4)))
	f = *I(p.Add(c, base.MemoryEA(m, v(u(q)), 4, 4)))
	if f == 0 {
		goto f
	}
	r = *I(p.Add(c, v(u(a))+8))
	m.T0[f].(func(*base.Module, i))(m, r)
	c = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
f:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
a:
	return 0
g:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	c = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	c = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, f, g, h, k, c, d, e, l, n, o, q, r i
	var s, t, w, x, y, z, A, B j
	b = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 36, 4))) = 32
	*I(p.Add(a, u(l3))) = l0
	if l1|l2 != 0 {
		goto f
	}
	f = Fn4485(m, l3+4, 32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f != 0 {
		goto g
	}
	Fn2549(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
g:
	n = Fn4485(m, l3+40, 32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if n != 0 {
		goto d
	}
	Fn2549(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
d:
	return
f:
	if l1 == 0 {
		goto e
	}
	if l2 == 0 {
		goto e
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(l3))+4)) = s
	c = 24
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+28)), 0, 8))) = t
	d = 16
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+20)), 0, 8))) = w
	e = 8
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+12)), 0, 8))) = x
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 8))) = y
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l2+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+48)), 0, 8))) = z
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l2+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+56)), 0, 8))) = A
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+64)), 0, 8))) = B
	goto d
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	Fn58989(m, 0, 517944, 1531)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58222(m *base.Module, l0 int32, l1 int32) int32 {
	var r u
	a := m.M
	var s, t, w, x, y, z, A, f, C, g, h, c, D, j, k, E i
	var l, n, d, o, F, q, G, e, H, J, K i
	_ = x
	s = 10
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(124), 4))), u(s))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if u(t) < u(l1) {
		goto c
	}
	if l1 != 0 {
		goto d
	}
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))) = b(w)
d:
	x = Fn58221(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))))
	if z != 1 {
		goto e
	}
	A = *I(p.Add(a, v(u(l0))+4))
	if A != 0 {
		goto f
	}
	f = 10
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(124), 4)))))
	if C == f {
		e = f
		goto b
	}
g:
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(124), 4)))))
	return K
f:
	Fn58989(m, 1085305, 517356, 1535)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 165455, 517356, 1521)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	return e
e:
	g = *I(p.Add(a, v(u(l0))+128))
	h = *I(p.Add(a, v(u(l0))+132))
	if g == h {
		goto h
	}
	c = g
i:
	Fn59064(m, c, 4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = c + 12
	if j != h {
		c = j
		goto i
	}
h:
	k = 10
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(124), 4)))))
	if E != k {
		goto g
	}
	l = *I(p.Add(a, v(u(l0))+56))
	n = l0 + 52
	if l == n {
		e = k
		goto b
	}
	d = l
j:
	r++
	if r&16383 == 0 {
		base.SpinRelax()
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(64), 4)))))
	if F != 10 {
		goto k
	}
	q = *I(p.Add(a, v(u(d))+4))
	if q != n {
		d = q
		goto j
	}
	return 10
k:
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(64), 4)))))
	e = G
	goto b
}
func Fn58301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, j, k, c, l, n, e, o, f, q, g, r, s, t, w, h i
	var x i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 100, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 2, 2))))
	if i(u(j)>>13)&1023 != k {
		goto b
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = c
	*B(p.Add(a, v(u(l0))+92)) = b(c)
	*I(p.Add(a, v(u(l0))+84)) = c
	*I(p.Add(a, v(u(l0))+96)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 8))) = 0
	*I(p.Add(a, v(u(l0))+76)) = c
	*I(p.Add(a, v(u(l0))+132)) = 4
	*I(p.Add(a, v(u(l0))+108)) = c
	*I(p.Add(a, v(u(l0))+88)) = l1 & -1048065
	l = *I(p.Add(a, v(u(d))+20))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 49, 1))))
	if n&128 == c {
		goto c
	}
	e = 0
	Fn54359(m, d, e, l3, 4, l0, 503767, 861, l4, base.B2i32(l1&35 != e))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	g = 0
	*I(p.Add(a, v(u(l0))+136)) = g
	*I(p.Add(a, v(u(l0))+128)) = 3
	r = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	s = *I(p.Add(a, v(u(l0))+8))
	switch (r+-1)&s + -99 {
	case 0, 2:
		h = g
		goto e
	default:
	}
	t = *I(p.Add(a, v(u(l0))+48))
	w = i(*H(p.Add(a, v(u(l3))+2)))
	h = base.B2i32(t == w)
e:
	return h
b:
	Fn58989(m, 1411921, 503767, 859)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = 0
	Fn54348(m, d, f, l3, 4, l1, l0, f, 503767, 861, l4)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto d
	}
a:
	return 0
}
func Fn58504(m *base.Module) {
	a := m.M
	var h, c, g, l, n, o, e, f, q, r, s, t, w, x, y, z i
	var d, A, C, D, E, F, G, H, K i
	var L j
	_ = G
	h = m.G0
	c = h - 16
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18459480, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 168, 4)))
	*I(p.Add(a, v(u(g))+168)) = l + 1
	n = *I(p.Add(a, v(u(g))+96))
	if n != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 1941
	*I(p.Add(a, v(u(c))+8)) = 503904
	L = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = L
	Fn52839(m, g+44, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *I(p.Add(a, k[22]))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
	if q != 1 {
		d = e
		goto c
	}
	r = *I(p.Add(a, u(f)))
	if r != 3 {
		goto d
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 5, 1))))
	if s != 1 {
		d = e
		goto c
	}
	t = 0
	*B(p.Add(a, v(u(f))+5)) = b(t)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	*I(p.Add(a, v(u(e))+96)) = w + 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	Fn57688(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, k[22]))
	d = z
c:
	A = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(44), 4))), u(A))
	C = base.AtomicLoad32_8u(m, d, i(72))
	if C != 1 {
		goto b
	}
	D = 0
	base.AtomicStore32_8(m, d, i(72), D)
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	Fn57688(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[18])) = H + 1
b:
	m.G0 = c + 16
	return
d:
	Fn58989(m, 825910, 503904, 1948)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn58835(m *base.Module, l0 int32) {
	a := m.M
	var o, b, q, r, s, e, t, l, c, w, x, f, y, z, A, n i
	var B, d, C, D, E, F, G, H, K, L i
	var N, h, O, P, g j
	_ = H
	o = m.G0
	b = o - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 599
	*I(p.Add(a, v(u(b))+8)) = 338297
	N = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = N
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Fn52839(m, q+440, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	e = *I(p.Add(a, k[23]))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 49856, 4)))
	if t == s {
		d = e
		goto c
	}
	l = *I(p.Add(a, v(u(e))+536))
	if l == 0 {
		d = e
		goto c
	}
	c = l
e:
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(64), 4)))))
	if 3 <= u(w+-2) {
		goto f
	}
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(64), 4)))))
	if x != 3 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 472, 4)))
	h = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if y != 20 {
		g = h
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if z != 0 {
		g = h
		goto b
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 8)))
	if O != 7235411361152596301 {
		g = h
		goto b
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	g = P
b:
	if g == 0 {
		goto d
	}
	Fn22829(m, l0, c+48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	if n != 0 {
		c = n
		goto e
	}
	B = *I(p.Add(a, k[23]))
	d = B
c:
	C = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(440), 4))), u(C))
	D = base.AtomicLoad32_8u(m, d, i(468))
	if D != 1 {
		goto g
	}
	E = 0
	base.AtomicStore32_8(m, d, i(468), E)
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 444, 4)))
	Fn57688(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	K = *I(p.Add(a, k[18]))
	*I(p.Add(a, k[18])) = K + 1
g:
	m.G0 = b + 16
	return
a:
	return
f:
	Fn58989(m, 0, 337518, 1168)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, k, B, l, ai, r, L, N, s, O, P, aj, ak, al, am, an i
	var ao, C, Q, R, ap, S, T, n, aq, U, D, V, ar, t, o, b i
	var e, w, W, as, f, E, X, at, Y, F, Z, aa, au, h, g, ab i
	var ac, G, x, av, aw, c, H, ax, q, ay, az, ad, d, ae, j, J i
	var y, aA, af, z, K, ag, aB, A, aC i
	ah = m.G0
	k = ah - 16
	m.G0 = k
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	l = Fn9055(m, B+19)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if B == 0 {
		goto d
	}
	base.MemoryCopy(m, l+16, l2, B)
d:
	r = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = r
	*I(p.Add(a, v(u(l))+4)) = r
	L = *I(p.Add(a, v(u(l0))+4))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if r != N {
		goto e
	}
	S = 0
	T = L
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = S
	*I(p.Add(a, v(u(k))+8)) = T
	n = Fn58999(m, l0, k+8, l)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
	U = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	if n == D {
		A = D
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if ar != 0 {
		A = D
		goto b
	}
	t = *I(p.Add(a, u(l0)))
	o = n
	b = V
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if b != w {
		goto h
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if as != 0 {
		goto i
	}
	*I(p.Add(a, u(W))) = 1
j:
	*I(p.Add(a, u(b))) = 1
	*I(p.Add(a, u(e))) = 0
	z = e
k:
	K = *I(p.Add(a, v(u(U))+4))
	if z == K {
		A = K
		goto b
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if aB == 0 {
		o = z
		b = ag
		goto g
	}
	A = K
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 1
	aC = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = aC + 1
	m.G0 = k + 16
	return n
a:
	return 0
e:
	s = N
l:
	O = s + 16
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if P == 0 {
		goto m
	}
	aj = *I(p.Add(a, v(u(l0))+16))
	ak = m.T0[aj].(func(*base.Module, i, i, i) i)(m, P, l1, O)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	C = ak
n:
	if C < 0 {
		goto o
	}
	Q = 8
p:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s+Q)), 0, 4)))
	ap = *I(p.Add(a, u(l0)))
	if R != ap {
		s = R
		goto l
	}
	S = C
	T = s
	goto f
m:
	am = *I(p.Add(a, v(u(l0))+12))
	an = m.T0[am].(func(*base.Module, i, i) i)(m, l1, O)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	C = an
	goto n
o:
	Q = 4
	goto p
c:
	z = af
	goto k
h:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if aw != 0 {
		goto q
	}
	*I(p.Add(a, u(w))) = 1
	goto j
i:
	f = *I(p.Add(a, v(u(b))+8))
	if o == f {
		goto r
	}
	h = w
	g = e
	ab = o
	ac = b
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = G
	if G == t {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4))) = g
t:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = x
	av = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if g != av {
		goto u
	}
	*I(p.Add(a, v(u(x))+8)) = h
v:
	*I(p.Add(a, v(u(g))+12)) = h
	*I(p.Add(a, v(u(h))+8)) = g
	af = ab
	goto c
r:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(b))+8)) = E
	if E == t {
		Y = b
		F = e
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4))) = b
	X = *I(p.Add(a, v(u(b))+12))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	Y = at
	F = X
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = F
	if b == Y {
		goto x
	}
	Z = 8
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(F+Z)), 0, 4))) = f
	*I(p.Add(a, v(u(b))+12)) = f
	*I(p.Add(a, v(u(f))+4)) = b
	aa = *I(p.Add(a, v(u(f))+12))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	h = au
	g = aa
	ab = b
	ac = f
	goto s
x:
	Z = 4
	goto y
u:
	*I(p.Add(a, v(u(x))+4)) = h
	goto v
q:
	c = *I(p.Add(a, v(u(b))+4))
	if o == c {
		goto z
	}
	ad = b
	d = e
	ae = o
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	*I(p.Add(a, v(u(d))+8)) = J
	if J == t {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 12, 4))) = d
B:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4))) = y
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if d != aA {
		goto C
	}
	*I(p.Add(a, v(u(y))+4)) = j
D:
	*I(p.Add(a, v(u(d))+12)) = j
	*I(p.Add(a, v(u(j))+4)) = d
	af = ae
	goto c
z:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(b))+4)) = H
	if H == t {
		q = e
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4))) = b
	ax = *I(p.Add(a, v(u(b))+12))
	q = ax
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = q
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if b != ay {
		goto F
	}
	*I(p.Add(a, v(u(q))+8)) = c
G:
	*I(p.Add(a, v(u(b))+12)) = c
	*I(p.Add(a, v(u(c))+8)) = b
	az = *I(p.Add(a, v(u(c))+12))
	ad = c
	d = az
	ae = b
	goto A
F:
	*I(p.Add(a, v(u(q))+4)) = c
	goto G
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4))) = j
	goto D
}
func Fn59015(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, j, k, c, l, n, o, q, r, s, t i
	var w, x i
	_, _ = s, w
	d = m.G0
	b = d - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	Fn15195(m, b, l0+8, b+15)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	Fn59014(m, l0, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < h {
		goto c
	}
	j = *I(p.Add(a, u(b)))
	k = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, j, k&2147483647)
	a = m.M
c:
	c = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+4+l)), 0, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 9686584
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 51, 1))))
	if -1 < o {
		goto d
	}
	q = *I(p.Add(a, v(u(l0))+40))
	r = *I(p.Add(a, v(u(l0))+48))
	Fn9018(m, q, r&2147483647)
	a = m.M
d:
	*I(p.Add(a, v(u(l0))+8)) = 9686480
	s = Fn8423(m, l0+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn8075(m, l0+60)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.G0 = b + 16
	return l0
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn59403(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, t, b, w, k, l, n, x, d, o, q, y, r, s, z, e i
	var A, C, D, h, E, F, G, H, K, L, N, O, P, f, Q, R i
	var g i
	var S, T j
	_, _ = O, Q
	c = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c < w {
		g = c
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	l = 64
	n = Fn9470(m, k, l)
	a = m.M
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if x == l {
		goto d
	}
	d = 0
e:
	if d == 0 {
		g = c
		goto b
	}
	o = 61
	q = Fn9470(m, k, o)
	a = m.M
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if y == o {
		goto f
	}
	r = 0
g:
	if u(r) <= u(d) {
		goto h
	}
	s = d + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = s
	z = Fn9478(m, s)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = z
	S = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = S
	e = 0
	Fn60073(m, b+24, b+8, 64, e, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, u(l1)))
	if 0 < C {
		f = e
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	if D == 0 {
		f = e
		goto c
	}
	h = Fn60392(m, 168)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h == 0 {
		goto i
	}
	F = *I(p.Add(a, v(u(b))+24))
	G = *I(p.Add(a, v(u(b))+76))
	H = Fn59414(m, h, F, G, 0, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto j
	}
	f = H
c:
	Q = Fn59114(m, b+24)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = f
b:
	m.G0 = b + 80
	return g
d:
	d = n
	goto e
h:
	*I(p.Add(a, u(l1))) = 3
	g = c
	goto b
f:
	r = q
	goto g
a:
	return 0
i:
	*I(p.Add(a, u(l1))) = 7
	f = e
	goto c
j:
	L = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn60393(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn59114(m, b+24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
}
func Fn59478(m *base.Module) int32 {
	a := m.M
	var n, c, o, q, h, r, s, d, g, t, w, x, e, f, y, z i
	var A, j, C, D, l i
	_ = t
	n = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18525676, 4)))
	if c == n {
		goto b
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if o == 0 {
		goto b
	}
	q = 0
	h = *I(p.Add(a, k[26]))
	if h == q {
		goto e
	}
	r = *I(p.Add(a, k[27]))
	m.T0[h].(func(*base.Module, i, i))(m, r, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	d = 0
	*I(p.Add(a, k[24])) = d
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(18525692), 4))), u(d))
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18525680, 4)))
	if g == d {
		goto f
	}
	t = Fn59114(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn60393(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	e = 0
	*I(p.Add(a, k[25])) = e
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18525668), 4))), u(e))
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18525684, 4)))
	if f == e {
		goto c
	}
	y = 0
	z = i(*B(p.Add(a, base.MemoryEA(m, 0, 18525688, 1))))
	if z&1 == y {
		goto c
	}
	if f == 11206224 {
		goto d
	}
	A = 0
	j = *I(p.Add(a, k[26]))
	if j == A {
		goto g
	}
	C = *I(p.Add(a, k[27]))
	m.T0[j].(func(*base.Module, i, i))(m, C, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	l = 0
	*B(p.Add(a, k[28])) = b(l)
	*I(p.Add(a, k[29])) = l
c:
	return 1
e:
	Fn9058(m, c)
	a = m.M
	goto b
a:
	return 0
g:
	Fn9058(m, f)
	a = m.M
	goto d
}
func Fn59847(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, g, c, b, k, l, n, f, o, q, r, s, t, w, x, y i
	var z, A, B, C, D, E, F, d i
	var G, J j
	_, _ = r, w
	e = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = e
	b = Fn60392(m, 144)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		d = e
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = 32
	l = 2
	*H(p.Add(a, v(u(b))+8)) = h(l)
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = l0
	*I(p.Add(a, u(b))) = 11295544
	*I(p.Add(a, v(u(b))+100)) = b + 68
	*I(p.Add(a, v(u(b))+4)) = 11515044
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4))) = n
	f = Fn60621(m, b+116, 24359, 0, 8, c+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 4))) = 0
	q = *I(p.Add(a, v(u(b))+108))
	r = Fn59803(m, q, f, 0, c+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	C = *I(p.Add(a, v(u(c))+12))
	if 1 <= C {
		goto e
	}
	d = b
c:
	m.G0 = c + 16
	return d
a:
	return 0
b:
	y = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = Fn60537(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn60393(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
d:
	t = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = Fn60622(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto b
e:
	D = *I(p.Add(a, u(b)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	m.T0[E].(func(*base.Module, i))(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = 0
	goto c
}
func Fn60076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, o, c, q, r, f, k, s, t, w, d, x, l, y, n, h i
	var e i
	var z j
	g = 0
	o = m.G0
	c = o - 48
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if g < q {
		e = g
		goto a
	}
	if l1 == 0 {
		goto c
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if r != 0 {
		goto d
	}
c:
	*I(p.Add(a, u(l4))) = 1
	e = g
a:
	m.G0 = c + 48
	return e
d:
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 1))) = b(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = 0
	*I(p.Add(a, v(u(c))+20)) = l2
	*I(p.Add(a, v(u(c))+16)) = 11206124
	if f < l3 {
		goto e
	}
	k = f
f:
	*I(p.Add(a, v(u(c))+24)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = l1
	s = Fn9478(m, l1)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = s
	z = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+8)) = z
	Fn60077(m, l0, c+8, c+16, l4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto g
	}
	w = *I(p.Add(a, u(l4)))
	if 0 < w {
		e = f
		goto a
	}
	d = *I(p.Add(a, v(u(c))+32))
	x = i(*B(p.Add(a, v(u(c))+36)))
	if x != 0 {
		h = 15
		goto b
	}
	if d < 0 {
		e = d
		goto a
	}
	if l3 <= d {
		goto h
	}
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2+d)), 0, 1))) = b(l)
	y = *I(p.Add(a, u(l4)))
	if y == -124 {
		h = l
		goto b
	}
	e = d
	goto a
e:
	k = l3
	goto f
g:
	return 0
b:
	*I(p.Add(a, u(l4))) = h
	e = d
	goto a
h:
	if d == l3 {
		goto i
	}
	n = 15
j:
	h = n
	goto b
i:
	n = -124
	goto j
}
func Fn60155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, o, d, e, q, r, f, s, t, g, w, x, y, z, h, A i
	var B, c, l i
	var n j
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = b
	*I(p.Add(a, v(u(l0))+44)) = l1
	*I(p.Add(a, v(u(l0))+40)) = b
	*I(p.Add(a, v(u(l0))+36)) = l2
	*I(p.Add(a, v(u(l0))+32)) = l1
	*I(p.Add(a, v(u(l0))+28)) = l1
	*I(p.Add(a, v(u(l0))+24)) = -1
	n = 0
	*J(p.Add(a, v(u(l0))+16)) = n
	*J(p.Add(a, v(u(l0))+8)) = 4294967295
	*J(p.Add(a, u(l0))) = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if b < o {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if d != 0 {
		goto c
	}
	e = Fn9055(m, 16384)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = e
	h = e
d:
	A = Fn9055(m, 65536)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = A
	l = h
e:
	*I(p.Add(a, v(u(l0))+12)) = c
	if c == 0 {
		goto f
	}
	if l != 0 {
		goto g
	}
f:
	*I(p.Add(a, u(l3))) = 7
	return l0
b:
	return l0
c:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	f = m.T0[d].(func(*base.Module, i, i) i)(m, r, 16384)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	g = *I(p.Add(a, k[30]))
	*I(p.Add(a, u(l0))) = f
	if g == t {
		h = f
		goto d
	}
	w = *I(p.Add(a, k[27]))
	x = m.T0[g].(func(*base.Module, i, i) i)(m, w, 65536)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *I(p.Add(a, u(l0)))
		c = x
		l = z
		goto e
	}
a:
	return 0
g:
	*I(p.Add(a, v(u(l0))+16)) = 16384
	*I(p.Add(a, v(u(l0))+4)) = 4096
	goto b
}
func Fn60386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, o, N, q, O, P, Q, R, S, b, e, U, r, f, s, c i
	var V, t, g, w, x, h, W, y, z, A, X, B, d, C, j, D i
	var E, F, G, l, J, K, Y, Z, aa, L, ab, ac i
	_ = Y
	if l2 <= l1 {
		goto a
	}
	n = l2 - l1
	o = n << 1
	N = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if q == N {
		goto d
	}
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	P = m.T0[q].(func(*base.Module, i, i) i)(m, O, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	b = P
e:
	if b == 0 {
		goto a
	}
	e = 0
	if l1 < e {
		c = e
		goto f
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = i(*T(p.Add(a, v(u(l0))+4)))
	if r < 0 {
		goto g
	}
	f = r >> 5
h:
	if l1 < f {
		goto i
	}
	s = f
j:
	c = s
f:
	if l2 < 0 {
		x = e
		goto k
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = i(*T(p.Add(a, v(u(l0))+4)))
	if t < 0 {
		goto l
	}
	g = t >> 5
m:
	if l2 < g {
		goto n
	}
	w = g
o:
	x = w
k:
	h = x - c
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	y = i(*H(p.Add(a, v(u(l0))+4)))
	if y&2 != 0 {
		goto p
	}
	z = W
q:
	A = 0
	X = *I(p.Add(a, v(u(l0))+8))
	B = base.I32_extend16_s(y)
	if B < A {
		goto r
	}
	d = B >> 5
s:
	if c < d {
		goto t
	}
	C = d
u:
	if c < 0 {
		goto v
	}
	j = C
w:
	D = z + j<<1
	E = b + 0
	if D == E {
		goto c
	}
	F = d - j
	if h < F {
		goto x
	}
	G = F
y:
	if h < 0 {
		goto z
	}
	l = G
A:
	if l < 1 {
		goto c
	}
	J = l << 1
	if J == 0 {
		goto c
	}
	base.MemoryCopy(m, E, D, J)
c:
	K = 0
	Y = Fn60381(m, l0, l3, K, b, K, n)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if b == 11206224 {
		goto a
	}
	aa = 0
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if L == aa {
		goto B
	}
	ab = *I(p.Add(a, k[27]))
	m.T0[L].(func(*base.Module, i, i))(m, ab, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	return
a:
	return
d:
	R = Fn9055(m, o)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		b = R
		goto e
	}
b:
	return
g:
	f = U
	goto h
i:
	s = l1
	goto j
l:
	g = V
	goto m
n:
	w = l2
	goto o
p:
	z = l0 + 6
	goto q
r:
	d = X
	goto s
t:
	C = c
	goto u
v:
	j = A
	goto w
x:
	G = h
	goto y
z:
	l = 0
	goto A
B:
	Fn9058(m, b)
	a = m.M
	goto a
}
func Fn60636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, b, f, w, k, l, g, h, x, n, y, z, A, o, B, q i
	var C, r, d, e, D, E, s, j, c i
	t = m.G0
	b = t - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if w == 0 {
		goto d
	}
	k = -1
	if f <= l2 {
		c = k
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = l2
	h = l2 << 2
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l
	x = *I(p.Add(a, v(u(l0))+12))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(x+h)), 0, 4)))
	y = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(b))+4)) = l
	*I(p.Add(a, u(b))) = n
	*I(p.Add(a, v(u(b))+8)) = n
	z = m.T0[y].(func(*base.Module, i, i) i)(m, b+4, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	if z != 0 {
		j = g
		goto b
	}
	o = g + 1
	B = *I(p.Add(a, v(u(l0))+4))
	if o < B {
		g = o
		h = h + 4
		goto e
	}
	c = k
a:
	m.G0 = b + 16
	return c
b:
	c = j
	goto a
d:
	q = -1
	if f <= l2 {
		c = q
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+12))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = C + l2<<2
	e = l2
g:
	if l3&1 == 0 {
		goto h
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if r == D {
		j = e
		goto b
	}
c:
	s = e + 1
	if f != s {
		d = d + 4
		e = s
		goto g
	}
	c = q
	goto a
f:
	return 0
h:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if E == r {
		j = e
		goto b
	}
	goto c
	goto c
}
func Fn61113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var at, au, av, G, bu, s, aw, ax, ay, az, aA, n, J, aB, t, bv i
	var aC, bw, K, bx, w, aD, aE, aF, aG, by, aH, aI, o, aJ, aK, aL i
	var aM, aN, L, bz, x, y, bA, q, bB, bC, bD, bE, bF, aO, aP, N i
	var O, aQ, aR, P, aS, aT, Q, z, A, bG, bH, bI, aU, aV, R, c i
	var S, e, aW, U, aX, V, aY, W, aZ, X, a0, a1, Y, a2, a3, Z i
	var a4, aa, a5, a6, ab, f, g, ac, a7, a8, a9, ad, bJ, C, D, bK i
	var r, bL, bM, bN, bO, bP, ba, bb, ae, af, bc, bd, ag, be, bf, ah i
	var E, F, bQ, bR, bS, bg, bh, ai, d, aj, h, bi, ak, bj, al, bk i
	var am, bl, an, bm, bn, ao, bo, bp, ap, bq, aq, br, bs, ar, k, l i
	var as, bt i
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if at == 0 {
		goto f
	}
	au = *I(p.Add(a, u(l1)))
	av = at + -1
	n = av
	J = au
	aB = au & (i(1) << (uint(av) % 32))
g:
	*I(p.Add(a, v(u(l1))+4)) = n
	if aB == 0 {
		goto h
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if u(n) < u(t) {
		goto i
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(t<<2)), 11538256, 4)))
	aC = n - t
	o = bv & i(u(J)>>(uint(aC)%32))
	aJ = aC
j:
	*I(p.Add(a, v(u(l1))+4)) = aJ
	aK = l2 + o
	if u(aK) <= u(l3) {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
	return
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(G) < u(bu) {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
	az = 0
m:
	*I(p.Add(a, u(l1))) = az
	aA = *I(p.Add(a, u(l1)))
	n = 31
	J = aA
	aB = aA & -2147483648
	goto g
l:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, v(u(l1))+8)) = G + 4
	aw = 24
	ax = 65280
	ay = 8
	az = s<<(uint(aw)%32) | s&ax<<(uint(ay)%32) | (i(u(s)>>(uint(ay)%32))&ax | i(u(s)>>(uint(aw)%32)))
	goto m
c:
	return
h:
	a8 = -1
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 4, 4)))
	bJ = *I(p.Add(a, v(u(l1))+4))
	C = l2
	D = bJ
n:
	if u(D) < u(ad) {
		goto o
	}
	bK = *I(p.Add(a, u(l1)))
	ae = D
	af = bK
p:
	bc = *I(p.Add(a, u(a9)))
	bd = ae - ad
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(bc+i(u(af)>>(uint(bd)%32))&i(j(a8<<(uint(ad)%32))^j(a8))<<1)), 0, 2))))
	be = base.I32_extend16_s(ag)
	if -1 < be {
		goto q
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(be)
	as = ae - i(u(ag)>>8)&31
r:
	bt = C + 1
	if bt != l3 {
		C = bt
		D = as
		goto n
	}
	*I(p.Add(a, v(u(l1))+4)) = as
s:
	goto c
i:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2)), 11538256, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(K) < u(bx) {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
	aG = 0
u:
	*I(p.Add(a, u(l1))) = aG
	by = *I(p.Add(a, u(l1)))
	aH = t - n
	aI = 32 - aH
	o = i(j(i(u(by)>>(uint(aI)%32))) | j(bw&J<<(uint(aH)%32)))
	aJ = aI
	goto j
t:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	*I(p.Add(a, v(u(l1))+8)) = K + 4
	aD = 24
	aE = 65280
	aF = 8
	aG = w<<(uint(aD)%32) | w&aE<<(uint(aF)%32) | (i(u(w)>>(uint(aF)%32))&aE | i(u(w)>>(uint(aD)%32)))
	goto u
k:
	aL = 0 - o
	if aK == l3 {
		goto d
	}
	aM = -1
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4)))
	bz = *I(p.Add(a, v(u(l1))+4))
	x = l2
	y = bz
v:
	if u(y) < u(L) {
		goto w
	}
	bA = *I(p.Add(a, u(l1)))
	N = y
	O = bA
x:
	aQ = *I(p.Add(a, u(aN)))
	aR = N - L
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(aQ+i(u(O)>>(uint(aR)%32))&i(j(aM<<(uint(L)%32))^j(aM))<<1)), 0, 2))))
	aS = base.I32_extend16_s(P)
	if -1 < aS {
		goto y
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(aS)
	ac = N - i(u(P)>>8)&31
z:
	a7 = x + 1
	if a7 != l3+aL {
		x = a7
		y = ac
		goto v
	}
	*I(p.Add(a, v(u(l1))+4)) = ac
d:
	if o == 0 {
		goto c
	}
	base.MemoryFill(m, l3+aL, i(32), o)
	return
w:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if !(u(q) <= u(bB+1)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
		goto d
	}
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 1))))
	bE = i(*B(p.Add(a, v(u(q))+1)))
	*I(p.Add(a, v(u(l1))+8)) = q + 3
	bF = *I(p.Add(a, u(l1)))
	aO = 24
	aP = bD | bF<<(uint(aO)%32) | bE<<8 | bC<<16
	*I(p.Add(a, u(l1))) = aP
	N = y + aO
	O = aP
	goto x
y:
	aT = aQ + P<<1
	Q = O
	z = aR
A:
	if u(z) <= 7 {
		goto B
	}
	R = Q
	c = z
C:
	S = c + -8
	e = i(u(R) >> (uint(S) % 32))
	aW = aT + i(u(e)>>6)&2
	U = i(*T(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 2))))
	if -1 < U {
		goto D
	}
	f = U
	g = c + -1
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(f)
	ac = g
	goto z
E:
	f = ab
	g = S
	goto a
B:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 1, 1))))
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 2, 1))))
	*I(p.Add(a, v(u(l1))+8)) = A + 3
	aU = 24
	aV = bH<<8 | (bI | Q<<(uint(aU)%32)) | bG<<16
	*I(p.Add(a, u(l1))) = aV
	R = aV
	c = z | aU
	goto C
D:
	aX = aW + U<<1 + i(u(e)>>5)&2
	V = i(*T(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 2))))
	if !(-1 < V) {
		f = V
		g = c + -2
		goto a
	}
	aY = aX + V<<1 + i(u(e)>>4)&2
	W = i(*T(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 2))))
	if !(-1 < W) {
		f = W
		g = c + -3
		goto a
	}
	aZ = aY + W<<1 + i(u(e)>>3)&2
	X = i(*T(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 2))))
	if !(-1 < X) {
		f = X
		g = c + -4
		goto a
	}
	a0 = 2
	a1 = aZ + X<<1 + i(u(e)>>(uint(a0)%32))&a0
	Y = i(*T(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 2))))
	if !(-1 < Y) {
		f = Y
		g = c + -5
		goto a
	}
	a2 = 1
	a3 = a1 + Y<<(uint(a2)%32) + i(u(e)>>(uint(a2)%32))&2
	Z = i(*T(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 2))))
	if !(-1 < Z) {
		f = Z
		g = c + -6
		goto a
	}
	a4 = a3 + Z<<1 + e&2
	aa = i(*T(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 2))))
	if !(-1 < aa) {
		f = aa
		g = c + -7
		goto a
	}
	a5 = 1
	a6 = a4 + aa<<(uint(a5)%32) + e<<(uint(a5)%32)&2
	ab = i(*T(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 2))))
	if ab < 0 {
		goto E
	}
	aT = a6 + ab<<1
	Q = R
	z = S
	goto A
o:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if !(u(r) <= u(bL+1)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
		goto s
	}
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 2, 1))))
	bO = i(*B(p.Add(a, v(u(r))+1)))
	*I(p.Add(a, v(u(l1))+8)) = r + 3
	bP = *I(p.Add(a, u(l1)))
	ba = 24
	bb = bN | bP<<(uint(ba)%32) | bO<<8 | bM<<16
	*I(p.Add(a, u(l1))) = bb
	ae = D + ba
	af = bb
	goto p
q:
	bf = bc + ag<<1
	ah = af
	E = bd
F:
	if u(E) <= 7 {
		goto G
	}
	ai = ah
	d = E
H:
	aj = d + -8
	h = i(u(ai) >> (uint(aj) % 32))
	bi = bf + i(u(h)>>6)&2
	ak = i(*T(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 2))))
	if -1 < ak {
		goto I
	}
	k = ak
	l = d + -1
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(k)
	as = l
	goto r
e:
	k = ar
	l = aj
	goto b
G:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 1, 1))))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 2, 1))))
	*I(p.Add(a, v(u(l1))+8)) = F + 3
	bg = 24
	bh = bR<<8 | (bS | ah<<(uint(bg)%32)) | bQ<<16
	*I(p.Add(a, u(l1))) = bh
	ai = bh
	d = E | bg
	goto H
I:
	bj = bi + ak<<1 + i(u(h)>>5)&2
	al = i(*T(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 2))))
	if !(-1 < al) {
		k = al
		l = d + -2
		goto b
	}
	bk = bj + al<<1 + i(u(h)>>4)&2
	am = i(*T(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 2))))
	if !(-1 < am) {
		k = am
		l = d + -3
		goto b
	}
	bl = bk + am<<1 + i(u(h)>>3)&2
	an = i(*T(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 2))))
	if !(-1 < an) {
		k = an
		l = d + -4
		goto b
	}
	bm = 2
	bn = bl + an<<1 + i(u(h)>>(uint(bm)%32))&bm
	ao = i(*T(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 2))))
	if !(-1 < ao) {
		k = ao
		l = d + -5
		goto b
	}
	bo = 1
	bp = bn + ao<<(uint(bo)%32) + i(u(h)>>(uint(bo)%32))&2
	ap = i(*T(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 2))))
	if !(-1 < ap) {
		k = ap
		l = d + -6
		goto b
	}
	bq = bp + ap<<1 + h&2
	aq = i(*T(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 2))))
	if !(-1 < aq) {
		k = aq
		l = d + -7
		goto b
	}
	br = 1
	bs = bq + aq<<(uint(br)%32) + h<<(uint(br)%32)&2
	ar = i(*T(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 2))))
	if ar < 0 {
		goto e
	}
	bf = bs + ar<<1
	ah = ai
	E = aj
	goto F
	goto e
}
func Fn61142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var z, c, k, A, C, d, l, n, e, D, E, o, F, G, f, q i
	var r, s, t, J, K, L, g, w, h, x, y, j i
	z = m.G0
	c = z - 1120
	m.G0 = c
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if -1 < k {
		d = 0
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 300, 4)))
	d = C
c:
	l = k << 8 & 32512
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	e = l2 + d + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1116, 4))) = e
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6, 1))))
	if D&40 != 0 {
		goto d
	}
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 14, 2))))
	o = d + E
	F = base.I32_div_u_s(n+l-d+-2, o)
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = F
	G = base.I32_div_u_s(l3-e, o)
	j = G
a:
	m.G0 = c + 1120
	return j
d:
	f = 0
	*B(p.Add(a, u(c))) = b(f)
	q = l2 + l + n
	if u(q) <= u(e) {
		x = f
		y = f
		goto b
	}
	r = 0
	s = r
	t = r
e:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	K = m.T0[J].(func(*base.Module, i, i, i, i) i)(m, l1, d, c+1116, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto f
	}
	if K != 0 {
		goto g
	}
	j = 0
	goto a
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = y
	j = x
	goto a
h:
	x = h
	y = g
	goto b
g:
	g = t + 1
	w = *I(p.Add(a, v(u(c))+1116))
	if w == l3 {
		goto i
	}
	h = s
j:
	if u(w) < u(q) {
		s = h
		t = g
		goto e
	}
	goto h
f:
	return 0
i:
	h = g
	goto j
}
func Fn61169(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var F, g, G, K, o, L, k, N, O, l, b, P, Q, R, T, V i
	var n, q, c, W, r, X i
	var s, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am j
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, t, e, f j
	var w, x, y, z, A, C, D, aA, aB, aC, aD, aE, aF, aG, aH, aI j
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY j
	var aZ, a0, d, a1, E, a2 j
	if l2 != -1 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8))) = -1
	F = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(F+496)), 0, 4))) = 120
c:
	return -1
f:
	T = *I(p.Add(a, v(u(l0))+168))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 4)))
	n = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 544, 4)))
	c = T + V - (0 + q)
	switch q + -2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	default:
		d = 0
	}
a:
	W = i(*B(p.Add(a, v(u(n))+528)))
	if W&5 != 0 {
		E = d
		goto n
	}
	a1 = j(*U(p.Add(a, v(u(n))+272)))
	E = d * a1
n:
	*I(p.Add(a, v(u(l0))+192)) = k
	*J(p.Add(a, v(u(l0))+224)) = E
	*I(p.Add(a, v(u(l0))+196)) = l
	*I(p.Add(a, v(u(l0))+188)) = k
	r = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 563, 2))) = h(r)
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, v(u(l0))+200)) = X
	a2 = *J(p.Add(a, v(u(l0))+256))
	*J(p.Add(a, v(u(l0))+264)) = a2
	return r
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	s = l2
o:
	G = Fn61133(m, l0, l1, s, 3, g, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	if G != 0 {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8))) = -1
	goto c
q:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	Q = Fn61164(m, l0, l1, g, P, k, l0+308)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	if Q != 0 {
		goto f
	}
	goto c
p:
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	k = g + o<<8&32512 + L
	if -1 < o {
		l = 0
		goto r
	}
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 300, 4)))
	l = O
r:
	b = k - l
	switch l + -1 {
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
	default:
		t = -1
	}
z:
	e = t
b:
	if e != -1 {
		s = e
		goto o
	}
	goto q
d:
	return 0
s:
	az = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	t = az << 10
	goto z
t:
	ax = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	ay = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	e = ax<<18 | ay<<10
	goto b
u:
	au = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	av = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	aw = j(*B(p.Add(a, u(b))))
	e = au<<18 | av<<10 | aw<<26
	goto b
v:
	aq = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	ar = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	as = j(*B(p.Add(a, v(u(b))+1)))
	at = j(*B(p.Add(a, u(b))))
	e = aq<<18 | ar<<10 | as<<26 | at<<34
	goto b
w:
	al = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	am = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	an = j(*B(p.Add(a, v(u(b))+2)))
	ao = j(*B(p.Add(a, v(u(b))+1)))
	ap = j(*B(p.Add(a, u(b))))
	e = al<<18 | am<<10 | an<<26 | ao<<34 | ap<<42
	goto b
x:
	af = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	ag = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 1))))
	ah = j(*B(p.Add(a, v(u(b))+3)))
	ai = j(*B(p.Add(a, v(u(b))+2)))
	aj = j(*B(p.Add(a, v(u(b))+1)))
	ak = j(*B(p.Add(a, u(b))))
	e = af<<18 | ag<<10 | ah<<26 | ai<<34 | aj<<42 | ak<<50
	goto b
y:
	Y = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 1))))
	Z = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 6, 1))))
	aa = j(*B(p.Add(a, v(u(b))+4)))
	ab = j(*B(p.Add(a, v(u(b))+3)))
	ac = j(*B(p.Add(a, v(u(b))+2)))
	ad = j(*B(p.Add(a, v(u(b))+1)))
	ae = j(*B(p.Add(a, u(b))))
	e = Y<<18 | Z<<10 | aa<<26 | ab<<34 | ac<<42 | ad<<50 | ae<<58
	goto b
g:
	aZ = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	a0 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	d = aZ<<8 | a0
	goto a
h:
	aW = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	aX = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	aY = j(*B(p.Add(a, u(c))))
	d = aW<<8 | aX | aY<<16
	goto a
i:
	aS = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	aT = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	aU = j(*B(p.Add(a, v(u(c))+1)))
	aV = j(*B(p.Add(a, u(c))))
	d = aS<<8 | aT | aU<<16 | aV<<24
	goto a
j:
	aN = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	aO = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	aP = j(*B(p.Add(a, v(u(c))+2)))
	aQ = j(*B(p.Add(a, v(u(c))+1)))
	aR = j(*B(p.Add(a, u(c))))
	d = aN<<8 | aO | aP<<16 | aQ<<24 | aR<<32
	goto a
k:
	aH = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	aI = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	aJ = j(*B(p.Add(a, v(u(c))+3)))
	aK = j(*B(p.Add(a, v(u(c))+2)))
	aL = j(*B(p.Add(a, v(u(c))+1)))
	aM = j(*B(p.Add(a, u(c))))
	d = aH<<8 | aI | aJ<<16 | aK<<24 | aL<<32 | aM<<40
	goto a
l:
	aA = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	aB = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
	aC = j(*B(p.Add(a, v(u(c))+4)))
	aD = j(*B(p.Add(a, v(u(c))+3)))
	aE = j(*B(p.Add(a, v(u(c))+2)))
	aF = j(*B(p.Add(a, v(u(c))+1)))
	aG = j(*B(p.Add(a, u(c))))
	d = aA<<8 | aB | aC<<16 | aD<<24 | aE<<32 | aF<<40 | aG<<48
	goto a
m:
	f = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	w = 56
	x = 65280
	y = 40
	z = 16711680
	A = 24
	C = 4278190080
	D = 8
	d = f<<(uint(w)%64) | f&x<<(uint(y)%64) | (f&z<<(uint(A)%64) | f&C<<(uint(D)%64)) | (j(v(f)>>(uint(D)%64))&C | j(v(f)>>(uint(A)%64))&z | (j(v(f)>>(uint(y)%64))&x | j(v(f)>>(uint(w)%64))))
	goto a
}
func Fn61595(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, d, e, b, q, r, s, t, f, g, c, w, x, y, z i
	var h, A, j, C, k, D, l, E i
	_, _, _, _, _, _, _, _ = q, r, w, x, A, C, D, E
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if n != 1 {
	} else {
		o = 1
		base.AtomicStore32_8(m, l1, i(0), o)
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		e = *I(p.Add(a, v(u(l0))+4))
		if u(d) < u(e) {
			b = d
		} else {
			b = e
		}
		if b == 0 {
		} else {
			q = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(b)))
			r = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(8), 4))), base.Ui32(b)))
			s = *I(p.Add(a, v(u(l0))+4))
			*I(p.Add(a, v(u(l0))+4)) = s - b
			t = *I(p.Add(a, v(u(l0))+8))
			*I(p.Add(a, v(u(l0))+8)) = t - b
		}
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		g = *I(p.Add(a, v(u(l0))+12))
		if u(f) < u(g) {
			c = f
		} else {
			c = g
		}
		if c == 0 {
		} else {
			w = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(12), 4))), base.Ui32(c)))
			x = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(16), 4))), base.Ui32(c)))
			y = *I(p.Add(a, v(u(l0))+12))
			*I(p.Add(a, v(u(l0))+12)) = y - c
			z = *I(p.Add(a, v(u(l0))+16))
			*I(p.Add(a, v(u(l0))+16)) = z - c
		}
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		if h == 0 {
		} else {
			A = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(20), 4))), base.Ui32(h)))
			*I(p.Add(a, v(u(l0))+20)) = 0
		}
		j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
		if j == 0 {
		} else {
			C = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(24), 4))), base.Ui32(j)))
			*I(p.Add(a, v(u(l0))+24)) = 0
		}
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		if k == 0 {
		} else {
			D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(28), 4))), base.Ui32(k)))
			*I(p.Add(a, v(u(l0))+28)) = 0
		}
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
		if l == 0 {
		} else {
			E = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(32), 4))), base.Ui32(l)))
			*I(p.Add(a, v(u(l0))+32)) = 0
		}
	}
	return
}
func Fn61614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, x, c, y, z, A, C, D, E, F, G, H, K, L, N, O i
	var P, f, Q, d, k, l, R, g, S, e, n, o, T i
	var V, W, X, Y, Z, aa, ab, q, ac, r, ad, ae, af, s, ag, t j
	var h j
	Fn61615(m, l0, l2, l3)
	a = m.M
	Fn61616(m, l0, l2, l3)
	a = m.M
	Fn61617(m, l0, l2, l3)
	a = m.M
	Fn61618(m, l0, l2, l3)
	a = m.M
	Fn61619(m, l0, l2, l3)
	a = m.M
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if w != 1 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 844, 4)))
	if x == 0 {
		goto a
	}
	c = Fn61622(m, l0)
	a = m.M
	if l2 == 0 {
		goto c
	}
	if l3 == 0 {
		goto c
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if y != 0 {
		goto h
	}
	Fn62155(m, l2)
	a = m.M
	z = 1
	*B(p.Add(a, u(l2))) = b(z)
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 572, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if C != 0 {
		goto i
	}
	Fn61784(m, l3)
	a = m.M
	D = 1
	*B(p.Add(a, u(l3))) = b(D)
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 732, 4)))
	Fn61877(m, l1, c, A, E)
	a = m.M
b:
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if l2 == 0 {
		g = f
		goto d
	}
	if f&1 == 0 {
		g = f
		goto d
	}
	Q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 1))) = b(Q)
	d = 40
j:
	k = l2 + d
	V = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8)))
	*J(p.Add(a, u(k))) = V + W
	l = d + 8
	if l != 432 {
		d = l
		goto j
	}
	R = i(*B(p.Add(a, v(u(l0))+32)))
	g = R
d:
	if l3 == 0 {
		goto e
	}
	if g&1 == 0 {
		goto e
	}
	S = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 1))) = b(S)
	e = 40
k:
	n = l3 + e
	X = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8)))
	*J(p.Add(a, u(n))) = X + Y
	o = e + 8
	if o != 432 {
		e = o
		goto k
	}
e:
	T = 0
	*B(p.Add(a, v(u(l0))+32)) = b(T)
	base.MemoryFill(m, l0+40, i(0), i(392))
	if l2 == 0 {
		goto f
	}
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 544, 8)))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 816, 8)))
	*J(p.Add(a, v(u(l2))+544)) = Z + aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 552, 8)))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 824, 8)))
	if v(q) <= v(ab) {
		goto l
	}
	*J(p.Add(a, v(u(l2))+552)) = q
l:
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 560, 8)))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 832, 8)))
	if v(r) <= v(ac) {
		goto f
	}
	*J(p.Add(a, v(u(l2))+560)) = r
f:
	if l3 == 0 {
		goto g
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 704, 8)))
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 816, 8)))
	*J(p.Add(a, v(u(l3))+704)) = ad + ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 712, 8)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 824, 8)))
	if v(s) <= v(af) {
		goto m
	}
	*J(p.Add(a, v(u(l3))+712)) = s
m:
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 720, 8)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 832, 8)))
	if v(t) <= v(ag) {
		goto g
	}
	*J(p.Add(a, v(u(l3))+720)) = t
g:
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 816, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+832)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+824)), 0, 8))) = h
	return
a:
	goto b
c:
	if l2 == 0 {
		goto n
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if F != 0 {
		goto o
	}
	Fn62155(m, l2)
	a = m.M
	G = 1
	*B(p.Add(a, u(l2))) = b(G)
o:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 572, 4)))
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18695460), 4)))))
	Fn61877(m, l1, c, H, K)
	a = m.M
	goto b
n:
	if l3 == 0 {
		goto p
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if L != 0 {
		goto q
	}
	Fn61784(m, l3)
	a = m.M
	N = 1
	*B(p.Add(a, u(l3))) = b(N)
q:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 732, 4)))
	Fn61875(m, l1, c, O)
	a = m.M
	goto b
p:
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18695460), 4)))))
	Fn61875(m, l1, c, P)
	a = m.M
	goto a
}
func Fn62202(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, q, c, e, f, g, r, h, s, t, w, x, d, y, z, A i
	var C, j, D, l, n, E, F i
	_, _ = t, E
	o = 0
	q = m.G0
	c = q - 1072
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 211242, 1))) = b(o)
	e = *I(p.Add(a, v(u(l0))+12))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4588, 4)))
	*I(p.Add(a, v(u(e))+v(k[31]))) = f + 1
	if f != 0 {
		goto b
	}
	g = 17820884
	r = i(*B(p.Add(a, base.MemoryEA(m, 17820884, 0, 1))))
	if r&15 != 0 {
		goto c
	}
	h = 0
	s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if s == h {
		goto b
	}
c:
	t = Fn9547(m, g, 0)
	a = m.M
b:
	w = i(*B(p.Add(a, v(u(l0))+v(k[32]))))
	if w != 0 {
		goto d
	}
	Fn62195(m, l0, 2, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 11545348
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = c + 16
	base.MemoryFill(m, c+16, i(0), i(1056))
	d = 0
	Fn62230(m, d, d, d, d, 1, c+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+12))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 211252, 4)))
	C = *I(p.Add(a, v(u(l0))+v(k[33])))
	if C < 0 {
		goto e
	}
	j = l0 + 211252
f:
	Fn62189(m, l0, z, j, c+16, 9359917, 0, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+12))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4588, 4)))
	*I(p.Add(a, v(u(l))+v(k[31]))) = n + -1
	if n != 1 {
		goto g
	}
	E = Fn9550(m, 17820884)
	a = m.M
g:
	F = 1
	*B(p.Add(a, v(u(l0))+v(k[34]))) = b(F)
	m.G0 = c + 1072
	return 0
a:
	return 0
e:
	j = A
	goto f
}
func Fn62433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, c, o, e, q, r, s, b, d, f i
	var g j
	k = m.G0
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = *I(p.Add(a, v(u(c))+4))
	if u(o-e) < 1832 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = e + 1832
	b = e
b:
	if b == 0 {
		goto c
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = d
	g = 0
	*J(p.Add(a, v(u(b))+24)) = g
	*I(p.Add(a, v(u(b))+12)) = d
	*J(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 532, 4))) = d
	*I(p.Add(a, v(u(b))+40)) = 827964
	*I(p.Add(a, u(b))) = 11547316
	f = 1
	*H(p.Add(a, v(u(b))+48)) = h(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1824, 4))) = d
	*I(p.Add(a, v(u(b))+540)) = 768276
	*I(p.Add(a, v(u(b))+36)) = 11547456
	*H(p.Add(a, v(u(b))+548)) = h(f)
	*I(p.Add(a, v(u(b))+536)) = 11547572
	*I(p.Add(a, v(u(b))+20)) = b + 536
	*I(p.Add(a, v(u(b))+16)) = b + 36
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = b
	return 0
a:
	q = Fn52150(m, c, 1832)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = q
		goto b
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn62624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, d, q, f, r, s, t, c, e, g i
	var k j
	l = m.G0
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if u(q-f) < 1352 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = f + 1352
	c = f
b:
	if c == 0 {
		goto c
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = e
	k = 0
	*J(p.Add(a, v(u(c))+24)) = k
	*I(p.Add(a, v(u(c))+12)) = e
	*J(p.Add(a, v(u(c))+4)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1324, 4))) = e
	*I(p.Add(a, v(u(c))+40)) = 768276
	*I(p.Add(a, u(c))) = 11550696
	g = 1
	*H(p.Add(a, v(u(c))+48)) = h(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1344, 4))) = e
	*B(p.Add(a, v(u(c))+1340)) = b(g)
	*I(p.Add(a, v(u(c))+1332)) = 831835
	*I(p.Add(a, v(u(c))+36)) = 11547572
	*I(p.Add(a, v(u(c))+1328)) = 11550536
	*I(p.Add(a, v(u(c))+20)) = c + 1328
	*I(p.Add(a, v(u(c))+16)) = c + 36
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4))) = c
	return 0
a:
	r = Fn52150(m, d, 1352)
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
func Fn62656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, d, q, f, r, s, t, c, e, g i
	var k j
	l = m.G0
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if u(q-f) < 560 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = f + 560
	c = f
b:
	if c == 0 {
		goto c
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = e
	k = 0
	*J(p.Add(a, v(u(c))+24)) = k
	*I(p.Add(a, v(u(c))+12)) = e
	*J(p.Add(a, v(u(c))+4)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 532, 4))) = e
	*I(p.Add(a, v(u(c))+40)) = 827964
	*I(p.Add(a, u(c))) = 11551088
	g = 1
	*H(p.Add(a, v(u(c))+48)) = h(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 552, 4))) = e
	*B(p.Add(a, v(u(c))+548)) = b(g)
	*I(p.Add(a, v(u(c))+540)) = 831835
	*I(p.Add(a, v(u(c))+36)) = 11547456
	*I(p.Add(a, v(u(c))+536)) = 11550536
	*I(p.Add(a, v(u(c))+20)) = c + 536
	*I(p.Add(a, v(u(c))+16)) = c + 36
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4))) = c
	return 0
a:
	r = Fn52150(m, d, 560)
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
func Fn62736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, c, o, e, q, r, s, b, d, f i
	var g j
	k = m.G0
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = *I(p.Add(a, v(u(c))+4))
	if u(o-e) < 1992 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = e + 1992
	b = e
b:
	if b == 0 {
		goto c
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = d
	g = 0
	*J(p.Add(a, v(u(b))+24)) = g
	*I(p.Add(a, v(u(b))+12)) = d
	*J(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1324, 4))) = d
	*I(p.Add(a, v(u(b))+40)) = 768276
	*I(p.Add(a, u(b))) = 11552452
	f = 1
	*H(p.Add(a, v(u(b))+48)) = h(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1984, 4))) = d
	*I(p.Add(a, v(u(b))+1332)) = 928361
	*I(p.Add(a, v(u(b))+36)) = 11547572
	*H(p.Add(a, v(u(b))+1340)) = h(f)
	*I(p.Add(a, v(u(b))+1328)) = 11552320
	*I(p.Add(a, v(u(b))+20)) = b + 1328
	*I(p.Add(a, v(u(b))+16)) = b + 36
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 4))) = b
	return 0
a:
	q = Fn52150(m, c, 1992)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = q
		goto b
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn62766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, c, o, e, q, r, s, b, d, f i
	var g j
	k = m.G0
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = *I(p.Add(a, v(u(c))+4))
	if u(o-e) < 1200 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = e + 1200
	b = e
b:
	if b == 0 {
		goto c
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = d
	g = 0
	*J(p.Add(a, v(u(b))+24)) = g
	*I(p.Add(a, v(u(b))+12)) = d
	*J(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 532, 4))) = d
	*I(p.Add(a, v(u(b))+40)) = 827964
	*I(p.Add(a, u(b))) = 11552860
	f = 1
	*H(p.Add(a, v(u(b))+48)) = h(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1192, 4))) = d
	*I(p.Add(a, v(u(b))+540)) = 928361
	*I(p.Add(a, v(u(b))+36)) = 11547456
	*H(p.Add(a, v(u(b))+548)) = h(f)
	*I(p.Add(a, v(u(b))+536)) = 11552320
	*I(p.Add(a, v(u(b))+20)) = b + 536
	*I(p.Add(a, v(u(b))+16)) = b + 36
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4))) = b
	return 0
a:
	q = Fn52150(m, c, 1200)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = q
		goto b
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn62860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, c, o, e, q, r, s, b, d, f i
	var g j
	k = m.G0
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = *I(p.Add(a, v(u(c))+4))
	if u(o-e) < 1992 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = e + 1992
	b = e
b:
	if b == 0 {
		goto c
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = d
	g = 0
	*J(p.Add(a, v(u(b))+24)) = g
	*I(p.Add(a, v(u(b))+12)) = d
	*J(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1324, 4))) = d
	*I(p.Add(a, v(u(b))+40)) = 768276
	*I(p.Add(a, u(b))) = 11554216
	f = 1
	*H(p.Add(a, v(u(b))+48)) = h(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1984, 4))) = d
	*I(p.Add(a, v(u(b))+1332)) = 928361
	*I(p.Add(a, v(u(b))+36)) = 11547572
	*H(p.Add(a, v(u(b))+1340)) = h(f)
	*I(p.Add(a, v(u(b))+1328)) = 11552320
	*I(p.Add(a, v(u(b))+20)) = b + 1328
	*I(p.Add(a, v(u(b))+16)) = b + 36
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 4))) = b
	return 0
a:
	q = Fn52150(m, c, 1992)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = q
		goto b
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn62904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, c, o, e, q, r, s, b, d, f i
	var g j
	k = m.G0
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = *I(p.Add(a, v(u(c))+4))
	if u(o-e) < 1200 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = e + 1200
	b = e
b:
	if b == 0 {
		goto c
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = d
	g = 0
	*J(p.Add(a, v(u(b))+24)) = g
	*I(p.Add(a, v(u(b))+12)) = d
	*J(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 532, 4))) = d
	*I(p.Add(a, v(u(b))+40)) = 827964
	*I(p.Add(a, u(b))) = 11554800
	f = 1
	*H(p.Add(a, v(u(b))+48)) = h(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1192, 4))) = d
	*I(p.Add(a, v(u(b))+540)) = 928361
	*I(p.Add(a, v(u(b))+36)) = 11547456
	*H(p.Add(a, v(u(b))+548)) = h(f)
	*I(p.Add(a, v(u(b))+536)) = 11552320
	*I(p.Add(a, v(u(b))+20)) = b + 536
	*I(p.Add(a, v(u(b))+16)) = b + 36
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 4))) = b
	return 0
a:
	q = Fn52150(m, c, 1200)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = q
		goto b
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn62951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, c, o, e, q, r, s, b, d, f i
	var g j
	k = m.G0
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = *I(p.Add(a, v(u(c))+4))
	if u(o-e) < 1992 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = e + 1992
	b = e
b:
	if b == 0 {
		goto c
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = d
	g = 0
	*J(p.Add(a, v(u(b))+24)) = g
	*I(p.Add(a, v(u(b))+12)) = d
	*J(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1324, 4))) = d
	*I(p.Add(a, v(u(b))+40)) = 768276
	*I(p.Add(a, u(b))) = 11555416
	f = 1
	*H(p.Add(a, v(u(b))+48)) = h(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1984, 4))) = d
	*I(p.Add(a, v(u(b))+1332)) = 928361
	*I(p.Add(a, v(u(b))+36)) = 11547572
	*H(p.Add(a, v(u(b))+1340)) = h(f)
	*I(p.Add(a, v(u(b))+1328)) = 11552320
	*I(p.Add(a, v(u(b))+20)) = b + 1328
	*I(p.Add(a, v(u(b))+16)) = b + 36
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4))) = b
	return 0
a:
	q = Fn52150(m, c, 1992)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = q
		goto b
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn62981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, c, o, e, q, r, s, b, d, f i
	var g j
	k = m.G0
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = *I(p.Add(a, v(u(c))+4))
	if u(o-e) < 1200 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = e + 1200
	b = e
b:
	if b == 0 {
		goto c
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = d
	g = 0
	*J(p.Add(a, v(u(b))+24)) = g
	*I(p.Add(a, v(u(b))+12)) = d
	*J(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 532, 4))) = d
	*I(p.Add(a, v(u(b))+40)) = 827964
	*I(p.Add(a, u(b))) = 11555816
	f = 1
	*H(p.Add(a, v(u(b))+48)) = h(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1192, 4))) = d
	*I(p.Add(a, v(u(b))+540)) = 928361
	*I(p.Add(a, v(u(b))+36)) = 11547456
	*H(p.Add(a, v(u(b))+548)) = h(f)
	*I(p.Add(a, v(u(b))+536)) = 11552320
	*I(p.Add(a, v(u(b))+20)) = b + 536
	*I(p.Add(a, v(u(b))+16)) = b + 36
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4))) = b
	return 0
a:
	q = Fn52150(m, c, 1200)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = q
		goto b
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn63090(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, E, l, n, t, F, G, f, H, o, w, q, K, L, x, b i
	var N, y, d, r, O, P, z, c, Q, A, e, R, S, T, s, V i
	var W, X i
	var g, C, h, D j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 460, 4)))
	*I(p.Add(a, v(u(l0))+456)) = k
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if u(E) <= u(k) {
		goto c
	}
	l = k
h:
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(l)>>6)&67108860, i(18574988), 4)))))
	if n == 0 {
		goto c
	}
	t = l & 255
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(72), 4)))))
	if u(F) <= u(t) {
		goto c
	}
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4)))))
	f = G + t*3904
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(464), 4)))))
	if H&3 != 2 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if w == 0 {
		goto g
	}
	q = o + 40
	g = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 504, 8)))
	K = base.B2i32(g == 0)
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 1))))
	if L != 1 {
		goto i
	}
	b = K ^ 1
e:
	N = *I(p.Add(a, v(u(q))+8))
	switch N {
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
	default:
		y = 0
	}
o:
	d = y
a:
	if d == 0 {
		goto d
	}
	if w == 1 {
		goto g
	}
	r = o + 64
	h = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 3360, 8)))
	O = base.B2i32(h == 0)
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 1))))
	if P != 1 {
		goto p
	}
	c = O ^ 1
f:
	Q = *I(p.Add(a, v(u(r))+8))
	switch Q {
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
	default:
		A = 0
	}
v:
	e = A
b:
	if e == 0 {
		goto d
	}
g:
	R = Fn63082(m, l0, f+3352)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto w
	}
	if R == 0 {
		goto x
	}
d:
	T = *I(p.Add(a, v(u(l0))+456))
	s = T + 1
	*I(p.Add(a, v(u(l0))+456)) = s
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if !(u(V) <= u(s)) {
		l = s
		goto h
	}
c:
	X = *I(p.Add(a, v(u(l0))+456))
	*I(p.Add(a, v(u(l0))+456)) = X + 1
	return 137
x:
	W = *I(p.Add(a, v(u(l0))+456))
	*I(p.Add(a, v(u(l0))+460)) = W + 1
	return 0
i:
	x = -1
	if g == 0 {
		b = x
		goto e
	}
	C = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	if v(g) < v(C) {
		b = x
		goto e
	}
	b = base.B2i32(v(C) < v(g))
	goto e
m:
	y = base.B2i32(0 < b)
	goto o
n:
	d = i(u(b) >> 31)
	goto a
l:
	d = base.B2i32(b < 1)
	goto a
k:
	d = base.B2i32(-1 < b)
	goto a
j:
	d = base.B2i32(b == 0)
	goto a
p:
	z = -1
	if h == 0 {
		c = z
		goto f
	}
	D = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
	if v(h) < v(D) {
		c = z
		goto f
	}
	c = base.B2i32(v(D) < v(h))
	goto f
t:
	A = base.B2i32(0 < c)
	goto v
u:
	e = i(u(c) >> 31)
	goto b
s:
	e = base.B2i32(c < 1)
	goto b
r:
	e = base.B2i32(-1 < c)
	goto b
q:
	e = base.B2i32(c == 0)
	goto b
w:
	return 0
}
func Fn63196(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, c, o, e, q, r, s, b, d, f i
	var g j
	k = m.G0
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = *I(p.Add(a, v(u(c))+4))
	if u(o-e) < 1992 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = e + 1992
	b = e
b:
	if b == 0 {
		goto c
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = d
	g = 0
	*J(p.Add(a, v(u(b))+24)) = g
	*I(p.Add(a, v(u(b))+12)) = d
	*J(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1324, 4))) = d
	*I(p.Add(a, v(u(b))+40)) = 768276
	*I(p.Add(a, u(b))) = 11559444
	f = 1
	*H(p.Add(a, v(u(b))+48)) = h(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1984, 4))) = d
	*I(p.Add(a, v(u(b))+1332)) = 928361
	*I(p.Add(a, v(u(b))+36)) = 11547572
	*H(p.Add(a, v(u(b))+1340)) = h(f)
	*I(p.Add(a, v(u(b))+1328)) = 11552320
	*I(p.Add(a, v(u(b))+20)) = b + 1328
	*I(p.Add(a, v(u(b))+16)) = b + 36
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 4))) = b
	return 0
a:
	q = Fn52150(m, c, 1992)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = q
		goto b
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn63228(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, c, o, e, q, r, s, b, d, f i
	var g j
	k = m.G0
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = *I(p.Add(a, v(u(c))+4))
	if u(o-e) < 1200 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = e + 1200
	b = e
b:
	if b == 0 {
		goto c
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = d
	g = 0
	*J(p.Add(a, v(u(b))+24)) = g
	*I(p.Add(a, v(u(b))+12)) = d
	*J(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 532, 4))) = d
	*I(p.Add(a, v(u(b))+40)) = 827964
	*I(p.Add(a, u(b))) = 11559860
	f = 1
	*H(p.Add(a, v(u(b))+48)) = h(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1192, 4))) = d
	*I(p.Add(a, v(u(b))+540)) = 928361
	*I(p.Add(a, v(u(b))+36)) = 11547456
	*H(p.Add(a, v(u(b))+548)) = h(f)
	*I(p.Add(a, v(u(b))+536)) = 11552320
	*I(p.Add(a, v(u(b))+20)) = b + 536
	*I(p.Add(a, v(u(b))+16)) = b + 36
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4))) = b
	return 0
a:
	q = Fn52150(m, c, 1200)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = q
		goto b
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn63526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, c, o, e, q, r, s, b, d, f i
	var g j
	k = m.G0
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = *I(p.Add(a, v(u(c))+4))
	if u(o-e) < 1992 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = e + 1992
	b = e
b:
	if b == 0 {
		goto c
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = d
	g = 0
	*J(p.Add(a, v(u(b))+24)) = g
	*I(p.Add(a, v(u(b))+12)) = d
	*J(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1324, 4))) = d
	*I(p.Add(a, v(u(b))+40)) = 768276
	*I(p.Add(a, u(b))) = 11563636
	f = 1
	*H(p.Add(a, v(u(b))+48)) = h(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1984, 4))) = d
	*I(p.Add(a, v(u(b))+1332)) = 928361
	*I(p.Add(a, v(u(b))+36)) = 11547572
	*H(p.Add(a, v(u(b))+1340)) = h(f)
	*I(p.Add(a, v(u(b))+1328)) = 11552320
	*I(p.Add(a, v(u(b))+20)) = b + 1328
	*I(p.Add(a, v(u(b))+16)) = b + 36
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 4))) = b
	return 0
a:
	q = Fn52150(m, c, 1992)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = q
		goto b
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn63554(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, c, o, e, q, r, s, b, d, f i
	var g j
	k = m.G0
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = *I(p.Add(a, v(u(c))+4))
	if u(o-e) < 1200 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = e + 1200
	b = e
b:
	if b == 0 {
		goto c
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = d
	g = 0
	*J(p.Add(a, v(u(b))+24)) = g
	*I(p.Add(a, v(u(b))+12)) = d
	*J(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 532, 4))) = d
	*I(p.Add(a, v(u(b))+40)) = 827964
	*I(p.Add(a, u(b))) = 11564044
	f = 1
	*H(p.Add(a, v(u(b))+48)) = h(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1192, 4))) = d
	*I(p.Add(a, v(u(b))+540)) = 928361
	*I(p.Add(a, v(u(b))+36)) = 11547456
	*H(p.Add(a, v(u(b))+548)) = h(f)
	*I(p.Add(a, v(u(b))+536)) = 11552320
	*I(p.Add(a, v(u(b))+20)) = b + 536
	*I(p.Add(a, v(u(b))+16)) = b + 36
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4))) = b
	return 0
a:
	q = Fn52150(m, c, 1200)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = q
		goto b
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn63759(m *base.Module, l0 int32) int32 {
	c := m.M
	var f, a, g, h, d, l, n, o i
	var e, q j
	_ = l
	f = m.G0
	a = Fn9012(m, 5872)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 8))) = e
	*I(p.Add(c, v(u(a))+4)) = 15050932
	h = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 5828, 1))) = b(h)
	*J(p.Add(c, v(u(a))+v(k[35]))) = e
	d = 0
	*I(p.Add(c, v(u(a))+v(k[36]))) = d
	*I(p.Add(c, v(u(a))+v(k[37]))) = d
	*I(p.Add(c, v(u(a))+v(k[38]))) = d
	*J(p.Add(c, v(u(a))+v(k[39]))) = e
	*I(p.Add(c, v(u(a))+v(k[40]))) = d
	*J(p.Add(c, v(u(a))+v(k[41]))) = e
	*I(p.Add(c, v(u(a))+3948)) = d
	*I(p.Add(c, v(u(a))+3428)) = d
	*I(p.Add(c, v(u(a))+2912)) = d
	*I(p.Add(c, v(u(a))+2396)) = d
	*I(p.Add(c, v(u(a))+1880)) = d
	*I(p.Add(c, v(u(a))+1364)) = d
	*I(p.Add(c, v(u(a))+840)) = d
	*I(p.Add(c, v(u(a))+580)) = d
	*J(p.Add(c, v(u(a))+476)) = e
	*I(p.Add(c, v(u(a))+216)) = d
	*I(p.Add(c, u(a))) = 11567656
	*I(p.Add(c, v(u(a))+8)) = a + 5856
	l = Fn9646(m, a+5832, 9359917)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 5864, 4))) = 0
	*J(p.Add(c, v(u(a))+v(k[42]))) = 0
	*J(p.Add(c, v(u(a))+v(k[43]))) = 8589934594
	return a
a:
	return 0
b:
	o = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, a, 5872)
	c = m.M
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	goto a
}
func Fn63896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, c, f, r, s, t, g, w, o, x, y, z, A, C, D, E i
	var F, G, K, L, N, O, P, k, Q, R, S, T, V, W, X, l i
	var Y, Z, q i
	var d, aa, ab, e, ac, ad j
	_, _, _ = y, C, F
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if n == 0 {
		goto e
	}
	c = n
	f = l3 + 4
f:
	if l4 == 0 {
		goto g
	}
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	o = r
h:
	switch o & 65535 {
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
a:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if q != 0 {
		c = q
		f = f + 4
		goto f
	}
e:
	return 0
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(u(g)>>3))), 0, 1))))
	if i(u(w)>>(uint(g&7)%32))&1 == 0 {
		goto a
	}
	o = g
	goto h
m:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 484, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	if T != 0 {
		goto n
	}
	e = 2
o:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch V + -1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	default:
	case 7:
		goto t
	}
b:
	goto a
l:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 480, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if L != 0 {
		goto u
	}
	d = 2
v:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch N + -1 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	default:
	case 7:
		goto A
	}
c:
	goto a
k:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 476, 4)))
	F = Fn10906(m, c, l0+380, E, 16044356)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	goto a
j:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 4)))
	C = Fn10906(m, c, l0+280, A, 16044356)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	goto a
i:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4)))
	y = Fn10906(m, c, l0+20, x, 16044356)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto a
	}
d:
	return 0
u:
	d = 1
	goto v
A:
	R = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = d
	goto c
z:
	Q = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = u(d)
	goto c
y:
	k = *I(p.Add(a, v(u(c))+4))
	aa = j(v(d) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))) = b(aa)
	ab = j(v(d) >> 8)
	*B(p.Add(a, v(u(k))+1)) = b(ab)
	*B(p.Add(a, u(k))) = b(d)
	goto c
x:
	P = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 2))) = h(d)
	goto c
w:
	O = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(d)
	goto c
n:
	e = 1
	goto o
t:
	Z = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = e
	goto b
s:
	Y = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = u(e)
	goto b
r:
	l = *I(p.Add(a, v(u(c))+4))
	ac = j(v(e) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))) = b(ac)
	ad = j(v(e) >> 8)
	*B(p.Add(a, v(u(l))+1)) = b(ad)
	*B(p.Add(a, u(l))) = b(e)
	goto b
q:
	X = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 2))) = h(e)
	goto b
p:
	W = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))) = b(e)
	goto b
}
func Fn64453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, d, J, j, e, K, f, g, k, l, L, n, o, c, N, O i
	var q, P, r, s, Q, t, w, R, S, x, y, z, A, C, D, E i
	var F, G i
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))))
	if h != 0 {
		goto c
	}
	d = 0
	E = d
	F = d
	G = d
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = F
	*I(p.Add(a, v(u(l0))+4)) = G
	*B(p.Add(a, u(l0))) = b(E)
	return
c:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 396, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 52, 4)))
	e = j + l2*24
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if l2 == 0 {
		c = f
		goto e
	}
	g = j + 14
	k = l2
	l = f
f:
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	n = l + L
	o = k + -1
	if o != 0 {
		g = g + 24
		k = o
		l = n
		goto f
	}
	c = n
e:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	if N != 0 {
		goto g
	}
	q = 0
h:
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 14, 2))))
	r = i(*H(p.Add(a, v(u(e))+12)))
	s = P - r
	switch s {
	case 0, 1:
		x = r
		goto a
	case 2:
		t = c
		w = 1
		goto b
	case 3:
		goto i
	default:
	}
	Fn52199(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	q = base.B2i32(O != 0)
	goto h
a:
	y = 65535
	z = x & y
	A = c + s
	C = (h + (f - A)) & y
	if u(z) < u(C) {
		goto k
	}
	D = C
l:
	E = q
	F = A
	G = D
	goto d
b:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 1))))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	x = R<<8 | S
	goto a
i:
	t = c + 1
	w = 2
	goto b
j:
	return
k:
	D = z
	goto l
}
func Fn64479(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, d, s, t, w, h, x, y, z, A, e, F, G, f, k i
	var c, H, g, l, n, o, q, B, C, K, r, L, N, O, P, Q i
	var R, S, T, D, U i
	var V, W, X j
	_ = S
	E = m.G0
	b = E - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(s) <= u(d) {
		goto b
	}
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = V
	D = d + 8
c:
	*I(p.Add(a, v(u(l0))+4)) = D
	m.G0 = b + 32
	return
d:
	Fn64474(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = *I(p.Add(a, u(l0)))
	w = d - t
	h = w>>3 + 1
	if 536870912 <= u(h) {
		goto d
	}
	x = l0 + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = x
	y = s - t
	z = y >> 2
	if u(h) < u(z) {
		goto e
	}
	A = h
f:
	if u(y) < 2147483640 {
		goto g
	}
	e = 536870911
h:
	if e != 0 {
		goto i
	}
	f = 0
j:
	*I(p.Add(a, v(u(b))+12)) = f
	k = f + w
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = W
	*I(p.Add(a, v(u(b))+24)) = f + e<<3
	*I(p.Add(a, v(u(b))+16)) = k
	*I(p.Add(a, v(u(b))+20)) = k + 8
	c = b + 12
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	g = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = H + (g - l)
	if g == l {
		r = g
		goto k
	}
	o = g
	q = n
l:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = X
	B = 8
	C = o + B
	if C != l {
		o = C
		q = q + B
		goto l
	}
	K = *I(p.Add(a, u(l0)))
	r = K
k:
	*I(p.Add(a, v(u(c))+4)) = n
	*I(p.Add(a, v(u(l0))+4)) = r
	*I(p.Add(a, u(l0))) = n
	*I(p.Add(a, v(u(c))+4)) = r
	L = *I(p.Add(a, v(u(l0))+4))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = N
	*I(p.Add(a, v(u(c))+8)) = L
	O = *I(p.Add(a, v(u(l0))+8))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = P
	*I(p.Add(a, v(u(c))+12)) = O
	Q = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(c))) = Q
	R = *I(p.Add(a, v(u(l0))+4))
	S = Fn64477(m, b+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	D = R
	goto c
i:
	F = Fn64475(m, x, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = F
	goto j
e:
	A = z
	goto f
g:
	e = A
	goto h
a:
	return
}
func Fn64519(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, j, o, q, r, s, t, b, w, x, y, z, A, B, C i
	var f, g, D, k, E, l, F, G, c, h, n, H i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if e != 0 {
		goto d
	}
	j = Fn64461(m, 1048576)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if j != 1 {
		goto e
	}
	q = Fn64462(m, 1048576)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = q
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 16
	*J(p.Add(a, v(u(b))+4)) = 1048576
	*I(p.Add(a, u(b))) = j
	w = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = b
	x = *I(p.Add(a, v(u(l0))+8))
	f = x
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	k = D + 16
	E = *I(p.Add(a, u(g)))
	if u(k) <= u(E) {
		goto g
	}
	l = Fn9036(m, 4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 135
	Fn9040(m, l, 11578000, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = *I(p.Add(a, u(l0)))
	B = Fn64464(m, A, 16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = B
	goto c
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	z = *I(p.Add(a, v(u(e))+4))
	if u(y+20) <= u(z) {
		f = d
		goto c
	}
	goto b
e:
	s = Fn64463(m, 1048576)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		b = s
		goto f
	}
a:
	return 0
g:
	*I(p.Add(a, v(u(g))+4)) = k
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	n = c + h
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = h
	*I(p.Add(a, v(u(c))+12)) = h + 20
	H = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = H + 1
	return n + 4
}
func Fn64679(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, aI, l, E, R, b, T, U, F, q, c, G, H, V, aJ, W i
	var X, Y, J, Z, aa, ab, ac, ad, ae, af, aK, ag, ah, aL, ai, aj i
	var ak, K, al, am, an, ao, ap, aq, aM, aN, aO, aP, r, f, g, ar i
	var aQ, s, as, at, t, aR, w, au, av, x, aS, y, aw, ax, ay, z i
	var aT, az, k, d, e, aU, A, L, aV, aA, aB, aC, N, O, C, n i
	var o, D, aD, aW, aE, aF, h, aX, aY, aZ, aG, a0, a1, a2, a3, a4 i
	var aH, a5, a6, a7, P i
	var a8 j
	Q = 0
	aI = m.G0
	l = aI - 32
	m.G0 = l
	if l1 < 1 {
		P = Q
		goto g
	}
	E = l0
	R = l1
k:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if b == 0 {
		goto e
	}
	T = 1089459
	U = i(*S(p.Add(a, base.MemoryEA(m, 1089459, 0, 1))))
	F = U & 255
	if F != 0 {
		goto l
	}
	f = b
b:
	if f == 0 {
		goto e
	}
	g = f - b
	ar = 0
	if b&3 == ar {
		goto h
	}
	if g == 0 {
		goto h
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if aQ != 46 {
		goto m
	}
	n = b
	o = g
c:
	D = n
	aD = o
n:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if aW != 46 {
		goto o
	}
	aF = D
p:
	if aF == 0 {
		goto e
	}
	h = Fn9782(m, l+20, b, g)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto i
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = b
	if aZ < 0 {
		goto q
	}
	aG = h
r:
	*I(p.Add(a, u(l))) = aG
	Fn52178(m, 3528, 0, l)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto s
	}
	a5 = i(*S(p.Add(a, v(u(h))+11)))
	if -1 < a5 {
		goto t
	}
	a6 = *I(p.Add(a, u(h)))
	a7 = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, a6, a7&2147483647)
	a = m.M
t:
	P = 1
g:
	m.G0 = l + 32
	return P
e:
	aH = R + -1
	if aH != 0 {
		E = E + 4
		R = aH
		goto k
	}
	P = Q
	goto g
l:
	q = 0
	c = Fn9469(m, b, U)
	a = m.M
	if c == q {
		r = q
		goto d
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, 1089459, 1, 1))))
	if G != 0 {
		goto u
	}
	f = c
	goto b
d:
	f = r
	goto b
u:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if H == 0 {
		r = q
		goto d
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, 1089459, 2, 1))))
	if V != 0 {
		goto v
	}
	aJ = i(*B(p.Add(a, u(c))))
	W = 8
	X = aJ<<(uint(W)%32) | H
	Y = F<<(uint(W)%32) | G
	if X != Y {
		goto w
	}
	f = c
	goto b
v:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	if af == 0 {
		r = q
		goto d
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, 1089459, 3, 1))))
	if aK != 0 {
		goto x
	}
	ag = 8
	ah = 16
	aL = i(*B(p.Add(a, u(c))))
	ai = 24
	aj = af<<(uint(ag)%32) | H<<(uint(ah)%32) | aL<<(uint(ai)%32)
	ak = G<<(uint(ah)%32) | F<<(uint(ai)%32) | V<<(uint(ag)%32)
	if aj != ak {
		goto y
	}
	f = c
	goto b
w:
	J = c
	Z = X
z:
	aa = J + 1
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(J+2)), 0, 1))))
	ac = ab & 255
	if ac == 0 {
		goto A
	}
	ad = Z<<8&65280 | ac
	if ad != Y {
		J = aa
		Z = ad
		goto z
	}
A:
	if ab&255 != 0 {
		goto B
	}
	ae = 0
C:
	f = ae
	goto b
B:
	ae = aa
	goto C
x:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	if aM == 0 {
		r = q
		goto d
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, 1089459, 4, 1))))
	if aN != 0 {
		goto D
	}
	aO = Fn9490(m, c, T)
	a = m.M
	f = aO
	goto b
y:
	K = c
	al = aj
E:
	am = K + 1
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(K+3)), 0, 1))))
	ao = an & 255
	if ao == 0 {
		goto F
	}
	ap = (al | ao) << 8
	if ap != ak {
		K = am
		al = ap
		goto E
	}
F:
	if an&255 != 0 {
		goto G
	}
	aq = 0
H:
	f = aq
	goto b
G:
	aq = am
	goto H
D:
	aP = Fn9491(m, c, T)
	a = m.M
	r = aP
	goto d
f:
	aF = 0
	goto p
a:
	if k == 0 {
		goto f
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if aU == 46 {
		O = d
		C = e
		goto j
	}
	if u(e) < 4 {
		O = d
		C = e
		goto j
	}
	A = d
	L = e
I:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aA = aV ^ 774778414
	aB = -2139062144
	if (16843008-aA|aA)&aB != aB {
		n = A
		o = L
		goto c
	}
	aC = A + 4
	N = L + -4
	if 3 < u(N) {
		A = aC
		L = N
		goto I
	}
	O = aC
	C = N
j:
	if C == 0 {
		goto f
	}
	n = O
	o = C
	goto c
h:
	k = base.B2i32(g != ar)
	d = b
	e = g
	goto a
m:
	s = g + -1
	as = 0
	at = base.B2i32(s != as)
	t = b + 1
	if t&3 == as {
		k = at
		d = t
		e = s
		goto a
	}
	if s == 0 {
		k = at
		d = t
		e = s
		goto a
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if aR == 46 {
		n = t
		o = s
		goto c
	}
	w = g + -2
	au = 0
	av = base.B2i32(w != au)
	x = b + 2
	if x&3 == au {
		k = av
		d = x
		e = w
		goto a
	}
	if w == 0 {
		k = av
		d = x
		e = w
		goto a
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if aS == 46 {
		n = x
		o = w
		goto c
	}
	y = g + -3
	aw = 0
	ax = base.B2i32(y != aw)
	ay = 3
	z = b + ay
	if z&ay == aw {
		k = ax
		d = z
		e = y
		goto a
	}
	if y == 0 {
		k = ax
		d = z
		e = y
		goto a
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if aT == 46 {
		n = z
		o = y
		goto c
	}
	az = g + -4
	k = base.B2i32(az != 0)
	d = b + 4
	e = az
	goto a
o:
	aE = aD + -1
	if aE != 0 {
		D = D + 1
		aD = aE
		goto n
	}
	goto f
i:
	return 0
q:
	aG = aY
	goto r
s:
	a1 = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = l
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < a2 {
		goto J
	}
	a3 = *I(p.Add(a, u(h)))
	a4 = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, a3, a4&2147483647)
	a = m.M
J:
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	goto i
}
func Fn64700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, c, o, q, e, h, r, f, k, s, g, l, t, w, x i
	var y, z, A, B, C i
	var d, D j
	_, _, _ = w, z, B
	n = m.G0
	b = n - 32
	m.G0 = b
	if 1804 < l1 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
	d = 13141
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l3
	c = Fn9626(m, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = 0
	h = Fn64572(m, q, 1, e, e)
	a = m.M
	if h == e {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = 1
f:
	r = *I(p.Add(a, u(c)))
	f = 0
	k = Fn64572(m, r, 65536, f, f)
	a = m.M
	if k == f {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = 1
g:
	s = *I(p.Add(a, u(c)))
	g = 0
	l = Fn64572(m, s, 2, g, g)
	a = m.M
	if l == g {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = d
h:
	t = *I(p.Add(a, v(u(b))+28))
	w = Fn15898(m, c, l2, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto i
	}
	B = Fn9629(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	return
j:
	d = 13143
	goto b
e:
	if l1 != 1728 {
		goto c
	}
	d = 13139
	goto b
d:
	if l1 == 1805 {
		goto j
	}
	if l1 != 3009 {
		goto c
	}
	d = 13142
	goto b
a:
	return
i:
	y = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn9629(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
}
func Fn65091(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, k, l, n, o, q, r, s, t, b i
	var w, x, y, z, A j
	c = Fn9471(m, 403870, l1)
	a = m.M
	if c != 0 {
		goto b
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = w
a:
	b = 0
c:
	return b
b:
	d = Fn9471(m, 404334, l1)
	a = m.M
	if d == 0 {
		x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = x
		goto a
	}
	e = Fn9471(m, 404760, l1)
	a = m.M
	if e == 0 {
		y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = y
		goto a
	}
	f = Fn9471(m, 425224, l1)
	a = m.M
	if f == 0 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
		z = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = z
		goto a
	}
	k = Fn9471(m, 30756, l1)
	a = m.M
	if k == 0 {
		A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = A
		goto a
	}
	l = Fn9471(m, 389333, l1)
	a = m.M
	if l != 0 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch n + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		b = 1
		goto c
	}
d:
	r = Fn9471(m, 72113, l1)
	a = m.M
	if r == 0 {
		goto g
	}
	return 1
f:
	q = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(q)
	goto a
e:
	o = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(o)
	goto a
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1340, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = t
	goto a
}
func Fn65340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, x, r, b, c, y, z, A, e, C, g, h, j, k, D, E i
	var F, G, H, J, K, L, N, O, P, s, l, d, t, Q, w, n i
	var o, R, f i
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if q == 0 {
		w = l2
		goto c
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if x == 0 {
		n = l2
		o = q
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	b = l1
	c = l2
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	e = m.T0[A].(func(*base.Module, i, i, i) i)(m, l0, b, b+y)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	if e == 0 {
		goto f
	}
	g = b
	h = c
	j = e
g:
	if j != 0 {
		goto h
	}
	l = b + e
	d = c + e
i:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if t == 0 {
		w = d
		goto c
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if Q == 0 {
		n = d
		o = t
		goto b
	}
	b = l
	c = d
	goto e
a:
	return f
b:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	f = base.B2i32(R != o)
	goto a
c:
	n = w
	o = 0
	goto b
f:
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	G = *I(p.Add(a, v(u(l0))+108))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	J = m.T0[H].(func(*base.Module, i, i) i)(m, l0, F)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	if J != 1 {
		f = 1
		goto a
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+L)), 0, 1))))
	O = i(*B(p.Add(a, u(c))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+O)), 0, 1))))
	if N != P {
		f = 1
		goto a
	}
	s = 1
	l = b + s
	d = c + s
	goto i
d:
	return 0
h:
	k = 1
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if E == D {
		g = g + k
		h = h + k
		j = j + -1
		goto g
	}
	f = k
	goto a
}
func Fn65645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, O, s, b, t, w, x, y, z, A, B, d, P, e, f, g i
	var h, Q, C, k, l, n, R, D, E, F, c, o, S, G, H, T i
	var q, J, K, U, V, L, N, W i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	s = i(u(l1) >> 5)
	b = O + s
	t = *I(p.Add(a, v(u(l0))+8))
	if b < t {
		B = r
		goto a
	}
	w = r
	x = t
b:
	y = 1
	z = w + y
	A = x << (uint(y) % 32)
	if A <= b {
		w = z
		x = A
		goto b
	}
	B = z
a:
	d = Fn65647(m, B, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if u(l1) < 32 {
		g = e
		goto d
	}
	f = s << 2
	if f == 0 {
		goto e
	}
	base.MemoryFill(m, e, i(0), f)
e:
	g = e + f
d:
	h = *I(p.Add(a, u(l0)))
	Q = *I(p.Add(a, v(u(l0))+16))
	C = h + Q<<2
	k = l1 & 31
	if k != 0 {
		goto f
	}
	l = h
	n = g
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = R
	D = 4
	E = l + D
	if u(E) < u(C) {
		l = E
		n = n + D
		goto g
	}
	K = b
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = K
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(l0) < u(U) {
		goto i
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if u(l0) < u(V) {
		goto j
	}
i:
	Fn9058(m, l0)
	a = m.M
k:
	return d
c:
	return 0
f:
	F = 0
	c = h
	o = g
l:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = i(j(S<<(uint(k)%32)) | j(F))
	G = 4
	H = o + G
	T = *I(p.Add(a, u(c)))
	q = i(u(T) >> (uint(32-k) % 32))
	J = c + G
	if u(J) < u(C) {
		F = q
		c = J
		o = H
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = q
	K = b + base.B2i32(q != 0)
	goto h
j:
	L = *I(p.Add(a, v(u(l0))+4))
	if 15 < L {
		goto m
	}
	N = l2 + L<<2 + 12
	W = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, u(l0))) = W
	*I(p.Add(a, u(N))) = l0
m:
	goto k
}
func Fn65733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, q, r, f, g, s, c, t, w, x, y, z, h, A, C i
	var D, E, F, G, H, e, k, J, K, l, n i
	var L j
	o = m.G0
	d = o - 16
	m.G0 = d
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < q {
		goto b
	}
	r = *I(p.Add(a, u(l0)))
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(f)
	*I(p.Add(a, v(u(l0))+4)) = f
c:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if s != 0 {
		goto d
	}
	n = 0
e:
	m.G0 = d + 16
	return n
b:
	g = 0
	*B(p.Add(a, v(u(l0))+11)) = b(g)
	*B(p.Add(a, u(l0))) = b(g)
	goto c
d:
	c = Fn9646(m, d+4, 9359917)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	w = Fn52619(m, l1, l2, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if z < 0 {
		goto g
	}
	h = c
h:
	A = Fn65734(m, l0, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(c))+4))
	e = i(*S(p.Add(a, v(u(c))+11)))
	if e < 0 {
		goto i
	}
	k = e
j:
	if -1 < e {
		goto k
	}
	J = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, J, K&2147483647)
	a = m.M
k:
	if A == k {
		goto l
	}
	l = 0
m:
	n = l
	goto e
a:
	D = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < E {
		goto n
	}
	F = *I(p.Add(a, u(c)))
	G = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
f:
	return 0
g:
	h = y
	goto h
i:
	k = H
	goto j
l:
	l = w
	goto m
}
func Fn65773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, ac, r, c, ad, n, o, L, C, N, O, D, P, Q, ae, R i
	var af, ag, ah, s, S, ai, e, d, aj, E, g, F, t, ak, al, T i
	var w, am, k, V, G, x i
	var q, K, W, X, Y, Z, y, z, f, A, an, aa, ao, ab, ap j
	_ = af
	l = Fn65759(m, l0, l1, l2, l3, l4, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto g
	}
	if !(u(l) <= 4294967176) {
		return l
	}
	r = l2 - l
	c = l1 + l
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch ad {
	case 0:
		x = -60
		goto a
	case 1:
		goto h
	default:
		F = r
		t = c
	case 3:
		T = r
		w = c
		goto i
	}
j:
	if u(F) < 3 {
		goto e
	}
	ak = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 2, 1))) = b(ak)
	al = 1
	*H(p.Add(a, u(t))) = h(al)
	T = F + -3
	w = t + 3
i:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	if am == 0 {
		V = w
		goto k
	}
	if u(T) < 4 {
		goto e
	}
	k = l0 + 632
	K = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	if v(K) < 32 {
		goto l
	}
	W = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	X = *J(p.Add(a, v(u(k))+8))
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8)))
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 8)))
	y = -4417276706812531889
	z = 31
	f = -7046029288634856825
	A = -8796714831421723037
	aa = ((((base.I64_rotl(W, j(7))+base.I64_rotl(X, j(1))+base.I64_rotl(Y, j(12))+base.I64_rotl(Z, j(18))^base.I64_rotl(X*y, z)*f)*f+A^base.I64_rotl(W*y, z)*f)*f+A^base.I64_rotl(Y*y, z)*f)*f+A^base.I64_rotl(Z*y, z)*f)*f + A
m:
	ao = Fn65813(m, aa+K, l0+672, base.I32_wrap_i64(K))
	a = m.M
	*U(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = u(ao)
	V = w + 4
k:
	*I(p.Add(a, u(l0))) = 0
	G = V - c
	if 4294967176 < u(G) {
		x = G
		goto a
	}
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 608, 8)))
	if ab == 0 {
		goto f
	}
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 616, 8)))
	if ab == ap+1 {
		goto f
	}
	return -72
g:
	return 0
e:
	return -70
a:
	return x
h:
	n = l0 + 192
	q = 0
	o = 0
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	if L == o {
		C = o
		goto n
	}
	C = 0
n:
	if u(r) < 18 {
		E = -70
		goto b
	}
	N = 0
	O = *I(p.Add(a, v(u(n))+4))
	D = base.B2i32(L != N) & base.B2i32(v(q) <= v(base.I64_extend_i32_u(i(1)<<(uint(O)%32))))
	if D != 0 {
		goto o
	}
	P = N
p:
	Q = 0
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 36, 4)))
	if Q < ae {
		goto q
	}
	R = Q
r:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	ag = C<<6 | (P | (R + 0))
	ah = *I(p.Add(a, u(n)))
	if ah != 0 {
		s = 0
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = -47205080
	s = 4
s:
	*B(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 1))) = b(ag)
	S = s | 1
	if D != 0 {
		e = S
		goto t
	}
	ai = O<<3 + -80
	*B(p.Add(a, base.MemoryEA(m, v(u(c+S)), 0, 1))) = b(ai)
	e = s | 2
t:
	switch i(-1) {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
		d = e
	}
c:
	switch C + -1 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
	if D == 0 {
		E = d
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 1))) = b(q)
	g = d + 1
d:
	if 4294967176 < u(g) {
		x = g
		goto a
	}
	*I(p.Add(a, u(l0))) = 2
	F = r - g
	t = c + g
	goto j
b:
	g = E
	goto d
o:
	P = 32
	goto p
q:
	R = 4
	goto r
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 4))) = o
	d = e + 4
	goto c
v:
	*H(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 2))) = h(o)
	d = e + 2
	goto c
u:
	*B(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 1))) = b(o)
	d = e + 1
	goto c
z:
	*J(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 8))) = q
	E = d + 8
	goto b
y:
	*U(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 4))) = u(q)
	g = d + 4
	goto d
x:
	aj = base.I32_wrap_i64(q) + -256
	*H(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 2))) = h(aj)
	g = d + 2
	goto d
l:
	an = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8)))
	aa = an + 2870177450012600261
	goto m
f:
	x = G + l
	goto a
}
func Fn66038(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, C, D, E, k, F, b, c, G, al, H, am, K, l, L, n i
	var an, N, ao, O, o, P, q, ap, Q, aq, R, r, T, s, ar, V i
	var as, W, t, X, w, x, d, Y, Z, at, aa, ab, e, ac, ad, f i
	var y, au, ae, av, af, z, ag, A, g, ah, ai, aw, aj, ak, B i
	var ax, ay, az j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if h != 0 {
		C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		if C != 0 {
			D = C + 4
		} else {
			D = 0
		}
		E = h
		k = D
		F = h << 2
		for {
			b = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
			if c&63 != 0 {
				G = 0
				if c&1 == G {
					n = G
				} else {
					al = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
					H = al & -4
					am = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
					K = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 11, 1))))
					if K < 0 {
						l = am
					} else {
						l = K
					}
					L = 1
					n = l + i(u((base.I32_clz(l|L)^31)*9+73)>>6) + L
				}
				if c&2 == 0 {
					q = n
				} else {
					an = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
					N = an & -4
					ao = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
					O = i(*S(p.Add(a, base.MemoryEA(m, v(u(N)), 11, 1))))
					if O < 0 {
						o = ao
					} else {
						o = O
					}
					P = 1
					q = n + o + i(u((base.I32_clz(o|P)^31)*9+73)>>6) + P
				}
				if c&4 == 0 {
					s = q
				} else {
					ap = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
					Q = ap & -4
					aq = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
					R = i(*S(p.Add(a, base.MemoryEA(m, v(u(Q)), 11, 1))))
					if R < 0 {
						r = aq
					} else {
						r = R
					}
					T = 1
					s = q + r + i(u((base.I32_clz(r|T)^31)*9+73)>>6) + T
				}
				if c&8 == 0 {
					w = s
				} else {
					ar = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
					V = ar & -4
					as = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
					W = i(*S(p.Add(a, base.MemoryEA(m, v(u(V)), 11, 1))))
					if W < 0 {
						t = as
					} else {
						t = W
					}
					X = 1
					w = s + t + i(u((base.I32_clz(t|X)^31)*9+73)>>6) + X
				}
				if c&16 == 0 {
					x = w
				} else {
					ax = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
					x = i(u((base.I32_wrap_i64(base.I64_clz(ax|1))^63)*9+137)>>6) + w
				}
				if c&32 == 0 {
					d = x
				} else {
					ay = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
					d = i(u((base.I32_wrap_i64(base.I64_clz(ay|1))^63)*9+137)>>6) + x
				}
			} else {
				d = 0
			}
			Y = *I(p.Add(a, v(u(b))+4))
			if Y&1 == 0 {
				e = d
			} else {
				Z = Y & -2
				at = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
				aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(Z)), 15, 1))))
				if aa < 0 {
					ab = at
				} else {
					ab = aa
				}
				e = ab + d
			}
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4))), u(e))
			ac = e + E + i(u((base.I32_clz(e|1)^31)*9+73)>>6)
			ad = F + -4
			if ad != 0 {
				E = ac
				k = k + 4
				F = ad
				continue
			}
			break
			break
		}
		f = ac
	} else {
		f = 0
	}
	y = *I(p.Add(a, v(u(l0))+8))
	if y&3 == 0 {
		g = f
	} else {
		if y&1 == 0 {
			A = f
		} else {
			au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
			ae = au & -4
			av = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
			af = i(*S(p.Add(a, base.MemoryEA(m, v(u(ae)), 11, 1))))
			if af < 0 {
				z = av
			} else {
				z = af
			}
			ag = 1
			A = f + z + i(u((base.I32_clz(z|ag)^31)*9+73)>>6) + ag
		}
		if y&2 == 0 {
			g = A
		} else {
			az = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
			g = i(u((base.I32_wrap_i64(base.I64_clz(az|1))^63)*9+137)>>6) + A
		}
	}
	ah = *I(p.Add(a, v(u(l0))+4))
	if ah&1 == 0 {
		B = g
	} else {
		ai = ah & -2
		aw = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
		aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(ai)), 15, 1))))
		if aj < 0 {
			ak = aw
		} else {
			ak = aj
		}
		B = ak + g
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4))), u(B))
	return B
}
func Fn66062(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, A, B, C, k, D, b, c, E, aj, F, ak, G, l, H, n i
	var al, K, am, L, o, N, q, an, O, ao, P, r, Q, s, ap, R i
	var aq, T, t, V, d, W, X, ar, Y, Z, e, aa, ab, f, w, as i
	var ac, at, ad, x, ae, y, g, af, ag, au, ah, ai, z i
	var av j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if h != 0 {
		A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		if A != 0 {
			B = A + 4
		} else {
			B = 0
		}
		C = h
		k = B
		D = h << 2
		for {
			b = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
			if c&15 != 0 {
				E = 0
				if c&1 == E {
					n = E
				} else {
					aj = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
					F = aj & -4
					ak = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
					G = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
					if G < 0 {
						l = ak
					} else {
						l = G
					}
					H = 1
					n = l + i(u((base.I32_clz(l|H)^31)*9+73)>>6) + H
				}
				if c&2 == 0 {
					q = n
				} else {
					al = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
					K = al & -4
					am = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
					L = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 11, 1))))
					if L < 0 {
						o = am
					} else {
						o = L
					}
					N = 1
					q = n + o + i(u((base.I32_clz(o|N)^31)*9+73)>>6) + N
				}
				if c&4 == 0 {
					s = q
				} else {
					an = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
					O = an & -4
					ao = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
					P = i(*S(p.Add(a, base.MemoryEA(m, v(u(O)), 11, 1))))
					if P < 0 {
						r = ao
					} else {
						r = P
					}
					Q = 1
					s = q + r + i(u((base.I32_clz(r|Q)^31)*9+73)>>6) + Q
				}
				if c&8 == 0 {
					d = s
				} else {
					ap = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
					R = ap & -4
					aq = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
					T = i(*S(p.Add(a, base.MemoryEA(m, v(u(R)), 11, 1))))
					if T < 0 {
						t = aq
					} else {
						t = T
					}
					V = 1
					d = s + t + i(u((base.I32_clz(t|V)^31)*9+73)>>6) + V
				}
			} else {
				d = 0
			}
			W = *I(p.Add(a, v(u(b))+4))
			if W&1 == 0 {
				e = d
			} else {
				X = W & -2
				ar = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
				Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(X)), 15, 1))))
				if Y < 0 {
					Z = ar
				} else {
					Z = Y
				}
				e = Z + d
			}
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4))), u(e))
			aa = e + C + i(u((base.I32_clz(e|1)^31)*9+73)>>6)
			ab = D + -4
			if ab != 0 {
				C = aa
				k = k + 4
				D = ab
				continue
			}
			break
			break
		}
		f = aa
	} else {
		f = 0
	}
	w = *I(p.Add(a, v(u(l0))+8))
	if w&3 == 0 {
		g = f
	} else {
		if w&1 == 0 {
			y = f
		} else {
			as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
			ac = as & -4
			at = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
			ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(ac)), 11, 1))))
			if ad < 0 {
				x = at
			} else {
				x = ad
			}
			ae = 1
			y = f + x + i(u((base.I32_clz(x|ae)^31)*9+73)>>6) + ae
		}
		if w&2 == 0 {
			g = y
		} else {
			av = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
			g = i(u((base.I32_wrap_i64(base.I64_clz(av|1))^63)*9+137)>>6) + y
		}
	}
	af = *I(p.Add(a, v(u(l0))+4))
	if af&1 == 0 {
		z = g
	} else {
		ag = af & -2
		au = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
		ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(ag)), 15, 1))))
		if ah < 0 {
			ai = au
		} else {
			ai = ah
		}
		z = ai + g
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4))), u(z))
	return z
}
func Fn66084(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, x, y, z, k, A, b, c, B, aa, C, ab, D, l, E, n i
	var ac, F, ad, G, o, H, q, ae, d, K, L, af, N, O, e, P i
	var Q, f, r, ag, R, ah, T, s, V, t, g, W, X, ai, Y, Z i
	var w i
	var aj j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if h != 0 {
		x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		if x != 0 {
			y = x + 4
		} else {
			y = 0
		}
		z = h
		k = y
		A = h << 2
		for {
			b = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
			if c&7 != 0 {
				B = 0
				if c&1 == B {
					n = B
				} else {
					aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
					C = aa & -4
					ab = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
					D = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
					if D < 0 {
						l = ab
					} else {
						l = D
					}
					E = 1
					n = l + i(u((base.I32_clz(l|E)^31)*9+73)>>6) + E
				}
				if c&2 == 0 {
					q = n
				} else {
					ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
					F = ac & -4
					ad = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
					G = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
					if G < 0 {
						o = ad
					} else {
						o = G
					}
					H = 1
					q = n + o + i(u((base.I32_clz(o|H)^31)*9+73)>>6) + H
				}
				if c&4 == 0 {
					d = q
				} else {
					ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
					d = i(u((base.I32_clz(ae|1)^31)*9+137)>>6) + q
				}
			} else {
				d = 0
			}
			K = *I(p.Add(a, v(u(b))+4))
			if K&1 == 0 {
				e = d
			} else {
				L = K & -2
				af = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
				N = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 15, 1))))
				if N < 0 {
					O = af
				} else {
					O = N
				}
				e = O + d
			}
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4))), u(e))
			P = e + z + i(u((base.I32_clz(e|1)^31)*9+73)>>6)
			Q = A + -4
			if Q != 0 {
				z = P
				k = k + 4
				A = Q
				continue
			}
			break
			break
		}
		f = P
	} else {
		f = 0
	}
	r = *I(p.Add(a, v(u(l0))+8))
	if r&3 == 0 {
		g = f
	} else {
		if r&1 == 0 {
			t = f
		} else {
			ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
			R = ag & -4
			ah = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
			T = i(*S(p.Add(a, base.MemoryEA(m, v(u(R)), 11, 1))))
			if T < 0 {
				s = ah
			} else {
				s = T
			}
			V = 1
			t = f + s + i(u((base.I32_clz(s|V)^31)*9+73)>>6) + V
		}
		if r&2 == 0 {
			g = t
		} else {
			aj = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
			g = i(u((base.I32_wrap_i64(base.I64_clz(aj|1))^63)*9+137)>>6) + t
		}
	}
	W = *I(p.Add(a, v(u(l0))+4))
	if W&1 == 0 {
		w = g
	} else {
		X = W & -2
		ai = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
		Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(X)), 15, 1))))
		if Y < 0 {
			Z = ai
		} else {
			Z = Y
		}
		w = Z + g
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4))), u(w))
	return w
}
func Fn66360(m *base.Module) {
	a := m.M
	var e, t, c, w, d, x, y, h, k, f, l, z, A, C, n, D i
	var E, o, q, g, r, F, G, H, J, K, L, N, s, O, P, Q i
	var R j
	e = m.G0
	t = m.G1
	c = Fn66355(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = t + 640
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if x != 1 {
		goto c
	}
	Fn66456(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if h == k {
		goto b
	}
	f = h
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	m.T0[A].(func(*base.Module, i))(m, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = f + 4
	if n != k {
		f = n
		goto d
	}
b:
	return
a:
	return
c:
	Fn66455(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 1
	*B(p.Add(a, u(d))) = b(E)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if o == q {
		goto e
	}
	g = o
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	m.T0[G].(func(*base.Module, i))(m, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	s = g + 4
	if s != q {
		g = s
		goto f
	}
e:
	O = 0
	*B(p.Add(a, u(d))) = b(O)
	Fn66459(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto h
	}
	goto b
g:
	J = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(K)
	Fn66459(m, c)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		{
			m.ExcTag = u(J)
			m.ExcVals[0] = v(R)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
