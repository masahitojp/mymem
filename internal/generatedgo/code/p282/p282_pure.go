package p282

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p281"
	"math"
	"sync/atomic"
	p "unsafe"
)

func Fn88(m *base.Module) {
	var d, e, b, f, g, a, c, h, k, l i
	_, _ = k, l
	d = 0
	e = i(base.AtomicRmwCmpxchgU32(U(p.Add(m.M, base.AtomicEA(m, i(23992992), i(0), 4))), base.Ui32(d), base.Ui32(i(1))))
	switch e {
	case 0:
		b = 1024
		m.G1 = b
		base.MemoryInit(m, 0, b, i(0), i(649))
		f = m.G1
		m.G4 = f + 28
		g = m.G1
		m.G5 = g + 8
		a = 0
		base.MemoryInit(m, 1, i(1680), a, i(14745472))
		base.MemoryInit(m, 2, i(14747200), a, i(2889436))
		base.MemoryFill(m, i(17636672), a, i(6356320))
		c = 23992992
		h = 2
		atomic.StoreUint32(U(p.Add(m.M, base.AtomicEA(m, c, i(0), 4))), u(h))
		k = base.AtomicNotify(m, c, a, i(-1))
	case 1:
		l = base.AtomicWait32(m, i(23992992), i(0), i(1), j(-1))
	default:
	}
	base.DataDrop(m, 1)
	base.DataDrop(m, 2)
	return
}
func Fn182(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, a, f, c, g, h, j, d i
	e = 0
	if u(l0) < 9 {
		d = e
		goto a
	}
	a = Fn3731(m, 92, 522226, 71)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if a == 0 {
		d = e
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = l0
	c = Fn3731(m, l0*20, 522226, 76)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*I(p.Add(b, v(u(a))+20)) = c
	if c != 0 {
		goto c
	}
	Fn3734(m, a, 522226, 78)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	return 0
a:
	return d
b:
	return 0
c:
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 80, 8))) = 2
	*I(p.Add(b, v(u(a))+76)) = 51
	*I(p.Add(b, u(a))) = c
	j = 1
	atomic.StoreUint32(U(p.Add(b, base.AtomicEA(m, a, i(88), 4))), u(j))
	d = a
	goto a
}
func Fn258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, f, c, g, d, h, j, k, l, e, n, o i
	b = 1
	f = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(112), 4))), base.Ui32(b)))
	if !(b <= f) {
		return 0
	}
	c = Fn4025(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = c
	d = 0
	if c == d {
		e = d
		goto b
	}
	h = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4))), u(h))
	j = Fn3573(m, 0, l0, l0+24)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(l0))+20))
	e = l
b:
	Fn4029(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = 0
	Fn259(m, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return 0
	}
a:
	return 0
c:
	*I(p.Add(a, v(u(l0))+12)) = l2
	*I(p.Add(a, u(l0))) = l3
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, v(u(l0))+8)) = l2
	return 1
}
func Fn308(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, j, d, k, e, f, l, n, b, o, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 1))))
	if j&8 != 0 {
		goto a
	}
	d = *I(p.Add(a, u(c)))
	if d < 772 {
		goto a
	}
	if d == 65536 {
		goto a
	}
	e = 266
	f = 2871
c:
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	Fn2573(m, 531362, f, 376198)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	b = 0
	Fn2574(m, 20, e, b, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	g = b
d:
	return g
a:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1987, 1))))
	if k&64 == 0 {
		g = 1
		goto d
	}
	e = 339
	f = 2876
	goto c
b:
	return 0
}
func Fn341(m *base.Module, l0 int32) int32 {
	var a i
	switch l0 + -768 {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		a = 1061699
		goto e
	default:
	}
	switch l0 + -65277 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	if l0 == 256 {
		goto i
	}
g:
	a = 258350
e:
	return a
i:
	return 1031431
f:
	return 1068569
h:
	return 1069656
a:
	return 1057013
b:
	return 1069657
c:
	return 1075489
d:
	return 1068570
}
func Fn432(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, j, k, d, l, n, o, q i
	if l1 != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 531860, 246, 378609)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 20, 786690, b, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
b:
	c = Fn564(m, 0, l0, l1, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 1 {
		goto c
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 531860, 252, 378609)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 20, c, d, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return 0
	}
a:
	return 0
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	o = Fn428(m, n, l1, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return o
}
func Fn468(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, g, h, j, e, k, l, n, o, q, r, s, c i
	_ = h
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if f != 0 {
		c = b
		goto a
	}
	if l1 == 0 {
		goto d
	}
	d = 1
	g = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(788), 4))), base.Ui32(d)))
	if g < d {
		c = b
		goto a
	}
d:
	h = Fn469(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == k {
		goto c
	}
	l = Fn337(m, l0, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		goto c
	}
	Fn456(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	return 0
a:
	return c
b:
	return 0
c:
	if l1 == 0 {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 672, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1968, 4))) = q
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	Fn456(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+1880)) = l1
	c = 1
	goto a
}
func Fn734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, h, j, f, k, l, g, n, o, c, q, b i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if d&4608 != 4096 {
		goto c
	}
	g = 1211
d:
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 523407, g, 132118)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 0
	Fn863(m, l0, 40, 104, c, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = c
b:
	return b
c:
	e = 1
	h = *I(p.Add(a, v(u(l0))+60))
	if h != 0 {
		b = e
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4)))
	if j == 0 {
		b = e
		goto b
	}
	f = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 772, 4)))
	if (l^i(u(d)>>9))&f == 0 {
		b = f
		goto b
	}
	g = 1220
	goto d
a:
	return 0
}
func Fn800(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e, f, g, h, j, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = d + 32
	c = 0
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(e) <= u(c) {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 4)))
	if f != 311 {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 4)))
	Fn3734(m, g, 522018, 382)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn3734(m, j, 522018, 383)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	b = b + 36
	c = c + 1
	goto b
c:
	l = *I(p.Add(a, u(l0)))
	Fn3734(m, l, 522018, 385)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		*J(p.Add(a, u(l0))) = 0
		return
	}
a:
	return
}
func Fn896(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, j, k, l, n, o, q, r, s i
	_, _, _ = h, o, r
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c == 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 522379, 4053, 238781)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn863(m, l0, 50, 159, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
c:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1987, 1))))
	if g&64 == 0 {
		goto d
	}
	h = Fn178(m, l0, 1, 100)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 1
	}
a:
	return 0
d:
	k = *I(p.Add(a, v(u(l0))+12))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 116, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 1))))
	if n&8 == 0 {
		goto e
	}
	o = Fn307(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	return 1
e:
	r = Fn309(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, c, g, b, h, j, k, l, n, o, q, d, r, e, s i
	_, _ = g, r
	f = Fn9558(m, l1)
	a = m.M
	if base.B2i32(f == 0) == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = Fn9562(m, l1)
	a = m.M
	if c != 0 {
		e = c
		goto d
	}
	b = Fn1461(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	j = Fn1464(m, b, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		goto c
	}
	l = Fn9564(m, l1)
	a = m.M
	if base.B2i32(l == 0) == 0 {
		goto c
	}
	n = *I(p.Add(a, u(l0)))
	if n == 0 {
		goto e
	}
	Fn1463(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, u(l0)))
	d = q
f:
	r = Fn9562(m, l1)
	a = m.M
	e = d
d:
	return e
a:
	return 0
c:
	Fn1463(m, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto a
	}
b:
	return 0
e:
	*I(p.Add(a, u(l0))) = b
	d = b
	goto f
}
func Fn1519(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, d, e, c, f, g, j, h, k i
	a = l1
a:
	d = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 1))))
	if d < 0 {
		goto b
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = i(*H(p.Add(b, base.MemoryEA(m, v(u(e+d<<1)), 0, 2))))
	if c&32 == 0 {
		goto d
	}
	f = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 1, 1))))
	if -1 < f {
		goto e
	}
	a = a + 2
	goto a
c:
	a = a + 1
	goto a
b:
	return a
d:
	if c&775 != 0 {
		goto c
	}
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if k == 0 {
		goto b
	}
	if c&4096 != 0 {
		goto c
	}
	goto b
e:
	g = 1
	j = i(*H(p.Add(b, base.MemoryEA(m, v(u(e+f<<(uint(g)%32))), 0, 2))))
	if j&8 != 0 {
		goto f
	}
	h = a + 2
g:
	a = h
	goto a
f:
	h = a + g
	goto g
}
func Fn1522(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, J, h, K, r, s, L, t, c, j, N, k, O, w, x i
	var P, y, z, d, l, Q, n, R, A, C, T, D, e, o, U, q i
	var V, E, F, W, G, X, Y, H, Z, f i
	b = l0
	g = 286652
c:
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	h = Fn3556(m, J)
	a = m.M
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	r = Fn3556(m, K)
	a = m.M
	if h != r {
		t = r
		goto d
	}
	s = 1
	L = i(*B(p.Add(a, u(b))))
	if L != 0 {
		b = b + s
		g = g + s
		goto c
	}
	t = h
d:
	if h-t == 0 {
		f = 1
		goto a
	}
	c = l0
	j = 369366
e:
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	k = Fn3556(m, N)
	a = m.M
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	w = Fn3556(m, O)
	a = m.M
	if k != w {
		y = w
		goto f
	}
	x = 1
	P = i(*B(p.Add(a, u(c))))
	if P != 0 {
		c = c + x
		j = j + x
		goto e
	}
	y = k
f:
	if k-y == 0 {
		f = 1
		goto a
	}
	z = 0
	d = l0
	l = 358247
g:
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	n = Fn3556(m, Q)
	a = m.M
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	A = Fn3556(m, R)
	a = m.M
	if n != A {
		D = A
		goto h
	}
	C = 1
	T = i(*B(p.Add(a, u(d))))
	if T != 0 {
		d = d + C
		l = l + C
		goto g
	}
	D = n
h:
	if n-D == 0 {
		f = z
		goto a
	}
	e = l0
	o = 383293
i:
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	q = Fn3556(m, U)
	a = m.M
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	E = Fn3556(m, V)
	a = m.M
	if q != E {
		G = E
		goto j
	}
	F = 1
	W = i(*B(p.Add(a, u(e))))
	if W != 0 {
		e = e + F
		o = o + F
		goto i
	}
	G = q
j:
	if q-G == 0 {
		f = z
		goto a
	}
	Fn2571(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Fn2573(m, 528731, 201, 306683)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	H = 0
	Fn2574(m, 14, 122, H, H)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	return 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	return 1
b:
	return 0
}
func Fn1711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, g, c, h, k, l, d, n, e, o, q, r, s, t, w, x i
	var y, f, z i
	var A, C j
	b = Fn1365(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		return 0
	}
	c = 0
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 1))))
	if h&1 == c {
		e = c
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	l = *I(p.Add(a, v(u(l1))+8))
	d = Fn1466(m, l1+80, k, l, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != 0 {
		e = d
		goto b
	}
	f = 0
c:
	Fn1360(m, b)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return f
	}
a:
	return 0
b:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = A
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = C
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, v(u(b))+16)) = 4 | o&1 | q&-4 | 2
	r = *I(p.Add(a, v(u(l1))+16))
	s = *I(p.Add(a, v(u(l1))+8))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l1, l3, r, b, s, l0, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = base.B2i32(x != 0)
	goto c
}
func Fn1851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, j, k, l, n, o, q, b i
	switch l1 + -9 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	if l1 != 3 {
		b = -2
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d != 1172 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 1143
	return 2
a:
	return b
d:
	l = Fn3130(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = Fn2018(m, l, 4, l3, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	b = o
	goto a
c:
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e == c {
		b = c
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if f != 0 {
		b = c
		goto a
	}
	g = Fn3129(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	j = Fn2019(m, g, l3, l2, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	return j
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 672
	return 1
b:
	return 0
}
func Fn1998(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, T, b, A, B, U, C, w, g, V, h, D, E, j, F i
	var G, W, H, X, J, l, x, c, Y, d, K, y, n, Z, o, L i
	var N, q, O, P, aa, Q, ab, R, r, z, e, f, ac, ad, S, ae i
	_ = U
	s = 786690
	t = 560
	if l0 == 0 {
		e = s
		f = t
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if T == 0 {
		e = s
		f = t
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if b == 0 {
		e = s
		f = t
		goto a
	}
	A = 123
	B = 565
	U = 9391864
	if b == 0 {
		goto i
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if w != 0 {
		goto j
	}
	g = 1
k:
	V = *I(p.Add(a, base.MemoryEA(m, 9391864, 12, 4)))
	if w != V {
		l = g
		goto b
	}
	h = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, k[0]))
	if D < h {
		l = g
		goto b
	}
	if w != 0 {
		goto l
	}
	E = -1
m:
	if h < D {
		goto e
	}
	j = h<<2 + -4
	F = h + 1
n:
	G = F + -1
	if 1 <= G {
		goto o
	}
	x = 0
f:
	if x < 0 {
		e = A
		f = B
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+20))
	Y = *I(p.Add(a, v(u(l0))+12))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	if c == 0 {
		goto p
	}
	if d != 0 {
		goto q
	}
p:
	if c != 0 {
		goto r
	}
	K = base.B2i32(d != 0)
s:
	z = K
g:
	if 0 <= z {
		e = A
		f = B
		goto a
	}
	return 1
a:
	Fn2571(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	Fn2573(m, 520677, f, 320848)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	S = 0
	Fn2574(m, 16, e, S, S)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	return 0
i:
	if b != 0 {
		goto t
	}
	C = 1
u:
	x = C
	goto f
t:
	C = -1
	goto u
j:
	g = -1
	goto k
b:
	x = l
	goto f
l:
	E = 1
	goto m
e:
	l = E
	goto b
o:
	W = *I(p.Add(a, u(b)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(W+j)), 0, 4)))
	X = *I(p.Add(a, k[1]))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(X+j)), 0, 4)))
	if u(J) < u(H) {
		l = g
		goto b
	}
	if u(J) <= u(H) {
		j = j + -4
		F = G
		goto n
	}
	goto e
q:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if y != 0 {
		goto v
	}
	n = 1
w:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if y != Z {
		r = n
		goto c
	}
	o = *I(p.Add(a, v(u(c))+4))
	L = *I(p.Add(a, v(u(d))+4))
	if L < o {
		r = n
		goto c
	}
	if y != 0 {
		goto x
	}
	N = -1
y:
	if o < L {
		goto h
	}
	q = o<<2 + -4
	O = o + 1
z:
	P = O + -1
	if 1 <= P {
		goto A
	}
	z = 0
	goto g
r:
	K = -1
	goto s
v:
	n = -1
	goto w
c:
	z = r
	goto g
x:
	N = 1
	goto y
h:
	r = N
	goto c
A:
	aa = *I(p.Add(a, u(c)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aa+q)), 0, 4)))
	ab = *I(p.Add(a, u(d)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(ab+q)), 0, 4)))
	if u(R) < u(Q) {
		r = n
		goto c
	}
	if u(R) <= u(Q) {
		q = q + -4
		O = P
		goto z
	}
	goto h
d:
	return 0
}
func Fn2380(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, e, a, f, g, d, h, j, k, l, n, o i
	_ = f
	c = 0
	e = m.G0
	a = e - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = c
	*I(p.Add(b, v(u(a))+8)) = l0
	f = Fn2366(m, a+8, c, c)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+4)) = l2
	*I(p.Add(b, u(a))) = l1
	d = *I(p.Add(b, v(u(a))+24))
	if d == 0 {
		goto b
	}
	Fn4391(m, d, 726, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	j = Fn2368(m, l0)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn4391(m, j, 726, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(b, v(u(a))+24))
	Fn2367(m, n)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = a + 32
		return
	}
a:
	return
}
func Fn2548(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, j, l, e, f, n, b, o, q, r, s, t, w, c i
	_, _ = r, w
	d = 0
	g = Fn4030(m, 17636848, 777)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if g == 0 {
		c = d
		goto a
	}
	j = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17636852, 4)))
	if l == j {
		c = d
		goto a
	}
	e = 0
	f = *I(p.Add(a, k[2]))
	if f == e {
		goto b
	}
	n = Fn9564(m, f)
	a = m.M
	if base.B2i32(n == 0) == 0 {
		c = e
		goto a
	}
	b = l1
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if o == 0 {
		goto e
	}
	q = *I(p.Add(a, k[3]))
	r = Fn3457(m, q, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	b = b + 8
	goto d
a:
	return c
c:
	return 0
b:
	c = 1
	goto a
e:
	t = *I(p.Add(a, k[2]))
	w = Fn9562(m, t)
	a = m.M
	goto b
	goto b
}
func Fn2602(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s i
	_ = g
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if c == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d&2 != 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if j == 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	if l < 1 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+12))
	if l1 != 0 {
		goto d
	}
	if n&4 != 0 {
		goto a
	}
d:
	o = *I(p.Add(a, v(u(l0))+16))
	q = *I(p.Add(a, v(u(l0))+4))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	Fn3736(m, o, r, 522186, 38)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+16)) = 0
a:
	return
c:
	return
}
func Fn2681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, f, g, d, h, e, j, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 252, 4)))
	if c == 0 {
		goto c
	}
	f = *I(p.Add(a, v(u(l0))+8))
	m.T0[c].(func(*base.Module, i, i, i, i, i, i))(m, l2, l1, l3, b, l0+32, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	return 1
c:
	d = l0 + 32
	h = *I(p.Add(a, v(u(l0))+8))
	e = *I(p.Add(a, v(u(b))+248))
	if h == 0 {
		goto d
	}
	Fn4058(m, l2, l1, l3, b, d, e)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto a
	}
b:
	return 0
d:
	Fn4059(m, l2, l1, l3, b, d, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn2780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, d, g, h, e, j, k, l, c, b i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if f != 4 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d != 0 {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 532251, 40, 348457)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 13, 109, e, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return -1
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if l1 == 0 {
		goto b
	}
	if c < l2 {
		goto e
	}
	b = l2
f:
	if b < 1 {
		goto b
	}
	if b == 0 {
		goto b
	}
	base.MemoryCopy(m, l1, k, b)
b:
	return c
a:
	return 0
e:
	b = c
	goto f
}
func Fn2881(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, e, a, f, g, d, h, j, k, l, n, o i
	_ = f
	c = 0
	e = m.G0
	a = e - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = c
	*I(p.Add(b, v(u(a))+8)) = l0
	f = Fn2869(m, a+8, c, c)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+4)) = l2
	*I(p.Add(b, u(a))) = l1
	d = *I(p.Add(b, v(u(a))+24))
	if d == 0 {
		goto b
	}
	Fn4391(m, d, 836, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	j = Fn2871(m, l0)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn4391(m, j, 836, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(b, v(u(a))+24))
	Fn2870(m, n)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = a + 32
		return
	}
a:
	return
}
func Fn3094(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, h, j, k, l, n, d, o, e, q, r, s, t, w i
	var x, y, z, A, B, b i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn4140(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn4123(m, c, 1, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	k = *I(p.Add(a, u(l0)))
	l = Fn4141(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = Fn4123(m, l, 1, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		b = d
		goto b
	}
	q = *I(p.Add(a, u(l0)))
	if q == e {
		b = d
		goto b
	}
	r = Fn4140(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn4123(m, r, 32769, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		b = 0
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+4))
	y = Fn4141(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn4123(m, y, 32769, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = A
b:
	return b
c:
	return 0
a:
	return 0
}
func Fn3210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, b, x, c, y, z, d, k, A, l, n, g, o, e, h, j i
	var B, q, C, D, r, s, t, E, f, F, G i
	w = m.G0
	b = w - 96
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	c = Fn3127(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if l3 != 0 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	f = z
a:
	F = Fn3181(m, l0, l1, l2, f)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		m.G0 = b + 96
		return F
	}
b:
	return 0
c:
	d = 0
	k = l3 + -1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	l = Fn4797(m, A)
	a = m.M
	if d < l {
		goto d
	}
	n = d
e:
	if u(n) <= u(k) {
		f = d
		goto a
	}
	g = b + 48
	o = Fn4615(m, c)
	a = m.M
	if o != 0 {
		goto f
	}
	s = 0
g:
	t = s
h:
	if t == 0 {
		f = d
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b+k<<2)), 0, 4)))
	f = E
	goto a
d:
	n = l
	goto e
f:
	if g|b == 0 {
		t = 1
		goto h
	}
	e = 0
	h = b
	j = g
i:
	if o == e {
		s = 1
		goto g
	}
	B = *I(p.Add(a, v(u(c))+76))
	q = Fn4798(m, B, e)
	a = m.M
	if g == 0 {
		goto j
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = C
j:
	if b == 0 {
		goto k
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = D
k:
	r = 4
	e = e + 1
	h = h + r
	j = j + r
	goto i
}
func Fn3269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, c, g, h, k, d i
	var e, l, n j
	f = m.G0
	b = f - 80
	m.G0 = b
	if l1 != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = b + 80
	return d
a:
	c = b + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = -1
	*I(p.Add(a, v(u(c))+12)) = l3
	*I(p.Add(a, v(u(c))+8)) = l2
	*I(p.Add(a, v(u(c))+4)) = 5
	*I(p.Add(a, u(c))) = l1
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = e
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = g
	l = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = n
	h = Fn3270(m, l0, b+32)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = h
		goto b
	}
	return 0
}
func Fn3323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, b, j, k, l, n, d, e, f, o, g, q, r, c i
	h = m.G0
	b = h - 16
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	k = *I(p.Add(a, v(u(l0))+72))
	l = Fn3241(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	if d == 0 {
		goto c
	}
	e = 0
	f = Fn2821(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f < 1 {
		c = e
		goto b
	}
	if l4 != f {
		c = e
		goto b
	}
c:
	g = Fn1818(m, 0, l3, l4, l1, b+12, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g < 1 {
		c = g
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = r
	c = 1
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn3462(m *base.Module, l0 int32) int32 {
	n := m.M
	var c, g, a, d, b, e, h, k, l, o, f i
	c = 0
	if l0 == c {
		f = c
	} else {
		g = i(*B(p.Add(n, base.MemoryEA(m, v(u(l0)), 0, 1))))
		if g == 0 {
			f = c
		} else {
			a = 0
			d = l0 + 1
			b = g
			e = 256
			for {
				if b&255 == 0 {
					break
				}
				h = b & 223
				k = (i(u(h)>>2) ^ b) & 15
				l = e | base.I32_extend8_s(h)
				o = i(*B(p.Add(n, base.MemoryEA(m, v(u(d)), 0, 1))))
				a = i(j(a<<(uint(k)%32))|j(base.I32_wrap_i64(j(v(base.I64_extend_i32_u(a))>>(uint(base.I64_extend_i32_u(32-k))%64))))) ^ l*l
				d = d + 1
				b = o
				e = e + 256
				continue
				break
			}
			f = i(u(a)>>16) ^ a
		}
	}
	return f
}
func Fn3629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, c, d, b, g, h, f, j, k i
	e = l0 + 32
	c = l1
	d = l2
	b = l3
	for {
		if u(b) < 1073741824 {
			break
		}
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
		h = *I(p.Add(a, v(u(l0))+8))
		Fn3615(m, d, c, 8, 1073741824, g, e, h)
		a = m.M
		f = 1073741824
		c = c + f
		d = d + f
		b = b + -1073741824
		continue
		break
	}
	if b == 0 {
	} else {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
		k = *I(p.Add(a, v(u(l0))+8))
		Fn3615(m, d, c, 8, b, j, e, k)
		a = m.M
	}
	return 1
}
func Fn4479(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, l, c, n, o, q, j, r, s, d, t, w i
	var x, y, b i
	e = l1 + 24
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = Fn9536(m, k)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
	g = 0
	h = Fn4477(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if h == 0 {
		b = g
		goto a
	}
	c = Fn3481(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if c == 0 {
		b = g
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1+20)), 0, 4)))
	q = Fn9536(m, o)
	a = m.M
	if q != 0 {
		goto c
	}
	j = 0
	r = Fn3725(m, j, c, 1309)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		b = j
		goto a
	}
c:
	d = Fn4481(m, c, h, 65536, 420)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, u(e)))
	x = Fn9568(m, w, d)
	a = m.M
	if x == 0 {
		b = d
		goto a
	}
	Fn4450(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	b = 0
a:
	return b
b:
	return 0
}
func Fn4484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, l, c, n, o, q, j, r, s, d, t, w i
	var x, y, b i
	e = l1 + 20
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = Fn9536(m, k)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
	g = 0
	h = Fn4477(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if h == 0 {
		b = g
		goto a
	}
	c = Fn3481(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if c == 0 {
		b = g
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 4)))
	q = Fn9536(m, o)
	a = m.M
	if q != 0 {
		goto c
	}
	j = 0
	r = Fn3725(m, j, c, 1309)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		b = j
		goto a
	}
c:
	d = Fn4481(m, c, h, 65536, 420)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, u(e)))
	x = Fn9568(m, w, d)
	a = m.M
	if x == 0 {
		b = d
		goto a
	}
	Fn4450(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	b = 0
a:
	return b
b:
	return 0
}
func Fn4610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, f, g, h, j, k, l, n, e, o, c i
	b = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if l1|d == b {
		c = b
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if l2|f == 0 {
		c = b
		goto b
	}
	if l1 == 0 {
		goto c
	}
	Fn1363(m, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = l1
c:
	if l2 == 0 {
		goto d
	}
	h = *I(p.Add(a, v(u(l0))+24))
	Fn1363(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = l2
d:
	if l3 == 0 {
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	Fn1360(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+28)) = l3
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	*I(p.Add(a, v(u(l3))+16)) = n | 4
e:
	e = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	*I(p.Add(a, v(u(l0))+120)) = o + e
	c = e
b:
	return c
a:
	return 0
}
func Fn4918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, h, e, f, j, k, l, n, g, o, q, r, b i
	if l1 != 2 {
		b = 0
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l3 != 3 {
		goto c
	}
	d = Fn3578(m, 823129)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != 0 {
		e = d
		goto d
	}
	e = 105734
d:
	f = 1
	j = Fn4919(m, c, e, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		b = f
		goto b
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 524181, 99, 304909)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 11, 103, g, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
b:
	return b
c:
	q = Fn4919(m, c, l2, l3)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = q
		goto b
	}
a:
	return 0
}
func Fn5304(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, e, f, q, h, r, s, d, j, k, l, t, n, w, x, o i
	var g i
	a = l0
b:
	e = 0
	f = i(*S(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))))
	if f == e {
		g = e
		goto a
	}
	if 127 < u(f) {
		h = 0
		goto c
	}
	q = i(*H(p.Add(c, base.MemoryEA(m, v(u(f<<1)), 9500240, 2))))
	h = base.B2i32(8&q != 0)
c:
	if h == 0 {
		goto d
	}
	a = a + 1
	goto b
a:
	return g
d:
	r = i(*B(p.Add(c, u(a))))
	if r == 0 {
		g = e
		goto a
	}
	s = Fn9478(m, a)
	c = m.M
	d = s
e:
	if d == 1 {
		goto f
	}
	j = -1
	k = d + j
	l = i(*S(p.Add(c, base.MemoryEA(m, v(u(a+d+j)), 0, 1))))
	if 127 < u(l) {
		n = 0
		goto g
	}
	t = i(*H(p.Add(c, base.MemoryEA(m, v(u(l<<1)), 9500240, 2))))
	n = base.B2i32(8&t != 0)
g:
	if n != 0 {
		d = k
		goto e
	}
	w = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a+k+1)), 0, 1))) = b(w)
f:
	x = i(*B(p.Add(c, u(a))))
	if x != 0 {
		goto h
	}
	o = 0
i:
	g = o
	goto a
h:
	o = a
	goto i
}
func Fn5331(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, d, j, k, e, l, n, f, o, c, q, r, s, b i
	if l0 != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 521995, 59, 202860)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 11, 786690, d, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
c:
	if l0 != 0 {
		goto d
	}
	e = -1
e:
	if l1 < 0 {
		goto f
	}
	if l1 < e {
		goto g
	}
f:
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 521995, 63, 202860)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 11, 524550, f, f)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return 0
	}
a:
	return 0
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = k
	goto e
g:
	c = 0
	if l0 == c {
		b = c
		goto b
	}
	if l1 < 0 {
		b = c
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q <= l1 {
		b = 0
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+l1<<2)), 0, 4)))
	b = s
b:
	return b
}
func Fn5556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, f, b, c, g, h, j, k, l, n, o, e i
	d = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	c = Fn4142(m, l1, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 529647, 252, 54055)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l1
	Fn2574(m, 11, 119, 173533, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = d
c:
	m.G0 = b + 16
	return e
b:
	l = Fn5551(m, l0, c, l2, l3, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn1109(m, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		e = l
		goto c
	}
a:
	return 0
}
func Fn5561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var b, f, g, h, d, j, c, k, l, n, o, e, q, r, s i
	b = Fn2606(m, l6, l5, l8, l9)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 525348, 131, 37984)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 13, 524294, d, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	c = 0
	k = Fn3057(m, b, c, l7, c, l6)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		e = c
		goto c
	}
	n = Fn5562(m, l0, l1, l2, l3, l4, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn3351(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2608(m, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return e
	}
a:
	return 0
}
func Fn6075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var d, j, a, e, g, h, k, l, f i
	d = 0
	j = m.G0
	a = j - 16
	m.G0 = a
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 15, 1))) = b(d)
	*B(p.Add(c, v(u(a))+14)) = b(d)
	e = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if e&2 == 0 {
		f = d
		goto a
	}
	if e&4 == 0 {
		goto b
	}
	g = 9
	if e&g == g {
		goto b
	}
	h = 0
	k = Fn6073(m, l0, a+14, l2, a+15, h)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k == 0 {
		f = h
		goto a
	}
b:
	*I(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	f = 1
a:
	m.G0 = a + 16
	return f
c:
	return 0
}
func Fn6201(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, e, f, g, j, k, l, n, d, o, b i
	if l0 == 0 {
		return 0
	}
	c = 1
	if l1 == 0 {
		b = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if h == 0 {
		b = c
		goto a
	}
	e = Fn3819(m, l1, 294363)
	a = m.M
	if e != 0 {
		g = e
		goto c
	}
	f = Fn3819(m, l1, 366773)
	a = m.M
	if f == 0 {
		b = c
		goto a
	}
	g = f
c:
	j = Fn3847(m, g, l0+372)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		b = c
		goto a
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	Fn2573(m, 521562, 648, 132692)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	d = 0
	Fn2574(m, 57, 103, d, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn7102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, c, a, e, f, g, h i
	if l0 != 0 {
		goto c
	}
	c = 0
d:
	if l1&7 == 0 {
		goto a
	}
	a = Fn3731(m, 60, 522735, 415)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if a == 0 {
		goto e
	}
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 8))) = 962072676352
	*I(p.Add(b, u(a))) = c
	*I(p.Add(b, v(u(a))+8)) = l1
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 36, 8))) = 4294967295
	*J(p.Add(b, v(u(a))+28)) = 12884901887
e:
	f = Fn7103(m, a, l2)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 0 {
		goto f
	}
	return a
c:
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = d
	goto d
a:
	return 0
b:
	return 0
f:
	Fn7104(m, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn7214(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, g, h, j, e, k, l, n, o, f, q, r, s, c i
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = Fn3815(m, l1, l2, 43428, d, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h == 0 {
		c = b
		goto a
	}
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e == 0 {
		goto d
	}
	k = Fn2799(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = Fn3814(m, l1, l2, 232944, k)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		c = b
		goto a
	}
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if f == 0 {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	r = Fn3814(m, l1, l2, 396023, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		c = b
		goto a
	}
e:
	c = 1
a:
	return c
b:
	return 0
}
func Fn7269(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var h, j, k, l, n, d, e, f, g, a, o, r, q, s i
	h = l2 + -1
	if u(l2) < u(h) {
		j = 0
	} else {
		j = h
	}
	k = 1
	if l2 != 0 {
		l = k
	} else {
		l = l2
	}
	n = i(*S(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 1))))
	d = n
	e = l
	f = l1 + k
	g = l0
	for {
		if l2 == e {
			break
		}
		a = 1
		o = i(*B(p.Add(c, base.MemoryEA(m, v(u(f)), 0, 1))))
		r = d<<(uint(a)%32) | i(u(o)>>7)&a
		*B(p.Add(c, base.MemoryEA(m, v(u(g)), 0, 1))) = b(r)
		d = o
		e = e + a
		f = f + a
		g = g + a
		continue
		break
	}
	if l2 == 16 {
		q = -121
	} else {
		q = 27
	}
	s = d<<1 ^ i(u(n)>>7)&q
	*B(p.Add(c, base.MemoryEA(m, v(u(l0+j)), 0, 1))) = b(s)
	return
}
func Fn7779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, f, c, g, q, d, h, r, j, s, t, e, k, w, x i
	var y, z, l, A i
	n = Fn6065(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		return 0
	}
	f = 0
	if l1 == f {
		d = f
		goto b
	}
	c = l1
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == 0 {
		d = f
		goto b
	}
	q = Fn9471(m, 26906, g)
	a = m.M
	if q != 0 {
		goto f
	}
	d = c
b:
	if d != 0 {
		goto g
	}
	return 1
a:
	return 0
g:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if h == 0 {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	s = Fn4478(m, r, j, h, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s < 1 {
		goto c
	}
	e = 0
h:
	if e == 8 {
		goto d
	}
	k = j + e
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 9506672, 1))))
	*B(p.Add(a, u(k))) = b(x)
	e = e + 1
	goto h
f:
	c = c + 20
	goto e
c:
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 523790, 144, 133011)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 57, 121, l, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
d:
	return 1
	goto d
}
func Fn8160(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, k, l, n, o, c, q, r, s, t, d, w, x i
	var y, e i
	var z j
	_, _ = s, x
	f = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if b == 0 {
		return 0
	}
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	k = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		d = b
		goto a
	}
	n = Fn9373(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		d = b
		goto a
	}
	c = 0
	*I(p.Add(a, v(u(l0))+64)) = c
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i) i)(m, l0, c, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		d = c
		goto a
	}
	if n|k != 0 {
		goto b
	}
	e = l0
c:
	return e
a:
	w = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	if d == 0 {
		goto d
	}
	x = Fn9373(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
d:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
e:
	return 0
b:
	e = 0
	goto c
}
func Fn8178(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, j, k, l i
	_, _ = h, k
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 4)))
	b = l0 + d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = 9687496
	*I(p.Add(a, u(b))) = 9687476
	*I(p.Add(a, v(u(b))+4)) = 9686584
	e = i(*S(p.Add(a, v(u(b))+47)))
	if -1 < e {
		goto a
	}
	f = *I(p.Add(a, v(u(b))+36))
	g = *I(p.Add(a, v(u(b))+44))
	Fn9018(m, f, g&2147483647)
	a = m.M
a:
	*I(p.Add(a, v(u(b))+4)) = 9686480
	h = Fn8423(m, b+8)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn8067(m, b+56)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return b
	}
b:
	return 0
}
func Fn8865(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, d, e, f, b, n, c, g, o, q, r, s, h i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if j == -1 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, v(u(l1))+12))
	f = k
	b = l
c:
	if u(f) <= u(b) {
		h = 0
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n+b<<2)), 0, 4)))
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if base.I32_extend8_s(g) < -64 {
		goto d
	}
	return base.B2i32(u(g&255) < 64)
b:
	d = 0
	*I(p.Add(a, v(u(l1))+12)) = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l1))+16)) = e
	f = e
	b = d
	goto c
a:
	return h
d:
	o = *I(p.Add(a, u(c)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		h = r
		goto a
	}
	return 0
}
func Fn8867(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, n, d, e, f, b, o, g, c, q, h, r, s, t, w i
	var j i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if k == -1 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	n = *I(p.Add(a, v(u(l1))+12))
	f = l
	b = n
c:
	if u(f) <= u(b) {
		j = 0
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+8))
	g = 2
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o+b<<(uint(g)%32))), 0, 4)))
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	h = i(u(q)>>10) & 3
	if h == g {
		goto d
	}
	return base.B2i32(h == 0)
b:
	d = 0
	*I(p.Add(a, v(u(l1))+12)) = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l1))+16)) = e
	f = e
	b = d
	goto c
a:
	return j
d:
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	t = m.T0[s].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		j = t
		goto a
	}
	return 0
}
func Fn8952(m *base.Module) int32 {
	var a i
	a = m.G1
	return a + 0
}
func Fn9084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var g, a, c, d, e, h, j, f i
	g = m.G0
	a = g - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l2
	*I(p.Add(b, v(u(a))+8)) = l1
	c = 1
	d = 2
	e = Fn9145(m, l0, a+8, c, i(u(l3)>>(uint(c)%32))&c|i(u(l3)>>7)&d|i(u(l3)>>3)&12, a+4, a+d)
	b = m.M
	if e == 0 {
		j = *I(p.Add(b, v(u(a))+4))
		f = j
	} else {
		h = m.G1
		*I(p.Add(b, base.MemoryEA(m, v(u(h+28)), 0, 4))) = e
		f = -1
	}
	m.G0 = a + 16
	return f
}
func Fn9349(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, a, c, f, g, h, d i
	e = m.G0
	a = e - 32
	m.G0 = a
	switch l1 {
	case 0:
		c = 0
		goto a
	case 1:
		goto b
	default:
		d = -1
	}
c:
	m.G0 = a + 32
	return d
a:
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8))) = 268435456
	*J(p.Add(b, v(u(a))+16)) = 0
	*I(p.Add(b, v(u(a))+12)) = c
	f = *I(p.Add(b, base.MemoryEA(m, 0, 17689316, 4)))
	if f != 0 {
		goto d
	}
	*I(p.Add(b, k[4])) = 4180
d:
	g = Fn9345(m, l0, a+12, 0)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	d = g >> 31
	goto c
b:
	c = 4181
	goto a
e:
	return 0
}
func Fn9467(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var g, l, h, b, j, c, d, n, o, q, r, s, e, a, t, k i
	var w i
	g = 0
	l = i(*B(p.Add(f, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if l == g {
		e = l1
		a = g
		goto a
	}
	h = l0 + 1
	b = l1
	j = l
b:
	c = j & 255
	d = i(*B(p.Add(f, base.MemoryEA(m, v(u(b)), 0, 1))))
	if d != 0 {
		goto c
	}
	e = b
	a = c
a:
	if u(a+-65) < 26 {
		goto d
	}
	t = a
e:
	k = i(*B(p.Add(f, base.MemoryEA(m, v(u(e)), 0, 1))))
	if u(k+-65) < 26 {
		goto f
	}
	w = k
g:
	return t - w
h:
	e = r
	a = g
	goto a
c:
	if j&255 == d {
		goto i
	}
	if u(c+-65) < 26 {
		goto j
	}
	n = c
k:
	if u(d+-65) < 26 {
		goto l
	}
	o = d
m:
	if n != o {
		e = b
		a = c
		goto a
	}
i:
	q = 1
	r = b + q
	s = i(*B(p.Add(f, base.MemoryEA(m, v(u(h)), 0, 1))))
	if s != 0 {
		h = h + q
		b = r
		j = s
		goto b
	}
	goto h
j:
	n = c | 32
	goto k
l:
	o = d | 32
	goto m
d:
	t = a | 32
	goto e
f:
	w = k | 32
	goto g
}
func Fn9781(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, f, g, h, d, e, j, k i
	a = l1
	if 2147483640 <= u(a) {
		goto c
	}
	if u(a) < 11 {
		goto d
	}
	f = a | 7
	g = Fn9012(m, f+1)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4))) = f + -2147483647
	*I(p.Add(c, u(l0))) = g
	*I(p.Add(c, v(u(l0))+4)) = a
	d = g
e:
	if a == 0 {
		e = d
		goto b
	}
	base.MemoryFill(m, d, l2, a)
	e = d
b:
	j = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(e+a)), 0, 1))) = b(j)
	return l0
c:
	Fn9654(m)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(a)
	if a == 0 {
		e = l0
		goto b
	}
	d = l0
	goto e
a:
	return 0
}
func Fn9782(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, f, g, h, d, e, j, k i
	a = l2
	if 2147483640 <= u(a) {
		goto c
	}
	if u(a) < 11 {
		goto d
	}
	f = a | 7
	g = Fn9012(m, f+1)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4))) = f + -2147483647
	*I(p.Add(c, u(l0))) = g
	*I(p.Add(c, v(u(l0))+4)) = a
	d = g
e:
	if a == 0 {
		e = d
		goto b
	}
	base.MemoryCopy(m, d, l1, a)
	e = d
b:
	j = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(e+a)), 0, 1))) = b(j)
	return l0
c:
	Fn9654(m)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(a)
	if a == 0 {
		e = l0
		goto b
	}
	d = l0
	goto e
a:
	return 0
}
func Fn9801(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, f, o, g, q, e, r, s, h, k i
	var l, t, n j
	d = 0
	l = 0
	c = Fn12990(m, l0)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = l
	f = 1
	*I(p.Add(a, v(u(c))+136)) = f
	*B(p.Add(a, v(u(c))+132)) = b(f)
	*I(p.Add(a, v(u(c))+128)) = d
	*I(p.Add(a, v(u(c))+112)) = d
	o = 8
	*B(p.Add(a, v(u(c))+98)) = b(o)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(d)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = l
	t = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	n = t * 21
	if base.I32_wrap_i64(j(v(n)>>32)) != 0 {
		g = -1
	} else {
		g = base.I32_wrap_i64(n)
	}
	*I(p.Add(a, v(u(c))+80)) = g
	q = 8
	*B(p.Add(a, v(u(c))+98)) = b(q)
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(e)
	*B(p.Add(a, v(u(c))+104)) = b(e)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = 1
	*I(p.Add(a, u(c))) = 9762024
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4))) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(e)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(c))+172)) = h
	if h != 0 {
		k = s
	} else {
		k = c + 164
	}
	*I(p.Add(a, v(u(c))+168)) = k
	return c
}
func Fn9989(m *base.Module, l0 int32) {
	a := m.M
	var g, h, j, e, k, o, c, l, q, d, r, s, f, n i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g == 0 {
	} else {
		h = 0
		j = g
		e = h
		k = h
		for {
			o = *I(p.Add(a, v(u(l0))+4))
			c = o + e
			l = c + 16
			q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
			if q != 1 {
				f = j
			} else {
				d = 0
				*B(p.Add(a, u(l))) = b(d)
				*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = d
				r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
				Fn9058(m, r)
				a = m.M
				*I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4))) = d
				*I(p.Add(a, u(c))) = d
				s = *I(p.Add(a, v(u(l0))+8))
				f = s
			}
			n = k + 1
			if u(n) < u(f) {
				j = f
				e = e + 20
				k = n
				continue
			}
			break
			break
		}
		*I(p.Add(a, v(u(l0))+8)) = 0
	}
	return
}
func Fn9990(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, d, j, o, c, q, r, k, s, t, e, l, n i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == 0 {
	} else {
		g = 0
		h = f
		d = g
		j = g
		for {
			o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
			c = *I(p.Add(a, base.MemoryEA(m, v(u(o+d)), 0, 4)))
			q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
			r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
			if r != 1 {
				e = h
			} else {
				k = 0
				*I(p.Add(a, v(u(c))+12)) = k
				*B(p.Add(a, v(u(c))+16)) = b(k)
				s = *I(p.Add(a, u(c)))
				Fn9058(m, s)
				a = m.M
				t = *I(p.Add(a, v(u(l0))+8))
				e = t
			}
			l = 0
			*B(p.Add(a, v(u(c))+16)) = b(l)
			*I(p.Add(a, v(u(c))+12)) = l
			*J(p.Add(a, u(c))) = 0
			*I(p.Add(a, v(u(c))+8)) = q
			n = j + 1
			if u(n) < u(e) {
				h = e
				d = d + 4
				j = n
				continue
			}
			break
			break
		}
	}
	return
}
func Fn10004(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var e, a, f, g, h, k, l, d, n i
	var o j
	e = m.G0
	a = e - 16
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4))) = l2
	*I(p.Add(c, v(u(a))+8)) = a + 12
	f = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 16, 4)))
	g = m.G1
	h = *I(p.Add(c, base.MemoryEA(m, v(u(g+384)), 0, 4)))
	k = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 28, 4)))
	o = Fn9826(m, h, a+8, a, k, a+7)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		return
	}
	d = f + l1<<4
	n = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(d)), 8, 1))) = b(n)
	*J(p.Add(c, u(d))) = o
	m.G0 = a + 16
	return
}
func Fn10046(m *base.Module, l0 int32, l1 int64, l2 int32, l3 float64) float32 {
	a := m.M
	var c, e, b f
	var g, h, k, l, n, o, q, r, s, d, t, w, x, y, z, A i
	var C j
	c = f(1)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 188, 4)))
	C = m.T0[h].(func(*base.Module, i) j)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if C != l1 {
		b = c
		goto b
	}
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 280, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 156, 4)))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 104, 2))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(u(d)>>3))), 0, 1))))
	if i(u(t)>>(uint(d&7)%32))&1 != 0 {
		b = c
		goto b
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 280, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = Fn13329(m, y, l3, f(0.1))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = e
b:
	return b
a:
	return f(0)
}
func Fn10105(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, l, n, o, q, r, s, t, w, x, y, e, z, A, d i
	var C, D, f, E, g, h, j, b i
	c = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	n = Fn13053(m, l, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		b = c
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+116))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 76, 4)))
	w = Fn25698(m, r, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		b = c
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 144, 4)))
	d = m.T0[A].(func(*base.Module, i, i) i)(m, e, l0+256)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if d == 0 {
		b = c
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if D != 0 {
		goto c
	}
	return 2
a:
	return b
b:
	return 0
c:
	f = 0
	E = *I(p.Add(a, u(d)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if g == 95 {
		goto d
	}
	h = 2
e:
	if g == 37 {
		goto f
	}
	j = h
g:
	b = j
	goto a
d:
	h = f
	goto e
f:
	j = f
	goto g
}
func Fn10685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, f, c, g, h, j, k, e, l, n, o i
	_ = n
	d = 0
	f = m.G0
	c = f - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = d
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(d)
	*J(p.Add(a, v(u(c))+8)) = 1
	*I(p.Add(a, v(u(c))+24)) = c + 28
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 146, 1))))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	j = Fn10683(m, l0, c+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
	e = 0
c:
	l = i(*B(p.Add(a, v(u(l0))+145)))
	n = Fn28812(m, 30, j, e, l, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 15078284
		m.G0 = c + 64
		return l1
	}
a:
	return 0
b:
	e = h
	goto c
}
func Fn10726(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, l, n, o, q, r, s, t, w, x, b, y, z, A, d i
	var C, D, e, f, g, E, F, h, G, J, K, L i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
		goto d
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if k&l != 0 {
		goto a
	}
b:
	b = *I(p.Add(a, v(u(l0))+4))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if y != 1 {
		goto e
	}
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	g = z | A<<16
f:
	E = *I(p.Add(a, v(u(l0))+96))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 146, 1))))
	if F != 0 {
		goto g
	}
	h = 0
h:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 36, 4)))
	K = m.T0[J].(func(*base.Module, i, j, i) i)(m, l1, base.I64_extend_i32_s(g), h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	return K
a:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	return w
d:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if n != 1 {
		goto i
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if o == 0 {
		goto b
	}
	goto a
i:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1690, 1))))
	if r != 1 {
		goto b
	}
	goto a
c:
	return 0
e:
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	C = i(*B(p.Add(a, u(b))))
	D = i(*B(p.Add(a, v(u(b))+1)))
	e = d&255<<16 | C | D<<8
	if d < 0 {
		goto j
	}
	f = e
k:
	g = f
	goto f
j:
	f = e | -16777216
	goto k
g:
	h = E
	goto h
}
func Fn11565(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var d, q, f, r, e, s, g, t, k, w, x, y, l i
	var c, n, o, z j
	d = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	q = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	f = 15060140
	*I(p.Add(a, v(u(l0))+44)) = f
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = f
	*I(p.Add(a, v(u(l0))+28)) = d
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	r = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(r)
	*H(p.Add(a, v(u(l0))+96)) = h(d)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	s = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if s&4096 != 0 {
		g = e
	} else {
		g = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = g
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = n
	t = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(t+384)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = w
	*I(p.Add(a, v(u(k))+8)) = l0
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = l2
	*I(p.Add(a, u(l0))) = 9948728
	x = 8
	*B(p.Add(a, v(u(l0))+98)) = b(x)
	*I(p.Add(a, v(u(l0))+80)) = l3
	if l2 < o {
	} else {
		y = i(*B(p.Add(a, v(u(l0))+107)))
		if y&1 != 0 {
		} else {
			*I(p.Add(a, v(u(l0))+80)) = l3 + 1
		}
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	l = 1
	*B(p.Add(a, v(u(l0))+103)) = b(l)
	*B(p.Add(a, v(u(l0))+64)) = b(l)
	*J(p.Add(a, v(u(l0))+56)) = z
	return l0
}
func Fn12005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, b, h, k, c, l, n, o, q, r, s, d, j, t i
	var w, x, y i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if e == 0 {
		goto a
	}
	f = 0
	g = e
	b = f
	h = f
d:
	k = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k+b)), 0, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	if l != 243 {
		d = g
		goto b
	}
	n = *I(p.Add(a, u(c)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i) i)(m, c, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q == 0 {
		goto e
	}
	return 1
a:
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 688, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	return x
b:
	j = h + 1
	if u(j) < u(d) {
		g = d
		b = b + 4
		h = j
		goto d
	}
	goto a
e:
	s = *I(p.Add(a, v(u(l0))+128))
	d = s
	goto b
c:
	return 0
}
func Fn12028(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, k, l, b, n, o, q, r, s, t, w i
	var x i
	var y j
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 111, 1))))
	if c&12 != 0 {
		goto b
	}
	d = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 188, 4)))
	y = m.T0[e].(func(*base.Module, i) j)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if y&-2305843009213693953 != 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 76, 4)))
	k = Fn25698(m, l0, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
c:
	b = Fn9798(m, 212)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	return 0
b:
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 272, 4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return w
	}
a:
	return 0
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	q = Fn13131(m, b, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
}
func Fn12120(m *base.Module, l0 int32) float64 {
	a := m.M
	var E, q, F, G, H, K, L, r, e, s, N, t, O i
	var g, P, Q, R, w, x, y, S, T, f, h, U, V, W, X, Y d
	var z, Z, A, c, l d
	var n, o, aa, C j
	_ = N
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 128, 4)))
	g = m.T0[G].(func(*base.Module, i) d)(m, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	K = *I(p.Add(a, v(u(l0))+116))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(r)
	if r != 0 {
		l = d(0)
		goto c
	}
	n = base.I64_reinterpret_f64(g)
	e = base.I32_wrap_i64(j(v(n)>>52)) & 2047
	if 63 <= u(e+-969) {
		goto d
	}
	s = e
e:
	N = 0
	R = *D(p.Add(a, base.MemoryEA(m, 0, 9729384, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, 0, 9729392, 8)))
	x = base.F64_add(base.F64_mul(g, R), w)
	y = base.F64_sub(x, w)
	S = *D(p.Add(a, base.MemoryEA(m, 0, 9729408, 8)))
	T = *D(p.Add(a, k[5]))
	f = base.F64_add(base.F64_mul(y, S), base.F64_add(base.F64_mul(y, T), g))
	h = base.F64_mul(f, f)
	U = *D(p.Add(a, base.MemoryEA(m, 0, 9729440, 8)))
	V = *D(p.Add(a, k[6]))
	W = *D(p.Add(a, k[7]))
	X = *D(p.Add(a, k[8]))
	o = base.I64_reinterpret_f64(x)
	t = base.I32_wrap_i64(o) << 4 & 2032
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 9729496, 8)))
	z = base.F64_add(base.F64_mul(base.F64_mul(h, h), base.F64_add(base.F64_mul(f, U), V)), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(f, W), X)), base.F64_add(Y, f)))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(t+i(k[9]))), 0, 8)))
	C = aa + o<<45
	if s != 0 {
		goto f
	}
	Z = Fn11977(m, z, C, o)
	a = m.M
	c = Z
a:
	if base.I64_reinterpret_f64(c)&9223372036854775807 < 9218868437227405312 {
		l = c
		goto c
	}
	Fn13471(m, l0, 936065)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	l = d(0)
c:
	return l
b:
	return d(0)
d:
	if !(969 <= u(e)) {
		c = d(1)
		goto a
	}
	if u(e) < 1033 {
		s = 0
		goto e
	}
	if n == -4503599627370496 {
		c = d(0)
		goto a
	}
	if e == 2047 {
		c = base.F64_add(g, d(1))
		goto a
	}
	if !(-1 < n) {
		P = Fn9792(m, 0)
		a = m.M
		c = P
		goto a
	}
	Q = Fn9791(m, 0)
	a = m.M
	c = Q
	goto a
f:
	A = base.F64_reinterpret_i64(C)
	c = base.F64_add(base.F64_mul(A, z), A)
	goto a
}
func Fn12128(m *base.Module, l0 int32) float64 {
	a := m.M
	var n, k, o, q, r, s, t, l, w, e, g, x, y i
	var c, z, A, C, E, f, h d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 128, 4)))
	c = m.T0[q].(func(*base.Module, i) d)(m, k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+116))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	if l != 0 {
		h = d(0)
		goto c
	}
	w = m.G0
	e = w - 16
	m.G0 = e
	g = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(g) {
		goto d
	}
	if u(g) < 1044381696 {
		f = c
		goto a
	}
	z = Fn11988(m, c, d(0), 0)
	a = m.M
	f = z
a:
	m.G0 = e + 16
	if base.I64_reinterpret_f64(f)&9223372036854775807 < 9218868437227405312 {
		h = f
		goto c
	}
	Fn13471(m, l0, 936065)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	h = d(0)
c:
	return h
b:
	return d(0)
d:
	if !(u(g) < 2146435072) {
		f = base.F64_sub(c, c)
		goto a
	}
	x = Fn11984(m, c, e)
	a = m.M
	A = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	E = Fn11988(m, A, C, x&1)
	a = m.M
	f = E
	goto a
}
func Fn12162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, l, n, c, o, d, q, r, e, s, t, f i
	var w j
	g = 1
	h = Fn12002(m, l0, l1, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if h != 0 {
		f = g
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if n == 0 {
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(o-d) < 24 {
		goto e
	}
	*I(p.Add(a, v(u(c))+4)) = d + 24
	e = d
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = e
	if e != 0 {
		goto a
	}
	f = g
c:
	return f
b:
	return 0
a:
	f = 0
	goto c
d:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6327, 1))))
	if s != 0 {
		goto a
	}
	t = 1
	*B(p.Add(a, v(u(l1))+v(k[10]))) = b(t)
	w = *J(p.Add(a, v(u(l1))+1312))
	*J(p.Add(a, v(u(l1))+v(k[11]))) = w
	goto a
e:
	q = Fn52150(m, c, 24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	e = q
	goto f
}
func Fn12276(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, h, d, e, f, j, g, k i
	if 8 < u(l1) {
		goto c
	}
	c = l0 + 48
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto a
	}
	if b == c {
		goto a
	}
	Fn9058(m, b)
	a = m.M
a:
	*I(p.Add(a, u(l0))) = c
b:
	return 0
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h == l1 {
		goto b
	}
	d = *I(p.Add(a, u(l0)))
	if d != l0+48 {
		f = d
		goto d
	}
	e = 0
	*I(p.Add(a, u(l0))) = e
	f = e
d:
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17901764, 4)))
	g = Fn52207(m, j, f, l1, 1104)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = g
	if g != 0 {
		goto b
	}
	return 1
e:
	return 0
}
func Fn12994(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, j, k, c, l, n, o, q, r, s, f, t, g, e i
	h = m.G0
	d = h - 16
	m.G0 = d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 144, 4)))
	c = m.T0[k].(func(*base.Module, i, i) i)(m, l0, l0+24)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	e = 0
b:
	m.G0 = d + 16
	return e
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 13, 1))))
	if o&32 == 0 {
		e = c
		goto b
	}
	q = *I(p.Add(a, u(c)))
	r = *I(p.Add(a, v(u(c))+4))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	f = Fn28755(m, l1, q, r, s, 15078284, d+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(f)
	if f != 0 {
		goto d
	}
	g = l1
e:
	e = g
	goto b
a:
	return 0
d:
	g = 0
	goto e
}
func Fn13138(m *base.Module, l0 int32) float64 {
	a := m.M
	var c, e, k, l, f, g, n, h, o, j, q, r, s i
	var t d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if e == 0 {
		goto c
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	f = k & l
	g = 0
	*B(p.Add(a, v(u(l0))+106)) = b(base.B2i32(f != g))
	if f == g {
		goto a
	}
b:
	return d(0)
a:
	q = *I(p.Add(a, u(c)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	t = m.T0[r].(func(*base.Module, i) d)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	return t
c:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if n != 1 {
		goto e
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(h)
	if h != 0 {
		goto b
	}
	goto a
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1690, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(j)
	if j != 0 {
		goto b
	}
	goto a
d:
	return d(0)
}
func Fn13195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, f, g, e, h, j, k, b i
	c = 15060140
	d = Fn28756(m, l0+24, l1, l2, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if d != 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4))) = 15
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
		if g == 15060140 {
			b = c
		} else {
			e = *I(p.Add(a, v(u(l0))+44))
			if e != 15060140 {
				b = e
			} else {
				h = m.G1
				j = *I(p.Add(a, base.MemoryEA(m, v(u(h+384)), 0, 4)))
				k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 1752, 4)))
				b = k
			}
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = 4
		*I(p.Add(a, v(u(l0))+252)) = b
	}
	return d
}
func Fn13196(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, j, k, l, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	e = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+384)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1504, 4)))
	if u(d+l2) <= u(g) {
		goto b
	}
	b = 0
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(14844664), 4)))))
	m.T0[h].(func(*base.Module, i, i, i))(m, 1105, 143393, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 1
b:
	k = Fn28767(m, l0+24, l1, l2, 15060140)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		c = 1
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = 6
	c = 0
c:
	return c
a:
	return 0
}
func Fn13276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, h, k, l, c, n, o, q, r, s, t, w, x i
	var y i
	var z j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4)))
	z = m.T0[e].(func(*base.Module, i) j)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if g != 1 {
		goto c
	}
	h = Fn13797(m, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return h
	}
a:
	return 0
c:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if c == 0 {
		goto d
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	q = n & (o ^ -1)
	*B(p.Add(a, u(c))) = b(q)
b:
	t = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	x = m.T0[w].(func(*base.Module, i, j, i) i)(m, l1, z, l&1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return x
d:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if r != 1 {
		goto b
	}
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(s)
	goto b
}
func Fn13282(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, k, e, l, n, o, q, r, c, s, t, w, x, f i
	var g, h, y j
	d = Fn9798(m, 128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 140, 4)))
	g = m.T0[n].(func(*base.Module, i) j)(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+128))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 80, 4)))
	c = Fn12990(m, d)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = g
	*I(p.Add(a, u(c))) = 9948728
	s = 8
	*B(p.Add(a, v(u(c))+98)) = b(s)
	*I(p.Add(a, v(u(c))+80)) = 21
	if g < h {
		goto b
	}
	t = i(*B(p.Add(a, v(u(c))+107)))
	if t&1 != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+80)) = 22
b:
	w = 1
	*B(p.Add(a, v(u(c))+103)) = b(w)
	x = 11
	*B(p.Add(a, v(u(c))+98)) = b(x)
	*I(p.Add(a, u(c))) = 9941924
	*I(p.Add(a, v(u(c))+80)) = r
	y = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8)))
	f = 1
	*B(p.Add(a, v(u(c))+103)) = b(f)
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = y
c:
	return d
a:
	return 0
}
func Fn13283(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, k, e, l, n, o, q, r, c, s, t, w, x, f i
	var g, h, y j
	d = Fn9798(m, 128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 136, 4)))
	g = m.T0[n].(func(*base.Module, i) j)(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+128))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 80, 4)))
	c = Fn12990(m, d)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = g
	*I(p.Add(a, u(c))) = 9948728
	s = 8
	*B(p.Add(a, v(u(c))+98)) = b(s)
	*I(p.Add(a, v(u(c))+80)) = 21
	if g < h {
		goto b
	}
	t = i(*B(p.Add(a, v(u(c))+107)))
	if t&1 != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+80)) = 22
b:
	w = 1
	*B(p.Add(a, v(u(c))+103)) = b(w)
	x = 12
	*B(p.Add(a, v(u(c))+98)) = b(x)
	*I(p.Add(a, u(c))) = 9941924
	*I(p.Add(a, v(u(c))+80)) = r
	y = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8)))
	f = 1
	*B(p.Add(a, v(u(c))+103)) = b(f)
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = y
c:
	return d
a:
	return 0
}
func Fn13611(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, j, k, d, l, n, o, q, r, c i
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 84, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 3 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 544, 4)))
	o = m.T0[n].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = o
b:
	m.G0 = b + 16
	return c
c:
	if l1 == 1 {
		c = 0
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l1
	Fn52178(m, 1241, 0, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = 1
		goto b
	}
a:
	return 0
}
func Fn13847(m *base.Module, l0 int32) {
	a := m.M
	var g, h, j, e, k, o, c, l, q, d, r, s, f, n i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g == 0 {
	} else {
		h = 0
		j = g
		e = h
		k = h
		for {
			o = *I(p.Add(a, v(u(l0))+4))
			c = o + e
			l = c + 16
			q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
			if q != 1 {
				f = j
			} else {
				d = 0
				*B(p.Add(a, u(l))) = b(d)
				*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = d
				r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
				Fn9058(m, r)
				a = m.M
				*I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4))) = d
				*I(p.Add(a, u(c))) = d
				s = *I(p.Add(a, v(u(l0))+8))
				f = s
			}
			n = k + 1
			if u(n) < u(f) {
				j = f
				e = e + 36
				k = n
				continue
			}
			break
			break
		}
		*I(p.Add(a, v(u(l0))+8)) = 0
	}
	return
}
func Fn13927(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, d, c, g, h, k, l, n i
	var e, o j
	f = m.G0
	d = 16
	c = f - d
	m.G0 = c
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l0
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(g)
	*I(p.Add(a, v(u(c))+8)) = c + 15
	*I(p.Add(a, v(u(c))+4)) = c
	Fn13948(m, l1, c+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		k = i(m.ExcTag)
		o = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if -1 < l {
		} else {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			Fn9058(m, n)
			a = m.M
		}
		{
			m.ExcTag = u(k)
			m.ExcVals[0] = v(o)
			m.ExcPending = 1
		}
		return
	}
	m.G0 = c + 16
	return
}
func Fn14327(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, k j
	var l, c, n, o, d, q, r, e, s, t, w, x, y i
	f = Fn7923(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	d = m.T0[o].(func(*base.Module, i) i)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+68)) = 0
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 1))))
	if r != 1 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+76))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	m.T0[t].(func(*base.Module, i))(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	g = Fn7923(m)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = 1
		*B(p.Add(a, v(u(l0))+32)) = b(y)
		h = *J(p.Add(a, v(u(l0))+40))
		*J(p.Add(a, v(u(l0))+40)) = g - f + h
		k = *J(p.Add(a, v(u(l0))+16))
		*J(p.Add(a, v(u(l0))+16)) = k + 1
		return d
	}
a:
	return 0
}
func Fn14718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, d, e, b, j, k, l, c i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(6288), 4)))))
	if h == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = -1
	d = l1 + -146
	if 3 < u(d) {
		goto b
	}
	if d == 2 {
		goto b
	}
	b = l1
a:
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 48, 4)))
	m.T0[k].(func(*base.Module, i, i, i))(m, l0, b, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	c = b
c:
	return c
b:
	if l1 != 0 {
		goto f
	}
	b = 196
	goto a
d:
	e = l1 + -146
	if 3 < u(e) {
		goto g
	}
	if e != 2 {
		b = l1
		goto a
	}
g:
	if l1 == 196 {
		b = l1
		goto a
	}
	c = l1
	goto c
f:
	if l1 != 196 {
		c = l1
		goto c
	}
	b = l1
	goto a
e:
	return 0
}
func Fn14721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, n, o, q, e, r, f, s, t, g, w, h, j, c, d, k i
	var x i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 176, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 1))) = b(base.B2i32(n != 0))
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 180, 4)))
	e = m.T0[q].(func(*base.Module, i, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e != 0 {
		c = e
		d = 2
		goto b
	}
	f = 0
	s = i(*B(p.Add(a, v(u(l0))+464)))
	if s != 1 {
		c = f
		d = f
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+8))
	g = Fn28181(m, l1, t, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	*B(p.Add(a, v(u(l0))+464)) = b(h)
	if g != 0 {
		goto c
	}
	j = h
d:
	c = g
	d = j
b:
	k = *I(p.Add(a, v(u(l0))+8))
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1690, 1))) = b(x)
	*B(p.Add(a, v(u(k))+1689)) = b(d)
	return c
a:
	return 0
c:
	j = 2
	goto d
}
func Fn14725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, n, o, q, e, r, f, s, t, w, g, x, h, j, c, d i
	var k, y i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 176, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 1))) = b(base.B2i32(n != 0))
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 416, 4)))
	e = m.T0[q].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e != 0 {
		c = e
		d = 2
		goto b
	}
	f = 0
	s = i(*B(p.Add(a, v(u(l0))+464)))
	if s != 1 {
		c = f
		d = f
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+8))
	w = *I(p.Add(a, v(u(l0))+276))
	g = Fn28181(m, l1, t, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	*B(p.Add(a, v(u(l0))+464)) = b(h)
	if g != 0 {
		goto c
	}
	j = h
d:
	c = g
	d = j
b:
	k = *I(p.Add(a, v(u(l0))+8))
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1690, 1))) = b(y)
	*B(p.Add(a, v(u(k))+1689)) = b(d)
	return c
a:
	return 0
c:
	j = 2
	goto d
}
func Fn14786(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, q, r, e, s, f, t, g, w, x, h, y, j, k, c i
	var d, l, z i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 176, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 1))) = b(base.B2i32(o != 0))
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 124, 4)))
	e = m.T0[r].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e != 0 {
		c = e
		d = 2
		goto b
	}
	f = 0
	t = i(*B(p.Add(a, v(u(l0))+464)))
	if t != 1 {
		c = f
		d = f
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+8))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 4)))
	x = *I(p.Add(a, v(u(l0))+276))
	h = Fn28181(m, w, g, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	*B(p.Add(a, v(u(l0))+464)) = b(j)
	if h != 0 {
		goto c
	}
	k = j
d:
	c = h
	d = k
b:
	l = *I(p.Add(a, v(u(l0))+8))
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1690, 1))) = b(z)
	*B(p.Add(a, v(u(l))+1689)) = b(d)
	return c
a:
	return 0
c:
	k = 2
	goto d
}
func Fn14805(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, q, r, e, s, f, t, g, w, x, h, y, j, k, c i
	var d, l, z i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 176, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 1))) = b(base.B2i32(o != 0))
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 212, 4)))
	e = m.T0[r].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e != 0 {
		c = 2
		d = e
		goto b
	}
	f = 0
	t = i(*B(p.Add(a, v(u(l0))+464)))
	if t != 1 {
		c = f
		d = f
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+8))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 4)))
	x = *I(p.Add(a, v(u(l0))+276))
	h = Fn28181(m, w, g, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	*B(p.Add(a, v(u(l0))+464)) = b(j)
	if h != 0 {
		goto c
	}
	k = j
d:
	c = k
	d = h
b:
	l = *I(p.Add(a, v(u(l0))+8))
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1690, 1))) = b(z)
	*B(p.Add(a, v(u(l))+1689)) = b(c)
	return d
a:
	return 0
c:
	k = 2
	goto d
}
func Fn14817(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, h, k, l, n, o, q, r, s, f, c, j, d, t, w i
	var x, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 496, 4)))
	if g != -1 {
		j = g
		goto c
	}
	h = 0
	k = *I(p.Add(a, v(u(b))+332))
	if k != 0 {
		f = b
		c = h
		goto b
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1699, 1))))
	if l != 0 {
		f = b
		c = h
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17818748, 4)))
	o = *I(p.Add(a, v(u(b))+196))
	q = Fn44786(m, n, o, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	s = *I(p.Add(a, u(l1)))
	f = s
	c = q
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 496, 4))) = c
	j = c
c:
	d = 0
	if j == d {
		e = d
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5180, 4)))
	if t != 2 {
		e = d
		goto a
	}
	w = i(*B(p.Add(a, v(u(l0))+1442)))
	if w&4 == 0 {
		e = d
		goto a
	}
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18379848), 4)))))
	e = base.B2i32(x != 1)
a:
	return e
d:
	return 0
}
func Fn15226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, c, k, q, l, e, d, f, r, D, s, E, t, w, h, g i
	var x, F, G, j, H, y, K, L, N, n, o, O, z, A i
	C = m.G0
	c = C - 16
	m.G0 = c
	k = l1 + 4
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if q != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = h
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if x != 0 {
		z = x
		A = 0
		goto d
	}
	Fn15480(m, c, l1, l3, l4, l5)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	j = *I(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = G
	*I(p.Add(a, u(g))) = j
	H = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if y == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = y
f:
	K = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, K, j)
	a = m.M
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = L + 1
	N = *I(p.Add(a, u(c)))
	n = 0
	*I(p.Add(a, u(c))) = n
	o = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = n
	if o == n {
		goto g
	}
	O = i(*B(p.Add(a, v(u(c))+8)))
	if O != 1 {
		goto h
	}
	Fn15483(m, o+16)
	a = m.M
h:
	Fn9018(m, o, 40)
	a = m.M
g:
	z = N
	A = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(A)
	*I(p.Add(a, u(l0))) = z
	m.G0 = c + 16
	return
c:
	e = k
	f = q
	l = e
	d = f
b:
	r = d + 16
	D = Fn15126(m, l2, r)
	a = m.M
	if -1 < base.I32_extend8_s(D) {
		goto i
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if s != 0 {
		e = d
		f = s
		l = e
		d = f
		goto b
	}
	h = d
	g = d
	goto a
j:
	h = d
	g = t
	goto a
i:
	E = Fn15126(m, r, l2)
	a = m.M
	if -1 < base.I32_extend8_s(E) {
		h = d
		g = l
		goto a
	}
	t = d + 4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if w != 0 {
		e = t
		f = w
		l = e
		d = f
		goto b
	}
	goto j
e:
	return
}
func Fn15519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, c, b, g, h, j, k, l, n, o, d, q, e i
	f = m.G0
	c = f - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l3
	b = Fn3356(m, l4, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	e = 1
d:
	m.G0 = c + 16
	return e
c:
	h = Fn2588(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h < 1 {
		d = 1
		goto b
	}
	k = Fn4637(m, b, 4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k < 1 {
		d = 1
		goto b
	}
	n = Fn2589(m, b, l2, c+12, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = base.B2i32(n < 1)
b:
	Fn3351(m, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		e = d
		goto d
	}
a:
	return 0
}
func Fn15811(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, h, j, k, b, d, l, n, o, f, q, r, g i
	e = 0
	c = Fn26321(m, e, l0+68, 7)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		g = e
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	b = l0 + 177
	d = 0
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b+-29)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+-25)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	f = m.T0[o].(func(*base.Module, i, i, i, i) i)(m, l, n, b+-21, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f|d == 0 {
		b = b + 32
		d = d + 1
		goto c
	}
	Fn26325(m, 0, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = base.B2i32(f != 0)
b:
	return g
a:
	return 0
}
func Fn15866(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, S, h, T, n, U, D, j, e, o, q, k, V, r, s i
	var l, W, E, t, F, w, X, G, x, H, y, Y, d, z, Z, aa i
	var f, ab, A, J, K, L, N, ac, O, P, Q, ad, C, ae, af, R i
	_, _ = T, ab
	g = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17822324, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	h = *I(p.Add(a, v(u(c))+4))
	T = base.B2i32(h < g)
	if h < g {
		goto e
	}
	n = h
f:
	if n == 0 {
		goto b
	}
	U = *I(p.Add(a, v(u(c))+8))
	if h < g {
		goto g
	}
	D = c + 8
h:
	j = g
i:
	e = D + j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if o == q {
		goto j
	}
	k = 0
	if o == k {
		d = k
		goto a
	}
	if q == 0 {
		d = k
		goto a
	}
	V = Fn9471(m, o, q)
	a = m.M
	if V != 0 {
		d = k
		goto a
	}
j:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if r == s {
		goto k
	}
	l = 0
	if r == l {
		d = l
		goto a
	}
	if s == 0 {
		d = l
		goto a
	}
	W = Fn9471(m, r, s)
	a = m.M
	if W != 0 {
		d = l
		goto a
	}
k:
	E = *I(p.Add(a, u(e)))
	if E != 0 {
		goto l
	}
	t = 9359917
m:
	F = *I(p.Add(a, u(l0)))
	if F != 0 {
		goto n
	}
	w = 9359917
o:
	if t == w {
		goto c
	}
	X = Fn9471(m, t, w)
	a = m.M
	if X == 0 {
		goto c
	}
	z = 0
d:
	if z == 0 {
		goto p
	}
	if l1 == 0 {
		goto q
	}
	Z = base.I32_div_s(j, i(60))
	aa = *I(p.Add(a, v(u(c))+8))
	f = *I(p.Add(a, v(u(c))+4))
	ab = base.B2i32(f < 0)
	if f < 0 {
		goto r
	}
	A = c + 8
s:
	J = 60
	K = Z * J
	L = A + K
	N = L + J
	ac = *I(p.Add(a, v(u(c))+12))
	if f < 0 {
		goto t
	}
	O = f
u:
	P = O * 60
	if N == A+P {
		C = f
		goto v
	}
	Q = P - K + -63
	if Q == 0 {
		goto w
	}
	base.MemoryCopy(m, L, N, Q)
w:
	ad = *I(p.Add(a, v(u(c))+4))
	C = ad
v:
	if C < 0 {
		goto x
	}
	*I(p.Add(a, v(u(c))+4)) = C + -1
y:
	return
b:
	return
e:
	n = S
	goto f
g:
	D = U
	goto h
p:
	R = j + 60
	if n*60 != R {
		j = R
		goto i
	}
	goto b
a:
	z = d
	goto d
c:
	G = *I(p.Add(a, v(u(e))+32))
	if G != 0 {
		goto z
	}
	x = 9359917
A:
	H = *I(p.Add(a, v(u(l0))+32))
	if H != 0 {
		goto B
	}
	y = 9359917
C:
	if x != y {
		goto D
	}
	z = 1
	goto d
l:
	t = E
	goto m
n:
	w = F
	goto o
D:
	Y = Fn9471(m, x, y)
	a = m.M
	d = base.B2i32(Y == 0)
	goto a
z:
	x = G
	goto A
B:
	y = H
	goto C
q:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e+56)), 0, 1))) = b(af)
	return
r:
	A = aa
	goto s
t:
	O = ac
	goto u
x:
	ae = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = ae + -1
	goto y
}
func Fn15867(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, f, g, c, h, q, j, k, l, r, e, s i
	_ = o
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	o = base.B2i32(b < 0)
	if b < 0 {
		d = n
	} else {
		d = l0 + 8
	}
	f = 60
	g = l1 * f
	c = d + g
	h = c + f
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b < 0 {
		j = q
	} else {
		j = b
	}
	k = j * 60
	if h == d+k {
		e = b
	} else {
		l = k - g + -63
		if l == 0 {
		} else {
			base.MemoryCopy(m, c, h, l)
		}
		r = *I(p.Add(a, v(u(l0))+4))
		e = r
	}
	if e < 0 {
		s = *I(p.Add(a, v(u(l0))+12))
		*I(p.Add(a, v(u(l0))+12)) = s + -1
		return c
	}
	*I(p.Add(a, v(u(l0))+4)) = e + -1
	return c
}
func Fn15869(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, f, g, c, h, q, j, k, l, r, e, s i
	_ = o
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	o = base.B2i32(b < 0)
	if b < 0 {
		d = n
	} else {
		d = l0 + 8
	}
	f = 36
	g = l1 * f
	c = d + g
	h = c + f
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b < 0 {
		j = q
	} else {
		j = b
	}
	k = j * 36
	if h == d+k {
		e = b
	} else {
		l = k - g + -36
		if l == 0 {
		} else {
			base.MemoryCopy(m, c, h, l)
		}
		r = *I(p.Add(a, v(u(l0))+4))
		e = r
	}
	if e < 0 {
		s = *I(p.Add(a, v(u(l0))+12))
		*I(p.Add(a, v(u(l0))+12)) = s + -1
		return c
	}
	*I(p.Add(a, v(u(l0))+4)) = e + -1
	return c
}
func Fn16266(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, l, e, n, o, q, f, r, g, s, t, c, w, x, y, b i
	var z, A i
	var h, C, D j
	_, _, _, _, _ = o, q, t, z, A
	d = 17823660
	l = i(*B(p.Add(a, base.MemoryEA(m, 17823660, 0, 1))))
	if l&15 != 0 {
		goto b
	}
	e = 0
	n = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if n == e {
		goto c
	}
b:
	o = Fn9547(m, d, 0)
	a = m.M
c:
	q = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17823744, 4)))
	r = *I(p.Add(a, k[12]))
	g = l1 | base.B2i32(u(f) <= u(r))
	if g != 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = s + 1
a:
	A = Fn9550(m, 17823660)
	a = m.M
	return g
d:
	t = 0
	c = f + 1
	*I(p.Add(a, k[13])) = c
	w = *I(p.Add(a, k[14]))
	if u(c) <= u(w) {
		goto a
	}
	x = 0
	*I(p.Add(a, k[14])) = c
	y = m.G0
	b = y - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	h = 1000000000
	z = Fn9115(m, x, h, b+8)
	a = m.M
	C = *J(p.Add(a, v(u(b))+8))
	D = base.I64_div_u_s(C, h)
	m.G0 = b + 16
	*U(p.Add(a, base.MemoryEA(m, 0, 17823756, 4))) = u(D)
	goto a
}
func Fn16621(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, l, n, f, g, o, h, q, r, s, t i
	var k j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if b == -1 {
	} else {
		c = *I(p.Add(a, v(u(l0))+40))
		d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4)))
		e = d + b<<3
		l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		if l == 0 {
		} else {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 560, 4)))
			if n == b {
			} else {
				k = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
				f = base.I32_wrap_i64(k)
				if f == 0 {
				} else {
					g = base.I32_wrap_i64(j(v(k)>>30)) & -4
					if g == 0 {
					} else {
						o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
						base.MemoryCopy(m, o, f, g)
					}
				}
				*I(p.Add(a, v(u(c))+560)) = b
			}
		}
	}
	h = *I(p.Add(a, v(u(l0))+28))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		return 0
	}
	return s
}
func Fn17408(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, k, l, n, o, q, r, s, t, w, x i
	var b, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 168, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 15 {
		goto b
	}
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 168, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 252 {
		goto b
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 168, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 254 {
		goto c
	}
b:
	s = Fn28892(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 13 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
	if x != 0 {
		goto d
	}
	b = l1 + 16
e:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	return base.B2i32(c == 254) | base.B2i32(c == 15)
c:
	return 0
a:
	return 0
d:
	b = w + 8
	goto e
}
func Fn17410(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, b, d, j, e, k, l, n, o, q, f, r, s, t, w i
	var x, y, g, z i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if h == 0 {
		goto a
	}
	c = 0
	b = c
	d = c
d:
	j = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j+b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 116, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 1 {
		goto c
	}
	q = *I(p.Add(a, v(u(l0))+116))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q+b)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 652, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t == 0 {
		goto c
	}
	x = *I(p.Add(a, v(u(l0))+116))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+b)), 0, 4)))
	return y
a:
	return 0
c:
	g = d + 1
	z = *I(p.Add(a, v(u(l0))+128))
	if u(g) < u(z) {
		b = b + 4
		d = g
		goto d
	}
	goto a
b:
	return 0
}
func Fn17610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, k, c, h, b, l, n, o, q, r, s, t, w, x, d, y i
	var z, e, f j
	g = 0
	k = m.G0
	c = k - 64
	m.G0 = c
	h = 0
	b = Fn17578(m, c, h, 1024, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = Fn17579(m, l1, l2, l3, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		d = g
		goto c
	}
	q = Fn17580(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		d = g
		goto c
	}
	s = Fn17611(m, l0, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if y == 0 {
		goto d
	}
	f = 0
	*J(p.Add(a, u(b))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = f
d:
	Fn17598(m, b)
	a = m.M
	Fn17563(m, b+32)
	a = m.M
	m.G0 = c + 64
	return d
a:
	w = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if x == 0 {
		goto e
	}
	e = 0
	*J(p.Add(a, u(b))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = e
e:
	Fn17598(m, b)
	a = m.M
	Fn17563(m, b+32)
	a = m.M
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
b:
	return 0
	goto b
}
func Fn17724(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var n, b, c, o, q, r, d i
	var e, f, g, s, h, k, l j
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = n - base.I32_wrap_i64(l1)<<3
	*I(p.Add(a, v(u(l0))+12)) = b
	e = 4398046512844
	if l1 == 0 {
		l = e
		goto a
	}
	f = l1
	g = e
	c = b
b:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	h = (s ^ g) * 1099511628211
	k = f + -1
	if base.B2i32(k == 0) == 0 {
		f = k
		g = h
		c = c + 8
		goto b
	}
	l = h
a:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if 7 < o-b {
		d = b
		goto c
	}
	Fn17721(m, l0, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	r = *I(p.Add(a, v(u(l0))+12))
	d = r
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = l
	*I(p.Add(a, v(u(l0))+12)) = d + 8
	return 1
d:
	return 0
}
func Fn17913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, a, c, f, g, k, l, n, o, q, r, s i
	var d, t, w j
	_, _ = o, r
	e = m.G0
	a = e - 32
	m.G0 = a
	c = a + 24
	d = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 8))) = d
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(b, u(c))) = f
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = d
	t = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(b, v(u(a))+8)) = t
	g = 1029
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 30, 2))) = h(g)
	k = Fn17917(m, l0, a+8, l2, l3)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	r = Fn17561(m, a+8)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = a + 32
	return k
b:
	n = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	o = Fn17561(m, a+8)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn17950(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	b := m.M
	var e, a, c, f, g, k, l, n, o, q, r, s i
	var d, t, w j
	_, _ = o, r
	e = m.G0
	a = e - 32
	m.G0 = a
	c = a + 24
	d = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 8))) = d
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(b, u(c))) = f
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = d
	t = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(b, v(u(a))+8)) = t
	g = 1029
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 30, 2))) = h(g)
	k = Fn17951(m, l0, a+8, l2, l3)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	r = Fn17561(m, a+8)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = a + 32
	return k
b:
	n = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	o = Fn17561(m, a+8)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn18063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, a, c, f, g, k, l, n, o, q, r, s i
	var d, t, w j
	_, _ = o, r
	e = m.G0
	a = e - 32
	m.G0 = a
	c = a + 24
	d = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 8))) = d
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(b, u(c))) = f
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = d
	t = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(b, v(u(a))+8)) = t
	g = 1029
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 30, 2))) = h(g)
	k = Fn18064(m, l0, a+8, l2, l3)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	r = Fn17561(m, a+8)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = a + 32
	return k
b:
	n = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	o = Fn17561(m, a+8)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn18088(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, h, g, k, l i
	var c, d j
	_ = k
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if e == f {
		goto a
	}
	b = e
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	if l2 == h {
		goto c
	}
	g = b + 36
	if g != f {
		b = g
		goto b
	}
a:
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = c
	return
c:
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = d
	k = Fn17592(m, l0, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
	return
}
func Fn18125(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var n, b, c, o, q, r, d i
	var e, f, g, s, h, k, l j
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = n - base.I32_wrap_i64(l1)<<3
	*I(p.Add(a, v(u(l0))+12)) = b
	e = 4398046512844
	if l1 == 0 {
		l = e
		goto a
	}
	f = l1
	g = e
	c = b
b:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	h = (s ^ g) * 1099511628211
	k = f + -1
	if base.B2i32(k == 0) == 0 {
		f = k
		g = h
		c = c + 8
		goto b
	}
	l = h
a:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if 7 < o-b {
		d = b
		goto c
	}
	Fn18082(m, l0, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	r = *I(p.Add(a, v(u(l0))+12))
	d = r
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = l
	*I(p.Add(a, v(u(l0))+12)) = d + 8
	return 1
d:
	return 0
}
func Fn18227(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, l, n, c j
	var o, q, f, r, s, t, e, g, w, x, y, h, k, z, A, C i
	var D, E, F i
	d = 0
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(o)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 132, 4)))
	l = m.T0[s].(func(*base.Module, i) j)(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	e = base.I32_wrap_i64(l)
	if e == 0 {
		c = d
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+116))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 106, 1))))
	if x != 0 {
		c = d
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if u(y) <= u(e) {
		c = d
		goto a
	}
	h = e << 2
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g+h)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 132, 4)))
	n = m.T0[A].(func(*base.Module, i) j)(m, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *I(p.Add(a, v(u(l0))+116))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+h)), 0, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(F)
	c = n
a:
	return c
b:
	return 0
}
func Fn18257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, j, k, l, n, o, q, r, s, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if d != 1 {
		c = 0
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = Fn9693(m, 128, f, 9685386)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if b != 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = 0
	return 1
a:
	return c
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1736, 4)))
	n = Fn11994(m, b, j, k, l, 4, 3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+116))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = n
	r = Fn12001(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = r
		goto a
	}
b:
	return 0
}
func Fn18274(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, h, k, l, d, n, o, q i
	var r, e j
	c = Fn12006(m, l0, l1, 0, -1, 1, 15)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if c != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 15060140
	g = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(g)
	h = *I(p.Add(a, base.MemoryEA(m, 88, 15060140, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	r = j(*U(p.Add(a, base.MemoryEA(m, v(u(l)), 80, 4))))
	e = 1
	d = h * base.I32_wrap_i64(j(v(r+e)>>(uint(e)%64)))
	*I(p.Add(a, v(u(l0))+80)) = d
	if 65535 < u(d) {
		goto c
	}
	n = 15
	*B(p.Add(a, v(u(l0))+98)) = b(n)
	return c
a:
	return c
b:
	return 0
c:
	if !(16777215 < u(d)) {
		o = 250
		*B(p.Add(a, v(u(l0))+98)) = b(o)
		return c
	}
	q = 251
	*B(p.Add(a, v(u(l0))+98)) = b(q)
	goto a
}
func Fn18724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, k, l, n, o, q i
	var r, b j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 3 {
		r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = r
		return 0
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 1))))
	if g != 0 {
		goto c
	}
	h = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 2 {
		goto c
	}
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if b < 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = b
	return 0
a:
	return 0
b:
	return 1
c:
	Fn18714(m, l3, l1, 16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
d:
	Fn18714(m, l3, l1, 28)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, k, l, n, o, q i
	var r, b j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 2 {
		r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = r
		return 0
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 1))))
	if g != 0 {
		goto c
	}
	h = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 3 {
		goto c
	}
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if b < 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = b
	return 0
a:
	return 0
b:
	return 1
c:
	Fn18714(m, l3, l1, 16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
d:
	Fn18714(m, l3, l1, 28)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18813(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var h, j, c, e, f, k, l, b, g i
	var n, o, q, r, s d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if h == 0 {
		goto a
	}
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	j = *I(p.Add(a, v(u(l0))+76))
	c = j
	e = h
b:
	f = i(u(e) >> 1)
	k = c + f<<4
	o = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	l = base.F64_lt(n, o)
	if l != 0 {
		goto c
	}
	b = k + 16
d:
	if l != 0 {
		goto e
	}
	g = e + (f ^ -1)
f:
	if g != 0 {
		c = b
		e = g
		goto b
	}
	if b != j {
		goto g
	}
a:
	q = *D(p.Add(a, v(u(l0))+16))
	return base.F64_sub(d(1), q)
g:
	r = *D(p.Add(a, v(u(l0))+16))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 8)))
	return base.F64_sub(base.F64_sub(d(1), r), s)
c:
	b = c
	goto d
e:
	g = f
	goto f
}
func Fn18820(m *base.Module, l0 int32) {
	a := m.M
	var g, h, j, e, k, o, c, l, q, d, r, s, f, n i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g == 0 {
	} else {
		h = 0
		j = g
		e = h
		k = h
		for {
			o = *I(p.Add(a, v(u(l0))+4))
			c = o + e
			l = c + 16
			q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
			if q != 1 {
				f = j
			} else {
				d = 0
				*B(p.Add(a, u(l))) = b(d)
				*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = d
				r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
				Fn9058(m, r)
				a = m.M
				*I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4))) = d
				*I(p.Add(a, u(c))) = d
				s = *I(p.Add(a, v(u(l0))+8))
				f = s
			}
			n = k + 1
			if u(n) < u(f) {
				j = f
				e = e + 32
				k = n
				continue
			}
			break
			break
		}
		*I(p.Add(a, v(u(l0))+8)) = 0
	}
	return
}
func Fn18843(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var l, n, c, e, f, o, q, b, g i
	var h, k j
	var r, s, t d
	_ = q
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if l == 0 {
		goto a
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	n = *I(p.Add(a, v(u(l0))+76))
	c = n
	e = l
b:
	f = i(u(e) >> 1)
	o = c + f<<4
	k = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	q = base.B2i32(v(h) < v(k))
	if v(h) < v(k) {
		goto c
	}
	b = o + 16
d:
	if v(h) < v(k) {
		goto e
	}
	g = e + (f ^ -1)
f:
	if g != 0 {
		c = b
		e = g
		goto b
	}
	if b != n {
		goto g
	}
a:
	r = *D(p.Add(a, v(u(l0))+16))
	return base.F64_sub(d(1), r)
g:
	s = *D(p.Add(a, v(u(l0))+16))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 8)))
	return base.F64_sub(base.F64_sub(d(1), s), t)
c:
	b = c
	goto d
e:
	g = f
	goto f
}
func Fn18857(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var l, n, c, e, f, o, q, b, g i
	var h, k j
	var r, s, t d
	_ = q
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if l == 0 {
		goto a
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	n = *I(p.Add(a, v(u(l0))+76))
	c = n
	e = l
b:
	f = i(u(e) >> 1)
	o = c + f<<4
	k = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	q = base.B2i32(h < k)
	if h < k {
		goto c
	}
	b = o + 16
d:
	if h < k {
		goto e
	}
	g = e + (f ^ -1)
f:
	if g != 0 {
		c = b
		e = g
		goto b
	}
	if b != n {
		goto g
	}
a:
	r = *D(p.Add(a, v(u(l0))+16))
	return base.F64_sub(d(1), r)
g:
	s = *D(p.Add(a, v(u(l0))+16))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 8)))
	return base.F64_sub(base.F64_sub(d(1), s), t)
c:
	b = c
	goto d
e:
	g = f
	goto f
}
func Fn19093(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, k, l, b, n, o, q, r, s, t, w i
	var x i
	var y j
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 111, 1))))
	if c&4 != 0 {
		goto b
	}
	d = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 188, 4)))
	y = m.T0[e].(func(*base.Module, i) j)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if y&-2305843009213693953 != 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 76, 4)))
	k = Fn25698(m, l0, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
c:
	b = Fn9798(m, 212)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	return 0
b:
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 272, 4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return w
	}
a:
	return 0
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	q = Fn13131(m, b, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
}
func Fn19121(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, k, c, l, n, o, q, r, s, t, w i
	var x i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 1))))
	if d != 0 {
		goto a
	}
	e = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+384)), 0, 4)))
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 684, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, l0, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+164))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	if l != 0 {
		goto a
	}
	n = 0
	*B(p.Add(a, v(u(l0))+106)) = b(n)
	o = *I(p.Add(a, u(c)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 156, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	return r
a:
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 680, 4)))
	m.T0[w].(func(*base.Module, i))(m, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return 0
	}
b:
	return 0
}
func Fn19148(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, j, k, l, n, o, c, q, r, d i
	e = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+384)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 684, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, l0, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 680, 4)))
	m.T0[n].(func(*base.Module, i))(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	d = 0
b:
	return d & 1
c:
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 190, 1))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 1))))
	if q != 1 {
		d = c
		goto b
	}
	if c&1 != 0 {
		d = c
		goto b
	}
	r = 1
	*B(p.Add(a, v(u(l0))+106)) = b(r)
	goto d
a:
	return 0
}
func Fn19167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d, f, g, h, j, k, l, n i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b != l0 {
		goto b
	}
	*I(p.Add(a, u(l1))) = 0
b:
	if b != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if u(c) < 2 {
		goto c
	}
	*I(p.Add(a, u(l1))) = l0
	*I(p.Add(a, v(u(l0))+92)) = c + -1
a:
	return 0
c:
	e = *I(p.Add(a, v(u(l0))+84))
	if e == 0 {
		*I(p.Add(a, v(u(l0))+84)) = 8
		goto a
	}
	d = 0
	*I(p.Add(a, v(u(l0))+84)) = d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if g == d {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	m.T0[j].(func(*base.Module, i))(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	l = *I(p.Add(a, v(u(l0))+120))
	Fn25501(m, l)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto a
	}
d:
	return 0
}
func Fn19281(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, d, l, n, h, j, b, o, q, r, s, t, k, e i
	var w, x, y, z i
	_ = s
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, v(u(l0))+20)) = c
	f = *I(p.Add(a, v(u(l0))+8))
	g = *I(p.Add(a, v(u(l0))+12))
	if f == g {
		b = c
		goto a
	}
	d = f
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if n == 0 {
		goto d
	}
	h = d + 4
	if h == g {
		b = c
		goto a
	}
	d = h
	goto c
a:
	o = *I(p.Add(a, v(u(l0))+24))
	if b == o {
		e = b
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	s = Fn13846(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+24)) = k
	e = k
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	return y
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	*I(p.Add(a, v(u(l0))+20)) = j
	b = j
	goto a
b:
	return 0
}
func Fn19720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	a := m.M
	var o, q, c, f, g, r j
	var s, k, d, t, w, e, x, l, y, z, n i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = o
	s = 12
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	k = 15060140
	*I(p.Add(a, v(u(l0))+44)) = k
	d = 0
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = k
	*I(p.Add(a, v(u(l0))+28)) = d
	c = 0
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	t = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(t)
	w = 256
	*H(p.Add(a, v(u(l0))+96)) = h(w)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	x = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if x&4096 != 0 {
		l = e
	} else {
		l = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = l
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = f
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = l3
	*I(p.Add(a, u(l0))) = 9948728
	y = 8
	*B(p.Add(a, v(u(l0))+98)) = b(y)
	*I(p.Add(a, v(u(l0))+80)) = l4
	if l3 < g {
	} else {
		z = i(*B(p.Add(a, v(u(l0))+107)))
		if z&1 != 0 {
		} else {
			*I(p.Add(a, v(u(l0))+80)) = l4 + 1
		}
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	n = 1
	*B(p.Add(a, v(u(l0))+103)) = b(n)
	*B(p.Add(a, v(u(l0))+64)) = b(n)
	*J(p.Add(a, v(u(l0))+56)) = r
	return l0
}
func Fn20137(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, e, f, g, h, k, l, n, o, q, r, s, t, w, x i
	var y j
	d = m.G0
	c = Fn9012(m, 24)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(f)
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	h = Fn9646(m, c+8, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	s = 1
	*B(p.Add(a, v(u(l0))+8)) = b(s)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = t
	w = Fn12247(m, l1, h)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*I(p.Add(a, v(u(c))+4)) = w
		return
	}
b:
	return
c:
	l = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 4, 1))))
	if n != 1 {
		goto d
	}
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < o {
		goto a
	}
	q = *I(p.Add(a, v(u(c))+8))
	r = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, q, r&2147483647)
	a = m.M
a:
	Fn9018(m, c, 24)
	a = m.M
e:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	goto b
d:
	if c == 0 {
		goto e
	}
	goto a
	goto a
}
func Fn20541(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, d, f, c, g, o, h, j, k, q, e, r i
	_ = n
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	n = base.B2i32(b < 0)
	if b < 0 {
		d = l
	} else {
		d = l0 + 8
	}
	f = l1 << 2
	c = d + f
	g = c + 4
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b < 0 {
		h = o
	} else {
		h = b
	}
	j = h << 2
	if g == d+j {
		e = b
	} else {
		k = j - f + -4
		if k == 0 {
		} else {
			base.MemoryCopy(m, c, g, k)
		}
		q = *I(p.Add(a, v(u(l0))+4))
		e = q
	}
	if e < 0 {
		r = *I(p.Add(a, v(u(l0))+12))
		*I(p.Add(a, v(u(l0))+12)) = r + -1
		return c
	}
	*I(p.Add(a, v(u(l0))+4)) = e + -1
	return c
}
func Fn20550(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, d, f, c, g, o, h, j, k, q, e, r i
	_ = n
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	n = base.B2i32(b < 0)
	if b < 0 {
		d = l
	} else {
		d = l0 + 8
	}
	f = l1 << 2
	c = d + f
	g = c + 4
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b < 0 {
		h = o
	} else {
		h = b
	}
	j = h << 2
	if g == d+j {
		e = b
	} else {
		k = j - f + -4
		if k == 0 {
		} else {
			base.MemoryCopy(m, c, g, k)
		}
		q = *I(p.Add(a, v(u(l0))+4))
		e = q
	}
	if e < 0 {
		r = *I(p.Add(a, v(u(l0))+12))
		*I(p.Add(a, v(u(l0))+12)) = r + -1
		return c
	}
	*I(p.Add(a, v(u(l0))+4)) = e + -1
	return c
}
func Fn20596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, b, d, j, e, k, l, f, n, o, q, r, s, t, w i
	var x, y, z, A, g, B i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if h == 0 {
		goto a
	}
	c = 0
	b = c
	d = c
c:
	j = *I(p.Add(a, v(u(l0))+36))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j+b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	f = m.T0[l].(func(*base.Module, i) i)(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i, i, i) i)(m, l2, o, q, r, s)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+36))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+b)), 0, 4)))
	return A
a:
	return 0
d:
	g = d + 1
	B = *I(p.Add(a, v(u(l0))+40))
	if u(g) < u(B) {
		b = b + 4
		d = g
		goto c
	}
	goto a
b:
	return 0
}
func Fn20602(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, e, f, c, g, h, l, j, n, o, q, r, s, t, w, x i
	var d, k i
	_, _ = q, t
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if e == 0 {
		goto b
	}
	f = 0
	c = f
	g = e
	h = f
c:
	l = *I(p.Add(a, v(u(b))+4))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l+c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if n == 0 {
		d = g
		goto d
	}
	o = *I(p.Add(a, u(j)))
	q = Fn28764(m, l2, 1476054, 8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn23003(m, o, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn28764(m, l2, 1554748, 2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(b))+8))
	d = x
d:
	k = h + 1
	if u(k) < u(d) {
		c = c + 4
		g = d
		h = k
		goto c
	}
b:
	return
a:
	return
}
func Fn20730(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, j, k, l, c, n, o, f, g, q, d, r, s, t, w i
	var e, x, y, z, A i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 1 {
		e = b
		goto b
	}
	c = b
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	f = 2
	g = *I(p.Add(a, v(u(c))+36))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+o<<(uint(f)%32)+i(u(g)>>6)&67108860)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q+g&255<<(uint(f)%32))), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 1 {
		c = d
		goto c
	}
	e = d
b:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, e)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return base.B2i32(u(z+-2) < 3)
	}
a:
	return 0
}
func Fn20781(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, k, d, b, l, n, o, q, e i
	var r, s j
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = Fn16390(m, g, 20000, c+15)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h != 0 {
		e = 1
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 136, 8)))
	*J(p.Add(a, v(u(d))+136)) = r | 128
	b = *I(p.Add(a, v(u(l1))+48))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
	*J(p.Add(a, v(u(b))+112)) = s | 4096
	l = *I(p.Add(a, v(u(l1))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	o = Fn21343(m, l, l0+20, n&1, 0, b+144)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = o
b:
	m.G0 = c + 16
	return e
a:
	return 0
}
func Fn20816(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, e, h, c, k, l, f, n, o, d i
	var q j
	g = m.G0
	b = g - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = h
	c = Fn20807(m, l1+4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 524, 4))) = c
	if c != 0 {
		goto c
	}
	d = 0
b:
	m.G0 = b + 16
	return d
a:
	return 0
c:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if l != 0 {
		goto d
	}
	q = *J(p.Add(a, v(u(l0))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = q
	f = 0
	n = Fn21343(m, l1, b+8, f, 1, c+144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		d = f
		goto b
	}
d:
	d = l0 + 36
	goto b
}
func Fn20817(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, e, h, c, k, l, f, n, o, d i
	var q j
	g = m.G0
	b = g - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = h
	c = Fn20807(m, l1+4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 524, 4))) = c
	if c != 0 {
		goto c
	}
	d = 0
b:
	m.G0 = b + 16
	return d
a:
	return 0
c:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if l != 0 {
		goto d
	}
	q = *J(p.Add(a, v(u(l0))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = q
	f = 0
	n = Fn21343(m, l1, b+8, f, 1, c+144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		d = f
		goto b
	}
d:
	d = l0 + 36
	goto b
}
func Fn20818(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, e, h, c, k, l, f, n, o, d i
	var q j
	g = m.G0
	b = g - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = h
	c = Fn20807(m, l1+4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 524, 4))) = c
	if c != 0 {
		goto c
	}
	d = 0
b:
	m.G0 = b + 16
	return d
a:
	return 0
c:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if l != 0 {
		goto d
	}
	q = *J(p.Add(a, v(u(l0))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = q
	f = 0
	n = Fn21343(m, l1, b+8, f, 1, c+144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		d = f
		goto b
	}
d:
	d = l0 + 36
	goto b
}
func Fn21376(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n, o, q, r i
	var s j
	_ = h
	d = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn52206(m, 20, 16)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = Fn9646(m, b+8, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	o = *I(p.Add(a, v(u(c))+8))
	q = Fn28843(m, c, (n-o)>>2, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
b:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9058(m, b)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto a
}
func Fn22185(m *base.Module, l0 int32) {
	a := m.M
	var g, h, j, e, c, d, k, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 124, 4)))
	m.T0[h].(func(*base.Module, i))(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if e == 0 {
	} else {
		Fn9058(m, e)
		a = m.M
		*I(p.Add(a, v(u(l0))+76)) = 0
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if c == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
		if d == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = d
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
			Fn9018(m, d, k-d)
			a = m.M
		}
		Fn9018(m, c, 32)
		a = m.M
		*I(p.Add(a, v(u(l0))+80)) = 0
	}
	f = 0
	*B(p.Add(a, v(u(l0))+73)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = f
	return
}
func Fn22252(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, k, b, l, d, e, f, n, c, g i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 4)))
	if h != 0 {
		g = 1
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 348, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 359, 1))))
	b = Fn52206(m, 8, 16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	c = 0
b:
	*I(p.Add(a, v(u(l0))+332)) = c
	g = base.B2i32(c == 0)
c:
	return g
d:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = d
	if k < d {
		goto e
	}
	e = l0 + 348
f:
	f = Fn52189(m, e, l1, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = f
	if f == 0 {
		goto g
	}
	c = b
	goto b
a:
	return 0
e:
	e = j
	goto f
g:
	Fn9058(m, b)
	a = m.M
	c = d
	goto b
}
func Fn22263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, n, c, o, e, q, r, s, t, f, g, h, k, l, w i
	var x, y j
	d = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(d)
	*I(p.Add(a, v(u(c))+8)) = l0
	if l3 == d {
		goto b
	}
	Fn16336(m, l0, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = Fn22318(m, l0, l1, l2, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = q
b:
	m.G0 = c + 16
	return
a:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	f = c + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if h == 0 {
		goto d
	}
	Fn14958(m, g, h)
	a = m.M
	k = *I(p.Add(a, u(f)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	Fn9018(m, l, w-l)
	a = m.M
d:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return
c:
	s = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto a
}
func Fn22391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, c, j, k, d, l, e, n, f, g, o i
	_ = n
	h = m.G0
	c = h - 16
	m.G0 = c
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = j + 1
	k = *I(p.Add(a, v(u(l0))+16))
	d = Fn22387(m, k, 85, 1024)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	if d == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 84
		e = d + 1
		n = Fn52019(m, l1, e, c+12, l2, l3)
		a = m.M
		f = *I(p.Add(a, v(u(c))+12))
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(f)
		g = *I(p.Add(a, v(u(l0))+16))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = e + f - o
	}
	m.G0 = c + 16
	return base.B2i32(d == 0)
}
func Fn22469(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, l, c, f, g, n, h, o, q, r, s, j, t, w, x i
	var y, k i
	_ = x
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if e == 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(d))+4))
	c = l
	f = e << 2
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if n != 1 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 160, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	m.T0[q].(func(*base.Module, i))(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	*B(p.Add(a, u(l1))) = b(s)
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 160, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = f + -4
	if k != 0 {
		c = c + 4
		f = k
		goto c
	}
b:
	return
a:
	return
}
func Fn22471(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, l, c, f, g, n, h, o, q, r, s, j, t, w, x i
	var y, k i
	_ = x
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if e == 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(d))+4))
	c = l
	f = e << 2
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if n != 1 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 160, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	m.T0[q].(func(*base.Module, i))(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	*B(p.Add(a, u(l1))) = b(s)
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 160, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = f + -4
	if k != 0 {
		c = c + 4
		f = k
		goto c
	}
b:
	return
a:
	return
}
func Fn23111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, c, b, n, d, e, g, h, j, o, k, q, r, s, l i
	_ = r
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if f == 0 {
		goto a
	}
	c = f
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	d = *I(p.Add(a, u(b)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 14, 2))))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if u(g) < 3 {
		goto c
	}
	h = d + e + 2
d:
	j = i(*H(p.Add(a, v(u(b))+12)))
	if 2 < u(g) {
		goto e
	}
	o = *I(p.Add(a, v(u(b))+8))
	k = o
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5884, 4)))
	r = Fn23104(m, l1, q, d, j, e, h, k, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	l = *I(p.Add(a, u(c)))
	if l != 0 {
		c = l
		goto b
	}
a:
	return
c:
	h = n
	goto d
e:
	k = j + (e ^ -1) + -2
	goto f
g:
	return
}
func Fn23834(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, d, b, l, e, n, o, q, r, s, f, g, h, t, c, j i
	if l1 == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	if k != 1 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if d == 0 {
		goto d
	}
	b = d
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 224, 4))) = 0
	e = *I(p.Add(a, v(u(b))+4))
	if e != 0 {
		b = e
		goto e
	}
d:
	Fn24156(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1880, 4)))
	if o == 0 {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 9028, 4)))
	Fn22890(m, q, l1, 512)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
f:
	Fn23920(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if f == 0 {
		goto g
	}
	g = 0
	*I(p.Add(a, u(l0))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = g
	h = 18399584
	*I(p.Add(a, v(u(l0))+8)) = h
	*I(p.Add(a, v(u(l0))+4)) = h
	t = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+12)) = t
	c = f
h:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn9058(m, c)
	a = m.M
	if j != 0 {
		c = j
		goto h
	}
g:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = 0
	*I(p.Add(a, v(u(l0))+44)) = l0 + 40
	*I(p.Add(a, v(u(l0))+40)) = 0
c:
	return
a:
	return
}
func Fn23876(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, k, e, l, n, o, c, q, d, r, f i
	var g j
	h = Fn23877(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h != 0 {
		return 1
	}
	e = 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1500, 4)))
	n = Fn23878(m, l1, e, 2, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		f = e
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6056, 8))) = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if 2 <= u(q+-3) {
		goto c
	}
	return 0
a:
	return 0
b:
	return f
c:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = g
	d = 0
	*I(p.Add(a, v(u(c))+588)) = d
	*B(p.Add(a, v(u(c))+76)) = b(d)
	*I(p.Add(a, v(u(c))+72)) = 1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 4)))
	*I(p.Add(a, v(u(c))+624)) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = g
	f = d
	goto b
}
func Fn23936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, e, f, d, g, h, j, k, l, n i
	_, _ = f, l
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if c == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = b
	if b != 0 {
		goto a
	}
b:
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6321, 1))))
	if e != 1 {
		goto e
	}
	f = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(17704320), 4))), base.Ui32(i(1))))
	d = *I(p.Add(a, v(u(l0))+1184))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, j, i(5252), 4))), base.Ui32(i(1))))
e:
	Fn23927(m, l0, l1, l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	return
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	goto b
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = b
	if b == 0 {
		goto b
	}
	goto a
c:
	return
}
func Fn23979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, c, d, k, g, h, j, e, l, n i
	f = m.G0
	b = f - (l2<<2+15)&-16
	m.G0 = b
	if l1 == 0 {
		j = b
	} else {
		c = l1
		d = b
		for {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = k
			g = d + 4
			h = *I(p.Add(a, v(u(c))+4))
			if h != 0 {
				c = h
				d = g
				continue
			}
			break
			break
		}
		j = g
	}
	e = Fn23134(m, l0, b, (j-b)>>2, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = e
	if e == 0 {
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4))) = 1
	}
	m.G0 = f
	return base.B2i32(e == 0)
}
func Fn24138(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, g, e, h, j, c, f, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	if u(g-e) < 24 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = e + 24
	c = e
b:
	if c == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5872, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = c + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l1
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))) = b(l)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(c))+12)) = n
	*I(p.Add(a, v(u(c))+16)) = l2
	*I(p.Add(a, v(u(l0))+v(k[15]))) = c
	*I(p.Add(a, v(u(c))+4)) = f
	*I(p.Add(a, u(c))) = l0 + 5872
c:
	return
a:
	h = Fn52150(m, d, 24)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		c = h
		goto b
	}
	return
}
func Fn24213(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, d, g, e, b, h, j, k, l i
	_ = k
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, u(l0)))
	d = base.I32_div_s(c-f, i(12))
	if u(l1) <= u(d) {
		goto b
	}
	Fn24219(m, l0, l1-d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return
b:
	if u(d) <= u(l1) {
		goto c
	}
	e = f + l1*12
	if e == c {
		goto d
	}
	b = c + -12
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b != e {
		b = b + -12
		goto e
	}
d:
	*I(p.Add(a, v(u(l0))+4)) = e
c:
	return
a:
	return
}
func Fn24312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, q, c, g, k j
	var r, l, e, s, t, f, w, n, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = o
	r = 12
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(l0))+44)) = l
	e = 0
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = l
	*I(p.Add(a, v(u(l0))+28)) = e
	c = 0
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	s = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(s)
	t = 256
	*H(p.Add(a, v(u(l0))+96)) = h(t)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	f = 1
	*B(p.Add(a, v(u(l0))+76)) = b(f)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(f)
	*J(p.Add(a, v(u(l0))+56)) = c
	w = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if w&4096 != 0 {
		n = f
	} else {
		n = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = n
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = g
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = k
	d = 1
	*I(p.Add(a, v(u(l0))+136)) = d
	*B(p.Add(a, v(u(l0))+132)) = b(d)
	*I(p.Add(a, v(u(l0))+128)) = 2
	*I(p.Add(a, v(u(l0))+112)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = d
	*I(p.Add(a, v(u(l0))+124)) = l3
	*I(p.Add(a, v(u(l0))+120)) = l2
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 1))) = b(d)
	*I(p.Add(a, u(l0))) = 9854852
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = k
	return l0
}
func Fn24681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, d, k, l, e, f, n, o, q i
	var r, s, b j
	if l0 == l1 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		c = i(u(g) >> 1)
		*I(p.Add(a, v(u(l0))+8)) = c
		*I(p.Add(a, v(u(l0))+4)) = c
		d = l1 + 24
		k = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 2))) = h(k)
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		*I(p.Add(a, v(u(l0))+12)) = l
		e = l1 + 16
		r = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
		*J(p.Add(a, v(u(l0))+16)) = r
		f = l1 + 8
		n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		*I(p.Add(a, v(u(l0))+8)) = n
		s = *J(p.Add(a, u(l1)))
		*J(p.Add(a, u(l0))) = s
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = o
		q = 0
		*H(p.Add(a, u(d))) = h(q)
		b = 0
		*J(p.Add(a, u(e))) = b
		*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = b
		*J(p.Add(a, u(l1))) = b
	}
	return l0
}
func Fn25106(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, c, F, G, J, f, K, L, N, O, r, s, P, g, Q, e i
	var t, k, w, R, l, x, n, S, T, U i
	var V, o, d, y, z, A, q, C, D j
	E = m.G0
	c = E - 96
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 64, 4)))
	V = m.T0[G].(func(*base.Module, i) j)(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = Fn52007(m, base.I32_wrap_i64(V), 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	if f != 0 {
		goto b
	}
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 64, 4)))
	o = m.T0[N].(func(*base.Module, i) j)(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 16
	s = c + r
	P = m.G0
	g = P - r
	m.G0 = g
	if -1 < o {
		d = o
		e = s
		goto c
	}
	Q = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(Q)
	d = 0 - o
	e = c + 17
c:
	t = Fn65655(m, g+15, d)
	a = m.M
	k = e + t
	if t&1 != 0 {
		goto d
	}
	l = k
	A = d
e:
	if u(l) <= u(e) {
		goto f
	}
	x = l
	q = A
g:
	n = x + -2
	C = 100
	D = base.I64_div_u_s(q, C)
	S = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(q-D*C)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))) = h(S)
	if u(e) < u(n) {
		x = n
		q = D
		goto g
	}
f:
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(T)
	m.G0 = g + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = c + 16
	Fn52178(m, 1273, 0, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	m.G0 = c + 96
	return base.B2i32(f == 0)
a:
	return 0
d:
	w = k + -1
	y = 10
	z = base.I64_div_u_s(d, y)
	R = base.I32_wrap_i64(d-z*y) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(R)
	l = w
	A = z
	goto e
}
func Fn25170(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, q, f, g, h, k, r, s, t, e, w, c, l, n, o i
	var x, y, z, A j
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
	r = Fn25201(m, l0, k)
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
	c = w + e*36
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = x
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = y
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(l)
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = z
	n = 28
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8))) = A
	o = l
e:
	return o
b:
	k = g
	goto c
d:
	return 0
}
func Fn25479(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, j, l, d, q, b, n, e, r, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if f == 0 {
		goto a
	}
	c = f
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 524, 4)))
	j = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 60, 4))) = j
	*H(p.Add(a, v(u(g))+25)) = h(j)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 532, 4)))
	if l != 0 {
		c = l
		goto b
	}
a:
	d = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 1105, 2))) = h(d)
	q = *I(p.Add(a, v(u(l0))+68))
	*I(p.Add(a, v(u(l0))+76)) = q
	b = *I(p.Add(a, v(u(l0))+228))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4272, 4))) = d
	*I(p.Add(a, v(u(b))+v(k[16]))) = 14814388
	*I(p.Add(a, v(u(b))+v(k[17]))) = b + 4264
	n = *I(p.Add(a, v(u(l0))+8))
	if n == d {
		goto c
	}
	e = n
d:
	Fn28128(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if o != 0 {
		e = o
		goto d
	}
c:
	return
e:
	return
}
func Fn25782(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, h, j, t, e, k, c, l, n, o, w, f, q, r, d i
	var s, x, y i
	b = l0 + 184
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if g == 0 {
	} else {
		h = 0
		*I(p.Add(a, u(b))) = h
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = h
		j = 18399584
		*I(p.Add(a, v(u(b))+8)) = j
		*I(p.Add(a, v(u(b))+4)) = j
		t = *I(p.Add(a, v(u(b))+16))
		*I(p.Add(a, v(u(b))+12)) = t
		e = g
		for {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			Fn9058(m, e)
			a = m.M
			if k != 0 {
				e = k
				continue
			}
			break
			break
		}
	}
	c = l0 + 144
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if l == 0 {
	} else {
		n = 0
		*I(p.Add(a, u(c))) = n
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = n
		o = 18399584
		*I(p.Add(a, v(u(c))+8)) = o
		*I(p.Add(a, v(u(c))+4)) = o
		w = *I(p.Add(a, v(u(c))+16))
		*I(p.Add(a, v(u(c))+12)) = w
		f = l
		for {
			q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			Fn9058(m, f)
			a = m.M
			if q != 0 {
				f = q
				continue
			}
			break
			break
		}
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r == 0 {
	} else {
		d = r
		for {
			s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
			if -1 < x {
			} else {
				y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
				Fn9058(m, y)
				a = m.M
			}
			if s != 0 {
				d = s
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
	return l0
}
func Fn25839(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, c, b, g, j, k, l, n, h, d, o, q, r, s, t i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	f = e * 20
	c = *I(p.Add(a, v(u(l2))+4))
	if e == 0 {
		d = c
		goto a
	}
	b = c
	g = f
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if j != l0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 444, 4)))
	if k == n {
		d = b
		goto a
	}
c:
	h = g + -20
	if h != 0 {
		b = b + 20
		g = h
		goto b
	}
d:
	return 0
a:
	if d == c+f {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q+r<<2)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(o+s*40)), 32, 4)))
	return t
}
func Fn25984(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, f, g, h, o, q, r, e, s, c, t, k, l i
	var w, x, y, z j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != n {
		e = d
		goto a
	}
	f = d << 1
	g = 20
	if u(g) < u(f) {
		goto b
	}
	h = g
c:
	o = Fn26005(m, l0, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	if o != 0 {
		goto e
	}
	r = *I(p.Add(a, v(u(l0))+8))
	e = r
a:
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	s = *I(p.Add(a, v(u(l0))+4))
	c = s + e*40
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = w
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(t)
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = x
	k = 20
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8))) = y
	l = 28
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 8))) = z
e:
	return
b:
	h = f
	goto c
d:
	return
}
func Fn26324(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, d, f, c, g, o, h, j, k, q, e, r i
	_ = n
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	n = base.B2i32(b < 0)
	if b < 0 {
		d = l
	} else {
		d = l0 + 8
	}
	f = l1 << 2
	c = d + f
	g = c + 4
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b < 0 {
		h = o
	} else {
		h = b
	}
	j = h << 2
	if g == d+j {
		e = b
	} else {
		k = j - f + -4
		if k == 0 {
		} else {
			base.MemoryCopy(m, c, g, k)
		}
		q = *I(p.Add(a, v(u(l0))+4))
		e = q
	}
	if e < 0 {
		r = *I(p.Add(a, v(u(l0))+12))
		*I(p.Add(a, v(u(l0))+12)) = r + -1
		return c
	}
	*I(p.Add(a, v(u(l0))+4)) = e + -1
	return c
}
func Fn26400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h i
	d = m.G0
	b = d - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 14987
	*I(p.Add(a, v(u(b))+12)) = 14988
	*I(p.Add(a, v(u(b))+8)) = 14989
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 14990
	*I(p.Add(a, v(u(b))+16)) = 14991
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	g = m.T0[f].(func(*base.Module, i, i, i, i) i)(m, l1, c, l2+16, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	m.G0 = b + 32
	return base.B2i32(g != 0)
}
func Fn26568(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, k, l, f, n, g, c, o, q, r, h, s, j i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == e {
		goto b
	}
	b = d
c:
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = 2
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k+l<<(uint(f)%32)+i(u(b)>>6)&67108860)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(n+b&255<<(uint(f)%32))), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 4)))
	if c == 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 224, 4)))
	m.T0[q].(func(*base.Module, i))(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 520, 4)))
	if h == 0 {
		goto e
	}
	Fn26568(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	j = b + 1
	if e != j {
		b = j
		goto c
	}
b:
	return
a:
	return
}
func Fn26595(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, d, k, l, e, f, n, o, q i
	var r, s, b j
	if l0 == l1 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		c = i(u(g) >> 1)
		*I(p.Add(a, v(u(l0))+8)) = c
		*I(p.Add(a, v(u(l0))+4)) = c
		d = l1 + 24
		k = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 2))) = h(k)
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		*I(p.Add(a, v(u(l0))+12)) = l
		e = l1 + 16
		r = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
		*J(p.Add(a, v(u(l0))+16)) = r
		f = l1 + 8
		n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		*I(p.Add(a, v(u(l0))+8)) = n
		s = *J(p.Add(a, u(l1)))
		*J(p.Add(a, u(l0))) = s
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = o
		q = 0
		*H(p.Add(a, u(d))) = h(q)
		b = 0
		*J(p.Add(a, u(e))) = b
		*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = b
		*J(p.Add(a, u(l1))) = b
	}
	return l0
}
func Fn27109(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q i
	var r j
	c = m.G0
	b = c - 16
	m.G0 = b
	Fn46413(m, b+4, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	g = m.T0[f].(func(*base.Module, i, i, i) i)(m, l0, l1, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < o {
		goto c
	}
	q = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, q)
	a = m.M
c:
	m.G0 = b + 16
	return g
a:
	return 0
b:
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < l {
		goto d
	}
	n = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, n)
	a = m.M
d:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn27152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q i
	var r j
	c = m.G0
	b = c - 16
	m.G0 = b
	Fn46414(m, b+4, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	g = m.T0[f].(func(*base.Module, i, i, i) i)(m, l0, l1, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < o {
		goto c
	}
	q = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, q)
	a = m.M
c:
	m.G0 = b + 16
	return g
a:
	return 0
b:
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < l {
		goto d
	}
	n = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, n)
	a = m.M
d:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn27204(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q i
	var r j
	c = m.G0
	b = c - 16
	m.G0 = b
	Fn46419(m, b+4, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	g = m.T0[f].(func(*base.Module, i, i, i) i)(m, l0, l1, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < o {
		goto c
	}
	q = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, q)
	a = m.M
c:
	m.G0 = b + 16
	return g
a:
	return 0
b:
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < l {
		goto d
	}
	n = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, n)
	a = m.M
d:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn27220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q i
	var r j
	c = m.G0
	b = c - 16
	m.G0 = b
	Fn46420(m, b+4, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	g = m.T0[f].(func(*base.Module, i, i, i) i)(m, l0, l1, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < o {
		goto c
	}
	q = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, q)
	a = m.M
c:
	m.G0 = b + 16
	return g
a:
	return 0
b:
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < l {
		goto d
	}
	n = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, n)
	a = m.M
d:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn27437(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, l, n, f, o, g, q, r, s, h, c i
	var t, k j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == e {
		c = 1
		goto a
	}
	b = d
b:
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = 2
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l+n<<(uint(f)%32)+i(u(b)>>6)&67108860)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o+b&255<<(uint(f)%32))), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 188, 4)))
	t = m.T0[r].(func(*base.Module, i) j)(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	k = t & -2305843009213693953
	h = base.B2i32(k == 0)
	if e+-1 == b {
		c = h
		goto a
	}
	if k == 0 {
		b = b + 1
		goto b
	}
	c = h
a:
	return c
c:
	return 0
}
func Fn27956(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, c, h, d, j, k, l, n, e, o, q i
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = c
	h = Fn9478(m, c)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	if d != 1 {
		goto b
	}
	j = Fn14657(m, l1, b+8, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = j
c:
	*I(p.Add(a, v(u(b))+4)) = e
	o = Fn26320(m, l1, b+4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = o
	m.G0 = b + 16
	return
b:
	l = Fn26321(m, l1, b+8, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		e = l
		goto c
	}
a:
	return
}
func Fn28007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var s u
	a := m.M
	var t, h, w, x, y, z, j, A, C, e, D, l, E, n, F, G i
	var H, o, d, c, J, q, f, r, g, K, L i
	_, _, _ = w, F, L
	t = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17818740, 4)))
	w = Fn9563(m, h+4, t)
	a = m.M
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(x)
	y = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	j = z + 168
	A = Fn44924(m, j, y)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = Fn13858(m, l1+4, A+1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	l = 0
	Fn52178(m, 1041, l, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	H = 0
	o = *I(p.Add(a, k[18]))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(H)
	d = o + 4
e:
	s++
	if s&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	q = 0
	f = c & 2147483647
	if f == 1 {
		goto f
	}
	r = c + -1
g:
	if f == 2147483647 {
		goto h
	}
	g = r
i:
	K = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c), base.Ui32(g)))
	if c != K {
		goto e
	}
	if g != 0 {
		goto b
	}
	if J != 0 {
		goto j
	}
	if -1 < c {
		goto b
	}
j:
	L = Fn9368(m, d, f)
	a = m.M
b:
	return e
c:
	n = 0
	F = Fn44925(m, j, e, n, n)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto d
	}
a:
	return 0
f:
	r = q
	goto g
h:
	g = q
	goto i
}
func Fn28141(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, l, e, d, n, o, f, q, g, r, b, s, t, w, h i
	var c i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	if j != 0 {
		c = l0
		goto a
	}
	k = i(*B(p.Add(a, v(u(l0))+76)))
	if k&1 != 0 {
		c = l0
		goto a
	}
	l = i(*B(p.Add(a, v(u(l0))+88)))
	if l&1 != 0 {
		c = l0
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 520, 4)))
	if e == 0 {
		c = l0
		goto a
	}
	d = e
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	f = 2
	q = *I(p.Add(a, v(u(d))+8))
	g = q + -1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(n+o<<(uint(f)%32)+i(u(g)>>6)&67108860)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(r+g&255<<(uint(f)%32))), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if s != 0 {
		c = b
		goto a
	}
	t = i(*B(p.Add(a, v(u(b))+76)))
	if t&1 != 0 {
		c = b
		goto a
	}
	w = i(*B(p.Add(a, v(u(b))+88)))
	if w&1 != 0 {
		c = b
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 520, 4)))
	if h != 0 {
		d = h
		goto b
	}
	c = b
a:
	return c
}
func Fn28234(m *base.Module, l0 int32) {
	a := m.M
	var b, e, d, f, c, g, h, o, q, r, j, k, l, s, n i
	b = 18365600
	for {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b+-20)), 0, 4)))
		if e == 0 {
		} else {
			d = e
			for {
				f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
				c = d + 8
				g = 0
				h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
				*I(p.Add(a, v(u(c))+12)) = g
				if h == g {
				} else {
					Fn9018(m, h, 12)
					a = m.M
				}
				o = i(*S(p.Add(a, v(u(c))+11)))
				if -1 < o {
				} else {
					q = *I(p.Add(a, u(c)))
					r = *I(p.Add(a, v(u(c))+8))
					Fn9018(m, q, r&2147483647)
					a = m.M
				}
				Fn9018(m, d, 24)
				a = m.M
				if f != 0 {
					d = f
					continue
				}
				break
				break
			}
		}
		j = b + -28
		k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
		l = 0
		*I(p.Add(a, u(j))) = l
		if k == l {
		} else {
			s = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
			Fn9018(m, k, s<<2)
			a = m.M
		}
		n = b + -56
		if n != 18362016 {
			b = n
			continue
		}
		break
		break
	}
	return
}
func Fn28350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64 {
	o := m.M
	var e, f, a, c, b, g, h, l i
	var n, d j
	if l0&3 == 0 {
		e = base.I32_rem_s(l0, i(100))
		if e == 0 {
			f = base.I32_rem_s(l0, i(400))
			a = base.B2i32(f == 0)
		} else {
			a = 1
		}
	} else {
		a = 0
	}
	c = -1
	b = l0 + c
	g = base.I32_div_s(b, i(4))
	h = base.I32_div_s(b, i(-100))
	l = base.I32_div_s(b, i(400))
	n = j(*U(p.Add(o, base.MemoryEA(m, v(u(l1<<2+a*48+i(k[19]))), 0, 4))))
	d = 60
	return (((base.I64_extend_i32_s(l0*365+g+h+l+-719527)+base.I64_extend_i32_s(l2+c)+n)*24+base.I64_extend_i32_s(l3))*d+base.I64_extend_i32_s(l4))*d + base.I64_extend_i32_s(l5)
}
func Fn28602(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, h, j, k, e, f, g, l, n i
	_, _, _ = j, k, n
	if l0 == 0 {
		*I(p.Add(a, base.MemoryEA(m, 0, 18366164, 4))) = l1
		e = l1 + -2000
		f = 14841824
		if u(e) < 76 {
			g = e<<2 + f
		} else {
			g = f
		}
		l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		n = Fn9465(m, 18366176, l)
		a = m.M
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = l1
	b = l1 + -2000
	c = 14841824
	if u(b) < 76 {
		d = b<<2 + c
	} else {
		d = c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	j = Fn9465(m, l0+85, h)
	a = m.M
	k = Fn9465(m, l0+597, l2)
	a = m.M
	return
}
func Fn28663(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, c, g, h, j, k, l, n, o, q, d, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if f != -1 {
		goto c
	}
	b = *I(p.Add(a, u(l0)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 884, 4)))
	g = i(*B(p.Add(a, v(u(l0))+4)))
	if g != 1 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, b, l0+92)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	if j != 1 {
		goto a
	}
	e = 2
f:
	return e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = 16012
	e = 1
	goto f
b:
	*I(p.Add(a, v(u(l0))+92)) = d
	goto a
c:
	q = *I(p.Add(a, v(u(l0))+88))
	d = q
	goto b
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		d = n
		goto b
	}
e:
	return 0
}
func Fn28684(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, e, f, g, j, d, l, n, o, q, r i
	_, _ = n, o
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 884, 4)))
	if c == 0 {
		goto b
	}
	b = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	f = m.T0[e].(func(*base.Module, i, i, i, i, i, i, i, i) i)(m, l0, 31, b, b, b, b, b, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		d = 1
		goto c
	}
	Fn28685(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
c:
	return d
b:
	*I(p.Add(a, v(u(l0))+80)) = 2014
	l = *I(p.Add(a, base.MemoryEA(m, 0, 14841880, 4)))
	n = Fn9465(m, l0+85, l)
	a = m.M
	o = 0
	q = i(*H(p.Add(a, k[20])))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+601)), 0, 2))) = h(q)
	r = *I(p.Add(a, k[21]))
	*I(p.Add(a, v(u(l0))+597)) = r
	return 1
a:
	return 0
}
func Fn28758(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, c, j, k, l, d, n, o, e, q, f, r i
	if l1 != l0 {
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if g&1 != 0 {
		return 0
	}
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(c) < u(j) {
		goto b
	}
	k = Fn28750(m, l0, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k != 0 {
		return 1
	}
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	d = 0
	if c == d {
		e = d
		goto d
	}
	if c == 0 {
		goto e
	}
	n = *I(p.Add(a, u(l0)))
	base.MemoryCopy(m, n, h, c)
e:
	o = *I(p.Add(a, v(u(l0))+4))
	e = o
d:
	q = *I(p.Add(a, u(l0)))
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q+e)), 0, 1))) = b(f)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = r
	return f
c:
	return 0
}
func Fn28759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, h, j, d, k, l, e, f, c, n, o, a i
	if l1 == l2 {
		goto b
	}
	if l2 == 0 {
		goto b
	}
	if l2 == 15060140 {
		goto b
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 16, 4)))
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 16, 4)))
	j = Fn9471(m, g, h)
	b = m.M
	if j == 0 {
		goto b
	}
	d = 1
	if l1 != 15060140 {
		a = d
		goto a
	}
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 84, 4)))
	l = base.I32_rem_u_s(l0, k)
	if l != 0 {
		a = d
		goto a
	}
b:
	e = 0
	if l1 != 15060140 {
		a = e
		goto a
	}
	if l2 == 15060140 {
		a = e
		goto a
	}
	f = 1
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 84, 4)))
	if 2 < u(c) {
		a = f
		goto a
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if c != n {
		a = f
		goto a
	}
	o = base.I32_rem_u_s(l0, c)
	a = base.B2i32(o != 0)
a:
	return a
}
func Fn29141(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, j, k, l, d, e, n, o, q, f, g i
	_ = n
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	if b < 0 {
		goto c
	}
	c = b
d:
	if l1 == c {
		goto a
	}
	if u(l1) <= u(c) {
		goto e
	}
	j = Fn29142(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+12))
	d = *I(p.Add(a, v(u(l0))+4))
	if d < 0 {
		goto f
	}
	e = d
g:
	if l1 == e {
		goto a
	}
h:
	n = Fn29143(m, l0, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+12))
	f = *I(p.Add(a, v(u(l0))+4))
	if f < 0 {
		goto i
	}
	g = f
j:
	if l1 != g {
		goto h
	}
a:
	return
c:
	c = h
	goto d
e:
	if b < 0 {
		goto k
	}
	*I(p.Add(a, v(u(l0))+4)) = l1
	return
b:
	return
f:
	e = l
	goto g
i:
	g = q
	goto j
k:
	*I(p.Add(a, v(u(l0))+12)) = l1
	goto a
}
func Fn29157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, k, c i
	var l j
	d = m.G0
	a = d - 48
	m.G0 = a
	e = Fn24184(m, l0, 6, l1, 1)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		c = 0
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = l4
	*I(p.Add(b, v(u(a))+32)) = l3
	*I(p.Add(b, v(u(a))+28)) = l1
	l = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 1032, 8)))
	*J(p.Add(b, v(u(a))+36)) = l
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 6208, 4)))
	*I(p.Add(b, v(u(a))+24)) = g
	*I(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+12)) = 6
	*I(p.Add(b, v(u(a))+16)) = a + 24
	h = Fn29150(m, l0, l2, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = h
b:
	m.G0 = a + 48
	return c
a:
	return 0
}
func Fn29189(m *base.Module, l0 int32) {
	a := m.M
	var ak, N, O, aN, P, al, am, aO, aP, aQ, Q, an, ao, R, ap, w i
	var aq, aR, S, T, ar, e, x, y, as, at, aS, z, U, aT, C, aU i
	var au, V, aV, av, W, o, g, aw, c, q, aW, ax, r, X, D, aX i
	var ay, az, aY, Y, d, h, aZ, Z, a0, a1, E, a2, a3, aa, a4, aA i
	var a5, aB, ab, F, a6, aC, ac, l, a7, aD, s, ad, G, a8, a9, aE i
	var ae, H, ba, aF, aG, bb, af, f, A, bc, j, bd, be, J, bf, bg i
	var bh, bi, aH, ag, K, bj, aI, ah, aJ, bk, aK, bl, bm, aL, ai, n i
	var bn, aM, t, aj, L, bo i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if ak != 0 {
		goto k
	}
	N = l0
l:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if N != aN {
		N = O
		goto l
	}
	am = O
m:
	aO = *I(p.Add(a, base.MemoryEA(m, 0, 18367404, 4)))
	if aO != l0 {
		goto n
	}
	*I(p.Add(a, k[22])) = am
n:
	aP = 0
	aQ = *I(p.Add(a, base.MemoryEA(m, 0, 18367412, 4)))
	*I(p.Add(a, k[23])) = aQ + -1
	Q = *I(p.Add(a, k[24]))
	an = *I(p.Add(a, u(l0)))
	if an == aP {
		w = l0
		goto o
	}
	ao = *I(p.Add(a, v(u(l0))+4))
	if ao == 0 {
		S = l0
		T = an
		goto c
	}
	R = ao
p:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ap != 0 {
		R = ap
		goto p
	}
	w = R
o:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if aq != 0 {
		S = w
		T = aq
		goto c
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	e = w
	x = 0
	y = aR
	as = 1
q:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if e != at {
		goto r
	}
	*I(p.Add(a, u(y))) = x
	if e != Q {
		goto s
	}
	z = x
	U = 0
d:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l0 {
		W = z
		goto t
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = C
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if l0 != aU {
		goto u
	}
	*I(p.Add(a, u(C))) = e
v:
	au = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4))) = e
	*I(p.Add(a, u(e))) = au
	V = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aV)
	if z == l0 {
		goto x
	}
	av = z
y:
	W = av
t:
	if W == 0 {
		goto b
	}
	if aT&1 == 0 {
		goto b
	}
	if as == 0 {
		goto z
	}
	o = W
	g = U
A:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == q {
		goto B
	}
	if aw&1 != 0 {
		Y = o
		d = g
		goto C
	}
	aW = 1
	*B(p.Add(a, v(u(g))+12)) = b(aW)
	ax = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(ax)
	r = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == ax {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	D = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = D
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if c != aX {
		goto E
	}
	*I(p.Add(a, u(D))) = r
F:
	*I(p.Add(a, u(r))) = c
	*I(p.Add(a, v(u(c))+8)) = r
	ay = *I(p.Add(a, u(g)))
	if o == ay {
		goto G
	}
	az = o
H:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	Y = az
	d = aY
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aZ != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if a0 != 1 {
		aA = Z
		goto e
	}
K:
	a1 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(a1)
	E = *I(p.Add(a, v(u(d))+8))
	if E == Y {
		goto L
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 1))))
	if a2 != 0 {
		aI = Y
		ah = E
		goto f
	}
L:
	a3 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 1))) = b(a3)
a:
	return
k:
	P = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if al != 0 {
		P = al
		goto M
	}
	am = P
	goto m
c:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = ar
	e = S
	x = T
	y = ar
	as = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = x
	z = Q
	U = at
	goto d
s:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	z = Q
	U = aS
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = e
	goto v
x:
	av = e
	goto y
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bn)
	aM = 1
	*B(p.Add(a, v(u(n))+12)) = b(aM)
	t = *I(p.Add(a, u(n)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, u(n))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 12, 1))) = b(aM)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = n
N:
	L = *I(p.Add(a, v(u(n))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4))) = L
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if n != bo {
		goto O
	}
	*I(p.Add(a, u(L))) = t
P:
	*I(p.Add(a, v(u(n))+8)) = t
	*I(p.Add(a, v(u(t))+4)) = n
	goto a
h:
	aL = A
	ai = f
	goto g
b:
	goto a
z:
	bm = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 1))) = b(bm)
	goto b
f:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	if ah == bk {
		goto Q
	}
	aK = 0
R:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+aK)), 0, 4)))
	o = aI
	g = bl
	goto A
B:
	if aw&1 != 0 {
		af = o
		f = g
		goto S
	}
	a9 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a9)
	aE = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aE)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aE {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	H = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = H
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if c != ba {
		goto U
	}
	*I(p.Add(a, u(H))) = q
V:
	*I(p.Add(a, v(u(q))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = q
	aF = *I(p.Add(a, v(u(g))+4))
	if o == aF {
		goto W
	}
	aG = o
X:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	af = aG
	f = bb
S:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if A == 0 {
		goto Y
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 1))))
	if bc != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bd != 1 {
		goto aa
	}
Z:
	be = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(be)
	J = *I(p.Add(a, v(u(f))+8))
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 12, 1))))
	if bf != 1 {
		goto ab
	}
	if J != af {
		aI = af
		ah = J
		goto f
	}
ab:
	bg = 1
	*B(p.Add(a, v(u(J))+12)) = b(bg)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = r
	goto F
G:
	az = g
	goto H
i:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a7)
	aD = 1
	*B(p.Add(a, v(u(l))+12)) = b(aD)
	s = *I(p.Add(a, v(u(l))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, v(u(l))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 12, 1))) = b(aD)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = l
ac:
	G = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if l != a8 {
		goto ad
	}
	*I(p.Add(a, u(G))) = s
ae:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, u(s))) = l
	goto a
j:
	a5 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a5)
	aB = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aB)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aB {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	F = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if d != a6 {
		goto ag
	}
	*I(p.Add(a, u(F))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aC = d
	ac = h
	goto i
e:
	aC = aA
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a4 == 1 {
		goto j
	}
	aA = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = s
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = q
	goto V
W:
	aG = g
	goto X
aa:
	if A == 0 {
		goto ai
	}
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 1))))
	if bh != 1 {
		goto h
	}
ai:
	bi = 1
	*B(p.Add(a, v(u(j))+12)) = b(bi)
	aH = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aH)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aH {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	K = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = K
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if f != bj {
		goto ak
	}
	*I(p.Add(a, u(K))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aL = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = j
	goto al
Q:
	aK = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = t
	goto P
}
func Fn29197(m *base.Module) int32 {
	a := m.M
	var t, f, w, x, l, y, c, n, o, q, z, A, C, d, r, s i
	var e, D, E, F, G, g, K, L, N j
	t = i(*B(p.Add(a, base.MemoryEA(m, 0, 18367416, 1))))
	if t != 0 {
	} else {
		f = 0
		w = 1
		*B(p.Add(a, k[25])) = b(w)
		x = 257
		*H(p.Add(a, k[26])) = h(x)
		l = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(l+436)), 0, 4))) = f
		*I(p.Add(a, base.MemoryEA(m, v(u(l+432)), 0, 4))) = f
		*I(p.Add(a, k[27])) = f
		y = m.G0
		c = y - 32
		n = c + 8
		e = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = e
		o = c + 16
		*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = e
		q = c + 24
		*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = e
		D = *J(p.Add(a, u(c)))
		*J(p.Add(a, base.MemoryEA(m, 18367328, 0, 8))) = D
		E = *J(p.Add(a, u(n)))
		*J(p.Add(a, base.MemoryEA(m, 18367336, 0, 8))) = E
		F = *J(p.Add(a, u(o)))
		*J(p.Add(a, base.MemoryEA(m, 18367344, 0, 8))) = F
		G = *J(p.Add(a, u(q)))
		*J(p.Add(a, base.MemoryEA(m, 18367352, 0, 8))) = G
		z = 0
		A = 257
		*H(p.Add(a, k[28])) = h(A)
		*I(p.Add(a, k[29])) = z
		C = m.G0
		d = C - 32
		r = d + 16
		g = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = g
		s = d + 24
		*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = g
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = g
		K = *J(p.Add(a, v(u(d))+8))
		*J(p.Add(a, base.MemoryEA(m, 18367372, 0, 8))) = K
		L = *J(p.Add(a, u(r)))
		*J(p.Add(a, base.MemoryEA(m, 18367380, 0, 8))) = L
		N = *J(p.Add(a, u(s)))
		*J(p.Add(a, base.MemoryEA(m, 18367388, 0, 8))) = N
	}
	return 0
}
func Fn29198(m *base.Module) int32 {
	a := m.M
	var e, f, c, d, g, h, j, l, n, o, q, r i
	_, _, _ = g, l, q
	e = 0
	f = i(*B(p.Add(a, base.MemoryEA(m, 0, 18367416, 1))))
	if f == e {
		goto b
	}
	c = m.G1
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+432)), 0, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c+436)), 0, 4))) = d
	g = Fn29199(m, 18367312)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = 0
	*B(p.Add(a, k[26])) = b(j)
	l = Fn29200(m, 18367368)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	*B(p.Add(a, k[28])) = b(o)
	q = *I(p.Add(a, base.MemoryEA(m, 18367372, 0, 4)))
	r = 0
	*B(p.Add(a, k[25])) = b(r)
b:
	return 0
a:
	return 0
}
func Fn29367(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, e, n, o, q, r, f, c, g, s, t, w, x, d i
	var h, y, z i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if j == 3 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	e = m.T0[l].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if u(e) < 2 {
		goto a
	}
	if e != 2 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	r = m.G0
	f = 32
	c = r - f
	m.G0 = c
	g = c + 16
	Fn29839(m, o, g)
	a = m.M
	Fn29839(m, q+-24, c)
	a = m.M
	s = Fn29840(m, g, c)
	a = m.M
	m.G0 = c + f
	if s == 0 {
		goto b
	}
	t = *I(p.Add(a, u(l0)))
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 9, 1))) = b(w)
	return
a:
	return
c:
	return
b:
	x = *I(p.Add(a, u(l0)))
	d = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 9, 1))) = b(d)
	h = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = h | d
	if u(d) < u(h) {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+4))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if z == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = 3
	goto a
}
func Fn29402(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, q, f, r, g, s, h, j, t, c, w, x, k, y, z i
	var A, e, l, C, E i
	var F, G d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if n == 3 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
	f = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if u(f) < 2 {
		goto a
	}
	if f != 2 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = s + -24
	j = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	F = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = F
	G = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, u(c))) = G
	w = Fn29370(m, c+8, c)
	a = m.M
	if w == j {
		k = j
		goto d
	}
	x = Fn29440(m, g, h)
	a = m.M
	k = x
d:
	m.G0 = c + 16
	if k == 0 {
		goto b
	}
	y = *I(p.Add(a, u(l0)))
	z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 9, 1))) = b(z)
	return
a:
	return
c:
	return
b:
	A = *I(p.Add(a, u(l0)))
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 9, 1))) = b(e)
	l = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = l | e
	if u(e) < u(l) {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+4))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if E == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = 3
	goto a
}
func Fn29499(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, d, e, h, j, k, l, n, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	d = f - b
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = h
	*I(p.Add(a, v(u(l1))+4)) = e
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l1))+8)) = j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l1))+12)) = l
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = o
	return
}
func Fn29706(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, d, e, h, j, k, l, n, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	d = f - b
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = h
	*I(p.Add(a, v(u(l1))+4)) = e
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l1))+8)) = j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l1))+12)) = l
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = o
	return
}
func Fn29745(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, d, e, h, j, k, l, n, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	d = f - b
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = h
	*I(p.Add(a, v(u(l1))+4)) = e
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l1))+8)) = j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l1))+12)) = l
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = o
	return
}
func Fn29883(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, j, k i
	var b, c, e d
	f = base.AtomicLoad32_8u(m, i(0), i(18367616))
	if f&1 != 0 {
		goto a
	}
	g = Fn8947(m, 18367616)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18367608, 8))) = 4609753056924675352
	Fn8949(m, 18367616)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = 0
	b = *D(p.Add(a, base.MemoryEA(m, 0, 18367608, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if base.F64_lt(c, e) == k {
		goto d
	}
	if base.F64_lt(c, b) == 0 {
		goto c
	}
	return base.F64_lt(b, e)
b:
	return 0
c:
	return 0
d:
	if base.F64_gt(c, b) == 0 {
		goto c
	}
	return base.F64_gt(b, e)
}
func Fn29916(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, d, e, h, j, k, l, n, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	d = f - b
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = h
	*I(p.Add(a, v(u(l1))+4)) = e
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l1))+8)) = j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l1))+12)) = l
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = o
	return
}
func Fn29947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, T, V, W j
	var X, g, h, x, y, z, A, k, C, D, E, F, G, l, c, Y i
	var H, Z, n, aa, K, ab, L, ac, d, o, N, O, ad, q, r, s i
	var t, e, w, ae, P, af, Q, R, ag, ah, ai, S i
	if l3 < 2 {
		goto a
	}
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	X = base.I32_div_s(l3+-2, i(2))
	g = l0
	h = 0
c:
	x = 1
	y = h << (uint(x) % 32)
	z = y | x
	A = g + h<<3
	k = A + 8
	C = y + 2
	if C < l3 {
		goto d
	}
	l = z
	c = k
e:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = Y
	H = 4
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+H)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+H)), 0, 1))) = b(Z)
	if l <= X {
		g = c
		h = l
		goto c
	}
	n = l1 + -8
	if c != n {
		goto f
	}
	*U(p.Add(a, u(c))) = u(f)
	T = j(v(f) >> 32)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))) = b(T)
	return
a:
	return
f:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, u(c))) = aa
	K = l1 + -4
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))) = b(ab)
	*U(p.Add(a, u(n))) = u(f)
	V = j(v(f) >> 32)
	*B(p.Add(a, u(K))) = b(V)
	L = (c + 8 - l0) >> 3
	ac = m.G0
	d = ac - 16
	m.G0 = d
	if L < 2 {
		goto b
	}
	S = 0
	o = c + S
	N = i(u(L+-2) >> 1)
	O = l0 + N<<3
	ad = Fn29946(m, o, O)
	a = m.M
	if ad == S {
		goto b
	}
	W = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = W
	r = o
	t = N
	w = O
	q = r
	s = t
	e = w
g:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = ae
	P = 4
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+P)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q+P)), 0, 1))) = b(af)
	if s == 0 {
		goto h
	}
	Q = i(u(s+-1) >> 1)
	R = l0 + Q<<3
	ag = Fn29946(m, d+8, R)
	a = m.M
	if ag != 0 {
		r = e
		t = Q
		w = R
		q = r
		s = t
		e = w
		goto g
	}
h:
	ah = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, u(e))) = ah
	ai = i(*B(p.Add(a, v(u(d))+12)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 1))) = b(ai)
b:
	m.G0 = d + 16
	goto a
d:
	D = A + 16
	E = Fn29946(m, D, k)
	a = m.M
	if E != 0 {
		goto i
	}
	F = k
j:
	if E != 0 {
		goto k
	}
	G = z
l:
	l = G
	c = F
	goto e
i:
	F = D
	goto j
k:
	G = C
	goto l
}
func Fn29956(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, d, e, h, j, k, l, n, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	d = f - b
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = h
	*I(p.Add(a, v(u(l1))+4)) = e
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l1))+8)) = j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l1))+12)) = l
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = o
	return
}
func Fn29982(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, d, e, h, j, k, l, n, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	d = f - b
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = h
	*I(p.Add(a, v(u(l1))+4)) = e
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l1))+8)) = j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l1))+12)) = l
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = o
	return
}
func Fn30144(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, d, e, h, j, k, l, n, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	d = f - b
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = h
	*I(p.Add(a, v(u(l1))+4)) = e
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l1))+8)) = j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l1))+12)) = l
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = o
	return
}
func Fn30183(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, d, e, h, j, k, l, n, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	d = f - b
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = h
	*I(p.Add(a, v(u(l1))+4)) = e
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l1))+8)) = j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l1))+12)) = l
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = o
	return
}
func Fn30269(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, e, f, g, l, h, c, j, n, o, q i
	var r, s, t, w d
	k = m.G0
	b = k - 32
	m.G0 = b
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = r
	s = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(b))+16)) = s
	e = 0
	for {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		t = *D(p.Add(a, base.MemoryEA(m, v(u(f+-8)), 0, 8)))
		*D(p.Add(a, v(u(b))+8)) = t
		w = *D(p.Add(a, base.MemoryEA(m, v(u(f+-16)), 0, 8)))
		*D(p.Add(a, u(b))) = w
		g = 16
		l = m.G0
		h = 32
		c = l - h
		m.G0 = c
		j = c + g
		Fn29877(m, b+g, j)
		a = m.M
		Fn29877(m, b, c)
		a = m.M
		n = Fn29840(m, j, c)
		a = m.M
		m.G0 = c + h
		if n == 0 {
			break
		}
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 68, 4)))
		if u(q) <= u(e) {
			break
		}
		Fn30283(m, l2, 1)
		a = m.M
		e = e + 1
		continue
		break
	}
	m.G0 = b + 32
	return
}
func Fn30286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, O, f, P, Q, g, l, e, n, R, c, h, S, T, t, U i
	var V, W, q, w, x, o, y, X, r, Y, Z, aa, ab, ac, z, k i
	var ad, A, ae, C, af, E, F, ag, G, H, s i
	var K j
	var L, ah, ai d
	N = 0
	O = m.G0
	f = O - 32
	m.G0 = f
	*B(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 1))) = b(N)
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = K
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = P + -48
f:
	l = g + 24
	if l == Q {
		goto g
	}
	e = f + 8
	n = 0
	R = m.G0
	c = R - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(n)
	*B(p.Add(a, v(u(c))+14)) = b(n)
	*B(p.Add(a, v(u(c))+13)) = b(n)
	Fn30289(m, c+4, l0, l, g, e, c+15, c+14, c+13)
	a = m.M
	h = *I(p.Add(a, v(u(c))+4))
	if h == n {
		goto a
	}
	S = i(*B(p.Add(a, v(u(c))+8)))
	if S != 0 {
		goto h
	}
	switch h + 1 {
	case 0, 2:
		goto i
	default:
	}
	V = i(*B(p.Add(a, v(u(c))+13)))
	if V != 0 {
		goto j
	}
	W = Fn30291(m, l2, l, g, l0)
	a = m.M
	o = W
b:
	if o != 0 {
		goto k
	}
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = y
	X = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))) = b(X)
	z = y
l:
	m.G0 = c + 16
	if z&1 != 0 {
		g = g + -24
		goto f
	}
g:
	k = f + 8
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 1))))
	if ad != 0 {
		H = 0
		goto c
	}
	A = *I(p.Add(a, v(u(k))+8))
	if A == 0 {
		goto d
	}
	ae = *I(p.Add(a, v(u(k))+12))
	if ae == 0 {
		goto d
	}
	C = *I(p.Add(a, u(k)))
	if A < 1 {
		goto m
	}
	af = *I(p.Add(a, v(u(k))+4))
	if C == 0-af {
		goto n
	}
	E = 1
o:
	s = E
e:
	m.G0 = f + 32
	return s
a:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	z = ac ^ 1
	goto l
h:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(e))+4)) = aa - h
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	*I(p.Add(a, v(u(e))+12)) = ab - h
	goto a
i:
	T = i(*B(p.Add(a, v(u(c))+15)))
	if T != 0 {
		goto p
	}
	t = g
q:
	U = Fn30290(m, l2, l0, t, c+4)
	a = m.M
	o = U
	goto b
p:
	t = l
	goto q
j:
	q = 0
	w = base.B2i32(q < h) - base.B2i32(h < q)
	L = d(3.141592653589793)
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	if base.F64_le(base.F64_sub(base.F64_sub(L, ah), ai), L) != 0 {
		goto r
	}
	x = w
s:
	o = x
	goto b
r:
	x = q - w
	goto s
k:
	r = *I(p.Add(a, v(u(c))+4))
	if r*o < 1 {
		goto t
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(e))) = Y + r
t:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = Z + r
	goto a
c:
	s = H
	goto e
d:
	ag = *I(p.Add(a, u(k)))
	if ag != 0 {
		goto u
	}
	G = -1
v:
	H = G
	goto c
m:
	if C != 0 {
		goto w
	}
	F = -1
x:
	s = F
	goto e
n:
	E = -1
	goto o
w:
	F = 1
	goto x
u:
	G = 1
	goto v
}
func Fn30298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, O, f, P, Q, g, l, e, n, R, c, h, S, T, t, U i
	var V, W, q, w, x, o, y, X, r, Y, Z, aa, ab, ac, z, k i
	var ad, A, ae, C, af, E, F, ag, G, H, s i
	var K j
	var L, ah, ai d
	N = 0
	O = m.G0
	f = O - 32
	m.G0 = f
	*B(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 1))) = b(N)
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = K
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = P + -48
f:
	l = g + 24
	if l == Q {
		goto g
	}
	e = f + 8
	n = 0
	R = m.G0
	c = R - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(n)
	*B(p.Add(a, v(u(c))+14)) = b(n)
	*B(p.Add(a, v(u(c))+13)) = b(n)
	Fn30300(m, c+4, l0, l, g, e, c+15, c+14, c+13)
	a = m.M
	h = *I(p.Add(a, v(u(c))+4))
	if h == n {
		goto a
	}
	S = i(*B(p.Add(a, v(u(c))+8)))
	if S != 0 {
		goto h
	}
	switch h + 1 {
	case 0, 2:
		goto i
	default:
	}
	V = i(*B(p.Add(a, v(u(c))+13)))
	if V != 0 {
		goto j
	}
	W = Fn30039(m, l2, l, g, l0)
	a = m.M
	o = W
b:
	if o != 0 {
		goto k
	}
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = y
	X = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))) = b(X)
	z = y
l:
	m.G0 = c + 16
	if z&1 != 0 {
		g = g + -24
		goto f
	}
g:
	k = f + 8
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 1))))
	if ad != 0 {
		H = 0
		goto c
	}
	A = *I(p.Add(a, v(u(k))+8))
	if A == 0 {
		goto d
	}
	ae = *I(p.Add(a, v(u(k))+12))
	if ae == 0 {
		goto d
	}
	C = *I(p.Add(a, u(k)))
	if A < 1 {
		goto m
	}
	af = *I(p.Add(a, v(u(k))+4))
	if C == 0-af {
		goto n
	}
	E = 1
o:
	s = E
e:
	m.G0 = f + 32
	return s
a:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	z = ac ^ 1
	goto l
h:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(e))+4)) = aa - h
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	*I(p.Add(a, v(u(e))+12)) = ab - h
	goto a
i:
	T = i(*B(p.Add(a, v(u(c))+15)))
	if T != 0 {
		goto p
	}
	t = g
q:
	U = Fn30301(m, l2, l0, t, c+4)
	a = m.M
	o = U
	goto b
p:
	t = l
	goto q
j:
	q = 0
	w = base.B2i32(q < h) - base.B2i32(h < q)
	L = d(3.141592653589793)
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	if base.F64_le(base.F64_sub(base.F64_sub(L, ah), ai), L) != 0 {
		goto r
	}
	x = w
s:
	o = x
	goto b
r:
	x = q - w
	goto s
k:
	r = *I(p.Add(a, v(u(c))+4))
	if r*o < 1 {
		goto t
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(e))) = Y + r
t:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = Z + r
	goto a
c:
	s = H
	goto e
d:
	ag = *I(p.Add(a, u(k)))
	if ag != 0 {
		goto u
	}
	G = -1
v:
	H = G
	goto c
m:
	if C != 0 {
		goto w
	}
	F = -1
x:
	s = F
	goto e
n:
	E = -1
	goto o
w:
	F = 1
	goto x
u:
	G = 1
	goto v
}
func Fn30548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, k, l, c, n, o, q, r i
	var s, t d
	var w j
	e = m.G0
	b = e - 16
	m.G0 = b
	f = Fn30549(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	Fn36075(m, s, t, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn36078(m, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(b))+12))
	m.G0 = b + 16
	return r
a:
	return 0
b:
	l = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if c == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	m.T0[o].(func(*base.Module, i))(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto a
}
func Fn30821(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, D, E, f, c, b, g, F, k, l, n, o, q, r, s i
	var t, w, x, y, z, A, G, B, C, K, L, N, O, P, Q i
	var R, S, T, U, V, W, X, Y, Z j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	E = base.I32_div_s(e-d, i(-104))
	f = D + E*104
	c = d
	b = f
	for {
		if c == e {
			break
		}
		R = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = R
		g = 16
		F = *I(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 4))) = F
		k = 8
		S = *J(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 8))) = S
		l = b + 24
		n = 10842776
		*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = n
		o = 32
		T = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 8))) = T
		q = 40
		U = *J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 8))) = U
		r = b + 48
		*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = n
		s = 10841320
		*I(p.Add(a, u(l))) = s
		t = 56
		V = *J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8))) = V
		w = 64
		W = *J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+w)), 0, 8))) = W
		*I(p.Add(a, u(r))) = s
		x = 72
		X = *J(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+x)), 0, 8))) = X
		y = 80
		Y = *J(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+y)), 0, 8))) = Y
		z = 88
		Z = *J(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+z)), 0, 8))) = Z
		A = 96
		G = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+A)), 0, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(b+A)), 0, 2))) = h(G)
		B = 104
		c = c + B
		b = b + B
		continue
		break
	}
	*I(p.Add(a, v(u(l1))+4)) = f
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = C
	K = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = K
	*I(p.Add(a, v(u(l1))+4)) = C
	L = *I(p.Add(a, v(u(l0))+4))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = N
	*I(p.Add(a, v(u(l1))+8)) = L
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = P
	*I(p.Add(a, v(u(l1))+12)) = O
	Q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = Q
	return
}
func Fn30857(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, d, e, h, j, k, l, n, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	d = f - b
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = h
	*I(p.Add(a, v(u(l1))+4)) = e
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l1))+8)) = j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l1))+12)) = l
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = o
	return
}
func Fn30943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, f, c, k, s, l, n, o, q i
	var d, e, r, t, w, x, y, z, A, C, D j
	g = 0
	d = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = d
	*J(p.Add(a, v(u(l0))+16)) = d
	*I(p.Add(a, u(l0))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = d
	*J(p.Add(a, v(u(l0))+40)) = d
	h = 10841320
	*I(p.Add(a, v(u(l0))+8)) = h
	*I(p.Add(a, v(u(l0))+32)) = h
	f = g
	for {
		c = l0 + f
		e = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = e
		r = 4607182418800017408
		*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = r
		k = 56
		*J(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = e
		s = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 1))) = b(s)
		*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = r
		l = f + k
		if l != 112 {
			f = l
			continue
		}
		break
		break
	}
	n = 1
	*I(p.Add(a, u(l0))) = n
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(n)
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, v(u(l0))+16)) = t
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = w
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 8)))
	*J(p.Add(a, v(u(l0))+56)) = x
	o = 64
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l2+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 8))) = y
	q = 72
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 8))) = z
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8)))
	*J(p.Add(a, v(u(l0))+80)) = A
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 8))) = C
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l2+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+96)), 0, 8))) = D
	return
}
func Fn30946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	a := m.M
	var h, ab, c, ac, d, ad, z, e, A, ae, C, D, f, E, af, k i
	var F, G, H, l, K, L, n, N, ag, o, O, ah, q, P, Q, R i
	var r, S, T, s, U, ai, t, V, aj, w, W, X, Y, x, y, Z i
	var ak, aa i
	var g, al, am, an, ao j
	_, _, _, _, _, _ = ae, af, ag, ah, ai, aj
	h = l3
	ab = m.G0
	c = ab - 224
	m.G0 = c
	Fn30948(m, c+56, l1, l2, h, l4, l5, l6, l7, l8, l9, l10, l11)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	d = c + 12
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = g
	*B(p.Add(a, v(u(d))+1)) = b(h)
	ad = 99
	*B(p.Add(a, u(d))) = b(ad)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = g
	z = 1
	e = l7 & -3
	if e != z {
		goto e
	}
	A = 0
f:
	ae = base.B2i32(l7 == 2)
	if l7 == 2 {
		goto g
	}
	C = A
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = C
	D = 1
	f = l5 & -3
	if f != D {
		goto i
	}
	E = 0
j:
	af = base.B2i32(l5 == 2)
	if l5 == 2 {
		goto k
	}
	k = E
l:
	*I(p.Add(a, v(u(d))+36)) = k
	F = -4
	G = l6 + F
	H = -3
	l = base.B2i32(u(G) < u(H))
	K = 1
	L = base.B2i32(l6&H != K)
	n = l | L ^ K
	if l7 == 2 {
		goto m
	}
	N = l
n:
	ag = base.B2i32(e == 1)
	if e == 1 {
		goto o
	}
	o = N
p:
	if e == 1 {
		goto q
	}
	O = n
r:
	ah = base.B2i32(u(l7+-1) < 3)
	if u(l7+-1) < 3 {
		goto s
	}
	q = n
t:
	P = -4
	Q = l4 + P
	R = -3
	r = base.B2i32(u(Q) < u(R))
	S = 1
	T = base.B2i32(l4&R != S)
	s = r | T ^ S
	if l5 == 2 {
		goto u
	}
	U = r
v:
	ai = base.B2i32(f == 1)
	if f == 1 {
		goto w
	}
	t = U
x:
	if f == 1 {
		goto y
	}
	V = s
z:
	aj = base.B2i32(u(l5+-1) < 3)
	if u(l5+-1) < 3 {
		goto A
	}
	w = s
B:
	if w != 1 {
		goto a
	}
	if q != 1 {
		goto a
	}
	if u(l5+-1) < 3 {
		goto C
	}
	W = base.B2i32(t == 0)
D:
	if W == 0 {
		goto a
	}
	if u(l7+-1) < 3 {
		goto E
	}
	X = base.B2i32(o == 0)
F:
	if X == 0 {
		goto a
	}
	if h != 0 {
		goto G
	}
	x = 97
b:
	*B(p.Add(a, u(d))) = b(x)
c:
	y = c + 56
	Z = 10842776
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = Z
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, u(l0))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = am
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = Z
	aa = 10841320
	*I(p.Add(a, v(u(l0))+8)) = aa
	an = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = ao
	*I(p.Add(a, v(u(l0))+32)) = aa
	base.MemoryCopy(m, l0+56, c+112, i(49))
	base.MemoryCopy(m, l0+112, c+168, i(49))
	base.MemoryCopy(m, l0+168, c+12, i(44))
	m.G0 = c + 224
	return
d:
	return
e:
	A = -1
	goto f
g:
	C = z
	goto h
i:
	E = -1
	goto j
k:
	k = D
	goto l
m:
	N = L & base.B2i32(u(F) < u(G))
	goto n
o:
	o = n
	goto p
q:
	O = o + 1
	goto r
s:
	q = O
	goto t
a:
	if w != 2 {
		goto c
	}
	if q != 2 {
		goto c
	}
	x = 101
	goto b
u:
	U = T & base.B2i32(u(P) < u(Q))
	goto v
w:
	t = s
	goto x
y:
	V = t + 1
	goto z
A:
	w = V
	goto B
C:
	W = r
	goto D
E:
	X = l
	goto F
G:
	if k != 0 {
		goto H
	}
	Y = 116
I:
	x = Y
	goto b
H:
	Y = 102
	goto I
}
func Fn31002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, q, r, b, d, e, f, s, g, h, j, k, t, l, n i
	if l1 == 0 {
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		c = *I(p.Add(a, u(l0)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		r = base.I32_div_s(o-q, i(168))
		b = r + l1
		if b < 1 {
			g = 23 - b
			h = 24
			j = base.I32_div_u_s(g, h)
			k = c - j<<2
			t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			l = (j*h-g)*168 + t + 3864
			n = k
		} else {
			d = 24
			e = base.I32_div_u_s(b, d)
			f = c + e<<2
			s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			l = s + (b-e*d)*168
			n = f
		}
		*I(p.Add(a, v(u(l0))+4)) = l
		*I(p.Add(a, u(l0))) = n
	}
	return l0
}
func Fn31091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, d, k, n, l, e, c, f, o, C, q, D, r, s, h, g i
	var t, E, F, j, G, w, H, K, L, x, y, z i
	A = m.G0
	d = A - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if t != 0 {
		y = t
		z = 0
		goto d
	}
	Fn31822(m, d, l1, l3, l4, l5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = F
	*I(p.Add(a, u(g))) = j
	G = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if w == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = w
f:
	H = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, H, j)
	a = m.M
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = K + 1
	L = *I(p.Add(a, u(d)))
	x = 0
	*I(p.Add(a, u(d))) = x
	Fn31826(m, d, x)
	a = m.M
	y = L
	z = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(z)
	*I(p.Add(a, u(l0))) = y
	m.G0 = d + 16
	return
c:
	e = k
	f = n
	l = e
	c = f
b:
	o = c + 16
	C = Fn31465(m, l2, o)
	a = m.M
	if C == 0 {
		goto g
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if q != 0 {
		e = c
		f = q
		l = e
		c = f
		goto b
	}
	h = c
	g = c
	goto a
h:
	h = c
	g = r
	goto a
g:
	D = Fn31465(m, o, l2)
	a = m.M
	if D == 0 {
		h = c
		g = l
		goto a
	}
	r = c + 4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if s != 0 {
		e = r
		f = s
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn31319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var G, d, n, q, r, e, o, f, c, g, s, h, H, t, w, x i
	var y, z, k, j, A, K, L, l, N, C, O, P, Q, D, E, F i
	_ = H
	G = m.G0
	d = G - 16
	m.G0 = d
	n = l1 + 4
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if q != 0 {
		goto c
	}
	k = n
	j = n
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = k
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if A != 0 {
		E = A
		F = 0
		goto d
	}
	Fn31322(m, d, l1, l3, l4, l5)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	l = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = L
	*I(p.Add(a, u(j))) = l
	N = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if C == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = C
f:
	O = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, O, l)
	a = m.M
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = P + 1
	Q = *I(p.Add(a, u(d)))
	D = 0
	*I(p.Add(a, u(d))) = D
	Fn31325(m, d, D)
	a = m.M
	E = Q
	F = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(F)
	*I(p.Add(a, u(l0))) = E
	m.G0 = d + 16
	return
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	e = *I(p.Add(a, u(l2)))
	f = n
	g = q
	o = f
	c = g
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	h = *I(p.Add(a, v(u(c))+16))
	H = base.B2i32(e == h)
	if e == h {
		goto g
	}
	t = base.B2i32(e < h)
h:
	if t != 1 {
		goto i
	}
	w = *I(p.Add(a, u(c)))
	if w != 0 {
		f = c
		g = w
		o = f
		c = g
		goto b
	}
	k = c
	j = c
	goto a
j:
	k = c
	j = y
	goto a
i:
	if e == h {
		goto k
	}
	x = base.B2i32(h < e)
l:
	if x != 1 {
		k = c
		j = o
		goto a
	}
	y = c + 4
	z = *I(p.Add(a, v(u(c))+4))
	if z != 0 {
		f = y
		g = z
		o = f
		c = g
		goto b
	}
	goto j
g:
	t = base.B2i32(r < s)
	goto h
k:
	x = base.B2i32(s < r)
	goto l
e:
	return
}
func Fn31332(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, d, e, h, j, k, l, n, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	d = f - b
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = h
	*I(p.Add(a, v(u(l1))+4)) = e
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l1))+8)) = j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l1))+12)) = l
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = o
	return
}
func Fn31360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, d, k, n, o, l, e, c, f, q, r, s, t, h, g, w i
	var D, E, j, F, x, G, H, K, y, z, A i
	C = m.G0
	d = C - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if w != 0 {
		z = w
		A = 0
		goto d
	}
	Fn31427(m, d, l1, l3, l4, l5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = E
	*I(p.Add(a, u(g))) = j
	F = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if x == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = x
f:
	G = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, G, j)
	a = m.M
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = H + 1
	K = *I(p.Add(a, u(d)))
	y = 0
	*I(p.Add(a, u(d))) = y
	Fn31430(m, d, y)
	a = m.M
	z = K
	A = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(A)
	*I(p.Add(a, u(l0))) = z
	m.G0 = d + 16
	return
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = k
	f = n
	l = e
	c = f
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		goto g
	}
	r = *I(p.Add(a, u(c)))
	if r != 0 {
		e = c
		f = r
		l = e
		c = f
		goto b
	}
	h = c
	g = c
	goto a
h:
	h = c
	g = s
	goto a
g:
	if o <= q {
		h = c
		g = l
		goto a
	}
	s = c + 4
	t = *I(p.Add(a, v(u(c))+4))
	if t != 0 {
		e = s
		f = t
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn31396(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, f, g, d, h, e, j, k, l, n, o, q i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = base.I32_div_s(c-b, i(-40))
	d = f + g*40
	Fn31402(m, l0, b, c, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	j = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, v(u(l1))+4)) = e
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, v(u(l1))+8)) = k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l1))+12)) = n
	q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = q
	return
}
func Fn31459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, d, k, n, l, e, c, f, o, C, q, D, r, s, h, g i
	var t, E, F, j, G, w, H, K, L, x, y, z i
	A = m.G0
	d = A - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if t != 0 {
		y = t
		z = 0
		goto d
	}
	Fn31462(m, d, l1, l3, l4, l5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = F
	*I(p.Add(a, u(g))) = j
	G = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if w == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = w
f:
	H = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, H, j)
	a = m.M
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = K + 1
	L = *I(p.Add(a, u(d)))
	x = 0
	*I(p.Add(a, u(d))) = x
	Fn31466(m, d, x)
	a = m.M
	y = L
	z = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(z)
	*I(p.Add(a, u(l0))) = y
	m.G0 = d + 16
	return
c:
	e = k
	f = n
	l = e
	c = f
b:
	o = c + 16
	C = Fn31465(m, l2, o)
	a = m.M
	if C == 0 {
		goto g
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if q != 0 {
		e = c
		f = q
		l = e
		c = f
		goto b
	}
	h = c
	g = c
	goto a
h:
	h = c
	g = r
	goto a
g:
	D = Fn31465(m, o, l2)
	a = m.M
	if D == 0 {
		h = c
		g = l
		goto a
	}
	r = c + 4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if s != 0 {
		e = r
		f = s
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn31517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, e, g, h, c i
	var k, l j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(f) <= u(b) {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10842776
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = k
	d = 16
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8))) = l
	*I(p.Add(a, u(b))) = 10841320
	e = 24
	base.MemoryCopy(m, b+e, l1+e, i(52))
	c = b + 80
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -80
a:
	g = Fn31518(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		c = g
		goto b
	}
	return 0
}
func Fn31521(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, o, q, f, c, b, g, h, k, l, n, r, s, t, w i
	var x, y i
	var z, A j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = base.I32_div_s(e-d, i(-80))
	f = o + q*80
	c = d
	b = f
	for {
		if c == e {
			break
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10842776
		g = 8
		z = *J(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8))) = z
		h = 16
		A = *J(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 8))) = A
		*I(p.Add(a, u(b))) = 10841320
		k = 24
		base.MemoryCopy(m, b+k, c+k, i(52))
		l = 80
		c = c + l
		b = b + l
		continue
		break
	}
	*I(p.Add(a, v(u(l1))+4)) = f
	n = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = n
	r = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = r
	*I(p.Add(a, v(u(l1))+4)) = n
	s = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = t
	*I(p.Add(a, v(u(l1))+8)) = s
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = x
	*I(p.Add(a, v(u(l1))+12)) = w
	y = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = y
	return
}
func Fn31566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, d, k, n, l, e, c, f, o, C, q, D, r, s, h, g i
	var t, E, F, j, G, w, H, K, L, x, y, z i
	A = m.G0
	d = A - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if t != 0 {
		y = t
		z = 0
		goto d
	}
	Fn31583(m, d, l1, l3, l4, l5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = F
	*I(p.Add(a, u(g))) = j
	G = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if w == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = w
f:
	H = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, H, j)
	a = m.M
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = K + 1
	L = *I(p.Add(a, u(d)))
	x = 0
	*I(p.Add(a, u(d))) = x
	Fn31586(m, d, x)
	a = m.M
	y = L
	z = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(z)
	*I(p.Add(a, u(l0))) = y
	m.G0 = d + 16
	return
c:
	e = k
	f = n
	l = e
	c = f
b:
	o = c + 16
	C = Fn31465(m, l2, o)
	a = m.M
	if C == 0 {
		goto g
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if q != 0 {
		e = c
		f = q
		l = e
		c = f
		goto b
	}
	h = c
	g = c
	goto a
h:
	h = c
	g = r
	goto a
g:
	D = Fn31465(m, o, l2)
	a = m.M
	if D == 0 {
		h = c
		g = l
		goto a
	}
	r = c + 4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if s != 0 {
		e = r
		f = s
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn31591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, d, k, n, o, l, e, c, f, q, r, s, t, h, g, w i
	var D, E, j, F, x, G, H, K, y, z, A i
	C = m.G0
	d = C - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if w != 0 {
		z = w
		A = 0
		goto d
	}
	Fn31594(m, d, l1, l3, l4, l5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = E
	*I(p.Add(a, u(g))) = j
	F = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if x == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = x
f:
	G = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, G, j)
	a = m.M
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = H + 1
	K = *I(p.Add(a, u(d)))
	y = 0
	*I(p.Add(a, u(d))) = y
	Fn31598(m, d, y)
	a = m.M
	z = K
	A = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(A)
	*I(p.Add(a, u(l0))) = z
	m.G0 = d + 16
	return
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = k
	f = n
	l = e
	c = f
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		goto g
	}
	r = *I(p.Add(a, u(c)))
	if r != 0 {
		e = c
		f = r
		l = e
		c = f
		goto b
	}
	h = c
	g = c
	goto a
h:
	h = c
	g = s
	goto a
g:
	if o <= q {
		h = c
		g = l
		goto a
	}
	s = c + 4
	t = *I(p.Add(a, v(u(c))+4))
	if t != 0 {
		e = s
		f = t
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn31592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, d, k, n, o, l, e, c, f, q, r, s, t, h, g, w i
	var D, E, j, F, x, G, H, K, y, z, A i
	C = m.G0
	d = C - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if w != 0 {
		z = w
		A = 0
		goto d
	}
	Fn31603(m, d, l1, l3, l4, l5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = E
	*I(p.Add(a, u(g))) = j
	F = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if x == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = x
f:
	G = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, G, j)
	a = m.M
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = H + 1
	K = *I(p.Add(a, u(d)))
	y = 0
	*I(p.Add(a, u(d))) = y
	Fn31606(m, d, y)
	a = m.M
	z = K
	A = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(A)
	*I(p.Add(a, u(l0))) = z
	m.G0 = d + 16
	return
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = k
	f = n
	l = e
	c = f
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		goto g
	}
	r = *I(p.Add(a, u(c)))
	if r != 0 {
		e = c
		f = r
		l = e
		c = f
		goto b
	}
	h = c
	g = c
	goto a
h:
	h = c
	g = s
	goto a
g:
	if o <= q {
		h = c
		g = l
		goto a
	}
	s = c + 4
	t = *I(p.Add(a, v(u(c))+4))
	if t != 0 {
		e = s
		f = t
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn31610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, n, o, f, g, q, b, r, s, h, j, k, l, c i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	f = o + l3
	g = 2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(f)>>(uint(g)%32))&1073741820)), 0, 4)))
	b = q + f&15*248
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if r != g {
		c = d
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if s != 2 {
		c = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 4)))
	k = *I(p.Add(a, v(u(b))+128))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k != l {
		goto b
	}
	if j == h {
		c = 1
		goto a
	}
b:
	c = base.B2i32(j == l) & base.B2i32(k == h)
a:
	return c
}
func Fn31620(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, k, l i
	var n, o j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	b = l1 + 32
a:
	if b+-8 != c {
		n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 8))) = n
		o = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 8))) = o
		b = b + 24
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn31621(m, l0+4, g+-1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *I(p.Add(a, v(u(l0))+4))
		return l + (l1 - d)
	}
b:
	return 0
}
func Fn31625(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, e, D, g, h, k, l, n, E, F, o, c, G, f, H i
	var K, d, q, r, s, L, t, w, x, y, N, z, A, O i
	var P, B j
	C = m.G0
	b = C - 32
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if u(l1) <= u(e) {
		goto b
	}
	Fn31702(m, l0, l1-e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
a:
	m.G0 = b + 32
	return
b:
	if u(e) <= u(l1) {
		goto a
	}
	g = b + 8
	h = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, v(u(l0))+16))
	l = base.I32_div_u_s(k, i(170))
	n = h + l<<2
	E = *I(p.Add(a, v(u(l0))+8))
	if E != h {
		goto d
	}
	o = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = o
	*I(p.Add(a, u(g))) = n
	P = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = P
	c = b + 16
	if l1 == 0 {
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	f = *I(p.Add(a, u(c)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	K = base.I32_div_s(G-H, i(24))
	d = K + l1
	if d < 1 {
		goto g
	}
	q = 170
	r = base.I32_div_u_s(d, q)
	s = f + r<<2
	L = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	z = L + (d-r*q)*24
	A = s
h:
	*I(p.Add(a, v(u(c))+4)) = z
	*I(p.Add(a, u(c))) = A
f:
	B = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = B
	*J(p.Add(a, u(b))) = B
	Fn31704(m, l0, b)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto a
	}
c:
	return
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = F + (k-l*170)*24
	goto e
g:
	t = 169 - d
	w = 170
	x = base.I32_div_u_s(t, w)
	y = f - x<<2
	N = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = (x*w-t)*24 + N + 4056
	A = y
	goto h
}
func Fn31669(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, d, e, h, j, k, l, n, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	d = f - b
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = h
	*I(p.Add(a, v(u(l1))+4)) = e
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l1))+8)) = j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l1))+12)) = l
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = o
	return
}
func Fn31693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, d, k, n, l, e, c, f, o, C, q, D, r, s, h, g i
	var t, E, F, j, G, w, H, K, L, x, y, z i
	A = m.G0
	d = A - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if t != 0 {
		y = t
		z = 0
		goto d
	}
	Fn31695(m, d, l1, l3, l4, l5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = F
	*I(p.Add(a, u(g))) = j
	G = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if w == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = w
f:
	H = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, H, j)
	a = m.M
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = K + 1
	L = *I(p.Add(a, u(d)))
	x = 0
	*I(p.Add(a, u(d))) = x
	Fn31698(m, d, x)
	a = m.M
	y = L
	z = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(z)
	*I(p.Add(a, u(l0))) = y
	m.G0 = d + 16
	return
c:
	e = k
	f = n
	l = e
	c = f
b:
	o = c + 16
	C = Fn31465(m, l2, o)
	a = m.M
	if C == 0 {
		goto g
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if q != 0 {
		e = c
		f = q
		l = e
		c = f
		goto b
	}
	h = c
	g = c
	goto a
h:
	h = c
	g = r
	goto a
g:
	D = Fn31465(m, o, l2)
	a = m.M
	if D == 0 {
		h = c
		g = l
		goto a
	}
	r = c + 4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if s != 0 {
		e = r
		f = s
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn31744(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, q, r, b, d, e, f, s, g, h, j, k, t, l, n i
	if l1 == 0 {
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		c = *I(p.Add(a, u(l0)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		r = base.I32_div_s(o-q, i(152))
		b = r + l1
		if b < 1 {
			g = 25 - b
			h = 26
			j = base.I32_div_u_s(g, h)
			k = c - j<<2
			t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			l = (j*h-g)*152 + t + 3800
			n = k
		} else {
			d = 26
			e = base.I32_div_u_s(b, d)
			f = c + e<<2
			s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			l = s + (b-e*d)*152
			n = f
		}
		*I(p.Add(a, v(u(l0))+4)) = l
		*I(p.Add(a, u(l0))) = n
	}
	return l0
}
func Fn31792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, e, t, w, x, y, c, z, d, A, C, D, h, f, E, k i
	var l, n, o, q, F, r, g i
	var G, H, K, L, N, O, P j
	s = m.G0
	e = s - 80
	m.G0 = e
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	c = Fn30632(m, e, l0, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = Fn30633(m, l3, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(E)
	H = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = H
	k = 24
	K = *J(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+k)), 0, 8))) = K
	L = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = L
	l = 40
	N = *J(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 8))) = N
	n = 48
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 8))) = O
	o = 56
	P = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 8))) = P
	q = 64
	Fn31092(m, d+q, c+q)
	a = m.M
	F = m.G0
	r = 16
	g = F - r
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = c + 64
	Fn31816(m, g+12)
	a = m.M
	m.G0 = g + r
b:
	m.G0 = e + 80
	return
a:
	return
c:
	C = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	D = m.G0
	h = 16
	f = D - h
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = c + 64
	Fn31816(m, f+12)
	a = m.M
	m.G0 = f + h
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
}
func Fn31863(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, d, e, h, j, k, l, n, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	d = f - b
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = h
	*I(p.Add(a, v(u(l1))+4)) = e
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l1))+8)) = j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l1))+12)) = l
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = o
	return
}
func Fn32021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, d, k, n, l, e, c, f, o, C, q, D, r, s, h, g i
	var t, E, F, j, G, w, H, K, L, x, y, z i
	A = m.G0
	d = A - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if t != 0 {
		y = t
		z = 0
		goto d
	}
	Fn32036(m, d, l1, l3, l4, l5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = F
	*I(p.Add(a, u(g))) = j
	G = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if w == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = w
f:
	H = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, H, j)
	a = m.M
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = K + 1
	L = *I(p.Add(a, u(d)))
	x = 0
	*I(p.Add(a, u(d))) = x
	Fn32039(m, d, x)
	a = m.M
	y = L
	z = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(z)
	*I(p.Add(a, u(l0))) = y
	m.G0 = d + 16
	return
c:
	e = k
	f = n
	l = e
	c = f
b:
	o = c + 16
	C = Fn31465(m, l2, o)
	a = m.M
	if C == 0 {
		goto g
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if q != 0 {
		e = c
		f = q
		l = e
		c = f
		goto b
	}
	h = c
	g = c
	goto a
h:
	h = c
	g = r
	goto a
g:
	D = Fn31465(m, o, l2)
	a = m.M
	if D == 0 {
		h = c
		g = l
		goto a
	}
	r = c + 4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if s != 0 {
		e = r
		f = s
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn32043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, d, k, n, o, l, e, c, f, q, r, s, t, h, g, w i
	var D, E, j, F, x, G, H, K, y, z, A i
	C = m.G0
	d = C - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if w != 0 {
		z = w
		A = 0
		goto d
	}
	Fn32046(m, d, l1, l3, l4, l5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = E
	*I(p.Add(a, u(g))) = j
	F = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if x == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = x
f:
	G = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, G, j)
	a = m.M
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = H + 1
	K = *I(p.Add(a, u(d)))
	y = 0
	*I(p.Add(a, u(d))) = y
	Fn32050(m, d, y)
	a = m.M
	z = K
	A = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(A)
	*I(p.Add(a, u(l0))) = z
	m.G0 = d + 16
	return
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = k
	f = n
	l = e
	c = f
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		goto g
	}
	r = *I(p.Add(a, u(c)))
	if r != 0 {
		e = c
		f = r
		l = e
		c = f
		goto b
	}
	h = c
	g = c
	goto a
h:
	h = c
	g = s
	goto a
g:
	if o <= q {
		h = c
		g = l
		goto a
	}
	s = c + 4
	t = *I(p.Add(a, v(u(c))+4))
	if t != 0 {
		e = s
		f = t
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn32044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, d, k, n, o, l, e, c, f, q, r, s, t, h, g, w i
	var D, E, j, F, x, G, H, K, y, z, A i
	C = m.G0
	d = C - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if w != 0 {
		z = w
		A = 0
		goto d
	}
	Fn32055(m, d, l1, l3, l4, l5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = E
	*I(p.Add(a, u(g))) = j
	F = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if x == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = x
f:
	G = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, G, j)
	a = m.M
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = H + 1
	K = *I(p.Add(a, u(d)))
	y = 0
	*I(p.Add(a, u(d))) = y
	Fn32058(m, d, y)
	a = m.M
	z = K
	A = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(A)
	*I(p.Add(a, u(l0))) = z
	m.G0 = d + 16
	return
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = k
	f = n
	l = e
	c = f
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		goto g
	}
	r = *I(p.Add(a, u(c)))
	if r != 0 {
		e = c
		f = r
		l = e
		c = f
		goto b
	}
	h = c
	g = c
	goto a
h:
	h = c
	g = s
	goto a
g:
	if o <= q {
		h = c
		g = l
		goto a
	}
	s = c + 4
	t = *I(p.Add(a, v(u(c))+4))
	if t != 0 {
		e = s
		f = t
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn32062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, n, o, f, g, q, b, r, s, h, j, k, l, c i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	f = o + l3
	g = 2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(f)>>(uint(g)%32))&1073741820)), 0, 4)))
	b = q + f&15*248
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if r != g {
		c = d
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if s != 2 {
		c = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 4)))
	k = *I(p.Add(a, v(u(b))+128))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k != l {
		goto b
	}
	if j == h {
		c = 1
		goto a
	}
b:
	c = base.B2i32(j == l) & base.B2i32(k == h)
a:
	return c
}
func Fn32104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, e, t, w, x, y, c, z, d, A, C, D, h, f, E, k i
	var l, n, o, q, F, r, g i
	var G, H, K, L, N, O, P j
	s = m.G0
	e = s - 80
	m.G0 = e
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	c = Fn30632(m, e, l0, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = Fn30633(m, l3, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(E)
	H = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = H
	k = 24
	K = *J(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+k)), 0, 8))) = K
	L = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = L
	l = 40
	N = *J(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 8))) = N
	n = 48
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 8))) = O
	o = 56
	P = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 8))) = P
	q = 64
	Fn31092(m, d+q, c+q)
	a = m.M
	F = m.G0
	r = 16
	g = F - r
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = c + 64
	Fn31816(m, g+12)
	a = m.M
	m.G0 = g + r
b:
	m.G0 = e + 80
	return
a:
	return
c:
	C = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	D = m.G0
	h = 16
	f = D - h
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = c + 64
	Fn31816(m, f+12)
	a = m.M
	m.G0 = f + h
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
}
func Fn32165(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, d, e, h, j, k, l, n, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	d = f - b
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = h
	*I(p.Add(a, v(u(l1))+4)) = e
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l1))+8)) = j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l1))+12)) = l
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = o
	return
}
func Fn32177(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, d, e, h, j, k, l, n, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	d = f - b
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = h
	*I(p.Add(a, v(u(l1))+4)) = e
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l1))+8)) = j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l1))+12)) = l
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = o
	return
}
func Fn32205(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, f, g, d, h, e, j, k, l, n, o, q i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = base.I32_div_s(c-b, i(-24))
	d = f + g*24
	Fn32207(m, l0, b, c, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	j = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, v(u(l1))+4)) = e
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, v(u(l1))+8)) = k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l1))+12)) = n
	q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = q
	return
}
func Fn32313(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, d, e, h, j, k, l, n, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	d = f - b
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = h
	*I(p.Add(a, v(u(l1))+4)) = e
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l1))+8)) = j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l1))+12)) = l
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = o
	return
}
func Fn32512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, d, k, n, l, e, c, f, o, C, q, D, r, s, h, g i
	var t, E, F, j, G, w, H, K, L, x, y, z i
	A = m.G0
	d = A - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if t != 0 {
		y = t
		z = 0
		goto d
	}
	Fn32527(m, d, l1, l3, l4, l5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = F
	*I(p.Add(a, u(g))) = j
	G = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if w == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = w
f:
	H = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, H, j)
	a = m.M
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = K + 1
	L = *I(p.Add(a, u(d)))
	x = 0
	*I(p.Add(a, u(d))) = x
	Fn32530(m, d, x)
	a = m.M
	y = L
	z = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(z)
	*I(p.Add(a, u(l0))) = y
	m.G0 = d + 16
	return
c:
	e = k
	f = n
	l = e
	c = f
b:
	o = c + 16
	C = Fn31465(m, l2, o)
	a = m.M
	if C == 0 {
		goto g
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if q != 0 {
		e = c
		f = q
		l = e
		c = f
		goto b
	}
	h = c
	g = c
	goto a
h:
	h = c
	g = r
	goto a
g:
	D = Fn31465(m, o, l2)
	a = m.M
	if D == 0 {
		h = c
		g = l
		goto a
	}
	r = c + 4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if s != 0 {
		e = r
		f = s
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn32534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, d, k, n, o, l, e, c, f, q, r, s, t, h, g, w i
	var D, E, j, F, x, G, H, K, y, z, A i
	C = m.G0
	d = C - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if w != 0 {
		z = w
		A = 0
		goto d
	}
	Fn32537(m, d, l1, l3, l4, l5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = E
	*I(p.Add(a, u(g))) = j
	F = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if x == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = x
f:
	G = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, G, j)
	a = m.M
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = H + 1
	K = *I(p.Add(a, u(d)))
	y = 0
	*I(p.Add(a, u(d))) = y
	Fn32541(m, d, y)
	a = m.M
	z = K
	A = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(A)
	*I(p.Add(a, u(l0))) = z
	m.G0 = d + 16
	return
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = k
	f = n
	l = e
	c = f
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		goto g
	}
	r = *I(p.Add(a, u(c)))
	if r != 0 {
		e = c
		f = r
		l = e
		c = f
		goto b
	}
	h = c
	g = c
	goto a
h:
	h = c
	g = s
	goto a
g:
	if o <= q {
		h = c
		g = l
		goto a
	}
	s = c + 4
	t = *I(p.Add(a, v(u(c))+4))
	if t != 0 {
		e = s
		f = t
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn32535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, d, k, n, o, l, e, c, f, q, r, s, t, h, g, w i
	var D, E, j, F, x, G, H, K, y, z, A i
	C = m.G0
	d = C - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if w != 0 {
		z = w
		A = 0
		goto d
	}
	Fn32546(m, d, l1, l3, l4, l5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = E
	*I(p.Add(a, u(g))) = j
	F = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if x == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = x
f:
	G = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, G, j)
	a = m.M
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = H + 1
	K = *I(p.Add(a, u(d)))
	y = 0
	*I(p.Add(a, u(d))) = y
	Fn32549(m, d, y)
	a = m.M
	z = K
	A = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(A)
	*I(p.Add(a, u(l0))) = z
	m.G0 = d + 16
	return
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = k
	f = n
	l = e
	c = f
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		goto g
	}
	r = *I(p.Add(a, u(c)))
	if r != 0 {
		e = c
		f = r
		l = e
		c = f
		goto b
	}
	h = c
	g = c
	goto a
h:
	h = c
	g = s
	goto a
g:
	if o <= q {
		h = c
		g = l
		goto a
	}
	s = c + 4
	t = *I(p.Add(a, v(u(c))+4))
	if t != 0 {
		e = s
		f = t
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn32553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, n, o, f, g, q, b, r, s, h, j, k, l, c i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	f = o + l3
	g = 2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(f)>>(uint(g)%32))&1073741820)), 0, 4)))
	b = q + f&15*248
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if r != g {
		c = d
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if s != 2 {
		c = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 4)))
	k = *I(p.Add(a, v(u(b))+128))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k != l {
		goto b
	}
	if j == h {
		c = 1
		goto a
	}
b:
	c = base.B2i32(j == l) & base.B2i32(k == h)
a:
	return c
}
func Fn32658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, d, k, n, l, e, c, f, o, C, q, D, r, s, h, g i
	var t, E, F, j, G, w, H, K, L, x, y, z i
	A = m.G0
	d = A - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if t != 0 {
		y = t
		z = 0
		goto d
	}
	Fn32673(m, d, l1, l3, l4, l5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = F
	*I(p.Add(a, u(g))) = j
	G = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if w == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = w
f:
	H = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, H, j)
	a = m.M
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = K + 1
	L = *I(p.Add(a, u(d)))
	x = 0
	*I(p.Add(a, u(d))) = x
	Fn32676(m, d, x)
	a = m.M
	y = L
	z = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(z)
	*I(p.Add(a, u(l0))) = y
	m.G0 = d + 16
	return
c:
	e = k
	f = n
	l = e
	c = f
b:
	o = c + 16
	C = Fn31465(m, l2, o)
	a = m.M
	if C == 0 {
		goto g
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if q != 0 {
		e = c
		f = q
		l = e
		c = f
		goto b
	}
	h = c
	g = c
	goto a
h:
	h = c
	g = r
	goto a
g:
	D = Fn31465(m, o, l2)
	a = m.M
	if D == 0 {
		h = c
		g = l
		goto a
	}
	r = c + 4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if s != 0 {
		e = r
		f = s
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn32680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, d, k, n, o, l, e, c, f, q, r, s, t, h, g, w i
	var D, E, j, F, x, G, H, K, y, z, A i
	C = m.G0
	d = C - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if w != 0 {
		z = w
		A = 0
		goto d
	}
	Fn32683(m, d, l1, l3, l4, l5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = E
	*I(p.Add(a, u(g))) = j
	F = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if x == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = x
f:
	G = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, G, j)
	a = m.M
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = H + 1
	K = *I(p.Add(a, u(d)))
	y = 0
	*I(p.Add(a, u(d))) = y
	Fn32687(m, d, y)
	a = m.M
	z = K
	A = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(A)
	*I(p.Add(a, u(l0))) = z
	m.G0 = d + 16
	return
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = k
	f = n
	l = e
	c = f
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		goto g
	}
	r = *I(p.Add(a, u(c)))
	if r != 0 {
		e = c
		f = r
		l = e
		c = f
		goto b
	}
	h = c
	g = c
	goto a
h:
	h = c
	g = s
	goto a
g:
	if o <= q {
		h = c
		g = l
		goto a
	}
	s = c + 4
	t = *I(p.Add(a, v(u(c))+4))
	if t != 0 {
		e = s
		f = t
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn32681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, d, k, n, o, l, e, c, f, q, r, s, t, h, g, w i
	var D, E, j, F, x, G, H, K, y, z, A i
	C = m.G0
	d = C - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if w != 0 {
		z = w
		A = 0
		goto d
	}
	Fn32692(m, d, l1, l3, l4, l5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = E
	*I(p.Add(a, u(g))) = j
	F = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if x == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = x
f:
	G = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, G, j)
	a = m.M
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = H + 1
	K = *I(p.Add(a, u(d)))
	y = 0
	*I(p.Add(a, u(d))) = y
	Fn32695(m, d, y)
	a = m.M
	z = K
	A = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(A)
	*I(p.Add(a, u(l0))) = z
	m.G0 = d + 16
	return
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = k
	f = n
	l = e
	c = f
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		goto g
	}
	r = *I(p.Add(a, u(c)))
	if r != 0 {
		e = c
		f = r
		l = e
		c = f
		goto b
	}
	h = c
	g = c
	goto a
h:
	h = c
	g = s
	goto a
g:
	if o <= q {
		h = c
		g = l
		goto a
	}
	s = c + 4
	t = *I(p.Add(a, v(u(c))+4))
	if t != 0 {
		e = s
		f = t
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn32699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, n, o, f, g, q, b, r, s, h, j, k, l, c i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	f = o + l3
	g = 2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(f)>>(uint(g)%32))&1073741820)), 0, 4)))
	b = q + f&15*248
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if r != g {
		c = d
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if s != 2 {
		c = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 4)))
	k = *I(p.Add(a, v(u(b))+128))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k != l {
		goto b
	}
	if j == h {
		c = 1
		goto a
	}
b:
	c = base.B2i32(j == l) & base.B2i32(k == h)
a:
	return c
}
func Fn32860(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, D, E, f, c, b, g, F, k, l, n, o, q, r, s i
	var t, w, x, y, z, A, G, B, C, K, L, N, O, P, Q i
	var R, S, T, U, V, W, X, Y, Z j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	E = base.I32_div_s(e-d, i(-104))
	f = D + E*104
	c = d
	b = f
	for {
		if c == e {
			break
		}
		R = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = R
		g = 16
		F = *I(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 4))) = F
		k = 8
		S = *J(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 8))) = S
		l = b + 24
		n = 10842776
		*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = n
		o = 32
		T = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 8))) = T
		q = 40
		U = *J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 8))) = U
		r = b + 48
		*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = n
		s = 10841392
		*I(p.Add(a, u(l))) = s
		t = 56
		V = *J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8))) = V
		w = 64
		W = *J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+w)), 0, 8))) = W
		*I(p.Add(a, u(r))) = s
		x = 72
		X = *J(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+x)), 0, 8))) = X
		y = 80
		Y = *J(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+y)), 0, 8))) = Y
		z = 88
		Z = *J(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+z)), 0, 8))) = Z
		A = 96
		G = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+A)), 0, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(b+A)), 0, 2))) = h(G)
		B = 104
		c = c + B
		b = b + B
		continue
		break
	}
	*I(p.Add(a, v(u(l1))+4)) = f
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = C
	K = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = K
	*I(p.Add(a, v(u(l1))+4)) = C
	L = *I(p.Add(a, v(u(l0))+4))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = N
	*I(p.Add(a, v(u(l1))+8)) = L
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = P
	*I(p.Add(a, v(u(l1))+12)) = O
	Q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = Q
	return
}
func Fn32908(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, d, e, h, j, k, l, n, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	d = f - b
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = h
	*I(p.Add(a, v(u(l1))+4)) = e
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l1))+8)) = j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l1))+12)) = l
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = o
	return
}
func Fn32981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	a := m.M
	var h, ab, c, ac, d, ad, z, e, A, ae, C, D, f, E, af, k i
	var F, G, H, l, K, L, n, N, ag, o, O, ah, q, P, Q, R i
	var r, S, T, s, U, ai, t, V, aj, w, W, X, Y, x, y, Z i
	var ak, aa i
	var g, al, am, an, ao j
	_, _, _, _, _, _ = ae, af, ag, ah, ai, aj
	h = l3
	ab = m.G0
	c = ab - 224
	m.G0 = c
	Fn32990(m, c+56, l1, l2, h, l4, l5, l6, l7, l8, l9, l10, l11)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	d = c + 12
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = g
	*B(p.Add(a, v(u(d))+1)) = b(h)
	ad = 99
	*B(p.Add(a, u(d))) = b(ad)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = g
	z = 1
	e = l7 & -3
	if e != z {
		goto e
	}
	A = 0
f:
	ae = base.B2i32(l7 == 2)
	if l7 == 2 {
		goto g
	}
	C = A
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = C
	D = 1
	f = l5 & -3
	if f != D {
		goto i
	}
	E = 0
j:
	af = base.B2i32(l5 == 2)
	if l5 == 2 {
		goto k
	}
	k = E
l:
	*I(p.Add(a, v(u(d))+36)) = k
	F = -4
	G = l6 + F
	H = -3
	l = base.B2i32(u(G) < u(H))
	K = 1
	L = base.B2i32(l6&H != K)
	n = l | L ^ K
	if l7 == 2 {
		goto m
	}
	N = l
n:
	ag = base.B2i32(e == 1)
	if e == 1 {
		goto o
	}
	o = N
p:
	if e == 1 {
		goto q
	}
	O = n
r:
	ah = base.B2i32(u(l7+-1) < 3)
	if u(l7+-1) < 3 {
		goto s
	}
	q = n
t:
	P = -4
	Q = l4 + P
	R = -3
	r = base.B2i32(u(Q) < u(R))
	S = 1
	T = base.B2i32(l4&R != S)
	s = r | T ^ S
	if l5 == 2 {
		goto u
	}
	U = r
v:
	ai = base.B2i32(f == 1)
	if f == 1 {
		goto w
	}
	t = U
x:
	if f == 1 {
		goto y
	}
	V = s
z:
	aj = base.B2i32(u(l5+-1) < 3)
	if u(l5+-1) < 3 {
		goto A
	}
	w = s
B:
	if w != 1 {
		goto a
	}
	if q != 1 {
		goto a
	}
	if u(l5+-1) < 3 {
		goto C
	}
	W = base.B2i32(t == 0)
D:
	if W == 0 {
		goto a
	}
	if u(l7+-1) < 3 {
		goto E
	}
	X = base.B2i32(o == 0)
F:
	if X == 0 {
		goto a
	}
	if h != 0 {
		goto G
	}
	x = 97
b:
	*B(p.Add(a, u(d))) = b(x)
c:
	y = c + 56
	Z = 10842776
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = Z
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, u(l0))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = am
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = Z
	aa = 10841392
	*I(p.Add(a, v(u(l0))+8)) = aa
	an = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = ao
	*I(p.Add(a, v(u(l0))+32)) = aa
	base.MemoryCopy(m, l0+56, c+112, i(49))
	base.MemoryCopy(m, l0+112, c+168, i(49))
	base.MemoryCopy(m, l0+168, c+12, i(44))
	m.G0 = c + 224
	return
d:
	return
e:
	A = -1
	goto f
g:
	C = z
	goto h
i:
	E = -1
	goto j
k:
	k = D
	goto l
m:
	N = L & base.B2i32(u(F) < u(G))
	goto n
o:
	o = n
	goto p
q:
	O = o + 1
	goto r
s:
	q = O
	goto t
a:
	if w != 2 {
		goto c
	}
	if q != 2 {
		goto c
	}
	x = 101
	goto b
u:
	U = T & base.B2i32(u(P) < u(Q))
	goto v
w:
	t = s
	goto x
y:
	V = t + 1
	goto z
A:
	w = V
	goto B
C:
	W = r
	goto D
E:
	X = l
	goto F
G:
	if k != 0 {
		goto H
	}
	Y = 116
I:
	x = Y
	goto b
H:
	Y = 102
	goto I
}
func Fn33034(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, q, r, b, d, e, f, s, g, h, j, k, t, l, n i
	if l1 == 0 {
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		c = *I(p.Add(a, u(l0)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		r = base.I32_div_s(o-q, i(168))
		b = r + l1
		if b < 1 {
			g = 23 - b
			h = 24
			j = base.I32_div_u_s(g, h)
			k = c - j<<2
			t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			l = (j*h-g)*168 + t + 3864
			n = k
		} else {
			d = 24
			e = base.I32_div_u_s(b, d)
			f = c + e<<2
			s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			l = s + (b-e*d)*168
			n = f
		}
		*I(p.Add(a, v(u(l0))+4)) = l
		*I(p.Add(a, u(l0))) = n
	}
	return l0
}
func Fn33124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, d, k, n, l, e, c, f, o, C, q, D, r, s, h, g i
	var t, E, F, j, G, w, H, K, L, x, y, z i
	A = m.G0
	d = A - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if t != 0 {
		y = t
		z = 0
		goto d
	}
	Fn33779(m, d, l1, l3, l4, l5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = F
	*I(p.Add(a, u(g))) = j
	G = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if w == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = w
f:
	H = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, H, j)
	a = m.M
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = K + 1
	L = *I(p.Add(a, u(d)))
	x = 0
	*I(p.Add(a, u(d))) = x
	Fn33783(m, d, x)
	a = m.M
	y = L
	z = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(z)
	*I(p.Add(a, u(l0))) = y
	m.G0 = d + 16
	return
c:
	e = k
	f = n
	l = e
	c = f
b:
	o = c + 16
	C = Fn31465(m, l2, o)
	a = m.M
	if C == 0 {
		goto g
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if q != 0 {
		e = c
		f = q
		l = e
		c = f
		goto b
	}
	h = c
	g = c
	goto a
h:
	h = c
	g = r
	goto a
g:
	D = Fn31465(m, o, l2)
	a = m.M
	if D == 0 {
		h = c
		g = l
		goto a
	}
	r = c + 4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if s != 0 {
		e = r
		f = s
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn33381(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, f, g, d, h, e, j, k, l, n, o, q i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = base.I32_div_s(c-b, i(-40))
	d = f + g*40
	Fn33385(m, l0, b, c, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	j = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, v(u(l1))+4)) = e
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, v(u(l1))+8)) = k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l1))+12)) = n
	q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = q
	return
}
func Fn33401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, d, k, n, l, e, c, f, o, C, q, D, r, s, h, g i
	var t, E, F, j, G, w, H, K, L, x, y, z i
	A = m.G0
	d = A - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if t != 0 {
		y = t
		z = 0
		goto d
	}
	Fn33404(m, d, l1, l3, l4, l5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = F
	*I(p.Add(a, u(g))) = j
	G = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if w == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = w
f:
	H = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, H, j)
	a = m.M
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = K + 1
	L = *I(p.Add(a, u(d)))
	x = 0
	*I(p.Add(a, u(d))) = x
	Fn33407(m, d, x)
	a = m.M
	y = L
	z = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(z)
	*I(p.Add(a, u(l0))) = y
	m.G0 = d + 16
	return
c:
	e = k
	f = n
	l = e
	c = f
b:
	o = c + 16
	C = Fn31465(m, l2, o)
	a = m.M
	if C == 0 {
		goto g
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if q != 0 {
		e = c
		f = q
		l = e
		c = f
		goto b
	}
	h = c
	g = c
	goto a
h:
	h = c
	g = r
	goto a
g:
	D = Fn31465(m, o, l2)
	a = m.M
	if D == 0 {
		h = c
		g = l
		goto a
	}
	r = c + 4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if s != 0 {
		e = r
		f = s
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn33457(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, e, g, h, c i
	var k, l j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(f) <= u(b) {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10842776
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = k
	d = 16
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8))) = l
	*I(p.Add(a, u(b))) = 10841392
	e = 24
	base.MemoryCopy(m, b+e, l1+e, i(52))
	c = b + 80
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -80
a:
	g = Fn33458(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		c = g
		goto b
	}
	return 0
}
func Fn33461(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, o, q, f, c, b, g, h, k, l, n, r, s, t, w i
	var x, y i
	var z, A j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = base.I32_div_s(e-d, i(-80))
	f = o + q*80
	c = d
	b = f
	for {
		if c == e {
			break
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10842776
		g = 8
		z = *J(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8))) = z
		h = 16
		A = *J(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 8))) = A
		*I(p.Add(a, u(b))) = 10841392
		k = 24
		base.MemoryCopy(m, b+k, c+k, i(52))
		l = 80
		c = c + l
		b = b + l
		continue
		break
	}
	*I(p.Add(a, v(u(l1))+4)) = f
	n = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = n
	r = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = r
	*I(p.Add(a, v(u(l1))+4)) = n
	s = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = t
	*I(p.Add(a, v(u(l1))+8)) = s
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = x
	*I(p.Add(a, v(u(l1))+12)) = w
	y = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = y
	return
}
func Fn33504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, d, k, n, l, e, c, f, o, C, q, D, r, s, h, g i
	var t, E, F, j, G, w, H, K, L, x, y, z i
	A = m.G0
	d = A - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if t != 0 {
		y = t
		z = 0
		goto d
	}
	Fn33519(m, d, l1, l3, l4, l5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = F
	*I(p.Add(a, u(g))) = j
	G = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if w == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = w
f:
	H = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, H, j)
	a = m.M
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = K + 1
	L = *I(p.Add(a, u(d)))
	x = 0
	*I(p.Add(a, u(d))) = x
	Fn33522(m, d, x)
	a = m.M
	y = L
	z = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(z)
	*I(p.Add(a, u(l0))) = y
	m.G0 = d + 16
	return
c:
	e = k
	f = n
	l = e
	c = f
b:
	o = c + 16
	C = Fn31465(m, l2, o)
	a = m.M
	if C == 0 {
		goto g
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if q != 0 {
		e = c
		f = q
		l = e
		c = f
		goto b
	}
	h = c
	g = c
	goto a
h:
	h = c
	g = r
	goto a
g:
	D = Fn31465(m, o, l2)
	a = m.M
	if D == 0 {
		h = c
		g = l
		goto a
	}
	r = c + 4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if s != 0 {
		e = r
		f = s
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn33526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, d, k, n, o, l, e, c, f, q, r, s, t, h, g, w i
	var D, E, j, F, x, G, H, K, y, z, A i
	C = m.G0
	d = C - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if w != 0 {
		z = w
		A = 0
		goto d
	}
	Fn33529(m, d, l1, l3, l4, l5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = E
	*I(p.Add(a, u(g))) = j
	F = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if x == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = x
f:
	G = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, G, j)
	a = m.M
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = H + 1
	K = *I(p.Add(a, u(d)))
	y = 0
	*I(p.Add(a, u(d))) = y
	Fn33533(m, d, y)
	a = m.M
	z = K
	A = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(A)
	*I(p.Add(a, u(l0))) = z
	m.G0 = d + 16
	return
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = k
	f = n
	l = e
	c = f
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		goto g
	}
	r = *I(p.Add(a, u(c)))
	if r != 0 {
		e = c
		f = r
		l = e
		c = f
		goto b
	}
	h = c
	g = c
	goto a
h:
	h = c
	g = s
	goto a
g:
	if o <= q {
		h = c
		g = l
		goto a
	}
	s = c + 4
	t = *I(p.Add(a, v(u(c))+4))
	if t != 0 {
		e = s
		f = t
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn33527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, d, k, n, o, l, e, c, f, q, r, s, t, h, g, w i
	var D, E, j, F, x, G, H, K, y, z, A i
	C = m.G0
	d = C - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if w != 0 {
		z = w
		A = 0
		goto d
	}
	Fn33538(m, d, l1, l3, l4, l5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = E
	*I(p.Add(a, u(g))) = j
	F = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if x == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = x
f:
	G = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, G, j)
	a = m.M
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = H + 1
	K = *I(p.Add(a, u(d)))
	y = 0
	*I(p.Add(a, u(d))) = y
	Fn33541(m, d, y)
	a = m.M
	z = K
	A = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(A)
	*I(p.Add(a, u(l0))) = z
	m.G0 = d + 16
	return
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = k
	f = n
	l = e
	c = f
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		goto g
	}
	r = *I(p.Add(a, u(c)))
	if r != 0 {
		e = c
		f = r
		l = e
		c = f
		goto b
	}
	h = c
	g = c
	goto a
h:
	h = c
	g = s
	goto a
g:
	if o <= q {
		h = c
		g = l
		goto a
	}
	s = c + 4
	t = *I(p.Add(a, v(u(c))+4))
	if t != 0 {
		e = s
		f = t
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn33545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, n, o, f, g, q, b, r, s, h, j, k, l, c i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	f = o + l3
	g = 2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(f)>>(uint(g)%32))&1073741820)), 0, 4)))
	b = q + f&15*248
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if r != g {
		c = d
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if s != 2 {
		c = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 4)))
	k = *I(p.Add(a, v(u(b))+128))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k != l {
		goto b
	}
	if j == h {
		c = 1
		goto a
	}
b:
	c = base.B2i32(j == l) & base.B2i32(k == h)
a:
	return c
}
func Fn33555(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, k, l i
	var n, o j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	b = l1 + 32
a:
	if b+-8 != c {
		n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 8))) = n
		o = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 8))) = o
		b = b + 24
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn33556(m, l0+4, g+-1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *I(p.Add(a, v(u(l0))+4))
		return l + (l1 - d)
	}
b:
	return 0
}
func Fn33560(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, e, D, g, h, k, l, n, E, F, o, c, G, f, H i
	var K, d, q, r, s, L, t, w, x, y, N, z, A, O i
	var P, B j
	C = m.G0
	b = C - 32
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if u(l1) <= u(e) {
		goto b
	}
	Fn33630(m, l0, l1-e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
a:
	m.G0 = b + 32
	return
b:
	if u(e) <= u(l1) {
		goto a
	}
	g = b + 8
	h = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, v(u(l0))+16))
	l = base.I32_div_u_s(k, i(170))
	n = h + l<<2
	E = *I(p.Add(a, v(u(l0))+8))
	if E != h {
		goto d
	}
	o = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = o
	*I(p.Add(a, u(g))) = n
	P = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = P
	c = b + 16
	if l1 == 0 {
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	f = *I(p.Add(a, u(c)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	K = base.I32_div_s(G-H, i(24))
	d = K + l1
	if d < 1 {
		goto g
	}
	q = 170
	r = base.I32_div_u_s(d, q)
	s = f + r<<2
	L = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	z = L + (d-r*q)*24
	A = s
h:
	*I(p.Add(a, v(u(c))+4)) = z
	*I(p.Add(a, u(c))) = A
f:
	B = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = B
	*J(p.Add(a, u(b))) = B
	Fn33632(m, l0, b)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto a
	}
c:
	return
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = F + (k-l*170)*24
	goto e
g:
	t = 169 - d
	w = 170
	x = base.I32_div_u_s(t, w)
	y = f - x<<2
	N = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = (x*w-t)*24 + N + 4056
	A = y
	goto h
}
func Fn33604(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, d, e, h, j, k, l, n, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	d = f - b
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = h
	*I(p.Add(a, v(u(l1))+4)) = e
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l1))+8)) = j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l1))+12)) = l
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = o
	return
}
func Fn33670(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, q, r, b, d, e, f, s, g, h, j, k, t, l, n i
	if l1 == 0 {
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		c = *I(p.Add(a, u(l0)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		r = base.I32_div_s(o-q, i(152))
		b = r + l1
		if b < 1 {
			g = 25 - b
			h = 26
			j = base.I32_div_u_s(g, h)
			k = c - j<<2
			t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			l = (j*h-g)*152 + t + 3800
			n = k
		} else {
			d = 26
			e = base.I32_div_u_s(b, d)
			f = c + e<<2
			s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			l = s + (b-e*d)*152
			n = f
		}
		*I(p.Add(a, v(u(l0))+4)) = l
		*I(p.Add(a, u(l0))) = n
	}
	return l0
}
func Fn33707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, e, t, w, x, y, c, z, d, A, C, D, h, f, E, k i
	var l, n, o, q, F, r, g i
	var G, H, K, L, N, O, P j
	s = m.G0
	e = s - 80
	m.G0 = e
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	c = Fn30572(m, e, l0, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = Fn30573(m, l3, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(E)
	H = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = H
	k = 24
	K = *J(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+k)), 0, 8))) = K
	L = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = L
	l = 40
	N = *J(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 8))) = N
	n = 48
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 8))) = O
	o = 56
	P = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 8))) = P
	q = 64
	Fn31092(m, d+q, c+q)
	a = m.M
	F = m.G0
	r = 16
	g = F - r
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = c + 64
	Fn31816(m, g+12)
	a = m.M
	m.G0 = g + r
b:
	m.G0 = e + 80
	return
a:
	return
c:
	C = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	D = m.G0
	h = 16
	f = D - h
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = c + 64
	Fn31816(m, f+12)
	a = m.M
	m.G0 = f + h
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
}
func Fn33777(m *base.Module, l0 float64, l1 float64, l2 int32) float64 {
	var b, c, a, e, f, g d
	var j, h i
	b = base.F64_abs(l0)
	if base.F64_eq(b, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto a
	}
	c = base.F64_abs(l1)
	if base.F64_ne(c, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto b
	}
a:
	Fn33731(m, 1475435, 213920)
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	return math.Float64frombits(v(0x7ff0000000000000))
b:
	h = base.F64_gt(c, b)
	if h != 0 {
		goto d
	}
	a = b
e:
	if h != 0 {
		goto f
	}
	e = c
g:
	if base.F64_ge(base.F64_mul(a, d(2.220446049250313e-16)), e) != 0 {
		g = a
		goto h
	}
	f = base.F64_div(e, a)
	g = base.F64_mul(a, base.F64_sqrt(base.F64_add(base.F64_mul(f, f), d(1))))
h:
	return g
c:
	return d(0)
d:
	a = c
	goto e
f:
	e = b
	goto g
}
func Fn33803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, O, f, P, Q, g, l, e, n, R, c, h, S, T, t, U i
	var V, W, q, w, x, o, y, X, r, Y, Z, aa, ab, ac, z, k i
	var ad, A, ae, C, af, E, F, ag, G, H, s i
	var K j
	var L, ah, ai d
	N = 0
	O = m.G0
	f = O - 32
	m.G0 = f
	*B(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 1))) = b(N)
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = K
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = P + -48
f:
	l = g + 24
	if l == Q {
		goto g
	}
	e = f + 8
	n = 0
	R = m.G0
	c = R - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(n)
	*B(p.Add(a, v(u(c))+14)) = b(n)
	*B(p.Add(a, v(u(c))+13)) = b(n)
	Fn33806(m, c+4, l0, l, g, e, c+15, c+14, c+13)
	a = m.M
	h = *I(p.Add(a, v(u(c))+4))
	if h == n {
		goto a
	}
	S = i(*B(p.Add(a, v(u(c))+8)))
	if S != 0 {
		goto h
	}
	switch h + 1 {
	case 0, 2:
		goto i
	default:
	}
	V = i(*B(p.Add(a, v(u(c))+13)))
	if V != 0 {
		goto j
	}
	W = Fn33808(m, l, g, l0)
	a = m.M
	o = W
b:
	if o != 0 {
		goto k
	}
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = y
	X = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))) = b(X)
	z = y
l:
	m.G0 = c + 16
	if z&1 != 0 {
		g = g + -24
		goto f
	}
g:
	k = f + 8
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 1))))
	if ad != 0 {
		H = 0
		goto c
	}
	A = *I(p.Add(a, v(u(k))+8))
	if A == 0 {
		goto d
	}
	ae = *I(p.Add(a, v(u(k))+12))
	if ae == 0 {
		goto d
	}
	C = *I(p.Add(a, u(k)))
	if A < 1 {
		goto m
	}
	af = *I(p.Add(a, v(u(k))+4))
	if C == 0-af {
		goto n
	}
	E = 1
o:
	s = E
e:
	m.G0 = f + 32
	return s
a:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	z = ac ^ 1
	goto l
h:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(e))+4)) = aa - h
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	*I(p.Add(a, v(u(e))+12)) = ab - h
	goto a
i:
	T = i(*B(p.Add(a, v(u(c))+15)))
	if T != 0 {
		goto p
	}
	t = g
q:
	U = Fn33807(m, l2, l0, t, c+4)
	a = m.M
	o = U
	goto b
p:
	t = l
	goto q
j:
	q = 0
	w = base.B2i32(q < h) - base.B2i32(h < q)
	L = d(3.141592653589793)
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	if base.F64_le(base.F64_sub(base.F64_sub(L, ah), ai), L) != 0 {
		goto r
	}
	x = w
s:
	o = x
	goto b
r:
	x = q - w
	goto s
k:
	r = *I(p.Add(a, v(u(c))+4))
	if r*o < 1 {
		goto t
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(e))) = Y + r
t:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = Z + r
	goto a
c:
	s = H
	goto e
d:
	ag = *I(p.Add(a, u(k)))
	if ag != 0 {
		goto u
	}
	G = -1
v:
	H = G
	goto c
m:
	if C != 0 {
		goto w
	}
	F = -1
x:
	s = F
	goto e
n:
	E = -1
	goto o
w:
	F = 1
	goto x
u:
	G = 1
	goto v
}
func Fn33832(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, d, e, h, j, k, l, n, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	d = f - b
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = h
	*I(p.Add(a, v(u(l1))+4)) = e
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l1))+8)) = j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l1))+12)) = l
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = o
	return
}
func Fn33971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, d, k, n, l, e, c, f, o, C, q, D, r, s, h, g i
	var t, E, F, j, G, w, H, K, L, x, y, z i
	A = m.G0
	d = A - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if t != 0 {
		y = t
		z = 0
		goto d
	}
	Fn33986(m, d, l1, l3, l4, l5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = F
	*I(p.Add(a, u(g))) = j
	G = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if w == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = w
f:
	H = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, H, j)
	a = m.M
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = K + 1
	L = *I(p.Add(a, u(d)))
	x = 0
	*I(p.Add(a, u(d))) = x
	Fn33989(m, d, x)
	a = m.M
	y = L
	z = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(z)
	*I(p.Add(a, u(l0))) = y
	m.G0 = d + 16
	return
c:
	e = k
	f = n
	l = e
	c = f
b:
	o = c + 16
	C = Fn31465(m, l2, o)
	a = m.M
	if C == 0 {
		goto g
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if q != 0 {
		e = c
		f = q
		l = e
		c = f
		goto b
	}
	h = c
	g = c
	goto a
h:
	h = c
	g = r
	goto a
g:
	D = Fn31465(m, o, l2)
	a = m.M
	if D == 0 {
		h = c
		g = l
		goto a
	}
	r = c + 4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if s != 0 {
		e = r
		f = s
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn33993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, d, k, n, o, l, e, c, f, q, r, s, t, h, g, w i
	var D, E, j, F, x, G, H, K, y, z, A i
	C = m.G0
	d = C - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if w != 0 {
		z = w
		A = 0
		goto d
	}
	Fn33996(m, d, l1, l3, l4, l5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = E
	*I(p.Add(a, u(g))) = j
	F = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if x == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = x
f:
	G = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, G, j)
	a = m.M
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = H + 1
	K = *I(p.Add(a, u(d)))
	y = 0
	*I(p.Add(a, u(d))) = y
	Fn34000(m, d, y)
	a = m.M
	z = K
	A = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(A)
	*I(p.Add(a, u(l0))) = z
	m.G0 = d + 16
	return
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = k
	f = n
	l = e
	c = f
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		goto g
	}
	r = *I(p.Add(a, u(c)))
	if r != 0 {
		e = c
		f = r
		l = e
		c = f
		goto b
	}
	h = c
	g = c
	goto a
h:
	h = c
	g = s
	goto a
g:
	if o <= q {
		h = c
		g = l
		goto a
	}
	s = c + 4
	t = *I(p.Add(a, v(u(c))+4))
	if t != 0 {
		e = s
		f = t
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn33994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, d, k, n, o, l, e, c, f, q, r, s, t, h, g, w i
	var D, E, j, F, x, G, H, K, y, z, A i
	C = m.G0
	d = C - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if w != 0 {
		z = w
		A = 0
		goto d
	}
	Fn34005(m, d, l1, l3, l4, l5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = E
	*I(p.Add(a, u(g))) = j
	F = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if x == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = x
f:
	G = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, G, j)
	a = m.M
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = H + 1
	K = *I(p.Add(a, u(d)))
	y = 0
	*I(p.Add(a, u(d))) = y
	Fn34008(m, d, y)
	a = m.M
	z = K
	A = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(A)
	*I(p.Add(a, u(l0))) = z
	m.G0 = d + 16
	return
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = k
	f = n
	l = e
	c = f
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		goto g
	}
	r = *I(p.Add(a, u(c)))
	if r != 0 {
		e = c
		f = r
		l = e
		c = f
		goto b
	}
	h = c
	g = c
	goto a
h:
	h = c
	g = s
	goto a
g:
	if o <= q {
		h = c
		g = l
		goto a
	}
	s = c + 4
	t = *I(p.Add(a, v(u(c))+4))
	if t != 0 {
		e = s
		f = t
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn34012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, n, o, f, g, q, b, r, s, h, j, k, l, c i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	f = o + l3
	g = 2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(f)>>(uint(g)%32))&1073741820)), 0, 4)))
	b = q + f&15*248
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if r != g {
		c = d
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if s != 2 {
		c = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 4)))
	k = *I(p.Add(a, v(u(b))+128))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k != l {
		goto b
	}
	if j == h {
		c = 1
		goto a
	}
b:
	c = base.B2i32(j == l) & base.B2i32(k == h)
a:
	return c
}
func Fn34054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, e, t, w, x, y, c, z, d, A, C, D, h, f, E, k i
	var l, n, o, q, F, r, g i
	var G, H, K, L, N, O, P j
	s = m.G0
	e = s - 80
	m.G0 = e
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	c = Fn30572(m, e, l0, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = Fn30573(m, l3, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(E)
	H = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = H
	k = 24
	K = *J(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+k)), 0, 8))) = K
	L = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = L
	l = 40
	N = *J(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 8))) = N
	n = 48
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 8))) = O
	o = 56
	P = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 8))) = P
	q = 64
	Fn31092(m, d+q, c+q)
	a = m.M
	F = m.G0
	r = 16
	g = F - r
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = c + 64
	Fn31816(m, g+12)
	a = m.M
	m.G0 = g + r
b:
	m.G0 = e + 80
	return
a:
	return
c:
	C = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	D = m.G0
	h = 16
	f = D - h
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = c + 64
	Fn31816(m, f+12)
	a = m.M
	m.G0 = f + h
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
}
func Fn34118(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, d, e, h, j, k, l, n, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	d = f - b
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = h
	*I(p.Add(a, v(u(l1))+4)) = e
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l1))+8)) = j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l1))+12)) = l
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = o
	return
}
func Fn34130(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, d, e, h, j, k, l, n, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	d = f - b
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = h
	*I(p.Add(a, v(u(l1))+4)) = e
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l1))+8)) = j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l1))+12)) = l
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = o
	return
}
func Fn34164(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, f, g, d, h, e, j, k, l, n, o, q i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = base.I32_div_s(c-b, i(-24))
	d = f + g*24
	Fn34166(m, l0, b, c, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	j = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, v(u(l1))+4)) = e
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, v(u(l1))+8)) = k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l1))+12)) = n
	q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = q
	return
}
func Fn34267(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, d, e, h, j, k, l, n, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	d = f - b
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = h
	*I(p.Add(a, v(u(l1))+4)) = e
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l1))+8)) = j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l1))+12)) = l
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = o
	return
}
func Fn34301(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, d, e, h, j, k, l, n, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	d = f - b
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = h
	*I(p.Add(a, v(u(l1))+4)) = e
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l1))+8)) = j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l1))+12)) = l
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = o
	return
}
func Fn34496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, d, k, n, l, e, c, f, o, C, q, D, r, s, h, g i
	var t, E, F, j, G, w, H, K, L, x, y, z i
	A = m.G0
	d = A - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if t != 0 {
		y = t
		z = 0
		goto d
	}
	Fn34511(m, d, l1, l3, l4, l5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = F
	*I(p.Add(a, u(g))) = j
	G = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if w == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = w
f:
	H = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, H, j)
	a = m.M
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = K + 1
	L = *I(p.Add(a, u(d)))
	x = 0
	*I(p.Add(a, u(d))) = x
	Fn34514(m, d, x)
	a = m.M
	y = L
	z = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(z)
	*I(p.Add(a, u(l0))) = y
	m.G0 = d + 16
	return
c:
	e = k
	f = n
	l = e
	c = f
b:
	o = c + 16
	C = Fn31465(m, l2, o)
	a = m.M
	if C == 0 {
		goto g
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if q != 0 {
		e = c
		f = q
		l = e
		c = f
		goto b
	}
	h = c
	g = c
	goto a
h:
	h = c
	g = r
	goto a
g:
	D = Fn31465(m, o, l2)
	a = m.M
	if D == 0 {
		h = c
		g = l
		goto a
	}
	r = c + 4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if s != 0 {
		e = r
		f = s
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn34518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, d, k, n, o, l, e, c, f, q, r, s, t, h, g, w i
	var D, E, j, F, x, G, H, K, y, z, A i
	C = m.G0
	d = C - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if w != 0 {
		z = w
		A = 0
		goto d
	}
	Fn34521(m, d, l1, l3, l4, l5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = E
	*I(p.Add(a, u(g))) = j
	F = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if x == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = x
f:
	G = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, G, j)
	a = m.M
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = H + 1
	K = *I(p.Add(a, u(d)))
	y = 0
	*I(p.Add(a, u(d))) = y
	Fn34525(m, d, y)
	a = m.M
	z = K
	A = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(A)
	*I(p.Add(a, u(l0))) = z
	m.G0 = d + 16
	return
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = k
	f = n
	l = e
	c = f
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		goto g
	}
	r = *I(p.Add(a, u(c)))
	if r != 0 {
		e = c
		f = r
		l = e
		c = f
		goto b
	}
	h = c
	g = c
	goto a
h:
	h = c
	g = s
	goto a
g:
	if o <= q {
		h = c
		g = l
		goto a
	}
	s = c + 4
	t = *I(p.Add(a, v(u(c))+4))
	if t != 0 {
		e = s
		f = t
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn34519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, d, k, n, o, l, e, c, f, q, r, s, t, h, g, w i
	var D, E, j, F, x, G, H, K, y, z, A i
	C = m.G0
	d = C - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if w != 0 {
		z = w
		A = 0
		goto d
	}
	Fn34530(m, d, l1, l3, l4, l5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = E
	*I(p.Add(a, u(g))) = j
	F = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if x == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = x
f:
	G = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, G, j)
	a = m.M
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = H + 1
	K = *I(p.Add(a, u(d)))
	y = 0
	*I(p.Add(a, u(d))) = y
	Fn34533(m, d, y)
	a = m.M
	z = K
	A = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(A)
	*I(p.Add(a, u(l0))) = z
	m.G0 = d + 16
	return
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = k
	f = n
	l = e
	c = f
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		goto g
	}
	r = *I(p.Add(a, u(c)))
	if r != 0 {
		e = c
		f = r
		l = e
		c = f
		goto b
	}
	h = c
	g = c
	goto a
h:
	h = c
	g = s
	goto a
g:
	if o <= q {
		h = c
		g = l
		goto a
	}
	s = c + 4
	t = *I(p.Add(a, v(u(c))+4))
	if t != 0 {
		e = s
		f = t
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn34537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, n, o, f, g, q, b, r, s, h, j, k, l, c i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	f = o + l3
	g = 2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(f)>>(uint(g)%32))&1073741820)), 0, 4)))
	b = q + f&15*248
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if r != g {
		c = d
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if s != 2 {
		c = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 4)))
	k = *I(p.Add(a, v(u(b))+128))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k != l {
		goto b
	}
	if j == h {
		c = 1
		goto a
	}
b:
	c = base.B2i32(j == l) & base.B2i32(k == h)
a:
	return c
}
func Fn34642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, d, k, n, l, e, c, f, o, C, q, D, r, s, h, g i
	var t, E, F, j, G, w, H, K, L, x, y, z i
	A = m.G0
	d = A - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if t != 0 {
		y = t
		z = 0
		goto d
	}
	Fn34657(m, d, l1, l3, l4, l5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = F
	*I(p.Add(a, u(g))) = j
	G = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if w == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = w
f:
	H = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, H, j)
	a = m.M
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = K + 1
	L = *I(p.Add(a, u(d)))
	x = 0
	*I(p.Add(a, u(d))) = x
	Fn34660(m, d, x)
	a = m.M
	y = L
	z = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(z)
	*I(p.Add(a, u(l0))) = y
	m.G0 = d + 16
	return
c:
	e = k
	f = n
	l = e
	c = f
b:
	o = c + 16
	C = Fn31465(m, l2, o)
	a = m.M
	if C == 0 {
		goto g
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if q != 0 {
		e = c
		f = q
		l = e
		c = f
		goto b
	}
	h = c
	g = c
	goto a
h:
	h = c
	g = r
	goto a
g:
	D = Fn31465(m, o, l2)
	a = m.M
	if D == 0 {
		h = c
		g = l
		goto a
	}
	r = c + 4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if s != 0 {
		e = r
		f = s
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn34664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, d, k, n, o, l, e, c, f, q, r, s, t, h, g, w i
	var D, E, j, F, x, G, H, K, y, z, A i
	C = m.G0
	d = C - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if w != 0 {
		z = w
		A = 0
		goto d
	}
	Fn34667(m, d, l1, l3, l4, l5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = E
	*I(p.Add(a, u(g))) = j
	F = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if x == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = x
f:
	G = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, G, j)
	a = m.M
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = H + 1
	K = *I(p.Add(a, u(d)))
	y = 0
	*I(p.Add(a, u(d))) = y
	Fn34671(m, d, y)
	a = m.M
	z = K
	A = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(A)
	*I(p.Add(a, u(l0))) = z
	m.G0 = d + 16
	return
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = k
	f = n
	l = e
	c = f
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		goto g
	}
	r = *I(p.Add(a, u(c)))
	if r != 0 {
		e = c
		f = r
		l = e
		c = f
		goto b
	}
	h = c
	g = c
	goto a
h:
	h = c
	g = s
	goto a
g:
	if o <= q {
		h = c
		g = l
		goto a
	}
	s = c + 4
	t = *I(p.Add(a, v(u(c))+4))
	if t != 0 {
		e = s
		f = t
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn34665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, d, k, n, o, l, e, c, f, q, r, s, t, h, g, w i
	var D, E, j, F, x, G, H, K, y, z, A i
	C = m.G0
	d = C - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if w != 0 {
		z = w
		A = 0
		goto d
	}
	Fn34676(m, d, l1, l3, l4, l5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = E
	*I(p.Add(a, u(g))) = j
	F = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if x == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = x
f:
	G = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, G, j)
	a = m.M
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = H + 1
	K = *I(p.Add(a, u(d)))
	y = 0
	*I(p.Add(a, u(d))) = y
	Fn34679(m, d, y)
	a = m.M
	z = K
	A = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(A)
	*I(p.Add(a, u(l0))) = z
	m.G0 = d + 16
	return
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = k
	f = n
	l = e
	c = f
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		goto g
	}
	r = *I(p.Add(a, u(c)))
	if r != 0 {
		e = c
		f = r
		l = e
		c = f
		goto b
	}
	h = c
	g = c
	goto a
h:
	h = c
	g = s
	goto a
g:
	if o <= q {
		h = c
		g = l
		goto a
	}
	s = c + 4
	t = *I(p.Add(a, v(u(c))+4))
	if t != 0 {
		e = s
		f = t
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn34683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, n, o, f, g, q, b, r, s, h, j, k, l, c i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	f = o + l3
	g = 2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(f)>>(uint(g)%32))&1073741820)), 0, 4)))
	b = q + f&15*248
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if r != g {
		c = d
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if s != 2 {
		c = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 4)))
	k = *I(p.Add(a, v(u(b))+128))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k != l {
		goto b
	}
	if j == h {
		c = 1
		goto a
	}
b:
	c = base.B2i32(j == l) & base.B2i32(k == h)
a:
	return c
}
func Fn35138(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, q, r, s, t, w, x, y, z, A, B i
	var C, b i
	var e, f, g, h d
	c = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	if base.F64_eq(e, e) != 0 {
		b = c
		goto b
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
	if base.F64_eq(f, f) != 0 {
		b = c
		goto b
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	if base.F64_eq(g, g) != 0 {
		b = c
		goto b
	}
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 8)))
	b = base.F64_ne(h, h)
b:
	return b
a:
	return 0
}
func Fn35163(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 9218868437227405311
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = -4503599627370497
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8))) = 9218868437227405311
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8))) = -4503599627370497
		return
	}
a:
	return
}
func Fn35173(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 9218868437227405311
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = -4503599627370497
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8))) = 9218868437227405311
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8))) = -4503599627370497
		return
	}
a:
	return
}
func Fn35354(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, q, r, b, d, e, f, s, g, h, j, k, t, l, n i
	if l1 == 0 {
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		c = *I(p.Add(a, u(l0)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		r = base.I32_div_s(o-q, i(160))
		b = r + l1
		if b < 1 {
			g = 24 - b
			h = 25
			j = base.I32_div_u_s(g, h)
			k = c - j<<2
			t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			l = (j*h-g)*160 + t + 3840
			n = k
		} else {
			d = 25
			e = base.I32_div_u_s(b, d)
			f = c + e<<2
			s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			l = s + (b-e*d)*160
			n = f
		}
		*I(p.Add(a, v(u(l0))+4)) = l
		*I(p.Add(a, u(l0))) = n
	}
	return l0
}
func Fn35446(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, e, f, g, h, j, n, c, o, q, k, r, s i
	var t, w, x, y, z, A d
	l = m.G0
	b = l - 32
	m.G0 = b
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = t
	w = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(b))+16)) = w
	e = 0
	for {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		x = *D(p.Add(a, base.MemoryEA(m, v(u(f+-8)), 0, 8)))
		*D(p.Add(a, v(u(b))+8)) = x
		y = *D(p.Add(a, base.MemoryEA(m, v(u(f+-16)), 0, 8)))
		*D(p.Add(a, u(b))) = y
		g = 16
		h = b + g
		j = 0
		n = m.G0
		c = n - g
		m.G0 = c
		z = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = z
		A = *D(p.Add(a, u(b)))
		*D(p.Add(a, u(c))) = A
		o = Fn29370(m, c+8, c)
		a = m.M
		if o == j {
			k = j
		} else {
			q = Fn29652(m, h, b)
			a = m.M
			k = q
		}
		m.G0 = c + 16
		if k == 0 {
			break
		}
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 68, 4)))
		if u(s) <= u(e) {
			break
		}
		Fn30981(m, l2, 1)
		a = m.M
		e = e + 1
		continue
		break
	}
	m.G0 = b + 32
	return
}
func Fn35557(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, q, r, b, d, e, f, s, g, h, j, k, t, l, n i
	if l1 == 0 {
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		c = *I(p.Add(a, u(l0)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		r = base.I32_div_s(o-q, i(144))
		b = r + l1
		if b < 1 {
			g = 27 - b
			h = 28
			j = base.I32_div_u_s(g, h)
			k = c - j<<2
			t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			l = (j*h-g)*144 + t + 3888
			n = k
		} else {
			d = 28
			e = base.I32_div_u_s(b, d)
			f = c + e<<2
			s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			l = s + (b-e*d)*144
			n = f
		}
		*I(p.Add(a, v(u(l0))+4)) = l
		*I(p.Add(a, u(l0))) = n
	}
	return l0
}
func Fn35753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, q, r, b, d, e, f, s, g, h, j, k, t, l, n i
	if l1 == 0 {
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		c = *I(p.Add(a, u(l0)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		r = base.I32_div_s(o-q, i(160))
		b = r + l1
		if b < 1 {
			g = 24 - b
			h = 25
			j = base.I32_div_u_s(g, h)
			k = c - j<<2
			t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			l = (j*h-g)*160 + t + 3840
			n = k
		} else {
			d = 25
			e = base.I32_div_u_s(b, d)
			f = c + e<<2
			s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			l = s + (b-e*d)*160
			n = f
		}
		*I(p.Add(a, v(u(l0))+4)) = l
		*I(p.Add(a, u(l0))) = n
	}
	return l0
}
func Fn35918(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, q, r, b, d, e, f, s, g, h, j, k, t, l, n i
	if l1 == 0 {
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		c = *I(p.Add(a, u(l0)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		r = base.I32_div_s(o-q, i(144))
		b = r + l1
		if b < 1 {
			g = 27 - b
			h = 28
			j = base.I32_div_u_s(g, h)
			k = c - j<<2
			t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			l = (j*h-g)*144 + t + 3888
			n = k
		} else {
			d = 28
			e = base.I32_div_u_s(b, d)
			f = c + e<<2
			s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			l = s + (b-e*d)*144
			n = f
		}
		*I(p.Add(a, v(u(l0))+4)) = l
		*I(p.Add(a, u(l0))) = n
	}
	return l0
}
func Fn36079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, k, l, c, n, o, q, r i
	var s, t d
	var w j
	e = m.G0
	b = e - 16
	m.G0 = b
	f = Fn36080(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	Fn36075(m, s, t, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn36078(m, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(b))+12))
	m.G0 = b + 16
	return r
a:
	return 0
b:
	l = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if c == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	m.T0[o].(func(*base.Module, i))(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto a
}
func Fn36099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, n, o, f, g, q, b, r, s, h, j, k, l, c i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	f = o + l3
	g = 2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(f)>>(uint(g)%32))&1073741820)), 0, 4)))
	b = q + f&15*248
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if r != g {
		c = d
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if s != 2 {
		c = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 4)))
	k = *I(p.Add(a, v(u(b))+128))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k != l {
		goto b
	}
	if j == h {
		c = 1
		goto a
	}
b:
	c = base.B2i32(j == l) & base.B2i32(k == h)
a:
	return c
}
func Fn36120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, n, o, f, g, q, b, r, s, h, j, k, l, c i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	f = o + l3
	g = 2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(f)>>(uint(g)%32))&1073741820)), 0, 4)))
	b = q + f&15*248
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if r != g {
		c = d
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if s != 2 {
		c = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 4)))
	k = *I(p.Add(a, v(u(b))+128))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k != l {
		goto b
	}
	if j == h {
		c = 1
		goto a
	}
b:
	c = base.B2i32(j == l) & base.B2i32(k == h)
a:
	return c
}
func Fn36127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, n, o, f, g, q, b, r, s, h, j, k, l, c i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	f = o + l3
	g = 2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(f)>>(uint(g)%32))&1073741820)), 0, 4)))
	b = q + f&15*248
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if r != g {
		c = d
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if s != 2 {
		c = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 4)))
	k = *I(p.Add(a, v(u(b))+128))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k != l {
		goto b
	}
	if j == h {
		c = 1
		goto a
	}
b:
	c = base.B2i32(j == l) & base.B2i32(k == h)
a:
	return c
}
func Fn36146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, n, o, f, g, q, b, r, s, h, j, k, l, c i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	f = o + l3
	g = 2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(f)>>(uint(g)%32))&1073741820)), 0, 4)))
	b = q + f&15*248
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if r != g {
		c = d
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if s != 2 {
		c = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 4)))
	k = *I(p.Add(a, v(u(b))+128))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k != l {
		goto b
	}
	if j == h {
		c = 1
		goto a
	}
b:
	c = base.B2i32(j == l) & base.B2i32(k == h)
a:
	return c
}
func Fn36168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, n, o, f, g, q, b, r, s, h, j, k, l, c i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	f = o + l3
	g = 2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(f)>>(uint(g)%32))&1073741820)), 0, 4)))
	b = q + f&15*248
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if r != g {
		c = d
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if s != 2 {
		c = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 4)))
	k = *I(p.Add(a, v(u(b))+128))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k != l {
		goto b
	}
	if j == h {
		c = 1
		goto a
	}
b:
	c = base.B2i32(j == l) & base.B2i32(k == h)
a:
	return c
}
func Fn36175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, n, o, f, g, q, b, r, s, h, j, k, l, c i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	f = o + l3
	g = 2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(f)>>(uint(g)%32))&1073741820)), 0, 4)))
	b = q + f&15*248
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if r != g {
		c = d
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if s != 2 {
		c = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 4)))
	k = *I(p.Add(a, v(u(b))+128))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k != l {
		goto b
	}
	if j == h {
		c = 1
		goto a
	}
b:
	c = base.B2i32(j == l) & base.B2i32(k == h)
a:
	return c
}
func Fn36269(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, d, e, h, j, k, l, n, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	d = f - b
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = h
	*I(p.Add(a, v(u(l1))+4)) = e
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l1))+8)) = j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l1))+12)) = l
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = o
	return
}
func Fn36443(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, d, e, h, j, k, l, n, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	d = f - b
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = h
	*I(p.Add(a, v(u(l1))+4)) = e
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l1))+8)) = j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l1))+12)) = l
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = o
	return
}
func Fn36535(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, g, d, e, h, j, f, k, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = b + 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(g) < u(c) {
		goto b
	}
	*I(p.Add(a, u(l0))) = c
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if !(2 <= u(d)) {
		return d
	}
	f = Fn9036(m, 4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9706668
	Fn9040(m, f, 9706680, 3542)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9706668
	Fn9040(m, e, 9706680, 3542)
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
}
func Fn36544(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, g, d, e, h, j, f, k, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = b + 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(g) < u(c) {
		goto b
	}
	*I(p.Add(a, u(l0))) = c
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if !(2 <= u(d)) {
		return d
	}
	f = Fn9036(m, 4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9706668
	Fn9040(m, f, 9706680, 3542)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = Fn9036(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9706668
	Fn9040(m, e, 9706680, 3542)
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
}
func Fn38620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var l, a, n, o, f, g, q, r, s, h, d, t, k, e i
	var w j
	l = m.G0
	a = l - 32
	m.G0 = a
	n = Fn29286(m, a+24, l0, l3)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 20, 4))) = l3
	*I(p.Add(c, v(u(a))+16)) = l1
	f = 0
	*I(p.Add(c, v(u(a))+12)) = f
	*J(p.Add(c, v(u(a))+4)) = 0
	*B(p.Add(c, u(a))) = b(f)
	g = a + 4
	Fn38621(m, l0, l1, n, a, l2, l3)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	t = m.G0
	k = 16
	e = t - k
	m.G0 = e
	*I(p.Add(c, base.MemoryEA(m, v(u(e)), 12, 4))) = g
	Fn29782(m, e+12)
	c = m.M
	m.G0 = e + k
	m.G0 = a + 32
	return
a:
	return
b:
	r = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	s = m.G0
	h = 16
	d = s - h
	m.G0 = d
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 12, 4))) = g
	Fn29782(m, d+12)
	c = m.M
	m.G0 = d + h
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto a
}
func Fn38863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var l, a, n, o, f, g, q, r, s, h, d, t, k, e i
	var w j
	l = m.G0
	a = l - 32
	m.G0 = a
	n = Fn29298(m, a+24, l0, l3)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 20, 4))) = l3
	*I(p.Add(c, v(u(a))+16)) = l1
	f = 0
	*I(p.Add(c, v(u(a))+12)) = f
	*J(p.Add(c, v(u(a))+4)) = 0
	*B(p.Add(c, u(a))) = b(f)
	g = a + 4
	Fn38864(m, l0, l1, n, a, l2, l3)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	t = m.G0
	k = 16
	e = t - k
	m.G0 = e
	*I(p.Add(c, base.MemoryEA(m, v(u(e)), 12, 4))) = g
	Fn30222(m, e+12)
	c = m.M
	m.G0 = e + k
	m.G0 = a + 32
	return
a:
	return
b:
	r = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	s = m.G0
	h = 16
	d = s - h
	m.G0 = d
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 12, 4))) = g
	Fn30222(m, d+12)
	c = m.M
	m.G0 = d + h
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto a
}
func Fn39883(m *base.Module, l0 int32) float64 {
	b := m.M
	var e, f, h, a i
	var c, j, k, l, n, g d
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(b, v(u(l0))+4))
	h = base.I32_div_s(e-f, i(24))
	if u(h) < 4 {
		g = d(0)
	} else {
		a = e + -40
		c = d(0)
		for {
			if a+16 != f {
				j = *D(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8)))
				k = *D(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8)))
				l = *D(p.Add(b, base.MemoryEA(m, v(u(a+32)), 0, 8)))
				n = *D(p.Add(b, base.MemoryEA(m, v(u(a+8)), 0, 8)))
				a = a + -24
				c = base.F64_add(base.F64_mul(base.F64_add(j, k), base.F64_sub(l, n)), c)
				continue
			}
			break
			break
		}
		g = base.F64_mul(c, d(0.5))
	}
	return g
}
func Fn40299(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, f, g, q, z, A, r, h, k, B, C, D, E, s, t, F j
	var G, H, K j
	var L, c, N, e, O, w, P, b, x, y, l, n i
	var Q d
	o = 0
	L = m.G0
	c = L - 32
	m.G0 = c
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = N
	f = o
	g = o
	for {
		O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		if e != O {
			w = c + 16
			P = m.G0
			b = P - 48
			m.G0 = b
			x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
			y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
			if x != y {
				z = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = z
				A = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = A
				r = 0
				l = x
				h = r
				k = r
				for {
					n = l + 24
					if n == y {
						s = h
						t = k
						break
					}
					Q = Fn40206(m, b+32, l, n)
					a = m.M
					Fn9596(m, b+16, Q)
					a = m.M
					B = *J(p.Add(a, v(u(b))+16))
					C = *J(p.Add(a, v(u(b))+24))
					Fn9591(m, b, h, k, B, C)
					a = m.M
					D = *J(p.Add(a, v(u(b))+8))
					E = *J(p.Add(a, u(b)))
					l = n
					h = E
					k = D
					continue
					break
				}
			} else {
				q = 0
				s = q
				t = q
			}
			*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = s
			*J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = t
			m.G0 = b + 48
			F = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
			G = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
			Fn9591(m, c, f, g, F, G)
			a = m.M
			H = *J(p.Add(a, v(u(c))+8))
			K = *J(p.Add(a, u(c)))
			e = e + 20
			f = K
			g = H
			continue
		}
		break
		break
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = g
	m.G0 = c + 32
	return
}
func Fn40300(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, f, g, q, h, k, y, z, A, B, r, s, C, D, E, F j
	var G, b, H, e, K, t, L, c, w, x, l, n i
	var N d
	o = 0
	G = m.G0
	b = G - 32
	m.G0 = b
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = H
	f = o
	g = o
	for {
		K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		if e != K {
			t = b + 16
			q = 0
			L = m.G0
			c = L - 32
			m.G0 = c
			w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
			if w != x {
				h = q
				l = w
				k = 0
				for {
					n = l + 24
					if n == x {
						r = h
						s = k
						break
					}
					N = Fn37565(m, l, n)
					a = m.M
					Fn9596(m, c+16, N)
					a = m.M
					y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
					z = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
					Fn9591(m, c, h, k, y, z)
					a = m.M
					A = *J(p.Add(a, v(u(c))+8))
					B = *J(p.Add(a, u(c)))
					h = B
					l = n
					k = A
					continue
					break
				}
			} else {
				r = q
				s = 0
			}
			*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = r
			*J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = s
			m.G0 = c + 32
			C = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
			D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
			Fn9591(m, b, f, g, C, D)
			a = m.M
			E = *J(p.Add(a, v(u(b))+8))
			F = *J(p.Add(a, u(b)))
			e = e + 20
			f = F
			g = E
			continue
		}
		break
		break
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = g
	m.G0 = b + 32
	return
}
func Fn40340(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e, f, g, h i
	var k j
	c = m.G0
	a = c - 32
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = Fn40082(m, d, e)
	b = m.M
	if f == 0 {
		m.G0 = a + 32
		return
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 10890480
	*J(p.Add(b, v(u(a))+20)) = 231928234038
	*I(p.Add(b, v(u(a))+16)) = 558803
	*I(p.Add(b, v(u(a))+12)) = 242149
	Fn40312(m, a+28, a+12)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		h = i(m.ExcTag)
		k = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = a
		{
			m.ExcTag = u(h)
			m.ExcVals[0] = v(k)
			m.ExcPending = 1
		}
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn40347(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e, f, g, h i
	var k j
	c = m.G0
	a = c - 32
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = Fn40354(m, d, e)
	b = m.M
	if f == 0 {
		m.G0 = a + 32
		return
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 10890480
	*J(p.Add(b, v(u(a))+20)) = 231928234038
	*I(p.Add(b, v(u(a))+16)) = 558916
	*I(p.Add(b, v(u(a))+12)) = 242149
	Fn40312(m, a+28, a+12)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		h = i(m.ExcTag)
		k = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = a
		{
			m.ExcTag = u(h)
			m.ExcVals[0] = v(k)
			m.ExcPending = 1
		}
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn40367(m *base.Module, l0 int32) {
	b := m.M
	var d, a, e, f, g, c, h, k i
	var l j
	d = m.G0
	a = d - 32
	m.G0 = a
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e != f {
		c = 0
	} else {
		g = Fn31106(m, l0+28)
		b = m.M
		c = g
	}
	if c == 0 {
		m.G0 = a + 32
		return
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 10890480
	*J(p.Add(b, v(u(a))+20)) = 231928234038
	*I(p.Add(b, v(u(a))+16)) = 558560
	*I(p.Add(b, v(u(a))+12)) = 242149
	Fn40312(m, a+28, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		k = i(m.ExcTag)
		l = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = a
		{
			m.ExcTag = u(k)
			m.ExcVals[0] = v(l)
			m.ExcPending = 1
		}
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn40371(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e, f, g, h i
	var k j
	c = m.G0
	a = c - 32
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = Fn31944(m, d, e)
	b = m.M
	if f == 0 {
		m.G0 = a + 32
		return
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 10890480
	*J(p.Add(b, v(u(a))+20)) = 231928234038
	*I(p.Add(b, v(u(a))+16)) = 558339
	*I(p.Add(b, v(u(a))+12)) = 242149
	Fn40312(m, a+28, a+12)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		h = i(m.ExcTag)
		k = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = a
		{
			m.ExcTag = u(h)
			m.ExcVals[0] = v(k)
			m.ExcPending = 1
		}
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn40384(m *base.Module, l0 int32) {
	b := m.M
	var d, a, e, f, g, c, h, k i
	var l j
	d = m.G0
	a = d - 32
	m.G0 = a
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e != f {
		c = 0
	} else {
		g = Fn33137(m, l0+28)
		b = m.M
		c = g
	}
	if c == 0 {
		m.G0 = a + 32
		return
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 10890480
	*J(p.Add(b, v(u(a))+20)) = 231928234038
	*I(p.Add(b, v(u(a))+16)) = 558665
	*I(p.Add(b, v(u(a))+12)) = 242149
	Fn40312(m, a+28, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		k = i(m.ExcTag)
		l = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = a
		{
			m.ExcTag = u(k)
			m.ExcVals[0] = v(l)
			m.ExcPending = 1
		}
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn40388(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e, f, g, h i
	var k j
	c = m.G0
	a = c - 32
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = Fn33894(m, d, e)
	b = m.M
	if f == 0 {
		m.G0 = a + 32
		return
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 10890480
	*J(p.Add(b, v(u(a))+20)) = 231928234038
	*I(p.Add(b, v(u(a))+16)) = 558449
	*I(p.Add(b, v(u(a))+12)) = 242149
	Fn40312(m, a+28, a+12)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		h = i(m.ExcTag)
		k = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = a
		{
			m.ExcTag = u(h)
			m.ExcVals[0] = v(k)
			m.ExcPending = 1
		}
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn40571(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, d, g, h, k, n, o i
	var q, r, s, t, l, w j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = 8
	f = c + e
	q = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = d + e
	r = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(f))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, u(c))) = t
	*J(p.Add(a, u(d))) = s
	*J(p.Add(a, u(g))) = q
	l = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	h = 20
	k = d + h
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 1))) = b(n)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, v(u(c))+16)) = o
	*U(p.Add(a, v(u(d))+16)) = u(l)
	w = j(v(l) >> 32)
	*B(p.Add(a, u(k))) = b(w)
	return
}
func Fn40658(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, d, e, h, j, k, l, n, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	d = f - b
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = h
	*I(p.Add(a, v(u(l1))+4)) = e
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l1))+8)) = j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l1))+12)) = l
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = o
	return
}
func Fn40811(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, d, g, h, k, n, o i
	var q, r, s, t, l, w j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = 8
	f = c + e
	q = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = d + e
	r = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(f))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, u(c))) = t
	*J(p.Add(a, u(d))) = s
	*J(p.Add(a, u(g))) = q
	l = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	h = 20
	k = d + h
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 1))) = b(n)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, v(u(c))+16)) = o
	*U(p.Add(a, v(u(d))+16)) = u(l)
	w = j(v(l) >> 32)
	*B(p.Add(a, u(k))) = b(w)
	return
}
func Fn40912(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, d, e, h, j, k, l, n, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	d = f - b
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = h
	*I(p.Add(a, v(u(l1))+4)) = e
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l1))+8)) = j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l1))+12)) = l
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = o
	return
}
func Fn40993(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var h, j, k, l, e, n, b, o, q, r, s, t, w, x, y, z i
	var A, c, f, g d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 68, 4)))
	k = m.T0[j].(func(*base.Module, i, i) i)(m, l2, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = l0 + 8
	A = Fn40996(m, l1, k, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = 1
	c = A
b:
	o = *I(p.Add(a, u(l2)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if u(b) < u(r) {
		goto c
	}
	return c
a:
	return d(0)
c:
	t = *I(p.Add(a, u(l2)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 68, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, l2, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = Fn40996(m, l1, x, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if base.F64_lt(f, c) != 0 {
		goto d
	}
	g = c
e:
	b = b + 1
	c = g
	goto b
d:
	g = f
	goto e
}
func Fn42168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, g, b, h, k i
	var l, d, e j
	f = m.G0
	c = Fn9012(m, 328)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 320, 8))) = 4599147340456662360
		d = 0
		*J(p.Add(a, v(u(b))+312)) = d
		e = 4606709090479180769
		*J(p.Add(a, v(u(b))+296)) = e
		*J(p.Add(a, v(u(b))+304)) = e
		*J(p.Add(a, v(u(b))+32)) = d
		*I(p.Add(a, u(b))) = 10910112
		return b
	}
	k = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, c, 328)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(l)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn42173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, f, b, g, h i
	var k, d j
	e = m.G0
	c = Fn9012(m, 328)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 320, 8))) = 4599147340456662360
		d = 0
		*J(p.Add(a, v(u(b))+312)) = d
		*J(p.Add(a, v(u(b))+304)) = 4607182418800017408
		*J(p.Add(a, v(u(b))+296)) = 4605975682916830030
		*J(p.Add(a, v(u(b))+32)) = d
		*I(p.Add(a, u(b))) = 10910620
		return b
	}
	h = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9018(m, c, 328)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn42285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, e, k, b, l, n, c i
	var o j
	var q, f, r, g d
	h = m.G0
	e = Fn9012(m, 328)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = Fn41958(m, e, l2)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 304, 8))) = 4612971337489716876
		*J(p.Add(a, v(u(b))+296)) = 4607182418800017408
		*I(p.Add(a, u(b))) = 10920860
		c = b + 296
		*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 24, 8))) = 0
		q = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		f = base.F64_add(q, d(1))
		r = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		g = base.F64_sqrt(base.F64_div(f, r))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = g
		*D(p.Add(a, v(u(c))+16)) = base.F64_div(g, f)
		*I(p.Add(a, u(b))) = 10920492
		return b
	}
	n = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	Fn9018(m, e, 328)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn42292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, e, k, b, l, n, c i
	var o j
	var q, f, r, g d
	h = m.G0
	e = Fn9012(m, 328)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = Fn41958(m, e, l2)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 304, 8))) = 4610719537676031628
		*J(p.Add(a, v(u(b))+296)) = 4602678819172646912
		*I(p.Add(a, u(b))) = 10921400
		c = b + 296
		*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 24, 8))) = 0
		q = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		f = base.F64_add(q, d(1))
		r = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		g = base.F64_sqrt(base.F64_div(f, r))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = g
		*D(p.Add(a, v(u(c))+16)) = base.F64_div(g, f)
		*I(p.Add(a, u(b))) = 10921028
		return b
	}
	n = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	Fn9018(m, e, 328)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn42601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, c, g, h, k, l, n, o i
	var q, r j
	_ = n
	d = m.G0
	e = Fn9012(m, 400)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	c = Fn41958(m, e, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 1))) = b(h)
	*I(p.Add(a, u(c))) = 10947272
	Fn42602(m, l1, c+8, c+296)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	*I(p.Add(a, u(c))) = 10946808
	return c
a:
	o = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, e, 400)
	a = m.M
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
b:
	return 0
c:
	l = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10893948
	n = Fn41872(m, c+8)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	goto a
}
func Fn42682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, F, G, H, I, J, K, o, C, L, N, q, r, O, P, Q d
	var R, e, c, S, s, t, T, U, V, W, f, X, w, x, Y, Z d
	var aa, ab, g, ac, ad, E d
	var ae, h, y, af, ag, k, z, ah, ai, l, A, aj, ak, n, B, al i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	if base.F64_le(base.F64_abs(b), d(1e-10)) == 0 {
		ae = m.G0
		h = ae - 16
		m.G0 = h
		y = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
		if 1072243195 < u(y) {
			if u(y) < 2146435072 {
				af = Fn11984(m, b, h)
				a = m.M
				I = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
				J = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
				K = Fn11988(m, I, J, af&1)
				a = m.M
				o = K
			} else {
				o = base.F64_sub(b, b)
			}
		} else {
			if u(y) < 1044381696 {
				o = b
			} else {
				H = Fn11988(m, b, d(0), 0)
				a = m.M
				o = H
			}
		}
		m.G0 = h + 16
		C = base.F64_div(d(1), o)
		L = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		ag = m.G0
		k = ag - 16
		m.G0 = k
		z = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
		if 1072243195 < u(z) {
			if u(z) < 2146435072 {
				ah = Fn11984(m, b, k)
				a = m.M
				q = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
				r = *D(p.Add(a, u(k)))
				switch ah & 3 {
				default:
					O = Fn11985(m, r, q, 1)
					a = m.M
					e = O
				case 1:
					P = Fn11982(m, r, q)
					a = m.M
					e = P
				case 2:
					Q = Fn11985(m, r, q, 1)
					a = m.M
					e = base.F64_neg(Q)
				case 3:
					R = Fn11982(m, r, q)
					a = m.M
					e = base.F64_neg(R)
				}
			} else {
				e = base.F64_sub(b, b)
			}
		} else {
			if u(z) < 1045430272 {
				e = b
			} else {
				N = Fn11985(m, b, d(0), 0)
				a = m.M
				e = N
			}
		}
		m.G0 = k + 16
		c = base.F64_mul(L, e)
		ai = m.G0
		l = ai - 16
		m.G0 = l
		A = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
		if 1072243195 < u(A) {
			if u(A) < 2146435072 {
				aj = Fn11984(m, c, l)
				a = m.M
				s = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
				t = *D(p.Add(a, u(l)))
				switch aj & 3 {
				default:
					T = Fn11985(m, t, s, 1)
					a = m.M
					f = T
				case 1:
					U = Fn11982(m, t, s)
					a = m.M
					f = U
				case 2:
					V = Fn11985(m, t, s, 1)
					a = m.M
					f = base.F64_neg(V)
				case 3:
					W = Fn11982(m, t, s)
					a = m.M
					f = base.F64_neg(W)
				}
			} else {
				f = base.F64_sub(c, c)
			}
		} else {
			if u(A) < 1045430272 {
				f = c
			} else {
				S = Fn11985(m, c, d(0), 0)
				a = m.M
				f = S
			}
		}
		m.G0 = l + 16
		*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(C, f)
		ak = m.G0
		n = ak - 16
		m.G0 = n
		B = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
		if 1072243195 < u(B) {
			if u(B) < 2146435072 {
				al = Fn11984(m, c, n)
				a = m.M
				w = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
				x = *D(p.Add(a, u(n)))
				switch al & 3 {
				default:
					Y = Fn11982(m, x, w)
					a = m.M
					g = Y
				case 1:
					Z = Fn11985(m, x, w, 1)
					a = m.M
					g = base.F64_neg(Z)
				case 2:
					aa = Fn11982(m, x, w)
					a = m.M
					g = base.F64_neg(aa)
				case 3:
					ab = Fn11985(m, x, w, 1)
					a = m.M
					g = ab
				}
			} else {
				g = base.F64_sub(c, c)
			}
		} else {
			if u(B) < 1044816030 {
				g = d(1)
			} else {
				X = Fn11982(m, c, d(0))
				a = m.M
				g = X
			}
		}
		m.G0 = n + 16
		ac = *D(p.Add(a, u(l3)))
		ad = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
		E = base.F64_add(base.F64_mul(C, base.F64_sub(d(1), g)), base.F64_sub(ac, ad))
	} else {
		F = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = F
		G = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8)))
		E = G
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = E
	return
}
func Fn42854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, d, f, c, g, h, k i
	var l j
	e = m.G0
	d = Fn9012(m, 328)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = Fn41958(m, d, l2)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		k = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 320, 1))) = b(k)
		*J(p.Add(a, v(u(c))+312)) = 4604825592964115149
		*J(p.Add(a, v(u(c))+304)) = 4609456196179884224
		*J(p.Add(a, v(u(c))+296)) = 4606281686903888832
		*J(p.Add(a, v(u(c))+32)) = 0
		*I(p.Add(a, u(c))) = 10969432
		return c
	}
	h = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9018(m, d, 328)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(l)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn42866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, d, f, c, g, h, k i
	var l j
	e = m.G0
	d = Fn9012(m, 328)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = Fn41958(m, d, l2)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		k = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 320, 1))) = b(k)
		*J(p.Add(a, v(u(c))+312)) = 4604773465268811855
		*J(p.Add(a, v(u(c))+304)) = 4609383553117894738
		*J(p.Add(a, v(u(c))+296)) = 4606434254057890609
		*J(p.Add(a, v(u(c))+32)) = 0
		*I(p.Add(a, u(c))) = 10970552
		return c
	}
	h = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9018(m, d, 328)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(l)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn42909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var w, t, k, x, g, r, y, z, A, h, s, B i
	var C, f, E, l, n, F, G, H, I, c, b, J, K, L, o, q d
	var N, O, P, Q, e, R, S d
	w = m.G0
	t = 16
	k = w - t
	m.G0 = k
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 8)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	x = m.G0
	g = x - t
	m.G0 = g
	r = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(r) {
		if u(r) < 2146435072 {
			y = Fn11984(m, f, g)
			a = m.M
			l = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
			n = *D(p.Add(a, u(g)))
			switch y & 3 {
			default:
				F = Fn11985(m, n, l, 1)
				a = m.M
				c = F
			case 1:
				G = Fn11982(m, n, l)
				a = m.M
				c = G
			case 2:
				H = Fn11985(m, n, l, 1)
				a = m.M
				c = base.F64_neg(H)
			case 3:
				I = Fn11982(m, n, l)
				a = m.M
				c = base.F64_neg(I)
			}
		} else {
			c = base.F64_sub(f, f)
		}
	} else {
		if u(r) < 1045430272 {
			c = f
		} else {
			E = Fn11985(m, f, d(0), 0)
			a = m.M
			c = E
		}
	}
	m.G0 = g + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = base.F64_mul(C, c)
	b = Fn42012(m, k+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		return
	}
	J = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	K = *D(p.Add(a, v(u(l0))+296))
	A = m.G0
	h = A - 16
	m.G0 = h
	s = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(s) {
		if u(s) < 2146435072 {
			B = Fn11984(m, b, h)
			a = m.M
			o = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
			q = *D(p.Add(a, u(h)))
			switch B & 3 {
			default:
				N = Fn11982(m, q, o)
				a = m.M
				e = N
			case 1:
				O = Fn11985(m, q, o, 1)
				a = m.M
				e = base.F64_neg(O)
			case 2:
				P = Fn11982(m, q, o)
				a = m.M
				e = base.F64_neg(P)
			case 3:
				Q = Fn11985(m, q, o, 1)
				a = m.M
				e = Q
			}
		} else {
			e = base.F64_sub(b, b)
		}
	} else {
		if u(s) < 1044816030 {
			e = d(1)
		} else {
			L = Fn11982(m, b, d(0))
			a = m.M
			e = L
		}
	}
	m.G0 = h + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(e, base.F64_mul(K, J))
	R = *D(p.Add(a, v(u(l0))+304))
	S = *D(p.Add(a, v(u(l0))+312))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(R, base.F64_mul(b, base.F64_add(base.F64_mul(base.F64_mul(b, b), S), d(1))))
	m.G0 = k + 16
	return
}
func Fn42950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var w, t, k, x, g, r, y, z, h, s, A, B i
	var C, e, E, l, n, F, G, H, I, b, J, f, K, o, q, L d
	var N, O, P, c, Q d
	w = m.G0
	t = 16
	k = w - t
	m.G0 = k
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	e = base.F64_div(C, d(1.38725))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = e
	x = m.G0
	g = x - t
	m.G0 = g
	r = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(r) {
		if u(r) < 2146435072 {
			y = Fn11984(m, e, g)
			a = m.M
			l = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
			n = *D(p.Add(a, u(g)))
			switch y & 3 {
			default:
				F = Fn11982(m, n, l)
				a = m.M
				b = F
			case 1:
				G = Fn11985(m, n, l, 1)
				a = m.M
				b = base.F64_neg(G)
			case 2:
				H = Fn11982(m, n, l)
				a = m.M
				b = base.F64_neg(H)
			case 3:
				I = Fn11985(m, n, l, 1)
				a = m.M
				b = I
			}
		} else {
			b = base.F64_sub(e, e)
		}
	} else {
		if u(r) < 1044816030 {
			b = d(1)
		} else {
			E = Fn11982(m, e, d(0))
			a = m.M
			b = E
		}
	}
	m.G0 = g + 16
	J = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(J, base.F64_mul(b, d(0.92483)))
	f = *D(p.Add(a, u(l5)))
	z = m.G0
	h = z - 16
	m.G0 = h
	s = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(s) {
		if u(s) < 2146435072 {
			A = Fn11984(m, f, h)
			a = m.M
			o = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
			q = *D(p.Add(a, u(h)))
			switch A & 3 {
			default:
				L = Fn11985(m, q, o, 1)
				a = m.M
				c = L
			case 1:
				N = Fn11982(m, q, o)
				a = m.M
				c = N
			case 2:
				O = Fn11985(m, q, o, 1)
				a = m.M
				c = base.F64_neg(O)
			case 3:
				P = Fn11982(m, q, o)
				a = m.M
				c = base.F64_neg(P)
			}
		} else {
			c = base.F64_sub(f, f)
		}
	} else {
		if u(s) < 1045430272 {
			c = f
		} else {
			K = Fn11985(m, f, d(0), 0)
			a = m.M
			c = K
		}
	}
	m.G0 = h + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = base.F64_div(c, d(0.88022))
	Q = Fn42012(m, k+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		return
	}
	*D(p.Add(a, u(l5))) = base.F64_div(Q, d(0.8855))
	m.G0 = k + 16
	return
}
func Fn43032(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, q, c, j, r, e, s, g, t, k, w, l, f, h, x, y i
	var z, n, o i
	_ = s
	d = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	j = 8
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	e = *I(p.Add(a, v(u(l1))+4))
	s = base.B2i32(e < d)
	if e < d {
		goto a
	}
	g = l1 + j
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if e < d {
		goto c
	}
	k = e
d:
	w = m.G0
	l = 16
	f = w - l
	m.G0 = f
	Fn36991(m, c+j, g, g+k<<2, l2, f+15, f+14)
	a = m.M
	m.G0 = f + l
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if h != x {
		n = d
		o = h
		goto e
	}
	y = Fn43036(m, l1, h, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto f
	}
	n = 1
	o = y
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(n)
	*I(p.Add(a, u(l0))) = o
	m.G0 = c + 16
	return
a:
	g = r
	goto b
c:
	k = t
	goto d
f:
	return
}
func Fn43234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var b, d, e, f, g, h, k i
	var c j
	_ = h
	if l2 == l3 {
		goto a
	}
	b = l2
b:
	if b == l3 {
		goto c
	}
	Fn43237(m, l1, l0, b, l4, l5, l6, l7)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto d
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if e == 0 {
		b = b + 160
		goto b
	}
a:
	return
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	g = *I(p.Add(a, v(u(l1))+28))
	if g == 1 {
		goto e
	}
	if f == 0 {
		goto f
	}
e:
	h = *I(p.Add(a, v(u(l1))+24))
f:
	*I(p.Add(a, u(l1))) = 0
	c = 0
	*J(p.Add(a, v(u(l1))+24)) = c
	k = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l1))+12)) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+29)), 0, 8))) = c
	goto a
d:
	return
}
func Fn43235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var b, d, e, f, g, h, k i
	var c j
	_ = h
	if l2 == l3 {
		goto a
	}
	b = l2
b:
	if b == l3 {
		goto c
	}
	Fn43238(m, l1, l0, b, l4, l5, l6, l7)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto d
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if e == 0 {
		b = b + 160
		goto b
	}
a:
	return
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	g = *I(p.Add(a, v(u(l1))+28))
	if g == 1 {
		goto e
	}
	if f == 0 {
		goto f
	}
e:
	h = *I(p.Add(a, v(u(l1))+24))
f:
	*I(p.Add(a, u(l1))) = 0
	c = 0
	*J(p.Add(a, v(u(l1))+24)) = c
	k = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l1))+12)) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+29)), 0, 8))) = c
	goto a
d:
	return
}
func Fn43634(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, k, l, n, c, d, o, q, e i
	var r j
	_ = f
	f = Fn8150(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 159, 1))))
	if -1 < h {
	} else {
		k = *I(p.Add(a, v(u(l0))+148))
		l = *I(p.Add(a, v(u(l0))+156))
		Fn9018(m, k, l&2147483647)
		a = m.M
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 148, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+148)), 0, 8))) = r
	e = 156
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = n
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 159, 1))) = b(c)
	*B(p.Add(a, v(u(l1))+148)) = b(c)
	d = 164
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 1))) = b(o)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = q
	return l0
}
func Fn43753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, n, d, o, q, e, f, b, r, s, t, w, x, y, g i
	var z, h j
	c = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4604, 4)))
	n = *I(p.Add(a, v(u(l0))+v(k[30])))
	if n < c {
		d = l
	} else {
		d = l0 + 4604
	}
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18376480, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+q*36)), 0, 4)))
	if e != 0 {
		if l1 != 0 {
			f = 280
		} else {
			f = 16
		}
		b = e + f
		r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 248, 4)))
		if r != 0 {
			g = c
		} else {
			s = *I(p.Add(a, v(u(b))+152))
			if s != 2 {
				z = *J(p.Add(a, v(u(b))+64))
				h = z
			} else {
				t = *I(p.Add(a, v(u(b))+104))
				w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
				x = *I(p.Add(a, v(u(b))+56))
				y = *I(p.Add(a, v(u(b))+84))
				h = base.I64_extend_i32_s(w + x - y)
			}
			g = base.B2i32(h == 0)
		}
		return g
	}
	return 1
}
func Fn43794(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, h, c, k, l, n i
	var d, e j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10996940
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = 0
	if b == 0 {
		d = 0
		*J(p.Add(a, v(u(l0))+8)) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = d
		return l0
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	m.T0[g].(func(*base.Module, i))(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, v(u(l0))+8)) = e
	c = *I(p.Add(a, v(u(l0))+20))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = e
	if c == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	m.T0[l].(func(*base.Module, i))(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return l0
a:
	return 0
}
func Fn44113(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, l, n, o, d i
	var q, r j
	_ = l
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 14200, 4)))
	c = 1
	*I(p.Add(a, v(u(l1))+v(k[31]))) = f | c
	g = i(*B(p.Add(a, v(u(l1))+v(k[32]))))
	if g != c {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+v(k[33])))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 112
	l = Fn45066(m, h, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 4))) = 0
c:
	m.G0 = b + 16
	return 0
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	q = *J(p.Add(a, v(u(l0))+96))
	*U(p.Add(a, base.MemoryEA(m, v(u(d)), 1312, 4))) = u(q)
	r = *J(p.Add(a, v(u(l0))+104))
	*U(p.Add(a, base.MemoryEA(m, v(u(d)), 1316, 4))) = u(r)
	goto c
b:
	return 0
}
func Fn44325(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, f, d, h, k, l, n, o, q, r, s, e i
	g = m.G0
	c = g - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	d = Fn9478(m, f)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(d)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	l = m.T0[k].(func(*base.Module, i, i, j) i)(m, l1, c+15, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	e = 1
b:
	m.G0 = c + 16
	return e
c:
	if d != 0 {
		goto d
	}
	e = 0
	goto b
a:
	return 0
d:
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = m.T0[q].(func(*base.Module, i, i, j) i)(m, l1, f, base.I64_extend_i32_u(d))
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r
	goto b
}
func Fn44837(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, d, b, e, f, l, c, n, o, g, h, j i
	k = *I(p.Add(a, base.MemoryEA(m, 36, 16043876, 4)))
	d = k + 1
	b = l2
	for {
		e = b + 1
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 1))))
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+f)), 0, 1))))
		if l&8 != 0 {
			b = e
			continue
		}
		break
		break
	}
	if f == 58 {
		c = e
		for {
			n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
			o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 1))))
			if o&8 != 0 {
				c = c + 1
				continue
			}
			break
			break
		}
		j = 0
		g = c + j
		h = j
	} else {
		g = b + 0
		h = 1
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = g
	*I(p.Add(a, u(l0))) = h
	return
}
func Fn44918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, d, e, c, f, o, q, r, g, h i
	var s, t j
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	n = *I(p.Add(a, v(u(l0))+40))
	if n < 0 {
		goto b
	}
	d = l0 + 44
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d + l1<<2 + -4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if e == 0 {
		goto a
	}
	c = e
	f = l2
d:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	Fn44914(m, l0, b+12, s, t, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	q = *I(p.Add(a, v(u(b))+12))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if r == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if h != 0 {
		c = h
		f = g + 16
		goto d
	}
a:
	m.G0 = b + 16
	return
b:
	d = l
	goto c
e:
	return
}
func Fn44931(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, q, r, e, c, b, s, f, g, t, w, h, k i
	var x, y, l, n j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if d == 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	e = d
	c = r
b:
	x = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	b = e
c:
	y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	if x < y {
		goto d
	}
	s = *I(p.Add(a, u(l1)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, u(l1))) = f + 16
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if g != 0 {
		b = g
		goto c
	}
a:
	return 0
e:
	return t
d:
	l = *J(p.Add(a, u(b)))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	t = base.B2i32(l < n)
	if l < n {
		goto f
	}
	w = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, u(l0))) = h + 16
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if k != 0 {
		e = b
		c = k
		goto b
	}
f:
	goto e
}
func Fn45068(m *base.Module, l0 int32) {
	a := m.M
	var k, b, l, c, n, f, d, g, e, o, q, r, h, s, j i
	_ = l
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	l = base.B2i32(b < 0)
	if b < 0 {
		goto a
	}
	c = b
b:
	if c == 0 {
		j = b
		goto c
	}
	n = *I(p.Add(a, v(u(l0))+8))
	if b < 0 {
		goto d
	}
	f = l0 + 8
e:
	d = f
	g = c << 2
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if e == 0 {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	m.T0[q].(func(*base.Module, i))(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto h
	}
g:
	h = g + -4
	if h != 0 {
		d = d + 4
		g = h
		goto f
	}
	s = *I(p.Add(a, v(u(l0))+4))
	j = s
c:
	if j < 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	return
a:
	c = k
	goto b
d:
	f = n
	goto e
h:
	return
i:
	*I(p.Add(a, v(u(l0))+12)) = 0
	return
}
func Fn45088(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var c, d, e, f, g i
	var h, k, l, n, o, q, r, s j
	c = Fn2713(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = c
	if c != 0 {
		goto b
	}
	return 1
a:
	return 0
b:
	h = j(v(l1) >> 4)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 59, 1))) = b(h)
	k = j(v(l1) >> 60)
	*B(p.Add(a, v(u(l0))+52)) = b(k)
	l = j(v(l1) >> 12)
	*B(p.Add(a, v(u(l0))+58)) = b(l)
	n = j(v(l1) >> 52)
	*B(p.Add(a, v(u(l0))+53)) = b(n)
	o = j(v(l1) >> 20)
	*B(p.Add(a, v(u(l0))+57)) = b(o)
	q = j(v(l1) >> 44)
	*B(p.Add(a, v(u(l0))+54)) = b(q)
	r = j(v(l1) >> 28)
	*B(p.Add(a, v(u(l0))+56)) = b(r)
	s = j(v(l1) >> 36)
	*B(p.Add(a, v(u(l0))+55)) = b(s)
	e = *I(p.Add(a, v(u(l0))+8))
	f = Fn2722(m, e, 9486960, l0+12, l0+44, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return base.B2i32(f == 0)
}
func Fn45096(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var c, d, e, f, g i
	var h, k, l, n, o, q, r, s j
	c = Fn2713(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = c
	if c != 0 {
		goto b
	}
	return 1
a:
	return 0
b:
	h = j(v(l1) >> 4)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 59, 1))) = b(h)
	k = j(v(l1) >> 60)
	*B(p.Add(a, v(u(l0))+52)) = b(k)
	l = j(v(l1) >> 12)
	*B(p.Add(a, v(u(l0))+58)) = b(l)
	n = j(v(l1) >> 52)
	*B(p.Add(a, v(u(l0))+53)) = b(n)
	o = j(v(l1) >> 20)
	*B(p.Add(a, v(u(l0))+57)) = b(o)
	q = j(v(l1) >> 44)
	*B(p.Add(a, v(u(l0))+54)) = b(q)
	r = j(v(l1) >> 28)
	*B(p.Add(a, v(u(l0))+56)) = b(r)
	s = j(v(l1) >> 36)
	*B(p.Add(a, v(u(l0))+55)) = b(s)
	e = *I(p.Add(a, v(u(l0))+8))
	f = Fn2722(m, e, 9486960, l0+12, l0+44, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return base.B2i32(f == 0)
}
func Fn45522(m *base.Module, l0 int32) {
	a := m.M
	var s, c, d, b, g, h, e, j, k, l, n, o, t, q, w, f i
	var r, x i
	s = m.G0
	c = s - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if b == g {
			f = b
			r = d
		} else {
			h = g
			for {
				e = h + -12
				*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = e
				j = c + 12
				k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
				l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
				if l == 0 {
				} else {
					Fn14958(m, k, l)
					a = m.M
					n = *I(p.Add(a, u(j)))
					o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
					t = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
					Fn9018(m, o, t-o)
					a = m.M
				}
				if e != b {
					h = e
					continue
				}
				break
				break
			}
			q = *I(p.Add(a, u(l0)))
			w = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
			f = w
			r = q
		}
		*I(p.Add(a, v(u(d))+4)) = b
		x = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
		Fn9018(m, f, x-f)
		a = m.M
	}
	m.G0 = c + 16
	return
}
func Fn45525(m *base.Module, l0 int32) {
	a := m.M
	var o, c, b, f, g, d, h, j, k, l, n, q, r, e, s i
	o = m.G0
	c = o - 16
	m.G0 = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if b == f {
			e = b
		} else {
			g = f
			for {
				d = g + -12
				*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = d
				h = c + 12
				j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
				k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
				if k == 0 {
				} else {
					Fn14958(m, j, k)
					a = m.M
					l = *I(p.Add(a, u(h)))
					n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
					q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
					Fn9018(m, n, q-n)
					a = m.M
				}
				if d != b {
					g = d
					continue
				}
				break
				break
			}
			r = *I(p.Add(a, u(l0)))
			e = r
		}
		*I(p.Add(a, v(u(l0))+4)) = b
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		Fn9018(m, e, s-e)
		a = m.M
		*I(p.Add(a, v(u(l0))+8)) = 0
		*J(p.Add(a, u(l0))) = 0
	}
	m.G0 = c + 16
	return
}
func Fn45562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, s, d, t, e, w, f, g, h, j, q, k, x, l, n i
	var o, y, r i
	_, _ = t, x
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8024, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	t = base.B2i32(d < b)
	if d < b {
		e = s
	} else {
		e = c + 8
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if d < b {
		f = w
	} else {
		f = d
	}
	if f == 0 {
		o = e
	} else {
		g = e
		h = f
		for {
			j = i(u(h) >> 1)
			q = g + j<<2
			k = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
			x = base.B2i32(u(k) < u(l1))
			if u(k) < u(l1) {
				l = q + 4
			} else {
				l = g
			}
			if u(k) < u(l1) {
				n = h + (j ^ -1)
			} else {
				n = j
			}
			if n != 0 {
				g = l
				h = n
				continue
			}
			break
			break
		}
		o = l
	}
	if o == e+f<<2 {
		r = b
	} else {
		y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
		r = base.B2i32(u(y) <= u(l1))
	}
	return r
}
func Fn45721(m *base.Module, l0 int32) {
	a := m.M
	var g, c, d, b, f, e, h i
	g = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g+384)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if d == 0 {
	} else {
		b = d
		for {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = c
			f = *I(p.Add(a, v(u(b))+8))
			if f != 0 {
				b = f
				continue
			}
			break
			break
		}
		e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
		if e == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b
		}
		*I(p.Add(a, v(u(c))+52)) = d
		*I(p.Add(a, v(u(b))+8)) = e
	}
	*I(p.Add(a, v(u(l0))+16)) = 0
	h = *I(p.Add(a, v(u(l0))+4))
	Fn9058(m, h)
	a = m.M
	Fn9058(m, l0)
	a = m.M
	return
}
func Fn45728(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, j, k, l, d, e, n, o, q, f, g i
	_ = n
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	if b < 0 {
		goto c
	}
	c = b
d:
	if l1 == c {
		goto a
	}
	if u(l1) <= u(c) {
		goto e
	}
	j = Fn45731(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+12))
	d = *I(p.Add(a, v(u(l0))+4))
	if d < 0 {
		goto f
	}
	e = d
g:
	if l1 == e {
		goto a
	}
h:
	n = Fn45732(m, l0, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+12))
	f = *I(p.Add(a, v(u(l0))+4))
	if f < 0 {
		goto i
	}
	g = f
j:
	if l1 != g {
		goto h
	}
a:
	return
c:
	c = h
	goto d
e:
	if b < 0 {
		goto k
	}
	*I(p.Add(a, v(u(l0))+4)) = l1
	return
b:
	return
f:
	e = l
	goto g
i:
	g = q
	goto j
k:
	*I(p.Add(a, v(u(l0))+12)) = l1
	goto a
}
func Fn45730(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, j, k, l, d, e, n, o, q, f, g i
	_ = n
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	if b < 0 {
		goto c
	}
	c = b
d:
	if l1 == c {
		goto a
	}
	if u(l1) <= u(c) {
		goto e
	}
	j = Fn45729(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+12))
	d = *I(p.Add(a, v(u(l0))+4))
	if d < 0 {
		goto f
	}
	e = d
g:
	if l1 == e {
		goto a
	}
h:
	n = Fn45755(m, l0, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+12))
	f = *I(p.Add(a, v(u(l0))+4))
	if f < 0 {
		goto i
	}
	g = f
j:
	if l1 != g {
		goto h
	}
a:
	return
c:
	c = h
	goto d
e:
	if b < 0 {
		goto k
	}
	*I(p.Add(a, v(u(l0))+4)) = l1
	return
b:
	return
f:
	e = l
	goto g
i:
	g = q
	goto j
k:
	*I(p.Add(a, v(u(l0))+12)) = l1
	goto a
}
func Fn45863(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, d, l, e, f, c, n, g, o, q i
	_ = h
	h = 0
	j = i(*B(p.Add(a, base.MemoryEA(m, 0, 14770632, 1))))
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17706340, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17709716, 4)))
	e = l + 4197
	if u(e) < u(d) {
		f = d
	} else {
		f = e
	}
	c = Fn43690(m, l0, j, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 860, 4))) = g
	*J(p.Add(a, v(u(c))+852)) = 0
	o = 1
	*B(p.Add(a, v(u(c))+296)) = b(o)
	*I(p.Add(a, v(u(c))+292)) = g
	*I(p.Add(a, v(u(c))+288)) = l1
	base.MemoryFill(m, c+304, i(0), i(545))
	q = i(*B(p.Add(a, k[34])))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 864, 1))) = b(q)
	return c
}
func Fn45953(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, c, k, e, l, n, o i
	var d j
	f = Fn45952(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if h != 0 {
		goto b
	}
	c = Fn9012(m, 96)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = e
	*I(p.Add(a, u(c))) = e
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = d
	*J(p.Add(a, v(u(c))+76)) = d
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17711092, 4)))
	*I(p.Add(a, v(u(c))+32)) = l
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18380688, 4)))
	*I(p.Add(a, v(u(c))+36)) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c+84)), 0, 1))) = b(e)
	Fn45949(m, l0+104, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	return f
a:
	return 0
}
func Fn45956(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, d, k, l, n, o, q, r, s i
	var t j
	_, _, _ = k, o, r
	e = m.G0
	b = e - 16
	m.G0 = b
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if c != 1 {
		goto b
	}
	f = Fn45955(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto b
	}
	h = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17818740, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	k = Fn9559(m, d+4, h)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 1
	Fn45951(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	r = Fn20357(m, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return c
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	o = Fn20357(m, b+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn46270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, k, e, l, n, b, o, q, r, f, s, t, g, w, x i
	var c, y, z, A, h, B, C, D, E i
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+-48)), 0, 4)))
	e = l0 + k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	b = m.T0[n].(func(*base.Module, i) i)(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if r < 0 {
		goto b
	}
	f = b
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-48)), 0, 4)))
	g = l1 + t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	c = m.T0[x].(func(*base.Module, i) i)(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if A < 0 {
		goto d
	}
	h = c
e:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 32, 4)))
	D = m.T0[C].(func(*base.Module, i, i, i) i)(m, d, f, h)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return i(u(D) >> 31)
	}
a:
	return 0
b:
	f = q
	goto c
d:
	h = z
	goto e
}
func Fn46291(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, k, e, l, n, b, o, q, r, f, s, t, g, w, x i
	var c, y, z, A, h, B, C, D, E i
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+-48)), 0, 4)))
	e = l0 + k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	b = m.T0[n].(func(*base.Module, i) i)(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if r < 0 {
		goto b
	}
	f = b
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-48)), 0, 4)))
	g = l1 + t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	c = m.T0[x].(func(*base.Module, i) i)(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if A < 0 {
		goto d
	}
	h = c
e:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 32, 4)))
	D = m.T0[C].(func(*base.Module, i, i, i) i)(m, d, f, h)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return i(u(D) >> 31)
	}
a:
	return 0
b:
	f = q
	goto c
d:
	h = z
	goto e
}
func Fn46332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q i
	var r j
	c = m.G0
	b = c - 16
	m.G0 = b
	Fn46421(m, b+4, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	g = m.T0[f].(func(*base.Module, i, i, i) i)(m, l0, l1, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < o {
		goto c
	}
	q = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, q)
	a = m.M
c:
	m.G0 = b + 16
	return g
a:
	return 0
b:
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < l {
		goto d
	}
	n = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, n)
	a = m.M
d:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn46345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q i
	var r j
	c = m.G0
	b = c - 16
	m.G0 = b
	Fn46417(m, b+4, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	g = m.T0[f].(func(*base.Module, i, i, i) i)(m, l0, l1, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < o {
		goto c
	}
	q = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, q)
	a = m.M
c:
	m.G0 = b + 16
	return g
a:
	return 0
b:
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < l {
		goto d
	}
	n = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, n)
	a = m.M
d:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn46350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q i
	var r j
	c = m.G0
	b = c - 16
	m.G0 = b
	Fn46423(m, b+4, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	g = m.T0[f].(func(*base.Module, i, i, i) i)(m, l0, l1, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < o {
		goto c
	}
	q = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, q)
	a = m.M
c:
	m.G0 = b + 16
	return g
a:
	return 0
b:
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < l {
		goto d
	}
	n = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, n)
	a = m.M
d:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn46351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q i
	var r j
	c = m.G0
	b = c - 16
	m.G0 = b
	Fn46424(m, b+4, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	g = m.T0[f].(func(*base.Module, i, i, i) i)(m, l0, l1, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < o {
		goto c
	}
	q = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, q)
	a = m.M
c:
	m.G0 = b + 16
	return g
a:
	return 0
b:
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < l {
		goto d
	}
	n = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, n)
	a = m.M
d:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn46384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q i
	var r j
	c = m.G0
	b = c - 16
	m.G0 = b
	Fn46416(m, b+4, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	g = m.T0[f].(func(*base.Module, i, i, i) i)(m, l0, l1, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < o {
		goto c
	}
	q = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, q)
	a = m.M
c:
	m.G0 = b + 16
	return g
a:
	return 0
b:
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < l {
		goto d
	}
	n = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, n)
	a = m.M
d:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn46553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, c, k, q, l, e, d, f, r, D, s, E, t, w, h, g i
	var x, F, G, j, H, y, K, L, N, n, o, O, z, A i
	C = m.G0
	c = C - 16
	m.G0 = c
	k = l1 + 4
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if q != 0 {
		goto c
	}
	h = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = h
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if x != 0 {
		z = x
		A = 0
		goto d
	}
	Fn46584(m, c, l1, l3, l4, l5)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	j = *I(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = G
	*I(p.Add(a, u(g))) = j
	H = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if y == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = y
f:
	K = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, K, j)
	a = m.M
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = L + 1
	N = *I(p.Add(a, u(c)))
	n = 0
	*I(p.Add(a, u(c))) = n
	o = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = n
	if o == n {
		goto g
	}
	O = i(*B(p.Add(a, v(u(c))+8)))
	if O != 1 {
		goto h
	}
	Fn46582(m, o+16)
	a = m.M
h:
	Fn9018(m, o, 40)
	a = m.M
g:
	z = N
	A = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(A)
	*I(p.Add(a, u(l0))) = z
	m.G0 = c + 16
	return
c:
	e = k
	f = q
	l = e
	d = f
b:
	r = d + 16
	D = Fn25398(m, l2, r)
	a = m.M
	if -1 < base.I32_extend8_s(D) {
		goto i
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if s != 0 {
		e = d
		f = s
		l = e
		d = f
		goto b
	}
	h = d
	g = d
	goto a
j:
	h = d
	g = t
	goto a
i:
	E = Fn25398(m, r, l2)
	a = m.M
	if -1 < base.I32_extend8_s(E) {
		h = d
		g = l
		goto a
	}
	t = d + 4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if w != 0 {
		e = t
		f = w
		l = e
		d = f
		goto b
	}
	goto j
e:
	return
}
func Fn46643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, c, l, q, n, e, d, f, r, D, s, E, t, w, h, g i
	var x, F, G, j, H, y, K, L, N, o, k, O, P, Q, z, A i
	C = m.G0
	c = C - 16
	m.G0 = c
	l = l1 + 4
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if q != 0 {
		goto d
	}
	h = l
	g = l
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = h
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if x != 0 {
		z = x
		A = 0
		goto e
	}
	Fn46646(m, c, l1, l3, l4, l5)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	j = *I(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = G
	*I(p.Add(a, u(g))) = j
	H = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if y == 0 {
		goto g
	}
	*I(p.Add(a, u(l1))) = y
g:
	K = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, K, j)
	a = m.M
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = L + 1
	N = *I(p.Add(a, u(c)))
	o = 0
	*I(p.Add(a, u(c))) = o
	k = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = o
	if k == o {
		goto h
	}
	O = i(*B(p.Add(a, v(u(c))+8)))
	if O != 1 {
		goto b
	}
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 27, 1))))
	if -1 < P {
		goto b
	}
	Q = *I(p.Add(a, v(u(k))+16))
	Fn9058(m, Q)
	a = m.M
b:
	Fn9018(m, k, 32)
	a = m.M
h:
	z = N
	A = 1
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(A)
	*I(p.Add(a, u(l0))) = z
	m.G0 = c + 16
	return
d:
	e = l
	f = q
	n = e
	d = f
c:
	r = d + 16
	D = Fn25398(m, l2, r)
	a = m.M
	if -1 < base.I32_extend8_s(D) {
		goto i
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if s != 0 {
		e = d
		f = s
		n = e
		d = f
		goto c
	}
	h = d
	g = d
	goto a
j:
	h = d
	g = t
	goto a
i:
	E = Fn25398(m, r, l2)
	a = m.M
	if -1 < base.I32_extend8_s(E) {
		h = d
		g = n
		goto a
	}
	t = d + 4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if w != 0 {
		e = t
		f = w
		n = e
		d = f
		goto c
	}
	goto j
f:
	return
}
func Fn46683(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, d, n, e, o, c, f, q, r, g, s, h i
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 100, 4)))
	d = m.T0[l].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = d + -1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto b
	}
	f = c
c:
	if u(e) < u(f) {
		g = c
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	Fn46684(m, l0, d, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	g = r
d:
	s = *I(p.Add(a, v(u(l0))+8))
	if g < 0 {
		goto e
	}
	h = l0 + 8
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(h+e<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
b:
	f = o
	goto c
e:
	h = s
	goto f
}
func Fn46684(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, j, k, l, d, e, n, o, q, f, g i
	_ = n
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	if b < 0 {
		goto c
	}
	c = b
d:
	if l1 == c {
		goto a
	}
	if u(l1) <= u(c) {
		goto e
	}
	j = Fn46709(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+12))
	d = *I(p.Add(a, v(u(l0))+4))
	if d < 0 {
		goto f
	}
	e = d
g:
	if l1 == e {
		goto a
	}
h:
	n = Fn46710(m, l0, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+12))
	f = *I(p.Add(a, v(u(l0))+4))
	if f < 0 {
		goto i
	}
	g = f
j:
	if l1 != g {
		goto h
	}
a:
	return
c:
	c = h
	goto d
e:
	if b < 0 {
		goto k
	}
	*I(p.Add(a, v(u(l0))+4)) = l1
	return
b:
	return
f:
	e = l
	goto g
i:
	g = q
	goto j
k:
	*I(p.Add(a, v(u(l0))+12)) = l1
	goto a
}
func Fn46685(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, d, n, e, o, c, f, q, r, g, s, h i
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 176, 4)))
	d = m.T0[l].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = d + -1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto b
	}
	f = c
c:
	if u(e) < u(f) {
		g = c
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	Fn46686(m, l0, d, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	g = r
d:
	s = *I(p.Add(a, v(u(l0))+8))
	if g < 0 {
		goto e
	}
	h = l0 + 8
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(h+e<<2)), 0, 4))) = l1
	m.G0 = b + 16
	return
a:
	return
b:
	f = o
	goto c
e:
	h = s
	goto f
}
func Fn46686(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, j, k, l, d, e, n, o, q, f, g i
	_ = n
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	if b < 0 {
		goto c
	}
	c = b
d:
	if l1 == c {
		goto a
	}
	if u(l1) <= u(c) {
		goto e
	}
	j = Fn46711(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+12))
	d = *I(p.Add(a, v(u(l0))+4))
	if d < 0 {
		goto f
	}
	e = d
g:
	if l1 == e {
		goto a
	}
h:
	n = Fn46712(m, l0, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+12))
	f = *I(p.Add(a, v(u(l0))+4))
	if f < 0 {
		goto i
	}
	g = f
j:
	if l1 != g {
		goto h
	}
a:
	return
c:
	c = h
	goto d
e:
	if b < 0 {
		goto k
	}
	*I(p.Add(a, v(u(l0))+4)) = l1
	return
b:
	return
f:
	e = l
	goto g
i:
	g = q
	goto j
k:
	*I(p.Add(a, v(u(l0))+12)) = l1
	goto a
}
func Fn46696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n, o i
	var q j
	d = m.G0
	c = d - 16
	m.G0 = c
	b = Fn11138(m, c+4, 420401)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn46697(m, l0, l1, b, l2, l3, l4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < n {
		goto c
	}
	o = *I(p.Add(a, u(b)))
	Fn9058(m, o)
	a = m.M
c:
	m.G0 = c + 16
	return f
b:
	h = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < k {
		goto d
	}
	l = *I(p.Add(a, u(b)))
	Fn9058(m, l)
	a = m.M
d:
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn46748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, k, l, e, n, o, q, c, r, d, s, f, t, g, w i
	var x, y i
	var z j
	_ = s
	h = m.G0
	b = h - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 2
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+-48)), 0, 4)))
	e = l2 + l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	z = m.T0[o].(func(*base.Module, i) j)(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = z
	c = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	s = base.B2i32(d < c)
	if d < c {
		goto b
	}
	f = l1
c:
	t = *I(p.Add(a, v(u(l1))+4))
	if d < c {
		goto d
	}
	g = d
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i, i, i, j) i)(m, l0, l2, c, b, f, base.I64_extend_i32_u(g))
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 16
		return x
	}
a:
	return 0
b:
	f = r
	goto c
d:
	g = t
	goto e
}
func Fn46842(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, h, j, k, d, g, q, c, l, n, o, r, s, b, t i
	var w, x i
	_ = q
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == e {
		b = e
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if h == 0 {
		b = e
		goto a
	}
	j = f + 4
	k = j
	d = h
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	q = base.B2i32(u(g) < u(l1))
	if u(g) < u(l1) {
		goto d
	}
	c = d
e:
	if u(g) < u(l1) {
		goto f
	}
	l = 0
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 4)))
	if n != 0 {
		k = c
		d = n
		goto c
	}
	o = 0
	if c == j {
		b = o
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(l1) < u(r) {
		b = o
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	b = s
a:
	Fn46849(m, l0+4, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	Fn46848(m, w+4, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	return
d:
	c = k
	goto e
f:
	l = 4
	goto g
b:
	return
}
func Fn47145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, c, l, q, n, e, d, f, r, D, s, E, t, w, h, g i
	var x, F, G, j, H, y, K, L, N, o, k, O, P, Q, z, A i
	C = m.G0
	c = C - 16
	m.G0 = c
	l = l1 + 4
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if q != 0 {
		goto d
	}
	h = l
	g = l
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = h
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if x != 0 {
		z = x
		A = 0
		goto e
	}
	Fn47152(m, c, l1, l3, l4, l5)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	j = *I(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = G
	*I(p.Add(a, u(g))) = j
	H = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if y == 0 {
		goto g
	}
	*I(p.Add(a, u(l1))) = y
g:
	K = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, K, j)
	a = m.M
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = L + 1
	N = *I(p.Add(a, u(c)))
	o = 0
	*I(p.Add(a, u(c))) = o
	k = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = o
	if k == o {
		goto h
	}
	O = i(*B(p.Add(a, v(u(c))+8)))
	if O != 1 {
		goto b
	}
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 27, 1))))
	if -1 < P {
		goto b
	}
	Q = *I(p.Add(a, v(u(k))+16))
	Fn9058(m, Q)
	a = m.M
b:
	Fn9018(m, k, 32)
	a = m.M
h:
	z = N
	A = 1
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(A)
	*I(p.Add(a, u(l0))) = z
	m.G0 = c + 16
	return
d:
	e = l
	f = q
	n = e
	d = f
c:
	r = d + 16
	D = Fn25398(m, l2, r)
	a = m.M
	if -1 < base.I32_extend8_s(D) {
		goto i
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if s != 0 {
		e = d
		f = s
		n = e
		d = f
		goto c
	}
	h = d
	g = d
	goto a
j:
	h = d
	g = t
	goto a
i:
	E = Fn25398(m, r, l2)
	a = m.M
	if -1 < base.I32_extend8_s(E) {
		h = d
		g = n
		goto a
	}
	t = d + 4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if w != 0 {
		e = t
		f = w
		n = e
		d = f
		goto c
	}
	goto j
f:
	return
}
func Fn48330(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, a, h, k, l, e i
	var d, f j
	g = m.G0
	a = Fn52206(m, 64, 16)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		m.ExcPending = 0
		m.G0 = g
		Fn8954(m)
		c = m.M
		k = m.ExcPending
		if k != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if a == 0 {
		} else {
			d = 0
			*J(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 8))) = d
			f = -1
			*J(p.Add(c, v(u(a))+8)) = f
			l = 1
			*B(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 1))) = b(l)
			*J(p.Add(c, base.MemoryEA(m, v(u(a)), 36, 8))) = d
			*I(p.Add(c, v(u(a))+32)) = 11060948
			*I(p.Add(c, u(a))) = 11060784
			*J(p.Add(c, base.MemoryEA(m, v(u(a)), 56, 8))) = f
			*I(p.Add(c, base.MemoryEA(m, v(u(a+24)), 0, 4))) = 0
			*J(p.Add(c, base.MemoryEA(m, v(u(a+44)), 0, 8))) = d
		}
		if a != 0 {
			e = a + 32
		} else {
			e = 0
		}
		return e
	}
}
func Fn48416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q i
	var r j
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	m.T0[e].(func(*base.Module, i, i))(m, b+4, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn48411(m, l0, l1, l2, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < o {
		goto c
	}
	q = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, q)
	a = m.M
c:
	m.G0 = b + 16
	return g
a:
	return 0
b:
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < l {
		goto d
	}
	n = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, n)
	a = m.M
d:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn48716(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11060012
	b = l0 + -32
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11059776
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 27, 1))))
	if -1 < c {
	} else {
		d = *I(p.Add(a, v(u(l0))+16))
		Fn9058(m, d)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(l0))+15)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(l0))+4))
		Fn9058(m, f)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 11059660
	*I(p.Add(a, u(b))) = 11059532
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0+-5)), 0, 1))))
	if -1 < g {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-16)), 0, 4)))
		Fn9058(m, h)
		a = m.M
	}
	return b
}
func Fn48905(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, d, e, j, k, l, f, n, o, c, q, r, s, g, t i
	h = m.G0
	b = h - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if d != 0 {
		goto b
	}
	e = Fn48356(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+-60)), 0, 4)))
	f = e + l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	c = m.T0[o].(func(*base.Module, i) i)(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 1137587
	if s < 0 {
		goto c
	}
	g = c
d:
	*I(p.Add(a, u(b))) = g
	Fn52178(m, 3506, 0, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return base.B2i32(d == 0)
a:
	return 0
c:
	g = r
	goto d
}
func Fn49442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, d, e, l, n, o, f, q, r, c, s, t, g, w, x i
	var h, y, z, A, j, C, D, E, F i
	_ = E
	k = m.G0
	b = k - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	d = 34232
	e = 1
	l = Fn17637(m, l2, d)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	o = *I(p.Add(a, u(l2)))
	if l == n+o*48 {
		c = e
	} else {
		f = Fn25611(m, l2, d)
		a = m.M
		q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 22, 1))))
		if q&64 == 0 {
			c = e
		} else {
			r = *I(p.Add(a, u(f)))
			*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = r
			c = 0
		}
	}
	if c != 0 {
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
		t = *I(p.Add(a, v(u(l1))+44))
		if t < 0 {
			g = s
		} else {
			g = l1 + 48
		}
		w = *I(p.Add(a, v(u(b))+12))
		x = *I(p.Add(a, base.MemoryEA(m, v(u(g+w<<2)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = x
	}
	h = 265285
	y = Fn17637(m, l2, h)
	a = m.M
	z = *I(p.Add(a, v(u(l2))+16))
	A = *I(p.Add(a, u(l2)))
	if y == z+A*48 {
	} else {
		j = Fn25611(m, l2, h)
		a = m.M
		C = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 22, 1))))
		if C&64 == 0 {
		} else {
			D = *I(p.Add(a, u(j)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = D
		}
	}
	E = Fn48773(m, l0+20, l2, 403907)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		return 0
	}
	m.G0 = b + 16
	return 0
}
func Fn50817(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f i
	var d j
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(e)
	d = 9221120237041090560
	*J(p.Add(a, v(u(l0))+88)) = d
	*J(p.Add(a, v(u(l0))+80)) = d
	*J(p.Add(a, v(u(l0))+16)) = d
	*J(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, u(l0))) = 11084088
	c = 24
	for {
		if c == 80 {
			break
		}
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = 9221120237041090560
		c = c + 8
		continue
		break
	}
	f = 0
	*H(p.Add(a, v(u(l0))+96)) = h(f)
	return l0
}
func Fn51297(m *base.Module, l0 int32) int32 {
	c := m.M
	var e, a, b, f, g, h, k, l, n, d i
	var o j
	_ = h
	e = m.G0
	a = e - 16
	m.G0 = a
	b = Fn52206(m, 256, 16)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	h = Fn50112(m, b, l0)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
c:
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4))) = b
	Fn46090(m, l0+352, a+12)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.G0 = a + 16
	if b != 0 {
		goto e
	}
	d = 0
f:
	return d
b:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	l = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn9058(m, b)
	c = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
e:
	d = b + 32
	goto f
}
func Fn51631(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, d, e, j, k, l, f, n, o, c, q, r, s, g, t i
	h = m.G0
	b = h - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	if d != 0 {
		goto b
	}
	e = Fn46598(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+-60)), 0, 4)))
	f = e + l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	c = m.T0[o].(func(*base.Module, i) i)(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 91389
	if s < 0 {
		goto c
	}
	g = c
d:
	*I(p.Add(a, u(b))) = g
	Fn52178(m, 3506, 0, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return base.B2i32(d == 0)
a:
	return 0
c:
	g = r
	goto d
}
func Fn51820(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, d, e, j, k, l, f, n, o, c, q, r, s, g, t i
	h = m.G0
	b = h - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if d != 0 {
		goto b
	}
	e = Fn48580(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+-60)), 0, 4)))
	f = e + l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	c = m.T0[o].(func(*base.Module, i) i)(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 1137824
	if s < 0 {
		goto c
	}
	g = c
d:
	*I(p.Add(a, u(b))) = g
	Fn52178(m, 3506, 0, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return base.B2i32(d == 0)
a:
	return 0
c:
	g = r
	goto d
}
func Fn51899(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var aL, s, aM, Y, aN, aO, l, aP, c, t, Z, aa, ab, ac, ad, aQ i
	var D, aR, E, aS, F, aT, ae, af, ag, G, J, ah, y, aU, ai, aV i
	var aj, aW, K, aX, L, aY, w, aZ, a0, a1, N, z, ak, al, n, o i
	var am, f, an, O, ao, ap, aq, ar, as, a2, at, a3, a4, au, a5, a6 i
	var P, a7, Q, a8, R, a9, S, ba, T, bb, U, bc, k, bd, be, bf i
	var bg, bh, x, bi, bj, V, bk, bl, bm, av, bn, bo, e, W, aw, bp i
	var g, bq, X, br, bs, A, ax, q, r, bt, bu, ay, bv, bw, az, aA i
	var bx, aB, aC, by, bz, bA, C, aD, bB i
	var d, aE, aF, aG, aH, aI, aJ, aK j
	Fn51894(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	Y = *I(p.Add(a, v(u(s))+12))
	if 20 < aM-Y {
		l = Y
		goto d
	}
	Fn17613(m, s, 21)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	aO = *I(p.Add(a, v(u(s))+12))
	l = aO
d:
	*I(p.Add(a, v(u(s))+12)) = l + 21
	if l1 <= -1 {
		goto e
	}
	d = l1
	c = l
f:
	if 99999999 < v(d) {
		goto g
	}
	t = base.I32_wrap_i64(d)
	if 9999 < v(d) {
		goto h
	}
	Z = 100
	aa = base.I32_div_u_s(t, Z)
	ab = 1
	ac = aa << (uint(ab) % 32)
	ad = (t - aa*Z) << (uint(ab) % 32)
	if v(d) < 1000 {
		goto i
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(aQ)
	D = c + 1
j:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(aR)
	E = D + 1
k:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(aS)
	F = E + 1
l:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(aT)
	C = F + 1
a:
	aD = *I(p.Add(a, u(l0)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	*I(p.Add(a, v(u(aD))+12)) = bB + (C - l) + -21
	return
c:
	return
e:
	aP = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(aP)
	d = 0 - l1
	c = l + 1
	goto f
g:
	if 9999999999999999 < v(d) {
		goto m
	}
	aE = 100000000
	aF = base.I64_div_u_s(d, aE)
	N = base.I32_wrap_i64(aF)
	z = 10000
	ak = base.I32_div_u_s(N, z)
	al = N - ak*z
	n = 65535
	o = 100
	am = base.I32_div_u_s(al&n, o)
	f = 1
	an = (al - am*o) & n << (uint(f) % 32)
	O = base.I32_wrap_i64(d - aF*aE)
	ao = base.I32_div_u_s(O, z)
	ap = O - ao*z
	aq = base.I32_div_u_s(ap&n, o)
	ar = am << (uint(f) % 32)
	as = 1000000
	a2 = base.I32_div_u_s(N, as)
	at = a2 << (uint(f) % 32)
	a3 = base.I32_div_u_s(O, as)
	a4 = base.I32_rem_u_s(ak&n, o)
	au = a4 << (uint(f) % 32)
	a5 = base.I32_rem_u_s(ao&n, o)
	if v(d) < 1000000000000000 {
		goto n
	}
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(a6)
	P = c + 1
o:
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))) = b(a7)
	Q = P + 1
p:
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(a8)
	R = Q + 1
q:
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(a9)
	S = R + 1
r:
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))) = b(ba)
	T = S + 1
s:
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(bb)
	U = T + 1
t:
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))) = b(bc)
	k = U + 1
u:
	bd = i(*H(p.Add(a, base.MemoryEA(m, v(u((ap-aq*o)&n<<(uint(f)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 7, 2))) = h(bd)
	be = i(*H(p.Add(a, base.MemoryEA(m, v(u(aq<<(uint(f)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(k))+5)) = h(be)
	bf = i(*H(p.Add(a, base.MemoryEA(m, v(u(a5<<(uint(f)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(k))+3)) = h(bf)
	bg = i(*H(p.Add(a, base.MemoryEA(m, v(u(a3<<(uint(f)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(k))+1)) = h(bg)
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 10039569, 1))))
	*B(p.Add(a, u(k))) = b(bh)
	C = k + 9
	goto a
h:
	ae = 10000
	af = base.I32_div_u_s(t, ae)
	ag = t - af*ae
	G = 65535
	J = 100
	ah = base.I32_div_u_s(ag&G, J)
	y = 1
	aU = base.I32_div_u_s(t, i(1000000))
	ai = aU << (uint(y) % 32)
	aV = base.I32_rem_u_s(af&G, J)
	aj = aV << (uint(y) % 32)
	if v(d) < 10000000 {
		goto v
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(aW)
	K = c + 1
w:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(aX)
	L = K + 1
x:
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(aY)
	w = L + 1
y:
	aZ = i(*H(p.Add(a, base.MemoryEA(m, v(u((ag-ah*J)&G<<(uint(y)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(w)), 3, 2))) = h(aZ)
	a0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ah<<(uint(y)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(w))+1)) = h(a0)
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 10039569, 1))))
	*B(p.Add(a, u(w))) = b(a1)
	C = w + 5
	goto a
z:
	if v(d) < 10 {
		F = c
		goto l
	}
	E = c
	goto k
i:
	if v(d) < 100 {
		goto z
	}
	D = c
	goto j
A:
	if v(d) < 100000 {
		w = c
		goto y
	}
	L = c
	goto x
v:
	if v(d) < 1000000 {
		goto A
	}
	K = c
	goto w
m:
	aG = 10000000000000000
	aH = base.I64_div_u_s(d, aG)
	aI = d - aH*aG
	x = base.I32_wrap_i64(aH)
	if 99999999999999999 < v(d) {
		goto B
	}
	bi = x | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(bi)
	e = c + 1
b:
	aJ = 100000000
	aK = base.I64_div_u_s(aI, aJ)
	W = base.I32_wrap_i64(aK)
	aw = 1000000
	bp = base.I32_div_u_s(W, aw)
	g = 1
	bq = i(*H(p.Add(a, base.MemoryEA(m, v(u(bp<<(uint(g)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))) = h(bq)
	X = base.I32_wrap_i64(aI - aK*aJ)
	br = base.I32_div_u_s(X, aw)
	bs = i(*H(p.Add(a, base.MemoryEA(m, v(u(br<<(uint(g)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 2))) = h(bs)
	A = 10000
	ax = base.I32_div_u_s(W, A)
	q = 65535
	r = 100
	bt = base.I32_rem_u_s(ax&q, r)
	bu = i(*H(p.Add(a, base.MemoryEA(m, v(u(bt<<(uint(g)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(e))+2)) = h(bu)
	ay = base.I32_div_u_s(X, A)
	bv = base.I32_rem_u_s(ay&q, r)
	bw = i(*H(p.Add(a, base.MemoryEA(m, v(u(bv<<(uint(g)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 2))) = h(bw)
	az = W - ax*A
	aA = base.I32_div_u_s(az&q, r)
	bx = i(*H(p.Add(a, base.MemoryEA(m, v(u(aA<<(uint(g)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(e))+4)) = h(bx)
	aB = X - ay*A
	aC = base.I32_div_u_s(aB&q, r)
	by = i(*H(p.Add(a, base.MemoryEA(m, v(u(aC<<(uint(g)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 2))) = h(by)
	bz = i(*H(p.Add(a, base.MemoryEA(m, v(u((az-aA*r)&q<<(uint(g)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(e))+6)) = h(bz)
	bA = i(*H(p.Add(a, base.MemoryEA(m, v(u((aB-aC*r)&q<<(uint(g)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 14, 2))) = h(bA)
	C = e + 16
	goto a
C:
	if v(d) < 1000000000 {
		k = c
		goto u
	}
	U = c
	goto t
D:
	if v(d) < 10000000000 {
		goto C
	}
	T = c
	goto s
E:
	if v(d) < 100000000000 {
		goto D
	}
	S = c
	goto r
F:
	if v(d) < 1000000000000 {
		goto E
	}
	R = c
	goto q
G:
	if v(d) < 10000000000000 {
		goto F
	}
	Q = c
	goto p
n:
	if v(d) < 100000000000000 {
		goto G
	}
	P = c
	goto o
B:
	if !(999999999999999999 < v(d)) {
		bj = i(*H(p.Add(a, base.MemoryEA(m, v(u(x<<1)), 10039568, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(bj)
		e = c + 2
		goto b
	}
	V = base.I32_div_u_s(x, i(100))
	if !(9999999999999999999 < v(d)) {
		bk = V + 48
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(bk)
		bl = base.I32_rem_u_s(x, i(100))
		bm = i(*H(p.Add(a, base.MemoryEA(m, v(u(bl<<1)), 10039568, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))) = h(bm)
		e = c + 3
		goto b
	}
	av = 1
	bn = i(*H(p.Add(a, base.MemoryEA(m, v(u(V<<(uint(av)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(bn)
	bo = i(*H(p.Add(a, base.MemoryEA(m, v(u((x-V*100)&65535<<(uint(av)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))) = h(bo)
	e = c + 4
	goto b
}
func Fn52050(m *base.Module, l0 int32) int32 {
	var g u
	a := m.M
	var h, c, j, b, k, l, d, n, f, o, q, r, s, e, t i
	_ = j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
b:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	j = 40
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(40), 4)))))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(b))
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(40), 4)))))
	if b != k {
		goto b
	}
	if b != 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	d = Fn52206(m, l, 16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if d != 0 {
		goto e
	}
	e = 0
a:
	t = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(t))
	return e
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b+q, i(0), 4)))))
	s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(40), 4))), base.Ui32(b), base.Ui32(r)))
	if s != b {
		goto b
	}
	e = b
	goto a
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if f == 0 {
		e = d
		goto a
	}
	m.T0[f].(func(*base.Module, i))(m, d)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		e = d
		goto a
	}
d:
	return 0
}
func Fn52249(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c i
	var d, e, f, g, h j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if 250 < u(c) {
		switch c + -251 {
		case 0:
			*I(p.Add(a, u(l0))) = b + 1
			return 4294967295
		case 1:
			*I(p.Add(a, u(l0))) = b + 3
			e = j(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 2))))
			return e
		case 2:
			*I(p.Add(a, u(l0))) = b + 4
			f = j(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 2))))
			g = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
			return f | g<<16
		default:
			*I(p.Add(a, u(l0))) = b + 9
			h = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 8)))
			return h
		}
	} else {
		*I(p.Add(a, u(l0))) = b + 1
		d = j(*B(p.Add(a, u(b))))
		return d
	}
}
func Fn52303(m *base.Module, l0 int32) {
	var j u
	a := m.M
	var g, d, k, b, c, l, n, o, q, r, e, f, s, t, h, w i
	var x i
	_, _ = q, t
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	d = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = g
	k = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, v(u(l0))+44)) = l0 + 40
	*I(p.Add(a, v(u(l0))+52)) = k
	b = d
	for {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
		if l != 5 {
		} else {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
			*I(p.Add(a, v(u(l0))+76)) = n + 1
		}
		*I(p.Add(a, v(u(b))+16)) = 0
		o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		if o != 0 {
			r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
			if r == 0 {
			} else {
				e = c + 8
				for {
					j++
					if j&16383 == 0 {
						base.SpinRelax()
					}
					f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
					s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(f), base.Ui32(f+1)))
					if f != s {
						continue
					}
					break
					break
				}
				t = Fn9368(m, e, 1)
				a = m.M
			}
		} else {
			q = Fn9521(m, c, 1)
			a = m.M
		}
		h = *I(p.Add(a, v(u(b))+4))
		if h != 0 {
			b = h
			continue
		}
		break
		break
	}
	w = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 0
	x = *I(p.Add(a, v(u(l0))+40))
	if x != 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = 0
	}
	return
}
func Fn52314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, k, f, l, g, n, h, o, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = l0 + 4
	if c == d {
		goto a
	}
	b = c
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4)))
	if e == 0 {
		goto c
	}
	f = b + e
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	g = m.T0[l].(func(*base.Module, i, i, i) i)(m, l2, f, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	if g != 0 {
		goto f
	}
	h = *I(p.Add(a, v(u(l0))+272))
	if h == 0 {
		goto g
	}
	return b + h
a:
	return 0
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	f = k
	goto d
f:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(u(g)>>29)&4)), 0, 4)))
	if j != d {
		b = j
		goto b
	}
	goto a
e:
	return 0
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	return o
}
func Fn52571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, k, b, d, e i
	var c, f, g j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 255
	if l2 != 15 {
		goto b
	}
	h = Fn52572(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	*I(p.Add(a, u(l0))) = h
	return l0
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 88, 4)))
	*I(p.Add(a, u(l0))) = b
	if b == 0 {
		goto a
	}
	if b == 255 {
		goto a
	}
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	if v(c) < 4 {
		goto d
	}
	d = *I(p.Add(a, v(u(l1))+4))
	e = *I(p.Add(a, u(l1)))
	if u(d) < u(e) {
		goto e
	}
	f = base.I64_extend_i32_s(d - e)
f:
	g = c + -4
	if v(f) <= v(g) {
		goto g
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 86983
	return l0
c:
	return 0
a:
	return l0
g:
	*J(p.Add(a, v(u(l1))+16)) = g
	goto a
e:
	f = c
	goto f
}
func Fn52576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, Z, w, F, d, c, k, e, x, l, aa, y, n, z, ab, A i
	var o, G, K, f, C, s, L, N, ac, t, ad, ae, af, ag i
	var O, P, Q, q, ah, R, D, S, T, V, ai, g, aj, E, W, ak j
	var X, Y j
	r = 0
	Z = m.G0
	w = Z - 16
	m.G0 = w
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10999128
	O = 19
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = O
	*J(p.Add(a, v(u(l0))+16)) = O
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(l0))+8)) = F
	*I(p.Add(a, v(u(l0))+12)) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = r
	d = l0 + 40
	c = l0 + 8
	P = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = r
	*B(p.Add(a, v(u(d))+42)) = b(r)
	*J(p.Add(a, v(u(d))+32)) = P
	*I(p.Add(a, v(u(d))+24)) = r
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	e = *I(p.Add(a, u(c)))
	Q = base.I64_extend_i32_s(k - e)
	q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if u(k) < u(e) {
		goto b
	}
	if 3 < v(q-Q) {
		goto c
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 163899
	R = P
	l = k
	D = Q
d:
	*J(p.Add(a, v(u(d))+8)) = 0
	*J(p.Add(a, u(d))) = R
	if u(l) < u(e) {
		goto e
	}
	if q != D {
		goto f
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 163899
	n = l
	S = D
	z = 0
g:
	*I(p.Add(a, v(u(d))+16)) = z
	T = q - S
	if u(n) < u(e) {
		goto h
	}
	if 3 < v(T) {
		goto i
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 163899
	o = n
	V = T
	G = 0
j:
	*I(p.Add(a, v(u(d))+20)) = G
	if u(o) < u(e) {
		goto k
	}
	if 3 < v(V) {
		goto l
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 163899
	f = o
	g = 0
m:
	*U(p.Add(a, v(u(d))+24)) = u(g)
	aj = *J(p.Add(a, v(u(c))+8))
	if v(aj) <= v(g) {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 316485
	E = q
o:
	W = E - base.I64_extend_i32_s(f-e)
	if u(f) < u(e) {
		goto p
	}
	if 3 < v(W) {
		goto q
	}
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 163899
	X = 0
	s = f
	Y = W
r:
	*J(p.Add(a, v(u(d))+32)) = X
	if u(s) < u(e) {
		goto s
	}
	if 1 < v(Y) {
		goto t
	}
s:
	L = 0
	*H(p.Add(a, v(u(d))+40)) = h(L)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 163899
	t = L
a:
	*B(p.Add(a, v(u(d))+42)) = b(t)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = 255
	ad = *I(p.Add(a, v(u(l0))+56))
	ae = Fn52571(m, w+12, c, ad, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto u
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	*I(p.Add(a, v(u(l0))+88)) = ag
	m.G0 = w + 16
	return l0
c:
	ah = j(*U(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))))
	x = k + 4
	*I(p.Add(a, v(u(c))+4)) = x
	R = ah
	l = x
	D = base.I64_extend_i32_s(x - e)
	goto d
f:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	y = l + 1
	*I(p.Add(a, v(u(c))+4)) = y
	n = y
	S = base.I64_extend_i32_s(y - e)
	z = aa
	goto g
i:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	A = n + 4
	*I(p.Add(a, v(u(c))+4)) = A
	o = A
	V = q - base.I64_extend_i32_s(A-e)
	G = ab
	goto j
l:
	ai = j(*U(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))))
	K = o + 4
	*I(p.Add(a, v(u(c))+4)) = K
	f = K
	g = ai
	goto m
n:
	*J(p.Add(a, v(u(c))+16)) = g
	*J(p.Add(a, v(u(c))+8)) = g
	E = g
	goto o
q:
	ak = j(*U(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))))
	C = f + 4
	*I(p.Add(a, v(u(c))+4)) = C
	X = ak
	s = C
	Y = E - base.I64_extend_i32_s(C-e)
	goto r
t:
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))))
	*I(p.Add(a, v(u(c))+4)) = s + 2
	*H(p.Add(a, v(u(d))+40)) = h(N)
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if ac != 0 {
		t = 0
		goto a
	}
	if !(43 <= u(z)) {
		t = 1
		goto a
	}
	t = i(u(N&128) >> 7)
	goto a
u:
	return 0
}
func Fn52657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, k, d, f, a, g, e i
	var h, l j
	c = 0
	k = m.G0
	d = k - 16
	if l1 == c {
		e = c
		goto a
	}
	f = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 1))))
	a = base.I32_ctz(f ^ -1)
	if u(l1) <= u(a) {
		e = c
		goto a
	}
	g = a + 1
	h = base.I64_extend_i32_u(i(u(f) >> (uint(g) % 32)))
	if a != 0 {
		goto b
	}
	*J(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8))) = h
	return 1
a:
	return e
b:
	*J(p.Add(b, base.MemoryEA(m, v(u(d)), 8, 8))) = 0
	if a == 0 {
		goto c
	}
	base.MemoryCopy(m, d+8, l0+1, a)
c:
	l = *J(p.Add(b, v(u(d))+8))
	*J(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8))) = l<<(uint(base.I64_extend_i32_u(i(u(a+8)>>4)-a+7))%64) | h
	e = g
	goto a
}
func Fn52811(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, l, c, n, o, q i
	var d, r, e, f j
	g = 0
	h = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427040, 1))))
	if h&8 == g {
	} else {
		l = 0
		d = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, l, i(18442744), 8))), base.Ui64(j(1))))
		r = *J(p.Add(a, base.MemoryEA(m, 0, 18442752, 8)))
		if d < r {
		} else {
			*J(p.Add(a, k[35])) = d + 1
		}
	}
	c = Fn58872(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 4))) = l0
	o = m.G1
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+505)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 491, 1))) = b(q)
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1440, 8)))
	f = 0
	*B(p.Add(a, v(u(c))+226)) = b(base.B2i32(e&134217728 == f))
	*B(p.Add(a, v(u(c))+224)) = b(base.B2i32(e&67108864 == f))
	return c
}
func Fn52928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, k, d, c, l, n, o, e, q, r, f, s, t, g i
	var w j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 6324, 1))))
	if k != 0 {
		g = 168
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+8))
	if d == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	if c == 0 {
		goto b
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 2104, 8)))
	*J(p.Add(a, v(u(c))+2104)) = w + 1
b:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 1))))
	if l != 1 {
		goto c
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 192, 4)))
	e = m.T0[o].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	r = 0
	*B(p.Add(a, v(u(l0))+536)) = b(r)
	if e == 120 {
		goto e
	}
	f = e
f:
	return f
a:
	return g
c:
	s = Fn52914(m, l0, l1, 1, 0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		g = s
		goto a
	}
d:
	return 0
e:
	f = 137
	goto f
}
func Fn52951(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ak, al, am, an, x, y, h, d, b, j, k, z, ao, A, C i
	var D, l, E, F, G, H, J, K, L, ap, N, O, aq, P, Q, R i
	var n, T, U, V, W, X, Y, ar, as, at, au, e, c, av, f, o i
	var g, Z, aa, aw, ab, ac, ad, ae, q, af, ag, ah, ai, ax, aj, r i
	var s, ay, t i
	w = 0
	ak = base.AtomicLoad32_8u(m, w, i(18404840))
	if ak&1 != 0 {
		goto d
	}
	al = Fn8947(m, 18404840)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	if al == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18404836, 4))) = 16
	Fn8949(m, 18404840)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
d:
	x = 1020164
	y = i(*S(p.Add(a, base.MemoryEA(m, 1020164, 0, 1))))
	h = y & 255
	if h != 0 {
		goto h
	}
	c = l1
a:
	if c == 0 {
		t = w
		goto e
	}
	av = *I(p.Add(a, base.MemoryEA(m, 0, 18404836, 4)))
	f = c + av
f:
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	g = f + 1
	Z = o & 255
	if Z == 32 {
		f = g
		goto f
	}
	if 4294967290 < u(o+-14) {
		f = g
		goto f
	}
	switch Z + -43 {
	case 0:
		aa = 1
		goto g
	default:
	case 2:
		goto i
	}
	ab = o
	ac = f + 0
	ad = 1
j:
	ae = ab + -48
	if 9 < u(ae) {
		r = 0
		goto k
	}
	q = ac + 1
	af = ae
	ag = 0
l:
	ah = 10
	ai = ag*ah - af
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	aj = ax + -48
	if u(aj) < u(ah) {
		q = q + 1
		af = aj
		ag = ai
		goto l
	}
	r = ai
k:
	if ad != 0 {
		goto m
	}
	s = r
n:
	if u(s+-1) < 50 {
		t = s
		goto e
	}
	Fn25222(m, l0, 1, 1478, 1322010, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	t = 0
e:
	return t
c:
	return 0
h:
	d = 0
	b = Fn9469(m, l1, y)
	a = m.M
	if b == d {
		e = d
		goto b
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, 1020164, 1, 1))))
	if j != 0 {
		goto o
	}
	c = b
	goto a
b:
	c = e
	goto a
o:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if k == 0 {
		e = d
		goto b
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, 1020164, 2, 1))))
	if z != 0 {
		goto p
	}
	ao = i(*B(p.Add(a, u(b))))
	A = 8
	C = ao<<(uint(A)%32) | k
	D = h<<(uint(A)%32) | j
	if C != D {
		goto q
	}
	c = b
	goto a
p:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	if L == 0 {
		e = d
		goto b
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, 1020164, 3, 1))))
	if ap != 0 {
		goto r
	}
	N = 8
	O = 16
	aq = i(*B(p.Add(a, u(b))))
	P = 24
	Q = L<<(uint(N)%32) | k<<(uint(O)%32) | aq<<(uint(P)%32)
	R = j<<(uint(O)%32) | h<<(uint(P)%32) | z<<(uint(N)%32)
	if Q != R {
		goto s
	}
	c = b
	goto a
q:
	l = b
	E = C
t:
	F = l + 1
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+2)), 0, 1))))
	H = G & 255
	if H == 0 {
		goto u
	}
	J = E<<8&65280 | H
	if J != D {
		l = F
		E = J
		goto t
	}
u:
	if G&255 != 0 {
		goto v
	}
	K = 0
w:
	c = K
	goto a
v:
	K = F
	goto w
r:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	if ar == 0 {
		e = d
		goto b
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, 1020164, 4, 1))))
	if as != 0 {
		goto x
	}
	at = Fn9490(m, b, x)
	a = m.M
	c = at
	goto a
s:
	n = b
	T = Q
y:
	U = n + 1
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+3)), 0, 1))))
	W = V & 255
	if W == 0 {
		goto z
	}
	X = (T | W) << 8
	if X != R {
		n = U
		T = X
		goto y
	}
z:
	if V&255 != 0 {
		goto A
	}
	Y = 0
B:
	c = Y
	goto a
A:
	Y = U
	goto B
x:
	au = Fn9491(m, b, x)
	a = m.M
	e = au
	goto b
g:
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	ab = aw
	ac = g
	ad = aa
	goto j
i:
	aa = 0
	goto g
m:
	s = 0 - r
	goto n
}
func Fn53085(m *base.Module) int32 {
	a := m.M
	var d, e, b, c, f, g, h, j, k, l i
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18403096, 4)))
	if c == d {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = m.T0[f].(func(*base.Module, i, i, i) i)(m, 39059, 22, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
		m.G0 = b + 16
		return base.B2i32(j != 1)
	}
	Fn58989(m, 84122, 518332, 4537)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 207055, 518332, 4535)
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
func Fn53088(m *base.Module) int32 {
	a := m.M
	var d, e, b, c, f, g, h, j, k, l i
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18403096, 4)))
	if c == d {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = m.T0[f].(func(*base.Module, i, i, i) i)(m, 443760, 19, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
		m.G0 = b + 16
		return base.B2i32(j != 1)
	}
	Fn58989(m, 84122, 518332, 4537)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 207055, 518332, 4535)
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
func Fn53094(m *base.Module) {
	a := m.M
	var e, f, b, c, g, h, j, l, d, n, o, q i
	_ = o
	e = 0
	f = m.G0
	b = f - 160
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18403096, 4)))
	if c == e {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = m.T0[g].(func(*base.Module, i, i, i) i)(m, 161918, 23, b+156)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	if l == 1 {
		goto a
	}
	d = Fn52838(m, b+4, 2, 13267)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150336
	o = Fn59015(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*I(p.Add(a, k[36])) = 2
a:
	m.G0 = b + 160
	return
b:
	return
}
func Fn53177(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, F, G, H, J, K, L, N, O, P, f, d, h, e i
	var Q, R, S, j, l, n, o, q, r, s, t, w, x, y, z, g i
	var T, A, U, V, W, c, C, X i
	D = m.G0
	b = D - 16
	m.G0 = b
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 1))))
	H = Fn52890(m, b+12, b+8, b+4, E, F, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	N = *I(p.Add(a, v(u(b))+4))
	O = Fn54297(m, K|L, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	f = *I(p.Add(a, u(l1)))
	d = *I(p.Add(a, v(u(l1))+4))
	h = *I(p.Add(a, v(u(l1))+12))
	e = *I(p.Add(a, v(u(l1))+16))
	Q = i(*B(p.Add(a, v(u(l1))+20)))
	switch f + -16 {
	case 0, 8, 9, 10, 11, 12, 13, 14:
		goto c
	case 1:
		goto d
	default:
	case 5:
		goto e
	case 6:
		goto f
	case 7:
		goto g
	}
	V = Fn16348(m, f)
	a = m.M
	W = Fn11093(m, V, d)
	a = m.M
	c = W
a:
	C = 0
	Fn59047(m, l0, 0, H, O, c, 1, -1, C, C)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		m.G0 = b + 16
		return
	}
b:
	return
e:
	q = 0
	r = d - base.B2i32(e != q) - base.B2i32(d != q)&(Q^1)
	s = 65
	if u(r) < u(s) {
		goto h
	}
	t = s
i:
	w = t - e
	x = 9
	y = base.I32_div_s(w, x)
	z = -9
	g = 2
	T = *I(p.Add(a, base.MemoryEA(m, v(u((y*z+w)<<(uint(g)%32)+i(k[37]))), 0, 4)))
	A = base.I32_div_s(e, x)
	U = *I(p.Add(a, base.MemoryEA(m, v(u((A*z+e)<<(uint(g)%32)+i(k[37]))), 0, 4)))
	c = T + (y+A)<<(uint(g)%32) + U
	goto a
d:
	c = i(u(d+7) >> 3)
	goto a
g:
	l = 8
	n = base.I32_div_s(h+7, l)
	if 4 < u(n) {
		goto j
	}
	o = n
k:
	c = o
	goto a
f:
	if h < 256 {
		goto l
	}
	j = 2
m:
	c = j
	goto a
c:
	R = Fn16348(m, f)
	a = m.M
	S = Fn11093(m, R, d)
	a = m.M
	c = S
	goto a
l:
	j = 1
	goto m
j:
	o = l
	goto k
h:
	t = r
	goto i
}
func Fn53190(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, e, x, n, d, o, y, q, c, r, h, f, s, z, j, t i
	var b, g, k, l, A i
	w = m.G0
	e = w - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l1
	Fn53125(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	o = e + 12
	y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = Fn9494(m, n, y, (d-n)>>2)
	a = m.M
	if q != 0 {
		goto d
	}
	c = d
e:
	if c == d {
		b = c
		goto a
	}
	r = c + 4
	if r == d {
		b = c
		goto a
	}
	h = r
	f = c
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	z = *I(p.Add(a, u(o)))
	if s == z {
		j = f
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = s
	j = f + 4
g:
	t = h + 4
	if t != d {
		h = t
		f = j
		goto f
	}
	b = j
a:
	g = *I(p.Add(a, v(u(l0))+28))
	if b == g {
		goto h
	}
	k = b + (g - b)
	l = g - k
	if g == k {
		goto b
	}
	if l == 0 {
		goto b
	}
	base.MemoryCopy(m, b, k, l)
b:
	*I(p.Add(a, v(u(l0))+28)) = b + l
h:
	Fn53127(m, l0)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = e + 16
		return
	}
c:
	return
d:
	c = q
	goto e
}
func Fn53193(m *base.Module, l0 int64) int64 {
	var l, n, d, c, g, a, b, h, o, e, f, i, k, q, r, s j
	if l0 == 1 {
		s = -1
		goto b
	}
	l = 1
	n = 0
	d = n
	c = 63
	g = l
	a = l
	b = n
c:
	h = l0 << (uint(c) % 64)
	o = 0
	if c == o {
		goto d
	}
	e = j(v(l0) >> (uint(g) % 64))
e:
	if v(e) < v(a) {
		goto f
	}
	if a != e {
		f = d
		i = a
		k = b
		goto a
	}
	if v(b) < v(h) {
		f = d
		i = a
		k = b
		goto a
	}
f:
	f = d + j(1)<<(uint(c)%64)
	i = a - e - base.I64_extend_i32_u(base.B2i32(v(b) < v(h)))
	k = b - h
a:
	q = -1
	r = c + q
	if r != q {
		d = f
		c = r
		g = g + 1
		a = i
		b = k
		goto c
	}
	s = f
b:
	return s
d:
	e = o
	goto e
}
func Fn53744(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, c, h, d, j, k, l, n i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if e != f {
		goto c
	}
	g = base.AtomicLoad32_8u(m, b, i(32))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	h = *I(p.Add(a, v(u(l0))+80))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(24), 4)))))
	j = base.B2i32(c != d)
	if c != d {
		goto d
	}
	if g != 0 {
		goto e
	}
d:
	return j
e:
	Fn58989(m, 467585, 340107, 1267)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 457346, 340107, 1260)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 206898, 340107, 1259)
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
func Fn53840(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e, f, g, h, l, n, o, q i
	var d, r j
	b = 0
	c = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(216), 4))), base.Ui32(b)))
	if c == b {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 352, 4)))
	f = 0
	g = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(i(1))))
	if g == f {
		goto d
	}
	h = 0
	l = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427052, 1))))
	if l&1 == h {
		goto a
	}
	n = 0
	d = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, n, i(18451672), 8))), base.Ui64(j(1))))
	r = *J(p.Add(a, base.MemoryEA(m, 0, 18451680, 8)))
	if d < r {
		goto a
	}
	*J(p.Add(a, k[38])) = d + 1
a:
	return
d:
	Fn58989(m, 1082587, 518928, 1272)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 205125, 518928, 1255)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn53996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, w, k, x, y, z, b, l, e, A, C, D, E, f, g, h i
	var n, o, q, r, s, j, t, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if d != w {
		c = 0
		goto a
	}
	k = 1
	if d == 0 {
		c = k
		goto a
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, v(u(l1))+4))
	z = *I(p.Add(a, v(u(l0))+4))
	b = 0
	l = d
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(z+b)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(y+b)), 0, 4)))
	if e != A {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(x+b)), 0, 4)))
	D = *I(p.Add(a, u(l1)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+b)), 0, 4)))
	f = 0
	if e == f {
		j = f
		goto c
	}
	g = C
	h = E
	n = e
e:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if o != q {
		goto f
	}
	r = 1
	s = n + -1
	if s != 0 {
		g = g + r
		h = h + r
		n = s
		goto e
	}
	j = f
c:
	if j != 0 {
		goto b
	}
	t = l + -1
	if t == 0 {
		c = k
		goto a
	}
	b = b + 4
	l = t
	goto d
a:
	return c
b:
	c = 0
	goto a
f:
	j = o - q
	goto c
}
func Fn54044(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var n, o, q, r, s, t i
	var b, d, e, f, g, h, k, l, c, w j
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 320, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(n+s*20)), 0, 4)))
	b = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	d = 56
	e = 65280
	f = 40
	g = 16711680
	h = 24
	k = 4278190080
	l = 8
	c = b<<(uint(d)%64) | b&e<<(uint(f)%64) | (b&g<<(uint(h)%64) | b&k<<(uint(l)%64)) | (j(v(b)>>(uint(l)%64))&k | j(v(b)>>(uint(h)%64))&g | (j(v(b)>>(uint(f)%64))&e | j(v(b)>>(uint(d)%64))))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if v(c) <= v(w) {
	} else {
		*J(p.Add(a, v(u(l0))+24)) = c
	}
	return c
}
func Fn54047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	c := m.M
	var d, g, a, e, h, k, l, n i
	var f j
	_ = l
	d = 0
	g = m.G0
	a = g - 48
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 44, 4))) = d
	*J(p.Add(c, v(u(a))+36)) = 0
	*I(p.Add(c, v(u(a))+20)) = d
	*B(p.Add(c, v(u(a))+16)) = b(d)
	*J(p.Add(c, v(u(a))+8)) = 2203318223360
	e = 0
	h = Fn57617(m, a+8, 1428915, l0, l1, l3, l2, e, e)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		m.ExcPending = 0
		m.G0 = a
		Fn8954(m)
		c = m.M
		n = m.ExcPending
		if n != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = base.I64_extend_i32_u(l2)
		if 0 <= f|l3 {
			l = Fn9116(m, l0, l3, f, 4)
			c = m.M
		} else {
		}
		m.G0 = a + 48
		return h
	}
}
func Fn54626(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, j, k, l, c, d, n i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == f {
	} else {
		b = f
		for {
			g = b + -20
			*I(p.Add(a, v(u(l0))+8)) = g
			h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b+-5)), 0, 1))))
			if -1 < h {
				c = g
			} else {
				j = *I(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 4)))
				k = *I(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 4)))
				Fn9018(m, j, k&2147483647)
				a = m.M
				l = *I(p.Add(a, v(u(l0))+8))
				c = l
			}
			if e != c {
				b = c
				continue
			}
			break
			break
		}
	}
	d = *I(p.Add(a, u(l0)))
	if d == 0 {
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, d, n-d)
		a = m.M
	}
	return l0
}
func Fn55122(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, g, h, k, l, n, o i
	var d j
	_ = g
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch f {
	case 0:
		goto a
	case 1:
		goto b
	default:
	}
c:
	k = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18408980, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn55123(m, l, n, k)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	d = 9223372036854775807
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = d
	*J(p.Add(a, v(u(l0))+8)) = d
	*J(p.Add(a, u(l0))) = 0
a:
	m.G0 = b + 16
	return
b:
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	g = Fn55117(m, l0, c, b+4, b+8)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto c
	}
d:
	return
}
func Fn55158(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, j, k, l, d, c, e, f i
	g = m.G0
	if l1 != 0 {
		goto b
	}
	Fn58989(m, 1082828, 503434, 202)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(b) < u(d) {
		goto e
	}
	c = b
f:
	e = 8192
	if u(e) < u(c) {
		goto g
	}
	f = e
h:
	return f
a:
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = Fn55159(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b&4095 == 0 {
		goto d
	}
	Fn58989(m, 1451157, 503434, 207)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
i:
	return 0
e:
	c = d
	goto f
g:
	f = c
	goto h
}
func Fn56534(m *base.Module, l0 int32) {
	a := m.M
	var k, b, l, n, c, f, o, d, e, q, r, s, g, h, t, w i
	var j, x i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if k == 0 {
		goto a
	}
	b = 0
b:
	l = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = l + n*b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if o == 0 {
		goto c
	}
	d = f
	e = 0
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q+r*e)), 16, 4)))
	Fn9058(m, s)
	a = m.M
	g = e + 1
	h = *I(p.Add(a, v(u(c))+12))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if u(g) < u(t) {
		d = h
		e = g
		goto d
	}
c:
	Fn54669(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	j = b + 1
	x = *I(p.Add(a, v(u(l0))+8))
	if u(j) < u(x) {
		b = j
		goto b
	}
a:
	*I(p.Add(a, v(u(l0))+8)) = 0
	return
e:
	return
}
func Fn56871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h, l i
	var n, o, q, r j
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	n = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))))
	o = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))))
	d = Fn56934(m, b+98376, n*1048577+o^1653893711)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = *I(p.Add(a, k[39]))
	q = j(*U(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))))
	r = j(*U(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))))
	f = Fn56934(m, c+98376, q*1048577+r^1653893711)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn56870(m, l0, b+d&511*96+72, c+f&511*96+72)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return h
	}
a:
	return 0
}
func Fn56935(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var c, o, e, q, r, f, g, d, h, k, s, l, n, t, w i
	c = Fn56934(m, l0, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = e
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	f = r + c<<2
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == e {
		*I(p.Add(a, u(f))) = l1
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		l = 9
		n = k + (s-k)>>(uint(l)%32)&67108856*(c&511) + i(u(c)>>12)
		t = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
		w = i(j(t) | j(i(1)<<(uint(i(u(c)>>(uint(l)%32))&7)%32)))
		*B(p.Add(a, u(n))) = b(w)
		return
	}
	d = g
	for {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
		if h != 0 {
			d = h
			continue
		}
		break
		break
	}
	*I(p.Add(a, v(u(d))+16)) = l1
	return
}
func Fn57048(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, j, k i
	_, _ = g, j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 4)))
	b = l0 + d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = 11176476
	*I(p.Add(a, u(b))) = 11176456
	*I(p.Add(a, v(u(b))+4)) = 11176664
	e = i(*S(p.Add(a, v(u(b))+47)))
	if -1 < e {
		goto a
	}
	f = *I(p.Add(a, v(u(b))+36))
	Fn9058(m, f)
	a = m.M
a:
	*I(p.Add(a, v(u(b))+4)) = 9686480
	g = Fn8423(m, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	j = Fn8075(m, b+56)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return b
	}
b:
	return 0
}
func Fn57253(m *base.Module) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = i(*B(p.Add(a, base.MemoryEA(m, 0, 18515084, 1))))
	if b != 0 {
		goto b
	}
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if c <= 7 {
		goto c
	}
b:
	d = i(*B(p.Add(a, k[40])))
	if d == 1 {
		goto d
	}
	e = i(*B(p.Add(a, k[41])))
	if e == 1 {
		goto e
	}
	Fn57321(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return
e:
	Fn58989(m, 1467548, 507661, 668)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 427958, 507661, 667)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 919143, 507661, 665)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn57262(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, y, c, d, z, e, A, l, f, C, n, D, o, g, h i
	var j, q, r, s, t, w, k, E, F, G, H i
	_, _, _ = y, A, G
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 27, 1))))
	y = base.B2i32(b < 0)
	if b < 0 {
		goto c
	}
	c = b
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 2616, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 2623, 1))))
	A = base.B2i32(e < 0)
	if e < 0 {
		goto e
	}
	l = e
f:
	if c != l {
		goto g
	}
	f = l2 + 16
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if b < 0 {
		goto h
	}
	n = f
i:
	D = *I(p.Add(a, v(u(d))+2612))
	if e < 0 {
		goto j
	}
	o = d + 2612
k:
	g = 0
	if c == g {
		k = g
		goto a
	}
	h = n
	j = o
	q = c
l:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if r != s {
		goto m
	}
	t = 1
	w = q + -1
	if w != 0 {
		h = h + t
		j = j + t
		q = w
		goto l
	}
	k = g
a:
	if k == 0 {
		goto n
	}
g:
	Fn58989(m, 403380, 507661, 1854)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	G = Fn9696(m, f, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	return
c:
	c = x
	goto d
e:
	l = z
	goto f
h:
	n = C
	goto i
j:
	o = D
	goto k
m:
	k = r - s
	goto a
b:
	return
}
func Fn58008(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, d, l, n, o, q, e, c, f, r, g, s i
	var t j
	_ = n
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	d = i(u(k)>>1) & 15
	if d != 0 {
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		*I(p.Add(a, u(l0))) = l&-131072 | i(512)<<(uint(d)%32)&130048
		n = 0
		o = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
		q = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
		e = (o | q<<16) & 131071
		if e != 0 {
			c = e | 131072
		} else {
			c = 147456
		}
		*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(c)
		f = l0 + 6
		r = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
		g = 16
		s = i(u(r<<(uint(g)%32)&16515072|c) >> (uint(g) % 32))
		*B(p.Add(a, u(f))) = b(s)
		return
	}
	t = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = t
	return
}
func Fn58009(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, d, h, c, e, j, f, k i
	g = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11194168
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	if b == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn59059(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	c = d
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn59057(m, b, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if e != 0 {
		c = e
		goto c
	}
a:
	*I(p.Add(a, u(l0))) = 11194200
	f = *I(p.Add(a, v(u(l0))+36))
	if f == 0 {
		goto d
	}
	Fn9058(m, f+-16)
	a = m.M
d:
	return l0
b:
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
}
func Fn58377(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, d, l, n, o, q, e, c, f, r, g, s i
	var t j
	_ = n
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	d = i(u(k)>>1) & 15
	if d != 0 {
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		*I(p.Add(a, u(l0))) = l&-131072 | i(512)<<(uint(d)%32)&130048
		n = 0
		o = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
		q = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
		e = (o | q<<16) & 131071
		if e != 0 {
			c = e | 131072
		} else {
			c = 147456
		}
		*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(c)
		f = l0 + 6
		r = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
		g = 16
		s = i(u(r<<(uint(g)%32)&16515072|c) >> (uint(g) % 32))
		*B(p.Add(a, u(f))) = b(s)
		return
	}
	t = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = t
	return
}
func Fn58448(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, o, e, c, b, q, r, l, f, n, g, h, s, j, k i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4)))
	if o == 0 {
		return 0
	}
	e = *I(p.Add(a, v(u(d))+188))
	c = d + 192
	if e == c {
		k = e
		goto a
	}
	b = e
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	if r == l0 {
		k = b
		goto a
	}
	l = *I(p.Add(a, v(u(b))+4))
	if l == 0 {
		goto c
	}
	f = l
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if n != 0 {
		f = n
		goto d
	}
	j = f
e:
	if j != c {
		b = j
		goto b
	}
	k = c
a:
	return base.B2i32(k != c)
c:
	g = b
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if g != s {
		g = h
		goto f
	}
	j = h
	goto e
}
func Fn58694(m *base.Module) {
	a := m.M
	var c, k, d, f, g, l, e, h, n, j i
	c = Fn9055(m, 1032)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 1016
	d = 20
	for {
		f = c + d
		g = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(g)
		*I(p.Add(a, base.MemoryEA(m, v(u(f+-4)), 0, 4))) = g
		if u(d+-20) < 1008 {
			d = d + 8
			continue
		}
		break
		break
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18516452, 4))) = c + 16
	e = l
	for {
		h = c + e
		n = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(h+20)), 0, 1))) = b(n)
		*I(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 4))) = -1
		j = e + 8
		if j != 1016 {
			e = j
			continue
		}
		break
		break
	}
	return
}
func Fn58695(m *base.Module) int32 {
	a := m.M
	var g, c, d, h, j, r, k, s, l, n, e, o, f, q i
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18516452, 4)))
	c = -1000
	d = -50799891
a:
	if c == 0 {
		q = -1
		goto b
	}
	h = d + -1
	j = c + 8
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+c+1020)), 0, 1))))
	if r != 0 {
		c = j
		d = h
		goto a
	}
	k = g + j
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k+1012)), 0, 1))) = b(s)
	l = k + 1008
	n = d + 50799872
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if e == h {
		goto c
	}
	o = e + -127
d:
	if e == -1 {
		goto e
	}
	f = o
f:
	*I(p.Add(a, u(l))) = f
	q = f
b:
	return q
c:
	o = n
	goto d
e:
	f = n
	goto f
}
func Fn58783(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, c, k i
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4)))))
	if u(b) < 2 {
		c = 10
		goto b
	}
	if b != 2 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4))) = 81866
	Fn58913(m, l0, 1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn58777(m, l0, l0+376)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 4)))
	if g == 0 {
		goto d
	}
	Fn54809(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
d:
	Fn58908(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+216)) = 9359917
	c = f
b:
	return c
c:
	Fn58989(m, 0, 512156, 334)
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
func Fn58811(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var f, b, c, g, d, h, k, l, n, o, q, r, s, t i
	var w, e j
	_, _, _, _ = h, l, q, s
	f = m.G0
	b = f - 160
	m.G0 = b
	c = Fn52838(m, b+8, 3, 11980)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11150376
	d = c + 4
	h = Fn9639(m, d, 1540284, 22)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = Fn8127(m, d, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	s = Fn59015(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l1 == 0 {
		goto c
	}
	e = l1
d:
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8))), v(e))
	m.G0 = b + 160
	return
a:
	return
b:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = Fn59015(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto a
c:
	e = -1
	goto d
}
func Fn59011(m *base.Module, l0 int32, l1 int32) {
	var g, a, h, j, b, e, d, c, k, l, n, o, f i
	g = m.G0
	a = g - 4096
	m.G0 = a
	h = Fn9401(m, l1)
	Fn9420(m, l1)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = h
b:
	e = 4096
	if b < e {
		goto c
	}
	d = e
d:
	c = Fn9393(m, a, 1, d, l1)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn9405(m, a, 1, c, l0)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == l {
		goto e
	}
	Fn9413(m, 373441)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
e:
	if u(c) < u(d) {
		goto f
	}
	f = b - c
	if 0 < f {
		b = f
		goto b
	}
f:
	m.G0 = a + 4096
	return
a:
	return
c:
	d = b
	goto d
}
func Fn59063(m *base.Module, l0 int32) {
	var e u
	a := m.M
	var b, f, g, h, c, j, d, k, l, n i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto b
	}
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if f != 1 {
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+4))
	h = 2
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(h))
d:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, v(u(l0))+4))
	if c == 0 {
		goto a
	}
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if j != 2 {
		goto e
	}
	goto d
a:
	Fn58989(m, 982172, 517466, 82)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 975451, 517466, 59)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = *I(p.Add(a, v(u(l0))+4))
	if d == 0 {
		goto a
	}
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if u(k+-5) <= 4294967293 {
		goto a
	}
	return
c:
	return
}
func Fn59406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, f, a, g, d, h, e, k i
	var l, n j
	c = 0
	f = m.G0
	a = f - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = l1
	if l1 == c {
		d = c
	} else {
		g = Fn9478(m, l1)
		b = m.M
		d = g
	}
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = d
	if l2 == 0 {
		e = c
	} else {
		h = Fn9478(m, l2)
		b = m.M
		e = h
	}
	*I(p.Add(b, v(u(a))+20)) = e
	l = *J(p.Add(b, v(u(a))+24))
	*J(p.Add(b, v(u(a))+8)) = l
	n = *J(p.Add(b, v(u(a))+16))
	*J(p.Add(b, u(a))) = n
	Fn59415(m, l0, a+8, a, l3)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	m.G0 = a + 32
	return
}
func Fn59462(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, j, H, k, s, t, w, x, l, e, f, c, g, J, y i
	var z, A, C, d, D, n, E, F, K, G, o, q, r i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
		return 0
	}
	h = i(u(l1)>>23)&256 + l1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if j < 0 {
		goto g
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if h != H {
		goto h
	}
	k = 1
	s = b + k
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+12)) = j + -1
	if j != 0 {
		r = k
		goto a
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if u(t) < 32 {
		r = k
		goto a
	}
	return t&1 ^ 3
a:
	return r
g:
	x = b + 1
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if u(l) < 16 {
		E = x
		F = l
		goto d
	}
	e = b
	f = x
	c = l
i:
	g = c & 255
	if 31 < u(g) {
		goto j
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if h != J {
		goto e
	}
	y = e + 2
	*I(p.Add(a, v(u(l0))+8)) = y
	*I(p.Add(a, v(u(l0))+12)) = c + -17
	z = 1
	if c&255 != 16 {
		o = z
		goto b
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if u(A) < 32 {
		o = z
		goto b
	}
	q = A&1 ^ 3
f:
	r = q
	goto a
h:
	w = 0
	*I(p.Add(a, v(u(l0))+8)) = w
	return w
b:
	q = o
	goto f
e:
	G = 0
	*I(p.Add(a, v(u(l0))+8)) = G
	o = G
	goto b
d:
	K = Fn59460(m, l0, E, F, h)
	a = m.M
	q = K
	goto f
k:
	E = D
	F = n
	goto d
j:
	if c&1 != 0 {
		goto e
	}
	if 162 <= u(g) {
		goto l
	}
	d = f
c:
	D = d + 1
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if 16 <= u(n) {
		e = d
		f = D
		c = n
		goto i
	}
	goto k
l:
	if !(215 < u(g)) {
		d = e + 2
		goto c
	}
	if !(251 < u(g)) {
		d = e + 3
		goto c
	}
	C = 1
	d = f + i(u(c)>>(uint(C)%32))&C + 3
	goto c
}
func Fn59642(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, h, b, j, d, l, n, o, q, r i
	_ = q
	e = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
		goto c
	}
	f = Fn60156(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn60393(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 11206224 {
		goto b
	}
	j = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if d == j {
		goto d
	}
	l = *I(p.Add(a, k[42]))
	m.T0[d].(func(*base.Module, i, i))(m, l, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
b:
	q = Fn60622(m, l0+8)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return l0
	}
a:
	return 0
d:
	Fn9058(m, b)
	a = m.M
	goto b
e:
	m.ExcPending = 0
	m.G0 = e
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
func Fn59786(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, A, l, n, C, b, c, D, d, o, E, q, F, r, s, e i
	var f, g, t, w, x, y, z, h, j i
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
	if k&1 != 0 {
		A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		return A & 1
	}
	l = 0
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 2))))
	if n&1 != 0 {
		j = l
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = base.I32_extend16_s(k)
	if b < 0 {
		goto c
	}
	c = b >> 5
d:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = base.I32_extend16_s(n)
	if d < 0 {
		goto e
	}
	o = d >> 5
f:
	if c != o {
		j = l
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if b&2 != 0 {
		goto g
	}
	q = E
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if d&2 != 0 {
		goto i
	}
	r = F
j:
	s = c << 1
	e = 0
	if s == e {
		h = e
		goto b
	}
	f = q
	g = r
	t = s
k:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if w != x {
		goto l
	}
	y = 1
	z = t + -1
	if z != 0 {
		f = f + y
		g = g + y
		t = z
		goto k
	}
	h = e
b:
	j = base.B2i32(h == 0)
a:
	return j
c:
	c = C
	goto d
e:
	o = D
	goto f
g:
	q = l1 + 6
	goto h
i:
	r = l0 + 10
	goto j
l:
	h = w - x
	goto b
}
func Fn59836(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e, f, g, k, l, n, o, q i
	var r j
	_, _ = g, n
	c = m.G0
	a = Fn59797(m, l0, l1)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 11295440
	e = Fn59366(m)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 288, 4))) = 0
	*I(p.Add(b, v(u(a))+124)) = a + 128
	*I(p.Add(b, v(u(a))+92)) = 11206688
	g = Fn59367(m, a+92, e)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	q = 2
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 300, 2))) = h(q)
	*I(p.Add(b, v(u(a))+296)) = 11515044
	return a
a:
	return 0
b:
	l = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = Fn59798(m, a)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn59912(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, t, b, w, e, f, g, h, j, x, l, c, n i
	var o i
	if 55295 < u(l0) {
		if 65535 < u(l0) {
			if 1114111 < u(l0) {
				b = 5364
			} else {
				s = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11407600, 2))))
				t = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+s<<1)), 11403440, 2))))
				b = t<<2 + l0&31
			}
		} else {
			if u(l0) < 56320 {
				d = 640
			} else {
				d = 0
			}
			r = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+i(u(l0)>>4)&268435454)), 11403440, 2))))
			b = r<<2 + l0&31
		}
	} else {
		q = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11403440, 2))))
		b = q<<2 + l0&31
	}
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(b<<1)), 11403440, 2))))
	e = *I(p.Add(a, base.MemoryEA(m, v(u((0+w)<<2+i(k[43]))), 0, 4)))
	f = 1023
	g = e & f
	h = e & 4095
	if u(f) < u(h) {
		j = g << 1
		if u(h) < 3072 {
			l = j + 11354736
		} else {
			x = i(*H(p.Add(a, base.MemoryEA(m, v(u(j+i(k[44]))), 2, 2))))
			l = x<<1 + 11354736
		}
		if 32767 < u(l1) {
			o = 0
		} else {
			c = l
			for {
				n = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
				if u(n) < u(l1) {
					c = c + 2
					continue
				}
				break
				break
			}
			o = base.B2i32(l1 == n&32767)
		}
		return o
	}
	return base.B2i32(l1 == g)
}
func Fn60008(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, e, h, c, j, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if f <= b {
		d = 65535
	} else {
		g = 1
		e = b + g
		*I(p.Add(a, v(u(l0))+8)) = e
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		c = i(*H(p.Add(a, base.MemoryEA(m, v(u(h+b<<(uint(g)%32))), 0, 2))))
		if c&64512 != 55296 {
			d = c
		} else {
			if e == f {
				d = c
			} else {
				j = i(*H(p.Add(a, base.MemoryEA(m, v(u(h+e<<1)), 0, 2))))
				if j&64512 != 56320 {
					d = c
				} else {
					*I(p.Add(a, v(u(l0))+8)) = b + 2
					d = c<<10 + j + -56613888
				}
			}
		}
	}
	return d
}
func Fn60047(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, h, k, f, l, n, o, q, r, c, s, g i
	var d j
	e = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e < h {
		g = e
		goto a
	}
	k = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if f == k {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	n = m.T0[f].(func(*base.Module, i, i) i)(m, l, 28)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	c = n
d:
	if c != 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = 7
	return 0
a:
	return g
b:
	q = Fn9055(m, 28)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto d
	}
c:
	return 0
e:
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = d
	s = 1
	*B(p.Add(a, v(u(c))+12)) = b(s)
	g = c
	goto a
}
func Fn60061(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, k, b, d, e, l, f, n, g, h i
	c = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if j < c {
		h = c
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(l0))+24)) = k + -1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, v(u(l0))+16))
	if d == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if e == 0 {
		goto a
	}
	m.T0[d].(func(*base.Module, i))(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	f = *I(p.Add(a, v(u(l0))+20))
	if f == 0 {
		g = b
		goto d
	}
	if b == 0 {
		goto e
	}
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
e:
	g = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 0
	*J(p.Add(a, u(l1))) = 2147483648
	h = g
c:
	return h
b:
	return 0
}
func Fn60125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	h := m.M
	var j, a, b, c, d, e, f, g i
	if -1 < l1 {
		a = l1
		goto b
	}
	j = Fn9478(m, l0)
	h = m.M
	a = j
b:
	if a < l2 {
		goto a
	}
	if 8 < a {
		goto a
	}
	b = l0
	c = a + -1
c:
	d = i(*B(p.Add(h, base.MemoryEA(m, v(u(b)), 0, 1))))
	e = 255
	f = base.B2i32(u((d+-48)&e) < 10) | base.B2i32(u((d&223+-65)&e) < 26)
	if f != 1 {
		goto d
	}
	if c != 0 {
		b = b + 1
		c = c + -1
		goto c
	}
d:
	if f != 0 {
		g = 1
		goto e
	}
a:
	g = 0
e:
	return g
}
func Fn60135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, Q, R, o, q, S, r, T, b, e, f, s, t, w, x, U i
	var y, z, V, A, W, c, g, h, C, D, E, F, X, G, H, Y i
	var J, Z, d, j, k, K, L, N, O, l, P i
	n = 0
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch Q {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
		l = n
	}
a:
	return l
b:
	P = 1
	*I(p.Add(a, u(l0))) = P
	return P
c:
	return 1
l:
	if -1 < l2 {
		G = l2
		goto m
	}
	X = Fn9478(m, l1)
	a = m.M
	G = X
m:
	if G != 2 {
		goto d
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if u((H+-48)&255) < 10 {
		goto n
	}
	if 25 < u((H&-33+-65)&255) {
		goto d
	}
n:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if 229 < u((Y&223+-91)&255) {
		J = 1
		goto o
	}
d:
	J = 0
o:
	if J != 0 {
		goto b
	}
	if -1 < l2 {
		d = l2
		goto p
	}
	Z = Fn9478(m, l1)
	a = m.M
	d = Z
p:
	if d < 3 {
		goto e
	}
	if 8 < d {
		goto e
	}
	j = l1
	k = d + -1
q:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	L = 255
	N = base.B2i32(u((K+-48)&L) < 10) | base.B2i32(u((K&223+-65)&L) < 26)
	if N != 1 {
		goto r
	}
	if k != 0 {
		j = j + 1
		k = k + -1
		goto q
	}
r:
	if N != 0 {
		O = 1
		goto s
	}
e:
	O = 0
s:
	l = O
	goto a
k:
	if -1 < l2 {
		y = l2
		goto t
	}
	U = Fn9478(m, l1)
	a = m.M
	y = U
t:
	if y != 2 {
		goto f
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if u((z+-48)&255) < 10 {
		goto u
	}
	if 25 < u((z&-33+-65)&255) {
		goto f
	}
u:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if 229 < u((V&223+-91)&255) {
		A = 1
		goto v
	}
f:
	A = 0
v:
	if A != 0 {
		goto c
	}
	if -1 < l2 {
		c = l2
		goto w
	}
	W = Fn9478(m, l1)
	a = m.M
	c = W
w:
	if c < 3 {
		goto g
	}
	if 8 < c {
		goto g
	}
	g = l1
	h = c + -1
x:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	D = 255
	E = base.B2i32(u((C+-48)&D) < 10) | base.B2i32(u((C&223+-65)&D) < 26)
	if E != 1 {
		goto y
	}
	if h != 0 {
		g = g + 1
		h = h + -1
		goto x
	}
y:
	if E != 0 {
		F = 1
		goto z
	}
g:
	F = 0
z:
	if F == 0 {
		l = n
		goto a
	}
	*I(p.Add(a, u(l0))) = 2
	goto c
j:
	if -1 < l2 {
		o = l2
		goto A
	}
	R = Fn9478(m, l1)
	a = m.M
	o = R
A:
	if o != 2 {
		goto h
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if u((q+-48)&255) < 10 {
		goto B
	}
	if 25 < u((q&-33+-65)&255) {
		goto h
	}
B:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if 229 < u((S&223+-91)&255) {
		r = 1
		goto C
	}
h:
	r = 0
C:
	if r != 0 {
		goto b
	}
	if -1 < l2 {
		b = l2
		goto D
	}
	T = Fn9478(m, l1)
	a = m.M
	b = T
D:
	if b < 3 {
		goto i
	}
	if 8 < b {
		goto i
	}
	e = l1
	f = b + -1
E:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	t = 255
	w = base.B2i32(u((s+-48)&t) < 10) | base.B2i32(u((s&223+-65)&t) < 26)
	if w != 1 {
		goto F
	}
	if f != 0 {
		e = e + 1
		f = f + -1
		goto E
	}
F:
	if w != 0 {
		x = 1
		goto G
	}
i:
	x = 0
G:
	return x
}
func Fn60284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var f, n, a, b, g, d, h, e, j, k, l, o i
	f = 0
	n = m.G0
	a = n - 16
	m.G0 = a
	if f < l2 {
		goto a
	}
	b = f
b:
	g = 0
	if g < l1 {
		goto c
	}
	d = g
d:
	h = 1114111
	if d < h {
		goto e
	}
	e = h
f:
	if u(b) < u(e) {
		goto g
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4))) = 1114112
	*I(p.Add(c, v(u(a))+4)) = e
	j = 1114111
	if u(b) < u(j) {
		goto h
	}
	k = j
i:
	*I(p.Add(c, v(u(a))+8)) = k + 1
	l = 2
	Fn60279(m, l0, a+4, l, l)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto j
	}
g:
	m.G0 = a + 16
	return l0
a:
	b = l2
	goto b
c:
	d = l1
	goto d
e:
	e = d
	goto f
h:
	k = b
	goto i
j:
	return 0
}
func Fn60374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, q, f, c, g, d, r, h, e, j, k, l, s, n, o, t i
	var w i
	_ = t
	b = 0
	if l1 < b {
		d = b
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		f = i(*T(p.Add(a, v(u(l0))+4)))
		if f < 0 {
			c = q
		} else {
			c = f >> 5
		}
		if l1 < c {
			g = l1
		} else {
			g = c
		}
		d = g
	}
	if l2 < 0 {
		k = b
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		h = i(*T(p.Add(a, v(u(l0))+4)))
		if h < 0 {
			e = r
		} else {
			e = h >> 5
		}
		if l2 < e {
			j = l2
		} else {
			j = e
		}
		k = j
	}
	l = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	n = i(*T(p.Add(a, v(u(l3))+4)))
	if n < l {
		o = s
	} else {
		o = n >> 5
	}
	t = Fn60351(m, l3, l, o, l0, d, k-d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		return
	}
	return
}
func Fn60399(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, h, d, j, l, n, o, e, q, r, s, b, t i
	if 4095 < l1 {
		goto c
	}
	if 75 < u(l1) {
		goto b
	}
	c = l1 * 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 11515208, 4)))
	g = m.T0[f].(func(*base.Module, i, i, i) i)(m, c+11515200, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	return g
b:
	return 0
c:
	if 4122 < u(l1) {
		goto e
	}
	d = l1 * 20
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[45]))), 0, 4)))
	l = m.T0[j].(func(*base.Module, i, i, i) i)(m, d+11434192, l0, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
d:
	return 0
e:
	if l1 != 8192 {
		goto b
	}
	if 55295 < u(l0) {
		goto f
	}
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11355840, 2))))
	b = o<<2 + l0&31
a:
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(b<<1)), 11355840, 2))))
	return i(1) << (uint(t&31) % 32)
f:
	if 65535 < u(l0) {
		goto g
	}
	if u(l0) < 56320 {
		goto h
	}
	e = 0
i:
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+i(u(l0)>>4)&268435454)), 11355840, 2))))
	b = q<<2 + l0&31
	goto a
g:
	if 1114111 < u(l0) {
		b = 4876
		goto a
	}
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11360000, 2))))
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+r<<1)), 11355840, 2))))
	b = s<<2 + l0&31
	goto a
h:
	e = 640
	goto i
}
func Fn60722(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var e, f, g j
	var h, k, b, l, n, o, q, r, d, s, t, w, c i
	_ = g
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if v(l1) < v(e) {
		goto b
	}
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if v(f) <= v(l1) {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+4))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+base.I32_wrap_i64(l1-e))), 0, 1))))
	c = k
a:
	return base.I32_extend8_s(c)
b:
	b = 0
	l = *I(p.Add(a, u(l0)))
	g = Fn52220(m, l, l1, b, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, v(u(l0))+4))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = Fn52218(m, o, q, r, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if d == -1 {
		c = b
		goto a
	}
	*J(p.Add(a, v(u(l0))+8)) = l1
	*J(p.Add(a, v(u(l0))+16)) = l1 + base.I64_extend_i32_u(d)
	if d == 0 {
		c = b
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+4))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	c = w
	goto a
c:
	return 0
}
func Fn60882(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, e, f, o, c, g, q, h, r, j, s, k, d i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 120, 4)))
	e = n + l1*112
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if f == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	c = o + 18
	g = f
c:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if q&32 != 0 {
		d = l2
		goto a
	}
	h = g + -1
	if h != 0 {
		c = c + 24
		g = h
		goto c
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 4))) = l1
	r = 1
	*B(p.Add(a, v(u(l0))+257)) = b(r)
	j = 0
	s = *I(p.Add(a, v(u(l0))+276))
	if s != l1 {
		d = j
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 572, 4))) = l0
	*I(p.Add(a, v(u(k))+568)) = 25139
	d = j
a:
	return d
}
func Fn60980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, e, L, N, n, h, O, o, c, f, q, P, Q, r, b, s i
	var R, k, S, t, T, U, w, x, y, V, W, z, A, X, Y, d i
	var C, D, E, l, Z, F, g, G i
	var aa j
	_ = L
	K = m.G0
	e = K - 16
	m.G0 = e
	L = Fn55796(m, l0, l2, l3, 2224, 65537, e+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	h = l0 + n*28 + -28
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 1))))
	if o == 0 {
		E = h
		goto c
	}
	c = h
	f = l3 + O
	q = o
d:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+21)), 0, 1))))
	if P != 0 {
		goto e
	}
	b = f
	s = f
f:
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 2))))
	k = b + R
	switch q&255 + -1 {
	case 0, 1, 18:
		goto g
	case 2, 3, 4, 5, 7, 8, 9, 10, 11, 12, 13:
		goto h
	case 6:
		goto i
	case 14, 15, 16, 17:
		goto j
	default:
		d = s
	}
a:
	C = c + 28
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 1))))
	if D != 0 {
		c = C
		f = d
		q = D
		goto d
	}
	E = C
c:
	l = E
k:
	if l == l0 {
		goto l
	}
	Z = base.I32_div_s(l-l0, i(28))
	F = Z
	g = l1
m:
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(g))) = aa + 1
	G = F + -1
	if G != 0 {
		F = G
		g = g + 8
		goto m
	}
l:
	m.G0 = e + 16
	return n
b:
	return 0
e:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if Q == 0 {
		l = c
		goto k
	}
	r = f + 1
	b = r
	s = r
	goto f
h:
	d = k
	goto a
i:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 1))))
	if X&1 == 0 {
		d = k
		goto a
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	d = b + Y + 1
	goto a
j:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if y == 255 {
		goto n
	}
	z = y
	A = 1
o:
	d = b + A + z
	goto a
g:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 1))))
	if S&1 == 0 {
		d = k
		goto a
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if t == 255 {
		goto p
	}
	w = t
	x = 1
q:
	d = b + x + w
	goto a
p:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	w = T<<8 | U
	x = 3
	goto q
n:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	z = V<<8 | W
	A = 3
	goto o
}
func Fn61005(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var c, g, n, b, o, h, e, q, r, s, k, f, t i
	var d, w, x, y, l j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 4)))
	if g == 0 {
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4)))
		b = n
		d = 0
		for {
			o = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+6)), 0, 2))))
			if o&1041 != 0 {
			} else {
				h = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 18, 2))))
				e = i(*H(p.Add(a, v(u(b))+6)))
				if e&128 == 0 {
					k = h
				} else {
					q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
					r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
					s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 88, 4)))
					k = h + s*31 + -336
				}
				if e&1024 == 0 {
					if e&168 != 0 {
						w = *J(p.Add(a, base.MemoryEA(m, 0, 14890232, 8)))
						f = base.B2i32(v(w) < v(l1*base.I64_extend_i32_u(k)))
					} else {
						f = 0
					}
				} else {
					f = 1
				}
				if f != 0 {
				} else {
					x = j(*U(p.Add(a, v(u(c))+308)))
					if d+1 == x {
					} else {
						y = *J(p.Add(a, v(u(c))+152))
						*J(p.Add(a, v(u(c))+152)) = y & base.I64_rotl(j(-2), d)
						t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4)))
						*I(p.Add(a, v(u(l0))+300)) = t | 1
					}
				}
			}
			l = d + 1
			if base.I64_extend_i32_u(g) != l {
				b = b + 68
				d = l
				continue
			}
			break
			break
		}
	}
	return
}
func Fn61645(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, e, b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4))) = l2
	*I(p.Add(a, v(u(l0))+8)) = 128
	d = 1
	*H(p.Add(a, v(u(l0))+4)) = h(d)
	c = 13
	*I(p.Add(a, u(l0))) = c
	*J(p.Add(a, v(u(l0))+16)) = 1
	Fn61900(m, l0+24, c, l1, 127)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	b = 0
	base.AtomicStore32_8(m, l0, i(192), b)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(196), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(200), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(204), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(208), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(212), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(216), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(220), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(224), 4))), u(b))
	return
}
func Fn61868(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, f, b, c, d, e, g i
	var z, h, A, B, C, D, k, E, l, F, G, H, K, L, N, O j
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae j
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au j
	var av, n, aw, o, ax, ay, az, q, aA, aB, aC, aD, r, aE, s, aF j
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV j
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb j
	var bc, bd, be, bf, bg, bh, bi, t, bj, w, bk, bl, bm, x j
	y = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	if f == y {
	} else {
		b = l0
		c = l1
		d = l2
		for {
			z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
			if z == 0 {
			} else {
				h = *J(p.Add(a, u(b)))
				if h == 0 {
				} else {
					A = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
					*J(p.Add(a, u(c))) = A + h
					B = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
					C = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
					*J(p.Add(a, v(u(c))+8)) = B + C
					D = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
					k = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
					if v(D) <= v(k) {
					} else {
						*J(p.Add(a, v(u(c))+16)) = k
					}
					E = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
					l = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
					if v(l) <= v(E) {
					} else {
						*J(p.Add(a, v(u(c))+24)) = l
					}
					F = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
					G = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
					*J(p.Add(a, v(u(c))+32)) = F + G
					H = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
					K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
					*J(p.Add(a, v(u(c))+40)) = H + K
					L = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
					N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
					*J(p.Add(a, v(u(c))+48)) = L + N
					O = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
					P = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
					*J(p.Add(a, v(u(c))+56)) = O + P
					Q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
					R = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
					*J(p.Add(a, v(u(c))+64)) = Q + R
					S = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8)))
					T = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
					*J(p.Add(a, v(u(c))+72)) = S + T
					U = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
					V = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8)))
					*J(p.Add(a, v(u(c))+80)) = U + V
					W = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8)))
					X = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8)))
					*J(p.Add(a, v(u(c))+88)) = W + X
					Y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8)))
					Z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8)))
					*J(p.Add(a, v(u(c))+96)) = Y + Z
					aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8)))
					ab = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8)))
					*J(p.Add(a, v(u(c))+104)) = aa + ab
					ac = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8)))
					ad = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
					*J(p.Add(a, v(u(c))+112)) = ac + ad
					ae = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8)))
					af = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8)))
					*J(p.Add(a, v(u(c))+120)) = ae + af
					ag = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8)))
					ah = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8)))
					*J(p.Add(a, v(u(c))+128)) = ag + ah
					ai = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8)))
					aj = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8)))
					*J(p.Add(a, v(u(c))+136)) = ai + aj
					ak = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8)))
					al = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 8)))
					*J(p.Add(a, v(u(c))+144)) = ak + al
					am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 8)))
					an = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 8)))
					*J(p.Add(a, v(u(c))+152)) = am + an
					ao = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8)))
					ap = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 8)))
					*J(p.Add(a, v(u(c))+160)) = ao + ap
					aq = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8)))
					ar = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 8)))
					*J(p.Add(a, v(u(c))+168)) = aq + ar
					as = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8)))
					at = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8)))
					*J(p.Add(a, v(u(c))+176)) = as + at
					au = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8)))
					av = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8)))
					*J(p.Add(a, v(u(c))+184)) = au + av
					n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 8)))
					aw = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8)))
					if v(n) <= v(aw) {
					} else {
						*J(p.Add(a, v(u(c))+192)) = n
					}
					o = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 8)))
					ax = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8)))
					if v(o) <= v(ax) {
					} else {
						*J(p.Add(a, v(u(c))+200)) = o
					}
					ay = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 8)))
					az = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 8)))
					*J(p.Add(a, v(u(c))+208)) = ay + az
				}
				q = *J(p.Add(a, u(b)))
				if q == 0 {
				} else {
					aA = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
					*J(p.Add(a, u(d))) = aA + q
					aB = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
					aC = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
					*J(p.Add(a, v(u(d))+8)) = aB + aC
					aD = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
					r = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
					if v(aD) <= v(r) {
					} else {
						*J(p.Add(a, v(u(d))+16)) = r
					}
					aE = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
					s = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
					if v(s) <= v(aE) {
					} else {
						*J(p.Add(a, v(u(d))+24)) = s
					}
					aF = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
					aG = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
					*J(p.Add(a, v(u(d))+32)) = aF + aG
					aH = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
					aI = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
					*J(p.Add(a, v(u(d))+40)) = aH + aI
					aJ = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8)))
					aK = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
					*J(p.Add(a, v(u(d))+48)) = aJ + aK
					aL = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8)))
					aM = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
					*J(p.Add(a, v(u(d))+56)) = aL + aM
					aN = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8)))
					aO = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
					*J(p.Add(a, v(u(d))+64)) = aN + aO
					aP = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 8)))
					aQ = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
					*J(p.Add(a, v(u(d))+72)) = aP + aQ
					aR = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 8)))
					aS = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8)))
					*J(p.Add(a, v(u(d))+80)) = aR + aS
					aT = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 8)))
					aU = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8)))
					*J(p.Add(a, v(u(d))+88)) = aT + aU
					aV = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 8)))
					aW = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8)))
					*J(p.Add(a, v(u(d))+96)) = aV + aW
					aX = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 8)))
					aY = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8)))
					*J(p.Add(a, v(u(d))+104)) = aX + aY
					aZ = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8)))
					a0 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
					*J(p.Add(a, v(u(d))+112)) = aZ + a0
					a1 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 8)))
					a2 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8)))
					*J(p.Add(a, v(u(d))+120)) = a1 + a2
					a3 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 8)))
					a4 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8)))
					*J(p.Add(a, v(u(d))+128)) = a3 + a4
					a5 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 136, 8)))
					a6 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8)))
					*J(p.Add(a, v(u(d))+136)) = a5 + a6
					a7 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8)))
					a8 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 8)))
					*J(p.Add(a, v(u(d))+144)) = a7 + a8
					a9 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 152, 8)))
					ba = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 8)))
					*J(p.Add(a, v(u(d))+152)) = a9 + ba
					bb = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 8)))
					bc = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 8)))
					*J(p.Add(a, v(u(d))+160)) = bb + bc
					bd = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 168, 8)))
					be = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 8)))
					*J(p.Add(a, v(u(d))+168)) = bd + be
					bf = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 8)))
					bg = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8)))
					*J(p.Add(a, v(u(d))+176)) = bf + bg
					bh = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 8)))
					bi = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8)))
					*J(p.Add(a, v(u(d))+184)) = bh + bi
					t = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 8)))
					bj = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 192, 8)))
					if v(t) <= v(bj) {
					} else {
						*J(p.Add(a, v(u(d))+192)) = t
					}
					w = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 8)))
					bk = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 200, 8)))
					if v(w) <= v(bk) {
					} else {
						*J(p.Add(a, v(u(d))+200)) = w
					}
					bl = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 208, 8)))
					bm = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 8)))
					*J(p.Add(a, v(u(d))+208)) = bl + bm
				}
				x = 0
				*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = x
				*J(p.Add(a, u(b))) = x
				*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = -1
				base.MemoryFill(m, b+24, i(0), i(192))
			}
			e = 216
			g = b + e
			if u(g) < u(l0+f*216) {
				b = g
				c = c + e
				d = d + e
				continue
			}
			break
			break
		}
	}
	return
}
func Fn61940(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, h, j, c, d i
	_ = g
	b = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(18701428), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(18701432), 4))), u(b))
	*I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4))) = l0
	*I(p.Add(a, k[46])) = b
	if l0 == b {
		goto b
	}
	e = Fn61769(m, 18666368, l0, 192, 32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	g = 18701436
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701436), 4))), u(e))
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701436), 4)))))
	if h != 0 {
		d = b
		goto a
	}
	j = 0
	*I(p.Add(a, k[47])) = j
	return 1
a:
	return d
b:
	c = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701436), 4))), u(c))
	d = c
	goto a
c:
	return 0
}
func Fn61961(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, j, b, k, e, l, n, f, c, o, q, r, s, g, h i
	_ = k
	d = 0
b:
	j = 0
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0+148+d<<2, i(0), 4)))))
	if b == j {
		goto a
	}
	k = 68
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4)))))
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4)))))
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(72), 4)))))
	f = l + n*704
	if u(f) <= u(e) {
		goto a
	}
	c = e
c:
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if o&3 != 2 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[r].(func(*base.Module, i, i))(m, l1, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
d:
	g = c + 704
	if u(g) < u(f) {
		c = g
		goto c
	}
a:
	h = d + 1
	if h != 4096 {
		d = h
		goto b
	}
	return
e:
	return
}
func Fn61962(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, j, b, k, e, l, n, f, c, o, q, r, s, g, h i
	_ = k
	d = 0
b:
	j = 0
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0+148+d<<2, i(0), 4)))))
	if b == j {
		goto a
	}
	k = 68
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4)))))
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4)))))
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(72), 4)))))
	f = l + n*704
	if u(f) <= u(e) {
		goto a
	}
	c = e
c:
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if o&3 != 2 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[r].(func(*base.Module, i, i))(m, l1, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
d:
	g = c + 704
	if u(g) < u(f) {
		c = g
		goto c
	}
a:
	h = d + 1
	if h != 1024 {
		d = h
		goto b
	}
	return
e:
	return
}
func Fn62111(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, j, b, k, e, l, n, f, c, o, q, r, s, g, h i
	_ = k
	d = 0
b:
	j = 0
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0+148+d<<2, i(0), 4)))))
	if b == j {
		goto a
	}
	k = 68
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4)))))
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4)))))
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(72), 4)))))
	f = l + n<<9
	if u(f) <= u(e) {
		goto a
	}
	c = e
c:
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if o&3 != 2 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[r].(func(*base.Module, i, i))(m, l1, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
d:
	g = c + 512
	if u(g) < u(f) {
		c = g
		goto c
	}
a:
	h = d + 1
	if h != 1024 {
		d = h
		goto b
	}
	return
e:
	return
}
func Fn62127(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, j, b, k, e, l, n, f, c, o, q, r, s, g, h i
	_ = k
	d = 0
b:
	j = 0
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0+148+d<<2, i(0), 4)))))
	if b == j {
		goto a
	}
	k = 68
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4)))))
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4)))))
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(72), 4)))))
	f = l + n*448
	if u(f) <= u(e) {
		goto a
	}
	c = e
c:
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if o&3 != 2 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[r].(func(*base.Module, i, i))(m, l1, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
d:
	g = c + 448
	if u(g) < u(f) {
		c = g
		goto c
	}
a:
	h = d + 1
	if h != 1024 {
		d = h
		goto b
	}
	return
e:
	return
}
func Fn62446(m *base.Module, l0 int32) int32 {
	var f u
	a := m.M
	var C, b, k, l, n, g, o, c, D, d, E, F, q, r, s, G i
	var H, t, h, e, J, K, w, x, y, z, L, A, j, N, O, P i
	var Q, R, B i
	_ = E
	C = m.G0
	b = C - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(l0))+20)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	l = 18540956
	*I(p.Add(a, v(u(b))+8)) = l
	n = b + 12
	g = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if 16383 < u(g) {
		goto a
	}
	o = g & 127
	c = i(u(g) >> 7)
c:
	f++
	if f&4095 == 0 {
		base.SpinRelax()
	}
	D = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18541104+c<<2, i(0), 4)))))
	if d == D {
		goto a
	}
	E = 68
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	q = 896
	r = o * q
	s = F + r
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	t = G + H*q
	if u(t) <= u(s) {
		goto b
	}
	h = r
	e = s
d:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e+436, i(0), 4)))))
	if J&3 != 2 {
		goto e
	}
	K = base.I32_div_s(h, i(896))
	w = K + c<<7
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4))) = w
	A = w + 1
	j = e
f:
	*I(p.Add(a, u(n))) = A
	if j != 0 {
		goto g
	}
	B = 137
h:
	m.G0 = b + 16
	return B
g:
	N = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+24)) = N + 1
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 68, 4)))
	Q = m.T0[P].(func(*base.Module, i, i) i)(m, l0, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto i
	}
	B = Q
	goto h
a:
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(8), 4)))))
	A = L
	j = 0
	goto f
b:
	z = c + 1
	if z != 128 {
		o = 0
		c = z
		goto c
	}
	goto a
e:
	x = 896
	y = e + x
	if u(y) < u(t) {
		h = h + x
		e = y
		goto d
	}
	goto b
i:
	return 0
}
func Fn62447(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, k, c, f, d, g, l, n, h, o, q, r, s, t, b i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	if e == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, k, l1, e)
b:
	c = 134
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(f)>>5)&134217724, i(18541104), 4)))))
	if d == 0 {
		b = c
		goto a
	}
	g = f & 127
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(l) <= u(g) {
		b = c
		goto a
	}
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	h = n + g*896
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(436), 4)))))
	if o&3 != 2 {
		b = c
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 68, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, l0, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	b = s
a:
	return b
c:
	return 0
}
func Fn62706(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, l, d, n, b, e, o, q, r, s, f, c i
	var t, g, w, x j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch h + 1 {
	case 0:
		c = 0
		goto a
	case 1:
		goto b
	default:
	}
	e = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 23987948, 4)))
	if o == e {
		c = e
		goto a
	}
	q = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	s = *I(p.Add(a, k[48]))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	if v(w) < v(x) {
		goto c
	}
	f = r
d:
	c = f
a:
	return c
b:
	l = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 23987928, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, 0, 23987948, 4)))
	if n != 0 {
		goto e
	}
	b = l
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	if b != 0 {
		goto g
	}
	g = 0
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = g
	return b
e:
	b = d
	goto f
g:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	g = t
	goto h
c:
	f = q
	goto d
}
func Fn63170(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, e, d i
	a = Fn9012(m, 464)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 4))) = d
	*I(p.Add(c, v(u(a))+4)) = 15046836
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 120, 4))) = d
	*I(p.Add(c, u(a))) = 11559152
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 380, 4))) = d
	*B(p.Add(c, v(u(a))+24)) = b(d)
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 456, 4))) = d
	*J(p.Add(c, v(u(a))+448)) = 4294967297
	*J(p.Add(c, v(u(a))+440)) = 1
	*J(p.Add(c, v(u(a))+432)) = 4294967296
	*B(p.Add(c, v(u(a))+124)) = b(d)
	*I(p.Add(c, v(u(a))+12)) = 18715096
	*I(p.Add(c, v(u(a))+8)) = a + 432
	return a
}
func Fn63443(m *base.Module, l0 int32) int32 {
	var f u
	a := m.M
	var C, b, k, l, n, g, o, c, D, d, E, F, q, r, s, G i
	var H, t, h, e, J, K, w, x, y, z, L, A, j, N, O, P i
	var Q, R, B i
	_ = E
	C = m.G0
	b = C - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(l0))+20)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	l = 18542340
	*I(p.Add(a, v(u(b))+8)) = l
	n = b + 12
	g = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if 16383 < u(g) {
		goto a
	}
	o = g & 127
	c = i(u(g) >> 7)
c:
	f++
	if f&4095 == 0 {
		base.SpinRelax()
	}
	D = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18542488+c<<2, i(0), 4)))))
	if d == D {
		goto a
	}
	E = 68
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	q = 768
	r = o * q
	s = F + r
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	t = G + H*q
	if u(t) <= u(s) {
		goto b
	}
	h = r
	e = s
d:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e+436, i(0), 4)))))
	if J&3 != 2 {
		goto e
	}
	K = base.I32_div_s(h, i(768))
	w = K + c<<7
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4))) = w
	A = w + 1
	j = e
f:
	*I(p.Add(a, u(n))) = A
	if j != 0 {
		goto g
	}
	B = 137
h:
	m.G0 = b + 16
	return B
g:
	N = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+24)) = N + 1
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 68, 4)))
	Q = m.T0[P].(func(*base.Module, i, i) i)(m, l0, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto i
	}
	B = Q
	goto h
a:
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(8), 4)))))
	A = L
	j = 0
	goto f
b:
	z = c + 1
	if z != 128 {
		o = 0
		c = z
		goto c
	}
	goto a
e:
	x = 768
	y = e + x
	if u(y) < u(t) {
		h = h + x
		e = y
		goto d
	}
	goto b
i:
	return 0
}
func Fn63444(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, k, c, f, d, g, l, n, h, o, q, r, s, t, b i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	if e == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, k, l1, e)
b:
	c = 134
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(f)>>5)&134217724, i(18542488), 4)))))
	if d == 0 {
		b = c
		goto a
	}
	g = f & 127
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(l) <= u(g) {
		b = c
		goto a
	}
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	h = n + g*768
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(436), 4)))))
	if o&3 != 2 {
		b = c
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 68, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, l0, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	b = s
a:
	return b
c:
	return 0
}
func Fn63613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, c, d, e, h, j, k, l i
	_ = k
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if c == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	*I(p.Add(a, v(u(b))+24)) = l2
	*I(p.Add(a, v(u(b))+20)) = l1
	*I(p.Add(a, v(u(b))+12)) = l2
	*I(p.Add(a, v(u(b))+8)) = l1
	d = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, u(b))) = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	*I(p.Add(a, v(u(b))+16)) = e
	*I(p.Add(a, v(u(b))+4)) = e
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	j = *I(p.Add(a, v(u(l0))+20))
	k = m.T0[c].(func(*base.Module, i, i, i, i) i)(m, h, b, j, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	return
b:
	return
}
func Fn63655(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d i
	var e j
	a = Fn9012(m, 744)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4))) = d
	e = 0
	*J(p.Add(c, v(u(a))+20)) = e
	*J(p.Add(c, v(u(a))+12)) = e
	*I(p.Add(c, v(u(a))+4)) = 15050036
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 136, 4))) = d
	*J(p.Add(c, v(u(a))+32)) = e
	*I(p.Add(c, u(a))) = 11565756
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 408, 1))) = b(d)
	*I(p.Add(c, v(u(a))+404)) = d
	*B(p.Add(c, v(u(a))+40)) = b(d)
	*I(p.Add(c, v(u(a))+8)) = a + 20
	base.MemoryFill(m, a+600, i(0), i(33))
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 640, 4))) = 0
	return a
}
func Fn63668(m *base.Module, l0 int32) int32 {
	var f u
	a := m.M
	var C, b, k, l, n, g, o, c, D, d, E, F, q, r, s, G i
	var H, t, h, e, J, K, w, x, y, z, L, A, j, N, O, P i
	var Q, R, B i
	_ = E
	C = m.G0
	b = C - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(l0))+20)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	l = 18574840
	*I(p.Add(a, v(u(b))+8)) = l
	n = b + 12
	g = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if 65535 < u(g) {
		goto a
	}
	o = g & 255
	c = i(u(g) >> 8)
c:
	f++
	if f&4095 == 0 {
		base.SpinRelax()
	}
	D = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18574988+c<<2, i(0), 4)))))
	if d == D {
		goto a
	}
	E = 68
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	q = 3904
	r = o * q
	s = F + r
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	t = G + H*q
	if u(t) <= u(s) {
		goto b
	}
	h = r
	e = s
d:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e+464, i(0), 4)))))
	if J&3 != 2 {
		goto e
	}
	K = base.I32_div_s(h, i(3904))
	w = K + c<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4))) = w
	A = w + 1
	j = e
f:
	*I(p.Add(a, u(n))) = A
	if j != 0 {
		goto g
	}
	B = 137
h:
	m.G0 = b + 16
	return B
g:
	N = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+24)) = N + 1
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 68, 4)))
	Q = m.T0[P].(func(*base.Module, i, i) i)(m, l0, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto i
	}
	B = Q
	goto h
a:
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(8), 4)))))
	A = L
	j = 0
	goto f
b:
	z = c + 1
	if z != 256 {
		o = 0
		c = z
		goto c
	}
	goto a
e:
	x = 3904
	y = e + x
	if u(y) < u(t) {
		h = h + x
		e = y
		goto d
	}
	goto b
i:
	return 0
}
func Fn63669(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, k, c, f, d, g, l, n, h, o, q, r, s, t, b i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	if e == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, k, l1, e)
b:
	c = 134
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(f)>>6)&67108860, i(18574988), 4)))))
	if d == 0 {
		b = c
		goto a
	}
	g = f & 255
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(l) <= u(g) {
		b = c
		goto a
	}
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	h = n + g*3904
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(464), 4)))))
	if o&3 != 2 {
		b = c
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 68, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, l0, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	b = s
a:
	return b
c:
	return 0
}
func Fn63935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, e, d, n, o, f, q, h, b, r, s, k i
	var t, w, x, y, z, A, l, c j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if g == 0 {
		goto b
	}
	e = l4 + 4
	d = g
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 2))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(u(f)>>3))), 0, 1))))
	if i(u(q)>>(uint(f&7)%32))&1 == 0 {
		goto c
	}
	if f == 1 {
		goto e
	}
	return 131
b:
	return 0
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if k != 0 {
		e = e + 4
		d = k
		goto d
	}
	goto b
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	b = *I(p.Add(a, v(u(d))+4))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4)))
	switch r + -1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	default:
		l = 0
	case 7:
		goto j
	}
k:
	c = l
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 1272, 4))) = base.I32_wrap_i64(c) + -1
	s = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(1276), 4))), u(s))
	goto c
j:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	l = A
	goto k
i:
	z = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))))
	c = z
	goto a
h:
	x = j(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	y = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	c = x | y<<16
	goto a
g:
	w = j(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	c = w
	goto a
f:
	t = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	c = t
	goto a
}
func Fn64309(m *base.Module, l0 int32) int32 {
	var f u
	a := m.M
	var C, b, k, l, n, g, o, c, D, d, E, F, q, r, s, G i
	var H, t, h, e, J, K, w, x, y, z, L, A, j, N, O, P i
	var Q, R, B i
	_ = E
	C = m.G0
	b = C - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(l0))+20)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	l = 18541648
	*I(p.Add(a, v(u(b))+8)) = l
	n = b + 12
	g = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if 16383 < u(g) {
		goto a
	}
	o = g & 127
	c = i(u(g) >> 7)
c:
	f++
	if f&4095 == 0 {
		base.SpinRelax()
	}
	D = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18541796+c<<2, i(0), 4)))))
	if d == D {
		goto a
	}
	E = 68
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	q = 576
	r = o * q
	s = F + r
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	t = G + H*q
	if u(t) <= u(s) {
		goto b
	}
	h = r
	e = s
d:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e+436, i(0), 4)))))
	if J&3 != 2 {
		goto e
	}
	K = base.I32_div_s(h, i(576))
	w = K + c<<7
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4))) = w
	A = w + 1
	j = e
f:
	*I(p.Add(a, u(n))) = A
	if j != 0 {
		goto g
	}
	B = 137
h:
	m.G0 = b + 16
	return B
g:
	N = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+24)) = N + 1
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 68, 4)))
	Q = m.T0[P].(func(*base.Module, i, i) i)(m, l0, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto i
	}
	B = Q
	goto h
a:
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(8), 4)))))
	A = L
	j = 0
	goto f
b:
	z = c + 1
	if z != 128 {
		o = 0
		c = z
		goto c
	}
	goto a
e:
	x = 576
	y = e + x
	if u(y) < u(t) {
		h = h + x
		e = y
		goto d
	}
	goto b
i:
	return 0
}
func Fn64310(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, k, c, f, d, g, l, n, h, o, q, r, s, t, b i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	if e == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, k, l1, e)
b:
	c = 134
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(f)>>5)&134217724, i(18541796), 4)))))
	if d == 0 {
		b = c
		goto a
	}
	g = f & 127
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(l) <= u(g) {
		b = c
		goto a
	}
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	h = n + g*576
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(436), 4)))))
	if o&3 != 2 {
		b = c
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 68, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, l0, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	b = s
a:
	return b
c:
	return 0
}
func Fn64367(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, g, f, d i
	var e j
	a = Fn9012(m, 800)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	e = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 8))) = e
	*I(p.Add(c, v(u(a))+4)) = 15056064
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 776, 8))) = e
	f = 1
	*B(p.Add(c, v(u(a))+768)) = b(f)
	*B(p.Add(c, v(u(a))+748)) = b(f)
	d = 0
	*I(p.Add(c, v(u(a))+744)) = d
	*I(p.Add(c, v(u(a))+736)) = d
	*I(p.Add(c, v(u(a))+476)) = d
	*I(p.Add(c, v(u(a))+216)) = d
	*I(p.Add(c, u(a))) = 11576896
	*I(p.Add(c, v(u(a))+8)) = a + 776
	*J(p.Add(c, base.MemoryEA(m, v(u(a+784)), 0, 8))) = e
	*I(p.Add(c, base.MemoryEA(m, v(u(a+792)), 0, 4))) = d
	return a
}
func Fn64397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, k, l, f, w, Q, x, g, R, S, y, z, A, n, o, C i
	var T, q, D, c, U, V, r, E, W, X, Y, F, Z, d, G, e i
	var aa, ab, ac, K, L, ad, ae, N, af, s, ag, O, ah, P i
	var ai j
	_ = R
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if t == 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
		if k == 0 {
		} else {
			ai = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 2096, 8)))
			*J(p.Add(a, v(u(k))+2096)) = ai + 1
		}
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 484, 4))) = l
	f = *I(p.Add(a, v(u(l0))+472))
	*I(p.Add(a, v(u(l0))+480)) = f + 24
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 488, 1))) = b(w)
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 1))))
	if Q != w {
		g = f + 120
		R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 4)))
		S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
		y = *I(p.Add(a, u(g)))
		if S == y {
		} else {
			z = 0
			A = y
			n = z
			o = 12
			C = z
			for {
				T = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
				q = T + o
				D = q + -8
				c = A + n
				U = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
				if U != 1 {
				} else {
					V = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
					r = l1 + V
					E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+2)), 0, 1))))
					W = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
					if W != 1 {
						Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
						F = Y & (E ^ -1)
					} else {
						X = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
						F = X | E
					}
					*B(p.Add(a, u(r))) = b(F)
				}
				Z = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
				d = l1 + Z
				G = q + -4
				e = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
				aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+3)), 0, 1))))
				switch aa + -1 {
				case 0:
					*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(e)
				case 1:
					*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(e)
				case 2:
					*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(e)
					ab = i(u(e) >> 16)
					*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(ab)
					ac = i(u(e) >> 8)
					*B(p.Add(a, v(u(d))+1)) = b(ac)
				case 3:
					*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = e
				default:
				}
				K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
				L = 1
				ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+L)), 0, 1))))
				if ad != L {
					s = *I(p.Add(a, u(G)))
					if s == 0 {
					} else {
						if s == 0 {
						} else {
							ag = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
							base.MemoryCopy(m, l1+ag, K, s)
						}
					}
				} else {
					ae = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
					N = l1 + ae
					af = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
					if af != 1 {
						*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = K
					} else {
						*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = 0
					}
				}
				O = C + 1
				ah = *I(p.Add(a, v(u(g))+4))
				P = *I(p.Add(a, u(g)))
				if u(O) < u((ah-P)>>4) {
					A = P
					n = n + 16
					o = o + 12
					C = O
					continue
				}
				break
				break
			}
		}
	} else {
		x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 4)))
		if x == 0 {
		} else {
			base.MemoryCopy(m, l1, l, x)
		}
	}
	return 0
}
func Fn64508(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, ak, N, O, aN, P, al, am, aO, aP, Q, an, ao, R, ap, w i
	var aq, aQ, S, T, ar, f, x, y, as, at, aR, z, U, aS, C, aT i
	var au, V, aU, av, W, o, h, aw, c, q, aV, ax, r, X, D, aW i
	var ay, az, aX, Y, e, j, aY, Z, aZ, a0, E, a1, a2, aa, a3, aA i
	var a4, aB, ab, F, a5, aC, ac, l, a6, aD, s, ad, G, a7, a8, aE i
	var ae, H, a9, aF, aG, ba, af, g, A, bb, k, bc, bd, J, be, bf i
	var bg, bh, aH, ag, K, bi, aI, ah, aJ, bj, aK, bk, bl, aL, ai, n i
	var bm, aM, t, aj, L, bn, bo i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if ak != 0 {
		goto k
	}
	N = d
l:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if N != aN {
		N = O
		goto l
	}
	am = O
m:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 4)))
	if aO != d {
		goto n
	}
	*I(p.Add(a, v(u(l0))+400)) = am
n:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 424, 4)))
	*I(p.Add(a, v(u(l0))+424)) = aP + -1
	Q = *I(p.Add(a, v(u(l0))+404))
	an = *I(p.Add(a, u(d)))
	if an == 0 {
		w = d
		goto o
	}
	ao = *I(p.Add(a, v(u(d))+4))
	if ao == 0 {
		S = d
		T = an
		goto c
	}
	R = ao
p:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ap != 0 {
		R = ap
		goto p
	}
	w = R
o:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if aq != 0 {
		S = w
		T = aq
		goto c
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	f = w
	x = 0
	y = aQ
	as = 1
q:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if f != at {
		goto r
	}
	*I(p.Add(a, u(y))) = x
	if f != Q {
		goto s
	}
	z = x
	U = 0
d:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))))
	if f == d {
		W = z
		goto t
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, v(u(f))+8)) = C
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if d != aT {
		goto u
	}
	*I(p.Add(a, u(C))) = f
v:
	au = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4))) = f
	*I(p.Add(a, u(f))) = au
	V = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, v(u(f))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = f
w:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	*B(p.Add(a, v(u(f))+12)) = b(aU)
	if z == d {
		goto x
	}
	av = z
y:
	W = av
t:
	if W == 0 {
		goto b
	}
	if aS&1 == 0 {
		goto b
	}
	if as == 0 {
		goto z
	}
	o = W
	h = U
A:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	c = *I(p.Add(a, v(u(h))+8))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if h == q {
		goto B
	}
	if aw&1 != 0 {
		Y = o
		e = h
		goto C
	}
	aV = 1
	*B(p.Add(a, v(u(h))+12)) = b(aV)
	ax = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(ax)
	r = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == ax {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	D = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = D
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if c != aW {
		goto E
	}
	*I(p.Add(a, u(D))) = r
F:
	*I(p.Add(a, u(r))) = c
	*I(p.Add(a, v(u(c))+8)) = r
	ay = *I(p.Add(a, u(h)))
	if o == ay {
		goto G
	}
	az = o
H:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	Y = az
	e = aX
C:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if j == 0 {
		goto I
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if aY != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aZ != 1 {
		aA = Z
		goto e
	}
K:
	a0 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(a0)
	E = *I(p.Add(a, v(u(e))+8))
	if E == Y {
		goto L
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 1))))
	if a1 != 0 {
		aI = Y
		ah = E
		goto f
	}
L:
	a2 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 1))) = b(a2)
a:
	Fn64505(m, l0+408, d)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto M
	}
	return
k:
	P = ak
N:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if al != 0 {
		P = al
		goto N
	}
	am = P
	goto m
c:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = ar
	f = S
	x = T
	y = ar
	as = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = x
	z = Q
	U = at
	goto d
s:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	z = Q
	U = aR
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = f
	goto v
x:
	av = f
	goto y
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bm)
	aM = 1
	*B(p.Add(a, v(u(n))+12)) = b(aM)
	t = *I(p.Add(a, u(n)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, u(n))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 12, 1))) = b(aM)
	if aj == 0 {
		goto O
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = n
O:
	L = *I(p.Add(a, v(u(n))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4))) = L
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if n != bn {
		goto P
	}
	*I(p.Add(a, u(L))) = t
Q:
	*I(p.Add(a, v(u(n))+8)) = t
	*I(p.Add(a, v(u(t))+4)) = n
	goto a
h:
	aL = A
	ai = g
	goto g
b:
	goto a
z:
	bl = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 1))) = b(bl)
	goto b
f:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	if ah == bj {
		goto R
	}
	aK = 0
S:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+aK)), 0, 4)))
	o = aI
	h = bk
	goto A
B:
	if aw&1 != 0 {
		af = o
		g = h
		goto T
	}
	a8 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a8)
	aE = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aE)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aE {
		goto U
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
U:
	H = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = H
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if c != a9 {
		goto V
	}
	*I(p.Add(a, u(H))) = q
W:
	*I(p.Add(a, v(u(q))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = q
	aF = *I(p.Add(a, v(u(h))+4))
	if o == aF {
		goto X
	}
	aG = o
Y:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	af = aG
	g = ba
T:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if A == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 1))))
	if bb != 1 {
		goto h
	}
Z:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if k == 0 {
		goto aa
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	if bc != 1 {
		goto ab
	}
aa:
	bd = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))) = b(bd)
	J = *I(p.Add(a, v(u(g))+8))
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 12, 1))))
	if be != 1 {
		goto ac
	}
	if J != af {
		aI = af
		ah = J
		goto f
	}
ac:
	bf = 1
	*B(p.Add(a, v(u(J))+12)) = b(bf)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = r
	goto F
G:
	az = h
	goto H
i:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a6)
	aD = 1
	*B(p.Add(a, v(u(l))+12)) = b(aD)
	s = *I(p.Add(a, v(u(l))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, v(u(l))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 12, 1))) = b(aD)
	if ad == 0 {
		goto ad
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = l
ad:
	G = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = G
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if l != a7 {
		goto ae
	}
	*I(p.Add(a, u(G))) = s
af:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, u(s))) = l
	goto a
j:
	a4 = 1
	*B(p.Add(a, v(u(j))+12)) = b(a4)
	aB = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(aB)
	ab = *I(p.Add(a, v(u(j))+4))
	*I(p.Add(a, u(e))) = ab
	if ab == aB {
		goto ag
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = e
ag:
	F = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(j))+8)) = F
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if e != a5 {
		goto ah
	}
	*I(p.Add(a, u(F))) = j
ai:
	*I(p.Add(a, v(u(e))+8)) = j
	*I(p.Add(a, v(u(j))+4)) = e
	aC = e
	ac = j
	goto i
e:
	aC = aA
	ac = e
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a3 == 1 {
		goto j
	}
	aA = aa
	goto e
ah:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = j
	goto ai
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = s
	goto af
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = q
	goto W
X:
	aG = h
	goto Y
ab:
	if A == 0 {
		goto aj
	}
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 1))))
	if bg != 1 {
		goto h
	}
aj:
	bh = 1
	*B(p.Add(a, v(u(k))+12)) = b(bh)
	aH = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))) = b(aH)
	ag = *I(p.Add(a, u(k)))
	*I(p.Add(a, v(u(g))+4)) = ag
	if ag == aH {
		goto ak
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = g
ak:
	K = *I(p.Add(a, v(u(g))+8))
	*I(p.Add(a, v(u(k))+8)) = K
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if g != bi {
		goto al
	}
	*I(p.Add(a, u(K))) = k
am:
	*I(p.Add(a, v(u(g))+8)) = k
	*I(p.Add(a, u(k))) = g
	aL = g
	ai = k
	goto g
al:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = k
	goto am
R:
	aK = 4
	goto S
P:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = t
	goto Q
M:
	return
}
func Fn64908(m *base.Module, l0 int32) int32 {
	var l u
	a := m.M
	var n, o, q, r, s, t, w, f, x, y, g, b, z, h, c, j i
	var d, A, B, e i
	_ = B
	n = m.G0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 23988128, 4)))
	q = Fn64897(m, o, 4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		e = 1
		goto b
	}
	s = Fn9559(m, 23988144, 0)
	a = m.M
	t = *I(p.Add(a, k[49]))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	f = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if s != 0 {
		e = f
		goto b
	}
	g = 23988144
d:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	b = *I(p.Add(a, base.MemoryEA(m, 23988144, 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, 23988144, 4, 4)))
	h = 0
	c = b & 2147483647
	if c == 1 {
		goto e
	}
	j = b + -1
f:
	if c == 2147483647 {
		goto g
	}
	d = j
h:
	A = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(b), base.Ui32(d)))
	if b != A {
		goto d
	}
	if d != 0 {
		goto c
	}
	if z != 0 {
		goto i
	}
	if -1 < b {
		goto c
	}
i:
	B = Fn9368(m, g, c)
	a = m.M
c:
	e = f
b:
	return e
a:
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	return 0
e:
	j = h
	goto f
g:
	d = h
	goto h
}
func Fn64909(m *base.Module, l0 int32) int32 {
	var l u
	a := m.M
	var n, o, q, r, s, t, w, f, x, y, g, b, z, h, c, j i
	var d, A, B, e i
	_ = B
	n = m.G0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 23988128, 4)))
	q = Fn64897(m, o, 4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		e = 1
		goto b
	}
	s = Fn9559(m, 23988144, 0)
	a = m.M
	t = *I(p.Add(a, k[49]))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	f = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if s != 0 {
		e = f
		goto b
	}
	g = 23988144
d:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	b = *I(p.Add(a, base.MemoryEA(m, 23988144, 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, 23988144, 4, 4)))
	h = 0
	c = b & 2147483647
	if c == 1 {
		goto e
	}
	j = b + -1
f:
	if c == 2147483647 {
		goto g
	}
	d = j
h:
	A = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(b), base.Ui32(d)))
	if b != A {
		goto d
	}
	if d != 0 {
		goto c
	}
	if z != 0 {
		goto i
	}
	if -1 < b {
		goto c
	}
i:
	B = Fn9368(m, g, c)
	a = m.M
c:
	e = f
b:
	return e
a:
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	return 0
e:
	j = h
	goto f
g:
	d = h
	goto h
}
func Fn64910(m *base.Module, l0 int32) int32 {
	var l u
	a := m.M
	var n, o, q, r, s, t, w, f, x, y, g, b, z, h, c, j i
	var d, A, B, e i
	_ = B
	n = m.G0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 23988128, 4)))
	q = Fn64897(m, o, 4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		e = 0
		goto b
	}
	s = Fn9559(m, 23988144, 0)
	a = m.M
	t = *I(p.Add(a, k[49]))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	f = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if s != 0 {
		e = f
		goto b
	}
	g = 23988144
d:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	b = *I(p.Add(a, base.MemoryEA(m, 23988144, 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, 23988144, 4, 4)))
	h = 0
	c = b & 2147483647
	if c == 1 {
		goto e
	}
	j = b + -1
f:
	if c == 2147483647 {
		goto g
	}
	d = j
h:
	A = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(b), base.Ui32(d)))
	if b != A {
		goto d
	}
	if d != 0 {
		goto c
	}
	if z != 0 {
		goto i
	}
	if -1 < b {
		goto c
	}
i:
	B = Fn9368(m, g, c)
	a = m.M
c:
	e = f
b:
	return e
a:
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	return 0
e:
	j = h
	goto f
g:
	d = h
	goto h
}
func Fn64911(m *base.Module, l0 int32) int32 {
	var l u
	a := m.M
	var n, o, q, r, s, t, w, f, x, y, g, b, z, h, c, j i
	var d, A, B, e i
	_ = B
	n = m.G0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 23988128, 4)))
	q = Fn64897(m, o, 4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		e = 1
		goto b
	}
	s = Fn9559(m, 23988144, 0)
	a = m.M
	t = *I(p.Add(a, k[49]))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	f = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if s != 0 {
		e = f
		goto b
	}
	g = 23988144
d:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	b = *I(p.Add(a, base.MemoryEA(m, 23988144, 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, 23988144, 4, 4)))
	h = 0
	c = b & 2147483647
	if c == 1 {
		goto e
	}
	j = b + -1
f:
	if c == 2147483647 {
		goto g
	}
	d = j
h:
	A = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(b), base.Ui32(d)))
	if b != A {
		goto d
	}
	if d != 0 {
		goto c
	}
	if z != 0 {
		goto i
	}
	if -1 < b {
		goto c
	}
i:
	B = Fn9368(m, g, c)
	a = m.M
c:
	e = f
b:
	return e
a:
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	return 0
e:
	j = h
	goto f
g:
	d = h
	goto h
}
func Fn65057(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, c, h, j, k, l, d, e, n i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == g {
	} else {
		b = g
		for {
			c = b + -16
			*I(p.Add(a, v(u(l0))+8)) = c
			h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b+-5)), 0, 1))))
			if h <= -1 {
				j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
				k = *I(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 4)))
				Fn9018(m, j, k&2147483647)
				a = m.M
				l = *I(p.Add(a, v(u(l0))+8))
				d = l
			} else {
				d = c
			}
			if f != d {
				b = d
				continue
			}
			break
			break
		}
	}
	e = *I(p.Add(a, u(l0)))
	if e == 0 {
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, e, n-e)
		a = m.M
	}
	return l0
}
func Fn65273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var c, f, a, g, j, k, e i
	c = l1
	if 127 < c {
		goto b
	}
	if !(u(l3) <= u(l2)) {
		*B(p.Add(d, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(c)
		return 1
	}
c:
	return -101
b:
	f = 0
	if 65535 < u(c) {
		e = f
		goto a
	}
	a = i(*H(p.Add(d, base.MemoryEA(m, v(u(c<<1)), 11840416, 2))))
	if a == 0 {
		e = f
		goto a
	}
	if 255 < u(a) {
		goto d
	}
	if u(l3) <= u(l2) {
		goto c
	}
	*B(p.Add(d, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(a)
	return 1
a:
	return e
d:
	g = 2
	if !(u(l2+g) <= u(l3)) {
		return -102
	}
	j = 8
	k = a<<(uint(j)%32) | i(u(a)>>(uint(j)%32))
	*H(p.Add(d, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(k)
	e = g
	goto a
}
func Fn65293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, e, g, f, c, h, j, a i
	d = 0
	e = l2 - l1
	if e < 2 {
		a = d
		goto a
	}
	g = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if u((g+1)&255) < 130 {
		a = d
		goto a
	}
	f = 2
	c = i(*S(p.Add(b, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if c < -1 {
		a = f
		goto a
	}
	if 192 < u((c+-127)&255) {
		a = f
		goto a
	}
	if u(e) < 4 {
		goto b
	}
	if 9 < u((c+-48)&255) {
		goto b
	}
	h = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 2, 1))))
	if u((h+1)&255) < 130 {
		goto b
	}
	j = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 3, 1))))
	if u((j+-48)&255) < 10 {
		a = 4
		goto a
	}
b:
	a = 0
a:
	return a
}
func Fn65323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, f, d, g, e i
	if !(u(l2) < u(l3)) {
		return -101
	}
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	c = b & 255
	if !(b < 0) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
		return 1
	}
	if !(u(l2+2) <= u(l3)) {
		return -102
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	d = c<<8 | f + -33088
	if u(d) < 32016 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
b:
	return -2
a:
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(d<<1)), 13275280, 2))))
	e = g & 65535
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = e
	if e == 0 {
		goto b
	}
	return 2
}
func Fn65360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, e, f, c, h, j, k, l, b, n, o, q, r, d i
	if u(l3) <= u(l2) {
		b = l2
		goto a
	}
	if l4 == 0 {
		b = l2
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	e = g * l4
	f = l3 - l2
	if u(e) < u(f) {
		goto d
	}
	c = f
e:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 72, 4)))
	m.T0[k].(func(*base.Module, i, i, i, i))(m, l0, l2, c, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	b = l2 + c
a:
	if l5&128 == 0 {
		d = b
		goto c
	}
	if u(l3) <= u(b) {
		d = b
		goto c
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 72, 4)))
	m.T0[q].(func(*base.Module, i, i, i, i))(m, l0, b, l3-b, n)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	d = l3
c:
	return d - l1
d:
	c = e
	goto e
b:
	return 0
}
func Fn65487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, n, o, c, q, d, e, f, g, h, r, s, j, t, k i
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	c = m.T0[o].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if 1 <= c {
		goto b
	}
	k = 0
c:
	m.G0 = b + 16
	return k
b:
	d = l1
	e = c
	f = 0
d:
	g = f + 1
	h = d + e
	r = *I(p.Add(a, v(u(l0))+108))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	j = m.T0[s].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, h, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if 0 < j {
		d = h
		e = j
		f = g
		goto d
	}
	k = g
	goto c
a:
	return 0
}
func Fn65500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	f := m.M
	var l, g, b, n, o, a, q, d, h, j, e, k, c i
	l = m.G0
	g = 16
	b = l - g
	m.G0 = b
	n = *I(p.Add(f, base.MemoryEA(m, v(u(l0)), 108, 4)))
	o = *I(p.Add(f, base.MemoryEA(m, v(u(n)), 36, 4)))
	a = m.T0[o].(func(*base.Module, i, i, i, i) i)(m, l0, l3, b+6, b+g)
	f = m.M
	q = m.ExcPending
	if q != 0 {
		return
	}
	if u(l2) < u(a) {
		k = l1
		c = l2
	} else {
		d = l1
		h = l2
		for {
			if a == 0 {
			} else {
				base.MemoryCopy(m, d, b+6, a)
			}
			j = d + a
			e = h - a
			if u(a) <= u(e) {
				d = j
				h = e
				continue
			}
			break
			break
		}
		k = j
		c = e
	}
	if c == 0 {
	} else {
		if c == 0 {
		} else {
			base.MemoryFill(m, k, i(0), c)
		}
	}
	m.G0 = b + 16
	return
}
func Fn65644(m *base.Module, l0 int32) int32 {
	var l, d, a, n, e, b, o, f, c, q, g, h, j, k i
	_, _, _, _ = l, n, o, q
	l = base.B2i32(u(l0) < 65536)
	if u(l0) < 65536 {
		d = 16
	} else {
		d = 0
	}
	if u(l0) < 65536 {
		a = l0 << 16
	} else {
		a = l0
	}
	n = base.B2i32(u(a) < 16777216)
	if u(a) < 16777216 {
		e = d | 8
	} else {
		e = d
	}
	if u(a) < 16777216 {
		b = a << 8
	} else {
		b = a
	}
	o = base.B2i32(u(b) < 268435456)
	if u(b) < 268435456 {
		f = e | 4
	} else {
		f = e
	}
	if u(b) < 268435456 {
		c = b << 4
	} else {
		c = b
	}
	q = base.B2i32(u(c) < 1073741824)
	if u(c) < 1073741824 {
		g = f | 2
	} else {
		g = f
	}
	if u(c) < 1073741824 {
		h = c << 2
	} else {
		h = c
	}
	if u(h) < 1073741824 {
		j = 32
	} else {
		j = g + 1
	}
	if h < 0 {
		k = g
	} else {
		k = j
	}
	return k
}
func Fn65700(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var d, o, e, c j
	var f, g, h, k, l, n i
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = 1
	d = 63
	o = j(v(l1) >> (uint(d) % 64))
	*B(p.Add(a, v(u(l0))+28)) = b(o)
	e = l1 >> (uint(d) % 64)
	c = l1 ^ e - e
	*I(p.Add(a, v(u(l0))+24)) = base.I32_wrap_i64(c) & 16777215
	f = 31
	*I(p.Add(a, v(u(l0))+8)) = base.I32_wrap_i64(j(v(c)>>41)) & f
	g = base.I32_wrap_i64(j(v(c) >> 24))
	h = 63
	*I(p.Add(a, v(u(l0))+20)) = g & h
	k = base.I32_wrap_i64(j(v(c) >> 46))
	l = 13
	n = base.I32_div_u_s(k, l)
	*I(p.Add(a, u(l0))) = n
	*I(p.Add(a, v(u(l0))+12)) = base.I32_wrap_i64(j(v(c)>>36)) & f
	*I(p.Add(a, v(u(l0))+16)) = i(u(g)>>6) & h
	*I(p.Add(a, v(u(l0))+4)) = k - n*l
	return
}
func Fn65713(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var o, q, r, s, c, t, w, x, y, z, A, C, D, E, F, G i
	var H, J, K, L, N, O, P, Q, R, d, S, T i
	var V, e, f, W, g, h, X, Y, k, l, n, b j
	switch l1 + -7 {
	case 0, 5:
		goto b
	default:
	case 3:
		goto c
	case 4:
		goto d
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	switch J {
	case 0:
		goto e
	case 1, 3:
		goto f
	case 2:
		goto g
	default:
		n = 0
	}
h:
	b = n
a:
	return b
c:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	return base.I64_extend_i32_u((F*13+G)<<5|H) << 41
b:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	y = *I(p.Add(a, v(u(l0))+12))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+8))
	W = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))))
	g = base.I64_extend_i32_u(x<<6|y<<12|z)<<24 | base.I64_extend_i32_u((A*13+C)<<5|D)<<41 + W
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if E != 0 {
		goto i
	}
	h = g
j:
	return h
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = *I(p.Add(a, v(u(l0))+16))
	r = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, v(u(l0))+4))
	if s != 0 {
		goto k
	}
	c = r * 24
l:
	t = *I(p.Add(a, v(u(l0))+12))
	V = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))))
	e = base.I64_extend_i32_s(o|q<<6|(c+t)<<12)<<24 + V
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if w != 0 {
		goto m
	}
	f = e
n:
	return f
k:
	c = 0
	goto l
m:
	f = 0 - e
	goto n
i:
	h = 0 - g
	goto j
g:
	O = *I(p.Add(a, v(u(l0))+20))
	P = *I(p.Add(a, v(u(l0))+16))
	Q = *I(p.Add(a, v(u(l0))+8))
	R = *I(p.Add(a, v(u(l0))+4))
	if R != 0 {
		goto o
	}
	d = Q * 24
p:
	S = *I(p.Add(a, v(u(l0))+12))
	Y = j(*U(p.Add(a, v(u(l0))+24)))
	k = base.I64_extend_i32_s(O|P<<6|(d+S)<<12)<<24 + Y
	T = i(*B(p.Add(a, v(u(l0))+28)))
	if T != 0 {
		goto q
	}
	l = k
r:
	n = l
	goto h
f:
	X = Fn65699(m, l0)
	a = m.M
	b = X
	goto a
e:
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, v(u(l0))+4))
	N = *I(p.Add(a, v(u(l0))+8))
	b = base.I64_extend_i32_u((K*13+L)<<5|N) << 41
	goto a
o:
	d = 0
	goto p
q:
	l = 0 - k
	goto r
}
func Fn66137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, f, h, j, e, k, d, l, n, o, q, c i
	g = m.G0
	b = g - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if u(f) < u(h) {
		c = 0
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = f - j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e != k {
		goto b
	}
	d = 1
	if e < d {
		c = d
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+8))
	if l != 0 {
		c = d
		goto a
	}
	*I(p.Add(a, u(l1))) = 0
	c = d
a:
	m.G0 = b + 16
	return c & 1
b:
	Fn66291(m, b+8, l0, e, l2)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
		*I(p.Add(a, u(l1))) = o
		q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 1))))
		c = q
		goto a
	}
	return 0
}
func Fn66180(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, c, b, d, e, f, g, h, j, l i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = k + l1<<2
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b != 0 {
		goto b
	}
	*I(p.Add(a, u(c))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	d = *I(p.Add(a, v(u(l0))+12))
	if u(l1) < u(d) {
		goto c
	}
	e = d
d:
	*I(p.Add(a, v(u(l0))+12)) = e
	return
b:
	if b&1 != 0 {
		goto a
	}
	f = 0
	g = b
e:
	h = f + 1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if j != 0 {
		f = h
		g = j
		goto e
	}
	if 7 < u(h) {
		goto a
	}
	*I(p.Add(a, u(c))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = b
	return
c:
	e = l1
	goto d
a:
	Fn66254(m, l0, l1, 28822, l2)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
	return
}
func Fn66184(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, c, b, d, e, f, g, h, j, l i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = k + l1<<2
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b != 0 {
		goto b
	}
	*I(p.Add(a, u(c))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	d = *I(p.Add(a, v(u(l0))+12))
	if u(l1) < u(d) {
		goto c
	}
	e = d
d:
	*I(p.Add(a, v(u(l0))+12)) = e
	return
b:
	if b&1 != 0 {
		goto a
	}
	f = 0
	g = b
e:
	h = f + 1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if j != 0 {
		f = h
		g = j
		goto e
	}
	if 7 < u(h) {
		goto a
	}
	*I(p.Add(a, u(c))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = b
	return
c:
	e = l1
	goto d
a:
	Fn66254(m, l0, l1, 28823, l2)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
	return
}
func Fn66188(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, c, b, d, e, f, g, h, j, l i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = k + l1<<2
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b != 0 {
		goto b
	}
	*I(p.Add(a, u(c))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	d = *I(p.Add(a, v(u(l0))+12))
	if u(l1) < u(d) {
		goto c
	}
	e = d
d:
	*I(p.Add(a, v(u(l0))+12)) = e
	return
b:
	if b&1 != 0 {
		goto a
	}
	f = 0
	g = b
e:
	h = f + 1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if j != 0 {
		f = h
		g = j
		goto e
	}
	if 7 < u(h) {
		goto a
	}
	*I(p.Add(a, u(c))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = b
	return
c:
	e = l1
	goto d
a:
	Fn66254(m, l0, l1, 28824, l2)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
	return
}
func Fn66192(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, c, b, d, e, f, g, h, j, l i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = k + l1<<2
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b != 0 {
		goto b
	}
	*I(p.Add(a, u(c))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	d = *I(p.Add(a, v(u(l0))+12))
	if u(l1) < u(d) {
		goto c
	}
	e = d
d:
	*I(p.Add(a, v(u(l0))+12)) = e
	return
b:
	if b&1 != 0 {
		goto a
	}
	f = 0
	g = b
e:
	h = f + 1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if j != 0 {
		f = h
		g = j
		goto e
	}
	if 7 < u(h) {
		goto a
	}
	*I(p.Add(a, u(c))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = b
	return
c:
	e = l1
	goto d
a:
	Fn66254(m, l0, l1, 28825, l2)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
	return
}
func Fn66324(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	var c, b, a, d, e, f, g, h, k, l, n, o, q, r, s, t i
	var w i
	var x j
	_, _, _, _, _ = e, g, k, r, t
	c = m.G0
	b = c - 144
	m.G0 = b
	a = Fn66325(m, b+4, l2)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn8125(m, a, l0)
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = Fn9639(m, a, 1550814, 5)
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	k = Fn8125(m, a, l1)
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = Fn66323(m, a)
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	t = Fn66225(m, a)
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = b + 144
	return n
b:
	q = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	r = Fn66225(m, a)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn66326(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	var c, b, a, d, e, f, g, h, k, l, n, o, q, r, s, t i
	var w i
	var x j
	_, _, _, _, _ = e, g, k, r, t
	c = m.G0
	b = c - 144
	m.G0 = b
	a = Fn66325(m, b+4, l2)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn8127(m, a, l0)
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = Fn9639(m, a, 1550814, 5)
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	k = Fn8127(m, a, l1)
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = Fn66323(m, a)
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	t = Fn66225(m, a)
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = b + 144
	return n
b:
	q = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	r = Fn66225(m, a)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn66353(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, b, c, h, k j
	var d, l, e, n, o, f i
	g = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, u(l0)))
	b = g
	c = g
	e = 0
b:
	if base.I64_extend_i32_u(d)*7 != b {
		goto c
	}
	k = c
	f = d
d:
	*I(p.Add(a, v(u(l0))+4)) = d - f
	*I(p.Add(a, u(l0))) = l + f
	return k
a:
	k = h
	f = o
	goto d
c:
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l+e)), 0, 1))))
	h = base.I64_extend_i32_u(n&127)<<(uint(b&4294967295)%64) | c
	o = e + 1
	if n < 0 {
		b = b + 7
		c = h
		e = o
		goto b
	}
	goto a
	goto a
}
func Fn66405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, h, d, k, l, n, c i
	var e, o j
	f = m.G0
	b = f - 16
	m.G0 = b
	e = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if e != 19 {
		goto b
	}
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = g
	c = 1
a:
	m.G0 = b + 16
	return c
b:
	if base.B2i32(j(2)<<(uint(e)%64)&131066 == 0) != 0 {
		c = 0
		goto a
	}
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	d = 8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 4))) = k
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = o
	l = Fn66399(m, h, b, l2)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		c = l
		goto a
	}
	return 0
}
func Fn66406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, d, h, k, l, c i
	var e, n, o j
	f = m.G0
	b = f - 16
	m.G0 = b
	e = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if e != 19 {
		goto b
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = u(n)
	c = 1
a:
	m.G0 = b + 16
	return c
b:
	if base.B2i32(j(2)<<(uint(e)%64)&655354 == 0) != 0 {
		c = 0
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 4))) = h
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = o
	k = Fn66404(m, g, b, l2)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		c = k
		goto a
	}
	return 0
}
func Fn66432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, e, o, f, y, q, r, z, s, t, g, w, c, x, h, A i
	var C, j, k, d, l, D, E, F, G, H, J i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4)))
	e = n - l0
	*I(p.Add(a, v(u(l2))+92)) = e
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if 53 < o {
		goto a
	}
	if o != 53 {
		goto b
	}
	if l1 != 0 {
		goto a
	}
	if l0 == 1 {
		goto c
	}
	f = 1 - l0
d:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+f)), 0, 1))))
	if y != 48 {
		goto a
	}
	q = f + 1
	if q != 0 {
		f = q
		goto d
	}
c:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-1)), 0, 1))))
	if r != 46 {
		s = r
		goto e
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-2)), 0, 1))))
	s = z
e:
	if s&129 != 1 {
		goto b
	}
a:
	t = *I(p.Add(a, v(u(l2))+92))
	g = t + -1
	w = *I(p.Add(a, v(u(l2))+88))
	if u(g) < u(w) {
		d = t
		l = g
		goto f
	}
	c = g
	x = w
g:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if h == 46 {
		j = x
		goto h
	}
	if h != 57 {
		goto i
	}
	A = 48
	*B(p.Add(a, u(c))) = b(A)
	C = *I(p.Add(a, v(u(l2))+88))
	j = C
h:
	k = c + -1
	if u(j) <= u(k) {
		c = k
		x = j
		goto g
	}
	d = c + 0
	l = k
f:
	D = 49
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(D)
	*I(p.Add(a, v(u(l2))+88)) = l
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	F = i(*B(p.Add(a, u(d))))
	*B(p.Add(a, v(u(d))+1)) = b(F)
	*B(p.Add(a, u(d))) = b(E)
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = G + 1
	H = *I(p.Add(a, v(u(l2))+92))
	*I(p.Add(a, v(u(l2))+92)) = H + -1
b:
	return
i:
	J = h + 1
	*B(p.Add(a, u(c))) = b(J)
	goto b
}
func Fn66446(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, k, g, l, n, o, b, e, h, q, r, s, t, c i
	var w, x j
	d = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if k != l {
		c = d
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+16))
	o = *I(p.Add(a, v(u(l1))+16))
	if n != o {
		c = d
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if e == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if h != 0 {
		goto c
	}
b:
	if b != 0 {
		goto d
	}
	return 1
a:
	return c
c:
	if b == 0 {
		c = d
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if h != r {
		c = d
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if s != t {
		c = d
		goto a
	}
	w = *J(p.Add(a, u(e)))
	x = *J(p.Add(a, u(b)))
	c = base.B2i32(w == x)
	goto a
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	return base.B2i32(q == 0)
}
