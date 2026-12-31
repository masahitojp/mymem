package p260

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p259"
	"sync/atomic"
	p "unsafe"
)

func Fn168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, q, g, r, b, s, c, h, k, l, t, w, x, y, z, A i
	var B, C, d, e i
	var n, D, E, o j
	_ = s
	f = 0
	if u(l3) < 4 {
		e = f
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1992, 4)))
	if l1 != 0 {
		goto e
	}
	g = 32
f:
	if q&g == 0 {
		goto g
	}
	r = m.G0
	b = r - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	n = 1000000000
	s = Fn9115(m, 0, n, b+8)
	a = m.M
	D = *J(p.Add(a, v(u(b))+8))
	E = base.I64_div_u_s(D, n)
	m.G0 = b + 16
	c = base.I32_wrap_i64(E)
	h = 24
	k = 65280
	l = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c<<(uint(h)%32) | c&k<<(uint(l)%32) | (i(u(c)>>(uint(l)%32))&k | i(u(c)>>(uint(h)%32)))
	t = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	x = Fn4483(m, w, l2+4, l3+-4, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	d = x
h:
	if d < 1 {
		goto c
	}
	if u(l3) < 9 {
		e = f
		goto a
	}
	switch l4 + -1 {
	case 0:
		o = 91288358664752964
		goto d
	case 1:
		goto i
	default:
		e = d
	}
a:
	return e
g:
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	B = Fn4483(m, A, l2, l3, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	d = B
	goto h
e:
	g = 64
	goto f
b:
	return 0
c:
	e = d
	goto a
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+l3+-8)), 0, 8))) = o
	goto c
i:
	o = 19230764626825028
	goto d
}
func Fn646(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b, j, k, f, l, n, g, o, q, r, s, t, h i
	var w i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = *I(p.Add(a, v(u(l1))+4))
	if d == 21 {
		f = c
		goto c
	}
	if d != 23 {
		goto b
	}
	if c == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	b = c + -1
d:
	if b == 0 {
		goto e
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+b)), 0, 1))))
	if j == 0 {
		b = b + -1
		goto d
	}
e:
	*I(p.Add(a, v(u(l1))+8)) = b
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+b)), 0, 1))))
	*I(p.Add(a, v(u(l1))+4)) = k
	f = b
c:
	if u(f) < 16385 {
		goto f
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 527678, 302, 442323)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	Fn654(m, l0, 22, 146, g, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
b:
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 527678, 289, 442323)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	Fn654(m, l0, 10, 443, h, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
f:
	q = Fn669(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return base.B2i32(q != 0)
	}
a:
	return 0
}
func Fn712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, h, o, j, y, z, c, d, k, A, C, q, D, r, E, F i
	var b, e, G, s, l, t, n, f, J, K, L, g, w i
	x = m.G0
	h = x - 16
	m.G0 = h
	o = 1
	if l1&128 != 0 {
		goto g
	}
	j = i(u(l1^-1)>>7) & 2
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 72, 4)))
	c = 0
	d = l2 + 16
	k = 9373620
i:
	if z+29 == c {
		w = o
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d+-8)), 0, 4)))
	if A == 0 {
		goto j
	}
	if u(c) < 29 {
		t = k
		goto k
	}
	C = *I(p.Add(a, v(u(l0))+1768))
	q = C + 68
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = h + 12
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	F = *I(p.Add(a, u(q)))
	b = F
	e = 0
l:
	if E != e {
		goto m
	}
	l = 0
n:
	if l == 0 {
		goto d
	}
	t = l + 8
k:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	f = 0
	if l1&n == f {
		g = f
		goto a
	}
	J = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 116, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 1))))
	if L&8 == 0 {
		goto o
	}
	if n&1 == 0 {
		goto b
	}
	g = f
a:
	if g == 0 {
		goto d
	}
j:
	c = c + 1
	d = d + 24
	k = k + 32
	goto i
g:
	j = o
	goto h
c:
	m.G0 = h + 16
	return w
p:
	w = 0
	goto c
d:
	goto p
m:
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	if D != G {
		goto e
	}
	if j == 2 {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	if j == s {
		goto f
	}
	if s != 2 {
		goto e
	}
f:
	if r == 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = e
q:
	l = b
	goto n
e:
	b = b + 36
	e = e + 1
	goto l
b:
	g = 1
	goto a
o:
	if n&2 != 0 {
		g = f
		goto a
	}
	goto b
	goto b
}
func Fn837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, b, e, o, q, r, f, g, s, h, t, w, j, k, x, y i
	var z, A, l, C, D, E, F, G, H, J, K, c, L, d i
	n = m.G0
	b = n - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if o&4 != 0 {
		goto d
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 1))))
	if q&8 == 0 {
		goto e
	}
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2124, 4)))
	if r != 0 {
		goto f
	}
e:
	d = 2
c:
	m.G0 = b + 16
	return d
f:
	f = b + 12
	g = *I(p.Add(a, v(u(l0))+2116))
	if g == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = g
	s = *I(p.Add(a, v(u(l0))+2112))
	k = s
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = k
	x = Fn3788(m, l1, 11, 2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	z = Fn3774(m, l1, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	l = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	D = *I(p.Add(a, v(u(b))+8))
	E = Fn3793(m, l1, C, D, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = Fn3775(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		d = l
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn2573(m, 523925, 1683, 114568)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = 0
	Fn863(m, l0, 80, 786691, c, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = c
	goto c
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9370456
	h = 3
	t = *I(p.Add(a, v(u(l0))+1768))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 18, 1))))
	if w&h != 0 {
		goto i
	}
	j = h
j:
	k = j
	goto h
i:
	j = 2
	goto j
a:
	return 0
}
func Fn928(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, r, f, d, l, n, o, s, t, c, g, j, w, q, x, y i
	var z, A, e i
	k = l2
	r = m.G0
	f = r - 16
	m.G0 = f
	if k != 257 {
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 924, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 300, 8))) = 0
	l = 0
	*I(p.Add(a, v(u(d))+292)) = l
	n = 1
	*B(p.Add(a, v(u(d))+288)) = b(n)
	o = i(*H(p.Add(a, v(u(d))+266)))
	*H(p.Add(a, v(u(d))+296)) = h(o)
	*H(p.Add(a, v(u(d))+264)) = h(o)
	s = Fn3788(m, l1, 1, n)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
	e = l
b:
	m.G0 = f + 16
	return e
c:
	e = 1
	goto b
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 924, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 8))) = 0
	g = 0
	*I(p.Add(a, v(u(c))+292)) = g
	*B(p.Add(a, v(u(c))+288)) = b(k)
	j = i(*H(p.Add(a, v(u(c))+266)))
	*H(p.Add(a, v(u(c))+296)) = h(j)
	*H(p.Add(a, v(u(c))+264)) = h(j)
	w = j + 1
	*H(p.Add(a, v(u(c))+266)) = h(w)
	q = 12
	x = Fn3770(m, l1, q, f+q)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		e = g
		goto b
	}
	z = Fn3790(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		e = g
		goto b
	}
	goto c
a:
	return 0
}
func Fn1059(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, b, E, e, o, F, q, G, r, c, d, s, H, J, K, t i
	var f, L, w, N, g, h, j, x, O, P, Q, R, y, z, T, A i
	var l, U, V, W, X, Y, Z, aa, C, n i
	_ = Y
	D = m.G0
	b = D - 16
	m.G0 = b
	if l2 != -1 {
		e = l2
		goto f
	}
	E = Fn9478(m, l1)
	a = m.M
	e = E
f:
	if l0 == 0 {
		goto g
	}
	o = Fn2484(m, b+12, l1, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if o != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
g:
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17636692, 4)))
	if q != 0 {
		goto i
	}
	r = 14
j:
	c = r
b:
	if 1 <= c {
		goto k
	}
	n = 0
d:
	m.G0 = b + 16
	return n
h:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	V = Fn2429(m, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(b))+12))
	Y = Fn2435(m, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = aa
	if V != 0 {
		goto l
	}
	C = 0
m:
	n = C
	goto d
a:
	return 0
i:
	G = Fn4797(m, q)
	a = m.M
	r = G + 14
	goto j
k:
	d = c + -1
	s = 0
	if d < s {
		t = s
		goto e
	}
	if 13 < u(d) {
		goto n
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d<<2)), 14758032, 4)))
	f = H
o:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 1))))
	if L&1 != 0 {
		c = d
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	N = Fn9478(m, w)
	a = m.M
	if N != e {
		c = d
		goto b
	}
	g = w
	h = l1
	j = e
p:
	x = 0
	if j == x {
		l = x
		goto c
	}
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	P = Fn3556(m, O)
	a = m.M
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	R = Fn3556(m, Q)
	a = m.M
	y = P - R
	if y != 0 {
		l = y
		goto c
	}
	z = 0
	T = i(*B(p.Add(a, u(g))))
	if T == z {
		l = z
		goto c
	}
	A = 1
	g = g + A
	h = h + A
	j = j + -1
	goto p
e:
	f = t
	goto o
n:
	J = *I(p.Add(a, k[0]))
	K = Fn4798(m, J, c+-15)
	a = m.M
	t = K
	goto e
q:
	if l != 0 {
		c = d
		goto b
	}
	n = f
	goto d
c:
	goto q
l:
	C = o
	goto m
}
func Fn1068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, k, l, g, n, d, o, e, f, q, h, r, s i
	if -1 < l2 {
		c = l2
		goto d
	}
	if l1 == 0 {
		goto b
	}
	j = Fn9478(m, l1)
	a = m.M
	c = j
d:
	if u(c) < 2147483647 {
		goto e
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 531733, 305, 91213)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 13, 223, g, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
b:
	return 0
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, u(l0)))
	if u(c) < u(o) {
		goto f
	}
	e = d
g:
	f = Fn3733(m, e, c+1, 531733, 314)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = f
	if f != 0 {
		h = f
		goto c
	}
	*I(p.Add(a, v(u(l0))+8)) = e
	goto b
a:
	return 0
c:
	*I(p.Add(a, u(l0))) = c
	if l1 == 0 {
		goto h
	}
	if c == 0 {
		goto i
	}
	base.MemoryCopy(m, h, l1, c)
i:
	r = *I(p.Add(a, v(u(l0))+8))
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r+c)), 0, 1))) = b(s)
h:
	return 1
f:
	if d != 0 {
		h = d
		goto c
	}
	e = 0
	goto g
}
func Fn1208(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, n, b, f, o, q, r, s, g, h, t, w, j, k, x, y i
	var l, d, z, A, B, e i
	c = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = c
	f = 1
	if l1 == c {
		e = f
		goto c
	}
	o = Fn2816(m, l1, 1072115)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		e = f
		goto c
	}
	r = Fn1205(m, b+12, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(b))+12))
	h = 0
	if r == h {
		d = h
		goto b
	}
	t = Fn1092(m, g, 9376584, b+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(b))+8))
	if t == 0 {
		d = j
		goto b
	}
	k = Fn1201(m, 911, 16, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = k
	if k != 0 {
		goto d
	}
	y = *I(p.Add(a, v(u(b))+8))
	d = y
b:
	Fn1071(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn1199(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, u(l0)))
	e = base.B2i32(B != 0)
c:
	m.G0 = b + 16
	return e
a:
	return 0
d:
	l = 0
	*I(p.Add(a, v(u(b))+8)) = l
	d = l
	goto b
}
func Fn1450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, ag, b, H, r, e, ah, J, K, L, g, c, s, t, N, ai i
	var w, aj, ak, al, O, P, am, an, ao, h, x, f, ap, Q, R, S i
	var j, d, y, z, T, aq, A, ar, as, at, U, V, au, av, aw, k i
	var C, ax, ay, W, az, D, aA, aB, aC, aD, E, X, F, l, aE, n i
	var Y, Z, o, aa, ab, aF, ac, aG, ad, q, G, aH, aI, ae i
	_, _ = ai, aq
	if l0 == l1 {
		goto j
	}
	af = Fn1369(m, l0, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
j:
	b = l2
g:
	H = 1
	if b < H {
		ae = H
		goto h
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	e = r + -1
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 1))))
	if ah&4 == 0 {
		goto k
	}
	J = *I(p.Add(a, v(u(l3))+8))
	K = 0
	if K < J {
		goto l
	}
	L = K
m:
	g = 0
	c = g
	s = g
	t = g
	N = g
n:
	if L == c {
		goto o
	}
	ai = base.B2i32(e == c)
	if e == c {
		goto p
	}
	w = N
q:
	aj = *I(p.Add(a, u(l3)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj+s)), 0, 4)))
	al = Fn1357(m, ak)
	a = m.M
	if e == c {
		goto r
	}
	O = 0
s:
	c = c + 1
	s = s + 4
	t = (w^-1)&32 + t + O
	N = w
	goto n
h:
	return ae
b:
	ae = 0
	goto h
a:
	return 0
t:
	if h == k {
		goto u
	}
	if u(C) < u(b) {
		goto v
	}
	D = b
w:
	aA = Fn1475(m, l0, l0, D)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto b
	}
	E = b - D
x:
	if l0 == 0 {
		goto y
	}
	if l3 != 0 {
		goto z
	}
y:
	if l0 != 0 {
		goto A
	}
	X = base.B2i32(l3 != 0)
B:
	G = X
i:
	if G < 0 {
		b = E
		goto g
	}
	aH = Fn1439(m, l0, l0, l3)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		b = E
		goto g
	}
	goto b
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = x + -1
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if ap&4 == 0 {
		goto C
	}
	Q = *I(p.Add(a, v(u(l0))+8))
	R = 0
	if R < Q {
		goto D
	}
	S = R
E:
	j = 0
	d = j
	y = j
	z = j
	T = j
F:
	if S == d {
		goto G
	}
	aq = base.B2i32(f == d)
	if f == d {
		goto H
	}
	A = T
I:
	ar = *I(p.Add(a, u(l0)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar+y)), 0, 4)))
	at = Fn1357(m, as)
	a = m.M
	if f == d {
		goto J
	}
	U = 0
K:
	d = d + 1
	y = y + 4
	z = (A^-1)&32 + z + U
	T = A
	goto F
k:
	if r != 0 {
		goto L
	}
	h = 0
	goto d
l:
	L = J
	goto m
o:
	if r != 0 {
		goto M
	}
	P = 0
N:
	h = P
	goto d
p:
	w = -1
	goto q
r:
	O = al
	goto s
M:
	P = t
	goto N
L:
	am = *I(p.Add(a, u(l3)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+e<<2)), 0, 4)))
	ao = Fn1357(m, an)
	a = m.M
	h = ao + e<<5
	goto d
e:
	C = h - k
	if -1 < C {
		goto t
	}
	Fn2571(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn2573(m, 530033, 307, 320530)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	W = 0
	Fn2574(m, 3, 110, W, W)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	return 0
C:
	if x != 0 {
		goto O
	}
	k = 0
	goto e
D:
	S = Q
	goto E
G:
	if x != 0 {
		goto P
	}
	V = 0
Q:
	k = V
	goto e
H:
	A = -1
	goto I
J:
	U = at
	goto K
P:
	V = z
	goto Q
O:
	au = *I(p.Add(a, u(l0)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+f<<2)), 0, 4)))
	aw = Fn1357(m, av)
	a = m.M
	k = aw + f<<5
	goto e
u:
	aC = Fn1473(m, l0, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	E = b + -1
	goto x
v:
	D = C
	goto w
z:
	F = *I(p.Add(a, v(u(l0))+12))
	if F != 0 {
		goto R
	}
	l = 1
S:
	aE = *I(p.Add(a, v(u(l3))+12))
	if F != aE {
		q = l
		goto c
	}
	n = *I(p.Add(a, v(u(l0))+4))
	Y = *I(p.Add(a, v(u(l3))+4))
	if Y < n {
		q = l
		goto c
	}
	if F != 0 {
		goto T
	}
	Z = -1
U:
	if n < Y {
		goto f
	}
	o = n<<2 + -4
	aa = n + 1
V:
	ab = aa + -1
	if 1 <= ab {
		goto W
	}
	G = 0
	goto i
A:
	X = -1
	goto B
R:
	l = -1
	goto S
c:
	G = q
	goto i
T:
	Z = 1
	goto U
f:
	q = Z
	goto c
W:
	aF = *I(p.Add(a, u(l0)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aF+o)), 0, 4)))
	aG = *I(p.Add(a, u(l3)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aG+o)), 0, 4)))
	if u(ad) < u(ac) {
		q = l
		goto c
	}
	if u(ad) <= u(ac) {
		o = o + -4
		aa = ab
		goto V
	}
	goto f
	goto f
}
func Fn1510(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, j, b, k, l, e, f, n, o, q, r, s, t, c, w i
	var x, y, z, h i
	g = 0
	d = Fn4780(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		c = g
		goto b
	}
	b = Fn3730(m, 12, 526937, 198)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		c = g
		goto b
	}
	l = Fn9478(m, l1)
	a = m.M
	e = l + 1
	f = Fn3730(m, e, 526937, 201)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = f
	if f == 0 {
		goto c
	}
	if e == 0 {
		goto d
	}
	base.MemoryCopy(m, f, l1, e)
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	*I(p.Add(a, v(u(b))+4)) = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = Fn3455(m, o, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto c
	}
	s = *I(p.Add(a, v(u(l0))+8))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 56, 4)))
	if t < 1 {
		h = b
		goto e
	}
	c = b
b:
	Fn4778(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn3734(m, x, 526937, 216)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	Fn3734(m, c, 526937, 217)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
e:
	return h
a:
	return 0
c:
	c = b
	goto b
}
func Fn1600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var f, c, a, g, h, j, k, l, n, d, o, q, r, s, e i
	f = m.G0
	c = f - 16
	m.G0 = c
	a = 0
c:
	g = base.I32_div_u_s(a, i(15))
	if l2 == a {
		goto d
	}
	if g*15 != a {
		goto e
	}
	if a == 0 {
		goto f
	}
	h = Fn1278(m, l0, 9359890)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h < 1 {
		goto b
	}
f:
	k = Fn1280(m, l0, l3, 128)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
e:
	n = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1+a)), 0, 1))))
	if l2+-1 == a {
		goto g
	}
	d = 1028868
h:
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 4, 4))) = d
	*I(p.Add(b, u(c))) = n
	o = Fn1302(m, l0, 172533, c)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if 1 <= o {
		a = a + 1
		goto c
	}
b:
	e = 0
i:
	m.G0 = c + 16
	return e
d:
	r = Fn1274(m, l0, 9359890, 1)
	b = m.M
	s = m.ExcPending
	if s == 0 {
		e = base.B2i32(0 < r)
		goto i
	}
a:
	return 0
g:
	d = 9359917
	goto h
}
func Fn1698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, b, aR, q, aS, ae, aT, aU, aV, aW, D, c, af, E, j, aX i
	var ag, ah, ai, r, d, F, G, aj, aY, H, aZ, a0, a1, ak, al, a2 i
	var a3, a4, J, K, k, a5, am, an, ao, s, e, L, N, ap, a6, O i
	var a7, a8, a9, aq, ar, ba, bb, bc, P, Q, l, bd, as, at, au, t i
	var f, R, S, av, be, T, bf, bg, bh, aw, ax, bi, bj, bk, U, V i
	var n, bl, ay, az, aA, w, g, W, X, aB, bm, Y, bn, bo, bp, aC i
	var aD, bq, br, bs, Z, o, aE, aa, x, bt, y, aF, aG, z, aH, aI i
	var bu, aJ, bv, aK, A, ab, aL, C, aM, aN, bw, bx, by, aO, bz, ac i
	var aP, h, bA, aQ i
	_, _, _, _ = aY, a6, be, bm
	ad = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = ad
	b = Fn1365(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	if b == 0 {
		aQ = ad
		goto l
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if q == 0 {
		goto m
	}
	if l0 != 0 {
		goto n
	}
	ae = 0
o:
	if ae == 0 {
		C = q
		goto d
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if aT == 0 {
		C = q
		goto d
	}
	aU = *I(p.Add(a, v(u(l0))+64))
	aV = Fn1475(m, b, 9391864, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	if aV != 0 {
		goto p
	}
	h = 0
a:
	Fn1363(m, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto c
	}
	aQ = h
l:
	return aQ
c:
	return 0
d:
	aM = 0
	*I(p.Add(a, u(l2))) = aM
	aN = 64
	if C == aM {
		ac = aN
		goto i
	}
	if l1 == 0 {
		ac = aN
		goto i
	}
	bw = Fn1356(m)
	a = m.M
	bx = Fn1390(m, l1, bw)
	a = m.M
	if 0 <= bx {
		goto q
	}
	aO = 16
r:
	bz = *I(p.Add(a, u(l2)))
	ac = bz | aO
i:
	*I(p.Add(a, u(l2))) = ac
	aP = 0
s:
	h = base.B2i32(aP != 0)
	goto a
p:
	o = *I(p.Add(a, v(u(l0))+12))
	if b == 0 {
		goto t
	}
	if o != 0 {
		goto u
	}
t:
	if b != 0 {
		goto v
	}
	aE = base.B2i32(o != 0)
w:
	ab = aE
j:
	if ab < 0 {
		goto x
	}
	aL = q
y:
	C = aL
	goto d
m:
	D = 0
	c = *I(p.Add(a, v(u(l0))+8))
	if c == D {
		h = D
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if af != 0 {
		goto z
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	j = E + -1
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if aX&4 == 0 {
		goto A
	}
	ag = *I(p.Add(a, v(u(c))+8))
	ah = 0
	if ah < ag {
		goto B
	}
	ai = ah
C:
	r = 0
	d = r
	F = r
	G = r
	aj = r
D:
	if ai == d {
		goto E
	}
	aY = base.B2i32(j == d)
	if j == d {
		goto F
	}
	H = aj
G:
	aZ = *I(p.Add(a, u(c)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+F)), 0, 4)))
	a1 = Fn1357(m, a0)
	a = m.M
	if j == d {
		goto H
	}
	ak = 0
I:
	d = d + 1
	F = F + 4
	G = (H^-1)&32 + G + ak
	aj = H
	goto D
n:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	ae = aS
	goto o
z:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	n = V + -1
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if bl&4 == 0 {
		goto J
	}
	ay = *I(p.Add(a, v(u(l1))+8))
	az = 0
	if az < ay {
		goto K
	}
	aA = az
L:
	w = 0
	g = w
	W = w
	X = w
	aB = w
M:
	if aA == g {
		goto N
	}
	bm = base.B2i32(n == g)
	if n == g {
		goto O
	}
	Y = aB
P:
	bn = *I(p.Add(a, u(l1)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn+W)), 0, 4)))
	bp = Fn1357(m, bo)
	a = m.M
	if n == g {
		goto Q
	}
	aC = 0
R:
	g = g + 1
	W = W + 4
	X = (Y^-1)&32 + X + aC
	aB = Y
	goto M
e:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = K + -1
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if a5&4 == 0 {
		goto S
	}
	am = *I(p.Add(a, v(u(l1))+8))
	an = 0
	if an < am {
		goto T
	}
	ao = an
U:
	s = 0
	e = s
	L = s
	N = s
	ap = s
V:
	if ao == e {
		goto W
	}
	a6 = base.B2i32(k == e)
	if k == e {
		goto X
	}
	O = ap
Y:
	a7 = *I(p.Add(a, u(l1)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7+L)), 0, 4)))
	a9 = Fn1357(m, a8)
	a = m.M
	if k == e {
		goto Z
	}
	aq = 0
aa:
	e = e + 1
	L = L + 4
	N = (O^-1)&32 + N + aq
	ap = O
	goto V
A:
	if E != 0 {
		goto ab
	}
	J = 0
	goto e
B:
	ai = ag
	goto C
E:
	if E != 0 {
		goto ac
	}
	al = 0
ad:
	J = al
	goto e
F:
	H = -1
	goto G
H:
	ak = a1
	goto I
ac:
	al = G
	goto ad
ab:
	a2 = *I(p.Add(a, u(c)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2+j<<2)), 0, 4)))
	a4 = Fn1357(m, a3)
	a = m.M
	J = a4 + j<<5
	goto e
f:
	if J <= P {
		h = D
		goto a
	}
	Q = *I(p.Add(a, v(u(l1))+4))
	l = Q + -1
	bd = i(*B(p.Add(a, v(u(l1))+16)))
	if bd&4 == 0 {
		goto ae
	}
	as = *I(p.Add(a, v(u(l1))+8))
	at = 0
	if at < as {
		goto af
	}
	au = at
ag:
	t = 0
	f = t
	R = t
	S = t
	av = t
ah:
	if au == f {
		goto ai
	}
	be = base.B2i32(l == f)
	if l == f {
		goto aj
	}
	T = av
ak:
	bf = *I(p.Add(a, u(l1)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf+R)), 0, 4)))
	bh = Fn1357(m, bg)
	a = m.M
	if l == f {
		goto al
	}
	aw = 0
am:
	f = f + 1
	R = R + 4
	S = (T^-1)&32 + S + aw
	av = T
	goto ah
S:
	if K != 0 {
		goto an
	}
	P = 0
	goto f
T:
	ao = am
	goto U
W:
	if K != 0 {
		goto ao
	}
	ar = 0
ap:
	P = ar
	goto f
X:
	O = -1
	goto Y
Z:
	aq = a9
	goto aa
ao:
	ar = N
	goto ap
an:
	ba = *I(p.Add(a, u(l1)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba+k<<2)), 0, 4)))
	bc = Fn1357(m, bb)
	a = m.M
	P = bc + k<<5
	goto f
g:
	h = base.B2i32(1 < U)
	goto a
ae:
	if Q != 0 {
		goto aq
	}
	U = 0
	goto g
af:
	au = as
	goto ag
ai:
	if Q != 0 {
		goto ar
	}
	ax = 0
as:
	U = ax
	goto g
aj:
	T = -1
	goto ak
al:
	aw = bh
	goto am
ar:
	ax = S
	goto as
aq:
	bi = *I(p.Add(a, u(l1)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi+l<<2)), 0, 4)))
	bk = Fn1357(m, bj)
	a = m.M
	U = bk + l<<5
	goto g
h:
	h = base.B2i32(Z == af)
	goto a
J:
	if V != 0 {
		goto at
	}
	Z = 0
	goto h
K:
	aA = ay
	goto L
N:
	if V != 0 {
		goto au
	}
	aD = 0
av:
	Z = aD
	goto h
O:
	Y = -1
	goto P
Q:
	aC = bp
	goto R
au:
	aD = X
	goto av
at:
	bq = *I(p.Add(a, u(l1)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq+n<<2)), 0, 4)))
	bs = Fn1357(m, br)
	a = m.M
	Z = bs + n<<5
	goto h
u:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if aa != 0 {
		goto aw
	}
	x = 1
ax:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if aa != bt {
		A = x
		goto b
	}
	y = *I(p.Add(a, v(u(b))+4))
	aF = *I(p.Add(a, v(u(o))+4))
	if aF < y {
		A = x
		goto b
	}
	if aa != 0 {
		goto ay
	}
	aG = -1
az:
	if y < aF {
		goto k
	}
	z = y<<2 + -4
	aH = y + 1
aA:
	aI = aH + -1
	if 1 <= aI {
		goto aB
	}
	ab = 0
	goto j
v:
	aE = -1
	goto w
aw:
	x = -1
	goto ax
b:
	ab = A
	goto j
ay:
	aG = 1
	goto az
k:
	A = aG
	goto b
aB:
	bu = *I(p.Add(a, u(b)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(bu+z)), 0, 4)))
	bv = *I(p.Add(a, u(o)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(bv+z)), 0, 4)))
	if u(aK) < u(aJ) {
		A = x
		goto b
	}
	if u(aK) <= u(aJ) {
		z = z + -4
		aH = aI
		goto aA
	}
	goto k
x:
	aL = b
	goto y
q:
	by = Fn1390(m, l1, C)
	a = m.M
	if !(0 <= by) {
		aP = 1
		goto s
	}
	aO = 32
	goto r
}
func Fn1987(m *base.Module, l0 int32) {
	a := m.M
	var b, c, h, d, e, j, k, l, n, f, o, g, q, r, s, t i
	var w, x, y, z, A, B, C i
	_, _ = h, l
	if l0 == 0 {
		goto b
	}
	b = 1
	c = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(32), 4))), base.Ui32(b)))
	if c != b {
		goto e
	}
	h = base.AtomicFence(m)
f:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if e == 0 {
		goto c
	}
	m.T0[e].(func(*base.Module, i))(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = Fn2430(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if f == 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 184, 4)))
	if g == 0 {
		goto d
	}
	m.T0[g].(func(*base.Module, i))(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	Fn3576(m, 8, l0, l0+40)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+12))
	Fn2032(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Fn2033(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn1360(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	Fn3734(m, A, 520677, 101)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn3736(m, l0, 60, 520677, 103)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	return
e:
	if 1 < c {
		goto b
	}
	goto f
a:
	return
}
func Fn2092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, d, k, l, n, e, o, q, r, f, g, h, c, s, t, j i
	var w, x, y, z, A, C, D, E, F i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4)))
	if d != 0 {
		goto c
	}
	k = i(*B(p.Add(a, u(b))))
	if k&1 != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 523090, 114, 76563)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 16, 786689, e, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
c:
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if q != r {
		c = 0
		goto b
	}
	f = 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if g == 0 {
		c = f
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if h == 0 {
		c = f
		goto b
	}
	c = base.B2i32(g == h)
b:
	if c != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 523090, 118, 76563)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 16, 101, j, j)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return 0
	}
a:
	return 0
d:
	x = i(*B(p.Add(a, u(b))))
	if x&1 == 0 {
		goto e
	}
	y = *I(p.Add(a, v(u(b))+4))
	if y != 406 {
		goto f
	}
	z = Fn2134(m, l0, l1, l2, l3, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return z
e:
	E = m.T0[d].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return E
f:
	C = Fn2088(m, l0, l1, l2, l3, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return C
}
func Fn2277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, r, s, h, t, w, x, y, z, d, j, k, A, e, l, f i
	var n, B, o, C, g, q, b i
	_ = y
	switch l1 + -9 {
	case 0:
		goto d
	case 1:
		goto e
	default:
		b = -2
	}
a:
	return b
e:
	d = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if j == d {
		b = d
		goto a
	}
	k = 32
	A = *I(p.Add(a, v(u(l0))+8))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if e == 1034 {
		f = k
		goto b
	}
	if e == 1087 {
		f = k
		goto b
	}
	if e == 1035 {
		goto f
	}
	l = 57
g:
	f = l
b:
	n = Fn3750(m, j+9, f, 527405, 235)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = n
	if n == 0 {
		b = d
		goto a
	}
	o = 32
	C = *I(p.Add(a, v(u(l0))+8))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if g == 1034 {
		b = o
		goto a
	}
	if g == 1087 {
		b = o
		goto a
	}
	if g == 1035 {
		goto h
	}
	q = 57
i:
	b = q
	goto a
d:
	c = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	h = Fn2263(m, c, l3, l2, s, c, c, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if h == 0 {
		b = c
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+8))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	y = Fn3238(m, l0, x, h)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return 1
	}
c:
	return 0
f:
	l = 56
	goto g
h:
	q = 56
	goto i
}
func Fn3175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, s, b, t, w, x, y, z, A, C, D, c, d, E, e, F i
	var n, o, G, q, r, H, J, f, K, g, h, j, k i
	l = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l
	switch l0 + -7 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		k = l
	}
c:
	m.G0 = b + 16
	return k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+j)), 0, 4))) = g
	k = h
	goto c
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	y = Fn3876(m, x, b+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 0 {
		goto d
	}
	A = *I(p.Add(a, u(l2)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	D = *I(p.Add(a, v(u(b))+12))
	c = C
	d = D
g:
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	e = Fn3556(m, E)
	a = m.M
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	n = Fn3556(m, F)
	a = m.M
	if e != n {
		q = n
		goto h
	}
	o = 1
	G = i(*B(p.Add(a, u(c))))
	if G != 0 {
		c = c + o
		d = d + o
		goto g
	}
	q = e
h:
	if e-q != 0 {
		goto d
	}
	r = 1
	g = r
	h = r
	j = 20
	goto a
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if w&6 == 0 {
		k = 0
		goto c
	}
	g = 0
	h = 1
	j = 4
	goto a
d:
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	Fn2573(m, 529188, 2040, 38756)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	f = 0
	Fn2574(m, 6, 524550, f, f)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		g = f
		h = 0
		j = 20
		goto a
	}
b:
	return 0
}
func Fn3321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, d, e, o, f, q, c, b, r, s, j, k, t, w, l, x i
	var y, g, z, A, B, C, D, h i
	_ = B
	n = m.G0
	d = n - 16
	m.G0 = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	o = *I(p.Add(a, v(u(l0))+48))
	if o != 0 {
		goto c
	}
	c = 0
d:
	b = Fn1785(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	Fn1411(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
f:
	h = 0
b:
	m.G0 = d + 16
	return h
c:
	f = Fn1410(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	Fn1413(m, f, 988, l0)
	a = m.M
	c = f
	goto d
a:
	return 0
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if j == 0 {
		goto g
	}
	k = b + 8
	t = Fn2817(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 4))) = 0
	*I(p.Add(a, v(u(k))+44)) = t
g:
	l = 0
	x = *I(p.Add(a, u(e)))
	y = *I(p.Add(a, v(u(e))+4))
	g = Fn3433(m, l, b+8, l, x, y, d+12, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn1411(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if g < 1 {
		goto h
	}
	B = Fn3238(m, l1, 116, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = g
	goto b
h:
	Fn1783(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = g
	goto b
}
func Fn3408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, Z, A, b, aa, ab, B, c, ac, ad, ae, o, C, q, e, af i
	var f, D, E, g, F, G, ag, H, ah, J, h, r, ai, aj, ak, al i
	var am, an, K, s, j, ao, k, L, N, l, O, P, ap, Q, aq, R i
	var n, t, ar, d, S, as, T, at, w, U, V, W, x, y, au, av i
	var X, aw, Y i
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = z
	if l0 == z {
		goto e
	}
	if l1 == 0 {
		goto e
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if Z != 0 {
		goto l
	}
e:
	*I(p.Add(a, u(l2))) = 64
	return 1
l:
	A = 0
	b = Fn1416(m, A)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if b == 0 {
		Y = A
		goto m
	}
	Fn1421(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	B = 0
	c = Fn1423(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if c == 0 {
		d = B
		goto b
	}
	ad = Fn1373(m, c, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		d = B
		goto b
	}
	o = 0
	if l1 == o {
		goto n
	}
	if c != 0 {
		goto o
	}
n:
	if l1 != 0 {
		goto p
	}
	C = base.B2i32(c != 0)
q:
	r = C
f:
	if 0 < r {
		goto r
	}
	ai = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = ai | 1
r:
	aj = *I(p.Add(a, u(l0)))
	ak = Fn1369(m, c, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		d = o
		goto b
	}
	am = Fn1486(m, c, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		d = o
		goto b
	}
	if l1 == 0 {
		goto s
	}
	if c != 0 {
		goto t
	}
s:
	if l1 != 0 {
		goto u
	}
	K = base.B2i32(c != 0)
v:
	t = K
g:
	if t < 0 {
		goto w
	}
	ar = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = ar | 2
w:
	d = 1
b:
	if b == 0 {
		goto h
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if S == 0 {
		goto x
	}
	*I(p.Add(a, v(u(b))+36)) = S + -1
y:
	Fn1420(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Y = d
m:
	return Y
a:
	return 0
o:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if q != 0 {
		goto z
	}
	e = 1
A:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if q != af {
		h = e
		goto c
	}
	f = *I(p.Add(a, v(u(l1))+4))
	D = *I(p.Add(a, v(u(c))+4))
	if D < f {
		h = e
		goto c
	}
	if q != 0 {
		goto B
	}
	E = -1
C:
	if f < D {
		goto i
	}
	g = f<<2 + -4
	F = f + 1
D:
	G = F + -1
	if 1 <= G {
		goto E
	}
	r = 0
	goto f
p:
	C = -1
	goto q
z:
	e = -1
	goto A
c:
	r = h
	goto f
B:
	E = 1
	goto C
i:
	h = E
	goto c
E:
	ag = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(ag+g)), 0, 4)))
	ah = *I(p.Add(a, u(c)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(ah+g)), 0, 4)))
	if u(J) < u(H) {
		h = e
		goto c
	}
	if u(J) <= u(H) {
		g = g + -4
		F = G
		goto D
	}
	goto i
t:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if s != 0 {
		goto F
	}
	j = 1
G:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if s != ao {
		n = j
		goto d
	}
	k = *I(p.Add(a, v(u(l1))+4))
	L = *I(p.Add(a, v(u(c))+4))
	if L < k {
		n = j
		goto d
	}
	if s != 0 {
		goto H
	}
	N = -1
I:
	if k < L {
		goto j
	}
	l = k<<2 + -4
	O = k + 1
J:
	P = O + -1
	if 1 <= P {
		goto K
	}
	t = 0
	goto g
u:
	K = -1
	goto v
F:
	j = -1
	goto G
d:
	t = n
	goto g
H:
	N = 1
	goto I
j:
	n = N
	goto d
K:
	ap = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(ap+l)), 0, 4)))
	aq = *I(p.Add(a, u(c)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aq+l)), 0, 4)))
	if u(R) < u(Q) {
		n = j
		goto d
	}
	if u(R) <= u(Q) {
		l = l + -4
		O = P
		goto J
	}
	goto j
h:
	goto y
x:
	as = *I(p.Add(a, v(u(b))+24))
	T = as + -1
	*I(p.Add(a, v(u(b))+24)) = T
	at = *I(p.Add(a, v(u(b))+20))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(at+T<<2)), 0, 4)))
	U = *I(p.Add(a, v(u(b))+32))
	if u(U) <= u(w) {
		goto k
	}
	V = *I(p.Add(a, v(u(b))+12))
	W = w - U
	*I(p.Add(a, v(u(b))+12)) = V + W
	x = W
	y = (V + -1) & 15
L:
	if x == 0 {
		goto k
	}
	if y != 0 {
		goto M
	}
	au = *I(p.Add(a, v(u(b))+4))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = av
	X = 15
N:
	x = x + 1
	y = X
	goto L
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = w
	goto h
M:
	X = y + -1
	goto N
}
func Fn3456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, k, l, n, o, b, q, g, r, s, t, h, w, d, c i
	var x, j, y, z, A, B, C, D, E, F i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if f == 0 {
		goto d
	}
	k = m.T0[f].(func(*base.Module, i, i) i)(m, l1, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	b = k
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	g = base.I32_rem_u_s(b, q)
	r = *I(p.Add(a, v(u(l0))+36))
	if u(r) <= u(g) {
		h = g
		goto f
	}
	s = *I(p.Add(a, v(u(l0))+32))
	t = base.I32_rem_u_s(b, s)
	h = t
f:
	w = *I(p.Add(a, u(l0)))
	d = w + h<<2
g:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if x != b {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+16))
	if j == 0 {
		goto h
	}
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, v(u(l0))+4))
	A = m.T0[j].(func(*base.Module, i, i, i) i)(m, y, l1, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 0 {
		goto a
	}
c:
	return d
d:
	n = m.T0[e].(func(*base.Module, i) i)(m, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = n
		goto e
	}
b:
	return 0
a:
	d = c + 4
	goto g
h:
	C = *I(p.Add(a, u(c)))
	D = *I(p.Add(a, v(u(l0))+4))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, C, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn3499(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, j, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, c i
	d = 0
	a = Fn3481(m, l0)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if a == 0 {
		c = d
		goto a
	}
	switch l1 {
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
	case 6:
		goto i
	default:
		c = d
	case 10:
		goto j
	case 11:
		goto k
	case 12:
		goto l
	case 14:
		goto m
	case 15:
		goto n
	case 16:
		goto o
	case 17:
		goto p
	case 18:
		goto q
	case 20:
		goto r
	case 21:
		goto s
	case 22:
		goto t
	}
a:
	return c
b:
	return 0
s:
	c = a + 156
	goto a
t:
	A = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 148, 4)))
	return A
l:
	z = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 4)))
	return z
n:
	y = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 140, 4)))
	return y
j:
	x = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 136, 4)))
	return x
r:
	w = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 132, 4)))
	return w
k:
	t = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 128, 4)))
	return t
q:
	s = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 124, 4)))
	return s
p:
	r = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 120, 4)))
	return r
o:
	q = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 116, 4)))
	return q
i:
	o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4)))
	return o
h:
	n = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 104, 4)))
	return n
m:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 100, 4)))
	return l
e:
	k = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 96, 4)))
	return k
g:
	j = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 92, 4)))
	return j
d:
	h = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 88, 4)))
	return h
c:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 84, 4)))
	return g
f:
	f = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 80, 4)))
	return f
}
func Fn3936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, c, b, o, q, r, s, t, w, x, y, z, k, A, d, B i
	var g, h, C, D, E, e, f, F, G, H, J, l, j i
	_, _ = s, G
	n = m.G0
	c = n - 128
	m.G0 = c
	b = Fn3934(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	base.MemoryFill(m, c+12, i(0), i(116))
	if l2 != 0 {
		goto d
	}
	q = Fn3492(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	s = Fn3692(m, 64, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = l1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	x = Fn9564(m, w)
	a = m.M
	if base.B2i32(x == 0) == 0 {
		goto c
	}
	y = *I(p.Add(a, v(u(b))+4))
	Fn4800(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	A = *I(p.Add(a, v(u(b))+4))
	d = Fn4789(m, A, c+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d == -1 {
		f = k
		goto f
	}
	g = *I(p.Add(a, v(u(b))+4))
	h = 0
	if g == h {
		e = h
		goto b
	}
	if d < 0 {
		e = h
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if C <= d {
		e = 0
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+d<<2)), 0, 4)))
	e = E
b:
	f = e
f:
	F = *I(p.Add(a, v(u(b))+16))
	G = Fn9562(m, F)
	a = m.M
	if f == 0 {
		j = k
		goto e
	}
	H = Fn3937(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		goto g
	}
	l = 0
h:
	j = l
e:
	m.G0 = c + 128
	return j
c:
	j = 0
	goto e
a:
	return 0
g:
	l = f
	goto h
}
func Fn4072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var s, c, e, t, w, f, g, h, k, l, d, n, x, o, q, y i
	var z, r i
	var A, C, D, E j
	s = m.G0
	c = s - 48
	m.G0 = c
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = A
	e = l4 + 8
	C = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = C
	m.T0[l6].(func(*base.Module, i, i, i))(m, l4, l4, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		return
	}
	w = i(*B(p.Add(a, u(l4))))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	g = w ^ f
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(g)
	if l5 != 0 {
		h = g
	} else {
		h = f
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(h)
	k = i(u(l2) >> 3)
	l = l2 & 7
	if l == 0 {
		r = c + k
		D = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
		*J(p.Add(a, u(l4))) = D
		E = *J(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 8)))
		*J(p.Add(a, u(e))) = E
	} else {
		d = 0
		for {
			if d == 16 {
				break
			}
			n = c + k + d
			x = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
			o = 8
			q = 1
			y = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+q)), 0, 1))))
			z = i(u((x<<(uint(o)%32)|y)<<(uint(l)%32)) >> (uint(o) % 32))
			*B(p.Add(a, base.MemoryEA(m, v(u(l4+d)), 0, 1))) = b(z)
			d = d + q
			continue
			break
		}
	}
	m.G0 = c + 48
	return
}
func Fn4487(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w, x, y, z, A, B, C, D, E i
	_, _ = e, g
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn4029(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4)))
	e = Fn9541(m, d)
	a = m.M
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4)))
	g = Fn9541(m, f)
	a = m.M
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn4450(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+4))
	Fn4450(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Fn3734(m, n, 531579, 579)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	Fn3734(m, q, 531579, 581)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Fn3734(m, s, 531579, 582)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Fn3734(m, w, 531579, 583)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Fn3734(m, y, 531579, 584)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	Fn3734(m, A, 531579, 585)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	Fn3734(m, C, 531579, 586)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn3734(m, l0, 531579, 588)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn5484(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, n, g, o, q, r, s, t, w, x, y, z, d, A, h i
	var e, B, j, C, k, l, D, c, E i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	b = Fn5396(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	if b != 0 {
		goto d
	}
	return -1
a:
	return 0
d:
	g = Fn5397(m, l1, 1, f, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g != 1 {
		c = g
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i) i)(m, l1, l2, q)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = Fn5485(m, l1, w, -1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	*I(p.Add(a, u(b))) = 0
	z = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = z
	c = 1
b:
	Fn5392(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return c
c:
	d = Fn5409(m, l1, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		c = -1
		goto b
	}
	h = 0
	e = Fn5486(m, l1, h, d, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = e
	if e == 0 {
		l = h
		goto e
	}
	j = 1
	C = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(112), 4))), base.Ui32(j)))
	if 0 < C {
		goto f
	}
	k = -1
g:
	l = k
e:
	Fn4942(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = l
	goto b
f:
	k = j
	goto g
}
func Fn5563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var e, j, b, g, k, l, n, o, h, q, r, s, t, w, x, y i
	var c, z, A, B, f, C, D, E, d i
	_ = r
	e = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	g = Fn1124(m, l2, b+12, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if g < 0 {
		d = e
		goto b
	}
	l = *I(p.Add(a, v(u(b))+12))
	if l == 0 {
		d = e
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	if n != 0 {
		c = l1
		goto c
	}
	o = *I(p.Add(a, u(l1)))
	h = Fn2500(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	r = Fn2430(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = l1
c:
	if c != 0 {
		goto e
	}
	f = 0
f:
	C = *I(p.Add(a, v(u(b))+12))
	Fn3734(m, C, 522163, 81)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c == l1 {
		d = f
		goto b
	}
	Fn2603(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = f
b:
	m.G0 = b + 16
	return d
a:
	return 0
d:
	t = Fn2817(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn2612(m, l5, t, l6)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
	goto c
e:
	z = *I(p.Add(a, v(u(b))+12))
	A = Fn2624(m, z, g, l3, l4, c, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
	goto f
}
func Fn5895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, d, r, y, b, z, k, A, s, C, D, E, l, e, t, F i
	var f, G, H, J, w, n, g, x, K, h, L, N, O, c, P, Q i
	var o, R, q i
	j = 0
	if l1 == j {
		b = j
		goto c
	}
	d = l1
i:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if r == 0 {
		b = j
		goto c
	}
	y = Fn9471(m, 356095, r)
	a = m.M
	if y != 0 {
		goto j
	}
	b = d
c:
	if b == 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if z != 5 {
		goto d
	}
	k = 161
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if A&1 == 0 {
		c = k
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if s != C {
		c = k
		goto b
	}
	D = Fn3861(m, b, l0+32, s)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		c = k
		goto b
	}
d:
	l = 0
	if l1 == l {
		f = l
		goto e
	}
	e = l1
k:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if t == 0 {
		f = l
		goto e
	}
	F = Fn9471(m, 294356, t)
	a = m.M
	if F != 0 {
		goto l
	}
	f = e
e:
	if f == 0 {
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	H = Fn3848(m, f, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		goto f
	}
	c = 167
b:
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 521724, c, 132923)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 57, 104, o, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	q = o
g:
	return q
j:
	d = d + 20
	goto i
a:
	return 0
f:
	w = 1
	n = 0
	if l1 == n {
		h = n
		goto h
	}
	g = l1
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if x == 0 {
		h = n
		goto h
	}
	K = Fn9471(m, 293991, x)
	a = m.M
	if K != 0 {
		goto n
	}
	h = g
h:
	if h == 0 {
		q = w
		goto g
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	N = Fn3848(m, h, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		q = w
		goto g
	}
	c = 172
	goto b
l:
	e = e + 20
	goto k
n:
	g = g + 20
	goto m
}
func Fn5961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, d, e, f, l, n, g, o, h, j, q, k, r, s, b i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 624, 4)))
	if d == 0 {
		b = c
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 628, 4)))
	if e == 0 {
		b = c
		goto a
	}
	if u(l5) < 16 {
		b = c
		goto a
	}
	if l4 == 0 {
		b = c
		goto a
	}
	if l1 == 0 {
		b = c
		goto a
	}
	f = i(*B(p.Add(a, v(u(l0))+80)))
	if f&4 == 0 {
		b = c
		goto a
	}
	if u(l5) < 16777217 {
		goto d
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	Fn2573(m, 523201, 202, 232473)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	g = 0
	Fn2574(m, 57, 148, g, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	return 0
a:
	return b
d:
	h = l0 + 32
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 640, 4)))
	if j == 0 {
		goto e
	}
	m.T0[j].(func(*base.Module, i, i, i, i, i, i))(m, l4, l1, l5, d, e, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l5
	b = 1
	goto a
b:
	return 0
e:
	k = 1
	r = Fn4113(m, l0+624, h, l4, l1, l5, i(u(f)>>(uint(k)%32))&k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		b = c
		goto a
	}
	goto c
	goto c
}
func Fn6724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, k, l, b, n i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1719, 431289)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	f = Fn6368(m, l0, l1, l2, 912, 757083, 2283, 2284, l5, l6, 2285, 2286)
	g = m.ExcPending
	if g == 0 {
		return f
	}
a:
	return 0
c:
	if l4&2 == 0 {
		goto d
	}
	h = Fn6368(m, l0, l1, l2, 912, 757283, 2283, 2284, l5, l6, 2285, 2287)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return h
d:
	Fn2571(m)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 520283, 1719, 431289)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
}
func Fn6728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, k, l, b, n i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1720, 432876)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	f = Fn6368(m, l0, l1, l2, 912, 757083, 2283, 2297, l5, l6, 2285, 2286)
	g = m.ExcPending
	if g == 0 {
		return f
	}
a:
	return 0
c:
	if l4&2 == 0 {
		goto d
	}
	h = Fn6368(m, l0, l1, l2, 912, 757283, 2283, 2298, l5, l6, 2285, 2287)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return h
d:
	Fn2571(m)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 520283, 1720, 432876)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
}
func Fn7251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, H, B, l, an, n, J, K, o, L, N, ao, O, ap, P i
	var q, b, Q, R, S, c, d, T, U, C, r, aq, s, V, W, t i
	var X, Y, ar, Z, as, aa, w, D, ab, e, f, ac, E, ad, ae, af i
	var F, x, at, y, ag, ah, z, ai, aj, au, ak, av, al, A, G, g i
	var h, am i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if j == 0 {
		goto m
	}
	if k != 0 {
		goto n
	}
m:
	if j != 0 {
		goto o
	}
	H = base.B2i32(k != 0)
p:
	b = H
f:
	Q = 0
	R = base.B2i32(b == Q)
	if l2&3 == Q {
		am = R
		goto q
	}
	if l2&2 == 0 {
		goto g
	}
	S = 1
	c = *I(p.Add(a, v(u(l0))+20))
	d = *I(p.Add(a, v(u(l1))+20))
	T = base.B2i32(c != 0) & base.B2i32(d != 0)
	if T != 1 {
		goto h
	}
	if b != 0 {
		goto h
	}
	if c == 0 {
		goto r
	}
	if d != 0 {
		goto s
	}
r:
	if c != 0 {
		goto t
	}
	U = base.B2i32(d != 0)
u:
	D = U
i:
	g = base.B2i32(D == 0)
	h = S
a:
	am = h & g
q:
	return am
n:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	if B != 0 {
		goto v
	}
	l = 1
w:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if B != an {
		q = l
		goto b
	}
	n = *I(p.Add(a, v(u(j))+4))
	J = *I(p.Add(a, v(u(k))+4))
	if J < n {
		q = l
		goto b
	}
	if B != 0 {
		goto x
	}
	K = -1
y:
	if n < J {
		goto j
	}
	o = n<<2 + -4
	L = n + 1
z:
	N = L + -1
	if 1 <= N {
		goto A
	}
	b = 0
	goto f
o:
	H = -1
	goto p
v:
	l = -1
	goto w
b:
	b = q
	goto f
x:
	K = 1
	goto y
j:
	q = K
	goto b
A:
	ao = *I(p.Add(a, u(j)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(ao+o)), 0, 4)))
	ap = *I(p.Add(a, u(k)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(ap+o)), 0, 4)))
	if u(P) < u(O) {
		q = l
		goto b
	}
	if u(P) <= u(O) {
		o = o + -4
		L = N
		goto z
	}
	goto j
g:
	ab = 0
	if l2&1 == ab {
		g = R
		h = ab
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	ac = 0
	E = base.B2i32(e == 0) | base.B2i32(f == ac)
	ad = E & base.B2i32(b == ac)
	ae = E ^ 1
	if E != 0 {
		g = ad
		h = ae
		goto a
	}
	if b != 0 {
		g = ad
		h = ae
		goto a
	}
	if e == 0 {
		goto B
	}
	if f != 0 {
		goto C
	}
B:
	if e != 0 {
		goto D
	}
	af = base.B2i32(f != 0)
E:
	G = af
k:
	g = base.B2i32(G == 0)
	h = 1
	goto a
h:
	if T != 0 {
		g = 0
		h = S
		goto a
	}
	goto g
s:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if C != 0 {
		goto F
	}
	r = 1
G:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if C != aq {
		w = r
		goto c
	}
	s = *I(p.Add(a, v(u(c))+4))
	V = *I(p.Add(a, v(u(d))+4))
	if V < s {
		w = r
		goto c
	}
	if C != 0 {
		goto H
	}
	W = -1
I:
	if s < V {
		goto l
	}
	t = s<<2 + -4
	X = s + 1
J:
	Y = X + -1
	if 1 <= Y {
		goto K
	}
	D = 0
	goto i
t:
	U = -1
	goto u
F:
	r = -1
	goto G
c:
	D = w
	goto i
H:
	W = 1
	goto I
l:
	w = W
	goto c
K:
	ar = *I(p.Add(a, u(c)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(ar+t)), 0, 4)))
	as = *I(p.Add(a, u(d)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(as+t)), 0, 4)))
	if u(aa) < u(Z) {
		w = r
		goto c
	}
	if u(aa) <= u(Z) {
		t = t + -4
		X = Y
		goto J
	}
	goto l
C:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if F != 0 {
		goto L
	}
	x = 1
M:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if F != at {
		A = x
		goto d
	}
	y = *I(p.Add(a, v(u(e))+4))
	ag = *I(p.Add(a, v(u(f))+4))
	if ag < y {
		A = x
		goto d
	}
	if F != 0 {
		goto N
	}
	ah = -1
O:
	if y < ag {
		goto e
	}
	z = y<<2 + -4
	ai = y + 1
P:
	aj = ai + -1
	if 1 <= aj {
		goto Q
	}
	G = 0
	goto k
D:
	af = -1
	goto E
L:
	x = -1
	goto M
d:
	G = A
	goto k
N:
	ah = 1
	goto O
e:
	A = ah
	goto d
Q:
	au = *I(p.Add(a, u(e)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(au+z)), 0, 4)))
	av = *I(p.Add(a, u(f)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(av+z)), 0, 4)))
	if u(al) < u(ak) {
		A = x
		goto d
	}
	if u(al) <= u(ak) {
		z = z + -4
		ai = aj
		goto P
	}
	goto e
	goto e
}
func Fn7297(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, q, e, r, s, t, f, w, x, y, g, h, k, c, z i
	var d, A, l, B i
	var n j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn7296(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		l = 0
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	base.MemoryCopy(m, b, l0, i(120))
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	*I(p.Add(a, v(u(b))+4)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = n
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = Fn3449(m, e, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	f = 8
	w = Fn5715(m, b+f, l0+f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if y == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	h = 1
	if u(h) < u(g) {
		goto e
	}
	k = h
f:
	c = Fn3730(m, k, 521343, 130)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = c
	if c == 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+24))
	if d == 0 {
		goto c
	}
	if d == 0 {
		goto c
	}
	A = *I(p.Add(a, v(u(l0))+20))
	base.MemoryCopy(m, c, A, d)
c:
	l = b
d:
	return l
b:
	Fn7298(m, b)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		return 0
	}
a:
	return 0
e:
	k = g
	goto f
}
func Fn8317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var r, h, b, s, j, c, d, k, e, f, t, w, x, y, z, l i
	var n, g, o, q i
	r = m.G0
	h = 416
	b = r - h
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + h
	Fn8318(m, l0+8, b+16, b+12, l4, l5, l6)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(b))+12))
	if b+16 != j {
		goto b
	}
	q = l1
c:
	m.G0 = b + 416
	return q
a:
	return 0
b:
	c = l1
	d = b + 16
d:
	k = 0
	if c == k {
		g = k
		goto e
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if f != t {
		goto f
	}
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 52, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, c, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = y
g:
	if l == -1 {
		goto h
	}
	n = c
i:
	g = n
e:
	o = d + 4
	if o != j {
		c = g
		d = o
		goto d
	}
	q = g
	goto c
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = e
	*I(p.Add(a, v(u(c))+24)) = f + 4
	l = e
	goto g
h:
	n = 0
	goto i
}
func Fn8360(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, o, b, h, d, j, k, c, q, l, e, r, s, t, f, w i
	var x, y, g, z i
	n = m.G0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = o - b
	d = 1
	j = h << (uint(d) % 32)
	if u(d) < u(j) {
		goto d
	}
	k = d
e:
	if u(h) < 2147483647 {
		goto f
	}
	c = -1
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l != 3643 {
		goto h
	}
	e = Fn9055(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	*I(p.Add(a, u(l0))) = e
	if b == 0 {
		g = e
		goto c
	}
	m.T0[l].(func(*base.Module, i))(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto i
	}
	y = *I(p.Add(a, u(l0)))
	g = y
c:
	*I(p.Add(a, u(l1))) = g + (q - b)
	*I(p.Add(a, v(u(l0))+4)) = 3644
	z = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l2))) = z + c
	return
d:
	k = j
	goto e
f:
	c = k
	goto g
b:
	Fn7932(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	f = Fn9061(m, b, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	*I(p.Add(a, u(l0))) = f
	g = f
	goto c
a:
	return
i:
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, e, k, f, l, n, o, q, r, s, t, g, c, d, w, x i
	var y, z, A, C, D, E, F, G, H, I, h, J i
	if l1 != l2 {
		j = (l2 - l1) & 3
		if j != 0 {
			e = l4
			k = j
			f = l1
			for {
				l = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
				if l < 0 {
					n = l3
				} else {
					n = l
				}
				*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(n)
				o = 1
				q = e + o
				r = f + o
				s = k + -1
				if s != 0 {
					e = q
					k = s
					f = r
					continue
				}
				break
				break
			}
			t = q
			g = r
		} else {
			t = l4
			g = l1
		}
		if 4294967292 < u(l1-l2) {
			J = g
		} else {
			c = t
			d = g
			for {
				w = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
				if w < 0 {
					x = l3
				} else {
					x = w
				}
				*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(x)
				y = 1
				z = i(*S(p.Add(a, base.MemoryEA(m, v(u(d+y)), 0, 1))))
				if z < 0 {
					A = l3
				} else {
					A = z
				}
				*B(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 1))) = b(A)
				C = 2
				D = i(*S(p.Add(a, base.MemoryEA(m, v(u(d+C)), 0, 1))))
				if D < 0 {
					E = l3
				} else {
					E = D
				}
				*B(p.Add(a, base.MemoryEA(m, v(u(c+C)), 0, 1))) = b(E)
				F = 3
				G = i(*S(p.Add(a, base.MemoryEA(m, v(u(d+F)), 0, 1))))
				if G < 0 {
					H = l3
				} else {
					H = G
				}
				*B(p.Add(a, base.MemoryEA(m, v(u(c+F)), 0, 1))) = b(H)
				I = 4
				h = d + I
				if h != l2 {
					c = c + I
					d = h
					continue
				}
				break
				break
			}
			J = h
		}
		return J
	}
	return l1
}
func Fn9473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, b, q, aa, e, E, F, ab, f, G, g, H, K, h, L, d i
	var r, N, s, O, P, Q, t, w, R, x, S, k, T, c, l, y i
	var z, U, ac, V, W, X, A, C, ad, D, Y, n i
	var o j
	Z = m.G0
	b = Z - 32
	m.G0 = b
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if q == 0 {
		goto f
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if aa != 0 {
		goto g
	}
f:
	e = base.I32_extend8_s(q)
	E = e & 255
	if E == 0 {
		goto h
	}
	if l0&3 == 0 {
		d = l0
		goto b
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if F != 0 {
		goto i
	}
	l = l0
c:
	n = l
d:
	m.G0 = b + 32
	return n - l0
g:
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = o
	*J(p.Add(a, u(b))) = o
	y = l1 + 1
	z = q
j:
	U = b + i(u(z)>>3)&28
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	V = 1
	*I(p.Add(a, u(U))) = i(j(ac) | j(V<<(uint(z)%32)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if W != 0 {
		y = y + V
		z = W
		goto j
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if X == 0 {
		n = l0
		goto d
	}
	A = l0
	C = X
k:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(u(C)>>3)&28)), 0, 4)))
	if i(u(ad)>>(uint(C)%32))&1 != 0 {
		n = A
		goto d
	}
	D = A + 1
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if Y != 0 {
		A = D
		C = Y
		goto k
	}
	n = D
	goto d
a:
	l = c
	goto c
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	N = -2139062144
	if (16843008-r|r)&N != N {
		x = d
		goto e
	}
	s = d
	O = r
l:
	P = O ^ E*16843009
	Q = -2139062144
	if (16843008-P|P)&Q != Q {
		x = s
		goto e
	}
	t = s + 4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	R = -2139062144
	if (16843008-w|w)&R == R {
		s = t
		O = w
		goto l
	}
	x = t
e:
	S = x + -1
m:
	k = S + 1
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if T == 0 {
		c = k
		goto a
	}
	if T != e&255 {
		S = k
		goto m
	}
	c = k
	goto a
n:
	f = l0 + 1
	if f&3 != 0 {
		goto o
	}
	d = f
	goto b
h:
	ab = Fn9478(m, l0)
	a = m.M
	l = l0 + ab
	goto c
i:
	if F != e&255 {
		goto n
	}
	l = l0
	goto c
o:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if G == 0 {
		c = f
		goto a
	}
	if G == e&255 {
		c = f
		goto a
	}
	g = l0 + 2
	if g&3 == 0 {
		d = g
		goto b
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if H == 0 {
		c = g
		goto a
	}
	if H == e&255 {
		c = g
		goto a
	}
	K = 3
	h = l0 + K
	if h&K == 0 {
		d = h
		goto b
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if L == 0 {
		c = h
		goto a
	}
	if L == e&255 {
		c = h
		goto a
	}
	d = l0 + 4
	goto b
}
func Fn9879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	a := m.M
	var A, k, f, j, C, E, g, l, F, n, o, h, q, r, s, G i
	var t, J, b, K, L, N, O, P, w, Q, R, S, T, U, V, x i
	var W, X i
	var y, z, c, e d
	A = m.G0
	k = 16
	f = A - k
	m.G0 = f
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 2))))
	E = m.G0
	g = E - k
	m.G0 = g
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if l == 0 {
		goto d
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 584, 1))))
	if F != 0 {
		goto d
	}
	o = j + 4
f:
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if q == h {
		b = h
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if r == 0 {
		b = h
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	if s == 0 {
		b = h
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = C
	G = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	t = Fn16383(m, G, g+12)
	a = m.M
	if t == 0 {
		goto e
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	b = J
a:
	m.G0 = g + 16
	if b != 0 {
		goto g
	}
	e = d(-1)
b:
	m.G0 = f + 16
	return e
g:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 668, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 116, 4)))
	if N != 0 {
		goto h
	}
	w = 0
i:
	Q = *I(p.Add(a, u(l3)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 668, 4)))
	S = m.T0[R].(func(*base.Module, i) i)(m, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	U = Fn18756(m, b, w, S, l2, f+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if U != 0 {
		e = d(-1)
		goto b
	}
	y = d(0.001)
	z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(z, y) != 0 {
		goto j
	}
	c = z
k:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6936, 4)))
	if x == 0 {
		e = c
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if W == 0 {
		e = c
		goto b
	}
	Fn9885(m, l0, l3, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	e = c
	goto b
e:
	b = 0
	goto a
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if n == 0 {
		goto e
	}
	o = n + 248
	goto f
c:
	return d(0)
h:
	w = P
	goto i
j:
	c = y
	goto k
}
func Fn9948(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, n, o, q, r, c, s, t, w, d, x, y, z, A i
	var C, D, E, f, F, G, g, H, e, J, h i
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	switch j + -7 {
	case 0, 5:
		goto d
	default:
	case 3:
		goto e
	case 4:
		goto f
	}
	c = Fn9947(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	d = m.T0[w].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(y)
	z = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = z
	return d
f:
	q = Fn12999(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
e:
	n = Fn12998(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return n
d:
	k = Fn12997(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
a:
	return 0
b:
	A = m.G1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A+384)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8964, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 72, 4)))
	if E != 3 {
		goto g
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(f)
	if f != 0 {
		h = 0
		goto c
	}
	F = *I(p.Add(a, v(u(l0))+44))
	G = i(*B(p.Add(a, v(u(l0))+40)))
	if G != 1 {
		goto h
	}
	g = 0
	*I(p.Add(a, v(u(l0))+36)) = g
	*B(p.Add(a, v(u(l0))+40)) = b(g)
	H = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, H)
	a = m.M
h:
	e = 0
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+28)) = e
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = F
	return l0 + 24
c:
	return h
g:
	J = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(J)
	h = 0
	goto c
}
func Fn9998(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, s, e, f, t, w, c, x, h, d, k, l, n, y, g i
	var o, z, A, B, C, q, D i
	var E j
	_ = B
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(r) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	f = (l1*12 + 7) & -8
	if u(s-e) < u(f) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = e + f
	c = e
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	t = Fn52150(m, b, f)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		c = t
		goto c
	}
e:
	return 0
d:
	x = *I(p.Add(a, v(u(l0))+8))
	if x == 0 {
		goto f
	}
	h = 0
	d = h
	k = h
g:
	l = c + d
	n = 4
	y = *I(p.Add(a, v(u(l0))+4))
	g = y + d
	o = g + n
	E = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+n)), 0, 8))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 9731692
	*J(p.Add(a, u(o))) = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	q = k + 1
	D = *I(p.Add(a, v(u(l0))+8))
	if u(q) < u(D) {
		d = d + 12
		k = q
		goto g
	}
f:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn10089(m *base.Module, l0 int32) {
	a := m.M
	var f, d, g, h, k, l, c, n, o, q, r, s, t, w, x, y i
	var z, A, C, D, E, e, F, G, H i
	var K, L, N, O, P j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 224, 4)))
	m.T0[h].(func(*base.Module, i))(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 111, 1))))
	*B(p.Add(a, v(u(l0))+111)) = b(n)
	o = i(*B(p.Add(a, v(u(c))+105)))
	if o != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = 0
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8))) = 0
	z = i(*B(p.Add(a, v(u(l0))+132)))
	if z != 1 {
		goto c
	}
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 188, 4)))
	N = m.T0[C].(func(*base.Module, i) j)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if N == 0 {
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 192, 4)))
	O = m.T0[G].(func(*base.Module, i) j)(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	P = *J(p.Add(a, v(u(l0))+152))
	*J(p.Add(a, v(u(l0))+152)) = O | P
c:
	return
a:
	return
d:
	q = *I(p.Add(a, u(c)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 188, 4)))
	K = m.T0[r].(func(*base.Module, i) j)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = K
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 188, 4)))
	L = m.T0[w].(func(*base.Module, i) j)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 161, 1))) = b(y)
	goto b
}
func Fn10503(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, d, c, g, h, e, k, l, n, o, q, r, s, t, w, x i
	var y i
	var z j
	_ = n
	f = m.G0
	d = f - 16
	m.G0 = d
	c = Fn9646(m, d+4, 282067)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	e = Fn52206(m, 12, 16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if e == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9755492
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))) = b(base.B2i32(h != -1))
c:
	n = Fn28845(m, l1, c, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < w {
		goto e
	}
	x = *I(p.Add(a, u(c)))
	y = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
e:
	m.G0 = d + 16
	return
a:
	return
b:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < r {
		goto f
	}
	s = *I(p.Add(a, u(c)))
	t = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto a
}
func Fn10649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, c, d, e, o, q, f, r, s, t, w, x, g, y, h i
	var z, k, A i
	var C j
	l = 0
	n = m.G0
	c = n - 80
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(l)
	d = 36
	*I(p.Add(a, v(u(c))+24)) = d
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+12)) = c + 32
	e = c + 12
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 76, 4)))
	f = m.T0[q].(func(*base.Module, i, i, i) i)(m, l0, e, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f == 0 {
		h = 1
		goto b
	}
	s = Fn27276(m, f, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = s
b:
	z = i(*B(p.Add(a, v(u(c))+28)))
	if z != 1 {
		goto c
	}
	k = 0
	*I(p.Add(a, v(u(c))+24)) = k
	*B(p.Add(a, v(u(c))+28)) = b(k)
	A = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, A)
	a = m.M
c:
	m.G0 = c + 80
	return h
a:
	w = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if x != 1 {
		goto d
	}
	g = 0
	*I(p.Add(a, v(u(c))+24)) = g
	*B(p.Add(a, v(u(c))+28)) = b(g)
	y = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, y)
	a = m.M
d:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return 0
}
func Fn10666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, f, c, d, g, x, l, y, z, n, o, q, r, e, h, A i
	var C, s, t, w i
	if l2 == 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = j + l2
	c = j
	d = l1
	g = l2 + -1
c:
	x = *I(p.Add(a, base.MemoryEA(m, 36, 15060140, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+l)), 1, 1))))
	if y&8 != 0 {
		goto b
	}
	switch l + -43 {
	case 0, 5:
		goto b
	default:
	case 2:
		goto d
	}
	w = f - c
	if w == 0 {
		goto a
	}
	base.MemoryCopy(m, d, c, w)
a:
	return l2
d:
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(q)
	if c+q == f {
		goto a
	}
	r = g
	e = 1
e:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 1))))
	A = *I(p.Add(a, k[1]))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+A)), 1, 1))))
	if C&4 != 0 {
		goto f
	}
	s = h
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 1))) = b(s)
	t = r + -1
	if t != 0 {
		r = t
		e = e + 1
		goto e
	}
	goto a
b:
	z = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(z)
	n = 1
	o = c + n
	if o != f {
		c = o
		d = d + n
		g = g + -1
		goto c
	}
	goto a
f:
	s = 57 - h
	goto g
}
func Fn10810(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, d, s, f, t, w, x, y, z, g, h, k, c, l, n, e i
	var A i
	var o, q j
	r = m.G0
	d = r - 16
	m.G0 = d
	s = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(s+384)), 0, 4)))
	t = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6328, 1))) = b(t)
	w = *I(p.Add(a, v(u(f))+1764))
	x = Fn27291(m, l1, w, d, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = z
d:
	c = k
	q = 0
e:
	if c&16 == 0 {
		goto f
	}
	e = 1
a:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*U(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = u(q)
	m.G0 = d + 16
	return e
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	o = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	if o < 2147483648 {
		c = g
		q = o
		goto e
	}
	h = g | 2
	*I(p.Add(a, u(l2))) = h
	k = h
	goto d
b:
	return 0
f:
	l = 2
	if c&l != 0 {
		e = 3
		goto a
	}
	if c&1 != 0 {
		e = l
		goto a
	}
	if c&40 != 0 {
		goto g
	}
	n = 0
h:
	e = n
	goto a
g:
	n = 7
	goto h
}
func Fn11003(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, c, d, k, l i
	var n, e j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9766920
	f = 4
	base.MemoryCopy(m, l0+f, l1+f, i(140))
	*I(p.Add(a, u(l0))) = 9767332
	g = 152
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 4))) = h
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = n
	*I(p.Add(a, u(l0))) = 9774432
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+192)) = c
	d = 15060140
	*I(p.Add(a, v(u(l0))+188)) = d
	e = 0
	*J(p.Add(a, v(u(l0))+180)) = e
	*B(p.Add(a, v(u(l0))+176)) = b(c)
	*I(p.Add(a, v(u(l0))+172)) = c
	*I(p.Add(a, v(u(l0))+168)) = d
	*J(p.Add(a, v(u(l0))+160)) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+216)) = c
	*I(p.Add(a, v(u(l0))+212)) = d
	*J(p.Add(a, v(u(l0))+204)) = e
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 200, 1))))
	*B(p.Add(a, v(u(l0))+200)) = b(k)
	l = *I(p.Add(a, v(u(l1))+156))
	*I(p.Add(a, v(u(l0))+156)) = l
	return l0
}
func Fn11022(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var h, c, k, d, e, l, n, o, q, r, f, s, t, w, x, g i
	var y i
	var z, A j
	_, _ = n, z
	h = m.G0
	c = h - 32
	m.G0 = c
	z = Fn11023(m, l0, l2, c+28)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if d == 0 {
		goto b
	}
	e = 0
	*B(p.Add(a, v(u(c))+24)) = b(e)
	*I(p.Add(a, v(u(c))+20)) = -1
	*I(p.Add(a, v(u(c))+16)) = 15060140
	*I(p.Add(a, v(u(c))+12)) = e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(c))+8)) = l
	n = Fn28830(m, d, c+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	t = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, u(l1))) = t + w
	x = i(*B(p.Add(a, v(u(c))+24)))
	if x != 1 {
		goto b
	}
	g = 0
	*I(p.Add(a, v(u(c))+20)) = g
	*B(p.Add(a, v(u(c))+24)) = b(g)
	y = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, y)
	a = m.M
b:
	m.G0 = c + 32
	return base.B2i32(d == 0)
a:
	return 0
c:
	q = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if r != 1 {
		goto d
	}
	f = 0
	*I(p.Add(a, v(u(c))+20)) = f
	*B(p.Add(a, v(u(c))+24)) = b(f)
	s = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, s)
	a = m.M
d:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
}
func Fn11092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	y := m.M
	var d, e, f, g, h, j, l, n, o, q, r, s, b, z, t, A i
	var w, c, a, x i
	switch l0 + -245 {
	case 0, 4, 5, 6, 7, 10:
		x = 0
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 8, 9:
		goto j
	default:
	}
	switch l0 + -15 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
j:
	switch l0 {
	case 0:
		c = l1
		goto b
	case 1, 13:
		goto c
	case 2:
		goto m
	case 3, 4, 7, 10:
		goto d
	case 5, 8, 12:
		goto n
	case 6:
		goto o
	case 9, 11, 14:
		goto e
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
	default:
	}
	switch l0 + -244 {
	case 0:
		goto c
	case 1, 7, 11:
		goto u
	default:
	case 5:
		goto v
	case 6:
		goto w
	case 8:
		goto x
	case 9, 10:
		c = l1
		goto b
	}
o:
	c = 0
b:
	a = c
a:
	x = a
f:
	return x
g:
	h = 0
	j = l1 - base.B2i32(l2 != h) - base.B2i32(l1 != h)&(l3^1)
	l = 65
	if u(j) < u(l) {
		goto y
	}
	n = l
z:
	o = n - l2
	q = 9
	r = base.I32_div_s(o, q)
	s = -9
	b = 2
	z = *I(p.Add(y, base.MemoryEA(m, v(u((r*s+o)<<(uint(b)%32)+i(k[2]))), 0, 4)))
	t = base.I32_div_s(l2, q)
	A = *I(p.Add(y, base.MemoryEA(m, v(u((t*s+l2)<<(uint(b)%32)+i(k[2]))), 0, 4)))
	return z + (r+t)<<(uint(b)%32) + A
l:
	return i(u(l1)>>3) + base.B2i32(l1&7 != 0)
i:
	e = 8
	f = base.I32_div_s(l4+7, e)
	if 4 < u(f) {
		goto A
	}
	g = f
B:
	return g
h:
	if l4 < 256 {
		goto C
	}
	d = 2
D:
	return d
k:
	return l1
C:
	d = 1
	goto D
A:
	g = e
	goto B
y:
	n = j
	goto z
q:
	a = i(u(l1) >> 3)
	goto a
u:
	a = 12
	goto a
w:
	a = 11
	goto a
x:
	a = 10
	goto a
v:
	a = 9
	goto a
s:
	if 20 <= u(l1) {
		goto E
	}
	a = 5
	goto a
n:
	a = 8
	goto a
F:
	a = i(u(l1+-19)>>1) + 4
	goto a
d:
	a = 4
	goto a
r:
	if 20 <= u(l1) {
		goto F
	}
	goto d
G:
	a = i(u(l1+-10)>>1) + 3
	goto a
e:
	a = 3
	goto a
t:
	if 11 <= u(l1) {
		goto G
	}
	goto e
m:
	a = 2
	goto a
c:
	a = 1
	goto a
p:
	if u(l1) < 256 {
		goto H
	}
	w = 2
I:
	a = w + l1
	goto a
H:
	w = 1
	goto I
E:
	a = i(u(l1+-19)>>1) + 5
	goto a
}
func Fn11093(m *base.Module, l0 int32, l1 int32) int32 {
	var b, a i
	switch l0 {
	case 0:
		a = l1
		goto a
	case 1, 13:
		goto b
	case 2:
		goto e
	case 3, 4, 7, 10:
		goto c
	case 5, 8, 12:
		goto f
	case 6:
		goto g
	case 9, 11, 14:
		goto d
	case 15:
		goto h
	case 16:
		goto i
	case 17:
		goto j
	case 18:
		goto k
	case 19:
		goto l
	default:
	}
	switch l0 + -244 {
	case 0:
		goto b
	case 1, 7, 11:
		goto m
	default:
	case 5:
		goto n
	case 6:
		goto o
	case 8:
		goto p
	case 9, 10:
		a = l1
		goto a
	}
g:
	a = 0
a:
	return a
i:
	return i(u(l1) >> 3)
m:
	return 12
o:
	return 11
p:
	return 10
n:
	return 9
k:
	if 20 <= u(l1) {
		goto q
	}
	return 5
f:
	return 8
r:
	return i(u(l1+-19)>>1) + 4
c:
	return 4
j:
	if 20 <= u(l1) {
		goto r
	}
	goto c
s:
	return i(u(l1+-10)>>1) + 3
d:
	return 3
l:
	if 11 <= u(l1) {
		goto s
	}
	goto d
e:
	return 2
b:
	return 1
h:
	if u(l1) < 256 {
		goto t
	}
	b = 2
u:
	return b + l1
t:
	b = 1
	goto u
q:
	return i(u(l1+-19)>>1) + 5
}
func Fn11654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, d, q, e, r, s, f, t, g, w, x, y, z, A, C i
	var h, c i
	var k, l j
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+384)), 0, 4)))
	k = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 1432, 8)))
	if k&16777216 == 0 {
		goto b
	}
	e = 40
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 232, 4)))
	f = m.T0[s].(func(*base.Module, i, i, i) i)(m, d, l1, e|l2|i(u(base.I32_wrap_i64(k))>>19)&80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	*B(p.Add(a, v(u(l0))+106)) = b(f)
	if f == 0 {
		goto e
	}
	g = 1
	w = *I(p.Add(a, v(u(l0))+116))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 106, 1))))
	if y != 0 {
		c = g
		goto a
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 1))))
	if z&1 != 0 {
		c = g
		goto a
	}
	A = 0
	*B(p.Add(a, v(u(l0))+106)) = b(A)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, v(u(l1))+32)) = C
	return 0
b:
	e = 8
	goto c
d:
	return 0
a:
	return c
e:
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 8))) = l
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+20)), 0, 8))) = l
	c = h
	goto a
}
func Fn11796(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, g, b, h, e, d, k, l, n, o, q, r, s, t, w i
	var x, y i
	var z, A j
	_ = n
	f = m.G0
	c = f - 16
	m.G0 = c
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	if g == 0 {
		goto b
	}
	b = Fn9646(m, c+4, 285975)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 16
	d = Fn52206(m, e, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9823668
	z = j(*B(p.Add(a, v(u(l0))+104)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = z
	*I(p.Add(a, v(u(d))+4)) = 0
d:
	n = Fn28845(m, l1, b, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < w {
		goto b
	}
	x = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
b:
	m.G0 = c + 16
	return
a:
	return
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	q = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < r {
		goto f
	}
	s = *I(p.Add(a, u(b)))
	t = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
}
func Fn11875(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, g, b, h, e, d, k, l, n, o, q, r, s, t, w i
	var x, y i
	var z, A j
	_ = n
	f = m.G0
	c = f - 16
	m.G0 = c
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	if g == 0 {
		goto b
	}
	b = Fn9646(m, c+4, 285975)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 16
	d = Fn52206(m, e, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9823668
	z = j(*B(p.Add(a, v(u(l0))+104)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = z
	*I(p.Add(a, v(u(d))+4)) = 0
d:
	n = Fn28845(m, l1, b, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < w {
		goto b
	}
	x = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
b:
	m.G0 = c + 16
	return
a:
	return
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	q = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < r {
		goto f
	}
	s = *I(p.Add(a, u(b)))
	t = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
}
func Fn13944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, g, c, h, e, j, k, d, l, n, o, q, r, s i
	f = l4
	g = m.G0
	c = g - 32
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	if u(h-e) < 8 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = e + 8
	d = e
c:
	if d == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4))) = 2
	*I(p.Add(a, v(u(l5))+16)) = d
	Fn13929(m, l6, l5)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(f)
	*I(p.Add(a, v(u(c))+12)) = l3
	*I(p.Add(a, v(u(c))+8)) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 0
	n = *I(p.Add(a, v(u(l5))+16))
	*I(p.Add(a, v(u(c))+20)) = n + 4
	Fn13926(m, l6, c+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = 0
	*B(p.Add(a, v(u(c))+16)) = b(q)
	*I(p.Add(a, v(u(c))+12)) = l3
	*I(p.Add(a, v(u(c))+8)) = l1
	*J(p.Add(a, v(u(c))+24)) = 0
	r = *I(p.Add(a, v(u(l5))+16))
	*I(p.Add(a, v(u(c))+20)) = r
	Fn13926(m, l6, c+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = c + 32
	return
b:
	j = Fn52150(m, l0, 8)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto c
	}
a:
	return
}
func Fn13945(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, c, s, h, t, w, x, b, y, z, A, k, d, B, l, e i
	var C, n, f, o, q, D, g, E, F i
	var G j
	r = m.G0
	c = r - 32
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, u(l0)))
	t = base.I32_div_s(s-h, i(40))
	if u(l1) <= u(t) {
		goto a
	}
	if 107374183 <= u(l1) {
		goto c
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = base.I32_div_s(w-h, i(40))
	b = Fn13949(m, c+12, l1, x, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	A = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	d = A - k
	B = base.I32_div_s(d, i(-40))
	l = z + B*40
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, d)
d:
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(l0))) = l
	G = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*I(p.Add(a, v(u(b))+8)) = e
	C = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+4)) = G
	*I(p.Add(a, v(u(b))+12)) = C
	*I(p.Add(a, u(b))) = e
	n = *I(p.Add(a, v(u(b))+4))
	f = *I(p.Add(a, v(u(b))+8))
	if n == f {
		goto e
	}
	o = -40
	q = f - n + o
	D = base.I32_rem_u_s(q, i(40))
	*I(p.Add(a, v(u(b))+8)) = f + (D - q) + o
e:
	g = *I(p.Add(a, u(b)))
	if g == 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, g, E-g)
	a = m.M
a:
	m.G0 = c + 32
	return
c:
	Fn13951(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn14350(m *base.Module, l0 int32) {
	a := m.M
	var q, g, r, s, t, w, c, h, j, k, x, d, l, e, n, y i
	var z, A, C, f, o, D, E, F, G i
	_, _, _ = s, A, F
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 1))))
	if q != 1 {
		goto b
	}
	g = 0
	*I(p.Add(a, v(u(l0))+508)) = g
	*B(p.Add(a, v(u(l0))+512)) = b(g)
	r = *I(p.Add(a, v(u(l0))+496))
	Fn9058(m, r)
	a = m.M
	*J(p.Add(a, v(u(l0))+496)) = 0
b:
	s = Fn13942(m, l0+144)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+132))
	if w == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+132)) = 0
c:
	c = l0 + 84
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if h == 0 {
		goto d
	}
	j = 0
	*I(p.Add(a, u(c))) = j
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = j
	k = 18399584
	*I(p.Add(a, v(u(c))+8)) = k
	*I(p.Add(a, v(u(c))+4)) = k
	x = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+12)) = x
	d = h
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9058(m, d)
	a = m.M
	if l != 0 {
		d = l
		goto e
	}
d:
	e = *I(p.Add(a, v(u(l0))+80))
	n = 0
	*I(p.Add(a, v(u(l0))+80)) = n
	if e == n {
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	f = *I(p.Add(a, v(u(l0))+76))
	o = 0
	*I(p.Add(a, v(u(l0))+76)) = o
	if f == o {
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
g:
	Fn9018(m, l0, 552)
	a = m.M
	return
a:
	return
}
func Fn14656(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, b, h, j, k, f, g, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if c == e {
		} else {
			b = e + -12
			for {
				h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b+11)), 0, 1))))
				if -1 < h {
				} else {
					j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
					k = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
					Fn9018(m, j, k&2147483647)
					a = m.M
				}
				if b != c {
					b = b + -12
					continue
				}
				break
				break
			}
		}
		*I(p.Add(a, v(u(d))+4)) = c
		f = *I(p.Add(a, u(l0)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
		Fn9018(m, g, l-g)
		a = m.M
	}
	return
}
func Fn15098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, k, c, l, n, o, e, f, d, w, x, q, y, r, z i
	var s, t i
	var A j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	h = l1 + 4
	e = h
	f = h
a:
	d = Fn9012(m, 24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	*I(p.Add(a, v(u(d))+8)) = e
	x = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if q == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = q
e:
	y = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, y, d)
	a = m.M
	r = 1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = z + r
	s = d
	t = r
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(t)
	*I(p.Add(a, u(l0))) = s
	return
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(l) <= u(k) {
		goto g
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
		goto b
	}
	e = c
	f = c
	goto a
h:
	e = c
	f = c + 4
	goto a
g:
	if !(u(l) < u(k)) {
		s = c
		t = 0
		goto f
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto b
	}
	goto h
d:
	return
}
func Fn15252(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, e, g, k, l, f, n, o, q, r, c, s, d, t, w, x i
	var y, z, A, C, D, E, F, G, H, J, K, L, N, O, P, Q i
	var R, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, am, an i
	var ao, ap j
	h = m.G0
	e = h - 80
	m.G0 = e
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 840, 4)))
	l = *I(p.Add(a, v(u(g))+836))
	f = l
b:
	if f == k {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	c = Fn15509(m, e+4, n, o, q, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	d = Fn15512(m, e+40, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 76, 1))) = b(w)
	Fn15253(m, l1, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < W {
		goto f
	}
	X = *I(p.Add(a, v(u(d))+24))
	Y = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, X, Y&2147483647)
	a = m.M
f:
	Z = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < Z {
		goto g
	}
	aa = *I(p.Add(a, v(u(d))+12))
	ab = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
g:
	ac = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < ac {
		goto h
	}
	ad = *I(p.Add(a, u(d)))
	ae = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
h:
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < af {
		goto i
	}
	ag = *I(p.Add(a, v(u(c))+24))
	ah = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, ag, ah&2147483647)
	a = m.M
i:
	ai = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < ai {
		goto j
	}
	aj = *I(p.Add(a, v(u(c))+12))
	ak = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
j:
	al = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < al {
		goto k
	}
	am = *I(p.Add(a, u(c)))
	an = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, am, an&2147483647)
	a = m.M
k:
	f = f + 16
	goto b
c:
	m.G0 = e + 80
	return
a:
	K = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < L {
		goto l
	}
	N = *I(p.Add(a, v(u(c))+24))
	O = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, N, O&2147483647)
	a = m.M
l:
	P = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < P {
		goto m
	}
	Q = *I(p.Add(a, v(u(c))+12))
	R = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, Q, R&2147483647)
	a = m.M
m:
	T = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < T {
		goto n
	}
	U = *I(p.Add(a, u(c)))
	V = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, U, V&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
d:
	return
e:
	y = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < z {
		goto o
	}
	A = *I(p.Add(a, v(u(d))+24))
	C = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, A, C&2147483647)
	a = m.M
o:
	D = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < D {
		goto p
	}
	E = *I(p.Add(a, v(u(d))+12))
	F = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, E, F&2147483647)
	a = m.M
p:
	G = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < G {
		goto q
	}
	H = *I(p.Add(a, u(d)))
	J = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, H, J&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto a
}
func Fn15983(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, h, d, c, j, g, b, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, e i
	f = 0
	h = m.G0
	d = h - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = f
	c = Fn1365(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		e = f
		goto c
	}
	g = 0
	b = Fn3357(m, 6, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	Fn1363(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = g
c:
	m.G0 = d + 16
	return e
a:
	return 0
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = Fn1373(m, c, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 1 {
		goto b
	}
	r = Fn3285(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r < 1 {
		goto b
	}
	t = *I(p.Add(a, u(l0)))
	w = Fn4645(m, b, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w < 1 {
		goto b
	}
	y = Fn4646(m, b, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 1 {
		goto b
	}
	A = Fn3289(m, b, d+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if 0 < A {
		goto e
	}
b:
	Fn1363(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn3351(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = 0
	goto c
e:
	Fn1363(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn3351(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(d))+12))
	e = G
	goto c
}
func Fn15987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, s, d, b, e, t, E, f, h, w, g, j, k, F, G i
	var l, n, o, x, y, z, A, C, q, r i
	_ = F
	D = m.G0
	c = D - 80
	m.G0 = c
	s = -1
	if 256 < u(l3) {
		r = s
		goto a
	}
	if l1 == 0 {
		g = l0
		j = l0
		goto b
	}
	d = l0
	b = l0
	e = 0
	t = l1
e:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if E != 36 {
		f = d
		h = e
		goto c
	}
	switch e + -1 {
	case 0:
		goto f
	case 1:
		g = d
		j = b
		goto b
	default:
		f = d
		h = e + 1
	}
c:
	w = t + -1
	if w != 0 {
		d = f
		b = b + 1
		e = h
		t = w
		goto e
	}
	g = f
	j = l0 + l1
b:
	if j-g == 20 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 1
	r = s
a:
	m.G0 = c + 80
	return r
f:
	f = b + 1
	h = 2
	goto c
g:
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = k
	F = Fn52327(m, c, 79, l2, l3, g, k, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto h
	}
	l = 0
	if l1 == l {
		q = l
		goto d
	}
	n = l0
	o = c
	x = l1
i:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if y != z {
		goto j
	}
	A = 1
	C = x + -1
	if C != 0 {
		n = n + A
		o = o + A
		x = C
		goto i
	}
	q = l
d:
	r = q
	goto a
h:
	return 0
j:
	q = y - z
	goto d
}
func Fn16024(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, l, e, g, h, k, n i
	var d, o, q, r j
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 741, 1))) = b(f)
	*I(p.Add(a, v(u(l0))+32)) = f
	*I(p.Add(a, u(l0))) = l1
	base.MemoryFill(m, l0+744, i(0), i(56))
	base.MemoryFill(m, l0+824, i(0), i(52))
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 920, 4))) = c
	*B(p.Add(a, v(u(l0))+884)) = b(c)
	*J(p.Add(a, v(u(l0))+876)) = 4294967295
	d = 0
	*J(p.Add(a, v(u(l0))+888)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+896)), 0, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+904)), 0, 1))) = b(c)
	*J(p.Add(a, v(u(l0))+908)) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+916)), 0, 1))) = b(c)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 928, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+28)) = c
	l = m.G0
	e = l - 32
	g = e + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = d
	h = e + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = d
	o = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 0, 8))) = o
	q = *J(p.Add(a, u(g)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = q
	r = *J(p.Add(a, u(h)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = r
	switch l1 + -1 {
	case 0:
		goto b
	case 1:
		k = 17704260
		goto a
	default:
	}
c:
	return l0
a:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 932, 4))) = n
	goto c
b:
	k = 17704264
	goto a
}
func Fn16210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var t, h, d, e, w, x, j, k, b, f, l, y, z, n, g, c i
	var o, A, B, q, r, C, s i
	if l1 < 1 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	h = t - l2
	d = 0
	e = l0 + 52
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if x != h {
		goto d
	}
	j = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = j
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = j
	return d
b:
	return -1
e:
	b = l0
	f = 0
f:
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if y == l {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	n = 0
	g = n
	c = z + 14
	o = n
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+-10)), 0, 4)))
	if A != h {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = g
	return f
d:
	k = d + 1
	if l1 != k {
		d = k
		e = e + 112
		goto c
	}
	goto e
a:
	s = f + 1
	if s != l1 {
		b = b + 112
		f = s
		goto f
	}
	goto b
h:
	B = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	q = o + B
	*I(p.Add(a, u(l4))) = q
	r = g + 1
	C = *I(p.Add(a, v(u(b))+12))
	if u(r) < u(C) {
		g = r
		c = c + 24
		o = q
		goto g
	}
	goto a
	goto a
}
func Fn16218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e, f, A, g, C, h, n, o, j, q, k, r, D i
	var E, s, F, t, l, w, x, y, z i
	if l2 == 0 {
		goto a
	}
	b = l0
	c = l1
	d = l3
d:
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+14)), 0, 2))))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+18)), 0, 2))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+21)), 0, 1))))
	if A == 0 {
		j = c
		q = e
		k = d
		goto b
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if g == C {
		goto e
	}
	if f&128 != 0 {
		goto f
	}
	h = 1
g:
	if g != 0 {
		goto h
	}
	n = h
i:
	return n
a:
	return 0
j:
	if f&128 != 0 {
		goto k
	}
	z = 1
l:
	return z
m:
	if f&128 != 0 {
		goto n
	}
	y = -1
o:
	return y
c:
	x = t + l
	if u(l1+l2) <= u(x) {
		goto a
	}
	b = b + 24
	c = x
	d = w + l
	goto d
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 200, 4)))
	s = m.T0[E].(func(*base.Module, i, i, i) i)(m, r, j, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto p
	}
	if s < 0 {
		goto m
	}
	if s != 0 {
		goto j
	}
	t = j
	l = q
	w = k
	goto c
e:
	if g != 0 {
		t = c
		l = e
		w = d
		goto c
	}
	o = 1
	j = c + o
	q = e + -1
	k = d + o
	goto b
f:
	h = -1
	goto g
h:
	n = 0 - h
	goto i
p:
	return 0
n:
	y = 1
	goto o
k:
	z = -1
	goto l
}
func Fn18095(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	c := m.M
	var e, h, a, k, l, n, f, o, g, q i
	var d, r j
	e = 0
	h = m.G0
	a = h - 64
	m.G0 = a
	*B(p.Add(c, base.MemoryEA(m, v(u(a+40)), 0, 1))) = b(e)
	*B(p.Add(c, base.MemoryEA(m, v(u(a+52)), 0, 1))) = b(e)
	d = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a+16)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+21)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 32, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 44, 8))) = d
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 60, 4))) = e
	*B(p.Add(c, v(u(a))+56)) = b(e)
	*J(p.Add(c, v(u(a))+8)) = d
	k = Fn18096(m, l0, l1, l1+base.I32_wrap_i64(l2), a+8, 0)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		n = i(m.ExcTag)
		r = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = a
		f = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 4)))
		if f == 0 {
		} else {
			*I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4))) = f
			o = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 4)))
			Fn9018(m, f, o-f)
			c = m.M
		}
		{
			m.ExcTag = u(n)
			m.ExcVals[0] = v(r)
			m.ExcPending = 1
		}
		return 0
	}
	g = *I(p.Add(c, v(u(a))+8))
	if g == 0 {
	} else {
		*I(p.Add(c, v(u(a))+12)) = g
		q = *I(p.Add(c, v(u(a))+16))
		Fn9018(m, g, q-g)
		c = m.M
	}
	m.G0 = a + 64
	return k
}
func Fn18362(m *base.Module, l0 int32) {
	a := m.M
	var g, c, h, j, d, k, l, e, n, o, f, q i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10054720
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))))
	if g != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+212)) = c
		*B(p.Add(a, v(u(l0))+216)) = b(c)
		h = *I(p.Add(a, v(u(l0))+200))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+200)) = 0
	}
	j = i(*B(p.Add(a, v(u(l0))+196)))
	if j != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+192)) = d
		*B(p.Add(a, v(u(l0))+196)) = b(d)
		k = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, k)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	l = i(*B(p.Add(a, v(u(l0))+176)))
	if l != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+172)) = e
		*B(p.Add(a, v(u(l0))+176)) = b(e)
		n = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, n)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	o = i(*B(p.Add(a, v(u(l0))+40)))
	if o != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l0))+36)) = f
		*B(p.Add(a, v(u(l0))+40)) = b(f)
		q = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, q)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn18634(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, c, o, g, q, d, r, s, t, w, x, y, h, z, A, B i
	var e, f, b i
	var k, l, C, D, E j
	n = m.G0
	c = n - 16
	m.G0 = c
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	if k == l {
		b = -1
		goto a
	}
	C = *J(p.Add(a, v(u(l0))+48))
	if k != C {
		goto c
	}
	g = 1
	q = *I(p.Add(a, v(u(l0))+56))
	d = q + g
	*I(p.Add(a, v(u(l0))+56)) = d
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1480, 4)))
	if u(d) <= u(s) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = d
	Fn52178(m, 3636, 0, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	b = g
a:
	m.G0 = c + 16
	return b
c:
	w = *I(p.Add(a, v(u(l0))+8))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	y = *I(p.Add(a, v(u(l0))+16))
	h = Fn14704(m, x, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if h == 0 {
		goto e
	}
	A = Fn18612(m, l0, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	b = A
	goto a
d:
	*J(p.Add(a, v(u(l0))+48)) = l
	goto c
b:
	return 0
e:
	D = *J(p.Add(a, v(u(l0))+40))
	*J(p.Add(a, v(u(l0))+40)) = D + 1
	e = 0
	f = *I(p.Add(a, v(u(l0))+32))
	if f == e {
		b = e
		goto a
	}
	E = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(f))) = E + 1
	b = e
	goto a
}
func Fn18661(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, o, f, q, c, r, d, g, h, k, s, t, w, x, y, l i
	var z i
	var A, C, D, n, E, F, G, e j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	A = base.I64_extend_i32_u(o)
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	f = base.I32_wrap_i64(j(v(C) >> 32))
	if o < 0 {
		goto c
	}
	d = b + 1
	e = A & 255
a:
	if f != base.I32_wrap_i64(e) {
		z = 0
		goto d
	}
	g = 0
	if f == g {
		l = g
		goto b
	}
	h = base.I32_wrap_i64(C)
	k = d
	s = f
e:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if t != w {
		goto f
	}
	x = 1
	y = s + -1
	if y != 0 {
		h = h + x
		k = k + x
		s = y
		goto e
	}
	l = g
b:
	z = base.B2i32(l == 0)
d:
	return z
c:
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	D = base.I64_extend_i32_u(q)&255<<7 | A&127
	if -1 < q {
		goto g
	}
	c = b + 3
	n = 14
	E = D
h:
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+-1)), 0, 1))))
	F = (base.I64_extend_i32_u(r)&255+-1)<<(uint(n)%64) + E
	if 0 <= r {
		d = c
		e = F
		goto a
	}
	G = n + 7
	if G != 70 {
		c = c + 1
		n = G
		E = F
		goto h
	}
	d = 0
	e = 0
	goto a
g:
	d = b + 2
	e = D
	goto a
f:
	l = t - w
	goto b
}
func Fn18716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r d
	var s, t j
	var w, x, g, c, y, h, z, A, k, e, C, l, E, F, n, f i
	var G, o, H i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10109040
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l1
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(l0))+8)) = q
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(l0))+16)) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(a, v(u(l0))+24)) = s
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = t
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 68, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 1))) = b(w)
	x = *I(p.Add(a, v(u(l2))+44))
	g = *I(p.Add(a, v(u(l2))+48))
	c = Fn52155(m, l1, x, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+44)) = c
	if c != 0 {
		goto c
	}
	h = 0
d:
	*I(p.Add(a, v(u(l0))+48)) = h
	if c == 0 {
		goto b
	}
	z = *I(p.Add(a, v(u(l0))+32))
	A = *I(p.Add(a, v(u(l2))+52))
	k = *I(p.Add(a, v(u(l2))+56))
	e = Fn52155(m, z, A, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+52)) = e
	if e != 0 {
		goto e
	}
	l = 0
f:
	*I(p.Add(a, v(u(l0))+56)) = l
	if e == 0 {
		goto b
	}
	E = *I(p.Add(a, v(u(l0))+32))
	F = *I(p.Add(a, v(u(l2))+60))
	n = *I(p.Add(a, v(u(l2))+64))
	f = Fn52155(m, E, F, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+60)) = f
	if f != 0 {
		goto g
	}
	o = 0
h:
	*I(p.Add(a, v(u(l0))+64)) = o
	if f != 0 {
		goto i
	}
b:
	H = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(H)
i:
	return l0
a:
	return 0
c:
	h = g
	goto d
e:
	l = k
	goto f
g:
	o = n
	goto h
}
func Fn18997(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var aa, z, f, ab, A, ac, g, h, k, C, E, ad, l, n, c, F i
	var ae, af, ag, ah, ai, aj, ak, al, am, G, an, ao, ap, aq, ar, as i
	var at, au, av, aw, H, ax, ay, az, b, K, L, aA, aB, N, aC, O i
	var aD, aE, aF, P, aG, aH i
	var o, q, aI, aJ, Q, R, S, r, aK, aL, T, V, W, s, e, aM j
	var X, aN, aO, aP j
	var t, aQ, w, aR, Y, Z, x, y d
	_, _, _ = ad, aD, aG
	aa = m.G0
	z = aa - 16
	m.G0 = z
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	A = f + ab*96
	if A == f {
		c = f
		goto e
	}
	ac = base.I32_div_s(A-f, i(96))
	o = Fn65705(m, l1)
	a = m.M
	g = f
	h = ac
f:
	k = i(u(h) >> 1)
	C = 96
	E = g + k*C
	q = Fn65705(m, E+40)
	a = m.M
	ad = base.B2i32(o < q)
	if o < q {
		goto g
	}
	l = E + C
h:
	if o < q {
		goto i
	}
	n = h + (k ^ -1)
j:
	if n != 0 {
		g = l
		h = n
		goto f
	}
	c = l
e:
	F = *I(p.Add(a, v(u(l0))+76))
	ae = *I(p.Add(a, v(u(l0))+80))
	if c != F+ae*96 {
		goto k
	}
	y = d(0)
a:
	m.G0 = z + 16
	return y
k:
	t = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	if c == F {
		w = t
		goto l
	}
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(c+-16)), 0, 8)))
	w = base.F64_sub(t, aQ)
l:
	aR = *D(p.Add(a, v(u(l0))+16))
	Y = base.F64_sub(base.F64_sub(d(1), aR), t)
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch af {
	case 0:
		goto m
	case 1, 3:
		goto n
	case 2:
		goto o
	default:
		S = 0
	}
p:
	r = S
b:
	ap = *I(p.Add(a, v(u(c))+32))
	switch ap {
	case 0:
		goto q
	case 1, 3:
		goto r
	case 2:
		goto s
	default:
		W = 0
	}
t:
	s = W
c:
	if s <= r {
		goto u
	}
	y = base.F64_add(w, Y)
	goto a
g:
	l = g
	goto h
i:
	n = k
	goto j
u:
	az = m.G0
	b = az - 160
	m.G0 = b
	base.MemoryCopy(m, b+120, c, i(40))
	K = 40
	base.MemoryCopy(m, b+80, c+K, K)
	L = 40
	base.MemoryCopy(m, b+L, l1, L)
	aA = *I(p.Add(a, v(u(l1))+32))
	if aA == 0 {
		goto v
	}
	aB = *I(p.Add(a, v(u(c))+32))
	if aB != 0 {
		goto w
	}
v:
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 8))) = e
	*J(p.Add(a, v(u(b))+132)) = e
	*J(p.Add(a, v(u(b))+92)) = e
	*J(p.Add(a, v(u(b))+52)) = e
	*J(p.Add(a, v(u(b))+100)) = e
	*J(p.Add(a, v(u(b))+60)) = e
w:
	aM = Fn65705(m, b+40)
	a = m.M
	X = Fn65705(m, b+120)
	a = m.M
	if X <= aM {
		goto x
	}
	x = d(0)
d:
	m.G0 = b + 160
	y = base.F64_add(base.F64_mul(base.F64_sub(d(1), x), w), Y)
	goto a
o:
	aj = *I(p.Add(a, v(u(l1))+20))
	ak = *I(p.Add(a, v(u(l1))+16))
	al = *I(p.Add(a, v(u(l1))+8))
	am = *I(p.Add(a, v(u(l1))+4))
	if am != 0 {
		goto y
	}
	G = al * 24
z:
	an = *I(p.Add(a, v(u(l1))+12))
	aJ = j(*U(p.Add(a, v(u(l1))+24)))
	Q = base.I64_extend_i32_s(aj|ak<<6|(G+an)<<12)<<24 + aJ
	ao = i(*B(p.Add(a, v(u(l1))+28)))
	if ao != 0 {
		goto A
	}
	R = Q
B:
	S = R
	goto p
n:
	aI = Fn65699(m, l1)
	a = m.M
	r = aI
	goto b
m:
	ag = *I(p.Add(a, u(l1)))
	ah = *I(p.Add(a, v(u(l1))+4))
	ai = *I(p.Add(a, v(u(l1))+8))
	r = base.I64_extend_i32_u((ag*13+ah)<<5|ai) << 41
	goto b
y:
	G = 0
	goto z
A:
	R = 0 - Q
	goto B
s:
	at = *I(p.Add(a, v(u(c))+20))
	au = *I(p.Add(a, v(u(c))+16))
	av = *I(p.Add(a, v(u(c))+8))
	aw = *I(p.Add(a, v(u(c))+4))
	if aw != 0 {
		goto C
	}
	H = av * 24
D:
	ax = *I(p.Add(a, v(u(c))+12))
	aL = j(*U(p.Add(a, v(u(c))+24)))
	T = base.I64_extend_i32_s(at|au<<6|(H+ax)<<12)<<24 + aL
	ay = i(*B(p.Add(a, v(u(c))+28)))
	if ay != 0 {
		goto E
	}
	V = T
F:
	W = V
	goto t
r:
	aK = Fn65699(m, c)
	a = m.M
	s = aK
	goto c
q:
	aq = *I(p.Add(a, u(c)))
	ar = *I(p.Add(a, v(u(c))+4))
	as = *I(p.Add(a, v(u(c))+8))
	s = base.I64_extend_i32_u((aq*13+ar)<<5|as) << 41
	goto c
C:
	H = 0
	goto D
E:
	V = 0 - T
	goto F
x:
	aN = Fn65705(m, b+80)
	a = m.M
	if aN == X {
		x = d(1)
		goto d
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 148, 1))))
	aC = i(*B(p.Add(a, v(u(b))+108)))
	if N == aC {
		goto G
	}
	O = -1
H:
	aD = Fn65711(m, b+120, b+80, O, b+32, b+28)
	a = m.M
	aO = *J(p.Add(a, v(u(b))+32))
	aE = *I(p.Add(a, v(u(b))+28))
	aF = i(*B(p.Add(a, v(u(b))+68)))
	if N == aF {
		goto I
	}
	P = -1
J:
	aG = Fn65711(m, b+120, b+40, P, b+16, b+12)
	a = m.M
	aH = *I(p.Add(a, v(u(b))+12))
	Z = d(1e+06)
	aP = *J(p.Add(a, v(u(b))+16))
	x = base.F64_div(base.F64_add(base.F64_div(base.F64_convert_i32_s(aH), Z), base.F64_convert_i64_s(aP)), base.F64_add(base.F64_div(base.F64_convert_i32_s(aE), Z), base.F64_convert_i64_s(aO)))
	goto d
G:
	O = 1
	goto H
I:
	P = 1
	goto J
}
func Fn19259(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, g, c, q, r, s, t, w, x, j, y, k, z, A, e, f i
	var C, E, F, G, J, K, L, N, O, P, Q, l, R, S, n i
	var T d
	_, _ = z, K
	o = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 2))) = h(o)
	g = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4)))
	if q != 0 {
		n = 0
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	t = i(*B(p.Add(a, v(u(l0))+16)))
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 468, 4)))
	j = m.T0[x].(func(*base.Module, i, i, i) i)(m, c, s, t)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	k = 0
	*I(p.Add(a, v(u(c))+260)) = k
	*B(p.Add(a, v(u(c))+177)) = b(k)
	z = Fn25295(m, g, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 1
b:
	return n
c:
	e = 0
	*I(p.Add(a, v(u(c))+260)) = e
	*B(p.Add(a, v(u(c))+177)) = b(e)
	*I(p.Add(a, v(u(c))+288)) = 1
	f = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 4)))
	E = *I(p.Add(a, v(u(l0))+12))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+F*112)), 6, 1))))
	if G&8 == e {
		l = f
		goto d
	}
	J = *I(p.Add(a, v(u(f))+4))
	K = Fn14790(m, J, 52)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l0))+8))
	Fn28157(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 1
	*B(p.Add(a, v(u(l0))+37)) = b(P)
	Q = *I(p.Add(a, v(u(l0))+8))
	l = Q
d:
	T = *D(p.Add(a, v(u(l0))+24))
	R = Fn25242(m, l, T)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		n = R
		goto b
	}
a:
	return 0
}
func Fn19262(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, g, c, q, r, s, t, w, x, j, y, k, z, A, e, f i
	var C, E, F, G, J, K, L, N, O, P, Q, l, R, S, n i
	var T d
	_, _ = z, K
	o = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 2))) = h(o)
	g = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4)))
	if q != 0 {
		n = 0
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	t = i(*B(p.Add(a, v(u(l0))+16)))
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 468, 4)))
	j = m.T0[x].(func(*base.Module, i, i, i) i)(m, c, s, t)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	k = 0
	*I(p.Add(a, v(u(c))+260)) = k
	*B(p.Add(a, v(u(c))+177)) = b(k)
	z = Fn25295(m, g, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 1
b:
	return n
c:
	e = 0
	*I(p.Add(a, v(u(c))+260)) = e
	*B(p.Add(a, v(u(c))+177)) = b(e)
	*I(p.Add(a, v(u(c))+288)) = 1
	f = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 4)))
	E = *I(p.Add(a, v(u(l0))+12))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+F*112)), 6, 1))))
	if G&8 == e {
		l = f
		goto d
	}
	J = *I(p.Add(a, v(u(f))+4))
	K = Fn14790(m, J, 52)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l0))+8))
	Fn28157(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 1
	*B(p.Add(a, v(u(l0))+37)) = b(P)
	Q = *I(p.Add(a, v(u(l0))+8))
	l = Q
d:
	T = *D(p.Add(a, v(u(l0))+24))
	R = Fn25242(m, l, T)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		n = R
		goto b
	}
a:
	return 0
}
func Fn19285(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, r, s, f, g, t, w, h, x, c, k, l, y, z, A, d i
	var e, B, C, D, n, o, q i
	var E j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	r = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if b == s {
		q = -1
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
		if f == 0 {
		} else {
			g = *I(p.Add(a, v(u(l0))+16))
			t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
			w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
			h = 2
			x = *I(p.Add(a, base.MemoryEA(m, v(u(t+w<<(uint(h)%32)+i(u(b)>>6)&67108860)), 0, 4)))
			c = *I(p.Add(a, base.MemoryEA(m, v(u(x+b&255<<(uint(h)%32))), 0, 4)))
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
			if k == l {
			} else {
				y = *I(p.Add(a, u(c)))
				z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
				A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
				d = k
				e = A
				for {
					B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
					C = *I(p.Add(a, base.MemoryEA(m, v(u(y+z<<2+i(u(d)>>6)&67108860)), 0, 4)))
					D = *I(p.Add(a, base.MemoryEA(m, v(u(C+d&255<<2)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(B)), 120, 4))) = D
					n = d + 1
					if l != n {
						d = n
						e = e + 4
						continue
					}
					break
					break
				}
			}
		}
		*I(p.Add(a, v(u(l0))+20)) = b + 1
		o = *I(p.Add(a, v(u(l0))+8))
		E = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
		*J(p.Add(a, u(o))) = E + 1
		q = 0
	}
	return q
}
func Fn20148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, h, k, l, d, n, o, q, r, s, t, w, x, e i
	var y, z, A, c i
	var C j
	f = m.G0
	b = f - 16
	m.G0 = b
	g = Fn20144(m, l0, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if u(k) < 5 {
		goto d
	}
	l = *I(p.Add(a, v(u(l0))+116))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 188, 4)))
	C = m.T0[o].(func(*base.Module, i) j)(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if C == 0 {
		goto d
	}
	c = 0
b:
	m.G0 = b + 16
	return c
c:
	c = 1
	goto b
a:
	return 0
d:
	Fn20149(m, b+8, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+384)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8964, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 72, 4)))
	if x == 3 {
		c = 1
		goto b
	}
	e = 0
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 1))))
	if y != 1 {
		c = e
		goto b
	}
	z = *I(p.Add(a, v(u(b))+8))
	if u(z) < 2 {
		c = e
		goto b
	}
	*I(p.Add(a, u(b))) = 1374645
	Fn52178(m, 1210, 0, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn20324(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, w, x, c, y, z, A, k, e, C, l, D, g, E, n i
	var F, o, G, f, K i
	var d, q, r j
	s = Fn20225(m, l0, 46)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		return 0
	}
	w = Fn20225(m, l0, 46)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	c = Fn9798(m, 176)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	A = *I(p.Add(a, v(u(l0))+64))
	k = *I(p.Add(a, v(u(l0))+56))
	e = 0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = d
	C = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+C)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(c))+44)) = l
	*B(p.Add(a, v(u(c))+40)) = b(e)
	*I(p.Add(a, v(u(c))+36)) = e
	*I(p.Add(a, v(u(c))+32)) = l
	*I(p.Add(a, v(u(c))+28)) = e
	*J(p.Add(a, v(u(c))+20)) = d
	*I(p.Add(a, u(c))) = 9948048
	D = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(D)
	*H(p.Add(a, v(u(c))+96)) = h(e)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = d
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = d
	*B(p.Add(a, v(u(c))+64)) = b(g)
	*J(p.Add(a, v(u(c))+56)) = d
	E = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if E&4096 != 0 {
		goto d
	}
	n = 3
e:
	*I(p.Add(a, v(u(c))+52)) = n
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = q
	F = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(F+384)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = G
	*I(p.Add(a, v(u(o))+8)) = c
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = r
	f = 1
	*I(p.Add(a, v(u(c))+136)) = f
	*B(p.Add(a, v(u(c))+132)) = b(f)
	*I(p.Add(a, v(u(c))+128)) = f
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = f
	*I(p.Add(a, v(u(c))+164)) = 1410103
	*I(p.Add(a, v(u(c))+44)) = z
	*I(p.Add(a, u(c))) = 10190324
	*I(p.Add(a, v(u(c))+116)) = c + 120
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(K)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = c
b:
	return 1
a:
	return 0
d:
	n = g
	goto e
}
func Fn20371(m *base.Module, l0 int32) {
	a := m.M
	var g, c, h, j, d, k, l, e, n, o, f, q i
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))))
	if g != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+212)) = c
		*B(p.Add(a, v(u(l0))+216)) = b(c)
		h = *I(p.Add(a, v(u(l0))+200))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+200)) = 0
	}
	j = i(*B(p.Add(a, v(u(l0))+196)))
	if j != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+192)) = d
		*B(p.Add(a, v(u(l0))+196)) = b(d)
		k = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, k)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	*I(p.Add(a, u(l0))) = 9822900
	l = i(*B(p.Add(a, v(u(l0))+176)))
	if l != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+172)) = e
		*B(p.Add(a, v(u(l0))+176)) = b(e)
		n = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, n)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	o = i(*B(p.Add(a, v(u(l0))+40)))
	if o != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l0))+36)) = f
		*B(p.Add(a, v(u(l0))+40)) = b(f)
		q = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, q)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn20609(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, l, c, n, h, o, q, r, s, t, w, x, y, z i
	var A, B, C, D, E, F, G, d i
	var e, H, k j
	_, _, _, _ = q, s, z, E
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	if f == 0 {
		goto b
	}
	g = f
	e = 0
	b = 0
c:
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	if base.I32_wrap_i64(j(v(H)>>(uint(e)%64)))&1 != 0 {
		d = g
		goto d
	}
	l = *I(p.Add(a, v(u(l0))+112))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l+b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(n<<3)), 14775920, 4)))
	o = Fn9478(m, h)
	a = m.M
	q = Fn28764(m, l2, h, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn28764(m, l2, 1476967, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 36, 4)))
	m.T0[x].(func(*base.Module, i, i, i))(m, l0, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn28764(m, l2, 1555618, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 24, 4)))
	m.T0[C].(func(*base.Module, i, i, i))(m, c, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn28764(m, l2, 1554748, 2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+116))
	d = G
d:
	k = e + 1
	if v(k) < v(base.I64_extend_i32_u(d)) {
		g = d
		e = k
		b = b + 4
		goto c
	}
b:
	return
a:
	return
}
func Fn20690(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, t, w, x, y, d, z, A, g, k, l, C, c, n, o, D i
	var q, E, F, G, r, K, s i
	var L, N, O, e j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if f != t {
		d = f
		goto a
	}
	w = Fn20693(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		s = 1
		goto c
	}
	y = *I(p.Add(a, v(u(l0))+8))
	d = y
a:
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = 2
	k = 25
	l = base.I32_div_u_s(d, k)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(z+A<<(uint(g)%32)+l<<(uint(g)%32))), 0, 4)))
	c = C + (d-l*k)*40
	n = l1 + 20
	L = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = L
	o = l1 + 12
	N = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, v(u(c))+12)) = N
	*I(p.Add(a, v(u(l0))+8)) = d + 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(c))) = D
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, v(u(c))+4)) = O
	q = l1 + 28
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(E)
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 29, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 29, 1))) = b(F)
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = G
	r = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))) = h(r)
	e = 0
	*J(p.Add(a, u(n))) = e
	*J(p.Add(a, u(o))) = e
	*J(p.Add(a, v(u(l1))+4)) = e
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))) = b(K)
	s = r
c:
	return s
b:
	return 0
}
func Fn20971(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, d, c, g, h, e, k, l, n, o, q, r, s, t, w, x i
	var y i
	var z j
	_ = n
	f = m.G0
	d = f - 16
	m.G0 = d
	c = Fn9646(m, d+4, 498067)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	e = Fn52206(m, 12, 16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if e == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9755492
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))) = b(base.B2i32(h == 3))
c:
	n = Fn28845(m, l1, c, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < w {
		goto e
	}
	x = *I(p.Add(a, u(c)))
	y = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
e:
	m.G0 = d + 16
	return
a:
	return
b:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < r {
		goto f
	}
	s = *I(p.Add(a, u(c)))
	t = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto a
}
func Fn21387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, d, g, c, h, e, k, l, n, o, q, r, s, t, w, x i
	var y, z i
	var A j
	f = m.G0
	d = f - 16
	m.G0 = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn9646(m, d+4, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = Fn52206(m, 12, 16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if e == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 0
	*I(p.Add(a, u(e))) = 9755492
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))) = b(n)
c:
	o = Fn28845(m, g, c, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < x {
		goto e
	}
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, y, z&2147483647)
	a = m.M
e:
	m.G0 = d + 16
	return o
a:
	return 0
b:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < s {
		goto f
	}
	t = *I(p.Add(a, u(c)))
	w = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, t, w&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
}
func Fn21393(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, g, b, h, e, d, k, l, n, o, q, r, s, t, w i
	var x, y i
	var z, A j
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn9646(m, c+4, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 16
	d = Fn52206(m, e, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	*I(p.Add(a, u(d))) = 9971128
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = z
c:
	n = Fn28845(m, g, b, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < w {
		goto e
	}
	x = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
e:
	m.G0 = c + 16
	return n
a:
	return 0
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < r {
		goto f
	}
	s = *I(p.Add(a, u(b)))
	t = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
}
func Fn21401(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, h, b, k, f, e, l, n, o, q, r, s, t, w, x i
	var y, z i
	var A d
	var B j
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn9646(m, c+4, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 16
	e = Fn52206(m, f, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if e == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 0
	*I(p.Add(a, u(e))) = 10035608
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = A
c:
	o = Fn28845(m, h, b, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < x {
		goto e
	}
	y = *I(p.Add(a, u(b)))
	z = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, y, z&2147483647)
	a = m.M
e:
	m.G0 = c + 16
	return o
a:
	return 0
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < s {
		goto f
	}
	t = *I(p.Add(a, u(b)))
	w = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, t, w&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto a
}
func Fn21402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, h, b, k, f, e, l, n, o, q, r, s, t, w, x i
	var y, z i
	var A d
	var B j
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn9646(m, c+4, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 16
	e = Fn52206(m, f, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if e == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 0
	*I(p.Add(a, u(e))) = 10035608
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = A
c:
	o = Fn28845(m, h, b, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < x {
		goto e
	}
	y = *I(p.Add(a, u(b)))
	z = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, y, z&2147483647)
	a = m.M
e:
	m.G0 = c + 16
	return o
a:
	return 0
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < s {
		goto f
	}
	t = *I(p.Add(a, u(b)))
	w = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, t, w&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto a
}
func Fn21405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, d, g, c, h, e, k, l, n, o, q, r, s, t, w, x i
	var y, z i
	var A j
	f = m.G0
	d = f - 16
	m.G0 = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn9646(m, d+4, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = Fn52206(m, 12, 16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if e == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 0
	*I(p.Add(a, u(e))) = 9755492
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))) = b(n)
c:
	o = Fn28845(m, g, c, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < x {
		goto e
	}
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, y, z&2147483647)
	a = m.M
e:
	m.G0 = d + 16
	return o
a:
	return 0
b:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < s {
		goto f
	}
	t = *I(p.Add(a, u(c)))
	w = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, t, w&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
}
func Fn21536(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, c, d, n, o, e, f, g, q, r, s, t, w, x i
	var y, z, A, C, h, D, E, F i
	var G j
	_, _ = q, t
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l == 14814388 {
		goto b
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d == c {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if n == 0 {
		goto c
	}
	Fn20658(m, b, l0, 0, l1, 128)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	e = l2
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == 0 {
		goto e
	}
	q = Fn17265(m, b, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	e = f
	goto d
b:
	m.G0 = b + 16
	return
a:
	return
e:
	x = i(*B(p.Add(a, u(b))))
	if x&1 == 0 {
		goto b
	}
	y = *I(p.Add(a, v(u(b))+4))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	A = i(*B(p.Add(a, v(u(b))+2)))
	C = i(*B(p.Add(a, v(u(b))+1)))
	if C != 0 {
		goto g
	}
	h = 2
h:
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 10214465, 1))))
	Fn20663(m, y, z, A, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto i
	}
	goto b
f:
	s = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = Fn10058(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
i:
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
	h = 3
	goto h
}
func Fn21694(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, e, f, g, j, k, c, l, d, n, o, q, b, r, s, t i
	h = m.G0
	e = l0 + 24
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == 0 {
		goto b
	}
	if g != l1 {
		e = f
		goto a
	}
c:
	return
b:
	j = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(l-d) < 8 {
		goto d
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
e:
	if b != 0 {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 0
	return
d:
	n = Fn52150(m, c, 8)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = n
		goto e
	}
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	return
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, v(u(l0))+28)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	*I(p.Add(a, v(u(l0))+32)) = t + 1
	goto c
}
func Fn21920(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, j, k, f, n, o, d, q, g, r, s, t, h, w, x i
	var y, c, z, A, B, C, D, e i
	l = m.G0
	b = l - 16
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 224, 4)))
	if j != 0 {
		e = j
		goto b
	}
	k = 0
	f = Fn21925(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f == 0 {
		e = k
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	if u(q-g) < 136 {
		goto c
	}
	*I(p.Add(a, v(u(d))+4)) = g + 136
	h = g
d:
	if h == 0 {
		e = k
		goto b
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 372, 4)))
	c = Fn20603(m, h, f, x, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	Fn21926(m, f+32, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+224)) = c
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 4)))
	m.T0[C].(func(*base.Module, i))(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = c
b:
	m.G0 = b + 16
	return e
a:
	return 0
c:
	r = Fn52150(m, d, 136)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		h = r
		goto d
	}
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
}
func Fn21961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, d, l, n, o, q, r, s, t, w, x, y, z, f, e i
	var A, B, C, c i
	var g, h j
	k = m.G0
	b = k - 32
	m.G0 = b
	d = 1
	l = Fn13023(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		c = d
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	if o == 0 {
		c = d
		goto b
	}
	q = Fn28110(m, l0+112, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		c = d
		goto b
	}
	s = Fn23118(m, l0+120)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		c = d
		goto b
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
	*J(p.Add(a, v(u(b))+16)) = h
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, 0, 14772152, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	*J(p.Add(a, u(b))) = h
	*J(p.Add(a, v(u(b))+8)) = g
	f = 1
	e = m.T0[z].(func(*base.Module, i, i, i, i, i, i) i)(m, 14772152, w, b+8, b, f, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	if e == 0 {
		c = f
		goto b
	}
	B = Fn10068(m, e, l1, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
b:
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn22121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, c, y, f, z, k, l, n, o, q, g, A, C, d, D, h i
	var r, s, e, t, j, E, w, F i
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	f = *I(p.Add(a, v(u(l2))+4))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	l = 1
	if u(l) < u(k) {
		goto d
	}
	n = l
e:
	o = z * n
	q = i(u(o+31)>>3) & 536870908
	g = (q + 7) & 1073741816
	if u(y-f) < u(g) {
		goto f
	}
	*I(p.Add(a, v(u(l2))+4)) = f + g
	d = f
g:
	if d != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = q
	Fn52178(m, 1037, 1024, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
c:
	m.G0 = c + 16
	return base.B2i32(d == 0)
f:
	A = Fn52150(m, l2, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	d = A
	goto g
d:
	n = k
	goto e
b:
	return 0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = o
	*I(p.Add(a, u(l1))) = d
	h = *I(p.Add(a, v(u(l1))+4))
	r = 7
	s = h + r
	e = i(-2) << (uint(s&r) % 32)
	t = *I(p.Add(a, u(l1)))
	if h != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = t
j:
	*I(p.Add(a, v(u(l1))+8)) = 0
	*B(p.Add(a, v(u(l1))+11)) = b(e)
a:
	E = *I(p.Add(a, v(u(l1))+4))
	w = i(u(E+31)>>3) & 536870908
	if w == 0 {
		goto c
	}
	F = *I(p.Add(a, u(l1)))
	base.MemoryFill(m, F, i(0), w)
	goto c
i:
	j = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = t + i(u(h+31)>>(uint(j)%32))&536870908 + -4
	switch i(u(s)>>(uint(j)%32)) & j {
	default:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
	}
	*I(p.Add(a, v(u(l1))+8)) = -16777216
	*B(p.Add(a, v(u(l1))+10)) = b(e)
	goto a
l:
	*I(p.Add(a, v(u(l1))+8)) = -256
	*B(p.Add(a, v(u(l1))+9)) = b(e)
	goto a
k:
	*I(p.Add(a, v(u(l1))+8)) = -1
	*B(p.Add(a, v(u(l1))+8)) = b(e)
	goto a
}
func Fn22244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, b, l, e, f, d, n, o, q, r, g, s, t, w, x i
	var y, h, z, A i
	var B j
	c = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10836904
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = c
	*I(p.Add(a, v(u(b))+20)) = c
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(b))+24)) = l
	*I(p.Add(a, v(u(b))+16)) = b + 20
	e = b + 16
	f = l0 + 12
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto d
	}
	n = Fn22245(m, d+24, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		f = d
		goto c
	}
	h = 1
e:
	z = *I(p.Add(a, v(u(b))+20))
	Fn15689(m, e, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	m.G0 = b + 32
	return h
a:
	w = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn15689(m, e, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
b:
	return 0
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if r < 0 {
		goto f
	}
	g = l1
g:
	s = Fn22246(m, b+8, l2, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = s
	goto e
f:
	g = q
	goto g
}
func Fn22247(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, b, n, e, f, d, g, o, q, r, s, h, t, w, x i
	var y, z, k, A, B i
	var C j
	c = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10836904
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = c
	*I(p.Add(a, v(u(b))+20)) = c
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(b))+24)) = n
	*I(p.Add(a, v(u(b))+16)) = b + 20
	e = b + 16
	f = l0 + 12
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto d
	}
	g = 8
	o = Fn22245(m, d+g, b+g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		f = d
		goto c
	}
	k = 1
e:
	A = *I(p.Add(a, v(u(b))+20))
	Fn15689(m, e, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	m.G0 = b + 32
	return k
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn15689(m, e, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
b:
	return 0
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if s < 0 {
		goto f
	}
	h = l1
g:
	t = Fn22246(m, b+8, l2, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = t
	goto e
f:
	h = r
	goto g
}
func Fn22344(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, C, q, d, r, D, h, E, s, t, f, g, F, k, j i
	var w, G, l, n, H, o, x, J, y, K, z, L, A, B, e i
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		e = c
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if q < 0 {
		goto d
	}
	d = q
e:
	r = base.I32_popcnt(b)
	if 1 < u(r) {
		goto f
	}
	h = (b + -1) & d
b:
	E = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(E+h<<2)), 0, 4)))
	if s == 0 {
		e = c
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if t == 0 {
		e = c
		goto a
	}
	f = t
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == d {
		goto h
	}
	if 1 < u(r) {
		goto i
	}
	k = g & (b + -1)
c:
	if k != h {
		e = c
		goto a
	}
j:
	B = *I(p.Add(a, u(f)))
	if B != 0 {
		f = B
		goto g
	}
	e = c
a:
	return e
d:
	d = C
	goto e
f:
	if u(d) < u(b) {
		h = d
		goto b
	}
	D = base.I32_rem_u_s(d, b)
	h = D
	goto b
h:
	j = f + 8
	w = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	if l < w {
		goto k
	}
	n = l
l:
	H = *I(p.Add(a, v(u(l1))+4))
	o = i(*S(p.Add(a, v(u(l1))+11)))
	if o < 0 {
		goto m
	}
	x = o
n:
	if n != x {
		A = w
		goto o
	}
	J = *I(p.Add(a, u(j)))
	if l < 0 {
		goto p
	}
	y = j
q:
	K = *I(p.Add(a, u(l1)))
	if o < 0 {
		goto r
	}
	z = l1
s:
	L = Fn9463(m, y, z, n)
	a = m.M
	A = base.B2i32(L == 0)
o:
	if A == 0 {
		goto j
	}
	e = f
	goto a
i:
	if u(g) < u(b) {
		k = g
		goto c
	}
	F = base.I32_rem_u_s(g, b)
	k = F
	goto c
k:
	n = G
	goto l
m:
	x = H
	goto n
p:
	y = J
	goto q
r:
	z = K
	goto s
}
func Fn22538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, h, b, e, k, l, f, n, c, o, q, r, s, t, w, x i
	var g, y j
	_ = s
	d = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = d
	g = 0
	*J(p.Add(a, v(u(l0))+4)) = g
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = d
	*J(p.Add(a, v(u(b))+20)) = g
	*I(p.Add(a, v(u(b))+16)) = e
	*I(p.Add(a, v(u(b))+12)) = d
	k = Fn22539(m, l1, l2, l3, l4, l5, 1, b+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(b))+20))
	n = *I(p.Add(a, v(u(b))+24))
	c = f
c:
	if c == f+n<<2 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = Fn22540(m, l2, l6, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = q
	s = Fn22493(m, l0, b+12)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		c = c + 4
		goto c
	}
a:
	w = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if x == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
d:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return
b:
	m.G0 = b + 32
	return
}
func Fn22743(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, D, c, s, o, d, E, F, G, K, t, L, N, q, O, g i
	var w, x, y, P, r, z, Q, R, f, l i
	var n, A, S, C j
	e = 0
	D = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	c = l0 + 8
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = n
	*J(p.Add(a, v(u(c))+16)) = 8796093024256
	s = 18399584
	*I(p.Add(a, v(u(c))+12)) = s
	*I(p.Add(a, v(u(c))+8)) = s
	*J(p.Add(a, u(c))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = e
	*I(p.Add(a, v(u(c))+36)) = 4192
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 600, 4))) = e
	*I(p.Add(a, v(u(c))+72)) = e
	*B(p.Add(a, v(u(c))+70)) = b(e)
	*H(p.Add(a, v(u(c))+68)) = h(e)
	*I(p.Add(a, v(u(c))+56)) = 14814388
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = n
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 1))) = b(e)
	*I(p.Add(a, v(u(c))+60)) = l0 + 64
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+632)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+624)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 652, 4))) = e
	*J(p.Add(a, v(u(c))+644)) = 1
	*I(p.Add(a, v(u(c))+52)) = e
	*I(p.Add(a, v(u(c))+44)) = e
	*I(p.Add(a, v(u(c))+48)) = l0 + 60
	*J(p.Add(a, v(u(c))+632)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+648)), 0, 4))) = e
	*I(p.Add(a, v(u(c))+588)) = e
	*B(p.Add(a, v(u(c))+76)) = b(e)
	o = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8964, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if E != 3 {
		if l2 == 0 {
			f = d
		} else {
			G = *I(p.Add(a, v(u(o))+1024))
			K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 1096, 4)))
			if K != 2 {
			} else {
				t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 640, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(d)), 648, 4))) = t
				L = *I(p.Add(a, v(u(d))+632))
				N = *I(p.Add(a, v(u(d))+636))
				*I(p.Add(a, base.MemoryEA(m, v(u(d)), 652, 4))) = t + L + N
			}
			q = 0
			*I(p.Add(a, v(u(d))+64)) = q
			*I(p.Add(a, v(u(d))+44)) = q
			*I(p.Add(a, v(u(d))+52)) = q
			*I(p.Add(a, v(u(d))+56)) = 14814388
			*I(p.Add(a, v(u(d))+48)) = d + 52
			*I(p.Add(a, v(u(d))+60)) = d + 56
			Fn52153(m, d+4)
			a = m.M
			A = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(d+636)), 0, 8))) = A
			*J(p.Add(a, base.MemoryEA(m, v(u(d)), 628, 8))) = A
			*I(p.Add(a, base.MemoryEA(m, v(u(d)), 644, 4))) = 1
			Q = *I(p.Add(a, u(l0)))
			R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8964, 4)))
			f = R
		}
		l = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 600, 4))) = l
		*I(p.Add(a, v(u(f))+588)) = l
		*B(p.Add(a, v(u(f))+76)) = b(l)
		*H(p.Add(a, v(u(f))+68)) = h(l)
		C = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(f)), 608, 8))) = C
		*I(p.Add(a, v(u(f))+72)) = l
		*J(p.Add(a, base.MemoryEA(m, v(u(f+616)), 0, 8))) = C
		*I(p.Add(a, base.MemoryEA(m, v(u(f+624)), 0, 4))) = l
		return l0
	}
	Fn25221(m, d, o, c, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		O = i(m.ExcTag)
		S = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = D
		g = l0 + 12
		w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		if w == 0 {
		} else {
			x = 0
			*I(p.Add(a, u(g))) = x
			*I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4))) = x
			y = 18399584
			*I(p.Add(a, v(u(g))+8)) = y
			*I(p.Add(a, v(u(g))+4)) = y
			P = *I(p.Add(a, v(u(g))+16))
			*I(p.Add(a, v(u(g))+12)) = P
			r = w
			for {
				z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
				Fn9058(m, r)
				a = m.M
				if z != 0 {
					r = z
					continue
				}
				break
				break
			}
		}
		{
			m.ExcTag = u(O)
			m.ExcVals[0] = v(S)
			m.ExcPending = 1
		}
		return 0
	}
	*I(p.Add(a, v(u(o))+v(k[3]))) = c
	return l0
}
func Fn22928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, d, w, x, b, y, z, A, c, B, C, D, E, F, G, g i
	var H, l, J, h, K, n, L, e, N, f, o, q, r, k, s, O i
	var P, Q, R, T, U i
	var V j
	_, _ = H, K
	t = m.G0
	d = t - 32
	m.G0 = d
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = Fn9782(m, d+20, w, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = Fn9782(m, d+8, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	H = base.B2i32(g < 0)
	if g < 0 {
		goto d
	}
	l = b
e:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	K = base.B2i32(h < 0)
	if h < 0 {
		goto f
	}
	n = c
g:
	L = *I(p.Add(a, v(u(c))+4))
	if h < 0 {
		goto h
	}
	e = h
i:
	N = *I(p.Add(a, v(u(b))+4))
	if g < 0 {
		goto j
	}
	f = g
k:
	if u(e) < u(f) {
		goto l
	}
	o = f
m:
	q = Fn9463(m, l, n, o)
	a = m.M
	if q != 0 {
		k = q
		goto b
	}
	if f == e {
		k = 0
		goto b
	}
	if u(f) < u(e) {
		goto n
	}
	r = 1
o:
	k = r
b:
	s = 0
	O = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < O {
		goto p
	}
	P = *I(p.Add(a, u(c)))
	Q = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, P, Q&2147483647)
	a = m.M
p:
	R = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < R {
		goto q
	}
	T = *I(p.Add(a, u(b)))
	U = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, T, U&2147483647)
	a = m.M
q:
	m.G0 = d + 32
	return i(u(base.I32_extend8_s(base.B2i32(s < k)-base.B2i32(k < s))&128) >> 7)
a:
	return 0
c:
	C = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < D {
		goto r
	}
	E = *I(p.Add(a, u(b)))
	F = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
d:
	l = G
	goto e
f:
	n = J
	goto g
h:
	e = L
	goto i
j:
	f = N
	goto k
l:
	o = e
	goto m
n:
	r = -1
	goto o
}
func Fn23326(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, s, b, t, h, c, e, w, x, y, j, k, l, z, f i
	var n, o, d, g, A, B, C i
	q = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10275464
	Fn23264(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	b = l0 + 40
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if t == 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto b
	}
	c = h
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	m.T0[x].(func(*base.Module, i))(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = e
	if e != 0 {
		c = e
		goto d
	}
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if j == 0 {
		goto e
	}
	k = 0
	*I(p.Add(a, u(b))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = k
	l = 18399584
	*I(p.Add(a, v(u(b))+8)) = l
	*I(p.Add(a, v(u(b))+4)) = l
	z = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, v(u(b))+12)) = z
	f = j
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9058(m, f)
	a = m.M
	if n != 0 {
		f = n
		goto f
	}
e:
	*I(p.Add(a, u(l0))) = 10223168
	o = *I(p.Add(a, v(u(l0))+8))
	if o == 0 {
		goto g
	}
	d = o
h:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	A = *I(p.Add(a, u(d)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	m.T0[B].(func(*base.Module, i))(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = g
	if g != 0 {
		d = g
		goto h
	}
g:
	return l0
c:
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn23577(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, t, c, w, x, y, z, l, A, e, n, f, o, q, g i
	var h, r, s, j d
	k = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(k)
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(k)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 64, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, l0, c+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if y != 0 {
		g = 1
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if l == 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = A + 17
	n = l
e:
	h = *D(p.Add(a, base.MemoryEA(m, v(u(e+-8)), 0, 8)))
	r = base.F64_mul(l1, h)
	if base.F64_le(r, d(-3.141592653589793)) != 0 {
		f = l2
		j = h
		goto c
	}
	if base.F64_gt(r, d(3.141592653589793)) != 0 {
		f = l2
		j = h
		goto c
	}
	s = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	if base.F64_gt(base.F64_abs(base.F64_mul(l1, s)), d(1.5707963267948966)) == 0 {
		goto f
	}
	f = l3
	j = s
c:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = j
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(o)
	g = o
b:
	m.G0 = c + 16
	return g
d:
	return 0
a:
	g = 0
	goto b
f:
	q = n + -1
	if q != 0 {
		e = e + 21
		n = q
		goto e
	}
	goto a
	goto a
}
func Fn23607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, c, d, e, o, f, q, r, s, t, g, h, j, k, w, x i
	var y, l, z, A, B, C, D, b i
	_, _, _ = q, s, C
	n = m.G0
	c = n - 32
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = d + 4
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if u(o) < u(e) {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, u(l2))) = e
	if f != 0 {
		goto e
	}
d:
	q = Fn28764(m, l1, 748976, 6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	b = 0
b:
	m.G0 = c + 32
	return b
e:
	s = Fn9813(m, l1, 40)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = f + 1
f:
	h = g + -1
	if h == 0 {
		goto g
	}
	j = 1
	k = Fn23601(m, l2, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k == 0 {
		b = j
		goto b
	}
	x = Fn23608(m, k, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		b = j
		goto b
	}
	l = 1
	z = Fn10168(m, l1, 1409934, l, 512)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		g = h
		goto f
	}
	b = l
	goto b
a:
	return 0
g:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(l1))+4)) = B + -1
	C = Fn9813(m, l1, 41)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn23609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, d, f, g, r, h, j, k, e, l, n, b, s, t, w, x i
	var y, z, A, B, C, D, o, c i
	q = m.G0
	d = q - 32
	m.G0 = d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = f + 4
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if u(r) < u(g) {
		c = 1
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(l2))) = g
	if h == 0 {
		c = 1
		goto a
	}
	j = h
	k = 1
d:
	e = 1 - j
e:
	l = e + 1
	if l != 2 {
		goto f
	}
	c = k
a:
	m.G0 = d + 32
	return c & 1
c:
	o = 0
	j = o - e
	k = o
	goto d
f:
	n = 1
	b = Fn23601(m, l2, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if b == 0 {
		c = n
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i) i)(m, b, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		goto c
	}
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 4)))
	if D == 7 {
		e = l
		goto e
	}
	c = n
	goto a
b:
	return 0
	goto c
}
func Fn23981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, c, g, e, h, f, j, t, w, x, y, z, k, l, n, o i
	var A, q, r, B, C, D, E, F, s, G, H, b i
	d = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if c == d {
		b = d
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == 0 {
		goto b
	}
	e = c
	h = g
	f = c
d:
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 112, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i) i)(m, j, t, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y == 0 {
		goto e
	}
	k = 4
	l = f + k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n != 0 {
		e = e + k
		h = n
		f = l
		goto d
	}
b:
	if l2 == 0 {
		b = d
		goto a
	}
	q = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 112, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 32, 4)))
	D = m.T0[C].(func(*base.Module, i, i, i) i)(m, r, l1, 452447)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if D != 0 {
		b = q
		goto a
	}
	F = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 440, 4)))
	if s == 0 {
		b = q
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+48))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+s<<2+-4)), 0, 4)))
	return H
a:
	return b
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if o == 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+48))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = (e - A) >> 2
	b = o
	goto a
c:
	return 0
}
func Fn24040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, g, h, k, l j
	var n, o, C, D, q, r, E, F, b, c, s, t, G, w, x, H i
	var K, y, z, A, B i
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	e = 32
	n = base.I32_wrap_i64(j(v(d) >> (uint(e) % 64)))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	g = j(v(f) >> (uint(e) % 64))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	k = j(v(h) >> (uint(e) % 64))
	if g == k {
		B = n
	} else {
		o = base.I32_wrap_i64(d)
		C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
		D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
		q = 2
		r = base.I32_wrap_i64(f)
		E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
		F = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
		b = base.I32_wrap_i64(g)
		c = n
		for {
			s = 6
			t = 67108860
			G = *I(p.Add(a, base.MemoryEA(m, v(u(C+D<<(uint(q)%32)+i(u(c)>>(uint(s)%32))&t)), 0, 4)))
			w = 255
			x = 2
			H = *I(p.Add(a, base.MemoryEA(m, v(u(E+F<<(uint(q)%32)+i(u(b)>>(uint(s)%32))&t)), 0, 4)))
			K = *I(p.Add(a, base.MemoryEA(m, v(u(H+b&w<<(uint(x)%32))), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(G+c&w<<(uint(x)%32))), 0, 4))) = K
			y = 1
			z = c + y
			A = b + y
			if base.I32_wrap_i64(k) != A {
				b = A
				c = z
				continue
			}
			break
			break
		}
		B = z
	}
	l = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = h&-4294967296 | f&l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = base.I64_extend_i32_u(B)<<32 | d&l
	return
}
func Fn24104(m *base.Module, l0 int32) {
	a := m.M
	var q, b, r, c, s, t, w, x, e i
	var y, z, A, f, d, B, C, g, D, h, l, n, o j
	_ = s
	q = m.G0
	b = q - 16
	m.G0 = b
	r = m.G0
	c = r - 16
	m.G0 = c
	if b == 0 {
	} else {
		s = Fn9092(m, 0, c)
		a = m.M
		y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = y
		t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		w = base.I32_div_s(t, i(1000))
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.I64_extend_i32_s(w)
	}
	m.G0 = c + 16
	z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	A = *J(p.Add(a, u(b)))
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4568, 8))) = f
	d = z + A*1000000
	*J(p.Add(a, v(u(l0))+v(k[4]))) = d
	B = *J(p.Add(a, v(u(l0))+v(k[5])))
	C = *J(p.Add(a, v(u(l0))+v(k[6])))
	if B|C == f {
		h = 1000000
		l = base.I64_div_u_s(d, h)
		n = base.I64_extend32_s(l)
		*J(p.Add(a, v(u(l0))+v(k[7]))) = n
		*J(p.Add(a, v(u(l0))+v(k[8]))) = d - l*h
		o = n
	} else {
		g = *J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[5]))), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[7]))), 0, 8))) = g
		D = *J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[6]))), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[8]))), 0, 8))) = D
		o = g
	}
	x = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(x+544)), 0, 4)))
	if e == 0 {
	} else {
		*J(p.Add(a, base.MemoryEA(m, v(u(e)), 2192, 8))) = o
	}
	m.G0 = b + 16
	return
}
func Fn25066(m *base.Module, l0 int32) {
	a := m.M
	var g, c, d, h, e, k, l, n, f, o, q, r, s, b, t, w i
	var x, y, z, A, C, D, E, F, G i
	var H j
	_, _, _ = l, w, G
	g = m.G0
	c = g - 16
	m.G0 = c
	d = 17704344
	h = i(*B(p.Add(a, base.MemoryEA(m, 17704344, 0, 1))))
	if h&15 != 0 {
		goto c
	}
	e = 0
	k = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if k == e {
		goto d
	}
c:
	l = Fn9547(m, d, 0)
	a = m.M
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = n + -1
	*I(p.Add(a, v(u(l0))+20)) = f
	if f != 0 {
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, 0, 17704432, 1))))
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17903572, 4)))
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, v(u(l0))+16))
	b = Fn9782(m, c+4, r, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = Fn25067(m, q, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < D {
		goto a
	}
	E = *I(p.Add(a, u(b)))
	F = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
a:
	G = Fn9550(m, 17704344)
	a = m.M
	m.G0 = c + 16
	return
e:
	y = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < z {
		goto f
	}
	A = *I(p.Add(a, u(b)))
	C = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, A, C&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
b:
	return
	goto b
}
func Fn25196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, g, h, k, l j
	var n, o, C, D, q, r, E, F, b, c, s, t, G, w, x, H i
	var K, y, z, A, B i
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	e = 32
	n = base.I32_wrap_i64(j(v(d) >> (uint(e) % 64)))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	g = j(v(f) >> (uint(e) % 64))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	k = j(v(h) >> (uint(e) % 64))
	if g == k {
		B = n
	} else {
		o = base.I32_wrap_i64(d)
		C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
		D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
		q = 2
		r = base.I32_wrap_i64(f)
		E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
		F = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
		b = base.I32_wrap_i64(g)
		c = n
		for {
			s = 6
			t = 67108860
			G = *I(p.Add(a, base.MemoryEA(m, v(u(C+D<<(uint(q)%32)+i(u(c)>>(uint(s)%32))&t)), 0, 4)))
			w = 255
			x = 2
			H = *I(p.Add(a, base.MemoryEA(m, v(u(E+F<<(uint(q)%32)+i(u(b)>>(uint(s)%32))&t)), 0, 4)))
			K = *I(p.Add(a, base.MemoryEA(m, v(u(H+b&w<<(uint(x)%32))), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(G+c&w<<(uint(x)%32))), 0, 4))) = K
			y = 1
			z = c + y
			A = b + y
			if base.I32_wrap_i64(k) != A {
				b = A
				c = z
				continue
			}
			break
			break
		}
		B = z
	}
	l = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = h&-4294967296 | f&l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = base.I64_extend_i32_u(B)<<32 | d&l
	return
}
func Fn25494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, o, q, r, c, s, t, f, w, d, g, e, h, x, j, k i
	var l, y i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, v(u(l1))+32)) = n + -1
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 1))))
	if o != 1 {
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
		*I(p.Add(a, v(u(l1))+64)) = q + -1
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
	*I(p.Add(a, v(u(l1))+8)) = l2
	r = *I(p.Add(a, u(l1)))
	c = Fn13858(m, r+4, l2+1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		return
	}
	*I(p.Add(a, u(l0))) = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	f = t + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4))) = f + l2
	if l2 == 0 {
		l = c
	} else {
		w = *I(p.Add(a, v(u(l1))+36))
		d = w + 1
		g = l2
		e = c
		for {
			h = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(h)
			if h == l3&255 {
				x = *I(p.Add(a, v(u(l1))+108))
				*I(p.Add(a, v(u(l1))+108)) = x + 1
				j = d + 2
			} else {
				j = d + 1
			}
			k = g + -1
			if k != 0 {
				d = j
				g = k
				e = e + 1
				continue
			}
			break
			break
		}
		l = c + l2
	}
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(y)
	return
}
func Fn25598(m *base.Module, l0 int32) {
	a := m.M
	var s, h, t, w, x, d, k, y, z, A, e, l, n, C, D, E i
	var F, o, G, f, q, H, c, K, g, r, L i
	var N, O, P j
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if s == 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+32))
	switch h + -1037 {
	case 0:
		goto d
	case 1:
		goto b
	default:
	}
	if h == 0 {
		goto b
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))))
	if w != 0 {
		e = h
		goto e
	}
	x = m.G0
	d = x - 16
	m.G0 = d
	k = *I(p.Add(a, v(u(l0))+36))
	if k == 0 {
		goto f
	}
	N = *J(p.Add(a, v(u(l0))+44))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = N
	y = Fn25203(m, k, 1108, d+4)
	a = m.M
	*I(p.Add(a, v(u(l0))+36)) = y
f:
	m.G0 = d + 16
	z = 1
	*B(p.Add(a, v(u(l0))+52)) = b(z)
	A = *I(p.Add(a, v(u(l0))+32))
	e = A
e:
	l = 628
	switch e + -1032 {
	case 0, 4:
		c = l
		goto a
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	default:
	}
	if e == 1049 {
		c = l
		goto a
	}
	c = e
a:
	K = m.G0
	g = K - 16
	m.G0 = g
	r = *I(p.Add(a, v(u(l0))+36))
	if r == 0 {
		goto j
	}
	P = *J(p.Add(a, v(u(l0))+44))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 8))) = P
	L = Fn25203(m, r, c, g+4)
	a = m.M
	*I(p.Add(a, v(u(l0))+36)) = L
j:
	m.G0 = g + 16
b:
	return
d:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))))
	if t == 0 {
		goto b
	}
	c = 1109
	goto a
c:
	c = 482
	goto a
i:
	c = 827
	goto a
h:
	G = m.G0
	f = G - 16
	m.G0 = f
	q = *I(p.Add(a, v(u(l0))+36))
	if q == 0 {
		goto k
	}
	O = *J(p.Add(a, v(u(l0))+44))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8))) = O
	H = Fn25203(m, q, 64, f+4)
	a = m.M
	*I(p.Add(a, v(u(l0))+36)) = H
k:
	m.G0 = f + 16
	goto c
g:
	n = *I(p.Add(a, v(u(l0))+28))
	C = *I(p.Add(a, v(u(l0))+24))
	if u(C) <= u(n) {
		goto c
	}
	D = *I(p.Add(a, v(u(l0))+16))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+E)), 0, 1))))
	if F&255 == 1 {
		goto l
	}
	o = 482
m:
	c = o
	goto a
l:
	o = 1107
	goto m
}
func Fn25601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, r, e, f, s, t, b, g, n, h, c, d, w, o, q, j i
	var x, k i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if l == 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	e = *I(p.Add(a, v(u(l2))+4))
	f = l << 3
	if u(r-e) < u(f) {
		goto b
	}
	*I(p.Add(a, v(u(l2))+4)) = e + f
	b = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	if b == 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = g
	n = *I(p.Add(a, u(l1)))
	if 2 <= u(g) {
		goto d
	}
	q = n
	j = b
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4))) = x
	k = j
f:
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 14814388
	return l0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
	k = l0
	goto f
b:
	s = Fn52150(m, l2, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		b = s
		goto c
	}
	return 0
d:
	h = n
	c = b
g:
	d = c + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = d
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4))) = w
	o = *I(p.Add(a, u(h)))
	if u(d) < u(b+g<<3+-8) {
		h = o
		c = d
		goto g
	}
	q = o
	j = d
	goto e
}
func Fn25684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, g, h, k, l j
	var n, o, C, D, q, r, E, F, b, c, s, t, G, w, x, H i
	var K, y, z, A, B i
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	e = 32
	n = base.I32_wrap_i64(j(v(d) >> (uint(e) % 64)))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	g = j(v(f) >> (uint(e) % 64))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	k = j(v(h) >> (uint(e) % 64))
	if g == k {
		B = n
	} else {
		o = base.I32_wrap_i64(d)
		C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
		D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
		q = 2
		r = base.I32_wrap_i64(f)
		E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
		F = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
		b = base.I32_wrap_i64(g)
		c = n
		for {
			s = 6
			t = 67108860
			G = *I(p.Add(a, base.MemoryEA(m, v(u(C+D<<(uint(q)%32)+i(u(c)>>(uint(s)%32))&t)), 0, 4)))
			w = 255
			x = 2
			H = *I(p.Add(a, base.MemoryEA(m, v(u(E+F<<(uint(q)%32)+i(u(b)>>(uint(s)%32))&t)), 0, 4)))
			K = *I(p.Add(a, base.MemoryEA(m, v(u(H+b&w<<(uint(x)%32))), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(G+c&w<<(uint(x)%32))), 0, 4))) = K
			y = 1
			z = c + y
			A = b + y
			if base.I32_wrap_i64(k) != A {
				b = A
				c = z
				continue
			}
			break
			break
		}
		B = z
	}
	l = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = h&-4294967296 | f&l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = base.I64_extend_i32_u(B)<<32 | d&l
	return
}
func Fn25733(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, aQ, d, aR, aS, aT, aU, aV, aW, r, ae, aX, l, af, s, ag i
	var t, w, ah, x, y, ai, z, aj, A, ak, al, am, an, ao, aY, aZ i
	var ap, C, D, aq, E, ar, F, as, at, n, a0, a1, G, a2, a3, a4 i
	var a5, au, a6, a7, a8, a9, ba, bb, bc, bd, h, be, c, k, bf, H i
	var bg, J, K, bh, av, o, aw, bi, bj, L, bk, ax, N, O, ay, P i
	var az, Q, aA, aB, aC, q, R, aD, S, T, aE, U, aF, V, aG, aH i
	var bl, bm, W, X, aI, Y, aJ, Z, aK, aL, aa, ab, aM, ac, aN, ad i
	var aO, aP, g, bn, bo, e i
	var bp j
	f = 0
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 8, 4)))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1698, 1))))
	if aR != 0 {
		e = f
		goto a
	}
	aS = *I(p.Add(a, v(u(d))+4))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 20, 1))))
	if aT&128 == 0 {
		e = f
		goto a
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 89, 1))))
	if aU&1 != 0 {
		e = f
		goto a
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 4)))
	if aV == 0 {
		goto h
	}
	aW = *I(p.Add(a, v(u(l0))+392))
	if aW != 2 {
		e = f
		goto a
	}
h:
	r = *I(p.Add(a, v(u(d))+340))
	ae = 0
	aX = m.G0
	l = aX - 16
	af = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	if u(s) <= u(af) {
		ao = ae
		goto d
	}
	ag = 0
	t = af
	w = -1
i:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if ah == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = ah
	x = 0
	y = l + 8
k:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if ai == 0 {
		goto l
	}
	z = 0
	aj = w - x
m:
	A = 1
	ak = aj + A
	if i(u(ai)>>(uint(z)%32))&A == 0 {
		z = z + A
		aj = ak
		goto m
	}
	n = ak
e:
	a0 = *I(p.Add(a, u(d)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 364, 4)))
	if u(a1) <= u(n) {
		goto n
	}
	G = n
o:
	a2 = *I(p.Add(a, v(u(d))+48))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2+G<<2)), 0, 4)))
	a4 = *I(p.Add(a, v(u(d))+212))
	if a3 != a4 {
		e = f
		goto a
	}
	a5 = *I(p.Add(a, u(l1)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 168, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 192, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 100, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 4, 4)))
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a8)), 20, 1))))
	if a9&128 == 0 {
		e = f
		goto a
	}
	ba = *I(p.Add(a, v(u(au))+188))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 4, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 4, 4)))
	bp = m.T0[bc].(func(*base.Module) j)(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto p
	}
	if bp&4 == 0 {
		e = f
		goto a
	}
	h = *I(p.Add(a, v(u(d))+340))
	be = m.G0
	c = be - 16
	k = G + 1
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if u(bf) <= u(k) {
		g = -1
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	bg = *I(p.Add(a, u(h)))
	J = i(u(k) >> 5)
	K = bg + J<<2
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = bh
	av = 3
	o = i(u(k)>>(uint(av)%32)) & av
	if o == 0 {
		goto f
	}
	if o == 0 {
		goto f
	}
	base.MemoryFill(m, c+8, i(0), o)
f:
	aw = c + 8 | o
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	bj = bi & (i(255) << (uint(k&7) % 32))
	*B(p.Add(a, u(aw))) = b(bj)
	L = *I(p.Add(a, v(u(c))+8))
	if K != H {
		goto q
	}
	bk = *I(p.Add(a, v(u(h))+8))
	ax = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = L & (bk ^ ax)
	N = 0
	O = k&-32 + ax
r:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+N)), 0, 1))))
	if ay == 0 {
		goto s
	}
	P = 0
	az = O
t:
	Q = 1
	aA = az + Q
	if i(u(ay)>>(uint(P)%32))&Q == 0 {
		P = P + Q
		az = aA
		goto t
	}
	g = aA
b:
	bn = *I(p.Add(a, u(d)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 364, 4)))
	if u(g) < u(bo) {
		G = g
		goto o
	}
n:
	e = 1
a:
	return e
g:
	n = -1
	goto e
d:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aZ = *I(p.Add(a, v(u(r))+8))
	ap = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = aY & (aZ ^ ap)
	C = ae
	D = ao + ap
u:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+12+C)), 0, 1))))
	if aq == 0 {
		goto v
	}
	E = 0
	ar = D
w:
	F = 1
	as = ar + F
	if i(u(aq)>>(uint(E)%32))&F == 0 {
		E = E + F
		ar = as
		goto w
	}
	n = as
	goto e
x:
	ao = am << 5
	goto d
j:
	am = ag + 1
	an = t + 4
	if u(an) < u(s) {
		ag = am
		t = an
		w = w + 32
		goto i
	}
	goto x
l:
	al = x + -8
	if al != -32 {
		x = al
		y = y + 1
		goto k
	}
	goto g
v:
	at = C + 1
	if at != 4 {
		C = at
		D = D + 8
		goto u
	}
	goto g
p:
	return 0
c:
	g = -1
	goto b
q:
	if L != 0 {
		goto y
	}
	aC = K
	q = J<<5 | 31
z:
	R = aC + 4
	if u(H) <= u(R) {
		goto A
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if aD == 0 {
		aC = R
		q = q + 32
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aD
	S = 0
	T = q
B:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+S)), 0, 1))))
	if aE == 0 {
		goto C
	}
	U = 0
	aF = T
D:
	V = 1
	aG = aF + V
	if i(u(aE)>>(uint(U)%32))&V == 0 {
		U = U + V
		aF = aG
		goto D
	}
	g = aG
	goto b
s:
	aB = N + 1
	if aB != 4 {
		N = aB
		O = O + 8
		goto r
	}
	goto c
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = L
	aa = 0
	ab = J<<5 + -1
E:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+aa)), 0, 1))))
	if aM == 0 {
		goto F
	}
	ac = 0
	aN = ab
G:
	ad = 1
	aO = aN + ad
	if i(u(aM)>>(uint(ac)%32))&ad == 0 {
		ac = ac + ad
		aN = aO
		goto G
	}
	g = aO
	goto b
A:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	bm = *I(p.Add(a, v(u(h))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = bl & (bm ^ -1)
	W = 0
	X = c + 12
H:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if aI == 0 {
		goto I
	}
	Y = 0
	aJ = q - W
J:
	Z = 1
	aK = aJ + Z
	if i(u(aI)>>(uint(Y)%32))&Z == 0 {
		Y = Y + Z
		aJ = aK
		goto J
	}
	g = aK
	goto b
C:
	aH = S + 1
	if aH != 4 {
		S = aH
		T = T + 8
		goto B
	}
	goto c
I:
	aL = W + -8
	if aL != -32 {
		W = aL
		X = X + 1
		goto H
	}
	goto c
F:
	aP = aa + 1
	if aP != 4 {
		aa = aP
		ab = ab + 8
		goto E
	}
	goto c
	goto c
}
func Fn25813(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t j
	var e, w, c, b, l, x, h, y, n, o, f, g, z, k, q, d i
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	e = Fn25781(m, l0, r)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	l = base.I32_popcnt(b)
	if 1 < u(l) {
		goto e
	}
	h = (b + -1) & e
b:
	y = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(y+h<<2)), 0, 4)))
	if n == 0 {
		d = c
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if o == 0 {
		d = c
		goto a
	}
	s = *J(p.Add(a, u(l1)))
	f = o
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == e {
		goto g
	}
	if 1 < u(l) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	q = *I(p.Add(a, u(f)))
	if q != 0 {
		f = q
		goto f
	}
	d = c
a:
	return d
d:
	return 0
e:
	if u(e) < u(b) {
		h = e
		goto b
	}
	x = base.I32_rem_u_s(e, b)
	h = x
	goto b
g:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if t != s {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	z = base.I32_rem_u_s(g, b)
	k = z
	goto c
}
func Fn25816(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t j
	var e, w, c, b, l, x, h, y, n, o, f, g, z, k, q, d i
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	e = Fn25781(m, l0, r)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	l = base.I32_popcnt(b)
	if 1 < u(l) {
		goto e
	}
	h = (b + -1) & e
b:
	y = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(y+h<<2)), 0, 4)))
	if n == 0 {
		d = c
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if o == 0 {
		d = c
		goto a
	}
	s = *J(p.Add(a, u(l1)))
	f = o
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if e == g {
		goto g
	}
	if 1 < u(l) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	q = *I(p.Add(a, u(f)))
	if q != 0 {
		f = q
		goto f
	}
	d = c
a:
	return d
d:
	return 0
e:
	if u(e) < u(b) {
		h = e
		goto b
	}
	x = base.I32_rem_u_s(e, b)
	h = x
	goto b
g:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if t != s {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	z = base.I32_rem_u_s(g, b)
	k = z
	goto c
}
func Fn26070(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t j
	var e, w, c, b, l, x, h, y, n, o, f, g, z, k, q, d i
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	e = Fn25781(m, l0, r)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	l = base.I32_popcnt(b)
	if 1 < u(l) {
		goto e
	}
	h = (b + -1) & e
b:
	y = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(y+h<<2)), 0, 4)))
	if n == 0 {
		d = c
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if o == 0 {
		d = c
		goto a
	}
	s = *J(p.Add(a, u(l1)))
	f = o
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if e == g {
		goto g
	}
	if 1 < u(l) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	q = *I(p.Add(a, u(f)))
	if q != 0 {
		f = q
		goto f
	}
	d = c
a:
	return d
d:
	return 0
e:
	if u(e) < u(b) {
		h = e
		goto b
	}
	x = base.I32_rem_u_s(e, b)
	h = x
	goto b
g:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if t != s {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	z = base.I32_rem_u_s(g, b)
	k = z
	goto c
}
func Fn26139(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, c, d, b, j, e, k, f, o, q, r, l, s, g, t, w i
	var x, y, h i
	_ = t
	n = m.G0
	c = n - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 528, 4)))
	*I(p.Add(a, v(u(l0))+336)) = b
	j = *I(p.Add(a, v(u(d))+524))
	*I(p.Add(a, v(u(l0))+340)) = j
	e = *I(p.Add(a, v(u(d))+520))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = *I(p.Add(a, v(u(e))+4))
	if k-f != 1 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	*I(p.Add(a, v(u(b))+4)) = o + 1
	q = *I(p.Add(a, u(e)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	l = 2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q+r<<(uint(l)%32)+i(u(f)>>6)&67108860)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(s+f&255<<(uint(l)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 528, 4))) = b
	*I(p.Add(a, v(u(g))+524)) = j
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
	t = Fn26137(m, b, c+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	x = *I(p.Add(a, v(u(c))+12))
	h = x
a:
	m.G0 = c + 16
	return h
b:
	if k != f {
		h = d
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	*I(p.Add(a, v(u(b))+4)) = y + 1
	h = 0
	goto a
c:
	return 0
}
func Fn26596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, j, c, k, l, n, e, f, d, t, w, x, o, y, q i
	var z, r, s i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	h = l1 + 4
	e = h
	f = h
a:
	d = Fn9012(m, 20)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = e
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = w
	x = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if o == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = o
e:
	y = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, y, d)
	a = m.M
	q = 1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = z + q
	r = d
	s = q
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(s)
	*I(p.Add(a, u(l0))) = r
	return
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(k) <= u(j) {
		goto g
	}
	l = *I(p.Add(a, u(c)))
	if l != 0 {
		c = l
		goto b
	}
	e = c
	f = c
	goto a
h:
	e = c
	f = c + 4
	goto a
g:
	if !(u(k) < u(j)) {
		r = c
		s = 0
		goto f
	}
	n = *I(p.Add(a, v(u(c))+4))
	if n != 0 {
		c = n
		goto b
	}
	goto h
d:
	return
}
func Fn26621(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, h, c, e, k, l, n, o, q, r, s, t, f, w, x, g i
	var y i
	var z j
	_ = n
	d = 0
	h = m.G0
	c = h - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(d)
	*I(p.Add(a, v(u(c))+24)) = d
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1094, 1))))
	if k != 0 {
		goto c
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1493, 1))))
	if l != 1 {
		goto a
	}
c:
	n = Fn26622(m, l0, l1, l2, c+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(c))+16))
	if q == 0 {
		goto a
	}
	Fn24174(m, l0, c+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	x = i(*B(p.Add(a, v(u(c))+28)))
	if x != 1 {
		goto d
	}
	g = 0
	*I(p.Add(a, v(u(c))+24)) = g
	*B(p.Add(a, v(u(c))+28)) = b(g)
	y = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, y)
	a = m.M
d:
	m.G0 = c + 32
	return
b:
	s = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if t != 1 {
		goto e
	}
	f = 0
	*I(p.Add(a, v(u(c))+24)) = f
	*B(p.Add(a, v(u(c))+28)) = b(f)
	w = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, w)
	a = m.M
e:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	return
}
func Fn26694(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, q, e, r, s, t, w, x, y, h, f, z, j, g, k, l i
	var A, n, C, D, o, E, F, G, H, J, K, L, d i
	c = 1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 64, 4)))
	r = Fn27396(m, e, l1, 0, c, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		d = c
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+16))
	Fn26690(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn26691(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		d = c
		goto b
	}
	h = 1
	f = *I(p.Add(a, v(u(l0))+16))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1106, 1))) = b(h)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1168, 4)))
	if z == 0 {
		goto f
	}
	j = *I(p.Add(a, v(u(f))+8))
	if j == 0 {
		goto g
	}
	g = j
h:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 100, 4)))
	if k == 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if l == 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 408, 4)))
	if n == 0 {
		goto c
	}
	C = m.T0[n].(func(*base.Module, i) i)(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto d
	}
c:
	o = *I(p.Add(a, v(u(g))+4))
	if o != 0 {
		g = o
		goto h
	}
g:
	E = Fn21416(m, l1, l1, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto d
	}
e:
	d = 0
b:
	return d
d:
	return 1
a:
	return 0
f:
	G = Fn27413(m, e, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		d = h
		goto b
	}
	J = *I(p.Add(a, v(u(l0))+16))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 932, 4)))
	Fn26692(m, l1, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn26698(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, c, l, d, n, e, o, q, f, g, h, r, s, t, j i
	k = m.G0
	b = k - 32
	m.G0 = b
	if l1 == 0 {
		goto a
	}
	c = l1
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 436, 4)))
	if l != 11 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 131072
	*J(p.Add(a, v(u(b))+20)) = 34359738372
	d = 0
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+20+d)), 0, 4)))
	e = 1
	o = Fn15133(m, l0, n|e, c, 0, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if o == 0 {
		goto b
	}
	f = d + 4
	if f == 12 {
		goto g
	}
	d = f
	goto f
d:
	m.G0 = b + 32
	return j
g:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 60, 4)))
	s = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(b))+12)) = s
	*I(p.Add(a, v(u(b))+8)) = r
	*I(p.Add(a, v(u(b))+4)) = h + 100
	*I(p.Add(a, u(b))) = 381069
	Fn52178(m, 1142, 0, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	j = 1
	goto d
a:
	j = 0
	goto d
b:
	g = *I(p.Add(a, v(u(c))+4))
	if g != 0 {
		c = g
		goto e
	}
	goto a
c:
	return 0
}
func Fn26745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, f, g, h, k, l, n, o, q, r, s, t, w, x, y, z i
	var c, A, e, C, D, E, F, G, b i
	var H j
	d = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 188, 4)))
	H = m.T0[g].(func(*base.Module, i) j)(m, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if H&-2305843009213693953 != 0 {
		b = d
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 84, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, u(l2)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 84, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if n != s {
		b = d
		goto b
	}
	w = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 84, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		b = 1
		goto b
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 98, 1))))
	if u(c+-247) < 8 {
		goto c
	}
	if c == 245 {
		goto c
	}
	if c != 15 {
		goto d
	}
c:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 98, 1))))
	e = (A + -7) & 255
	if 7 < u(e) {
		goto d
	}
	if i(base.Ui32(i(249))>>(uint(e)%32))&1 != 0 {
		b = 0
		goto b
	}
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 292, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l1))+44))
	b = base.B2i32(E == G)
b:
	return b
a:
	return 0
}
func Fn27123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, g, b, e, h, k, l, n, f, o, q, r, s, t, w, c i
	var x, y j
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 584, 1))))
	if h != 0 {
		c = d
		goto a
	}
	k = *I(p.Add(a, v(u(e))+156))
	if k == 0 {
		c = d
		goto a
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if x&-129 != 0 {
		goto e
	}
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 8)))
	if y&-536870913 == 0 {
		goto d
	}
e:
	l = Fn14658(m, l0, e+156)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		goto d
	}
	f = 0
	Fn52178(m, 3890, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
c:
	c = 1
a:
	m.G0 = b + 32
	return c
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 52, 4)))
	if q == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 474827
	Fn52178(m, 3889, 0, b+16)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto c
	}
b:
	return 0
f:
	s = i(*B(p.Add(a, v(u(l1))+136)))
	if s&128 == 0 {
		c = d
		goto a
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 113, 1))))
	if t&16 == 0 {
		c = d
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 395040
	Fn52178(m, 3889, 0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn27229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, q, r, s, t, w, x, y, z, A, g, C, h i
	var D, c, E, f, F, d i
	var k j
	e = 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1032, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1036, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 4)))
	q = Fn26993(m, l0, 0, l, n, i(u(o&4096)>>12))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		d = e
		goto b
	}
	s = Fn28316(m, l0, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		d = e
		goto b
	}
	w = Fn28312(m, l0, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		d = e
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 1))) = b(z)
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = g
	C = i(*B(p.Add(a, v(u(l1))+193)))
	if C&16 == g {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 308, 4)))
	if h == 0 {
		goto c
	}
	m.T0[h].(func(*base.Module, i))(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6056, 8))) = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if u(E+-3) < 2 {
		d = 0
		goto b
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = k
	f = 0
	*I(p.Add(a, v(u(c))+588)) = f
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*I(p.Add(a, v(u(c))+72)) = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 4)))
	*I(p.Add(a, v(u(c))+624)) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = k
	d = f
b:
	return d
a:
	return 0
}
func Fn27300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, f, c, g, h, j, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, C, D i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 244, 4)))
	c = m.T0[f].(func(*base.Module, i, i, i) i)(m, l1, d, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 336, 4)))
	m.T0[j].(func(*base.Module, i, i))(m, c, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = l2
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 101, 1))))
	if l&16 == 0 {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	*I(p.Add(a, v(u(c))+100)) = n | 4096
e:
	o = *I(p.Add(a, v(u(l1))+12))
	if o != 0 {
		goto c
	}
	q = *I(p.Add(a, v(u(l1))+24))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1688, 1))))
	if r != 0 {
		goto c
	}
	if l4 == 0 {
		goto d
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 105, 1))))
	if s != 1 {
		goto d
	}
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	*I(p.Add(a, v(u(c))+100)) = t & -2
d:
	w = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 168, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 5 {
		goto f
	}
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 147, 1))) = b(A)
f:
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 1))) = b(C)
	*I(p.Add(a, v(u(c))+132)) = 0
	D = *I(p.Add(a, v(u(c))+8))
	if D != 4 {
		goto b
	}
	*I(p.Add(a, v(u(c))+8)) = 1
b:
	return c
a:
	return 0
}
func Fn27402(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, w, l, n, c, d, x, h, k, y, z, e, A, o, f, q i
	var B, r, s, t, g, C i
	var D, E j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != w {
		g = b
		goto a
	}
	l = b << 1
	n = 20
	if u(n) < u(l) {
		goto b
	}
	c = n
c:
	if u(c) <= u(b) {
		g = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	h = *I(p.Add(a, v(u(d))+4))
	k = c << 3
	if u(x-h) < u(k) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = h + k
	e = h
e:
	if e == 0 {
		goto f
	}
	A = *I(p.Add(a, v(u(l0))+8))
	if A != 0 {
		goto g
	}
	t = 0
h:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	g = t
a:
	*I(p.Add(a, v(u(l0))+8)) = g + 1
	C = *I(p.Add(a, v(u(l0))+4))
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C+g<<3)), 0, 8))) = E
f:
	return
b:
	c = l
	goto c
d:
	y = Fn52150(m, d, k)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		e = y
		goto e
	}
	return
g:
	o = 0
	f = o
	q = o
i:
	B = *I(p.Add(a, v(u(l0))+4))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(B+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+f)), 0, 8))) = D
	r = q + 1
	s = *I(p.Add(a, v(u(l0))+8))
	if u(r) < u(s) {
		f = f + 8
		q = r
		goto i
	}
	t = s
	goto h
}
func Fn28099(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, t, g, h, w, x, c, y, k, d, l, e, z, f, n i
	var A, o, q, r, B i
	var C, D, E j
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(s) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	g = *I(p.Add(a, v(u(b))+4))
	h = (l1*28 + 7) & -8
	if u(t-g) < u(h) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = g + h
	c = g
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	w = Fn52150(m, b, h)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		c = w
		goto c
	}
	return 0
d:
	y = *I(p.Add(a, v(u(l0))+8))
	if y == 0 {
		goto e
	}
	k = 0
	d = k
	l = k
f:
	e = c + d
	z = *I(p.Add(a, v(u(l0))+4))
	f = z + d
	C = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = C
	n = 24
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f+n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+n)), 0, 4))) = A
	o = 16
	D = *J(p.Add(a, base.MemoryEA(m, v(u(f+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+o)), 0, 8))) = D
	q = 8
	E = *J(p.Add(a, base.MemoryEA(m, v(u(f+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+q)), 0, 8))) = E
	r = l + 1
	B = *I(p.Add(a, v(u(l0))+8))
	if u(r) < u(B) {
		d = d + 28
		l = r
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn28167(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ah, ai, aj, f, o, a5, a6, q, ak, r, al, s, a7, t, w, a8 i
	var a9, am, an, ba, bb, ao, bc, bd, be, ap, aq, d, ar, bf, j, as i
	var x, at, y, z, au, A, C, av, D, aw, E, ax, ay, az, aA, aB i
	var bg, bh, aC, F, G, aD, H, aE, J, aF, aG, k, K, aH, bi, bj i
	var bk, bl, c, g, bm, L, bn, N, O, bo, aI, l, aJ, bp, bq, P i
	var br, aK, Q, R, aL, S, aM, T, aN, aO, aP, n, U, aQ, V, W i
	var aR, X, aS, Y, aT, aU, bs, bt, Z, aa, aV, ab, aW, ac, aX, aY i
	var ad, ae, aZ, af, a0, ag, a1, a2, e, h, a3, a4, bu, bv, bw i
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1684, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	if ai == 0 {
		goto d
	}
	aj = *I(p.Add(a, v(u(ah))+4))
	f = aj
	o = 0
k:
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if a5 != 1 {
		h = o
		goto c
	}
	if l1 != 0 {
		goto l
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	aq = a6
m:
	d = aq + 20
	ar = 0
	bf = m.G0
	j = bf - 16
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if u(x) <= u(as) {
		aB = ar
		goto e
	}
	at = 0
	y = as
	z = -1
n:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if au == 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = au
	A = 0
	C = j + 8
p:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if av == 0 {
		goto q
	}
	D = 0
	aw = z - A
r:
	E = 1
	ax = aw + E
	if i(u(av)>>(uint(D)%32))&E == 0 {
		D = D + E
		aw = ax
		goto r
	}
	k = ax
f:
	if k != -1 {
		goto s
	}
	h = 1
c:
	a3 = f + 28
	if a3 != aj+ai*28 {
		f = a3
		o = h
		goto k
	}
	if h&1 == 0 {
		goto d
	}
	a4 = *I(p.Add(a, v(u(l0))+4))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 152, 4)))
	m.T0[bv].(func(*base.Module, i))(m, a4)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto g
	}
d:
	return
l:
	q = *I(p.Add(a, v(u(l0))+344))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	r = ak + 20
	al = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if u(s) <= u(al) {
		goto h
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = al
	w = a7
t:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if a8&a9 == 0 {
		goto u
	}
	ap = 1
v:
	if ap == 0 {
		h = o
		goto c
	}
	aq = ak
	goto m
h:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	bb = *I(p.Add(a, v(u(q))+8))
	ao = -1
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	be = *I(p.Add(a, v(u(r))+8))
	ap = base.B2i32(ba&(bb^ao)&bd&(be^ao) != 0)
	goto v
u:
	am = 4
	an = t + am
	if u(an) < u(s) {
		t = an
		w = w + am
		goto t
	}
	goto h
s:
	K = k
w:
	aH = 1
	bi = *I(p.Add(a, v(u(l0))+48))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi+K<<2)), 0, 4)))
	Fn28159(m, l0, bj, aH)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto g
	}
	bl = m.G0
	c = bl - 16
	g = K + 1
	bm = *I(p.Add(a, v(u(d))+4))
	if u(bm) <= u(g) {
		e = -1
		goto a
	}
	L = *I(p.Add(a, v(u(d))+12))
	bn = *I(p.Add(a, u(d)))
	N = i(u(g) >> 5)
	O = bn + N<<2
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = bo
	aI = 3
	l = i(u(g)>>(uint(aI)%32)) & aI
	if l == 0 {
		goto i
	}
	if l == 0 {
		goto i
	}
	base.MemoryFill(m, c+8, i(0), l)
i:
	aJ = c + 8 | l
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 1))))
	bq = bp & (i(255) << (uint(g&7) % 32))
	*B(p.Add(a, u(aJ))) = b(bq)
	P = *I(p.Add(a, v(u(c))+8))
	if O != L {
		goto x
	}
	br = *I(p.Add(a, v(u(d))+8))
	aK = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = P & (br ^ aK)
	Q = 0
	R = g&-32 + aK
y:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+Q)), 0, 1))))
	if aL == 0 {
		goto z
	}
	S = 0
	aM = R
A:
	T = 1
	aN = aM + T
	if i(u(aL)>>(uint(S)%32))&T == 0 {
		S = S + T
		aM = aN
		goto A
	}
	e = aN
a:
	if e != -1 {
		K = e
		goto w
	}
	h = aH
	goto c
j:
	k = -1
	goto f
e:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bh = *I(p.Add(a, v(u(d))+8))
	aC = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4))) = bg & (bh ^ aC)
	F = ar
	G = aB + aC
B:
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+12+F)), 0, 1))))
	if aD == 0 {
		goto C
	}
	H = 0
	aE = G
D:
	J = 1
	aF = aE + J
	if i(u(aD)>>(uint(H)%32))&J == 0 {
		H = H + J
		aE = aF
		goto D
	}
	k = aF
	goto f
E:
	aB = az << 5
	goto e
o:
	az = at + 1
	aA = y + 4
	if u(aA) < u(x) {
		at = az
		y = aA
		z = z + 32
		goto n
	}
	goto E
q:
	ay = A + -8
	if ay != -32 {
		A = ay
		C = C + 1
		goto p
	}
	goto j
C:
	aG = F + 1
	if aG != 4 {
		F = aG
		G = G + 8
		goto B
	}
	goto j
g:
	return
b:
	e = -1
	goto a
x:
	if P != 0 {
		goto F
	}
	aP = O
	n = N<<5 | 31
G:
	U = aP + 4
	if u(L) <= u(U) {
		goto H
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if aQ == 0 {
		aP = U
		n = n + 32
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aQ
	V = 0
	W = n
I:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+V)), 0, 1))))
	if aR == 0 {
		goto J
	}
	X = 0
	aS = W
K:
	Y = 1
	aT = aS + Y
	if i(u(aR)>>(uint(X)%32))&Y == 0 {
		X = X + Y
		aS = aT
		goto K
	}
	e = aT
	goto a
z:
	aO = Q + 1
	if aO != 4 {
		Q = aO
		R = R + 8
		goto y
	}
	goto b
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = P
	ad = 0
	ae = N<<5 + -1
L:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+ad)), 0, 1))))
	if aZ == 0 {
		goto M
	}
	af = 0
	a0 = ae
N:
	ag = 1
	a1 = a0 + ag
	if i(u(aZ)>>(uint(af)%32))&ag == 0 {
		af = af + ag
		a0 = a1
		goto N
	}
	e = a1
	goto a
H:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	bt = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = bs & (bt ^ -1)
	Z = 0
	aa = c + 12
O:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	if aV == 0 {
		goto P
	}
	ab = 0
	aW = n - Z
Q:
	ac = 1
	aX = aW + ac
	if i(u(aV)>>(uint(ab)%32))&ac == 0 {
		ab = ab + ac
		aW = aX
		goto Q
	}
	e = aX
	goto a
J:
	aU = V + 1
	if aU != 4 {
		V = aU
		W = W + 8
		goto I
	}
	goto b
P:
	aY = Z + -8
	if aY != -32 {
		Z = aY
		aa = aa + 1
		goto O
	}
	goto b
M:
	a2 = ad + 1
	if a2 != 4 {
		ad = a2
		ae = ae + 8
		goto L
	}
	goto b
	goto b
}
func Fn28309(m *base.Module, l0 int32) {
	a := m.M
	var g, d, h, c, k, l, n, o, q, r, s, t, w, x, y, z i
	var e, f j
	g = m.G0
	d = g - 32
	m.G0 = d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	if h == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9028, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if k == 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+20)) = 0
	l = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = l | 2
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = e
	n = *I(p.Add(a, u(c)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	*J(p.Add(a, v(u(d))+16)) = e
	m.T0[o].(func(*base.Module, i, i, i))(m, c, l0, d+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if r == 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+24)) = 0
	s = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = s | 2
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = f
	t = *I(p.Add(a, u(c)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	*J(p.Add(a, v(u(d))+8)) = f
	m.T0[w].(func(*base.Module, i, i, i))(m, c, l0, d+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
a:
	y = *I(p.Add(a, v(u(l0))+1688))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6228, 4))) = y
	z = i(*B(p.Add(a, v(u(l0))+1716)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6232, 1))) = b(z)
	m.G0 = d + 32
	return
b:
	return
}
func Fn28336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var C, b, D, n, o, q, r, E, F, e, f, c, s, g, G, t i
	var H, w, x, J, K, L, N, O, h, j, d, y, l, P, z, Q i
	var A, B, R, S i
	_, _ = K, R
	C = m.G0
	b = C - 32
	m.G0 = b
	if l2 == 5 {
		goto a
	}
	if l2 == 1041 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 1088, 4)))
	if n == 0 {
		goto f
	}
	o = n + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 520, 4))) = o
	r = o
g:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 52, 4)))
	e = 1710
	f = 0
	c = -40
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[9]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[10]))), 0, 4)))
	if e < g {
		goto b
	}
	if s+g <= e {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	t = 2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+(e-g)<<(uint(t)%32)+f<<(uint(t)%32))), 0, 4)))
	x = H
i:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l5
	*I(p.Add(a, v(u(b))+16)) = J
	K = Fn9423(m, l0+8, 512, x, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
a:
	m.G0 = b + 32
	return base.B2i32(l2 != 5) & base.B2i32(l2 != 1041)
j:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 52, 4)))
	h = 1711
	j = 0
	d = -40
k:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[9]))), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[10]))), 0, 4)))
	if h < l {
		goto d
	}
	if y+l <= h {
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	z = 2
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+(h-l)<<(uint(z)%32)+j<<(uint(z)%32))), 0, 4)))
	B = Q
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l5
	R = Fn9423(m, l0+8, 512, B, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	goto a
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 520, 4)))
	if q == 0 {
		goto j
	}
	r = q
	goto g
m:
	x = 433701
	goto i
b:
	w = c + 4
	if w != 0 {
		f = s + f
		c = w
		goto h
	}
	goto m
c:
	return 0
e:
	B = 433701
	goto l
d:
	A = d + 4
	if A != 0 {
		j = y + j
		d = A
		goto k
	}
	goto e
	goto e
}
func Fn28352(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var n, c, f, g, o, q, h, k, r, l, s, t i
	var d, w, e, x j
	n = m.G0
	c = n - 64
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = l2
	f = c + 16
	d = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	if v(d+-67908586878892801) < 18310926899920143615 {
		goto b
	}
	g = 0
	Fn9574(m, d, g, c+48, c+52, g, c+56)
	a = m.M
	w = j(*I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4))))
	o = Fn9578(m, d+w, f)
	a = m.M
	if -1 < o {
		goto c
	}
b:
	q = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(q+28)), 0, 4))) = 61
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if 0 < h {
		goto d
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = e
a:
	m.G0 = c + 64
	return
d:
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = k
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 1))) = b(k)
	r = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(l1))+8)) = r
	l = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(l1))+20)) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = 1
	s = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(l1))+4)) = s + 1
	x = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, v(u(l1))+12)) = base.I64_rotl(x, j(32))
	t = base.I32_rem_u_s(h+1900, i(10000))
	*I(p.Add(a, u(l1))) = t
	if l&-2 != 60 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+20)) = 59
	goto a
}
func Fn28355(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var k, c, d, l, n, f, g, o, h, q, r i
	var s, e, t j
	k = m.G0
	c = k - 64
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = l2
	d = c + 16
	s = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	l = Fn9578(m, s, d)
	a = m.M
	if -1 < l {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = 9722255
		*J(p.Add(a, v(u(d))+32)) = 0
	} else {
		n = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(n+28)), 0, 4))) = 61
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if 0 < f {
		g = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = g
		*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 1))) = b(g)
		o = *I(p.Add(a, v(u(c))+28))
		*I(p.Add(a, v(u(l1))+8)) = o
		h = *I(p.Add(a, v(u(c))+16))
		*I(p.Add(a, v(u(l1))+20)) = h
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = 1
		q = *I(p.Add(a, v(u(c))+32))
		*I(p.Add(a, v(u(l1))+4)) = q + 1
		t = *J(p.Add(a, v(u(c))+20))
		*J(p.Add(a, v(u(l1))+12)) = base.I64_rotl(t, j(32))
		r = base.I32_rem_u_s(f+1900, i(10000))
		*I(p.Add(a, u(l1))) = r
		if h&-2 != 60 {
		} else {
			*I(p.Add(a, v(u(l1))+20)) = 59
		}
	} else {
		e = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 1
		*I(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 4))) = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = e
	}
	m.G0 = c + 64
	return
}
func Fn28525(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, c, s, h, t, w, x, b, y, z, A, k, d, B, l, e i
	var C, n, f, o, q, D, g, E, F i
	var G j
	r = m.G0
	c = r - 32
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, u(l0)))
	t = base.I32_div_s(s-h, i(140))
	if u(l1) <= u(t) {
		goto a
	}
	if 30678338 <= u(l1) {
		goto c
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = base.I32_div_s(w-h, i(140))
	b = Fn28527(m, c+12, l1, x, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	A = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	d = A - k
	B = base.I32_div_s(d, i(-140))
	l = z + B*140
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, l, k, d)
d:
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(l0))) = l
	G = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*I(p.Add(a, v(u(b))+8)) = e
	C = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+4)) = G
	*I(p.Add(a, v(u(b))+12)) = C
	*I(p.Add(a, u(b))) = e
	n = *I(p.Add(a, v(u(b))+4))
	f = *I(p.Add(a, v(u(b))+8))
	if n == f {
		goto e
	}
	o = -140
	q = f - n + o
	D = base.I32_rem_u_s(q, i(140))
	*I(p.Add(a, v(u(b))+8)) = f + (D - q) + o
e:
	g = *I(p.Add(a, u(b)))
	if g == 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, g, E-g)
	a = m.M
a:
	m.G0 = c + 32
	return
c:
	Fn28529(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn28876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, t, k, f, w, x, y, l, n, o, z, g, q, h i
	var r, d, j, s, A, B, C i
	if l1 == l2 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l1+(l2-l1) != e {
		goto c
	}
	g = e
	q = l1
d:
	h = l1 + (q - l1)
	if h == g {
		goto e
	}
	r = g
f:
	d = r + -4
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = 0
	*I(p.Add(a, u(d))) = s
	if j == s {
		goto g
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	m.T0[B].(func(*base.Module, i))(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
g:
	if d != h {
		r = d
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+4)) = h
b:
	return l1
c:
	b = l2
	c = l1
h:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = 0
	*I(p.Add(a, u(b))) = k
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, u(c))) = t
	if f == k {
		goto i
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	m.T0[x].(func(*base.Module, i))(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
i:
	l = 4
	n = c + l
	o = b + l
	if o != e {
		b = o
		c = n
		goto h
	}
	z = *I(p.Add(a, v(u(l0))+4))
	g = z
	q = n
	goto d
a:
	return 0
}
func Fn28896(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, E, k, l, g, F, G, K, L, n, o, N, q, O, P, Q i
	var r, R, s, c, e, t, w, S, x, y, f, h, z, T, A, U i
	var d, C, V, W i
	var X, Y, Z j
	D = Fn28892(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == 7 {
		goto e
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(k)
	if k != 1 {
		goto f
	}
	l = i(*B(p.Add(a, v(u(l1))+4)))
	*B(p.Add(a, v(u(l0))+4)) = b(l)
	g = *I(p.Add(a, u(l1)))
	if l != 1 {
		goto g
	}
	*I(p.Add(a, u(l0))) = g
	return
e:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
	if N != 1 {
		goto h
	}
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(q)
	*B(p.Add(a, v(u(l0))+4)) = b(q)
	O = *I(p.Add(a, u(l1)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+l2<<2)), 0, 4)))
	*I(p.Add(a, u(l0))) = Q
	return
b:
	return
f:
	X = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = X
	n = 14
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+n)), 0, 8))) = Y
	o = 8
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 8))) = Z
	return
g:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	K = m.T0[G].(func(*base.Module, i) i)(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*I(p.Add(a, u(l0))) = K
	return
h:
	r = *I(p.Add(a, v(u(l1))+8))
	if u(l2) < u(r) {
		goto i
	}
	R = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(R)
	*I(p.Add(a, u(l0))) = 0
a:
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(W)
	return
i:
	s = *I(p.Add(a, u(l1)))
	c = i(*B(p.Add(a, v(u(l1))+21)))
	if c != 0 {
		goto j
	}
	e = 3
k:
	if c != 0 {
		goto l
	}
	t = 4
m:
	if c != 0 {
		goto n
	}
	w = 4
o:
	S = i(*B(p.Add(a, v(u(l1))+20)))
	if S != 0 {
		goto p
	}
	x = w * r
q:
	y = e*l2 + t + x
	f = s + y
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	switch h + -4 {
	case 0, 1, 2:
		goto c
	case 3, 4:
		goto r
	default:
	}
	z = f + 1
	if c == 0 {
		A = z
		goto d
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	d = T
s:
	C = *I(p.Add(a, v(u(l1))+12))
	if u(C) < u(d) {
		goto t
	}
	if u(y+e) <= u(d) {
		goto u
	}
t:
	V = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(V)
	*I(p.Add(a, u(l0))) = 0
	goto a
d:
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 2))))
	d = U
	goto s
c:
	Fn28795(m, l0, h, f+1, e+-1)
	a = m.M
	goto a
r:
	if c != 0 {
		goto c
	}
	A = f + 1
	goto d
j:
	e = 5
	goto k
l:
	t = 8
	goto m
n:
	w = 6
	goto o
p:
	x = 0
	goto q
u:
	Fn28796(m, l0, h, s+d, C-d)
	a = m.M
	goto a
}
func Fn28926(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, k, z, l, c, n, o, d, q, e, A, C, f, D, r, g i
	var E, h, j, s, F, t, w, G, x i
	y = m.G0
	k = y - 16
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = z - l
	n = 4
	if u(c) < u(n) {
		o = c
	} else {
		o = n
	}
	if u(c) < u(l2) {
		d = o
	} else {
		d = 0
	}
	q = c - d
	if u(q) < u(l2) {
		e = q
	} else {
		e = l2
	}
	if e == 0 {
	} else {
		A = *I(p.Add(a, u(l0)))
		base.MemoryCopy(m, A+l, l1, e)
	}
	C = *I(p.Add(a, v(u(l0))+8))
	f = e + C
	*I(p.Add(a, v(u(l0))+8)) = f
	if c == d {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = l2
		D = *I(p.Add(a, v(u(l0))+4))
		r = D - f
		if u(d) < u(r) {
			g = d
		} else {
			g = r
		}
		if g == 0 {
			x = f
		} else {
			E = *I(p.Add(a, u(l0)))
			h = k + 12 | 3
			j = E + f
			s = 0 - g
			for {
				F = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
				*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(F)
				t = 1
				w = s + t
				if w != 0 {
					h = h + -1
					j = j + t
					s = w
					continue
				}
				break
				break
			}
			G = *I(p.Add(a, v(u(l0))+8))
			x = G
		}
		*I(p.Add(a, v(u(l0))+8)) = x + g
	}
	return
}
func Fn29127(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, g, j, k, l, d, n, o, q, r, s, e, t, w, x i
	var y i
	_, _, _, _ = l, n, w, x
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = l2
	f = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 2))) = h(f)
	*I(p.Add(a, v(u(l0))+104)) = 248717
	c = l0 + 36
	if l1 == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	m.T0[j].(func(*base.Module, i, i, i, i, i, i, i, i))(m, l1, c, l0, 14842768, 0, 248717, 508539, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn9520(m, c, l0, 0)
	a = m.M
	d = 0
	*B(p.Add(a, v(u(l0))+108)) = b(d)
	*I(p.Add(a, v(u(l0))+96)) = 919
	*I(p.Add(a, v(u(l0))+104)) = 87854
	n = Fn9550(m, l0)
	a = m.M
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	m.T0[q].(func(*base.Module, i, i, i, i, i))(m, l1, d, 248717, 508539, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = i(*B(p.Add(a, u(l0))))
	if s&15 != 0 {
		goto d
	}
	e = 0
	t = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if t == e {
		goto b
	}
d:
	w = Fn9547(m, l0, 0)
	a = m.M
b:
	y = 1
	*H(p.Add(a, v(u(l0))+108)) = h(y)
	*I(p.Add(a, v(u(l0))+92)) = l2
	*I(p.Add(a, v(u(l0))+100)) = 248717
	return
c:
	x = Fn9520(m, c, l0, 0)
	a = m.M
	goto b
a:
	return
}
func Fn29161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var f, a, c, g, d, h, l, n, o, q, r, s, t, e, w, x i
	var y j
	_, _ = s, w
	f = m.G0
	a = f - 48
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = 10213084
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	c = Fn27255(m)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 4))) = c
	d = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 6944, 4)))
	if d == 0 {
		goto c
	}
	*I(p.Add(b, v(u(a))+28)) = d
c:
	*I(p.Add(b, v(u(c))+v(k[11]))) = a + 24
	h = Fn24184(m, c, 9, l0, 1)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if h != 0 {
		e = 0
		goto d
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = l3
	*I(p.Add(b, v(u(a))+40)) = l2
	*I(p.Add(b, v(u(a))+36)) = l0
	*I(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+12)) = 9
	*I(p.Add(b, v(u(a))+16)) = a + 36
	n = *I(p.Add(b, v(u(a))+32))
	o = Fn29150(m, n, l1, a+12)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	e = o
d:
	w = Fn20532(m, a+24)
	b = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = a + 48
		return e
	}
a:
	return 0
b:
	r = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	s = Fn20532(m, a+24)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	goto a
}
func Fn29527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, A, g, C, e, D, E, F, l, n, G, o, H, J, K, L i
	var c, h, N, j, O, f, P, Q, R, q, r, S, s, T, U, V i
	var W, d, t, X, Y, w, Z, aa, ab, ac, x, ad, y, ae, af, ag i
	var ah, z i
	_, _, _, _ = Z, ab, ae, ag
	k = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	switch A + -2 {
	case 0, 2:
		goto d
	default:
		h = k
	}
e:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	switch N + -2 {
	case 0, 2:
		goto f
	default:
		t = k
	}
g:
	if h == 0 {
		goto h
	}
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(X)
	Y = 1
	*B(p.Add(a, v(u(l0))+92)) = b(Y)
	*I(p.Add(a, v(u(l0))+96)) = 2
	w = 3
	*I(p.Add(a, v(u(l0))+32)) = w
	*I(p.Add(a, v(u(l0))+16)) = w
	Z = Fn29517(m, l2, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	ab = Fn29517(m, l2, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
h:
	if t == 0 {
		z = h
		goto i
	}
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(x)
	ad = 0
	*B(p.Add(a, v(u(l0))+92)) = b(ad)
	y = 3
	*I(p.Add(a, v(u(l0))+96)) = y
	*I(p.Add(a, v(u(l0))+32)) = 2
	*I(p.Add(a, v(u(l0))+16)) = y
	ae = Fn29517(m, l2, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	ag = Fn29517(m, l2, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	z = x
i:
	return z
d:
	g = 0
	C = Fn29551(m, l1)
	a = m.M
	if C != 0 {
		c = g
		goto a
	}
	e = l1 + 8
	D = Fn29550(m, e)
	a = m.M
	if D != 0 {
		c = g
		goto a
	}
	E = Fn29552(m, l1)
	a = m.M
	if E == 0 {
		c = g
		goto a
	}
	F = Fn29553(m, l1)
	a = m.M
	if F != 0 {
		goto j
	}
	l = 0
	n = Fn29522(m, e)
	a = m.M
	G = Fn29526(m, e)
	a = m.M
	if n != l-G {
		c = l
		goto a
	}
	if n != 0 {
		c = 1
		goto a
	}
j:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	K = Fn29554(m, e)
	a = m.M
	L = Fn29555(m, H, J, K)
	a = m.M
	c = base.B2i32(L == -1)
a:
	h = c
	goto e
f:
	j = 0
	O = Fn29553(m, l1)
	a = m.M
	if O != 0 {
		d = j
		goto b
	}
	f = l1 + 8
	P = Fn29524(m, f)
	a = m.M
	if P != 0 {
		d = j
		goto b
	}
	Q = Fn29556(m, l1)
	a = m.M
	if Q == 0 {
		d = j
		goto b
	}
	R = Fn29551(m, l1)
	a = m.M
	if R != 0 {
		goto k
	}
	q = 0
	r = Fn29523(m, f)
	a = m.M
	S = Fn29525(m, f)
	a = m.M
	if r != q-S {
		d = q
		goto b
	}
	if r != 0 {
		d = 1
		goto b
	}
k:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	V = Fn29557(m, f)
	a = m.M
	W = Fn29555(m, T, U, V)
	a = m.M
	d = base.B2i32(W == -1)
b:
	t = d
	goto g
c:
	return 0
}
func Fn29973(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, g, c i
	var h, j, k, e, l, f, n, o, q, r, s, w, x, y, z d
	t = m.G0
	b = t - 16
	m.G0 = b
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = h
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, u(b))) = k
	if base.F64_lt(base.F64_sub(j, h), d(6.283185307179586)) == 0 {
		goto a
	}
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	l = base.F64_sub(e, k)
	if base.F64_lt(l, d(6.283185307179586)) == 0 {
		goto a
	}
	f = Fn29860(m, b+8, b)
	a = m.M
	if base.F64_lt(f, d(0)) != 0 {
		goto c
	}
	n = f
d:
	o = *D(p.Add(a, v(u(b))+8))
	q = base.F64_add(n, o)
	if base.F64_gt(q, j) == 0 {
		goto a
	}
	r = base.F64_add(l, base.F64_add(q, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(r, e)), d(3.141592653589793)) != 0 {
		goto e
	}
	s = r
f:
	if base.F64_lt(s, o) != 0 {
		c = 1
		goto b
	}
a:
	g = 1
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if base.F64_lt(w, x) != 0 {
		c = g
		goto b
	}
	y = *D(p.Add(a, v(u(l0))+8))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	if base.F64_gt(y, z) != 0 {
		c = g
		goto b
	}
	c = 0
b:
	m.G0 = b + 16
	return c
c:
	n = base.F64_add(f, d(6.283185307179586))
	goto d
e:
	s = e
	goto f
}
func Fn30010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, l, n, c, o, q, r, e, s, t, f, w, x, y, z i
	var g, A, h, C, D, E, F, j i
	_, _, _, _ = w, y, C, E
	d = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	switch k + -2 {
	case 0, 2:
		goto b
	default:
		c = d
	}
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	switch o + -2 {
	case 0, 2:
		goto d
	default:
		e = d
	}
e:
	if c == 0 {
		goto f
	}
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(s)
	t = 1
	*B(p.Add(a, v(u(l0))+92)) = b(t)
	*I(p.Add(a, v(u(l0))+96)) = 2
	f = 3
	*I(p.Add(a, v(u(l0))+32)) = f
	*I(p.Add(a, v(u(l0))+16)) = f
	w = Fn30000(m, l2, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	y = Fn30000(m, l2, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	if e == 0 {
		j = c
		goto g
	}
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(g)
	A = 0
	*B(p.Add(a, v(u(l0))+92)) = b(A)
	h = 3
	*I(p.Add(a, v(u(l0))+96)) = h
	*I(p.Add(a, v(u(l0))+32)) = 2
	*I(p.Add(a, v(u(l0))+16)) = h
	C = Fn30000(m, l2, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	E = Fn30000(m, l2, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = g
g:
	return j
b:
	l = Fn30003(m, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		c = l
		goto c
	}
a:
	return 0
d:
	q = Fn30004(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
	goto e
}
func Fn30110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	a := m.M
	var l, c, n, o, q, r, s, h, e, j, t i
	var w, x, y, k, z, A, f, g d
	l = m.G0
	c = l - 16
	m.G0 = c
	n = base.AtomicLoad32_8u(m, i(0), i(18367576))
	if n&1 != 0 {
		goto a
	}
	o = Fn8947(m, 18367576)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o == 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18367568, 8))) = 4614256656552045848
	Fn8949(m, 18367576)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.F64_abs(y)
	s = m.G0
	h = 16
	e = s - h
	m.G0 = e
	j = Fn29441(m, c+8, 18367568, e+15)
	a = m.M
	m.G0 = e + h
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(j)
	if j != 0 {
		goto d
	}
	g = base.F64_sub(x, w)
c:
	m.G0 = c + 16
	return g
b:
	return d(0)
d:
	t = 0
	k = *D(p.Add(a, base.MemoryEA(m, 0, 18367568, 8)))
	z = *D(p.Add(a, u(l1)))
	A = *D(p.Add(a, u(l0)))
	f = base.F64_add(z, A)
	if base.F64_ge(f, d(0)) != t {
		g = base.F64_sub(k, f)
		goto c
	}
	g = base.F64_sub(base.F64_neg(k), f)
	goto c
}
func Fn30732(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, A, g, C, e, D, E, F, l, n, G, o, H, J, K, L i
	var c, h, N, j, O, f, P, Q, R, q, r, S, s, T, U, V i
	var W, d, t, X, Y, w, Z, aa, ab, ac, x, ad, y, ae, af, ag i
	var ah, z i
	_, _, _, _ = Z, ab, ae, ag
	k = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	switch A + -2 {
	case 0, 2:
		goto d
	default:
		h = k
	}
e:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	switch N + -2 {
	case 0, 2:
		goto f
	default:
		t = k
	}
g:
	if h == 0 {
		goto h
	}
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(X)
	Y = 1
	*B(p.Add(a, v(u(l0))+92)) = b(Y)
	*I(p.Add(a, v(u(l0))+96)) = 2
	w = 3
	*I(p.Add(a, v(u(l0))+32)) = w
	*I(p.Add(a, v(u(l0))+16)) = w
	Z = Fn29517(m, l2, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	ab = Fn29517(m, l2, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
h:
	if t == 0 {
		z = h
		goto i
	}
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(x)
	ad = 0
	*B(p.Add(a, v(u(l0))+92)) = b(ad)
	y = 3
	*I(p.Add(a, v(u(l0))+96)) = y
	*I(p.Add(a, v(u(l0))+32)) = 2
	*I(p.Add(a, v(u(l0))+16)) = y
	ae = Fn29517(m, l2, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	ag = Fn29517(m, l2, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	z = x
i:
	return z
d:
	g = 0
	C = Fn29551(m, l1)
	a = m.M
	if C != 0 {
		c = g
		goto a
	}
	e = l1 + 8
	D = Fn29550(m, e)
	a = m.M
	if D != 0 {
		c = g
		goto a
	}
	E = Fn29552(m, l1)
	a = m.M
	if E == 0 {
		c = g
		goto a
	}
	F = Fn29553(m, l1)
	a = m.M
	if F != 0 {
		goto j
	}
	l = 0
	n = Fn29522(m, e)
	a = m.M
	G = Fn29526(m, e)
	a = m.M
	if n != l-G {
		c = l
		goto a
	}
	if n != 0 {
		c = 1
		goto a
	}
j:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	K = Fn29554(m, e)
	a = m.M
	L = Fn29555(m, H, J, K)
	a = m.M
	c = base.B2i32(L == -1)
a:
	h = c
	goto e
f:
	j = 0
	O = Fn29553(m, l1)
	a = m.M
	if O != 0 {
		d = j
		goto b
	}
	f = l1 + 8
	P = Fn29524(m, f)
	a = m.M
	if P != 0 {
		d = j
		goto b
	}
	Q = Fn29556(m, l1)
	a = m.M
	if Q == 0 {
		d = j
		goto b
	}
	R = Fn29551(m, l1)
	a = m.M
	if R != 0 {
		goto k
	}
	q = 0
	r = Fn29523(m, f)
	a = m.M
	S = Fn29525(m, f)
	a = m.M
	if r != q-S {
		d = q
		goto b
	}
	if r != 0 {
		d = 1
		goto b
	}
k:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	V = Fn29557(m, f)
	a = m.M
	W = Fn29555(m, T, U, V)
	a = m.M
	d = base.B2i32(W == -1)
b:
	t = d
	goto g
c:
	return 0
}
func Fn30897(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, q, d, r, s, f, g, t, h, w, x, y, z, c, A, k i
	var l, n, C, o, D, E i
	var F, G, H, K, L, N, O, P j
	e = 0
	q = Fn30917(m, l1)
	a = m.M
	if q != 0 {
		c = e
		goto a
	}
	d = l1 + 8
	r = Fn30916(m, d)
	a = m.M
	if r != 0 {
		c = e
		goto a
	}
	s = Fn30918(m, l1)
	a = m.M
	if s == 0 {
		c = e
		goto a
	}
	f = 0
	g = Fn30888(m, d)
	a = m.M
	t = Fn30919(m, d)
	a = m.M
	if g != f-t {
		c = f
		goto a
	}
	if g != 0 {
		c = 1
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	y = Fn30920(m, d)
	a = m.M
	z = Fn29555(m, w, x, y)
	a = m.M
	c = base.B2i32(z == -1)
a:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 236, 4)))
	k = 1
	l = c & base.B2i32(A == k)
	if l != k {
		goto c
	}
	n = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = n
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 1))) = b(C)
	o = 80
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = F
	G = *J(p.Add(a, v(u(l1))+72))
	*J(p.Add(a, v(u(l0))+8)) = G
	H = *J(p.Add(a, v(u(l1))+144))
	*J(p.Add(a, v(u(l0))+64)) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = K
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l1+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 8))) = L
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l1+176)), 0, 8)))
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1+184)), 0, 8)))
	P = *J(p.Add(a, v(u(l1))+168))
	*I(p.Add(a, v(u(l0))+40)) = 3
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+144)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+136)), 0, 8))) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = P
	Fn30884(m, l2, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+40)) = 4
	Fn30884(m, l2, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
c:
	return l
b:
	return 0
}
func Fn31034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, A, g, C, e, D, E, F, l, n, G, o, H, J, K, L i
	var c, h, N, j, O, f, P, Q, R, q, r, S, s, T, U, V i
	var W, d, t, X, Y, w, Z, aa, ab, ac, x, ad, y, ae, af, ag i
	var ah, z i
	_, _, _, _ = Z, ab, ae, ag
	k = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	switch A + -2 {
	case 0, 2:
		goto d
	default:
		h = k
	}
e:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	switch N + -2 {
	case 0, 2:
		goto f
	default:
		t = k
	}
g:
	if h == 0 {
		goto h
	}
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(X)
	Y = 1
	*B(p.Add(a, v(u(l0))+92)) = b(Y)
	*I(p.Add(a, v(u(l0))+96)) = 2
	w = 3
	*I(p.Add(a, v(u(l0))+32)) = w
	*I(p.Add(a, v(u(l0))+16)) = w
	Z = Fn29517(m, l2, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	ab = Fn29517(m, l2, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
h:
	if t == 0 {
		z = h
		goto i
	}
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(x)
	ad = 0
	*B(p.Add(a, v(u(l0))+92)) = b(ad)
	y = 3
	*I(p.Add(a, v(u(l0))+96)) = y
	*I(p.Add(a, v(u(l0))+32)) = 2
	*I(p.Add(a, v(u(l0))+16)) = y
	ae = Fn29517(m, l2, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	ag = Fn29517(m, l2, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	z = x
i:
	return z
d:
	g = 0
	C = Fn29551(m, l1)
	a = m.M
	if C != 0 {
		c = g
		goto a
	}
	e = l1 + 8
	D = Fn29550(m, e)
	a = m.M
	if D != 0 {
		c = g
		goto a
	}
	E = Fn29552(m, l1)
	a = m.M
	if E == 0 {
		c = g
		goto a
	}
	F = Fn29553(m, l1)
	a = m.M
	if F != 0 {
		goto j
	}
	l = 0
	n = Fn29522(m, e)
	a = m.M
	G = Fn29526(m, e)
	a = m.M
	if n != l-G {
		c = l
		goto a
	}
	if n != 0 {
		c = 1
		goto a
	}
j:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	K = Fn29554(m, e)
	a = m.M
	L = Fn29555(m, H, J, K)
	a = m.M
	c = base.B2i32(L == -1)
a:
	h = c
	goto e
f:
	j = 0
	O = Fn29553(m, l1)
	a = m.M
	if O != 0 {
		d = j
		goto b
	}
	f = l1 + 8
	P = Fn29524(m, f)
	a = m.M
	if P != 0 {
		d = j
		goto b
	}
	Q = Fn29556(m, l1)
	a = m.M
	if Q == 0 {
		d = j
		goto b
	}
	R = Fn29551(m, l1)
	a = m.M
	if R != 0 {
		goto k
	}
	q = 0
	r = Fn29523(m, f)
	a = m.M
	S = Fn29525(m, f)
	a = m.M
	if r != q-S {
		d = q
		goto b
	}
	if r != 0 {
		d = 1
		goto b
	}
k:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	V = Fn29557(m, f)
	a = m.M
	W = Fn29555(m, T, U, V)
	a = m.M
	d = base.B2i32(W == -1)
b:
	t = d
	goto g
c:
	return 0
}
func Fn32077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var g, b, h, d, k, l, n, o, q, e, r, s, t, w, c, f i
	var x i
	var y, z j
	g = m.G0
	b = g - 32
	m.G0 = b
	Fn32007(m, b+8, l0, l1, l2, l3, l4, l6, l7, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if l8 == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if d != k {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	if l != n {
		goto a
	}
	o = *I(p.Add(a, v(u(l2))+8))
	q = *I(p.Add(a, v(u(l5))+4))
	if o != q {
		goto a
	}
	e = l2 + 4
	if d != 0 {
		goto c
	}
	r = Fn31338(m, l6, l5, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = r
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if f == 0 {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if x <= c {
		goto f
	}
e:
	y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	*J(p.Add(a, v(u(l0))+24)) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = c
	z = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = z
f:
	*I(p.Add(a, v(u(l0))+40)) = f + 1
a:
	m.G0 = b + 32
	return
b:
	return
c:
	t = Fn31982(m, l7, l5, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = t
	goto d
}
func Fn32363(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, A, g, C, e, D, E, F, l, n, G, o, H, J, K, L i
	var c, h, N, j, O, f, P, Q, R, q, r, S, s, T, U, V i
	var W, d, t, X, Y, w, Z, aa, ab, ac, x, ad, y, ae, af, ag i
	var ah, z i
	_, _, _, _ = Z, ab, ae, ag
	k = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	switch A + -2 {
	case 0, 2:
		goto d
	default:
		h = k
	}
e:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	switch N + -2 {
	case 0, 2:
		goto f
	default:
		t = k
	}
g:
	if h == 0 {
		goto h
	}
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(X)
	Y = 1
	*B(p.Add(a, v(u(l0))+92)) = b(Y)
	*I(p.Add(a, v(u(l0))+96)) = 2
	w = 3
	*I(p.Add(a, v(u(l0))+32)) = w
	*I(p.Add(a, v(u(l0))+16)) = w
	Z = Fn29517(m, l2, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	ab = Fn29517(m, l2, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
h:
	if t == 0 {
		z = h
		goto i
	}
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(x)
	ad = 0
	*B(p.Add(a, v(u(l0))+92)) = b(ad)
	y = 3
	*I(p.Add(a, v(u(l0))+96)) = y
	*I(p.Add(a, v(u(l0))+32)) = 2
	*I(p.Add(a, v(u(l0))+16)) = y
	ae = Fn29517(m, l2, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	ag = Fn29517(m, l2, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	z = x
i:
	return z
d:
	g = 0
	C = Fn29551(m, l1)
	a = m.M
	if C != 0 {
		c = g
		goto a
	}
	e = l1 + 8
	D = Fn29550(m, e)
	a = m.M
	if D != 0 {
		c = g
		goto a
	}
	E = Fn29552(m, l1)
	a = m.M
	if E == 0 {
		c = g
		goto a
	}
	F = Fn29553(m, l1)
	a = m.M
	if F != 0 {
		goto j
	}
	l = 0
	n = Fn29522(m, e)
	a = m.M
	G = Fn29526(m, e)
	a = m.M
	if n != l-G {
		c = l
		goto a
	}
	if n != 0 {
		c = 1
		goto a
	}
j:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	K = Fn29554(m, e)
	a = m.M
	L = Fn29555(m, H, J, K)
	a = m.M
	c = base.B2i32(L == -1)
a:
	h = c
	goto e
f:
	j = 0
	O = Fn29553(m, l1)
	a = m.M
	if O != 0 {
		d = j
		goto b
	}
	f = l1 + 8
	P = Fn29524(m, f)
	a = m.M
	if P != 0 {
		d = j
		goto b
	}
	Q = Fn29556(m, l1)
	a = m.M
	if Q == 0 {
		d = j
		goto b
	}
	R = Fn29551(m, l1)
	a = m.M
	if R != 0 {
		goto k
	}
	q = 0
	r = Fn29523(m, f)
	a = m.M
	S = Fn29525(m, f)
	a = m.M
	if r != q-S {
		d = q
		goto b
	}
	if r != 0 {
		d = 1
		goto b
	}
k:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	V = Fn29557(m, f)
	a = m.M
	W = Fn29555(m, T, U, V)
	a = m.M
	d = base.B2i32(W == -1)
b:
	t = d
	goto g
c:
	return 0
}
func Fn32391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, A, g, C, e, D, E, F, l, n, G, o, H, J, K, L i
	var c, h, N, j, O, f, P, Q, R, q, r, S, s, T, U, V i
	var W, d, t, X, Y, w, Z, aa, ab, ac, x, ad, y, ae, af, ag i
	var ah, z i
	_, _, _, _ = Z, ab, ae, ag
	k = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	switch A + -2 {
	case 0, 2:
		goto d
	default:
		h = k
	}
e:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	switch N + -2 {
	case 0, 2:
		goto f
	default:
		t = k
	}
g:
	if h == 0 {
		goto h
	}
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(X)
	Y = 1
	*B(p.Add(a, v(u(l0))+92)) = b(Y)
	*I(p.Add(a, v(u(l0))+96)) = 2
	w = 3
	*I(p.Add(a, v(u(l0))+32)) = w
	*I(p.Add(a, v(u(l0))+16)) = w
	Z = Fn29517(m, l2, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	ab = Fn29517(m, l2, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
h:
	if t == 0 {
		z = h
		goto i
	}
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(x)
	ad = 0
	*B(p.Add(a, v(u(l0))+92)) = b(ad)
	y = 3
	*I(p.Add(a, v(u(l0))+96)) = y
	*I(p.Add(a, v(u(l0))+32)) = 2
	*I(p.Add(a, v(u(l0))+16)) = y
	ae = Fn29517(m, l2, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	ag = Fn29517(m, l2, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	z = x
i:
	return z
d:
	g = 0
	C = Fn29551(m, l1)
	a = m.M
	if C != 0 {
		c = g
		goto a
	}
	e = l1 + 8
	D = Fn29550(m, e)
	a = m.M
	if D != 0 {
		c = g
		goto a
	}
	E = Fn29552(m, l1)
	a = m.M
	if E == 0 {
		c = g
		goto a
	}
	F = Fn29553(m, l1)
	a = m.M
	if F != 0 {
		goto j
	}
	l = 0
	n = Fn29522(m, e)
	a = m.M
	G = Fn29526(m, e)
	a = m.M
	if n != l-G {
		c = l
		goto a
	}
	if n != 0 {
		c = 1
		goto a
	}
j:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	K = Fn29554(m, e)
	a = m.M
	L = Fn29555(m, H, J, K)
	a = m.M
	c = base.B2i32(L == -1)
a:
	h = c
	goto e
f:
	j = 0
	O = Fn29553(m, l1)
	a = m.M
	if O != 0 {
		d = j
		goto b
	}
	f = l1 + 8
	P = Fn29524(m, f)
	a = m.M
	if P != 0 {
		d = j
		goto b
	}
	Q = Fn29556(m, l1)
	a = m.M
	if Q == 0 {
		d = j
		goto b
	}
	R = Fn29551(m, l1)
	a = m.M
	if R != 0 {
		goto k
	}
	q = 0
	r = Fn29523(m, f)
	a = m.M
	S = Fn29525(m, f)
	a = m.M
	if r != q-S {
		d = q
		goto b
	}
	if r != 0 {
		d = 1
		goto b
	}
k:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	V = Fn29557(m, f)
	a = m.M
	W = Fn29555(m, T, U, V)
	a = m.M
	d = base.B2i32(W == -1)
b:
	t = d
	goto g
c:
	return 0
}
func Fn32567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var g, b, h, d, k, l, n, o, q, e, r, s, t, w, c, f i
	var x i
	var y, z j
	g = m.G0
	b = g - 32
	m.G0 = b
	Fn32498(m, b+8, l0, l1, l2, l3, l4, l6, l7, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if l8 == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if d != k {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	if l != n {
		goto a
	}
	o = *I(p.Add(a, v(u(l2))+8))
	q = *I(p.Add(a, v(u(l5))+4))
	if o != q {
		goto a
	}
	e = l2 + 4
	if d != 0 {
		goto c
	}
	r = Fn31982(m, l6, l5, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = r
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if f == 0 {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if x <= c {
		goto f
	}
e:
	y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	*J(p.Add(a, v(u(l0))+24)) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = c
	z = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = z
f:
	*I(p.Add(a, v(u(l0))+40)) = f + 1
a:
	m.G0 = b + 32
	return
b:
	return
c:
	t = Fn31338(m, l7, l5, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = t
	goto d
}
func Fn32771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, l, n, c, o, q, r, e, s, t, f, w, x, y, z i
	var g, A, h, C, D, E, F, j i
	_, _, _, _ = w, y, C, E
	d = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	switch k + -2 {
	case 0, 2:
		goto b
	default:
		c = d
	}
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	switch o + -2 {
	case 0, 2:
		goto d
	default:
		e = d
	}
e:
	if c == 0 {
		goto f
	}
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(s)
	t = 1
	*B(p.Add(a, v(u(l0))+92)) = b(t)
	*I(p.Add(a, v(u(l0))+96)) = 2
	f = 3
	*I(p.Add(a, v(u(l0))+32)) = f
	*I(p.Add(a, v(u(l0))+16)) = f
	w = Fn30000(m, l2, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	y = Fn30000(m, l2, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	if e == 0 {
		j = c
		goto g
	}
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(g)
	A = 0
	*B(p.Add(a, v(u(l0))+92)) = b(A)
	h = 3
	*I(p.Add(a, v(u(l0))+96)) = h
	*I(p.Add(a, v(u(l0))+32)) = 2
	*I(p.Add(a, v(u(l0))+16)) = h
	C = Fn30000(m, l2, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	E = Fn30000(m, l2, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = g
g:
	return j
b:
	l = Fn30003(m, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		c = l
		goto c
	}
a:
	return 0
d:
	q = Fn30004(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
	goto e
}
func Fn32903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, g, c i
	var h, j, k, e, l, f, n, o, q, r, s, w, x, y, z d
	t = m.G0
	b = t - 16
	m.G0 = b
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = h
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, u(b))) = k
	if base.F64_lt(base.F64_sub(j, h), d(6.283185307179586)) == 0 {
		goto a
	}
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	l = base.F64_sub(e, k)
	if base.F64_lt(l, d(6.283185307179586)) == 0 {
		goto a
	}
	f = Fn29860(m, b+8, b)
	a = m.M
	if base.F64_lt(f, d(0)) != 0 {
		goto c
	}
	n = f
d:
	o = *D(p.Add(a, v(u(b))+8))
	q = base.F64_add(n, o)
	if base.F64_gt(q, j) == 0 {
		goto a
	}
	r = base.F64_add(l, base.F64_add(q, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(r, e)), d(3.141592653589793)) != 0 {
		goto e
	}
	s = r
f:
	if base.F64_lt(s, o) != 0 {
		c = 1
		goto b
	}
a:
	g = 1
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	if base.F64_lt(w, x) != 0 {
		c = g
		goto b
	}
	y = *D(p.Add(a, v(u(l0))+16))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	if base.F64_gt(y, z) != 0 {
		c = g
		goto b
	}
	c = 0
b:
	m.G0 = b + 16
	return c
c:
	n = base.F64_add(f, d(6.283185307179586))
	goto d
e:
	s = e
	goto f
}
func Fn32946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, c, d, e, k, l, n i
	var o, q, r, s, t, w, x, y j
	f = Fn32936(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 260, 4)))
	c = 1
	d = f & base.B2i32(h == c)
	if d != c {
		goto b
	}
	e = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = e
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 1))) = b(k)
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = o
	q = *J(p.Add(a, v(u(l1))+96))
	*J(p.Add(a, v(u(l0))+8)) = q
	r = *J(p.Add(a, v(u(l1))+168))
	*J(p.Add(a, v(u(l0))+64)) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1+176)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = s
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+184)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = t
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1+200)), 0, 8)))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1+208)), 0, 8)))
	y = *J(p.Add(a, v(u(l1))+192))
	*I(p.Add(a, v(u(l0))+40)) = 3
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+144)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+136)), 0, 8))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = y
	Fn32933(m, l2, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+40)) = 4
	Fn32933(m, l2, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return d
a:
	return 0
}
func Fn33067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, l, n, c, o, q, r, e, s, t, f, w, x, y, z i
	var g, A, h, C, D, E, F, j i
	_, _, _, _ = w, y, C, E
	d = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	switch k + -2 {
	case 0, 2:
		goto b
	default:
		c = d
	}
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	switch o + -2 {
	case 0, 2:
		goto d
	default:
		e = d
	}
e:
	if c == 0 {
		goto f
	}
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(s)
	t = 1
	*B(p.Add(a, v(u(l0))+92)) = b(t)
	*I(p.Add(a, v(u(l0))+96)) = 2
	f = 3
	*I(p.Add(a, v(u(l0))+32)) = f
	*I(p.Add(a, v(u(l0))+16)) = f
	w = Fn30000(m, l2, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	y = Fn30000(m, l2, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	if e == 0 {
		j = c
		goto g
	}
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(g)
	A = 0
	*B(p.Add(a, v(u(l0))+92)) = b(A)
	h = 3
	*I(p.Add(a, v(u(l0))+96)) = h
	*I(p.Add(a, v(u(l0))+32)) = 2
	*I(p.Add(a, v(u(l0))+16)) = h
	C = Fn30000(m, l2, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	E = Fn30000(m, l2, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = g
g:
	return j
b:
	l = Fn30003(m, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		c = l
		goto c
	}
a:
	return 0
d:
	q = Fn30004(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
	goto e
}
func Fn33734(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	a := m.M
	var c, e, n, s, g, f, o, t, F, G, H, I, q, r j
	var K, b, w, x, y, z, h, L, A, B, C, D, k, N, O, E i
	var l i
	var P, Q d
	c = 0
	K = m.G0
	b = K - 32
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = l2
	*J(p.Add(a, v(u(b))+16)) = l1
	e = -4611967493404098560
	n = l2 & 9223372036854775807
	s = 9223090561878065152
	if n == s {
		goto g
	}
	w = base.B2i32(v(s) < v(n))
h:
	if w != 0 {
		z = 1
		goto c
	}
	if base.B2i32(c|l1|(4611404543450677248|n) == 0) == 0 {
		goto i
	}
	h = 0
a:
	if -1 < h {
		goto j
	}
	Fn33732(m, 1475468, 1407481, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	q = 9223231299366420480
	r = c
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = q
	m.G0 = b + 32
	return
j:
	g = 0
	f = -4611967493404098560
	o = l2 & 9223372036854775807
	t = 9223090561878065152
	if o == t {
		goto k
	}
	A = base.B2i32(v(t) < v(o))
l:
	if A != 0 {
		D = 1
		goto f
	}
	if base.B2i32(g|l1|(4611404543450677248|o) == 0) == 0 {
		goto m
	}
	k = 0
b:
	if k != 0 {
		goto n
	}
	Fn33733(m, 1475468, 213920)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	q = -281474976710656
	r = 0
	goto e
c:
	h = z
	goto a
g:
	w = base.B2i32(l1 != c)
	goto h
i:
	if e&l2 < 0 {
		goto o
	}
	if l2 == e {
		goto p
	}
	x = base.B2i32(l2 < e)
q:
	if x == 0 {
		goto r
	}
	h = -1
	goto a
o:
	if l2 == e {
		goto s
	}
	y = base.B2i32(e < l2)
t:
	if y == 0 {
		goto u
	}
	h = -1
	goto a
r:
	h = base.B2i32(l1^c|(l2^e) != 0)
	goto a
p:
	x = base.B2i32(v(l1) < v(c))
	goto q
u:
	z = base.B2i32(l1^c|(l2^e) != 0)
	goto c
s:
	y = base.B2i32(v(c) < v(l1))
	goto t
d:
	return
n:
	O = m.G0
	E = 16
	l = O - E
	m.G0 = l
	P = Fn9604(m, l1, l2)
	a = m.M
	Q = Fn9284(m, P)
	a = m.M
	Fn9596(m, l, Q)
	a = m.M
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, v(u(b))+8)) = F
	G = *J(p.Add(a, u(l)))
	*J(p.Add(a, u(b))) = G
	m.G0 = l + E
	H = *J(p.Add(a, v(u(b))+8))
	I = *J(p.Add(a, u(b)))
	q = H
	r = I
	goto e
f:
	k = D
	goto b
k:
	A = base.B2i32(l1 != g)
	goto l
m:
	if f&l2 < 0 {
		goto v
	}
	if l2 == f {
		goto w
	}
	B = base.B2i32(l2 < f)
x:
	if B == 0 {
		goto y
	}
	k = -1
	goto b
v:
	if l2 == f {
		goto z
	}
	C = base.B2i32(f < l2)
A:
	if C == 0 {
		goto B
	}
	k = -1
	goto b
y:
	k = base.B2i32(l1^g|(l2^f) != 0)
	goto b
w:
	B = base.B2i32(v(l1) < v(g))
	goto x
B:
	D = base.B2i32(l1^g|(l2^f) != 0)
	goto f
z:
	C = base.B2i32(v(g) < v(l1))
	goto A
}
func Fn34027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var g, b, h, d, k, l, n, o, q, e, r, s, t, w, c, f i
	var x i
	var y, z j
	g = m.G0
	b = g - 32
	m.G0 = b
	Fn33957(m, b+8, l0, l1, l2, l3, l4, l6, l7, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if l8 == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if d != k {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	if l != n {
		goto a
	}
	o = *I(p.Add(a, v(u(l2))+8))
	q = *I(p.Add(a, v(u(l5))+4))
	if o != q {
		goto a
	}
	e = l2 + 4
	if d != 0 {
		goto c
	}
	r = Fn33336(m, l6, l5, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = r
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if f == 0 {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if x <= c {
		goto f
	}
e:
	y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	*J(p.Add(a, v(u(l0))+24)) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = c
	z = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = z
f:
	*I(p.Add(a, v(u(l0))+40)) = f + 1
a:
	m.G0 = b + 32
	return
b:
	return
c:
	t = Fn33932(m, l7, l5, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = t
	goto d
}
func Fn34351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, l, n, c, o, q, r, e, s, t, f, w, x, y, z i
	var g, A, h, C, D, E, F, j i
	_, _, _, _ = w, y, C, E
	d = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	switch k + -2 {
	case 0, 2:
		goto b
	default:
		c = d
	}
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	switch o + -2 {
	case 0, 2:
		goto d
	default:
		e = d
	}
e:
	if c == 0 {
		goto f
	}
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(s)
	t = 1
	*B(p.Add(a, v(u(l0))+92)) = b(t)
	*I(p.Add(a, v(u(l0))+96)) = 2
	f = 3
	*I(p.Add(a, v(u(l0))+32)) = f
	*I(p.Add(a, v(u(l0))+16)) = f
	w = Fn30000(m, l2, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	y = Fn30000(m, l2, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	if e == 0 {
		j = c
		goto g
	}
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(g)
	A = 0
	*B(p.Add(a, v(u(l0))+92)) = b(A)
	h = 3
	*I(p.Add(a, v(u(l0))+96)) = h
	*I(p.Add(a, v(u(l0))+32)) = 2
	*I(p.Add(a, v(u(l0))+16)) = h
	C = Fn30000(m, l2, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	E = Fn30000(m, l2, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = g
g:
	return j
b:
	l = Fn30003(m, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		c = l
		goto c
	}
a:
	return 0
d:
	q = Fn30004(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
	goto e
}
func Fn34379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, l, n, c, o, q, r, e, s, t, f, w, x, y, z i
	var g, A, h, C, D, E, F, j i
	_, _, _, _ = w, y, C, E
	d = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	switch k + -2 {
	case 0, 2:
		goto b
	default:
		c = d
	}
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	switch o + -2 {
	case 0, 2:
		goto d
	default:
		e = d
	}
e:
	if c == 0 {
		goto f
	}
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(s)
	t = 1
	*B(p.Add(a, v(u(l0))+92)) = b(t)
	*I(p.Add(a, v(u(l0))+96)) = 2
	f = 3
	*I(p.Add(a, v(u(l0))+32)) = f
	*I(p.Add(a, v(u(l0))+16)) = f
	w = Fn30000(m, l2, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	y = Fn30000(m, l2, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	if e == 0 {
		j = c
		goto g
	}
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(g)
	A = 0
	*B(p.Add(a, v(u(l0))+92)) = b(A)
	h = 3
	*I(p.Add(a, v(u(l0))+96)) = h
	*I(p.Add(a, v(u(l0))+32)) = 2
	*I(p.Add(a, v(u(l0))+16)) = h
	C = Fn30000(m, l2, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	E = Fn30000(m, l2, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = g
g:
	return j
b:
	l = Fn30003(m, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		c = l
		goto c
	}
a:
	return 0
d:
	q = Fn30004(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
	goto e
}
func Fn34551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var g, b, h, d, k, l, n, o, q, e, r, s, t, w, c, f i
	var x i
	var y, z j
	g = m.G0
	b = g - 32
	m.G0 = b
	Fn34482(m, b+8, l0, l1, l2, l3, l4, l6, l7, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if l8 == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if d != k {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	if l != n {
		goto a
	}
	o = *I(p.Add(a, v(u(l2))+8))
	q = *I(p.Add(a, v(u(l5))+4))
	if o != q {
		goto a
	}
	e = l2 + 4
	if d != 0 {
		goto c
	}
	r = Fn33932(m, l6, l5, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = r
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if f == 0 {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if x <= c {
		goto f
	}
e:
	y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	*J(p.Add(a, v(u(l0))+24)) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = c
	z = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = z
f:
	*I(p.Add(a, v(u(l0))+40)) = f + 1
a:
	m.G0 = b + 32
	return
b:
	return
c:
	t = Fn33336(m, l7, l5, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = t
	goto d
}
func Fn34770(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, n, o, q, d, e, r, s, t, w, c, f, g, x, y i
	var h, z, A, B, C, D, j, E, F, G, H, J, K, L, N, b i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	if q == d {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	t = m.T0[s].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		b = 1
		goto c
	}
	c = 4
	f = 0
d:
	g = f + 1
	x = *I(p.Add(a, v(u(l0))+8))
	y = *I(p.Add(a, v(u(l0))+4))
	if u((x-y)>>2) <= u(g) {
		goto b
	}
	h = 1
	z = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 84, 4)))
	B = m.T0[A].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		b = h
		goto c
	}
	D = *I(p.Add(a, v(u(l0))+4))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(D+c)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	G = m.T0[F].(func(*base.Module, i, i) i)(m, j, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		c = c + 4
		f = g
		goto d
	}
	b = h
c:
	return b
b:
	J = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 132, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		b = L
		goto c
	}
a:
	return 0
}
func Fn34785(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, n, o, q, d, e, r, s, t, w, c, f, g, x, y i
	var h, z, A, B, C, D, j, E, F, G, H, J, K, L, N, b i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	if q == d {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	t = m.T0[s].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		b = 1
		goto c
	}
	c = 4
	f = 0
d:
	g = f + 1
	x = *I(p.Add(a, v(u(l0))+8))
	y = *I(p.Add(a, v(u(l0))+4))
	if u((x-y)>>2) <= u(g) {
		goto b
	}
	h = 1
	z = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 84, 4)))
	B = m.T0[A].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		b = h
		goto c
	}
	D = *I(p.Add(a, v(u(l0))+4))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(D+c)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	G = m.T0[F].(func(*base.Module, i, i) i)(m, j, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		c = c + 4
		f = g
		goto d
	}
	b = h
c:
	return b
b:
	J = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 132, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		b = L
		goto c
	}
a:
	return 0
}
func Fn35421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, r, d, s, t, f, g, w, h, x, y, z, A, c, C, k i
	var l, n, D, o, q, E, F i
	var G, H, K, L, N, O, P, Q j
	e = 0
	r = Fn35437(m, l1)
	a = m.M
	if r != 0 {
		c = e
		goto a
	}
	d = l1 + 8
	s = Fn35436(m, d)
	a = m.M
	if s != 0 {
		c = e
		goto a
	}
	t = Fn35438(m, l1)
	a = m.M
	if t == 0 {
		c = e
		goto a
	}
	f = 0
	g = Fn35411(m, d)
	a = m.M
	w = Fn35439(m, d)
	a = m.M
	if g != f-w {
		c = f
		goto a
	}
	if g != 0 {
		c = 1
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	z = Fn35440(m, d)
	a = m.M
	A = Fn29555(m, x, y, z)
	a = m.M
	c = base.B2i32(A == -1)
a:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 220, 4)))
	k = 1
	l = c & base.B2i32(C == k)
	if l != k {
		goto c
	}
	n = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = n
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))) = b(D)
	o = 64
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = G
	H = *J(p.Add(a, v(u(l1))+56))
	*J(p.Add(a, u(l0))) = H
	K = *J(p.Add(a, v(u(l1))+128))
	*J(p.Add(a, v(u(l0))+56)) = K
	q = 136
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l1+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 8))) = L
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l1+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = N
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1+160)), 0, 8)))
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1+168)), 0, 8)))
	Q = *J(p.Add(a, v(u(l1))+152))
	*I(p.Add(a, v(u(l0))+32)) = 3
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 8))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = Q
	Fn35345(m, l2, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+32)) = 4
	Fn35345(m, l2, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
c:
	return l
b:
	return 0
}
func Fn35815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, c, d, e, k, l, n i
	var o, q, r, s, t, w, x, y j
	f = Fn35804(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 244, 4)))
	c = 1
	d = f & base.B2i32(h == c)
	if d != c {
		goto b
	}
	e = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = e
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))) = b(k)
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = o
	q = *J(p.Add(a, v(u(l1))+80))
	*J(p.Add(a, u(l0))) = q
	r = *J(p.Add(a, v(u(l1))+152))
	*J(p.Add(a, v(u(l0))+56)) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = s
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+168)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = t
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1+184)), 0, 8)))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1+192)), 0, 8)))
	y = *J(p.Add(a, v(u(l1))+176))
	*I(p.Add(a, v(u(l0))+32)) = 3
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+136)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = y
	Fn35744(m, l2, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 4
	Fn35744(m, l2, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return d
a:
	return 0
}
func Fn36683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, d, g, h, r, k, l, f, n, e, b, s, t, w, x, y i
	var z, A, c i
	var o j
	q = m.G0
	d = q - 16
	m.G0 = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = g + 4
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(r) < u(h) {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, u(l0))) = h
	if k == 0 {
		goto c
	}
	l = k + 1
d:
	f = l + -1
	n = 0
	e = base.B2i32(f != n)
	if f == n {
		c = e
		goto a
	}
	b = Fn28846(m, 24, 9685386)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if b == 0 {
		c = e
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10836944
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = o
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = t
	w = Fn36681(m, l1, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		c = e
		goto a
	}
	y = Fn36680(m, l0, b, l2, l3, l4, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 0 {
		l = f
		goto d
	}
	c = e
a:
	m.G0 = d + 16
	return c
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = l3
	Fn52178(m, 3037, 0, d)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		c = 1
		goto a
	}
b:
	return 0
}
func Fn37278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, o, c, q, f, d, r, s, k, t, l, w, g, h, x, n i
	var y i
	var z j
	e = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = e
	*J(p.Add(a, u(l0))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(e)
	*I(p.Add(a, v(u(c))+8)) = l0
	if l1 == e {
		goto a
	}
	if u(l1) < 1073741824 {
		goto c
	}
	Fn37287(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	x = 1
	*B(p.Add(a, v(u(c))+12)) = b(x)
	n = c + 8
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 1))))
	if y != 0 {
		goto d
	}
	Fn37289(m, n)
	a = m.M
d:
	m.G0 = c + 16
	return l0
e:
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = d
	l = d + f
	*I(p.Add(a, v(u(l0))+8)) = l
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = d
	h = f
f:
	if h == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = w
	g = g + 4
	h = h + -4
	goto f
b:
	s = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	k = c + 8
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 1))))
	if t != 0 {
		goto h
	}
	Fn37289(m, k)
	a = m.M
h:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	return 0
c:
	f = l1 << 2
	d = Fn9012(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto e
g:
	*I(p.Add(a, v(u(l0))+4)) = l
	goto a
}
func Fn38101(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, r, d, s, t, f, g, w, h, x, y, z, A, c, C, k i
	var l, n, D, o, q, E, F, G, H i
	var K, L, N, O, P, Q, R, S j
	_, _ = E, G
	e = 0
	r = Fn35437(m, l1)
	a = m.M
	if r != 0 {
		c = e
		goto a
	}
	d = l1 + 8
	s = Fn35436(m, d)
	a = m.M
	if s != 0 {
		c = e
		goto a
	}
	t = Fn35438(m, l1)
	a = m.M
	if t == 0 {
		c = e
		goto a
	}
	f = 0
	g = Fn35411(m, d)
	a = m.M
	w = Fn35439(m, d)
	a = m.M
	if g != f-w {
		c = f
		goto a
	}
	if g != 0 {
		c = 1
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	z = Fn35440(m, d)
	a = m.M
	A = Fn29555(m, x, y, z)
	a = m.M
	c = base.B2i32(A == -1)
a:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 220, 4)))
	k = 1
	l = c & base.B2i32(C == k)
	if l != k {
		goto c
	}
	n = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = n
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))) = b(D)
	o = 64
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = K
	L = *J(p.Add(a, v(u(l1))+56))
	*J(p.Add(a, u(l0))) = L
	N = *J(p.Add(a, v(u(l1))+128))
	*J(p.Add(a, v(u(l0))+56)) = N
	q = 136
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 8))) = O
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = P
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+160)), 0, 8)))
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l1+168)), 0, 8)))
	S = *J(p.Add(a, v(u(l1))+152))
	*I(p.Add(a, v(u(l0))+32)) = 3
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = S
	E = Fn38093(m, l2, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+32)) = 4
	G = Fn38093(m, l2, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
c:
	return l
b:
	return 0
}
func Fn38409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, c, d, e, k, l, n, o, q i
	var r, s, t, w, x, y, z, A j
	_, _ = l, o
	f = Fn35804(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 244, 4)))
	c = 1
	d = f & base.B2i32(h == c)
	if d != c {
		goto b
	}
	e = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = e
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))) = b(k)
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = r
	s = *J(p.Add(a, v(u(l1))+80))
	*J(p.Add(a, u(l0))) = s
	t = *J(p.Add(a, v(u(l1))+152))
	*J(p.Add(a, v(u(l0))+56)) = t
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = w
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1+168)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = x
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1+184)), 0, 8)))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1+192)), 0, 8)))
	A = *J(p.Add(a, v(u(l1))+176))
	*I(p.Add(a, v(u(l0))+32)) = 3
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+136)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = A
	l = Fn38401(m, l2, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 4
	o = Fn38401(m, l2, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	return d
a:
	return 0
}
func Fn38696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, r, d, s, t, f, g, w, h, x, y, z, A, c, C, k i
	var l, n, D, o, q, E, F, G, H i
	var K, L, N, O, P, Q, R, S j
	_, _ = E, G
	e = 0
	r = Fn35437(m, l1)
	a = m.M
	if r != 0 {
		c = e
		goto a
	}
	d = l1 + 8
	s = Fn35436(m, d)
	a = m.M
	if s != 0 {
		c = e
		goto a
	}
	t = Fn35438(m, l1)
	a = m.M
	if t == 0 {
		c = e
		goto a
	}
	f = 0
	g = Fn35411(m, d)
	a = m.M
	w = Fn35439(m, d)
	a = m.M
	if g != f-w {
		c = f
		goto a
	}
	if g != 0 {
		c = 1
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	z = Fn35440(m, d)
	a = m.M
	A = Fn29555(m, x, y, z)
	a = m.M
	c = base.B2i32(A == -1)
a:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 220, 4)))
	k = 1
	l = c & base.B2i32(C == k)
	if l != k {
		goto c
	}
	n = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = n
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))) = b(D)
	o = 64
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = K
	L = *J(p.Add(a, v(u(l1))+56))
	*J(p.Add(a, u(l0))) = L
	N = *J(p.Add(a, v(u(l1))+128))
	*J(p.Add(a, v(u(l0))+56)) = N
	q = 136
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 8))) = O
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = P
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+160)), 0, 8)))
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l1+168)), 0, 8)))
	S = *J(p.Add(a, v(u(l1))+152))
	*I(p.Add(a, v(u(l0))+32)) = 3
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = S
	E = Fn38688(m, l2, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+32)) = 4
	G = Fn38688(m, l2, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
c:
	return l
b:
	return 0
}
func Fn38808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, r, d, s, t, f, g, w, h, x, y, z, A, c, C, k i
	var l, n, D, o, q, E, F, G, H i
	var K, L, N, O, P, Q, R, S j
	_, _ = E, G
	e = 0
	r = Fn35437(m, l1)
	a = m.M
	if r != 0 {
		c = e
		goto a
	}
	d = l1 + 8
	s = Fn35436(m, d)
	a = m.M
	if s != 0 {
		c = e
		goto a
	}
	t = Fn35438(m, l1)
	a = m.M
	if t == 0 {
		c = e
		goto a
	}
	f = 0
	g = Fn35411(m, d)
	a = m.M
	w = Fn35439(m, d)
	a = m.M
	if g != f-w {
		c = f
		goto a
	}
	if g != 0 {
		c = 1
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	z = Fn35440(m, d)
	a = m.M
	A = Fn29555(m, x, y, z)
	a = m.M
	c = base.B2i32(A == -1)
a:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 220, 4)))
	k = 1
	l = c & base.B2i32(C == k)
	if l != k {
		goto c
	}
	n = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = n
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))) = b(D)
	o = 64
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = K
	L = *J(p.Add(a, v(u(l1))+56))
	*J(p.Add(a, u(l0))) = L
	N = *J(p.Add(a, v(u(l1))+128))
	*J(p.Add(a, v(u(l0))+56)) = N
	q = 136
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 8))) = O
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = P
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+160)), 0, 8)))
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l1+168)), 0, 8)))
	S = *J(p.Add(a, v(u(l1))+152))
	*I(p.Add(a, v(u(l0))+32)) = 3
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = S
	E = Fn29517(m, l2, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+32)) = 4
	G = Fn29517(m, l2, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
c:
	return l
b:
	return 0
}
func Fn38939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, c, d, e, k, l, n, o, q i
	var r, s, t, w, x, y, z, A j
	_, _ = l, o
	f = Fn35804(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 244, 4)))
	c = 1
	d = f & base.B2i32(h == c)
	if d != c {
		goto b
	}
	e = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = e
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))) = b(k)
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = r
	s = *J(p.Add(a, v(u(l1))+80))
	*J(p.Add(a, u(l0))) = s
	t = *J(p.Add(a, v(u(l1))+152))
	*J(p.Add(a, v(u(l0))+56)) = t
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = w
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1+168)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = x
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1+184)), 0, 8)))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1+192)), 0, 8)))
	A = *J(p.Add(a, v(u(l1))+176))
	*I(p.Add(a, v(u(l0))+32)) = 3
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+136)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = A
	l = Fn38931(m, l2, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 4
	o = Fn38931(m, l2, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	return d
a:
	return 0
}
func Fn39058(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, c, d, e, k, l, n, o, q i
	var r, s, t, w, x, y, z, A j
	_, _ = l, o
	f = Fn35804(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 244, 4)))
	c = 1
	d = f & base.B2i32(h == c)
	if d != c {
		goto b
	}
	e = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = e
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))) = b(k)
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = r
	s = *J(p.Add(a, v(u(l1))+80))
	*J(p.Add(a, u(l0))) = s
	t = *J(p.Add(a, v(u(l1))+152))
	*J(p.Add(a, v(u(l0))+56)) = t
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = w
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1+168)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = x
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1+184)), 0, 8)))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1+192)), 0, 8)))
	A = *J(p.Add(a, v(u(l1))+176))
	*I(p.Add(a, v(u(l0))+32)) = 3
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+136)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = A
	l = Fn30000(m, l2, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 4
	o = Fn30000(m, l2, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	return d
a:
	return 0
}
func Fn39127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, s, N, k, O, P, l, f, c, n, o, t, g, w, e, Q i
	var b, R, S, x, y, T, U, h, z, q, r, j, A, V, W, B i
	var C, E, F, X, Y, G, H, Z, aa, J, K i
	var ab, ac d
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if L == 1 {
		K = 0
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if -1 < s {
		goto d
	}
	k = l1 + 4
e:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	P = *I(p.Add(a, v(u(l2))+48))
	l = 24
	f = O + P*l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	t = -24
	g = c + (n-o)*l + t
	w = *I(p.Add(a, v(u(k))+4))
	e = c + (o^-1)*l + t
	Q = m.G0
	b = Q - 16
	m.G0 = b
	ab = *D(p.Add(a, u(l2)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = ab
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, u(b))) = ac
	R = Fn29370(m, b+8, b)
	a = m.M
	if R == n {
		x = n
		goto f
	}
	S = Fn38176(m, l2, e)
	a = m.M
	x = S
f:
	m.G0 = b + 16
	if x == 0 {
		goto g
	}
	y = -24
	T = base.I32_div_s(w-c, y)
	U = base.I32_rem_u_s(o+1, T+-1)
	h = c + (0-U)*24
	z = h + y
	q = h
h:
	r = q + -24
	if r != w {
		goto i
	}
	j = c
j:
	if j != h {
		goto k
	}
	C = h
l:
	E = C + -24
	F = Fn38174(m, g, l2, f)
	a = m.M
	X = Fn38174(m, g, l2, E)
	a = m.M
	if F*X == -1 {
		G = F
		goto m
	}
	Y = Fn29558(m, e, E, f)
	a = m.M
	G = Y
m:
	return base.B2i32(G == -1)
a:
	return K
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	k = N + s*24
	goto e
g:
	H = Fn38174(m, g, l2, f)
	a = m.M
	Z = Fn38174(m, g, l2, e)
	a = m.M
	if H*Z == -1 {
		J = H
		goto n
	}
	aa = Fn38175(m, l2, e, f)
	a = m.M
	J = aa
n:
	K = base.B2i32(J == -1)
	goto a
b:
	C = B
	goto l
o:
	B = r
	goto b
i:
	W = Fn29294(m, z, q+-48)
	a = m.M
	if W != 0 {
		q = r
		goto h
	}
	goto o
c:
	B = j + 0
	goto b
k:
	A = j + -24
	V = Fn29294(m, z, A)
	a = m.M
	if V != 0 {
		j = A
		goto j
	}
	goto c
	goto c
}
func Fn39186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, t, R, n, S, T, o, f, d, q, w, g, x, h, U, y i
	var e, z, V, A, W, X, k, B, r, s, l, C, Y, Z, D, E i
	var F, aa, b, G, H, ab, ac, K, ad, c, L, N, ae, af, O, P i
	var ag, ah, ai, aj j
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if Q == 1 {
		P = 0
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if -1 < t {
		goto d
	}
	n = l1 + 4
e:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	T = *I(p.Add(a, v(u(l2))+48))
	o = 24
	f = S + T*o
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	w = -24
	g = d + (0-q)*o + w
	x = *I(p.Add(a, v(u(n))+4))
	h = d + (q^-1)*o + w
	U = m.G0
	y = 32
	e = U - y
	m.G0 = e
	z = e + 16
	Fn29877(m, l2, z)
	a = m.M
	Fn29839(m, h, e)
	a = m.M
	V = Fn29840(m, z, e)
	a = m.M
	m.G0 = e + y
	if V == 0 {
		goto f
	}
	A = -24
	W = base.I32_div_s(x-d, A)
	X = base.I32_rem_u_s(q+1, W+-1)
	k = d + (0-X)*24
	B = k + A
	r = k
g:
	s = r + -24
	if s != x {
		goto h
	}
	l = d
i:
	if l != k {
		goto j
	}
	E = k
k:
	F = E + -24
	aa = m.G0
	b = aa - 16
	m.G0 = b
	G = 8
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l3+G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+G)), 0, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = ah
	H = Fn38480(m, b, g, l2, f)
	a = m.M
	ab = Fn38480(m, b, g, l2, F)
	a = m.M
	if H*ab == -1 {
		K = H
		goto l
	}
	ac = Fn30039(m, b, h, F, f)
	a = m.M
	K = ac
l:
	m.G0 = b + 16
	return base.B2i32(K == -1)
a:
	return P
d:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	n = R + t*24
	goto e
f:
	ad = m.G0
	c = ad - 16
	m.G0 = c
	L = 8
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l3+L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+L)), 0, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = aj
	N = Fn38480(m, c, g, l2, f)
	a = m.M
	ae = Fn38480(m, c, g, l2, h)
	a = m.M
	if N*ae == -1 {
		O = N
		goto m
	}
	af = Fn38481(m, c, l2, h, f)
	a = m.M
	O = af
m:
	m.G0 = c + 16
	P = base.B2i32(O == -1)
	goto a
b:
	E = D
	goto k
n:
	D = s
	goto b
h:
	Z = Fn29296(m, B, r+-48)
	a = m.M
	if Z != 0 {
		r = s
		goto g
	}
	goto n
c:
	D = l + 0
	goto b
j:
	C = l + -24
	Y = Fn29296(m, B, C)
	a = m.M
	if Y != 0 {
		l = C
		goto i
	}
	goto c
	goto c
}
func Fn39666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, l, n, c, o, q, r, e, s, t, f, w, x, y, z i
	var g, A, h, C, D, E, F, j i
	_, _, _, _ = w, y, C, E
	d = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	switch k + -2 {
	case 0, 2:
		goto b
	default:
		c = d
	}
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	switch o + -2 {
	case 0, 2:
		goto d
	default:
		e = d
	}
e:
	if c == 0 {
		goto f
	}
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(s)
	t = 1
	*B(p.Add(a, v(u(l0))+92)) = b(t)
	*I(p.Add(a, v(u(l0))+96)) = 2
	f = 3
	*I(p.Add(a, v(u(l0))+32)) = f
	*I(p.Add(a, v(u(l0))+16)) = f
	w = Fn30000(m, l2, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	y = Fn30000(m, l2, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	if e == 0 {
		j = c
		goto g
	}
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(g)
	A = 0
	*B(p.Add(a, v(u(l0))+92)) = b(A)
	h = 3
	*I(p.Add(a, v(u(l0))+96)) = h
	*I(p.Add(a, v(u(l0))+32)) = 2
	*I(p.Add(a, v(u(l0))+16)) = h
	C = Fn30000(m, l2, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	E = Fn30000(m, l2, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = g
g:
	return j
b:
	l = Fn39659(m, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		c = l
		goto c
	}
a:
	return 0
d:
	q = Fn39660(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
	goto e
}
func Fn39775(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, k, l, f, b, n, o, g, q, r, s, h, t, j, w, x i
	var y, c, z, d, A i
	_, _ = r, x
	e = l0 + 112
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn31925(m, e, k)
	a = m.M
	l = m.G0
	f = 16
	b = l - f
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 100
	Fn30804(m, b+12)
	a = m.M
	m.G0 = b + f
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if n == 0 {
		goto b
	}
	Fn39875(m, l0+68)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+68))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	Fn9018(m, g, q-g)
	a = m.M
b:
	r = Fn29799(m, l0+56)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+44))
	if h == 0 {
		goto c
	}
	Fn39890(m, l0+44, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+44))
	w = *I(p.Add(a, v(u(l0))+52))
	Fn9018(m, j, w-j)
	a = m.M
c:
	x = Fn39888(m, l0+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+12))
	if c == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+16)) = c
	z = *I(p.Add(a, v(u(l0))+20))
	Fn9018(m, c, z-c)
	a = m.M
d:
	d = *I(p.Add(a, u(l0)))
	if d == 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+4)) = d
	A = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, d, A-d)
	a = m.M
e:
	return l0
a:
	return 0
}
func Fn39812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, b, h, c, e, k, l, n, o, q, f, r, s, t, w, x i
	var y, z i
	var A d
	var B j
	_, _ = w, y
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 0
	Fn40060(m, l0, l2, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(b))+8))
	e = *I(p.Add(a, v(u(b))+4))
	k = base.I32_div_s(c-e, i(24))
	if u(k) < 4 {
		f = 2
		goto b
	}
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	if base.F64_lt(A, d(0)) == 0 {
		goto e
	}
	l = Fn40061(m, l1, e, c, l2, l3, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = l
b:
	if c == e {
		goto c
	}
	if f != 2 {
		goto c
	}
	r = *I(p.Add(a, v(u(b))+4))
	Fn39766(m, r, l1, l2, l5)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	y = Fn29799(m, b+4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	m.G0 = b + 16
	return f
a:
	t = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = Fn29799(m, b+4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
d:
	return 0
e:
	o = Fn40062(m, l1, c, e, l2, l3, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = o
	goto b
}
func Fn39818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, h, c, e, k, l, n, o, q, f, r, s, t, w, x i
	var y, z i
	var A d
	var B j
	_, _ = w, y
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 0
	Fn40060(m, l0, l2, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(b))+8))
	e = *I(p.Add(a, v(u(b))+4))
	k = base.I32_div_s(c-e, i(24))
	if u(k) < 4 {
		f = 2
		goto b
	}
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	if base.F64_lt(A, d(0)) == 0 {
		goto e
	}
	l = Fn40078(m, l1, e, c, l2, l3, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = l
b:
	if c == e {
		goto c
	}
	if f != 2 {
		goto c
	}
	r = *I(p.Add(a, v(u(b))+4))
	Fn39776(m, r, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	y = Fn29799(m, b+4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	m.G0 = b + 16
	return f
a:
	t = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = Fn29799(m, b+4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
d:
	return 0
e:
	o = Fn40079(m, l1, c, e, l2, l3, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = o
	goto b
}
func Fn39820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, h, c, e, k, l, n, o, q, f, r, s, t, w, x i
	var y, z i
	var A d
	var B j
	_, _ = w, y
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 0
	Fn40060(m, l0, l2, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(b))+8))
	e = *I(p.Add(a, v(u(b))+4))
	k = base.I32_div_s(c-e, i(24))
	if u(k) < 4 {
		f = 2
		goto b
	}
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	if base.F64_lt(A, d(0)) == 0 {
		goto e
	}
	l = Fn40061(m, l1, e, c, l2, l3, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = l
b:
	if c == e {
		goto c
	}
	if f != 2 {
		goto c
	}
	r = *I(p.Add(a, v(u(b))+4))
	Fn39776(m, r, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	y = Fn29799(m, b+4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	m.G0 = b + 16
	return f
a:
	t = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = Fn29799(m, b+4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
d:
	return 0
e:
	o = Fn40062(m, l1, c, e, l2, l3, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = o
	goto b
}
func Fn39822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, b, h, c, e, k, l, n, o, q, f, r, s, t, w, x i
	var y, z i
	var A d
	var B j
	_, _ = w, y
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 0
	Fn40060(m, l0, l2, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(b))+8))
	e = *I(p.Add(a, v(u(b))+4))
	k = base.I32_div_s(c-e, i(24))
	if u(k) < 4 {
		f = 2
		goto b
	}
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	if base.F64_lt(A, d(0)) == 0 {
		goto e
	}
	l = Fn40078(m, l1, e, c, l2, l3, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = l
b:
	if c == e {
		goto c
	}
	if f != 2 {
		goto c
	}
	r = *I(p.Add(a, v(u(b))+4))
	Fn39766(m, r, l1, l2, l5)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	y = Fn29799(m, b+4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	m.G0 = b + 16
	return f
a:
	t = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = Fn29799(m, b+4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
d:
	return 0
e:
	o = Fn40079(m, l1, c, e, l2, l3, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = o
	goto b
}
func Fn40129(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, k, l, f, b, n, o, g, q, r, s, h, t, j, w, x i
	var y, c, z, d, A i
	_, _ = r, x
	e = l0 + 112
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn31925(m, e, k)
	a = m.M
	l = m.G0
	f = 16
	b = l - f
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 100
	Fn32841(m, b+12)
	a = m.M
	m.G0 = b + f
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if n == 0 {
		goto b
	}
	Fn40117(m, l0+68)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+68))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	Fn9018(m, g, q-g)
	a = m.M
b:
	r = Fn30377(m, l0+56)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+44))
	if h == 0 {
		goto c
	}
	Fn40087(m, l0+44, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+44))
	w = *I(p.Add(a, v(u(l0))+52))
	Fn9018(m, j, w-j)
	a = m.M
c:
	x = Fn40127(m, l0+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+12))
	if c == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+16)) = c
	z = *I(p.Add(a, v(u(l0))+20))
	Fn9018(m, c, z-c)
	a = m.M
d:
	d = *I(p.Add(a, u(l0)))
	if d == 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+4)) = d
	A = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, d, A-d)
	a = m.M
e:
	return l0
a:
	return 0
}
func Fn41299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var g, b, h, d, k, l, n, o, q, e, r, s, t, w, c, f i
	var x i
	var y, z j
	g = m.G0
	b = g - 32
	m.G0 = b
	Fn41144(m, b+8, l0, l1, l2, l3, l4, l6, l7, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if l8 == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if d != k {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	if l != n {
		goto a
	}
	o = *I(p.Add(a, v(u(l2))+8))
	q = *I(p.Add(a, v(u(l5))+4))
	if o != q {
		goto a
	}
	e = l2 + 4
	if d != 0 {
		goto c
	}
	r = Fn31338(m, l6, l5, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = r
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if f == 0 {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if x <= c {
		goto f
	}
e:
	y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	*J(p.Add(a, v(u(l0))+24)) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = c
	z = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = z
f:
	*I(p.Add(a, v(u(l0))+40)) = f + 1
a:
	m.G0 = b + 32
	return
b:
	return
c:
	t = Fn31982(m, l7, l5, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = t
	goto d
}
func Fn41513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var g, b, h, d, k, l, n, o, q, e, r, s, t, w, c, f i
	var x i
	var y, z j
	g = m.G0
	b = g - 32
	m.G0 = b
	Fn41059(m, b+8, l0, l1, l2, l3, l4, l6, l7, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if l8 == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if d != k {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	if l != n {
		goto a
	}
	o = *I(p.Add(a, v(u(l2))+8))
	q = *I(p.Add(a, v(u(l5))+4))
	if o != q {
		goto a
	}
	e = l2 + 4
	if d != 0 {
		goto c
	}
	r = Fn33336(m, l6, l5, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = r
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if f == 0 {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if x <= c {
		goto f
	}
e:
	y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	*J(p.Add(a, v(u(l0))+24)) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = c
	z = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = z
f:
	*I(p.Add(a, v(u(l0))+40)) = f + 1
a:
	m.G0 = b + 32
	return
b:
	return
c:
	t = Fn33932(m, l7, l5, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = t
	goto d
}
func Fn42634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aa, h, ab, o, J, ac, ad, q, K, ae, af, r, L, ag, N, T i
	var U, x, s, y, ah, t, O, ai, aj, P, ak, al, am i
	var e, f, an, z, A, ao, ap, aq, ar, k, as, B, C, at, au, av d
	var aw, l, g, ax, E, F, ay, az, aA, aB, b, aC, aD, aE, w, aF d
	var Q, c, aG, V, W, R, X, Y, aH, G, H, aI, aJ, aK, aL, n d
	var aM d
	var Z, S j
	aa = m.G0
	h = aa - 32
	m.G0 = h
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	ab = m.G0
	o = ab - 16
	m.G0 = o
	J = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(J) {
		goto h
	}
	if u(J) < 1044816030 {
		k = d(1)
		goto b
	}
	an = Fn11982(m, f, d(0))
	a = m.M
	k = an
b:
	m.G0 = o + 16
	ad = m.G0
	q = ad - 16
	m.G0 = q
	K = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(K) {
		goto i
	}
	if u(K) < 1045430272 {
		l = e
		goto c
	}
	as = Fn11985(m, e, d(0), 0)
	a = m.M
	l = as
c:
	m.G0 = q + 16
	g = base.F64_mul(k, l)
	af = m.G0
	r = af - 16
	m.G0 = r
	L = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(L) {
		goto j
	}
	if u(L) < 1045430272 {
		b = f
		goto d
	}
	ax = Fn11985(m, f, d(0), 0)
	a = m.M
	b = ax
d:
	m.G0 = r + 16
	if base.F64_eq(b, b)&base.F64_eq(g, g) != 0 {
		goto k
	}
	c = base.F64_add(g, b)
a:
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 8)))
	if base.F64_lt(base.F64_abs(g), d(1e-50)) != 0 {
		goto l
	}
	V = c
m:
	if base.F64_lt(base.F64_abs(b), d(1e-50)) != 0 {
		goto n
	}
	W = c
o:
	R = base.F64_add(aG, W)
	if base.F64_le(base.F64_abs(R), d(3.141592653589793)) != 0 {
		Y = R
		goto p
	}
	X = base.F64_add(R, d(3.141592653589793))
	Y = base.F64_add(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(X, d(6.283185307179586))), d(-6.283185307179586)), X), d(-3.141592653589793))
p:
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = Y
	ah = m.G0
	t = ah - 16
	m.G0 = t
	O = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(O) {
		goto q
	}
	if u(O) < 1044816030 {
		n = d(1)
		goto e
	}
	aH = Fn11982(m, e, d(0))
	a = m.M
	n = aH
e:
	m.G0 = t + 16
	*D(p.Add(a, v(u(h))+8)) = base.F64_mul(n, base.F64_neg(k))
	aM = Fn42012(m, h+8)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto f
	}
	*D(p.Add(a, v(u(h))+16)) = aM
	P = *I(p.Add(a, v(u(l0))+296))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	m.T0[al].(func(*base.Module, i, i, i, i, i, i))(m, P, P+8, h+24, h+16, l4, l5)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto f
	}
	m.G0 = h + 32
	return
h:
	if !(u(J) < 2146435072) {
		k = base.F64_sub(f, f)
		goto b
	}
	ac = Fn11984(m, f, o)
	a = m.M
	z = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	A = *D(p.Add(a, u(o)))
	switch ac & 3 {
	default:
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	}
	ao = Fn11982(m, A, z)
	a = m.M
	k = ao
	goto b
t:
	ar = Fn11985(m, A, z, 1)
	a = m.M
	k = ar
	goto b
s:
	aq = Fn11982(m, A, z)
	a = m.M
	k = base.F64_neg(aq)
	goto b
r:
	ap = Fn11985(m, A, z, 1)
	a = m.M
	k = base.F64_neg(ap)
	goto b
i:
	if !(u(K) < 2146435072) {
		l = base.F64_sub(e, e)
		goto c
	}
	ae = Fn11984(m, e, q)
	a = m.M
	B = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	C = *D(p.Add(a, u(q)))
	switch ae & 3 {
	default:
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	}
	at = Fn11985(m, C, B, 1)
	a = m.M
	l = at
	goto c
w:
	aw = Fn11982(m, C, B)
	a = m.M
	l = base.F64_neg(aw)
	goto c
v:
	av = Fn11985(m, C, B, 1)
	a = m.M
	l = base.F64_neg(av)
	goto c
u:
	au = Fn11982(m, C, B)
	a = m.M
	l = au
	goto c
j:
	if !(u(L) < 2146435072) {
		b = base.F64_sub(f, f)
		goto d
	}
	ag = Fn11984(m, f, r)
	a = m.M
	E = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	F = *D(p.Add(a, u(r)))
	switch ag & 3 {
	default:
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	}
	ay = Fn11985(m, F, E, 1)
	a = m.M
	b = ay
	goto d
z:
	aB = Fn11982(m, F, E)
	a = m.M
	b = base.F64_neg(aB)
	goto d
y:
	aA = Fn11985(m, F, E, 1)
	a = m.M
	b = base.F64_neg(aA)
	goto d
x:
	az = Fn11982(m, F, E)
	a = m.M
	b = az
	goto d
k:
	Z = base.I64_reinterpret_f64(b)
	N = base.I32_wrap_i64(j(v(Z) >> 32))
	T = base.I32_wrap_i64(Z)
	if N+-1072693248|T == 0 {
		aC = Fn11980(m, g)
		a = m.M
		c = aC
		goto a
	}
	U = i(u(N)>>30) & 2
	S = base.I64_reinterpret_f64(g)
	x = U | base.I32_wrap_i64(j(v(S)>>63))
	s = base.I32_wrap_i64(j(v(S)>>32)) & 2147483647
	if s|base.I32_wrap_i64(S) != 0 {
		goto A
	}
	switch x {
	default:
		Q = g
	case 2:
		goto B
	case 3:
		goto C
	}
g:
	c = Q
	goto a
A:
	y = N & 2147483647
	if y|T != 0 {
		goto D
	}
	c = base.F64_copysign(d(1.5707963267948966), g)
	goto a
C:
	c = d(-3.141592653589793)
	goto a
B:
	c = d(3.141592653589793)
	goto a
D:
	if y != 2146435072 {
		goto E
	}
	if s == 2146435072 {
		aD = *D(p.Add(a, base.MemoryEA(m, v(u(x<<3)), 9826144, 8)))
		c = aD
		goto a
	}
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(x<<3)), 9826176, 8)))
	Q = aF
	goto g
E:
	if s == 2146435072 {
		goto F
	}
	if u(s) <= u(y+67108864) {
		goto G
	}
F:
	c = base.F64_copysign(d(1.5707963267948966), g)
	goto a
G:
	if U == 0 {
		goto H
	}
	if u(s+67108864) < u(y) {
		w = d(0)
		goto I
	}
H:
	aE = Fn11980(m, base.F64_abs(base.F64_div(g, b)))
	a = m.M
	w = aE
I:
	switch x {
	default:
		Q = w
		goto g
	case 1:
		goto J
	case 2:
		goto K
	case 3:
	}
	c = base.F64_add(base.F64_add(w, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
K:
	c = base.F64_sub(d(3.141592653589793), base.F64_add(w, d(-1.2246467991473532e-16)))
	goto a
J:
	c = base.F64_neg(w)
	goto a
l:
	V = d(0)
	goto m
n:
	W = V
	goto o
q:
	if !(u(O) < 2146435072) {
		n = base.F64_sub(e, e)
		goto e
	}
	ai = Fn11984(m, e, t)
	a = m.M
	G = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	H = *D(p.Add(a, u(t)))
	switch ai & 3 {
	default:
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	}
	aI = Fn11982(m, H, G)
	a = m.M
	n = aI
	goto e
N:
	aL = Fn11985(m, H, G, 1)
	a = m.M
	n = aL
	goto e
M:
	aK = Fn11982(m, H, G)
	a = m.M
	n = base.F64_neg(aK)
	goto e
L:
	aJ = Fn11985(m, H, G, 1)
	a = m.M
	n = base.F64_neg(aJ)
	goto e
f:
	return
}
func Fn43694(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, c, g, h, j, k, d, l, n, o, q, e, r, s, t i
	var w, x, y, z i
	b = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if c == 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+116))
	m.T0[c].(func(*base.Module, i))(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
b:
	k = *I(p.Add(a, v(u(l0))+112))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if d == 0 {
		goto d
	}
	l = *I(p.Add(a, v(u(l0))+100))
	m.T0[d].(func(*base.Module, i))(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
d:
	q = *I(p.Add(a, v(u(l0))+96))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if e == 0 {
		goto f
	}
	r = *I(p.Add(a, v(u(l0))+84))
	m.T0[e].(func(*base.Module, i))(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
f:
	Fn43830(m, l0+64, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = i(*S(p.Add(a, v(u(l0))+19)))
	if -1 < x {
		goto h
	}
	y = *I(p.Add(a, v(u(l0))+8))
	z = *I(p.Add(a, v(u(l0))+16))
	Fn9018(m, y, z&2147483647)
	a = m.M
h:
	return l0
c:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
}
func Fn43737(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, s, t, w, x, y, z, A, B, C, D, E, F, d, e i
	var c, g, f, G, h, H, l, n, K, L, o, N, O, P, q i
	var Q, R, S j
	_ = O
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 744, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, l1, s)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto d
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1072, 8)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	R = j(*U(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 4))))
	*J(p.Add(a, v(u(l0))+1072)) = Q + R
	A = Fn43733(m, l0, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = A
e:
	m.G0 = b + 16
	return q
d:
	C = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+384)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 1756, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 52, 4)))
	d = 13122
	e = 0
	c = -40
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[9]))), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[10]))), 0, 4)))
	if d < f {
		goto b
	}
	if g+f <= d {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	h = 2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+(d-f)<<(uint(h)%32)+e<<(uint(h)%32))), 0, 4)))
	n = H
g:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 410724
	o = 1
	m.T0[L].(func(*base.Module, i, i, i, i, i))(m, l2, o, 13122, n, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	S = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(1064), 8)))))
	O = Fn43735(m, l0, l2, S)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		q = o
		goto e
	}
a:
	return 0
c:
	n = 433701
	goto g
b:
	l = c + 4
	if l != 0 {
		e = g + e
		c = l
		goto f
	}
	goto c
	goto c
}
func Fn43845(m *base.Module, l0 int32) {
	a := m.M
	var b, h, c, k, f, l, n, o, q, r, s, t, w, x, g, y i
	var e, d j
	_, _, _, _ = n, q, w, x
c:
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(40), 4)))))
	if b == 0 {
		goto a
	}
	h = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(40), 4))), base.Ui32(b), base.Ui32(i(0))))
	if h != b {
		goto a
	}
d:
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(44), 4)))))
	if c == 0 {
		goto e
	}
	k = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(44), 4))), base.Ui32(c), base.Ui32(i(0))))
	if k == c {
		goto f
	}
e:
	f = Fn9143(m)
	a = m.M
	if f != 0 {
		goto g
	}
h:
	goto d
a:
	g = Fn9143(m)
	a = m.M
	if g != 0 {
		goto i
	}
j:
	goto c
f:
	n = Fn9696(m, b, 10997992)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = e
	q = Fn9696(m, c, 10997992)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = 32
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 8))) = d
	t = 24
	*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = d
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(16), 8))), v(d))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(24), 8))), v(d))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(32), 8))), v(d))
	w = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(44), 4))), base.Ui32(c)))
	x = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(40), 4))), base.Ui32(b)))
	return
g:
	l = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(l+28)), 0, 4))) = f
	goto h
b:
	return
i:
	y = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(y+28)), 0, 4))) = g
	goto j
}
func Fn43849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, j, c, k, l, n, e, f, d, t, w, x, o, y, q i
	var z, r, s i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	h = l1 + 4
	e = h
	f = h
a:
	d = Fn9012(m, 20)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = e
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = w
	x = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if o == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = o
e:
	y = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, y, d)
	a = m.M
	q = 1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = z + q
	r = d
	s = q
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(s)
	*I(p.Add(a, u(l0))) = r
	return
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if k <= j {
		goto g
	}
	l = *I(p.Add(a, u(c)))
	if l != 0 {
		c = l
		goto b
	}
	e = c
	f = c
	goto a
h:
	e = c
	f = c + 4
	goto a
g:
	if !(k < j) {
		r = c
		s = 0
		goto f
	}
	n = *I(p.Add(a, v(u(c))+4))
	if n != 0 {
		c = n
		goto b
	}
	goto h
d:
	return
}
func Fn43850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, j, c, k, l, n, e, f, d, t, w, x, o, y, q i
	var z, r, s i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	h = l1 + 4
	e = h
	f = h
a:
	d = Fn9012(m, 20)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = e
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = w
	x = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if o == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = o
e:
	y = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, y, d)
	a = m.M
	q = 1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = z + q
	r = d
	s = q
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(s)
	*I(p.Add(a, u(l0))) = r
	return
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if k <= j {
		goto g
	}
	l = *I(p.Add(a, u(c)))
	if l != 0 {
		c = l
		goto b
	}
	e = c
	f = c
	goto a
h:
	e = c
	f = c + 4
	goto a
g:
	if !(k < j) {
		r = c
		s = 0
		goto f
	}
	n = *I(p.Add(a, v(u(c))+4))
	if n != 0 {
		c = n
		goto b
	}
	goto h
d:
	return
}
func Fn44141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, z, c, A, d, C, l, n, e, o, g, h, q, D, r, f i
	var j, k, s, t, w, x i
	_ = C
	if l0 != 0 {
		goto a
	}
	c = 96
b:
	if l3 != 0 {
		d = l3
		goto c
	}
	A = Fn9478(m, l2)
	a = m.M
	d = A
c:
	if c != -1 {
		goto d
	}
	C = Fn9466(m, l1, l2, d)
	a = m.M
	return d
a:
	y = Fn26876(m, l0, l2, l3)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		c = y
		goto b
	}
	return 0
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(c)
	l = l1 + 1
	if d != 0 {
		goto e
	}
	w = 2
	x = l
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(c)
	return w
e:
	n = l1
	e = l2
	o = d
	g = l
	h = 1
g:
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if c == q {
		goto h
	}
	r = q
	f = g
	j = h
i:
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(r)
	k = 1
	s = f + k
	t = o + -1
	if t != 0 {
		n = f
		e = e + k
		o = t
		g = s
		h = j + k
		goto g
	}
	w = j + 2
	x = s
	goto f
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(c)
	D = i(*B(p.Add(a, u(e))))
	r = D
	f = n + 2
	j = h + 1
	goto i
}
func Fn44239(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, f, x, y, z, e, g, A, C, D, h, j, E, F, k i
	var G, H, l, J, n, K, L, N, O, P, d, o, q, r, Q, s i
	var c, t, R, S, T i
	w = m.G0
	b = w - 48
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1372, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	m.T0[y].(func(*base.Module, i, i))(m, b+28, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
c:
	g = *I(p.Add(a, v(u(l0))+1372))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	m.T0[C].(func(*base.Module, i, i))(m, b+8, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	E = *I(p.Add(a, v(u(b))+16))
	if j == E {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	l = F
e:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(J+j<<2)), 0, 4)))
	K = *I(p.Add(a, v(u(l0))+172))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 388, 4)))
	O = m.T0[N].(func(*base.Module, i, i) i)(m, n, K+e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = b + 28
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if q == 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 364, 4)))
	if r == s {
		goto b
	}
	c = r + 1
f:
	*I(p.Add(a, v(u(d))+8)) = c
	if s == c {
		goto g
	}
	t = 1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(c)>>3)+R)), 0, 1))))
	if i(u(S)>>(uint(c&7)%32))&t != 0 {
		c = c + t
		goto f
	}
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*I(p.Add(a, v(u(d))+12)) = T + 1
b:
	e = O + e
	goto c
a:
	return 0
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	G = *I(p.Add(a, v(u(b))+12))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if k != H {
		l = k
		goto e
	}
	m.G0 = b + 48
	return e
}
func Fn44326(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, e, c, q, h, r, s, t, w, x, b, j, f, y, z i
	var k, A, l, d, C, D, n i
	_, _, _ = s, t, y
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	o = Fn9478(m, g)
	a = m.M
	e = *I(p.Add(a, v(u(l0))+64))
	c = e + 3156
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if q&15 != 0 {
		goto b
	}
	h = 0
	r = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if r == h {
		goto c
	}
b:
	s = Fn9547(m, c, 0)
	a = m.M
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 1036, 4))) = o
	*I(p.Add(a, v(u(e))+1032)) = g
	t = Fn9550(m, c)
	a = m.M
	w = m.G1
	x = *I(p.Add(a, v(u(l0))+64))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(w+544)), 0, 4)))
	if b == 0 {
		goto d
	}
	j = *I(p.Add(a, v(u(l0))+136))
	f = Fn9478(m, j)
	a = m.M
	y = 2200
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(2200), 4)))))
	k = z & -4
	A = k | 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(2200), 4))), u(A))
	l = 1024
	if u(f) < u(l) {
		goto e
	}
	d = l
f:
	if f == 0 {
		goto a
	}
	if d == 0 {
		goto a
	}
	base.MemoryCopy(m, b+2212, j, d)
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 3236, 4))) = d
	C = k + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(2200), 4))), u(C))
d:
	D = 1
	base.AtomicStore32_8(m, x, i(1060), D)
	n = 0
	*I(p.Add(a, v(u(l0))+48)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8232, 4))) = l0
	return n
e:
	d = f
	goto f
}
func Fn44336(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, j, k, l, n, o, q, r i
	_, _ = n, q
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11006832
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 167, 1))))
	if -1 < c {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+156))
	e = *I(p.Add(a, v(u(l0))+164))
	Fn9018(m, d, e&2147483647)
	a = m.M
a:
	b = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, v(u(l0))+8)) = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8+f)), 0, 4))) = g
	*I(p.Add(a, v(u(l0))+20)) = 9686584
	h = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(l0))+16)) = h
	j = i(*S(p.Add(a, v(u(l0))+63)))
	if -1 < j {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+52))
	l = *I(p.Add(a, v(u(l0))+60))
	Fn9018(m, k, l&2147483647)
	a = m.M
b:
	*I(p.Add(a, v(u(l0))+20)) = 9686480
	n = Fn8423(m, l0+24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	q = Fn8075(m, l0+72)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return l0
	}
c:
	return 0
}
func Fn44378(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, y, c, z, A, g, C, D, E, F, h, j, d, k, G, H i
	var l, n, o, q, r, s, e, J, K, t, w, x i
	f = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	A = Fn9478(m, z)
	a = m.M
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4)))
	C = Fn44934(m, g, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(C)
	E = Fn44936(m, g, c+15, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+116))
	j = l0 + 112
	if h == j {
		o = 0
		goto b
	}
	d = h
	k = 0
c:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	H = Fn9478(m, G)
	a = m.M
	l = k + H + 2
	n = *I(p.Add(a, v(u(d))+4))
	if n != j {
		d = n
		k = l
		goto c
	}
	o = l
b:
	q = *I(p.Add(a, v(u(l0))+128))
	r = l0 + 124
	if q == r {
		x = f
		goto d
	}
	s = 0
	e = q
e:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	K = Fn9478(m, J)
	a = m.M
	t = s + K + 2
	w = *I(p.Add(a, v(u(e))+4))
	if w != r {
		s = t
		e = w
		goto e
	}
	x = t
d:
	m.G0 = c + 16
	return A + E + o + x + 18
a:
	return 0
}
func Fn44826(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, d, w, x, b, y, z, A, c, B, C, D, E, F, G, g i
	var H, l, J, h, K, n, L, e, N, f, o, q, r, k, s, O i
	var P, Q, R, T, U i
	var V j
	_, _ = H, K
	t = m.G0
	d = t - 32
	m.G0 = d
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = Fn9782(m, d+20, w, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = Fn9782(m, d+8, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	H = base.B2i32(g < 0)
	if g < 0 {
		goto d
	}
	l = b
e:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	K = base.B2i32(h < 0)
	if h < 0 {
		goto f
	}
	n = c
g:
	L = *I(p.Add(a, v(u(c))+4))
	if h < 0 {
		goto h
	}
	e = h
i:
	N = *I(p.Add(a, v(u(b))+4))
	if g < 0 {
		goto j
	}
	f = g
k:
	if u(e) < u(f) {
		goto l
	}
	o = f
m:
	q = Fn9463(m, l, n, o)
	a = m.M
	if q != 0 {
		k = q
		goto b
	}
	if f == e {
		k = 0
		goto b
	}
	if u(f) < u(e) {
		goto n
	}
	r = 1
o:
	k = r
b:
	s = 0
	O = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < O {
		goto p
	}
	P = *I(p.Add(a, u(c)))
	Q = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, P, Q&2147483647)
	a = m.M
p:
	R = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < R {
		goto q
	}
	T = *I(p.Add(a, u(b)))
	U = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, T, U&2147483647)
	a = m.M
q:
	m.G0 = d + 32
	return i(u(base.I32_extend8_s(base.B2i32(s < k)-base.B2i32(k < s))&128) >> 7)
a:
	return 0
c:
	C = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < D {
		goto r
	}
	E = *I(p.Add(a, u(b)))
	F = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
d:
	l = G
	goto e
f:
	n = J
	goto g
h:
	e = L
	goto i
j:
	f = N
	goto k
l:
	o = e
	goto m
n:
	r = -1
	goto o
}
func Fn44867(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t j
	var e, w, c, b, l, x, h, y, n, o, f, g, z, k, q, d i
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	e = Fn44880(m, l0, r)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	l = base.I32_popcnt(b)
	if 1 < u(l) {
		goto e
	}
	h = (b + -1) & e
b:
	y = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(y+h<<2)), 0, 4)))
	if n == 0 {
		d = c
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if o == 0 {
		d = c
		goto a
	}
	s = *J(p.Add(a, u(l1)))
	f = o
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == e {
		goto g
	}
	if 1 < u(l) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	q = *I(p.Add(a, u(f)))
	if q != 0 {
		f = q
		goto f
	}
	d = c
a:
	return d
d:
	return 0
e:
	if u(e) < u(b) {
		h = e
		goto b
	}
	x = base.I32_rem_u_s(e, b)
	h = x
	goto b
g:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if t != s {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	z = base.I32_rem_u_s(g, b)
	k = z
	goto c
}
func Fn45191(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t j
	var e, w, c, b, l, x, h, y, n, o, f, g, z, k, q, d i
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	e = Fn25781(m, l0, r)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	l = base.I32_popcnt(b)
	if 1 < u(l) {
		goto e
	}
	h = (b + -1) & e
b:
	y = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(y+h<<2)), 0, 4)))
	if n == 0 {
		d = c
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if o == 0 {
		d = c
		goto a
	}
	s = *J(p.Add(a, u(l1)))
	f = o
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == e {
		goto g
	}
	if 1 < u(l) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	q = *I(p.Add(a, u(f)))
	if q != 0 {
		f = q
		goto f
	}
	d = c
a:
	return d
d:
	return 0
e:
	if u(e) < u(b) {
		h = e
		goto b
	}
	x = base.I32_rem_u_s(e, b)
	h = x
	goto b
g:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if t != s {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	z = base.I32_rem_u_s(g, b)
	k = z
	goto c
}
func Fn45478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, y, z, A, n, o, C, D, E, F, G, H, e, c, f i
	var q, r, J, g, d, h, s, t, j, w, x i
	k = 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+i(u(l1)>>3))), 0, 1))))
	if i(u(z)>>(uint(l1&7)%32))&k != 0 {
		x = k
		goto b
	}
	A = *I(p.Add(a, v(u(l))+4))
	n = l1 * 20
	o = A + n
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if C == 0 {
		goto c
	}
	D = Fn11009(m, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	F = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+n)), 4, 4)))
	e = D
	c = l2
	f = H
e:
	if f == 0 {
		j = c
		goto a
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(q)
	r = 1
	if q != 0 {
		e = e + r
		c = c + r
		f = f + -1
		goto e
	}
f:
	return 0
b:
	return x
a:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(w)
	x = w
	goto b
c:
	if l4 == 0 {
		j = l2
		goto a
	}
	J = Fn9478(m, l4)
	a = m.M
	g = J
	d = l2
	h = l4
g:
	if g == 0 {
		j = d
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(s)
	t = 1
	if s == 0 {
		goto f
	}
	g = g + -1
	d = d + t
	h = h + t
	goto g
d:
	return 0
}
func Fn45586(m *base.Module, l0 int32) int32 {
	var b u
	a := m.M
	var g, Z, aa, ab, ac, ad, ae, af, y, ag, ah, c, h, ai, j, k i
	var aj, z, ak, A, B, C, D, E, al, am, d, l, an, n, o, ao i
	var F, ap, G, H, J, K, L, aq, ar, e, q, as, r, s, at, N i
	var au, O, P, Q, R, S, av, aw, f, t, ax, w, x, ay, T, az i
	var V, W, X, Y, aA i
	_, _, _, _, _, _, _, _, _ = ac, ad, ae, af, ak, ap, au, az, aA
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11017276
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1508, 4)))
	if g == 0 {
		goto e
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	m.T0[aa].(func(*base.Module, i))(m, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto f
	}
e:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0+1168)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0+1140)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0+1196)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0+1224)), 0, 4)))
	y = l0 + 1252
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if ag == 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	if ah == 0 {
		goto a
	}
	c = l0 + 1264
g:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ai = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(h), base.Ui32(h|-2147483648)))
	if h != ai {
		goto g
	}
	j = l0 + 1260
h:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	aj = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4))), base.Ui32(k), base.Ui32(k+1)))
	if k != aj {
		goto h
	}
	z = 2147483647
	ak = Fn9368(m, j, z)
	a = m.M
	A = *I(p.Add(a, u(c)))
	if A&z == 0 {
		goto a
	}
	B = A
i:
	C = 0
	Fn9503(m, c, C, B, C)
	a = m.M
	D = *I(p.Add(a, u(c)))
	if D&2147483647 != 0 {
		B = D
		goto i
	}
a:
	E = l0 + 1304
	al = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if al == 0 {
		goto b
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	if am == 0 {
		goto b
	}
	d = l0 + 1316
j:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	an = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(l), base.Ui32(l|-2147483648)))
	if l != an {
		goto j
	}
	n = l0 + 1312
k:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ao = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), base.Ui32(o), base.Ui32(o+1)))
	if o != ao {
		goto k
	}
	F = 2147483647
	ap = Fn9368(m, n, F)
	a = m.M
	G = *I(p.Add(a, u(d)))
	if G&F == 0 {
		goto b
	}
	H = G
l:
	J = 0
	Fn9503(m, d, J, H, J)
	a = m.M
	K = *I(p.Add(a, u(d)))
	if K&2147483647 != 0 {
		H = K
		goto l
	}
b:
	L = l0 + 1356
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if aq == 0 {
		goto c
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	if ar == 0 {
		goto c
	}
	e = l0 + 1368
m:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	as = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(q), base.Ui32(q|-2147483648)))
	if q != as {
		goto m
	}
	r = l0 + 1364
n:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	at = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4))), base.Ui32(s), base.Ui32(s+1)))
	if s != at {
		goto n
	}
	N = 2147483647
	au = Fn9368(m, r, N)
	a = m.M
	O = *I(p.Add(a, u(e)))
	if O&N == 0 {
		goto c
	}
	P = O
o:
	Q = 0
	Fn9503(m, e, Q, P, Q)
	a = m.M
	R = *I(p.Add(a, u(e)))
	if R&2147483647 != 0 {
		P = R
		goto o
	}
c:
	S = l0 + 1408
	av = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if av == 0 {
		goto d
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	if aw == 0 {
		goto d
	}
	f = l0 + 1420
p:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ax = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(t), base.Ui32(t|-2147483648)))
	if t != ax {
		goto p
	}
	w = l0 + 1416
q:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ay = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4))), base.Ui32(x), base.Ui32(x+1)))
	if x != ay {
		goto q
	}
	T = 2147483647
	az = Fn9368(m, w, T)
	a = m.M
	V = *I(p.Add(a, u(f)))
	if V&T == 0 {
		goto d
	}
	W = V
r:
	X = 0
	Fn9503(m, f, X, W, X)
	a = m.M
	Y = *I(p.Add(a, u(f)))
	if Y&2147483647 != 0 {
		W = Y
		goto r
	}
d:
	*I(p.Add(a, u(l0))) = 11017348
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 0, 4)))
	return l0
f:
	return 0
}
func Fn47093(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t j
	var e, w, c, b, l, x, h, y, n, o, f, g, z, k, q, d i
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	e = Fn25781(m, l0, r)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	l = base.I32_popcnt(b)
	if 1 < u(l) {
		goto e
	}
	h = (b + -1) & e
b:
	y = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(y+h<<2)), 0, 4)))
	if n == 0 {
		d = c
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if o == 0 {
		d = c
		goto a
	}
	s = *J(p.Add(a, u(l1)))
	f = o
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if e == g {
		goto g
	}
	if 1 < u(l) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	q = *I(p.Add(a, u(f)))
	if q != 0 {
		f = q
		goto f
	}
	d = c
a:
	return d
d:
	return 0
e:
	if u(e) < u(b) {
		h = e
		goto b
	}
	x = base.I32_rem_u_s(e, b)
	h = x
	goto b
g:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if t != s {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	z = base.I32_rem_u_s(g, b)
	k = z
	goto c
}
func Fn47120(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t j
	var e, w, c, b, l, x, h, y, n, o, f, g, z, k, q, d i
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	e = Fn25781(m, l0, r)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	l = base.I32_popcnt(b)
	if 1 < u(l) {
		goto e
	}
	h = (b + -1) & e
b:
	y = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(y+h<<2)), 0, 4)))
	if n == 0 {
		d = c
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if o == 0 {
		d = c
		goto a
	}
	s = *J(p.Add(a, u(l1)))
	f = o
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == e {
		goto g
	}
	if 1 < u(l) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	q = *I(p.Add(a, u(f)))
	if q != 0 {
		f = q
		goto f
	}
	d = c
a:
	return d
d:
	return 0
e:
	if u(e) < u(b) {
		h = e
		goto b
	}
	x = base.I32_rem_u_s(e, b)
	h = x
	goto b
g:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if t != s {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	z = base.I32_rem_u_s(g, b)
	k = z
	goto c
}
func Fn47156(m *base.Module, l0 int32) {
	a := m.M
	var l, n, d, o, e, q, f, g, r, h, c, s, j, t, w, x i
	var k, y, z i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = l0 + 4
	if l == n {
		goto b
	}
	d = l
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if o == 0 {
		goto d
	}
	e = o
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if q != 0 {
		e = q
		goto e
	}
	h = e
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	Fn47179(m, l0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if j == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	m.T0[w].(func(*base.Module, i))(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(k)
	*B(p.Add(a, v(u(c))+32)) = b(k)
	*B(p.Add(a, v(u(c))+8)) = b(k)
	*I(p.Add(a, v(u(c))+36)) = 11027416
	y = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < y {
		goto h
	}
	z = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, z)
	a = m.M
h:
	Fn9018(m, c, 72)
	a = m.M
	if h != n {
		d = h
		goto c
	}
b:
	return
d:
	f = d
i:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if f != r {
		f = g
		goto i
	}
	h = g
	goto f
a:
	return
}
func Fn47157(m *base.Module, l0 int32) {
	a := m.M
	var l, n, d, o, e, q, f, g, r, h, c, s, j, t, w, x i
	var k, y, z i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = l0 + 4
	if l == n {
		goto b
	}
	d = l
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if o == 0 {
		goto d
	}
	e = o
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if q != 0 {
		e = q
		goto e
	}
	h = e
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	Fn47191(m, l0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if j == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	m.T0[w].(func(*base.Module, i))(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(k)
	*B(p.Add(a, v(u(c))+32)) = b(k)
	*B(p.Add(a, v(u(c))+8)) = b(k)
	*I(p.Add(a, v(u(c))+36)) = 11027416
	y = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < y {
		goto h
	}
	z = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, z)
	a = m.M
h:
	Fn9018(m, c, 72)
	a = m.M
	if h != n {
		d = h
		goto c
	}
b:
	return
d:
	f = d
i:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if f != r {
		f = g
		goto i
	}
	h = g
	goto f
a:
	return
}
func Fn47158(m *base.Module, l0 int32) {
	a := m.M
	var l, n, d, o, e, q, f, g, r, h, c, s, j, t, w, x i
	var k, y, z i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = l0 + 4
	if l == n {
		goto b
	}
	d = l
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if o == 0 {
		goto d
	}
	e = o
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if q != 0 {
		e = q
		goto e
	}
	h = e
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	Fn47203(m, l0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if j == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	m.T0[w].(func(*base.Module, i))(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(k)
	*B(p.Add(a, v(u(c))+32)) = b(k)
	*B(p.Add(a, v(u(c))+8)) = b(k)
	*I(p.Add(a, v(u(c))+40)) = 11027476
	y = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < y {
		goto h
	}
	z = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, z)
	a = m.M
h:
	Fn9018(m, c, 88)
	a = m.M
	if h != n {
		d = h
		goto c
	}
b:
	return
d:
	f = d
i:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if f != r {
		f = g
		goto i
	}
	h = g
	goto f
a:
	return
}
func Fn47159(m *base.Module, l0 int32) {
	a := m.M
	var l, n, d, o, e, q, f, g, r, h, c, s, j, t, w, x i
	var k, y, z i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = l0 + 4
	if l == n {
		goto b
	}
	d = l
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if o == 0 {
		goto d
	}
	e = o
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if q != 0 {
		e = q
		goto e
	}
	h = e
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	Fn47215(m, l0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if j == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	m.T0[w].(func(*base.Module, i))(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(k)
	*B(p.Add(a, v(u(c))+32)) = b(k)
	*B(p.Add(a, v(u(c))+8)) = b(k)
	*I(p.Add(a, v(u(c))+40)) = 11027476
	y = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < y {
		goto h
	}
	z = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, z)
	a = m.M
h:
	Fn9018(m, c, 88)
	a = m.M
	if h != n {
		d = h
		goto c
	}
b:
	return
d:
	f = d
i:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if f != r {
		f = g
		goto i
	}
	h = g
	goto f
a:
	return
}
func Fn47160(m *base.Module, l0 int32) {
	a := m.M
	var l, n, d, o, e, q, f, g, r, h, c, s, j, t, w, x i
	var k, y, z i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = l0 + 4
	if l == n {
		goto b
	}
	d = l
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if o == 0 {
		goto d
	}
	e = o
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if q != 0 {
		e = q
		goto e
	}
	h = e
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	Fn47227(m, l0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if j == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	m.T0[w].(func(*base.Module, i))(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(k)
	*B(p.Add(a, v(u(c))+32)) = b(k)
	*B(p.Add(a, v(u(c))+8)) = b(k)
	*I(p.Add(a, v(u(c))+36)) = 11027416
	y = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < y {
		goto h
	}
	z = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, z)
	a = m.M
h:
	Fn9018(m, c, 72)
	a = m.M
	if h != n {
		d = h
		goto c
	}
b:
	return
d:
	f = d
i:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if f != r {
		f = g
		goto i
	}
	h = g
	goto f
a:
	return
}
func Fn47161(m *base.Module, l0 int32) {
	a := m.M
	var l, n, d, o, e, q, f, g, r, h, c, s, j, t, w, x i
	var k, y, z i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = l0 + 4
	if l == n {
		goto b
	}
	d = l
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if o == 0 {
		goto d
	}
	e = o
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if q != 0 {
		e = q
		goto e
	}
	h = e
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	Fn47239(m, l0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if j == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	m.T0[w].(func(*base.Module, i))(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 1))) = b(k)
	*B(p.Add(a, v(u(c))+32)) = b(k)
	*B(p.Add(a, v(u(c))+8)) = b(k)
	*I(p.Add(a, v(u(c))+40)) = 11027920
	y = i(*S(p.Add(a, v(u(c))+87)))
	if -1 < y {
		goto h
	}
	z = *I(p.Add(a, v(u(c))+76))
	Fn9058(m, z)
	a = m.M
h:
	Fn9018(m, c, 104)
	a = m.M
	if h != n {
		d = h
		goto c
	}
b:
	return
d:
	f = d
i:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if f != r {
		f = g
		goto i
	}
	h = g
	goto f
a:
	return
}
func Fn47163(m *base.Module, l0 int32) {
	a := m.M
	var l, n, d, o, e, q, f, g, r, h, c, s, j, t, w, x i
	var k, y, z i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = l0 + 4
	if l == n {
		goto b
	}
	d = l
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if o == 0 {
		goto d
	}
	e = o
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if q != 0 {
		e = q
		goto e
	}
	h = e
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	Fn47263(m, l0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if j == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	m.T0[w].(func(*base.Module, i))(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(k)
	*B(p.Add(a, v(u(c))+32)) = b(k)
	*B(p.Add(a, v(u(c))+8)) = b(k)
	*I(p.Add(a, v(u(c))+40)) = 11027476
	y = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < y {
		goto h
	}
	z = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, z)
	a = m.M
h:
	Fn9018(m, c, 88)
	a = m.M
	if h != n {
		d = h
		goto c
	}
b:
	return
d:
	f = d
i:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if f != r {
		f = g
		goto i
	}
	h = g
	goto f
a:
	return
}
func Fn47164(m *base.Module, l0 int32) {
	a := m.M
	var l, n, d, o, e, q, f, g, r, h, c, s, j, t, w, x i
	var k, y, z i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = l0 + 4
	if l == n {
		goto b
	}
	d = l
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if o == 0 {
		goto d
	}
	e = o
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if q != 0 {
		e = q
		goto e
	}
	h = e
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	Fn47275(m, l0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if j == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	m.T0[w].(func(*base.Module, i))(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(k)
	*B(p.Add(a, v(u(c))+32)) = b(k)
	*B(p.Add(a, v(u(c))+8)) = b(k)
	*I(p.Add(a, v(u(c))+36)) = 11027416
	y = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < y {
		goto h
	}
	z = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, z)
	a = m.M
h:
	Fn9018(m, c, 72)
	a = m.M
	if h != n {
		d = h
		goto c
	}
b:
	return
d:
	f = d
i:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if f != r {
		f = g
		goto i
	}
	h = g
	goto f
a:
	return
}
func Fn47512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, s, b, n, c, d, e, f, t, g, o, w, q, r, h i
	var j i
	k = 0
	l = Fn46846(m, l0+64, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	if l == l0+68 {
		j = k
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 4)))
	if b == 0 {
		j = k
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if n != 0 {
		h = n
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if c == d {
		goto c
	}
	e = 0
e:
	f = c + e
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if t != b {
		goto f
	}
	g = d - c - e + -4
	o = f + 4
	if o != d {
		goto g
	}
	q = 0
h:
	*I(p.Add(a, v(u(l0))+212)) = f + g
	h = q
b:
	*I(p.Add(a, v(u(b))+4)) = h + 1
	j = b
a:
	return j
d:
	return 0
c:
	h = 0
	goto b
f:
	r = e + 4
	if c+r != d {
		e = r
		goto e
	}
	goto c
g:
	if g == 0 {
		goto i
	}
	base.MemoryCopy(m, f, o, g)
i:
	w = *I(p.Add(a, v(u(b))+4))
	q = w
	goto h
}
func Fn47597(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, s, b, n, c, d, e, f, t, g, o, w, q, r, h i
	var j i
	k = 0
	l = Fn46937(m, l0+64, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	if l == l0+68 {
		j = k
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 4)))
	if b == 0 {
		j = k
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if n != 0 {
		h = n
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if c == d {
		goto c
	}
	e = 0
e:
	f = c + e
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if t != b {
		goto f
	}
	g = d - c - e + -4
	o = f + 4
	if o != d {
		goto g
	}
	q = 0
h:
	*I(p.Add(a, v(u(l0))+212)) = f + g
	h = q
b:
	*I(p.Add(a, v(u(b))+4)) = h + 1
	j = b
a:
	return j
d:
	return 0
c:
	h = 0
	goto b
f:
	r = e + 4
	if c+r != d {
		e = r
		goto e
	}
	goto c
g:
	if g == 0 {
		goto i
	}
	base.MemoryCopy(m, f, o, g)
i:
	w = *I(p.Add(a, v(u(b))+4))
	q = w
	goto h
}
func Fn47651(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, s, b, n, c, d, e, f, t, g, o, w, q, r, h i
	var j i
	k = 0
	l = Fn47031(m, l0+64, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	if l == l0+68 {
		j = k
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 72, 4)))
	if b == 0 {
		j = k
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if n != 0 {
		h = n
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if c == d {
		goto c
	}
	e = 0
e:
	f = c + e
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if t != b {
		goto f
	}
	g = d - c - e + -4
	o = f + 4
	if o != d {
		goto g
	}
	q = 0
h:
	*I(p.Add(a, v(u(l0))+212)) = f + g
	h = q
b:
	*I(p.Add(a, v(u(b))+4)) = h + 1
	j = b
a:
	return j
d:
	return 0
c:
	h = 0
	goto b
f:
	r = e + 4
	if c+r != d {
		e = r
		goto e
	}
	goto c
g:
	if g == 0 {
		goto i
	}
	base.MemoryCopy(m, f, o, g)
i:
	w = *I(p.Add(a, v(u(b))+4))
	q = w
	goto h
}
func Fn47681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, s, b, n, c, d, e, f, t, g, o, w, q, r, h i
	var j i
	k = 0
	l = Fn46876(m, l0+64, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	if l == l0+68 {
		j = k
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 4)))
	if b == 0 {
		j = k
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if n != 0 {
		h = n
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if c == d {
		goto c
	}
	e = 0
e:
	f = c + e
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if t != b {
		goto f
	}
	g = d - c - e + -4
	o = f + 4
	if o != d {
		goto g
	}
	q = 0
h:
	*I(p.Add(a, v(u(l0))+212)) = f + g
	h = q
b:
	*I(p.Add(a, v(u(b))+4)) = h + 1
	j = b
a:
	return j
d:
	return 0
c:
	h = 0
	goto b
f:
	r = e + 4
	if c+r != d {
		e = r
		goto e
	}
	goto c
g:
	if g == 0 {
		goto i
	}
	base.MemoryCopy(m, f, o, g)
i:
	w = *I(p.Add(a, v(u(b))+4))
	q = w
	goto h
}
func Fn47762(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, s, b, n, c, d, e, f, t, g, o, w, q, r, h i
	var j i
	k = 0
	l = Fn47057(m, l0+64, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	if l == l0+68 {
		j = k
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	if b == 0 {
		j = k
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if n != 0 {
		h = n
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if c == d {
		goto c
	}
	e = 0
e:
	f = c + e
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if t != b {
		goto f
	}
	g = d - c - e + -4
	o = f + 4
	if o != d {
		goto g
	}
	q = 0
h:
	*I(p.Add(a, v(u(l0))+212)) = f + g
	h = q
b:
	*I(p.Add(a, v(u(b))+4)) = h + 1
	j = b
a:
	return j
d:
	return 0
c:
	h = 0
	goto b
f:
	r = e + 4
	if c+r != d {
		e = r
		goto e
	}
	goto c
g:
	if g == 0 {
		goto i
	}
	base.MemoryCopy(m, f, o, g)
i:
	w = *I(p.Add(a, v(u(b))+4))
	q = w
	goto h
}
func Fn48000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, l, c, e, n, o, q, r, s, d, t, f, w, g, x, h i
	var y, j, z, A, k, C, D i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	c = l + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 4))) = c
	*I(p.Add(a, v(u(b))+340)) = c
	e = *I(p.Add(a, v(u(b))+4))
	if e == 0 {
		d = c
		goto a
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1706, 1))))
	if n&1 == 0 {
		d = c
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 152, 4)))
	m.T0[q].(func(*base.Module, i))(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(b))+344))
	d = s
a:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	f = i(u(t+31)>>3) & 536870908
	if f == 0 {
		goto d
	}
	w = *I(p.Add(a, u(d)))
	base.MemoryFill(m, w, i(255), f)
d:
	g = *I(p.Add(a, v(u(b))+340))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = i(u(x+31)>>3) & 536870908
	if h == 0 {
		goto e
	}
	y = *I(p.Add(a, u(g)))
	base.MemoryFill(m, y, i(255), h)
e:
	j = Fn47999(m, l0, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if j != 0 {
		goto c
	}
	A = *I(p.Add(a, u(b)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 304, 4)))
	if k == 0 {
		goto c
	}
	C = *I(p.Add(a, v(u(b))+60))
	D = *I(p.Add(a, v(u(b))+56))
	base.MemoryCopy(m, C, D, k)
c:
	return j
b:
	return 0
}
func Fn48596(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, r, s, d, t, w, e, f, x, y, g, z, A, h, j i
	var k, B, C, D, l, E, F, c, G, H, J, n, K, o i
	q = m.G0
	b = q - 16
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 84, 4)))
	d = m.T0[s].(func(*base.Module, i) i)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if e < 0 {
		goto b
	}
	f = e
c:
	if f == 0 {
		goto d
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 92, 4)))
	g = m.T0[y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if h < 0 {
		goto e
	}
	j = h
f:
	if j != 0 {
		o = 0
		goto g
	}
d:
	k = Fn48455(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+-60)), 0, 4)))
	l = k + D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	c = m.T0[F].(func(*base.Module, i) i)(m, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 1332173
	if J < 0 {
		goto h
	}
	n = c
i:
	*I(p.Add(a, u(b))) = n
	Fn52178(m, 3506, 0, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = 1
g:
	m.G0 = b + 16
	return o
a:
	return 0
b:
	f = w
	goto c
e:
	j = A
	goto f
h:
	n = H
	goto i
}
func Fn48673(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, r, s, d, t, w, e, f, x, y, g, z, A, h, j i
	var k, B, C, D, l, E, F, c, G, H, J, n, K, o i
	q = m.G0
	b = q - 16
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 84, 4)))
	d = m.T0[s].(func(*base.Module, i) i)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if e < 0 {
		goto b
	}
	f = e
c:
	if f == 0 {
		goto d
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 92, 4)))
	g = m.T0[y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if h < 0 {
		goto e
	}
	j = h
f:
	if j != 0 {
		o = 0
		goto g
	}
d:
	k = Fn48531(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+-60)), 0, 4)))
	l = k + D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	c = m.T0[F].(func(*base.Module, i) i)(m, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 1332173
	if J < 0 {
		goto h
	}
	n = c
i:
	*I(p.Add(a, u(b))) = n
	Fn52178(m, 3506, 0, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = 1
g:
	m.G0 = b + 16
	return o
a:
	return 0
b:
	f = w
	goto c
e:
	j = A
	goto f
h:
	n = H
	goto i
}
func Fn48885(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, h, k, l, n, o, q, r, s, t, w, x, y, z i
	var A, C i
	var d, e, D j
	f = m.G0
	c = Fn52206(m, 64, 16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = d
	e = -1
	*J(p.Add(a, v(u(c))+8)) = e
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(k)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 8))) = d
	*I(p.Add(a, v(u(c))+32)) = 11060948
	*I(p.Add(a, u(c))) = 11060784
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 8))) = d
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 60, 4)))
	D = m.T0[n].(func(*base.Module, i) j)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = D
	q = *I(p.Add(a, u(c)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 56, 4)))
	m.T0[r].(func(*base.Module, i))(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 68, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 72, 4)))
	m.T0[A].(func(*base.Module, i, i))(m, c, x)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return c + 32
b:
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn50428(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aj, c, l, ak, al, d, x, O, y, P, z, Q, A, R, C, T i
	var U, D, V, E, W, h, e, f, n, am, q, F, r, G, X, Y i
	var Z, aa, H, J, s, t, ab, ac, ad, K, L, w, ae, af, ag, ah i
	var N, k, g, ai, an, ao, ap, aq, ar, o, as, at, au, av, aw, ax i
	var ay, az i
	var aA j
	_, _ = ap, at
	aj = m.G0
	c = aj - 224
	m.G0 = c
	l = c + 16
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if al < 0 {
		goto f
	}
	d = l1
g:
	x = 192
	if (d^l)&3 == 0 {
		goto h
	}
	J = d
	s = x
	t = l
e:
	if s == 0 {
		N = t
		goto c
	}
	ab = J
	ac = s
	ad = t
i:
	K = ab
	L = ac
	w = ad
j:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(ae)
	if ae != 0 {
		goto k
	}
	k = w
	g = L
a:
	if g == 0 {
		goto l
	}
	base.MemoryFill(m, k, i(0), g)
l:
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 108, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 48, 4)))
	ap = m.T0[ao].(func(*base.Module, i, i) i)(m, ai, c+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	ar = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 1))) = b(ar)
	o = Fn11138(m, c+4, c+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 1
	at = Fn12400(m, l0+8, o)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 16043876
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < ay {
		goto n
	}
	az = *I(p.Add(a, u(o)))
	Fn9058(m, az)
	a = m.M
n:
	m.G0 = c + 224
	return 0
f:
	d = ak
	goto g
c:
	k = N
	g = 0
	goto a
h:
	if d&3 != 0 {
		goto o
	}
	h = d
	e = x
	f = l
	n = 1
b:
	if n == 0 {
		N = f
		goto c
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if am != 0 {
		goto p
	}
	k = f
	g = e
	goto a
o:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(O)
	if O == 0 {
		k = l
		g = x
		goto a
	}
	y = c + 17
	P = 191
	z = d + 1
	if z&3 == 0 {
		goto q
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(Q)
	if Q == 0 {
		k = y
		g = P
		goto a
	}
	A = c + 18
	R = 190
	C = d + 2
	if C&3 == 0 {
		goto r
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(T)
	if T == 0 {
		k = A
		g = R
		goto a
	}
	U = 3
	D = c + 19
	V = 189
	E = d + U
	if E&U == 0 {
		goto s
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(W)
	if W == 0 {
		k = D
		g = V
		goto a
	}
	h = d + 4
	e = 188
	f = c + 20
	n = 1
	goto b
q:
	h = z
	e = P
	f = y
	n = 1
	goto b
r:
	h = C
	e = R
	f = A
	n = 1
	goto b
s:
	h = E
	e = V
	f = D
	n = 1
	goto b
p:
	if u(e) < 4 {
		J = h
		s = e
		t = f
		goto e
	}
	q = h
	F = e
	r = f
t:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	X = -2139062144
	if (16843008-G|G)&X != X {
		ab = q
		ac = F
		ad = r
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = G
	Y = 4
	Z = r + Y
	aa = q + Y
	H = F + -4
	if 3 < u(H) {
		q = aa
		F = H
		r = Z
		goto t
	}
	J = aa
	s = H
	t = Z
	goto e
u:
	N = ag
	goto c
k:
	af = 1
	ag = w + af
	ah = L + -1
	if ah != 0 {
		K = K + af
		L = ah
		w = ag
		goto j
	}
	goto u
d:
	return 0
m:
	av = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aw {
		goto v
	}
	ax = *I(p.Add(a, u(o)))
	Fn9058(m, ax)
	a = m.M
v:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto d
}
func Fn51264(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, j, k, l, n, o, q, r, s, t, e, b, w, x, y i
	var z, f, c, A, B, g, C, D, E, F, G, H, J i
	_ = s
	d = *I(p.Add(a, base.MemoryEA32(m, u(l1), 0, 4)))
	*I(p.Add(a, base.MemoryEA32(m, u(l0), 0, 4))) = d
	h = *I(p.Add(a, base.MemoryEA32(m, u(d+-24), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA32(m, u(l1), 24, 28)))
	*I(p.Add(a, base.MemoryEA32(m, u(l0+h), 0, 4))) = j
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA32(m, u(k+-20), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA32(m, u(l1), 28, 32)))
	*I(p.Add(a, base.MemoryEA32(m, u(l0+l), 0, 4))) = n
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA32(m, u(o+-28), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA32(m, u(l1), 32, 36)))
	*I(p.Add(a, base.MemoryEA32(m, u(l0+q), 0, 4))) = r
	s = Fn48793(m, l0+92)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA32(m, u(l0), 60, 64))) = 11021644
	e = l0 + 76
	b = *I(p.Add(a, base.MemoryEA32(m, u(l0), 80, 84)))
	if b == 0 {
	} else {
		w = *I(p.Add(a, base.MemoryEA32(m, u(b), 0, 4)))
		Fn46572(m, e, w)
		a = m.M
		x = *I(p.Add(a, base.MemoryEA32(m, u(b), 4, 8)))
		Fn46572(m, e, x)
		a = m.M
		y = i(*S(p.Add(a, base.MemoryEA32(m, u(b), 27, 28))))
		if -1 < y {
		} else {
			z = *I(p.Add(a, v(u(b))+16))
			Fn9058(m, z)
			a = m.M
		}
		Fn9018(m, b, 28)
		a = m.M
	}
	f = l0 + 64
	c = *I(p.Add(a, v(u(l0))+68))
	if c == 0 {
	} else {
		A = *I(p.Add(a, base.MemoryEA32(m, u(c), 0, 4)))
		Fn46564(m, f, A)
		a = m.M
		B = *I(p.Add(a, base.MemoryEA32(m, u(c), 4, 8)))
		Fn46564(m, f, B)
		a = m.M
		Fn46582(m, c+16)
		a = m.M
		Fn9018(m, c, 40)
		a = m.M
	}
	g = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = g
	C = *I(p.Add(a, base.MemoryEA32(m, u(g+-24), 0, 4)))
	D = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, base.MemoryEA32(m, u(l0+C), 0, 4))) = D
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA32(m, u(E+-20), 0, 4)))
	G = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, base.MemoryEA32(m, u(l0+F), 0, 4))) = G
	H = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < H {
	} else {
		J = *I(p.Add(a, v(u(l0))+16))
		Fn9058(m, J)
		a = m.M
	}
	return l0
}
func Fn51708(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, j, d, b, k, l, n, o, e, c, q, r, s, t i
	var w, x, y, z, A, B, C, D i
	_, _ = f, h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))) = 11108428
	*I(p.Add(a, u(l0))) = 11108004
	f = Fn51703(m, l0+256)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn51704(m, l0+232)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4))) = 11021644
	d = l0 + 216
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if b == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn46572(m, d, k)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn46572(m, d, l)
	a = m.M
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < n {
		goto c
	}
	o = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, o)
	a = m.M
c:
	Fn9018(m, b, 28)
	a = m.M
b:
	e = l0 + 204
	c = *I(p.Add(a, v(u(l0))+208))
	if c == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn46564(m, e, q)
	a = m.M
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn46564(m, e, r)
	a = m.M
	Fn46582(m, c+16)
	a = m.M
	Fn9018(m, c, 40)
	a = m.M
d:
	s = i(*S(p.Add(a, v(u(l0))+199)))
	if -1 < s {
		goto e
	}
	t = *I(p.Add(a, v(u(l0))+188))
	Fn9058(m, t)
	a = m.M
e:
	w = i(*S(p.Add(a, v(u(l0))+187)))
	if -1 < w {
		goto f
	}
	x = *I(p.Add(a, v(u(l0))+176))
	Fn9058(m, x)
	a = m.M
f:
	y = i(*S(p.Add(a, v(u(l0))+175)))
	if -1 < y {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+164))
	Fn9058(m, z)
	a = m.M
g:
	A = i(*S(p.Add(a, v(u(l0))+163)))
	if -1 < A {
		goto h
	}
	B = *I(p.Add(a, v(u(l0))+152))
	Fn9058(m, B)
	a = m.M
h:
	C = Fn51264(m, l0, 11108680)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return C
	}
a:
	return 0
}
func Fn51920(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t j
	var e, w, c, b, l, x, h, y, n, o, f, g, z, k, q, d i
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	e = Fn25781(m, l0, r)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	l = base.I32_popcnt(b)
	if 1 < u(l) {
		goto e
	}
	h = (b + -1) & e
b:
	y = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(y+h<<2)), 0, 4)))
	if n == 0 {
		d = c
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if o == 0 {
		d = c
		goto a
	}
	s = *J(p.Add(a, u(l1)))
	f = o
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if e == g {
		goto g
	}
	if 1 < u(l) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	q = *I(p.Add(a, u(f)))
	if q != 0 {
		f = q
		goto f
	}
	d = c
a:
	return d
d:
	return 0
e:
	if u(e) < u(b) {
		h = e
		goto b
	}
	x = base.I32_rem_u_s(e, b)
	h = x
	goto b
g:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if t != s {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	z = base.I32_rem_u_s(g, b)
	k = z
	goto c
}
func Fn52094(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, k, l, n, f, o, q, r, g, s, h, j, c, t, w, x i
	var d, y, z, A, C, D i
	_, _ = k, D
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if e == 0 {
		goto b
	}
	k = m.T0[e].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+108)) = 0
b:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 1))))
	if n != 1 {
		j = 0
		goto c
	}
	f = 0
	*B(p.Add(a, v(u(l0))+160)) = b(f)
	o = *I(p.Add(a, v(u(l0))+132))
	if o == -1 {
		g = f
		goto d
	}
	q = Fn52085(m, l0, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = q
d:
	s = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, s)
	a = m.M
	h = 0
	*I(p.Add(a, v(u(l0))+24)) = h
	*I(p.Add(a, v(u(l0))+16)) = h
	j = g
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if c == 0 {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	m.T0[w].(func(*base.Module, i))(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	if d == 0 {
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	m.T0[z].(func(*base.Module, i))(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	C = *I(p.Add(a, v(u(l0))+96))
	if C == 3 {
		*I(p.Add(a, v(u(l0))+96)) = 0
		D = *I(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 4)))
	}
	return j
a:
	return 0
}
func Fn52147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, g, s, c, h, t, j, k, w, l, e, x, n, o, f i
	var d, y, q i
	r = m.G0
	b = r - 16
	m.G0 = b
	g = l2 + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if s != 0 {
		c = g
		h = 0
		for {
			t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			j = (t+7)&-8 + h
			k = c + 8
			w = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
			if w != 0 {
				c = k
				h = j
				continue
			}
			break
			break
		}
		*I(p.Add(a, v(u(b))+12)) = k
		l = j
	} else {
		l = 0
	}
	e = Fn52206(m, l, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		return 0
	}
	if e == 0 {
	} else {
		*I(p.Add(a, v(u(b))+12)) = l2 + 4
		n = *I(p.Add(a, u(l2)))
		if n == 0 {
		} else {
			o = n
			f = e
			for {
				*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = f
				d = *I(p.Add(a, v(u(b))+12))
				*I(p.Add(a, v(u(b))+12)) = d + 4
				y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
				*I(p.Add(a, v(u(b))+12)) = d + 8
				q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
				if q != 0 {
					o = q
					f = f + (y+7)&-8
					continue
				}
				break
				break
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn52452(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, b, h, f, k, l, n, o, q, r, s, t, w, x, y i
	var g, d i
	var z, A j
	_ = t
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e == 18402792 {
		d = 1
		goto b
	}
	b = Fn9012(m, 12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = f
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	*I(p.Add(a, u(b))) = k
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18402744, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i) i)(m, 18402752, 499292, 56)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	*I(p.Add(a, u(l1))) = b
	if o != 0 {
		goto e
	}
	g = 18402752
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = g
	d = 0
b:
	return d
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	s = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	if s == 0 {
		goto h
	}
	m.ExcPending = 1
	goto a
d:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, b, 12)
	a = m.M
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto c
h:
	m.G0 = c
	t = Fn9042(m, i(A))
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 1
	goto b
g:
	return 0
e:
	g = 0
	goto f
}
func Fn52595(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, j, k, l, n, o, q, r i
	_, _ = n, q
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11145536
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 167, 1))))
	if -1 < c {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+156))
	e = *I(p.Add(a, v(u(l0))+164))
	Fn9018(m, d, e&2147483647)
	a = m.M
a:
	b = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, v(u(l0))+8)) = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8+f)), 0, 4))) = g
	*I(p.Add(a, v(u(l0))+20)) = 9686584
	h = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(l0))+16)) = h
	j = i(*S(p.Add(a, v(u(l0))+63)))
	if -1 < j {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+52))
	l = *I(p.Add(a, v(u(l0))+60))
	Fn9018(m, k, l&2147483647)
	a = m.M
b:
	*I(p.Add(a, v(u(l0))+20)) = 9686480
	n = Fn8423(m, l0+24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	q = Fn8075(m, l0+72)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return l0
	}
c:
	return 0
}
func Fn52735(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, h, j, b, d, k, l, n, o, q, r, s, t, e, w i
	var x, y, z, f, A, B, C i
	_, _ = o, r
	c = m.G0
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 111, 1))))
	if -1 < g {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+100))
	j = *I(p.Add(a, v(u(l0))+108))
	Fn9018(m, h, j&2147483647)
	a = m.M
b:
	b = *I(p.Add(a, v(u(l0))+92))
	d = 0
	*I(p.Add(a, v(u(l0))+92)) = d
	if b == d {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	m.T0[l].(func(*base.Module, i))(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	o = Fn52734(m, l0+84)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn43901(m, l0+44)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+28))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if e == 0 {
		goto d
	}
	w = *I(p.Add(a, v(u(l0))+16))
	m.T0[e].(func(*base.Module, i))(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
d:
	z = *I(p.Add(a, v(u(l0))+12))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if f == 0 {
		goto f
	}
	A = *I(p.Add(a, u(l0)))
	m.T0[f].(func(*base.Module, i))(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
f:
	return l0
a:
	return 0
e:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
}
func Fn52849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, D, b, c, h, k, E, d, F, l, e, n, G, H, o, q i
	var r, K, s, L, N, O, P, t, Q, w, R, S, T, x, V, W i
	var X, Y, Z i
	var aa, y, f, z, ab, A, C, ac, ad j
	g = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g
	c = g
	h = l1
a:
	k = b + 12
	E = m.G1
	d = E + 528
b:
	F = 0
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if l == F {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	n = 0
e:
	G = 0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 14887104, 4)))
	o = H * n
	if o == G {
		goto f
	}
	q = o
g:
	r = q + -1
	if r != 0 {
		q = r
		goto g
	}
f:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	s = K + 1
	*I(p.Add(a, u(k))) = s
	if u(s) < u(h) {
		goto b
	}
c:
	if base.B2i32(l == 0) == 0 {
		goto h
	}
	L = m.G1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+376)), 0, 4)))
	O = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(i(0)), base.Ui32(N)))
	if O != 0 {
		goto a
	}
	x = c
i:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if V != 1 {
		goto j
	}
	W = *I(p.Add(a, v(u(l0))+8))
	X = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(l0))+8)) = W + X
	Y = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = Y + x
	Z = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = Z + 1
j:
	m.G0 = b + 16
	return
k:
	T = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(b))+12)) = T + 4
	x = w
	goto i
h:
	P = *I(p.Add(a, v(u(b))+12))
	t = Fn9143(m)
	a = m.M
	if t != 0 {
		goto l
	}
m:
	w = c + 1
	R = Fn53246(m, l0, l3, l4, 4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto n
	}
	if R == 0 {
		c = w
		h = P + l1
		goto a
	}
	goto k
d:
	Fn59007(m)
	a = m.M
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	y = 0
	e = 14870720
	f = y
	z = y
o:
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(j(v(aa)>>(uint(f)%64)))&255<<6)), 0, 8)))
	A = ab ^ z
	C = f + 8
	if C != 64 {
		e = e + 8
		f = C
		z = A
		goto o
	}
	Fn59007(m)
	a = m.M
	*J(p.Add(a, u(d))) = A
	Fn59007(m)
	a = m.M
	ac = *J(p.Add(a, u(d)))
	ad = base.I64_rem_u_s(ac, base.I64_extend_i32_u(l2))
	n = base.I32_wrap_i64(ad)
	goto e
l:
	Q = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(Q+28)), 0, 4))) = t
	goto m
n:
	return
}
func Fn53398(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, e, r, c, b, k, s, h, t, l, n, w, f, g, x, j i
	var y, z, o, d i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = Fn53612(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	k = base.I32_popcnt(b)
	if 1 < u(k) {
		goto e
	}
	h = (b + -1) & e
b:
	t = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(t+h<<2)), 0, 4)))
	if l == 0 {
		d = c
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		d = c
		goto a
	}
	w = *I(p.Add(a, u(l1)))
	f = n
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if e == g {
		goto g
	}
	if 1 < u(k) {
		goto h
	}
	j = g & (b + -1)
c:
	if j != h {
		d = c
		goto a
	}
i:
	o = *I(p.Add(a, u(f)))
	if o != 0 {
		f = o
		goto f
	}
	d = c
a:
	return d
d:
	return 0
e:
	if u(e) < u(b) {
		h = e
		goto b
	}
	s = base.I32_rem_u_s(e, b)
	h = s
	goto b
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	z = Fn9471(m, y, w)
	a = m.M
	if z != 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		j = g
		goto c
	}
	x = base.I32_rem_u_s(g, b)
	j = x
	goto c
}
func Fn53622(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, e, r, c, b, k, s, h, t, l, n, w, f, g, x, j i
	var y, z, o, d i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = Fn53612(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	k = base.I32_popcnt(b)
	if 1 < u(k) {
		goto e
	}
	h = (b + -1) & e
b:
	t = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(t+h<<2)), 0, 4)))
	if l == 0 {
		d = c
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		d = c
		goto a
	}
	w = *I(p.Add(a, u(l1)))
	f = n
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == e {
		goto g
	}
	if 1 < u(k) {
		goto h
	}
	j = g & (b + -1)
c:
	if j != h {
		d = c
		goto a
	}
i:
	o = *I(p.Add(a, u(f)))
	if o != 0 {
		f = o
		goto f
	}
	d = c
a:
	return d
d:
	return 0
e:
	if u(e) < u(b) {
		h = e
		goto b
	}
	s = base.I32_rem_u_s(e, b)
	h = s
	goto b
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	z = Fn9471(m, y, w)
	a = m.M
	if z != 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		j = g
		goto c
	}
	x = base.I32_rem_u_s(g, b)
	j = x
	goto c
}
func Fn53651(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, j, l, n, b, e, c, o, f, d, q, r, s, t, w i
	_ = r
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if g == 0 {
		goto b
	}
	h = i(*B(p.Add(a, v(u(l0))+21)))
	if h != 5 {
		goto b
	}
	j = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	n = i(*B(p.Add(a, v(u(l0))+23)))
	b = l + n*9120
	if l1 == j {
		goto c
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4))) = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 9032, 4)))
	*I(p.Add(a, v(u(l0))+188)) = c
	if c == e {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = l0
d:
	*I(p.Add(a, v(u(b))+v(k[12]))) = l0
	o = *I(p.Add(a, v(u(b))+v(k[13])))
	if o != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+v(k[13]))) = l0
a:
	r = 9036
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(9036), 4)))))
	t = s + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(9036), 4))), u(t))
	return
b:
	Fn58989(m, 1434901, 504031, 1627)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4))) = f
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 9028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4))) = d
	if d == f {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 188, 4))) = l0
f:
	*I(p.Add(a, v(u(b))+v(k[13]))) = l0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 9032, 4)))
	if q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+v(k[12]))) = l0
	goto a
e:
	return
}
func Fn53660(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, k, l, n, o, q j
	var r, s, t, w, x, c, y, z, d, A, C, D, E, F i
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = f
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(16), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = r
	s = base.AtomicLoad32_8u(m, l1, i(20))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(s)
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 21, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))) = b(t)
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 22, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))) = h(w)
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = x
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8))) = g
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = o
	c = 72
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4))) = z
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = d
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 84, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4))) = A
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = C
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8))) = q
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 2))) = h(D)
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(E)
	Fn53504(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		return 0
	}
	return l0
}
func Fn53749(m *base.Module, l0 int32) {
	a := m.M
	var f, b, d, g, h, l, c, n, e, o, q, r, s, t, w, x i
	var y, z i
	var A j
	_, _ = q, y
	f = m.G0
	b = f - 16
	m.G0 = b
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	if u(d+-1) < 2 {
		goto c
	}
	if d != 0 {
		goto d
	}
	Fn58989(m, 0, 501420, 387)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 4221
	*I(p.Add(a, v(u(b))+8)) = 513838
	A = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = A
	Fn53641(m, c, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 1
	o = 16
	q = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4))), base.Ui32(e)))
	r = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(r))
	s = base.AtomicLoad32_8u(m, c, o)
	if s != e {
		goto e
	}
	t = 0
	base.AtomicStore32_8(m, c, i(16), t)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57688(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[14])) = z + 1
e:
	m.G0 = b + 16
	return
d:
	c = l0 + 240
	goto b
c:
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	c = h + l*9120 + 192
	goto b
a:
	return
}
func Fn53811(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, E, F, G, H, K, s, L, N, e, O, P, Q, R, t, w i
	var S i
	var f, x, y, g, d, n, b, c, o, z, h, l, q, r, A, B j
	var C, T j
	_ = E
	D = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	E = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18516944, 4)))
	G = *I(p.Add(a, k[15]))
	H = Fn53812(m, F, 64, G)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = H
	if s == 0 {
		goto c
	}
	Fn53813(m, l0, s)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	f = j(*U(p.Add(a, k[15])))
	if f == 1 {
		C = -1
		goto d
	}
	x = 1
	y = 0
	g = y
	d = 63
	n = x
	b = x
	c = y
e:
	o = f << (uint(d) % 64)
	z = 0
	if d == z {
		goto f
	}
	h = j(v(f) >> (uint(n) % 64))
g:
	if v(h) < v(b) {
		goto h
	}
	if b != h {
		l = g
		q = b
		r = c
		goto b
	}
	if v(c) < v(o) {
		l = g
		q = b
		r = c
		goto b
	}
h:
	l = g + j(1)<<(uint(d)%64)
	q = b - h - base.I64_extend_i32_u(base.B2i32(v(c) < v(o)))
	r = c - o
b:
	A = -1
	B = d + A
	if B != A {
		g = l
		d = B
		n = n + 1
		b = q
		c = r
		goto e
	}
	C = l
d:
	N = 0
	*J(p.Add(a, k[16])) = C
	*J(p.Add(a, k[17])) = f
	e = N
i:
	O = *I(p.Add(a, k[15]))
	if u(O) <= u(e) {
		goto j
	}
	P = *I(p.Add(a, u(l0)))
	Fn53814(m, P+e*192, l1)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		e = e + 1
		goto i
	}
a:
	R = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = D
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = 0
	*I(p.Add(a, u(l0))) = w
	if t == w {
		goto k
	}
	Fn53813(m, l0, t)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto l
	}
k:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
l:
	return 0
f:
	h = z
	goto g
j:
	return l0
}
func Fn53856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, w, b, h, l, x, y, d, c, n, e, o, q, r, z, s i
	var f, A, B, C, D, E, F, t, G, H, K, L, N, O, P i
	var Q j
	_ = H
	g = 0
	w = m.G0
	b = w - 8208
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if h == g {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if x == 0 {
		goto a
	}
	y = Fn11504(m, l, l1)
	a = m.M
	f = y
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = D
	*I(p.Add(a, v(u(b))+8)) = C
	*I(p.Add(a, v(u(b))+4)) = B
	*I(p.Add(a, u(b))) = A
	E = Fn9423(m, b+16, 8192, f, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	if 8190 < u(E+-1) {
		goto d
	}
	t = b + 16
	G = Fn9478(m, t)
	a = m.M
	H = Fn7953(m, l0, t, G)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
d:
	m.G0 = b + 8208
	return
a:
	d = g
	c = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[9]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[10]))), 0, 4)))
	if l1 < e {
		goto g
	}
	if l1 < n+e {
		goto h
	}
g:
	o = c + 4
	if o != 0 {
		d = n + d
		c = o
		goto f
	}
	f = 0
	goto b
h:
	q = 0
	r = d + l1 - e
	if r < q {
		s = q
		goto i
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r*24+i(k[18]))), 0, 4)))
	s = z
i:
	f = s
	goto b
c:
	return
e:
	L = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < N {
		goto j
	}
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, O, P&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto c
}
func Fn53891(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var h, b, c, k, l, f, g, e, n, o, d, q, r, s, t, w i
	var x, y i
	var z, A j
	_ = s
	h = m.G0
	b = h - 32
	m.G0 = b
	c = Fn58867(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 4))) = 278380
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 438
	*I(p.Add(a, v(u(b))+20)) = 505635
	z = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = z
	Fn58108(m, c, b+8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 4))) = 2
	if l0 != 0 {
		d = l0
		goto c
	}
	f = 0
	g = 1
	e = Fn54112(m, l1, f, f, g, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	Fn53890(m, e, 1, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = e
c:
	A = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(336), 8)))))
	if A != base.I64_extend_i32_u(l2) {
		goto b
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 62, 1))))
	if q&64 == 0 {
		goto b
	}
	Fn54054(m, c, d, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn58906(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	Fn58109(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = c
	Fn58874(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn58876(m, b+28)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn54045(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, e, f, b, o, g, c, q, r, s, t, w, x, y, z, A i
	var B, h, C, d, k, D, E i
	var l j
	n = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	if e != 0 {
		goto b
	}
	f = 0
	b = Fn59055(m, f, 1024, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	g = b + 16
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l
	c = b + 24
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = q
	*I(p.Add(a, u(g))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	s = r + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(s))
c:
	t = *I(p.Add(a, u(l0)))
	w = Fn58297(m, l1, t, l2, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	Fn56220(m, y, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn59059(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	d = h
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn59057(m, b, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if k != 0 {
		d = k
		goto d
	}
b:
	return
a:
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return
}
func Fn54180(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var g, b, f, h, k, d, l, n, o, q, c, r, s, t, w, x i
	var y, z, A, B, C, D, e i
	var E j
	_ = s
	g = m.G0
	b = g - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	f = 1
	h = Fn46965(m, l0, l2, b+28)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h != 0 {
		e = f
		goto b
	}
	d = *I(p.Add(a, v(u(b))+28))
	if d == 0 {
		e = f
		goto b
	}
	*I(p.Add(a, v(u(b))+24)) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 76, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	c = Fn11138(m, b+12, 459957)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = Fn46405(m, o, c, b+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < z {
		goto e
	}
	A = *I(p.Add(a, u(c)))
	Fn9058(m, A)
	a = m.M
e:
	B = *I(p.Add(a, v(u(b))+24))
	C = Fn53509(m, B, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = base.B2i32(C != 10)
b:
	m.G0 = b + 32
	return e
a:
	return 0
d:
	w = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < x {
		goto f
	}
	y = *I(p.Add(a, u(c)))
	Fn9058(m, y)
	a = m.M
f:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto a
c:
	goto a
}
func Fn54625(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, l, b, n, o, q, r, s, t, w, x, y, c, z i
	var A, C, D, E, F i
	var G, d, e, H, K j
	_, _, _, _ = l, t, z, K
	f = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	G = Fn57690(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = base.AtomicFence(m)
	b = base.AtomicLoad32_8u(m, l0, i(44))
	if b != 1 {
		goto c
	}
	n = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(n))
	o = base.AtomicLoad32_8u(m, l0, i(36))
	if o != 1 {
		goto d
	}
	q = 0
	base.AtomicStore32_8(m, l0, i(36), q)
	r = *I(p.Add(a, v(u(l0))+12))
	Fn57688(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[14])) = w + 1
d:
	x = 0
	y = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427061, 1))))
	if y&128 == x {
		goto b
	}
	c = 0
	z = 18459256
	d = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c, i(18459256), 8)))))
	e = d + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, c, i(18459256), 8))), v(e))
	H = *J(p.Add(a, base.MemoryEA(m, 0, 18459264, 8)))
	if d < H {
		goto b
	}
	*J(p.Add(a, k[19])) = e
b:
	A = *I(p.Add(a, v(u(l0))+40))
	Fn57679(m, A, G)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+40))
	K = Fn57690(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	return b
a:
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
}
func Fn54762(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, b, g, h, l, n, o, q, r, s, t, w i
	var x, y, z, A, d j
	_, _ = t, y
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 296, 8)))
	if x != 0 {
		goto c
	}
	y = Fn54763(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	h = i(*B(p.Add(a, v(u(l0))+49)))
	if h&2 != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = 0
b:
	m.G0 = c + 16
	return 10
a:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 2828
	*I(p.Add(a, v(u(c))+8)) = 505868
	z = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = z
	Fn52839(m, b+208, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	A = *J(p.Add(a, v(u(b))+280))
	d = A + 1
	*J(p.Add(a, v(u(b))+280)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = d
	n = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(208), 4))), u(n))
	o = base.AtomicLoad32_8u(m, b, i(236))
	if o != 1 {
		goto b
	}
	q = 0
	base.AtomicStore32_8(m, b, i(236), q)
	r = *I(p.Add(a, v(u(b))+212))
	Fn57688(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[14])) = w + 1
	goto b
}
func Fn54773(m *base.Module, l0 int32) {
	a := m.M
	var k, b, q, l, d, r, s, t, e, n, f, w, x, g, h, c i
	var o, y j
	k = 0
	b = Fn59055(m, k, 32, k)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	l = b + 16
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = o
	d = b + 24
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = r
	*I(p.Add(a, u(l))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	t = s + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(t))
c:
	base.MemoryFill(m, l0, i(0), i(40))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	y = j(*U(p.Add(a, v(u(e))+28)))
	if v(base.I64_extend_i32_u(n)+16) <= v(y) {
		g = n
		h = e
		goto b
	}
	f = Fn59052(m, b, 16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	c = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 23251
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b
	*I(p.Add(a, v(u(c))+8)) = 23252
	*I(p.Add(a, u(c))) = 23253
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = c
	return
a:
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4))) = g + 16
	c = h + g
	goto e
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	g = x
	h = f
	goto b
}
func Fn54983(m *base.Module, l0 int32) {
	a := m.M
	var h, c, d, e, k, l, n, o, q, r, f, g, s, t, w, x i
	var y i
	var z j
	_ = o
	h = m.G0
	c = h - 80
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != 0 {
		f = d
		goto c
	}
	e = Fn9055(m, 160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = e
	if e == 0 {
		goto b
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	Fn55075(m, l0+88, z, c+16, 58)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 11157607
	*I(p.Add(a, v(u(c))+4)) = 47
	*I(p.Add(a, u(c))) = c + 16
	o = Fn9423(m, n, 160, 172942, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+12))
	f = r
c:
	g = Fn57587(m, f, c+14, c+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(g)
	if g == 0 {
		goto b
	}
	t = i(*B(p.Add(a, v(u(c))+14)))
	if t&1 != 0 {
		goto b
	}
	w = *I(p.Add(a, v(u(l0))+12))
	x = Fn57598(m, w, 54, 105, 0, c+15)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = x
b:
	m.G0 = c + 80
	return
a:
	return
}
func Fn55279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, h, f, k, l, e, g, n, o, q, r, s i
	var d, t j
	c = Fn9055(m, 104)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	f = Fn9036(m, 4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9706628
	Fn9040(m, f, 9706744, 3542)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = d
	e = 0
	*I(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, u(c))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 8))) = d
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(c))+16)) = t
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(c))+44)) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c+76)), 0, 4))) = e
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 1))))
	r = q & 1
	*B(p.Add(a, v(u(c))+48)) = b(r)
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = e
	*I(p.Add(a, v(u(c))+80)) = s
	*J(p.Add(a, v(u(c))+84)) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c+92)), 0, 1))) = b(e)
	return c
a:
	return 0
}
func Fn55516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, o, e, f, q, r, s, t, g, w, b, x, h, y, z, k i
	var l, n, c i
	var A j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l1
	d = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, v(u(l0))+4))
	if u(o<<5) < u(l1) {
		goto c
	}
	e = 0
	if d == e {
		c = e
		goto a
	}
	f = o << 2
	if f == 0 {
		c = e
		goto a
	}
	q = 0
	if f == q {
		c = q
		goto a
	}
	r = 0
	base.MemoryFill(m, d, r, f)
	return r
a:
	return c
c:
	s = i(u(l1) >> 3)
	t = s + base.B2i32(u(s<<5) < u(l1))
	*I(p.Add(a, v(u(l0))+4)) = t
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	b = t << 2
	x = (b + 7) & -8
	A = j(*U(p.Add(a, v(u(g))+28)))
	if v(base.I64_extend_i32_u(w)+base.I64_extend_i32_u(x)) <= v(A) {
		k = g
		l = w
		goto b
	}
	h = Fn59052(m, l2, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if h != 0 {
		goto e
	}
	n = 0
f:
	if b == 0 {
		goto g
	}
	base.MemoryFill(m, n, i(0), b)
g:
	*I(p.Add(a, u(l0))) = n
	c = d
	goto a
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4))) = l + x
	n = k + l
	goto f
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	k = h
	l = z
	goto b
d:
	return 0
}
func Fn55668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, b, n, o, q, h, c, d, e, j, k, r, w, f, s, x i
	var y, z, A, B, C, D, E, F, g, G, H, l i
	_ = G
	t = m.G0
	b = t - 16
	m.G0 = b
	n = b + 4
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	if u(q) < 12 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	c = 24
	d = 65280
	e = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = h<<(uint(c)%32) | h&d<<(uint(e)%32) | (i(u(h)>>(uint(e)%32))&d | i(u(h)>>(uint(c)%32)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = j<<(uint(c)%32) | j&d<<(uint(e)%32) | (i(u(j)>>(uint(e)%32))&d | i(u(j)>>(uint(c)%32)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4))) = k<<(uint(c)%32) | k&d<<(uint(e)%32) | (i(u(k)>>(uint(e)%32))&d | i(u(k)>>(uint(c)%32)))
d:
	if 11 < u(q) {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 236487
	r = 3863
	Fn52178(m, r, 0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = r
c:
	m.G0 = b + 16
	return l
e:
	f = l0 + l2*52 + 248
	s = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	switch x + -2 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	default:
		l = s
		goto c
	}
a:
	return 0
b:
	if g == 0 {
		l = s
		goto c
	}
	G = Fn55584(m, l0, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = g
	goto c
i:
	E = Fn55667(m, l0, f, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = E
	goto b
h:
	C = Fn55662(m, l0, f, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = C
	goto b
g:
	A = Fn55656(m, l0, f, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = A
	goto b
f:
	y = Fn55654(m, b, f, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = y
	goto b
}
func Fn56213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, j, c, k, l, n, e, f, d, t, w, x, o, y, q i
	var z, r, s i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	h = l1 + 4
	e = h
	f = h
a:
	d = Fn9012(m, 20)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = e
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = w
	x = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if o == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = o
e:
	y = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, y, d)
	a = m.M
	q = 1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = z + q
	r = d
	s = q
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(s)
	*I(p.Add(a, u(l0))) = r
	return
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(k) <= u(j) {
		goto g
	}
	l = *I(p.Add(a, u(c)))
	if l != 0 {
		c = l
		goto b
	}
	e = c
	f = c
	goto a
h:
	e = c
	f = c + 4
	goto a
g:
	if !(u(k) < u(j)) {
		r = c
		s = 0
		goto f
	}
	n = *I(p.Add(a, v(u(c))+4))
	if n != 0 {
		c = n
		goto b
	}
	goto h
d:
	return
}
func Fn56368(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, c, f, q, r, g, s, t, w, k, d, x, l, y, z, e i
	var A, n, C i
	var D j
	_ = s
	o = m.G0
	c = o - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	g = i(u(r)>>1) & 15
	if g != 0 {
		goto a
	}
	D = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = D
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(y) <= u(l) {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	e = l
d:
	*I(p.Add(a, u(c))) = z
	*I(p.Add(a, v(u(c))+4)) = e
	Fn53763(m, c, c+8, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	n = e + 1
	C = *I(p.Add(a, v(u(l1))+4))
	if u(n) < u(C) {
		e = n
		goto d
	}
c:
	m.G0 = c + 16
	return
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = i(512) << (uint(g) % 32) & 130048
	s = 0
	t = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	w = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	k = (t | w<<16) & 131071
	if k != 0 {
		goto f
	}
	d = 147456
g:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 2))) = h(d)
	x = i(u(d) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 1))) = b(x)
	goto b
f:
	d = k | 131072
	goto g
e:
	return
}
func Fn56384(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, d, b, g, q, h, c, k, l, r, n, s, e, t, w, x i
	var y, z, A, B, C, f i
	var D j
	_, _, _ = w, z, B
	o = m.G0
	d = o - 160
	m.G0 = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	q = *I(p.Add(a, v(u(b))+36))
	h = *I(p.Add(a, v(u(b))+32))
	if u((q-h)>>2) <= u(g) {
		goto c
	}
	*I(p.Add(a, v(u(b))+44)) = g + 1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h+g<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = -1
	k = *I(p.Add(a, v(u(c))+24))
	if k == 0 {
		f = c
		goto a
	}
	l = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = l
	r = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = l
	f = c
a:
	m.G0 = d + 160
	return f
c:
	n = 0
	s = base.AtomicLoad32_8u(m, b, i(29))
	if s != 1 {
		f = n
		goto a
	}
	e = Fn52838(m, d+8, 3, 13966)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150376
	w = Fn9639(m, e+4, 488374, 36)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	B = Fn59015(m, e)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		f = n
		goto a
	}
b:
	return 0
d:
	y = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	z = Fn59015(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto b
}
func Fn56865(m *base.Module, l0 int32, l1 int32) int32 {
	var r u
	a := m.M
	var s, d, t, w, k, l, x, n, y, z, A, C, D, E, F, o i
	var c, q, e, g, G, K, L, N i
	var f, O j
	_, _ = F, N
	s = m.G0
	d = s - 16
	m.G0 = d
	t = m.G1
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+504)), 0, 1))))
	if w != 0 {
		goto a
	}
	k = m.G1
	l = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k+504)), 0, 1))) = b(l)
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+512)), 0, 1))))
	if x&l != 0 {
		goto a
	}
	n = m.G1
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(n+512)), 0, 1))) = b(y)
	z = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(n+508)), 0, 4))) = z
a:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	C = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+508)), 0, 4)))
	E = *I(p.Add(a, u(l0)))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	F = base.AtomicFence(m)
	o = D & (A + -1)
	c = E + o*136
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if q < 1 {
		goto b
	}
	O = j(v(f) >> 32)
	e = q
c:
	r++
	if r&16383 == 0 {
		base.SpinRelax()
	}
	g = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(e), base.Ui32(e+-1)))
	if g == e {
		goto d
	}
	if 0 < g {
		e = g
		goto c
	}
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = f
	Fn58609(m, c, 0, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
f:
	m.G0 = d + 16
	return o
d:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 50, 2))) = h(O)
	*I(p.Add(a, v(u(c))+40)) = base.I32_wrap_i64(f)
	K = m.G1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+376)), 0, 4)))
	N = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), base.Ui32(L)))
	goto f
e:
	return 0
}
func Fn57265(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, c, z, d, o, A, B, C, D, h, q, b, r, k, s, l i
	var n, E, e, t, f, g, F, G i
	var w, H, K, L, N, O, x, P j
	_ = C
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1660, 4)))
	if z == 0 {
		goto d
	}
	d = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18514408, 4)))
	if o == d {
		g = d
		goto a
	}
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if A&-2 != 2 {
		g = d
		goto a
	}
	B = base.AtomicLoad32_8u(m, l0, i(2745))
	if B != 1 {
		g = d
		goto a
	}
	C = Fn57140(m, l0, c+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0+1648)), 4, 4)))
	q = l0 + 1656
	if h == q {
		t = h
		goto c
	}
	b = h
e:
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	if v(w) < v(H) {
		goto f
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	if v(w) < v(K) {
		t = b
		goto c
	}
f:
	r = *I(p.Add(a, v(u(b))+4))
	if r == 0 {
		goto g
	}
	k = r
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if s != 0 {
		k = s
		goto h
	}
	e = k
i:
	if e != q {
		b = e
		goto e
	}
	f = e
j:
	if f == l0+1656 {
		goto k
	}
	L = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(576), 8)))))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 8)))
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 8)))
	x = L + O*10
	P = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	g = base.B2i32(v(N) <= v(x)) & base.B2i32(v(x) < v(P))
a:
	m.G0 = c + 16
	return g
k:
	Fn58989(m, 1470410, 507661, 1167)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1464681, 507661, 1156)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
c:
	f = t
	goto j
g:
	l = b
l:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != E {
		l = n
		goto l
	}
	e = n
	goto i
}
func Fn57320(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, j, c, l, n, d, o, q, e, r, s, t, u i
	var v i
	Fn57319(m, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18514444, 4)))
	if b == g {
		goto b
	}
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if h&-2 != 2 {
		goto b
	}
	j = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18514456, 4)))
	if c == j {
		goto c
	}
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if l&-2 != 2 {
		goto c
	}
	n = 0
	d = *I(p.Add(a, k[20]))
	if d == n {
		goto d
	}
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if o&-2 != 2 {
		goto d
	}
	q = 0
	e = *I(p.Add(a, k[21]))
	if e == q {
		goto e
	}
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if r&-2 != 2 {
		goto e
	}
	return
a:
	return
e:
	Fn58989(m, 1469181, 513418, 911)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1469213, 513418, 910)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1469303, 513418, 909)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 1469335, 513418, 908)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57507(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var e, f, g, c, d, n, b, h, k, o, q, r, s, t i
	var w, x, y, l j
	_ = n
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if e == 0 {
		goto b
	}
	f = l0 + 88
	g = f
	c = e
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	n = base.B2i32(u(d) < u(l1))
	if u(d) < u(l1) {
		goto d
	}
	b = c
e:
	if u(d) < u(l1) {
		goto f
	}
	h = 0
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 4)))
	if k != 0 {
		g = b
		c = k
		goto c
	}
	if b == f {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if u(l1) < u(o) {
		goto b
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	if w != l3 {
		goto h
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	if x != l4 {
		goto i
	}
	y = *J(p.Add(a, v(u(b))+32))
	l = y + l2
	*J(p.Add(a, v(u(b))+32)) = l
	if !(10001 <= l) {
		return
	}
	Fn58989(m, 912484, 504477, 239)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 281183, 504477, 236)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 281237, 504477, 235)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 1470680, 504477, 233)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b = g
	goto e
f:
	h = 4
	goto g
a:
	return
}
func Fn57626(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, e, h, b, j, d, k, l, n, o, q, r, s, t i
	var w, x, y, z, A, B, C i
	_, _, _, _, _, _ = k, n, q, x, z, B
	f = m.G0
	c = f - 160
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	e = *I(p.Add(a, v(u(l0))+44))
	h = base.I32_div_s(g-e, i(112))
	if u(l1) < u(h) {
		goto c
	}
	b = Fn52838(m, c, 1, 13621)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4))) = 487
	*I(p.Add(a, v(u(b))+152)) = 515009
	*I(p.Add(a, u(b))) = 11200404
	d = b + 4
	k = Fn9639(m, d, 1542160, 3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn8123(m, d, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn9639(m, d, 1538055, 8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+48))
	t = *I(p.Add(a, v(u(l0))+44))
	w = base.I32_div_s(s-t, i(112))
	x = Fn8123(m, d, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	B = Fn59017(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 160
	return e + l1*112
b:
	return 0
a:
	m.ExcPending = 0
	m.G0 = c
	z = Fn59017(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, h, c, k, s, t, l, w, d, n, o, x, q, r, y i
	var e, z, A, C, D i
	var E, F, G, K j
	f = l0 + 24
	if !(u(f) <= u(l1)) {
		return 0
	}
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))))
	h = 8
	c = (g<<(uint(h)%32) | i(u(g)>>(uint(h)%32))) & 65535
	if u(c) < 120 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(k) <= u(c) {
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))))
	l = s<<8 | t
	if u(k) <= u(l) {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	if l3 == 0 {
		goto a
	}
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 2))))
	if w != 0 {
		goto a
	}
	d = l2 + c
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = E
	n = 16
	o = l0 + 20
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 4))) = x
	q = 8
	r = l0 + 12
	F = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+q)), 0, 8))) = F
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	e = y + l
	G = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = G
	K = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+q)), 0, 8))) = K
	z = *I(p.Add(a, u(o)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+n)), 0, 4))) = z
b:
	return f
a:
	A = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18416396, 4)))
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 152, 1))) = b(D)
	return A
}
func Fn58106(m *base.Module, l0 int32, l1 int32) {
	var k u
	a := m.M
	var l, c, n, o, b, q, g, d, f, r, s, t, w, x i
	var e, y j
	_, _, _ = o, q, x
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	if n != 0 {
		goto b
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	o = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18406892, 4)))
	q = base.AtomicFence(m)
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if g < 1 {
		goto c
	}
	y = j(v(e) >> 32)
	d = g
d:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	f = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(d), base.Ui32(d+-1)))
	if f == d {
		goto e
	}
	if 0 < f {
		d = f
		goto d
	}
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = e
	Fn58609(m, b, 0, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
f:
	*I(p.Add(a, v(u(l0))+244)) = 1
	m.G0 = c + 16
	return
e:
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 50, 2))) = h(y)
	*I(p.Add(a, v(u(b))+40)) = base.I32_wrap_i64(e)
	t = m.G1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+376)), 0, 4)))
	x = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, b, i(20), 4))), base.Ui32(w)))
	goto f
b:
	Fn58989(m, 1085942, 511683, 2680)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn58205(m *base.Module, l0 int32) {
	a := m.M
	var w, e, x, y, z, c, k, g, l, n, A, C, D, o, q, E i
	var F, G, d, r, K, L, N, s, O, P, t, Q, R, S, T i
	var f, V j
	_, _, _ = A, E, R
	w = m.G0
	e = w - 16
	m.G0 = e
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 104, 4)))
	if y == 3 {
		goto c
	}
	Fn58989(m, 826495, 517356, 442)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = e + 16
	return
a:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = *I(p.Add(a, u(l0)))
	k = 1
	g = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 544, 8))) = f
	l = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1128, 1))) = b(k)
	*I(p.Add(a, v(u(c))+1084)) = g
	*J(p.Add(a, v(u(c))+1076)) = f
	n = c + 564
	*I(p.Add(a, v(u(c))+548)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = g
	*I(p.Add(a, u(l))) = n
	A = 556
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	D = C + k
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(D))
	*J(p.Add(a, u(c))) = f
	o = c + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = f
	*I(p.Add(a, v(u(c))+540)) = g
	*J(p.Add(a, v(u(c))+532)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = g
	q = c + 20
	*I(p.Add(a, v(u(c))+4)) = q
	*I(p.Add(a, u(o))) = q
	E = 12
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	G = F + k
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(G))
	*J(p.Add(a, v(u(c))+1104)) = 12231
	*J(p.Add(a, v(u(c))+1096)) = f
	*H(p.Add(a, v(u(c))+1088)) = h(g)
	*B(p.Add(a, v(u(c))+1090)) = b(g)
	*I(p.Add(a, v(u(c))+1112)) = c
	Fn57559(m, c)
	a = m.M
	d = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1100, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(r<<2)), 14862258, 1))))
	if K != 1 {
		goto f
	}
	*I(p.Add(a, v(u(d))+1100)) = 2
f:
	if r != 2 {
		t = d
		goto g
	}
	L = i(*B(p.Add(a, v(u(d))+1090)))
	if L != 1 {
		goto b
	}
	N = *I(p.Add(a, v(u(d))+1092))
	Fn57557(m, 18416520, N)
	a = m.M
	s = 0
	*I(p.Add(a, v(u(d))+1092)) = s
	*B(p.Add(a, v(u(d))+1090)) = b(s)
	O = *I(p.Add(a, v(u(d))+1100))
	if O != 2 {
		goto b
	}
	*I(p.Add(a, v(u(d))+1100)) = 0
b:
	*I(p.Add(a, v(u(d))+1100)) = 2
	P = *I(p.Add(a, u(l0)))
	t = P
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 446
	*I(p.Add(a, v(u(e))+8)) = 517356
	Q = *I(p.Add(a, v(u(l0))+4))
	V = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(e))) = V
	R = Fn54335(m, Q, 1, t, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
e:
	return
}
func Fn58307(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, d, o, b, h, q, r, j, s, t, k, w, x, y, e i
	var c, l, z, A, n i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 2))))
	if g == 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	b = 0
c:
	h = o + b*20
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 13, 1))))
	if q&64 == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	j = i(u(r)>>10) & 1023
	if j == 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(d))+20))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 68, 4)))
	k = t + b*40
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 2))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+14)), 0, 1))))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	e = y
	c = 1
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 2))))
	if (z^(w|x<<16))&1023 == 0 {
		goto f
	}
	A = i(*B(p.Add(a, v(u(l))+5)))
	if A&64 != 0 {
		goto a
	}
	if j != c {
		e = e + 12
		c = c + 1
		goto e
	}
a:
	*I(p.Add(a, v(u(l0))+24)) = 0
d:
	n = b + 1
	if u(n) < u(g) {
		b = n
		goto c
	}
b:
	return 0
f:
	*I(p.Add(a, v(u(l0))+24)) = c
	return h
}
func Fn58507(m *base.Module) int32 {
	a := m.M
	var n, o, b, d, q, c, r, s, e, t, f, w, g, x, y, z i
	var A, h, B, C, k, D, E, l i
	var F j
	_, _, _ = z, B, D
	n = 0
	o = m.G0
	b = o - 336
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 2412, 4)))
	if q != 0 {
		l = n
		goto d
	}
	c = Fn55504(m, b+316, 4, -16, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if s != 0 {
		k = 1
		goto e
	}
	e = Fn57200(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if e == 10 {
		goto f
	}
	f = Fn52838(m, b+164, 1, 13068)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150416
	h = f
g:
	B = Fn59015(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = base.B2i32(e != 10)
e:
	D = Fn55506(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = k
d:
	m.G0 = b + 336
	return l
a:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150376
	h = g
	goto g
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn55506(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
f:
	g = Fn52838(m, b+12, 3, 13070)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn58541(m *base.Module) {
	a := m.M
	var q, c, f, d, b, g, r, h, j, s, t, w, x, y, e, z i
	var A, B, l, C, n, o, D, E i
	_ = q
	q = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18516408, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18516412, 4)))
	if c == f {
		n = c
		goto b
	}
	d = c
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = Fn9055(m, 44)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	h = 0
	j = Fn54956(m, g, b, h, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn54960(m, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn54959(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn9058(m, w)
	a = m.M
	if 50799999 < u(b+50800016) {
		e = b
		goto e
	}
	y = base.I32_rem_u_s(-17-b, i(127))
	e = y + 1
e:
	z = Fn58704(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto f
	}
	Fn58703(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	l = d + 4
	if l != f {
		d = l
		goto c
	}
	C = *I(p.Add(a, k[22]))
	n = C
b:
	*I(p.Add(a, k[23])) = n
	return
d:
	o = Fn9036(m, 4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9706628
	Fn9040(m, o, 9706744, 3542)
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
}
func Fn58578(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, D, E, d, n, e, o, F, G, q, f, r, g, s, H, J i
	var t, b, K, h, w, L, x, j, y, c, N, k, z, O, A, l i
	var B i
	C = m.G0
	Fn53150(m, l0+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if n == d {
		goto e
	}
	e = n
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if o == 0 {
		goto g
	}
	F = Fn58573(m, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn9058(m, F)
	a = m.M
g:
	q = *I(p.Add(a, v(u(e))+4))
	if q != d {
		e = q
		goto f
	}
e:
	f = *I(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if r == f {
		goto h
	}
	g = r
i:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if s == 0 {
		goto j
	}
	H = Fn58573(m, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn9058(m, H)
	a = m.M
j:
	t = *I(p.Add(a, v(u(g))+4))
	if t != f {
		g = t
		goto i
	}
h:
	b = *I(p.Add(a, v(u(l0))+12))
	if b == 0 {
		goto k
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if K == 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+8)) = 0
	h = *I(p.Add(a, v(u(b))+4))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	L = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = w
	if h == b {
		goto b
	}
	j = h
l:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	Fn9058(m, j)
	a = m.M
	if y != b {
		j = y
		goto l
	}
b:
	Fn9058(m, b)
	a = m.M
k:
	c = *I(p.Add(a, v(u(l0))+8))
	if c == 0 {
		goto m
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if N == 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+8)) = 0
	k = *I(p.Add(a, v(u(c))+4))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	O = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = z
	if k == c {
		goto c
	}
	l = k
n:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Fn9058(m, l)
	a = m.M
	if B != c {
		l = B
		goto n
	}
c:
	Fn9058(m, c)
	a = m.M
m:
	return l0
d:
	m.ExcPending = 0
	m.G0 = C
	Fn8954(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn58883(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, h, l, n, o, q, r, d, c, s, t, w, x i
	var y, z i
	var A j
	_ = y
	e = m.G0
	b = e - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 599
	*I(p.Add(a, v(u(b))+8)) = 338297
	A = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = A
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Fn52839(m, f+440, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, k[24]))
	Fn58884(m, h+612, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if n == 0 {
		goto b
	}
	o = *I(p.Add(a, k[24]))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 64, 4)))
	Fn57913(m, q, l0+72, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4))) = d
	c = *I(p.Add(a, k[24]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(440), 4))), u(d))
	s = base.AtomicLoad32_8u(m, c, i(468))
	if s != 1 {
		goto c
	}
	t = 0
	base.AtomicStore32_8(m, c, i(468), t)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 444, 4)))
	Fn57688(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *I(p.Add(a, k[14]))
	*I(p.Add(a, k[14])) = z + 1
c:
	m.G0 = b + 16
	return
a:
	return
}
func Fn58980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c, l, n, o, e, d, q, r, s, t, w, x, f, y, z i
	var g, h, A j
	_, _ = r, y
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = *I(p.Add(a, u(l1)))
	Fn58693(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	Fn58802(m, c+60, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l1))+8)) = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if o != 2 {
		goto c
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 236, 4))) = e
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 4))) = d
	if d == e {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 236, 4))) = b
d:
	*I(p.Add(a, v(u(c))+72)) = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	if q != 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+76)) = b
e:
	r = 80
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(80), 4)))))
	t = s + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(80), 4))), u(t))
	w = 0
	x = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427041, 1))))
	if x&2 == w {
		goto a
	}
	f = 0
	y = 18443320
	g = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, f, i(18443320), 8)))))
	h = g + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, f, i(18443320), 8))), v(h))
	A = *J(p.Add(a, base.MemoryEA(m, 0, 18443328, 8)))
	if g < A {
		goto a
	}
	*J(p.Add(a, k[25])) = h
	return
b:
	return
a:
	return
c:
	Fn58976(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn59221(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, g, c, d, h, k, f, l, n, b, o i
	var q, r j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if e != -1 {
		*I(p.Add(a, v(u(l0))+52)) = -1
		return e
	}
	g = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if h <= d {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+d<<1)), 0, 2))))
	if 55295 < u(f) {
		goto d
	}
	*I(p.Add(a, v(u(c))+40)) = d + 1
	b = f
e:
	if 132 < b {
		goto f
	}
	switch b + -10 {
	case 0:
		goto g
	case 1, 2:
		goto a
	case 3:
		goto b
	default:
	}
	if b != -1 {
		goto a
	}
h:
	return b
d:
	l = Fn60581(m, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = l
		goto e
	}
	return 0
c:
	*I(p.Add(a, v(u(l0))+48)) = b
	goto h
b:
	*J(p.Add(a, v(u(l0))+40)) = 0
	r = *J(p.Add(a, v(u(l0))+32))
	*J(p.Add(a, v(u(l0))+32)) = r + 1
	goto c
g:
	o = *I(p.Add(a, v(u(l0))+48))
	if o == 13 {
		goto c
	}
	goto b
a:
	q = *J(p.Add(a, v(u(l0))+40))
	*J(p.Add(a, v(u(l0))+40)) = q + 1
	goto c
f:
	if b == 133 {
		goto b
	}
	if b == 8232 {
		goto b
	}
	goto a
	goto a
}
func Fn59379(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, c, j, k, t, e, l, n, w, o, d, g, x, q, y, z i
	var A, C, D, h, E, r, f, F, G, H i
	_ = F
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 0 < s {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	j = 64
	k = Fn9470(m, c, j)
	a = m.M
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if t == j {
		goto c
	}
	e = 0
d:
	l = 61
	n = Fn9470(m, c, l)
	a = m.M
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if w == l {
		goto e
	}
	o = 0
f:
	if e == 0 {
		goto b
	}
	if u(o) <= u(e) {
		goto b
	}
	d = e - c
	g = d + 1
	if g == 0 {
		r = c
		f = 11206224
		goto g
	}
	x = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if q == x {
		goto h
	}
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	z = m.T0[q].(func(*base.Module, i, i) i)(m, y, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto i
	}
	h = z
j:
	if h == 0 {
		goto k
	}
	E = *I(p.Add(a, v(u(l0))+32))
	r = E
	f = h
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4))) = f
	F = Fn9466(m, f, r, d)
	a = m.M
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f+d)), 0, 1))) = b(G)
	H = *I(p.Add(a, v(u(l0))+28))
	if H <= d {
		goto a
	}
	*I(p.Add(a, v(u(l0))+28)) = d
	return
k:
	*I(p.Add(a, u(l1))) = 7
	return
a:
	return
c:
	e = k
	goto d
e:
	o = n
	goto f
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4))) = c
	goto a
h:
	C = Fn9055(m, g)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		h = C
		goto j
	}
i:
	return
}
func Fn59929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, h, b, y, j, c, k, l, z, d, e, n, o, A, q, f i
	var r, s, t, B, w, g i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	h = i(*H(p.Add(a, v(u(l0))+12)))
	if h&2 != 0 {
		b = l0 + 14
	} else {
		b = x
	}
	y = *I(p.Add(a, v(u(l0))+16))
	j = base.I32_extend16_s(h)
	if j < 0 {
		c = y
	} else {
		c = j >> 5
	}
	k = l2 + 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l+l1<<3)), 0, 4)))
	d = l1
	e = l3
	n = z
	for {
		o = n + k
		if u(c) <= u(o) {
			q = 65535
		} else {
			A = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+o<<1)), 0, 2))))
			q = A
		}
		f = l + 8 + d<<3
		r = d
		for {
			s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			t = s + k
			if u(c) <= u(t) {
				w = 65535
			} else {
				B = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+t<<1)), 0, 2))))
				w = B
			}
			g = r + 1
			if q&65535 == w&65535 {
				f = f + 8
				r = g
				continue
			}
			break
			break
		}
		if 1 < e {
			d = g
			e = e + -1
			n = s
			continue
		}
		break
		break
	}
	return g
}
func Fn60010(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, l, b, j, n, k, s, o, t, d, e, f, q, r, g i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if l1 < c {
		goto c
	}
	l = c
d:
	if l1 < h {
		goto e
	}
	b = l
f:
	if c <= b {
		goto g
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = j + b<<1
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	if b <= h {
		d = b
		e = k
		goto b
	}
	if k&-1024&65535 != 56320 {
		d = b
		e = k
		goto b
	}
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+-2)), 0, 2))))
	o = b - base.B2i32(s&64512 == 55296)
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(j+o<<1)), 0, 2))))
	d = o
	e = t
b:
	*I(p.Add(a, v(u(l0))+8)) = d
	f = e & 65535
	if e&64512 != 55296 {
		g = f
		goto a
	}
	q = d + 1
	if q == c {
		g = f
		goto a
	}
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(j+q<<1)), 0, 2))))
	if r&64512 != 56320 {
		g = f
		goto a
	}
	return f<<10 + r + -56613888
a:
	return g
g:
	*I(p.Add(a, v(u(l0))+8)) = b
	g = 65535
	goto a
c:
	l = l1
	goto d
e:
	b = h
	goto f
}
func Fn60033(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, j, l, b, n, c, o, q, r, s, t, d, w, e i
	var x i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if 0 < f {
		goto b
	}
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18526220), 4)))))
	if g == 2 {
		goto c
	}
	h = Fn60174(m, 18526220)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	l = 0
	b = Fn60051(m, 24460, 24461, l, 4, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18526216, 4))) = b
	c = *I(p.Add(a, u(l0)))
	if 0 < c {
		d = c
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 24819
	Fn60173(m, 18526348)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = 0
	*I(p.Add(a, k[26])) = 24818
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(18526372), 4)))))
	Fn8040(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	d = t
d:
	*I(p.Add(a, base.MemoryEA(m, 0, 18526224, 4))) = d
	Fn60175(m, 18526220)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18526216, 4)))
	return x
c:
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18526224, 4)))
	if e < 1 {
		goto b
	}
	*I(p.Add(a, u(l0))) = e
	goto b
a:
	return 0
}
func Fn60648(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, l, e, b, h, c, j, d, n, k, o, f i
	g = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if g < l {
		f = g
		goto a
	}
	if -1 < l1 {
		goto b
	}
	*I(p.Add(a, u(l2))) = 1
	return 0
a:
	return f
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 <= e {
		f = 1
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b < 1 {
		goto c
	}
	if !(l1 <= b) {
		*I(p.Add(a, u(l2))) = 15
		return 0
	}
c:
	if !(e < 1073741824) {
		*I(p.Add(a, u(l2))) = 1
		return 0
	}
	h = e << 1
	if l1 < h {
		goto d
	}
	c = l1
e:
	if c < b {
		goto f
	}
	j = b
g:
	if 0 < b {
		goto h
	}
	d = c
i:
	if !(d < 536870912) {
		*I(p.Add(a, u(l2))) = 1
		return 0
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = Fn59309(m, n, d<<2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto j
	}
	if k != 0 {
		goto k
	}
	*I(p.Add(a, u(l2))) = 7
	return 0
d:
	c = h
	goto e
f:
	j = c
	goto g
h:
	d = j
	goto i
k:
	*I(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, v(u(l0))+16)) = k
	f = 1
	goto a
j:
	return 0
}
func Fn60656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, l, e, b, h, c, j, d, n, k, o, f i
	g = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if g < l {
		f = g
		goto a
	}
	if -1 < l1 {
		goto b
	}
	*I(p.Add(a, u(l2))) = 1
	return 0
a:
	return f
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 <= e {
		f = 1
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b < 1 {
		goto c
	}
	if !(l1 <= b) {
		*I(p.Add(a, u(l2))) = 15
		return 0
	}
c:
	if !(e < 1073741824) {
		*I(p.Add(a, u(l2))) = 1
		return 0
	}
	h = e << 1
	if l1 < h {
		goto d
	}
	c = l1
e:
	if c < b {
		goto f
	}
	j = b
g:
	if 0 < b {
		goto h
	}
	d = c
i:
	if !(d < 268435456) {
		*I(p.Add(a, u(l2))) = 1
		return 0
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = Fn59309(m, n, d<<3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto j
	}
	if k != 0 {
		goto k
	}
	*I(p.Add(a, u(l2))) = 7
	return 0
d:
	c = h
	goto e
f:
	j = c
	goto g
h:
	d = j
	goto i
k:
	*I(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, v(u(l0))+16)) = k
	f = 1
	goto a
j:
	return 0
}
func Fn61010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, h, j, k, e, l, n, f, o, q, r, s, t, w, x i
	var y, z, A, C, d i
	_ = o
	g = m.G0
	c = g - 576
	m.G0 = c
	if l2&512 != 0 {
		goto e
	}
	h = Fn61011(m, l0, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h < 0 {
		goto c
	}
e:
	if l2&256 == 0 {
		goto f
	}
	k = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(k)
	e = 1
	Fn65717(m, c|e, 6, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9478(m, c)
	a = m.M
	f = c + n
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 886612, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = q
	r = i(*B(p.Add(a, base.MemoryEA(m, 0, 886616, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 1))) = b(r)
	s = Fn52070(m, c+32, l0, 9359917, c, 2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn52219(m, l0, s, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	d = e
d:
	m.G0 = c + 576
	return d
c:
	d = 1
	goto d
a:
	return 0
b:
	A = Fn52219(m, l1, l0, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = base.B2i32(A != 0)
	goto d
f:
	y = Fn52175(m, l0, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn61064(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, d, f, q, r, s, e, g, h, t, w i
	var x, y, c i
	_ = n
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 580, 4)))
	if l != 0 {
		goto c
	}
	n = Fn61078(m, l0, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	d = -1
	if l1 == -1 {
		c = d
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 4)))
	if f < 0 {
		goto d
	}
	q = Fn61065(m, l0, f, 1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto e
	}
	s = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 456, 4)))
	g = Fn9478(m, e)
	a = m.M
	if 64 < u(g) {
		goto f
	}
	h = e
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = h
	Fn52178(m, 126, 64, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(w+496)), 0, 4))) = 126
	c = d
b:
	m.G0 = b + 16
	return c
a:
	return 0
d:
	y = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(y+496)), 0, 4))) = 124
	c = d
	goto b
e:
	x = *I(p.Add(a, v(u(l0))+300))
	*I(p.Add(a, v(u(l0))+300)) = x | 2
	c = 0
	goto b
f:
	h = e + g + -64
	goto g
}
func Fn61122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var U, V, W, t, aI, k, X, Y, Z, aa, ab, g, w, ac, aJ, l i
	var aK, ad, aL, x, aM, n, ae, af, ag, ah, aN, ai, aj, y, ak, al i
	var am, an, z, aO, o, q, aP, h, aQ, aR, aS, aT, aU, ao, ap, A i
	var C, aq, ar, D, as, at, E, r, s, aV, aW, aX, au, av, F, c i
	var G, d, aw, J, ax, K, ay, L, az, N, aA, aB, O, aC, aD, P i
	var aE, Q, aF, aG, R, e, f, S, aH i
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if U == 0 {
		goto c
	}
	V = *I(p.Add(a, u(l1)))
	W = U + -1
	g = W
	w = V
	ac = V & (i(1) << (uint(W) % 32))
d:
	*I(p.Add(a, v(u(l1))+4)) = g
	if ac == 0 {
		goto e
	}
	aJ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(aJ)
	return
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(t) < u(aI) {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
	aa = 0
g:
	*I(p.Add(a, u(l1))) = aa
	ab = *I(p.Add(a, u(l1)))
	g = 31
	w = ab
	ac = ab & -2147483648
	goto d
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, v(u(l1))+8)) = t + 4
	X = 24
	Y = 65280
	Z = 8
	aa = k<<(uint(X)%32) | k&Y<<(uint(Z)%32) | (i(u(k)>>(uint(Z)%32))&Y | i(u(k)>>(uint(X)%32)))
	goto g
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if u(g) < u(l) {
		goto h
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l<<2)), 11538256, 4)))
	ad = g - l
	y = aK & i(u(w)>>(uint(ad)%32))
	ak = ad
i:
	*I(p.Add(a, v(u(l1))+4)) = ak
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(y)
	al = l2 + 1
	am = -1
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	aO = *I(p.Add(a, v(u(l1))+4))
	o = al
	q = aO
j:
	if u(q) < u(z) {
		goto k
	}
	aP = *I(p.Add(a, u(l1)))
	A = q
	C = aP
l:
	aq = *I(p.Add(a, u(an)))
	ar = A - z
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(aq+i(u(C)>>(uint(ar)%32))&i(j(am<<(uint(z)%32))^j(am))<<1)), 0, 2))))
	as = base.I32_extend16_s(D)
	if -1 < as {
		goto m
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(as)
	S = A - i(u(D)>>8)&31
n:
	aH = o + 1
	if aH != al+y {
		o = aH
		q = S
		goto j
	}
	*I(p.Add(a, v(u(l1))+4)) = S
o:
	return
h:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(g<<2)), 11538256, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(x) < u(aM) {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
	ah = 0
q:
	*I(p.Add(a, u(l1))) = ah
	aN = *I(p.Add(a, u(l1)))
	ai = l - g
	aj = 32 - ai
	y = i(j(i(u(aN)>>(uint(aj)%32))) | j(aL&w<<(uint(ai)%32)))
	ak = aj
	goto i
p:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, v(u(l1))+8)) = x + 4
	ae = 24
	af = 65280
	ag = 8
	ah = n<<(uint(ae)%32) | n&af<<(uint(ag)%32) | (i(u(n)>>(uint(ag)%32))&af | i(u(n)>>(uint(ae)%32)))
	goto q
k:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if !(u(h) <= u(aQ+1)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
		goto o
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))))
	aT = i(*B(p.Add(a, v(u(h))+1)))
	*I(p.Add(a, v(u(l1))+8)) = h + 3
	aU = *I(p.Add(a, u(l1)))
	ao = 24
	ap = aS | aU<<(uint(ao)%32) | aT<<8 | aR<<16
	*I(p.Add(a, u(l1))) = ap
	A = q + ao
	C = ap
	goto l
m:
	at = aq + D<<1
	E = C
	r = ar
r:
	if u(r) <= 7 {
		goto s
	}
	F = E
	c = r
t:
	G = c + -8
	d = i(u(F) >> (uint(G) % 32))
	aw = at + i(u(d)>>6)&2
	J = i(*T(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 2))))
	if -1 < J {
		goto u
	}
	e = J
	f = c + -1
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(e)
	S = f
	goto n
b:
	e = R
	f = G
	goto a
s:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 1, 1))))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 2, 1))))
	*I(p.Add(a, v(u(l1))+8)) = s + 3
	au = 24
	av = aW<<8 | (aX | E<<(uint(au)%32)) | aV<<16
	*I(p.Add(a, u(l1))) = av
	F = av
	c = r | au
	goto t
u:
	ax = aw + J<<1 + i(u(d)>>5)&2
	K = i(*T(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 2))))
	if !(-1 < K) {
		e = K
		f = c + -2
		goto a
	}
	ay = ax + K<<1 + i(u(d)>>4)&2
	L = i(*T(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 2))))
	if !(-1 < L) {
		e = L
		f = c + -3
		goto a
	}
	az = ay + L<<1 + i(u(d)>>3)&2
	N = i(*T(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 2))))
	if !(-1 < N) {
		e = N
		f = c + -4
		goto a
	}
	aA = 2
	aB = az + N<<1 + i(u(d)>>(uint(aA)%32))&aA
	O = i(*T(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 2))))
	if !(-1 < O) {
		e = O
		f = c + -5
		goto a
	}
	aC = 1
	aD = aB + O<<(uint(aC)%32) + i(u(d)>>(uint(aC)%32))&2
	P = i(*T(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 2))))
	if !(-1 < P) {
		e = P
		f = c + -6
		goto a
	}
	aE = aD + P<<1 + d&2
	Q = i(*T(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 2))))
	if !(-1 < Q) {
		e = Q
		f = c + -7
		goto a
	}
	aF = 1
	aG = aE + Q<<(uint(aF)%32) + d<<(uint(aF)%32)&2
	R = i(*T(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 2))))
	if R < 0 {
		goto b
	}
	at = aG + R<<1
	E = F
	r = G
	goto r
	goto b
}
func Fn61123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, W, X, w, aJ, l, Y, Z, aa, ab, ac, g, x, ad, aK, n i
	var aL, ae, aM, y, aN, o, af, ag, ah, ai, aO, aj, ak, z, al, am i
	var an, ao, A, aP, q, r, aQ, k, aR, aS, aT, aU, aV, ap, aq, C i
	var D, ar, as, E, at, au, F, s, t, aW, aX, aY, av, aw, G, c i
	var J, d, ax, K, ay, L, az, N, aA, O, aB, aC, P, aD, aE, Q i
	var aF, R, aG, aH, S, e, f, U, aI i
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if V == 0 {
		goto c
	}
	W = *I(p.Add(a, u(l1)))
	X = V + -1
	g = X
	x = W
	ad = W & (i(1) << (uint(X) % 32))
d:
	*I(p.Add(a, v(u(l1))+4)) = g
	if ad == 0 {
		goto e
	}
	aK = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(aK)
	return
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(w) < u(aJ) {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
	ab = 0
g:
	*I(p.Add(a, u(l1))) = ab
	ac = *I(p.Add(a, u(l1)))
	g = 31
	x = ac
	ad = ac & -2147483648
	goto d
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, v(u(l1))+8)) = w + 4
	Y = 24
	Z = 65280
	aa = 8
	ab = l<<(uint(Y)%32) | l&Z<<(uint(aa)%32) | (i(u(l)>>(uint(aa)%32))&Z | i(u(l)>>(uint(Y)%32)))
	goto g
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if u(g) < u(n) {
		goto h
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2)), 11538256, 4)))
	ae = g - n
	z = aL & i(u(x)>>(uint(ae)%32))
	al = ae
i:
	*I(p.Add(a, v(u(l1))+4)) = al
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(z)
	am = l2 + 2
	an = -1
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	aP = *I(p.Add(a, v(u(l1))+4))
	q = am
	r = aP
j:
	if u(r) < u(A) {
		goto k
	}
	aQ = *I(p.Add(a, u(l1)))
	C = r
	D = aQ
l:
	ar = *I(p.Add(a, u(ao)))
	as = C - A
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(D)>>(uint(as)%32))&i(j(an<<(uint(A)%32))^j(an))<<1)), 0, 2))))
	at = base.I32_extend16_s(E)
	if -1 < at {
		goto m
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(at)
	U = C - i(u(E)>>8)&31
n:
	aI = q + 1
	if aI != am+z {
		q = aI
		r = U
		goto j
	}
	*I(p.Add(a, v(u(l1))+4)) = U
o:
	return
h:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(g<<2)), 11538256, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(y) < u(aN) {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
	ai = 0
q:
	*I(p.Add(a, u(l1))) = ai
	aO = *I(p.Add(a, u(l1)))
	aj = n - g
	ak = 32 - aj
	z = i(j(i(u(aO)>>(uint(ak)%32))) | j(aM&x<<(uint(aj)%32)))
	al = ak
	goto i
p:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, v(u(l1))+8)) = y + 4
	af = 24
	ag = 65280
	ah = 8
	ai = o<<(uint(af)%32) | o&ag<<(uint(ah)%32) | (i(u(o)>>(uint(ah)%32))&ag | i(u(o)>>(uint(af)%32)))
	goto q
k:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if !(u(k) <= u(aR+1)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
		goto o
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))))
	aU = i(*B(p.Add(a, v(u(k))+1)))
	*I(p.Add(a, v(u(l1))+8)) = k + 3
	aV = *I(p.Add(a, u(l1)))
	ap = 24
	aq = aT | aV<<(uint(ap)%32) | aU<<8 | aS<<16
	*I(p.Add(a, u(l1))) = aq
	C = r + ap
	D = aq
	goto l
m:
	au = ar + E<<1
	F = D
	s = as
r:
	if u(s) <= 7 {
		goto s
	}
	G = F
	c = s
t:
	J = c + -8
	d = i(u(G) >> (uint(J) % 32))
	ax = au + i(u(d)>>6)&2
	K = i(*T(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 2))))
	if -1 < K {
		goto u
	}
	e = K
	f = c + -1
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(e)
	U = f
	goto n
b:
	e = S
	f = J
	goto a
s:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 1, 1))))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 2, 1))))
	*I(p.Add(a, v(u(l1))+8)) = t + 3
	av = 24
	aw = aX<<8 | (aY | F<<(uint(av)%32)) | aW<<16
	*I(p.Add(a, u(l1))) = aw
	G = aw
	c = s | av
	goto t
u:
	ay = ax + K<<1 + i(u(d)>>5)&2
	L = i(*T(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 2))))
	if !(-1 < L) {
		e = L
		f = c + -2
		goto a
	}
	az = ay + L<<1 + i(u(d)>>4)&2
	N = i(*T(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 2))))
	if !(-1 < N) {
		e = N
		f = c + -3
		goto a
	}
	aA = az + N<<1 + i(u(d)>>3)&2
	O = i(*T(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 2))))
	if !(-1 < O) {
		e = O
		f = c + -4
		goto a
	}
	aB = 2
	aC = aA + O<<1 + i(u(d)>>(uint(aB)%32))&aB
	P = i(*T(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 2))))
	if !(-1 < P) {
		e = P
		f = c + -5
		goto a
	}
	aD = 1
	aE = aC + P<<(uint(aD)%32) + i(u(d)>>(uint(aD)%32))&2
	Q = i(*T(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 2))))
	if !(-1 < Q) {
		e = Q
		f = c + -6
		goto a
	}
	aF = aE + Q<<1 + d&2
	R = i(*T(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 2))))
	if !(-1 < R) {
		e = R
		f = c + -7
		goto a
	}
	aG = 1
	aH = aF + R<<(uint(aG)%32) + d<<(uint(aG)%32)&2
	S = i(*T(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 2))))
	if S < 0 {
		goto b
	}
	au = aH + S<<1
	F = G
	s = J
	goto r
	goto b
}
func Fn61128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, e, f, g, h, d, b, s, j, t, w, k, x, y, z, A i
	var l, n, o, q, B, C, r i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = c
	*I(p.Add(a, v(u(l1))+8)) = l3
	*J(p.Add(a, u(l1))) = 0
	e = l3 + l4
	*I(p.Add(a, v(u(l1))+12)) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 288, 4)))
	if g == c {
		l = l3
		n = e
		o = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 424, 4)))
	d = l2
	b = h
b:
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+2)), 0, 2))))
	j = d + s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	m.T0[t].(func(*base.Module, i, i, i, i))(m, b, l1, d, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	k = b + 32
	if u(k) < u(h+g<<5) {
		d = j
		b = k
		goto b
	}
	x = *I(p.Add(a, v(u(l1))+24))
	if x != 0 {
		goto d
	}
	y = *I(p.Add(a, v(u(l1))+4))
	z = *I(p.Add(a, v(u(l1))+12))
	A = *I(p.Add(a, v(u(l1))+8))
	l = A
	n = z
	o = i(u(y) >> 3)
a:
	if l-o == n {
		r = c
		goto e
	}
d:
	q = 127
	B = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(B+496)), 0, 4))) = q
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4)))
	*I(p.Add(a, v(u(l0))+300)) = C & -3
	r = q
e:
	return r
c:
	return 0
}
func Fn61251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, n, g, o, h, q, r, s, b, t, c, e, w, x i
	var y i
	var f, z, A d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = j + 4
	*I(p.Add(a, u(l0))) = l
	if k == 0 {
		goto b
	}
	n = k
	g = l
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = g + 4
	*I(p.Add(a, u(l0))) = h
	if o != 0 {
		goto d
	}
	x = h
e:
	y = n + -1
	if y != 0 {
		n = y
		g = x
		goto c
	}
b:
	return 0
d:
	q = h
	r = o
f:
	s = 0
	b = q
	t = 1
g:
	if u(b) <= u(l1+-8) {
		goto h
	}
	return -1
i:
	x = c
	goto e
a:
	w = r + -1
	if w != 0 {
		q = c
		r = w
		goto f
	}
	goto i
h:
	f = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	c = b + 8
	*I(p.Add(a, u(l0))) = c
	e = l2 + s
	z = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	if base.F64_lt(f, z) == 0 {
		goto j
	}
	*D(p.Add(a, u(e))) = f
j:
	A = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_gt(f, A) == 0 {
		goto k
	}
	*D(p.Add(a, v(u(e))+8)) = f
k:
	if t&1 != 0 {
		s = 16
		b = c
		t = 0
		goto g
	}
	goto a
	goto a
}
func Fn61603(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var l, a, b, n, c, o, q, r, d, s, t, u, e, v, w, x i
	var f, y, z, A, g, B, C, D, h, E, F, G, j, H, I, J i
	var k, K, L i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = n, o, q, r, s, t, u, v, w, x, y, z, A, B, C, D
	_, _, _, _, _, _, _, _ = E, F, G, H, I, J, K, L
	l = base.AtomicLoad32_8u(m, l0, i(0))
	if l != 1 {
	} else {
		a = 1
		b = 0
		base.AtomicStore32_8(m, l1, b, a)
		base.AtomicStore32_8(m, l2, b, a)
		n = 4
		c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(4), 4)))))
		o = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(c)))
		q = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l2, i(4), 4))), base.Ui32(c)))
		r = 8
		d = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(8), 4)))))
		s = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(8), 4))), base.Ui32(d)))
		t = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l2, i(8), 4))), base.Ui32(d)))
		u = 12
		e = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(12), 4)))))
		v = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(12), 4))), base.Ui32(e)))
		w = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l2, i(12), 4))), base.Ui32(e)))
		x = 16
		f = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(16), 4)))))
		y = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(16), 4))), base.Ui32(f)))
		z = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l2, i(16), 4))), base.Ui32(f)))
		A = 20
		g = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(20), 4)))))
		B = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(20), 4))), base.Ui32(g)))
		C = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l2, i(20), 4))), base.Ui32(g)))
		D = 24
		h = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(24), 4)))))
		E = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(24), 4))), base.Ui32(h)))
		F = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l2, i(24), 4))), base.Ui32(h)))
		G = 28
		j = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(28), 4)))))
		H = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(28), 4))), base.Ui32(j)))
		I = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l2, i(28), 4))), base.Ui32(j)))
		J = 32
		k = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(32), 4)))))
		K = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(32), 4))), base.Ui32(k)))
		L = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l2, i(32), 4))), base.Ui32(k)))
	}
	return
}
func Fn61750(m *base.Module) {
	var f u
	a := m.M
	var g, d, q, h, r, s, k, e, t, b, l, n i
	var c, o j
	_ = q
	g = 0
	for {
		f++
		if f&4095 == 0 {
			base.SpinRelax()
		}
		d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g<<2, i(18541796), 4)))))
		if d == 0 {
		} else {
			q = 68
			h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
			r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
			s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
			k = r + s*576
			if u(k) <= u(h) {
			} else {
				e = h
				for {
					f++
					if f&4095 == 0 {
						base.SpinRelax()
					}
					t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e+436, i(0), 4)))))
					if t&3 != 2 {
					} else {
						b = *I(p.Add(a, base.MemoryEA(m, v(u(e+20)), 0, 4)))
						if b == 0 {
						} else {
							c = 0
							*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
							*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = c
							o = -1
							*J(p.Add(a, v(u(b))+16)) = o
							*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = c
							*J(p.Add(a, v(u(b))+48)) = o
							*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
							*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = c
							*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = c
							*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = c
							*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = c
							*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = c
						}
					}
					l = e + 576
					if u(l) < u(k) {
						e = l
						continue
					}
					break
					break
				}
			}
		}
		n = g + 1
		if n != 128 {
			g = n
			continue
		}
		break
		break
	}
	return
}
func Fn61877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, v, b, d, e, Q, w, x, R, y, S, T, V, z, W, X i
	var Y, A, Z, aa, ab, B, ac, ad, ae, C, af, ag, ah, D, ai, aj i
	var ak, E, al, am, an, F, ao, ap, h, n, G, c, f, g, aq, H i
	var J, K, L, j, ar, as, at, au, av, aw, ax, ay, N, O, k, az i
	var aA, aB, aC, aD, aE, aF, aG, o, aH, aI, aJ, aK, q, aL, aM, aN i
	var aO, r, aP, aQ, aR, aS, s, aT, aU, aV, aW, t, P i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = R, S, T, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ai, aj, ak, al, am, an, ao, ap, ar, as, at, au, av, aw, ax, ay
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aL, aM, aN, aP, aQ
	_, _, _, _ = aR, aT, aU, aV
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	v = l1 + l*36
	if l0 != 0 {
		if l == 0 {
		} else {
			c = l1
			f = l2
			g = l3
			for {
				aq = base.AtomicLoad32_8u(m, c, i(0))
				if aq != 1 {
				} else {
					H = 1
					J = 0
					base.AtomicStore32_8(m, f, J, H)
					base.AtomicStore32_8(m, g, J, H)
					K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4)))))
					L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(8), 4)))))
					if u(L) < u(K) {
						j = L
					} else {
						j = K
					}
					if j == 0 {
					} else {
						ar = 4
						as = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(j)))
						at = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(j)))
						au = 8
						av = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(8), 4))), base.Ui32(j)))
						aw = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(8), 4))), base.Ui32(j)))
						ax = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(j)))
						ay = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(8), 4))), base.Ui32(j)))
					}
					N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
					O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(16), 4)))))
					if u(O) < u(N) {
						k = O
					} else {
						k = N
					}
					if k == 0 {
					} else {
						az = 12
						aA = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4))), base.Ui32(k)))
						aB = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(12), 4))), base.Ui32(k)))
						aC = 16
						aD = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(16), 4))), base.Ui32(k)))
						aE = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(16), 4))), base.Ui32(k)))
						aF = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), base.Ui32(k)))
						aG = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(16), 4))), base.Ui32(k)))
					}
					o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4)))))
					if o == 0 {
					} else {
						aH = 20
						aI = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(20), 4))), base.Ui32(o)))
						aJ = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(20), 4))), base.Ui32(o)))
						aK = 0
						atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), u(aK))
					}
					q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(24), 4)))))
					if q == 0 {
					} else {
						aL = 24
						aM = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(24), 4))), base.Ui32(q)))
						aN = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(24), 4))), base.Ui32(q)))
						aO = 0
						atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(24), 4))), u(aO))
					}
					r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4)))))
					if r == 0 {
					} else {
						aP = 28
						aQ = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(28), 4))), base.Ui32(r)))
						aR = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(28), 4))), base.Ui32(r)))
						aS = 0
						atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4))), u(aS))
					}
					s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(32), 4)))))
					if s == 0 {
					} else {
						aT = 32
						aU = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(32), 4))), base.Ui32(s)))
						aV = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(32), 4))), base.Ui32(s)))
						aW = 0
						atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(32), 4))), u(aW))
					}
				}
				t = 36
				P = c + t
				if u(P) < u(v) {
					c = P
					f = f + t
					g = g + t
					continue
				}
				break
				break
			}
		}
	} else {
		if l == 0 {
		} else {
			b = l1
			d = l2
			e = l3
			for {
				Q = base.AtomicLoad32_8u(m, b, i(0))
				if Q != 1 {
				} else {
					w = 1
					x = 0
					base.AtomicStore32_8(m, d, x, w)
					base.AtomicStore32_8(m, e, x, w)
					R = 4
					y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4)))))
					S = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(y)))
					T = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(y)))
					V = 8
					z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(8), 4)))))
					W = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4))), base.Ui32(z)))
					X = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(8), 4))), base.Ui32(z)))
					Y = 12
					A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4)))))
					Z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), base.Ui32(A)))
					aa = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), base.Ui32(A)))
					ab = 16
					B = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(16), 4)))))
					ac = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(16), 4))), base.Ui32(B)))
					ad = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(16), 4))), base.Ui32(B)))
					ae = 20
					C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(20), 4)))))
					af = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(20), 4))), base.Ui32(C)))
					ag = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(20), 4))), base.Ui32(C)))
					ah = 24
					D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(24), 4)))))
					ai = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(24), 4))), base.Ui32(D)))
					aj = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(24), 4))), base.Ui32(D)))
					ak = 28
					E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(28), 4)))))
					al = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(28), 4))), base.Ui32(E)))
					am = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(28), 4))), base.Ui32(E)))
					an = 32
					F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(32), 4)))))
					ao = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(32), 4))), base.Ui32(F)))
					ap = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(32), 4))), base.Ui32(F)))
				}
				h = 0
				base.AtomicStore32_8(m, b, h, h)
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+4, i(0), 4))), u(h))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+8, i(0), 4))), u(h))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+12, i(0), 4))), u(h))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+16, i(0), 4))), u(h))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+20, i(0), 4))), u(h))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+24, i(0), 4))), u(h))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+28, i(0), 4))), u(h))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+32, i(0), 4))), u(h))
				n = 36
				G = b + n
				if u(G) < u(v) {
					b = G
					d = d + n
					e = e + n
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn62194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, d, l, n, e, o, q, f, r, s, t, w, x, g, y i
	var z, h, b i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	switch j + -1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
		b = 1
	}
a:
	return b
c:
	return 1
b:
	q = *I(p.Add(a, v(u(l1))+8))
	if q != 7 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	r = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i) i)(m, f, r, 299968)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto h
	}
	if w != 0 {
		goto d
	}
	g = 1
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 296078, 1))))
	if y&g == 0 {
		b = g
		goto a
	}
d:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 296077, 1))))
	if z != 1 {
		b = 0
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+8))
	b = base.B2i32(h != 19) & base.B2i32(h != 12)
	goto a
g:
	e = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296072, 4)))
	if u(e) < u(o+-1) {
		b = e
		goto a
	}
	goto b
f:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 296077, 1))))
	if l != 0 {
		goto c
	}
	n = *I(p.Add(a, v(u(l0))+v(k[27])))
	if n != 1 {
		goto c
	}
	goto b
e:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296072, 4)))
	if c == 2 {
		goto b
	}
	d = 1
	if l2|base.B2i32(c != d) == 0 {
		goto b
	}
	b = d
	goto a
h:
	return 0
}
func Fn62455(m *base.Module) {
	a := m.M
	var f, v, g, w, x, h, b, y, j, z, k, l, n, d, A, B i
	var C, o, q, r, s, e, c, D, E, t i
	_, _, _, _, _, _, _ = v, z, A, B, C, D, E
	f = 0
	v = 18695460
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(18695460), 4)))))
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(18695460), 4)))))
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	h = w + x*36
	if u(h) <= u(g) {
	} else {
		b = g
		for {
			y = base.AtomicLoad32_8u(m, b, i(0))
			if y != 1 {
			} else {
				j = b + 4
				z = 0
				k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4)))))
				l = b + 8
				n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4)))))
				if u(n) < u(k) {
					d = n
				} else {
					d = k
				}
				A = 0
				B = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4))), base.Ui32(d)))
				C = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(d)))
				o = b + 12
				q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
				r = b + 16
				s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4)))))
				if u(s) < u(q) {
					e = s
				} else {
					e = q
				}
				c = 0
				D = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), base.Ui32(e)))
				E = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4))), base.Ui32(e)))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+20, i(0), 4))), u(c))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+24, i(0), 4))), u(c))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+28, i(0), 4))), u(c))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+32, i(0), 4))), u(c))
			}
			t = b + 36
			if u(t) < u(h) {
				b = t
				continue
			}
			break
			break
		}
	}
	return
}
func Fn62831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, c, d, l, n, o, e, q, j, f, r, s, t, w, x i
	var y, z, A, k i
	_ = y
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(g)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if h == g {
		goto c
	}
	c = h
	d = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	j = l
f:
	f = j & 65535
	switch f {
	case 0, 1:
		goto g
	case 2:
		goto h
	default:
	}
	Fn63370(m, l0+392, f+-3, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if k != 0 {
		c = k
		d = d + 4
		goto d
	}
c:
	return 0
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(u(e)>>3))), 0, 1))))
	if i(u(q)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	j = e
	goto f
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 4)))
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i, i) i)(m, c, s, t, 16044356)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
g:
	Fn63357(m, l0+24, f, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto a
	}
b:
	return 0
}
func Fn62890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, c, k, l, n, d, o, f, g, q, r, s, t, w, x i
	var y, z, A, C, D, h i
	var E j
	_, _ = s, A
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if e == 0 {
		goto c
	}
	b = e
	c = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	f = k
f:
	g = f & 65535
	switch g {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	Fn63370(m, l0+40, g+-2, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if h != 0 {
		b = h
		c = c + 4
		goto d
	}
c:
	return 0
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(u(d)>>3))), 0, 1))))
	if i(u(o)>>(uint(d&7)%32))&1 == 0 {
		goto a
	}
	f = d
	goto f
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	y = *I(p.Add(a, u(b)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i, i) i)(m, b, w, x, 16044356)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
g:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	q = *I(p.Add(a, u(b)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	s = m.T0[r].(func(*base.Module, i, j, i) i)(m, b, E, 1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto a
	}
b:
	return 0
}
func Fn62937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, c, d, l, n, o, e, q, j, f, r, s, t, w, x i
	var y, z, A, k i
	_ = y
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(g)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if h == g {
		goto c
	}
	c = h
	d = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	j = l
f:
	f = j & 65535
	switch f {
	case 0, 1:
		goto g
	case 2:
		goto h
	default:
	}
	Fn63371(m, l0+392, f+-3, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if k != 0 {
		c = k
		d = d + 4
		goto d
	}
c:
	return 0
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(u(e)>>3))), 0, 1))))
	if i(u(q)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	j = e
	goto f
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 4)))
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i, i) i)(m, c, s, t, 16044356)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
g:
	Fn63357(m, l0+24, f, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto a
	}
b:
	return 0
}
func Fn62967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, c, k, l, n, d, o, f, g, q, r, s, t, w, x i
	var y, z, A, C, D, h i
	var E j
	_, _ = s, A
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if e == 0 {
		goto c
	}
	b = e
	c = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	f = k
f:
	g = f & 65535
	switch g {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	Fn63371(m, l0+40, g+-2, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if h != 0 {
		b = h
		c = c + 4
		goto d
	}
c:
	return 0
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(u(d)>>3))), 0, 1))))
	if i(u(o)>>(uint(d&7)%32))&1 == 0 {
		goto a
	}
	f = d
	goto f
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	y = *I(p.Add(a, u(b)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i, i) i)(m, b, w, x, 16044356)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
g:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	q = *I(p.Add(a, u(b)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	s = m.T0[r].(func(*base.Module, i, j, i) i)(m, b, E, 1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto a
	}
b:
	return 0
}
func Fn63398(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, g, b, h, F, G, j, s, H, J, K, t, L, w, x, l i
	var N, O, y, P, z, A, n, f, Q, C, o, q, D, R, S, d i
	var r, c, e i
	E = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 540, 4)))
	if u(b) < u(g) {
		e = E
		goto b
	}
	h = 0
	F = *I(p.Add(a, k[28]))
	if u(g+F*320) <= u(b) {
		e = h
		goto b
	}
	G = base.I32_rem_u_s(b-g, i(320))
	if b == 0 {
		e = h
		goto b
	}
	if G != 0 {
		e = h
		goto b
	}
	j = b + 24
	s = 128
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	if H != 0 {
		goto e
	}
	n = s
	f = j
d:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(j+n)), 0, 4)))
	C = l0 + 13
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 656, 4)))
	q = i(*B(p.Add(a, v(u(l0))+12)))
	D = *I(p.Add(a, v(u(l0))+8))
	if D != 0 {
		goto f
	}
	if q != 0 {
		r = 0 & q
		goto c
	}
	if o == Q {
		goto g
	}
	c = 0
a:
	e = c
b:
	return e
e:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	K = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(K+384)), 0, 4)))
	if t != 0 {
		goto h
	}
	w = 0
i:
	x = *I(p.Add(a, v(u(b))+156))
	if u(w+-1) < u(J) {
		goto j
	}
	l = j
k:
	if x == 0 {
		n = s
		f = l
		goto d
	}
	N = *I(p.Add(a, v(u(b))+164))
	O = m.G1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(O+384)), 0, 4)))
	if y != 0 {
		goto l
	}
	z = 0
m:
	if u(z+-1) < u(N) {
		goto n
	}
	A = 128
o:
	n = A
	f = l
	goto d
h:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1968, 4)))
	w = L
	goto i
j:
	l = x
	goto k
l:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 1968, 4)))
	z = P
	goto m
n:
	A = 136
	goto o
c:
	c = r
	goto a
f:
	if q == 0 {
		goto p
	}
	d = 1
q:
	switch D + -1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	default:
		r = 0
		goto c
	}
g:
	R = Fn9479(m, f, C, o)
	a = m.M
	c = base.B2i32(R == 0)
	goto a
p:
	S = Fn9479(m, f, C, o)
	a = m.M
	d = S
	goto q
t:
	r = base.B2i32(0 < d)
	goto c
u:
	c = i(u(d) >> 31)
	goto a
s:
	c = base.B2i32(d < 1)
	goto a
r:
	c = base.B2i32(-1 < d)
	goto a
}
func Fn63399(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, g, b, h, F, G, j, s, H, J, K, t, L, w, x, l i
	var N, O, y, P, z, A, n, f, Q, C, o, q, D, R, S, d i
	var r, c, e i
	E = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	if u(b) < u(g) {
		e = E
		goto b
	}
	h = 0
	F = *I(p.Add(a, k[29]))
	if u(g+F*320) <= u(b) {
		e = h
		goto b
	}
	G = base.I32_rem_u_s(b-g, i(320))
	if b == 0 {
		e = h
		goto b
	}
	if G != 0 {
		e = h
		goto b
	}
	j = b + 24
	s = 128
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	if H != 0 {
		goto e
	}
	n = s
	f = j
d:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(j+n)), 0, 4)))
	C = l0 + 13
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 656, 4)))
	q = i(*B(p.Add(a, v(u(l0))+12)))
	D = *I(p.Add(a, v(u(l0))+8))
	if D != 0 {
		goto f
	}
	if q != 0 {
		r = 0 & q
		goto c
	}
	if o == Q {
		goto g
	}
	c = 0
a:
	e = c
b:
	return e
e:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	K = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(K+384)), 0, 4)))
	if t != 0 {
		goto h
	}
	w = 0
i:
	x = *I(p.Add(a, v(u(b))+156))
	if u(w+-1) < u(J) {
		goto j
	}
	l = j
k:
	if x == 0 {
		n = s
		f = l
		goto d
	}
	N = *I(p.Add(a, v(u(b))+164))
	O = m.G1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(O+384)), 0, 4)))
	if y != 0 {
		goto l
	}
	z = 0
m:
	if u(z+-1) < u(N) {
		goto n
	}
	A = 128
o:
	n = A
	f = l
	goto d
h:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1968, 4)))
	w = L
	goto i
j:
	l = x
	goto k
l:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 1968, 4)))
	z = P
	goto m
n:
	A = 136
	goto o
c:
	c = r
	goto a
f:
	if q == 0 {
		goto p
	}
	d = 1
q:
	switch D + -1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	default:
		r = 0
		goto c
	}
g:
	R = Fn9479(m, f, C, o)
	a = m.M
	c = base.B2i32(R == 0)
	goto a
p:
	S = Fn9479(m, f, C, o)
	a = m.M
	d = S
	goto q
t:
	r = base.B2i32(0 < d)
	goto c
u:
	c = i(u(d) >> 31)
	goto a
s:
	c = base.B2i32(d < 1)
	goto a
r:
	c = base.B2i32(-1 < d)
	goto a
}
func Fn63455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, k, c, d, r, s, t, e, w, l, f, x, y, n, g, z i
	var A, o, h, C, D, E, F, G, q i
	_ = F
	j = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(j)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if k == j {
		goto c
	}
	c = k
	d = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	l = r
f:
	switch l & 65535 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
a:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if q != 0 {
		c = q
		d = d + 4
		goto d
	}
c:
	return 0
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(u(e)>>3))), 0, 1))))
	if i(u(w)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	l = e
	goto f
b:
	C = Fn9478(m, h)
	a = m.M
	D = *I(p.Add(a, u(c)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	F = m.T0[E].(func(*base.Module, i, i, i, i) i)(m, c, h, C, 16044356)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto i
	}
	goto a
h:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 23, 1))))
	if A < 0 {
		goto j
	}
	o = g + 12
k:
	h = o
	goto b
g:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if y < 0 {
		goto l
	}
	n = f
m:
	h = n
	goto b
l:
	n = x
	goto m
j:
	o = z
	goto k
i:
	return 0
}
func Fn63513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, c, d, l, n, o, e, q, j, f, r, s, t, w, x i
	var y, z, A, k i
	_ = y
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(g)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if h == g {
		goto c
	}
	c = h
	d = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	j = l
f:
	f = j & 65535
	switch f {
	case 0, 1:
		goto g
	case 2:
		goto h
	default:
	}
	Fn63377(m, l0+388, f+-3, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if k != 0 {
		c = k
		d = d + 4
		goto d
	}
c:
	return 0
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(u(e)>>3))), 0, 1))))
	if i(u(q)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	j = e
	goto f
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 380, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 4)))
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i, i) i)(m, c, s, t, 16044356)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
g:
	Fn63357(m, l0+20, f, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto a
	}
b:
	return 0
}
func Fn63541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, c, k, l, n, d, o, f, g, q, r, s, t, w, x i
	var y, z, A, C, D, h i
	var E j
	_, _ = s, A
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if e == 0 {
		goto c
	}
	b = e
	c = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	f = k
f:
	g = f & 65535
	switch g {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	Fn63377(m, l0+40, g+-2, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if h != 0 {
		b = h
		c = c + 4
		goto d
	}
c:
	return 0
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(u(d)>>3))), 0, 1))))
	if i(u(o)>>(uint(d&7)%32))&1 == 0 {
		goto a
	}
	f = d
	goto f
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	y = *I(p.Add(a, u(b)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i, i) i)(m, b, w, x, 16044356)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
g:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	q = *I(p.Add(a, u(b)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	s = m.T0[r].(func(*base.Module, i, j, i) i)(m, b, E, 1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto a
	}
b:
	return 0
}
func Fn63584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var e u
	a := m.M
	var f, h, b, x, c, y, z, j, k, l, A, B, n, g, d, C i
	var D, o, q, r, s, E, t, w i
	_ = y
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 1048575 < u(f) {
		goto a
	}
	h = f & 1023
	b = i(u(f) >> 10)
c:
	e++
	if e&4095 == 0 {
		base.SpinRelax()
	}
	x = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0+148+b<<2, i(0), 4)))))
	if c == x {
		goto a
	}
	y = 68
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	j = 9216
	k = h * j
	l = z + k
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	B = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	n = A + B*j
	if u(n) <= u(l) {
		goto b
	}
	g = k
	d = l
d:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d+8, i(0), 4)))))
	if C&3 != 2 {
		goto e
	}
	D = base.I32_div_s(g, i(9216))
	o = D + b<<10
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = o
	t = o + 1
	w = d
f:
	*I(p.Add(a, u(l1))) = t
	return w
a:
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
	t = E
	w = 0
	goto f
b:
	s = b + 1
	if s != 1024 {
		h = 0
		b = s
		goto c
	}
	goto a
e:
	q = 9216
	r = d + q
	if u(r) < u(n) {
		g = g + q
		d = r
		goto d
	}
	goto b
	goto b
}
func Fn63847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.M
	var h, a, e, d, j, k, f, g, l, n, o, q, r, s, c i
	h = m.G0
	a = h - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0
	if l1 == 0 {
		goto b
	}
	e = l3 + 1
d:
	d = 0
	j = Fn63848(m, a+12, l4, 128, a+8, l0, l1, l2, 32)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if j != 0 {
		c = d
		goto a
	}
	f = *I(p.Add(b, v(u(a))+8))
	if f == 0 {
		c = d
		goto a
	}
	g = e + -1
	if g != 0 {
		goto e
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(l5)), 0, 4))) = f
	l = Fn63848(m, a+12, l6, 4096, a+8, l0, l1, l2, 1024)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if l != 0 {
		c = d
		goto a
	}
	o = *I(p.Add(b, v(u(a))+8))
	*I(p.Add(b, base.MemoryEA(m, v(u(l7)), 0, 4))) = o
	c = 1
a:
	m.G0 = a + 16
	return c
b:
	c = 0
	goto a
c:
	return 0
e:
	q = Fn63848(m, a+12, l6, 4096, a+8, l0, l1, l2, 1024)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q != 0 {
		c = d
		goto a
	}
	s = *I(p.Add(b, v(u(a))+12))
	if u(s-l0) < u(l1) {
		e = g
		goto d
	}
	goto b
	goto b
}
func Fn63897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, y, z, h, c, k, A, d, C, n, e, D, o, q, r, E i
	var s, F, G, t i
	var K, L, N, O, P, Q, w, f, R, S, T, V, W, X, x, g j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if l == 0 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	h = l4 + 4
	c = l
g:
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(u(k)>>3))), 0, 1))))
	if i(u(A)>>(uint(k&7)%32))&1 == 0 {
		goto d
	}
	switch k + -3 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		t = 131
	}
j:
	return t
e:
	return 151
c:
	F = Fn62108(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto k
	}
	t = F
	goto j
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if s != 0 {
		h = h + 4
		c = s
		goto g
	}
	goto c
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(base.B2i32(r == 1))
	goto d
i:
	e = *I(p.Add(a, v(u(c))+4))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch D + -1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	default:
		x = 0
	case 7:
		goto p
	}
q:
	g = x
a:
	o = base.I32_wrap_i64(g)
	if u(o+-3) < 4294967294 {
		goto e
	}
	q = l0 + 484
	r = o
	goto f
h:
	d = *I(p.Add(a, v(u(c))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch C + -1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	default:
		w = 0
	case 7:
		goto v
	}
w:
	f = w
b:
	n = base.I32_wrap_i64(f)
	if 4294967294 <= u(n+-3) {
		q = l0 + 480
		r = n
		goto f
	}
	goto e
v:
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	w = Q
	goto w
u:
	P = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))))
	f = P
	goto b
t:
	N = j(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	O = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	f = N | O<<16
	goto b
s:
	L = j(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	f = L
	goto b
r:
	K = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	f = K
	goto b
p:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	x = X
	goto q
o:
	W = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))))
	g = W
	goto a
n:
	T = j(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	V = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	g = T | V<<16
	goto a
m:
	S = j(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	g = S
	goto a
l:
	R = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	g = R
	goto a
k:
	return 0
}
func Fn63979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, y, z, h, c, k, A, d, C, n, e, D, o, q, r, E i
	var s, F, G, t i
	var K, L, N, O, P, Q, w, f, R, S, T, V, W, X, x, g j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if l == 0 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	h = l4 + 4
	c = l
g:
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(u(k)>>3))), 0, 1))))
	if i(u(A)>>(uint(k&7)%32))&1 == 0 {
		goto d
	}
	switch k + -3 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		t = 131
	}
j:
	return t
e:
	return 151
c:
	F = Fn63968(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto k
	}
	t = F
	goto j
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if s != 0 {
		h = h + 4
		c = s
		goto g
	}
	goto c
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(base.B2i32(r == 1))
	goto d
i:
	e = *I(p.Add(a, v(u(c))+4))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch D + -1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	default:
		x = 0
	case 7:
		goto p
	}
q:
	g = x
a:
	o = base.I32_wrap_i64(g)
	if u(o+-3) < 4294967294 {
		goto e
	}
	q = l0 + 420
	r = o
	goto f
h:
	d = *I(p.Add(a, v(u(c))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch C + -1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	default:
		w = 0
	case 7:
		goto v
	}
w:
	f = w
b:
	n = base.I32_wrap_i64(f)
	if 4294967294 <= u(n+-3) {
		q = l0 + 416
		r = n
		goto f
	}
	goto e
v:
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	w = Q
	goto w
u:
	P = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))))
	f = P
	goto b
t:
	N = j(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	O = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	f = N | O<<16
	goto b
s:
	L = j(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	f = L
	goto b
r:
	K = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	f = K
	goto b
p:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	x = X
	goto q
o:
	W = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))))
	g = W
	goto a
n:
	T = j(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	V = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	g = T | V<<16
	goto a
m:
	S = j(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	g = S
	goto a
l:
	R = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	g = R
	goto a
k:
	return 0
}
func Fn64523(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, q, c, b, k, r, h, s, l, n, f, g, t, j, w, x i
	var y, o, d i
	e = Fn64457(m, l0+48, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	k = base.I32_popcnt(b)
	if 1 < u(k) {
		goto e
	}
	h = (b + -1) & e
c:
	s = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(s+h<<2)), 0, 4)))
	if l == 0 {
		d = c
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		d = c
		goto a
	}
	f = n
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if e == g {
		goto g
	}
	if 1 < u(k) {
		goto h
	}
	j = g & (b + -1)
d:
	if j != h {
		d = c
		goto a
	}
i:
	o = *I(p.Add(a, u(f)))
	if o != 0 {
		f = o
		goto f
	}
	d = c
a:
	return d
b:
	return 0
e:
	if u(e) < u(b) {
		h = e
		goto c
	}
	r = base.I32_rem_u_s(e, b)
	h = r
	goto c
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	x = Fn64455(m, f+8, l1, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		j = g
		goto d
	}
	t = base.I32_rem_u_s(g, b)
	j = t
	goto d
}
func Fn64987(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, e, f, g, j, t, k, l, w, d, n, o, q, x, y i
	var z, A, C, r i
	s = m.G0
	c = s - 48
	m.G0 = c
	if l0 != 0 {
		goto a
	}
	r = 1
b:
	m.G0 = c + 48
	return r
a:
	e = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(e)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(e)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 1))) = b(g)
	if 99 < u(f) {
		goto c
	}
	j = f
d:
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(j<<1)), 11140344, 2))))
	*H(p.Add(a, v(u(c))+5)) = h(t)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if 99 < u(k) {
		goto e
	}
	l = k
f:
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(l<<1)), 11140344, 2))))
	*H(p.Add(a, v(u(c))+8)) = h(w)
	d = *I(p.Add(a, u(l1)))
	n = base.I32_div_u_s(d, i(100))
	if 9999 < u(d) {
		goto g
	}
	o = n
h:
	q = 1
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(o<<(uint(q)%32))), 11140344, 2))))
	*H(p.Add(a, u(c))) = h(x)
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u((d-n*100)<<(uint(q)%32))), 11140344, 2))))
	*H(p.Add(a, v(u(c))+2)) = h(y)
	z = Fn64982(m, l0, c, 10)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto i
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = C + 1
	r = z
	goto b
c:
	j = g
	goto d
e:
	l = 0
	goto f
g:
	o = 0
	goto h
i:
	return 0
}
func Fn65270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var g, a, b, h, j, d, e, c i
	*I(p.Add(f, base.MemoryEA(m, v(u(l4)), 0, 4))) = 0
	if u(l2) <= u(l1) {
		c = l1
		goto a
	}
	if l3 == 0 {
		c = l1
		goto a
	}
	g = l3 + -1
	a = l1
e:
	b = i(*S(p.Add(f, base.MemoryEA(m, v(u(a)), 0, 1))))
	if -1 < b {
		d = 1
		goto b
	}
	if b == -128 {
		goto f
	}
	if u(b) < 4294967200 {
		goto g
	}
f:
	if 28 < u((b+32)&255) {
		goto d
	}
	if 1 < l2-a {
		goto c
	}
d:
	if u((b+95)&255) < 63 {
		d = 1
		goto b
	}
h:
	*I(p.Add(f, u(l4))) = 1
	c = a
a:
	return c - l1
i:
	c = e
	goto a
b:
	e = a + d
	if g == 0 {
		c = e
		goto a
	}
	if u(e) < u(l2) {
		g = g + -1
		a = e
		goto e
	}
	goto i
c:
	h = 2
	j = i(*S(p.Add(f, base.MemoryEA(m, v(u(a)), 1, 1))))
	if j < -3 {
		d = h
		goto b
	}
	if u((j+-64)&255) < 63 {
		d = h
		goto b
	}
	goto d
g:
	if l2-a < 2 {
		goto h
	}
	goto c
	goto c
}
func Fn65289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var f, a, j, k, d, l, o, n, g, q, r, h, e, b i
	*I(p.Add(c, base.MemoryEA(m, v(u(l4)), 0, 4))) = 0
	if u(l2) <= u(l1) {
		b = l1
		goto a
	}
	if l3 == 0 {
		b = l1
		goto a
	}
	f = l3 + -1
	a = l1
d:
	j = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))))
	k = base.I32_extend8_s(j)
	if k <= -1 {
		goto e
	}
	h = a
c:
	e = h + 1
	if f == 0 {
		b = e
		goto a
	}
	if u(e) < u(l2) {
		f = f + -1
		a = e
		goto d
	}
	b = e
a:
	return b - l1
e:
	d = a + 1
	if u(l2) <= u(d) {
		b = a
		goto a
	}
	switch j + -142 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		n = k
		g = d
	}
h:
	if 93 < u((n+95)&255) {
		goto b
	}
	q = i(*B(p.Add(c, base.MemoryEA(m, v(u(g)), 0, 1))))
	if !(u((q+1)&255) < 162) {
		h = g
		goto c
	}
b:
	*I(p.Add(c, u(l4))) = 1
	b = a
	goto a
f:
	r = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))))
	if u((r+96)&255) < 64 {
		h = d
		goto c
	}
	goto b
g:
	l = a + 2
	if u(l2) <= u(l) {
		goto b
	}
	o = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 1, 1))))
	n = o
	g = l
	goto h
}
func Fn65401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var g, a, b, h, j, d, e, c i
	*I(p.Add(f, base.MemoryEA(m, v(u(l4)), 0, 4))) = 0
	if u(l2) <= u(l1) {
		c = l1
		goto a
	}
	if l3 == 0 {
		c = l1
		goto a
	}
	g = l3 + -1
	a = l1
e:
	b = i(*S(p.Add(f, base.MemoryEA(m, v(u(a)), 0, 1))))
	if -1 < b {
		d = 1
		goto b
	}
	if b == -128 {
		goto f
	}
	if u(b) < 4294967200 {
		goto g
	}
f:
	if 28 < u((b+32)&255) {
		goto d
	}
	if 1 < l2-a {
		goto c
	}
d:
	if u((b+95)&255) < 63 {
		d = 1
		goto b
	}
h:
	*I(p.Add(f, u(l4))) = 1
	c = a
a:
	return c - l1
i:
	c = e
	goto a
b:
	e = a + d
	if g == 0 {
		c = e
		goto a
	}
	if u(e) < u(l2) {
		g = g + -1
		a = e
		goto e
	}
	goto i
c:
	h = 2
	j = i(*S(p.Add(f, base.MemoryEA(m, v(u(a)), 1, 1))))
	if j < -3 {
		d = h
		goto b
	}
	if u((j+-64)&255) < 63 {
		d = h
		goto b
	}
	goto d
g:
	if l2-a < 2 {
		goto h
	}
	goto c
	goto c
}
func Fn65566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var f, a, j, k, d, l, o, n, g, q, r, h, e, c i
	*I(p.Add(b, base.MemoryEA(m, v(u(l4)), 0, 4))) = 0
	if u(l2) <= u(l1) {
		c = l1
		goto a
	}
	if l3 == 0 {
		c = l1
		goto a
	}
	f = l3 + -1
	a = l1
d:
	j = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 1))))
	k = base.I32_extend8_s(j)
	if k <= -1 {
		goto e
	}
	h = a
c:
	e = h + 1
	if f == 0 {
		c = e
		goto a
	}
	if u(e) < u(l2) {
		f = f + -1
		a = e
		goto d
	}
	c = e
a:
	return c - l1
e:
	d = a + 1
	if u(l2) <= u(d) {
		goto b
	}
	switch j + -142 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		n = k
		g = d
	}
h:
	if 93 < u((n+95)&255) {
		goto b
	}
	q = i(*B(p.Add(b, base.MemoryEA(m, v(u(g)), 0, 1))))
	if !(u((q+1)&255) < 162) {
		h = g
		goto c
	}
b:
	*I(p.Add(b, u(l4))) = 1
	c = a
	goto a
f:
	r = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 1))))
	if u((r+96)&255) < 64 {
		h = d
		goto c
	}
	goto b
g:
	l = a + 2
	if u(l2) <= u(l) {
		goto b
	}
	o = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 1, 1))))
	n = o
	g = l
	goto h
}
func Fn66367(m *base.Module, l0 int64, l1 int32, l2 int32) int64 {
	a := m.M
	var av, aw, ax, af, bG, bH, ag, ay, az j
	var d, aA, bI, r, s, t, aB, w, x, y, bJ, bK, bL, bM, bN, e i
	var aC, aD, aE, aF, z, bO, L, ah, ai, bP, aG, aH, N, aj, bQ, aI i
	var aJ, aK, O, P, Q, aL, aM, R, aN, aO, aP, A, T, aQ, aR, aS i
	var aT, ak, c, b, al, aU, aV, aW, bR, am, aX, aY, aZ, a0, a1, a2 i
	var an, a3, a4, a5, a6, a7, a8, bS, ao, ap, aq, V, a9, W, ar, bT i
	var bU, ba, bb, bc, bd, be, bf, bV, h, k, l, f, n, o, bW, bg i
	var bX, bY, bZ, b0, bh, bi, bj, bk, C, b1, q, D, E, bl, F, G i
	var H, b2, b3, b4, b5, b6, g, bm, bn, bo, bp, J, b7, X, as, at i
	var b8, bq, br, Y, au, b9, bs, bt, bu, Z, aa, ab, bv, bw, ac, bx i
	var by, bz, K, ad, bA, bB, bC, ae, bD, ca, bE, cb, bF, cc i
	if u(l2) < 1024 {
		af = l0
		c = l1
		b = l2
		goto c
	}
	av = l0
	d = l1
	aA = l2
d:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(d+1004)), 0, 4)))
	r = -862048943
	s = 15
	t = 461845907
	aB = 2025145344
	w = 13
	x = 5
	y = -430675100
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(d+1016)), 0, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(d+1012)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(d+1020)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(d+1008)), 0, 4)))
	bN = base.I32_div_u_s(i(1023), i(20))
	e = d
	aC = base.I32_rotl(base.I32_rotl(base.I32_rotl(bJ*r, s)*t^aB, w)*x+y^base.I32_rotl(bK*r, s)*t, w)*x + y
	aD = base.I32_rotl(base.I32_rotl(base.I32_rotl(bL*r, s)*t^1024, w)*x+y^base.I32_rotl(bM*r, s)*t, w)*x + y
	aE = base.I32_rotl(base.I32_rotl(bI*r, s)*t+aB, w)*x + y
	aF = bN
e:
	z = 8
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(e+z)), 0, 4)))
	L = -862048943
	ah = 15
	ai = 461845907
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aG = base.I32_rotl(bP*L, ah) * ai
	aH = 14
	N = 5
	aj = -430675100
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4)))
	aJ = 13
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4)))
	O = (base.I32_rotl(base.I32_rotl(aG^aD, aH)*N+aj^(base.I32_rotl(bQ*L, ah)*ai+aI), aJ)+aK)*N + aj
	P = 24
	Q = 65280
	aL = O<<(uint(P)%32) | O&Q<<(uint(z)%32) | (i(u(O)>>(uint(z)%32))&Q | i(u(O)>>(uint(P)%32)))
	aM = base.I32_rotl(aI+aE, aJ)*L + aG
	R = base.I32_rotl(base.I32_rotl(bO*L, ah)*ai+aC, aH)*N + aj ^ aK
	aN = (R<<(uint(P)%32) | R&Q<<(uint(z)%32) | (i(u(R)>>(uint(z)%32))&Q | i(u(R)>>(uint(P)%32)))) * N
	aO = aF + -1
	if aO != 0 {
		e = e + 20
		aC = aL
		aD = aM
		aE = aN
		aF = aO
		goto e
	}
	aP = 21
	A = -862048943
	T = 15
	aQ = 13
	aR = 5
	aS = -430675100
	aw = (av + base.I64_extend_i32_u(base.I32_rotl(base.I32_rotl((base.I32_rotl(base.I32_rotl(base.I32_rotl(base.I32_rotl(aL, aP)*A, T)*A+aM, aQ)*aR+aS, T)+base.I32_rotl(base.I32_rotl(aN, aP)*A, T))*A, aQ)*aR+aS, T)*A)) * 3432918353
	ax = j(v(aw)>>32) ^ aw
	aT = d + 1024
	ak = aA + -1024
	if 1023 < u(ak) {
		av = ax
		d = aT
		aA = ak
		goto d
	}
	af = ax
	c = aT
	b = ak
c:
	if u(b) < 9 {
		goto f
	}
	if 24 < u(b) {
		goto g
	}
	if 12 < u(b) {
		goto h
	}
	if 4 < u(b) {
		goto i
	}
	if b != 0 {
		goto j
	}
	aZ = 0
	a0 = 9
k:
	a1 = 15
	a2 = 461845907
	an = 13
	a3 = 5
	a4 = -430675100
	a5 = base.I32_rotl(base.I32_rotl(a0^base.I32_rotl(b*-862048943, a1)*a2, an)*a3+a4^base.I32_rotl(aZ, a1)*a2, an)*a3 + a4
	a6 = 16
	a7 = (i(u(a5)>>(uint(a6)%32)) ^ a5) * -2048144789
	a8 = (i(u(a7)>>(uint(an)%32)) ^ a7) * -1028477387
	ae = i(u(a8)>>(uint(a6)%32)) ^ a8
a:
	ag = base.I64_extend_i32_u(ae)
b:
	ay = (ag + af) * 3432918353
	az = j(v(ay)>>32) ^ ay
l:
	return az
f:
	if u(b) < 4 {
		goto m
	}
	bG = j(*U(p.Add(a, base.MemoryEA(m, v(u(c+b+-4)), 0, 4))))
	bH = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))))
	ag = bG<<(uint(base.I64_extend_i32_u(b<<3+-32))%64) | bH
	goto b
g:
	C = c + b
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(C+-20)), 0, 4)))
	q = -862048943
	D = 15
	E = 461845907
	bl = b * q
	F = 13
	G = 5
	H = -430675100
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(C+-8)), 0, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(C+-12)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(C+-4)), 0, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(C+-16)), 0, 4)))
	b6 = base.I32_div_u_s(b+-1, i(20))
	g = c
	bm = base.I32_rotl(base.I32_rotl(base.I32_rotl(b2*q, D)*E^bl, F)*G+H^base.I32_rotl(b3*q, D)*E, F)*G + H
	bn = base.I32_rotl(base.I32_rotl(base.I32_rotl(b4*q, D)*E^b, F)*G+H^base.I32_rotl(b5*q, D)*E, F)*G + H
	bo = base.I32_rotl(base.I32_rotl(b1*q, D)*E+bl, F)*G + H
	bp = b6
n:
	J = 8
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(g+J)), 0, 4)))
	X = -862048943
	as = 15
	at = 461845907
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bq = base.I32_rotl(b8*X, as) * at
	br = 14
	Y = 5
	au = -430675100
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	bt = 13
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 4)))
	Z = (base.I32_rotl(base.I32_rotl(bq^bn, br)*Y+au^(base.I32_rotl(b9*X, as)*at+bs), bt)+bu)*Y + au
	aa = 24
	ab = 65280
	bv = Z<<(uint(aa)%32) | Z&ab<<(uint(J)%32) | (i(u(Z)>>(uint(J)%32))&ab | i(u(Z)>>(uint(aa)%32)))
	bw = base.I32_rotl(bs+bo, bt)*X + bq
	ac = base.I32_rotl(base.I32_rotl(b7*X, as)*at+bm, br)*Y + au ^ bu
	bx = (ac<<(uint(aa)%32) | ac&ab<<(uint(J)%32) | (i(u(ac)>>(uint(J)%32))&ab | i(u(ac)>>(uint(aa)%32)))) * Y
	by = bp + -1
	if by != 0 {
		g = g + 20
		bm = bv
		bn = bw
		bo = bx
		bp = by
		goto n
	}
	bz = 21
	K = -862048943
	ad = 15
	bA = 13
	bB = 5
	bC = -430675100
	ae = base.I32_rotl(base.I32_rotl((base.I32_rotl(base.I32_rotl(base.I32_rotl(base.I32_rotl(bv, bz)*K, ad)*K+bw, bA)*bB+bC, ad)+base.I32_rotl(base.I32_rotl(bx, bz)*K, ad))*K, bA)*bB+bC, ad) * K
	goto a
h:
	be = c + i(u(b)>>1)
	bf = -4
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(be+bf)), 0, 4)))
	h = -862048943
	k = 15
	l = 461845907
	f = 13
	n = 5
	o = -430675100
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	bg = c + b
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bg+-8)), 0, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	bZ = *I(p.Add(a, u(c)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bg+bf)), 0, 4)))
	bh = base.I32_rotl(base.I32_rotl(base.I32_rotl(base.I32_rotl(base.I32_rotl(base.I32_rotl(base.I32_rotl(bV*h, k)*l^b, f)*n+o^base.I32_rotl(bW*h, k)*l, f)*n+o^base.I32_rotl(bX*h, k)*l, f)*n+o^base.I32_rotl(bY*h, k)*l, f)*n+o^base.I32_rotl(bZ*h, k)*l, f)*n+o^base.I32_rotl(b0*h, k)*l, f)*n + o
	bi = 16
	bj = (i(u(bh)>>(uint(bi)%32)) ^ bh) * -2048144789
	bk = (i(u(bj)>>(uint(f)%32)) ^ bj) * -1028477387
	ae = i(u(bk)>>(uint(bi)%32)) ^ bk
	goto a
i:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ao = -862048943
	ap = 15
	aq = 461845907
	V = 5
	a9 = b * V
	W = 13
	ar = -430675100
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(c+b+-4)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(u(b)>>1)&4)), 0, 4)))
	ba = base.I32_rotl(base.I32_rotl(base.I32_rotl(base.I32_rotl((bS+b)*ao, ap)*aq^a9, W)*V+ar^base.I32_rotl((bT+a9)*ao, ap)*aq, W)*V+ar^base.I32_rotl(bU*ao+831494105, ap)*aq, W)*V + ar
	bb = 16
	bc = (i(u(ba)>>(uint(bb)%32)) ^ ba) * -2048144789
	bd = (i(u(bc)>>(uint(W)%32)) ^ bc) * -1028477387
	ae = i(u(bd)>>(uint(bb)%32)) ^ bd
	goto a
j:
	al = c
	aU = 9
	aV = 0
	aW = b
o:
	bR = i(*S(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	am = aV*-862048943 + bR
	aX = am ^ aU
	aY = aW + -1
	if aY != 0 {
		al = al + 1
		aU = aX
		aV = am
		aW = aY
		goto o
	}
	aZ = am * -862048943
	a0 = aX
	goto k
m:
	if b == 0 {
		az = af
		goto l
	}
	bD = i(u(b) >> 1)
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+bD)), 0, 1))))
	bE = 3
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	bF = b + -1
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+bF)), 0, 1))))
	ag = base.I64_extend_i32_u(i(j(i(j(ca<<(uint(bD<<(uint(bE)%32))%32))|j(cb))) | j(cc<<(uint(bF<<(uint(bE)%32))%32))))
	goto b
}
func Fn66374(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, k, c, e, f, l, n, o, g, q, r i
	var s, t, h j
	d = 1
	k = l2 << (uint(d) % 32)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(k)
	c = l0 + d
	if u(l2) < 8 {
		if u(l2) < 4 {
			if l2 == 0 {
			} else {
				o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
				*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(o)
				g = i(u(l2) >> 1)
				q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 1))))
				*B(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 1))) = b(q)
				r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+l2+-1)), 0, 1))))
				*B(p.Add(a, base.MemoryEA(m, v(u(l0+l2)), 0, 1))) = b(r)
			}
			h = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = h
			*J(p.Add(a, base.MemoryEA(m, v(u(c+l2)), 0, 8))) = h
			return
		}
		f = -4
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l1+l2+f)), 0, 4)))
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 4))) = 0
		*I(p.Add(a, v(u(l0))+1)) = n
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(c+l2+f)), 0, 4))) = l
		return
	}
	e = -8
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1+l2+e)), 0, 8)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
	*J(p.Add(a, v(u(l0))+1)) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c+l2+e)), 0, 8))) = s
	return
}
func Fn66492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, k, l, n, o, q, r, s, t, w, d, b, x, f, c i
	var y, e, z i
	var A j
	g = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	Fn66133(m, l0, h+k+l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		o = i(m.ExcTag)
		A = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = g
		q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
		if -1 < q {
		} else {
			r = *I(p.Add(a, u(l0)))
			s = *I(p.Add(a, v(u(l0))+8))
			Fn9018(m, r, s&2147483647)
			a = m.M
		}
		{
			m.ExcTag = u(o)
			m.ExcVals[0] = v(A)
			m.ExcPending = 1
		}
		return
	}
	t = *I(p.Add(a, u(l0)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if w < 0 {
		d = t
	} else {
		d = l0
	}
	b = *I(p.Add(a, v(u(l1))+4))
	if b == 0 {
	} else {
		if b == 0 {
		} else {
			x = *I(p.Add(a, u(l1)))
			base.MemoryCopy(m, d, x, b)
		}
	}
	f = d + b
	c = *I(p.Add(a, v(u(l2))+4))
	if c == 0 {
	} else {
		if c == 0 {
		} else {
			y = *I(p.Add(a, u(l2)))
			base.MemoryCopy(m, f, y, c)
		}
	}
	e = *I(p.Add(a, v(u(l3))+4))
	if e == 0 {
	} else {
		if e == 0 {
		} else {
			z = *I(p.Add(a, u(l3)))
			base.MemoryCopy(m, f+c, z, e)
		}
	}
	return
}
