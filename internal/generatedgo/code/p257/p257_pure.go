package p257

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p256"
	"sync/atomic"
	p "unsafe"
)

func Fn172(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, r, j, b, d, s, k, g, l, n, o, t, e, w, x, y i
	var c, z, A, B, C, D, E, F, G, q, J, K, L, N, O, h i
	var P, Q i
	f = 0
	r = m.G0
	j = 16
	b = r - j
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 848, 4)))
	k = s + 1
	g = j
d:
	l = k + -1
	if l != 0 {
		goto e
	}
	e = 0
f:
	if e == 0 {
		h = f
		goto c
	}
	w = *I(p.Add(a, u(d)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	y = *I(p.Add(a, v(u(d))+560))
	c = Fn3349(m, w, x, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		h = f
		goto c
	}
	A = Fn3283(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A < 1 {
		goto b
	}
	C = *I(p.Add(a, v(u(e))+4))
	D = Fn2842(m, c, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if 0 < D {
		goto g
	}
	Fn2571(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn2573(m, 531707, 5364, 239692)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = 0
	Fn863(m, l0, 80, 524294, q, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	h = c
c:
	Fn3351(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(b))+12))
	m.G0 = b + 16
	return Q
h:
	e = n + o + -56
	goto f
e:
	n = *I(p.Add(a, v(u(d))+844))
	o = g + 40
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+g)), 0, 2))))
	if t != l1 {
		k = l
		g = o
		goto d
	}
	goto h
a:
	return 0
g:
	K = Fn3288(m, c, b+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if 0 < K {
		goto b
	}
	N = *I(p.Add(a, v(u(b))+12))
	Fn3229(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = 0
	goto b
}
func Fn221(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, g, d, e, k, l, h, n, o, q, r, s, t, w, x i
	var y, z, A, j, B, C, D, E, F, G, H, J, f i
	c = 0
	b = 9361680
c:
	if c != 9 {
		goto d
	}
	g = 0
	d = 9
	e = g
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 860, 4)))
	if u(k) <= u(d+-9) {
		f = g
		goto b
	}
	l = *I(p.Add(a, v(u(l2))+220))
	h = l + e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	o = Fn4140(m, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn3258(m, l0, o)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto f
	}
	t = *I(p.Add(a, u(h)))
	w = Fn4141(m, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn3258(m, l0, w)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto g
	}
f:
	if l1 == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
h:
	A = *I(p.Add(a, v(u(l2))+220))
	return A + e
i:
	c = c + 1
	b = b + 8
	goto c
b:
	return f
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	B = Fn4140(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn3258(m, l0, B)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto j
	}
	F = Fn4141(m, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn3258(m, l0, F)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 0 {
		goto i
	}
j:
	if l1 == 0 {
		f = b
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	f = b
	goto b
g:
	d = d + 1
	e = e + 8
	goto e
a:
	return 0
}
func Fn310(m *base.Module, l0 int32, l1 int32) int32 {
	var a, k, l, n, d, e, o, f, g, h, j, c, b i
	a = 0
	k = 256
	l = -256
	n = 65024
	d = base.B2i32(l1 == k) | base.B2i32(l1&l == n)
	e = base.B2i32(l0 == k) | base.B2i32(l0&l == n)
	if l1 == a {
		goto c
	}
	if e == 0 {
		goto c
	}
	if d == 0 {
		b = a
		goto a
	}
c:
	o = 1
	if e|(base.B2i32(l0 == 0)|(d^o)) != o {
		b = a
		goto a
	}
	if e|d != 1 {
		goto d
	}
	if l0 != 0 {
		goto e
	}
	f = 65279
f:
	if f == 65279 {
		goto g
	}
	g = f
h:
	if g == 256 {
		goto i
	}
	h = g
j:
	if 65279 < h {
		goto b
	}
	if l1 != 0 {
		goto k
	}
	j = 65277
l:
	if j == 65277 {
		goto m
	}
	c = j
n:
	if c == 256 {
		b = a
		goto a
	}
	if 65278 < c {
		b = a
		goto a
	}
	if c < 65277 {
		goto b
	}
	if 65278 <= h {
		goto b
	}
	b = a
a:
	return b
b:
	b = 1
	goto a
d:
	if l0 == 0 {
		goto b
	}
	if 767 < l0 {
		goto b
	}
	if base.B2i32(l1 == 0)|base.B2i32(767 < l1) != 0 {
		b = a
		goto a
	}
	goto b
e:
	f = l0
	goto f
g:
	g = 65277
	goto h
i:
	h = 65280
	goto j
k:
	j = l1
	goto l
m:
	c = 65279
	goto n
}
func Fn383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, b, c, f, l, w, n, d, g, x, h, y, o, q, z i
	var r, s, t i
	if l1 == 0 {
		return 0
	}
	j = 0
	e = 9367232
	b = j
d:
	if b == 960 {
		t = j
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+i(k[0]))), 0, 2))))
	if f&8 == 0 {
		goto e
	}
	if c&8 == 0 {
		goto a
	}
e:
	if f&4 == 0 {
		goto f
	}
	if c&4 == 0 {
		goto a
	}
f:
	if f&32 == 0 {
		goto g
	}
	if c&32 == 0 {
		goto a
	}
g:
	if c&1 == 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[1]))), 0, 4)))
	if l == 0 {
		goto c
	}
	w = Fn9471(m, l, l1)
	a = m.M
	if w == 0 {
		goto h
	}
c:
	if c&2 == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[2]))), 0, 4)))
	if n == 0 {
		goto a
	}
	d = n
	g = l1
i:
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	h = Fn3556(m, x)
	a = m.M
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	o = Fn3556(m, y)
	a = m.M
	if h != o {
		r = o
		goto j
	}
	q = 1
	z = i(*B(p.Add(a, u(d))))
	if z != 0 {
		d = d + q
		g = g + q
		goto i
	}
	r = h
j:
	if h-r != 0 {
		goto a
	}
	return e
b:
	return t
h:
	t = b + 9367232
	goto b
a:
	s = 16
	e = e + s
	b = b + s
	goto d
}
func Fn475(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var l, n, g, o, q, r, s, b, t, w, x, c, d, e, f, h i
	var y, k, z, A, B, C, D, E, F, G i
	var H j
	_, _ = w, F
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 492, 4)))
	n = Fn9564(m, l)
	a = m.M
	if base.B2i32(n == 0) == 0 {
		goto c
	}
	g = Fn4780(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	s = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 48, 4))) = 0
d:
	b = *I(p.Add(a, v(u(l0))+36))
	if b == 0 {
		goto e
	}
	if l1 == 0 {
		goto g
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 696, 8)))
	if v(l1*1000000000) <= v(H) {
		goto e
	}
g:
	t = *I(p.Add(a, v(u(l0))+24))
	w = Fn3457(m, t, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 784, 4)))
	if c == 0 {
		goto f
	}
	d = *I(p.Add(a, v(u(b))+780))
	if d == 0 {
		goto f
	}
	e = l0 + 32
	f = l0 + 36
	if c != f {
		goto h
	}
	if d != e {
		goto i
	}
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = h
b:
	*I(p.Add(a, v(u(b))+784)) = 0
	*J(p.Add(a, v(u(b))+776)) = 0
f:
	*I(p.Add(a, v(u(b))+656)) = 1
	k = *I(p.Add(a, v(u(l0))+60))
	if k == 0 {
		goto j
	}
	m.T0[k].(func(*base.Module, i, i))(m, l0, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
j:
	if g == 0 {
		goto k
	}
	A = Fn4792(m, g, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto d
	}
k:
	Fn456(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
c:
	return
a:
	return
e:
	D = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 48, 4))) = r
	E = *I(p.Add(a, v(u(l0))+492))
	F = Fn9562(m, E)
	a = m.M
	Fn4796(m, g, 118)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
h:
	if d != e {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 780, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = c
	goto b
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 784, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	goto b
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 780, 4))) = d
	y = *I(p.Add(a, v(u(b))+780))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 784, 4))) = c
	goto b
}
func Fn482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, h, j, k, l, n, o, q, c, r, s, t, w, d, f i
	var x, y, e i
	g = m.G0
	b = g - 144
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 772, 1))))
	if j&1 == 0 {
		goto e
	}
	k = Fn139(m, l0, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	n = Fn359(m, l0, b+16, 128, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	c = 0
	r = Fn480(m, l0, 93130, 22, b+16, q, c, c, c, c, l2, l3, l1, 48, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto f
	}
b:
	e = 0
c:
	m.G0 = b + 144
	return e
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 48
	e = 1
	goto c
e:
	d = 0
	f = 32
	x = Fn480(m, l0, 93139, 13, l0+256, f, d, d, l0+224, f, l2, l3, l1, 48, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		e = d
		goto c
	}
	goto d
f:
	t = *I(p.Add(a, v(u(b))+12))
	Fn3737(m, b+16, t)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto d
	}
a:
	return 0
}
func Fn510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, e, k, l, n, o, q, f, c, r, g, s, t, w, x i
	var y, z, d i
	if l1 < 1 {
		goto c
	}
	if l0 == 0 {
		goto c
	}
	if l2 != 0 {
		goto e
	}
c:
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 531720, 1621, 535398)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 20, 414, e, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if l == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if n != 0 {
		goto b
	}
	o = Fn511(m, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	return 0
a:
	return 0
b:
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4))) = f
	c = Fn3730(m, l1+1, 531720, 1630)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		d = f
		goto d
	}
	if l1 == 0 {
		goto f
	}
	base.MemoryCopy(m, c, l0, l1)
f:
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+l1)), 0, 1))) = b(g)
	s = Fn1588(m, c, 58, 1, 127, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn3734(m, c, 531720, 1640)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l2))+40))
	if x != 0 {
		goto g
	}
	y = Fn511(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		d = g
		goto d
	}
g:
	d = s
d:
	return d
}
func Fn756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, b, h, t, w, x, y, z, j, k, A, l, C, D, n, o i
	var e, f, E, F, G, H, q, J, K, L, N, O, P, c, d, Q i
	var R, r, S, g i
	s = m.G0
	b = s - 16
	m.G0 = b
	h = Fn933(m, l0, b+4, b, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h != 0 {
		c = 193
		d = h
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	x = *I(p.Add(a, u(b)))
	y = Fn757(m, l0, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto d
	}
	g = 2
c:
	m.G0 = b + 16
	return g
b:
	Fn2571(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn2573(m, 522350, c, 114486)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = 0
	Fn863(m, l0, 80, d, r, r)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		g = 0
		goto c
	}
a:
	return 0
d:
	j = b + 12
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2116, 4)))
	if k == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = k
	A = *I(p.Add(a, v(u(l0))+2112))
	o = A
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = o
	e = 786691
	f = 207
	E = Fn3788(m, l1, 11, 2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		c = f
		d = e
		goto b
	}
	G = Fn3774(m, l1, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		c = f
		d = e
		goto b
	}
	q = 1
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	K = *I(p.Add(a, v(u(b))+8))
	L = Fn3793(m, l1, J, K, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		c = f
		d = e
		goto b
	}
	O = Fn3775(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		g = q
		goto c
	}
	c = f
	d = e
	goto b
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = 9370456
	l = 3
	C = *I(p.Add(a, v(u(l0))+1768))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 18, 1))))
	if D&l != 0 {
		goto g
	}
	n = l
h:
	o = n
	goto f
g:
	n = 2
	goto h
}
func Fn775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, j, k, d, l, e, c, n, o, f, q, r, s, t, g, w i
	var x i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if h == 1 {
		goto b
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 522350, 1372, 294128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	Fn863(m, l0, 50, 110, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
b:
	e = *I(p.Add(a, u(l1)))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	*I(p.Add(a, v(u(l1))+4)) = 0
	*I(p.Add(a, u(l1))) = e + 1
	if u((c+-1)&255) < 4 {
		goto c
	}
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 522350, 1379, 294128)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	Fn863(m, l0, 47, 232, f, f)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return 0
	}
a:
	return 0
c:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2224, 1))))
	if c&255 == r {
		goto d
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 522350, 1391, 294128)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn863(m, l0, 47, 232, g, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
d:
	x = *I(p.Add(a, v(u(l0))+1880))
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 760, 1))) = b(c)
	return 1
}
func Fn802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var d, g, y, c, o, j, k, z, A, f, l, B, q, r, C, D i
	var s, n, E, F, b, t, w, x, G, e i
	d = l3
	g = 0
	if l5 != 0 {
		goto e
	}
	if l6 != 0 {
		e = g
		goto a
	}
e:
	if l1 != 0 {
		c = l1
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	c = y + 68
f:
	o = 1
	switch d {
	case 0, 1, 10, 11, 13, 14, 16, 19, 20, 21, 22, 23, 27, 35, 41, 42, 43, 44, 45, 47, 49, 51:
		j = o
		goto b
	case 2, 3, 4, 5, 6, 7, 8, 9, 12, 15, 17, 18, 24, 25, 26, 28, 29, 30, 31, 32, 33, 34, 36, 37, 38, 39, 40, 46, 48, 50:
		goto g
	default:
	}
	if d == 65281 {
		j = o
		goto b
	}
g:
	j = 0
b:
	if 65535 < u(d) {
		e = g
		goto a
	}
	if base.B2i32(d != 18)&j != 0 {
		e = g
		goto a
	}
	k = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	A = *I(p.Add(a, u(c)))
	f = A
	l = k
h:
	if z != l {
		goto i
	}
	r = 0
j:
	if r != 0 {
		e = k
		goto a
	}
	C = *I(p.Add(a, u(c)))
	D = *I(p.Add(a, v(u(c))+4))
	s = 36
	n = Fn3733(m, C, D*s+s, 522018, 447)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto k
	}
	if n == 0 {
		e = k
		goto a
	}
	*I(p.Add(a, u(c))) = n
	F = *I(p.Add(a, v(u(c))+4))
	b = n + F*36
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l8
	*I(p.Add(a, v(u(b))+8)) = l4
	*I(p.Add(a, v(u(b))+4)) = l2
	*I(p.Add(a, v(u(b))+20)) = l6
	*I(p.Add(a, v(u(b))+16)) = l5
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = l9
	*I(p.Add(a, v(u(b))+24)) = l7
	if l0 != 0 {
		goto l
	}
	w = 4
m:
	*I(p.Add(a, v(u(b))+12)) = w
	*H(p.Add(a, u(b))) = h(d)
	x = 1
	G = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = G + x
	e = x
a:
	return e
i:
	B = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	if d != B {
		goto c
	}
	if l2 == 2 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	if l2 == q {
		goto d
	}
	if q != 2 {
		goto c
	}
d:
	r = f
	goto j
c:
	f = f + 36
	l = l + 1
	goto h
k:
	return 0
l:
	w = t
	goto m
}
func Fn971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, e, f, g, d, h i
	var k, l, n, o, q, r, s, t j
	c = l3 + 64
	b = Fn3730(m, c, 531317, 2827)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 531317, 2830, 167755)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	Fn863(m, l0, 80, 524303, d, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = k
	l = *J(p.Add(a, v(u(l0))+224))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0+280)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0+272)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0+264)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0+232)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0+240)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = s
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0+248)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = t
	if l3 == 0 {
		goto c
	}
	base.MemoryCopy(m, b+64, l2, l3)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = b
	return c
a:
	return 0
}
func Fn1474(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, g, h, b, x, y, z, j, k, l, n, c, o, A, q, d i
	var e, f, r, s, t, B i
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if base.B2i32(w == 0) != 0 {
		g = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = g
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = g
		return 1
	}
	h = *I(p.Add(a, u(l1)))
	b = *I(p.Add(a, v(u(l1))+4))
	if l1 == l0 {
		goto a
	}
	x = Fn1370(m, l0, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		goto c
	}
	return 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	j = *I(p.Add(a, u(l0)))
	k = b + -1
	l = 2
	n = k << (uint(l) % 32)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h+n)), 0, 4)))
	o = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(j+n)), 0, 4))) = i(u(c) >> (uint(o) % 32))
	A = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = A - base.B2i32(c == o)
	q = b<<(uint(l)%32) + -8
	d = k
	e = j + q
	f = h + q
	r = c
d:
	if d < 1 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = r<<31 | i(u(s)>>1)
	t = -4
	d = d + -1
	e = e + t
	f = f + t
	r = s
	goto d
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = z
	goto a
b:
	return 0
e:
	B = *I(p.Add(a, v(u(l0))+4))
	if B != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
f:
	return 1
}
func Fn2680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, aj, aO, d, aP, N, aQ, O, ak, aR, al, r, e, f, g, s i
	var t, P, w, Q, x, R, am, S, T, h, o, U, aS, aT, an, aU i
	var aV, aW, V, aX, ao, aY, ap, aq, y, z, A, C, D, ar, E, as i
	var at, au, av, k, W, j, X, aZ, a0, a1, a2, a3, Y, Z, aa, ab i
	var a4, aw, ax, F, G, H, J, K, ay, az, L, aA, aB, aC, aD, l i
	var ac, c, ad, a5, a6, a7, a8, a9, ae, af, ag, n, ah, ba, bb, bc i
	var bd, be, aE, bf, aF, bg, aG, aH, q, aI, aJ, aK, aL, aM, bh, bi i
	var ai, bj, aN i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	aj = Fn2814(m, l0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if 1 <= aj {
		goto f
	}
	aL = 2423
	aM = 130
g:
	Fn2571(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	Fn2573(m, 523884, aL, 27240)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	ai = 0
	Fn2574(m, 6, aM, ai, ai)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	aN = ai
h:
	return aN
f:
	d = aj << 3
	if l0 != 0 {
		goto i
	}
	N = 0
j:
	if N != 0 {
		goto k
	}
	O = 0
l:
	if O == 2 {
		goto m
	}
	ak = 0
n:
	if l3 != 0 {
		goto d
	}
	if u(O+-3) < 4294967294 {
		goto d
	}
	aR = Fn2638(m, l1, d, b)
	a = m.M
	aJ = aR
	aK = 794
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 252, 4))) = ak
	*I(p.Add(a, v(u(b))+248)) = aK
	if -1 < aJ {
		aN = 1
		goto h
	}
	aL = 2504
	aM = 143
	goto g
b:
	return 0
i:
	aP = *I(p.Add(a, u(l0)))
	N = aP
	goto j
k:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 4)))
	O = aQ & 983047
	goto l
m:
	ak = 795
	goto n
d:
	al = -1
	if l1 == 0 {
		q = al
		goto a
	}
	if b == 0 {
		q = al
		goto a
	}
	if d == 128 {
		goto c
	}
	if d == 256 {
		goto c
	}
	if d == 192 {
		goto c
	}
	aI = -2
p:
	aJ = aI
	aK = 793
	goto o
a:
	aI = q
	goto p
c:
	if d != 128 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 4))) = 10
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = 24
	f = 65280
	g = 8
	s = r<<(uint(e)%32) | r&f<<(uint(g)%32) | (i(u(r)>>(uint(g)%32))&f | i(u(r)>>(uint(e)%32)))
	*I(p.Add(a, u(b))) = s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	P = t<<(uint(e)%32) | t&f<<(uint(g)%32) | (i(u(t)>>(uint(g)%32))&f | i(u(t)>>(uint(e)%32)))
	*I(p.Add(a, v(u(b))+4)) = P
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	Q = w<<(uint(e)%32) | w&f<<(uint(g)%32) | (i(u(w)>>(uint(g)%32))&f | i(u(w)>>(uint(e)%32)))
	*I(p.Add(a, v(u(b))+8)) = Q
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	R = x<<(uint(e)%32) | x&f<<(uint(g)%32) | (i(u(x)>>(uint(g)%32))&f | i(u(x)>>(uint(e)%32)))
	*I(p.Add(a, v(u(b))+12)) = R
	if d != 128 {
		goto r
	}
	am = s
	S = 9479440
	T = -160
s:
	h = b + T
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h+172)), 0, 4)))
	U = 1020
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>14)&U)), 9475347, 1))))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>6)&U)), 9476370, 1))))
	an = 16
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(o&255<<2)), 9477393, 1))))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>22)&U)), 9478416, 1))))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	V = aS<<24 ^ am ^ aT<<(uint(an)%32) ^ aU<<8 ^ aV ^ aW
	*I(p.Add(a, base.MemoryEA(m, v(u(h+176)), 0, 4))) = V
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(h+164)), 0, 4)))
	ao = aX ^ V
	*I(p.Add(a, base.MemoryEA(m, v(u(h+180)), 0, 4))) = ao
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(h+168)), 0, 4)))
	ap = aY ^ ao
	*I(p.Add(a, base.MemoryEA(m, v(u(h+184)), 0, 4))) = ap
	*I(p.Add(a, base.MemoryEA(m, v(u(h+188)), 0, 4))) = ap ^ o
	aq = T + an
	if aq != 0 {
		am = V
		S = S + 4
		T = aq
		goto s
	}
t:
	q = 0
	goto a
q:
	if d == 192 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 4))) = 12
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 4))) = 14
	goto e
r:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	z = 24
	A = 65280
	C = 8
	*I(p.Add(a, v(u(b))+16)) = y<<(uint(z)%32) | y&A<<(uint(C)%32) | (i(u(y)>>(uint(C)%32))&A | i(u(y)>>(uint(z)%32)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	ar = D<<(uint(z)%32) | D&A<<(uint(C)%32) | (i(u(D)>>(uint(C)%32))&A | i(u(D)>>(uint(z)%32)))
	*I(p.Add(a, v(u(b))+20)) = ar
	if d != 192 {
		goto u
	}
	E = -168
	as = s
	at = R
	au = P
	av = Q
	k = ar
	W = 9479440
v:
	j = b + E
	X = 1020
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(k)>>14)&X)), 9475347, 1))))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(k)>>6)&X)), 9476370, 1))))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k&255<<2)), 9477393, 1))))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(k)>>22)&X)), 9478416, 1))))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	Y = aZ<<24 ^ as ^ a0<<16 ^ a1<<8 ^ a2 ^ a3
	*I(p.Add(a, base.MemoryEA(m, v(u(j+192)), 0, 4))) = Y
	Z = au ^ Y
	*I(p.Add(a, base.MemoryEA(m, v(u(j+196)), 0, 4))) = Z
	aa = av ^ Z
	*I(p.Add(a, base.MemoryEA(m, v(u(j+200)), 0, 4))) = aa
	ab = at ^ aa
	*I(p.Add(a, base.MemoryEA(m, v(u(j+204)), 0, 4))) = ab
	if E == 0 {
		goto t
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(j+184)), 0, 4)))
	aw = a4 ^ ab
	*I(p.Add(a, base.MemoryEA(m, v(u(j+208)), 0, 4))) = aw
	ax = aw ^ k
	*I(p.Add(a, base.MemoryEA(m, v(u(j+212)), 0, 4))) = ax
	E = E + 24
	as = Y
	at = ab
	au = Z
	av = aa
	k = ax
	W = W + 4
	goto v
u:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	G = 24
	H = 65280
	J = 8
	*I(p.Add(a, v(u(b))+24)) = F<<(uint(G)%32) | F&H<<(uint(J)%32) | (i(u(F)>>(uint(J)%32))&H | i(u(F)>>(uint(G)%32)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	ay = K<<(uint(G)%32) | K&H<<(uint(J)%32) | (i(u(K)>>(uint(J)%32))&H | i(u(K)>>(uint(G)%32)))
	*I(p.Add(a, v(u(b))+28)) = ay
	az = 0
	if d != 256 {
		q = az
		goto a
	}
	L = -192
	aA = s
	aB = R
	aC = P
	aD = Q
	l = ay
	ac = 9479440
w:
	c = b + L
	ad = 1020
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>14)&ad)), 9475347, 1))))
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>6)&ad)), 9476370, 1))))
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l&255<<2)), 9477393, 1))))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>22)&ad)), 9478416, 1))))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ae = a5<<24 ^ aA ^ a6<<16 ^ a7<<8 ^ a8 ^ a9
	*I(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 4))) = ae
	af = aC ^ ae
	*I(p.Add(a, base.MemoryEA(m, v(u(c+228)), 0, 4))) = af
	ag = aD ^ af
	*I(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 4))) = ag
	n = aB ^ ag
	*I(p.Add(a, base.MemoryEA(m, v(u(c+236)), 0, 4))) = n
	if L == 0 {
		q = az
		goto a
	}
	ah = 1020
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>22)&ah)), 9475347, 1))))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 4)))
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>14)&ah)), 9476370, 1))))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>6)&ah)), 9477393, 1))))
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(n&255<<2)), 9478416, 1))))
	aE = ba<<24 ^ bb ^ bc<<16 ^ bd<<8 ^ be
	*I(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 4))) = aE
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(c+212)), 0, 4)))
	aF = bf ^ aE
	*I(p.Add(a, base.MemoryEA(m, v(u(c+244)), 0, 4))) = aF
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 4)))
	aG = bg ^ aF
	*I(p.Add(a, base.MemoryEA(m, v(u(c+248)), 0, 4))) = aG
	aH = aG ^ l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+252)), 0, 4))) = aH
	L = L + 32
	aA = ae
	aB = n
	aC = af
	aD = ag
	l = aH
	ac = ac + 4
	goto w
}
func Fn2762(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, l, n, f, o, q, d, r, s, t, g, w, x, e, y i
	var z, A, B, h, C, j, D, E, F, k i
	if l1 != 0 {
		goto b
	}
	b = 123788
c:
	c = Fn4367(m, l0, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if n != 0 {
		goto e
	}
d:
	f = 0
	o = Fn2759(m, l0, b, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return o
b:
	b = 141144
	goto c
e:
	d = Fn4413(m, l0, b, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 528027, 543, 423149)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 6, 210, g, g)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return 0
	}
a:
	return 0
f:
	x = *I(p.Add(a, u(c)))
	e = Fn4416(m, d, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn4415(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 528027, 549, 423149)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 6, 524303, h, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
g:
	j = 0
	D = Fn2760(m, l0, e, j, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		k = 1
		goto h
	}
	Fn4415(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = 0
h:
	return k
}
func Fn2772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, w, d, h, x, y, j, z, e, k, l, A, f, C, n, o i
	var D, g, q, E, r, F, s, G, H, J, K, t, c i
	b = 0
	w = m.G0
	d = w - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if h != 0 {
		g = h
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if x == 0 {
		c = b
		goto a
	}
	y = *I(p.Add(a, u(l2)))
	j = Fn3537(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(l2))+12))
	k = 58
	l = Fn9470(m, e, k)
	a = m.M
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if A == k {
		goto d
	}
	f = 0
e:
	if f != 0 {
		goto f
	}
	C = Fn9478(m, e)
	a = m.M
	n = C
g:
	if j == 0 {
		c = b
		goto a
	}
	o = Fn3542(m, j, e, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if o == 0 {
		c = b
		goto a
	}
	g = o
c:
	if 8388607 < u(g) {
		c = b
		goto a
	}
	q = *I(p.Add(a, v(u(l2))+4))
	if u(q+-256) < 4294967041 {
		c = b
		goto a
	}
	if l0 != 0 {
		s = l0
		goto h
	}
	E = *I(p.Add(a, u(l2)))
	r = Fn2755(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if r == 0 {
		c = b
		goto a
	}
	s = r
h:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	H = Fn4395(m, s, g<<8+q, G, l1, d+12)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *I(p.Add(a, v(u(d))+12))
	if H != 0 {
		goto i
	}
	t = 0
j:
	c = t
a:
	m.G0 = d + 16
	return c
b:
	return 0
f:
	n = f - e
	goto g
d:
	f = l
	goto e
i:
	t = K
	goto j
}
func Fn2926(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, k, l, e, n, f, c, o, q, r, s, g, t, w, x i
	var y, z, h, A, B, j i
	_ = q
	d = 0
	if l0 == d {
		j = d
		goto c
	}
	b = Fn3731(m, 8, 531533, 30)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	e = *I(p.Add(a, u(l0)))
	if e != 0 {
		goto e
	}
	f = 0
f:
	c = m.T0[l].(func(*base.Module, i) i)(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	if c == 0 {
		goto g
	}
	q = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4))), base.Ui32(i(1))))
	*I(p.Add(a, u(b))) = l0
	j = b
c:
	return j
b:
	Fn3734(m, b, 531533, 37)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
d:
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 531533, 34, 41838)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 6, 524294, h, h)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto b
	}
a:
	return 0
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	f = n
	goto f
g:
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 531533, 34, 41838)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 6, 524294, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	m.T0[w].(func(*base.Module, i))(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3153(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, b, e, f, q, g, r, c, h, j, l, L, s, t, N, O i
	var P, w, x, Q, y, R, z, S, T, A, U, V, W, B, C, D i
	var E, X, F, Y, n, d, G, H, o, Z, aa, ab, J i
	K = m.G0
	b = K - 144
	m.G0 = b
	e = l1
	f = 1
j:
	if e == 0 {
		o = f
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if q == 0 {
		o = f
		goto b
	}
	base.MemoryFill(m, b+40, i(0), i(104))
	base.MemoryFill(m, b+4, i(0), i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = q
	*I(p.Add(a, u(b))) = 1
	g = 9497504
	r = 0
	c = r
	h = r
k:
	if 1640 == c {
		goto c
	}
	J = c + i(k[3])
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[4]))), 0, 4)))
	l = -1
	L = base.B2i32(j == l)
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[5]))), 0, 4)))
	if L == base.B2i32(s != l) {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[6]))), 0, 4)))
	if t == -1 {
		goto l
	}
	N = *I(p.Add(a, v(u(b))+12))
	if N&t == 0 {
		goto a
	}
l:
	if j == l {
		goto d
	}
	O = *I(p.Add(a, v(u(b))+4))
	if O == j {
		goto d
	}
	P = *I(p.Add(a, v(u(b))+8))
	if P != s {
		goto a
	}
d:
	w = g + h*40
	x = *I(p.Add(a, v(u(b))+16))
	if x == 0 {
		goto m
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[7]))), 0, 4)))
	if x != Q {
		goto a
	}
	n = w
e:
	d = n
f:
	if d == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = e
	*I(p.Add(a, v(u(b))+64)) = l0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, v(u(b))+44)) = G
	if G != 1 {
		goto g
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	if H != 0 {
		goto n
	}
g:
	o = -2
b:
	m.G0 = b + 144
	return o
n:
	Z = m.T0[H].(func(*base.Module, i, i, i) i)(m, 0, d, b+40)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto h
	}
	Fn3146(m, b+40)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto h
	}
	e = e + 20
	f = Z
	goto j
c:
	d = 0
	goto f
o:
	n = g + c
	goto e
a:
	c = c + 40
	h = h + 1
	goto k
m:
	y = *I(p.Add(a, v(u(b))+20))
	if y == 0 {
		goto p
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	switch R {
	case 0, 2:
		goto q
	default:
		goto a
	}
p:
	D = *I(p.Add(a, v(u(b))+28))
	if D == 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if E == 0 {
		goto r
	}
	X = *I(p.Add(a, u(b)))
	if X != E {
		goto a
	}
r:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[8]))), 0, 4)))
	if F == 0 {
		goto o
	}
	Y = Fn3764(m, D, F)
	a = m.M
	if Y == 0 {
		n = w
		goto e
	}
	goto a
q:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[9]))), 0, 4)))
	if z == 0 {
		goto i
	}
	S = Fn3764(m, y, z)
	a = m.M
	if S != 0 {
		goto i
	}
	T = *I(p.Add(a, v(u(b))+20))
	B = T
	C = 0
s:
	*I(p.Add(a, v(u(b))+24)) = C
	*I(p.Add(a, v(u(b))+20)) = B
	d = g + c
	goto f
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[10]))), 0, 4)))
	if A == 0 {
		goto a
	}
	U = *I(p.Add(a, v(u(b))+24))
	V = Fn3764(m, U, A)
	a = m.M
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(b))+24))
	B = 0
	C = W
	goto s
h:
	return 0
}
func Fn3897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, n, c, e, o, h, j, q, b, r, s, t, w, x, y, f i
	var k, z, A, l, B, C, d i
	_ = x
	g = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	e = Fn3936(m, l0, l1, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e != 0 {
		b = e
		goto d
	}
	h = 0
	j = Fn3939(m, l0, l1, h, l2, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if j == 0 {
		d = g
		goto b
	}
	b = j
d:
	r = Fn3951(m, b, 1, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b
	if e == 0 {
		goto e
	}
	d = b
b:
	m.G0 = c + 16
	return d
a:
	return 0
c:
	Fn3930(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = 0
	goto b
e:
	t = Fn3945(m, b, c+12, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	x = Fn3929(m, b, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
f:
	f = *I(p.Add(a, v(u(c))+12))
	if f == b {
		d = f
		goto b
	}
	k = 0
	z = Fn3951(m, f, 1, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(c))+12))
	if z != 0 {
		d = l
		goto b
	}
	Fn3930(m, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = k
	goto b
}
func Fn5112(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var t, d, w, j, e, a, x, k, f, l, n, o, g, q, r, y i
	var z, s, A, C, h i
	t = m.G0
	d = t - 80
	m.G0 = d
	if l1 == 0 {
		goto b
	}
	w = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 8, 4)))
	j = 0
	e = j
	a = j
e:
	x = *I(p.Add(c, u(l1)))
	if x <= e {
		goto f
	}
	k = i(*B(p.Add(c, base.MemoryEA(m, v(u(w+e)), 0, 1))))
	if k&255 == 127 {
		g = 46
		goto c
	}
	f = base.I32_extend8_s(k)
	if 31 < f {
		g = f
		goto c
	}
	l = 10
	if f == l {
		goto g
	}
	n = 46
h:
	if f == 13 {
		goto i
	}
	o = n
j:
	g = o
c:
	*B(p.Add(c, base.MemoryEA(m, v(u(d+a)), 0, 1))) = b(g)
	q = a + 1
	if 79 <= a {
		goto k
	}
	s = q
l:
	e = e + 1
	a = s
	goto e
a:
	m.G0 = d + 80
	return h
b:
	h = 0
	goto a
f:
	if a < 1 {
		goto m
	}
	A = Fn1274(m, l0, d, a)
	c = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	if A < 1 {
		goto b
	}
m:
	h = 1
	goto a
g:
	n = l
	goto h
i:
	o = 13
	goto j
k:
	r = 0
	y = Fn1274(m, l0, d, q)
	c = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if y < 1 {
		h = r
		goto a
	}
	s = r
	goto l
d:
	return 0
}
func Fn5443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, D, b, o, E, q, r, j, k, F, G, H, f, s, J i
	var t, w, K, d, x, L, y, z, l, n, N, O, P, g, A, Q i
	var B, C, R, S, e i
	h = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 200, 4)))
	if c == h {
		C = h
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if D == 0 {
		w = h
		goto f
	}
	b = 0
g:
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		goto i
	}
	q = -1
j:
	if q <= b {
		w = b
		goto f
	}
	r = 2
	j = *I(p.Add(a, v(u(c))+4))
	k = 0
	if j == k {
		f = k
		goto b
	}
	if b < 0 {
		f = k
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if F <= b {
		f = 0
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+b<<2)), 0, 4)))
	f = H
b:
	s = Fn4149(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	if s == l0 {
		e = r
		goto a
	}
	t = b + 1
	if l2&16 == 0 {
		b = t
		goto g
	}
	if s != 910 {
		b = t
		goto g
	}
	e = r
a:
	return e
e:
	if l2&8 != 0 {
		goto k
	}
	return 3
f:
	K = *I(p.Add(a, u(c)))
	if K == 0 {
		C = w
		goto e
	}
	d = 0
h:
	x = *I(p.Add(a, u(c)))
	if x != 0 {
		goto l
	}
	y = -1
m:
	if d < y {
		goto n
	}
	return 2
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = E
	goto j
c:
	return 0
n:
	z = 1
	l = *I(p.Add(a, u(c)))
	n = 0
	if l == n {
		g = n
		goto d
	}
	if d < 0 {
		g = n
		goto d
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if N <= d {
		g = 0
		goto d
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+d<<2)), 0, 4)))
	g = P
d:
	A = Fn4149(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if A == l0 {
		e = z
		goto a
	}
	B = d + 1
	if l2&16 == 0 {
		d = B
		goto h
	}
	if A != 910 {
		d = B
		goto h
	}
	e = z
	goto a
l:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	y = L
	goto m
k:
	R = Fn5446(m, C, l1, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	e = R
	goto a
}
func Fn8029(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, k, c, l, n, o, q, r, s, t, w i
	var x, y j
	d = m.G0
	b = d - 32
	m.G0 = b
	e = base.AtomicLoad32_8u(m, i(0), i(17640044))
	if e&1 != 0 {
		goto b
	}
	f = Fn8947(m, 17640044)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	Fn8949(m, 17640044)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 14761784
	*I(p.Add(a, v(u(b))+8)) = l1
	Fn7996(m, b+20, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = Fn7936(m, l0, b+20)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < s {
		goto d
	}
	t = *I(p.Add(a, v(u(b))+20))
	w = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, t, w&2147483647)
	a = m.M
d:
	y = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = y
	*I(p.Add(a, u(c))) = 9686128
	m.G0 = b + 32
	return c
a:
	return 0
c:
	n = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < o {
		goto e
	}
	q = *I(p.Add(a, v(u(b))+20))
	r = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, q, r&2147483647)
	a = m.M
e:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto a
}
func Fn8316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var j, f, k, w, c, x, y, l, z, d, n, g, o, q, h, A i
	var C, D, E, F, r, e, s, t i
	j = l5
	f = l6
	k = 0
	w = m.G0
	c = w - 112
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 111, 1))) = b(k)
	*B(p.Add(a, v(u(c))+110)) = b(f)
	*B(p.Add(a, v(u(c))+109)) = b(j)
	x = 37
	*B(p.Add(a, v(u(c))+108)) = b(x)
	if f == k {
		goto c
	}
	*B(p.Add(a, v(u(c))+110)) = b(j)
	*B(p.Add(a, v(u(c))+109)) = b(f)
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = Fn9586(m, c, 100, c+108, l4, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l == 0 {
		t = l1
		goto d
	}
	d = l1
	n = l
	g = c
e:
	o = 0
	if d == o {
		e = o
		goto b
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if h == A {
		goto f
	}
	*I(p.Add(a, v(u(d))+24)) = h + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(q)
	e = d
b:
	s = n + -1
	if s != 0 {
		d = e
		n = s
		g = g + 1
		goto e
	}
	t = e
d:
	m.G0 = c + 112
	return t
a:
	return 0
f:
	C = *I(p.Add(a, u(d)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 52, 4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, d, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto g
	}
	r = d
h:
	e = r
	goto b
g:
	r = 0
	goto h
}
func Fn8595(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, o, c, g, h, j, l, n i
	d = l0 + 416
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	if e == 0 {
	} else {
		b = e
		for {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			*I(p.Add(a, v(u(l0))+v(k[11]))) = f
			if b == d {
				c = f
			} else {
				Fn9058(m, b)
				a = m.M
				o = *I(p.Add(a, v(u(l0))+v(k[11])))
				c = o
			}
			if c != 0 {
				b = c
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, v(u(l0))+v(k[11]))) = d
	*J(p.Add(a, v(u(l0))+416)) = 0
	g = *I(p.Add(a, v(u(l0))+360))
	if g == l0+372 {
	} else {
		Fn9058(m, g)
		a = m.M
	}
	h = *I(p.Add(a, v(u(l0))+332))
	if h == l0+344 {
	} else {
		Fn9058(m, h)
		a = m.M
	}
	j = *I(p.Add(a, v(u(l0))+288))
	if j == l0+300 {
	} else {
		Fn9058(m, j)
		a = m.M
	}
	l = *I(p.Add(a, v(u(l0))+148))
	if l == l0+160 {
	} else {
		Fn9058(m, l)
		a = m.M
	}
	n = *I(p.Add(a, v(u(l0))+8))
	if n == l0+20 {
	} else {
		Fn9058(m, n)
		a = m.M
	}
	return l0
}
func Fn9195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, c i
	a = Fn9139(m, l0, l1, l2, l3)
	b = m.M
	if a != 0 {
		c = m.G1
		*I(p.Add(b, base.MemoryEA(m, v(u(c+28)), 0, 4))) = a
		return -1
	}
	return 0
}
func Fn9341(m *base.Module, l0 int32) {
	a := m.M
	var r, e, s, f, c, t, g, w, x, h, b, k, l, n, o, d i
	var y, q, z i
	if u(l0+-32) < 3 {
		goto a
	}
	if u(l0+-65) < 4294967232 {
		goto a
	}
	r = m.G1
	e = r + 376
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = l0 + -1
	c = s + i(u(f)>>5)<<2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	g = i(1) << (uint(f) % 32)
	if t&g == 0 {
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	*I(p.Add(a, v(u(c))+116)) = i(j(w) | j(g))
	return
a:
	return
e:
	Fn9340(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	h = *I(p.Add(a, u(e)))
c:
	b = 1
f:
	if u(b+-32) < 3 {
		goto d
	}
	k = b + -1
	l = i(u(k)>>5) << 2
	n = h + 116 + l
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	d = i(1) << (uint(k) % 32)
	if o&d == 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h+108+l)), 0, 4)))
	if y&d == 0 {
		goto g
	}
d:
	q = b + 1
	if q != 65 {
		b = q
		goto f
	}
	goto a
b:
	return
g:
	*I(p.Add(a, u(n))) = o & i(j(d)^j(i(-1)))
	Fn9340(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn9559(m *base.Module, l0 int32, l1 int32) int32 {
	var c u
	a := m.M
	var e, S, y, l, z, T, V, W, X, Y, Z, A, f, aa, B, n i
	var C, D, o, ab, E, ac, ad, ae, af, b, ag, F, ah, ai, aj, ak i
	var g, G, H, q, K, r, L, N, O, d, al, am, s, an, h, ao i
	var P, t, k i
	var ap, aq, w, Q, x, R j
	_, _, _, _, _ = W, Z, ad, ag, am
h:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch e&2147483647 + -2147483646 {
	case 0:
		y = 6
		goto e
	case 1:
		goto i
	default:
	}
	S = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(e), base.Ui32(e+1)))
	if S != e {
		goto h
	}
	l = 0
j:
	if l != 10 {
		k = l
		goto b
	}
	z = -100
k:
	T = *I(p.Add(a, u(l0)))
	if T == 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if V != 0 {
		goto a
	}
	W = base.AtomicFence(m)
	X = *I(p.Add(a, u(l0)))
	if X == 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(l0))+4))
	if Y != 0 {
		goto a
	}
	Z = base.AtomicFence(m)
	A = z + 2
	if A != 0 {
		z = A
		goto k
	}
a:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	f = *I(p.Add(a, u(l0)))
	switch f&2147483647 + -2147483646 {
	case 0:
		B = 6
		goto f
	case 1:
		goto l
	default:
	}
	aa = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(f), base.Ui32(f+1)))
	if aa != f {
		goto a
	}
	n = 0
m:
	if n != 10 {
		k = n
		goto b
	}
n:
	C = *I(p.Add(a, u(l0)))
	D = 2147483647
	if C&D != D {
		goto c
	}
o:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ab = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(o), base.Ui32(o+1)))
	if o != ab {
		goto o
	}
	E = -1
	ac = 0
	ad = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(C), base.Ui32(E)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	af = m.G0
	b = af - 32
	m.G0 = b
	ag = Fn9566(m, 1, b+12)
	a = m.M
	if l1 != 0 {
		goto p
	}
	R = -1
q:
	q = 0
	if ae^128 != 0 {
		goto r
	}
	K = q
s:
	r = Fn9367(m, l0, K, E, R)
	a = m.M
	L = q - r
	if r&-17 != -27 {
		goto t
	}
	N = L
u:
	if r != -73 {
		goto v
	}
	O = L
w:
	d = O
d:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	am = Fn9566(m, al, 0)
	a = m.M
	m.G0 = b + 32
x:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	s = *I(p.Add(a, v(u(l0))+4))
	an = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(s), base.Ui32(s+-1)))
	if s != an {
		goto x
	}
	if d == 0 {
		goto c
	}
	if d != 27 {
		k = d
		goto b
	}
c:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	h = *I(p.Add(a, u(l0)))
	switch h&2147483647 + -2147483646 {
	case 0:
		P = 6
		goto g
	case 1:
		goto y
	default:
	}
	ao = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(h), base.Ui32(h+1)))
	if ao != h {
		goto c
	}
	t = 0
z:
	if t == 10 {
		goto n
	}
	k = t
b:
	return k
e:
	l = y
	goto j
i:
	y = 10
	goto e
f:
	n = B
	goto m
l:
	B = 10
	goto f
p:
	F = 28
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if 999999999 < u(ah) {
		d = F
		goto d
	}
	ai = Fn9092(m, ac, b+16)
	a = m.M
	if ai != 0 {
		d = F
		goto d
	}
	ap = *J(p.Add(a, u(l1)))
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	w = ap - aq
	*J(p.Add(a, v(u(b))+16)) = w
	aj = *I(p.Add(a, v(u(l1))+8))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	g = aj - ak
	*I(p.Add(a, v(u(b))+24)) = g
	if -1 < g {
		H = g
		x = w
		goto A
	}
	G = g + 1000000000
	*I(p.Add(a, v(u(b))+24)) = G
	Q = w + -1
	*J(p.Add(a, v(u(b))+16)) = Q
	H = G
	x = Q
A:
	if !(0 <= x) {
		d = 73
		goto d
	}
	R = x*1000000000 + base.I64_extend_i32_s(H)
	goto q
r:
	K = 128
	goto s
t:
	N = q
	goto u
v:
	O = N
	goto w
g:
	t = P
	goto z
y:
	P = 10
	goto g
}
func Fn9585(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, k, l, c, r, s, e, t, f, g, w, x, n, o, y, z i
	var A, h, j, q, B, C, a i
	b = 53
	k = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 28, 4)))
	l = *I(p.Add(d, v(u(l0))+24))
	c = 7
	r = base.I32_rem_u_s(l+6, c)
	s = base.I32_div_u_s(k-r+c, c)
	e = l - k
	t = base.I32_rem_u_s(e+369, c)
	f = s + base.B2i32(u(t) < 3)
	if f == b {
		goto d
	}
	if f != 0 {
		a = f
		goto a
	}
	g = 52
	w = base.I32_rem_u_s(e+6, i(7))
	switch w + -4 {
	case 0:
		goto b
	case 1:
		goto e
	default:
		a = g
	}
a:
	return a
d:
	A = base.I32_rem_u_s(e+371, i(7))
	switch A + -3 {
	case 0:
		goto f
	case 1:
		a = b
		goto a
	default:
	}
c:
	a = 1
	goto a
b:
	return 53
e:
	x = *I(p.Add(d, v(u(l0))+20))
	n = base.I32_rem_s(x, i(400))
	if n&3 != 1 {
		a = g
		goto a
	}
	o = (n + 1899) & 65535
	y = base.I32_rem_u_s(o, i(400))
	z = base.I32_rem_u_s(o, i(100))
	if z != 0 {
		goto b
	}
	if y != 0 {
		a = g
		goto a
	}
	goto b
f:
	h = *I(p.Add(d, v(u(l0))+20))
	if 2147481747 < h {
		goto g
	}
	j = h
h:
	if j&3 != 0 {
		goto c
	}
	q = j + 1900
	B = base.I32_rem_s(q, i(400))
	C = base.I32_rem_s(q, i(100))
	if C != 0 {
		a = b
		goto a
	}
	if B == 0 {
		a = b
		goto a
	}
	goto c
g:
	j = h + -2000
	goto h
}
func Fn9917(m *base.Module, l0 int32) int64 {
	a := m.M
	var k, c, l, n, o, q, d, r, s, t, w, e, x, y, z, f i
	var A, C, D, E, F, G, H, J, K, g i
	var L, N, h j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 132, 4)))
	L = m.T0[n].(func(*base.Module, i) j)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = m.G1
	d = q + 384
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8964, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 72, 4)))
	if t != 3 {
		goto b
	}
	w = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(w)
	return 0
a:
	return 0
b:
	e = *I(p.Add(a, v(u(l0))+116))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 106, 1))))
	if y == 0 {
		z = 0
		*B(p.Add(a, v(u(l0))+106)) = b(z)
		return L
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 132, 4)))
	N = m.T0[C].(func(*base.Module, i) j)(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, u(d)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8964, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 72, 4)))
	if G == 3 {
		H = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(H)
		return 0
	}
	J = *I(p.Add(a, v(u(l0))+116))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(g)
	if g != 0 {
		goto c
	}
	h = N
d:
	return h
c:
	h = 0
	goto d
}
func Fn10640(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, k, l, e, n, f, g, h, o, q, r, s, t, w, x i
	var y, z, A, j, C, D, E, F, G, H, J i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if d != 0 {
		e = d
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 196, 4)))
	e = l
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = n
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = f
	*I(p.Add(a, v(u(l1))+12)) = f
	g = *I(p.Add(a, v(u(l0))+32))
	if g != 0 {
		goto c
	}
	h = 9767320
d:
	*I(p.Add(a, v(u(l1))+8)) = h
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 308, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, v(u(l1))+20)) = w
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 168, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = z
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	*I(p.Add(a, v(u(l1))+28)) = j
	C = *I(p.Add(a, v(u(l0))+24))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 1688, 1))))
	if D != 1 {
		goto e
	}
	*I(p.Add(a, v(u(l1))+28)) = j & -2
e:
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 208, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 1))) = b(J)
	*I(p.Add(a, v(u(l1))+32)) = G
	return
c:
	h = g
	goto d
a:
	return
}
func Fn10684(m *base.Module, l0 int32) int64 {
	a := m.M
	var at, bN, c, n, bO, bP, O, d, au, bQ, av, aw, t, P, l, f i
	var bR, ax, bS, ay, q, e, az, z, bT, g, aA, Q, h, aB, aC, R i
	var aD, S, aE, T, bU, bV, aF, aG, aH, aI, aJ, bW, r, aK, o, aL i
	var U, aM, V, bX, aN, aO, aP, bY, aQ, A, aR, bZ, W, X, b0, s i
	var aS, Y, aT, aU, aV, aW, aX, aY, aZ, Z, w, E, b1, a0, a1, a2 i
	var b2, aa, a3, a4, a5, a6, C, b3, ab, F, ac, a7, ad, ae, b4, af i
	var a8, a9, ba, bb, bc, bd, be, D, x, bf, bg, b5, b6, bh, bi, G i
	var H, bj, b7, bk, bl, ag, bm, bn, bo, bp, bq, br, ah, bs, b8, bt i
	var ai, bu, y, bv, bw, bx, aj, by, ak, bz, al, b9, ca, am, an, bA i
	var bB, ao, bC, cb, bD, ap, bE, bF, cc, cd i
	var K, bG, ce, aq, bH, ar, as, bI, bJ, L, bK, bL, N, bM, cf j
	_, _, _, _ = bT, b1, b2, cc
	at = 0
	bN = m.G0
	c = bN - 128
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = at
	*I(p.Add(a, v(u(c))+24)) = c + 28
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(at)
	*J(p.Add(a, v(u(c))+8)) = 1
	n = Fn10683(m, l0, c+8)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto s
	}
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	O = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = O
	d = c + 72
	*I(p.Add(a, v(u(c))+88)) = c + 92
	*I(p.Add(a, v(u(c))+80)) = 9
	*B(p.Add(a, v(u(c))+84)) = b(O)
	*J(p.Add(a, v(u(c))+72)) = 1
	au = base.I32_div_s(i(1), i(9))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	av = 8
	aw = 9
	t = base.I32_div_s(bQ+av, aw)
	P = *I(p.Add(a, u(n)))
	l = base.I32_div_s(P+av, aw)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	switch i(2) {
	case 0:
		goto t
	case 1, 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	default:
		q = 0
	}
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	az = f - l
	z = l + au
	bT = base.B2i32(f < z)
	if f < z {
		goto x
	}
	g = O
y:
	if -1 < g+P {
		goto z
	}
	aA = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aA
	*B(p.Add(a, v(u(d))+12)) = b(aA)
	*J(p.Add(a, u(d))) = 1
e:
	if bP != 1 {
		goto A
	}
	H = c + 72
	bj = c + 64
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if b7 != 0 {
		ar = 0
		goto f
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 4)))
	bl = *I(p.Add(a, u(H)))
	if 1 <= bl {
		goto B
	}
	bp = bk
	bH = 0
C:
	*J(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 8))) = bH
	bq = 0
	br = *I(p.Add(a, v(u(H))+4))
	if br < 1 {
		ai = bq
		goto g
	}
	ah = bp
	bs = br + 9
D:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if b8 == 0 {
		goto E
	}
	bu = 1
F:
	bF = bu
G:
	cc = Fn28811(m, n, 30, bF)
	a = m.M
	cd = m.ExcPending
	if cd == 0 {
		cf = *J(p.Add(a, v(u(c))+64))
		m.G0 = c + 128
		return cf
	}
s:
	return 0
t:
	q = 10
	goto b
w:
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	if bS != 0 {
		goto H
	}
	ay = 10
I:
	q = ay
	goto b
v:
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	if bR != 0 {
		goto J
	}
	ax = 0
K:
	q = ax
	goto b
u:
	q = 5
	goto b
J:
	ax = 10
	goto K
H:
	ay = 0
	goto I
z:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	if f < z {
		goto L
	}
	h = au
M:
	if d == n {
		aG = Q
		goto N
	}
	if h < t {
		goto O
	}
	aB = h
P:
	aC = 2
	R = aB<<(uint(aC)%32) + l<<(uint(aC)%32)
	if R < 1 {
		goto Q
	}
	aD = R + Q
	S = R + e + -4
R:
	aE = -4
	T = aD + aE
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = bU
	if u(Q) < u(T) {
		aD = T
		S = S + aE
		goto R
	}
Q:
	bV = i(*B(p.Add(a, v(u(n))+12)))
	*B(p.Add(a, v(u(d))+12)) = b(bV)
	if f < l {
		goto S
	}
	aF = l
T:
	*I(p.Add(a, u(d))) = aF * 9
	aG = e
N:
	if h <= t {
		goto U
	}
	if f < z {
		goto V
	}
	aH = z
W:
	aI = (aH - (l + t)) << 2
	if aI == 0 {
		G = g
		goto h
	}
	aJ = 2
	base.MemoryFill(m, e+l<<(uint(aJ)%32)+t<<(uint(aJ)%32), i(0), aI)
	G = g
h:
	*I(p.Add(a, v(u(d))+4)) = G
	goto e
x:
	g = az * 9
	goto y
L:
	h = az
	goto M
O:
	aB = t
	goto P
S:
	aF = f
	goto T
U:
	bW = *I(p.Add(a, v(u(n))+4))
	if bW <= g {
		G = g
		goto h
	}
	r = h + l
	aK = r<<2 + -4
	o = e + aK
	aL = h * 9
	if g != aL {
		goto X
	}
	U = aG + aK
	if q == 5 {
		goto Y
	}
	if q != 0 {
		goto c
	}
	aM = t - h
	if aM < 1 {
		goto c
	}
	V = U + aM<<2
Z:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if bX != 0 {
		goto i
	}
	aN = V + -4
	if u(aN) <= u(U) {
		goto c
	}
	V = aN
	goto Z
V:
	aH = f
	goto W
d:
	if t <= h {
		goto j
	}
	if u(P+16) < 17 {
		goto aa
	}
	aS = r
ab:
	if g != 0 {
		goto ac
	}
	Y = aS
ad:
	if f <= Y {
		goto j
	}
	aT = 2
	aU = Y << (uint(aT) % 32)
	aV = e + aU
	aW = aV + 4
	aX = f<<(uint(aT)%32) + e
	if u(aX) < u(aW) {
		goto ae
	}
	aY = aX
af:
	aZ = (e^-1-aU+aY)&-4 + 4
	if aZ == 0 {
		goto j
	}
	base.MemoryFill(m, aV, i(0), aZ)
j:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if 999999999 < Z {
		goto ag
	}
	if Z != 0 {
		D = s
		x = g
		goto a
	}
	ad = s
ah:
	if ad == e {
		goto ai
	}
	ae = ad + -4
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if b4 != 0 {
		D = ae
		x = g
		goto a
	}
	ad = ae
	goto ah
aj:
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, u(o))) = b0 + 1
	s = o
	goto d
i:
	if 1 <= r {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 1000000000
	s = o + 4
	goto d
X:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u((aL+(g^-1))<<2+i(k[12]))), 0, 4)))
	A = base.I32_div_s(bY, aQ)
	aR = 10
	bZ = base.I32_div_s(A, aR)
	W = A - bZ*aR
	if q < W {
		goto ak
	}
	if q != 5 {
		X = A
		goto l
	}
	if W != 5 {
		X = A
		goto l
	}
ak:
	X = A + 10
l:
	*I(p.Add(a, u(o))) = (X - W) * aQ
	s = o
	goto d
c:
	if h != 0-l {
		s = o
		goto d
	}
	aP = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aP
	*B(p.Add(a, v(u(d))+12)) = b(aP)
	*J(p.Add(a, u(d))) = 1
	goto e
Y:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	if 599999999 < aO {
		goto i
	}
	if 99999999 < u(aO+-500000000) {
		goto c
	}
	goto i
aa:
	aS = 1
	goto ab
ac:
	Y = r
	goto ad
ae:
	aY = aW
	goto af
a:
	bf = *I(p.Add(a, u(d)))
	bg = base.I32_rem_s(bf, i(9))
	if bg == 0 {
		goto m
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(bg<<2+i(k[12]))), 0, 4)))
	if b5 < b6 {
		goto m
	}
	*I(p.Add(a, u(d))) = bf + 1
m:
	bh = 0
	if bh < x {
		goto al
	}
	bi = bh
am:
	G = bi
	goto h
ag:
	*I(p.Add(a, u(s))) = Z + -1000000000
	w = s + -4
an:
	if u(w) < u(e) {
		goto ao
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	b1 = base.B2i32(999999998 < E)
	if 999999998 < E {
		goto ap
	}
	a0 = 1
aq:
	*I(p.Add(a, u(w))) = a0 + E
	if 999999998 < E {
		w = w + -4
		goto an
	}
	D = w + 0
	x = g
	goto a
ao:
	a1 = l << 2
	a2 = h + -1
	b2 = base.B2i32(r < f)
	if r < f {
		goto ar
	}
	aa = a2
as:
	a3 = 0
	if a3 < aa {
		goto at
	}
	a4 = a3
au:
	a5 = a4 << 2
	a6 = e + a1 + a5
	if 1 <= a5+a1 {
		goto av
	}
	F = a6
aw:
	if r < f {
		goto ax
	}
	ac = a2 * 9
ay:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = 1
	a7 = *I(p.Add(a, u(d)))
	if a7 < f*9 {
		goto az
	}
	D = F
	x = ac
	goto a
ap:
	a0 = -999999999
	goto aq
ar:
	aa = h
	goto as
at:
	a4 = aa
	goto au
av:
	C = a6
aA:
	if u(e+f<<2) <= u(C) {
		goto aB
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(C+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = b3
aB:
	ab = C + -4
	if u(e) < u(ab) {
		C = ab
		goto aA
	}
	F = ab
	goto aw
ax:
	ac = g
	goto ay
az:
	*I(p.Add(a, u(d))) = a7 + 1
	D = F
	x = ac
	goto a
ai:
	af = 0
	*B(p.Add(a, v(u(d))+12)) = b(af)
	*I(p.Add(a, u(d))) = 1
	if af < g {
		goto aC
	}
	a8 = af
aD:
	*I(p.Add(a, v(u(d))+4)) = a8
	if h < 0 {
		goto n
	}
	a9 = 2
	ba = r << (uint(a9) % 32)
	bb = l << (uint(a9) % 32)
	bc = ba - bb
	if u(e-bb+ba) < u(bc) {
		goto aE
	}
	bd = bc
aF:
	be = bd + 4
	if be == 0 {
		goto n
	}
	base.MemoryFill(m, e, i(0), be)
n:
	goto e
aC:
	a8 = g
	goto aD
aE:
	bd = 0
	goto aF
al:
	bi = x
	goto am
A:
	y = c + 72
	bv = c + 64
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	bx = *I(p.Add(a, u(y)))
	if bx < 1 {
		goto aG
	}
	aj = bw
	by = bx + 9
	as = 0
aH:
	if as < -9223372036 {
		goto o
	}
	bI = as * 1000000000
	bJ = j(*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))))
	if bI < bJ|j(-9223372036854775807-1) {
		goto o
	}
	L = bI - bJ
	ak = aj + 4
	bz = by + -9
	if 9 < bz {
		aj = ak
		by = bz
		as = L
		goto aH
	}
	al = i(*B(p.Add(a, v(u(y))+12)))
	if al != 0 {
		am = ak
		an = al
		N = L
		goto p
	}
	if L == j(-9223372036854775807-1) {
		bL = 9223372036854775807
		goto q
	}
	am = ak
	an = al
	N = L
p:
	if an&1 != 0 {
		goto aI
	}
	bM = 0 - N
aJ:
	*J(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 8))) = bM
	bA = 0
	bB = *I(p.Add(a, v(u(y))+4))
	if bB < 1 {
		ap = bA
		goto k
	}
	ao = am
	bC = bB + 9
aK:
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if cb == 0 {
		goto aL
	}
	bE = 1
aM:
	bF = bE
	goto G
g:
	bu = ai
	goto F
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 8))) = ar
	ai = 2
	goto g
B:
	ag = bk
	bm = bl + 9
	K = 0
aN:
	bG = -1
	if 18446744073 < v(K) {
		ar = bG
		goto f
	}
	ce = j(*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))))
	aq = K*1000000000 + ce
	if v(aq) < v(K) {
		ar = bG
		goto f
	}
	bn = ag + 4
	bo = bm + -9
	if 9 < bo {
		ag = bn
		bm = bo
		K = aq
		goto aN
	}
	bp = bn
	bH = aq
	goto C
E:
	bt = bs + -9
	if 9 < bt {
		ah = ah + 4
		bs = bt
		goto D
	}
	ai = bq
	goto g
k:
	bE = ap
	goto aM
aG:
	ca = i(*B(p.Add(a, v(u(y))+12)))
	am = bw
	an = ca
	N = 0
	goto p
q:
	*J(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 8))) = bL
	ap = 2
	goto k
o:
	b9 = i(*B(p.Add(a, v(u(y))+12)))
	if b9 != 0 {
		goto aO
	}
	bK = 9223372036854775807
aP:
	bL = bK
	goto q
aO:
	bK = j(-9223372036854775807 - 1)
	goto aP
aI:
	bM = N
	goto aJ
r:
	ap = bA
	goto k
aL:
	bD = bC + -9
	if 9 < bD {
		ao = ao + 4
		bC = bD
		goto aK
	}
	goto r
	goto r
}
func Fn10904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var Q, c, R, t, e, E, j, w, F, x, y, d, g, z, G, T i
	var U, V, J, W, X, Y, f, l, n, o, q, r, Z, aa, ab, A i
	var C, s, K, D, ac, L, ad, N, O, ae, af, ag, ah, ai, aj, P i
	Q = m.G0
	c = Q - 48
	m.G0 = c
	R = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(R+384)), 0, 4)))
	if l1 == 0 {
		goto f
	}
	e = l1
	E = 5
g:
	j = c + 16
	w = l4 - e
	F = 6
	if e == 0 {
		goto b
	}
	if u(F) < u(w) {
		goto h
	}
	x = w
i:
	if x == 0 {
		o = j
		q = e
		r = j
		goto a
	}
	y = c + 47
	d = j
	g = e
	z = j
j:
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if G < 32 {
		goto c
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 84, 4)))
	if T != 1 {
		goto c
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(G)
	f = d + 1
k:
	if 2 < y-f {
		goto l
	}
	l = z
m:
	n = g + 1
	if u(y) <= u(f) {
		o = f
		q = n
		r = l
		goto a
	}
	if u(n) < u(e+x) {
		d = f
		g = n
		z = l
		goto j
	}
	o = f
	q = n
	r = l
a:
	if u(e+w) <= u(q) {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 3026478
b:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1756, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 52, 4)))
	A = 1366
	C = 0
	s = -40
o:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(k[13]))), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(k[14]))), 0, 4)))
	if A < D {
		goto d
	}
	if K+D <= A {
		goto d
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	L = 2
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+(A-D)<<(uint(L)%32)+C<<(uint(L)%32))), 0, 4)))
	O = ad
p:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8964, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 644, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = ag
	*I(p.Add(a, v(u(c))+8)) = ae
	*I(p.Add(a, u(c))) = 349238
	*I(p.Add(a, v(u(c))+4)) = c + 16
	Fn25222(m, t, 1, 1366, O, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
	P = E
q:
	m.G0 = c + 48
	return P
r:
	ai = Fn10905(m, l0, l3, l4, l5)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto e
	}
	P = ai
	goto q
f:
	if l2 == 0 {
		goto r
	}
	e = l2
	E = 4
	goto g
h:
	x = F
	goto i
c:
	if y-d < 4 {
		o = d
		q = g
		r = z
		goto a
	}
	U = 30812
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(U)
	V = i(*B(p.Add(a, u(g))))
	J = 4
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(V)>>(uint(J)%32)))), 10836856, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(W)
	X = i(*B(p.Add(a, u(g))))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X&15+i(k[15]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(Y)
	f = d + J
	goto k
l:
	l = f
	goto m
n:
	Z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(Z)
	goto b
s:
	O = 433701
	goto p
d:
	N = s + 4
	if N != 0 {
		C = K + C
		s = N
		goto o
	}
	goto s
e:
	return 0
}
func Fn11470(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, d, k, l, n, c, e, f, o, q i
	var r, s, t, w j
	g = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = *I(p.Add(a, v(u(l1))+4))
	if u(h-d) < 184 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = d + 184
	c = d
b:
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9766920
	e = 4
	base.MemoryCopy(m, c+e, l0+e, i(140))
	*I(p.Add(a, u(c))) = 9767332
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = r
	f = 152
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 4))) = o
	*I(p.Add(a, u(c))) = 9778120
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 8))) = s
	*I(p.Add(a, u(c))) = 9778520
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 1))) = b(q)
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 8)))
	*J(p.Add(a, v(u(c))+164)) = t
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 8)))
	*J(p.Add(a, v(u(c))+172)) = w
c:
	return c
a:
	k = Fn52150(m, l1, 184)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		c = k
		goto b
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn12012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, b, d, e, f, t, c, g, h, w, x, k, y, l, n, o i
	var z, A, q, B, C, r i
	var D j
	s = m.G0
	b = s - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = *I(p.Add(a, u(l1)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if f == 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+116))
	c = t
	g = f << 2
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	*I(p.Add(a, v(u(b))+8)) = e
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 304, 4)))
	D = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = D
	k = m.T0[x].(func(*base.Module, i, i, i) i)(m, h, b, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*I(p.Add(a, u(c))) = k
	if k == 0 {
		goto e
	}
	l = g + -4
	if l == 0 {
		goto a
	}
	c = c + 4
	g = l
	goto d
c:
	m.G0 = b + 16
	return r
a:
	n = 1
	o = l0 + d>>(uint(n)%32)
	if d&n == 0 {
		q = e
		goto f
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+e)), 0, 4)))
	q = A
f:
	B = m.T0[q].(func(*base.Module, i, i) i)(m, o, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	r = B
	goto c
e:
	r = 0
	goto c
b:
	return 0
}
func Fn12104(m *base.Module, l0 int32) {
	a := m.M
	var g, d, h, x, j, k, y, z, l, A, C, n, D, E, o, F i
	var e, G, q, H, f, r, s, t, w, J, c, K, L, N, O, P i
	var Q, R, S, T i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 1))))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 104, 1))))
	if u(j) < u(h) {
		goto c
	}
	k = j
d:
	*B(p.Add(a, v(u(l0))+104)) = b(k)
	y = *I(p.Add(a, u(d)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 208, 4)))
	l = m.T0[z].(func(*base.Module, i) i)(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+116))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 208, 4)))
	o = m.T0[E].(func(*base.Module, i) i)(m, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if u(o) < u(l) {
		goto e
	}
	e = o
f:
	G = i(*B(p.Add(a, v(u(l0))+104)))
	q = 0
	H = i(*B(p.Add(a, v(u(l0))+107)))
	f = 1
	r = e + base.B2i32(G != q) + base.B2i32(e != q)&(H^f)
	if u(f) < u(r) {
		goto g
	}
	s = f
h:
	*I(p.Add(a, v(u(l0))+80)) = s
	t = *I(p.Add(a, v(u(l0))+116))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 107, 1))))
	if J != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	if K != 1 {
		goto a
	}
	L = *I(p.Add(a, v(u(w))+80))
	N = *I(p.Add(a, v(u(c))+80))
	if u(N) < u(L) {
		goto a
	}
	O = i(*B(p.Add(a, v(u(c))+104)))
	P = *I(p.Add(a, u(c)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 208, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if O != R {
		goto a
	}
	T = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, v(u(l0))+80)) = T + 1
a:
	return
c:
	k = h
	goto d
b:
	return
e:
	e = l
	goto f
g:
	s = r
	goto h
}
func Fn12277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, l, n, o, c, f, q, g, h, d, r, k, s, t, w i
	var x, y, z j
	e = Fn12276(m, l0, l2+base.B2i32(l3 == 0))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if e != 0 {
		goto c
	}
	if l3 != 0 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n+l2)), 0, 1))) = b(o)
e:
	if l2 == 0 {
		goto a
	}
	if l2 == 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	base.MemoryCopy(m, s, l1, l2)
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l3
	*I(p.Add(a, v(u(l0))+4)) = l2
	t = m.G1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+384)), 0, 4)))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 6184, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = z
c:
	return e
b:
	return 0
d:
	if l3 != 4 {
		goto e
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = x
	f = 16
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 4))) = q
	g = 8
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 8))) = y
	h = 20
	d = h
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 4))) = r
	k = d + 4
	if k != 56 {
		d = k
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = c + h
	goto a
}
func Fn12351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, d, c, g, h, r, j, s, t, w, k, e, x, l, y, z i
	var n, A, f, C, D, E, F, G, o i
	q = m.G0
	d = q - 16
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if g != 0 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))))
	if r&6 == 0 {
		goto e
	}
	j = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = j
	f = j
a:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	E = f & base.B2i32(D == 1)
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(E)
	F = *I(p.Add(a, u(c)))
	Fn22960(m, l2, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	o = 0
f:
	m.G0 = d + 16
	return o
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 2
	f = 0
	goto a
d:
	switch g {
	case 0:
		goto g
	case 1:
		goto h
	case 2, 3, 4:
		goto i
	default:
		k = 0
	}
j:
	e = k
c:
	if e != 0 {
		x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		l = *I(p.Add(a, v(u(c))+4))
		*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = l
		f = base.B2i32(l != 2)
		goto a
	}
	y = *I(p.Add(a, v(u(c))+4))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = z
	if y == 2 {
		goto k
	}
	n = 883437
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = n
	Fn52178(m, 1238, 0, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	o = 1
	goto f
g:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))))
	k = base.B2i32(w&6 != 0)
	goto j
h:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))))
	e = base.B2i32(t&6 != 0)
	goto c
i:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))))
	e = base.B2i32(s&3 != 0)
	goto c
k:
	n = 854480
	goto l
b:
	return 0
}
func Fn12397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, k, l, n, d, o i
	var c, e, q j
	_ = g
	f = m.G0
	b = f - 96
	m.G0 = b
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	base.MemoryFill(m, b+32, i(0), i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = e
	base.MemoryCopy(m, l0+40, b, i(96))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8))) = -4616189618054758400
	*J(p.Add(a, v(u(l0))+24)) = 0
	g = Fn12400(m, l0+12, l4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn12401(m, b, l0, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < l {
		goto b
	}
	n = *I(p.Add(a, u(l0)))
	Fn9058(m, n)
	a = m.M
b:
	q = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(l0))) = q
	d = 8
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 4))) = o
	m.G0 = b + 96
	return
a:
	return
}
func Fn13044(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, h, k, l, n, o, q, r, s, t, w, d, x, y i
	var z, A, B, C, D, E, F, G, e, H, J, K, L, N, O, P i
	var b i
	var Q, R j
	c = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 116, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h == 21 {
		b = c
		goto b
	}
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 116, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 2 {
		goto c
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 672, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 52 {
		b = c
		goto b
	}
c:
	d = 0
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 116, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 13 {
		b = d
		goto b
	}
	B = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 664, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 1 {
		b = d
		goto b
	}
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 280, 4)))
	e = m.T0[G].(func(*base.Module, i) i)(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 188, 4)))
	Q = m.T0[K].(func(*base.Module, i) j)(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if Q != 0 {
		goto d
	}
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 188, 4)))
	R = m.T0[O].(func(*base.Module, i) j)(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if R != 0 {
		b = 1
		goto b
	}
d:
	b = 0
b:
	return b
a:
	return 0
}
func Fn13116(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, e, s, g, h, j, b, k, t, w, x, y, d, l, n, z i
	var A, o, q, r, c i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if e&128 != 0 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = s
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	n = 16512
	if e&n != n {
		goto c
	}
	if l&128 == 0 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if z == A {
		c = 1
		goto a
	}
c:
	if l&4096 == 0 {
		goto d
	}
	o = 1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if q < r {
		c = o
		goto a
	}
	if e&4096 != 0 {
		goto d
	}
	if q == r {
		c = o
		goto a
	}
d:
	c = 0
a:
	return c
e:
	g = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if h < j {
		c = g
		goto a
	}
	b = *I(p.Add(a, u(l1)))
	if h != j {
		d = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if k&128 == 0 {
		c = g
		goto a
	}
	if e&16384 == 0 {
		d = b
		goto b
	}
	if k&16384 != 0 {
		d = b
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	if u(t) <= u(w) {
		d = b
		goto b
	}
	x = *I(p.Add(a, v(u(f))+84))
	y = *I(p.Add(a, v(u(b))+84))
	if x == y {
		c = g
		goto a
	}
	d = b
	goto b
}
func Fn13157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, r, d, e, s, f, t, w, x, y, g, h, l, n, z, A i
	var C, D, b, c, E, F, G, H, K, L, N, O, P, Q i
	var o j
	_, _, _, _ = q, H, N, P
	if l3&512 == 0 {
		goto c
	}
	q = Fn28764(m, l2, 1016608, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if d != 0 {
		goto d
	}
	e = 0
	b = e
	c = e
b:
	if c != 0 {
		goto e
	}
	if b == 0 {
		goto f
	}
e:
	E = *I(p.Add(a, v(u(l0))+56))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	H = Fn28767(m, l2, E, F, G)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		return
	}
a:
	return
d:
	s = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i) i)(m, f, d, 919137)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	h = base.B2i32(x == g)
	l = *I(p.Add(a, v(u(l0))+56))
	if l == g {
		b = s
		c = h
		goto b
	}
	n = *I(p.Add(a, k[16]))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 112, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 4)))
	C = m.T0[A].(func(*base.Module, i, i, i) i)(m, n, l, 912091)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = base.B2i32(C == 0)
	c = h
	goto b
f:
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
	L = i(*B(p.Add(a, v(u(l0))+107)))
	if L != 1 {
		goto g
	}
	N = Fn28765(m, l2, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
g:
	P = Fn28766(m, l2, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
}
func Fn13212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, c, k, l, n, o, d, e, q, r, s, t, w, f, x, y i
	var g, z i
	var A j
	_, _ = l, r
	h = m.G0
	c = h - 112
	m.G0 = c
	if l3&1536 != 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	if k != 0 {
		goto e
	}
d:
	l = Fn9813(m, l2, 63)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = c + 112
	return
e:
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(o)
	d = 80
	*I(p.Add(a, v(u(c))+24)) = d
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+12)) = c + 32
	e = Fn13207(m, l0, l1, c+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if e == 0 {
		goto f
	}
	r = Fn28763(m, l2, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
f:
	y = i(*B(p.Add(a, v(u(c))+28)))
	if y != 1 {
		goto b
	}
	g = 0
	*I(p.Add(a, v(u(c))+24)) = g
	*B(p.Add(a, v(u(c))+28)) = b(g)
	z = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, z)
	a = m.M
	goto b
a:
	return
c:
	t = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if w != 1 {
		goto g
	}
	f = 0
	*I(p.Add(a, v(u(c))+24)) = f
	*B(p.Add(a, v(u(c))+28)) = b(f)
	x = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, x)
	a = m.M
g:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
}
func Fn14630(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, g, l, n, o, q, r, s, h, c, k, e, t, w, x i
	var y, z, A, B, f i
	var C j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if u(l) < u(g+4) {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = n
	o = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, v(u(b))+16)) = o + 4
e:
	h = d + 4
	c = *I(p.Add(a, v(u(l0))+32))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if u(t) < u(k+e) {
		goto f
	}
	if e == 0 {
		goto g
	}
	base.MemoryCopy(m, h, k, e)
g:
	w = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+16)) = w + e
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Fn14631(m, A, l0+16, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if f == 0 {
		goto h
	}
	C = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(f))) = C + 1
h:
	return 0
c:
	return -1
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i) i)(m, b, d, 4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
	goto e
a:
	return 0
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i) i)(m, c, h, e)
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
func Fn14777(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, l, n, o, q, r, s, t, e, w, x, y i
	var f, b, g d
	var z, h, k j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l+l1*112)), 80, 8)))
	if base.F64_ne(f, d(-1)) != 0 {
		g = f
		goto a
	}
	n = *I(p.Add(a, u(c)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 444, 4)))
	if l1 != o {
		goto c
	}
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 380, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		e = 48
		goto d
	}
c:
	e = 64
d:
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8)))
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 96, 4)))
	h = m.T0[x].(func(*base.Module, i) j)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if h < 1 {
		goto e
	}
	k = h
f:
	b = base.F64_div(base.F64_convert_i64_u(z), base.F64_convert_i64_u(k))
	if base.F64_lt(b, d(0.2)) == 0 {
		goto g
	}
	return d(1)
a:
	return g
b:
	return d(0)
g:
	if base.F64_gt(b, d(1)) == 0 {
		goto h
	}
	return d(0)
e:
	k = 104857600
	goto f
h:
	g = base.F64_add(base.F64_div(base.F64_add(b, d(-0.2)), d(-0.8)), d(1))
	goto a
}
func Fn15644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, n, b, e, f, o, g, q, r, s, t, w, x, h, j, y i
	var z, A, B, C, D, E, l, F, G, c i
	_, _ = F, G
	d = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	o = Fn9471(m, e, f+100)
	a = m.M
	if o != 0 {
		h = e
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i) i)(m, g, q, f+564)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l6 != 0 {
		goto d
	}
	if t == 0 {
		c = d
		goto b
	}
d:
	x = *I(p.Add(a, u(l2)))
	h = x
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	y = Fn15808(m, l1, l0, h, j, j, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto e
	}
	A = *I(p.Add(a, u(l2)))
	B = *I(p.Add(a, u(l3)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = B
	*I(p.Add(a, u(b))) = A
	Fn52178(m, 1449, 0, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = 1
b:
	m.G0 = b + 16
	return c
a:
	return 0
e:
	D = *I(p.Add(a, v(u(l1))+v(k[17])))
	*I(p.Add(a, u(l5))) = D
	E = *I(p.Add(a, v(u(l1))+v(k[17])))
	if l0 == E {
		goto f
	}
	l = l1 + 3240
	F = Fn9546(m, l)
	a = m.M
	*I(p.Add(a, v(u(l1))+v(k[17]))) = l0
	G = Fn9550(m, l)
	a = m.M
f:
	c = 0
	goto b
}
func Fn16177(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, c, d, e, f, k, g, l, n, o, q, r, s, t, w i
	var x, y i
	var z, A, B, C, D, E j
	_ = l
	h = m.G0
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = z
	b = 24
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 8))) = A
	c = 16
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = B
	d = 8
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = C
	e = 40
	f = l1 + e
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = k
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = D
	*J(p.Add(a, v(u(l1))+32)) = 0
	*I(p.Add(a, u(f))) = 0
	g = 44
	l = Fn15670(m, l0+g, l1+g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		o = i(m.ExcTag)
		E = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = h
		q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
		if -1 < q {
		} else {
			r = *I(p.Add(a, v(u(l0))+32))
			s = *I(p.Add(a, v(u(l0))+40))
			Fn9018(m, r, s&2147483647)
			a = m.M
		}
		{
			m.ExcTag = u(o)
			m.ExcVals[0] = v(E)
			m.ExcPending = 1
		}
		return 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 8))) = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	*I(p.Add(a, v(u(l0))+52)) = t
	*I(p.Add(a, v(u(l1))+52)) = 0
	w = *I(p.Add(a, v(u(l0))+56))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	*I(p.Add(a, v(u(l0))+56)) = x
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = y
	*I(p.Add(a, v(u(l1))+56)) = w
	return l0
}
func Fn16362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, b, l, n, o, q, r, s, t, w, g, x, e, h, y i
	var f, z, A, B, C, D, E, c, F, G i
	var H j
	d = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	o = m.T0[n].(func(*base.Module, i, i) i)(m, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		c = d
		goto b
	}
	r = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 52, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i) i)(m, l1, l2, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		c = d
		goto b
	}
	g = 0
	x = *I(p.Add(a, v(u(b))+4))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if e < g {
		goto c
	}
	h = e
d:
	if h == 0 {
		c = g
		goto b
	}
	y = *I(p.Add(a, u(b)))
	if e < 0 {
		goto e
	}
	f = b
f:
	z = Fn9478(m, f)
	a = m.M
	A = Fn52155(m, l0, f, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = A
b:
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < F {
		goto g
	}
	G = *I(p.Add(a, u(b)))
	Fn9058(m, G)
	a = m.M
g:
	m.G0 = b + 16
	return c
a:
	C = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < D {
		goto h
	}
	E = *I(p.Add(a, u(b)))
	Fn9058(m, E)
	a = m.M
h:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	return 0
c:
	h = x
	goto d
e:
	f = y
	goto f
}
func Fn16390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, x, c, l, n, y, d, z, o, A, e, C, D, E, g, h i
	var f, q, j, F, r, G, s, t, H, J, K, L, N i
	_ = J
	w = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3380, 4)))
	n = c + 12
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17823988, 4)))
	if y < w {
		goto e
	}
	d = n - l
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = d
	z = *I(p.Add(a, k[18]))
	o = z - l1
	if d < o {
		goto b
	}
	if l2 == 0 {
		goto g
	}
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(A)
g:
	e = Fn9015(m, 512, 9685386)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	D = *I(p.Add(a, v(u(l0))+1756))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 52, 4)))
	g = 1436
	h = 0
	f = -40
h:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[13]))), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[14]))), 0, 4)))
	if g < j {
		goto c
	}
	if q+j <= g {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	r = 2
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+(g-j)<<(uint(r)%32)+h<<(uint(r)%32))), 0, 4)))
	t = G
i:
	*I(p.Add(a, u(c))) = d
	*I(p.Add(a, v(u(c))+8)) = l1
	H = *I(p.Add(a, k[18]))
	*I(p.Add(a, v(u(c))+4)) = H
	J = Fn9423(m, e, 512, t, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(14844664), 4)))))
	m.T0[L].(func(*base.Module, i, i, i))(m, 1436, e, 1024)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn9016(m, e)
	a = m.M
b:
	m.G0 = c + 16
	return base.B2i32(o <= d)
e:
	d = l - n
	goto f
a:
	return 0
d:
	t = 433701
	goto i
c:
	s = f + 4
	if s != 0 {
		h = q + h
		f = s
		goto h
	}
	goto d
	goto d
}
func Fn16591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, n, B, b, o, e, C, D, f, g, E, F, q, r, G, h i
	var s, t, H, w, j, c, x, y, k, J, K, z, L, l, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 396, 4)))
	n = *I(p.Add(a, v(u(l0))+392))
	if u(n) <= u(d) {
		w = d
		goto c
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 460, 4)))
	b = d
	o = n
	e = B
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 468, 4)))
	D = *I(p.Add(a, v(u(l0))+396))
	if b == D {
		goto e
	}
	f = 0
f:
	if u(e) <= u(f) {
		h = o
		s = e
		goto g
	}
	g = f
h:
	E = Fn16595(m, l0, l1, b, g, l2, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto b
	}
	q = g + 1
	r = *I(p.Add(a, v(u(l0))+460))
	if u(q) < u(r) {
		g = q
		goto h
	}
	G = *I(p.Add(a, v(u(l0))+392))
	h = G
	s = r
g:
	t = b + 1
	if u(t) < u(h) {
		b = t
		o = h
		e = s
		goto d
	}
	H = *I(p.Add(a, v(u(l0))+396))
	w = H
c:
	j = w
	c = 0
i:
	if c == j {
		goto j
	}
	x = 460
k:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0+x)), 0, 4)))
	if y == 0 {
		l = j
		goto l
	}
	k = 0
m:
	J = Fn16595(m, l0, l1, c, k, l2, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto b
	}
	z = k + 1
	if y != z {
		k = z
		goto m
	}
	L = *I(p.Add(a, v(u(l0))+396))
	l = L
l:
	A = c + 1
	if u(A) <= u(l) {
		j = l
		c = A
		goto i
	}
	return 0
b:
	return 1
e:
	f = C + 1
	goto f
a:
	return 0
j:
	x = 468
	goto k
}
func Fn16600(m *base.Module, l0 int32) {
	a := m.M
	var o, q, d, r, e, s, h, t, k, f, l, g, w, x, y, z i
	var A, C, c, D, E, n i
	var F, G, H, K j
	_ = s
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	q = *I(p.Add(a, v(u(l0))+228))
	if q < 0 {
		goto a
	}
	d = l0 + 232
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	e = *I(p.Add(a, v(u(d))+8))
	s = base.B2i32(e < 0)
	if e < 0 {
		goto c
	}
	h = e
d:
	if h == 0 {
		goto e
	}
	t = *I(p.Add(a, v(u(d))+12))
	if e < 0 {
		goto f
	}
	k = d + 12
g:
	f = k
	l = h << 3
h:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 100, 1))))
	if w&16 != 0 {
		c = g
		goto i
	}
	x = *I(p.Add(a, u(g)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 376, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto j
	}
	if z == 0 {
		goto k
	}
	C = *I(p.Add(a, u(f)))
	c = C
i:
	F = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8)))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 8)))
	*J(p.Add(a, v(u(c))+160)) = G
	*J(p.Add(a, v(u(c))+204)) = F
	H = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 8)))
	K = *J(p.Add(a, v(u(c))+168))
	*J(p.Add(a, v(u(c))+212)) = K
	D = i(*B(p.Add(a, v(u(c))+176)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 1))))
	*B(p.Add(a, v(u(c))+176)) = b(E)
	*B(p.Add(a, v(u(c))+220)) = b(D)
	*J(p.Add(a, v(u(c))+168)) = H
k:
	n = l + -8
	if n != 0 {
		f = f + 8
		l = n
		goto h
	}
e:
	return
a:
	d = o
	goto b
c:
	h = r
	goto d
f:
	k = t
	goto g
j:
	return
}
func Fn16638(m *base.Module, l0 int32) {
	a := m.M
	var o, q, d, r, e, s, h, t, k, f, l, g, w, x, y, z i
	var A, C, c, D, E, n i
	var F, G, H, K j
	_ = s
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	q = *I(p.Add(a, v(u(l0))+140))
	if q < 0 {
		goto a
	}
	d = l0 + 144
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	e = *I(p.Add(a, v(u(d))+8))
	s = base.B2i32(e < 0)
	if e < 0 {
		goto c
	}
	h = e
d:
	if h == 0 {
		goto e
	}
	t = *I(p.Add(a, v(u(d))+12))
	if e < 0 {
		goto f
	}
	k = d + 12
g:
	f = k
	l = h << 3
h:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 100, 1))))
	if w&16 != 0 {
		c = g
		goto i
	}
	x = *I(p.Add(a, u(g)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 376, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto j
	}
	if z == 0 {
		goto k
	}
	C = *I(p.Add(a, u(f)))
	c = C
i:
	F = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8)))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 8)))
	*J(p.Add(a, v(u(c))+160)) = G
	*J(p.Add(a, v(u(c))+204)) = F
	H = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 8)))
	K = *J(p.Add(a, v(u(c))+168))
	*J(p.Add(a, v(u(c))+212)) = K
	D = i(*B(p.Add(a, v(u(c))+176)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 1))))
	*B(p.Add(a, v(u(c))+176)) = b(E)
	*B(p.Add(a, v(u(c))+220)) = b(D)
	*J(p.Add(a, v(u(c))+168)) = H
k:
	n = l + -8
	if n != 0 {
		f = f + 8
		l = n
		goto h
	}
e:
	return
a:
	d = o
	goto b
c:
	h = r
	goto d
f:
	k = t
	goto g
j:
	return
}
func Fn16731(m *base.Module, l0 int32) int64 {
	a := m.M
	var l, c, n, o, q, r, s, t, w, f, x, y, z, A, C, D i
	var E, d, F, G, H, K i
	var e, g, h, k, L j
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if l != 1 {
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 369, 1))))
	if n != 0 {
		goto e
	}
	o = i(*B(p.Add(a, v(u(c))+272)))
	if o != 1 {
		goto b
	}
	q = i(*B(p.Add(a, v(u(c))+57)))
	if q != 0 {
		goto b
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 776, 4)))
	m.T0[s].(func(*base.Module, i))(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
b:
	w = *I(p.Add(a, v(u(l0))+116))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 244, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z != 0 {
		goto a
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8)))
	C = *I(p.Add(a, v(u(l0))+164))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 370, 1))))
	if D == 1 {
		goto f
	}
	g = 1
g:
	h = g + e
	*J(p.Add(a, v(u(l0))+216)) = h
	k = h
h:
	E = 0
	*B(p.Add(a, v(u(l0))+106)) = b(E)
	return k
e:
	K = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(K)
	return 0
a:
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8)))
	return L
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if d == 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	m.T0[G].(func(*base.Module, i))(m, d)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto a
	}
c:
	return 0
f:
	if e < 1 {
		k = e
		goto h
	}
	g = -1
	goto g
}
func Fn16750(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, e, l, n, o, q, r, s, t, w, x, y, f, z, A, C i
	var D, g, h, E, F, c i
	var G d
	var H, K j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 128, 4)))
	G = m.T0[n].(func(*base.Module, i) d)(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+384)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8964, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 72, 4)))
	if t == 3 {
		c = 1
		goto b
	}
	w = *I(p.Add(a, v(u(l0))+116))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 106, 1))))
	if y != 0 {
		goto c
	}
	f = 1
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 1))))
	A = i(*B(p.Add(a, v(u(l0))+108)))
	if A != f {
		g = 0
		goto d
	}
	C = *I(p.Add(a, v(u(l0))+164))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 370, 1))))
	g = D
d:
	h = 1
	E = Fn16751(m, l0, l0+216, l0+224, l0+232, l0+240, G, z&h, g&h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		c = f
		goto b
	}
c:
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 8)))
	K = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4))))
	*B(p.Add(a, v(u(l0))+106)) = b(base.B2i32(v(H) <= v(K)))
	c = 0
b:
	return c
a:
	return 0
}
func Fn16766(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, k, l, n, o, q, r, s, t, w, e, x, y, z, A i
	var f, C, D, g, E, d, F, h, G, H, J, K, L, N i
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if j != 1 {
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 369, 1))))
	if k != 0 {
		goto g
	}
	l = i(*B(p.Add(a, v(u(c))+272)))
	if l != 1 {
		goto d
	}
	n = i(*B(p.Add(a, v(u(c))+57)))
	if n != 0 {
		goto d
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 776, 4)))
	m.T0[q].(func(*base.Module, i))(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 230, 1))))
	if s != 1 {
		goto h
	}
	t = Fn16758(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
c:
	F = i(*B(p.Add(a, v(u(l0))+106)))
	if F != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 144, 4)))
	J = m.T0[H].(func(*base.Module, i, i) i)(m, h, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+212))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(N)
	return J
b:
	return 0
f:
	C = *I(p.Add(a, v(u(l0))+44))
	D = i(*B(p.Add(a, v(u(l0))+40)))
	if D != 1 {
		goto i
	}
	g = 0
	*I(p.Add(a, v(u(l0))+36)) = g
	*B(p.Add(a, v(u(l0))+40)) = b(g)
	E = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, E)
	a = m.M
i:
	d = 0
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+28)) = d
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = C
	return l0 + 24
e:
	f = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(f)
	if f != 0 {
		goto b
	}
	goto f
h:
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 780, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
	goto e
g:
	e = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	if e == 0 {
		goto f
	}
	goto b
a:
	return 0
}
func Fn17256(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, k, c, w, x, l, y, b, z, f, A, n, o, g, C, q i
	var d, r, s, D, e, E, t i
	var F j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if h == k {
		goto d
	}
	c = h
e:
	w = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	l = 2
	y = *I(p.Add(a, base.MemoryEA(m, v(u(w+x<<(uint(l)%32)+i(u(c)>>6)&67108860)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(y+c&255<<(uint(l)%32))), 0, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 1))))
	if z != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 520, 4)))
	if f == 0 {
		goto f
	}
	Fn17256(m, l0, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	n = f + 32
g:
	o = *I(p.Add(a, v(u(b))+56))
	if o == 0 {
		goto b
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 524, 4)))
	if g != 0 {
		goto h
	}
	e = 0
a:
	Fn17257(m, l0, o, F, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
b:
	t = c + 1
	if t != k {
		c = t
		goto e
	}
d:
	return
f:
	n = b + 48
	goto g
c:
	return
h:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 472, 1))))
	if C != 0 {
		e = 1
		goto a
	}
	q = g
i:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 524, 4)))
	r = 0
	s = base.B2i32(d != r)
	if d == r {
		e = s
		goto a
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 472, 1))))
	if D != 1 {
		q = d
		goto i
	}
	e = s
	goto a
}
func Fn17336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, g, h, k, c, l, n, o, q, b, r, s, t, w, x i
	var y, z, d, A, B, C i
	var D j
	_, _, _ = h, o, x
	e = m.G0
	if l0 == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = l0
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 0
	*I(p.Add(a, u(c))) = 9823728
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	o = Fn9782(m, c+8, l, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
b:
	b = Fn52206(m, 20, 16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	x = Fn9782(m, b+8, t, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = b
	if d == 0 {
		goto f
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	m.T0[B].(func(*base.Module, i))(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	return
a:
	return
c:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	z = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9058(m, b)
	a = m.M
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
}
func Fn17466(m *base.Module, l0 int32) {
	a := m.M
	var g, h, j, c, k, l, d, n, o, e, q, r, f, s i
	_ = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10035672
	g = Fn17278(m, l0+220)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))))
	if j != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+212)) = c
		*B(p.Add(a, v(u(l0))+216)) = b(c)
		k = *I(p.Add(a, v(u(l0))+200))
		Fn9058(m, k)
		a = m.M
		*J(p.Add(a, v(u(l0))+200)) = 0
	}
	l = i(*B(p.Add(a, v(u(l0))+196)))
	if l != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+192)) = d
		*B(p.Add(a, v(u(l0))+196)) = b(d)
		n = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, n)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	o = i(*B(p.Add(a, v(u(l0))+176)))
	if o != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+172)) = e
		*B(p.Add(a, v(u(l0))+176)) = b(e)
		q = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, q)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	r = i(*B(p.Add(a, v(u(l0))+40)))
	if r != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l0))+36)) = f
		*B(p.Add(a, v(u(l0))+40)) = b(f)
		s = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, s)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn17494(m *base.Module, l0 int32) {
	a := m.M
	var g, h, j, c, k, l, d, n, o, e, q, r, f, s i
	_ = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10035672
	g = Fn17278(m, l0+220)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))))
	if j != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+212)) = c
		*B(p.Add(a, v(u(l0))+216)) = b(c)
		k = *I(p.Add(a, v(u(l0))+200))
		Fn9058(m, k)
		a = m.M
		*J(p.Add(a, v(u(l0))+200)) = 0
	}
	l = i(*B(p.Add(a, v(u(l0))+196)))
	if l != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+192)) = d
		*B(p.Add(a, v(u(l0))+196)) = b(d)
		n = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, n)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	o = i(*B(p.Add(a, v(u(l0))+176)))
	if o != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+172)) = e
		*B(p.Add(a, v(u(l0))+176)) = b(e)
		q = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, q)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	r = i(*B(p.Add(a, v(u(l0))+40)))
	if r != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l0))+36)) = f
		*B(p.Add(a, v(u(l0))+40)) = b(f)
		s = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, s)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn17497(m *base.Module, l0 int32) {
	a := m.M
	var g, h, j, c, k, l, d, n, o, e, q, r, f, s i
	_ = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10035672
	g = Fn17278(m, l0+220)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))))
	if j != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+212)) = c
		*B(p.Add(a, v(u(l0))+216)) = b(c)
		k = *I(p.Add(a, v(u(l0))+200))
		Fn9058(m, k)
		a = m.M
		*J(p.Add(a, v(u(l0))+200)) = 0
	}
	l = i(*B(p.Add(a, v(u(l0))+196)))
	if l != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+192)) = d
		*B(p.Add(a, v(u(l0))+196)) = b(d)
		n = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, n)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	o = i(*B(p.Add(a, v(u(l0))+176)))
	if o != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+172)) = e
		*B(p.Add(a, v(u(l0))+176)) = b(e)
		q = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, q)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	r = i(*B(p.Add(a, v(u(l0))+40)))
	if r != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l0))+36)) = f
		*B(p.Add(a, v(u(l0))+40)) = b(f)
		s = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, s)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn17534(m *base.Module, l0 int32) {
	a := m.M
	var g, h, j, c, k, l, d, n, o, e, q, r, f, s i
	_ = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10035672
	g = Fn17278(m, l0+220)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))))
	if j != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+212)) = c
		*B(p.Add(a, v(u(l0))+216)) = b(c)
		k = *I(p.Add(a, v(u(l0))+200))
		Fn9058(m, k)
		a = m.M
		*J(p.Add(a, v(u(l0))+200)) = 0
	}
	l = i(*B(p.Add(a, v(u(l0))+196)))
	if l != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+192)) = d
		*B(p.Add(a, v(u(l0))+196)) = b(d)
		n = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, n)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	o = i(*B(p.Add(a, v(u(l0))+176)))
	if o != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+172)) = e
		*B(p.Add(a, v(u(l0))+176)) = b(e)
		q = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, q)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	r = i(*B(p.Add(a, v(u(l0))+40)))
	if r != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l0))+36)) = f
		*B(p.Add(a, v(u(l0))+40)) = b(f)
		s = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, s)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn17555(m *base.Module, l0 int32) {
	a := m.M
	var g, h, j, c, k, l, d, n, o, e, q, r, f, s i
	_ = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10035672
	g = Fn17278(m, l0+220)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))))
	if j != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+212)) = c
		*B(p.Add(a, v(u(l0))+216)) = b(c)
		k = *I(p.Add(a, v(u(l0))+200))
		Fn9058(m, k)
		a = m.M
		*J(p.Add(a, v(u(l0))+200)) = 0
	}
	l = i(*B(p.Add(a, v(u(l0))+196)))
	if l != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+192)) = d
		*B(p.Add(a, v(u(l0))+196)) = b(d)
		n = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, n)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	o = i(*B(p.Add(a, v(u(l0))+176)))
	if o != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+172)) = e
		*B(p.Add(a, v(u(l0))+176)) = b(e)
		q = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, q)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	r = i(*B(p.Add(a, v(u(l0))+40)))
	if r != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l0))+36)) = f
		*B(p.Add(a, v(u(l0))+40)) = b(f)
		s = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, s)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn17721(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, l, n, y, c, z, A, B, d, o, C, D, e, q, E i
	var F, f, g, r, s, G, t, w, h, k, H i
	var J j
	x = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b != 0 {
		goto b
	}
	l = *I(p.Add(a, u(l0)))
	if l != 0 {
		e = 0
		q = l
		goto c
	}
	n = Fn9012(m, 12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = Fn17584(m, n, 65536, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = c
	*I(p.Add(a, u(l0))) = c
	D = *I(p.Add(a, v(u(l0))+8))
	e = D
	q = c
c:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = F
	g = e
	r = q
	s = E - e
e:
	G = *I(p.Add(a, v(u(l0))+12))
	t = G - g
	w = t + l1<<3
	if u(w) < u(f) {
		goto f
	}
	h = w
g:
	k = Fn17634(m, r, g, s, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = k
	*I(p.Add(a, v(u(l0))+16)) = k + h
	*I(p.Add(a, v(u(l0))+12)) = k + t
	return
b:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = B - b
	o = 1
	C = *I(p.Add(a, u(l0)))
	f = i(u(d+o)>>(uint(o)%32)) + d
	g = b
	r = C
	s = d
	goto e
d:
	A = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = x
	Fn9018(m, n, 12)
	a = m.M
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
a:
	return
f:
	h = f
	goto g
}
func Fn18139(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, c, f, n, o, d, q, r, s, t, w, x, y, z, g i
	var A, h, C, k, D i
	var E j
	_ = w
	e = 0
	l = m.G0
	c = l - 96
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(e)
	f = 64
	*I(p.Add(a, v(u(c))+24)) = f
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+16)) = f
	*I(p.Add(a, v(u(c))+12)) = c + 32
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	d = m.T0[o].(func(*base.Module, i, i) i)(m, l0, c+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		h = e
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	w = Fn28815(m, 30, r, s, t, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = l1
b:
	C = i(*B(p.Add(a, v(u(c))+28)))
	if C != 1 {
		goto c
	}
	k = 0
	*I(p.Add(a, v(u(c))+24)) = k
	*B(p.Add(a, v(u(c))+28)) = b(k)
	D = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, D)
	a = m.M
c:
	m.G0 = c + 96
	return h
a:
	y = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if z != 1 {
		goto d
	}
	g = 0
	*I(p.Add(a, v(u(c))+24)) = g
	*B(p.Add(a, v(u(c))+28)) = b(g)
	A = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, A)
	a = m.M
d:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	return 0
}
func Fn18185(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, l, n, o, q, r, s, h, t, w, x, c, y, z, e i
	var A, C, D, E, F, G, H, j, J, K, L, f, N, O, P, g i
	d = 1
	k = Fn12006(m, l0, l1, 0, d, d, 15)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		g = d
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 664, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 1
	t = Fn13022(m, l0+44, r, n, h, 11, h, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		g = 1
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	if z == 5 {
		goto d
	}
	e = y
e:
	A = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 84, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		j = e
		goto f
	}
	F = *I(p.Add(a, v(u(c))+44))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 88, 4)))
	H = base.I32_div_u_s(e, G)
	j = H
f:
	J = 31
	*B(p.Add(a, v(u(l0))+104)) = b(J)
	K = *I(p.Add(a, v(u(l0))+44))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 88, 4)))
	f = L * j
	*I(p.Add(a, v(u(l0))+80)) = f
	if 65535 < u(f) {
		goto g
	}
	N = 15
	*B(p.Add(a, v(u(l0))+98)) = b(N)
c:
	g = 0
b:
	return g
a:
	return 0
d:
	e = 22
	goto e
g:
	if !(16777215 < u(f)) {
		O = 250
		*B(p.Add(a, v(u(l0))+98)) = b(O)
		goto c
	}
	P = 251
	*B(p.Add(a, v(u(l0))+98)) = b(P)
	goto c
}
func Fn18260(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, a, c, f, g, h, j, l, d, n, o, q, r i
	e = m.G0
	a = e - 736
	m.G0 = a
	base.MemoryFill(m, a+540, i(0), i(196))
	c = Fn52008(m, l0, 0, a+540)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	g = Fn9478(m, l0)
	b = m.M
	h = Fn25226(m, a+24, 512, l0, g, l1)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 536, 4))) = h
	*I(p.Add(b, v(u(a))+16)) = a + 24
	Fn52178(m, 1273, 0, a+16)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 540, 4)))
	if d == 0 {
		goto b
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(d<<2+i(k[19]))), 0, 4)))
	*I(p.Add(b, u(a))) = a + 544
	o = m.G1
	q = *I(p.Add(b, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	Fn25222(m, q, 1, 1273, n, a)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = a + 736
	return c
a:
	return 0
}
func Fn18281(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, g, b, h, e, d, k, l, n, o, q, r, s, t, w i
	var x, y i
	var z, A, B j
	_ = n
	f = m.G0
	c = f - 16
	m.G0 = c
	Fn18282(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8)))
	if z < 0 {
		goto b
	}
	b = Fn9646(m, c+4, 331605)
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
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	*I(p.Add(a, u(d))) = 9823668
	A = *J(p.Add(a, v(u(l0))+200))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = A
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
	B = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto a
}
func Fn18293(m *base.Module, l0 int32) int64 {
	a := m.M
	var z, n, A, C, f, D, E, F, o, q, G, r, c, s, H, J i
	var g, d, t, h, K, w, L, x, y, N, O, P i
	var l, Q, e j
	_ = N
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 144, 4)))
	f = m.T0[C].(func(*base.Module, i, i) i)(m, n, l0+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	E = *I(p.Add(a, v(u(l0))+116))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(o)
	l = 0
	if f == 0 {
		e = l
		goto a
	}
	if o&1 != 0 {
		e = l
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if q == 0 {
		e = l
		goto a
	}
	if 4 < u(q) {
		goto e
	}
	G = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(G+384)), 0, 4)))
	c = 1259
	s = 0
	H = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1756, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 52, 4)))
	g = s
	d = -40
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[13]))), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[14]))), 0, 4)))
	if c < h {
		goto b
	}
	if t+h <= c {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	w = 2
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+(c-h)<<(uint(w)%32)+g<<(uint(w)%32))), 0, 4)))
	y = L
g:
	N = Fn24115(m, r, c, s, 1, y, 0)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		return 0
	}
d:
	return 0
a:
	return e
e:
	P = *I(p.Add(a, u(f)))
	Q = j(*U(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))))
	e = Q & 1073741823
	goto a
c:
	y = 433701
	goto g
b:
	x = d + 4
	if x != 0 {
		g = t + g
		d = x
		goto f
	}
	goto c
	goto c
}
func Fn18996(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var g, l, ah, ai, aj, ak, al, am, an, ao, z, ap, aq, n, o, q i
	var A, C, e, ar, as, at, au, av, aw, ax, ay, E, az, aA, aB, r i
	var s, c, aC, aD, aE, aF, aG, aH, aI, aJ, F, aK, aL, aM, aN, aO i
	var aP, aQ, aR, aS, aT, G, aU, aV, aW, b, H, K, aX, aY, L, aZ i
	var N, a0, a1, a2, O, a3, a4 i
	var a5, a6, P, Q, R, h, a7, a8, S, T, V, k, a9, ba, W, X j
	var Y, t, bb, bc, Z, aa, ab, w, f, bd, ac, be, bf, bg j
	var bh, bi, bj, ad, ae, x, af, y, ag d
	_, _, _ = aB, a0, a3
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if l == 0 {
		c = g
		goto f
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch ah {
	case 0:
		goto g
	case 1, 3:
		goto h
	case 2:
		goto i
	default:
		R = 0
	}
j:
	h = R
a:
	n = g
	o = l
k:
	q = i(u(o) >> 1)
	A = 96
	C = n + q*A
	e = C + 40
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	switch ar {
	case 0:
		goto l
	case 1, 3:
		goto m
	case 2:
		goto n
	default:
		V = 0
	}
o:
	k = V
b:
	aB = base.B2i32(k < h)
	if k < h {
		goto p
	}
	r = n
q:
	if k < h {
		goto r
	}
	s = q
s:
	if s != 0 {
		n = r
		o = s
		goto k
	}
	c = r
f:
	if c != g+l*96 {
		goto t
	}
	bh = *D(p.Add(a, v(u(l0))+16))
	return base.F64_sub(d(1), bh)
i:
	al = *I(p.Add(a, v(u(l1))+20))
	am = *I(p.Add(a, v(u(l1))+16))
	an = *I(p.Add(a, v(u(l1))+8))
	ao = *I(p.Add(a, v(u(l1))+4))
	if ao != 0 {
		goto u
	}
	z = an * 24
v:
	ap = *I(p.Add(a, v(u(l1))+12))
	a6 = j(*U(p.Add(a, v(u(l1))+24)))
	P = base.I64_extend_i32_s(al|am<<6|(z+ap)<<12)<<24 + a6
	aq = i(*B(p.Add(a, v(u(l1))+28)))
	if aq != 0 {
		goto w
	}
	Q = P
x:
	R = Q
	goto j
h:
	a5 = Fn65699(m, l1)
	a = m.M
	h = a5
	goto a
g:
	ai = *I(p.Add(a, u(l1)))
	aj = *I(p.Add(a, v(u(l1))+4))
	ak = *I(p.Add(a, v(u(l1))+8))
	h = base.I64_extend_i32_u((ai*13+aj)<<5|ak) << 41
	goto a
u:
	z = 0
	goto v
w:
	Q = 0 - P
	goto x
n:
	av = *I(p.Add(a, v(u(e))+20))
	aw = *I(p.Add(a, v(u(e))+16))
	ax = *I(p.Add(a, v(u(e))+8))
	ay = *I(p.Add(a, v(u(e))+4))
	if ay != 0 {
		goto y
	}
	E = ax * 24
z:
	az = *I(p.Add(a, v(u(e))+12))
	a8 = j(*U(p.Add(a, v(u(e))+24)))
	S = base.I64_extend_i32_s(av|aw<<6|(E+az)<<12)<<24 + a8
	aA = i(*B(p.Add(a, v(u(e))+28)))
	if aA != 0 {
		goto A
	}
	T = S
B:
	V = T
	goto o
m:
	a7 = Fn65699(m, e)
	a = m.M
	k = a7
	goto b
l:
	as = *I(p.Add(a, u(e)))
	at = *I(p.Add(a, v(u(e))+4))
	au = *I(p.Add(a, v(u(e))+8))
	k = base.I64_extend_i32_u((as*13+at)<<5|au) << 41
	goto b
y:
	E = 0
	goto z
A:
	T = 0 - S
	goto B
p:
	r = C + A
	goto q
r:
	s = o + (q ^ -1)
	goto s
t:
	if c != g {
		goto C
	}
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 8)))
	ae = bi
	x = d(0)
D:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	switch aC {
	case 0:
		goto E
	case 1, 3:
		goto F
	case 2:
		goto G
	default:
		Y = 0
	}
H:
	t = Y
c:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch aM {
	case 0:
		goto I
	case 1, 3:
		goto J
	case 2:
		goto K
	default:
		ab = 0
	}
L:
	w = ab
d:
	if w <= t {
		ag = x
		goto M
	}
	aW = m.G0
	b = aW - 160
	m.G0 = b
	base.MemoryCopy(m, b+120, c, i(40))
	H = 40
	base.MemoryCopy(m, b+80, c+H, H)
	K = 40
	base.MemoryCopy(m, b+K, l1, K)
	aX = *I(p.Add(a, v(u(l1))+32))
	if aX == 0 {
		goto N
	}
	aY = *I(p.Add(a, v(u(c))+32))
	if aY != 0 {
		goto O
	}
N:
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 8))) = f
	*J(p.Add(a, v(u(b))+132)) = f
	*J(p.Add(a, v(u(b))+92)) = f
	*J(p.Add(a, v(u(b))+52)) = f
	*J(p.Add(a, v(u(b))+100)) = f
	*J(p.Add(a, v(u(b))+60)) = f
O:
	bd = Fn65705(m, b+40)
	a = m.M
	ac = Fn65705(m, b+120)
	a = m.M
	if ac <= bd {
		goto P
	}
	y = d(0)
e:
	m.G0 = b + 160
	ag = base.F64_add(base.F64_mul(ae, y), x)
M:
	return ag
C:
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(c+-16)), 0, 8)))
	ae = base.F64_sub(bj, ad)
	x = ad
	goto D
G:
	aG = *I(p.Add(a, v(u(c))+20))
	aH = *I(p.Add(a, v(u(c))+16))
	aI = *I(p.Add(a, v(u(c))+8))
	aJ = *I(p.Add(a, v(u(c))+4))
	if aJ != 0 {
		goto Q
	}
	F = aI * 24
R:
	aK = *I(p.Add(a, v(u(c))+12))
	ba = j(*U(p.Add(a, v(u(c))+24)))
	W = base.I64_extend_i32_s(aG|aH<<6|(F+aK)<<12)<<24 + ba
	aL = i(*B(p.Add(a, v(u(c))+28)))
	if aL != 0 {
		goto S
	}
	X = W
T:
	Y = X
	goto H
F:
	a9 = Fn65699(m, c)
	a = m.M
	t = a9
	goto c
E:
	aD = *I(p.Add(a, u(c)))
	aE = *I(p.Add(a, v(u(c))+4))
	aF = *I(p.Add(a, v(u(c))+8))
	t = base.I64_extend_i32_u((aD*13+aE)<<5|aF) << 41
	goto c
Q:
	F = 0
	goto R
S:
	X = 0 - W
	goto T
K:
	aQ = *I(p.Add(a, v(u(l1))+20))
	aR = *I(p.Add(a, v(u(l1))+16))
	aS = *I(p.Add(a, v(u(l1))+8))
	aT = *I(p.Add(a, v(u(l1))+4))
	if aT != 0 {
		goto U
	}
	G = aS * 24
V:
	aU = *I(p.Add(a, v(u(l1))+12))
	bc = j(*U(p.Add(a, v(u(l1))+24)))
	Z = base.I64_extend_i32_s(aQ|aR<<6|(G+aU)<<12)<<24 + bc
	aV = i(*B(p.Add(a, v(u(l1))+28)))
	if aV != 0 {
		goto W
	}
	aa = Z
X:
	ab = aa
	goto L
J:
	bb = Fn65699(m, l1)
	a = m.M
	w = bb
	goto d
I:
	aN = *I(p.Add(a, u(l1)))
	aO = *I(p.Add(a, v(u(l1))+4))
	aP = *I(p.Add(a, v(u(l1))+8))
	w = base.I64_extend_i32_u((aN*13+aO)<<5|aP) << 41
	goto d
U:
	G = 0
	goto V
W:
	aa = 0 - Z
	goto X
P:
	be = Fn65705(m, b+80)
	a = m.M
	if be == ac {
		y = d(1)
		goto e
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 148, 1))))
	aZ = i(*B(p.Add(a, v(u(b))+108)))
	if L == aZ {
		goto Y
	}
	N = -1
Z:
	a0 = Fn65711(m, b+120, b+80, N, b+32, b+28)
	a = m.M
	bf = *J(p.Add(a, v(u(b))+32))
	a1 = *I(p.Add(a, v(u(b))+28))
	a2 = i(*B(p.Add(a, v(u(b))+68)))
	if L == a2 {
		goto aa
	}
	O = -1
ab:
	a3 = Fn65711(m, b+120, b+40, O, b+16, b+12)
	a = m.M
	a4 = *I(p.Add(a, v(u(b))+12))
	af = d(1e+06)
	bg = *J(p.Add(a, v(u(b))+16))
	y = base.F64_div(base.F64_add(base.F64_div(base.F64_convert_i32_s(a4), af), base.F64_convert_i64_s(bg)), base.F64_add(base.F64_div(base.F64_convert_i32_s(a1), af), base.F64_convert_i64_s(bf)))
	goto e
Y:
	N = 1
	goto Z
aa:
	O = 1
	goto ab
}
func Fn19128(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, s, t, w, x, j, c, n, k, e, y, z, A, B, C, l i
	var d, o, b, f, g, D, E, q, F, r, G, H i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if h == 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	n = base.B2i32(c == 0)
	if c == 0 {
		b = c
		f = j
		g = n
		goto a
	}
	if u(j) < u(w) {
		b = c
		f = j
		g = n
		goto a
	}
	k = c
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if e != 0 {
		goto f
	}
	*I(p.Add(a, u(l0))) = 0
	return l0
b:
	return l0
c:
	return 0
a:
	if g != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	q = 2
	F = *I(p.Add(a, v(u(b))+36))
	r = F + f
	G = *I(p.Add(a, base.MemoryEA(m, v(u(D+E<<(uint(q)%32)+i(u(r)>>6)&67108860)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+r&255<<(uint(q)%32))), 0, 4)))
	*I(p.Add(a, u(l0))) = H
	goto b
d:
	b = d
	f = l
	g = o
	goto a
f:
	*I(p.Add(a, u(l0))) = e
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = y + 1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, u(l0)))
	o = base.B2i32(d == 0)
	if d == 0 {
		b = d
		f = l
		g = o
		goto a
	}
	if u(B) <= u(l) {
		k = d
		goto e
	}
	goto d
	goto d
}
func Fn19309(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, e, h, x, k, y, z, A, l, C, D, E, F, c, f, n i
	var o, q, G, g, r, d, s, H, K, L, N, t i
	var O j
	w = m.G0
	e = w - 16
	m.G0 = e
	h = l0 + 80
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 420, 1))))
	if x != 0 {
		goto b
	}
	k = Fn20684(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 444, 4)))
	A = *I(p.Add(a, v(u(l0))+436))
	l = k + A
	if u(l) <= u(z) {
		goto b
	}
	C = Fn28751(m, l0+432, l, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = k
	Fn52178(m, 1037, 0, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	t = 1
d:
	m.G0 = e + 16
	return t
b:
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 424, 8)))
	Fn20688(m, h, O)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = l0 + 20
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if f == 0 {
		goto c
	}
	n = f + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	q = 0
	*I(p.Add(a, u(f))) = q
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = G - n
	if o == q {
		goto c
	}
	g = o
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, g)
	a = m.M
	if r != 0 {
		g = r
		goto e
	}
c:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 460, 4))) = d
	*I(p.Add(a, v(u(l0))+72)) = d
	*J(p.Add(a, v(u(l0))+64)) = 0
	*I(p.Add(a, v(u(l0))+60)) = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 1))) = b(d)
	*I(p.Add(a, v(u(l0))+8)) = d
	*B(p.Add(a, v(u(l0))+452)) = b(d)
	s = *I(p.Add(a, v(u(l0))+12))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, s)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		t = L
		goto d
	}
a:
	return 0
}
func Fn19317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, g, q, r, s, t, w, x, y, z, A, B, C, D i
	var b, E, c, F, G, H, h, K, k, l, n, L, d i
	var N j
	_, _ = r, y
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	o = *I(p.Add(a, v(u(l0))+28))
	if f == o {
		d = e
		goto b
	}
	g = f
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	r = Fn20686(m, l0+56, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, v(u(l0))+8))
	x = *I(p.Add(a, v(u(l0))+16))
	y = Fn25299(m, t, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+16))
	B = Fn19251(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto d
	}
	D = *I(p.Add(a, v(u(l0))+32))
	b = D + 8
	*I(p.Add(a, v(u(l0))+32)) = b
	E = *I(p.Add(a, v(u(l0))+28))
	if b != E {
		g = b
		goto c
	}
	d = e
b:
	return d
d:
	c = *I(p.Add(a, v(u(l0))+16))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = F
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = G
	H = *I(p.Add(a, v(u(l0))+32))
	h = -1
	K = *I(p.Add(a, v(u(c))+4))
	k = i(j(h<<(uint(K)%32)) ^ j(h))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 4))) = k
	N = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 32
	l = 0
	*I(p.Add(a, v(u(l1))+12)) = l
	*I(p.Add(a, v(u(l1))+28)) = 3
	*I(p.Add(a, v(u(l1))+32)) = H
	n = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 4))) = k
	L = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, v(u(l0))+32)) = L + n
	d = l
	goto b
a:
	return 0
}
func Fn20070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, c, q, f, r, g, s, t, w, x, h, y, z, d, A, l i
	var C, D, e i
	var n j
	o = m.G0
	c = o - 48
	m.G0 = c
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if q != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l1))+v(k[20])))
	if f == 512 {
		goto a
	}
	if f == 1024 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = r
	g = 0
	Fn52178(m, 3566, g, c+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	e = g
c:
	m.G0 = c + 48
	return e
a:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	x = *I(p.Add(a, v(u(l3))+24))
	if 4294967293 < u(w-x+-10) {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = t
	h = 0
	Fn52178(m, 1582, h, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = h
		goto c
	}
b:
	return 0
e:
	z = *I(p.Add(a, v(u(l1))+12))
	d = Fn9693(m, 160, z, 9685386)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if d == 0 {
		e = d
		goto c
	}
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = n
	l = Fn11999(m, d, c+32, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 9819040
	D = 12
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 98, 1))) = b(D)
	e = d
	goto c
}
func Fn20072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, c, q, f, r, g, s, t, w, x, h, y, z, d, A, l i
	var C, D, e i
	var n j
	o = m.G0
	c = o - 48
	m.G0 = c
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if q != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l1))+v(k[20])))
	if f == 512 {
		goto a
	}
	if f == 1024 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = r
	g = 0
	Fn52178(m, 3566, g, c+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	e = g
c:
	m.G0 = c + 48
	return e
a:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	x = *I(p.Add(a, v(u(l3))+24))
	if 4294967293 < u(w-x+-10) {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = t
	h = 0
	Fn52178(m, 1582, h, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = h
		goto c
	}
b:
	return 0
e:
	z = *I(p.Add(a, v(u(l1))+12))
	d = Fn9693(m, 160, z, 9685386)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if d == 0 {
		e = d
		goto c
	}
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = n
	l = Fn11999(m, d, c+32, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 9819828
	D = 12
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 98, 1))) = b(D)
	e = d
	goto c
}
func Fn20359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, n, o, q, e, f, r, s, t, g, w, x, h, y, d, z i
	var A, C i
	var D, k, l j
	c = Fn12006(m, l0, l1, 0, -1, 1, 15)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if c != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = 4294967300
	o = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1752, 4)))
	*I(p.Add(a, v(u(l0))+44)) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 80, 4)))
	t = *I(p.Add(a, u(f)))
	D = j(*U(p.Add(a, base.MemoryEA(m, v(u(t)), 80, 4))))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	k = (j(v(base.I64_extend_i32_u(s+-36)*5)>>1) + D) * base.I64_extend_i32_u(g)
	if v(k) < 16777217 {
		l = k
		goto c
	}
	w = 1
	*B(p.Add(a, v(u(l0))+105)) = b(w)
	l = 16777216
c:
	x = 31
	*B(p.Add(a, v(u(l0))+104)) = b(x)
	h = base.I32_wrap_i64(l)
	y = base.I32_rem_u_s(h, g)
	d = h - y
	*I(p.Add(a, v(u(l0))+80)) = d
	if 65535 < u(d) {
		goto d
	}
	z = 15
	*B(p.Add(a, v(u(l0))+98)) = b(z)
	return c
a:
	return c
b:
	return 0
d:
	if !(16777215 < u(d)) {
		A = 250
		*B(p.Add(a, v(u(l0))+98)) = b(A)
		return c
	}
	C = 251
	*B(p.Add(a, v(u(l0))+98)) = b(C)
	goto a
}
func Fn20738(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, e, t, w, x, g, h, j, c, y, z, k, A, b, l, B i
	var d, C, D, n, E, o, F, G, H, q, J, r, f i
	s = m.G0
	e = s - 16
	m.G0 = e
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	w = Fn16390(m, t, 20000, e+15)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto c
	}
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if h == j {
		f = g
		goto a
	}
	c = h
d:
	y = *I(p.Add(a, v(u(l0))+20))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	k = 2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(y+z<<(uint(k)%32)+i(u(c)>>6)&67108860)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(A+c&255<<(uint(k)%32))), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if l == B {
		goto e
	}
	d = l
f:
	C = *I(p.Add(a, u(b)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	n = 2
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C+D<<(uint(n)%32)+i(u(d)>>6)&67108860)), 0, 4)))
	o = E + d&255<<(uint(n)%32)
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	G = Fn10068(m, F, l1, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != 0 {
		goto c
	}
	q = d + 1
	J = *I(p.Add(a, v(u(b))+8))
	if q != J {
		d = q
		goto f
	}
e:
	r = c + 1
	if r == j {
		f = g
		goto a
	}
	c = r
	goto d
a:
	m.G0 = e + 16
	return f
c:
	f = 1
	goto a
b:
	return 0
}
func Fn21571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, c, f, g, t, n, k, l, o, q, r, s i
	var e j
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4))) = l1
	*I(p.Add(a, v(u(l0))+160)) = l3
	*I(p.Add(a, v(u(l0))+152)) = 10233016
	*I(p.Add(a, v(u(l0))+156)) = l2
	c = l0 + 168
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = d
	*I(p.Add(a, v(u(c))+28)) = d
	e = 0
	*J(p.Add(a, v(u(c))+20)) = e
	f = 1
	*B(p.Add(a, v(u(c))+12)) = b(f)
	*B(p.Add(a, v(u(c))+4)) = b(f)
	*I(p.Add(a, u(c))) = 10222776
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = d
	*I(p.Add(a, v(u(c))+52)) = d
	*J(p.Add(a, v(u(c))+44)) = e
	g = 14814388
	*I(p.Add(a, v(u(c))+32)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = d
	*I(p.Add(a, v(u(c))+56)) = g
	*J(p.Add(a, v(u(c))+68)) = e
	*I(p.Add(a, v(u(c))+36)) = l0 + 200
	*I(p.Add(a, v(u(c))+60)) = l0 + 224
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+244)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+252)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = d
	*B(p.Add(a, v(u(c))+104)) = b(f)
	*I(p.Add(a, v(u(c))+96)) = l0 + 260
	*I(p.Add(a, v(u(c))+92)) = g
	*I(p.Add(a, v(u(c))+112)) = g
	*I(p.Add(a, v(u(c))+116)) = l0 + 280
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+300)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+308)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4))) = d
	*J(p.Add(a, v(u(c))+232)) = e
	*B(p.Add(a, v(u(c))+216)) = b(f)
	*B(p.Add(a, v(u(c))+200)) = b(f)
	*B(p.Add(a, v(u(c))+184)) = b(f)
	*B(p.Add(a, v(u(c))+168)) = b(f)
	*B(p.Add(a, v(u(c))+152)) = b(f)
	*I(p.Add(a, v(u(c))+244)) = g
	*I(p.Add(a, v(u(c))+248)) = l0 + 412
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 4))) = d
	*I(p.Add(a, v(u(c))+268)) = d
	t = 256
	*I(p.Add(a, v(u(c))+260)) = l0 + 424
	*I(p.Add(a, v(u(c))+256)) = g
	*I(p.Add(a, v(u(c))+272)) = g
	*I(p.Add(a, v(u(c))+276)) = l0 + 440
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 298, 1))) = b(d)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 1))) = b(d)
	*I(p.Add(a, v(u(c))+284)) = g
	*I(p.Add(a, v(u(c))+288)) = l0 + 452
	*I(p.Add(a, v(u(c))+300)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 308, 8))) = e
	*H(p.Add(a, v(u(c))+296)) = h(t)
	n = 0
	*B(p.Add(a, v(u(l0))+4)) = b(n)
	k = n
	for {
		l = l0 + k
		o = 12
		q = l + o
		*I(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 4))) = q
		*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 14814388
		*I(p.Add(a, base.MemoryEA(m, v(u(l+20)), 0, 4))) = 0
		r = k + o
		if r != 108 {
			k = r
			continue
		}
		break
		break
	}
	*I(p.Add(a, v(u(l0))+152)) = 10232384
	*I(p.Add(a, u(l0))) = 10232220
	*I(p.Add(a, u(c))) = 10232488
	*I(p.Add(a, v(u(l0))+132)) = 0
	*I(p.Add(a, v(u(l0))+8)) = 10232276
	s = 14814388
	*I(p.Add(a, v(u(l0))+124)) = s
	*J(p.Add(a, v(u(l0))+144)) = 0
	*I(p.Add(a, v(u(l0))+136)) = s
	*I(p.Add(a, v(u(l0))+128)) = l0 + 124
	*I(p.Add(a, v(u(l0))+140)) = l0 + 136
	return l0
}
func Fn22118(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, s, g, t, w, x, y, z, A, C, D, h, E, F, G i
	var H, J, j, K, k, l, n, L, e, f, N, o, q, c i
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 309, 1))) = b(r)
	d = 1
	s = i(*B(p.Add(a, v(u(l0))+164)))
	if s != d {
		c = d
		goto a
	}
	if l1 == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1056, 4)))
	if g == 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if t == 0 {
		goto b
	}
	w = *I(p.Add(a, v(u(l0))+204))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 320, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 108, 4)))
	C = m.T0[A].(func(*base.Module) i)(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	if C&8 == 0 {
		goto e
	}
	h = 0
	Fn52178(m, 1747, h, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	return 1
a:
	return c
d:
	k = 0
	l = *I(p.Add(a, v(u(l0))+148))
	n = *I(p.Add(a, v(u(l0))+160))
	if u(n) < u(l) {
		c = k
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+132))
	e = L
	f = l
f:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = N
	o = 4
	q = f + o
	if u(q) <= u(n) {
		e = e + o
		f = q
		goto f
	}
	c = k
	goto a
b:
	J = *I(p.Add(a, v(u(l0))+136))
	j = i(u(J+31)>>3) & 536870908
	if j == 0 {
		goto d
	}
	K = *I(p.Add(a, v(u(l0))+132))
	base.MemoryFill(m, K, i(255), j)
	goto d
e:
	F = *I(p.Add(a, v(u(l1))+1056))
	G = Fn22117(m, l0, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if G == 0 {
		goto d
	}
	c = d
	goto a
c:
	return 0
}
func Fn22587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var h, k, d, l, e, n, o, q, r, s, t, w, c, f, x, y i
	var z, A, C, D i
	var E, F, g, G j
	_ = z
	h = l4
	k = l5
	d = 0
	l = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l3
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = 10270860
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = E
	e = l6 + 8
	F = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = F
	g = 0
	*J(p.Add(a, u(e))) = g
	*J(p.Add(a, u(l6))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))) = b(d)
	*B(p.Add(a, v(u(l0))+34)) = b(k)
	*B(p.Add(a, v(u(l0))+33)) = b(d)
	*B(p.Add(a, v(u(l0))+32)) = b(h)
	*I(p.Add(a, v(u(l0))+28)) = l7
	n = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, u(l6))) = n
	o = *I(p.Add(a, v(u(l0))+8))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 280, 4)))
	s = Fn11118(m, l2, r)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*I(p.Add(a, v(u(l0))+36)) = s
		return l0
	}
	w = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	f = 0
	*I(p.Add(a, v(u(l0))+28)) = f
	if c == f {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	C = *I(p.Add(a, v(u(l0))+20))
	if C == 0 {
		goto c
	}
	Fn22475(m, l0+12, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn22677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, k, d, s, e, t, c, l, w, x, n, y, f, g, o, q i
	var j, z, A, C i
	_ = s
	r = l2
	if l1 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = i(*S(p.Add(a, v(u(l0))+11)))
	s = base.B2i32(d < 0)
	if d < 0 {
		goto b
	}
	e = 4
c:
	t = *I(p.Add(a, v(u(l0))+4))
	if d < 0 {
		goto d
	}
	c = d
e:
	if u(e-c) < u(l1) {
		goto f
	}
	n = i(u(k) >> 24)
g:
	y = *I(p.Add(a, u(l0)))
	if base.I32_extend8_s(n) < 0 {
		goto h
	}
	f = l0
i:
	g = f + c<<1
	o = l1
j:
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))) = h(r)
	q = o + -1
	if q != 0 {
		g = g + 2
		o = q
		goto j
	}
	j = c + l1
	z = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < z {
		goto k
	}
	*I(p.Add(a, v(u(l0))+4)) = j
l:
	C = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(f+j<<1)), 0, 2))) = h(C)
a:
	return l0
f:
	l = 0
	Fn22678(m, l0, e, c+l1-e, c, c, l, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto m
	}
	*I(p.Add(a, v(u(l0))+4)) = c
	x = i(*B(p.Add(a, v(u(l0))+11)))
	n = x
	goto g
b:
	e = k&2147483647 + -1
	goto c
d:
	c = t
	goto e
m:
	return 0
h:
	f = y
	goto i
k:
	A = j & 127
	*B(p.Add(a, v(u(l0))+11)) = b(A)
	goto l
}
func Fn22734(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, f, g, c, o, h, q, r, d, s, t, k, w, l, e i
	var x i
	var y j
	n = m.G0
	b = n - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		goto a
	}
	c = f
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	h = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(b))) = h
	if u(o) < u(h) {
		goto c
	}
d:
	Fn22735(m, b+4, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	t = *I(p.Add(a, u(b)))
	k = t + 1
	*I(p.Add(a, u(b))) = k
	w = *I(p.Add(a, v(u(c))+4))
	if u(k) <= u(w) {
		goto d
	}
c:
	l = c + 8
	if l != g {
		c = l
		goto b
	}
	e = *I(p.Add(a, v(u(b))+4))
	if e == 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = e
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, e, x-e)
	a = m.M
a:
	m.G0 = b + 16
	return 1
e:
	r = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if d == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9018(m, d, s-d)
	a = m.M
f:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
}
func Fn22751(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, l, e, C, n, D, E, F, o, G, H, K, q, L, N, d i
	var O, c, h, r, P, Q, s, R, t, f, S, w, k, T, V, x i
	var W, y, g, X, Y, Z, aa, ab, ac, z, ad i
	var ae j
	_, _, _, _ = E, F, P, T
	A = m.G0
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8)))
	l = *I(p.Add(a, u(l0)))
	e = l + 3156
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if C&15 != 0 {
		goto f
	}
	n = 0
	D = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if D == n {
		goto g
	}
f:
	E = Fn9547(m, e, 0)
	a = m.M
g:
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 1032, 8))) = ae
	F = Fn9550(m, e)
	a = m.M
	o = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if G == 0 {
		goto h
	}
	Fn24174(m, o, l0+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if K != 1 {
		goto d
	}
	q = 0
	*I(p.Add(a, v(u(l0))+24)) = q
	*B(p.Add(a, v(u(l0))+28)) = b(q)
	L = *I(p.Add(a, v(u(l0))+12))
	Fn9058(m, L)
	a = m.M
	*J(p.Add(a, v(u(l0))+12)) = 0
d:
	d = *I(p.Add(a, u(l0)))
	O = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(O+544)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1160, 4)))
	if h == 0 {
		goto i
	}
	if c == 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(d))+1156))
	P = 2200
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(2200), 4)))))
	s = Q & -4
	R = s | 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(2200), 4))), u(R))
	t = 1024
	if u(h) < u(t) {
		goto j
	}
	f = t
k:
	if r == 0 {
		goto e
	}
	if f == 0 {
		goto e
	}
	base.MemoryCopy(m, c+2212, r, f)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3236, 4))) = f
	S = s + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(2200), 4))), u(S))
a:
	Y = 1
	base.AtomicStore32_8(m, d, i(1060), Y)
	aa = *I(p.Add(a, u(l0)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	base.AtomicStore32_8(m, aa, i(1060), ab)
	ac = i(*B(p.Add(a, v(u(l0))+28)))
	if ac != 1 {
		goto l
	}
	z = 0
	*I(p.Add(a, v(u(l0))+24)) = z
	*B(p.Add(a, v(u(l0))+28)) = b(z)
	ad = *I(p.Add(a, v(u(l0))+12))
	Fn9058(m, ad)
	a = m.M
	*J(p.Add(a, v(u(l0))+12)) = 0
l:
	return l0
c:
	m.ExcPending = 0
	m.G0 = A
	Fn8954(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn22752(m, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	goto d
i:
	if c == 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(d))+1032))
	k = *I(p.Add(a, v(u(d))+1036))
	T = 2200
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(2200), 4)))))
	x = V & -4
	W = x | 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(2200), 4))), u(W))
	y = 1024
	if u(k) < u(y) {
		goto n
	}
	g = y
o:
	if w == 0 {
		goto b
	}
	if k == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, c+2212, w, g)
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3236, 4))) = g
	X = x + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(2200), 4))), u(X))
	goto a
j:
	f = h
	goto k
n:
	g = k
	goto o
m:
	return 0
}
func Fn23236(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, f, g, h, k, l, b, n, o, q, r, d, s, t i
	var w j
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4))) = f
	*I(p.Add(a, v(u(l1))+8)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l2
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g != 3 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1264, 4)))
	if h == 0 {
		goto a
	}
	k = *I(p.Add(a, u(l2)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 4)))
	b = m.T0[l].(func(*base.Module, i) i)(m, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0+1264)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = w
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0+1272)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1264, 8))) = 0
	q = *I(p.Add(a, v(u(l0))+1260))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1272, 4))) = l0 + 1268
	r = *I(p.Add(a, v(u(l0))+1252))
	*I(p.Add(a, v(u(l0))+1252)) = r + 1
	d = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 224, 4))) = 0
	*I(p.Add(a, v(u(l0))+1260)) = d + 224
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4))) = l0 + 1300
	s = Fn23237(m, l0+1344, c+12)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = c + 16
		return s
	}
b:
	return 0
}
func Fn23281(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, h, j, k, c, l, d, n, o, q, b, r, s, t, e i
	var w i
	f = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	h = *I(p.Add(a, v(u(l0))+28))
	if u(g) <= u(h) {
		goto b
	}
	j = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(l-d) < 8 {
		goto c
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
d:
	if b != 0 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 0
a:
	*I(p.Add(a, v(u(l0))+28)) = l1
	return
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if e == 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	*I(p.Add(a, v(u(l0))+40)) = w
	goto a
c:
	n = Fn52150(m, c, 8)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = n
		goto d
	}
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l0 + 36
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, v(u(l2))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, v(u(l2))+8)) = t + 1
	goto a
}
func Fn23318(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, h, j, k, c, l, d, n, o, q, b, r, s, t, e i
	var w i
	f = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	h = *I(p.Add(a, v(u(l0))+28))
	if u(g) <= u(h) {
		goto b
	}
	j = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(l-d) < 8 {
		goto c
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
d:
	if b != 0 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 0
a:
	*I(p.Add(a, v(u(l0))+28)) = l1
	return
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if e == 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	*I(p.Add(a, v(u(l0))+112)) = w
	goto a
c:
	n = Fn52150(m, c, 8)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = n
		goto d
	}
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l0 + 104
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, v(u(l2))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, v(u(l2))+8)) = t + 1
	goto a
}
func Fn23738(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, e, n, f, o, q, g, c, k, d, r, s, j, t, l, w i
	var b i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(e) <= u(h) {
		c = h
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, 36, 15078284, 4)))
	f = h
e:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+1+o)), 0, 1))))
	if q&8 == 0 {
		c = f
		goto c
	}
	g = f + 1
	*I(p.Add(a, u(l0))) = g
	if g != e {
		f = g
		goto e
	}
	c = g
c:
	if u(e) <= u(c) {
		b = 1
		goto a
	}
	k = 2
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if d == 95 {
		b = k
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, 36, 15060140, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+d)), 1, 1))))
	if s&3 != 0 {
		b = k
		goto a
	}
	j = 3
	if u((d+-48)&255) < 10 {
		b = j
		goto a
	}
	switch d + -43 {
	case 0, 2:
		b = j
		goto a
	default:
	}
	if u(e-c) < 2 {
		goto d
	}
	if d != 46 {
		goto d
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if 10 <= u((t+-48)&255) {
		goto b
	}
	b = j
a:
	return b
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l<<2)), 10279788, 4)))
	b = w
	goto a
b:
	return 0
d:
	l = (d + -40) & 255
	if u(l) < 5 {
		goto f
	}
	goto b
	goto b
}
func Fn23931(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, A, C, h, j, l, c, n, D, E, F, G, H, J, o, e i
	var b, q, K, L, N, r, O, P, Q, R, S, T, U, s, t, V i
	var W, w, d, x, X, Y, Z, aa, ab, ac, y, f, z i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if g == 0 {
		goto g
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 332, 4)))
	if C != 0 {
		goto e
	}
g:
	h = *I(p.Add(a, v(u(l0))+20))
	j = *I(p.Add(a, v(u(l0))+12))
	l = *I(p.Add(a, v(u(l0))+16))
	if l1 == 0 {
		goto f
	}
	c = l1
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	if n == 0 {
		goto i
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 332, 4)))
	if E != 0 {
		goto b
	}
i:
	F = *I(p.Add(a, v(u(c))+12))
	G = Fn9471(m, F, j)
	a = m.M
	if G != 0 {
		goto b
	}
	H = *I(p.Add(a, v(u(c))+16))
	J = Fn9471(m, H, l)
	a = m.M
	if J != 0 {
		goto b
	}
	e = c
j:
	if e == 0 {
		goto e
	}
	b = e
k:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	if q == 0 {
		goto l
	}
	K = *I(p.Add(a, v(u(l0))+100))
	if q == K {
		goto a
	}
l:
	if l2 == 0 {
		goto m
	}
	L = 0
	N = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if N == L {
		goto n
	}
	r = *I(p.Add(a, k[21]))
	O = *I(p.Add(a, v(u(b))+20))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 112, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 32, 4)))
	R = m.T0[Q].(func(*base.Module, i, i, i) i)(m, r, h, O)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto o
	}
	s = R
p:
	if s != 0 {
		goto a
	}
m:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4)))
	if t == 0 {
		goto a
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 500, 1))))
	if V != 0 {
		goto a
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 568, 1))))
	if W != 1 {
		z = b
		goto q
	}
a:
	w = *I(p.Add(a, v(u(b))+4))
	if w == 0 {
		goto c
	}
	d = w
r:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	if x == 0 {
		goto s
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 332, 4)))
	if Y != 0 {
		goto d
	}
s:
	Z = *I(p.Add(a, v(u(d))+12))
	aa = Fn9471(m, Z, j)
	a = m.M
	if aa != 0 {
		goto d
	}
	ab = *I(p.Add(a, v(u(d))+16))
	ac = Fn9471(m, ab, l)
	a = m.M
	if ac != 0 {
		goto d
	}
	f = d
t:
	if f != 0 {
		b = f
		goto k
	}
e:
	z = 0
q:
	return z
f:
	e = 0
	goto j
b:
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto h
	}
	goto f
n:
	T = *I(p.Add(a, v(u(b))+20))
	U = Fn9471(m, h, T)
	a = m.M
	s = U
	goto p
o:
	return 0
c:
	f = 0
	goto t
d:
	y = *I(p.Add(a, v(u(d))+4))
	if y != 0 {
		d = y
		goto r
	}
	goto c
	goto c
}
func Fn23962(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, l, e, n, f, o, g, b, h, q, r, s, j, t, k i
	var w, x, y, z i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if c != 0 {
		goto c
	}
	e = 0
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if e != n {
		goto e
	}
	*I(p.Add(a, u(l1))) = 0
e:
	if c == 0 {
		goto f
	}
	f = 0
	*I(p.Add(a, v(u(d))+16)) = f
	*I(p.Add(a, v(u(d))+12)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = f
f:
	Fn23109(m, d+4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l1)))
	if g == 0 {
		goto g
	}
	b = g
h:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4)))
	q = *I(p.Add(a, v(u(b))+144))
	if q == 0 {
		goto i
	}
	if h == 0 {
		goto b
	}
i:
	r = *I(p.Add(a, v(u(b))+120))
	if r != 0 {
		goto b
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1070, 1))))
	if s != 0 {
		goto b
	}
	if h != 0 {
		goto j
	}
	*I(p.Add(a, v(u(b))+100)) = 0
j:
	*I(p.Add(a, v(u(b))+644)) = 0
b:
	j = *I(p.Add(a, v(u(b))+4))
	if j != 0 {
		b = j
		goto h
	}
g:
	Fn23920(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = l0 + 776
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	Fn15023(m, k, 0, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	Fn15023(m, k, 1, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = l
	goto d
a:
	return
}
func Fn24221(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, c, b, r, f, g, d, k, l, n, e, s, t, w, x, o i
	var y, h, z, A, B, C, D i
	var E j
	_ = w
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, u(l0)))
	r = base.I32_div_s(c-b, i(-12))
	f = q + r*12
	if c == b {
		h = b
		goto a
	}
	g = b
	d = f
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10283884
	k = 4
	E = *J(p.Add(a, base.MemoryEA(m, v(u(g+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+k)), 0, 8))) = E
	l = 12
	n = g + l
	if n != c {
		g = n
		d = d + l
		goto b
	}
	e = b
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	o = e + 12
	if o != c {
		e = o
		goto c
	}
	y = *I(p.Add(a, u(l0)))
	h = y
a:
	*I(p.Add(a, v(u(l1))+4)) = f
	*I(p.Add(a, v(u(l0))+4)) = h
	*I(p.Add(a, u(l0))) = f
	*I(p.Add(a, v(u(l1))+4)) = h
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = A
	*I(p.Add(a, v(u(l1))+8)) = z
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = C
	*I(p.Add(a, v(u(l1))+12)) = B
	D = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = D
	return
d:
	return
}
func Fn25199(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, d, E, F, G, e, o, c, q, g, r, s, h, k, t, H i
	var K, w, L, x, l, N, y, O, P, n, z, Q, R, A, S, T i
	var U, C, V, W, X, Y, f i
	var Z, aa j
	_ = X
	D = m.G0
	d = D - 16
	m.G0 = d
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 1706, 1))))
	if F == 0 {
		goto e
	}
	f = 0
a:
	m.G0 = d + 16
	return f
e:
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(G)
	*I(p.Add(a, v(u(d))+8)) = 0
	*I(p.Add(a, v(u(d))+4)) = l0
f:
	e = d + 4
	o = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))) = b(base.B2i32(c == o))
	q = *I(p.Add(a, u(e)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 148, 4)))
	if g == o {
		goto g
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	if u(r) < u(c) {
		goto h
	}
	s = r
i:
	h = c
	k = c << 2
j:
	if s == h {
		goto c
	}
	t = h + 1
	*I(p.Add(a, v(u(e))+4)) = t
	H = *I(p.Add(a, v(u(g))+24))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H+k)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 100, 4)))
	if w == 0 {
		h = t
		k = k + 4
		goto j
	}
	x = w
k:
	l = x
l:
	if l == 0 {
		goto m
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1706, 1))))
	if N != 1 {
		goto f
	}
	y = *I(p.Add(a, v(u(l0))+100))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 44, 4))) = l1
	O = Fn27322(m, y)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != 0 {
		goto d
	}
m:
	n = 0
	z = *I(p.Add(a, v(u(l0))+100))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 1706, 1))))
	if Q != 0 {
		f = n
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 300, 4)))
	if A == 0 {
		goto n
	}
	Z = *J(p.Add(a, v(u(l0))+48))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 104, 8)))
	if Z&aa != 0 {
		f = n
		goto a
	}
n:
	S = Fn27316(m, l1, z)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S != 0 {
		goto d
	}
	U = *I(p.Add(a, v(u(l0))+100))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 260, 4)))
	X = m.T0[W].(func(*base.Module, i, i) i)(m, C, 25)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	f = n
	goto a
d:
	f = 1
	goto a
o:
	L = *I(p.Add(a, v(u(q))+100))
	x = L
	goto k
c:
	l = 0
	goto l
g:
	*I(p.Add(a, v(u(e))+4)) = c + 1
	if c == 0 {
		goto o
	}
	goto c
h:
	s = c
	goto i
b:
	return 0
}
func Fn25361(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, f, k, d, g, l, n, o, e, q, r, s, t, w, x i
	var y, z, A, C, D, E i
	var F j
	_ = r
	h = m.G0
	c = h - 16
	m.G0 = c
	f = Fn25362(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	d = f
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	if l == 0 {
		goto d
	}
	Fn25358(m, l0, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	o = *I(p.Add(a, v(u(d))+20))
	e = Fn9646(m, c+4, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn25355(m, l0+4332, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if -1 < z {
		goto f
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	C = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, A, C&2147483647)
	a = m.M
f:
	if g != 0 {
		d = g
		goto c
	}
b:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4352, 4)))
	if D != 0 {
		goto g
	}
	E = 0
	*B(p.Add(a, v(u(l0))+904)) = b(E)
g:
	m.G0 = c + 16
	return
a:
	return
e:
	t = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if -1 < w {
		goto h
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, x, y&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn25463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, j, l, n, o, f, g, q, r, s, t, w, x, y, z, A i
	var e, h, C, d, D, E, F, G, J, K, L, N, O, P, Q, b i
	c = 0
	if l1 == c {
		b = c
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 324, 4)))
	if l != 0 {
		b = c
		goto a
	}
	if l3 == 0 {
		b = c
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 4)))
	if n&262144 == 0 {
		b = c
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 1))))
	if o&1 == 0 {
		b = c
		goto a
	}
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 56, 4)))
	r = *I(p.Add(a, k[22]))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i) i)(m, g, q, r)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		b = f
		goto a
	}
	y = *I(p.Add(a, v(u(l4))+12))
	if y != 1 {
		b = f
		goto a
	}
	z = *I(p.Add(a, v(u(l4))+52))
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 2))))
	if A != 0 {
		b = f
		goto a
	}
	e = 0
	h = *I(p.Add(a, k[16]))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	E = *I(p.Add(a, k[23]))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 112, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 32, 4)))
	J = m.T0[G].(func(*base.Module, i, i, i) i)(m, h, D, E)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 0 {
		b = e
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if L != 8 {
		b = e
		goto a
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 1))))
	if N&32 == 0 {
		b = e
		goto a
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 1))))
	if O != 0 {
		b = e
		goto a
	}
	P = i(*B(p.Add(a, v(u(d))+40)))
	if P&1 == 0 {
		b = e
		goto a
	}
	Q = *I(p.Add(a, u(d)))
	b = base.B2i32(Q == 4)
a:
	return b
b:
	return 0
}
func Fn25484(m *base.Module, l0 int32, l1 int32) {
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
	Fn25545(m, k, l1)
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
func Fn25545(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, j, d, k, e, f, b, l, g i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1016, 4)))
	c = h + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 4))) = c
	*I(p.Add(a, v(u(l1))+1016)) = c
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 524, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	if d != 0 {
		goto a
	}
	e = 0
b:
	*I(p.Add(a, v(u(l0))+468)) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 4)))
	if f == 0 {
		goto c
	}
	b = f
d:
	Fn25484(m, b, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if g != 0 {
		b = g
		goto d
	}
c:
	return
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 468, 4)))
	e = k + 1
	goto b
e:
	return
}
func Fn25560(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, c, x, f, y, z, b, j, A, B, C, D, E, l, F, g i
	var d, G, n, o, q, r, H, K, L, h, N, s, t, e i
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5884, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	f = *I(p.Add(a, v(u(c))+4))
	if u(x-f) < 16 {
		goto c
	}
	*I(p.Add(a, v(u(c))+4)) = f + 16
	b = f
d:
	j = 1
	if b == 0 {
		e = j
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = b
	A = *I(p.Add(a, v(u(l0))+v(k[24])))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	*I(p.Add(a, u(b))) = B
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	D = Fn25561(m, b, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		e = j
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if l == 0 {
		goto e
	}
	F = *I(p.Add(a, v(u(b))+8))
	g = l
	d = F
f:
	G = *I(p.Add(a, v(u(b))+12))
	if d != G {
		h = d
		goto g
	}
	n = 1
	o = d << (uint(n) % 32)
	q = 20
	if u(q) < u(o) {
		goto h
	}
	r = q
i:
	H = Fn25561(m, b, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if H != 0 {
		e = n
		goto a
	}
	L = *I(p.Add(a, v(u(b))+8))
	h = L
g:
	N = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(N+h<<2)), 0, 4))) = g
	s = h + 1
	*I(p.Add(a, v(u(b))+8)) = s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if t != 0 {
		g = t
		d = s
		goto f
	}
e:
	e = 0
a:
	return e
c:
	y = Fn52150(m, c, 16)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		b = y
		goto d
	}
b:
	return 0
h:
	r = o
	goto i
}
func Fn25650(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, n, g, h, d, B, o, C, D, E, F, G, H, K, q i
	var L, N, O, r, s, t, k, w, P, b i
	var x, Q, l, e, y, z, A j
	c = 0
	if l0 != 0 {
		goto c
	}
	f = l1
d:
	if f == 0 {
		b = c
		goto a
	}
	if l1 != 0 {
		goto e
	}
	n = l0
f:
	if l0 != 0 {
		goto g
	}
	g = l1
h:
	if g == 0 {
		b = c
		goto a
	}
	h = g
	d = f
	x = 0
i:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 80, 4)))
	G = m.T0[F].(func(*base.Module, i, i, i) i)(m, o, D, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G == 0 {
		b = c
		goto a
	}
	K = *I(p.Add(a, v(u(d))+12))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 188, 4)))
	Q = m.T0[N].(func(*base.Module, i) j)(m, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	l = Q | x
	r = *I(p.Add(a, u(d)))
	if r == 0 {
		goto j
	}
	s = *I(p.Add(a, u(h)))
	if s != 0 {
		h = s
		d = r
		x = l
		goto i
	}
j:
	if 4611686018427387903 < v(l) {
		b = c
		goto a
	}
	e = l & -2305843009213693953
	if e == 0 {
		b = c
		goto a
	}
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 8)))
	if y&e != 0 {
		w = l2
		A = y
		goto k
	}
	t = l2
l:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 212, 4)))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 8)))
	if z&e == 0 {
		t = k
		goto l
	}
	w = k
	A = z
k:
	if e != A {
		b = c
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 100, 4)))
	b = P
a:
	return b
c:
	f = l0
	goto d
e:
	n = l1
	goto f
g:
	g = n
	goto h
b:
	return 0
}
func Fn25674(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, l, x, y, b, n, o, q, d, e, r, s, f, z i
	var t, w, g, h, A i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
	j = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, v(u(l0))+4))
	k = (j - c) >> 2
	if u(k) < 3 {
		d = j
		e = c
		r = k
		goto c
	}
	l = c
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9018(m, x, 65536)
	a = m.M
	y = *I(p.Add(a, v(u(l0))+4))
	b = y + 4
	*I(p.Add(a, v(u(l0))+4)) = b
	n = *I(p.Add(a, v(u(l0))+8))
	o = 2
	q = (n - b) >> (uint(o) % 32)
	if u(o) < u(q) {
		l = b
		goto d
	}
	d = n
	e = b
	r = q
c:
	switch r + -1 {
	case 0:
		s = 8
		goto a
	case 1:
		goto e
	default:
	}
f:
	if e == d {
		goto b
	}
	f = e
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9018(m, z, 65536)
	a = m.M
	t = f + 4
	if t != d {
		f = t
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, v(u(l0))+8))
	if w == g {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = g + (w-g+3)&-4
b:
	h = *I(p.Add(a, u(l0)))
	if h == 0 {
		goto h
	}
	A = *I(p.Add(a, v(u(l0))+12))
	Fn9018(m, h, A-h)
	a = m.M
h:
	return l0
a:
	*I(p.Add(a, v(u(l0))+16)) = s
	goto f
e:
	s = 16
	goto a
}
func Fn25763(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, q, f, g, h, k, r, s, t, e, w, b, l, x, y, n i
	var z, A, B, C, o i
	var D, E, c j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != q {
		e = d
		goto a
	}
	f = 1
	g = d << (uint(f) % 32)
	h = 20
	if u(h) < u(g) {
		goto b
	}
	k = h
c:
	r = Fn25801(m, l0, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	if r != 0 {
		o = f
		goto e
	}
	t = *I(p.Add(a, v(u(l0))+8))
	e = t
a:
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	w = *I(p.Add(a, v(u(l0))+4))
	b = w + e*80
	base.MemoryCopy(m, b, l1, i(48))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = D
	l = l1 + 56
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = E
	c = 0
	*J(p.Add(a, u(l))) = c
	*J(p.Add(a, v(u(l1))+48)) = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = x
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = y
	n = l1 + 72
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = A
	B = *I(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(l1))+64)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = c
	*I(p.Add(a, v(u(l1))+48)) = B
	C = *I(p.Add(a, v(u(b))+64))
	*I(p.Add(a, v(u(l1))+64)) = C
	o = 0
e:
	return o
b:
	k = g
	goto c
d:
	return 0
}
func Fn25899(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32 {
	a := m.M
	var o, b, k, q, l, e, g, r, c, s, t, w, x, y, z, A i
	var B, C, h, n, f, D, d i
	var E, F j
	o = m.G0
	b = o - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	if k != 0 {
		goto d
	}
	d = 0
a:
	m.G0 = b + 16
	return d
d:
	q = *I(p.Add(a, v(u(l3))+4))
	l = k << 2
	e = q
	g = 0
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	c = Fn25931(m, r, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*I(p.Add(a, u(e))) = c
	if c != 0 {
		goto f
	}
	d = 1
	goto a
c:
	f = 0
	if h&1 == f {
		d = f
		goto a
	}
	Fn25920(m, b, l0, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if l3 == b {
		d = f
		goto a
	}
	E = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l3))) = E
	F = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8))) = F
	d = f
	goto a
b:
	return 0
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 116, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 12 {
		h = g
		goto g
	}
	z = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 672, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	h = base.B2i32(B == 14) | g
g:
	n = l + -4
	if n != 0 {
		l = n
		e = e + 4
		g = h
		goto e
	}
	goto c
	goto c
}
func Fn26306(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, l, x, y, b, n, o, q, d, e, r, s, f, z i
	var t, w, g, h, A i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
	j = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, v(u(l0))+4))
	k = (j - c) >> 2
	if u(k) < 3 {
		d = j
		e = c
		r = k
		goto c
	}
	l = c
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9018(m, x, 4096)
	a = m.M
	y = *I(p.Add(a, v(u(l0))+4))
	b = y + 4
	*I(p.Add(a, v(u(l0))+4)) = b
	n = *I(p.Add(a, v(u(l0))+8))
	o = 2
	q = (n - b) >> (uint(o) % 32)
	if u(o) < u(q) {
		l = b
		goto d
	}
	d = n
	e = b
	r = q
c:
	switch r + -1 {
	case 0:
		s = 512
		goto a
	case 1:
		goto e
	default:
	}
f:
	if e == d {
		goto b
	}
	f = e
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9018(m, z, 4096)
	a = m.M
	t = f + 4
	if t != d {
		f = t
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, v(u(l0))+8))
	if w == g {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = g + (w-g+3)&-4
b:
	h = *I(p.Add(a, u(l0)))
	if h == 0 {
		goto h
	}
	A = *I(p.Add(a, v(u(l0))+12))
	Fn9018(m, h, A-h)
	a = m.M
h:
	return l0
a:
	*I(p.Add(a, v(u(l0))+16)) = s
	goto f
e:
	s = 1024
	goto a
}
func Fn26623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, l, n, o, q, c, f, e, r, s, g, t, h, d, w, x i
	var y, j, z i
	_ = r
	k = Fn26622(m, l0, l2, l3, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k == 0 {
		goto a
	}
	if l4 == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n == 0 {
		goto a
	}
	Fn24174(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if l2 == 1 {
		goto d
	}
	q = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(q+544)), 0, 4)))
	if c == 0 {
		goto e
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1156, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1160, 4)))
	r = 2200
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(2200), 4)))))
	g = s & -4
	t = g | 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(2200), 4))), u(t))
	h = 1024
	if u(e) < u(h) {
		goto f
	}
	d = h
g:
	if f == 0 {
		goto b
	}
	if e == 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, c+2212, f, d)
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3236, 4))) = d
	w = g + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(2200), 4))), u(w))
e:
	x = 1
	base.AtomicStore32_8(m, l0, i(1060), x)
d:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if y != 1 {
		goto a
	}
	j = 0
	*I(p.Add(a, v(u(l1))+12)) = j
	*B(p.Add(a, v(u(l1))+16)) = b(j)
	z = *I(p.Add(a, u(l1)))
	Fn9058(m, z)
	a = m.M
	*J(p.Add(a, u(l1))) = 0
a:
	return
c:
	return
f:
	d = e
	goto g
}
func Fn26677(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, q, e, r, s, t, h, b, d, w, x, y, z, k, f, A i
	var l, C, n, D, E, F, G, H, J, K, c, o, g i
	j = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if q != 0 {
		g = j
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, v(u(l0))+4))
	if r != 6 {
		h = e
		goto d
	}
	if e == 0 {
		h = e
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 4)))
	if s != 0 {
		g = j
		goto b
	}
	t = *I(p.Add(a, v(u(e))+4))
	h = t
d:
	if h == 0 {
		g = j
		goto b
	}
	b = 0
	d = h
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4)))
	if w != 0 {
		goto c
	}
	x = *I(p.Add(a, v(u(d))+144))
	if x != 0 {
		c = b
		goto a
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1070, 1))))
	if y&1 != 0 {
		c = b
		goto a
	}
	z = *I(p.Add(a, v(u(d))+120))
	if z != 0 {
		c = b
		goto a
	}
	k = *I(p.Add(a, v(u(d))+100))
	if k == 0 {
		c = b
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if f == 0 {
		c = b
		goto a
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 584, 1))))
	if A != 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(f))+156))
	if l == 0 {
		goto c
	}
	if b != 0 {
		goto f
	}
	c = f + 156
a:
	o = *I(p.Add(a, v(u(d))+4))
	if o != 0 {
		b = c
		d = o
		goto e
	}
	g = c
b:
	return g
c:
	return 0
f:
	C = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	F = *I(p.Add(a, v(u(f))+160))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 112, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	J = m.T0[H].(func(*base.Module, i, i, i, i, i) i)(m, n, D, E, l, F)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto g
	}
	if J != 0 {
		g = C
		goto b
	}
	c = b
	goto a
g:
	return 0
}
func Fn26750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, q, g, h, e, b, r, s, k, t, c, w, x, y, z, A i
	var B, C, D, E, d, l, n, o i
	var F j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	if l3 != 0 {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if q != 0 {
		goto b
	}
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if g == h {
		n = f
		goto g
	}
	e = g
	b = f
h:
	r = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	k = 2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r+s<<(uint(k)%32)+i(u(e)>>6)&67108860)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(t+e&255<<(uint(k)%32))), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 116, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y != 3 {
		d = b
		goto a
	}
	A = *I(p.Add(a, u(c)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 188, 4)))
	F = m.T0[B].(func(*base.Module, i) j)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if F == 0 {
		d = b
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4)))
	E = *I(p.Add(a, u(l0)))
	if D != E {
		d = b
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
	d = b + 4
a:
	l = e + 1
	if h != l {
		e = l
		b = d
		goto h
	}
	n = d
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 380, 4)))
	if l2 == 0 {
		goto d
	}
	if o != 1 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+380)) = 2
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
b:
	return 0
c:
	return 0
d:
	if o == 2 {
		goto b
	}
	goto e
	goto e
}
func Fn27291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, c, k, l, n, o, q, f, r, s, t, w, x, y, z, A i
	var d i
	var g, e, C j
	h = m.G0
	c = h - 16
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if k != 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if q == 0 {
		goto d
	}
a:
	f = 1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = r | f
	d = f
b:
	m.G0 = c + 16
	return d
c:
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(s)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	e = m.T0[w].(func(*base.Module, i, i, i) j)(m, l1, l0, c+15)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = e
	if e != 0 {
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = y | 2
g:
	d = base.B2i32(e == 0)
	goto b
d:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = g
	d = 0
	goto b
e:
	return 0
f:
	z = i(*B(p.Add(a, v(u(c))+15)))
	if z != 1 {
		goto h
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = A | 4
h:
	C = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8))) = C
	goto g
}
func Fn27296(m *base.Module, l0 int64) int64 {
	a := m.M
	var h, b, k, l, c, n, o, d, e, q, r, s, t, w, x, y i
	var z, A, B, C, D, f, g i
	var E j
	_ = n
	h = m.G0
	b = h - 48
	m.G0 = b
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+384)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1764, 4)))
	n = Fn27284(m, l0, b+8, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = b + 8
	e = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	E = m.T0[r].(func(*base.Module, i, i, i) j)(m, e, d, b+7)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	m.T0[w].(func(*base.Module, i, i, j))(m, c, d, E)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
		z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
		A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
		B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
		C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
		D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
		m.G0 = b + 48
		f = 100
		g = 10000
		return base.I64_extend_i32_u(A+(z*f+y*g))*1000000 + base.I64_extend_i32_u(D+(C*f+B*g))
	}
a:
	return 0
}
func Fn27303(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, n, o, q, c, r, s, t, w, b, x, y, z, A, C i
	var D, E, F, f, d, G, H, J, K, g, L, e, N, O, h, P i
	var Q, R, S, T, j i
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if k != 1 {
		goto b
	}
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 796, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	c = 129
d:
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 804, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	b = c
f:
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 796, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		d = b
		goto g
	}
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 804, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto h
	}
	f = b | 4
i:
	d = f
g:
	G = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 800, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto j
	}
	g = d
k:
	return g
b:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 111, 1))))
	if L&8 != 0 {
		goto l
	}
	e = 33
m:
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 280, 4)))
	h = m.T0[O].(func(*base.Module, i) i)(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 116, 4)))
	S = m.T0[R].(func(*base.Module, i) i)(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 1 {
		goto n
	}
	j = e
o:
	return j
a:
	return 0
c:
	c = 131
	goto d
e:
	b = c | 8
	goto f
h:
	f = b
	goto i
j:
	g = d | 16
	goto k
l:
	e = 65
	goto m
n:
	j = e | 256
	goto o
}
func Fn27412(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, b, e, c, f, s, g, h, l, t, w, x, y, n, z i
	var A, C, D, d, E, o, F, G, H, K, L, N i
	var O, P, Q, R j
	_ = C
	q = m.G0
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if r != 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if e == 0 {
		goto c
	}
	c = e
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 4)))
	Fn26739(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	O = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 6080, 8)))
	P = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 144, 8)))
	*J(p.Add(a, v(u(g))+v(k[25]))) = O + P
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 520, 4)))
	if h != 0 {
		c = h
		goto d
	}
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(b))+16))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(b))+16))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 1))))
	if E != 1 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	F = *I(p.Add(a, u(d)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 6080, 8)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 300, 4)))
	R = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 144, 8)))
	*J(p.Add(a, v(u(o))+v(k[25]))) = Q + R
b:
	return l0
a:
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
}
func Fn27458(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, c, L, N, q, O, P, r, Q, R, S, g, h, f, s, l i
	var T, t, V, w, x, W, X, Y, Z, y, aa, ab, ac, ad, ae, d i
	var z, af, ag, n, e, A, C, ah, ai, D, E i
	var aj, F, G, H, o j
	_ = Y
	K = m.G0
	c = K - 96
	m.G0 = c
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 5896, 1))))
	if L != 1 {
		F = 0
		goto c
	}
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 5904, 8)))
	F = aj
c:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 32, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 40, 4)))
	r = m.T0[P].(func(*base.Module, i) i)(m, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 56, 8)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 64, 8)))
	R = *I(p.Add(a, v(u(l1))+1756))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 52, 4)))
	g = 1134
	h = 0
	f = -40
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[13]))), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[14]))), 0, 4)))
	if g < l {
		goto b
	}
	if s+l <= g {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	t = 2
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T+(g-l)<<(uint(t)%32)+h<<(uint(t)%32))), 0, 4)))
	x = V
e:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 628, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = X
	*U(p.Add(a, v(u(c))+4)) = u(H)
	*U(p.Add(a, u(c))) = u(G)
	Y = Fn9423(m, c+16, 80, x, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = Fn24176(m, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 80, 4)))
	ad = m.T0[ac].(func(*base.Module, i, i) i)(m, y, 2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto f
	}
	o = H
g:
	*J(p.Add(a, v(u(l1))+v(k[26]))) = o
	d = *I(p.Add(a, v(u(l1))+v(k[27])))
	z = c + 16
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if u(af+-3) < 2 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 616, 8))) = F
	*J(p.Add(a, v(u(d))+608)) = o
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 628, 4)))
	*I(p.Add(a, v(u(d))+624)) = ag
	n = d + 76
	if z == 0 {
		goto i
	}
	e = 0
j:
	A = n + e
	if e == 511 {
		goto k
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(C)
	if C != 0 {
		e = e + 1
		goto j
	}
l:
	ai = Fn9478(m, n)
	a = m.M
	E = ai
m:
	*I(p.Add(a, v(u(d))+72)) = 1
	*I(p.Add(a, v(u(d))+588)) = E
h:
	m.G0 = c + 96
	return 0
a:
	return 0
n:
	x = 433701
	goto e
b:
	w = f + 4
	if w != 0 {
		h = s + h
		f = w
		goto d
	}
	goto n
f:
	o = G
	goto g
i:
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(D)
	E = D
	goto m
k:
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(ah)
	goto l
}
func Fn27698(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, t, c, w, d, x, f, k, l, n, g, e, h, y, z, j i
	var A, o, q, r, s i
	_ = w
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = b
	*J(p.Add(a, v(u(l0))+12)) = 0
	*I(p.Add(a, v(u(l0))+4)) = 1
	*I(p.Add(a, u(l0))) = l1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	c = *I(p.Add(a, v(u(l1))+8))
	w = base.B2i32(c < b)
	if c < b {
		goto b
	}
	d = c
c:
	*I(p.Add(a, v(u(l0))+8)) = d
	if d < 1 {
		goto a
	}
	x = *I(p.Add(a, v(u(l1))+12))
	f = l1 + 12
	if c < b {
		goto d
	}
	k = f
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, v(u(l0))+12)) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	*I(p.Add(a, v(u(l0))+16)) = n
	g = b
	e = n
	h = 4
f:
	if e == 0 {
		goto g
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*I(p.Add(a, v(u(l0))+20)) = y
	z = *I(p.Add(a, u(e)))
	*I(p.Add(a, v(u(l0))+16)) = z
	return l0
b:
	d = t
	goto c
a:
	*I(p.Add(a, v(u(l0))+20)) = 0
	return l0
d:
	k = x
	goto e
g:
	*I(p.Add(a, v(u(l0))+4)) = g + 2
	j = g + 1
	if d <= j {
		s = 0
		goto h
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if c < b {
		goto i
	}
	o = f
j:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+h)), 0, 4)))
	*I(p.Add(a, v(u(l0))+12)) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	*I(p.Add(a, v(u(l0))+16)) = r
	s = r
h:
	if d != j {
		g = j
		e = s
		h = h + 4
		goto f
	}
	goto a
i:
	o = A
	goto j
}
func Fn28417(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, d, n, o, e, h, q, r, j, s, t, w, x, y, z, A i
	var C, k, D, E, f, F, G, g, H, J, K, L, c i
	l = m.G0
	d = l - 16
	m.G0 = d
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+384)), 0, 4)))
	e = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(q+r<<2)), 0, 4)))
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i, i) i)(m, j, l1, s, 15060140)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		c = e
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = Fn25290(m, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if A == 0 {
		c = e
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 56, 4)))
	f = Fn14820(m, D, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if f == 0 {
		goto c
	}
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(G)
	if f == 121 {
		c = e
		goto a
	}
	g = 1
	H = *I(p.Add(a, v(u(l0))+4))
	J = Fn27328(m, o, H, f, g, 0, d+15)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 0 {
		c = g
		goto a
	}
	L = i(*B(p.Add(a, v(u(d))+15)))
	if L&1 != 0 {
		c = g
		goto a
	}
c:
	c = 0
a:
	m.G0 = d + 16
	return c
b:
	return 0
}
func Fn28647(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, c, n, e, f, o, g, h, q, r, s, j, k, t, w i
	var x, y, z, d i
	l = m.G0
	b = l - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if n != 0 {
		goto c
	}
	e = 0
	f = Fn28611(m, c, e, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = f
	j = f
d:
	if j != -1 {
		goto e
	}
	k = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	if t != 2013 {
		d = k
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, 0, 14842044, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 94943
	x = m.G4
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = y
	Fn28603(m, c, 2013, 1081172, w, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = k
b:
	m.G0 = b + 16
	return d
c:
	g = 0
	h = l0 + 36
	q = Fn28608(m, c, g, g, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 1 {
		goto f
	}
	d = 2
	goto b
a:
	return 0
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = s
	goto d
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4))) = 15998
	d = 1
	goto b
}
func Fn28659(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, e, q, r, f, s, j, t, w, k, x, y, c, z, g i
	var l, h, A, d i
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if n == 1 {
		o = *I(p.Add(a, v(u(l0))+32))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
		e = 0
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		q = *I(p.Add(a, v(u(l0))+36))
		*I(p.Add(a, v(u(l0))+36)) = e
		*I(p.Add(a, v(u(l0))+32)) = e
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
		*I(p.Add(a, v(u(l0))+44)) = r + 1
		return q
	}
	f = *I(p.Add(a, v(u(l0))+20))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if s != 0 {
		goto d
	}
	j = 0
	t = Fn28658(m, l0, j, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t != 0 {
		d = -1
		goto a
	}
d:
	k = -1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 884, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	c = m.T0[y].(func(*base.Module, i) i)(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if c == -1 {
		d = k
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = c
	g = *I(p.Add(a, v(u(f))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if l == 254 {
		d = k
		goto a
	}
	if c != 0 {
		goto e
	}
	h = 0
c:
	A = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, v(u(l0))+44)) = A + 1
	d = h
a:
	return d
b:
	return 0
e:
	if l != 1 {
		h = c
		goto c
	}
	*I(p.Add(a, u(l1))) = g + 1
	h = c + -1
	goto c
}
func Fn29534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var Q, c, R, S, T, x, U, V, W, X, f, h, y, z, d, A i
	var k, l, C, n, o, Y, D, Z, aa, ab, ac, E, ad, ae, af, ag i
	var g, q, F, G, e, H, r, s, K, t, w, ah, L, ai, aj, ak i
	var N, O, P i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA j
	_, _ = aa, aj
	Q = m.G0
	c = Q - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = l6
	base.MemoryCopy(m, c+8, l2, i(160))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 224, 4)))
	S = *I(p.Add(a, v(u(l4))+220))
	if S != 1 {
		goto a
	}
	T = Fn29563(m, l0)
	a = m.M
	if T == 2 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	W = Fn29554(m, l5)
	a = m.M
	X = Fn29558(m, U, V, W)
	a = m.M
	f = c + 8
	h = l4 + 32
	switch X + 1 {
	case 0:
		goto j
	case 1:
		z = 0
		goto k
	case 2:
		y = 2
		goto c
	default:
	}
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4))) = 3
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l4+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	*J(p.Add(a, u(f))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 8)))
	*J(p.Add(a, v(u(f))+56)) = an
	N = 136
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l4+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = ao
	O = 144
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l4+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l4+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+N)), 0, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l4+168)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = as
	z = 1
k:
	if z == 0 {
		goto a
	}
	d = c + 8
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	switch A + -2 {
	case 0:
		goto m
	case 1:
		k = 2
		goto d
	default:
		l = A
	}
n:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	switch C + -2 {
	case 0:
		goto o
	case 1:
		n = 2
		goto e
	default:
		o = C
	}
p:
	if u(l+-1) < 2 {
		goto q
	}
	if 1 < u(o+-1) {
		goto r
	}
q:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(d))+16)) = Y
r:
	D = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 1))) = b(base.B2i32(o != D))
	*B(p.Add(a, v(u(d))+92)) = b(base.B2i32(l != D))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aa = Fn29517(m, Z, c+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto f
	}
a:
	if R != 1 {
		goto b
	}
	ac = Fn29563(m, l1)
	a = m.M
	if ac == 2 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	af = Fn29557(m, l5)
	a = m.M
	ag = Fn29558(m, ad, ae, af)
	a = m.M
	g = c + 8
	q = l4 + 32
	switch ag + 1 {
	case 0:
		goto s
	case 1:
		G = 0
		goto t
	case 2:
		F = 2
		goto g
	default:
	}
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4))) = 3
	at = *J(p.Add(a, base.MemoryEA(m, v(u(l4+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*J(p.Add(a, u(g))) = au
	av = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8))) = av
	P = 80
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l4+P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = aw
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(l4+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 8))) = ax
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l4+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = aA
	G = 1
t:
	if G == 0 {
		goto b
	}
	e = c + 8
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	switch H + -2 {
	case 0:
		goto v
	case 1:
		r = 2
		goto h
	default:
		s = H
	}
w:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	switch K + -2 {
	case 0:
		goto x
	case 1:
		t = 2
		goto i
	default:
		w = K
	}
y:
	if u(s+-1) < 2 {
		goto z
	}
	if 1 < u(w+-1) {
		goto A
	}
z:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(e))+16)) = ah
A:
	L = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 1))) = b(base.B2i32(w != L))
	*B(p.Add(a, v(u(e))+92)) = b(base.B2i32(s != L))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aj = Fn29517(m, ai, c+8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto f
	}
b:
	m.G0 = c + 176
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4))) = y
	goto l
j:
	y = 1
	goto c
d:
	*I(p.Add(a, v(u(d))+32)) = k
	l = k
	goto n
m:
	k = 1
	goto d
e:
	*I(p.Add(a, v(u(d))+96)) = n
	o = n
	goto p
o:
	n = 1
	goto e
f:
	return
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4))) = F
	goto u
s:
	F = 1
	goto g
h:
	*I(p.Add(a, v(u(e))+32)) = r
	s = r
	goto w
v:
	r = 1
	goto h
i:
	*I(p.Add(a, v(u(e))+96)) = t
	w = t
	goto y
x:
	t = 1
	goto i
}
func Fn29592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, o, ac, d, ad, f, q, ae, O, P, r, s, af, c, ag, Q i
	var t, ah, R, S, ai, g, w, aj, ak, x, al, y, k, am, T, an i
	var z, A, C, ao, U, ap, D, E, F, aq, V, ar, G, as, W, at i
	var K, au, X, av, L, aw, e, ax, l, N, ay, Y, Z i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aa, aL, aM, ab j
	var aN, aO, aP, aQ j
	_, _, _ = ae, ah, ay
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	o = *I(p.Add(a, u(l1)))
	if n|o != 0 {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		s = *I(p.Add(a, v(u(l1))+4))
		if r|s != 0 {
			if n|s != 0 {
				if r|o != 0 {
					if n != 0 {
						if o != 0 {
							if r != 0 {
								if s != 0 {
									aw = 105
									e = -1
									*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = e
									*I(p.Add(a, v(u(l0))+4)) = e
									ax = 0
									*B(p.Add(a, v(u(l0))+1)) = b(ax)
									*B(p.Add(a, u(l0))) = b(aw)
									*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = e
									*I(p.Add(a, v(u(l0))+36)) = e
									aP = *J(p.Add(a, u(l1)))
									*J(p.Add(a, v(u(l0))+20)) = aP
									aQ = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
									*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = aQ
									l = 1
									N = *I(p.Add(a, v(u(l1))+12))
									ay = base.B2i32(N == l)
									if N == l {
										Y = l
									} else {
										Y = e
									}
									*I(p.Add(a, v(u(l0))+16)) = Y
									if N == l {
										Z = -1
									} else {
										Z = 1
									}
									*I(p.Add(a, v(u(l0))+12)) = Z
									return
								}
								ab = 1
								*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = ab
								au = 109
								*H(p.Add(a, u(l0))) = h(au)
								*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = ab
								aN = *J(p.Add(a, u(l1)))
								*J(p.Add(a, v(u(l0))+20)) = aN
								aO = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
								*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = aO
								X = 1
								av = *I(p.Add(a, v(u(l1))+12))
								if av == X {
									L = X
								} else {
									L = -1
								}
								*I(p.Add(a, v(u(l0))+16)) = L
								*I(p.Add(a, v(u(l0))+12)) = L
								return
							}
							aa = 4294967296
							*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = aa
							as = 109
							*H(p.Add(a, u(l0))) = h(as)
							*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = aa
							aL = *J(p.Add(a, u(l1)))
							*J(p.Add(a, v(u(l0))+20)) = aL
							aM = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
							*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = aM
							W = 1
							at = *I(p.Add(a, v(u(l1))+4))
							if at == W {
								K = W
							} else {
								K = -1
							}
							*I(p.Add(a, v(u(l0))+16)) = K
							*I(p.Add(a, v(u(l0))+12)) = K
							return
						}
						E = -1
						F = 0
						*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = F
						*I(p.Add(a, v(u(l0))+4)) = E
						aq = 115
						*H(p.Add(a, u(l0))) = h(aq)
						*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = F
						*I(p.Add(a, v(u(l0))+36)) = E
						aJ = *J(p.Add(a, u(l1)))
						*J(p.Add(a, v(u(l0))+20)) = aJ
						aK = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
						*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = aK
						V = 1
						ar = *I(p.Add(a, v(u(l1))+12))
						if 1^base.B2i32(ar == V) != 0 {
							G = V
						} else {
							G = E
						}
						*I(p.Add(a, v(u(l0))+16)) = F - G
						*I(p.Add(a, v(u(l0))+12)) = G
						return
					}
					A = 0
					C = -1
					*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = C
					*I(p.Add(a, v(u(l0))+4)) = A
					ao = 115
					*H(p.Add(a, u(l0))) = h(ao)
					*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = C
					*I(p.Add(a, v(u(l0))+36)) = A
					aH = *J(p.Add(a, u(l1)))
					*J(p.Add(a, v(u(l0))+20)) = aH
					aI = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = aI
					U = 1
					ap = *I(p.Add(a, v(u(l1))+12))
					if 0^base.B2i32(ap == U) != 0 {
						D = U
					} else {
						D = C
					}
					*I(p.Add(a, v(u(l0))+16)) = D
					*I(p.Add(a, v(u(l0))+12)) = A - D
					return
				}
				al = 97
				y = -1
				k = 1
				*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = k
				*I(p.Add(a, v(u(l0))+4)) = y
				am = 0
				*B(p.Add(a, v(u(l0))+1)) = b(am)
				*B(p.Add(a, u(l0))) = b(al)
				*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = k
				*I(p.Add(a, v(u(l0))+36)) = y
				aF = *J(p.Add(a, u(l1)))
				*J(p.Add(a, v(u(l0))+20)) = aF
				T = l1 + 8
				aG = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = aG
				an = *I(p.Add(a, u(T)))
				if an == k {
					z = k
				} else {
					z = y
				}
				*I(p.Add(a, v(u(l0))+16)) = z
				*I(p.Add(a, v(u(l0))+12)) = z
				return
			}
			ai = 97
			g = 1
			w = -1
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = w
			*I(p.Add(a, v(u(l0))+4)) = g
			aj = 0
			*B(p.Add(a, v(u(l0))+1)) = b(aj)
			*B(p.Add(a, u(l0))) = b(ai)
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = w
			*I(p.Add(a, v(u(l0))+36)) = g
			aD = *J(p.Add(a, u(l1)))
			*J(p.Add(a, v(u(l0))+20)) = aD
			aE = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = aE
			ak = *I(p.Add(a, v(u(l1))+12))
			if ak == g {
				x = g
			} else {
				x = w
			}
			*I(p.Add(a, v(u(l0))+16)) = x
			*I(p.Add(a, v(u(l0))+12)) = x
			return
		}
		af = 116
		c = 1
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = c
		*I(p.Add(a, v(u(l0))+4)) = c
		ag = 0
		*B(p.Add(a, v(u(l0))+1)) = b(ag)
		*B(p.Add(a, u(l0))) = b(af)
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = c
		*I(p.Add(a, v(u(l0))+36)) = c
		aB = *J(p.Add(a, u(l1)))
		*J(p.Add(a, v(u(l0))+20)) = aB
		Q = l1 + 8
		aC = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = aC
		t = *I(p.Add(a, u(Q)))
		ah = base.B2i32(t == c)
		if t == c {
			R = c
		} else {
			R = -1
		}
		*I(p.Add(a, v(u(l0))+16)) = R
		if t == c {
			S = -1
		} else {
			S = 1
		}
		*I(p.Add(a, v(u(l0))+12)) = S
		return
	}
	ac = 102
	d = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	*I(p.Add(a, v(u(l0))+4)) = d
	ad = 0
	*B(p.Add(a, v(u(l0))+1)) = b(ad)
	*B(p.Add(a, u(l0))) = b(ac)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = d
	*I(p.Add(a, v(u(l0))+36)) = d
	az = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(l0))+20)) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = aA
	f = 1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ae = base.B2i32(q == f)
	if q == f {
		O = f
	} else {
		O = d
	}
	*I(p.Add(a, v(u(l0))+16)) = O
	if q == f {
		P = -1
	} else {
		P = 1
	}
	*I(p.Add(a, v(u(l0))+12)) = P
	return
}
func Fn29608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, o, ac, d, ad, f, q, ae, O, P, r, s, af, c, ag, Q i
	var t, ah, R, S, ai, g, w, aj, ak, x, al, y, k, am, T, an i
	var z, A, C, ao, U, ap, D, E, F, aq, V, ar, G, as, W, at i
	var K, au, X, av, L, aw, e, ax, l, N, ay, Y, Z i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aa, aL, aM, ab j
	var aN, aO, aP, aQ j
	_, _, _ = ae, ah, ay
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	o = *I(p.Add(a, u(l1)))
	if n|o != 0 {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		s = *I(p.Add(a, v(u(l1))+4))
		if r|s != 0 {
			if n|s != 0 {
				if r|o != 0 {
					if n != 0 {
						if o != 0 {
							if r != 0 {
								if s != 0 {
									aw = 105
									e = -1
									*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = e
									*I(p.Add(a, v(u(l0))+4)) = e
									ax = 0
									*B(p.Add(a, v(u(l0))+1)) = b(ax)
									*B(p.Add(a, u(l0))) = b(aw)
									*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = e
									*I(p.Add(a, v(u(l0))+36)) = e
									aP = *J(p.Add(a, u(l1)))
									*J(p.Add(a, v(u(l0))+20)) = aP
									aQ = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
									*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = aQ
									l = 1
									N = *I(p.Add(a, v(u(l1))+12))
									ay = base.B2i32(N == l)
									if N == l {
										Y = l
									} else {
										Y = e
									}
									*I(p.Add(a, v(u(l0))+16)) = Y
									if N == l {
										Z = -1
									} else {
										Z = 1
									}
									*I(p.Add(a, v(u(l0))+12)) = Z
									return
								}
								ab = 1
								*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = ab
								au = 109
								*H(p.Add(a, u(l0))) = h(au)
								*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = ab
								aN = *J(p.Add(a, u(l1)))
								*J(p.Add(a, v(u(l0))+20)) = aN
								aO = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
								*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = aO
								X = 1
								av = *I(p.Add(a, v(u(l1))+12))
								if av == X {
									L = X
								} else {
									L = -1
								}
								*I(p.Add(a, v(u(l0))+16)) = L
								*I(p.Add(a, v(u(l0))+12)) = L
								return
							}
							aa = 4294967296
							*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = aa
							as = 109
							*H(p.Add(a, u(l0))) = h(as)
							*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = aa
							aL = *J(p.Add(a, u(l1)))
							*J(p.Add(a, v(u(l0))+20)) = aL
							aM = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
							*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = aM
							W = 1
							at = *I(p.Add(a, v(u(l1))+4))
							if at == W {
								K = W
							} else {
								K = -1
							}
							*I(p.Add(a, v(u(l0))+16)) = K
							*I(p.Add(a, v(u(l0))+12)) = K
							return
						}
						E = -1
						F = 0
						*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = F
						*I(p.Add(a, v(u(l0))+4)) = E
						aq = 115
						*H(p.Add(a, u(l0))) = h(aq)
						*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = F
						*I(p.Add(a, v(u(l0))+36)) = E
						aJ = *J(p.Add(a, u(l1)))
						*J(p.Add(a, v(u(l0))+20)) = aJ
						aK = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
						*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = aK
						V = 1
						ar = *I(p.Add(a, v(u(l1))+12))
						if 1^base.B2i32(ar == V) != 0 {
							G = V
						} else {
							G = E
						}
						*I(p.Add(a, v(u(l0))+16)) = F - G
						*I(p.Add(a, v(u(l0))+12)) = G
						return
					}
					A = 0
					C = -1
					*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = C
					*I(p.Add(a, v(u(l0))+4)) = A
					ao = 115
					*H(p.Add(a, u(l0))) = h(ao)
					*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = C
					*I(p.Add(a, v(u(l0))+36)) = A
					aH = *J(p.Add(a, u(l1)))
					*J(p.Add(a, v(u(l0))+20)) = aH
					aI = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = aI
					U = 1
					ap = *I(p.Add(a, v(u(l1))+12))
					if 0^base.B2i32(ap == U) != 0 {
						D = U
					} else {
						D = C
					}
					*I(p.Add(a, v(u(l0))+16)) = D
					*I(p.Add(a, v(u(l0))+12)) = A - D
					return
				}
				al = 97
				y = -1
				k = 1
				*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = k
				*I(p.Add(a, v(u(l0))+4)) = y
				am = 0
				*B(p.Add(a, v(u(l0))+1)) = b(am)
				*B(p.Add(a, u(l0))) = b(al)
				*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = k
				*I(p.Add(a, v(u(l0))+36)) = y
				aF = *J(p.Add(a, u(l1)))
				*J(p.Add(a, v(u(l0))+20)) = aF
				T = l1 + 8
				aG = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = aG
				an = *I(p.Add(a, u(T)))
				if an == k {
					z = k
				} else {
					z = y
				}
				*I(p.Add(a, v(u(l0))+16)) = z
				*I(p.Add(a, v(u(l0))+12)) = z
				return
			}
			ai = 97
			g = 1
			w = -1
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = w
			*I(p.Add(a, v(u(l0))+4)) = g
			aj = 0
			*B(p.Add(a, v(u(l0))+1)) = b(aj)
			*B(p.Add(a, u(l0))) = b(ai)
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = w
			*I(p.Add(a, v(u(l0))+36)) = g
			aD = *J(p.Add(a, u(l1)))
			*J(p.Add(a, v(u(l0))+20)) = aD
			aE = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = aE
			ak = *I(p.Add(a, v(u(l1))+12))
			if ak == g {
				x = g
			} else {
				x = w
			}
			*I(p.Add(a, v(u(l0))+16)) = x
			*I(p.Add(a, v(u(l0))+12)) = x
			return
		}
		af = 116
		c = 1
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = c
		*I(p.Add(a, v(u(l0))+4)) = c
		ag = 0
		*B(p.Add(a, v(u(l0))+1)) = b(ag)
		*B(p.Add(a, u(l0))) = b(af)
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = c
		*I(p.Add(a, v(u(l0))+36)) = c
		aB = *J(p.Add(a, u(l1)))
		*J(p.Add(a, v(u(l0))+20)) = aB
		Q = l1 + 8
		aC = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = aC
		t = *I(p.Add(a, u(Q)))
		ah = base.B2i32(t == c)
		if t == c {
			R = c
		} else {
			R = -1
		}
		*I(p.Add(a, v(u(l0))+16)) = R
		if t == c {
			S = -1
		} else {
			S = 1
		}
		*I(p.Add(a, v(u(l0))+12)) = S
		return
	}
	ac = 102
	d = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	*I(p.Add(a, v(u(l0))+4)) = d
	ad = 0
	*B(p.Add(a, v(u(l0))+1)) = b(ad)
	*B(p.Add(a, u(l0))) = b(ac)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = d
	*I(p.Add(a, v(u(l0))+36)) = d
	az = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(l0))+20)) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = aA
	f = 1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ae = base.B2i32(q == f)
	if q == f {
		O = f
	} else {
		O = d
	}
	*I(p.Add(a, v(u(l0))+16)) = O
	if q == f {
		P = -1
	} else {
		P = 1
	}
	*I(p.Add(a, v(u(l0))+12)) = P
	return
}
func Fn29820(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, f, n, b, l, g, B, c, C, E, o, q, h, k, r, s i
	var t, w, x, y, F, e, G, H, z i
	var K, L, N, O, P, Q, R, S d
	var T, U, V, W, X, Y j
	A = m.G0
	f = A - 32
	m.G0 = f
	if l0 == l1 {
		goto a
	}
	n = f + 16
	b = l0
	l = 0
b:
	g = b + 24
	if g == l1 {
		goto a
	}
	B = m.G0
	c = B - 16
	m.G0 = c
	K = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = K
	L = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*D(p.Add(a, u(c))) = L
	C = Fn29370(m, c+8, c)
	a = m.M
	if C == 0 {
		goto c
	}
	E = Fn29595(m, g, b)
	a = m.M
	o = E
d:
	m.G0 = c + 16
	if o == 0 {
		goto e
	}
	T = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = T
	q = f + 24
	U = *J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = 10841320
	h = 0
f:
	k = b + h
	r = k + 16
	V = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+40)), 0, 8))) = V
	s = k + 8
	W = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+32)), 0, 8))) = W
	if l == h {
		goto g
	}
	t = 8
	w = f + t
	x = h + -24
	y = x + b
	F = m.G0
	e = F - 16
	m.G0 = e
	P = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = P
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	*D(p.Add(a, u(e))) = Q
	G = Fn29370(m, e+t, e)
	a = m.M
	if G == 0 {
		goto h
	}
	H = Fn29595(m, w, y)
	a = m.M
	z = H
i:
	m.G0 = e + 16
	if z != 0 {
		h = x
		goto f
	}
g:
	X = *J(p.Add(a, u(q)))
	*J(p.Add(a, u(r))) = X
	Y = *J(p.Add(a, u(n)))
	*J(p.Add(a, u(s))) = Y
e:
	b = g
	l = l + -24
	goto b
a:
	m.G0 = f + 32
	return
c:
	N = *D(p.Add(a, v(u(c))+8))
	O = *D(p.Add(a, u(c)))
	o = base.F64_lt(N, O)
	goto d
h:
	R = *D(p.Add(a, v(u(e))+8))
	S = *D(p.Add(a, u(e)))
	z = base.F64_lt(R, S)
	goto i
}
func Fn29832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, s, g, h, C, c, E, F, t, k, l, n, o, f, q i
	var w, x, r, y, z, G, e, H, K, A i
	var L, N, O, P, Q, R, S, T d
	var U, V, W, X, Y, Z j
	B = m.G0
	b = B - 32
	m.G0 = b
	if l3 < 2 {
		goto a
	}
	s = i(u(l3+-2) >> 1)
	g = l0 + s*24
	h = l1 + -24
	C = m.G0
	c = C - 16
	m.G0 = c
	L = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = L
	N = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, u(c))) = N
	E = Fn29370(m, c+8, c)
	a = m.M
	if E == 0 {
		goto b
	}
	F = Fn29595(m, g, h)
	a = m.M
	t = F
c:
	m.G0 = c + 16
	if t == 0 {
		goto a
	}
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l1+-16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = V
	l = h
	o = s
	q = g
	k = l
	n = o
	f = q
d:
	W = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = W
	w = 16
	X = *J(p.Add(a, base.MemoryEA(m, v(u(f+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+w)), 0, 8))) = X
	if n == 0 {
		goto e
	}
	x = i(u(n+-1) >> 1)
	r = l0 + x*24
	y = 8
	z = b + y
	G = m.G0
	e = G - 16
	m.G0 = e
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = Q
	R = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	*D(p.Add(a, u(e))) = R
	H = Fn29370(m, e+y, e)
	a = m.M
	if H == 0 {
		goto f
	}
	K = Fn29595(m, r, z)
	a = m.M
	A = K
g:
	m.G0 = e + 16
	if A != 0 {
		l = f
		o = x
		q = r
		k = l
		n = o
		f = q
		goto d
	}
e:
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = Z
a:
	m.G0 = b + 32
	return
b:
	O = *D(p.Add(a, v(u(c))+8))
	P = *D(p.Add(a, u(c)))
	t = base.F64_lt(O, P)
	goto c
f:
	S = *D(p.Add(a, v(u(e))+8))
	T = *D(p.Add(a, u(e)))
	A = base.F64_lt(S, T)
	goto g
}
func Fn30017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var P, c, Q, R, S, x, T, U, V, W, f, h, y, z, d, A i
	var k, l, C, n, o, X, D, Y, Z, aa, ab, E, ac, ad, ae, af i
	var g, q, F, G, e, H, r, s, K, t, w, ag, L, ah, ai, aj i
	var N, O i
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az j
	_, _ = Z, ai
	P = m.G0
	c = P - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = l6
	base.MemoryCopy(m, c+8, l2, i(160))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 248, 4)))
	R = *I(p.Add(a, v(u(l4))+244))
	if R != 1 {
		goto a
	}
	S = Fn30044(m, l0)
	a = m.M
	if S == 2 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	V = Fn30035(m, l5)
	a = m.M
	W = Fn30039(m, l5, T, U, V)
	a = m.M
	f = c + 8
	h = l4 + 56
	switch W + 1 {
	case 0:
		goto j
	case 1:
		z = 0
		goto k
	case 2:
		y = 2
		goto c
	default:
	}
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4))) = 3
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l4+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	*J(p.Add(a, u(f))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 8)))
	*J(p.Add(a, v(u(f))+56)) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l4+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l4+168)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l4+184)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l4+192)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = ar
	z = 1
k:
	if z == 0 {
		goto a
	}
	d = c + 8
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	switch A + -2 {
	case 0:
		goto m
	case 1:
		k = 2
		goto d
	default:
		l = A
	}
n:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	switch C + -2 {
	case 0:
		goto o
	case 1:
		n = 2
		goto e
	default:
		o = C
	}
p:
	if u(l+-1) < 2 {
		goto q
	}
	if 1 < u(o+-1) {
		goto r
	}
q:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(d))+16)) = X
r:
	D = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 1))) = b(base.B2i32(o != D))
	*B(p.Add(a, v(u(d))+92)) = b(base.B2i32(l != D))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Z = Fn30000(m, Y, c+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto f
	}
a:
	if Q != 1 {
		goto b
	}
	ab = Fn30044(m, l1)
	a = m.M
	if ab == 2 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	ae = Fn30038(m, l5)
	a = m.M
	af = Fn30039(m, l5, ac, ad, ae)
	a = m.M
	g = c + 8
	q = l4 + 56
	switch af + 1 {
	case 0:
		goto s
	case 1:
		G = 0
		goto t
	case 2:
		F = 2
		goto g
	default:
	}
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4))) = 3
	N = 72
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l4+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = as
	at = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*J(p.Add(a, u(g))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8))) = au
	av = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+N)), 0, 8))) = av
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l4+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = aw
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 8))) = ax
	O = 136
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(l4+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l4+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = az
	G = 1
t:
	if G == 0 {
		goto b
	}
	e = c + 8
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	switch H + -2 {
	case 0:
		goto v
	case 1:
		r = 2
		goto h
	default:
		s = H
	}
w:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	switch K + -2 {
	case 0:
		goto x
	case 1:
		t = 2
		goto i
	default:
		w = K
	}
y:
	if u(s+-1) < 2 {
		goto z
	}
	if 1 < u(w+-1) {
		goto A
	}
z:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(e))+16)) = ag
A:
	L = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 1))) = b(base.B2i32(w != L))
	*B(p.Add(a, v(u(e))+92)) = b(base.B2i32(s != L))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ai = Fn30000(m, ah, c+8)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto f
	}
b:
	m.G0 = c + 176
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4))) = y
	goto l
j:
	y = 1
	goto c
d:
	*I(p.Add(a, v(u(d))+32)) = k
	l = k
	goto n
m:
	k = 1
	goto d
e:
	*I(p.Add(a, v(u(d))+96)) = n
	o = n
	goto p
o:
	n = 1
	goto e
f:
	return
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4))) = F
	goto u
s:
	F = 1
	goto g
h:
	*I(p.Add(a, v(u(e))+32)) = r
	s = r
	goto w
v:
	r = 1
	goto h
i:
	*I(p.Add(a, v(u(e))+96)) = t
	w = t
	goto y
x:
	t = 1
	goto i
}
func Fn30069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, o, ac, d, ad, f, q, ae, O, P, r, s, af, c, ag, Q i
	var t, ah, R, S, ai, g, w, aj, ak, x, al, y, k, am, T, an i
	var z, A, C, ao, U, ap, D, E, F, aq, V, ar, G, as, W, at i
	var K, au, X, av, L, aw, e, ax, l, N, ay, Y, Z i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aa, aL, aM, ab j
	var aN, aO, aP, aQ j
	_, _, _ = ae, ah, ay
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	o = *I(p.Add(a, u(l1)))
	if n|o != 0 {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		s = *I(p.Add(a, v(u(l1))+4))
		if r|s != 0 {
			if n|s != 0 {
				if r|o != 0 {
					if n != 0 {
						if o != 0 {
							if r != 0 {
								if s != 0 {
									aw = 105
									e = -1
									*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = e
									*I(p.Add(a, v(u(l0))+4)) = e
									ax = 0
									*B(p.Add(a, v(u(l0))+1)) = b(ax)
									*B(p.Add(a, u(l0))) = b(aw)
									*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = e
									*I(p.Add(a, v(u(l0))+36)) = e
									aP = *J(p.Add(a, u(l1)))
									*J(p.Add(a, v(u(l0))+20)) = aP
									aQ = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
									*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = aQ
									l = 1
									N = *I(p.Add(a, v(u(l1))+12))
									ay = base.B2i32(N == l)
									if N == l {
										Y = l
									} else {
										Y = e
									}
									*I(p.Add(a, v(u(l0))+16)) = Y
									if N == l {
										Z = -1
									} else {
										Z = 1
									}
									*I(p.Add(a, v(u(l0))+12)) = Z
									return
								}
								ab = 1
								*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = ab
								au = 109
								*H(p.Add(a, u(l0))) = h(au)
								*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = ab
								aN = *J(p.Add(a, u(l1)))
								*J(p.Add(a, v(u(l0))+20)) = aN
								aO = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
								*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = aO
								X = 1
								av = *I(p.Add(a, v(u(l1))+12))
								if av == X {
									L = X
								} else {
									L = -1
								}
								*I(p.Add(a, v(u(l0))+16)) = L
								*I(p.Add(a, v(u(l0))+12)) = L
								return
							}
							aa = 4294967296
							*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = aa
							as = 109
							*H(p.Add(a, u(l0))) = h(as)
							*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = aa
							aL = *J(p.Add(a, u(l1)))
							*J(p.Add(a, v(u(l0))+20)) = aL
							aM = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
							*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = aM
							W = 1
							at = *I(p.Add(a, v(u(l1))+4))
							if at == W {
								K = W
							} else {
								K = -1
							}
							*I(p.Add(a, v(u(l0))+16)) = K
							*I(p.Add(a, v(u(l0))+12)) = K
							return
						}
						E = -1
						F = 0
						*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = F
						*I(p.Add(a, v(u(l0))+4)) = E
						aq = 115
						*H(p.Add(a, u(l0))) = h(aq)
						*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = F
						*I(p.Add(a, v(u(l0))+36)) = E
						aJ = *J(p.Add(a, u(l1)))
						*J(p.Add(a, v(u(l0))+20)) = aJ
						aK = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
						*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = aK
						V = 1
						ar = *I(p.Add(a, v(u(l1))+12))
						if 1^base.B2i32(ar == V) != 0 {
							G = V
						} else {
							G = E
						}
						*I(p.Add(a, v(u(l0))+16)) = F - G
						*I(p.Add(a, v(u(l0))+12)) = G
						return
					}
					A = 0
					C = -1
					*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = C
					*I(p.Add(a, v(u(l0))+4)) = A
					ao = 115
					*H(p.Add(a, u(l0))) = h(ao)
					*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = C
					*I(p.Add(a, v(u(l0))+36)) = A
					aH = *J(p.Add(a, u(l1)))
					*J(p.Add(a, v(u(l0))+20)) = aH
					aI = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = aI
					U = 1
					ap = *I(p.Add(a, v(u(l1))+12))
					if 0^base.B2i32(ap == U) != 0 {
						D = U
					} else {
						D = C
					}
					*I(p.Add(a, v(u(l0))+16)) = D
					*I(p.Add(a, v(u(l0))+12)) = A - D
					return
				}
				al = 97
				y = -1
				k = 1
				*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = k
				*I(p.Add(a, v(u(l0))+4)) = y
				am = 0
				*B(p.Add(a, v(u(l0))+1)) = b(am)
				*B(p.Add(a, u(l0))) = b(al)
				*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = k
				*I(p.Add(a, v(u(l0))+36)) = y
				aF = *J(p.Add(a, u(l1)))
				*J(p.Add(a, v(u(l0))+20)) = aF
				T = l1 + 8
				aG = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = aG
				an = *I(p.Add(a, u(T)))
				if an == k {
					z = k
				} else {
					z = y
				}
				*I(p.Add(a, v(u(l0))+16)) = z
				*I(p.Add(a, v(u(l0))+12)) = z
				return
			}
			ai = 97
			g = 1
			w = -1
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = w
			*I(p.Add(a, v(u(l0))+4)) = g
			aj = 0
			*B(p.Add(a, v(u(l0))+1)) = b(aj)
			*B(p.Add(a, u(l0))) = b(ai)
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = w
			*I(p.Add(a, v(u(l0))+36)) = g
			aD = *J(p.Add(a, u(l1)))
			*J(p.Add(a, v(u(l0))+20)) = aD
			aE = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = aE
			ak = *I(p.Add(a, v(u(l1))+12))
			if ak == g {
				x = g
			} else {
				x = w
			}
			*I(p.Add(a, v(u(l0))+16)) = x
			*I(p.Add(a, v(u(l0))+12)) = x
			return
		}
		af = 116
		c = 1
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = c
		*I(p.Add(a, v(u(l0))+4)) = c
		ag = 0
		*B(p.Add(a, v(u(l0))+1)) = b(ag)
		*B(p.Add(a, u(l0))) = b(af)
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = c
		*I(p.Add(a, v(u(l0))+36)) = c
		aB = *J(p.Add(a, u(l1)))
		*J(p.Add(a, v(u(l0))+20)) = aB
		Q = l1 + 8
		aC = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = aC
		t = *I(p.Add(a, u(Q)))
		ah = base.B2i32(t == c)
		if t == c {
			R = c
		} else {
			R = -1
		}
		*I(p.Add(a, v(u(l0))+16)) = R
		if t == c {
			S = -1
		} else {
			S = 1
		}
		*I(p.Add(a, v(u(l0))+12)) = S
		return
	}
	ac = 102
	d = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	*I(p.Add(a, v(u(l0))+4)) = d
	ad = 0
	*B(p.Add(a, v(u(l0))+1)) = b(ad)
	*B(p.Add(a, u(l0))) = b(ac)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = d
	*I(p.Add(a, v(u(l0))+36)) = d
	az = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(l0))+20)) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = aA
	f = 1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ae = base.B2i32(q == f)
	if q == f {
		O = f
	} else {
		O = d
	}
	*I(p.Add(a, v(u(l0))+16)) = O
	if q == f {
		P = -1
	} else {
		P = 1
	}
	*I(p.Add(a, v(u(l0))+12)) = P
	return
}
func Fn30399(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, c, h, b, f, g, r, s, k, d, e, l, n, o, t, w i
	var x, y, z, A, B, C j
	q = m.G0
	c = q - 32
	m.G0 = c
	if l0 == l1 {
		goto a
	}
	h = c + 16
	b = l0
	f = 0
c:
	g = b + 24
	if g == l1 {
		goto a
	}
	r = Fn30381(m, g, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		goto d
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = x
	k = c + 24
	y = *J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 10841392
	d = 0
e:
	e = b + d
	l = e + 16
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 8))) = z
	n = e + 8
	A = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 8))) = A
	if f == d {
		goto f
	}
	o = d + -24
	t = Fn30381(m, c+8, o+b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t != 0 {
		d = o
		goto e
	}
f:
	B = *J(p.Add(a, u(k)))
	*J(p.Add(a, u(l))) = B
	C = *J(p.Add(a, u(h)))
	*J(p.Add(a, u(n))) = C
d:
	b = g
	f = f + -24
	goto c
a:
	m.G0 = c + 32
	return
b:
	return
}
func Fn30413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, k, l, n, t, w, d, e, f, g, c, h, o, q, r i
	var x, y i
	var z, A, B, C, D, E j
	s = m.G0
	b = s - 32
	m.G0 = b
	if l3 < 2 {
		goto a
	}
	k = i(u(l3+-2) >> 1)
	l = l0 + k*24
	n = l1 + -24
	t = Fn30381(m, l, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t == 0 {
		goto a
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1+-16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = A
	e = n
	g = k
	h = l
	d = e
	f = g
	c = h
c:
	B = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = B
	o = 16
	C = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 8))) = C
	if f == 0 {
		goto d
	}
	q = i(u(f+-1) >> 1)
	r = l0 + q*24
	x = Fn30381(m, r, b+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		e = c
		g = q
		h = r
		d = e
		f = g
		c = h
		goto c
	}
d:
	D = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = D
	E = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = E
a:
	m.G0 = b + 32
	return
b:
	return
}
func Fn30736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var Q, c, R, S, T, x, U, V, W, X, f, h, y, z, d, A i
	var k, l, C, n, o, Y, D, Z, aa, ab, ac, E, ad, ae, af, ag i
	var g, q, F, G, e, H, r, s, K, t, w, ah, L, ai, aj, ak i
	var N, O, P i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA j
	_, _ = aa, aj
	Q = m.G0
	c = Q - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = l6
	base.MemoryCopy(m, c+8, l2, i(160))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 224, 4)))
	S = *I(p.Add(a, v(u(l4))+220))
	if S != 1 {
		goto a
	}
	T = Fn29563(m, l0)
	a = m.M
	if T == 2 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	W = Fn29554(m, l5)
	a = m.M
	X = Fn29558(m, U, V, W)
	a = m.M
	f = c + 8
	h = l4 + 32
	switch X + 1 {
	case 0:
		goto j
	case 1:
		z = 0
		goto k
	case 2:
		y = 2
		goto c
	default:
	}
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4))) = 3
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l4+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	*J(p.Add(a, u(f))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 8)))
	*J(p.Add(a, v(u(f))+56)) = an
	N = 136
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l4+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = ao
	O = 144
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l4+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l4+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+N)), 0, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l4+168)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = as
	z = 1
k:
	if z == 0 {
		goto a
	}
	d = c + 8
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	switch A + -2 {
	case 0:
		goto m
	case 1:
		k = 2
		goto d
	default:
		l = A
	}
n:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	switch C + -2 {
	case 0:
		goto o
	case 1:
		n = 2
		goto e
	default:
		o = C
	}
p:
	if u(l+-1) < 2 {
		goto q
	}
	if 1 < u(o+-1) {
		goto r
	}
q:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(d))+16)) = Y
r:
	D = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 1))) = b(base.B2i32(o != D))
	*B(p.Add(a, v(u(d))+92)) = b(base.B2i32(l != D))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aa = Fn29517(m, Z, c+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto f
	}
a:
	if R != 1 {
		goto b
	}
	ac = Fn29563(m, l1)
	a = m.M
	if ac == 2 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	af = Fn29557(m, l5)
	a = m.M
	ag = Fn29558(m, ad, ae, af)
	a = m.M
	g = c + 8
	q = l4 + 32
	switch ag + 1 {
	case 0:
		goto s
	case 1:
		G = 0
		goto t
	case 2:
		F = 2
		goto g
	default:
	}
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4))) = 3
	at = *J(p.Add(a, base.MemoryEA(m, v(u(l4+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*J(p.Add(a, u(g))) = au
	av = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8))) = av
	P = 80
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l4+P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = aw
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(l4+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 8))) = ax
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l4+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = aA
	G = 1
t:
	if G == 0 {
		goto b
	}
	e = c + 8
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	switch H + -2 {
	case 0:
		goto v
	case 1:
		r = 2
		goto h
	default:
		s = H
	}
w:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	switch K + -2 {
	case 0:
		goto x
	case 1:
		t = 2
		goto i
	default:
		w = K
	}
y:
	if u(s+-1) < 2 {
		goto z
	}
	if 1 < u(w+-1) {
		goto A
	}
z:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(e))+16)) = ah
A:
	L = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 1))) = b(base.B2i32(w != L))
	*B(p.Add(a, v(u(e))+92)) = b(base.B2i32(s != L))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aj = Fn29517(m, ai, c+8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto f
	}
b:
	m.G0 = c + 176
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4))) = y
	goto l
j:
	y = 1
	goto c
d:
	*I(p.Add(a, v(u(d))+32)) = k
	l = k
	goto n
m:
	k = 1
	goto d
e:
	*I(p.Add(a, v(u(d))+96)) = n
	o = n
	goto p
o:
	n = 1
	goto e
f:
	return
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4))) = F
	goto u
s:
	F = 1
	goto g
h:
	*I(p.Add(a, v(u(e))+32)) = r
	s = r
	goto w
v:
	r = 1
	goto h
i:
	*I(p.Add(a, v(u(e))+96)) = t
	w = t
	goto y
x:
	t = 1
	goto i
}
func Fn31038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var Q, c, R, S, T, x, U, V, W, X, f, h, y, z, d, A i
	var k, l, C, n, o, Y, D, Z, aa, ab, ac, E, ad, ae, af, ag i
	var g, q, F, G, e, H, r, s, K, t, w, ah, L, ai, aj, ak i
	var N, O, P i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA j
	_, _ = aa, aj
	Q = m.G0
	c = Q - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = l6
	base.MemoryCopy(m, c+8, l2, i(160))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 224, 4)))
	S = *I(p.Add(a, v(u(l4))+220))
	if S != 1 {
		goto a
	}
	T = Fn29563(m, l0)
	a = m.M
	if T == 2 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	W = Fn29554(m, l5)
	a = m.M
	X = Fn29558(m, U, V, W)
	a = m.M
	f = c + 8
	h = l4 + 32
	switch X + 1 {
	case 0:
		goto j
	case 1:
		z = 0
		goto k
	case 2:
		y = 2
		goto c
	default:
	}
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4))) = 3
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l4+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	*J(p.Add(a, u(f))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 8)))
	*J(p.Add(a, v(u(f))+56)) = an
	N = 136
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l4+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = ao
	O = 144
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l4+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l4+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+N)), 0, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l4+168)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = as
	z = 1
k:
	if z == 0 {
		goto a
	}
	d = c + 8
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	switch A + -2 {
	case 0:
		goto m
	case 1:
		k = 2
		goto d
	default:
		l = A
	}
n:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	switch C + -2 {
	case 0:
		goto o
	case 1:
		n = 2
		goto e
	default:
		o = C
	}
p:
	if u(l+-1) < 2 {
		goto q
	}
	if 1 < u(o+-1) {
		goto r
	}
q:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(d))+16)) = Y
r:
	D = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 1))) = b(base.B2i32(o != D))
	*B(p.Add(a, v(u(d))+92)) = b(base.B2i32(l != D))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aa = Fn29517(m, Z, c+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto f
	}
a:
	if R != 1 {
		goto b
	}
	ac = Fn29563(m, l1)
	a = m.M
	if ac == 2 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	af = Fn29557(m, l5)
	a = m.M
	ag = Fn29558(m, ad, ae, af)
	a = m.M
	g = c + 8
	q = l4 + 32
	switch ag + 1 {
	case 0:
		goto s
	case 1:
		G = 0
		goto t
	case 2:
		F = 2
		goto g
	default:
	}
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4))) = 3
	at = *J(p.Add(a, base.MemoryEA(m, v(u(l4+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*J(p.Add(a, u(g))) = au
	av = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8))) = av
	P = 80
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l4+P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = aw
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(l4+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 8))) = ax
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l4+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = aA
	G = 1
t:
	if G == 0 {
		goto b
	}
	e = c + 8
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	switch H + -2 {
	case 0:
		goto v
	case 1:
		r = 2
		goto h
	default:
		s = H
	}
w:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	switch K + -2 {
	case 0:
		goto x
	case 1:
		t = 2
		goto i
	default:
		w = K
	}
y:
	if u(s+-1) < 2 {
		goto z
	}
	if 1 < u(w+-1) {
		goto A
	}
z:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(e))+16)) = ah
A:
	L = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 1))) = b(base.B2i32(w != L))
	*B(p.Add(a, v(u(e))+92)) = b(base.B2i32(s != L))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aj = Fn29517(m, ai, c+8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto f
	}
b:
	m.G0 = c + 176
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4))) = y
	goto l
j:
	y = 1
	goto c
d:
	*I(p.Add(a, v(u(d))+32)) = k
	l = k
	goto n
m:
	k = 1
	goto d
e:
	*I(p.Add(a, v(u(d))+96)) = n
	o = n
	goto p
o:
	n = 1
	goto e
f:
	return
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4))) = F
	goto u
s:
	F = 1
	goto g
h:
	*I(p.Add(a, v(u(e))+32)) = r
	s = r
	goto w
v:
	r = 1
	goto h
i:
	*I(p.Add(a, v(u(e))+96)) = t
	w = t
	goto y
x:
	t = 1
	goto i
}
func Fn31518(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, q, r, s, t, w, x, y, z, b, A, c, f, g, B i
	var h, k, C, D, l, n, E, F, G, H, K, L, N, e, O i
	var P, Q j
	o = m.G0
	d = o - 32
	m.G0 = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, u(l0)))
	s = base.I32_div_s(q-r, i(80))
	t = Fn31519(m, l0, s+1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, u(l0)))
	z = base.I32_div_s(x-y, i(80))
	b = Fn31520(m, d+12, t, z, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10842776
	f = 16
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 8)))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*I(p.Add(a, u(c))) = 10841320
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 8))) = P
	g = 24
	base.MemoryCopy(m, c+g, l1+g, i(52))
	B = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = B + 80
	h = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(b))+4))
	D = base.I32_div_s(k-h, i(-80))
	l = C + D*80
	Fn31525(m, l0, h, k, l)
	a = m.M
	*I(p.Add(a, v(u(b))+4)) = l
	n = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = n
	E = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = E
	*I(p.Add(a, v(u(b))+4)) = n
	F = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+4)) = G
	*I(p.Add(a, v(u(b))+8)) = F
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = K
	*I(p.Add(a, v(u(b))+12)) = H
	L = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = L
	N = *I(p.Add(a, v(u(l0))+4))
	Fn31526(m, b)
	a = m.M
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto b
	}
	O = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, e, O-e)
	a = m.M
b:
	m.G0 = d + 32
	return N
a:
	return 0
}
func Fn31551(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, e, f, n, A, B d
	var o, C, b, E, F, c, G, H, J, q, K, r, s, L, g, h i
	var N, t, O, P, Q, w, R, x, y, S, j, k, T, z i
	l = d(0)
	o = l0 + 4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = C
	e = l
	f = l
	for {
		if b != o {
			O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
			P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
			Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
			w = P + Q
			R = *I(p.Add(a, base.MemoryEA(m, v(u(O+i(u(w)>>2)&1073741820)), 0, 4)))
			x = R + w&15*248
			A = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
			B = *D(p.Add(a, v(u(x))+8))
			y = *I(p.Add(a, v(u(b))+4))
			if y == 0 {
				j = b
				for {
					k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
					T = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
					if j != T {
						j = k
						continue
					}
					break
					break
				}
				z = k
			} else {
				S = Fn31424(m, y)
				a = m.M
				z = S
			}
			b = z
			e = base.F64_add(e, A)
			f = base.F64_add(f, B)
			continue
		}
		break
		break
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = base.F64_convert_i32_u(E)
	F = *I(p.Add(a, u(l0)))
	c = F
	for {
		if c == o {
			break
		}
		G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
		J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
		q = H + J
		K = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(q)>>2)&1073741820)), 0, 4)))
		r = K + q&15*248
		*D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8))) = base.F64_div(e, n)
		*D(p.Add(a, v(u(r))+8)) = base.F64_div(f, n)
		s = *I(p.Add(a, v(u(c))+4))
		if s == 0 {
			g = c
			for {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
				N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
				if g != N {
					g = h
					continue
				}
				break
				break
			}
			t = h
		} else {
			L = Fn31424(m, s)
			a = m.M
			t = L
		}
		c = t
		continue
		break
	}
	return
}
func Fn32367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var Q, c, R, S, T, x, U, V, W, X, f, h, y, z, d, A i
	var k, l, C, n, o, Y, D, Z, aa, ab, ac, E, ad, ae, af, ag i
	var g, q, F, G, e, H, r, s, K, t, w, ah, L, ai, aj, ak i
	var N, O, P i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA j
	_, _ = aa, aj
	Q = m.G0
	c = Q - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = l6
	base.MemoryCopy(m, c+8, l2, i(160))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 224, 4)))
	S = *I(p.Add(a, v(u(l4))+220))
	if S != 1 {
		goto a
	}
	T = Fn29563(m, l0)
	a = m.M
	if T == 2 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	W = Fn29554(m, l5)
	a = m.M
	X = Fn29558(m, U, V, W)
	a = m.M
	f = c + 8
	h = l4 + 32
	switch X + 1 {
	case 0:
		goto j
	case 1:
		z = 0
		goto k
	case 2:
		y = 2
		goto c
	default:
	}
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4))) = 3
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l4+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	*J(p.Add(a, u(f))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 8)))
	*J(p.Add(a, v(u(f))+56)) = an
	N = 136
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l4+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = ao
	O = 144
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l4+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l4+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+N)), 0, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l4+168)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = as
	z = 1
k:
	if z == 0 {
		goto a
	}
	d = c + 8
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	switch A + -2 {
	case 0:
		goto m
	case 1:
		k = 2
		goto d
	default:
		l = A
	}
n:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	switch C + -2 {
	case 0:
		goto o
	case 1:
		n = 2
		goto e
	default:
		o = C
	}
p:
	if u(l+-1) < 2 {
		goto q
	}
	if 1 < u(o+-1) {
		goto r
	}
q:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(d))+16)) = Y
r:
	D = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 1))) = b(base.B2i32(o != D))
	*B(p.Add(a, v(u(d))+92)) = b(base.B2i32(l != D))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aa = Fn29517(m, Z, c+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto f
	}
a:
	if R != 1 {
		goto b
	}
	ac = Fn29563(m, l1)
	a = m.M
	if ac == 2 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	af = Fn29557(m, l5)
	a = m.M
	ag = Fn29558(m, ad, ae, af)
	a = m.M
	g = c + 8
	q = l4 + 32
	switch ag + 1 {
	case 0:
		goto s
	case 1:
		G = 0
		goto t
	case 2:
		F = 2
		goto g
	default:
	}
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4))) = 3
	at = *J(p.Add(a, base.MemoryEA(m, v(u(l4+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*J(p.Add(a, u(g))) = au
	av = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8))) = av
	P = 80
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l4+P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = aw
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(l4+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 8))) = ax
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l4+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = aA
	G = 1
t:
	if G == 0 {
		goto b
	}
	e = c + 8
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	switch H + -2 {
	case 0:
		goto v
	case 1:
		r = 2
		goto h
	default:
		s = H
	}
w:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	switch K + -2 {
	case 0:
		goto x
	case 1:
		t = 2
		goto i
	default:
		w = K
	}
y:
	if u(s+-1) < 2 {
		goto z
	}
	if 1 < u(w+-1) {
		goto A
	}
z:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(e))+16)) = ah
A:
	L = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 1))) = b(base.B2i32(w != L))
	*B(p.Add(a, v(u(e))+92)) = b(base.B2i32(s != L))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aj = Fn29517(m, ai, c+8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto f
	}
b:
	m.G0 = c + 176
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4))) = y
	goto l
j:
	y = 1
	goto c
d:
	*I(p.Add(a, v(u(d))+32)) = k
	l = k
	goto n
m:
	k = 1
	goto d
e:
	*I(p.Add(a, v(u(d))+96)) = n
	o = n
	goto p
o:
	n = 1
	goto e
f:
	return
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4))) = F
	goto u
s:
	F = 1
	goto g
h:
	*I(p.Add(a, v(u(e))+32)) = r
	s = r
	goto w
v:
	r = 1
	goto h
i:
	*I(p.Add(a, v(u(e))+96)) = t
	w = t
	goto y
x:
	t = 1
	goto i
}
func Fn32395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var Q, c, R, S, T, x, U, V, W, X, f, h, y, z, d, A i
	var k, l, C, n, o, Y, D, Z, aa, ab, ac, E, ad, ae, af, ag i
	var g, q, F, G, e, H, r, s, K, t, w, ah, L, ai, aj, ak i
	var N, O, P i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA j
	_, _ = aa, aj
	Q = m.G0
	c = Q - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = l6
	base.MemoryCopy(m, c+8, l2, i(160))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 224, 4)))
	S = *I(p.Add(a, v(u(l4))+220))
	if S != 1 {
		goto a
	}
	T = Fn29563(m, l0)
	a = m.M
	if T == 2 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	W = Fn29554(m, l5)
	a = m.M
	X = Fn29558(m, U, V, W)
	a = m.M
	f = c + 8
	h = l4 + 32
	switch X + 1 {
	case 0:
		goto j
	case 1:
		z = 0
		goto k
	case 2:
		y = 2
		goto c
	default:
	}
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4))) = 3
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l4+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	*J(p.Add(a, u(f))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 8)))
	*J(p.Add(a, v(u(f))+56)) = an
	N = 136
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l4+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = ao
	O = 144
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l4+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l4+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+N)), 0, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l4+168)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = as
	z = 1
k:
	if z == 0 {
		goto a
	}
	d = c + 8
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	switch A + -2 {
	case 0:
		goto m
	case 1:
		k = 2
		goto d
	default:
		l = A
	}
n:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	switch C + -2 {
	case 0:
		goto o
	case 1:
		n = 2
		goto e
	default:
		o = C
	}
p:
	if u(l+-1) < 2 {
		goto q
	}
	if 1 < u(o+-1) {
		goto r
	}
q:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(d))+16)) = Y
r:
	D = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 1))) = b(base.B2i32(o != D))
	*B(p.Add(a, v(u(d))+92)) = b(base.B2i32(l != D))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aa = Fn29517(m, Z, c+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto f
	}
a:
	if R != 1 {
		goto b
	}
	ac = Fn29563(m, l1)
	a = m.M
	if ac == 2 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	af = Fn29557(m, l5)
	a = m.M
	ag = Fn29558(m, ad, ae, af)
	a = m.M
	g = c + 8
	q = l4 + 32
	switch ag + 1 {
	case 0:
		goto s
	case 1:
		G = 0
		goto t
	case 2:
		F = 2
		goto g
	default:
	}
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4))) = 3
	at = *J(p.Add(a, base.MemoryEA(m, v(u(l4+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*J(p.Add(a, u(g))) = au
	av = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8))) = av
	P = 80
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l4+P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = aw
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(l4+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 8))) = ax
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l4+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = aA
	G = 1
t:
	if G == 0 {
		goto b
	}
	e = c + 8
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	switch H + -2 {
	case 0:
		goto v
	case 1:
		r = 2
		goto h
	default:
		s = H
	}
w:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	switch K + -2 {
	case 0:
		goto x
	case 1:
		t = 2
		goto i
	default:
		w = K
	}
y:
	if u(s+-1) < 2 {
		goto z
	}
	if 1 < u(w+-1) {
		goto A
	}
z:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(e))+16)) = ah
A:
	L = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 1))) = b(base.B2i32(w != L))
	*B(p.Add(a, v(u(e))+92)) = b(base.B2i32(s != L))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aj = Fn29517(m, ai, c+8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto f
	}
b:
	m.G0 = c + 176
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4))) = y
	goto l
j:
	y = 1
	goto c
d:
	*I(p.Add(a, v(u(d))+32)) = k
	l = k
	goto n
m:
	k = 1
	goto d
e:
	*I(p.Add(a, v(u(d))+96)) = n
	o = n
	goto p
o:
	n = 1
	goto e
f:
	return
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4))) = F
	goto u
s:
	F = 1
	goto g
h:
	*I(p.Add(a, v(u(e))+32)) = r
	s = r
	goto w
v:
	r = 1
	goto h
i:
	*I(p.Add(a, v(u(e))+96)) = t
	w = t
	goto y
x:
	t = 1
	goto i
}
func Fn32775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var P, c, Q, R, S, x, T, U, V, W, f, h, y, z, d, A i
	var k, l, C, n, o, X, D, Y, Z, aa, ab, E, ac, ad, ae, af i
	var g, q, F, G, e, H, r, s, K, t, w, ag, L, ah, ai, aj i
	var N, O i
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az j
	_, _ = Z, ai
	P = m.G0
	c = P - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = l6
	base.MemoryCopy(m, c+8, l2, i(160))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 248, 4)))
	R = *I(p.Add(a, v(u(l4))+244))
	if R != 1 {
		goto a
	}
	S = Fn30044(m, l0)
	a = m.M
	if S == 2 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	V = Fn30035(m, l5)
	a = m.M
	W = Fn30039(m, l5, T, U, V)
	a = m.M
	f = c + 8
	h = l4 + 56
	switch W + 1 {
	case 0:
		goto j
	case 1:
		z = 0
		goto k
	case 2:
		y = 2
		goto c
	default:
	}
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4))) = 3
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l4+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	*J(p.Add(a, u(f))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 8)))
	*J(p.Add(a, v(u(f))+56)) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l4+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l4+168)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l4+184)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l4+192)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = ar
	z = 1
k:
	if z == 0 {
		goto a
	}
	d = c + 8
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	switch A + -2 {
	case 0:
		goto m
	case 1:
		k = 2
		goto d
	default:
		l = A
	}
n:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	switch C + -2 {
	case 0:
		goto o
	case 1:
		n = 2
		goto e
	default:
		o = C
	}
p:
	if u(l+-1) < 2 {
		goto q
	}
	if 1 < u(o+-1) {
		goto r
	}
q:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(d))+16)) = X
r:
	D = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 1))) = b(base.B2i32(o != D))
	*B(p.Add(a, v(u(d))+92)) = b(base.B2i32(l != D))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Z = Fn30000(m, Y, c+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto f
	}
a:
	if Q != 1 {
		goto b
	}
	ab = Fn30044(m, l1)
	a = m.M
	if ab == 2 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	ae = Fn30038(m, l5)
	a = m.M
	af = Fn30039(m, l5, ac, ad, ae)
	a = m.M
	g = c + 8
	q = l4 + 56
	switch af + 1 {
	case 0:
		goto s
	case 1:
		G = 0
		goto t
	case 2:
		F = 2
		goto g
	default:
	}
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4))) = 3
	N = 72
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l4+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = as
	at = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*J(p.Add(a, u(g))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8))) = au
	av = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+N)), 0, 8))) = av
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l4+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = aw
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 8))) = ax
	O = 136
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(l4+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l4+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = az
	G = 1
t:
	if G == 0 {
		goto b
	}
	e = c + 8
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	switch H + -2 {
	case 0:
		goto v
	case 1:
		r = 2
		goto h
	default:
		s = H
	}
w:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	switch K + -2 {
	case 0:
		goto x
	case 1:
		t = 2
		goto i
	default:
		w = K
	}
y:
	if u(s+-1) < 2 {
		goto z
	}
	if 1 < u(w+-1) {
		goto A
	}
z:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(e))+16)) = ag
A:
	L = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 1))) = b(base.B2i32(w != L))
	*B(p.Add(a, v(u(e))+92)) = b(base.B2i32(s != L))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ai = Fn30000(m, ah, c+8)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto f
	}
b:
	m.G0 = c + 176
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4))) = y
	goto l
j:
	y = 1
	goto c
d:
	*I(p.Add(a, v(u(d))+32)) = k
	l = k
	goto n
m:
	k = 1
	goto d
e:
	*I(p.Add(a, v(u(d))+96)) = n
	o = n
	goto p
o:
	n = 1
	goto e
f:
	return
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4))) = F
	goto u
s:
	F = 1
	goto g
h:
	*I(p.Add(a, v(u(e))+32)) = r
	s = r
	goto w
v:
	r = 1
	goto h
i:
	*I(p.Add(a, v(u(e))+96)) = t
	w = t
	goto y
x:
	t = 1
	goto i
}
func Fn33071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var P, c, Q, R, S, x, T, U, V, W, f, h, y, z, d, A i
	var k, l, C, n, o, X, D, Y, Z, aa, ab, E, ac, ad, ae, af i
	var g, q, F, G, e, H, r, s, K, t, w, ag, L, ah, ai, aj i
	var N, O i
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az j
	_, _ = Z, ai
	P = m.G0
	c = P - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = l6
	base.MemoryCopy(m, c+8, l2, i(160))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 248, 4)))
	R = *I(p.Add(a, v(u(l4))+244))
	if R != 1 {
		goto a
	}
	S = Fn30044(m, l0)
	a = m.M
	if S == 2 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	V = Fn30035(m, l5)
	a = m.M
	W = Fn30039(m, l5, T, U, V)
	a = m.M
	f = c + 8
	h = l4 + 56
	switch W + 1 {
	case 0:
		goto j
	case 1:
		z = 0
		goto k
	case 2:
		y = 2
		goto c
	default:
	}
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4))) = 3
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l4+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	*J(p.Add(a, u(f))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 8)))
	*J(p.Add(a, v(u(f))+56)) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l4+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l4+168)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l4+184)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l4+192)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = ar
	z = 1
k:
	if z == 0 {
		goto a
	}
	d = c + 8
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	switch A + -2 {
	case 0:
		goto m
	case 1:
		k = 2
		goto d
	default:
		l = A
	}
n:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	switch C + -2 {
	case 0:
		goto o
	case 1:
		n = 2
		goto e
	default:
		o = C
	}
p:
	if u(l+-1) < 2 {
		goto q
	}
	if 1 < u(o+-1) {
		goto r
	}
q:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(d))+16)) = X
r:
	D = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 1))) = b(base.B2i32(o != D))
	*B(p.Add(a, v(u(d))+92)) = b(base.B2i32(l != D))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Z = Fn30000(m, Y, c+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto f
	}
a:
	if Q != 1 {
		goto b
	}
	ab = Fn30044(m, l1)
	a = m.M
	if ab == 2 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	ae = Fn30038(m, l5)
	a = m.M
	af = Fn30039(m, l5, ac, ad, ae)
	a = m.M
	g = c + 8
	q = l4 + 56
	switch af + 1 {
	case 0:
		goto s
	case 1:
		G = 0
		goto t
	case 2:
		F = 2
		goto g
	default:
	}
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4))) = 3
	N = 72
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l4+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = as
	at = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*J(p.Add(a, u(g))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8))) = au
	av = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+N)), 0, 8))) = av
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l4+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = aw
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 8))) = ax
	O = 136
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(l4+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l4+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = az
	G = 1
t:
	if G == 0 {
		goto b
	}
	e = c + 8
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	switch H + -2 {
	case 0:
		goto v
	case 1:
		r = 2
		goto h
	default:
		s = H
	}
w:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	switch K + -2 {
	case 0:
		goto x
	case 1:
		t = 2
		goto i
	default:
		w = K
	}
y:
	if u(s+-1) < 2 {
		goto z
	}
	if 1 < u(w+-1) {
		goto A
	}
z:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(e))+16)) = ag
A:
	L = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 1))) = b(base.B2i32(w != L))
	*B(p.Add(a, v(u(e))+92)) = b(base.B2i32(s != L))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ai = Fn30000(m, ah, c+8)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto f
	}
b:
	m.G0 = c + 176
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4))) = y
	goto l
j:
	y = 1
	goto c
d:
	*I(p.Add(a, v(u(d))+32)) = k
	l = k
	goto n
m:
	k = 1
	goto d
e:
	*I(p.Add(a, v(u(d))+96)) = n
	o = n
	goto p
o:
	n = 1
	goto e
f:
	return
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4))) = F
	goto u
s:
	F = 1
	goto g
h:
	*I(p.Add(a, v(u(e))+32)) = r
	s = r
	goto w
v:
	r = 1
	goto h
i:
	*I(p.Add(a, v(u(e))+96)) = t
	w = t
	goto y
x:
	t = 1
	goto i
}
func Fn33458(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, q, r, s, t, w, x, y, z, b, A, c, f, g, B i
	var h, k, C, D, l, n, E, F, G, H, K, L, N, e, O i
	var P, Q j
	o = m.G0
	d = o - 32
	m.G0 = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, u(l0)))
	s = base.I32_div_s(q-r, i(80))
	t = Fn33459(m, l0, s+1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, u(l0)))
	z = base.I32_div_s(x-y, i(80))
	b = Fn33460(m, d+12, t, z, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10842776
	f = 16
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 8)))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*I(p.Add(a, u(c))) = 10841392
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 8))) = P
	g = 24
	base.MemoryCopy(m, c+g, l1+g, i(52))
	B = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = B + 80
	h = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(b))+4))
	D = base.I32_div_s(k-h, i(-80))
	l = C + D*80
	Fn33465(m, l0, h, k, l)
	a = m.M
	*I(p.Add(a, v(u(b))+4)) = l
	n = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = n
	E = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = E
	*I(p.Add(a, v(u(b))+4)) = n
	F = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+4)) = G
	*I(p.Add(a, v(u(b))+8)) = F
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = K
	*I(p.Add(a, v(u(b))+12)) = H
	L = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = L
	N = *I(p.Add(a, v(u(l0))+4))
	Fn33466(m, b)
	a = m.M
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto b
	}
	O = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, e, O-e)
	a = m.M
b:
	m.G0 = d + 32
	return N
a:
	return 0
}
func Fn33581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, k, l, n, o, q, r, d, c, e, s, t, w, x, y i
	var z, f, g, A, B, C, D, E, F, G, H i
	var K, L j
	h = m.G0
	b = h - 32
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 1 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = m.G0
	d = 32
	c = r - d
	m.G0 = c
	e = c + 16
	Fn29839(m, q, e)
	a = m.M
	Fn29839(m, l1, c)
	a = m.M
	s = Fn29840(m, e, c)
	a = m.M
	m.G0 = c + d
	if s != 0 {
		goto b
	}
c:
	Fn33582(m, b+31, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 44, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if u(y) < 3 {
		goto b
	}
	f = 8
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = K
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = L
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	A = Fn33583(m, l1, g+-72, g+-48, b+f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 44, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn33556(m, l0+4, E+-2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn33582(m, b+31, l0, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
b:
	m.G0 = b + 32
	return
a:
	return
}
func Fn34355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var P, c, Q, R, S, x, T, U, V, W, f, h, y, z, d, A i
	var k, l, C, n, o, X, D, Y, Z, aa, ab, E, ac, ad, ae, af i
	var g, q, F, G, e, H, r, s, K, t, w, ag, L, ah, ai, aj i
	var N, O i
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az j
	_, _ = Z, ai
	P = m.G0
	c = P - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = l6
	base.MemoryCopy(m, c+8, l2, i(160))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 248, 4)))
	R = *I(p.Add(a, v(u(l4))+244))
	if R != 1 {
		goto a
	}
	S = Fn30044(m, l0)
	a = m.M
	if S == 2 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	V = Fn30035(m, l5)
	a = m.M
	W = Fn30039(m, l5, T, U, V)
	a = m.M
	f = c + 8
	h = l4 + 56
	switch W + 1 {
	case 0:
		goto j
	case 1:
		z = 0
		goto k
	case 2:
		y = 2
		goto c
	default:
	}
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4))) = 3
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l4+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	*J(p.Add(a, u(f))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 8)))
	*J(p.Add(a, v(u(f))+56)) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l4+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l4+168)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l4+184)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l4+192)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = ar
	z = 1
k:
	if z == 0 {
		goto a
	}
	d = c + 8
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	switch A + -2 {
	case 0:
		goto m
	case 1:
		k = 2
		goto d
	default:
		l = A
	}
n:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	switch C + -2 {
	case 0:
		goto o
	case 1:
		n = 2
		goto e
	default:
		o = C
	}
p:
	if u(l+-1) < 2 {
		goto q
	}
	if 1 < u(o+-1) {
		goto r
	}
q:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(d))+16)) = X
r:
	D = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 1))) = b(base.B2i32(o != D))
	*B(p.Add(a, v(u(d))+92)) = b(base.B2i32(l != D))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Z = Fn30000(m, Y, c+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto f
	}
a:
	if Q != 1 {
		goto b
	}
	ab = Fn30044(m, l1)
	a = m.M
	if ab == 2 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	ae = Fn30038(m, l5)
	a = m.M
	af = Fn30039(m, l5, ac, ad, ae)
	a = m.M
	g = c + 8
	q = l4 + 56
	switch af + 1 {
	case 0:
		goto s
	case 1:
		G = 0
		goto t
	case 2:
		F = 2
		goto g
	default:
	}
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4))) = 3
	N = 72
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l4+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = as
	at = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*J(p.Add(a, u(g))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8))) = au
	av = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+N)), 0, 8))) = av
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l4+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = aw
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 8))) = ax
	O = 136
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(l4+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l4+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = az
	G = 1
t:
	if G == 0 {
		goto b
	}
	e = c + 8
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	switch H + -2 {
	case 0:
		goto v
	case 1:
		r = 2
		goto h
	default:
		s = H
	}
w:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	switch K + -2 {
	case 0:
		goto x
	case 1:
		t = 2
		goto i
	default:
		w = K
	}
y:
	if u(s+-1) < 2 {
		goto z
	}
	if 1 < u(w+-1) {
		goto A
	}
z:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(e))+16)) = ag
A:
	L = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 1))) = b(base.B2i32(w != L))
	*B(p.Add(a, v(u(e))+92)) = b(base.B2i32(s != L))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ai = Fn30000(m, ah, c+8)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto f
	}
b:
	m.G0 = c + 176
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4))) = y
	goto l
j:
	y = 1
	goto c
d:
	*I(p.Add(a, v(u(d))+32)) = k
	l = k
	goto n
m:
	k = 1
	goto d
e:
	*I(p.Add(a, v(u(d))+96)) = n
	o = n
	goto p
o:
	n = 1
	goto e
f:
	return
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4))) = F
	goto u
s:
	F = 1
	goto g
h:
	*I(p.Add(a, v(u(e))+32)) = r
	s = r
	goto w
v:
	r = 1
	goto h
i:
	*I(p.Add(a, v(u(e))+96)) = t
	w = t
	goto y
x:
	t = 1
	goto i
}
func Fn34383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var P, c, Q, R, S, x, T, U, V, W, f, h, y, z, d, A i
	var k, l, C, n, o, X, D, Y, Z, aa, ab, E, ac, ad, ae, af i
	var g, q, F, G, e, H, r, s, K, t, w, ag, L, ah, ai, aj i
	var N, O i
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az j
	_, _ = Z, ai
	P = m.G0
	c = P - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = l6
	base.MemoryCopy(m, c+8, l2, i(160))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 248, 4)))
	R = *I(p.Add(a, v(u(l4))+244))
	if R != 1 {
		goto a
	}
	S = Fn30044(m, l0)
	a = m.M
	if S == 2 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	V = Fn30035(m, l5)
	a = m.M
	W = Fn30039(m, l5, T, U, V)
	a = m.M
	f = c + 8
	h = l4 + 56
	switch W + 1 {
	case 0:
		goto j
	case 1:
		z = 0
		goto k
	case 2:
		y = 2
		goto c
	default:
	}
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4))) = 3
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l4+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	*J(p.Add(a, u(f))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 8)))
	*J(p.Add(a, v(u(f))+56)) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l4+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l4+168)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l4+184)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l4+192)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = ar
	z = 1
k:
	if z == 0 {
		goto a
	}
	d = c + 8
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	switch A + -2 {
	case 0:
		goto m
	case 1:
		k = 2
		goto d
	default:
		l = A
	}
n:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	switch C + -2 {
	case 0:
		goto o
	case 1:
		n = 2
		goto e
	default:
		o = C
	}
p:
	if u(l+-1) < 2 {
		goto q
	}
	if 1 < u(o+-1) {
		goto r
	}
q:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(d))+16)) = X
r:
	D = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 1))) = b(base.B2i32(o != D))
	*B(p.Add(a, v(u(d))+92)) = b(base.B2i32(l != D))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Z = Fn30000(m, Y, c+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto f
	}
a:
	if Q != 1 {
		goto b
	}
	ab = Fn30044(m, l1)
	a = m.M
	if ab == 2 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	ae = Fn30038(m, l5)
	a = m.M
	af = Fn30039(m, l5, ac, ad, ae)
	a = m.M
	g = c + 8
	q = l4 + 56
	switch af + 1 {
	case 0:
		goto s
	case 1:
		G = 0
		goto t
	case 2:
		F = 2
		goto g
	default:
	}
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4))) = 3
	N = 72
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l4+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = as
	at = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*J(p.Add(a, u(g))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8))) = au
	av = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+N)), 0, 8))) = av
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l4+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = aw
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 8))) = ax
	O = 136
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(l4+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l4+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = az
	G = 1
t:
	if G == 0 {
		goto b
	}
	e = c + 8
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	switch H + -2 {
	case 0:
		goto v
	case 1:
		r = 2
		goto h
	default:
		s = H
	}
w:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	switch K + -2 {
	case 0:
		goto x
	case 1:
		t = 2
		goto i
	default:
		w = K
	}
y:
	if u(s+-1) < 2 {
		goto z
	}
	if 1 < u(w+-1) {
		goto A
	}
z:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(e))+16)) = ag
A:
	L = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 1))) = b(base.B2i32(w != L))
	*B(p.Add(a, v(u(e))+92)) = b(base.B2i32(s != L))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ai = Fn30000(m, ah, c+8)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto f
	}
b:
	m.G0 = c + 176
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4))) = y
	goto l
j:
	y = 1
	goto c
d:
	*I(p.Add(a, v(u(d))+32)) = k
	l = k
	goto n
m:
	k = 1
	goto d
e:
	*I(p.Add(a, v(u(d))+96)) = n
	o = n
	goto p
o:
	n = 1
	goto e
f:
	return
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4))) = F
	goto u
s:
	F = 1
	goto g
h:
	*I(p.Add(a, v(u(e))+32)) = r
	s = r
	goto w
v:
	r = 1
	goto h
i:
	*I(p.Add(a, v(u(e))+96)) = t
	w = t
	goto y
x:
	t = 1
	goto i
}
func Fn35109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, c, D, s, t, n, d, e, E, w, F, f, g, G i
	var x, y, h, j, H, z, K, o, q, L, r, N, O, k, l, P i
	var A, Q i
	B = m.G0
	b = B - 16
	m.G0 = b
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, u(l0)))
	if u((C-c)>>2) < u(l3) {
		goto c
	}
	D = *I(p.Add(a, v(u(l0))+4))
	s = D - c
	if u(l3) <= u(s>>2) {
		goto d
	}
	t = b + 8
	n = l1 + s
	d = l1
	e = c
e:
	if d == n {
		goto f
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = E
	w = 4
	d = d + w
	e = e + w
	goto e
g:
	Fn35103(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return
c:
	o = *I(p.Add(a, u(l0)))
	if o == 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+4)) = o
	Fn9058(m, o)
	a = m.M
	*I(p.Add(a, v(u(l0))+8)) = 0
	*J(p.Add(a, u(l0))) = 0
h:
	q = Fn35099(m, l0, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if 1073741824 <= u(q) {
		goto g
	}
	r = Fn35104(m, l0+12, q, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = r
	*I(p.Add(a, u(l0))) = r
	*I(p.Add(a, v(u(l0))+8)) = r + q<<2
	O = *I(p.Add(a, v(u(l0))+4))
	k = l1
	l = O
i:
	if k == l2 {
		goto j
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = P
	A = 4
	k = k + A
	l = l + A
	goto i
d:
	y = b + 8
	h = l1
	j = c
k:
	if h == l2 {
		goto l
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = H
	z = 4
	h = h + z
	j = j + z
	goto k
m:
	F = *I(p.Add(a, v(u(l0))+4))
	f = n
	g = F
n:
	if f == l2 {
		goto o
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = G
	x = 4
	f = f + x
	g = g + x
	goto n
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = e
	*I(p.Add(a, u(t))) = n
	goto m
o:
	*I(p.Add(a, v(u(l0))+4)) = g
	goto b
p:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+4)) = K
	goto b
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = j
	*I(p.Add(a, u(y))) = l2
	goto p
a:
	return
j:
	*I(p.Add(a, v(u(l0))+4)) = l
	goto b
}
func Fn36614(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, k, l, n, o, q, r, s, d, t, f, g, w, x, e i
	var y, z, A, C, D, E i
	var F, G, H j
	_ = A
	h = m.G0
	c = h - 16
	m.G0 = c
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	switch o {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
a:
	m.G0 = c + 16
	return 1
b:
	z = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	if z == 0 {
		goto f
	}
	m.ExcPending = 1
c:
	return 0
e:
	f = 8
	g = *I(p.Add(a, v(u(l0))+4))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(g+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 8))) = F
	G = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = G
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	e = w
g:
	if e == x {
		goto a
	}
	Fn36613(m, e, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = e + 44
	goto g
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = r
h:
	if d == s {
		goto a
	}
	Fn36612(m, d, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	d = d + 44
	goto h
f:
	m.G0 = c
	A = Fn9042(m, i(H))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(D)
	Fn9043(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn37041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aD, b, aE, h, aF, c, aG, t, w, o, x, y, z, aH, k, aI i
	var e, aJ, A, B, q, C, E, F, aK, l, aL, f, aM, G, H, r i
	var K, L, N, aN, n, aO, g, aP, O, P, s, Q, R, S, aQ i
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 j
	var a7, a8, a9, ba, bb, bc, bd, be j
	var T, bf, U, bg, V, W, bh, X, bi, Y, Z, bj, aa, bk, ab, ac d
	var bl, ad, bm, ae, af, bn, ag, bo, ah, ai, bp, aj, bq, ak, al, br d
	var am, bs, an, ao, bt, ap, bu, aq, ar, bv, as, bw, at, au, bx, av d
	var by, aw, ax, bz, ay, bA, az, aA, bB, aB, bC, aC d
	aD = m.G0
	b = aD - 32
	m.G0 = b
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = aR
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(b))+16)) = aS
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(b))+8)) = aT
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, u(b))) = aU
	Fn37040(m, b+24, b+16, b+8, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	h = Fn36742(m, l4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	c = Fn36742(m, l3)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	T = d(0)
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	*J(p.Add(a, v(u(h))+16)) = aV | 2199023255552
	t = *I(p.Add(a, v(u(h))+8))
	if t == 0 {
		U = T
		goto c
	}
	bf = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	U = bf
c:
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, v(u(c))+16)) = aW | 2199023255552
	w = *I(p.Add(a, v(u(c))+8))
	if w == 0 {
		V = T
		goto d
	}
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	V = bg
d:
	aX = *J(p.Add(a, v(u(h))+16))
	*J(p.Add(a, v(u(h))+16)) = aX | 2199023255552
	o = *I(p.Add(a, v(u(h))+8))
	if base.F64_eq(U, V) != 0 {
		goto e
	}
	W = d(0)
	if o == 0 {
		X = W
		goto f
	}
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	X = bh
f:
	aY = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+16)) = aY | 2199023255552
	x = *I(p.Add(a, v(u(c))+8))
	if x == 0 {
		Y = W
		goto g
	}
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	Y = bi
g:
	z = base.F64_lt(X, Y)
h:
	if z == 0 {
		goto b
	}
	Fn37037(m, l3, l4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	k = Fn36742(m, l3)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	e = Fn36742(m, l2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	ac = d(0)
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	*J(p.Add(a, v(u(k))+16)) = a0 | 2199023255552
	A = *I(p.Add(a, v(u(k))+8))
	if A == 0 {
		ad = ac
		goto i
	}
	bl = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	ad = bl
i:
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*J(p.Add(a, v(u(e))+16)) = a1 | 2199023255552
	B = *I(p.Add(a, v(u(e))+8))
	if B == 0 {
		ae = ac
		goto j
	}
	bm = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	ae = bm
j:
	a2 = *J(p.Add(a, v(u(k))+16))
	*J(p.Add(a, v(u(k))+16)) = a2 | 2199023255552
	q = *I(p.Add(a, v(u(k))+8))
	if base.F64_eq(ad, ae) != 0 {
		goto k
	}
	af = d(0)
	if q == 0 {
		ag = af
		goto l
	}
	bn = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	ag = bn
l:
	a3 = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, v(u(e))+16)) = a3 | 2199023255552
	C = *I(p.Add(a, v(u(e))+8))
	if C == 0 {
		ah = af
		goto m
	}
	bo = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	ah = bo
m:
	F = base.F64_lt(ag, ah)
n:
	if F == 0 {
		goto b
	}
	Fn37037(m, l2, l3)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	l = Fn36742(m, l2)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	f = Fn36742(m, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	al = d(0)
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	*J(p.Add(a, v(u(l))+16)) = a5 | 2199023255552
	G = *I(p.Add(a, v(u(l))+8))
	if G == 0 {
		am = al
		goto o
	}
	br = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	am = br
o:
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*J(p.Add(a, v(u(f))+16)) = a6 | 2199023255552
	H = *I(p.Add(a, v(u(f))+8))
	if H == 0 {
		an = al
		goto p
	}
	bs = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	an = bs
p:
	a7 = *J(p.Add(a, v(u(l))+16))
	*J(p.Add(a, v(u(l))+16)) = a7 | 2199023255552
	r = *I(p.Add(a, v(u(l))+8))
	if base.F64_eq(am, an) != 0 {
		goto q
	}
	ao = d(0)
	if r == 0 {
		ap = ao
		goto r
	}
	bt = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	ap = bt
r:
	a8 = *J(p.Add(a, v(u(f))+16))
	*J(p.Add(a, v(u(f))+16)) = a8 | 2199023255552
	K = *I(p.Add(a, v(u(f))+8))
	if K == 0 {
		aq = ao
		goto s
	}
	bu = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	aq = bu
s:
	N = base.F64_lt(ap, aq)
t:
	if N == 0 {
		goto b
	}
	Fn37037(m, l1, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	n = Fn36742(m, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	g = Fn36742(m, l0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	au = d(0)
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
	*J(p.Add(a, v(u(n))+16)) = ba | 2199023255552
	O = *I(p.Add(a, v(u(n))+8))
	if O == 0 {
		av = au
		goto u
	}
	bx = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	av = bx
u:
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*J(p.Add(a, v(u(g))+16)) = bb | 2199023255552
	P = *I(p.Add(a, v(u(g))+8))
	if P == 0 {
		aw = au
		goto v
	}
	by = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	aw = by
v:
	bc = *J(p.Add(a, v(u(n))+16))
	*J(p.Add(a, v(u(n))+16)) = bc | 2199023255552
	s = *I(p.Add(a, v(u(n))+8))
	if base.F64_eq(av, aw) != 0 {
		goto w
	}
	ax = d(0)
	if s == 0 {
		ay = ax
		goto x
	}
	bz = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	ay = bz
x:
	bd = *J(p.Add(a, v(u(g))+16))
	*J(p.Add(a, v(u(g))+16)) = bd | 2199023255552
	Q = *I(p.Add(a, v(u(g))+8))
	if Q == 0 {
		az = ax
		goto y
	}
	bA = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	az = bA
y:
	S = base.F64_lt(ay, az)
z:
	if S == 0 {
		goto b
	}
	Fn37037(m, l0, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
e:
	Z = d(0)
	if o == 0 {
		aa = Z
		goto A
	}
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	aa = bj
A:
	aZ = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+16)) = aZ | 2199023255552
	y = *I(p.Add(a, v(u(c))+8))
	if y == 0 {
		ab = Z
		goto B
	}
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	ab = bk
B:
	z = base.F64_lt(aa, ab)
	goto h
k:
	ai = d(0)
	if q == 0 {
		aj = ai
		goto C
	}
	bp = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	aj = bp
C:
	a4 = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, v(u(e))+16)) = a4 | 2199023255552
	E = *I(p.Add(a, v(u(e))+8))
	if E == 0 {
		ak = ai
		goto D
	}
	bq = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	ak = bq
D:
	F = base.F64_lt(aj, ak)
	goto n
q:
	ar = d(0)
	if r == 0 {
		as = ar
		goto E
	}
	bv = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	as = bv
E:
	a9 = *J(p.Add(a, v(u(f))+16))
	*J(p.Add(a, v(u(f))+16)) = a9 | 2199023255552
	L = *I(p.Add(a, v(u(f))+8))
	if L == 0 {
		at = ar
		goto F
	}
	bw = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	at = bw
F:
	N = base.F64_lt(as, at)
	goto t
w:
	aA = d(0)
	if s == 0 {
		aB = aA
		goto G
	}
	bB = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	aB = bB
G:
	be = *J(p.Add(a, v(u(g))+16))
	*J(p.Add(a, v(u(g))+16)) = be | 2199023255552
	R = *I(p.Add(a, v(u(g))+8))
	if R == 0 {
		aC = aA
		goto H
	}
	bC = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
	aC = bC
H:
	S = base.F64_lt(aB, aC)
	goto z
}
func Fn37274(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, t, g, e, c, f, h, r, w, H, K, L, k, x, s, y i
	var N, O, P, l, z, A, C, n, o, d, Q, R, D, S, E, T i
	var F, G i
	var U j
	q = l1 + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if t != 0 {
		goto e
	}
	n = q
	o = q
a:
	d = Fn9012(m, 24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = d
	*I(p.Add(a, v(u(d))+8)) = o
	R = *I(p.Add(a, u(l1)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if D == 0 {
		goto g
	}
	*I(p.Add(a, u(l1))) = D
g:
	S = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, S, d)
	a = m.M
	E = 1
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = T + E
	F = d
	G = E
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(G)
	*I(p.Add(a, u(l0))) = F
	return
e:
	e = q
	f = t
	g = e
	c = f
d:
	h = c + 16
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if w == 0 {
		goto i
	}
	if r != 0 {
		goto j
	}
	k = 0
b:
	if k == 0 {
		goto k
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if x != 0 {
		e = c
		f = x
		g = e
		c = f
		goto d
	}
	n = c
	o = c
	goto a
l:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if C != 0 {
		F = C
		G = 0
		goto h
	}
	n = g
	o = c
	goto a
k:
	s = *I(p.Add(a, v(u(l2))+4))
	y = *I(p.Add(a, v(u(h))+4))
	if y == 0 {
		goto m
	}
	if s != 0 {
		goto n
	}
	l = 0
c:
	if l == 0 {
		goto l
	}
	z = c + 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if A != 0 {
		e = z
		f = A
		g = e
		c = f
		goto d
	}
	n = z
	o = c
	goto a
i:
	if r == 0 {
		goto o
	}
	k = 1
	goto b
j:
	H = Fn29593(m, w, r)
	a = m.M
	k = H
	goto b
o:
	K = *I(p.Add(a, u(l2)))
	L = *I(p.Add(a, u(h)))
	k = base.B2i32(u(K) < u(L))
	goto b
m:
	if s == 0 {
		goto p
	}
	l = 1
	goto c
n:
	N = Fn29593(m, y, s)
	a = m.M
	l = N
	goto c
p:
	O = *I(p.Add(a, u(h)))
	P = *I(p.Add(a, u(l2)))
	l = base.B2i32(u(O) < u(P))
	goto c
f:
	return
}
func Fn37277(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, x, k, e, l, c, y, n, o, q, f, g, h, d, z, A i
	var r, C, s, D, t, w i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if j != 0 {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = l1 + 4
	f = k
	g = x
	h = k
a:
	d = Fn9012(m, 20)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = g
	*I(p.Add(a, v(u(d))+8)) = f
	A = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if r == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = r
e:
	C = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, C, d)
	a = m.M
	s = 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = D + s
	t = d
	w = s
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(w)
	*I(p.Add(a, u(l0))) = t
	return
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	c = j
b:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	if u(n) <= u(l) {
		goto g
	}
	o = *I(p.Add(a, u(c)))
	if o != 0 {
		c = o
		goto b
	}
	f = c
	g = e
	h = c
	goto a
h:
	f = c
	g = e
	h = c + 4
	goto a
g:
	if !(u(n) < u(l)) {
		t = c
		w = 0
		goto f
	}
	q = *I(p.Add(a, v(u(c))+4))
	if q != 0 {
		c = q
		goto b
	}
	goto h
d:
	return
}
func Fn37430(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, g, e, c, f, o, A, C, q, D, E, r, s, t, h i
	var k, d, F, G, w, H, x, K, y, z i
	var L j
	l = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto e
	}
	h = l
	k = l
a:
	d = Fn9012(m, 24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = d
	*I(p.Add(a, v(u(d))+8)) = k
	G = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if w == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = w
f:
	H = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, H, d)
	a = m.M
	x = 1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = K + x
	y = d
	z = x
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(z)
	*I(p.Add(a, u(l0))) = y
	return
e:
	e = l
	f = n
	g = e
	c = f
c:
	o = c + 16
	A = Fn37440(m, l2, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if A == 0 {
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if q != 0 {
		e = c
		f = q
		g = e
		c = f
		goto c
	}
	h = c
	k = c
	goto a
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if t != 0 {
		y = t
		z = 0
		goto g
	}
	h = g
	k = c
	goto a
h:
	D = Fn37440(m, o, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == 0 {
		goto d
	}
	r = c + 4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if s != 0 {
		e = r
		f = s
		g = e
		c = f
		goto c
	}
	h = r
	k = c
	goto a
b:
	return
	goto d
}
func Fn37433(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, x, k, e, l, c, y, n, o, q, f, g, h, d, z, A i
	var r, C, s, D, t, w i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if j != 0 {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = l1 + 4
	f = k
	g = x
	h = k
a:
	d = Fn9012(m, 20)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = g
	*I(p.Add(a, v(u(d))+8)) = f
	A = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if r == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = r
e:
	C = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, C, d)
	a = m.M
	s = 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = D + s
	t = d
	w = s
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(w)
	*I(p.Add(a, u(l0))) = t
	return
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	c = j
b:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	if u(n) <= u(l) {
		goto g
	}
	o = *I(p.Add(a, u(c)))
	if o != 0 {
		c = o
		goto b
	}
	f = c
	g = e
	h = c
	goto a
h:
	f = c
	g = e
	h = c + 4
	goto a
g:
	if !(u(n) < u(l)) {
		t = c
		w = 0
		goto f
	}
	q = *I(p.Add(a, v(u(c))+4))
	if q != 0 {
		c = q
		goto b
	}
	goto h
d:
	return
}
func Fn37515(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, q, d, e, r, s, t, f, w, x, y, z, A, c, B i
	var g, h, C, D, E, F, G, H, K i
	var l, n, L j
	o = m.G0
	b = Fn9012(m, 44)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10843676
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = d
	l = 0
	*J(p.Add(a, v(u(b))+8)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = d
	*J(p.Add(a, v(u(b))+28)) = l
	*I(p.Add(a, v(u(b))+24)) = 10843264
	*I(p.Add(a, v(u(b))+4)) = 10843180
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(b))+20)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = e
	Fn37524(m, l1, b, l0+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, u(b)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	f = m.T0[t].(func(*base.Module, i) i)(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 44, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if u(z) <= 3 {
		goto d
	}
	return b
a:
	return 0
c:
	G = *I(p.Add(a, u(b)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	m.T0[H].(func(*base.Module, i))(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return c
b:
	C = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = o
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	m.T0[E].(func(*base.Module, i))(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto a
d:
	c = Fn9012(m, 44)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10843676
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = g
	n = 0
	*J(p.Add(a, v(u(c))+8)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = g
	*J(p.Add(a, v(u(c))+28)) = n
	*I(p.Add(a, v(u(c))+24)) = 10843264
	*I(p.Add(a, v(u(c))+4)) = 10843180
	h = *I(p.Add(a, k[28]))
	*I(p.Add(a, v(u(c))+20)) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = h
	goto c
	goto c
}
func Fn38759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, O, P, s, t, Q, k, R, S, l, f, c, n, o, w, g i
	var x, e, T, b, U, V, y, z, W, X, h, A, q, r, j, B i
	var Y, Z, C, E, F, G, aa, ab, H, J, ac, ad, K, L i
	var ae, af d
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if N == 1 {
		L = 0
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	s = O + P*44
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if -1 < t {
		goto d
	}
	k = s + 4
e:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	S = *I(p.Add(a, v(u(l2))+48))
	l = 24
	f = R + S*l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	w = -24
	g = c + (n-o)*l + w
	x = *I(p.Add(a, v(u(k))+4))
	e = c + (o^-1)*l + w
	T = m.G0
	b = T - 16
	m.G0 = b
	ae = *D(p.Add(a, u(l2)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = ae
	af = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, u(b))) = af
	U = Fn29370(m, b+8, b)
	a = m.M
	if U == n {
		y = n
		goto f
	}
	V = Fn38176(m, l2, e)
	a = m.M
	y = V
f:
	m.G0 = b + 16
	if y == 0 {
		goto g
	}
	z = -24
	W = base.I32_div_s(x-c, z)
	X = base.I32_rem_u_s(o+1, W+-1)
	h = c + (0-X)*24
	A = h + z
	q = h
h:
	r = q + -24
	if r != x {
		goto i
	}
	j = c
j:
	if j != h {
		goto k
	}
	E = h
l:
	F = E + -24
	G = Fn38174(m, g, l2, f)
	a = m.M
	aa = Fn38174(m, g, l2, F)
	a = m.M
	if G*aa == -1 {
		H = G
		goto m
	}
	ab = Fn29558(m, e, F, f)
	a = m.M
	H = ab
m:
	return base.B2i32(H == -1)
a:
	return L
d:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	k = Q + t*24
	goto e
g:
	J = Fn38174(m, g, l2, f)
	a = m.M
	ac = Fn38174(m, g, l2, e)
	a = m.M
	if J*ac == -1 {
		K = J
		goto n
	}
	ad = Fn38175(m, l2, e, f)
	a = m.M
	K = ad
n:
	L = base.B2i32(K == -1)
	goto a
b:
	E = C
	goto l
o:
	C = r
	goto b
i:
	Z = Fn29294(m, A, q+-48)
	a = m.M
	if Z != 0 {
		q = r
		goto h
	}
	goto o
c:
	C = j + 0
	goto b
k:
	B = j + -24
	Y = Fn29294(m, A, B)
	a = m.M
	if Y != 0 {
		j = B
		goto j
	}
	goto c
	goto c
}
func Fn39002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, S, T, t, w, U, n, V, W, o, f, d, q, x, g, y i
	var h, X, z, e, A, Y, B, Z, aa, k, C, r, s, l, D, ab i
	var ac, E, F, G, ad, b, H, K, ae, af, L, ag, c, N, O, ah i
	var ai, P, Q i
	var aj, ak, al, am j
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if R == 1 {
		Q = 0
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	t = S + T*44
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if -1 < w {
		goto d
	}
	n = t + 4
e:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	W = *I(p.Add(a, v(u(l2))+48))
	o = 24
	f = V + W*o
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	x = -24
	g = d + (0-q)*o + x
	y = *I(p.Add(a, v(u(n))+4))
	h = d + (q^-1)*o + x
	X = m.G0
	z = 32
	e = X - z
	m.G0 = e
	A = e + 16
	Fn29877(m, l2, A)
	a = m.M
	Fn29839(m, h, e)
	a = m.M
	Y = Fn29840(m, A, e)
	a = m.M
	m.G0 = e + z
	if Y == 0 {
		goto f
	}
	B = -24
	Z = base.I32_div_s(y-d, B)
	aa = base.I32_rem_u_s(q+1, Z+-1)
	k = d + (0-aa)*24
	C = k + B
	r = k
g:
	s = r + -24
	if s != y {
		goto h
	}
	l = d
i:
	if l != k {
		goto j
	}
	F = k
k:
	G = F + -24
	ad = m.G0
	b = ad - 16
	m.G0 = b
	H = 8
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l3+H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+H)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = ak
	K = Fn38480(m, b, g, l2, f)
	a = m.M
	ae = Fn38480(m, b, g, l2, G)
	a = m.M
	if K*ae == -1 {
		L = K
		goto l
	}
	af = Fn30039(m, b, h, G, f)
	a = m.M
	L = af
l:
	m.G0 = b + 16
	return base.B2i32(L == -1)
a:
	return Q
d:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4)))
	n = U + w*24
	goto e
f:
	ag = m.G0
	c = ag - 16
	m.G0 = c
	N = 8
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l3+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+N)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = am
	O = Fn38480(m, c, g, l2, f)
	a = m.M
	ah = Fn38480(m, c, g, l2, h)
	a = m.M
	if O*ah == -1 {
		P = O
		goto m
	}
	ai = Fn38481(m, c, l2, h, f)
	a = m.M
	P = ai
m:
	m.G0 = c + 16
	Q = base.B2i32(P == -1)
	goto a
b:
	F = E
	goto k
n:
	E = s
	goto b
h:
	ac = Fn29296(m, C, r+-48)
	a = m.M
	if ac != 0 {
		r = s
		goto g
	}
	goto n
c:
	E = l + 0
	goto b
j:
	D = l + -24
	ab = Fn29296(m, C, D)
	a = m.M
	if ab != 0 {
		l = D
		goto i
	}
	goto c
	goto c
}
func Fn39672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var P, c, Q, R, S, x, T, U, V, W, f, h, y, z, d, A i
	var k, l, C, n, o, X, D, Y, Z, aa, ab, E, ac, ad, ae, af i
	var g, q, F, G, e, H, r, s, K, t, w, ag, L, ah, ai, aj i
	var N, O i
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az j
	_, _ = Z, ai
	P = m.G0
	c = P - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = l6
	base.MemoryCopy(m, c+8, l2, i(160))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 248, 4)))
	R = *I(p.Add(a, v(u(l4))+244))
	if R != 1 {
		goto a
	}
	S = Fn39690(m, l0)
	a = m.M
	if S == 2 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	V = Fn39686(m, l5)
	a = m.M
	W = Fn30039(m, l5, T, U, V)
	a = m.M
	f = c + 8
	h = l4 + 56
	switch W + 1 {
	case 0:
		goto j
	case 1:
		z = 0
		goto k
	case 2:
		y = 2
		goto c
	default:
	}
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4))) = 3
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l4+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	*J(p.Add(a, u(f))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 8)))
	*J(p.Add(a, v(u(f))+56)) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l4+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l4+168)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l4+184)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l4+192)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = ar
	z = 1
k:
	if z == 0 {
		goto a
	}
	d = c + 8
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	switch A + -2 {
	case 0:
		goto m
	case 1:
		k = 2
		goto d
	default:
		l = A
	}
n:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	switch C + -2 {
	case 0:
		goto o
	case 1:
		n = 2
		goto e
	default:
		o = C
	}
p:
	if u(l+-1) < 2 {
		goto q
	}
	if 1 < u(o+-1) {
		goto r
	}
q:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(d))+16)) = X
r:
	D = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 1))) = b(base.B2i32(o != D))
	*B(p.Add(a, v(u(d))+92)) = b(base.B2i32(l != D))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Z = Fn30000(m, Y, c+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto f
	}
a:
	if Q != 1 {
		goto b
	}
	ab = Fn39690(m, l1)
	a = m.M
	if ab == 2 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	ae = Fn39688(m, l5)
	a = m.M
	af = Fn30039(m, l5, ac, ad, ae)
	a = m.M
	g = c + 8
	q = l4 + 56
	switch af + 1 {
	case 0:
		goto s
	case 1:
		G = 0
		goto t
	case 2:
		F = 2
		goto g
	default:
	}
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4))) = 3
	N = 72
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l4+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = as
	at = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*J(p.Add(a, u(g))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8))) = au
	av = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+N)), 0, 8))) = av
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l4+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = aw
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 8))) = ax
	O = 136
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(l4+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l4+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = az
	G = 1
t:
	if G == 0 {
		goto b
	}
	e = c + 8
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	switch H + -2 {
	case 0:
		goto v
	case 1:
		r = 2
		goto h
	default:
		s = H
	}
w:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	switch K + -2 {
	case 0:
		goto x
	case 1:
		t = 2
		goto i
	default:
		w = K
	}
y:
	if u(s+-1) < 2 {
		goto z
	}
	if 1 < u(w+-1) {
		goto A
	}
z:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(e))+16)) = ag
A:
	L = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 1))) = b(base.B2i32(w != L))
	*B(p.Add(a, v(u(e))+92)) = b(base.B2i32(s != L))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ai = Fn30000(m, ah, c+8)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto f
	}
b:
	m.G0 = c + 176
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4))) = y
	goto l
j:
	y = 1
	goto c
d:
	*I(p.Add(a, v(u(d))+32)) = k
	l = k
	goto n
m:
	k = 1
	goto d
e:
	*I(p.Add(a, v(u(d))+96)) = n
	o = n
	goto p
o:
	n = 1
	goto e
f:
	return
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4))) = F
	goto u
s:
	F = 1
	goto g
h:
	*I(p.Add(a, v(u(e))+32)) = r
	s = r
	goto w
v:
	r = 1
	goto h
i:
	*I(p.Add(a, v(u(e))+96)) = t
	w = t
	goto y
x:
	t = 1
	goto i
}
func Fn40335(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var t, w, x, y, z, A, c, B, C, j, E, F, G, H, f, k i
	var g, J, l i
	var e, b, K, L, n, N, O, o, h, q, r, s d
	Fn40303(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn40303(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 44, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = d(0)
	c = 0
b:
	if c == z {
		goto c
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn40303(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = B + c*24
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 44, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = G
	b = d(0)
	k = 1
	g = 0
d:
	if f == 0 {
		goto e
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = J + g
	K = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	n = base.F64_sub(K, L)
	N = *D(p.Add(a, v(u(j))+8))
	O = *D(p.Add(a, v(u(l))+8))
	o = base.F64_sub(N, O)
	h = base.F64_sqrt(base.F64_add(base.F64_mul(n, n), base.F64_add(base.F64_mul(o, o), d(0))))
	if base.F64_lt(h, b) != 0 {
		goto f
	}
	q = b
g:
	if k&1 != 0 {
		goto h
	}
	r = q
i:
	f = f + -1
	b = r
	k = 0
	g = g + 24
	goto d
a:
	return d(0)
c:
	return e
e:
	if base.F64_gt(b, e) != 0 {
		goto j
	}
	s = e
k:
	e = s
	c = c + 1
	goto b
f:
	q = h
	goto g
h:
	r = h
	goto i
j:
	s = b
	goto k
}
func Fn41373(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, c, s, g, h, k, f, l, t, n, e, o, w, x, y, z i
	var A i
	var q j
	var C, E, F, G d
	r = m.G0
	c = r - 48
	m.G0 = c
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if s != 0 {
	} else {
		g = *I(p.Add(a, v(u(l0))+12))
		h = 10841392
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = h
		q = 9221120237041090560
		*J(p.Add(a, v(u(c))+16)) = q
		*J(p.Add(a, v(u(c))+8)) = q
		*I(p.Add(a, u(c))) = h
		C = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = C
		E = *D(p.Add(a, v(u(g))+8))
		*D(p.Add(a, v(u(c))+32)) = E
		k = l0 + 16
		f = 0
		for {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			F = *D(p.Add(a, base.MemoryEA(m, v(u(l+-8)), 0, 8)))
			*D(p.Add(a, v(u(c))+16)) = F
			G = *D(p.Add(a, base.MemoryEA(m, v(u(l+-16)), 0, 8)))
			*D(p.Add(a, v(u(c))+8)) = G
			t = m.G0
			n = 32
			e = t - n
			m.G0 = e
			o = e + 16
			Fn29839(m, c+24, o)
			a = m.M
			Fn29839(m, c, e)
			a = m.M
			w = Fn29840(m, o, e)
			a = m.M
			m.G0 = e + n
			if w == 0 {
				break
			}
			x = *I(p.Add(a, u(l0)))
			y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 84, 4)))
			if u(y) <= u(f) {
				break
			}
			Fn30283(m, k, 1)
			a = m.M
			f = f + 1
			continue
			break
		}
		z = 1
		*B(p.Add(a, v(u(l0))+32)) = b(z)
	}
	A = *I(p.Add(a, v(u(l0))+16))
	m.G0 = c + 48
	return A + -24
}
func Fn41570(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, b, h, k, l, n, o, q, r, s, c, t, w, x, y i
	var z, A, e i
	var C, f, D j
	d = m.G0
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if g != 1 {
		goto b
	}
	b = Fn9012(m, 20)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10844232
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	*J(p.Add(a, v(u(b))+4)) = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l
	Fn41574(m, l1, l0+8, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	e = b
d:
	return e
b:
	c = Fn9012(m, 24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
	f = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = f
	*I(p.Add(a, u(c))) = 10841392
	Fn41575(m, l1, l0+8, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	e = c
	goto d
a:
	return 0
c:
	o = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	m.T0[r].(func(*base.Module, i))(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
e:
	x = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	m.T0[z].(func(*base.Module, i))(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
}
func Fn41571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, b, h, k, l, n, o, q, r, s, c, t, w, x, y i
	var z, A, e i
	var C, f, D j
	d = m.G0
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if g != 1 {
		goto b
	}
	b = Fn9012(m, 20)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10844076
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	*J(p.Add(a, v(u(b))+4)) = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l
	Fn41572(m, l1, l0+8, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	e = b
d:
	return e
b:
	c = Fn9012(m, 24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
	f = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = f
	*I(p.Add(a, u(c))) = 10841320
	Fn41573(m, l1, l0+8, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	e = c
	goto d
a:
	return 0
c:
	o = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	m.T0[r].(func(*base.Module, i))(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
e:
	x = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	m.T0[z].(func(*base.Module, i))(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
}
func Fn41969(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, c, l, n, o, q, d, r, s, t, w, x, y, z, e i
	var A, B, C, D, E, F, h, G, H, f, J, K, L, g, N, O i
	var P i
	var Q, R, T j
	k = m.G0
	b = k - 48
	m.G0 = b
	c = Fn9646(m, b+24, 1476482)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn41976(m, b+36, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	Fn14737(m, b+12, b+36, 412783)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	e = b + 36
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < A {
		goto d
	}
	B = *I(p.Add(a, u(e)))
	C = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, B, C&2147483647)
	a = m.M
d:
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < D {
		goto e
	}
	E = *I(p.Add(a, u(c)))
	F = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
e:
	h = Fn41871(m, l0, -17, b+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto f
	}
	g = b + 12
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < N {
		goto g
	}
	O = *I(p.Add(a, u(g)))
	P = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, O, P&2147483647)
	a = m.M
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 10894216
	m.G0 = b + 48
	return h
b:
	w = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < x {
		goto h
	}
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, y, z&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
a:
	return 0
c:
	q = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d = b + 36
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < r {
		goto i
	}
	s = *I(p.Add(a, u(d)))
	t = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto b
f:
	H = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	f = b + 12
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < J {
		goto j
	}
	K = *I(p.Add(a, u(f)))
	L = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
}
func Fn42024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, ah, e, ai, A, B, aj, ak, al, am, l, an, C, E, ao, ap d
	var aq, ar, k, h, X, g, Y, f, Z, aa, ab, c, R, F, ac, ad d
	var b, as, G, H, at, au, av, aw, n, ae, ax, K, L, ay, az, aA d
	var aB, o, r, aC, N, O, aD, aE, aF, aG, q, aH, aI, aJ, aK, af d
	var aL, aM d
	var aN, t, S, aO, aP, w, T, aQ, P, aR, x, U, aS, aT, y, V i
	var aU, aV, z, W, aW, aX i
	var Q, ag j
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	e = base.F64_mul(ah, d(0.5))
	aN = m.G0
	t = aN - 16
	m.G0 = t
	S = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(S) {
		goto h
	}
	if u(S) < 1044816030 {
		l = d(1)
		goto a
	}
	ai = Fn11982(m, e, d(0))
	a = m.M
	l = ai
a:
	m.G0 = t + 16
	aP = m.G0
	w = aP - 16
	m.G0 = w
	T = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(s))>>32)) & 2147483647
	if 1072243195 < u(T) {
		goto i
	}
	if u(T) < 1044816030 {
		k = d(1)
		goto b
	}
	an = Fn11982(m, s, d(0))
	a = m.M
	k = an
b:
	m.G0 = w + 16
	h = base.F64_mul(l, k)
	Q = base.I64_reinterpret_f64(h)
	P = base.I32_wrap_i64(j(v(Q)>>32)) & 2147483647
	if u(P) < 1072693248 {
		goto j
	}
	if P+-1072693248|base.I32_wrap_i64(Q) != 0 {
		goto k
	}
	if -1 < Q {
		goto l
	}
	X = d(3.141592653589793)
m:
	b = X
f:
	if base.F64_eq(b, d(0)) != 0 {
		goto n
	}
	aR = m.G0
	x = aR - 16
	m.G0 = x
	U = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(U) {
		goto o
	}
	if u(U) < 1045430272 {
		n = b
		goto c
	}
	as = Fn11985(m, b, d(0), 0)
	a = m.M
	n = as
c:
	m.G0 = x + 16
	ae = base.F64_div(d(1), n)
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = ae
	aT = m.G0
	y = aT - 16
	m.G0 = y
	V = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(V) {
		goto p
	}
	if u(V) < 1045430272 {
		o = e
		goto d
	}
	ax = Fn11985(m, e, d(0), 0)
	a = m.M
	o = ax
d:
	m.G0 = y + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = base.F64_mul(ae, base.F64_mul(o, base.F64_mul(k, base.F64_add(b, b))))
	r = *D(p.Add(a, u(l2)))
	aV = m.G0
	z = aV - 16
	m.G0 = z
	W = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(r))>>32)) & 2147483647
	if 1072243195 < u(W) {
		goto q
	}
	if u(W) < 1045430272 {
		q = r
		goto e
	}
	aC = Fn11985(m, r, d(0), 0)
	a = m.M
	q = aC
e:
	m.G0 = z + 16
	aH = *D(p.Add(a, u(l4)))
	*D(p.Add(a, u(l4))) = base.F64_mul(aH, base.F64_mul(b, q))
r:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if aX != 1 {
		goto s
	}
	aI = *D(p.Add(a, u(l1)))
	aJ = *D(p.Add(a, u(l0)))
	aK = *D(p.Add(a, u(l3)))
	af = d(0.5)
	*D(p.Add(a, u(l3))) = base.F64_mul(base.F64_add(base.F64_mul(aI, aJ), aK), af)
	aL = *D(p.Add(a, u(l4)))
	aM = *D(p.Add(a, u(l2)))
	*D(p.Add(a, u(l4))) = base.F64_mul(base.F64_add(aL, aM), af)
s:
	return
n:
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = ag
	goto r
h:
	if !(u(S) < 2146435072) {
		l = base.F64_sub(e, e)
		goto a
	}
	aO = Fn11984(m, e, t)
	a = m.M
	A = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	B = *D(p.Add(a, u(t)))
	switch aO & 3 {
	default:
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	}
	aj = Fn11982(m, B, A)
	a = m.M
	l = aj
	goto a
v:
	am = Fn11985(m, B, A, 1)
	a = m.M
	l = am
	goto a
u:
	al = Fn11982(m, B, A)
	a = m.M
	l = base.F64_neg(al)
	goto a
t:
	ak = Fn11985(m, B, A, 1)
	a = m.M
	l = base.F64_neg(ak)
	goto a
i:
	if !(u(T) < 2146435072) {
		k = base.F64_sub(s, s)
		goto b
	}
	aQ = Fn11984(m, s, w)
	a = m.M
	C = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	E = *D(p.Add(a, u(w)))
	switch aQ & 3 {
	default:
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	}
	ao = Fn11982(m, E, C)
	a = m.M
	k = ao
	goto b
y:
	ar = Fn11985(m, E, C, 1)
	a = m.M
	k = ar
	goto b
x:
	aq = Fn11982(m, E, C)
	a = m.M
	k = base.F64_neg(aq)
	goto b
w:
	ap = Fn11985(m, E, C, 1)
	a = m.M
	k = base.F64_neg(ap)
	goto b
j:
	if 1071644671 < u(P) {
		goto z
	}
	if u(P) < 1012924417 {
		ad = d(1.5707963267948966)
		goto g
	}
	g = base.F64_mul(h, h)
	b = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(h, base.F64_div(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), h), d(1.5707963267948966))
	goto f
k:
	b = base.F64_div(d(0), base.F64_sub(h, h))
	goto f
l:
	X = d(0)
	goto m
g:
	b = ad
	goto f
z:
	if !(-1 < Q) {
		Y = d(1)
		f = base.F64_mul(base.F64_add(h, Y), d(0.5))
		Z = base.F64_sqrt(f)
		aa = base.F64_sub(d(1.5707963267948966), base.F64_add(Z, base.F64_add(base.F64_mul(Z, base.F64_div(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), Y))), d(-6.123233995736766e-17))))
		b = base.F64_add(aa, aa)
		goto f
	}
	ab = d(1)
	c = base.F64_mul(base.F64_sub(ab, h), d(0.5))
	R = base.F64_sqrt(c)
	F = base.F64_reinterpret_i64(base.I64_reinterpret_f64(R) & -4294967296)
	ac = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), ab)), R), base.F64_div(base.F64_sub(c, base.F64_mul(F, F)), base.F64_add(R, F))), F)
	ad = base.F64_add(ac, ac)
	goto g
o:
	if !(u(U) < 2146435072) {
		n = base.F64_sub(b, b)
		goto c
	}
	aS = Fn11984(m, b, x)
	a = m.M
	G = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	H = *D(p.Add(a, u(x)))
	switch aS & 3 {
	default:
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	}
	at = Fn11985(m, H, G, 1)
	a = m.M
	n = at
	goto c
C:
	aw = Fn11982(m, H, G)
	a = m.M
	n = base.F64_neg(aw)
	goto c
B:
	av = Fn11985(m, H, G, 1)
	a = m.M
	n = base.F64_neg(av)
	goto c
A:
	au = Fn11982(m, H, G)
	a = m.M
	n = au
	goto c
p:
	if !(u(V) < 2146435072) {
		o = base.F64_sub(e, e)
		goto d
	}
	aU = Fn11984(m, e, y)
	a = m.M
	K = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	L = *D(p.Add(a, u(y)))
	switch aU & 3 {
	default:
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	}
	ay = Fn11985(m, L, K, 1)
	a = m.M
	o = ay
	goto d
F:
	aB = Fn11982(m, L, K)
	a = m.M
	o = base.F64_neg(aB)
	goto d
E:
	aA = Fn11985(m, L, K, 1)
	a = m.M
	o = base.F64_neg(aA)
	goto d
D:
	az = Fn11982(m, L, K)
	a = m.M
	o = az
	goto d
q:
	if !(u(W) < 2146435072) {
		q = base.F64_sub(r, r)
		goto e
	}
	aW = Fn11984(m, r, z)
	a = m.M
	N = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	O = *D(p.Add(a, u(z)))
	switch aW & 3 {
	default:
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	}
	aD = Fn11985(m, O, N, 1)
	a = m.M
	q = aD
	goto e
I:
	aG = Fn11982(m, O, N)
	a = m.M
	q = base.F64_neg(aG)
	goto e
H:
	aF = Fn11985(m, O, N, 1)
	a = m.M
	q = base.F64_neg(aF)
	goto e
G:
	aE = Fn11982(m, O, N)
	a = m.M
	q = aE
	goto e
}
func Fn42526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, g, b, h, k, l, n, o, q, r, s i
	var t j
	var w, e d
	f = m.G0
	c = Fn9012(m, 320)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10940552
	l = base.AtomicLoad32_8u(m, i(0), i(18375184))
	if l&1 != 0 {
		goto b
	}
	n = Fn8947(m, 18375184)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	w = Fn41901(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18375176, 8))) = w
	Fn8949(m, 18375184)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 316, 4))) = 2
	*I(p.Add(a, v(u(b))+312)) = 14842864
	*J(p.Add(a, v(u(b))+32)) = 0
	e = *D(p.Add(a, base.MemoryEA(m, 0, 18375176, 8)))
	*D(p.Add(a, v(u(b))+80)) = base.F64_mul(e, d(18))
	*D(p.Add(a, v(u(b))+72)) = base.F64_mul(e, d(20))
	Fn42527(m, b+8, b+296)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = 10940072
	return b
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, c, 320)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn42538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, g, b, h, k, l, n, o, q, r, s i
	var t j
	var w, e d
	f = m.G0
	c = Fn9012(m, 320)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10941096
	l = base.AtomicLoad32_8u(m, i(0), i(18375248))
	if l&1 != 0 {
		goto b
	}
	n = Fn8947(m, 18375248)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	w = Fn41901(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18375240, 8))) = w
	Fn8949(m, 18375248)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 316, 4))) = 2
	*I(p.Add(a, v(u(b))+312)) = 14842912
	*J(p.Add(a, v(u(b))+32)) = 0
	e = *D(p.Add(a, base.MemoryEA(m, 0, 18375240, 8)))
	*D(p.Add(a, v(u(b))+80)) = base.F64_mul(e, d(-10))
	*D(p.Add(a, v(u(b))+72)) = base.F64_mul(e, d(-165))
	Fn42527(m, b+8, b+296)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = 10940720
	return b
c:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, c, 320)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn43029(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, k, l, n, o, q, r, s, t, c, d, w, e, x i
	var y, z, A i
	var C, D, E j
	Fn43030(m, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	k = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if n == 5 {
		goto c
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if t != 6 {
		goto d
	}
c:
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, v(u(l1))+16)) = C | 70368744177664
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if l2 == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	d = c + -9
	Fn43031(m, l0, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = base.I32_wrap_i64(j(v(D)>>9))&1073741823 + 9
	Fn35209(m, l2)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4))) = e
	*I(p.Add(a, u(l2))) = d
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))) = b(x)
	*I(p.Add(a, v(u(l2))+4)) = e
	*I(p.Add(a, v(u(l2))+8)) = 15060140
	y = *I(p.Add(a, v(u(l1))+16))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c+-5)), 0, 1))) = b(A)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 4))) = i(u(y)>>4) & 31
	E = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l1))+16)) = E | 8
b:
	return base.B2i32(c == 0)
a:
	return 0
}
func Fn43033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, k, l, n, o, q, r, s, t, c, d, w, e, x i
	var y, z, A i
	var C, D, E j
	Fn43030(m, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	k = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if n == 5 {
		goto c
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if t != 6 {
		goto d
	}
c:
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, v(u(l1))+16)) = C | 70368744177664
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if l2 == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	d = c + -9
	Fn43031(m, l0, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = base.I32_wrap_i64(j(v(D)>>9))&1073741823 + 9
	Fn35209(m, l2)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4))) = e
	*I(p.Add(a, u(l2))) = d
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))) = b(x)
	*I(p.Add(a, v(u(l2))+4)) = e
	*I(p.Add(a, v(u(l2))+8)) = 15060140
	y = *I(p.Add(a, v(u(l1))+16))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c+-5)), 0, 1))) = b(A)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 4))) = i(u(y)>>4) & 31
	E = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l1))+16)) = E | 8
b:
	return base.B2i32(c == 0)
a:
	return 0
}
func Fn43034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, k, l, n, o, q, r, s, t, c, d, w, e, x i
	var y, z, A i
	var C, D, E j
	Fn43030(m, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	k = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if n == 5 {
		goto c
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if t != 6 {
		goto d
	}
c:
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, v(u(l1))+16)) = C | 70368744177664
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if l2 == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	d = c + -9
	Fn43031(m, l0, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = base.I32_wrap_i64(j(v(D)>>9))&1073741823 + 9
	Fn35209(m, l2)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4))) = e
	*I(p.Add(a, u(l2))) = d
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))) = b(x)
	*I(p.Add(a, v(u(l2))+4)) = e
	*I(p.Add(a, v(u(l2))+8)) = 15060140
	y = *I(p.Add(a, v(u(l1))+16))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c+-5)), 0, 1))) = b(A)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 4))) = i(u(y)>>4) & 31
	E = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l1))+16)) = E | 8
b:
	return base.B2i32(c == 0)
a:
	return 0
}
func Fn43609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, e, w, x, f, y, z, A, C, g, D, E, F, h, G i
	var k, H, l, K, n, o, d i
	var q, r, s j
	_ = E
	t = m.G0
	c = t - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	*J(p.Add(a, u(c))) = 0
	e = Fn43966(m, l0, c+12, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if e != 0 {
		d = e
		goto a
	}
	q = *J(p.Add(a, u(c)))
	if q == 0 {
		d = e
		goto a
	}
	x = *I(p.Add(a, v(u(c))+12))
	r = q
	f = x
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	A = m.T0[z].(func(*base.Module, i, i, j) i)(m, l1, f, r)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if A == 0 {
		goto e
	}
	g = 1
	if l2 == 0 {
		d = g
		goto a
	}
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(D)
	d = g
a:
	m.G0 = c + 16
	return d
b:
	return 0
c:
	d = o
	goto a
e:
	E = Fn52071(m, l0+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(c))+12)) = h
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	H = *I(p.Add(a, v(u(l0))+56))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	K = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+24)) = K
	s = base.I64_extend_i32_u(k - l)
	*J(p.Add(a, u(c))) = s
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	o = base.B2i32(n != 0)
	if n != 0 {
		d = o
		goto a
	}
	if k != l {
		r = s
		f = h
		goto d
	}
	goto c
	goto c
}
func Fn43632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, d, k, e, l, n, o, f, q, r, s, t, g, w, x i
	var y, z, A, C, D, E, c, F i
	var G, H j
	_, _ = n, F
	h = m.G0
	b = h - 512
	m.G0 = b
	if l2 == 0 {
		goto c
	}
	d = l0 + 844
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if k&15 != 0 {
		goto e
	}
	e = 0
	l = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if l == e {
		goto c
	}
e:
	n = Fn9547(m, d, 0)
	a = m.M
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1104, 4)))
	if o != 0 {
		goto f
	}
	c = -2
a:
	if l2 == 0 {
		goto g
	}
	F = Fn9550(m, l0+844)
	a = m.M
g:
	m.G0 = b + 512
	return c
f:
	f = l0 + 1080
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 512, 8)))
	Fn52072(m, f, G)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	H = *J(p.Add(a, v(u(l1))+512))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 520, 8))) = H
	r = Fn52073(m, f, b, 512)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if 1 < u(r) {
		goto h
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1224, 4)))
	if t != 0 {
		goto i
	}
	g = -1
j:
	c = g
	goto a
b:
	return 0
h:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if w == 0 {
		goto d
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3240, 1))))
	y = Fn43604(m, l1, b, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 0 {
		goto d
	}
	c = -1
	goto a
i:
	g = -2
	goto j
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1128, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	D = *I(p.Add(a, v(u(l0))+1080))
	E = *I(p.Add(a, v(u(l0))+1108))
	*J(p.Add(a, v(u(l1))+512)) = base.I64_extend_i32_s(C + D - E)
	c = 0
	goto a
}
func Fn43727(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, q, f, r, s, c, g, h, t, k, w, x, d, l, n, y i
	var o, z i
	var A, C j
	_, _ = s, x
	if l2 == 0 {
		goto a
	}
	e = l0 + 4
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if q&15 != 0 {
		goto b
	}
	f = 0
	r = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if r == f {
		goto c
	}
b:
	s = Fn9547(m, e, 0)
	a = m.M
c:
	c = 0
d:
	g = l1 + c
	if c == 511 {
		goto e
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+36+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(h)
	if h != 0 {
		c = c + 1
		goto d
	}
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 744, 4)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 528, 8))) = A
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 544, 4))) = w
	x = Fn9550(m, e)
	a = m.M
g:
	return 0
a:
	d = 0
h:
	l = l1 + d
	if d == 511 {
		goto i
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+36+d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(n)
	if n != 0 {
		d = d + 1
		goto h
	}
j:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 744, 4)))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 528, 8))) = C
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 544, 4))) = z
	goto g
e:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(t)
	goto f
i:
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(y)
	goto j
}
func Fn44207(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, e, w, x, y, z, c, A, C, f, D, E, F, g, l, G i
	var k, K, L, n, o, N, O, P, Q, q, r, s i
	var d, R, S j
	t = m.G0
	e = t - 16
	m.G0 = e
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 84, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		return 0
	}
	c = e + 11
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A+-12)), 0, 4)))
	f = l0 + C
	d = j(*U(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4))))
	if 250 < v(d) {
		if 65535 < v(d) {
			if 16777215 < v(d) {
				*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 8))) = d
				F = 254
				*B(p.Add(a, u(c))) = b(F)
				g = 9
			} else {
				*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(d)
				E = 253
				*B(p.Add(a, u(c))) = b(E)
				R = j(v(d) >> 16)
				*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(R)
				S = j(v(d) >> 8)
				*B(p.Add(a, v(u(c))+2)) = b(S)
				g = 4
			}
		} else {
			*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))) = h(d)
			D = 252
			*B(p.Add(a, u(c))) = b(D)
			g = 3
		}
	} else {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(d)
		g = 1
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 164, 4)))
	if l != 0 {
		G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
		k = G + 11
	} else {
		k = 10
	}
	K = *I(p.Add(a, v(u(f))+156))
	if K == 2147483647 {
		o = k
	} else {
		L = *I(p.Add(a, v(u(f))+160))
		if L == 2147483647 {
			n = 2
		} else {
			n = 4
		}
		o = k + n + 1
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	O = *I(p.Add(a, v(u(l0))+144))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4)))
	Q = *I(p.Add(a, v(u(l0))+268))
	m.G0 = e + 16
	q = 7
	r = 3
	if y == 31 {
		s = i(u(N+q) >> (uint(r) % 32))
	} else {
		s = 0
	}
	return P + (c + g - (e + 11) + o + i(u(O+q)>>(uint(r)%32))) + s - Q
}
func Fn44755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, j, k, c, l, n, o, e, f, d, x, y, q, z, A, r i
	var C, s, D, t, w i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	j = l1 + 4
	e = j
	f = j
a:
	d = Fn9012(m, 24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	q = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 2))) = h(q)
	*I(p.Add(a, v(u(d))+8)) = e
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, v(u(d))+16)) = z
	A = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if r == q {
		goto e
	}
	*I(p.Add(a, u(l1))) = r
e:
	C = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, C, d)
	a = m.M
	s = 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = D + s
	t = d
	w = s
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(w)
	*I(p.Add(a, u(l0))) = t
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
		t = c
		w = 0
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
func Fn44859(m *base.Module, l0 int32) int32 {
	var D u
	a := m.M
	var E, F, G, l, g, n, h, H, J, o, c, q, d, r, s, t i
	var w, x, y, z, K, f, e, L, A, j, C, k, N, O, P, Q i
	_, _ = F, O
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = Fn9559(m, E+4, 0)
	a = m.M
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	l = *I(p.Add(a, v(u(l0))+8))
	if l < 0 {
		goto b
	}
	g = l
c:
	if g < 1 {
		goto d
	}
	n = g
	h = 0
e:
	H = *I(p.Add(a, v(u(l0))+12))
	J = *I(p.Add(a, v(u(l0))+8))
	if J < 0 {
		goto f
	}
	o = l0 + 12
g:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o+h)), 0, 4)))
	if c == 0 {
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if q == 0 {
		goto i
	}
	d = q
j:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	s = 0
	*I(p.Add(a, v(u(d))+16)) = s
	t = *I(p.Add(a, u(d)))
	if r == s {
		goto k
	}
	Fn9058(m, r)
	a = m.M
k:
	Fn9058(m, d)
	a = m.M
	if t != 0 {
		d = t
		goto j
	}
i:
	w = *I(p.Add(a, u(c)))
	x = 0
	*I(p.Add(a, u(c))) = x
	if w == x {
		goto l
	}
	Fn9058(m, w)
	a = m.M
l:
	Fn9018(m, c, 28)
	a = m.M
h:
	y = n + -1
	if y != 0 {
		n = y
		h = h + 4
		goto e
	}
d:
	z = *I(p.Add(a, u(l0)))
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(K)
	f = z + 4
m:
	D++
	if D&16383 == 0 {
		base.SpinRelax()
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	A = 0
	j = e & 2147483647
	if j == 1 {
		goto n
	}
	C = e + -1
o:
	if j == 2147483647 {
		goto p
	}
	k = C
q:
	N = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(e), base.Ui32(k)))
	if e != N {
		goto m
	}
	if k != 0 {
		goto a
	}
	if L != 0 {
		goto r
	}
	if -1 < e {
		goto a
	}
r:
	O = Fn9368(m, f, j)
	a = m.M
a:
	P = *I(p.Add(a, v(u(l0))+8))
	if -1 < P {
		goto s
	}
	Q = *I(p.Add(a, v(u(l0))+12))
	Fn9058(m, Q)
	a = m.M
s:
	return l0
b:
	g = G
	goto c
f:
	o = H
	goto g
n:
	C = A
	goto o
p:
	k = A
	goto q
}
func Fn44950(m *base.Module, l0 int32, l1 int32) int32 {
	var h u
	a := m.M
	var r, s, G, H, e, J, t, f, c, K, w, j, x, k, L, N i
	var y, O, P, l, z, Q, R, S, T, A, V, W, C, D, n, X i
	var g, d, Y, E, o, F, q, Z, aa, ab, ac i
	_, _, _, _ = N, O, aa, ac
	r = l0 + 20
	s = Fn44951(m, r, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if s != 0 {
		H = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
		return H
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e != 0 {
		goto e
	}
	l = 0
b:
	z = Fn44951(m, r, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if z == 0 {
		goto f
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 36, 4)))
	D = R
g:
	n = *I(p.Add(a, u(l0)))
	if l|base.B2i32(n == 0) != 0 {
		goto h
	}
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(X)
	g = n + 4
i:
	h++
	if h&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	E = 0
	o = d & 2147483647
	if o == 1 {
		goto j
	}
	F = d + -1
k:
	if o == 2147483647 {
		goto l
	}
	q = F
m:
	Z = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(d), base.Ui32(q)))
	if d != Z {
		goto i
	}
	if q != 0 {
		goto c
	}
	if Y != 0 {
		goto n
	}
	if -1 < d {
		goto c
	}
n:
	aa = Fn9368(m, g, o)
	a = m.M
c:
	ab = *I(p.Add(a, u(l0)))
	ac = Fn9559(m, ab+4, 0)
	a = m.M
h:
	return D
a:
	return 0
e:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if J != 0 {
		l = 1
		goto b
	}
	t = 0
	*B(p.Add(a, u(e))) = b(t)
	f = e + 4
o:
	h++
	if h&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	w = 0
	j = c & 2147483647
	if j == 1 {
		goto p
	}
	x = c + -1
q:
	if j == 2147483647 {
		goto r
	}
	k = x
s:
	L = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(c), base.Ui32(k)))
	if c != L {
		goto o
	}
	if k != 0 {
		goto d
	}
	if K != 0 {
		goto t
	}
	if -1 < c {
		goto d
	}
t:
	N = Fn9368(m, f, j)
	a = m.M
d:
	y = *I(p.Add(a, u(l0)))
	O = Fn9563(m, y+4, 0)
	a = m.M
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(P)
	l = t
	goto b
p:
	x = w
	goto q
r:
	k = w
	goto s
f:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	T = *I(p.Add(a, v(u(l0))+4))
	A = (S-T)>>2 + 1
	V = Fn44952(m, l0, A, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto u
	}
	C = A
v:
	D = C
	goto g
u:
	C = -1
	goto v
j:
	F = E
	goto k
l:
	q = E
	goto m
}
func Fn45016(m *base.Module, l0 int32) int32 {
	b := m.M
	var g, a, h, d, j, k, c, l, n, o, q, r, e, s, t, w i
	var x, y, f i
	g = m.G0
	a = g - 32
	m.G0 = a
	Fn45002(m, a+24, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4)))
	if d&-3 == 0 {
		goto e
	}
	Fn44998(m, d, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	f = 1
c:
	m.G0 = a + 32
	return f
a:
	return 0
e:
	Fn45006(m, a+16, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = *I(p.Add(b, v(u(a))+16))
	if c&-3 == 0 {
		goto f
	}
	Fn44998(m, c, 0)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
f:
	if d != 2 {
		goto d
	}
	if c != 0 {
		goto d
	}
	n = *I(p.Add(b, v(u(a))+20))
	o = Fn45012(m, a, n)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		f = 1
		goto c
	}
d:
	Fn45007(m, a+8, a)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *I(p.Add(b, v(u(a))+8))
	if e&-3 == 0 {
		goto g
	}
	Fn44998(m, e, 0)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	if e != 0 {
		goto h
	}
	t = Fn45015(m, a)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
h:
	if c != 0 {
		goto i
	}
	x = Fn45014(m, a)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
i:
	f = 0
	goto c
}
func Fn45110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, h, j, c, k, l, n, e, f, d, w, x, o, y, z, q i
	var A, r, C, s, t i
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
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = o
	*I(p.Add(a, v(u(d))+8)) = e
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, v(u(d))+16)) = y
	z = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if q == o {
		goto e
	}
	*I(p.Add(a, u(l1))) = q
e:
	A = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, A, d)
	a = m.M
	r = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = C + r
	s = d
	t = r
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(t)
	*I(p.Add(a, u(l0))) = s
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
		s = c
		t = 0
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
func Fn45872(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, c, d, e, f, g, b, h, j, k, l, n, o, q, r, s i
	var t, w, z, x i
	y = m.G0
	c = y - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = 11014576
	*I(p.Add(a, v(u(l0))+128)) = 11014108
	*I(p.Add(a, u(l0))) = 11019892
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if d == 0 {
	} else {
		Fn9058(m, d)
		a = m.M
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = e
	*J(p.Add(a, v(u(l0))+152)) = 0
	*I(p.Add(a, v(u(l0))+132)) = 11014160
	f = *I(p.Add(a, v(u(l0))+140))
	if f == e {
	} else {
		Fn9058(m, f)
		a = m.M
	}
	g = 0
	*I(p.Add(a, v(u(l0))+144)) = g
	*J(p.Add(a, v(u(l0))+136)) = 0
	b = l0 + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = 11013000
	*I(p.Add(a, u(b))) = 11020052
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	if h == g {
	} else {
		Fn9058(m, h)
		a = m.M
	}
	j = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = j
	*J(p.Add(a, v(u(b))+84)) = 0
	*I(p.Add(a, v(u(b))+64)) = 11013000
	k = *I(p.Add(a, v(u(b))+72))
	if k == j {
	} else {
		Fn9058(m, k)
		a = m.M
	}
	l = 0
	*I(p.Add(a, v(u(b))+76)) = l
	*J(p.Add(a, v(u(b))+68)) = 0
	*I(p.Add(a, v(u(b))+32)) = 11012844
	*I(p.Add(a, v(u(b))+16)) = 11020172
	n = *I(p.Add(a, v(u(b))+48))
	if n == l {
	} else {
		Fn9019(m, n)
		a = m.M
		o = 0
		*I(p.Add(a, v(u(b))+60)) = o
		*I(p.Add(a, v(u(b))+48)) = o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0 + 20
	q = c + 12
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
	} else {
		Fn45900(m, r, s)
		a = m.M
		t = *I(p.Add(a, u(q)))
		w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
		z = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
		Fn9018(m, w, z-w)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+4)) = 11013000
	x = *I(p.Add(a, v(u(l0))+12))
	if x == 0 {
	} else {
		Fn9058(m, x)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+16)) = 0
	*J(p.Add(a, v(u(l0))+8)) = 0
	m.G0 = c + 16
	return l0
}
func Fn45921(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, g, h, k, l, n, o, q, r, s, d, t, e, w i
	var x, y, z, A j
	_ = q
	b = m.G0
	c = l0 + 8
	base.MemoryFill(m, c, i(0), i(48))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 4294967295
	f = Fn45922(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = 5
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), u(k))
	l = Fn44732(m, l0+24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	x = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), v(x))
	q = Fn44732(m, l0+40)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	A = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, w, i(0), 8))), v(A))
	return l0
a:
	return 0
b:
	t = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11019948
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e == 0 {
		goto d
	}
	Fn9058(m, e)
	a = m.M
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
	*J(p.Add(a, v(u(l0))+12)) = 0
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto a
c:
	s = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 11013000
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if d == 0 {
		goto e
	}
	Fn9058(m, d)
	a = m.M
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = 0
	*J(p.Add(a, v(u(l0))+28)) = 0
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	goto b
}
func Fn45955(m *base.Module, l0 int32) int32 {
	var h u
	a := m.M
	var A, C, D, E, F, G, q, H, J, r, f, c, K, s, j, t i
	var l, L, N, w, O, P, Q, R, S, T, x, g, e, V, y, n i
	var z, o, W, X, Y, Z, aa i
	_, _, _, _, _ = D, N, S, X, aa
	A = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 17818740, 4)))
	D = Fn9559(m, C+4, A)
	a = m.M
	E = m.G1
c:
	F = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	q = Fn44977(m, F, G, l0+8, d(1), 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	if q == 0 {
		goto e
	}
	J = 0
	r = *I(p.Add(a, k[29]))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(J)
	f = r + 4
f:
	h++
	if h&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	s = 0
	j = c & 2147483647
	if j == 1 {
		goto g
	}
	t = c + -1
h:
	if j == 2147483647 {
		goto i
	}
	l = t
j:
	L = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(c), base.Ui32(l)))
	if c != L {
		goto f
	}
	if l != 0 {
		goto a
	}
	if K != 0 {
		goto k
	}
	if -1 < c {
		goto a
	}
k:
	N = Fn9368(m, f, j)
	a = m.M
a:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 14169, 1))))
	if O != 0 {
		goto l
	}
	P = *I(p.Add(a, v(u(w))+32))
	if P == 0 {
		goto m
	}
l:
	Q = 0
	R = *I(p.Add(a, k[29]))
	S = Fn9559(m, R+4, Q)
	a = m.M
e:
	T = 0
	x = *I(p.Add(a, k[29]))
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(T)
	g = x + 4
n:
	h++
	if h&16383 == 0 {
		base.SpinRelax()
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	y = 0
	n = e & 2147483647
	if n == 1 {
		goto o
	}
	z = e + -1
p:
	if n == 2147483647 {
		goto q
	}
	o = z
r:
	W = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(e), base.Ui32(o)))
	if e != W {
		goto n
	}
	if o != 0 {
		goto b
	}
	if V != 0 {
		goto s
	}
	if -1 < e {
		goto b
	}
s:
	X = Fn9368(m, g, n)
	a = m.M
b:
	return q
m:
	Y = 0
	Z = *I(p.Add(a, k[29]))
	aa = Fn9559(m, Z+4, Y)
	a = m.M
	goto c
d:
	return 0
g:
	t = s
	goto h
i:
	l = s
	goto j
o:
	z = y
	goto p
q:
	o = y
	goto r
}
func Fn46362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, P, Q, q, R, T, r, U, V, s, t, b, W, X, Y, w i
	var Z, aa, c, ab, ac, ad, x, d, e, f, y, z, A, C, D, g i
	var ae, af, E, ag, ah, h, ai, aj, ak, F, al, G, j, k, l, H i
	var J, K, L, N, n, o i
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 376, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+-48)), 0, 4)))
	q = l3 + Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 20, 4)))
	r = m.T0[T].(func(*base.Module, i) i)(m, q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if s < 0 {
		goto e
	}
	t = s
f:
	if O != 0 {
		goto g
	}
	b = 11021392
h:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if u(t) <= u(W+l1) {
		o = 0
		goto b
	}
	X = *I(p.Add(a, u(l3)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+-48)), 0, 4)))
	w = l3 + Y
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 20, 4)))
	c = m.T0[aa].(func(*base.Module, i) i)(m, w)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if ad < 0 {
		goto i
	}
	x = c
j:
	d = 0
	if l1 == d {
		g = d
		goto c
	}
	e = x
	f = l0
	y = l1
k:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if z != A {
		goto l
	}
	C = 1
	D = y + -1
	if D != 0 {
		e = e + C
		f = f + C
		y = D
		goto k
	}
	g = d
c:
	if g != 0 {
		o = 0
		goto b
	}
	ae = *I(p.Add(a, u(l3)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+-48)), 0, 4)))
	E = l3 + af
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 20, 4)))
	h = m.T0[ah].(func(*base.Module, i) i)(m, E)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if ak < 0 {
		goto m
	}
	F = h
n:
	al = *I(p.Add(a, u(b)))
	G = *I(p.Add(a, v(u(b))+4))
	j = 0
	if G == j {
		n = j
		goto d
	}
	k = F + l1
	l = al
	H = G
o:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if J != K {
		goto p
	}
	L = 1
	N = H + -1
	if N != 0 {
		k = k + L
		l = l + L
		H = N
		goto o
	}
	n = j
d:
	o = base.B2i32(n == 0)
b:
	return o
a:
	return 0
e:
	t = V
	goto f
g:
	b = l2 + 376
	goto h
i:
	x = ac
	goto j
l:
	g = z - A
	goto c
m:
	F = aj
	goto n
p:
	n = J - K
	goto d
}
func Fn46713(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, l, n, y, c, z, A, B, d, o, C, D, e, q, E i
	var F, f, g, r, s, G, t, w, h, k, H i
	var J j
	x = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b != 0 {
		goto b
	}
	l = *I(p.Add(a, u(l0)))
	if l != 0 {
		e = 0
		q = l
		goto c
	}
	n = Fn9012(m, 12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = Fn17584(m, n, 65536, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = c
	*I(p.Add(a, u(l0))) = c
	D = *I(p.Add(a, v(u(l0))+8))
	e = D
	q = c
c:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = F
	g = e
	r = q
	s = E - e
e:
	G = *I(p.Add(a, v(u(l0))+12))
	t = G - g
	w = t + l1<<3
	if u(w) < u(f) {
		goto f
	}
	h = w
g:
	k = Fn17634(m, r, g, s, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = k
	*I(p.Add(a, v(u(l0))+16)) = k + h
	*I(p.Add(a, v(u(l0))+12)) = k + t
	return
b:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = B - b
	o = 1
	C = *I(p.Add(a, u(l0)))
	f = i(u(d+o)>>(uint(o)%32)) + d
	g = b
	r = C
	s = d
	goto e
d:
	A = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = x
	Fn9018(m, n, 12)
	a = m.M
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
a:
	return
f:
	h = f
	goto g
}
func Fn46800(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, c, h, k, l, d, n, o, q, r, e, s, t, w, f i
	var x i
	var y j
	g = m.G0
	b = g - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	*I(p.Add(a, v(u(b))+24)) = 11024340
	*I(p.Add(a, v(u(b))+20)) = 19221
	*I(p.Add(a, v(u(b))+12)) = l0
	*I(p.Add(a, v(u(b))+16)) = b + 28
	c = Fn46802(m, l0, l2, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(b))+24))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if e == 0 {
		goto c
	}
	s = *I(p.Add(a, v(u(b))+12))
	m.T0[e].(func(*base.Module, i))(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
c:
	if c == 0 {
		goto e
	}
	f = *I(p.Add(a, v(u(b))+28))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = x
e:
	m.G0 = b + 32
	return c
b:
	k = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if d == 0 {
		goto f
	}
	n = *I(p.Add(a, v(u(b))+12))
	m.T0[d].(func(*base.Module, i))(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto g
	}
f:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
a:
	return 0
g:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn46804(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, c, h, k, l, d, n, o, q, r, e, s, t, w, f i
	var x i
	var y j
	g = m.G0
	b = g - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	*I(p.Add(a, v(u(b))+24)) = 11024532
	*I(p.Add(a, v(u(b))+20)) = 19222
	*I(p.Add(a, v(u(b))+12)) = l0
	*I(p.Add(a, v(u(b))+16)) = b + 28
	c = Fn46806(m, l0, l2, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(b))+24))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if e == 0 {
		goto c
	}
	s = *I(p.Add(a, v(u(b))+12))
	m.T0[e].(func(*base.Module, i))(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
c:
	if c == 0 {
		goto e
	}
	f = *I(p.Add(a, v(u(b))+28))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = x
e:
	m.G0 = b + 32
	return c
b:
	k = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if d == 0 {
		goto f
	}
	n = *I(p.Add(a, v(u(b))+12))
	m.T0[d].(func(*base.Module, i))(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto g
	}
f:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
a:
	return 0
g:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn46811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, c, h, k, l, d, n, o, q, r, e, s, t, w, f i
	var x i
	var y j
	g = m.G0
	b = g - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	*I(p.Add(a, v(u(b))+24)) = 11024912
	*I(p.Add(a, v(u(b))+20)) = 19224
	*I(p.Add(a, v(u(b))+12)) = l0
	*I(p.Add(a, v(u(b))+16)) = b + 28
	c = Fn46813(m, l0, l2, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(b))+24))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if e == 0 {
		goto c
	}
	s = *I(p.Add(a, v(u(b))+12))
	m.T0[e].(func(*base.Module, i))(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
c:
	if c == 0 {
		goto e
	}
	f = *I(p.Add(a, v(u(b))+28))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = x
e:
	m.G0 = b + 32
	return c
b:
	k = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if d == 0 {
		goto f
	}
	n = *I(p.Add(a, v(u(b))+12))
	m.T0[d].(func(*base.Module, i))(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto g
	}
f:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
a:
	return 0
g:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn46814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, c, h, k, l, d, n, o, q, r, e, s, t, w, f i
	var x i
	var y j
	g = m.G0
	b = g - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	*I(p.Add(a, v(u(b))+24)) = 11025104
	*I(p.Add(a, v(u(b))+20)) = 19225
	*I(p.Add(a, v(u(b))+12)) = l0
	*I(p.Add(a, v(u(b))+16)) = b + 28
	c = Fn46816(m, l0, l2, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(b))+24))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if e == 0 {
		goto c
	}
	s = *I(p.Add(a, v(u(b))+12))
	m.T0[e].(func(*base.Module, i))(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
c:
	if c == 0 {
		goto e
	}
	f = *I(p.Add(a, v(u(b))+28))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = x
e:
	m.G0 = b + 32
	return c
b:
	k = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if d == 0 {
		goto f
	}
	n = *I(p.Add(a, v(u(b))+12))
	m.T0[d].(func(*base.Module, i))(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto g
	}
f:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
a:
	return 0
g:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn46820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, c, h, k, l, d, n, o, q, r, e, s, t, w, f i
	var x i
	var y j
	g = m.G0
	b = g - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	*I(p.Add(a, v(u(b))+24)) = 11025492
	*I(p.Add(a, v(u(b))+20)) = 19227
	*I(p.Add(a, v(u(b))+12)) = l0
	*I(p.Add(a, v(u(b))+16)) = b + 28
	c = Fn46822(m, l0, l2, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(b))+24))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if e == 0 {
		goto c
	}
	s = *I(p.Add(a, v(u(b))+12))
	m.T0[e].(func(*base.Module, i))(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
c:
	if c == 0 {
		goto e
	}
	f = *I(p.Add(a, v(u(b))+28))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = x
e:
	m.G0 = b + 32
	return c
b:
	k = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if d == 0 {
		goto f
	}
	n = *I(p.Add(a, v(u(b))+12))
	m.T0[d].(func(*base.Module, i))(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto g
	}
f:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
a:
	return 0
g:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn46831(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, c, k, l, n, d, o, q, r, s, e, t, w, x i
	var f, y i
	var z j
	g = m.G0
	b = g - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	*I(p.Add(a, v(u(b))+24)) = 11026168
	*I(p.Add(a, v(u(b))+20)) = 19230
	*I(p.Add(a, v(u(b))+12)) = b + 28
	c = Fn46833(m, h, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(b))+24))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if e == 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(b))+12))
	m.T0[e].(func(*base.Module, i))(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
c:
	if c == 0 {
		goto e
	}
	f = *I(p.Add(a, v(u(b))+28))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = y
e:
	m.G0 = b + 32
	return c
b:
	l = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if d == 0 {
		goto f
	}
	o = *I(p.Add(a, v(u(b))+12))
	m.T0[d].(func(*base.Module, i))(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
f:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
a:
	return 0
g:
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
d:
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
}
func Fn47516(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, ap, E, aq, aW, c, ar, as, at, S, T, aX, U, au, av, aY i
	var aZ, aw, ax, V, ay, y, az, a0, W, X, aA, f, z, A, aB, aC i
	var a1, C, Y, a2, F, a3, aD, Z, a4, aE, aa, q, h, aF, d, r i
	var a5, aG, s, ab, G, a6, aH, aI, a7, ac, e, k, a8, ad, a9, ba i
	var H, bb, bc, ae, bd, aJ, be, aK, af, K, bf, aL, ag, n, bg, aM i
	var t, ah, L, bh, bi, aN, ai, N, bj, aO, aP, bk, aj, g, D, bl i
	var l, bm, bn, O, bo, bp, bq, br, aQ, ak, P, bs, aR, al, aS, bt i
	var aT, bu, bv, aU, am, o, bw, aV, w, an, Q, bx, by, bz, bA, bB i
	var R, ao, bC j
	_, _ = aW, bA
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if x == 0 {
		goto b
	}
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	ap = l0 + 4
	E = x
	aq = ap
l:
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 8)))
	aW = base.B2i32(v(ao) < v(R))
	if v(ao) < v(R) {
		goto m
	}
	c = E
n:
	if v(ao) < v(R) {
		goto o
	}
	ar = 0
p:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(E+ar)), 0, 4)))
	if as != 0 {
		E = as
		aq = c
		goto l
	}
	if c == ap {
		goto b
	}
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(R) < v(bC) {
		goto b
	}
	at = *I(p.Add(a, v(u(c))+4))
	if at != 0 {
		goto q
	}
	S = c
r:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if S != aX {
		S = T
		goto r
	}
	av = T
s:
	aY = *I(p.Add(a, u(l0)))
	if aY != c {
		goto t
	}
	*I(p.Add(a, u(l0))) = av
t:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aZ + -1
	aw = *I(p.Add(a, u(c)))
	if aw == 0 {
		y = c
		goto u
	}
	ax = *I(p.Add(a, v(u(c))+4))
	if ax == 0 {
		W = c
		X = aw
		goto d
	}
	V = ax
v:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if ay != 0 {
		V = ay
		goto v
	}
	y = V
u:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if az != 0 {
		W = y
		X = az
		goto d
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	f = y
	z = 0
	A = a0
	aB = 1
w:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if f != aC {
		goto x
	}
	*I(p.Add(a, u(A))) = z
	if f != x {
		goto y
	}
	C = z
	Y = 0
e:
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))))
	if f == c {
		aa = C
		goto z
	}
	F = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(f))+8)) = F
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if c != a3 {
		goto A
	}
	*I(p.Add(a, u(F))) = f
B:
	aD = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 8, 4))) = f
	*I(p.Add(a, u(f))) = aD
	Z = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(f))+4)) = Z
	if Z == 0 {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4))) = f
C:
	a4 = i(*B(p.Add(a, v(u(c))+12)))
	*B(p.Add(a, v(u(f))+12)) = b(a4)
	if C == c {
		goto D
	}
	aE = C
E:
	aa = aE
z:
	if aa == 0 {
		goto c
	}
	if a2&1 == 0 {
		goto c
	}
	if aB == 0 {
		goto F
	}
	q = aa
	h = Y
G:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	d = *I(p.Add(a, v(u(h))+8))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == r {
		goto H
	}
	if aF&1 != 0 {
		ac = q
		e = h
		goto I
	}
	a5 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a5)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aG)
	s = *I(p.Add(a, v(u(d))+4))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, v(u(d))+4)) = ab
	if ab == aG {
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
J:
	G = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = G
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if d != a6 {
		goto K
	}
	*I(p.Add(a, u(G))) = s
L:
	*I(p.Add(a, u(s))) = d
	*I(p.Add(a, v(u(d))+8)) = s
	aH = *I(p.Add(a, u(h)))
	if q == aH {
		goto M
	}
	aI = q
N:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	ac = aI
	e = a7
I:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if k == 0 {
		goto O
	}
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	if a8 != 1 {
		goto P
	}
O:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if ad == 0 {
		goto Q
	}
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 12, 1))))
	if a9 != 1 {
		aJ = ad
		goto f
	}
Q:
	ba = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(ba)
	H = *I(p.Add(a, v(u(e))+8))
	if H == ac {
		goto R
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bb != 0 {
		aR = ac
		al = H
		goto g
	}
R:
	bc = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))) = b(bc)
a:
	by = *I(p.Add(a, v(u(c))+16))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 8, 4)))
	bA = m.T0[bz].(func(*base.Module, i) i)(m, c+16)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto S
	}
	Fn9058(m, c)
	a = m.M
b:
	return
m:
	c = aq
	goto n
o:
	ar = 4
	goto p
q:
	U = at
T:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if au != 0 {
		U = au
		goto T
	}
	av = U
	goto s
d:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = aA
	f = W
	z = X
	A = aA
	aB = 0
	goto w
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = z
	C = x
	Y = aC
	goto e
y:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	C = x
	Y = a1
	goto e
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = f
	goto B
D:
	aE = f
	goto E
h:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 4)))
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(am)), 12, 1))) = b(bw)
	aV = 1
	*B(p.Add(a, v(u(o))+12)) = b(aV)
	w = *I(p.Add(a, u(o)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	*I(p.Add(a, u(o))) = an
	*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 12, 1))) = b(aV)
	if an == 0 {
		goto U
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 4))) = o
U:
	Q = *I(p.Add(a, v(u(o))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4))) = Q
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if o != bx {
		goto V
	}
	*I(p.Add(a, u(Q))) = w
W:
	*I(p.Add(a, v(u(o))+8)) = w
	*I(p.Add(a, v(u(w))+4)) = o
	goto a
i:
	aU = D
	am = g
	goto h
c:
	goto a
F:
	bv = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))) = b(bv)
	goto c
g:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	if al == bt {
		goto X
	}
	aT = 0
Y:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(aS+aT)), 0, 4)))
	q = aR
	h = bu
	goto G
H:
	if aF&1 != 0 {
		aj = q
		g = h
		goto Z
	}
	bi = 1
	*B(p.Add(a, v(u(h))+12)) = b(bi)
	aN = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aN)
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	*I(p.Add(a, u(d))) = ai
	if ai == aN {
		goto aa
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4))) = d
aa:
	N = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = N
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if d != bj {
		goto ab
	}
	*I(p.Add(a, u(N))) = r
ac:
	*I(p.Add(a, v(u(r))+4)) = d
	*I(p.Add(a, v(u(d))+8)) = r
	aO = *I(p.Add(a, v(u(h))+4))
	if q == aO {
		goto ad
	}
	aP = q
ae:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	aj = aP
	g = bk
Z:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if D == 0 {
		goto af
	}
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if bl != 1 {
		goto i
	}
af:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if l == 0 {
		goto ag
	}
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	if bm != 1 {
		goto ah
	}
ag:
	bn = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))) = b(bn)
	O = *I(p.Add(a, v(u(g))+8))
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 1))))
	if bo != 1 {
		goto ai
	}
	if O != aj {
		aR = aj
		al = O
		goto g
	}
ai:
	bp = 1
	*B(p.Add(a, v(u(O))+12)) = b(bp)
	goto a
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = s
	goto L
M:
	aI = h
	goto N
j:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 1))) = b(bg)
	aM = 1
	*B(p.Add(a, v(u(n))+12)) = b(aM)
	t = *I(p.Add(a, v(u(n))+4))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, v(u(n))+4)) = ah
	*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 12, 1))) = b(aM)
	if ah == 0 {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4))) = n
aj:
	L = *I(p.Add(a, v(u(n))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4))) = L
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if n != bh {
		goto ak
	}
	*I(p.Add(a, u(L))) = t
al:
	*I(p.Add(a, v(u(n))+8)) = t
	*I(p.Add(a, u(t))) = n
	goto a
k:
	be = 1
	*B(p.Add(a, v(u(k))+12)) = b(be)
	aK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(aK)
	af = *I(p.Add(a, v(u(k))+4))
	*I(p.Add(a, u(e))) = af
	if af == aK {
		goto am
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4))) = e
am:
	K = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(k))+8)) = K
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if e != bf {
		goto an
	}
	*I(p.Add(a, u(K))) = k
ao:
	*I(p.Add(a, v(u(e))+8)) = k
	*I(p.Add(a, v(u(k))+4)) = e
	aL = e
	ag = k
	goto j
f:
	aL = aJ
	ag = e
	goto j
P:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if ae == 0 {
		goto k
	}
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 1))))
	if bd == 1 {
		goto k
	}
	aJ = ae
	goto f
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = k
	goto ao
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = t
	goto al
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = r
	goto ac
ad:
	aP = h
	goto ae
ah:
	if D == 0 {
		goto ap
	}
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if bq != 1 {
		goto i
	}
ap:
	br = 1
	*B(p.Add(a, v(u(l))+12)) = b(br)
	aQ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))) = b(aQ)
	ak = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(g))+4)) = ak
	if ak == aQ {
		goto aq
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4))) = g
aq:
	P = *I(p.Add(a, v(u(g))+8))
	*I(p.Add(a, v(u(l))+8)) = P
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if g != bs {
		goto ar
	}
	*I(p.Add(a, u(P))) = l
as:
	*I(p.Add(a, v(u(g))+8)) = l
	*I(p.Add(a, u(l))) = g
	aU = g
	am = l
	goto h
ar:
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = l
	goto as
X:
	aT = 4
	goto Y
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = w
	goto W
S:
	return
}
func Fn47517(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, am, C, an, ao, aV, c, ap, aq, ar, aW, aX, as, O, P, aY i
	var Q, at, au, aZ, a0, R, av, aw, S, ax, w, ay, a1, T, U, az i
	var f, x, y, aA, aB, a2, z, V, a3, D, a4, aC, W, a5, aD, X i
	var o, h, aE, d, q, a6, aF, r, Y, E, a7, aG, aH, a8, Z, e i
	var j, a9, aa, ba, bb, F, bc, bd, ab, be, aI, bf, aJ, ac, G, bg i
	var aK, ad, l, bh, aL, s, ae, H, bi, bj, aM, af, J, bk, aN, aO i
	var bl, ag, g, A, bm, k, bn, bo, K, bp, bq, br, bs, aP, ah, L i
	var bt, aQ, ai, aR, bu, aS, bv, bw, aT, aj, n, bx, aU, t, ak, N i
	var by, bz, bA, bB, bC i
	_ = bB
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if al == 0 {
		goto b
	}
	am = l0 + 4
	C = al
	an = am
m:
	ao = Fn47136(m, C+16, l1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	if ao != 0 {
		goto n
	}
	c = C
o:
	if ao != 0 {
		goto p
	}
	ap = 0
q:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(C+ap)), 0, 4)))
	if aq != 0 {
		C = aq
		an = c
		goto m
	}
	if c == am {
		goto b
	}
	ar = c + 16
	aW = Fn47136(m, l1, ar)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	if aW != 0 {
		goto b
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if as != 0 {
		goto r
	}
	O = c
s:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if O != aY {
		O = P
		goto s
	}
	au = P
t:
	aZ = *I(p.Add(a, u(l0)))
	if aZ != c {
		goto u
	}
	*I(p.Add(a, u(l0))) = au
u:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = a0 + -1
	R = *I(p.Add(a, v(u(l0))+4))
	av = *I(p.Add(a, u(c)))
	if av == 0 {
		w = c
		goto v
	}
	aw = *I(p.Add(a, v(u(c))+4))
	if aw == 0 {
		T = c
		U = av
		goto e
	}
	S = aw
w:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if ax != 0 {
		S = ax
		goto w
	}
	w = S
v:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if ay != 0 {
		T = w
		U = ay
		goto e
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	f = w
	x = 0
	y = a1
	aA = 1
x:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if f != aB {
		goto y
	}
	*I(p.Add(a, u(y))) = x
	if f != R {
		goto z
	}
	z = x
	V = 0
f:
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))))
	if f == c {
		X = z
		goto A
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(f))+8)) = D
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if c != a4 {
		goto B
	}
	*I(p.Add(a, u(D))) = f
C:
	aC = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 8, 4))) = f
	*I(p.Add(a, u(f))) = aC
	W = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(f))+4)) = W
	if W == 0 {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4))) = f
D:
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	*B(p.Add(a, v(u(f))+12)) = b(a5)
	if z == c {
		goto E
	}
	aD = z
F:
	X = aD
A:
	if X == 0 {
		goto d
	}
	if a3&1 == 0 {
		goto d
	}
	if aA == 0 {
		goto G
	}
	o = X
	h = V
H:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	d = *I(p.Add(a, v(u(h))+8))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == q {
		goto I
	}
	if aE&1 != 0 {
		Z = o
		e = h
		goto J
	}
	a6 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a6)
	aF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aF)
	r = *I(p.Add(a, v(u(d))+4))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(d))+4)) = Y
	if Y == aF {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4))) = d
K:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = E
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a7 {
		goto L
	}
	*I(p.Add(a, u(E))) = r
M:
	*I(p.Add(a, u(r))) = d
	*I(p.Add(a, v(u(d))+8)) = r
	aG = *I(p.Add(a, u(h)))
	if o == aG {
		goto N
	}
	aH = o
O:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	Z = aH
	e = a8
J:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if j == 0 {
		goto P
	}
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if a9 != 1 {
		goto Q
	}
P:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if aa == 0 {
		goto R
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if ba != 1 {
		aI = aa
		goto g
	}
R:
	bb = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(bb)
	F = *I(p.Add(a, v(u(e))+8))
	if F == Z {
		goto S
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 1))))
	if bc != 0 {
		aQ = Z
		ai = F
		goto h
	}
S:
	bd = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 1))) = b(bd)
a:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 8, 4)))
	bB = m.T0[bA].(func(*base.Module, i) i)(m, ar)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto c
	}
	Fn9058(m, c)
	a = m.M
b:
	return
c:
	return
n:
	c = an
	goto o
p:
	ap = 4
	goto q
r:
	Q = as
T:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if at != 0 {
		Q = at
		goto T
	}
	au = Q
	goto t
e:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4))) = az
	f = T
	x = U
	y = az
	aA = 0
	goto x
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = x
	z = R
	V = aB
	goto f
z:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	z = R
	V = a2
	goto f
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = f
	goto C
E:
	aD = f
	goto F
i:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 1))) = b(bx)
	aU = 1
	*B(p.Add(a, v(u(n))+12)) = b(aU)
	t = *I(p.Add(a, u(n)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, u(n))) = ak
	*B(p.Add(a, base.MemoryEA(m, v(u(aT)), 12, 1))) = b(aU)
	if ak == 0 {
		goto U
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4))) = n
U:
	N = *I(p.Add(a, v(u(n))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4))) = N
	by = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if n != by {
		goto V
	}
	*I(p.Add(a, u(N))) = t
W:
	*I(p.Add(a, v(u(n))+8)) = t
	*I(p.Add(a, v(u(t))+4)) = n
	goto a
j:
	aT = A
	aj = g
	goto i
d:
	goto a
G:
	bw = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 1))) = b(bw)
	goto d
h:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	if ai == bu {
		goto X
	}
	aS = 0
Y:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(aR+aS)), 0, 4)))
	o = aQ
	h = bv
	goto H
I:
	if aE&1 != 0 {
		ag = o
		g = h
		goto Z
	}
	bj = 1
	*B(p.Add(a, v(u(h))+12)) = b(bj)
	aM = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aM)
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	*I(p.Add(a, u(d))) = af
	if af == aM {
		goto aa
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4))) = d
aa:
	J = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = J
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if d != bk {
		goto ab
	}
	*I(p.Add(a, u(J))) = q
ac:
	*I(p.Add(a, v(u(q))+4)) = d
	*I(p.Add(a, v(u(d))+8)) = q
	aN = *I(p.Add(a, v(u(h))+4))
	if o == aN {
		goto ad
	}
	aO = o
ae:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	ag = aO
	g = bl
Z:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if A == 0 {
		goto af
	}
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 1))))
	if bm != 1 {
		goto j
	}
af:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if k == 0 {
		goto ag
	}
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	if bn != 1 {
		goto ah
	}
ag:
	bo = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))) = b(bo)
	K = *I(p.Add(a, v(u(g))+8))
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 1))))
	if bp != 1 {
		goto ai
	}
	if K != ag {
		aQ = ag
		ai = K
		goto h
	}
ai:
	bq = 1
	*B(p.Add(a, v(u(K))+12)) = b(bq)
	goto a
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = r
	goto M
N:
	aH = h
	goto O
k:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 12, 1))) = b(bh)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, v(u(l))+4))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, v(u(l))+4)) = ae
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if ae == 0 {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = l
aj:
	H = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = H
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if l != bi {
		goto ak
	}
	*I(p.Add(a, u(H))) = s
al:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, u(s))) = l
	goto a
l:
	bf = 1
	*B(p.Add(a, v(u(j))+12)) = b(bf)
	aJ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(aJ)
	ac = *I(p.Add(a, v(u(j))+4))
	*I(p.Add(a, u(e))) = ac
	if ac == aJ {
		goto am
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4))) = e
am:
	G = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(j))+8)) = G
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if e != bg {
		goto an
	}
	*I(p.Add(a, u(G))) = j
ao:
	*I(p.Add(a, v(u(e))+8)) = j
	*I(p.Add(a, v(u(j))+4)) = e
	aK = e
	ad = j
	goto k
g:
	aK = aI
	ad = e
	goto k
Q:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if ab == 0 {
		goto l
	}
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 1))))
	if be == 1 {
		goto l
	}
	aI = ab
	goto g
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = j
	goto ao
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = s
	goto al
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = q
	goto ac
ad:
	aO = h
	goto ae
ah:
	if A == 0 {
		goto ap
	}
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 1))))
	if br != 1 {
		goto j
	}
ap:
	bs = 1
	*B(p.Add(a, v(u(k))+12)) = b(bs)
	aP = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))) = b(aP)
	ah = *I(p.Add(a, u(k)))
	*I(p.Add(a, v(u(g))+4)) = ah
	if ah == aP {
		goto aq
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4))) = g
aq:
	L = *I(p.Add(a, v(u(g))+8))
	*I(p.Add(a, v(u(k))+8)) = L
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if g != bt {
		goto ar
	}
	*I(p.Add(a, u(L))) = k
as:
	*I(p.Add(a, v(u(g))+8)) = k
	*I(p.Add(a, u(k))) = g
	aT = g
	aj = k
	goto i
ar:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = k
	goto as
X:
	aS = 4
	goto Y
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = t
	goto W
}
func Fn47542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aC, b, aD, aE, Y, Z, aa, k, aF, e, ab, ac, K, c, ad, l i
	var n, o, q, aG, L, ae, aH, af, ag, N, r, O, ah, ai, s, aj i
	var t, ak, aI, f, al, am, an, w, ao, x, ap, aJ, g, aq, ar, as i
	var aK, at, au, av, y, aL, h, aw, ax, P, d, ay, z, A, B, C i
	var aM, Q, az, aN, aA, aB, R, D, S, aO, aP, aQ, aR, T, aS, aT i
	var E, U, aU, F, V, aV, G, W, aW, H, X, aX, aY j
	_, _, _, _, _, _, _, _ = aD, aF, aI, aJ, aK, aL, aQ, aS
	aC = m.G0
	b = aC - 48
	m.G0 = b
	aD = Fn47524(m, b+4, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if Y != 0 {
		goto l
	}
	O = 0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = O
	ah = 0
	if O != 0 {
		T = ah
		goto b
	}
	ai = l0 + 32
	s = l0 + 52
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 20, 4)))
	if aj == 0 {
		goto e
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	t = aj
	ak = s
n:
	V = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8)))
	aI = base.B2i32(v(V) < v(F))
	if v(V) < v(F) {
		goto o
	}
	f = t
p:
	if v(V) < v(F) {
		goto q
	}
	al = 0
r:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(t+al)), 0, 4)))
	if am != 0 {
		t = am
		ak = f
		goto n
	}
	if f == s {
		goto e
	}
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if v(aV) <= v(F) {
		an = f
		goto s
	}
e:
	an = s
s:
	if base.B2i32(an != s) == 0 {
		goto f
	}
t:
	w = l0 + 52
	ao = *I(p.Add(a, v(u(ai))+20))
	if ao == 0 {
		goto g
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	x = ao
	ap = w
u:
	W = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 8)))
	aJ = base.B2i32(v(W) < v(G))
	if v(W) < v(G) {
		goto v
	}
	g = x
w:
	if v(W) < v(G) {
		goto x
	}
	aq = 0
y:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(x+aq)), 0, 4)))
	if ar != 0 {
		x = ar
		ap = g
		goto u
	}
	if g == w {
		goto g
	}
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	if v(aW) <= v(G) {
		as = g
		goto z
	}
g:
	as = w
z:
	if base.B2i32(as != w) == 0 {
		goto A
	}
	aK = Fn9520(m, l0+156, l0+128, 0)
	a = m.M
	goto t
a:
	return 0
b:
	aS = Fn47529(m, b+4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.G0 = b + 48
	return T
B:
	T = 1
	goto b
C:
	aP = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aQ = Fn47529(m, b+4)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto a
l:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	Z = l0 + 36
	aa = Z
	k = Y
D:
	U = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8)))
	aF = base.B2i32(v(U) < v(E))
	if v(U) < v(E) {
		goto E
	}
	e = k
F:
	if v(U) < v(E) {
		goto G
	}
	ab = 0
H:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(k+ab)), 0, 4)))
	if ac != 0 {
		aa = e
		k = ac
		goto D
	}
	K = 0
	if e == Z {
		r = K
		goto c
	}
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(E) < v(aU) {
		r = K
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if c == 0 {
		r = K
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if ad != 0 {
		N = ad
		goto h
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if l == n {
		goto i
	}
	o = 0
I:
	q = l + o
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if aG != c {
		goto J
	}
	L = n - l - o + -4
	ae = q + 4
	if ae != n {
		goto K
	}
	af = 0
L:
	*I(p.Add(a, v(u(l0))+212)) = q + L
	N = af
h:
	*I(p.Add(a, v(u(c))+4)) = N + 1
	r = c
c:
	O = r
	goto m
E:
	e = aa
	goto F
G:
	ab = 4
	goto H
i:
	N = 0
	goto h
J:
	ag = o + 4
	if l+ag != n {
		o = ag
		goto I
	}
	goto i
K:
	if L == 0 {
		goto M
	}
	base.MemoryCopy(m, q, ae, L)
M:
	aH = *I(p.Add(a, v(u(c))+4))
	af = aH
	goto L
o:
	f = ak
	goto p
q:
	al = 4
	goto r
f:
	Fn47510(m, b+40, l0+48, l1, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto C
	}
	goto B
A:
	at = *I(p.Add(a, v(u(l0))+36))
	if at != 0 {
		goto N
	}
	S = 0
O:
	*I(p.Add(a, u(l2))) = S
	if S != 0 {
		T = ah
		goto b
	}
	goto f
v:
	g = ap
	goto w
x:
	aq = 4
	goto y
N:
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	au = l0 + 36
	av = au
	y = at
P:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 8)))
	aL = base.B2i32(v(X) < v(H))
	if v(X) < v(H) {
		goto Q
	}
	h = y
R:
	if v(X) < v(H) {
		goto S
	}
	aw = 0
T:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y+aw)), 0, 4)))
	if ax != 0 {
		av = h
		y = ax
		goto P
	}
	P = 0
	if h == au {
		D = P
		goto d
	}
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	if v(H) < v(aX) {
		D = P
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	if d == 0 {
		D = P
		goto d
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if ay != 0 {
		R = ay
		goto j
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if z == A {
		goto k
	}
	B = 0
U:
	C = z + B
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if aM != d {
		goto V
	}
	Q = A - z - B + -4
	az = C + 4
	if az != A {
		goto W
	}
	aA = 0
X:
	*I(p.Add(a, v(u(l0))+212)) = C + Q
	R = aA
j:
	*I(p.Add(a, v(u(d))+4)) = R + 1
	D = d
d:
	S = D
	goto O
Q:
	h = av
	goto R
S:
	aw = 4
	goto T
k:
	R = 0
	goto j
V:
	aB = B + 4
	if z+aB != A {
		B = aB
		goto U
	}
	goto k
W:
	if Q == 0 {
		goto Y
	}
	base.MemoryCopy(m, C, az, Q)
Y:
	aN = *I(p.Add(a, v(u(d))+4))
	aA = aN
	goto X
}
func Fn47547(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, am, C, an, ao, aV, c, ap, aq, ar, aW, aX, as, O, P, aY i
	var Q, at, au, aZ, a0, R, av, aw, S, ax, w, ay, a1, T, U, az i
	var f, x, y, aA, aB, a2, z, V, a3, D, a4, aC, W, a5, aD, X i
	var o, h, aE, d, q, a6, aF, r, Y, E, a7, aG, aH, a8, Z, e i
	var j, a9, aa, ba, bb, F, bc, bd, ab, be, aI, bf, aJ, ac, G, bg i
	var aK, ad, l, bh, aL, s, ae, H, bi, bj, aM, af, J, bk, aN, aO i
	var bl, ag, g, A, bm, k, bn, bo, K, bp, bq, br, bs, aP, ah, L i
	var bt, aQ, ai, aR, bu, aS, bv, bw, aT, aj, n, bx, aU, t, ak, N i
	var by, bz, bA, bB, bC i
	_ = bB
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if al == 0 {
		goto b
	}
	am = l0 + 4
	C = al
	an = am
m:
	ao = Fn47137(m, C+16, l1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	if ao != 0 {
		goto n
	}
	c = C
o:
	if ao != 0 {
		goto p
	}
	ap = 0
q:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(C+ap)), 0, 4)))
	if aq != 0 {
		C = aq
		an = c
		goto m
	}
	if c == am {
		goto b
	}
	ar = c + 16
	aW = Fn47137(m, l1, ar)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	if aW != 0 {
		goto b
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if as != 0 {
		goto r
	}
	O = c
s:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if O != aY {
		O = P
		goto s
	}
	au = P
t:
	aZ = *I(p.Add(a, u(l0)))
	if aZ != c {
		goto u
	}
	*I(p.Add(a, u(l0))) = au
u:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = a0 + -1
	R = *I(p.Add(a, v(u(l0))+4))
	av = *I(p.Add(a, u(c)))
	if av == 0 {
		w = c
		goto v
	}
	aw = *I(p.Add(a, v(u(c))+4))
	if aw == 0 {
		T = c
		U = av
		goto e
	}
	S = aw
w:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if ax != 0 {
		S = ax
		goto w
	}
	w = S
v:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if ay != 0 {
		T = w
		U = ay
		goto e
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	f = w
	x = 0
	y = a1
	aA = 1
x:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if f != aB {
		goto y
	}
	*I(p.Add(a, u(y))) = x
	if f != R {
		goto z
	}
	z = x
	V = 0
f:
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))))
	if f == c {
		X = z
		goto A
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(f))+8)) = D
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if c != a4 {
		goto B
	}
	*I(p.Add(a, u(D))) = f
C:
	aC = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 8, 4))) = f
	*I(p.Add(a, u(f))) = aC
	W = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(f))+4)) = W
	if W == 0 {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4))) = f
D:
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	*B(p.Add(a, v(u(f))+12)) = b(a5)
	if z == c {
		goto E
	}
	aD = z
F:
	X = aD
A:
	if X == 0 {
		goto d
	}
	if a3&1 == 0 {
		goto d
	}
	if aA == 0 {
		goto G
	}
	o = X
	h = V
H:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	d = *I(p.Add(a, v(u(h))+8))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == q {
		goto I
	}
	if aE&1 != 0 {
		Z = o
		e = h
		goto J
	}
	a6 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a6)
	aF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aF)
	r = *I(p.Add(a, v(u(d))+4))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(d))+4)) = Y
	if Y == aF {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4))) = d
K:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = E
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a7 {
		goto L
	}
	*I(p.Add(a, u(E))) = r
M:
	*I(p.Add(a, u(r))) = d
	*I(p.Add(a, v(u(d))+8)) = r
	aG = *I(p.Add(a, u(h)))
	if o == aG {
		goto N
	}
	aH = o
O:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	Z = aH
	e = a8
J:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if j == 0 {
		goto P
	}
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if a9 != 1 {
		goto Q
	}
P:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if aa == 0 {
		goto R
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if ba != 1 {
		aI = aa
		goto g
	}
R:
	bb = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(bb)
	F = *I(p.Add(a, v(u(e))+8))
	if F == Z {
		goto S
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 1))))
	if bc != 0 {
		aQ = Z
		ai = F
		goto h
	}
S:
	bd = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 1))) = b(bd)
a:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 8, 4)))
	bB = m.T0[bA].(func(*base.Module, i) i)(m, ar)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto c
	}
	Fn9058(m, c)
	a = m.M
b:
	return
c:
	return
n:
	c = an
	goto o
p:
	ap = 4
	goto q
r:
	Q = as
T:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if at != 0 {
		Q = at
		goto T
	}
	au = Q
	goto t
e:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4))) = az
	f = T
	x = U
	y = az
	aA = 0
	goto x
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = x
	z = R
	V = aB
	goto f
z:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	z = R
	V = a2
	goto f
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = f
	goto C
E:
	aD = f
	goto F
i:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 1))) = b(bx)
	aU = 1
	*B(p.Add(a, v(u(n))+12)) = b(aU)
	t = *I(p.Add(a, u(n)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, u(n))) = ak
	*B(p.Add(a, base.MemoryEA(m, v(u(aT)), 12, 1))) = b(aU)
	if ak == 0 {
		goto U
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4))) = n
U:
	N = *I(p.Add(a, v(u(n))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4))) = N
	by = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if n != by {
		goto V
	}
	*I(p.Add(a, u(N))) = t
W:
	*I(p.Add(a, v(u(n))+8)) = t
	*I(p.Add(a, v(u(t))+4)) = n
	goto a
j:
	aT = A
	aj = g
	goto i
d:
	goto a
G:
	bw = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 1))) = b(bw)
	goto d
h:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	if ai == bu {
		goto X
	}
	aS = 0
Y:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(aR+aS)), 0, 4)))
	o = aQ
	h = bv
	goto H
I:
	if aE&1 != 0 {
		ag = o
		g = h
		goto Z
	}
	bj = 1
	*B(p.Add(a, v(u(h))+12)) = b(bj)
	aM = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aM)
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	*I(p.Add(a, u(d))) = af
	if af == aM {
		goto aa
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4))) = d
aa:
	J = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = J
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if d != bk {
		goto ab
	}
	*I(p.Add(a, u(J))) = q
ac:
	*I(p.Add(a, v(u(q))+4)) = d
	*I(p.Add(a, v(u(d))+8)) = q
	aN = *I(p.Add(a, v(u(h))+4))
	if o == aN {
		goto ad
	}
	aO = o
ae:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	ag = aO
	g = bl
Z:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if A == 0 {
		goto af
	}
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 1))))
	if bm != 1 {
		goto j
	}
af:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if k == 0 {
		goto ag
	}
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	if bn != 1 {
		goto ah
	}
ag:
	bo = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))) = b(bo)
	K = *I(p.Add(a, v(u(g))+8))
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 1))))
	if bp != 1 {
		goto ai
	}
	if K != ag {
		aQ = ag
		ai = K
		goto h
	}
ai:
	bq = 1
	*B(p.Add(a, v(u(K))+12)) = b(bq)
	goto a
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = r
	goto M
N:
	aH = h
	goto O
k:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 12, 1))) = b(bh)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, v(u(l))+4))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, v(u(l))+4)) = ae
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if ae == 0 {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = l
aj:
	H = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = H
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if l != bi {
		goto ak
	}
	*I(p.Add(a, u(H))) = s
al:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, u(s))) = l
	goto a
l:
	bf = 1
	*B(p.Add(a, v(u(j))+12)) = b(bf)
	aJ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(aJ)
	ac = *I(p.Add(a, v(u(j))+4))
	*I(p.Add(a, u(e))) = ac
	if ac == aJ {
		goto am
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4))) = e
am:
	G = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(j))+8)) = G
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if e != bg {
		goto an
	}
	*I(p.Add(a, u(G))) = j
ao:
	*I(p.Add(a, v(u(e))+8)) = j
	*I(p.Add(a, v(u(j))+4)) = e
	aK = e
	ad = j
	goto k
g:
	aK = aI
	ad = e
	goto k
Q:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if ab == 0 {
		goto l
	}
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 1))))
	if be == 1 {
		goto l
	}
	aI = ab
	goto g
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = j
	goto ao
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = s
	goto al
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = q
	goto ac
ad:
	aO = h
	goto ae
ah:
	if A == 0 {
		goto ap
	}
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 1))))
	if br != 1 {
		goto j
	}
ap:
	bs = 1
	*B(p.Add(a, v(u(k))+12)) = b(bs)
	aP = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))) = b(aP)
	ah = *I(p.Add(a, u(k)))
	*I(p.Add(a, v(u(g))+4)) = ah
	if ah == aP {
		goto aq
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4))) = g
aq:
	L = *I(p.Add(a, v(u(g))+8))
	*I(p.Add(a, v(u(k))+8)) = L
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if g != bt {
		goto ar
	}
	*I(p.Add(a, u(L))) = k
as:
	*I(p.Add(a, v(u(g))+8)) = k
	*I(p.Add(a, u(k))) = g
	aT = g
	aj = k
	goto i
ar:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = k
	goto as
X:
	aS = 4
	goto Y
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = t
	goto W
}
func Fn47569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aC, b, aD, aE, Y, Z, aa, k, aF, e, ab, ac, K, c, ad, l i
	var n, o, q, aG, L, ae, aH, af, ag, N, r, O, ah, ai, s, aj i
	var t, ak, aI, f, al, am, an, w, ao, x, ap, aJ, g, aq, ar, as i
	var aK, at, au, av, y, aL, h, aw, ax, P, d, ay, z, A, B, C i
	var aM, Q, az, aN, aA, aB, R, D, S, aO, aP, aQ, aR, T, aS, aT i
	var E, U, aU, F, V, aV, G, W, aW, H, X, aX, aY j
	_, _, _, _, _, _, _, _ = aD, aF, aI, aJ, aK, aL, aQ, aS
	aC = m.G0
	b = aC - 48
	m.G0 = b
	aD = Fn47551(m, b+4, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if Y != 0 {
		goto l
	}
	O = 0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = O
	ah = 0
	if O != 0 {
		T = ah
		goto b
	}
	ai = l0 + 32
	s = l0 + 52
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 20, 4)))
	if aj == 0 {
		goto e
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	t = aj
	ak = s
n:
	V = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8)))
	aI = base.B2i32(v(V) < v(F))
	if v(V) < v(F) {
		goto o
	}
	f = t
p:
	if v(V) < v(F) {
		goto q
	}
	al = 0
r:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(t+al)), 0, 4)))
	if am != 0 {
		t = am
		ak = f
		goto n
	}
	if f == s {
		goto e
	}
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if v(aV) <= v(F) {
		an = f
		goto s
	}
e:
	an = s
s:
	if base.B2i32(an != s) == 0 {
		goto f
	}
t:
	w = l0 + 52
	ao = *I(p.Add(a, v(u(ai))+20))
	if ao == 0 {
		goto g
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	x = ao
	ap = w
u:
	W = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 8)))
	aJ = base.B2i32(v(W) < v(G))
	if v(W) < v(G) {
		goto v
	}
	g = x
w:
	if v(W) < v(G) {
		goto x
	}
	aq = 0
y:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(x+aq)), 0, 4)))
	if ar != 0 {
		x = ar
		ap = g
		goto u
	}
	if g == w {
		goto g
	}
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	if v(aW) <= v(G) {
		as = g
		goto z
	}
g:
	as = w
z:
	if base.B2i32(as != w) == 0 {
		goto A
	}
	aK = Fn9520(m, l0+156, l0+128, 0)
	a = m.M
	goto t
a:
	return 0
b:
	aS = Fn47556(m, b+4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.G0 = b + 48
	return T
B:
	T = 1
	goto b
C:
	aP = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aQ = Fn47556(m, b+4)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto a
l:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	Z = l0 + 36
	aa = Z
	k = Y
D:
	U = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8)))
	aF = base.B2i32(v(U) < v(E))
	if v(U) < v(E) {
		goto E
	}
	e = k
F:
	if v(U) < v(E) {
		goto G
	}
	ab = 0
H:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(k+ab)), 0, 4)))
	if ac != 0 {
		aa = e
		k = ac
		goto D
	}
	K = 0
	if e == Z {
		r = K
		goto c
	}
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(E) < v(aU) {
		r = K
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if c == 0 {
		r = K
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if ad != 0 {
		N = ad
		goto h
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if l == n {
		goto i
	}
	o = 0
I:
	q = l + o
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if aG != c {
		goto J
	}
	L = n - l - o + -4
	ae = q + 4
	if ae != n {
		goto K
	}
	af = 0
L:
	*I(p.Add(a, v(u(l0))+212)) = q + L
	N = af
h:
	*I(p.Add(a, v(u(c))+4)) = N + 1
	r = c
c:
	O = r
	goto m
E:
	e = aa
	goto F
G:
	ab = 4
	goto H
i:
	N = 0
	goto h
J:
	ag = o + 4
	if l+ag != n {
		o = ag
		goto I
	}
	goto i
K:
	if L == 0 {
		goto M
	}
	base.MemoryCopy(m, q, ae, L)
M:
	aH = *I(p.Add(a, v(u(c))+4))
	af = aH
	goto L
o:
	f = ak
	goto p
q:
	al = 4
	goto r
f:
	Fn47510(m, b+40, l0+48, l1, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto C
	}
	goto B
A:
	at = *I(p.Add(a, v(u(l0))+36))
	if at != 0 {
		goto N
	}
	S = 0
O:
	*I(p.Add(a, u(l2))) = S
	if S != 0 {
		T = ah
		goto b
	}
	goto f
v:
	g = ap
	goto w
x:
	aq = 4
	goto y
N:
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	au = l0 + 36
	av = au
	y = at
P:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 8)))
	aL = base.B2i32(v(X) < v(H))
	if v(X) < v(H) {
		goto Q
	}
	h = y
R:
	if v(X) < v(H) {
		goto S
	}
	aw = 0
T:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y+aw)), 0, 4)))
	if ax != 0 {
		av = h
		y = ax
		goto P
	}
	P = 0
	if h == au {
		D = P
		goto d
	}
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	if v(H) < v(aX) {
		D = P
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	if d == 0 {
		D = P
		goto d
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if ay != 0 {
		R = ay
		goto j
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if z == A {
		goto k
	}
	B = 0
U:
	C = z + B
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if aM != d {
		goto V
	}
	Q = A - z - B + -4
	az = C + 4
	if az != A {
		goto W
	}
	aA = 0
X:
	*I(p.Add(a, v(u(l0))+212)) = C + Q
	R = aA
j:
	*I(p.Add(a, v(u(d))+4)) = R + 1
	D = d
d:
	S = D
	goto O
Q:
	h = av
	goto R
S:
	aw = 4
	goto T
k:
	R = 0
	goto j
V:
	aB = B + 4
	if z+aB != A {
		B = aB
		goto U
	}
	goto k
W:
	if Q == 0 {
		goto Y
	}
	base.MemoryCopy(m, C, az, Q)
Y:
	aN = *I(p.Add(a, v(u(d))+4))
	aA = aN
	goto X
}
func Fn47593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aC, b, aD, aE, Y, Z, aa, k, aF, e, ab, ac, K, c, ad, l i
	var n, o, q, aG, L, ae, aH, af, ag, N, r, O, ah, ai, s, aj i
	var t, ak, aI, f, al, am, an, w, ao, x, ap, aJ, g, aq, ar, as i
	var aK, at, au, av, y, aL, h, aw, ax, P, d, ay, z, A, B, C i
	var aM, Q, az, aN, aA, aB, R, D, S, aO, aP, aQ, aR, T, aS, aT i
	var E, U, aU, F, V, aV, G, W, aW, H, X, aX, aY j
	_, _, _, _, _, _, _, _ = aD, aF, aI, aJ, aK, aL, aQ, aS
	aC = m.G0
	b = aC - 48
	m.G0 = b
	aD = Fn47575(m, b+4, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if Y != 0 {
		goto l
	}
	O = 0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = O
	ah = 0
	if O != 0 {
		T = ah
		goto b
	}
	ai = l0 + 32
	s = l0 + 52
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 20, 4)))
	if aj == 0 {
		goto e
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	t = aj
	ak = s
n:
	V = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8)))
	aI = base.B2i32(v(V) < v(F))
	if v(V) < v(F) {
		goto o
	}
	f = t
p:
	if v(V) < v(F) {
		goto q
	}
	al = 0
r:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(t+al)), 0, 4)))
	if am != 0 {
		t = am
		ak = f
		goto n
	}
	if f == s {
		goto e
	}
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if v(aV) <= v(F) {
		an = f
		goto s
	}
e:
	an = s
s:
	if base.B2i32(an != s) == 0 {
		goto f
	}
t:
	w = l0 + 52
	ao = *I(p.Add(a, v(u(ai))+20))
	if ao == 0 {
		goto g
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	x = ao
	ap = w
u:
	W = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 8)))
	aJ = base.B2i32(v(W) < v(G))
	if v(W) < v(G) {
		goto v
	}
	g = x
w:
	if v(W) < v(G) {
		goto x
	}
	aq = 0
y:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(x+aq)), 0, 4)))
	if ar != 0 {
		x = ar
		ap = g
		goto u
	}
	if g == w {
		goto g
	}
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	if v(aW) <= v(G) {
		as = g
		goto z
	}
g:
	as = w
z:
	if base.B2i32(as != w) == 0 {
		goto A
	}
	aK = Fn9520(m, l0+156, l0+128, 0)
	a = m.M
	goto t
a:
	return 0
b:
	aS = Fn47580(m, b+4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.G0 = b + 48
	return T
B:
	T = 1
	goto b
C:
	aP = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aQ = Fn47580(m, b+4)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto a
l:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	Z = l0 + 36
	aa = Z
	k = Y
D:
	U = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8)))
	aF = base.B2i32(v(U) < v(E))
	if v(U) < v(E) {
		goto E
	}
	e = k
F:
	if v(U) < v(E) {
		goto G
	}
	ab = 0
H:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(k+ab)), 0, 4)))
	if ac != 0 {
		aa = e
		k = ac
		goto D
	}
	K = 0
	if e == Z {
		r = K
		goto c
	}
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(E) < v(aU) {
		r = K
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if c == 0 {
		r = K
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if ad != 0 {
		N = ad
		goto h
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if l == n {
		goto i
	}
	o = 0
I:
	q = l + o
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if aG != c {
		goto J
	}
	L = n - l - o + -4
	ae = q + 4
	if ae != n {
		goto K
	}
	af = 0
L:
	*I(p.Add(a, v(u(l0))+212)) = q + L
	N = af
h:
	*I(p.Add(a, v(u(c))+4)) = N + 1
	r = c
c:
	O = r
	goto m
E:
	e = aa
	goto F
G:
	ab = 4
	goto H
i:
	N = 0
	goto h
J:
	ag = o + 4
	if l+ag != n {
		o = ag
		goto I
	}
	goto i
K:
	if L == 0 {
		goto M
	}
	base.MemoryCopy(m, q, ae, L)
M:
	aH = *I(p.Add(a, v(u(c))+4))
	af = aH
	goto L
o:
	f = ak
	goto p
q:
	al = 4
	goto r
f:
	Fn47510(m, b+40, l0+48, l1, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto C
	}
	goto B
A:
	at = *I(p.Add(a, v(u(l0))+36))
	if at != 0 {
		goto N
	}
	S = 0
O:
	*I(p.Add(a, u(l2))) = S
	if S != 0 {
		T = ah
		goto b
	}
	goto f
v:
	g = ap
	goto w
x:
	aq = 4
	goto y
N:
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	au = l0 + 36
	av = au
	y = at
P:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 8)))
	aL = base.B2i32(v(X) < v(H))
	if v(X) < v(H) {
		goto Q
	}
	h = y
R:
	if v(X) < v(H) {
		goto S
	}
	aw = 0
T:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y+aw)), 0, 4)))
	if ax != 0 {
		av = h
		y = ax
		goto P
	}
	P = 0
	if h == au {
		D = P
		goto d
	}
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	if v(H) < v(aX) {
		D = P
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	if d == 0 {
		D = P
		goto d
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if ay != 0 {
		R = ay
		goto j
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if z == A {
		goto k
	}
	B = 0
U:
	C = z + B
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if aM != d {
		goto V
	}
	Q = A - z - B + -4
	az = C + 4
	if az != A {
		goto W
	}
	aA = 0
X:
	*I(p.Add(a, v(u(l0))+212)) = C + Q
	R = aA
j:
	*I(p.Add(a, v(u(d))+4)) = R + 1
	D = d
d:
	S = D
	goto O
Q:
	h = av
	goto R
S:
	aw = 4
	goto T
k:
	R = 0
	goto j
V:
	aB = B + 4
	if z+aB != A {
		B = aB
		goto U
	}
	goto k
W:
	if Q == 0 {
		goto Y
	}
	base.MemoryCopy(m, C, az, Q)
Y:
	aN = *I(p.Add(a, v(u(d))+4))
	aA = aN
	goto X
}
func Fn47620(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aC, b, aD, aE, Y, Z, aa, k, aF, e, ab, ac, K, c, ad, l i
	var n, o, q, aG, L, ae, aH, af, ag, N, r, O, ah, ai, s, aj i
	var t, ak, aI, f, al, am, an, w, ao, x, ap, aJ, g, aq, ar, as i
	var aK, at, au, av, y, aL, h, aw, ax, P, d, ay, z, A, B, C i
	var aM, Q, az, aN, aA, aB, R, D, S, aO, aP, aQ, aR, T, aS, aT i
	var E, U, aU, F, V, aV, G, W, aW, H, X, aX, aY j
	_, _, _, _, _, _, _, _ = aD, aF, aI, aJ, aK, aL, aQ, aS
	aC = m.G0
	b = aC - 48
	m.G0 = b
	aD = Fn47602(m, b+4, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if Y != 0 {
		goto l
	}
	O = 0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = O
	ah = 0
	if O != 0 {
		T = ah
		goto b
	}
	ai = l0 + 32
	s = l0 + 52
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 20, 4)))
	if aj == 0 {
		goto e
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	t = aj
	ak = s
n:
	V = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8)))
	aI = base.B2i32(v(V) < v(F))
	if v(V) < v(F) {
		goto o
	}
	f = t
p:
	if v(V) < v(F) {
		goto q
	}
	al = 0
r:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(t+al)), 0, 4)))
	if am != 0 {
		t = am
		ak = f
		goto n
	}
	if f == s {
		goto e
	}
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if v(aV) <= v(F) {
		an = f
		goto s
	}
e:
	an = s
s:
	if base.B2i32(an != s) == 0 {
		goto f
	}
t:
	w = l0 + 52
	ao = *I(p.Add(a, v(u(ai))+20))
	if ao == 0 {
		goto g
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	x = ao
	ap = w
u:
	W = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 8)))
	aJ = base.B2i32(v(W) < v(G))
	if v(W) < v(G) {
		goto v
	}
	g = x
w:
	if v(W) < v(G) {
		goto x
	}
	aq = 0
y:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(x+aq)), 0, 4)))
	if ar != 0 {
		x = ar
		ap = g
		goto u
	}
	if g == w {
		goto g
	}
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	if v(aW) <= v(G) {
		as = g
		goto z
	}
g:
	as = w
z:
	if base.B2i32(as != w) == 0 {
		goto A
	}
	aK = Fn9520(m, l0+156, l0+128, 0)
	a = m.M
	goto t
a:
	return 0
b:
	aS = Fn47607(m, b+4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.G0 = b + 48
	return T
B:
	T = 1
	goto b
C:
	aP = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aQ = Fn47607(m, b+4)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto a
l:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	Z = l0 + 36
	aa = Z
	k = Y
D:
	U = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8)))
	aF = base.B2i32(v(U) < v(E))
	if v(U) < v(E) {
		goto E
	}
	e = k
F:
	if v(U) < v(E) {
		goto G
	}
	ab = 0
H:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(k+ab)), 0, 4)))
	if ac != 0 {
		aa = e
		k = ac
		goto D
	}
	K = 0
	if e == Z {
		r = K
		goto c
	}
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(E) < v(aU) {
		r = K
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if c == 0 {
		r = K
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if ad != 0 {
		N = ad
		goto h
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if l == n {
		goto i
	}
	o = 0
I:
	q = l + o
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if aG != c {
		goto J
	}
	L = n - l - o + -4
	ae = q + 4
	if ae != n {
		goto K
	}
	af = 0
L:
	*I(p.Add(a, v(u(l0))+212)) = q + L
	N = af
h:
	*I(p.Add(a, v(u(c))+4)) = N + 1
	r = c
c:
	O = r
	goto m
E:
	e = aa
	goto F
G:
	ab = 4
	goto H
i:
	N = 0
	goto h
J:
	ag = o + 4
	if l+ag != n {
		o = ag
		goto I
	}
	goto i
K:
	if L == 0 {
		goto M
	}
	base.MemoryCopy(m, q, ae, L)
M:
	aH = *I(p.Add(a, v(u(c))+4))
	af = aH
	goto L
o:
	f = ak
	goto p
q:
	al = 4
	goto r
f:
	Fn47510(m, b+40, l0+48, l1, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto C
	}
	goto B
A:
	at = *I(p.Add(a, v(u(l0))+36))
	if at != 0 {
		goto N
	}
	S = 0
O:
	*I(p.Add(a, u(l2))) = S
	if S != 0 {
		T = ah
		goto b
	}
	goto f
v:
	g = ap
	goto w
x:
	aq = 4
	goto y
N:
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	au = l0 + 36
	av = au
	y = at
P:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 8)))
	aL = base.B2i32(v(X) < v(H))
	if v(X) < v(H) {
		goto Q
	}
	h = y
R:
	if v(X) < v(H) {
		goto S
	}
	aw = 0
T:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y+aw)), 0, 4)))
	if ax != 0 {
		av = h
		y = ax
		goto P
	}
	P = 0
	if h == au {
		D = P
		goto d
	}
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	if v(H) < v(aX) {
		D = P
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	if d == 0 {
		D = P
		goto d
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if ay != 0 {
		R = ay
		goto j
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if z == A {
		goto k
	}
	B = 0
U:
	C = z + B
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if aM != d {
		goto V
	}
	Q = A - z - B + -4
	az = C + 4
	if az != A {
		goto W
	}
	aA = 0
X:
	*I(p.Add(a, v(u(l0))+212)) = C + Q
	R = aA
j:
	*I(p.Add(a, v(u(d))+4)) = R + 1
	D = d
d:
	S = D
	goto O
Q:
	h = av
	goto R
S:
	aw = 4
	goto T
k:
	R = 0
	goto j
V:
	aB = B + 4
	if z+aB != A {
		B = aB
		goto U
	}
	goto k
W:
	if Q == 0 {
		goto Y
	}
	base.MemoryCopy(m, C, az, Q)
Y:
	aN = *I(p.Add(a, v(u(d))+4))
	aA = aN
	goto X
}
func Fn47647(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aC, b, aD, aE, Y, Z, aa, k, aF, e, ab, ac, K, c, ad, l i
	var n, o, q, aG, L, ae, aH, af, ag, N, r, O, ah, ai, s, aj i
	var t, ak, aI, f, al, am, an, w, ao, x, ap, aJ, g, aq, ar, as i
	var aK, at, au, av, y, aL, h, aw, ax, P, d, ay, z, A, B, C i
	var aM, Q, az, aN, aA, aB, R, D, S, aO, aP, aQ, aR, T, aS, aT i
	var E, U, aU, F, V, aV, G, W, aW, H, X, aX, aY j
	_, _, _, _, _, _, _, _ = aD, aF, aI, aJ, aK, aL, aQ, aS
	aC = m.G0
	b = aC - 48
	m.G0 = b
	aD = Fn47629(m, b+4, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if Y != 0 {
		goto l
	}
	O = 0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = O
	ah = 0
	if O != 0 {
		T = ah
		goto b
	}
	ai = l0 + 32
	s = l0 + 52
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 20, 4)))
	if aj == 0 {
		goto e
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	t = aj
	ak = s
n:
	V = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8)))
	aI = base.B2i32(v(V) < v(F))
	if v(V) < v(F) {
		goto o
	}
	f = t
p:
	if v(V) < v(F) {
		goto q
	}
	al = 0
r:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(t+al)), 0, 4)))
	if am != 0 {
		t = am
		ak = f
		goto n
	}
	if f == s {
		goto e
	}
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if v(aV) <= v(F) {
		an = f
		goto s
	}
e:
	an = s
s:
	if base.B2i32(an != s) == 0 {
		goto f
	}
t:
	w = l0 + 52
	ao = *I(p.Add(a, v(u(ai))+20))
	if ao == 0 {
		goto g
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	x = ao
	ap = w
u:
	W = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 8)))
	aJ = base.B2i32(v(W) < v(G))
	if v(W) < v(G) {
		goto v
	}
	g = x
w:
	if v(W) < v(G) {
		goto x
	}
	aq = 0
y:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(x+aq)), 0, 4)))
	if ar != 0 {
		x = ar
		ap = g
		goto u
	}
	if g == w {
		goto g
	}
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	if v(aW) <= v(G) {
		as = g
		goto z
	}
g:
	as = w
z:
	if base.B2i32(as != w) == 0 {
		goto A
	}
	aK = Fn9520(m, l0+156, l0+128, 0)
	a = m.M
	goto t
a:
	return 0
b:
	aS = Fn47634(m, b+4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.G0 = b + 48
	return T
B:
	T = 1
	goto b
C:
	aP = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aQ = Fn47634(m, b+4)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto a
l:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	Z = l0 + 36
	aa = Z
	k = Y
D:
	U = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8)))
	aF = base.B2i32(v(U) < v(E))
	if v(U) < v(E) {
		goto E
	}
	e = k
F:
	if v(U) < v(E) {
		goto G
	}
	ab = 0
H:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(k+ab)), 0, 4)))
	if ac != 0 {
		aa = e
		k = ac
		goto D
	}
	K = 0
	if e == Z {
		r = K
		goto c
	}
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(E) < v(aU) {
		r = K
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if c == 0 {
		r = K
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if ad != 0 {
		N = ad
		goto h
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if l == n {
		goto i
	}
	o = 0
I:
	q = l + o
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if aG != c {
		goto J
	}
	L = n - l - o + -4
	ae = q + 4
	if ae != n {
		goto K
	}
	af = 0
L:
	*I(p.Add(a, v(u(l0))+212)) = q + L
	N = af
h:
	*I(p.Add(a, v(u(c))+4)) = N + 1
	r = c
c:
	O = r
	goto m
E:
	e = aa
	goto F
G:
	ab = 4
	goto H
i:
	N = 0
	goto h
J:
	ag = o + 4
	if l+ag != n {
		o = ag
		goto I
	}
	goto i
K:
	if L == 0 {
		goto M
	}
	base.MemoryCopy(m, q, ae, L)
M:
	aH = *I(p.Add(a, v(u(c))+4))
	af = aH
	goto L
o:
	f = ak
	goto p
q:
	al = 4
	goto r
f:
	Fn47510(m, b+40, l0+48, l1, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto C
	}
	goto B
A:
	at = *I(p.Add(a, v(u(l0))+36))
	if at != 0 {
		goto N
	}
	S = 0
O:
	*I(p.Add(a, u(l2))) = S
	if S != 0 {
		T = ah
		goto b
	}
	goto f
v:
	g = ap
	goto w
x:
	aq = 4
	goto y
N:
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	au = l0 + 36
	av = au
	y = at
P:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 8)))
	aL = base.B2i32(v(X) < v(H))
	if v(X) < v(H) {
		goto Q
	}
	h = y
R:
	if v(X) < v(H) {
		goto S
	}
	aw = 0
T:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y+aw)), 0, 4)))
	if ax != 0 {
		av = h
		y = ax
		goto P
	}
	P = 0
	if h == au {
		D = P
		goto d
	}
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	if v(H) < v(aX) {
		D = P
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	if d == 0 {
		D = P
		goto d
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if ay != 0 {
		R = ay
		goto j
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if z == A {
		goto k
	}
	B = 0
U:
	C = z + B
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if aM != d {
		goto V
	}
	Q = A - z - B + -4
	az = C + 4
	if az != A {
		goto W
	}
	aA = 0
X:
	*I(p.Add(a, v(u(l0))+212)) = C + Q
	R = aA
j:
	*I(p.Add(a, v(u(d))+4)) = R + 1
	D = d
d:
	S = D
	goto O
Q:
	h = av
	goto R
S:
	aw = 4
	goto T
k:
	R = 0
	goto j
V:
	aB = B + 4
	if z+aB != A {
		B = aB
		goto U
	}
	goto k
W:
	if Q == 0 {
		goto Y
	}
	base.MemoryCopy(m, C, az, Q)
Y:
	aN = *I(p.Add(a, v(u(d))+4))
	aA = aN
	goto X
}
func Fn47655(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, am, C, an, ao, aV, c, ap, aq, ar, aW, aX, as, O, P, aY i
	var Q, at, au, aZ, a0, R, av, aw, S, ax, w, ay, a1, T, U, az i
	var f, x, y, aA, aB, a2, z, V, a3, D, a4, aC, W, a5, aD, X i
	var o, h, aE, d, q, a6, aF, r, Y, E, a7, aG, aH, a8, Z, e i
	var j, a9, aa, ba, bb, F, bc, bd, ab, be, aI, bf, aJ, ac, G, bg i
	var aK, ad, l, bh, aL, s, ae, H, bi, bj, aM, af, J, bk, aN, aO i
	var bl, ag, g, A, bm, k, bn, bo, K, bp, bq, br, bs, aP, ah, L i
	var bt, aQ, ai, aR, bu, aS, bv, bw, aT, aj, n, bx, aU, t, ak, N i
	var by, bz, bA, bB, bC i
	_ = bB
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if al == 0 {
		goto b
	}
	am = l0 + 4
	C = al
	an = am
m:
	ao = Fn47942(m, C+16, l1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	if ao != 0 {
		goto n
	}
	c = C
o:
	if ao != 0 {
		goto p
	}
	ap = 0
q:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(C+ap)), 0, 4)))
	if aq != 0 {
		C = aq
		an = c
		goto m
	}
	if c == am {
		goto b
	}
	ar = c + 16
	aW = Fn47942(m, l1, ar)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	if aW != 0 {
		goto b
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if as != 0 {
		goto r
	}
	O = c
s:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if O != aY {
		O = P
		goto s
	}
	au = P
t:
	aZ = *I(p.Add(a, u(l0)))
	if aZ != c {
		goto u
	}
	*I(p.Add(a, u(l0))) = au
u:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = a0 + -1
	R = *I(p.Add(a, v(u(l0))+4))
	av = *I(p.Add(a, u(c)))
	if av == 0 {
		w = c
		goto v
	}
	aw = *I(p.Add(a, v(u(c))+4))
	if aw == 0 {
		T = c
		U = av
		goto e
	}
	S = aw
w:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if ax != 0 {
		S = ax
		goto w
	}
	w = S
v:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if ay != 0 {
		T = w
		U = ay
		goto e
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	f = w
	x = 0
	y = a1
	aA = 1
x:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if f != aB {
		goto y
	}
	*I(p.Add(a, u(y))) = x
	if f != R {
		goto z
	}
	z = x
	V = 0
f:
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))))
	if f == c {
		X = z
		goto A
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(f))+8)) = D
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if c != a4 {
		goto B
	}
	*I(p.Add(a, u(D))) = f
C:
	aC = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 8, 4))) = f
	*I(p.Add(a, u(f))) = aC
	W = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(f))+4)) = W
	if W == 0 {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4))) = f
D:
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	*B(p.Add(a, v(u(f))+12)) = b(a5)
	if z == c {
		goto E
	}
	aD = z
F:
	X = aD
A:
	if X == 0 {
		goto d
	}
	if a3&1 == 0 {
		goto d
	}
	if aA == 0 {
		goto G
	}
	o = X
	h = V
H:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	d = *I(p.Add(a, v(u(h))+8))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == q {
		goto I
	}
	if aE&1 != 0 {
		Z = o
		e = h
		goto J
	}
	a6 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a6)
	aF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aF)
	r = *I(p.Add(a, v(u(d))+4))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(d))+4)) = Y
	if Y == aF {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4))) = d
K:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = E
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a7 {
		goto L
	}
	*I(p.Add(a, u(E))) = r
M:
	*I(p.Add(a, u(r))) = d
	*I(p.Add(a, v(u(d))+8)) = r
	aG = *I(p.Add(a, u(h)))
	if o == aG {
		goto N
	}
	aH = o
O:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	Z = aH
	e = a8
J:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if j == 0 {
		goto P
	}
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if a9 != 1 {
		goto Q
	}
P:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if aa == 0 {
		goto R
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if ba != 1 {
		aI = aa
		goto g
	}
R:
	bb = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(bb)
	F = *I(p.Add(a, v(u(e))+8))
	if F == Z {
		goto S
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 1))))
	if bc != 0 {
		aQ = Z
		ai = F
		goto h
	}
S:
	bd = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 1))) = b(bd)
a:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 8, 4)))
	bB = m.T0[bA].(func(*base.Module, i) i)(m, ar)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto c
	}
	Fn9058(m, c)
	a = m.M
b:
	return
c:
	return
n:
	c = an
	goto o
p:
	ap = 4
	goto q
r:
	Q = as
T:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if at != 0 {
		Q = at
		goto T
	}
	au = Q
	goto t
e:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4))) = az
	f = T
	x = U
	y = az
	aA = 0
	goto x
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = x
	z = R
	V = aB
	goto f
z:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	z = R
	V = a2
	goto f
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = f
	goto C
E:
	aD = f
	goto F
i:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 1))) = b(bx)
	aU = 1
	*B(p.Add(a, v(u(n))+12)) = b(aU)
	t = *I(p.Add(a, u(n)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, u(n))) = ak
	*B(p.Add(a, base.MemoryEA(m, v(u(aT)), 12, 1))) = b(aU)
	if ak == 0 {
		goto U
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4))) = n
U:
	N = *I(p.Add(a, v(u(n))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4))) = N
	by = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if n != by {
		goto V
	}
	*I(p.Add(a, u(N))) = t
W:
	*I(p.Add(a, v(u(n))+8)) = t
	*I(p.Add(a, v(u(t))+4)) = n
	goto a
j:
	aT = A
	aj = g
	goto i
d:
	goto a
G:
	bw = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 1))) = b(bw)
	goto d
h:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	if ai == bu {
		goto X
	}
	aS = 0
Y:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(aR+aS)), 0, 4)))
	o = aQ
	h = bv
	goto H
I:
	if aE&1 != 0 {
		ag = o
		g = h
		goto Z
	}
	bj = 1
	*B(p.Add(a, v(u(h))+12)) = b(bj)
	aM = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aM)
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	*I(p.Add(a, u(d))) = af
	if af == aM {
		goto aa
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4))) = d
aa:
	J = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = J
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if d != bk {
		goto ab
	}
	*I(p.Add(a, u(J))) = q
ac:
	*I(p.Add(a, v(u(q))+4)) = d
	*I(p.Add(a, v(u(d))+8)) = q
	aN = *I(p.Add(a, v(u(h))+4))
	if o == aN {
		goto ad
	}
	aO = o
ae:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	ag = aO
	g = bl
Z:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if A == 0 {
		goto af
	}
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 1))))
	if bm != 1 {
		goto j
	}
af:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if k == 0 {
		goto ag
	}
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	if bn != 1 {
		goto ah
	}
ag:
	bo = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))) = b(bo)
	K = *I(p.Add(a, v(u(g))+8))
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 1))))
	if bp != 1 {
		goto ai
	}
	if K != ag {
		aQ = ag
		ai = K
		goto h
	}
ai:
	bq = 1
	*B(p.Add(a, v(u(K))+12)) = b(bq)
	goto a
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = r
	goto M
N:
	aH = h
	goto O
k:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 12, 1))) = b(bh)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, v(u(l))+4))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, v(u(l))+4)) = ae
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if ae == 0 {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = l
aj:
	H = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = H
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if l != bi {
		goto ak
	}
	*I(p.Add(a, u(H))) = s
al:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, u(s))) = l
	goto a
l:
	bf = 1
	*B(p.Add(a, v(u(j))+12)) = b(bf)
	aJ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(aJ)
	ac = *I(p.Add(a, v(u(j))+4))
	*I(p.Add(a, u(e))) = ac
	if ac == aJ {
		goto am
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4))) = e
am:
	G = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(j))+8)) = G
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if e != bg {
		goto an
	}
	*I(p.Add(a, u(G))) = j
ao:
	*I(p.Add(a, v(u(e))+8)) = j
	*I(p.Add(a, v(u(j))+4)) = e
	aK = e
	ad = j
	goto k
g:
	aK = aI
	ad = e
	goto k
Q:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if ab == 0 {
		goto l
	}
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 1))))
	if be == 1 {
		goto l
	}
	aI = ab
	goto g
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = j
	goto ao
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = s
	goto al
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = q
	goto ac
ad:
	aO = h
	goto ae
ah:
	if A == 0 {
		goto ap
	}
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 1))))
	if br != 1 {
		goto j
	}
ap:
	bs = 1
	*B(p.Add(a, v(u(k))+12)) = b(bs)
	aP = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))) = b(aP)
	ah = *I(p.Add(a, u(k)))
	*I(p.Add(a, v(u(g))+4)) = ah
	if ah == aP {
		goto aq
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4))) = g
aq:
	L = *I(p.Add(a, v(u(g))+8))
	*I(p.Add(a, v(u(k))+8)) = L
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if g != bt {
		goto ar
	}
	*I(p.Add(a, u(L))) = k
as:
	*I(p.Add(a, v(u(g))+8)) = k
	*I(p.Add(a, u(k))) = g
	aT = g
	aj = k
	goto i
ar:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = k
	goto as
X:
	aS = 4
	goto Y
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = t
	goto W
}
func Fn47930(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y j
	_, _, _, _ = f, l, r, t
	d = m.G0
	c = d - 160
	m.G0 = c
	b = Fn23158(m, c+8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	f = Fn8127(m, b+8, x)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	Fn23159(m, l0, b+12, c+159)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	o = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < o {
		goto c
	}
	q = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, q)
	a = m.M
c:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	r = Fn8423(m, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn8075(m, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = c + 160
	return
b:
	k = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = Fn23160(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn49025(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, w, x, y, z, A, B, g, C, D, E, h, F, e, k i
	var d, l, G, n, b, o, H, f, K, q, L, N, O, c, P, Q i
	var R, r i
	var S j
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 100, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 22 {
		goto c
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 100, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 23 {
		r = 0
		goto d
	}
c:
	g = Fn48396(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	h = m.T0[E].(func(*base.Module, i) i)(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = l1 + 16
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1+12)), 4, 4)))
	if k == 0 {
		goto b
	}
	d = k
	l = e
e:
	G = Fn25398(m, d+16, h)
	a = m.M
	n = base.I32_extend8_s(G)
	if n < 0 {
		goto f
	}
	b = d
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(u(n)>>29)&4)), 0, 4)))
	if o != 0 {
		d = o
		l = b
		goto e
	}
	if b == e {
		goto b
	}
	H = Fn25398(m, h, b+16)
	a = m.M
	if -1 < base.I32_extend8_s(H) {
		f = b
		goto h
	}
b:
	f = e
h:
	if f != l1+16 {
		goto i
	}
	q = 0
j:
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 60, 4)))
	S = m.T0[N].(func(*base.Module, i) j)(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = Fn9013(m, 24, 9685386)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = S
	*J(p.Add(a, v(u(c))+4)) = 0
	*I(p.Add(a, u(c))) = 11027352
k:
	Q = Fn46155(m, l0+264, l1, q, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = Q
d:
	return r
a:
	return 0
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	q = K
	goto j
f:
	b = l
	goto g
}
func Fn49471(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, s, t, e, f, w, g, h, j, x, k, l, c, n, y i
	var z, A, d, B, C, D, o, E, q i
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if s != 0 {
		goto c
	}
	c = 1106029
a:
	n = Fn48434(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	d = m.T0[A].(func(*base.Module, i) i)(m, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	if D < 0 {
		goto d
	}
	o = d
e:
	*I(p.Add(a, u(b))) = o
	Fn52178(m, 3506, 0, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	q = 1
f:
	m.G0 = b + 16
	return q
c:
	t = *I(p.Add(a, v(u(l0))+64))
	e = i(*S(p.Add(a, v(u(l0))+71)))
	if e < 0 {
		goto g
	}
	f = e
h:
	if f == 0 {
		c = 1133516
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+76))
	g = i(*S(p.Add(a, v(u(l0))+83)))
	if g < 0 {
		goto i
	}
	h = g
j:
	if h != 0 {
		goto k
	}
	c = 1133616
	goto a
g:
	f = t
	goto h
k:
	j = 0
	x = *I(p.Add(a, v(u(l0))+88))
	k = i(*S(p.Add(a, v(u(l0))+95)))
	if k < j {
		goto l
	}
	l = k
m:
	if l != 0 {
		q = j
		goto f
	}
	c = 1133582
	goto a
i:
	h = w
	goto j
l:
	l = x
	goto m
b:
	return 0
d:
	o = C
	goto e
}
func Fn49989(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, w, x, y, z, A, B, g, C, D, E, h, F, e, k i
	var d, l, G, n, b, o, H, f, K, q, L, N, O, c, P, Q i
	var R, r i
	var S j
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 112, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 22 {
		goto c
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 112, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 23 {
		r = 0
		goto d
	}
c:
	g = Fn48485(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	h = m.T0[E].(func(*base.Module, i) i)(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = l1 + 16
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1+12)), 4, 4)))
	if k == 0 {
		goto b
	}
	d = k
	l = e
e:
	G = Fn25398(m, d+16, h)
	a = m.M
	n = base.I32_extend8_s(G)
	if n < 0 {
		goto f
	}
	b = d
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(u(n)>>29)&4)), 0, 4)))
	if o != 0 {
		d = o
		l = b
		goto e
	}
	if b == e {
		goto b
	}
	H = Fn25398(m, h, b+16)
	a = m.M
	if -1 < base.I32_extend8_s(H) {
		f = b
		goto h
	}
b:
	f = e
h:
	if f != l1+16 {
		goto i
	}
	q = 0
j:
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 60, 4)))
	S = m.T0[N].(func(*base.Module, i) j)(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = Fn9013(m, 24, 9685386)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = S
	*J(p.Add(a, v(u(c))+4)) = 0
	*I(p.Add(a, u(c))) = 11027352
k:
	Q = Fn46160(m, l0+100, l1, q, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = Q
d:
	return r
a:
	return 0
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	q = K
	goto j
f:
	b = l
	goto g
}
func Fn50589(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, k, l, n, o, c, q, r, s, d, t, w, e, x i
	var y, z, f, A i
	var B, C, D, E j
	_ = t
	g = m.G0
	b = g - 1072
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 60, 4)))
	B = m.T0[k].(func(*base.Module, i) j)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 68, 4)))
	c = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = B
	if s < 0 {
		goto b
	}
	d = c
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	t = Fn9424(m, b+48, 46683, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = Fn11138(m, b+36, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < y {
		goto d
	}
	z = *I(p.Add(a, u(l1)))
	Fn9058(m, z)
	a = m.M
d:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(l1))) = E
	f = 8
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 4))) = A
	m.G0 = b + 1072
	return
a:
	return
b:
	d = r
	goto c
}
func Fn51272(m *base.Module, l0 int32) {
	a := m.M
	var b, h, j, k, l, n, o, c, q, r, s, t, w, x, y, z i
	var A, C, d, D, E, F, e, G, H, J, K, L, N, O, f, P i
	var Q, R, g, S, T, U, V, W i
	b = Fn48549(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn47144(m, l0, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = Fn48507(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn47144(m, l0, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn49042(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn49866(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn49488(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn50146(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = Fn46598(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+-60)), 0, 4)))
	e = d + F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn47144(m, l0, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818900, 1))))
	if N != 0 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18385916, 4)))
	if u(O) < 80016 {
		goto c
	}
b:
	f = Fn48356(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+-60)), 0, 4)))
	g = f + R
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn47144(m, l0, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	return
a:
	return
}
func Fn51321(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, d, c, k, l, n, f, o, g i
	var e j
	h = m.G0
	d = h - 16
	m.G0 = d
	c = Fn52206(m, 96, 16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	g = 0
d:
	m.G0 = d + 16
	return g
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
a:
	return 0
c:
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = e
	*J(p.Add(a, v(u(c))+8)) = -1
	n = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(n)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 8))) = e
	*I(p.Add(a, v(u(c))+36)) = 2
	*I(p.Add(a, v(u(c))+32)) = 11061292
	*I(p.Add(a, u(c))) = 11061100
	*J(p.Add(a, v(u(c))+40)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = l0
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+76)), 0, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 1))) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = c
	Fn46134(m, l0+412, d+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = c + 32
	goto d
}
func Fn52059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, b, j, k, l, n, o, f, d, q, r, s, t, w, x, y i
	var z, e, A, c, g i
	_ = q
	h = m.G0
	b = h - 16
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	n = Fn52060(m, l0, l1, l2, j, k, l, b+4, l4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	f = l5 & 1
	if f == 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	q = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l3, i(0), 4))), u(d))
	r = *I(p.Add(a, v(u(b))+4))
	s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4))), base.Ui32(d), base.Ui32(l3)))
	if d == s {
		goto d
	}
	t = *I(p.Add(a, v(u(l3))+4))
	w = *I(p.Add(a, v(u(l3))+8))
	x = *I(p.Add(a, v(u(l3))+12))
	y = Fn52060(m, l0, l1, l2, t, w, x, b+4, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	if y == 0 {
		goto a
	}
c:
	e = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l4, i(0), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l4, i(4), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l4, i(8), 4))), u(e))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	g = A
e:
	m.G0 = b + 16
	return g
b:
	return 0
d:
	c = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l4, i(0), 4))), u(c))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l4, i(4), 4))), u(c))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l4, i(8), 4))), u(c))
	g = c
	goto e
}
func Fn52233(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, c, n, z, A, C, e, D, o, d, E, q, F, g, j, l i
	var r, s, G, H, J, K, f, t, L, w, N, O, x, h i
	_, _ = D, H
	y = m.G0
	c = y - 144
	m.G0 = c
	n = Fn9212(m, l1, l0, 511)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if -1 < n {
		goto e
	}
	A = m.G1
	C = m.G4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+496)), 0, 4))) = e
	if e != 28 {
		goto f
	}
	D = Fn9465(m, l0, l1)
	a = m.M
	h = 1
a:
	m.G0 = c + 144
	return h
e:
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+n)), 0, 1))) = b(x)
	h = x
	goto a
b:
	return 0
f:
	o = -1
	if l2&16 == 0 {
		h = o
		goto a
	}
	d = c + 16
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(E)
	q = e + -120
	if 89 < u(q) {
		goto g
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(q<<2)), 11141184, 4)))
	g = d
	j = F
	l = 127
h:
	if l == 0 {
		goto i
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(r)
	s = 1
	if r != 0 {
		g = g + s
		j = j + s
		l = l + -1
		goto h
	}
c:
	J = i(*B(p.Add(a, u(d))))
	if J == 0 {
		goto j
	}
	K = Fn9471(m, d, 276951)
	a = m.M
	if K != 0 {
		goto d
	}
j:
	f = 0
k:
	t = d + f
	if 127 == f {
		goto l
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[30]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(L)
	w = f + 1
	if w != 14 {
		f = w
		goto k
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	*I(p.Add(a, v(u(c))+4)) = e
	*I(p.Add(a, u(c))) = l1
	Fn52178(m, 24, 0, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	h = o
	goto a
g:
	H = Fn9475(m, e, d, 128)
	a = m.M
	goto c
i:
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(G)
	goto c
l:
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(N)
	goto d
}
func Fn52316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, k, b, g, c, l, d, x, n, o, q, r, f, h, s, j i
	var t, y, z, w i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(k+l3)), 0, 4)))
	g = l0 + 4
	if b != g {
		goto a
	}
	c = e + -4
	l = k
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == b {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d+l3)), 0, 4)))
	if l == x {
		c = c + -4
		l = d
		goto b
	}
	w = 0
	*I(p.Add(a, u(l1))) = c + w
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4)))
	if n == w {
		goto d
	}
	return d + n
c:
	*I(p.Add(a, u(l1))) = c
	return 0
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	return z
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = b
	o = e + 4
	*I(p.Add(a, u(l1))) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b+l2)), 0, 4)))
	if q == g {
		j = b
		goto e
	}
	r = o
	f = q
f:
	h = r + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f+l2)), 0, 4)))
	if s != g {
		r = h
		f = s
		goto f
	}
	*I(p.Add(a, u(l1))) = h
	j = f
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4)))
	if t != 0 {
		return j + t
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	return y
}
func Fn52841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, e, o, f, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _ = n, q, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	d = Fn15420(m, l0+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
	Fn53252(m, b+4, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = b + 4
d:
	o = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto e
	}
	f = c
f:
	q = Fn9639(m, d, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	B = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn15421(m, d)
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
g:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
c:
	e = l
	goto d
e:
	f = o
	goto f
}
func Fn53089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, e, o, f, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _ = n, q, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	d = Fn15420(m, l0+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
	Fn53186(m, b+4, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = b + 4
d:
	o = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto e
	}
	f = c
f:
	q = Fn9639(m, d, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	B = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn15421(m, d)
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
g:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
c:
	e = l
	goto d
e:
	f = o
	goto f
}
func Fn53202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, e, o, f, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _ = n, q, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	d = Fn15420(m, l0+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
	Fn53206(m, b+4, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = b + 4
d:
	o = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto e
	}
	f = c
f:
	q = Fn9639(m, d, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	B = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn15421(m, d)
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
g:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
c:
	e = l
	goto d
e:
	f = o
	goto f
}
func Fn53203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, e, o, f, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _ = n, q, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	d = Fn15420(m, l0+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
	Fn53208(m, b+4, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = b + 4
d:
	o = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto e
	}
	f = c
f:
	q = Fn9639(m, d, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	B = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn15421(m, d)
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
g:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
c:
	e = l
	goto d
e:
	f = o
	goto f
}
func Fn53220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, e, c, h, f, k, l, n, o, q, r, s, t, w, x i
	var y, z, d, A, B, C, D, E, F, G, H i
	var J, K j
	_, _, _, _, _, _, _ = k, n, r, t, B, E, G
	g = m.G0
	b = g - 160
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	c = Fn52838(m, b+8, 3, 13080)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11150376
	f = c + 4
	k = Fn9639(m, f, 1515974, 34)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = Fn8123(m, f, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	t = Fn59015(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	y = Fn57336(m, x, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	d = Fn52838(m, b+8, 1, 13081)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150416
	B = Fn9639(m, d+4, 1116689, 75)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	G = Fn59015(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	m.G0 = b + 160
	return
a:
	return
b:
	q = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	r = Fn59015(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
d:
	D = i(m.ExcTag)
	K = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto a
}
func Fn53229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, e, o, f, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _ = n, q, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	d = Fn15420(m, l0+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
	Fn53230(m, b+4, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = b + 4
d:
	o = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto e
	}
	f = c
f:
	q = Fn9639(m, d, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	B = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn15421(m, d)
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
g:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
c:
	e = l
	goto d
e:
	f = o
	goto f
}
func Fn53320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, c, f, C, g, D, k, E, d, l, F, n, o, q, r, G i
	var s, e, t, K, L, N, w, x, y, z, O, P i
	var Q j
	A = m.G0
	c = A - 32
	m.G0 = c
	f = Fn53374(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 3538
	*I(p.Add(a, v(u(c))+24)) = 509650
	Q = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = Q
	g = f + 128
	Fn58611(m, g, 0, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = Fn53755(m, l4, 8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = 128
	d = c + 24
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+30)), 0, 1))))
	n = i(u(l)>>6) & 15
	if n != 0 {
		goto b
	}
	o = 16384
c:
	q = o & 130560
	r = F<<16&-131072 | q
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = i(u(l)>>1) & 15
	if s != 0 {
		goto d
	}
	e = r & 16645632
	t = q
e:
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))) = h(e)
	K = i(u(e) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+30)), 0, 1))) = b(K)
	*I(p.Add(a, u(d))) = t | G&-131072
	L = Fn53296(m, l0, l1, d, l4, c+20)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(c))+20))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 184, 4)))
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 2))))
	z = 8
	if (y<<(uint(z)%32)|i(u(y)>>(uint(z)%32)))&65535 == 3 {
		goto f
	}
	Fn53495(m, w, x, 3, l4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	*I(p.Add(a, v(u(c))+16)) = l2
	*I(p.Add(a, v(u(c))+12)) = l1
	Fn53321(m, L, c+12, d, l3, l4)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		m.G0 = c + 32
		return
	}
a:
	return
b:
	o = i(512) << (uint(n) % 32)
	goto c
d:
	e = r | 131072
	t = i(512) << (uint(s) % 32) & 130048
	goto e
}
func Fn53384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, e, o, f, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _ = n, q, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	d = Fn15420(m, l0+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
	Fn53625(m, b+4, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = b + 4
d:
	o = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto e
	}
	f = c
f:
	q = Fn9639(m, d, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	B = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn15421(m, d)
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
g:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
c:
	e = l
	goto d
e:
	f = o
	goto f
}
func Fn53425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, e, o, f, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _ = n, q, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	d = Fn15420(m, l0+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
	Fn53628(m, b+4, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = b + 4
d:
	o = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto e
	}
	f = c
f:
	q = Fn9639(m, d, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	B = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn15421(m, d)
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
g:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
c:
	e = l
	goto d
e:
	f = o
	goto f
}
func Fn53430(m *base.Module, l0 int32) {
	a := m.M
	var e, b, s, d, t, f, g, j, l, w, n, o, q, r, h, c i
	var x, y, z, A, B, C, D, E, F i
	_ = E
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if 50799999 < u(b+50800016) {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	h = s + b&3<<2 + 256
a:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn53366(m, c, 4051)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	*I(p.Add(a, v(u(l0))+124)) = y + -1
	z = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(88), 4))), u(z))
	A = base.AtomicLoad32_8u(m, c, i(116))
	if A != 1 {
		goto d
	}
	B = 0
	base.AtomicStore32_8(m, c, i(116), B)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	Fn57688(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[31])) = F + 1
d:
	return
c:
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if d == 0 {
		t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		h = t + b&63<<2
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	g = *I(p.Add(a, u(d)))
	if f != g {
		goto e
	}
	n = 0
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = 2
	if n != 0 {
		goto g
	}
	r = o + b&63<<(uint(q)%32)
h:
	h = r
	goto a
e:
	j = Fn9494(m, g, b, (f-g)>>2)
	a = m.M
	if j != 0 {
		goto i
	}
	l = f
j:
	w = *I(p.Add(a, v(u(d))+4))
	n = base.B2i32(l != w)
	goto f
i:
	l = j
	goto j
g:
	r = o + b&3<<(uint(q)%32) + 256
	goto h
b:
	return
}
func Fn53456(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, a, c, g, d, h, j, k, l, e, n, o, q i
	_, _ = j, o
	f = m.G0
	a = f - 320
	m.G0 = a
	c = Fn53453(m, l0, 0)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 10 {
		goto b
	}
	if c == 44 {
		goto c
	}
	if c != 100 {
		goto d
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 164, 4))) = l0
	*I(p.Add(b, v(u(a))+160)) = 213806
	d = Fn53457(m, a+168, 2, 12116, a+164, a+160)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150336
	j = Fn59015(m, d)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = a + 320
	return c
a:
	return 0
c:
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 164, 4))) = l0
	*I(p.Add(b, v(u(a))+160)) = 444936
	e = Fn53457(m, a+8, 2, 12117, a+164, a+160)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150336
	o = Fn59015(m, e)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
d:
	Fn58989(m, 0, 512239, 4821)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, c, d, k, e, l, n, b, o, q, r, f, g, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, J i
	var K j
	_, _, _, _, _, _, _, _ = l, q, s, w, y, A, D, F
	h = m.G0
	c = h - 160
	m.G0 = c
	d = Fn52838(m, c+8, 3, 12159)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150376
	e = d + 4
	l = Fn9639(m, e, 1525873, 23)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = Fn59032(m, e, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn9639(m, b, 1522062, 6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 2))))
	g = 8
	s = Fn8115(m, b, (f<<(uint(g)%32)|i(u(f)>>(uint(g)%32)))&65535)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn9639(m, b, 1516141, 4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn8123(m, b, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn9639(m, b, 1409169, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	F = Fn59015(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	Fn57541(m, l1+24, l2, 2, l3)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		m.G0 = c + 160
		return
	}
b:
	return
a:
	C = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = Fn59015(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto b
}
func Fn53515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, e, o, f, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _ = n, q, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	d = Fn15420(m, l0+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
	Fn53632(m, b+4, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = b + 4
d:
	o = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto e
	}
	f = c
f:
	q = Fn9639(m, d, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	B = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn15421(m, d)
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
g:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
c:
	e = l
	goto d
e:
	f = o
	goto f
}
func Fn53531(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, k, l, n, d, o, q, r, s, t, c, e, w, f, x i
	var y, z, A, C, D, g, E, F i
	var G j
	h = m.G0
	b = h - 32
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if n < 0 {
		goto c
	}
	d = l1
d:
	o = Fn57587(m, d, b+24, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if r != 6 {
		goto b
	}
	Fn53537(m, b+12, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if c < 0 {
		goto e
	}
	e = c
f:
	if e == 0 {
		g = c
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	f = b + 12
	Fn20455(m, b+24, w, f, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto h
	}
	D = i(*B(p.Add(a, v(u(b))+23)))
	g = D
g:
	if -1 < base.I32_extend8_s(g) {
		goto b
	}
	E = *I(p.Add(a, v(u(b))+12))
	F = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, E, F&2147483647)
	a = m.M
b:
	m.G0 = b + 32
	return
c:
	d = l
	goto d
a:
	return
e:
	e = t
	goto f
h:
	y = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < z {
		goto i
	}
	A = *I(p.Add(a, v(u(b))+12))
	C = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, A, C&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
}
func Fn53779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, e, o, f, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _ = n, q, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	d = Fn15420(m, l0+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
	Fn53806(m, b+4, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = b + 4
d:
	o = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto e
	}
	f = c
f:
	q = Fn9639(m, d, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	B = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn15421(m, d)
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
g:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
c:
	e = l
	goto d
e:
	f = o
	goto f
}
func Fn53803(m *base.Module, l0 int32, l1 int64) {
	var e u
	a := m.M
	var O, b, P, f, c, Q, w, R, x, S, d, T, W, g, y, X i
	var h, k, l, n, o, z, A, q, Y, Z, C, D, E i
	var aa, ab, F, r, G, ac, H, K, L, ad, ae, N, s, t, af, ag j
	_, _, _, _, _, _ = aa, ab, ad, ae, af, ag
	O = m.G0
	b = O - 16
	m.G0 = b
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = P
f:
	f = b + 4
	c = b + 12
	Q = m.G1
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn53267(m)
	a = m.M
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+508)), 0, 1))))
	x = w + R<<6
	S = 64
	aa = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, x, i(64), 8))), base.Ui64(j(1))))
	d = x + S
	T = base.AtomicLoad32_8u(m, w, i(8))
	if T != 1 {
		goto g
	}
	ab = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, d, i(0), 8))), base.Ui64(j(1))))
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4)))))
	*I(p.Add(a, u(c))) = W
	goto c
a:
	m.G0 = b + 16
	return
h:
	E = *I(p.Add(a, v(u(b))+4))
	if E == 0 {
		goto a
	}
	ag = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, E, i(0), 8))), base.Ui64(j(1))))
	goto a
d:
	q = *I(p.Add(a, v(u(b))+8))
	if q == 0 {
		goto h
	}
	N = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, q, i(8), 8)))))
	if N == 9223372036854775805 {
		goto b
	}
	s = N
i:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	t = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, q, i(8), 8))), base.Ui64(s), base.Ui64(j(9223372036854775806))))
	if t != s {
		goto j
	}
	C = 0
k:
	D = *I(p.Add(a, v(u(b))+4))
	if D == 0 {
		goto l
	}
	af = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, D, i(0), 8))), base.Ui64(j(1))))
l:
	if C != 0 {
		goto f
	}
	goto a
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = z
	*I(p.Add(a, u(f))) = d
	goto d
n:
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = 0
	ae = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, d, i(0), 8))), base.Ui64(j(1))))
	goto d
g:
	g = *I(p.Add(a, u(c)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	X = *I(p.Add(a, u(g)))
	F = 0
	h = 14870720
	r = F
	G = F
o:
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(h+base.I32_wrap_i64(j(v(l1)>>(uint(r)%64)))&255<<6)), 0, 8)))
	H = ac ^ G
	K = r + 8
	if K != 64 {
		h = h + 8
		r = K
		G = H
		goto o
	}
	k = y + -1
	l = k & base.I32_wrap_i64(H)
	if u(l+y) <= u(l) {
		goto e
	}
	n = l
	o = k
p:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	z = X + n&k<<4
	L = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, z, i(0), 8)))))
	if L == l1 {
		goto m
	}
	if 18446744073709551613 < v(L) {
		goto e
	}
	if o != 0 {
		n = n + 1
		o = o + -1
		goto p
	}
e:
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(12), 4)))))
	*I(p.Add(a, u(c))) = A
	if A == 0 {
		goto n
	}
	ad = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, d, i(0), 8))), base.Ui64(j(1))))
	goto c
b:
	Y = *I(p.Add(a, v(u(b))+12))
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Y, i(12), 4)))))
	*I(p.Add(a, v(u(b))+12)) = Z
	C = 1
	goto k
j:
	if t != 9223372036854775805 {
		s = t
		goto i
	}
	goto b
	goto b
}
func Fn53949(m *base.Module, l0 int32) {
	a := m.M
	var t, b, e, o, f, w, x, g, h, q, j, y, z, k, c, d i
	var A, B, l, r, C, n, s, D, E i
	_, _ = w, y
	t = m.G0
	b = t - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	if l0 == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if e == 0 {
		g = l0
		goto c
	}
	o = e + 188
	f = Fn53955(m, o, b+12)
	a = m.M
	if f != e+192 {
		goto d
	}
e:
	x = *I(p.Add(a, v(u(b))+12))
	g = x
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	if h == 0 {
		k = g
		goto f
	}
	q = h + 176
	j = Fn53955(m, q, b+12)
	a = m.M
	if j != h+180 {
		goto g
	}
h:
	z = *I(p.Add(a, v(u(b))+12))
	k = z
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 52, 4)))
	if c == 0 {
		goto i
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if d == 0 {
		goto j
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn53930(m, c, A)
	a = m.M
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn53930(m, c, B)
	a = m.M
	Fn9058(m, d)
	a = m.M
j:
	Fn9058(m, c)
	a = m.M
i:
	l = *I(p.Add(a, u(k)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	Fn59059(m, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if r == 0 {
		goto k
	}
	n = r
l:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	Fn59057(m, l, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if s != 0 {
		n = s
		goto l
	}
k:
	m.G0 = b + 16
	return
b:
	Fn58989(m, 292344, 505635, 3461)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	w = Fn53928(m, o, f)
	a = m.M
	Fn9058(m, f)
	a = m.M
	goto e
g:
	y = Fn53928(m, q, j)
	a = m.M
	Fn9058(m, j)
	a = m.M
	goto h
a:
	return
}
func Fn54183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var g, b, h, d, f, l, n, o, q, c, r, s, t, w, x, y i
	var z, A, C, D, e i
	var E j
	_ = x
	g = m.G0
	b = g - 16
	m.G0 = b
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 1443, 1))))
	d = h & 4
	f = Fn54181(m, l3, l4, l2, d, l6)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f != 10 {
		e = f
		goto b
	}
	if l6 != 0 {
		goto c
	}
	n = Fn54184(m, l0, l1, l2, l3, l7, d, l8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
b:
	m.G0 = b + 16
	return e
a:
	return 0
c:
	q = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(q))
	r = base.AtomicLoad32_8u(m, c, i(28))
	if r != 1 {
		goto d
	}
	s = 0
	base.AtomicStore32_8(m, c, i(28), s)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57688(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[31])) = y + 1
d:
	z = Fn54184(m, l0, l1, l2, l3, l7, d, l8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 4493
	*I(p.Add(a, v(u(b))+8)) = 517148
	E = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = E
	C = *I(p.Add(a, k[32]))
	Fn52839(m, C, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = z
	goto b
}
func Fn54200(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, d, a, h, c, k, l, n, e, o, q, r, s, f, t, w i
	var x i
	var y j
	g = m.G0
	d = 32
	a = g - d
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4))) = 11153908
	*I(p.Add(b, v(u(a))+16)) = 23171
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l0
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if h&d != 0 {
		goto b
	}
	c = 767
c:
	*I(p.Add(b, v(u(a))+24)) = c
	*I(p.Add(b, v(u(a))+12)) = a + 24
	*I(p.Add(b, v(u(a))+8)) = a + 28
	Fn54149(m, l1, c, a+8)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	s = *I(p.Add(b, v(u(a))+20))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	if f == 0 {
		goto e
	}
	t = *I(p.Add(b, v(u(a))+8))
	m.T0[f].(func(*base.Module, i))(m, t)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
e:
	m.G0 = a + 32
	return
b:
	c = 3072
	goto c
d:
	l = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	n = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(n)), 4, 4)))
	if e == 0 {
		goto g
	}
	o = *I(p.Add(b, v(u(a))+8))
	m.T0[e].(func(*base.Module, i))(m, o)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
g:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
a:
	return
h:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54205(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, d, n, o, q, r, e, f, s, g, h, t, c, w i
	_ = o
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 4)))
	d = 0
b:
	if d == 0 {
		goto c
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+l&1+-6)), 0, 1))))
	if n&32 == 0 {
		goto d
	}
c:
	o = Fn54206(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = (r + -1) & e
	switch f + -99 {
	case 0, 2:
		goto e
	default:
	}
	if f&-5 != 112 {
		d = e
		goto b
	}
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	Fn9058(m, s)
	a = m.M
	g = 0
	*I(p.Add(a, v(u(l0))+140)) = g
	h = *I(p.Add(a, v(u(l0))+76))
	if h == g {
		goto f
	}
	Fn54401(m, h, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+76)) = 0
f:
	c = 0
	*I(p.Add(a, v(u(l0))+96)) = c
	*I(p.Add(a, v(u(l0))+16)) = c
	*I(p.Add(a, v(u(l0))+8)) = c
	*B(p.Add(a, v(u(l0))+92)) = b(c)
	*I(p.Add(a, v(u(l0))+136)) = c
	*I(p.Add(a, v(u(l0))+128)) = c
	*I(p.Add(a, v(u(l0))+88)) = 8
	return c
d:
	Fn54330(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return d
	}
a:
	return 0
}
func Fn54372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32) {
	a := m.M
	var n, o, c, q, r, s, t, d, w, x, g, e, f, y, j, k i
	var z, A, l, C i
	n = l0
	o = m.G0
	c = o - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	q = Fn57547(m, l6, l1, l2, 70, 280, c+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(c))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(n)
	t = *I(p.Add(a, v(u(c))+12))
	d = t + 1
	*I(p.Add(a, v(u(c))+12)) = d
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 1))))
	if w&64 == 0 {
		goto c
	}
	x = Fn58427(m, l2, l4, l5, d, l6)
	a = m.M
	f = x
d:
	*I(p.Add(a, v(u(c))+12)) = f
	y = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	j = (y + -1) & l1
	k = 8
	z = j<<(uint(k)%32) | i(u(j&65280)>>(uint(k)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))) = h(z)
	A = *I(p.Add(a, v(u(c))+12))
	l = A + 2
	*I(p.Add(a, v(u(c))+12)) = l
	Fn58429(m, l2, l3, l, l6)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
a:
	return
c:
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(g)
	e = *I(p.Add(a, v(u(c))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e+9)), 0, 4))) = g
	f = e + 13
	goto d
}
func Fn54523(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, n, o, y, z, e, f, q, A, r, s, b, t, g, w, h i
	var B, C, k, l, c, D, x i
	var E, F j
	_ = D
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	E = j(*U(p.Add(a, v(u(d))+28)))
	if v(base.I64_extend_i32_u(n)+8) <= v(E) {
		e = d
		f = n
		goto c
	}
	o = Fn59052(m, l1, 8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	e = o
	f = z
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4))) = f + 8
	q = e + f
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = q
	A = *I(p.Add(a, v(u(l0))+12))
	if l2 != 0 {
		goto d
	}
	r = A
e:
	s = 7
	b = i(u(r+s) >> 3)
	t = (b + s) & 1073741816
	g = *I(p.Add(a, v(u(l1))+20))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	F = j(*U(p.Add(a, v(u(g))+28)))
	if v(base.I64_extend_i32_u(t)+base.I64_extend_i32_u(w)) <= v(F) {
		k = w
		l = g
		goto b
	}
	h = Fn59052(m, l1, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if h != 0 {
		goto f
	}
	c = 0
g:
	D = base.B2i32(b == 0)
	if b == 0 {
		goto h
	}
	base.MemoryFill(m, c, i(0), b)
h:
	x = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = b
	*I(p.Add(a, u(x))) = c
	if b == 0 {
		goto i
	}
	base.MemoryFill(m, c, i(255), b)
i:
	return
a:
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4))) = k + t
	c = l + k
	goto g
d:
	r = l2
	goto e
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	k = C
	l = h
	goto b
}
func Fn54698(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, X, e, d, f, Y, k, E, F, l, Z, n, G, H, o, aa i
	var q, J, K, L, r, ab, N, g, b, c, ac, s, x, ad, O, P i
	var Q, y, z, t, h, j, w, R, ae, S, A, af, ag, C, T, U i
	var ah, ai, V, W, aj, ak, al i
	D = 0
	X = m.G0
	e = X - 64
	m.G0 = e
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = Fn9478(m, d)
	a = m.M
	if d&3 == D {
		goto e
	}
	if f == 0 {
		goto e
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if Y != 47 {
		goto g
	}
	h = d
	j = f
b:
	w = h
	R = j
h:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if ae != 47 {
		goto i
	}
	A = w
j:
	af = Fn54697(m, l0, e+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	if A != 0 {
		goto k
	}
	C = 0
l:
	T = af + C
	U = Fn9055(m, T+5)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	ai = *I(p.Add(a, u(l0)))
	if l1 != 0 {
		goto m
	}
	V = 545087
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = V
	*I(p.Add(a, v(u(e))+4)) = ai
	*I(p.Add(a, u(e))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = e + 16
	W = Fn9424(m, U, 172623, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	if W <= 0 {
		goto o
	}
	if W != T+4 {
		goto p
	}
	m.G0 = e + 64
	return U
d:
	A = 0
	goto j
a:
	if g == 0 {
		goto d
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if ac == 47 {
		z = b
		t = c
		goto f
	}
	if u(c) < 4 {
		z = b
		t = c
		goto f
	}
	s = b
	x = c
q:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	O = ad ^ 791621423
	P = -2139062144
	if (16843008-O|O)&P != P {
		h = s
		j = x
		goto b
	}
	Q = s + 4
	y = x + -4
	if 3 < u(y) {
		s = Q
		x = y
		goto q
	}
	z = Q
	t = y
f:
	if t == 0 {
		goto d
	}
	h = z
	j = t
	goto b
e:
	g = base.B2i32(f != D)
	b = d
	c = f
	goto a
g:
	k = f + -1
	E = 0
	F = base.B2i32(k != E)
	l = d + 1
	if l&3 == E {
		g = F
		b = l
		c = k
		goto a
	}
	if k == 0 {
		g = F
		b = l
		c = k
		goto a
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if Z == 47 {
		h = l
		j = k
		goto b
	}
	n = f + -2
	G = 0
	H = base.B2i32(n != G)
	o = d + 2
	if o&3 == G {
		g = H
		b = o
		c = n
		goto a
	}
	if n == 0 {
		g = H
		b = o
		c = n
		goto a
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if aa == 47 {
		h = o
		j = n
		goto b
	}
	q = f + -3
	J = 0
	K = base.B2i32(q != J)
	L = 3
	r = d + L
	if r&L == J {
		g = K
		b = r
		c = q
		goto a
	}
	if q == 0 {
		g = K
		b = r
		c = q
		goto a
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if ab == 47 {
		h = r
		j = q
		goto b
	}
	N = f + -4
	g = base.B2i32(N != 0)
	b = d + 4
	c = N
	goto a
i:
	S = R + -1
	if S != 0 {
		w = w + 1
		R = S
		goto h
	}
	goto d
c:
	return 0
k:
	C = A - d + 1
	goto l
m:
	V = 545292
	goto n
p:
	Fn58989(m, 1077025, 511730, 128)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn58989(m, 1083524, 511730, 127)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, d, l, n, o, c, e, q, r, s, t i
	var w, x, y j
	f = 0
	g = m.G0
	b = g - 384
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, 0, 11156544, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = h
	w = *J(p.Add(a, k[33]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = w
	x = *J(p.Add(a, k[34]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = x
	y = *J(p.Add(a, k[35]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 372, 4))) = b + 32
	if l2 == f {
		goto a
	}
	d = f
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = Fn52889(m, l, l1+d, l1+l2, b+372)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	c = n + d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 376, 4)))
	if e == 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+16)) = c - e
	q = *I(p.Add(a, v(u(b))+372))
	r = *I(p.Add(a, v(u(l0))+4))
	s = m.T0[r].(func(*base.Module, i, i, i, i) i)(m, l0, q, e, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if u(l2) <= u(c) {
		goto a
	}
	if s == 0 {
		d = c
		goto b
	}
a:
	m.G0 = b + 384
	return 0
c:
	return 0
d:
	if u(c) < u(l2) {
		d = c
		goto b
	}
	goto a
	goto a
}
func Fn54904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, e, o, f, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _ = n, q, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	d = Fn15420(m, l0+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
	Fn54913(m, b+4, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = b + 4
d:
	o = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto e
	}
	f = c
f:
	q = Fn9639(m, d, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	B = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn15421(m, d)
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
g:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
c:
	e = l
	goto d
e:
	f = o
	goto f
}
func Fn55531(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, o, q, d, e, c, r, f, b, s, t i
	var g, h, w, k, x, y j
	_ = s
	l = m.G0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 8))) = g
	*J(p.Add(a, v(u(l0))+48)) = g
	base.MemoryFill(m, l0, i(0), i(41))
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8))) = h
	n = Fn57687(m, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		q = i(m.ExcTag)
		w = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = l
		d = 24
		for {
			e = l0 + d
			c = *I(p.Add(a, base.MemoryEA(m, v(u(e+-12)), 0, 4)))
			if c == 0 {
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(e+-8)), 0, 4))) = c
				r = *I(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 4)))
				Fn9018(m, c, r-c)
				a = m.M
			}
			f = d + -12
			if f != 0 {
				d = f
				continue
			}
			break
			break
		}
		{
			m.ExcTag = u(q)
			m.ExcVals[0] = v(w)
			m.ExcPending = 1
		}
		return 0
	}
	*I(p.Add(a, v(u(l0))+56)) = n
	b = 0
	base.AtomicStore32_8(m, l0, i(86), b)
	k = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8))), v(k))
	s = 32
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(32), 8))), v(k))
	base.AtomicStore32_8(m, l0, i(40), b)
	x = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(32), 8)))))
	y = x + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(24), 8))), v(y))
	t = 1
	base.AtomicStore32_8(m, l0, i(87), t)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(80), 4))), u(b))
	base.AtomicStore32_8(m, l0, i(84), b)
	base.AtomicStore32_8(m, l0, i(85), b)
	return l0
}
func Fn55730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, R, d, S, A, s, T, t, V, C, e, W, X, Y, D, Z i
	var E, F, aa, G, o, q, H, c, r, ab, g, ac, J, ad, ae, af i
	var K, ag, ah, ai, aj, ak, al, am, L, f, an, h, ao, N, ap, aq i
	var O, ar, l, w, as, P, Q, at, au, av, x, y, z i
	var aw, ax j
	n = 0
	R = m.G0
	d = R - 16
	m.G0 = d
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = S
	A = d + 12
	s = d + 11
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(n)
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(64), 4)))))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if T != 3 {
		e = t
		goto d
	}
	if t != 0 {
		e = t
		goto d
	}
	V = m.G1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(V+384)), 0, 4)))
	*I(p.Add(a, u(A))) = C
	e = C
d:
	if e == 0 {
		o = n
		goto b
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 452, 1))))
	if W != 0 {
		o = n
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 5848, 4)))
	if X != 0 {
		o = n
		goto b
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6588, 1))))
	if Y&16 != 0 {
		goto e
	}
	D = i(*B(p.Add(a, v(u(e))+v(k[36]))))
	Z = i(*B(p.Add(a, v(u(e))+v(k[37]))))
	if Z == 0 {
		goto h
	}
	F = D
i:
	*B(p.Add(a, u(s))) = b(F)
	q = 0
j:
	H = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(H)
	c = *I(p.Add(a, v(u(d))+12))
	if l2 == H {
		goto k
	}
	r = d + 11
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if ab != 1 {
		f = 0
		goto a
	}
	g = 0
	*B(p.Add(a, u(r))) = b(g)
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 472, 4)))
	aw = Fn28422(m, ac)
	a = m.M
	if aw != 0 {
		f = g
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1024, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	if ad != 109 {
		goto l
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 932, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 40, 4)))
	if af == 3 {
		f = g
		goto a
	}
l:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 5844, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 204, 4)))
	if ag != 2 {
		goto f
	}
	ah = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18380632), 4)))))
	if 1 < u(ah+-1) {
		goto f
	}
	ai = 1
	*B(p.Add(a, u(r))) = b(ai)
f:
	if q == 0 {
		f = g
		goto a
	}
	aj = *I(p.Add(a, v(u(K))+204))
	if aj != 2 {
		f = g
		goto a
	}
	ak = *I(p.Add(a, v(u(c))+v(k[38])))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 204, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 6588, 4)))
	if al|am&4 == 0 {
		f = g
		goto a
	}
	L = 1
	*B(p.Add(a, u(r))) = b(L)
	f = L
a:
	an = i(*B(p.Add(a, v(u(d))+11)))
	y = f
	z = an
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 453, 1))) = b(y)
	m.G0 = d + 16
	return z & 1
b:
	q = o
	goto j
e:
	aa = 1
	*B(p.Add(a, u(s))) = b(aa)
	G = *I(p.Add(a, v(u(e))+v(k[39])))
	o = base.B2i32(G != 0) & base.B2i32(G != -2)
	goto b
h:
	E = 1
	if D&E == 0 {
		goto e
	}
	F = E
	goto i
k:
	if l3 == 0 {
		goto m
	}
	h = 0
	if q == h {
		l = h
		goto c
	}
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(64), 4)))))
	if ao != 3 {
		l = h
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 472, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if ap == -1 {
		goto n
	}
	ax = Fn28422(m, N)
	a = m.M
	if ax != 0 {
		l = h
		goto c
	}
n:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 5844, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 204, 4)))
	if O == 4 {
		l = h
		goto c
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 6588, 4)))
	l = base.B2i32(O|ar&4 != 0)
c:
	x = l
o:
	y = x
	z = x
	goto g
m:
	w = 0
	if c == w {
		P = w
		goto p
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6588, 1))))
	P = i(u(as&16) >> 4)
p:
	*B(p.Add(a, u(l4))) = b(P)
	Q = 0
	if q == Q {
		y = w
		z = Q
		goto g
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 5844, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 204, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 6588, 4)))
	x = base.B2i32(au|av&4 != 0)
	goto o
}
func Fn55942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, k, E, d, l, n, F, e, o, q, G, f, r, s, H, g i
	var t, w, I, h, x, y, J, j, z, A, K, C, D, L, N, O i
	c = l0 + l2
	switch l2 & 7 {
	default:
	case 1:
		C = l1
		D = c
		goto a
	case 2:
		j = l1
		z = c
		goto b
	case 3:
		h = l1
		x = c
		goto c
	case 4:
		g = l1
		t = c
		goto d
	case 5:
		f = l1
		r = c
		goto e
	case 6:
		e = l1
		o = c
		goto f
	case 7:
		d = l1
		l = c
		goto g
	}
	k = c + -1
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(E)
	d = l1 + 1
	l = k
g:
	n = l + -1
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(F)
	e = d + 1
	o = n
f:
	q = o + -1
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(G)
	f = e + 1
	r = q
e:
	s = r + -1
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(H)
	g = f + 1
	t = s
d:
	w = t + -1
	I = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(I)
	h = g + 1
	x = w
c:
	y = x + -1
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(J)
	j = h + 1
	z = y
b:
	A = z + -1
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(K)
	C = j + 1
	D = A
a:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(D+-1)), 0, 1))) = b(L)
	if l3 != 0 {
		goto h
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	O = N ^ 128
	*B(p.Add(a, u(l0))) = b(O)
h:
	return
}
func Fn55998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, f, d j
	var k, c, l, e i
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = g
	k = 0
	*I(p.Add(a, v(u(l0))+8)) = k
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = 9958364
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = g
	*I(p.Add(a, v(u(l0))+36)) = k
	*I(p.Add(a, v(u(l0))+32)) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = g
	base.MemoryFill(m, l0+80, i(0), i(36))
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+136)), 0, 4))) = c
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8))) = f
	*I(p.Add(a, v(u(l0))+280)) = 8
	*J(p.Add(a, v(u(l0))+272)) = 274877907008
	*B(p.Add(a, v(u(l0))+264)) = b(c)
	*I(p.Add(a, v(u(l0))+260)) = c
	*B(p.Add(a, v(u(l0))+257)) = b(c)
	*I(p.Add(a, v(u(l0))+248)) = c
	*I(p.Add(a, v(u(l0))+240)) = c
	*I(p.Add(a, v(u(l0))+220)) = c
	*J(p.Add(a, v(u(l0))+144)) = -4616189618054758400
	*J(p.Add(a, v(u(l0))+284)) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+292)), 0, 1))) = b(c)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 4))) = c
	*J(p.Add(a, v(u(l0))+392)) = f
	*I(p.Add(a, v(u(l0))+384)) = c
	*I(p.Add(a, v(u(l0))+368)) = c
	*J(p.Add(a, v(u(l0))+360)) = f
	*I(p.Add(a, v(u(l0))+304)) = 64
	base.MemoryFill(m, l0+312, i(0), i(44))
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 468, 4))) = l
	*B(p.Add(a, v(u(l0))+464)) = b(l)
	*J(p.Add(a, v(u(l0))+456)) = 2
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 664, 8))) = d
	*J(p.Add(a, v(u(l0))+628)) = d
	e = 0
	*H(p.Add(a, v(u(l0))+624)) = h(e)
	*I(p.Add(a, v(u(l0))+580)) = e
	*J(p.Add(a, v(u(l0))+572)) = d
	*I(p.Add(a, v(u(l0))+564)) = e
	*B(p.Add(a, v(u(l0))+548)) = b(e)
	*J(p.Add(a, v(u(l0))+540)) = 1095216660480
	*B(p.Add(a, v(u(l0))+536)) = b(e)
	*J(p.Add(a, v(u(l0))+504)) = d
	*J(p.Add(a, v(u(l0))+476)) = d
	*I(p.Add(a, u(l0))) = 11169988
	*I(p.Add(a, v(u(l0))+552)) = 11170788
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 684, 4))) = 11170936
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 728, 4))) = e
	*J(p.Add(a, v(u(l0))+720)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+672)), 0, 8))) = d
	*I(p.Add(a, v(u(l0))+556)) = l0
	*I(p.Add(a, v(u(l0))+472)) = l0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+700)), 0, 8))) = d
	*J(p.Add(a, v(u(l0))+692)) = d
	*J(p.Add(a, v(u(l0))+528)) = 40525816760861830
	*I(p.Add(a, v(u(l0))+512)) = e
	return l0
}
func Fn56238(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, e, b, q, r, s, t, l, f, n, g, c, w, x, y i
	var z, o, A, d, h i
	_, _ = s, y
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11171216
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if j == k {
		goto b
	}
	e = j
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if b == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
d:
	l = e + 4
	if l != k {
		e = l
		goto c
	}
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if f == n {
		d = f
		goto e
	}
	g = f
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if c == 0 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn9058(m, c)
	a = m.M
g:
	o = g + 4
	if o != n {
		g = o
		goto f
	}
	A = *I(p.Add(a, v(u(l0))+52))
	d = A
e:
	if d == 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+56)) = d
	Fn9058(m, d)
	a = m.M
h:
	h = *I(p.Add(a, v(u(l0))+40))
	if h == 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+44)) = h
	Fn9058(m, h)
	a = m.M
i:
	return l0
a:
	return 0
}
func Fn56726(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var q, d, r, e, f, g, h, k, l, s, t, c, n, o i
	q = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	d = q + -47
	if u(d) < 60 {
	} else {
		r = base.I32_div_u_s(d, i(60))
		e = base.I32_wrap_i64(j(v(l1) >> 8))
		f = base.I32_wrap_i64(j(v(l1) >> 16))
		g = base.I32_wrap_i64(j(v(l1) >> 24))
		h = base.I32_wrap_i64(j(v(l1) >> 32))
		k = base.I32_wrap_i64(j(v(l1) >> 40))
		l = base.I32_wrap_i64(l1)
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 184, 4)))
		c = t
		n = r
		for {
			*B(p.Add(a, base.MemoryEA(m, v(u(c+78)), 0, 1))) = b(l)
			*B(p.Add(a, base.MemoryEA(m, v(u(c+77)), 0, 1))) = b(e)
			*B(p.Add(a, base.MemoryEA(m, v(u(c+76)), 0, 1))) = b(f)
			*B(p.Add(a, base.MemoryEA(m, v(u(c+75)), 0, 1))) = b(g)
			*B(p.Add(a, base.MemoryEA(m, v(u(c+74)), 0, 1))) = b(h)
			*B(p.Add(a, base.MemoryEA(m, v(u(c+73)), 0, 1))) = b(k)
			*B(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 1))) = b(l)
			*B(p.Add(a, base.MemoryEA(m, v(u(c+71)), 0, 1))) = b(e)
			*B(p.Add(a, base.MemoryEA(m, v(u(c+70)), 0, 1))) = b(f)
			*B(p.Add(a, base.MemoryEA(m, v(u(c+69)), 0, 1))) = b(g)
			*B(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 1))) = b(h)
			*B(p.Add(a, base.MemoryEA(m, v(u(c+67)), 0, 1))) = b(k)
			o = n + -1
			if o != 0 {
				c = c + 60
				n = o
				continue
			}
			break
			break
		}
	}
	return
}
func Fn56888(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, l, n, o, d, q, r, s, t, w i
	var c, x, y j
	e = m.G0
	b = e - 32
	m.G0 = b
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = c
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = c
	g = Fn56865(m, f+64, b+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(l+516)), 0, 4))) = g
	n = *I(p.Add(a, k[40]))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	d = n + o&511*96 + 49224
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = d
	*J(p.Add(a, v(u(b))+24)) = c
	x = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = x
	Fn52839(m, d, b+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.G0 = b + 32
	return l0
a:
	return 0
b:
	r = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, s+64)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(y)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57560(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c i
	var l, n, o, q, r, s, t, w, x, y j
	_, _, _, _, _, _, _, _, _, _ = l, n, o, q, r, s, t, w, x, y
	d = 0
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if e != 3 {
		c = d
	} else {
		b = l0 + l1<<6&8128 + 64
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8200, 4)))
		switch f + -1 {
		case 0, 1:
			n = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, b, i(0), 8))), base.Ui64(j(1))))
		case 2:
			o = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, b, i(0), 8))), base.Ui64(j(1))))
		case 3:
			q = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, b, i(0), 8))), base.Ui64(j(1))))
		case 4:
			r = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, b, i(0), 8))), base.Ui64(j(1))))
		default:
			l = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, b, i(0), 8))), base.Ui64(j(1))))
		}
		g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
		if g == 3 {
			c = 1
		} else {
			h = *I(p.Add(a, v(u(l0))+v(k[41])))
			switch h + -1 {
			case 0, 1:
				t = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, b, i(0), 8))), base.Ui64(j(1))))
			case 2:
				w = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, b, i(0), 8))), base.Ui64(j(1))))
			case 3:
				x = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, b, i(0), 8))), base.Ui64(j(1))))
			case 4:
				y = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, b, i(0), 8))), base.Ui64(j(1))))
			default:
				s = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, b, i(0), 8))), base.Ui64(j(1))))
			}
			c = 0
		}
	}
	return c
}
func Fn57586(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, s, l, t, c, w, n, e, x, f, o, y, h, q, g, j i
	var z, r, d i
	k = 0
	s = Fn9478(m, l0)
	a = m.M
	l = Fn9485(m, l0, 47, s+1)
	a = m.M
	if l == 0 {
		d = k
		goto a
	}
	t = Fn9478(m, l0)
	a = m.M
	c = l + -1
c:
	if u(c+1) <= u(l0) {
		goto d
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if w == 47 {
		c = c + -1
		goto c
	}
d:
	n = c + 1
	if n == l0 {
		d = k
		goto a
	}
	if l-l0+1 != t {
		h = n
		goto b
	}
	e = c
e:
	if u(e) <= u(l0) {
		goto f
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if x != 47 {
		e = e + -1
		goto e
	}
f:
	f = e
g:
	if u(f) <= u(l0) {
		h = f
		goto b
	}
	o = f + -1
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if y == 47 {
		f = o
		goto g
	}
	h = f
b:
	if h == l0 {
		d = k
		goto a
	}
	q = 0
	g = h - l0
	if g < q {
		d = q
		goto a
	}
	j = Fn9055(m, g+1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j+g)), 0, 1))) = b(r)
	if g == r {
		d = j
		goto a
	}
	base.MemoryCopy(m, j, l0, g)
	d = j
a:
	return d
h:
	return 0
}
func Fn57650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32 {
	a := m.M
	var l, b, f, d, n, g, o, q, r, s, c, t, w, x, y, h i
	var z, A, B i
	var e, k, C j
	_, _ = q, A
	l = m.G0
	b = l - 336
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 324, 4))) = l1
	f = l1
c:
	d = Fn57613(m, l0, f, l2, l3, l4, l5)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d == 100 {
		goto d
	}
	if d == 10 {
		goto e
	}
	if d != 43 {
		goto f
	}
e:
	m.G0 = b + 336
	return d
f:
	h = Fn53089(m, b+12, 1, 13677, b+324)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11200404
	*I(p.Add(a, v(u(b))+168)) = 7808
	*I(p.Add(a, v(u(b))+164)) = 515009
	A = Fn59017(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = Fn53089(m, b+172, 1, 13676, b+324)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150416
	q = Fn59015(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 328, 8))) = 10000000000
	s = m.G0
	c = s - 16
	m.G0 = c
	e = *J(p.Add(a, base.MemoryEA(m, v(u(b+328)), 0, 8)))
	if e < 1 {
		goto b
	}
	k = base.I64_div_u_s(e, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = k
	C = k*3294967296 + e
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = u(C)
	t = m.G1
g:
	w = Fn9094(m, c, c)
	a = m.M
	if w != -1 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t+28)), 0, 4)))
	if x == 27 {
		goto g
	}
b:
	m.G0 = c + 16
	y = *I(p.Add(a, v(u(b))+324))
	f = y
	goto c
a:
	return 0
}
func Fn57682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, e, o, f, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _ = n, q, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	d = Fn15420(m, l0+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
	Fn57694(m, b+4, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = b + 4
d:
	o = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto e
	}
	f = c
f:
	q = Fn9639(m, d, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	B = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn15421(m, d)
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
g:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
c:
	e = l
	goto d
e:
	f = o
	goto f
}
func Fn57899(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, n, f, o, q, r, s, t, w, x, y, d, h, e, z i
	var A, j, k, C, D, E, l, F i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if n != 14 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if f == 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	*I(p.Add(a, v(u(c))+12)) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	*I(p.Add(a, v(u(c))+20)) = q
	r = i(*B(p.Add(a, v(u(f))+16)))
	*B(p.Add(a, v(u(c))+16)) = b(r)
	s = i(*B(p.Add(a, v(u(c))+17)))
	t = i(*B(p.Add(a, v(u(f))+17)))
	w = s&252 | t&3
	*B(p.Add(a, v(u(c))+17)) = b(w)
a:
	y = *I(p.Add(a, v(u(g))+36))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	h = *I(p.Add(a, v(u(g))+40))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	if e != -1 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = -1
	z = 0
	*B(p.Add(a, v(u(d))+16)) = b(z)
b:
	F = *I(p.Add(a, v(u(g))+4))
	*I(p.Add(a, v(u(l0))+56)) = F
	return l0
c:
	Fn57876(m, c)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto a
	}
e:
	return 0
d:
	A = *I(p.Add(a, v(u(h))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = e
	j = 0
	*B(p.Add(a, v(u(d))+16)) = b(j)
	k = *I(p.Add(a, v(u(d))+12))
	if k == j {
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if u(e) <= u(C) {
		l = k
		goto g
	}
f:
	D = Fn57873(m, d, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	l = D
g:
	if e == 0 {
		goto b
	}
	base.MemoryCopy(m, l, A, e)
	goto b
}
func Fn57926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var s, b, e, f, c, g, t, w, x, h, j, k, y, z, A, C i
	var l, d, n, D, o, E, F, q, r i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	b = i(u(s)>>13) & 1023
	if b != 0 {
		goto e
	}
	k = 0
f:
	if l5 == 0 {
		goto b
	}
	if k&1 != 0 {
		goto b
	}
	y = i(*B(p.Add(a, v(u(l4))+32)))
	if y&128 == 0 {
		goto b
	}
	Fn56218(m, l5, l0, l4, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	return 0
d:
	return r
e:
	e = 0
	f = e
	c = e
g:
	g = Fn57927(m, l0, l1, l2, l3, l4, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if g != 0 {
		r = g
		goto d
	}
	w = Fn57959(m, l4, l2, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = base.B2i32(w != 0) | f
	j = c + 1
	if b != j {
		f = h
		c = j
		goto g
	}
	k = h
	goto f
a:
	return 0
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 40, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 47, 1))))
	if C&4 != 0 {
		goto h
	}
	l = 10
i:
	if u(i(u(A)>>(uint(l)%32))&1023) <= u(b) {
		goto c
	}
	d = b
j:
	n = Fn57927(m, l0, l1, l2, l3, l4, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if n != 0 {
		r = n
		goto d
	}
	o = d + 1
	E = *I(p.Add(a, v(u(l4))+40))
	F = i(*B(p.Add(a, v(u(l4))+47)))
	if F&4 != 0 {
		goto k
	}
	q = 10
l:
	if u(i(u(E)>>(uint(q)%32))&1023) <= u(o) {
		goto c
	}
	d = o
	goto j
h:
	l = 20
	goto i
k:
	q = 20
	goto l
}
func Fn58033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, l, e, r, s, f, g, b, h, c, t, n, k, w, x, y i
	var z, o, q j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	z = j(*U(p.Add(a, v(u(d))+28)))
	if v(base.I64_extend_i32_u(l)+112) <= v(z) {
		f = d
		g = l
		goto a
	}
	e = Fn59052(m, l2, 112)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if e != 0 {
		goto c
	}
	b = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = 1
	*I(p.Add(a, v(u(b))+36)) = l0
	*I(p.Add(a, u(b))) = 2
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 8))) = o
	*I(p.Add(a, v(u(b))+44)) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = o
	h = 0
	*I(p.Add(a, v(u(b))+48)) = h
	c = Fn59055(m, h, 128, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if c == 0 {
		goto e
	}
	n = c + 16
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = q
	k = c + 24
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = w
	*I(p.Add(a, u(n))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = c
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(0), 4)))))
	y = x + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, k, i(0), 4))), u(y))
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8))) = 68071258796851200
	return b
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4))) = g + 112
	b = f + g
	goto d
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	f = e
	g = s
	goto a
b:
	return 0
}
func Fn58137(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, d, b, e, o, q, r, s, t, w, x, f, g, c, y, z i
	var A, h, B, C, j, D, E, k, l, F, G, H, J i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if n != 0 {
		goto b
	}
	c = 0
c:
	if c == 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	z = *I(p.Add(a, v(u(l1))+4))
	base.MemoryCopy(m, y, z, c)
d:
	A = *I(p.Add(a, v(u(l1))+12))
	h = A << 3
	if h == 0 {
		goto e
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, v(u(l1))+8))
	base.MemoryCopy(m, B, C, h)
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if j == 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = E
	k = *I(p.Add(a, v(u(l0))+20))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if l == 0 {
		goto a
	}
	F = *I(p.Add(a, u(k)))
	G = *I(p.Add(a, v(u(l1))+20))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	base.MemoryCopy(m, F, H, l)
a:
	J = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = J
	return
b:
	d = 0
	b = d
	e = d
f:
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+b)), 0, 4)))
	r = *I(p.Add(a, v(u(l1))+4))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+b)), 0, 4)))
	t = Fn59051(m, l2, q, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x+b)), 0, 4))) = t
	f = e + 1
	g = *I(p.Add(a, v(u(l1))+12))
	if u(f) < u(g) {
		b = b + 4
		e = f
		goto f
	}
	c = g << 2
	goto c
g:
	return
}
func Fn58298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, k, w, x, l, n, b, o, c, y, z, d, e, f, A, C i
	var D, g, q, r, E, F, s, G, J i
	var K j
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	k = l2 + 8
	w = *I(p.Add(a, v(u(l2))+4))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k+w<<2)), 0, 4)))
	l = t&1073741823 + x&268435455
	n = (l + 7) & 2147483640
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	K = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(n)+base.I64_extend_i32_u(o)) <= v(K) {
		d = b
		e = o
		goto a
	}
	c = Fn59052(m, l3, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	f = 0
d:
	A = *I(p.Add(a, v(u(l2))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k+A<<2)), 0, 4)))
	D = *I(p.Add(a, v(u(l2))+8))
	g = D & 1073741823
	q = C&268435455 + g
	if q == 0 {
		goto e
	}
	base.MemoryCopy(m, f, l0-g, q)
e:
	r = Fn58297(m, f+g, l1, l2, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(l2))+8))
	if -1 < F {
		goto f
	}
	s = -5
g:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 1))))
	J = G & 240
	*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))) = h(J)
	return r
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + n
	f = d + e
	goto d
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = c
	e = z
	goto a
b:
	return 0
f:
	s = -6
	goto g
}
func Fn58475(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	var o u
	a := m.M
	var q, b, c, r, e, s, g, d, f, t, w, x, y, z, l, A i
	var B, C, D i
	var n j
	_, _ = s, z
	q = m.G0
	b = q - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18516460, 4)))
	r = 8
	e = c + r
	s = base.AtomicFence(m)
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(8), 4)))))
	if g < 1 {
		goto b
	}
	d = g
c:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	f = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(d), base.Ui32(d+-1)))
	if f == d {
		goto d
	}
	if 0 < f {
		d = f
		goto c
	}
b:
	n = base.I64_extend_i32_u(i(506296)) | 2525440770048
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	Fn58609(m, e, 0, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	l = Fn53755(m, l2, 8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = 64
	B = *I(p.Add(a, k[42]))
	C = Fn54279(m, B+104, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.G0 = b + 16
	return C ^ 1
d:
	w = 588
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 58, 2))) = h(w)
	*I(p.Add(a, v(u(c))+48)) = 506296
	x = m.G1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+376)), 0, 4)))
	z = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4))), base.Ui32(y)))
	goto e
a:
	return 0
}
func Fn58822(m *base.Module, l0 int32) {
	a := m.M
	var k, s, b, l, n, c, t, w, x, y, z, A, B, C, o, d i
	var q, e, f, D, g, r, E, h i
	var F j
	_ = y
	k = m.G0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, u(l0)))
	l = s - b
	n = *I(p.Add(a, v(u(l0))+4))
	c = n - b
	if u(l) <= u(c) {
		goto a
	}
	if n != b {
		goto c
	}
	d = b
	q = l
	e = 0
d:
	if u(q) <= u(c) {
		h = e
		goto e
	}
	f = e + c
	D = *I(p.Add(a, v(u(l0))+4))
	g = D - d
	r = f - g
	if g == 0 {
		goto f
	}
	base.MemoryCopy(m, r, d, g)
f:
	*I(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, v(u(l0))+4)) = f
	E = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = r
	h = E
e:
	if h == 0 {
		goto a
	}
	Fn9058(m, h)
	a = m.M
a:
	return
c:
	t = Fn58818(m, l0, c>>2, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	C = *I(p.Add(a, v(u(l0))+8))
	o = *I(p.Add(a, u(l0)))
	d = o
	q = C - o
	e = t
	goto d
b:
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	x = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	if x != 0 {
		m.ExcPending = 1
		goto b
	}
	m.G0 = k
	y = Fn9042(m, i(F))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
h:
	return
}
func Fn59249(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, g, h, k, l, n, o, q, e, r, s, t, w, x, y i
	var z, A i
	var d, C j
	_, _, _, _ = n, s, x, z
	f = m.G0
	c = f - 160
	m.G0 = c
	g = Fn60234(m, l0, 0, 8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn60234(m, g, 14, 27)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn60234(m, k, 127, 159)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = 4785074604081152
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = d
	q = 0
	*B(p.Add(a, v(u(c))+28)) = b(q)
	*J(p.Add(a, v(u(c))+20)) = 4294967321
	*I(p.Add(a, v(u(c))+16)) = c + 60
	*I(p.Add(a, v(u(c))+12)) = 11514844
	*I(p.Add(a, v(u(c))+8)) = 11514704
	e = Fn60317(m, c+8, 8192, 65536, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = Fn60269(m, l0, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	z = Fn60245(m, e)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = c + 160
		return
	}
a:
	return
b:
	w = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = Fn60245(m, c+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
}
func Fn59262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, l, b, n, k, o, q, r, e, c, s, t, d, w, x, f i
	var y, z, A, C, D, E, F, G, H, J, g i
	var K j
	_, _ = D, H
	h = 0
	l = m.G0
	b = l - 208
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if h < n {
		g = h
		goto d
	}
	k = 0
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(18525548), 4)))))
	if o == k {
		goto e
	}
	q = Fn59263(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto e
	}
	e = 0
	c = Fn59375(m, b+4, 9359917, e, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18525544, 4)))
	d = Fn59839(m, t, l0, l1, c, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	x = *I(p.Add(a, u(l2)))
	if 0 < x {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if y == 0 {
		goto c
	}
	Fn59360(m, f, d+8, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	Fn59360(m, f, d+4, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
c:
	H = Fn59370(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = d
d:
	m.G0 = b + 208
	return g
e:
	F = Fn59264(m, l0, l1, l2)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		g = F
		goto d
	}
a:
	return 0
b:
	C = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn59370(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto a
}
func Fn59405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, o, b, q, r, k, g, s, t, w, x, y, z, c, l, n i
	var A, h, C, e, j, D, E, F, G, d i
	_, _ = D, F
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if f < q {
		d = f
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g
	*I(p.Add(a, v(u(b))+8)) = g
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	*I(p.Add(a, v(u(b))+4)) = g
	t = m.T0[s].(func(*base.Module, i) i)(m, b+4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, u(b))) = x
	y = Fn60056(m, k, b, t)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if c == 0 {
		d = f
		goto a
	}
	l = 32
	n = Fn9470(m, c, l)
	a = m.M
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if A == l {
		goto c
	}
	h = 0
d:
	if h == 0 {
		goto e
	}
	e = h - c
f:
	j = 1
	if 6 < u(e+-2) {
		d = j
		goto a
	}
	D = Fn59301(m, l2, c, e, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if e != 2 {
		d = j
		goto a
	}
	F = Fn59301(m, l2, 10676, 4, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	d = j
a:
	m.G0 = b + 16
	return d
b:
	return 0
e:
	C = Fn9478(m, c)
	a = m.M
	e = C
	goto f
c:
	h = n
	goto d
}
func Fn59450(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, k, l, c, e, f, d, g, n, o, q, h, r, s, t i
	var w, x, y, z, A, B, C, D i
	_, _ = s, C
	b = m.G0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn60451(m, j, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	if c == 0 {
		goto c
	}
	e = c + -4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		goto d
	}
	d = f * 28
e:
	g = c + d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g+-16)), 0, 4)))
	if n == 0 {
		goto f
	}
	Fn59466(m, g+-28)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto g
	}
f:
	h = d + -28
	if h != 0 {
		d = h
		goto e
	}
d:
	Fn60395(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	s = Fn59446(m, l0+132)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+116))
	Fn60054(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto h
	}
	z = *I(p.Add(a, v(u(l0))+112))
	Fn60054(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto i
	}
	C = Fn59395(m, l0+4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return l0
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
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
	y = m.ExcPending
	if y != 0 {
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
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn59484(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, o, d, q, e, r, f, s, g, h, t, j, w, b, k, x i
	var l, y, n i
	if l0 == 5 {
		goto e
	}
	if l0 != 0 {
		goto b
	}
e:
	c = Fn9274(m, l0, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if d == 67 {
		goto f
	}
	e = 67 - d
g:
	if e == 0 {
		goto d
	}
	r = Fn9471(m, 759770, c)
	a = m.M
	if r != 0 {
		b = c
		goto c
	}
d:
	f = Fn9252(m, 879299)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f != 0 {
		b = f
		goto c
	}
	if l0 == 5 {
		goto h
	}
	g = 924461
i:
	h = Fn9252(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h != 0 {
		b = h
		goto c
	}
	j = Fn9252(m, 902395)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	b = j
c:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if k == 67 {
		goto j
	}
	l = 67 - k
k:
	if l == 0 {
		goto b
	}
	y = Fn9471(m, 759770, b)
	a = m.M
	if y != 0 {
		n = b
		goto l
	}
b:
	n = 759764
l:
	return n
a:
	return 0
f:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	e = 0 - q
	goto g
h:
	g = 806223
	goto i
j:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	l = 0 - x
	goto k
}
func Fn59536(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, d, g, c, o, q, h, r, s, k, t, l, e, w, x, y i
	var z i
	var f j
	_ = y
	n = m.G0
	d = n - 16
	m.G0 = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g != 0 {
		h = g
		goto b
	}
	c = Fn60392(m, 152)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
c:
	m.G0 = d + 16
	return
b:
	r = Fn60258(m, h, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = k
	t = m.G0
	l = 16
	e = t - l
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = k
	w = Fn59911(m, l1, e+12)
	a = m.M
	m.G0 = e + l
	x = *I(p.Add(a, v(u(l0))+4))
	y = Fn60317(m, x, 4106, w, d+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
d:
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = f
	q = 0
	*B(p.Add(a, v(u(c))+20)) = b(q)
	*J(p.Add(a, v(u(c))+12)) = 4294967321
	*I(p.Add(a, v(u(l0))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = c + 52
	*I(p.Add(a, v(u(c))+4)) = 11514844
	*I(p.Add(a, u(c))) = 11514704
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = 4785074604081152
	h = c
	goto b
a:
	return
}
func Fn59572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, f, g, h, k, l, n, o, q, r i
	var c, s j
	_ = q
	d = 0
	e = m.G0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8))) = c
	*B(p.Add(a, v(u(l0))+24)) = b(d)
	*J(p.Add(a, v(u(l0))+16)) = 4294967321
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4))) = l1
	*I(p.Add(a, u(l0))) = 11255540
	*I(p.Add(a, v(u(l0))+12)) = l0 + 56
	*I(p.Add(a, v(u(l0))+8)) = 11514844
	*I(p.Add(a, v(u(l0))+4)) = 11514704
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 8))) = 4785074604081152
	f = Fn59571(m, l1, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = f
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if h < 1 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+156)) = 0
	return l0
a:
	return 0
b:
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	m.T0[l].(func(*base.Module, i, i))(m, l0, l2)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l0
	}
	o = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11256124
	q = Fn60245(m, l0+4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto a
}
func Fn59622(m *base.Module) int32 {
	a := m.M
	var l, d, e, n, o, q, r, b, f, g, s, t, w, x, c, h i
	var j, y, z, A, B, C i
	l = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18525832, 4)))
	if d == l {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if e == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	m.T0[o].(func(*base.Module, i))(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	Fn60393(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	b = 0
	*I(p.Add(a, k[43])) = b
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(18525844), 4))), u(b))
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18525836, 4)))
	if f == b {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	m.T0[t].(func(*base.Module, i))(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	Fn60393(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	c = 0
	*I(p.Add(a, k[44])) = c
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18525852), 4))), u(c))
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18525840, 4)))
	if h == c {
		goto f
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if j == 0 {
		goto g
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	m.T0[z].(func(*base.Module, i))(m, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	Fn60393(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	C = 0
	*I(p.Add(a, k[45])) = C
	return 1
a:
	return 0
}
func Fn60156(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, j, e, l, n, c, o, f, q, r, d, s, g, t, w i
	var x i
	h = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 11206224 {
		goto b
	}
	j = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if e == j {
		goto e
	}
	l = *I(p.Add(a, k[46]))
	m.T0[e].(func(*base.Module, i, i))(m, l, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 11206224 {
		goto c
	}
	o = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if f == o {
		goto f
	}
	q = *I(p.Add(a, k[46]))
	m.T0[f].(func(*base.Module, i, i))(m, q, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if d == 11206224 {
		goto d
	}
	s = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if g == s {
		goto g
	}
	t = *I(p.Add(a, k[46]))
	m.T0[g].(func(*base.Module, i, i))(m, t, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	return l0
g:
	Fn9058(m, d)
	a = m.M
	goto d
a:
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9058(m, b)
	a = m.M
	goto b
f:
	Fn9058(m, c)
	a = m.M
	goto c
h:
	return 0
}
func Fn60164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, x, b, n, y, d, o, c, e, f, q, g, z, A, r i
	var s, h, t, w, j i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	x = base.I32_rem_u_s(l4, l+-1)
	b = x + 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k+b<<2)), 0, 4)))
	if n != 0 {
		goto c
	}
	w = b
d:
	j = w ^ -1
b:
	return j
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = *I(p.Add(a, v(u(l0))+16))
	c = b
	e = n
e:
	if e&(o^-1) != l4<<(uint(y)%32) {
		goto a
	}
	if d < 1 {
		goto f
	}
	f = l2 + l3<<2
	q = d + 1
	g = l1 + -4 + e&o<<2
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z != A {
		goto a
	}
	r = 4
	s = q + -1
	if s <= 1 {
		j = c
		goto b
	}
	f = f + r
	q = s
	g = g + r
	goto g
h:
	w = h
	goto d
a:
	h = base.I32_rem_s(c+b, l)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k+h<<2)), 0, 4)))
	if t != 0 {
		c = h
		e = t
		goto e
	}
	goto h
f:
	if d == 0 {
		j = c
		goto b
	}
	goto a
	goto a
}
func Fn60169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, y, b, n, z, d, o, q, c, e, f, r, g, A, B i
	var s, t, h, w, x, j i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = base.I32_rem_u_s(l4, l+-1)
	b = y + 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k+b<<2)), 0, 4)))
	if n != 0 {
		goto c
	}
	x = b
d:
	j = x ^ -1
b:
	return j
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = 1
	q = *I(p.Add(a, v(u(l0))+16))
	c = b
	e = n
e:
	if e&(q^-1) != l4<<(uint(z)%32) {
		goto a
	}
	if d < 1 {
		goto f
	}
	f = l2 + l3<<(uint(o)%32)
	r = d + o
	g = l1 + -2 + e&q<<1
g:
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	B = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	if A != B {
		goto a
	}
	s = 2
	t = r + -1
	if t <= 1 {
		j = c
		goto b
	}
	f = f + s
	r = t
	g = g + s
	goto g
h:
	x = h
	goto d
a:
	h = base.I32_rem_s(c+b, l)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k+h<<2)), 0, 4)))
	if w != 0 {
		c = h
		e = w
		goto e
	}
	goto h
f:
	if d == 0 {
		j = c
		goto b
	}
	goto a
	goto a
}
func Fn60174(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, h, j, e, f, k, l, n, o, q, r, s, t, w, x i
	var d, y, z, A i
	g = m.G0
	c = g - 16
	m.G0 = c
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18526272), 4)))))
	if h == -1 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 24833
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = c + 4
	Fn7918(m, 18526272, c+12, 22516)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(e)
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18526260, 4)))
	*I(p.Add(a, v(u(c))+4)) = f
	Fn8039(m, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 0
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if n == l {
		goto d
	}
	o = 0
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if q != 1 {
		d = o
		goto b
	}
e:
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18526268, 4)))
	Fn8007(m, s, c+4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if w == 1 {
		goto e
	}
	d = r
b:
	y = i(*B(p.Add(a, v(u(c))+8)))
	if y != 1 {
		goto f
	}
	z = *I(p.Add(a, v(u(c))+4))
	Fn8040(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	return d
a:
	return 0
d:
	x = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(x))
	d = e
	goto b
}
func Fn60270(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, g, k, l, n, o, q, d, r, s, e, t, w, x, y i
	var z, A, C, D, E i
	var F j
	_ = C
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if g|k != 0 {
		goto b
	}
	l = i(*B(p.Add(a, v(u(l0))+20)))
	if l&1 != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 0
	n = *I(p.Add(a, v(u(l0))+44))
	if n != 0 {
		goto d
	}
	o = Fn60241(m, l0, c+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
d:
	d = Fn60392(m, 64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	s = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))) = h(s)
	*I(p.Add(a, u(d))) = 11515044
	e = Fn60348(m, d, l1, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	y = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, v(u(c))+4)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = e
	Fn60640(m, y, c+4, 24855, c+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(c))+8))
	if A < 1 {
		goto b
	}
c:
	C = Fn60243(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 1
	*B(p.Add(a, v(u(l0))+20)) = b(E)
b:
	m.G0 = c + 16
	return
a:
	return
e:
	w = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn60393(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
}
func Fn60316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, f, w, j, k, x, g, h, y, l, n, o, c, b, z, A i
	var q, C, D, d, r, e, s, E, F, G, H i
	_, _ = C, E
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if 0 < t {
		goto b
	}
	f = Fn60243(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	k = 2
	x = base.I32_div_s(j, k)
	if j < k {
		goto c
	}
	g = -1
	h = 0
e:
	y = *I(p.Add(a, v(u(l3))+8))
	l = y + h<<3
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4)))
	if o <= n {
		e = g
		goto f
	}
	c = n
	b = g
g:
	z = m.T0[l1].(func(*base.Module, i, i) i)(m, c, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto h
	}
	if b < 0 {
		goto i
	}
	q = b
j:
	d = q
d:
	r = c + 1
	if o != r {
		c = r
		b = d
		goto g
	}
	e = d
f:
	s = h + 1
	if s != x {
		g = e
		h = s
		goto e
	}
	if e <= -1 {
		goto c
	}
	E = Fn60234(m, f, e, 1114111)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 1))))
	if G&1 == 0 {
		goto b
	}
	H = *I(p.Add(a, u(l4)))
	if 0 < H {
		goto b
	}
	*I(p.Add(a, u(l4))) = 7
b:
	return
a:
	return
h:
	if b < 0 {
		d = b
		goto d
	}
	C = Fn60234(m, f, b, c+-1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = -1
	goto d
i:
	q = c
	goto j
}
func Fn60999(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, h, B, b, d, n, o, q, C, k, r, s, D, E, F, c i
	var G, H, K, L, N, e, O, P, Q, R, S, T, f, g, t, w i
	var x, U, l, y, V, W, z i
	var X j
	_ = K
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 48, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 972, 4)))
	if B != 0 {
		goto f
	}
	b = l0 + 980
g:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if d == 0 {
		goto b
	}
	n = d + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = 0
	*I(p.Add(a, u(d))) = q
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = C - n
	if o == q {
		goto b
	}
	k = o
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9058(m, k)
	a = m.M
	if r != 0 {
		k = r
		goto h
	}
b:
	s = Fn60987(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if s != 0 {
		z = s
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+920))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1020, 4)))
	c = Fn60964(m, h, E, F, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
	return 1
c:
	return z
d:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 544, 4)))
	Q = *I(p.Add(a, v(u(l0))+920))
	X = *J(p.Add(a, v(u(l0))+904))
	R = Fn60967(m, h, Q, l1, e, X)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+928)) = P + R
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if T != 0 {
		goto j
	}
	f = l0 + 980
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		goto e
	}
	t = g + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = 0
	*I(p.Add(a, u(g))) = x
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = U - t
	if w == x {
		goto e
	}
	l = w
k:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9058(m, l)
	a = m.M
	if y != 0 {
		l = y
		goto k
	}
e:
	*I(p.Add(a, v(u(l0))+972)) = 0
	V = Fn60988(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return V
f:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 976, 4)))
	e = N
	goto d
l:
	*I(p.Add(a, v(u(l0))+976)) = c
	*I(p.Add(a, v(u(l0))+972)) = c
	e = c
	goto d
a:
	return 0
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if H != 0 {
		goto l
	}
	K = Fn60988(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto g
j:
	*I(p.Add(a, v(u(l0))+976)) = e + 16
	z = 0
	goto c
}
func Fn61046(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	a := m.M
	var n, b, o, q, r, s, t, w, x, y, c i
	var d, e, f, g, h, k, l j
	n = m.G0
	b = n - 80
	m.G0 = b
	if l1 == -1 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	q = Fn61044(m, b+8, o, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q&4 == 0 {
		goto d
	}
	d = 56
	e = 65280
	f = 40
	g = 16711680
	h = 24
	k = 4278190080
	l = 8
	*J(p.Add(a, u(b))) = l2<<(uint(d)%64) | l2&e<<(uint(f)%64) | (l2&g<<(uint(h)%64) | l2&k<<(uint(l)%64)) | (j(v(l2)>>(uint(l)%64))&k | j(v(l2)>>(uint(h)%64))&g | (j(v(l2)>>(uint(f)%64))&e | j(v(l2)>>(uint(d)%64))))
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 512, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i, j, i) i)(m, l0, b, 8, l1+12, 4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		c = 1
		goto b
	}
c:
	c = 0
b:
	m.G0 = b + 80
	return c
d:
	y = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(y+496)), 0, 4))) = 127
	c = 1
	goto b
a:
	return 0
}
func Fn61176(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, s, g, j, t, d, w, k, l, x, y, z, A, c, n, C i
	var o, q, D, r, e, E i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 254 < u(f) {
		s = 255
		*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(s)
		g = i(*H(p.Add(a, u(l2))))
		j = 8
		t = g<<(uint(j)%32) | i(u(g)>>(uint(j)%32))
		*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 2))) = h(t)
		d = l1 + 3
	} else {
		*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(f)
		d = l1 + 1
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	k = *I(p.Add(a, u(l2)))
	l = w - k
	if l == 0 {
	} else {
		x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
		base.MemoryCopy(m, d, x+k, l)
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if y == 0 {
	} else {
		z = *I(p.Add(a, v(u(l2))+16))
		A = *I(p.Add(a, u(l2)))
		c = d + (z - A)
		n = *I(p.Add(a, v(u(l2))+8))
		if 254 < u(n) {
			C = 255
			*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(C)
			o = i(*H(p.Add(a, v(u(l2))+8)))
			q = 8
			D = o<<(uint(q)%32) | i(u(o)>>(uint(q)%32))
			*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))) = h(D)
			r = c + 3
		} else {
			*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(n)
			r = c + 1
		}
		e = *I(p.Add(a, v(u(l2))+24))
		if e == 0 {
		} else {
			if e == 0 {
			} else {
				E = *I(p.Add(a, v(u(l2))+36))
				base.MemoryCopy(m, r, E, e)
			}
		}
	}
	return
}
func Fn61214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, s, c, d, h, t, e, f, j, w, x, y, k, l, n, z i
	var A, o, q, r, C i
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 1, 1))))
	c = g<<8&32512 | s
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if -1 < g {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 296, 4)))
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 10, 2))))
	if u(t) < u(l3+c+h) {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 300, 4)))
	if e == 0 {
		l = h
		goto b
	}
	f = e + l3
	if f == 0 {
		goto d
	}
	base.MemoryCopy(m, l4+c, l2-e, f)
d:
	o = 32768
	q = f
e:
	r = c + q
	*B(p.Add(a, v(u(l4))+1)) = b(r)
	C = i(u(r+o) >> 8)
	*B(p.Add(a, u(l4))) = b(C)
	return 0
b:
	n = l + l3
	if n == 0 {
		goto f
	}
	base.MemoryCopy(m, l4+c, l2, n)
f:
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 296, 4)))
	o = 0
	q = A + l3
	goto e
a:
	x = Fn61224(m, l0, l1, l4, l2, l3, l5)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto g
	}
	if x != 0 {
		goto h
	}
	k = 1
i:
	return k
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 296, 4)))
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 10, 2))))
	if u(l3+c+j) <= u(w) {
		l = j
		goto b
	}
	goto a
g:
	return 0
h:
	k = -1
	goto i
}
func Fn61320(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, k, c, l, f, g, n, o, q, r, s, t, w, h, b, x i
	var y, z, A, B, C, d i
	var D j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		return 120
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	c = Fn61145(m, k, 0, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	if c != 137 {
		d = c
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	*I(p.Add(a, v(u(l0))+88)) = f + -1
	g = *I(p.Add(a, v(u(l0))+80))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g+f<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = n
	Fn60935(m, l0+80, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+88))
	if q != 0 {
		goto c
	}
	d = 137
b:
	return d
c:
	w = *I(p.Add(a, v(u(l0))+80))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = h
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 224, 8)))
	x = *I(p.Add(a, v(u(b))+204))
	y = m.T0[x].(func(*base.Module, i, j, i) i)(m, b, D, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 300, 4)))
	*I(p.Add(a, v(u(b))+300)) = A | 2
	return 0
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	s = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = s
	Fn60935(m, l0+80, 1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto c
	}
a:
	return 0
e:
	B = m.G1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B+496)), 0, 4)))
	d = C
	goto b
}
func Fn61322(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, k, c, l, f, g, n, o, q, r, s, t, w, h, b, x i
	var y, z, A, B, C, d i
	var D j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		return 120
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	c = Fn61147(m, k, 0, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	if c != 137 {
		d = c
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	*I(p.Add(a, v(u(l0))+88)) = f + -1
	g = *I(p.Add(a, v(u(l0))+80))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g+f<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = n
	Fn60935(m, l0+80, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+88))
	if q != 0 {
		goto c
	}
	d = 137
b:
	return d
c:
	w = *I(p.Add(a, v(u(l0))+80))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = h
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 224, 8)))
	x = *I(p.Add(a, v(u(b))+204))
	y = m.T0[x].(func(*base.Module, i, j, i) i)(m, b, D, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 300, 4)))
	*I(p.Add(a, v(u(b))+300)) = A | 2
	return 0
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	s = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = s
	Fn60935(m, l0+80, 1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto c
	}
a:
	return 0
e:
	B = m.G1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B+496)), 0, 4)))
	d = C
	goto b
}
func Fn61447(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h j
	var k, l, n, c, d, e, f i
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = g
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 520, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = k
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = h
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2180, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = l
	n = i(*B(p.Add(a, v(u(l0))+540)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 644, 1))) = b(n)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3824, 4)))
	*I(p.Add(a, v(u(l1))+640)) = c
	if c == 0 {
	} else {
		if c == 0 {
		} else {
			base.MemoryCopy(m, l1+592, l0+3776, c)
		}
	}
	d = *I(p.Add(a, v(u(l0))+1508))
	*I(p.Add(a, v(u(l1))+124)) = d
	if d == 0 {
	} else {
		if d == 0 {
		} else {
			base.MemoryCopy(m, l1+28, l0+1412, d)
		}
	}
	e = *I(p.Add(a, v(u(l0))+1768))
	*I(p.Add(a, v(u(l1))+384)) = e
	if e == 0 {
	} else {
		if e == 0 {
		} else {
			base.MemoryCopy(m, l1+128, l0+1512, e)
		}
	}
	f = *I(p.Add(a, v(u(l0))+2160))
	*I(p.Add(a, v(u(l1))+580)) = f
	if f == 0 {
	} else {
		if f == 0 {
		} else {
			base.MemoryCopy(m, l1+388, l0+1968, f)
		}
	}
	return
}
func Fn61657(m *base.Module, l0 int32) {
	a := m.M
	var h, j, f, d, k, l, c, n, e, o, q, r, b, s, t, w i
	var g i
	h = m.G0
	j = m.G1
	f = 15054192
	d = 11541684
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = *I(p.Add(a, v(u(c))+4))
	if u(n-e) < 8 {
		goto b
	}
	*I(p.Add(a, v(u(c))+4)) = e + 8
	b = e
c:
	if b != 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 0
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if g != 0 {
		f = g
		d = d + 4
		goto a
	}
	return
b:
	o = Fn52150(m, c, 8)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = o
		goto c
	}
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	return
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = w + 1
	goto e
}
func Fn62063(m *base.Module) {
	var n u
	a := m.M
	var e, d, o, g, q, r, h, b, k, l i
	var c, f j
	_ = o
	e = 0
	for {
		n++
		if n&4095 == 0 {
			base.SpinRelax()
		}
		d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e<<2, i(18536824), 4)))))
		if d == 0 {
		} else {
			o = 68
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
			q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
			r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
			h = q + r*1984
			if u(h) <= u(g) {
			} else {
				b = g
				for {
					c = 0
					*J(p.Add(a, base.MemoryEA(m, v(u(b+1680)), 0, 8))) = c
					*J(p.Add(a, base.MemoryEA(m, v(u(b+1672)), 0, 8))) = c
					*J(p.Add(a, base.MemoryEA(m, v(u(b+1696)), 0, 8))) = c
					f = -1
					*J(p.Add(a, base.MemoryEA(m, v(u(b+1688)), 0, 8))) = f
					*J(p.Add(a, base.MemoryEA(m, v(u(b+1704)), 0, 8))) = c
					*J(p.Add(a, base.MemoryEA(m, v(u(b+1712)), 0, 8))) = c
					*J(p.Add(a, base.MemoryEA(m, v(u(b+1744)), 0, 8))) = c
					*J(p.Add(a, base.MemoryEA(m, v(u(b+1728)), 0, 8))) = c
					*J(p.Add(a, base.MemoryEA(m, v(u(b+1720)), 0, 8))) = f
					*J(p.Add(a, base.MemoryEA(m, v(u(b+1752)), 0, 8))) = c
					*J(p.Add(a, base.MemoryEA(m, v(u(b+1760)), 0, 8))) = f
					base.MemoryFill(m, b+1768, i(0), i(192))
					k = b + 1984
					if u(k) < u(h) {
						b = k
						continue
					}
					break
					break
				}
			}
		}
		l = e + 1
		if l != 1024 {
			e = l
			continue
		}
		break
		break
	}
	return
}
func Fn62482(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, h, n, j, k, o, c, q, r, d, s, e, t, w, x, y i
	var z, A, B, f, C, D, g, b i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	if h == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, n, l1, h)
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 4)))
	if j != 0 {
		e = j
		goto d
	}
	k = 134
	o = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18527936, 4)))
	if c == o {
		b = k
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	d = m.T0[r].(func(*base.Module, i) i)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+360)) = d
	if d == 0 {
		b = k
		goto a
	}
	e = d
d:
	*I(p.Add(a, v(u(l0))+308)) = 0
	t = *I(p.Add(a, v(u(l0))+312))
	*I(p.Add(a, v(u(l0))+316)) = t
	Fn62547(m, l0+328)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+168))
	y = *I(p.Add(a, v(u(l0))+300))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	m.T0[A].(func(*base.Module, i, i, i, i, i, i))(m, e, l0+304, l0+40, x, l0+172, y)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	f = 134
	C = *I(p.Add(a, v(u(l0))+308))
	if C != 0 {
		b = f
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+316))
	g = *I(p.Add(a, v(u(l0))+312))
	if D == g {
		b = f
		goto a
	}
	if g == 0 {
		b = f
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = g
	b = 0
a:
	return b
b:
	return 0
}
func Fn62642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, r, h, k, c, d, s, t, w, e, x, l, n, o, y i
	var z, A, C, D, q i
	var E j
	_ = A
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if 1777 < u(g+-1) {
		h = f
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g<<2)), 18667152, 4)))
	h = r*24 + 14892656
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if k == 0 {
		goto c
	}
	c = k
	d = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	l = s
f:
	n = l & 65535
	o = n + -1
	if u(o) < 7 {
		goto g
	}
	if n != 0 {
		goto a
	}
	E = *J(p.Add(a, v(u(l0))+24))
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	A = m.T0[z].(func(*base.Module, i, j, i) i)(m, c, E, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto h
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
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(u(e)>>3))), 0, 1))))
	if i(u(x)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	l = e
	goto f
g:
	Fn63372(m, l0+32, o, c, h)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto a
	}
h:
	return 0
}
func Fn62871(m *base.Module, l0 int32) int32 {
	var q u
	a := m.M
	var d, w, e, f, Z, aa, ab, x, y, z, ac, ad, A, r, c, ae i
	var C, D, E, af, ag, F, G, ah, H, K, g, L, N, h, O, P i
	var ai, aj, Q, R i
	var s, S, T, k, V, ak, l, t, W, X, n, Y, al, o, am, an j
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD j
	var aE, aF, aG, aH, aI j
	_, _, _ = Z, aa, af
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 692, 4)))
	*I(p.Add(a, v(u(l0))+688)) = d
	if 1048575 < u(d) {
		goto c
	}
	w = d & 1023
	e = i(u(d) >> 10)
e:
	q++
	if q&4095 == 0 {
		base.SpinRelax()
	}
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e<<2, i(18642268), 4)))))
	if f != 0 {
		goto f
	}
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18642128), 4)))))
	return 137
g:
	ag = base.I32_div_s(r, i(704))
	F = ag + e<<10
	*I(p.Add(a, v(u(l0))+688)) = F
	*I(p.Add(a, v(u(l0))+692)) = F + 1
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	*B(p.Add(a, v(u(l0))+24)) = b(ah)
	H = l0 + 28
	K = c + 16
	if H == K {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 4)))
	if 191 < u(g+-1) {
		goto h
	}
	*I(p.Add(a, v(u(l0))+220)) = g
	if g == 0 {
		goto a
	}
	base.MemoryCopy(m, H, K, g)
a:
	L = l0 + 224
	N = c + 212
	if L == N {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 404, 4)))
	if 191 < u(h+-1) {
		goto i
	}
	*I(p.Add(a, v(u(l0))+416)) = h
	if h == 0 {
		goto b
	}
	base.MemoryCopy(m, L, N, h)
b:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 624, 8)))
	*J(p.Add(a, v(u(l0))+424)) = s
	O = *I(p.Add(a, v(u(l0))+12))
	if s == 0 {
		goto d
	}
	S = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 640, 8)))
	T = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 648, 8)))
	if v(T) < v(S) {
		goto d
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8)))
	*J(p.Add(a, v(u(l0))+456)) = k * T
	*J(p.Add(a, v(u(l0))+440)) = k * S
	V = *J(p.Add(a, v(u(c))+632))
	*J(p.Add(a, v(u(l0))+432)) = k * V
	ak = base.I64_div_u_s(V, s)
	*J(p.Add(a, v(u(l0))+448)) = k * ak
j:
	P = l0 + 464
	t = *J(p.Add(a, v(u(c))+408))
	if t == 0 {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = t
	W = *J(p.Add(a, v(u(c))+424))
	X = *J(p.Add(a, v(u(c))+432))
	if v(X) < v(W) {
		goto l
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8)))
	*J(p.Add(a, v(u(l0))+496)) = n * X
	*J(p.Add(a, v(u(l0))+480)) = n * W
	Y = *J(p.Add(a, v(u(c))+416))
	*J(p.Add(a, v(u(l0))+472)) = n * Y
	al = base.I64_div_u_s(Y, t)
	*J(p.Add(a, v(u(l0))+488)) = n * al
m:
	am = *J(p.Add(a, v(u(c))+440))
	*J(p.Add(a, v(u(l0))+504)) = am
	an = *J(p.Add(a, v(u(c))+448))
	*J(p.Add(a, v(u(l0))+512)) = an
	ao = *J(p.Add(a, v(u(c))+456))
	*J(p.Add(a, v(u(l0))+520)) = ao
	ap = *J(p.Add(a, v(u(c))+472))
	*J(p.Add(a, v(u(l0))+536)) = ap
	aq = *J(p.Add(a, v(u(c))+480))
	*J(p.Add(a, v(u(l0))+544)) = aq
	ar = *J(p.Add(a, v(u(c))+488))
	*J(p.Add(a, v(u(l0))+552)) = ar
	as = *J(p.Add(a, v(u(c))+496))
	*J(p.Add(a, v(u(l0))+560)) = as
	at = *J(p.Add(a, v(u(c))+504))
	*J(p.Add(a, v(u(l0))+568)) = at
	au = *J(p.Add(a, v(u(c))+464))
	*J(p.Add(a, v(u(l0))+528)) = au * 1000000
	av = *J(p.Add(a, v(u(c))+512))
	*J(p.Add(a, v(u(l0))+576)) = av
	aw = *J(p.Add(a, v(u(c))+520))
	*J(p.Add(a, v(u(l0))+584)) = aw
	ax = *J(p.Add(a, v(u(c))+528))
	*J(p.Add(a, v(u(l0))+592)) = ax
	ay = *J(p.Add(a, v(u(c))+536))
	*J(p.Add(a, v(u(l0))+600)) = ay
	az = *J(p.Add(a, v(u(c))+544))
	*J(p.Add(a, v(u(l0))+608)) = az
	aA = *J(p.Add(a, v(u(c))+552))
	*J(p.Add(a, v(u(l0))+616)) = aA
	aB = *J(p.Add(a, v(u(c))+560))
	*J(p.Add(a, v(u(l0))+624)) = aB
	aC = *J(p.Add(a, v(u(c))+568))
	*J(p.Add(a, v(u(l0))+632)) = aC
	aD = *J(p.Add(a, v(u(c))+576))
	*J(p.Add(a, v(u(l0))+640)) = aD
	aE = *J(p.Add(a, v(u(c))+584))
	*J(p.Add(a, v(u(l0))+648)) = aE
	aF = *J(p.Add(a, v(u(c))+592))
	*J(p.Add(a, v(u(l0))+656)) = aF * 1000
	aG = *J(p.Add(a, v(u(c))+600))
	*J(p.Add(a, v(u(l0))+664)) = aG
	aH = *J(p.Add(a, v(u(c))+608))
	*J(p.Add(a, v(u(l0))+672)) = aH
	aI = *J(p.Add(a, v(u(c))+616))
	*J(p.Add(a, v(u(l0))+680)) = aI
n:
	if G&3 != 2 {
		R = 134
		goto o
	}
	ai = 0
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if G == aj {
		goto p
	}
	Q = 134
q:
	R = Q
o:
	return R
c:
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18642128), 4)))))
	return 137
f:
	aa = 68
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	x = 704
	y = w * x
	z = ab + y
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	A = ac + ad*x
	if u(A) <= u(z) {
		goto r
	}
	r = y
	c = z
s:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if ae&3 == 2 {
		goto g
	}
	C = 704
	D = c + C
	if u(D) < u(A) {
		r = r + C
		c = D
		goto s
	}
r:
	E = e + 1
	if E != 1024 {
		w = 0
		e = E
		goto e
	}
	goto c
h:
	*I(p.Add(a, v(u(l0))+220)) = 0
	goto a
i:
	*I(p.Add(a, v(u(l0))+416)) = 0
	goto b
d:
	l = 0
	*J(p.Add(a, v(u(l0))+432)) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+456)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+448)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+440)), 0, 8))) = l
	goto j
k:
	base.MemoryFill(m, P, i(0), i(224))
	goto n
l:
	o = 0
	*J(p.Add(a, v(u(l0))+472)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+496)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+488)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+480)), 0, 8))) = o
	goto m
p:
	Q = ai
	goto q
}
func Fn63354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, k, b, l, n, d, o, q, r, e, f, s, t, w, g, x i
	var h, j, y, z, A, B, C, D, E i
	_, _ = q, D
	c = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4))) = l2
	if l1 == c {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	d = m.T0[n].(func(*base.Module, i, i, i, i, i) i)(m, l2, l0, l0+l1, l1, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	q = Fn28767(m, l4, l0, d, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(l4))+8))
	f = *I(p.Add(a, u(l4)))
	s = *I(p.Add(a, v(u(l4))+4))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	g = m.T0[w].(func(*base.Module, i, i, i) i)(m, e, f, f+s)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if u(g) < 4 {
		goto b
	}
	h = *I(p.Add(a, v(u(l4))+8))
	j = *I(p.Add(a, u(l4)))
	y = *I(p.Add(a, v(u(l4))+4))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 108, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	B = m.T0[A].(func(*base.Module, i, i, i, i) i)(m, h, j, j+y, g+-3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l4))+4)) = B
	D = Fn28764(m, l4, 1378229, 3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn63585(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, l, z, d, A, n, g, o, B, C, q, D, r, h, s, E i
	var F, b, G, H, K, L, N, c i
	var k, t, w, e, x, O, f j
	_, _ = K, N
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	if l == 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, z, l1, l)
d:
	d = 134
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 4)))
	switch A + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		c = d
	}
a:
	return c
b:
	c = 0
	goto a
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 468, 4)))
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(r)>>8)&16777212, i(18642268), 4)))))
	if h == 0 {
		c = d
		goto a
	}
	s = r & 1023
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(72), 4)))))
	if u(E) <= u(s) {
		c = d
		goto a
	}
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(68), 4)))))
	b = F + s*704
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if G&3 != 2 {
		c = d
		goto a
	}
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	K = Fn63361(m, l0+24, b)
	a = m.M
	k = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 624, 8)))
	*J(p.Add(a, v(u(l0))+424)) = k
	if k == 0 {
		goto c
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 640, 8)))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 648, 8)))
	if v(w) < v(t) {
		goto c
	}
	L = *I(p.Add(a, v(u(l0))+12))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	*J(p.Add(a, v(u(l0))+456)) = e * w
	*J(p.Add(a, v(u(l0))+440)) = e * t
	x = *J(p.Add(a, v(u(b))+632))
	*J(p.Add(a, v(u(l0))+432)) = e * x
	O = base.I64_div_u_s(x, k)
	*J(p.Add(a, v(u(l0))+448)) = e * O
g:
	if H&3 != 2 {
		goto h
	}
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
h:
	goto b
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 468, 4)))
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(n)>>10)&4194300, i(18576192), 4)))))
	if g == 0 {
		c = d
		goto a
	}
	o = n & 4095
	B = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(72), 4)))))
	if u(B) <= u(o) {
		c = d
		goto a
	}
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	q = C + o*704
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4)))))
	if D&3 != 2 {
		c = d
		goto a
	}
	Fn63582(m, l0, q)
	a = m.M
	goto b
c:
	f = 0
	*J(p.Add(a, v(u(l0))+432)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+456)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+448)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+440)), 0, 8))) = f
	goto g
}
func Fn63636(m *base.Module, l0 int32) int32 {
	var w u
	a := m.M
	var d, D, e, f, ai, aj, ak, E, F, G, al, am, H, x, c, an i
	var K, L, N, ao, ap, O, P, Q, g, h, aq, R, S, k, T, V i
	var l, ar, y, W, as, at, X, Y i
	var au, av, aw, ax, z, Z, aa, n, ab, ay, o, A, ac, ad, q, ae j
	var az, r, C, af, ag, s, ah, aA, t, aB, aC, aD, aE, aF, aG, aH j
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX j
	_, _, _ = ai, aj, ao
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2828, 4)))
	*I(p.Add(a, v(u(l0))+2824)) = d
	if 1048575 < u(d) {
		goto c
	}
	D = d & 1023
	e = i(u(d) >> 10)
h:
	w++
	if w&4095 == 0 {
		base.SpinRelax()
	}
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e<<2, i(18536824), 4)))))
	if f != 0 {
		goto i
	}
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18536684), 4)))))
	return 137
j:
	ap = base.I32_div_s(x, i(1984))
	O = ap + e<<10
	*I(p.Add(a, v(u(l0))+2824)) = O
	P = 1
	*I(p.Add(a, v(u(l0))+2828)) = O + P
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	au = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, v(u(l0))+24)) = au
	av = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	*J(p.Add(a, v(u(l0))+32)) = av
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1256, 8)))
	*J(p.Add(a, v(u(l0))+2096)) = aw
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1264, 8)))
	*J(p.Add(a, v(u(l0))+2104)) = ax
	g = *I(p.Add(a, v(u(c))+224))
	*I(p.Add(a, v(u(l0))+1064)) = g
	if g < P {
		goto d
	}
	if g == 0 {
		goto d
	}
	base.MemoryCopy(m, l0+40, c+32, g)
d:
	h = *I(p.Add(a, v(u(c))+1252))
	*I(p.Add(a, v(u(l0))+2092)) = h
	if h < 1 {
		goto e
	}
	if h == 0 {
		goto e
	}
	base.MemoryCopy(m, l0+1068, c+228, h)
e:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1272, 1))))
	*B(p.Add(a, v(u(l0))+2112)) = b(aq)
	R = l0 + 2312
	S = c + 1472
	if R == S {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1664, 4)))
	if 191 < u(k+-1) {
		goto k
	}
	*I(p.Add(a, v(u(l0))+2504)) = k
	if k == 0 {
		goto a
	}
	base.MemoryCopy(m, R, S, k)
a:
	T = l0 + 2116
	V = c + 1276
	if T == V {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1468, 4)))
	if 191 < u(l+-1) {
		goto l
	}
	*I(p.Add(a, v(u(l0))+2308)) = l
	if l == 0 {
		goto b
	}
	base.MemoryCopy(m, T, V, l)
b:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1736, 1))))
	*B(p.Add(a, v(u(l0))+2592)) = b(ar)
	z = *J(p.Add(a, v(u(c))+1672))
	*J(p.Add(a, v(u(l0))+2512)) = z
	y = *I(p.Add(a, v(u(l0))+12))
	if z == 0 {
		goto f
	}
	Z = *J(p.Add(a, v(u(c))+1688))
	aa = *J(p.Add(a, v(u(c))+1696))
	if v(aa) < v(Z) {
		goto f
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	*J(p.Add(a, v(u(l0))+2544)) = n * aa
	*J(p.Add(a, v(u(l0))+2528)) = n * Z
	ab = *J(p.Add(a, v(u(c))+1680))
	*J(p.Add(a, v(u(l0))+2520)) = n * ab
	ay = base.I64_div_u_s(ab, z)
	*J(p.Add(a, v(u(l0))+2536)) = n * ay
m:
	A = *J(p.Add(a, v(u(c))+1704))
	*J(p.Add(a, v(u(l0))+2552)) = A
	if A == 0 {
		goto g
	}
	ac = *J(p.Add(a, v(u(c))+1720))
	ad = *J(p.Add(a, v(u(c))+1728))
	if v(ad) < v(ac) {
		goto g
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	*J(p.Add(a, v(u(l0))+2584)) = q * ad
	*J(p.Add(a, v(u(l0))+2568)) = q * ac
	ae = *J(p.Add(a, v(u(c))+1712))
	*J(p.Add(a, v(u(l0))+2560)) = q * ae
	az = base.I64_div_u_s(ae, A)
	*J(p.Add(a, v(u(l0))+2576)) = q * az
n:
	W = l0 + 2600
	C = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1744, 8)))
	if C == 0 {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = C
	af = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1760, 8)))
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1768, 8)))
	if v(ag) < v(af) {
		goto p
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	*J(p.Add(a, v(u(l0))+2632)) = s * ag
	*J(p.Add(a, v(u(l0))+2616)) = s * af
	ah = *J(p.Add(a, v(u(c))+1752))
	*J(p.Add(a, v(u(l0))+2608)) = s * ah
	aA = base.I64_div_u_s(ah, C)
	*J(p.Add(a, v(u(l0))+2624)) = s * aA
q:
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1776, 8)))
	*J(p.Add(a, v(u(l0))+2640)) = aB
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1784, 8)))
	*J(p.Add(a, v(u(l0))+2648)) = aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1792, 8)))
	*J(p.Add(a, v(u(l0))+2656)) = aD
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1808, 8)))
	*J(p.Add(a, v(u(l0))+2672)) = aE
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1816, 8)))
	*J(p.Add(a, v(u(l0))+2680)) = aF
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1824, 8)))
	*J(p.Add(a, v(u(l0))+2688)) = aG
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1832, 8)))
	*J(p.Add(a, v(u(l0))+2696)) = aH
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1840, 8)))
	*J(p.Add(a, v(u(l0))+2704)) = aI
	aJ = *J(p.Add(a, v(u(c))+1800))
	*J(p.Add(a, v(u(l0))+2664)) = aJ * 1000000
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1848, 8)))
	*J(p.Add(a, v(u(l0))+2712)) = aK
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1856, 8)))
	*J(p.Add(a, v(u(l0))+2720)) = aL
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1864, 8)))
	*J(p.Add(a, v(u(l0))+2728)) = aM
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1872, 8)))
	*J(p.Add(a, v(u(l0))+2736)) = aN
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1880, 8)))
	*J(p.Add(a, v(u(l0))+2744)) = aO
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1888, 8)))
	*J(p.Add(a, v(u(l0))+2752)) = aP
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1896, 8)))
	*J(p.Add(a, v(u(l0))+2760)) = aQ
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1904, 8)))
	*J(p.Add(a, v(u(l0))+2768)) = aR
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1912, 8)))
	*J(p.Add(a, v(u(l0))+2776)) = aS
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1920, 8)))
	*J(p.Add(a, v(u(l0))+2784)) = aT
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1928, 8)))
	*J(p.Add(a, v(u(l0))+2792)) = aU * 1000
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1936, 8)))
	*J(p.Add(a, v(u(l0))+2800)) = aV
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1944, 8)))
	*J(p.Add(a, v(u(l0))+2808)) = aW
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1952, 8)))
	*J(p.Add(a, v(u(l0))+2816)) = aX
r:
	if Q&3 != 2 {
		Y = 134
		goto s
	}
	as = 0
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if Q == at {
		goto t
	}
	X = 134
u:
	Y = X
s:
	return Y
c:
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18536684), 4)))))
	return 137
i:
	aj = 68
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	E = 1984
	F = D * E
	G = ak + F
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	H = al + am*E
	if u(H) <= u(G) {
		goto v
	}
	x = F
	c = G
w:
	w++
	if w&16383 == 0 {
		base.SpinRelax()
	}
	an = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if an&3 == 2 {
		goto j
	}
	K = 1984
	L = c + K
	if u(L) < u(H) {
		x = x + K
		c = L
		goto w
	}
v:
	N = e + 1
	if N != 1024 {
		D = 0
		e = N
		goto h
	}
	goto c
k:
	*I(p.Add(a, v(u(l0))+2504)) = 0
	goto a
l:
	*I(p.Add(a, v(u(l0))+2308)) = 0
	goto b
f:
	o = 0
	*J(p.Add(a, v(u(l0))+2520)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2544)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2536)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2528)), 0, 8))) = o
	goto m
g:
	r = 0
	*J(p.Add(a, v(u(l0))+2560)) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2584)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2576)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2568)), 0, 8))) = r
	goto n
o:
	base.MemoryFill(m, W, i(0), i(224))
	goto r
p:
	t = 0
	*J(p.Add(a, v(u(l0))+2608)) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2632)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2624)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2616)), 0, 8))) = t
	goto q
t:
	X = as
	goto u
}
func Fn63719(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, c, y, f, o, q, g, z, r, h, k, s, A, C, e, l i
	var d, t i
	var w, n j
	x = m.G0
	c = x - 1504
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if y == 0 {
		goto c
	}
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1248, 8))) = w
	f = 0
	*I(p.Add(a, v(u(c))+1244)) = f
	*I(p.Add(a, v(u(c))+216)) = f
	*B(p.Add(a, v(u(c))+208)) = b(f)
	*J(p.Add(a, v(u(c))+200)) = w
	base.MemoryFill(m, c+1348, i(0), i(36))
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1500)), 0, 4))) = o
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1492)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1484)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1476, 8))) = n
	q = l1 + 1516
	g = Fn9478(m, q)
	a = m.M
	*I(p.Add(a, v(u(c))+192)) = g
	if g == o {
		goto d
	}
	base.MemoryCopy(m, c, q, g)
d:
	z = *I(p.Add(a, v(u(c))+192))
	r = l0 + 49
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 4)))
	k = i(*B(p.Add(a, v(u(l0))+48)))
	s = *I(p.Add(a, v(u(l0))+44))
	if s != 0 {
		goto e
	}
	if k != 0 {
		l = 0 & k
		goto b
	}
	if h == z {
		goto f
	}
	d = 0
a:
	if d == 0 {
		t = f
		goto g
	}
c:
	t = 1
g:
	m.G0 = c + 1504
	return t
b:
	d = l
	goto a
e:
	if k == 0 {
		goto h
	}
	e = 1
i:
	switch s + -1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	default:
		l = 0
		goto b
	}
f:
	A = Fn9479(m, c, r, h)
	a = m.M
	d = base.B2i32(A == 0)
	goto a
h:
	C = Fn9479(m, c, r, h)
	a = m.M
	e = C
	goto i
l:
	l = base.B2i32(0 < e)
	goto b
m:
	d = i(u(e) >> 31)
	goto a
k:
	d = base.B2i32(e < 1)
	goto a
j:
	d = base.B2i32(-1 < e)
	goto a
}
func Fn63973(m *base.Module, l0 int32) int32 {
	var j u
	a := m.M
	var d, l, e, f, G, H, J, n, o, q, K, L, r, k, c, N i
	var s, t, w, O, P, x, y, Q, z, A, g, C, D, h, R, S i
	var E, F i
	_, _, _ = G, H, O
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 428, 4)))
	*I(p.Add(a, v(u(l0))+424)) = d
	if 131071 < u(d) {
		goto c
	}
	l = d & 127
	e = i(u(d) >> 7)
d:
	j++
	if j&4095 == 0 {
		base.SpinRelax()
	}
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e<<2, i(18532524), 4)))))
	if f != 0 {
		goto e
	}
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18532384), 4)))))
	return 137
f:
	P = base.I32_div_s(k, i(448))
	x = P + e<<7
	*I(p.Add(a, v(u(l0))+424)) = x
	*I(p.Add(a, v(u(l0))+428)) = x + 1
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	*B(p.Add(a, v(u(l0))+20)) = b(Q)
	z = l0 + 24
	A = c + 8
	if z == A {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4)))
	if 191 < u(g+-1) {
		goto g
	}
	*I(p.Add(a, v(u(l0))+216)) = g
	if g == 0 {
		goto a
	}
	base.MemoryCopy(m, z, A, g)
a:
	C = l0 + 220
	D = c + 204
	if C == D {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4)))
	if 191 < u(h+-1) {
		goto h
	}
	*I(p.Add(a, v(u(l0))+412)) = h
	if h == 0 {
		goto b
	}
	base.MemoryCopy(m, C, D, h)
b:
	*I(p.Add(a, v(u(l0))+420)) = c + 401
	*I(p.Add(a, v(u(l0))+416)) = c + 400
	if y&3 != 2 {
		F = 134
		goto i
	}
	R = 0
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if y == S {
		goto j
	}
	E = 134
k:
	F = E
i:
	return F
c:
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18532384), 4)))))
	return 137
e:
	H = 68
	J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	n = 448
	o = l * n
	q = J + o
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	r = K + L*n
	if u(r) <= u(q) {
		goto l
	}
	k = o
	c = q
m:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if N&3 == 2 {
		goto f
	}
	s = 448
	t = c + s
	if u(t) < u(r) {
		k = k + s
		c = t
		goto m
	}
l:
	w = e + 1
	if w != 1024 {
		l = 0
		e = w
		goto d
	}
	goto c
g:
	*I(p.Add(a, v(u(l0))+216)) = 0
	goto a
h:
	*I(p.Add(a, v(u(l0))+412)) = 0
	goto b
j:
	E = R
	goto k
}
func Fn64150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, e, b, w, f, x, y, z, h, A, l, n, o, B, C i
	var q, D, r, s, E, F, t, c i
	var G j
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4)))))
	d = 134
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18699172, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if u(b) < u(e) {
		c = d
		goto a
	}
	w = *I(p.Add(a, k[47]))
	if u(e+w<<8) <= u(b) {
		c = d
		goto a
	}
	if b == 0 {
		c = d
		goto a
	}
	if (b-e)&255 != 0 {
		c = d
		goto a
	}
	f = b + 24
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	if x != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = f
b:
	s = 128
d:
	G = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = G
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f+s)), 0, 4)))
	*I(p.Add(a, v(u(l0))+28)) = E
	if g&3 != 2 {
		c = d
		goto a
	}
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4)))))
	if g == F {
		goto e
	}
	t = 134
f:
	c = t
a:
	return c
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	z = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(z+384)), 0, 4)))
	if h != 0 {
		goto g
	}
	l = 0
h:
	n = *I(p.Add(a, v(u(b))+156))
	if u(l+-1) < u(y) {
		goto i
	}
	o = f
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = o
	if n == 0 {
		goto b
	}
	B = *I(p.Add(a, v(u(b))+164))
	C = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(C+384)), 0, 4)))
	if q != 0 {
		goto k
	}
	r = 0
l:
	if u(r+-1) < u(B) {
		s = 136
		goto d
	}
	goto b
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1968, 4)))
	l = A
	goto h
i:
	o = n
	goto j
k:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1968, 4)))
	r = D
	goto l
e:
	t = 0
	goto f
}
func Fn64339(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, r, H, d, s, n, t, K, L, f, N, O, P, Q, w, R i
	var S, T, V, W, h, X, x, Y, e, y, Z, z, g, A, o, C i
	var aa, D, E, ab, l, ac, F, q, c i
	var ad j
	_ = X
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	if r == 0 {
		goto d
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, H, l1, r)
d:
	d = 134
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004472, 4)))
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(s)>>6)&67108860, i(18574988), 4)))))
	if n == 0 {
		c = d
		goto a
	}
	t = s & 255
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(72), 4)))))
	if u(K) <= u(t) {
		c = d
		goto a
	}
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4)))))
	f = L + t*3904
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(464), 4)))))
	if N&3 != 2 {
		c = d
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004476, 4)))
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(464), 4)))))
	if P&3 != 2 {
		c = d
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 3752, 4)))
	if Q == 0 {
		c = d
		goto a
	}
	w = l0 + 24
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 32, 4)))
	T = m.T0[S].(func(*base.Module, i, i, i) i)(m, w, f, O)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto e
	}
	if T != 0 {
		c = d
		goto a
	}
	W = *I(p.Add(a, v(u(l0))+68))
	h = *I(p.Add(a, v(u(l0))+60))
	X = base.B2i32(h < 0)
	if h < 0 {
		goto f
	}
	x = h
g:
	if x == 0 {
		c = d
		goto a
	}
	Y = *I(p.Add(a, v(u(l0))+64))
	if h < 0 {
		goto h
	}
	e = l0 + 64
i:
	if e == 0 {
		c = d
		goto a
	}
	y = 134
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4584, 1))))
	if Z != 1 {
		q = y
		goto b
	}
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(464), 4)))))
	ad = *J(p.Add(a, v(u(f))+504))
	*J(p.Add(a, v(u(l0))+v(k[48]))) = ad
	g = *I(p.Add(a, v(u(e))+68))
	A = 64
	if u(g) < u(A) {
		goto j
	}
	o = A
k:
	*I(p.Add(a, v(u(l0))+v(k[49]))) = o
	C = l0 + 1003368
	if g == 0 {
		D = o
		goto l
	}
	if g == 0 {
		goto m
	}
	base.MemoryCopy(m, C, e, g)
m:
	aa = *I(p.Add(a, v(u(l0))+v(k[49])))
	D = aa
l:
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C+D)), 0, 1))) = b(E)
	ab = *I(p.Add(a, v(u(e))+1112))
	l = *I(p.Add(a, v(u(e))+1100))
	if l == E {
		goto c
	}
	if l == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+1003440, e+72, l)
c:
	*I(p.Add(a, v(u(l0))+v(k[50]))) = ab
	*I(p.Add(a, v(u(l0))+v(k[51]))) = l
	if z&3 != 2 {
		q = y
		goto b
	}
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(464), 4)))))
	if z == ac {
		goto n
	}
	F = 134
o:
	q = F
b:
	c = q
a:
	return c
e:
	return 0
f:
	x = W
	goto g
h:
	e = Y
	goto i
j:
	o = g
	goto k
n:
	F = 0
	goto o
}
func Fn64654(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, n, o, q, r, s, t, w, x j
	var b, c, d, y, z, e, f, g, A, B, C, D, E, h i
	_ = D
	if l0 == l1 {
	} else {
		k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = k
		b = 24
		l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 8))) = l
		c = 16
		n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = n
		o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = o
		d = 32
		q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = q
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = y
		z = *I(p.Add(a, v(u(l1))+40))
		*I(p.Add(a, v(u(l0))+40)) = z
		r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = r
		e = 72
		s = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8))) = s
		f = 56
		t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8))) = t
		g = 64
		w = *J(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8))) = w
		x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = x
		A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = A
		B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = B
		C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = C
		D = 100
		E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(100), 4)))))
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(100), 4))), u(E))
		h = 104
		base.MemoryCopy(m, l0+h, l1+h, i(36))
	}
	return l0
}
func Fn65745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, d, c, j, l, Z, x, f, y, aa, z, ab, A, C, ac, ad i
	var ae, af, D, E, q, ag, ah, r, s, F, n, ai, G, g, H, aj i
	var J, ak, K, L, al, am, an, ao, N, O, t, P, ap, Q, o, aq i
	var R, h, S, ar, T, as, U, V, at, au, av, aw, W, X, w, e i
	Y = m.G0
	d = Y - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0
	*I(p.Add(a, v(u(d))+8)) = l2
	if l2 != 0 {
		goto g
	}
	c = 0
h:
	j = 1
	switch l1 + -32 {
	case 0:
		goto i
	default:
		e = j
	case 4:
		goto b
	case 6:
		goto j
	}
a:
	m.G0 = d + 16
	return e
g:
	c = d + 8
	goto h
c:
	e = 0
	goto a
b:
	r = 1
	s = -16
k:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(k[52]))), 0, 4)))
	n = d + 12
	if F < 1 {
		goto l
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	G = F
	g = ai
m:
	H = 1
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(aj<<2)), 14721360, 4)))
	if J == -1 {
		t = H
		goto d
	}
	*I(p.Add(a, u(n))) = g + 1
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ak<<2)), 14721360, 4)))
	if K == -1 {
		t = H
		goto d
	}
	L = g + 2
	*I(p.Add(a, u(n))) = L
	if c == 0 {
		N = L
		goto n
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	am = K + J<<4
	*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))) = b(am)
	an = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = an + 1
	ao = *I(p.Add(a, u(n)))
	N = ao
n:
	O = G + -1
	if O != 0 {
		G = O
		g = N
		goto m
	}
l:
	t = 0
d:
	if t != 0 {
		e = r
		goto a
	}
	P = *I(p.Add(a, v(u(d))+12))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if ap != 45 {
		e = r
		goto a
	}
	*I(p.Add(a, v(u(d))+12)) = P + 1
	Q = s + 4
	if Q != 0 {
		s = Q
		goto k
	}
	o = d + 12
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	R = 6
	h = aq
o:
	S = 1
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(ar<<2)), 14721360, 4)))
	if T == -1 {
		w = S
		goto e
	}
	*I(p.Add(a, u(o))) = h + 1
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 1))))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(as<<2)), 14721360, 4)))
	if U == -1 {
		w = S
		goto e
	}
	V = h + 2
	*I(p.Add(a, u(o))) = V
	if c == 0 {
		W = V
		goto p
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	au = U + T<<4
	*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))) = b(au)
	av = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = av + 1
	aw = *I(p.Add(a, u(o)))
	W = aw
p:
	X = R + -1
	if X != 0 {
		R = X
		h = W
		goto o
	}
	w = 0
e:
	if w != 0 {
		e = r
		goto a
	}
	goto c
j:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if ag != 123 {
		e = j
		goto a
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 37, 1))))
	if ah != 125 {
		e = j
		goto a
	}
	*I(p.Add(a, v(u(d))+12)) = l0 + 1
	goto b
i:
	l = d + 12
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	x = 16
	f = Z
q:
	y = 1
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aa<<2)), 14721360, 4)))
	if z == -1 {
		q = y
		goto f
	}
	*I(p.Add(a, u(l))) = f + 1
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ab<<2)), 14721360, 4)))
	if A == -1 {
		q = y
		goto f
	}
	C = f + 2
	*I(p.Add(a, u(l))) = C
	if c == 0 {
		D = C
		goto r
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ad = A + z<<4
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))) = b(ad)
	ae = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = ae + 1
	af = *I(p.Add(a, u(l)))
	D = af
r:
	E = x + -1
	if E != 0 {
		x = E
		f = D
		goto q
	}
	q = 0
f:
	if q == 0 {
		goto c
	}
	e = j
	goto a
}
func Fn65997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var z, k, X, Y, d, e, F, Z, f, G, H, aQ, aa, ab, ac, n i
	var o, ad, ae, af, ag, ah, q, r, ai, aj, ak, K, al, L, N, aR i
	var am, an, C, ao, ap, aq, ar, A, c, g, D, O, P, aS, as, at i
	var au, aT, aU, aV, aW, av, aX, aw, aY, aZ, s, ax, ay, h, l, az i
	var Q, R, aA, aB, t, w, aC, aD, aE, aF, S, T, aG, aH, x, y i
	var aI, aJ, aK, U, aL, V, W, a0, aM, aN, E, aO, aP i
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg j
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br j
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	k = *I(p.Add(a, u(l2)))
	X = z + k
	if u(l1-l0) < u(X) {
		E = -70
		goto c
	}
	Y = -20
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if u(l4-d) < u(k) {
		E = Y
		goto c
	}
	e = l0 + k
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	Z = e - F
	f = l1 + -32
	if 7 < k {
		goto e
	}
	if k < 1 {
		goto b
	}
	G = l0
	H = d
f:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(aQ)
	aa = 1
	ab = G + aa
	if u(ab) < u(e) {
		G = ab
		H = H + aa
		goto f
	}
b:
	*I(p.Add(a, u(l3))) = d + k
	if u(e-l5) < u(F) {
		goto g
	}
	A = z
	c = e
	g = Z
h:
	D = c + A
	if 7 < A {
		goto i
	}
	if A < 1 {
		goto a
	}
	O = c
	P = g
j:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(aS)
	as = 1
	at = O + as
	if u(at) < u(D) {
		O = at
		P = P + as
		goto j
	}
a:
	E = X
c:
	return E
e:
	if u(f) < u(e) {
		goto k
	}
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	ac = 8
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(d+ac)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+ac)), 0, 8))) = a2
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = a1
	if u(k) < 17 {
		goto b
	}
	n = d + 32
	o = l0 + 16
l:
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(n+-16)), 0, 8)))
	ad = 8
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(n+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+ad)), 0, 8))) = a4
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = a3
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(n+ad)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+24)), 0, 8))) = a6
	*J(p.Add(a, base.MemoryEA(m, v(u(o+16)), 0, 8))) = a5
	ae = 32
	af = o + ae
	if u(af) < u(l0+k) {
		n = n + ae
		o = af
		goto l
	}
	goto b
k:
	if u(l0) <= u(f) {
		goto m
	}
	K = l0
	al = d
n:
	if u(e) <= u(K) {
		goto b
	}
	L = K
	N = al
o:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(aR)
	am = 1
	an = L + am
	if u(an) < u(e) {
		L = an
		N = N + am
		goto o
	}
	goto b
m:
	ag = f - l0
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	ah = 8
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(d+ah)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+ah)), 0, 8))) = a8
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = a7
	if ag < 17 {
		goto p
	}
	q = l0 + 16
	r = d + 32
q:
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(r+-16)), 0, 8)))
	ai = 8
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(r+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+ai)), 0, 8))) = ba
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = a9
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(r+ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+24)), 0, 8))) = bc
	*J(p.Add(a, base.MemoryEA(m, v(u(q+16)), 0, 8))) = bb
	aj = 32
	ak = q + aj
	if u(ak) < u(f) {
		q = ak
		r = r + aj
		goto q
	}
p:
	K = f
	al = d + ag
	goto n
g:
	if u(e-l6) < u(F) {
		E = Y
		goto c
	}
	C = Z - l5
	ao = l7 + C
	ap = C + z
	if 0 < ap {
		goto r
	}
	if z == 0 {
		goto a
	}
	base.MemoryCopy(m, e, ao, z)
	goto a
r:
	aq = 0
	ar = aq - C
	if ar == aq {
		goto s
	}
	base.MemoryCopy(m, e, ao, ar)
s:
	A = ap
	c = e - C
	g = l5
	goto h
i:
	au = c - g
	if 7 < u(au) {
		goto t
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(aT)
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(aU)
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(aV)
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(aW)
	av = au << 2
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 14733328, 4)))
	aw = g + aX
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aY
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 14733360, 4)))
	s = aw - aZ
u:
	ax = A + -8
	ay = 8
	h = c + ay
	l = s + ay
	if u(f) < u(D) {
		goto v
	}
	az = h + ax
	if 15 < h-l {
		goto w
	}
	Q = h
	R = l
x:
	be = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = be
	aA = 8
	aB = Q + aA
	if u(aB) < u(az) {
		Q = aB
		R = R + aA
		goto x
	}
	goto a
t:
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = bd
	s = g
	goto u
v:
	if u(h) <= u(f) {
		goto y
	}
	U = h
	aL = l
z:
	if u(D) <= u(U) {
		goto a
	}
	V = U
	W = aL
A:
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(a0)
	aM = 1
	aN = V + aM
	if u(aN) < u(D) {
		V = aN
		W = W + aM
		goto A
	}
	goto a
w:
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	aO = 16
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(s+aO)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aO)), 0, 8))) = bg
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = bf
	if u(ax) < 17 {
		goto a
	}
	t = s + 40
	w = c + 24
B:
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(t+-16)), 0, 8)))
	aC = 8
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(t+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w+aC)), 0, 8))) = bi
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = bh
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(t+aC)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w+24)), 0, 8))) = bk
	*J(p.Add(a, base.MemoryEA(m, v(u(w+16)), 0, 8))) = bj
	aD = 32
	aE = w + aD
	if u(aE) < u(az) {
		t = t + aD
		w = aE
		goto B
	}
	goto a
y:
	aF = f - h
	if 15 < h-l {
		goto C
	}
	S = h
	T = l
D:
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = bl
	aG = 8
	aH = S + aG
	if u(aH) < u(f) {
		S = aH
		T = T + aG
		goto D
	}
d:
	U = f
	aL = l + aF
	goto z
C:
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	aP = 16
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(s+aP)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aP)), 0, 8))) = bn
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = bm
	if aF < 17 {
		goto d
	}
	x = c + 24
	y = s + 40
E:
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(y+-16)), 0, 8)))
	aI = 8
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(y+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+aI)), 0, 8))) = bp
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = bo
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	br = *J(p.Add(a, base.MemoryEA(m, v(u(y+aI)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+24)), 0, 8))) = br
	*J(p.Add(a, base.MemoryEA(m, v(u(x+16)), 0, 8))) = bq
	aJ = 32
	aK = x + aJ
	if u(aK) < u(f) {
		x = aK
		y = y + aJ
		goto E
	}
	goto d
	goto d
}
func Fn66121(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, q, r, c, d, s, t, w, x, y, z, A, g, h, B, C i
	var j, D, k, E, F, G, b, H, l, J, K, n, e, o i
	_, _ = x, E
	f = 0
	q = m.G0
	r = 16
	c = q - r
	m.G0 = c
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4)))))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if s == f {
		g = f
	} else {
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		*I(p.Add(a, v(u(d))+4)) = t
		w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
		x = 20
		y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4)))))
		z = w - d + y + -16
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(z))
		A = *I(p.Add(a, v(u(d))+8))
		g = A
	}
	h = 8
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 4)))
	if l2 != 0 {
		j = h
	} else {
		j = 0
	}
	Fn66116(m, c+h, C&-8, g, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		return
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	E = 24
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(24), 4)))))
	G = k + F
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(24), 4))), u(G))
	b = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = k
	H = 0
	*I(p.Add(a, v(u(b))+4)) = H
	*I(p.Add(a, u(b))) = d
	l = 16
	J = b + l
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(J))
	K = *I(p.Add(a, v(u(b))+8))
	n = -8
	e = b + K&n
	*I(p.Add(a, v(u(l0))+4)) = e
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4))), u(b))
	o = e + n
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = l1
	m.G0 = c + l
	return
}
func Fn66210(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, g, d, h, e, k, l, n, o, b, q, z, A, B, C, c i
	var r, D, s, E, F, t, G, f, w, H, x, K i
	var L, N j
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = l0 + 8
	d = *I(p.Add(a, v(u(l0))+4))
	if d != 0 {
		goto d
	}
	h = g
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = 1
	if l2 < k {
		b = k
		goto a
	}
	if d <= 1073741819 {
		goto f
	}
	b = 2147483647
a:
	q = b << 3
	if e != 0 {
		goto g
	}
	z = Fn9012(m, q+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto h
	}
	c = z
	r = b & 536870911
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = e
	D = *I(p.Add(a, v(u(l0))+4))
	if D < 1 {
		goto b
	}
	if l1 < 1 {
		goto c
	}
	s = l1 << 3
	if s == 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	base.MemoryCopy(m, c+8, E, s)
c:
	F = *I(p.Add(a, v(u(l0))+4))
	t = F<<3 + 8
	G = *I(p.Add(a, v(u(l0))+8))
	f = G + -8
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if w != 0 {
		goto j
	}
	Fn9018(m, f, t)
	a = m.M
b:
	*I(p.Add(a, v(u(l0))+4)) = r
	*I(p.Add(a, v(u(l0))+8)) = c + 8
	return
d:
	h = y + -8
	goto e
f:
	l = 1
	n = d<<(uint(l)%32) | l
	if l2 < n {
		goto k
	}
	o = l2
l:
	b = o
	goto a
k:
	o = n
	goto l
g:
	B = Fn66127(m, e, (q+15)&-8)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		c = B
		r = b
		goto i
	}
h:
	return
j:
	H = m.G1
	x = H + 576
	L = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	if L != N {
		goto m
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	Fn66209(m, K, f, t)
	a = m.M
m:
	goto b
}
func Fn66212(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, g, d, h, e, k, l, n, b, o, y, z, A, B, c, q i
	var C, r, D, E, s, F, f, t, G, w, H i
	var K, L j
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = l0 + 8
	d = *I(p.Add(a, v(u(l0))+4))
	if d != 0 {
		goto d
	}
	h = g
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = 2
	if l2 < k {
		b = k
		goto a
	}
	if d <= 1073741819 {
		goto f
	}
	b = 2147483647
a:
	o = b << 2
	if e != 0 {
		goto g
	}
	y = Fn9012(m, o+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	c = y
	q = b & 1073741823
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = e
	C = *I(p.Add(a, v(u(l0))+4))
	if C < 1 {
		goto b
	}
	if l1 < 1 {
		goto c
	}
	r = l1 << 2
	if r == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	base.MemoryCopy(m, c+8, D, r)
c:
	E = *I(p.Add(a, v(u(l0))+4))
	s = E<<2 + 8
	F = *I(p.Add(a, v(u(l0))+8))
	f = F + -8
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if t != 0 {
		goto j
	}
	Fn9018(m, f, s)
	a = m.M
b:
	*I(p.Add(a, v(u(l0))+4)) = q
	*I(p.Add(a, v(u(l0))+8)) = c + 8
	return
d:
	h = x + -8
	goto e
f:
	l = d<<1 + 2
	if l2 < l {
		goto k
	}
	n = l2
l:
	b = n
	goto a
k:
	n = l
	goto l
g:
	A = Fn66127(m, e, (o+15)&-8)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		c = A
		q = b
		goto i
	}
h:
	return
j:
	G = m.G1
	w = G + 576
	K = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	if K != L {
		goto m
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	Fn66209(m, H, f, s)
	a = m.M
m:
	goto b
}
func Fn66334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, c, e, l, n, f, o, q, d, r, s, t, w, g i
	var x, y, z j
	k = m.G0
	c = k - 32
	m.G0 = c
	e = m.G4
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l
	Fn66485(m, c+20)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = Fn9012(m, 30252)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = q
	x = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8)))
	*J(p.Add(a, v(u(c))+8)) = x
	d = Fn66333(m, f, l1, l2, l3, c+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = d
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 82, 1))) = b(g)
	*H(p.Add(a, v(u(d))+80)) = h(g)
	m.G0 = c + 32
	return l0
a:
	t = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = w
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	return 0
b:
	s = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, f, 30252)
	a = m.M
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	goto a
}
func Fn66479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var x, a, e, f, g, h, j, k, l, y, n, o, q, d, r, s i
	var c, z, t, w i
	x = m.G0
	a = x - 16
	m.G0 = a
	if u(l0) <= u(l1) {
		k = 0
	} else {
		e = l0
		f = 0
		for {
			g = 1
			h = f + g
			j = i(u(e) >> (uint(g) % 32))
			if u(l1) < u(j) {
				e = j
				f = h
				continue
			}
			break
			break
		}
		k = h
	}
	l = i(u(l0+-20) >> 2)
	if l2 != 0 {
		y = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
		n = 0
		o = y
		for {
			q = n + 1
			d = o*1103515245 + 12345
			if d&1073741824 == 0 {
				n = q
				o = d
				continue
			}
			break
			break
		}
		*I(p.Add(b, u(l2))) = d
		r = q
	} else {
		r = 1
	}
	s = r + k
	if u(s) < u(l) {
		c = s
	} else {
		c = l
	}
	if c != 0 {
		m.G0 = a + 16
		t = 29
		if u(c) < u(t) {
			w = c
		} else {
			w = t
		}
		return w
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = 310706
	*I(p.Add(b, u(a))) = 1076326
	Fn66502(m, 3, 517768, 148, 195844, a)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn66505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, d, q, e, r, f, s, g, h, k, c, l, t i
	var w, n j
	_ = s
	o = m.G0
	b = o - 16
	m.G0 = b
	d = m.G4
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	switch l2 {
	case 0:
	case 1:
		e = Fn9143(m)
		a = m.M
		if e != 0 {
			r = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(r+28)), 0, 4))) = e
		} else {
		}
	default:
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
		f = 0
		s = 23992984
		w = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, f, i(23992984), 8)))))
		n = w*25214903917 + 11
		atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, f, i(23992984), 8))), v(n))
		g = 32
		if u(l2) < u(g) {
			h = l2
		} else {
			h = g
		}
		k = i(131072) << (uint(i(u(h)>>3)) % 32)
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = i(j(i(j(k)+j(i(-1)))&base.I32_wrap_i64(n)) | j(k))
		c = 0
		l = Fn9093(m, c, c, b, c)
		a = m.M
		if l == c {
		} else {
			t = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(t+28)), 0, 4))) = l
		}
	}
	*I(p.Add(a, u(d))) = q
	m.G0 = b + 16
	return
}
