package p240

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p239"
	"sync/atomic"
	p "unsafe"
)

func Fn760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, f, h, j, t, w, l, x, y, g, z, n, c, e, A, C i
	var o, D, q, E, r, F, G, d, J, K, L, N, O, P, Q, R i
	var S, T, U, V, W, X, Y, k, Z, b i
	s = m.G0
	f = s - 16
	m.G0 = f
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2012, 4)))
	j = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 116, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 1))))
	if w&8 != 0 {
		goto g
	}
	l = 2
	if h < 771 {
		b = l
		goto b
	}
	x = *I(p.Add(a, u(j)))
	if x == 65536 {
		goto e
	}
	y = *I(p.Add(a, v(u(l0))+36))
	if 771 <= y {
		goto e
	}
	b = l
b:
	m.G0 = f + 16
	return b
e:
	c = f + 12
	e = *I(p.Add(a, v(u(l0))+1768))
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 18, 2))))
	switch A & 3 {
	default:
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	}
	C = *I(p.Add(a, v(u(l0))+60))
	if C != 1 {
		goto f
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	if o == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = o
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	d = D
c:
	J = Fn3788(m, l1, 13, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto d
	}
	L = Fn3774(m, l1, 2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto d
	}
	O = Fn3774(m, l1, 2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto d
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	R = Fn545(m, l0, l1, Q, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto d
	}
	T = Fn3775(m, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto d
	}
	V = Fn3775(m, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		b = 1
		goto b
	}
d:
	Fn2571(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn2573(m, 522350, 356, 140585)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = 0
	Fn863(m, l0, 80, 786691, k, k)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	b = k
	goto b
g:
	g = 2
	if h == 256 {
		b = g
		goto b
	}
	if 65277 < h {
		b = g
		goto b
	}
	z = *I(p.Add(a, u(j)))
	if z == 131071 {
		goto e
	}
	n = *I(p.Add(a, v(u(l0))+36))
	if n == 256 {
		b = g
		goto b
	}
	if 65277 < n {
		b = g
		goto b
	}
	goto e
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9370524
	d = 1
	goto c
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9370522
	d = 1
	goto c
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9370522
	d = 2
	goto c
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	if q != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = q
		E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
		d = E
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+4))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 840, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = F
	G = *I(p.Add(a, v(u(r))+832))
	d = G
	goto c
a:
	return 0
}
func Fn777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, k, l, f, n, g, o, q, r, h, s, t, w, c i
	var x, y, z, j, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if d == 0 {
		goto c
	}
	e = *I(p.Add(a, u(l1)))
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if d+-1 == b {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 522350, 1441, 114601)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	Fn863(m, l0, 50, 110, f, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
d:
	*I(p.Add(a, v(u(l1))+4)) = 0
	g = e + 1
	*I(p.Add(a, u(l1))) = g + b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4)))
	if o != 0 {
		goto b
	}
	if b != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 522350, 1447, 114601)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	Fn863(m, l0, 50, 271, h, h)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return 0
	}
a:
	return 0
b:
	return 1
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2120, 4))) = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2124, 4)))
	Fn3734(m, t, 522350, 1452)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = Fn3730(m, b, 522350, 1453)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+2124)) = c
	if c != 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+2120)) = 0
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 522350, 1456, 114601)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	Fn863(m, l0, 80, 786691, j, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
f:
	*I(p.Add(a, v(u(l0))+2120)) = b
	if b == 0 {
		goto b
	}
	base.MemoryCopy(m, c, g, b)
	goto b
}
func Fn918(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, c, f, g, j, t, w, k, x, l, y, z, A, C, D i
	var E, n, F, d, o, G, J, K, L, e, N, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	s = *I(p.Add(a, v(u(l1))+12))
	c = *I(p.Add(a, v(u(l1))+4))
	if u(c) < u(r+s) {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2004, 4)))
	g = 16716
	if u(g) < u(f) {
		goto c
	}
	j = g
d:
	if u(c) <= u(j) {
		goto e
	}
b:
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 523650, 465, 81213)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	Fn863(m, l0, 47, 152, k, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
e:
	l = *I(p.Add(a, v(u(l0))+924))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 332, 4)))
	if y != 0 {
		goto f
	}
	z = *I(p.Add(a, v(u(l0))+168))
	A = Fn1493(m, z, c+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 523650, 475, 81213)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	Fn863(m, l0, 80, 524295, n, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 0
c:
	j = f
	goto d
a:
	return 0
f:
	J = *I(p.Add(a, v(u(l))+324))
	if c == J {
		q = 1
		goto h
	}
	Fn2571(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn2573(m, 523650, 489, 81213)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = 0
	Fn863(m, l0, 47, 152, e, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = e
h:
	return q
g:
	*I(p.Add(a, v(u(l0))+596)) = c
	d = *I(p.Add(a, v(u(l0))+924))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 324, 4))) = c
	o = i(*B(p.Add(a, u(l1))))
	*B(p.Add(a, v(u(d))+320)) = b(o)
	*I(p.Add(a, v(u(l0))+600)) = o
	G = i(*H(p.Add(a, v(u(l1))+8)))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 328, 2))) = h(G)
	return 1
}
func Fn953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, l, c, d, n, o, q, e, r, s, t, w, x, y, z, f i
	var A, h, C, D, j, k, E, F, b i
	g = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	d = Fn5657(m, l2, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if -1 < d {
		goto g
	}
	if l4 != 0 {
		b = g
		goto b
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 531317, 1000, 94590)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	Fn863(m, l0, 80, 524295, e, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = e
b:
	m.G0 = c + 16
	return b
g:
	s = Fn3773(m, l1, d, c+12, 3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto h
	}
	w = Fn5657(m, l2, c+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == d {
		goto i
	}
h:
	if l4 != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 531317, 1006, 94590)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
	Fn863(m, l0, 80, 786691, f, f)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		b = f
		goto b
	}
a:
	return 0
d:
	b = 0
	goto b
i:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 116, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 1))))
	if D&8 != 0 {
		goto e
	}
	j = *I(p.Add(a, u(h)))
	if j < 772 {
		goto e
	}
	if l4 != 0 {
		goto c
	}
	if j != 65536 {
		goto c
	}
f:
	b = 1
	goto b
c:
	if l4 != 0 {
		goto j
	}
	k = 4096
k:
	E = Fn719(m, l0, l1, k, l2, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto d
	}
	goto f
e:
	if l4 == 0 {
		goto f
	}
	goto c
j:
	k = 36864
	goto k
}
func Fn1100(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var g, j, c, k, w, f, l, n, a, d, o, q, h, x, r, s i
	var y, z, t i
	if l0 == 0 {
		return 0
	}
	g = *I(p.Add(e, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if 1 <= g {
		goto b
	}
	a = g
	d = 0
a:
	if l1 == 0 {
		goto c
	}
	o = *I(p.Add(e, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*B(p.Add(e, base.MemoryEA(m, v(u(o)), 0, 1))) = b(d)
	q = 1
	h = o + q
	if a < q {
		t = h
		goto d
	}
	if a == 0 {
		goto e
	}
	x = *I(p.Add(e, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, h, x, a)
e:
	r = h + a
	s = r + -1
	y = i(*B(p.Add(e, base.MemoryEA(m, v(u(s)), 0, 1))))
	z = y & (i(255) << (uint(d) % 32))
	*B(p.Add(e, u(s))) = b(z)
	t = r
d:
	*I(p.Add(e, u(l1))) = t
c:
	return a + 1
b:
	j = *I(p.Add(e, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if j&8 != 0 {
		goto f
	}
	c = g
g:
	k = 0
	if 1 <= c {
		goto h
	}
	a = 0
	d = k
	goto a
f:
	a = g
	d = j & 7
	goto a
i:
	if f&1 != 0 {
		a = c
		d = k
		goto a
	}
	l = 2
	if f&l == 0 {
		goto j
	}
	a = c
	d = 1
	goto a
h:
	w = *I(p.Add(e, v(u(l0))+8))
	f = i(*B(p.Add(e, base.MemoryEA(m, v(u(w+c+-1)), 0, 1))))
	if f != 0 {
		goto i
	}
	c = c + -1
	goto g
j:
	if f&4 != 0 {
		a = c
		d = l
		goto a
	}
	if f&8 != 0 {
		a = c
		d = 3
		goto a
	}
	if f&16 != 0 {
		a = c
		d = 4
		goto a
	}
	if f&32 != 0 {
		a = c
		d = 5
		goto a
	}
	if f&64 != 0 {
		goto k
	}
	n = 7
l:
	a = c
	d = n
	goto a
k:
	n = 6
	goto l
}
func Fn1224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, s, b, k, t, w, x, l, y, z, d, A, n, B, C, e i
	var D, E, F, f, G, c i
	var o, g, q, r j
	h = 0
	o = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	*J(p.Add(a, v(u(b))+16)) = o
	*I(p.Add(a, v(u(b))+12)) = h
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k != 0 {
		l = k
		goto f
	}
	t = Fn1219(m, l0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		c = h
		goto b
	}
	x = *I(p.Add(a, u(l0)))
	l = x
f:
	if l2 == 0 {
		r = o
		goto d
	}
	y = Fn1032(m, b+16, b+12, b+28, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto g
	}
	c = 0
b:
	m.G0 = b + 32
	return c
a:
	return 0
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = r
	c = 1
	goto b
g:
	d = *I(p.Add(a, v(u(b))+12))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	n = A & 2
	if n != 0 {
		goto e
	}
	if d == 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn2573(m, 532056, 95, 328310)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 13, 226, e, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = e
	goto b
e:
	g = *J(p.Add(a, v(u(b))+16))
	if n == 0 {
		goto c
	}
	if d != 0 {
		goto c
	}
	if -1 < g {
		goto c
	}
	Fn2571(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn2573(m, 532056, 100, 328310)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 13, 223, f, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = f
	goto b
c:
	if d != 0 {
		goto h
	}
	q = g
i:
	r = q
	goto d
h:
	q = 0 - g
	goto i
}
func Fn1476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, k, L, N, O, l, c, d, n, o, q, r, s, t, w, x i
	var y, z, A, B, C, D, E, e, f, g, h, F, G, H, J, K i
	var P, Q i
	b = base.I32_div_s(l2, i(32))
	k = b + 1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	N = Fn1370(m, l0, k+L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		return 0
	}
	if N != 0 {
		l = *I(p.Add(a, v(u(l1))+4))
		if l == 0 {
			H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(H+b<<2)), 0, 4))) = 0
			J = H
		} else {
			c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
			d = 2
			n = b << (uint(d) % 32)
			o = c + n
			q = l << (uint(d) % 32)
			r = *I(p.Add(a, u(l1)))
			s = -4
			t = *I(p.Add(a, base.MemoryEA(m, v(u(r+q+s)), 0, 4)))
			w = 0
			x = w - l2
			y = 31
			z = x & y
			A = w - z
			B = i(u(A)>>8) | A
			*I(p.Add(a, base.MemoryEA(m, v(u(o+q)), 0, 4))) = i(u(t)>>(uint(x)%32)) & B
			C = *I(p.Add(a, v(u(l1))+4))
			D = C << (uint(d) % 32)
			E = l2 & y
			e = C
			f = c + (D + n) + s
			g = D + r + -8
			h = t
			for {
				if e < 2 {
					break
				}
				F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = i(j(h<<(uint(E)%32)) | j(i(u(F)>>(uint(z)%32))&B))
				G = -4
				e = e + -1
				f = f + G
				g = g + G
				h = F
				continue
				break
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = h << (uint(E) % 32)
			J = c
		}
		if u(l2+31) < 63 {
		} else {
			K = b << 2
			if K == 0 {
			} else {
				base.MemoryFill(m, J, i(0), K)
			}
		}
		P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = P
		Q = *I(p.Add(a, v(u(l1))+4))
		*I(p.Add(a, v(u(l0))+4)) = k + Q
		return 1
	}
	return 0
}
func Fn1747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, b, t, g, w, h, e, x, d, j, y, f, k, l, z, A i
	var n, o, B, C, D, E, q, F, G, r, H, J, K, L, c i
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if t != 0 {
		goto c
	}
	e = 0
d:
	if l3 != 2 {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	j = x
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	f = j
	k = y
g:
	if f == 0 {
		goto h
	}
	l = 0
	z = Fn1280(m, l0, l2, 128)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		c = l
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = e
	if l3 == 1 {
		goto i
	}
	n = 119902
j:
	if l3 == 2 {
		goto k
	}
	o = n
l:
	*I(p.Add(a, v(u(b))+16)) = o
	B = Fn1302(m, l0, 9330836, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B < 1 {
		c = l
		goto b
	}
m:
	q = 0
	F = Fn1601(m, l0, 1026744, f, q, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		c = q
		goto b
	}
	r = 0
	H = Fn1601(m, l0, 1546899, k, r, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 0 {
		c = r
		goto b
	}
	K = Fn3428(m, l0, l1+8, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = base.B2i32(K != 0)
b:
	m.G0 = b + 32
	return c
c:
	g = *I(p.Add(a, v(u(l1))+8))
	if g != 0 {
		goto n
	}
	h = -1
o:
	e = h
	goto d
n:
	w = Fn1358(m, g)
	a = m.M
	h = w
	goto o
e:
	d = 0
	if l3 == d {
		f = d
		k = d
		goto g
	}
	j = d
	goto f
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	D = Fn1302(m, l0, 9330814, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if 1 <= D {
		goto m
	}
	c = 0
	goto b
a:
	return 0
i:
	n = 30503
	goto j
k:
	o = 30488
	goto l
}
func Fn4085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, z, n j
	var o, q, e, f, c, r, A, C, D, s, E, F, g, h, l, G i
	var H, t, k, d, w, K, L, N, x i
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	if y != 0 {
		return -2
	}
	z = *J(p.Add(a, v(u(l0))+48))
	n = z + base.I64_extend_i32_u(l2)
	if !(v(n) <= 2305843009213693952) {
		return -1
	}
	*J(p.Add(a, v(u(l0))+48)) = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 368, 4)))
	if o == 0 {
		g = l1
		h = l2
		goto a
	}
	q = l0 + 64
	e = l1
	f = l2
	c = o
e:
	if c == 0 {
		goto b
	}
	if f == 0 {
		goto b
	}
	r = q + c
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	D = A ^ C
	*B(p.Add(a, u(r))) = b(D)
	s = 1
	e = e + s
	f = f + -1
	c = (c + s) & 15
	goto e
c:
	*I(p.Add(a, v(u(l0))+368)) = x
	return 0
a:
	l = h & -16
	if l == 0 {
		t = g
		k = h
		goto f
	}
	G = *I(p.Add(a, v(u(l0))+356))
	m.T0[G].(func(*base.Module, i, i, i, i))(m, l0+64, l0+96, g, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	t = g + l
	k = h & 15
f:
	if k == 0 {
		goto d
	}
	d = 0
h:
	if k == d {
		goto d
	}
	w = l0 + 64 + d
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+d)), 0, 1))))
	N = K ^ L
	*B(p.Add(a, u(w))) = b(N)
	d = d + 1
	goto h
b:
	if c != 0 {
		x = c
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+360))
	m.T0[E].(func(*base.Module, i, i))(m, q, l0+96)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		g = e
		h = f
		goto a
	}
g:
	return 0
d:
	x = k
	goto c
}
func Fn5410(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, r, e, b, o, s, c, t, w, x, y, z, A, B, q, C i
	var f, D, j, k, l, E, F, G, g, n, H, J, K, L, N, O i
	var P, Q, R, S, T, V, W, X, d i
	_, _, _, _ = K, Q, V, X
	h = 0
	r = m.G0
	e = r - 16
	m.G0 = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = Fn5397(m, l0, 2, l1, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if o < 0 {
		d = h
		goto b
	}
	c = Fn4780(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	x = Fn4027(m, w)
	a = m.M
	if x != 0 {
		goto e
	}
	Fn4778(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = h
b:
	m.G0 = e + 16
	return d
a:
	return 0
c:
	d = c
	goto b
e:
	z = *I(p.Add(a, v(u(b))+4))
	Fn4800(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, v(u(b))+4))
	q = Fn5407(m, B, 2, l1, e+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if q < 0 {
		goto f
	}
	f = 0
g:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if D <= f {
		goto h
	}
	j = *I(p.Add(a, v(u(b))+4))
	k = q + f
	l = 0
	if j == l {
		g = l
		goto d
	}
	if k < 0 {
		g = l
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if E <= k {
		g = 0
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+k<<2)), 0, 4)))
	g = G
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	H = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4))), base.Ui32(i(1))))
	if 0 < H {
		goto i
	}
	J = *I(p.Add(a, v(u(b))+76))
	K = Fn4028(m, J)
	a = m.M
	Fn4796(m, c, 1635)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = 0
	goto b
f:
	W = *I(p.Add(a, v(u(b))+76))
	X = Fn4028(m, W)
	a = m.M
	goto c
h:
	T = *I(p.Add(a, v(u(b))+76))
	V = Fn4028(m, T)
	a = m.M
	goto c
i:
	N = Fn4792(m, c, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto j
	}
	P = *I(p.Add(a, v(u(b))+76))
	Q = Fn4028(m, P)
	a = m.M
	Fn5583(m, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn4796(m, c, 1635)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = 0
	goto b
j:
	f = f + 1
	goto g
}
func Fn6392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, d, g, b, o, q, r, h, s, t, j, w, x, c, y, z i
	var A, k, B, l, C, D, E, n, F, G, e i
	f = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d == 0 {
		e = f
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if g == 0 {
		goto c
	}
	b = Fn4136(m, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		e = f
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if q&1 == 0 {
		goto c
	}
	if b != 0 {
		goto e
	}
	h = 0
f:
	if h != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 520283, 707, 133722)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 57, 209, j, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn1109(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
b:
	return e
d:
	e = 1
	goto b
c:
	c = Fn1070(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 520283, 666, 133232)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 57, 524301, k, k)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		return 0
	}
a:
	return 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = b
	goto d
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	h = r
	goto f
h:
	l = Fn1889(m, l0, c+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l
	if 0 < l {
		goto i
	}
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 520283, 672, 133232)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 57, 524301, n, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn1071(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return 0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 16
	goto d
}
func Fn9366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, r, b, s, O, t, w, P, Q, f, x, R, S, k, y, c i
	var d, l, z, A, T, U, e, V, B, g, W, C, D, E, F, X i
	var G, Y, n, Z, h, H, aa, K, L, ab, ac, j, o, ad, q i
	N = m.G0
	r = 16
	b = N - r
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	*I(p.Add(a, v(u(b))+8)) = l1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, u(b))) = s
	O = *I(p.Add(a, v(u(l0))+20))
	t = O - s
	*I(p.Add(a, v(u(b))+4)) = t
	w = 2
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	Q = m.G0
	f = Q - r
	m.G0 = f
	x = Fn9133(m, P, b, w, f+12)
	a = m.M
	if x == 0 {
		goto d
	}
	R = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(R+28)), 0, 4))) = x
	k = -1
e:
	m.G0 = f + 16
	y = t + l2
	if k == y {
		goto a
	}
	c = k
	d = b
	l = w
	z = y
f:
	if -1 < c {
		goto g
	}
	A = 0
	*I(p.Add(a, v(u(l0))+24)) = A
	*J(p.Add(a, v(u(l0))+16)) = 0
	T = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = T | 32
	if l == 2 {
		q = A
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	q = l2 - U
b:
	m.G0 = b + 16
	return q
a:
	o = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+24)) = o
	*I(p.Add(a, v(u(l0))+20)) = o
	ad = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, v(u(l0))+16)) = o + ad
	q = l2
	goto b
d:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	k = S
	goto e
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	V = base.B2i32(u(e) < u(c))
	if u(e) < u(c) {
		goto h
	}
	B = 0
i:
	g = d + B
	W = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if u(e) < u(c) {
		goto j
	}
	C = 0
k:
	D = c - C
	*I(p.Add(a, u(g))) = W + D
	if u(e) < u(c) {
		goto l
	}
	E = 4
m:
	F = d + E
	X = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, u(F))) = X - D
	G = z - c
	Y = *I(p.Add(a, v(u(l0))+56))
	n = l - V
	Z = m.G0
	h = Z - 16
	m.G0 = h
	H = -1
	if H < n {
		goto n
	}
	aa = m.G1
	K = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(aa+K)), 0, 4))) = K
	j = H
c:
	m.G0 = h + 16
	if G != j {
		c = j
		d = g
		l = n
		z = G
		goto f
	}
	goto a
h:
	B = 8
	goto i
j:
	C = e
	goto k
l:
	E = 12
	goto m
n:
	L = Fn9133(m, Y, g, n, h+12)
	a = m.M
	if L != 0 {
		ab = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(ab+28)), 0, 4))) = L
		j = -1
		goto c
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	j = ac
	goto c
}
func Fn9518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var K, c, o, L, N, f, q, O, r, s, P, Q, g, t, w, x i
	var R, d, y, S, z, T, V, W, X, e, A, C, D, h i
	var E, F, G, Y, Z, aa, k, H, l, n j
	K = m.G0
	c = K - 16
	m.G0 = c
	if l3 != 0 {
		goto c
	}
	n = -1
d:
	x = 0
	R = m.G0
	d = R - 32
	m.G0 = d
	if l0&3 != 0 {
		e = -28
		goto a
	}
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 31, 1))) = b(y)
	if n < 1 {
		goto e
	}
	*J(p.Add(a, v(u(d))+16)) = n
	z = 1
f:
	*B(p.Add(a, v(u(d))+8)) = b(z)
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if T == l1 {
		goto g
	}
	e = -6
a:
	m.G0 = d + 32
	A = x - e
	if e&-17 != -27 {
		goto h
	}
	C = A
i:
	if e != -73 {
		goto j
	}
	D = A
k:
	h = D
b:
	m.G0 = c + 16
	return h
c:
	o = 28
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	if 999999999 < u(L) {
		h = o
		goto b
	}
	N = m.G0
	f = N - 16
	m.G0 = f
	q = Fn9115(m, l2, 1, f+8)
	a = m.M
	if q == 0 {
		goto l
	}
	O = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(O+28)), 0, 4))) = q
	s = -1
m:
	m.G0 = f + 16
	if s != 0 {
		h = o
		goto b
	}
	Z = *J(p.Add(a, u(l3)))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	k = Z - aa
	*J(p.Add(a, u(c))) = k
	P = *I(p.Add(a, v(u(l3))+8))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	g = P - Q
	*I(p.Add(a, v(u(c))+8)) = g
	if -1 < g {
		w = g
		l = k
		goto n
	}
	t = g + 1000000000
	*I(p.Add(a, v(u(c))+8)) = t
	H = k + -1
	*J(p.Add(a, u(c))) = H
	w = t
	l = H
n:
	if 0 <= l {
		goto o
	}
	h = 73
	goto b
l:
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = r
	E = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	F = 1000000000
	G = base.I64_div_u_s(E, F)
	*J(p.Add(a, u(c))) = G
	Y = E - G*F
	*U(p.Add(a, v(u(c))+8)) = u(Y)
	s = r
	goto m
o:
	n = l*1000000000 + base.I64_extend_i32_s(w)
	goto d
p:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	S = 0
	*B(p.Add(a, v(u(d))+16)) = b(S)
	z = y
	goto f
g:
	V = Fn9157(m, l0, l1, d+8, d+31)
	a = m.M
	if V != 0 {
		goto p
	}
	W = i(*B(p.Add(a, v(u(d))+31)))
	if W != 0 {
		goto q
	}
	X = *I(p.Add(a, u(l0)))
	if X == l1 {
		e = -73
		goto a
	}
q:
	e = 0
	goto a
h:
	C = x
	goto i
j:
	D = C
	goto k
}
func Fn9835(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, d, n, o, q, r, e, s, t, w, x, y, z, A, C, D i
	var E, f, F, G, H, J, K, L, N, O, P, Q, R, S, T, U i
	var V, g, W, X, Y, c i
	var h, k j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 132, 4)))
	h = m.T0[o].(func(*base.Module, i) j)(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = m.G1
	e = r + 384
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8964, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 72, 4)))
	if w != 3 {
		goto d
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if x != 1 {
		c = 0
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+16))
	z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 106, 1))) = b(z)
	return 0
b:
	return 0
a:
	return c
d:
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 106, 1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 132, 4)))
	k = m.T0[G].(func(*base.Module, i) j)(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	J = *I(p.Add(a, u(e)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 8964, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 72, 4)))
	if L != 3 {
		goto e
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if N != 1 {
		c = 0
		goto a
	}
	O = *I(p.Add(a, v(u(l0))+16))
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 106, 1))) = b(P)
	return 0
c:
	g = -1
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if W != 1 {
		c = g
		goto a
	}
	X = *I(p.Add(a, v(u(l0))+16))
	Y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(X)), 106, 1))) = b(Y)
	c = g
	goto a
e:
	Q = *I(p.Add(a, v(u(l0))+4))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 106, 1))))
	if S != 0 {
		goto c
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if T != 1 {
		goto f
	}
	U = *I(p.Add(a, v(u(l0))+16))
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(U)), 106, 1))) = b(V)
f:
	if h < k {
		c = -1
		goto a
	}
	return base.B2i32(h != k)
}
func Fn9836(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, d, n, o, q, r, e, s, t, w, x, y, z, A, C, D i
	var E, f, F, G, H, J, K, L, N, O, P, Q, R, S, T, U i
	var V, g, W, X, Y, c i
	var h, k j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 132, 4)))
	h = m.T0[o].(func(*base.Module, i) j)(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = m.G1
	e = r + 384
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8964, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 72, 4)))
	if w != 3 {
		goto d
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if x != 1 {
		c = 0
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+16))
	z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 106, 1))) = b(z)
	return 0
b:
	return 0
a:
	return c
d:
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 106, 1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 132, 4)))
	k = m.T0[G].(func(*base.Module, i) j)(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	J = *I(p.Add(a, u(e)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 8964, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 72, 4)))
	if L != 3 {
		goto e
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if N != 1 {
		c = 0
		goto a
	}
	O = *I(p.Add(a, v(u(l0))+16))
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 106, 1))) = b(P)
	return 0
c:
	g = -1
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if W != 1 {
		c = g
		goto a
	}
	X = *I(p.Add(a, v(u(l0))+16))
	Y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(X)), 106, 1))) = b(Y)
	c = g
	goto a
e:
	Q = *I(p.Add(a, v(u(l0))+4))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 106, 1))))
	if S != 0 {
		goto c
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if T != 1 {
		goto f
	}
	U = *I(p.Add(a, v(u(l0))+16))
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(U)), 106, 1))) = b(V)
f:
	if v(h) < v(k) {
		c = -1
		goto a
	}
	return base.B2i32(h != k)
}
func Fn9949(m *base.Module, l0 int32) int64 {
	a := m.M
	var o, c, g, q, h, r, s, d, t, w, x, y, z, A, k, C i
	var D, E, F, G, H, e, J, l, K i
	var L, N, n, f j
	o = m.G0
	c = o - 784
	m.G0 = c
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(g)
	*I(p.Add(a, v(u(c))+12)) = 766
	*I(p.Add(a, v(u(c))+4)) = g
	*I(p.Add(a, u(c))) = c + 17
	q = m.G1
	h = q + 384
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1752, 4)))
	*I(p.Add(a, v(u(c))+8)) = s
	d = Fn9947(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 132, 4)))
	L = m.T0[x].(func(*base.Module, i) j)(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	e = H
	f = L
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(e)
	J = i(*B(p.Add(a, v(u(c))+16)))
	if J != 1 {
		goto d
	}
	l = 0
	*I(p.Add(a, v(u(c))+12)) = l
	*B(p.Add(a, v(u(c))+16)) = b(l)
	K = *I(p.Add(a, u(c)))
	Fn9058(m, K)
	a = m.M
d:
	m.G0 = c + 784
	return f
c:
	n = 0
	D = *I(p.Add(a, u(h)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8964, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 72, 4)))
	if F != 3 {
		e = 1
		f = n
		goto b
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	e = G
	f = n
	goto b
a:
	z = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if A != 1 {
		goto e
	}
	k = 0
	*I(p.Add(a, v(u(c))+12)) = k
	*B(p.Add(a, v(u(c))+16)) = b(k)
	C = *I(p.Add(a, u(c)))
	Fn9058(m, C)
	a = m.M
e:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	return 0
}
func Fn11063(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, c, o, V, W, X, Y, Z, aa, q, r, s, ab, ac, ad, ae i
	var t, w, l, af, x, n, k, h, g, f, ag, y, ah, ai, aj i
	var d, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay j
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, e, z, A j
	var C, D, E, F, G, K, b, L, N, O, P, Q, R, S, aM, aN j
	var aO, aP j
	T = m.G0
	c = T - 32
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if o == 0 {
		goto d
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if V&W != 0 {
		goto b
	}
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if s != 0 {
		goto e
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	l = ab
	d = 0
f:
	switch l {
	case 0:
		K = d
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
	case 7:
		goto n
	default:
	}
	ag = *I(p.Add(a, v(u(l0))+4))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(ag+l+-8)), 0, 8)))
	z = 56
	A = 65280
	C = 40
	D = 16711680
	E = 24
	F = 4278190080
	G = 8
	K = e<<(uint(z)%64) | e&A<<(uint(C)%64) | (e&D<<(uint(E)%64) | e&F<<(uint(G)%64)) | (j(v(e)>>(uint(G)%64))&F | j(v(e)>>(uint(E)%64))&D | (j(v(e)>>(uint(C)%64))&A | j(v(e)>>(uint(z)%64))))
g:
	b = K
a:
	L = 56
	N = 65280
	O = 40
	P = 16711680
	Q = 24
	R = 4278190080
	S = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = b<<(uint(L)%64) | b&N<<(uint(O)%64) | (b&P<<(uint(Q)%64) | b&R<<(uint(S)%64)) | (j(v(b)>>(uint(S)%64))&R | j(v(b)>>(uint(Q)%64))&P | (j(v(b)>>(uint(O)%64))&N | j(v(b)>>(uint(L)%64))))
	aM = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))))
	*J(p.Add(a, v(u(c))+16)) = aM
	aN = j(*U(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))))
	*J(p.Add(a, v(u(c))+8)) = aN
	y = 8
	ah = *I(p.Add(a, base.MemoryEA(m, 112, 15060140, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 40, 4)))
	m.T0[ai].(func(*base.Module, i, i, i, i, i))(m, 15060140, c+24, y, c+16, c+y)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto o
	}
	aO = *J(p.Add(a, v(u(c))+16))
	*U(p.Add(a, u(l1))) = u(aO)
	aP = *J(p.Add(a, v(u(c))+8))
	*U(p.Add(a, u(l2))) = u(aP)
p:
	m.G0 = c + 32
	return
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = 1
	*I(p.Add(a, u(l1))) = q<<(uint(r)%32) | r ^ q
	goto p
d:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if X != 1 {
		goto q
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if Y == 0 {
		goto c
	}
	goto b
q:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 1690, 1))))
	if aa != 1 {
		goto c
	}
	goto b
e:
	ac = *I(p.Add(a, v(u(l0))+144))
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 2))))
	ae = i(*B(p.Add(a, v(u(l0))+148)))
	t = -1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	l = w
	d = base.I64_extend_i32_u(i(u(ad)>>(uint(ae)%32))&i(j(t<<(uint(s)%32))^j(t))) << (uint(base.I64_extend_i32_u(w<<3)) % 64)
	goto f
n:
	f = *I(p.Add(a, v(u(l0))+4))
	aF = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 5, 1))))
	aG = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6, 1))))
	aH = j(*B(p.Add(a, v(u(f))+4)))
	aI = j(*B(p.Add(a, v(u(f))+3)))
	aJ = j(*B(p.Add(a, v(u(f))+2)))
	aK = j(*B(p.Add(a, v(u(f))+1)))
	aL = j(*B(p.Add(a, u(f))))
	b = aF<<8 | aG | aH<<16 | aI<<24 | aJ<<32 | aK<<40 | aL<<48 | d
	goto a
m:
	g = *I(p.Add(a, v(u(l0))+4))
	az = j(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 1))))
	aA = j(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 5, 1))))
	aB = j(*B(p.Add(a, v(u(g))+3)))
	aC = j(*B(p.Add(a, v(u(g))+2)))
	aD = j(*B(p.Add(a, v(u(g))+1)))
	aE = j(*B(p.Add(a, u(g))))
	b = az<<8 | aA | aB<<16 | aC<<24 | aD<<32 | aE<<40 | d
	goto a
l:
	h = *I(p.Add(a, v(u(l0))+4))
	au = j(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 3, 1))))
	av = j(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 1))))
	aw = j(*B(p.Add(a, v(u(h))+2)))
	ax = j(*B(p.Add(a, v(u(h))+1)))
	ay = j(*B(p.Add(a, u(h))))
	b = au<<8 | av | aw<<16 | ax<<24 | ay<<32 | d
	goto a
k:
	k = *I(p.Add(a, v(u(l0))+4))
	aq = j(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))))
	ar = j(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 3, 1))))
	as = j(*B(p.Add(a, v(u(k))+1)))
	at = j(*B(p.Add(a, u(k))))
	b = aq<<8 | ar | as<<16 | at<<24 | d
	goto a
j:
	n = *I(p.Add(a, v(u(l0))+4))
	an = j(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))))
	ao = j(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 1))))
	ap = j(*B(p.Add(a, u(n))))
	b = an<<8 | ao | ap<<16 | d
	goto a
i:
	x = *I(p.Add(a, v(u(l0))+4))
	al = j(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	am = j(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 1, 1))))
	b = al<<8 | am | d
	goto a
h:
	af = *I(p.Add(a, v(u(l0))+4))
	ak = j(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	b = d | ak
	goto a
o:
	return
}
func Fn12002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, e, o, c, q, h, r, s, t, w, x, f, k, l, g, y i
	var z, A, C, D, E, F, G, H, K, d i
	var L, N j
	n = m.G0
	e = n - 352
	m.G0 = e
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 76, 4)))
	if c != 0 {
		goto e
	}
	h = 0
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 692, 4)))
	L = m.T0[s].(func(*base.Module, i) j)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8))) = 0
	*J(p.Add(a, v(u(l0))+144)) = L
	w = Fn16390(m, l1, 40000, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 1
	if w != 0 {
		d = f
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+128))
	if k == 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(l0))+116))
	g = l
g:
	if g == l+k<<2 {
		goto c
	}
	y = Fn12003(m, l0, l1, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		g = g + 4
		goto g
	}
	d = f
b:
	if c == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 4))) = h
h:
	m.G0 = e + 352
	return d
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 4)))
	*I(p.Add(a, v(u(c))+476)) = 0
	h = q
	goto f
d:
	if D != 0 {
		d = f
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 72, 4)))
	if H == 3 {
		d = f
		goto b
	}
	K = 1
	*B(p.Add(a, v(u(l0))+103)) = b(K)
	d = 0
	goto b
a:
	F = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	if c == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 4))) = h
i:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	return 0
c:
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 660, 4)))
	D = m.T0[C].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn12010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, b, c, d, g, h, x, y, k, z, A, l, B, e, n, o i
	var C, D, E, F, q, r, s, G, H, t, K, L, f i
	var N j
	w = m.G0
	b = w - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, u(l1)))
	if l2&1 == 0 {
		goto d
	}
	g = 1
	h = l0 + c>>(uint(g)%32)
	if c&g == 0 {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+d)), 0, 4)))
	k = y
f:
	z = m.T0[k].(func(*base.Module, i, i) i)(m, h, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if l == 0 {
		goto g
	}
	B = *I(p.Add(a, v(u(l0))+116))
	e = B
	n = l << 2
h:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 300, 4)))
	N = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = N
	E = m.T0[D].(func(*base.Module, i, i, i, i) i)(m, o, b, l2, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto b
	}
	q = n + -4
	if q != 0 {
		e = e + 4
		n = q
		goto h
	}
g:
	if l2&2 != 0 {
		goto i
	}
	f = 0
c:
	m.G0 = b + 16
	return f
b:
	f = 1
	goto c
e:
	k = d
	goto f
a:
	return 0
i:
	r = 1
	s = l0 + c>>(uint(r)%32)
	if c&r == 0 {
		t = d
		goto j
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+d)), 0, 4)))
	t = H
j:
	K = m.T0[t].(func(*base.Module, i, i) i)(m, s, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = K
	goto c
}
func Fn12991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, k, e, l, f, n, o, q, r, s, t, w, x, y, z i
	var A, C i
	var g, D, E, F, G, K j
	c = 0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = c
	*I(p.Add(a, u(l0))) = 9948048
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))) = b(c)
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(a, v(u(l0))+24)) = D
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 8)))
	*J(p.Add(a, v(u(l0))+32)) = E
	d = 52
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2+d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 4))) = k
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 8))) = F
	e = 64
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = l
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = G
	f = 76
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))) = n
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 68, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 8))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 4)))
	*I(p.Add(a, v(u(l0))+80)) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	*I(p.Add(a, v(u(l0))+88)) = q
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 2))) = h(c)
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 98, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 4))) = c
	*B(p.Add(a, v(u(l0))+98)) = b(r)
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 103, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 103, 1))) = b(s)
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(t)
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(w)
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(x)
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 107, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))) = b(y)
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 1))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 109, 2))) = h(c)
	*B(p.Add(a, v(u(l0))+108)) = b(z)
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 111, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 111, 1))) = b(A)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = l0
	*I(p.Add(a, v(u(l0))+20)) = C
	return l0
}
func Fn13009(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var s, b, j, t, w, x, y, e, z, A, B, C, D, E, F, l i
	var G, H, f, g, c, n, h, J, o, K, q, r, L i
	var N d
	s = m.G0
	b = s - 544
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 536, 4))) = l2
	j = l2 - l1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 92, 4)))
	N = m.T0[w].(func(*base.Module, i, i, i, i, i) d)(m, l0, l1, j, b+536, b+540)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 540, 4)))
	if y != 0 {
		goto e
	}
	e = *I(p.Add(a, v(u(b))+536))
	if l2 == e {
		goto b
	}
	z = *I(p.Add(a, v(u(l0))+108))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 104, 4)))
	B = m.T0[A].(func(*base.Module, i, i, i, i) i)(m, l0, e, l2, 2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e+B == l2 {
		goto b
	}
e:
	D = Fn25226(m, b+20, 512, l1, j, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+532)) = D
	F = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(F+384)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1756, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 52, 4)))
	f = 1292
	g = 0
	c = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[0]))), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[1]))), 0, 4)))
	if f < h {
		goto c
	}
	if n+h <= f {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	o = 2
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J+(f-h)<<(uint(o)%32)+g<<(uint(o)%32))), 0, 4)))
	r = K
g:
	*I(p.Add(a, u(b))) = 936065
	*I(p.Add(a, v(u(b))+4)) = b + 20
	Fn25222(m, l, 1, 1292, r, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = b + 544
	return N
a:
	return d(0)
d:
	r = 433701
	goto g
c:
	q = c + 4
	if q != 0 {
		g = n + g
		c = q
		goto f
	}
	goto d
	goto d
}
func Fn13161(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var e, V, W, t, X, o, Y, w, Z, x, aa, y, d, z, A, f i
	var g, k, ab, q, C, D, E, ac, ad, ae, af, F, ag, ah, l, G i
	var ai, K, L, N, aj, O, P i
	var c, Q, R, ak, S, n, r, al, s, T, am, an j
	_ = ac
	e = 0
	c = 0
	V = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	W = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+W)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	t = 15060140
	*I(p.Add(a, v(u(l0))+44)) = t
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = t
	*I(p.Add(a, v(u(l0))+28)) = e
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	X = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(X)
	*H(p.Add(a, v(u(l0))+96)) = h(e)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	o = 1
	*B(p.Add(a, v(u(l0))+76)) = b(o)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(o)
	*J(p.Add(a, v(u(l0))+56)) = c
	Y = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if Y&4096 != 0 {
		w = o
	} else {
		w = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = w
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = Q
	Z = m.G1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(Z+384)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = aa
	*I(p.Add(a, v(u(x))+8)) = l0
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = 0
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = y
	*I(p.Add(a, v(u(l0))+128)) = 9
	*I(p.Add(a, u(l0))) = 9921888
	*B(p.Add(a, v(u(l0))+132)) = b(y)
	*J(p.Add(a, v(u(l0))+120)) = 1
	*I(p.Add(a, v(u(l0))+136)) = l0 + 140
	d = l0 + 120
	if l2 != 0 {
		n = l1
	} else {
		R = 63
		ak = j(v(l1) >> (uint(R) % 64))
		*B(p.Add(a, v(u(l0))+132)) = b(ak)
		S = l1 >> (uint(R) % 64)
		n = l1 ^ S - S
	}
	if base.B2i32(n == 0) == 0 {
		z = 0
		r = n
		for {
			A = z + 1
			al = base.I64_div_u_s(r, j(1000000000))
			if 999999999 < v(r) {
				z = A
				r = al
				continue
			}
			break
			break
		}
		f = A
	} else {
		f = 1
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if f < g {
		k = f
	} else {
		k = g
	}
	*I(p.Add(a, u(d))) = k * 9
	if g == 0 {
	} else {
		ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
		s = n
		q = k<<2 + ab + -4
		C = k
		for {
			T = base.I64_div_u_s(s, j(1000000000))
			am = T*3294967296 + s
			*U(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = u(am)
			D = C + -1
			if D != 0 {
				s = T
				q = q + -4
				C = D
				continue
			}
			break
			break
		}
	}
	if g < f {
		E = 2
	} else {
		E = 0
	}
	ac = Fn28811(m, d, 30, E)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		ae = i(m.ExcTag)
		an = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = V
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9948048
		af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
		if af != 1 {
		} else {
			F = 0
			*I(p.Add(a, v(u(l0))+36)) = F
			*B(p.Add(a, v(u(l0))+40)) = b(F)
			ag = *I(p.Add(a, v(u(l0))+24))
			Fn9058(m, ag)
			a = m.M
			*J(p.Add(a, v(u(l0))+24)) = 0
		}
		{
			m.ExcTag = u(ae)
			m.ExcVals[0] = v(an)
			m.ExcPending = 1
		}
		return 0
	}
	ah = 246
	*B(p.Add(a, v(u(l0))+98)) = b(ah)
	l = 1
	*B(p.Add(a, v(u(l0))+103)) = b(l)
	G = *I(p.Add(a, v(u(l0))+124))
	*B(p.Add(a, v(u(l0))+104)) = b(G)
	ai = *I(p.Add(a, v(u(l0))+120))
	K = G & 255
	L = ai + K
	N = 0
	aj = i(*B(p.Add(a, v(u(l0))+107)))
	O = L + base.B2i32(K != N) + base.B2i32(L != N)&(aj^l)
	if u(l) < u(O) {
		P = O
	} else {
		P = l
	}
	*I(p.Add(a, v(u(l0))+80)) = P
	return l0
}
func Fn13344(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, c, g, t, d, w, x, y, z, A, C, D, E, F, G, H i
	var K, h, L, o, k, N, O, e, f, P, q, l, Q, n i
	var r j
	_ = A
	s = m.G0
	c = s - 32
	m.G0 = c
	g = 1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 103, 1))))
	if w != g {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1012, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = x
	r = 4294967668
	*J(p.Add(a, v(u(c))+16)) = r
	y = *I(p.Add(a, u(d)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 300, 4)))
	*J(p.Add(a, v(u(c))+8)) = r
	A = m.T0[z].(func(*base.Module, i, i, i, i) i)(m, d, c+8, 2, c+24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	H = Fn13245(m, l0, l1, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		n = g
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+144))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 472, 1))))
	if L != 0 {
		goto f
	}
	o = h
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 524, 4)))
	if k == 0 {
		goto h
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 472, 1))))
	if N != 1 {
		o = k
		goto g
	}
f:
	O = 1
	*B(p.Add(a, v(u(l0))+105)) = b(O)
	e = h
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 4)))
	if f != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4))) = e
h:
	n = 0
b:
	m.G0 = c + 32
	return n
d:
	D = *I(p.Add(a, u(d)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 44, 4)))
	F = m.T0[E].(func(*base.Module, i, i, i) i)(m, d, l1, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		n = g
		goto b
	}
	goto e
a:
	return 0
i:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 472, 1))))
	if P != 1 {
		e = f
		goto c
	}
	q = f
j:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 472, 1))))
	if Q != 0 {
		q = l
		goto j
	}
	e = l
	goto c
}
func Fn13380(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, d, e, f, r, s, t, w, x, y, g, z, A, B, C i
	var h, D, E, F, G, H, J, K, L, j, k, N, O, P, l, Q i
	var R, S, T, n, o, U, c i
	q = m.G0
	b = q - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	if d == -1 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4)))
	if e == 0 {
		j = d
		goto d
	}
	f = *I(p.Add(a, v(u(l0))+232))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 196, 4)))
	g = *I(p.Add(a, v(u(l0))+232))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+140))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 204, 4)))
	F = Fn9478(m, h)
	a = m.M
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	H = *I(p.Add(a, v(u(l0))+236))
	J = Fn15186(m, l1, e, y, E, h, F, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		c = 1
		goto b
	}
	L = *I(p.Add(a, v(u(l0))+228))
	j = L
d:
	k = *I(p.Add(a, v(u(l0))+232))
	N = *I(p.Add(a, v(u(l0))+216))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	l = m.T0[P].(func(*base.Module, i, i, i) i)(m, k, N, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+156)) = l
	Fn13124(m, l0, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = 0
b:
	m.G0 = b + 16
	return c
c:
	S = *I(p.Add(a, v(u(l0))+216))
	T = *I(p.Add(a, v(u(l0))+140))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = T
	n = 1
	if S == n {
		goto e
	}
	o = 963669
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = o
	Fn52178(m, 1054, 0, b)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		c = n
		goto b
	}
a:
	return 0
e:
	o = 764914
	goto f
}
func Fn14588(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn14594(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn14592(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn14992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, b, q, f, r, s, g, t, w, x, h, d, y, z, A, C i
	var D, k, l, E, F, G, H, K, e, c, L, N, O, P i
	var n j
	_, _ = s, L
	o = m.G0
	b = o - 16
	m.G0 = b
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = n
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if q&15 != 0 {
		goto d
	}
	f = 0
	r = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if r == f {
		goto e
	}
d:
	s = Fn9547(m, l0, 0)
	a = m.M
e:
	g = l0 + 28
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	m.T0[w].(func(*base.Module, i, i, i, i, i, i, i, i))(m, l1, g, l0, l4, b, 87864, 512374, 1817)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if h != 0 {
		c = h
		goto a
	}
	d = 0
f:
	y = *I(p.Add(a, u(l1)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if A != 0 {
		goto c
	}
	if d == 73 {
		goto c
	}
	if d == 218 {
		goto c
	}
	D = Fn9520(m, g, l0, l2)
	a = m.M
	k = *I(p.Add(a, v(u(l0))+80))
	if k == 0 {
		d = D
		goto f
	}
	c = k
a:
	L = Fn9550(m, l0)
	a = m.M
	N = *I(p.Add(a, u(l1)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	m.T0[O].(func(*base.Module, i, i, i, i, i))(m, l1, b, 87864, 512374, 1846)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		m.G0 = b + 16
		return c
	}
b:
	return 0
c:
	l = *I(p.Add(a, v(u(l0))+80))
	if l != 0 {
		c = l
		goto a
	}
	E = *I(p.Add(a, u(l1)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G == 0 {
		goto g
	}
	e = 4
h:
	*I(p.Add(a, v(u(l0))+80)) = e
	c = e
	goto a
g:
	if l3 == 0 {
		K = *I(p.Add(a, v(u(l0))+80))
		c = K
		goto a
	}
	e = 3
	goto h
}
func Fn15138(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn15185(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn15183(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn15757(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, n, d, o, q, r, b, h, j, e, k, s, t, f, w, x i
	var y, c, z, A, B, C, D, E, l i
	_ = A
	g = m.G0
	if l1 == 0 {
		goto b
	}
	if l2 == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = *I(p.Add(a, v(u(l1))+4))
	if u(n-d) < 24 {
		goto d
	}
	*I(p.Add(a, v(u(l1))+4)) = d + 24
	b = d
e:
	if b == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l1
	*I(p.Add(a, v(u(b))+12)) = 0
	*J(p.Add(a, v(u(b))+4)) = 0
	*I(p.Add(a, u(b))) = 9970792
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4))) = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if h == j {
		goto c
	}
	e = h
g:
	k = *I(p.Add(a, v(u(l0))+228))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = *I(p.Add(a, v(u(l1))+8))
	f = *I(p.Add(a, v(u(l1))+4))
	if u(t-f) < 24 {
		goto h
	}
	*I(p.Add(a, v(u(l1))+4)) = f + 24
	c = f
i:
	if c == 0 {
		goto j
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	A = Fn16094(m, c, l1, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
j:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 28, 4)))
	m.T0[D].(func(*base.Module, i, i))(m, k, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = e + 4
	if l != j {
		e = l
		goto g
	}
c:
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4))) = l2
	goto c
d:
	o = Fn52150(m, l1, 24)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = o
		goto e
	}
	m.ExcPending = 0
	m.G0 = g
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
	return
h:
	w = Fn52150(m, l1, 24)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		c = w
		goto i
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15857(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, c, b, o, q, e, r, f, s, h, t, d, w, g, x, k i
	var y, z, A, l, C, D, E, F, G, H, J, K, L, N, O, P i
	var Q, R, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af i
	var ag, ah j
	_, _ = w, y
	n = m.G0
	c = n - 64
	m.G0 = c
	b = Fn15511(m, c+20, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	Fn15515(m, c+8, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	e = Fn15858(m, l0, c+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if e == 0 {
		goto e
	}
	if f == 0 {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if s != 0 {
		goto g
	}
f:
	h = 0
	t = m.G0
	d = t - 16
	m.G0 = d
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn15940(m, d+4, l0, e)
	a = m.M
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(d))+4)) = h
	if g == h {
		goto h
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	if x != 1 {
		goto i
	}
	Fn15922(m, g+8)
	a = m.M
i:
	Fn9058(m, g)
	a = m.M
h:
	m.G0 = d + 16
a:
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < U {
		goto j
	}
	V = *I(p.Add(a, v(u(c))+8))
	W = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, V, W&2147483647)
	a = m.M
j:
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < X {
		goto k
	}
	Y = *I(p.Add(a, v(u(b))+24))
	Z = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
k:
	aa = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < aa {
		goto l
	}
	ab = *I(p.Add(a, v(u(b))+12))
	ac = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
l:
	ad = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < ad {
		goto m
	}
	ae = *I(p.Add(a, u(b)))
	af = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, ae, af&2147483647)
	a = m.M
m:
	m.G0 = c + 64
	return
c:
	H = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < J {
		goto n
	}
	K = *I(p.Add(a, v(u(b))+24))
	L = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, K, L&2147483647)
	a = m.M
n:
	N = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < N {
		goto o
	}
	O = *I(p.Add(a, v(u(b))+12))
	P = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, O, P&2147483647)
	a = m.M
o:
	Q = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < Q {
		goto p
	}
	R = *I(p.Add(a, u(b)))
	T = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, R, T&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
d:
	return
b:
	D = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < E {
		goto q
	}
	F = *I(p.Add(a, v(u(c))+8))
	G = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, F, G&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto c
e:
	if f == 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if A == 0 {
		goto a
	}
	l = c + 8
	Fn15860(m, c+56, l0, l, l, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
g:
	k = e + 20
	if k == l2 {
		goto a
	}
	y = Fn15676(m, k, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn15944(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn15947(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn15945(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn16319(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, c, q, r, e, d, g, h, k, s, t, w, x, l, y i
	var z, A, f, C, D, E, F, G, H, J, K, L i
	var N j
	n = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(n)
	*I(p.Add(a, v(u(c))+4)) = 1
	*I(p.Add(a, u(c))) = l0
	q = Fn15792(m, c, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto d
	}
	f = 1
b:
	C = i(*B(p.Add(a, v(u(c))+8)))
	if C != 1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 9969724
	D = *I(p.Add(a, u(c)))
	Fn15035(m, D+776, c+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto f
	}
e:
	m.G0 = c + 16
	return f
a:
	G = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	if H != 1 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 9969724
	J = *I(p.Add(a, u(c)))
	Fn15035(m, J+776, c+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto h
	}
g:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
i:
	return 0
d:
	e = 17823792
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = 0
	h = base.B2i32(d != g)
	if d == g {
		f = h
		goto b
	}
	k = d + 8
	s = Fn15171(m, 17823804, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		e = d
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 19, 1))))
	if x < 0 {
		goto j
	}
	l = k
k:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	z = m.T0[y].(func(*base.Module, i, i) i)(m, l1, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		e = d
		goto c
	}
	f = h
	goto b
j:
	l = w
	goto k
f:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16588(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn16585(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn16586(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn16709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, A, C, q, o, g, r, s, t, E, w, e, h, F, G, l i
	var H, x, y, f, k, K, L, n, N, z i
	var O, P, Q, R j
	var S d
	c = Fn16665(m, l0, l1, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9978952
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 211, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 211, 1))) = b(C)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 212, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 4))) = q
	o = 0
	for {
		g = l0 + o
		r = g + 244
		s = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = s
		*I(p.Add(a, base.MemoryEA(m, v(u(g+240)), 0, 4))) = r
		*I(p.Add(a, base.MemoryEA(m, v(u(g+232)), 0, 4))) = 9
		*B(p.Add(a, base.MemoryEA(m, v(u(g+236)), 0, 1))) = b(s)
		*J(p.Add(a, base.MemoryEA(m, v(u(g+224)), 0, 8))) = 1
		t = o + 56
		if t != 112 {
			o = t
			continue
		}
		break
		break
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 336, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 336, 4))) = E
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 344, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 344, 8))) = O
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 352, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 352, 8))) = P
	if q != 4 {
		S = *D(p.Add(a, v(u(l2))+216))
		*D(p.Add(a, v(u(c))+216)) = S
	} else {
		w = 224
		e = c + w
		h = l2 + w
		if e == h {
		} else {
			Q = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = Q
			F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = F
			G = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(G)
			l = 20
			for {
				H = *I(p.Add(a, base.MemoryEA(m, v(u(h+l)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(e+l)), 0, 4))) = H
				x = l + 4
				if x != 56 {
					l = x
					continue
				}
				break
				break
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = c + 244
		}
		y = 280
		f = c + y
		k = l2 + y
		if f == k {
		} else {
			R = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = R
			K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = K
			L = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(L)
			n = 20
			for {
				N = *I(p.Add(a, base.MemoryEA(m, v(u(k+n)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(f+n)), 0, 4))) = N
				z = n + 4
				if z != 56 {
					n = z
					continue
				}
				break
				break
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = c + 300
		}
	}
	return c
}
func Fn18593(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, g, l, x, y, z, A, C, h, D, e, n, o, f, q i
	var E, F, G, r, k, s, H, c, J, K, d, L, N, O, P, Q i
	var R, T, U, V, W, X, Y, Z, aa, ab, t i
	var ac, ad j
	w = m.G0
	b = w - 32
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1024, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if x != 1 {
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 524, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 156, 1))))
	if z&1 == 0 {
		goto a
	}
g:
	t = 0
h:
	m.G0 = b + 32
	return t
a:
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18385280, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = Fn11138(m, b+20, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = Fn11138(m, b+8, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	P = m.T0[O].(func(*base.Module, i, i, i) i)(m, s, c, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto i
	}
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < Y {
		goto j
	}
	Z = *I(p.Add(a, u(d)))
	Fn9058(m, Z)
	a = m.M
j:
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aa {
		goto k
	}
	ab = *I(p.Add(a, u(c)))
	Fn9058(m, ab)
	a = m.M
k:
	t = P ^ 1
	goto h
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = 0
	D = m.G0
	e = D - 400
	m.G0 = e
	n = Fn23934(m, g, A, C, e)
	a = m.M
	o = *I(p.Add(a, v(u(g))+52))
	if o == h {
		k = h
		goto d
	}
	f = o
l:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 192, 4)))
	if E != n {
		goto e
	}
	F = *I(p.Add(a, v(u(q))+188))
	G = Fn9463(m, F, e, n)
	a = m.M
	if G != 0 {
		goto e
	}
	k = f
d:
	m.G0 = e + 400
	if k != 0 {
		goto g
	}
	goto a
m:
	k = h
	goto d
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if r != 0 {
		f = r
		goto l
	}
	goto m
b:
	return 0
c:
	V = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < W {
		goto n
	}
	X = *I(p.Add(a, u(c)))
	Fn9058(m, X)
	a = m.M
n:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto b
i:
	R = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < T {
		goto o
	}
	U = *I(p.Add(a, u(d)))
	Fn9058(m, U)
	a = m.M
o:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto c
}
func Fn18607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, b, s, t, d, k, w, e, l, x, f, n, y, g i
	var h, j, z, A, C, o i
	_ = A
	q = m.G0
	c = q - 16
	m.G0 = c
	if 1435 < l2 {
		goto d
	}
	if l2 == 1205 {
		goto a
	}
	if l2 == 1213 {
		goto a
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 1356
b:
	o = *I(p.Add(a, v(u(l0))+12))
	m.G0 = c + 16
	return base.B2i32(o == 1449) | base.B2i32(o == 1356)
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 1449
	goto b
a:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if r != 1 {
		goto b
	}
	b = Fn9626(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = 0
	k = Fn64572(m, t, 1, d, d)
	a = m.M
	if k == d {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = 1
g:
	w = *I(p.Add(a, u(b)))
	e = 0
	l = Fn64572(m, w, 65536, e, e)
	a = m.M
	if l == e {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = 1
h:
	x = *I(p.Add(a, u(b)))
	f = 0
	n = Fn64572(m, x, 2, f, f)
	a = m.M
	if n == f {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = 13140
i:
	y = *I(p.Add(a, u(b)))
	g = 0
	h = Fn64572(m, y, 524288, g, g)
	a = m.M
	if h == g {
		goto j
	}
	if l5 != 0 {
		goto k
	}
	j = 9359917
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = j
	z = Fn9478(m, j)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = z
j:
	A = Fn9629(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	goto b
d:
	if l2 == 1449 {
		goto f
	}
	if l2 != 1436 {
		goto e
	}
	goto a
c:
	return 0
k:
	j = l5
	goto l
}
func Fn18747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, b, B, C, l, D, E, g, F, G, n, c, o, H, K, q i
	var d, L, N, O, P, Q, h, r, R, T, s, U, V, k, W, X i
	var Y, t, Z, f, w, aa, x, y, ab, z, e, ac, ad, ae, af, ag i
	var ah j
	_ = aa
	A = m.G0
	b = A - 32
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	*I(p.Add(a, v(u(b))+12)) = b + 16
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B+-148)), 0, 4)))
	l = l2 + C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 112, 4)))
	g = m.T0[E].(func(*base.Module, i) i)(m, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	n = *I(p.Add(a, u(g)))
	c = n
	o = n
b:
	if o != G {
		goto c
	}
	H = Fn18748(m, l0, l1, b+12, 0, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = b + 12
	d = *I(p.Add(a, v(u(b))+16))
	if d == 0 {
		goto d
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn18749(m, q, L)
	a = m.M
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn18749(m, q, N)
	a = m.M
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 27, 1))))
	if -1 < O {
		goto e
	}
	P = *I(p.Add(a, v(u(d))+16))
	Q = *I(p.Add(a, v(u(d))+24))
	Fn9018(m, P, Q&2147483647)
	a = m.M
e:
	Fn9058(m, d)
	a = m.M
d:
	m.G0 = b + 32
	return H
a:
	ab = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = b + 12
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if e == 0 {
		goto f
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn18749(m, z, ac)
	a = m.M
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn18749(m, z, ad)
	a = m.M
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 27, 1))))
	if -1 < ae {
		goto g
	}
	af = *I(p.Add(a, v(u(e))+16))
	ag = *I(p.Add(a, v(u(e))+24))
	Fn9018(m, af, ag&2147483647)
	a = m.M
g:
	Fn9058(m, e)
	a = m.M
f:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	return 0
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if h != 0 {
		goto h
	}
	r = 0
i:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R+-48)), 0, 4)))
	s = r + T
	U = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 20, 4)))
	k = m.T0[V].(func(*base.Module, i) i)(m, s)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if Y < 0 {
		goto j
	}
	t = k
k:
	*I(p.Add(a, v(u(b))+8)) = t
	Fn18750(m, b+24, b+12, b+8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(g))+4))
	w = c + 4
	aa = base.B2i32(c == f)
	if c == f {
		goto l
	}
	x = w
m:
	if c == f {
		goto n
	}
	y = w
o:
	c = y
	o = x
	goto b
h:
	r = h + 32
	goto i
j:
	t = X
	goto k
l:
	x = f
	goto m
n:
	y = c
	goto o
}
func Fn19277(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn19280(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn19278(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn19420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, e, w, l, n, o, x, y, g, z, c, A, C, D, E, h i
	var F, d, G, H, K, L, f, N, O, P, q, r, Q, R, S, T i
	var k i
	var s j
	t = m.G0
	e = t - 32
	m.G0 = e
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	n = *I(p.Add(a, v(u(l3))+24))
	if l == n {
		goto b
	}
	if u(l-n) < 2 {
		goto d
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = w
	o = 0
	Fn52178(m, 1582, o, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = o
c:
	m.G0 = e + 32
	return k
d:
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = s
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = Fn9693(m, 128, y, 9685386)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	c = Fn12992(m, g, e+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = base.I64_extend_i32_u(i(10))
	*I(p.Add(a, u(c))) = 9948728
	A = 8
	*B(p.Add(a, v(u(c))+98)) = b(A)
	*I(p.Add(a, v(u(c))+80)) = 2
	C = i(*B(p.Add(a, v(u(c))+107)))
	if C != 0 {
		goto f
	}
	*I(p.Add(a, v(u(c))+80)) = 3
f:
	D = 1
	*B(p.Add(a, v(u(c))+103)) = b(D)
e:
	E = *I(p.Add(a, v(u(l1))+12))
	h = Fn9693(m, 128, E, 9685386)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if h == 0 {
		goto g
	}
	d = Fn12992(m, h, e+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 8))) = base.I64_extend_i32_u(i(2))
	*I(p.Add(a, u(d))) = 9948728
	G = 8
	*B(p.Add(a, v(u(d))+98)) = b(G)
	*I(p.Add(a, v(u(d))+80)) = 1
	H = i(*B(p.Add(a, v(u(d))+107)))
	if H != 0 {
		goto h
	}
	*I(p.Add(a, v(u(d))+80)) = 2
h:
	K = 1
	*B(p.Add(a, v(u(d))+103)) = b(K)
g:
	L = *I(p.Add(a, v(u(l1))+12))
	f = Fn9693(m, 160, L, 9685386)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if f == 0 {
		k = f
		goto c
	}
	O = *I(p.Add(a, v(u(l3))+20))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	q = 2
	r = *I(p.Add(a, v(u(l3))+24))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(O+P<<(uint(q)%32)+i(u(r)>>6)&67108860)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+r&255<<(uint(q)%32))), 0, 4)))
	S = Fn19406(m, f, e+16, R, g, h)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = 10074836
		k = f
		goto c
	}
a:
	return 0
}
func Fn19512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, d, E, F, G, o, H, K, e, L, N, O, f, q, k, r i
	var s, P, t, Q, l, w, R, S, c, x, T, y, g, z, n i
	var h, V, A, C j
	D = m.G0
	d = D - 32
	m.G0 = d
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	G = *I(p.Add(a, v(u(l3))+24))
	if F-G == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = E
	o = 0
	Fn52178(m, 1582, o, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = o
b:
	m.G0 = d + 32
	return n
d:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 200, K, 9685386)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if e == 0 {
		n = e
		goto b
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = h
	N = *I(p.Add(a, v(u(l3))+20))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	f = 2
	q = N + O<<(uint(f)%32)
	k = *I(p.Add(a, v(u(l3))+24))
	r = 6
	s = 67108860
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(u(k)>>(uint(r)%32))&s)), 0, 4)))
	t = 255
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+k&t<<(uint(f)%32))), 0, 4)))
	l = 1
	w = k + l
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(u(w)>>(uint(r)%32))&s)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+w&t<<(uint(f)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = h
	*I(p.Add(a, v(u(c))+136)) = l
	*B(p.Add(a, v(u(c))+132)) = b(l)
	*I(p.Add(a, v(u(c))+128)) = f
	x = 0
	*I(p.Add(a, v(u(c))+112)) = x
	*I(p.Add(a, v(u(c))+124)) = S
	*I(p.Add(a, v(u(c))+120)) = Q
	T = 8
	*B(p.Add(a, v(u(c))+98)) = b(T)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(x)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = h
	V = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	A = V * 21
	if base.I32_wrap_i64(j(v(A)>>32)) != 0 {
		goto e
	}
	y = base.I32_wrap_i64(A)
f:
	*I(p.Add(a, v(u(c))+80)) = y
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 1))) = b(g)
	*I(p.Add(a, v(u(c))+192)) = g
	z = 15060140
	*I(p.Add(a, v(u(c))+188)) = z
	C = 0
	*J(p.Add(a, v(u(c))+180)) = C
	*B(p.Add(a, v(u(c))+176)) = b(g)
	*I(p.Add(a, v(u(c))+172)) = g
	*I(p.Add(a, v(u(c))+168)) = z
	*J(p.Add(a, v(u(c))+160)) = C
	*I(p.Add(a, u(c))) = 10203712
	n = e
	goto b
a:
	return 0
e:
	y = -1
	goto f
}
func Fn19536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, d, E, F, G, o, H, K, e, L, N, O, f, q, k, r i
	var s, P, t, Q, l, w, R, S, c, x, T, y, g, z, n i
	var h, V, A, C j
	D = m.G0
	d = D - 32
	m.G0 = d
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	G = *I(p.Add(a, v(u(l3))+24))
	if F-G == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = E
	o = 0
	Fn52178(m, 1582, o, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = o
b:
	m.G0 = d + 32
	return n
d:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 200, K, 9685386)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if e == 0 {
		n = e
		goto b
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = h
	N = *I(p.Add(a, v(u(l3))+20))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	f = 2
	q = N + O<<(uint(f)%32)
	k = *I(p.Add(a, v(u(l3))+24))
	r = 6
	s = 67108860
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(u(k)>>(uint(r)%32))&s)), 0, 4)))
	t = 255
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+k&t<<(uint(f)%32))), 0, 4)))
	l = 1
	w = k + l
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(u(w)>>(uint(r)%32))&s)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+w&t<<(uint(f)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = h
	*I(p.Add(a, v(u(c))+136)) = l
	*B(p.Add(a, v(u(c))+132)) = b(l)
	*I(p.Add(a, v(u(c))+128)) = f
	x = 0
	*I(p.Add(a, v(u(c))+112)) = x
	*I(p.Add(a, v(u(c))+124)) = S
	*I(p.Add(a, v(u(c))+120)) = Q
	T = 8
	*B(p.Add(a, v(u(c))+98)) = b(T)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(x)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = h
	V = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	A = V * 21
	if base.I32_wrap_i64(j(v(A)>>32)) != 0 {
		goto e
	}
	y = base.I32_wrap_i64(A)
f:
	*I(p.Add(a, v(u(c))+80)) = y
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 1))) = b(g)
	*I(p.Add(a, v(u(c))+192)) = g
	z = 15060140
	*I(p.Add(a, v(u(c))+188)) = z
	C = 0
	*J(p.Add(a, v(u(c))+180)) = C
	*B(p.Add(a, v(u(c))+176)) = b(g)
	*I(p.Add(a, v(u(c))+172)) = g
	*I(p.Add(a, v(u(c))+168)) = z
	*J(p.Add(a, v(u(c))+160)) = C
	*I(p.Add(a, u(c))) = 10130296
	n = e
	goto b
a:
	return 0
e:
	y = -1
	goto f
}
func Fn19968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, c, y, z, A, q, C, D, f, E, F, G, d, h, g, k i
	var l, H, n, K, r, L, N, s, O, P, e, Q, t, o i
	var w j
	x = m.G0
	c = x - 32
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	A = *I(p.Add(a, v(u(l3))+24))
	if z-A == 3 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = y
	q = 0
	Fn52178(m, 1582, q, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = q
b:
	m.G0 = c + 32
	return o
d:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	f = Fn9693(m, 184, D, 9685386)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if f == 0 {
		o = f
		goto b
	}
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = w
	F = *I(p.Add(a, v(u(l3))+20))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	d = 2
	h = F + G<<(uint(d)%32)
	g = *I(p.Add(a, v(u(l3))+24))
	k = 6
	l = 67108860
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(g)>>(uint(k)%32))&l)), 0, 4)))
	n = 255
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H+g&n<<(uint(d)%32))), 0, 4)))
	r = g + 1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(r)>>(uint(k)%32))&l)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+r&n<<(uint(d)%32))), 0, 4)))
	s = g + d
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(s)>>(uint(k)%32))&l)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+s&n<<(uint(d)%32))), 0, 4)))
	e = Fn19406(m, f, c+16, K, N, P)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		t = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 176, 1))) = b(t)
		*I(p.Add(a, v(u(e))+172)) = t
		*I(p.Add(a, v(u(e))+168)) = 15060140
		*J(p.Add(a, v(u(e))+160)) = 0
		*I(p.Add(a, u(e))) = 10060892
		o = f
		goto b
	}
a:
	return 0
}
func Fn20209(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, n, o, z, c, d, A, g, q, r, s, t, e, B, C, h i
	var f, w, D, E, x, y, k, l, F, G i
	var H, K j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(b) {
		goto c
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = H
	o = 8
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 4))) = z
	l = b + 12
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn20210(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = *I(p.Add(a, u(l0)))
	d = b - c
	A = base.I32_div_s(d, i(12))
	g = A + 1
	if 357913942 <= u(g) {
		goto e
	}
	q = n - c
	r = base.I32_div_s(q, i(12))
	s = r << 1
	if u(g) < u(s) {
		goto f
	}
	t = g
g:
	if u(r) < 178956970 {
		goto h
	}
	e = 357913941
i:
	if e != 0 {
		goto j
	}
	h = 0
k:
	f = h + d
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = K
	w = 8
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1+w)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+w)), 0, 4))) = D
	E = base.I32_div_s(d, i(-12))
	x = f + E*12
	if d == 0 {
		goto l
	}
	base.MemoryCopy(m, x, c, d)
l:
	y = 12
	*I(p.Add(a, v(u(l0))+8)) = h + e*y
	k = f + y
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = x
	if c == 0 {
		l = k
		goto b
	}
	Fn9018(m, c, q)
	a = m.M
	l = k
	goto b
j:
	if 357913942 <= u(e) {
		goto d
	}
	B = Fn9012(m, e*12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = B
	goto k
f:
	t = s
	goto g
h:
	e = t
	goto i
a:
	return
}
func Fn20785(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, y, z, A, h, e, c, k, l, d, n, B, o, C, D i
	var E, F, f, G, q, r, s, H, t, K, w, g i
	var L, N, O, P, Q j
	x = m.G0
	b = x - 16
	m.G0 = b
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	z = Fn16390(m, y, 20000, b+15)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		g = 1
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 136, 8)))
	*J(p.Add(a, v(u(h))+136)) = L | 128
	e = *I(p.Add(a, v(u(l1))+4))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1024, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 6384, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 8)))
	*J(p.Add(a, v(u(d))+128)) = 0
	n = d + 136
	B = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, u(n))) = d + 132
	o = b + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = B
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = N
	C = *I(p.Add(a, v(u(l1))+12))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 148, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 152, 4)))
	f = Fn25499(m, C, e, D, 1, E, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f != 0 {
		g = f
		goto b
	}
	q = *I(p.Add(a, v(u(l1))+48))
	r = *I(p.Add(a, v(u(c))+68))
	O = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 132, 8))) = O
	s = 136
	H = *I(p.Add(a, base.MemoryEA(m, v(u(r+s)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+140)), 0, 4))) = H
	t = *I(p.Add(a, v(u(c))+68))
	P = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 128, 8))) = P
	K = *I(p.Add(a, u(o)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t+s)), 0, 4))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 0
	*I(p.Add(a, v(u(c))+12)) = k
	w = *I(p.Add(a, v(u(l1))+48))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 112, 8)))
	*J(p.Add(a, v(u(w))+112)) = Q | 4
	g = f
b:
	m.G0 = b + 16
	return g
a:
	return 0
}
func Fn22226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, g, s, h, t, w, x, k, y, z, l, A, C, D, E, F i
	var G, H, K, L, N, O, d, n, o, P, e, f, Q, q, r i
	var R, S, T, U, V, W, X j
	_ = D
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 136, 4)))
	h = i(u(s+31)>>3) & 536870908
	if h == 0 {
		goto b
	}
	t = *I(p.Add(a, v(u(g))+132))
	base.MemoryFill(m, t, i(0), h)
b:
	w = *I(p.Add(a, v(u(l0))+12))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 132, 4)))
	k = x + i(u(l3)>>3)
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	z = i(j(y) | j(i(1)<<(uint(l3&7)%32)))
	*B(p.Add(a, u(k))) = b(z)
	l = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 252, 4)))
	D = m.T0[C].(func(*base.Module, i, i) i)(m, l, 150)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	R = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8))) = R
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4))) = F
	S = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, u(l1))) = S
	T = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(l1))+8)) = T
	U = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(l1))+16)) = U
	V = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, v(u(l1))+32)) = V
	W = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8))) = X
	G = *I(p.Add(a, v(u(l0))+4))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 19, 1))))
	if H&1 == 0 {
		goto c
	}
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 128, 4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, l0, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = N
c:
	d = *I(p.Add(a, v(u(l0))+12))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
	if u(o) < u(n) {
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 4)))
	e = n
	f = P
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = Q
	q = 4
	r = e + q
	if u(r) <= u(o) {
		e = r
		f = f + q
		goto e
	}
d:
	return
a:
	return
}
func Fn22735(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn22738(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn22736(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn22796(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, k, l, n, o, q, h, r, e, s, t, w, c, x, y, d i
	var z, f, A, C, D, b, E, F, G i
	var H, K j
	g = m.G0
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))))
	if k != 0 {
		goto c
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	K = *J(p.Add(a, v(u(l0))+96))
	if v(K) <= v(H) {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+64))
	if l == 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+92))
	o = *I(p.Add(a, v(u(l0))+56))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if u(n) <= u(q) {
		goto a
	}
	h = l0 + 12
	r = *I(p.Add(a, v(u(l0))+20))
	e = *I(p.Add(a, v(u(l0))+16))
	if u(r-e) < 8 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+16)) = e + 8
	c = e
e:
	if c == 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+84))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = x
	y = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, u(c))) = y
	d = *I(p.Add(a, v(u(l0))+56))
	z = *I(p.Add(a, v(u(l0))+20))
	f = *I(p.Add(a, v(u(l0))+16))
	if u(z-f) < 8 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+16)) = f + 8
	b = f
g:
	if b != 0 {
		goto h
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = 0
a:
	*J(p.Add(a, v(u(l0))+64)) = 0
c:
	return 0
d:
	s = Fn52150(m, h, 8)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		c = s
		goto e
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
f:
	A = Fn52150(m, h, 8)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		b = A
		goto g
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(d))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = b
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, v(u(d))+8)) = G + 1
	goto a
}
func Fn23603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, d, l, e, n, g, o, q, x, y, c, z, A, r, f, C i
	var s, h, D, t i
	var E, w j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	l = d + 5
	e = *I(p.Add(a, v(u(l4))+4))
	if e != 0 {
		goto b
	}
	n = 13
c:
	g = l + n
	if u(g+e) <= u(k) {
		goto d
	}
	o = 512
	if u(o) < u(g) {
		goto e
	}
	q = o
f:
	x = Fn28751(m, l4, k+q+-1, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto g
	}
	if x != 0 {
		goto a
	}
d:
	c = *I(p.Add(a, u(l4)))
	if e != 0 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 8))) = 7
	z = 1
	*B(p.Add(a, v(u(c))+4)) = b(z)
	*I(p.Add(a, u(c))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l1
	E = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = E | 35184372088832
	r = 9
	f = 13
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 9, 4)))
	s = 1
	*I(p.Add(a, v(u(c))+9)) = C + s
	h = c + f
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 4))) = l2
	*B(p.Add(a, u(h))) = b(s)
	if d == 0 {
		goto j
	}
	D = *I(p.Add(a, u(l3)))
	base.MemoryCopy(m, h+5, D, d)
j:
	*I(p.Add(a, v(u(l4))+4)) = f + l
	*I(p.Add(a, v(u(l0))+8)) = c + 9
	w = *J(p.Add(a, v(u(l0))+16))
	t = d + f + r + -4
	if base.I32_wrap_i64(j(v(w)>>9))&1073741823 == t {
		goto k
	}
	*J(p.Add(a, v(u(l0))+16)) = w&-4947802324481 | base.I64_extend_i32_u(t&1073741823)<<9
k:
	return 0
a:
	return 1
b:
	n = 0
	goto c
e:
	q = g
	goto f
g:
	return 0
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if l1 != A {
		goto a
	}
	r = 0
	f = e
	goto i
}
func Fn23838(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, l, n, o, e, q, r, s, t, b, C, D, E, F i
	var G, w, f, x, g, y, H, K, z, h, k, L, A, N i
	var O, P j
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(l) <= u(c) {
		goto b
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = O
	A = c + 8
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn23841(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = *I(p.Add(a, u(l0)))
	o = (c - n) >> 3
	e = o + 1
	if 536870912 <= u(e) {
		goto d
	}
	q = l - n
	r = q >> 2
	if u(e) < u(r) {
		goto e
	}
	s = e
f:
	if u(q) < 2147483640 {
		goto g
	}
	t = 536870911
h:
	b = Fn23839(m, d+12, t, o, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = P
	E = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = E + 8
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = K
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+7)&-8
j:
	k = *I(p.Add(a, u(b)))
	if k == 0 {
		goto k
	}
	L = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, k, L-k)
	a = m.M
k:
	A = y
	goto c
e:
	s = r
	goto f
g:
	t = s
	goto h
a:
	return
}
func Fn23961(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, A, e, n, o, C, g, D, E, q, r, s, l, t, F, w i
	var G, x, c, K, L, N, O, P, y, Q, R, S, T, z, U, V i
	var W, X, Y, Z, aa, d i
	var ab, ac, ad, ae, af j
	f = 0
	A = m.G0
	e = A - 32
	m.G0 = e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
	if n == 2 {
		d = f
		goto a
	}
	o = 0
	C = m.G0
	g = C - 16
	m.G0 = g
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = D
	E = *I(p.Add(a, v(u(l0))+1712))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = E
	q = *I(p.Add(a, v(u(l0))+52))
	if q == o {
		c = o
		goto d
	}
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 648, 2))))
	s = r + -1
	l = q
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 192, 4)))
	if F != r+7 {
		goto c
	}
	w = *I(p.Add(a, v(u(t))+188))
	G = Fn9463(m, w, l1+655, s)
	a = m.M
	if G != 0 {
		goto c
	}
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(w+s)), 0, 8)))
	ac = *J(p.Add(a, v(u(g))+8))
	if ab != ac {
		goto c
	}
	c = l
d:
	m.G0 = g + 16
	if n == 1 {
		goto h
	}
	if c == 0 {
		d = f
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 332, 4)))
	if L == 0 {
		goto e
	}
h:
	N = i(*B(p.Add(a, v(u(l0))+1989)))
	if N != 1 {
		goto f
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5844, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 204, 4)))
	if P == 0 {
		goto f
	}
	y = 0
	Fn52178(m, 4091, y, y)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	d = 1
a:
	m.G0 = e + 32
	return d
i:
	c = o
	goto d
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if x != 0 {
		l = x
		goto g
	}
	goto i
e:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1056, 4)))
	if T == 0 {
		goto j
	}
	z = 0
	Fn52178(m, 1747, z, z)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	d = 1
	goto a
f:
	if c != 0 {
		goto e
	}
	if n != 1 {
		d = f
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 572, 4)))
	if R != 0 {
		d = f
		goto a
	}
	ad = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ad
	Fn52178(m, 1146, 0, e)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		d = 1
		goto a
	}
b:
	return 0
j:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 368, 8)))
	if ae == 0 {
		goto k
	}
	V = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = V
	Fn52178(m, 1137, 0, e+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	d = 1
	goto a
k:
	X = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6331, 1))) = b(X)
	Y = 257
	*H(p.Add(a, v(u(l1))+488)) = h(Y)
	af = *J(p.Add(a, v(u(l0))+v(k[2])))
	*J(p.Add(a, v(u(c))+368)) = af
	Fn28121(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	Fn28118(m, c, l0, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	d = f
	goto a
}
func Fn24838(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn24234(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn24839(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn25253(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn18678(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn18679(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn25511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var s, t, e, f, b, g, w, x, h, y, c, z, A, B, C, D i
	var E, F, j, k, d, l, G, H, n, J, o, K, L, N, O, P i
	var q, Q, R, r i
	_, _, _, _, _, _ = s, z, C, E, K, Q
	s = Fn28764(m, l2, 1513707, 7)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if e == f {
		goto b
	}
	b = e
	g = 1
c:
	w = *I(p.Add(a, u(l4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	h = 2
	y = *I(p.Add(a, base.MemoryEA(m, v(u(w+x<<(uint(h)%32)+i(u(b)>>6)&67108860)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(y+b&255<<(uint(h)%32))), 0, 4)))
	if g&1 != 0 {
		goto d
	}
	z = Fn9813(m, l2, 44)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	if l5 == 0 {
		goto e
	}
	B = Fn9478(m, l5)
	a = m.M
	C = Fn28764(m, l2, l5, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	E = Fn9813(m, l2, 40)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if j == k {
		goto f
	}
	d = j
	l = 1
g:
	G = *I(p.Add(a, u(c)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	n = 2
	J = *I(p.Add(a, base.MemoryEA(m, v(u(G+H<<(uint(n)%32)+i(u(d)>>6)&67108860)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(J+d&255<<(uint(n)%32))), 0, 4)))
	if l&1 != 0 {
		goto h
	}
	K = Fn9813(m, l2, 44)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
h:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 220, 4)))
	m.T0[O].(func(*base.Module, i, i, i, i))(m, o, l1, l2, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = d + 1
	if k != q {
		d = q
		l = 0
		goto g
	}
f:
	Q = Fn9813(m, l2, 41)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = b + 1
	if r != f {
		b = r
		g = 0
		goto c
	}
b:
	return
a:
	return
}
func Fn25850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, g, l, n, o, c, w, q, d, x, y, z, A i
	var h, e, B, r, k, f, C, s j
	t = m.G0
	b = t - 64
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if l == 0 {
		d = g
		goto a
	}
	n = l * 24
	o = n
	c = g
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if w == l0 {
		d = c
		goto a
	}
	q = o + -24
	if q != 0 {
		o = q
		c = c + 24
		goto b
	}
	d = g + n
a:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	if e&1 == 0 {
		goto c
	}
	r = h | e
d:
	*J(p.Add(a, u(l3))) = r
	k = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	if f&1 == 0 {
		goto e
	}
	s = k | f
f:
	*J(p.Add(a, u(l4))) = s
	m.G0 = b + 64
	return
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = e
	*J(p.Add(a, v(u(b))+32)) = e
	*J(p.Add(a, v(u(b))+24)) = h
	Fn19049(m, b+40, x, b+32, b+24)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		B = *J(p.Add(a, v(u(b))+40))
		r = B
		goto d
	}
g:
	return
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = f
	*J(p.Add(a, v(u(b))+16)) = f
	*J(p.Add(a, v(u(b))+8)) = k
	Fn19049(m, b+40, z, b+16, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto g
	}
	C = *J(p.Add(a, v(u(b))+40))
	s = C
	goto f
}
func Fn25875(m *base.Module, l0 int64, l1 int32) int64 {
	a := m.M
	var Q, R, e, b, t, w, z, h, A, B, k, C, D, E, c, F i
	var f, l, G, x, H, S, T, n, g, o, K, y i
	var q, L, r, U, V, s, N, d, O, W, X, P j
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	R = *I(p.Add(a, v(u(l1))+4))
	q = l0
	e = Q
	b = R
	L = l0
b:
	t = e << 4
	w = b + t
	if e == 0 {
		d = L
		c = b
		goto c
	}
	z = t
	r = q
	h = b
d:
	U = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	if U&r == 0 {
		s = r
		goto e
	}
	V = *J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8)))
	s = V | r
e:
	A = z + -16
	if A != 0 {
		z = A
		r = s
		h = h + 16
		goto d
	}
	B = t
	k = b
f:
	N = *J(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8)))
	if N&s == N {
		E = k
		goto g
	}
	C = k + 16
	D = B + -16
	if D != 0 {
		B = D
		k = C
		goto f
	}
	E = C
g:
	d = s
	c = E
c:
	if c == w {
		n = e
		g = b
		o = c
		goto a
	}
	F = c + 16
	if F == w {
		n = e
		g = b
		o = c
		goto a
	}
	f = c
	l = F
h:
	G = l + 8
	O = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	if O&d == O {
		x = f
		goto i
	}
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = W
	X = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = X
	x = f + 16
i:
	H = l + 16
	if H != w {
		f = x
		l = H
		goto h
	}
	S = *I(p.Add(a, v(u(l1))+8))
	T = *I(p.Add(a, v(u(l1))+4))
	n = S
	g = T
	o = x
a:
	if o == g+n<<4 {
		y = n
		goto j
	}
	K = (o - g) >> 4
	*I(p.Add(a, v(u(l1))+8)) = K
	y = K
j:
	if d == q {
		P = q
		goto k
	}
	if y != 0 {
		q = d
		e = y
		b = g
		L = d
		goto b
	}
	P = d
k:
	return P
}
func Fn25975(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn22738(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn22736(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn26031(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, z, c, h, k, A, q, l, B, r, d, n, s, e, t, w i
	var o, f, b, C, x i
	var y j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	z = *I(p.Add(a, u(l1)))
	d = l2
	n = z
d:
	if u(d) < 32 {
		f = d
		b = n
		goto a
	}
	s = d
	e = n
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if t == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = base.I32_ctz(t)
	return
c:
	c = 32 - g
	if u(l2) < u(c) {
		goto g
	}
	h = c
h:
	k = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	q = i(base.Ui32(i(-1))>>(uint(c-h)%32)) & (i(-1) << (uint(g) % 32)) & A
	if q != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = k
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = base.I32_ctz(q)
		return
	}
	if u(c) < u(l2) {
		goto i
	}
	y = *J(p.Add(a, u(l1)))
	l = l2 + base.I32_wrap_i64(j(v(y)>>32))
	if l2 < 0 {
		goto j
	}
	r = i(u(l) >> 5)
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l & 31
	*I(p.Add(a, u(l0))) = base.I32_wrap_i64(y) + r<<2
	return
g:
	h = l2
	goto h
i:
	d = l2 - h
	n = k + 4
	goto d
j:
	B = base.I32_div_s(l+-31, i(32))
	r = B
	goto k
a:
	*I(p.Add(a, u(l1))) = b
	if f == 0 {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	x = C & i(base.Ui32(i(-1))>>(uint(32-f)%32))
	if x == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = base.I32_ctz(x)
	return
l:
	f = o
	b = w
	goto a
f:
	w = e + 4
	o = s + -32
	if 31 < u(o) {
		s = o
		e = w
		goto e
	}
	goto l
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = b
	return
}
func Fn26287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64) float64 {
	a := m.M
	var r, b, s, t, f, w, g, x, y, z, A, B, h, C, E, F i
	var G, k, H, K, L, l, N, O, P i
	var n, c, Q, R, S, T, U, V, o, q, e d
	var W j
	r = m.G0
	b = r - 32
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1612, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 220, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	if f == 0 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	if w != 0 {
		e = l4
		goto a
	}
d:
	n = base.F64_convert_i32_u(s)
	if base.F64_gt(l3, n) != 0 {
		goto e
	}
	c = l3
f:
	W = *J(p.Add(a, v(u(l1))+104))
	if j(v(W)>>(uint(base.I64_extend_i32_u(l2))%64))&1 == 0 {
		goto g
	}
	g = *I(p.Add(a, v(u(l1))+4))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 80, 4)))
	m.T0[y].(func(*base.Module, i, i, i, d, d))(m, b, g, l2, d(1), c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	R = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	S = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	e = base.F64_add(base.F64_add(Q, R), S)
a:
	m.G0 = b + 32
	return e
e:
	c = n
	goto f
g:
	A = *I(p.Add(a, u(l1)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 444, 4)))
	if l2 != B {
		goto c
	}
	h = *I(p.Add(a, v(u(l1))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 380, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		goto c
	}
	k = *I(p.Add(a, v(u(l1))+4))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 84, 4)))
	m.T0[K].(func(*base.Module, i, i, i, d, d))(m, b, k, l2, d(1), c)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		T = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		U = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
		V = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
		e = base.F64_add(base.F64_add(T, U), V)
		goto a
	}
b:
	return d(0)
c:
	l = *I(p.Add(a, v(u(l1))+4))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 88, 4)))
	o = m.T0[O].(func(*base.Module, i, i, d) d)(m, l, l2, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if base.F64_lt(l4, o) != 0 {
		goto h
	}
	q = o
i:
	e = q
	goto a
h:
	q = l4
	goto i
}
func Fn26604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, c, q, f, r, g, h, k, s, e, l, t, n, w, x, y i
	var z, A i
	var d, C j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = Fn13828(m, 88, o, 9685386)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+73)), 0, 8))) = d
	*J(p.Add(a, v(u(c))+24)) = d
	f = 1
	*B(p.Add(a, v(u(c))+48)) = b(f)
	*J(p.Add(a, v(u(c))+40)) = 8589934592
	*I(p.Add(a, v(u(c))+32)) = l3
	*I(p.Add(a, u(c))) = 10229032
	*I(p.Add(a, v(u(c))+36)) = c + 32
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 92, 4)))
	*I(p.Add(a, v(u(l3))+92)) = r + f
	g = c + 24
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	k = *I(p.Add(a, v(u(l2))+36))
	if h == k {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 364, 4)))
	e = s
	l = h - k
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if t == l3 {
		goto e
	}
	n = l + -1
	if n == 0 {
		goto a
	}
	e = e + 4
	l = n
	goto d
c:
	return base.B2i32(c == 0)
b:
	return 0
a:
	w = *I(p.Add(a, u(l3)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 188, 4)))
	C = m.T0[x].(func(*base.Module, i) j)(m, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = C
	*I(p.Add(a, v(u(l1))+28)) = g
	A = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = A + 1
	*I(p.Add(a, v(u(c))+24)) = 0
	goto c
e:
	*I(p.Add(a, v(u(c))+36)) = e
	goto a
}
func Fn27022(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn27166(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn27164(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn27281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, b, c, d, w, x, y, h, z, A, C, k, D, E, l, F i
	var G, H, n, K, L, o, f, N, O, P, Q, R, q i
	var r, S, T, U, e, V, g, s, W, X j
	_ = N
	t = m.G0
	b = t - 560
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 532, 4))) = 0
	c = b + 536
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = base.I32_div_s(d+8, i(9))
	if d < 19 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if x != 0 {
		goto d
	}
	r = 1000000000000000000
e:
	*J(p.Add(a, u(c))) = r
	k = 2
f:
	if k == 0 {
		goto g
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = -2
	n = 1
h:
	K = m.G1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+384)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 556, 4))) = 512
	o = b + 16
	f = 0
	N = Fn52019(m, l0, o, b+556, f, f)
	a = m.M
	O = *I(p.Add(a, v(u(b))+556))
	*I(p.Add(a, v(u(b))+528)) = O
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	Q = Fn27278(m, L, 1, o, P, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	q = n | Q
i:
	m.G0 = b + 560
	return q
g:
	W = *J(p.Add(a, base.MemoryEA(m, v(u(b+544)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 536, 8)))
	*J(p.Add(a, u(b))) = X
	D = m.G1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+384)), 0, 4)))
	l = Fn27280(m, b, l1, l2, b+532)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn27277(m, E, b+532)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(b))+532))
	if H == 0 {
		q = l
		goto i
	}
	n = l
	goto h
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if 8 < u(d+-10) {
		goto j
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	S = j(*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))))
	T = j(*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))))
	e = S*1000000000 + T
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = e
	if u(y+16) < 17 {
		g = 0
		goto k
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	V = j(*I(p.Add(a, base.MemoryEA(m, v(u(A+w<<2)), 0, 4))))
	g = V
k:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = g
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if C != 1 {
		goto l
	}
	s = 0
	*J(p.Add(a, v(u(c))+8)) = s - g
	*J(p.Add(a, u(c))) = s - e
l:
	k = 0
	goto f
d:
	r = -1000000000000000000
	goto e
j:
	if 8 < u(d+-1) {
		e = 0
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	U = j(*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))))
	e = U
	goto b
a:
	return 0
}
func Fn27371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, f, g, h, w, x, y, k, z, l, A, C, D, c, E, d i
	var n, F, G, H, K, L, N, o, e, O, q, P, b, Q, r, s i
	var R, S i
	var T, U, V j
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6324, 1))))
	f = l1 | t
	if l3 == 0 {
		d = 1
		goto c
	}
	g = 1
	if f&g != 0 {
		d = g
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = Fn9478(m, h)
	a = m.M
	x = Fn52155(m, 17906884, h, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = x
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	z = Fn9478(m, k)
	a = m.M
	l = Fn52155(m, 17906884, k, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l2))+16)) = l
	C = *I(p.Add(a, v(u(l2))+8))
	D = *I(p.Add(a, v(u(l2))+12))
	c = Fn27356(m, l2, C, l, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c == 0 {
		d = 1
		goto c
	}
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = T
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 8))) = V
	d = 0
c:
	n = l3 & d
	if (f|n)&1 == 0 {
		goto e
	}
	F = Fn28317(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		b = 1
		goto b
	}
	H = Fn28315(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = H
b:
	Fn23920(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = l0 + 776
	s = 0
	Fn15023(m, r, s, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15023(m, r, 1, 0)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		return n | (l1 | b)
	}
a:
	return 0
e:
	L = Fn28316(m, l0, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto f
	}
	o = 1
	if l3 != 0 {
		q = o
		goto d
	}
	b = o
	goto b
d:
	Fn27358(m, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	b = q
	goto b
f:
	e = Fn28313(m, l0, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if l3 != e {
		b = e
		goto b
	}
	q = e
	goto d
}
func Fn28462(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, n, o, q, e, r, s, t, w, d, x, y, z, A, C i
	var D, E, F, f, g, G, H, J, K, h, k, L, N i
	var O j
	_, _ = J, L
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	o = *I(p.Add(a, v(u(l1))+860))
	q = *I(p.Add(a, v(u(l1))+868))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = q
	*I(p.Add(a, v(u(l0))+20)) = o
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	Fn8039(m, e+180)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 10832996
	*I(p.Add(a, v(u(c))+24)) = 15929
	*I(p.Add(a, v(u(c))+20)) = l0
	*I(p.Add(a, v(u(c))+16)) = e + 40
	*I(p.Add(a, v(u(c))+12)) = 10831568
	s = *I(p.Add(a, v(u(l0))+16))
	Fn28436(m, c+4, l1, s, n+40)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, v(u(c))+4))
	d = *I(p.Add(a, v(u(c))+8))
	if d == 0 {
		goto c
	}
	x = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(-1))))
	if x != 0 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	m.T0[z].(func(*base.Module, i))(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn7929(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
c:
	if w == 0 {
		goto d
	}
	D = *I(p.Add(a, v(u(l0))+16))
	E = Fn28439(m, l1, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	f = 0
	if E == f {
		k = f
		goto e
	}
	g = 0
	Fn52178(m, 3197, g, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
d:
	h = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 38, 1))) = b(h)
	k = h
e:
	L = Fn28279(m, c+12)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		m.G0 = c + 32
		return k
	}
a:
	return 0
b:
	H = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	J = Fn28279(m, c+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn28518(m *base.Module, l0 int32) {
	a := m.M
	var h, b, k, l, e, n, f, o, q, g, r, s, c, t, d, w i
	var x, y, z, A, C, D, E, F, G, H, J, K i
	var L, N j
	_, _, _, _ = k, q, D, K
	h = m.G0
	b = h - 32
	m.G0 = b
	k = Fn28510(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 134
	*I(p.Add(a, v(u(b))+24)) = 515514
	*I(p.Add(a, v(u(b))+20)) = 18365852
	e = 18365852
	n = i(*B(p.Add(a, base.MemoryEA(m, 18365852, 0, 1))))
	if n&15 != 0 {
		goto d
	}
	f = 0
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if o == f {
		goto e
	}
d:
	q = Fn9547(m, e, 0)
	a = m.M
e:
	g = 8
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	c = Fn9782(m, b+g, l0+44, r+s+g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	d = Fn28511(m, 18365904, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	if d == 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if F != l0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = 0
c:
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < G {
		goto g
	}
	H = *I(p.Add(a, u(c)))
	J = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, H, J&2147483647)
	a = m.M
g:
	K = Fn9550(m, 18365852)
	a = m.M
	m.G0 = b + 32
	return
a:
	return
b:
	C = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn12971(m, b+20)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
f:
	x = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < y {
		goto h
	}
	z = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto b
}
func Fn28519(m *base.Module, l0 int32) {
	a := m.M
	var h, b, k, l, e, n, f, o, q, g, r, s, c, t, d, w i
	var x, y, z, A, C, D, E, F, G, H, J, K i
	var L, N j
	_, _, _, _ = k, q, D, K
	h = m.G0
	b = h - 32
	m.G0 = b
	k = Fn28510(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 149
	*I(p.Add(a, v(u(b))+24)) = 515514
	*I(p.Add(a, v(u(b))+20)) = 18365852
	e = 18365852
	n = i(*B(p.Add(a, base.MemoryEA(m, 18365852, 0, 1))))
	if n&15 != 0 {
		goto d
	}
	f = 0
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if o == f {
		goto e
	}
d:
	q = Fn9547(m, e, 0)
	a = m.M
e:
	g = 8
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	c = Fn9782(m, b+g, l0+44, r+s+g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	d = Fn28511(m, 18365904, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	if d == 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if F != l0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = 1
c:
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < G {
		goto g
	}
	H = *I(p.Add(a, u(c)))
	J = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, H, J&2147483647)
	a = m.M
g:
	K = Fn9550(m, 18365852)
	a = m.M
	m.G0 = b + 32
	return
a:
	return
b:
	C = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn12971(m, b+20)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
f:
	x = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < y {
		goto h
	}
	z = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto b
}
func Fn28521(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, k, l, d, n, e, o, q, f, r, s, c, t, w, x i
	var y, z, A, C, D, E, F, G, H, J, K, L, g, N i
	var O, P j
	_, _, _, _ = k, q, K, N
	h = m.G0
	b = h - 32
	m.G0 = b
	k = Fn28510(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 184
	*I(p.Add(a, v(u(b))+24)) = 515514
	*I(p.Add(a, v(u(b))+20)) = 18365852
	d = 18365852
	n = i(*B(p.Add(a, base.MemoryEA(m, 18365852, 0, 1))))
	if n&15 != 0 {
		goto c
	}
	e = 0
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if o == e {
		goto d
	}
c:
	q = Fn9547(m, d, 0)
	a = m.M
d:
	f = 8
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = Fn9782(m, b+f, l0+4, r+s+f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = Fn28522(m, 18365904, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < D {
		goto f
	}
	E = *I(p.Add(a, u(c)))
	F = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
f:
	if w != 0 {
		g = 0
		goto g
	}
	G = Fn28513(m, l0, 1, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	g = G
g:
	N = Fn9550(m, 18365852)
	a = m.M
	m.G0 = b + 32
	return g
a:
	return 0
b:
	J = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = Fn12971(m, b+20)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	{
		m.ExcTag = u(J)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
e:
	y = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < z {
		goto h
	}
	A = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, A, C&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto b
}
func Fn28657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, s, t, w, x, e, g, k, l, y, z, A, C, n, o i
	var D, E, F, G, d, h, q, j, f i
	r = m.G0
	c = r - 16
	m.G0 = c
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if s != 1 {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	*I(p.Add(a, v(u(l0))+44)) = t + 1
	w = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = w
	x = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = x
	e = 0
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+32)) = e
	*I(p.Add(a, v(u(l0))+36)) = e
	f = e
a:
	m.G0 = c + 16
	return f
e:
	g = *I(p.Add(a, v(u(l0))+20))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if k != 0 {
		n = k
		goto f
	}
	l = 0
	y = Fn28656(m, l0, l, l, c+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		f = 1
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if A != 0 {
		goto g
	}
	C = *I(p.Add(a, v(u(l0))+44))
	n = C
f:
	o = 1
	*I(p.Add(a, v(u(l0))+44)) = n + o
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 884, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 56, 4)))
	F = m.T0[E].(func(*base.Module, i, i) i)(m, g, c+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 1 {
		f = o
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = d
	h = *I(p.Add(a, v(u(g))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = h
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if q != 254 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = -1
c:
	f = 0
	goto a
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = -1
	goto c
b:
	return 0
h:
	if d == 0 {
		j = d
		goto d
	}
	if q != 1 {
		j = d
		goto d
	}
	*I(p.Add(a, u(l1))) = h + 1
	j = d + -1
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = j
	goto c
}
func Fn31540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, f, G, H, K, s, t, L, N, h, O, b, ax, g, ay, az i
	var k, aA, aB, l, aC, aD, P, aE, aF, Q, aG, aH, aI, aJ, aK, aL i
	var aM, aN, w, aO, aP, R, aQ, d, S, T, U, V, W, aR, X, c i
	var Y, Z, aa, ab, x, n, ac, ad, ae, af, ag, y, ah, aS, ai, aj i
	var o, z, e, A, B, C, ak, al, am, an, D, q, ao, ap, aq, ar i
	var as, E, at, aT, aU, F, r, au, av i
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 j
	aw = m.G0
	f = aw - 80
	m.G0 = f
	if l0 != l1 {
		goto e
	}
	au = l2
f:
	m.G0 = f + 80
	return au
e:
	G = l1 - l0
	H = base.I32_div_s(G, i(80))
	if G < 81 {
		goto c
	}
	K = i(u(H+-2) >> 1)
	s = K
	t = l0 + K*80
g:
	if s < 0 {
		goto c
	}
	Fn31542(m, l0, l3, H, t)
	a = m.M
	s = s + -1
	t = t + -80
	goto g
h:
	L = l0 + 24
	N = l0 + 8
	h = base.I32_div_s(l1-l0, i(80))
	O = f + 64
	b = l1
i:
	if b == l2 {
		goto j
	}
	ax = m.G0
	g = ax - 16
	m.G0 = g
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	k = Fn29558(m, ay, az, b)
	a = m.M
	aA = *I(p.Add(a, u(l3)))
	aB = *I(p.Add(a, v(u(l3))+4))
	l = Fn29558(m, aA, aB, l0)
	a = m.M
	if k|l != 0 {
		goto k
	}
	aC = *I(p.Add(a, u(l3)))
	aD = *I(p.Add(a, v(u(l3))+4))
	P = Fn29555(m, aC, aD, b)
	a = m.M
	aE = *I(p.Add(a, u(l3)))
	aF = *I(p.Add(a, v(u(l3))+4))
	Q = Fn29555(m, aE, aF, l0)
	a = m.M
	if P == Q {
		goto l
	}
	d = base.B2i32(P < Q)
a:
	m.G0 = g + 16
	if d == 0 {
		goto m
	}
	S = f + 72
	T = b + 16
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = aV
	U = b + 8
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = aW
	V = b + 24
	base.MemoryCopy(m, f+8, V, i(52))
	W = l0 + 16
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	*J(p.Add(a, u(T))) = aX
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	*J(p.Add(a, u(U))) = aY
	base.MemoryCopy(m, V, L, i(52))
	aZ = *J(p.Add(a, u(S)))
	*J(p.Add(a, u(W))) = aZ
	a0 = *J(p.Add(a, u(O)))
	*J(p.Add(a, u(N))) = a0
	base.MemoryCopy(m, L, f+8, i(52))
	aR = m.G0
	X = 80
	c = aR - X
	m.G0 = c
	Y = base.I32_div_s(l0-l0, X)
	if h < 2 {
		goto b
	}
	Z = i(u(h+-2) >> 1)
	if Z < Y {
		goto b
	}
	aa = 1
	ab = Y << (uint(aa) % 32)
	x = ab | aa
	n = l0 + x*80
	ac = ab + 2
	if h <= ac {
		y = n
		ah = x
		goto n
	}
	ad = n + 80
	ae = Fn31529(m, l3, n, ad)
	a = m.M
	if ae != 0 {
		goto o
	}
	af = n
p:
	if ae != 0 {
		goto q
	}
	ag = x
r:
	y = af
	ah = ag
n:
	aS = Fn31529(m, l3, y, l0)
	a = m.M
	if aS != 0 {
		goto b
	}
	ai = 16
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(l0+ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ai)), 0, 8))) = a1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10841320
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = a2
	aj = c + 24
	base.MemoryCopy(m, aj, l0+24, i(52))
	z = l0
	A = y
	C = ah
	o = z
	e = A
	B = C
s:
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = a3
	ak = 16
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(e+ak)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+ak)), 0, 8))) = a4
	al = e + 24
	base.MemoryCopy(m, o+24, al, i(52))
	if Z < B {
		goto t
	}
	am = 1
	an = B << (uint(am) % 32)
	D = an | am
	q = l0 + D*80
	ao = an + 2
	if h <= ao {
		E = q
		at = D
		goto u
	}
	ap = q + 80
	aq = Fn31529(m, l3, q, ap)
	a = m.M
	if aq != 0 {
		goto v
	}
	ar = q
w:
	if aq != 0 {
		goto x
	}
	as = D
y:
	E = ar
	at = as
u:
	aT = Fn31529(m, l3, E, c)
	a = m.M
	if aT == 0 {
		z = e
		A = E
		C = at
		o = z
		e = A
		B = C
		goto s
	}
t:
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = a5
	av = 16
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(c+av)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+av)), 0, 8))) = a6
	base.MemoryCopy(m, al, aj, i(52))
b:
	m.G0 = c + 80
m:
	b = b + 80
	goto i
c:
	goto h
j:
	aU = base.I32_div_s(l1-l0, i(80))
	F = l1
	r = aU
z:
	if 1 < r {
		goto A
	}
	au = b
	goto f
k:
	if k != 0 {
		goto d
	}
	aH = *I(p.Add(a, u(l3)))
	aI = *I(p.Add(a, v(u(l3))+4))
	aJ = Fn29555(m, aH, aI, b)
	a = m.M
	if aJ != -1 {
		goto d
	}
	d = 1
	goto a
l:
	aG = Fn31539(m, g+15, b, l0)
	a = m.M
	d = aG
	goto a
d:
	if l != 0 {
		goto B
	}
	aK = *I(p.Add(a, u(l3)))
	aL = *I(p.Add(a, v(u(l3))+4))
	aM = Fn29555(m, aK, aL, l0)
	a = m.M
	if aM == -1 {
		d = 0
		goto a
	}
B:
	if k != l {
		d = base.B2i32(k < l)
		goto a
	}
	aN = *I(p.Add(a, v(u(l3))+4))
	w = Fn29558(m, aN, b, l0)
	a = m.M
	if w == 0 {
		aO = Fn31539(m, g+15, b, l0)
		a = m.M
		d = aO
		goto a
	}
	aP = *I(p.Add(a, v(u(l3))+4))
	R = Fn29558(m, aP, l0, b)
	a = m.M
	if w != 0-R {
		aQ = Fn31539(m, g+15, b, l0)
		a = m.M
		d = aQ
		goto a
	}
	d = base.B2i32(R < w)
	goto a
o:
	af = ad
	goto p
q:
	ag = ac
	goto r
v:
	ar = ap
	goto w
x:
	as = ao
	goto y
A:
	Fn31544(m, l0, F, l3, r)
	a = m.M
	F = F + -80
	r = r + -1
	goto z
}
func Fn31558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, b, F, o, k, G, d, q, H, K, L, r, N, c, s, O i
	var e, f, t, P, Q, R, w, g, x, h, y, S, T, z, A, C i
	var U, l, n, V, D i
	var W j
	E = m.G0
	b = E - 16
	m.G0 = b
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < F {
		goto b
	}
	if l4 != -1 {
		k = l4
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = o + 1
	k = o
e:
	*I(p.Add(a, u(l3))) = k
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	d = G
f:
	if d == l3+8 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	r = K + L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(u(r)>>2)&1073741820)), 0, 4)))
	c = N + r&15*248
	s = 0
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	if O != 0 {
		g = s
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4)))
	f = *I(p.Add(a, v(u(c))+40))
	if f != 3 {
		goto g
	}
	if e == 3 {
		g = s
		goto a
	}
g:
	t = 0
	P = *I(p.Add(a, v(u(c))+32))
	if t < P {
		goto h
	}
	Q = Fn31575(m, l0, c)
	a = m.M
	x = Q ^ 1
i:
	if x == 0 {
		goto c
	}
	h = 0
j:
	if h == 208 {
		goto c
	}
	y = c + h
	S = *I(p.Add(a, base.MemoryEA(m, v(u(y+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = S
	W = *J(p.Add(a, base.MemoryEA(m, v(u(y+44)), 0, 8)))
	*J(p.Add(a, v(u(b))+4)) = W
	T = Fn31588(m, b+4, l2)
	a = m.M
	if T^1 == 0 {
		goto d
	}
	z = b + 4
	A = Fn31589(m, l0+16, z)
	a = m.M
	if A == l0+20 {
		goto d
	}
	Fn31558(m, l0, l1, z, A+28, k)
	a = m.M
d:
	h = h + 104
	goto j
b:
	m.G0 = b + 16
	return
c:
	C = *I(p.Add(a, v(u(d))+4))
	if C == 0 {
		goto k
	}
	U = Fn31424(m, C)
	a = m.M
	D = U
l:
	d = D
	goto f
a:
	x = g
	goto i
h:
	R = base.B2i32(f != 2)
	if f != 2 {
		goto m
	}
	if e == 2 {
		g = t
		goto a
	}
m:
	w = 1
	g = (R | base.B2i32(e != w)) & (base.B2i32(f != w) | base.B2i32(e != 2))
	goto a
k:
	l = d
n:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != V {
		l = n
		goto n
	}
	D = n
	goto l
}
func Fn31562(m *base.Module, l0 int32) {
	a := m.M
	var Q, c, r, e, s, t, w, R, S, x, y, T, U, z, A, V i
	var W, C, D, X, d, Y, E, Z, aa, h, ab, F, G, H, J, K i
	var ac, ad, f, g, ae, j, k, af, L, l, N, ag, n, o, ah, ai i
	var q, O, aj, ak, P i
	Q = m.G0
	c = Q - 16
	m.G0 = c
	r = c + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	w = s + i(u(t)>>2)&1073741820
	R = *I(p.Add(a, v(u(e))+8))
	if R != s {
		goto c
	}
	x = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = x
	*I(p.Add(a, u(r))) = w
	y = *I(p.Add(a, v(u(e))+4))
	T = *I(p.Add(a, v(u(e))+16))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	z = T + U
	A = y + i(u(z)>>2)&1073741820
	V = *I(p.Add(a, v(u(e))+8))
	if V != y {
		goto e
	}
	C = 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = C
	*I(p.Add(a, u(c))) = A
	D = l0 + 28
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = X
b:
	Y = *I(p.Add(a, v(u(c))+4))
	if d == Y {
		goto g
	}
	E = 0
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 4)))
	if Z == aa {
		f = E
		goto a
	}
	h = 0
	ab = *I(p.Add(a, v(u(d))+32))
	if h < ab {
		f = h
		goto a
	}
	F = 1
	G = *I(p.Add(a, v(u(d))+144))
	H = *I(p.Add(a, v(u(d))+40))
	if H != F {
		goto h
	}
	if G == 1 {
		K = F
		goto i
	}
h:
	J = 2
	K = base.B2i32(H == J) & base.B2i32(G == J)
i:
	if K == 0 {
		f = h
		goto a
	}
	ac = *I(p.Add(a, v(u(d))+128))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 232, 4)))
	f = base.B2i32(ac != ad)
a:
	g = E
j:
	if g != 208 {
		goto k
	}
	ae = *I(p.Add(a, v(u(c))+12))
	j = ae + 248
	*I(p.Add(a, v(u(c))+12)) = j
	k = *I(p.Add(a, v(u(c))+8))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j-af != 3968 {
		d = j
		goto b
	}
	*I(p.Add(a, v(u(c))+8)) = k + 4
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = L
	d = L
	goto b
c:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = S + t&15*248
	goto d
e:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = W + z&15*248
	goto f
g:
	m.G0 = c + 16
	return
k:
	l = d + g
	N = l + 128
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	n = l0 + 32
	o = Fn31612(m, D, N, ag, n)
	a = m.M
	if o == n {
		goto l
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if ai <= ah {
		q = o
		goto m
	}
l:
	q = n
m:
	if q == l0+32 {
		goto n
	}
	O = 0
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l+44)), 0, 4)))
	if f&base.B2i32(aj == O) != 0 {
		P = O
		goto o
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	P = base.B2i32(ak == 1)
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(l+132)), 0, 1))) = b(P)
n:
	g = g + 104
	goto j
}
func Fn31569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, t, f, g, w, c, h, x, b, y, n, k, z, d, o, A i
	var B, C, q, D, r, E, e, s, F, G, H i
	var K j
	l = l0 + 16
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	f = l0 + 20
	g = Fn31590(m, l, l2, t, f)
	a = m.M
	if g == f {
		goto d
	}
	w = Fn31465(m, l2, g+16)
	a = m.M
	if w == 0 {
		c = g
		goto e
	}
d:
	c = f
e:
	if c == l0+20 {
		goto a
	}
	h = c + 28
	x = m.G0
	b = x - 16
	m.G0 = b
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if 0 < y {
		goto b
	}
	if l3 != -1 {
		k = l3
		goto f
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = n + 1
	k = n
f:
	*I(p.Add(a, u(h))) = k
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	d = z
g:
	if d == c+36 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	q = B + C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(q)>>2)&1073741820)), 0, 4)))
	r = D + q&15*248
	E = Fn31567(m, l0, r)
	a = m.M
	if E == 0 {
		goto c
	}
	e = 0
h:
	if e == 208 {
		goto c
	}
	s = r + e
	F = *I(p.Add(a, base.MemoryEA(m, v(u(s+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = F
	K = *J(p.Add(a, base.MemoryEA(m, v(u(s+44)), 0, 8)))
	*J(p.Add(a, v(u(b))+4)) = K
	G = Fn31568(m, b+4, l2)
	a = m.M
	if G == 0 {
		goto i
	}
	Fn31569(m, l0, l1, b+4, k)
	a = m.M
i:
	e = e + 104
	goto h
a:
	return
b:
	m.G0 = b + 16
	goto a
c:
	H = Fn31077(m, d)
	a = m.M
	d = H
	goto g
}
func Fn32013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, b, F, o, k, G, d, q, H, K, L, r, N, c, s, O i
	var e, f, t, P, Q, R, w, g, x, h, y, S, T, z, A, C i
	var U, l, n, V, D i
	var W j
	E = m.G0
	b = E - 16
	m.G0 = b
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < F {
		goto b
	}
	if l4 != -1 {
		k = l4
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = o + 1
	k = o
e:
	*I(p.Add(a, u(l3))) = k
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	d = G
f:
	if d == l3+8 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	r = K + L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(u(r)>>2)&1073741820)), 0, 4)))
	c = N + r&15*248
	s = 0
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	if O != 0 {
		g = s
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4)))
	f = *I(p.Add(a, v(u(c))+40))
	if f != 3 {
		goto g
	}
	if e == 3 {
		g = s
		goto a
	}
g:
	t = 0
	P = *I(p.Add(a, v(u(c))+32))
	if t < P {
		goto h
	}
	Q = Fn32028(m, l0, c)
	a = m.M
	x = Q ^ 1
i:
	if x == 0 {
		goto c
	}
	h = 0
j:
	if h == 208 {
		goto c
	}
	y = c + h
	S = *I(p.Add(a, base.MemoryEA(m, v(u(y+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = S
	W = *J(p.Add(a, base.MemoryEA(m, v(u(y+44)), 0, 8)))
	*J(p.Add(a, v(u(b))+4)) = W
	T = Fn31588(m, b+4, l2)
	a = m.M
	if T^1 == 0 {
		goto d
	}
	z = b + 4
	A = Fn32041(m, l0+16, z)
	a = m.M
	if A == l0+20 {
		goto d
	}
	Fn32013(m, l0, l1, z, A+28, k)
	a = m.M
d:
	h = h + 104
	goto j
b:
	m.G0 = b + 16
	return
c:
	C = *I(p.Add(a, v(u(d))+4))
	if C == 0 {
		goto k
	}
	U = Fn31424(m, C)
	a = m.M
	D = U
l:
	d = D
	goto f
a:
	x = g
	goto i
h:
	R = base.B2i32(f != 2)
	if f != 2 {
		goto m
	}
	if e == 2 {
		g = t
		goto a
	}
m:
	w = 1
	g = (R | base.B2i32(e != w)) & (base.B2i32(f != w) | base.B2i32(e != 2))
	goto a
k:
	l = d
n:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != V {
		l = n
		goto n
	}
	D = n
	goto l
}
func Fn32017(m *base.Module, l0 int32) {
	a := m.M
	var Q, c, r, e, s, t, w, R, S, x, y, T, U, z, A, V i
	var W, C, D, X, d, Y, E, Z, aa, h, ab, F, G, H, J, K i
	var ac, ad, f, g, ae, j, k, af, L, l, N, ag, n, o, ah, ai i
	var q, O, aj, ak, P i
	Q = m.G0
	c = Q - 16
	m.G0 = c
	r = c + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	w = s + i(u(t)>>2)&1073741820
	R = *I(p.Add(a, v(u(e))+8))
	if R != s {
		goto c
	}
	x = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = x
	*I(p.Add(a, u(r))) = w
	y = *I(p.Add(a, v(u(e))+4))
	T = *I(p.Add(a, v(u(e))+16))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	z = T + U
	A = y + i(u(z)>>2)&1073741820
	V = *I(p.Add(a, v(u(e))+8))
	if V != y {
		goto e
	}
	C = 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = C
	*I(p.Add(a, u(c))) = A
	D = l0 + 28
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = X
b:
	Y = *I(p.Add(a, v(u(c))+4))
	if d == Y {
		goto g
	}
	E = 0
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 4)))
	if Z == aa {
		f = E
		goto a
	}
	h = 0
	ab = *I(p.Add(a, v(u(d))+32))
	if h < ab {
		f = h
		goto a
	}
	F = 1
	G = *I(p.Add(a, v(u(d))+144))
	H = *I(p.Add(a, v(u(d))+40))
	if H != F {
		goto h
	}
	if G == 1 {
		K = F
		goto i
	}
h:
	J = 2
	K = base.B2i32(H == J) & base.B2i32(G == J)
i:
	if K == 0 {
		f = h
		goto a
	}
	ac = *I(p.Add(a, v(u(d))+128))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 232, 4)))
	f = base.B2i32(ac != ad)
a:
	g = E
j:
	if g != 208 {
		goto k
	}
	ae = *I(p.Add(a, v(u(c))+12))
	j = ae + 248
	*I(p.Add(a, v(u(c))+12)) = j
	k = *I(p.Add(a, v(u(c))+8))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j-af != 3968 {
		d = j
		goto b
	}
	*I(p.Add(a, v(u(c))+8)) = k + 4
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = L
	d = L
	goto b
c:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = S + t&15*248
	goto d
e:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = W + z&15*248
	goto f
g:
	m.G0 = c + 16
	return
k:
	l = d + g
	N = l + 128
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	n = l0 + 32
	o = Fn32064(m, D, N, ag, n)
	a = m.M
	if o == n {
		goto l
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if ai <= ah {
		q = o
		goto m
	}
l:
	q = n
m:
	if q == l0+32 {
		goto n
	}
	O = 0
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l+44)), 0, 4)))
	if f&base.B2i32(aj == O) != 0 {
		P = O
		goto o
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	P = base.B2i32(ak == 1)
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(l+132)), 0, 1))) = b(P)
n:
	g = g + 104
	goto j
}
func Fn32023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, t, f, g, w, c, h, x, b, y, n, k, z, d, o, A i
	var B, C, q, D, r, E, e, s, F, G, H i
	var K j
	l = l0 + 16
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	f = l0 + 20
	g = Fn32042(m, l, l2, t, f)
	a = m.M
	if g == f {
		goto d
	}
	w = Fn31465(m, l2, g+16)
	a = m.M
	if w == 0 {
		c = g
		goto e
	}
d:
	c = f
e:
	if c == l0+20 {
		goto a
	}
	h = c + 28
	x = m.G0
	b = x - 16
	m.G0 = b
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if 0 < y {
		goto b
	}
	if l3 != -1 {
		k = l3
		goto f
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = n + 1
	k = n
f:
	*I(p.Add(a, u(h))) = k
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	d = z
g:
	if d == c+36 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	q = B + C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(q)>>2)&1073741820)), 0, 4)))
	r = D + q&15*248
	E = Fn32022(m, l0, r)
	a = m.M
	if E == 0 {
		goto c
	}
	e = 0
h:
	if e == 208 {
		goto c
	}
	s = r + e
	F = *I(p.Add(a, base.MemoryEA(m, v(u(s+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = F
	K = *J(p.Add(a, base.MemoryEA(m, v(u(s+44)), 0, 8)))
	*J(p.Add(a, v(u(b))+4)) = K
	G = Fn31568(m, b+4, l2)
	a = m.M
	if G == 0 {
		goto i
	}
	Fn32023(m, l0, l1, b+4, k)
	a = m.M
i:
	e = e + 104
	goto h
a:
	return
b:
	m.G0 = b + 16
	goto a
c:
	H = Fn31077(m, d)
	a = m.M
	d = H
	goto g
}
func Fn32504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, b, F, o, k, G, d, q, H, K, L, r, N, c, s, O i
	var e, f, t, P, Q, R, w, g, x, h, y, S, T, z, A, C i
	var U, l, n, V, D i
	var W j
	E = m.G0
	b = E - 16
	m.G0 = b
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < F {
		goto b
	}
	if l4 != -1 {
		k = l4
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = o + 1
	k = o
e:
	*I(p.Add(a, u(l3))) = k
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	d = G
f:
	if d == l3+8 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	r = K + L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(u(r)>>2)&1073741820)), 0, 4)))
	c = N + r&15*248
	s = 0
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	if O != 0 {
		g = s
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4)))
	f = *I(p.Add(a, v(u(c))+40))
	if f != 3 {
		goto g
	}
	if e == 3 {
		g = s
		goto a
	}
g:
	t = 0
	P = *I(p.Add(a, v(u(c))+32))
	if t < P {
		goto h
	}
	Q = Fn32519(m, l0, c)
	a = m.M
	x = Q ^ 1
i:
	if x == 0 {
		goto c
	}
	h = 0
j:
	if h == 208 {
		goto c
	}
	y = c + h
	S = *I(p.Add(a, base.MemoryEA(m, v(u(y+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = S
	W = *J(p.Add(a, base.MemoryEA(m, v(u(y+44)), 0, 8)))
	*J(p.Add(a, v(u(b))+4)) = W
	T = Fn31588(m, b+4, l2)
	a = m.M
	if T^1 == 0 {
		goto d
	}
	z = b + 4
	A = Fn32532(m, l0+16, z)
	a = m.M
	if A == l0+20 {
		goto d
	}
	Fn32504(m, l0, l1, z, A+28, k)
	a = m.M
d:
	h = h + 104
	goto j
b:
	m.G0 = b + 16
	return
c:
	C = *I(p.Add(a, v(u(d))+4))
	if C == 0 {
		goto k
	}
	U = Fn31424(m, C)
	a = m.M
	D = U
l:
	d = D
	goto f
a:
	x = g
	goto i
h:
	R = base.B2i32(f != 2)
	if f != 2 {
		goto m
	}
	if e == 2 {
		g = t
		goto a
	}
m:
	w = 1
	g = (R | base.B2i32(e != w)) & (base.B2i32(f != w) | base.B2i32(e != 2))
	goto a
k:
	l = d
n:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != V {
		l = n
		goto n
	}
	D = n
	goto l
}
func Fn32508(m *base.Module, l0 int32) {
	a := m.M
	var Q, c, r, e, s, t, w, R, S, x, y, T, U, z, A, V i
	var W, C, D, X, d, Y, E, Z, aa, h, ab, F, G, H, J, K i
	var ac, ad, f, g, ae, j, k, af, L, l, N, ag, n, o, ah, ai i
	var q, O, aj, ak, P i
	Q = m.G0
	c = Q - 16
	m.G0 = c
	r = c + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	w = s + i(u(t)>>2)&1073741820
	R = *I(p.Add(a, v(u(e))+8))
	if R != s {
		goto c
	}
	x = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = x
	*I(p.Add(a, u(r))) = w
	y = *I(p.Add(a, v(u(e))+4))
	T = *I(p.Add(a, v(u(e))+16))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	z = T + U
	A = y + i(u(z)>>2)&1073741820
	V = *I(p.Add(a, v(u(e))+8))
	if V != y {
		goto e
	}
	C = 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = C
	*I(p.Add(a, u(c))) = A
	D = l0 + 28
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = X
b:
	Y = *I(p.Add(a, v(u(c))+4))
	if d == Y {
		goto g
	}
	E = 0
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 4)))
	if Z == aa {
		f = E
		goto a
	}
	h = 0
	ab = *I(p.Add(a, v(u(d))+32))
	if h < ab {
		f = h
		goto a
	}
	F = 1
	G = *I(p.Add(a, v(u(d))+144))
	H = *I(p.Add(a, v(u(d))+40))
	if H != F {
		goto h
	}
	if G == 1 {
		K = F
		goto i
	}
h:
	J = 2
	K = base.B2i32(H == J) & base.B2i32(G == J)
i:
	if K == 0 {
		f = h
		goto a
	}
	ac = *I(p.Add(a, v(u(d))+128))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 232, 4)))
	f = base.B2i32(ac != ad)
a:
	g = E
j:
	if g != 208 {
		goto k
	}
	ae = *I(p.Add(a, v(u(c))+12))
	j = ae + 248
	*I(p.Add(a, v(u(c))+12)) = j
	k = *I(p.Add(a, v(u(c))+8))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j-af != 3968 {
		d = j
		goto b
	}
	*I(p.Add(a, v(u(c))+8)) = k + 4
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = L
	d = L
	goto b
c:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = S + t&15*248
	goto d
e:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = W + z&15*248
	goto f
g:
	m.G0 = c + 16
	return
k:
	l = d + g
	N = l + 128
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	n = l0 + 32
	o = Fn32555(m, D, N, ag, n)
	a = m.M
	if o == n {
		goto l
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if ai <= ah {
		q = o
		goto m
	}
l:
	q = n
m:
	if q == l0+32 {
		goto n
	}
	O = 0
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l+44)), 0, 4)))
	if f&base.B2i32(aj == O) != 0 {
		P = O
		goto o
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	P = base.B2i32(ak == 1)
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(l+132)), 0, 1))) = b(P)
n:
	g = g + 104
	goto j
}
func Fn32514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, t, f, g, w, c, h, x, b, y, n, k, z, d, o, A i
	var B, C, q, D, r, E, e, s, F, G, H i
	var K j
	l = l0 + 16
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	f = l0 + 20
	g = Fn32533(m, l, l2, t, f)
	a = m.M
	if g == f {
		goto d
	}
	w = Fn31465(m, l2, g+16)
	a = m.M
	if w == 0 {
		c = g
		goto e
	}
d:
	c = f
e:
	if c == l0+20 {
		goto a
	}
	h = c + 28
	x = m.G0
	b = x - 16
	m.G0 = b
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if 0 < y {
		goto b
	}
	if l3 != -1 {
		k = l3
		goto f
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = n + 1
	k = n
f:
	*I(p.Add(a, u(h))) = k
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	d = z
g:
	if d == c+36 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	q = B + C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(q)>>2)&1073741820)), 0, 4)))
	r = D + q&15*248
	E = Fn32513(m, l0, r)
	a = m.M
	if E == 0 {
		goto c
	}
	e = 0
h:
	if e == 208 {
		goto c
	}
	s = r + e
	F = *I(p.Add(a, base.MemoryEA(m, v(u(s+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = F
	K = *J(p.Add(a, base.MemoryEA(m, v(u(s+44)), 0, 8)))
	*J(p.Add(a, v(u(b))+4)) = K
	G = Fn31568(m, b+4, l2)
	a = m.M
	if G == 0 {
		goto i
	}
	Fn32514(m, l0, l1, b+4, k)
	a = m.M
i:
	e = e + 104
	goto h
a:
	return
b:
	m.G0 = b + 16
	goto a
c:
	H = Fn31077(m, d)
	a = m.M
	d = H
	goto g
}
func Fn32650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, b, F, o, k, G, d, q, H, K, L, r, N, c, s, O i
	var e, f, t, P, Q, R, w, g, x, h, y, S, T, z, A, C i
	var U, l, n, V, D i
	var W j
	E = m.G0
	b = E - 16
	m.G0 = b
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < F {
		goto b
	}
	if l4 != -1 {
		k = l4
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = o + 1
	k = o
e:
	*I(p.Add(a, u(l3))) = k
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	d = G
f:
	if d == l3+8 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	r = K + L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(u(r)>>2)&1073741820)), 0, 4)))
	c = N + r&15*248
	s = 0
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	if O != 0 {
		g = s
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4)))
	f = *I(p.Add(a, v(u(c))+40))
	if f != 3 {
		goto g
	}
	if e == 3 {
		g = s
		goto a
	}
g:
	t = 0
	P = *I(p.Add(a, v(u(c))+32))
	if t < P {
		goto h
	}
	Q = Fn32665(m, l0, c)
	a = m.M
	x = Q ^ 1
i:
	if x == 0 {
		goto c
	}
	h = 0
j:
	if h == 208 {
		goto c
	}
	y = c + h
	S = *I(p.Add(a, base.MemoryEA(m, v(u(y+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = S
	W = *J(p.Add(a, base.MemoryEA(m, v(u(y+44)), 0, 8)))
	*J(p.Add(a, v(u(b))+4)) = W
	T = Fn31588(m, b+4, l2)
	a = m.M
	if T^1 == 0 {
		goto d
	}
	z = b + 4
	A = Fn32678(m, l0+16, z)
	a = m.M
	if A == l0+20 {
		goto d
	}
	Fn32650(m, l0, l1, z, A+28, k)
	a = m.M
d:
	h = h + 104
	goto j
b:
	m.G0 = b + 16
	return
c:
	C = *I(p.Add(a, v(u(d))+4))
	if C == 0 {
		goto k
	}
	U = Fn31424(m, C)
	a = m.M
	D = U
l:
	d = D
	goto f
a:
	x = g
	goto i
h:
	R = base.B2i32(f != 2)
	if f != 2 {
		goto m
	}
	if e == 2 {
		g = t
		goto a
	}
m:
	w = 1
	g = (R | base.B2i32(e != w)) & (base.B2i32(f != w) | base.B2i32(e != 2))
	goto a
k:
	l = d
n:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != V {
		l = n
		goto n
	}
	D = n
	goto l
}
func Fn32654(m *base.Module, l0 int32) {
	a := m.M
	var Q, c, r, e, s, t, w, R, S, x, y, T, U, z, A, V i
	var W, C, D, X, d, Y, E, Z, aa, h, ab, F, G, H, J, K i
	var ac, ad, f, g, ae, j, k, af, L, l, N, ag, n, o, ah, ai i
	var q, O, aj, ak, P i
	Q = m.G0
	c = Q - 16
	m.G0 = c
	r = c + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	w = s + i(u(t)>>2)&1073741820
	R = *I(p.Add(a, v(u(e))+8))
	if R != s {
		goto c
	}
	x = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = x
	*I(p.Add(a, u(r))) = w
	y = *I(p.Add(a, v(u(e))+4))
	T = *I(p.Add(a, v(u(e))+16))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	z = T + U
	A = y + i(u(z)>>2)&1073741820
	V = *I(p.Add(a, v(u(e))+8))
	if V != y {
		goto e
	}
	C = 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = C
	*I(p.Add(a, u(c))) = A
	D = l0 + 28
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = X
b:
	Y = *I(p.Add(a, v(u(c))+4))
	if d == Y {
		goto g
	}
	E = 0
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 4)))
	if Z == aa {
		f = E
		goto a
	}
	h = 0
	ab = *I(p.Add(a, v(u(d))+32))
	if h < ab {
		f = h
		goto a
	}
	F = 1
	G = *I(p.Add(a, v(u(d))+144))
	H = *I(p.Add(a, v(u(d))+40))
	if H != F {
		goto h
	}
	if G == 1 {
		K = F
		goto i
	}
h:
	J = 2
	K = base.B2i32(H == J) & base.B2i32(G == J)
i:
	if K == 0 {
		f = h
		goto a
	}
	ac = *I(p.Add(a, v(u(d))+128))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 232, 4)))
	f = base.B2i32(ac != ad)
a:
	g = E
j:
	if g != 208 {
		goto k
	}
	ae = *I(p.Add(a, v(u(c))+12))
	j = ae + 248
	*I(p.Add(a, v(u(c))+12)) = j
	k = *I(p.Add(a, v(u(c))+8))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j-af != 3968 {
		d = j
		goto b
	}
	*I(p.Add(a, v(u(c))+8)) = k + 4
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = L
	d = L
	goto b
c:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = S + t&15*248
	goto d
e:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = W + z&15*248
	goto f
g:
	m.G0 = c + 16
	return
k:
	l = d + g
	N = l + 128
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	n = l0 + 32
	o = Fn32701(m, D, N, ag, n)
	a = m.M
	if o == n {
		goto l
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if ai <= ah {
		q = o
		goto m
	}
l:
	q = n
m:
	if q == l0+32 {
		goto n
	}
	O = 0
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l+44)), 0, 4)))
	if f&base.B2i32(aj == O) != 0 {
		P = O
		goto o
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	P = base.B2i32(ak == 1)
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(l+132)), 0, 1))) = b(P)
n:
	g = g + 104
	goto j
}
func Fn32660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, t, f, g, w, c, h, x, b, y, n, k, z, d, o, A i
	var B, C, q, D, r, E, e, s, F, G, H i
	var K j
	l = l0 + 16
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	f = l0 + 20
	g = Fn32679(m, l, l2, t, f)
	a = m.M
	if g == f {
		goto d
	}
	w = Fn31465(m, l2, g+16)
	a = m.M
	if w == 0 {
		c = g
		goto e
	}
d:
	c = f
e:
	if c == l0+20 {
		goto a
	}
	h = c + 28
	x = m.G0
	b = x - 16
	m.G0 = b
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if 0 < y {
		goto b
	}
	if l3 != -1 {
		k = l3
		goto f
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = n + 1
	k = n
f:
	*I(p.Add(a, u(h))) = k
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	d = z
g:
	if d == c+36 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	q = B + C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(q)>>2)&1073741820)), 0, 4)))
	r = D + q&15*248
	E = Fn32659(m, l0, r)
	a = m.M
	if E == 0 {
		goto c
	}
	e = 0
h:
	if e == 208 {
		goto c
	}
	s = r + e
	F = *I(p.Add(a, base.MemoryEA(m, v(u(s+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = F
	K = *J(p.Add(a, base.MemoryEA(m, v(u(s+44)), 0, 8)))
	*J(p.Add(a, v(u(b))+4)) = K
	G = Fn31568(m, b+4, l2)
	a = m.M
	if G == 0 {
		goto i
	}
	Fn32660(m, l0, l1, b+4, k)
	a = m.M
i:
	e = e + 104
	goto h
a:
	return
b:
	m.G0 = b + 16
	goto a
c:
	H = Fn31077(m, d)
	a = m.M
	d = H
	goto g
}
func Fn33480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, c, r, d, e, s, f, b, t, w, g, h, k, l, n, x i
	var y, o i
	var z, A, B, C, D, E j
	q = m.G0
	c = q - 80
	m.G0 = c
	if l0 != l1 {
		goto b
	}
	o = l2
c:
	m.G0 = c + 80
	return o
b:
	Fn33481(m, l0, l1, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = l0 + 24
	e = l0 + 8
	s = base.I32_div_s(l1-l0, i(80))
	f = c + 64
	b = l1
d:
	if b == l2 {
		goto e
	}
	t = Fn33469(m, l3, b, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto f
	}
	g = c + 72
	h = b + 16
	z = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = z
	k = b + 8
	A = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = A
	l = b + 24
	base.MemoryCopy(m, c+8, l, i(52))
	n = l0 + 16
	B = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(h))) = B
	C = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(k))) = C
	base.MemoryCopy(m, l, d, i(52))
	D = *J(p.Add(a, u(g)))
	*J(p.Add(a, u(n))) = D
	E = *J(p.Add(a, u(f)))
	*J(p.Add(a, u(e))) = E
	base.MemoryCopy(m, d, c+8, i(52))
	Fn33482(m, l0, l3, s, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	b = b + 80
	goto d
a:
	return 0
e:
	Fn33483(m, l0, l1, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = b
	goto c
}
func Fn33496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, b, F, o, k, G, d, q, H, K, L, r, N, c, s, O i
	var e, f, t, P, Q, R, w, g, x, h, y, S, T, z, A, C i
	var U, l, n, V, D i
	var W j
	E = m.G0
	b = E - 16
	m.G0 = b
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < F {
		goto b
	}
	if l4 != -1 {
		k = l4
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = o + 1
	k = o
e:
	*I(p.Add(a, u(l3))) = k
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	d = G
f:
	if d == l3+8 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	r = K + L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(u(r)>>2)&1073741820)), 0, 4)))
	c = N + r&15*248
	s = 0
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	if O != 0 {
		g = s
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4)))
	f = *I(p.Add(a, v(u(c))+40))
	if f != 3 {
		goto g
	}
	if e == 3 {
		g = s
		goto a
	}
g:
	t = 0
	P = *I(p.Add(a, v(u(c))+32))
	if t < P {
		goto h
	}
	Q = Fn33511(m, l0, c)
	a = m.M
	x = Q ^ 1
i:
	if x == 0 {
		goto c
	}
	h = 0
j:
	if h == 208 {
		goto c
	}
	y = c + h
	S = *I(p.Add(a, base.MemoryEA(m, v(u(y+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = S
	W = *J(p.Add(a, base.MemoryEA(m, v(u(y+44)), 0, 8)))
	*J(p.Add(a, v(u(b))+4)) = W
	T = Fn31588(m, b+4, l2)
	a = m.M
	if T^1 == 0 {
		goto d
	}
	z = b + 4
	A = Fn33524(m, l0+16, z)
	a = m.M
	if A == l0+20 {
		goto d
	}
	Fn33496(m, l0, l1, z, A+28, k)
	a = m.M
d:
	h = h + 104
	goto j
b:
	m.G0 = b + 16
	return
c:
	C = *I(p.Add(a, v(u(d))+4))
	if C == 0 {
		goto k
	}
	U = Fn31424(m, C)
	a = m.M
	D = U
l:
	d = D
	goto f
a:
	x = g
	goto i
h:
	R = base.B2i32(f != 2)
	if f != 2 {
		goto m
	}
	if e == 2 {
		g = t
		goto a
	}
m:
	w = 1
	g = (R | base.B2i32(e != w)) & (base.B2i32(f != w) | base.B2i32(e != 2))
	goto a
k:
	l = d
n:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != V {
		l = n
		goto n
	}
	D = n
	goto l
}
func Fn33500(m *base.Module, l0 int32) {
	a := m.M
	var Q, c, r, e, s, t, w, R, S, x, y, T, U, z, A, V i
	var W, C, D, X, d, Y, E, Z, aa, h, ab, F, G, H, J, K i
	var ac, ad, f, g, ae, j, k, af, L, l, N, ag, n, o, ah, ai i
	var q, O, aj, ak, P i
	Q = m.G0
	c = Q - 16
	m.G0 = c
	r = c + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	w = s + i(u(t)>>2)&1073741820
	R = *I(p.Add(a, v(u(e))+8))
	if R != s {
		goto c
	}
	x = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = x
	*I(p.Add(a, u(r))) = w
	y = *I(p.Add(a, v(u(e))+4))
	T = *I(p.Add(a, v(u(e))+16))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	z = T + U
	A = y + i(u(z)>>2)&1073741820
	V = *I(p.Add(a, v(u(e))+8))
	if V != y {
		goto e
	}
	C = 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = C
	*I(p.Add(a, u(c))) = A
	D = l0 + 28
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = X
b:
	Y = *I(p.Add(a, v(u(c))+4))
	if d == Y {
		goto g
	}
	E = 0
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 4)))
	if Z == aa {
		f = E
		goto a
	}
	h = 0
	ab = *I(p.Add(a, v(u(d))+32))
	if h < ab {
		f = h
		goto a
	}
	F = 1
	G = *I(p.Add(a, v(u(d))+144))
	H = *I(p.Add(a, v(u(d))+40))
	if H != F {
		goto h
	}
	if G == 1 {
		K = F
		goto i
	}
h:
	J = 2
	K = base.B2i32(H == J) & base.B2i32(G == J)
i:
	if K == 0 {
		f = h
		goto a
	}
	ac = *I(p.Add(a, v(u(d))+128))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 232, 4)))
	f = base.B2i32(ac != ad)
a:
	g = E
j:
	if g != 208 {
		goto k
	}
	ae = *I(p.Add(a, v(u(c))+12))
	j = ae + 248
	*I(p.Add(a, v(u(c))+12)) = j
	k = *I(p.Add(a, v(u(c))+8))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j-af != 3968 {
		d = j
		goto b
	}
	*I(p.Add(a, v(u(c))+8)) = k + 4
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = L
	d = L
	goto b
c:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = S + t&15*248
	goto d
e:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = W + z&15*248
	goto f
g:
	m.G0 = c + 16
	return
k:
	l = d + g
	N = l + 128
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	n = l0 + 32
	o = Fn33547(m, D, N, ag, n)
	a = m.M
	if o == n {
		goto l
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if ai <= ah {
		q = o
		goto m
	}
l:
	q = n
m:
	if q == l0+32 {
		goto n
	}
	O = 0
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l+44)), 0, 4)))
	if f&base.B2i32(aj == O) != 0 {
		P = O
		goto o
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	P = base.B2i32(ak == 1)
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(l+132)), 0, 1))) = b(P)
n:
	g = g + 104
	goto j
}
func Fn33506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, t, f, g, w, c, h, x, b, y, n, k, z, d, o, A i
	var B, C, q, D, r, E, e, s, F, G, H i
	var K j
	l = l0 + 16
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	f = l0 + 20
	g = Fn33525(m, l, l2, t, f)
	a = m.M
	if g == f {
		goto d
	}
	w = Fn31465(m, l2, g+16)
	a = m.M
	if w == 0 {
		c = g
		goto e
	}
d:
	c = f
e:
	if c == l0+20 {
		goto a
	}
	h = c + 28
	x = m.G0
	b = x - 16
	m.G0 = b
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if 0 < y {
		goto b
	}
	if l3 != -1 {
		k = l3
		goto f
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = n + 1
	k = n
f:
	*I(p.Add(a, u(h))) = k
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	d = z
g:
	if d == c+36 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	q = B + C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(q)>>2)&1073741820)), 0, 4)))
	r = D + q&15*248
	E = Fn33505(m, l0, r)
	a = m.M
	if E == 0 {
		goto c
	}
	e = 0
h:
	if e == 208 {
		goto c
	}
	s = r + e
	F = *I(p.Add(a, base.MemoryEA(m, v(u(s+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = F
	K = *J(p.Add(a, base.MemoryEA(m, v(u(s+44)), 0, 8)))
	*J(p.Add(a, v(u(b))+4)) = K
	G = Fn31568(m, b+4, l2)
	a = m.M
	if G == 0 {
		goto i
	}
	Fn33506(m, l0, l1, b+4, k)
	a = m.M
i:
	e = e + 104
	goto h
a:
	return
b:
	m.G0 = b + 16
	goto a
c:
	H = Fn31077(m, d)
	a = m.M
	d = H
	goto g
}
func Fn33963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, b, F, o, k, G, d, q, H, K, L, r, N, c, s, O i
	var e, f, t, P, Q, R, w, g, x, h, y, S, T, z, A, C i
	var U, l, n, V, D i
	var W j
	E = m.G0
	b = E - 16
	m.G0 = b
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < F {
		goto b
	}
	if l4 != -1 {
		k = l4
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = o + 1
	k = o
e:
	*I(p.Add(a, u(l3))) = k
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	d = G
f:
	if d == l3+8 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	r = K + L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(u(r)>>2)&1073741820)), 0, 4)))
	c = N + r&15*248
	s = 0
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	if O != 0 {
		g = s
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4)))
	f = *I(p.Add(a, v(u(c))+40))
	if f != 3 {
		goto g
	}
	if e == 3 {
		g = s
		goto a
	}
g:
	t = 0
	P = *I(p.Add(a, v(u(c))+32))
	if t < P {
		goto h
	}
	Q = Fn33978(m, l0, c)
	a = m.M
	x = Q ^ 1
i:
	if x == 0 {
		goto c
	}
	h = 0
j:
	if h == 208 {
		goto c
	}
	y = c + h
	S = *I(p.Add(a, base.MemoryEA(m, v(u(y+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = S
	W = *J(p.Add(a, base.MemoryEA(m, v(u(y+44)), 0, 8)))
	*J(p.Add(a, v(u(b))+4)) = W
	T = Fn31588(m, b+4, l2)
	a = m.M
	if T^1 == 0 {
		goto d
	}
	z = b + 4
	A = Fn33991(m, l0+16, z)
	a = m.M
	if A == l0+20 {
		goto d
	}
	Fn33963(m, l0, l1, z, A+28, k)
	a = m.M
d:
	h = h + 104
	goto j
b:
	m.G0 = b + 16
	return
c:
	C = *I(p.Add(a, v(u(d))+4))
	if C == 0 {
		goto k
	}
	U = Fn31424(m, C)
	a = m.M
	D = U
l:
	d = D
	goto f
a:
	x = g
	goto i
h:
	R = base.B2i32(f != 2)
	if f != 2 {
		goto m
	}
	if e == 2 {
		g = t
		goto a
	}
m:
	w = 1
	g = (R | base.B2i32(e != w)) & (base.B2i32(f != w) | base.B2i32(e != 2))
	goto a
k:
	l = d
n:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != V {
		l = n
		goto n
	}
	D = n
	goto l
}
func Fn33967(m *base.Module, l0 int32) {
	a := m.M
	var Q, c, r, e, s, t, w, R, S, x, y, T, U, z, A, V i
	var W, C, D, X, d, Y, E, Z, aa, h, ab, F, G, H, J, K i
	var ac, ad, f, g, ae, j, k, af, L, l, N, ag, n, o, ah, ai i
	var q, O, aj, ak, P i
	Q = m.G0
	c = Q - 16
	m.G0 = c
	r = c + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	w = s + i(u(t)>>2)&1073741820
	R = *I(p.Add(a, v(u(e))+8))
	if R != s {
		goto c
	}
	x = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = x
	*I(p.Add(a, u(r))) = w
	y = *I(p.Add(a, v(u(e))+4))
	T = *I(p.Add(a, v(u(e))+16))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	z = T + U
	A = y + i(u(z)>>2)&1073741820
	V = *I(p.Add(a, v(u(e))+8))
	if V != y {
		goto e
	}
	C = 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = C
	*I(p.Add(a, u(c))) = A
	D = l0 + 28
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = X
b:
	Y = *I(p.Add(a, v(u(c))+4))
	if d == Y {
		goto g
	}
	E = 0
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 4)))
	if Z == aa {
		f = E
		goto a
	}
	h = 0
	ab = *I(p.Add(a, v(u(d))+32))
	if h < ab {
		f = h
		goto a
	}
	F = 1
	G = *I(p.Add(a, v(u(d))+144))
	H = *I(p.Add(a, v(u(d))+40))
	if H != F {
		goto h
	}
	if G == 1 {
		K = F
		goto i
	}
h:
	J = 2
	K = base.B2i32(H == J) & base.B2i32(G == J)
i:
	if K == 0 {
		f = h
		goto a
	}
	ac = *I(p.Add(a, v(u(d))+128))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 232, 4)))
	f = base.B2i32(ac != ad)
a:
	g = E
j:
	if g != 208 {
		goto k
	}
	ae = *I(p.Add(a, v(u(c))+12))
	j = ae + 248
	*I(p.Add(a, v(u(c))+12)) = j
	k = *I(p.Add(a, v(u(c))+8))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j-af != 3968 {
		d = j
		goto b
	}
	*I(p.Add(a, v(u(c))+8)) = k + 4
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = L
	d = L
	goto b
c:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = S + t&15*248
	goto d
e:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = W + z&15*248
	goto f
g:
	m.G0 = c + 16
	return
k:
	l = d + g
	N = l + 128
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	n = l0 + 32
	o = Fn34014(m, D, N, ag, n)
	a = m.M
	if o == n {
		goto l
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if ai <= ah {
		q = o
		goto m
	}
l:
	q = n
m:
	if q == l0+32 {
		goto n
	}
	O = 0
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l+44)), 0, 4)))
	if f&base.B2i32(aj == O) != 0 {
		P = O
		goto o
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	P = base.B2i32(ak == 1)
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(l+132)), 0, 1))) = b(P)
n:
	g = g + 104
	goto j
}
func Fn33973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, t, f, g, w, c, h, x, b, y, n, k, z, d, o, A i
	var B, C, q, D, r, E, e, s, F, G, H i
	var K j
	l = l0 + 16
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	f = l0 + 20
	g = Fn33992(m, l, l2, t, f)
	a = m.M
	if g == f {
		goto d
	}
	w = Fn31465(m, l2, g+16)
	a = m.M
	if w == 0 {
		c = g
		goto e
	}
d:
	c = f
e:
	if c == l0+20 {
		goto a
	}
	h = c + 28
	x = m.G0
	b = x - 16
	m.G0 = b
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if 0 < y {
		goto b
	}
	if l3 != -1 {
		k = l3
		goto f
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = n + 1
	k = n
f:
	*I(p.Add(a, u(h))) = k
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	d = z
g:
	if d == c+36 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	q = B + C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(q)>>2)&1073741820)), 0, 4)))
	r = D + q&15*248
	E = Fn33972(m, l0, r)
	a = m.M
	if E == 0 {
		goto c
	}
	e = 0
h:
	if e == 208 {
		goto c
	}
	s = r + e
	F = *I(p.Add(a, base.MemoryEA(m, v(u(s+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = F
	K = *J(p.Add(a, base.MemoryEA(m, v(u(s+44)), 0, 8)))
	*J(p.Add(a, v(u(b))+4)) = K
	G = Fn31568(m, b+4, l2)
	a = m.M
	if G == 0 {
		goto i
	}
	Fn33973(m, l0, l1, b+4, k)
	a = m.M
i:
	e = e + 104
	goto h
a:
	return
b:
	m.G0 = b + 16
	goto a
c:
	H = Fn31077(m, d)
	a = m.M
	d = H
	goto g
}
func Fn34488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, b, F, o, k, G, d, q, H, K, L, r, N, c, s, O i
	var e, f, t, P, Q, R, w, g, x, h, y, S, T, z, A, C i
	var U, l, n, V, D i
	var W j
	E = m.G0
	b = E - 16
	m.G0 = b
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < F {
		goto b
	}
	if l4 != -1 {
		k = l4
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = o + 1
	k = o
e:
	*I(p.Add(a, u(l3))) = k
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	d = G
f:
	if d == l3+8 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	r = K + L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(u(r)>>2)&1073741820)), 0, 4)))
	c = N + r&15*248
	s = 0
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	if O != 0 {
		g = s
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4)))
	f = *I(p.Add(a, v(u(c))+40))
	if f != 3 {
		goto g
	}
	if e == 3 {
		g = s
		goto a
	}
g:
	t = 0
	P = *I(p.Add(a, v(u(c))+32))
	if t < P {
		goto h
	}
	Q = Fn34503(m, l0, c)
	a = m.M
	x = Q ^ 1
i:
	if x == 0 {
		goto c
	}
	h = 0
j:
	if h == 208 {
		goto c
	}
	y = c + h
	S = *I(p.Add(a, base.MemoryEA(m, v(u(y+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = S
	W = *J(p.Add(a, base.MemoryEA(m, v(u(y+44)), 0, 8)))
	*J(p.Add(a, v(u(b))+4)) = W
	T = Fn31588(m, b+4, l2)
	a = m.M
	if T^1 == 0 {
		goto d
	}
	z = b + 4
	A = Fn34516(m, l0+16, z)
	a = m.M
	if A == l0+20 {
		goto d
	}
	Fn34488(m, l0, l1, z, A+28, k)
	a = m.M
d:
	h = h + 104
	goto j
b:
	m.G0 = b + 16
	return
c:
	C = *I(p.Add(a, v(u(d))+4))
	if C == 0 {
		goto k
	}
	U = Fn31424(m, C)
	a = m.M
	D = U
l:
	d = D
	goto f
a:
	x = g
	goto i
h:
	R = base.B2i32(f != 2)
	if f != 2 {
		goto m
	}
	if e == 2 {
		g = t
		goto a
	}
m:
	w = 1
	g = (R | base.B2i32(e != w)) & (base.B2i32(f != w) | base.B2i32(e != 2))
	goto a
k:
	l = d
n:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != V {
		l = n
		goto n
	}
	D = n
	goto l
}
func Fn34492(m *base.Module, l0 int32) {
	a := m.M
	var Q, c, r, e, s, t, w, R, S, x, y, T, U, z, A, V i
	var W, C, D, X, d, Y, E, Z, aa, h, ab, F, G, H, J, K i
	var ac, ad, f, g, ae, j, k, af, L, l, N, ag, n, o, ah, ai i
	var q, O, aj, ak, P i
	Q = m.G0
	c = Q - 16
	m.G0 = c
	r = c + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	w = s + i(u(t)>>2)&1073741820
	R = *I(p.Add(a, v(u(e))+8))
	if R != s {
		goto c
	}
	x = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = x
	*I(p.Add(a, u(r))) = w
	y = *I(p.Add(a, v(u(e))+4))
	T = *I(p.Add(a, v(u(e))+16))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	z = T + U
	A = y + i(u(z)>>2)&1073741820
	V = *I(p.Add(a, v(u(e))+8))
	if V != y {
		goto e
	}
	C = 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = C
	*I(p.Add(a, u(c))) = A
	D = l0 + 28
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = X
b:
	Y = *I(p.Add(a, v(u(c))+4))
	if d == Y {
		goto g
	}
	E = 0
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 4)))
	if Z == aa {
		f = E
		goto a
	}
	h = 0
	ab = *I(p.Add(a, v(u(d))+32))
	if h < ab {
		f = h
		goto a
	}
	F = 1
	G = *I(p.Add(a, v(u(d))+144))
	H = *I(p.Add(a, v(u(d))+40))
	if H != F {
		goto h
	}
	if G == 1 {
		K = F
		goto i
	}
h:
	J = 2
	K = base.B2i32(H == J) & base.B2i32(G == J)
i:
	if K == 0 {
		f = h
		goto a
	}
	ac = *I(p.Add(a, v(u(d))+128))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 232, 4)))
	f = base.B2i32(ac != ad)
a:
	g = E
j:
	if g != 208 {
		goto k
	}
	ae = *I(p.Add(a, v(u(c))+12))
	j = ae + 248
	*I(p.Add(a, v(u(c))+12)) = j
	k = *I(p.Add(a, v(u(c))+8))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j-af != 3968 {
		d = j
		goto b
	}
	*I(p.Add(a, v(u(c))+8)) = k + 4
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = L
	d = L
	goto b
c:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = S + t&15*248
	goto d
e:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = W + z&15*248
	goto f
g:
	m.G0 = c + 16
	return
k:
	l = d + g
	N = l + 128
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	n = l0 + 32
	o = Fn34539(m, D, N, ag, n)
	a = m.M
	if o == n {
		goto l
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if ai <= ah {
		q = o
		goto m
	}
l:
	q = n
m:
	if q == l0+32 {
		goto n
	}
	O = 0
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l+44)), 0, 4)))
	if f&base.B2i32(aj == O) != 0 {
		P = O
		goto o
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	P = base.B2i32(ak == 1)
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(l+132)), 0, 1))) = b(P)
n:
	g = g + 104
	goto j
}
func Fn34498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, t, f, g, w, c, h, x, b, y, n, k, z, d, o, A i
	var B, C, q, D, r, E, e, s, F, G, H i
	var K j
	l = l0 + 16
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	f = l0 + 20
	g = Fn34517(m, l, l2, t, f)
	a = m.M
	if g == f {
		goto d
	}
	w = Fn31465(m, l2, g+16)
	a = m.M
	if w == 0 {
		c = g
		goto e
	}
d:
	c = f
e:
	if c == l0+20 {
		goto a
	}
	h = c + 28
	x = m.G0
	b = x - 16
	m.G0 = b
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if 0 < y {
		goto b
	}
	if l3 != -1 {
		k = l3
		goto f
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = n + 1
	k = n
f:
	*I(p.Add(a, u(h))) = k
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	d = z
g:
	if d == c+36 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	q = B + C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(q)>>2)&1073741820)), 0, 4)))
	r = D + q&15*248
	E = Fn34497(m, l0, r)
	a = m.M
	if E == 0 {
		goto c
	}
	e = 0
h:
	if e == 208 {
		goto c
	}
	s = r + e
	F = *I(p.Add(a, base.MemoryEA(m, v(u(s+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = F
	K = *J(p.Add(a, base.MemoryEA(m, v(u(s+44)), 0, 8)))
	*J(p.Add(a, v(u(b))+4)) = K
	G = Fn31568(m, b+4, l2)
	a = m.M
	if G == 0 {
		goto i
	}
	Fn34498(m, l0, l1, b+4, k)
	a = m.M
i:
	e = e + 104
	goto h
a:
	return
b:
	m.G0 = b + 16
	goto a
c:
	H = Fn31077(m, d)
	a = m.M
	d = H
	goto g
}
func Fn34634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, b, F, o, k, G, d, q, H, K, L, r, N, c, s, O i
	var e, f, t, P, Q, R, w, g, x, h, y, S, T, z, A, C i
	var U, l, n, V, D i
	var W j
	E = m.G0
	b = E - 16
	m.G0 = b
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < F {
		goto b
	}
	if l4 != -1 {
		k = l4
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = o + 1
	k = o
e:
	*I(p.Add(a, u(l3))) = k
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	d = G
f:
	if d == l3+8 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	r = K + L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(u(r)>>2)&1073741820)), 0, 4)))
	c = N + r&15*248
	s = 0
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	if O != 0 {
		g = s
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4)))
	f = *I(p.Add(a, v(u(c))+40))
	if f != 3 {
		goto g
	}
	if e == 3 {
		g = s
		goto a
	}
g:
	t = 0
	P = *I(p.Add(a, v(u(c))+32))
	if t < P {
		goto h
	}
	Q = Fn34649(m, l0, c)
	a = m.M
	x = Q ^ 1
i:
	if x == 0 {
		goto c
	}
	h = 0
j:
	if h == 208 {
		goto c
	}
	y = c + h
	S = *I(p.Add(a, base.MemoryEA(m, v(u(y+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = S
	W = *J(p.Add(a, base.MemoryEA(m, v(u(y+44)), 0, 8)))
	*J(p.Add(a, v(u(b))+4)) = W
	T = Fn31588(m, b+4, l2)
	a = m.M
	if T^1 == 0 {
		goto d
	}
	z = b + 4
	A = Fn34662(m, l0+16, z)
	a = m.M
	if A == l0+20 {
		goto d
	}
	Fn34634(m, l0, l1, z, A+28, k)
	a = m.M
d:
	h = h + 104
	goto j
b:
	m.G0 = b + 16
	return
c:
	C = *I(p.Add(a, v(u(d))+4))
	if C == 0 {
		goto k
	}
	U = Fn31424(m, C)
	a = m.M
	D = U
l:
	d = D
	goto f
a:
	x = g
	goto i
h:
	R = base.B2i32(f != 2)
	if f != 2 {
		goto m
	}
	if e == 2 {
		g = t
		goto a
	}
m:
	w = 1
	g = (R | base.B2i32(e != w)) & (base.B2i32(f != w) | base.B2i32(e != 2))
	goto a
k:
	l = d
n:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != V {
		l = n
		goto n
	}
	D = n
	goto l
}
func Fn34638(m *base.Module, l0 int32) {
	a := m.M
	var Q, c, r, e, s, t, w, R, S, x, y, T, U, z, A, V i
	var W, C, D, X, d, Y, E, Z, aa, h, ab, F, G, H, J, K i
	var ac, ad, f, g, ae, j, k, af, L, l, N, ag, n, o, ah, ai i
	var q, O, aj, ak, P i
	Q = m.G0
	c = Q - 16
	m.G0 = c
	r = c + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	w = s + i(u(t)>>2)&1073741820
	R = *I(p.Add(a, v(u(e))+8))
	if R != s {
		goto c
	}
	x = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = x
	*I(p.Add(a, u(r))) = w
	y = *I(p.Add(a, v(u(e))+4))
	T = *I(p.Add(a, v(u(e))+16))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	z = T + U
	A = y + i(u(z)>>2)&1073741820
	V = *I(p.Add(a, v(u(e))+8))
	if V != y {
		goto e
	}
	C = 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = C
	*I(p.Add(a, u(c))) = A
	D = l0 + 28
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = X
b:
	Y = *I(p.Add(a, v(u(c))+4))
	if d == Y {
		goto g
	}
	E = 0
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 4)))
	if Z == aa {
		f = E
		goto a
	}
	h = 0
	ab = *I(p.Add(a, v(u(d))+32))
	if h < ab {
		f = h
		goto a
	}
	F = 1
	G = *I(p.Add(a, v(u(d))+144))
	H = *I(p.Add(a, v(u(d))+40))
	if H != F {
		goto h
	}
	if G == 1 {
		K = F
		goto i
	}
h:
	J = 2
	K = base.B2i32(H == J) & base.B2i32(G == J)
i:
	if K == 0 {
		f = h
		goto a
	}
	ac = *I(p.Add(a, v(u(d))+128))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 232, 4)))
	f = base.B2i32(ac != ad)
a:
	g = E
j:
	if g != 208 {
		goto k
	}
	ae = *I(p.Add(a, v(u(c))+12))
	j = ae + 248
	*I(p.Add(a, v(u(c))+12)) = j
	k = *I(p.Add(a, v(u(c))+8))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j-af != 3968 {
		d = j
		goto b
	}
	*I(p.Add(a, v(u(c))+8)) = k + 4
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = L
	d = L
	goto b
c:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = S + t&15*248
	goto d
e:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = W + z&15*248
	goto f
g:
	m.G0 = c + 16
	return
k:
	l = d + g
	N = l + 128
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	n = l0 + 32
	o = Fn34685(m, D, N, ag, n)
	a = m.M
	if o == n {
		goto l
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if ai <= ah {
		q = o
		goto m
	}
l:
	q = n
m:
	if q == l0+32 {
		goto n
	}
	O = 0
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l+44)), 0, 4)))
	if f&base.B2i32(aj == O) != 0 {
		P = O
		goto o
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	P = base.B2i32(ak == 1)
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(l+132)), 0, 1))) = b(P)
n:
	g = g + 104
	goto j
}
func Fn34644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, t, f, g, w, c, h, x, b, y, n, k, z, d, o, A i
	var B, C, q, D, r, E, e, s, F, G, H i
	var K j
	l = l0 + 16
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	f = l0 + 20
	g = Fn34663(m, l, l2, t, f)
	a = m.M
	if g == f {
		goto d
	}
	w = Fn31465(m, l2, g+16)
	a = m.M
	if w == 0 {
		c = g
		goto e
	}
d:
	c = f
e:
	if c == l0+20 {
		goto a
	}
	h = c + 28
	x = m.G0
	b = x - 16
	m.G0 = b
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if 0 < y {
		goto b
	}
	if l3 != -1 {
		k = l3
		goto f
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = n + 1
	k = n
f:
	*I(p.Add(a, u(h))) = k
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	d = z
g:
	if d == c+36 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	q = B + C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(q)>>2)&1073741820)), 0, 4)))
	r = D + q&15*248
	E = Fn34643(m, l0, r)
	a = m.M
	if E == 0 {
		goto c
	}
	e = 0
h:
	if e == 208 {
		goto c
	}
	s = r + e
	F = *I(p.Add(a, base.MemoryEA(m, v(u(s+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = F
	K = *J(p.Add(a, base.MemoryEA(m, v(u(s+44)), 0, 8)))
	*J(p.Add(a, v(u(b))+4)) = K
	G = Fn31568(m, b+4, l2)
	a = m.M
	if G == 0 {
		goto i
	}
	Fn34644(m, l0, l1, b+4, k)
	a = m.M
i:
	e = e + 104
	goto h
a:
	return
b:
	m.G0 = b + 16
	goto a
c:
	H = Fn31077(m, d)
	a = m.M
	d = H
	goto g
}
func Fn34755(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, d, n, o, q, r, e, s, t, b, f, w, x, y, g, z i
	var A, B, C, D, E, F, c, G, H, J, K, L, N, O, P, Q i
	var R, S, h, k i
	var T, U j
	_, _, _ = s, O, R
	l = m.G0
	d = l - 32
	m.G0 = d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if n == o {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	b = q
e:
	f = l1 + -20
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if u(w) <= u(b) {
		goto f
	}
	Fn34756(m, b, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	h = b + 24
	*I(p.Add(a, v(u(l0))+32)) = h
	k = h
h:
	*I(p.Add(a, v(u(l0))+32)) = k
i:
	m.G0 = d + 32
	return
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if r != e {
		b = e
		goto e
	}
	s = Fn32755(m, l0+8, l1+-16)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto i
	}
a:
	return
f:
	g = l0 + 28
	z = *I(p.Add(a, v(u(l0))+28))
	A = base.I32_div_s(b-z, i(24))
	B = Fn33861(m, g, A+1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *I(p.Add(a, v(u(l0))+32))
	E = *I(p.Add(a, v(u(l0))+28))
	F = base.I32_div_s(D-E, i(24))
	c = Fn33862(m, d+12, B, F, l0+40)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn34756(m, H, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	K = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = K + 24
	Fn33864(m, g, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	Q = *I(p.Add(a, v(u(l0))+32))
	R = Fn33865(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = Q
	goto h
g:
	y = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = b
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
c:
	N = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	O = Fn33865(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
b:
	goto a
}
func Fn35159(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, k, c, l, n, o, q, r, s, e, f, t, w, x i
	var y, z i
	var A, B, d, C j
	_, _ = n, y
	g = m.G0
	b = g - 96
	m.G0 = b
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = A
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = B
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = 0
	*J(p.Add(a, v(u(b))+84)) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = h
c:
	if c != k {
		goto d
	}
	Fn35198(m, b+84, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn35156(m, b+84)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.G0 = b + 96
	return
b:
	c = c + 44
	goto c
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	y = Fn35156(m, b+84)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
e:
	return
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if q != r {
		e = 0
		goto f
	}
	s = Fn33137(m, c+28)
	a = m.M
	e = s
f:
	if e != 0 {
		goto b
	}
	d = 9221120237041090560
	*J(p.Add(a, v(u(b))+48)) = d
	*J(p.Add(a, v(u(b))+40)) = d
	*I(p.Add(a, v(u(b))+24)) = 10841468
	*J(p.Add(a, v(u(b))+72)) = d
	*J(p.Add(a, v(u(b))+64)) = d
	f = 10841392
	*I(p.Add(a, v(u(b))+32)) = f
	*I(p.Add(a, v(u(b))+56)) = f
	Fn35197(m, c, b+24, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn35161(m, b+84, b+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn36256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, f, G, H, K, s, t, L, N, h, O, b, ax, g, ay, az i
	var k, aA, aB, l, aC, aD, P, aE, aF, Q, aG, aH, aI, aJ, aK, aL i
	var aM, aN, w, aO, aP, R, aQ, d, S, T, U, V, W, aR, X, c i
	var Y, Z, aa, ab, x, n, ac, ad, ae, af, ag, y, ah, aS, ai, aj i
	var o, z, e, A, B, C, ak, al, am, an, D, q, ao, ap, aq, ar i
	var as, E, at, aT, aU, F, r, au, av i
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 j
	aw = m.G0
	f = aw - 80
	m.G0 = f
	if l0 != l1 {
		goto e
	}
	au = l2
f:
	m.G0 = f + 80
	return au
e:
	G = l1 - l0
	H = base.I32_div_s(G, i(80))
	if G < 81 {
		goto c
	}
	K = i(u(H+-2) >> 1)
	s = K
	t = l0 + K*80
g:
	if s < 0 {
		goto c
	}
	Fn36258(m, l0, l3, H, t)
	a = m.M
	s = s + -1
	t = t + -80
	goto g
h:
	L = l0 + 24
	N = l0 + 8
	h = base.I32_div_s(l1-l0, i(80))
	O = f + 64
	b = l1
i:
	if b == l2 {
		goto j
	}
	ax = m.G0
	g = ax - 16
	m.G0 = g
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	k = Fn29558(m, ay, az, b)
	a = m.M
	aA = *I(p.Add(a, u(l3)))
	aB = *I(p.Add(a, v(u(l3))+4))
	l = Fn29558(m, aA, aB, l0)
	a = m.M
	if k|l != 0 {
		goto k
	}
	aC = *I(p.Add(a, u(l3)))
	aD = *I(p.Add(a, v(u(l3))+4))
	P = Fn29555(m, aC, aD, b)
	a = m.M
	aE = *I(p.Add(a, u(l3)))
	aF = *I(p.Add(a, v(u(l3))+4))
	Q = Fn29555(m, aE, aF, l0)
	a = m.M
	if P == Q {
		goto l
	}
	d = base.B2i32(P < Q)
a:
	m.G0 = g + 16
	if d == 0 {
		goto m
	}
	S = f + 72
	T = b + 16
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = aV
	U = b + 8
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = aW
	V = b + 24
	base.MemoryCopy(m, f+8, V, i(52))
	W = l0 + 16
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	*J(p.Add(a, u(T))) = aX
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	*J(p.Add(a, u(U))) = aY
	base.MemoryCopy(m, V, L, i(52))
	aZ = *J(p.Add(a, u(S)))
	*J(p.Add(a, u(W))) = aZ
	a0 = *J(p.Add(a, u(O)))
	*J(p.Add(a, u(N))) = a0
	base.MemoryCopy(m, L, f+8, i(52))
	aR = m.G0
	X = 80
	c = aR - X
	m.G0 = c
	Y = base.I32_div_s(l0-l0, X)
	if h < 2 {
		goto b
	}
	Z = i(u(h+-2) >> 1)
	if Z < Y {
		goto b
	}
	aa = 1
	ab = Y << (uint(aa) % 32)
	x = ab | aa
	n = l0 + x*80
	ac = ab + 2
	if h <= ac {
		y = n
		ah = x
		goto n
	}
	ad = n + 80
	ae = Fn36246(m, l3, n, ad)
	a = m.M
	if ae != 0 {
		goto o
	}
	af = n
p:
	if ae != 0 {
		goto q
	}
	ag = x
r:
	y = af
	ah = ag
n:
	aS = Fn36246(m, l3, y, l0)
	a = m.M
	if aS != 0 {
		goto b
	}
	ai = 16
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(l0+ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ai)), 0, 8))) = a1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10841320
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = a2
	aj = c + 24
	base.MemoryCopy(m, aj, l0+24, i(52))
	z = l0
	A = y
	C = ah
	o = z
	e = A
	B = C
s:
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = a3
	ak = 16
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(e+ak)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+ak)), 0, 8))) = a4
	al = e + 24
	base.MemoryCopy(m, o+24, al, i(52))
	if Z < B {
		goto t
	}
	am = 1
	an = B << (uint(am) % 32)
	D = an | am
	q = l0 + D*80
	ao = an + 2
	if h <= ao {
		E = q
		at = D
		goto u
	}
	ap = q + 80
	aq = Fn36246(m, l3, q, ap)
	a = m.M
	if aq != 0 {
		goto v
	}
	ar = q
w:
	if aq != 0 {
		goto x
	}
	as = D
y:
	E = ar
	at = as
u:
	aT = Fn36246(m, l3, E, c)
	a = m.M
	if aT == 0 {
		z = e
		A = E
		C = at
		o = z
		e = A
		B = C
		goto s
	}
t:
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = a5
	av = 16
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(c+av)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+av)), 0, 8))) = a6
	base.MemoryCopy(m, al, aj, i(52))
b:
	m.G0 = c + 80
m:
	b = b + 80
	goto i
c:
	goto h
j:
	aU = base.I32_div_s(l1-l0, i(80))
	F = l1
	r = aU
z:
	if 1 < r {
		goto A
	}
	au = b
	goto f
k:
	if k != 0 {
		goto d
	}
	aH = *I(p.Add(a, u(l3)))
	aI = *I(p.Add(a, v(u(l3))+4))
	aJ = Fn29555(m, aH, aI, b)
	a = m.M
	if aJ != -1 {
		goto d
	}
	d = 1
	goto a
l:
	aG = Fn31539(m, g+15, b, l0)
	a = m.M
	d = aG
	goto a
d:
	if l != 0 {
		goto B
	}
	aK = *I(p.Add(a, u(l3)))
	aL = *I(p.Add(a, v(u(l3))+4))
	aM = Fn29555(m, aK, aL, l0)
	a = m.M
	if aM == -1 {
		d = 0
		goto a
	}
B:
	if k != l {
		d = base.B2i32(l < k)
		goto a
	}
	aN = *I(p.Add(a, v(u(l3))+4))
	w = Fn29558(m, aN, b, l0)
	a = m.M
	if w == 0 {
		aO = Fn31539(m, g+15, b, l0)
		a = m.M
		d = aO
		goto a
	}
	aP = *I(p.Add(a, v(u(l3))+4))
	R = Fn29558(m, aP, l0, b)
	a = m.M
	if w != 0-R {
		aQ = Fn31539(m, g+15, b, l0)
		a = m.M
		d = aQ
		goto a
	}
	d = base.B2i32(w < R)
	goto a
o:
	af = ad
	goto p
q:
	ag = ac
	goto r
v:
	ar = ap
	goto w
x:
	as = ao
	goto y
A:
	Fn36260(m, l0, F, l3, r)
	a = m.M
	F = F + -80
	r = r + -1
	goto z
}
func Fn36430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, c, r, d, e, s, f, b, t, w, g, h, k, l, n, x i
	var y, o i
	var z, A, B, C, D, E j
	q = m.G0
	c = q - 80
	m.G0 = c
	if l0 != l1 {
		goto b
	}
	o = l2
c:
	m.G0 = c + 80
	return o
b:
	Fn36431(m, l0, l1, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = l0 + 24
	e = l0 + 8
	s = base.I32_div_s(l1-l0, i(80))
	f = c + 64
	b = l1
d:
	if b == l2 {
		goto e
	}
	t = Fn36420(m, l3, b, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto f
	}
	g = c + 72
	h = b + 16
	z = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = z
	k = b + 8
	A = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = A
	l = b + 24
	base.MemoryCopy(m, c+8, l, i(52))
	n = l0 + 16
	B = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(h))) = B
	C = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(k))) = C
	base.MemoryCopy(m, l, d, i(52))
	D = *J(p.Add(a, u(g)))
	*J(p.Add(a, u(n))) = D
	E = *J(p.Add(a, u(f)))
	*J(p.Add(a, u(e))) = E
	base.MemoryCopy(m, d, c+8, i(52))
	Fn36432(m, l0, l3, s, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	b = b + 80
	goto d
a:
	return 0
e:
	Fn36433(m, l0, l1, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = b
	goto c
}
func Fn37059(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aH, l, K, L, N, o, b, O, h, P, Q, R, S, q, T, U i
	var f, V, W, X, Y, Z, aa, c, aI, ab, r, n, s, t, w, aJ i
	var aK, ac, ad, x, e, ae, k, af, ag, ah, ai, y, aj, ak, g, al i
	var am, an, ao, ap, aq, aL, aM, aN, aO, aP, aQ, aR i
	var ar, aS, z, aT, A, as, aU, at, aV, au, av, aW, B, aX, C, aw d
	var aY, ax, aZ, ay, az, a0, E, a1, F, aA, a2, aB, a3, aC, aD, a4 d
	var G, a5, H, aE, a6, aF, a7, aG d
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn j
	var bo j
	_, _, _, _ = aJ, aL, aO, aQ
	aH = m.G0
	l = aH - 32
	m.G0 = l
	if l1 < 2 {
		goto b
	}
	K = i(u(l1+-2) >> 1)
	L = l2 - l0
	if K < L>>5 {
		goto b
	}
	N = L >> 4
	o = N + 1
	b = l0 + o<<5
	O = N + 2
	if l1 <= O {
		f = b
		V = o
		goto d
	}
	h = b + 32
	ar = d(0)
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	*J(p.Add(a, v(u(b))+16)) = a8 | 2199023255552
	P = *I(p.Add(a, v(u(b))+8))
	if P == 0 {
		z = ar
		goto e
	}
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	z = aS
e:
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	*J(p.Add(a, v(u(h))+16)) = a9 | 2199023255552
	Q = *I(p.Add(a, v(u(h))+8))
	if Q == 0 {
		A = ar
		goto f
	}
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	A = aT
f:
	if base.F64_ne(z, A) != 0 {
		goto g
	}
	ba = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+16)) = ba | 2199023255552
	as = d(0)
	R = *I(p.Add(a, v(u(b))+8))
	if R == 0 {
		at = as
		goto h
	}
	aU = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
	at = aU
h:
	bb = *J(p.Add(a, v(u(h))+16))
	*J(p.Add(a, v(u(h))+16)) = bb | 2199023255552
	S = *I(p.Add(a, v(u(h))+8))
	if S == 0 {
		au = as
		goto i
	}
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8)))
	au = aV
i:
	q = base.F64_lt(at, au)
j:
	if q != 0 {
		goto k
	}
	T = b
l:
	if q != 0 {
		goto m
	}
	U = o
n:
	f = T
	V = U
d:
	av = d(0)
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*J(p.Add(a, v(u(f))+16)) = bc | 2199023255552
	W = *I(p.Add(a, v(u(f))+8))
	if W == 0 {
		B = av
		goto o
	}
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	B = aW
o:
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(l2))+16)) = bd | 2199023255552
	X = *I(p.Add(a, v(u(l2))+8))
	if X == 0 {
		C = av
		goto p
	}
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	C = aX
p:
	if base.F64_ne(B, C) != 0 {
		goto q
	}
	be = *J(p.Add(a, v(u(f))+16))
	*J(p.Add(a, v(u(f))+16)) = be | 2199023255552
	aw = d(0)
	Y = *I(p.Add(a, v(u(f))+8))
	if Y == 0 {
		ax = aw
		goto r
	}
	aY = *D(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 8)))
	ax = aY
r:
	bf = *J(p.Add(a, v(u(l2))+16))
	*J(p.Add(a, v(u(l2))+16)) = bf | 2199023255552
	Z = *I(p.Add(a, v(u(l2))+8))
	if Z == 0 {
		ay = aw
		goto s
	}
	aZ = *D(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 8)))
	ay = aZ
s:
	aa = base.F64_lt(ax, ay)
t:
	if aa != 0 {
		goto b
	}
	c = Fn23507(m, l, l2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	r = l2
	s = f
	w = V
	ab = r
	n = s
	t = w
u:
	aJ = Fn23509(m, ab, n)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	if K < t {
		goto v
	}
	ac = 1
	ad = t << (uint(ac) % 32)
	x = ad | ac
	e = l0 + x<<5
	ae = ad + 2
	if l1 <= ae {
		g = e
		al = x
		goto w
	}
	k = e + 32
	az = d(0)
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*J(p.Add(a, v(u(e))+16)) = bg | 2199023255552
	af = *I(p.Add(a, v(u(e))+8))
	if af == 0 {
		E = az
		goto x
	}
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	E = a0
x:
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	*J(p.Add(a, v(u(k))+16)) = bh | 2199023255552
	ag = *I(p.Add(a, v(u(k))+8))
	if ag == 0 {
		F = az
		goto y
	}
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	F = a1
y:
	if base.F64_ne(E, F) != 0 {
		goto z
	}
	bi = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, v(u(e))+16)) = bi | 2199023255552
	aA = d(0)
	ah = *I(p.Add(a, v(u(e))+8))
	if ah == 0 {
		aB = aA
		goto A
	}
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 8)))
	aB = a2
A:
	bj = *J(p.Add(a, v(u(k))+16))
	*J(p.Add(a, v(u(k))+16)) = bj | 2199023255552
	ai = *I(p.Add(a, v(u(k))+8))
	if ai == 0 {
		aC = aA
		goto B
	}
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 8)))
	aC = a3
B:
	y = base.F64_lt(aB, aC)
C:
	if y != 0 {
		goto D
	}
	aj = e
E:
	if y != 0 {
		goto F
	}
	ak = x
G:
	g = aj
	al = ak
w:
	aD = d(0)
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*J(p.Add(a, v(u(g))+16)) = bk | 2199023255552
	am = *I(p.Add(a, v(u(g))+8))
	if am == 0 {
		G = aD
		goto H
	}
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	G = a4
H:
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, v(u(c))+16)) = bl | 2199023255552
	an = *I(p.Add(a, v(u(c))+8))
	if an == 0 {
		H = aD
		goto I
	}
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	H = a5
I:
	if base.F64_ne(G, H) != 0 {
		goto J
	}
	bm = *J(p.Add(a, v(u(g))+16))
	*J(p.Add(a, v(u(g))+16)) = bm | 2199023255552
	aE = d(0)
	ao = *I(p.Add(a, v(u(g))+8))
	if ao == 0 {
		aF = aE
		goto K
	}
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 8)))
	aF = a6
K:
	bn = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+16)) = bn | 2199023255552
	ap = *I(p.Add(a, v(u(c))+8))
	if ap == 0 {
		aG = aE
		goto L
	}
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 8)))
	aG = a7
L:
	aq = base.F64_lt(aF, aG)
M:
	if aq == 0 {
		r = n
		s = g
		w = al
		ab = r
		n = s
		t = w
		goto u
	}
v:
	aL = Fn23509(m, n, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	aQ = Fn23508(m, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
b:
	m.G0 = l + 32
	return
g:
	q = base.F64_lt(z, A)
	goto j
k:
	T = h
	goto l
m:
	U = O
	goto n
q:
	aa = base.F64_lt(B, C)
	goto t
a:
	return
c:
	aN = i(m.ExcTag)
	bo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = l
	aO = Fn23508(m, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(bo)
		m.ExcPending = 1
	}
	goto a
z:
	y = base.F64_lt(E, F)
	goto C
D:
	aj = k
	goto E
F:
	ak = ae
	goto G
J:
	aq = base.F64_lt(G, H)
	goto M
}
func Fn37851(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, d, c, z, A, C, D, k, l, E, F, f, e, g, n i
	var o, h, q, j, r, s, t, G, H, K, L, N, O, P, Q, R i
	var S, T, U, V, W, X, w i
	x = 0
	y = m.G0
	d = y - 48
	m.G0 = d
	c = Fn29445(m, d+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l2
	*B(p.Add(a, v(u(c))+9)) = b(x)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = 4708583521799411664
	*J(p.Add(a, v(u(d))+24)) = 4708606483430899712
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
	V = i(*B(p.Add(a, v(u(c))+9)))
	if V != 0 {
		w = 0
		goto e
	}
	W = *I(p.Add(a, v(u(c))+12))
	X = Fn37966(m, W, c)
	a = m.M
	w = X
e:
	m.G0 = d + 48
	return w
d:
	k = d + 46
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
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 46, 1))))
	if G != 1 {
		goto h
	}
	H = i(*B(p.Add(a, u(c))))
	if 245 < u((H+-58)&255) {
		goto i
	}
	K = 48
	*B(p.Add(a, u(c))) = b(K)
i:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if L != 1 {
		goto a
	}
	N = i(*B(p.Add(a, v(u(c))+6)))
	if 245 < u((N+-58)&255) {
		goto a
	}
	O = 48
	*B(p.Add(a, v(u(c))+6)) = b(O)
a:
	T = i(*B(p.Add(a, v(u(c))+8)))
	if 247 < u((T+-58)&255) {
		goto b
	}
	U = 50
	*B(p.Add(a, v(u(c))+8)) = b(U)
	goto b
j:
	s = n
	t = r
	goto g
f:
	n = 1
	o = Fn29296(m, l0, e)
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
	P = i(*B(p.Add(a, v(u(c))+2)))
	if 245 < u((P+-58)&255) {
		goto o
	}
	Q = 48
	*B(p.Add(a, v(u(c))+2)) = b(Q)
o:
	R = i(*B(p.Add(a, v(u(c))+6)))
	if 245 < u((R+-58)&255) {
		goto a
	}
	S = 48
	*B(p.Add(a, v(u(c))+6)) = b(S)
	goto a
}
func Fn38842(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aE, y, d, z, A, B, C, n, b, D, o, E, F, aF, aG, G i
	var H, aH, aI, J, K, aJ, L, N, aK, O, aL, g, P, Q, e, R i
	var S, T, U, aM, aN, V, W, X, aO, aP, Y, Z, aQ, aa, ab, aR i
	var ac, aS, j, ad, q, k, r, s, t, ae, af, w, c, ag, x, ah i
	var ai, aT, aU, aj, ak, aV, aW, al, am, aX, an, ao, aY, ap, aZ, h i
	var aq, ar, f, as, at, au, av, a0, a1, aw, ax, ay, a2, a3, az, aA i
	var a4, aB, aC, a5, aD, a6, l i
	aE = m.G0
	y = 160
	d = aE - y
	m.G0 = d
	z = base.I32_div_s(l2-l0, y)
	if l1 < 2 {
		goto a
	}
	A = i(u(l1+-2) >> 1)
	if A < z {
		goto a
	}
	B = 1
	C = z << (uint(B) % 32)
	n = C | B
	b = l0 + n*160
	D = C + 2
	if l1 <= D {
		e = b
		R = n
		goto j
	}
	o = b + 160
	E = b + 100
	F = b + 260
	aF = Fn29683(m, E, F)
	a = m.M
	if aF == 0 {
		goto k
	}
	g = 1
b:
	if g != 0 {
		goto l
	}
	P = b
m:
	if g != 0 {
		goto n
	}
	Q = n
o:
	e = P
	R = Q
j:
	S = 100
	T = e + S
	U = l2 + S
	aM = Fn29683(m, T, U)
	a = m.M
	if aM == 0 {
		goto p
	}
	j = 1
c:
	if j != 0 {
		goto a
	}
	base.MemoryCopy(m, d, l2, i(160))
	q = l2
	r = e
	t = R
	ad = q
	k = r
	s = t
q:
	base.MemoryCopy(m, ad, k, i(160))
	if A < s {
		goto r
	}
	ae = 1
	af = s << (uint(ae) % 32)
	w = af | ae
	c = l0 + w*160
	ag = af + 2
	if l1 <= ag {
		f = c
		as = w
		goto s
	}
	x = c + 160
	ah = c + 100
	ai = c + 260
	aT = Fn29683(m, ah, ai)
	a = m.M
	if aT == 0 {
		goto t
	}
	h = 1
d:
	if h != 0 {
		goto u
	}
	aq = c
v:
	if h != 0 {
		goto w
	}
	ar = w
x:
	f = aq
	as = ar
s:
	at = 100
	au = f + at
	av = d + at
	a0 = Fn29683(m, au, av)
	a = m.M
	if a0 == 0 {
		goto y
	}
	l = 1
e:
	if l == 0 {
		q = k
		r = f
		t = as
		ad = q
		k = r
		s = t
		goto q
	}
r:
	base.MemoryCopy(m, k, d, i(160))
a:
	m.G0 = d + 160
	return
k:
	aG = Fn29684(m, E, F)
	a = m.M
	if aG == 0 {
		g = 0
		goto b
	}
	G = b + 120
	H = b + 280
	aH = Fn29687(m, G, H)
	a = m.M
	if aH == 0 {
		goto f
	}
	aI = Fn29651(m, b, o)
	a = m.M
	if aI == 0 {
		goto f
	}
	J = -1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	if 5 < u(K) {
		L = J
		goto z
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(K<<2)), 10889172, 4)))
	L = aJ
z:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 96, 4)))
	if 5 < u(N) {
		O = J
		goto A
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(N<<2)), 10889172, 4)))
	O = aK
A:
	g = base.B2i32(L < O)
	goto b
f:
	aL = Fn29606(m, G, H)
	a = m.M
	g = aL
	goto b
l:
	P = o
	goto m
n:
	Q = D
	goto o
p:
	aN = Fn29684(m, T, U)
	a = m.M
	if aN == 0 {
		j = 0
		goto c
	}
	V = 120
	W = e + V
	X = l2 + V
	aO = Fn29687(m, W, X)
	a = m.M
	if aO == 0 {
		goto g
	}
	aP = Fn29651(m, e, l2)
	a = m.M
	if aP == 0 {
		goto g
	}
	Y = -1
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	if 5 < u(Z) {
		aa = Y
		goto B
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(Z<<2)), 10889172, 4)))
	aa = aQ
B:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if 5 < u(ab) {
		ac = Y
		goto C
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(ab<<2)), 10889172, 4)))
	ac = aR
C:
	j = base.B2i32(aa < ac)
	goto c
g:
	aS = Fn29606(m, W, X)
	a = m.M
	j = aS
	goto c
t:
	aU = Fn29684(m, ah, ai)
	a = m.M
	if aU == 0 {
		h = 0
		goto d
	}
	aj = c + 120
	ak = c + 280
	aV = Fn29687(m, aj, ak)
	a = m.M
	if aV == 0 {
		goto h
	}
	aW = Fn29651(m, c, x)
	a = m.M
	if aW == 0 {
		goto h
	}
	al = -1
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if 5 < u(am) {
		an = al
		goto D
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(am<<2)), 10889172, 4)))
	an = aX
D:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 96, 4)))
	if 5 < u(ao) {
		ap = al
		goto E
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ao<<2)), 10889172, 4)))
	ap = aY
E:
	h = base.B2i32(an < ap)
	goto d
h:
	aZ = Fn29606(m, aj, ak)
	a = m.M
	h = aZ
	goto d
u:
	aq = x
	goto v
w:
	ar = ag
	goto x
y:
	a1 = Fn29684(m, au, av)
	a = m.M
	if a1 == 0 {
		l = 0
		goto e
	}
	aw = 120
	ax = f + aw
	ay = d + aw
	a2 = Fn29687(m, ax, ay)
	a = m.M
	if a2 == 0 {
		goto i
	}
	a3 = Fn29651(m, f, d)
	a = m.M
	if a3 == 0 {
		goto i
	}
	az = -1
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	if 5 < u(aA) {
		aB = az
		goto F
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(aA<<2)), 10889172, 4)))
	aB = a4
F:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	if 5 < u(aC) {
		aD = az
		goto G
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(aC<<2)), 10889172, 4)))
	aD = a5
G:
	l = base.B2i32(aB < aD)
	goto e
i:
	a6 = Fn29606(m, ax, ay)
	a = m.M
	l = a6
	goto e
}
func Fn39092(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aE, y, d, z, A, B, C, n, b, D, o, E, F, aF, aG, G i
	var H, aH, aI, J, K, aJ, L, N, aK, O, aL, g, P, Q, e, R i
	var S, T, U, aM, aN, V, W, X, aO, aP, Y, Z, aQ, aa, ab, aR i
	var ac, aS, j, ad, q, k, r, s, t, ae, af, w, c, ag, x, ah i
	var ai, aT, aU, aj, ak, aV, aW, al, am, aX, an, ao, aY, ap, aZ, h i
	var aq, ar, f, as, at, au, av, a0, a1, aw, ax, ay, a2, a3, az, aA i
	var a4, aB, aC, a5, aD, a6, l i
	aE = m.G0
	y = 160
	d = aE - y
	m.G0 = d
	z = base.I32_div_s(l2-l0, y)
	if l1 < 2 {
		goto a
	}
	A = i(u(l1+-2) >> 1)
	if A < z {
		goto a
	}
	B = 1
	C = z << (uint(B) % 32)
	n = C | B
	b = l0 + n*160
	D = C + 2
	if l1 <= D {
		e = b
		R = n
		goto j
	}
	o = b + 160
	E = b + 100
	F = b + 260
	aF = Fn29683(m, E, F)
	a = m.M
	if aF == 0 {
		goto k
	}
	g = 1
b:
	if g != 0 {
		goto l
	}
	P = b
m:
	if g != 0 {
		goto n
	}
	Q = n
o:
	e = P
	R = Q
j:
	S = 100
	T = e + S
	U = l2 + S
	aM = Fn29683(m, T, U)
	a = m.M
	if aM == 0 {
		goto p
	}
	j = 1
c:
	if j != 0 {
		goto a
	}
	base.MemoryCopy(m, d, l2, i(160))
	q = l2
	r = e
	t = R
	ad = q
	k = r
	s = t
q:
	base.MemoryCopy(m, ad, k, i(160))
	if A < s {
		goto r
	}
	ae = 1
	af = s << (uint(ae) % 32)
	w = af | ae
	c = l0 + w*160
	ag = af + 2
	if l1 <= ag {
		f = c
		as = w
		goto s
	}
	x = c + 160
	ah = c + 100
	ai = c + 260
	aT = Fn29683(m, ah, ai)
	a = m.M
	if aT == 0 {
		goto t
	}
	h = 1
d:
	if h != 0 {
		goto u
	}
	aq = c
v:
	if h != 0 {
		goto w
	}
	ar = w
x:
	f = aq
	as = ar
s:
	at = 100
	au = f + at
	av = d + at
	a0 = Fn29683(m, au, av)
	a = m.M
	if a0 == 0 {
		goto y
	}
	l = 1
e:
	if l == 0 {
		q = k
		r = f
		t = as
		ad = q
		k = r
		s = t
		goto q
	}
r:
	base.MemoryCopy(m, k, d, i(160))
a:
	m.G0 = d + 160
	return
k:
	aG = Fn29684(m, E, F)
	a = m.M
	if aG == 0 {
		g = 0
		goto b
	}
	G = b + 120
	H = b + 280
	aH = Fn29687(m, G, H)
	a = m.M
	if aH == 0 {
		goto f
	}
	aI = Fn30112(m, b, o)
	a = m.M
	if aI == 0 {
		goto f
	}
	J = -1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	if 5 < u(K) {
		L = J
		goto z
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(K<<2)), 10889172, 4)))
	L = aJ
z:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 96, 4)))
	if 5 < u(N) {
		O = J
		goto A
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(N<<2)), 10889172, 4)))
	O = aK
A:
	g = base.B2i32(L < O)
	goto b
f:
	aL = Fn29606(m, G, H)
	a = m.M
	g = aL
	goto b
l:
	P = o
	goto m
n:
	Q = D
	goto o
p:
	aN = Fn29684(m, T, U)
	a = m.M
	if aN == 0 {
		j = 0
		goto c
	}
	V = 120
	W = e + V
	X = l2 + V
	aO = Fn29687(m, W, X)
	a = m.M
	if aO == 0 {
		goto g
	}
	aP = Fn30112(m, e, l2)
	a = m.M
	if aP == 0 {
		goto g
	}
	Y = -1
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	if 5 < u(Z) {
		aa = Y
		goto B
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(Z<<2)), 10889172, 4)))
	aa = aQ
B:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if 5 < u(ab) {
		ac = Y
		goto C
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(ab<<2)), 10889172, 4)))
	ac = aR
C:
	j = base.B2i32(aa < ac)
	goto c
g:
	aS = Fn29606(m, W, X)
	a = m.M
	j = aS
	goto c
t:
	aU = Fn29684(m, ah, ai)
	a = m.M
	if aU == 0 {
		h = 0
		goto d
	}
	aj = c + 120
	ak = c + 280
	aV = Fn29687(m, aj, ak)
	a = m.M
	if aV == 0 {
		goto h
	}
	aW = Fn30112(m, c, x)
	a = m.M
	if aW == 0 {
		goto h
	}
	al = -1
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if 5 < u(am) {
		an = al
		goto D
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(am<<2)), 10889172, 4)))
	an = aX
D:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 96, 4)))
	if 5 < u(ao) {
		ap = al
		goto E
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ao<<2)), 10889172, 4)))
	ap = aY
E:
	h = base.B2i32(an < ap)
	goto d
h:
	aZ = Fn29606(m, aj, ak)
	a = m.M
	h = aZ
	goto d
u:
	aq = x
	goto v
w:
	ar = ag
	goto x
y:
	a1 = Fn29684(m, au, av)
	a = m.M
	if a1 == 0 {
		l = 0
		goto e
	}
	aw = 120
	ax = f + aw
	ay = d + aw
	a2 = Fn29687(m, ax, ay)
	a = m.M
	if a2 == 0 {
		goto i
	}
	a3 = Fn30112(m, f, d)
	a = m.M
	if a3 == 0 {
		goto i
	}
	az = -1
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	if 5 < u(aA) {
		aB = az
		goto F
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(aA<<2)), 10889172, 4)))
	aB = a4
F:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	if 5 < u(aC) {
		aD = az
		goto G
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(aC<<2)), 10889172, 4)))
	aD = a5
G:
	l = base.B2i32(aB < aD)
	goto e
i:
	a6 = Fn29606(m, ax, ay)
	a = m.M
	l = a6
	goto e
}
func Fn40027(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, e, l, n, o, f, z, A, g, q, r, h, b, B, C, D i
	var E, F, d, G, s, t, k, c, H, K, L, N, O, P, Q i
	var w, x, R j
	_, _ = L, P
	y = m.G0
	e = y - 32
	m.G0 = e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	o = l - n
	f = base.I32_div_s(o, i(24))
	if u(l1) <= u(f) {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	A = base.I32_div_s(z-l, i(24))
	g = l1 - f
	if u(A) < u(g) {
		goto d
	}
	q = *I(p.Add(a, v(u(l0))+4))
	r = g * 24
	h = r
	b = q
e:
	if h != 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+4)) = q + r
b:
	m.G0 = e + 32
	return
g:
	P = Fn32206(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
c:
	if u(f) <= u(l1) {
		goto b
	}
	Fn29815(m, l0, n+l1*24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
d:
	B = Fn32203(m, l0, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, u(l0)))
	F = base.I32_div_s(D-E, i(24))
	d = Fn32204(m, e+12, B, F, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	t = 24
	k = l1*t - o
	c = s
h:
	if k == 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
	x = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = x
	*J(p.Add(a, v(u(c))+8)) = x
	*I(p.Add(a, u(c))) = 10841320
	k = k + -24
	c = c + 24
	goto h
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	w = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = w
	*J(p.Add(a, v(u(b))+8)) = w
	*I(p.Add(a, u(b))) = 10841320
	h = h + -24
	b = b + 24
	goto e
a:
	return
i:
	*I(p.Add(a, v(u(d))+8)) = s + g*t
	Fn32205(m, l0, d)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto g
	}
	K = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	L = Fn32206(m, d)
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
func Fn40814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) float64 {
	a := m.M
	var F, b, G, o, l, H, q, n, r, K, s, c, t, L, w, e i
	var x, N, y, f, z, O, A, g, B, P, C, h i
	var Q, R, S, T j
	var U, E, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai d
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay d
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, k d
	F = m.G0
	b = F - 48
	m.G0 = b
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l4+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = R
	U = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if base.F64_ge(U, E) == 0 {
		B = 32
		P = m.G0
		C = 80
		h = P - C
		m.G0 = h
		aE = *D(p.Add(a, v(u(l0))+8))
		*D(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 8))) = aE
		aF = *D(p.Add(a, v(u(l0))+16))
		*D(p.Add(a, v(u(h))+40)) = aF
		aG = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		*D(p.Add(a, v(u(h))+32)) = aG
		aH = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
		*D(p.Add(a, v(u(h))+24)) = aH
		aI = *D(p.Add(a, u(l2)))
		*D(p.Add(a, v(u(h))+16)) = aI
		aJ = *D(p.Add(a, v(u(l2))+8))
		*D(p.Add(a, v(u(h))+8)) = aJ
		Fn40731(m, h+56, h+48, h+40, h+B, h+24, h+16, h+8, b+B)
		a = m.M
		aK = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 8)))
		m.G0 = h + C
		k = aK
	} else {
		V = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
		if base.F64_ge(E, V) == 0 {
			z = 32
			O = m.G0
			A = 80
			g = O - A
			m.G0 = g
			ax = *D(p.Add(a, v(u(l0))+8))
			*D(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 8))) = ax
			ay = *D(p.Add(a, v(u(l0))+16))
			*D(p.Add(a, v(u(g))+40)) = ay
			az = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
			*D(p.Add(a, v(u(g))+32)) = az
			aA = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
			*D(p.Add(a, v(u(g))+24)) = aA
			aB = *D(p.Add(a, u(l3)))
			*D(p.Add(a, v(u(g))+16)) = aB
			aC = *D(p.Add(a, v(u(l3))+8))
			*D(p.Add(a, v(u(g))+8)) = aC
			Fn40731(m, g+56, g+48, g+40, g+z, g+24, g+16, g+8, b+z)
			a = m.M
			aD = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8)))
			m.G0 = g + A
			k = aD
		} else {
			W = *D(p.Add(a, v(u(l0))+8))
			*D(p.Add(a, u(b))) = W
			X = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
			*D(p.Add(a, v(u(b))+24)) = X
			G = m.G0
			o = 16
			l = G - o
			m.G0 = l
			H = Fn29441(m, b, b+24, l+15)
			a = m.M
			m.G0 = l + o
			if H == 0 {
				x = 32
				N = m.G0
				y = 80
				f = N - y
				m.G0 = f
				aq = *D(p.Add(a, u(l2)))
				*D(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 8))) = aq
				ar = *D(p.Add(a, v(u(l2))+8))
				*D(p.Add(a, v(u(f))+40)) = ar
				as = *D(p.Add(a, u(l3)))
				*D(p.Add(a, v(u(f))+32)) = as
				at = *D(p.Add(a, v(u(l3))+8))
				*D(p.Add(a, v(u(f))+24)) = at
				au = *D(p.Add(a, v(u(l0))+8))
				*D(p.Add(a, v(u(f))+16)) = au
				av = *D(p.Add(a, v(u(l0))+16))
				*D(p.Add(a, v(u(f))+8)) = av
				Fn40731(m, f+56, f+48, f+40, f+x, f+24, f+16, f+8, b+x)
				a = m.M
				aw = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
				m.G0 = f + y
				k = aw
			} else {
				q = b + 16
				Y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
				Z = *D(p.Add(a, v(u(l0))+16))
				if base.F64_gt(Y, Z) != 0 {
					n = l1
				} else {
					n = l0
				}
				S = *J(p.Add(a, base.MemoryEA(m, v(u(n+16)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = S
				*I(p.Add(a, u(b))) = 10841392
				T = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
				*J(p.Add(a, v(u(b))+8)) = T
				aa = *D(p.Add(a, u(q)))
				ab = *D(p.Add(a, v(u(l3))+8))
				if base.F64_ge(aa, ab) == 0 {
					t = 32
					L = m.G0
					w = 80
					e = L - w
					m.G0 = e
					aj = *D(p.Add(a, v(u(l0))+8))
					*D(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = aj
					ak = *D(p.Add(a, v(u(l0))+16))
					*D(p.Add(a, v(u(e))+40)) = ak
					al = *D(p.Add(a, v(u(l1))+8))
					*D(p.Add(a, v(u(e))+32)) = al
					am = *D(p.Add(a, v(u(l1))+16))
					*D(p.Add(a, v(u(e))+24)) = am
					an = *D(p.Add(a, u(l3)))
					*D(p.Add(a, v(u(e))+16)) = an
					ao = *D(p.Add(a, v(u(l3))+8))
					*D(p.Add(a, v(u(e))+8)) = ao
					Fn40731(m, e+56, e+48, e+40, e+t, e+24, e+16, e+8, b+t)
					a = m.M
					ap = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8)))
					m.G0 = e + w
					k = ap
				} else {
					r = 32
					K = m.G0
					s = 80
					c = K - s
					m.G0 = c
					ac = *D(p.Add(a, u(l2)))
					*D(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = ac
					ad = *D(p.Add(a, v(u(l2))+8))
					*D(p.Add(a, v(u(c))+40)) = ad
					ae = *D(p.Add(a, u(l3)))
					*D(p.Add(a, v(u(c))+32)) = ae
					af = *D(p.Add(a, v(u(l3))+8))
					*D(p.Add(a, v(u(c))+24)) = af
					ag = *D(p.Add(a, v(u(b))+8))
					*D(p.Add(a, v(u(c))+16)) = ag
					ah = *D(p.Add(a, v(u(b))+16))
					*D(p.Add(a, v(u(c))+8)) = ah
					Fn40731(m, c+56, c+48, c+40, c+r, c+24, c+16, c+8, b+r)
					a = m.M
					ai = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
					m.G0 = c + s
					k = ai
				}
			}
		}
	}
	m.G0 = b + 48
	return k
}
func Fn40815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) float64 {
	a := m.M
	var F, b, G, o, l, H, q, n, r, K, s, c, t, L, w, e i
	var x, N, y, f, z, O, A, g, B, P, C, h i
	var Q, R, S, T j
	var U, E, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai d
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay d
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, k d
	F = m.G0
	b = F - 48
	m.G0 = b
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l4+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = R
	U = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if base.F64_le(U, E) == 0 {
		B = 32
		P = m.G0
		C = 80
		h = P - C
		m.G0 = h
		aE = *D(p.Add(a, v(u(l0))+8))
		*D(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 8))) = aE
		aF = *D(p.Add(a, v(u(l0))+16))
		*D(p.Add(a, v(u(h))+40)) = aF
		aG = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		*D(p.Add(a, v(u(h))+32)) = aG
		aH = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
		*D(p.Add(a, v(u(h))+24)) = aH
		aI = *D(p.Add(a, u(l2)))
		*D(p.Add(a, v(u(h))+16)) = aI
		aJ = *D(p.Add(a, v(u(l2))+8))
		*D(p.Add(a, v(u(h))+8)) = aJ
		Fn40731(m, h+56, h+48, h+40, h+B, h+24, h+16, h+8, b+B)
		a = m.M
		aK = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 8)))
		m.G0 = h + C
		k = aK
	} else {
		V = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
		if base.F64_le(E, V) == 0 {
			z = 32
			O = m.G0
			A = 80
			g = O - A
			m.G0 = g
			ax = *D(p.Add(a, v(u(l0))+8))
			*D(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 8))) = ax
			ay = *D(p.Add(a, v(u(l0))+16))
			*D(p.Add(a, v(u(g))+40)) = ay
			az = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
			*D(p.Add(a, v(u(g))+32)) = az
			aA = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
			*D(p.Add(a, v(u(g))+24)) = aA
			aB = *D(p.Add(a, u(l3)))
			*D(p.Add(a, v(u(g))+16)) = aB
			aC = *D(p.Add(a, v(u(l3))+8))
			*D(p.Add(a, v(u(g))+8)) = aC
			Fn40731(m, g+56, g+48, g+40, g+z, g+24, g+16, g+8, b+z)
			a = m.M
			aD = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8)))
			m.G0 = g + A
			k = aD
		} else {
			W = *D(p.Add(a, v(u(l0))+8))
			*D(p.Add(a, u(b))) = W
			X = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
			*D(p.Add(a, v(u(b))+24)) = X
			G = m.G0
			o = 16
			l = G - o
			m.G0 = l
			H = Fn29441(m, b, b+24, l+15)
			a = m.M
			m.G0 = l + o
			if H == 0 {
				x = 32
				N = m.G0
				y = 80
				f = N - y
				m.G0 = f
				aq = *D(p.Add(a, u(l2)))
				*D(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 8))) = aq
				ar = *D(p.Add(a, v(u(l2))+8))
				*D(p.Add(a, v(u(f))+40)) = ar
				as = *D(p.Add(a, u(l3)))
				*D(p.Add(a, v(u(f))+32)) = as
				at = *D(p.Add(a, v(u(l3))+8))
				*D(p.Add(a, v(u(f))+24)) = at
				au = *D(p.Add(a, v(u(l0))+8))
				*D(p.Add(a, v(u(f))+16)) = au
				av = *D(p.Add(a, v(u(l0))+16))
				*D(p.Add(a, v(u(f))+8)) = av
				Fn40731(m, f+56, f+48, f+40, f+x, f+24, f+16, f+8, b+x)
				a = m.M
				aw = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
				m.G0 = f + y
				k = aw
			} else {
				q = b + 16
				Y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
				Z = *D(p.Add(a, v(u(l0))+16))
				if base.F64_gt(Y, Z) != 0 {
					n = l1
				} else {
					n = l0
				}
				S = *J(p.Add(a, base.MemoryEA(m, v(u(n+16)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = S
				*I(p.Add(a, u(b))) = 10841392
				T = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
				*J(p.Add(a, v(u(b))+8)) = T
				aa = *D(p.Add(a, u(q)))
				ab = *D(p.Add(a, v(u(l3))+8))
				if base.F64_le(aa, ab) == 0 {
					t = 32
					L = m.G0
					w = 80
					e = L - w
					m.G0 = e
					aj = *D(p.Add(a, v(u(l0))+8))
					*D(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = aj
					ak = *D(p.Add(a, v(u(l0))+16))
					*D(p.Add(a, v(u(e))+40)) = ak
					al = *D(p.Add(a, v(u(l1))+8))
					*D(p.Add(a, v(u(e))+32)) = al
					am = *D(p.Add(a, v(u(l1))+16))
					*D(p.Add(a, v(u(e))+24)) = am
					an = *D(p.Add(a, u(l3)))
					*D(p.Add(a, v(u(e))+16)) = an
					ao = *D(p.Add(a, v(u(l3))+8))
					*D(p.Add(a, v(u(e))+8)) = ao
					Fn40731(m, e+56, e+48, e+40, e+t, e+24, e+16, e+8, b+t)
					a = m.M
					ap = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8)))
					m.G0 = e + w
					k = ap
				} else {
					r = 32
					K = m.G0
					s = 80
					c = K - s
					m.G0 = c
					ac = *D(p.Add(a, u(l2)))
					*D(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = ac
					ad = *D(p.Add(a, v(u(l2))+8))
					*D(p.Add(a, v(u(c))+40)) = ad
					ae = *D(p.Add(a, u(l3)))
					*D(p.Add(a, v(u(c))+32)) = ae
					af = *D(p.Add(a, v(u(l3))+8))
					*D(p.Add(a, v(u(c))+24)) = af
					ag = *D(p.Add(a, v(u(b))+8))
					*D(p.Add(a, v(u(c))+16)) = ag
					ah = *D(p.Add(a, v(u(b))+16))
					*D(p.Add(a, v(u(c))+8)) = ah
					Fn40731(m, c+56, c+48, c+40, c+r, c+24, c+16, c+8, b+r)
					a = m.M
					ai = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
					m.G0 = c + s
					k = ai
				}
			}
		}
	}
	m.G0 = b + 48
	return k
}
func Fn42112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var F, f, G, H, K, L, l, N, O, P, Q, R, h i
	var S, T, b, r, s, t, e, w, c, x, g, y, z, k, A, o d
	var B, C, n, E, U, V d
	var W, q j
	_, _ = Q, R
	F = m.G0
	f = F - 32
	m.G0 = f
	S = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	G = base.AtomicLoad32_8u(m, i(0), i(18372864))
	if G&1 != 0 {
		goto c
	}
	H = Fn8947(m, 18372864)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372856, 8))) = 4609753056924675352
	Fn8949(m, 18372864)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8)))
	b = base.F64_mul(S, T)
	r = base.F64_abs(b)
	if base.F64_le(base.F64_add(r, d(-1e-10)), d(1)) == 0 {
		goto e
	}
	if base.F64_ge(r, d(1)) == 0 {
		goto f
	}
	s = *D(p.Add(a, base.MemoryEA(m, 0, 18372856, 8)))
	if base.F64_lt(b, d(0)) != 0 {
		goto g
	}
	t = s
h:
	E = t
i:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = E
	U = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	V = *D(p.Add(a, v(u(l1))+96))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(U, V)
	m.G0 = f + 32
	return
a:
	return
j:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	q = base.I64_reinterpret_f64(b)
	h = base.I32_wrap_i64(j(v(q)>>32)) & 2147483647
	if u(h) < 1072693248 {
		goto k
	}
	if h+-1072693248|base.I32_wrap_i64(q) != 0 {
		goto l
	}
	n = base.F64_add(base.F64_mul(b, d(1.5707963267948966)), d(7.52316384526264e-37))
b:
	E = n
	goto i
e:
	l = Fn41819(m, f+16, -20)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = 412316860543
	*I(p.Add(a, v(u(f))+4)) = 573797
	*I(p.Add(a, u(f))) = 247617
	Fn41820(m, l, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto m
	}
	goto j
g:
	t = base.F64_neg(s)
	goto h
m:
	P = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 10891920
	Q = Fn8971(m, l+8)
	a = m.M
	R = Fn8959(m, l)
	a = m.M
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto a
k:
	if 1071644671 < u(h) {
		goto n
	}
	if u(h+-1048576) < 1044381696 {
		C = b
		goto d
	}
	e = base.F64_mul(b, b)
	n = base.F64_add(base.F64_mul(b, base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), b)
	goto b
l:
	n = base.F64_div(d(0), base.F64_sub(b, b))
	goto b
d:
	n = C
	goto b
n:
	w = d(1)
	c = base.F64_mul(base.F64_sub(w, base.F64_abs(b)), d(0.5))
	x = base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), w))
	g = base.F64_sqrt(c)
	if u(h) < 1072640819 {
		goto o
	}
	y = base.F64_add(base.F64_mul(g, x), g)
	o = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(y, y), d(-6.123233995736766e-17)))
p:
	if q < 0 {
		goto q
	}
	B = o
r:
	C = B
	goto d
o:
	z = d(0.7853981633974483)
	k = base.F64_reinterpret_i64(base.I64_reinterpret_f64(g) & -4294967296)
	A = base.F64_div(base.F64_sub(c, base.F64_mul(k, k)), base.F64_add(g, k))
	o = base.F64_add(base.F64_sub(base.F64_sub(z, base.F64_add(k, k)), base.F64_sub(base.F64_mul(base.F64_add(g, g), x), base.F64_sub(d(6.123233995736766e-17), base.F64_add(A, A)))), z)
	goto p
q:
	B = base.F64_neg(o)
	goto r
}
func Fn43570(m *base.Module) int32 {
	a := m.M
	var l, b, n, o, q, r, d, c, e, s, t, w, x, y, z, f i
	var A, B, C, D, E, F, G, H, J, g, K, L, N, O, P, h i
	var Q, R, T, U, V i
	var W j
	_, _, _, _, _ = t, C, G, N, T
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, 13504, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	e = base.B2i32(q != d) | base.B2i32(c == d)
	if e != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+8)) = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = m.T0[s].(func(*base.Module, i, i) i)(m, 275229, b+4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18376468, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, 0, 18376479, 1))))
	if z < x {
		goto d
	}
	f = 18376468
e:
	A = *I(p.Add(a, v(u(b))+4))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, k[3]))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	h = *I(p.Add(a, v(u(b))+4))
	if h == 0 {
		goto b
	}
	Q = *I(p.Add(a, v(u(b))+8))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	T = m.T0[R].(func(*base.Module, i) i)(m, h)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto f
	}
b:
	m.G0 = b + 16
	return e
a:
	return 0
c:
	J = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if g == 0 {
		goto g
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto h
	}
g:
	{
		m.ExcTag = u(J)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto a
d:
	f = y
	goto e
h:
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
f:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn43705(m *base.Module, l0 int32) {
	a := m.M
	var am, an, k, G, H, ao, l, K, L, ap, n, N, O, aq, o, P i
	var Q, ar, q, R, S, as, r, T, U, at, s, V, W, au, t, X i
	var Y, av, e, Z, aa, ab, ac, ad, aw, f, ae, af, ag, ah, ai, ax i
	var c, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, d, aJ, aK, aL i
	var aM, aN, aO, w, aP, aj, aQ, ak, aR, al, aS, aT i
	var x, aU, aV, aW, y, aX, aY, aZ, z, a0, a1, a2, A, a3, a4, a5 j
	var C, a6, a7, a8, D, a9, ba, bb, E, bc, bd, be, F, bf, bg, bh j
	var g, bi, bj, bk, bl, bm, bn, h, bo, bp, bq, br, bs, bt j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = az, aA, aB, aC, aD, aE, aF, aG, aH, aK, aL, aM, aN, aO, aP, aQ
	_, _, _ = aR, aS, aT
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = 0
	am = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 742, 1))) = b(am)
	an = m.G0
	k = an - 32
	G = k + 16
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = x
	H = k + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = x
	aU = *J(p.Add(a, v(u(k))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 0, 8))) = aU
	aV = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = aV
	aW = *J(p.Add(a, u(H)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = aW
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 868, 4))) = 0
	ao = m.G0
	l = ao - 32
	K = l + 16
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = y
	L = l + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = y
	aX = *J(p.Add(a, v(u(l))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+844)), 0, 8))) = aX
	aY = *J(p.Add(a, u(K)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+852)), 0, 8))) = aY
	aZ = *J(p.Add(a, u(L)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+860)), 0, 8))) = aZ
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 896, 4))) = 0
	ap = m.G0
	n = ap - 32
	N = n + 16
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = z
	O = n + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = z
	a0 = *J(p.Add(a, v(u(n))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+872)), 0, 8))) = a0
	a1 = *J(p.Add(a, u(N)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+880)), 0, 8))) = a1
	a2 = *J(p.Add(a, u(O)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+888)), 0, 8))) = a2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 924, 4))) = 0
	aq = m.G0
	o = aq - 32
	P = o + 16
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = A
	Q = o + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = A
	a3 = *J(p.Add(a, v(u(o))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+900)), 0, 8))) = a3
	a4 = *J(p.Add(a, u(P)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+908)), 0, 8))) = a4
	a5 = *J(p.Add(a, u(Q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+916)), 0, 8))) = a5
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 952, 4))) = 0
	ar = m.G0
	q = ar - 32
	R = q + 16
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = C
	S = q + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = C
	a6 = *J(p.Add(a, v(u(q))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+928)), 0, 8))) = a6
	a7 = *J(p.Add(a, u(R)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+936)), 0, 8))) = a7
	a8 = *J(p.Add(a, u(S)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+944)), 0, 8))) = a8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 980, 4))) = 0
	as = m.G0
	r = as - 32
	T = r + 16
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = D
	U = r + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = D
	a9 = *J(p.Add(a, v(u(r))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+956)), 0, 8))) = a9
	ba = *J(p.Add(a, u(T)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+964)), 0, 8))) = ba
	bb = *J(p.Add(a, u(U)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+972)), 0, 8))) = bb
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1008, 4))) = 0
	at = m.G0
	s = at - 32
	V = s + 16
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = E
	W = s + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = E
	bc = *J(p.Add(a, v(u(s))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+984)), 0, 8))) = bc
	bd = *J(p.Add(a, u(V)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+992)), 0, 8))) = bd
	be = *J(p.Add(a, u(W)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1000)), 0, 8))) = be
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3368, 4))) = 0
	au = m.G0
	t = au - 32
	X = t + 16
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = F
	Y = t + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = F
	bf = *J(p.Add(a, v(u(t))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+3344)), 0, 8))) = bf
	bg = *J(p.Add(a, u(X)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+3352)), 0, 8))) = bg
	bh = *J(p.Add(a, u(Y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+3360)), 0, 8))) = bh
	*I(p.Add(a, v(u(l0))+1060)) = 0
	av = m.G0
	e = av - 48
	Z = e + 8
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = g
	aa = e + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = g
	ab = e + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = g
	ac = e + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = g
	ad = e + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = g
	bi = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1012)), 0, 8))) = bi
	bj = *J(p.Add(a, u(Z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1020)), 0, 8))) = bj
	bk = *J(p.Add(a, u(aa)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1028)), 0, 8))) = bk
	bl = *J(p.Add(a, u(ab)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1036)), 0, 8))) = bl
	bm = *J(p.Add(a, u(ac)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1044)), 0, 8))) = bm
	bn = *J(p.Add(a, u(ad)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1052)), 0, 8))) = bn
	*I(p.Add(a, v(u(l0))+3232)) = 0
	aw = m.G0
	f = aw - 48
	ae = f + 8
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = h
	af = f + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = h
	ag = f + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8))) = h
	ah = f + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = h
	ai = f + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = h
	bo = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+3184)), 0, 8))) = bo
	bp = *J(p.Add(a, u(ae)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+3192)), 0, 8))) = bp
	bq = *J(p.Add(a, u(af)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+3200)), 0, 8))) = bq
	br = *J(p.Add(a, u(ag)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+3208)), 0, 8))) = br
	bs = *J(p.Add(a, u(ah)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+3216)), 0, 8))) = bs
	bt = *J(p.Add(a, u(ai)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+3224)), 0, 8))) = bt
	ax = i(*B(p.Add(a, v(u(l0))+3240)))
	if ax != 0 {
		goto a
	}
	c = Fn44725(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	az = *I(p.Add(a, v(u(l0))+776))
	aA = *I(p.Add(a, v(u(l0))+780))
	aB = *I(p.Add(a, v(u(l0))+764))
	aC = *I(p.Add(a, v(u(l0))+768))
	aD = *I(p.Add(a, v(u(l0))+772))
	aE = *I(p.Add(a, v(u(l0))+784))
	aF = *I(p.Add(a, v(u(l0))+788))
	aG = *I(p.Add(a, v(u(l0))+792))
	aH = *I(p.Add(a, v(u(l0))+824))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if aI != 0 {
		goto a
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 4))) = d
	aJ = 1
	*B(p.Add(a, u(c))) = b(aJ)
	aK = Fn9545(m, c+240, d)
	a = m.M
	*I(p.Add(a, v(u(c))+184)) = d
	aL = Fn9516(m, c+136, d)
	a = m.M
	*I(p.Add(a, v(u(c))+236)) = d
	aM = Fn9516(m, c+188, d)
	a = m.M
	*I(p.Add(a, v(u(c))+132)) = d
	aN = Fn9516(m, c+84, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 428, 4))) = d
	aO = Fn9516(m, c+380, d)
	a = m.M
	*I(p.Add(a, v(u(c))+292)) = d
	w = c + 268
	aP = Fn9545(m, w, d)
	a = m.M
	*I(p.Add(a, v(u(c))+320)) = d
	aj = c + 296
	aQ = Fn9545(m, aj, d)
	a = m.M
	*I(p.Add(a, v(u(c))+348)) = d
	ak = c + 324
	aR = Fn9545(m, ak, d)
	a = m.M
	*I(p.Add(a, v(u(c))+376)) = d
	al = c + 352
	aS = Fn9545(m, al, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 456, 4))) = d
	aT = Fn9545(m, c+432, d)
	a = m.M
	*I(p.Add(a, v(u(c))+80)) = w
	*I(p.Add(a, v(u(c))+64)) = al
	*I(p.Add(a, v(u(c))+48)) = ak
	*I(p.Add(a, v(u(c))+32)) = aj
	*I(p.Add(a, v(u(c))+16)) = w
a:
	return
b:
	return
}
func Fn43755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, c, D, d, E, e, F, G, H, J, f, K, L, N, g, h i
	var l, O, b, P, Q, R, S, T, n, U, V, W, o, q, r, X i
	var Y, s, Z, aa, t, ab, ac, ad, w, x, y, ae, af, z, ag, ah i
	var ai, aj, ak, al, am, A, an, ao i
	var ap, aq j
	_, _, _, _, _ = F, T, aa, ak, an
	C = m.G0
	c = C - 1616
	m.G0 = c
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = Fn44240(m, c+240, l0, l1, D+488, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	e = d + 192
	F = Fn43650(m, l0, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4604, 4)))
	J = *I(p.Add(a, v(u(l0))+v(k[4])))
	if J < 0 {
		goto e
	}
	f = l0 + 4604
f:
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18376480, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f+L*36)), 0, 4)))
	if l2 != 0 {
		goto g
	}
	g = 16
h:
	h = N + g
	if l3 == 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(l0))+1032))
	if l == 0 {
		goto c
	}
	O = *I(p.Add(a, v(u(l0))+1036))
	b = Fn43756(m, c, l0, l, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn43607(m, h, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto i
	}
	aa = 11011544
	t = *I(p.Add(a, base.MemoryEA(m, 11011544, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = t
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(t+-12)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, 11011544, 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+ab)), 0, 4))) = ac
	ad = *I(p.Add(a, base.MemoryEA(m, 11011544, 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4))) = ad
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 4)))
	if w == 0 {
		goto j
	}
	Fn9058(m, w)
	a = m.M
j:
	x = 0
	*I(p.Add(a, v(u(b))+136)) = x
	y = *I(p.Add(a, k[5]))
	*I(p.Add(a, v(u(b))+132)) = y
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(y+-12)), 0, 4)))
	af = *I(p.Add(a, k[6]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+132+ae)), 0, 4))) = af
	*I(p.Add(a, u(b))) = 11011844
	z = *I(p.Add(a, v(u(b))+4))
	if z == x {
		goto k
	}
	ag = i(*B(p.Add(a, v(u(b))+8)))
	if ag != 1 {
		goto l
	}
	Fn9058(m, z)
	a = m.M
l:
	*I(p.Add(a, v(u(b))+4)) = 0
k:
	if Q != 0 {
		goto d
	}
c:
	ah = Fn43607(m, h, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto d
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5188, 4)))
	*I(p.Add(a, v(u(l0))+v(k[7]))) = am + 1
	A = 0
m:
	an = Fn44249(m, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	m.G0 = c + 1616
	return A
d:
	A = 1
	goto m
a:
	aj = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ak = Fn44249(m, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
b:
	return 0
e:
	f = H
	goto f
g:
	g = 280
	goto h
i:
	S = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = 11011544
	n = *I(p.Add(a, base.MemoryEA(m, 11011544, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = n
	U = *I(p.Add(a, base.MemoryEA(m, v(u(n+-12)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, 11011544, 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+U)), 0, 4))) = V
	W = *I(p.Add(a, base.MemoryEA(m, 11011544, 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4))) = W
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 4)))
	if o == 0 {
		goto n
	}
	Fn9058(m, o)
	a = m.M
n:
	q = 0
	*I(p.Add(a, v(u(b))+136)) = q
	r = *I(p.Add(a, k[5]))
	*I(p.Add(a, v(u(b))+132)) = r
	X = *I(p.Add(a, base.MemoryEA(m, v(u(r+-12)), 0, 4)))
	Y = *I(p.Add(a, k[6]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+132+X)), 0, 4))) = Y
	*I(p.Add(a, u(b))) = 11011844
	s = *I(p.Add(a, v(u(b))+4))
	if s == q {
		goto o
	}
	Z = i(*B(p.Add(a, v(u(b))+8)))
	if Z != 1 {
		goto p
	}
	Fn9058(m, s)
	a = m.M
p:
	*I(p.Add(a, v(u(b))+4)) = 0
o:
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto a
}
func Fn43771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, b, n, o, q, r, s, t, c, w, g, x, y, e, z, A i
	var C, h, D, E, F, G, k, H, d, J, f i
	var K j
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4)))
	o = *I(p.Add(a, v(u(l1))+340))
	Fn43769(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 0
	r = Fn43765(m, l1, l3, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn43766(m, b, l1, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(b))+4))
	if c != 0 {
		goto f
	}
	f = 128
c:
	m.G0 = b + 16
	return f
a:
	return 0
f:
	w = *I(p.Add(a, v(u(l1))+340))
	g = Fn45040(m, l1, w, c, l3, 3, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	e = Fn43772(m, l0, l1, y, g, l2, l4, 2147483647)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if e != 0 {
		goto g
	}
	d = 128
d:
	J = i(*B(p.Add(a, u(b))))
	if J != 1 {
		f = d
		goto c
	}
	Fn9058(m, c)
	a = m.M
	f = d
	goto c
e:
	*I(p.Add(a, v(u(l1))+344)) = n
	*I(p.Add(a, v(u(l1))+340)) = o
	G = *I(p.Add(a, v(u(l1))+280))
	k = i(u(G+31)>>3) & 536870908
	if k == 0 {
		d = h
		goto d
	}
	H = *I(p.Add(a, v(u(l1))+276))
	base.MemoryFill(m, H, i(0), k)
	d = h
	goto d
b:
	E = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if F != 1 {
		goto h
	}
	Fn9058(m, c)
	a = m.M
h:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto a
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 92, 4)))
	h = m.T0[C].(func(*base.Module, i, i, i) i)(m, e, c, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn43962(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, k, l, n, o, q, c, r, s, t, d, w, x, y, e i
	var z, A, B, C, f, D, E, F, G, H, K, L, N, g, O, P i
	var Q i
	var R j
	_ = o
	h = m.G0
	b = h - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	k = Fn4485(m, b+16, 32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
	Fn2549(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	g = 1
d:
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < O {
		goto e
	}
	P = *I(p.Add(a, u(b)))
	Q = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, P, Q&2147483647)
	a = m.M
e:
	m.G0 = b + 48
	return g
a:
	H = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < K {
		goto f
	}
	L = *I(p.Add(a, u(b)))
	N = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	return 0
b:
	o = Fn43963(m, b, b+16, 32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	m.T0[s].(func(*base.Module, i))(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	m.T0[x].(func(*base.Module, i))(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+172))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	B = m.T0[A].(func(*base.Module, i, i, i) i)(m, e, b, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto c
	}
	f = *I(p.Add(a, v(u(l0))+176))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	F = m.T0[E].(func(*base.Module, i, i, i) i)(m, f, b, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = F
	goto d
}
func Fn44029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var h, e, k, l, n, f, b, o, q, r, s, t, w, x, y, z i
	var A, B, C, D, c, E, F, G, d, H, K, L, N, O, P, Q i
	var R, T, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, g i
	var ai, aj j
	_, _, _, _, _ = s, y, N, R, Y
	h = Fn9478(m, l2)
	a = m.M
	e = Fn9485(m, l2, 47, h+1)
	a = m.M
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 88, 4)))
	m.T0[l].(func(*base.Module, i))(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 1
	if e != 0 {
		goto b
	}
	b = l2
c:
	o = Fn9478(m, b)
	a = m.M
	q = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i, i) i)(m, l1, b, o, 15060140)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	y = m.T0[x].(func(*base.Module, i, j, i, i) i)(m, l1, l3, 1, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = Fn52568(m, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if G < 0 {
		goto d
	}
	d = c
e:
	H = Fn9478(m, d)
	a = m.M
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 48, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i, i) i)(m, l1, d, H, 15060140)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ai = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))))
	P = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 36, 4)))
	R = m.T0[Q].(func(*base.Module, i, j, i) i)(m, l1, ai, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 32, 8)))
	W = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 40, 4)))
	Y = m.T0[X].(func(*base.Module, i, j, i, i) i)(m, l1, aj, 1, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		g = f
		goto f
	}
	ae = *I(p.Add(a, u(l1)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 92, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = ag
f:
	return g
a:
	return 0
b:
	b = e + f
	goto c
d:
	d = F
	goto e
}
func Fn44040(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, x, c, y, j, e, z, A, g, d, f, k, B, C, l i
	var n, D, o, E, F, q, r, s, t, w i
	_ = x
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	x = base.B2i32(b < 0)
	if b < 0 {
		goto b
	}
	c = b
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < b {
		goto d
	}
	j = y
e:
	if c != j {
		goto a
	}
	if c < 1 {
		goto a
	}
	e = Fn52206(m, c*1072, 16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto f
	}
	if e == 0 {
		goto g
	}
	A = *I(p.Add(a, v(u(l0))+12))
	g = *I(p.Add(a, v(u(l0))+4))
	if g < 0 {
		goto h
	}
	d = g
i:
	if d == 0 {
		o = g
		goto j
	}
	f = 0
	k = d
k:
	B = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, v(u(l0))+4))
	if C < 0 {
		goto l
	}
	l = l0 + 8
m:
	base.MemoryCopy(m, e+f, l+f, i(536))
	n = k + -1
	if n != 0 {
		f = f + 536
		k = n
		goto k
	}
	D = *I(p.Add(a, v(u(l0))+4))
	o = D
j:
	if -1 < o {
		goto n
	}
	E = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, E)
	a = m.M
n:
	*I(p.Add(a, v(u(l0))+16)) = c << 1
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+4)) = -1
	s = d
	t = e + d*536
o:
	*I(p.Add(a, v(u(l0))+12)) = s + 1
	w = t
p:
	base.MemoryCopy(m, w, l1, i(536))
g:
	return
a:
	F = *I(p.Add(a, v(u(l0))+8))
	if b < 0 {
		goto q
	}
	q = l0 + 8
r:
	r = q + c*536
	if b < 0 {
		s = h
		t = r
		goto o
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
	w = r
	goto p
b:
	c = h
	goto c
d:
	j = 8
	goto e
f:
	return
h:
	d = A
	goto i
l:
	l = B
	goto m
q:
	q = F
	goto r
}
func Fn44231(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, n, o, z, c, d, A, g, q, r, s, t, e, B, C, h i
	var f, w, D, E, x, y, k, l, F, G i
	var H, K j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(b) {
		goto c
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = H
	o = 8
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 4))) = z
	l = b + 12
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn44233(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = *I(p.Add(a, u(l0)))
	d = b - c
	A = base.I32_div_s(d, i(12))
	g = A + 1
	if 357913942 <= u(g) {
		goto e
	}
	q = n - c
	r = base.I32_div_s(q, i(12))
	s = r << 1
	if u(g) < u(s) {
		goto f
	}
	t = g
g:
	if u(r) < 178956970 {
		goto h
	}
	e = 357913941
i:
	if e != 0 {
		goto j
	}
	h = 0
k:
	f = h + d
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = K
	w = 8
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1+w)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+w)), 0, 4))) = D
	E = base.I32_div_s(d, i(-12))
	x = f + E*12
	if d == 0 {
		goto l
	}
	base.MemoryCopy(m, x, c, d)
l:
	y = 12
	*I(p.Add(a, v(u(l0))+8)) = h + e*y
	k = f + y
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = x
	if c == 0 {
		l = k
		goto b
	}
	Fn9018(m, c, q)
	a = m.M
	l = k
	goto b
j:
	if 357913942 <= u(e) {
		goto d
	}
	B = Fn9012(m, e*12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = B
	goto k
f:
	t = s
	goto g
h:
	e = t
	goto i
a:
	return
}
func Fn44397(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, c, x, y, z, A, C, D, E, F, G, j, H, J, K, L i
	var l, N, O, n, P, Q, R, S, T, U, f, g, e, o, h, V i
	var q, W, r, s, X, Y, t, Z, d i
	w = m.G0
	c = w - 32
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	y = Fn44833(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	switch y {
	default:
	case 1:
		goto e
	case 2:
		d = 0
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+224))
	C = Fn44835(m, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto f
	}
e:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	G = *I(p.Add(a, v(u(l0))+224))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8964, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 600, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = j + 76
	m.T0[F].(func(*base.Module, i, i, i, i, i))(m, l1, 1, H, 1489972, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+224))
	L = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 6330, 1))) = b(L)
	d = -1
b:
	m.G0 = c + 32
	return d
f:
	l = 0
	N = i(*B(p.Add(a, base.MemoryEA(m, 0, 17711088, 1))))
	if N != 1 {
		d = l
		goto b
	}
	O = *I(p.Add(a, v(u(l0))+200))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 24, 4)))
	P = Fn43648(m, 18376512, l0+160)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if n == 0 {
		goto g
	}
	R = *I(p.Add(a, v(u(l0))+200))
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 24, 4))) = n
g:
	if P == 0 {
		d = l
		goto b
	}
	S = *I(p.Add(a, v(u(l0))+224))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 1756, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 52, 4)))
	f = 13117
	g = 0
	e = -40
h:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[0]))), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[1]))), 0, 4)))
	if f < h {
		goto c
	}
	if o+h <= f {
		goto c
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	q = 2
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+(f-h)<<(uint(q)%32)+g<<(uint(q)%32))), 0, 4)))
	s = W
i:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 1244686
	t = 1
	m.T0[Y].(func(*base.Module, i, i, i, i, i))(m, l1, t, 13117, s, c+16)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		d = t
		goto b
	}
a:
	return 0
d:
	s = 433701
	goto i
c:
	r = e + 4
	if r != 0 {
		g = o + g
		e = r
		goto h
	}
	goto d
	goto d
}
func Fn44887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, d, h, l, n, o, e, q, r, s, t, w, x, y, z i
	var A, C, D, E, c, F, G, H, K, L, N, O, P i
	var Q j
	f = Fn45046(m, l0, l1, l2, l0+16, l3, l4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5848, 4)))
	if d == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(l1))+v(k[10])))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	r = *I(p.Add(a, u(e)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	m.T0[s].(func(*base.Module, i))(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+v(k[10]))) = q
b:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6048, 1))) = b(w)
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if x != 1 {
		goto c
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	*J(p.Add(a, v(u(l1))+1440)) = Q
c:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))))
	if y != 1 {
		goto d
	}
	z = i(*B(p.Add(a, v(u(l1))+v(k[8]))))
	if z != 1 {
		goto e
	}
	A = 0
	*B(p.Add(a, v(u(l1))+v(k[8]))) = b(A)
e:
	C = i(*B(p.Add(a, v(u(l1))+v(k[9]))))
	if C != 1 {
		goto f
	}
	D = 0
	*B(p.Add(a, v(u(l1))+v(k[9]))) = b(D)
f:
	E = 0
	*B(p.Add(a, v(u(l0))+80)) = b(E)
d:
	c = *I(p.Add(a, v(u(l0))+8))
	if c == 0 {
		goto g
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5172, 1))))
	if F != 1 {
		goto h
	}
	G = 0
	*B(p.Add(a, v(u(c))+v(k[8]))) = b(G)
h:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5173, 1))))
	if H != 1 {
		goto i
	}
	K = 0
	*B(p.Add(a, v(u(c))+v(k[9]))) = b(K)
i:
	L = *I(p.Add(a, u(c)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	m.T0[N].(func(*base.Module, i))(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(P+384)), 0, 4))) = 0
g:
	return f
a:
	return 0
}
func Fn45013(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, c, t, w, x, y, z, A, f, g, C, h, k, l, d i
	var D, E, F, G, e, H, J, n, o, K, q, r, L, N i
	var O j
	s = m.G0
	b = s - 32
	m.G0 = b
	c = Fn9646(m, b+4, 807329)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	Fn45004(m, b+16, l2, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if f != 0 {
		d = f
		goto a
	}
	g = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if h < g {
		goto d
	}
	k = h
e:
	if k == 16 {
		d = g
		goto a
	}
	l = 3
	*I(p.Add(a, v(u(b))+16)) = l
	d = l
a:
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < D {
		e = d
		goto f
	}
	E = *I(p.Add(a, u(c)))
	F = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
	G = *I(p.Add(a, v(u(b))+16))
	e = G
f:
	if e == 0 {
		goto g
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	q = 0
	r = H
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = q
	*I(p.Add(a, u(l0))) = e
	if -1 < base.I32_extend8_s(r) {
		goto i
	}
	L = *I(p.Add(a, v(u(b))+20))
	N = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, L, N&2147483647)
	a = m.M
i:
	m.G0 = b + 32
	return
c:
	x = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < y {
		goto j
	}
	z = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
b:
	return
d:
	k = C
	goto e
g:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if n < 0 {
		goto k
	}
	o = b + 20
l:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = K
	r = n
	goto h
k:
	o = J
	goto l
}
func Fn45368(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, c, x, f, g, d, y, h, k, l, n, b, z, A, B, C i
	var D, o, q, r, E, F, s, G, H, J, K, L, e, t, N, O i
	var P, Q i
	var R j
	_, _, _ = B, J, P
	w = m.G0
	c = w - 32
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, u(l0)))
	g = base.I32_div_s(x-f, i(72))
	d = g + 1
	if 59652324 <= u(d) {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = base.I32_div_s(y-f, i(72))
	k = h << 1
	if u(d) < u(k) {
		goto d
	}
	l = d
e:
	if u(h) < 29826161 {
		goto f
	}
	n = 59652323
g:
	b = Fn45378(m, c+12, n, g, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	B = Fn45310(m, A, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *I(p.Add(a, v(u(b))+8))
	o = 72
	*I(p.Add(a, v(u(b))+8)) = D + o
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, v(u(b))+4))
	F = base.I32_div_s(r-q, i(-72))
	s = E + F*o
	Fn45379(m, l0, q, r, s)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(l0))) = s
	t = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(l0))+4)) = t
	N = *I(p.Add(a, v(u(l0))+8))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = O
	*I(p.Add(a, v(u(b))+12)) = N
	*I(p.Add(a, u(b))) = e
	P = Fn45380(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.G0 = c + 32
	return t
c:
	Fn45381(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	J = Fn45380(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
a:
	return 0
d:
	l = k
	goto e
f:
	n = l
	goto g
}
func Fn45507(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, c, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F i
	var G, H, K j
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2<<2)), 11017120, 4)))
	c = Fn9646(m, b+20, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if g < 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = h
	G = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = G
d:
	Fn45614(m, l0, l1, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < A {
		goto f
	}
	B = *I(p.Add(a, v(u(b))+8))
	C = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, B, C&2147483647)
	a = m.M
f:
	D = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < D {
		goto g
	}
	E = *I(p.Add(a, u(c)))
	F = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
g:
	m.G0 = b + 32
	return
a:
	w = i(m.ExcTag)
	K = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
b:
	return
c:
	k = *I(p.Add(a, u(c)))
	l = *I(p.Add(a, v(u(c))+4))
	Fn7948(m, b+8, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
e:
	q = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < r {
		goto i
	}
	s = *I(p.Add(a, v(u(b))+8))
	t = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, s, t&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto a
}
func Fn46048(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46174(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46172(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46054(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46177(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46175(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46058(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46061(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46059(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46066(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46187(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46185(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46071(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46180(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46178(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46076(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46184(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46182(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46081(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46190(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46188(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46086(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46193(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46191(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46090(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46093(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46091(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46098(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46101(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46099(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46105(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46108(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46106(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46113(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46198(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46196(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46118(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46201(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46199(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46123(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46204(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46202(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46127(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46130(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46128(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46134(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46137(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46135(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46210(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46174(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46172(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46214(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46177(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46175(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46218(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46061(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46059(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46221(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46187(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46185(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46225(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46180(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46178(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46228(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46184(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46182(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46232(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46190(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46188(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46236(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46193(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46191(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46240(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46093(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46091(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46245(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46101(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46099(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46249(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46108(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46106(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46253(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46198(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46196(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46257(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46201(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46199(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46261(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46204(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46202(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46265(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46130(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46128(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46269(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46137(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46135(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46368(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, d, c, l, n, o, e, q, r, s, t, b, D, w, E, F i
	var x, f, y, g, z, G, H, A, h, k, K, B, L i
	var N, O j
	C = m.G0
	d = C - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(l) <= u(c) {
		goto b
	}
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = N
	B = c + 8
c:
	*I(p.Add(a, v(u(l0))+4)) = B
	m.G0 = d + 32
	return
d:
	Fn22827(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = *I(p.Add(a, u(l0)))
	o = (c - n) >> 3
	e = o + 1
	if 536870912 <= u(e) {
		goto d
	}
	q = l - n
	r = q >> 2
	if u(e) < u(r) {
		goto e
	}
	s = e
f:
	if u(q) < 2147483640 {
		goto g
	}
	t = 536870911
h:
	b = Fn22825(m, d+12, t, o, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = O
	*I(p.Add(a, v(u(b))+8)) = w + 8
	E = *I(p.Add(a, v(u(b))+4))
	F = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, u(l0)))
	f = F - x
	y = E - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, y, x, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = y
	z = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = z
	G = *I(p.Add(a, v(u(l0))+8))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = H
	*I(p.Add(a, v(u(b))+12)) = G
	*I(p.Add(a, u(b))) = g
	A = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if A == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (A-h+7)&-8
j:
	k = *I(p.Add(a, u(b)))
	if k == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, k, K-k)
	a = m.M
k:
	B = z
	goto c
e:
	s = r
	goto f
g:
	t = s
	goto h
a:
	return
}
func Fn46616(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn46619(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn46617(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn46851(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn47125(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn47123(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn49714(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, g, k, b, l, n, e, o, q, r, s, t, w, x, y i
	var z, A, B, C, D, f i
	var E, F, G, K, L j
	_ = x
	d = m.G0
	c = Fn52206(m, 272, 16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	if c == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 4))) = 11072216
	b = Fn50491(m, c, 11070336, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+216)) = 11070032
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11069460
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 220, 4))) = n
	e = b + 224
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 235, 1))))
	if o < 0 {
		goto e
	}
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l0+224)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = E
	f = 232
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 4))) = q
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 238, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 238, 4))) = A
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 248, 8))) = K
	B = i(*H(p.Add(a, v(u(l0))+236)))
	*H(p.Add(a, v(u(b))+236)) = h(B)
	C = *I(p.Add(a, v(u(l0))+244))
	*I(p.Add(a, v(u(b))+244)) = C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 256, 4))) = D
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 264, 8))) = L
d:
	return c
c:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
a:
	z = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9058(m, c)
	a = m.M
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto b
e:
	r = *I(p.Add(a, v(u(l0))+224))
	s = *I(p.Add(a, v(u(l0))+228))
	Fn16351(m, e, r, s)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto f
	}
	w = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	x = Fn50473(m, b, 11070336)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
}
func Fn49788(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, r, s, t, w, d, x, y, z, A, C, e, D, E, F i
	var G, H, J, K, L, N, f, c, g, O, P, Q, R, S, T, V i
	var W, X, Y, Z, h, k, l, aa, ab, ac, ad, n i
	var ae, af, ag, ah, ai, aj j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	ae = Fn47993(m, l1, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn51879(m, l0, o, ae)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		n = 1
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 52, 4)))
	af = m.T0[y].(func(*base.Module, i) j)(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*U(p.Add(a, v(u(l0))+8)) = u(af)
	A = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 48, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 52, 4)))
	ag = m.T0[E].(func(*base.Module, i) j)(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*U(p.Add(a, v(u(l0))+16)) = u(ag)
	G = *I(p.Add(a, v(u(l0))+24))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 168, 4)))
	ah = Fn47993(m, l1, 2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn48784(m, H, ah)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = K
	N = *I(p.Add(a, u(l1)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if g == 0 {
		goto e
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if O&P == 0 {
		goto b
	}
c:
	h = -1
	k = f
f:
	*I(p.Add(a, v(u(l0))+12)) = h
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 52, 4)))
	aj = m.T0[ab].(func(*base.Module, i) j)(m, l)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+20)) = b(base.B2i32(aj != 0))
	ad = *I(p.Add(a, v(u(l0))+28))
	n = base.B2i32(ad == 0)
d:
	return n
a:
	return 0
b:
	V = *I(p.Add(a, u(c)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 52, 4)))
	ai = m.T0[W].(func(*base.Module, i) j)(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, u(l1)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 48, 4)))
	h = base.I32_wrap_i64(ai)
	k = Z
	goto f
e:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if Q != 1 {
		goto g
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))))
	if R != 0 {
		goto c
	}
	goto b
g:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 1690, 1))))
	if T != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn50113(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn50224(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn50222(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn51548(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, l, n, o, q, r, s, t, w, x, y, z, A, d, e, b i
	var f, B, C, D, g, c, E, h, j, F, G, H, J, K, L i
	_, _, _, _, _, _ = k, x, z, E, G, K
	k = Fn46689(m, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn48764(m, l2, l0+16, 406314, 4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn48764(m, l2, l0+36, 81146, 7)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn48767(m, l2, l0+48, 125390, 7)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn48767(m, l2, l0+80, 537621, 15)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn48764(m, l2, l0+112, 396023, 6)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn48764(m, l2, l0+124, 373102, 16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn46690(m, l2, 5)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn46691(m, l2, 151805, 5)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn48769(m, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	if d == e {
		goto b
	}
	b = d
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 44, 4)))
	m.T0[C].(func(*base.Module, i, i, i))(m, f+4, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = b + 4
	c = *I(p.Add(a, v(u(l0))+140))
	E = base.B2i32(b == c)
	if b == c {
		goto d
	}
	h = g
e:
	if b == c {
		goto f
	}
	j = g
g:
	if j != e {
		b = h
		goto c
	}
b:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, v(u(l2))+16)) = F + -8
	G = Fn48770(m, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, v(u(l2))+16))
	*I(p.Add(a, v(u(l2))+16)) = J + -8
	K = Fn48911(m, l2)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		return
	}
a:
	return
d:
	h = b
	goto e
f:
	j = c
	goto g
}
func Fn51946(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, o, b, d, q, g, h, r, s, c, t, w, x, y, z, k i
	var A, B, C, D, E, l, F, e, G, H, K, L, N, O, P, Q i
	var R, S i
	var n, T, U j
	_, _, _, _ = C, G, P, R
	f = 0
	o = m.G0
	b = o - 112
	m.G0 = b
	d = Fn51947(m, b+24, l0, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, v(u(g))+4)) = 115
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = n
	*I(p.Add(a, u(b))) = l0
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 14839120, 4)))
	if s == r {
		e = f
		goto c
	}
	c = 14839120
f:
	t = Fn51948(m, l0, d, c, -1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if t == 0 {
		goto g
	}
	e = 1
c:
	G = Fn18578(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = h
	L = Fn46675(m, l0, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	R = Fn51949(m, d)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 112
		return L
	}
b:
	return 0
a:
	O = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	P = Fn51949(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto b
h:
	e = k
	goto c
e:
	l = c + 24
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if (k^-1)&base.B2i32(F != 0) != 0 {
		c = l
		goto f
	}
	goto h
d:
	B = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	C = Fn18578(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
g:
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 14840796, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = Fn18583(m, l0, y, z, x, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	goto e
	goto e
}
func Fn52110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var x u
	a := m.M
	var d, j, k, b, y, z, A, B, C, e, f, D, E, g, h, F i
	var l, G, H, n, o, q, r, s, c, t, w i
	_, _ = B, E
	if l2 != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if d == 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 60, 4)))
	b = j
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	if z != k {
		goto d
	}
	A = *I(p.Add(a, u(b)))
	if A != 0 {
		goto e
	}
	B = Fn9521(m, b, 1)
	a = m.M
f:
	g = *I(p.Add(a, v(u(b))+52))
	if g != b {
		goto g
	}
	l = 0
h:
	*I(p.Add(a, v(u(l0))+152)) = l
i:
	*I(p.Add(a, v(u(b))+52)) = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	*I(p.Add(a, v(u(l1))+28)) = G + 1
d:
	if b != d {
		b = y
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = l1
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	*I(p.Add(a, v(u(l1))+44)) = H | 128
	return
a:
	n = 104
	o = l0 + n
	q = 108
	r = l0 + q
	if l2 != 0 {
		goto j
	}
	s = n
k:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 4)))
	if c == 0 {
		goto l
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = l1
	*I(p.Add(a, u(c))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = c
	if l3 == 0 {
		goto b
	}
	if l2 != 0 {
		goto m
	}
	w = o
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = l1
	return
e:
	C = *I(p.Add(a, v(u(b))+12))
	if C == 0 {
		goto o
	}
	e = b + 8
p:
	x++
	if x&16383 == 0 {
		base.SpinRelax()
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	D = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(f), base.Ui32(f+1)))
	if f != D {
		goto p
	}
	E = Fn9368(m, e, 1)
	a = m.M
o:
	goto f
g:
	h = *I(p.Add(a, v(u(b))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 4))) = h
	F = *I(p.Add(a, v(u(l0))+152))
	if F != b {
		goto i
	}
	l = h + -52
	goto h
b:
	return
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = l1
	goto b
j:
	s = q
	goto k
m:
	w = r
	goto n
}
func Fn52164(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, L, b, s, c, t, d, e, w, f, g, x, h, y, j, z i
	var A, C, D, E, N, O, F, k, l, G, n, H, o, J, K, q i
	r = 0
	L = m.G0
	b = L - 16
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(c) <= u(s) {
		E = r
		goto b
	}
	t = 0
	d = s
	e = -1
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if w == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = w
	f = 0
	g = b + 8
f:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if x == 0 {
		goto g
	}
	h = 0
	y = e - f
h:
	j = 1
	z = y + j
	if i(u(x)>>(uint(h)%32))&j == 0 {
		h = h + j
		y = z
		goto h
	}
	q = z
c:
	return q
a:
	q = -1
	goto c
b:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	O = *I(p.Add(a, v(u(l0))+8))
	F = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = N & (O ^ F)
	k = r
	l = E + F
i:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+12+k)), 0, 1))))
	if G == 0 {
		goto j
	}
	n = 0
	H = l
k:
	o = 1
	J = H + o
	if i(u(G)>>(uint(n)%32))&o == 0 {
		n = n + o
		H = J
		goto k
	}
	q = J
	goto c
l:
	E = C << 5
	goto b
e:
	C = t + 1
	D = d + 4
	if u(D) < u(c) {
		t = C
		d = D
		e = e + 32
		goto d
	}
	goto l
g:
	A = f + -8
	if A != -32 {
		f = A
		g = g + 1
		goto f
	}
	goto a
j:
	K = k + 1
	if K != 4 {
		k = K
		l = l + 8
		goto i
	}
	goto a
	goto a
}
func Fn52415(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, T, U, V j
	_ = t
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = Fn9646(m, l0, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = Fn9646(m, b+12, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = Q
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	l = Fn9646(m, b+32, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	q = Fn9646(m, b+44, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	t = Fn9646(m, b+56, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	return b
a:
	L = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < N {
		goto f
	}
	O = *I(p.Add(a, u(b)))
	P = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, O, P&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
d:
	return 0
b:
	F = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < G {
		goto g
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	K = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, H, K&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
c:
	B = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < C {
		goto h
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	E = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, D, E&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto b
e:
	x = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 55, 1))))
	if -1 < y {
		goto i
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	A = *I(p.Add(a, v(u(b))+52))
	Fn9018(m, z, A&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto c
}
func Fn52503(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn52506(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn52504(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn52508(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn52511(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn52509(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn52900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, k, l, n, f, o, e, q, g, r, s, t, w, x, y i
	var z, A, C, D, h, E, F, G, H, K, L, N, O i
	var P j
	_ = q
	d = m.G0
	c = Fn52812(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn52818(m, c, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 239, 1))))
	if n != 1 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 4)))
	if f == 0 {
		goto e
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6321, 1))))
	if o != 0 {
		goto c
	}
e:
	e = 0
	*B(p.Add(a, v(u(c))+239)) = b(e)
	*I(p.Add(a, v(u(c))+240)) = e
	q = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, e, i(18426988), 4))), base.Ui32(i(1))))
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 420, 4))) = 0
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(64), 4)))))
	if g == 0 {
		goto f
	}
	if g == 1 {
		goto d
	}
	r = i(*B(p.Add(a, v(u(c))+40)))
	if r&1 != 0 {
		goto d
	}
f:
	Fn57027(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 440, 8))) = 0
	if l2 != 0 {
		goto g
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1442, 1))))
	if t&24 != 0 {
		goto h
	}
g:
	w = Fn58780(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(64), 4)))))
	if y != 1 {
		goto i
	}
	z = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(64), 4))), u(z))
i:
	A = 0
	*B(p.Add(a, v(u(c))+225)) = b(A)
	h = w
j:
	E = *I(p.Add(a, v(u(c))+264))
	F = Fn52799(m, h, 0, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	Fn52819(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto k
	}
	return F
a:
	return 0
b:
	H = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn52819(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto l
	}
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
h:
	C = Fn58783(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	h = C
	goto j
l:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53126(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn53130(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn53128(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn53241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, c, q, r, g, s, h, l, t, w, n, x, y, z, A, C i
	var D, E, e, F, f, G, H, K, L, d i
	var N j
	_, _ = y, K
	o = m.G0
	c = o - 176
	m.G0 = c
	q = Fn53122(m, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		d = 1
		goto b
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	s = 0
	h = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514192, 1))))
	*B(p.Add(a, u(l2))) = b(h)
	if h == g {
		d = s
		goto b
	}
	if g != 0 {
		goto c
	}
	l = 0
	*B(p.Add(a, u(l2))) = b(l)
	d = l
b:
	m.G0 = c + 176
	return d
a:
	return 0
c:
	t = 0
	w = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if w != 1 {
		goto d
	}
	n = Fn52838(m, c+24, 1, 12876)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 11150416
	y = Fn59015(m, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = t
	goto b
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 21642
	*I(p.Add(a, v(u(c))+16)) = 518332
	N = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+8)) = N
	Fn52839(m, 18516420, c+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = Fn58510(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto e
	}
	E = 1
	*B(p.Add(a, u(l2))) = b(E)
e:
	e = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18516420), 4))), u(e))
	F = base.AtomicLoad32_8u(m, e, i(18516448))
	if F != 1 {
		d = e
		goto b
	}
	f = 0
	base.AtomicStore32_8(m, f, i(18516448), f)
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18516424, 4)))
	Fn57688(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = 0
	L = *I(p.Add(a, k[11]))
	*I(p.Add(a, k[11])) = L + 1
	d = f
	goto b
}
func Fn53391(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, l, n, o, q, r, s, e, t, c, w, f, g, d, h, x i
	var y, z, A, C, D, E i
	var F, G, H j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	if k != 89389 {
		goto c
	}
	l = *I(p.Add(a, v(u(l1))+40))
	if l != 0 {
		goto d
	}
	n = i(*B(p.Add(a, v(u(l1))+48)))
	if n == 1 {
		goto e
	}
	o = *I(p.Add(a, u(l1)))
	if o != l2 {
		goto f
	}
	q = i(*B(p.Add(a, v(u(l1))+8)))
	if q != 1 {
		goto g
	}
	F = *J(p.Add(a, v(u(l1))+56))
	*J(p.Add(a, v(u(l1))+64)) = F
	r = *I(p.Add(a, v(u(l1))+16))
	Fn57688(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 73, 1))))
	if e == 1 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18514684, 4)))
	if base.B2i32(e == 4)&base.B2i32(t == 5) != 0 {
		goto b
	}
	c = *I(p.Add(a, u(l1)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 1))))
	if w != 1 {
		goto b
	}
	f = *I(p.Add(a, v(u(c))+76))
	g = *I(p.Add(a, v(u(c))+80))
	if f == g {
		goto h
	}
	d = f
i:
	G = *J(p.Add(a, base.MemoryEA(m, v(u(d+56)), 0, 8)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(d+64)), 0, 8)))
	if G != H {
		goto b
	}
	h = d + 96
	if h != g {
		d = h
		goto i
	}
h:
	x = 0
	*B(p.Add(a, v(u(c))+208)) = b(x)
	Fn53390(m, l0+68, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	Fn53368(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	return
f:
	Fn58989(m, 440837, 512239, 3089)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 484990, 512239, 3088)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1085099, 512239, 3087)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 842208, 512239, 3086)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn53517(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, c, q, h, r, e, s, g, t, k, l, f, w, x, n i
	var y, z, A, C, D, E, F, G, H, K, L, N i
	var O, P j
	_ = s
	o = m.G0
	d = o - 16
	m.G0 = d
	c = Fn9646(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = 0
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = h
	if l2 == h {
		goto b
	}
	r = *I(p.Add(a, v(u(c))+4))
	e = i(*S(p.Add(a, v(u(c))+11)))
	s = base.B2i32(e < 0)
	if e < 0 {
		goto c
	}
	g = e
d:
	if g == 0 {
		goto b
	}
	t = *I(p.Add(a, u(c)))
	if e < 0 {
		goto e
	}
	k = c
f:
	l = g
	f = k
g:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if w != 92 {
		goto h
	}
	x = 47
	*B(p.Add(a, u(f))) = b(x)
h:
	n = l + -1
	if n != 0 {
		l = n
		f = f + 1
		goto g
	}
b:
	Fn53432(m, d+4, c, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto i
	}
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < H {
		goto j
	}
	K = *I(p.Add(a, v(u(c))+12))
	L = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, K, L&2147483647)
	a = m.M
j:
	P = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = P
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = N
	m.G0 = d + 16
	return c
a:
	return 0
c:
	g = r
	goto d
e:
	k = t
	goto f
i:
	z = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < A {
		goto k
	}
	C = *I(p.Add(a, v(u(c))+12))
	D = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, C, D&2147483647)
	a = m.M
k:
	E = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < E {
		goto l
	}
	F = *I(p.Add(a, u(c)))
	G = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto a
}
func Fn53521(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E i
	var F, G, H j
	_ = w
	c = m.G0
	a = c - 64
	m.G0 = a
	Fn53197(m, a+12, l1)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn53522(m, a+24, a+12)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a+32)), 0, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a+56)), 0, 4))) = l
	G = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 48, 8))) = G
	n = i(*S(p.Add(b, v(u(a))+47)))
	if -1 < n {
		goto c
	}
	o = *I(p.Add(b, v(u(a))+36))
	q = *I(p.Add(b, v(u(a))+44))
	Fn9018(m, o, q&2147483647)
	b = m.M
c:
	r = i(*S(p.Add(b, v(u(a))+23)))
	if -1 < r {
		goto d
	}
	s = *I(p.Add(b, v(u(a))+12))
	t = *I(p.Add(b, v(u(a))+20))
	Fn9018(m, s, t&2147483647)
	b = m.M
d:
	w = Fn53516(m, l0, a+48, 0)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	C = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 59, 1))))
	if -1 < C {
		goto f
	}
	D = *I(p.Add(b, v(u(a))+48))
	E = *I(p.Add(b, v(u(a))+56))
	Fn9018(m, D, E&2147483647)
	b = m.M
f:
	m.G0 = a + 64
	return
a:
	return
b:
	f = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	g = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 23, 1))))
	if -1 < g {
		goto g
	}
	h = *I(p.Add(b, v(u(a))+12))
	k = *I(p.Add(b, v(u(a))+20))
	Fn9018(m, h, k&2147483647)
	b = m.M
g:
	{
		m.ExcTag = u(f)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
e:
	y = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	z = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 59, 1))))
	if -1 < z {
		goto h
	}
	A = *I(p.Add(b, v(u(a))+48))
	B = *I(p.Add(b, v(u(a))+56))
	Fn9018(m, A, B&2147483647)
	b = m.M
h:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto a
}
func Fn53747(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, g, c, d, t, e, h, F, j, w, x, b, G, l, y, n i
	var o, H, z, q, A, r, s, J, f, B, C, K, L, D, N, O i
	var P i
	_ = F
	E = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18406532, 4)))
	c = g + 4
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if d == E {
		b = c
		goto c
	}
	t = c
	e = d
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	F = base.B2i32(u(l0) < u(h))
	if u(l0) < u(h) {
		goto e
	}
	j = t
f:
	if u(l0) < u(h) {
		goto g
	}
	w = 4
h:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e+w)), 0, 4)))
	if x != 0 {
		t = j
		e = x
		goto d
	}
	b = j
c:
	G = *I(p.Add(a, u(g)))
	if b == G {
		goto i
	}
	if b != c {
		goto j
	}
	if d == 0 {
		goto k
	}
	l = d
l:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if y != 0 {
		l = y
		goto l
	}
	f = l
a:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 184, 4)))
	L = *I(p.Add(a, k[12]))
	D = i(u(l0-K) >> (uint(L) % 32))
	N = *I(p.Add(a, u(B)))
	if u(N) <= u(D) {
		goto m
	}
	return C + D*264
e:
	j = e
	goto f
g:
	w = 0
	goto h
m:
	Fn58989(m, 363084, 513838, 3564)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 1467571, 513838, 3552)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if z == 0 {
		goto n
	}
	q = z
o:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if A != 0 {
		q = A
		goto o
	}
	f = q
	goto a
k:
	n = c
p:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n == H {
		n = o
		goto p
	}
	f = o
	goto a
n:
	r = b
q:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if r == J {
		r = s
		goto q
	}
	f = s
	goto a
b:
	return 0
}
func Fn54234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, w, c, x, d, y, z, g, A, C, e, D, E, F, h, G i
	var H, J, j, K, L, k, N, O, P, Q, R, T, l, n, U, V i
	var o, W, X, f, Y, Z, aa, q, ab, ac, ad, r, ae, af, s, ag i
	var ah, ai, aj i
	_, _, _, _ = G, P, ab, ai
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 164, 4)))
	c = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	d = l0
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+-48)), 0, 4)))
	g = d + z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	e = m.T0[C].(func(*base.Module, i) i)(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if F < 0 {
		goto e
	}
	h = e
f:
	G = Fn7951(m, l2, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l1 == 0 {
		goto g
	}
	J = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if L < J {
		goto h
	}
	k = l2
i:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 108, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 48, 4)))
	P = m.T0[O].(func(*base.Module, i, i) i)(m, j, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
g:
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < R {
		goto j
	}
	T = *I(p.Add(a, u(l3)))
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(l)
	*I(p.Add(a, v(u(l3))+4)) = l
k:
	if c == 0 {
		goto b
	}
	U = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+-48)), 0, 4)))
	o = l0 + V
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 20, 4)))
	f = m.T0[X].(func(*base.Module, i) i)(m, o)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if aa < 0 {
		goto l
	}
	q = f
m:
	ab = Fn7951(m, l3, q)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	ad = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ae = *I(p.Add(a, u(l3)))
	af = i(*S(p.Add(a, v(u(l3))+11)))
	if af < ad {
		goto n
	}
	s = l3
o:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 108, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 48, 4)))
	ai = m.T0[ah].(func(*base.Module, i, i) i)(m, r, s)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	d = c
	goto d
e:
	h = E
	goto f
h:
	k = K
	goto i
j:
	n = 0
	*B(p.Add(a, v(u(l3))+11)) = b(n)
	*B(p.Add(a, u(l3))) = b(n)
	goto k
l:
	q = Z
	goto m
n:
	s = ae
	goto o
}
func Fn54312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, k, l, n, e, d, o, q, r, f, s, g, t, w, x i
	var y, z j
	h = m.G0
	c = h - 32
	m.G0 = c
	if 9 <= l2 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2<<2)), 14853792, 4)))
	l = Fn54009(m, k, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4))) = 1
	*J(p.Add(a, v(u(l0))+84)) = 4294967296
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = d
	*B(p.Add(a, v(u(l0))+92)) = b(d)
	*I(p.Add(a, v(u(l0))+96)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 8))) = 0
	*I(p.Add(a, v(u(l0))+76)) = d
	*I(p.Add(a, v(u(l0))+108)) = d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 49, 1))))
	if q&128 == d {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 565
	*I(p.Add(a, v(u(c))+24)) = 338747
	y = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+16)) = y
	Fn54362(m, 1, e, l0, 0, c+16, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	g = 0
	*I(p.Add(a, v(u(l0))+136)) = g
	*B(p.Add(a, v(u(l0))+92)) = b(g)
	*I(p.Add(a, v(u(l0))+128)) = 3
	t = Fn54313(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = c + 32
	return t
c:
	Fn58989(m, 804174, 517262, 272)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 568
	*I(p.Add(a, v(u(c))+24)) = 338747
	z = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = z
	f = 1
	Fn54360(m, f, e, f, l0, 0, c+8, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn54611(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn54615(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn54613(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn55007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, e, c, w, f, x, g, h, j, d, y, z, A, l i
	var n, o, q, B, k, r, C i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, u(l0)))
	t = base.I32_div_s(s-b, i(24))
	if u(t) < u(l3) {
		goto e
	}
	e = *I(p.Add(a, v(u(l0))+4))
	c = e - b
	w = base.I32_div_s(c, i(24))
	if u(l3) <= u(w) {
		goto f
	}
	f = l1 + c
	if e == b {
		g = e
		goto g
	}
	if c == 0 {
		goto h
	}
	base.MemoryCopy(m, b, l1, c)
h:
	x = *I(p.Add(a, v(u(l0))+4))
	g = x
g:
	h = l2 - f
	if l2 == f {
		goto a
	}
	if h == 0 {
		goto a
	}
	base.MemoryCopy(m, g, f, h)
a:
	*I(p.Add(a, v(u(l0))+4)) = g + h
	return
e:
	d = *I(p.Add(a, u(l0)))
	if d == 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+4)) = d
	y = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, d, y-d)
	a = m.M
	*I(p.Add(a, v(u(l0))+8)) = 0
	*J(p.Add(a, u(l0))) = 0
i:
	if 178956971 <= u(l3) {
		goto j
	}
	z = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, u(l0)))
	l = base.I32_div_s(z-A, i(24))
	n = l << 1
	if u(l3) < u(n) {
		goto k
	}
	o = l3
l:
	if u(l) < 89478485 {
		goto m
	}
	q = 178956970
n:
	Fn53200(m, l0, q)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	k = l2 - l1
	r = *I(p.Add(a, v(u(l0))+4))
	if l2 == l1 {
		goto c
	}
	if k == 0 {
		goto c
	}
	base.MemoryCopy(m, r, l1, k)
c:
	*I(p.Add(a, v(u(l0))+4)) = r + k
	return
f:
	j = l2 - l1
	if l2 == l1 {
		goto d
	}
	if j == 0 {
		goto d
	}
	base.MemoryCopy(m, b, l1, j)
d:
	*I(p.Add(a, v(u(l0))+4)) = b + j
	return
j:
	Fn53201(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	o = n
	goto l
m:
	q = o
	goto n
b:
	return
}
func Fn55376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, d, t, h, w, x, e, b, y, k, f, z, A, B, l, c i
	var C, D, n, g, E, F, G i
	var o, q, r j
	s = m.G0
	d = Fn9055(m, 12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	h = Fn9036(m, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 9706628
	Fn9040(m, h, 9706744, 3542)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if c == 0 {
		goto e
	}
	n = c + 16
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = r
	g = c + 24
	E = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = E
	*I(p.Add(a, u(n))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = c
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	G = F + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(G))
e:
	*I(p.Add(a, v(u(l0))+4)) = c
	return l0
a:
	m.ExcPending = 0
	m.G0 = s
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = e
	o = 0
	*J(p.Add(a, u(d))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = l1
	*I(p.Add(a, v(u(l0))+16)) = e
	*I(p.Add(a, v(u(l0))+12)) = l2
	*J(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, u(l0))) = d
	b = Fn59055(m, e, 512, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	k = b + 16
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = q
	f = b + 24
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = z
	*I(p.Add(a, u(k))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	B = A + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), u(B))
f:
	*I(p.Add(a, v(u(l0))+8)) = b
	l = 0
	c = Fn59055(m, l, 512, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
b:
	return 0
}
func Fn55576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, h, c, d, s, t, w, x, y, o, z, e, A, n, C, q i
	var l, D, f, E, F, G, H, J, K, L, N, O, P, Q, R, S i
	var T, U, V, W, X, g, Y i
	var Z j
	_, _, _, _, _, _, _ = E, G, K, N, Q, T, V
	r = m.G0
	h = r - 160
	m.G0 = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 6728, 4)))
	t = *I(p.Add(a, v(u(d))+v(k[13])))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(base.B2i32(u(s) < u(t)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 38, 1))))
	o = Fn55555(m, d, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = o
	if l1 == 0 {
		g = e
		goto c
	}
	if o != 0 {
		g = e
		goto c
	}
	A = i(*B(p.Add(a, u(l2))))
	if A&255 == 0 {
		g = e
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = C + 1
	*I(p.Add(a, u(n))) = q
	if q != 12 {
		g = e
		goto c
	}
	*I(p.Add(a, u(n))) = 0
	l = Fn52838(m, h+8, 3, 11975)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 11150376
	f = l + 4
	E = Fn9639(m, f, 1362934, 58)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = Fn9639(m, f, 1536179, 9)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	J = *I(p.Add(a, v(u(d))+v(k[13])))
	K = Fn8119(m, f, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = Fn9639(m, f, 1536423, 12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *I(p.Add(a, v(u(d))+v(k[14])))
	Q = Fn8119(m, f, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	V = Fn59015(m, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(c))+4))
	g = X
c:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	m.G0 = h + 160
	return Y
a:
	return 0
b:
	S = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	T = Fn59015(m, l)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto a
}
func Fn55653(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn55643(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn55641(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn55682(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, c, D, E, F, G, H, h, d, K, q, L, g, l, n, r i
	var s, N, O, P, Q, e, t, R, w, S, x, T, y, V, W, o i
	var f, X, Y, z, Z, A, aa j
	_ = O
	C = m.G0
	c = C - 4160
	m.G0 = c
	Fn55674(m, c+160, 4000)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn57620(m, c+160)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		o = 0
		goto b
	}
	Fn57606(m, c+144, c+160)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8)))
	if f != -1 {
		goto e
	}
	H = m.G4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	d = c + 16
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(K)
	q = h + -120
	if 89 < u(q) {
		goto f
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q<<2)), 11141184, 4)))
	g = d
	l = L
	n = 127
g:
	if n == 0 {
		goto h
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(r)
	s = 1
	if r != 0 {
		g = g + s
		l = l + s
		n = n + -1
		goto g
	}
c:
	P = i(*B(p.Add(a, u(d))))
	if P == 0 {
		goto i
	}
	Q = Fn9471(m, d, 276951)
	a = m.M
	if Q != 0 {
		goto d
	}
i:
	e = 0
j:
	t = d + e
	if 127 == e {
		goto k
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[15]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(R)
	w = e + 1
	if w != 14 {
		e = w
		goto j
	}
d:
	*I(p.Add(a, v(u(c))+8)) = d
	*I(p.Add(a, v(u(c))+4)) = h
	*I(p.Add(a, u(c))) = c + 160
	x = 1016
	Fn52178(m, x, 0, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = x
b:
	m.G0 = c + 4160
	return o
a:
	return 0
e:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	*J(p.Add(a, v(u(l0))+128)) = X + f
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 8)))
	z = Y + f
	Z = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 420, 4))))
	A = z & (0 - Z)
	*J(p.Add(a, v(u(l0))+400)) = z - A
	aa = *J(p.Add(a, v(u(l0))+376))
	*J(p.Add(a, v(u(l0))+376)) = j(v(A)>>20) + aa
	y = 0
	V = Fn55683(m, l0, c+160, f, f, y, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = V
	goto b
f:
	O = Fn9475(m, h, d, 128)
	a = m.M
	goto c
h:
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(N)
	goto c
k:
	S = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(S)
	goto d
}
func Fn56183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int64, l16 int64) int32 {
	a := m.M
	var q, e, r, s, t, w, x, c, f, g, h, k, y, l, z, n i
	var o, d j
	_ = w
	q = l10
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = e
	*I(p.Add(a, v(u(l0))+60)) = l11
	*B(p.Add(a, v(u(l0))+56)) = b(q)
	*I(p.Add(a, v(u(l0))+52)) = l9
	*I(p.Add(a, v(u(l0))+48)) = l8
	*I(p.Add(a, v(u(l0))+44)) = l7
	*I(p.Add(a, v(u(l0))+40)) = l6
	*I(p.Add(a, v(u(l0))+36)) = l5
	*I(p.Add(a, v(u(l0))+32)) = l4
	*I(p.Add(a, v(u(l0))+28)) = l3
	*I(p.Add(a, v(u(l0))+24)) = l2
	*I(p.Add(a, v(u(l0))+20)) = e
	o = 0
	*J(p.Add(a, v(u(l0))+12)) = o
	*I(p.Add(a, v(u(l0))+8)) = l1
	*I(p.Add(a, u(l0))) = 11171528
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = e
	*I(p.Add(a, v(u(l0))+88)) = l14
	*I(p.Add(a, v(u(l0))+84)) = l13
	*J(p.Add(a, v(u(l0))+76)) = o
	*I(p.Add(a, v(u(l0))+72)) = l12
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(l0))+68)) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 264, 4)))
	w = Fn55172(m, l0+96, t, l15, l16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+160)), 0, 8))) = d
	c = 0
	*B(p.Add(a, v(u(l0))+140)) = b(c)
	*I(p.Add(a, v(u(l0))+136)) = c
	*J(p.Add(a, v(u(l0))+128)) = d
	f = *I(p.Add(a, v(u(l0))+8))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	h = *I(p.Add(a, v(u(l0))+60))
	k = Fn57879(m, c, c, 10, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 4))) = g
	l = Fn57880(m, k, h, f)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		n = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 312, 4))) = n
		*I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4))) = n
		*I(p.Add(a, v(u(l0))+4)) = l
		return l0
	}
a:
	return 0
}
func Fn56240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, z, A, B, l, n, C, d, f, g, b, D, E, F, G, H i
	var e, c, J, K, L, N, O, h, P, Q, R, S, T, o, q, r i
	var s, j, t, U, V, W, w, X, Y, Z, k, x i
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 344, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if l == n {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	d = C
	f = l
	g = 0
e:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	D = *I(p.Add(a, u(l1)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 344, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if d == H {
		o = d
		q = g
		goto c
	}
	e = d
	c = g
f:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 8, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if u(c) < u(L) {
		goto g
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = e + 4
	s = c + 1
	j = O
h:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if l3 == 0 {
		goto i
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	V = m.T0[U].(func(*base.Module, i, i, i, i) i)(m, b, l2, j, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	k = V
j:
	if k != 0 {
		goto d
	}
	x = f + 4
	if x == n {
		goto b
	}
	d = r
	f = x
	g = s
	goto e
a:
	return 0
b:
	return 0
d:
	return k
c:
	r = o
	s = q
	j = 0
	goto h
k:
	o = h
	q = c + 1
	goto c
g:
	h = e + 4
	P = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 344, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if h != T {
		e = h
		c = c + 1
		goto f
	}
	goto k
i:
	w = 0
	X = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i, i) i)(m, b, w, l2, j, w)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	k = Y
	goto j
	goto d
}
func Fn56361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, d, h, e, k, l, c, n, f, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E i
	var F, G, H j
	_, _, _ = s, y, C
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4))) = l2
	*I(p.Add(a, v(u(l0))+128)) = l1
	*I(p.Add(a, v(u(l0))+120)) = l3
	d = Fn9012(m, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = Fn8057(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	c = Fn9012(m, 8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l0
	*I(p.Add(a, u(c))) = e
	*I(p.Add(a, v(u(b))+12)) = 0
	*I(p.Add(a, v(u(b))+8)) = c
	f = Fn9533(m, b+4, 0, 23751, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if f == 0 {
		goto e
	}
	Fn8001(m, f, 476932)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, d, 4)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
a:
	return
e:
	*I(p.Add(a, v(u(b))+8)) = 0
	y = Fn56363(m, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+104))
	if A != 0 {
		goto f
	}
	B = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(l0))+104)) = B
	*I(p.Add(a, v(u(b))+4)) = 0
	C = Fn8048(m, b+4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.G0 = b + 16
	return
b:
	w = i(m.ExcTag)
	H = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto a
c:
	r = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	s = Fn56363(m, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto b
f:
	Fn8954(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56644(m *base.Module, l0 int32) {
	a := m.M
	var G, K, s, L, g, t, w, x, N, O, P, Q, R, S, l, T i
	var c, n, o, f, y, z, W, X, Y, A, C, Z, aa, ab, d, D i
	var ac, ad, ae, E, af, ag, q, ah i
	var F, ai, r, aj, ak, e j
	_, _, _ = P, W, Z
	G = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = (G + -1) & K
	s = *I(p.Add(a, v(u(l0))+20))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 184, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	t = 24
	w = 65280
	x = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = g<<(uint(t)%32) | g&w<<(uint(x)%32) | (i(u(g)>>(uint(x)%32))&w | i(u(g)>>(uint(t)%32)))
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 1108, 4)))
	P = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, s, i(16), 4))), base.Ui32(i(1))))
	Q = *I(p.Add(a, u(l0)))
	Fn57561(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if S != 0 {
		goto b
	}
	l = *I(p.Add(a, k[16]))
	F = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l, i(64), 8)))))
	if -1 < F {
		r = F
		goto e
	}
	ai = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l, i(72), 8)))))
	r = ai
e:
	aj = base.I64_div_u_s(r, j(496))
	ak = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l, i(2752), 8)))))
	if v(r+aj<<4+12) <= v(ak) {
		goto b
	}
	Fn57126(m, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	c = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1100, 4)))
	o = 1
	f = 0
	e = 0
	*J(p.Add(a, v(u(c))+544)) = e
	y = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1128, 1))) = b(o)
	*I(p.Add(a, v(u(c))+1084)) = f
	*J(p.Add(a, v(u(c))+1076)) = e
	z = c + 564
	*I(p.Add(a, v(u(c))+548)) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = f
	*I(p.Add(a, u(y))) = z
	W = 556
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	Y = X + o
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(Y))
	*J(p.Add(a, u(c))) = e
	A = c + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+540)) = f
	*J(p.Add(a, v(u(c))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = f
	C = c + 20
	*I(p.Add(a, v(u(c))+4)) = C
	*I(p.Add(a, u(A))) = C
	Z = 12
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	ab = aa + o
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(ab))
	*J(p.Add(a, v(u(c))+1104)) = 12231
	*J(p.Add(a, v(u(c))+1096)) = e
	*H(p.Add(a, v(u(c))+1088)) = h(f)
	*B(p.Add(a, v(u(c))+1090)) = b(f)
	*I(p.Add(a, v(u(c))+1112)) = c
	Fn57559(m, c)
	a = m.M
	d = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1100, 4)))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+D<<2)), 14862256, 1))))
	if ac != 1 {
		goto f
	}
	*I(p.Add(a, v(u(d))+1100)) = n
f:
	if n != 2 {
		q = d
		goto c
	}
	if D != 2 {
		q = d
		goto c
	}
	ad = i(*B(p.Add(a, v(u(d))+1090)))
	if ad != 1 {
		goto d
	}
	ae = *I(p.Add(a, v(u(d))+1092))
	Fn57557(m, 18416520, ae)
	a = m.M
	E = 0
	*I(p.Add(a, v(u(d))+1092)) = E
	*B(p.Add(a, v(u(d))+1090)) = b(E)
	af = *I(p.Add(a, v(u(d))+1100))
	if af != 2 {
		goto d
	}
	*I(p.Add(a, v(u(d))+1100)) = 0
d:
	*I(p.Add(a, v(u(d))+1100)) = 2
	ag = *I(p.Add(a, u(l0)))
	q = ag
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 1108, 4))) = O
	Fn56645(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		return
	}
a:
	return
}
func Fn56847(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var r, d, f, g, h, k, l, n, s, e, t, w, o, x, y, c i
	var q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 184, 4)))
	f = base.I32_wrap_i64(l1)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 63, 1))) = b(f)
	g = base.I32_wrap_i64(j(v(l1) >> 8))
	*B(p.Add(a, v(u(d))+62)) = b(g)
	h = base.I32_wrap_i64(j(v(l1) >> 16))
	*B(p.Add(a, v(u(d))+61)) = b(h)
	k = base.I32_wrap_i64(j(v(l1) >> 24))
	*B(p.Add(a, v(u(d))+60)) = b(k)
	l = base.I32_wrap_i64(j(v(l1) >> 32))
	*B(p.Add(a, v(u(d))+59)) = b(l)
	n = base.I32_wrap_i64(j(v(l1) >> 40))
	*B(p.Add(a, v(u(d))+58)) = b(n)
	s = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 184, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 49, 1))) = b(f)
	*B(p.Add(a, v(u(e))+48)) = b(g)
	*B(p.Add(a, v(u(e))+47)) = b(h)
	*B(p.Add(a, v(u(e))+46)) = b(k)
	*B(p.Add(a, v(u(e))+45)) = b(l)
	*B(p.Add(a, v(u(e))+44)) = b(n)
	t = Fn56833(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		return
	}
	o = 0
	for {
		x = *I(p.Add(a, u(l0)))
		y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 184, 4)))
		c = y + o
		*B(p.Add(a, base.MemoryEA(m, v(u(c+175)), 0, 1))) = b(f)
		*B(p.Add(a, base.MemoryEA(m, v(u(c+174)), 0, 1))) = b(g)
		*B(p.Add(a, base.MemoryEA(m, v(u(c+173)), 0, 1))) = b(h)
		*B(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 1))) = b(k)
		*B(p.Add(a, base.MemoryEA(m, v(u(c+171)), 0, 1))) = b(l)
		*B(p.Add(a, base.MemoryEA(m, v(u(c+170)), 0, 1))) = b(n)
		*B(p.Add(a, base.MemoryEA(m, v(u(c+169)), 0, 1))) = b(f)
		*B(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 1))) = b(g)
		*B(p.Add(a, base.MemoryEA(m, v(u(c+167)), 0, 1))) = b(h)
		*B(p.Add(a, base.MemoryEA(m, v(u(c+166)), 0, 1))) = b(k)
		*B(p.Add(a, base.MemoryEA(m, v(u(c+165)), 0, 1))) = b(l)
		*B(p.Add(a, base.MemoryEA(m, v(u(c+164)), 0, 1))) = b(n)
		q = o + 66
		if t*66 != q {
			o = q
			continue
		}
		break
		break
	}
	return
}
func Fn57236(m *base.Module, l0 int32) {
	a := m.M
	var g, c, h, d, k, e, q, b, l, n, r, s, t, w, x, y i
	var z, A, C, D i
	var E, F, G, H, K, L, f, N, o j
	_ = q
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1656, 4)))
	if g == 0 {
		goto c
	}
	c = *I(p.Add(a, v(u(l0))+1108))
	h = l0 + 1656
	d = g
	k = h
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	q = base.B2i32(u(e) < u(c))
	if u(e) < u(c) {
		goto e
	}
	b = d
f:
	if u(e) < u(c) {
		goto g
	}
	l = 0
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 4)))
	if n != 0 {
		d = n
		k = b
		goto d
	}
	if b == h {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if u(c) < u(r) {
		goto c
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 1))))
	if s == 1 {
		goto i
	}
	t = *I(p.Add(a, v(u(b))+28))
	if t != c {
		goto a
	}
	w = i(*B(p.Add(a, v(u(l0))+1112)))
	if w&255 != 0 {
		goto a
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 33, 1))))
	y = i(*B(p.Add(a, v(u(l0))+1113)))
	if x != y {
		goto a
	}
	E = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	F = *J(p.Add(a, v(u(l0))+1120))
	if E != F {
		goto a
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	H = *J(p.Add(a, v(u(l0))+1128))
	if G != H {
		goto a
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	L = *J(p.Add(a, v(u(l0))+1136))
	if K != L {
		goto a
	}
	f = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(576), 8)))))
	N = *J(p.Add(a, v(u(b))+48))
	o = *J(p.Add(a, v(u(b))+56))
	if base.B2i32(v(N) <= v(f))&base.B2i32(v(f) < v(o)) != 0 {
		goto j
	}
	if f != o {
		goto k
	}
j:
	return
k:
	Fn58989(m, 260778, 507661, 723)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn58989(m, 408457, 507661, 721)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 475430, 507661, 720)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1470454, 507661, 719)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b = k
	goto f
g:
	l = 4
	goto h
b:
	return
}
func Fn57244(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, l, n, o, q, r, s, t, w, x, y, z, A i
	var C, D, E, F, G, H, K, L, N i
	var O, P, Q, R, S, T, W, e, X, d, Y j
	_, _, _ = y, A, L
	f = m.G0
	c = f - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 1112
	*I(p.Add(a, v(u(c))+16)) = 507661
	O = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+8)) = O
	Fn52839(m, l0+2688, c+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn57247(m, c+16, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	P = *J(p.Add(a, v(u(c))+16))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	Fn57208(m, l0+1680, l0+1648, P, Q)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	Fn57111(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	A = 0
	C = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	*B(p.Add(a, k[17])) = b(C)
	S = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 2628, 4))))
	*J(p.Add(a, k[18])) = S
	T = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2856), 8)))))
	*J(p.Add(a, k[19])) = T
	W = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(896), 8)))))
	*J(p.Add(a, k[20])) = W
	e = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if -1 < e {
		d = e
		goto c
	}
	X = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8)))))
	d = X
c:
	Y = base.I64_div_u_s(d, j(496))
	*J(p.Add(a, k[21])) = d + Y<<4 + 12
	D = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(2688), 4))), u(D))
	E = base.AtomicLoad32_8u(m, l0, i(2716))
	if E != 1 {
		goto d
	}
	F = 0
	base.AtomicStore32_8(m, l0, i(2716), F)
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2692, 4)))
	Fn57688(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	L = 0
	N = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[11])) = N + 1
d:
	m.G0 = c + 32
	return
a:
	return
b:
	o = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(2688), 4))), u(q))
	r = base.AtomicLoad32_8u(m, l0, i(2716))
	if r != 1 {
		goto f
	}
	s = 0
	base.AtomicStore32_8(m, l0, i(2716), s)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2692, 4)))
	Fn57688(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	y = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[11])) = z + 1
f:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto a
g:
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
e:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, t, w, x, c, g, y, d, z, h, A, C, D i
	var E, l, n, F, G, H, K, L, N, O, P, Q, e i
	var o, R, f, S, T j
	_, _, _ = H, L, P
	q = 0
	r = m.G0
	b = r - 192
	m.G0 = b
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if s == 3 {
		e = q
		goto b
	}
	t = 2
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(t))
	w = Fn57397(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto d
	}
	c = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(c))
	g = 3984
	Fn52178(m, g, c, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = g
b:
	m.G0 = b + 192
	return e
d:
	d = Fn55504(m, b+172, 10, -1, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if h == 0 {
		goto e
	}
	A = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(A))
f:
	P = Fn55506(m, d)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		e = h
		goto b
	}
a:
	return 0
e:
	C = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if C != 0 {
		goto g
	}
	D = *I(p.Add(a, k[16]))
	Fn57343(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
g:
	l = *I(p.Add(a, k[16]))
	o = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l, i(64), 8)))))
	if -1 < o {
		f = o
		goto h
	}
	R = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l, i(72), 8)))))
	f = R
h:
	S = base.I64_div_u_s(f, j(496))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 8))) = f + S<<4 + 12
	n = Fn53202(m, b+8, 2, 14088, b+160)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 11150336
	L = Fn59015(m, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 3
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(O))
	goto f
c:
	G = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = Fn55506(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
}
func Fn57585(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, o, d, q, e, r, s, t, w, x, y, z, A, C, D i
	var E, F, c, G, g, H, J, k, K, L, N, h, l, O, P, f i
	var Q j
	_, _, _, _, _, _ = r, t, y, A, E, O
	n = m.G0
	b = n - 160
	m.G0 = b
	o = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if o != 1 {
		goto e
	}
	d = Fn52838(m, b+8, 1, 12578)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150416
	e = d + 4
	r = Fn9639(m, e, 1521528, 33)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = Fn9639(m, e, 1495911, 16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = Fn9478(m, l0)
	a = m.M
	y = Fn9639(m, e, l0, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = Fn9639(m, e, 1498852, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	O = Fn59015(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = 57
c:
	m.G0 = b + 160
	return f
e:
	c = Fn57586(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	f = 10
	goto c
a:
	return 0
b:
	D = i(m.ExcTag)
	Q = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto a
f:
	g = Fn57587(m, c, b+7, b+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if g == 0 {
		h = g
		goto d
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 7, 1))))
	if J&1 != 0 {
		h = g
		goto d
	}
	k = Fn57585(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if k != 10 {
		goto g
	}
	L = Fn57588(m, c, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = L
d:
	Fn9058(m, c)
	a = m.M
	if h != 0 {
		goto h
	}
	l = 11
i:
	f = l
	goto c
g:
	Fn9058(m, c)
	a = m.M
	f = k
	goto c
h:
	l = 10
	goto i
}
func Fn57897(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, e, s, c, t, f, w, x, y, z, A, C, D, E, F, G i
	var j, k, g, d, H, h, J, K, L, N, O, P, Q, R, S, T i
	var l, n, o, U, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	e = *I(p.Add(a, v(u(l0))+56))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if r != s {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if t != 14 {
		goto e
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if f == 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	*I(p.Add(a, v(u(c))+12)) = w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	*I(p.Add(a, v(u(c))+20)) = x
	y = i(*B(p.Add(a, v(u(f))+16)))
	*B(p.Add(a, v(u(c))+16)) = b(y)
	z = i(*B(p.Add(a, v(u(c))+17)))
	A = i(*B(p.Add(a, v(u(f))+17)))
	C = z&252 | A&3
	*B(p.Add(a, v(u(c))+17)) = b(C)
c:
	E = *I(p.Add(a, v(u(e))+36))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if G != 0 {
		n = e
		goto d
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	if j != 0 {
		q = j
		goto f
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	if k == 0 {
		goto a
	}
	g = k
g:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if H != 14 {
		goto h
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	if h == 0 {
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	*I(p.Add(a, v(u(d))+12)) = J
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	*I(p.Add(a, v(u(d))+20)) = K
	L = i(*B(p.Add(a, v(u(h))+16)))
	*B(p.Add(a, v(u(d))+16)) = b(L)
	N = i(*B(p.Add(a, v(u(d))+17)))
	O = i(*B(p.Add(a, v(u(h))+17)))
	P = N&252 | O&3
	*B(p.Add(a, v(u(d))+17)) = b(P)
b:
	R = *I(p.Add(a, v(u(g))+36))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	if T != 0 {
		n = g
		goto d
	}
	l = *I(p.Add(a, v(u(g))+8))
	if l != 0 {
		g = l
		goto g
	}
a:
	U = *I(p.Add(a, v(u(e))+4))
	q = U
f:
	*I(p.Add(a, v(u(l0))+56)) = q
i:
	return l0
e:
	Fn57876(m, c)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto c
	}
j:
	return 0
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	*I(p.Add(a, v(u(l0))+56)) = o
	if o != 0 {
		goto i
	}
	goto a
h:
	Fn57876(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto j
	}
	goto b
	goto b
}
func Fn58592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, o, f, q, r, h, s, g, t, w, c, x, k, y, z, A i
	var C, D, E, F, l, n, d, G, H, K, L i
	var N, O, P j
	e = l0 + 12
	Fn53125(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if f == -1 {
		goto c
	}
	q = *I(p.Add(a, v(u(l0))+4))
	if u(q) <= u(f) {
		goto d
	}
	r = *I(p.Add(a, v(u(l0))+8))
	h = r + f*48
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	*I(p.Add(a, v(u(l0))+64)) = s
	c = h
e:
	x = *I(p.Add(a, v(u(l0))+56))
	k = 1
	*I(p.Add(a, v(u(l0))+56)) = x + k
	y = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = y + k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l2
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))) = b(z)
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = N
	*I(p.Add(a, u(c))) = l1
	Fn53127(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+376)), 0, 4)))
	*I(p.Add(a, v(u(c))+16)) = D
	O = Fn7923(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = O
	F = *I(p.Add(a, u(c)))
	l = 4
	n = *I(p.Add(a, v(u(c))+4))
	switch n + -1 {
	case 0:
		d = l
		goto b
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
	if n == 18 {
		d = l
		goto b
	}
f:
	d = 24
b:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+d)), 0, 4)))
	P = Fn57690(m, G)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		*J(p.Add(a, v(u(c))+24)) = P
		return c
	}
a:
	return 0
h:
	Fn53127(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return 0
d:
	Fn58989(m, 134276, 507439, 148)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = *I(p.Add(a, v(u(l0))+60))
	t = *I(p.Add(a, v(u(l0))+4))
	if u(t) <= u(g) {
		goto h
	}
	*I(p.Add(a, v(u(l0))+60)) = g + 1
	w = *I(p.Add(a, v(u(l0))+8))
	c = w + g*48
	goto e
g:
	d = 28
	goto b
}
func Fn58715(m *base.Module) int32 {
	a := m.M
	var e, f, c, g, h, b, l, n, o, q, r, d, s, t, w, x i
	var y, z, A, B, C, D, E, F i
	var G j
	_, _, _, _ = w, z, D, E
	e = 0
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18516460, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 2482
	*I(p.Add(a, v(u(c))+8)) = 515630
	G = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = G
	Fn58611(m, g+8, e, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = *I(p.Add(a, k[22]))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(8), 4)))))
	if n != 0 {
		goto c
	}
	o = 0
	base.AtomicStore32_8(m, b, i(13), o)
c:
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(8), 4)))))
	if q == 0 {
		goto d
	}
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(8), 4)))))
	if r != -268435456 {
		goto e
	}
d:
	d = 536870912
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(8), 4))), base.Ui32(d)))
	if s+d <= 0 {
		goto f
	}
	t = base.AtomicLoad32_8u(m, b, i(12))
	if t != 1 {
		goto b
	}
	w = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, b, i(12), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	x = *I(p.Add(a, v(u(b))+32))
	Fn57688(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *I(p.Add(a, k[11]))
	*I(p.Add(a, k[11])) = A + 1
b:
	m.G0 = c + 16
	return l
a:
	return 0
f:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	B = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(8), 4)))))
	if B == -536870912 {
		goto g
	}
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(8), 4)))))
	if C != -805306368 {
		goto h
	}
g:
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(8), 4))), base.Ui32(i(536870912))))
	goto b
h:
	E = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(8), 4))), base.Ui32(i(1))))
	goto b
}
func Fn58877(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, b, e, f, o, d, g, q, h, r, s, t, w, c, x i
	var y, z, A, B, C, D, E, F, G, H i
	var K, L, N j
	_, _, _ = C, E, G
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 68, 4)))
	if f == l {
		goto c
	}
	o = *I(p.Add(a, v(u(e))+64))
	d = o
	g = f * 136
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 2675
	*I(p.Add(a, v(u(b))+40)) = 503479
	K = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+16)) = K
	Fn58611(m, d, 0, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = g + -136
	if h != 0 {
		d = d + 136
		g = h
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = 2676
	*I(p.Add(a, v(u(b))+28)) = 503479
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	L = *J(p.Add(a, v(u(b))+28))
	*J(p.Add(a, v(u(b))+8)) = L
	Fn52839(m, r+440, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn58910(m, l0, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = 0
	c = *I(p.Add(a, k[23]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(440), 4))), u(w))
	x = base.AtomicLoad32_8u(m, c, i(468))
	if x != 1 {
		goto e
	}
	y = 0
	base.AtomicStore32_8(m, c, i(468), y)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 444, 4)))
	Fn57688(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	E = 0
	F = *I(p.Add(a, k[11]))
	*I(p.Add(a, k[11])) = F + 1
e:
	G = Fn56859(m, b+39)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		m.G0 = b + 48
		return
	}
a:
	return
b:
	B = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	C = Fn56859(m, b+39)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
}
func Fn58968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, d, q, r, s, t, c, w, x, g, y, h, z, A, B i
	var k, e, C, D, E, F, G, l, H, K, L, N, n, O, f i
	var P j
	o = m.G0
	b = o - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	r = *I(p.Add(a, v(u(d))+52))
	if q == r {
		f = 0
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = s
	t = *I(p.Add(a, v(u(l1))+180))
	*I(p.Add(a, v(u(b))+16)) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 127
	*I(p.Add(a, v(u(b))+24)) = 501171
	P = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = P
	c = 0
	w = Fn53750(m, b+16, l1+184, 2, c, c, b+8, l3, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 184, 4)))
	y = *I(p.Add(a, v(u(l1))+180))
	h = 1
	z = Fn53299(m, b+24, y, h, h, l3, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		f = c
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 212, 4)))
	k = 1
	e = Fn53317(m, g+60, B+k, 111, k, l3, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l1))+180))
	E = *I(p.Add(a, v(u(b))+24))
	Fn53483(m, D, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if e == 0 {
		f = c
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(l1))+200)) = G
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 4)))
	H = *I(p.Add(a, v(u(l1))+4))
	Fn58956(m, l, H, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn54500(m, g+70, l+44, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l1))+204))
	n = 1
	*I(p.Add(a, v(u(l1))+204)) = N + n
	O = *I(p.Add(a, v(u(d))+56))
	*I(p.Add(a, v(u(d))+56)) = O + n
	f = e
b:
	m.G0 = b + 32
	return f
a:
	return 0
}
func Fn59199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, k, e, l, b, n, o, q, r, s, g, t, w, x, f, y i
	var z, A, B, C, D, E, F, G, h, H, J, d i
	var K, L j
	_, _, _, _, _ = o, t, B, E, H
	c = 0
	k = m.G0
	e = k - 448
	m.G0 = e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if c < l {
		d = c
		goto b
	}
	if l1&-960 == 0 {
		goto c
	}
	*I(p.Add(a, u(l3))) = 66315
	d = c
b:
	m.G0 = e + 448
	return d
c:
	if l1&128 != 0 {
		*I(p.Add(a, u(l3))) = 66309
		d = c
		goto b
	}
	b = Fn60392(m, 144)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	o = Fn59192(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	if g < 1 {
		goto f
	}
	*I(p.Add(a, u(l3))) = g
	t = Fn59196(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn60393(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = c
	goto b
d:
	*I(p.Add(a, u(l3))) = 7
	d = c
	goto b
a:
	return 0
e:
	r = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn60393(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto a
f:
	*I(p.Add(a, v(u(b))+12)) = l1
	f = Fn59210(m, e, b, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn59213(m, f, l0, l2, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto g
	}
	D = *I(p.Add(a, u(l3)))
	if 1 <= D {
		goto h
	}
	h = b
i:
	H = Fn59211(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = h
	goto b
g:
	A = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	B = Fn59211(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto a
h:
	E = Fn59196(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn60393(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 0
	goto i
}
func Fn59259(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, D, ae, af, h, t, ag, ah, E, F, ai, b, G, aj, J, ak i
	var al, am, k, l, K, e, L, c, N, O, w, P, Q, R, an, S i
	var ao, ap, x, U, V, W, X, aq, Y, ar, as, n, Z, d, aa, at i
	var y, z, r, ab, f, o, ac, ad, s, q, A, C i
	g = l0 + 4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if D == 0 {
		goto j
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	y = D
	z = ae
	r = af
k:
	ab = 1
	f = r + ab
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = f
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(y+r<<(uint(ab)%32))), 0, 2))))
	if o&64512 != 55296 {
		s = f
		q = o
		goto c
	}
	if f == z {
		s = f
		q = o
		goto c
	}
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(y+f<<1)), 0, 2))))
	if ac&64512 != 56320 {
		s = f
		q = o
		goto c
	}
	ad = r + 2
	*I(p.Add(a, v(u(l0))+12)) = ad
	s = ad
	q = o<<10 + ac + -56613888
c:
	if s < z {
		C = q
		goto e
	}
	A = q
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 0
	C = A
e:
	return C
j:
	h = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 44, 4)))
	if ag <= t {
		goto g
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 4)))
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(ah+t<<1)), 0, 2))))
	if 55295 < u(E) {
		goto g
	}
	*I(p.Add(a, v(u(h))+40)) = t + 1
	b = E
l:
	G = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = G
	if 55295 < u(b) {
		goto m
	}
	aj = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(b)>>4)&268435454)), 11302144, 2))))
	k = aj<<2 + b&31
b:
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(k<<1)), 11302144, 2))))
	if l&8 != 0 {
		goto n
	}
	if l&2 == 0 {
		n = b
		goto d
	}
	n = b + base.I32_extend16_s(l)>>7
d:
	if n == b {
		goto o
	}
	Z = 0
p:
	d = n ^ Z
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	if u(d) < 31 {
		goto q
	}
	if d <= -1 {
		goto r
	}
	A = d
	goto f
g:
	F = Fn60581(m, h)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto s
	}
	if F == -1 {
		C = -1
		goto e
	}
	b = F
	goto l
s:
	return 0
m:
	if 65535 < u(b) {
		goto t
	}
	if u(b) < 56320 {
		goto u
	}
	J = 0
v:
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(J+i(u(b)>>4)&268435454)), 11302144, 2))))
	k = ak<<2 + b&31
	goto b
t:
	if u(b) <= 1114111 {
		goto w
	}
	k = 3596
	goto b
u:
	J = 640
	goto v
w:
	if !(u(b) <= 919551) {
		k = 13368
		goto b
	}
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(b)>>10)&4194302)), 11306304, 2))))
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(b)>>4)&126+al<<1)), 11302144, 2))))
	k = am<<2 + b&31
	goto b
x:
	d = 105
	goto a
y:
	d = b ^ -1
	goto a
n:
	K = i(u(l)>>3) & 8190
	e = K + 11298050
	L = i(*T(p.Add(a, base.MemoryEA(m, v(u(K)), 11298048, 2))))
	c = L & 65535
	if -1 < L {
		goto z
	}
	if b == 73 {
		goto x
	}
	if b == 304 {
		*I(p.Add(a, u(g))) = 11296400
		d = 2
		goto a
	}
h:
	if c&512 == 0 {
		goto A
	}
	d = b ^ -1
	goto a
z:
	if c&128 == 0 {
		goto h
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c&127)), 11296144, 1))))
	O = 2
	if c&256 != 0 {
		goto B
	}
	w = e + N<<1
C:
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	Q = i(u(P)>>4) & 15
	if Q == 0 {
		goto h
	}
	*I(p.Add(a, u(g))) = w + P&15<<1 + 2
	d = Q
	goto a
B:
	w = e + N<<(uint(O)%32) + O
	goto C
A:
	if l&2 == 0 {
		goto i
	}
	if c&16 == 0 {
		goto i
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(c&15)), 11296144, 1))))
	if c&256 != 0 {
		goto D
	}
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+R<<1)), 0, 2))))
	x = an
E:
	if c&1024 != 0 {
		goto F
	}
	U = x
G:
	d = U + b
	goto a
i:
	if c&2 == 0 {
		goto H
	}
	V = 1
I:
	W = -1
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(j(W<<(uint(V)%32))^j(W))&c)), 11296144, 1))))
	if c&256 != 0 {
		goto J
	}
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+X<<1)), 0, 2))))
	n = aq
	goto d
D:
	S = e + R<<2
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 2))))
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 2, 2))))
	x = ao<<16 | ap
	goto E
F:
	U = 0 - x
	goto G
H:
	if c&1 == 0 {
		goto y
	}
	V = 0
	goto I
J:
	Y = e + X<<2
	ar = i(*H(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 2))))
	as = i(*H(p.Add(a, base.MemoryEA(m, v(u(Y)), 2, 2))))
	n = ar<<16 | as
	goto d
o:
	Z = -1
	goto p
q:
	at = *I(p.Add(a, u(g)))
	y = at
	z = d
	r = G
	goto k
r:
	aa = d ^ -1
	*I(p.Add(a, v(u(l0))+8)) = aa
	A = aa
	goto f
}
func Fn59934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, s, d, b, t, C, w, D, E, F, G, H, J, h, j, l i
	var e, n, x, f, y, z, A, K, L, o, c, q, r, N, B, O i
	var P i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	if g == 0 {
		return 0
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if !(s < l1) {
		return 1
	}
	d = s
d:
	b = d << 1
	if b <= l1 {
		d = b
		goto d
	}
	if d != 0 {
		goto e
	}
	e = 11206224
	n = g
f:
	x = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if f < x {
		o = e
		c = n
		q = b
		r = x
		goto a
	}
	y = 1
	z = f << (uint(y) % 32)
	if z == 0 {
		goto g
	}
	A = 1
	K = *I(p.Add(a, v(u(l0))+88))
	base.MemoryCopy(m, e+(b-f)<<(uint(A)%32), n+(K-f)<<(uint(A)%32), z)
g:
	L = *I(p.Add(a, v(u(l0))+84))
	o = e
	c = L
	q = b
	r = y
a:
	if c == 11206224 {
		goto b
	}
	N = 0
	B = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if B == N {
		goto h
	}
	O = *I(p.Add(a, k[24]))
	m.T0[B].(func(*base.Module, i, i))(m, O, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
b:
	*I(p.Add(a, v(u(l0))+88)) = q
	*I(p.Add(a, v(u(l0))+84)) = o
	return r
e:
	t = d << 2
	C = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if w == C {
		goto i
	}
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	E = m.T0[w].(func(*base.Module, i, i) i)(m, D, t)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	G = *I(p.Add(a, v(u(l0))+84))
	h = E
	j = G
j:
	if h != 0 {
		e = h
		n = j
		goto f
	}
	l = 0
	o = l
	c = j
	q = l
	r = l
	goto a
i:
	H = Fn9055(m, t)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		h = H
		j = g
		goto j
	}
c:
	return 0
h:
	Fn9058(m, c)
	a = m.M
	goto b
}
func Fn60030(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, n, o, q, e, f, g, r, s, d, h, t, w, x, y, z i
	var l, A, C, D, E, F, G, H, K i
	var L, N, O j
	c = Fn60047(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 0 < o {
		goto b
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	e = 8
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 8))) = L
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, u(c))) = N
	f = 16
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 8))) = O
	g = 24
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 4))) = r
	*B(p.Add(a, v(u(c))+12)) = b(q)
	Fn60173(m, 18526348)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = -36
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[25]))), 0, 4)))
	if h == 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	w = *I(p.Add(a, v(u(l0))+4))
	if t == w {
		goto e
	}
	if d != 0 {
		d = d + 4
		goto c
	}
e:
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18526372), 4)))))
	Fn8040(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if l == z {
		goto f
	}
	A = *I(p.Add(a, k[24]))
	m.T0[l].(func(*base.Module, i, i))(m, A, c)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		return
	}
a:
	return
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[25]))), 0, 4))) = c
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18526372), 4)))))
	Fn8040(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn60173(m, 18526348)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18526140, 4))) = 24818
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, G, i(18526372), 4)))))
	Fn8040(m, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
b:
	return
f:
	Fn9058(m, c)
	a = m.M
	goto b
}
func Fn60240(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, c, n, o, q, f, g, r, s, h, t, w, x, y, z i
	var A, C, D, E, F, k, G, H i
	var d j
	_ = D
	e = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = d
	*J(p.Add(a, v(u(l0))+12)) = 4294967321
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 4))) = e
	*B(p.Add(a, v(u(l0))+20)) = b(e)
	*I(p.Add(a, v(u(l0))+8)) = l0 + 52
	*I(p.Add(a, v(u(l0))+4)) = 11514844
	*I(p.Add(a, u(l0))) = 11514704
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	o = Fn60235(m, l0, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, v(u(l0))+16)) = f
	g = f << 2
	if g == 0 {
		goto d
	}
	r = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, v(u(l1))+8))
	base.MemoryCopy(m, r, s, g)
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if h == 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if t == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	w = Fn60241(m, l0, c+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	z = *I(p.Add(a, v(u(l1))+44))
	Fn60625(m, y, z, 24854, c+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(c))+12))
	if C <= 0 {
		goto c
	}
e:
	D = Fn60243(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 1
	*B(p.Add(a, v(u(l0))+20)) = b(F)
b:
	m.G0 = c + 16
	return l0
a:
	return 0
c:
	k = *I(p.Add(a, v(u(l1))+36))
	if k == 0 {
		goto b
	}
	G = *I(p.Add(a, v(u(l1))+40))
	Fn60244(m, l0, k, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn60336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var A, b, q, r, B, j, c, s, k, t, w, d, e, C, x, y i
	var l, n, f, z, g, D, o, h i
	A = m.G0
	b = A - 16
	m.G0 = b
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))))
	if q&1 != 0 {
		h = 255
		goto a
	}
	r = 0
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = base.I32_extend16_s(q)
	if j < r {
		goto c
	}
	c = j >> 5
d:
	if l1 < c {
		goto e
	}
	s = c
f:
	if l1 < 0 {
		goto g
	}
	k = s
h:
	t = c - k
	if l2 < t {
		goto i
	}
	w = t
j:
	if l2 < 0 {
		goto k
	}
	d = w
l:
	if l3 != 0 {
		goto m
	}
	e = 0
n:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if j&2 != 0 {
		goto o
	}
	x = C
p:
	y = x + k<<1
	if l3 != 0 {
		goto q
	}
	l = 0
r:
	n = l3 + l<<1
	if y == n {
		goto s
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	z = Fn60535(m, y, d, n, e, l6|65536, f, f, b+12)
	a = m.M
	if z == f {
		goto b
	}
	h = i(u(z)>>24) | 1
a:
	m.G0 = b + 16
	return base.I32_extend8_s(h)
c:
	c = B
	goto d
e:
	s = l1
	goto f
g:
	k = 0
	goto h
i:
	w = l2
	goto j
k:
	d = r
	goto l
m:
	e = l5
	goto n
b:
	h = 0
	goto a
s:
	if -1 < e {
		o = e
		goto t
	}
	g = 0
u:
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+l<<1+g)), 0, 2))))
	if D != 0 {
		g = g + 2
		goto u
	}
	o = (g + 0) >> 1
t:
	if d == o {
		goto b
	}
	h = i(u(d-o)>>24) | 1
	goto a
o:
	x = l0 + 6
	goto p
q:
	l = l4
	goto r
}
func Fn60984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	a := m.M
	var x, c, n, e, f, g, y, o, z, b, d, q, A, B, C, D i
	var E, r, h, F, G, H, J, K, s, L, N, O, k i
	var P, l, t, w j
	_ = P
	x = m.G0
	c = x - 4112
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	e = base.I32_wrap_i64(l3)
	if u(n) < u(e) {
		goto d
	}
	f = e
e:
	g = Fn52206(m, f, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = 0
	P = Fn52220(m, l2, 0, o, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g != 0 {
		goto f
	}
	b = c + 16
g:
	if g != 0 {
		goto h
	}
	d = 4096
i:
	l = base.I64_extend_i32_u(d)
	if v(l3) <= v(l) {
		h = e
		goto j
	}
	t = l3
	q = base.I32_wrap_i64(l3)
k:
	A = Fn52218(m, l2, b, d, 4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 708, 4)))
	D = Fn52246(m, l1, b, d, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto b
	}
	r = q - d
	w = t - l
	if v(l) < v(w) {
		t = w
		q = r
		goto k
	}
	h = r
j:
	F = Fn52218(m, l2, b, h, 4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 708, 4)))
	J = Fn52246(m, l1, b, h, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto b
	}
	s = 0
	if b == c+16 {
		k = s
		goto c
	}
	Fn9058(m, b)
	a = m.M
	k = s
c:
	m.G0 = c + 4112
	return k
d:
	f = n
	goto e
a:
	return 0
f:
	b = g
	goto g
b:
	if b == c+16 {
		goto l
	}
	Fn9058(m, b)
	a = m.M
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l4
	L = m.G1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+496)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = N
	Fn60820(m, l0, 494662, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = 1
	goto c
h:
	d = f
	goto i
}
func Fn61008(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, e, h, y, z, j, b, k, A, f, C, l, D, E, n i
	var o, q, F, G, r, s, I, J, d, t, w, x i
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if g == 0 {
		x = l0
		goto b
	}
	c = l0
	e = l1
	h = g
c:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+21)), 0, 1))))
	if y != 0 {
		goto d
	}
	b = e
	k = e
e:
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 2))))
	f = b + A
	switch h&255 + -1 {
	case 0, 1, 18:
		goto f
	case 2, 3, 4, 5, 7, 8, 9, 10, 11, 12, 13:
		goto g
	case 6:
		goto h
	case 14, 15, 16, 17:
		goto i
	default:
		d = k
	}
a:
	t = c + 28
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 1))))
	if w != 0 {
		c = t
		e = d
		h = w
		goto c
	}
	x = t
b:
	return x
d:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if z == 0 {
		return c
	}
	j = e + 1
	b = j
	k = j
	goto e
g:
	d = f
	goto a
h:
	I = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 1))))
	if I&1 == 0 {
		d = f
		goto a
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	d = b + J + 1
	goto a
i:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if q == 255 {
		goto j
	}
	r = q
	s = 1
k:
	d = b + s + r
	goto a
f:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 1))))
	if C&1 == 0 {
		d = f
		goto a
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if l == 255 {
		goto l
	}
	n = l
	o = 1
m:
	d = b + o + n
	goto a
l:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	n = D<<8 | E
	o = 3
	goto m
j:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	r = F<<8 | G
	s = 3
	goto k
}
func Fn61092(m *base.Module, l0 int32) {
	a := m.M
	var k, A, n, o, q, g, f, r, s, h, j, l, C, D, t, w i
	var x, y, z, b, c, d, e i
	_ = A
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	A = base.B2i32(k == 2)
	if k == 2 {
		goto b
	}
	n = 25262
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = n
	if k == 2 {
		goto d
	}
	o = 25264
e:
	*I(p.Add(a, v(u(l0))+60)) = o
	q = i(*H(p.Add(a, v(u(l0))+6)))
	if q&32 == 0 {
		goto f
	}
	w = 25267
	x = 25265
	y = 25266
	z = 25268
g:
	*I(p.Add(a, v(u(l0))+44)) = z
	b = w
	c = x
	d = y
	e = 48
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = b
	*I(p.Add(a, v(u(l0))+56)) = c
	*I(p.Add(a, v(u(l0))+52)) = d
	return
b:
	n = 25261
	goto c
d:
	o = 25263
	goto e
f:
	if q&8 == 0 {
		w = 25271
		x = 25269
		y = 25270
		z = 25272
		goto g
	}
	*I(p.Add(a, v(u(l0))+48)) = 25273
	g = 25268
	f = 44
	r = *I(p.Add(a, v(u(l0))+32))
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 14, 2))))
	if s&2 == 0 {
		b = g
		c = 25269
		d = 25274
		e = f
		goto a
	}
	h = 25275
	j = 25276
	l = *I(p.Add(a, u(r)))
	if l == 0 {
		b = g
		c = h
		d = j
		e = f
		goto a
	}
	if s&16 != 0 {
		b = g
		c = h
		d = j
		e = f
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if C&64 != 0 {
		b = g
		c = h
		d = j
		e = f
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 84, 4)))
	if 1 < u(D) {
		goto h
	}
	t = 25277
i:
	b = t
	c = h
	d = j
	e = f
	goto a
h:
	t = 25268
	goto i
}
func Fn61157(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var c, e, f, g, h, k, l, n, o, q, r, s, t, w, x, y j
	var d j
	var z, A, C i
	c = j(v(l2) >> 10)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 300, 4)))
	switch A + -1 {
	case 0:
		d = c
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
	default:
	}
	Fn52199(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(d)
	return
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6, 1))) = b(c)
	s = j(v(l2) >> 18)
	*B(p.Add(a, v(u(l1))+5)) = b(s)
	t = j(v(l2) >> 26)
	*B(p.Add(a, v(u(l1))+4)) = b(t)
	w = j(v(l2) >> 34)
	*B(p.Add(a, v(u(l1))+3)) = b(w)
	x = j(v(l2) >> 42)
	*B(p.Add(a, v(u(l1))+2)) = b(x)
	y = j(v(l2) >> 50)
	*B(p.Add(a, v(u(l1))+1)) = b(y)
	d = j(v(l2) >> 58)
	goto a
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))) = b(c)
	d = j(v(l2) >> 18)
	goto a
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))) = b(c)
	r = j(v(l2) >> 18)
	*B(p.Add(a, v(u(l1))+1)) = b(r)
	d = j(v(l2) >> 26)
	goto a
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))) = b(c)
	o = j(v(l2) >> 18)
	*B(p.Add(a, v(u(l1))+2)) = b(o)
	q = j(v(l2) >> 26)
	*B(p.Add(a, v(u(l1))+1)) = b(q)
	d = j(v(l2) >> 34)
	goto a
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))) = b(c)
	k = j(v(l2) >> 18)
	*B(p.Add(a, v(u(l1))+3)) = b(k)
	l = j(v(l2) >> 26)
	*B(p.Add(a, v(u(l1))+2)) = b(l)
	n = j(v(l2) >> 34)
	*B(p.Add(a, v(u(l1))+1)) = b(n)
	d = j(v(l2) >> 42)
	goto a
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 5, 1))) = b(c)
	e = j(v(l2) >> 18)
	*B(p.Add(a, v(u(l1))+4)) = b(e)
	f = j(v(l2) >> 26)
	*B(p.Add(a, v(u(l1))+3)) = b(f)
	g = j(v(l2) >> 34)
	*B(p.Add(a, v(u(l1))+2)) = b(g)
	h = j(v(l2) >> 42)
	*B(p.Add(a, v(u(l1))+1)) = b(h)
	d = j(v(l2) >> 50)
	goto a
h:
	return
}
func Fn61424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, q, f, r, c, g, h, d, k, l, e, n, o, s i
	var t j
	b = Fn52206(m, 392, 16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if b == 0 {
		return 6
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 384, 4))) = l5
	*I(p.Add(a, v(u(b))+380)) = l4
	*I(p.Add(a, v(u(b))+372)) = l1
	*I(p.Add(a, v(u(b))+368)) = l0
	if l5 != 0 {
		goto d
	}
	f = l2
e:
	*I(p.Add(a, v(u(b))+376)) = f
	r = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(r+544)), 0, 4)))
	if c == 0 {
		goto f
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 504, 8)))
	*J(p.Add(a, u(b))) = t
	g = b + 8
	h = c + 1412
	if g == h {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1508, 4)))
	if 95 < u(d+-1) {
		goto g
	}
	*I(p.Add(a, v(u(b))+104)) = d
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, g, h, d)
b:
	k = b + 108
	l = c + 1512
	if k == l {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1768, 4)))
	if 254 < u(e+-1) {
		goto h
	}
	*I(p.Add(a, v(u(b))+364)) = e
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, k, l, e)
a:
	o = Fn9533(m, l2, l3, 25428, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if o != 0 {
		goto i
	}
	return 0
c:
	return 0
d:
	f = l5
	goto e
f:
	n = 0
	*I(p.Add(a, v(u(b))+364)) = n
	*I(p.Add(a, v(u(b))+104)) = n
	*J(p.Add(a, u(b))) = 0
	goto a
g:
	*I(p.Add(a, v(u(b))+104)) = 0
	goto b
h:
	*I(p.Add(a, v(u(b))+364)) = 0
	goto a
i:
	Fn9058(m, b)
	a = m.M
	return o
}
func Fn62140(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, g, y, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn62143(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn62141(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	*I(p.Add(a, v(u(b))+8)) = t + 4
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = y
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn63149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	a := m.M
	var d, f, y, z, A, g, B, h, k, l, C, D, n, E, o, q i
	var F, G, H, K, r, s i
	var e, t, w, b, x, L, c j
	d = l2 + 24
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 156, 4)))
	if y != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = d
a:
	q = 128
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = l3
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = e
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d+q)), 0, 4)))
	*I(p.Add(a, v(u(l0))+44)) = F
	if e == 0 {
		goto b
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 8)))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 8)))
	if v(w) < v(t) {
		goto b
	}
	G = *I(p.Add(a, v(u(l0))+12))
	b = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = b * w
	*J(p.Add(a, v(u(l0))+72)) = b * t
	x = *J(p.Add(a, v(u(l4))+8))
	*J(p.Add(a, v(u(l0))+64)) = b * x
	L = base.I64_div_u_s(x, e)
	*J(p.Add(a, v(u(l0))+80)) = b * L
e:
	if f&3 != 2 {
		s = 134
		goto f
	}
	H = 0
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	if f == K {
		goto g
	}
	r = 134
h:
	s = r
f:
	return s
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 164, 4)))
	A = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(A+384)), 0, 4)))
	if g != 0 {
		goto i
	}
	h = 0
j:
	k = *I(p.Add(a, v(u(l2))+156))
	if u(h+-1) < u(z) {
		goto k
	}
	l = d
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l
	if k == 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l2))+164))
	D = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(D+384)), 0, 4)))
	if n != 0 {
		goto m
	}
	o = 0
n:
	if u(o+-1) < u(C) {
		q = 136
		goto d
	}
	goto a
i:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1968, 4)))
	h = B
	goto j
k:
	l = k
	goto l
m:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1968, 4)))
	o = E
	goto n
b:
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = c
	goto e
g:
	r = H
	goto h
}
func Fn63728(m *base.Module, l0 int32) int32 {
	var F u
	a := m.M
	var G, H, J, j, r, c, d, K, s, L, N, t, e, O, P, w i
	var x, Q, R, y, z, S, T, V, W, X, f, l, Y, Z, A, n i
	var aa, C, h, g, ab, D, o, E, q, ac, ad i
	_, _ = J, ad
	G = 0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	J = Fn9559(m, H+4, G)
	a = m.M
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1532, 4)))
	*I(p.Add(a, v(u(l0))+1528)) = j
	r = 137
	if 255 < u(j) {
		n = r
		goto b
	}
	c = j
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c<<2)), 18381868, 4)))
	if d == 0 {
		f = c
		goto a
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1710, 1))))
	if K != 0 {
		goto f
	}
	s = d + 1516
	L = Fn9471(m, s, 230721)
	a = m.M
	if L != 0 {
		goto g
	}
	t = 1
h:
	if t == 0 {
		f = c
		goto a
	}
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 7988, 4)))
	if e == 0 {
		f = c
		goto a
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8412, 1))))
	if O != 1 {
		goto i
	}
	P = *I(p.Add(a, v(u(e))+v(k[26])))
	w = *I(p.Add(a, v(u(e))+v(k[27])))
	if w < 0 {
		goto j
	}
	x = w
k:
	y = x
l:
	if y == 0 {
		f = c
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1536, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	V = m.T0[T].(func(*base.Module, i, i) i)(m, z, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if V != 0 {
		goto m
	}
	X = *I(p.Add(a, v(u(l0))+1528))
	f = X
a:
	l = f + 1
	*I(p.Add(a, v(u(l0))+1528)) = l
	if u(l) < 256 {
		c = l
		goto e
	}
	n = r
b:
	aa = 0
	C = *I(p.Add(a, k[28]))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(aa)
	h = C + 4
n:
	F++
	if F&16383 == 0 {
		base.SpinRelax()
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	D = 0
	o = g & 2147483647
	if o == 1 {
		goto o
	}
	E = g + -1
p:
	if o == 2147483647 {
		goto q
	}
	q = E
r:
	ac = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(g), base.Ui32(q)))
	if g != ac {
		goto n
	}
	if q != 0 {
		goto d
	}
	if ab != 0 {
		goto s
	}
	if -1 < g {
		goto d
	}
s:
	ad = Fn9368(m, h, o)
	a = m.M
d:
	return n
m:
	Fn63725(m, l0, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	Z = *I(p.Add(a, v(u(l0))+1528))
	A = Z + 1
	*I(p.Add(a, v(u(l0))+1532)) = A
	*I(p.Add(a, v(u(l0))+1528)) = A
	n = 0
	goto b
g:
	N = Fn9471(m, s, 20821)
	a = m.M
	t = base.B2i32(N == 0)
	goto h
i:
	Q = *I(p.Add(a, v(u(e))+v(k[29])))
	R = *I(p.Add(a, v(u(e))+v(k[30])))
	y = (Q - R) >> 2
	goto l
j:
	x = P
	goto k
c:
	return 0
o:
	E = D
	goto p
q:
	q = D
	goto r
}
func Fn63849(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, c, f, d, o, q, r, s, t, j, e, w, x, y, l i
	var z, A, B, C, D, E, F, n, b i
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(464), 4)))))
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(1408), 4)))))
	c = 134
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18701332, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
	if u(d) < u(f) {
		b = c
		goto a
	}
	o = *I(p.Add(a, k[31]))
	if u(f+o<<8) <= u(d) {
		b = c
		goto a
	}
	if d == 0 {
		b = c
		goto a
	}
	if (d-f)&255 != 0 {
		b = c
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 72, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		b = c
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4276, 4)))
	if j == 0 {
		b = c
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 3832, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4280, 4))) = e
	w = *I(p.Add(a, k[32]))
	if u(w) < u(e) {
		b = c
		goto a
	}
	if e == 0 {
		goto c
	}
	x = *I(p.Add(a, v(u(l1))+3828))
	base.MemoryCopy(m, j, x, e)
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 3836, 4)))
	l = Fn52007(m, y, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if l == 0 {
		b = c
		goto a
	}
	if h&3 != 2 {
		b = c
		goto a
	}
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(1408), 4)))))
	if h != A {
		b = c
		goto a
	}
	if g&3 != 2 {
		b = c
		goto a
	}
	B = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(464), 4)))))
	if g != B {
		b = c
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+v(k[33])))
	D = *I(p.Add(a, v(u(l0))+v(k[34])))
	E = Fn63847(m, C, D, l, l2, l0+40, l0+168, l0+172, l0+4268)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		b = c
		goto a
	}
	n = *I(p.Add(a, v(u(l1))+520))
	if n == 0 {
		b = c
		goto a
	}
	*I(p.Add(a, v(u(l0))+36)) = n
	*I(p.Add(a, v(u(l0))+v(k[35]))) = l2
	b = 0
a:
	return b
b:
	return 0
}
func Fn64096(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, q, r, s, t, w, d, x, e, y, z, A, c, f i
	var k i
	var g j
	_ = r
	l = m.G0
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 211264, 1))))
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, v(u(l0))+24))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l0+24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = m.G1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	if u(x-e) < 408 {
		goto c
	}
	*I(p.Add(a, v(u(d))+4)) = e + 408
	c = e
d:
	if c == 0 {
		goto e
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = f
	g = 0
	*J(p.Add(a, v(u(c))+24)) = g
	*I(p.Add(a, v(u(c))+12)) = f
	*J(p.Add(a, v(u(c))+4)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = g
	k = 1
	*B(p.Add(a, v(u(c))+52)) = b(k)
	*I(p.Add(a, v(u(c))+44)) = 967186
	*I(p.Add(a, u(c))) = 11572484
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 400, 4))) = f
	*I(p.Add(a, v(u(c))+68)) = 930576
	*I(p.Add(a, v(u(c))+40)) = 11549156
	*H(p.Add(a, v(u(c))+76)) = h(k)
	*I(p.Add(a, v(u(c))+64)) = 11561408
	*I(p.Add(a, v(u(c))+20)) = c + 64
	*I(p.Add(a, v(u(c))+16)) = c + 40
e:
	*I(p.Add(a, v(u(l0))+16)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297240, 4))) = c
	return 0
a:
	return 0
c:
	y = Fn52150(m, d, 408)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		c = y
		goto d
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn64340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, q, r, s, t, w, d, x, e, y, z, A, c, f i
	var k i
	var g j
	_ = r
	l = m.G0
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 918464, 1))))
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, v(u(l0))+24))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l0+24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = m.G1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	if u(x-e) < 408 {
		goto c
	}
	*I(p.Add(a, v(u(d))+4)) = e + 408
	c = e
d:
	if c == 0 {
		goto e
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = f
	g = 0
	*J(p.Add(a, v(u(c))+24)) = g
	*I(p.Add(a, v(u(c))+12)) = f
	*J(p.Add(a, v(u(c))+4)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = g
	k = 1
	*B(p.Add(a, v(u(c))+52)) = b(k)
	*I(p.Add(a, v(u(c))+44)) = 967186
	*I(p.Add(a, u(c))) = 11576528
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 400, 4))) = f
	*I(p.Add(a, v(u(c))+68)) = 930576
	*I(p.Add(a, v(u(c))+40)) = 11549156
	*H(p.Add(a, v(u(c))+76)) = h(k)
	*I(p.Add(a, v(u(c))+64)) = 11561408
	*I(p.Add(a, v(u(c))+20)) = c + 64
	*I(p.Add(a, v(u(c))+16)) = c + 40
e:
	*I(p.Add(a, v(u(l0))+16)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004488, 4))) = c
	return 0
a:
	return 0
c:
	y = Fn52150(m, d, 408)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		c = y
		goto d
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn65078(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, d, n, o, e, q, f, r, s, t, w, x, y, z i
	var A, g, C, h, c i
	var D, E, F j
	_ = w
	k = m.G0
	b = k - 32
	m.G0 = b
	if l0 != 0 {
		goto d
	}
	c = 0
b:
	m.G0 = b + 32
	return c
d:
	l = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if 1 < u(d+-1) {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+384)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if 2 < u(e) {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = D
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if q != 0 {
		goto g
	}
	f = 0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = f
	*I(p.Add(a, v(u(b))+16)) = b + 8
	r = Fn65069(m, n, 2, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto i
	}
	A = i(*B(p.Add(a, v(u(b))+8)))
	if A&1 == 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, u(g))) = C | 1
	h = *I(p.Add(a, v(u(l0))+20))
	if h == 0 {
		goto c
	}
	F = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = F
c:
	c = base.B2i32(r != 0)
	goto b
g:
	f = b
	goto h
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	t = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	if t != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = b
	w = Fn9042(m, i(E))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 1
	goto b
j:
	return 0
}
func Fn65133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var y, c, b, z, A, d, r, B, e, s, C, f, g, D, E, h i
	var k, F, G, l, t, H, n, o, q, K, L, N, O, P, Q, w i
	var x j
	_ = P
	y = m.G0
	c = y - 32
	m.G0 = c
	if 3 < u(l3) {
		w = 1
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l5
	b = Fn9626(m, c+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = 0
	r = Fn64572(m, A, 65536, d, d)
	a = m.M
	if r == d {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = base.I64_extend_i32_u(l3)
f:
	x = base.I64_extend_i32_s(l4)
	B = *I(p.Add(a, u(b)))
	e = 0
	s = Fn64572(m, B, 2, e, e)
	a = m.M
	if s == e {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = x
g:
	if l0 == 0 {
		goto b
	}
	C = *I(p.Add(a, u(b)))
	f = 0
	g = Fn64572(m, C, 512, f, f)
	a = m.M
	if g == f {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = l0
	D = Fn9478(m, l0)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = D
b:
	if l0 == 0 {
		goto c
	}
	E = *I(p.Add(a, u(b)))
	h = 0
	k = Fn64572(m, E, 1024, h, h)
	a = m.M
	if k == h {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = l0
	F = Fn9478(m, l0)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = F
c:
	G = *I(p.Add(a, u(b)))
	l = 0
	t = Fn64572(m, G, 128, l, l)
	a = m.M
	if t == l {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = base.I64_extend_i32_u(l2)
h:
	H = *I(p.Add(a, u(b)))
	n = 0
	o = Fn64572(m, H, 64, n, n)
	a = m.M
	if o == n {
		goto i
	}
	if l1 != 0 {
		goto j
	}
	q = 9359917
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = q
	K = Fn9478(m, q)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = K
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 465032
	L = *I(p.Add(a, v(u(c))+28))
	Fn9628(m, b, x, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	P = Fn9629(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	w = 0
e:
	m.G0 = c + 32
	return w
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	q = l1
	goto k
d:
	return 0
}
func Fn65246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, q, j, b, d, e, r, D, c, f, s, g, t, w, h, x i
	var y, z, k, l, n, A, C i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l2 == 0 {
		A = o
		C = q
		goto b
	}
	j = l2
	b = o
	d = q
c:
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	r = j + -1
	if r == 0 {
		goto d
	}
	if u((e+95)&255) < 89 {
		goto e
	}
d:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	h = D
a:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11585728, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(h&255)), 11585728, 1))))
	if x != y {
		goto f
	}
	z = 1
	k = r
	l = b + z
	n = d + z
g:
	if k != 0 {
		j = k
		b = l
		d = n
		goto c
	}
	A = l
	C = n
b:
	*I(p.Add(a, u(l0))) = C
	*I(p.Add(a, u(l1))) = A
	return 0
e:
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	s = 255
	if base.B2i32(62 < u((f+-64)&s))&base.B2i32(93 < u((f+95)&s)) != 0 {
		h = c
		goto a
	}
	if 88 < u((c+95)&255) {
		h = c
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if 192 < u((g+-127)&255) {
		goto h
	}
	if u((g+1)&255) < 162 {
		h = c
		goto a
	}
h:
	if e != c {
		goto i
	}
	if f == g {
		goto j
	}
i:
	t = 8
	return e<<(uint(t)%32) | f - (c<<(uint(t)%32) | g)
j:
	w = 2
	k = j + -2
	l = b + w
	n = d + w
	goto g
f:
	return x - y
}
func Fn65378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	c := m.M
	var I, a, J, K, r, s, t, l, w, e, L, x, f, N, y, z i
	var g, n, A, O, o, C, D, E, F, h, G i
	var k, d, q, H j
	I = m.G0
	a = I - 80
	if -1 < l3 {
		goto a
	}
	if -1 < l4 {
		goto a
	}
	J = 45
	*B(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(J)
	K = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 64, 1))) = b(K)
	r = 1
	t = l1 + r
	l = l2 + -1
	k = 0 - l4
	w = r
	e = a + 64
b:
	if 2147483648 <= v(k) {
		goto c
	}
	y = e
	H = k
d:
	z = y
	g = base.I32_wrap_i64(H)
e:
	n = z + -1
	A = base.I32_div_u_s(g, i(10))
	O = A*246 + g + 48
	*B(p.Add(c, base.MemoryEA(m, v(u(n)), 0, 1))) = b(O)
	if 9 < u(g) {
		z = n
		g = A
		goto e
	}
	o = n
f:
	C = e - o
	if u(C) < u(l) {
		goto g
	}
	D = l
h:
	E = t
	F = o
	h = D
	G = w
i:
	if h == 0 {
		goto j
	}
	base.MemoryCopy(m, E, F, h)
j:
	return h + G
c:
	x = e
	d = k
k:
	f = x + -1
	q = base.I64_div_u_s(d, j(10))
	N = base.I32_wrap_i64(d+q*246) + 48
	*B(p.Add(c, base.MemoryEA(m, v(u(f)), 0, 1))) = b(N)
	if 21474836479 < v(d) {
		x = f
		d = q
		goto k
	}
	if v(d) < 10 {
		o = f
		goto f
	}
	y = f
	H = q
	goto d
l:
	L = 48
	*B(p.Add(c, v(u(a))+63)) = b(L)
	E = l1
	F = a + 63
	h = 1
	G = 0
	goto i
a:
	s = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 64, 1))) = b(s)
	if l4 == 0 {
		goto l
	}
	t = l1
	l = l2
	k = l4
	w = s
	e = a + 64
	goto b
g:
	D = C
	goto h
}
func Fn65815(m *base.Module, l0 int32) int64 {
	a := m.M
	var k, y, z, A, C, c, d, b, e, S, D, l, E, T, F, G j
	var n, V, o, H, W, I, f, K, L j
	var q, r, s, N, O, t, g, h, P, w, x, Q, R i
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if v(k) < 32 {
		S = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		D = S + 2870177450012600261
	} else {
		y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		z = *J(p.Add(a, v(u(l0))+8))
		A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
		c = -4417276706812531889
		d = 31
		b = -7046029288634856825
		e = -8796714831421723037
		D = ((((base.I64_rotl(y, j(7))+base.I64_rotl(z, j(1))+base.I64_rotl(A, j(12))+base.I64_rotl(C, j(18))^base.I64_rotl(z*c, d)*b)*b+e^base.I64_rotl(y*c, d)*b)*b+e^base.I64_rotl(A*c, d)*b)*b+e^base.I64_rotl(C*c, d)*b)*b + e
	}
	l = D + k
	q = l0 + 40
	if q == 0 {
		f = l
	} else {
		r = base.I32_wrap_i64(k) & 31
		if 8 <= u(r) {
			E = l
			s = q
			N = r
			for {
				T = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
				F = -7046029288634856825
				G = base.I64_rotl(base.I64_rotl(T*-4417276706812531889, j(31))*F^E, j(27))*F + -8796714831421723037
				O = s + 8
				t = N + -8
				if 7 < u(t) {
					E = G
					s = O
					N = t
					continue
				}
				break
				break
			}
			n = G
			g = t
			h = O
		} else {
			n = l
			g = r
			h = q
		}
		if 4 <= u(g) {
			V = j(*U(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))))
			o = base.I64_rotl(V*-7046029288634856825^n, j(23))*-4417276706812531889 + 1609587929392839161
			P = h + 4
			w = g + -4
		} else {
			o = n
			P = h
			w = g
		}
		if w == 0 {
			f = o
		} else {
			H = o
			x = P
			Q = w
			for {
				W = j(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
				I = base.I64_rotl(W*2870177450012600261^H, j(11)) * -7046029288634856825
				R = Q + -1
				if R != 0 {
					H = I
					x = x + 1
					Q = R
					continue
				}
				break
				break
			}
			f = I
		}
	}
	K = (j(v(f)>>33) ^ f) * -4417276706812531889
	L = (j(v(K)>>29) ^ K) * 1609587929392839161
	return j(v(L)>>32) ^ L
}
func Fn66379(m *base.Module, l0 int32) {
	a := m.M
	var j, b, d, f, k, l, n, o, q, c, e, r, s, t, w, x i
	var y, z, A, C, D, E, g, F, h, G, H, J, K, L i
	_, _, _ = q, s, H
	j = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if d&1 != 0 {
		goto b
	}
	f = 1
	k = 0
	l = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(d), base.Ui32(d|f)))
	if l&f == k {
		goto c
	}
b:
	Fn66496(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	o = *I(p.Add(a, v(u(l0))+16))
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(4), 4)))))
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(24), 4)))))
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4)))))
	if c == 0 {
		goto d
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), u(e))
d:
	if e == 0 {
		goto e
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(24), 4))), u(c))
f:
	s = 0
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	w = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(t&2)))
	if u(w) < 8 {
		goto g
	}
	Fn66506(m, b, 0)
	a = m.M
g:
	x = i(*B(p.Add(a, v(u(l0))+4)))
	if x != 0 {
		goto h
	}
	y = Fn66397(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(4), 4)))))
	if A != 0 {
		goto i
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 0
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	m.T0[D].(func(*base.Module, i))(m, l0)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return
	}
a:
	return
e:
	r = *I(p.Add(a, v(u(l0))+16))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, r, i(4), 4))), u(c))
	goto f
i:
	g = l0 + 28
	Fn66449(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if h == 0 {
		goto j
	}
	G = 4
	H = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(G)))
j:
	Fn66458(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto k
	}
	Fn66398(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return
k:
	m.ExcPending = 0
	m.G0 = j
	Fn8954(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn66389(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var E u
	a := m.M
	var F, o, e, h, k, q, G, f, H, K, r, l, L, c, N, O i
	var b, P, s, Q, t, w, x, y, g, z, d, R, n, A, C, S i
	var D i
	_, _ = P, Q
	F = m.G0
	o = F - 48
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 9, 1))))
	if e == 0 {
		l = l1
		goto c
	}
	h = l1
	k = o
	q = e
d:
	E++
	if E&8191 == 0 {
		base.SpinRelax()
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(G<<2+h+8)), 0, 4)))
	H = 4
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4)))))
	if K&-3 != H {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = f
	r = q + -1
	if r != 0 {
		h = f
		k = k + 4
		q = r
		goto d
	}
	l = f
c:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(L<<2+l+8)), 0, 4)))
	N = 4
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4)))))
	if O&-3 != N {
		goto a
	}
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	if u(b) < 6 {
		goto a
	}
	P = base.B2i32(u(b) < 187)
	if u(b) < 187 {
		goto e
	}
	s = 12
f:
	Q = base.B2i32(u(b) < 67)
	if u(b) < 67 {
		goto g
	}
	t = s
h:
	if u(b) < 187 {
		goto i
	}
	w = -753673
j:
	if u(b) < 67 {
		goto k
	}
	x = w
l:
	y = i(j(b<<(uint(t)%32)) + j(x))
	g = *I(p.Add(a, u(c)))
	if y == g {
		goto a
	}
	z = y - g
	if u(z) < u(l2) {
		goto m
	}
	d = l2
n:
	*I(p.Add(a, u(c))) = d + g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c + g + 9
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = d
	R = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = R + d
	if e == 0 {
		goto b
	}
	n = o
	A = e
o:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, u(C))) = S + d
	D = A + -1
	if D != 0 {
		n = n + 4
		A = D
		goto o
	}
b:
	return
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	goto b
e:
	s = 6
	goto f
g:
	t = 3
	goto h
i:
	w = -3721
	goto j
k:
	x = -25
	goto l
m:
	d = z
	goto n
}
