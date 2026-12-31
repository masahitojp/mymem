package p265

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p264"
	"math"
	"sync/atomic"
	p "unsafe"
)

func Fn110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, j, b, k, l, c, n, o, d, q, r, s, g, t, w, x i
	var h, y, z, A, e i
	f = -1
	if l0 == 0 {
		e = f
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if j != 0 {
		e = f
		goto b
	}
	b = 0
	if l0 == b {
		c = b
		goto d
	}
	k = *I(p.Add(a, u(l0)))
	if k != 0 {
		c = b
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	c = l
d:
	if c == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	if n != 0 {
		goto c
	}
	o = *I(p.Add(a, v(u(l0))+56))
	d = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if 0 <= d {
		goto e
	}
	return d
b:
	return e
c:
	if u(l3) < 16385 {
		goto f
	}
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 528083, 33, 142813)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 20, 334, h, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return -1
e:
	if d != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 528083, 27, 142813)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 20, 229, g, g)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return -1
	}
a:
	return 0
f:
	z = Fn607(m, l0, l1, l2, l3, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = z
	goto b
}
func Fn278(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, y, z, c, d, A, q, B, C, e, r, D, f, E, F, g i
	var h, G, s, H, J, j, t, k, K, L, l, n, N, w, O, P i
	var o, x, Q, R, S i
	b = 0
	if l0 == b {
		c = b
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if y != 0 {
		c = b
		goto f
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	c = z
f:
	if l1 != c {
		goto l
	}
	d = 0
	if l0 == d {
		e = d
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if A != 0 {
		e = d
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if q == 0 {
		goto m
	}
	B = Fn1287(m, q)
	a = m.M
	r = B
n:
	if l2 == r {
		goto b
	}
l:
	if l1 == 0 {
		goto g
	}
	if l1 != l2 {
		goto g
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(52), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < D) == 0 {
		goto b
	}
g:
	f = 0
	if l0 == f {
		g = f
		goto h
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if E != 0 {
		g = f
		goto h
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	g = F
h:
	if l1 == g {
		goto i
	}
	h = 0
	if l0 == h {
		j = h
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if G != 0 {
		j = h
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if s == 0 {
		goto o
	}
	H = Fn1287(m, s)
	a = m.M
	t = H
p:
	if l2 != t {
		goto j
	}
	k = 0
	if l0 == k {
		l = k
		goto k
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if K != 0 {
		l = k
		goto k
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	l = L
k:
	n = 0
	if l0 == n {
		o = n
		goto d
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if N != 0 {
		o = n
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if w == 0 {
		goto q
	}
	O = Fn1287(m, w)
	a = m.M
	x = O
r:
	if l == x {
		goto j
	}
	Fn276(m, l0, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	return
b:
	return
a:
	r = e
	goto n
m:
	C = *I(p.Add(a, v(u(l0))+44))
	e = C
	goto a
i:
	Fn277(m, l0, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	goto b
j:
	Fn276(m, l0, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	goto i
c:
	t = j
	goto p
o:
	J = *I(p.Add(a, v(u(l0))+44))
	j = J
	goto c
d:
	x = o
	goto r
q:
	P = *I(p.Add(a, v(u(l0))+44))
	o = P
	goto d
e:
	return
}
func Fn813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, r, b, j, k, l, e, n, o, f, s, t, w, g, x, q i
	var y, z, A, C, D, h, E, c i
	d = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	j = b + 8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if k == d {
		f = d
		goto c
	}
	l = *I(p.Add(a, u(l1)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if k+-1 != e {
		f = d
		goto c
	}
	*I(p.Add(a, v(u(l1))+4)) = 0
	n = 1
	o = l + n
	*I(p.Add(a, u(l1))) = o + e
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4))) = e
	*I(p.Add(a, u(j))) = o
	f = n
c:
	if f == 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if s != 0 {
		goto e
	}
d:
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 523925, 248, 114519)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	Fn863(m, l0, 50, 110, g, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = g
b:
	m.G0 = b + 16
	return c
e:
	q = 1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4)))
	if y != 0 {
		c = q
		goto b
	}
	z = Fn815(m, b+8, l0+2124, l0+2120)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		c = q
		goto b
	}
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 523925, 256, 114519)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = 0
	Fn863(m, l0, 80, 786691, h, h)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		c = h
		goto b
	}
a:
	return 0
}
func Fn886(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, k, l, e, f, g, n, o, h, j, b i
	d = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	switch c + -2 {
	case 0:
		goto b
	case 1:
		goto c
	case 2, 3, 6:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 7:
		b = d
		goto a
	case 8:
		goto g
	case 9:
		goto h
	case 10:
		goto i
	default:
	}
	switch c + -42 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	if c != 49 {
		b = d
		goto a
	}
	b = 1
a:
	return b
j:
	return 20000
i:
	return 64
g:
	f = 65541
	g = *I(p.Add(a, v(u(l0))+12))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 116, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 1))))
	if o&8 != 0 {
		b = f
		goto a
	}
	h = *I(p.Add(a, u(g)))
	if h < 772 {
		b = f
		goto a
	}
	if h == 65536 {
		goto l
	}
	j = 131338
m:
	return j
h:
	l = *I(p.Add(a, v(u(l0))+36))
	if l == 256 {
		goto n
	}
	e = 1
o:
	return e
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2004, 4)))
	return k
f:
	return 102400
e:
	return 16384
k:
	return 65539
b:
	return 258
c:
	return 65607
n:
	e = 3
	goto o
l:
	j = 65541
	goto m
}
func Fn929(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, n, o, b, g, h, q, r, f, d, j, k, s, t, e i
	l = m.G0
	c = l - 16
	m.G0 = c
	if l2 == 257 {
		goto f
	}
	n = Fn3775(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		goto c
	}
f:
	b = 0
	g = c + 12
	if g == b {
		f = b
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if h == 0 {
		f = b
		goto d
	}
	q = *I(p.Add(a, v(u(l1))+12))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = q - r
	f = 1
d:
	if f == 0 {
		e = b
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if d < 0 {
		e = b
		goto a
	}
	if l2 != 257 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4))) = 0
	*I(p.Add(a, v(u(l0))+176)) = d
e:
	s = Fn927(m, l0, base.B2i32(l2 == 257))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		goto c
	}
h:
	e = 1
a:
	m.G0 = c + 16
	return e
c:
	e = 0
	goto a
b:
	return 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4))) = 0
	*I(p.Add(a, v(u(l0))+176)) = d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 924, 4)))
	k = d + -12
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 304, 4))) = k
	*I(p.Add(a, v(u(j))+292)) = k
	if l2 == 3 {
		goto h
	}
	goto e
	goto e
}
func Fn1303(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, a, g, h, c, j, e, k, l, n, o, q, d i
	f = m.G0
	a = f - 2080
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = a + 16
	*I(p.Add(b, v(u(a))+8)) = 2048
	*I(p.Add(b, v(u(a))+4)) = 0
	g = Fn1304(m, a+12, a+4, a+8, a+2076, a, l1, l2)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *I(p.Add(b, v(u(a))+4))
	if g != 0 {
		goto c
	}
	Fn3734(m, c, 522404, 909)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = -1
b:
	m.G0 = a + 2080
	return d
a:
	return 0
c:
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 2076, 4)))
	if c == 0 {
		goto d
	}
	k = Fn1274(m, l0, c, e)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn3734(m, c, 522404, 914)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = k
	goto b
d:
	o = Fn1274(m, l0, a+16, e)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = o
	goto b
}
func Fn1498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, b, k, l, e, f, n, o, q, g, r, s, h, t, w i
	var c i
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	if l2 == d {
		c = d
		goto a
	}
	if l0 != 0 {
		goto d
	}
	k = Fn3578(m, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = k
a:
	m.G0 = b + 16
	return c
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		c = d
		goto a
	}
	if l1 == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l2
	f = Fn3458(m, e, b+4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if f == 0 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	c = o
	goto a
b:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l2
	*I(p.Add(a, v(u(b))+4)) = 84561
	s = *I(p.Add(a, v(u(l0))+8))
	h = Fn3458(m, s, b+4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if h == 0 {
		c = 0
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	c = w
	goto a
e:
	q = Fn9471(m, l1, 765429)
	a = m.M
	if q != 0 {
		goto c
	}
	g = Fn3578(m, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if g != 0 {
		c = g
		goto a
	}
	goto c
	goto c
}
func Fn1581(m *base.Module) int32 {
	a := m.M
	var h, b, e, j, k, l, f, n, g, c, o, q, r, d i
	_ = q
	h = m.G0
	b = h - 16
	m.G0 = b
	e = Fn3578(m, 904107)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	k = Fn3747(m, e, 530052, 688)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
b:
	m.G0 = b + 16
	return d
c:
	f = 304675
	n = Fn9478(m, f)
	a = m.M
	g = n + 13
	c = Fn3730(m, g, 530052, 707)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	d = 0
	goto b
a:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 357418
	*I(p.Add(a, v(u(b))+4)) = 1089853
	*I(p.Add(a, u(b))) = f
	q = Fn1308(m, c, g, 172667, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = c
	goto b
}
func Fn1826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, b, h, j, k, c, d, l, n, e, o, q, r i
	if l0 != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 531256, 190, 305068)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 37, 786690, b, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return -1
b:
	switch l1 + -1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
		goto f
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if d != 0 {
		goto g
	}
f:
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 531256, 210, 305068)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 37, 108, e, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return -1
	}
a:
	return 0
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = k | l2
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = l2
	return 0
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	return j
g:
	q = m.T0[d].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
}
func Fn1830(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, c, o, d, q, r, e, s, b, t, f, w, g, h, j i
	var x, y, z, k i
	if l0 != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 531256, 268, 398880)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 37, 786690, c, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
d:
	if l1 != 0 {
		b = l1
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if d != 0 {
		b = d
		goto b
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 531256, 274, 398880)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 37, 111, e, e)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return 0
	}
a:
	return 0
b:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if t&1 != 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if f != 0 {
		h = f
		goto e
	}
	w = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	if g == 0 {
		goto c
	}
	h = g
e:
	j = m.T0[h].(func(*base.Module, i, i) i)(m, l0, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if j != 0 {
		k = j
		goto f
	}
c:
	y = Fn3747(m, b, 531256, 284)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = y
f:
	return k
}
func Fn1918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, d, k, l, n, o, q, r, e, s, c, t, w, x, y i
	var z, f, A, B, g, C, D, h i
	j = m.G0
	b = j - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	d = b + 12
	if d == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = Fn1078(m, k)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = l
	n = *I(p.Add(a, v(u(l0))+8))
	o = Fn1077(m, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = o
b:
	if b == 0 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, u(b))) = q
c:
	r = *I(p.Add(a, u(b)))
	e = Fn1917(m, r, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = e
	c = 0
	if e == c {
		g = c
		goto d
	}
	t = *I(p.Add(a, v(u(b))+8))
	w = Fn1887(m, b+4, b+12, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 530143, 825, 1031585)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 16, 142, f, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, v(u(b))+4))
	g = B
d:
	Fn1987(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = c
f:
	m.G0 = b + 16
	return h
a:
	return 0
e:
	D = *I(p.Add(a, v(u(b))+4))
	h = D
	goto f
}
func Fn1954(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, o, q, r, s, t, w, x, y, z, A, B, C, k, D, E i
	var F, G, H, J, K, L, N, O, P, Q, R, S, d, l, e, f i
	var T, U, g, n, h, j, V, W, b i
	c = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	r = Fn1369(m, o, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		b = c
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	x = Fn1369(m, t, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		b = c
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	B = Fn1369(m, z, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == 0 {
		b = c
		goto a
	}
	k = *I(p.Add(a, v(u(l1))+44))
	*I(p.Add(a, v(u(l0))+44)) = k
	D = *I(p.Add(a, v(u(l1))+48))
	*I(p.Add(a, v(u(l0))+48)) = D
	E = *I(p.Add(a, v(u(l1))+52))
	*I(p.Add(a, v(u(l0))+52)) = E
	F = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(l0))+56)) = F
	G = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, v(u(l0))+60)) = G
	H = *I(p.Add(a, v(u(l1))+64))
	*I(p.Add(a, v(u(l0))+64)) = H
	J = *I(p.Add(a, v(u(l0))+68))
	K = base.I32_div_s(k+31, i(32))
	L = Fn1370(m, J, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		b = c
		goto a
	}
	O = *I(p.Add(a, v(u(l0))+72))
	P = *I(p.Add(a, v(u(l0))+44))
	Q = base.I32_div_s(P+31, i(32))
	R = Fn1370(m, O, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R == 0 {
		b = c
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+68))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	e = l
	f = l << 2
c:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if T <= e {
		goto d
	}
	U = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(U+f)), 0, 4))) = 0
	e = e + 1
	f = f + 4
	goto c
a:
	return b
b:
	return 0
d:
	g = *I(p.Add(a, v(u(l0))+72))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = n
	j = n << 2
e:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if !(V <= h) {
		W = *I(p.Add(a, u(g)))
		*I(p.Add(a, base.MemoryEA(m, v(u(W+j)), 0, 4))) = 0
		h = h + 1
		j = j + 4
		goto e
	}
f:
	b = 1
	goto a
	goto f
}
func Fn2189(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var eW, aM, cd, aA, eX, eY, b, aB, eZ, e0, c, ce, cf, aN, cg, ch i
	var ci, cj, ck, cl, cm, cn, P, co, cp, cq, cr, e, cs, ct, aO, cu i
	var cv, cw, cx, cy, cz, cA, cB, Q, cC, cD, cE, cF, b4, d, f, g i
	var cG, cH, aP, cI, cJ, cK, cL, cM, cN, cO, cP, R, cQ, cR, cS, cT i
	var cU, h, k, cV, cW, aQ, cX, cY, cZ, c0, c1, c2, c3, c4, S, c5 i
	var c6, c7, c8, aR, c9, e1, e2, aC, e3, e4, aS, da, e5, e6, aD, e7 i
	var e8, aT, db, e9, fa i
	var T, aU, l, n, ac, o, ak, aV, aE, q, aW, aX, bW, r, al, aY j
	var ad, s, V, aZ, a0, a1, a2, aF, a3, a4, a5, dc, am, dd, an, de j
	var a6, df, a7, dg, dh, a8, fb, b5, bX, di, dj, dk, dl, dm, dn, do j
	var fc, b6, dp, dq, a9, fd, dr, ds, fe, dt, du, dv, ff, dw, dx, dy j
	var fg, fh, dz, dA, fi, dB, dC, fj, fk, W, ba, t, w, ae, x, ao j
	var bb, aG, y, bc, bd, bY, z, ap, be, af, A, X, bf, bg, bh, bi j
	var aH, bj, bk, bl, dD, aq, dE, ar, dF, bm, dG, bn, dH, dI, bo, fl j
	var b7, bZ, dJ, dK, dL, dM, dN, dO, dP, fm, b8, dQ, dR, bp, fn, dS j
	var dT, fo, dU, dV, dW, fp, dX, dY, dZ, fq, fr, d0, d1, fs, d2, d3 j
	var ft, fu, Y, bq, B, C, ag, D, as, br, aI, E, bs, bt, b0, F j
	var at, bu, ah, G, Z, bv, bw, bx, by, aJ, bz, bA, bB, d4, au, d5 j
	var av, d6, bC, d7, bD, d8, d9, bE, fv, b9, b1, ea, eb, ec, ed, ee j
	var ef, eg, fw, ca, eh, ei, bF, fx, ej, ek, fy, el, em, en, fz, eo j
	var ep, eq, fA, fB, er, es, fC, et, eu, fD, fE, aa, bG, H, J, ai j
	var K, aw, bH, aK, L, bI, bJ, b2, N, ax, bK, aj, O, ab, bL, bM j
	var bN, bO, aL, bP, bQ, bR, ev, ay, ew, az, ex, bS, ey, bT, ez, eA j
	var bU, fF, cb, b3, eB, eC, eD, eE, eF, eG, eH, fG, cc, eI, eJ, bV j
	var fH, eK, eL, fI, eM, eN, eO, fJ, eP, eQ, eR, fK, fL, eS, eT, fM j
	var eU, eV, fN, fO j
	eW = m.G0
	aM = eW - 48
	m.G0 = aM
	cd = l1 + 40
	aA = 0
	for {
		if aA == 40 {
			break
		}
		eX = *I(p.Add(a, base.MemoryEA(m, v(u(l1+aA)), 0, 4)))
		eY = *I(p.Add(a, base.MemoryEA(m, v(u(cd+aA)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+aA)), 0, 4))) = eX + eY
		aA = aA + 4
		continue
		break
	}
	b = l0 + 40
	aB = 0
	for {
		if aB == 40 {
			break
		}
		eZ = *I(p.Add(a, base.MemoryEA(m, v(u(cd+aB)), 0, 4)))
		e0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1+aB)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(b+aB)), 0, 4))) = eZ - e0
		aB = aB + 4
		continue
		break
	}
	c = l0 + 80
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	T = base.I64_extend_i32_s(ce)
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	aN = 1
	aU = base.I64_extend_i32_s(cf << (uint(aN) % 32))
	l = j(*I(p.Add(a, u(l2))))
	n = j(*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	ac = base.I64_extend_i32_s(cg)
	o = j(*I(p.Add(a, v(u(l0))+16)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	ak = base.I64_extend_i32_s(ch)
	ci = *I(p.Add(a, v(u(l0))+12))
	aV = base.I64_extend_i32_s(ci << (uint(aN) % 32))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	aE = base.I64_extend_i32_s(cj)
	q = j(*I(p.Add(a, v(u(l0))+8)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	aW = base.I64_extend_i32_s(ck)
	cl = *I(p.Add(a, v(u(l0))+4))
	aX = base.I64_extend_i32_s(cl << (uint(aN) % 32))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	bW = base.I64_extend_i32_s(cm)
	r = j(*I(p.Add(a, u(l0))))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	P = 19
	al = base.I64_extend_i32_s(cn * P)
	co = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	aY = base.I64_extend_i32_s(co << (uint(aN) % 32))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	ad = base.I64_extend_i32_s(cp * P)
	s = j(*I(p.Add(a, v(u(l0))+32)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4)))
	V = base.I64_extend_i32_s(cq * P)
	cr = *I(p.Add(a, v(u(l0))+28))
	aZ = base.I64_extend_i32_s(cr << (uint(aN) % 32))
	a0 = base.I64_extend_i32_s(cf)
	a1 = base.I64_extend_i32_s(ci)
	a2 = base.I64_extend_i32_s(cl)
	aF = base.I64_extend_i32_s(cm * P)
	a3 = base.I64_extend_i32_s(co)
	a4 = base.I64_extend_i32_s(cr)
	a5 = base.I64_extend_i32_s(ck * P)
	dc = T*aV + l*o + ac*q + ak*aX + aE*r + a5*aY + aF*s + al*aZ + ad*n + V*aU
	am = 33554432
	dd = dc + am
	an = 26
	de = T*o + l*a0 + ac*a1 + ak*q + aE*a2 + aW*r + aF*a3 + al*s + ad*a4 + V*n + dd>>(uint(an)%64)
	a6 = 16777216
	df = de + a6
	a7 = 25
	dg = T*aU + l*n + ac*o + ak*aV + aE*q + aW*aX + bW*r + al*aY + ad*s + V*aZ + df>>(uint(a7)%64)
	dh = dg + am
	a8 = 4227858432
	fb = dg - dh&a8
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = u(fb)
	b5 = base.I64_extend_i32_s(ch * P)
	bX = base.I64_extend_i32_s(cj * P)
	di = base.I64_extend_i32_s(cg * P)
	dj = base.I64_extend_i32_s(ce*P)*aY + l*r + di*s + b5*aZ + bX*n + a5*aU + aF*o + al*aV + ad*q + V*aX
	dk = dj + am
	dl = T*r + l*a2 + di*a3 + b5*s + bX*a4 + a5*n + aF*a0 + al*o + ad*a1 + V*q + dk>>(uint(an)%64)
	dm = dl + a6
	dn = T*aX + l*q + ac*r + b5*aY + s*bX + a5*aZ + aF*n + al*aU + ad*o + V*aV + dm>>(uint(a7)%64)
	do = dn + am
	fc = dn - do&a8
	*U(p.Add(a, v(u(c))+8)) = u(fc)
	b6 = base.I64_extend_i32_s(cn)
	dp = T*n + l*a4 + ac*a0 + ak*o + aE*a1 + aW*q + bW*a2 + r*b6 + ad*a3 + V*s + dh>>(uint(an)%64)
	dq = dp + a6
	a9 = 4261412864
	fd = dp - dq&a9
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = u(fd)
	dr = T*q + l*a1 + ac*a2 + ak*r + bX*a3 + a5*s + aF*a4 + al*n + ad*a0 + V*o + do>>(uint(an)%64)
	ds = dr + a6
	fe = dr - ds&a9
	*U(p.Add(a, v(u(c))+12)) = u(fe)
	dt = base.I64_extend_i32_s(cp)
	du = T*aZ + l*s + ac*n + ak*aU + aE*o + aW*aV + bW*q + b6*aX + r*dt + V*aY + dq>>(uint(a7)%64)
	dv = du + am
	ff = du - dv&a8
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = u(ff)
	dw = -67108864
	dx = ds>>(uint(a7)%64) + (dc - dd&dw)
	dy = dx + am
	fg = de - df&a9 + j(v(dy)>>(uint(an)%64))
	*U(p.Add(a, v(u(c))+20)) = u(fg)
	fh = dx - dy&a8
	*U(p.Add(a, v(u(c))+16)) = u(fh)
	dz = T*s + l*a3 + ac*a4 + ak*n + aE*a0 + aW*o + bW*a1 + b6*q + dt*a2 + r*base.I64_extend_i32_s(cq) + dv>>(uint(an)%64)
	dA = dz + a6
	fi = dz - dA&a9
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = u(fi)
	dB = dA>>(uint(a7)%64)*19 + (dj - dk&dw)
	dC = dB + am
	fj = dl - dm&a9 + j(v(dC)>>(uint(an)%64))
	*U(p.Add(a, v(u(c))+4)) = u(fj)
	fk = dB - dC&a8
	*U(p.Add(a, u(c))) = u(fk)
	e = l2 + 40
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	W = base.I64_extend_i32_s(cs)
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	aO = 1
	ba = base.I64_extend_i32_s(ct << (uint(aO) % 32))
	t = j(*I(p.Add(a, u(e))))
	w = j(*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	ae = base.I64_extend_i32_s(cu)
	x = j(*I(p.Add(a, v(u(b))+16)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	ao = base.I64_extend_i32_s(cv)
	cw = *I(p.Add(a, v(u(b))+12))
	bb = base.I64_extend_i32_s(cw << (uint(aO) % 32))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	aG = base.I64_extend_i32_s(cx)
	y = j(*I(p.Add(a, v(u(b))+8)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	bc = base.I64_extend_i32_s(cy)
	cz = *I(p.Add(a, v(u(b))+4))
	bd = base.I64_extend_i32_s(cz << (uint(aO) % 32))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	bY = base.I64_extend_i32_s(cA)
	z = j(*I(p.Add(a, u(b))))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	Q = 19
	ap = base.I64_extend_i32_s(cB * Q)
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	be = base.I64_extend_i32_s(cC << (uint(aO) % 32))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	af = base.I64_extend_i32_s(cD * Q)
	A = j(*I(p.Add(a, v(u(b))+32)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	X = base.I64_extend_i32_s(cE * Q)
	cF = *I(p.Add(a, v(u(b))+28))
	bf = base.I64_extend_i32_s(cF << (uint(aO) % 32))
	bg = base.I64_extend_i32_s(ct)
	bh = base.I64_extend_i32_s(cw)
	bi = base.I64_extend_i32_s(cz)
	aH = base.I64_extend_i32_s(cA * Q)
	bj = base.I64_extend_i32_s(cC)
	bk = base.I64_extend_i32_s(cF)
	bl = base.I64_extend_i32_s(cy * Q)
	dD = W*bb + t*x + ae*y + ao*bd + aG*z + bl*be + aH*A + ap*bf + af*w + X*ba
	aq = 33554432
	dE = dD + aq
	ar = 26
	dF = W*x + t*bg + ae*bh + ao*y + aG*bi + bc*z + aH*bj + ap*A + af*bk + X*w + dE>>(uint(ar)%64)
	bm = 16777216
	dG = dF + bm
	bn = 25
	dH = W*ba + t*w + ae*x + ao*bb + aG*y + bc*bd + bY*z + ap*be + af*A + X*bf + dG>>(uint(bn)%64)
	dI = dH + aq
	bo = 4227858432
	fl = dH - dI&bo
	*U(p.Add(a, v(u(b))+24)) = u(fl)
	b7 = base.I64_extend_i32_s(cv * Q)
	bZ = base.I64_extend_i32_s(cx * Q)
	dJ = base.I64_extend_i32_s(cu * Q)
	dK = base.I64_extend_i32_s(cs*Q)*be + t*z + dJ*A + b7*bf + bZ*w + bl*ba + aH*x + ap*bb + af*y + X*bd
	dL = dK + aq
	dM = W*z + t*bi + dJ*bj + b7*A + bZ*bk + bl*w + aH*bg + ap*x + af*bh + X*y + dL>>(uint(ar)%64)
	dN = dM + bm
	dO = W*bd + t*y + ae*z + b7*be + A*bZ + bl*bf + aH*w + ap*ba + af*x + X*bb + dN>>(uint(bn)%64)
	dP = dO + aq
	fm = dO - dP&bo
	*U(p.Add(a, v(u(b))+8)) = u(fm)
	b8 = base.I64_extend_i32_s(cB)
	dQ = W*w + t*bk + ae*bg + ao*x + aG*bh + bc*y + bY*bi + z*b8 + af*bj + X*A + dI>>(uint(ar)%64)
	dR = dQ + bm
	bp = 4261412864
	fn = dQ - dR&bp
	*U(p.Add(a, v(u(b))+28)) = u(fn)
	dS = W*y + t*bh + ae*bi + ao*z + bZ*bj + bl*A + aH*bk + ap*w + af*bg + X*x + dP>>(uint(ar)%64)
	dT = dS + bm
	fo = dS - dT&bp
	*U(p.Add(a, v(u(b))+12)) = u(fo)
	dU = base.I64_extend_i32_s(cD)
	dV = W*bf + t*A + ae*w + ao*ba + aG*x + bc*bb + bY*y + b8*bd + z*dU + X*be + dR>>(uint(bn)%64)
	dW = dV + aq
	fp = dV - dW&bo
	*U(p.Add(a, v(u(b))+32)) = u(fp)
	dX = -67108864
	dY = dT>>(uint(bn)%64) + (dD - dE&dX)
	dZ = dY + aq
	fq = dF - dG&bp + j(v(dZ)>>(uint(ar)%64))
	*U(p.Add(a, v(u(b))+20)) = u(fq)
	fr = dY - dZ&bo
	*U(p.Add(a, v(u(b))+16)) = u(fr)
	d0 = W*A + t*bj + ae*bk + ao*w + aG*bg + bc*x + bY*bh + b8*y + dU*bi + z*base.I64_extend_i32_s(cE) + dW>>(uint(ar)%64)
	d1 = d0 + bm
	fs = d0 - d1&bp
	*U(p.Add(a, v(u(b))+36)) = u(fs)
	d2 = d1>>(uint(bn)%64)*19 + (dK - dL&dX)
	d3 = d2 + aq
	ft = dM - dN&bp + j(v(d3)>>(uint(ar)%64))
	*U(p.Add(a, v(u(b))+4)) = u(ft)
	fu = d2 - d3&bo
	*U(p.Add(a, u(b))) = u(fu)
	b4 = 120
	d = l0 + b4
	f = l2 + b4
	g = l1 + b4
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Y = base.I64_extend_i32_s(cG)
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	aP = 1
	bq = base.I64_extend_i32_s(cH << (uint(aP) % 32))
	B = j(*I(p.Add(a, u(g))))
	C = j(*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	ag = base.I64_extend_i32_s(cI)
	D = j(*I(p.Add(a, v(u(f))+16)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	as = base.I64_extend_i32_s(cJ)
	cK = *I(p.Add(a, v(u(f))+12))
	br = base.I64_extend_i32_s(cK << (uint(aP) % 32))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	aI = base.I64_extend_i32_s(cL)
	E = j(*I(p.Add(a, v(u(f))+8)))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	bs = base.I64_extend_i32_s(cM)
	cN = *I(p.Add(a, v(u(f))+4))
	bt = base.I64_extend_i32_s(cN << (uint(aP) % 32))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	b0 = base.I64_extend_i32_s(cO)
	F = j(*I(p.Add(a, u(f))))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	R = 19
	at = base.I64_extend_i32_s(cP * R)
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	bu = base.I64_extend_i32_s(cQ << (uint(aP) % 32))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	ah = base.I64_extend_i32_s(cR * R)
	G = j(*I(p.Add(a, v(u(f))+32)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	Z = base.I64_extend_i32_s(cS * R)
	cT = *I(p.Add(a, v(u(f))+28))
	bv = base.I64_extend_i32_s(cT << (uint(aP) % 32))
	bw = base.I64_extend_i32_s(cH)
	bx = base.I64_extend_i32_s(cK)
	by = base.I64_extend_i32_s(cN)
	aJ = base.I64_extend_i32_s(cO * R)
	bz = base.I64_extend_i32_s(cQ)
	bA = base.I64_extend_i32_s(cT)
	bB = base.I64_extend_i32_s(cM * R)
	d4 = Y*br + B*D + ag*E + as*bt + aI*F + bB*bu + aJ*G + at*bv + ah*C + Z*bq
	au = 33554432
	d5 = d4 + au
	av = 26
	d6 = Y*D + B*bw + ag*bx + as*E + aI*by + bs*F + aJ*bz + at*G + ah*bA + Z*C + d5>>(uint(av)%64)
	bC = 16777216
	d7 = d6 + bC
	bD = 25
	d8 = Y*bq + B*C + ag*D + as*br + aI*E + bs*bt + b0*F + at*bu + ah*G + Z*bv + d7>>(uint(bD)%64)
	d9 = d8 + au
	bE = 4227858432
	fv = d8 - d9&bE
	*U(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = u(fv)
	b9 = base.I64_extend_i32_s(cJ * R)
	b1 = base.I64_extend_i32_s(cL * R)
	ea = base.I64_extend_i32_s(cI * R)
	eb = base.I64_extend_i32_s(cG*R)*bu + B*F + ea*G + b9*bv + b1*C + bB*bq + aJ*D + at*br + ah*E + Z*bt
	ec = eb + au
	ed = Y*F + B*by + ea*bz + b9*G + b1*bA + bB*C + aJ*bw + at*D + ah*bx + Z*E + ec>>(uint(av)%64)
	ee = ed + bC
	ef = Y*bt + B*E + ag*F + b9*bu + G*b1 + bB*bv + aJ*C + at*bq + ah*D + Z*br + ee>>(uint(bD)%64)
	eg = ef + au
	fw = ef - eg&bE
	*U(p.Add(a, v(u(d))+8)) = u(fw)
	ca = base.I64_extend_i32_s(cP)
	eh = Y*C + B*bA + ag*bw + as*D + aI*bx + bs*E + b0*by + F*ca + ah*bz + Z*G + d9>>(uint(av)%64)
	ei = eh + bC
	bF = 4261412864
	fx = eh - ei&bF
	*U(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = u(fx)
	ej = Y*E + B*bx + ag*by + as*F + b1*bz + bB*G + aJ*bA + at*C + ah*bw + Z*D + eg>>(uint(av)%64)
	ek = ej + bC
	fy = ej - ek&bF
	*U(p.Add(a, v(u(d))+12)) = u(fy)
	el = base.I64_extend_i32_s(cR)
	em = Y*bv + B*G + ag*C + as*bq + aI*D + bs*br + b0*E + ca*bt + F*el + Z*bu + ei>>(uint(bD)%64)
	en = em + au
	fz = em - en&bE
	*U(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = u(fz)
	eo = -67108864
	ep = ek>>(uint(bD)%64) + (d4 - d5&eo)
	eq = ep + au
	fA = d6 - d7&bF + j(v(eq)>>(uint(av)%64))
	*U(p.Add(a, v(u(d))+20)) = u(fA)
	fB = ep - eq&bE
	*U(p.Add(a, v(u(d))+16)) = u(fB)
	er = Y*G + B*bz + ag*bA + as*C + aI*bw + bs*D + b0*bx + ca*E + el*by + F*base.I64_extend_i32_s(cS) + en>>(uint(av)%64)
	es = er + bC
	fC = er - es&bF
	*U(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = u(fC)
	et = es>>(uint(bD)%64)*19 + (eb - ec&eo)
	eu = et + au
	fD = ed - ee&bF + j(v(eu)>>(uint(av)%64))
	*U(p.Add(a, v(u(d))+4)) = u(fD)
	fE = et - eu&bE
	*U(p.Add(a, u(d))) = u(fE)
	cU = 80
	h = l1 + cU
	k = l2 + cU
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	aa = base.I64_extend_i32_s(cV)
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	aQ = 1
	bG = base.I64_extend_i32_s(cW << (uint(aQ) % 32))
	H = j(*I(p.Add(a, u(k))))
	J = j(*I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4))))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	ai = base.I64_extend_i32_s(cX)
	K = j(*I(p.Add(a, v(u(h))+16)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	aw = base.I64_extend_i32_s(cY)
	cZ = *I(p.Add(a, v(u(h))+12))
	bH = base.I64_extend_i32_s(cZ << (uint(aQ) % 32))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	aK = base.I64_extend_i32_s(c0)
	L = j(*I(p.Add(a, v(u(h))+8)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	bI = base.I64_extend_i32_s(c1)
	c2 = *I(p.Add(a, v(u(h))+4))
	bJ = base.I64_extend_i32_s(c2 << (uint(aQ) % 32))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4)))
	b2 = base.I64_extend_i32_s(c3)
	N = j(*I(p.Add(a, u(h))))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	S = 19
	ax = base.I64_extend_i32_s(c4 * S)
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 36, 4)))
	bK = base.I64_extend_i32_s(c5 << (uint(aQ) % 32))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	aj = base.I64_extend_i32_s(c6 * S)
	O = j(*I(p.Add(a, v(u(h))+32)))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 4)))
	ab = base.I64_extend_i32_s(c7 * S)
	c8 = *I(p.Add(a, v(u(h))+28))
	bL = base.I64_extend_i32_s(c8 << (uint(aQ) % 32))
	bM = base.I64_extend_i32_s(cW)
	bN = base.I64_extend_i32_s(cZ)
	bO = base.I64_extend_i32_s(c2)
	aL = base.I64_extend_i32_s(c3 * S)
	bP = base.I64_extend_i32_s(c5)
	bQ = base.I64_extend_i32_s(c8)
	bR = base.I64_extend_i32_s(c1 * S)
	ev = aa*bH + H*K + ai*L + aw*bJ + aK*N + bR*bK + aL*O + ax*bL + aj*J + ab*bG
	ay = 33554432
	ew = ev + ay
	az = 26
	ex = aa*K + H*bM + ai*bN + aw*L + aK*bO + bI*N + aL*bP + ax*O + aj*bQ + ab*J + ew>>(uint(az)%64)
	bS = 16777216
	ey = ex + bS
	bT = 25
	ez = aa*bG + H*J + ai*K + aw*bH + aK*L + bI*bJ + b2*N + ax*bK + aj*O + ab*bL + ey>>(uint(bT)%64)
	eA = ez + ay
	bU = 4227858432
	fF = ez - eA&bU
	*U(p.Add(a, v(u(l0))+24)) = u(fF)
	cb = base.I64_extend_i32_s(cY * S)
	b3 = base.I64_extend_i32_s(c0 * S)
	eB = base.I64_extend_i32_s(cX * S)
	eC = base.I64_extend_i32_s(cV*S)*bK + H*N + eB*O + cb*bL + b3*J + bR*bG + aL*K + ax*bH + aj*L + ab*bJ
	eD = eC + ay
	eE = aa*N + H*bO + eB*bP + cb*O + b3*bQ + bR*J + aL*bM + ax*K + aj*bN + ab*L + eD>>(uint(az)%64)
	eF = eE + bS
	eG = aa*bJ + H*L + ai*N + cb*bK + O*b3 + bR*bL + aL*J + ax*bG + aj*K + ab*bH + eF>>(uint(bT)%64)
	eH = eG + ay
	fG = eG - eH&bU
	*U(p.Add(a, v(u(l0))+8)) = u(fG)
	cc = base.I64_extend_i32_s(c4)
	eI = aa*J + H*bQ + ai*bM + aw*K + aK*bN + bI*L + b2*bO + N*cc + aj*bP + ab*O + eA>>(uint(az)%64)
	eJ = eI + bS
	bV = 4261412864
	fH = eI - eJ&bV
	*U(p.Add(a, v(u(l0))+28)) = u(fH)
	eK = aa*L + H*bN + ai*bO + aw*N + b3*bP + bR*O + aL*bQ + ax*J + aj*bM + ab*K + eH>>(uint(az)%64)
	eL = eK + bS
	fI = eK - eL&bV
	*U(p.Add(a, v(u(l0))+12)) = u(fI)
	eM = base.I64_extend_i32_s(c6)
	eN = aa*bL + H*O + ai*J + aw*bG + aK*K + bI*bH + b2*L + cc*bJ + N*eM + ab*bK + eJ>>(uint(bT)%64)
	eO = eN + ay
	fJ = eN - eO&bU
	*U(p.Add(a, v(u(l0))+32)) = u(fJ)
	eP = -67108864
	eQ = eL>>(uint(bT)%64) + (ev - ew&eP)
	eR = eQ + ay
	fK = ex - ey&bV + j(v(eR)>>(uint(az)%64))
	*U(p.Add(a, v(u(l0))+20)) = u(fK)
	fL = eQ - eR&bU
	*U(p.Add(a, v(u(l0))+16)) = u(fL)
	eS = aa*O + H*bP + ai*bQ + aw*J + aK*bM + bI*K + b2*bN + cc*L + eM*bO + N*base.I64_extend_i32_s(c7) + eO>>(uint(az)%64)
	eT = eS + bS
	fM = eS - eT&bV
	*U(p.Add(a, v(u(l0))+36)) = u(fM)
	eU = eT>>(uint(bT)%64)*19 + (eC - eD&eP)
	eV = eU + ay
	fN = eE - eF&bV + j(v(eV)>>(uint(az)%64))
	*U(p.Add(a, v(u(l0))+4)) = u(fN)
	fO = eU - eV&bU
	*U(p.Add(a, u(l0))) = u(fO)
	aR = 0
	for {
		if aR == 40 {
			break
		}
		c9 = l0 + aR
		e1 = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 0, 4)))
		e2 = *I(p.Add(a, u(c9)))
		*I(p.Add(a, base.MemoryEA(m, v(u(aM+aR)), 0, 4))) = e1 + e2
		aR = aR + 4
		continue
		break
	}
	aC = 0
	for {
		if aC == 40 {
			break
		}
		e3 = *I(p.Add(a, base.MemoryEA(m, v(u(c+aC)), 0, 4)))
		e4 = *I(p.Add(a, base.MemoryEA(m, v(u(b+aC)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+aC)), 0, 4))) = e3 - e4
		aC = aC + 4
		continue
		break
	}
	aS = 0
	for {
		if aS == 40 {
			break
		}
		da = b + aS
		e5 = *I(p.Add(a, base.MemoryEA(m, v(u(da)), 0, 4)))
		e6 = *I(p.Add(a, base.MemoryEA(m, v(u(c+aS)), 0, 4)))
		*I(p.Add(a, u(da))) = e5 + e6
		aS = aS + 4
		continue
		break
	}
	aD = 0
	for {
		if aD == 40 {
			break
		}
		e7 = *I(p.Add(a, base.MemoryEA(m, v(u(d+aD)), 0, 4)))
		e8 = *I(p.Add(a, base.MemoryEA(m, v(u(aM+aD)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c+aD)), 0, 4))) = e7 + e8
		aD = aD + 4
		continue
		break
	}
	aT = 0
	for {
		if aT == 40 {
			break
		}
		db = d + aT
		e9 = *I(p.Add(a, base.MemoryEA(m, v(u(aM+aT)), 0, 4)))
		fa = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 0, 4)))
		*I(p.Add(a, u(db))) = e9 - fa
		aT = aT + 4
		continue
		break
	}
	m.G0 = aM + 48
	return
}
func Fn2693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, k, l, g, n, h, j, o, q, r, s, b i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 496, 4)))
	if e == 0 {
		b = c
		goto a
	}
	if u(l3) < 16 {
		b = c
		goto a
	}
	if l2 == 0 {
		b = c
		goto a
	}
	if l1 == 0 {
		b = c
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 500, 4)))
	if f == 0 {
		b = c
		goto a
	}
	if u(l3) < 16777217 {
		goto d
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	Fn2573(m, 523884, 3360, 232473)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	g = 0
	Fn2574(m, 6, 191, g, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	return 0
a:
	return b
d:
	h = l0 + 32
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 512, 4)))
	if j == 0 {
		goto e
	}
	m.T0[j].(func(*base.Module, i, i, i, i, i, i))(m, l2, l1, l3, e, f, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
c:
	b = 1
	goto a
b:
	return 0
e:
	q = *I(p.Add(a, v(u(l0))+8))
	r = Fn4113(m, d+496, h, l2, l1, l3, q)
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
func Fn2834(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, d, q, r, c, s, t, e, f, g, h, w, k, x, y i
	var l i
	var n j
	o = m.G0
	b = o - 64
	m.G0 = b
	d = Fn2632(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	r = Fn3819(m, d, 366773)
	a = m.M
	if r == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	c = b + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(c))+8)) = b + 12
	*I(p.Add(a, v(u(c))+4)) = 2
	*I(p.Add(a, u(c))) = 366773
	*I(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 4))) = 0
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 8))) = n
	s = Fn2630(m, l0, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = -1
	f = *I(p.Add(a, v(u(b))+12))
	if u(f+1) < 2 {
		goto c
	}
	g = f
d:
	if s != 1 {
		goto e
	}
	h = g
f:
	l = h
g:
	m.G0 = b + 64
	return l
b:
	if l0 != 0 {
		goto h
	}
	k = 0
i:
	x = Fn2821(m, k)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		l = x
		goto g
	}
a:
	return 0
c:
	g = e
	goto d
e:
	h = e
	goto f
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = w
	goto i
}
func Fn3166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, e, g, h, j, k, l, d, n, o, q, r, c i
	f = m.G0
	b = f - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	e = Fn3147(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if e < 1 {
		c = e
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if h != 2 {
		c = 0
		goto b
	}
	if l0 == 7 {
		goto d
	}
	if l0 != 1 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	k = Fn4140(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l2))+20)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = k
c:
	d = Fn3145(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l0 != 7 {
		c = d
		goto b
	}
	if d < 1 {
		c = d
		goto b
	}
	o = *I(p.Add(a, v(u(b))+12))
	q = Fn4143(m, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 0
	*I(p.Add(a, v(u(l2))+20)) = q
	c = d
b:
	m.G0 = b + 16
	return c
a:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4))) = 50
	*I(p.Add(a, v(u(l2))+24)) = b + 12
	*I(p.Add(a, v(u(b))+12)) = l2 + 40
	goto c
}
func Fn4571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, b, e, x, y, c, z, f, A, B, g, C, h, D, E, l i
	var F, n, o, q, G, H, r, K, s, t, d i
	var L, N j
	_ = x
	w = m.G0
	b = w - 32
	m.G0 = b
	e = b + 12
	if e != 0 {
		goto c
	}
d:
	c = 0
	if l0 == c {
		d = c
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = Fn1206(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	if f == 0 {
		d = c
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	g = Fn1206(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = g
	if g == 0 {
		d = c
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	D = Fn1024(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = D
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = o
	q = *I(p.Add(a, v(u(l0))+12))
	if q == 0 {
		goto g
	}
	G = Fn1024(m, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = G
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = t
	d = 1
b:
	m.G0 = b + 32
	return d
c:
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 9588264, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = y
	L = *J(p.Add(a, k[0]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = L
	N = *J(p.Add(a, k[1]))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = N
	goto d
a:
	return 0
e:
	l = b + 12
	if l != 0 {
		goto i
	}
	n = 20
j:
	o = n
	goto f
i:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	n = F
	goto j
g:
	r = b + 12
	if r != 0 {
		goto k
	}
	s = 1
l:
	t = s
	goto h
k:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	s = K
	goto l
}
func Fn4950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, b, k, l, n, C, o, d, D, E, e, q, r, f, F, s i
	var G, t, w, x, g, H, K, h, L, N, O, y, P, Q, z, R i
	var T, U, A i
	var c j
	B = m.G0
	b = B - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = l3
	if l1 != 0 {
		goto b
	}
	k = b + 32
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*I(p.Add(a, u(k))) = l0
	*J(p.Add(a, v(u(b))+8)) = c
	*I(p.Add(a, v(u(b))+28)) = 14759616
b:
	l = b + 44
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	C = Fn9481(m, n, 1409531, 9)
	a = m.M
	if C != 0 {
		e = 0
		goto c
	}
	o = n + 8
d:
	d = o + 1
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	E = Fn3553(m, D, 8)
	a = m.M
	if E != 0 {
		o = d
		goto d
	}
	*I(p.Add(a, u(l))) = d
	e = 1
c:
	q = b + 44
	r = 4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	F = Fn9481(m, f, 1028364, r)
	a = m.M
	if F == 0 {
		t = r
		w = 1
		goto e
	}
	s = 5
	G = Fn9481(m, f, 1028586, s)
	a = m.M
	if G != 0 {
		h = 0
		goto f
	}
	t = s
	w = 2
e:
	x = t + f + -1
g:
	g = x + 1
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	K = Fn3553(m, H, 8)
	a = m.M
	if K != 0 {
		x = g
		goto g
	}
	*I(p.Add(a, u(q))) = g
	h = w
f:
	if h == 0 {
		goto h
	}
	L = Fn4140(m, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(b))+44))
	if l1 != 0 {
		goto i
	}
	y = b + 8
j:
	P = Fn4948(m, L, O, e, h, y)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	A = P
k:
	m.G0 = b + 48
	return A
h:
	if l1 != 0 {
		goto l
	}
	z = b + 8
m:
	R = *I(p.Add(a, v(u(b))+44))
	T = Fn4949(m, l0, z, l2, e, R)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		A = T
		goto k
	}
a:
	return 0
i:
	y = l1
	goto j
l:
	z = l1
	goto m
}
func Fn6037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, g, h, j, k, c, d, b, f, o, l, q, n, r i
	e = l0 + 128
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 4)))
	if g != 0 {
		goto b
	}
	h = l0 + 32
	j = l0 + 384
	k = l0 + 256
	c = l1
	d = l2
	b = l3
c:
	if u(b) < 1073741824 {
		goto d
	}
	f = 1073741824
	o = i(*B(p.Add(a, v(u(l0))+80)))
	l = 1
	Fn3611(m, d, c, f, e, k, j, h, i(u(o)>>(uint(l)%32))&l)
	a = m.M
	c = c + f
	d = d + f
	b = b + -1073741824
	goto c
a:
	return 1
b:
	m.T0[g].(func(*base.Module, i, i, i, i, i))(m, l2, l1, l3, e, l0+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	goto a
d:
	if b == 0 {
		goto a
	}
	q = i(*B(p.Add(a, v(u(l0))+80)))
	n = 1
	Fn3611(m, d, c, b, e, k, j, h, i(u(q)>>(uint(n)%32))&n)
	a = m.M
	goto a
e:
	return 0
}
func Fn6476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, h, j, k, d, l, e, n, o, q, r, c, s, t, f, w i
	var x, g i
	b = Fn1070(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 461, 133665)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 57, 524301, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
b:
	e = b + 8
	if l1 != 920 {
		goto c
	}
	n = Fn1648(m, l0, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
	if 0 < c {
		goto e
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 520283, 471, 133665)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 57, 524301, f, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn1071(m, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return 0
	}
a:
	return 0
c:
	q = Fn1644(m, l0, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
	goto d
e:
	g = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = g
	return 1
}
func Fn7073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, e, c, d, h, k, l, n, o i
	var f, q, r j
	g = m.G0
	b = g - 112
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = l0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(c))+8)) = b + 108
	*I(p.Add(a, v(u(c))+4)) = 1
	*I(p.Add(a, u(c))) = 313908
	d = b + 12
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(d))+8)) = b + 104
	*I(p.Add(a, v(u(d))+4)) = 1
	*I(p.Add(a, u(d))) = 275364
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = f
	q = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = q
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = h
	*J(p.Add(a, v(u(b))+72)) = f
	r = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+52)) = r
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 68, 4)))
	l = *I(p.Add(a, v(u(e))+64))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, b+32, k)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	m.G0 = b + 112
	return n
}
func Fn7087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var c, a, j, e, g, k, h, l, n, f, o, q, r, s, b, t i
	var d i
	c = 0
	if l1&7 == c {
		d = c
		goto c
	}
	if l0 == 0 {
		d = c
		goto c
	}
	a = Fn3798(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if a == 0 {
		d = c
		goto c
	}
	if l1&132 == 0 {
		goto e
	}
	e = 0
	g = Fn1653(m, l0, a, e)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l1&3 == 0 {
		goto f
	}
	if g == 0 {
		b = e
		goto b
	}
g:
	h = 0
	l = Fn1654(m, l0, a, h, l1&1)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		b = h
		goto b
	}
d:
	f = Fn3811(m, a)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f != 0 {
		goto h
	}
	b = 0
b:
	Fn3799(m, a)
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = b
c:
	return d
a:
	return 0
e:
	if l1&3 == 0 {
		goto d
	}
	goto g
f:
	if g == 0 {
		b = e
		goto b
	}
	goto d
h:
	q = m.T0[l2].(func(*base.Module, i, i) i)(m, f, l3)
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn3882(m, f)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = q
	goto b
}
func Fn7110(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, e, c, d, h, k, l, n, o i
	var f, q, r j
	g = m.G0
	b = g - 112
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = l0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(c))+8)) = b + 108
	*I(p.Add(a, v(u(c))+4)) = 1
	*I(p.Add(a, u(c))) = 313908
	d = b + 12
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(d))+8)) = b + 104
	*I(p.Add(a, v(u(d))+4)) = 1
	*I(p.Add(a, u(d))) = 275364
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = f
	q = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = q
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = h
	*J(p.Add(a, v(u(b))+72)) = f
	r = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+52)) = r
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	l = *I(p.Add(a, v(u(e))+52))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, b+32, k)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	m.G0 = b + 112
	return n
}
func Fn7243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, e, c, d, h, k, l, n, o i
	var f, q, r j
	g = m.G0
	b = g - 112
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = l0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(c))+8)) = b + 108
	*I(p.Add(a, v(u(c))+4)) = 1
	*I(p.Add(a, u(c))) = 313908
	d = b + 12
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(d))+8)) = b + 104
	*I(p.Add(a, v(u(d))+4)) = 1
	*I(p.Add(a, u(d))) = 275364
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = f
	q = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = q
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = h
	*J(p.Add(a, v(u(b))+72)) = f
	r = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+52)) = r
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	l = *I(p.Add(a, v(u(e))+48))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, b+32, k)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	m.G0 = b + 112
	return n
}
func Fn7389(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, r, b, s, t, w, x, j, k, y, g, d, l, z, e, n i
	var o, A, B, C, D, E, F, f, q, G, c i
	_ = G
	h = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h
	t = Fn7347(m, l0, l1, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		c = h
		goto b
	}
	x = *I(p.Add(a, v(u(b))+12))
	if x != 0 {
		c = 1
		goto b
	}
	j = *I(p.Add(a, u(l0)))
	if j == 0 {
		goto e
	}
	k = 0
	y = Fn9558(m, j)
	a = m.M
	if base.B2i32(y == k) == 0 {
		c = k
		goto b
	}
e:
	g = 0
	if l1 == g {
		e = g
		goto c
	}
	d = l1
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if l == 0 {
		e = g
		goto c
	}
	z = Fn9471(m, 66308, l)
	a = m.M
	if z != 0 {
		goto g
	}
	e = d
c:
	if e == 0 {
		goto h
	}
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if o == 0 {
		f = n
		goto d
	}
	A = Fn2817(m, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn3859(m, e, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		f = n
		goto d
	}
h:
	E = Fn7346(m, l0, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = E
d:
	q = *I(p.Add(a, u(l0)))
	if q == 0 {
		c = f
		goto b
	}
	G = Fn9562(m, q)
	a = m.M
	c = f
b:
	m.G0 = b + 16
	return c
a:
	return 0
g:
	d = d + 20
	goto f
}
func Fn7469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, t, w, c, e, x, f, y, h, j, z, k, l, A, C, D i
	var E, n, g, F, o, G, H, J, K, q, L, r, d i
	s = Fn7458(m, l0, l2, 3204, l3, l4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		d = 0
		goto b
	}
	if l1 == 0 {
		goto c
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if w == 0 {
		goto e
	}
	c = l0 + 284
	e = l1
f:
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	f = Fn3556(m, x)
	a = m.M
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	h = Fn3556(m, y)
	a = m.M
	if f != h {
		k = h
		goto g
	}
	j = 1
	z = i(*B(p.Add(a, u(c))))
	if z != 0 {
		c = c + j
		e = e + j
		goto f
	}
	k = f
g:
	if f-k == 0 {
		goto c
	}
e:
	l = 0
	A = Fn7479(m, l0, l1, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A == 0 {
		d = l
		goto b
	}
c:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	E = D & 253
	*B(p.Add(a, v(u(l0))+16)) = b(E)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	if n != 0 {
		o = n
		goto d
	}
	g = Fn2607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+340)) = g
	if g != 0 {
		o = g
		goto d
	}
	q = 0
h:
	Fn2608(m, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = 0
	*I(p.Add(a, v(u(l0))+340)) = r
	d = r
b:
	return d
a:
	return 0
d:
	G = *I(p.Add(a, v(u(l0))+336))
	H = Fn2610(m, o, G, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		d = 1
		goto b
	}
	K = *I(p.Add(a, v(u(l0))+340))
	q = K
	goto h
}
func Fn7540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, t, w, c, e, x, f, y, h, j, z, k, l, A, C, D i
	var E, n, g, F, o, G, H, J, K, q, L, r, d i
	s = Fn7529(m, l0, l2, 3266, l3, l4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		d = 0
		goto b
	}
	if l1 == 0 {
		goto c
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if w == 0 {
		goto e
	}
	c = l0 + 280
	e = l1
f:
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	f = Fn3556(m, x)
	a = m.M
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	h = Fn3556(m, y)
	a = m.M
	if f != h {
		k = h
		goto g
	}
	j = 1
	z = i(*B(p.Add(a, u(c))))
	if z != 0 {
		c = c + j
		e = e + j
		goto f
	}
	k = f
g:
	if f-k == 0 {
		goto c
	}
e:
	l = 0
	A = Fn7550(m, l0, l1, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A == 0 {
		d = l
		goto b
	}
c:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	E = D & 253
	*B(p.Add(a, v(u(l0))+16)) = b(E)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	if n != 0 {
		o = n
		goto d
	}
	g = Fn2607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+336)) = g
	if g != 0 {
		o = g
		goto d
	}
	q = 0
h:
	Fn2608(m, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = 0
	*I(p.Add(a, v(u(l0))+336)) = r
	d = r
b:
	return d
a:
	return 0
d:
	G = *I(p.Add(a, v(u(l0))+332))
	H = Fn2610(m, o, G, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		d = 1
		goto b
	}
	K = *I(p.Add(a, v(u(l0))+336))
	q = K
	goto h
}
func Fn7634(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, o, c, q, d, e, r, f, s, g, t, h, w, j, k, l i
	var x, y, n i
	_ = t
	b = Fn3731(m, 16, 528173, 220)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		n = 0
		goto d
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*J(p.Add(a, v(u(b))+4)) = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(b))) = q
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == c {
		goto e
	}
	e = Fn3747(m, d, 528173, 229)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = e
	if e == 0 {
		goto b
	}
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == 0 {
		j = c
		goto f
	}
	s = Fn5691(m)
	a = m.M
	if s != 0 {
		goto g
	}
	h = 0
h:
	if h == 0 {
		goto b
	}
	w = *I(p.Add(a, v(u(l0))+8))
	j = w
f:
	*I(p.Add(a, v(u(b))+8)) = j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if k == 0 {
		goto c
	}
	l = Fn3068(m, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = l
	if l != 0 {
		goto c
	}
b:
	Fn7633(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = 0
d:
	return n
c:
	return b
a:
	return 0
g:
	g = 1
	t = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(g)))
	h = g
	goto h
}
func Fn7655(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, h, c, g, j, k, l, f, n, o, q, r, s, t, w, x i
	var y, z, d i
	e = 0
	h = m.G0
	c = h - 80
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = e
	if l0 == 0 {
		d = e
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if g == 0 {
		d = e
		goto a
	}
	j = i(*B(p.Add(a, v(u(l0))+16)))
	if j&16 != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	Fn2573(m, 528226, 1160, 313637)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	f = 0
	Fn2574(m, 57, 237, f, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	d = f
a:
	m.G0 = c + 80
	return d
c:
	o = Fn2617(m, g, c+16, c+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o == 0 {
		d = e
		goto a
	}
	r = i(*B(p.Add(a, v(u(l0))+16)))
	s = r & 199
	*B(p.Add(a, v(u(l0))+16)) = b(s)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	x = *I(p.Add(a, v(u(c))+12))
	y = Fn7656(m, l0, t, w, c+16, x)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		d = y
		goto a
	}
b:
	return 0
}
func Fn8437(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, c, l, n, o, q, r, s, t, w, x, e, f, g, d i
	var h i
	var y j
	_ = x
	k = m.G0
	if l1 == l2 {
		h = l1
		goto c
	}
	b = l1
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if 127 < u(c) {
		g = c
		goto e
	}
	l = base.AtomicLoad32_8u(m, i(0), i(17640228))
	if l&1 != 0 {
		goto b
	}
	n = Fn8947(m, 17640228)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	q = Fn9273(m, 2147483647, 1005282, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4))) = q
	Fn8949(m, 17640228)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	x = *I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4)))
	e = *I(p.Add(a, u(b)))
	if u(c+-97) < 26 {
		goto g
	}
	f = e
h:
	g = f
e:
	*I(p.Add(a, u(b))) = g
	d = b + 4
	if d != l2 {
		b = d
		goto d
	}
	h = d
c:
	return h
a:
	return 0
f:
	s = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	Fn8950(m, 17640228)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	goto a
g:
	f = e + -32
	goto h
}
func Fn8439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, c, l, n, o, q, r, s, t, w, x, e, f, g, d i
	var h i
	var y j
	_ = x
	k = m.G0
	if l1 == l2 {
		h = l1
		goto c
	}
	b = l1
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if 127 < u(c) {
		g = c
		goto e
	}
	l = base.AtomicLoad32_8u(m, i(0), i(17640228))
	if l&1 != 0 {
		goto b
	}
	n = Fn8947(m, 17640228)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	q = Fn9273(m, 2147483647, 1005282, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4))) = q
	Fn8949(m, 17640228)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	x = *I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4)))
	e = *I(p.Add(a, u(b)))
	if u(c+-65) < 26 {
		goto g
	}
	f = e
h:
	g = f
e:
	*I(p.Add(a, u(b))) = g
	d = b + 4
	if d != l2 {
		b = d
		goto d
	}
	h = d
c:
	return h
a:
	return 0
f:
	s = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	Fn8950(m, 17640228)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	goto a
g:
	f = e + 32
	goto h
}
func Fn8643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, j, c, s, l, f, g, n, o, t, w, d, x, q, r, y i
	var z, A i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(j+-4072) <= 4294963207 {
		goto b
	}
	f = j
	g = e
c:
	n = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 5, 2))))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = g + f
	*I(p.Add(a, base.MemoryEA(m, v(u(d+20)), 0, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 4))) = w
	x = 14
	*B(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 1))) = b(x)
	q = d + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 9706124
	r = d + 13
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))))
	z = t&192 | y&61440 | 1280
	*H(p.Add(a, u(r))) = h(z)
	return q
d:
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9055(m, 4096)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l
	*I(p.Add(a, u(c))) = e
	*I(p.Add(a, v(u(l0))+v(k[2]))) = c
	f = l
	g = c
	goto c
a:
	return 0
}
func Fn8696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, l, c, r, n, f, g, s, t, d, w, o, q, x, y, z i
	var A j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(l+-4056) <= 4294963207 {
		goto b
	}
	f = l
	g = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + 32
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 2))))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = g + f
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = t
	w = 66
	*B(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 1))) = b(w)
	o = d + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9697260
	q = d + 13
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	y = s&63 | x&61440 | 1344
	*H(p.Add(a, u(q))) = h(y)
	return o
d:
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9055(m, 4096)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = n
	*I(p.Add(a, u(c))) = e
	*I(p.Add(a, v(u(l0))+v(k[2]))) = c
	f = n
	g = c
	goto c
a:
	return 0
}
func Fn8711(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, d, q, l, f, g, c, r, s, n, o, t, w, x i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(j+-4056) <= 4294963207 {
		goto b
	}
	f = j
	g = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + 32
	c = g + f
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = r
	s = 60
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))) = b(s)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = 10
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 1553058
	n = c + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 9698344
	o = c + 13
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	w = t&61440 | 1344
	*H(p.Add(a, u(o))) = h(w)
	return n
d:
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = Fn9055(m, 4096)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l
	*I(p.Add(a, u(d))) = e
	*I(p.Add(a, v(u(l0))+v(k[2]))) = d
	f = l
	g = d
	goto c
a:
	return 0
}
func Fn8719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, l, c, r, n, f, g, s, t, d, w, o, q, x, y, z i
	var A j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(l+-4056) <= 4294963207 {
		goto b
	}
	f = l
	g = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + 32
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 2))))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = g + f
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+20)), 0, 8))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4))) = t
	w = 68
	*B(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 1))) = b(w)
	o = d + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9698016
	q = d + 13
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	y = s&63 | x&61440 | 1344
	*H(p.Add(a, u(q))) = h(y)
	return o
d:
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9055(m, 4096)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = n
	*I(p.Add(a, u(c))) = e
	*I(p.Add(a, v(u(l0))+v(k[2]))) = c
	f = n
	g = c
	goto c
a:
	return 0
}
func Fn9373(m *base.Module, l0 int32) int32 {
	var C u
	a := m.M
	var D, E, F, G, f, o, c, q, H, r, s, t, b, w, J, x i
	var K, y, g, z, A, L, N, O, P, Q, h, j, R, S, T, V i
	var W, l, d, X, Y, Z, e, n, aa, ab i
	_, _ = T, Z
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if 0 <= D {
		goto e
	}
	A = 1
f:
	L = Fn9376(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(l0))+12))
	P = m.T0[O].(func(*base.Module, i) i)(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if A != 0 {
		goto b
	}
	h = l0 + 72
g:
	C++
	if C&16383 == 0 {
		base.SpinRelax()
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	R = 0
	S = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(j), base.Ui32(R)))
	if j != S {
		goto g
	}
	if j&1073741824 == 0 {
		goto b
	}
	T = Fn9368(m, h, 1)
	a = m.M
b:
	V = i(*B(p.Add(a, u(l0))))
	if V&1 != 0 {
		goto h
	}
	W = *I(p.Add(a, v(u(l0))+64))
	if W == 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	if d == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 4))) = l
i:
	if l == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 124, 4))) = d
k:
	Fn9501(m, 17689320)
	a = m.M
	Z = 17689324
	e = *I(p.Add(a, v(u(l0))+52))
	n = *I(p.Add(a, v(u(l0))+48))
	if n == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 52, 4))) = e
l:
	if e == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4))) = n
m:
	aa = *I(p.Add(a, base.MemoryEA(m, 17689324, 0, 4)))
	if aa != l0 {
		goto n
	}
	*I(p.Add(a, k[3])) = e
n:
	Fn9502(m, 17689320)
	a = m.M
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn9058(m, ab)
	a = m.M
	Fn9058(m, l0)
	a = m.M
h:
	return P | L
e:
	E = *I(p.Add(a, v(u(l0))+72))
	F = m.G1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+376)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	if E&-1073741825 != f {
		goto o
	}
	z = 0
p:
	A = base.B2i32(z == 0)
	goto f
o:
	o = 1
	c = l0 + 72
	q = 0
	H = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(q), base.Ui32(f)))
	if H == q {
		g = o
		goto d
	}
	r = 0
	s = f | 1073741824
	t = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(r), base.Ui32(s)))
	if t == r {
		g = o
		goto d
	}
	b = t
q:
	if b&1073741824 == 0 {
		goto r
	}
	x = b
s:
	Fn9503(m, c, 0, x, 1)
	a = m.M
t:
	K = 0
	y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(K), base.Ui32(s)))
	if y != 0 {
		b = y
		goto q
	}
	g = 1
d:
	z = g
	goto p
r:
	w = b | 1073741824
	J = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(b), base.Ui32(w)))
	if J != b {
		goto t
	}
	x = w
	goto s
a:
	return 0
c:
	goto k
j:
	X = m.G1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+376)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 104, 4))) = d
	goto c
}
func Fn9386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l2
	d = Fn9430(m, l0, l1, l2)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d
}
func Fn9444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var j, a, d, f, g, e, k, l, n, o, h i
	j = m.G0
	a = j - 160
	m.G0 = a
	if l1 != 0 {
		goto a
	}
	d = a + 158
b:
	*I(p.Add(c, base.MemoryEA32(m, u(a), 148, 152))) = d
	f = l1 + -1
	if u(l1) < u(f) {
		goto c
	}
	g = f
d:
	*I(p.Add(c, base.MemoryEA32(m, u(a), 152, 156))) = g
	base.MemoryFill(m, a+8, i(0), i(136))
	e = -1
	*I(p.Add(c, v(u(a))+80)) = e
	*I(p.Add(c, v(u(a))+40)) = 4188
	*I(p.Add(c, v(u(a))+84)) = e
	*I(p.Add(c, v(u(a))+48)) = a + 159
	*I(p.Add(c, v(u(a))+88)) = a + 148
	if e < l1 {
		goto e
	}
	k = m.G1
	*I(p.Add(c, base.MemoryEA32(m, u(k+28), 0, 4))) = 61
	h = -1
f:
	m.G0 = a + 160
	return h
a:
	d = l0
	goto b
c:
	g = 0
	goto d
e:
	l = 0
	*B(p.Add(c, base.MemoryEA32(m, u(d), 0, 1))) = b(l)
	n = Fn9430(m, a+8, l2, l3)
	c = m.M
	o = m.ExcPending
	if o == 0 {
		h = n
		goto f
	}
	return 0
}
func Fn9509(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, d, e, f, g, o, q, r, s, t, w, h, k, l i
	var c, x, y, z, A j
	_, _, _ = q, r, w
	n = m.G0
	b = n - 48
	m.G0 = b
	h = 16
	d = b + h
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = c
	k = 24
	e = b + k
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = c
	l = 32
	f = b + l
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = c
	g = b + 40
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = c
	x = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = x
	y = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = y
	z = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 8))) = z
	A = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 8))) = A
	o = *I(p.Add(a, u(g)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+l)), 0, 4))) = o
	q = Fn9558(m, 17691416)
	a = m.M
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 14762284, 4)))
	*I(p.Add(a, u(l0))) = s
	t = *I(p.Add(a, base.MemoryEA(m, 0, 14762288, 4)))
	*I(p.Add(a, v(u(l0))+4)) = t
	w = Fn9562(m, 17691416)
	a = m.M
	m.G0 = b + 48
	return 0
}
func Fn9650(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, c, s, h, t, w, x, b, y, z, A, k, d, B, l, e i
	var C, n, f, o, q, D, g, E i
	var F j
	r = m.G0
	c = r - 32
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, u(l0)))
	t = base.I32_div_s(s-h, i(72))
	if u(l1) <= u(t) {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = base.I32_div_s(w-h, i(72))
	b = Fn9771(m, c+12, l1, x, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	A = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	d = A - k
	B = base.I32_div_s(d, i(-72))
	l = z + B*72
	if d == 0 {
		goto c
	}
	base.MemoryCopy(m, l, k, d)
c:
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(l0))) = l
	F = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*I(p.Add(a, v(u(b))+8)) = e
	C = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+4)) = F
	*I(p.Add(a, v(u(b))+12)) = C
	*I(p.Add(a, u(b))) = e
	n = *I(p.Add(a, v(u(b))+4))
	f = *I(p.Add(a, v(u(b))+8))
	if n == f {
		goto d
	}
	o = -72
	q = f - n + o
	D = base.I32_rem_u_s(q, i(72))
	*I(p.Add(a, v(u(b))+8)) = f + (D - q) + o
d:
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
b:
	return
}
func Fn9795(m *base.Module, l0 float64, l1 int64, l2 int64) float64 {
	var e, c, f, a, b, g, h, i, k d
	var l j
	if l2&2147483648 != 0 {
		l = l1 + 4602678819172646912
		c = base.F64_reinterpret_i64(l)
		f = base.F64_mul(c, l0)
		a = base.F64_add(f, c)
		if base.F64_lt(base.F64_abs(a), d(1)) == 0 {
			k = a
		} else {
			if base.F64_lt(a, d(0)) != 0 {
				b = d(-1)
			} else {
				b = d(1)
			}
			g = base.F64_add(a, b)
			h = base.F64_sub(base.F64_add(g, base.F64_add(base.F64_add(f, base.F64_sub(c, a)), base.F64_add(a, base.F64_sub(b, g)))), b)
			if base.F64_eq(h, d(0)) != 0 {
				i = base.F64_reinterpret_i64(l & j(-9223372036854775807-1))
			} else {
				i = h
			}
			k = i
		}
		return base.F64_mul(k, d(2.2250738585072014e-308))
	}
	e = base.F64_reinterpret_i64(l1 + -4544132024016830464)
	return base.F64_mul(base.F64_add(base.F64_mul(e, l0), e), d(5.486124068793689e+303))
}
func Fn9848(m *base.Module, l0 int32) {
	a := m.M
	var k, l, e, c, f, n, o, g, q, d, r, s, t, w, x, h i
	var y, z, j, A i
	_ = t
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if k == 0 {
		goto a
	}
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 2))))
	if l == 0 {
		goto a
	}
	e = 0
	c = e
	f = e
c:
	n = *I(p.Add(a, v(u(l0))+20))
	Fn9848(m, n+c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	g = f + 1
	q = i(*H(p.Add(a, v(u(l0))+24)))
	if u(g) < u(q) {
		c = c + 120
		f = g
		goto c
	}
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if d == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+52)) = 0
d:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 1))))
	if x != 1 {
		goto e
	}
	h = 0
	*I(p.Add(a, v(u(l0))+80)) = h
	*B(p.Add(a, v(u(l0))+84)) = b(h)
	y = *I(p.Add(a, v(u(l0))+68))
	Fn9058(m, y)
	a = m.M
	*J(p.Add(a, v(u(l0))+68)) = 0
e:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	if z != 1 {
		goto f
	}
	j = 0
	*I(p.Add(a, v(u(l0))+100)) = j
	*B(p.Add(a, v(u(l0))+104)) = b(j)
	A = *I(p.Add(a, v(u(l0))+88))
	Fn9058(m, A)
	a = m.M
	*J(p.Add(a, v(u(l0))+88)) = 0
f:
	return
b:
	return
}
func Fn9864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, f, g, h, k, l, n, o, q, r, s, t, w, x, d i
	var y, z, A, C i
	var D, E, F, G, H, K j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 105, 1))))
	if f != 1 {
		goto b
	}
	g = 1
	*B(p.Add(a, v(u(l0))+105)) = b(g)
b:
	h = i(*B(p.Add(a, v(u(l0))+111)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 111, 1))))
	l = h | k
	*B(p.Add(a, v(u(l0))+111)) = b(l)
	n = *I(p.Add(a, u(c)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 188, 4)))
	D = m.T0[o].(func(*base.Module, i) j)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	*J(p.Add(a, v(u(l0))+144)) = D | E
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 192, 4)))
	F = m.T0[s].(func(*base.Module, i) j)(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	*J(p.Add(a, v(u(l0))+152)) = F | G
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 191, 1))))
	if w != 1 {
		goto c
	}
	x = *I(p.Add(a, v(u(c))+184))
	if x == 0 {
		goto d
	}
c:
	d = *I(p.Add(a, v(u(c))+164))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 192, 4)))
	H = m.T0[z].(func(*base.Module, i) j)(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	K = *J(p.Add(a, v(u(l0))+152))
	*J(p.Add(a, v(u(l0))+152)) = K & (H ^ -1)
d:
	C = 1
	*B(p.Add(a, v(u(l0))+103)) = b(C)
	return 0
a:
	return 0
}
func Fn9984(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, t, q, w, x, y, z, d, e, f, g, h, j, r, s, A i
	var C, k, D, E, l, n, o, F, G, H, J, K, c i
	_ = E
	b = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if t == b {
		c = b
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	m.T0[x].(func(*base.Module, i, i))(m, q, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	if z != 0 {
		c = b
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	e = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, v(u(l0))+12))
	if e == 0 {
		o = d
		goto c
	}
	g = d
	h = e
d:
	j = i(u(h) >> 1)
	r = g + j<<2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	k = m.T0[C].(func(*base.Module, i, i) i)(m, s, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = base.B2i32(k < 0)
	if k < 0 {
		goto e
	}
	l = g
f:
	if k < 0 {
		goto g
	}
	n = j
h:
	if n != 0 {
		g = l
		h = n
		goto d
	}
	o = l
c:
	if o == d+e<<2 {
		c = b
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	J = m.T0[H].(func(*base.Module, i, i) i)(m, f, F)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	c = base.B2i32(-1 < J)
a:
	return c
b:
	return 0
e:
	l = r + 4
	goto f
g:
	n = h + (j ^ -1)
	goto h
}
func Fn10543(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, c, h, j, d, f, k, l, n i
	e = Fn9798(m, 200)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn12000(m, e, l1, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(j)
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))) = b(d)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = d
	*I(p.Add(a, v(u(c))+80)) = 1
	f = 14814388
	*I(p.Add(a, v(u(c))+164)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = d
	*I(p.Add(a, u(c))) = 9761284
	*I(p.Add(a, v(u(c))+188)) = f
	*I(p.Add(a, v(u(c))+184)) = d
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 1))))
	*B(p.Add(a, v(u(c))+160)) = b(k)
	*I(p.Add(a, v(u(c))+168)) = c + 164
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	*B(p.Add(a, v(u(c))+176)) = b(l)
	*I(p.Add(a, v(u(c))+192)) = c + 188
	Fn10070(m, c, l1, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return e
a:
	return 0
}
func Fn10658(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, e, k, s, t, l, w, x, n, y, z, o, q, f, g i
	var d, h, r, A, C, D i
	_ = s
	j = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	k = 1
	s = Fn10626(m, l0, k, 1264, k, j, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		return
	}
	l = 57
	if l1 == 0 {
		g = c
		d = e
		h = l
	} else {
		w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
		if w != 0 {
			n = 48
			y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 146, 1))))
			if y != 0 {
				g = c
				d = e
				h = n
			} else {
				z = *I(p.Add(a, v(u(l0))+96))
				o = i(*B(p.Add(a, v(u(l0))+145)))
				if o != 0 {
					q = o + 2
				} else {
					q = 1
				}
				f = z - q
				if f == 0 {
				} else {
					base.MemoryFill(m, c, i(32), f)
				}
				g = c + f
				d = e - f
				h = n
			}
		} else {
			x = 45
			*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(x)
			g = c + 1
			d = e + -1
			h = l
		}
	}
	if d == 0 {
	} else {
		base.MemoryFill(m, g, h, d)
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 145, 1))))
	if r == 0 {
	} else {
		A = *I(p.Add(a, v(u(l0))+4))
		C = *I(p.Add(a, v(u(l0))+96))
		D = 46
		*B(p.Add(a, base.MemoryEA(m, v(u(A+C+(r^-1))), 0, 1))) = b(D)
	}
	return
}
func Fn11032(m *base.Module, l0 int32, l1 int64) int64 {
	a := m.M
	var h, c, f, k, l, n, o, q, r, d, s, t, w, x, y, e i
	var z, A, C i
	var D, E, g j
	h = m.G0
	c = h - 32
	m.G0 = c
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(f)
	*B(p.Add(a, v(u(c))+4)) = b(f)
	*I(p.Add(a, u(c))) = 0
	k = Fn11016(m, l0, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k != 0 {
		g = l1
		goto e
	}
	D = Fn28927(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	g = D
e:
	x = i(*B(p.Add(a, v(u(c))+24)))
	if x != 1 {
		goto a
	}
	y = i(*B(p.Add(a, v(u(c))+4)))
	if y&1 != 0 {
		goto a
	}
	e = *I(p.Add(a, u(c)))
	if e == 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	m.T0[A].(func(*base.Module, i))(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
a:
	m.G0 = c + 32
	return g
c:
	o = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if q != 1 {
		goto b
	}
	r = i(*B(p.Add(a, v(u(c))+4)))
	if r&1 != 0 {
		goto b
	}
	d = *I(p.Add(a, u(c)))
	if d == 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	m.T0[t].(func(*base.Module, i))(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
b:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
d:
	return 0
}
func Fn11677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int64 {
	c := m.M
	var d, k, a, e, f, l, n, o, g, q, r, h, s i
	var t, w j
	d = 0
	k = m.G0
	a = k - 32
	m.G0 = a
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 1))) = b(d)
	*I(p.Add(c, v(u(a))+24)) = d
	*I(p.Add(c, v(u(a))+20)) = 15060140
	*J(p.Add(c, v(u(a))+12)) = 0
	e = a + 12
	f = 0
	t = Fn51984(m, l0, l1, l2, l3, e, l5, e, f, f, l4, l6, l7, l8, l9, l10, l11)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		n = i(m.ExcTag)
		w = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = a
		o = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 1))))
		if o != 1 {
		} else {
			g = 0
			*I(p.Add(c, v(u(a))+24)) = g
			*B(p.Add(c, v(u(a))+28)) = b(g)
			q = *I(p.Add(c, v(u(a))+12))
			Fn9058(m, q)
			c = m.M
		}
		{
			m.ExcTag = u(n)
			m.ExcVals[0] = v(w)
			m.ExcPending = 1
		}
		return 0
	}
	r = i(*B(p.Add(c, v(u(a))+28)))
	if r != 1 {
	} else {
		h = 0
		*I(p.Add(c, v(u(a))+24)) = h
		*B(p.Add(c, v(u(a))+28)) = b(h)
		s = *I(p.Add(c, v(u(a))+12))
		Fn9058(m, s)
		c = m.M
	}
	m.G0 = a + 32
	return t
}
func Fn12218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, o, c, q, r, h, s, t, w, x, y, j, z, f, A, C i
	var D, k, E, F, G, l, H, n, g, e i
	d = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(d)
	q = Fn12214(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		e = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(c))+8)) = h
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	if 765 < u(h) {
		goto c
	}
	w = Fn28750(m, l1, 766)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		goto c
	}
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 1))) = b(y)
	e = d
a:
	m.G0 = c + 16
	return e
b:
	return 0
c:
	j = 8
	z = *I(p.Add(a, u(l1)))
	f = m.T0[t].(func(*base.Module, i, i, i, i, i, i) i)(m, l0+40, l0+j, z, c+j, c+15, l0+68)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if f == 0 {
		e = d
		goto a
	}
	C = i(*B(p.Add(a, v(u(c))+15)))
	if C&255 != 0 {
		e = d
		goto a
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 1))))
	if D&255 != 0 {
		e = d
		goto a
	}
	k = *I(p.Add(a, v(u(c))+8))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	F = *I(p.Add(a, u(l1)))
	if f != F {
		goto d
	}
	*I(p.Add(a, v(u(l1))+4)) = k
	g = l1
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = E
	e = g
	goto a
d:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if G != 1 {
		goto f
	}
	l = 0
	*I(p.Add(a, v(u(l2))+12)) = l
	*B(p.Add(a, v(u(l2))+16)) = b(l)
	H = *I(p.Add(a, u(l2)))
	Fn9058(m, H)
	a = m.M
f:
	n = 0
	*B(p.Add(a, v(u(l2))+16)) = b(n)
	*I(p.Add(a, v(u(l2))+12)) = n
	*I(p.Add(a, v(u(l2))+4)) = k
	*I(p.Add(a, u(l2))) = f
	g = l2
	goto e
}
func Fn12349(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, h, j, f, k, l, n, g, o, q, r, s, t, w, x i
	var y, d, b i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e == 0 {
		goto d
	}
	if e == l1 {
		d = 0
		goto b
	}
d:
	c = 0
	if e != 0 {
		b = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 116, 4)))
	f = m.T0[j].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	switch f + -2 {
	case 0:
		goto e
	case 1:
		d = l1
		goto b
	default:
	}
	if f != 13 {
		b = c
		goto a
	}
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 664, 4)))
	g = m.T0[n].(func(*base.Module, i) i)(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if 3 < u(g) {
		b = c
		goto a
	}
	if g != 1 {
		d = l1
		goto b
	}
	b = c
a:
	return b
b:
	*I(p.Add(a, u(l0))) = d
	b = 0
	goto a
e:
	q = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 672, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s != 8 {
		b = c
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, l0+4, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if x != 0 {
		b = 1
		goto a
	}
	d = l1
	goto b
c:
	return 0
}
func Fn12996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, bf, h, bg, bh, l, bi, bj, ao, bk, bl, ap, bm, P, c, E i
	var bn, bo, Q, bp, aq, ar, s, R, j, d, bq, as, br, at, q, e i
	var au, y, t, f, S, T, g, av, aw, U, ax, V, ay, W, bs, bt i
	var az, aA, aB, aC, aD, bu, n, aE, o, aF, X, aG, Y, bv, aH, aI i
	var Z, bw, aJ, z, aK, bx, aa, ab, by, r, aL, ac, aM, aN, aO, aP i
	var aQ, aR, aS, ad, w, F, bz, aT, aU, aV, bA, ae, aW, aX, aY, aZ i
	var af, A, a0, bB, ag, ah, G, a1, ai, a2, aj, ak, bC, H, a3, al i
	var a4, a5, a6, a7, a8, a9, am, C, D, x, ba, bb, bD, bE, bc, bd i
	var K, L, N, bF, bG, be, bH, bI, an i
	_, _, _, _ = bz, bA, bF, bH
	O = 0
	bf = m.G0
	h = bf - 64
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4))) = O
	*I(p.Add(a, v(u(h))+16)) = 9
	*B(p.Add(a, v(u(h))+20)) = b(O)
	*J(p.Add(a, v(u(h))+8)) = 1
	*I(p.Add(a, v(u(h))+24)) = h + 28
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 152, 4)))
	l = m.T0[bh].(func(*base.Module, i, i) i)(m, l0, h+8)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto e
	}
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if bj != 1 {
		goto n
	}
	ao = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ao)
	if ao != 0 {
		an = O
		goto j
	}
	bk = *I(p.Add(a, v(u(l0))+44))
	bl = i(*B(p.Add(a, v(u(l0))+40)))
	if bl != 1 {
		goto o
	}
	ap = 0
	*I(p.Add(a, v(u(l0))+36)) = ap
	*B(p.Add(a, v(u(l0))+40)) = b(ap)
	bm = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, bm)
	a = m.M
o:
	P = 0
	*B(p.Add(a, v(u(l0))+40)) = b(P)
	*I(p.Add(a, v(u(l0))+36)) = P
	*I(p.Add(a, v(u(l0))+28)) = P
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = bk
	an = l0 + 24
j:
	m.G0 = h + 64
	return an
e:
	return 0
n:
	c = h + 8
	E = i(*B(p.Add(a, v(u(l0))+104)))
	if E < 1 {
		goto p
	}
	bn = base.I32_div_u_s(E+8, i(9))
	Q = bn
q:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	aq = 8
	ar = 9
	s = base.I32_div_s(bp+aq, ar)
	R = *I(p.Add(a, u(l)))
	j = base.I32_div_s(R+aq, ar)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	switch i(2) {
	case 0:
		goto r
	case 1, 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	default:
		q = 0
	}
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	au = d - j
	y = j + Q
	t = base.B2i32(d < y)
	if d < y {
		goto v
	}
	f = E
w:
	if -1 < f+R {
		goto x
	}
	S = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = S
	*B(p.Add(a, v(u(c))+12)) = b(S)
	*J(p.Add(a, u(c))) = 1
	N = S
f:
	bF = Fn28811(m, l, 30, N)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto e
	}
	be = 0
	bH = Fn28812(m, 30, h+8, be, be, l1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto e
	}
	an = l1
	goto j
p:
	bo = base.I32_div_s(E+1, i(9))
	Q = bo
	goto q
r:
	q = 10
	goto b
u:
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	if br != 0 {
		goto y
	}
	at = 10
z:
	q = at
	goto b
t:
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	if bq != 0 {
		goto A
	}
	as = 0
B:
	q = as
	goto b
s:
	q = 5
	goto b
A:
	as = 10
	goto B
y:
	at = 0
	goto z
x:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if d < y {
		goto C
	}
	g = Q
D:
	if c == l {
		aA = T
		goto E
	}
	if g < s {
		goto F
	}
	av = g
G:
	aw = 2
	U = av<<(uint(aw)%32) + j<<(uint(aw)%32)
	if U < 1 {
		goto H
	}
	ax = U + T
	V = U + e + -4
I:
	ay = -4
	W = ax + ay
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = bs
	if u(T) < u(W) {
		ax = W
		V = V + ay
		goto I
	}
H:
	bt = i(*B(p.Add(a, v(u(l))+12)))
	*B(p.Add(a, v(u(c))+12)) = b(bt)
	if d < j {
		goto J
	}
	az = j
K:
	*I(p.Add(a, u(c))) = az * 9
	aA = e
E:
	if g <= s {
		goto L
	}
	if d < y {
		goto M
	}
	aB = y
N:
	aC = (aB - (j + s)) << 2
	if aC == 0 {
		K = t
		L = f
		goto g
	}
	aD = 2
	base.MemoryFill(m, e+j<<(uint(aD)%32)+s<<(uint(aD)%32), i(0), aC)
	K = t
	L = f
g:
	*I(p.Add(a, v(u(c))+4)) = L
	N = K
	goto f
v:
	f = au * 9
	goto w
C:
	g = au
	goto D
F:
	av = s
	goto G
J:
	az = d
	goto K
L:
	bu = *I(p.Add(a, v(u(l))+4))
	if bu <= f {
		K = t
		L = f
		goto g
	}
	n = g + j
	aE = n<<2 + -4
	o = e + aE
	aF = g * 9
	if f != aF {
		goto O
	}
	X = aA + aE
	if q == 5 {
		goto P
	}
	if q != 0 {
		goto c
	}
	aG = s - g
	if aG < 1 {
		goto c
	}
	Y = X + aG<<2
Q:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if bv != 0 {
		goto h
	}
	aH = Y + -4
	if u(aH) <= u(X) {
		goto c
	}
	Y = aH
	goto Q
M:
	aB = d
	goto N
d:
	if s <= g {
		goto i
	}
	if u(R+16) < 17 {
		goto R
	}
	aL = n
S:
	if f != 0 {
		goto T
	}
	ac = aL
U:
	if d <= ac {
		goto i
	}
	aM = 2
	aN = ac << (uint(aM) % 32)
	aO = e + aN
	aP = aO + 4
	aQ = d<<(uint(aM)%32) + e
	if u(aQ) < u(aP) {
		goto V
	}
	aR = aQ
W:
	aS = (e^-1-aN+aR)&-4 + 4
	if aS == 0 {
		goto i
	}
	base.MemoryFill(m, aO, i(0), aS)
i:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if 999999999 < ad {
		goto X
	}
	if ad != 0 {
		C = r
		D = t
		x = f
		goto a
	}
	aj = r
Y:
	if aj == e {
		goto Z
	}
	ak = aj + -4
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	if bC != 0 {
		C = ak
		D = t
		x = f
		goto a
	}
	aj = ak
	goto Y
aa:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, u(o))) = by + 1
	r = o
	goto d
h:
	if 1 <= n {
		goto aa
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 1000000000
	r = o + 4
	goto d
O:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u((aF+(f^-1))<<2+i(k[4]))), 0, 4)))
	z = base.I32_div_s(bw, aJ)
	aK = 10
	bx = base.I32_div_s(z, aK)
	aa = z - bx*aK
	if q < aa {
		goto ab
	}
	if q != 5 {
		ab = z
		goto k
	}
	if aa != 5 {
		ab = z
		goto k
	}
ab:
	ab = z + 10
k:
	*I(p.Add(a, u(o))) = (ab - aa) * aJ
	r = o
	goto d
c:
	if g != 0-j {
		r = o
		goto d
	}
	Z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = Z
	*B(p.Add(a, v(u(c))+12)) = b(Z)
	*J(p.Add(a, u(c))) = 1
	N = Z
	goto f
P:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	if 599999999 < aI {
		goto h
	}
	if 99999999 < u(aI+-500000000) {
		goto c
	}
	goto h
R:
	aL = 1
	goto S
T:
	ac = n
	goto U
V:
	aR = aP
	goto W
a:
	ba = *I(p.Add(a, u(c)))
	bb = base.I32_rem_s(ba, i(9))
	if bb == 0 {
		goto l
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bb<<2+i(k[4]))), 0, 4)))
	if bD < bE {
		goto l
	}
	*I(p.Add(a, u(c))) = ba + 1
l:
	bc = 0
	if bc < x {
		goto ac
	}
	bd = bc
ad:
	K = D
	L = bd
	goto g
X:
	*I(p.Add(a, u(r))) = ad + -1000000000
	w = r + -4
ae:
	if u(w) < u(e) {
		goto af
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	bz = base.B2i32(999999998 < F)
	if 999999998 < F {
		goto ag
	}
	aT = 1
ah:
	*I(p.Add(a, u(w))) = aT + F
	if 999999998 < F {
		w = w + -4
		goto ae
	}
	C = w + 0
	D = t
	x = f
	goto a
af:
	aU = j << 2
	aV = g + -1
	bA = base.B2i32(n < d)
	if n < d {
		goto ai
	}
	ae = aV
aj:
	aW = 0
	if aW < ae {
		goto ak
	}
	aX = aW
al:
	aY = aX << 2
	aZ = e + aU + aY
	if n < d {
		goto am
	}
	af = 1
an:
	if 1 <= aY+aU {
		goto ao
	}
	G = aZ
	a1 = af
ap:
	if n < d {
		goto aq
	}
	ai = aV * 9
ar:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 1
	a2 = *I(p.Add(a, u(c)))
	if a2 < d*9 {
		goto as
	}
	C = G
	D = 2
	x = ai
	goto a
ag:
	aT = -999999999
	goto ah
ai:
	ae = g
	goto aj
ak:
	aX = ae
	goto al
am:
	af = t
	goto an
ao:
	A = aZ
	a0 = af
at:
	if u(e+d<<2) <= u(A) {
		ag = 2
		goto au
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(A+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = bB
	ag = a0
au:
	ah = A + -4
	if u(e) < u(ah) {
		A = ah
		a0 = ag
		goto at
	}
	G = ah
	a1 = ag
	goto ap
aq:
	ai = f
	goto ar
as:
	*I(p.Add(a, u(c))) = a2 + 1
	C = G
	D = a1
	x = ai
	goto a
Z:
	H = 0
	*B(p.Add(a, v(u(c))+12)) = b(H)
	*I(p.Add(a, u(c))) = 1
	if H < f {
		goto av
	}
	a3 = H
aw:
	*I(p.Add(a, v(u(c))+4)) = a3
	if g < 0 {
		am = H
		goto m
	}
	al = 0
	a4 = 2
	a5 = n << (uint(a4) % 32)
	a6 = j << (uint(a4) % 32)
	a7 = a5 - a6
	if u(e-a6+a5) < u(a7) {
		goto ax
	}
	a8 = a7
ay:
	a9 = a8 + 4
	if a9 == 0 {
		am = al
		goto m
	}
	base.MemoryFill(m, e, i(0), a9)
	am = al
m:
	N = am
	goto f
av:
	a3 = f
	goto aw
ax:
	a8 = al
	goto ay
ac:
	bd = x
	goto ad
}
func Fn13035(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, b, l, n, g, o, h, q, r, s, t, j, w, e, x i
	var y, z, A, c, B, C, k, D i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if d == f {
		e = d
		goto c
	}
	b = d
d:
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	g = 2
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l+n<<(uint(g)%32)+i(u(b)>>6)&67108860)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(o+b&255<<(uint(g)%32))), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 80, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i) i)(m, h, l0, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto b
	}
	j = b + 1
	if f != j {
		b = j
		goto d
	}
	w = *I(p.Add(a, v(u(l1))+8))
	e = w
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if e != x {
		c = e
		goto e
	}
	y = Fn13036(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(l1))+8))
	c = A
e:
	*I(p.Add(a, v(u(l1))+8)) = c + 1
	B = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	k = 2
	D = *I(p.Add(a, base.MemoryEA(m, v(u(B+C<<(uint(k)%32)+i(u(c)>>6)&67108860)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D+c&255<<(uint(k)%32))), 0, 4))) = l0
b:
	return 0
a:
	return 0
}
func Fn13173(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o d
	var q, r, f, s, g, e, h, t, j, w, k, l, x, n, y, z i
	var c, A, C i
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	q = Fn52026(m, o, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	f = Fn28811(m, l1, 30, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if f&2 == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 65
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 99
	e = 4
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+e)), 0, 4))) = 999999999
	h = e + 4
	if h != 32 {
		e = h
		goto d
	}
	*I(p.Add(a, v(u(l1))+4)) = 0
c:
	if f == 4 {
		goto a
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if t != 1 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	w = *I(p.Add(a, u(l1)))
	k = 8
	l = 9
	x = base.I32_div_s(w+k, l)
	n = 2
	y = *I(p.Add(a, v(u(l1))+4))
	z = base.I32_div_s(y+k, l)
	c = j
e:
	if u(j+x<<(uint(n)%32)+z<<(uint(n)%32)) <= u(c) {
		goto f
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if A == 0 {
		c = c + 4
		goto e
	}
a:
	return l1
b:
	return 0
f:
	C = 0
	*B(p.Add(a, v(u(l1))+12)) = b(C)
	goto a
}
func Fn13803(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, h, j, k, l, n, o, q, r, e, f, g, s, t, w, x i
	var y, z, A, C, D, E, F, G, c, H, J, K, L, N, O, P i
	_ = F
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if d == 0 {
		goto f
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if h&j != 0 {
		goto a
	}
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if c != 0 {
		goto g
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if H == 0 {
		goto c
	}
	J = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 17, 1))) = b(J)
c:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	m.T0[O].(func(*base.Module, i, i, i))(m, l0, l1, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	return
a:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if q != 0 {
		goto h
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if r != 1 {
		goto e
	}
h:
	e = 0
	f = *I(p.Add(a, v(u(l2))+12))
	if f == e {
		goto i
	}
	g = f + e
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))))
	w = s | t
	*B(p.Add(a, u(g))) = b(w)
e:
	D = *I(p.Add(a, u(l2)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 136, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	return
f:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if k != 1 {
		goto j
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))))
	if l == 0 {
		goto b
	}
	goto a
j:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1690, 1))))
	if o != 1 {
		goto b
	}
	goto a
i:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if x != 1 {
		goto k
	}
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 17, 1))) = b(y)
	z = m.G1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+384)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = C
k:
	goto e
d:
	return
g:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))))
	N = K & (L ^ -1)
	*B(p.Add(a, u(c))) = b(N)
	goto c
}
func Fn14412(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, e, t, k, l, w, x, y, z, f, b, A, B, n, o i
	var c, q, C, D, E, r i
	var F, s j
	_, _ = B, C
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	if d < 0 {
		goto b
	}
	e = d
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < d {
		goto d
	}
	k = t
e:
	if e != k {
		f = g
		b = d
		goto f
	}
	l = 1
	w = Fn14411(m, l0, e<<(uint(l)%32))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		r = l
		goto g
	}
	y = *I(p.Add(a, v(u(l0))+12))
	z = *I(p.Add(a, v(u(l0))+4))
	f = y
	b = z
f:
	A = *I(p.Add(a, v(u(l0))+8))
	B = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	n = l0 + 8
i:
	if b < 0 {
		goto j
	}
	o = b
k:
	c = n + o*80
	if b < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
m:
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = F
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = s
	q = 4
	C = Fn14413(m, c+q, l1+q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 2))) = h(E)
	r = 0
g:
	return r
b:
	e = g
	goto c
d:
	k = 4
	goto e
a:
	return 0
h:
	n = A
	goto i
j:
	o = f
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = f + 1
	goto m
}
func Fn15094(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, f, g, h, c, k, l, n, o, d, q, r, s i
	var t j
	e = m.G0
	a = e - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = 9967644
	*I(p.Add(b, v(u(a))+20)) = 8672
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l1
	*I(p.Add(b, v(u(a))+12)) = a + 28
	Fn15096(m, l0, a+12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	o = *I(p.Add(b, v(u(a))+24))
	d = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	if d == 0 {
		goto c
	}
	q = *I(p.Add(b, v(u(a))+12))
	m.T0[d].(func(*base.Module, i))(m, q)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
c:
	m.G0 = a + 32
	return
b:
	g = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	h = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4)))
	c = *I(p.Add(b, base.MemoryEA(m, v(u(h)), 4, 4)))
	if c == 0 {
		goto e
	}
	k = *I(p.Add(b, v(u(a))+12))
	m.T0[c].(func(*base.Module, i))(m, k)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto f
	}
e:
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
a:
	return
f:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15110(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, H, d, b, J, e, o, q, K, r, L, s, f, g, h, t i
	var w, x, y, z, j, A, N, k, C, O, l, D, P, E, Q, F i
	var R, G, T, U, V, W, c i
	n = 0
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if d < n {
		goto c
	}
	b = d
d:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if e < 0 {
		goto e
	}
	o = e
f:
	if b != o {
		c = n
		goto a
	}
	q = 0
	K = *I(p.Add(a, u(l0)))
	if d < q {
		goto g
	}
	r = l0
h:
	L = *I(p.Add(a, u(l1)))
	if e < 0 {
		goto i
	}
	s = l1
j:
	f = 0
	if b == f {
		j = f
		goto b
	}
	g = r
	h = s
	t = b
k:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if w != x {
		goto l
	}
	y = 1
	z = t + -1
	if z != 0 {
		g = g + y
		h = h + y
		t = z
		goto k
	}
	j = f
b:
	if j != 0 {
		c = q
		goto a
	}
	A = 0
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if k < A {
		goto m
	}
	C = k
n:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	if l < 0 {
		goto o
	}
	D = l
p:
	if C != D {
		c = A
		goto a
	}
	P = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	Q = *I(p.Add(a, v(u(l0))+12))
	if k < P {
		goto q
	}
	F = l0 + 12
r:
	R = *I(p.Add(a, v(u(l1))+12))
	if l < 0 {
		goto s
	}
	G = l1 + 12
t:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 112, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 32, 4)))
	V = m.T0[U].(func(*base.Module, i, i, i) i)(m, E, F, G)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto u
	}
	c = base.B2i32(V == 0)
a:
	return c
c:
	b = H
	goto d
e:
	o = J
	goto f
g:
	r = K
	goto h
i:
	s = L
	goto j
l:
	j = w - x
	goto b
m:
	C = N
	goto n
o:
	D = O
	goto p
q:
	F = Q
	goto r
s:
	G = R
	goto t
u:
	return 0
}
func Fn15317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, Z, j, k, l, aa, ab, n, o, b, ac, q, r, s, ad, ae i
	var t, w, c, af, x, y, z, ag, ah, A, C, d, ai, D, E, F i
	var aj, ak, G, H, e, al, I, J, K, am, an, L, N, f, ao, O i
	var P, Q, ap, aq, R, S, g, ar, T, U, V, as, at, W, X, h i
	var au i
	_ = Y
	Y = Fn15316(m, l0, l1, l2, l5)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	j = 24
	k = l3 + j
	l = l2 + j
	aa = Fn15126(m, k, l)
	a = m.M
	if 0 <= base.I32_extend8_s(aa) {
		goto k
	}
	b = 255
d:
	if -1 < base.I32_extend8_s(b) {
		goto c
	}
	Fn15315(m, l2, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	q = 24
	r = l2 + q
	s = l1 + q
	ad = Fn15126(m, r, s)
	a = m.M
	if 0 <= base.I32_extend8_s(ad) {
		goto l
	}
	c = 255
e:
	if -1 < base.I32_extend8_s(c) {
		goto c
	}
	Fn15315(m, l1, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	x = 24
	y = l1 + x
	z = l0 + x
	ag = Fn15126(m, y, z)
	a = m.M
	if 0 <= base.I32_extend8_s(ag) {
		goto m
	}
	d = 255
f:
	if -1 < base.I32_extend8_s(d) {
		goto c
	}
	Fn15315(m, l0, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	D = 24
	E = l4 + D
	F = l3 + D
	aj = Fn15126(m, E, F)
	a = m.M
	if 0 <= base.I32_extend8_s(aj) {
		goto n
	}
	e = 255
g:
	if -1 < base.I32_extend8_s(e) {
		goto b
	}
	Fn15315(m, l3, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	I = 24
	J = l3 + I
	K = l2 + I
	am = Fn15126(m, J, K)
	a = m.M
	if 0 <= base.I32_extend8_s(am) {
		goto o
	}
	f = 255
h:
	if -1 < base.I32_extend8_s(f) {
		goto b
	}
	Fn15315(m, l2, l3)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	O = 24
	P = l2 + O
	Q = l1 + O
	ap = Fn15126(m, P, Q)
	a = m.M
	if 0 <= base.I32_extend8_s(ap) {
		goto p
	}
	g = 255
i:
	if -1 < base.I32_extend8_s(g) {
		goto b
	}
	Fn15315(m, l1, l2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	T = 24
	U = l1 + T
	V = l0 + T
	as = Fn15126(m, U, V)
	a = m.M
	if 0 <= base.I32_extend8_s(as) {
		goto q
	}
	h = 255
j:
	if -1 < base.I32_extend8_s(h) {
		goto b
	}
	Fn15315(m, l0, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	return
a:
	return
k:
	ab = Fn15126(m, l, k)
	a = m.M
	if !(0 <= base.I32_extend8_s(ab)) {
		b = 1
		goto d
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 36, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 1))))
	b = base.B2i32(u(o) < u(n)) - base.B2i32(u(n) < u(o))
	goto d
l:
	ae = Fn15126(m, s, r)
	a = m.M
	if !(0 <= base.I32_extend8_s(ae)) {
		c = 1
		goto e
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 1))))
	c = base.B2i32(u(w) < u(t)) - base.B2i32(u(t) < u(w))
	goto e
m:
	ah = Fn15126(m, z, y)
	a = m.M
	if !(0 <= base.I32_extend8_s(ah)) {
		d = 1
		goto f
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 1))))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	d = base.B2i32(u(C) < u(A)) - base.B2i32(u(A) < u(C))
	goto f
n:
	ak = Fn15126(m, F, E)
	a = m.M
	if !(0 <= base.I32_extend8_s(ak)) {
		e = 1
		goto g
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 1))))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 36, 1))))
	e = base.B2i32(u(H) < u(G)) - base.B2i32(u(G) < u(H))
	goto g
o:
	an = Fn15126(m, K, J)
	a = m.M
	if !(0 <= base.I32_extend8_s(an)) {
		f = 1
		goto h
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 36, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 1))))
	f = base.B2i32(u(N) < u(L)) - base.B2i32(u(L) < u(N))
	goto h
p:
	aq = Fn15126(m, Q, P)
	a = m.M
	if !(0 <= base.I32_extend8_s(aq)) {
		g = 1
		goto i
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 1))))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 1))))
	g = base.B2i32(u(S) < u(R)) - base.B2i32(u(R) < u(S))
	goto i
q:
	at = Fn15126(m, V, U)
	a = m.M
	if !(0 <= base.I32_extend8_s(at)) {
		h = 1
		goto j
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 1))))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	h = base.B2i32(u(X) < u(W)) - base.B2i32(u(W) < u(X))
	goto j
}
func Fn15509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x j
	_, _ = c, e
	b = m.G0
	base.MemoryFill(m, l0, i(0), i(36))
	if l1 == 0 {
		goto b
	}
	c = Fn7950(m, l0, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	if l3 == 0 {
		goto c
	}
	e = Fn7950(m, l0+12, l3, l4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
c:
	Fn15508(m, l0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return l0
	}
a:
	h = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 35, 1))))
	if -1 < k {
		goto d
	}
	l = *I(p.Add(a, v(u(l0))+24))
	n = *I(p.Add(a, v(u(l0))+32))
	Fn9018(m, l, n&2147483647)
	a = m.M
d:
	o = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < o {
		goto e
	}
	q = *I(p.Add(a, v(u(l0))+12))
	r = *I(p.Add(a, v(u(l0))+20))
	Fn9018(m, q, r&2147483647)
	a = m.M
e:
	s = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < s {
		goto f
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, t, w&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	return 0
}
func Fn15769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, b, k, l, d, n, e, o, q, r, s, t, f, w, x, y i
	var z, A, B, C, D, g, E, F, G, c i
	var H j
	h = m.G0
	b = h - 16
	m.G0 = b
	k = Fn15768(m, l0, l1, l2, l3, l4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		c = 1
		goto b
	}
	d = 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 4)))
	r = m.T0[q].(func(*base.Module, i, j, i) i)(m, e, base.I64_extend_i32_u(l5), d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = d
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+48))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	w = Fn9478(m, l6)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i, i) i)(m, f, l6, w, x)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		c = d
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	C = *I(p.Add(a, v(u(l0))+44))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 4528, 8)))
	*J(p.Add(a, u(b))) = H
	D = *I(p.Add(a, v(u(l0))+48))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 144, 4)))
	m.T0[F].(func(*base.Module, i, i))(m, g, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = 0
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn15981(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, d, g, e, h, b, j, n, o, q, r, s, t, w, f, k i
	var x, c, y i
	_ = n
	l = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == g {
		c = d
		goto a
	}
	e = d
	h = g
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if b == 0 {
		f = h
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if j < 0 {
		goto d
	}
	n = Fn52215(m, j, 16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	*I(p.Add(a, v(u(b))+16)) = -1
d:
	r = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < r {
		goto f
	}
	s = *I(p.Add(a, u(b)))
	t = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
f:
	Fn9018(m, b, 20)
	a = m.M
	w = *I(p.Add(a, v(u(l0))+4))
	f = w
c:
	k = e + 4
	if k != f {
		e = k
		h = f
		goto b
	}
	x = *I(p.Add(a, u(l0)))
	c = x
a:
	if c == 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+4)) = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9018(m, c, y-c)
	a = m.M
g:
	return l0
e:
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	return 0
}
func Fn16094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, d, g, h, k, b, l, n, o, q i
	var c, r j
	e = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = 0
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = 9970864
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = *I(p.Add(a, v(u(l1))+4))
	if u(f-d) < 56 {
		goto b
	}
	*I(p.Add(a, v(u(l1))+4)) = d + 56
	b = d
c:
	*I(p.Add(a, v(u(l0))+8)) = b
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = c
	l = 0
	r = *J(p.Add(a, base.MemoryEA(m, 0, 9971112, 8)))
	*J(p.Add(a, u(b))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 4))) = l
	*I(p.Add(a, v(u(b))+40)) = 1
	n = *I(p.Add(a, v(u(l0))+8))
	o = *I(p.Add(a, v(u(l0))+4))
	Fn28186(m, n, l2, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return l0
b:
	g = Fn52150(m, l1, 56)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto c
	}
	m.ExcPending = 0
	m.G0 = e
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
	return 0
}
func Fn16183(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, l, c, n, o, q, e, f, d, y, z, A, r, C, s i
	var D, E, F, t, w i
	var x j
	_ = D
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17823648, 4)))
	if g != 0 {
		goto c
	}
	h = 17823648
	e = h
	f = h
a:
	d = Fn9012(m, 32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 8))) = x
	*I(p.Add(a, v(u(d))+16)) = A
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d+28)), 0, 4))) = r
	*J(p.Add(a, u(d))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	*I(p.Add(a, v(u(d))+8)) = e
	C = *I(p.Add(a, k[5]))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if s == r {
		goto e
	}
	*I(p.Add(a, k[5])) = s
e:
	D = 0
	E = *I(p.Add(a, k[6]))
	Fn13373(m, E, d)
	a = m.M
	F = *I(p.Add(a, base.MemoryEA(m, 0, 17823652, 4)))
	*I(p.Add(a, k[7])) = F + 1
	t = d
	w = 1
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(w)
	*I(p.Add(a, u(l0))) = t
	return
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = g
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if n <= l {
		goto g
	}
	o = *I(p.Add(a, u(c)))
	if o != 0 {
		c = o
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
	if !(n < l) {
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
func Fn16358(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, s, e, f, t, w, c, x, k, d, l, g, y, h, n i
	var z, o, q, A i
	var B, C j
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(r) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	f = (l1*20 + 7) & -8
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
	return 0
d:
	x = *I(p.Add(a, v(u(l0))+8))
	if x == 0 {
		goto e
	}
	k = 0
	d = k
	l = k
f:
	g = c + d
	y = *I(p.Add(a, v(u(l0))+4))
	h = y + d
	B = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = B
	n = 16
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h+n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+n)), 0, 4))) = z
	o = 8
	C = *J(p.Add(a, base.MemoryEA(m, v(u(h+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+o)), 0, 8))) = C
	q = l + 1
	A = *I(p.Add(a, v(u(l0))+8))
	if u(q) < u(A) {
		d = d + 20
		l = q
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn16459(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, b, t, c, w, e, x, j, f, k, y, l, z, d, A i
	var g, C, n, h, o, D, q i
	_, _ = w, A
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if r != 1 {
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
		if s == l1 {
		} else {
			*I(p.Add(a, v(u(l0))+40)) = l1
			b = *I(p.Add(a, v(u(l0))+16))
			t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 476, 4)))
			c = *I(p.Add(a, v(u(b))+468))
			w = base.B2i32(c < 0)
			if c < 0 {
				e = t
			} else {
				e = c
			}
			if e == 0 {
			} else {
				x = *I(p.Add(a, v(u(b))+472))
				if c < 0 {
					j = x
				} else {
					j = b + 472
				}
				f = j
				k = e << 2
				for {
					y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(y)), 164, 4))) = l1
					l = k + -4
					if l != 0 {
						f = f + 4
						k = l
						continue
					}
					break
					break
				}
			}
			z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 500, 4)))
			d = *I(p.Add(a, v(u(b))+492))
			A = base.B2i32(d < 0)
			if d < 0 {
				g = z
			} else {
				g = d
			}
			if g == 0 {
			} else {
				C = *I(p.Add(a, v(u(b))+496))
				if d < 0 {
					n = C
				} else {
					n = b + 496
				}
				h = n
				o = g << 2
				for {
					D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(D)), 216, 4))) = l1
					q = o + -4
					if q != 0 {
						h = h + 4
						o = q
						continue
					}
					break
					break
				}
			}
		}
	}
	return
}
func Fn16470(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, n, o, q, r, s, d, e, t, b, w, x, f, y, g i
	var c, z, A, h, j, C, D, E, F, G, H i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 524, 4)))
	o = Fn27408(m, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o != 0 {
		goto d
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if r != 1 {
		goto c
	}
	s = *I(p.Add(a, v(u(l0))+8))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 280, 4)))
	if e == 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(d))+36))
	base.MemoryFill(m, t, i(0), e)
c:
	b = *I(p.Add(a, v(u(l0))+32))
	if b == 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 520, 4)))
	if w == 0 {
		goto a
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 525, 1))))
	if x != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(b))+512))
	y = *I(p.Add(a, v(u(b))+516))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if f == g {
		goto a
	}
	c = f
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn13864(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	h = *I(p.Add(a, u(c)))
	if h != g {
		c = h
		goto e
	}
a:
	*J(p.Add(a, v(u(l0))+24)) = 0
	j = *I(p.Add(a, v(u(l0))+12))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		G = *I(p.Add(a, v(u(l0))+32))
		H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 560, 4)))
		*I(p.Add(a, v(u(l0))+40)) = H
		return 0
	}
d:
	return 1
b:
	return 0
}
func Fn16764(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, c, j, k, l, n, o, q, r, s, t, w, x, y, z i
	var A, e, C, D, f, E, g, F i
	d = 1
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if h != d {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 369, 1))))
	if j != 0 {
		goto d
	}
	k = i(*B(p.Add(a, v(u(c))+272)))
	if k != 1 {
		goto c
	}
	l = i(*B(p.Add(a, v(u(c))+57)))
	if l != 0 {
		goto c
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 776, 4)))
	m.T0[o].(func(*base.Module, i))(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
c:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 230, 1))))
	if r != 1 {
		goto e
	}
	s = Fn16758(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		goto a
	}
f:
	return 1
d:
	F = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(F)
	return 1
a:
	A = i(*B(p.Add(a, v(u(l0))+106)))
	if A != 0 {
		g = d
		goto g
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 232, 4)))
	f = m.T0[D].(func(*base.Module, i, i, i) i)(m, e, l1, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*B(p.Add(a, v(u(l0))+106)) = b(f)
	g = f
g:
	return g
b:
	return 0
e:
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 780, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto f
	}
	goto a
	goto a
}
func Fn16934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, l, n, o, q, r, s, t, e, w, x, f, y, d, z i
	var g, A, C, D, E, h, F, G, H, J, j, K i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 369, 1))))
	if k != 0 {
		goto d
	}
	l = i(*B(p.Add(a, v(u(c))+272)))
	if l != 1 {
		goto b
	}
	n = i(*B(p.Add(a, v(u(c))+57)))
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 776, 4)))
	m.T0[q].(func(*base.Module, i))(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = Fn16931(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto e
	}
	e = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	if e != 0 {
		j = 0
		goto c
	}
	w = *I(p.Add(a, v(u(l0))+44))
	x = i(*B(p.Add(a, v(u(l0))+40)))
	if x != 1 {
		goto f
	}
	f = 0
	*I(p.Add(a, v(u(l0))+36)) = f
	*B(p.Add(a, v(u(l0))+40)) = b(f)
	y = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, y)
	a = m.M
f:
	d = 0
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+28)) = d
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = w
	return l0 + 24
d:
	K = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(K)
	return l1
a:
	return 0
c:
	return j
e:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 245, 1))))
	if z != 1 {
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+240))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 144, 4)))
	D = m.T0[C].(func(*base.Module, i, i) i)(m, g, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return D
g:
	h = *I(p.Add(a, v(u(l0))+236))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 144, 4)))
	H = m.T0[G].(func(*base.Module, i, i) i)(m, h, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = H
	goto c
}
func Fn16959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var g, d, c, h, k, l, n, e i
	var o, f j
	g = m.G0
	d = g - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l2
	*I(p.Add(a, v(u(d))+4)) = l4
	c = Fn16960(m, l0, l5, l1, d+12, d+8, d+4)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		f = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 284, 8))) = f
		e = 0
		*B(p.Add(a, v(u(c))+276)) = b(e)
		*I(p.Add(a, v(u(c))+272)) = e
		*I(p.Add(a, v(u(c))+268)) = 15060140
		*J(p.Add(a, v(u(c))+260)) = f
		*I(p.Add(a, v(u(c))+256)) = l6
		*I(p.Add(a, u(c))) = 9986672
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 1))) = b(e)
		*I(p.Add(a, v(u(c))+280)) = c + 284
		m.G0 = d + 16
		return c
	}
	k = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	if l6 == 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 12, 4)))
	Fn15689(m, l6+8, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
b:
	return 0
}
func Fn17005(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, f, r, g, e, h, s, j, t, k, l, w, n, x, y i
	var c, z, A i
	o = Fn52026(m, d(0), l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	f = Fn28811(m, l1, 30, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if f&2 == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 65
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 99
	e = 4
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+e)), 0, 4))) = 999999999
	h = e + 4
	if h != 32 {
		e = h
		goto d
	}
	*I(p.Add(a, v(u(l1))+4)) = 0
c:
	if f == 4 {
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if s != 1 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	t = *I(p.Add(a, u(l1)))
	k = 8
	l = 9
	w = base.I32_div_s(t+k, l)
	n = 2
	x = *I(p.Add(a, v(u(l1))+4))
	y = base.I32_div_s(x+k, l)
	c = j
e:
	if u(j+w<<(uint(n)%32)+y<<(uint(n)%32)) <= u(c) {
		goto f
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if z == 0 {
		c = c + 4
		goto e
	}
a:
	return l1
b:
	return 0
f:
	A = 0
	*B(p.Add(a, v(u(l1))+12)) = b(A)
	goto a
}
func Fn17058(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, s, f, e, t, k, w, g, x, l, y, n, z, o, A, C i
	var q, D, E, F, G, K, L i
	var d, r, N, O j
	c = Fn9798(m, 140)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		return 0
	}
	if c == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
		e = 0
		d = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = d
		t = 12
		*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = d
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
		k = 15060140
		*I(p.Add(a, v(u(c))+44)) = k
		*B(p.Add(a, v(u(c))+40)) = b(e)
		*I(p.Add(a, v(u(c))+36)) = e
		*I(p.Add(a, v(u(c))+32)) = k
		*I(p.Add(a, v(u(c))+28)) = e
		*J(p.Add(a, v(u(c))+20)) = d
		*I(p.Add(a, u(c))) = 9948048
		w = 243
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(w)
		*H(p.Add(a, v(u(c))+96)) = h(e)
		*J(p.Add(a, v(u(c))+88)) = 4294967295
		*J(p.Add(a, v(u(c))+80)) = d
		g = 1
		*B(p.Add(a, v(u(c))+76)) = b(g)
		*J(p.Add(a, v(u(c))+68)) = d
		*B(p.Add(a, v(u(c))+64)) = b(g)
		*J(p.Add(a, v(u(c))+56)) = d
		x = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
		if x&4096 != 0 {
			l = g
		} else {
			l = 3
		}
		*I(p.Add(a, v(u(c))+52)) = l
		r = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = r
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = r
		y = m.G1
		n = *I(p.Add(a, base.MemoryEA(m, v(u(y+384)), 0, 4)))
		z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
		*I(p.Add(a, v(u(c))+20)) = z
		*I(p.Add(a, v(u(n))+8)) = c
		*I(p.Add(a, u(c))) = 9980656
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = 0
		o = 64
		A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 1))) = b(A)
		N = *J(p.Add(a, v(u(l0))+56))
		*J(p.Add(a, v(u(c))+56)) = N
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = f
		C = 1
		*B(p.Add(a, v(u(c))+105)) = b(C)
		if f == 4 {
			q = -10
		} else {
			q = 5
		}
		*B(p.Add(a, v(u(c))+98)) = b(q)
		D = *I(p.Add(a, v(u(l0))+80))
		*I(p.Add(a, v(u(c))+80)) = D
		E = i(*B(p.Add(a, v(u(l0))+104)))
		*B(p.Add(a, v(u(c))+104)) = b(E)
		F = i(*B(p.Add(a, v(u(l0))+107)))
		*B(p.Add(a, v(u(c))+107)) = b(F)
		G = *I(p.Add(a, v(u(l0))+112))
		*I(p.Add(a, v(u(c))+116)) = G
		K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = K
		if f != 4 {
		} else {
			O = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 364, 8)))
			*J(p.Add(a, v(u(c))+124)) = O
			L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 4)))
			*I(p.Add(a, v(u(c))+132)) = L
		}
	}
	return c
}
func Fn17643(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, q, r, g, d, h, j, e, f, k, l, n, o i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if q != 37 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(r) < u(c+3) {
		goto a
	}
	g = 1
	*I(p.Add(a, u(l0))) = c + g
	d = c + 2
	h = 0
	j = g
c:
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+-1)), 0, 1))))
	if 10 <= u((e+-48)&255) {
		goto d
	}
	f = 208
b:
	*I(p.Add(a, u(l0))) = d
	k = 1
	l = e + h<<4 + f
	if j&k != 0 {
		d = d + k
		h = l
		j = 0
		goto c
	}
	o = l
e:
	return base.I32_extend8_s(o)
a:
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(n)
	o = n
	goto e
d:
	if !(6 <= u((e+-65)&255)) {
		f = 201
		goto b
	}
	if 5 < u((e+-97)&255) {
		goto a
	}
	f = 169
	goto b
}
func Fn17658(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, bz, bA, x, ad, ae, af, ag, bB, y, ah, bC, bD, ai, bE, aj i
	var bF, bG, z, bH, bI, W, bJ, c, e, bK, bL, A, ak, al, am, an i
	var bM, B, ao, bN, bO, ap, bP, aq, bQ, bR, C, bS, bT, X, bU, f i
	var g, bV, bW, D, ar, as, at, au, bX, E, av, bY, bZ, aw, b0, ax i
	var b1, b2, F, b3, b4, Y, b5, h, k, b6, b7, G, ay, az, aA, aB i
	var b8, K, aC, b9, ca, aD, cb, aE, cc, cd, L, ce, cf, Z, cg, l i
	var n, ch, ci, N, aF, aG, aH, aI, cj, O, aJ, ck, cl, aK, cm, aL i
	var cn, co, P, cp, cq, aa, cr, o, q, cs, ct, Q, aM, aN, aO, aP i
	var cu, R, aQ, cv, cw, aR, cx, aS, cy, cz, S, cA, cB, ab, cC, r i
	var s, cD, cE, T, aT, aU, aV, aW, cF, U, aX, cG, cH, aY, cI, aZ i
	var cJ, cK, V, cL, cM, ac, cN, t, w, cO, a0, a1, a2, a3, a4, a5 i
	var a6 i
	var a7, cP, a8, cQ, a9, ba, cR, cS, cT, bb, cU, bc, cV, bd, be, cW j
	var cX, cY, bf, cZ, bg, c0, bh, bi, c1, c2, c3, bj, c4, bk, c5, bl j
	var bm, c6, c7, c8, bn, c9, bo, da, bp, bq, db, dc, dd, br, de, bs j
	var df, bt, bu, dg, dh, di, bv, dj, bw, dk, bx, by, dl, dm, dn j
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB d
	b = Fn17702(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto h
	}
	bA = m.G0
	x = bA - 16
	m.G0 = x
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 22, 2))))
	ae = 7
	af = ad & ae
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 22, 2))))
	if af != ag&ae {
		goto j
	}
	switch af + -3 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	default:
		c = 1
	}
a:
	m.G0 = x + 16
	if c == 0 {
		goto B
	}
	w = 1
i:
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	*I(p.Add(a, v(u(l0))+196)) = cO | w
C:
	return
B:
	e = Fn17715(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto h
	}
	bL = m.G0
	A = bL - 16
	m.G0 = A
	ak = i(*H(p.Add(a, v(u(l1))+22)))
	al = 7
	am = ak & al
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 2))))
	if am != an&al {
		goto k
	}
	switch am + -3 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	default:
		f = 1
	}
b:
	m.G0 = A + 16
	if f == 0 {
		goto H
	}
	w = 2
	goto i
h:
	return
j:
	c = 0
	goto a
q:
	c = 1
	goto a
A:
	if (ag|ad)&512 == 0 {
		goto I
	}
	do = Fn17696(m, l1)
	a = m.M
	dp = Fn17696(m, b)
	a = m.M
	c = base.F64_eq(do, dp)
	goto a
z:
	bJ = Fn17640(m, l1, b)
	a = m.M
	c = bJ
	goto a
y:
	a8 = *J(p.Add(a, u(l1)))
	cQ = *J(p.Add(a, u(b)))
	if a8 != cQ {
		c = 0
		goto a
	}
	if a8 == 0 {
		c = 1
		goto a
	}
	z = 0
	a9 = 0
J:
	bH = *I(p.Add(a, v(u(l1))+16))
	bI = *I(p.Add(a, v(u(b))+16))
	W = Fn17714(m, bH+z, bI+z)
	a = m.M
	if W == 0 {
		c = W
		goto a
	}
	ba = a9 + 1
	cR = *J(p.Add(a, u(l1)))
	if v(cR) <= v(ba) {
		c = W
		goto a
	}
	z = z + 24
	a9 = ba
	goto J
x:
	a7 = *J(p.Add(a, u(l1)))
	cP = *J(p.Add(a, u(b)))
	if a7 != cP {
		goto j
	}
	if base.I32_wrap_i64(a7) == 0 {
		goto q
	}
	bB = *I(p.Add(a, v(u(l1))+16))
	y = bB
K:
	Fn17639(m, x+12, b, y)
	a = m.M
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	bC = *I(p.Add(a, v(u(b))+16))
	bD = *I(p.Add(a, u(b)))
	if ah == bC+bD*48 {
		goto j
	}
	ai = 24
	bE = Fn17714(m, y+ai, ah+ai)
	a = m.M
	if bE == 0 {
		goto j
	}
	a0 = 48
	aj = y + a0
	bF = *I(p.Add(a, v(u(l1))+16))
	bG = *I(p.Add(a, u(l1)))
	if aj == bF+bG*a0 {
		goto q
	}
	y = aj
	goto K
I:
	cS = *J(p.Add(a, u(l1)))
	cT = *J(p.Add(a, u(b)))
	c = base.B2i32(cS == cT)
	goto a
H:
	g = Fn17716(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto h
	}
	bW = m.G0
	D = bW - 16
	m.G0 = D
	ar = i(*H(p.Add(a, v(u(l1))+22)))
	as = 7
	at = ar & as
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 22, 2))))
	if at != au&as {
		goto l
	}
	switch at + -3 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	default:
		h = 1
	}
c:
	m.G0 = D + 16
	if h == 0 {
		goto P
	}
	w = 4
	goto i
k:
	f = 0
	goto b
r:
	f = 1
	goto b
G:
	if (an|ak)&512 == 0 {
		goto Q
	}
	dq = Fn17696(m, l1)
	a = m.M
	dr = Fn17696(m, e)
	a = m.M
	f = base.F64_eq(dq, dr)
	goto b
F:
	bU = Fn17640(m, l1, e)
	a = m.M
	f = bU
	goto b
E:
	bc = *J(p.Add(a, u(l1)))
	cV = *J(p.Add(a, u(e)))
	if bc != cV {
		f = 0
		goto b
	}
	if bc == 0 {
		f = 1
		goto b
	}
	C = 0
	bd = 0
R:
	bS = *I(p.Add(a, v(u(l1))+16))
	bT = *I(p.Add(a, v(u(e))+16))
	X = Fn17714(m, bS+C, bT+C)
	a = m.M
	if X == 0 {
		f = X
		goto b
	}
	be = bd + 1
	cW = *J(p.Add(a, u(l1)))
	if v(cW) <= v(be) {
		f = X
		goto b
	}
	C = C + 24
	bd = be
	goto R
D:
	bb = *J(p.Add(a, u(l1)))
	cU = *J(p.Add(a, u(e)))
	if bb != cU {
		goto k
	}
	if base.I32_wrap_i64(bb) == 0 {
		goto r
	}
	bM = *I(p.Add(a, v(u(l1))+16))
	B = bM
S:
	Fn17639(m, A+12, e, B)
	a = m.M
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	bN = *I(p.Add(a, v(u(e))+16))
	bO = *I(p.Add(a, u(e)))
	if ao == bN+bO*48 {
		goto k
	}
	ap = 24
	bP = Fn17714(m, B+ap, ao+ap)
	a = m.M
	if bP == 0 {
		goto k
	}
	a1 = 48
	aq = B + a1
	bQ = *I(p.Add(a, v(u(l1))+16))
	bR = *I(p.Add(a, u(l1)))
	if aq == bQ+bR*a1 {
		goto r
	}
	B = aq
	goto S
Q:
	cX = *J(p.Add(a, u(l1)))
	cY = *J(p.Add(a, u(e)))
	f = base.B2i32(cX == cY)
	goto b
P:
	k = Fn17717(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto h
	}
	b7 = m.G0
	G = b7 - 16
	m.G0 = G
	ay = i(*H(p.Add(a, v(u(l1))+22)))
	az = 7
	aA = ay & az
	aB = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 22, 2))))
	if aA != aB&az {
		goto m
	}
	switch aA + -3 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	default:
		l = 1
	}
d:
	m.G0 = G + 16
	if l == 0 {
		goto X
	}
	w = 8
	goto i
l:
	h = 0
	goto c
s:
	h = 1
	goto c
O:
	if (au|ar)&512 == 0 {
		goto Y
	}
	ds = Fn17696(m, l1)
	a = m.M
	dt = Fn17696(m, g)
	a = m.M
	h = base.F64_eq(ds, dt)
	goto c
N:
	b5 = Fn17640(m, l1, g)
	a = m.M
	h = b5
	goto c
M:
	bg = *J(p.Add(a, u(l1)))
	c0 = *J(p.Add(a, u(g)))
	if bg != c0 {
		h = 0
		goto c
	}
	if bg == 0 {
		h = 1
		goto c
	}
	F = 0
	bh = 0
Z:
	b3 = *I(p.Add(a, v(u(l1))+16))
	b4 = *I(p.Add(a, v(u(g))+16))
	Y = Fn17714(m, b3+F, b4+F)
	a = m.M
	if Y == 0 {
		h = Y
		goto c
	}
	bi = bh + 1
	c1 = *J(p.Add(a, u(l1)))
	if v(c1) <= v(bi) {
		h = Y
		goto c
	}
	F = F + 24
	bh = bi
	goto Z
L:
	bf = *J(p.Add(a, u(l1)))
	cZ = *J(p.Add(a, u(g)))
	if bf != cZ {
		goto l
	}
	if base.I32_wrap_i64(bf) == 0 {
		goto s
	}
	bX = *I(p.Add(a, v(u(l1))+16))
	E = bX
aa:
	Fn17639(m, D+12, g, E)
	a = m.M
	av = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	bY = *I(p.Add(a, v(u(g))+16))
	bZ = *I(p.Add(a, u(g)))
	if av == bY+bZ*48 {
		goto l
	}
	aw = 24
	b0 = Fn17714(m, E+aw, av+aw)
	a = m.M
	if b0 == 0 {
		goto l
	}
	a2 = 48
	ax = E + a2
	b1 = *I(p.Add(a, v(u(l1))+16))
	b2 = *I(p.Add(a, u(l1)))
	if ax == b1+b2*a2 {
		goto s
	}
	E = ax
	goto aa
Y:
	c2 = *J(p.Add(a, u(l1)))
	c3 = *J(p.Add(a, u(g)))
	h = base.B2i32(c2 == c3)
	goto c
X:
	n = Fn17718(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto h
	}
	ci = m.G0
	N = ci - 16
	m.G0 = N
	aF = i(*H(p.Add(a, v(u(l1))+22)))
	aG = 7
	aH = aF & aG
	aI = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 22, 2))))
	if aH != aI&aG {
		goto n
	}
	switch aH + -3 {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto ae
	default:
		o = 1
	}
e:
	m.G0 = N + 16
	if o == 0 {
		goto af
	}
	w = 16
	goto i
m:
	l = 0
	goto d
t:
	l = 1
	goto d
W:
	if (aB|ay)&512 == 0 {
		goto ag
	}
	du = Fn17696(m, l1)
	a = m.M
	dv = Fn17696(m, k)
	a = m.M
	l = base.F64_eq(du, dv)
	goto d
V:
	cg = Fn17640(m, l1, k)
	a = m.M
	l = cg
	goto d
U:
	bk = *J(p.Add(a, u(l1)))
	c5 = *J(p.Add(a, u(k)))
	if bk != c5 {
		l = 0
		goto d
	}
	if bk == 0 {
		l = 1
		goto d
	}
	L = 0
	bl = 0
ah:
	ce = *I(p.Add(a, v(u(l1))+16))
	cf = *I(p.Add(a, v(u(k))+16))
	Z = Fn17714(m, ce+L, cf+L)
	a = m.M
	if Z == 0 {
		l = Z
		goto d
	}
	bm = bl + 1
	c6 = *J(p.Add(a, u(l1)))
	if v(c6) <= v(bm) {
		l = Z
		goto d
	}
	L = L + 24
	bl = bm
	goto ah
T:
	bj = *J(p.Add(a, u(l1)))
	c4 = *J(p.Add(a, u(k)))
	if bj != c4 {
		goto m
	}
	if base.I32_wrap_i64(bj) == 0 {
		goto t
	}
	b8 = *I(p.Add(a, v(u(l1))+16))
	K = b8
ai:
	Fn17639(m, G+12, k, K)
	a = m.M
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	b9 = *I(p.Add(a, v(u(k))+16))
	ca = *I(p.Add(a, u(k)))
	if aC == b9+ca*48 {
		goto m
	}
	aD = 24
	cb = Fn17714(m, K+aD, aC+aD)
	a = m.M
	if cb == 0 {
		goto m
	}
	a3 = 48
	aE = K + a3
	cc = *I(p.Add(a, v(u(l1))+16))
	cd = *I(p.Add(a, u(l1)))
	if aE == cc+cd*a3 {
		goto t
	}
	K = aE
	goto ai
ag:
	c7 = *J(p.Add(a, u(l1)))
	c8 = *J(p.Add(a, u(k)))
	l = base.B2i32(c7 == c8)
	goto d
af:
	q = Fn17719(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto h
	}
	ct = m.G0
	Q = ct - 16
	m.G0 = Q
	aM = i(*H(p.Add(a, v(u(l1))+22)))
	aN = 7
	aO = aM & aN
	aP = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 22, 2))))
	if aO != aP&aN {
		goto o
	}
	switch aO + -3 {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	default:
		r = 1
	}
f:
	m.G0 = Q + 16
	if r == 0 {
		goto an
	}
	w = 64
	goto i
n:
	o = 0
	goto e
u:
	o = 1
	goto e
ae:
	if (aI|aF)&512 == 0 {
		goto ao
	}
	dw = Fn17696(m, l1)
	a = m.M
	dx = Fn17696(m, n)
	a = m.M
	o = base.F64_eq(dw, dx)
	goto e
ad:
	cr = Fn17640(m, l1, n)
	a = m.M
	o = cr
	goto e
ac:
	bo = *J(p.Add(a, u(l1)))
	da = *J(p.Add(a, u(n)))
	if bo != da {
		o = 0
		goto e
	}
	if bo == 0 {
		o = 1
		goto e
	}
	P = 0
	bp = 0
ap:
	cp = *I(p.Add(a, v(u(l1))+16))
	cq = *I(p.Add(a, v(u(n))+16))
	aa = Fn17714(m, cp+P, cq+P)
	a = m.M
	if aa == 0 {
		o = aa
		goto e
	}
	bq = bp + 1
	db = *J(p.Add(a, u(l1)))
	if v(db) <= v(bq) {
		o = aa
		goto e
	}
	P = P + 24
	bp = bq
	goto ap
ab:
	bn = *J(p.Add(a, u(l1)))
	c9 = *J(p.Add(a, u(n)))
	if bn != c9 {
		goto n
	}
	if base.I32_wrap_i64(bn) == 0 {
		goto u
	}
	cj = *I(p.Add(a, v(u(l1))+16))
	O = cj
aq:
	Fn17639(m, N+12, n, O)
	a = m.M
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	ck = *I(p.Add(a, v(u(n))+16))
	cl = *I(p.Add(a, u(n)))
	if aJ == ck+cl*48 {
		goto n
	}
	aK = 24
	cm = Fn17714(m, O+aK, aJ+aK)
	a = m.M
	if cm == 0 {
		goto n
	}
	a4 = 48
	aL = O + a4
	cn = *I(p.Add(a, v(u(l1))+16))
	co = *I(p.Add(a, u(l1)))
	if aL == cn+co*a4 {
		goto u
	}
	O = aL
	goto aq
ao:
	dc = *J(p.Add(a, u(l1)))
	dd = *J(p.Add(a, u(n)))
	o = base.B2i32(dc == dd)
	goto e
an:
	s = Fn17720(m)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto h
	}
	cE = m.G0
	T = cE - 16
	m.G0 = T
	aT = i(*H(p.Add(a, v(u(l1))+22)))
	aU = 7
	aV = aT & aU
	aW = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 22, 2))))
	if aV != aW&aU {
		goto p
	}
	switch aV + -3 {
	case 0:
		goto ar
	case 1:
		goto as
	case 2:
		goto at
	case 3:
		goto au
	default:
		t = 1
	}
g:
	m.G0 = T + 16
	if t == 0 {
		goto C
	}
	w = 96
	goto i
o:
	r = 0
	goto f
v:
	r = 1
	goto f
am:
	if (aP|aM)&512 == 0 {
		goto av
	}
	dy = Fn17696(m, l1)
	a = m.M
	dz = Fn17696(m, q)
	a = m.M
	r = base.F64_eq(dy, dz)
	goto f
al:
	cC = Fn17640(m, l1, q)
	a = m.M
	r = cC
	goto f
ak:
	bs = *J(p.Add(a, u(l1)))
	df = *J(p.Add(a, u(q)))
	if bs != df {
		r = 0
		goto f
	}
	if bs == 0 {
		r = 1
		goto f
	}
	S = 0
	bt = 0
aw:
	cA = *I(p.Add(a, v(u(l1))+16))
	cB = *I(p.Add(a, v(u(q))+16))
	ab = Fn17714(m, cA+S, cB+S)
	a = m.M
	if ab == 0 {
		r = ab
		goto f
	}
	bu = bt + 1
	dg = *J(p.Add(a, u(l1)))
	if v(dg) <= v(bu) {
		r = ab
		goto f
	}
	S = S + 24
	bt = bu
	goto aw
aj:
	br = *J(p.Add(a, u(l1)))
	de = *J(p.Add(a, u(q)))
	if br != de {
		goto o
	}
	if base.I32_wrap_i64(br) == 0 {
		goto v
	}
	cu = *I(p.Add(a, v(u(l1))+16))
	R = cu
ax:
	Fn17639(m, Q+12, q, R)
	a = m.M
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	cv = *I(p.Add(a, v(u(q))+16))
	cw = *I(p.Add(a, u(q)))
	if aQ == cv+cw*48 {
		goto o
	}
	aR = 24
	cx = Fn17714(m, R+aR, aQ+aR)
	a = m.M
	if cx == 0 {
		goto o
	}
	a5 = 48
	aS = R + a5
	cy = *I(p.Add(a, v(u(l1))+16))
	cz = *I(p.Add(a, u(l1)))
	if aS == cy+cz*a5 {
		goto v
	}
	R = aS
	goto ax
av:
	dh = *J(p.Add(a, u(l1)))
	di = *J(p.Add(a, u(q)))
	r = base.B2i32(dh == di)
	goto f
p:
	t = 0
	goto g
w:
	t = 1
	goto g
au:
	if (aW|aT)&512 == 0 {
		goto ay
	}
	dA = Fn17696(m, l1)
	a = m.M
	dB = Fn17696(m, s)
	a = m.M
	t = base.F64_eq(dA, dB)
	goto g
at:
	cN = Fn17640(m, l1, s)
	a = m.M
	t = cN
	goto g
as:
	bw = *J(p.Add(a, u(l1)))
	dk = *J(p.Add(a, u(s)))
	if bw != dk {
		t = 0
		goto g
	}
	if bw == 0 {
		t = 1
		goto g
	}
	V = 0
	bx = 0
az:
	cL = *I(p.Add(a, v(u(l1))+16))
	cM = *I(p.Add(a, v(u(s))+16))
	ac = Fn17714(m, cL+V, cM+V)
	a = m.M
	if ac == 0 {
		t = ac
		goto g
	}
	by = bx + 1
	dl = *J(p.Add(a, u(l1)))
	if v(dl) <= v(by) {
		t = ac
		goto g
	}
	V = V + 24
	bx = by
	goto az
ar:
	bv = *J(p.Add(a, u(l1)))
	dj = *J(p.Add(a, u(s)))
	if bv != dj {
		goto p
	}
	if base.I32_wrap_i64(bv) == 0 {
		goto w
	}
	cF = *I(p.Add(a, v(u(l1))+16))
	U = cF
aA:
	Fn17639(m, T+12, s, U)
	a = m.M
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	cG = *I(p.Add(a, v(u(s))+16))
	cH = *I(p.Add(a, u(s)))
	if aX == cG+cH*48 {
		goto p
	}
	aY = 24
	cI = Fn17714(m, U+aY, aX+aY)
	a = m.M
	if cI == 0 {
		goto p
	}
	a6 = 48
	aZ = U + a6
	cJ = *I(p.Add(a, v(u(l1))+16))
	cK = *I(p.Add(a, u(l1)))
	if aZ == cJ+cK*a6 {
		goto w
	}
	U = aZ
	goto aA
ay:
	dm = *J(p.Add(a, u(l1)))
	dn = *J(p.Add(a, u(s)))
	t = base.B2i32(dm == dn)
	goto g
}
func Fn17857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, e, k, c, l, d, n, f, o, q, r, s, t, w i
	var x, y, z, A i
	var B j
	_ = l
	g = m.G0
	b = g - 16
	m.G0 = b
	Fn17859(m, b+4, l2, l3, l3-l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	l = base.B2i32(c < 0)
	if c < 0 {
		goto b
	}
	d = b + 4
c:
	n = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto d
	}
	f = c
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	m.T0[q].(func(*base.Module, i, i, i, i))(m, l0, e, d, d+f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	y = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < y {
		goto g
	}
	z = *I(p.Add(a, v(u(b))+4))
	A = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, z, A&2147483647)
	a = m.M
g:
	m.G0 = b + 16
	return
a:
	return
f:
	s = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto h
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto a
b:
	d = k
	goto c
d:
	f = n
	goto e
}
func Fn17873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, e, k, c, l, d, n, f, o, q, r, s, t, w i
	var x, y, z, A i
	var B j
	_ = l
	g = m.G0
	b = g - 16
	m.G0 = b
	Fn17877(m, b+4, l2, l3, l3-l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	l = base.B2i32(c < 0)
	if c < 0 {
		goto b
	}
	d = b + 4
c:
	n = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto d
	}
	f = c
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	m.T0[q].(func(*base.Module, i, i, i, i))(m, l0, e, d, d+f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	y = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < y {
		goto g
	}
	z = *I(p.Add(a, v(u(b))+4))
	A = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, z, A&2147483647)
	a = m.M
g:
	m.G0 = b + 16
	return
a:
	return
f:
	s = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto h
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto a
b:
	d = k
	goto c
d:
	f = n
	goto e
}
func Fn18261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, l, n, o, q, r, s, t, w, x, y, z, A, f, d i
	var g, B, h, C, D, E, F, e, G, j, H, b i
	if l0 == l1 {
		b = 1
		goto a
	}
	c = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 116, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 2 {
		b = c
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	if q != r {
		b = c
		goto a
	}
	s = *I(p.Add(a, u(l1)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 672, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 46 {
		b = c
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+44))
	z = *I(p.Add(a, v(u(l1))+44))
	if y != z {
		b = c
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+128))
	if A == 0 {
		b = 1
		goto a
	}
	f = 0
	d = f
	g = f
c:
	B = *I(p.Add(a, v(u(l0))+116))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(B+d)), 0, 4)))
	C = *I(p.Add(a, v(u(l1))+116))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+d)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 80, 4)))
	e = m.T0[F].(func(*base.Module, i, i, i) i)(m, h, D, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if e == 0 {
		b = e
		goto a
	}
	j = g + 1
	H = *I(p.Add(a, v(u(l0))+128))
	if u(j) < u(H) {
		d = d + 4
		g = j
		goto c
	}
	b = e
a:
	return b
b:
	return 0
}
func Fn18592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, B, C, D, e, f, c, n, g, E, o, F, q i
	var r, G, H, J, h, j, d, s, l, K, t, L, w, x, N, O i
	var P, Q i
	_, _ = N, P
	y = m.G0
	b = y - 560
	m.G0 = b
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if A != 13 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l3
	*I(p.Add(a, v(u(b))+16)) = l2
	Fn52178(m, 1356, 0, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 52, 4)))
	h = 1356
	j = 0
	d = -40
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[8]))), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[9]))), 0, 4)))
	if h < l {
		goto b
	}
	if s+l <= h {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	t = 2
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+(h-l)<<(uint(t)%32)+j<<(uint(t)%32))), 0, 4)))
	x = L
h:
	*I(p.Add(a, v(u(b))+4)) = l3
	*I(p.Add(a, u(b))) = l2
	N = Fn9424(m, b+48, x, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn9646(m, l0, b+48)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.G0 = b + 560
	return
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 52, 4)))
	e = 1356
	f = 0
	c = -40
i:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[8]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[9]))), 0, 4)))
	if e < g {
		goto c
	}
	if n+g <= e {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	o = 2
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+(e-g)<<(uint(o)%32)+f<<(uint(o)%32))), 0, 4)))
	r = F
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = l3
	*I(p.Add(a, v(u(b))+32)) = l2
	Fn25222(m, l1, 1, 1356, r, b+32)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto f
	}
a:
	return
k:
	r = 433701
	goto j
c:
	q = c + 4
	if q != 0 {
		f = n + f
		c = q
		goto i
	}
	goto k
d:
	x = 433701
	goto h
b:
	w = d + 4
	if w != 0 {
		j = s + j
		d = w
		goto g
	}
	goto d
	goto d
}
func Fn18719(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, j, k, l, n, o, q, c, d, e, r, s, f, t, b i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 172, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 8 {
		d = 2
		goto e
	}
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto f
	}
	c = 2
g:
	d = c
e:
	e = 5
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 172, 4)))
	f = m.T0[s].(func(*base.Module, i) i)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	switch f {
	case 0:
		b = e
		goto b
	case 1, 2, 3, 9, 13, 16:
		goto c
	case 4, 5:
		goto h
	case 6:
		goto i
	case 7, 12, 17, 18:
		goto j
	case 8:
		goto k
	case 10, 14:
		goto l
	case 11, 19:
		goto m
	case 15:
		goto d
	default:
	}
	switch f + -244 {
	case 0:
		goto c
	default:
	case 2:
		b = e
		goto b
	case 3:
		goto n
	case 4:
		goto o
	case 5, 6, 7, 8, 9, 10:
		goto d
	}
i:
	b = 0
b:
	return b
a:
	return 0
f:
	c = 3
	goto g
d:
	return 1
j:
	return 8
l:
	return 6
m:
	return 7
h:
	return 4
k:
	return d
o:
	return 10
n:
	return 9
c:
	return 2
}
func Fn19117(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, j, k, l, n, o, c, q, r, s, t, w, x, y, z i
	var A, C, d, D, e, f i
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 1))))
	if g != 0 {
		goto a
	}
	h = m.G1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+384)), 0, 4)))
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 684, 4)))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, l0, j)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+164))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 152, 4)))
	t = m.T0[s].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+164))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(y)
	return t
a:
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 680, 4)))
	m.T0[A].(func(*base.Module, i))(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	d = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(d)
	if d != 0 {
		f = 0
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = e
	*B(p.Add(a, v(u(l1))+12)) = b(e)
	*J(p.Add(a, u(l1))) = 1
	f = l1
c:
	return f
b:
	return 0
}
func Fn19132(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, o, q, r, s, t, w, x, y, c, d, f, z, A i
	var g, h, j, C, D, E, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if k != 1 {
		e = 0
		goto b
	}
	l = Fn13023(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	q = Fn10068(m, o, l1, l0+164)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	t = Fn10178(m, s, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		e = 1
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+220))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 524, 4)))
	*I(p.Add(a, v(u(l0))+120)) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	if f == 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 384, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 156, 4)))
	h = z
	j = A
e:
	*I(p.Add(a, v(u(c))+112)) = l0
	*I(p.Add(a, v(u(l0))+156)) = j
	if h != 15 {
		goto f
	}
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 497, 1))) = b(C)
f:
	D = Fn19127(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = D
b:
	return e
c:
	return 1
a:
	return 0
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 384, 4)))
	h = g
	j = g
	goto e
}
func Fn20603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, f, c, e, g, h i
	var b j
	d = 0
	f = m.G0
	c = f - 16
	m.G0 = c
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = b
	*I(p.Add(a, v(u(l0))+8)) = l1
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = d
	*I(p.Add(a, v(u(l0))+32)) = l2
	*J(p.Add(a, v(u(l0))+36)) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = b
	*I(p.Add(a, v(u(l0))+120)) = d
	*J(p.Add(a, v(u(l0))+112)) = b
	*I(p.Add(a, v(u(l0))+108)) = l2
	*J(p.Add(a, v(u(l0))+100)) = b
	*I(p.Add(a, v(u(l0))+56)) = l3
	*I(p.Add(a, u(l0))) = 10213352
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+41)), 0, 8))) = b
	e = l0 + 68
	*I(p.Add(a, v(u(l0))+60)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l3
	*I(p.Add(a, u(c))) = 1499119
	g = Fn9423(m, e, 32, 40132, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	*I(p.Add(a, v(u(l0))+64)) = g
	m.G0 = c + 16
	return l0
}
func Fn20887(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, l, n, o, c, q, e, r, s, f, t, w, x, y, g i
	var z, A, C, D, h, E, b i
	var F j
	k = m.G0
	d = k - 16
	m.G0 = d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	n = Fn16390(m, l, 20000, d+15)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		b = 1
		goto b
	}
	c = 1
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if q != c {
		goto c
	}
	e = *I(p.Add(a, v(u(l0))+24))
	if e == 0 {
		goto c
	}
	r = Fn10068(m, e, l1, l0+24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		b = c
		goto b
	}
c:
	f = l0 + 20
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	w = Fn10068(m, t, l1, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		b = c
		goto b
	}
	y = i(*B(p.Add(a, v(u(l0))+28)))
	if y != 0 {
		goto d
	}
	g = *I(p.Add(a, v(u(l0))+24))
	if g == 0 {
		goto d
	}
	z = Fn10068(m, g, l1, l0+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		b = c
		goto b
	}
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	F = *J(p.Add(a, v(u(l0))+20))
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 352, 8))) = F
	D = *I(p.Add(a, v(u(l1))+4))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 1024, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	*I(p.Add(a, v(u(h))+52)) = E | 1
	b = 0
b:
	m.G0 = d + 16
	return b
a:
	return 0
}
func Fn21439(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, k, l, d, n, o, e, q, r, s, t, w, x, y, z, A i
	var C, f, D, E, F, G, g, H, J, h, K, L, N, O, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 524, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if l == 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(c))+300))
	if d == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 4)))
	if n == 0 {
		goto a
	}
	o = i(*B(p.Add(a, v(u(c))+488)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = o & 1
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 296, 1))) = b(w)
	x = *I(p.Add(a, v(u(l0))+16))
	y = Fn25562(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 3 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+16))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 488, 1))))
	f = *I(p.Add(a, v(u(l0))+20))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 32, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 297, 1))) = b(base.B2i32(C == 0))
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 32, 4)))
	h = m.T0[J].(func(*base.Module, i) i)(m, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *I(p.Add(a, v(u(l0))+16))
	N = Fn25562(m, L)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		j = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))) = b(j)
		*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = N
		return j
	}
b:
	return 0
}
func Fn21542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, d, j, e, k, l, n, b, c, o, q, r i
	f = m.G0
	g = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	if u(j-e) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = e + 8
	b = e
b:
	c = l0 + l1*12 + 4
	if b != 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 0
d:
	return base.B2i32(b == 0)
a:
	k = Fn52150(m, d, 8)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		b = k
		goto b
	}
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(c))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(c))+8)) = r + 1
	goto d
}
func Fn21551(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, n, o, q, r, d, s, t, w, x, f, b, y, z, g, A i
	var B, C, D, e, h, E, F, j, G, H, J, K, k, l i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	if c == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if d == 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 48, 4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return w
	}
a:
	return 0
c:
	f = *I(p.Add(a, v(u(l0))+112))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if l1 == 0 {
		goto d
	}
	if b == 0 {
		return 0
	}
	e = b
	h = f
e:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+-12)), 0, 4)))
	j = e + F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	J = m.T0[H].(func(*base.Module, i, i) i)(m, j, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if l != 0 {
		e = l
		h = k
		goto e
	}
	return J
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+-12)), 0, 4)))
	g = b + z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	C = m.T0[B].(func(*base.Module, i, i) i)(m, g, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return C
}
func Fn22478(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, f, o, q, g, r, c, h, s, t, w, x, d, j, y, z i
	var A, C, k, l, D, E, F, G, e i
	_ = w
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if n != 1 {
		goto c
	}
	k = l0 + 20
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = F
b:
	return e
c:
	f = *I(p.Add(a, v(u(l0))+16))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	g = m.T0[q].(func(*base.Module, i) i)(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != -1 {
		e = g
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+16))
	h = 0
	*I(p.Add(a, v(u(l0))+16)) = h
	if c == h {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	d = *I(p.Add(a, v(u(l0))+20))
	if d != 0 {
		goto f
	}
	return -1
a:
	return 0
f:
	j = 1
	*B(p.Add(a, v(u(l0))+40)) = b(j)
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		e = j
		goto b
	}
	k = l0 + 20
	goto d
}
func Fn22507(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, d, t, f, w, x, y, g, z, A, h, c, C, D, E, j i
	var l, n, e, o, k, F, q, G, r, H, J, K i
	_ = J
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if s != 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	w = *I(p.Add(a, v(u(l0))+8))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 464, 4)))
	g = (y + 7) & -8
	if u(t-f) < u(g) {
		goto c
	}
	*I(p.Add(a, v(u(d))+4)) = f + g
	h = f
d:
	c = l0 + 24
	if h == 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+24)) = h
	C = *I(p.Add(a, v(u(l0))+8))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 364, 4)))
	*I(p.Add(a, v(u(l0))+28)) = E
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	l = 7
	n = j + l
	e = i(-2) << (uint(n&l) % 32)
	o = *I(p.Add(a, u(c)))
	if j != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = o
g:
	*I(p.Add(a, v(u(c))+8)) = 0
	*B(p.Add(a, v(u(c))+11)) = b(e)
a:
	F = *I(p.Add(a, v(u(l0))+28))
	q = i(u(F+31)>>3) & 536870908
	if q == 0 {
		goto b
	}
	G = *I(p.Add(a, v(u(l0))+24))
	base.MemoryFill(m, G, i(0), q)
b:
	r = *I(p.Add(a, v(u(l0))+12))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 288, 4)))
	if H == 0 {
		goto h
	}
	J = Fn13846(m, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto i
	}
h:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 0
	return 1
c:
	z = Fn52150(m, d, g)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		h = z
		goto d
	}
i:
	return 0
f:
	k = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = o + i(u(j+31)>>(uint(k)%32))&536870908 + -4
	switch i(u(n)>>(uint(k)%32)) & k {
	default:
		goto g
	case 1:
		goto j
	case 2:
		goto k
	case 3:
	}
	*I(p.Add(a, v(u(c))+8)) = -16777216
	*B(p.Add(a, v(u(c))+10)) = b(e)
	goto a
k:
	*I(p.Add(a, v(u(c))+8)) = -256
	*B(p.Add(a, v(u(c))+9)) = b(e)
	goto a
j:
	*I(p.Add(a, v(u(c))+8)) = -1
	*B(p.Add(a, v(u(c))+8)) = b(e)
	goto a
}
func Fn22528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var e, l, b, n, o, q, r, s, t, f, g, c, w, h, j, k i
	var d i
	e = 0
	l = m.G0
	b = l - 7680
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if n != 2 {
		d = e
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = l5
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	s = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+384)), 0, 4)))
	f = b + 3840
	g = 0
	c = Fn22529(m, t, l0, r+l3*112, l2, l4, f, f, g, b, b, g, q&1, l5, l6, l7, l8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if c != 0 {
		d = c
		goto a
	}
	h = *I(p.Add(a, u(l6)))
	j = *I(p.Add(a, u(l7)))
	if u(h) < u(j) {
		goto c
	}
	k = j
d:
	*I(p.Add(a, u(l7))) = k
	d = c
a:
	m.G0 = b + 7680
	return d
b:
	return 0
c:
	k = h
	goto d
}
func Fn22778(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, f, l, e, n, o, q, r, c, d, s, t, w, g, x i
	var y, h, z j
	k = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if f == 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+20))
	e = *I(p.Add(a, v(u(l0))+16))
	if u(l-e) < 40 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+16)) = e + 40
	c = f
	d = e
d:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	if s == 4 {
		goto e
	}
	t = 4
	*B(p.Add(a, v(u(c))+4)) = b(t)
e:
	*I(p.Add(a, u(c))) = d
	if d == 0 {
		goto a
	}
	base.MemoryCopy(m, d, l1, i(40))
	w = *I(p.Add(a, v(u(l0))+68))
	*I(p.Add(a, v(u(l0))+68)) = w + 8
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	h = y + 40
	*J(p.Add(a, v(u(l0))+104)) = h
	z = *J(p.Add(a, v(u(l0))+96))
	if v(h) < v(z) {
		goto a
	}
	g = 0
	Fn52178(m, 6110, g, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
a:
	return
c:
	n = Fn52150(m, l0+12, 40)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		r = *I(p.Add(a, v(u(l0))+68))
		c = r
		d = n
		goto d
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn22795(m *base.Module, l0 int32) {
	a := m.M
	var q, b, r, f, s, g, h, j, k, t, l, w, n, x, y, c i
	var z, d, A, C, e, o, D i
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))))
	if q != 0 {
		goto b
	}
	b = *I(p.Add(a, v(u(l0))+56))
	if b == 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	f = r + 1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if u(s) < u(f) {
		goto a
	}
	g = b
	h = f
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	k = h + -1
	if k != 0 {
		g = j
		h = k
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, v(u(l0))+64)) = l
	w = *I(p.Add(a, v(u(l0))+84))
	n = w << 3
	if n == 0 {
		goto d
	}
	base.MemoryFill(m, l, i(0), n)
d:
	x = *I(p.Add(a, v(u(l0))+64))
	o = x
e:
	*I(p.Add(a, v(u(l0))+68)) = o
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	*I(p.Add(a, v(u(l0))+92)) = D + 1
b:
	return
a:
	y = *I(p.Add(a, v(u(l0))+20))
	c = *I(p.Add(a, v(u(l0))+16))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	d = z << 3
	if u(y-c) < u(d) {
		goto f
	}
	*I(p.Add(a, v(u(l0))+16)) = c + d
	e = c
g:
	*I(p.Add(a, v(u(l0))+64)) = e
	o = e
	goto e
f:
	A = Fn52150(m, l0+12, d)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		e = A
		goto g
	}
	return
}
func Fn22867(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, d, e, f, q, r, s, t, g, w, h, c, x, k i
	var l i
	var y j
	n = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = l1
	*I(p.Add(a, v(u(l0))+4)) = 0
	b = Fn9012(m, 44)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = 1065353216
	d = 0
	*I(p.Add(a, v(u(b))+20)) = d
	*I(p.Add(a, v(u(b))+12)) = d
	*J(p.Add(a, u(b))) = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17901608, 4)))
	*I(p.Add(a, v(u(b))+16)) = e
	*I(p.Add(a, v(u(b))+8)) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	r = *I(p.Add(a, v(u(f))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = r
	*I(p.Add(a, v(u(b))+36)) = l1
	*I(p.Add(a, v(u(b))+28)) = q
	*I(p.Add(a, v(u(b))+24)) = l1
	Fn22868(m, b, 10)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	c = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = b
	if c == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn22864(m, c, x)
	a = m.M
	k = *I(p.Add(a, u(c)))
	l = 0
	*I(p.Add(a, u(c))) = l
	if k == l {
		goto d
	}
	Fn9058(m, k)
	a = m.M
d:
	Fn9018(m, c, 44)
	a = m.M
b:
	return
a:
	return
c:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = n
	g = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn22864(m, b, w)
	a = m.M
	h = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = g
	if h == g {
		goto e
	}
	Fn9058(m, h)
	a = m.M
e:
	Fn9018(m, b, 44)
	a = m.M
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	goto a
}
func Fn23148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, c, x, l, y, d, n, e, o, q, z, g, f, r, s, t i
	var A, C, D, E, F, G, K, L, j i
	w = m.G0
	c = w - 432
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5852, 4)))
	if x == 0 {
		goto c
	}
	l = 0
	Fn52178(m, 1223, l, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 1
b:
	m.G0 = c + 432
	return j
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 424, 8))) = 0
	base.MemoryFill(m, c+8, i(0), i(413))
	d = c + 28
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))) = b(n)
	e = n
d:
	o = d + e
	if e == 192 {
		goto e
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[10]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o+7)), 0, 1))) = b(q)
	if q != 0 {
		e = e + 1
		goto d
	}
f:
	*H(p.Add(a, v(u(d))+2)) = h(e)
	g = 0
	f = e + 8
g:
	r = d + f
	if g == 192 {
		goto h
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[10]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(s)
	t = 1
	if s != 0 {
		g = g + t
		f = f + t
		goto g
	}
i:
	C = f + -5
	*H(p.Add(a, u(d))) = h(C)
	D = i(*H(p.Add(a, v(u(d))+2)))
	E = f - D + -8
	*H(p.Add(a, v(u(d))+4)) = h(E)
	*I(p.Add(a, v(u(c))+428)) = 1018
	*I(p.Add(a, v(u(c))+424)) = 512845
	*I(p.Add(a, v(u(c))+24)) = 0
	*J(p.Add(a, v(u(c))+8)) = 4294967296
	F = Fn15017(m, l0+776, c+8, base.I64_extend_i32_u(l1))
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		j = 1
		goto b
	}
	K = Fn15141(m, l0, 1)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		j = K
		goto b
	}
a:
	return 0
e:
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o+7)), 0, 1))) = b(z)
	goto f
h:
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(A)
	goto i
}
func Fn23297(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, x, y, aa, ab, ac, z, ad, A, ae, af, ag, C, ah, g, ai i
	var k, D, c, E, aj, l, F, n, ak, al, am, an, ao, G, ap, o i
	var aq, q, K, f, L, ar, r, N, s, as, at, au, av, aw i
	var ax, d, O, P, Q, t, R, S, e, T, V, W, w, X, Y j
	_ = ae
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	x = *I(p.Add(a, v(u(l2))+4))
	y = x + 37
	if u(y) <= u(Z) {
		z = x
		goto b
	}
	aa = Fn28751(m, l2, y, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto c
	}
	ac = *I(p.Add(a, v(u(l2))+4))
	z = ac
b:
	ad = *I(p.Add(a, u(l2)))
	A = ad + z
	ae = 0
	ax = *J(p.Add(a, base.MemoryEA(m, 0, 1515628, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = ax
	af = *I(p.Add(a, base.MemoryEA(m, 0, 1515636, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+8)), 0, 4))) = af
	ag = *I(p.Add(a, v(u(l2))+4))
	C = ag + 11
	*I(p.Add(a, v(u(l2))+4)) = C
	d = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))))
	ah = *I(p.Add(a, u(l2)))
	g = ah + C
	ai = m.G0
	k = ai - 16
	m.G0 = k
	if !(-1 < d) {
	}
	D = Fn65655(m, k+15, d)
	a = m.M
	c = g + D
	if D&1 != 0 {
		goto d
	}
	l = c
	Q = d
e:
	if u(l) <= u(g) {
		goto f
	}
	F = l
	t = Q
g:
	n = F + -2
	R = 100
	S = base.I64_div_u_s(t, R)
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(t-S*R)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))) = h(ak)
	if u(g) < u(n) {
		F = n
		t = S
		goto g
	}
f:
	al = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(al)
	m.G0 = k + 16
	am = *I(p.Add(a, u(l2)))
	*I(p.Add(a, v(u(l2))+4)) = c - am
	an = 32
	*B(p.Add(a, u(c))) = b(an)
	ao = *I(p.Add(a, v(u(l2))+4))
	G = ao + 1
	*I(p.Add(a, v(u(l2))+4)) = G
	e = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))))
	ap = *I(p.Add(a, u(l2)))
	o = ap + G
	aq = m.G0
	q = aq - 16
	m.G0 = q
	if !(-1 < e) {
	}
	K = Fn65655(m, q+15, e)
	a = m.M
	f = o + K
	if K&1 != 0 {
		goto h
	}
	r = f
	W = e
i:
	if u(r) <= u(o) {
		goto j
	}
	N = r
	w = W
k:
	s = N + -2
	X = 100
	Y = base.I64_div_u_s(w, X)
	as = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(w-Y*X)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))) = h(as)
	if u(o) < u(s) {
		N = s
		w = Y
		goto k
	}
j:
	at = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(at)
	m.G0 = q + 16
	au = *I(p.Add(a, u(l2)))
	*I(p.Add(a, v(u(l2))+4)) = f - au
	av = *I(p.Add(a, v(u(l0))+48))
	Fn23428(m, av, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
c:
	return
a:
	return
d:
	E = c + -1
	O = 10
	P = base.I64_div_u_s(d, O)
	aj = base.I32_wrap_i64(d-P*O) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(aj)
	l = E
	Q = P
	goto e
h:
	L = f + -1
	T = 10
	V = base.I64_div_u_s(e, T)
	ar = base.I32_wrap_i64(e-V*T) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(ar)
	r = L
	W = V
	goto i
}
func Fn23443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, d, j, e, k, l, n, b, o, q, r, f, g i
	h = m.G0
	c = h - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	if u(j-e) < 24 {
		goto b
	}
	*I(p.Add(a, v(u(d))+4)) = e + 24
	b = e
c:
	if b != 0 {
		goto d
	}
	g = 0
e:
	m.G0 = c + 16
	return g
b:
	k = Fn52150(m, d, 24)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		b = k
		goto c
	}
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
a:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 0
	*I(p.Add(a, v(u(b))+4)) = l0
	*I(p.Add(a, u(b))) = l2
	*I(p.Add(a, v(u(b))+8)) = 14814388
	*I(p.Add(a, v(u(b))+12)) = b + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b
	o = Fn23444(m, l0+96, c+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(c))+12))
	if o != 0 {
		goto f
	}
	f = r
g:
	g = f
	goto e
f:
	f = 0
	goto g
}
func Fn23466(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, e, c, j, b, f, k, s, t, g, w, x, y, z, A, B i
	var l, n, C, d, o, D, h, q i
	_ = t
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	e = *I(p.Add(a, v(u(l0))+40))
	if e < 0 {
		c = r
	} else {
		c = e
	}
	if c < 1 {
	} else {
		j = l0 + 44
		b = e
		f = c<<2 + -4
		k = c + 1
		for {
			s = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
			t = base.B2i32(b < 0)
			if b < 0 {
				g = s
			} else {
				g = j
			}
			w = *I(p.Add(a, base.MemoryEA(m, v(u(g+f)), 0, 4)))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
			y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
			z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
			A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
			if z < A {
				h = b
			} else {
				B = *I(p.Add(a, v(u(l0))+48))
				if b < 0 {
					l = B
				} else {
					l = b
				}
				n = *I(p.Add(a, base.MemoryEA(m, v(u(g+l<<2+-4)), 0, 4)))
				if n == 0 {
					d = b
				} else {
					Fn9018(m, n, 8)
					a = m.M
					C = *I(p.Add(a, v(u(l0))+40))
					d = C
				}
				if d < 0 {
					D = *I(p.Add(a, v(u(l0))+48))
					*I(p.Add(a, v(u(l0))+48)) = D + -1
					h = d
				} else {
					o = d + -1
					*I(p.Add(a, v(u(l0))+40)) = o
					h = o
				}
			}
			q = k + -1
			if 1 < u(q) {
				b = h
				f = f + -4
				k = q
				continue
			}
			break
			break
		}
	}
	return
}
func Fn23805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, l, h, c, b, d, j, n, x, y, o, z, A, B, C, D i
	var E, q, k, r, F, G, s, H, J, K, L, N, O, t, w, e i
	var f i
	g = l0 + 4
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l != 0 {
		goto d
	}
	e = g
	f = g
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = e
	return f
d:
	c = g
	d = l
	h = c
	b = d
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	x = *I(p.Add(a, u(j)))
	y = *I(p.Add(a, v(u(j))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 112, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 12, 4)))
	D = m.T0[C].(func(*base.Module, i, i, i, i, i) i)(m, n, x, y, z, A)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if -1 < D {
		goto e
	}
	q = *I(p.Add(a, u(b)))
	if q != 0 {
		c = b
		d = q
		h = c
		b = d
		goto b
	}
	e = b
	f = b
	goto a
f:
	e = b
	f = t
	goto a
e:
	k = *I(p.Add(a, v(u(b))+16))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	F = *I(p.Add(a, u(k)))
	G = *I(p.Add(a, v(u(k))+4))
	s = *I(p.Add(a, u(l2)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 112, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i, i, i) i)(m, r, F, G, H, J)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if -1 < N {
		e = b
		f = h
		goto a
	}
	t = b + 4
	w = *I(p.Add(a, v(u(b))+4))
	if w != 0 {
		c = t
		d = w
		h = c
		b = d
		goto b
	}
	goto f
c:
	return 0
}
func Fn23919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, d, c, g, h, o, e, f, j, k, l, q, r i
	n = m.G0
	d = n - 400
	m.G0 = d
	c = 0
a:
	g = d + c
	if c == 192 {
		goto b
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(h)
	if h != 0 {
		c = c + 1
		goto a
	}
c:
	e = c + 2
	f = 0
d:
	j = d + e
	if f == 192 {
		goto e
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(j+-1)), 0, 1))) = b(k)
	l = 1
	if k != 0 {
		e = e + l
		f = f + l
		goto d
	}
f:
	Fn23900(m, l0, d, e, l1, l2, l3, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	m.G0 = d + 400
	return
b:
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(o)
	goto c
e:
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j+-1)), 0, 1))) = b(q)
	goto f
g:
	return
}
func Fn24010(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, D, c, E, F, G, f, l, h, n, o, g, H, q, r, s i
	var K, L, d, t, N, w, x, e, y, O, z, A, C i
	var P, Q, R j
	k = 0
	D = m.G0
	c = D - 64
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 61, 1))) = b(k)
	*I(p.Add(a, v(u(c))+28)) = k
	*J(p.Add(a, v(u(c))+20)) = 0
	*I(p.Add(a, v(u(c))+32)) = c + 28
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	Fn25558(m, E, c+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn23920(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+1024))
	l = 4
	h = c + l
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	*I(p.Add(a, v(u(f))+20)) = n
	g = f + 20
	if o == n {
		goto d
	}
	Fn15162(m, g, o)
	a = m.M
d:
	P = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+l)), 0, 8))) = P
	C = 12
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(c+C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+C)), 0, 8))) = Q
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	q = 0
	*I(p.Add(a, v(u(h))+16)) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, u(g))) = H
	if r == q {
		goto e
	}
	Fn15162(m, g, r)
	a = m.M
e:
	s = 24
	base.MemoryCopy(m, f+s, c+s, i(38))
	Fn24071(m, l0, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(c))+20))
	y = 0
	*I(p.Add(a, v(u(c))+20)) = y
	if e == y {
		goto b
	}
	if e == 0 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	Fn15338(m, e, O)
	a = m.M
	z = *I(p.Add(a, u(e)))
	A = 0
	*I(p.Add(a, u(e))) = A
	if z == A {
		goto f
	}
	Fn9058(m, z)
	a = m.M
f:
	Fn9018(m, e, 28)
	a = m.M
b:
	m.G0 = c + 64
	return
a:
	L = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	t = 0
	*I(p.Add(a, v(u(c))+20)) = t
	if d == t {
		goto c
	}
	if d == 0 {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	Fn15338(m, d, N)
	a = m.M
	w = *I(p.Add(a, u(d)))
	x = 0
	*I(p.Add(a, u(d))) = x
	if w == x {
		goto g
	}
	Fn9058(m, w)
	a = m.M
g:
	Fn9018(m, d, 28)
	a = m.M
c:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	return
}
func Fn24041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, A, g, f, h j
	var k, l, B, C, n, o, D, E, q, r, s, b, t, w, F, x i
	var y, c, G, H, z i
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	e = 32
	k = base.I32_wrap_i64(j(v(d) >> (uint(e) % 64)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	g = j(v(A) >> (uint(e) % 64))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	h = j(v(f) >> (uint(e) % 64))
	if g == h {
		z = k
	} else {
		l = base.I32_wrap_i64(d)
		B = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
		C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
		n = 2
		o = base.I32_wrap_i64(f)
		D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
		E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
		q = base.I32_wrap_i64(h)
		r = k
		for {
			s = -1
			b = r + s
			t = 6
			w = 67108860
			F = *I(p.Add(a, base.MemoryEA(m, v(u(B+C<<(uint(n)%32)+i(u(b)>>(uint(t)%32))&w)), 0, 4)))
			x = 255
			y = 2
			c = q + s
			G = *I(p.Add(a, base.MemoryEA(m, v(u(D+E<<(uint(n)%32)+i(u(c)>>(uint(t)%32))&w)), 0, 4)))
			H = *I(p.Add(a, base.MemoryEA(m, v(u(G+c&x<<(uint(y)%32))), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(F+b&x<<(uint(y)%32))), 0, 4))) = H
			if base.I32_wrap_i64(g) != c {
				q = c
				r = b
				continue
			}
			break
			break
		}
		z = b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = base.I64_extend_i32_u(z)<<32 | d&4294967295
	return
}
func Fn24185(m *base.Module, l0 int32) {
	a := m.M
	var f, g, r, h, b, s, c, t, w, x, y, j, z, A, l, d i
	var n, e, o, q, B, C i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9256, 4)))
	if f == 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+v(k[11])))
	r = *I(p.Add(a, v(u(l0))+v(k[12])))
	h = f + -1
	b = r + h
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(b)>>7)&33554428)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(s+b&511<<3)), 4, 4)))
	if c == 0 {
		l = b
		d = g
		n = h
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	m.T0[w].(func(*base.Module, i))(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	y = *I(p.Add(a, v(u(l0))+v(k[13])))
	j = y + -1
	z = *I(p.Add(a, v(u(l0))+v(k[12])))
	A = *I(p.Add(a, v(u(l0))+v(k[11])))
	l = j + z
	d = A
	n = j
b:
	*I(p.Add(a, v(u(l0))+v(k[13]))) = n
	e = *I(p.Add(a, v(u(l0))+v(k[14])))
	if e == d {
		goto d
	}
	o = (e-d)<<7 + -1
e:
	if u(o-l) < 1024 {
		goto a
	}
	q = -4
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e+q)), 0, 4)))
	Fn9018(m, B, 4096)
	a = m.M
	C = *I(p.Add(a, v(u(l0))+v(k[14])))
	*I(p.Add(a, v(u(l0))+v(k[14]))) = C + q
a:
	return
c:
	return
d:
	o = 0
	goto e
}
func Fn24191(m *base.Module, l0 int32) {
	a := m.M
	var y, c, f, z, A, b, g, B, C, D, E, d, h, F, j, G i
	var H, J, l, K, n, L, o, N, q, O, P, Q, r, R, T, s i
	var U, V, t, W, X, Y, Z, e, w, aa, x, ab i
	_, _, _, _ = F, H, Y, aa
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if y == 0 {
		goto b
	}
	c = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	if f == 0 {
		b = c
		goto c
	}
	Fn23139(m, c, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, u(l0)))
	b = A
c:
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = g
	B = *I(p.Add(a, v(u(b))+48))
	if B == g {
		goto d
	}
	Fn23918(m, b, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 17708512, 4)))
	if E == D {
		goto e
	}
	d = 18362016
	h = 0
f:
	F = Fn9546(m, d)
	a = m.M
	j = h + 1
	G = *I(p.Add(a, k[15]))
	if u(j) < u(G) {
		d = d + 56
		h = j
		goto f
	}
e:
	H = Fn9546(m, 17903192)
	a = m.M
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = l0 + 8
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	if K < 0 {
		goto g
	}
	n = l
h:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = l0 + 20
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 31, 1))))
	if N < 0 {
		goto i
	}
	q = o
j:
	O = Fn23895(m, n, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto k
	}
	Q = *I(p.Add(a, u(l0)))
	r = 0
	R = *I(p.Add(a, v(u(l0))+8))
	T = i(*S(p.Add(a, v(u(l0))+19)))
	if T < r {
		goto l
	}
	s = l
m:
	U = *I(p.Add(a, v(u(l0))+20))
	V = i(*S(p.Add(a, v(u(l0))+31)))
	if V < 0 {
		goto n
	}
	t = o
o:
	Fn23896(m, Q, r, s, t, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
k:
	X = 0
	Y = Fn9550(m, 17903192)
	a = m.M
	Z = *I(p.Add(a, k[15]))
	if Z == X {
		goto b
	}
	e = 18362016
	w = 0
p:
	aa = Fn9550(m, e)
	a = m.M
	x = w + 1
	ab = *I(p.Add(a, k[15]))
	if u(x) < u(ab) {
		e = e + 56
		w = x
		goto p
	}
b:
	return
a:
	return
g:
	n = J
	goto h
i:
	q = L
	goto j
l:
	s = R
	goto m
n:
	t = U
	goto o
}
func Fn24290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, c, j, d, k, l, n, b, o, e, q, r i
	f = m.G0
	g = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(j-d) < 8 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
b:
	if b != 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 0
d:
	return base.B2i32(b == 0)
a:
	k = Fn52150(m, c, 8)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		b = k
		goto b
	}
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	if l1 != 0 {
		goto f
	}
	e = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = e
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(l0))+24)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, v(u(l0))+28)) = r + 1
	goto d
f:
	e = l1 + 24
	goto g
}
func Fn24320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var r, s, k, f, t, w, g, x, l, n, c, o i
	var y, z, e, q, d j
	r = l5
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = y
	s = 12
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	k = 15060140
	*I(p.Add(a, v(u(l0))+44)) = k
	f = 0
	*B(p.Add(a, v(u(l0))+40)) = b(f)
	*I(p.Add(a, v(u(l0))+36)) = f
	*I(p.Add(a, v(u(l0))+32)) = k
	*I(p.Add(a, v(u(l0))+28)) = f
	e = 0
	*J(p.Add(a, v(u(l0))+20)) = e
	*I(p.Add(a, u(l0))) = 9948048
	t = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(t)
	w = 256
	*H(p.Add(a, v(u(l0))+96)) = h(w)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = e
	g = 1
	*B(p.Add(a, v(u(l0))+76)) = b(g)
	*J(p.Add(a, v(u(l0))+68)) = e
	*B(p.Add(a, v(u(l0))+64)) = b(g)
	*J(p.Add(a, v(u(l0))+56)) = e
	x = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if x&4096 != 0 {
		l = g
	} else {
		l = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = l
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = q
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = d
	n = 1
	*I(p.Add(a, v(u(l0))+136)) = n
	*B(p.Add(a, v(u(l0))+132)) = b(n)
	*I(p.Add(a, v(u(l0))+128)) = 2
	c = 0
	*I(p.Add(a, v(u(l0))+112)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8))) = d
	*I(p.Add(a, v(u(l0))+124)) = l3
	*I(p.Add(a, v(u(l0))+120)) = l2
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+180)) = c
	o = 15060140
	*I(p.Add(a, v(u(l0))+176)) = o
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+208)) = c
	*I(p.Add(a, v(u(l0))+204)) = o
	*J(p.Add(a, v(u(l0))+196)) = d
	*B(p.Add(a, v(u(l0))+192)) = b(r)
	*I(p.Add(a, v(u(l0))+188)) = l4
	*I(p.Add(a, u(l0))) = 9810380
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+168)), 0, 8))) = d
	return l0
}
func Fn25419(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var b, n, c, o, f, g, d, q, r, h, s, k, t, w, x, l i
	var y, e i
	var z, A j
	b = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if o == b {
		e = b
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if f == g {
		e = b
		goto a
	}
	d = f
b:
	q = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	h = 2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q+r<<(uint(h)%32)+i(u(d)>>6)&67108860)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(s+d&255<<(uint(h)%32))), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 188, 4)))
	z = m.T0[w].(func(*base.Module, i) j)(m, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if base.B2i32(z&((l2^-1)&2305843009213693951) == 0) == 0 {
		goto d
	}
	l = d + 1
	if g == l {
		e = b
		goto a
	}
	d = l
	goto b
a:
	m.G0 = c + 16
	return e
d:
	A = *J(p.Add(a, v(u(l0))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = A
	Fn52178(m, 1393, 0, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = 1
		goto a
	}
c:
	return 0
}
func Fn25798(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, d, e, q, f, b, r, g, s, h, j, t, c, k, w i
	var l, x, y, z i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	if n == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+140)) = 0
	}
	o = *I(p.Add(a, v(u(l0))+108))
	if o == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+108)) = 0
	}
	d = l0 + 84
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if e == 0 {
	} else {
		q = *I(p.Add(a, v(u(d))+4))
		f = e
		b = q + 24
		for {
			r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			if r == 0 {
			} else {
				*I(p.Add(a, u(b))) = 0
			}
			g = b + -16
			s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
			if s == 0 {
			} else {
				*I(p.Add(a, u(g))) = 0
			}
			h = f + -1
			if h != 0 {
				f = h
				b = b + 64
				continue
			}
			break
			break
		}
		*I(p.Add(a, v(u(d))+8)) = 0
	}
	j = *I(p.Add(a, v(u(l0))+76))
	if j == 0 {
	} else {
		t = *I(p.Add(a, v(u(l0))+72))
		c = t + 12
		k = j
		for {
			w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			if w == 0 {
			} else {
				*I(p.Add(a, u(c))) = 0
			}
			l = k + -1
			if l != 0 {
				c = c + 48
				k = l
				continue
			}
			break
			break
		}
		*I(p.Add(a, v(u(l0))+76)) = 0
	}
	x = *I(p.Add(a, v(u(l0))+60))
	if x == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+60)) = 0
	}
	y = *I(p.Add(a, v(u(l0))+40))
	if y == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+40)) = 0
	}
	z = *I(p.Add(a, v(u(l0))+12))
	if z == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+12)) = 0
	}
	return l0
}
func Fn25898(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, e, O, P, c, f, Q, R, S, w, T, h, x, U, y, V i
	var z, W, k, A, X, d, g, Y, Z, aa, B, ab, l, C, ac, D i
	var E i
	var n, ad, o, ae, af, F, ag, G, q, H, r, ah, ai, K, aj, L j
	var s, N, t j
	b = l0
	n = 0
a:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if u(e+-2) < 2 {
		goto j
	}
	if u(e) <= 4 {
		goto k
	}
l:
	switch e + -100 {
	case 0:
		goto m
	case 1:
		goto b
	case 2:
		goto n
	default:
	}
o:
	t = 0
c:
	return t | n
n:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	if z == 0 {
		goto o
	}
	W = *I(p.Add(a, v(u(b))+44))
	k = W
	A = z << 2
	H = 0
p:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	d = X
	r = 0
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if u(g+-2) < 2 {
		goto q
	}
	if u(g) <= 4 {
		goto r
	}
s:
	switch g + -100 {
	case 0:
		goto t
	case 1:
		goto e
	case 2:
		goto u
	default:
	}
v:
	s = 0
f:
	N = s | r | H
	E = A + -4
	if E != 0 {
		k = k + 4
		A = E
		H = N
		goto p
	}
	t = N
	goto c
b:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	c = P
	o = 0
g:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if u(f+-2) < 2 {
		goto w
	}
	if u(f) <= 4 {
		goto x
	}
y:
	switch f + -100 {
	case 0:
		goto z
	case 1:
		goto h
	case 2:
		goto A
	default:
	}
B:
	q = 0
i:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	b = V
	n = q | o | n
	goto a
k:
	if i(1)<<(uint(e)%32)&19 != 0 {
		goto b
	}
	goto l
j:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	b = O
	goto a
m:
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	t = ad
	goto c
A:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if w == 0 {
		goto B
	}
	T = *I(p.Add(a, v(u(c))+44))
	h = T
	x = w << 2
	F = 0
C:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ag = Fn25898(m, U)
	a = m.M
	G = ag | F
	y = x + -4
	if y != 0 {
		h = h + 4
		x = y
		F = G
		goto C
	}
	q = G
	goto i
h:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	af = Fn25898(m, R)
	a = m.M
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	c = S
	o = af | o
	goto g
x:
	if i(1)<<(uint(f)%32)&19 != 0 {
		goto h
	}
	goto y
w:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	c = Q
	goto g
z:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	q = ae
	goto i
u:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	if B == 0 {
		goto v
	}
	ab = *I(p.Add(a, v(u(d))+44))
	l = ab
	C = B << 2
	K = 0
D:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aj = Fn25898(m, ac)
	a = m.M
	L = aj | K
	D = C + -4
	if D != 0 {
		l = l + 4
		C = D
		K = L
		goto D
	}
	s = L
	goto f
e:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	ai = Fn25898(m, Z)
	a = m.M
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	d = aa
	r = ai | r
	goto d
r:
	if i(1)<<(uint(g)%32)&19 != 0 {
		goto e
	}
	goto s
q:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	d = Y
	goto d
t:
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	s = ah
	goto f
}
func Fn25915(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, l, g, c, b, n, o, q, r, s, t, w, x, y, h, j i
	var z, d, e, A, k, B i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	if f == 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(l1))+60))
	g = f << 2
	c = l
d:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 116, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q != 2 {
		goto a
	}
	s = *I(p.Add(a, u(b)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 672, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if w != 1 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 292, 4)))
	if y != l0 {
		goto a
	}
	return 1
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4)))
	if j != 0 {
		goto e
	}
	return 0
a:
	h = g + -4
	if h != 0 {
		g = h
		c = c + 4
		goto d
	}
	goto b
c:
	return 0
e:
	z = *I(p.Add(a, v(u(l1))+76))
	d = z
	e = j<<2 + -4
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 292, 4)))
	B = base.B2i32(k == l0)
	if k == l0 {
		goto g
	}
	if e != 0 {
		d = d + 4
		e = e + -4
		goto f
	}
g:
	return B
}
func Fn26002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, s, e, f, t, w, c, x, k, d, l, g, y, h, n i
	var z, o, q, A i
	var B, C j
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(r) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	f = (l1*20 + 7) & -8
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
	return 0
d:
	x = *I(p.Add(a, v(u(l0))+8))
	if x == 0 {
		goto e
	}
	k = 0
	d = k
	l = k
f:
	g = c + d
	y = *I(p.Add(a, v(u(l0))+4))
	h = y + d
	B = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = B
	n = 16
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h+n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+n)), 0, 4))) = z
	o = 8
	C = *J(p.Add(a, base.MemoryEA(m, v(u(h+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+o)), 0, 8))) = C
	q = l + 1
	A = *I(p.Add(a, v(u(l0))+8))
	if u(q) < u(A) {
		d = d + 20
		l = q
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn26162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var n, w, c, x, o, y, f, z, A, g, h, e, q, l, C, r i
	var D, s, t, E, F, d i
	var G j
	n = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if x != 2 {
		d = n
		goto a
	}
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(o)
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if y != o {
		goto d
	}
	d = base.B2i32(l2 == 34) | base.B2i32(l2 == 5)
a:
	m.G0 = c + 16
	return d
d:
	if l2 == 34 {
		goto e
	}
	if l2 != 5 {
		d = n
		goto a
	}
e:
	f = 1
	*B(p.Add(a, v(u(l0))+9)) = b(f)
	if l2 != 34 {
		goto f
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1568, 8)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 52, 4)))
	g = 3186
	h = 0
	e = -40
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[8]))), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[9]))), 0, 4)))
	if g < l {
		goto b
	}
	if q+l <= g {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	r = 2
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+(g-l)<<(uint(r)%32)+h<<(uint(r)%32))), 0, 4)))
	t = D
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = t
	*I(p.Add(a, v(u(c))+8)) = 360930
	*J(p.Add(a, u(c))) = G
	Fn52178(m, 3170, 0, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	d = f
	goto a
f:
	Fn52178(m, 1041, 1024, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	d = f
	goto a
i:
	t = 433701
	goto h
b:
	s = e + 4
	if s != 0 {
		h = q + h
		e = s
		goto g
	}
	goto i
c:
	return 0
}
func Fn26176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w, x, y, z, A, B, C, D, E, F, G, H i
	Fn26178(m, l0, l1, l2)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	e = Fn9694(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9694(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn9471(m, e, g)
	a = m.M
	if -1 < j {
		goto b
	}
	k = *I(p.Add(a, u(l2)))
	l = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = l
	*I(p.Add(a, u(l3))) = k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, u(l2)))
	q = Fn9694(m, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9694(m, n)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn9471(m, q, s)
	a = m.M
	if -1 < w {
		goto b
	}
	x = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = y
	*I(p.Add(a, u(l2))) = x
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, u(l1)))
	B = Fn9694(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn9694(m, z)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn9471(m, B, D)
	a = m.M
	if -1 < F {
		goto b
	}
	G = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = H
	*I(p.Add(a, u(l1))) = G
b:
	return
a:
	return
}
func Fn26214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, c, e, k, f, g, l, n, o, h, d i
	j = m.G0
	c = j - 16
	m.G0 = c
	if 3 < u(l0+-249) {
		goto f
	}
	e = 0
	Fn52178(m, 1502, e, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
g:
	d = 1
b:
	m.G0 = c + 16
	return d
c:
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = h
	d = h
	goto b
d:
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(o)
	goto c
f:
	if 19 < u(l0) {
		goto e
	}
	f = i(1) << (uint(l0) % 32)
	if f&809984 != 0 {
		goto h
	}
	if f&782 != 0 {
		goto i
	}
	if l0 != 15 {
		goto e
	}
	goto d
a:
	return 0
e:
	if u(l0+-253) < 2 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l1
	Fn52178(m, 1659, 0, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto g
h:
	l = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(l)
	goto c
i:
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 2
	d = g
	goto b
}
func Fn26260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, f, e, j, c, g, x, k, l, n, y, z, A, C, D, E i
	var F, G, H, J, K, L, h, o, N, O, P, Q, q, R, S, T i
	var r, s, U, t, w i
	if u(l3) <= u(l2) {
		w = 0
		goto c
	}
	d = l0
	f = l1
	e = l2
	j = 0
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if g != 0 {
		goto e
	}
	h = c
	o = e
f:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 108, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = *I(p.Add(a, u(d)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 272, 4)))
	m.T0[S].(func(*base.Module, i, i, i))(m, q, o, P)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = 4
	s = j + 1
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = e + U
	if u(t) < u(l3) {
		d = d + r
		f = f + r
		e = t
		j = s
		goto d
	}
	w = s
c:
	return w
e:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if x == 0 {
		goto g
	}
	k = 0
	l = *I(p.Add(a, v(u(c))+12))
	if l == k {
		goto h
	}
	n = l + k
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	A = y | z
	*B(p.Add(a, u(n))) = b(A)
b:
	L = *I(p.Add(a, u(d)))
	h = L
	o = e + 1
	goto f
g:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	K = H & (J ^ -1)
	*B(p.Add(a, u(g))) = b(K)
	goto b
h:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if C != 1 {
		goto i
	}
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(D)
	E = m.G1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = G
i:
	goto b
a:
	return 0
}
func Fn26389(m *base.Module, l0 int32) int32 {
	d := m.M
	var c, a, b i
	c = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 0, 4)))
	a = c & 383
	switch a + -1 {
	case 0:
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
	default:
	}
	switch a + -257 {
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
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	default:
		b = 0
	}
q:
	return b
p:
	b = l0 + 24
	goto q
m:
	return l0 + 24
i:
	return l0 + 24
o:
	return l0 + 24
n:
	return l0 + 24
l:
	return l0 + 24
k:
	return l0 + 24
j:
	return l0 + 24
h:
	return l0 + 24
e:
	return l0 + 24
a:
	return l0 + 24
g:
	return l0 + 24
f:
	return l0 + 24
d:
	return l0 + 24
c:
	return l0 + 24
b:
	return l0 + 24
}
func Fn26600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var c, l, h, n, o, j, f, q, r, d, e, s, k, g, t i
	c = Fn13049(m, l0, l1, l2, l3, l4, l6, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4))) = h
	*I(p.Add(a, u(c))) = 9942596
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 172, 4)))
	if n == h {
		goto c
	}
	*I(p.Add(a, v(u(c))+112)) = l3
c:
	*I(p.Add(a, v(u(c))+144)) = l7
	*I(p.Add(a, v(u(c))+116)) = l5
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l7)), 472, 1))))
	if o != 0 {
		goto d
	}
	j = l7
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 524, 4)))
	if f == 0 {
		goto f
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 472, 1))))
	if q != 1 {
		j = f
		goto e
	}
d:
	r = 1
	*B(p.Add(a, v(u(c))+105)) = b(r)
	d = l7
a:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 4)))
	if e != 0 {
		goto g
	}
	*I(p.Add(a, v(u(c))+164)) = d
f:
	return c
b:
	return 0
g:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 472, 1))))
	if s != 1 {
		d = e
		goto a
	}
	k = e
h:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 472, 1))))
	if t != 0 {
		k = g
		goto h
	}
	d = g
	goto a
}
func Fn26725(m *base.Module, l0 int32) {
	a := m.M
	var g, w, x, h, j, y, b, k, z, A, d, e, l, n, o, q i
	var f, r, B, s, t, c i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 4)))
	x = *I(p.Add(a, v(u(g))+100))
	if w == x {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	j = *I(p.Add(a, v(u(l0))+68))
	if u(j) <= u(h) {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+16))
	b = h
d:
	k = y + b<<2
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	if d == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	if u(e+-1) < 5 {
		goto e
	}
	if e == 0 {
		goto b
	}
	c = b
c:
	if u(c) < u(j) {
		b = c
		goto d
	}
a:
	return
b:
	c = b + 1
	goto c
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	n = l + b
	o = n + -1
	if o < b {
		goto f
	}
	if e == 1 {
		goto g
	}
	q = o
h:
	f = k
	r = l
i:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4))) = q
	*I(p.Add(a, v(u(s))+20)) = b
	t = r + -1
	if t != 0 {
		f = f + 4
		r = t
		goto i
	}
f:
	c = n
	goto c
g:
	q = -2
	goto h
}
func Fn27144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, j, d, t, w, x, e, y, z, A, f, g, c, l, h i
	var B, n, C, o, q, D, E, F, r, G, H, J i
	s = m.G0
	b = s - 16
	m.G0 = b
	switch l3 {
	case 0:
		goto g
	case 1:
		j = 596
		goto c
	case 2:
		goto d
	default:
	}
a:
	m.G0 = b + 16
	return
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn14698(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+j)), 0, 4)))
	e = m.T0[x].(func(*base.Module, i, i) i)(m, d, 2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	if e != 131 {
		goto h
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 52, 4)))
	f = 1031
	g = 0
	c = -40
i:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[8]))), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[9]))), 0, 4)))
	if f < h {
		goto e
	}
	if l+h <= f {
		goto e
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	n = 2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B+(f-h)<<(uint(n)%32)+g<<(uint(n)%32))), 0, 4)))
	q = C
j:
	D = *I(p.Add(a, u(l1)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 204, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = E
	Fn25222(m, l0, 0, 1031, q, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
d:
	j = 592
	goto c
g:
	if l2 == 0 {
		goto a
	}
	goto d
b:
	return
h:
	r = *I(p.Add(a, v(u(l1))+4))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 48, 4)))
	m.T0[H].(func(*base.Module, i, i, i))(m, r, e, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
f:
	q = 433701
	goto j
e:
	o = c + 4
	if o != 0 {
		g = l + g
		c = o
		goto i
	}
	goto f
	goto f
}
func Fn27179(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, y, z, f, A, j, k, b, B, l, g, n, C, D, o, E i
	var F, h, G, H, J, q, K, L, r, N, s, t, c, O, w, x i
	var d i
	_ = O
	e = 0
	if l0 == e {
		d = e
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 316, 4)))
	f = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == k {
		d = e
		goto a
	}
	b = j
c:
	B = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if g != 0 {
		goto d
	}
	n = B
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+-48)), 0, 4)))
	o = n + D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	h = m.T0[F].(func(*base.Module, i) i)(m, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if J < 0 {
		goto f
	}
	q = h
g:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 112, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 32, 4)))
	r = m.T0[L].(func(*base.Module, i, i, i) i)(m, l, q, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	s = base.B2i32(r == 0)
	if r == 0 {
		d = s
		goto a
	}
	t = b + 4
	c = *I(p.Add(a, v(u(f))+4))
	O = base.B2i32(b == c)
	if b == c {
		goto h
	}
	w = t
i:
	if b == c {
		goto j
	}
	x = t
k:
	if x != k {
		b = w
		goto c
	}
	d = s
a:
	return d
b:
	return 0
d:
	n = g + 32
	goto e
f:
	q = H
	goto g
h:
	w = b
	goto i
j:
	x = c
	goto k
}
func Fn27405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	a := m.M
	var e, b, f, g, h, k, l, n, c, d, o, q, r, s, t, w i
	var x, y, z i
	var A, B j
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 300, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 616, 4)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	B = *J(p.Add(a, u(l2)))
	*J(p.Add(a, v(u(l2))+4)) = 0
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+12)), 0, 4))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = B
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = A
	d = Fn25263(m, l0, b, c, l3, n, c, c, -1, 1, l4, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(b))+8))
	if q == 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+8)) = 0
b:
	Fn18667(m, l0, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, u(l1)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn25258(m, l0, d, w)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = b + 16
		return y
	}
a:
	return 0
}
func Fn27408(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, w, x, y, z, k, l, n, A, B, o, q, d, r, s i
	var t, C, e, f, D, g, E, c i
	var F j
	_ = x
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if h == 0 {
		goto c
	}
	b = h
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 300, 4)))
	x = Fn26706(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(b))+300))
	k = z + 576
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if n == 0 {
		goto f
	}
	A = Fn28206(m, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		k = l
		goto e
	}
f:
	o = *I(p.Add(a, v(u(b))+300))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 424, 8)))
	*J(p.Add(a, v(u(o))+424)) = F + 1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 520, 4)))
	if q != 0 {
		b = q
		goto d
	}
c:
	d = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	if r == d {
		c = d
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	if t == 0 {
		c = d
		goto b
	}
	C = *I(p.Add(a, v(u(s))+24))
	e = C
	f = t<<2 + -4
g:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = Fn27407(m, D+60)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g != 0 {
		c = g
		goto b
	}
	if f != 0 {
		e = e + 4
		f = f + -4
		goto g
	}
	c = g
b:
	return c
a:
	return 0
}
func Fn27570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32) int32 {
	a := m.M
	var q, r, s, c, t, e, f, g, h, w, j, l, d, x, n, o i
	_ = q
	q = 17902200
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 4, 4)))
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+132)) = l15
	*I(p.Add(a, v(u(l0))+128)) = l14
	*I(p.Add(a, v(u(l0))+124)) = c
	*I(p.Add(a, v(u(l0))+120)) = l13
	*I(p.Add(a, v(u(l0))+116)) = l4
	*I(p.Add(a, v(u(l0))+112)) = l11
	*I(p.Add(a, v(u(l0))+36)) = 22
	*I(p.Add(a, v(u(l0))+32)) = l16
	*I(p.Add(a, v(u(l0))+28)) = l3
	*I(p.Add(a, v(u(l0))+24)) = l12
	*B(p.Add(a, v(u(l0))+20)) = b(c)
	*I(p.Add(a, v(u(l0))+16)) = c
	*I(p.Add(a, v(u(l0))+4)) = c
	*I(p.Add(a, u(l0))) = 10272720
	*I(p.Add(a, v(u(l0))+8)) = l1
	t = Fn9478(m, l1)
	a = m.M
	*I(p.Add(a, v(u(l0))+12)) = t
	e = 56
	base.MemoryFill(m, l0+e, i(0), e)
	*I(p.Add(a, v(u(l0))+68)) = s
	*I(p.Add(a, v(u(l0))+48)) = l2
	*I(p.Add(a, v(u(l0))+44)) = r
	*I(p.Add(a, v(u(l0))+40)) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 952, 8))) = 0
	*I(p.Add(a, v(u(l0))+652)) = 1
	*J(p.Add(a, v(u(l0))+72)) = base.I64_extend_i32_s(l9)
	*I(p.Add(a, v(u(l0))+52)) = l4 + 17709728
	f = 0
	*B(p.Add(a, v(u(l0))+689)) = b(f)
	*B(p.Add(a, v(u(l0))+656)) = b(f)
	g = l0 + 140
	base.MemoryFill(m, g, i(0), i(512))
	*I(p.Add(a, v(u(l0))+96)) = g
	h = *I(p.Add(a, base.MemoryEA(m, 17902200, 4, 4)))
	if h == 0 {
		*I(p.Add(a, k[16])) = l0
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = l0
	}
	*I(p.Add(a, k[17])) = l0
	*I(p.Add(a, v(u(l0))+100)) = l10
	*I(p.Add(a, v(u(l0))+64)) = 5
	*I(p.Add(a, u(l0))) = 10822576
	w = base.I32_rem_u_s(l8, l10)
	*J(p.Add(a, v(u(l0))+88)) = base.I64_extend_i32_u(l8 - w)
	j = base.I32_rem_u_s(l7, l10)
	if j != 0 {
		l = l10 - j
	} else {
		l = 0
	}
	*J(p.Add(a, v(u(l0))+80)) = base.I64_extend_i32_s(l + l7)
	d = *I(p.Add(a, v(u(l0))+116))
	x = *I(p.Add(a, v(u(l0))+28))
	n = x & 1023
	if n == 2 {
		o = d + 17706392
	} else {
		o = 0
	}
	*I(p.Add(a, v(u(l0))+56)) = o
	if n != 2 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[18]))), 0, 4))) = l8
	}
	if d < 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 17709728, 4))) = l9
	}
	return l0
}
func Fn27610(m *base.Module, l0 float64, l1 int32) float64 {
	b := m.M
	var a, e, f j
	var c, g i
	var h d
	a = base.I64_reinterpret_f64(l0)
	c = base.I32_wrap_i64(j(v(a)>>52)) & 2047
	g = c + -1023
	if u(c) < 1075 {
		goto b
	}
	*D(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8))) = l0
	if a&4503599627370495 == 0 {
		goto c
	}
	if g == 1024 {
		h = l0
		goto a
	}
c:
	return base.F64_reinterpret_i64(a & j(-9223372036854775807-1))
a:
	return h
b:
	if !(1022 < u(c)) {
		*J(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8))) = a & j(-9223372036854775807-1)
		return l0
	}
	e = base.I64_extend_i32_u(g)
	if a<<(uint(e)%64)&4503599627370495 == 0 {
		*D(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8))) = l0
		return base.F64_reinterpret_i64(a & j(-9223372036854775807-1))
	}
	f = j(-4503599627370496) >> (uint(e) % 64) & a
	*J(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8))) = f
	h = base.F64_sub(l0, base.F64_reinterpret_i64(f))
	goto a
}
func Fn27612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32) int32 {
	a := m.M
	var q, r, s, c, t, e, f, g, h, w, j, l, d, x, n, o i
	_ = q
	q = 17902200
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+132)) = l14
	*I(p.Add(a, v(u(l0))+128)) = l13
	*I(p.Add(a, v(u(l0))+124)) = c
	*I(p.Add(a, v(u(l0))+120)) = l12
	*I(p.Add(a, v(u(l0))+116)) = l4
	*I(p.Add(a, v(u(l0))+112)) = l10
	*I(p.Add(a, v(u(l0))+36)) = 3
	*I(p.Add(a, v(u(l0))+32)) = l15
	*I(p.Add(a, v(u(l0))+28)) = l3
	*I(p.Add(a, v(u(l0))+24)) = l11
	*B(p.Add(a, v(u(l0))+20)) = b(c)
	*I(p.Add(a, v(u(l0))+16)) = c
	*I(p.Add(a, v(u(l0))+4)) = c
	*I(p.Add(a, u(l0))) = 10272720
	*I(p.Add(a, v(u(l0))+8)) = l1
	t = Fn9478(m, l1)
	a = m.M
	*I(p.Add(a, v(u(l0))+12)) = t
	e = 56
	base.MemoryFill(m, l0+e, i(0), e)
	*I(p.Add(a, v(u(l0))+68)) = s
	*I(p.Add(a, v(u(l0))+48)) = l2
	*I(p.Add(a, v(u(l0))+44)) = r
	*I(p.Add(a, v(u(l0))+40)) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 952, 8))) = 0
	*I(p.Add(a, v(u(l0))+652)) = 1
	*J(p.Add(a, v(u(l0))+72)) = base.I64_extend_i32_u(l8)
	*I(p.Add(a, v(u(l0))+52)) = l4 + 17709728
	f = 0
	*B(p.Add(a, v(u(l0))+689)) = b(f)
	*B(p.Add(a, v(u(l0))+656)) = b(f)
	g = l0 + 140
	base.MemoryFill(m, g, i(0), i(512))
	*I(p.Add(a, v(u(l0))+96)) = g
	h = *I(p.Add(a, base.MemoryEA(m, 17902200, 4, 4)))
	if h == 0 {
		*I(p.Add(a, k[16])) = l0
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = l0
	}
	*I(p.Add(a, k[17])) = l0
	*I(p.Add(a, v(u(l0))+100)) = l9
	*I(p.Add(a, v(u(l0))+64)) = 6
	*I(p.Add(a, u(l0))) = 10828856
	w = base.I32_rem_u_s(l7, l9)
	*J(p.Add(a, v(u(l0))+88)) = base.I64_extend_i32_u(l7 - w)
	j = base.I32_rem_u_s(l6, l9)
	if j != 0 {
		l = l9 - j
	} else {
		l = 0
	}
	*J(p.Add(a, v(u(l0))+80)) = base.I64_extend_i32_u(l + l6)
	d = *I(p.Add(a, v(u(l0))+116))
	x = *I(p.Add(a, v(u(l0))+28))
	n = x & 1023
	if n == 2 {
		o = d + 17706392
	} else {
		o = 0
	}
	*I(p.Add(a, v(u(l0))+56)) = o
	if n != 2 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[18]))), 0, 4))) = l7
	}
	if d < 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 17709728, 4))) = l8
	}
	return l0
}
func Fn28552(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, a, d, g, h, k, l, n, o, e, c i
	var q j
	_ = k
	f = m.G0
	a = f - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l0
	if l0 != 0 {
		goto c
	}
	c = 0
a:
	m.G0 = a + 32
	return c
c:
	base.MemoryFill(m, l0+4, i(0), i(2051))
	*I(p.Add(b, v(u(a))+24)) = 10834728
	*I(p.Add(b, v(u(a))+20)) = 15964
	*I(p.Add(b, v(u(a))+12)) = a + 28
	d = Fn28545(m, a+12)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	e = *I(p.Add(b, v(u(a))+28))
	if e == 0 {
		c = d
		goto a
	}
	Fn9018(m, e, 2056)
	b = m.M
	c = d
	goto a
b:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	if h != 0 {
		m.ExcPending = 1
		goto b
	}
	m.G0 = a
	k = Fn9042(m, i(q))
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	Fn9043(m)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	c = 1
	goto a
e:
	return 0
}
func Fn28555(m *base.Module, l0 int32) int32 {
	c := m.M
	var g, a, f, h, e, k, l, n, o, q, r, s, t, d i
	var w j
	_ = n
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4))) = l0
	f = 1
	if l0 == 0 {
		d = f
		goto a
	}
	h = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 2054, 1))))
	if h == 0 {
		d = f
		goto a
	}
	base.MemoryFill(m, l0+4, i(0), i(2050))
	*I(p.Add(c, v(u(a))+24)) = 10834864
	*I(p.Add(c, v(u(a))+20)) = 15965
	*I(p.Add(c, v(u(a))+12)) = a + 28
	e = Fn28545(m, a+12)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if e == 0 {
		d = e
		goto a
	}
	s = *I(p.Add(c, v(u(a))+28))
	t = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(s)), 2054, 1))) = b(t)
	d = e
a:
	m.G0 = a + 32
	return d
b:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	if l != 0 {
		m.ExcPending = 1
		goto b
	}
	m.G0 = a
	n = Fn9042(m, i(w))
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	Fn9043(m)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	d = 1
	goto a
d:
	return 0
}
func Fn28593(m *base.Module) {
	a := m.M
	var b, c, d, e, f, g, h, l, n, o i
	var q j
	_ = b
	base.MemoryFill(m, i(18365968), i(0), i(176))
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 14841764, 4)))
	*I(p.Add(a, base.MemoryEA(m, 0, 18365952, 4))) = c
	q = *J(p.Add(a, k[19]))
	*J(p.Add(a, base.MemoryEA(m, 0, 18365956, 8))) = q
	d = *I(p.Add(a, k[20]))
	*I(p.Add(a, base.MemoryEA(m, 0, 18365964, 4))) = d
	e = *I(p.Add(a, k[21]))
	*I(p.Add(a, base.MemoryEA(m, 0, 18365968, 4))) = e
	f = *I(p.Add(a, k[22]))
	*I(p.Add(a, base.MemoryEA(m, 0, 18365976, 4))) = f
	g = *I(p.Add(a, k[23]))
	*I(p.Add(a, base.MemoryEA(m, 0, 18366000, 4))) = g
	h = *I(p.Add(a, k[24]))
	*I(p.Add(a, base.MemoryEA(m, 0, 18366024, 4))) = h
	l = *I(p.Add(a, k[25]))
	*I(p.Add(a, base.MemoryEA(m, 0, 18366048, 4))) = l
	n = *I(p.Add(a, k[26]))
	*I(p.Add(a, base.MemoryEA(m, 0, 18366072, 4))) = n
	o = *I(p.Add(a, k[27]))
	*I(p.Add(a, base.MemoryEA(m, 0, 18366096, 4))) = o
	return
}
func Fn28843(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, e, n, f, g, o, q, r, c, h, s, t, w, d, k i
	var x, y, z i
	var A j
	_ = o
	l = m.G0
	b = l - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	if l2 == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = l0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = (n - e) >> 2
	if u(l1) < u(f) {
		goto c
	}
	g = f
d:
	o = Fn28869(m, l0+8, e+g<<2, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	d = *I(p.Add(a, v(u(b))+12))
	k = 0
	*I(p.Add(a, v(u(b))+12)) = k
	if d == k {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	m.T0[y].(func(*base.Module, i))(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return base.B2i32(l2 == 0)
e:
	r = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	h = 0
	*I(p.Add(a, v(u(b))+12)) = h
	if c == h {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	m.T0[t].(func(*base.Module, i))(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
f:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
b:
	return 0
c:
	g = l1
	goto d
}
func Fn28886(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, c, n, o, q, e, f, d, r, s, t, w, g, h i
	var x, y, z j
	if l1 == l0 {
		goto b
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if k != 1 {
		goto a
	}
	l = i(*B(p.Add(a, v(u(l0))+4)))
	if l&1 != 0 {
		goto a
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	m.T0[o].(func(*base.Module, i))(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
a:
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
	*B(p.Add(a, v(u(l0))+24)) = b(e)
	if e != 1 {
		goto d
	}
	f = i(*B(p.Add(a, v(u(l1))+4)))
	*B(p.Add(a, v(u(l0))+4)) = b(f)
	d = *I(p.Add(a, u(l1)))
	if f != 1 {
		goto e
	}
	*I(p.Add(a, u(l0))) = d
	return l0
b:
	return l0
c:
	return 0
d:
	x = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = x
	g = 14
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8))) = y
	h = 8
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 8))) = z
	goto b
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	*I(p.Add(a, u(l0))) = t
	return l0
}
func Fn28892(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, g, h, j, k, l, f, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = 14
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if e != 1 {
		goto c
	}
	if c == 0 {
		b = d
		goto a
	}
c:
	if e == 0 {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	return j
a:
	return b
d:
	l = i(*B(p.Add(a, v(u(l0))+20)))
	switch l {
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
	case 6:
		goto l
	case 7, 8:
		goto m
	case 9:
		goto n
	default:
		b = d
		goto a
	}
e:
	return 0
b:
	b = 13
	goto a
o:
	if f == 246 {
		b = 1
		goto a
	}
	goto b
f:
	return 6
g:
	return 7
l:
	return 0
m:
	return 8
k:
	return 4
j:
	return 3
i:
	return 2
h:
	return 5
n:
	f = *I(p.Add(a, v(u(l0))+16))
	switch f + -7 {
	case 0:
	case 1, 2:
		goto b
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	default:
		goto o
	}
	return 12
q:
	return 10
p:
	return 9
r:
	return 11
}
func Fn29095(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, g, y, z, f, n, o, A, c, q, r, s, t, w, x i
	var k, l, C, D, E, d, F, G, K, L, N, O j
	e = 0
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8))) = k
	*I(p.Add(a, v(u(l0))+88)) = e
	*J(p.Add(a, v(u(l0))+80)) = k
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 138, 1))) = b(e)
	*H(p.Add(a, v(u(l0))+136)) = h(e)
	g = 544362
	*I(p.Add(a, v(u(l0))+132)) = g
	*I(p.Add(a, v(u(l0))+128)) = g
	*I(p.Add(a, v(u(l0))+124)) = g
	*I(p.Add(a, v(u(l0))+24)) = e
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17901500, 4)))
	*I(p.Add(a, v(u(l0))+92)) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+112)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+120)), 0, 4))) = e
	z = m.G0
	f = z - 32
	x = 16
	n = f + x
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = l
	o = f + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = l
	C = *J(p.Add(a, v(u(f))+8))
	*J(p.Add(a, u(l0))) = C
	D = *J(p.Add(a, u(n)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = D
	E = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+x)), 0, 8))) = E
	*I(p.Add(a, v(u(l0))+76)) = 0
	A = m.G0
	c = A - 48
	q = c + 8
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = d
	r = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = d
	s = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = d
	t = c + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = d
	w = c + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = d
	F = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = F
	G = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 8))) = G
	K = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 8))) = K
	L = *J(p.Add(a, u(s)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 8))) = L
	N = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+60)), 0, 8))) = N
	O = *J(p.Add(a, u(w)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+68)), 0, 8))) = O
	return l0
}
func Fn29190(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, r, h, s, t, w, j, k, b, x, l, c, n, d, e, y i
	var f, o, q, z i
	_, _ = t, z
	g = 18367372
	r = i(*B(p.Add(a, base.MemoryEA(m, 18367372, 0, 1))))
	if r&15 != 0 {
		goto a
	}
	h = 0
	s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if s == h {
		goto b
	}
a:
	t = Fn9547(m, g, 0)
	a = m.M
b:
	w = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18367404, 4)))
	if j == 18367408 {
		q = w
		goto c
	}
	k = 0
	b = j
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	l = *I(p.Add(a, v(u(b))+4))
	if l == 0 {
		goto e
	}
	c = l
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if n != 0 {
		c = n
		goto f
	}
	f = c
g:
	o = k + base.B2i32(x == l0)
	if f != 18367408 {
		k = o
		b = f
		goto d
	}
	q = o
c:
	z = Fn9550(m, 18367372)
	a = m.M
	return q
e:
	d = b
h:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if d != y {
		d = e
		goto h
	}
	f = e
	goto g
}
func Fn29678(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var r, b, c, e, d, h, j, s, t, u, f, a, k, l, n, o i
	var v, w, x, g, q i
	r = m.G0
	b = r - 160
	m.G0 = b
	if l0 == l1 {
	} else {
		c = l0
		e = l0 + -160
		for {
			d = c + 160
			if d == l1 {
				break
			}
			h = c + 196
			j = c + 36
			s = Fn29683(m, h, j)
			if s == 0 {
				t = Fn29684(m, h, j)
				if t != 0 {
					u = Fn29685(m, d, c)
					f = u
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
			} else {
				base.MemoryCopy(m, b, d, i(160))
				a = e
				for {
					k = 160
					base.MemoryCopy(m, a+320, a+k, k)
					l = 36
					n = b + l
					o = a + l
					v = Fn29683(m, n, o)
					if v == 0 {
						w = Fn29684(m, n, o)
						if w != 0 {
							x = Fn29685(m, b, a)
							g = x
						} else {
							g = 0
						}
					} else {
						g = 1
					}
					if g != 0 {
						a = a + -160
						continue
					}
					break
					break
				}
				q = 160
				base.MemoryCopy(m, a+q, b, q)
			}
			c = d
			e = e + 160
			continue
			break
		}
	}
	m.G0 = b + 160
	return
}
func Fn29718(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var r, b, c, e, d, h, j, s, t, u, f, a, k, l, n, o i
	var v, w, x, g, q i
	r = m.G0
	b = r - 160
	m.G0 = b
	if l0 == l1 {
	} else {
		c = l0
		e = l0 + -160
		for {
			d = c + 160
			if d == l1 {
				break
			}
			h = c + 260
			j = c + 100
			s = Fn29683(m, h, j)
			if s == 0 {
				t = Fn29684(m, h, j)
				if t != 0 {
					u = Fn29723(m, d, c)
					f = u
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
			} else {
				base.MemoryCopy(m, b, d, i(160))
				a = e
				for {
					k = 160
					base.MemoryCopy(m, a+320, a+k, k)
					l = 100
					n = b + l
					o = a + l
					v = Fn29683(m, n, o)
					if v == 0 {
						w = Fn29684(m, n, o)
						if w != 0 {
							x = Fn29723(m, b, a)
							g = x
						} else {
							g = 0
						}
					} else {
						g = 1
					}
					if g != 0 {
						a = a + -160
						continue
					}
					break
					break
				}
				q = 160
				base.MemoryCopy(m, a+q, b, q)
			}
			c = d
			e = e + 160
			continue
			break
		}
	}
	m.G0 = b + 160
	return
}
func Fn30121(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var r, b, c, e, d, h, j, s, t, u, f, a, k, l, n, o i
	var v, w, x, g, q i
	r = m.G0
	b = r - 160
	m.G0 = b
	if l0 == l1 {
	} else {
		c = l0
		e = l0 + -160
		for {
			d = c + 160
			if d == l1 {
				break
			}
			h = c + 196
			j = c + 36
			s = Fn29683(m, h, j)
			if s == 0 {
				t = Fn29684(m, h, j)
				if t != 0 {
					u = Fn30126(m, d, c)
					f = u
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
			} else {
				base.MemoryCopy(m, b, d, i(160))
				a = e
				for {
					k = 160
					base.MemoryCopy(m, a+320, a+k, k)
					l = 36
					n = b + l
					o = a + l
					v = Fn29683(m, n, o)
					if v == 0 {
						w = Fn29684(m, n, o)
						if w != 0 {
							x = Fn30126(m, b, a)
							g = x
						} else {
							g = 0
						}
					} else {
						g = 1
					}
					if g != 0 {
						a = a + -160
						continue
					}
					break
					break
				}
				q = 160
				base.MemoryCopy(m, a+q, b, q)
			}
			c = d
			e = e + 160
			continue
			break
		}
	}
	m.G0 = b + 160
	return
}
func Fn30156(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var r, b, c, e, d, h, j, s, t, u, f, a, k, l, n, o i
	var v, w, x, g, q i
	r = m.G0
	b = r - 160
	m.G0 = b
	if l0 == l1 {
	} else {
		c = l0
		e = l0 + -160
		for {
			d = c + 160
			if d == l1 {
				break
			}
			h = c + 260
			j = c + 100
			s = Fn29683(m, h, j)
			if s == 0 {
				t = Fn29684(m, h, j)
				if t != 0 {
					u = Fn30161(m, d, c)
					f = u
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
			} else {
				base.MemoryCopy(m, b, d, i(160))
				a = e
				for {
					k = 160
					base.MemoryCopy(m, a+320, a+k, k)
					l = 100
					n = b + l
					o = a + l
					v = Fn29683(m, n, o)
					if v == 0 {
						w = Fn29684(m, n, o)
						if w != 0 {
							x = Fn30161(m, b, a)
							g = x
						} else {
							g = 0
						}
					} else {
						g = 1
					}
					if g != 0 {
						a = a + -160
						continue
					}
					break
					break
				}
				q = 160
				base.MemoryCopy(m, a+q, b, q)
			}
			c = d
			e = e + 160
			continue
			break
		}
	}
	m.G0 = b + 160
	return
}
func Fn30310(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var r, b, c, e, d, h, j, s, t, u, f, a, k, l, n, o i
	var v, w, x, g, q i
	r = m.G0
	b = r - 144
	m.G0 = b
	if l0 == l1 {
	} else {
		c = l0
		e = l0 + -144
		for {
			d = c + 144
			if d == l1 {
				break
			}
			h = c + 180
			j = c + 36
			s = Fn29683(m, h, j)
			if s == 0 {
				t = Fn29684(m, h, j)
				if t != 0 {
					u = Fn30315(m, d, c)
					f = u
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
			} else {
				base.MemoryCopy(m, b, d, i(144))
				a = e
				for {
					k = 144
					base.MemoryCopy(m, a+288, a+k, k)
					l = 36
					n = b + l
					o = a + l
					v = Fn29683(m, n, o)
					if v == 0 {
						w = Fn29684(m, n, o)
						if w != 0 {
							x = Fn30315(m, b, a)
							g = x
						} else {
							g = 0
						}
					} else {
						g = 1
					}
					if g != 0 {
						a = a + -144
						continue
					}
					break
					break
				}
				q = 144
				base.MemoryCopy(m, a+q, b, q)
			}
			c = d
			e = e + 144
			continue
			break
		}
	}
	m.G0 = b + 144
	return
}
func Fn30343(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var r, b, c, e, d, h, j, s, t, u, f, a, k, l, n, o i
	var v, w, x, g, q i
	r = m.G0
	b = r - 144
	m.G0 = b
	if l0 == l1 {
	} else {
		c = l0
		e = l0 + -144
		for {
			d = c + 144
			if d == l1 {
				break
			}
			h = c + 236
			j = c + 92
			s = Fn29683(m, h, j)
			if s == 0 {
				t = Fn29684(m, h, j)
				if t != 0 {
					u = Fn30348(m, d, c)
					f = u
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
			} else {
				base.MemoryCopy(m, b, d, i(144))
				a = e
				for {
					k = 144
					base.MemoryCopy(m, a+288, a+k, k)
					l = 92
					n = b + l
					o = a + l
					v = Fn29683(m, n, o)
					if v == 0 {
						w = Fn29684(m, n, o)
						if w != 0 {
							x = Fn30348(m, b, a)
							g = x
						} else {
							g = 0
						}
					} else {
						g = 1
					}
					if g != 0 {
						a = a + -144
						continue
					}
					break
					break
				}
				q = 144
				base.MemoryCopy(m, a+q, b, q)
			}
			c = d
			e = e + 144
			continue
			break
		}
	}
	m.G0 = b + 144
	return
}
func Fn30756(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var r, b, c, e, d, h, j, s, t, u, f, a, k, l, n, o i
	var v, w, x, g, q i
	r = m.G0
	b = r - 160
	m.G0 = b
	if l0 == l1 {
	} else {
		c = l0
		e = l0 + -160
		for {
			d = c + 160
			if d == l1 {
				break
			}
			h = c + 196
			j = c + 36
			s = Fn29683(m, h, j)
			if s == 0 {
				t = Fn29684(m, h, j)
				if t != 0 {
					u = Fn30761(m, d, c)
					f = u
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
			} else {
				base.MemoryCopy(m, b, d, i(160))
				a = e
				for {
					k = 160
					base.MemoryCopy(m, a+320, a+k, k)
					l = 36
					n = b + l
					o = a + l
					v = Fn29683(m, n, o)
					if v == 0 {
						w = Fn29684(m, n, o)
						if w != 0 {
							x = Fn30761(m, b, a)
							g = x
						} else {
							g = 0
						}
					} else {
						g = 1
					}
					if g != 0 {
						a = a + -160
						continue
					}
					break
					break
				}
				q = 160
				base.MemoryCopy(m, a+q, b, q)
			}
			c = d
			e = e + 160
			continue
			break
		}
	}
	m.G0 = b + 160
	return
}
func Fn30989(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, c, e, d, f, g, h, k i
	var n, o, q, r, s, t j
	l = m.G0
	b = l - 176
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = b + 168
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = d + 16
	n = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 8))) = o
	g = d + 24
	base.MemoryCopy(m, b+8, g, i(144))
	h = c + 16
	q = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, u(f))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(d))+8)) = r
	k = c + 24
	base.MemoryCopy(m, g, k, i(144))
	s = *J(p.Add(a, u(e)))
	*J(p.Add(a, u(h))) = s
	t = *J(p.Add(a, v(u(b))+160))
	*J(p.Add(a, v(u(c))+8)) = t
	base.MemoryCopy(m, k, b+8, i(144))
	m.G0 = b + 176
	return
}
func Fn30998(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, c, e, d, f, g, h, k i
	var n, o, q, r, s, t j
	l = m.G0
	b = l - 176
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = b + 168
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = d + 16
	n = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 8))) = o
	g = d + 24
	base.MemoryCopy(m, b+8, g, i(144))
	h = c + 16
	q = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, u(f))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(d))+8)) = r
	k = c + 24
	base.MemoryCopy(m, g, k, i(144))
	s = *J(p.Add(a, u(e)))
	*J(p.Add(a, u(h))) = s
	t = *J(p.Add(a, v(u(b))+160))
	*J(p.Add(a, v(u(c))+8)) = t
	base.MemoryCopy(m, k, b+8, i(144))
	m.G0 = b + 176
	return
}
func Fn31297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var j, k, g, c, l, h, d, a, e, n, o, q, r, s, t, w i
	var x, f i
	j = 0
	k = 44
	g = j
	c = j
c:
	if c == 2 {
		goto d
	}
	l = 104
	h = l0 + 40 + c*l
	d = l1 + k
	a = g
	e = 148
e:
	if e != -60 {
		goto f
	}
	g = a
	c = c + 1
	goto c
d:
	return base.B2i32(g == 2)
f:
	n = *I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4)))
	o = *I(p.Add(b, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	if n != o {
		f = a
		goto a
	}
	q = *I(p.Add(b, v(u(h))+8))
	r = *I(p.Add(b, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	if q != r {
		f = a
		goto a
	}
	s = Fn31320(m, h+4, d, l2, l3)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		f = a
		goto a
	}
	w = Fn31320(m, l0+k+(1-c)*l, l1+e, l2, l3)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	f = a + w
a:
	d = d + 104
	a = f
	e = e + -104
	goto e
b:
	return 0
}
func Fn31379(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, e, g, h, b, k i
	var f, l, n d
	var o, q, r j
	if l0 == l1 {
	} else {
		c = l0
		e = l0 + -8
		for {
			g = c + 32
			if g == l1 {
				break
			}
			f = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
			l = *D(p.Add(a, v(u(c))+24))
			if base.F64_gt(f, l) == 0 {
			} else {
				o = *J(p.Add(a, v(u(c))+48))
				h = *I(p.Add(a, v(u(c))+32))
				b = e
				for {
					k = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = k
					q = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = q
					r = *J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = r
					n = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
					if base.F64_gt(f, n) != 0 {
						b = b + -32
						continue
					}
					break
					break
				}
				*D(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = f
				*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = o
				*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = h
			}
			c = g
			e = e + 32
			continue
			break
		}
	}
	return
}
func Fn31976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var j, k, g, c, l, h, d, a, e, n, o, q, r, s, t, w i
	var x, f i
	j = 0
	k = 44
	g = j
	c = j
c:
	if c == 2 {
		goto d
	}
	l = 104
	h = l0 + 40 + c*l
	d = l1 + k
	a = g
	e = 148
e:
	if e != -60 {
		goto f
	}
	g = a
	c = c + 1
	goto c
d:
	return base.B2i32(g == 2)
f:
	n = *I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4)))
	o = *I(p.Add(b, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	if n != o {
		f = a
		goto a
	}
	q = *I(p.Add(b, v(u(h))+8))
	r = *I(p.Add(b, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	if q != r {
		f = a
		goto a
	}
	s = Fn31981(m, h+4, d, l2, l3)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		f = a
		goto a
	}
	w = Fn31981(m, l0+k+(1-c)*l, l1+e, l2, l3)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	f = a + w
a:
	d = d + 104
	a = f
	e = e + -104
	goto e
b:
	return 0
}
func Fn32234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var J, e, K, f, L, h, j, k, N, l, n, O, o, b, q, r i
	var s, g, t, P, w, x, Q, y, c, z, A, C, E, F, G, H i
	var R, S i
	var T, U, V, W, X, Y, Z, aa d
	_ = R
	J = m.G0
	e = J - 16
	m.G0 = e
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = K
a:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if f == L {
		goto b
	}
	h = f + 8
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = j
	k = f + 12
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if N != 0 {
		goto c
	}
	l = 24
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = j + l
	n = e + 8
	O = m.G0
	o = 48
	b = O - o
	m.G0 = b
	q = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	T = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = T
	U = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = U
	*I(p.Add(a, u(b))) = q
	s = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	V = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	*D(p.Add(a, v(u(b))+8)) = V
	W = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8)))
	*D(p.Add(a, v(u(b))+16)) = W
	g = Fn32189(m, b+24, b, l0)
	a = m.M
	m.G0 = b + o
	t = *I(p.Add(a, u(h)))
	*I(p.Add(a, v(u(e))+8)) = t
	P = i(*B(p.Add(a, u(k))))
	if P != 0 {
		goto e
	}
	w = 24
f:
	*I(p.Add(a, v(u(e))+12)) = t + w
	x = e + 8
	Q = m.G0
	y = 48
	c = Q - y
	m.G0 = c
	z = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	X = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = X
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = Y
	*I(p.Add(a, u(c))) = z
	C = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	*D(p.Add(a, v(u(c))+8)) = Z
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 8)))
	*D(p.Add(a, v(u(c))+16)) = aa
	E = Fn32189(m, c+24, c, l1)
	a = m.M
	m.G0 = c + y
	if g == 0 {
		goto g
	}
	if E != 0 {
		goto h
	}
g:
	if E != 0 {
		goto i
	}
	F = l5
j:
	if g != 0 {
		goto k
	}
	G = F
l:
	if g != 0 {
		goto m
	}
	H = G
n:
	R = Fn32232(m, H, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto o
	}
h:
	f = f + 16
	goto a
b:
	m.G0 = e + 16
	return
c:
	l = 0
	goto d
e:
	w = 0
	goto f
i:
	F = l3
	goto j
k:
	G = l3
	goto l
m:
	H = l4
	goto n
o:
	return
}
func Fn32469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var j, k, g, c, l, h, d, a, e, n, o, q, r, s, t, w i
	var x, f i
	j = 0
	k = 44
	g = j
	c = j
c:
	if c == 2 {
		goto d
	}
	l = 104
	h = l0 + 40 + c*l
	d = l1 + k
	a = g
	e = 148
e:
	if e != -60 {
		goto f
	}
	g = a
	c = c + 1
	goto c
d:
	return base.B2i32(g == 2)
f:
	n = *I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4)))
	o = *I(p.Add(b, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	if n != o {
		f = a
		goto a
	}
	q = *I(p.Add(b, v(u(h))+8))
	r = *I(p.Add(b, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	if q != r {
		f = a
		goto a
	}
	s = Fn32474(m, h+4, d, l2, l3)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		f = a
		goto a
	}
	w = Fn32474(m, l0+k+(1-c)*l, l1+e, l2, l3)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	f = a + w
a:
	d = d + 104
	a = f
	e = e + -104
	goto e
b:
	return 0
}
func Fn32617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var j, k, g, c, l, h, d, a, e, n, o, q, r, s, t, w i
	var x, f i
	j = 0
	k = 44
	g = j
	c = j
c:
	if c == 2 {
		goto d
	}
	l = 104
	h = l0 + 40 + c*l
	d = l1 + k
	a = g
	e = 148
e:
	if e != -60 {
		goto f
	}
	g = a
	c = c + 1
	goto c
d:
	return base.B2i32(g == 2)
f:
	n = *I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4)))
	o = *I(p.Add(b, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	if n != o {
		f = a
		goto a
	}
	q = *I(p.Add(b, v(u(h))+8))
	r = *I(p.Add(b, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	if q != r {
		f = a
		goto a
	}
	s = Fn32622(m, h+4, d, l2, l3)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		f = a
		goto a
	}
	w = Fn32622(m, l0+k+(1-c)*l, l1+e, l2, l3)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	f = a + w
a:
	d = d + 104
	a = f
	e = e + -104
	goto e
b:
	return 0
}
func Fn32793(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var r, b, c, e, d, h, j, s, t, u, f, a, k, l, n, o i
	var v, w, x, g, q i
	r = m.G0
	b = r - 160
	m.G0 = b
	if l0 == l1 {
	} else {
		c = l0
		e = l0 + -160
		for {
			d = c + 160
			if d == l1 {
				break
			}
			h = c + 196
			j = c + 36
			s = Fn29683(m, h, j)
			if s == 0 {
				t = Fn29684(m, h, j)
				if t != 0 {
					u = Fn32798(m, d, c)
					f = u
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
			} else {
				base.MemoryCopy(m, b, d, i(160))
				a = e
				for {
					k = 160
					base.MemoryCopy(m, a+320, a+k, k)
					l = 36
					n = b + l
					o = a + l
					v = Fn29683(m, n, o)
					if v == 0 {
						w = Fn29684(m, n, o)
						if w != 0 {
							x = Fn32798(m, b, a)
							g = x
						} else {
							g = 0
						}
					} else {
						g = 1
					}
					if g != 0 {
						a = a + -160
						continue
					}
					break
					break
				}
				q = 160
				base.MemoryCopy(m, a+q, b, q)
			}
			c = d
			e = e + 160
			continue
			break
		}
	}
	m.G0 = b + 160
	return
}
func Fn32868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, h, k, r, l, c, g, n, s, e, o, t i
	var f, w, x j
	var y, z, A, B, C, E, F, G, H, K, L, N d
	q = m.G0
	b = q - 64
	m.G0 = b
	f = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = f
	*J(p.Add(a, v(u(b))+48)) = f
	h = 10841392
	*I(p.Add(a, v(u(b))+40)) = h
	*J(p.Add(a, v(u(b))+32)) = f
	*J(p.Add(a, v(u(b))+24)) = f
	*I(p.Add(a, v(u(b))+16)) = h
	k = b + 40
	r = m.G0
	l = 16
	c = r - l
	m.G0 = c
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = y
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, u(c))) = z
	Fn29842(m, c+8, c)
	a = m.M
	A = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = A
	B = *D(p.Add(a, u(c)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8))) = B
	m.G0 = c + l
	g = 16
	n = b + g
	s = m.G0
	e = s - g
	m.G0 = e
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = C
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, u(e))) = E
	Fn29842(m, e+8, e)
	a = m.M
	F = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = F
	G = *D(p.Add(a, u(e)))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8))) = G
	m.G0 = e + g
	o = 8
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 8))) = w
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, u(b))) = x
	H = *D(p.Add(a, v(u(b))+48))
	K = *D(p.Add(a, v(u(b))+56))
	L = *D(p.Add(a, v(u(b))+24))
	N = *D(p.Add(a, v(u(b))+32))
	Fn32870(m, H, K, L, N, l3, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn33021(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, c, e, d, f, g, h, k i
	var n, o, q, r, s, t j
	l = m.G0
	b = l - 176
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = b + 168
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = d + 16
	n = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 8))) = o
	g = d + 24
	base.MemoryCopy(m, b+8, g, i(144))
	h = c + 16
	q = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, u(f))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(d))+8)) = r
	k = c + 24
	base.MemoryCopy(m, g, k, i(144))
	s = *J(p.Add(a, u(e)))
	*J(p.Add(a, u(h))) = s
	t = *J(p.Add(a, v(u(b))+160))
	*J(p.Add(a, v(u(c))+8)) = t
	base.MemoryCopy(m, k, b+8, i(144))
	m.G0 = b + 176
	return
}
func Fn33030(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, c, e, d, f, g, h, k i
	var n, o, q, r, s, t j
	l = m.G0
	b = l - 176
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = b + 168
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = d + 16
	n = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 8))) = o
	g = d + 24
	base.MemoryCopy(m, b+8, g, i(144))
	h = c + 16
	q = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, u(f))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(d))+8)) = r
	k = c + 24
	base.MemoryCopy(m, g, k, i(144))
	s = *J(p.Add(a, u(e)))
	*J(p.Add(a, u(h))) = s
	t = *J(p.Add(a, v(u(b))+160))
	*J(p.Add(a, v(u(c))+8)) = t
	base.MemoryCopy(m, k, b+8, i(144))
	m.G0 = b + 176
	return
}
func Fn33317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var j, k, g, c, l, h, d, a, e, n, o, q, r, s, t, w i
	var x, f i
	j = 0
	k = 44
	g = j
	c = j
c:
	if c == 2 {
		goto d
	}
	l = 104
	h = l0 + 40 + c*l
	d = l1 + k
	a = g
	e = 148
e:
	if e != -60 {
		goto f
	}
	g = a
	c = c + 1
	goto c
d:
	return base.B2i32(g == 2)
f:
	n = *I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4)))
	o = *I(p.Add(b, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	if n != o {
		f = a
		goto a
	}
	q = *I(p.Add(b, v(u(h))+8))
	r = *I(p.Add(b, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	if q != r {
		f = a
		goto a
	}
	s = Fn33335(m, h+4, d, l2, l3)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		f = a
		goto a
	}
	w = Fn33335(m, l0+k+(1-c)*l, l1+e, l2, l3)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	f = a + w
a:
	d = d + 104
	a = f
	e = e + -104
	goto e
b:
	return 0
}
func Fn33364(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, e, g, h, b, k i
	var f, l, n d
	var o, q, r j
	if l0 == l1 {
	} else {
		c = l0
		e = l0 + -8
		for {
			g = c + 32
			if g == l1 {
				break
			}
			f = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
			l = *D(p.Add(a, v(u(c))+24))
			if base.F64_gt(f, l) == 0 {
			} else {
				o = *J(p.Add(a, v(u(c))+48))
				h = *I(p.Add(a, v(u(c))+32))
				b = e
				for {
					k = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = k
					q = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = q
					r = *J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = r
					n = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
					if base.F64_gt(f, n) != 0 {
						b = b + -32
						continue
					}
					break
					break
				}
				*D(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = f
				*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = o
				*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = h
			}
			c = g
			e = e + 32
			continue
			break
		}
	}
	return
}
func Fn33926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var j, k, g, c, l, h, d, a, e, n, o, q, r, s, t, w i
	var x, f i
	j = 0
	k = 44
	g = j
	c = j
c:
	if c == 2 {
		goto d
	}
	l = 104
	h = l0 + 40 + c*l
	d = l1 + k
	a = g
	e = 148
e:
	if e != -60 {
		goto f
	}
	g = a
	c = c + 1
	goto c
d:
	return base.B2i32(g == 2)
f:
	n = *I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4)))
	o = *I(p.Add(b, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	if n != o {
		f = a
		goto a
	}
	q = *I(p.Add(b, v(u(h))+8))
	r = *I(p.Add(b, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	if q != r {
		f = a
		goto a
	}
	s = Fn33931(m, h+4, d, l2, l3)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		f = a
		goto a
	}
	w = Fn33931(m, l0+k+(1-c)*l, l1+e, l2, l3)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	f = a + w
a:
	d = d + 104
	a = f
	e = e + -104
	goto e
b:
	return 0
}
func Fn34101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var q, b, r, c, s, e, f, t, g, d, w, h, x, j, k, y i
	var l, n, o, z, A i
	_ = z
	q = m.G0
	b = q - 16
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = r
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if c == s {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	f = c + 4
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if t != 0 {
		goto d
	}
	g = 24
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e + g
	d = Fn34136(m, l6, l0, b+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = *I(p.Add(a, u(c)))
	*I(p.Add(a, v(u(b))+8)) = h
	x = i(*B(p.Add(a, u(f))))
	if x != 0 {
		goto f
	}
	j = 24
g:
	*I(p.Add(a, v(u(b))+12)) = h + j
	k = Fn34136(m, l6, l1, b+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
	if k == 0 {
		goto i
	}
h:
	if k != 0 {
		goto j
	}
	l = l3
k:
	if d != 0 {
		goto l
	}
	n = l3
m:
	if d != 0 {
		goto n
	}
	o = l4
o:
	z = Fn34099(m, o, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
i:
	c = c + 8
	goto b
c:
	m.G0 = b + 16
	return
d:
	g = 0
	goto e
a:
	return
f:
	j = 0
	goto g
j:
	l = l5
	goto k
l:
	n = l
	goto m
n:
	o = n
	goto o
}
func Fn34260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, h, k, r, l, c, g, n, s, e, o, t i
	var f, w, x j
	var y, z, A, B, C, E, F, G, H, K, L, N d
	q = m.G0
	b = q - 64
	m.G0 = b
	f = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = f
	*J(p.Add(a, v(u(b))+48)) = f
	h = 10841392
	*I(p.Add(a, v(u(b))+40)) = h
	*J(p.Add(a, v(u(b))+32)) = f
	*J(p.Add(a, v(u(b))+24)) = f
	*I(p.Add(a, v(u(b))+16)) = h
	k = b + 40
	r = m.G0
	l = 16
	c = r - l
	m.G0 = c
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = y
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, u(c))) = z
	Fn29842(m, c+8, c)
	a = m.M
	A = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = A
	B = *D(p.Add(a, u(c)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8))) = B
	m.G0 = c + l
	g = 16
	n = b + g
	s = m.G0
	e = s - g
	m.G0 = e
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = C
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, u(e))) = E
	Fn29842(m, e+8, e)
	a = m.M
	F = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = F
	G = *D(p.Add(a, u(e)))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8))) = G
	m.G0 = e + g
	o = 8
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 8))) = w
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, u(b))) = x
	H = *D(p.Add(a, v(u(b))+48))
	K = *D(p.Add(a, v(u(b))+56))
	L = *D(p.Add(a, v(u(b))+24))
	N = *D(p.Add(a, v(u(b))+32))
	Fn29878(m, H, K, L, N, l3, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn34453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var j, k, g, c, l, h, d, a, e, n, o, q, r, s, t, w i
	var x, f i
	j = 0
	k = 44
	g = j
	c = j
c:
	if c == 2 {
		goto d
	}
	l = 104
	h = l0 + 40 + c*l
	d = l1 + k
	a = g
	e = 148
e:
	if e != -60 {
		goto f
	}
	g = a
	c = c + 1
	goto c
d:
	return base.B2i32(g == 2)
f:
	n = *I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4)))
	o = *I(p.Add(b, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	if n != o {
		f = a
		goto a
	}
	q = *I(p.Add(b, v(u(h))+8))
	r = *I(p.Add(b, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	if q != r {
		f = a
		goto a
	}
	s = Fn34458(m, h+4, d, l2, l3)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		f = a
		goto a
	}
	w = Fn34458(m, l0+k+(1-c)*l, l1+e, l2, l3)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	f = a + w
a:
	d = d + 104
	a = f
	e = e + -104
	goto e
b:
	return 0
}
func Fn34601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var j, k, g, c, l, h, d, a, e, n, o, q, r, s, t, w i
	var x, f i
	j = 0
	k = 44
	g = j
	c = j
c:
	if c == 2 {
		goto d
	}
	l = 104
	h = l0 + 40 + c*l
	d = l1 + k
	a = g
	e = 148
e:
	if e != -60 {
		goto f
	}
	g = a
	c = c + 1
	goto c
d:
	return base.B2i32(g == 2)
f:
	n = *I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4)))
	o = *I(p.Add(b, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	if n != o {
		f = a
		goto a
	}
	q = *I(p.Add(b, v(u(h))+8))
	r = *I(p.Add(b, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	if q != r {
		f = a
		goto a
	}
	s = Fn34606(m, h+4, d, l2, l3)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		f = a
		goto a
	}
	w = Fn34606(m, l0+k+(1-c)*l, l1+e, l2, l3)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	f = a + w
a:
	d = d + 104
	a = f
	e = e + -104
	goto e
b:
	return 0
}
func Fn35079(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, k, l, n, o, q, r, b, s, d, e, t, w i
	var x, y, z, A, B, C i
	var D, E, F j
	_, _ = y, B
	f = m.G0
	c = f - 32
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	k = base.I32_div_s(g-h, i(24))
	l = Fn30746(m, l0, k+1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, u(l0)))
	r = base.I32_div_s(o-q, i(24))
	b = Fn31633(m, c+12, l, r, l0+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10842776
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = D
	e = 16
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 8))) = E
	*I(p.Add(a, u(d))) = 10841320
	t = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = t + 24
	Fn31635(m, l0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+4))
	B = Fn31636(m, b)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		m.G0 = c + 32
		return A
	}
a:
	return 0
b:
	x = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = Fn31636(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
}
func Fn35080(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, k, l, n, o, q, r, b, s, d, e, t, w i
	var x, y, z, A, B, C i
	var D, E, F j
	_, _ = y, B
	f = m.G0
	c = f - 32
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	k = base.I32_div_s(g-h, i(24))
	l = Fn30746(m, l0, k+1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, u(l0)))
	r = base.I32_div_s(o-q, i(24))
	b = Fn31633(m, c+12, l, r, l0+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10842776
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = D
	e = 16
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 8))) = E
	*I(p.Add(a, u(d))) = 10841320
	t = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = t + 24
	Fn31635(m, l0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+4))
	B = Fn31636(m, b)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		m.G0 = c + 32
		return A
	}
a:
	return 0
b:
	x = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = Fn31636(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
}
func Fn35081(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, k, l, n, o, q, r, b, s, d, e, t, w i
	var x, y, z, A, B, C i
	var D, E, F j
	_, _ = y, B
	f = m.G0
	c = f - 32
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	k = base.I32_div_s(g-h, i(24))
	l = Fn32783(m, l0, k+1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, u(l0)))
	r = base.I32_div_s(o-q, i(24))
	b = Fn33568(m, c+12, l, r, l0+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10842776
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = D
	e = 16
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 8))) = E
	*I(p.Add(a, u(d))) = 10841392
	t = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = t + 24
	Fn33570(m, l0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+4))
	B = Fn33571(m, b)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		m.G0 = c + 32
		return A
	}
a:
	return 0
b:
	x = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = Fn33571(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
}
func Fn35082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, k, l, n, o, q, r, b, s, d, e, t, w i
	var x, y, z, A, B, C i
	var D, E, F j
	_, _ = y, B
	f = m.G0
	c = f - 32
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	k = base.I32_div_s(g-h, i(24))
	l = Fn32783(m, l0, k+1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, u(l0)))
	r = base.I32_div_s(o-q, i(24))
	b = Fn33568(m, c+12, l, r, l0+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10842776
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = D
	e = 16
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 8))) = E
	*I(p.Add(a, u(d))) = 10841392
	t = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = t + 24
	Fn33570(m, l0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+4))
	B = Fn33571(m, b)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		m.G0 = c + 32
		return A
	}
a:
	return 0
b:
	x = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = Fn33571(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
}
func Fn35663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var J, e, K, f, L, h, j, k, N, l, n, O, o, b, q, r i
	var s, g, t, P, w, x, Q, y, c, z, A, C, E, F, G, H i
	var R, S i
	var T, U, V, W, X, Y, Z, aa d
	_ = R
	J = m.G0
	e = J - 16
	m.G0 = e
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = K
a:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if f == L {
		goto b
	}
	h = f + 8
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = j
	k = f + 12
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if N != 0 {
		goto c
	}
	l = 24
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = j + l
	n = e + 8
	O = m.G0
	o = 48
	b = O - o
	m.G0 = b
	q = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	T = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = T
	U = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = U
	*I(p.Add(a, u(b))) = q
	s = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	V = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	*D(p.Add(a, v(u(b))+8)) = V
	W = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8)))
	*D(p.Add(a, v(u(b))+16)) = W
	g = Fn32189(m, b+24, b, l0)
	a = m.M
	m.G0 = b + o
	t = *I(p.Add(a, u(h)))
	*I(p.Add(a, v(u(e))+8)) = t
	P = i(*B(p.Add(a, u(k))))
	if P != 0 {
		goto e
	}
	w = 24
f:
	*I(p.Add(a, v(u(e))+12)) = t + w
	x = e + 8
	Q = m.G0
	y = 48
	c = Q - y
	m.G0 = c
	z = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	X = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = X
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = Y
	*I(p.Add(a, u(c))) = z
	C = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	*D(p.Add(a, v(u(c))+8)) = Z
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 8)))
	*D(p.Add(a, v(u(c))+16)) = aa
	E = Fn32189(m, c+24, c, l1)
	a = m.M
	m.G0 = c + y
	if g == 0 {
		goto g
	}
	if E != 0 {
		goto h
	}
g:
	if E != 0 {
		goto i
	}
	F = l5
j:
	if g != 0 {
		goto k
	}
	G = F
l:
	if g != 0 {
		goto m
	}
	H = G
n:
	R = Fn32232(m, H, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto o
	}
h:
	f = f + 16
	goto a
b:
	m.G0 = e + 16
	return
c:
	l = 0
	goto d
e:
	w = 0
	goto f
i:
	F = l3
	goto j
k:
	G = l3
	goto l
m:
	H = l4
	goto n
o:
	return
}
func Fn35850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var q, b, r, c, s, e, f, t, g, d, w, h, x, j, k, y i
	var l, n, o, z, A i
	_ = z
	q = m.G0
	b = q - 16
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = r
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if c == s {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	f = c + 4
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if t != 0 {
		goto d
	}
	g = 24
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e + g
	d = Fn35856(m, l6, l0, b+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = *I(p.Add(a, u(c)))
	*I(p.Add(a, v(u(b))+8)) = h
	x = i(*B(p.Add(a, u(f))))
	if x != 0 {
		goto f
	}
	j = 24
g:
	*I(p.Add(a, v(u(b))+12)) = h + j
	k = Fn35856(m, l6, l1, b+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
	if k == 0 {
		goto i
	}
h:
	if k != 0 {
		goto j
	}
	l = l3
k:
	if d != 0 {
		goto l
	}
	n = l3
m:
	if d != 0 {
		goto n
	}
	o = l4
o:
	z = Fn34099(m, o, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
i:
	c = c + 8
	goto b
c:
	m.G0 = b + 16
	return
d:
	g = 0
	goto e
a:
	return
f:
	j = 0
	goto g
j:
	l = l5
	goto k
l:
	n = l
	goto m
n:
	o = n
	goto o
}
func Fn36067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, n, e, o, b, f, q, r, s, t, w, x, y, g i
	var z, c, h, A, B, C, D, E, F, G, d i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 7 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	o = *I(p.Add(a, v(u(l1))+4))
	b = o
d:
	f = base.B2i32(b == e)
	if b == e {
		d = f
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = Fn36067(m, l0, q, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		b = b + 4
		goto d
	}
	d = f
b:
	return d
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 7 {
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	z = *I(p.Add(a, v(u(l2))+4))
	c = z
f:
	h = base.B2i32(c == g)
	if c == g {
		d = h
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	B = Fn36067(m, l0, l1, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		c = c + 4
		goto f
	}
	d = h
	goto b
a:
	return 0
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	F = m.T0[E].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = F
	goto b
}
func Fn36070(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, n, e, o, b, f, q, r, s, t, w, x, y, g i
	var z, c, h, A, B, C, D, E, F, G, d i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 7 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	o = *I(p.Add(a, v(u(l1))+4))
	b = o
d:
	f = base.B2i32(b == e)
	if b == e {
		d = f
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = Fn36070(m, l0, q, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		b = b + 4
		goto d
	}
	d = f
b:
	return d
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 7 {
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	z = *I(p.Add(a, v(u(l2))+4))
	c = z
f:
	h = base.B2i32(c == g)
	if c == g {
		d = h
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	B = Fn36070(m, l0, l1, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		c = c + 4
		goto f
	}
	d = h
	goto b
a:
	return 0
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	F = m.T0[E].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = F
	goto b
}
func Fn36859(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, D, d, E, o, f, F, j, G, q, g, H, r, J, e, K i
	var k, L, s, t, w, N, l, O, x, n, y, z, h, A, c, P i
	var B, Q, C, R, S, T, U, V, W i
	_, _, _ = F, K, P
	b = l0 + 4
	D = m.G0
	d = D - 16
	m.G0 = d
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	o = l0 + 12
	f = *I(p.Add(a, v(u(b))+4))
	F = base.B2i32(f < 0)
	if f < 0 {
		j = E
	} else {
		j = o
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if f < 0 {
		q = G
	} else {
		q = f
	}
	Fn36990(m, d+8, j, j+q<<2, l0)
	a = m.M
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if g == H {
	} else {
		r = g + 4
		J = *I(p.Add(a, v(u(b))+8))
		e = *I(p.Add(a, v(u(b))+4))
		K = base.B2i32(e < 0)
		if e < 0 {
			k = J
		} else {
			k = o
		}
		L = *I(p.Add(a, v(u(b))+12))
		if e < 0 {
			s = L
		} else {
			s = e
		}
		t = s << 2
		if r == k+t {
			l = e
		} else {
			w = t - (g - k) + -4
			if w == 0 {
			} else {
				base.MemoryCopy(m, g, r, w)
			}
			N = *I(p.Add(a, v(u(b))+4))
			l = N
		}
		if l < 0 {
			O = *I(p.Add(a, v(u(b))+12))
			*I(p.Add(a, v(u(b))+12)) = O + -1
		} else {
			*I(p.Add(a, v(u(b))+4)) = l + -1
		}
	}
	m.G0 = d + 16
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	n = l0 + 12
	y = *I(p.Add(a, v(u(l0))+8))
	if y < 0 {
		z = x
	} else {
		z = n
	}
	h = z
	A = x
	c = y
	for {
		P = base.B2i32(c < 0)
		if c < 0 {
			B = A
		} else {
			B = n
		}
		Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		if c < 0 {
			C = Q
		} else {
			C = c
		}
		if h != B+C<<2 {
			R = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			Fn9058(m, R)
			a = m.M
			S = *I(p.Add(a, v(u(l0))+12))
			T = *I(p.Add(a, v(u(l0))+8))
			h = h + 4
			A = S
			c = T
			continue
		}
		break
		break
	}
	if c < 0 {
		*I(p.Add(a, v(u(l0))+16)) = 0
	} else {
		*I(p.Add(a, v(u(l0))+8)) = 0
	}
	U = *I(p.Add(a, u(l0)))
	Fn9058(m, U)
	a = m.M
	*I(p.Add(a, u(l0))) = 0
	V = *I(p.Add(a, v(u(l0))+8))
	if -1 < V {
	} else {
		W = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
		Fn9058(m, W)
		a = m.M
	}
	return l0
}
func Fn37048(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, k, l, n, c, e, d, o, f, q, r, s, t, w, x i
	var g, y, z i
	var A j
	_, _ = w, y
	h = m.G0
	b = h - 32
	m.G0 = b
	Fn36750(m, l1, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	n = *I(p.Add(a, u(l1)))
	c = (l - n) >> 5
c:
	if u(c) < 3 {
		goto d
	}
	e = *I(p.Add(a, v(u(l1))+4))
	d = Fn23507(m, b, e+-32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = Fn36749(m, e+-96, d, e+-64)
	a = m.M
	if f < 0 {
		g = c
		goto e
	}
	Fn37061(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	Fn37061(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	Fn36750(m, l1, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	g = c + -1
e:
	y = Fn23508(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if -1 < f {
		c = g
		goto c
	}
d:
	m.G0 = b + 32
	return
a:
	return
b:
	t = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = Fn23508(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn37049(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, k, l, n, c, e, d, o, f, q, r, s, t, w, x i
	var g, y, z i
	var A j
	_, _ = w, y
	h = m.G0
	b = h - 32
	m.G0 = b
	Fn36750(m, l1, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	n = *I(p.Add(a, u(l1)))
	c = (l - n) >> 5
c:
	if u(c) < 3 {
		goto d
	}
	e = *I(p.Add(a, v(u(l1))+4))
	d = Fn23507(m, b, e+-32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = Fn36749(m, e+-96, d, e+-64)
	a = m.M
	if 0 < f {
		g = c
		goto e
	}
	Fn37061(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	Fn37061(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	Fn36750(m, l1, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	g = c + -1
e:
	y = Fn23508(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f < 1 {
		c = g
		goto c
	}
d:
	m.G0 = b + 32
	return
a:
	return
b:
	t = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = Fn23508(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn37234(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var r, b, c, e, d, h, j, s, t, u, f, a, k, l, n, o i
	var v, w, x, g, q i
	r = m.G0
	b = r - 144
	m.G0 = b
	if l0 == l1 {
	} else {
		c = l0
		e = l0 + -144
		for {
			d = c + 144
			if d == l1 {
				break
			}
			h = c + 180
			j = c + 36
			s = Fn29683(m, h, j)
			if s == 0 {
				t = Fn29684(m, h, j)
				if t != 0 {
					u = Fn37239(m, d, c)
					f = u
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
			} else {
				base.MemoryCopy(m, b, d, i(144))
				a = e
				for {
					k = 144
					base.MemoryCopy(m, a+288, a+k, k)
					l = 36
					n = b + l
					o = a + l
					v = Fn29683(m, n, o)
					if v == 0 {
						w = Fn29684(m, n, o)
						if w != 0 {
							x = Fn37239(m, b, a)
							g = x
						} else {
							g = 0
						}
					} else {
						g = 1
					}
					if g != 0 {
						a = a + -144
						continue
					}
					break
					break
				}
				q = 144
				base.MemoryCopy(m, a+q, b, q)
			}
			c = d
			e = e + 144
			continue
			break
		}
	}
	m.G0 = b + 144
	return
}
func Fn37256(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var r, b, c, e, d, h, j, s, t, u, f, a, k, l, n, o i
	var v, w, x, g, q i
	r = m.G0
	b = r - 144
	m.G0 = b
	if l0 == l1 {
	} else {
		c = l0
		e = l0 + -144
		for {
			d = c + 144
			if d == l1 {
				break
			}
			h = c + 236
			j = c + 92
			s = Fn29683(m, h, j)
			if s == 0 {
				t = Fn29684(m, h, j)
				if t != 0 {
					u = Fn37261(m, d, c)
					f = u
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
			} else {
				base.MemoryCopy(m, b, d, i(144))
				a = e
				for {
					k = 144
					base.MemoryCopy(m, a+288, a+k, k)
					l = 92
					n = b + l
					o = a + l
					v = Fn29683(m, n, o)
					if v == 0 {
						w = Fn29684(m, n, o)
						if w != 0 {
							x = Fn37261(m, b, a)
							g = x
						} else {
							g = 0
						}
					} else {
						g = 1
					}
					if g != 0 {
						a = a + -144
						continue
					}
					break
					break
				}
				q = 144
				base.MemoryCopy(m, a+q, b, q)
			}
			c = d
			e = e + 144
			continue
			break
		}
	}
	m.G0 = b + 144
	return
}
func Fn37747(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, n, c, e, o, q, r, s, h, j i
	var f, g d
	k = m.G0
	b = k - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10889204
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = f
	g = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(b))+48)) = g
	*D(p.Add(a, v(u(b))+40)) = f
	*D(p.Add(a, v(u(b))+32)) = g
	*D(p.Add(a, v(u(b))+24)) = f
	*D(p.Add(a, v(u(b))+16)) = g
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	n = *I(p.Add(a, v(u(l1))+4))
	c = n
	e = 0
c:
	if c == l {
		h = e
		goto d
	}
	if e&1 != 0 {
		goto e
	}
	o = Fn37754(m, c, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		j = 1
		goto b
	}
e:
	r = Fn39238(m, b+8, c, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		j = e
		goto b
	}
	h = 0
d:
	m.G0 = b + 64
	return h & 1
b:
	c = c + 24
	e = j
	goto c
a:
	return 0
}
func Fn37810(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, n, c, e, o, q, r, s, h, j i
	var f, g d
	k = m.G0
	b = k - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10889204
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = f
	g = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(b))+48)) = g
	*D(p.Add(a, v(u(b))+40)) = f
	*D(p.Add(a, v(u(b))+32)) = g
	*D(p.Add(a, v(u(b))+24)) = f
	*D(p.Add(a, v(u(b))+16)) = g
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	n = *I(p.Add(a, v(u(l1))+4))
	c = n
	e = 0
c:
	if c == l {
		h = e
		goto d
	}
	if e&1 != 0 {
		goto e
	}
	o = Fn37743(m, c, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		j = 1
		goto b
	}
e:
	r = Fn39238(m, b+8, c, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		j = e
		goto b
	}
	h = 0
d:
	m.G0 = b + 64
	return h & 1
b:
	c = c + 24
	e = j
	goto c
a:
	return 0
}
func Fn37826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, n, c, e, o, q, r, s, h, j i
	var f, g d
	k = m.G0
	b = k - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10889204
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = f
	g = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(b))+48)) = g
	*D(p.Add(a, v(u(b))+40)) = f
	*D(p.Add(a, v(u(b))+32)) = g
	*D(p.Add(a, v(u(b))+24)) = f
	*D(p.Add(a, v(u(b))+16)) = g
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	n = *I(p.Add(a, v(u(l1))+4))
	c = n
	e = 0
c:
	if c == l {
		h = e
		goto d
	}
	if e&1 != 0 {
		goto e
	}
	o = Fn37742(m, c, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		j = 1
		goto b
	}
e:
	r = Fn39238(m, b+8, c, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		j = e
		goto b
	}
	h = 0
d:
	m.G0 = b + 64
	return h & 1
b:
	c = c + 24
	e = j
	goto c
a:
	return 0
}
func Fn37833(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, n, c, e, o, q, r, s, h, j i
	var f, g d
	k = m.G0
	b = k - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10889204
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = f
	g = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(b))+48)) = g
	*D(p.Add(a, v(u(b))+40)) = f
	*D(p.Add(a, v(u(b))+32)) = g
	*D(p.Add(a, v(u(b))+24)) = f
	*D(p.Add(a, v(u(b))+16)) = g
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	n = *I(p.Add(a, v(u(l1))+4))
	c = n
	e = 0
c:
	if c == l {
		h = e
		goto d
	}
	if e&1 != 0 {
		goto e
	}
	o = Fn37740(m, c, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		j = 1
		goto b
	}
e:
	r = Fn39238(m, b+8, c, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		j = e
		goto b
	}
	h = 0
d:
	m.G0 = b + 64
	return h & 1
b:
	c = c + 24
	e = j
	goto c
a:
	return 0
}
func Fn38266(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ae, c, d, af, ag, q, ah, r, ai, s, t, w, e, h, j, aj i
	var ak, x, al, y, z, am, an, ao, ap, aq, A, C, ar, as, at, D i
	var E, au, av, F, aw, ax, ay, az, G, H, J, f, k, l, aA, aB i
	var K, aC, L, N, aD, aE, aF, aG, aH, O, P, aI, aJ, aK, Q, R i
	var aL, aM, S, aN, aO, aP, aQ, T, U, V, g, n, o, aR, aS, W i
	var aT, X, Y, aU, aV, aW, aX, aY, Z, aa, aZ, a0, a1, ab, ac, a2 i
	var a3, ad, a4, a5 i
	if l1 == l2 {
		goto e
	}
	Fn38280(m, l0, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = l1
j:
	d = c + 144
	if d == l2 {
		goto k
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 4)))
	if af != ag {
		goto l
	}
	q = c + 100
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = c + 244
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if ah == ai {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	t = 6
	if s&t == t {
		goto c
	}
	w = 0
	e = c
	h = w
	j = w
m:
	if e == d {
		goto n
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 4)))
	switch aj + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
c:
	ax = *I(p.Add(a, u(q)))
	ay = *I(p.Add(a, u(r)))
	Fn38282(m, l0, d, ax+1, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
f:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if aQ == 0 {
		c = d
		goto j
	}
e:
	return
a:
	return
k:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	U = 6
	if T&U == U {
		goto b
	}
	V = 0
	g = c
	n = V
	o = V
q:
	if g == c+144 {
		goto r
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(g+32)), 0, 4)))
	switch aR + -1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
b:
	Fn38283(m, l0, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto e
l:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	H = 6
	if G&H == H {
		goto d
	}
	J = 0
	f = c
	k = J
	l = J
u:
	if f == d {
		goto v
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(f+32)), 0, 4)))
	switch aA + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
d:
	Fn38283(m, l0, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn38280(m, l0, d)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto f
n:
	if h&1 == 0 {
		C = s
		goto y
	}
	am = *I(p.Add(a, v(u(l0))+12))
	Fn38299(m, am)
	a = m.M
	an = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = an | 1
	ao = *I(p.Add(a, v(u(l0))+12))
	Fn38103(m, ao)
	a = m.M
	ap = *I(p.Add(a, v(u(l0))+12))
	Fn38230(m, ap)
	a = m.M
	aq = *I(p.Add(a, v(u(l0))+20))
	A = aq | 4
	*I(p.Add(a, v(u(l0))+20)) = A
	C = A
y:
	if j&1 == 0 {
		E = C
		goto z
	}
	ar = *I(p.Add(a, v(u(l0))+12))
	Fn37919(m, ar)
	a = m.M
	as = *I(p.Add(a, v(u(l0))+12))
	Fn37992(m, as)
	a = m.M
	at = *I(p.Add(a, v(u(l0))+20))
	D = at | 2
	*I(p.Add(a, v(u(l0))+20)) = D
	E = D
z:
	if E == 7 {
		F = 1
		goto A
	}
	au = *I(p.Add(a, v(u(l0))+12))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 9, 1))))
	F = av
A:
	aw = F & 1
	*B(p.Add(a, v(u(l0))+8)) = b(aw)
	goto c
g:
	e = e + 144
	h = y
	j = z
	goto m
o:
	x = 1
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 4)))
	if al != x {
		goto c
	}
	y = h
	z = x
	goto g
p:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 4)))
	if ak == 2 {
		y = 1
		z = j
		goto g
	}
	goto c
v:
	if k&1 == 0 {
		P = G
		goto B
	}
	aD = *I(p.Add(a, v(u(l0))+12))
	Fn38299(m, aD)
	a = m.M
	aE = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = aE | 1
	aF = *I(p.Add(a, v(u(l0))+12))
	Fn38103(m, aF)
	a = m.M
	aG = *I(p.Add(a, v(u(l0))+12))
	Fn38230(m, aG)
	a = m.M
	aH = *I(p.Add(a, v(u(l0))+20))
	O = aH | 4
	*I(p.Add(a, v(u(l0))+20)) = O
	P = O
B:
	if l&1 == 0 {
		R = P
		goto C
	}
	aI = *I(p.Add(a, v(u(l0))+12))
	Fn37919(m, aI)
	a = m.M
	aJ = *I(p.Add(a, v(u(l0))+12))
	Fn37992(m, aJ)
	a = m.M
	aK = *I(p.Add(a, v(u(l0))+20))
	Q = aK | 2
	*I(p.Add(a, v(u(l0))+20)) = Q
	R = Q
C:
	if R == 7 {
		S = 1
		goto D
	}
	aL = *I(p.Add(a, v(u(l0))+12))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 9, 1))))
	S = aM
D:
	aN = S & 1
	*B(p.Add(a, v(u(l0))+8)) = b(aN)
	goto d
h:
	f = f + 144
	k = L
	l = N
	goto u
w:
	K = 1
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(f+88)), 0, 4)))
	if aC != K {
		goto d
	}
	L = k
	N = K
	goto h
x:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(f+88)), 0, 4)))
	if aB == 2 {
		L = 1
		N = l
		goto h
	}
	goto d
r:
	if n&1 == 0 {
		aa = T
		goto E
	}
	aU = *I(p.Add(a, v(u(l0))+12))
	Fn38299(m, aU)
	a = m.M
	aV = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = aV | 1
	aW = *I(p.Add(a, v(u(l0))+12))
	Fn38103(m, aW)
	a = m.M
	aX = *I(p.Add(a, v(u(l0))+12))
	Fn38230(m, aX)
	a = m.M
	aY = *I(p.Add(a, v(u(l0))+20))
	Z = aY | 4
	*I(p.Add(a, v(u(l0))+20)) = Z
	aa = Z
E:
	if o&1 == 0 {
		ac = aa
		goto F
	}
	aZ = *I(p.Add(a, v(u(l0))+12))
	Fn37919(m, aZ)
	a = m.M
	a0 = *I(p.Add(a, v(u(l0))+12))
	Fn37992(m, a0)
	a = m.M
	a1 = *I(p.Add(a, v(u(l0))+20))
	ab = a1 | 2
	*I(p.Add(a, v(u(l0))+20)) = ab
	ac = ab
F:
	if ac == 7 {
		ad = 1
		goto G
	}
	a2 = *I(p.Add(a, v(u(l0))+12))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a2)), 9, 1))))
	ad = a3
G:
	a4 = ad & 1
	*B(p.Add(a, v(u(l0))+8)) = b(a4)
	goto b
i:
	g = g + 144
	n = X
	o = Y
	goto q
s:
	W = 1
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(g+88)), 0, 4)))
	if aT != W {
		goto b
	}
	X = n
	Y = W
	goto i
t:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(g+88)), 0, 4)))
	if aS == 2 {
		X = 1
		Y = o
		goto i
	}
	goto b
	goto b
}
func Fn38580(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ae, c, d, af, ag, q, ah, r, ai, s, t, w, e, h, j, aj i
	var ak, x, al, y, z, am, an, ao, ap, aq, A, C, ar, as, at, D i
	var E, au, av, F, aw, ax, ay, az, G, H, J, f, k, l, aA, aB i
	var K, aC, L, N, aD, aE, aF, aG, aH, O, P, aI, aJ, aK, Q, R i
	var aL, aM, S, aN, aO, aP, aQ, T, U, V, g, n, o, aR, aS, W i
	var aT, X, Y, aU, aV, aW, aX, aY, Z, aa, aZ, a0, a1, ab, ac, a2 i
	var a3, ad, a4, a5 i
	if l1 == l2 {
		goto e
	}
	Fn38594(m, l0, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = l1
j:
	d = c + 144
	if d == l2 {
		goto k
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 4)))
	if af != ag {
		goto l
	}
	q = c + 100
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = c + 244
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if ah == ai {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	t = 6
	if s&t == t {
		goto c
	}
	w = 0
	e = c
	h = w
	j = w
m:
	if e == d {
		goto n
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 4)))
	switch aj + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
c:
	ax = *I(p.Add(a, u(q)))
	ay = *I(p.Add(a, u(r)))
	Fn38596(m, l0, d, ax+1, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
f:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if aQ == 0 {
		c = d
		goto j
	}
e:
	return
a:
	return
k:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	U = 6
	if T&U == U {
		goto b
	}
	V = 0
	g = c
	n = V
	o = V
q:
	if g == c+144 {
		goto r
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(g+32)), 0, 4)))
	switch aR + -1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
b:
	Fn38597(m, l0, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto e
l:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	H = 6
	if G&H == H {
		goto d
	}
	J = 0
	f = c
	k = J
	l = J
u:
	if f == d {
		goto v
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(f+32)), 0, 4)))
	switch aA + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
d:
	Fn38597(m, l0, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn38594(m, l0, d)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto f
n:
	if h&1 == 0 {
		C = s
		goto y
	}
	am = *I(p.Add(a, v(u(l0))+12))
	Fn38299(m, am)
	a = m.M
	an = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = an | 1
	ao = *I(p.Add(a, v(u(l0))+12))
	Fn38103(m, ao)
	a = m.M
	ap = *I(p.Add(a, v(u(l0))+12))
	Fn38230(m, ap)
	a = m.M
	aq = *I(p.Add(a, v(u(l0))+20))
	A = aq | 4
	*I(p.Add(a, v(u(l0))+20)) = A
	C = A
y:
	if j&1 == 0 {
		E = C
		goto z
	}
	ar = *I(p.Add(a, v(u(l0))+12))
	Fn37919(m, ar)
	a = m.M
	as = *I(p.Add(a, v(u(l0))+12))
	Fn37992(m, as)
	a = m.M
	at = *I(p.Add(a, v(u(l0))+20))
	D = at | 2
	*I(p.Add(a, v(u(l0))+20)) = D
	E = D
z:
	if E == 7 {
		F = 1
		goto A
	}
	au = *I(p.Add(a, v(u(l0))+12))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 9, 1))))
	F = av
A:
	aw = F & 1
	*B(p.Add(a, v(u(l0))+8)) = b(aw)
	goto c
g:
	e = e + 144
	h = y
	j = z
	goto m
o:
	x = 1
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 4)))
	if al != x {
		goto c
	}
	y = h
	z = x
	goto g
p:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 4)))
	if ak == 2 {
		y = 1
		z = j
		goto g
	}
	goto c
v:
	if k&1 == 0 {
		P = G
		goto B
	}
	aD = *I(p.Add(a, v(u(l0))+12))
	Fn38299(m, aD)
	a = m.M
	aE = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = aE | 1
	aF = *I(p.Add(a, v(u(l0))+12))
	Fn38103(m, aF)
	a = m.M
	aG = *I(p.Add(a, v(u(l0))+12))
	Fn38230(m, aG)
	a = m.M
	aH = *I(p.Add(a, v(u(l0))+20))
	O = aH | 4
	*I(p.Add(a, v(u(l0))+20)) = O
	P = O
B:
	if l&1 == 0 {
		R = P
		goto C
	}
	aI = *I(p.Add(a, v(u(l0))+12))
	Fn37919(m, aI)
	a = m.M
	aJ = *I(p.Add(a, v(u(l0))+12))
	Fn37992(m, aJ)
	a = m.M
	aK = *I(p.Add(a, v(u(l0))+20))
	Q = aK | 2
	*I(p.Add(a, v(u(l0))+20)) = Q
	R = Q
C:
	if R == 7 {
		S = 1
		goto D
	}
	aL = *I(p.Add(a, v(u(l0))+12))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 9, 1))))
	S = aM
D:
	aN = S & 1
	*B(p.Add(a, v(u(l0))+8)) = b(aN)
	goto d
h:
	f = f + 144
	k = L
	l = N
	goto u
w:
	K = 1
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(f+88)), 0, 4)))
	if aC != K {
		goto d
	}
	L = k
	N = K
	goto h
x:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(f+88)), 0, 4)))
	if aB == 2 {
		L = 1
		N = l
		goto h
	}
	goto d
r:
	if n&1 == 0 {
		aa = T
		goto E
	}
	aU = *I(p.Add(a, v(u(l0))+12))
	Fn38299(m, aU)
	a = m.M
	aV = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = aV | 1
	aW = *I(p.Add(a, v(u(l0))+12))
	Fn38103(m, aW)
	a = m.M
	aX = *I(p.Add(a, v(u(l0))+12))
	Fn38230(m, aX)
	a = m.M
	aY = *I(p.Add(a, v(u(l0))+20))
	Z = aY | 4
	*I(p.Add(a, v(u(l0))+20)) = Z
	aa = Z
E:
	if o&1 == 0 {
		ac = aa
		goto F
	}
	aZ = *I(p.Add(a, v(u(l0))+12))
	Fn37919(m, aZ)
	a = m.M
	a0 = *I(p.Add(a, v(u(l0))+12))
	Fn37992(m, a0)
	a = m.M
	a1 = *I(p.Add(a, v(u(l0))+20))
	ab = a1 | 2
	*I(p.Add(a, v(u(l0))+20)) = ab
	ac = ab
F:
	if ac == 7 {
		ad = 1
		goto G
	}
	a2 = *I(p.Add(a, v(u(l0))+12))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a2)), 9, 1))))
	ad = a3
G:
	a4 = ad & 1
	*B(p.Add(a, v(u(l0))+8)) = b(a4)
	goto b
i:
	g = g + 144
	n = X
	o = Y
	goto q
s:
	W = 1
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(g+88)), 0, 4)))
	if aT != W {
		goto b
	}
	X = n
	Y = W
	goto i
t:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(g+88)), 0, 4)))
	if aS == 2 {
		X = 1
		Y = o
		goto i
	}
	goto b
	goto b
}
func Fn38820(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var r, b, c, e, d, h, j, s, t, u, f, a, k, l, n, o i
	var v, w, x, g, q i
	r = m.G0
	b = r - 160
	m.G0 = b
	if l0 == l1 {
	} else {
		c = l0
		e = l0 + -160
		for {
			d = c + 160
			if d == l1 {
				break
			}
			h = c + 196
			j = c + 36
			s = Fn29683(m, h, j)
			if s == 0 {
				t = Fn29684(m, h, j)
				if t != 0 {
					u = Fn38825(m, d, c)
					f = u
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
			} else {
				base.MemoryCopy(m, b, d, i(160))
				a = e
				for {
					k = 160
					base.MemoryCopy(m, a+320, a+k, k)
					l = 36
					n = b + l
					o = a + l
					v = Fn29683(m, n, o)
					if v == 0 {
						w = Fn29684(m, n, o)
						if w != 0 {
							x = Fn38825(m, b, a)
							g = x
						} else {
							g = 0
						}
					} else {
						g = 1
					}
					if g != 0 {
						a = a + -160
						continue
					}
					break
					break
				}
				q = 160
				base.MemoryCopy(m, a+q, b, q)
			}
			c = d
			e = e + 160
			continue
			break
		}
	}
	m.G0 = b + 160
	return
}
func Fn39070(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var r, b, c, e, d, h, j, s, t, u, f, a, k, l, n, o i
	var v, w, x, g, q i
	r = m.G0
	b = r - 160
	m.G0 = b
	if l0 == l1 {
	} else {
		c = l0
		e = l0 + -160
		for {
			d = c + 160
			if d == l1 {
				break
			}
			h = c + 196
			j = c + 36
			s = Fn29683(m, h, j)
			if s == 0 {
				t = Fn29684(m, h, j)
				if t != 0 {
					u = Fn39075(m, d, c)
					f = u
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
			} else {
				base.MemoryCopy(m, b, d, i(160))
				a = e
				for {
					k = 160
					base.MemoryCopy(m, a+320, a+k, k)
					l = 36
					n = b + l
					o = a + l
					v = Fn29683(m, n, o)
					if v == 0 {
						w = Fn29684(m, n, o)
						if w != 0 {
							x = Fn39075(m, b, a)
							g = x
						} else {
							g = 0
						}
					} else {
						g = 1
					}
					if g != 0 {
						a = a + -160
						continue
					}
					break
					break
				}
				q = 160
				base.MemoryCopy(m, a+q, b, q)
			}
			c = d
			e = e + 160
			continue
			break
		}
	}
	m.G0 = b + 160
	return
}
func Fn39703(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var r, b, c, e, d, h, j, s, t, u, f, a, k, l, n, o i
	var v, w, x, g, q i
	r = m.G0
	b = r - 160
	m.G0 = b
	if l0 == l1 {
	} else {
		c = l0
		e = l0 + -160
		for {
			d = c + 160
			if d == l1 {
				break
			}
			h = c + 196
			j = c + 36
			s = Fn29683(m, h, j)
			if s == 0 {
				t = Fn29684(m, h, j)
				if t != 0 {
					u = Fn39708(m, d, c)
					f = u
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
			} else {
				base.MemoryCopy(m, b, d, i(160))
				a = e
				for {
					k = 160
					base.MemoryCopy(m, a+320, a+k, k)
					l = 36
					n = b + l
					o = a + l
					v = Fn29683(m, n, o)
					if v == 0 {
						w = Fn29684(m, n, o)
						if w != 0 {
							x = Fn39708(m, b, a)
							g = x
						} else {
							g = 0
						}
					} else {
						g = 1
					}
					if g != 0 {
						a = a + -160
						continue
					}
					break
					break
				}
				q = 160
				base.MemoryCopy(m, a+q, b, q)
			}
			c = d
			e = e + 160
			continue
			break
		}
	}
	m.G0 = b + 160
	return
}
func Fn39709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var Z, c, y, z, A, j, k, d, a, B, C, D, aa, ab, ac, l i
	var ad, E, b, F, G, H, I, n, e, J, K, L, M, N, o, O i
	var ae, P, q, f, r, s, t, Q, R, v, g, S, T, U, V, W i
	var w, X, af, ag, x, h, Y i
	Z = m.G0
	c = Z - 160
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	Y = l2
e:
	m.G0 = c + 160
	return Y
d:
	y = l1 - l0
	z = base.I32_div_s(y, i(160))
	if y < 161 {
		goto b
	}
	A = i(u(z+-2) >> 1)
	j = A
	k = l0 + A*160
f:
	if j < 0 {
		goto b
	}
	Fn39711(m, l0, l3, z, k)
	j = j + -1
	k = k + -160
	goto f
g:
	d = base.I32_div_s(l1-l0, i(160))
	a = l1
h:
	if a == l2 {
		goto i
	}
	B = 36
	C = a + B
	D = l0 + B
	aa = Fn29683(m, C, D)
	if aa == 0 {
		goto j
	}
	l = 1
c:
	if l == 0 {
		goto k
	}
	base.MemoryCopy(m, c, a, i(160))
	base.MemoryCopy(m, a, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	ad = m.G0
	E = 160
	b = ad - E
	m.G0 = b
	F = base.I32_div_s(l0-l0, E)
	if d < 2 {
		goto a
	}
	G = i(u(d+-2) >> 1)
	if G < F {
		goto a
	}
	H = 1
	I = F << (uint(H) % 32)
	n = I | H
	e = l0 + n*160
	J = I + 2
	if d <= J {
		o = e
		O = n
		goto l
	}
	K = e + 160
	L = Fn39698(m, l3, e, K)
	if L != 0 {
		goto m
	}
	M = e
n:
	if L != 0 {
		goto o
	}
	N = n
p:
	o = M
	O = N
l:
	ae = Fn39698(m, l3, o, l0)
	if ae != 0 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(160))
	q = l0
	r = o
	t = O
	P = q
	f = r
	s = t
q:
	base.MemoryCopy(m, P, f, i(160))
	if G < s {
		goto r
	}
	Q = 1
	R = s << (uint(Q) % 32)
	v = R | Q
	g = l0 + v*160
	S = R + 2
	if d <= S {
		w = g
		X = v
		goto s
	}
	T = g + 160
	U = Fn39698(m, l3, g, T)
	if U != 0 {
		goto t
	}
	V = g
u:
	if U != 0 {
		goto v
	}
	W = v
w:
	w = V
	X = W
s:
	af = Fn39698(m, l3, w, b)
	if af == 0 {
		q = f
		r = w
		t = X
		P = q
		f = r
		s = t
		goto q
	}
r:
	base.MemoryCopy(m, f, b, i(160))
a:
	m.G0 = b + 160
k:
	a = a + 160
	goto h
b:
	goto g
i:
	ag = base.I32_div_s(l1-l0, i(160))
	x = l1
	h = ag
x:
	if 1 < h {
		goto y
	}
	Y = a
	goto e
j:
	ab = Fn29684(m, C, D)
	if ab == 0 {
		l = 0
		goto c
	}
	ac = Fn39708(m, a, l0)
	l = ac
	goto c
m:
	M = K
	goto n
o:
	N = J
	goto p
t:
	V = T
	goto u
v:
	W = S
	goto w
y:
	Fn39713(m, l0, x, l3, h)
	x = x + -160
	h = h + -1
	goto x
}
func Fn39722(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var r, b, c, e, d, h, j, s, t, u, f, a, k, l, n, o i
	var v, w, x, g, q i
	r = m.G0
	b = r - 160
	m.G0 = b
	if l0 == l1 {
	} else {
		c = l0
		e = l0 + -160
		for {
			d = c + 160
			if d == l1 {
				break
			}
			h = c + 260
			j = c + 100
			s = Fn29683(m, h, j)
			if s == 0 {
				t = Fn29684(m, h, j)
				if t != 0 {
					u = Fn39727(m, d, c)
					f = u
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
			} else {
				base.MemoryCopy(m, b, d, i(160))
				a = e
				for {
					k = 160
					base.MemoryCopy(m, a+320, a+k, k)
					l = 100
					n = b + l
					o = a + l
					v = Fn29683(m, n, o)
					if v == 0 {
						w = Fn29684(m, n, o)
						if w != 0 {
							x = Fn39727(m, b, a)
							g = x
						} else {
							g = 0
						}
					} else {
						g = 1
					}
					if g != 0 {
						a = a + -160
						continue
					}
					break
					break
				}
				q = 160
				base.MemoryCopy(m, a+q, b, q)
			}
			c = d
			e = e + 160
			continue
			break
		}
	}
	m.G0 = b + 160
	return
}
func Fn39728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var Z, c, y, z, A, j, k, d, a, B, C, D, aa, ab, ac, l i
	var ad, E, b, F, G, H, I, n, e, J, K, L, M, N, o, O i
	var ae, P, q, f, r, s, t, Q, R, v, g, S, T, U, V, W i
	var w, X, af, ag, x, h, Y i
	Z = m.G0
	c = Z - 160
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	Y = l2
e:
	m.G0 = c + 160
	return Y
d:
	y = l1 - l0
	z = base.I32_div_s(y, i(160))
	if y < 161 {
		goto b
	}
	A = i(u(z+-2) >> 1)
	j = A
	k = l0 + A*160
f:
	if j < 0 {
		goto b
	}
	Fn39730(m, l0, l3, z, k)
	j = j + -1
	k = k + -160
	goto f
g:
	d = base.I32_div_s(l1-l0, i(160))
	a = l1
h:
	if a == l2 {
		goto i
	}
	B = 100
	C = a + B
	D = l0 + B
	aa = Fn29683(m, C, D)
	if aa == 0 {
		goto j
	}
	l = 1
c:
	if l == 0 {
		goto k
	}
	base.MemoryCopy(m, c, a, i(160))
	base.MemoryCopy(m, a, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	ad = m.G0
	E = 160
	b = ad - E
	m.G0 = b
	F = base.I32_div_s(l0-l0, E)
	if d < 2 {
		goto a
	}
	G = i(u(d+-2) >> 1)
	if G < F {
		goto a
	}
	H = 1
	I = F << (uint(H) % 32)
	n = I | H
	e = l0 + n*160
	J = I + 2
	if d <= J {
		o = e
		O = n
		goto l
	}
	K = e + 160
	L = Fn39717(m, l3, e, K)
	if L != 0 {
		goto m
	}
	M = e
n:
	if L != 0 {
		goto o
	}
	N = n
p:
	o = M
	O = N
l:
	ae = Fn39717(m, l3, o, l0)
	if ae != 0 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(160))
	q = l0
	r = o
	t = O
	P = q
	f = r
	s = t
q:
	base.MemoryCopy(m, P, f, i(160))
	if G < s {
		goto r
	}
	Q = 1
	R = s << (uint(Q) % 32)
	v = R | Q
	g = l0 + v*160
	S = R + 2
	if d <= S {
		w = g
		X = v
		goto s
	}
	T = g + 160
	U = Fn39717(m, l3, g, T)
	if U != 0 {
		goto t
	}
	V = g
u:
	if U != 0 {
		goto v
	}
	W = v
w:
	w = V
	X = W
s:
	af = Fn39717(m, l3, w, b)
	if af == 0 {
		q = f
		r = w
		t = X
		P = q
		f = r
		s = t
		goto q
	}
r:
	base.MemoryCopy(m, f, b, i(160))
a:
	m.G0 = b + 160
k:
	a = a + 160
	goto h
b:
	goto g
i:
	ag = base.I32_div_s(l1-l0, i(160))
	x = l1
	h = ag
x:
	if 1 < h {
		goto y
	}
	Y = a
	goto e
j:
	ab = Fn29684(m, C, D)
	if ab == 0 {
		l = 0
		goto c
	}
	ac = Fn39727(m, a, l0)
	l = ac
	goto c
m:
	M = K
	goto n
o:
	N = J
	goto p
t:
	V = T
	goto u
v:
	W = S
	goto w
y:
	Fn39732(m, l0, x, l3, h)
	x = x + -160
	h = h + -1
	goto x
}
func Fn40007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var E, F, G, f, g, h, j, b, k, l, n, H, J, o, q, r i
	var s, c, t, w, x, K, L, y, z, N, A, B, d, C, O, e i
	var D i
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch E {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
		D = 0
	}
i:
	return D
h:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	y = K + L*24
	z = Fn40009(m, l0+8, y)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if z != 0 {
		e = z
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if A == B {
		goto c
	}
	d = A + 24
j:
	if d == B {
		goto c
	}
	C = Fn40009(m, d, y)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if C == 0 {
		d = d + 24
		goto j
	}
	e = C
b:
	D = base.B2i32(-1 < e)
	goto i
g:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	o = H + J*28
	q = Fn40021(m, l0+8, o)
	a = m.M
	if q != 0 {
		w = q
		goto k
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if r == s {
		goto d
	}
	c = r + 24
l:
	if c == s {
		goto d
	}
	t = Fn40021(m, c, o)
	a = m.M
	if t == 0 {
		c = c + 24
		goto l
	}
	w = t
k:
	x = w
m:
	return base.B2i32(-1 < x)
f:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = F + G*28
	g = Fn40021(m, l0+8, f)
	a = m.M
	if g != 0 {
		l = g
		goto n
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if h == j {
		goto e
	}
	b = h + 24
o:
	if b == j {
		goto e
	}
	k = Fn40021(m, b, f)
	a = m.M
	if k == 0 {
		b = b + 24
		goto o
	}
	l = k
n:
	n = l
p:
	return base.B2i32(-1 < n)
e:
	n = 0
	goto p
d:
	x = 0
	goto m
a:
	return 0
c:
	e = 0
	goto b
}
func Fn41279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var J, e, K, f, L, h, j, k, N, l, n, O, o, b, q, r i
	var s, g, t, P, w, x, Q, y, c, z, A, C, E, F, G, H i
	var R i
	var S, T, U, V, W, X, Y, Z d
	J = m.G0
	e = J - 16
	m.G0 = e
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = K
a:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if f == L {
		goto b
	}
	h = f + 8
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = j
	k = f + 12
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if N != 0 {
		goto c
	}
	l = 24
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = j + l
	n = e + 8
	O = m.G0
	o = 48
	b = O - o
	m.G0 = b
	q = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	S = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = S
	T = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = T
	*I(p.Add(a, u(b))) = q
	s = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	U = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	*D(p.Add(a, v(u(b))+8)) = U
	V = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8)))
	*D(p.Add(a, v(u(b))+16)) = V
	g = Fn32189(m, b+24, b, l0)
	a = m.M
	m.G0 = b + o
	t = *I(p.Add(a, u(h)))
	*I(p.Add(a, v(u(e))+8)) = t
	P = i(*B(p.Add(a, u(k))))
	if P != 0 {
		goto e
	}
	w = 24
f:
	*I(p.Add(a, v(u(e))+12)) = t + w
	x = e + 8
	Q = m.G0
	y = 48
	c = Q - y
	m.G0 = c
	z = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	W = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = W
	X = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = X
	*I(p.Add(a, u(c))) = z
	C = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	*D(p.Add(a, v(u(c))+8)) = Y
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 8)))
	*D(p.Add(a, v(u(c))+16)) = Z
	E = Fn32189(m, c+24, c, l1)
	a = m.M
	m.G0 = c + y
	if g == 0 {
		goto g
	}
	if E != 0 {
		goto h
	}
g:
	if E != 0 {
		goto i
	}
	F = l5
j:
	if g != 0 {
		goto k
	}
	G = F
l:
	if g != 0 {
		goto m
	}
	H = G
n:
	Fn41274(m, H, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto o
	}
h:
	f = f + 16
	goto a
b:
	m.G0 = e + 16
	return
c:
	l = 0
	goto d
e:
	w = 0
	goto f
i:
	F = l3
	goto j
k:
	G = l3
	goto l
m:
	H = l4
	goto n
o:
	return
}
func Fn41309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var J, e, K, f, L, h, j, k, N, l, n, O, o, b, q, r i
	var s, g, t, P, w, x, Q, y, c, z, A, C, E, F, G, H i
	var R, S i
	var T, U, V, W, X, Y, Z, aa d
	_ = R
	J = m.G0
	e = J - 16
	m.G0 = e
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = K
a:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if f == L {
		goto b
	}
	h = f + 8
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = j
	k = f + 12
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if N != 0 {
		goto c
	}
	l = 24
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = j + l
	n = e + 8
	O = m.G0
	o = 48
	b = O - o
	m.G0 = b
	q = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	T = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = T
	U = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = U
	*I(p.Add(a, u(b))) = q
	s = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	V = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	*D(p.Add(a, v(u(b))+8)) = V
	W = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8)))
	*D(p.Add(a, v(u(b))+16)) = W
	g = Fn32189(m, b+24, b, l0)
	a = m.M
	m.G0 = b + o
	t = *I(p.Add(a, u(h)))
	*I(p.Add(a, v(u(e))+8)) = t
	P = i(*B(p.Add(a, u(k))))
	if P != 0 {
		goto e
	}
	w = 24
f:
	*I(p.Add(a, v(u(e))+12)) = t + w
	x = e + 8
	Q = m.G0
	y = 48
	c = Q - y
	m.G0 = c
	z = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	X = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = X
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = Y
	*I(p.Add(a, u(c))) = z
	C = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	*D(p.Add(a, v(u(c))+8)) = Z
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 8)))
	*D(p.Add(a, v(u(c))+16)) = aa
	E = Fn32189(m, c+24, c, l1)
	a = m.M
	m.G0 = c + y
	if g == 0 {
		goto g
	}
	if E != 0 {
		goto h
	}
g:
	if E != 0 {
		goto i
	}
	F = l5
j:
	if g != 0 {
		goto k
	}
	G = F
l:
	if g != 0 {
		goto m
	}
	H = G
n:
	R = Fn32232(m, H, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto o
	}
h:
	f = f + 16
	goto a
b:
	m.G0 = e + 16
	return
c:
	l = 0
	goto d
e:
	w = 0
	goto f
i:
	F = l3
	goto j
k:
	G = l3
	goto l
m:
	H = l4
	goto n
o:
	return
}
func Fn41389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ar, b, g, c, F, as, at, au, G, av, aw, ax, ay, az, aA, h i
	var k, H, K, L, aB, aC, N, O, P, aD, aE, aF, aG, l, aH, d i
	var n, Q, o, R, S, T, U, q, r, V, W, X, aI, aJ, Y, Z i
	var aa, aK, aL, aM, aN, s, aO, e, t, ab, w, ac, ad, ae, af, x i
	var y, ag, ah, ai, aP, aQ, aj, ak, al, aR, aS, aT, aU, z, aV, f i
	var A, am, B, an, ao, ap, aq i
	var C, D, E, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 j
	var a9, ba, bb, bc, bd j
	ar = m.G0
	b = ar - 48
	m.G0 = b
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = C
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(b))+8)) = E
	*J(p.Add(a, v(u(b))+16)) = C
	*J(p.Add(a, u(b))) = D
	*J(p.Add(a, v(u(b))+32)) = E
	*J(p.Add(a, v(u(b))+24)) = D
	g = b + 16
	c = b + 8
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	at = Fn41388(m, F, as)
	a = m.M
	au = *I(p.Add(a, v(u(b))+4))
	G = Fn41388(m, au, F)
	a = m.M
	if at != 0 {
		goto g
	}
	if G == 0 {
		goto a
	}
	Fn33021(m, c, b)
	a = m.M
	av = *I(p.Add(a, v(u(c))+4))
	aw = *I(p.Add(a, v(u(g))+4))
	ax = Fn41388(m, av, aw)
	a = m.M
	if ax == 0 {
		goto a
	}
	Fn33021(m, g, c)
	a = m.M
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	k = base.I32_wrap_i64(j(v(D) >> 32))
	H = 44
	K = h + H
	L = k + H
	aB = Fn29683(m, K, L)
	a = m.M
	if aB == 0 {
		goto h
	}
	l = 1
b:
	if l == 0 {
		goto f
	}
	aH = m.G0
	d = aH - 176
	m.G0 = d
	n = *I(p.Add(a, v(u(l3))+4))
	Q = d + 168
	o = *I(p.Add(a, v(u(l2))+4))
	R = o + 16
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = aW
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 8))) = aX
	S = o + 24
	base.MemoryCopy(m, d+8, S, i(144))
	T = n + 16
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	*J(p.Add(a, u(R))) = aY
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*J(p.Add(a, v(u(o))+8)) = aZ
	U = n + 24
	base.MemoryCopy(m, S, U, i(144))
	a0 = *J(p.Add(a, u(Q)))
	*J(p.Add(a, u(T))) = a0
	a1 = *J(p.Add(a, v(u(d))+160))
	*J(p.Add(a, v(u(n))+8)) = a1
	base.MemoryCopy(m, U, d+8, i(144))
	m.G0 = d + 176
	q = *I(p.Add(a, v(u(l2))+4))
	r = base.I32_wrap_i64(j(v(E) >> 32))
	V = 44
	W = q + V
	X = r + V
	aI = Fn29683(m, W, X)
	a = m.M
	if aI == 0 {
		goto i
	}
	s = 1
c:
	if s == 0 {
		goto f
	}
	aO = m.G0
	e = aO - 176
	m.G0 = e
	t = *I(p.Add(a, v(u(l2))+4))
	ab = e + 168
	w = *I(p.Add(a, v(u(l1))+4))
	ac = w + 16
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = a2
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 8))) = a3
	ad = w + 24
	base.MemoryCopy(m, e+8, ad, i(144))
	ae = t + 16
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	*J(p.Add(a, u(ac))) = a4
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*J(p.Add(a, v(u(w))+8)) = a5
	af = t + 24
	base.MemoryCopy(m, ad, af, i(144))
	a6 = *J(p.Add(a, u(ab)))
	*J(p.Add(a, u(ae))) = a6
	a7 = *J(p.Add(a, v(u(e))+160))
	*J(p.Add(a, v(u(t))+8)) = a7
	base.MemoryCopy(m, af, e+8, i(144))
	m.G0 = e + 176
	x = *I(p.Add(a, v(u(l1))+4))
	y = base.I32_wrap_i64(j(v(C) >> 32))
	ag = 44
	ah = x + ag
	ai = y + ag
	aP = Fn29683(m, ah, ai)
	a = m.M
	if aP == 0 {
		goto j
	}
	z = 1
d:
	if z != 0 {
		aV = m.G0
		f = aV - 176
		m.G0 = f
		A = *I(p.Add(a, v(u(l1))+4))
		am = f + 168
		B = *I(p.Add(a, v(u(l0))+4))
		an = B + 16
		a8 = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = a8
		a9 = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 8))) = a9
		ao = B + 24
		base.MemoryCopy(m, f+8, ao, i(144))
		ap = A + 16
		ba = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
		*J(p.Add(a, u(an))) = ba
		bb = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
		*J(p.Add(a, v(u(B))+8)) = bb
		aq = A + 24
		base.MemoryCopy(m, ao, aq, i(144))
		bc = *J(p.Add(a, u(am)))
		*J(p.Add(a, u(ap))) = bc
		bd = *J(p.Add(a, v(u(f))+160))
		*J(p.Add(a, v(u(A))+8)) = bd
		base.MemoryCopy(m, aq, f+8, i(144))
		m.G0 = f + 176
	}
f:
	m.G0 = b + 48
	return
a:
	goto e
g:
	if G != 0 {
		Fn33021(m, g, b)
		a = m.M
		goto e
	}
	Fn33021(m, g, c)
	a = m.M
	ay = *I(p.Add(a, v(u(b))+4))
	az = *I(p.Add(a, v(u(c))+4))
	aA = Fn41388(m, ay, az)
	a = m.M
	if aA == 0 {
		goto a
	}
	Fn33021(m, c, b)
	a = m.M
	goto a
h:
	aC = Fn29684(m, K, L)
	a = m.M
	if aC == 0 {
		l = 0
		goto b
	}
	N = 64
	O = h + N
	P = k + N
	aD = Fn29687(m, O, P)
	a = m.M
	if aD == 0 {
		goto k
	}
	aE = Fn29296(m, h, k)
	a = m.M
	if aE != 0 {
		aF = Fn33038(m, 18368308, h, k)
		a = m.M
		l = aF
		goto b
	}
k:
	aG = Fn29606(m, O, P)
	a = m.M
	l = aG
	goto b
i:
	aJ = Fn29684(m, W, X)
	a = m.M
	if aJ == 0 {
		s = 0
		goto c
	}
	Y = 64
	Z = q + Y
	aa = r + Y
	aK = Fn29687(m, Z, aa)
	a = m.M
	if aK == 0 {
		goto l
	}
	aL = Fn29296(m, q, r)
	a = m.M
	if aL != 0 {
		aM = Fn33038(m, 18368308, q, r)
		a = m.M
		s = aM
		goto c
	}
l:
	aN = Fn29606(m, Z, aa)
	a = m.M
	s = aN
	goto c
j:
	aQ = Fn29684(m, ah, ai)
	a = m.M
	if aQ == 0 {
		z = 0
		goto d
	}
	aj = 64
	ak = x + aj
	al = y + aj
	aR = Fn29687(m, ak, al)
	a = m.M
	if aR == 0 {
		goto m
	}
	aS = Fn29296(m, x, y)
	a = m.M
	if aS != 0 {
		aT = Fn33038(m, 18368308, x, y)
		a = m.M
		z = aT
		goto d
	}
m:
	aU = Fn29606(m, ak, al)
	a = m.M
	z = aU
	goto d
}
func Fn41422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var q, b, r, c, s, e, f, t, g, d, w, h, x, j, k, y i
	var l, n, o, z, A i
	_ = z
	q = m.G0
	b = q - 16
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = r
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if c == s {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	f = c + 4
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if t != 0 {
		goto d
	}
	g = 24
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e + g
	d = Fn41427(m, l6, l0, b+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = *I(p.Add(a, u(c)))
	*I(p.Add(a, v(u(b))+8)) = h
	x = i(*B(p.Add(a, u(f))))
	if x != 0 {
		goto f
	}
	j = 24
g:
	*I(p.Add(a, v(u(b))+12)) = h + j
	k = Fn41427(m, l6, l1, b+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
	if k == 0 {
		goto i
	}
h:
	if k != 0 {
		goto j
	}
	l = l3
k:
	if d != 0 {
		goto l
	}
	n = l3
m:
	if d != 0 {
		goto n
	}
	o = l4
o:
	z = Fn34099(m, o, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
i:
	c = c + 8
	goto b
c:
	m.G0 = b + 16
	return
d:
	g = 0
	goto e
a:
	return
f:
	j = 0
	goto g
j:
	l = l5
	goto k
l:
	n = l
	goto m
n:
	o = n
	goto o
}
func Fn41583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, c, b, e, f, g, h i
	var k, l, n, o, q, r, s, t, w, x, y d
	j = m.G0
	c = 80
	b = j - c
	m.G0 = b
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = k
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, v(u(b))+16)) = l
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(b))+8)) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, u(b))) = o
	e = b + 32
	f = b + 24
	g = b + 16
	h = b + 8
	Fn30096(m, e, f, g, h, b, l0)
	a = m.M
	q = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = q
	r = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(b))+24)) = r
	s = *D(p.Add(a, v(u(l1))+16))
	*D(p.Add(a, v(u(b))+16)) = s
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, v(u(b))+8)) = base.F64_mul(t, w)
	Fn40089(m, e, f, g, h, b+72, l0)
	a = m.M
	x = *D(p.Add(a, v(u(b))+32))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8))) = x
	y = *D(p.Add(a, v(u(b))+40))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 8))) = y
	m.G0 = b + c
	return
}
func Fn42344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, n, b, o, q, c, r, s, t, w, x, y, g i
	var k, z j
	var A, h, e, B, C, l, E, F, G d
	_, _ = w, x
	f = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	o = Fn42345(m, l2, l3, f, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	k = 9218868437227405312
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = k
	c = Fn41819(m, b+16, -15)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 390842024506
	*I(p.Add(a, v(u(b))+4)) = 575875
	*I(p.Add(a, u(b))) = 241977
	Fn41820(m, c, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn42346(m, l2, l3, l4, l5)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		g = l0 + 304
		A = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
		h = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
		e = base.F64_add(h, h)
		B = Fn11987(m, e)
		a = m.M
		C = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
		l = base.F64_add(e, e)
		E = Fn11987(m, l)
		a = m.M
		F = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
		G = Fn11987(m, base.F64_add(e, l))
		a = m.M
		*D(p.Add(a, u(l5))) = base.F64_add(base.F64_mul(F, G), base.F64_add(base.F64_mul(C, E), base.F64_add(h, base.F64_mul(A, B))))
		m.G0 = b + 32
		return
	}
a:
	return
c:
	t = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10891920
	w = Fn8971(m, c+8)
	a = m.M
	x = Fn8959(m, c)
	a = m.M
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto a
}
func Fn42505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, b, e, q, E, r, s, F, g, G, H, K, L, N i
	var O, P, h, Q, R, S, t, w, x, T, U, f, l, V, W, X d
	var Y, Z, y, aa, z, c, A, ab, ac d
	var n, o, ad, B, ae j
	_, _, _ = E, L, N
	C = m.G0
	b = C - 32
	m.G0 = b
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8)))
	h = base.F64_div(base.F64_neg(O), P)
	n = base.I64_reinterpret_f64(h)
	e = base.I32_wrap_i64(j(v(n)>>52)) & 2047
	if 63 <= u(e+-969) {
		goto c
	}
	q = e
d:
	E = 0
	S = *D(p.Add(a, base.MemoryEA(m, 0, 9729384, 8)))
	t = *D(p.Add(a, base.MemoryEA(m, 0, 9729392, 8)))
	w = base.F64_add(base.F64_mul(h, S), t)
	x = base.F64_sub(w, t)
	T = *D(p.Add(a, base.MemoryEA(m, 0, 9729408, 8)))
	U = *D(p.Add(a, k[28]))
	f = base.F64_add(base.F64_mul(x, T), base.F64_add(base.F64_mul(x, U), h))
	l = base.F64_mul(f, f)
	V = *D(p.Add(a, base.MemoryEA(m, 0, 9729440, 8)))
	W = *D(p.Add(a, k[29]))
	X = *D(p.Add(a, k[30]))
	Y = *D(p.Add(a, k[31]))
	o = base.I64_reinterpret_f64(w)
	r = base.I32_wrap_i64(o) << 4 & 2032
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 9729496, 8)))
	y = base.F64_add(base.F64_mul(base.F64_mul(l, l), base.F64_add(base.F64_mul(f, V), W)), base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(f, X), Y)), base.F64_add(Z, f)))
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(r+i(k[32]))), 0, 8)))
	B = ad + o<<45
	if q != 0 {
		goto e
	}
	aa = Fn11977(m, y, B, o)
	a = m.M
	c = aa
a:
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = c
	s = 16
	A = Fn42322(m, b+s, l1+s)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = A
	if base.F64_ne(A, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto f
	}
	g = Fn41819(m, b+16, -20)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*J(p.Add(a, v(u(b))+8)) = 412316860503
	*I(p.Add(a, v(u(b))+4)) = 577223
	*I(p.Add(a, u(b))) = 246601
	Fn41820(m, g, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if !(969 <= u(e)) {
		c = d(1)
		goto a
	}
	if u(e) < 1033 {
		q = 0
		goto d
	}
	if n == -4503599627370496 {
		c = d(0)
		goto a
	}
	if e == 2047 {
		c = base.F64_add(h, d(1))
		goto a
	}
	if !(-1 < n) {
		Q = Fn9792(m, 0)
		a = m.M
		c = Q
		goto a
	}
	R = Fn9791(m, 0)
	a = m.M
	c = R
	goto a
e:
	z = base.F64_reinterpret_i64(B)
	c = base.F64_add(base.F64_mul(z, y), z)
	goto a
b:
	return
f:
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	ac = *D(p.Add(a, v(u(l1))+96))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(ab, ac)
	m.G0 = b + 32
	return
g:
	K = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 10891920
	L = Fn8971(m, g+8)
	a = m.M
	N = Fn8959(m, g)
	a = m.M
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto b
}
func Fn42668(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var f, g, h, j, k, l, n, o, q i
	var r, s, b, c, t, w, e d
	f = base.AtomicLoad32_8u(m, i(0), i(18375664))
	if f&1 != 0 {
		goto b
	}
	g = Fn8947(m, 18375664)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375656, 8))) = 4614256656552045848
	Fn8949(m, 18375664)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = base.AtomicLoad32_8u(m, i(0), i(18375680))
	if k&1 != 0 {
		goto c
	}
	l = Fn8947(m, 18375680)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375672, 8))) = 4618760256179416344
	Fn8949(m, 18375680)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	b = base.F64_add(r, s)
	q = 0
	c = *D(p.Add(a, base.MemoryEA(m, 0, 18375656, 8)))
	if base.F64_lt(b, base.F64_neg(c)) == q {
		goto d
	}
	t = *D(p.Add(a, base.MemoryEA(m, 0, 18375672, 8)))
	return base.F64_add(b, t)
a:
	return d(0)
d:
	if base.F64_gt(b, c) == 0 {
		e = b
		goto e
	}
	w = *D(p.Add(a, base.MemoryEA(m, 0, 18375672, 8)))
	e = base.F64_sub(b, w)
e:
	return e
}
func Fn42705(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32) {
	a := m.M
	var G, q, H, I, K, L, N, k, B, O, P, Q, l, C, R, S i
	var n, E, T, U, o, F, V i
	var W, r, s, X, Y, Z, aa, c, h, ab, ac, ad, t, w, ae, af d
	var ag, ah, e, ai, b, aj, x, y, ak, al, am, an, f, ao, ap, z d
	var A, aq, ar, as, at, g d
	G = m.G0
	q = G - 16
	m.G0 = q
	H = base.AtomicLoad32_8u(m, i(0), i(18375792))
	if H&1 != 0 {
		goto f
	}
	I = Fn8947(m, 18375792)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	if I == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375784, 8))) = 4599676419421066581
	Fn8949(m, 18375792)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto e
	}
f:
	N = m.G0
	k = N - 16
	m.G0 = k
	B = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l2))>>32)) & 2147483647
	if 1072243195 < u(B) {
		goto g
	}
	if u(B) < 1045430272 {
		c = l2
		goto a
	}
	W = Fn11985(m, l2, d(0), 0)
	a = m.M
	c = W
a:
	m.G0 = k + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = base.F64_mul(c, d(0.883883476))
	h = Fn42012(m, q+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	Q = m.G0
	l = Q - 16
	m.G0 = l
	C = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(C) {
		goto h
	}
	if u(C) < 1044816030 {
		e = d(1)
		goto b
	}
	ad = Fn11982(m, h, d(0))
	a = m.M
	e = ad
b:
	m.G0 = l + 16
	ai = *D(p.Add(a, base.MemoryEA(m, 0, 18375784, 8)))
	b = base.F64_mul(h, ai)
	S = m.G0
	n = S - 16
	m.G0 = n
	E = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(E) {
		goto i
	}
	if u(E) < 1044816030 {
		f = d(1)
		goto c
	}
	aj = Fn11982(m, b, d(0))
	a = m.M
	f = aj
c:
	m.G0 = n + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = base.F64_div(base.F64_mul(e, base.F64_mul(ac, ab)), f)
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	U = m.G0
	o = U - 16
	m.G0 = o
	F = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(F) {
		goto j
	}
	if u(F) < 1045430272 {
		g = b
		goto d
	}
	ap = Fn11985(m, b, d(0), 0)
	a = m.M
	g = ap
d:
	m.G0 = o + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(ao, g)
	m.G0 = q + 16
	return
e:
	return
g:
	if !(u(B) < 2146435072) {
		c = base.F64_sub(l2, l2)
		goto a
	}
	O = Fn11984(m, l2, k)
	a = m.M
	r = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	s = *D(p.Add(a, u(k)))
	switch O & 3 {
	default:
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	}
	X = Fn11985(m, s, r, 1)
	a = m.M
	c = X
	goto a
m:
	aa = Fn11982(m, s, r)
	a = m.M
	c = base.F64_neg(aa)
	goto a
l:
	Z = Fn11985(m, s, r, 1)
	a = m.M
	c = base.F64_neg(Z)
	goto a
k:
	Y = Fn11982(m, s, r)
	a = m.M
	c = Y
	goto a
h:
	if !(u(C) < 2146435072) {
		e = base.F64_sub(h, h)
		goto b
	}
	R = Fn11984(m, h, l)
	a = m.M
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	w = *D(p.Add(a, u(l)))
	switch R & 3 {
	default:
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	}
	ae = Fn11982(m, w, t)
	a = m.M
	e = ae
	goto b
p:
	ah = Fn11985(m, w, t, 1)
	a = m.M
	e = ah
	goto b
o:
	ag = Fn11982(m, w, t)
	a = m.M
	e = base.F64_neg(ag)
	goto b
n:
	af = Fn11985(m, w, t, 1)
	a = m.M
	e = base.F64_neg(af)
	goto b
i:
	if !(u(E) < 2146435072) {
		f = base.F64_sub(b, b)
		goto c
	}
	T = Fn11984(m, b, n)
	a = m.M
	x = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	y = *D(p.Add(a, u(n)))
	switch T & 3 {
	default:
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	}
	ak = Fn11982(m, y, x)
	a = m.M
	f = ak
	goto c
s:
	an = Fn11985(m, y, x, 1)
	a = m.M
	f = an
	goto c
r:
	am = Fn11982(m, y, x)
	a = m.M
	f = base.F64_neg(am)
	goto c
q:
	al = Fn11985(m, y, x, 1)
	a = m.M
	f = base.F64_neg(al)
	goto c
j:
	if !(u(F) < 2146435072) {
		g = base.F64_sub(b, b)
		goto d
	}
	V = Fn11984(m, b, o)
	a = m.M
	z = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	A = *D(p.Add(a, u(o)))
	switch V & 3 {
	default:
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	}
	aq = Fn11985(m, A, z, 1)
	a = m.M
	g = aq
	goto d
v:
	at = Fn11982(m, A, z)
	a = m.M
	g = base.F64_neg(at)
	goto d
u:
	as = Fn11985(m, A, z, 1)
	a = m.M
	g = base.F64_neg(as)
	goto d
t:
	ar = Fn11982(m, A, z)
	a = m.M
	g = ar
	goto d
}
func Fn42859(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32) {
	a := m.M
	var R, s, G, S, k, o, H, T, U, I, V, q, z, W, X, r i
	var A, Y i
	var Z, e, g, b, C, c, J, K, aa, ab, L, N, E, F, ac, h d
	var ad, n, ae, af, t, w, ag, ah, ai, aj, l, ak, O, al, x, y d
	var am, an, ao, ap, f, P d
	var Q j
	R = m.G0
	s = R - 16
	m.G0 = s
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	e = base.F64_div(l2, Z)
	*D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = e
	G = 1
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if S != G {
		goto f
	}
	Q = base.I64_reinterpret_f64(e)
	k = base.I32_wrap_i64(j(v(Q)>>32)) & 2147483647
	if u(k) < 1141899264 {
		goto g
	}
	if base.F64_ne(e, e) != 0 {
		E = e
		goto d
	}
	F = base.F64_copysign(d(1.5707963267948966), e)
e:
	h = F
	I = G
h:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = h
	ad = *D(p.Add(a, v(u(l0))+16))
	n = base.F64_div(h, ad)
	*D(p.Add(a, u(l4))) = n
	ae = *D(p.Add(a, u(l0)))
	V = m.G0
	q = V - 16
	m.G0 = q
	z = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if 1072243195 < u(z) {
		goto i
	}
	if u(z) < 1044816030 {
		l = d(1)
		goto a
	}
	af = Fn11982(m, n, d(0))
	a = m.M
	l = af
a:
	m.G0 = q + 16
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	O = base.F64_div(ak, base.F64_mul(l, ae))
	X = m.G0
	r = X - 16
	m.G0 = r
	A = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(A) {
		goto j
	}
	if u(A) < 1044816030 {
		f = d(1)
		goto b
	}
	al = Fn11982(m, h, d(0))
	a = m.M
	f = al
b:
	m.G0 = r + 16
	if I&1 == 0 {
		goto k
	}
	P = base.F64_div(O, base.F64_mul(f, f))
l:
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = P
	m.G0 = s + 16
	return
f:
	ac = Fn42012(m, s+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto m
	}
	U = i(*B(p.Add(a, v(u(l0))+24)))
	h = ac
	I = U
	goto h
d:
	F = E
	goto e
g:
	if 1071382527 < u(k) {
		goto n
	}
	if 1044381696 <= u(k) {
		b = e
		o = -1
		goto c
	}
	E = e
	goto d
c:
	C = base.F64_mul(b, b)
	c = base.F64_mul(C, C)
	J = base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	K = base.F64_mul(C, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(k) {
		goto o
	}
	F = base.F64_sub(b, base.F64_mul(b, base.F64_add(J, K)))
	goto e
n:
	g = base.F64_abs(e)
	if 1072889855 < u(k) {
		goto p
	}
	if 1072037887 < u(k) {
		goto q
	}
	b = base.F64_div(base.F64_add(base.F64_add(g, g), d(-1)), base.F64_add(g, d(2)))
	o = 0
	goto c
p:
	if 1073971199 < u(k) {
		goto r
	}
	b = base.F64_div(base.F64_add(g, d(-1.5)), base.F64_add(base.F64_mul(g, d(1.5)), d(1)))
	o = 2
	goto c
q:
	b = base.F64_div(base.F64_add(g, d(-1)), base.F64_add(g, d(1)))
	o = 1
	goto c
r:
	b = base.F64_div(d(-1), g)
	o = 3
	goto c
o:
	H = o << 3
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 9826080, 8)))
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 9826112, 8)))
	L = base.F64_sub(aa, base.F64_sub(base.F64_sub(base.F64_mul(b, base.F64_add(J, K)), ab), b))
	if Q < 0 {
		goto s
	}
	N = L
t:
	E = N
	goto d
s:
	N = base.F64_neg(L)
	goto t
m:
	return
i:
	if !(u(z) < 2146435072) {
		l = base.F64_sub(n, n)
		goto a
	}
	W = Fn11984(m, n, q)
	a = m.M
	t = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	w = *D(p.Add(a, u(q)))
	switch W & 3 {
	default:
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	}
	ag = Fn11982(m, w, t)
	a = m.M
	l = ag
	goto a
w:
	aj = Fn11985(m, w, t, 1)
	a = m.M
	l = aj
	goto a
v:
	ai = Fn11982(m, w, t)
	a = m.M
	l = base.F64_neg(ai)
	goto a
u:
	ah = Fn11985(m, w, t, 1)
	a = m.M
	l = base.F64_neg(ah)
	goto a
j:
	if !(u(A) < 2146435072) {
		f = base.F64_sub(h, h)
		goto b
	}
	Y = Fn11984(m, h, r)
	a = m.M
	x = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	y = *D(p.Add(a, u(r)))
	switch Y & 3 {
	default:
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	}
	am = Fn11982(m, y, x)
	a = m.M
	f = am
	goto b
z:
	ap = Fn11985(m, y, x, 1)
	a = m.M
	f = ap
	goto b
y:
	ao = Fn11982(m, y, x)
	a = m.M
	f = base.F64_neg(ao)
	goto b
x:
	an = Fn11985(m, y, x, 1)
	a = m.M
	f = base.F64_neg(an)
	goto b
k:
	P = base.F64_mul(f, O)
	goto l
}
func Fn43216(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, e, k, l, f, n, o, g, q, r, s, t, w, x, y i
	var z, A, C, E, F, h i
	var G, H d
	j = m.G0
	c = j - 32
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	f = m.T0[l].(func(*base.Module, i) i)(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f != 0 {
		goto b
	}
	h = 0
c:
	m.G0 = c + 32
	return h
b:
	o = i(*B(p.Add(a, u(l0))))
	if o != 0 {
		goto d
	}
	g = l0 + 4
	Fn30178(m, g, f<<1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+16))
	Fn43221(m, r, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, v(u(l0))+8))
	Fn43222(m, t, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 1
	*B(p.Add(a, u(l0))) = b(y)
d:
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = G
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = H
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+8))
	Fn43223(m, c+8, z, A, c+16)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		E = *I(p.Add(a, v(u(c))+12))
		F = *I(p.Add(a, v(u(c))+8))
		h = i(u((E-F)&16) >> 4)
		goto c
	}
a:
	return 0
}
func Fn43566(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, j i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4))) = 11011752
	*I(p.Add(a, v(u(l0))+92)) = 11011736
	*I(p.Add(a, u(l0))) = 11011684
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 451, 1))))
	if -1 < c {
	} else {
		d = *I(p.Add(a, v(u(l0))+440))
		e = *I(p.Add(a, v(u(l0))+448))
		Fn9018(m, d, e&2147483647)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+224)) = 11011844
	b = *I(p.Add(a, v(u(l0))+228))
	if b == 0 {
	} else {
		f = i(*B(p.Add(a, v(u(l0))+232)))
		if f != 1 {
		} else {
			Fn9058(m, b)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+228)) = 0
	}
	*I(p.Add(a, v(u(l0))+92)) = 10996780
	*I(p.Add(a, u(l0))) = 10996760
	g = i(*S(p.Add(a, v(u(l0))+203)))
	if -1 < g {
	} else {
		h = *I(p.Add(a, v(u(l0))+192))
		j = *I(p.Add(a, v(u(l0))+200))
		Fn9018(m, h, j&2147483647)
		a = m.M
	}
	return l0
}
func Fn43635(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, j, k, l, n, o, q, r i
	_, _ = n, q
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 159, 1))))
	if -1 < c {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+148))
	e = *I(p.Add(a, v(u(l0))+156))
	Fn9018(m, d, e&2147483647)
	a = m.M
a:
	b = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, u(l0))) = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))) = g
	*I(p.Add(a, v(u(l0))+12)) = 9686584
	h = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(l0))+8)) = h
	j = i(*S(p.Add(a, v(u(l0))+55)))
	if -1 < j {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+44))
	l = *I(p.Add(a, v(u(l0))+52))
	Fn9018(m, k, l&2147483647)
	a = m.M
b:
	*I(p.Add(a, v(u(l0))+12)) = 9686480
	n = Fn8423(m, l0+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	q = Fn8075(m, l0+64)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return l0
	}
c:
	return 0
}
func Fn44382(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, d, g, e, h, n, o, q, j, r, s, k, t, f, w, x i
	var y, z, A, C, D, E, F, c i
	l = m.G0
	d = l - 16
	m.G0 = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	e = 1
	h = l0 + 136
	n = Fn9478(m, g)
	a = m.M
	o = Fn44031(m, h, l1, g, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		c = e
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4)))
	r = Fn44934(m, j, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(r)
	k = Fn44936(m, j, d+15, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = Fn52206(m, k, 16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f == 0 {
		c = e
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+272))
	Fn44933(m, x, f, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn44031(m, h, l1, f, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn9058(m, f)
	a = m.M
	if z != 0 {
		c = e
		goto b
	}
	C = Fn44383(m, l0, l1, l0+112)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		c = e
		goto b
	}
	E = Fn44383(m, l0, l1, l0+124)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = E
b:
	m.G0 = d + 16
	return c
a:
	return 0
}
func Fn44725(m *base.Module) int32 {
	a := m.M
	var h, j, l, e, c, f, g, d, n i
	h = base.AtomicLoad32_8u(m, i(0), i(18380428))
	if h&1 != 0 {
		goto a
	}
	j = Fn8947(m, 18380428)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if j == 0 {
		goto a
	}
	e = 0
	*B(p.Add(a, base.MemoryEA(m, 0, 18379968, 1))) = b(e)
	c = e
c:
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[33]))), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[34]))), 0, 4))) = c + 18379972
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[35]))), 0, 4))) = f
	g = c + 16
	if g != 80 {
		c = g
		goto c
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18380424, 4))) = d
	*I(p.Add(a, k[36])) = d
	*I(p.Add(a, k[37])) = d
	*I(p.Add(a, k[38])) = d
	*I(p.Add(a, k[39])) = d
	*I(p.Add(a, k[40])) = d
	Fn8949(m, 18380428)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	return 18379968
b:
	return 0
}
func Fn44727(m *base.Module, l0 int32) int32 {
	c := m.M
	var g, a, h, j, d, e, k, l, n, o, f, q, r i
	_ = k
	g = m.G0
	a = g - 32
	m.G0 = a
	h = m.G1
	j = i(*B(p.Add(c, base.MemoryEA(m, v(u(h+452)), 0, 1))))
	if j&1 != 0 {
		goto a
	}
	d = m.G1
	e = d + 440
	*J(p.Add(c, base.MemoryEA(m, v(u(e)), 4, 8))) = 0
	*I(p.Add(c, u(e))) = d + 444
	k = Fn9051(m, 18759, 0, 1024)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(d+452)), 0, 1))) = b(n)
a:
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4))) = l0
	o = m.G1
	f = a + 12
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 20, 4))) = f
	Fn44755(m, a+24, o+440, f, 9958345, a+20, a+19)
	c = m.M
	q = m.ExcPending
	if q == 0 {
		r = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 24, 4)))
		m.G0 = a + 32
		return r + 20
	}
b:
	return 0
}
func Fn44856(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, E, f, F, o, h, q, d, G, r, H, g, s, t, b, K i
	var c, w, x, y, z, A, L, N, B, C, O, k, D i
	var l, P, Q, R, e, S, T, U, V, W, X j
	_ = L
	n = 0
	E = m.G0
	f = E - 16
	m.G0 = f
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	o = *I(p.Add(a, v(u(l0))+8))
	if o < n {
		goto c
	}
	h = o
d:
	if l1 <= h+-1 {
		k = n
		goto a
	}
	q = l1 - h + 1
e:
	d = Fn52206(m, 80, 16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = d
	if d == 0 {
		goto f
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = r
	H = m.G0
	g = H - 32
	D = 16
	s = g + D
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = l
	t = g + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = l
	P = *J(p.Add(a, v(u(g))+8))
	*J(p.Add(a, u(d))) = P
	Q = *J(p.Add(a, u(s)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = Q
	R = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+D)), 0, 8))) = R
	b = *I(p.Add(a, v(u(f))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = 0
	K = m.G0
	c = K - 48
	w = c + 8
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = e
	x = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = e
	y = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = e
	z = c + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = e
	A = c + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = e
	S = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = S
	T = *J(p.Add(a, u(w)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 8))) = T
	U = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 8))) = U
	V = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 8))) = V
	W = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = W
	X = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 8))) = X
	L = Fn44857(m, l0+4, f+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	B = q + -1
	if B != 0 {
		q = B
		goto e
	}
	k = r
a:
	m.G0 = f + 16
	return k
c:
	h = F
	goto d
f:
	C = 0
	Fn52178(m, 1041, C, C)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		k = 2
		goto a
	}
b:
	return 0
}
func Fn45062(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, k, q, h, r, l, n, f, g, s, j, t, o, e i
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if a == c {
		e = c
		goto a
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = base.I32_popcnt(a)
	if 1 < u(k) {
		goto d
	}
	h = (a + -1) & d
b:
	r = *I(p.Add(b, u(l0)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(r+h<<2)), 0, 4)))
	if l == 0 {
		e = c
		goto a
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		e = c
		goto a
	}
	f = n
e:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == d {
		goto f
	}
	if 1 < u(k) {
		goto g
	}
	j = g & (a + -1)
c:
	if j != h {
		e = c
		goto a
	}
h:
	o = *I(p.Add(b, u(f)))
	if o != 0 {
		f = o
		goto e
	}
	e = c
a:
	return e
d:
	if u(d) < u(a) {
		h = d
		goto b
	}
	q = base.I32_rem_u_s(d, a)
	h = q
	goto b
f:
	t = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	if t != d {
		goto h
	}
	e = f
	goto a
g:
	if u(g) < u(a) {
		j = g
		goto c
	}
	s = base.I32_rem_u_s(g, a)
	j = s
	goto c
}
func Fn45172(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, e, h, w, x, y, j, k, l, n, d, f, z, c, o i
	var q, r, A, C, g i
	_, _ = w, z
	s = m.G1
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+468)), 0, 1))))
	if t != 0 {
		goto b
	}
	e = m.G1
	h = e + 456
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 8))) = 0
	*I(p.Add(a, u(h))) = e + 460
	w = Fn9051(m, 18842, 0, 1024)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e+468)), 0, 1))) = b(y)
b:
	j = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+456)), 4, 4)))
	if k != 0 {
		goto d
	}
	return 0
c:
	return 0
d:
	l = j + 460
	n = l
	d = k
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	z = base.B2i32(u(f) < u(l0))
	if u(f) < u(l0) {
		goto f
	}
	c = d
g:
	if u(f) < u(l0) {
		goto h
	}
	o = 0
i:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 4)))
	if q != 0 {
		n = c
		d = q
		goto e
	}
	r = 0
	if c == l {
		g = r
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(l0) < u(A) {
		g = r
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	g = base.B2i32(0 < C)
a:
	return g
f:
	c = n
	goto g
h:
	o = 4
	goto i
}
func Fn45174(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, e, h, w, x, y, j, k, l, n, d, f, z, c, o i
	var q, r, A, C, g i
	_, _ = w, z
	s = m.G1
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+468)), 0, 1))))
	if t != 0 {
		goto b
	}
	e = m.G1
	h = e + 456
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 8))) = 0
	*I(p.Add(a, u(h))) = e + 460
	w = Fn9051(m, 18842, 0, 1024)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e+468)), 0, 1))) = b(y)
b:
	j = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+456)), 4, 4)))
	if k != 0 {
		goto d
	}
	return 0
c:
	return 0
d:
	l = j + 460
	n = l
	d = k
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	z = base.B2i32(u(f) < u(l0))
	if u(f) < u(l0) {
		goto f
	}
	c = d
g:
	if u(f) < u(l0) {
		goto h
	}
	o = 0
i:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 4)))
	if q != 0 {
		n = c
		d = q
		goto e
	}
	r = 0
	if c == l {
		g = r
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(l0) < u(A) {
		g = r
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	g = i(u(C) >> 31)
a:
	return g
f:
	c = n
	goto g
h:
	o = 4
	goto i
}
func Fn45268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32 {
	a := m.M
	var o, q, g, k, r, c, d, l, f i
	var e, n j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	o = Fn24124(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 580, 4))) = g
	*J(p.Add(a, v(u(l0))+572)) = 0
	*B(p.Add(a, v(u(l0))+30)) = b(base.B2i32(l4 == g))
	k = base.B2i32(l4 != g)
	*B(p.Add(a, v(u(l0))+29)) = b(k)
	*B(p.Add(a, v(u(l0))+28)) = b(k)
	*I(p.Add(a, v(u(l0))+24)) = l4
	*J(p.Add(a, v(u(l0))+16)) = l3
	*I(p.Add(a, v(u(l0))+8)) = l2
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	*I(p.Add(a, v(u(l0))+4)) = r + 5824
	base.MemoryFill(m, l0+32, i(0), i(537))
	c = l0 + 616
	d = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = e
	*J(p.Add(a, v(u(c))+16)) = 8796093024256
	l = 18399584
	*I(p.Add(a, v(u(c))+12)) = l
	*I(p.Add(a, v(u(c))+8)) = l
	*J(p.Add(a, u(c))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = d
	*I(p.Add(a, v(u(c))+36)) = 4192
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 600, 4))) = d
	*I(p.Add(a, v(u(c))+72)) = d
	*B(p.Add(a, v(u(c))+70)) = b(d)
	*H(p.Add(a, v(u(c))+68)) = h(d)
	*I(p.Add(a, v(u(c))+56)) = 14814388
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+648)), 0, 1))) = b(d)
	*I(p.Add(a, v(u(c))+60)) = l0 + 672
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1240)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1232)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 652, 4))) = d
	*J(p.Add(a, v(u(c))+644)) = 1
	*I(p.Add(a, v(u(c))+52)) = d
	*I(p.Add(a, v(u(c))+44)) = d
	*I(p.Add(a, v(u(c))+48)) = l0 + 668
	*J(p.Add(a, v(u(c))+632)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+1256)), 0, 4))) = d
	*I(p.Add(a, v(u(c))+588)) = d
	*B(p.Add(a, v(u(c))+76)) = b(d)
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2336, 4))) = f
	*H(p.Add(a, v(u(l0))+2332)) = h(f)
	*I(p.Add(a, v(u(l0))+2328)) = l5
	*I(p.Add(a, v(u(l0))+2324)) = 4096
	*H(p.Add(a, v(u(l0))+2320)) = h(f)
	n = 0
	*J(p.Add(a, v(u(l0))+2312)) = n
	*I(p.Add(a, v(u(l0))+2304)) = f
	*J(p.Add(a, v(u(l0))+1784)) = n
	return l0
}
func Fn45321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, k, l, n, o, q, r, s, t i
	var w, x j
	_ = g
	b = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = 11015732
	c = Fn9646(m, l0+8, 305464)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn9646(m, l0+20, 224841)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 6
	g = Fn9646(m, l0+36, 484252)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	return l0
a:
	return 0
b:
	q = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	if -1 < r {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = *I(p.Add(a, v(u(l0))+16))
	Fn9018(m, s, t&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto a
c:
	k = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 31, 1))))
	if -1 < l {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, v(u(l0))+28))
	Fn9018(m, n, o&2147483647)
	a = m.M
e:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto b
}
func Fn45327(m *base.Module) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n, o, q, r, s, t i
	var w j
	_ = s
	d = m.G0
	c = d - 16
	m.G0 = c
	b = Fn9646(m, c+4, 825461)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18381664, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18381672, 4))) = f
	Fn16335(m, 18381664, b, b+12, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < o {
		goto c
	}
	q = *I(p.Add(a, u(b)))
	r = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, q, r&2147483647)
	a = m.M
c:
	s = Fn9255(m, 18876, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = c + 16
		return
	}
a:
	return
b:
	h = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < k {
		goto d
	}
	l = *I(p.Add(a, u(b)))
	n = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, l, n&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto a
}
func Fn45527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, k, c, l, n, o, q, r, s, t, w i
	var x, y i
	var z, A, B j
	d = m.G0
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if e < 0 {
		goto a
	}
	z = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = z
	b = 8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4))) = f
b:
	c = l0 + 12
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if l < 0 {
		goto c
	}
	A = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = A
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4))) = n
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = y
	return l0
a:
	g = *I(p.Add(a, u(l1)))
	h = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, l0, g, h)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
e:
	return 0
c:
	o = *I(p.Add(a, u(l2)))
	q = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, c, o, q)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto d
	}
	s = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < t {
		goto f
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto e
}
func Fn45635(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	a := m.M
	var r, s, t, c, w, g, h, x, j, f, d, y, z, A, l, C i
	var n, D, o, E, e, F, q, G, H, K i
	_, _, _ = w, H, K
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12912, 4)))
	if r == 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12960, 4)))
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+v(k[41])))
	c = *I(p.Add(a, v(u(l0))+v(k[42])))
	w = base.B2i32(c < 0)
	if c < 0 {
		goto b
	}
	g = c
c:
	if g == 0 {
		goto d
	}
	h = l0 + 8272
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[43]))), 0, 4)))
	if c < 0 {
		goto e
	}
	j = h
f:
	f = j
g:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 14974, 1))) = b(y)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 14980, 4)))
	*I(p.Add(a, v(u(d))+v(k[44]))) = z + l1
	if l1 != 0 {
		goto h
	}
	A = 0
	*B(p.Add(a, v(u(d))+v(k[45]))) = b(A)
h:
	l = f + 4
	C = *I(p.Add(a, v(u(l0))+v(k[43])))
	if c < 0 {
		goto i
	}
	n = h
j:
	D = *I(p.Add(a, v(u(l0))+v(k[41])))
	if c < 0 {
		goto k
	}
	o = c
l:
	if l != n+o<<2 {
		f = l
		goto g
	}
d:
	E = *I(p.Add(a, v(u(l0))+v(k[46])))
	*I(p.Add(a, v(u(l0))+v(k[46]))) = E - l1
	if l3 == 0 {
		goto a
	}
	e = l0 + 1140
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if F&15 != 0 {
		goto m
	}
	q = 0
	G = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(q), base.Ui32(i(10))))
	if G == q {
		goto n
	}
m:
	H = Fn9547(m, e, 0)
	a = m.M
n:
	*J(p.Add(a, v(u(l0))+v(k[47]))) = l2
	K = Fn9550(m, e)
	a = m.M
a:
	return
b:
	g = t
	goto c
e:
	j = x
	goto f
i:
	n = C
	goto j
k:
	o = D
	goto l
}
func Fn45638(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, e, j, d, f, g, k i
	h = m.G0
	c = h - 560
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4))) = 0
	*J(p.Add(a, v(u(c))+548)) = 0
	base.MemoryFill(m, c+8, i(0), i(537))
	e = Fn43631(m, l0+1856, c+8, 0, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 273172
c:
	m.G0 = c + 560
	return base.B2i32(e != 0)
b:
	d = 0
d:
	f = l0 + 5284 + d
	if d == 511 {
		goto e
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+8+d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(g)
	if g != 0 {
		d = d + 1
		goto d
	}
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 5800, 8))) = 4
	goto c
a:
	return 0
e:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(k)
	goto f
}
func Fn45642(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	var q u
	a := m.M
	var d, r, l, s, t, c, e, n, w, x, y, z, A, f, C, D i
	var E, g, h, F, G, H i
	var o j
	_, _, _, _ = t, D, G, H
	if l2 == 0 {
		goto a
	}
	d = l0 + 1140
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if r&15 != 0 {
		goto b
	}
	l = 0
	s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(l), base.Ui32(i(10))))
	if s == l {
		goto a
	}
b:
	t = Fn9547(m, d, 0)
	a = m.M
a:
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6328, 8)))
	*J(p.Add(a, v(u(l0))+v(k[48]))) = o
	*J(p.Add(a, v(u(l0))+v(k[49]))) = o
	c = 0
c:
	e = l0 + c
	if c == 511 {
		goto d
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[50]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[51]))), 0, 1))) = b(n)
	if n != 0 {
		c = c + 1
		goto c
	}
e:
	if l1 == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6880, 8))) = l1
f:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6937, 1))))
	if x != 1 {
		goto g
	}
	y = 0
	*B(p.Add(a, v(u(l0))+v(k[52]))) = b(y)
g:
	z = Fn45643(m, l0, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto h
	}
	f = l0 + 1252
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if C != 0 {
		goto i
	}
	D = Fn9521(m, f, -1)
	a = m.M
j:
	if l2 == 0 {
		goto k
	}
	H = Fn9550(m, l0+1140)
	a = m.M
k:
	return z
d:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[51]))), 0, 1))) = b(w)
	goto e
h:
	return 0
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if E == 0 {
		goto l
	}
	g = l0 + 1260
m:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(h), base.Ui32(h+1)))
	if h != F {
		goto m
	}
	G = Fn9368(m, g, 2147483647)
	a = m.M
l:
	goto j
}
func Fn45807(m *base.Module, l0 int32, l1 int32) int32 {
	var q u
	a := m.M
	var r, s, h, f, t, w, g, d, e, k, b, x, y, l, c, z i
	var A, B, C, D, E, F, G, n, H, o, K i
	var L, N, O, P, Q, R, S, T, V, W j
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	s = *I(p.Add(a, v(u(l0))+4))
	if -1 < s {
		goto b
	}
	h = r
c:
	if u(l1) <= u(h) {
		goto a
	}
	f = Fn52206(m, l1*136, 16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	if f != 0 {
		goto e
	}
	return 1
a:
	return 0
b:
	h = 16
	goto c
e:
	w = *I(p.Add(a, v(u(l0))+12))
	g = *I(p.Add(a, v(u(l0))+4))
	if g < 0 {
		goto f
	}
	d = g
g:
	if d == 0 {
		o = g
		goto h
	}
	e = 0
	k = d
i:
	q++
	if q&4095 == 0 {
		base.SpinRelax()
	}
	b = f + e
	x = *I(p.Add(a, v(u(l0))+8))
	y = *I(p.Add(a, v(u(l0))+4))
	if y < 0 {
		goto j
	}
	l = l0 + 8
k:
	c = l + e
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = z
	L = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = L
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = A
	N = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = N
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = O
	P = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = P
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = Q
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = B
	R = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = R
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = C
	S = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = S
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = D
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(92), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4))) = F
	T = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8))) = T
	V = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = V
	W = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8))) = W
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4))) = G
	n = k + -1
	if n != 0 {
		e = e + 136
		k = n
		goto i
	}
	H = *I(p.Add(a, v(u(l0))+4))
	o = H
h:
	if -1 < o {
		goto l
	}
	K = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, K)
	a = m.M
l:
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, v(u(l0))+12)) = d
	goto a
d:
	return 0
f:
	d = w
	goto g
j:
	l = x
	goto k
}
func Fn45825(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, y, b, j, k, l, n, d, e, o, q, f, r, z, s, t i
	var w, A, C, c, D, E, F, x, G, H, J, K, L, g i
	_, _, _ = E, H, K
	h = 0
	y = m.G0
	b = y - 528
	m.G0 = b
	j = b + 16
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if k == h {
		f = h
		goto c
	}
	l = 0
	n = k
	d = l0
d:
	if n&255 == 47 {
		goto e
	}
	e = l
f:
	o = d + 1
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if q != 0 {
		l = e
		n = q
		d = o
		goto d
	}
	f = e
c:
	if f != 0 {
		goto g
	}
	r = 0
h:
	z = Fn52068(m, j, l0, l0+r)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = z - j
	s = 1
	t = 16
	w = Fn52201(m, b+t, t)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if w == 0 {
		g = s
		goto b
	}
	Fn52200(m, w)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = Fn52206(m, 768, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 17711136
	*I(p.Add(a, v(u(b))+4)) = l1
	*I(p.Add(a, u(b))) = l0
	E = Fn9423(m, c, 768, 172667, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	x = Fn52174(m, c, 0, 285229056, 16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if x < 0 {
		g = s
		goto b
	}
	H = Fn52215(m, x, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn52175(m, c, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn9058(m, c)
	a = m.M
	g = 0
b:
	m.G0 = b + 528
	return g
e:
	e = d
	goto f
g:
	r = f - l0 + 1
	goto h
a:
	return 0
}
func Fn45847(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var w, h, b, x, d, y, z, c, A, l, C, D, n, o, E, F i
	var G, H, K, q, L, N, O, P i
	var f, Q, R, S, g, e, r, T, V, s, t, W j
	_, _, _, _ = y, z, D, L
	w = m.G0
	h = 16
	b = w - h
	m.G0 = b
	f = l1 * 1000000000
	x = m.G0
	d = x - h
	m.G0 = d
	if f != -2 {
		goto c
	}
	y = 0
	Q = *J(p.Add(a, base.MemoryEA(m, 0, 14721224, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = Q
	R = *J(p.Add(a, k[53]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = R
d:
	m.G0 = d + 16
	c = l2 + 1196
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if A&15 != 0 {
		goto e
	}
	l = 0
	C = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(l), base.Ui32(i(10))))
	if C == l {
		goto f
	}
e:
	D = Fn9547(m, c, 0)
	a = m.M
f:
	n = l2 + 1408
	o = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i, i, i, i, i, i, i, i))(m, l0, n, c, o, o, 250875, 519066, 4110)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
g:
	H = Fn45826(m, l0, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		goto b
	}
	q = Fn9520(m, n, c, b)
	a = m.M
	if q == 218 {
		goto b
	}
	if q != 73 {
		goto g
	}
b:
	L = Fn9550(m, c)
	a = m.M
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	m.T0[O].(func(*base.Module, i, i, i, i, i))(m, l0, 0, 250875, 519066, 4118)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.G0 = b + 16
	return
c:
	z = Fn9092(m, 0, d)
	a = m.M
	S = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	g = 10000000
	e = 100
	r = base.I64_div_u_s(f, e)
	T = j(*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))))
	V = base.I64_div_u_s(T, e)
	s = S*g + r + V
	t = base.I64_div_u_s(s, g)
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = t
	W = (s-t*g)*e + (f - r*e)
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = u(W)
	goto d
a:
	return
}
func Fn45912(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, d, k, l, e, c, n, o, q, r, s, t, w, x, y i
	var z, A i
	var B, C, f j
	_, _, _ = k, x, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 1
	d = l1 + 128
	*I(p.Add(a, v(u(b))+8)) = d
	k = Fn45171(m, d, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = l1 + 32
	c = Fn45913(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = Fn45914(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))) = h(r)
	if c != -1 {
		goto c
	}
	f = 0
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = f
	*I(p.Add(a, u(l0))) = c
	*I(p.Add(a, v(u(b))+4)) = 11014632
	z = Fn45176(m, b+4)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
b:
	w = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 11014632
	x = Fn45176(m, b+4)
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
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	B = Fn45905(m, s+c*56)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	f = B
	goto d
}
func Fn45914(m *base.Module, l0 int32) int32 {
	c := m.M
	var g, a, h, j, d, e, k, l, n, o, f, q, r i
	_ = k
	g = m.G0
	a = g - 32
	m.G0 = a
	h = m.G1
	j = i(*B(p.Add(c, base.MemoryEA(m, v(u(h+488)), 0, 1))))
	if j&1 != 0 {
		goto a
	}
	d = m.G1
	e = d + 476
	*J(p.Add(c, base.MemoryEA(m, v(u(e)), 4, 8))) = 0
	*I(p.Add(c, u(e))) = d + 480
	k = Fn9051(m, 19063, 0, 1024)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(d+488)), 0, 1))) = b(n)
a:
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4))) = l0
	o = m.G1
	f = a + 12
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 20, 4))) = f
	Fn45930(m, a+24, o+476, f, 9958345, a+20, a+19)
	c = m.M
	q = m.ExcPending
	if q == 0 {
		r = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 24, 4)))
		m.G0 = a + 32
		return r + 20
	}
b:
	return 0
}
func Fn46409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, k, e, l, n, c, o, d, q, f, r, s, t, w i
	var x, y, z i
	var A j
	_ = o
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	e = m.T0[k].(func(*base.Module, i, i, i) i)(m, l0, l1, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(b))+4))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	o = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	d = c
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = d
	q = *I(p.Add(a, u(b)))
	if c < 0 {
		goto e
	}
	f = b
f:
	r = Fn52155(m, l3, f, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = r
b:
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < y {
		goto g
	}
	z = *I(p.Add(a, u(b)))
	Fn9058(m, z)
	a = m.M
g:
	m.G0 = b + 16
	return e
a:
	t = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < w {
		goto h
	}
	x = *I(p.Add(a, u(b)))
	Fn9058(m, x)
	a = m.M
h:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	return 0
c:
	d = n
	goto d
e:
	f = q
	goto f
}
func Fn46410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, k, e, l, n, c, o, d, q, f, r, s, t, w i
	var x, y, z i
	var A j
	_ = o
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	e = m.T0[k].(func(*base.Module, i, i, i) i)(m, l0, l1, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(b))+4))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	o = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	d = c
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = d
	q = *I(p.Add(a, u(b)))
	if c < 0 {
		goto e
	}
	f = b
f:
	r = Fn52155(m, l3, f, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = r
b:
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < y {
		goto g
	}
	z = *I(p.Add(a, u(b)))
	Fn9058(m, z)
	a = m.M
g:
	m.G0 = b + 16
	return e
a:
	t = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < w {
		goto h
	}
	x = *I(p.Add(a, u(b)))
	Fn9058(m, x)
	a = m.M
h:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	return 0
c:
	d = n
	goto d
e:
	f = q
	goto f
}
func Fn46533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var x, y, c, d, e, n, o, z, g, f, q, r, s, A, C, D i
	var E, t, k, w, F, G, K, L, l, N, j i
	x = l1
	y = m.G0
	c = y - 432
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 424, 8))) = 0
	base.MemoryFill(m, c+8, i(0), i(413))
	d = c + 28
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))) = b(x)
	e = 0
d:
	n = d + e
	if e == 192 {
		goto e
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n+7)), 0, 1))) = b(o)
	if o != 0 {
		e = e + 1
		goto d
	}
f:
	*H(p.Add(a, v(u(d))+2)) = h(e)
	g = 0
	f = e + 8
g:
	q = d + f
	if g == 192 {
		goto h
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(r)
	s = 1
	if r != 0 {
		g = g + s
		f = f + s
		goto g
	}
i:
	C = f + -5
	*H(p.Add(a, u(d))) = h(C)
	D = i(*H(p.Add(a, v(u(d))+2)))
	E = f - D + -8
	*H(p.Add(a, v(u(d))+4)) = h(E)
	*I(p.Add(a, v(u(c))+428)) = 424
	*I(p.Add(a, v(u(c))+424)) = 511775
	t = 0
	*I(p.Add(a, v(u(c))+24)) = t
	*I(p.Add(a, v(u(c))+12)) = l6
	k = 1
	*I(p.Add(a, v(u(c))+8)) = k
	w = l0 + 776
	if l4 == t {
		goto j
	}
	F = Fn15008(m, w, c+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		goto c
	}
	j = k
a:
	m.G0 = c + 432
	return j
e:
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n+7)), 0, 1))) = b(z)
	goto f
h:
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(A)
	goto i
c:
	l = 0
	if l7 == l {
		j = l
		goto a
	}
	N = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = N
	j = l
	goto a
j:
	K = Fn15017(m, w, c+8, base.I64_extend_i32_u(l5))
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K != 0 {
		j = k
		goto a
	}
	goto c
b:
	return 0
}
func Fn46670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var k, l, e, b, n, o, f, c, q, g, h, j, a i
	switch l2 + -59 {
	case 0, 2:
		goto d
	default:
		a = 1
	}
a:
	return a
d:
	k = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k != l1 {
		goto e
	}
	j = 1
b:
	a = base.B2i32(l2 == 61) & j
	goto a
e:
	l = l2 & 255
	e = k
f:
	b = i(*B(p.Add(d, base.MemoryEA(m, v(u(e)), 0, 1))))
	n = base.B2i32(b != l)
	if b == l {
		j = n
		goto b
	}
	o = 1
	if base.B2i32(l2 == 59)&base.B2i32(b == 61) != 0 {
		a = o
		goto a
	}
	if base.B2i32(l2 == 61)&base.B2i32(b == 59) != 0 {
		a = o
		goto a
	}
	if b != 92 {
		g = e
		goto c
	}
	f = 1
	c = e + f
	*I(p.Add(d, u(l0))) = c
	if c == l1 {
		a = f
		goto a
	}
	q = i(*B(p.Add(d, base.MemoryEA(m, v(u(c)), 0, 1))))
	switch q + -59 {
	case 0, 2:
		g = c
		goto c
	case 1:
		a = f
		goto a
	default:
	}
	if q != 92 {
		a = f
		goto a
	}
	g = c
c:
	h = g + 1
	*I(p.Add(d, u(l0))) = h
	if h != l1 {
		e = h
		goto f
	}
	j = n
	goto b
}
func Fn46860(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var a, g, d, e, h, k, l i
	var f j
	a = Fn9012(m, 128)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	f = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 8))) = f
	d = 1
	*B(p.Add(c, v(u(a))+8)) = b(d)
	*I(p.Add(c, v(u(a))+4)) = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 32, 1))) = b(d)
	*I(p.Add(c, v(u(a))+16)) = 11027292
	*J(p.Add(c, base.MemoryEA(m, v(u(a+24)), 0, 8))) = f
	e = 40
	base.MemoryFill(m, a+e, i(0), e)
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 64, 8))) = 0
	*I(p.Add(c, v(u(a))+40)) = 11027476
	*I(p.Add(c, base.MemoryEA(m, v(u(a+72)), 0, 4))) = 0
	h = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 80, 1))) = b(h)
	base.MemoryFill(m, a+88, i(0), i(40))
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 100, 8))) = 0
	*I(p.Add(c, v(u(a))+88)) = 11027536
	*I(p.Add(c, base.MemoryEA(m, v(u(a+108)), 0, 4))) = 0
	*I(p.Add(c, u(a))) = l1
	Fn46858(m, a)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn46848(m, l0+52, a)
	c = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
}
func Fn47803(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, c, d, e, h, k, l, n, o, q, r, s, t, w, f i
	var x, y, z, A, B, C j
	_ = r
	g = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 11027920
	b = 28
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l2+b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 8))) = x
	c = 20
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8))) = y
	d = 12
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l2+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8))) = z
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8))) = A
	e = l1 + 36
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 47, 1))))
	if h < 0 {
		goto c
	}
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l2+36)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = B
	f = 44
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 4))) = k
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4))) = w
a:
	return
c:
	l = *I(p.Add(a, v(u(l2))+36))
	n = *I(p.Add(a, v(u(l2))+40))
	Fn16351(m, e, l, n)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto d
	}
	q = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	if q == 0 {
		goto e
	}
	m.ExcPending = 1
b:
	return
e:
	m.G0 = g
	r = Fn9042(m, i(C))
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn47984(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var k, l, d, f, n, o, q, r, s, t, w, h, c, g, x, y i
	var z, A, C, D, E, F, e, G, H, J, K i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l+l1<<2)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if f == 0 {
		r = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
		if r != 1 {
		} else {
			s = 0
			*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))) = b(s)
		}
	} else {
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
		o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
		q = n & (o ^ -1)
		*B(p.Add(a, u(f))) = b(q)
	}
	if l2 != -1 {
		t = *I(p.Add(a, u(l0)))
		w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 4)))
		h = l1 << 2
		c = *I(p.Add(a, base.MemoryEA(m, v(u(w+h)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
		if g == 0 {
			E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
			if E != 1 {
				e = c
			} else {
				F = 0
				*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(F)
				e = c
			}
		} else {
			x = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
			y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
			z = x & (y ^ -1)
			*B(p.Add(a, u(g))) = b(z)
			A = *I(p.Add(a, u(l0)))
			C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 48, 4)))
			D = *I(p.Add(a, base.MemoryEA(m, v(u(C+h)), 0, 4)))
			e = D
		}
		G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
		J = m.T0[H].(func(*base.Module, i, j, i) i)(m, e, l2, 1)
		a = m.M
		K = m.ExcPending
		if K != 0 {
			return 0
		}
		return base.B2i32(J != 0)
	}
	return 0
}
func Fn47997(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, g, h, j, k, f, s, t, w, x, y, b, d, l, z, n i
	var A, B, C, c, e, o, q i
	r = *I(p.Add(a, base.MemoryEA32(m, u(l0), 8, 12)))
	if r != 0 {
		goto c
	}
	g = 0
	o = g
	q = g
d:
	*I(p.Add(a, base.MemoryEA32(m, u(l1), 0, 4))) = o
	return q
c:
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA32(m, u(h), 56, 60)))
	k = *I(p.Add(a, v(u(h))+4))
	f = *I(p.Add(a, v(u(l0))+4))
	if f == 0 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA32(m, u(f), 3076, 3080)))
	t = Fn14724(m, k, j, f, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	b = t
f:
	d = 0
	if b == d {
		goto g
	}
	if b != 120 {
		goto h
	}
	c = 0
	e = d
a:
	*I(p.Add(a, v(u(l0))+8)) = c
	o = c
	q = e
	goto d
e:
	x = Fn14717(m, k, j)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		b = x
		goto f
	}
b:
	return 0
g:
	c = l0
	e = d
	goto a
h:
	if b == 137 {
		c = 0
		e = d
		goto a
	}
	l = 0
	z = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA32(m, u(z), 4, 8)))
	A = *I(p.Add(a, base.MemoryEA32(m, u(n), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA32(m, u(A), 48, 52)))
	m.T0[B].(func(*base.Module, i, i, i))(m, n, b, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	c = l
	e = 1
	goto a
}
func Fn48862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, k, l j
	var n, o, e, q, r, s, t, w, x, y, z, c, g, A, C, D i
	var E, F, G, H, K, f, L, N, O, P, d i
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	n = Fn47984(m, l1, 0, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		d = 1
		goto b
	}
	e = 1
	q = Fn47988(m, l1, e, l0+16, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		d = e
		goto b
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	s = Fn47987(m, l1, 2, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		d = e
		goto b
	}
	w = Fn47988(m, l1, 3, l0+40, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		d = e
		goto b
	}
	l = j(*U(p.Add(a, v(u(l0))+36)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if g == 0 {
		goto d
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	D = A & (C ^ -1)
	*B(p.Add(a, u(g))) = b(D)
	E = *I(p.Add(a, u(l1)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 48, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	f = G
c:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	O = m.T0[N].(func(*base.Module, i, j, i) i)(m, f, l, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = base.B2i32(O != 0)
b:
	return d
a:
	return 0
d:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if H != 1 {
		f = c
		goto c
	}
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(K)
	f = c
	goto c
}
func Fn51323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, b, h, r, s, K, L, t, N, O, c, P, Q, d, R i
	var e, T, f, U, w, V, x, W, y, j, k, l, z, A, C, D i
	var E, n, F, g, X, G, H, J i
	_, _, _ = R, U, X
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 356, 4)))
	if o == q {
		goto b
	}
	b = o
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = h + 32
	if h != 0 {
		goto d
	}
	s = 0
e:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+-48)), 0, 4)))
	t = s + L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 4)))
	c = m.T0[O].(func(*base.Module, i) i)(m, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto f
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	R = base.B2i32(d < 0)
	if d < 0 {
		goto g
	}
	e = d
h:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	U = base.B2i32(f < 0)
	if f < 0 {
		goto i
	}
	w = f
j:
	if e != w {
		goto k
	}
	V = *I(p.Add(a, u(c)))
	if d < 0 {
		goto l
	}
	x = c
m:
	W = *I(p.Add(a, u(l1)))
	if f < 0 {
		goto n
	}
	y = l1
o:
	j = 0
	if e == j {
		n = j
		goto a
	}
	k = x
	l = y
	z = e
p:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if A != C {
		goto q
	}
	D = 1
	E = z + -1
	if E != 0 {
		k = k + D
		l = l + D
		z = E
		goto p
	}
	n = j
a:
	if n == 0 {
		J = r
		goto r
	}
k:
	F = b + 4
	g = *I(p.Add(a, v(u(l0))+356))
	X = base.B2i32(b == g)
	if b == g {
		goto s
	}
	G = F
t:
	if b == g {
		goto u
	}
	H = F
v:
	if H != q {
		b = G
		goto c
	}
b:
	J = 0
r:
	return J
d:
	s = r
	goto e
f:
	return 0
g:
	e = Q
	goto h
i:
	w = T
	goto j
l:
	x = V
	goto m
n:
	y = W
	goto o
q:
	n = A - C
	goto a
s:
	G = b
	goto t
u:
	H = g
	goto v
}
func Fn52045(m *base.Module, l0 int32) {
	a := m.M
	var j, b, c, k, d, e, l, n, o, f, q, g, h, r, s, t i
	j = m.G0
	b = j - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = c
	*I(p.Add(a, v(u(b))+4)) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	d = 0
	e = c
b:
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	n = Fn52054(m, l, d, 22525, b+4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
	if d != 3 {
		d = d + 1
		e = e + 4
		goto b
	}
c:
	f = *I(p.Add(a, v(u(b))+12))
	if f == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	g = f
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+q)), 0, 4)))
	if h != 0 {
		g = h
		goto e
	}
	r = *I(p.Add(a, v(u(c))+24))
	s = *I(p.Add(a, v(u(c))+20))
	m.T0[s].(func(*base.Module, i, i, i))(m, f, g, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
a:
	return
}
func Fn52072(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var e, h, k, l, f, n, c, o, g, q, r, s, t, w i
	var x, d j
	_, _ = h, q
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if e != 3 {
		f = e
		goto c
	}
	h = Fn52085(m, l0, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+96))
	f = l
c:
	x = *J(p.Add(a, u(l0)))
	d = l1 - x
	switch f + -1 {
	case 0, 2:
		goto d
	case 1:
		goto e
	default:
	}
b:
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))) = b(w)
	*J(p.Add(a, u(l0))) = l1
	return
a:
	return
e:
	o = *I(p.Add(a, v(u(l0))+44))
	g = *I(p.Add(a, v(u(l0))+32))
	if v(base.I64_extend_i32_s(o-g)) < v(d) {
		goto f
	}
	*I(p.Add(a, v(u(l0))+40)) = g + base.I32_wrap_i64(d)
	return
d:
	n = *I(p.Add(a, v(u(l0))+20))
	c = *I(p.Add(a, v(u(l0))+24))
	if !(v(base.I64_extend_i32_s(n-c)) <= v(d)) {
		*I(p.Add(a, v(u(l0))+16)) = c + base.I32_wrap_i64(d)
		return
	}
	*I(p.Add(a, v(u(l0))+16)) = c
	*I(p.Add(a, v(u(l0))+20)) = c
	goto b
f:
	q = Fn52085(m, l0, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+32))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	*I(p.Add(a, v(u(l0))+44)) = s + t - base.I32_wrap_i64(l1)&4095
	goto b
}
func Fn52310(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, x, y, g, z, h, A, C, D, j, E, F, G, H, J, b i
	var c, k, l, n, K, e, o, q, r, s, L, f, t, w i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d == 0 {
		goto a
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 1))))
	if x != 1 {
		goto e
	}
	Fn52311(m, l0, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
a:
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4))) = w
	*I(p.Add(a, v(u(l0))+276)) = w
	*I(p.Add(a, u(l0))) = l0 + 4
	return
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4)))
	if g == 0 {
		goto c
	}
	z = *I(p.Add(a, v(u(l0))+284))
	if z == 0 {
		j = d
		goto f
	}
	h = 0
	A = *I(p.Add(a, v(u(l0))+296))
	m.T0[g].(func(*base.Module, i, i, i))(m, h, h, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *I(p.Add(a, u(l0)))
	j = D
f:
	Fn52311(m, l0, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(l0))+284))
	if F == 0 {
		goto c
	}
	G = *I(p.Add(a, v(u(l0))+296))
	H = *I(p.Add(a, v(u(l0))+344))
	m.T0[H].(func(*base.Module, i, i, i))(m, 0, 2, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
c:
	b = l0 + 300
	if l1 == 0 {
		goto g
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
		goto d
	}
	k = c + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = 0
	*I(p.Add(a, u(c))) = n
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = K - k
	if l == n {
		goto d
	}
	e = l
h:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn9058(m, e)
	a = m.M
	if o != 0 {
		e = o
		goto h
	}
d:
	goto a
b:
	return
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if q == 0 {
		goto i
	}
	r = 0
	*I(p.Add(a, u(b))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = r
	s = 18399584
	*I(p.Add(a, v(u(b))+8)) = s
	*I(p.Add(a, v(u(b))+4)) = s
	L = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, v(u(b))+12)) = L
	f = q
j:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9058(m, f)
	a = m.M
	if t != 0 {
		f = t
		goto j
	}
i:
	goto a
	goto a
}
func Fn52623(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	b := m.M
	var l, a, c, d, e, n, f, g, o, h, k i
	var q j
	l = m.G0
	a = l - 16
	m.G0 = a
	if l2 != 0 {
		c = 2
		goto a
	}
	c = i(u((64-base.I32_wrap_i64(base.I64_clz(l0)))*575)>>12) + 3
a:
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = 0
	d = a + 8
	*I(p.Add(b, v(u(a))+4)) = d
	*I(p.Add(b, u(a))) = d
	e = l1 + 92
	Fn44661(m, e, a+4, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	f = *I(p.Add(b, v(u(a))+8))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = 0
	g = a + 8
	*I(p.Add(b, v(u(a))+4)) = g
	*I(p.Add(b, u(a))) = g
	Fn52658(m, e, a+4, a)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		q = *J(p.Add(b, v(u(a))+8))
		m.G0 = a + 16
		h = 575
		k = 12
		return f + c + i(u((32-base.I32_clz(f))*h)>>(uint(k)%32)) + i(u((64-base.I32_wrap_i64(base.I64_clz(q)))*h)>>(uint(k)%32))
	}
b:
	return 0
}
func Fn52862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, o, f, g, q, j, r, d, e, s, h, t, k, w, x, l i
	var y, n, b i
	c = 0
	o = m.G0
	f = o - 16
	m.G0 = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if g != q&1023 {
		b = c
		goto a
	}
	if g == 0 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	d = j
	e = r
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 1))))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = Fn52863(m, f+12, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if h == 8 {
		b = c
		goto a
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+10)), 0, 1))))
	l = 0
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+18)), 0, 1))))
	if base.B2i32(x&64 == l) == base.B2i32(y&128 == l) {
		b = c
		goto a
	}
	if k == h {
		goto e
	}
	if k != 14 {
		b = c
		goto a
	}
	if h != 5 {
		b = c
		goto a
	}
e:
	n = d + 24
	if n != j+g*24 {
		d = n
		e = e + 12
		goto c
	}
b:
	b = 1
a:
	m.G0 = f + 16
	return b
d:
	return 0
}
func Fn52929(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, h, k, l, n, o, q, e, f, r, s, t, w, x, y i
	var z, g, A, C, D i
	var E j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	if c == 0 {
		goto b
	}
	E = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 2096, 8)))
	*J(p.Add(a, v(u(c))+2096)) = E + 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	e = c
	f = k
c:
	r = Fn52798(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if f != w {
		goto d
	}
	x = *I(p.Add(a, v(u(l0))+280))
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 560, 4)))
	g = m.T0[z].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, x, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if g != 0 {
		goto e
	}
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 1))) = b(C)
e:
	return g
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	e = q
	f = n
	goto c
d:
	Fn58989(m, 1463644, 518332, 11132)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn53039(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, c, h, k, l, n, o, q, r, s, t, w, e, x, y i
	var f i
	var z j
	_ = n
	g = m.G0
	d = g - 16
	m.G0 = d
	c = Fn58917(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	f = -4
c:
	m.G0 = d + 16
	return f
b:
	Fn52818(m, c, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(64), 4)))))
	if u(l) < 2 {
		goto d
	}
	n = Fn58906(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 428, 4))) = 0
	Fn52819(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	e = 0
	*B(p.Add(a, v(u(c))+225)) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = c
	Fn58874(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn58876(m, d+12)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		f = e
		goto c
	}
a:
	return 0
e:
	q = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn52819(m, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		{
			m.ExcTag = u(q)
			m.ExcVals[0] = v(z)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.ExcPending = 0
	m.G0 = d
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
func Fn53135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, g, d, h, j, k, l, n, c, o, q, e, r, s i
	f = m.G0
	b = f - 96
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 80
	if l2 == 0 {
		goto c
	}
	if l3 == 0 {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	d = m.T0[g].(func(*base.Module, i, i, i) i)(m, l3, b+16, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != b+16 {
		c = d
		goto e
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = *I(p.Add(a, v(u(b))+12))
	l = Fn52155(m, j, d, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
e:
	if c == 0 {
		goto b
	}
	o = Fn54787(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	e = 1
f:
	m.G0 = b + 96
	return e
d:
	Fn58989(m, 206350, 518332, 20621)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 206334, 518332, 20620)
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
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	e = 0
	goto f
}
func Fn53244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, d, n, o, f, q, g, r, s, h, e, t, j, w, x, y i
	var z, A, C, c i
	_ = x
	l = m.G0
	d = l - 160
	m.G0 = d
	n = Fn53122(m, l2, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		c = 1
		goto b
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	q = 0
	g = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514301, 1))))
	*B(p.Add(a, u(l2))) = b(g)
	if g == f {
		c = q
		goto b
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if r != 0 {
		goto c
	}
	Fn57197(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	if f != 0 {
		goto d
	}
	h = 0
	*B(p.Add(a, u(l2))) = b(h)
	c = h
b:
	m.G0 = d + 160
	return c
a:
	return 0
d:
	e = 0
	t = i(*B(p.Add(a, k[54])))
	if t != 1 {
		goto e
	}
	j = Fn52838(m, d+8, 1, 13067)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = 11150416
	x = Fn59015(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = e
	goto b
e:
	z = Fn58507(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		c = e
		goto b
	}
	C = 1
	*B(p.Add(a, u(l2))) = b(C)
	c = e
	goto b
}
func Fn53308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, d, ad, e, w, x, y, z, A, ae, C, af, D, ag, f i
	var E, ah, F, G, K, L, ai, N, r, O, aj, c, ak, al, am, an i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, s, P i
	var Q, g, R, S, t, T, l, U, V, W, X, Y, Z, n, o, q i
	var aa i
	var aC j
	ab = 0
	ac = m.G0
	d = ac - 16
	m.G0 = d
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u((ab-ad)&l0)), 34, 4)))
	w = 24
	x = 65280
	y = 8
	z = e<<(uint(w)%32) | e&x<<(uint(y)%32) | (i(u(e)>>(uint(y)%32))&x | i(u(e)>>(uint(w)%32)))
	A = Fn53374(m, z)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 2504
	*I(p.Add(a, v(u(d))+8)) = 509650
	aC = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, u(d))) = aC
	C = A + 128
	Fn58611(m, C, 0, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	D = Fn53755(m, l2, 8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 128
	f = d + 8
	E = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 112, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+14)), 0, 1))))
	F = i(u(E)>>6) & 15
	if F != 0 {
		goto b
	}
	G = 16384
c:
	K = G & 130560
	L = ah<<16&-131072 | K
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	N = i(u(E)>>1) & 15
	if N != 0 {
		goto d
	}
	r = L & 16645632
	O = K
e:
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 2))) = h(r)
	aj = i(u(r) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(d+14)), 0, 1))) = b(aj)
	*I(p.Add(a, u(f))) = O | ai&-131072
	c = Fn53296(m, l0, z, f, l2, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = 0
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	an = i(*B(p.Add(a, v(u(c))+14)))
	ao = i(*B(p.Add(a, v(u(c))+13)))
	ap = i(*B(p.Add(a, v(u(c))+12)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	ar = i(*B(p.Add(a, v(u(c))+46)))
	as = i(*B(p.Add(a, v(u(c))+45)))
	at = i(*B(p.Add(a, v(u(c))+44)))
	au = i(*B(p.Add(a, v(u(c))+31)))
	av = i(*B(p.Add(a, v(u(c))+30)))
	aw = i(*B(p.Add(a, v(u(c))+29)))
	ax = i(*B(p.Add(a, v(u(c))+28)))
	ay = i(*B(p.Add(a, v(u(c))+11)))
	az = i(*B(p.Add(a, v(u(c))+10)))
	aA = i(*B(p.Add(a, v(u(c))+9)))
	aB = i(*B(p.Add(a, v(u(c))+8)))
	s = *I(p.Add(a, k[55]))
	if u(s) < 32769 {
		goto f
	}
	P = 4194304
g:
	if u(s) < 16385 {
		goto h
	}
	Q = P
i:
	g = base.I32_div_u_s(Q, s)
	if u(g) < 2 {
		Z = al
		goto j
	}
	R = 0
	S = R
	t = c + 67
	T = R
k:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(t+-3)), 0, 4)))
	U = 24
	V = 65280
	W = 8
	X = S + base.B2i32(l<<(uint(U)%32)|l&V<<(uint(W)%32)|(i(u(l)>>(uint(W)%32))&V|i(u(l)>>(uint(U)%32))) != -1)
	Y = T + 1
	if u(Y) < u(i(u(g)>>1)) {
		S = X
		t = t + 4
		T = Y
		goto k
	}
	Z = X
j:
	n = 16
	o = 24
	q = 8
	aa = Z + (as<<(uint(n)%32)|at<<(uint(o)%32)|ar<<(uint(q)%32)|aq)*g
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = aa + (aA<<(uint(n)%32) | aB<<(uint(o)%32) | az<<(uint(q)%32) | ay)
	m.G0 = d + 16
	return aa + (ao<<(uint(n)%32)|ap<<(uint(o)%32)|an<<(uint(q)%32)|am+(aw<<(uint(n)%32)|ax<<(uint(o)%32)|av<<(uint(q)%32)|au))*g
a:
	return 0
b:
	G = i(512) << (uint(F) % 32)
	goto c
d:
	r = L | 131072
	O = i(512) << (uint(N) % 32) & 130048
	goto e
f:
	P = 2097152
	goto g
h:
	Q = 1048576
	goto i
}
func Fn53367(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, k, q, h, r, l, n, f, g, s, j, t, o, e i
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if a == c {
		e = c
		goto a
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = base.I32_popcnt(a)
	if 1 < u(k) {
		goto d
	}
	h = (a + -1) & d
b:
	r = *I(p.Add(b, u(l0)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(r+h<<2)), 0, 4)))
	if l == 0 {
		e = c
		goto a
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		e = c
		goto a
	}
	f = n
e:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4)))
	if d == g {
		goto f
	}
	if 1 < u(k) {
		goto g
	}
	j = g & (a + -1)
c:
	if j != h {
		e = c
		goto a
	}
h:
	o = *I(p.Add(b, u(f)))
	if o != 0 {
		f = o
		goto e
	}
	e = c
a:
	return e
d:
	if u(d) < u(a) {
		h = d
		goto b
	}
	q = base.I32_rem_u_s(d, a)
	h = q
	goto b
f:
	t = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	if t != d {
		goto h
	}
	e = f
	goto a
g:
	if u(g) < u(a) {
		j = g
		goto c
	}
	s = base.I32_rem_u_s(g, a)
	j = s
	goto c
}
func Fn53395(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, k, q, h, r, l, n, f, g, s, j, t, o, e i
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if a == c {
		e = c
		goto a
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = base.I32_popcnt(a)
	if 1 < u(k) {
		goto d
	}
	h = (a + -1) & d
b:
	r = *I(p.Add(b, u(l0)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(r+h<<2)), 0, 4)))
	if l == 0 {
		e = c
		goto a
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		e = c
		goto a
	}
	f = n
e:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == d {
		goto f
	}
	if 1 < u(k) {
		goto g
	}
	j = g & (a + -1)
c:
	if j != h {
		e = c
		goto a
	}
h:
	o = *I(p.Add(b, u(f)))
	if o != 0 {
		f = o
		goto e
	}
	e = c
a:
	return e
d:
	if u(d) < u(a) {
		h = d
		goto b
	}
	q = base.I32_rem_u_s(d, a)
	h = q
	goto b
f:
	t = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	if t != d {
		goto h
	}
	e = f
	goto a
g:
	if u(g) < u(a) {
		j = g
		goto c
	}
	s = base.I32_rem_u_s(g, a)
	j = s
	goto c
}
func Fn53420(m *base.Module, l0 int32) {
	a := m.M
	var g, h, d, b, t, w, x, y, z, A, C, D, E, j, F, G i
	var l, n, e, o, H, q, r, f, s, c, J, K, L i
	_ = D
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == h {
		goto c
	}
	d = g
d:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn53366(m, b, 3884)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn53419(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(88), 4))), u(x))
	y = base.AtomicLoad32_8u(m, b, i(116))
	if y != 1 {
		goto e
	}
	z = 0
	base.AtomicStore32_8(m, b, i(116), z)
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	Fn57688(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[56])) = E + 1
e:
	j = d + 4
	if j != h {
		d = j
		goto d
	}
c:
	F = 0
	G = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514302, 1))))
	if G == F {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if l == n {
		goto b
	}
	e = l
f:
	o = 1
	Fn53421(m, e, o, o, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = e + 12
	if q != n {
		e = q
		goto f
	}
b:
	r = l0 + 88
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if f == s {
		goto g
	}
	c = s + -12
h:
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+11)), 0, 1))))
	if -1 < J {
		goto i
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	Fn9018(m, K, L&2147483647)
	a = m.M
i:
	if c != f {
		c = c + -12
		goto h
	}
g:
	*I(p.Add(a, v(u(r))+4)) = f
	return
a:
	return
}
func Fn53445(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, k, q, h, r, l, n, f, g, s, j, t, o, e i
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if a == c {
		e = c
		goto a
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = base.I32_popcnt(a)
	if 1 < u(k) {
		goto d
	}
	h = (a + -1) & d
b:
	r = *I(p.Add(b, u(l0)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(r+h<<2)), 0, 4)))
	if l == 0 {
		e = c
		goto a
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		e = c
		goto a
	}
	f = n
e:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == d {
		goto f
	}
	if 1 < u(k) {
		goto g
	}
	j = g & (a + -1)
c:
	if j != h {
		e = c
		goto a
	}
h:
	o = *I(p.Add(b, u(f)))
	if o != 0 {
		f = o
		goto e
	}
	e = c
a:
	return e
d:
	if u(d) < u(a) {
		h = d
		goto b
	}
	q = base.I32_rem_u_s(d, a)
	h = q
	goto b
f:
	t = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	if t != d {
		goto h
	}
	e = f
	goto a
g:
	if u(g) < u(a) {
		j = g
		goto c
	}
	s = base.I32_rem_u_s(g, a)
	j = s
	goto c
}
func Fn53446(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, k, q, h, r, l, n, f, g, s, j, t, o, e i
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if a == c {
		e = c
		goto a
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = base.I32_popcnt(a)
	if 1 < u(k) {
		goto d
	}
	h = (a + -1) & d
b:
	r = *I(p.Add(b, u(l0)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(r+h<<2)), 0, 4)))
	if l == 0 {
		e = c
		goto a
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		e = c
		goto a
	}
	f = n
e:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == d {
		goto f
	}
	if 1 < u(k) {
		goto g
	}
	j = g & (a + -1)
c:
	if j != h {
		e = c
		goto a
	}
h:
	o = *I(p.Add(b, u(f)))
	if o != 0 {
		f = o
		goto e
	}
	e = c
a:
	return e
d:
	if u(d) < u(a) {
		h = d
		goto b
	}
	q = base.I32_rem_u_s(d, a)
	h = q
	goto b
f:
	t = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	if t != d {
		goto h
	}
	e = f
	goto a
g:
	if u(g) < u(a) {
		j = g
		goto c
	}
	s = base.I32_rem_u_s(g, a)
	j = s
	goto c
}
func Fn53461(m *base.Module, l0 int32) {
	a := m.M
	var n, e, o, q, r, s, g, t, c, w, x, y, h, z, d, A i
	var f, C, j, D, k, l, E, F, G, H i
	_ = A
	n = m.G0
	e = n - 16
	m.G0 = e
	o = Fn9478(m, l0)
	a = m.M
	q = Fn9485(m, l0, 46, o+1)
	a = m.M
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(r)
	s = Fn9478(m, l0)
	a = m.M
	g = Fn9485(m, l0, 47, s+1)
	a = m.M
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(t)
	c = Fn9646(m, e+4, g+1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		return
	}
	x = Fn9478(m, l0)
	a = m.M
	y = Fn9485(m, l0, 47, x+1)
	a = m.M
	h = y + 1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	A = base.B2i32(d < 0)
	if d < 0 {
		f = z
	} else {
		f = d
	}
	if f == 0 {
	} else {
		C = *I(p.Add(a, u(c)))
		if d < 0 {
			j = C
		} else {
			j = c
		}
		base.MemoryCopy(m, h, j, f)
	}
	D = *I(p.Add(a, v(u(c))+4))
	k = i(*S(p.Add(a, v(u(c))+11)))
	if k < 0 {
		l = D
	} else {
		l = k
	}
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h+l)), 0, 1))) = b(E)
	F = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < F {
	} else {
		G = *I(p.Add(a, u(c)))
		H = *I(p.Add(a, v(u(c))+8))
		Fn9018(m, G, H&2147483647)
		a = m.M
	}
	m.G0 = e + 16
	return
}
func Fn53555(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, k, q, h, r, l, n, f, g, s, j, t, o, e i
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if a == c {
		e = c
		goto a
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = base.I32_popcnt(a)
	if 1 < u(k) {
		goto d
	}
	h = (a + -1) & d
b:
	r = *I(p.Add(b, u(l0)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(r+h<<2)), 0, 4)))
	if l == 0 {
		e = c
		goto a
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		e = c
		goto a
	}
	f = n
e:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == d {
		goto f
	}
	if 1 < u(k) {
		goto g
	}
	j = g & (a + -1)
c:
	if j != h {
		e = c
		goto a
	}
h:
	o = *I(p.Add(b, u(f)))
	if o != 0 {
		f = o
		goto e
	}
	e = c
a:
	return e
d:
	if u(d) < u(a) {
		h = d
		goto b
	}
	q = base.I32_rem_u_s(d, a)
	h = q
	goto b
f:
	t = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	if t != d {
		goto h
	}
	e = f
	goto a
g:
	if u(g) < u(a) {
		j = g
		goto c
	}
	s = base.I32_rem_u_s(g, a)
	j = s
	goto c
}
func Fn53799(m *base.Module, l0 int32, l1 int64) int64 {
	var P u
	a := m.M
	var Q, b, R, h, d, S, t, T, w, W, e, X, Y, k, x, Z i
	var l, n, o, q, r, y, z, f, A, aa, ab, g, C i
	var D, ac, ad, E, s, F, ae, G, H, K, af, ag, L, N, O, c j
	var ah j
	_, _, _, _, _ = ac, ad, af, ag, ah
	Q = m.G0
	b = Q - 16
	m.G0 = b
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = R
	D = 0
e:
	h = b + 4
	d = b + 12
	S = m.G1
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn53267(m)
	a = m.M
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S+508)), 0, 1))))
	w = t + T<<6
	W = 64
	ac = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, w, i(64), 8))), base.Ui64(j(1))))
	e = w + W
	X = base.AtomicLoad32_8u(m, t, i(8))
	if X != 1 {
		goto f
	}
	ad = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, e, i(0), 8))), base.Ui64(j(1))))
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4)))))
	*I(p.Add(a, u(d))) = Y
	goto b
g:
	m.G0 = b + 16
	return c
c:
	L = 9223372036854775807
	f = 0
	A = *I(p.Add(a, v(u(b))+8))
	if A == f {
		c = L
		g = f
		goto a
	}
	N = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, A, i(8), 8)))))
	O = N + -9223372036854775805
	if 1 < v(O) {
		goto h
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1:
		c = L
		g = f
		goto a
	}
	aa = *I(p.Add(a, v(u(b))+12))
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aa, i(12), 4)))))
	*I(p.Add(a, v(u(b))+12)) = ab
	c = D
	g = 1
a:
	C = *I(p.Add(a, v(u(b))+4))
	if C == 0 {
		goto i
	}
	ah = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, C, i(0), 8))), base.Ui64(j(1))))
i:
	if g != 0 {
		D = c
		goto e
	}
	goto g
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = y
	*I(p.Add(a, u(h))) = e
	goto c
k:
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = 0
	ag = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, e, i(0), 8))), base.Ui64(j(1))))
	goto c
f:
	k = *I(p.Add(a, u(d)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	Z = *I(p.Add(a, u(k)))
	E = 0
	l = 14870720
	s = E
	F = E
l:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l+base.I32_wrap_i64(j(v(l1)>>(uint(s)%64)))&255<<6)), 0, 8)))
	G = ae ^ F
	H = s + 8
	if H != 64 {
		l = l + 8
		s = H
		F = G
		goto l
	}
	n = x + -1
	o = n & base.I32_wrap_i64(G)
	if u(o+x) <= u(o) {
		goto d
	}
	q = o
	r = n
m:
	P++
	if P&16383 == 0 {
		base.SpinRelax()
	}
	y = Z + q&n<<4
	K = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, y, i(0), 8)))))
	if K == l1 {
		goto j
	}
	if 18446744073709551613 < v(K) {
		goto d
	}
	if r != 0 {
		q = q + 1
		r = r + -1
		goto m
	}
d:
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(12), 4)))))
	*I(p.Add(a, u(d))) = z
	if z == 0 {
		goto k
	}
	af = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, e, i(0), 8))), base.Ui64(j(1))))
	goto b
h:
	c = N
	g = f
	goto a
}
func Fn53915(m *base.Module, l0 int32) {
	a := m.M
	var s, f, t, g, h, c, j, k, l, d, n, e, o, q, r, w i
	var x, y i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	f = s & 1023
	if f != 0 {
		goto b
	}
	r = 0
c:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 1))))
	x = w&254 | r
	*B(p.Add(a, v(u(l0))+200)) = b(x)
	return
a:
	Fn58989(m, 0, 501469, 572)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	g = f
	h = 0
	c = t + 8
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = j & 255
	if 16 < u(k) {
		goto a
	}
	l = i(1) << (uint(k) % 32)
	if l&48990 == 0 {
		goto f
	}
	d = i(u(j)>>8) & 65535
g:
	n = 1024
	e = d + h
	if u(n) <= u(e|d) {
		q = n
		goto h
	}
	o = g + -1
	if o != 0 {
		g = o
		h = e
		c = c + 24
		goto e
	}
	q = e
h:
	r = base.B2i32(1023 < u(q))
	goto c
f:
	if l&81952 == 0 {
		goto a
	}
	d = -2
	goto g
d:
	return
}
func Fn53924(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, g, h, w, d, k, b, x, l, n, o, y, e, q, c, z i
	var r, s, f i
	var A, B, C, D j
	t = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 88, 4)))
	if h == t {
		goto b
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	w = *I(p.Add(a, u(l0)))
	d = h
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	if k == 0 {
		goto d
	}
	b = k
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if x != w {
		goto f
	}
	B = *J(p.Add(a, u(b)))
	if B == A {
		f = b
		goto a
	}
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 348, 4)))
	if l != 0 {
		b = l
		goto e
	}
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4)))
	if n != 0 {
		d = n
		goto c
	}
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 100, 4)))
	if o == 0 {
		goto g
	}
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	y = *I(p.Add(a, u(l0)))
	e = o
h:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	if q == 0 {
		goto i
	}
	c = q
j:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if z != y {
		goto k
	}
	D = *J(p.Add(a, u(c)))
	if D == C {
		f = c
		goto a
	}
k:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 348, 4)))
	if r != 0 {
		c = r
		goto j
	}
i:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 116, 4)))
	if s != 0 {
		e = s
		goto h
	}
g:
	f = 0
a:
	return f
}
func Fn53962(m *base.Module) {
	a := m.M
	var e, g, h, d, c, b, j, f, l, n, o, q, r, s, t, w i
	var x i
	_, _ = o, t
	e = Fn9060(m, 1, 60)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18406896, 4))) = e
	Fn53123(m, e+12, 52, 505635, 4049)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	c = *I(p.Add(a, k[57]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = d
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(44), 4))), u(d))
	base.AtomicStore32_8(m, c, i(48), d)
	b = Fn9055(m, 12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	f = Fn9036(m, 4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9706628
	Fn9040(m, f, 9706744, 3542)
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
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = b
	*I(p.Add(a, u(b))) = b + 4
	o = Fn53963(m, b, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, k[57]))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 56, 4)))
	t = Fn53963(m, s, 2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn53901(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
}
func Fn54013(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, g, h, A, B, j, b, c, C, k, D, l, d, E, F, n i
	var e, o, G, q, r, s, J, t, w, f, x, y i
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 2))))
	g = z & 1023
	if g != 0 {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
		B = *I(p.Add(a, v(u(l1))+20))
		j = 0
		b = j
		c = j
		for {
			if h == 0 {
				f = b
			} else {
				C = *I(p.Add(a, base.MemoryEA(m, v(u(A+c<<2)), 0, 4)))
				k = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 76, 4)))
				D = *I(p.Add(a, v(u(l0))+24))
				l = b
				d = 0
				for {
					E = *I(p.Add(a, base.MemoryEA(m, v(u(D+d<<2)), 0, 4)))
					F = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 2))))
					n = F & 1023
					if n == 0 {
						s = k
					} else {
						e = k
						o = n
						for {
							G = Fn9478(m, e)
							a = m.M
							q = e + G + 1
							r = o + -1
							if r != 0 {
								e = q
								o = r
								continue
							}
							break
							break
						}
						s = q
					}
					J = Fn9471(m, C, s)
					a = m.M
					t = l + base.B2i32(J == 0)
					w = d + 1
					if w != h {
						l = t
						d = w
						continue
					}
					break
					break
				}
				f = t
			}
			x = c + 1
			if x != g {
				b = f
				c = x
				continue
			}
			break
			break
		}
		y = f
	} else {
		y = 0
	}
	return y
}
func Fn54096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, c, e, s, f, d, g, l, h, j, n, o, q, r i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k == 0 {
	} else {
		Fn9058(m, k+-16)
		a = m.M
	}
	c = l2 << 1
	e = Fn9055(m, c+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = c
	f = e + 16
	if c == 0 {
	} else {
		if c == 0 {
		} else {
			base.MemoryFill(m, f, i(0), c)
		}
	}
	*I(p.Add(a, u(l0))) = f
	if l2 == 0 {
	} else {
		d = e + 17
		g = l1
		l = l2
		for {
			h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
			j = h & 15
			if u(j) < 10 {
				n = j | 48
			} else {
				n = j + 87
			}
			*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(n)
			o = i(u(h) >> 4)
			if u(h) < 160 {
				q = o | 48
			} else {
				q = o + 87
			}
			*B(p.Add(a, base.MemoryEA(m, v(u(d+-1)), 0, 1))) = b(q)
			r = l + -1
			if r != 0 {
				d = d + 2
				g = g + 1
				l = r
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
	return f
}
func Fn54178(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, b, w, x, y, z, A, C, D, E, f, F, c, g, G, h i
	var d, e, k, l, n, o, q, r, s, H i
	var K j
	t = m.G0
	b = t - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 72, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn54179(m, y, b, -1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	F = *I(p.Add(a, v(u(b))+4))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if c < f {
		goto b
	}
	g = c
c:
	if g != 9 {
		s = f
		goto d
	}
	G = *I(p.Add(a, u(b)))
	if c < 0 {
		goto e
	}
	h = b
f:
	d = h
	e = 484980
	k = 9
g:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if l != n {
		goto h
	}
	o = 1
	q = k + -1
	if q != 0 {
		d = d + o
		e = e + o
		k = q
		goto g
	}
	r = 0
i:
	s = base.B2i32(r == 0)
d:
	if -1 < c {
		goto j
	}
	H = *I(p.Add(a, u(b)))
	Fn9058(m, H)
	a = m.M
j:
	m.G0 = b + 16
	return s
a:
	C = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < D {
		goto k
	}
	E = *I(p.Add(a, u(b)))
	Fn9058(m, E)
	a = m.M
k:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	return 0
b:
	g = F
	goto c
e:
	h = G
	goto f
h:
	r = l - n
	goto i
}
func Fn54289(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, o, E, F, q, e, r, G, J, f, s, K, t, L, N i
	var O, g, w, b, P, x, Q, R, h, S, T, y, z, U, j, k i
	var A, V, l, C, D, d i
	c = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 320, 4)))
	if o == c {
		d = c
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if n == E {
		d = c
		goto a
	}
	F = i(*H(p.Add(a, v(u(l0))+8)))
	q = F & 1023
	if q == 0 {
		d = c
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 60, 4)))
	f = 0
d:
	if r == 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(J+f*12)), 0, 4)))
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 2))))
	t = K & 1023
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	N = *I(p.Add(a, v(u(e))+4))
	O = *I(p.Add(a, v(u(s))+4))
	g = N
	w = r
e:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 1))))
	if P&64 == 0 {
		goto f
	}
	l = 1
c:
	if l == 0 {
		goto g
	}
	return 1
a:
	return d
h:
	d = 0
	goto a
b:
	D = f + 1
	if D != q {
		f = D
		goto d
	}
	goto h
g:
	C = w + -1
	if C != 0 {
		g = g + L
		w = C
		goto e
	}
	goto b
f:
	x = *I(p.Add(a, v(u(b))+20))
	if base.B2i32(O&8192 != 0) == 0 {
		goto i
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 68, 4)))
	h = Q + t*40
j:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if T&4 != 0 {
		goto k
	}
	y = 10
l:
	z = i(u(S)>>(uint(y)%32)) & 1023
	if z != 0 {
		goto m
	}
	l = 0
	goto c
i:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 64, 4)))
	h = R + t*24
	goto j
m:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	j = U
	k = z + -1
n:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	V = base.B2i32(h == A)
	if h == A {
		goto o
	}
	if k != 0 {
		j = j + 12
		k = k + -1
		goto n
	}
o:
	l = V
	goto c
k:
	y = 20
	goto l
}
func Fn54351(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, g, af, b, c, ag, h, ah, j, z, A, ai, aj, l, d i
	var r, ak, al, s, C, D, E, F, G, t, J, am, K, L, N, O i
	var n, w, an, ao, P, ap, Q, R, aq, o, T, U, V, W, x, ar i
	var X, Y, Z, aa, q, y, as, at, ab, au, ac, ad, ae, av i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if e == 0 {
		Fn58989(m, 207895, 507200, 4835)
		a = m.M
		av = m.ExcPending
		if av != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if u(l2) < 249 {
			if l1 != 0 {
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(e+l2<<4)), 16, 4))) = -1
			}
			f = e + (l2-l1)<<4
			g = 0
			af = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
			b = *I(p.Add(a, v(u(l0))+8))
			c = (g - af) & b
			ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 54, 1))))
			h = 8
			ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = ag<<(uint(h)%32) | ah
			j = *I(p.Add(a, v(u(c))+4))
			z = 24
			A = 65280
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = j<<(uint(z)%32) | j&A<<(uint(h)%32) | (i(u(j)>>(uint(h)%32))&A | i(u(j)>>(uint(z)%32)))
			ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 1))))
			aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 65, 1))))
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = ai<<(uint(h)%32) | aj
			l = *I(p.Add(a, k[55]))
			d = g - l
			r = d & b
			ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 42, 1))))
			if ak < g {
				aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+-5)), 0, 1))))
				if aq&15 != 0 {
					X = b
					Y = 0
				} else {
					o = b
					T = 0
					for {
						U = T + -1
						V = i(*H(p.Add(a, base.MemoryEA(m, v(u(o+-2)), 0, 2))))
						W = 8
						x = o&d + (l+-1)&(o+(V<<(uint(W)%32)|i(u(V)>>(uint(W)%32)))&65535)
						ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+-5)), 0, 1))))
						if ar&15 == 0 {
							o = x
							T = U
							continue
						}
						break
						break
					}
					X = x
					Y = U
				}
				Z = l + r + -10
				aa = Y
				q = Z
				y = Z
				for {
					as = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
					at = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+1)), 0, 1))))
					ab = y&d + as<<8 + at
					au = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab+-5)), 0, 1))))
					ac = aa + au&15
					ad = -2
					if X != ab {
						aa = ac
						q = q + ad
						y = y + ad
						continue
					}
					break
					break
				}
				ae = ac
			} else {
				al = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+-6)), 0, 1))))
				if al&15 != 0 {
					K = b
					L = g
				} else {
					s = b
					C = 0
					for {
						D = i(*H(p.Add(a, base.MemoryEA(m, v(u(s+-2)), 0, 2))))
						E = 8
						F = (D<<(uint(E)%32) | i(u(D)>>(uint(E)%32))) & 65535
						G = s&d + F
						if F != 0 {
							t = G
						} else {
							t = 0
						}
						J = C + -1
						am = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+-6)), 0, 1))))
						if am&15 == 0 {
							s = t
							C = J
							continue
						}
						break
						break
					}
					K = t
					L = J
				}
				N = l + r + -10
				O = L
				n = N
				w = N
				for {
					an = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
					ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+1)), 0, 1))))
					P = w&d + an<<8 + ao
					ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(P+-6)), 0, 1))))
					Q = O + ap&15
					R = -2
					if K != P {
						O = Q
						n = n + R
						w = w + R
						continue
					}
					break
					break
				}
				ae = Q
			}
			*I(p.Add(a, u(f))) = ae + -1
			return
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = -1
		return
	}
}
func Fn54415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, k, l, n, o, q, r i
	var c, s, t j
	_ = k
	d = m.G0
	b = d - 32
	m.G0 = b
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = c
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = c
	f = Fn56865(m, e+64, b+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(h+516)), 0, 4))) = f
	*J(p.Add(a, v(u(b))+16)) = c
	s = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = s
	k = Fn56863(m, l0+4, b, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	m.G0 = b + 32
	return l0
a:
	return 0
b:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, o+64)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		{
			m.ExcTag = u(n)
			m.ExcVals[0] = v(t)
			m.ExcPending = 1
		}
		goto a
	}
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
func Fn54744(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, g, a, h, k, l, n, d, e, c, o, q i
	var r j
	f = 0
	g = m.G0
	a = g - 720
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 684, 4))) = 1
	h = *I(p.Add(b, base.MemoryEA(m, 0, 18408164, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 704, 4))) = h
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 708, 4))) = l0
	r = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+688)) = r
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(b, v(u(a))+680)) = k
	Fn54699(m, a+680, a+16, f)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = m.G1
	d = *I(p.Add(b, base.MemoryEA(m, v(u(n+384)), 0, 4)))
	*I(p.Add(b, v(u(a))+12)) = -1
	e = 0
	c = Fn54127(m, d, a+12, a+16, e, 3, e)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	Fn54131(m, c, d, a+12, 0)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = a + 720
	return base.B2i32(c != 0)
a:
	return 0
}
func Fn54989(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, q, r, g, s, t, w, x, d, h, k, l, y, b i
	var n, o, z, A, B i
	var C, D j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if e == c {
		goto b
	}
	f = (e-c)<<5 + -1
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	r = *I(p.Add(a, v(u(l0))+16))
	g = q + r
	if f != g {
		d = g
		h = c
		goto d
	}
	Fn54990(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+16))
	w = *I(p.Add(a, v(u(l0))+20))
	x = *I(p.Add(a, v(u(l0))+4))
	d = t + w
	h = x
d:
	k = 8
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 8)))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	l = 5
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(d)>>(uint(l)%32))&134217724)), 0, 4)))
	b = y + d&127<<(uint(l)%32)
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 0
	*J(p.Add(a, u(b))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	z = base.I32_div_s(o-n, i(24))
	Fn53178(m, b+16, n, o, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = B + 1
	return
b:
	f = 0
	goto c
a:
	return
}
func Fn55030(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, l, n, o, q, r, s, t, w, x i
	var y i
	var z, A j
	_ = x
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if 1 < u(d+-1) {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 1641
	*I(p.Add(a, v(u(b))+8)) = 339915
	z = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = z
	Fn52839(m, l0+88, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	A = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, f, i(2856), 8)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8))) = A
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g+(h+-1)&l<<2)), 0, 4)))
	Fn55006(m, l0, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(q))
	r = base.AtomicLoad32_8u(m, l0, i(116))
	if r != 1 {
		goto b
	}
	s = 0
	base.AtomicStore32_8(m, l0, i(116), s)
	t = *I(p.Add(a, v(u(l0))+92))
	Fn57688(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[56])) = y + 1
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn55090(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, c, g, l, n, o, q, e, r, s, t, w, f i
	var x, y, h, d j
	k = m.G0
	c = k - 48
	m.G0 = c
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	g = Fn55069(m, l0+16, 1, 9223372036854775807, 0, 0, x)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g != 10 {
		f = g
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Fn57606(m, c+8, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	h = *J(p.Add(a, v(u(l0))+8))
	if v(y) < v(h) {
		f = 124
		goto b
	}
	q = *I(p.Add(a, u(l0)))
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = d
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = e
	*J(p.Add(a, v(u(c))+36)) = d
	*B(p.Add(a, v(u(c))+16)) = b(e)
	*J(p.Add(a, v(u(c))+8)) = 2203318223360
	*J(p.Add(a, v(u(c))+20)) = d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	t = Fn57617(m, c+8, r, s, q, d, base.I32_wrap_i64(h), e, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = t
b:
	m.G0 = c + 48
	return f
a:
	return 0
}
func Fn55187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, f, d, q, g, h, e, j, k, l, c, n, r, s i
	o = m.G0
	b = o - 16
	m.G0 = b
	f = l2 + l1
	d = Fn9055(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d + 1
	*I(p.Add(a, v(u(b))+8)) = f + -1
	g = b + 12
	h = b + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if u(e) < u(l2) {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	k = (j + l1 + -1) & (0 - l1)
	l = k - j
	if u(e-l2) < u(l) {
		goto c
	}
	*I(p.Add(a, u(g))) = k
	*I(p.Add(a, u(h))) = e - l
c:
	c = *I(p.Add(a, v(u(b))+12))
	if c == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 4))) = c - d
	if l2 == 0 {
		goto d
	}
	if l2 == 0 {
		goto d
	}
	base.MemoryFill(m, c, i(0), l2)
d:
	m.G0 = b + 16
	return c
b:
	n = Fn9036(m, 4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 9706628
	Fn9040(m, n, 9706744, 3542)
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
func Fn55251(m *base.Module, l0 int32) {
	a := m.M
	var g, l, f, n, c, o, e, h, d, q, j, r, b, s, k, t i
	var w, x, y i
	g = 0
	l = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
	f = 0
	Fn55252(m, l0+16, f, f, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	e = c + o
	h = *I(p.Add(a, v(u(c))+20))
	if h == 0 {
		b = g
		goto c
	}
	d = h
e:
	if u(e) < u(d) {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if u(d+q) < u(e) {
		goto d
	}
	b = d
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if e == b+s {
		goto b
	}
	k = e - b
	*I(p.Add(a, v(u(b))+40)) = k
	if c == b {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if k != t {
		goto b
	}
	Fn59057(m, c, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	Fn59059(m, c)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return
	}
a:
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b = g
	goto c
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn59057(m, c, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if j != 0 {
		d = j
		goto e
	}
	goto g
f:
	return
}
func Fn55339(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, j, k, l, b, c, n, o, d, q, r, e, s, t, w i
	var x, y, z, A, f i
	g = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 33, 1))))
	if j&16 != 0 {
		goto c
	}
	Fn58989(m, 1465223, 509275, 1314)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 2))))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(s+x&1023*20+8)), 0, 4)))
	if u(y+1) < 5 {
		f = 64
		goto f
	}
	z = *I(p.Add(a, u(l1)))
	Fn55379(m, c, e, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	f = 10
f:
	return f
a:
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
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l+l2<<2)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	o = *I(p.Add(a, v(u(b))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if n == d {
		goto e
	}
	Fn58989(m, 35717, 509275, 1319)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
b:
	return 0
}
func Fn55377(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, e, c, h, o, f, j, q, d, k, r, g, l, s, t i
	n = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if e == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = e
	Fn9058(m, e)
	a = m.M
e:
	Fn9058(m, b)
	a = m.M
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	Fn59059(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	f = h
f:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn59057(m, c, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if j != 0 {
		f = j
		goto f
	}
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	Fn59059(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	g = k
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	Fn59057(m, d, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if l != 0 {
		g = l
		goto g
	}
c:
	return l0
a:
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	return 0
}
func Fn55669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, j, d, e, k, l, n, c, o, f, q, r, s, g i
	h = m.G0
	b = h - 16
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	*I(p.Add(a, v(u(b))+8)) = d
	*I(p.Add(a, v(u(b))+4)) = d
	e = Fn55582(m, l0, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn55568(m, l0+180, e, l, b+12, b+8, b+4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(b))+12))
	if c != 0 {
		goto b
	}
	g = 0
c:
	m.G0 = b + 16
	return g
a:
	return 0
b:
	o = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, u(l3))) = o
	*I(p.Add(a, u(l2))) = c
	f = *I(p.Add(a, v(u(b))+4))
	q = *I(p.Add(a, v(u(l0))+148))
	if u(f) <= u(q) {
		goto d
	}
	*I(p.Add(a, v(u(l0))+148)) = f
	*I(p.Add(a, v(u(l0))+144)) = c
d:
	r = Fn55584(m, l0, l0+248)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = r
	goto c
}
func Fn55729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, o, f, q, g, c, r, s, t, h, w, j, l, x, n, e i
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(d)
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(64), 4)))))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if o != 3 {
		c = f
		goto b
	}
	if f != 0 {
		c = f
		goto b
	}
	q = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q+384)), 0, 4)))
	*I(p.Add(a, u(l2))) = g
	c = g
b:
	if c == 0 {
		e = d
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 452, 1))))
	if r != 0 {
		e = d
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 5848, 4)))
	if s != 0 {
		e = d
		goto a
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6588, 1))))
	if t&16 != 0 {
		goto c
	}
	h = i(*B(p.Add(a, v(u(c))+v(k[58]))))
	w = i(*B(p.Add(a, v(u(c))+v(k[59]))))
	if w == 0 {
		goto d
	}
	l = h
e:
	*B(p.Add(a, u(l3))) = b(l)
	return 0
a:
	return e
c:
	x = 1
	*B(p.Add(a, u(l3))) = b(x)
	n = *I(p.Add(a, v(u(c))+v(k[60])))
	e = base.B2i32(n != 0) & base.B2i32(n != -2)
	goto a
d:
	j = 1
	if h&j == 0 {
		goto c
	}
	l = j
	goto e
}
func Fn55849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, g, b, h, d, e, j, k, l, n, o, f, q, r, s i
	_, _ = j, q
	c = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l4
	*I(p.Add(a, v(u(b))+16)) = 23520
	*I(p.Add(a, v(u(b))+12)) = 23521
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = l2
	*I(p.Add(a, v(u(b))+32)) = l1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	*I(p.Add(a, v(u(b))+28)) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = c
	if l0 != 0 {
		goto b
	}
	d = c
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	if e == 0 {
		goto d
	}
	j = m.T0[e].(func(*base.Module, i) i)(m, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	l = *I(p.Add(a, v(u(l3))+4))
	n = m.T0[l].(func(*base.Module, i) i)(m, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	if f == 0 {
		goto e
	}
	q = m.T0[f].(func(*base.Module, i) i)(m, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	m.G0 = b + 48
	return s | n
b:
	d = 2
	goto c
a:
	return 0
}
func Fn55926(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, n, o, q, r, s, t, d, w, f, g, j, e, x, k, y i
	var c, z, l, A, C, D i
	_ = r
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Fn58090(m, h, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))) = b(o)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	r = Fn58901(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn55921(m, l0+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	f = d + w
	g = 0
	j = *I(p.Add(a, v(u(d))+20))
	if j == g {
		c = g
		goto c
	}
	e = j
f:
	if u(f) < u(e) {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	if u(e+x) < u(f) {
		goto d
	}
	c = e
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	if f == c+z {
		goto b
	}
	l = f - c
	*I(p.Add(a, v(u(c))+40)) = l
	if d == c {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if l != A {
		goto b
	}
	Fn59057(m, d, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	Fn59059(m, d)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return 10
	}
a:
	return 0
e:
	c = g
	goto c
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn59057(m, d, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if k != 0 {
		e = k
		goto f
	}
	goto e
	goto e
}
func Fn56042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, r, s, e, h, t, w, x, y, z, A, f, k, C, D, E i
	var F, G, H, K, L, N, O, g, P, l, d, c, Q, R, S, T i
	var n, U, V, W, X, Y, o, Z, aa, ab i
	var ac j
	Fn56006(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l2 != 0 {
		e = l2
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 56, 4)))
	e = s
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 600, 4)))
	if h == 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 612, 4)))
	x = Fn52911(m, l0, e, h, t, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = x
e:
	if f == 120 {
		goto f
	}
	if f != 0 {
		g = f
		goto b
	}
	k = 0
	C = i(*B(p.Add(a, v(u(l0))+257)))
	if C != 0 {
		g = k
		goto b
	}
	if l2 == 0 {
		goto g
	}
	D = *I(p.Add(a, v(u(l0))+8))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 56, 4)))
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 760, 4)))
	m.T0[G].(func(*base.Module, i, i, i))(m, l0, E, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
g:
	K = *I(p.Add(a, v(u(l0))+260))
	L = Fn14803(m, l0, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L < 1 {
		g = k
		goto b
	}
	Fn52904(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	g = 137
b:
	P = *I(p.Add(a, v(u(l0))+572))
	if u(P) <= u(l1) {
		goto h
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 692, 4)))
	d = l + l1<<5
	c = *I(p.Add(a, v(u(l0))+504))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = R
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = ac
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = S
	T = i(*B(p.Add(a, v(u(l0))+624)))
	if T != 0 {
		goto i
	}
	n = 0
j:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+n<<5)), 8, 4))) = U
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = V
	W = *I(p.Add(a, v(u(l0))+504))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 1))))
	if X&1 != 0 {
		goto k
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 700, 4)))
	o = Y + i(u(l1)>>3)
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	aa = Z & base.I32_rotl(i(-2), l1&7)
	*B(p.Add(a, u(o))) = b(aa)
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 732, 1))) = b(ab)
k:
	*I(p.Add(a, v(u(l0))+576)) = l1
h:
	return g
a:
	return 0
d:
	z = Fn52918(m, l0, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = z
	goto e
i:
	n = l1
	goto j
}
func Fn56305(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, h, r, j, k, s, t, e, w, c, d, x, l, f, n i
	var y, g, o, z, A i
	q = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11171528
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if b == 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	r = *I(p.Add(a, u(b)))
	if h == r {
		goto b
	}
	j = h
d:
	k = -4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(j+k)), 0, 4)))
	Fn9058(m, s)
	a = m.M
	t = *I(p.Add(a, v(u(b))+4))
	e = t + k
	*I(p.Add(a, v(u(b))+4)) = e
	w = *I(p.Add(a, u(b)))
	if e != w {
		j = e
		goto d
	}
b:
	c = *I(p.Add(a, v(u(l0))+164))
	if c == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = d
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn9018(m, d, x-d)
	a = m.M
e:
	Fn9018(m, c, 12)
	a = m.M
a:
	l = *I(p.Add(a, v(u(l0))+160))
	if l == 0 {
		goto f
	}
	Fn9058(m, l)
	a = m.M
f:
	f = *I(p.Add(a, v(u(l0))+60))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	Fn59059(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if n == 0 {
		goto g
	}
	g = n
h:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	Fn59057(m, f, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if o != 0 {
		g = o
		goto h
	}
g:
	return l0
c:
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	return 0
}
func Fn56682(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, c, x, d, k, l, n, o, y, e, z, A, q, C, D, E i
	var F, r, f, s, G, t, K, g, L, N, O, P, Q, R i
	var S, T j
	_ = D
	w = m.G0
	c = w - 32
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	k = 24
	l = 65280
	n = 8
	o = d<<(uint(k)%32) | d&l<<(uint(n)%32) | (i(u(d)>>(uint(n)%32))&l | i(u(d)>>(uint(k)%32)))
	if o == -1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = o
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	*I(p.Add(a, v(u(c))+16)) = y
	e = c + 8
	z = *I(p.Add(a, v(u(l2))+20))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 48, 4)))
	q = i(u(A)>>1) & 15
	if q != 0 {
		goto c
	}
	S = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = S
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 142
	*I(p.Add(a, v(u(c))+24)) = 512001
	T = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = T
	g = 0
	L = Fn53750(m, c+16, c+8, 2, g, g, c, l1, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn54452(m, l2, L, -1, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, u(l0)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57541(m, P+12, -1, 4, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
c:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(e))) = C&-131072 | i(512)<<(uint(q)%32)&130048
	D = 0
	E = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	F = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	r = (E | F<<16) & 131071
	if r != 0 {
		goto e
	}
	f = 147456
f:
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 2))) = h(f)
	s = c + 14
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	t = 16
	K = i(u(G<<(uint(t)%32)&16515072|f) >> (uint(t) % 32))
	*B(p.Add(a, u(s))) = b(K)
	goto d
e:
	f = r | 131072
	goto f
a:
	return
}
func Fn56729(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, k, l, n, o, q, r, s, e, f, t, c, g, w, x, y i
	var h, j, z, A, d, C, D, E, F, G i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	l = i(*B(p.Add(a, u(b))))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	if k|l|n|o != 0 {
		goto b
	}
	Fn56694(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, u(l0)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 7, 1))))
	t = i(*B(p.Add(a, v(u(b))+6)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = 2
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	Fn57541(m, c+g, 0, g, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l1))+4))
	h = t << 8
	if e != 0 {
		goto c
	}
	j = 0
d:
	z = *I(p.Add(a, v(u(l1))+8))
	Fn57541(m, y, j, 2, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	d = 0
f:
	Fn57541(m, f+(e+h)+2, d, 2, r)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, v(u(l0))+8))
	Fn57541(m, D+6, d, 2, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn56728(m, l0)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		return
	}
a:
	return
c:
	j = f | h
	goto d
e:
	d = c - s
	goto f
}
func Fn56891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, b, o, c, h, q, j, d, l, r, n, s, t, w, x i
	var e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if l0 == f {
		goto a
	}
	g = 15
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 48, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1&g*5+b&g)), 11176112, 1))))
	if o != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	if c == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 6240, 4)))
	if h != 0 {
		j = h
		goto d
	}
	q = *I(p.Add(a, v(u(c))+v(k[61])))
	j = q
d:
	if b&256 == 0 {
		goto b
	}
	if j < 1 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 264, 4)))
	if d == 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 6240, 4)))
	if l != 0 {
		n = l
		goto e
	}
	r = *I(p.Add(a, v(u(d))+v(k[61])))
	n = r
e:
	if n < 1 {
		goto a
	}
b:
	if l1&16384 != 0 {
		e = 1
		goto c
	}
	if l1&2048 == 0 {
		goto a
	}
	if b&2048 != 0 {
		e = 0
		goto c
	}
	s = *I(p.Add(a, v(u(l3))+12))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 56, 4)))
	w = Fn56892(m, l3+60, l2, 0, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	e = w
c:
	return e
a:
	return 0
f:
	return 0
}
func Fn57274(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, d, c, k, l, n, o, q, e, f, r, s, t, w i
	var x, y j
	g = m.G0
	b = g - 16
	m.G0 = b
	Fn57275(m, b+4, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 4
	c = Fn7953(m, b+d, 249589, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(c))) = 0
	e = 8
	f = c + e
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = r
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < s {
		goto c
	}
	t = *I(p.Add(a, v(u(b))+4))
	w = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, t, w&2147483647)
	a = m.M
c:
	m.G0 = b + 16
	return
a:
	return
b:
	l = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < n {
		goto d
	}
	o = *I(p.Add(a, v(u(b))+4))
	q = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, o, q&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto a
}
func Fn57431(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, l, n, o, e, f, g, q, d, r, s, t, w, x, y i
	var z, A i
	var C j
	_ = z
	h = m.G0
	c = h - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 402
	*I(p.Add(a, v(u(c))+8)) = 518255
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = C
	Fn52839(m, l, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, u(l0)))
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(e)
	f = *I(p.Add(a, v(u(l0))+4))
	if f == e {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		goto b
	}
	Fn57688(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	d = *I(p.Add(a, v(u(l0))+8))
	r = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(r))
	s = base.AtomicLoad32_8u(m, d, i(28))
	if s != 1 {
		goto c
	}
	t = 0
	base.AtomicStore32_8(m, d, i(28), t)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	z = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[56])) = A + 1
c:
	m.G0 = c + 16
	return l0
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn57478(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, k, q, h, r, l, n, f, g, s, j, t, o, e i
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if a == c {
		e = c
		goto a
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = base.I32_popcnt(a)
	if 1 < u(k) {
		goto d
	}
	h = (a + -1) & d
b:
	r = *I(p.Add(b, u(l0)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(r+h<<2)), 0, 4)))
	if l == 0 {
		e = c
		goto a
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		e = c
		goto a
	}
	f = n
e:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == d {
		goto f
	}
	if 1 < u(k) {
		goto g
	}
	j = g & (a + -1)
c:
	if j != h {
		e = c
		goto a
	}
h:
	o = *I(p.Add(b, u(f)))
	if o != 0 {
		f = o
		goto e
	}
	e = c
a:
	return e
d:
	if u(d) < u(a) {
		h = d
		goto b
	}
	q = base.I32_rem_u_s(d, a)
	h = q
	goto b
f:
	t = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	if t != d {
		goto h
	}
	e = f
	goto a
g:
	if u(g) < u(a) {
		j = g
		goto c
	}
	s = base.I32_rem_u_s(g, a)
	j = s
	goto c
}
func Fn57479(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, k, q, h, r, l, n, f, g, s, j, t, o, e i
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if a == c {
		e = c
		goto a
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = base.I32_popcnt(a)
	if 1 < u(k) {
		goto d
	}
	h = (a + -1) & d
b:
	r = *I(p.Add(b, u(l0)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(r+h<<2)), 0, 4)))
	if l == 0 {
		e = c
		goto a
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		e = c
		goto a
	}
	f = n
e:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == d {
		goto f
	}
	if 1 < u(k) {
		goto g
	}
	j = g & (a + -1)
c:
	if j != h {
		e = c
		goto a
	}
h:
	o = *I(p.Add(b, u(f)))
	if o != 0 {
		f = o
		goto e
	}
	e = c
a:
	return e
d:
	if u(d) < u(a) {
		h = d
		goto b
	}
	q = base.I32_rem_u_s(d, a)
	h = q
	goto b
f:
	t = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	if t != d {
		goto h
	}
	e = f
	goto a
g:
	if u(g) < u(a) {
		j = g
		goto c
	}
	s = base.I32_rem_u_s(g, a)
	j = s
	goto c
}
func Fn57561(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, h, j, k, l, n, o, q, r, s, t, w, x i
	var d, y i
	_ = l
	e = m.G0
	c = e - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1104, 4))) = 56456
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 0
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1128, 1))))
	*B(p.Add(a, v(u(c))+12)) = b(f)
	g = *I(p.Add(a, v(u(l0))+1096))
	if g != 0 {
		goto d
	}
	h = i(*B(p.Add(a, v(u(l0))+1089)))
	if h != 1 {
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+1100))
	if j != 2 {
		goto b
	}
d:
	Fn57562(m, c+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
e:
	w = i(*B(p.Add(a, v(u(l0))+1090)))
	if w != 1 {
		goto c
	}
	x = *I(p.Add(a, v(u(l0))+1092))
	Fn57557(m, 18416520, x)
	a = m.M
	d = 0
	*I(p.Add(a, v(u(l0))+1092)) = d
	*B(p.Add(a, v(u(l0))+1090)) = b(d)
	y = *I(p.Add(a, v(u(l0))+1100))
	if y != 2 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+1100)) = 0
c:
	m.G0 = c + 32
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c + 31
	l = Fn57563(m, l0, c+24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+20)) = 1
	o = *I(p.Add(a, v(u(c))+16))
	Fn53192(m, o+544)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(c))+16))
	Fn53192(m, r)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *I(p.Add(a, v(u(c))+16))
		*I(p.Add(a, base.MemoryEA(m, v(u(t)), 1104, 4))) = 34676
		*I(p.Add(a, v(u(c))+16)) = 0
		goto e
	}
a:
	return
}
func Fn57880(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, h, k, l, d, e, b, n, f, o, q, r, s i
	var t j
	_ = q
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	t = j(*U(p.Add(a, v(u(c))+28)))
	if v(base.I64_extend_i32_u(g)+112) <= v(t) {
		d = c
		e = g
		goto a
	}
	h = Fn59052(m, l1, 108)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	d = h
	e = l
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + 112
	b = d + e
	base.MemoryFill(m, b, i(0), i(108))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 8476583
	*I(p.Add(a, v(u(b))+4)) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = l2
	*I(p.Add(a, v(u(b))+48)) = 3
	*I(p.Add(a, u(b))) = 9
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, v(u(b))+44)) = n
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	*I(p.Add(a, v(u(b))+76)) = f
	if f == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 4))) = b
c:
	*I(p.Add(a, v(u(l0))+64)) = b
	o = *I(p.Add(a, v(u(l0))+60))
	if o != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+60)) = b
d:
	q = 68
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(68), 4)))))
	s = r + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(68), 4))), u(s))
	return b
b:
	return 0
}
func Fn57912(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, q, r, e, f, d, g, s, h, l, n, t, c, w, x i
	var y, z, A, C i
	var D j
	_ = A
	o = m.G0
	b = o - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 599
	*I(p.Add(a, v(u(b))+8)) = 338297
	D = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = D
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Fn52839(m, q+440, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if f == e {
		n = e
		goto b
	}
	d = f
	g = 0
c:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 1))))
	h = g + (s ^ 1)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	if l != 0 {
		d = l
		g = h
		goto c
	}
	n = h
b:
	t = 0
	c = *I(p.Add(a, k[62]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(440), 4))), u(t))
	w = base.AtomicLoad32_8u(m, c, i(468))
	if w != 1 {
		goto d
	}
	x = 0
	base.AtomicStore32_8(m, c, i(468), x)
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 444, 4)))
	Fn57688(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	C = *I(p.Add(a, k[56]))
	*I(p.Add(a, k[56])) = C + 1
d:
	m.G0 = b + 16
	return n
a:
	return 0
}
func Fn57951(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, n, b, o, q, f, r, g, s, h, t, w, c, k, x, d i
	var l, y i
	var z j
	e = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 1857
	*I(p.Add(a, v(u(b))+20)) = 518078
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = e
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	z = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = z
	f = Fn59087(m, o, q, e, -1, b+8, b+28)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if -1 < s {
		goto b
	}
	h = -5
c:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+h)), 0, 1))))
	Fn57950(m, l0, g, t&240, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(b))+28))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	Fn59059(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	d = k
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn59057(m, c, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l != 0 {
		d = l
		goto e
	}
d:
	m.G0 = b + 32
	return l0
a:
	return 0
b:
	h = -6
	goto c
}
func Fn58101(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, w, l, n, o, c, q, e, x, y, z, d, A, C, r, f i
	var s, g, h, D, k i
	var E j
	_ = E
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 1))) = b(t)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = w + 1
	*I(p.Add(a, u(l1))) = l
	if 15 < u(l) {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	o = l0 + 192
	if n == o {
		goto a
	}
	c = n
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 320, 4)))
	if x == 0 {
		d = e
		goto e
	}
	E = Fn54763(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, v(u(q))+20))
	d = z
e:
	if d == l0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4)))
	if A == 0 {
		goto c
	}
	Fn58101(m, d, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
c:
	r = *I(p.Add(a, v(u(c))+4))
	if r == 0 {
		goto f
	}
	f = r
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if s != 0 {
		f = s
		goto g
	}
	k = f
h:
	if k != o {
		c = k
		goto d
	}
a:
	return
b:
	return
f:
	g = c
i:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if g != D {
		g = h
		goto i
	}
	k = h
	goto h
}
func Fn58334(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, l, g, h, n, j, o, q, d, r, s, t, w, x i
	var k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	if e != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4))) = 0
a:
	*I(p.Add(a, v(u(l0))+196)) = e + 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	if f == 0 {
		goto b
	}
	c = f
c:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 1))))
	if l != 1 {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	if g != 0 {
		j = g
		goto e
	}
	h = Fn9060(m, 1, 192)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	*I(p.Add(a, v(u(c))+88)) = h
	j = h
e:
	o = 0
	*B(p.Add(a, v(u(c))+16)) = b(o)
	q = *I(p.Add(a, v(u(c))+20))
	d = j + e*12
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(c))+20)) = r
	s = *I(p.Add(a, v(u(c))+12))
	t = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(c))+12)) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	x = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(d))+8)) = x
	*I(p.Add(a, v(u(c))+32)) = w
	*I(p.Add(a, v(u(d))+4)) = q
	*I(p.Add(a, u(d))) = s
d:
	k = *I(p.Add(a, v(u(c))+48))
	if k != 0 {
		c = k
		goto c
	}
b:
	return
f:
	return
}
func Fn58422(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, h, k, q, r, e, f, c, l, b, s, n, g, t, w, x i
	var y, o j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	y = j(*U(p.Add(a, v(u(d))+28)))
	if v(base.I64_extend_i32_u(h)+144) <= v(y) {
		e = d
		f = h
		goto b
	}
	k = Fn59052(m, l0, 140)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	e = k
	f = r
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4))) = f + 144
	c = e + f
	base.MemoryFill(m, c+4, i(0), i(136))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = 2
	*I(p.Add(a, u(c))) = 4
	l = 0
	b = Fn59055(m, l, 128, l)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	n = b + 16
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = o
	g = b + 24
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	*I(p.Add(a, u(n))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	x = w + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(x))
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = 1579975
	*I(p.Add(a, v(u(c))+116)) = b
	return c
a:
	return 0
}
func Fn58593(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, j, c, k, d, f, l, n, o, g, h, q, r, s, t, w i
	e = l0 + 12
	Fn53125(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if k == 0 {
		goto c
	}
	d = 0
	*I(p.Add(a, u(c))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 0
	*B(p.Add(a, v(u(c))+20)) = b(d)
	f = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = l
	n = *I(p.Add(a, v(u(l0))+8))
	o = base.I32_div_s(f-n, i(48))
	*I(p.Add(a, v(u(l0))+64)) = o
	g = *I(p.Add(a, u(l0)))
	if g == d {
		goto d
	}
	h = g + -1
	*I(p.Add(a, u(l0))) = h
	if h != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+60))
	r = *I(p.Add(a, v(u(l0))+4))
	if u(q) <= u(i(u(r)>>1)) {
		goto b
	}
	*J(p.Add(a, v(u(l0))+60)) = -4294967296
b:
	Fn53127(m, e)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*I(p.Add(a, u(l1))) = 0
		return
	}
a:
	return
d:
	Fn58989(m, 1084182, 507439, 261)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 205077, 507439, 250)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58991(m *base.Module, l0 int64) int64 {
	var e, f, b, g, c, n, h, a, i, s, k, o, l j
	var q, r d
	e = l0 + 100
	f = 1
c:
	b = f << 1
	if v(b) < v(e) {
		f = b
		goto c
	}
	q = base.F64_convert_i64_u(e)
	if base.F64_gt(base.F64_mul(base.F64_convert_i64_u(f), d(1.05)), q) != 0 {
		goto d
	}
	g = e
e:
	r = base.F64_convert_i64_u(g)
	if base.F64_lt(base.F64_mul(base.F64_convert_i64_u(b), d(0.95)), r) != 0 {
		goto f
	}
	c = g
g:
	if v(b+-20) < v(c) {
		goto h
	}
	n = c
i:
	h = base.I64_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i64_u(n), d(1.0132677)))
	if v(h) < 4 {
		l = h
		goto a
	}
	a = h
j:
	i = 2
k:
	s = base.I64_rem_u_s(a, i)
	if s == 0 {
		goto l
	}
	k = i + 1
	if v(a) < v(k*k) {
		l = a
		goto a
	}
	i = k
	goto k
a:
	return l
d:
	g = base.I64_trunc_sat_f64_u(base.F64_mul(q, d(1.0412321)))
	goto e
f:
	c = base.I64_trunc_sat_f64_u(base.F64_mul(r, d(1.1131347)))
	goto g
h:
	n = c + 30
	goto i
b:
	l = 0
	goto a
l:
	o = a + 1
	if 3 < v(o) {
		a = o
		goto j
	}
	goto b
	goto b
}
func Fn59237(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var f, g, a, e, h, k, l, n, o, q, r, s i
	var d, t j
	_, _, _ = k, o, r
	f = 0
	g = m.G0
	a = g - 160
	m.G0 = a
	d = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a+40)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+48)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+56)), 0, 8))) = 4785074604081152
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 32, 8))) = d
	*B(p.Add(c, v(u(a))+28)) = b(f)
	*J(p.Add(c, v(u(a))+20)) = 4294967321
	*I(p.Add(c, v(u(a))+16)) = a + 60
	*I(p.Add(c, v(u(a))+12)) = 11514844
	*I(p.Add(c, v(u(a))+8)) = 11514704
	e = Fn60317(m, a+8, 8192, l1, l2)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn60269(m, l0, e)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	r = Fn60245(m, e)
	c = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.G0 = a + 160
	return
a:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	o = Fn60245(m, a+8)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
b:
	return
}
func Fn59312(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, g, n, c, d, j, o, b, e, q, k, f, r, s i
	if l1 == 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if 0 < l {
		goto a
	}
	if -1 < l1 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+20)) = 1
	return
e:
	s = d + l1
	*H(p.Add(a, u(c))) = h(s)
	return
a:
	return
d:
	g = *I(p.Add(a, v(u(l0))+8))
	if g < 1 {
		b = l1
		goto b
	}
	n = *I(p.Add(a, u(l0)))
	c = n + g<<1 + -2
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	if 4094 < u(d) {
		b = l1
		goto b
	}
	j = (4095 - d) & 65535
	if u(l1) <= u(j) {
		goto e
	}
	o = 4095
	*H(p.Add(a, u(c))) = h(o)
	b = l1 - j
b:
	if 4096 <= u(b) {
		goto f
	}
	f = b
g:
	if f == 0 {
		goto a
	}
	Fn59313(m, l0, f+-1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	goto a
f:
	e = b
h:
	Fn59313(m, l0, 4095)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	k = e + -4096
	if 8191 < u(e) {
		e = k
		goto h
	}
	f = k
	goto g
c:
	return
}
func Fn59467(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, c, l, n, o, q, r, d, e, f i
	var s, t j
	g = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
		goto a
	}
	if b == 11206224 {
		goto a
	}
	h = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if c == h {
		goto b
	}
	l = *I(p.Add(a, k[63]))
	m.T0[c].(func(*base.Module, i, i))(m, l, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
a:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l0))) = s
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = r
	d = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l0))+12)) = d
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = t
	if d == 0 {
		goto d
	}
	e = 0
	*I(p.Add(a, v(u(l1))+24)) = e
	*I(p.Add(a, v(u(l1))+12)) = e
	f = 9359917
	*I(p.Add(a, u(l1))) = f
	*I(p.Add(a, v(u(l1))+4)) = f
d:
	return l0
b:
	Fn9058(m, b)
	a = m.M
	goto a
c:
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
}
func Fn59628(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, P, s, g, Q, h, t, w, R, S, x, U, y, j, V, n i
	var c, W, z, A, d, C, X, D, E, o, F, G, k, Y, q, e i
	var Z, J, K, f, L, aa, N, O, r, ab i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	s = i(*T(p.Add(a, v(u(l))+4)))
	g = Fn60357(m, l, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = g
	if g != 0 {
		if s < 0 {
			h = P
		} else {
			h = s >> 5
		}
		t = g + h<<1
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = t
		w = *I(p.Add(a, v(u(l0))+4))
		R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
		S = i(*H(p.Add(a, v(u(w))+4)))
		*I(p.Add(a, v(u(l0))+12)) = g
		if S&2 != 0 {
			x = 29
		} else {
			x = R
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = x - h
		if h != 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = t
			y = 0
			j = *I(p.Add(a, v(u(l0))+28))
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = j
			V = *I(p.Add(a, v(u(l0))+12))
			if u(j) <= u(V) {
				o = y
			} else {
				n = j + -2
				*I(p.Add(a, v(u(l0))+28)) = n
				c = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
				if c&64512 != 56320 {
					d = c
				} else {
					W = *I(p.Add(a, v(u(l0))+8))
					if u(n) <= u(W) {
						d = c
					} else {
						z = j + -4
						A = i(*H(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 2))))
						if A&64512 != 55296 {
							d = c
						} else {
							*I(p.Add(a, v(u(l0))+28)) = z
							d = c + A<<10 + -56613888
						}
					}
				}
				C = *I(p.Add(a, u(l0)))
				X = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 6, 2))))
				if u(d) < u(X) {
					o = y
				} else {
					D = Fn59630(m, C, d)
					a = m.M
					if 64511 < u(D) {
						E = i(u(D) >> 1)
					} else {
						E = 0
					}
					o = E
				}
			}
			F = o & 255
			*B(p.Add(a, v(u(l0))+24)) = b(F)
			if u(F) < 2 {
			} else {
				for {
					G = 0
					k = *I(p.Add(a, v(u(l0))+28))
					*I(p.Add(a, v(u(l0))+32)) = k
					Y = *I(p.Add(a, v(u(l0))+12))
					if u(k) <= u(Y) {
						r = G
					} else {
						q = k + -2
						*I(p.Add(a, v(u(l0))+28)) = q
						e = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
						if e&64512 != 56320 {
							f = e
						} else {
							Z = *I(p.Add(a, v(u(l0))+8))
							if u(q) <= u(Z) {
								f = e
							} else {
								J = k + -4
								K = i(*H(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 2))))
								if K&64512 != 55296 {
									f = e
								} else {
									*I(p.Add(a, v(u(l0))+28)) = J
									f = e + K<<10 + -56613888
								}
							}
						}
						L = *I(p.Add(a, u(l0)))
						aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(L)), 6, 2))))
						if u(f) < u(aa) {
							r = G
						} else {
							N = Fn59630(m, L, f)
							a = m.M
							if 64511 < u(N) {
								O = i(u(N) >> 1)
							} else {
								O = 0
							}
							r = O
						}
					}
					if 1 < u(r&255) {
						continue
					}
					break
					break
				}
			}
			ab = *I(p.Add(a, v(u(l0))+32))
			*I(p.Add(a, v(u(l0))+12)) = ab
			return 1
		}
		U = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(U)
		return 1
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 7
	return 0
}
func Fn59908(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, h, j, k, b, d, e, f i
	if 55295 < u(l0) {
		if 65535 < u(l0) {
			if 1114111 < u(l0) {
				b = 4876
			} else {
				j = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11360000, 2))))
				k = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+j<<1)), 11355840, 2))))
				b = k<<2 + l0&31
			}
		} else {
			if u(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			h = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+i(u(l0)>>4)&268435454)), 11355840, 2))))
			b = h<<2 + l0&31
		}
	} else {
		g = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11355840, 2))))
		b = g<<2 + l0&31
	}
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(b<<1)), 11355840, 2))))
	e = -1
	if u(d) < 704 {
		f = i(u(d)>>6) + e
	} else {
		f = e
	}
	return f
}
func Fn60039(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, e, l, f, n, o, g, q, c, r, s, t, w, x, y i
	var h, j, z, A, B, d i
	k = m.G0
	b = k - 16
	m.G0 = b
	e = Fn60033(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if f < n {
		d = f
		goto b
	}
	o = Fn9478(m, l0)
	a = m.M
	g = Fn9485(m, l0, 47, o+1)
	a = m.M
	Fn60173(m, 18526348)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
	c = l0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(b))+4)) = c
	s = m.T0[r].(func(*base.Module, i) i)(m, b+4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, u(b))) = w
	x = Fn60056(m, e, b, s)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	j = 0
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(18526372), 4)))))
	Fn8040(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if h == 0 {
		d = j
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	d = B
b:
	m.G0 = b + 16
	return d
a:
	return 0
c:
	c = g + 1
	goto d
}
func Fn60163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, w, x, c, y, N, b, h, O, P, k, l, z, A, Q, d i
	var B, C, D, R, e, E, S, n, F, f, o, q, G, r, T, U i
	var H, J, s, K, L, g, V i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	w = l2 - t
	x = -1
	if x < w {
		goto c
	}
	c = x
d:
	y = l3 - t
	if y <= c {
		goto e
	}
	N = *I(p.Add(a, u(l0)))
	b = c + 1
	h = c<<2 + l1 + 8
f:
	O = *I(p.Add(a, v(u(l0))+20))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b<<2)), 0, 4)))
	k = b + 1
	l = h
	z = P
	A = k
g:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	d = z*37 + Q
	B = A + 1
	if B < O+b {
		l = l + 4
		z = d
		A = B
		goto g
	}
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, v(u(l0))+8))
	R = base.I32_rem_u_s(d, D+-1)
	e = R + 1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C+e<<2)), 0, 4)))
	if E != 0 {
		goto h
	}
	L = e
i:
	g = L ^ -1
b:
	if -1 < g {
		goto j
	}
	V = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(N+(g^-1)<<2)), 0, 4))) = i(j(d<<(uint(V)%32)) | j(k))
j:
	if b < y {
		b = k
		h = h + 4
		goto f
	}
e:
	return
c:
	c = w
	goto d
h:
	S = *I(p.Add(a, v(u(l0))+12))
	n = *I(p.Add(a, v(u(l0))+20))
	F = *I(p.Add(a, v(u(l0))+16))
	f = e
	o = E
k:
	if o&(F^-1) != d<<(uint(S)%32) {
		goto a
	}
	if n < 1 {
		goto l
	}
	q = l1 + b<<2
	G = n + 1
	r = l1 + -4 + o&F<<2
m:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if T != U {
		goto a
	}
	H = 4
	J = G + -1
	if J <= 1 {
		g = f
		goto b
	}
	q = q + H
	G = J
	r = r + H
	goto m
n:
	L = s
	goto i
a:
	s = base.I32_rem_s(f+e, D)
	K = *I(p.Add(a, base.MemoryEA(m, v(u(C+s<<2)), 0, 4)))
	if K != 0 {
		f = s
		o = K
		goto k
	}
	goto n
l:
	if n == 0 {
		g = f
		goto b
	}
	goto a
	goto a
}
func Fn60400(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, h, j, e, l, n, f, o, c, g i
	b = 0
	if l0 < b {
		c = b
		goto a
	}
	if 75 < u(l0) {
		goto b
	}
	d = l0 * 12
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 11515204, 4)))
	if h == 0 {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[64]))), 0, 4)))
		return j
	}
c:
	return 2
d:
	if l0&2147483646 == 28672 {
		goto e
	}
	g = 0
f:
	return g
a:
	return c
b:
	if u(l0) < 4096 {
		c = b
		goto a
	}
	if 4122 < u(l0) {
		goto g
	}
	e = l0 * 20
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[65]))), 0, 4)))
	if l != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[66]))), 0, 4)))
	return n
g:
	if !(16383 < u(l0)) {
		return base.B2i32(l0&12287 == 8192)
	}
	if 16397 < u(l0) {
		goto d
	}
	f = l0 + -16384
	if 13 <= u(f) {
		c = b
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 11516904, 4)))
	c = o
	goto a
e:
	g = 2
	goto f
}
func Fn60705(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, w, d, x, g, h, j, y, e, l, n, o, q, z, f, r i
	var A, s, C, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11535768
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12872, 1))))
	if t == 0 {
	} else {
		w = *I(p.Add(a, v(u(l0))+v(k[67])))
		Fn9058(m, w)
		a = m.M
	}
	d = *I(p.Add(a, v(u(l0))+v(k[68])))
	if d == 0 {
	} else {
		x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		Fn9058(m, x)
		a = m.M
		Fn9018(m, d, 32)
		a = m.M
	}
	c = l0 + i(k[69])
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == 0 {
	} else {
		h = 0
		*I(p.Add(a, u(c))) = h
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = h
		j = 18399584
		*I(p.Add(a, v(u(c))+8)) = j
		*I(p.Add(a, v(u(c))+4)) = j
		y = *I(p.Add(a, v(u(c))+16))
		*I(p.Add(a, v(u(c))+12)) = y
		e = g
		for {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			Fn9058(m, e)
			a = m.M
			if l != 0 {
				e = l
				continue
			}
			break
			break
		}
	}
	n = *I(p.Add(a, u(c)))
	if n == 0 {
	} else {
		o = 0
		*I(p.Add(a, u(c))) = o
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = o
		q = 18399584
		*I(p.Add(a, v(u(c))+8)) = q
		*I(p.Add(a, v(u(c))+4)) = q
		z = *I(p.Add(a, v(u(c))+16))
		*I(p.Add(a, v(u(c))+12)) = z
		f = n
		for {
			r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			Fn9058(m, f)
			a = m.M
			if r != 0 {
				f = r
				continue
			}
			break
			break
		}
	}
	A = i(*B(p.Add(a, v(u(l0))+v(k[70]))))
	if A != 1 {
	} else {
		s = 0
		*I(p.Add(a, v(u(l0))+v(k[71]))) = s
		*B(p.Add(a, v(u(l0))+v(k[70]))) = b(s)
		C = *I(p.Add(a, v(u(l0))+v(k[72])))
		Fn9058(m, C)
		a = m.M
		*J(p.Add(a, v(u(l0))+v(k[72]))) = 0
	}
	*I(p.Add(a, u(l0))) = 9958364
	return l0
}
func Fn60978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) {
	a := m.M
	var A, l, n, f, g, h, o, q, k, r, s i
	var t, w, C, b, x, c, d, D, e, y, z j
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 7, 1))))
	if A&4 != 0 {
		n = 1
		goto b
	}
	l = i(*H(p.Add(a, v(u(l0))+4)))
	if l == 0 {
		goto c
	}
	n = l
b:
	f = l3
	g = l1
	h = l2
	o = n
	t = 0
	w = l4
d:
	C = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	b = C + t
	if l3 != 0 {
		goto e
	}
	c = w
	d = b + 1
f:
	q = 1
	if d == 0 {
		k = q
		goto a
	}
	if b == 0 {
		e = c
		goto g
	}
	D = base.I64_div_u_s(c+j(v(d)>>1), d)
	e = D
g:
	if e == 0 {
		k = q
		goto a
	}
	y = 4294967295
	if v(e) < v(y) {
		goto h
	}
	z = y
i:
	k = base.I32_wrap_i64(z)
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = k
	r = 8
	s = o + -1
	if s != 0 {
		f = f + r
		g = g + 4
		h = h + r
		o = s
		t = b
		w = c
		goto d
	}
c:
	return
e:
	x = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	c = x
	d = b - l4 + x + 1
	goto f
h:
	z = e
	goto i
}
func Fn61079(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, d, c, f, e, l, n, g, o, q, r, h, s, t, w, x i
	var j i
	k = m.G0
	d = k - 16
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 598, 1))))
	e = i(*B(p.Add(a, v(u(c))+200)))
	if e&1 == 0 {
		goto b
	}
	if f&1 != 0 {
		goto a
	}
	l = e | 25
	*B(p.Add(a, v(u(c))+200)) = b(l)
c:
	g = 1
	*B(p.Add(a, v(u(c))+598)) = b(g)
	o = *I(p.Add(a, v(u(c))+196))
	*I(p.Add(a, v(u(c))+196)) = o + g
d:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 600, 1))))
	if q != 0 {
		goto a
	}
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(r)
	h = *I(p.Add(a, v(u(c))+196))
	*B(p.Add(a, v(u(d))+14)) = b(h)
	s = i(u(h) >> 8)
	*B(p.Add(a, v(u(d))+13)) = b(s)
	t = *I(p.Add(a, v(u(c))+556))
	w = Fn52217(m, t, d+13, 3, 24, 4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	j = w
f:
	m.G0 = d + 16
	return j
a:
	j = 0
	goto f
b:
	n = e | 25
	*B(p.Add(a, v(u(c))+200)) = b(n)
	if f&1 != 0 {
		goto d
	}
	goto c
e:
	return 0
}
func Fn61604(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, c, j, d, k, e, l, n, o, q, r, s, t i
	var w, x, y i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if f != 1 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		*I(p.Add(a, u(l1))) = g + b
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		*I(p.Add(a, v(u(l1))+4)) = h + c
		j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		*I(p.Add(a, v(u(l1))+8)) = j + d
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		*I(p.Add(a, v(u(l1))+12)) = k + e
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		*I(p.Add(a, v(u(l1))+16)) = l + n
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
		*I(p.Add(a, v(u(l1))+20)) = o + q
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		*I(p.Add(a, v(u(l1))+24)) = r + s
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
		w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
		*I(p.Add(a, v(u(l1))+28)) = t + w
		if u(c) <= u(b) {
		} else {
			x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
			*I(p.Add(a, v(u(l1))+32)) = c - b + x
		}
		if u(e) <= u(d) {
		} else {
			y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
			*I(p.Add(a, v(u(l1))+36)) = e - d + y
		}
	}
	return
}
func Fn61741(m *base.Module) {
	var e u
	a := m.M
	var f, c, s, g, t, w, h, d, x, y, k, l, b, n, o, q i
	var r j
	_ = s
	f = 0
	for {
		e++
		if e&4095 == 0 {
			base.SpinRelax()
		}
		c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f<<2, i(18541796), 4)))))
		if c == 0 {
		} else {
			s = 68
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
			t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
			w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
			h = t + w*576
			if u(h) <= u(g) {
			} else {
				d = g
				for {
					e++
					if e&4095 == 0 {
						base.SpinRelax()
					}
					x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(436), 4)))))
					if x&3 != 2 {
					} else {
						y = 0
						k = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
						if k == y {
						} else {
							l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
							b = l
							for {
								r = 0
								*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = r
								*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = r
								*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = -1
								base.MemoryFill(m, b+24, i(0), i(192))
								n = b + 216
								if u(n) < u(l+k*216) {
									b = n
									continue
								}
								break
								break
							}
						}
					}
					o = d + 576
					if u(o) < u(h) {
						d = o
						continue
					}
					break
					break
				}
			}
		}
		q = f + 1
		if q != 128 {
			f = q
			continue
		}
		break
		break
	}
	return
}
func Fn61808(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, h, k, c, l, f, n, o, q, r, s, t, w i
	var x, e j
	g = m.G0
	d = g - 16
	m.G0 = d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(base.B2i32(4 < h)<<2)), 18543032, 4)))
	c = Fn61809(m, k, d+12, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	if c == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = l0
		x = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
		*J(p.Add(a, v(u(c))+16)) = x
		f = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = f
		e = 0
		*J(p.Add(a, v(u(c))+56)) = e
		*J(p.Add(a, v(u(c))+48)) = -1
		n = i(*B(p.Add(a, v(u(l0))+4)))
		o = i(*B(p.Add(a, v(u(l0))+5)))
		*J(p.Add(a, v(u(c))+32)) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = e
		*B(p.Add(a, v(u(c))+8)) = b(o)
		q = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691392, 1))))
		r = n & q
		*B(p.Add(a, u(c))) = b(r)
		s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
		t = s&-4 + 6
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), u(t))
		w = i(*B(p.Add(a, v(u(l0))+8)))
		if w&1 == f {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4))) = c
		}
	}
	m.G0 = d + 16
	return c
}
func Fn61819(m *base.Module, l0 int32) {
	a := m.M
	var c, o, q, r, s, t, w, x, y, z, A, d, e, f, g, h i
	var j, l, n i
	_ = q
	c = 0
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 437, 1))))
	if o != 1 {
		d = c
		e = c
		f = c
		g = c
		h = c
		j = c
		l = c
		n = c
	} else {
		q = 0
		r = i(*B(p.Add(a, base.MemoryEA(m, 0, 18690752, 1))))
		s = i(*B(p.Add(a, k[73])))
		t = i(*B(p.Add(a, k[74])))
		w = i(*B(p.Add(a, k[75])))
		x = i(*B(p.Add(a, k[76])))
		y = i(*B(p.Add(a, k[77])))
		z = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691328, 1))))
		A = i(*B(p.Add(a, k[78])))
		d = A
		e = z
		f = y
		g = x
		h = w
		j = t
		l = s
		n = r
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 445, 1))) = b(n)
	*B(p.Add(a, v(u(l0))+444)) = b(l)
	*B(p.Add(a, v(u(l0))+443)) = b(j)
	*B(p.Add(a, v(u(l0))+442)) = b(h)
	*B(p.Add(a, v(u(l0))+441)) = b(g)
	*B(p.Add(a, v(u(l0))+440)) = b(f)
	*B(p.Add(a, v(u(l0))+439)) = b(e)
	*B(p.Add(a, v(u(l0))+438)) = b(d)
	return
}
func Fn61875(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, b, d, A, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q, R, S, T, V, W, X, Y, Z, aa, ab, ac, f, l i
	var n, c, e, ad, ae, o, q, g, af, ag, ah, ai, aj, ak, r, s i
	var h, al, am, an, ao, ap, aq, t, ar, as, at, v, au, av, aw, w i
	var ax, ay, az, x, aA, aB, aC, y, z i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = C, E, F, H, J, L, N, P, Q, S, T, W, X, Z, aa, ac
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, au, av
	_, _, _, _ = ax, ay, aA, aB
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	k = l1 + j*36
	if l0 != 0 {
		if j == 0 {
		} else {
			c = l1
			e = l2
			for {
				ad = base.AtomicLoad32_8u(m, c, i(0))
				if ad != 1 {
				} else {
					ae = 1
					base.AtomicStore32_8(m, e, i(0), ae)
					o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4)))))
					q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(8), 4)))))
					if u(q) < u(o) {
						g = q
					} else {
						g = o
					}
					if g == 0 {
					} else {
						af = 4
						ag = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(g)))
						ah = 8
						ai = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(8), 4))), base.Ui32(g)))
						aj = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(g)))
						ak = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(8), 4))), base.Ui32(g)))
					}
					r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
					s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(16), 4)))))
					if u(s) < u(r) {
						h = s
					} else {
						h = r
					}
					if h == 0 {
					} else {
						al = 12
						am = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), base.Ui32(h)))
						an = 16
						ao = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(16), 4))), base.Ui32(h)))
						ap = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), base.Ui32(h)))
						aq = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(16), 4))), base.Ui32(h)))
					}
					t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4)))))
					if t == 0 {
					} else {
						ar = 20
						as = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(20), 4))), base.Ui32(t)))
						at = 0
						atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), u(at))
					}
					v = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(24), 4)))))
					if v == 0 {
					} else {
						au = 24
						av = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(24), 4))), base.Ui32(v)))
						aw = 0
						atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(24), 4))), u(aw))
					}
					w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4)))))
					if w == 0 {
					} else {
						ax = 28
						ay = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(28), 4))), base.Ui32(w)))
						az = 0
						atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4))), u(az))
					}
					x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(32), 4)))))
					if x == 0 {
					} else {
						aA = 32
						aB = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(32), 4))), base.Ui32(x)))
						aC = 0
						atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(32), 4))), u(aC))
					}
				}
				y = 36
				z = c + y
				if u(z) < u(k) {
					c = z
					e = e + y
					continue
				}
				break
				break
			}
		}
	} else {
		if j == 0 {
		} else {
			b = l1
			d = l2
			for {
				A = base.AtomicLoad32_8u(m, b, i(0))
				if A != 1 {
				} else {
					B = 1
					base.AtomicStore32_8(m, d, i(0), B)
					C = 4
					D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4)))))
					E = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(D)))
					F = 8
					G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(8), 4)))))
					H = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4))), base.Ui32(G)))
					J = 12
					K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4)))))
					L = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), base.Ui32(K)))
					N = 16
					O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(16), 4)))))
					P = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(16), 4))), base.Ui32(O)))
					Q = 20
					R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(20), 4)))))
					S = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(20), 4))), base.Ui32(R)))
					T = 24
					V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(24), 4)))))
					W = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(24), 4))), base.Ui32(V)))
					X = 28
					Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(28), 4)))))
					Z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(28), 4))), base.Ui32(Y)))
					aa = 32
					ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(32), 4)))))
					ac = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(32), 4))), base.Ui32(ab)))
				}
				f = 0
				base.AtomicStore32_8(m, b, f, f)
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+4, i(0), 4))), u(f))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+8, i(0), 4))), u(f))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+12, i(0), 4))), u(f))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+16, i(0), 4))), u(f))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+20, i(0), 4))), u(f))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+24, i(0), 4))), u(f))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+28, i(0), 4))), u(f))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+32, i(0), 4))), u(f))
				l = 36
				n = b + l
				if u(n) < u(k) {
					b = n
					d = d + l
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn62238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var b u
	a := m.M
	var J, c, n, K, o, q, r, g, h, s, d, L, e, N, O, t i
	var w, x, P, Q, y, j, f, R, S, z, A, B, C, T, D, k i
	var E, V, F, G, l, H i
	_ = N
	J = m.G0
	c = J - 16
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 1 < u(n) {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	o = c + 12
	q = n
	r = K
d:
	b++
	if b&2047 == 0 {
		base.SpinRelax()
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = r
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0+q<<2)), 0, 4)))
	*I(p.Add(a, v(u(c))+8)) = g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if 1048575 < u(h) {
		goto b
	}
	s = h & 1023
	d = i(u(h) >> 10)
e:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	L = 0
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g+148+d<<2, i(0), 4)))))
	if e == L {
		goto b
	}
	N = 68
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	t = 72
	w = s * t
	x = O + w
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	y = P + Q*t
	if u(y) <= u(x) {
		goto c
	}
	j = w
	f = x
f:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f+4, i(0), 4)))))
	if R&3 != 2 {
		goto g
	}
	S = base.I32_div_s(j, i(72))
	z = S + d<<10
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = z
	D = z + 1
	k = f
h:
	*I(p.Add(a, u(o))) = D
	E = *I(p.Add(a, u(l1)))
	if k == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = E
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l2))) = V + 1
	H = k
j:
	m.G0 = c + 16
	return H
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 2
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l
	H = l
	goto j
b:
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(8), 4)))))
	D = T
	k = 0
	goto h
c:
	C = d + 1
	if C != 1024 {
		s = 0
		d = C
		goto e
	}
	goto b
g:
	A = 72
	B = f + A
	if u(B) < u(y) {
		j = j + A
		f = B
		goto f
	}
	goto c
i:
	*I(p.Add(a, u(l1))) = E + 1
	F = 0
	*I(p.Add(a, u(l2))) = F
	G = *I(p.Add(a, u(l1)))
	if u(G) < 2 {
		q = G
		r = F
		goto d
	}
	goto a
	goto a
}
func Fn62448(m *base.Module, l0 int32) int32 {
	var b u
	a := m.M
	var aa, c, x, y, z, d, A, l, B, e, ab, f, ac, ad, C, D i
	var E, ae, af, F, n, g, ag, ah, G, H, J, K, ai, L, o, q i
	var N, aj, ak, al, am, an, ao, ap, aq, ar, O, r, P, h, as, j i
	var at, au, Q, R, S, av, aw, T, s, k, ax, ay, V, W, X, Y i
	var az, Z, t, w i
	_, _ = ac, at
	aa = m.G0
	c = aa - 16
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(l0))+20)) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = x
	y = 18540956
	*I(p.Add(a, v(u(c))+8)) = y
	z = 137
	d = c + 12
	A = l0 + 20
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if 16383 < u(l) {
		goto a
	}
	B = l & 127
	e = i(u(l) >> 7)
h:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	ab = 0
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18541104+e<<2, i(0), 4)))))
	if f == ab {
		goto a
	}
	ac = 68
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	C = 896
	D = B * C
	E = ad + D
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	F = ae + af*C
	if u(F) <= u(E) {
		goto d
	}
	n = D
	g = E
i:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g+436, i(0), 4)))))
	if ag&3 != 2 {
		goto j
	}
	ah = base.I32_div_s(n, i(896))
	G = ah + e<<7
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = G
	L = G + 1
	o = g
k:
	*I(p.Add(a, u(d))) = L
	if o == 0 {
		w = z
		goto e
	}
	q = o
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	al = m.T0[ak].(func(*base.Module, i, i) i)(m, N, q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto f
	}
	if al == 0 {
		goto g
	}
	an = *I(p.Add(a, u(l0)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 68, 4)))
	ap = m.T0[ao].(func(*base.Module, i, i) i)(m, l0, q)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto f
	}
	if ap != 0 {
		goto g
	}
	ar = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+24)) = ar + 1
	w = 0
e:
	m.G0 = c + 16
	return w
a:
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(8), 4)))))
	L = ai
	o = 0
	goto k
d:
	K = e + 1
	if K != 128 {
		B = 0
		e = K
		goto h
	}
	goto a
j:
	H = 896
	J = g + H
	if u(J) < u(F) {
		n = n + H
		g = J
		goto i
	}
	goto d
m:
	w = z
	goto e
g:
	O = *I(p.Add(a, v(u(c))+8))
	r = *I(p.Add(a, u(d)))
	if 16383 < u(r) {
		goto b
	}
	P = r & 127
	h = i(u(r) >> 7)
n:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	as = 0
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O+148+h<<2, i(0), 4)))))
	if j == as {
		goto b
	}
	at = 68
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	Q = 896
	R = P * Q
	S = au + R
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(72), 4)))))
	T = av + aw*Q
	if u(T) <= u(S) {
		goto c
	}
	s = R
	k = S
o:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k+436, i(0), 4)))))
	if ax&3 != 2 {
		goto p
	}
	ay = base.I32_div_s(s, i(896))
	V = ay + h<<7
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = V
	Z = V + 1
	t = k
q:
	*I(p.Add(a, u(d))) = Z
	if t != 0 {
		q = t
		goto l
	}
	goto m
f:
	return 0
b:
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O, i(8), 4)))))
	Z = az
	t = 0
	goto q
c:
	Y = h + 1
	if Y != 128 {
		P = 0
		h = Y
		goto n
	}
	goto b
p:
	W = 896
	X = k + W
	if u(X) < u(T) {
		s = s + W
		k = X
		goto o
	}
	goto c
	goto c
}
func Fn62669(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, l, n, e, f, o, c, q i
	var d, r, s, t, w j
	_ = g
	g = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l1
	*I(p.Add(a, u(b))) = 11545228
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = d
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18700820, 4)))
	*I(p.Add(a, v(u(b))+4)) = l
	n = *I(p.Add(a, k[79]))
	if u(n) <= u(l1) {
		goto a
	}
	e = 1
	f = 0
	Fn62230(m, e, f, e, e, f, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
c:
	r = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l1
	s = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	*J(p.Add(a, v(u(l0))+32)) = s
	t = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = t
	w = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = w
	m.G0 = b + 48
	return
a:
	c = 0
	Fn62230(m, c, c, c, c, c, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto c
	}
b:
	return
}
func Fn62791(m *base.Module, l0 int32) int32 {
	var g u
	a := m.M
	var h, l, b, n, o, e, q, r, c, s, f, t, w, x, y, z i
	var d, A i
	var B j
	_ = q
	h = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18666888, 4)))
	if l == h {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 7568, 4)))
	*I(p.Add(a, v(u(l0))+v(k[80]))) = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 7572, 4)))
	*I(p.Add(a, v(u(l0))+v(k[81]))) = n
	o = *I(p.Add(a, k[82]))
	if u(o) <= u(b) {
		goto a
	}
	e = b
c:
	g++
	if g&8191 == 0 {
		base.SpinRelax()
	}
	q = 0
	r = *I(p.Add(a, k[83]))
	c = r + e*4160
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if s&3 != 2 {
		goto b
	}
	B = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 544, 8)))
	if B == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+v(k[81])))
	if 449 < u(f) {
		goto b
	}
	Fn62792(m, l0, c, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	w = *I(p.Add(a, v(u(l0))+v(k[80])))
	*I(p.Add(a, v(u(l0))+v(k[84]))) = w
	x = *I(p.Add(a, v(u(l0))+v(k[81])))
	*I(p.Add(a, v(u(l0))+v(k[85]))) = x + 1
	return 0
a:
	return 137
b:
	y = 0
	*I(p.Add(a, v(u(l0))+v(k[81]))) = y
	z = *I(p.Add(a, v(u(l0))+v(k[80])))
	d = z + 1
	*I(p.Add(a, v(u(l0))+v(k[80]))) = d
	A = *I(p.Add(a, k[82]))
	if u(d) < u(A) {
		e = d
		goto c
	}
	goto a
d:
	return 0
}
func Fn63359(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, r, s, t, w, d, e, f, x, y, z, A, C, D, E, F i
	var g, G, H, J, K, h, j, k, L, N, O, P, Q, R, S, T i
	var l, U, V, W, X, Y, n, o, q, Z, aa, ab, ac, ad, ae, af i
	var ag i
	_, _, _ = t, J, X
	switch l1 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
e:
	return
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4)))
	if l == 0 {
		goto f
	}
	U = *I(p.Add(a, v(u(l0))+268))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 24, 4)))
	X = m.T0[W].(func(*base.Module, i, i, i, i) i)(m, l2, U, l, 16044356)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	if g == 0 {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 4)))
	J = m.T0[H].(func(*base.Module, i, i, i, i) i)(m, l2, l0+196, g, 16044356)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	if c == 0 {
		goto h
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i, i) i)(m, l2, l0, c, 16044356)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
h:
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if e == d {
		goto i
	}
	f = e + d
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))))
	z = x | y
	*B(p.Add(a, u(f))) = b(z)
j:
	return
a:
	return
i:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if A != 1 {
		goto k
	}
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 17, 1))) = b(C)
	D = m.G1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+384)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = F
k:
	goto j
g:
	h = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if j == h {
		goto l
	}
	k = j + h
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))))
	O = L | N
	*B(p.Add(a, u(k))) = b(O)
m:
	return
l:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if P != 1 {
		goto n
	}
	Q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 17, 1))) = b(Q)
	R = m.G1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+384)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = T
n:
	goto m
f:
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if o == n {
		goto o
	}
	q = o + n
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))))
	ab = Z | aa
	*B(p.Add(a, u(q))) = b(ab)
p:
	goto e
o:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if ac != 1 {
		goto q
	}
	ad = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 17, 1))) = b(ad)
	ae = m.G1
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+384)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = ag
q:
	goto p
}
func Fn63363(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, c, d, f, g, h, j, k, l, n, o, q, r, s, t i
	var w, x, y, z i
	_, _, _ = k, r, y
	switch l1 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
e:
	return
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i, i) i)(m, l2, l0+200, t, 16044356)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i, i) i)(m, l2, l0+4, n, 16044356)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
b:
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	b = 11561752
f:
	c = b + 12
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 1))))
	if d == 0 {
		goto g
	}
	if d != e&255 {
		b = c
		goto f
	}
g:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	k = m.T0[j].(func(*base.Module, i, i, i, i) i)(m, l2, f, g, 16044356)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
}
func Fn63445(m *base.Module, l0 int32) int32 {
	var b u
	a := m.M
	var aa, c, x, y, z, d, A, l, B, e, ab, f, ac, ad, C, D i
	var E, ae, af, F, n, g, ag, ah, G, H, J, K, ai, L, o, q i
	var N, aj, ak, al, am, an, ao, ap, aq, ar, O, r, P, h, as, j i
	var at, au, Q, R, S, av, aw, T, s, k, ax, ay, V, W, X, Y i
	var az, Z, t, w i
	_, _ = ac, at
	aa = m.G0
	c = aa - 16
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(l0))+20)) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = x
	y = 18542340
	*I(p.Add(a, v(u(c))+8)) = y
	z = 137
	d = c + 12
	A = l0 + 20
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if 16383 < u(l) {
		goto a
	}
	B = l & 127
	e = i(u(l) >> 7)
h:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	ab = 0
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18542488+e<<2, i(0), 4)))))
	if f == ab {
		goto a
	}
	ac = 68
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	C = 768
	D = B * C
	E = ad + D
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	F = ae + af*C
	if u(F) <= u(E) {
		goto d
	}
	n = D
	g = E
i:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g+436, i(0), 4)))))
	if ag&3 != 2 {
		goto j
	}
	ah = base.I32_div_s(n, i(768))
	G = ah + e<<7
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = G
	L = G + 1
	o = g
k:
	*I(p.Add(a, u(d))) = L
	if o == 0 {
		w = z
		goto e
	}
	q = o
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	al = m.T0[ak].(func(*base.Module, i, i) i)(m, N, q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto f
	}
	if al == 0 {
		goto g
	}
	an = *I(p.Add(a, u(l0)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 68, 4)))
	ap = m.T0[ao].(func(*base.Module, i, i) i)(m, l0, q)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto f
	}
	if ap != 0 {
		goto g
	}
	ar = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+24)) = ar + 1
	w = 0
e:
	m.G0 = c + 16
	return w
a:
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(8), 4)))))
	L = ai
	o = 0
	goto k
d:
	K = e + 1
	if K != 128 {
		B = 0
		e = K
		goto h
	}
	goto a
j:
	H = 768
	J = g + H
	if u(J) < u(F) {
		n = n + H
		g = J
		goto i
	}
	goto d
m:
	w = z
	goto e
g:
	O = *I(p.Add(a, v(u(c))+8))
	r = *I(p.Add(a, u(d)))
	if 16383 < u(r) {
		goto b
	}
	P = r & 127
	h = i(u(r) >> 7)
n:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	as = 0
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O+148+h<<2, i(0), 4)))))
	if j == as {
		goto b
	}
	at = 68
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	Q = 768
	R = P * Q
	S = au + R
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(72), 4)))))
	T = av + aw*Q
	if u(T) <= u(S) {
		goto c
	}
	s = R
	k = S
o:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k+436, i(0), 4)))))
	if ax&3 != 2 {
		goto p
	}
	ay = base.I32_div_s(s, i(768))
	V = ay + h<<7
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = V
	Z = V + 1
	t = k
q:
	*I(p.Add(a, u(d))) = Z
	if t != 0 {
		q = t
		goto l
	}
	goto m
f:
	return 0
b:
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O, i(8), 4)))))
	Z = az
	t = 0
	goto q
c:
	Y = h + 1
	if Y != 128 {
		P = 0
		h = Y
		goto n
	}
	goto b
p:
	W = 768
	X = k + W
	if u(X) < u(T) {
		s = s + W
		k = X
		goto o
	}
	goto c
	goto c
}
func Fn63670(m *base.Module, l0 int32) int32 {
	var b u
	a := m.M
	var aa, c, x, y, z, d, A, l, B, e, ab, f, ac, ad, C, D i
	var E, ae, af, F, n, g, ag, ah, G, H, J, K, ai, L, o, q i
	var N, aj, ak, al, am, an, ao, ap, aq, ar, O, r, P, h, as, j i
	var at, au, Q, R, S, av, aw, T, s, k, ax, ay, V, W, X, Y i
	var az, Z, t, w i
	_, _ = ac, at
	aa = m.G0
	c = aa - 16
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(l0))+20)) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = x
	y = 18574840
	*I(p.Add(a, v(u(c))+8)) = y
	z = 137
	d = c + 12
	A = l0 + 20
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if 65535 < u(l) {
		goto a
	}
	B = l & 255
	e = i(u(l) >> 8)
h:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	ab = 0
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18574988+e<<2, i(0), 4)))))
	if f == ab {
		goto a
	}
	ac = 68
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	C = 3904
	D = B * C
	E = ad + D
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	F = ae + af*C
	if u(F) <= u(E) {
		goto d
	}
	n = D
	g = E
i:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g+464, i(0), 4)))))
	if ag&3 != 2 {
		goto j
	}
	ah = base.I32_div_s(n, i(3904))
	G = ah + e<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = G
	L = G + 1
	o = g
k:
	*I(p.Add(a, u(d))) = L
	if o == 0 {
		w = z
		goto e
	}
	q = o
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	al = m.T0[ak].(func(*base.Module, i, i) i)(m, N, q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto f
	}
	if al == 0 {
		goto g
	}
	an = *I(p.Add(a, u(l0)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 68, 4)))
	ap = m.T0[ao].(func(*base.Module, i, i) i)(m, l0, q)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto f
	}
	if ap != 0 {
		goto g
	}
	ar = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+24)) = ar + 1
	w = 0
e:
	m.G0 = c + 16
	return w
a:
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(8), 4)))))
	L = ai
	o = 0
	goto k
d:
	K = e + 1
	if K != 256 {
		B = 0
		e = K
		goto h
	}
	goto a
j:
	H = 3904
	J = g + H
	if u(J) < u(F) {
		n = n + H
		g = J
		goto i
	}
	goto d
m:
	w = z
	goto e
g:
	O = *I(p.Add(a, v(u(c))+8))
	r = *I(p.Add(a, u(d)))
	if 65535 < u(r) {
		goto b
	}
	P = r & 255
	h = i(u(r) >> 8)
n:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	as = 0
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O+148+h<<2, i(0), 4)))))
	if j == as {
		goto b
	}
	at = 68
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	Q = 3904
	R = P * Q
	S = au + R
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(72), 4)))))
	T = av + aw*Q
	if u(T) <= u(S) {
		goto c
	}
	s = R
	k = S
o:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k+464, i(0), 4)))))
	if ax&3 != 2 {
		goto p
	}
	ay = base.I32_div_s(s, i(3904))
	V = ay + h<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = V
	Z = V + 1
	t = k
q:
	*I(p.Add(a, u(d))) = Z
	if t != 0 {
		q = t
		goto l
	}
	goto m
f:
	return 0
b:
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O, i(8), 4)))))
	Z = az
	t = 0
	goto q
c:
	Y = h + 1
	if Y != 256 {
		P = 0
		h = Y
		goto n
	}
	goto b
p:
	W = 3904
	X = k + W
	if u(X) < u(T) {
		s = s + W
		k = X
		goto o
	}
	goto c
	goto c
}
func Fn64142(m *base.Module, l0 int32) int32 {
	var e u
	a := m.M
	var as, f, H, K, L, l, n, x, N, o, at, q, au, av, O, P i
	var Q, aw, ax, R, y, r, ay, az, S, T, V, W, aA, X, z, d i
	var Y, aB, aC, aD, aE, Z, h, A, c, aF, C, aG, aH, aI, aa, ab i
	var aJ, aK, ac, aL, aM, ad, aN, ae, af, aO, ag, g, aP, aQ, ah, D i
	var ai, s, aR, t, aS, aT, aj, ak, al, aU, aV, am, E, w, aW, aX i
	var an, ao, ap, aq, aY, ar, F, G i
	var aZ, a0 j
	_, _ = au, aS
	as = m.G0
	f = as - 16
	m.G0 = f
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	*I(p.Add(a, v(u(l0))+64)) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = H
	K = 18543040
	*I(p.Add(a, v(u(f))+8)) = K
	L = 137
	l = f + 12
	n = l0 + 64
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if 1048575 < u(x) {
		goto b
	}
	N = x & 1023
	o = i(u(x) >> 10)
i:
	e++
	if e&4095 == 0 {
		base.SpinRelax()
	}
	at = 0
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18543188+o<<2, i(0), 4)))))
	if q == at {
		goto b
	}
	au = 68
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(68), 4)))))
	O = 72
	P = N * O
	Q = av + P
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(68), 4)))))
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(72), 4)))))
	R = aw + ax*O
	if u(R) <= u(Q) {
		goto e
	}
	y = P
	r = Q
j:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	ay = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r+4, i(0), 4)))))
	if ay&3 != 2 {
		goto k
	}
	az = base.I32_div_s(y, i(72))
	S = az + o<<10
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = S
	X = S + 1
	z = r
l:
	*I(p.Add(a, u(l))) = X
	if z == 0 {
		G = L
		goto f
	}
	d = z
m:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 4)))
	aD = m.T0[aC].(func(*base.Module, i, i) i)(m, Y, d)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto n
	}
	if aD == 0 {
		goto g
	}
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4)))))
	h = 134
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18699168, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if u(c) < u(A) {
		g = h
		goto a
	}
	aF = *I(p.Add(a, k[86]))
	if u(A+aF<<8) <= u(c) {
		g = h
		goto a
	}
	if c == 0 {
		g = h
		goto a
	}
	if (c-A)&255 != 0 {
		g = h
		goto a
	}
	C = c + 24
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	if aG != 0 {
		goto o
	}
	*I(p.Add(a, v(u(l0))+24)) = C
h:
	ac = 128
p:
	aZ = *J(p.Add(a, v(u(d))+16))
	*J(p.Add(a, v(u(l0))+32)) = aZ
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(C+ac)), 0, 4)))
	*I(p.Add(a, v(u(l0))+28)) = aL
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	ad = Fn61831(m, 18574840, aM)
	a = m.M
	if ad == 0 {
		goto q
	}
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 504, 8)))
	*J(p.Add(a, v(u(l0))+48)) = a0
	ae = 0
	af = 1
r:
	*B(p.Add(a, v(u(l0))+40)) = b(af)
	*I(p.Add(a, v(u(l0))+56)) = ae
	if Z&3 != 2 {
		g = h
		goto a
	}
	aO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4)))))
	if Z == aO {
		goto s
	}
	ag = 134
t:
	g = ag
a:
	if g != 0 {
		goto g
	}
	aP = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+68)) = aP + 1
	G = 0
f:
	m.G0 = f + 16
	return G
b:
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, K, i(8), 4)))))
	X = aA
	z = 0
	goto l
e:
	W = o + 1
	if W != 1024 {
		N = 0
		o = W
		goto i
	}
	goto b
k:
	T = 72
	V = r + T
	if u(V) < u(R) {
		y = y + T
		r = V
		goto j
	}
	goto e
u:
	G = L
	goto f
g:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, u(n))) = aQ + 1
	ah = *I(p.Add(a, v(u(f))+8))
	D = *I(p.Add(a, u(l)))
	if 1048575 < u(D) {
		goto c
	}
	ai = D & 1023
	s = i(u(D) >> 10)
v:
	e++
	if e&4095 == 0 {
		base.SpinRelax()
	}
	aR = 0
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ah+148+s<<2, i(0), 4)))))
	if t == aR {
		goto c
	}
	aS = 68
	aT = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(68), 4)))))
	aj = 72
	ak = ai * aj
	al = aT + ak
	aU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(68), 4)))))
	aV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(72), 4)))))
	am = aU + aV*aj
	if u(am) <= u(al) {
		goto d
	}
	E = ak
	w = al
w:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	aW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w+4, i(0), 4)))))
	if aW&3 != 2 {
		goto x
	}
	aX = base.I32_div_s(E, i(72))
	an = aX + s<<10
	*I(p.Add(a, u(n))) = an
	ar = an + 1
	F = w
y:
	*I(p.Add(a, u(l))) = ar
	if F != 0 {
		d = F
		goto m
	}
	goto u
n:
	return 0
o:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	aI = Fn27273(m)
	a = m.M
	aa = *I(p.Add(a, v(u(c))+156))
	if u(aI+-1) < u(aH) {
		goto z
	}
	ab = C
A:
	*I(p.Add(a, v(u(l0))+24)) = ab
	if aa == 0 {
		goto h
	}
	aJ = *I(p.Add(a, v(u(c))+164))
	aK = Fn27273(m)
	a = m.M
	if u(aK+-1) < u(aJ) {
		ac = 136
		goto p
	}
	goto h
z:
	ab = aa
	goto A
q:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	ae = aN
	af = 0
	goto r
s:
	ag = 0
	goto t
c:
	aY = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ah, i(8), 4)))))
	ar = aY
	F = 0
	goto y
d:
	aq = s + 1
	if aq != 1024 {
		ai = 0
		s = aq
		goto v
	}
	goto c
x:
	ao = 72
	ap = w + ao
	if u(ap) < u(am) {
		E = E + ao
		w = ap
		goto w
	}
	goto d
	goto d
}
func Fn64153(m *base.Module, l0 int32) int32 {
	var c u
	a := m.M
	var an, d, F, G, H, h, l, w, K, n, ao, o, ap, aq, L, N i
	var O, ar, as, P, x, q, at, Q, R, S, T, au, V, y, e, W i
	var av, aw, ax, ay, X, g, z, b, az, A, aA, aB, aC, Y, Z, aD i
	var aE, aa, aF, aG, ab, f, aH, aI, ac, B, ad, r, aJ, s, aK, aL i
	var ae, af, ag, aM, aN, ah, C, t, aO, ai, aj, ak, al, aP, am, D i
	var E i
	var aQ j
	_, _ = ap, aK
	an = m.G0
	d = an - 16
	m.G0 = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	*I(p.Add(a, v(u(l0))+40)) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = F
	G = 18547316
	*I(p.Add(a, v(u(d))+8)) = G
	H = 137
	h = d + 12
	l = l0 + 40
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if 65535 < u(w) {
		goto b
	}
	K = w & 255
	n = i(u(w) >> 8)
i:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	ao = 0
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18547464+n<<2, i(0), 4)))))
	if o == ao {
		goto b
	}
	ap = 68
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(68), 4)))))
	L = 6
	N = K << (uint(L) % 32)
	O = aq + N
	ar = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(68), 4)))))
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(72), 4)))))
	P = ar + as<<(uint(L)%32)
	if u(P) <= u(O) {
		goto e
	}
	x = N
	q = O
j:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q+4, i(0), 4)))))
	if at&3 != 2 {
		goto k
	}
	Q = x>>6 + n<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = Q
	V = Q + 1
	y = q
l:
	*I(p.Add(a, u(h))) = V
	if y == 0 {
		E = H
		goto f
	}
	e = y
m:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 12, 4)))
	ax = m.T0[aw].(func(*base.Module, i, i) i)(m, W, e)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto n
	}
	if ax == 0 {
		goto g
	}
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4)))))
	g = 134
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18699172, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if u(b) < u(z) {
		f = g
		goto a
	}
	az = *I(p.Add(a, k[87]))
	if u(z+az<<8) <= u(b) {
		f = g
		goto a
	}
	if b == 0 {
		f = g
		goto a
	}
	if (b-z)&255 != 0 {
		f = g
		goto a
	}
	A = b + 24
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	if aA != 0 {
		goto o
	}
	*I(p.Add(a, v(u(l0))+24)) = A
h:
	aa = 128
p:
	aQ = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, v(u(l0))+32)) = aQ
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(A+aa)), 0, 4)))
	*I(p.Add(a, v(u(l0))+28)) = aF
	if X&3 != 2 {
		f = g
		goto a
	}
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4)))))
	if X == aG {
		goto q
	}
	ab = 134
r:
	f = ab
a:
	if f != 0 {
		goto g
	}
	aH = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+44)) = aH + 1
	E = 0
f:
	m.G0 = d + 16
	return E
b:
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, G, i(8), 4)))))
	V = au
	y = 0
	goto l
e:
	T = n + 1
	if T != 256 {
		K = 0
		n = T
		goto i
	}
	goto b
k:
	R = 64
	S = q + R
	if u(S) < u(P) {
		x = x + R
		q = S
		goto j
	}
	goto e
s:
	E = H
	goto f
g:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(l))) = aI + 1
	ac = *I(p.Add(a, v(u(d))+8))
	B = *I(p.Add(a, u(h)))
	if 65535 < u(B) {
		goto c
	}
	ad = B & 255
	r = i(u(B) >> 8)
t:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	aJ = 0
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ac+148+r<<2, i(0), 4)))))
	if s == aJ {
		goto c
	}
	aK = 68
	aL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(68), 4)))))
	ae = 6
	af = ad << (uint(ae) % 32)
	ag = aL + af
	aM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(68), 4)))))
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(72), 4)))))
	ah = aM + aN<<(uint(ae)%32)
	if u(ah) <= u(ag) {
		goto d
	}
	C = af
	t = ag
u:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	aO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t+4, i(0), 4)))))
	if aO&3 != 2 {
		goto v
	}
	ai = C>>6 + r<<8
	*I(p.Add(a, u(l))) = ai
	am = ai + 1
	D = t
w:
	*I(p.Add(a, u(h))) = am
	if D != 0 {
		e = D
		goto m
	}
	goto s
n:
	return 0
o:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	aC = Fn27273(m)
	a = m.M
	Y = *I(p.Add(a, v(u(b))+156))
	if u(aC+-1) < u(aB) {
		goto x
	}
	Z = A
y:
	*I(p.Add(a, v(u(l0))+24)) = Z
	if Y == 0 {
		goto h
	}
	aD = *I(p.Add(a, v(u(b))+164))
	aE = Fn27273(m)
	a = m.M
	if u(aE+-1) < u(aD) {
		aa = 136
		goto p
	}
	goto h
x:
	Z = Y
	goto y
q:
	ab = 0
	goto r
c:
	aP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ac, i(8), 4)))))
	am = aP
	D = 0
	goto w
d:
	al = r + 1
	if al != 256 {
		ad = 0
		r = al
		goto t
	}
	goto c
v:
	aj = 64
	ak = t + aj
	if u(ak) < u(ah) {
		C = C + aj
		t = ak
		goto u
	}
	goto d
	goto d
}
func Fn64311(m *base.Module, l0 int32) int32 {
	var b u
	a := m.M
	var aa, c, x, y, z, d, A, l, B, e, ab, f, ac, ad, C, D i
	var E, ae, af, F, n, g, ag, ah, G, H, J, K, ai, L, o, q i
	var N, aj, ak, al, am, an, ao, ap, aq, ar, O, r, P, h, as, j i
	var at, au, Q, R, S, av, aw, T, s, k, ax, ay, V, W, X, Y i
	var az, Z, t, w i
	_, _ = ac, at
	aa = m.G0
	c = aa - 16
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(l0))+20)) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = x
	y = 18541648
	*I(p.Add(a, v(u(c))+8)) = y
	z = 137
	d = c + 12
	A = l0 + 20
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if 16383 < u(l) {
		goto a
	}
	B = l & 127
	e = i(u(l) >> 7)
h:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	ab = 0
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18541796+e<<2, i(0), 4)))))
	if f == ab {
		goto a
	}
	ac = 68
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	C = 576
	D = B * C
	E = ad + D
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	F = ae + af*C
	if u(F) <= u(E) {
		goto d
	}
	n = D
	g = E
i:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g+436, i(0), 4)))))
	if ag&3 != 2 {
		goto j
	}
	ah = base.I32_div_s(n, i(576))
	G = ah + e<<7
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = G
	L = G + 1
	o = g
k:
	*I(p.Add(a, u(d))) = L
	if o == 0 {
		w = z
		goto e
	}
	q = o
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	al = m.T0[ak].(func(*base.Module, i, i) i)(m, N, q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto f
	}
	if al == 0 {
		goto g
	}
	an = *I(p.Add(a, u(l0)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 68, 4)))
	ap = m.T0[ao].(func(*base.Module, i, i) i)(m, l0, q)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto f
	}
	if ap != 0 {
		goto g
	}
	ar = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+24)) = ar + 1
	w = 0
e:
	m.G0 = c + 16
	return w
a:
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(8), 4)))))
	L = ai
	o = 0
	goto k
d:
	K = e + 1
	if K != 128 {
		B = 0
		e = K
		goto h
	}
	goto a
j:
	H = 576
	J = g + H
	if u(J) < u(F) {
		n = n + H
		g = J
		goto i
	}
	goto d
m:
	w = z
	goto e
g:
	O = *I(p.Add(a, v(u(c))+8))
	r = *I(p.Add(a, u(d)))
	if 16383 < u(r) {
		goto b
	}
	P = r & 127
	h = i(u(r) >> 7)
n:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	as = 0
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O+148+h<<2, i(0), 4)))))
	if j == as {
		goto b
	}
	at = 68
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	Q = 576
	R = P * Q
	S = au + R
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(72), 4)))))
	T = av + aw*Q
	if u(T) <= u(S) {
		goto c
	}
	s = R
	k = S
o:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k+436, i(0), 4)))))
	if ax&3 != 2 {
		goto p
	}
	ay = base.I32_div_s(s, i(576))
	V = ay + h<<7
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = V
	Z = V + 1
	t = k
q:
	*I(p.Add(a, u(d))) = Z
	if t != 0 {
		q = t
		goto l
	}
	goto m
f:
	return 0
b:
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O, i(8), 4)))))
	Z = az
	t = 0
	goto q
c:
	Y = h + 1
	if Y != 128 {
		P = 0
		h = Y
		goto n
	}
	goto b
p:
	W = 576
	X = k + W
	if u(X) < u(T) {
		s = s + W
		k = X
		goto o
	}
	goto c
	goto c
}
func Fn64480(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, c, d, e, b, o, f, g, h, j, q, k, r, s, l, t i
	n = m.G0
	c = n - 16
	m.G0 = c
	if l1 == 0 {
		goto b
	}
	d = l1 + -4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	b = d - e
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	f = o + -1
	*I(p.Add(a, v(u(b))+8)) = f
	if f == 0 {
		goto c
	}
	g = (l2+3)&-4 + 4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if e+g != h {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = h - g
a:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	*I(p.Add(a, v(u(l))+4)) = t - l2
b:
	m.G0 = c + 16
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 16
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if j == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if b == q {
		goto a
	}
d:
	k = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if b == r {
		goto a
	}
	Fn64412(m, k, c+12)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto a
	}
	return
}
func Fn64520(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, c, d, e, b, q, f, g, h, j, k, r, l, s, t, n i
	var w i
	o = m.G0
	c = o - 16
	m.G0 = c
	if l1 == 0 {
		goto b
	}
	d = l1 + -4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	b = d - e
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	f = q + -1
	*I(p.Add(a, v(u(b))+8)) = f
	g = l2 << 4
	if f == 0 {
		goto c
	}
	h = g | 4
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if e+h != j {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = j - h
a:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	*I(p.Add(a, v(u(n))+4)) = w - g
b:
	m.G0 = c + 16
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 16
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if k == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if b == r {
		goto a
	}
d:
	l = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if b == s {
		goto a
	}
	Fn64412(m, l, c+12)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto a
	}
	return
}
func Fn64547(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, c, d, e, b, q, f, g, h, j, k, r, l, s, t, n i
	var w i
	o = m.G0
	c = o - 16
	m.G0 = c
	if l1 == 0 {
		goto b
	}
	d = l1 + -4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	b = d - e
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	f = q + -1
	*I(p.Add(a, v(u(b))+8)) = f
	g = l2 << 2
	if f == 0 {
		goto c
	}
	h = g + 4
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if e+h != j {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = j - h
a:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	*I(p.Add(a, v(u(n))+4)) = w - g
b:
	m.G0 = c + 16
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 16
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if k == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if b == r {
		goto a
	}
d:
	l = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if b == s {
		goto a
	}
	Fn64412(m, l, c+12)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto a
	}
	return
}
func Fn64930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, c, g, h, k, l, n, o, q, r, s, t, w, x, y i
	var z, A, d, B, C, e i
	var D, E j
	_, _, _ = r, w, B
	f = m.G0
	b = f - 1536
	m.G0 = b
	c = Fn65061(m, b, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = Fn64926(m, c, l1, l3, b+1532)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if h != 0 {
		d = 1
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1532, 4)))
	n = Fn64927(m, c, l, l2, l3, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	d = n
e:
	B = Fn65062(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	e = d
f:
	m.G0 = b + 1536
	return e
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	if t == 0 {
		goto g
	}
	m.ExcPending = 1
	goto a
c:
	q = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	r = Fn65062(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto b
g:
	m.G0 = b
	w = Fn9042(m, i(E))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn52473(m, 84186)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 1
	goto f
d:
	return 0
}
func Fn65276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var R, c, y, z, k, l, A, C, d, b, S, T, U, D, V, E i
	var W, X, F, G, Y, H, Z, J, K, g, h, n, o, q, L, r i
	var N, e, f, aa, s, t, w, x, O, P, Q, j i
	_ = aa
	R = m.G0
	c = R - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	y = c + 12
	z = c + 8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if l2 == 0 {
		n = k
		o = l
		goto b
	}
	if l4 == 0 {
		n = k
		o = l
		goto b
	}
	A = k + l4
	C = l + l2
	d = k
	b = l
e:
	S = Fn65268(m, b, b, C)
	a = m.M
	if S == 0 {
		goto c
	}
	T = Fn65268(m, b, d, A)
	a = m.M
	if T == 0 {
		goto c
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	D = 8
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	E = U<<(uint(D)%32) | V
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	F = W<<(uint(D)%32) | X
	if E != F {
		goto f
	}
	G = 2
	g = d + G
	h = b + G
g:
	if u(C) <= u(h) {
		n = g
		o = h
		goto b
	}
	if u(g) < u(A) {
		d = g
		b = h
		goto e
	}
	n = g
	o = h
b:
	*I(p.Add(a, u(y))) = o
	*I(p.Add(a, u(z))) = n
	q = 0
d:
	if q != 0 {
		j = q
		goto a
	}
	L = l3 + l4
	r = 0
	N = *I(p.Add(a, v(u(c))+8))
	e = *I(p.Add(a, v(u(c))+12))
	f = l1 + l2
	if e != f {
		goto h
	}
	if N == L {
		j = r
		goto a
	}
h:
	aa = base.B2i32(e == f)
	if e == f {
		goto i
	}
	s = e
j:
	if e == f {
		goto k
	}
	t = f
l:
	if u(t) <= u(s) {
		j = r
		goto a
	}
	if e == f {
		goto m
	}
	w = 1
n:
	x = s
o:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if O == 32 {
		goto p
	}
	if u(O) < 32 {
		goto q
	}
	P = w
r:
	j = P
a:
	m.G0 = c + 16
	return j
f:
	q = E - F
	goto d
c:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 11687584, 1))))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 11687584, 1))))
	if H != J {
		q = H - J
		goto d
	}
	K = 1
	g = d + K
	h = b + K
	goto g
i:
	s = N
	goto j
k:
	t = L
	goto l
m:
	w = -1
	goto n
s:
	j = r
	goto a
p:
	Q = x + 1
	if Q != t {
		x = Q
		goto o
	}
	goto s
q:
	P = 0 - w
	goto r
}
func Fn65298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ah, r, D, w, L, j, e, E, N, s, o, O, x, P, Q, R i
	var T, U, g, c, ai, aj, ak, al, am, an, V, W, X, f, q, l i
	var t, ao, ap, Y, Z, d, y, aa, z, A, h, ab, aq, ac, ar, F i
	var ad, as, at, ae, au, av, aw, ax, G, J, K, n, af, ag, C i
	ah = m.G0
	r = ah - 16
	m.G0 = r
	if l2 == 0 {
		C = l3
		goto f
	}
	D = l3 + l4
	w = l1 + l2
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	j = l1
	e = l3
j:
	E = r + 12
	if u(j) < u(w) {
		goto k
	}
	l = -101
d:
	if l < 1 {
		C = e
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if u(ao) < u(t) {
		d = t
		goto h
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(ap+i(u(t)>>6)&1020)), 0, 4)))
	if Y == 0 {
		d = t
		goto h
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+t&255*12)), 0, 4)))
	*I(p.Add(a, v(u(r))+12)) = Z
	d = Z
h:
	if u(e) < u(D) {
		goto l
	}
	n = -101
e:
	if n < 1 {
		C = e
		goto f
	}
	af = e + n
	ag = j + l
	if u(ag) < u(w) {
		j = ag
		e = af
		goto j
	}
	C = af
f:
	m.G0 = r + 16
	return C - l3
k:
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	s = N & 255
	o = 0
	if !(N < o) {
		*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = s
		l = 1
		goto d
	}
	if s == 128 {
		q = o
		goto b
	}
	if s == 255 {
		q = o
		goto b
	}
	O = j + 2
	if u(O) <= u(w) {
		goto m
	}
	l = -102
	goto d
b:
	l = q
	goto d
m:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1, 1))))
	P = base.I32_extend8_s(x)
	if P < -1 {
		goto n
	}
	if u((x+-127)&255) < 193 {
		goto o
	}
n:
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u((s*192+x)<<1+i(k[88]))), 0, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = Q
	if Q != 0 {
		goto p
	}
	R = 0
q:
	l = R
	goto d
o:
	if 9 < u((P+-48)&255) {
		q = o
		goto b
	}
	if u(j+4) <= u(w) {
		goto r
	}
	l = -104
	goto d
p:
	R = 2
	goto q
r:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if u((T+1)&255) < 130 {
		q = o
		goto b
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 3, 1))))
	if 9 < u((U+-48)&255) {
		q = o
		goto b
	}
	g = s*12600 + x*1260 + T*10 + U
	c = g + -1687218
	if 819 < u(c) {
		goto s
	}
	ai = i(*H(p.Add(a, base.MemoryEA(m, v(u(c<<1)), 12826944, 2))))
	f = ai
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = f
	q = 4
	goto b
s:
	if !(7456 < u(c)) {
		f = g + -1686932
		goto a
	}
	if !(9218 < u(c)) {
		aj = i(*H(p.Add(a, base.MemoryEA(m, v(u(c<<1+i(k[89]))), 0, 2))))
		f = aj
		goto a
	}
	if !(11328 < u(c)) {
		f = g + -1686642
		goto a
	}
	if !(19042 < u(c)) {
		ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(c<<1+i(k[90]))), 0, 2))))
		f = ak
		goto a
	}
	if !(33468 < u(c)) {
		f = g + -1665391
		goto a
	}
	if !(33549 < u(c)) {
		al = i(*H(p.Add(a, base.MemoryEA(m, v(u(c<<1+i(k[91]))), 0, 2))))
		f = al
		goto a
	}
	if !(37844 < u(c)) {
		f = g + -1661275
		goto a
	}
	if !(38077 < u(c)) {
		am = i(*H(p.Add(a, base.MemoryEA(m, v(u(c<<1+i(k[92]))), 0, 2))))
		f = am
		goto a
	}
	if !(39107 < u(c)) {
		f = g + -1661254
		goto a
	}
	if !(39419 < u(c)) {
		an = i(*H(p.Add(a, base.MemoryEA(m, v(u(c<<1+i(k[93]))), 0, 2))))
		f = an
		goto a
	}
	if !(1048575 < u(g+-1876218)) {
		f = g + -1810682
		goto a
	}
	V = 63
	if u(g+-2924794) < 350024 {
		goto t
	}
	W = 0
u:
	if u(c) < 189000 {
		goto v
	}
	X = W
w:
	f = X
	goto a
t:
	W = V
	goto u
v:
	X = V
	goto w
l:
	if !(127 < u(d)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(d)
		n = 1
		goto e
	}
	if 40869 < u(d) {
		goto x
	}
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(d<<1+i(k[94]))), 0, 2))))
	if u(y) <= 33023 {
		h = y
		goto c
	}
	J = y
	K = i(u(y) >> 8)
i:
	if u(e+2) <= u(D) {
		goto y
	}
	n = -102
	goto e
g:
	n = G
	goto e
c:
	ab = 4
	if u(e+ab) <= u(D) {
		goto z
	}
	n = -104
	goto e
x:
	if !(55295 < u(d)) {
		h = d + -21827
		goto c
	}
	aa = 0
	if u(d) < 57344 {
		G = aa
		goto g
	}
	if 59492 < u(d) {
		goto A
	}
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(d<<1+i(k[95]))), 0, 2))))
	if !(u(z) <= 33023) {
		J = z
		K = i(u(z) >> 8)
		goto i
	}
	h = z + 7456
	goto c
A:
	if !(63787 < u(d)) {
		h = d + -25943
		goto c
	}
	if 65535 < u(d) {
		goto B
	}
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(d<<1+i(k[96]))), 0, 2))))
	if u(A) <= 33023 {
		goto C
	}
	J = A
	K = i(u(A) >> 8)
	goto i
B:
	if 1114111 < u(d) {
		G = aa
		goto g
	}
	h = d + 123464
	goto c
C:
	h = A + 7456
	goto c
z:
	aq = base.I32_div_u_s(h, i(12600))
	ac = -127
	ar = aq + ac
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(ar)
	F = 10
	ad = base.I32_div_u_s(h, F)
	as = base.I32_rem_u_s(ad, i(126))
	at = as + ac
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(at)
	ae = 48
	au = h - ad*F | ae
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))) = b(au)
	av = base.I32_div_u_s(h, i(1260))
	aw = base.I32_rem_u_s(av&65535, F)
	ax = aw | ae
	*B(p.Add(a, v(u(e))+1)) = b(ax)
	G = ab
	goto g
y:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(J)
	*B(p.Add(a, u(e))) = b(K)
	n = 2
	goto e
}
func Fn65299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ah, r, D, w, L, j, e, E, N, s, o, O, x, P, Q, R i
	var T, U, g, c, ai, aj, ak, al, am, an, V, W, X, f, q, l i
	var t, ao, ap, Y, Z, d, y, aa, z, A, h, ab, aq, ac, ar, F i
	var ad, as, at, ae, au, av, aw, ax, G, J, K, n, af, ag, C i
	ah = m.G0
	r = ah - 16
	m.G0 = r
	if l2 == 0 {
		C = l3
		goto f
	}
	D = l3 + l4
	w = l1 + l2
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	j = l1
	e = l3
j:
	E = r + 12
	if u(j) < u(w) {
		goto k
	}
	l = -101
d:
	if l < 1 {
		C = e
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if u(ao) < u(t) {
		d = t
		goto h
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(ap+i(u(t)>>6)&1020)), 0, 4)))
	if Y == 0 {
		d = t
		goto h
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+t&255*12)), 4, 4)))
	*I(p.Add(a, v(u(r))+12)) = Z
	d = Z
h:
	if u(e) < u(D) {
		goto l
	}
	n = -101
e:
	if n < 1 {
		C = e
		goto f
	}
	af = e + n
	ag = j + l
	if u(ag) < u(w) {
		j = ag
		e = af
		goto j
	}
	C = af
f:
	m.G0 = r + 16
	return C - l3
k:
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	s = N & 255
	o = 0
	if !(N < o) {
		*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = s
		l = 1
		goto d
	}
	if s == 128 {
		q = o
		goto b
	}
	if s == 255 {
		q = o
		goto b
	}
	O = j + 2
	if u(O) <= u(w) {
		goto m
	}
	l = -102
	goto d
b:
	l = q
	goto d
m:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1, 1))))
	P = base.I32_extend8_s(x)
	if P < -1 {
		goto n
	}
	if u((x+-127)&255) < 193 {
		goto o
	}
n:
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u((s*192+x)<<1+i(k[88]))), 0, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = Q
	if Q != 0 {
		goto p
	}
	R = 0
q:
	l = R
	goto d
o:
	if 9 < u((P+-48)&255) {
		q = o
		goto b
	}
	if u(j+4) <= u(w) {
		goto r
	}
	l = -104
	goto d
p:
	R = 2
	goto q
r:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if u((T+1)&255) < 130 {
		q = o
		goto b
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 3, 1))))
	if 9 < u((U+-48)&255) {
		q = o
		goto b
	}
	g = s*12600 + x*1260 + T*10 + U
	c = g + -1687218
	if 819 < u(c) {
		goto s
	}
	ai = i(*H(p.Add(a, base.MemoryEA(m, v(u(c<<1)), 12826944, 2))))
	f = ai
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = f
	q = 4
	goto b
s:
	if !(7456 < u(c)) {
		f = g + -1686932
		goto a
	}
	if !(9218 < u(c)) {
		aj = i(*H(p.Add(a, base.MemoryEA(m, v(u(c<<1+i(k[89]))), 0, 2))))
		f = aj
		goto a
	}
	if !(11328 < u(c)) {
		f = g + -1686642
		goto a
	}
	if !(19042 < u(c)) {
		ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(c<<1+i(k[90]))), 0, 2))))
		f = ak
		goto a
	}
	if !(33468 < u(c)) {
		f = g + -1665391
		goto a
	}
	if !(33549 < u(c)) {
		al = i(*H(p.Add(a, base.MemoryEA(m, v(u(c<<1+i(k[91]))), 0, 2))))
		f = al
		goto a
	}
	if !(37844 < u(c)) {
		f = g + -1661275
		goto a
	}
	if !(38077 < u(c)) {
		am = i(*H(p.Add(a, base.MemoryEA(m, v(u(c<<1+i(k[92]))), 0, 2))))
		f = am
		goto a
	}
	if !(39107 < u(c)) {
		f = g + -1661254
		goto a
	}
	if !(39419 < u(c)) {
		an = i(*H(p.Add(a, base.MemoryEA(m, v(u(c<<1+i(k[93]))), 0, 2))))
		f = an
		goto a
	}
	if !(1048575 < u(g+-1876218)) {
		f = g + -1810682
		goto a
	}
	V = 63
	if u(g+-2924794) < 350024 {
		goto t
	}
	W = 0
u:
	if u(c) < 189000 {
		goto v
	}
	X = W
w:
	f = X
	goto a
t:
	W = V
	goto u
v:
	X = V
	goto w
l:
	if !(127 < u(d)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(d)
		n = 1
		goto e
	}
	if 40869 < u(d) {
		goto x
	}
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(d<<1+i(k[94]))), 0, 2))))
	if u(y) <= 33023 {
		h = y
		goto c
	}
	J = y
	K = i(u(y) >> 8)
i:
	if u(e+2) <= u(D) {
		goto y
	}
	n = -102
	goto e
g:
	n = G
	goto e
c:
	ab = 4
	if u(e+ab) <= u(D) {
		goto z
	}
	n = -104
	goto e
x:
	if !(55295 < u(d)) {
		h = d + -21827
		goto c
	}
	aa = 0
	if u(d) < 57344 {
		G = aa
		goto g
	}
	if 59492 < u(d) {
		goto A
	}
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(d<<1+i(k[95]))), 0, 2))))
	if !(u(z) <= 33023) {
		J = z
		K = i(u(z) >> 8)
		goto i
	}
	h = z + 7456
	goto c
A:
	if !(63787 < u(d)) {
		h = d + -25943
		goto c
	}
	if 65535 < u(d) {
		goto B
	}
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(d<<1+i(k[96]))), 0, 2))))
	if u(A) <= 33023 {
		goto C
	}
	J = A
	K = i(u(A) >> 8)
	goto i
B:
	if 1114111 < u(d) {
		G = aa
		goto g
	}
	h = d + 123464
	goto c
C:
	h = A + 7456
	goto c
z:
	aq = base.I32_div_u_s(h, i(12600))
	ac = -127
	ar = aq + ac
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(ar)
	F = 10
	ad = base.I32_div_u_s(h, F)
	as = base.I32_rem_u_s(ad, i(126))
	at = as + ac
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(at)
	ae = 48
	au = h - ad*F | ae
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))) = b(au)
	av = base.I32_div_u_s(h, i(1260))
	aw = base.I32_rem_u_s(av&65535, F)
	ax = aw | ae
	*B(p.Add(a, v(u(e))+1)) = b(ax)
	G = ab
	goto g
y:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(J)
	*B(p.Add(a, u(e))) = b(K)
	n = 2
	goto e
}
func Fn65307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var U, b, y, z, k, l, A, C, d, c, e, n, D, E, F, V i
	var G, W, H, J, f, g, o, q, K, L, h, N, r, O, P, Q i
	var X, s, t, w, x, R, S, T, j i
	_ = X
	U = m.G0
	b = U - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	y = b + 12
	z = b + 8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if l2 == 0 {
		o = k
		q = l
		goto b
	}
	if l4 == 0 {
		o = k
		q = l
		goto b
	}
	A = k + l4
	C = l + l2
	d = k
	c = l
e:
	e = Fn65293(m, c, c, C)
	a = m.M
	n = Fn65293(m, c, d, A)
	a = m.M
	if e == 0 {
		goto d
	}
	if n == 0 {
		goto d
	}
	D = Fn65309(m, l0, c, e)
	a = m.M
	E = Fn65309(m, l0, d, n)
	a = m.M
	if D != E {
		goto f
	}
	f = d + n
	g = c + e
g:
	if u(C) <= u(g) {
		o = f
		q = g
		goto b
	}
	if u(f) < u(A) {
		d = f
		c = g
		goto e
	}
	o = f
	q = g
b:
	*I(p.Add(a, u(y))) = q
	*I(p.Add(a, u(z))) = o
	h = 0
c:
	if h != 0 {
		j = h
		goto a
	}
	N = l3 + l4
	r = 0
	O = *I(p.Add(a, v(u(b))+8))
	P = *I(p.Add(a, v(u(b))+12))
	Q = l1 + l2
	if P != Q {
		goto h
	}
	if O == N {
		j = r
		goto a
	}
h:
	X = base.B2i32(u(l2) < u(l4))
	if u(l2) < u(l4) {
		goto i
	}
	s = P
j:
	if u(l2) < u(l4) {
		goto k
	}
	t = Q
l:
	if u(t) <= u(s) {
		j = r
		goto a
	}
	if u(l2) < u(l4) {
		goto m
	}
	w = 1
n:
	x = s
o:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if R == 32 {
		goto p
	}
	if u(R) < 32 {
		goto q
	}
	S = w
r:
	j = S
a:
	m.G0 = b + 16
	return j
s:
	if e != 0 {
		goto t
	}
	L = -1
u:
	h = L
	goto c
v:
	h = G - H
	goto c
f:
	if u(E) < u(D) {
		goto w
	}
	K = -1
x:
	h = K
	goto c
d:
	if n|e != 0 {
		goto s
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+V)), 0, 1))))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+W)), 0, 1))))
	if G != H {
		goto v
	}
	J = 1
	f = d + J
	g = c + J
	goto g
w:
	K = 1
	goto x
t:
	L = 1
	goto u
i:
	s = O
	goto j
k:
	t = N
	goto l
m:
	w = -1
	goto n
y:
	j = r
	goto a
p:
	T = x + 1
	if T != t {
		x = T
		goto o
	}
	goto y
q:
	S = 0 - w
	goto r
}
func Fn65407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var R, c, y, z, k, l, A, C, d, b, S, T, U, D, V, E i
	var W, X, F, G, Y, H, Z, J, K, g, h, n, o, q, L, r i
	var N, e, f, aa, s, t, w, x, O, P, Q, j i
	_ = aa
	R = m.G0
	c = R - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	y = c + 12
	z = c + 8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if l2 == 0 {
		n = k
		o = l
		goto b
	}
	if l4 == 0 {
		n = k
		o = l
		goto b
	}
	A = k + l4
	C = l + l2
	d = k
	b = l
e:
	S = Fn65399(m, b, b, C)
	a = m.M
	if S == 0 {
		goto c
	}
	T = Fn65399(m, b, d, A)
	a = m.M
	if T == 0 {
		goto c
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	D = 8
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	E = U<<(uint(D)%32) | V
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	F = W<<(uint(D)%32) | X
	if E != F {
		goto f
	}
	G = 2
	g = d + G
	h = b + G
g:
	if u(C) <= u(h) {
		n = g
		o = h
		goto b
	}
	if u(g) < u(A) {
		d = g
		b = h
		goto e
	}
	n = g
	o = h
b:
	*I(p.Add(a, u(y))) = o
	*I(p.Add(a, u(z))) = n
	q = 0
d:
	if q != 0 {
		j = q
		goto a
	}
	L = l3 + l4
	r = 0
	N = *I(p.Add(a, v(u(c))+8))
	e = *I(p.Add(a, v(u(c))+12))
	f = l1 + l2
	if e != f {
		goto h
	}
	if N == L {
		j = r
		goto a
	}
h:
	aa = base.B2i32(e == f)
	if e == f {
		goto i
	}
	s = e
j:
	if e == f {
		goto k
	}
	t = f
l:
	if u(t) <= u(s) {
		j = r
		goto a
	}
	if e == f {
		goto m
	}
	w = 1
n:
	x = s
o:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if O == 32 {
		goto p
	}
	if u(O) < 32 {
		goto q
	}
	P = w
r:
	j = P
a:
	m.G0 = c + 16
	return j
f:
	q = E - F
	goto d
c:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 13447056, 1))))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 13447056, 1))))
	if H != J {
		q = H - J
		goto d
	}
	K = 1
	g = d + K
	h = b + K
	goto g
i:
	s = N
	goto j
k:
	t = L
	goto l
m:
	w = -1
	goto n
s:
	j = r
	goto a
p:
	Q = x + 1
	if Q != t {
		x = Q
		goto o
	}
	goto s
q:
	P = 0 - w
	goto r
}
func Fn65495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, b, e, h, d, o, q, f, r, c, s, t, j, k, g, w i
	var x, y, z, l i
	n = m.G0
	b = n - 16
	m.G0 = b
	if l2 == 0 {
		goto a
	}
	e = l1 + l2
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	d = l1
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 4)))
	f = m.T0[q].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, d, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if f < 1 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if u(s) < u(c) {
		g = c
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(u(c)>>6)&67108860)), 0, 4)))
	if j == 0 {
		g = c
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+c&255*12)), 0, 4)))
	*I(p.Add(a, v(u(b))+12)) = k
	g = k
c:
	w = *I(p.Add(a, v(u(l0))+108))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 36, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i, i) i)(m, l0, g, d, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if f != y {
		goto a
	}
	l = d + f
	if u(l) < u(e) {
		d = l
		goto d
	}
a:
	m.G0 = b + 16
	return l2
b:
	return 0
}
func Fn65496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, b, e, h, d, o, q, f, r, c, s, t, j, k, g, w i
	var x, y, z, l i
	n = m.G0
	b = n - 16
	m.G0 = b
	if l2 == 0 {
		goto a
	}
	e = l1 + l2
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	d = l1
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 4)))
	f = m.T0[q].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, d, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if f < 1 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if u(s) < u(c) {
		g = c
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(u(c)>>6)&67108860)), 0, 4)))
	if j == 0 {
		g = c
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+c&255*12)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = k
	g = k
c:
	w = *I(p.Add(a, v(u(l0))+108))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 36, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i, i) i)(m, l0, g, d, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if f != y {
		goto a
	}
	l = d + f
	if u(l) < u(e) {
		d = l
		goto d
	}
a:
	m.G0 = b + 16
	return l2
b:
	return 0
}
func Fn65580(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, h, j, e, f, k, g, l, n, a i
	c = i(*S(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 1))))
	d = c & 255
	if !(c < 0) {
		*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4))) = d
		return 1
	}
	if 4294967263 < u(c) {
		goto b
	}
	h = 0
	if u(c) < 4294967234 {
		a = h
		goto a
	}
	j = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if j&192 != 128 {
		a = h
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4))) = j&63 | d<<6&1984
	return 2
a:
	return a
b:
	e = 0
	if 4294967279 < u(c) {
		a = e
		goto a
	}
	f = i(*H(p.Add(b, base.MemoryEA(m, v(u(l1)), 1, 2))))
	if f&49344 != 32896 {
		a = e
		goto a
	}
	k = d << 12 & 61440
	g = k | f<<6&4032
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4))) = g | i(u(f)>>8)&63
	if u(g) < 2048 {
		a = e
		goto a
	}
	if u(k) < 57344 {
		goto c
	}
	l = 3
d:
	if 55295 < u(g) {
		goto e
	}
	n = 3
f:
	a = n
	goto a
c:
	l = 0
	goto d
e:
	n = l
	goto f
}
func Fn66152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, n, b, R, o, f, q, r, T, s, t, g, w, x, y, z i
	var A, B, C, D, E, F, U, G, J, c, K, L, V, N, e, W i
	var X, Y, O, h, Z, P, k, aa, l, ab, ac, ad, d i
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	n = l3 + Q
	b = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, u(n))) = l2
	if b == 0 {
		goto b
	}
	if b == l2 {
		d = 0
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	o = R + l0
	f = b + -1
	if 31 < u(f) {
		goto f
	}
	q = *I(p.Add(a, v(u(l0))+12))
	r = i(1) << (uint(f) % 32)
	if q&r == 0 {
		goto g
	}
	c = 0
c:
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 2))))
	L = K & 448
	switch K&7 + -5 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		d = 1
	}
a:
	return d
b:
	return 1
f:
	T = i(*H(p.Add(a, v(u(l0))+10)))
	s = T + l0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if u(b) < u(t) {
		goto d
	}
	g = s
	w = t
j:
	x = g + 6
	y = b - w
	z = i(u(y) >> 4)
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 2))))
	if u(A) <= u(z) {
		goto k
	}
	B = y & 15
	C = i(1) << (uint(B) % 32)
	D = x + z<<2
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 2))))
	if C&E != 0 {
		goto d
	}
	F = 12
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(D)), 2, 2))))
	c = o + (B-base.I32_popcnt(i(j(C)+j(i(-1)))&E))*F + U*F
	goto c
g:
	c = o + (f-base.I32_popcnt(q&i(j(r)+j(i(-1)))))*12
	goto c
d:
	c = 0
	goto c
k:
	G = x + A<<2
	J = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if u(J) <= u(b) {
		g = G
		w = J
		goto j
	}
	goto d
i:
	O = 64
	if L|O != O {
		d = 1
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if h&1 == 0 {
		P = h
		goto l
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(h&-2)), 0, 4)))
	P = Z
l:
	k = 1
	if P != 0 {
		d = k
		goto a
	}
	aa = *I(p.Add(a, u(c)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3+aa)), 0, 4)))
	if l == 0 {
		d = k
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	m.T0[ac].(func(*base.Module, i))(m, l)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto m
	}
	d = k
	goto a
h:
	if L != 0 {
		goto b
	}
	V = *I(p.Add(a, u(c)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3+V)), 0, 4)))
	if N == 2 {
		goto e
	}
	e = N ^ 2
	if e&3 != 0 {
		goto e
	}
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < W {
		goto n
	}
	X = *I(p.Add(a, u(e)))
	Y = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, X, Y&2147483647)
	a = m.M
n:
	Fn9018(m, e, 12)
	a = m.M
e:
	goto b
m:
	return 0
}
func Fn66457(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, c, e, f, n, o, g, h, b, q, j, r, d, k, s, t i
	var w i
	_ = s
	l = base.I32_rem_u_s(l0, i(1031))
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(23992604), 4)))))
	if c&1 != 0 {
		goto b
	}
	e = 0
	f = 1
	n = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(23992604), 4))), base.Ui32(c), base.Ui32(c|f)))
	if n&f == e {
		goto c
	}
b:
	Fn66496(m, 23992604)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
c:
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l<<2)), 23988480, 4)))
	if h == g {
		d = g
		goto a
	}
	b = h
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if q^l0 == -264609925 {
		goto f
	}
	j = *I(p.Add(a, v(u(b))+4))
	if j != 0 {
		b = j
		goto e
	}
	d = 0
a:
	k = 0
	s = 23992604
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(23992604), 4)))))
	w = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, k, i(23992604), 4))), base.Ui32(t&2)))
	if !(u(w) < 8) {
		Fn66506(m, 23992604, 0)
		a = m.M
	}
	return d
d:
	return 0
f:
	r = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = r + 1
	d = b
	goto a
}
