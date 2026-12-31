package p246

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p245"
	"sync/atomic"
	p "unsafe"
)

func Fn159(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, b, e, f, l, n, o, q, r, s, t, g, w, x, y i
	var z, A, h, C, D, E, j, F, G, H, J, K, L, c i
	d = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	if f == d {
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	n = Fn3792(m, l1, f, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
b:
	m.G0 = b + 16
	return c
f:
	Fn530(m, b+12, l0, 327694)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+36))
	if r != 768 {
		goto c
	}
	s = *I(p.Add(a, v(u(l0))+604))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 1))))
	if t&2 == 0 {
		goto c
	}
	g = 0
	w = Fn3788(m, l1, 5, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		c = g
		goto b
	}
	y = i(*B(p.Add(a, v(u(b))+12)))
	if y&2 != 0 {
		goto c
	}
	z = Fn3788(m, l1, 6, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		c = g
		goto b
	}
c:
	h = *I(p.Add(a, v(u(b))+12))
	if h&1 != 0 {
		j = h
		goto g
	}
	C = Fn3788(m, l1, 1, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto d
	}
	E = *I(p.Add(a, v(u(b))+12))
	j = E
g:
	if j&2 != 0 {
		goto h
	}
	F = Fn3788(m, l1, 2, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto d
	}
h:
	H = *I(p.Add(a, v(u(l0))+36))
	if H < 769 {
		goto e
	}
	J = i(*B(p.Add(a, v(u(b))+12)))
	if J&8 != 0 {
		goto e
	}
	K = Fn3788(m, l1, 64, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto d
	}
e:
	c = 1
	goto b
a:
	return 0
d:
	c = 0
	goto b
}
func Fn525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, J, l, n, K, L, N, O, P, Q, R, S, o, h, q, j i
	var b, c, k, d, e, r, T, U, V, s, t, w, x, y, z, A i
	var W, X, Y, C, D, E, F, G, H, Z, aa, f i
	g = 0
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if J == g {
		f = g
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 116, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 1))))
	if L&8 == 0 {
		goto h
	}
	if n != 131071 {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2000, 4)))
	O = *I(p.Add(a, v(u(l0))+1996))
	j = 52
	b = O
	c = N
	k = 56
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1+j)), 0, 4)))
	if d == -1 {
		f = g
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 4)))
	if e == -1 {
		f = g
		goto a
	}
	if d == 0 {
		goto c
	}
	if c == 0 {
		goto c
	}
	r = 0
	if d == c {
		y = r
		goto d
	}
	T = *I(p.Add(a, v(u(l0))+12))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 116, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 40, 1))))
	if V&8 != 0 {
		goto j
	}
	if d < c {
		goto k
	}
	s = 1
l:
	z = s
m:
	if 0 < z {
		f = r
		goto a
	}
c:
	if e == 0 {
		goto e
	}
	if b == 0 {
		goto e
	}
	A = 0
	if e == b {
		G = A
		goto f
	}
	W = *I(p.Add(a, v(u(l0))+12))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 116, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 40, 1))))
	if Y&8 != 0 {
		goto n
	}
	if e < b {
		goto o
	}
	C = 1
p:
	H = C
q:
	if H < 0 {
		f = A
		goto a
	}
e:
	Z = Fn521(m, l0, 327691, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto r
	}
	f = base.B2i32(Z != 0)
a:
	return f
g:
	j = o
	b = h
	c = h
	k = q
	goto b
h:
	if n != 65536 {
		goto s
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2000, 4)))
	R = *I(p.Add(a, v(u(l0))+1996))
	j = 44
	b = R
	c = Q
	k = 48
	goto b
i:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	o = 52
	h = P
	q = 56
	goto g
s:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	o = 44
	h = S
	q = 48
	goto g
d:
	z = y
	goto m
j:
	if d == 256 {
		goto t
	}
	t = d
u:
	if c == 256 {
		goto v
	}
	w = c
w:
	if w < t {
		goto x
	}
	x = 1
y:
	y = x
	goto d
k:
	s = -1
	goto l
t:
	t = 65280
	goto u
v:
	w = 65280
	goto w
x:
	x = -1
	goto y
f:
	H = G
	goto q
n:
	if e == 256 {
		goto z
	}
	D = e
A:
	if b == 256 {
		goto B
	}
	E = b
C:
	if E < D {
		goto D
	}
	F = 1
E:
	G = F
	goto f
o:
	C = -1
	goto p
z:
	D = 65280
	goto A
B:
	E = 65280
	goto C
D:
	F = -1
	goto E
r:
	return 0
}
func Fn765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, q, b, l, r, s, e, g, t, w, x, y, z, A, B, C i
	var n, D, E, F, G, c, d, H, J, o, K, h i
	var L, f, N j
	k = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	l = Fn933(m, l0, b+12, b+8, k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	c = l
	d = 578
b:
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2573(m, 522350, d, 129843)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = 0
	Fn863(m, l0, 80, c, o, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = k
c:
	m.G0 = b + 16
	return h
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if 772 <= s {
		goto e
	}
	h = 2
	goto c
a:
	return 0
e:
	e = 786691
	g = 592
	t = Fn3788(m, l1, 43, 2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		c = e
		d = g
		goto b
	}
	x = Fn3774(m, l1, 2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		c = e
		d = g
		goto b
	}
	z = Fn3774(m, l1, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		c = e
		d = g
		goto b
	}
	L = j(*I(p.Add(a, v(u(b))+8)))
	f = L
f:
	N = j(*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))))
	if f < N {
		goto g
	}
	B = Fn3788(m, l1, f, 2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		f = f + -1
		goto f
	}
	c = e
	d = 598
	goto b
g:
	n = 603
	D = Fn3775(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		c = e
		d = n
		goto b
	}
	F = Fn3775(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		c = e
		d = n
		goto b
	}
	h = 1
	goto c
}
func Fn1367(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, n, c, o, d, q, r, e, s, f, t, w, x, y, b i
	var g, h, j, z i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 <= k {
		goto b
	}
	if l1 < 16777216 {
		goto d
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 531298, 269, 313413)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 3, 114, c, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
b:
	return l0
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if d&2 == 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 531298, 273, 313413)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 3, 105, e, e)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return 0
	}
a:
	return 0
e:
	f = l1 << 2
	if d&8 == 0 {
		goto f
	}
	t = Fn3740(m, f, 531298, 277)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = t
g:
	if b != 0 {
		goto h
	}
	return 0
f:
	x = Fn3731(m, f, 531298, 279)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = x
	goto g
h:
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, v(u(l0))+4))
	if h < 1 {
		goto c
	}
	j = h << 2
	if j == 0 {
		goto c
	}
	base.MemoryCopy(m, b, g, j)
c:
	if g == 0 {
		goto i
	}
	Fn1361(m, l0, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
i:
	*I(p.Add(a, v(u(l0))+8)) = l1
	*I(p.Add(a, u(l0))) = b
	goto b
}
func Fn1814(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, f, q, r, g, d, s, t, w, x, h, j, y, z, c i
	var A, B, C, D, k, E, l, F, G, H, J, n, K, L, N, O i
	var e i
	o = m.G0
	b = o - 32
	m.G0 = b
	if l1 != 0 {
		goto g
	}
	f = 0
	q = Fn3783(m, b, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		c = f
		goto b
	}
c:
	e = -1
d:
	m.G0 = b + 32
	return e
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	C = Fn3469(m, b, A, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto e
	}
	k = b + 28
	if k != 0 {
		goto h
	}
	l = 0
i:
	if l == 0 {
		goto e
	}
	F = Fn3789(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto j
	}
e:
	Fn1490(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn3797(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if g != 0 {
		goto k
	}
	d = Fn1489(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == 0 {
		goto l
	}
	t = Fn3781(m, b, d, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		c = d
		goto b
	}
l:
	Fn1490(m, d)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto c
	}
a:
	return 0
k:
	h = 0
	j = -1
	y = Fn3778(m, b, g, j, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		e = j
		goto d
	}
	c = h
	goto b
j:
	if l1 == 0 {
		goto f
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if n != 0 {
		goto m
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, u(l1))) = K
	*I(p.Add(a, v(u(c))+4)) = 0
	Fn1490(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	e = O
	goto d
h:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = E
	l = 1
	goto i
m:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	*I(p.Add(a, u(l1))) = n + N
	goto f
}
func Fn1896(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, f, q, r, g, d, s, t, w, x, h, j, y, z, c i
	var A, B, C, D, k, E, l, F, G, H, J, n, K, L, N, O i
	var e i
	o = m.G0
	b = o - 32
	m.G0 = b
	if l1 != 0 {
		goto g
	}
	f = 0
	q = Fn3783(m, b, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		c = f
		goto b
	}
c:
	e = -1
d:
	m.G0 = b + 32
	return e
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	C = Fn3469(m, b, A, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto e
	}
	k = b + 28
	if k != 0 {
		goto h
	}
	l = 0
i:
	if l == 0 {
		goto e
	}
	F = Fn3789(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto j
	}
e:
	Fn1490(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn3797(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if g != 0 {
		goto k
	}
	d = Fn1489(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == 0 {
		goto l
	}
	t = Fn3781(m, b, d, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		c = d
		goto b
	}
l:
	Fn1490(m, d)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto c
	}
a:
	return 0
k:
	h = 0
	j = -1
	y = Fn3778(m, b, g, j, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		e = j
		goto d
	}
	c = h
	goto b
j:
	if l1 == 0 {
		goto f
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if n != 0 {
		goto m
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, u(l1))) = K
	*I(p.Add(a, v(u(c))+4)) = 0
	Fn1490(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	e = O
	goto d
h:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = E
	l = 1
	goto i
m:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	*I(p.Add(a, u(l1))) = n + N
	goto f
}
func Fn2080(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, h, j, r, s, t, k, w, x, y, l, c, n, o, z i
	var A, B, C, D, d, e, E, F, f, G, g i
	q = m.G0
	b = q - 16
	m.G0 = b
	h = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h
	*I(p.Add(a, v(u(b))+8)) = h
	j = Fn3819(m, l1, 99345)
	a = m.M
	if j == 0 {
		goto c
	}
	r = Fn1912(m, j, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto f
	}
	d = 104
	e = 1520
b:
	Fn2571(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn2573(m, 531602, e, 133259)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 16, d, f, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = f
d:
	m.G0 = b + 16
	return g
c:
	k = Fn3819(m, l1, 353921)
	a = m.M
	if k == 0 {
		goto e
	}
	w = Fn1915(m, k, b+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto g
	}
	d = 104
	e = 1529
	goto b
f:
	t = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = t
	goto c
a:
	return 0
e:
	l = 1
	c = Fn3819(m, l1, 484675)
	a = m.M
	if c == 0 {
		g = l
		goto d
	}
	n = 175
	o = 1540
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if z != 5 {
		d = n
		e = o
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	C = Fn2053(m, l0, A, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		g = l
		goto d
	}
	d = n
	e = o
	goto b
g:
	y = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = y
	goto e
}
func Fn2127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, d, w, b, j, x, y, z, A, B, C, c, D, E, F, G i
	var e, H, k, l, J, n, K, f, o, q, r, g, h, L, N, s i
	var O i
	if l4 != 0 {
		b = l4
		j = 0
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	d = Fn1416(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d != 0 {
		b = d
		j = d
		goto c
	}
	return 0
c:
	Fn1421(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn1388(m, 9417504, l1)
	a = m.M
	if y != 0 {
		goto f
	}
	c = 576
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = c
	D = Fn2139(m, l0, l1, l2, l3, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = D
g:
	if b == 0 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if l == 0 {
		goto h
	}
	*I(p.Add(a, v(u(b))+36)) = l + -1
i:
	Fn1420(m, j)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		return k
	}
a:
	return 0
j:
	Fn2571(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn2573(m, 522070, 116, 367399)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 16, 135, e, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = e
	goto g
f:
	z = Fn1388(m, 9417524, l1)
	a = m.M
	if z == 0 {
		c = 577
		goto b
	}
	A = Fn1388(m, 9417544, l1)
	a = m.M
	if A == 0 {
		c = 578
		goto b
	}
	B = Fn1388(m, 9417564, l1)
	a = m.M
	if B == 0 {
		c = 579
		goto b
	}
	C = Fn1388(m, 9417584, l1)
	a = m.M
	if C != 0 {
		goto j
	}
	c = 580
	goto b
d:
	goto i
h:
	J = *I(p.Add(a, v(u(b))+24))
	n = J + -1
	*I(p.Add(a, v(u(b))+24)) = n
	K = *I(p.Add(a, v(u(b))+20))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(K+n<<2)), 0, 4)))
	o = *I(p.Add(a, v(u(b))+32))
	if u(o) <= u(f) {
		goto e
	}
	q = *I(p.Add(a, v(u(b))+12))
	r = f - o
	*I(p.Add(a, v(u(b))+12)) = q + r
	g = r
	h = (q + -1) & 15
k:
	if g == 0 {
		goto e
	}
	if h != 0 {
		goto l
	}
	L = *I(p.Add(a, v(u(b))+4))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = N
	s = 15
m:
	g = g + 1
	h = s
	goto k
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = f
	goto d
l:
	s = h + -1
	goto m
}
func Fn2805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, o, b, c, q, g, e, j, r, k, s, t, w, l, h, n i
	var x, y, z, A, B, C, D, E, F, d i
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	if l0 == f {
		d = f
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
		d = f
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	if q == 0 {
		goto c
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g
	e = *I(p.Add(a, v(u(c))+4))
	if e == g {
		d = g
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if j == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if e == 1 {
		goto e
	}
	k = e
f:
	s = m.T0[j].(func(*base.Module, i, i, i, i, i, i) i)(m, r, l1, b+12, k+l3, l2, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, v(u(b))+12))
	if s != 0 {
		goto g
	}
	l = -1
h:
	d = l
a:
	m.G0 = b + 16
	return d
c:
	D = *I(p.Add(a, v(u(c))+28))
	E = m.T0[D].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	d = E
	goto a
d:
	if e == 1 {
		goto i
	}
	h = e
j:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if l2 == 0 {
		goto k
	}
	x = *I(p.Add(a, v(u(c))+88))
	y = m.T0[x].(func(*base.Module, i, i, i, i, i, i) i)(m, n, l1, b+12, h+l3, l2, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	d = y
	goto a
e:
	k = 0
	goto f
b:
	return 0
g:
	l = w
	goto h
i:
	h = 0
	goto j
k:
	A = *I(p.Add(a, v(u(c))+92))
	B = m.T0[A].(func(*base.Module, i, i, i, i) i)(m, n, l1, b+12, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	d = B
	goto a
}
func Fn3167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, j, k, e, l, n, f, o, b, q, r, s, t, w, d i
	var c i
	if l0 != 1 {
		goto g
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if g != 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if h != -2 {
		goto h
	}
	*I(p.Add(a, v(u(l2))+4)) = 1
b:
	e = Fn3147(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	if e < 1 {
		c = e
		goto a
	}
	if l0 != 1 {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if n != 2 {
		goto e
	}
	f = -2
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if u(o+f) < 4294967293 {
		c = f
		goto a
	}
e:
	b = Fn3145(m, l0, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	if b < 1 {
		c = b
		goto a
	}
	switch l0 + -2 {
	case 0:
		goto i
	default:
		c = b
	case 5:
		goto j
	case 6:
		goto k
	}
a:
	return c
c:
	return 0
g:
	switch l0 + -4 {
	case 0:
		goto l
	default:
		goto b
	case 3:
		goto m
	case 4:
		goto n
	}
h:
	*I(p.Add(a, v(u(l2))+4)) = 2
	goto b
n:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if k != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l2))+4)) = 1
	goto b
m:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if j == 0 {
		goto c
	}
	goto b
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = 2
	goto b
d:
	return 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = d
	c = d
	goto a
k:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if w != 1 {
		c = b
		goto a
	}
	d = b
	goto f
j:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if t != 1 {
		c = b
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = -2
	return b
i:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if r != 1 {
		c = b
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if u(s) < 2 {
		c = b
		goto a
	}
	d = -1
	goto f
}
func Fn3439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, l, d, e, n, o, q, r, s, t, w, x, f, y, z, A i
	var C, D, E, F, g, h, G, H, j, J, k, K, b i
	c = 0
	l = m.G0
	d = l - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = c
	if l1 == c {
		b = c
		goto b
	}
	if l3 != 0 {
		goto c
	}
	e = d + 12
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if n == 0 {
		goto e
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 1))))
	if o&4 == 0 {
		goto f
	}
	q = Fn3437(m, l0, l1, l2, e, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = q
b:
	m.G0 = d + 16
	return b
c:
	e = l3
	goto d
e:
	w = Fn3438(m, l0, l1, l2, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		b = c
		goto b
	}
	f = Fn1416(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f == 0 {
		b = c
		goto b
	}
	z = *I(p.Add(a, v(u(l1))+4))
	A = Fn1690(m, z, f, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A == 1 {
		goto g
	}
	g = 113
	h = 172
h:
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 529223, h, 377968)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 10, g, j, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = 0
i:
	Fn1420(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = k
	goto b
f:
	s = Fn3436(m, l0, l1, l2, e, 0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		b = s
		goto b
	}
a:
	return 0
g:
	D = *I(p.Add(a, u(l1)))
	E = Fn1690(m, D, f, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 1 {
		k = 1
		goto i
	}
	g = 115
	h = 178
	goto h
}
func Fn3470(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, d, l, k, g, f, b, s, n, h, o, q, t, w, j, r i
	var c i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		return 0
	}
	d = *I(p.Add(a, u(l0)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	k = e + -1
	*I(p.Add(a, v(u(l0))+4)) = k
	g = d + 1
	*I(p.Add(a, u(l0))) = g
	f = l & 255
	b = 0
	if l < b {
		goto c
	}
	if u(k) < u(f) {
		c = b
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = g + f
	s = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = s - f
b:
	c = 1
a:
	return c
c:
	switch f + -129 {
	case 0:
		goto d
	case 1:
	default:
		c = b
		goto a
	}
	if u(e) < 3 {
		c = b
		goto a
	}
	q = e + -3
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	j = t<<8 | w
	if u(q) < u(j) {
		c = b
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = q - j
	r = d + 3
	*I(p.Add(a, u(l0))) = r + j
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = j
	*I(p.Add(a, u(l1))) = r
	goto b
d:
	if k == 0 {
		c = b
		goto a
	}
	n = e + -2
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if u(n) < u(h) {
		c = b
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = n - h
	o = d + 2
	*I(p.Add(a, u(l0))) = o + h
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = h
	*I(p.Add(a, u(l1))) = o
	goto b
}
func Fn3603(m *base.Module) int32 {
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J i
	var K, L, M, N, O, P, Q, R, S, T, U, V, W, X, Y, Z i
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, a i
	b = 0
	c = Fn2537(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		a = b
		goto b
	}
	e = Fn3586(m)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		a = b
		goto b
	}
	g = Fn4597(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		a = b
		goto b
	}
	j = Fn3587(m)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		a = b
		goto b
	}
	l = Fn3588(m)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		a = b
		goto b
	}
	o = Fn3589(m)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		a = b
		goto b
	}
	r = Fn4165(m)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		a = b
		goto b
	}
	t = Fn4183(m)
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		a = b
		goto b
	}
	v = Fn3590(m)
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		a = b
		goto b
	}
	x = Fn5367(m)
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		a = b
		goto b
	}
	z = Fn3591(m)
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		a = b
		goto b
	}
	B = Fn3592(m)
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		a = b
		goto b
	}
	D = Fn3593(m)
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		a = b
		goto b
	}
	F = Fn3594(m)
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		a = b
		goto b
	}
	H = Fn3595(m)
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		a = b
		goto b
	}
	J = Fn4342(m)
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		a = b
		goto b
	}
	L = Fn5326(m)
	M = m.ExcPending
	if M != 0 {
		goto a
	}
	if L == 0 {
		a = b
		goto b
	}
	N = Fn4268(m)
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		a = b
		goto b
	}
	P = Fn4469(m)
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		a = b
		goto b
	}
	R = Fn3596(m)
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		a = b
		goto b
	}
	T = Fn3597(m)
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		a = b
		goto b
	}
	V = Fn3598(m)
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		a = b
		goto b
	}
	X = Fn4873(m)
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		a = b
		goto b
	}
	Z = Fn3599(m)
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		a = b
		goto b
	}
	ab = Fn3600(m)
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		a = b
		goto b
	}
	ad = Fn3601(m)
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		a = b
		goto b
	}
	af = Fn3602(m)
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		a = b
		goto b
	}
	ah = Fn4802(m)
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		a = b
		goto b
	}
	aj = Fn4403(m)
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		a = b
		goto b
	}
	al = Fn7856(m)
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a = base.B2i32(al != 0)
b:
	return a
a:
	return 0
}
func Fn3759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, j, w, x, k, y, f, l, n, o, g, c, e, q, z, A i
	var r, h, s, C, D, t, E i
	d = l5
	if d != 0 {
		goto c
	}
	j = 2147483647
d:
	if u(l4) <= u(j) {
		goto e
	}
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 524048, 300, 250740)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 15, 113, k, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
e:
	f = 1
	l = l4 * 3
	if u(f) < u(l) {
		goto f
	}
	n = f
g:
	o = 1
	if d != 0 {
		goto h
	}
	g = l4<<(uint(o)%32) | o
i:
	if l2 == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = g
j:
	if l0 == 0 {
		s = f
		goto b
	}
	if u(l1) < u(g) {
		goto k
	}
	c = l0
	e = 0
l:
	if l4 == e {
		goto m
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+e)), 0, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(q&15)), 9514224, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(z)
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>4))), 9514224, 1))))
	*B(p.Add(a, u(c))) = b(A)
	if d != 0 {
		goto n
	}
	r = c + 2
o:
	c = r
	e = e + 1
	goto l
c:
	j = 1431655765
	goto d
a:
	return 0
f:
	n = l
	goto g
h:
	g = n
	goto i
k:
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 524048, 312, 250740)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 15, 116, t, t)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return 0
b:
	return s
m:
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c-base.B2i32(l4 != h)&base.B2i32(d != h))), 0, 1))) = b(h)
	s = 1
	goto b
n:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(d)
	r = c + 3
	goto o
}
func Fn3807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, E, F, G, f, c, H, l, n, o, d, b, g, h, q, J i
	var j, K, L, N, r, s, O, P, Q, e, R, S, t, T, U, V i
	var W, w, X, x, y, Y, k, z, A, Z, C i
	_ = J
	if l2 != 0 {
		goto d
	}
	k = l3
	z = 0
e:
	A = Fn3803(m, l0, l1, k, k, l4, z)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if A == 0 {
		C = 0
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4))) = l2
	C = 1
f:
	return C
d:
	if l4 != 2 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if base.B2i32(D != 0) == 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn2573(m, 530304, 265, 862354)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn2574(m, 15, 524556, 830251, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return 0
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = f + -1
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if H&4 == 0 {
		goto g
	}
	l = *I(p.Add(a, v(u(l2))+8))
	n = 0
	if n < l {
		goto h
	}
	o = n
i:
	d = 0
	b = d
	g = d
	h = d
	q = d
j:
	if o == b {
		goto k
	}
	J = base.B2i32(c == b)
	if c == b {
		goto l
	}
	j = q
m:
	K = *I(p.Add(a, u(l2)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+g)), 0, 4)))
	N = Fn1357(m, L)
	a = m.M
	if c == b {
		goto n
	}
	r = 0
o:
	b = b + 1
	g = g + 4
	h = (j^-1)&32 + h + r
	q = j
	goto j
a:
	return 0
p:
	U = base.I32_div_s(e+7, i(8))
	if u(U) <= u(l3) {
		goto q
	}
	Fn2571(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn2573(m, 530304, 276, 862354)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 15, 116, w, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return 0
b:
	if -15 < e {
		goto p
	}
	Fn2571(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2573(m, 530304, 272, 862354)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 15, 115, t, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return 0
g:
	if f != 0 {
		goto r
	}
	e = 0
	goto b
h:
	o = l
	goto i
k:
	if f != 0 {
		goto s
	}
	s = 0
t:
	e = s
	goto b
l:
	j = -1
	goto m
n:
	r = N
	goto o
s:
	s = h
	goto t
r:
	O = *I(p.Add(a, u(l2)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+c<<2)), 0, 4)))
	Q = Fn1357(m, P)
	a = m.M
	e = Q + c<<5
	goto b
q:
	x = 1
	if u(x) < u(l3) {
		goto u
	}
	y = x
v:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	k = y
	z = base.B2i32(Y&8 == 8)
	goto e
u:
	y = l3
	goto v
}
func Fn4675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, x, j, y, z, A, k, C, D, l, n, e, E, F, f, o i
	var c, g, G, q, I, J, K, r, s, t, d i
	if l4 <= l2+-11 {
		goto c
	}
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 532353, 132, 38556)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 4, 110, j, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
c:
	if -1 < l4 {
		goto d
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 532353, 135, 38556)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 4, 181, k, k)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		return 0
	}
a:
	return 0
d:
	D = 512
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))) = h(D)
	l = 0
	n = l1 + 2
	e = l2 - l4 + -3
	E = Fn4483(m, l0, n, e, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E < 1 {
		d = l
		goto b
	}
	f = 0
	if f < e {
		goto e
	}
	o = f
f:
	c = n
	g = f
g:
	if g == o {
		goto h
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if G != 0 {
		goto i
	}
j:
	q = 0
	I = Fn4483(m, l0, c, 1, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I < 1 {
		d = q
		goto b
	}
	K = i(*B(p.Add(a, u(c))))
	if K == 0 {
		goto j
	}
i:
	r = 1
	c = c + r
	g = g + r
	goto g
b:
	return d
e:
	o = e
	goto f
h:
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(s)
	t = 1
	if l4 == s {
		d = t
		goto b
	}
	base.MemoryCopy(m, c+1, l3, l4)
	d = t
	goto b
}
func Fn4941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, e, g, c, w, x, y, f, z, A, B, h, b, C, k, D i
	var l, E, F, n, G, H, K, L, o, N, O, P, Q, q, R, S i
	var d, T, r, U, V, s i
	var W j
	_, _ = A, U
	t = m.G0
	e = t - 16
	m.G0 = e
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = Fn4804(m, w, x, y, c, c, c, c, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f == 0 {
		s = c
		goto c
	}
	if l2 == 0 {
		goto d
	}
	A = Fn4809(m, f, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	h = 0
e:
	b = Fn4810(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if b == 0 {
		r = h
		goto f
	}
	k = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	switch D + -1 {
	case 0:
		goto g
	default:
		d = k
	case 4:
		goto h
	case 5:
		goto i
	}
b:
	Fn4807(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if d != 0 {
		h = d
		goto e
	}
	r = k
f:
	U = Fn4814(m, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = r
c:
	m.G0 = e + 16
	return s
a:
	return 0
i:
	P = *I(p.Add(a, u(b)))
	if P != 6 {
		q = 0
		goto j
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	q = Q
j:
	R = Fn5404(m, g, q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = R
	goto b
h:
	K = *I(p.Add(a, u(b)))
	if K != 5 {
		o = 0
		goto k
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	o = L
k:
	N = Fn5401(m, g, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = N
	goto b
g:
	l = 0
	if l3 == l {
		d = l
		goto b
	}
	E = *I(p.Add(a, u(b)))
	if E != 1 {
		n = 0
		goto l
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	n = F
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = n
	W = *J(p.Add(a, v(u(l1))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = W
	G = Fn4941(m, l0, e+4, l2, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = G
	goto b
}
func Fn5031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, d, s, e, f, t, l, n, b, g, w, x, y, c, o, z i
	var h, q, A, B, C, D, E, F, G, H, J, j, K, L, k i
	_ = F
	r = m.G0
	d = r - 16
	m.G0 = d
	if l2 != 0 {
		goto d
	}
	e = -1
e:
	f = Fn4781(m, 0, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	l = 0
	if l < e {
		goto g
	}
	n = l
h:
	b = 0
i:
	if n == b {
		k = f
		goto c
	}
	g = 0
	if l2 == g {
		c = g
		goto b
	}
	if b < 0 {
		c = g
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if w <= b {
		c = 0
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+b<<2)), 0, 4)))
	c = y
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if o != 0 {
		h = o
		goto j
	}
	z = *I(p.Add(a, v(u(c))+4))
	h = z
j:
	q = Fn4142(m, h, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if q != 0 {
		goto k
	}
	Fn4796(m, f, 1468)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 521871, 118, 945770)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = h
	Fn2574(m, 34, 110, 202486, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
c:
	m.G0 = d + 16
	return k
f:
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2573(m, 521871, 105, 945770)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 34, 524303, j, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn4778(m, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = j
	goto c
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = s
	goto e
a:
	return 0
g:
	n = e
	goto h
k:
	F = Fn4792(m, f, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = b + 1
	goto i
}
func Fn5051(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, s, J, K, f, e, L, t, j, N, O, P, g, w, Q i
	var R, k, l, n, x, y, z, A, C, o, c, S, T, D, U, E i
	var q, V, F, W, X, Y, Z, aa, r i
	G = m.G0
	d = G - 16
	m.G0 = d
	s = 8
	J = l1<<(uint(s)%32) | i(u(l1&65280)>>(uint(s)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 13, 2))) = h(J)
	if l2 != 0 {
		goto f
	}
	f = 2
g:
	e = 0
h:
	if l0 != 0 {
		goto i
	}
	t = -1
j:
	if t <= e {
		goto k
	}
	j = 0
	if l0 == j {
		g = j
		goto c
	}
	if e < 0 {
		g = j
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if N <= e {
		g = 0
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+e<<2)), 0, 4)))
	g = P
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if Q != f {
		goto l
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	k = 0
	if f == k {
		o = k
		goto e
	}
	l = R
	n = d + 13
	x = f
m:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if y != z {
		goto n
	}
	A = 1
	C = x + -1
	if C != 0 {
		l = l + A
		n = n + A
		x = C
		goto m
	}
	o = k
e:
	if o == 0 {
		r = g
		goto d
	}
l:
	e = e + 1
	goto h
f:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(K)
	f = 3
	goto g
d:
	m.G0 = d + 16
	return r
k:
	c = Fn5047(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if T != 0 {
		goto o
	}
	D = Fn5046(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = D
	if D == 0 {
		goto b
	}
o:
	E = *I(p.Add(a, u(c)))
	if E != 0 {
		F = E
		goto p
	}
	q = Fn1145(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = q
	if q == 0 {
		goto b
	}
	F = q
p:
	W = Fn1864(m, F, d+13, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	Y = Fn4792(m, l0, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		r = c
		goto d
	}
b:
	Fn5048(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	r = 0
	goto d
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = L
	goto j
n:
	o = y - z
	goto e
a:
	return 0
}
func Fn5155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, g, x, h, n, o, c, d, y, q, j, z, A, B, b, C i
	var r, D, E, s, k, e, F, t, G, H, w, f i
	if l0 != 0 {
		goto g
	}
	if l3 == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = -1
h:
	l = 0
	if l2 == l {
		f = l
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = -1
	return 0
a:
	return f
g:
	g = 0
	if l3 == g {
		h = g
		goto i
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = x + 1
i:
	n = 0
	if n < h {
		goto j
	}
	o = n
k:
	c = o
	d = g
l:
	if l0 != 0 {
		goto m
	}
	q = -1
n:
	if q <= c {
		goto o
	}
	j = 0
	if l0 == j {
		b = j
		goto b
	}
	if c < 0 {
		b = j
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if z <= c {
		b = 0
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A+c<<2)), 0, 4)))
	b = B
b:
	if b != 0 {
		goto p
	}
	r = 0
q:
	D = Fn4149(m, r)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if D == l1 {
		goto r
	}
	w = d
s:
	c = c + 1
	d = w
	goto l
j:
	o = h
	goto k
d:
	if l2 == 0 {
		goto t
	}
	if e != 0 {
		goto u
	}
	t = 0
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = t
t:
	G = Fn5154(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	return G
e:
	k = 0
	if l2 == k {
		f = k
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = -1
	f = k
	goto a
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = -1
	goto e
o:
	if d != 0 {
		e = d
		goto d
	}
	if l3 == 0 {
		goto e
	}
	goto f
m:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = y
	goto n
r:
	if l3 != 0 {
		goto w
	}
	if d == 0 {
		w = b
		goto s
	}
	s = 0
	if l2 == s {
		f = s
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = -2
	return 0
p:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = C
	goto q
c:
	return 0
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
	if b == 0 {
		goto f
	}
	e = b
	goto d
u:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = base.B2i32(0 < F)
	goto v
}
func Fn5254(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, o, q, f, r, g, h, j, s, t, w, x, c, y, e i
	var z, A, k, l, B, C, D, E, F, G, H, J, K, L, N, O i
	var d i
	n = m.G0
	b = n - 96
	m.G0 = b
	if l0 != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 530417, 66, 333523)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 34, 114, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = f
b:
	m.G0 = b + 96
	return d
d:
	g = 0
	h = b + 4
	j = b + 8
	if h == g {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = s
e:
	if j == 0 {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = t
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = Fn2612(m, w, 1072115, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c == 0 {
		d = g
		goto b
	}
	e = Fn1145(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e != 0 {
		goto g
	}
	Fn2603(m, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		d = g
		goto b
	}
a:
	return 0
g:
	k = b + 92
	if k == 0 {
		goto h
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = B
	C = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = C
h:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	E = *I(p.Add(a, v(u(b))+88))
	F = Fn2624(m, D, E, b+16, b+12, c, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto c
	}
	H = *I(p.Add(a, v(u(b))+12))
	J = Fn1864(m, e, b+16, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto c
	}
	Fn2603(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = e
	goto b
c:
	Fn2603(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn1146(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = 0
	goto b
}
func Fn5534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, H, z, d, ad, j, J, K, k, ae, l, L, N, n, af, o i
	var O, P, Q, q, ag, R, e, b, c, ah, r, A, ai, S, T, U i
	var C, D, s, f, g, t, V, aj, W, X, E, ak, w, al, am, F i
	var x, an, Y, G, ao, ap, Z, aq, ar, as, aa, at, ab, au, av, ac i
	var h i
	if l2 == 0 {
		goto j
	}
	if l3 != 0 {
		goto k
	}
j:
	y = 0
	if l2 == y {
		w = y
		goto f
	}
	H = Fn9478(m, l2)
	a = m.M
	if H == 0 {
		w = y
		goto f
	}
	E = H
l:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+E+-1)), 0, 1))))
	w = E - base.B2i32(ak == 0)
f:
	if l1 != 0 {
		goto m
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	Fn4796(m, al, 1656)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+44)) = 0
m:
	F = 1
	if l2 == 0 {
		h = F
		goto c
	}
	if w == 0 {
		h = F
		goto c
	}
	x = Fn3748(m, l2, w, 525528, 60)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if x == 0 {
		goto n
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if Y != 0 {
		Z = Y
		goto g
	}
	G = Fn4780(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+44)) = G
	if G != 0 {
		Z = G
		goto g
	}
	Fn3734(m, x, 525528, 65)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
n:
	return 0
c:
	return h
k:
	z = 0
	d = l3 - base.B2i32(1 < u(l3))
	if l2&3 == z {
		goto h
	}
	if d == 0 {
		goto h
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if ad != 0 {
		goto o
	}
	f = l2
	g = d
d:
	t = f
	V = g
p:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if aj != 0 {
		goto q
	}
	X = t
r:
	if X != 0 {
		h = z
		goto c
	}
	E = l3
	goto l
e:
	X = 0
	goto r
a:
	if e == 0 {
		goto e
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if ah == 0 {
		D = b
		s = c
		goto i
	}
	if u(c) < 4 {
		D = b
		s = c
		goto i
	}
	r = b
	A = c
s:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	S = ai ^ 0
	T = -2139062144
	if (16843008-S|S)&T != T {
		f = r
		g = A
		goto d
	}
	U = r + 4
	C = A + -4
	if 3 < u(C) {
		r = U
		A = C
		goto s
	}
	D = U
	s = C
i:
	if s == 0 {
		goto e
	}
	f = D
	g = s
	goto d
h:
	e = base.B2i32(d != z)
	b = l2
	c = d
	goto a
o:
	j = d + -1
	J = 0
	K = base.B2i32(j != J)
	k = l2 + 1
	if k&3 == J {
		e = K
		b = k
		c = j
		goto a
	}
	if j == 0 {
		e = K
		b = k
		c = j
		goto a
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if ae == 0 {
		f = k
		g = j
		goto d
	}
	l = d + -2
	L = 0
	N = base.B2i32(l != L)
	n = l2 + 2
	if n&3 == L {
		e = N
		b = n
		c = l
		goto a
	}
	if l == 0 {
		e = N
		b = n
		c = l
		goto a
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if af == 0 {
		f = n
		g = l
		goto d
	}
	o = d + -3
	O = 0
	P = base.B2i32(o != O)
	Q = 3
	q = l2 + Q
	if q&Q == O {
		e = P
		b = q
		c = o
		goto a
	}
	if o == 0 {
		e = P
		b = q
		c = o
		goto a
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if ag == 0 {
		f = q
		g = o
		goto d
	}
	R = d + -4
	e = base.B2i32(R != 0)
	b = l2 + 4
	c = R
	goto a
q:
	W = V + -1
	if W != 0 {
		t = t + 1
		V = W
		goto p
	}
	goto e
b:
	return 0
g:
	aq = Fn4792(m, Z, x)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq != 0 {
		h = F
		goto c
	}
	Fn3734(m, x, 525528, 70)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	aa = *I(p.Add(a, v(u(l0))+44))
	if aa != 0 {
		goto t
	}
	ab = -1
u:
	if ab != 0 {
		h = 0
		goto c
	}
	au = *I(p.Add(a, v(u(l0))+44))
	Fn4778(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	ac = 0
	*I(p.Add(a, v(u(l0))+44)) = ac
	h = ac
	goto c
t:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ab = at
	goto u
}
func Fn5725(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, c, d, h, j, k, l, n, o, q, e, f i
	g = m.G0
	b = g - 32
	m.G0 = b
	if l1 == 16 {
		goto f
	}
	c = 0
	if l1 == 32 {
		e = c
		goto c
	}
	if l1 == 64 {
		d = c
		goto b
	}
	if l1 == 512 {
		goto d
	}
	if l1 == 1024 {
		d = c
		goto b
	}
	if l1 == 4096 {
		goto d
	}
	if l1 == 8192 {
		d = c
		goto b
	}
	if l1 == 32768 {
		e = c
		goto c
	}
	if l1 != 16384 {
		goto g
	}
f:
	e = 1
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	f = 1
h:
	m.G0 = b + 32
	return f
e:
	f = 0
	goto h
g:
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 526657, 54, 96859)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l1
	Fn2574(m, 57, 786691, 496681, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto e
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if h&61440 != 4096 {
		e = d
		goto c
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 526657, 47, 96859)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l1
	Fn2574(m, 57, 178, 496689, b+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto e
d:
	d = 1
	goto b
a:
	return 0
}
func Fn8136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, k, l, c, n, o, q, r, s, t, d, w i
	var x, y, z, A, C, D, E, F, G, H, J, K, L, N, O, P i
	var Q, R, S j
	_, _, _, _ = f, z, D, O
	e = m.G0
	b = e - 16
	m.G0 = b
	f = Fn8111(m, b+8, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	if l2 == 0 {
		goto b
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 1))))
	if h&1 == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+-12)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0+l)), 24, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i) i)(m, c, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	if q == l2 {
		goto b
	}
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-12)), 0, 4)))
	d = l0 + t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	Fn8069(m, d, w|1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
b:
	O = Fn8112(m, b+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	m.G0 = b + 16
	return l0
c:
	C = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	if C == 0 {
		goto f
	}
	m.ExcPending = 1
a:
	return 0
d:
	y = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn8112(m, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto c
f:
	m.G0 = b
	D = Fn9042(m, i(R))
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+-12)), 0, 4)))
	Fn8073(m, l0+G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	Fn9043(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto e
g:
	J = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		{
			m.ExcTag = u(J)
			m.ExcVals[0] = v(S)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9249(m *base.Module) {
	b := m.M
	var d, a, e, f, g i
	var c j
	d = m.G1
	a = Fn9065(m, 4, 124)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(d+376)), 0, 4))) = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = a
	f = *I(p.Add(b, base.MemoryEA(m, 0, 14762284, 4)))
	if 65536 <= u(f) {
	} else {
		*I(p.Add(b, k[0])) = 65536
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4))) = 1073741823
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 2
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 48, 4))) = 24058544
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 52, 4))) = 65536
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 92, 4))) = 17643464
	c = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 8))) = c
	*I(p.Add(b, v(u(a))+72)) = a + 72
	g = *I(p.Add(b, base.MemoryEA(m, 0, 17643452, 4)))
	*I(p.Add(b, v(u(a))+12)) = g
	*J(p.Add(b, base.MemoryEA(m, v(u(a+116)), 0, 8))) = c
	*I(p.Add(b, v(u(a))+8)) = a
	*I(p.Add(b, v(u(a))+4)) = a
	return
}
func Fn9922(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, e, t, w, f, x, y, z, g, h, A, C, D i
	var E, j, F, G, k, H, J, K, L, l, N, O, n, P, c, Q i
	var R, o, S i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 144, 4)))
	e = m.T0[s].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = m.G1
	f = w + 384
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8964, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 72, 4)))
	if z != 3 {
		goto d
	}
	g = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(g)
	if g == 0 {
		goto a
	}
c:
	return 0
b:
	return 0
e:
	Q = *I(p.Add(a, v(u(l0))+116))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(o)
	if o != 0 {
		goto c
	}
	S = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = S
	return k
a:
	N = *I(p.Add(a, v(u(l0))+44))
	O = i(*B(p.Add(a, v(u(l0))+40)))
	if O != 1 {
		goto f
	}
	n = 0
	*I(p.Add(a, v(u(l0))+36)) = n
	*B(p.Add(a, v(u(l0))+40)) = b(n)
	P = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, P)
	a = m.M
f:
	c = 0
	*B(p.Add(a, v(u(l0))+40)) = b(c)
	*I(p.Add(a, v(u(l0))+36)) = c
	*I(p.Add(a, v(u(l0))+28)) = c
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = N
	return l0 + 24
d:
	h = *I(p.Add(a, v(u(l0))+116))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 106, 1))))
	if C == 0 {
		D = 0
		*B(p.Add(a, v(u(l0))+106)) = b(D)
		E = *I(p.Add(a, v(u(l0))+44))
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = E
		return e
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 144, 4)))
	k = m.T0[G].(func(*base.Module, i, i) i)(m, j, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	J = *I(p.Add(a, u(f)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 8964, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 72, 4)))
	if L != 3 {
		goto e
	}
	l = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	if l != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn10028(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, k, l, n, o, q, r, d, s, t, w, x, y, z, e i
	var A, C, f, D, E, g, F i
	var G j
	h = m.G0
	c = h - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l1
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 98, 1))))
	if k != 245 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 160, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, l1, l)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
d:
	g = 1
e:
	F = g & 1
	*B(p.Add(a, v(u(l0))+4)) = b(F)
	m.G0 = c + 32
	return
b:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	g = E
	goto e
c:
	d = 0
	*B(p.Add(a, v(u(c))+24)) = b(d)
	*I(p.Add(a, v(u(c))+20)) = d
	*I(p.Add(a, v(u(c))+16)) = 15060140
	*J(p.Add(a, v(u(c))+8)) = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	w = Fn17338(m, c+28, 0, 860687, l0+16, c+8, s, t, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	C = i(*B(p.Add(a, v(u(c))+24)))
	if C != 1 {
		goto g
	}
	f = 0
	*I(p.Add(a, v(u(c))+20)) = f
	*B(p.Add(a, v(u(c))+24)) = b(f)
	D = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, D)
	a = m.M
g:
	if w != 0 {
		goto d
	}
	goto b
a:
	return
f:
	y = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if z != 1 {
		goto h
	}
	e = 0
	*I(p.Add(a, v(u(c))+20)) = e
	*B(p.Add(a, v(u(c))+24)) = b(e)
	A = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, A)
	a = m.M
h:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
}
func Fn10660(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var n, c, o, q, r, s, t, j, b, w, f, x, g, h, k, l i
	var e i
	n = m.G0
	c = n - 352
	m.G0 = c
	if base.F64_lt(l1, d(0)) == 0 {
		goto c
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if o&1 == 0 {
		goto c
	}
	Fn10658(m, l0, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 3
b:
	m.G0 = c + 352
	return e
c:
	if base.I64_reinterpret_f64(l1)&9223372036854775807 < 9218868437227405312 {
		goto d
	}
	Fn10658(m, l0, base.F64_lt(l1, d(0)))
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = 3
		goto b
	}
a:
	return 0
d:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 146, 1))))
	t = i(*B(p.Add(a, v(u(l0))+145)))
	j = 0
	b = Fn65636(m, l1, t, j, c, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+96))
	if u(b) <= u(f) {
		goto e
	}
	Fn10658(m, l0, base.F64_lt(l1, d(0)))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 3
	goto b
e:
	g = *I(p.Add(a, v(u(l0))+4))
	if f == b {
		l = g
		goto f
	}
	h = f - b
	if h == 0 {
		goto g
	}
	if s != 0 {
		goto h
	}
	k = 32
i:
	base.MemoryFill(m, g, k, h)
g:
	l = g + h
f:
	if b == 0 {
		goto j
	}
	base.MemoryCopy(m, l, c, b)
j:
	e = 0
	goto b
h:
	k = 48
	goto i
}
func Fn10918(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, s, c, t, w, x, y, z, A, B, C, D, E, F i
	var G, H, J, K, h, L, N, e, f, d, j, g, O, l, P, n i
	var o, Q i
	q = m.G0
	b = q - 528
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 308, 4)))
	c = m.T0[s].(func(*base.Module, i) i)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	y = Fn28815(m, 30, w, x, c, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	A = *I(p.Add(a, v(u(l0))+4))
	B = *I(p.Add(a, v(u(l0))+96))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i) i)(m, c, A, B)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+4))
	H = Fn25226(m, b+12, 512, G, E, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 524, 4))) = H
	K = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(K+384)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1756, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 52, 4)))
	e = 1292
	f = 0
	d = -40
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[1]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[2]))), 0, 4)))
	if e < g {
		goto b
	}
	if j+g <= e {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	l = 2
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+(e-g)<<(uint(l)%32)+f<<(uint(l)%32))), 0, 4)))
	o = P
f:
	*I(p.Add(a, u(b))) = 882979
	*I(p.Add(a, v(u(b))+4)) = b + 12
	Fn25222(m, h, 1, 1292, o, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	m.G0 = b + 528
	return l1
a:
	return 0
c:
	o = 433701
	goto f
b:
	n = d + 4
	if n != 0 {
		f = j + f
		d = n
		goto e
	}
	goto c
	goto c
}
func Fn10985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, c, f, j, k, l, n, o, q, d, g, r, e, w, x, s i
	t = m.G0
	c = t - 16
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	switch f + -1 {
	case 0:
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(j)
		d = j
	case 1:
		k = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 2))) = h(k)
		d = k
	case 2:
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
		o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 1))) = b(o)
		*B(p.Add(a, v(u(c))+13)) = b(n)
		*B(p.Add(a, v(u(c))+12)) = b(l)
		d = l | n<<8 | o<<16
	case 3:
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = q
		d = q
	default:
		d = 0
	}
	if u(f) < u(l3) {
		if f == 0 {
		} else {
			base.MemoryCopy(m, l1, c+12, f)
		}
		g = *I(p.Add(a, v(u(l0))+156))
		r = l3 - g
		if u(r) < u(d) {
			e = r
		} else {
			e = d
		}
		if e == 0 {
			s = g
		} else {
			if e == 0 {
			} else {
				w = *I(p.Add(a, base.MemoryEA(m, v(u(l2+g)), 0, 4)))
				base.MemoryCopy(m, l1+g, w, e)
			}
			x = *I(p.Add(a, v(u(l0))+156))
			s = x
		}
		return l1 + s + e
	}
	if l3 == 0 {
	} else {
		base.MemoryCopy(m, l1, c+12, l3)
	}
	return l1 + l3
}
func Fn11058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, c, e, o, f, q, r, g, d, k i
	var l j
	n = m.G0
	c = n - 16
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	switch e + -1 {
	default:
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4, 5, 6:
		goto e
	case 7:
		goto f
	}
	if l3 == 0 {
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(o)
a:
	return l1 + e
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = l
	if u(l3) < 8 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = l
	goto a
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = k
	if u(l3) < 4 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = k
	goto a
c:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 1))) = b(q)
	r = i(*H(p.Add(a, u(l2))))
	*H(p.Add(a, v(u(c))+8)) = h(r)
	g = 3
	if u(l3) < u(g) {
		goto i
	}
	d = g
j:
	if d == 0 {
		goto a
	}
	base.MemoryCopy(m, l1, c+8, d)
	goto a
b:
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 2))) = h(f)
	if !(u(l3) < 2) {
		*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))) = h(f)
		goto a
	}
	if l3 == 0 {
		goto a
	}
	base.MemoryCopy(m, l1, c+8, l3)
	goto a
i:
	d = l3
	goto j
h:
	if l3 == 0 {
		goto a
	}
	base.MemoryCopy(m, l1, c+8, l3)
	goto a
g:
	if l3 == 0 {
		goto a
	}
	base.MemoryCopy(m, l1, c+8, l3)
	goto a
}
func Fn11787(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, t, w, x, f, y, z, c, A, C, g, h, D, k, l i
	var E, n, o, q i
	var F, r, G, s j
	d = 1
	e = Fn12006(m, l0, l1, 0, d, d, 12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if w == 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+116))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 216, 4)))
	c = m.T0[z].(func(*base.Module, i) i)(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c&255 == 0 {
		goto b
	}
	*B(p.Add(a, v(u(l0))+104)) = b(c)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	C = 246
	*B(p.Add(a, v(u(l0))+98)) = b(C)
	g = (c + 11) & 255
	h = 0
	D = i(*B(p.Add(a, v(u(l0))+107)))
	k = 1
	F = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	r = base.I64_extend_i32_u(g+base.B2i32(g != h)&(D^k)+k) * F
	n = base.B2i32(base.I32_wrap_i64(j(v(r)>>32)) != h)
	o = base.I32_wrap_i64(r)
d:
	if n&1 != 0 {
		goto e
	}
	q = o
f:
	*I(p.Add(a, v(u(l0))+80)) = q
c:
	return e
a:
	return 0
b:
	l = 0
	*B(p.Add(a, v(u(l0))+104)) = b(l)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	E = 8
	*B(p.Add(a, v(u(l0))+98)) = b(E)
	G = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	s = G * 21
	n = base.B2i32(base.I32_wrap_i64(j(v(s)>>32)) != l)
	o = base.I32_wrap_i64(s)
	goto d
e:
	q = -1
	goto f
}
func Fn12280(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var a0, cx, ah, a1, a2, S, a3, a4, T, a5, cy, cz, a6, a7, a8, a9 j
	var ai, ba, bb, bc, F, w j
	var cA, l, f, cB, cC, aj, c, bd, cD, be, bf, G, ak, q, g, cE i
	var bg, cF, bh, x, e, bi, O, cG, h, bj, al, n, bk, bl, am, bm i
	var an, bn, ao, cH, cI, bo, bp, bq, br, bs, cJ, y, bt, r, bu, ap i
	var bv, aq, cK, bw, bx, by, cL, bz, P, bA, cM, ar, as, cN, z, bB i
	var at, bC, bD, bE, bF, bG, bH, bI, au, K, V, cO, bJ, bK, bL, cP i
	var av, bM, bN, bO, bP, Q, cQ, aw, W, ax, bQ, ay, az, cR, aA, bR i
	var bS, bT, bU, bV, bW, bX, R, L, bY, bZ, cS, cT, b0, b1, X, N i
	var b2, b3, aB, b4, aC, b5, aD, cU, cV, aE, aF, b6, b7, aG, b8, cW i
	var b9, aH, ca, cX, cY, Y, cZ, cb, A, s, o, C, cc, cd, ce, aI i
	var cf, cg, ch, c0, aJ, Z, ci, aK, aa, aL, ab, c1, cj, aM, aN, ac i
	var aO, aP, ad, c2, ck, cl, aQ, t, E, cm, aR, cn, aS, aT, co, c3 i
	var cp, H, ae, af, aU, cq, c4, aV, cr, aW, c5, cs, aX, c6, ct, ag i
	var cu, cv, aY, cw i
	var aZ d
	_, _, _, _ = cG, cO, cP, cX
	a0 = 0
	cA = m.G0
	l = cA - 64
	m.G0 = l
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	cB = base.B2i32(f == 0)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(cB)
	if f == 0 {
		w = a0
		goto a
	}
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	switch cC {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
		w = a0
	case 4:
		goto E
	}
a:
	m.G0 = l + 64
	return w
B:
	Y = l + 8
	cZ = m.G0
	cb = cZ - 16
	A = f
F:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if s == 9 {
		goto n
	}
	if s == 32 {
		goto n
	}
	if s == 0 {
		goto G
	}
	o = A + 65535
	C = cb + 12
	if s != 45 {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = -1
	cc = A + 1
	if cc == o {
		ag = C
		goto e
	}
	aI = cc
	cf = 8
	cg = 368547758
	ch = 92233720
I:
	c0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 1))))
	aJ = c0
	Z = aI
	ci = cf
	aK = cg
	aa = ch
J:
	if aJ&255 != 48 {
		goto K
	}
	aL = Z
L:
	ab = aL + 1
	if ab != o {
		goto M
	}
	aY = 0
	cw = o
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = cw
	if s == 45 {
		goto O
	}
	bc = base.I64_extend_i32_u(aY)
P:
	F = bc
b:
	w = F
	goto a
E:
	aj = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4))) = aj
	*I(p.Add(a, v(u(l))+24)) = l + 28
	*I(p.Add(a, v(u(l))+16)) = 9
	*B(p.Add(a, v(u(l))+20)) = b(aj)
	*J(p.Add(a, v(u(l))+8)) = 1
	c = l + 8
	bd = base.I32_div_s(i(1), i(9))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	be = 8
	bf = 9
	G = base.I32_div_s(cD+be, bf)
	ak = *I(p.Add(a, u(f)))
	q = base.I32_div_s(ak+be, bf)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	switch i(2) {
	case 0:
		goto Q
	case 1, 2:
		goto R
	case 3:
		goto S
	case 4:
		goto T
	default:
		x = 0
	}
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	bi = g - q
	O = q + bd
	cG = base.B2i32(g < O)
	if g < O {
		goto U
	}
	h = aj
V:
	if -1 < h+ak {
		goto W
	}
	bj = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = bj
	*B(p.Add(a, v(u(c))+12)) = b(bj)
	*J(p.Add(a, u(c))) = 1
i:
	N = l + 8
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 4)))
	b3 = *I(p.Add(a, u(N)))
	if b3 < 1 {
		goto X
	}
	aB = b2
	b4 = b3 + 9
	ah = 0
Y:
	if ah < -9223372036 {
		goto o
	}
	a1 = ah * 1000000000
	a2 = j(*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4))))
	if a1 < a2|j(-9223372036854775807-1) {
		goto o
	}
	S = a1 - a2
	aC = aB + 4
	b5 = b4 + -9
	if 9 < b5 {
		aB = aC
		b4 = b5
		ah = S
		goto Y
	}
	aD = i(*B(p.Add(a, v(u(N))+12)))
	if aD != 0 {
		aE = aC
		aF = aD
		T = S
		goto p
	}
	if S == j(-9223372036854775807-1) {
		a4 = 9223372036854775807
		goto q
	}
	aE = aC
	aF = aD
	T = S
p:
	if aF&1 != 0 {
		goto Z
	}
	a5 = 0 - T
aa:
	*J(p.Add(a, u(l))) = a5
	b6 = 0
	b7 = *I(p.Add(a, v(u(N))+4))
	if b7 < 1 {
		aH = b6
		goto j
	}
	aG = aE
	b8 = b7 + 9
ab:
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	if cW == 0 {
		goto ac
	}
	ca = 1
ad:
	cX = Fn28811(m, f, 30, ca)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto ae
	}
	cy = *J(p.Add(a, u(l)))
	w = cy
	goto a
D:
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	w = cx
	goto a
C:
	aZ = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_le(aZ, d(-9.223372036854776e+18)) != 0 {
		w = j(-9223372036854775807 - 1)
		goto a
	}
	if base.F64_ge(aZ, d(9.223372036854775e+18)) != 0 {
		w = 9223372036854775807
		goto a
	}
	w = base.I64_trunc_sat_f64_s(aZ)
	goto a
Q:
	x = 10
	goto f
T:
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))))
	if cF != 0 {
		goto af
	}
	bh = 10
ag:
	x = bh
	goto f
S:
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))))
	if cE != 0 {
		goto ah
	}
	bg = 0
ai:
	x = bg
	goto f
R:
	x = 5
	goto f
ah:
	bg = 10
	goto ai
af:
	bh = 0
	goto ag
W:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if g < O {
		goto aj
	}
	n = bd
ak:
	if c == f {
		bp = al
		goto al
	}
	if n < G {
		goto am
	}
	bk = n
an:
	bl = 2
	am = bk<<(uint(bl)%32) + q<<(uint(bl)%32)
	if am < 1 {
		goto ao
	}
	bm = am + al
	an = am + e + -4
ap:
	bn = -4
	ao = bm + bn
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = cH
	if u(al) < u(ao) {
		bm = ao
		an = an + bn
		goto ap
	}
ao:
	cI = i(*B(p.Add(a, v(u(f))+12)))
	*B(p.Add(a, v(u(c))+12)) = b(cI)
	if g < q {
		goto aq
	}
	bo = q
ar:
	*I(p.Add(a, u(c))) = bo * 9
	bp = e
al:
	if n <= G {
		goto as
	}
	if g < O {
		goto at
	}
	bq = O
au:
	br = (bq - (q + G)) << 2
	if br == 0 {
		X = h
		goto k
	}
	bs = 2
	base.MemoryFill(m, e+q<<(uint(bs)%32)+G<<(uint(bs)%32), i(0), br)
	X = h
k:
	*I(p.Add(a, v(u(c))+4)) = X
	goto i
U:
	h = bi * 9
	goto V
aj:
	n = bi
	goto ak
am:
	bk = G
	goto an
aq:
	bo = g
	goto ar
as:
	cJ = *I(p.Add(a, v(u(f))+4))
	if cJ <= h {
		X = h
		goto k
	}
	y = n + q
	bt = y<<2 + -4
	r = e + bt
	bu = n * 9
	if h != bu {
		goto av
	}
	ap = bp + bt
	if x == 5 {
		goto aw
	}
	if x != 0 {
		goto g
	}
	bv = G - n
	if bv < 1 {
		goto g
	}
	aq = ap + bv<<2
ax:
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if cK != 0 {
		goto l
	}
	bw = aq + -4
	if u(bw) <= u(ap) {
		goto g
	}
	aq = bw
	goto ax
at:
	bq = g
	goto au
h:
	if G <= n {
		goto m
	}
	if u(ak+16) < 17 {
		goto ay
	}
	bB = y
az:
	if h != 0 {
		goto aA
	}
	at = bB
aB:
	if g <= at {
		goto m
	}
	bC = 2
	bD = at << (uint(bC) % 32)
	bE = e + bD
	bF = bE + 4
	bG = g<<(uint(bC)%32) + e
	if u(bG) < u(bF) {
		goto aC
	}
	bH = bG
aD:
	bI = (e^-1-bD+bH)&-4 + 4
	if bI == 0 {
		goto m
	}
	base.MemoryFill(m, bE, i(0), bI)
m:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if 999999999 < au {
		goto aE
	}
	if au != 0 {
		R = z
		L = h
		goto d
	}
	ay = z
aF:
	if ay == e {
		goto aG
	}
	az = ay + -4
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	if cR != 0 {
		R = az
		L = h
		goto d
	}
	ay = az
	goto aF
aH:
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(r))) = cN + 1
	z = r
	goto h
l:
	if 1 <= y {
		goto aH
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 1000000000
	z = r + 4
	goto h
av:
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u((bu+(h^-1))<<2+i(k[3]))), 0, 4)))
	P = base.I32_div_s(cL, bz)
	bA = 10
	cM = base.I32_div_s(P, bA)
	ar = P - cM*bA
	if x < ar {
		goto aI
	}
	if x != 5 {
		as = P
		goto r
	}
	if ar != 5 {
		as = P
		goto r
	}
aI:
	as = P + 10
r:
	*I(p.Add(a, u(r))) = (as - ar) * bz
	z = r
	goto h
g:
	if n != 0-q {
		z = r
		goto h
	}
	by = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = by
	*B(p.Add(a, v(u(c))+12)) = b(by)
	*J(p.Add(a, u(c))) = 1
	goto i
aw:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	if 599999999 < bx {
		goto l
	}
	if 99999999 < u(bx+-500000000) {
		goto g
	}
	goto l
ay:
	bB = 1
	goto az
aA:
	at = y
	goto aB
aC:
	bH = bF
	goto aD
d:
	bY = *I(p.Add(a, u(c)))
	bZ = base.I32_rem_s(bY, i(9))
	if bZ == 0 {
		goto s
	}
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(bZ<<2+i(k[3]))), 0, 4)))
	if cS < cT {
		goto s
	}
	*I(p.Add(a, u(c))) = bY + 1
s:
	b0 = 0
	if b0 < L {
		goto aJ
	}
	b1 = b0
aK:
	X = b1
	goto k
aE:
	*I(p.Add(a, u(z))) = au + -1000000000
	K = z + -4
aL:
	if u(K) < u(e) {
		goto aM
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	cO = base.B2i32(999999998 < V)
	if 999999998 < V {
		goto aN
	}
	bJ = 1
aO:
	*I(p.Add(a, u(K))) = bJ + V
	if 999999998 < V {
		K = K + -4
		goto aL
	}
	R = K + 0
	L = h
	goto d
aM:
	bK = q << 2
	bL = n + -1
	cP = base.B2i32(y < g)
	if y < g {
		goto aP
	}
	av = bL
aQ:
	bM = 0
	if bM < av {
		goto aR
	}
	bN = bM
aS:
	bO = bN << 2
	bP = e + bK + bO
	if 1 <= bO+bK {
		goto aT
	}
	W = bP
aU:
	if y < g {
		goto aV
	}
	ax = bL * 9
aW:
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = 1
	bQ = *I(p.Add(a, u(c)))
	if bQ < g*9 {
		goto aX
	}
	R = W
	L = ax
	goto d
aN:
	bJ = -999999999
	goto aO
aP:
	av = n
	goto aQ
aR:
	bN = av
	goto aS
aT:
	Q = bP
aY:
	if u(e+g<<2) <= u(Q) {
		goto aZ
	}
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(Q+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = cQ
aZ:
	aw = Q + -4
	if u(e) < u(aw) {
		Q = aw
		goto aY
	}
	W = aw
	goto aU
aV:
	ax = h
	goto aW
aX:
	*I(p.Add(a, u(c))) = bQ + 1
	R = W
	L = ax
	goto d
aG:
	aA = 0
	*B(p.Add(a, v(u(c))+12)) = b(aA)
	*I(p.Add(a, u(c))) = 1
	if aA < h {
		goto a0
	}
	bR = aA
a1:
	*I(p.Add(a, v(u(c))+4)) = bR
	if n < 0 {
		goto t
	}
	bS = 2
	bT = y << (uint(bS) % 32)
	bU = q << (uint(bS) % 32)
	bV = bT - bU
	if u(e-bU+bT) < u(bV) {
		goto a2
	}
	bW = bV
a3:
	bX = bW + 4
	if bX == 0 {
		goto t
	}
	base.MemoryFill(m, e, i(0), bX)
t:
	goto i
a0:
	bR = h
	goto a1
a2:
	bW = 0
	goto a3
aJ:
	b1 = L
	goto aK
j:
	ca = aH
	goto ad
X:
	cV = i(*B(p.Add(a, v(u(N))+12)))
	aE = b2
	aF = cV
	T = 0
	goto p
q:
	*J(p.Add(a, u(l))) = a4
	aH = 2
	goto j
o:
	cU = i(*B(p.Add(a, v(u(N))+12)))
	if cU != 0 {
		goto a4
	}
	a3 = 9223372036854775807
a5:
	a4 = a3
	goto q
a4:
	a3 = j(-9223372036854775807 - 1)
	goto a5
Z:
	a5 = T
	goto aa
a6:
	aH = b6
	goto j
ac:
	b9 = b8 + -9
	if 9 < b9 {
		aG = aG + 4
		b8 = b9
		goto ab
	}
	goto a6
ae:
	return 0
u:
	aY = cu
	cw = cv
	goto N
c:
	*I(p.Add(a, u(Y))) = 34
	if s == 45 {
		goto a7
	}
	bb = -1
a8:
	F = bb
	goto b
v:
	F = ba
	goto b
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = 33
	ba = 0
	goto v
G:
	ag = cb + 12
	goto e
n:
	A = A + 1
	goto F
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = 0
	cd = i(*B(p.Add(a, u(A))))
	if cd != 43 {
		aJ = cd
		Z = A
		ci = 15
		aK = 737095516
		aa = 184467440
		goto J
	}
	ce = A + 1
	if ce == o {
		ag = C
		goto e
	}
	aI = ce
	cf = 15
	cg = 737095516
	ch = 184467440
	goto I
w:
	if u(o) < u(aN) {
		goto a9
	}
	aO = aN
ba:
	if ac == aO {
		t = aM
		E = ac
		goto bb
	}
	aP = aM
	ad = ac
bc:
	c2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	ck = (c2 + -48) & 255
	if 9 < u(ck) {
		cu = aP
		cv = ad
		goto u
	}
	cl = aP*10 + ck
	aQ = ad + 1
	if aQ != aO {
		aP = cl
		ad = aQ
		goto bc
	}
	t = cl
	E = aQ
bb:
	if E == o {
		cu = t
		cv = E
		goto u
	}
	cm = E + 9
	if u(o) < u(cm) {
		goto bd
	}
	aR = cm
be:
	cn = 0
	aS = cn
	aT = cn
bf:
	co = E + aS
	c3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 1))))
	cp = (c3 + -48) & 255
	if 9 < u(cp) {
		aU = co
		cq = aT
		goto bg
	}
	H = aT*10 + cp
	ae = aS + 1
	af = E + ae
	if af != aR {
		aS = ae
		aT = H
		goto bf
	}
	if aR != o {
		goto bh
	}
	if ae == 9 {
		goto x
	}
	aU = af
	cq = H
bg:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = aU
	cz = j(*U(p.Add(a, base.MemoryEA(m, v(u((aU-E)<<2)), 14720672, 4))))
	a6 = cz*base.I64_extend_i32_u(t) + base.I64_extend_i32_u(cq)
	if s == 45 {
		goto bi
	}
	a7 = a6
bj:
	F = a7
	goto b
K:
	cj = aJ + -48
	if 9 < u(cj&255) {
		ag = C
		goto e
	}
	aM = cj & 255
	aN = Z + 9
	ac = Z + 1
	goto w
bk:
	aM = 0
	aN = aL + 10
	ac = ab
	goto w
M:
	c1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	if c1 == 48 {
		aL = ab
		goto L
	}
	goto bk
a9:
	aO = o
	goto ba
bd:
	aR = o
	goto be
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = aW
	ai = base.I64_extend_i32_u(H)*10 + base.I64_extend_i32_u(t)*10000000000 + base.I64_extend_i32_u(aV)&255
	if s != 45 {
		ba = ai
		goto v
	}
	if 9223372036854775808 < v(ai) {
		goto c
	}
	F = 0 - ai
	goto b
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = af
	a8 = base.I64_extend_i32_u(t)*1000000000 + base.I64_extend_i32_u(H)
	if s == 45 {
		goto bl
	}
	a9 = a8
bm:
	F = a9
	goto b
bh:
	c4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	aV = c4 + -48
	if 9 < u(aV&255) {
		goto x
	}
	cr = E + ae
	aW = cr + 1
	if aW == o {
		goto y
	}
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))))
	cs = c5 + -48
	if 9 < u(cs&255) {
		goto y
	}
	aX = cr + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = aX
	if aX == o {
		goto bn
	}
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 1))))
	if u((c6+-48)&255) < 10 {
		goto c
	}
	if u(t) <= u(aa) {
		goto z
	}
	goto c
bi:
	a7 = 0 - a6
	goto bj
z:
	ct = cs + aV*10
	if t != aa {
		goto A
	}
	if u(aK) < u(H) {
		goto c
	}
	if H != aK {
		goto A
	}
	if u(ci) < u(ct&255) {
		goto c
	}
A:
	F = base.I64_extend_i32_u(H)*100 + base.I64_extend_i32_u(t)*100000000000 + base.I64_extend_i32_u(ct)&255
	goto b
bn:
	if u(aa) < u(t) {
		goto c
	}
	goto z
bl:
	a9 = 0 - a8
	goto bm
a7:
	bb = j(-9223372036854775807 - 1)
	goto a8
O:
	bc = base.I64_extend_i32_s(0 - aY)
	goto P
}
func Fn13343(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, f, j, k, g, l, n, o, q, r, c, s, t, d, w, e i
	var x, y, z, b, A, B, C i
	h = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if f != l0 {
		goto c
	}
	*I(p.Add(a, u(l1))) = 0
c:
	if f != 0 {
		goto d
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 280, 4)))
	g = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 116, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 1 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	s = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	if u(w-e) < 8 {
		goto e
	}
	*I(p.Add(a, v(u(d))+4)) = e + 8
	b = e
f:
	if b != 0 {
		goto g
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 0
b:
	*I(p.Add(a, u(l1))) = l0
d:
	return 0
a:
	return 0
e:
	x = Fn52150(m, d, 8)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		b = x
		goto f
	}
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l0
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(c))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4))) = b
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(c))+8)) = C + 1
	goto b
}
func Fn13814(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, c, o, j, q, r, s, t, w, x, d, e, k, y, z, A i
	var f, C, D, E, g, l, F, G, H, h, J, K, L, N, O i
	_, _ = s, N
	n = m.G0
	c = n - 768
	m.G0 = c
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if o != 0 {
		goto d
	}
	j = 766
	*I(p.Add(a, v(u(l0))+12)) = j
	*I(p.Add(a, v(u(l0))+4)) = j
	*I(p.Add(a, u(l0))) = c
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 76, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i) i)(m, l1, l0, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, 108, 15078284, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	d = 0
	e = *I(p.Add(a, u(l0)))
	if e == d {
		f = d
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, v(u(l0))+12))
	if u(k) < u(y) {
		goto e
	}
	f = e
b:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	D = m.T0[x].(func(*base.Module, i, i, i) i)(m, 15078284, f, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l0)))
	if g == 0 {
		h = d
		goto c
	}
	l = *I(p.Add(a, v(u(l0))+4))
	F = *I(p.Add(a, v(u(l0))+12))
	if u(l) < u(F) {
		goto f
	}
	h = g
c:
	J = *I(p.Add(a, v(u(l0))+8))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i, i) i)(m, l2, h, D, J)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		m.G0 = c + 768
		return
	}
a:
	return
e:
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+k)), 0, 1))) = b(z)
	A = *I(p.Add(a, u(l0)))
	f = A
	goto b
f:
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g+l)), 0, 1))) = b(G)
	H = *I(p.Add(a, u(l0)))
	h = H
	goto c
}
func Fn13961(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, y, c, z, k, f, A, g, B, d, C, e, l, h, n i
	var D, o, E, q, F, G, r, s, t, w, x, H i
	_, _ = y, C
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	y = base.B2i32(b < 0)
	if b < 0 {
		goto b
	}
	c = b
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < b {
		goto d
	}
	k = z
e:
	if c != k {
		goto a
	}
	if c < 1 {
		goto a
	}
	f = Fn52206(m, c<<3, 16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	if f == 0 {
		goto g
	}
	g = 0
	B = *I(p.Add(a, v(u(l0))+12))
	d = *I(p.Add(a, v(u(l0))+4))
	C = base.B2i32(d < g)
	if d < g {
		goto h
	}
	e = d
i:
	if e == 0 {
		goto j
	}
	l = l0 + 8
	h = g
	n = e
k:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if d < g {
		goto l
	}
	o = l
m:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+h)), 0, 4))) = E
	q = n + -1
	if q != 0 {
		h = h + 4
		n = q
		goto k
	}
j:
	if -1 < d {
		goto n
	}
	F = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, F)
	a = m.M
n:
	*I(p.Add(a, v(u(l0))+16)) = c << 1
	*I(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, v(u(l0))+4)) = -1
	t = e
	w = f + e<<2
o:
	*I(p.Add(a, v(u(l0))+12)) = t + 1
	x = w
p:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = H
g:
	return
a:
	G = *I(p.Add(a, v(u(l0))+8))
	if b < 0 {
		goto q
	}
	r = l0 + 8
r:
	s = r + c<<2
	if b < 0 {
		t = j
		w = s
		goto o
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
	x = s
	goto p
b:
	c = j
	goto c
d:
	k = 4
	goto e
f:
	return
h:
	e = B
	goto i
l:
	o = D
	goto m
q:
	r = G
	goto r
}
func Fn14413(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, r, s, t, w, x, f, y, z, A, b, B, g, d, C i
	var h, e, D, E, j, F, c, G, k, H, l, n i
	_, _, _ = B, D, G
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if o < 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if q <= -1 {
		goto a
	}
	f = l1 + 4
e:
	y = Fn14414(m, l0, 8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b = *I(p.Add(a, v(u(l1))+4))
	B = base.B2i32(b < 0)
	if b < 0 {
		goto f
	}
	g = b
g:
	if g == 0 {
		n = b
		goto h
	}
	d = l1 + 8
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b < 0 {
		goto i
	}
	h = d
j:
	e = h
k:
	D = Fn14415(m, l0, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	j = e + 8
	F = *I(p.Add(a, v(u(l1))+8))
	c = *I(p.Add(a, v(u(l1))+4))
	G = base.B2i32(c < 0)
	if c < 0 {
		goto l
	}
	k = d
m:
	H = *I(p.Add(a, v(u(l1))+12))
	if c < 0 {
		goto n
	}
	l = c
o:
	if j != k+l<<3 {
		e = j
		goto k
	}
	n = c
h:
	if n < 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 0
	return l0
a:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = x
	*I(p.Add(a, v(u(l1))+4)) = 0
	return l0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if !(r <= -1) {
		f = l1 + 4
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, s)
	a = m.M
	goto a
c:
	return l0
b:
	return 0
f:
	g = A
	goto g
i:
	h = C
	goto j
l:
	k = F
	goto m
n:
	l = H
	goto o
p:
	*I(p.Add(a, v(u(l1))+12)) = 0
	goto c
}
func Fn14790(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, k, l, c, n, d, o, q, r, b, s, t, w, x, f i
	var y, g, z, A, B, C, D, h i
	j = m.G0
	switch l1 + -52 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 260, 4)))
	C = m.T0[B].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = C
f:
	return h
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 468, 4)))
	if g == 0 {
		goto b
	}
	Fn28420(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+468)) = 0
	goto b
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 468, 4)))
	if e != 0 {
		f = e
		goto c
	}
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(n-d) < 8 {
		goto g
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
h:
	if b != 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+468)) = 0
	return 128
c:
	Fn28418(m, f, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
g:
	o = Fn52150(m, c, 8)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = o
		goto h
	}
	m.ExcPending = 0
	m.G0 = j
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 0
	*I(p.Add(a, v(u(l0))+468)) = b
	s = *I(p.Add(a, v(u(l0))+280))
	*I(p.Add(a, u(b))) = s
	t = Fn28419(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		h = 128
		goto f
	}
	x = *I(p.Add(a, v(u(l0))+468))
	f = x
	goto c
}
func Fn15054(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, h, o, d, q, k, l, e, r, j, s, n, f, t, g i
	var w, x i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_popcnt(b)
	if 1 < u(h) {
		if u(c) < u(b) {
			d = c
		} else {
			o = base.I32_rem_u_s(c, b)
			d = o
		}
	} else {
		d = (b + -1) & c
	}
	if l2 != 0 {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		*I(p.Add(a, u(l1))) = s
		*I(p.Add(a, u(l2))) = l1
		n = *I(p.Add(a, u(l1)))
		if n == 0 {
		} else {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
			if 1 < u(h) {
				if u(f) < u(b) {
					g = f
				} else {
					t = base.I32_rem_u_s(f, b)
					g = t
				}
			} else {
				g = f & (b + -1)
			}
			if g == d {
			} else {
				w = *I(p.Add(a, u(l0)))
				*I(p.Add(a, base.MemoryEA(m, v(u(w+g<<2)), 0, 4))) = l1
			}
		}
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		*I(p.Add(a, u(l1))) = q
		*I(p.Add(a, v(u(l0))+8)) = l1
		k = *I(p.Add(a, u(l0)))
		*I(p.Add(a, base.MemoryEA(m, v(u(k+d<<2)), 0, 4))) = l0 + 8
		l = *I(p.Add(a, u(l1)))
		if l == 0 {
		} else {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
			if 1 < u(h) {
				if u(e) < u(b) {
					j = e
				} else {
					r = base.I32_rem_u_s(e, b)
					j = r
				}
			} else {
				j = e & (b + -1)
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(k+j<<2)), 0, 4))) = l1
		}
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = x + 1
	return
}
func Fn15135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, c, C, D, k, l, E, F, e, G, H, h, n, j, o i
	var f, J, q, K, L, N, r, s, O, P, t, w, Q, R, S, T i
	var x, y, U, V, W, X, z, A, Y, Z, aa, ab, ac, ad, d i
	g = 1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 524, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 156, 1))))
	if D&g != 0 {
		f = 65536
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	if k == l {
		j = 1
		goto d
	}
	E = *I(p.Add(a, v(u(c))+32))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	e = k
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E+F<<2+i(u(e)>>6)&67108860)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+e&255<<2)), 0, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 109, 1))))
	if l+-1 == e {
		j = h
		goto d
	}
	n = 1
	if h&n != 0 {
		e = e + n
		goto f
	}
	j = h
d:
	if j&1 != 0 {
		goto g
	}
	o = 18
h:
	f = o
e:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	q = 0
	K = Fn15060(m, l0, f, J, l2+452, l2+456, q, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		d = g
		goto b
	}
	N = *I(p.Add(a, v(u(b))+524))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 136, 4)))
	if r == 0 {
		goto i
	}
	s = 0
	O = Fn15133(m, l0, 13, r, s, -1, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		d = g
		goto b
	}
i:
	if f == 65536 {
		goto j
	}
	t = 1
	w = 0
	Q = Fn15134(m, l0, f, l2, w, t, w)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		d = t
		goto b
	}
j:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	T = *I(p.Add(a, v(u(c))+36))
	if S == T {
		goto k
	}
	if l1 == 0 {
		goto c
	}
	x = 1
	y = 0
	U = Fn15133(m, l0, x, l1, y, -1, y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto c
	}
	d = x
b:
	return d
g:
	o = 16
	goto h
a:
	return 0
c:
	aa = *I(p.Add(a, v(u(b))+524))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1048, 4)))
	ac = Fn15136(m, l0, aa, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = ac
	goto b
k:
	W = *I(p.Add(a, v(u(b))+524))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 156, 1))))
	if X&4 == 0 {
		goto c
	}
	z = 1
	A = 0
	Y = Fn15133(m, l0, z, l1, A, -1, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		d = z
		goto b
	}
	goto c
	goto c
}
func Fn15386(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, h, o, d, q, k, l, e, r, j, s, n, f, t, g i
	var w, x i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_popcnt(b)
	if 1 < u(h) {
		if u(c) < u(b) {
			d = c
		} else {
			o = base.I32_rem_u_s(c, b)
			d = o
		}
	} else {
		d = (b + -1) & c
	}
	if l2 != 0 {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		*I(p.Add(a, u(l1))) = s
		*I(p.Add(a, u(l2))) = l1
		n = *I(p.Add(a, u(l1)))
		if n == 0 {
		} else {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
			if 1 < u(h) {
				if u(f) < u(b) {
					g = f
				} else {
					t = base.I32_rem_u_s(f, b)
					g = t
				}
			} else {
				g = f & (b + -1)
			}
			if g == d {
			} else {
				w = *I(p.Add(a, u(l0)))
				*I(p.Add(a, base.MemoryEA(m, v(u(w+g<<2)), 0, 4))) = l1
			}
		}
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		*I(p.Add(a, u(l1))) = q
		*I(p.Add(a, v(u(l0))+12)) = l1
		k = *I(p.Add(a, u(l0)))
		*I(p.Add(a, base.MemoryEA(m, v(u(k+d<<2)), 0, 4))) = l0 + 12
		l = *I(p.Add(a, u(l1)))
		if l == 0 {
		} else {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
			if 1 < u(h) {
				if u(e) < u(b) {
					j = e
				} else {
					r = base.I32_rem_u_s(e, b)
					j = r
				}
			} else {
				j = e & (b + -1)
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(k+j<<2)), 0, 4))) = l1
		}
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = x + 1
	return
}
func Fn15396(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, h, o, d, q, k, l, e, r, j, s, n, f, t, g i
	var w, x i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_popcnt(b)
	if 1 < u(h) {
		if u(c) < u(b) {
			d = c
		} else {
			o = base.I32_rem_u_s(c, b)
			d = o
		}
	} else {
		d = (b + -1) & c
	}
	if l2 != 0 {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		*I(p.Add(a, u(l1))) = s
		*I(p.Add(a, u(l2))) = l1
		n = *I(p.Add(a, u(l1)))
		if n == 0 {
		} else {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
			if 1 < u(h) {
				if u(f) < u(b) {
					g = f
				} else {
					t = base.I32_rem_u_s(f, b)
					g = t
				}
			} else {
				g = f & (b + -1)
			}
			if g == d {
			} else {
				w = *I(p.Add(a, u(l0)))
				*I(p.Add(a, base.MemoryEA(m, v(u(w+g<<2)), 0, 4))) = l1
			}
		}
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		*I(p.Add(a, u(l1))) = q
		*I(p.Add(a, v(u(l0))+12)) = l1
		k = *I(p.Add(a, u(l0)))
		*I(p.Add(a, base.MemoryEA(m, v(u(k+d<<2)), 0, 4))) = l0 + 12
		l = *I(p.Add(a, u(l1)))
		if l == 0 {
		} else {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
			if 1 < u(h) {
				if u(e) < u(b) {
					j = e
				} else {
					r = base.I32_rem_u_s(e, b)
					j = r
				}
			} else {
				j = e & (b + -1)
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(k+j<<2)), 0, 4))) = l1
		}
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = x + 1
	return
}
func Fn15496(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, h, o, d, q, k, l, e, r, j, s, n, f, t, g i
	var w, x i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_popcnt(b)
	if 1 < u(h) {
		if u(c) < u(b) {
			d = c
		} else {
			o = base.I32_rem_u_s(c, b)
			d = o
		}
	} else {
		d = (b + -1) & c
	}
	if l2 != 0 {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		*I(p.Add(a, u(l1))) = s
		*I(p.Add(a, u(l2))) = l1
		n = *I(p.Add(a, u(l1)))
		if n == 0 {
		} else {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
			if 1 < u(h) {
				if u(f) < u(b) {
					g = f
				} else {
					t = base.I32_rem_u_s(f, b)
					g = t
				}
			} else {
				g = f & (b + -1)
			}
			if g == d {
			} else {
				w = *I(p.Add(a, u(l0)))
				*I(p.Add(a, base.MemoryEA(m, v(u(w+g<<2)), 0, 4))) = l1
			}
		}
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		*I(p.Add(a, u(l1))) = q
		*I(p.Add(a, v(u(l0))+8)) = l1
		k = *I(p.Add(a, u(l0)))
		*I(p.Add(a, base.MemoryEA(m, v(u(k+d<<2)), 0, 4))) = l0 + 8
		l = *I(p.Add(a, u(l1)))
		if l == 0 {
		} else {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
			if 1 < u(h) {
				if u(e) < u(b) {
					j = e
				} else {
					r = base.I32_rem_u_s(e, b)
					j = r
				}
			} else {
				j = e & (b + -1)
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(k+j<<2)), 0, 4))) = l1
		}
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = x + 1
	return
}
func Fn15931(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, h, o, d, q, k, l, e, r, j, s, n, f, t, g i
	var w, x i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_popcnt(b)
	if 1 < u(h) {
		if u(c) < u(b) {
			d = c
		} else {
			o = base.I32_rem_u_s(c, b)
			d = o
		}
	} else {
		d = (b + -1) & c
	}
	if l2 != 0 {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		*I(p.Add(a, u(l1))) = s
		*I(p.Add(a, u(l2))) = l1
		n = *I(p.Add(a, u(l1)))
		if n == 0 {
		} else {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
			if 1 < u(h) {
				if u(f) < u(b) {
					g = f
				} else {
					t = base.I32_rem_u_s(f, b)
					g = t
				}
			} else {
				g = f & (b + -1)
			}
			if g == d {
			} else {
				w = *I(p.Add(a, u(l0)))
				*I(p.Add(a, base.MemoryEA(m, v(u(w+g<<2)), 0, 4))) = l1
			}
		}
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		*I(p.Add(a, u(l1))) = q
		*I(p.Add(a, v(u(l0))+12)) = l1
		k = *I(p.Add(a, u(l0)))
		*I(p.Add(a, base.MemoryEA(m, v(u(k+d<<2)), 0, 4))) = l0 + 12
		l = *I(p.Add(a, u(l1)))
		if l == 0 {
		} else {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
			if 1 < u(h) {
				if u(e) < u(b) {
					j = e
				} else {
					r = base.I32_rem_u_s(e, b)
					j = r
				}
			} else {
				j = e & (b + -1)
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(k+j<<2)), 0, 4))) = l1
		}
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = x + 1
	return
}
func Fn16048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, w, c, d, x, y, z, A, C, D, e, f, E, F, G i
	var H, K, L, g, h, N, O, P, l, Q, n, o, R, S, T, q i
	var U, V, r, b i
	var W, X j
	_ = R
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 480, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, 0, 14840792, 4)))
	if t != w {
		b = s
		goto a
	}
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	x = *I(p.Add(a, v(u(l1))+12))
	y = *I(p.Add(a, k[4]))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 4)))
	C = m.T0[A].(func(*base.Module, i, i, i) i)(m, d, x, y)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		b = c
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 484, 4)))
	if e != 11 {
		g = e
		goto c
	}
	f = *I(p.Add(a, k[5]))
	E = *I(p.Add(a, v(u(l1))+16))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 32, 4)))
	H = m.T0[G].(func(*base.Module, i, i, i) i)(m, f, E, 342530)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if H == 0 {
		goto d
	}
	L = *I(p.Add(a, v(u(l1))+484))
	g = L
c:
	if g != 8 {
		b = c
		goto a
	}
	h = *I(p.Add(a, k[5]))
	N = *I(p.Add(a, v(u(l1))+16))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 112, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 32, 4)))
	l = m.T0[P].(func(*base.Module, i, i, i) i)(m, h, N, 342332)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	n = 0
	o = base.B2i32(l == n)
	if l2 == n {
		b = o
		goto a
	}
	if l != 0 {
		b = o
		goto a
	}
	R = 0
	S = i(*B(p.Add(a, k[6])))
	W = *J(p.Add(a, k[7]))
	return S & base.I32_wrap_i64(j(v(W&4)>>2))
a:
	return b
b:
	return 0
d:
	if l2 == 0 {
		b = 2
		goto a
	}
	T = 0
	X = *J(p.Add(a, k[7]))
	if base.I32_wrap_i64(j(v(X&4)>>2)) != 0 {
		goto e
	}
	q = T
f:
	U = 0
	V = i(*B(p.Add(a, k[8])))
	if V != 0 {
		goto g
	}
	r = U
h:
	b = r
	goto a
e:
	q = 2
	goto f
g:
	r = q
	goto h
}
func Fn16222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, c, n, o, b, q, d, e, f, g, h, k, r, s, t, w i
	var x, y, z, A, B i
	var C j
	_ = r
	l = m.G0
	c = l - 64
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1072, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1076, 4)))
	b = Fn9782(m, c, n, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = d
	*I(p.Add(a, v(u(b))+12)) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = d
	*I(p.Add(a, v(u(b))+36)) = l3
	*I(p.Add(a, v(u(b))+32)) = 9971248
	e = 14814388
	*I(p.Add(a, v(u(b))+16)) = e
	*I(p.Add(a, v(u(b))+40)) = e
	f = b + 16
	*I(p.Add(a, v(u(b))+20)) = f
	g = b + 40
	*I(p.Add(a, v(u(b))+44)) = g
	if l2 != 0 {
		goto b
	}
	h = f
c:
	*I(p.Add(a, v(u(b))+28)) = h
	if l4 != 0 {
		goto d
	}
	k = g
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 0
	*I(p.Add(a, v(u(c))+56)) = 9031
	r = Fn26360(m, l0, c+56, 1, 8, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	z = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < z {
		goto g
	}
	A = *I(p.Add(a, u(b)))
	B = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, A, B&2147483647)
	a = m.M
g:
	m.G0 = c + 64
	return
a:
	return
b:
	h = l2
	goto c
d:
	k = l4
	goto e
f:
	t = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < w {
		goto h
	}
	x = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
}
func Fn16471(m *base.Module, l0 int32) int32 {
	a := m.M
	var P, c, g, Q, h, n, o, q, R, S, r, T, U, s, V, W i
	var X, Y, Z, aa, t, ab, w, d, k, x, y, ac, ad, z, A, ae i
	var C, af, ag, ah, ai, e, D, aj, E, f, l, F, G, ak, al, H i
	var K, am i
	var L, an, N, ao, ap, O j
	P = m.G0
	c = P - 16
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 560, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if Q == h {
		goto h
	}
	n = *I(p.Add(a, v(u(g))+556))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(n+h<<3)), 0, 8)))
	o = base.I32_wrap_i64(L)
	if o == 0 {
		goto d
	}
	q = base.I32_wrap_i64(j(v(L)>>30)) & -4
	if q == 0 {
		goto d
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	base.MemoryCopy(m, R, o, q)
d:
	*I(p.Add(a, v(u(g))+560)) = h
h:
	S = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(S)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
	r = *I(p.Add(a, v(u(l0))+12))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	s = m.T0[U].(func(*base.Module, i) i)(m, r)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto e
	}
	if s != 0 {
		e = s
		goto c
	}
	W = *I(p.Add(a, v(u(l0))+16))
	X = *I(p.Add(a, v(u(l0))+4))
	Y = Fn25240(m, W, X, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto e
	}
	if Y != 0 {
		e = 1
		goto c
	}
	C = 0
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if af != 1 {
		e = C
		goto c
	}
	ag = *I(p.Add(a, v(u(l0))+8))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 36, 4)))
	ao = *J(p.Add(a, v(u(l0))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = ao
	ap = *J(p.Add(a, v(u(l0))+24))
	*J(p.Add(a, v(u(l0))+24)) = ap + 1
	e = C
c:
	D = c + 8
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if aj != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 36, 4)))
	if f == -1 {
		goto a
	}
	l = *I(p.Add(a, v(u(E))+32))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 556, 4)))
	G = F + f<<3
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if ak == 0 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 560, 4)))
	if al == f {
		goto a
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	H = base.I32_wrap_i64(O)
	if H == 0 {
		goto f
	}
	K = base.I32_wrap_i64(j(v(O)>>30)) & -4
	if K == 0 {
		goto f
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	base.MemoryCopy(m, am, H, K)
f:
	*I(p.Add(a, v(u(l))+560)) = f
a:
	m.G0 = c + 16
	return e
e:
	aa = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = c + 8
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if ab != 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 36, 4)))
	if d == -1 {
		goto b
	}
	k = *I(p.Add(a, v(u(w))+32))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 556, 4)))
	y = x + d<<3
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if ac == 0 {
		goto b
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 560, 4)))
	if ad == d {
		goto b
	}
	N = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	z = base.I32_wrap_i64(N)
	if z == 0 {
		goto g
	}
	A = base.I32_wrap_i64(j(v(N)>>30)) & -4
	if A == 0 {
		goto g
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	base.MemoryCopy(m, ae, z, A)
g:
	*I(p.Add(a, v(u(k))+560)) = d
b:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	return 0
}
func Fn16790(m *base.Module, l0 int32) {
	a := m.M
	var o, c, q, e, r, f, s, g, t, w, x, y, z, A, h, k i
	var C, E, F, G, H, K, l, L, N, O, P, Q, R i
	var S d
	var n j
	_ = F
	o = m.G0
	c = o - 64
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if r != 4 {
		goto c
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = f
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(f)
	*I(p.Add(a, v(u(c))+24)) = c + 28
	*J(p.Add(a, v(u(c))+8)) = 1
	s = *I(p.Add(a, v(u(l0))+116))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 152, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, g, c+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+116))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 106, 1))))
	if h != 0 {
		goto d
	}
	k = x
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 364, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 368, 4)))
	F = Fn28814(m, 30, k, e, C, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+H)), 0, 8))) = base.I64_extend_i32_u(h^-1) & 1
b:
	m.G0 = c + 64
	return
c:
	K = *I(p.Add(a, v(u(l0))+116))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 128, 4)))
	S = m.T0[N].(func(*base.Module, i) d)(m, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+116))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 106, 1))))
	if R != 1 {
		goto f
	}
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = n
	goto b
a:
	return
d:
	k = 17704176
	goto e
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 1
	*D(p.Add(a, u(e))) = S
	goto b
}
func Fn16843(m *base.Module, l0 int32) {
	a := m.M
	var g, A, C, D, E, e, F, c, l, n, o, h, q, G, d, r i
	var H, f, J, K, j, s, k, t, L, N, O, w, P, Q, R, x i
	var y, S, z, T, U i
	_, _, _ = D, L, T
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if g == 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+160)) = 0
c:
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 210, 1))) = b(e)
	*B(p.Add(a, v(u(l0))+208)) = b(e)
	*I(p.Add(a, v(u(l0))+112)) = e
	*I(p.Add(a, v(u(l0))+84)) = e
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 644, 4)))
	if F != 0 {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+228))
	if c == 0 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if l == 0 {
		goto e
	}
	n = 0
	o = l
	h = n
	q = n
f:
	G = *I(p.Add(a, v(u(c))+4))
	d = G + h
	r = d + 16
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if H != 1 {
		j = o
		goto g
	}
	f = 0
	*B(p.Add(a, u(r))) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = f
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9058(m, J)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4))) = f
	*I(p.Add(a, u(d))) = f
	K = *I(p.Add(a, v(u(c))+8))
	j = K
g:
	s = q + 1
	if u(s) < u(j) {
		o = j
		h = h + 36
		q = s
		goto f
	}
	*I(p.Add(a, v(u(c))+8)) = 0
e:
	*I(p.Add(a, v(u(l0))+228)) = 0
d:
	k = *I(p.Add(a, v(u(l0))+612))
	if k == 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 1764, 4)))
	if t == 0 {
		w = k
		goto h
	}
	L = Fn28117(m, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(l0))+612))
	w = O
h:
	Fn27324(m, w)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(l0))+612))
	Fn27325(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = 0
	*I(p.Add(a, v(u(l0))+612)) = x
	y = *I(p.Add(a, v(u(l0))+604))
	if y == x {
		goto i
	}
	Fn52310(m, y, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+604)) = 0
i:
	z = *I(p.Add(a, v(u(l0))+608))
	if z == 0 {
		goto b
	}
	T = Fn28404(m, z)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+608)) = 0
b:
	*I(p.Add(a, v(u(l0))+632)) = 0
	return
a:
	return
}
func Fn16973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, C, o, f, c, g, d, ae, q, af, D, ag, r, ah, E, ai i
	var h, aj, k, F, G, H, s, K, L, ak, t, al, N, am, w, an i
	var O, ao, l, ap, n, P, Q, R, x, T, U, V, W, y, z, e i
	var aq, X, Y, ar, Z, as, aa, at, ab, ac i
	var ad, au, av j
	_, _, _, _ = af, ah, al, an
	A = l1 + 4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if C != 0 {
		goto e
	}
	y = A
	z = A
a:
	e = Fn9012(m, 32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto f
	}
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ad
	X = l3 + 8
	au = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	Y = 0
	*I(p.Add(a, u(X))) = Y
	av = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, u(l3))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8))) = au
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = av
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = e
	*I(p.Add(a, v(u(e))+8)) = z
	ar = *I(p.Add(a, u(l1)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	if Z == Y {
		goto g
	}
	*I(p.Add(a, u(l1))) = Z
g:
	as = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, as, e)
	a = m.M
	aa = 1
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = at + aa
	ab = aa
	ac = e
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(ab)
	*I(p.Add(a, u(l0))) = ac
	return
e:
	f = A
	g = C
	o = f
	c = g
b:
	d = c + 16
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	af = base.B2i32(q < 0)
	if q < 0 {
		goto i
	}
	D = l2
j:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	ah = base.B2i32(r < 0)
	if r < 0 {
		goto k
	}
	E = d
l:
	ai = *I(p.Add(a, v(u(d))+4))
	if r < 0 {
		goto m
	}
	h = r
n:
	aj = *I(p.Add(a, v(u(l2))+4))
	if q < 0 {
		goto o
	}
	k = q
p:
	if u(h) < u(k) {
		goto q
	}
	F = k
r:
	G = Fn9463(m, D, E, F)
	a = m.M
	if G != 0 {
		s = G
		goto c
	}
	if k == h {
		s = 0
		goto c
	}
	if u(k) < u(h) {
		goto s
	}
	H = 1
t:
	s = H
c:
	K = 0
	if -1 < base.I32_extend8_s(base.B2i32(K < s)-base.B2i32(s < K)) {
		goto u
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if L != 0 {
		f = c
		g = L
		o = f
		c = g
		goto b
	}
	y = c
	z = c
	goto a
v:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if W != 0 {
		ab = 0
		ac = W
		goto h
	}
	y = o
	z = c
	goto a
u:
	ak = *I(p.Add(a, u(d)))
	t = i(*S(p.Add(a, v(u(d))+11)))
	al = base.B2i32(t < 0)
	if t < 0 {
		goto w
	}
	N = d
x:
	am = *I(p.Add(a, u(l2)))
	w = i(*S(p.Add(a, v(u(l2))+11)))
	an = base.B2i32(w < 0)
	if w < 0 {
		goto y
	}
	O = l2
z:
	ao = *I(p.Add(a, v(u(l2))+4))
	if w < 0 {
		goto A
	}
	l = w
B:
	ap = *I(p.Add(a, v(u(d))+4))
	if t < 0 {
		goto C
	}
	n = t
D:
	if u(l) < u(n) {
		goto E
	}
	P = n
F:
	Q = Fn9463(m, N, O, P)
	a = m.M
	if Q != 0 {
		x = Q
		goto d
	}
	if n == l {
		x = 0
		goto d
	}
	if u(n) < u(l) {
		goto G
	}
	R = 1
H:
	x = R
d:
	T = 0
	if -1 < base.I32_extend8_s(base.B2i32(T < x)-base.B2i32(x < T)) {
		goto v
	}
	U = c + 4
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if V != 0 {
		f = U
		g = V
		o = f
		c = g
		goto b
	}
	y = U
	z = c
	goto a
i:
	D = ae
	goto j
k:
	E = ag
	goto l
m:
	h = ai
	goto n
o:
	k = aj
	goto p
q:
	F = h
	goto r
s:
	H = -1
	goto t
w:
	N = ak
	goto x
y:
	O = am
	goto z
A:
	l = ao
	goto B
C:
	n = ap
	goto D
E:
	P = l
	goto F
G:
	R = -1
	goto H
f:
	return
}
func Fn17086(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, w, g, e, x, k, y, f, z, l, A, n, C, o, D i
	var E, F, G, K, L, N, O, P, Q, q, R, S, r i
	var T, d, s, U, V j
	t = m.G0
	c = Fn9798(m, 136)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	T = *J(p.Add(a, v(u(l0))+216))
	e = 0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = d
	x = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	k = 15060140
	*I(p.Add(a, v(u(c))+44)) = k
	*B(p.Add(a, v(u(c))+40)) = b(e)
	*I(p.Add(a, v(u(c))+36)) = e
	*I(p.Add(a, v(u(c))+32)) = k
	*I(p.Add(a, v(u(c))+28)) = e
	*J(p.Add(a, v(u(c))+20)) = d
	*I(p.Add(a, u(c))) = 9948048
	y = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(y)
	*H(p.Add(a, v(u(c))+96)) = h(e)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = d
	f = 1
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = d
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = d
	z = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if z&4096 != 0 {
		goto d
	}
	l = 3
e:
	*I(p.Add(a, v(u(c))+52)) = l
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = s
	A = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(A+384)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = C
	*I(p.Add(a, v(u(n))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = T
	*I(p.Add(a, u(c))) = 9981332
	*I(p.Add(a, v(u(c))+112)) = 0
	o = 64
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 1))) = b(D)
	U = *J(p.Add(a, v(u(l0))+56))
	*J(p.Add(a, v(u(c))+56)) = U
	E = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, v(u(c))+80)) = E
	F = i(*B(p.Add(a, v(u(l0))+104)))
	*B(p.Add(a, v(u(c))+104)) = b(F)
	G = i(*B(p.Add(a, v(u(l0))+107)))
	*B(p.Add(a, v(u(c))+107)) = b(G)
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 260, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto f
	}
	*I(p.Add(a, v(u(c))+120)) = g
	S = 0
	*B(p.Add(a, v(u(c))+105)) = b(S)
	*I(p.Add(a, v(u(c))+116)) = N
	switch g {
	case 0:
		goto g
	default:
	case 2:
		r = 8
		goto c
	}
b:
	return c
a:
	return 0
d:
	l = f
	goto e
f:
	P = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9948048
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if Q != 1 {
		goto h
	}
	q = 0
	*I(p.Add(a, v(u(c))+36)) = q
	*B(p.Add(a, v(u(c))+40)) = b(q)
	R = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, R)
	a = m.M
	*J(p.Add(a, v(u(c))+24)) = 0
h:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
c:
	*B(p.Add(a, v(u(c))+98)) = b(r)
	goto b
g:
	r = 15
	goto c
}
func Fn17572(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, r, s, t, w, x, f, y, z, A, b, B, g, d, C i
	var h, e, D, E, j, F, c, G, k, H, l, n i
	_, _, _ = B, D, G
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if o < 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if q <= -1 {
		goto a
	}
	f = l1 + 4
e:
	y = Fn17568(m, l0, 8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b = *I(p.Add(a, v(u(l1))+4))
	B = base.B2i32(b < 0)
	if b < 0 {
		goto f
	}
	g = b
g:
	if g == 0 {
		n = b
		goto h
	}
	d = l1 + 8
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b < 0 {
		goto i
	}
	h = d
j:
	e = h
k:
	D = Fn17573(m, l0, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	j = e + 4
	F = *I(p.Add(a, v(u(l1))+8))
	c = *I(p.Add(a, v(u(l1))+4))
	G = base.B2i32(c < 0)
	if c < 0 {
		goto l
	}
	k = d
m:
	H = *I(p.Add(a, v(u(l1))+12))
	if c < 0 {
		goto n
	}
	l = c
o:
	if j != k+l<<2 {
		e = j
		goto k
	}
	n = c
h:
	if n < 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 0
	return l0
a:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = x
	*I(p.Add(a, v(u(l1))+4)) = 0
	return l0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if !(r <= -1) {
		f = l1 + 4
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, s)
	a = m.M
	goto a
c:
	return l0
b:
	return 0
f:
	g = A
	goto g
i:
	h = C
	goto j
l:
	k = F
	goto m
n:
	l = H
	goto o
p:
	*I(p.Add(a, v(u(l1))+12)) = 0
	goto c
}
func Fn17750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, c, g, d, h, j, k, b i
	if l1 == l2 {
		b = l1
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	c = Fn17899(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if c == l1 {
		b = l1
		goto a
	}
	d = 1
	h = *I(p.Add(a, v(u(l0))+16))
	j = Fn17900(m, l0, c, l2, f, e+d, h+d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	b = j
a:
	return b
b:
	return 0
}
func Fn17899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, k, e, l, f, n, o, c, g, q, h, r, s, t, w, x i
	var j, d, y i
	b = Fn17901(m, l0, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l1 != b {
		d = b
		goto b
	}
	if b == l2 {
		d = b
		goto b
	}
	e = b + 1
	if e == l2 {
		d = b
		goto b
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if l != 92 {
		d = b
		goto b
	}
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if f != 40 {
		goto d
	}
	Fn17773(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = b + 2
e:
	g = Fn17750(m, l0, c, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c != g {
		c = g
		goto e
	}
	if c == l2 {
		goto c
	}
	h = c + 1
	if h == l2 {
		goto c
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if r != 92 {
		goto c
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if s != 41 {
		goto c
	}
	Fn17774(m, l0, o)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return c + 2
c:
	Fn17769(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return d
a:
	return 0
d:
	w = Fn17902(m, l0, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	j = 0
g:
	d = b + j
	goto b
f:
	j = 2
	goto g
}
func Fn17972(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) {
	b := m.M
	var q, a, e, c, r, f, g, s, k, l, n, t, w, x, y, z i
	var A, B, C, D, E i
	var d, o, F j
	_, _, _, _ = x, z, B, D
	q = m.G0
	a = q - 48
	m.G0 = a
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if e != 0 {
		f = e
		goto b
	}
	c = Fn9012(m, 1)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(b, v(u(l0))+20)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4))) = c
	f = c
b:
	d = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+32)), 0, 8))) = d
	*J(p.Add(b, base.MemoryEA(m, v(u(a+40)), 0, 8))) = d
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8))) = d
	*J(p.Add(b, v(u(a))+8)) = l2 & 4294967295
	if l1 != 0 {
		goto c
	}
	g = 10036784
d:
	*I(p.Add(b, u(a))) = g
	Fn17600(m, a+24, a, f)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	o = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+16)), 0, 8))) = o
	*J(p.Add(b, v(u(a))+8)) = o
	*J(p.Add(b, u(a))) = l3
	if v(l3) < 2147483648 {
		goto e
	}
	k = 470
f:
	if -1 < l3 {
		goto g
	}
	l = 278
h:
	if v(l3) < 4294967296 {
		goto i
	}
	n = l
j:
	*H(p.Add(b, v(u(a))+22)) = h(n)
	Fn17963(m, l0, 6, a+24, a, 0)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto k
	}
	B = Fn17561(m, a)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn17561(m, a+24)
	b = m.M
	E = m.ExcPending
	if E == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
c:
	g = l1
	goto d
e:
	k = 502
	goto f
g:
	l = 406
	goto h
i:
	n = k
	goto j
k:
	w = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	x = Fn17561(m, a)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn17561(m, a+24)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
}
func Fn17973(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) {
	b := m.M
	var q, a, e, c, r, f, g, s, k, l, n, t, w, x, y, z i
	var A, B, C, D, E i
	var d, o, F j
	_, _, _, _ = x, z, B, D
	q = m.G0
	a = q - 48
	m.G0 = a
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if e != 0 {
		f = e
		goto b
	}
	c = Fn9012(m, 1)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(b, v(u(l0))+20)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4))) = c
	f = c
b:
	d = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+32)), 0, 8))) = d
	*J(p.Add(b, base.MemoryEA(m, v(u(a+40)), 0, 8))) = d
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8))) = d
	*J(p.Add(b, v(u(a))+8)) = l2 & 4294967295
	if l1 != 0 {
		goto c
	}
	g = 10036784
d:
	*I(p.Add(b, u(a))) = g
	Fn17600(m, a+24, a, f)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	o = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+16)), 0, 8))) = o
	*J(p.Add(b, v(u(a))+8)) = o
	*J(p.Add(b, u(a))) = l3
	if v(l3) < 2147483648 {
		goto e
	}
	k = 470
f:
	if -1 < l3 {
		goto g
	}
	l = 278
h:
	if v(l3) < 4294967296 {
		goto i
	}
	n = l
j:
	*H(p.Add(b, v(u(a))+22)) = h(n)
	Fn17963(m, l0, 7, a+24, a, 0)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto k
	}
	B = Fn17561(m, a)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn17561(m, a+24)
	b = m.M
	E = m.ExcPending
	if E == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
c:
	g = l1
	goto d
e:
	k = 502
	goto f
g:
	l = 406
	goto h
i:
	n = k
	goto j
k:
	w = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	x = Fn17561(m, a)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn17561(m, a+24)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
}
func Fn18062(m *base.Module, l0 int32) int32 {
	var a, b, c, d, e, f, g, h, j, k, l, n, o, q, r, s i
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I i
	var J, K, L, M, N, O, P, Q, R, S, T, U, V, W, X, Y i
	var Z, aa i
	switch l0 + -1 {
	case 0:
		goto b
	case 1, 2:
		goto c
	case 3, 4:
		goto d
	case 5:
		goto e
	case 6:
		goto f
	case 7:
		goto g
	case 8:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	case 11:
		goto k
	case 12:
		goto l
	case 13:
		goto m
	case 14:
		goto n
	case 15:
		goto o
	case 16:
		goto p
	case 17:
		goto q
	case 18:
		goto r
	case 19:
		goto s
	case 20, 21:
		goto t
	case 22:
		goto u
	case 23:
		goto v
	case 24:
		goto w
	case 25:
		goto x
	case 26:
		goto y
	default:
	}
	Z = Fn17702(m)
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return Z
y:
	X = Fn17699(m)
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return X
x:
	V = Fn17698(m)
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return V
w:
	T = Fn17666(m)
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return T
v:
	R = Fn17664(m)
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return R
u:
	P = Fn17662(m)
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return P
t:
	N = Fn17665(m)
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return N
s:
	L = Fn17657(m)
	M = m.ExcPending
	if M != 0 {
		goto a
	}
	return L
r:
	J = Fn17659(m)
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return J
q:
	H = Fn17670(m)
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return H
p:
	F = Fn17674(m)
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return F
o:
	D = Fn17676(m)
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return D
n:
	B = Fn17669(m)
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return B
m:
	z = Fn17677(m)
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return z
l:
	x = Fn17679(m)
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return x
k:
	v = Fn17684(m)
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return v
j:
	t = Fn17685(m)
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return t
i:
	r = Fn17682(m)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
h:
	o = Fn17683(m)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return o
g:
	l = Fn17689(m)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return l
f:
	j = Fn17687(m)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
e:
	g = Fn17688(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
d:
	e = Fn17690(m)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return e
c:
	c = Fn17692(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return c
b:
	a = Fn17695(m)
	b = m.ExcPending
	if b == 0 {
		return a
	}
a:
	return 0
}
func Fn18205(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, k, l, n, o, q, r, s, h, t, w, x, y, z, A, C i
	var c, D, E, d, F, G, H, J, K, L, N, j, O, P, Q, e i
	var R, S, T, f i
	_ = z
	g = 1
	k = Fn12006(m, l0, l1, 0, -1, g, 15)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		f = g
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
		f = 1
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if x != 1 {
		goto d
	}
	y = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4))) = y
	z = Fn28761(m, l0+180, 1555618, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	C = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	if E == 5 {
		goto e
	}
	d = D
f:
	F = *I(p.Add(a, u(c)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 84, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		j = d
		goto g
	}
	K = *I(p.Add(a, v(u(c))+44))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 88, 4)))
	N = base.I32_div_u_s(d, L)
	j = N
g:
	O = 31
	*B(p.Add(a, v(u(l0))+104)) = b(O)
	P = *I(p.Add(a, v(u(l0))+44))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 88, 4)))
	e = Q * j
	*I(p.Add(a, v(u(l0))+80)) = e
	if 65535 < u(e) {
		goto h
	}
	R = 15
	*B(p.Add(a, v(u(l0))+98)) = b(R)
c:
	f = 0
b:
	return f
a:
	return 0
e:
	d = 22
	goto f
h:
	if !(16777215 < u(e)) {
		S = 250
		*B(p.Add(a, v(u(l0))+98)) = b(S)
		goto c
	}
	T = 251
	*B(p.Add(a, v(u(l0))+98)) = b(T)
	goto c
}
func Fn18309(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, q, g, r, e, s, t, w, x, y, z, d, A, f, C i
	var h, D, E, F, G, H, K, L, N, k, l, O, n i
	var P j
	_, _, _ = x, A, E
	o = m.G0
	c = o - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
	q = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q+384)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = l0 + 106
	Fn12415(m, g, r, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if t != 0 {
		n = 0
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1024, 4)))
	x = Fn12400(m, c, w+1364)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(c))+4))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	A = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	f = d
d:
	if f == 0 {
		goto e
	}
	C = *I(p.Add(a, u(c)))
	if d < 0 {
		goto f
	}
	h = c
g:
	D = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	E = Fn28756(m, l1, h, f, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	N = i(*B(p.Add(a, v(u(c))+11)))
	k = N
	l = l1
h:
	if -1 < base.I32_extend8_s(k) {
		goto i
	}
	O = *I(p.Add(a, u(c)))
	Fn9058(m, O)
	a = m.M
i:
	n = l
b:
	m.G0 = c + 16
	return n
e:
	L = 1
	*B(p.Add(a, u(e))) = b(L)
	k = d
	l = 0
	goto h
a:
	G = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < H {
		goto j
	}
	K = *I(p.Add(a, u(c)))
	Fn9058(m, K)
	a = m.M
j:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	return 0
c:
	f = z
	goto d
f:
	h = C
	goto g
}
func Fn18311(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, q, g, r, e, s, t, w, x, y, z, d, A, f, C i
	var h, D, E, F, G, H, K, L, N, k, l, O, n i
	var P j
	_, _, _ = x, A, E
	o = m.G0
	c = o - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
	q = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q+384)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = l0 + 106
	Fn12415(m, g, r, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if t != 0 {
		n = 0
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1024, 4)))
	x = Fn12400(m, c, w+1440)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(c))+4))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	A = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	f = d
d:
	if f == 0 {
		goto e
	}
	C = *I(p.Add(a, u(c)))
	if d < 0 {
		goto f
	}
	h = c
g:
	D = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	E = Fn28756(m, l1, h, f, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	N = i(*B(p.Add(a, v(u(c))+11)))
	k = N
	l = l1
h:
	if -1 < base.I32_extend8_s(k) {
		goto i
	}
	O = *I(p.Add(a, u(c)))
	Fn9058(m, O)
	a = m.M
i:
	n = l
b:
	m.G0 = c + 16
	return n
e:
	L = 1
	*B(p.Add(a, u(e))) = b(L)
	k = d
	l = 0
	goto h
a:
	G = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < H {
		goto j
	}
	K = *I(p.Add(a, u(c)))
	Fn9058(m, K)
	a = m.M
j:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	return 0
c:
	f = z
	goto d
f:
	h = C
	goto g
}
func Fn18312(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, q, g, r, e, s, t, w, x, y, z, d, A, f, C i
	var h, D, E, F, G, H, K, L, N, k, l, O, n i
	var P j
	_, _, _ = x, A, E
	o = m.G0
	c = o - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
	q = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q+384)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = l0 + 106
	Fn12415(m, g, r, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if t != 0 {
		n = 0
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1024, 4)))
	x = Fn12400(m, c, w+1476)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(c))+4))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	A = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	f = d
d:
	if f == 0 {
		goto e
	}
	C = *I(p.Add(a, u(c)))
	if d < 0 {
		goto f
	}
	h = c
g:
	D = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	E = Fn28756(m, l1, h, f, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	N = i(*B(p.Add(a, v(u(c))+11)))
	k = N
	l = l1
h:
	if -1 < base.I32_extend8_s(k) {
		goto i
	}
	O = *I(p.Add(a, u(c)))
	Fn9058(m, O)
	a = m.M
i:
	n = l
b:
	m.G0 = c + 16
	return n
e:
	L = 1
	*B(p.Add(a, u(e))) = b(L)
	k = d
	l = 0
	goto h
a:
	G = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < H {
		goto j
	}
	K = *I(p.Add(a, u(c)))
	Fn9058(m, K)
	a = m.M
j:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	return 0
c:
	f = z
	goto d
f:
	h = C
	goto g
}
func Fn18616(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, e, t, g, w, x, l, y, z, A, C, E, F, G, H, c i
	var h, K, L, N, n, O, k, P, o, Q, R, S, q, r, T, U i
	var V, W, s i
	var X j
	var Y d
	_ = C
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 288, 4)))
	if t != 0 {
		goto c
	}
	X = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 8)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if j(v(X)>>(uint(base.I64_extend_i32_u(g))%64))&1 == 0 {
		c = e
		h = g
		goto a
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1698, 1))))
	if w != 0 {
		c = e
		h = g
		goto a
	}
	x = i(*B(p.Add(a, v(u(f))+1697)))
	if x != 0 {
		c = e
		h = g
		goto a
	}
	l = 1
	*B(p.Add(a, v(u(f))+1697)) = b(l)
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1706, 1))))
	if y != l {
		c = e
		h = g
		goto a
	}
	z = *I(p.Add(a, u(e)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 260, 4)))
	C = m.T0[A].(func(*base.Module, i, i) i)(m, e, 7)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(l0))+16))
	G = *I(p.Add(a, v(u(l0))+8))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	c = H
	h = F
a:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 468, 4)))
	n = m.T0[N].(func(*base.Module, i, i, i) i)(m, c, h, K)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if n == 0 {
		goto e
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = k
	*B(p.Add(a, v(u(c))+177)) = b(k)
	P = *I(p.Add(a, v(u(l0))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 48, 4)))
	m.T0[R].(func(*base.Module, i, i, i))(m, o, n, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	return 1
d:
	return s
c:
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(W)
	s = 0
	goto d
b:
	return 0
e:
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = q
	*B(p.Add(a, v(u(c))+177)) = b(q)
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4))) = r
	T = *I(p.Add(a, v(u(l0))+8))
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	U = Fn25242(m, T, Y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U != 0 {
		s = r
		goto d
	}
	goto c
	goto c
}
func Fn18619(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, e, t, g, w, x, l, y, z, A, C, E, F, G, H, c i
	var h, K, L, N, n, O, k, P, o, Q, R, S, q, r, T, U i
	var V, W, s i
	var X j
	var Y d
	_ = C
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 288, 4)))
	if t != 0 {
		goto c
	}
	X = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 8)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if j(v(X)>>(uint(base.I64_extend_i32_u(g))%64))&1 == 0 {
		c = e
		h = g
		goto a
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1698, 1))))
	if w != 0 {
		c = e
		h = g
		goto a
	}
	x = i(*B(p.Add(a, v(u(f))+1697)))
	if x != 0 {
		c = e
		h = g
		goto a
	}
	l = 1
	*B(p.Add(a, v(u(f))+1697)) = b(l)
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1706, 1))))
	if y != l {
		c = e
		h = g
		goto a
	}
	z = *I(p.Add(a, u(e)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 260, 4)))
	C = m.T0[A].(func(*base.Module, i, i) i)(m, e, 7)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(l0))+16))
	G = *I(p.Add(a, v(u(l0))+8))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	c = H
	h = F
a:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 468, 4)))
	n = m.T0[N].(func(*base.Module, i, i, i) i)(m, c, h, K)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if n == 0 {
		goto e
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = k
	*B(p.Add(a, v(u(c))+177)) = b(k)
	P = *I(p.Add(a, v(u(l0))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 48, 4)))
	m.T0[R].(func(*base.Module, i, i, i))(m, o, n, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	return 1
d:
	return s
c:
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(W)
	s = 0
	goto d
b:
	return 0
e:
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = q
	*B(p.Add(a, v(u(c))+177)) = b(q)
	r = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4))) = r
	T = *I(p.Add(a, v(u(l0))+8))
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	U = Fn25242(m, T, Y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U != 0 {
		s = r
		goto d
	}
	goto c
	goto c
}
func Fn18672(m *base.Module, l0 int32) {
	a := m.M
	var c i
	var e, k, l, n, f, b, x, g, o, q, r, y, s, t, w, z d
	var h d
	var A, B, C, E j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if base.F64_ge(e, d(0)) == 0 {
		f = d(-1)
	} else {
		A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
		k = base.F64_convert_i64_u(A)
		if base.F64_le(e, k) != 0 {
			f = d(0)
		} else {
			B = *J(p.Add(a, v(u(l0))+104))
			l = base.F64_convert_i64_u(B)
			if base.F64_gt(e, l) != 0 {
				n = l
			} else {
				n = e
			}
			f = base.F64_sub(n, k)
		}
	}
	*D(p.Add(a, v(u(l0))+56)) = f
	b = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8)))
	if base.F64_lt(b, d(0)) == 0 {
		g = *D(p.Add(a, v(u(c))+56))
		if base.F64_lt(g, d(1e-06)) == 0 {
			C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
			o = base.F64_div(base.F64_convert_i64_u(C), g)
			q = d(1)
			if base.F64_lt(o, q) != 0 {
				r = o
			} else {
				r = q
			}
			y = *D(p.Add(a, v(u(c))+64))
			*D(p.Add(a, v(u(l0))+64)) = base.F64_add(base.F64_mul(r, base.F64_sub(y, b)), b)
			E = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
			s = base.F64_div(base.F64_convert_i64_u(E), g)
			t = d(1)
			if base.F64_lt(s, t) != 0 {
				w = s
			} else {
				w = t
			}
			z = *D(p.Add(a, v(u(c))+64))
			h = base.F64_add(base.F64_mul(w, base.F64_sub(z, b)), b)
		} else {
			*D(p.Add(a, v(u(l0))+64)) = b
			h = b
		}
	} else {
		x = *D(p.Add(a, v(u(c))+64))
		*D(p.Add(a, v(u(l0))+64)) = x
		h = d(-1e+12)
	}
	*D(p.Add(a, v(u(l0))+72)) = h
	return
}
func Fn18675(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, k, d, l, n, o, q, r, s, t, e, w, x, y i
	var z, A, c, B, C, D, E, F, G, H, J, f, K, L, N, O i
	var P, Q, R i
	var T j
	_, _, _, _, _, _, _ = n, q, x, z, C, E, L
	g = m.G0
	b = Fn9646(m, l0, 1498710)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 56, 4)))
	l = Fn9478(m, d)
	a = m.M
	n = Fn7953(m, b, d, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn7953(m, b, 1496331, 6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, u(l1)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 96, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 232, 4)))
	w = Fn9478(m, e)
	a = m.M
	x = Fn7953(m, b, e, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn7953(m, b, 1498720, 12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = 0
c:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(c) < u(B) {
		goto d
	}
	C = Fn7953(m, b, 747357, 2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
b:
	return
a:
	O = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < P {
		goto e
	}
	Q = *I(p.Add(a, u(b)))
	R = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, Q, R&2147483647)
	a = m.M
e:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto b
d:
	if c == 0 {
		goto f
	}
	E = Fn7953(m, b, 1498849, 4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	G = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 52, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H+c*24)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 40, 4)))
	K = Fn9478(m, f)
	a = m.M
	L = Fn7953(m, b, f, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = c + 1
	goto c
}
func Fn18877(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, e, C, h, k, E, F, c, G, q, l, n, o, r, b, s i
	var f, t, H, w, x, g, K, y, z, A, L i
	var N, O j
	var P d
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(B) {
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	h = *I(p.Add(a, v(u(e))+4))
	k = l1 << 6
	if u(C-h) < u(k) {
		goto b
	}
	*I(p.Add(a, v(u(e))+4)) = h + k
	c = h
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	E = Fn52150(m, e, k)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		c = E
		goto c
	}
	return 0
d:
	G = *I(p.Add(a, v(u(l0))+8))
	if G == 0 {
		goto e
	}
	q = 0
	l = c
	n = q
	o = q
f:
	r = o << 6
	b = c + r
	s = *I(p.Add(a, v(u(l0))+4))
	f = s + r
	N = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = N
	t = 16
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f+t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 4))) = H
	w = 8
	O = *J(p.Add(a, base.MemoryEA(m, v(u(f+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+w)), 0, 8))) = O
	x = 20
	g = x
g:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(s+n+g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+g)), 0, 4))) = K
	y = g + 4
	if y != 56 {
		g = y
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = b + x
	P = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = P
	z = 64
	A = o + 1
	L = *I(p.Add(a, v(u(l0))+8))
	if u(A) < u(L) {
		l = l + z
		n = n + z
		o = A
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn19255(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, f, t, w, g, x, y, c, z, A, C, D, E, F, G, K i
	var L, N, O, P, Q, R, S, T, U, d, k, l, V, W, n, o i
	var q, X, Y, r, Z, aa, ab, e i
	var ac j
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if s != 0 {
		goto c
	}
d:
	f = *I(p.Add(a, v(u(l0))+8))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 4)))
	g = *I(p.Add(a, v(u(l0))+12))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	y = *I(p.Add(a, v(u(g))+8))
	c = Fn14724(m, t, w, x, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c != 120 {
		goto e
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 37, 1))))
	if A&1 != 0 {
		goto d
	}
e:
	if c == 0 {
		goto b
	}
	C = Fn18612(m, l0, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return C
b:
	e = *I(p.Add(a, v(u(l0))+32))
	if e == 0 {
		goto f
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(e))) = ac + 1
f:
	return 0
c:
	E = 0
	*B(p.Add(a, v(u(l0))+36)) = b(E)
	F = *I(p.Add(a, v(u(l0))+12))
	G = Fn19251(m, F)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if G == 0 {
		goto g
	}
	L = *I(p.Add(a, v(u(l0))+8))
	N = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(L)), 1689, 2))) = h(N)
	return -1
a:
	return 0
g:
	O = *I(p.Add(a, v(u(l0))+4))
	P = *I(p.Add(a, v(u(l0))+8))
	Q = *I(p.Add(a, v(u(l0))+12))
	R = Fn25299(m, O, P, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		T = *I(p.Add(a, v(u(l0))+8))
		U = 2
		*H(p.Add(a, base.MemoryEA(m, v(u(T)), 1689, 2))) = h(U)
		return -1
	}
	d = *I(p.Add(a, v(u(l0))+12))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	if k != 0 {
		n = 1
		o = k
		goto h
	}
	l = -1
	V = *I(p.Add(a, v(u(d))+4))
	W = *I(p.Add(a, v(u(d))+16))
	n = i(j(l<<(uint(V)%32)) ^ j(l))
	o = W
h:
	q = *I(p.Add(a, v(u(l0))+8))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 56, 4)))
	r = Fn14719(m, X, Y, o, n, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	aa = Fn18612(m, l0, r)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return aa
}
func Fn19503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, C, D, E, n, F, G, e, H, K, L, f, o, h, q i
	var r, N, s, O, k, t, P, Q, c, w, R, x, y, l i
	var g, S, z j
	A = m.G0
	d = A - 32
	m.G0 = d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	E = *I(p.Add(a, v(u(l3))+24))
	if D-E == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = C
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = n
b:
	m.G0 = d + 32
	return l
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 184, G, 9685386)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if e == 0 {
		l = e
		goto b
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	K = *I(p.Add(a, v(u(l3))+20))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	f = 2
	o = K + L<<(uint(f)%32)
	h = *I(p.Add(a, v(u(l3))+24))
	q = 6
	r = 67108860
	N = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(h)>>(uint(q)%32))&r)), 0, 4)))
	s = 255
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+h&s<<(uint(f)%32))), 0, 4)))
	k = 1
	t = h + k
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(t)>>(uint(q)%32))&r)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+t&s<<(uint(f)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = g
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = f
	w = 0
	*I(p.Add(a, v(u(c))+112)) = w
	*I(p.Add(a, v(u(c))+124)) = Q
	*I(p.Add(a, v(u(c))+120)) = O
	R = 8
	*B(p.Add(a, v(u(c))+98)) = b(R)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(w)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = g
	S = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	z = S * 21
	if base.I32_wrap_i64(j(v(z)>>32)) != 0 {
		goto e
	}
	x = base.I32_wrap_i64(z)
f:
	*I(p.Add(a, v(u(c))+80)) = x
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(y)
	*I(p.Add(a, v(u(c))+172)) = y
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = 0
	*I(p.Add(a, u(c))) = 9873708
	l = e
	goto b
a:
	return 0
e:
	x = -1
	goto f
}
func Fn19540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, d, z, n, o, q, A, C, e, D, E, F, G, r, s, K i
	var L, c, g, t, w, N, k, l i
	var f, O, x j
	y = m.G0
	d = y - 32
	m.G0 = d
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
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
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = z
	q = 0
	Fn52178(m, 1582, q, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	l = q
c:
	m.G0 = d + 32
	return l
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 168, C, 9685386)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if e == 0 {
		l = e
		goto c
	}
	E = 8
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	F = *I(p.Add(a, v(u(l3))+20))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	r = 2
	s = *I(p.Add(a, v(u(l3))+24))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F+G<<(uint(r)%32)+i(u(s)>>6)&67108860)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+s&255<<(uint(r)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	t = 0
	*I(p.Add(a, v(u(c))+112)) = t
	*I(p.Add(a, v(u(c))+120)) = L
	*B(p.Add(a, v(u(c))+98)) = b(E)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(t)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	O = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	x = O * 21
	if base.I32_wrap_i64(j(v(x)>>32)) != 0 {
		goto e
	}
	w = base.I32_wrap_i64(x)
f:
	*I(p.Add(a, v(u(c))+80)) = w
	N = 8
	*B(p.Add(a, v(u(c))+98)) = b(N)
	k = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 2))) = h(k)
	*B(p.Add(a, v(u(c))+104)) = b(k)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = 1
	*I(p.Add(a, u(c))) = 9753244
	*B(p.Add(a, v(u(c))+132)) = b(k)
	l = e
	goto c
b:
	return 0
e:
	w = -1
	goto f
}
func Fn20030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, d, A, l, C, n, D, E, o, q, r, F, G, e, H, K i
	var L, s, t, N, O, c, h, w, P, x, f i
	var g, Q, y j
	z = m.G0
	d = z - 48
	m.G0 = d
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if A != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l1))+v(k[9])))
	if l == 512 {
		goto a
	}
	if l == 1024 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = C
	n = 0
	Fn52178(m, 3566, n, d+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	f = n
b:
	m.G0 = d + 48
	return f
a:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	q = *I(p.Add(a, v(u(l3))+24))
	if o == q {
		goto d
	}
	if u(o-q) < 2 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = E
	r = 0
	Fn52178(m, 1582, r, d)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		f = r
		goto b
	}
c:
	return 0
e:
	G = *I(p.Add(a, v(u(l1))+12))
	e = Fn9693(m, 160, G, 9685386)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if e == 0 {
		f = e
		goto b
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = g
	K = *I(p.Add(a, v(u(l3))+20))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	t = *I(p.Add(a, v(u(l3))+24))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+L<<(uint(s)%32)+i(u(t)>>6)&67108860)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+t&255<<(uint(s)%32))), 0, 4)))
	c = Fn12992(m, e, d+32)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = g
	h = 1
	*I(p.Add(a, v(u(c))+136)) = h
	*B(p.Add(a, v(u(c))+132)) = b(h)
	*I(p.Add(a, v(u(c))+128)) = h
	w = 0
	*I(p.Add(a, v(u(c))+112)) = w
	*I(p.Add(a, v(u(c))+120)) = O
	P = 8
	*B(p.Add(a, v(u(c))+98)) = b(P)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(w)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = g
	Q = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	y = Q * 21
	if base.I32_wrap_i64(j(v(y)>>32)) != 0 {
		goto f
	}
	x = base.I32_wrap_i64(y)
g:
	*I(p.Add(a, v(u(c))+80)) = x
	*I(p.Add(a, u(c))) = 9877600
	f = e
	goto b
f:
	x = -1
	goto g
}
func Fn20042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, d, A, l, C, n, D, E, o, q, r, F, G, e, H, K i
	var L, s, t, N, O, c, h, w, P, x, f i
	var g, Q, y j
	z = m.G0
	d = z - 48
	m.G0 = d
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if A != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l1))+v(k[9])))
	if l == 512 {
		goto a
	}
	if l == 1024 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = C
	n = 0
	Fn52178(m, 3566, n, d+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	f = n
b:
	m.G0 = d + 48
	return f
a:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	q = *I(p.Add(a, v(u(l3))+24))
	if o == q {
		goto d
	}
	if u(o-q) < 2 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = E
	r = 0
	Fn52178(m, 1582, r, d)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		f = r
		goto b
	}
c:
	return 0
e:
	G = *I(p.Add(a, v(u(l1))+12))
	e = Fn9693(m, 160, G, 9685386)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if e == 0 {
		f = e
		goto b
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = g
	K = *I(p.Add(a, v(u(l3))+20))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	t = *I(p.Add(a, v(u(l3))+24))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+L<<(uint(s)%32)+i(u(t)>>6)&67108860)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+t&255<<(uint(s)%32))), 0, 4)))
	c = Fn12992(m, e, d+32)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = g
	h = 1
	*I(p.Add(a, v(u(c))+136)) = h
	*B(p.Add(a, v(u(c))+132)) = b(h)
	*I(p.Add(a, v(u(c))+128)) = h
	w = 0
	*I(p.Add(a, v(u(c))+112)) = w
	*I(p.Add(a, v(u(c))+120)) = O
	P = 8
	*B(p.Add(a, v(u(c))+98)) = b(P)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(w)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = g
	Q = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	y = Q * 21
	if base.I32_wrap_i64(j(v(y)>>32)) != 0 {
		goto f
	}
	x = base.I32_wrap_i64(y)
g:
	*I(p.Add(a, v(u(c))+80)) = x
	*I(p.Add(a, u(c))) = 9881516
	f = e
	goto b
f:
	x = -1
	goto g
}
func Fn20048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, d, A, l, C, n, D, E, o, q, r, F, G, e, H, K i
	var L, s, t, N, O, c, h, w, P, x, f i
	var g, Q, y j
	z = m.G0
	d = z - 48
	m.G0 = d
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if A != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l1))+v(k[9])))
	if l == 512 {
		goto a
	}
	if l == 1024 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = C
	n = 0
	Fn52178(m, 3566, n, d+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	f = n
b:
	m.G0 = d + 48
	return f
a:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	q = *I(p.Add(a, v(u(l3))+24))
	if o == q {
		goto d
	}
	if u(o-q) < 2 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = E
	r = 0
	Fn52178(m, 1582, r, d)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		f = r
		goto b
	}
c:
	return 0
e:
	G = *I(p.Add(a, v(u(l1))+12))
	e = Fn9693(m, 160, G, 9685386)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if e == 0 {
		f = e
		goto b
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = g
	K = *I(p.Add(a, v(u(l3))+20))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	t = *I(p.Add(a, v(u(l3))+24))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+L<<(uint(s)%32)+i(u(t)>>6)&67108860)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+t&255<<(uint(s)%32))), 0, 4)))
	c = Fn12992(m, e, d+32)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = g
	h = 1
	*I(p.Add(a, v(u(c))+136)) = h
	*B(p.Add(a, v(u(c))+132)) = b(h)
	*I(p.Add(a, v(u(c))+128)) = h
	w = 0
	*I(p.Add(a, v(u(c))+112)) = w
	*I(p.Add(a, v(u(c))+120)) = O
	P = 8
	*B(p.Add(a, v(u(c))+98)) = b(P)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(w)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = g
	Q = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	y = Q * 21
	if base.I32_wrap_i64(j(v(y)>>32)) != 0 {
		goto f
	}
	x = base.I32_wrap_i64(y)
g:
	*I(p.Add(a, v(u(c))+80)) = x
	*I(p.Add(a, u(c))) = 9882300
	f = e
	goto b
f:
	x = -1
	goto g
}
func Fn20074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, d, A, l, C, n, D, E, o, q, r, F, G, e, H, K i
	var L, s, t, N, O, c, h, w, P, x, f i
	var g, Q, y j
	z = m.G0
	d = z - 48
	m.G0 = d
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if A != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l1))+v(k[9])))
	if l == 512 {
		goto a
	}
	if l == 1024 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = C
	n = 0
	Fn52178(m, 3566, n, d+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	f = n
b:
	m.G0 = d + 48
	return f
a:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	q = *I(p.Add(a, v(u(l3))+24))
	if o == q {
		goto d
	}
	if u(o-q) < 2 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = E
	r = 0
	Fn52178(m, 1582, r, d)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		f = r
		goto b
	}
c:
	return 0
e:
	G = *I(p.Add(a, v(u(l1))+12))
	e = Fn9693(m, 160, G, 9685386)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if e == 0 {
		f = e
		goto b
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = g
	K = *I(p.Add(a, v(u(l3))+20))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	t = *I(p.Add(a, v(u(l3))+24))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+L<<(uint(s)%32)+i(u(t)>>6)&67108860)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+t&255<<(uint(s)%32))), 0, 4)))
	c = Fn12992(m, e, d+32)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = g
	h = 1
	*I(p.Add(a, v(u(c))+136)) = h
	*B(p.Add(a, v(u(c))+132)) = b(h)
	*I(p.Add(a, v(u(c))+128)) = h
	w = 0
	*I(p.Add(a, v(u(c))+112)) = w
	*I(p.Add(a, v(u(c))+120)) = O
	P = 8
	*B(p.Add(a, v(u(c))+98)) = b(P)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(w)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = g
	Q = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	y = Q * 21
	if base.I32_wrap_i64(j(v(y)>>32)) != 0 {
		goto f
	}
	x = base.I32_wrap_i64(y)
g:
	*I(p.Add(a, v(u(c))+80)) = x
	*I(p.Add(a, u(c))) = 9891740
	f = e
	goto b
f:
	x = -1
	goto g
}
func Fn20534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var t, b, c, w, x, d, l, y, e, n, z, f, g, h, A, B i
	var k, o, C, D, E, F, G, H, K i
	var q, r, s, L j
	_, _, _ = C, F, H
	t = m.G0
	b = t - 32
	m.G0 = b
	q = j(*U(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))))
	c = Fn9626(m, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = 0
	l = Fn64572(m, x, 1, d, d)
	a = m.M
	if l == d {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = 1
b:
	y = *I(p.Add(a, u(c)))
	e = 0
	n = Fn64572(m, y, 65536, e, e)
	a = m.M
	if n == e {
		goto c
	}
	r = 3
	if v(q) < v(r) {
		goto d
	}
	s = 0
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = s
c:
	z = *I(p.Add(a, u(c)))
	f = 0
	g = Fn64572(m, z, 8, f, f)
	a = m.M
	if g == f {
		goto f
	}
	if l3 != 0 {
		goto g
	}
	h = 9359917
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = h
	A = Fn9478(m, h)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = A
f:
	B = *I(p.Add(a, u(c)))
	k = 0
	o = Fn64572(m, B, 2, k, k)
	a = m.M
	if o == k {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = 13129
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l5
	*I(p.Add(a, u(b))) = l2
	C = Fn9627(m, c, 13129, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto j
	}
	H = Fn9629(m, c)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		m.G0 = b + 32
		return 0
	}
a:
	return 0
d:
	s = r - q
	goto e
g:
	h = l3
	goto h
j:
	E = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = Fn9629(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto a
}
func Fn21974(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, e, g, b, h, d, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B i
	var C, D j
	_, _ = n, r
	f = m.G0
	c = f - 16
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	if 7 < u(e) {
		goto a
	}
	if i(base.Ui32(i(155))>>(uint(e&255)%32))&1 == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e<<2)), 10264680, 4)))
	b = Fn9646(m, c+4, 65385)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	d = Fn52206(m, 20, 16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	if d == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	n = Fn9646(m, d+8, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
e:
	r = Fn28845(m, l1, b, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < z {
		goto a
	}
	A = *I(p.Add(a, u(b)))
	B = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, A, B&2147483647)
	a = m.M
a:
	m.G0 = c + 16
	return
b:
	return
d:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < w {
		goto g
	}
	x = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto b
f:
	q = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto c
}
func Fn22145(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, d, e, h, j, z, b, A, B, C, D, E, k, F, G, H i
	var J, l, n, o, K, L, f, g, q, r, N, c, O, P, Q, R i
	var S, s, T, U, V, W, t, w, x, X i
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4)))
	if y == 0 {
		goto b
	}
	d = 0
	e = d
	h = d
	j = d
c:
	z = *I(p.Add(a, v(u(l0))+68))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(z+e)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 164, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	k = C + base.B2i32(E != 0)
	F = *I(p.Add(a, u(b)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 172, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 15 {
		goto d
	}
	l = k
e:
	n = l + j
	o = h + 1
	K = *I(p.Add(a, v(u(l0))+272))
	if u(o) < u(K) {
		e = e + 4
		h = o
		j = n
		goto c
	}
	if !(u(n) <= 3072) {
		return 1
	}
b:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4)))
	if L != 0 {
		goto f
	}
	return 0
a:
	return 0
d:
	l = k + 2
	goto e
f:
	f = 0
	g = f
	q = f
	r = f
g:
	N = *I(p.Add(a, v(u(l0))+72))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(N+g)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 164, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	s = Q + base.B2i32(S != 0)
	T = *I(p.Add(a, u(c)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 172, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 15 {
		goto h
	}
	t = s
i:
	w = t + r
	x = q + 1
	X = *I(p.Add(a, v(u(l0))+276))
	if u(x) < u(X) {
		g = g + 4
		q = x
		r = w
		goto g
	}
	return base.B2i32(3072 < u(w))
h:
	t = s + 2
	goto i
}
func Fn23120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, c, o, q, r, d, s, t, e, w, x, y, f, z, A, C i
	var D, E, F, G, H, K, L, g, h, j, N, O, P, Q, R, S i
	var T, U, l i
	_ = z
	n = m.G0
	c = n - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 9976296
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 4294967296
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6244, 4)))
	q = *I(p.Add(a, v(u(l0))+v(k[10])))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	d = Fn23119(m, l0, l1, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	t = *I(p.Add(a, v(u(l0))+v(k[10])))
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4))) = e
	*I(p.Add(a, v(u(l0))+v(k[11]))) = 2
	w = i(*B(p.Add(a, v(u(l0))+1434)))
	if w&96 == e {
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+1024))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 1042, 1))))
	if y != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6944, 4)))
	if f == 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+8)) = f
e:
	*I(p.Add(a, v(u(l0))+v(k[12]))) = c + 4
b:
	z = Fn13080(m, d, l2, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = i(*B(p.Add(a, v(u(l0))+1434)))
	if C&96 == 0 {
		goto c
	}
	D = *I(p.Add(a, v(u(l0))+1024))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 1042, 1))))
	if E != 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6944, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	*I(p.Add(a, v(u(l0))+v(k[12]))) = G
c:
	*I(p.Add(a, v(u(l0))+v(k[11]))) = o
	H = *I(p.Add(a, v(u(l0))+v(k[10])))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 20, 4))) = r
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 72, 4)))
	if L != 3 {
		l = 0
		goto f
	}
d:
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if h == g {
		goto g
	}
	j = h + g
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))))
	P = N | O
	*B(p.Add(a, u(j))) = b(P)
h:
	l = 1
f:
	m.G0 = c + 16
	return l
a:
	return 0
g:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if Q != 1 {
		goto i
	}
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 17, 1))) = b(R)
	S = m.G1
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+384)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = U
i:
	goto h
}
func Fn23525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A j
	var k, b, e, c, l, n i
	var B, C, o, q, r, s, t, w, f, x, g, y, z, h d
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = 0
	k = base.I32_wrap_i64(j(v(A)>>9)) & 1073741823
	if u(k) < 4 {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+8))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if e == 0 {
		goto a
	}
	if u(i(u(k+-4)>>4)) < u(e) {
		goto a
	}
	B = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	C = *D(p.Add(a, v(u(b))+4))
	c = b + 20
	l = e
	o = B
	q = C
	r = d(0)
b:
	n = l + -1
	if n != 0 {
		goto c
	}
	return 0
a:
	return 1
c:
	s = *D(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	w = base.F64_sub(q, t)
	f = base.F64_mul(w, w)
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		z = f
		goto d
	}
	x = base.F64_sub(o, s)
	g = base.F64_add(f, base.F64_mul(x, x))
	if base.I64_reinterpret_f64(g)&9223372036854775807 < 9218868437227405312 {
		goto e
	}
	y = g
f:
	z = y
d:
	h = base.F64_add(r, z)
	*D(p.Add(a, u(l1))) = h
	if base.I64_reinterpret_f64(h)&9223372036854775807 < 9218868437227405312 {
		c = c + 16
		l = n
		o = s
		q = t
		r = h
		goto b
	}
	goto a
e:
	y = base.F64_sqrt(g)
	goto f
}
func Fn24255(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, y, c, z, k, f, A, g, B, d, C, e, l, h, n i
	var D, o, E, q, F, G, r, s, t, w, x, H i
	_, _ = y, C
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	y = base.B2i32(b < 0)
	if b < 0 {
		goto b
	}
	c = b
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < b {
		goto d
	}
	k = z
e:
	if c != k {
		goto a
	}
	if c < 1 {
		goto a
	}
	f = Fn52206(m, c<<3, 16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	if f == 0 {
		goto g
	}
	g = 0
	B = *I(p.Add(a, v(u(l0))+12))
	d = *I(p.Add(a, v(u(l0))+4))
	C = base.B2i32(d < g)
	if d < g {
		goto h
	}
	e = d
i:
	if e == 0 {
		goto j
	}
	l = l0 + 8
	h = g
	n = e
k:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if d < g {
		goto l
	}
	o = l
m:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+h)), 0, 4))) = E
	q = n + -1
	if q != 0 {
		h = h + 4
		n = q
		goto k
	}
j:
	if -1 < d {
		goto n
	}
	F = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, F)
	a = m.M
n:
	*I(p.Add(a, v(u(l0))+16)) = c << 1
	*I(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, v(u(l0))+4)) = -1
	t = e
	w = f + e<<2
o:
	*I(p.Add(a, v(u(l0))+12)) = t + 1
	x = w
p:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = H
g:
	return
a:
	G = *I(p.Add(a, v(u(l0))+8))
	if b < 0 {
		goto q
	}
	r = l0 + 8
r:
	s = r + c<<2
	if b < 0 {
		t = j
		w = s
		goto o
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
	x = s
	goto p
b:
	c = j
	goto c
d:
	k = 2
	goto e
f:
	return
h:
	e = B
	goto i
l:
	o = D
	goto m
q:
	r = G
	goto r
}
func Fn24375(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, e, c, d i
	var g, k j
	f = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10715388
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = g
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = 2048
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 324, 4))) = e
	*I(p.Add(a, v(u(l0))+200)) = e
	*I(p.Add(a, v(u(l0))+88)) = e
	*J(p.Add(a, v(u(l0))+80)) = 0
	*I(p.Add(a, u(l0))) = 10224112
	base.MemoryFill(m, l0+100, i(0), i(97))
	base.MemoryFill(m, l0+216, i(0), i(106))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 8))) = 0
	c = 0
	*I(p.Add(a, v(u(l0))+40)) = c
	*I(p.Add(a, v(u(l0))+328)) = 16843009
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+340)), 0, 2))) = h(c)
	*I(p.Add(a, v(u(l0))+52)) = c
	*I(p.Add(a, v(u(l0))+36)) = l0 + 32
	d = 14814388
	*I(p.Add(a, v(u(l0))+32)) = d
	*I(p.Add(a, v(u(l0))+64)) = c
	*I(p.Add(a, v(u(l0))+48)) = l0 + 44
	*I(p.Add(a, v(u(l0))+44)) = d
	*I(p.Add(a, v(u(l0))+76)) = c
	*I(p.Add(a, v(u(l0))+60)) = l0 + 56
	*I(p.Add(a, v(u(l0))+56)) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 1))) = b(f)
	*I(p.Add(a, v(u(l0))+72)) = l0 + 68
	*I(p.Add(a, v(u(l0))+68)) = d
	return l0
}
func Fn24865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, f, b, c, s, g, h, t, w, x, y, z, A, k, d, e i
	var C, l, n, D, E, o, q, F, G i
	var H, K j
	r = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = f
	c = f
c:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	g = s + -9
	if 23 < u(g) {
		goto d
	}
	if i(1)<<(uint(g)%32)&8388627 != 0 {
		h = 1
		b = b + h
		c = c + h
		goto c
	}
d:
	*I(p.Add(a, u(l2))) = b
	t = *I(p.Add(a, v(u(l1))+24))
	if t != 0 {
		goto a
	}
	w = i(*B(p.Add(a, u(c))))
	if w != 0 {
		goto e
	}
	o = b
	q = 1
f:
	*I(p.Add(a, v(u(l1))+24)) = q
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, v(u(l1))+28)) = o - F
a:
	K = *J(p.Add(a, v(u(l1))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = K
	G = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l1))+12)) = G
	return
e:
	Fn24866(m, l1, l2, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	A = *I(p.Add(a, v(u(l1))+24))
	if A != 0 {
		goto a
	}
	k = *I(p.Add(a, u(l2)))
	d = k
	e = k
h:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	l = C + -9
	if 23 < u(l) {
		goto b
	}
	if i(1)<<(uint(l)%32)&8388627 == 0 {
		goto b
	}
	n = 1
	d = d + n
	e = e + n
	goto h
g:
	y = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = r
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = z
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	return
b:
	*I(p.Add(a, u(l2))) = d
	D = *I(p.Add(a, v(u(l1))+24))
	if D != 0 {
		goto a
	}
	E = i(*B(p.Add(a, u(e))))
	if E == 0 {
		goto a
	}
	o = d
	q = 2
	goto f
}
func Fn24896(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) {
	b := m.M
	var q, a, e, c, r, f, g, s, k, l, n, t, w, x, y, z i
	var A, B, C, D, E i
	var d, o, F j
	_, _, _, _ = x, z, B, D
	q = m.G0
	a = q - 48
	m.G0 = a
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if e != 0 {
		f = e
		goto b
	}
	c = Fn9012(m, 1)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(b, v(u(l0))+20)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4))) = c
	f = c
b:
	d = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+32)), 0, 8))) = d
	*J(p.Add(b, base.MemoryEA(m, v(u(a+40)), 0, 8))) = d
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8))) = d
	*J(p.Add(b, v(u(a))+8)) = l2 & 4294967295
	if l1 != 0 {
		goto c
	}
	g = 10036784
d:
	*I(p.Add(b, u(a))) = g
	Fn17600(m, a+24, a, f)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	o = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+16)), 0, 8))) = o
	*J(p.Add(b, v(u(a))+8)) = o
	*J(p.Add(b, u(a))) = l3
	if v(l3) < 2147483648 {
		goto e
	}
	k = 470
f:
	if -1 < l3 {
		goto g
	}
	l = 278
h:
	if v(l3) < 4294967296 {
		goto i
	}
	n = l
j:
	*H(p.Add(b, v(u(a))+22)) = h(n)
	Fn24887(m, l0, 6, a+24, a, 0)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto k
	}
	B = Fn17561(m, a)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn17561(m, a+24)
	b = m.M
	E = m.ExcPending
	if E == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
c:
	g = l1
	goto d
e:
	k = 502
	goto f
g:
	l = 406
	goto h
i:
	n = k
	goto j
k:
	w = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	x = Fn17561(m, a)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn17561(m, a+24)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
}
func Fn24897(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) {
	b := m.M
	var q, a, e, c, r, f, g, s, k, l, n, t, w, x, y, z i
	var A, B, C, D, E i
	var d, o, F j
	_, _, _, _ = x, z, B, D
	q = m.G0
	a = q - 48
	m.G0 = a
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if e != 0 {
		f = e
		goto b
	}
	c = Fn9012(m, 1)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(b, v(u(l0))+20)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4))) = c
	f = c
b:
	d = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+32)), 0, 8))) = d
	*J(p.Add(b, base.MemoryEA(m, v(u(a+40)), 0, 8))) = d
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8))) = d
	*J(p.Add(b, v(u(a))+8)) = l2 & 4294967295
	if l1 != 0 {
		goto c
	}
	g = 10036784
d:
	*I(p.Add(b, u(a))) = g
	Fn17600(m, a+24, a, f)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	o = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+16)), 0, 8))) = o
	*J(p.Add(b, v(u(a))+8)) = o
	*J(p.Add(b, u(a))) = l3
	if v(l3) < 2147483648 {
		goto e
	}
	k = 470
f:
	if -1 < l3 {
		goto g
	}
	l = 278
h:
	if v(l3) < 4294967296 {
		goto i
	}
	n = l
j:
	*H(p.Add(b, v(u(a))+22)) = h(n)
	Fn24887(m, l0, 7, a+24, a, 0)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto k
	}
	B = Fn17561(m, a)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn17561(m, a+24)
	b = m.M
	E = m.ExcPending
	if E == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
c:
	g = l1
	goto d
e:
	k = 502
	goto f
g:
	l = 406
	goto h
i:
	n = k
	goto j
k:
	w = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	x = Fn17561(m, a)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn17561(m, a+24)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
}
func Fn25366(m *base.Module, l0 int32) {
	a := m.M
	var r, c, l, g, e, h, n, s, t, d, o, f, q, w, x, k i
	var y, z, A, C, D, E, F, G, H, J, K, L i
	var N j
	_ = z
	r = m.G0
	c = r - 16
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4344, 4)))
	if l == 0 {
		goto b
	}
	g = l
	e = 0
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 100, 4)))
	if n == 0 {
		d = e
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 332, 4)))
	if t == 0 {
		d = e
		goto c
	}
	*I(p.Add(a, u(h))) = e
	d = h
c:
	o = *I(p.Add(a, u(g)))
	if o != 0 {
		g = o
		e = d
		goto d
	}
	if d == 0 {
		goto b
	}
	f = d
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn25358(m, l0, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	k = Fn9646(m, c+4, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn25355(m, l0+4332, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if -1 < G {
		goto g
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	J = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, H, J&2147483647)
	a = m.M
g:
	if q != 0 {
		f = q
		goto e
	}
b:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4352, 4)))
	if K != 0 {
		goto h
	}
	L = 0
	*B(p.Add(a, v(u(l0))+904)) = b(L)
h:
	m.G0 = c + 16
	return
a:
	return
f:
	C = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if -1 < D {
		goto i
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	F = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, E, F&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn25381(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, k, f, y, z, g, d, e, l, h, A, C, n, c, o i
	var q, D, r, E, F, G, s, H, t, K i
	var L j
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	x = *I(p.Add(a, v(u(l0))+4))
	if -1 < x {
		goto b
	}
	k = w
c:
	if u(l1) <= u(k) {
		goto a
	}
	f = Fn52206(m, l1<<4, 16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if f != 0 {
		goto e
	}
	return 1
a:
	return 0
b:
	k = 3
	goto c
e:
	z = *I(p.Add(a, v(u(l0))+12))
	g = *I(p.Add(a, v(u(l0))+4))
	if g < 0 {
		goto f
	}
	d = g
g:
	if d == 0 {
		t = g
		goto h
	}
	e = 0
	l = d
i:
	h = f + e
	A = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, v(u(l0))+4))
	if C < 0 {
		goto j
	}
	n = l0 + 8
k:
	c = n + e
	L = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = L
	o = 8
	q = c + o
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+o)), 0, 4))) = D
	*J(p.Add(a, u(c))) = 0
	*I(p.Add(a, u(q))) = 0
	r = 12
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+r)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h+r)), 0, 1))) = b(E)
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+11)), 0, 1))))
	if -1 < F {
		goto l
	}
	G = *I(p.Add(a, u(c)))
	Fn9058(m, G)
	a = m.M
l:
	s = l + -1
	if s != 0 {
		e = e + 16
		l = s
		goto i
	}
	H = *I(p.Add(a, v(u(l0))+4))
	t = H
h:
	if -1 < t {
		goto m
	}
	K = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, K)
	a = m.M
m:
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, v(u(l0))+12)) = d
	goto a
d:
	return 0
f:
	d = z
	goto g
j:
	n = A
	goto k
}
func Fn25432(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, g, s, d, t, e, w, x, y, z, A, C, h, D, E, F i
	var G, H, k, K, L, c, l, n, o, N, q, f, O, P, Q, R i
	var S, T, V i
	var W j
	_, _ = y, Q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 312, 4)))
	if g == 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 100, 4)))
	if s != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = 0
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if d == 0 {
		goto d
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if t != 1 {
		h = d
		goto e
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = 0
	w = *I(p.Add(a, u(e)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 528, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	*B(p.Add(a, v(u(l0))+36)) = b(A)
	C = *I(p.Add(a, v(u(l0))+28))
	h = C
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 4)))
	if E == 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	W = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 8)))
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18379848), 4)))))
	if G == 1 {
		goto c
	}
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if H != 0 {
		goto f
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 72, 4)))
	if K != 3 {
		c = 0
		goto g
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 600, 4)))
	c = L
g:
	l = 0
	if c == 1317 {
		goto h
	}
	n = c
i:
	if c == 1053 {
		goto j
	}
	o = n
k:
	q = o
l:
	f = 0
	O = *I(p.Add(a, v(u(l1))+1032))
	P = *I(p.Add(a, v(u(l1))+1036))
	Q = Fn43746(m, l1, f, O, P, base.B2i32(W&1 == 0), f, f, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	S = *I(p.Add(a, v(u(l0))+28))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	Fn14731(m, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	return
a:
	return
f:
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	q = N
	goto l
h:
	n = l
	goto i
j:
	o = l
	goto k
}
func Fn25440(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, n, o, b, c, q, r, d, s, t, w, e, x, y, z i
	var A, C, D, E, F, f, G, H i
	var g, h, K, L, N j
	_, _, _ = q, C, E
	k = m.G0
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1440, 8)))
	*J(p.Add(a, v(u(l1))+1440)) = g & -262145
	h = j(v(g) >> 18)
	Fn25432(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4))) = b
	if base.I32_wrap_i64(h)&1 == b {
		goto d
	}
	N = *J(p.Add(a, v(u(l1))+1440))
	*J(p.Add(a, v(u(l1))+1440)) = N | 262144
d:
	c = 1
	q = Fn43649(m, l1, c, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4)))
	if d == 0 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn23139(m, l1, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+272))
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = e
	*I(p.Add(a, v(u(l0))+272)) = e
e:
	x = *I(p.Add(a, v(u(l0))+28))
	if x == 0 {
		goto f
	}
	Fn25441(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+28)) = 0
f:
	z = *I(p.Add(a, v(u(l0))+248))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 156, 1))))
	if A&1 != 0 {
		goto b
	}
	C = Fn28317(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn28315(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4)))
	if f == 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 308, 4)))
	m.T0[G].(func(*base.Module, i))(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	return
c:
	n = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	if base.I32_wrap_i64(h)&1 == 0 {
		goto g
	}
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1440, 8)))
	*J(p.Add(a, v(u(l1))+1440)) = L | 262144
g:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
a:
	return
}
func Fn25945(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, y, c, z, k, f, A, g, B, d, C, e, l, h, n i
	var D, o, E, q, F, G, r, s, t, w, x, H i
	_, _ = y, C
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	y = base.B2i32(b < 0)
	if b < 0 {
		goto b
	}
	c = b
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < b {
		goto d
	}
	k = z
e:
	if c != k {
		goto a
	}
	if c < 1 {
		goto a
	}
	f = Fn52206(m, c<<3, 16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	if f == 0 {
		goto g
	}
	g = 0
	B = *I(p.Add(a, v(u(l0))+12))
	d = *I(p.Add(a, v(u(l0))+4))
	C = base.B2i32(d < g)
	if d < g {
		goto h
	}
	e = d
i:
	if e == 0 {
		goto j
	}
	l = l0 + 8
	h = g
	n = e
k:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if d < g {
		goto l
	}
	o = l
m:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+h)), 0, 4))) = E
	q = n + -1
	if q != 0 {
		h = h + 4
		n = q
		goto k
	}
j:
	if -1 < d {
		goto n
	}
	F = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, F)
	a = m.M
n:
	*I(p.Add(a, v(u(l0))+16)) = c << 1
	*I(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, v(u(l0))+4)) = -1
	t = e
	w = f + e<<2
o:
	*I(p.Add(a, v(u(l0))+12)) = t + 1
	x = w
p:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = H
g:
	return
a:
	G = *I(p.Add(a, v(u(l0))+8))
	if b < 0 {
		goto q
	}
	r = l0 + 8
r:
	s = r + c<<2
	if b < 0 {
		t = j
		w = s
		goto o
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
	x = s
	goto p
b:
	c = j
	goto c
d:
	k = 10
	goto e
f:
	return
h:
	e = B
	goto i
l:
	o = D
	goto m
q:
	r = G
	goto r
}
func Fn25973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64) {
	a := m.M
	var r, b, s, t, w, x, f, g, e, h, k, l, y, z, n, A i
	var c, o, d, q, B, C j
	r = m.G0
	b = r - 16
	m.G0 = b
	if base.I64_popcnt(l3) != 1 {
		goto c
	}
	if base.I64_popcnt(l4) == 1 {
		goto d
	}
c:
	if l3 == 0 {
		goto e
	}
	c = l3
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	Fn25975(m, s+base.I32_wrap_i64(base.I64_ctz(c))<<6, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	o = (c + -1) & c
	if base.B2i32(o == 0) == 0 {
		c = o
		goto f
	}
e:
	if l4 == 0 {
		goto b
	}
	d = l4
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	Fn25975(m, w+base.I32_wrap_i64(base.I64_ctz(d))<<6, b+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	q = (d + -1) & d
	if q != 0 {
		d = q
		goto g
	}
b:
	m.G0 = b + 16
	return
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = 6
	e = f + base.I32_wrap_i64(base.I64_ctz(l3))<<(uint(g)%32)
	B = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	*J(p.Add(a, v(u(e))+24)) = B | l4
	h = base.I32_wrap_i64(base.I64_ctz(l4)) << (uint(g) % 32)
	k = f + h
	C = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8)))
	*J(p.Add(a, v(u(k))+24)) = C | l3
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	l = 12
	Fn25975(m, e+l, b+l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(b))+12)) = l2
	n = 12
	Fn25975(m, z+h+n, b+n)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto b
	}
a:
	return
}
func Fn26087(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, h, o, d, q, k, l, e, r, j, s, n, f, t, g i
	var w, x i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_popcnt(b)
	if 1 < u(h) {
		if u(c) < u(b) {
			d = c
		} else {
			o = base.I32_rem_u_s(c, b)
			d = o
		}
	} else {
		d = (b + -1) & c
	}
	if l2 != 0 {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		*I(p.Add(a, u(l1))) = s
		*I(p.Add(a, u(l2))) = l1
		n = *I(p.Add(a, u(l1)))
		if n == 0 {
		} else {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
			if 1 < u(h) {
				if u(f) < u(b) {
					g = f
				} else {
					t = base.I32_rem_u_s(f, b)
					g = t
				}
			} else {
				g = f & (b + -1)
			}
			if g == d {
			} else {
				w = *I(p.Add(a, u(l0)))
				*I(p.Add(a, base.MemoryEA(m, v(u(w+g<<2)), 0, 4))) = l1
			}
		}
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		*I(p.Add(a, u(l1))) = q
		*I(p.Add(a, v(u(l0))+12)) = l1
		k = *I(p.Add(a, u(l0)))
		*I(p.Add(a, base.MemoryEA(m, v(u(k+d<<2)), 0, 4))) = l0 + 12
		l = *I(p.Add(a, u(l1)))
		if l == 0 {
		} else {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
			if 1 < u(h) {
				if u(e) < u(b) {
					j = e
				} else {
					r = base.I32_rem_u_s(e, b)
					j = r
				}
			} else {
				j = e & (b + -1)
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(k+j<<2)), 0, 4))) = l1
		}
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = x + 1
	return
}
func Fn26178(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, h, j, k, l, n, o, q, r, s, c, t, w i
	var x, y, z, A, B, C, D, E, F, b, G, H, J, K, L, N i
	var O, P, Q, R i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = Fn9694(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn9694(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn9471(m, f, h)
	a = m.M
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	o = Fn9694(m, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn9694(m, l)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = Fn9471(m, o, r)
	a = m.M
	if k < 0 {
		goto c
	}
	if -1 < c {
		goto b
	}
	t = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = w
	*I(p.Add(a, u(l2))) = t
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, u(l1)))
	z = Fn9694(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn9694(m, x)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn9471(m, z, B)
	a = m.M
	if -1 < D {
		goto b
	}
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = F
	*I(p.Add(a, u(l1))) = E
	return
a:
	return
b:
	return
c:
	b = *I(p.Add(a, u(l0)))
	if !(-1 < c) {
		G = *I(p.Add(a, u(l2)))
		*I(p.Add(a, u(l0))) = G
		*I(p.Add(a, u(l2))) = b
		return
	}
	H = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = H
	*I(p.Add(a, u(l1))) = b
	J = *I(p.Add(a, u(l2)))
	K = Fn9694(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9694(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn9471(m, K, N)
	a = m.M
	if -1 < P {
		goto b
	}
	Q = *I(p.Add(a, u(l1)))
	R = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = R
	*I(p.Add(a, u(l2))) = Q
	goto b
}
func Fn26482(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, q, h, r, d, s, t, e, w, x, y, z, A, k, g i
	var C, f, D, E, l, F, G, H, K, n, L, N, c i
	var O j
	o = m.G0
	b = o - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 10282656
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if q == 0 {
		goto d
	}
	h = 0
	Fn52178(m, 1192, h, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 1
b:
	m.G0 = b + 16
	return c
d:
	d = 1
	s = Fn23974(m, l0, l1, 4096, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		c = d
		goto b
	}
	if l1 == 0 {
		goto c
	}
	e = l1
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 21, 1))))
	if y&2 != 0 {
		goto f
	}
	z = *I(p.Add(a, v(u(e))+16))
	*I(p.Add(a, u(b))) = z
	Fn52178(m, 1031, 0, b)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		c = d
		goto b
	}
a:
	return 0
c:
	L = Fn23833(m, l0+6388, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		c = d
		goto b
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1440, 8)))
	*J(p.Add(a, v(u(l0))+1440)) = O | 2097152
	c = 0
	goto b
g:
	g = l1
h:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 100, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 260, 4)))
	l = m.T0[E].(func(*base.Module, i, i) i)(m, f, 46)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l == 0 {
		goto i
	}
	G = *I(p.Add(a, u(f)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 48, 4)))
	m.T0[H].(func(*base.Module, i, i, i))(m, f, l, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = d
	goto b
f:
	k = *I(p.Add(a, v(u(e))+4))
	if k != 0 {
		e = k
		goto e
	}
	goto g
i:
	n = *I(p.Add(a, v(u(g))+4))
	if n != 0 {
		g = n
		goto h
	}
	goto c
	goto c
}
func Fn26507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, e, t, w, x, y, z, A, h, k, l, b, f, c, B i
	var g, C, D, E, F, G, H, J, K, n, L, o, N, O, P, Q i
	var R, j, d, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 280, 4)))
	e = m.T0[s].(func(*base.Module, i) i)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 116, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 17 {
		h = e
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 4)))
	h = A
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if k != 0 {
		goto f
	}
	return 0
a:
	return 0
f:
	l = 0
	b = k
	f = l
	c = l
g:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 280, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 80, 4)))
	J = m.T0[H].(func(*base.Module, i, i, i) i)(m, h, E, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto h
	}
	d = c
b:
	q = *I(p.Add(a, u(b)))
	if q != 0 {
		b = q
		f = f + 1
		c = d
		goto g
	}
	return d
d:
	return b
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if n == 0 {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 4)))
	if L == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	N = *I(p.Add(a, v(u(g))+56))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 112, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 32, 4)))
	Q = m.T0[P].(func(*base.Module, i, i, i) i)(m, o, n, N)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	goto d
c:
	if c != 0 {
		goto i
	}
	j = b
j:
	if l2 == 0 {
		d = j
		goto b
	}
	if c != 0 {
		d = j
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	d = b
	goto b
i:
	j = c
	goto j
}
func Fn26775(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, r, s, t, w, x, f, y, z, A, b, B, g, d, C i
	var h, e, D, E, j, F, c, G, k, H, l, n i
	_, _, _ = B, D, G
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if o < 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if q <= -1 {
		goto a
	}
	f = l1 + 4
e:
	y = Fn25318(m, l0, 4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b = *I(p.Add(a, v(u(l1))+4))
	B = base.B2i32(b < 0)
	if b < 0 {
		goto f
	}
	g = b
g:
	if g == 0 {
		n = b
		goto h
	}
	d = l1 + 8
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b < 0 {
		goto i
	}
	h = d
j:
	e = h
k:
	D = Fn25306(m, l0, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	j = e + 4
	F = *I(p.Add(a, v(u(l1))+8))
	c = *I(p.Add(a, v(u(l1))+4))
	G = base.B2i32(c < 0)
	if c < 0 {
		goto l
	}
	k = d
m:
	H = *I(p.Add(a, v(u(l1))+12))
	if c < 0 {
		goto n
	}
	l = c
o:
	if j != k+l<<2 {
		e = j
		goto k
	}
	n = c
h:
	if n < 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 0
	return l0
a:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = x
	*I(p.Add(a, v(u(l1))+4)) = 0
	return l0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if !(r <= -1) {
		f = l1 + 4
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, s)
	a = m.M
	goto a
c:
	return l0
b:
	return 0
f:
	g = A
	goto g
i:
	h = C
	goto j
l:
	k = F
	goto m
n:
	l = H
	goto o
p:
	*I(p.Add(a, v(u(l1))+12)) = 0
	goto c
}
func Fn26776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, r, s, t, w, x, f, y, z, A, b, B, g, d, C i
	var h, e, D, E, j, F, c, G, k, H, l, n i
	_, _, _ = B, D, G
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if o < 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if q <= -1 {
		goto a
	}
	f = l1 + 4
e:
	y = Fn25756(m, l0, 4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b = *I(p.Add(a, v(u(l1))+4))
	B = base.B2i32(b < 0)
	if b < 0 {
		goto f
	}
	g = b
g:
	if g == 0 {
		n = b
		goto h
	}
	d = l1 + 8
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b < 0 {
		goto i
	}
	h = d
j:
	e = h
k:
	D = Fn26777(m, l0, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	j = e + 4
	F = *I(p.Add(a, v(u(l1))+8))
	c = *I(p.Add(a, v(u(l1))+4))
	G = base.B2i32(c < 0)
	if c < 0 {
		goto l
	}
	k = d
m:
	H = *I(p.Add(a, v(u(l1))+12))
	if c < 0 {
		goto n
	}
	l = c
o:
	if j != k+l<<2 {
		e = j
		goto k
	}
	n = c
h:
	if n < 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 0
	return l0
a:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = x
	*I(p.Add(a, v(u(l1))+4)) = 0
	return l0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if !(r <= -1) {
		f = l1 + 4
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, s)
	a = m.M
	goto a
c:
	return l0
b:
	return 0
f:
	g = A
	goto g
i:
	h = C
	goto j
l:
	k = F
	goto m
n:
	l = H
	goto o
p:
	*I(p.Add(a, v(u(l1))+12)) = 0
	goto c
}
func Fn26887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, t, b, d, f, g, w, h, x, y, z, l, n, c, o, q i
	var A, C, D, E, r, s, F i
	var G, H, K j
	_, _, _, _ = y, z, D, F
	e = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 3468
	*I(p.Add(a, v(u(b))+24)) = 503812
	d = i(*B(p.Add(a, base.MemoryEA(m, 0, 17906812, 1))))
	if d != 0 {
		goto b
	}
	f = e
c:
	*I(p.Add(a, v(u(b))+20)) = f
	if d == 0 {
		goto a
	}
	g = 17820884
	w = i(*B(p.Add(a, base.MemoryEA(m, 17820884, 0, 1))))
	if w&15 != 0 {
		goto d
	}
	h = 0
	x = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if x == h {
		goto a
	}
d:
	y = Fn9547(m, g, 0)
	a = m.M
a:
	z = 0
	l = *I(p.Add(a, k[13]))
	n = *I(p.Add(a, k[14]))
	if l == n {
		s = e
		goto e
	}
	c = l
f:
	o = 8
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 8))) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(b))) = H
	q = Fn26888(m, l0, b, 0, l1, l2, l3, l4, l5)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto g
	}
	r = c + 16
	if q|base.B2i32(r == n) == 0 {
		c = r
		goto f
	}
	s = q
e:
	if d == 0 {
		goto h
	}
	F = Fn9550(m, 17820884)
	a = m.M
h:
	m.G0 = b + 32
	return s
b:
	f = 17820884
	goto c
g:
	C = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn12971(m, b+20)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto i
	}
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
i:
	return 0
}
func Fn27059(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, y, c, z, k, f, A, g, B, d, C, e, l, h, n i
	var D, o, E, q, F, G, r, s, t, w, x, H i
	_, _ = y, C
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	y = base.B2i32(b < 0)
	if b < 0 {
		goto b
	}
	c = b
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < b {
		goto d
	}
	k = z
e:
	if c != k {
		goto a
	}
	if c < 1 {
		goto a
	}
	f = Fn52206(m, c<<3, 16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	if f == 0 {
		goto g
	}
	g = 0
	B = *I(p.Add(a, v(u(l0))+12))
	d = *I(p.Add(a, v(u(l0))+4))
	C = base.B2i32(d < g)
	if d < g {
		goto h
	}
	e = d
i:
	if e == 0 {
		goto j
	}
	l = l0 + 8
	h = g
	n = e
k:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if d < g {
		goto l
	}
	o = l
m:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+h)), 0, 4))) = E
	q = n + -1
	if q != 0 {
		h = h + 4
		n = q
		goto k
	}
j:
	if -1 < d {
		goto n
	}
	F = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, F)
	a = m.M
n:
	*I(p.Add(a, v(u(l0))+16)) = c << 1
	*I(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, v(u(l0))+4)) = -1
	t = e
	w = f + e<<2
o:
	*I(p.Add(a, v(u(l0))+12)) = t + 1
	x = w
p:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = H
g:
	return
a:
	G = *I(p.Add(a, v(u(l0))+8))
	if b < 0 {
		goto q
	}
	r = l0 + 8
r:
	s = r + c<<2
	if b < 0 {
		t = j
		w = s
		goto o
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
	x = s
	goto p
b:
	c = j
	goto c
d:
	k = 1
	goto e
f:
	return
h:
	e = B
	goto i
l:
	o = D
	goto m
q:
	r = G
	goto r
}
func Fn27155(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, y, c, z, k, f, A, g, B, d, C, e, l, h, n i
	var D, o, E, q, F, G, r, s, t, w, x, H i
	_, _ = y, C
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	y = base.B2i32(b < 0)
	if b < 0 {
		goto b
	}
	c = b
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < b {
		goto d
	}
	k = z
e:
	if c != k {
		goto a
	}
	if c < 1 {
		goto a
	}
	f = Fn52206(m, c<<3, 16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	if f == 0 {
		goto g
	}
	g = 0
	B = *I(p.Add(a, v(u(l0))+12))
	d = *I(p.Add(a, v(u(l0))+4))
	C = base.B2i32(d < g)
	if d < g {
		goto h
	}
	e = d
i:
	if e == 0 {
		goto j
	}
	l = l0 + 8
	h = g
	n = e
k:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if d < g {
		goto l
	}
	o = l
m:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+h)), 0, 4))) = E
	q = n + -1
	if q != 0 {
		h = h + 4
		n = q
		goto k
	}
j:
	if -1 < d {
		goto n
	}
	F = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, F)
	a = m.M
n:
	*I(p.Add(a, v(u(l0))+16)) = c << 1
	*I(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, v(u(l0))+4)) = -1
	t = e
	w = f + e<<2
o:
	*I(p.Add(a, v(u(l0))+12)) = t + 1
	x = w
p:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = H
g:
	return
a:
	G = *I(p.Add(a, v(u(l0))+8))
	if b < 0 {
		goto q
	}
	r = l0 + 8
r:
	s = r + c<<2
	if b < 0 {
		t = j
		w = s
		goto o
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
	x = s
	goto p
b:
	c = j
	goto c
d:
	k = 1
	goto e
f:
	return
h:
	e = B
	goto i
l:
	o = D
	goto m
q:
	r = G
	goto r
}
func Fn27158(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, y, c, z, k, f, A, g, B, d, C, e, l, h, n i
	var D, o, E, q, F, G, r, s, t, w, x, H i
	_, _ = y, C
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	y = base.B2i32(b < 0)
	if b < 0 {
		goto b
	}
	c = b
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < b {
		goto d
	}
	k = z
e:
	if c != k {
		goto a
	}
	if c < 1 {
		goto a
	}
	f = Fn52206(m, c<<3, 16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	if f == 0 {
		goto g
	}
	g = 0
	B = *I(p.Add(a, v(u(l0))+12))
	d = *I(p.Add(a, v(u(l0))+4))
	C = base.B2i32(d < g)
	if d < g {
		goto h
	}
	e = d
i:
	if e == 0 {
		goto j
	}
	l = l0 + 8
	h = g
	n = e
k:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if d < g {
		goto l
	}
	o = l
m:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+h)), 0, 4))) = E
	q = n + -1
	if q != 0 {
		h = h + 4
		n = q
		goto k
	}
j:
	if -1 < d {
		goto n
	}
	F = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, F)
	a = m.M
n:
	*I(p.Add(a, v(u(l0))+16)) = c << 1
	*I(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, v(u(l0))+4)) = -1
	t = e
	w = f + e<<2
o:
	*I(p.Add(a, v(u(l0))+12)) = t + 1
	x = w
p:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = H
g:
	return
a:
	G = *I(p.Add(a, v(u(l0))+8))
	if b < 0 {
		goto q
	}
	r = l0 + 8
r:
	s = r + c<<2
	if b < 0 {
		t = j
		w = s
		goto o
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
	x = s
	goto p
b:
	c = j
	goto c
d:
	k = 1
	goto e
f:
	return
h:
	e = B
	goto i
l:
	o = D
	goto m
q:
	r = G
	goto r
}
func Fn27191(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, d, e, f, j, k, l, n, o, q, r, s, t, w, x i
	var y, z, A, g, B, C, D, E, F, G, H, J, K, L, c i
	h = m.G0
	b = h - 48
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	f = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	l = m.T0[k].(func(*base.Module, i, i, i, i, i) i)(m, e, f, f+d, 64, b+44)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != l {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if o == 0 {
		goto e
	}
d:
	q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = q
	Fn52178(m, 1059, 0, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 1
b:
	m.G0 = b + 48
	return c
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if s == 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(l0))+8))
	w = *I(p.Add(a, v(u(l0))+12))
	x = Fn27192(m, t, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto c
	}
	z = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+32)) = z
	Fn52178(m, 3813, 0, b+32)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		c = 1
		goto b
	}
a:
	return 0
c:
	g = *I(p.Add(a, v(u(l0))+8))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 264, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto f
	}
	F = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+16)) = F
	Fn52178(m, 3812, 0, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = 1
	goto b
f:
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, u(l0)))
	K = Fn10617(m, H, J, 2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = K
	goto b
}
func Fn27775(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, f, b, g, h, l, n, o, q, r, s, t, w, x, y i
	var z, A, C, D, d i
	var E j
	e = m.G0
	c = e - 32
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	b = Fn9646(m, c+20, 9359917)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 825, 1))))
	if h&128 != 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(l1))+v(k[15])))
	Fn15659(m, c+18, l, 858861, 20)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 18, 1))))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < z {
		goto e
	}
	A = *I(p.Add(a, u(b)))
	C = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, A, C&2147483647)
	a = m.M
e:
	if y&1 != 0 {
		d = 0
		goto b
	}
	*I(p.Add(a, u(c))) = 858852
	Fn52178(m, 3202, 0, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = 1
b:
	m.G0 = c + 32
	return d
a:
	return 0
c:
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < t {
		goto f
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
f:
	d = 0
	goto b
d:
	o = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < q {
		goto g
	}
	r = *I(p.Add(a, u(b)))
	s = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto a
}
func Fn27780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, f, b, g, h, l, n, o, q, r, s, t, w, x, y i
	var z, A, C, D, d i
	var E j
	e = m.G0
	c = e - 32
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	b = Fn9646(m, c+20, 9359917)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 825, 1))))
	if h&128 != 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(l1))+v(k[15])))
	Fn15659(m, c+18, l, 859256, 23)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 18, 1))))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < z {
		goto e
	}
	A = *I(p.Add(a, u(b)))
	C = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, A, C&2147483647)
	a = m.M
e:
	if y&1 != 0 {
		d = 0
		goto b
	}
	*I(p.Add(a, u(c))) = 859247
	Fn52178(m, 1227, 0, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = 1
b:
	m.G0 = c + 32
	return d
a:
	return 0
c:
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < t {
		goto f
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
f:
	d = 0
	goto b
d:
	o = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < q {
		goto g
	}
	r = *I(p.Add(a, u(b)))
	s = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto a
}
func Fn28693(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, c, s, t, d, w, x, y, z, A, C, D, E, F, G i
	var K, L, f, g, e, l, n, N, o i
	var O j
	_, _ = x, y
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if q != 0 {
		goto b
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))))
	if r != 0 {
		o = 0
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+24))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 848, 4)))
	if s == 2 {
		goto c
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 53, 1))))
	if t != 0 {
		goto d
	}
	d = 2014
e:
	*I(p.Add(a, v(u(c))+80)) = d
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d<<2+i(k[16]))), 0, 4)))
	x = Fn9465(m, c+85, w)
	a = m.M
	y = 0
	z = i(*H(p.Add(a, base.MemoryEA(m, 0, 1081176, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+601)), 0, 2))) = h(z)
	A = *I(p.Add(a, k[17]))
	*I(p.Add(a, v(u(c))+597)) = A
f:
	*I(p.Add(a, v(u(c))+848)) = 0
	K = 1
	*B(p.Add(a, v(u(l0))+52)) = b(K)
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 892, 4)))
	if L != l0+53 {
		goto g
	}
	*I(p.Add(a, v(u(c))+892)) = 0
g:
	f = 0
	*I(p.Add(a, v(u(l0))+24)) = f
	return f
a:
	return o
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e != 0 {
		goto h
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = l
	return l
i:
	g = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, v(u(l0))+36)) = g
	O = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = O + 1
	return g
c:
	C = *I(p.Add(a, v(u(l0))+44))
	D = *I(p.Add(a, v(u(l0))+32))
	E = *I(p.Add(a, v(u(l0))+20))
	F = Fn28627(m, c, C, D, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto j
	}
	if F == 0 {
		goto i
	}
	goto f
d:
	d = 2050
	goto e
j:
	return 0
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = n
	N = *I(p.Add(a, u(e)))
	*I(p.Add(a, v(u(l0))+16)) = N
	o = n
	goto a
}
func Fn29158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, q, r, c, s, t, d, w, x, y, z, e, f, A, g i
	var h, B, C, D, j, l, E, F, G, H, n i
	o = m.G0
	b = o - 48
	m.G0 = b
	q = Fn24184(m, l0, 7, l1, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		n = 0
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if s != 3 {
		d = 0
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 600, 4)))
	d = t
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = d
	w = *I(p.Add(a, v(u(l0))+v(k[18])))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = w
	x = *I(p.Add(a, v(u(l0))+1024))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y<<2)), 10835456, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = z
	e = *I(p.Add(a, v(u(l0))+1160))
	if e != 0 {
		h = e
		goto d
	}
	f = 0
	Fn26621(m, l0, f, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+1160))
	if g == 0 {
		goto e
	}
	h = g
d:
	B = *I(p.Add(a, v(u(l0))+1156))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = B
	j = h
	l = 1164
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = j
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0+l)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = F
	*I(p.Add(a, v(u(b))+16)) = 0
	*I(p.Add(a, v(u(b))+8)) = 7
	*I(p.Add(a, v(u(b))+12)) = b + 20
	G = Fn29150(m, l0, l2, b+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = G
b:
	m.G0 = b + 48
	return n
a:
	return 0
e:
	C = *I(p.Add(a, v(u(l0))+1032))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = C
	D = *I(p.Add(a, v(u(l0))+1036))
	j = D
	l = 1736
	goto f
}
func Fn29297(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, d, c, C, D, E, F, n, o, G, H, g, e, h, q i
	var r, j, s, k, t, w, x, K, L, N, O, P, Q, R, S, T i
	var U, y, f, V, l, W, X, Y i
	z = 0
	A = m.G0
	d = A - 32
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 4708583521799411664
	*J(p.Add(a, u(d))) = 4708606483430899712
	c = Fn29445(m, d+20)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 9, 1))) = b(z)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if C != D {
		goto c
	}
	E = i(*B(p.Add(a, v(u(c))+2)))
	if 245 < u((E+-58)&255) {
		goto a
	}
	F = 48
	*B(p.Add(a, v(u(c))+2)) = b(F)
a:
	y = i(*B(p.Add(a, u(c))))
	f = 255
	V = i(*B(p.Add(a, v(u(c))+2)))
	l = 70
	W = i(*B(p.Add(a, v(u(c))+5)))
	X = i(*B(p.Add(a, v(u(c))+6)))
	Y = i(*B(p.Add(a, v(u(c))+7)))
	m.G0 = d + 32
	return (base.B2i32(y == 84) | base.B2i32(u((y+-48)&f) < 10)) & base.B2i32(V&f == l) & base.B2i32(W&f == l) & base.B2i32(X&f == l) & base.B2i32(Y&f == l)
c:
	n = d + 30
	o = 0
	G = *I(p.Add(a, v(u(l1))+4))
	H = *I(p.Add(a, v(u(l1))+8))
	g = o
	e = G
	h = o
b:
	if e != H {
		goto d
	}
	w = g
	x = h
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))) = b(w)
	*B(p.Add(a, u(n))) = b(x)
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 30, 1))))
	if K != 1 {
		goto f
	}
	L = i(*B(p.Add(a, u(c))))
	if 245 < u((L+-58)&255) {
		goto g
	}
	N = 48
	*B(p.Add(a, u(c))) = b(N)
g:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 31, 1))))
	if O != 1 {
		goto a
	}
	P = i(*B(p.Add(a, v(u(c))+6)))
	if 245 < u((P+-58)&255) {
		goto a
	}
	Q = 48
	*B(p.Add(a, v(u(c))+6)) = b(Q)
	goto a
h:
	w = q
	x = t
	goto e
d:
	q = 1
	r = Fn29296(m, l0, e)
	a = m.M
	if r != 0 {
		goto i
	}
	j = q
j:
	s = e + 24
	if r != 0 {
		goto k
	}
	k = h
l:
	if k&1 == 0 {
		g = j
		e = s
		h = k
		goto b
	}
	t = 1
	if j&t == 0 {
		g = j
		e = s
		h = k
		goto b
	}
	goto h
i:
	j = g
	goto j
k:
	k = 1
	goto l
f:
	R = i(*B(p.Add(a, v(u(c))+2)))
	if 245 < u((R+-58)&255) {
		goto m
	}
	S = 48
	*B(p.Add(a, v(u(c))+2)) = b(S)
m:
	T = i(*B(p.Add(a, v(u(c))+6)))
	if 245 < u((T+-58)&255) {
		goto a
	}
	U = 48
	*B(p.Add(a, v(u(c))+6)) = b(U)
	goto a
}
func Fn29406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, o, c, d, e, q, r, s, t, w, f, x, g, y, z, A i
	var C, D, E, F, G, h, H, k, K, L, N, O, P, Q, R, T i
	var U, V, W, X, Y, Z, l, aa, ab, ac, ad, ae i
	var af, ag, ah j
	_, _, _ = K, P, ad
	n = l1
	o = m.G0
	c = o - 160
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
	*I(p.Add(a, u(l0))) = 10840776
	*B(p.Add(a, v(u(l0))+4)) = b(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
	d = l0 + 8
	e = Fn15194(m, c+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = t + -1
	if 6 < u(f) {
		g = 842672
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10844992, 4)))
	g = x
c:
	y = Fn29411(m, e+8, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn29411(m, y, 1553880)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = F + -1
	if 6 < u(h) {
		k = 842672
		goto d
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10844992, 4)))
	k = H
d:
	K = Fn29411(m, A, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn29412(m, c, e+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < W {
		goto e
	}
	X = *I(p.Add(a, u(d)))
	Y = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, X, Y&2147483647)
	a = m.M
e:
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(d))) = ah
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = Z
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(l)
	*B(p.Add(a, u(c))) = b(l)
	aa = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aa {
		goto f
	}
	ab = *I(p.Add(a, u(c)))
	ac = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
f:
	ad = Fn15197(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto g
	}
	m.G0 = c + 160
	return l0
b:
	R = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < T {
		goto h
	}
	U = *I(p.Add(a, u(d)))
	V = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, U, V&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
g:
	return 0
a:
	O = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	P = Fn15197(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto b
}
func Fn29896(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, l, n, N, o, c, O, P, Q, R, q, e, S, r, s i
	var t, T, f, U, w, V, x, y, z, A, W, g, X, B, C, E i
	var F, G, Y, h, Z, H i
	var k j
	var aa, K, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am d
	L = m.G0
	b = L - 48
	m.G0 = b
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l == n {
		goto a
	}
	N = m.G0
	o = 16
	c = N - o
	m.G0 = c
	O = Fn29922(m, l, n, c+15)
	a = m.M
	m.G0 = c + o
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*D(p.Add(a, u(l1))) = aa
	P = *I(p.Add(a, u(l0)))
	Q = *I(p.Add(a, v(u(l0))+4))
	R = m.G0
	q = 16
	e = R - q
	m.G0 = e
	S = Fn29923(m, P, Q, e+15)
	a = m.M
	m.G0 = e + q
	K = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8)))
	*D(p.Add(a, u(l2))) = K
	ab = *D(p.Add(a, u(l1)))
	*D(p.Add(a, v(u(b))+32)) = base.F64_sub(K, ab)
	*J(p.Add(a, v(u(b))+24)) = 4614256656552045848
	r = b + 24
	s = b + 32
	t = 0
	T = m.G0
	f = T - 16
	m.G0 = f
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	if base.F64_lt(ac, ad) == t {
		w = t
		goto b
	}
	U = Fn29441(m, s, r, f+15)
	a = m.M
	w = U ^ 1
b:
	m.G0 = f + 16
	if w == 0 {
		goto a
	}
	ae = Fn29908(m, l0, b+32, b+24)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	*D(p.Add(a, v(u(b))+16)) = ae
	x = b + 40
	y = 16
	z = b + y
	A = 0
	W = m.G0
	g = W - y
	m.G0 = g
	af = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	if base.F64_lt(af, ag) == A {
		B = A
		goto d
	}
	X = Fn29441(m, z, x, g+15)
	a = m.M
	B = X ^ 1
d:
	m.G0 = g + 16
	if B == 0 {
		goto a
	}
	ah = *D(p.Add(a, u(l1)))
	ai = *D(p.Add(a, u(l2)))
	*D(p.Add(a, v(u(b))+8)) = base.F64_sub(base.F64_add(ah, d(6.283185307179586)), ai)
	C = b + 8
	E = 16
	F = b + E
	G = 0
	Y = m.G0
	h = Y - E
	m.G0 = h
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	if base.F64_lt(aj, ak) == G {
		H = G
		goto e
	}
	Z = Fn29441(m, F, C, h+15)
	a = m.M
	H = Z ^ 1
e:
	m.G0 = h + 16
	if H == 0 {
		goto a
	}
	al = *D(p.Add(a, v(u(b))+24))
	*D(p.Add(a, u(l1))) = al
	am = *D(p.Add(a, v(u(b))+32))
	*D(p.Add(a, u(l2))) = base.F64_add(am, d(6.283185307179586))
a:
	m.G0 = b + 48
	return
c:
	return
}
func Fn35317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, t, w, x, y, z, A, B, C, E, F, G, H, J, K i
	var L, N, O, P, f i
	var g, h, j, c, k, e, l, n, o, q, r d
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = g
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	*D(p.Add(a, u(b))) = j
	J = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 20, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if base.F64_lt(base.F64_sub(h, g), d(6.283185307179586)) == 0 {
		goto b
	}
	c = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	k = base.F64_sub(c, j)
	if base.F64_lt(k, d(6.283185307179586)) == 0 {
		goto b
	}
	e = Fn29860(m, b+8, b)
	a = m.M
	if base.F64_lt(e, d(0)) != 0 {
		goto c
	}
	l = e
d:
	n = *D(p.Add(a, v(u(b))+8))
	o = base.F64_add(l, n)
	if base.F64_gt(o, h) == 0 {
		goto b
	}
	q = base.F64_add(k, base.F64_add(o, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(q, c)), d(3.141592653589793)) != 0 {
		goto e
	}
	r = q
f:
	if base.F64_lt(r, n) != 0 {
		f = 1
		goto g
	}
b:
	O = Fn36062(m, l0, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = O
g:
	m.G0 = b + 16
	return f
a:
	return 0
c:
	l = base.F64_add(e, d(6.283185307179586))
	goto d
e:
	r = c
	goto f
}
func Fn37780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, r, c, d, s, t, w, j, x, e, k, y, z, A, C, D i
	var E, l, n, f, F, G, H, o, J, g, K, L, q, N i
	if l2 < l3 {
		goto b
	}
	h = l2
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	c = l2
	d = l2 * 24
d:
	if h == c {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if s == 7 {
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	j = w + r*44
	if -1 < c {
		goto f
	}
	e = j + 4
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if k == y {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+16))
	C = Fn30373(m, k, z, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto h
	}
	if C < 1 {
		goto i
	}
	E = *I(p.Add(a, v(u(l0))+20))
	l = 1
	n = E | l
	*I(p.Add(a, v(u(l0))+20)) = n
	f = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 9, 1))) = b(l)
	F = i(*B(p.Add(a, v(u(f))+3)))
	if 246 < u((F+-58)&255) {
		o = n
		goto j
	}
	G = 49
	*B(p.Add(a, v(u(f))+3)) = b(G)
	H = *I(p.Add(a, v(u(l0))+20))
	o = H
j:
	g = o | 4
k:
	*I(p.Add(a, v(u(l0))+20)) = g
	if g == 7 {
		q = 1
		goto l
	}
	K = *I(p.Add(a, v(u(l0))+12))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 9, 1))))
	q = L
l:
	N = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(N)
a:
	c = c + 1
	d = d + 24
	goto d
b:
	h = l3
	goto c
e:
	return
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	e = x + d
	goto g
i:
	J = *I(p.Add(a, v(u(l0))+20))
	g = J | 2
	goto k
h:
	return
}
func Fn37784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, r, c, d, s, t, w, j, x, e, k, y, z, A, C, D i
	var E, l, n, f, F, G, H, o, J, g, K, L, q, N i
	if l2 < l3 {
		goto b
	}
	h = l2
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	c = l2
	d = l2 * 24
d:
	if h == c {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if s == 7 {
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	j = w + r*44
	if -1 < c {
		goto f
	}
	e = j + 4
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if k == y {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+16))
	C = Fn30373(m, k, z, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto h
	}
	if C < 1 {
		goto i
	}
	E = *I(p.Add(a, v(u(l0))+20))
	l = 1
	n = E | l
	*I(p.Add(a, v(u(l0))+20)) = n
	f = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 9, 1))) = b(l)
	F = i(*B(p.Add(a, v(u(f))+1)))
	if 246 < u((F+-58)&255) {
		o = n
		goto j
	}
	G = 49
	*B(p.Add(a, v(u(f))+1)) = b(G)
	H = *I(p.Add(a, v(u(l0))+20))
	o = H
j:
	g = o | 4
k:
	*I(p.Add(a, v(u(l0))+20)) = g
	if g == 7 {
		q = 1
		goto l
	}
	K = *I(p.Add(a, v(u(l0))+12))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 9, 1))))
	q = L
l:
	N = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(N)
a:
	c = c + 1
	d = d + 24
	goto d
b:
	h = l3
	goto c
e:
	return
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	e = x + d
	goto g
i:
	J = *I(p.Add(a, v(u(l0))+20))
	g = J | 2
	goto k
h:
	return
}
func Fn37818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, r, c, d, s, t, w, j, x, e, k, y, z, A, C, D i
	var E, l, n, f, F, G, H, o, J, g, K, L, q, N i
	if l2 < l3 {
		goto b
	}
	h = l2
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	c = l2
	d = l2 * 24
d:
	if h == c {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if s == 7 {
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	j = w + r*44
	if -1 < c {
		goto f
	}
	e = j + 4
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if k == y {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+16))
	C = Fn30711(m, k, z, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto h
	}
	if C < 1 {
		goto i
	}
	E = *I(p.Add(a, v(u(l0))+20))
	l = 1
	n = E | l
	*I(p.Add(a, v(u(l0))+20)) = n
	f = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 9, 1))) = b(l)
	F = i(*B(p.Add(a, v(u(f))+3)))
	if 246 < u((F+-58)&255) {
		o = n
		goto j
	}
	G = 49
	*B(p.Add(a, v(u(f))+3)) = b(G)
	H = *I(p.Add(a, v(u(l0))+20))
	o = H
j:
	g = o | 4
k:
	*I(p.Add(a, v(u(l0))+20)) = g
	if g == 7 {
		q = 1
		goto l
	}
	K = *I(p.Add(a, v(u(l0))+12))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 9, 1))))
	q = L
l:
	N = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(N)
a:
	c = c + 1
	d = d + 24
	goto d
b:
	h = l3
	goto c
e:
	return
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	e = x + d
	goto g
i:
	J = *I(p.Add(a, v(u(l0))+20))
	g = J | 2
	goto k
h:
	return
}
func Fn37822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, r, c, d, s, t, w, j, x, e, k, y, z, A, C, D i
	var E, l, n, f, F, G, H, o, J, g, K, L, q, N i
	if l2 < l3 {
		goto b
	}
	h = l2
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	c = l2
	d = l2 * 24
d:
	if h == c {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if s == 7 {
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	j = w + r*44
	if -1 < c {
		goto f
	}
	e = j + 4
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if k == y {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+16))
	C = Fn30711(m, k, z, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto h
	}
	if C < 1 {
		goto i
	}
	E = *I(p.Add(a, v(u(l0))+20))
	l = 1
	n = E | l
	*I(p.Add(a, v(u(l0))+20)) = n
	f = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 9, 1))) = b(l)
	F = i(*B(p.Add(a, v(u(f))+1)))
	if 246 < u((F+-58)&255) {
		o = n
		goto j
	}
	G = 49
	*B(p.Add(a, v(u(f))+1)) = b(G)
	H = *I(p.Add(a, v(u(l0))+20))
	o = H
j:
	g = o | 4
k:
	*I(p.Add(a, v(u(l0))+20)) = g
	if g == 7 {
		q = 1
		goto l
	}
	K = *I(p.Add(a, v(u(l0))+12))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 9, 1))))
	q = L
l:
	N = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(N)
a:
	c = c + 1
	d = d + 24
	goto d
b:
	h = l3
	goto c
e:
	return
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	e = x + d
	goto g
i:
	J = *I(p.Add(a, v(u(l0))+20))
	g = J | 2
	goto k
h:
	return
}
func Fn37856(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, d, c, z, A, C, D, k, l, E, F, f, e, g, n i
	var o, h, q, j, r, s, t, G, H, J, K, L, N, O, P, Q i
	var R, S, T, U, V, W, w i
	x = 0
	y = m.G0
	d = y - 32
	m.G0 = d
	c = Fn29445(m, d+12)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l2
	*B(p.Add(a, v(u(c))+9)) = b(x)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if z != A {
		goto d
	}
	C = i(*B(p.Add(a, v(u(c))+2)))
	if 245 < u((C+-58)&255) {
		goto b
	}
	D = 48
	*B(p.Add(a, v(u(c))+2)) = b(D)
b:
	U = i(*B(p.Add(a, v(u(c))+9)))
	if U != 0 {
		w = 0
		goto e
	}
	V = *I(p.Add(a, v(u(c))+12))
	W = Fn37966(m, V, c)
	a = m.M
	w = W
e:
	m.G0 = d + 32
	return w
d:
	k = d + 30
	l = 0
	E = *I(p.Add(a, v(u(l1))+4))
	F = *I(p.Add(a, v(u(l1))+8))
	f = l
	e = E
	g = l
c:
	if e != F {
		goto f
	}
	s = f
	t = g
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))) = b(s)
	*B(p.Add(a, u(k))) = b(t)
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 30, 1))))
	if G != 1 {
		goto h
	}
	H = i(*B(p.Add(a, u(c))))
	if 245 < u((H+-58)&255) {
		goto i
	}
	J = 48
	*B(p.Add(a, u(c))) = b(J)
i:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 31, 1))))
	if K != 1 {
		goto a
	}
	L = i(*B(p.Add(a, v(u(c))+6)))
	if 245 < u((L+-58)&255) {
		goto a
	}
	N = 48
	*B(p.Add(a, v(u(c))+6)) = b(N)
a:
	S = i(*B(p.Add(a, v(u(c))+8)))
	if 247 < u((S+-58)&255) {
		goto b
	}
	T = 50
	*B(p.Add(a, v(u(c))+8)) = b(T)
	goto b
j:
	s = n
	t = r
	goto g
f:
	n = 1
	o = Fn29294(m, l0, e)
	a = m.M
	if o != 0 {
		goto k
	}
	h = n
l:
	q = e + 24
	if o != 0 {
		goto m
	}
	j = g
n:
	if j&1 == 0 {
		f = h
		e = q
		g = j
		goto c
	}
	r = 1
	if h&r == 0 {
		f = h
		e = q
		g = j
		goto c
	}
	goto j
k:
	h = f
	goto l
m:
	j = 1
	goto n
h:
	O = i(*B(p.Add(a, v(u(c))+2)))
	if 245 < u((O+-58)&255) {
		goto o
	}
	P = 48
	*B(p.Add(a, v(u(c))+2)) = b(P)
o:
	Q = i(*B(p.Add(a, v(u(c))+6)))
	if 245 < u((Q+-58)&255) {
		goto a
	}
	R = 48
	*B(p.Add(a, v(u(c))+6)) = b(R)
	goto a
}
func Fn38232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, g, c, G, b, H, h, J, K, j, k, l, L, N, n, o i
	var q, O, P, Q, R, S, d, r, s, t, T, U, w, x, y, V i
	var W, X, Y, Z, e, z, A, B, aa, ab, C, D, E, ac, ad, ae i
	var af, ag, f i
	F = m.G0
	g = 176
	c = F - g
	m.G0 = c
	G = m.G0
	b = G - g
	m.G0 = b
	H = Fn38231(m, l1, l0)
	a = m.M
	h = Fn38231(m, l2, l1)
	a = m.M
	if H != 0 {
		goto f
	}
	if h == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	J = Fn38231(m, l1, l0)
	a = m.M
	if J == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
a:
	m.G0 = b + 176
	j = 36
	k = l3 + j
	l = l2 + j
	L = Fn29683(m, k, l)
	a = m.M
	if L == 0 {
		goto g
	}
	d = 1
b:
	if d == 0 {
		goto c
	}
	base.MemoryCopy(m, c+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, c+8, i(164))
	r = 36
	s = l2 + r
	t = l1 + r
	T = Fn29683(m, s, t)
	a = m.M
	if T == 0 {
		goto h
	}
	e = 1
d:
	if e == 0 {
		goto c
	}
	base.MemoryCopy(m, c+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, c+8, i(164))
	z = 36
	A = l1 + z
	B = l0 + z
	aa = Fn29683(m, A, B)
	a = m.M
	if aa == 0 {
		goto i
	}
	f = 1
e:
	if f == 0 {
		goto c
	}
	base.MemoryCopy(m, c+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, c+8, i(164))
c:
	m.G0 = c + 176
	return
f:
	if h != 0 {
		base.MemoryCopy(m, b+8, l0, i(168))
		base.MemoryCopy(m, l0, l2, i(164))
		base.MemoryCopy(m, l2, b+8, i(164))
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
	K = Fn38231(m, l2, l1)
	a = m.M
	if K == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto a
g:
	N = Fn29684(m, k, l)
	a = m.M
	if N == 0 {
		d = 0
		goto b
	}
	n = 56
	o = l3 + n
	q = l2 + n
	O = Fn29687(m, o, q)
	a = m.M
	if O == 0 {
		goto j
	}
	P = Fn29651(m, l3, l2)
	a = m.M
	if P != 0 {
		Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
		R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
		d = base.B2i32(Q < R)
		goto b
	}
j:
	S = Fn29606(m, o, q)
	a = m.M
	d = S
	goto b
h:
	U = Fn29684(m, s, t)
	a = m.M
	if U == 0 {
		e = 0
		goto d
	}
	w = 56
	x = l2 + w
	y = l1 + w
	V = Fn29687(m, x, y)
	a = m.M
	if V == 0 {
		goto k
	}
	W = Fn29651(m, l2, l1)
	a = m.M
	if W != 0 {
		X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
		Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
		e = base.B2i32(X < Y)
		goto d
	}
k:
	Z = Fn29606(m, x, y)
	a = m.M
	e = Z
	goto d
i:
	ab = Fn29684(m, A, B)
	a = m.M
	if ab == 0 {
		f = 0
		goto e
	}
	C = 56
	D = l1 + C
	E = l0 + C
	ac = Fn29687(m, D, E)
	a = m.M
	if ac == 0 {
		goto l
	}
	ad = Fn29651(m, l1, l0)
	a = m.M
	if ad != 0 {
		ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
		af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
		f = base.B2i32(ae < af)
		goto e
	}
l:
	ag = Fn29606(m, D, E)
	a = m.M
	f = ag
	goto e
}
func Fn38239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, g, c, X, b, Y, h, Z, aa, ab, ac, j, k, l, ad, ae i
	var n, o, q, af, ag, r, s, t, ah, ai, w, aj, ak, x, al, am i
	var an, ao, ap, d, aq, ar, y, z, A, as, at, B, C, D, au, av i
	var E, F, G, aw, ax, H, ay, az, J, aA, aB, aC, aD, aE, e, aF i
	var aG, K, L, N, aH, aI, O, P, Q, aJ, aK, R, S, T, aL, aM i
	var U, aN, aO, V, aP, aQ, aR, aS, aT, f i
	W = m.G0
	g = 176
	c = W - g
	m.G0 = c
	X = m.G0
	b = X - g
	m.G0 = b
	Y = Fn38238(m, l1, l0)
	a = m.M
	h = Fn38238(m, l2, l1)
	a = m.M
	if Y != 0 {
		goto i
	}
	if h == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	Z = Fn38238(m, l1, l0)
	a = m.M
	if Z == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
a:
	m.G0 = b + 176
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if ab != ac {
		goto j
	}
	j = 36
	k = l3 + j
	l = l2 + j
	ad = Fn29683(m, k, l)
	a = m.M
	if ad == 0 {
		goto k
	}
	d = 1
b:
	if d == 0 {
		goto e
	}
	base.MemoryCopy(m, c+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, c+8, i(164))
	aq = *I(p.Add(a, v(u(l2))+104))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if aq != ar {
		goto l
	}
	y = 36
	z = l2 + y
	A = l1 + y
	as = Fn29683(m, z, A)
	a = m.M
	if as == 0 {
		goto m
	}
	e = 1
c:
	if e == 0 {
		goto e
	}
	base.MemoryCopy(m, c+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, c+8, i(164))
	aF = *I(p.Add(a, v(u(l1))+104))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if aF != aG {
		goto n
	}
	K = 36
	L = l1 + K
	N = l0 + K
	aH = Fn29683(m, L, N)
	a = m.M
	if aH == 0 {
		goto o
	}
	f = 1
d:
	if f == 0 {
		goto e
	}
	base.MemoryCopy(m, c+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, c+8, i(164))
e:
	m.G0 = c + 176
	return
i:
	if h != 0 {
		base.MemoryCopy(m, b+8, l0, i(168))
		base.MemoryCopy(m, l0, l2, i(164))
		base.MemoryCopy(m, l2, b+8, i(164))
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
	aa = Fn38238(m, l2, l1)
	a = m.M
	if aa == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto a
j:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 160, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
	d = base.B2i32(ao < ap)
	goto b
k:
	ae = Fn29684(m, k, l)
	a = m.M
	if ae == 0 {
		d = 0
		goto b
	}
	n = 56
	o = l3 + n
	q = l2 + n
	af = Fn29687(m, o, q)
	a = m.M
	if af == 0 {
		goto f
	}
	ag = Fn29651(m, l3, l2)
	a = m.M
	if ag == 0 {
		goto f
	}
	r = 32
	s = l2 + r
	t = l3 + r
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if ah != ai {
		goto p
	}
	w = 18368059
	aj = Fn29689(m, w, t)
	a = m.M
	ak = Fn29689(m, w, s)
	a = m.M
	d = base.B2i32(aj < ak)
	goto b
f:
	an = Fn29606(m, o, q)
	a = m.M
	d = an
	goto b
p:
	x = 18368060
	al = Fn38159(m, x, t)
	a = m.M
	am = Fn38159(m, x, s)
	a = m.M
	d = base.B2i32(al < am)
	goto b
l:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	e = base.B2i32(aD < aE)
	goto c
m:
	at = Fn29684(m, z, A)
	a = m.M
	if at == 0 {
		e = 0
		goto c
	}
	B = 56
	C = l2 + B
	D = l1 + B
	au = Fn29687(m, C, D)
	a = m.M
	if au == 0 {
		goto g
	}
	av = Fn29651(m, l2, l1)
	a = m.M
	if av == 0 {
		goto g
	}
	E = 32
	F = l1 + E
	G = l2 + E
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if aw != ax {
		goto q
	}
	H = 18368059
	ay = Fn29689(m, H, G)
	a = m.M
	az = Fn29689(m, H, F)
	a = m.M
	e = base.B2i32(ay < az)
	goto c
g:
	aC = Fn29606(m, C, D)
	a = m.M
	e = aC
	goto c
q:
	J = 18368060
	aA = Fn38159(m, J, G)
	a = m.M
	aB = Fn38159(m, J, F)
	a = m.M
	e = base.B2i32(aA < aB)
	goto c
n:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	f = base.B2i32(aS < aT)
	goto d
o:
	aI = Fn29684(m, L, N)
	a = m.M
	if aI == 0 {
		f = 0
		goto d
	}
	O = 56
	P = l1 + O
	Q = l0 + O
	aJ = Fn29687(m, P, Q)
	a = m.M
	if aJ == 0 {
		goto h
	}
	aK = Fn29651(m, l1, l0)
	a = m.M
	if aK == 0 {
		goto h
	}
	R = 32
	S = l0 + R
	T = l1 + R
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aL != aM {
		goto r
	}
	U = 18368059
	aN = Fn29689(m, U, T)
	a = m.M
	aO = Fn29689(m, U, S)
	a = m.M
	f = base.B2i32(aN < aO)
	goto d
h:
	aR = Fn29606(m, P, Q)
	a = m.M
	f = aR
	goto d
r:
	V = 18368060
	aP = Fn38159(m, V, T)
	a = m.M
	aQ = Fn38159(m, V, S)
	a = m.M
	f = base.B2i32(aP < aQ)
	goto d
}
func Fn38250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, g, c, X, b, Y, h, Z, aa, j, k, l, ab, ac, n, o i
	var q, ad, ae, r, s, af, t, w, ag, x, ah, d, y, z, A, ai i
	var aj, B, C, D, ak, al, E, F, am, G, H, an, J, ao, e, K i
	var L, N, ap, aq, O, P, Q, ar, as, R, S, at, T, U, au, V i
	var av, f i
	W = m.G0
	g = 176
	c = W - g
	m.G0 = c
	X = m.G0
	b = X - g
	m.G0 = b
	Y = Fn38249(m, l1, l0)
	a = m.M
	h = Fn38249(m, l2, l1)
	a = m.M
	if Y != 0 {
		goto i
	}
	if h == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	Z = Fn38249(m, l1, l0)
	a = m.M
	if Z == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
a:
	m.G0 = b + 176
	j = 100
	k = l3 + j
	l = l2 + j
	ab = Fn29683(m, k, l)
	a = m.M
	if ab == 0 {
		goto j
	}
	d = 1
b:
	if d == 0 {
		goto c
	}
	base.MemoryCopy(m, c+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, c+8, i(164))
	y = 100
	z = l2 + y
	A = l1 + y
	ai = Fn29683(m, z, A)
	a = m.M
	if ai == 0 {
		goto k
	}
	e = 1
d:
	if e == 0 {
		goto c
	}
	base.MemoryCopy(m, c+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, c+8, i(164))
	K = 100
	L = l1 + K
	N = l0 + K
	ap = Fn29683(m, L, N)
	a = m.M
	if ap == 0 {
		goto l
	}
	f = 1
e:
	if f == 0 {
		goto c
	}
	base.MemoryCopy(m, c+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, c+8, i(164))
c:
	m.G0 = c + 176
	return
i:
	if h != 0 {
		base.MemoryCopy(m, b+8, l0, i(168))
		base.MemoryCopy(m, l0, l2, i(164))
		base.MemoryCopy(m, l2, b+8, i(164))
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
	aa = Fn38249(m, l2, l1)
	a = m.M
	if aa == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto a
j:
	ac = Fn29684(m, k, l)
	a = m.M
	if ac == 0 {
		d = 0
		goto b
	}
	n = 120
	o = l3 + n
	q = l2 + n
	ad = Fn29687(m, o, q)
	a = m.M
	if ad == 0 {
		goto f
	}
	ae = Fn29651(m, l3, l2)
	a = m.M
	if ae == 0 {
		goto f
	}
	r = -1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 96, 4)))
	if 5 < u(s) {
		t = r
		goto m
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(s<<2)), 10889172, 4)))
	t = af
m:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if 5 < u(w) {
		x = r
		goto n
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(w<<2)), 10889172, 4)))
	x = ag
n:
	d = base.B2i32(t < x)
	goto b
f:
	ah = Fn29606(m, o, q)
	a = m.M
	d = ah
	goto b
k:
	aj = Fn29684(m, z, A)
	a = m.M
	if aj == 0 {
		e = 0
		goto d
	}
	B = 120
	C = l2 + B
	D = l1 + B
	ak = Fn29687(m, C, D)
	a = m.M
	if ak == 0 {
		goto g
	}
	al = Fn29651(m, l2, l1)
	a = m.M
	if al == 0 {
		goto g
	}
	E = -1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if 5 < u(F) {
		G = E
		goto o
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(F<<2)), 10889172, 4)))
	G = am
o:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(H) {
		J = E
		goto p
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(H<<2)), 10889172, 4)))
	J = an
p:
	e = base.B2i32(G < J)
	goto d
g:
	ao = Fn29606(m, C, D)
	a = m.M
	e = ao
	goto d
l:
	aq = Fn29684(m, L, N)
	a = m.M
	if aq == 0 {
		f = 0
		goto e
	}
	O = 120
	P = l1 + O
	Q = l0 + O
	ar = Fn29687(m, P, Q)
	a = m.M
	if ar == 0 {
		goto h
	}
	as = Fn29651(m, l1, l0)
	a = m.M
	if as == 0 {
		goto h
	}
	R = -1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(S) {
		T = R
		goto q
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(S<<2)), 10889172, 4)))
	T = at
q:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if 5 < u(U) {
		V = R
		goto r
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(U<<2)), 10889172, 4)))
	V = au
r:
	f = base.B2i32(T < V)
	goto e
h:
	av = Fn29606(m, P, Q)
	a = m.M
	f = av
	goto e
}
func Fn38545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, g, c, G, b, H, h, J, K, j, k, l, L, N, n, o i
	var q, O, P, Q, R, S, d, r, s, t, T, U, w, x, y, V i
	var W, X, Y, Z, e, z, A, B, aa, ab, C, D, E, ac, ad, ae i
	var af, ag, f i
	F = m.G0
	g = 176
	c = F - g
	m.G0 = c
	G = m.G0
	b = G - g
	m.G0 = b
	H = Fn38544(m, l1, l0)
	a = m.M
	h = Fn38544(m, l2, l1)
	a = m.M
	if H != 0 {
		goto f
	}
	if h == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	J = Fn38544(m, l1, l0)
	a = m.M
	if J == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
a:
	m.G0 = b + 176
	j = 36
	k = l3 + j
	l = l2 + j
	L = Fn29683(m, k, l)
	a = m.M
	if L == 0 {
		goto g
	}
	d = 1
b:
	if d == 0 {
		goto c
	}
	base.MemoryCopy(m, c+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, c+8, i(164))
	r = 36
	s = l2 + r
	t = l1 + r
	T = Fn29683(m, s, t)
	a = m.M
	if T == 0 {
		goto h
	}
	e = 1
d:
	if e == 0 {
		goto c
	}
	base.MemoryCopy(m, c+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, c+8, i(164))
	z = 36
	A = l1 + z
	B = l0 + z
	aa = Fn29683(m, A, B)
	a = m.M
	if aa == 0 {
		goto i
	}
	f = 1
e:
	if f == 0 {
		goto c
	}
	base.MemoryCopy(m, c+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, c+8, i(164))
c:
	m.G0 = c + 176
	return
f:
	if h != 0 {
		base.MemoryCopy(m, b+8, l0, i(168))
		base.MemoryCopy(m, l0, l2, i(164))
		base.MemoryCopy(m, l2, b+8, i(164))
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
	K = Fn38544(m, l2, l1)
	a = m.M
	if K == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto a
g:
	N = Fn29684(m, k, l)
	a = m.M
	if N == 0 {
		d = 0
		goto b
	}
	n = 56
	o = l3 + n
	q = l2 + n
	O = Fn29687(m, o, q)
	a = m.M
	if O == 0 {
		goto j
	}
	P = Fn30112(m, l3, l2)
	a = m.M
	if P != 0 {
		Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
		R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
		d = base.B2i32(Q < R)
		goto b
	}
j:
	S = Fn29606(m, o, q)
	a = m.M
	d = S
	goto b
h:
	U = Fn29684(m, s, t)
	a = m.M
	if U == 0 {
		e = 0
		goto d
	}
	w = 56
	x = l2 + w
	y = l1 + w
	V = Fn29687(m, x, y)
	a = m.M
	if V == 0 {
		goto k
	}
	W = Fn30112(m, l2, l1)
	a = m.M
	if W != 0 {
		X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
		Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
		e = base.B2i32(X < Y)
		goto d
	}
k:
	Z = Fn29606(m, x, y)
	a = m.M
	e = Z
	goto d
i:
	ab = Fn29684(m, A, B)
	a = m.M
	if ab == 0 {
		f = 0
		goto e
	}
	C = 56
	D = l1 + C
	E = l0 + C
	ac = Fn29687(m, D, E)
	a = m.M
	if ac == 0 {
		goto l
	}
	ad = Fn30112(m, l1, l0)
	a = m.M
	if ad != 0 {
		ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
		af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
		f = base.B2i32(ae < af)
		goto e
	}
l:
	ag = Fn29606(m, D, E)
	a = m.M
	f = ag
	goto e
}
func Fn38552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, g, c, X, b, Y, h, Z, aa, ab, ac, j, k, l, ad, ae i
	var n, o, q, af, ag, r, s, t, ah, ai, w, aj, ak, x, al, am i
	var an, ao, ap, d, aq, ar, y, z, A, as, at, B, C, D, au, av i
	var E, F, G, aw, ax, H, ay, az, J, aA, aB, aC, aD, aE, e, aF i
	var aG, K, L, N, aH, aI, O, P, Q, aJ, aK, R, S, T, aL, aM i
	var U, aN, aO, V, aP, aQ, aR, aS, aT, f i
	W = m.G0
	g = 176
	c = W - g
	m.G0 = c
	X = m.G0
	b = X - g
	m.G0 = b
	Y = Fn38551(m, l1, l0)
	a = m.M
	h = Fn38551(m, l2, l1)
	a = m.M
	if Y != 0 {
		goto i
	}
	if h == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	Z = Fn38551(m, l1, l0)
	a = m.M
	if Z == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
a:
	m.G0 = b + 176
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if ab != ac {
		goto j
	}
	j = 36
	k = l3 + j
	l = l2 + j
	ad = Fn29683(m, k, l)
	a = m.M
	if ad == 0 {
		goto k
	}
	d = 1
b:
	if d == 0 {
		goto e
	}
	base.MemoryCopy(m, c+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, c+8, i(164))
	aq = *I(p.Add(a, v(u(l2))+104))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if aq != ar {
		goto l
	}
	y = 36
	z = l2 + y
	A = l1 + y
	as = Fn29683(m, z, A)
	a = m.M
	if as == 0 {
		goto m
	}
	e = 1
c:
	if e == 0 {
		goto e
	}
	base.MemoryCopy(m, c+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, c+8, i(164))
	aF = *I(p.Add(a, v(u(l1))+104))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if aF != aG {
		goto n
	}
	K = 36
	L = l1 + K
	N = l0 + K
	aH = Fn29683(m, L, N)
	a = m.M
	if aH == 0 {
		goto o
	}
	f = 1
d:
	if f == 0 {
		goto e
	}
	base.MemoryCopy(m, c+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, c+8, i(164))
e:
	m.G0 = c + 176
	return
i:
	if h != 0 {
		base.MemoryCopy(m, b+8, l0, i(168))
		base.MemoryCopy(m, l0, l2, i(164))
		base.MemoryCopy(m, l2, b+8, i(164))
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
	aa = Fn38551(m, l2, l1)
	a = m.M
	if aa == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto a
j:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 160, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
	d = base.B2i32(ao < ap)
	goto b
k:
	ae = Fn29684(m, k, l)
	a = m.M
	if ae == 0 {
		d = 0
		goto b
	}
	n = 56
	o = l3 + n
	q = l2 + n
	af = Fn29687(m, o, q)
	a = m.M
	if af == 0 {
		goto f
	}
	ag = Fn30112(m, l3, l2)
	a = m.M
	if ag == 0 {
		goto f
	}
	r = 32
	s = l2 + r
	t = l3 + r
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if ah != ai {
		goto p
	}
	w = 18368062
	aj = Fn30129(m, w, t)
	a = m.M
	ak = Fn30129(m, w, s)
	a = m.M
	d = base.B2i32(aj < ak)
	goto b
f:
	an = Fn29606(m, o, q)
	a = m.M
	d = an
	goto b
p:
	x = 18368063
	al = Fn38466(m, x, t)
	a = m.M
	am = Fn38466(m, x, s)
	a = m.M
	d = base.B2i32(al < am)
	goto b
l:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	e = base.B2i32(aD < aE)
	goto c
m:
	at = Fn29684(m, z, A)
	a = m.M
	if at == 0 {
		e = 0
		goto c
	}
	B = 56
	C = l2 + B
	D = l1 + B
	au = Fn29687(m, C, D)
	a = m.M
	if au == 0 {
		goto g
	}
	av = Fn30112(m, l2, l1)
	a = m.M
	if av == 0 {
		goto g
	}
	E = 32
	F = l1 + E
	G = l2 + E
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if aw != ax {
		goto q
	}
	H = 18368062
	ay = Fn30129(m, H, G)
	a = m.M
	az = Fn30129(m, H, F)
	a = m.M
	e = base.B2i32(ay < az)
	goto c
g:
	aC = Fn29606(m, C, D)
	a = m.M
	e = aC
	goto c
q:
	J = 18368063
	aA = Fn38466(m, J, G)
	a = m.M
	aB = Fn38466(m, J, F)
	a = m.M
	e = base.B2i32(aA < aB)
	goto c
n:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	f = base.B2i32(aS < aT)
	goto d
o:
	aI = Fn29684(m, L, N)
	a = m.M
	if aI == 0 {
		f = 0
		goto d
	}
	O = 56
	P = l1 + O
	Q = l0 + O
	aJ = Fn29687(m, P, Q)
	a = m.M
	if aJ == 0 {
		goto h
	}
	aK = Fn30112(m, l1, l0)
	a = m.M
	if aK == 0 {
		goto h
	}
	R = 32
	S = l0 + R
	T = l1 + R
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aL != aM {
		goto r
	}
	U = 18368062
	aN = Fn30129(m, U, T)
	a = m.M
	aO = Fn30129(m, U, S)
	a = m.M
	f = base.B2i32(aN < aO)
	goto d
h:
	aR = Fn29606(m, P, Q)
	a = m.M
	f = aR
	goto d
r:
	V = 18368063
	aP = Fn38466(m, V, T)
	a = m.M
	aQ = Fn38466(m, V, S)
	a = m.M
	f = base.B2i32(aP < aQ)
	goto d
}
func Fn38563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, g, c, X, b, Y, h, Z, aa, j, k, l, ab, ac, n, o i
	var q, ad, ae, r, s, af, t, w, ag, x, ah, d, y, z, A, ai i
	var aj, B, C, D, ak, al, E, F, am, G, H, an, J, ao, e, K i
	var L, N, ap, aq, O, P, Q, ar, as, R, S, at, T, U, au, V i
	var av, f i
	W = m.G0
	g = 176
	c = W - g
	m.G0 = c
	X = m.G0
	b = X - g
	m.G0 = b
	Y = Fn38562(m, l1, l0)
	a = m.M
	h = Fn38562(m, l2, l1)
	a = m.M
	if Y != 0 {
		goto i
	}
	if h == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	Z = Fn38562(m, l1, l0)
	a = m.M
	if Z == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
a:
	m.G0 = b + 176
	j = 100
	k = l3 + j
	l = l2 + j
	ab = Fn29683(m, k, l)
	a = m.M
	if ab == 0 {
		goto j
	}
	d = 1
b:
	if d == 0 {
		goto c
	}
	base.MemoryCopy(m, c+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, c+8, i(164))
	y = 100
	z = l2 + y
	A = l1 + y
	ai = Fn29683(m, z, A)
	a = m.M
	if ai == 0 {
		goto k
	}
	e = 1
d:
	if e == 0 {
		goto c
	}
	base.MemoryCopy(m, c+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, c+8, i(164))
	K = 100
	L = l1 + K
	N = l0 + K
	ap = Fn29683(m, L, N)
	a = m.M
	if ap == 0 {
		goto l
	}
	f = 1
e:
	if f == 0 {
		goto c
	}
	base.MemoryCopy(m, c+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, c+8, i(164))
c:
	m.G0 = c + 176
	return
i:
	if h != 0 {
		base.MemoryCopy(m, b+8, l0, i(168))
		base.MemoryCopy(m, l0, l2, i(164))
		base.MemoryCopy(m, l2, b+8, i(164))
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
	aa = Fn38562(m, l2, l1)
	a = m.M
	if aa == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	goto a
j:
	ac = Fn29684(m, k, l)
	a = m.M
	if ac == 0 {
		d = 0
		goto b
	}
	n = 120
	o = l3 + n
	q = l2 + n
	ad = Fn29687(m, o, q)
	a = m.M
	if ad == 0 {
		goto f
	}
	ae = Fn30112(m, l3, l2)
	a = m.M
	if ae == 0 {
		goto f
	}
	r = -1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 96, 4)))
	if 5 < u(s) {
		t = r
		goto m
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(s<<2)), 10889172, 4)))
	t = af
m:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if 5 < u(w) {
		x = r
		goto n
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(w<<2)), 10889172, 4)))
	x = ag
n:
	d = base.B2i32(t < x)
	goto b
f:
	ah = Fn29606(m, o, q)
	a = m.M
	d = ah
	goto b
k:
	aj = Fn29684(m, z, A)
	a = m.M
	if aj == 0 {
		e = 0
		goto d
	}
	B = 120
	C = l2 + B
	D = l1 + B
	ak = Fn29687(m, C, D)
	a = m.M
	if ak == 0 {
		goto g
	}
	al = Fn30112(m, l2, l1)
	a = m.M
	if al == 0 {
		goto g
	}
	E = -1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if 5 < u(F) {
		G = E
		goto o
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(F<<2)), 10889172, 4)))
	G = am
o:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(H) {
		J = E
		goto p
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(H<<2)), 10889172, 4)))
	J = an
p:
	e = base.B2i32(G < J)
	goto d
g:
	ao = Fn29606(m, C, D)
	a = m.M
	e = ao
	goto d
l:
	aq = Fn29684(m, L, N)
	a = m.M
	if aq == 0 {
		f = 0
		goto e
	}
	O = 120
	P = l1 + O
	Q = l0 + O
	ar = Fn29687(m, P, Q)
	a = m.M
	if ar == 0 {
		goto h
	}
	as = Fn30112(m, l1, l0)
	a = m.M
	if as == 0 {
		goto h
	}
	R = -1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(S) {
		T = R
		goto q
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(S<<2)), 10889172, 4)))
	T = at
q:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if 5 < u(U) {
		V = R
		goto r
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(U<<2)), 10889172, 4)))
	V = au
r:
	f = base.B2i32(T < V)
	goto e
h:
	av = Fn29606(m, P, Q)
	a = m.M
	f = av
	goto e
}
func Fn39161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, r, c, d, s, t, w, j, x, e, k, y, z, A, C, D i
	var E, l, n, f, F, G, H, o, J, g, K, L, q, N i
	if l2 < l3 {
		goto b
	}
	h = l2
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	c = l2
	d = l2 * 24
d:
	if h == c {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if s == 7 {
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	j = w + r*44
	if -1 < c {
		goto f
	}
	e = j + 4
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if k == y {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+16))
	C = Fn30703(m, k, z, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto h
	}
	if C < 1 {
		goto i
	}
	E = *I(p.Add(a, v(u(l0))+20))
	l = 1
	n = E | l
	*I(p.Add(a, v(u(l0))+20)) = n
	f = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 9, 1))) = b(l)
	F = i(*B(p.Add(a, v(u(f))+1)))
	if 246 < u((F+-58)&255) {
		o = n
		goto j
	}
	G = 49
	*B(p.Add(a, v(u(f))+1)) = b(G)
	H = *I(p.Add(a, v(u(l0))+20))
	o = H
j:
	g = o | 4
k:
	*I(p.Add(a, v(u(l0))+20)) = g
	if g == 7 {
		q = 1
		goto l
	}
	K = *I(p.Add(a, v(u(l0))+12))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 9, 1))))
	q = L
l:
	N = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(N)
a:
	c = c + 1
	d = d + 24
	goto d
b:
	h = l3
	goto c
e:
	return
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	e = x + d
	goto g
i:
	J = *I(p.Add(a, v(u(l0))+20))
	g = J | 2
	goto k
h:
	return
}
func Fn39220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, r, c, d, s, t, w, j, x, e, k, y, z, A, C, D i
	var E, l, n, f, F, G, H, o, J, g, K, L, q, N i
	if l2 < l3 {
		goto b
	}
	h = l2
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	c = l2
	d = l2 * 24
d:
	if h == c {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if s == 7 {
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	j = w + r*44
	if -1 < c {
		goto f
	}
	e = j + 4
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if k == y {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+16))
	C = Fn29357(m, k, z, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto h
	}
	if C < 1 {
		goto i
	}
	E = *I(p.Add(a, v(u(l0))+20))
	l = 1
	n = E | l
	*I(p.Add(a, v(u(l0))+20)) = n
	f = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 9, 1))) = b(l)
	F = i(*B(p.Add(a, v(u(f))+1)))
	if 246 < u((F+-58)&255) {
		o = n
		goto j
	}
	G = 49
	*B(p.Add(a, v(u(f))+1)) = b(G)
	H = *I(p.Add(a, v(u(l0))+20))
	o = H
j:
	g = o | 4
k:
	*I(p.Add(a, v(u(l0))+20)) = g
	if g == 7 {
		q = 1
		goto l
	}
	K = *I(p.Add(a, v(u(l0))+12))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 9, 1))))
	q = L
l:
	N = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(N)
a:
	c = c + 1
	d = d + 24
	goto d
b:
	h = l3
	goto c
e:
	return
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	e = x + d
	goto g
i:
	J = *I(p.Add(a, v(u(l0))+20))
	g = J | 2
	goto k
h:
	return
}
func Fn40037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, t, w, x, y, e, z, A, B, C, D, f, E, g, c, h i
	var k, l, F, n, d, o, q, G, r, s i
	var H, K, L, N, O, P j
	b = Fn39900(m, l0, l1, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	x = *I(p.Add(a, u(l3)))
	if w == x {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	e = y + -28
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn39901(m, l0, b, l3, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	g = *I(p.Add(a, v(u(b))+28))
	if g < f {
		goto d
	}
	c = E - g
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = c
	if c == 0 {
		goto b
	}
	h = *I(p.Add(a, u(l3)))
	k = *I(p.Add(a, v(u(l3))+4))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(k+-16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 8))) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(k+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+208)), 0, 8))) = K
	l = b + 200
	F = *I(p.Add(a, u(b)))
	if F == 5 {
		d = l
		goto f
	}
	n = *I(p.Add(a, v(u(b))+112))
	*I(p.Add(a, v(u(b))+112)) = n + 1
	d = b + n*24 + 72
f:
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = L
	o = 16
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = N
	O = *J(p.Add(a, base.MemoryEA(m, v(u(h+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+208)), 0, 8))) = O
	P = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = P
	return
a:
	return
b:
	return
c:
	q = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	r = *I(p.Add(a, v(u(b))+28))
	if r < q {
		goto g
	}
	s = G - r
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = s
	goto b
d:
	c = f
	goto e
g:
	s = q
	goto h
}
func Fn40794(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, h, f, k, l, n, w, o, c, q, r, x, s, e, y i
	var z, A, B, C, E, F, G, H, K, L, N, O, P, Q, R, S d
	var T, U, g j
	t = m.G0
	b = t - 112
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = z
	A = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = A
	f = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = f
	*I(p.Add(a, u(b))) = f
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = B
	C = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = C
	l = 8
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l2+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = T
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = U
	g = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8))) = g
	*J(p.Add(a, v(u(b))+96)) = g
	*I(p.Add(a, v(u(b))+88)) = f
	*J(p.Add(a, v(u(b))+80)) = g
	*J(p.Add(a, v(u(b))+72)) = g
	*I(p.Add(a, v(u(b))+64)) = f
	n = b + 88
	w = m.G0
	o = 16
	c = w - o
	m.G0 = c
	E = *D(p.Add(a, v(u(b))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = E
	F = *D(p.Add(a, v(u(b))+16))
	*D(p.Add(a, u(c))) = F
	Fn29842(m, c+l, c)
	a = m.M
	G = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = G
	H = *D(p.Add(a, u(c)))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8))) = H
	m.G0 = c + o
	q = b + 24
	r = b + 64
	x = m.G0
	s = 16
	e = x - s
	m.G0 = e
	K = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = K
	L = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	*D(p.Add(a, u(e))) = L
	Fn29842(m, e+8, e)
	a = m.M
	N = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = N
	O = *D(p.Add(a, u(e)))
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8))) = O
	m.G0 = e + s
	P = *D(p.Add(a, v(u(b))+96))
	Q = *D(p.Add(a, v(u(b))+104))
	R = *D(p.Add(a, v(u(b))+72))
	S = *D(p.Add(a, v(u(b))+80))
	Fn40801(m, P, Q, R, S, l1, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn42299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, s, x, c, y, z, A, B, C, E, F, G, g, q, H, K i
	var h, r, L i
	var N j
	var b, t, O, P, k, l, Q, R, S, T, e, U, n, o, V, W d
	var X, Y, f d
	w = m.G0
	s = Fn9012(m, 320)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	c = Fn41958(m, s, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10922028
	A = base.AtomicLoad32_8u(m, i(0), i(18373104))
	if A&1 != 0 {
		goto d
	}
	B = Fn8947(m, 18373104)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18373096, 8))) = 4609753056924675352
	Fn8949(m, 18373104)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
d:
	b = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	t = base.F64_abs(b)
	F = 0
	O = *D(p.Add(a, base.MemoryEA(m, 0, 18373096, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(t, O)), d(1e-10)) == F {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 4))) = base.F64_lt(b, d(0))
e:
	*I(p.Add(a, u(c))) = 10921564
	*J(p.Add(a, v(u(c))+32)) = 0
	return c
f:
	z = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = w
	Fn9018(m, s, 320)
	a = m.M
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
c:
	return 0
g:
	if base.F64_lt(t, d(1e-10)) != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 4))) = 2
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 4))) = 3
	G = m.G0
	g = G - 16
	m.G0 = g
	q = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(q) {
		goto h
	}
	if u(q) < 1044816030 {
		e = d(1)
		goto a
	}
	P = Fn11982(m, b, d(0))
	a = m.M
	e = P
a:
	m.G0 = g + 16
	*D(p.Add(a, v(u(c))+304)) = e
	K = m.G0
	h = K - 16
	m.G0 = h
	r = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(r) {
		goto i
	}
	if u(r) < 1045430272 {
		f = b
		goto b
	}
	U = Fn11985(m, b, d(0), 0)
	a = m.M
	f = U
b:
	m.G0 = h + 16
	*D(p.Add(a, v(u(c))+296)) = f
	goto e
h:
	if !(u(q) < 2146435072) {
		e = base.F64_sub(b, b)
		goto a
	}
	H = Fn11984(m, b, g)
	a = m.M
	k = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	l = *D(p.Add(a, u(g)))
	switch H & 3 {
	default:
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	}
	Q = Fn11982(m, l, k)
	a = m.M
	e = Q
	goto a
l:
	T = Fn11985(m, l, k, 1)
	a = m.M
	e = T
	goto a
k:
	S = Fn11982(m, l, k)
	a = m.M
	e = base.F64_neg(S)
	goto a
j:
	R = Fn11985(m, l, k, 1)
	a = m.M
	e = base.F64_neg(R)
	goto a
i:
	if !(u(r) < 2146435072) {
		f = base.F64_sub(b, b)
		goto b
	}
	L = Fn11984(m, b, h)
	a = m.M
	n = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	o = *D(p.Add(a, u(h)))
	switch L & 3 {
	default:
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	}
	V = Fn11985(m, o, n, 1)
	a = m.M
	f = V
	goto b
o:
	Y = Fn11982(m, o, n)
	a = m.M
	f = base.F64_neg(Y)
	goto b
n:
	X = Fn11985(m, o, n, 1)
	a = m.M
	f = base.F64_neg(X)
	goto b
m:
	W = Fn11982(m, o, n)
	a = m.M
	f = W
	goto b
}
func Fn42361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, t, w, x, y, z, A, B, C i
	var f i
	var E, F, G, g, e, H, K, h, L, N, O d
	var k, P j
	_, _ = x, y
	l = m.G0
	b = l - 48
	m.G0 = b
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = F
	*D(p.Add(a, v(u(b))+32)) = E
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 4)))
	q = Fn42345(m, b+40, b+32, 1, n, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	k = 9218868437227405312
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = k
	c = Fn41819(m, b+16, -15)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*J(p.Add(a, v(u(b))+8)) = 390842024573
	*I(p.Add(a, v(u(b))+4)) = 569480
	*I(p.Add(a, u(b))) = 241977
	Fn41820(m, c, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = *I(p.Add(a, v(u(l0))+328))
	A = *I(p.Add(a, v(u(l0))+332))
	Fn42360(m, b+40, b+32, z, A, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn42346(m, b+40, b+32, l4, l5)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		f = l0 + 304
		G = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
		g = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
		e = base.F64_add(g, g)
		H = Fn11987(m, e)
		a = m.M
		K = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
		h = base.F64_add(e, e)
		L = Fn11987(m, h)
		a = m.M
		N = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
		O = Fn11987(m, base.F64_add(e, h))
		a = m.M
		*D(p.Add(a, u(l5))) = base.F64_add(base.F64_mul(N, O), base.F64_add(base.F64_mul(K, L), base.F64_add(g, base.F64_mul(G, H))))
		m.G0 = b + 48
		return
	}
a:
	return
c:
	w = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10891920
	x = Fn8971(m, c+8)
	a = m.M
	y = Fn8959(m, c)
	a = m.M
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
}
func Fn42397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ai, c, aj, g, t, ak, b, w, k, C, E i
	var f, al, am, l, n, an, ao, ap, aq, e, h, ar, x, as, F, at d
	var au, av, aw, ax, ay, G, o, y, H, K, L, q, az, N, aA, O d
	var aB, P, aC, aD, Q, R, S, T, aE, U, aF, aG, z, r, V, W d
	var s, X, A, Y, Z, aH, aa, B, ab, ac, ad, ae, aI, aJ, af, ag d
	var aK, aL, aM, aN d
	var ah j
	ai = m.G0
	c = ai - 32
	m.G0 = c
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = f
	al = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	aj = m.G0
	g = aj - 16
	m.G0 = g
	t = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(t) {
		goto c
	}
	if u(t) < 1044816030 {
		e = d(1)
		goto a
	}
	am = Fn11982(m, f, d(0))
	a = m.M
	e = am
a:
	m.G0 = g + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(al, e)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 0
	b = l0 + 296
	w = 999
d:
	k = c + 8
	h = *D(p.Add(a, u(l5)))
	if base.F64_ne(h, d(0)) != 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = 0
	ar = *D(p.Add(a, u(l4)))
	*D(p.Add(a, u(k))) = ar
f:
	ad = *D(p.Add(a, v(u(c))+8))
	ae = *D(p.Add(a, v(u(l0))+368))
	aI = *D(p.Add(a, u(l5)))
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	af = *D(p.Add(a, v(u(c))+24))
	ag = *D(p.Add(a, v(u(c))+16))
	*D(p.Add(a, u(l5))) = base.F64_add(ae, base.F64_div(base.F64_mul(base.F64_sub(aI, ae), base.F64_sub(aJ, af)), base.F64_sub(ag, af)))
	aK = *D(p.Add(a, u(l4)))
	aL = *D(p.Add(a, u(l2)))
	*D(p.Add(a, u(l4))) = base.F64_div(base.F64_mul(aK, aL), ad)
	if w == 0 {
		goto g
	}
	aM = *D(p.Add(a, u(l2)))
	if base.F64_gt(base.F64_abs(base.F64_sub(ad, aM)), d(1e-10)) != 0 {
		goto h
	}
	aN = *D(p.Add(a, u(l3)))
	if base.F64_gt(base.F64_abs(base.F64_sub(ag, aN)), d(1e-10)) == 0 {
		goto b
	}
h:
	w = w + -1
	goto d
c:
	if !(u(t) < 2146435072) {
		e = base.F64_sub(f, f)
		goto a
	}
	ak = Fn11984(m, f, g)
	a = m.M
	l = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	n = *D(p.Add(a, u(g)))
	switch ak & 3 {
	default:
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	}
	an = Fn11982(m, n, l)
	a = m.M
	e = an
	goto a
k:
	aq = Fn11985(m, n, l, 1)
	a = m.M
	e = aq
	goto a
j:
	ap = Fn11982(m, n, l)
	a = m.M
	e = base.F64_neg(ap)
	goto a
i:
	ao = Fn11985(m, n, l, 1)
	a = m.M
	e = base.F64_neg(ao)
	goto a
b:
	m.G0 = c + 32
	return
g:
	ah = 9218868437227405312
	*J(p.Add(a, u(l5))) = ah
	*J(p.Add(a, u(l4))) = ah
	goto b
e:
	x = Fn11987(m, h)
	a = m.M
	as = Fn11986(m, h)
	a = m.M
	F = Fn41999(m, l5, x, as, l0+392)
	a = m.M
	at = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	au = *D(p.Add(a, v(u(b))+8))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	aw = Fn11989(m, h)
	a = m.M
	ax = *D(p.Add(a, v(u(b))+16))
	ay = *D(p.Add(a, u(b)))
	G = d(1)
	o = base.F64_div(G, base.F64_mul(aw, base.F64_sqrt(base.F64_sub(G, base.F64_mul(x, base.F64_mul(av, x))))))
	y = base.F64_mul(o, o)
	H = base.F64_add(au, base.F64_mul(at, F))
	K = base.F64_sqrt(base.F64_sub(y, base.F64_mul(H, H)))
	if base.F64_lt(h, d(0)) != 0 {
		goto l
	}
	L = K
m:
	q = *D(p.Add(a, u(l4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 4)))
	if C != -1 {
		goto n
	}
	az = *D(p.Add(a, v(u(b))+64))
	R = az
	S = q
o:
	T = *D(p.Add(a, v(u(b))+32))
	aE = *D(p.Add(a, v(u(b))+48))
	U = base.F64_mul(q, aE)
	aF = Fn11987(m, U)
	a = m.M
	aG = Fn11986(m, U)
	a = m.M
	z = base.F64_mul(T, aF)
	r = base.F64_mul(T, base.F64_sub(d(1), aG))
	V = R
	W = S
p:
	*D(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = r
	s = base.F64_div(base.F64_sub(W, z), base.F64_sub(V, r))
	X = base.F64_add(o, base.F64_add(base.F64_sub(base.F64_add(base.F64_mul(F, ax), ay), o), L))
	A = base.F64_add(base.F64_mul(s, base.F64_sub(X, r)), z)
	Y = base.F64_add(base.F64_mul(s, s), d(1))
	Z = base.F64_mul(s, base.F64_sqrt(base.F64_sub(base.F64_mul(y, Y), base.F64_mul(A, A))))
	aH = *D(p.Add(a, u(l5)))
	E = base.F64_gt(aH, d(0))
	if E != 0 {
		goto q
	}
	aa = Z
r:
	B = base.F64_div(base.F64_add(A, aa), Y)
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = B
	ab = base.F64_sqrt(base.F64_sub(y, base.F64_mul(B, B)))
	if E != 0 {
		goto s
	}
	ac = ab
t:
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = base.F64_add(X, ac)
	goto f
l:
	L = base.F64_neg(K)
	goto m
n:
	N = *D(p.Add(a, v(u(b))+40))
	aA = *D(p.Add(a, v(u(b))+56))
	O = base.F64_mul(q, aA)
	aB = Fn11987(m, O)
	a = m.M
	P = base.F64_mul(N, aB)
	aC = Fn11986(m, O)
	a = m.M
	aD = *D(p.Add(a, v(u(b))+64))
	Q = base.F64_add(base.F64_mul(N, base.F64_sub(d(1), aC)), aD)
	if C == 1 {
		z = q
		r = d(0)
		V = Q
		W = P
		goto p
	}
	R = Q
	S = P
	goto o
q:
	aa = base.F64_neg(Z)
	goto r
s:
	ac = base.F64_neg(ab)
	goto t
}
func Fn42536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var z, A, l, B, n, k, o, q, r i
	var H, I j
	var b, f, s, C, E, c, t, g, w, e, x, h, y, F, G, K d
	var L d
	z = 8
	A = l0 + z
	l = l2 + l3<<4
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l+z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = H
	I = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = I
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	s = base.F64_neg(f)
	C = *D(p.Add(a, u(A)))
	E = *D(p.Add(a, u(l0)))
	n = 1
	o = l + -16
	r = l3
	t = C
	w = C
	x = E
	y = E
	B = n
	k = o
	q = r
	c = t
	g = w
	e = x
	h = y
	for {
		if q < 1 {
			break
		}
		if B&1 != 0 {
			F = g
			G = h
		} else {
			F = base.F64_add(base.F64_mul(f, h), base.F64_add(base.F64_mul(b, g), c))
			G = base.F64_add(base.F64_mul(s, g), base.F64_add(base.F64_mul(b, h), e))
		}
		K = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
		L = *D(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8)))
		n = 0
		o = k + -16
		r = q + -1
		t = base.F64_add(base.F64_mul(f, e), base.F64_add(base.F64_mul(b, c), L))
		w = F
		x = base.F64_add(base.F64_mul(s, c), base.F64_add(K, base.F64_mul(b, e)))
		y = G
		B = n
		k = o
		q = r
		c = t
		g = w
		e = x
		h = y
		continue
		break
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = base.F64_add(base.F64_mul(b, c), base.F64_mul(f, e))
	*D(p.Add(a, u(l0))) = base.F64_sub(base.F64_mul(b, e), base.F64_mul(f, c))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8))) = base.F64_add(base.F64_mul(f, h), base.F64_add(base.F64_mul(b, g), c))
	*D(p.Add(a, u(l4))) = base.F64_add(base.F64_mul(s, g), base.F64_add(base.F64_mul(b, h), e))
	return
}
func Fn43592(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, c, o, q, r, s, e, t, w, x, y, z, g, A, h, k i
	var C, d, D, E, F, G, H, l, K, L, N, f, O i
	var P j
	_ = L
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	P = m.T0[q].(func(*base.Module, i) j)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 8))) = P
	s = i(*B(p.Add(a, v(u(l0))+272)))
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = e
	*I(p.Add(a, v(u(c))+8)) = e
	t = *I(p.Add(a, v(u(l0))+84))
	w = *I(p.Add(a, v(u(l0))+184))
	x = Fn43563(m, t, c+12, c+8, l0+88, e, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		f = e
		goto b
	}
	*I(p.Add(a, v(u(c))+4)) = 0
	z = *I(p.Add(a, v(u(l0))+80))
	g = *I(p.Add(a, v(u(c))+12))
	A = *I(p.Add(a, v(u(c))+8))
	h = l0 + 96
	k = Fn43988(m, g, A, h, s&1, c+4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = k
	if k == 0 {
		goto c
	}
	f = 0
b:
	m.G0 = c + 16
	return f
a:
	return 0
d:
	Fn8590(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = *I(p.Add(a, v(u(c))+4))
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))) = b(D)
	*I(p.Add(a, v(u(d))+4)) = g
	E = *I(p.Add(a, u(d)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 15 {
		f = d
		goto b
	}
	l = Fn8999(m, d, 11011604, 11147376, -2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	L = Fn43580(m, h, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = d
	goto b
}
func Fn43912(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, q, r, s, h, t, d, w, x, c, e, y, k, z, A i
	var C, D, E, F, l, G, H, n, K, L, N, O, P, Q, R, S i
	var T, U, V, W, o, X, Y, Z j
	_, _ = z, P
	f = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4))) = 0
	*I(p.Add(a, v(u(l0))+56)) = 9686712
	g = *I(p.Add(a, base.MemoryEA(m, 4, 9687504, 4)))
	*I(p.Add(a, u(l0))) = g
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g+-12)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, 8, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 4))) = r
	s = *I(p.Add(a, u(l0)))
	h = -12
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+h)), 0, 4)))
	d = l0 + t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+h)), 0, 4)))
	c = l1 + x
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = e
	T = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8)))
	*J(p.Add(a, v(u(d))+4)) = T
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(d))+12)) = y
	U = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, v(u(d))+16)) = U
	k = 28
	z = Fn8422(m, d+k, c+k)
	a = m.M
	V = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8))) = V
	W = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(d))+40)) = W
	o = 0
	*J(p.Add(a, v(u(c))+48)) = o
	*J(p.Add(a, v(u(c))+40)) = o
	X = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, v(u(d))+32)) = X
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4))) = A
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4))) = C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4))) = D
	*I(p.Add(a, v(u(c))+32)) = e
	*I(p.Add(a, v(u(c))+36)) = e
	*I(p.Add(a, v(u(c))+56)) = e
	*I(p.Add(a, v(u(c))+60)) = e
	*I(p.Add(a, v(u(c))+64)) = e
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4))) = E
	*I(p.Add(a, v(u(c))+68)) = e
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4))) = F
	*I(p.Add(a, v(u(c))+72)) = 0
	l = 80
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 1))) = b(G)
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4))) = H
	*I(p.Add(a, v(u(l0))+56)) = 9687496
	*I(p.Add(a, u(l0))) = 9687476
	n = 4
	K = Fn8144(m, l0+n, l1+n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		N = i(m.ExcTag)
		Y = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = f
		{
			m.ExcTag = u(N)
			m.ExcVals[0] = v(Y)
			m.ExcPending = 1
		}
		O = i(m.ExcTag)
		Z = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = f
		P = Fn8075(m, l0+56)
		a = m.M
		Q = m.ExcPending
		if Q != 0 {
		} else {
			{
				m.ExcTag = u(O)
				m.ExcVals[0] = v(Z)
				m.ExcPending = 1
			}
		}
		return 0
	}
	R = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+-12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+S)), 24, 4))) = K
	return l0
}
func Fn44100(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, w, g, x, y, z, A, C, D, E, b, d, h, l, e i
	var n, F, G, f i
	var H, o, q, r, K, s j
	_ = z
	t = m.G0
	c = t - 16
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 14200, 4)))
	g = 1
	*I(p.Add(a, v(u(l1))+v(k[19]))) = w | g
	x = i(*B(p.Add(a, v(u(l1))+v(k[20]))))
	if x != g {
		goto c
	}
	y = *I(p.Add(a, v(u(l1))+v(k[28])))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0 + 104
	z = Fn45066(m, y, c+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	C = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 48, 4))) = 0
a:
	m.G0 = c + 16
	return 0
c:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))))
	switch D + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		goto a
	}
d:
	return 0
f:
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	d = b + 5984
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[21]))), 32, 4)))
	if h == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	if l == 0 {
		goto b
	}
	e = l
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	Fn9018(m, e, 32)
	a = m.M
	if n != 0 {
		e = n
		goto g
	}
b:
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+i(k[22]))), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(b+i(k[23]))), 0, 8))) = q
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 6016, 4)))
	if F != 0 {
		goto h
	}
	r = -1
	*J(p.Add(a, v(u(b))+v(k[24]))) = r
	*J(p.Add(a, v(u(b))+v(k[21]))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 6024, 4))) = d
	*I(p.Add(a, v(u(b))+v(k[25]))) = d
	*I(p.Add(a, v(u(b))+v(k[22]))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+i(k[26]))), 0, 8))) = r
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 6028, 4)))
	*I(p.Add(a, v(u(b))+v(k[27]))) = G + 1
	goto a
e:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	H = *J(p.Add(a, v(u(l0))+96))
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 5904, 8))) = H
	goto a
h:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 6020, 4)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if K != o {
		goto a
	}
	s = -1
	*J(p.Add(a, v(u(f))+8)) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = s
	goto a
}
func Fn44229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, q, f, r, s, g, h, k, l, t, n, w, x, o, y i
	var z, A, C, c, D, E, b, F, G, H, J i
	var K, L, N j
	d = 0
	e = m.G0
	if l2 == d {
		f = d
		goto b
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 38, 1))))
	f = q
b:
	if l1 == 0 {
		g = d
		goto c
	}
	r = Fn25460(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		b = 0
		goto a
	}
	g = r
c:
	h = 1
	if f&(g^h) != h {
		goto d
	}
	k = 0
	l = Fn9012(m, 80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		b = k
		goto a
	}
	n = Fn43999(m, l, l1, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 11012320
	c = n
f:
	Fn44009(m, c, l0, l1, l2, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		b = c
		goto a
	}
	Fn44009(m, c, l0, l1, l2, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		b = c
		goto a
	}
	return c
a:
	F = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	if b == 0 {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	m.T0[H].(func(*base.Module, i))(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto h
	}
g:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
h:
	return 0
d:
	o = Fn9012(m, 80)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		b = 0
		goto a
	}
	z = Fn43999(m, o, l1, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto i
	}
	c = z
	goto f
e:
	x = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9018(m, l, 80)
	a = m.M
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	b = k
	goto a
i:
	C = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9018(m, o, 80)
	a = m.M
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	b = 0
	goto a
}
func Fn44869(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, ac, r, b, ad, f, ae, g, af, s, E, F, G, t, l, w i
	var ag, ah, x, ai, H, K, L, N, O, P, y, z, e, Q, R, aj i
	var A, S, n, ak, T, U, o, V, d, al, h, B, q, C, W, am i
	var an, X, Y, Z, aa, D, ao, k i
	var ab, ap, aq j
	_ = ae
	c = 0
	ac = m.G0
	r = ac - 32
	m.G0 = r
	b = r + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = c
	*J(p.Add(a, v(u(b))+12)) = 0
	*I(p.Add(a, v(u(b))+4)) = 1
	*I(p.Add(a, u(b))) = l0
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = *I(p.Add(a, v(u(l0))+8))
	ae = base.B2i32(f < c)
	if f < c {
		goto e
	}
	g = f
f:
	*I(p.Add(a, v(u(b))+8)) = g
	if g < 1 {
		goto d
	}
	af = *I(p.Add(a, v(u(l0))+12))
	s = l0 + 12
	if f < c {
		goto g
	}
	E = s
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, v(u(b))+12)) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	*I(p.Add(a, v(u(b))+16)) = G
	t = c
	l = G
	w = 4
i:
	if l == 0 {
		goto j
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	*I(p.Add(a, v(u(b))+20)) = ag
	ah = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(b))+16)) = ah
k:
	O = *I(p.Add(a, v(u(b))+20))
	if O == 0 {
		k = c
		goto a
	}
	P = *I(p.Add(a, v(u(b))+4))
	if P == 0 {
		k = c
		goto a
	}
	y = *I(p.Add(a, v(u(b))+8))
	z = *I(p.Add(a, u(b)))
	e = P
	Q = O
l:
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	R = 0
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	A = *I(p.Add(a, v(u(l1))+40))
	if A < R {
		goto m
	}
	S = A
n:
	if S < e {
		d = R
		goto b
	}
	n = 0
	ak = *I(p.Add(a, v(u(l1))+44))
	if A < n {
		goto o
	}
	T = l1 + 44
p:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+e<<2+-4)), 0, 4)))
	if U == 0 {
		d = n
		goto b
	}
	o = U
q:
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	if ab < ap {
		d = n
		goto b
	}
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	if ab < aq {
		goto r
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if V == 0 {
		d = n
		goto b
	}
	o = V
	goto q
a:
	m.G0 = r + 32
	return k
e:
	g = ad
	goto f
d:
	*I(p.Add(a, v(u(b))+20)) = 0
	goto k
g:
	E = af
	goto h
j:
	*I(p.Add(a, v(u(b))+4)) = t + 2
	x = t + 1
	if g <= x {
		N = 0
		goto s
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if f < c {
		goto t
	}
	H = s
u:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H+w)), 0, 4)))
	*I(p.Add(a, v(u(b))+12)) = K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	*I(p.Add(a, v(u(b))+16)) = L
	N = L
s:
	if g != x {
		t = x
		l = N
		w = w + 4
		goto i
	}
	goto d
t:
	H = ai
	goto u
c:
	k = d
	goto a
v:
	if d != 0 {
		goto c
	}
	if y < e {
		goto c
	}
	al = *I(p.Add(a, v(u(b))+16))
	h = e
	B = e << 2
	q = al
w:
	if q != 0 {
		goto x
	}
	C = h + 1
	*I(p.Add(a, v(u(b))+4)) = C
	W = 0
	if y <= h {
		aa = W
		goto y
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	an = *I(p.Add(a, v(u(z))+8))
	if an < 0 {
		goto z
	}
	X = z + 12
A:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+B)), 0, 4)))
	*I(p.Add(a, v(u(b))+12)) = Y
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	*I(p.Add(a, v(u(b))+16)) = Z
	aa = Z
y:
	if y+1 != C {
		h = C
		B = B + 4
		q = aa
		goto w
	}
	k = W
	goto a
b:
	goto v
m:
	S = aj
	goto n
o:
	T = ak
	goto p
r:
	d = 1
	goto b
x:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	*I(p.Add(a, v(u(b))+20)) = D
	ao = *I(p.Add(a, u(q)))
	*I(p.Add(a, v(u(b))+16)) = ao
	if D == 0 {
		goto c
	}
	if h != 0 {
		e = h
		Q = D
		goto l
	}
	k = d
	goto a
z:
	X = am
	goto A
}
func Fn44882(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, h, o, d, q, k, l, e, r, j, s, n, f, t, g i
	var w, x i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_popcnt(b)
	if 1 < u(h) {
		if u(c) < u(b) {
			d = c
		} else {
			o = base.I32_rem_u_s(c, b)
			d = o
		}
	} else {
		d = (b + -1) & c
	}
	if l2 != 0 {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		*I(p.Add(a, u(l1))) = s
		*I(p.Add(a, u(l2))) = l1
		n = *I(p.Add(a, u(l1)))
		if n == 0 {
		} else {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
			if 1 < u(h) {
				if u(f) < u(b) {
					g = f
				} else {
					t = base.I32_rem_u_s(f, b)
					g = t
				}
			} else {
				g = f & (b + -1)
			}
			if g == d {
			} else {
				w = *I(p.Add(a, u(l0)))
				*I(p.Add(a, base.MemoryEA(m, v(u(w+g<<2)), 0, 4))) = l1
			}
		}
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		*I(p.Add(a, u(l1))) = q
		*I(p.Add(a, v(u(l0))+12)) = l1
		k = *I(p.Add(a, u(l0)))
		*I(p.Add(a, base.MemoryEA(m, v(u(k+d<<2)), 0, 4))) = l0 + 12
		l = *I(p.Add(a, u(l1)))
		if l == 0 {
		} else {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
			if 1 < u(h) {
				if u(e) < u(b) {
					j = e
				} else {
					r = base.I32_rem_u_s(e, b)
					j = r
				}
			} else {
				j = e & (b + -1)
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(k+j<<2)), 0, 4))) = l1
		}
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = x + 1
	return
}
func Fn45080(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, h, o, d, q, k, l, e, r, j, s, n, f, t, g i
	var w, x i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_popcnt(b)
	if 1 < u(h) {
		if u(c) < u(b) {
			d = c
		} else {
			o = base.I32_rem_u_s(c, b)
			d = o
		}
	} else {
		d = (b + -1) & c
	}
	if l2 != 0 {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		*I(p.Add(a, u(l1))) = s
		*I(p.Add(a, u(l2))) = l1
		n = *I(p.Add(a, u(l1)))
		if n == 0 {
		} else {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
			if 1 < u(h) {
				if u(f) < u(b) {
					g = f
				} else {
					t = base.I32_rem_u_s(f, b)
					g = t
				}
			} else {
				g = f & (b + -1)
			}
			if g == d {
			} else {
				w = *I(p.Add(a, u(l0)))
				*I(p.Add(a, base.MemoryEA(m, v(u(w+g<<2)), 0, 4))) = l1
			}
		}
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		*I(p.Add(a, u(l1))) = q
		*I(p.Add(a, v(u(l0))+12)) = l1
		k = *I(p.Add(a, u(l0)))
		*I(p.Add(a, base.MemoryEA(m, v(u(k+d<<2)), 0, 4))) = l0 + 12
		l = *I(p.Add(a, u(l1)))
		if l == 0 {
		} else {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
			if 1 < u(h) {
				if u(e) < u(b) {
					j = e
				} else {
					r = base.I32_rem_u_s(e, b)
					j = r
				}
			} else {
				j = e & (b + -1)
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(k+j<<2)), 0, 4))) = l1
		}
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = x + 1
	return
}
func Fn45121(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, y, c, z, k, f, A, g, B, d, C, e, l, h, n i
	var D, o, E, q, F, G, r, s, t, w, x, H i
	_, _ = y, C
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	y = base.B2i32(b < 0)
	if b < 0 {
		goto b
	}
	c = b
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < b {
		goto d
	}
	k = z
e:
	if c != k {
		goto a
	}
	if c < 1 {
		goto a
	}
	f = Fn52206(m, c<<3, 16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	if f == 0 {
		goto g
	}
	g = 0
	B = *I(p.Add(a, v(u(l0))+12))
	d = *I(p.Add(a, v(u(l0))+4))
	C = base.B2i32(d < g)
	if d < g {
		goto h
	}
	e = d
i:
	if e == 0 {
		goto j
	}
	l = l0 + 8
	h = g
	n = e
k:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if d < g {
		goto l
	}
	o = l
m:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+h)), 0, 4))) = E
	q = n + -1
	if q != 0 {
		h = h + 4
		n = q
		goto k
	}
j:
	if -1 < d {
		goto n
	}
	F = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, F)
	a = m.M
n:
	*I(p.Add(a, v(u(l0))+16)) = c << 1
	*I(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, v(u(l0))+4)) = -1
	t = e
	w = f + e<<2
o:
	*I(p.Add(a, v(u(l0))+12)) = t + 1
	x = w
p:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = H
g:
	return
a:
	G = *I(p.Add(a, v(u(l0))+8))
	if b < 0 {
		goto q
	}
	r = l0 + 8
r:
	s = r + c<<2
	if b < 0 {
		t = j
		w = s
		goto o
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
	x = s
	goto p
b:
	c = j
	goto c
d:
	k = 8
	goto e
f:
	return
h:
	e = B
	goto i
l:
	o = D
	goto m
q:
	r = G
	goto r
}
func Fn45283(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, c, o, q, r, s, e, t, w, x, y, z, g, A, h, k i
	var C, d, D, E, F, G, H, l, K, L, N, f, O i
	var P j
	_ = L
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	P = m.T0[q].(func(*base.Module, i) j)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 8))) = P
	s = i(*B(p.Add(a, v(u(l0))+272)))
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = e
	*I(p.Add(a, v(u(c))+8)) = e
	t = *I(p.Add(a, v(u(l0))+84))
	w = *I(p.Add(a, v(u(l0))+184))
	x = Fn45279(m, t, c+12, c+8, l0+88, e, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		f = e
		goto b
	}
	*I(p.Add(a, v(u(c))+4)) = 0
	z = *I(p.Add(a, v(u(l0))+80))
	g = *I(p.Add(a, v(u(c))+12))
	A = *I(p.Add(a, v(u(c))+8))
	h = l0 + 96
	k = Fn43988(m, g, A, h, s&1, c+4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = k
	if k == 0 {
		goto c
	}
	f = 0
b:
	m.G0 = c + 16
	return f
a:
	return 0
d:
	Fn8590(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = *I(p.Add(a, v(u(c))+4))
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))) = b(D)
	*I(p.Add(a, v(u(d))+4)) = g
	E = *I(p.Add(a, u(d)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 15 {
		f = d
		goto b
	}
	l = Fn8999(m, d, 11011604, 11147376, -2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	L = Fn43580(m, h, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = d
	goto b
}
func Fn45499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, e, d, f, g, c, s, t, k, l, n, w, x, y, z, A i
	var C, D, E, j, F, G, H, J, K, L, h, N, O, P, Q, R i
	var S, T, U, V, W, X, Y, o, q i
	r = m.G0
	e = r - 16
	m.G0 = e
	if l1 == 0 {
		goto d
	}
	d = l2
	f = 4
	g = 0
e:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(u(g)>>3))), 0, 1))))
	if i(u(t)>>(uint(g&7)%32))&1 == 0 {
		goto f
	}
	k = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if l == k {
		goto g
	}
	n = l + k
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	y = w | x
	*B(p.Add(a, u(n))) = b(y)
b:
	o = g + 1
	if l1 != o {
		d = d + 4
		f = f + 20
		g = o
		goto e
	}
d:
	q = 0
h:
	m.G0 = e + 16
	return q
f:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if j == 0 {
		goto i
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	H = F & (G ^ -1)
	*B(p.Add(a, u(j))) = b(H)
	J = *I(p.Add(a, u(d)))
	h = J
c:
	N = *I(p.Add(a, v(u(l3))+4))
	O = Fn11009(m, N+f+-4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(l3))+4))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+f)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 24, 4)))
	U = m.T0[T].(func(*base.Module, i, i, i, i) i)(m, h, O, R, 15060140)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = *I(p.Add(a, u(d)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = X
	Fn52178(m, 1742, 0, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	q = 1
	goto h
g:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if z != 1 {
		goto j
	}
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(A)
	C = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+384)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = E
j:
	goto b
i:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if K != 1 {
		h = c
		goto c
	}
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(L)
	h = c
	goto c
a:
	return 0
}
func Fn46042(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, c, A, C, g, D, e, E, d, n, f, F, o, q, r, s i
	var h, t, j, G, H, J, K, L, w, N, O, P, Q, R, l, x i
	var T, U, V, W, y i
	_, _, _ = A, E, V
	z = m.G0
	c = z - 112
	m.G0 = c
	A = Fn46039(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 14843920, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, 0, 14843927, 1))))
	E = base.B2i32(e < g)
	if e < g {
		goto c
	}
	d = e
d:
	n = d + 1
	if u(d) < u(n) {
		goto e
	}
	f = n
f:
	if f == 0 {
		goto b
	}
	if f == 0 {
		goto b
	}
	F = *I(p.Add(a, k[29]))
	if e < g {
		goto g
	}
	o = 14843916
h:
	base.MemoryCopy(m, c, o, f)
b:
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 1))) = b(q)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if r == q {
		goto i
	}
	s = 0
	h = s
	t = r
	j = s
j:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+h)), 0, 4)))
	if H != 0 {
		l = t
		goto k
	}
	J = 0
	K = *I(p.Add(a, k[30]))
	L = i(*S(p.Add(a, k[31])))
	if L < J {
		goto l
	}
	w = 14843904
m:
	N = *I(p.Add(a, base.MemoryEA(m, 0, 18385264, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	P = m.T0[O].(func(*base.Module, i, i, i, i) i)(m, l0, w, j, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto n
	}
	R = *I(p.Add(a, u(l0)))
	l = R
k:
	x = j + 1
	if u(x) < u(l) {
		h = h + 4
		t = l
		j = x
		goto j
	}
i:
	T = Fn46040(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = T
o:
	m.G0 = c + 112
	return y
a:
	return 0
c:
	d = D
	goto d
e:
	f = d
	goto f
g:
	o = F
	goto h
n:
	V = Fn46040(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	y = 1
	goto o
l:
	w = K
	goto m
}
func Fn46390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, e, k, l, d, n, f, o, g, c, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F i
	var G, H j
	_ = n
	h = m.G0
	b = h - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 0
	e = Fn46386(m, l0, l1, b+24)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(b))+28))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	n = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	f = d
d:
	if f == 0 {
		goto b
	}
	o = *I(p.Add(a, v(u(b))+24))
	if d < 0 {
		goto e
	}
	g = b + 24
f:
	c = Fn9646(m, b+12, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn22158(m, b+40, l2, c, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < B {
		goto b
	}
	C = *I(p.Add(a, u(c)))
	D = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, C, D&2147483647)
	a = m.M
b:
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < E {
		goto h
	}
	F = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, F)
	a = m.M
h:
	m.G0 = b + 48
	return e
a:
	y = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < z {
		goto i
	}
	A = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, A)
	a = m.M
i:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	return 0
c:
	f = l
	goto d
e:
	g = o
	goto f
g:
	s = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < t {
		goto j
	}
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
}
func Fn46701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, t, w, c, x, y, d, z, k, A, l, n, C, D, e i
	var E, o, F, G, f, q, H, J, K, L, N, O, r, g, P, h i
	var Q j
	_ = z
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 84, 4)))
	c = m.T0[w].(func(*base.Module, i) i)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	z = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	k = c
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = k
	A = *I(p.Add(a, v(u(c))+4))
	if d < 0 {
		goto e
	}
	l = d
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l
	n = Fn26321(m, l0, b+4, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if n == 0 {
		e = 0
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	e = D
g:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 244, 4)))
	if E == 0 {
		h = 0
		goto b
	}
	o = 0
	Fn46694(m, b+4, o, 439776, 10, l1, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(b))+8))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if f < 0 {
		goto h
	}
	q = f
i:
	if q != 0 {
		goto j
	}
	r = f
	g = 1
k:
	if -1 < base.I32_extend8_s(r) {
		h = g
		goto b
	}
	P = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, P)
	a = m.M
	h = g
b:
	m.G0 = b + 16
	return h
a:
	return 0
c:
	k = y
	goto d
e:
	l = A
	goto f
j:
	H = Fn46748(m, e, b+4, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto l
	}
	O = i(*B(p.Add(a, v(u(b))+15)))
	r = O
	g = H
	goto k
h:
	q = G
	goto i
l:
	K = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < L {
		goto m
	}
	N = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, N)
	a = m.M
m:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto a
}
func Fn47934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, q, f, e, r, s, t, w, x, y, g, z, A, C, D, E i
	var F, h, G, d, H, k, K, l, L, N, O, P, n, c, Q, o i
	var R, T i
	var U j
	_, _, _ = C, H, O
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = q + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 4))) = f
	*I(p.Add(a, v(u(b))+340)) = f
	e = *I(p.Add(a, v(u(b))+4))
	if e == 0 {
		goto b
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1706, 1))))
	if r&1 == 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 152, 4)))
	m.T0[t].(func(*base.Module, i))(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	x = *I(p.Add(a, v(u(b))+48))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(x+y<<2)), 0, 4)))
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 4)))
	C = m.T0[A].(func(*base.Module, i, j, i) i)(m, g, U, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(b))+48))
	F = *I(p.Add(a, v(u(l0))+8))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(E+F<<2)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 35, 1))))
	H = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	k = l0 + 24
d:
	K = *I(p.Add(a, v(u(l0))+28))
	if d < 0 {
		goto e
	}
	l = d
f:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4)))
	O = m.T0[N].(func(*base.Module, i, i, i, i) i)(m, h, k, l, 15060140)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(b))+160))
	c = Fn9013(m, 3084, 9685386)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3080, 4))) = -1
	*I(p.Add(a, v(u(c))+3072)) = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 112, 4)))
	*I(p.Add(a, v(u(c))+3076)) = o
	R = *I(p.Add(a, v(u(b))+56))
	Fn16211(m, c, R, n+112, o)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		return c
	}
a:
	return 0
c:
	k = G
	goto d
e:
	l = K
	goto f
}
func Fn48415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, e, h, k, l, f, c, n, o, q, r, s, t, w, x i
	var y, d, z, A, B, C, D, E, F i
	var G, H j
	g = m.G0
	b = g - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	e = Fn48410(m, l0, l1, l2, b+16, l4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(b))+16))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if l < 0 {
		goto c
	}
	f = b + 16
d:
	c = Fn11138(m, b+4, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn46546(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = o
	if d == 0 {
		goto f
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 64, 4)))
	m.T0[A].(func(*base.Module, i))(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
f:
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < C {
		goto b
	}
	D = *I(p.Add(a, u(c)))
	Fn9058(m, D)
	a = m.M
b:
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < E {
		goto h
	}
	F = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, F)
	a = m.M
h:
	m.G0 = b + 32
	return e
a:
	w = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < x {
		goto i
	}
	y = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, y)
	a = m.M
i:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
g:
	return 0
c:
	f = k
	goto d
e:
	r = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < s {
		goto j
	}
	t = *I(p.Add(a, u(c)))
	Fn9058(m, t)
	a = m.M
j:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
}
func Fn49259(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, q, r, s, t, w, c, g, x, y, z, A, C, D, E, F i
	var e, n, G, H, J, K, L, N, d, h, O, P, Q, R, S, T i
	var V, W, f, o, X, Y, Z, aa, ab, ac, k i
	var ad, ae j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 60, 4)))
	ad = m.T0[r].(func(*base.Module, i) j)(m, l)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if g == 0 {
		goto e
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	z = x & (y ^ -1)
	*B(p.Add(a, u(g))) = b(z)
	A = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 48, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	e = D
b:
	n = 1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	J = m.T0[H].(func(*base.Module, i, j, i) i)(m, e, ad, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		k = n
		goto c
	}
	ae = j(*U(p.Add(a, v(u(l0))+20)))
	L = *I(p.Add(a, u(l1)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 48, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if h == 0 {
		goto f
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	Q = O & (P ^ -1)
	*B(p.Add(a, u(h))) = b(Q)
	R = *I(p.Add(a, u(l1)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 48, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	f = T
d:
	o = 1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 32, 4)))
	Z = m.T0[Y].(func(*base.Module, i, j, i) i)(m, f, ae, o)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		k = o
		goto c
	}
	ab = Fn47988(m, l1, 2, l0+8, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = ab
c:
	return k
a:
	return 0
e:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if E != 1 {
		e = c
		goto b
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(F)
	e = c
	goto b
f:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if V != 1 {
		f = d
		goto d
	}
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))) = b(W)
	f = d
	goto d
}
func Fn49836(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, n, o, q, r, s, t, f, b, w, x, y, z, g, d i
	var A, B, h, c, C, D, E, F, j, e, G, H, J, K, L, N i
	_ = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 11073180
	*I(p.Add(a, u(l0))) = 11072892
	k = Fn49837(m, l0+172)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 167, 1))))
	if -1 < n {
	} else {
		o = *I(p.Add(a, v(u(l0))+156))
		Fn9058(m, o)
		a = m.M
	}
	q = i(*S(p.Add(a, v(u(l0))+155)))
	if -1 < q {
	} else {
		r = *I(p.Add(a, v(u(l0))+144))
		Fn9058(m, r)
		a = m.M
	}
	s = i(*S(p.Add(a, v(u(l0))+143)))
	if -1 < s {
	} else {
		t = *I(p.Add(a, v(u(l0))+132))
		Fn9058(m, t)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+88)) = 11021644
	f = l0 + 104
	b = *I(p.Add(a, v(u(l0))+108))
	if b == 0 {
	} else {
		w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46572(m, f, w)
		a = m.M
		x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46572(m, f, x)
		a = m.M
		y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		if -1 < y {
		} else {
			z = *I(p.Add(a, v(u(b))+16))
			Fn9058(m, z)
			a = m.M
		}
		Fn9018(m, b, 28)
		a = m.M
	}
	g = l0 + 92
	d = *I(p.Add(a, v(u(l0))+96))
	if d == 0 {
	} else {
		A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		Fn46564(m, g, A)
		a = m.M
		B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		Fn46564(m, g, B)
		a = m.M
		Fn46582(m, d+16)
		a = m.M
		Fn9018(m, d, 40)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+56)) = 11021644
	h = l0 + 72
	c = *I(p.Add(a, v(u(l0))+76))
	if c == 0 {
	} else {
		C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn46572(m, h, C)
		a = m.M
		D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn46572(m, h, D)
		a = m.M
		E = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
		if -1 < E {
		} else {
			F = *I(p.Add(a, v(u(c))+16))
			Fn9058(m, F)
			a = m.M
		}
		Fn9018(m, c, 28)
		a = m.M
	}
	j = l0 + 60
	e = *I(p.Add(a, v(u(l0))+64))
	if e == 0 {
	} else {
		G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		Fn46564(m, j, G)
		a = m.M
		H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
		Fn46564(m, j, H)
		a = m.M
		Fn46582(m, e+16)
		a = m.M
		Fn9018(m, e, 40)
		a = m.M
	}
	J = i(*S(p.Add(a, v(u(l0))+55)))
	if -1 < J {
	} else {
		K = *I(p.Add(a, v(u(l0))+44))
		Fn9058(m, K)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+32)) = 11073580
	*I(p.Add(a, u(l0))) = 11073452
	L = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < L {
	} else {
		N = *I(p.Add(a, v(u(l0))+16))
		Fn9058(m, N)
		a = m.M
	}
	return l0
}
func Fn50091(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, q, r, s, t, w, c, g, x, y, z, A, C, D, E, F i
	var e, n, G, H, J, K, L, N, d, h, O, P, Q, R, S, T i
	var V, W, f, o, X, Y, Z, aa, ab, ac, k i
	var ad, ae j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 60, 4)))
	ad = m.T0[r].(func(*base.Module, i) j)(m, l)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if g == 0 {
		goto e
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	z = x & (y ^ -1)
	*B(p.Add(a, u(g))) = b(z)
	A = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 48, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	e = D
b:
	n = 1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	J = m.T0[H].(func(*base.Module, i, j, i) i)(m, e, ad, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		k = n
		goto c
	}
	ae = j(*U(p.Add(a, v(u(l0))+20)))
	L = *I(p.Add(a, u(l1)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 48, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if h == 0 {
		goto f
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	Q = O & (P ^ -1)
	*B(p.Add(a, u(h))) = b(Q)
	R = *I(p.Add(a, u(l1)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 48, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	f = T
d:
	o = 1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 32, 4)))
	Z = m.T0[Y].(func(*base.Module, i, j, i) i)(m, f, ae, o)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		k = o
		goto c
	}
	ab = Fn47988(m, l1, 2, l0+8, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = ab
c:
	return k
a:
	return 0
e:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if E != 1 {
		e = c
		goto b
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(F)
	e = c
	goto b
f:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if V != 1 {
		f = d
		goto d
	}
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))) = b(W)
	f = d
	goto d
}
func Fn50115(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, n, o, q, r, f, b, s, t, w, x, g, d, y, z i
	var h, c, A, B, C, D, j, e, E, F, G, H, J, K, L, N i
	var O, P i
	_, _, _ = k, n, q
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 11076328
	*I(p.Add(a, u(l0))) = 11076040
	k = Fn50109(m, l0+220)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn50110(m, l0+196)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn50111(m, l0+172)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4))) = 11021644
	f = l0 + 148
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if b == 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn46572(m, f, s)
	a = m.M
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn46572(m, f, t)
	a = m.M
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < w {
		goto c
	}
	x = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, x)
	a = m.M
c:
	Fn9018(m, b, 28)
	a = m.M
b:
	g = l0 + 136
	d = *I(p.Add(a, v(u(l0))+140))
	if d == 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn46564(m, g, y)
	a = m.M
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn46564(m, g, z)
	a = m.M
	Fn46582(m, d+16)
	a = m.M
	Fn9018(m, d, 40)
	a = m.M
d:
	*I(p.Add(a, v(u(l0))+100)) = 11021644
	h = l0 + 116
	c = *I(p.Add(a, v(u(l0))+120))
	if c == 0 {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn46572(m, h, A)
	a = m.M
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn46572(m, h, B)
	a = m.M
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < C {
		goto f
	}
	D = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, D)
	a = m.M
f:
	Fn9018(m, c, 28)
	a = m.M
e:
	j = l0 + 104
	e = *I(p.Add(a, v(u(l0))+108))
	if e == 0 {
		goto g
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn46564(m, j, E)
	a = m.M
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn46564(m, j, F)
	a = m.M
	Fn46582(m, e+16)
	a = m.M
	Fn9018(m, e, 40)
	a = m.M
g:
	G = i(*S(p.Add(a, v(u(l0))+99)))
	if -1 < G {
		goto h
	}
	H = *I(p.Add(a, v(u(l0))+88))
	Fn9058(m, H)
	a = m.M
h:
	J = i(*S(p.Add(a, v(u(l0))+87)))
	if -1 < J {
		goto i
	}
	K = *I(p.Add(a, v(u(l0))+76))
	Fn9058(m, K)
	a = m.M
i:
	L = i(*S(p.Add(a, v(u(l0))+75)))
	if -1 < L {
		goto j
	}
	N = *I(p.Add(a, v(u(l0))+64))
	Fn9058(m, N)
	a = m.M
j:
	*I(p.Add(a, v(u(l0))+32)) = 11076716
	*I(p.Add(a, u(l0))) = 11076588
	O = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < O {
		goto k
	}
	P = *I(p.Add(a, v(u(l0))+16))
	Fn9058(m, P)
	a = m.M
k:
	return l0
a:
	return 0
}
func Fn50636(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, h, k, d, l, n, o, q, r, s, t, w, x, y i
	var z, A, C i
	var e, D j
	f = m.G0
	c = Fn52206(m, 112, 16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = e
	*J(p.Add(a, v(u(c))+8)) = -1
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(k)
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))) = b(d)
	*B(p.Add(a, v(u(c))+76)) = b(d)
	*B(p.Add(a, v(u(c))+72)) = b(d)
	*B(p.Add(a, v(u(c))+68)) = b(d)
	*I(p.Add(a, v(u(c))+32)) = 11083824
	*I(p.Add(a, u(c))) = 11083540
	*J(p.Add(a, v(u(c))+40)) = e
	*J(p.Add(a, v(u(c))+80)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 1))) = b(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 1))) = b(d)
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
func Fn51550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, B, C, D, E, F, G, K, L, N, O, P, l, Q, n, b i
	var R, o, S, T, U, V, q, W, c, X, r, Y, s, Z, aa, e i
	var t, d, ab, w, ac, f, g, ad, ae, x, af, ag, ah, ai, aj i
	var y, z, k j
	_, _, _, _, _, _ = A, C, E, G, L, O
	A = Fn48773(m, l0+16, l2, 406314)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn48773(m, l0+36, l2, 81146)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn48776(m, l0+48, l2, 125390)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn48776(m, l0+80, l2, 537621)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn48773(m, l0+112, l2, 396023)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn48773(m, l0+124, l2, 373102)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = 151805
	Q = m.G0
	n = 32
	b = Q - n
	m.G0 = b
	R = Fn9478(m, l)
	a = m.M
	o = b + 24
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = y
	*I(p.Add(a, u(o))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = y
	S = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 30, 2))) = h(S)
	*J(p.Add(a, v(u(b))+8)) = base.I64_extend_i32_u(R)
	Fn17639(m, b+4, l2, b+8)
	a = m.M
	T = *I(p.Add(a, v(u(b))+4))
	m.G0 = b + n
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	V = *I(p.Add(a, u(l2)))
	if T == U+V*48 {
		goto b
	}
	q = 151805
	W = m.G0
	c = W - 32
	m.G0 = c
	X = Fn9478(m, q)
	a = m.M
	r = c + 16
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = z
	*I(p.Add(a, u(r))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = z
	Y = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 2))) = h(Y)
	*J(p.Add(a, u(c))) = base.I64_extend_i32_u(X)
	Fn17639(m, c+28, l2, c)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	Z = *I(p.Add(a, v(u(l2))+16))
	aa = *I(p.Add(a, u(l2)))
	if s == Z+aa*48 {
		goto c
	}
	d = s + 24
d:
	m.G0 = c + 32
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 22, 2))))
	if ab != 4 {
		goto b
	}
	w = *I(p.Add(a, u(d)))
	if w == 0 {
		goto b
	}
	ac = *I(p.Add(a, v(u(d))+16))
	f = ac
	g = w*24 + -24
e:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 144, 4)))
	x = m.T0[ae].(func(*base.Module, i) i)(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 48, 4)))
	ai = m.T0[ah].(func(*base.Module, i, i, i) i)(m, x, l1, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto b
	}
	if g != 0 {
		f = f + 24
		g = g + -24
		goto e
	}
b:
	return 0
a:
	return 0
c:
	e = m.G1
	t = e + 400
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(e+416)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(e+408)), 0, 8))) = k
	d = t
	goto d
}
func Fn51821(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, k, l, c, n, o, d, q, r, s, t, e, w, x, f i
	var y, z, g, A, B, C i
	var D, E, F, G j
	h = m.G0
	b = h - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	D = Fn47993(m, l1, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = Fn51879(m, l0, k, D)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	Fn47992(m, b+4, l1, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = l0 + 8
	q = i(*S(p.Add(a, v(u(l0))+19)))
	if -1 < q {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9058(m, r)
	a = m.M
c:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = E
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = s
	Fn47992(m, b+4, l1, 2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = l0 + 20
	w = i(*S(p.Add(a, v(u(l0))+31)))
	if -1 < w {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn9058(m, x)
	a = m.M
d:
	F = *J(p.Add(a, v(u(b))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = F
	f = b + 12
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 4))) = y
	Fn47992(m, b+4, l1, 3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = l0 + 32
	A = i(*S(p.Add(a, v(u(l0))+43)))
	if -1 < A {
		goto e
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, B)
	a = m.M
e:
	G = *J(p.Add(a, v(u(b))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = G
	C = *I(p.Add(a, u(f)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 4))) = C
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn51851(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, k, l, c, n, o, d, q, r, s, t, e, w, x, f i
	var y, z, g, A, B, C i
	var D, E, F, G j
	h = m.G0
	b = h - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	D = Fn47993(m, l1, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = Fn51879(m, l0, k, D)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	Fn47992(m, b+4, l1, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = l0 + 8
	q = i(*S(p.Add(a, v(u(l0))+19)))
	if -1 < q {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9058(m, r)
	a = m.M
c:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = E
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = s
	Fn47992(m, b+4, l1, 2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = l0 + 20
	w = i(*S(p.Add(a, v(u(l0))+31)))
	if -1 < w {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn9058(m, x)
	a = m.M
d:
	F = *J(p.Add(a, v(u(b))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = F
	f = b + 12
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 4))) = y
	Fn47992(m, b+4, l1, 3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = l0 + 32
	A = i(*S(p.Add(a, v(u(l0))+43)))
	if -1 < A {
		goto e
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, B)
	a = m.M
e:
	G = *J(p.Add(a, v(u(b))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = G
	C = *I(p.Add(a, u(f)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 4))) = C
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn51968(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, e, n, o, b, q, f, r, s, t, w, g, x, y, k i
	var z, A, d j
	_ = x
	l = m.G0
	c = l - 16
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e != 0 {
		g = e
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	b = Fn13828(m, 52, o, 9685386)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if b != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
	k = 1
d:
	m.G0 = c + 16
	return k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	if l1 == 0 {
		goto e
	}
	x = Fn12335(m, g+20, c+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
e:
	k = 0
	goto d
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9941168
	f = *I(p.Add(a, u(l0)))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = z
	A = *J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8)))
	*I(p.Add(a, u(b))) = 10228244
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = A
	r = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+380)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 8))) = d
	w = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 2))) = h(w)
	*I(p.Add(a, u(b))) = 10228216
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = t
	*I(p.Add(a, v(u(l0))+8)) = b
	g = b
	goto a
b:
	return 0
}
func Fn51993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, c, o, d, q, r, b, s, t, e, w, g, x, h, f, y i
	var z, A, B, C, D, E, k, l, F, G, H, K, L i
	var N, O, P j
	_ = w
	n = m.G0
	c = n - 32
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = Fn11138(m, c+20, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	b = Fn11138(m, c+8, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	w = base.B2i32(e < 0)
	if e < 0 {
		goto c
	}
	g = b
d:
	x = *I(p.Add(a, v(u(b))+4))
	if e < 0 {
		goto e
	}
	h = e
f:
	f = Fn12956(m, d, g, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto g
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(f))) = 0
	k = 8
	l = f + k
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(l))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 4))) = F
	G = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < G {
		goto h
	}
	H = *I(p.Add(a, u(b)))
	Fn9058(m, H)
	a = m.M
h:
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < K {
		goto i
	}
	L = *I(p.Add(a, u(d)))
	Fn9058(m, L)
	a = m.M
i:
	m.G0 = c + 32
	return
a:
	return
b:
	C = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < D {
		goto j
	}
	E = *I(p.Add(a, u(d)))
	Fn9058(m, E)
	a = m.M
j:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto a
g:
	z = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < A {
		goto k
	}
	B = *I(p.Add(a, u(b)))
	Fn9058(m, B)
	a = m.M
k:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto b
c:
	g = t
	goto d
e:
	h = x
	goto f
}
func Fn52154(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, j, x, c, k, y, d, l, z, A, n, B, C, D, o i
	var q, g, e, r, s, h, f, E, t i
	w = m.G0
	b = w - 16
	m.G0 = b
	j = l1 + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = j
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if x == 0 {
		goto b
	}
	c = j
	k = 0
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = (y+7)&-8 + k
	l = c + 8
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	if z != 0 {
		c = l
		k = d
		goto c
	}
	*I(p.Add(a, v(u(b))+12)) = l
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, v(u(l0))+4))
	if u(A-n) < u(d) {
		goto d
	}
	o = l0 + 4
	q = d
	g = n
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = g + q
	e = g
f:
	if e == 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = l1 + 4
	r = *I(p.Add(a, u(l1)))
	if r == 0 {
		goto a
	}
	s = r
	h = e
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = h
	f = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(b))+12)) = f + 4
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, v(u(b))+12)) = f + 8
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if t != 0 {
		s = t
		h = h + (E+7)&-8
		goto g
	}
a:
	m.G0 = b + 16
	return e
b:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = l0 + 4
	q = 0
	g = D
	goto e
d:
	B = Fn52150(m, l0, d)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		e = B
		goto f
	}
	return 0
}
func Fn52170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, b, x, y, z, l, A, c, n, o, q, f, d, B, g, C i
	var D, E, h, F, r, s, t, e i
	var G j
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if x != 0 {
		goto c
	}
	y = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 14722416, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = z
	G = *J(p.Add(a, k[32]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = G
	l = Fn65748(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = l
	if l == 0 {
		e = y
		goto b
	}
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 4278255359 < u(c) {
		goto d
	}
	n = 131072
	if u(c) < u(n) {
		goto e
	}
	o = 0
f:
	q = i(u(c)>>8) + c + o
	if q != 0 {
		f = q
		goto g
	}
d:
	f = -72
g:
	d = Fn52206(m, f, 16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
	e = 0
b:
	m.G0 = b + 16
	return e
a:
	return 0
e:
	o = i(u(n-c) >> 11)
	goto f
h:
	g = 0
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, u(l2)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = Fn65775(m, C, d, f, l1, D, g, g, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if 4294967177 <= u(h) {
		t = g
		goto i
	}
	r = *I(p.Add(a, u(l2)))
	if u(h) <= u(r) {
		goto j
	}
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = s
	t = s
i:
	Fn9058(m, d)
	a = m.M
	e = t
	goto b
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = r
	*I(p.Add(a, u(l2))) = h
	e = d
	goto b
}
func Fn52196(m *base.Module) int32 {
	a := m.M
	var V, W, X, Y, g, Z, aa, ab, h, G, H, ac, q, r, ad, s i
	var K, L, t, w, ae, af, j, ag, ah, ai, l, N, O, aj, x, y i
	var ak, z, P, Q, A, C, al, am, an, c, ao, ap, aq, ar, as, at i
	var au, av, aw, ax, ay, e, az, R, aA, d, f, S, aB, D, aC, aD i
	var n, E, T, U, aE, o, aF, aG, aH, F i
	_, _, _, _, _, _, _, _, _, _ = X, ae, al, ap, aq, ar, as, at, au, av
	V = 0
	W = i(*B(p.Add(a, base.MemoryEA(m, 0, 18399592, 1))))
	if W != 0 {
		F = V
		goto b
	}
	X = 0
	*I(p.Add(a, k[33])) = 416
	Y = 1
	*B(p.Add(a, k[34])) = b(Y)
	*I(p.Add(a, k[35])) = 488
	g = Fn9252(m, 883743)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	aa = 0
	ab = m.G0
	h = ab - 16
	m.G0 = h
	G = 10
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if H == aa {
		t = g
		w = G
		goto c
	}
	ac = *I(p.Add(a, base.MemoryEA(m, 36, 15078284, 4)))
	q = g
	r = H
f:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac+1+r&255)), 0, 1))))
	if ad&8 == 0 {
		goto g
	}
	s = q + 1
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if K != 0 {
		q = s
		r = K
		goto f
	}
	t = s
	w = G
c:
	ae = Fn52295(m, t, w, 0, 2147483647, h+12)
	a = m.M
	af = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	m.G0 = h + 16
	*I(p.Add(a, k[33])) = af | 384
e:
	j = Fn9252(m, 823373)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if j == 0 {
		goto h
	}
	ah = 0
	ai = m.G0
	l = ai - 16
	m.G0 = l
	N = 10
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if O == ah {
		A = j
		C = N
		goto d
	}
	aj = *I(p.Add(a, base.MemoryEA(m, 36, 15078284, 4)))
	x = j
	y = O
i:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj+1+y&255)), 0, 1))))
	if ak&8 == 0 {
		goto j
	}
	z = x + 1
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if P != 0 {
		x = z
		y = P
		goto i
	}
	A = z
	C = N
d:
	al = Fn52295(m, A, C, 0, 2147483647, l+12)
	a = m.M
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	m.G0 = l + 16
	*I(p.Add(a, k[35])) = am | 448
h:
	an = i(*B(p.Add(a, base.MemoryEA(m, 0, 18400900, 1))))
	if an != 0 {
		goto k
	}
	c = 0
	ao = 1
	*B(p.Add(a, k[36])) = b(ao)
	*I(p.Add(a, k[37])) = c
	ap = Fn9545(m, 18400788, c)
	a = m.M
	*I(p.Add(a, k[38])) = c
	aq = Fn9545(m, 18400816, c)
	a = m.M
	*I(p.Add(a, k[39])) = c
	ar = Fn9545(m, 18400844, c)
	a = m.M
	*I(p.Add(a, k[40])) = c
	as = Fn9545(m, 18400732, c)
	a = m.M
	*I(p.Add(a, k[41])) = c
	at = Fn9545(m, 18400704, c)
	a = m.M
	*I(p.Add(a, k[42])) = c
	au = Fn9545(m, 18400760, c)
	a = m.M
	*I(p.Add(a, k[43])) = c
	av = Fn9545(m, 18400872, c)
	a = m.M
k:
	aw = 0
	ax = i(*B(p.Add(a, k[36])))
	if ax&1 == aw {
		F = 1
		goto b
	}
	ay = 0
	e = Fn9252(m, 927172)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*I(p.Add(a, k[44])) = e
	if e == 0 {
		goto l
	}
	R = 18400160
	aA = m.G0
	d = aA - 528
	m.G0 = d
	if e != R {
		D = e
		goto m
	}
	f = 0
n:
	if f == 512 {
		goto o
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+f)), 0, 1))) = b(S)
	if S != 0 {
		f = f + 1
		goto n
	}
o:
	aB = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 511, 1))) = b(aB)
	D = d
m:
	aC = Fn52067(m, R, D, d+524)
	a = m.M
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 524, 4)))
	n = aD
	E = D + aC
p:
	if n == 511 {
		goto q
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[45]))), 0, 1))) = b(T)
	U = 1
	if T != 0 {
		n = n + U
		E = E + U
		goto p
	}
q:
	aE = 0
	*B(p.Add(a, base.MemoryEA(m, 18400160, 511, 1))) = b(aE)
	m.G0 = d + 528
	*I(p.Add(a, k[44])) = 18400160
l:
	o = Fn9012(m, 16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = aG
	*J(p.Add(a, u(o))) = 0
	*I(p.Add(a, k[46])) = o
	aH = *I(p.Add(a, k[47]))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = aH
	F = ay
b:
	return F
a:
	return 0
g:
	if r&255 == 48 {
		goto r
	}
	L = 10
s:
	t = q
	w = L
	goto c
r:
	L = 8
	goto s
j:
	if y&255 == 48 {
		goto t
	}
	Q = 10
u:
	A = x
	C = Q
	goto d
t:
	Q = 8
	goto u
}
func Fn52553(m *base.Module, l0 int32) int32 {
	a := m.M
	var P, b, l, x, y, g, z, Q, A, e, B, R, T, n, c, U i
	var C, V, D, o, E, F, h, G, W, H, f, J, X, Y, d, Z i
	var K, q, r, aa, s, L, t, ab, ac, ad, ae, af, N, O, ag, ah i
	var ai, aj, ak, al, w i
	var am j
	_, _ = Z, ai
	P = m.G0
	b = P - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l0
	l = 18402920
	x = *I(p.Add(a, base.MemoryEA(m, 18402916, 4, 4)))
	if x == 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
	g = x
	z = l
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	A = Fn9471(m, Q, y)
	a = m.M
	if A < 0 {
		goto f
	}
	e = g
g:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(A)>>29)&4)), 0, 4)))
	if B != 0 {
		g = B
		z = e
		goto e
	}
	if e == l {
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	T = Fn9471(m, y, R)
	a = m.M
	if -1 < T {
		n = e
		goto h
	}
b:
	n = l
h:
	if n != 18402920 {
		goto i
	}
	w = 1
c:
	m.G0 = b + 32
	return w
j:
	w = 0
	goto c
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto j
m:
	ah = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	if ah == 0 {
		goto n
	}
	m.ExcPending = 1
	goto a
f:
	e = z
	goto g
i:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	*I(p.Add(a, v(u(b))+16)) = c
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	C = c + 40
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	if V < 0 {
		goto o
	}
	D = C
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = D
	o = 18402920
	E = *I(p.Add(a, k[48]))
	if E == 0 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	h = E
	G = o
q:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	H = Fn9471(m, W, F)
	a = m.M
	if H < 0 {
		goto r
	}
	f = h
s:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(H)>>29)&4)), 0, 4)))
	if J != 0 {
		h = J
		G = f
		goto q
	}
	if f == o {
		goto d
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	Y = Fn9471(m, F, X)
	a = m.M
	if -1 < Y {
		d = f
		goto t
	}
d:
	d = o
t:
	Z = 18402916
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if K != 0 {
		goto u
	}
	q = d
v:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if q != aa {
		q = r
		goto v
	}
	t = r
w:
	ab = *I(p.Add(a, k[49]))
	if ab != d {
		goto x
	}
	*I(p.Add(a, k[49])) = t
x:
	ac = *I(p.Add(a, base.MemoryEA(m, 18402916, 8, 4)))
	*I(p.Add(a, k[50])) = ac + -1
	ad = *I(p.Add(a, k[48]))
	Fn15374(m, ad, d)
	a = m.M
	Fn9018(m, d, 24)
	a = m.M
	ae = *I(p.Add(a, v(u(c))+40))
	af = i(*S(p.Add(a, v(u(c))+51)))
	if af < 0 {
		goto y
	}
	N = C
z:
	*I(p.Add(a, v(u(b))+12)) = N
	O = b + 12
	Fn52547(m, b+24, 18402916, t, O, O, b+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto m
	}
	goto l
o:
	D = U
	goto p
r:
	f = G
	goto s
u:
	s = K
A:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if L != 0 {
		s = L
		goto A
	}
	t = s
	goto w
y:
	N = ae
	goto z
n:
	m.G0 = b
	ai = Fn9042(m, i(am))
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	w = 1
	goto c
k:
	return 0
}
func Fn52765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, c, k, D, d, E, l, F, G, H, K, n, e, o, L, N i
	var O, P, q, Q, R, S, T, U, r, s, t, w, x, f, V, y i
	var z, g, A, W, X, h i
	var Y j
	C = m.G0
	c = C - 32
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if k != 0 {
		l = k
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = D
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = Y
	d = Fn65748(m, c+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = d
	if d == 0 {
		goto b
	}
	l = d
e:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if F != 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	H = *I(p.Add(a, v(u(l0))+32))
	if G == H {
		e = l
		goto f
	}
	Fn52763(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+12))
	if n == 0 {
		goto b
	}
	e = n
f:
	o = *I(p.Add(a, v(u(l0))+8))
	if o == -1 {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 2432, 4)))
	if L != 0 {
		goto c
	}
	*J(p.Add(a, v(u(e))+608)) = base.I64_extend_i32_u(o) + 1
c:
	N = 1
	*B(p.Add(a, v(u(l0))+28)) = b(N)
	O = *I(p.Add(a, v(u(l0))+24))
	P = *I(p.Add(a, v(u(l0))+20))
	if u(P) <= u(O) {
		goto g
	}
h:
	q = Fn52766(m, l1, c+20)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if q != 0 {
		h = q
		goto d
	}
	R = *I(p.Add(a, v(u(l0))+12))
	S = Fn65778(m, R, c+20, l0+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if 4294967177 <= u(S) {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if r != -1 {
		A = r
		goto i
	}
	s = 0
	t = *I(p.Add(a, v(u(l1))+8))
	w = *I(p.Add(a, v(u(l1))+12))
	if t == w {
		g = s
		goto j
	}
	x = s
	f = t
k:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4)))
	y = V + x
	z = f + 12
	if z != w {
		x = y
		f = z
		goto k
	}
	g = y
j:
	*I(p.Add(a, v(u(l1))+16)) = g
	A = g
i:
	Fn24207(m, A+U, l1+4, l1+20)
	a = m.M
	W = *I(p.Add(a, v(u(l0))+24))
	X = *I(p.Add(a, v(u(l0))+20))
	if u(W) < u(X) {
		goto h
	}
g:
	h = 0
d:
	m.G0 = c + 32
	return h
b:
	h = 2
	goto d
a:
	return 0
}
func Fn52777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, c, h, k, e, l, n, f, o, d, q, r, s, t i
	var w j
	g = m.G0
	c = g - 32
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if h != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = k
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = w
	e = Fn65974(m, c+8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l1))+4)) = e
	if e != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 1
a:
	m.G0 = c + 32
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 0
	*I(p.Add(a, v(u(c))+24)) = l3
	*I(p.Add(a, v(u(c))+20)) = l2
e:
	n = *I(p.Add(a, v(u(l1))+4))
	f = Fn65985(m, n, c+20, l1+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if u(f) < 4294967177 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 4
	goto a
c:
	return
g:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 1))))
	*B(p.Add(a, v(u(l1))+20)) = b(base.B2i32(f == 0))
	if d != 0 {
		goto d
	}
	if t&1 == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 5
	goto a
f:
	d = *I(p.Add(a, v(u(c))+28))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	r = *I(p.Add(a, v(u(l1))+12))
	if u(r) <= u(q) {
		goto h
	}
	s = *I(p.Add(a, v(u(c))+24))
	if u(d) < u(s) {
		goto e
	}
h:
	goto g
d:
	if !(u(l3) <= u(d)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = d
		*I(p.Add(a, u(l0))) = 3
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l3
	*I(p.Add(a, u(l0))) = 0
	goto a
}
func Fn52814(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, f, c, g, h, q, A, C, D, r, E, s, l, F, G, e i
	var H, K, n, t, w, L, x, N, O, P, Q, R, S, d, T, V i
	var W, X, Y, Z, aa, ab, b, ac, ad, ae, af, ag i
	var ah, ai, o, y, aj j
	z = m.G0
	f = z - 16
	m.G0 = f
	c = 10
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	h = 1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 49, 1))))
	if A&128 != 0 {
		e = h
		goto b
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 412, 1))))
	if C != 0 {
		e = h
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 264, 4)))
	if r != 0 {
		l = r
		goto f
	}
	E = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	if s == 0 {
		goto g
	}
	l = s
f:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 5848, 4)))
	if F != 0 {
		e = h
		goto b
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 6048, 1))))
	if G != 0 {
		e = h
		goto b
	}
g:
	e = 0
b:
	if e != 0 {
		b = c
		goto a
	}
	H = 0
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18426996, 4)))
	if K == H {
		b = c
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 240, 4)))
	if t == 0 {
		goto h
	}
	*I(p.Add(a, v(u(n))+240)) = t + -1
	b = c
a:
	ac = *I(p.Add(a, v(u(l0))+504))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 264, 4)))
	af = Fn52799(m, b, 0, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	m.G0 = f + 16
	return af
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 264, 4)))
	if w == 0 {
		goto d
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 6321, 1))))
	if L == 0 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18459620, 4)))
	ah = Fn7923(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	O = 0
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O, i(18426988), 4)))))
	Q = *I(p.Add(a, k[51]))
	if P < Q {
		b = c
		goto a
	}
i:
	ai = Fn7923(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if x == 0 {
		b = c
		goto a
	}
	if base.I64_extend_i32_u(x)*1000000 < ai-ah {
		b = c
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = 2000000
	S = m.G0
	d = S - 16
	m.G0 = d
	o = *J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8)))
	if o < 1 {
		goto e
	}
	y = base.I64_div_u_s(o, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = y
	aj = y*3294967296 + o
	*U(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = u(aj)
	T = m.G1
j:
	V = Fn9094(m, d, d)
	a = m.M
	if V != -1 {
		goto e
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(T+28)), 0, 4)))
	if W == 27 {
		goto j
	}
e:
	m.G0 = d + 16
	X = 0
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, X, i(18426988), 4)))))
	Z = *I(p.Add(a, k[51]))
	if Z <= Y {
		goto i
	}
	b = c
	goto a
d:
	aa = Fn58481(m, g)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		b = aa
		goto a
	}
c:
	return 0
}
func Fn53161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, g, w, h, E, x, e, y, Z, z, F, k, l, G, H j
	var n, f, A, b, c, B, K, o, q, C, D, L, N, O, P, aa j
	var ab j
	var Q, R d
	var S, r, T, ac, W, X, ad, ae, af, ag, Y i
	_, _ = ad, ae
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	base.MemoryFill(m, l0+16, i(0), i(40))
	s = base.I64_extend_i32_u(l1) + 100
	t = 1
d:
	g = t << 1
	if v(g) < v(s) {
		t = g
		goto d
	}
	Q = base.F64_convert_i64_u(s)
	if base.F64_gt(base.F64_mul(base.F64_convert_i64_u(t), d(1.05)), Q) != 0 {
		goto e
	}
	w = s
f:
	R = base.F64_convert_i64_u(w)
	if base.F64_lt(base.F64_mul(base.F64_convert_i64_u(g), d(0.95)), R) != 0 {
		goto g
	}
	h = w
h:
	if v(g+-20) < v(h) {
		goto i
	}
	E = h
j:
	x = base.I64_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i64_u(E), d(1.0132677)))
	if v(x) < 4 {
		k = x
		goto a
	}
	e = x
k:
	y = 2
l:
	Z = base.I64_rem_u_s(e, y)
	if Z == 0 {
		goto m
	}
	z = y + 1
	if v(e) < v(z*z) {
		k = e
		goto a
	}
	y = z
	goto l
n:
	S = base.I32_wrap_i64(k)
	r = S << 2
	T = Fn9055(m, r+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = r
	W = T + 16
	if r == 0 {
		goto b
	}
	X = (r+-1)&-4 + 4
	if X == 0 {
		goto b
	}
	base.MemoryFill(m, W, i(0), X)
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = W
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), u(S))
	l = k & 4294967295
	if l == 1 {
		O = -1
		goto p
	}
	G = 1
	H = 0
	n = H
	f = 63
	A = G
	b = G
	c = H
q:
	B = l << (uint(f) % 64)
	K = 0
	if f == K {
		goto r
	}
	o = j(v(l) >> (uint(A) % 64))
s:
	if v(o) < v(b) {
		goto t
	}
	if b != o {
		q = n
		C = b
		D = c
		goto c
	}
	if v(c) < v(B) {
		q = n
		C = b
		D = c
		goto c
	}
t:
	q = n + j(1)<<(uint(f)%64)
	C = b - o - base.I64_extend_i32_u(base.B2i32(v(c) < v(B)))
	D = c - B
c:
	L = -1
	N = f + L
	if N != L {
		n = q
		f = N
		A = A + 1
		b = C
		c = D
		goto q
	}
	O = q
p:
	ad = 32
	P = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(32), 8)))))
	aa = P + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(32), 8))), v(aa))
	ae = base.AtomicFence(m)
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(16), 8))), v(l))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(24), 8))), v(O))
	ab = P + 2
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(32), 8))), v(ab))
	af = *I(p.Add(a, v(u(l0))+40))
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4)))))
	Y = ag << 2
	if Y == 0 {
		goto u
	}
	base.MemoryFill(m, af, i(0), Y)
u:
	return l0
a:
	goto n
e:
	w = base.I64_trunc_sat_f64_u(base.F64_mul(Q, d(1.0412321)))
	goto f
g:
	h = base.I64_trunc_sat_f64_u(base.F64_mul(R, d(1.1131347)))
	goto h
i:
	E = h + 30
	goto j
v:
	k = 0
	goto a
m:
	F = e + 1
	if 3 < v(F) {
		e = F
		goto k
	}
	goto v
o:
	return 0
r:
	o = K
	goto s
}
func Fn53226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, n, b, o, c, q, j, r, s, t, w, e, k, x, f, g i
	var y, z, l, A, d, C, D i
	h = 0
	n = m.G0
	b = n - 96
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 80
	*I(p.Add(a, v(u(b))+8)) = h
	if l2 == h {
		goto c
	}
	if l3 == 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	c = m.T0[o].(func(*base.Module, i, i, i) i)(m, l3, b+16, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	j = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = j
	d = j
b:
	m.G0 = b + 96
	return d
d:
	Fn58989(m, 206350, 518332, 20885)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 206334, 518332, 20884)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if c != b+16 {
		e = c
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	s = *I(p.Add(a, v(u(b))+12))
	t = Fn52155(m, r, c, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = t
f:
	k = 1
	x = *I(p.Add(a, v(u(b))+12))
	if 191 < x {
		d = k
		goto b
	}
	f = 0
	g = Fn54127(m, l0, b+8, e, f, f, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if g == 0 {
		d = k
		goto b
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 49, 1))))
	if z&4 == 0 {
		l = 1
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	l = 0
g:
	Fn54131(m, g, l0, b+8, 0)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		d = l
		goto b
	}
a:
	return 0
}
func Fn53754(m *base.Module, l0 int32) {
	var o u
	a := m.M
	var q, b, r, d, s, f, c, e, t, w, x, y, z, g, A, l i
	var B, C, D, E, F, G, K i
	var n j
	_, _, _, _ = s, A, B, F
	q = m.G0
	b = q - 16
	m.G0 = b
	r = base.AtomicLoad32_8u(m, l0, i(20))
	if r != 1 {
		goto b
	}
	d = l0 + 112
	n = base.I64_extend_i32_u(i(513838)) | 15556371546112
c:
	s = base.AtomicFence(m)
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if f < 1 {
		goto d
	}
	c = f
e:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	e = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c), base.Ui32(c+-1)))
	if e == c {
		goto f
	}
	if 0 < e {
		c = e
		goto e
	}
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	Fn58609(m, d, 0, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = m.G1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+376)), 0, 4)))
	l = x
g:
	B = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4))), base.Ui32(l)))
	C = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(112), 4))), base.Ui32(i(1))))
	if C|268435456 != -1 {
		goto h
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	Fn57688(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = G + 1
h:
	K = base.AtomicLoad32_8u(m, l0, i(20))
	if K == 1 {
		goto c
	}
b:
	m.G0 = b + 16
	return
f:
	y = 3622
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 162, 2))) = h(y)
	*I(p.Add(a, v(u(l0))+152)) = 513838
	z = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(z+376)), 0, 4)))
	A = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4))), base.Ui32(g)))
	l = g
	goto g
a:
	return
}
func Fn53781(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, C, b, l, D, n, d, o, q, r, s, E, e, f, F, c i
	var g, t, w, x, h, y, z, A, G, J, K, L, B i
	_ = J
	j = 0
	C = m.G0
	b = C - 32
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 42, 1))))
	if D < j {
		goto c
	}
	n = 101
d:
	d = l + n
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	q = 8
	r = o<<(uint(q)%32) | i(u(o)>>(uint(q)%32))
	s = r & 65535
	E = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	f = d & (E - e)
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 42, 1))))
	if F <= -1 {
		goto e
	}
	c = s
a:
	if u(c) < u(e) {
		goto f
	}
	g = *I(p.Add(a, v(u(f))+34))
	t = 24
	w = 65280
	x = 8
	h = *I(p.Add(a, v(u(f))+4))
	y = 24
	z = 65280
	A = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = h<<(uint(y)%32) | h&z<<(uint(A)%32) | (i(u(h)>>(uint(A)%32))&z | i(u(h)>>(uint(y)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g<<(uint(t)%32) | g&w<<(uint(x)%32) | (i(u(g)>>(uint(x)%32))&w | i(u(g)>>(uint(t)%32)))
	*I(p.Add(a, u(b))) = c
	*I(p.Add(a, v(u(b))+8)) = d
	*I(p.Add(a, v(u(b))+4)) = (e + -1) & d
	G = *I(p.Add(a, k[53]))
	J = Fn9386(m, G, 1557723, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = 99
	goto d
e:
	if r&65535 == 0 {
		c = j
		goto a
	}
	c = (e + -1) & (d + s)
	goto a
f:
	m.G0 = b + 32
	if c != 0 {
		goto g
	}
	B = 0
h:
	return base.B2i32(B&(e+-1) == 112)
b:
	return 0
g:
	B = (f + c) & -5
	goto h
}
func Fn53886(m *base.Module, l0 int32, l1 int32) {
	var k u
	a := m.M
	var l, b, n, c, o, f, d, e, q, r, s, t, w, x, y i
	var g, z j
	_, _ = o, y
	l = m.G0
	b = l - 32
	m.G0 = b
	Fn53888(m, l0+204, 23119, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	if c == 0 {
		goto a
	}
	switch l1 + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	Fn58989(m, 0, 505635, 394)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
a:
	m.G0 = b + 32
	return
e:
	t = 386
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 50, 2))) = h(t)
	*I(p.Add(a, v(u(c))+40)) = 505635
	w = m.G1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+376)), 0, 4)))
	y = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), base.Ui32(x)))
	goto a
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 389
	*I(p.Add(a, v(u(b))+24)) = 505635
	z = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+16)) = z
	Fn58611(m, c, 0, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
c:
	o = base.AtomicFence(m)
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if f < 1 {
		goto f
	}
	d = f
g:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	e = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(d), base.Ui32(d+-1)))
	if e == d {
		goto e
	}
	if 0 < e {
		d = e
		goto g
	}
f:
	g = base.I64_extend_i32_u(i(505635)) | 1657857376256
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = g
	Fn58609(m, c, 0, b+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn54513(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, d, o, q, e, f, r, s, t, g, c, w, h, j, x i
	var y, k, z, A, C, D, E, F, G, J, l i
	_, _, _, _, _, _ = o, r, z, C, E, G
	n = m.G0
	b = n - 48
	m.G0 = b
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = d
	o = Fn9386(m, l0, 1889263, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	e = 0
	f = 4
d:
	*I(p.Add(a, v(u(b))+16)) = e
	r = Fn9386(m, l0, 1026750, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	g = t + f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	if c == -1 {
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g+-4)), 0, 4)))
	h = 1000
	if u(c) < u(h) {
		goto f
	}
	j = h
g:
	Fn59095(m, l0, w, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if u(c) < 1001 {
		goto b
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	*I(p.Add(a, u(b))) = c
	if y != 0 {
		goto h
	}
	k = 9359917
i:
	*I(p.Add(a, v(u(b))+4)) = k
	z = Fn9386(m, l0, 1421954, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	E = Fn9415(m, 59, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9415(m, 10, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = e + 1
	if d != l {
		e = l
		f = f + 20
		goto d
	}
c:
	m.G0 = b + 48
	return
a:
	return
e:
	C = Fn9391(m, 878685, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
f:
	j = c
	goto g
h:
	k = 312963
	goto i
}
func Fn54636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, e, q, h, r, s, g, c, j, t, k, w, f, x, l, y i
	var z, d, A, n i
	if l1 != l2 {
		goto c
	}
	n = l1
d:
	return n
c:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if o != 94 {
		g = l1
		goto e
	}
	e = Fn9012(m, 12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = r
	*I(p.Add(a, u(e))) = 10037992
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(h))+4)) = e
	s = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))) = b(base.B2i32(s&2032 == 1536))
	g = l1 + 1
e:
	if g != l2 {
		goto f
	}
	d = g
b:
	if d == l2 {
		n = d
		goto d
	}
	Fn17751(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	c = g
g:
	j = Fn54638(m, l0, c, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c != j {
		c = j
		goto g
	}
	if c == l2 {
		d = c
		goto b
	}
	k = c + 1
	if k != l2 {
		d = c
		goto b
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if w != 36 {
		d = c
		goto b
	}
	f = Fn9012(m, 12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = y
	*I(p.Add(a, u(f))) = 10038064
	*I(p.Add(a, v(u(l0))+36)) = f
	*I(p.Add(a, v(u(l))+4)) = f
	z = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 1))) = b(base.B2i32(z&2032 == 1536))
	d = k
	goto b
}
func Fn54697(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, k, e, l, n, f, o, q, r, s, t, d, w, x i
	var y i
	var z, A, C j
	g = m.G0
	c = g - 48
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if h == 0 {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+4))
	switch k {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	Fn58989(m, 0, 511730, 87)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 888159, 511730, 91)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 1046673, 511730, 90)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 206686, 511730, 68)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if d <= 15 {
		goto g
	}
	if 48 <= u(d) {
		goto f
	}
	m.G0 = c + 48
	return d
e:
	C = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = C
	s = Fn9424(m, l1, 34435, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
	goto b
d:
	z = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = z
	e = Fn9424(m, l1, 34435, c+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 95
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 1))) = b(n)
	A = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(c))+16)) = A
	f = e + 1
	o = Fn9424(m, l1+f, 34435, c+16)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		d = o + f
		goto b
	}
a:
	return 0
}
func Fn54827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, e, k, l, n, f, o, d, q, c, r, s, g, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, J, K, L i
	var N j
	_, _, _, _, _, _, _ = r, x, z, C, E, H, K
	h = m.G0
	b = h - 176
	m.G0 = b
	e = Fn9055(m, 1025)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4))) = e
	l = Fn9423(m, e, 32, 50283, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = l
	f = Fn54824(m, l0, l1, l2, b+164)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f == 10 {
		goto c
	}
	d = Fn52838(m, b+12, 1, 12285)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150416
	c = d + 4
	r = Fn9639(m, c, 1476967, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	g = Fn59013(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = Fn9478(m, g)
	a = m.M
	x = Fn9639(m, c, g, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = Fn9639(m, c, 545021, 11)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = Fn9478(m, l2)
	a = m.M
	C = Fn9639(m, c, l2, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = Fn9639(m, c, 1498852, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	K = Fn59015(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	Fn9058(m, e)
	a = m.M
	m.G0 = b + 176
	return f
a:
	return 0
b:
	G = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = Fn59015(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
}
func Fn54960(m *base.Module, l0 int32) {
	a := m.M
	var y, c, z, e, A, C, D, E, n, f, o, F, G, H, q, K i
	var d, L, N, O, P, r, s, g, Q, R, t, S, T, V, W, X i
	var b, Y, Z, aa, ab, ac, h, w i
	var l, x, ad j
	_, _ = G, S
	y = m.G0
	c = y - 16
	m.G0 = c
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if z != 0 {
		d = 2
		goto a
	}
	e = 3
	A = *I(p.Add(a, v(u(l0))+8))
	if A == 0 {
		d = e
		goto a
	}
	C = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if D == C {
		d = e
		goto a
	}
	E = *I(p.Add(a, u(l0)))
	n = 0
	f = n
	o = n
d:
	F = *I(p.Add(a, k[54]))
	G = Fn54955(m, F+f, E, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	q = o + 1
	K = *I(p.Add(a, k[55]))
	if u(q) < u(K) {
		f = f + 9120
		o = q
		goto d
	}
	d = e
a:
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, v(u(l0))+4))
	Fn53640(m, L, d, N, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if r == P {
		goto e
	}
	s = r
	g = 0
f:
	Q = i(*B(p.Add(a, v(u(l0))+40)))
	if Q != 0 {
		h = s
		goto g
	}
h:
	R = *I(p.Add(a, v(u(l0))+12))
	t = g << 2
	S = 0
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, R+t, i(0), 4)))))
	V = *I(p.Add(a, v(u(l0))+24))
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, V+t, i(0), 4)))))
	if T == W {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 2000000
	X = m.G0
	b = X - 16
	m.G0 = b
	l = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	if l < 1 {
		goto c
	}
	x = base.I64_div_u_s(l, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = x
	ad = x*3294967296 + l
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = u(ad)
	Y = m.G1
j:
	Z = Fn9094(m, b, b)
	a = m.M
	if Z != -1 {
		goto c
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Y+28)), 0, 4)))
	if aa == 27 {
		goto j
	}
c:
	m.G0 = b + 16
	ab = i(*B(p.Add(a, v(u(l0))+40)))
	if ab != 1 {
		goto h
	}
i:
	ac = *I(p.Add(a, k[55]))
	h = ac
g:
	w = g + 1
	if u(w) < u(h) {
		s = h
		g = w
		goto f
	}
e:
	m.G0 = c + 16
	return
b:
	return
}
func Fn55121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, l, C, D, c, n, E, o, F, d i
	var e, G, f, H, q, r, g, s, t, w, h, x, K, L, k, y j
	var z, A j
	B = m.G0
	b = B - 112
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 72, 8)))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	f = *J(p.Add(a, v(u(l0))+8))
	if 511 < v(G^f) {
		goto c
	}
	C = m.T0[l1].(func(*base.Module, i, j, j, i) i)(m, 0, e, 0, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = C
b:
	m.G0 = b + 112
	return d
c:
	H = *J(p.Add(a, v(u(l))+32))
	q = -512
	r = f - H&q
	g = e + -2048
	s = base.I64_div_u_s(r, g)
	t = r - s*g
	c = base.I32_wrap_i64(s)
	w = e
	h = f - t
	x = t&q + 2048
d:
	K = *J(p.Add(a, v(u(l0))+16))
	if v(h) < v(K) {
		goto e
	}
	d = 0
	goto b
a:
	return 0
f:
	d = o
	goto b
e:
	n = *I(p.Add(a, v(u(l0))+4))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 8)))
	Fn55073(m, n+88, c, L, b, 98)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = h + g
	y = *J(p.Add(a, v(u(l0))+16))
	if v(k) < v(y) {
		goto g
	}
	z = (k - y + 511) & -512
h:
	A = w - z
	o = m.T0[l1].(func(*base.Module, i, j, j, i) i)(m, b, A, x, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if o == 0 {
		c = c + 1
		w = A
		h = k
		x = 0
		goto d
	}
	goto f
g:
	z = 0
	goto h
}
func Fn55296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, d, e, f, g j
	var h, c, k, l, n, o, q, r i
	b = 0
	h = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = b
	*I(p.Add(a, u(l0))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = b
	c = l4 + 8
	d = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = b
	*J(p.Add(a, v(u(l0))+24)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = b
	*J(p.Add(a, v(u(l0))+60)) = b
	*I(p.Add(a, v(u(l0))+56)) = l3
	f = *J(p.Add(a, u(l4)))
	g = *J(p.Add(a, u(c)))
	if v(f) < v(g) {
		goto c
	}
	Fn58989(m, 445880, 339145, 60)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return l0
a:
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l3 != 0 {
		goto f
	}
	Fn58989(m, 1083715, 339145, 61)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
f:
	if l2 != 0 {
		goto g
	}
	Fn58989(m, 205106, 339145, 62)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if o != -1 {
		goto d
	}
	Fn58989(m, 1467655, 339145, 63)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	return 0
}
func Fn55396(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, l, n, e, o, q, d, r, f, s, t, w, g, x, y i
	var z, A, C, D, E, F, G, H, J, K, L, N, O, P, Q, R i
	var S, T, U i
	var V j
	_, _ = N, T
	h = m.G0
	c = h - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l0
	l = Fn8053(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	q = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q+376)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	f = r + o<<2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if s == e {
		goto c
	}
	*I(p.Add(a, u(f))) = e
	t = i(*B(p.Add(a, v(u(d))+38)))
	w = t | 1
	*B(p.Add(a, v(u(d))+38)) = b(w)
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = x
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18515012, 4)))
	*I(p.Add(a, v(u(c))+8)) = y
	z = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(z+384)), 0, 4))) = 0
	Fn53263(m, c+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	D = Fn55399(m, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, k[56]))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 92, 4)))
	m.T0[G].(func(*base.Module))(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, v(u(c))+8))
	if J == 0 {
		goto d
	}
	Fn61459(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	if D == 10 {
		goto e
	}
	P = *I(p.Add(a, v(u(g))+16))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 68, 4)))
	Fn57688(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto f
	}
e:
	T = Fn55397(m, c+4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	m.G0 = c + 16
	return 0
a:
	L = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = Fn55397(m, c+4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
b:
	return 0
f:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56221(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, q, e, r, f, g, h, d, A, c, C, D, E, F, G, H i
	var J, j, K, s, k, t, w, x, L, N, O, P, Q, R, S, T i
	var l, U, V, W, X, Y, Z, n, aa, ab, ac, o, y i
	_ = E
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 364, 4)))
	if q == 0 {
		goto e
	}
	e = 0
	r = q
	f = e
	g = e
	h = e
	d = e
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(A+f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 136, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	if G == 0 {
		goto b
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 1))))
	if H != 0 {
		goto b
	}
	o = d + 1
c:
	y = r + -1
	if y != 0 {
		r = y
		f = f + 4
		g = g + 20
		h = h + 24
		d = o
		goto f
	}
e:
	return
a:
	return
b:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	j = J + d*-20 + g
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 1))))
	if K != 0 {
		goto g
	}
	s = j + 8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if k != -1 {
		goto h
	}
g:
	t = 0
	w = *I(p.Add(a, v(u(c))+12))
	if w == t {
		goto i
	}
	x = w + t
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	N = i(*B(p.Add(a, v(u(c))+106)))
	O = L | N
	*B(p.Add(a, u(x))) = b(O)
j:
	o = d
	goto c
h:
	l = *I(p.Add(a, v(u(c))+12))
	if l == 0 {
		goto k
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	V = i(*B(p.Add(a, v(u(c))+106)))
	W = U & (V ^ -1)
	*B(p.Add(a, u(l))) = b(W)
	X = *I(p.Add(a, u(s)))
	n = X
d:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	Fn56219(m, aa+d*-24+h, ab, n, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	o = d
	goto c
i:
	P = i(*B(p.Add(a, v(u(c))+16)))
	if P != 1 {
		goto l
	}
	Q = 1
	*B(p.Add(a, v(u(c))+17)) = b(Q)
	R = m.G1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+384)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = T
l:
	goto j
k:
	Y = i(*B(p.Add(a, v(u(c))+16)))
	if Y != 1 {
		n = k
		goto d
	}
	Z = 0
	*B(p.Add(a, v(u(c))+17)) = b(Z)
	n = k
	goto d
}
func Fn56279(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, f, g, h, b, j, k, y, c, z, A, B, C, D, d, l i
	var E, n, o, q, F, e, r, G, s, H, J, t, K, L, w i
	_ = B
	x = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11171400
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+4))
	if g == 0 {
		n = f
		goto c
	}
	h = 0
	b = h
	j = g
	k = h
d:
	y = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(y+b)), 0, 4)))
	if c == 0 {
		d = j
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+4))
	d = D
e:
	l = k + 1
	if u(l) < u(d) {
		b = b + 4
		j = d
		k = l
		goto d
	}
	E = *I(p.Add(a, v(u(l0))+8))
	n = E
c:
	Fn9058(m, n)
	a = m.M
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if o == 0 {
		goto f
	}
	Fn9058(m, o)
	a = m.M
f:
	q = *I(p.Add(a, v(u(l0))+12))
	if q == 0 {
		goto g
	}
	F = *I(p.Add(a, v(u(l0))+4))
	if u(F) < 2 {
		w = q
		goto h
	}
	e = 4
	r = 1
i:
	G = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(G+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = 0
	Fn58087(m, s, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto j
	}
	t = r + 1
	K = *I(p.Add(a, v(u(l0))+4))
	if u(t) < u(K) {
		e = e + 4
		r = t
		goto i
	}
	L = *I(p.Add(a, v(u(l0))+12))
	w = L
h:
	Fn9058(m, w)
	a = m.M
g:
	return l0
a:
	return 0
j:
	m.ExcPending = 0
	m.G0 = x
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
func Fn56382(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, d, h, q, c, r, f, k, s, t, w, l, e, x, y, n i
	var z, A i
	var C, g j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 8)))
	c = Fn9055(m, 104)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = g
	f = 0
	*I(p.Add(a, v(u(c))+8)) = f
	*I(p.Add(a, v(u(c))+4)) = h
	*I(p.Add(a, u(c))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = g
	k = c + 40
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 48, 1))))
	w = t & 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(w)
	base.MemoryFill(m, c+48, i(0), i(37))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 8))) = 0
	*I(p.Add(a, v(u(c))+88)) = d
	l = c + 100
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(e)
	base.AtomicStore32_8(m, l, e, e)
	*I(p.Add(a, v(u(c))+96)) = o
	Fn56381(m, d, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+36)) = -1
	*J(p.Add(a, v(u(c))+16)) = C
	*I(p.Add(a, v(u(c))+92)) = l0
	*I(p.Add(a, v(u(c))+72)) = 0
	y = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, u(k))) = y
	return c
b:
	n = Fn9036(m, 4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 9706628
	Fn9040(m, n, 9706744, 3542)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn56449(m *base.Module, l0 int32) {
	a := m.M
	var r, b, s, t, g, c, d, e, f, h, n, o, l, w, q, x i
	var y, z, A i
	var B, C, D j
	_ = z
	r = m.G0
	b = r - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 175
	*I(p.Add(a, v(u(b))+8)) = 513693
	B = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = B
	Fn52839(m, 18410472, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18410504, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if c == d {
		goto a
	}
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	e = t
d:
	f = c + e
	D = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if D != C {
		goto e
	}
	h = d - c - e + -8
	n = f + 8
	if n == d {
		goto c
	}
	if h == 0 {
		goto c
	}
	base.MemoryCopy(m, f, n, h)
c:
	*I(p.Add(a, v(u(g))+4)) = f + h
a:
	l = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(18410472), 4))), u(l))
	w = base.AtomicLoad32_8u(m, l, i(18410500))
	if w != 1 {
		goto f
	}
	q = 0
	base.AtomicStore32_8(m, q, i(18410500), q)
	x = *I(p.Add(a, k[57]))
	Fn57688(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = A + 1
f:
	m.G0 = b + 16
	return
b:
	return
e:
	o = e + 8
	if c+o != d {
		e = o
		goto d
	}
	goto a
	goto a
}
func Fn56563(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, k, l, n, o, c, q, r, s, d, t, w, x, y, e i
	var z, A, B, C, f, g i
	var D j
	h = m.G0
	b = h - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i) i)(m, l1, 1008265, 6)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		g = 1
		goto b
	}
	*I(p.Add(a, v(u(b))+24)) = 0
c:
	*I(p.Add(a, v(u(b))+20)) = 11173616
	*I(p.Add(a, v(u(b))+16)) = 23830
	*I(p.Add(a, v(u(b))+12)) = b + 28
	*I(p.Add(a, v(u(b))+8)) = b + 24
	c = Fn56882(m, l0+4, b+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	y = *I(p.Add(a, v(u(b))+20))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if e == 0 {
		goto e
	}
	z = *I(p.Add(a, v(u(b))+8))
	m.T0[e].(func(*base.Module, i))(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
e:
	C = *I(p.Add(a, v(u(b))+24))
	f = 0
	if c|base.B2i32(C != f) == f {
		goto c
	}
	g = c
b:
	m.G0 = b + 32
	return g
a:
	return 0
d:
	r = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if d == 0 {
		goto g
	}
	t = *I(p.Add(a, v(u(b))+8))
	m.T0[d].(func(*base.Module, i))(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto h
	}
g:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
h:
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
f:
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
func Fn57192(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, g, q, r, d, s, t, w, x, y, z, A, C, D, h i
	var l, E, F, n, e, G, H, J, K, L, N, O, P, f i
	var Q, R j
	_, _, _, _, _, _ = t, y, A, H, L, O
	o = m.G0
	c = o - 160
	m.G0 = c
	g = 10
	q = i(*B(p.Add(a, base.MemoryEA32(m, 0, 18514676, 18514677))))
	if q != 0 {
		f = g
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA32(m, 0, 18514680, 18514684)))
	if r != 0 {
		f = g
		goto b
	}
	d = Fn52838(m, c+8, 3, 12487)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(d), 0, 4))) = 11150376
	t = Fn9639(m, d+4, 289603, 24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	A = Fn59015(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = m.G1
	h = D + 520
	l = 1
	*B(p.Add(a, base.MemoryEA32(m, u(h), 0, 1))) = b(l)
	*B(p.Add(a, k[58])) = b(l)
	E = Fn57187(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	*B(p.Add(a, u(h))) = b(n)
	*B(p.Add(a, k[58])) = b(n)
	e = Fn52838(m, c+8, 3, 12488)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(e), 0, 4))) = 11150376
	H = Fn9639(m, e+4, 446994, 22)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	O = Fn59015(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = E
b:
	m.G0 = c + 160
	return f
a:
	return 0
c:
	x = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = Fn59015(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto a
d:
	K = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = Fn59015(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto a
}
func Fn57204(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) {
	a := m.M
	var h, d, e, l, f, b, c, o, g, q, r j
	var n, s, t, w, x, y, z, A, B, C i
	h = 549755813888
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = 0
	d = h
	e = 8388608
b:
	*J(p.Add(a, v(u(l0))+48)) = j(v(d+e)>>1) & 9223372036853727232
	n = Fn57205(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	l = *J(p.Add(a, v(u(l0))+48))
	if n != 0 {
		goto c
	}
	f = l + 1048576
d:
	if n != 0 {
		goto e
	}
	b = d
f:
	if v(f&-1024) < v(b&-1024) {
		d = b
		e = f
		goto b
	}
	c = *J(p.Add(a, base.MemoryEA(m, 0, 18469336, 8)))
	if 8388607 < v(c) {
		goto g
	}
	t = 0
	o = *J(p.Add(a, k[59]))
	if base.B2i32(o|c == 0) == t {
		goto h
	}
g:
	if v(c) < v(b) {
		goto i
	}
	g = c
j:
	*J(p.Add(a, v(u(l0))+48)) = g
	*J(p.Add(a, v(u(l0))+40)) = g
	w = Fn57205(m, l0, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto k
	}
	q = *J(p.Add(a, v(u(l0))+40))
	r = Fn57206(m, q)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn57207(m, l0, r)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn57208(m, l0, l1, l2, l3)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return
	}
a:
	return
c:
	f = e
	goto d
e:
	b = l
	goto f
k:
	Fn58989(m, 1430163, 502953, 182)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 1454846, 502953, 177)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	g = b
	goto j
}
func Fn57337(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, c, f, g, h, l, n, o, q, r, s, t, w, x i
	var y, z j
	_ = s
	d = m.G0
	b = d - 16
	m.G0 = b
	if u(l1) <= 511 {
		goto b
	}
	if 16385 <= u(l1) {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 1322
	*I(p.Add(a, v(u(b))+8)) = 513418
	y = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = y
	Fn52839(m, l0+1224, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1092, 4)))
	if c == 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 4)))
	Fn9058(m, c-f)
	a = m.M
d:
	g = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18469324, 4))) = l1
	*I(p.Add(a, v(u(l0))+1092)) = g
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1096, 8)))
	*J(p.Add(a, v(u(l0))+1096)) = z & (0 - base.I64_extend_i32_u(l1))
	Fn57338(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1224), 4))), u(l))
	n = base.AtomicLoad32_8u(m, l0, i(1252))
	if n != 1 {
		goto e
	}
	o = 0
	base.AtomicStore32_8(m, l0, i(1252), o)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1228, 4)))
	Fn57688(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = t + 1
e:
	m.G0 = b + 16
	return
c:
	Fn58989(m, 763734, 513418, 1320)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 858704, 513418, 1319)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn57464(m *base.Module) {
	a := m.M
	var C, D, E, F, f, G, H, J, b, K, L, N, g, c, o, O i
	var P, q, d, r, h, s, t, w, Q, R, S, e, x, j, y, z i
	var A, T, U, l, n, V, B, W, X, Y, Z, aa i
	C = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18416396, 4)))
	if D == C {
		goto b
	}
	Fn57465(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	f = *I(p.Add(a, k[60]))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 4)))
	if G == F {
		b = f
		goto c
	}
	Fn57691(m, f+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, k[60]))
	b = J
c:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	if K == 0 {
		g = b
		goto d
	}
	Fn57691(m, b+68)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, k[60]))
	g = N
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 168, 4)))
	if c == 0 {
		q = g
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if o == 0 {
		goto f
	}
	O = Fn54621(m, o)
	a = m.M
	Fn9058(m, O)
	a = m.M
	*I(p.Add(a, u(c))) = 0
f:
	Fn9058(m, c)
	a = m.M
	P = *I(p.Add(a, k[60]))
	q = P
e:
	d = q + 200
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if r == 0 {
		goto g
	}
	h = r
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn9018(m, h, 12)
	a = m.M
	if s != 0 {
		h = s
		goto h
	}
g:
	t = *I(p.Add(a, u(d)))
	w = 0
	*I(p.Add(a, u(d))) = w
	if t == w {
		goto i
	}
	Q = *I(p.Add(a, v(u(d))+4))
	Fn9018(m, t, Q<<2)
	a = m.M
i:
	R = 0
	S = *I(p.Add(a, k[60]))
	e = S + 180
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if x == R {
		goto j
	}
	j = x
k:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	Fn9018(m, j, 12)
	a = m.M
	if y != 0 {
		j = y
		goto k
	}
j:
	z = *I(p.Add(a, u(e)))
	A = 0
	*I(p.Add(a, u(e))) = A
	if z == A {
		goto l
	}
	T = *I(p.Add(a, v(u(e))+4))
	Fn9018(m, z, T<<2)
	a = m.M
l:
	U = 0
	l = *I(p.Add(a, k[60]))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 220, 4)))
	if n == U {
		B = l
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 224, 4))) = n
	Fn9058(m, n)
	a = m.M
	V = *I(p.Add(a, k[60]))
	B = V
m:
	Fn53150(m, B)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, k[60]))
	Fn53150(m, X+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 0
	aa = *I(p.Add(a, k[60]))
	Fn9058(m, aa)
	a = m.M
	*I(p.Add(a, k[60])) = Z
b:
	return
a:
	return
}
func Fn57746(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, h, j, k, l, J, c, n, o, q, r, s, d, t, w, x i
	var y, z, A, C, e, D, K, f, L, g, E, F, b i
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 42, 1))))
	if -1 < G {
		goto c
	}
	h = l0 + 99
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 95, 2))))
	k = 8
	l = i(u((j<<(uint(k)%32)|i(u(j)>>(uint(k)%32)))&65528) >> 3)
	if l1 == l {
		b = h
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	c = h
	n = l
d:
	if n&65535 == 1 {
		goto b
	}
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+-2)), 0, 2))))
	q = 8
	r = (o<<(uint(q)%32) | i(u(o)>>(uint(q)%32))) & 65535
	if r != 0 {
		goto e
	}
	s = 0
f:
	d = l0 + s
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 2))))
	w = 8
	x = i(u((t<<(uint(w)%32)|i(u(t)>>(uint(w)%32)))&65528) >> 3)
	if l1 != x {
		c = d
		n = x
		goto d
	}
	b = d
a:
	return b
b:
	return 0
c:
	y = l0 + 101
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 2))))
	A = 8
	C = i(u((z<<(uint(A)%32)|i(u(z)>>(uint(A)%32)))&65528) >> 3)
	if l1 == C {
		b = y
		goto a
	}
	e = y
	D = C
g:
	if D&65535 == 1 {
		goto b
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-2)), 0, 1))))
	f = 8
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-1)), 0, 1))))
	g = l0 + K<<(uint(f)%32) + L
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+-5)), 0, 2))))
	F = i(u((E<<(uint(f)%32)|i(u(E)>>(uint(f)%32)))&65528) >> 3)
	if l1 != F {
		e = g
		D = F
		goto g
	}
	b = g
	goto a
e:
	s = (J + -1) & (c + r)
	goto f
}
func Fn57767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64) {
	a := m.M
	var e, d, g, y, z, h, A, k, C, l, D, n, E, F, G, H j
	var K, L, N, O j
	var o, P, Q, q, f, R, S, T, r, c, s, t, w, x i
	e = l4
	d = l5
	o = 0
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-3)), 0, 1))))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 1))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	f = *I(p.Add(a, u(l0)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 43, 1))))
	S = i(*B(p.Add(a, v(u(f))+42)))
	if l3 == o {
		r = o
	} else {
		T = *I(p.Add(a, base.MemoryEA(m, v(u(l2+l3<<2)), 8, 4)))
		r = T & 268435455
	}
	c = l1 + r
	g = 40
	y = j(v(d) >> (uint(g) % 64))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(y)
	z = j(v(d) >> 48)
	*B(p.Add(a, v(u(c))+6)) = b(z)
	h = 8
	A = j(v(e) >> (uint(h) % 64))
	*B(p.Add(a, v(u(c))+4)) = b(A)
	k = 16
	C = j(v(e) >> (uint(k) % 64))
	*B(p.Add(a, v(u(c))+3)) = b(C)
	l = 24
	D = j(v(e) >> (uint(l) % 64))
	*B(p.Add(a, v(u(c))+2)) = b(D)
	n = 32
	E = j(v(e) >> (uint(n) % 64))
	*B(p.Add(a, v(u(c))+1)) = b(E)
	F = j(v(e) >> (uint(g) % 64))
	*B(p.Add(a, u(c))) = b(F)
	s = c + 5
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(e)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(d)
	G = j(v(d) >> (uint(h) % 64))
	*B(p.Add(a, v(u(c))+11)) = b(G)
	H = j(v(d) >> (uint(k) % 64))
	*B(p.Add(a, v(u(c))+10)) = b(H)
	K = j(v(d) >> (uint(l) % 64))
	*B(p.Add(a, v(u(c))+9)) = b(K)
	L = j(v(d) >> (uint(n) % 64))
	*B(p.Add(a, v(u(c))+8)) = b(L)
	if q != 0 {
		t = i(512) << (uint(q) % 32)
	} else {
		t = 0
	}
	w = 8
	x = t - (R|S<<(uint(w)%32)&32512)<<1 + f + i(u(Q<<(uint(w)%32)|P)>>3)*-13
	N = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+17)), 0, 8))) = N
	O = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+22)), 0, 8))) = O
	return
}
func Fn57777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, s, f, t, c, g, w, x, d, h, j, k, y, z, A, C i
	var D, l, n, o, E, F, q, r, G, H, J, K, L i
	if u(l1) < u(l0+4) {
		goto b
	}
	e = l0 + 12
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	f = 8
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	c = s<<(uint(f)%32) | t
	g = e + c
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))))
	d = w<<(uint(f)%32) | x
	h = g + d
	if u(l1) < u(h) {
		goto b
	}
	if l2 == 0 {
		goto c
	}
	if l3 == 0 {
		goto a
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 9, 1))))
	if j != 0 {
		goto d
	}
	k = 0
e:
	if u(k) < u(c) {
		goto a
	}
	y = *I(p.Add(a, u(l3)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4))) = z
	A = *I(p.Add(a, u(l3)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4))) = C
	if c == 0 {
		goto f
	}
	D = *I(p.Add(a, u(l3)))
	base.MemoryCopy(m, D+24, e, c)
f:
	l = i(*B(p.Add(a, v(u(l3))+9)))
	if l != 0 {
		goto g
	}
	n = 0
h:
	o = n - (c + d) + -24
	if o == 0 {
		goto i
	}
	E = *I(p.Add(a, u(l3)))
	base.MemoryFill(m, E+c+24, i(0), o)
i:
	if d == 0 {
		goto j
	}
	F = *I(p.Add(a, u(l3)))
	q = i(*B(p.Add(a, v(u(l3))+9)))
	if q != 0 {
		goto k
	}
	r = 0
l:
	base.MemoryCopy(m, F+r+(0-d), g, d)
j:
	G = Fn57758(m, l3, l2, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto m
	}
	if G == 0 {
		goto a
	}
c:
	return h
b:
	return 0
a:
	J = 0
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18416396, 4)))
	L = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 152, 1))) = b(L)
	return J
d:
	k = i(512) << (uint(j) % 32)
	goto e
g:
	n = i(512) << (uint(l) % 32)
	goto h
k:
	r = i(512) << (uint(q) % 32)
	goto l
m:
	return 0
}
func Fn57851(m *base.Module) int32 {
	a := m.M
	var F, g, h, j, b, c, l, G, e, n, J, K, L, o, q, N i
	var r, s, t, d, O, f, w, P, x, y, Q, z, A, C, D, E i
	_, _ = F, K
	F = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18425416, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18425448, 4)))
	j = *I(p.Add(a, k[61]))
	if u(j) <= u(h) {
		E = g
	} else {
		b = g
		c = h
		for {
			l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
			if l == 0 {
				e = 1
			} else {
				G = *I(p.Add(a, base.MemoryEA(m, v(u(l<<2)), 11184784, 4)))
				e = G
			}
			n = b << 1
			J = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+i(k[62]))), 0, 2))))
			if J == 0 {
			} else {
				K = 0
				*I(p.Add(a, k[63])) = c
				*I(p.Add(a, k[64])) = b
			}
			L = i(*T(p.Add(a, base.MemoryEA(m, v(u(n+i(k[65]))), 0, 2))))
			o = e & 255
			q = L + o
			N = i(*T(p.Add(a, base.MemoryEA(m, v(u(q<<1+i(k[66]))), 0, 2))))
			if b == N {
				z = q
			} else {
				r = b
				s = e
				t = o
				for {
					d = i(*T(p.Add(a, base.MemoryEA(m, v(u(r<<1+i(k[67]))), 0, 2))))
					if d < 372 {
						f = s
					} else {
						O = *I(p.Add(a, base.MemoryEA(m, v(u(t<<2)), 11190592, 4)))
						f = O
					}
					w = 1
					P = i(*T(p.Add(a, base.MemoryEA(m, v(u(d<<(uint(w)%32)+i(k[65]))), 0, 2))))
					x = f & 255
					y = P + x
					Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(y<<(uint(w)%32)+i(k[66]))), 0, 2))))
					if d&65535 != Q {
						r = d
						s = f
						t = x
						continue
					}
					break
					break
				}
				z = y
			}
			A = 1
			C = i(*T(p.Add(a, base.MemoryEA(m, v(u(z<<(uint(A)%32))), 11190832, 2))))
			D = c + A
			if D != j {
				b = C
				c = D
				continue
			}
			break
			break
		}
		E = C
	}
	return E
}
func Fn57894(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, l, c, n, d, o, e, q, r, s, t, w, x, y i
	var z, f, A, B i
	var C j
	_ = s
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 296, 4)))
	if h != 10 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 1051
	*I(p.Add(a, v(u(b))+8)) = 513991
	C = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = C
	Fn52839(m, 18425304, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = Fn57814(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(18425304), 4))), u(d))
	o = base.AtomicLoad32_8u(m, d, i(18425332))
	if o != 1 {
		goto c
	}
	e = 0
	base.AtomicStore32_8(m, e, i(18425332), e)
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18425308, 4)))
	Fn57688(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = t + 1
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 312, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = l2
	*I(p.Add(a, v(u(c))+40)) = 10
	w = Fn57883(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn57892(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn57887(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l2))+296))
	if f != 0 {
		m.G0 = b + 16
		return f
	}
	Fn58989(m, 1088831, 513991, 1069)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 795324, 513991, 1049)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn58677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, n, c, o, q i
	var e, f, r, s, t, w j
	g = m.G0
	b = g - 80
	m.G0 = b
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	f = *J(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if d == -1 {
		goto b
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8)))
	s = *J(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = e
	*J(p.Add(a, v(u(b))+32)) = f
	h = Fn9423(m, l1, l2, 45804, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = h
c:
	if c <= -1 {
		goto d
	}
	if u(l2) <= u(c) {
		goto e
	}
	m.G0 = b + 80
	return l1
b:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	w = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = e
	*J(p.Add(a, u(b))) = f
	l = Fn9423(m, l1, l2, 45784, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		c = l
		goto c
	}
a:
	return 0
e:
	Fn58989(m, 362836, 507017, 1018)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1084814, 507017, 1017)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58697(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, e, h, c, t, l, w, j, n, o, d, x, y, f, q, z i
	var r, A, k, g, C, D i
	_ = C
	s = m.G0
	e = s - 16
	m.G0 = e
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18514344, 4)))
	c = Fn9478(m, h)
	a = m.M
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+c+-1)), 0, 1))))
	l = l0 + 50800016
	if 50799999 < u(l) {
		j = l0
		goto b
	}
	w = base.I32_rem_u_s(-17-l0, i(127))
	j = w + 1
b:
	n = t & 255
	o = c + base.B2i32(n != 47) + base.B2i32(j != l0) + 8
	d = Fn9055(m, o)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if c == 0 {
		goto d
	}
	base.MemoryCopy(m, d, h, c)
d:
	if n == 47 {
		f = c
		goto e
	}
	y = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(d+c)), 0, 1))) = b(y)
	f = c + 1
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+f)), 0, 4))) = 1868852853
	q = f + 4
	if j == l0 {
		k = l0
		g = q
		goto a
	}
	z = 95
	*B(p.Add(a, base.MemoryEA(m, v(u(d+q)), 0, 1))) = b(z)
	r = f + 5
	if 50799999 < u(l) {
		k = l0
		g = r
		goto a
	}
	A = base.I32_rem_u_s(-17-l0, i(127))
	k = A + 1
	g = r
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = k
	C = Fn9423(m, d+g, o-g, 50620, e)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		m.G0 = e + 16
		return d
	}
c:
	return 0
}
func Fn58952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, C, c, D, b, d, f, g, h, j, l, n, o, q, r, E i
	var F, s, e, t, w, x, y, G, J, K, L, N, z i
	A = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	D = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	b = (A - D) & l0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	f = 24
	g = 65280
	h = 8
	if l1 != d<<(uint(f)%32)|d&g<<(uint(h)%32)|(i(u(d)>>(uint(h)%32))&g|i(u(d)>>(uint(f)%32))) {
		goto b
	}
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+l2)), 30, 2))))
	l = 8
	n = j<<(uint(l)%32) | i(u(j)>>(uint(l)%32))
	if n&65535 != 0 {
		r = n
		goto c
	}
b:
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 42, 2))))
	q = 8
	r = o<<(uint(q)%32) | i(u(o)>>(uint(q)%32))
c:
	if b == 0 {
		goto a
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	s = E<<8 | F
	if s == r&65535 {
		goto a
	}
	z = b + s
d:
	m.G0 = c + 16
	return z
a:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 34, 4)))
	t = 24
	w = 65280
	x = 8
	y = e<<(uint(t)%32) | e&w<<(uint(x)%32) | (i(u(e)>>(uint(x)%32))&w | i(u(e)>>(uint(t)%32)))
	Fn53413(m, c+4, y, c+15)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	J = 0
	K = *I(p.Add(a, k[68]))
	L = Fn58953(m, y, c+4, (J-K)&l0, l1, l2, 1, l3)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		z = L
		goto d
	}
e:
	return 0
}
func Fn59426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, f, l, n, o, q, r, s, t, w, g, h, x, y, z i
	var j, e, c, A, C, D, E, d i
	_, _ = y, C
	k = m.G0
	b = k - 32
	m.G0 = b
	f = -1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < l {
		d = f
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	if n != 1 {
		goto c
	}
	*I(p.Add(a, u(l2))) = 30
	d = f
b:
	m.G0 = b + 32
	return d
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	*I(p.Add(a, v(u(b))+24)) = l1
	o = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(b))+16)) = l1
	q = m.T0[o].(func(*base.Module, i) i)(m, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, v(u(b))+12)) = s
	t = Fn60056(m, l0, b+12, q)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if g != 0 {
		d = g
		goto b
	}
	h = 0
	x = *I(p.Add(a, v(u(l0))+52))
	y = Fn59302(m, x, h, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+52))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 52, 4)))
	c = h
d:
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 2))))
	if A != 0 {
		c = c + 2
		goto d
	}
	C = Fn59306(m, j, l1, (c+0)>>1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = l1
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, v(u(b))+24)) = l1
	*I(p.Add(a, v(u(b))+20)) = e
	Fn60059(m, b+28, l0, b+8, b+4, 1, l2)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		d = e
		goto b
	}
a:
	return 0
}
func Fn59927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, b, C, c, d, D, n, o, q, E, r, s, e, t, w i
	var g, h, f, j, x, F, y, G, z, J, A, B i
	k = 3
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l+l1<<(uint(k)%32))), 0, 4)))
	C = *I(p.Add(a, v(u(l0))+16))
	c = i(*T(p.Add(a, v(u(l0))+12)))
	if c < 0 {
		goto b
	}
	d = c >> 5
c:
	if u(b) < u(d) {
		goto d
	}
	D = *I(p.Add(a, v(u(l0))+24))
	r = c & 2
	s = D
	e = 65535
e:
	t = l3 + 1
	if t < e {
		goto f
	}
	w = t
g:
	if r != 0 {
		goto h
	}
	g = s
i:
	h = (b+l3)<<1 + g + 4
	f = l3
j:
	j = f + 1
	if j < e {
		goto k
	}
	return w
d:
	n = *I(p.Add(a, v(u(l0))+24))
	o = c & 2
	if o != 0 {
		goto l
	}
	q = n
m:
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(q+b<<1)), 0, 2))))
	r = o
	s = n
	e = E
	goto e
b:
	d = C
	goto c
l:
	q = l0 + 14
	goto m
f:
	w = e
	goto g
h:
	g = l0 + 14
	goto i
a:
	return j
k:
	x = 65535
	if u(d) <= u(b+2+f) {
		y = x
		goto n
	}
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 2))))
	y = F
n:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l+l2<<(uint(k)%32))), 0, 4)))
	z = f + G + 2
	if u(d) <= u(z) {
		A = x
		goto o
	}
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+z<<1)), 0, 2))))
	A = J
o:
	B = 65535
	if y&B == A&B {
		h = h + 2
		f = j
		goto j
	}
	goto a
	goto a
}
func Fn60036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var h, b, c, k, f, l, n, o, q, d, r, s, t, w, x, y i
	var z, A, B, g, C, e, D, E, F, G, H, K i
	var L, N j
	_, _, _, _, _, _ = w, y, A, D, F, H
	h = m.G0
	b = h - 224
	m.G0 = b
	c = Fn60028(m, b, l1, l0, l3, l2, 0, l9)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	f = Fn60029(m, c, l9)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if f != 0 {
		goto f
	}
	e = 0
d:
	D = Fn59114(m, c+136)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn59114(m, c+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn59114(m, c+24)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		m.G0 = b + 224
		return e
	}
a:
	return 0
e:
	g = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4)))
	if g < C {
		e = g
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 4))) = 3
	goto c
b:
	t = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = Fn59114(m, c+136)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn59114(m, c+80)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn59114(m, c+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
f:
	n = Fn60153(m, b+196, f, l9)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 4)))
	d = Fn60038(m, q, l6, l7, l4, l5, l8, l9)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if d != 0 {
		L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 212, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = L
		e = d
		goto d
	}
	Fn60048(m, b+196)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn60133(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, b, d, ae, af, l, n, o, ag, x, y, z, ah, A, ai, aj i
	var C, ak, D, e, al, E, F, am, G, f, an, H, J, g, ao, K i
	var L, ap, q, aq, ar, h, N, O, P, Q, as, R, at, au, S, av i
	var j, r, s, T, U, V, W, aw, X, ax, ay, Y, az, k, t, w i
	var Z, aa, ab, ac, c i
	if -1 < l2 {
		b = l2
		goto m
	}
	ad = Fn9478(m, l1)
	a = m.M
	b = ad
m:
	d = 0
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch ae + 1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto b
	case 4, 5:
		goto c
	default:
		c = d
	case 7:
		goto q
	}
a:
	return c
q:
	if -1 < b {
		X = b
		goto r
	}
	aw = Fn9478(m, l1)
	a = m.M
	X = aw
r:
	if X != 2 {
		goto d
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if u((ax&223+-91)&255) < 230 {
		goto d
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if u((ay+-48)&255) < 10 {
		Y = 1
		goto s
	}
d:
	Y = 0
s:
	if Y == 0 {
		goto t
	}
	*I(p.Add(a, u(l0))) = -1
	return 1
n:
	if -1 < b {
		j = b
		goto u
	}
	av = Fn9478(m, l1)
	a = m.M
	j = av
u:
	if j < 3 {
		goto e
	}
	if 8 < j {
		goto e
	}
	r = l1
	s = j + -1
v:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	U = 255
	V = base.B2i32(u((T+-48)&U) < 10) | base.B2i32(u((T&223+-65)&U) < 26)
	if V != 1 {
		goto w
	}
	if s != 0 {
		r = r + 1
		s = s + -1
		goto v
	}
w:
	if V != 0 {
		W = 1
		goto x
	}
e:
	W = 0
x:
	if W == 0 {
		c = d
		goto a
	}
	*I(p.Add(a, u(l0))) = 6
	return 1
c:
	if -1 < b {
		q = b
		goto y
	}
	ap = Fn9478(m, l1)
	a = m.M
	q = ap
y:
	aq = Fn60125(m, l1, q, 5)
	a = m.M
	if aq != 0 {
		goto f
	}
	if q != 4 {
		goto g
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if 9 < u((ar+-48)&255) {
		goto g
	}
	h = 0
z:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+1+h)), 0, 1))))
	O = 255
	P = base.B2i32(u((N+-48)&O) < 10) | base.B2i32(u((N&223+-65)&O) < 26)
	if P != 1 {
		goto A
	}
	if h != 2 {
		h = h + 1
		goto z
	}
A:
	if P != 0 {
		goto f
	}
g:
	Q = 0
B:
	if Q == 0 {
		goto C
	}
	*I(p.Add(a, u(l0))) = 4
	return 1
b:
	if -1 < b {
		G = b
		goto D
	}
	am = Fn9478(m, l1)
	a = m.M
	G = am
D:
	switch G + -2 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
h:
	L = 0
G:
	if L == 0 {
		goto c
	}
	*I(p.Add(a, u(l0))) = 3
	return 1
p:
	if -1 < b {
		D = b
		goto H
	}
	ak = Fn9478(m, l1)
	a = m.M
	D = ak
H:
	if D != 4 {
		goto I
	}
	e = 0
J:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 1))))
	E = al&-33 + -65
	if 25 < u(E&255) {
		goto K
	}
	if e != 3 {
		e = e + 1
		goto J
	}
K:
	if u(E&255) < 26 {
		F = 1
		goto L
	}
I:
	F = 0
L:
	if F == 0 {
		goto b
	}
	*I(p.Add(a, u(l0))) = 2
	return 1
o:
	if -1 < b {
		l = b
		goto M
	}
	af = Fn9478(m, l1)
	a = m.M
	l = af
M:
	if 6 < u(l+-2) {
		goto N
	}
	n = l1
	o = l + -1
O:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	x = ag&-33 + -65
	if 25 < u(x&255) {
		goto P
	}
	if o != 0 {
		n = n + 1
		o = o + -1
		goto O
	}
P:
	if u(x&255) < 26 {
		y = 1
		goto Q
	}
N:
	y = 0
Q:
	if y == 0 {
		goto R
	}
	if b != 4 {
		z = 1
		*I(p.Add(a, u(l0))) = z
		return z
	}
R:
	if -1 < b {
		A = b
		goto S
	}
	ah = Fn9478(m, l1)
	a = m.M
	A = ah
S:
	if A != 2 {
		goto i
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if u((ai&223+-91)&255) < 230 {
		goto i
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if u((aj+-48)&255) < 10 {
		C = 1
		goto T
	}
i:
	C = 0
T:
	if C == 0 {
		c = d
		goto a
	}
	*I(p.Add(a, u(l0))) = -1
	return 1
j:
	L = 1
	goto G
F:
	g = 0
U:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 1))))
	K = ao + -48
	if 9 < u(K&255) {
		goto V
	}
	if g != 2 {
		g = g + 1
		goto U
	}
V:
	if u(K&255) < 10 {
		goto j
	}
	goto h
E:
	f = 0
W:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 1))))
	H = an&-33 + -65
	if 25 < u(H&255) {
		goto X
	}
	J = 1
	if f != J {
		f = f + J
		goto W
	}
X:
	if 26 <= u(H&255) {
		goto h
	}
	goto j
C:
	if -1 < b {
		R = b
		goto Y
	}
	as = Fn9478(m, l1)
	a = m.M
	R = as
Y:
	if R != 2 {
		goto k
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if u((at&223+-91)&255) < 230 {
		goto k
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if u((au+-48)&255) < 10 {
		S = 1
		goto Z
	}
k:
	S = 0
Z:
	if S == 0 {
		c = d
		goto a
	}
	*I(p.Add(a, u(l0))) = -1
	return 1
f:
	Q = 1
	goto B
t:
	if -1 < b {
		k = b
		goto aa
	}
	az = Fn9478(m, l1)
	a = m.M
	k = az
aa:
	if k < 3 {
		goto l
	}
	if 8 < k {
		goto l
	}
	t = l1
	w = k + -1
ab:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	aa = 255
	ab = base.B2i32(u((Z+-48)&aa) < 10) | base.B2i32(u((Z&223+-65)&aa) < 26)
	if ab != 1 {
		goto ac
	}
	if w != 0 {
		t = t + 1
		w = w + -1
		goto ab
	}
ac:
	if ab != 0 {
		ac = 1
		goto ad
	}
l:
	ac = 0
ad:
	c = ac
	goto a
}
func Fn60289(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, d, e, c, f, j, k, l, n, o, q, r, s, t, w i
	var x i
	_, _, _, _ = j, o, s, w
	g = m.G0
	b = g - 16
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	if 95 <= u(l1+-32) {
		goto h
	}
j:
	if 90 < l1 {
		goto k
	}
	switch l1 + -36 {
	case 0, 2:
		goto b
	case 1:
		goto e
	default:
	}
	if l1 == 45 {
		goto b
	}
	if l1 != 58 {
		goto e
	}
b:
	r = 92
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 2))) = h(r)
	s = Fn60342(m, l0, b+12, 0, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
a:
	w = Fn60361(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
l:
	m.G0 = b + 16
	return
h:
	j = Fn60615(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	goto l
i:
	if l1 < 32 {
		goto d
	}
	d = 0
	if u(l1) < 127 {
		c = d
		goto f
	}
	if u(l1) < 160 {
		goto d
	}
	if u(l1) < 55296 {
		c = d
		goto f
	}
	e = 65534
	if l1&e == e {
		goto d
	}
	if u(l1) < 57344 {
		goto d
	}
	if u(l1+-64976) < 32 {
		c = 1
		goto f
	}
	c = base.B2i32(1114111 < u(l1))
f:
	f = c
m:
	if f == 0 {
		goto j
	}
	goto h
d:
	f = 1
	goto m
c:
	return
e:
	if l1 < 0 {
		goto a
	}
	if 255 < u(l1) {
		goto n
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 11207952, 1))))
	if l&4 != 0 {
		goto g
	}
	goto a
k:
	if u(l1+-91) < 4 {
		goto b
	}
	switch l1 + -123 {
	case 0, 2:
		goto b
	default:
		goto e
	}
g:
	n = 92
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 14, 2))) = h(n)
	o = Fn60342(m, l0, b+14, 0, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	goto a
n:
	if u(l1+-8234) < 4294967268 {
		goto a
	}
	if u(l1+-8208) < 24 {
		goto a
	}
	goto g
	goto g
}
func Fn60585(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, q, r, s, t, w, x, c, f, b, g, y, z, A, B, C i
	var D, E, F, G, h, K, L, N, O, k, P, d, l, n i
	var Q, o j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if e != q {
		c = e
		goto b
	}
	Q = *J(p.Add(a, v(u(l0))+16))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	t = m.T0[s].(func(*base.Module, i, j, i) i)(m, l0, Q, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto c
	}
	return -1
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+c<<1)), 0, 2))))
	if b&64512 == 55296 {
		goto d
	}
	return b
c:
	x = *I(p.Add(a, v(u(l0))+40))
	c = x
	goto b
a:
	return 0
d:
	g = c + 1
	y = *I(p.Add(a, v(u(l0))+44))
	if y <= g {
		goto e
	}
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+g<<1)), 0, 2))))
	d = z
f:
	if d&64512 == 56320 {
		goto g
	}
	l = b
h:
	n = l
i:
	return n
e:
	o = *J(p.Add(a, v(u(l0))+16))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	C = m.T0[B].(func(*base.Module, i, j, i) i)(m, l0, o, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		h = 0
		goto j
	}
	E = *I(p.Add(a, v(u(l0))+48))
	F = *I(p.Add(a, v(u(l0))+40))
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(E+F<<1)), 0, 2))))
	h = G
j:
	K = *I(p.Add(a, v(u(l0))+52))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	N = m.T0[L].(func(*base.Module, i, j, i) i)(m, l0, o, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = -1
	P = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, v(u(l0))+40)) = P + k
	if N == 0 {
		n = k
		goto i
	}
	d = h
	goto f
g:
	l = b<<10 + d + -56613888
	goto h
}
func Fn60700(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, w, x, d, h, l, b, y, e, n, z, A, B, C, o, D i
	var q, E, c, r, F, s i
	var f, G, H, K, g, L j
	t = 0
	w = m.G0
	*I(p.Add(a, base.MemoryEA(m, 0, 18527548, 4))) = t
	x = m.G0
	d = x - 32
	h = d + 16
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = f
	l = d + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = f
	G = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, base.MemoryEA(m, 18527524, 0, 8))) = G
	H = *J(p.Add(a, u(h)))
	*J(p.Add(a, base.MemoryEA(m, 18527532, 0, 8))) = H
	K = *J(p.Add(a, u(l)))
	*J(p.Add(a, base.MemoryEA(m, 18527540, 0, 8))) = K
	b = Fn9012(m, 44)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = 1065353216
	e = *I(p.Add(a, k[5]))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	A = *I(p.Add(a, v(u(n))+12))
	g = 0
	*J(p.Add(a, u(b))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = A
	*I(p.Add(a, v(u(b))+36)) = e
	*I(p.Add(a, v(u(b))+28)) = z
	*I(p.Add(a, v(u(b))+24)) = e
	Fn60678(m, b, 10)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	E = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18527552, 4)))
	*I(p.Add(a, k[69])) = b
	if c == E {
		goto c
	}
	r = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn60716(m, F)
	a = m.M
	s = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = r
	if s == r {
		goto d
	}
	Fn9058(m, s)
	a = m.M
d:
	Fn9018(m, c, 44)
	a = m.M
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = 25047
	*I(p.Add(a, v(u(l0))+252)) = 14887232
	*I(p.Add(a, v(u(l0))+192)) = 388
	*I(p.Add(a, v(u(l0))+84)) = 25048
	*J(p.Add(a, u(l0))) = 73014444032
	*I(p.Add(a, v(u(l0))+224)) = 25049
	return 0
a:
	return 0
b:
	C = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = w
	o = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn60716(m, D)
	a = m.M
	q = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = o
	if q == o {
		goto e
	}
	Fn9058(m, q)
	a = m.M
e:
	Fn9018(m, b, 44)
	a = m.M
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto a
}
func Fn60809(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, s, b, t, h, d, j, c, k, f, l, n, w, e, x, y i
	var z, o, q, A, r, C, D i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = l2
	g = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 4)))
	b = s + l2*480
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 1))))
	if t != 1 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4)))
	d = b + 116
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = d
	j = l0 + 52
	if h == d {
		goto d
	}
	c = h
	k = j
e:
	f = k + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if l != d {
		c = l
		k = f
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 4))) = f
	if c == d {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 384, 4)))
	if n == 0 {
		goto f
	}
	e = c + n
g:
	if e == 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 472, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, b, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e+y)), 0, 4)))
	*I(p.Add(a, v(u(l0))+4)) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 136, 4)))
	if q == 0 {
		goto h
	}
	base.MemoryCopy(m, l1, o, q)
h:
	*I(p.Add(a, v(u(l0))+36)) = 2
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = 16
	*J(p.Add(a, v(u(l0))+4)) = 0
	C = Fn60811(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	return C
a:
	A = m.G1
	r = 137
	*I(p.Add(a, base.MemoryEA(m, v(u(A+496)), 0, 4))) = r
	return r
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 4))) = j
	goto a
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = w
	goto g
b:
	return 0
}
func Fn61013(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var am, an, bq, z, b, ao, ap, aq, o, br, bs, bt, bu, bv, bw, q i
	var bx, ar, by, bz, as, at, G, au, g, r, J, K, L, N, O, bA i
	var bB, P, av, Q, R, s, A, C, S, aw, D, E, ax, ay, az, aA i
	var aB, aC, h, bC, aD, t, w, bD, bE, aE, bF, bG, aF, bH, bI, aG i
	var bJ, bK, aH, bL, j, l, aI, aJ, aK, aL, aM, x, y, bM, T, bN i
	var U, bO, V, bP, W, bQ, X, aN, aO, n, aP, aQ, aR, aS, aT, bR i
	var Y, aU, bS, aV, aW, bT, Z, aX, bU, aY, aZ, bV, aa, a0, bW, a1 i
	var a2, bX, ab, a3, bY, a4, a5, bZ, a6, ac, b0, a7, a8, ad, F, ae i
	var c, a9, af, b1, f, d, b2, e, ba, b3, b4, bb, b5, b6, bc, b7 i
	var b8, bd, b9, ca, be, cb, cc, bf, cd, ce, bg, bh, cf, cg, bi, bj i
	var ag, bk, ah, ai, aj, bl, ak, ch, ci, bm, bn, bo, al, cj, bp i
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 288, 4)))
	if an == 0 {
		return 0
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 424, 4)))
	z = bq
	b = l1
	ao = an
	ap = 0
c:
	aq = z + 2
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 2))))
	br = i(*H(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 2))))
	switch br + -4 {
	case 0:
		goto d
	default:
	case 4:
		goto e
	}
	at = o
	G = b
f:
	if G != 0 {
		goto g
	}
	au = 9359917
h:
	g = au
	r = at
i:
	if g != 0 {
		goto j
	}
	al = 0
k:
	cj = i(*H(p.Add(a, u(aq))))
	bp = ao + -1
	if bp != 0 {
		z = z + 32
		b = b + cj
		ao = bp
		ap = al
		goto c
	}
	return al
e:
	if u(o) < 257 {
		goto l
	}
	ar = 2
m:
	if 256 < u(o) {
		goto n
	}
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	as = by
o:
	g = b + ar
	r = as
	goto i
d:
	switch o + -9 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	default:
		q = 0
	}
a:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(b+o+-8)), 0, 4)))
	at = q
	G = bx
	goto f
s:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = bw
	goto a
r:
	bu = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	q = bu | bv<<16
	goto a
q:
	bt = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	q = bt
	goto a
p:
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	q = bs
	goto a
l:
	ar = 1
	goto m
n:
	bz = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	as = bz
	goto o
g:
	au = G
	goto h
j:
	J = ap ^ -1
	if u(r) < 23 {
		ad = g
		F = r
		ae = J
		goto t
	}
	if g&3 != 0 {
		goto u
	}
	s = g
	A = J
	C = r
b:
	S = base.I32_div_u_s(C, i(20))
	aw = S + -1
	if aw != 0 {
		goto v
	}
	D = 0
	n = s
	aP = A
	aQ = D
	aR = D
	aS = D
	aT = D
w:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Y = bR ^ aP
	aU = 4
x:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(Y&255<<2)), 14736624, 4)))
	aV = bS ^ i(u(Y)>>8)
	aW = aU + -1
	if aW != 0 {
		Y = aV
		aU = aW
		goto x
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Z = aR ^ bT ^ aV
	aX = 4
y:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(Z&255<<2)), 14736624, 4)))
	aY = bU ^ i(u(Z)>>8)
	aZ = aX + -1
	if aZ != 0 {
		Z = aY
		aX = aZ
		goto y
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	aa = aQ ^ bV ^ aY
	a0 = 4
z:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(aa&255<<2)), 14736624, 4)))
	a1 = bW ^ i(u(aa)>>8)
	a2 = a0 + -1
	if a2 != 0 {
		aa = a1
		a0 = a2
		goto z
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	ab = aS ^ bX ^ a1
	a3 = 4
A:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(ab&255<<2)), 14736624, 4)))
	a4 = bY ^ i(u(ab)>>8)
	a5 = a3 + -1
	if a5 != 0 {
		ab = a4
		a3 = a5
		goto A
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	a6 = 4
	ac = aT ^ bZ ^ a4
B:
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(ac&255<<2)), 14736624, 4)))
	a7 = b0 ^ i(u(ac)>>8)
	a8 = a6 + -1
	if a8 != 0 {
		a6 = a8
		ac = a7
		goto B
	}
	ad = n + 20
	F = S*-20 + C
	ae = a7
t:
	if u(F) < 8 {
		bk = ad
		ah = F
		ai = ae
		goto C
	}
	c = ad
	a9 = F
	af = ae
D:
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	f = 255
	d = 2
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u((b1^af)&f<<(uint(d)%32))), 14736624, 4)))
	e = 8
	ba = b2 ^ i(u(af)>>(uint(e)%32))
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+1)), 0, 1))))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u((b3^ba)&f<<(uint(d)%32))), 14736624, 4)))
	bb = i(u(ba)>>(uint(e)%32)) ^ b4
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 1))))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u((b5^bb)&f<<(uint(d)%32))), 14736624, 4)))
	bc = i(u(bb)>>(uint(e)%32)) ^ b6
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+3)), 0, 1))))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u((b7^bc)&f<<(uint(d)%32))), 14736624, 4)))
	bd = i(u(bc)>>(uint(e)%32)) ^ b8
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u((b9^bd)&f<<(uint(d)%32))), 14736624, 4)))
	be = i(u(bd)>>(uint(e)%32)) ^ ca
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+5)), 0, 1))))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u((cb^be)&f<<(uint(d)%32))), 14736624, 4)))
	bf = i(u(be)>>(uint(e)%32)) ^ cc
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+6)), 0, 1))))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u((cd^bf)&f<<(uint(d)%32))), 14736624, 4)))
	bg = i(u(bf)>>(uint(e)%32)) ^ ce
	bh = 7
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+bh)), 0, 1))))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u((cf^bg)&f<<(uint(d)%32))), 14736624, 4)))
	bi = i(u(bg)>>(uint(e)%32)) ^ cg
	bj = c + e
	ag = a9 + -8
	if u(bh) < u(ag) {
		c = bj
		a9 = ag
		af = bi
		goto D
	}
	bk = bj
	ah = ag
	ai = bi
C:
	if ah == 0 {
		bo = ai
		goto E
	}
	aj = bk
	bl = ah
	ak = ai
F:
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u((ch^ak)&255<<2)), 14736624, 4)))
	bm = ci ^ i(u(ak)>>8)
	bn = bl + -1
	if bn != 0 {
		aj = aj + 1
		bl = bn
		ak = bm
		goto F
	}
	bo = bm
E:
	al = bo ^ -1
	goto k
u:
	K = g + 1
	L = g
	N = r
	O = J
G:
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u((bA^O)&255<<2)), 14736624, 4)))
	P = bB ^ i(u(O)>>8)
	av = 1
	Q = L + av
	R = N + -1
	if N == av {
		s = Q
		A = P
		C = R
		goto b
	}
	if K&3 != 0 {
		K = K + 1
		L = Q
		N = R
		O = P
		goto G
	}
	s = Q
	A = P
	C = R
	goto b
v:
	E = 0
	ax = A
	ay = E
	az = aw
	aA = E
	aB = E
	aC = E
	h = s
H:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	aD = bC ^ aC
	t = 255
	w = 2
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(aD&t<<(uint(w)%32))), 14737648, 4)))
	bE = *I(p.Add(a, v(u(h))+12))
	aE = bE ^ aB
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(aE&t<<(uint(w)%32))), 14737648, 4)))
	bG = *I(p.Add(a, v(u(h))+8))
	aF = bG ^ ay
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(aF&t<<(uint(w)%32))), 14737648, 4)))
	bI = *I(p.Add(a, v(u(h))+4))
	aG = bI ^ aA
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(aG&t<<(uint(w)%32))), 14737648, 4)))
	bK = *I(p.Add(a, u(h)))
	aH = bK ^ ax
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(aH&t<<(uint(w)%32))), 14737648, 4)))
	j = 0
	l = 8
	aI = bL
	aJ = bH
	aK = bJ
	aL = bF
	aM = bD
I:
	x = 255
	y = 2
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(j+i(u(aD)>>(uint(l)%32))&x<<(uint(y)%32)+i(k[70]))), 0, 4)))
	T = bM ^ aM
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(j+i(u(aE)>>(uint(l)%32))&x<<(uint(y)%32)+i(k[70]))), 0, 4)))
	U = bN ^ aL
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(j+i(u(aF)>>(uint(l)%32))&x<<(uint(y)%32)+i(k[70]))), 0, 4)))
	V = bO ^ aJ
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(j+i(u(aG)>>(uint(l)%32))&x<<(uint(y)%32)+i(k[70]))), 0, 4)))
	W = bP ^ aK
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(j+i(u(aH)>>(uint(l)%32))&x<<(uint(y)%32)+i(k[70]))), 0, 4)))
	X = bQ ^ aI
	aN = j + 1024
	if aN != 3072 {
		j = aN
		l = l + 8
		aI = X
		aJ = V
		aK = W
		aL = U
		aM = T
		goto I
	}
	aO = az + -1
	if aO != 0 {
		ax = X
		ay = V
		az = aO
		aA = W
		aB = U
		aC = T
		h = h + 20
		goto H
	}
	n = s + S*20 + -20
	aP = X
	aQ = V
	aR = W
	aS = U
	aT = T
	goto w
}
func Fn61112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var U, V, W, w, aK, l, X, Y, Z, aa, ab, g, x, ac, ad, n i
	var aL, ae, aM, y, aN, o, af, ag, ah, ai, aO, aj, ak, h, al, am i
	var an, ao, ap, z, aP, q, r, aQ, k, aR, aS, aT, aU, aV, aq, ar i
	var A, C, as, at, D, au, av, E, s, t, aW, aX, aY, aw, ax, F i
	var c, G, d, ay, J, az, K, aA, L, aB, N, aC, aD, O, aE, aF i
	var P, aG, Q, aH, aI, R, e, f, S, aJ i
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if U == 0 {
		goto e
	}
	V = *I(p.Add(a, u(l1)))
	W = U + -1
	g = W
	x = V
	ac = V & (i(1) << (uint(W) % 32))
f:
	*I(p.Add(a, v(u(l1))+4)) = g
	if ac == 0 {
		goto g
	}
	ad = l3 - l2
	if ad == 0 {
		goto b
	}
	base.MemoryFill(m, l2, i(32), ad)
	return
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(w) < u(aK) {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
	aa = 0
i:
	*I(p.Add(a, u(l1))) = aa
	ab = *I(p.Add(a, u(l1)))
	g = 31
	x = ab
	ac = ab & -2147483648
	goto f
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, v(u(l1))+8)) = w + 4
	X = 24
	Y = 65280
	Z = 8
	aa = l<<(uint(X)%32) | l&Y<<(uint(Z)%32) | (i(u(l)>>(uint(Z)%32))&Y | i(u(l)>>(uint(X)%32)))
	goto i
b:
	return
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if u(g) < u(n) {
		goto j
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2)), 11538256, 4)))
	ae = g - n
	h = aL & i(u(x)>>(uint(ae)%32))
	al = ae
k:
	*I(p.Add(a, v(u(l1))+4)) = al
	am = l2 + h
	if u(am) <= u(l3) {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
	return
j:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(g<<2)), 11538256, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(y) < u(aN) {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
	ai = 0
n:
	*I(p.Add(a, u(l1))) = ai
	aO = *I(p.Add(a, u(l1)))
	aj = n - g
	ak = 32 - aj
	h = i(j(i(u(aO)>>(uint(ak)%32))) | j(aM&x<<(uint(aj)%32)))
	al = ak
	goto k
m:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, v(u(l1))+8)) = y + 4
	af = 24
	ag = 65280
	ah = 8
	ai = o<<(uint(af)%32) | o&ag<<(uint(ah)%32) | (i(u(o)>>(uint(ah)%32))&ag | i(u(o)>>(uint(af)%32)))
	goto n
l:
	an = 0 - h
	if am == l3 {
		goto c
	}
	ao = -1
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	aP = *I(p.Add(a, v(u(l1))+4))
	q = l2
	r = aP
o:
	if u(r) < u(z) {
		goto p
	}
	aQ = *I(p.Add(a, u(l1)))
	A = r
	C = aQ
q:
	as = *I(p.Add(a, u(ap)))
	at = A - z
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(as+i(u(C)>>(uint(at)%32))&i(j(ao<<(uint(z)%32))^j(ao))<<1)), 0, 2))))
	au = base.I32_extend16_s(D)
	if -1 < au {
		goto r
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(au)
	S = A - i(u(D)>>8)&31
s:
	aJ = q + 1
	if aJ != l3+an {
		q = aJ
		r = S
		goto o
	}
	*I(p.Add(a, v(u(l1))+4)) = S
c:
	if h == 0 {
		goto b
	}
	base.MemoryFill(m, l3+an, i(32), h)
	goto b
p:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if !(u(k) <= u(aR+1)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
		goto c
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))))
	aU = i(*B(p.Add(a, v(u(k))+1)))
	*I(p.Add(a, v(u(l1))+8)) = k + 3
	aV = *I(p.Add(a, u(l1)))
	aq = 24
	ar = aT | aV<<(uint(aq)%32) | aU<<8 | aS<<16
	*I(p.Add(a, u(l1))) = ar
	A = r + aq
	C = ar
	goto q
r:
	av = as + D<<1
	E = C
	s = at
t:
	if u(s) <= 7 {
		goto u
	}
	F = E
	c = s
v:
	G = c + -8
	d = i(u(F) >> (uint(G) % 32))
	ay = av + i(u(d)>>6)&2
	J = i(*T(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 2))))
	if -1 < J {
		goto w
	}
	e = J
	f = c + -1
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(e)
	S = f
	goto s
d:
	e = R
	f = G
	goto a
u:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 1, 1))))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 2, 1))))
	*I(p.Add(a, v(u(l1))+8)) = t + 3
	aw = 24
	ax = aX<<8 | (aY | E<<(uint(aw)%32)) | aW<<16
	*I(p.Add(a, u(l1))) = ax
	F = ax
	c = s | aw
	goto v
w:
	az = ay + J<<1 + i(u(d)>>5)&2
	K = i(*T(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 2))))
	if !(-1 < K) {
		e = K
		f = c + -2
		goto a
	}
	aA = az + K<<1 + i(u(d)>>4)&2
	L = i(*T(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 2))))
	if !(-1 < L) {
		e = L
		f = c + -3
		goto a
	}
	aB = aA + L<<1 + i(u(d)>>3)&2
	N = i(*T(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 2))))
	if !(-1 < N) {
		e = N
		f = c + -4
		goto a
	}
	aC = 2
	aD = aB + N<<1 + i(u(d)>>(uint(aC)%32))&aC
	O = i(*T(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 2))))
	if !(-1 < O) {
		e = O
		f = c + -5
		goto a
	}
	aE = 1
	aF = aD + O<<(uint(aE)%32) + i(u(d)>>(uint(aE)%32))&2
	P = i(*T(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 2))))
	if !(-1 < P) {
		e = P
		f = c + -6
		goto a
	}
	aG = aF + P<<1 + d&2
	Q = i(*T(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 2))))
	if !(-1 < Q) {
		e = Q
		f = c + -7
		goto a
	}
	aH = 1
	aI = aG + Q<<(uint(aH)%32) + d<<(uint(aH)%32)&2
	R = i(*T(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 2))))
	if R < 0 {
		goto d
	}
	av = aI + R<<1
	E = F
	s = G
	goto t
	goto d
}
func Fn61154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var t, x, e, w, y, z, A, f, j, C, g, D, k, l, n, c i
	var E, h, F, G, o, d, q, J, K, L, r, s i
	_ = G
	t = 0
	x = m.G0
	e = x - 16
	m.G0 = e
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 14, 2))))
	if -1 < w {
		f = t
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 300, 4)))
	f = A
b:
	j = l2 + f + 2
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	g = f + y
	D = base.I32_div_u_s(w&255<<8&32512-f+C+-2, g)
	k = D + -1
	if k == 0 {
		q = t
		goto c
	}
	l = 0
	n = k
d:
	c = base.I32_div_s(n+l, i(2))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	h = Fn55796(m, E, j+c*g, l3, l4, l5, e+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = base.B2i32(-1 < h)
	if -1 < h {
		goto e
	}
	o = c + 1
f:
	if -1 < h {
		goto g
	}
	d = n
h:
	if o != d {
		l = o
		n = d
		goto d
	}
	if c == d {
		r = h
		s = c
		goto i
	}
	q = d
c:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	K = Fn55796(m, J, j+q*g, l3, l4, l5, e+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = K
	s = q
i:
	*B(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 1))) = b(base.B2i32(s == k))
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = j + (i(u(r)>>31)+s)*g
	m.G0 = e + 16
	return r
a:
	return 0
e:
	o = l
	goto f
g:
	d = c
	goto h
}
func Fn61406(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, t, d, g, h, j, k, c, e, f, l, w, x i
	var y, n, o i
	q = m.G0
	b = q - 144
	m.G0 = b
	r = Fn61399(m, 14892564, l0, b+16, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691457, 1))))
	if t&1 != 0 {
		goto d
	}
c:
	if l2 < 1 {
		goto b
	}
	d = l1
	g = l2 + 1
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 0
	h = g + -1
	if 1 < u(h) {
		d = d + 16
		g = h
		goto e
	}
b:
	m.G0 = b + 144
	return
d:
	if l2 < 1 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	k = l2 + 1
	c = l1
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	f = Fn9478(m, e)
	a = m.M
	l = f + j
	if 128 < u(l) {
		goto g
	}
	if f == 0 {
		goto h
	}
	base.MemoryCopy(m, b+16+j, e, f)
h:
	w = Fn61948(m, b+16, l, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = w
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = n
	o = k + -1
	if 1 < o {
		k = o
		c = c + 16
		goto f
	}
	goto b
a:
	return
g:
	*I(p.Add(a, u(b))) = e
	Fn61771(m, 1861272, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = 0
	goto i
}
func Fn61596(m *base.Module, l0 int32, l1 int32) {
	var l, n, c, d, a, o, q, r, s, t, v, e, f, b, w, x i
	var y, z, A, B, g, C, D, E, h, F, G, H, j, I, J, K i
	var k, L, N, O i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = o, q, r, s, t, v, w, x, y, z, A, B, C, D, F, G
	_, _, _, _ = I, J, L, N
	l = base.AtomicLoad32_8u(m, l0, i(0))
	if l != 1 {
	} else {
		n = 1
		base.AtomicStore32_8(m, l1, i(0), n)
		c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(4), 4)))))
		d = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(8), 4)))))
		if u(d) < u(c) {
			a = d
		} else {
			a = c
		}
		if a == 0 {
		} else {
			o = 4
			q = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(a)))
			r = 8
			s = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(8), 4))), base.Ui32(a)))
			t = i(base.AtomicRmwSubU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(a)))
			v = i(base.AtomicRmwSubU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(8), 4))), base.Ui32(a)))
		}
		e = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(12), 4)))))
		f = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(16), 4)))))
		if u(f) < u(e) {
			b = f
		} else {
			b = e
		}
		if b == 0 {
		} else {
			w = 12
			x = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(12), 4))), base.Ui32(b)))
			y = 16
			z = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(16), 4))), base.Ui32(b)))
			A = i(base.AtomicRmwSubU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(12), 4))), base.Ui32(b)))
			B = i(base.AtomicRmwSubU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(16), 4))), base.Ui32(b)))
		}
		g = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(20), 4)))))
		if g == 0 {
		} else {
			C = 20
			D = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(20), 4))), base.Ui32(g)))
			E = 0
			atomic.StoreUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(20), 4))), u(E))
		}
		h = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(24), 4)))))
		if h == 0 {
		} else {
			F = 24
			G = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(24), 4))), base.Ui32(h)))
			H = 0
			atomic.StoreUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(24), 4))), u(H))
		}
		j = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(28), 4)))))
		if j == 0 {
		} else {
			I = 28
			J = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(28), 4))), base.Ui32(j)))
			K = 0
			atomic.StoreUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(28), 4))), u(K))
		}
		k = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(32), 4)))))
		if k == 0 {
		} else {
			L = 32
			N = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(32), 4))), base.Ui32(k)))
			O = 0
			atomic.StoreUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(32), 4))), u(O))
		}
	}
	return
}
func Fn62312(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, l, n, o, q, c, r, d, e, s, t, w, x, f, y, g j
	var h, z, A, B, C, i, D, k j
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 8)))
	if b == 0 {
	} else {
		l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		*J(p.Add(a, v(u(l0))+8)) = l + b
		n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 8)))
		*J(p.Add(a, v(u(l0))+16)) = n + o
		q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 200, 8)))
		if v(q) <= v(c) {
		} else {
			*J(p.Add(a, v(u(l0))+24)) = c
		}
		r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
		d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 208, 8)))
		if v(d) <= v(r) {
		} else {
			*J(p.Add(a, v(u(l0))+32)) = d
		}
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 224, 8)))
	if e == 0 {
	} else {
		s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		*J(p.Add(a, v(u(l0))+8)) = s + e
		t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 8)))
		*J(p.Add(a, v(u(l0))+16)) = t + w
		x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 240, 8)))
		if v(x) <= v(f) {
		} else {
			*J(p.Add(a, v(u(l0))+24)) = f
		}
		y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
		g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 248, 8)))
		if v(g) <= v(y) {
		} else {
			*J(p.Add(a, v(u(l0))+32)) = g
		}
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 8)))
	if h == 0 {
	} else {
		z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		*J(p.Add(a, v(u(l0))+8)) = z + h
		A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		B = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 272, 8)))
		*J(p.Add(a, v(u(l0))+16)) = A + B
		C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		i = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 280, 8)))
		if v(C) <= v(i) {
		} else {
			*J(p.Add(a, v(u(l0))+24)) = i
		}
		D = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
		k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 288, 8)))
		if v(k) <= v(D) {
		} else {
			*J(p.Add(a, v(u(l0))+32)) = k
		}
	}
	return
}
func Fn62313(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, l, n, o, q, c, r, d, e, s, t, w, x, f, y, g j
	var h, z, A, B, C, i, D, k j
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 8)))
	if b == 0 {
	} else {
		l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		*J(p.Add(a, v(u(l0))+8)) = l + b
		n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 8)))
		*J(p.Add(a, v(u(l0))+16)) = n + o
		q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 8)))
		if v(q) <= v(c) {
		} else {
			*J(p.Add(a, v(u(l0))+24)) = c
		}
		r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
		d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 200, 8)))
		if v(d) <= v(r) {
		} else {
			*J(p.Add(a, v(u(l0))+32)) = d
		}
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 216, 8)))
	if e == 0 {
	} else {
		s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		*J(p.Add(a, v(u(l0))+8)) = s + e
		t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 224, 8)))
		*J(p.Add(a, v(u(l0))+16)) = t + w
		x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 8)))
		if v(x) <= v(f) {
		} else {
			*J(p.Add(a, v(u(l0))+24)) = f
		}
		y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
		g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 240, 8)))
		if v(g) <= v(y) {
		} else {
			*J(p.Add(a, v(u(l0))+32)) = g
		}
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 256, 8)))
	if h == 0 {
	} else {
		z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		*J(p.Add(a, v(u(l0))+8)) = z + h
		A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		B = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 8)))
		*J(p.Add(a, v(u(l0))+16)) = A + B
		C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		i = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 272, 8)))
		if v(C) <= v(i) {
		} else {
			*J(p.Add(a, v(u(l0))+24)) = i
		}
		D = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
		k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 280, 8)))
		if v(k) <= v(D) {
		} else {
			*J(p.Add(a, v(u(l0))+32)) = k
		}
	}
	return
}
func Fn62622(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, f, g, h, c, o, q, k, r, l, s, e i
	var d, t, w, x, y j
	n = m.G0
	b = n - 48
	m.G0 = b
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
	g = l0 + 24
	h = l1 + 440
	if g == h {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 696, 4)))
		if 254 < u(c+-1) {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 4))) = 0
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 4))) = c
			if c == 0 {
			} else {
				base.MemoryCopy(m, g, h, c)
			}
		}
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l2
	*I(p.Add(a, u(b))) = 11545228
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = d
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18700820, 4)))
	*I(p.Add(a, v(u(b))+4)) = q
	k = 1
	Fn62234(m, l1, k, k, o, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return 0
	}
	l = 134
	if f&3 != 2 {
		e = l
	} else {
		s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
		if f != s {
			e = l
		} else {
			t = *J(p.Add(a, v(u(b))+16))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 8))) = t
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 4))) = l2
			w = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
			*J(p.Add(a, v(u(l0))+296)) = w
			x = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 8))) = x
			y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 8))) = y
			e = 0
		}
	}
	m.G0 = b + 48
	return e
}
func Fn62654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, f, g, h, c, o, q, k, r, l, s, e i
	var d, t, w, x, y j
	n = m.G0
	b = n - 48
	m.G0 = b
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
	g = l0 + 24
	h = l1 + 440
	if g == h {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
		if 95 < u(c+-1) {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))) = 0
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))) = c
			if c == 0 {
			} else {
				base.MemoryCopy(m, g, h, c)
			}
		}
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l2
	*I(p.Add(a, u(b))) = 11545228
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = d
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18700820, 4)))
	*I(p.Add(a, v(u(b))+4)) = q
	k = 1
	Fn62235(m, l1, k, k, o, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return 0
	}
	l = 134
	if f&3 != 2 {
		e = l
	} else {
		s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
		if f != s {
			e = l
		} else {
			t = *J(p.Add(a, v(u(b))+16))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = t
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))) = l2
			w = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
			*J(p.Add(a, v(u(l0))+136)) = w
			x = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8))) = x
			y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8))) = y
			e = 0
		}
	}
	m.G0 = b + 48
	return e
}
func Fn62716(m *base.Module, l0 int32) int32 {
	var n u
	a := m.M
	var b, o, q, c, d, g, r, s, h, t, e, w, x, j, k, y i
	var f, z, A, B, C, D, l, E i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 4)))
	*I(p.Add(a, v(u(l0))+432)) = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 444, 4)))
	*I(p.Add(a, v(u(l0))+436)) = o
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18540964), 4)))))
	if u(q) <= u(b) {
		goto a
	}
	c = b
c:
	n++
	if n&4095 == 0 {
		base.SpinRelax()
	}
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(c)>>5)&134217724, i(18541104), 4)))))
	if d == 0 {
		goto a
	}
	g = c & 127
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(r) <= u(g) {
		goto a
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	h = s + g*896
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(436), 4)))))
	if t&3 != 2 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+436))
	if e == 0 {
		goto b
	}
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701404), 4)))))
	if u(w) < u(e) {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18701340, 4)))
	j = x + e<<8 + -256
	if j != 0 {
		goto d
	}
b:
	k = 1
	*I(p.Add(a, v(u(l0))+436)) = k
	y = *I(p.Add(a, v(u(l0))+432))
	f = y + k
	*I(p.Add(a, v(u(l0))+432)) = f
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18540964), 4)))))
	if !(u(z) <= u(f)) {
		c = f
		goto c
	}
a:
	l = 1
	*I(p.Add(a, v(u(l0))+436)) = l
	E = *I(p.Add(a, v(u(l0))+432))
	*I(p.Add(a, v(u(l0))+432)) = E + l
	return 137
d:
	A = *I(p.Add(a, v(u(l0))+432))
	*I(p.Add(a, v(u(l0))+440)) = A
	B = *I(p.Add(a, v(u(l0))+436))
	*I(p.Add(a, v(u(l0))+444)) = B + 1
	C = Fn62717(m, l0, h, j)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return C
	}
	return 0
}
func Fn62733(m *base.Module, l0 int32) int32 {
	var n u
	a := m.M
	var b, o, q, c, d, g, r, s, h, t, e, w, x, j, k, y i
	var f, z, A, B, C, D, l, E i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4)))
	*I(p.Add(a, v(u(l0))+336)) = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 348, 4)))
	*I(p.Add(a, v(u(l0))+340)) = o
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542348), 4)))))
	if u(q) <= u(b) {
		goto a
	}
	c = b
c:
	n++
	if n&4095 == 0 {
		base.SpinRelax()
	}
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(c)>>5)&134217724, i(18542488), 4)))))
	if d == 0 {
		goto a
	}
	g = c & 127
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(r) <= u(g) {
		goto a
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	h = s + g*768
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(436), 4)))))
	if t&3 != 2 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+340))
	if e == 0 {
		goto b
	}
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701404), 4)))))
	if u(w) < u(e) {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18701340, 4)))
	j = x + e<<8 + -256
	if j != 0 {
		goto d
	}
b:
	k = 1
	*I(p.Add(a, v(u(l0))+340)) = k
	y = *I(p.Add(a, v(u(l0))+336))
	f = y + k
	*I(p.Add(a, v(u(l0))+336)) = f
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542348), 4)))))
	if !(u(z) <= u(f)) {
		c = f
		goto c
	}
a:
	l = 1
	*I(p.Add(a, v(u(l0))+340)) = l
	E = *I(p.Add(a, v(u(l0))+336))
	*I(p.Add(a, v(u(l0))+336)) = E + l
	return 137
d:
	A = *I(p.Add(a, v(u(l0))+336))
	*I(p.Add(a, v(u(l0))+344)) = A
	B = *I(p.Add(a, v(u(l0))+340))
	*I(p.Add(a, v(u(l0))+348)) = B + 1
	C = Fn62734(m, l0, h, j)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return C
	}
	return 0
}
func Fn62763(m *base.Module, l0 int32) int32 {
	var n u
	a := m.M
	var b, o, q, c, d, g, r, s, h, t, e, w, x, j, k, y i
	var f, z, A, B, C, D, l, E i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	*I(p.Add(a, v(u(l0))+176)) = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	*I(p.Add(a, v(u(l0))+180)) = o
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541656), 4)))))
	if u(q) <= u(b) {
		goto a
	}
	c = b
c:
	n++
	if n&4095 == 0 {
		base.SpinRelax()
	}
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(c)>>5)&134217724, i(18541796), 4)))))
	if d == 0 {
		goto a
	}
	g = c & 127
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(r) <= u(g) {
		goto a
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	h = s + g*576
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(436), 4)))))
	if t&3 != 2 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+180))
	if e == 0 {
		goto b
	}
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701404), 4)))))
	if u(w) < u(e) {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18701340, 4)))
	j = x + e<<8 + -256
	if j != 0 {
		goto d
	}
b:
	k = 1
	*I(p.Add(a, v(u(l0))+180)) = k
	y = *I(p.Add(a, v(u(l0))+176))
	f = y + k
	*I(p.Add(a, v(u(l0))+176)) = f
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541656), 4)))))
	if !(u(z) <= u(f)) {
		c = f
		goto c
	}
a:
	l = 1
	*I(p.Add(a, v(u(l0))+180)) = l
	E = *I(p.Add(a, v(u(l0))+176))
	*I(p.Add(a, v(u(l0))+176)) = E + l
	return 137
d:
	A = *I(p.Add(a, v(u(l0))+176))
	*I(p.Add(a, v(u(l0))+184)) = A
	B = *I(p.Add(a, v(u(l0))+180))
	*I(p.Add(a, v(u(l0))+188)) = B + 1
	C = Fn62764(m, l0, h, j)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return C
	}
	return 0
}
func Fn62826(m *base.Module, l0 int32) int32 {
	var n u
	a := m.M
	var b, o, q, c, d, g, r, s, h, t, e, w, x, j, k, y i
	var f, z, A, B, C, D, l, E i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 624, 4)))
	*I(p.Add(a, v(u(l0))+616)) = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 628, 4)))
	*I(p.Add(a, v(u(l0))+620)) = o
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18540964), 4)))))
	if u(q) <= u(b) {
		goto a
	}
	c = b
c:
	n++
	if n&4095 == 0 {
		base.SpinRelax()
	}
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(c)>>5)&134217724, i(18541104), 4)))))
	if d == 0 {
		goto a
	}
	g = c & 127
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(r) <= u(g) {
		goto a
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	h = s + g*896
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(436), 4)))))
	if t&3 != 2 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+620))
	if e == 0 {
		goto b
	}
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701412), 4)))))
	if u(w) < u(e) {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18701344, 4)))
	j = x + e*192 + -192
	if j != 0 {
		goto d
	}
b:
	k = 1
	*I(p.Add(a, v(u(l0))+620)) = k
	y = *I(p.Add(a, v(u(l0))+616))
	f = y + k
	*I(p.Add(a, v(u(l0))+616)) = f
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18540964), 4)))))
	if !(u(z) <= u(f)) {
		c = f
		goto c
	}
a:
	l = 1
	*I(p.Add(a, v(u(l0))+620)) = l
	E = *I(p.Add(a, v(u(l0))+616))
	*I(p.Add(a, v(u(l0))+616)) = E + l
	return 137
d:
	A = *I(p.Add(a, v(u(l0))+616))
	*I(p.Add(a, v(u(l0))+624)) = A
	B = *I(p.Add(a, v(u(l0))+620))
	*I(p.Add(a, v(u(l0))+628)) = B + 1
	C = Fn62827(m, l0, h, j)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return C
	}
	return 0
}
func Fn62843(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, c, o, e, q, r, s, b, d, f i
	var g j
	k = m.G0
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = *I(p.Add(a, v(u(c))+4))
	if u(o-e) < 15760 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = e + 15760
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
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 372, 4))) = d
	*I(p.Add(a, v(u(b))+40)) = 930948
	*I(p.Add(a, u(b))) = 11554040
	f = 1
	*H(p.Add(a, v(u(b))+48)) = h(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 15752, 4))) = d
	*I(p.Add(a, v(u(b))+380)) = 770143
	*I(p.Add(a, v(u(b))+36)) = 11553360
	*H(p.Add(a, v(u(b))+388)) = h(f)
	*I(p.Add(a, v(u(b))+376)) = 11553412
	*I(p.Add(a, v(u(b))+20)) = b + 376
	*I(p.Add(a, v(u(b))+16)) = b + 36
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 624, 4))) = b
	return 0
a:
	q = Fn52150(m, c, 15760)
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
func Fn62857(m *base.Module, l0 int32) int32 {
	var n u
	a := m.M
	var b, o, q, c, d, g, r, s, h, t, e, w, x, j, k, y i
	var f, z, A, B, C, D, l, E i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 4)))
	*I(p.Add(a, v(u(l0))+520)) = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4)))
	*I(p.Add(a, v(u(l0))+524)) = o
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542348), 4)))))
	if u(q) <= u(b) {
		goto a
	}
	c = b
c:
	n++
	if n&4095 == 0 {
		base.SpinRelax()
	}
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(c)>>5)&134217724, i(18542488), 4)))))
	if d == 0 {
		goto a
	}
	g = c & 127
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(r) <= u(g) {
		goto a
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	h = s + g*768
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(436), 4)))))
	if t&3 != 2 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+524))
	if e == 0 {
		goto b
	}
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701412), 4)))))
	if u(w) < u(e) {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18701344, 4)))
	j = x + e*192 + -192
	if j != 0 {
		goto d
	}
b:
	k = 1
	*I(p.Add(a, v(u(l0))+524)) = k
	y = *I(p.Add(a, v(u(l0))+520))
	f = y + k
	*I(p.Add(a, v(u(l0))+520)) = f
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542348), 4)))))
	if !(u(z) <= u(f)) {
		c = f
		goto c
	}
a:
	l = 1
	*I(p.Add(a, v(u(l0))+524)) = l
	E = *I(p.Add(a, v(u(l0))+520))
	*I(p.Add(a, v(u(l0))+520)) = E + l
	return 137
d:
	A = *I(p.Add(a, v(u(l0))+520))
	*I(p.Add(a, v(u(l0))+528)) = A
	B = *I(p.Add(a, v(u(l0))+524))
	*I(p.Add(a, v(u(l0))+532)) = B + 1
	C = Fn62858(m, l0, h, j)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return C
	}
	return 0
}
func Fn62885(m *base.Module, l0 int32) int32 {
	var n u
	a := m.M
	var b, o, q, c, d, g, r, s, h, t, e, w, x, j, k, y i
	var f, z, A, B, C, l, D i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4)))
	*I(p.Add(a, v(u(l0))+264)) = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4)))
	*I(p.Add(a, v(u(l0))+268)) = o
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if u(q) <= u(b) {
		goto a
	}
	c = b
d:
	n++
	if n&4095 == 0 {
		base.SpinRelax()
	}
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(c)>>6)&67108860, i(18574988), 4)))))
	if d == 0 {
		goto a
	}
	g = c & 255
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(r) <= u(g) {
		goto a
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	h = s + g*3904
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(464), 4)))))
	if t&3 != 2 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+268))
	if e == 0 {
		goto b
	}
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701412), 4)))))
	if u(w) < u(e) {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18701344, 4)))
	j = x + e*192 + -192
	if j != 0 {
		goto c
	}
b:
	k = 1
	*I(p.Add(a, v(u(l0))+268)) = k
	y = *I(p.Add(a, v(u(l0))+264))
	f = y + k
	*I(p.Add(a, v(u(l0))+264)) = f
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if !(u(z) <= u(f)) {
		c = f
		goto d
	}
a:
	l = 1
	*I(p.Add(a, v(u(l0))+268)) = l
	D = *I(p.Add(a, v(u(l0))+264))
	*I(p.Add(a, v(u(l0))+264)) = D + l
	return 137
c:
	A = *I(p.Add(a, v(u(l0))+264))
	*I(p.Add(a, v(u(l0))+272)) = A
	B = *I(p.Add(a, v(u(l0))+268))
	*I(p.Add(a, v(u(l0))+276)) = B + 1
	C = Fn62886(m, l0, h, j)
	a = m.M
	return C
	goto c
}
func Fn62901(m *base.Module, l0 int32) int32 {
	var n u
	a := m.M
	var b, o, q, c, d, g, r, s, h, t, e, w, x, j, k, y i
	var f, z, A, B, C, D, l, E i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 368, 4)))
	*I(p.Add(a, v(u(l0))+360)) = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 4)))
	*I(p.Add(a, v(u(l0))+364)) = o
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541656), 4)))))
	if u(q) <= u(b) {
		goto a
	}
	c = b
c:
	n++
	if n&4095 == 0 {
		base.SpinRelax()
	}
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(c)>>5)&134217724, i(18541796), 4)))))
	if d == 0 {
		goto a
	}
	g = c & 127
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(r) <= u(g) {
		goto a
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	h = s + g*576
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(436), 4)))))
	if t&3 != 2 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+364))
	if e == 0 {
		goto b
	}
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701412), 4)))))
	if u(w) < u(e) {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18701344, 4)))
	j = x + e*192 + -192
	if j != 0 {
		goto d
	}
b:
	k = 1
	*I(p.Add(a, v(u(l0))+364)) = k
	y = *I(p.Add(a, v(u(l0))+360))
	f = y + k
	*I(p.Add(a, v(u(l0))+360)) = f
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541656), 4)))))
	if !(u(z) <= u(f)) {
		c = f
		goto c
	}
a:
	l = 1
	*I(p.Add(a, v(u(l0))+364)) = l
	E = *I(p.Add(a, v(u(l0))+360))
	*I(p.Add(a, v(u(l0))+360)) = E + l
	return 137
d:
	A = *I(p.Add(a, v(u(l0))+360))
	*I(p.Add(a, v(u(l0))+368)) = A
	B = *I(p.Add(a, v(u(l0))+364))
	*I(p.Add(a, v(u(l0))+372)) = B + 1
	C = Fn62902(m, l0, h, j)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return C
	}
	return 0
}
func Fn63436(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, f, g, h, c, k, o, l, q, e i
	var d, r, s, t, w j
	n = m.G0
	b = n - 48
	m.G0 = b
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
	g = l0 + 32
	h = l1 + 440
	if g == h {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 696, 4)))
		if 254 < u(c+-1) {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4))) = 0
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4))) = c
			if c == 0 {
			} else {
				base.MemoryCopy(m, g, h, c)
			}
		}
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = d
	*I(p.Add(a, v(u(b))+8)) = 11545268
	k = 1
	Fn62234(m, l1, k, k, 0, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	l = 134
	if f&3 != 2 {
		e = l
	} else {
		q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
		if f != q {
			e = l
		} else {
			r = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8))) = r
			s = *J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0+320)), 0, 8))) = s
			t = *J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0+312)), 0, 8))) = t
			w = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0+304)), 0, 8))) = w
			e = 0
		}
	}
	m.G0 = b + 48
	return e
}
func Fn64302(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, f, g, h, c, k, o, l, q, e i
	var d, r, s, t, w j
	n = m.G0
	b = n - 48
	m.G0 = b
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
	g = l0 + 32
	h = l1 + 440
	if g == h {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
		if 95 < u(c+-1) {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))) = 0
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))) = c
			if c == 0 {
			} else {
				base.MemoryCopy(m, g, h, c)
			}
		}
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = d
	*I(p.Add(a, v(u(b))+8)) = 11545268
	k = 1
	Fn62235(m, l1, k, k, 0, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	l = 134
	if f&3 != 2 {
		e = l
	} else {
		q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
		if f != q {
			e = l
		} else {
			r = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8))) = r
			s = *J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0+160)), 0, 8))) = s
			t = *J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = t
			w = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0+144)), 0, 8))) = w
			e = 0
		}
	}
	m.G0 = b + 48
	return e
}
func Fn64333(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, d, o, h, q, r, l, f i
	var e, g j
	c = Fn9012(m, 1004496)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = 0
	*I(p.Add(a, v(u(c))+4)) = 15055680
	*I(p.Add(a, u(c))) = 11576452
	*I(p.Add(a, v(u(c))+8)) = c + 1004472
	d = c + 24
	o = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = 0
	*I(p.Add(a, u(d))) = 11544468
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 918440, 1))) = b(h)
	*I(p.Add(a, v(u(d))+24)) = 11544008
	e = 0
	*J(p.Add(a, v(u(d))+16)) = e
	*J(p.Add(a, v(u(d))+28)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 918444, 8))) = e
	*B(p.Add(a, v(u(d))+v(k[71]))) = b(h)
	*B(p.Add(a, v(u(d))+v(k[72]))) = b(o)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 921652, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1003264, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[73]))), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[74]))), 0, 4))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[75]))), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[76]))), 0, 4))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[77]))), 0, 8))) = e
	q = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+384)), 0, 4)))
	*I(p.Add(a, v(u(d))+12)) = r
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1003324, 8))) = g
	*J(p.Add(a, v(u(c))+v(k[78]))) = 2199023256064
	l = 18399584
	*I(p.Add(a, v(u(c))+v(k[79]))) = l
	*I(p.Add(a, v(u(c))+v(k[80]))) = l
	f = 0
	*I(p.Add(a, v(u(c))+v(k[81]))) = f
	*I(p.Add(a, u(d))) = 11543916
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1003340, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1004464, 8))) = g
	*I(p.Add(a, v(u(c))+v(k[82]))) = f
	*B(p.Add(a, v(u(c))+v(k[83]))) = b(f)
	*I(p.Add(a, v(u(c))+v(k[84]))) = f
	*J(p.Add(a, v(u(c))+v(k[85]))) = g
	*I(p.Add(a, v(u(c))+v(k[86]))) = 4192
	*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[87]))), 0, 1))) = b(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[88]))), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[89]))), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[90]))), 0, 4))) = f
	return c
}
func Fn64727(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, f, h, c, w, x, d, k, l, y, z, e, A, B, C, n i
	var D, o, E, F, G, H, J, K, L, q, N, r, s, t, b i
	var O j
	_ = G
	g = m.G0
	f = 1
	if l0 == 0 {
		b = f
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = w + x
	if u(d) <= u(h) {
		b = f
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 108, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	e = m.T0[z].(func(*base.Module, i, i, i, i) i)(m, k, l1, h, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	B = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = B
	C = *I(p.Add(a, v(u(c))+8))
	n = l0 + 16
	D = *I(p.Add(a, v(u(l0))+4))
	o = m.T0[y].(func(*base.Module, i, i, i, i) i)(m, C, n, D, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = o
	if 0 < o {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
d:
	q = 1
	N = *I(p.Add(a, v(u(l0))+4))
	if e != 0 {
		goto e
	}
	r = q
f:
	if 0 < e {
		goto g
	}
	s = r
h:
	t = N + s
	if u(d) < u(t) {
		b = q
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = t
	b = 0
a:
	return b
b:
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	if F != 0 {
		m.ExcPending = 1
		goto b
	}
	m.G0 = g
	G = Fn9042(m, i(O))
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	Fn52473(m, 56487)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	b = f
	goto a
i:
	return 0
e:
	r = 0 - e
	goto f
g:
	s = e
	goto h
}
func Fn64758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, A, C, c, g, d, D, E, h, j, l, F, G, H, n, o i
	var q, J, r, s, t, K, L, w, N, O, P, x, e, y, Q, R i
	var f i
	z = m.G0
	A = Fn24124(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 5296, 4)))
	if g != 0 {
		f = g
		goto b
	}
	d = c + 5216
	D = Fn28733(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+v(k[91]))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1548, 4)))
	j = 28800
	if u(j) < u(h) {
		goto d
	}
	l = j
e:
	Fn28746(m, d, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn28744(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = G
	n = *I(p.Add(a, v(u(l0))+1540))
	o = 30
	if u(o) < u(n) {
		goto f
	}
	q = o
g:
	Fn28746(m, d, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1552, 4)))
	s = 60
	if u(s) < u(r) {
		goto h
	}
	t = s
i:
	Fn28747(m, d, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, u(l3)))
	if u(L+1) < 2 {
		goto c
	}
	w = *I(p.Add(a, v(u(c))+v(k[92])))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = w
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(N)
	O = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = O + 1
	P = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l3))) = P + -1
	return 0
b:
	return f
a:
	m.ExcPending = 0
	m.G0 = z
	Fn8954(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = *I(p.Add(a, v(u(c))+v(k[93])))
	if x != 0 {
		f = x
		goto b
	}
	e = 1156
	*I(p.Add(a, v(u(c))+v(k[93]))) = e
	y = 0
	Fn52178(m, e, y, y)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = e
	goto b
d:
	l = h
	goto e
f:
	q = n
	goto g
h:
	t = r
	goto i
j:
	return 0
}
func Fn64887(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, d, q, r, e, s, t, f, w, x, g, y, z, h, A i
	var C, j, D, E, k, F, G, l, H, J, K, c i
	n = m.G0
	switch l1 + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		c = 0
	case 3:
		goto e
	case 7:
		goto f
	}
a:
	return c
b:
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 72, 4)))
	if F != 3 {
		l = 0
		goto h
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 600, 4)))
	l = G
h:
	H = Fn29153(m, l0, 8, 917783, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	c = H
	goto a
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 72, 4)))
	if A != 3 {
		j = 0
		goto i
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 600, 4)))
	j = C
i:
	D = Fn29153(m, l0, 4, 827755, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	c = D
	goto a
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	if w != 3 {
		g = 0
		goto j
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 600, 4)))
	g = x
j:
	y = Fn29153(m, l0, 2, 786938, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = y
	goto a
c:
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6533, 1))) = b(o)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if q != 3 {
		e = 0
		goto k
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 600, 4)))
	e = r
k:
	s = Fn29153(m, l0, 1, 786904, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	c = s
	goto a
g:
	return 0
}
func Fn65072(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, c, k, l, n, o, q, r, s, d, t, e i
	var w, x, y, z, A, B, C, D, E j
	_ = q
	f = m.G0
	b = f - 80
	m.G0 = b
	if l0 != 0 {
		goto c
	}
	e = 0
d:
	m.G0 = b + 80
	return e
c:
	g = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+384)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if 8 < u(c) {
		goto b
	}
	if i(1)<<(uint(c)%32)&278 == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = c
b:
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = w
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = x
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 8))) = y
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 8))) = z
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 8))) = A
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = B
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 8))) = C
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 8))) = D
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = k
	l = Fn65069(m, h, 1, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	d = l
f:
	e = d
	goto d
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	if o != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = b
	q = Fn9042(m, i(E))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 1
	goto f
g:
	return 0
}
func Fn65346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, g, b, d, w, x, y, z, h, e, A, B, j, C, k, l i
	var n, o, q, r, s, t, c i
	if u(l2) < u(l4) {
		goto b
	}
	if l4 != 0 {
		goto e
	}
	if l6 != 0 {
		goto f
	}
	return 1
b:
	return 0
a:
	return c
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5+r)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l5+s)), 0, 4))) = q
	c = t
	goto a
f:
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = o
	q = o
	r = 8
	s = 4
	t = 1
	goto c
e:
	f = 0
	if l2-l4 < f {
		c = f
		goto a
	}
	g = l1 + l2 - l4 + 1
	b = l1
	d = 0
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i, i, i, i) i)(m, l0, b, l4, l3, l4, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if y != 0 {
		goto h
	}
	h = 2
	if l6 == 0 {
		c = h
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4))) = d
	*I(p.Add(a, u(l5))) = 0
	e = b - l1
	*I(p.Add(a, v(u(l5))+4)) = e
	if l6 == 1 {
		c = h
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4))) = e
	q = e + l4
	r = 20
	s = 16
	t = 2
	goto c
h:
	A = *I(p.Add(a, v(u(l0))+108))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	j = m.T0[B].(func(*base.Module, i, i, i) i)(m, l0, b, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	k = 1
	if u(k) < u(j) {
		goto i
	}
	l = k
j:
	n = b + l
	if u(g) <= u(n) {
		goto b
	}
	b = n
	d = d + 1
	goto g
d:
	return 0
i:
	l = j
	goto j
}
func Fn65389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, j, b, g, e, r, s, t, w, c, x, y, z, A, k, f i
	var l, n, o, q, d i
	h = 0
	if u(l2) < u(l4) {
		d = h
		goto a
	}
	if l4 != 0 {
		goto e
	}
	if l6 != 0 {
		goto f
	}
	return 1
a:
	return d
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5+o)), 0, 4))) = l4
	*I(p.Add(a, base.MemoryEA(m, v(u(l5+q)), 0, 4))) = l
	d = n
	goto a
e:
	b = l1
c:
	if b == l1+l2-l4+1 {
		d = h
		goto a
	}
	g = b + 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+r)), 0, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+t)), 0, 1))))
	if s != w {
		b = g
		goto c
	}
	c = 1
g:
	if l4 == c {
		goto d
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+x)), 0, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+c)), 0, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+z)), 0, 1))))
	if y != A {
		b = g
		goto c
	}
	c = c + 1
	goto g
f:
	j = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = j
	l = j
	n = 1
	o = 8
	q = 4
	goto b
d:
	k = 2
	if l6 == 0 {
		d = k
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 0
	f = g + (l1 ^ -1)
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4))) = f
	*I(p.Add(a, v(u(l5))+4)) = f
	if l6 == 1 {
		d = k
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4))) = f
	l = f + l4
	n = 2
	o = 20
	q = 16
	goto b
	goto d
}
func Fn65538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var n, N, b, e, f, c, d, O, P, y, Q, R, S, z, T, o i
	var q, r, s, t, w, A, C, D, E, F, g, G, H, J, K, h i
	var j, k, l, L, x i
	n = 0
	N = m.G0
	b = N - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = n
	*I(p.Add(a, v(u(b))+8)) = n
	e = l3 + l4
	f = l1 + l2
	if l2 == n {
		k = l1
		l = l3
		goto a
	}
	if l4 == 0 {
		k = l1
		l = l3
		goto a
	}
	c = l1
	d = l3
e:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 32, 4)))
	y = m.T0[P].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, c, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = *I(p.Add(a, v(u(l0))+108))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 32, 4)))
	z = m.T0[S].(func(*base.Module, i, i, i, i) i)(m, l0, b+8, d, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if y < 1 {
		goto f
	}
	if 0 < z {
		goto g
	}
f:
	o = e - d
	q = f - c
	if o < q {
		goto h
	}
	r = q
i:
	s = 0
	if r == s {
		g = s
		goto c
	}
	t = c
	w = d
	A = r
j:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if C != D {
		goto k
	}
	E = 1
	F = A + -1
	if F != 0 {
		t = t + E
		w = w + E
		A = F
		goto j
	}
	g = s
c:
	if g != 0 {
		goto l
	}
	G = q - o
m:
	x = G
d:
	m.G0 = b + 16
	return x
a:
	if l5 != 0 {
		goto n
	}
	L = f - k
o:
	x = l - e + L
	goto d
p:
	k = j
	l = h
	goto a
b:
	return 0
g:
	H = *I(p.Add(a, v(u(b))+12))
	J = *I(p.Add(a, v(u(b))+8))
	if H == J {
		goto q
	}
	if u(J) < u(H) {
		goto r
	}
	K = -1
s:
	x = K
	goto d
h:
	r = o
	goto i
k:
	g = C - D
	goto c
l:
	G = g
	goto m
q:
	h = d + z
	j = c + y
	if u(f) <= u(j) {
		k = j
		l = h
		goto a
	}
	if u(h) < u(e) {
		c = j
		d = h
		goto e
	}
	goto p
r:
	K = 1
	goto s
n:
	L = 0
	goto o
}
func Fn65697(m *base.Module, l0 int64, l1 int32, l2 int32) {
	a := m.M
	var g, o, q, r, h, s, t, w, c, k, l, n i
	var d, x, e, y, z, f, A, C, D j
	if 6 < u(l2) {
		goto a
	}
	g = i(1) << (uint(l2) % 32)
	if g&6 != 0 {
		goto b
	}
	if g&24 != 0 {
		goto c
	}
	if i(1)<<(uint(l2)%32)&96 != 0 {
		goto d
	}
a:
	d = l0 >> 24
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))) = b(d)
	x = j(v(d) >> 8)
	*B(p.Add(a, v(u(l1))+1)) = b(x)
	o = i(u(base.I32_wrap_i64(d))>>16) ^ 128
	*B(p.Add(a, u(l1))) = b(o)
	return
d:
	D = j(v(l0) >> 32)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))) = b(D)
	w = base.I32_wrap_i64(j(v(l0)>>40)) ^ 128
	*B(p.Add(a, u(l1))) = b(w)
	c = base.I32_wrap_i64(l0)
	k = 24
	l = 65280
	n = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 4))) = c<<(uint(k)%32) | c&l<<(uint(n)%32) | (i(u(c)>>(uint(n)%32))&l | i(u(c)>>(uint(k)%32)))
	return
c:
	f = l0 >> 24
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))) = b(f)
	A = j(v(f) >> 8)
	*B(p.Add(a, v(u(l1))+1)) = b(A)
	C = base.I64_rem_s(l0, j(16777216))
	h = base.I32_div_s(base.I32_wrap_i64(C), i(100))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))) = b(h)
	s = i(u(base.I32_wrap_i64(f))>>16) ^ 128
	*B(p.Add(a, u(l1))) = b(s)
	t = i(u(h) >> 8)
	*B(p.Add(a, v(u(l1))+3)) = b(t)
	return
b:
	e = l0 >> 24
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))) = b(e)
	y = j(v(e) >> 8)
	*B(p.Add(a, v(u(l1))+1)) = b(y)
	z = base.I64_rem_s(l0, j(16777216))
	q = base.I32_div_s(base.I32_wrap_i64(z), i(10000))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))) = b(q)
	r = i(u(base.I32_wrap_i64(e))>>16) ^ 128
	*B(p.Add(a, u(l1))) = b(r)
	return
}
func Fn65942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, t, c, e, w, f, g, x, h, y, z, j, A, k, l, C i
	var b, D, E, n, F, G, d, H, o, J, q, K, r, L i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if s == 2 {
	} else {
		if l1 == 0 {
		} else {
			t = *I(p.Add(a, u(l0)))
			c = l2
			e = l1
			for {
				w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
				f = 2
				g = t + w<<(uint(f)%32)
				x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
				*I(p.Add(a, u(g))) = x + f
				h = e + -1
				if h != 0 {
					c = c + 1
					e = h
					continue
				}
				break
				break
			}
		}
		y = *I(p.Add(a, v(u(l0))+24))
		*I(p.Add(a, v(u(l0))+24)) = y + l1<<1
	}
	if u(l1) < 64 {
		z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 14730240, 1))))
		j = z
	} else {
		j = 50 - base.I32_clz(l1)
	}
	A = *I(p.Add(a, v(u(l0))+4))
	k = 2
	l = A + j<<(uint(k)%32)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	b = 1
	*I(p.Add(a, u(l))) = C + b
	D = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = D + b
	E = *I(p.Add(a, v(u(l0))+12))
	n = E + (31-base.I32_clz(l3))<<(uint(k)%32)
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, u(n))) = F + b
	G = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, v(u(l0))+36)) = G + b
	d = l4 + -3
	if u(d) < 128 {
		H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 14730368, 1))))
		o = H
	} else {
		o = 67 - base.I32_clz(d)
	}
	J = *I(p.Add(a, v(u(l0))+8))
	q = J + o<<2
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = 1
	*I(p.Add(a, u(q))) = K + r
	L = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, v(u(l0))+32)) = L + r
	return
}
func Fn65975(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, b, l, n, o, g, e, q, h, d, f, r, s, t i
	_ = n
	if l0 == 0 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30096, 4)))
	if j == 0 {
		goto e
	}
	return -64
b:
	return 0
e:
	c = *I(p.Add(a, v(u(l0))+v(k[94])))
	b = *I(p.Add(a, v(u(l0))+v(k[95])))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30104, 4)))
	n = Fn65988(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30120, 4))) = g
	*J(p.Add(a, v(u(l0))+v(k[96]))) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30144, 4)))
	if e == g {
		goto c
	}
	if b == 0 {
		goto f
	}
	m.T0[b].(func(*base.Module, i, i))(m, c, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	h = 0
	*I(p.Add(a, v(u(l0))+v(k[97]))) = h
	d = *I(p.Add(a, v(u(l0))+v(k[98])))
	if d == h {
		goto g
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if f == 0 {
		goto h
	}
	if b == 0 {
		goto i
	}
	m.T0[b].(func(*base.Module, i, i))(m, c, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
j:
	m.T0[b].(func(*base.Module, i, i))(m, c, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
k:
	*I(p.Add(a, v(u(l0))+v(k[98]))) = 0
g:
	if b == 0 {
		goto l
	}
	m.T0[b].(func(*base.Module, i, i))(m, c, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto b
	}
a:
	return 0
f:
	Fn9058(m, e)
	a = m.M
	goto c
d:
	Fn9058(m, d)
	a = m.M
	goto k
i:
	Fn9058(m, f)
	a = m.M
	goto d
h:
	if b == 0 {
		goto d
	}
	goto j
l:
	Fn9058(m, l0)
	a = m.M
	goto b
}
func Fn66116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, w, x, y, k, f, g, l, n, h, o, c, z, A, B i
	var C, q, d, D, E, e, F, r, G, s, H, K, L, N i
	var O j
	_, _ = F, L
	t = m.G0
	b = t - 32
	m.G0 = b
	if l1 != 0 {
		goto b
	}
	k = 256
	f = 0
	g = 32768
c:
	if 4294967279 < u(l3) {
		goto d
	}
	l = l2 << 1
	if u(g) < u(l) {
		goto e
	}
	n = l
f:
	if l2 != 0 {
		goto g
	}
	h = k
h:
	o = l3 + 16
	if u(o) < u(h) {
		goto i
	}
	c = o
j:
	if f != 0 {
		goto k
	}
	z = Fn9012(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	q = z
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	*I(p.Add(a, u(l0))) = q
	m.G0 = b + 32
	return
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	x = *I(p.Add(a, v(u(l1))+4))
	y = *I(p.Add(a, u(l1)))
	k = y
	f = w
	g = x
	goto c
d:
	d = Fn66326(m, base.I64_extend_i32_u(l3), 4294967279, 367218)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	F = base.B2i32(e < 0)
	if e < 0 {
		goto m
	}
	r = e
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = r
	G = *I(p.Add(a, u(d)))
	if e < 0 {
		goto o
	}
	s = d
p:
	*I(p.Add(a, v(u(b))+16)) = s
	O = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = O
	H = Fn66344(m, b+24, 518647, 101, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn66345(m, H)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = g
	goto f
g:
	h = n
	goto h
i:
	c = h
	goto j
k:
	B = m.T0[f].(func(*base.Module, i) i)(m, c)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		q = B
		goto l
	}
a:
	return
m:
	r = E
	goto n
o:
	s = G
	goto p
}
func Fn66294(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, n, o, q, r, c, e, h, s, t, j, f, w, g i
	var d i
	k = m.G0
	b = k - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = l1
	*I(p.Add(a, v(u(l0))+16)) = 2147483647
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i) i)(m, l1, b+12, b+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	if o == 0 {
		*J(p.Add(a, v(u(l0))+8)) = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = 0
		g = l0 + 24
		*I(p.Add(a, v(u(l0))+4)) = g
		*I(p.Add(a, u(l0))) = g
		d = g
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
		*I(p.Add(a, v(u(l0))+64)) = r - c
		if c < 17 {
			*I(p.Add(a, v(u(l0))+8)) = l0 + 24
			j = l0 + 40
			*I(p.Add(a, u(l0))) = j
			*I(p.Add(a, v(u(l0))+4)) = j
			f = l0 - c + 56
			if c == 0 {
				d = f
			} else {
				w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
				base.MemoryCopy(m, f, w, c)
				d = f
			}
		} else {
			*I(p.Add(a, v(u(l0))+8)) = l0 + 24
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
			h = e + c + -16
			*I(p.Add(a, v(u(l0))+4)) = h
			*I(p.Add(a, u(l0))) = h
			s = *I(p.Add(a, v(u(l0))+16))
			*I(p.Add(a, v(u(l0))+16)) = s - c + 16
			t = *I(p.Add(a, v(u(l0))+56))
			if t != 1 {
				d = e
			} else {
				*I(p.Add(a, v(u(l0))+56)) = 2
				d = e
			}
		}
	}
	m.G0 = b + 16
	return d
}
func Fn66384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var w u
	a := m.M
	var f, c, g, x, y, z, h, A, b, C, k, l, n, D, o, q i
	var d, r, E, s, F, t, e, G i
	var H, K, L j
	_ = F
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	c = f + -1
	if l2 == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	*I(p.Add(a, u(l0))) = l1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c<<2)), 12, 4)))
	x = 4
	y = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(x)))
	if y&-7 != 0 {
		goto a
	}
	Fn66381(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
a:
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+c<<2)), 12, 4))) = l3
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(e))) = G + l4
	return
c:
	h = i(*B(p.Add(a, v(u(l1))+10)))
	A = *I(p.Add(a, u(l1)))
	b = Fn9012(m, 36)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 1
	*I(p.Add(a, u(l0))) = b
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = H
	k = 16
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 8))) = K
	l = 24
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8))) = L
	n = 32
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 4))) = D
	if c == h {
		goto a
	}
	o = 2
	q = h << (uint(o) % 32)
	d = l1 + 12 + q
	r = f<<(uint(o)%32) - q + -4
d:
	w++
	if w&16383 == 0 {
		base.SpinRelax()
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = 4
	F = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, E, i(4), 4))), base.Ui32(s)))
	t = r + -4
	if t != 0 {
		d = d + s
		r = t
		goto d
	}
	goto a
b:
	return
}
func Fn66475(m *base.Module) {
	a := m.M
	var d, b, e, c i
	d = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 23992760, 8))) = 4294967296
	*I(p.Add(a, k[99])) = d
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 23992772, 8))) = 137438953488
	*I(p.Add(a, k[100])) = 65536
	*I(p.Add(a, k[101])) = 23992616
	*I(p.Add(a, k[102])) = -1307387834
	*I(p.Add(a, base.MemoryEA(m, 0, 23992780, 4))) = b
	*I(p.Add(a, k[103])) = b
	base.MemoryFill(m, i(23992636), i(0), i(124))
	e = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 23992932, 8))) = 0
	*I(p.Add(a, k[104])) = e
	c = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 23992944, 8))) = 137438953488
	*I(p.Add(a, k[105])) = 65536
	*I(p.Add(a, k[106])) = 23992788
	*I(p.Add(a, k[107])) = -1307387726
	*I(p.Add(a, base.MemoryEA(m, 0, 23992952, 4))) = c
	*I(p.Add(a, k[108])) = c
	base.MemoryFill(m, i(23992808), i(0), i(124))
	return
}
