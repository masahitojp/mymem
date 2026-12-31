package p287

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p286"
	"sync/atomic"
	p "unsafe"
)

func Fn224(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, g, a, c, h, e, j, f, k, l, n i
	d = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = d
	*I(p.Add(b, v(u(a))+8)) = d
	c = Fn1059(m, a+12, l0, -1)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	e = a + 8
	if c != 0 {
		goto c
	}
	f = 0
d:
	if 0 < f {
		goto a
	}
	*I(p.Add(b, v(u(a))+8)) = 0
a:
	k = *I(p.Add(b, v(u(a))+12))
	Fn588(m, k)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		n = *I(p.Add(b, v(u(a))+8))
		m.G0 = a + 16
		return n
	}
b:
	return 0
c:
	if e == 0 {
		goto e
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4))) = j
e:
	f = 1
	goto d
}
func Fn700(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, j, d, k, l, e, n, h i
	c = 2459
b:
	if c == 2451 {
		goto c
	}
	f = 1
	g = l0 + c
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	d = j + f
	*B(p.Add(a, u(g))) = b(d)
	if d&255 != d {
		c = c + -1
		goto b
	}
	h = f
d:
	return h
c:
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 525115, 2132, 207483)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn654(m, l0, 80, 327, e, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		h = e
		goto d
	}
a:
	return 0
}
func Fn794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, f, a, c, g, d i
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(b, u(l0)))
	a = f
	c = 0
c:
	if e == c {
		return 0
	}
	g = i(*H(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 2))))
	if l2 != g {
		goto a
	}
	if l1 == 2 {
		goto b
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a+4)), 0, 4)))
	if l1 == d {
		goto b
	}
	if d != 2 {
		goto a
	}
b:
	if l3 == 0 {
		goto d
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
d:
	return a
a:
	a = a + 36
	c = c + 1
	goto c
}
func Fn799(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, g, h, j, c, k, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if d != 311 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if e == 0 {
		goto c
	}
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = b
	*I(p.Add(a, v(u(l0))+24)) = b
	return
a:
	return
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	g = Fn3750(m, f, 12, 522018, 290)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = g
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	c = Fn3750(m, j, 8, 522018, 292)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = c
	l = *I(p.Add(a, v(u(l0))+24))
	if l == 0 {
		goto d
	}
	if c != 0 {
		goto a
	}
d:
	*I(p.Add(a, u(l2))) = 1
	goto a
b:
	return
}
func Fn1019(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, e, h, b, c i
	var d, k j
	if u(l2) < 9 {
		goto b
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 522427, 219, 1054236)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 13, 223, e, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	if l1 != 0 {
		goto c
	}
	return 0
a:
	return 0
c:
	b = l1
	c = l2
	d = 0
d:
	if c != 0 {
		k = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
		b = b + 1
		c = c + -1
		d = d<<8 | k
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = d
	return 1
}
func Fn1191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, g, d, j, k, b, l, n, h, e, o, f i
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g == 0 {
		b = c
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	if d == 0 {
		b = c
		goto a
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	if j&2 == 0 {
		b = c
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	b = g + k
a:
	if b == 0 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn3734(m, l, 526005, 172)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	h = 0
	if l2 < 1 {
		f = h
		goto c
	}
	e = Fn3730(m, l2, 526005, 175)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*I(p.Add(a, u(b))) = e
	if e == 0 {
		f = h
		goto c
	}
	if l2 == 0 {
		goto e
	}
	base.MemoryCopy(m, e, l1, l2)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	*I(p.Add(a, v(u(b))+4)) = l2
d:
	f = 1
c:
	return f
b:
	return 0
}
func Fn1369(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, c, d, j, k, e, f, l, n, o, g, q i
	if l0 == l1 {
		goto a
	}
	b = 4
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if h&b != 0 {
		goto b
	}
	c = b
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	j = Fn1370(m, l0, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	if j != 0 {
		goto e
	}
	return 0
a:
	return l0
e:
	e = *I(p.Add(a, v(u(l1))+4))
	if e < 1 {
		g = e
		goto f
	}
	f = d << 2
	if f == 0 {
		goto g
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, u(l1)))
	base.MemoryCopy(m, l, n, f)
g:
	o = *I(p.Add(a, v(u(l1))+4))
	g = o
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = g
	q = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = q
	goto a
b:
	c = 8
	goto c
d:
	return 0
}
func Fn1487(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, f, r, s, b, c, h, k, d, l, t, w, x, y, n, z i
	var G, H, J, A, K, o i
	var e, L, B, N, C, O, g, D, P, E, Q, F j
	q = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == 0 {
		o = q
		goto a
	}
	if l1 != 0 {
		goto b
	}
	r = 0
	*I(p.Add(a, v(u(l0))+4)) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = r
	return 1
a:
	return o
b:
	s = *I(p.Add(a, u(l0)))
	if 1 <= f {
		goto c
	}
	n = 0
d:
	if n == 0 {
		o = q
		goto a
	}
	z = 1
	G = *I(p.Add(a, v(u(l0))+4))
	H = Fn1370(m, l0, G+z)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto e
	}
	if H != 0 {
		goto f
	}
	return 0
c:
	e = base.I64_extend_i32_u(l1)
	b = s
	c = s
	h = f
	k = 0
g:
	if 3 < u(h) {
		goto h
	}
	d = 0
	l = k
i:
	if f&3<<2 == d {
		n = l
		goto d
	}
	L = j(*U(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 4))))
	B = L*e + base.I64_extend_i32_u(l)
	*U(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 4))) = u(B)
	d = d + 4
	l = base.I32_wrap_i64(j(v(B) >> 32))
	goto i
h:
	N = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))))
	C = N*e + base.I64_extend_i32_u(k)
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = u(C)
	t = 4
	O = j(*U(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 4))))
	g = 32
	D = O*e + j(v(C)>>(uint(g)%64))
	*U(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 4))) = u(D)
	w = 8
	P = j(*U(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 4))))
	E = P*e + j(v(D)>>(uint(g)%64))
	*U(p.Add(a, base.MemoryEA(m, v(u(b+w)), 0, 4))) = u(E)
	x = 12
	Q = j(*U(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 4))))
	F = Q*e + j(v(E)>>(uint(g)%64))
	*U(p.Add(a, base.MemoryEA(m, v(u(b+x)), 0, 4))) = u(F)
	y = 16
	b = b + y
	c = c + y
	h = h + -4
	k = base.I32_wrap_i64(j(v(F) >> (uint(g) % 64)))
	goto g
f:
	A = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = A + 1
	K = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K+A<<2)), 0, 4))) = n
	o = z
	goto a
e:
	return 0
}
func Fn1561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, j, l, n, o, f, b, q, r, s, t, d, w, g, h, x i
	var e i
	c = 0
	if l0 == c {
		e = c
		goto a
	}
	if l1 != 3 {
		goto b
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if j != 68 {
		goto b
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if l != 73 {
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if n == 82 {
		h = 10502
		goto c
	}
b:
	if l1 != -1 {
		f = l1
		goto d
	}
	o = Fn9478(m, l0)
	a = m.M
	f = o
d:
	b = -588
e:
	if b != 0 {
		goto f
	}
	d = -1
g:
	if d == 0 {
		e = c
		goto a
	}
	if d&65536 != 0 {
		e = c
		goto a
	}
	if 30 < u(d) {
		g = 0
		goto h
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d<<2)), 9375856, 4)))
	g = w
h:
	if g == 0 {
		e = c
		goto a
	}
	h = g
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = x | h
	e = 1
a:
	return e
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[0]))), 0, 4)))
	if f != q {
		goto i
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[1]))), 0, 4)))
	s = Fn3765(m, r, l0, f)
	a = m.M
	if s == 0 {
		t = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[2]))), 0, 4)))
		d = t
		goto g
	}
i:
	b = b + 12
	goto e
}
func Fn1700(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, d, f, j, c, b, l, n, o, q, g, r, s, t, h, w i
	_ = n
	e = 0
	d = e
b:
	f = d + 28
	if f == 420 {
		c = e
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[3]))), 0, 4)))
	if j != l1 {
		d = f
		goto b
	}
	c = d + 9499808
c:
	if c == 0 {
		goto d
	}
	b = Fn1722(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	return 0
d:
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 523526, 47, 38453)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 5, 114, h, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
e:
	n = Fn3406(m, b+8, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	g = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = g
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4)))
	*I(p.Add(a, v(u(b))+112)) = r + 1
	return b
a:
	return 0
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	g = q
	goto g
}
func Fn1702(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, j, d, c, e, r, s, t, w, x, y, l, b, z i
	var A, n, B, o, C, q, D i
	if l0 == 0 {
		goto a
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = f
	g = *I(p.Add(a, v(u(l0))+8))
	if g == f {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+16))
	if h == 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+12))
	d = 0
	c = d
	e = d
d:
	if c == 392 {
		l = d
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[4]))), 0, 4)))
	s = Fn1390(m, g, r)
	a = m.M
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[5]))), 0, 4)))
	w = Fn1390(m, h, t)
	a = m.M
	if w != 0 {
		goto b
	}
	if j != 0 {
		goto e
	}
	b = e*28 + 9499808
f:
	if b == 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+12))
	if z != 0 {
		goto g
	}
	if b != 0 {
		goto h
	}
	n = 0
i:
	*I(p.Add(a, v(u(l0))+12)) = n
g:
	if b != 0 {
		goto j
	}
	o = 0
k:
	*I(p.Add(a, v(u(l0))+36)) = o
	if b != 0 {
		goto l
	}
	q = 0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = q
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	*I(p.Add(a, v(u(l0))+112)) = D + 1
a:
	return
c:
	b = l
	goto f
n:
	l = c + 9499808
	goto c
b:
	c = c + 28
	e = e + 1
	goto d
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[6]))), 0, 4)))
	y = Fn1390(m, j, x)
	a = m.M
	if y == 0 {
		goto n
	}
	goto b
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	n = A
	goto i
j:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	o = B
	goto k
l:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	q = C
	goto m
}
func Fn1904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, h, r, c, e, s, f, t, j, l, w, n, o, q, x i
	var y, z, A, g i
	if l1 != 0 {
		goto b
	}
	q = 0
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, v(u(l0))+36)) = x & -24577
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	*I(p.Add(a, v(u(l0))+56)) = y + 1
	z = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, v(u(l0))+36)) = z | q
	A = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, v(u(l0))+56)) = A + 1
	g = 1
a:
	return g
b:
	b = -32
d:
	d = 0
	h = b + 8
	if h == d {
		g = d
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[7]))), 0, 4)))
	c = l1
	e = r
e:
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	f = Fn3556(m, s)
	a = m.M
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	j = Fn3556(m, t)
	a = m.M
	if f != j {
		n = j
		goto f
	}
	l = 1
	w = i(*B(p.Add(a, u(c))))
	if w != 0 {
		c = c + l
		e = e + l
		goto e
	}
	n = f
f:
	if f-n != 0 {
		b = h
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[8]))), 0, 4)))
	if o == -1 {
		g = d
		goto a
	}
	q = o
	goto c
}
func Fn2078(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, j, c, k i
	if l0 == 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if e != 407 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if f == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if b == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if g == 0 {
		goto c
	}
a:
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn2573(m, 531602, 1364, 138478)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	c = 0
	Fn2574(m, 16, 786689, c, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	return 0
c:
	if l1 == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = b
d:
	return 1
b:
	return 0
}
func Fn2172(m *base.Module, l0 int32, l1 int32) {
	var c, a, b i
	c = m.G0
	a = c - 128
	m.G0 = a
	base.MemoryCopy(m, a+8, l1, i(40))
	b = 40
	base.MemoryCopy(m, a+48, l1+b, b)
	base.MemoryCopy(m, a+88, l1+80, i(40))
	Fn2174(m, l0, a+8)
	m.G0 = a + 128
	return
}
func Fn2236(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, c, x, D, e, h, y, r, E, d, s, f, g, k, t, w i
	var F i
	var G, z, l, n, H, I, K, o, q, A j
	_ = G
	C = m.G0
	c = C - 256
	m.G0 = c
	base.MemoryCopy(m, c, l1, i(256))
	x = c + 192
	D = m.G0
	e = D - 128
	m.G0 = e
	h = e + 64
	Fn2198(m, h, c)
	a = m.M
	G = Fn2207(m, e, h)
	a = m.M
	Fn2198(m, h, e)
	a = m.M
	Fn2196(m, e, h, c)
	a = m.M
	base.MemoryCopy(m, x, e, i(64))
	m.G0 = e + 128
	y = c + 128
	r = c + 64
	Fn2196(m, y, x, r)
	a = m.M
	Fn2198(m, r, y)
	a = m.M
	E = m.G0
	d = E - 80
	m.G0 = d
	base.MemoryCopy(m, d+16, r, i(64))
	Fn2200(m, d+16)
	a = m.M
	s = 0
	z = 0
	f = s
	g = s
	l = z
	n = z
	k = s
	for {
		if k == 56 {
			break
		}
		if 7 < u(f) {
			t = f
			w = g
			o = l
			q = n
		} else {
			if 7 < u(g) {
				t = f
				w = g
				o = l
				q = n
			} else {
				H = *J(p.Add(a, base.MemoryEA(m, v(u(d+16+g<<3)), 0, 8)))
				Fn9606(m, d, H, 0, f)
				a = m.M
				I = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
				K = *J(p.Add(a, u(d)))
				t = f | 56
				w = g + 1
				o = K | l
				q = I | n
			}
		}
		*B(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 1))) = b(o)
		A = 8
		f = t + -8
		g = w
		l = j(v(o)>>(uint(A)%64)) | q<<56
		n = j(v(q) >> (uint(A) % 64))
		k = k + 1
		continue
		break
	}
	m.G0 = d + 80
	Fn2233(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		return
	}
	m.G0 = c + 256
	return
}
func Fn2246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, f, c, g, d, h, j, k, l, n, o, e, b, q, r i
	a = Fn2607(m)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		return 0
	}
	c = Fn2612(m, l0, 1041545, l4)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	b = 0
b:
	Fn2608(m, a)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2603(m, c)
	r = m.ExcPending
	if r == 0 {
		return b
	}
a:
	return 0
c:
	d = 0
	h = Fn2614(m, a, c, d)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		b = d
		goto b
	}
	k = Fn2615(m, a, l3, 57)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		b = d
		goto b
	}
	n = Fn2618(m, a, l1, l2)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	e = 0
e:
	b = e
	goto b
d:
	e = -1
	goto e
}
func Fn2480(m *base.Module, l0 int32) int32 {
	b := m.M
	var g, a, d, e, f, h, j, k, l, c i
	g = m.G0
	a = g - 16
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if d != 0 {
		goto b
	}
	c = 1
a:
	m.G0 = a + 16
	return c
b:
	e = 0
	f = m.T0[d].(func(*base.Module, i, i, i, i) i)(m, l0, e, a+12, e)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if f < 1 {
		c = 1
		goto a
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
	k = Fn2464(m, 17636796, 767, l0, j, f, 1)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		c = k
		goto a
	}
c:
	return 0
}
func Fn2488(m *base.Module, l0 int32) int32 {
	b := m.M
	var g, a, d, e, f, h, j, k, l, c i
	g = m.G0
	a = g - 16
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if d != 0 {
		goto b
	}
	c = 1
a:
	m.G0 = a + 16
	return c
b:
	e = 0
	f = m.T0[d].(func(*base.Module, i, i, i, i) i)(m, l0, e, a+12, e)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if f < 1 {
		c = 1
		goto a
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
	k = Fn2464(m, 17636800, 769, l0, j, f, 1)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		c = k
		goto a
	}
c:
	return 0
}
func Fn2499(m *base.Module, l0 int32) int32 {
	b := m.M
	var g, a, d, e, f, h, j, k, l, c i
	g = m.G0
	a = g - 16
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if d != 0 {
		goto b
	}
	c = 1
a:
	m.G0 = a + 16
	return c
b:
	e = 0
	f = m.T0[d].(func(*base.Module, i, i, i, i) i)(m, l0, e, a+12, e)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if f < 1 {
		c = 1
		goto a
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
	k = Fn2464(m, 17636808, 771, l0, j, f, 1)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		c = k
		goto a
	}
c:
	return 0
}
func Fn2517(m *base.Module, l0 int32) int32 {
	b := m.M
	var g, a, d, e, f, h, j, k, l, c i
	g = m.G0
	a = g - 16
	m.G0 = a
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if d != 0 {
		goto b
	}
	c = 1
a:
	m.G0 = a + 16
	return c
b:
	e = 0
	f = m.T0[d].(func(*base.Module, i, i, i, i) i)(m, l0, e, a+12, e)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if f < 1 {
		c = 1
		goto a
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
	k = Fn2464(m, 17636820, 774, l0, j, f, 1)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		c = k
		goto a
	}
c:
	return 0
}
func Fn2559(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, g, b, h, j, k, l, e, f, n, o, c i
	d = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	h = Fn4030(m, 17636848, 777)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h == 0 {
		c = d
		goto a
	}
	k = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17636852, 4)))
	if l == k {
		c = d
		goto a
	}
	if -1 < l0 {
		goto c
	}
	e = 16777216
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	f = Fn2561(m, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if f == 0 {
		c = d
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	c = o
a:
	m.G0 = b + 16
	return c
b:
	return 0
c:
	e = l0 & -8388608
	goto d
}
func Fn2564(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, c, j, l, n, o, q, r, s, t, b i
	d = 0
	e = m.G4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = Fn3692(m, 262144, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == 0 {
		b = d
		goto a
	}
	c = 0
	j = Fn4030(m, 17637120, 784)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if j == 0 {
		b = c
		goto a
	}
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17637124, 4)))
	if o == n {
		b = c
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, 17636836, 0, 4)))
	r = Fn9536(m, q)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = r
	s = *I(p.Add(a, k[9]))
	t = Fn9568(m, s, -1)
	a = m.M
	if base.B2i32(t == 0) == 0 {
		b = c
		goto a
	}
	*I(p.Add(a, u(e))) = f
	b = 1
a:
	return b
b:
	return 0
}
func Fn2811(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, a, f, g, h, k, l, n, c i
	var d j
	e = m.G0
	a = e - 48
	m.G0 = a
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 80, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = f
	*J(p.Add(b, v(u(a))+12)) = -4294967292
	*I(p.Add(b, v(u(a))+8)) = a + 44
	*I(p.Add(b, v(u(a))+4)) = 2
	*I(p.Add(b, u(a))) = 298618
	*I(p.Add(b, base.MemoryEA(m, v(u(a+36)), 0, 4))) = 0
	d = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+28)), 0, 8))) = d
	*J(p.Add(b, v(u(a))+20)) = d
	g = *I(p.Add(b, u(l0)))
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 148, 4)))
	k = Fn2909(m, g, h, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	n = *I(p.Add(b, v(u(a))+44))
	m.G0 = a + 48
	if k != 0 {
		c = n
	} else {
		c = -1
	}
	return c
}
func Fn2848(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, j, k, l, n, o, d, q, e, r, f, c i
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	b = l1 + base.B2i32(g == 45)
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if h != 48 {
		goto a
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if j|32 != 120 {
		goto a
	}
	k = Fn2845(m, l0, b+2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		goto c
	}
e:
	return 0
c:
	d = 1
	q = i(*B(p.Add(a, u(l1))))
	if q != 45 {
		c = d
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if r == 0 {
		c = d
		goto d
	}
	f = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = f
	c = f
d:
	return c
a:
	n = Fn2847(m, l0, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		goto e
	}
	goto c
b:
	return 0
}
func Fn3348(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d, e, f, g i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if a == 0 {
		return 0
	}
	if a&2048 == 0 {
		goto b
	}
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if c != 0 {
		goto a
	}
b:
	if a&49648 == 0 {
		goto c
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if d != 0 {
		goto a
	}
c:
	if a&1536 == 0 {
		goto d
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if e != 0 {
		goto a
	}
d:
	if a&6 == 0 {
		goto e
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if f != 0 {
		goto a
	}
e:
	if a&12288 == 0 {
		goto f
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if g != 0 {
		goto a
	}
f:
	return 1
a:
	return 2
}
func Fn3454(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, d, g, c, h, j, k i
	if l0 == 0 {
		goto a
	}
	b = 0
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if u(e) <= u(b) {
		goto c
	}
	f = *I(p.Add(a, u(l0)))
	d = b << 2
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+d)), 0, 4)))
	c = g
d:
	if c == 0 {
		goto e
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn3734(m, c, 527741, 108)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto f
	}
	c = h
	goto d
a:
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = 0
	goto a
e:
	k = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k+d)), 0, 4))) = 0
	b = b + 1
	goto b
f:
	return
}
func Fn3999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, k, f, l, g, h, n, j, o, c, d, q, r, s, t, e i
	b = Fn4151(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = Fn4151(m, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	if l2 == g {
		c = g
		goto b
	}
	h = 0
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if n == h {
		c = h
		goto b
	}
	j = Fn4151(m, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if j != 0 {
		c = j
		goto b
	}
	return 0
a:
	return 0
b:
	if b == 0 {
		e = 0
		goto c
	}
	d = 0
	q = Fn4168(m, b, d, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	return 1
c:
	return e
d:
	if f == 0 {
		e = d
		goto c
	}
	s = Fn4175(m, b, c, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = s
	goto c
}
func Fn4117(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, w, l, x, e, y, n, b, f, g, z, A, C, c, D, E i
	var F, G, H, J, K, d, h, L, j, N, o, q, O, r, s i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = t - w
	if l != 0 {
		s = l
		goto b
	}
	x = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17638408, 4)))
	if e == x {
		goto c
	}
	if e != 0 {
		goto d
	}
	n = -1
e:
	b = *I(p.Add(a, u(l0)))
	if n <= b {
		goto c
	}
	f = 0
	g = *I(p.Add(a, k[10]))
	if g == f {
		c = f
		goto a
	}
	if b < 0 {
		c = f
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if z <= b {
		c = 0
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A+b<<2)), 0, 4)))
	c = C
a:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	G = m.T0[F].(func(*base.Module, i, i) i)(m, D, E)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto f
	}
	return G
b:
	return s
c:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = J
	h = K
g:
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	j = Fn3556(m, L)
	a = m.M
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	o = Fn3556(m, N)
	a = m.M
	if j != o {
		r = o
		goto h
	}
	q = 1
	O = i(*B(p.Add(a, u(d))))
	if O != 0 {
		d = d + q
		h = h + q
		goto g
	}
	r = j
h:
	s = j - r
	goto b
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = y
	goto e
f:
	return 0
}
func Fn4311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, h, d, e, j, k, l, n, o, g, q, r, s, c i
	b = 0
	if l1 == b {
		c = b
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if l0 != 0 {
		goto d
	}
	d = 0
e:
	if f == 0 {
		c = b
		goto a
	}
	if d == 0 {
		c = b
		goto a
	}
	e = Fn1271(m, d, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+20))
	if k == 0 {
		goto b
	}
	if e < 1 {
		goto b
	}
	l = Fn2615(m, f, l1, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if 1 <= l {
		goto b
	}
	return -1
a:
	return c
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	d = h
	goto e
c:
	return 0
b:
	o = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = o & -16
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	*I(p.Add(a, v(u(l0))+32)) = q
	r = *I(p.Add(a, v(u(l0))+28))
	s = *I(p.Add(a, v(u(g))+28))
	*I(p.Add(a, v(u(l0))+28)) = r | s&15
	c = e
	goto a
}
func Fn4440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, j, k, l, n, o, g, q, h, d, e, f, r, s, t, c i
	var w, x i
	_ = x
	b = Fn3499(m, l1, 3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == 0 {
		return 0
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = Fn9558(m, k)
	a = m.M
	if l == 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 528139, 228, 202998)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 15, 786703, g, g)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return 0
	}
a:
	return 0
c:
	if l0 != 0 {
		goto d
	}
	h = 24
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	e = l2 + -1
	f = 0
	if d == f {
		c = f
		goto b
	}
	if e < 0 {
		c = f
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if r <= e {
		c = 0
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+e<<2)), 0, 4)))
	c = t
b:
	w = *I(p.Add(a, u(b)))
	x = Fn9562(m, w)
	a = m.M
	return c
d:
	h = 20
	goto e
}
func Fn4453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, c, f, g, h, j, d, k, l, n, o, q, e, r, s i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	if c == 0 {
		d = b
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = m.T0[c].(func(*base.Module, i) i)(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
	return 0
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i, i, i, i) i)(m, k, l1, l2, l3, l4, l5)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 60, 4)))
	if e == 0 {
		goto d
	}
	r = *I(p.Add(a, v(u(l0))+4))
	m.T0[e].(func(*base.Module, i))(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	return n
c:
	j = *I(p.Add(a, u(l0)))
	d = j
	goto b
a:
	return 0
}
func Fn4460(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, h, j, k, l, b, e, n, o, q, f, g, r, s i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	if d == 0 {
		b = c
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = m.T0[d].(func(*base.Module, i) i)(m, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	l = *I(p.Add(a, u(l0)))
	b = l
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	if e == 0 {
		f = b
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	m.T0[e].(func(*base.Module, i, i, i))(m, n, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	f = q
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 4)))
	if g == 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	m.T0[g].(func(*base.Module, i))(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn4461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, f, g, h, c, j, k, l, n, d, o, e, q i
	b = Fn4504(m, l2, 1, l3, l4)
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
	Fn2573(m, 530485, 28, 23270)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 36, 524324, c, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	k = Fn7451(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	e = 0
d:
	Fn4505(m, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return e
	}
a:
	return 0
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = d
	o = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
	e = n
	goto d
}
func Fn4533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, g, b, c, h, j, k, l, n, o, q, r, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = Fn4149(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 912 {
		goto c
	}
	b = 0
	c = Fn4570(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn4534(m, l0, b, c, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn4554(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if j == 0 {
		d = b
		goto b
	}
d:
	if l2 != 0 {
		goto e
	}
	return 1
b:
	return d
c:
	n = Fn1278(m, l0, 9359890)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 1 <= n {
		goto d
	}
	return 0
a:
	return 0
e:
	q = Fn4944(m, l0, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
	goto b
}
func Fn4611(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, f, g, h, j, k, l, e, n, c i
	b = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if l1|d == b {
		c = b
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if l2|f == 0 {
		c = b
		goto a
	}
	if l1 == 0 {
		goto c
	}
	Fn1360(m, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+32)) = l1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(l1))+16)) = h | 4
c:
	if l2 == 0 {
		goto d
	}
	j = *I(p.Add(a, v(u(l0))+36))
	Fn1360(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+36)) = l2
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, v(u(l2))+16)) = l | 4
d:
	e = 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	*I(p.Add(a, v(u(l0))+120)) = n + e
	c = e
a:
	return c
b:
	return 0
}
func Fn4957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, e, g, n, f, c, o, h, j, q, d, r, s, t i
	var w i
	_ = s
	k = m.G0
	b = k - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	e = l
b:
	g = e + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if n == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	c = 0
	if f < c {
		d = c
		goto a
	}
	if l1 == 0 {
		d = c
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = i(u(f) >> 3)
	if o <= h {
		d = c
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if j == 0 {
		d = c
		goto a
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+h)), 0, 1))))
	d = i(u(q)>>(uint((f^-1)&7)%32)) & 1
a:
	if d == 0 {
		goto d
	}
	r = *I(p.Add(a, u(g)))
	s = Fn5291(m, r, 0, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
d:
	e = e + 12
	goto b
c:
	w = *I(p.Add(a, v(u(b))+12))
	m.G0 = b + 16
	return w
e:
	return 0
}
func Fn5030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, c, h, f, e, j, k, l, d, n, o, q, r, s i
	_, _ = n, q
	g = m.G0
	b = g - 96
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = l2
	c = 0
c:
	if l1 != 0 {
		goto d
	}
	f = -1
e:
	if f <= c {
		goto f
	}
	e = 0
	if l1 == e {
		d = e
		goto a
	}
	if c < 0 {
		d = e
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if j <= c {
		d = 0
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+c<<2)), 0, 4)))
	d = l
a:
	n = Fn1105(m, b, 80, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = Fn5291(m, 0, b, b+92)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = c + 1
	goto c
f:
	s = *I(p.Add(a, v(u(b))+92))
	m.G0 = b + 96
	return s
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = h
	goto e
b:
	return 0
}
func Fn5176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	k := m.M
	var c, d, e, a, b, f, g, h, j i
	c = l0
	d = l1
	e = l2
a:
	if e != 0 {
		goto b
	}
	return 0
c:
	if u(f) < u(g) {
		goto d
	}
	j = 1
e:
	return j
b:
	a = i(*B(p.Add(k, base.MemoryEA(m, v(u(c)), 0, 1))))
	b = i(*B(p.Add(k, base.MemoryEA(m, v(u(d)), 0, 1))))
	if a == b {
		goto f
	}
	if u((a+-65)&255) < 26 {
		goto g
	}
	f = a
h:
	if u((b+-65)&255) < 26 {
		goto i
	}
	g = b
j:
	if f != g {
		goto c
	}
f:
	h = 1
	c = c + h
	d = d + h
	e = e + -1
	goto a
g:
	f = a | 32
	goto h
i:
	g = b | 32
	goto j
d:
	j = -1
	goto e
}
func Fn5225(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var h, n, a, j, o, d, q, f, r, g, b, s, k, l, e i
	_ = q
	h = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 132, 4)))
	if h&4 == 0 {
		goto f
	}
	n = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 140, 1))))
	if n&4 == 0 {
		goto d
	}
f:
	if l1 == 0 {
		goto g
	}
	a = *I(p.Add(c, v(u(l0))+132))
	j = a & 2
	if j == 0 {
		goto h
	}
	o = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 136, 1))))
	if o&4 == 0 {
		goto b
	}
h:
	if a&1 == 0 {
		goto i
	}
	b = i(u(a)>>4) & 1
e:
	if b == 0 {
		e = b
		goto a
	}
	if b != 5 {
		e = b
		goto a
	}
	s = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if s&2 == 0 {
		goto d
	}
	e = b
a:
	return e
d:
	return 0
g:
	k = 1
	if h&8 == 0 {
		e = k
		goto a
	}
	l = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 144, 4)))
	if l&32 != 0 {
		e = k
		goto a
	}
	e = i(u(l)>>6) & 2
	goto a
c:
	b = g
	goto e
b:
	g = 0
	goto c
i:
	d = 8256
	q = base.B2i32(a&d == d)
	if a&d == d {
		goto j
	}
	f = 4
k:
	if a&d == d {
		g = f
		goto c
	}
	if j != 0 {
		g = f
		goto c
	}
	if a&8 == 0 {
		goto b
	}
	r = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if r&7 == 0 {
		goto b
	}
	b = 5
	goto e
j:
	f = 3
	goto k
}
func Fn5414(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, j, c, k, e, l, n, f, d i
	if l0 == 0 {
		goto b
	}
	g = Fn5415(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if l1 == g {
		d = 1
		goto c
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l1 != 0 {
		goto e
	}
	Fn1151(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 0
d:
	f = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = f
	d = f
c:
	return d
b:
	return 0
a:
	return 0
e:
	if b != 0 {
		e = b
		goto f
	}
	c = Fn1150(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = c
	if c == 0 {
		goto b
	}
	e = c
f:
	l = Fn1023(m, e, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		d = 0
		goto c
	}
	goto d
	goto d
}
func Fn5522(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Fn4796(m, b, 1468)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	Fn4796(m, d, 1656)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	Fn3734(m, f, 525528, 101)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	Fn3734(m, h, 525528, 102)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	Fn3734(m, k, 525528, 103)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn3734(m, l0, 525528, 104)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn5921(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, c, g, h, d, j, k i
	_, _ = f, h
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if b == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
		if e != 0 {
		} else {
			f = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(72), 4))), base.Ui32(i(1))))
		}
	}
	c = *I(p.Add(a, v(u(l0))+72))
	if c == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
		if g != 0 {
		} else {
			h = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4))), base.Ui32(i(1))))
		}
	}
	base.MemoryCopy(m, l1, l0, i(88))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4))) = 0
	*J(p.Add(a, v(u(l1))+48)) = 0
	d = 16
	j = Fn5904(m, l1+d, l0+d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	return base.B2i32(j != 0)
}
func Fn5964(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, d, g, h, j, k, b i
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 624, 4)))
	if e == 0 {
		goto c
	}
	if e != l0+128 {
		b = c
		goto a
	}
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 628, 4)))
	if f == 0 {
		goto d
	}
	if f != l0+376 {
		b = c
		goto a
	}
d:
	d = Fn3730(m, 648, 523201, 169)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if d == 0 {
		b = c
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+112))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	m.T0[j].(func(*base.Module, i, i))(m, d, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn6043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, h, j, f, g, k, l, b, n, c i
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	e = 1
	if l5 == d {
		c = e
		goto b
	}
	if u(l5) <= u(l3) {
		goto c
	}
	f = 106
	g = 158
d:
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 524716, g, 376880)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, f, b, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = b
b:
	return c
c:
	h = Fn6041(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		c = e
		goto b
	}
	f = 102
	g = 163
	goto d
a:
	return 0
}
func Fn6316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, c, h, d, j, k, l, e, f i
	g = m.G0
	a = g - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 0
	c = Fn6317(m, a+12, l1, l2)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if 0 <= c {
		goto b
	}
	f = -1
c:
	m.G0 = a + 16
	return f
b:
	d = *I(p.Add(b, v(u(a))+12))
	j = Fn1274(m, l0, d, c)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn3734(m, d, 522781, 630)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if j == c {
		goto d
	}
	e = -1
e:
	f = e
	goto c
a:
	return 0
d:
	e = c
	goto e
}
func Fn6853(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b, h, j, k i
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c != d {
		goto a
	}
	e = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(80), 4))), base.Ui32(i(1))))
	if 0 < e {
		goto c
	}
a:
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn2573(m, 527843, 83, 85434)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = 0
	Fn2574(m, 57, 786691, b, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	return 0
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn2255(m, j)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*I(p.Add(a, v(u(l0))+4)) = l1
		return 1
	}
b:
	return 0
}
func Fn6855(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b, h, j, k i
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c != d {
		goto a
	}
	e = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(80), 4))), base.Ui32(i(1))))
	if 0 < e {
		goto c
	}
a:
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn2573(m, 527843, 121, 234739)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = 0
	Fn2574(m, 57, 786691, b, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	return 0
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn2255(m, j)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*I(p.Add(a, v(u(l0))+8)) = l1
		return 1
	}
b:
	return 0
}
func Fn6952(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l, n, o i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = l0 + 4
	Fn5714(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn3736(m, e, f, 528833, 86)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	Fn3736(m, h, j, 528833, 87)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Fn3736(m, l, n, 528833, 88)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		base.MemoryFill(m, b, i(0), i(40))
		*I(p.Add(a, u(l0))) = c
		return
	}
a:
	return
}
func Fn6979(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, k, c, l, n, o, d, q, r, s i
	var b j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn3067(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn3067(m, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = l0 + 12
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Fn3736(m, l, n, 528497, 144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = l0 + 20
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn3736(m, q, r, 528497, 145)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		b = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = b
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = b
		*J(p.Add(a, v(u(l0))+4)) = b
		*I(p.Add(a, u(l0))) = e
		return
	}
a:
	return
}
func Fn7426(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, l, q, c, r, s, t, j, d, n, w, e, x, y, k i
	var f, o, z, g, A, B i
	h = 0
	if l1 == h {
		c = h
		goto c
	}
	b = l1
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if l == 0 {
		c = h
		goto c
	}
	q = Fn9471(m, 375309, l)
	a = m.M
	if q != 0 {
		goto g
	}
	c = b
c:
	if c == 0 {
		goto h
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = Fn3825(m, c, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
h:
	j = 0
	if l1 == j {
		e = j
		goto d
	}
	d = l1
i:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if n == 0 {
		e = j
		goto d
	}
	w = Fn9471(m, 329564, n)
	a = m.M
	if w != 0 {
		goto j
	}
	e = d
d:
	if e == 0 {
		goto k
	}
	x = Fn3825(m, e, 1024)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
k:
	k = 0
	if l1 == k {
		g = k
		goto e
	}
	f = l1
l:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if o == 0 {
		g = k
		goto e
	}
	z = Fn9471(m, 64852, o)
	a = m.M
	if z != 0 {
		goto m
	}
	g = f
e:
	if g == 0 {
		goto n
	}
	A = Fn3848(m, g, 128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
n:
	return 1
b:
	return 0
g:
	b = b + 20
	goto f
a:
	return 0
j:
	d = d + 20
	goto i
m:
	f = f + 20
	goto l
}
func Fn7455(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, d, h, j, e, k, l i
	c = Fn3731(m, 352, 528368, 135)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	if l0 != 0 {
		goto d
	}
	d = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = d
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	j = h | 2
	*B(p.Add(a, v(u(c))+16)) = b(j)
	if l1 == 0 {
		goto b
	}
	e = Fn3747(m, l1, 528368, 142)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = e
	if e != 0 {
		goto b
	}
	Fn3734(m, c, 528368, 143)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	return 0
b:
	return c
a:
	return 0
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = g
	goto e
}
func Fn7526(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, h, j, d, e, k, l i
	c = Fn3731(m, 364, 528320, 149)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	h = g | 2
	*B(p.Add(a, v(u(c))+16)) = b(h)
	if l0 != 0 {
		goto d
	}
	d = 0
e:
	*I(p.Add(a, u(c))) = d
	if l1 == 0 {
		goto b
	}
	e = Fn3747(m, l1, 528320, 159)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = e
	if e != 0 {
		goto b
	}
	Fn3734(m, c, 528320, 160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	return 0
b:
	return c
a:
	return 0
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = j
	goto e
}
func Fn7830(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, k, d, e, l, f, n, o, q i
	var g j
	h = m.G0
	b = h - 48
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c != 0 {
		goto b
	}
	d = 0
c:
	e = 1072115
	l = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = -1
	*I(p.Add(a, v(u(b))+12)) = l
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(b))+4)) = 4
	*I(p.Add(a, u(b))) = 66308
	*I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4))) = 0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = g
	f = l0 + 20
	n = Fn5717(m, f, b, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	Fn5714(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	m.G0 = b + 48
	return
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = k
	goto c
a:
	return
}
func Fn7948(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var a, d, e, h, f, g, j i
	a = l2
	if 10 < u(a) {
		goto a
	}
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(a)
	f = l0
b:
	g = a + 1
	if g == 0 {
		goto c
	}
	base.MemoryCopy(m, f, l1, g)
c:
	return
d:
	Fn9654(m)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if 2147483640 <= u(a) {
		goto d
	}
	d = a | 7
	e = Fn9012(m, d+1)
	c = m.M
	h = m.ExcPending
	if h == 0 {
		*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4))) = d + -2147483647
		*I(p.Add(c, u(l0))) = e
		*I(p.Add(c, v(u(l0))+4)) = a
		f = e
		goto b
	}
e:
	return
}
func Fn7963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, x, e, f, y, z, l, n, c, g, h, j, k, o, q, r i
	var s, t, d, w i
	b = Fn9478(m, l3)
	a = m.M
	if b == -1 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if e < 0 {
		goto c
	}
	f = e
d:
	if u(l1) <= u(f) {
		goto e
	}
b:
	Fn15192(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	z = *I(p.Add(a, u(l0)))
	if e < 0 {
		goto g
	}
	l = l0
h:
	n = f - l1
	if u(n) < u(l2) {
		goto i
	}
	c = l2
j:
	if u(b) < u(c) {
		goto k
	}
	g = c
l:
	h = 0
	if g == h {
		d = h
		goto a
	}
	j = l + l1
	k = l3
	o = g
m:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if q != r {
		goto n
	}
	s = 1
	t = o + -1
	if t != 0 {
		j = j + s
		k = k + s
		o = t
		goto m
	}
	d = h
a:
	if d != 0 {
		goto o
	}
	w = base.B2i32(u(b) < u(c)) - base.B2i32(u(c) < u(b))
p:
	return w
c:
	f = x
	goto d
f:
	return 0
g:
	l = z
	goto h
i:
	c = n
	goto j
k:
	g = b
	goto l
n:
	d = q - r
	goto a
o:
	w = d
	goto p
}
func Fn8306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, c, b, f, g i
	var h, l, n, o j
	_ = d
	d = 0
	e = m.G0
	c = 32
	b = e - c
	m.G0 = b
	h = *J(p.Add(a, base.MemoryEA(m, 0, 9688248, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = h
	l = *J(p.Add(a, k[11]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = l
	n = *J(p.Add(a, k[12]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *J(p.Add(a, k[13]))
	*J(p.Add(a, u(b))) = o
	f = Fn8304(m, l0, l1, l2, l3, l4, l5, b, b+c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	m.G0 = b + 32
	return f
}
func Fn8689(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, k, c, l, d, n, o, q, r, s, t, e, w, f i
	var x j
	g = m.G0
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if h != 0 {
		f = 0
		goto a
	}
	k = 1
	*B(p.Add(a, v(u(l0))+16)) = b(k)
	c = *I(p.Add(a, v(u(l0))+12))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
	d = l & 3
	if d == 2 {
		goto b
	}
	e = base.B2i32(d == 0)
c:
	w = 0
	*B(p.Add(a, v(u(l0))+16)) = b(w)
	f = e
a:
	return f
b:
	n = *I(p.Add(a, u(c)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = q
		goto c
	}
	s = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))) = b(t)
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	return 0
}
func Fn8690(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, k, c, l, d, n, o, q, r, s, t, e, w, f i
	var x j
	g = m.G0
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if h != 0 {
		f = 0
		goto a
	}
	k = 1
	*B(p.Add(a, v(u(l0))+16)) = b(k)
	c = *I(p.Add(a, v(u(l0))+12))
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	d = i(u(l)>>10) & 3
	if d == 2 {
		goto b
	}
	e = base.B2i32(d == 0)
c:
	w = 0
	*B(p.Add(a, v(u(l0))+16)) = b(w)
	f = e
a:
	return f
b:
	n = *I(p.Add(a, u(c)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = q
		goto c
	}
	s = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))) = b(t)
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	return 0
}
func Fn9063(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var h, j, b, e, f, g, k, l, c, a i
	if l1 != 16 {
		goto c
	}
	h = Fn9056(m, l2)
	d = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	c = h
d:
	if c != 0 {
		goto e
	}
	return 48
a:
	return a
c:
	b = 28
	if u(l1) < 4 {
		a = b
		goto a
	}
	if l1&3 != 0 {
		a = b
		goto a
	}
	e = i(u(l1) >> 2)
	if e&(e+-1) != 0 {
		a = b
		goto a
	}
	if u(l2) <= u(-64-l1) {
		goto f
	}
	return 48
b:
	return 0
f:
	f = 16
	if u(f) < u(l1) {
		goto g
	}
	g = f
h:
	k = Fn9064(m, g, l2)
	d = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = k
	goto d
g:
	g = l1
	goto h
e:
	*I(p.Add(d, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
	a = 0
	goto a
}
func Fn9458(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n i
	var o j
	d = m.G0
	b = d - 144
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = l0
	*I(p.Add(a, v(u(b))+12)) = l0
	*I(p.Add(a, v(u(b))+16)) = -1
	c = b + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = 0
	e = *I(p.Add(a, v(u(c))+40))
	f = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = base.I64_extend_i32_s(e - f)
	g = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+100)) = g
	o = Fn9436(m, b+8, l2, 1, -1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if l1 == 0 {
	} else {
		k = *I(p.Add(a, v(u(b))+12))
		l = *I(p.Add(a, v(u(b))+48))
		n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l0 + (k - l) + n
	}
	m.G0 = b + 144
	return o
}
func Fn9798(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, b, h, c, d, j, k, l i
	e = m.G0
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = *I(p.Add(a, v(u(b))+4))
	d = (l0 + 7) & -8
	if u(h-c) < u(d) {
		j = Fn52150(m, b, d)
		a = m.M
		k = m.ExcPending
		if k != 0 {
			m.ExcPending = 0
			m.G0 = e
			Fn8954(m)
			a = m.M
			l = m.ExcPending
			if l != 0 {
				return 0
			}
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			return j
		}
	} else {
		*I(p.Add(a, v(u(b))+4)) = c + d
		return c
	}
}
func Fn9924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, h, k, c, l, n, d, o, q, r, s, e, t, w i
	var x i
	var y, z j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 248, 4)))
	m.T0[h].(func(*base.Module, i))(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = Fn12002(m, l0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+116))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 192, 4)))
	y = m.T0[q].(func(*base.Module, i) j)(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 192, 4)))
	z = m.T0[w].(func(*base.Module, i) j)(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8))) = y & z
b:
	return c
a:
	return 0
}
func Fn9973(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, g, h, c, j, q, k, r, s, d, t, l, n, w, e, f i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if o != 0 {
		goto b
	}
	g = 1
	e = g
	f = g
a:
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	return f
b:
	h = 0
	c = h
	j = h
c:
	q = *I(p.Add(a, v(u(l0))+116))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(q+c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 236, 4)))
	d = m.T0[s].(func(*base.Module, i, i) i)(m, k, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	if d == 0 {
		goto e
	}
	l = 1
	n = j + l
	w = *I(p.Add(a, v(u(l0))+128))
	if u(w) <= u(n) {
		e = l
		f = d
		goto a
	}
	c = c + 4
	j = n
	goto c
e:
	e = 0
	f = d
	goto a
d:
	return 0
}
func Fn9976(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, q, j, b, c, k, d, l, r, n, s, t, w, x, y, e i
	var f, o, g i
	h = 0
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if 1 < u((q+9)&255) {
		g = h
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if j == 0 {
		g = h
		goto a
	}
	b = 0
	c = b
	k = j
	d = b
	l = b
b:
	if c != 0 {
		e = c
		f = k
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+116))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(r+d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 108, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	y = *I(p.Add(a, v(u(l0))+128))
	e = w
	f = y
c:
	o = l + 1
	if u(o) < u(f) {
		c = e
		k = f
		d = d + 4
		l = o
		goto b
	}
	g = e
a:
	return g
d:
	return 0
}
func Fn10005(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var d, a, e, f, g, h, k i
	var l j
	d = m.G0
	a = d - 16
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4))) = l1
	*I(p.Add(c, v(u(a))+4)) = a + 12
	e = m.G1
	f = *I(p.Add(c, base.MemoryEA(m, v(u(e+384)), 0, 4)))
	g = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 28, 4)))
	l = Fn9826(m, f, a+4, a, g, a+11)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	k = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 8, 1))) = b(k)
	*J(p.Add(c, u(l2))) = l
	m.G0 = a + 16
	return
}
func Fn10031(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, e, f, g, b, h, l, c, n, o, q, r, s, d, j i
	_ = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9731692
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if k == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		goto a
	}
	f = 0
	g = e
	b = f
	h = f
b:
	l = *I(p.Add(a, v(u(l0))+4))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l+b)), 0, 4)))
	if c == 0 {
		d = g
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	s = *I(p.Add(a, v(u(l0))+8))
	d = s
c:
	j = h + 1
	if u(j) < u(d) {
		g = d
		b = b + 4
		h = j
		goto b
	}
a:
	return l0
d:
	return 0
}
func Fn10087(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32, l5 float64) float32 {
	a := m.M
	var q j
	var e, g, b, h, r, s, t, k, l i
	var c, n, o f
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	if base.B2i32(q&l2 == 0) != 0 {
		return f(1)
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if g == 0 {
		return f(0)
	}
	b = g
	h = e
	c = f(0)
a:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 164, 4)))
	n = m.T0[s].(func(*base.Module, i, i, j, j, i, d) f)(m, b, l1, l2, l3, l4, l5)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	o = base.F32_sub(base.F32_add(c, n), base.F32_mul(c, n))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if l != 0 {
		b = l
		h = k
		c = o
		goto a
	}
	return o
b:
	return f(0)
}
func Fn10178(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, j, k, d, l, n, o, q, r, s, t, w i
	var x, y, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	if e != f {
		goto d
	}
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
d:
	d = 1
	l = Fn10069(m, l0, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		c = d
		goto b
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = d
		goto b
	}
	t = Fn20700(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn20703(m, b, t)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
b:
	return c
a:
	return 0
}
func Fn10823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, d, e, q, k, l, r i
	var n, o j
	if l3 == 31 {
		c = 6
	} else {
		c = l3
	}
	if c != 0 {
		f = c + 20
	} else {
		f = 19
	}
	if l1 != 0 {
		g = 14770904
	} else {
		g = 0
	}
	d = 0
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = n
	*H(p.Add(a, v(u(l0))+16)) = h(d)
	*I(p.Add(a, v(u(l0))+12)) = g
	*I(p.Add(a, v(u(l0))+8)) = 1
	*I(p.Add(a, v(u(l0))+4)) = 0
	*I(p.Add(a, u(l0))) = 9766920
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 4))) = d
	base.MemoryFill(m, l0+56, i(0), i(40))
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = e
	q = 1
	*B(p.Add(a, v(u(l0))+136)) = b(q)
	*J(p.Add(a, v(u(l0))+128)) = 0
	o = *J(p.Add(a, base.MemoryEA(m, 0, 9767312, 8)))
	*J(p.Add(a, v(u(l0))+120)) = o
	*J(p.Add(a, v(u(l0))+112)) = o
	*H(p.Add(a, v(u(l0))+108)) = h(e)
	*B(p.Add(a, v(u(l0))+107)) = b(d)
	*B(p.Add(a, v(u(l0))+106)) = b(d)
	*I(p.Add(a, v(u(l0))+100)) = e
	*I(p.Add(a, v(u(l0))+96)) = f
	if l1 != 0 {
	} else {
		*I(p.Add(a, v(u(l0))+100)) = 1
	}
	k = 0
	*H(p.Add(a, v(u(l0))+104)) = h(k)
	*I(p.Add(a, v(u(l0))+48)) = k
	*I(p.Add(a, v(u(l0))+44)) = 9767320
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))) = b(c)
	*I(p.Add(a, u(l0))) = 9768564
	l = *I(p.Add(a, v(u(l0))+100))
	*I(p.Add(a, v(u(l0))+100)) = l | 128
	r = i(*B(p.Add(a, v(u(l0))+107)))
	if r&4 == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+100)) = l | 8320
	}
	return l0
}
func Fn10838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, j, k, l, n, o, d, e, q, b, f, r, s, g, t i
	var w, x, y, z, A i
	_, _ = r, s
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	h = m.G1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+384)), 0, 4)))
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 408, 4)))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, l0, j)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 2
	e = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c<<(uint(d)%32))), 14721184, 4)))
	if i(u(n&4)>>(uint(d)%32)) == e {
		goto b
	}
	r = Fn65695(m, l1, f, b+12)
	a = m.M
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u((6-c)<<3)), 14720976, 4)))
	w = base.I32_rem_s(g, t)
	*I(p.Add(a, v(u(l1))+24)) = g - w
	m.G0 = b + 16
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 392, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return z
	}
a:
	return 0
b:
	s = Fn65693(m, l1, f, b+12)
	a = m.M
	goto c
}
func Fn10846(m *base.Module, l0 int32) int64 {
	b := m.M
	var c, a, o, q, g, r, d, h, e, s, f, k, t i
	var l, n j
	_ = r
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = i(*S(p.Add(b, base.MemoryEA(m, v(u(c)), 2, 1))))
	o = i(*B(p.Add(b, u(c))))
	q = i(*B(p.Add(b, v(u(c))+1)))
	g = a&255<<16 | o | q<<8
	r = base.B2i32(a < 0)
	if a < 0 {
		d = g | -16777216
	} else {
		d = g
	}
	h = d >> 31
	e = d ^ h - h
	s = base.I32_div_u_s(e, i(10000))
	f = 100
	k = base.I32_div_u_s(e, f)
	t = base.I32_rem_u_s(k, f)
	l = base.I64_extend_i32_u(s<<12|(e-k*f)|t<<6) << 24
	if a < 0 {
		n = 0 - l
	} else {
		n = l
	}
	return n
}
func Fn11096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, d, k i
	c = Fn10623(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = l9
	*I(p.Add(a, u(c))) = 9767332
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l9)), 12, 1))))
	if e&16 == 0 {
	} else {
		f = *I(p.Add(a, v(u(c))+100))
		*I(p.Add(a, v(u(c))+100)) = f | 128
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = 2
	g = *I(p.Add(a, v(u(c))+96))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 88, 4)))
	j = base.I32_div_u_s(g, h)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = j
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = l8
	*I(p.Add(a, v(u(c))+156)) = l7
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 1))) = b(d)
	*I(p.Add(a, v(u(c))+176)) = d
	*I(p.Add(a, v(u(c))+172)) = l9
	*I(p.Add(a, v(u(c))+168)) = d
	*I(p.Add(a, v(u(c))+164)) = 9767320
	*I(p.Add(a, u(c))) = 9778520
	k = *I(p.Add(a, v(u(c))+100))
	*I(p.Add(a, v(u(c))+100)) = k&-2305 | 2048
	return c
}
func Fn11631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, j, k, l, c, n, g, h, d i
	e = 1
	f = Fn12006(m, l0, l1, 0, e, e, 246)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	if f != 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
		c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 1))))
		n = 12
		*B(p.Add(a, v(u(l0))+98)) = b(n)
		*J(p.Add(a, v(u(l0))+48)) = 4294967301
		*I(p.Add(a, v(u(l0))+44)) = 15078284
		g = 1
		*B(p.Add(a, v(u(l0))+105)) = b(g)
		*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6328, 1))) = b(g)
		h = 6
		if u(c) < u(h) {
			d = c
		} else {
			d = h
		}
		*B(p.Add(a, v(u(l0))+104)) = b(d)
		*I(p.Add(a, v(u(l0))+80)) = d + base.B2i32(c != 0) + 19
	}
	return f
}
func Fn11644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, b, g, h, j, k, l, n, c, o, q, r, s, t i
	_, _, _, _ = d, h, k, s
	d = Fn28764(m, l2, 1475796, 8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 14770912, 4)))
	g = Fn9478(m, b)
	a = m.M
	h = Fn28764(m, l2, b, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn28764(m, l2, 1518618, 6)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 220, 4)))
	m.T0[q].(func(*base.Module, i, i, i, i))(m, c, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9813(m, l2, 41)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return
	}
a:
	return
}
func Fn11729(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, b, d, h, e, j, k, l, n, o, q, r, f, s i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if g == 0 {
		goto a
	}
	c = 0
	b = c
	d = c
c:
	h = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h+b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 116, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if l != 1 {
		goto b
	}
	o = *I(p.Add(a, v(u(l0))+116))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+b)), 0, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 98, 1))))
	if 2 <= u((r+-11)&255) {
		goto b
	}
	return 1
a:
	return 0
b:
	f = d + 1
	s = *I(p.Add(a, v(u(l0))+128))
	if u(f) < u(s) {
		b = b + 4
		d = f
		goto c
	}
	goto a
d:
	return 0
}
func Fn12006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var f, j, g, e, c, k, l, h, d, n, o, a i
	f = 0
	if u(l3) <= u(l2) {
		a = f
		goto a
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if u(j) <= u(l2) {
		a = f
		goto a
	}
	g = 2
	e = l2 << (uint(g) % 32)
	c = l4 + l2
b:
	k = *I(p.Add(b, v(u(l0))+116))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(k+e)), 0, 4)))
	h = 0
	d = Fn9863(m, l, l1, l5, h, h)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if d != 0 {
		a = d
		goto a
	}
	if u(l3) <= u(c) {
		a = d
		goto a
	}
	o = *I(p.Add(b, v(u(l0))+128))
	if base.B2i32(u(o) <= u(c)) == 0 {
		e = e + l4<<(uint(g)%32)
		c = c + l4
		goto b
	}
	a = d
a:
	return a
c:
	return 0
}
func Fn12066(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, g, a, h, j, k, e, l, n, f i
	_ = l
	d = 0
	g = m.G0
	a = g - 64
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4))) = d
	*I(p.Add(c, v(u(a))+16)) = 9
	*B(p.Add(c, v(u(a))+20)) = b(d)
	*J(p.Add(c, v(u(a))+8)) = 1
	*I(p.Add(c, v(u(a))+24)) = a + 28
	h = Fn12067(m, l0, a+8)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if k != 0 {
		f = d
		goto b
	}
	e = 0
	l = Fn28812(m, 30, h, e, e, l1)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = l1
b:
	m.G0 = a + 64
	return f
a:
	return 0
}
func Fn12116(m *base.Module, l0 int32) float64 {
	a := m.M
	var h, c, j, k, l, n, o, e, q i
	var f, r, g d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 128, 4)))
	f = m.T0[k].(func(*base.Module, i) d)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+116))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	if e != 0 {
		g = d(0)
		goto a
	}
	if base.F64_le(f, d(0)) == 0 {
		goto c
	}
	Fn12027(m, l0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return d(0)
	}
b:
	return d(0)
a:
	return g
c:
	r = Fn9283(m, f)
	a = m.M
	g = r
	goto a
}
func Fn12118(m *base.Module, l0 int32) float64 {
	a := m.M
	var h, c, j, k, l, n, o, e, q i
	var f, r, g d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 128, 4)))
	f = m.T0[k].(func(*base.Module, i) d)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+116))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	if e != 0 {
		g = d(0)
		goto a
	}
	if base.F64_le(f, d(0)) == 0 {
		goto c
	}
	Fn12027(m, l0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return d(0)
	}
b:
	return d(0)
a:
	return g
c:
	r = Fn11974(m, f)
	a = m.M
	g = r
	goto a
}
func Fn12119(m *base.Module, l0 int32) float64 {
	a := m.M
	var L, t, N, O, P, Q, R, w, S, x, k, l, y i
	var c, z, A, f, n, o, C, D, E, q, r, g, F, G, h, H d
	var e, J, K, s j
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 128, 4)))
	c = m.T0[O].(func(*base.Module, i) d)(m, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	Q = *I(p.Add(a, v(u(l0))+116))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(w)
	if w != 0 {
		H = d(0)
		goto c
	}
	if base.F64_le(c, d(0)) == 0 {
		goto f
	}
	Fn12027(m, l0)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		return d(0)
	}
e:
	return d(0)
c:
	return H
f:
	e = base.I64_reinterpret_f64(c)
	if 4503599627370495 < e {
		goto g
	}
	if base.F64_ne(c, d(0)) != 0 {
		goto h
	}
	h = base.F64_div(d(-1), base.F64_mul(c, c))
a:
	H = h
	goto c
d:
	h = G
	goto a
b:
	y = l + 614242
	z = base.F64_convert_i32_s(k + i(u(y)>>20))
	A = base.F64_mul(z, d(0.30102999566361177))
	f = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(y&1048575+1072079006)<<32|s&4294967295), d(-1))
	n = base.F64_mul(f, base.F64_mul(f, d(0.5)))
	o = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(f, n)) & -4294967296)
	C = d(0.4342944818781689)
	D = base.F64_mul(o, C)
	E = base.F64_add(A, D)
	q = base.F64_div(f, base.F64_add(f, d(2)))
	r = base.F64_mul(q, q)
	g = base.F64_mul(r, r)
	F = base.F64_add(base.F64_mul(q, base.F64_add(n, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.15313837699209373)), d(0.22222198432149784))), d(0.3999999999940942))), base.F64_mul(r, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.14798198605116586)), d(0.1818357216161805))), d(0.2857142874366239))), d(0.6666666666666735)))))), base.F64_sub(base.F64_sub(f, o), n))
	G = base.F64_add(E, base.F64_add(base.F64_add(D, base.F64_sub(A, E)), base.F64_add(base.F64_mul(F, C), base.F64_add(base.F64_mul(z, d(3.694239077158931e-13)), base.F64_mul(base.F64_add(F, o), d(2.5082946711645275e-11))))))
	goto d
i:
	K = base.I64_reinterpret_f64(base.F64_mul(c, d(1.8014398509481984e+16)))
	s = K
	k = -1077
	l = base.I32_wrap_i64(j(v(K) >> 32))
	goto b
g:
	if 9218868437227405311 < v(e) {
		G = c
		goto d
	}
	x = -1023
	J = j(v(e) >> 32)
	if J == 1072693248 {
		goto j
	}
	s = e
	k = x
	l = base.I32_wrap_i64(J)
	goto b
h:
	if -1 < e {
		goto i
	}
	h = base.F64_div(base.F64_sub(c, c), d(0))
	goto a
j:
	if base.I32_wrap_i64(e) != 0 {
		s = e
		k = x
		l = 1072693248
		goto b
	}
	h = d(0)
	goto a
}
func Fn12123(m *base.Module, l0 int32) float64 {
	g := m.M
	var D, q, E, F, G, H, J, K, r, k, L i
	var e, s, f, t, c, w, x, y, a, o, l, z, A, h, C d
	var n j
	D = *I(p.Add(g, base.MemoryEA(m, v(u(l0)), 116, 4)))
	q = *I(p.Add(g, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = *I(p.Add(g, base.MemoryEA(m, v(u(q)), 0, 4)))
	F = *I(p.Add(g, base.MemoryEA(m, v(u(E)), 128, 4)))
	e = m.T0[F].(func(*base.Module, i) d)(m, q)
	g = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	H = *I(p.Add(g, v(u(l0))+116))
	J = *I(p.Add(g, base.MemoryEA(m, v(u(H)), 0, 4)))
	K = i(*B(p.Add(g, base.MemoryEA(m, v(u(J)), 106, 1))))
	if K != 0 {
		goto d
	}
	r = base.F64_gt(base.F64_abs(e), d(1))
	*B(p.Add(g, v(u(l0))+106)) = b(r)
	if r != 0 {
		C = d(0)
		goto e
	}
	n = base.I64_reinterpret_f64(e)
	k = base.I32_wrap_i64(j(v(n)>>32)) & 2147483647
	if u(k) < 1072693248 {
		goto f
	}
	if k+-1072693248|base.I32_wrap_i64(n) != 0 {
		goto g
	}
	if -1 < n {
		goto h
	}
	s = d(3.141592653589793)
i:
	h = s
a:
	C = h
e:
	return C
c:
	return d(0)
d:
	L = 1
	*B(p.Add(g, v(u(l0))+106)) = b(L)
	return d(0)
f:
	if 1071644671 < u(k) {
		goto j
	}
	if u(k) < 1012924417 {
		A = d(1.5707963267948966)
		goto b
	}
	f = base.F64_mul(e, e)
	h = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(e, base.F64_div(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), e), d(1.5707963267948966))
	goto a
g:
	h = base.F64_div(d(0), base.F64_sub(e, e))
	goto a
h:
	s = d(0)
	goto i
b:
	h = A
	goto a
j:
	if !(-1 < n) {
		t = d(1)
		c = base.F64_mul(base.F64_add(e, t), d(0.5))
		w = base.F64_sqrt(c)
		x = base.F64_sub(d(1.5707963267948966), base.F64_add(w, base.F64_add(base.F64_mul(w, base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), t))), d(-6.123233995736766e-17))))
		h = base.F64_add(x, x)
		goto a
	}
	y = d(1)
	a = base.F64_mul(base.F64_sub(y, e), d(0.5))
	o = base.F64_sqrt(a)
	l = base.F64_reinterpret_i64(base.I64_reinterpret_f64(o) & -4294967296)
	z = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), y)), o), base.F64_div(base.F64_sub(a, base.F64_mul(l, l)), base.F64_add(o, l))), l)
	A = base.F64_add(z, z)
	goto b
}
func Fn12124(m *base.Module, l0 int32) float64 {
	f := m.M
	var D, q, E, F, G, H, J, K, r, h, L i
	var c, e, s, a, t, g, w, x, k, y, n, z, A, l, C d
	var o j
	D = *I(p.Add(f, base.MemoryEA(m, v(u(l0)), 116, 4)))
	q = *I(p.Add(f, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = *I(p.Add(f, base.MemoryEA(m, v(u(q)), 0, 4)))
	F = *I(p.Add(f, base.MemoryEA(m, v(u(E)), 128, 4)))
	c = m.T0[F].(func(*base.Module, i) d)(m, q)
	f = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	H = *I(p.Add(f, v(u(l0))+116))
	J = *I(p.Add(f, base.MemoryEA(m, v(u(H)), 0, 4)))
	K = i(*B(p.Add(f, base.MemoryEA(m, v(u(J)), 106, 1))))
	if K != 0 {
		goto d
	}
	r = base.F64_gt(base.F64_abs(c), d(1))
	*B(p.Add(f, v(u(l0))+106)) = b(r)
	if r != 0 {
		C = d(0)
		goto e
	}
	o = base.I64_reinterpret_f64(c)
	h = base.I32_wrap_i64(j(v(o)>>32)) & 2147483647
	if u(h) < 1072693248 {
		goto f
	}
	if h+-1072693248|base.I32_wrap_i64(o) != 0 {
		goto g
	}
	l = base.F64_add(base.F64_mul(c, d(1.5707963267948966)), d(7.52316384526264e-37))
a:
	C = l
e:
	return C
c:
	return d(0)
d:
	L = 1
	*B(p.Add(f, v(u(l0))+106)) = b(L)
	return d(0)
f:
	if 1071644671 < u(h) {
		goto h
	}
	if u(h+-1048576) < 1044381696 {
		A = c
		goto b
	}
	e = base.F64_mul(c, c)
	l = base.F64_add(base.F64_mul(c, base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), c)
	goto a
g:
	l = base.F64_div(d(0), base.F64_sub(c, c))
	goto a
b:
	l = A
	goto a
h:
	s = d(1)
	a = base.F64_mul(base.F64_sub(s, base.F64_abs(c)), d(0.5))
	t = base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), s))
	g = base.F64_sqrt(a)
	if u(h) < 1072640819 {
		goto i
	}
	w = base.F64_add(base.F64_mul(g, t), g)
	n = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(w, w), d(-6.123233995736766e-17)))
j:
	if o < 0 {
		goto k
	}
	z = n
l:
	A = z
	goto b
i:
	x = d(0.7853981633974483)
	k = base.F64_reinterpret_i64(base.I64_reinterpret_f64(g) & -4294967296)
	y = base.F64_div(base.F64_sub(a, base.F64_mul(k, k)), base.F64_add(g, k))
	n = base.F64_add(base.F64_sub(base.F64_sub(x, base.F64_add(k, k)), base.F64_sub(base.F64_mul(base.F64_add(g, g), t), base.F64_sub(d(6.123233995736766e-17), base.F64_add(y, y)))), x)
	goto j
k:
	z = base.F64_neg(n)
	goto l
}
func Fn12235(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, d, h, e, l, n i
	var o j
	f = m.G0
	g = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g+384)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 9228, 1))))
	h = 1
	*B(p.Add(a, v(u(c))+v(k[14]))) = b(h)
	e = Fn12218(m, l0+160, l1, l0+24)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		n = i(m.ExcTag)
		o = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = f
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 9228, 1))) = b(d)
		{
			m.ExcTag = u(n)
			m.ExcVals[0] = v(o)
			m.ExcPending = 1
		}
		return 0
	}
	*B(p.Add(a, v(u(c))+v(k[14]))) = b(d)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(base.B2i32(e == 0))
	return e
}
func Fn12963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, d, g, e, h i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = f & 2147483647
	if u(c) <= u(l2) {
		e = *I(p.Add(a, v(u(l0))+4))
		Fn12958(m, l0, c+-1, l2-c+1, e, 0, e, l2, l1)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return 0
		}
		return l0
	}
	*I(p.Add(a, v(u(l0))+4)) = l2
	d = *I(p.Add(a, u(l0)))
	if l2 == 0 {
	} else {
		if l2 == 0 {
		} else {
			base.MemoryCopy(m, d, l1, l2)
		}
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+l2)), 0, 1))) = b(g)
	return l0
}
func Fn13001(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, C, D, E, F, n, o, c, d, e, G, h, q, r, s i
	var H, J, t i
	var f, w, K, x, g, k, L, l, y, N j
	_ = H
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 132, 4)))
	f = m.T0[A].(func(*base.Module, i) j)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if D != 0 {
		t = 0
		goto b
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	if E != 1 {
		goto c
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(F)
	g = f
d:
	if base.B2i32(g == 0) == 0 {
		goto e
	}
	c = 1
f:
	*I(p.Add(a, v(u(l1))+4)) = 0
	d = *I(p.Add(a, v(u(l1))+8))
	if c < d {
		goto g
	}
	e = d
h:
	*I(p.Add(a, u(l1))) = e * 9
	if d == 0 {
		goto i
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	l = g
	h = e<<2 + G + -4
	q = e
j:
	y = base.I64_div_u_s(l, j(1000000000))
	N = y*3294967296 + l
	*U(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = u(N)
	r = q + -1
	if r != 0 {
		l = y
		h = h + -4
		q = r
		goto j
	}
i:
	if d < c {
		goto k
	}
	s = 0
l:
	H = Fn28811(m, l1, 30, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = l1
b:
	return t
a:
	return 0
c:
	w = 63
	K = j(v(f) >> (uint(w) % 64))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(K)
	x = f >> (uint(w) % 64)
	g = f ^ x - x
	goto d
e:
	n = 0
	k = g
m:
	o = n + 1
	L = base.I64_div_u_s(k, j(1000000000))
	if 999999999 < v(k) {
		n = o
		k = L
		goto m
	}
	c = o
	goto f
g:
	e = c
	goto h
k:
	s = 2
	goto l
}
func Fn13210(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, s, f, t, e, w, g, x, l, y, n, z, o, A, q, C i
	var c, r, D j
	d = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	s = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	f = 15060140
	*I(p.Add(a, v(u(l0))+44)) = f
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = f
	*I(p.Add(a, v(u(l0))+28)) = d
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	t = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(t)
	*H(p.Add(a, v(u(l0))+96)) = h(d)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	w = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if w&4096 != 0 {
		g = e
	} else {
		g = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = g
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = r
	x = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(x+384)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = y
	*I(p.Add(a, v(u(l))+8)) = l0
	n = 6
	*B(p.Add(a, v(u(l0))+98)) = b(n)
	*I(p.Add(a, u(l0))) = 9949400
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = 0
	*I(p.Add(a, v(u(l0))+48)) = n
	*I(p.Add(a, v(u(l0))+44)) = 15060140
	z = 257
	*H(p.Add(a, v(u(l0))+105)) = h(z)
	*I(p.Add(a, v(u(l0))+80)) = 0
	o = 1
	*B(p.Add(a, v(u(l0))+103)) = b(o)
	A = *I(p.Add(a, k[15]))
	if A&4096 != 0 {
		q = o
	} else {
		q = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = q
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(l0))+56)) = D
	C = 1
	*B(p.Add(a, v(u(l0))+64)) = b(C)
	return l0
}
func Fn13216(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, d, g, j, h, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4))) = l1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*B(p.Add(a, v(u(l0))+98)) = b(c)
	e = c + -14
	f = e & 255
	if 5 < u(f) {
		goto a
	}
	if i(base.Ui32(i(57))>>(uint(f)%32))&1 != 0 {
		goto b
	}
a:
	d = c & 255
	if u(d) < 17 {
		goto c
	}
	g = d + -226
d:
	h = g
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2+i(k[16]))), 0, 4)))
	*I(p.Add(a, v(u(l0))+256)) = l
	return
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e&255<<2)), 9950832, 4)))
	h = j
	goto e
c:
	g = d
	goto d
}
func Fn13250(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, d, h, j, k, b, l, e, n, o, q i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 103, 1))))
	if f != 1 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if c == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	if g == 0 {
		goto a
	}
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if d != 0 {
		e = d
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 4)))
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 2))))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(j+k<<2)), 0, 4)))
	*I(p.Add(a, v(u(l0))+160)) = b
	*I(p.Add(a, v(u(l0))+156)) = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	*I(p.Add(a, v(u(l0))+120)) = l
	e = b
c:
	n = *I(p.Add(a, v(u(l0))+136))
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, v(u(l0))+136)) = q
a:
	return
}
func Fn13263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, j, k i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if e == l3 {
		b = d
	} else {
		*I(p.Add(a, v(u(l0))+44)) = l3
		b = e
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if f == l3 {
		c = d
	} else {
		*I(p.Add(a, v(u(l1))+44)) = l3
		c = f
	}
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 4)))
	j = m.T0[h].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	if b == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+44)) = b
	}
	if c == 0 {
	} else {
		*I(p.Add(a, v(u(l1))+44)) = c
	}
	return j
}
func Fn13331(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, g, c, h, j, f, k i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != l0 {
	} else {
		*I(p.Add(a, u(l1))) = 0
	}
	if d != 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
		if u(e) < 2 {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
			c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
			h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 1))))
			if h != 0 {
			} else {
				j = *I(p.Add(a, v(u(c))+92))
				f = j + -1
				*I(p.Add(a, v(u(c))+92)) = f
				if f != 0 {
					*I(p.Add(a, u(l1))) = l0
				} else {
					k = 1
					*B(p.Add(a, v(u(c))+96)) = b(k)
				}
			}
		} else {
			*I(p.Add(a, u(l1))) = l0
			*I(p.Add(a, v(u(l0))+92)) = e + -1
		}
	}
	return 0
}
func Fn13392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, f, g, h, j, k, c, l, n, o, q, r, s i
	_, _, _ = d, o, r
	d = Fn28764(m, l2, 1476241, 8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if b == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 220, 4)))
	m.T0[g].(func(*base.Module, i, i, i, i))(m, b, l1, l2, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	r = Fn9813(m, l2, 41)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
c:
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 184, 4)))
	c = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9478(m, c)
	a = m.M
	o = Fn28764(m, l2, c, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13399(m *base.Module, l0 int32) float64 {
	a := m.M
	var f, g, h, k, l, n, o, q i
	var c, b d
	var e j
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))))
	if f != 0 {
		goto c
	}
	c = d(0)
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 672, 4)))
	k = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	if k == 0 {
		b = c
		goto a
	}
	n = i(*B(p.Add(a, v(u(l0))+106)))
	if n&1 == 0 {
		goto b
	}
	b = c
a:
	return b
b:
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	q = i(*B(p.Add(a, v(u(l0))+107)))
	if q != 1 {
		goto e
	}
	return base.F64_convert_i64_u(e)
c:
	o = i(*B(p.Add(a, v(u(l0))+106)))
	if o != 0 {
		b = d(0)
		goto a
	}
	goto b
d:
	return d(0)
e:
	b = base.F64_convert_i64_s(e)
	goto a
}
func Fn13416(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r i
	_ = k
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))))
	if b != 0 {
		goto d
	}
	c = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 672, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	g = i(*B(p.Add(a, v(u(l0))+106)))
	if g&255 == 0 {
		goto c
	}
a:
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+384)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8964, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 72, 4)))
	return base.B2i32(r == 3)
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	k = Fn28886(m, l1, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
d:
	h = i(*B(p.Add(a, v(u(l0))+106)))
	if h != 0 {
		goto a
	}
	goto c
b:
	return 0
}
func Fn13779(m *base.Module, l0 int32) {
	a := m.M
	var e, b, h, j, k, l, n, c, o, q, f, r, g, s, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e == 0 {
		goto a
	}
	b = e
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = 0
	c = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	f = 2
	r = *I(p.Add(a, v(u(c))+36))
	g = n + r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(o+q<<(uint(f)%32)+i(u(g)>>6)&67108860)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s+g&255<<(uint(f)%32))), 0, 4)))
	*I(p.Add(a, u(l0))) = d
	if d != 0 {
		b = d
		goto b
	}
a:
	return
c:
	return
}
func Fn13780(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, h, j, d, b, k, e, l, n, o, q, r i
	_ = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	d = *I(p.Add(a, u(l0)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if b != 0 {
		goto c
	}
	*I(p.Add(a, u(l0))) = 0
	return l0
a:
	return l0
b:
	return 0
c:
	*I(p.Add(a, u(l0))) = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = k + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if u(o) <= u(e) {
		goto a
	}
	Fn13779(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn14644(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, c, b, l, g, n, h, o, q, d, e, f i
	var r, s j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if r == base.I64_extend_i32_u(c) {
		f = -1
		goto a
	}
	*I(p.Add(a, v(u(l0))+16)) = c + 1
	b = *I(p.Add(a, v(u(l0))+8))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l+c<<2)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 1))))
	if n != 0 {
		goto b
	}
	h = b + 68
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn14631(m, b, l0+24, g+o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if e == d {
		f = d
		goto a
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(e))) = s + 1
	f = d
a:
	return f
b:
	h = g
	goto c
d:
	return 0
}
func Fn14650(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, c, b, l, g, n, h, o, q, d, e, f i
	var r, s j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if r == base.I64_extend_i32_u(c) {
		f = -1
		goto a
	}
	*I(p.Add(a, v(u(l0))+16)) = c + 1
	b = *I(p.Add(a, v(u(l0))+8))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l+c<<2)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 1))))
	if n != 0 {
		goto b
	}
	h = b + 68
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn14638(m, b, l0+24, g+o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if e == d {
		f = d
		goto a
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(e))) = s + 1
	f = d
a:
	return f
b:
	h = g
	goto c
d:
	return 0
}
func Fn14751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, n, e, o, q, r, f, g, h, s, t, w, x, k, b i
	var l j
	c = 1
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 8)))
	if l&-11613642442753 != 0 {
		b = c
		goto a
	}
	d = *I(p.Add(a, u(l2)))
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 2))))
	if n&928 != 0 {
		b = c
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 324, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 4)))
	if q != r {
		b = c
		goto a
	}
	f = 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if l&16384 == 0 {
		goto b
	}
	h = 2
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 424, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i) i)(m, g, d, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	if w != 0 {
		goto e
	}
	k = 7
f:
	b = k
a:
	return b
b:
	h = f
	goto c
d:
	return 0
e:
	k = f
	goto f
}
func Fn15016(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, d, c, e, g, h, j, k, l i
	_ = k
	f = m.G0
	b = f - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0+l1<<3)), 0, 4)))
	if d == 0 {
		goto a
	}
	c = d
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = j
	*I(p.Add(a, v(u(b))+8)) = c
	*I(p.Add(a, v(u(b))+4)) = l1
	k = Fn15015(m, h, b+12, b+4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if e != 0 {
		c = e
		goto b
	}
a:
	m.G0 = b + 16
	return
c:
	return
}
func Fn15092(m *base.Module, l0 int32) {
	a := m.M
	var d, c, f, b, j, k, l, n, o, q, r, s, t, g, w, e i
	var h, x i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if c == f {
			e = c
			h = d
		} else {
			b = f + -40
			for {
				j = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
				if -1 < j {
				} else {
					k = *I(p.Add(a, v(u(b))+24))
					l = *I(p.Add(a, v(u(b))+32))
					Fn9018(m, k, l&2147483647)
					a = m.M
				}
				n = i(*S(p.Add(a, v(u(b))+23)))
				if -1 < n {
				} else {
					o = *I(p.Add(a, v(u(b))+12))
					q = *I(p.Add(a, v(u(b))+20))
					Fn9018(m, o, q&2147483647)
					a = m.M
				}
				r = i(*S(p.Add(a, v(u(b))+11)))
				if -1 < r {
				} else {
					s = *I(p.Add(a, u(b)))
					t = *I(p.Add(a, v(u(b))+8))
					Fn9018(m, s, t&2147483647)
					a = m.M
				}
				if c != b {
					b = b + -40
					continue
				}
				break
				break
			}
			g = *I(p.Add(a, u(l0)))
			w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
			e = w
			h = g
		}
		*I(p.Add(a, v(u(d))+4)) = c
		x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
		Fn9018(m, e, x-e)
		a = m.M
	}
	return
}
func Fn15204(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, d, g, h, k, l, c, n, o, q, r, s, t, w, x i
	var y, z, A, C, D, E, F, G, H, J, K, L, N i
	var O j
	e = l2
	f = m.G0
	d = f - 48
	m.G0 = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn15205(m, d+8, g, l1, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	c = Fn15512(m, d+8, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))) = b(e)
	Fn15253(m, l, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	D = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < D {
		goto c
	}
	E = *I(p.Add(a, v(u(c))+24))
	F = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, E, F&2147483647)
	a = m.M
c:
	G = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < G {
		goto d
	}
	H = *I(p.Add(a, v(u(c))+12))
	J = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, H, J&2147483647)
	a = m.M
d:
	K = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < K {
		goto e
	}
	L = *I(p.Add(a, u(c)))
	N = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
e:
	m.G0 = d + 48
	return
a:
	return
b:
	q = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < r {
		goto f
	}
	s = *I(p.Add(a, v(u(c))+24))
	t = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, s, t&2147483647)
	a = m.M
f:
	w = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < w {
		goto g
	}
	x = *I(p.Add(a, v(u(c))+12))
	y = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, x, y&2147483647)
	a = m.M
g:
	z = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < z {
		goto h
	}
	A = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, A, C&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto a
}
func Fn15288(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, f, b, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H i
	var J j
	d = m.G0
	c = d - 48
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 196, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 820, 4)))
	b = Fn15509(m, c+12, l1+100, e, l1+564, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn15270(m, b, l0+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < z {
		goto c
	}
	A = *I(p.Add(a, v(u(b))+24))
	B = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, A, B&2147483647)
	a = m.M
c:
	C = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < C {
		goto d
	}
	D = *I(p.Add(a, v(u(b))+12))
	E = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, D, E&2147483647)
	a = m.M
d:
	F = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < F {
		goto e
	}
	G = *I(p.Add(a, u(b)))
	H = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
e:
	m.G0 = c + 48
	return h
b:
	l = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < n {
		goto f
	}
	o = *I(p.Add(a, v(u(b))+24))
	q = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, o, q&2147483647)
	a = m.M
f:
	r = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < r {
		goto g
	}
	s = *I(p.Add(a, v(u(b))+12))
	t = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, s, t&2147483647)
	a = m.M
g:
	w = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < w {
		goto h
	}
	x = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn15351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, z, c, y, e, b, f, d, R, l, T, A, U, n, V, B i
	var W, g, X, h, C, D, E, o, F, G, Y, q, Z, H, aa, r i
	var ab, J, ac, j, ad, k, K, L, N, s, O, P, Q, t, w i
	_, _, _, _ = T, V, Z, ab
	x = l0 + 4
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if z != 0 {
		goto e
	}
	t = x
	w = x
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = t
	return w
e:
	c = l2 + 24
	e = x
	f = z
	y = e
	b = f
b:
	d = b + 40
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	T = base.B2i32(l < 0)
	if l < 0 {
		goto f
	}
	A = c
g:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	V = base.B2i32(n < 0)
	if n < 0 {
		goto h
	}
	B = d
i:
	W = *I(p.Add(a, v(u(d))+4))
	if n < 0 {
		goto j
	}
	g = n
k:
	X = *I(p.Add(a, v(u(c))+4))
	if l < 0 {
		goto l
	}
	h = l
m:
	if u(g) < u(h) {
		goto n
	}
	C = h
o:
	D = Fn9463(m, A, B, C)
	a = m.M
	if D != 0 {
		o = D
		goto c
	}
	if h == g {
		o = 0
		goto c
	}
	if u(h) < u(g) {
		goto p
	}
	E = 1
q:
	o = E
c:
	F = 0
	if -1 < base.I32_extend8_s(base.B2i32(F < o)-base.B2i32(o < F)) {
		goto r
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if G != 0 {
		e = b
		f = G
		y = e
		b = f
		goto b
	}
	t = b
	w = b
	goto a
s:
	t = b
	w = P
	goto a
r:
	Y = *I(p.Add(a, u(d)))
	q = i(*S(p.Add(a, v(u(d))+11)))
	Z = base.B2i32(q < 0)
	if q < 0 {
		goto t
	}
	H = d
u:
	aa = *I(p.Add(a, u(c)))
	r = i(*S(p.Add(a, v(u(c))+11)))
	ab = base.B2i32(r < 0)
	if r < 0 {
		goto v
	}
	J = c
w:
	ac = *I(p.Add(a, v(u(c))+4))
	if r < 0 {
		goto x
	}
	j = r
y:
	ad = *I(p.Add(a, v(u(d))+4))
	if q < 0 {
		goto z
	}
	k = q
A:
	if u(j) < u(k) {
		goto B
	}
	K = k
C:
	L = Fn9463(m, H, J, K)
	a = m.M
	if L != 0 {
		s = L
		goto d
	}
	if k == j {
		s = 0
		goto d
	}
	if u(k) < u(j) {
		goto D
	}
	N = 1
E:
	s = N
d:
	O = 0
	if -1 < base.I32_extend8_s(base.B2i32(O < s)-base.B2i32(s < O)) {
		t = b
		w = y
		goto a
	}
	P = b + 4
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if Q != 0 {
		e = P
		f = Q
		y = e
		b = f
		goto b
	}
	goto s
f:
	A = R
	goto g
h:
	B = U
	goto i
j:
	g = W
	goto k
l:
	h = X
	goto m
n:
	C = g
	goto o
p:
	E = -1
	goto q
t:
	H = Y
	goto u
v:
	J = aa
	goto w
x:
	j = ac
	goto y
z:
	k = ad
	goto A
B:
	K = j
	goto C
D:
	N = -1
	goto E
}
func Fn15639(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, g, d, h, j, k, e, f i
	_ = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if l1 == c {
		goto a
	}
	g = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	if l1 == g {
		goto b
	}
	h = Fn28756(m, l0+80, l1, l2, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	return
a:
	return
b:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 1))))
	if k != 1 {
		goto d
	}
	e = 0
	*I(p.Add(a, v(u(l0))+92)) = e
	*B(p.Add(a, v(u(l0))+96)) = b(e)
	Fn9058(m, c)
	a = m.M
d:
	f = 0
	*B(p.Add(a, v(u(l0))+96)) = b(f)
	*I(p.Add(a, v(u(l0))+92)) = f
	*J(p.Add(a, v(u(l0))+80)) = 0
	*I(p.Add(a, v(u(l0))+88)) = d
	goto a
c:
	return
}
func Fn15695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var e, c, b, f, d, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F i
	var G j
	e = m.G0
	c = e - 48
	m.G0 = c
	b = Fn15512(m, c+12, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = Fn15694(m, l0, l1, b, l3, l4, l5, l6, l7, l8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < x {
		goto c
	}
	y = *I(p.Add(a, v(u(b))+24))
	z = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, y, z&2147483647)
	a = m.M
c:
	A = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < A {
		goto d
	}
	B = *I(p.Add(a, v(u(b))+12))
	C = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, B, C&2147483647)
	a = m.M
d:
	D = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < D {
		goto e
	}
	E = *I(p.Add(a, u(b)))
	F = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9968876
	m.G0 = c + 48
	return d
b:
	h = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < k {
		goto f
	}
	l = *I(p.Add(a, v(u(b))+24))
	n = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, l, n&2147483647)
	a = m.M
f:
	o = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < o {
		goto g
	}
	q = *I(p.Add(a, v(u(b))+12))
	r = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, q, r&2147483647)
	a = m.M
g:
	s = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < s {
		goto h
	}
	t = *I(p.Add(a, u(b)))
	w = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, t, w&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn15845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, f, g, h, e i
	var k, l, n j
	c = 0
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = n
	d = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, v(u(l0))+16)) = d
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))) = b(f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = h
	e = 18399584
	*I(p.Add(a, v(u(l1))+4)) = e
	*I(p.Add(a, v(u(l1))+12)) = d
	*I(p.Add(a, v(u(l1))+24)) = c
	*I(p.Add(a, u(l1))) = c
	*I(p.Add(a, v(u(l1))+8)) = e
	return l0
}
func Fn15847(m *base.Module, l0 int32) {
	a := m.M
	var f, x, n, c, y, d, z, b, A, o, q, B, e, g, h, r i
	var s, t, j, l, w, C, D, E i
	_, _ = z, D
	f = 0
	x = m.G0
	n = x - 16
	m.G0 = n
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17822324, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	z = base.B2i32(d < f)
	if d < f {
		b = y
	} else {
		b = c + 8
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if d < f {
		o = A
	} else {
		o = d
	}
	q = b + o*60
	if q == b {
		w = b
	} else {
		B = base.I32_div_s(q-b, i(60))
		e = b
		g = B
		for {
			h = i(u(g) >> 1)
			r = 60
			s = e + h*r
			t = Fn15884(m, e, l0, s)
			a = m.M
			if t != 0 {
				j = e
			} else {
				j = s + r
			}
			if t != 0 {
				l = h
			} else {
				l = g + (h ^ -1)
			}
			if l != 0 {
				e = j
				g = l
				continue
			}
			break
			break
		}
		w = j
	}
	C = *I(p.Add(a, k[17]))
	D = Fn15849(m, C, w, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		return
	}
	m.G0 = n + 16
	return
}
func Fn16025(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, g, h, j, l, n, e, o, q, r, s, b i
	if u(l1) < 4 {
		goto c
	}
	f = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	d = l0 + l1 + -4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	j = m.T0[h].(func(*base.Module, i, i, i) i)(m, c, d, 323447)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if j == 0 {
		b = f
		goto b
	}
	n = 0
	e = *I(p.Add(a, k[18]))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i) i)(m, e, d, 357425)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		b = n
		goto b
	}
c:
	b = 1
b:
	return b
a:
	return 0
}
func Fn16133(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, e, c, j, k, l, d, f, n, o, q, r, s, g i
	_, _ = j, r
	h = m.G0
	b = h - 256
	m.G0 = b
	e = 255
	if u(l1) < u(e) {
		goto b
	}
	c = e
c:
	j = Fn4485(m, b, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn7952(m, l0, c+1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if l1 == 0 {
		goto d
	}
	d = b
	f = c
e:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	o = Fn16131(m, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn7960(m, l0, 1, o)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = f + -1
	if g != 0 {
		d = d + 1
		f = g
		goto e
	}
d:
	m.G0 = b + 256
	return
b:
	c = l1
	goto c
a:
	return
}
func Fn16386(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, g, h, o, j, b, q, e, k, l, r, f, n i
	c = 0
	d = l0
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if g == 0 {
		goto c
	}
	h = c + 1
	if h != 16 {
		c = h
		d = d + 4
		goto b
	}
d:
	return base.B2i32(g != 0)
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	j = l0 + o<<2
	b = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if b == 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if q != 0 {
		goto a
	}
	e = 0
	*I(p.Add(a, v(u(b))+24)) = e
	k = 18399584
	*I(p.Add(a, v(u(b))+8)) = k
	*I(p.Add(a, v(u(b))+4)) = k
	l = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = e
	r = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, v(u(b))+12)) = r
	if l == e {
		goto e
	}
	f = l
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9058(m, f)
	a = m.M
	if n != 0 {
		f = n
		goto f
	}
e:
	*I(p.Add(a, u(j))) = 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4))) = c
	*I(p.Add(a, u(d))) = l1
	*I(p.Add(a, v(u(l0))+64)) = c
	goto d
}
func Fn16950(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, j, k, l, c, d, n, o, q, r, s, t, w i
	var x i
	_, _ = k, w
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 776, 4)))
	m.T0[f].(func(*base.Module, i))(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 780, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if d == 0 {
		goto c
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	q = n & (o ^ -1)
	*B(p.Add(a, u(d))) = b(q)
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	w = Fn11014(m, c, t)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return
	}
a:
	return
c:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if r != 1 {
		goto b
	}
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(s)
	goto b
}
func Fn16962(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, h, j, k, l, n, e, o, d, f, q, r, s, t i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4)))
	if c == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn16963(m, g)
	a = m.M
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn16963(m, h)
	a = m.M
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < j {
		goto b
	}
	k = *I(p.Add(a, v(u(c))+16))
	l = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, k, l&2147483647)
	a = m.M
b:
	Fn9018(m, c, 32)
	a = m.M
a:
	n = i(*B(p.Add(a, v(u(l0))+276)))
	if n != 1 {
		goto c
	}
	e = 0
	*I(p.Add(a, v(u(l0))+272)) = e
	*B(p.Add(a, v(u(l0))+276)) = b(e)
	o = *I(p.Add(a, v(u(l0))+260))
	Fn9058(m, o)
	a = m.M
	*J(p.Add(a, v(u(l0))+260)) = 0
c:
	d = *I(p.Add(a, v(u(l0))+256))
	f = 0
	*I(p.Add(a, v(u(l0))+256)) = f
	if d == f {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	Fn15689(m, d+8, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
d:
	s = Fn16938(m, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return s
	}
e:
	return 0
}
func Fn17211(m *base.Module, l0 int32) {
	a := m.M
	var d, c, f, g, h, j, e, k i
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10008424
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	*I(p.Add(a, v(u(l0))+220)) = d
	if c == d {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	m.T0[g].(func(*base.Module, i))(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	*I(p.Add(a, u(l0))) = 9948048
	j = i(*B(p.Add(a, v(u(l0))+40)))
	if j != 1 {
		goto c
	}
	e = 0
	*I(p.Add(a, v(u(l0))+36)) = e
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	k = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, k)
	a = m.M
	*J(p.Add(a, v(u(l0))+24)) = 0
c:
	return
b:
	return
}
func Fn17275(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g, h, j, k i
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 == c {
		goto a
	}
	if u(l1) <= u(c) {
		goto c
	}
	e = Fn17570(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+8))
	if l1 == g {
		goto a
	}
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	h = Fn17571(m, l0, b+8)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+8))
	if l1 != k {
		goto d
	}
a:
	m.G0 = b + 16
	return
c:
	*I(p.Add(a, v(u(l0))+8)) = l1
	goto a
b:
	return
}
func Fn17621(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var k, c, l, n, b, d, e, f i
	var g j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	c = *I(p.Add(a, v(u(l0))+44))
	if 23 < k-c {
		b = c
		goto a
	}
	Fn17616(m, l0+32, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+44))
	b = n
a:
	*I(p.Add(a, v(u(l0))+44)) = b + 24
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = g
	*J(p.Add(a, u(b))) = l1
	if v(l1) < 2147483648 {
		goto c
	}
	d = 470
d:
	if -1 < l1 {
		goto e
	}
	e = 278
f:
	if v(l1) < 4294967296 {
		goto g
	}
	f = e
h:
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 22, 2))) = h(f)
	return 1
b:
	return 0
c:
	d = 502
	goto d
e:
	e = 406
	goto f
g:
	f = d
	goto h
}
func Fn17887(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, e, d, n, f, c, g, o, h i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	l = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(j+k<<3)), 4, 4))) = l
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	d = *I(p.Add(a, v(u(l0))+24))
	if e == d {
	} else {
		n = *I(p.Add(a, v(u(l1))+16))
		f = *I(p.Add(a, v(u(l1))+12))
		c = d*12 + n + -12
		g = e - d
		for {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = f
			o = 0
			*B(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 1))) = b(o)
			*I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4))) = f
			h = g + -1
			if h != 0 {
				c = c + 12
				g = h
				continue
			}
			break
			break
		}
	}
	return
}
func Fn17965(m *base.Module, l0 int32, l1 float64, l2 int32) {
	b := m.M
	var d, a, e, f, g, k, l, n, o i
	var c, q j
	_, _ = k, n
	d = m.G0
	a = d - 32
	m.G0 = a
	c = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = c
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = c
	*D(p.Add(b, v(u(a))+8)) = l1
	e = 534
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 30, 2))) = h(e)
	Fn17963(m, l0, 1, a+8, l2, 0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	n = Fn17561(m, a+8)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.G0 = a + 32
	return
b:
	g = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	k = Fn17561(m, a+8)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
a:
	return
}
func Fn18089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, d, e, k j
	var f, b, c, g, l, n, o, q, r, s, t, w i
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	if h == 0 {
		goto a
	}
	f = 0
	d = 0
	b = f
	c = f
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, u(l2)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i) i)(m, g, n, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	w = *I(p.Add(a, v(u(l2))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(t+(c+w)<<2)), 0, 4))) = r
	e = d + 1
	k = *J(p.Add(a, v(u(l2))+16))
	if v(e) < v(k) {
		d = e
		b = b + 4
		c = c + 1
		goto b
	}
a:
	return
c:
	return
}
func Fn18153(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, t, b, w, c, j, x, y, z, k, d, e, f, l, n, o i
	var q, r, g, s i
	h = 0
	t = m.G0
	b = Fn9478(m, l1)
	a = m.M
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if c < h {
		goto c
	}
	j = c
d:
	if b != j {
		s = h
		goto a
	}
	if b != -1 {
		goto e
	}
	Fn15192(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return s
c:
	j = w
	goto d
e:
	z = *I(p.Add(a, u(l0)))
	if c < 0 {
		goto g
	}
	k = l0
h:
	d = 0
	if b == d {
		g = d
		goto b
	}
	e = k
	f = l1
	l = b
i:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if n != o {
		goto j
	}
	q = 1
	r = l + -1
	if r != 0 {
		e = e + q
		f = f + q
		l = r
		goto i
	}
	g = d
b:
	s = base.B2i32(g == 0)
	goto a
f:
	m.ExcPending = 0
	m.G0 = t
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	return 0
g:
	k = z
	goto h
j:
	g = n - o
	goto b
}
func Fn18160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, h, d, j, k, l i
	e = 1
	c = Fn12006(m, l0, l1, 0, e, e, 8)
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
	d = h << 10
	*I(p.Add(a, v(u(l0))+80)) = d
	if 65535 < u(d) {
		goto c
	}
	j = 15
	*B(p.Add(a, v(u(l0))+98)) = b(j)
	return c
a:
	return c
b:
	return 0
c:
	if !(16777215 < u(d)) {
		k = 250
		*B(p.Add(a, v(u(l0))+98)) = b(k)
		return c
	}
	l = 251
	*B(p.Add(a, v(u(l0))+98)) = b(l)
	goto a
}
func Fn18164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, w, x, e, f, d, j, g, y, l, z, n, o, A, C i
	var q, D, E, r, F, h, s i
	t = m.G0
	c = t - 16
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 52, 4)))
	e = 1301
	f = 0
	d = -40
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[19]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[20]))), 0, 4)))
	if e < g {
		goto a
	}
	if j+g <= e {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	l = 2
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+(e-g)<<(uint(l)%32)+f<<(uint(l)%32))), 0, 4)))
	o = z
c:
	A = *I(p.Add(a, v(u(l1))+1504))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = A
	*I(p.Add(a, u(c))) = l2
	Fn25222(m, l1, 1, 1301, o, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(q)
	if q != 0 {
		s = 0
		goto e
	}
	D = *I(p.Add(a, v(u(l0))+44))
	E = i(*B(p.Add(a, v(u(l0))+40)))
	if E != 1 {
		goto f
	}
	r = 0
	*I(p.Add(a, v(u(l0))+36)) = r
	*B(p.Add(a, v(u(l0))+40)) = b(r)
	F = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, F)
	a = m.M
f:
	h = 0
	*B(p.Add(a, v(u(l0))+40)) = b(h)
	*I(p.Add(a, v(u(l0))+36)) = h
	*I(p.Add(a, v(u(l0))+28)) = h
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = D
	s = l0 + 24
e:
	m.G0 = c + 16
	return s
g:
	o = 433701
	goto c
a:
	n = d + 4
	if n != 0 {
		f = j + f
		d = n
		goto b
	}
	goto g
d:
	return 0
}
func Fn18456(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, g, c, h, j, k, e, l, n i
	f = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(f)
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(l0))+44)) = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	c = g << 6
	*I(p.Add(a, v(u(l0))+80)) = c
	if 65535 < u(c) {
		if 16777215 < u(c) {
			k = 251
			*B(p.Add(a, v(u(l0))+98)) = b(k)
		} else {
			j = 250
			*B(p.Add(a, v(u(l0))+98)) = b(j)
		}
	} else {
		h = 15
		*B(p.Add(a, v(u(l0))+98)) = b(h)
	}
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(e)
	l = Fn12006(m, l0, l1, e, -1, 1, 15)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	return l
}
func Fn18812(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var j, q, r, s, c d
	var k, l, e, f, g, n, o, b, h i
	j = d(0)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if k == 0 {
		c = j
	} else {
		q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		l = *I(p.Add(a, v(u(l0))+76))
		e = l
		f = k
		for {
			g = i(u(f) >> 1)
			n = e + g<<4
			r = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
			o = base.F64_lt(r, q)
			if o != 0 {
				b = n + 16
			} else {
				b = e
			}
			if o != 0 {
				h = f + (g ^ -1)
			} else {
				h = g
			}
			if h != 0 {
				e = b
				f = h
				continue
			}
			break
			break
		}
		if b == l {
			c = j
		} else {
			s = *D(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 8)))
			c = s
		}
	}
	return c
}
func Fn18842(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var n, s, c d
	var o, q, e, f, g, r, t, b, h i
	var k, l j
	_ = t
	n = d(0)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if o == 0 {
		c = n
	} else {
		k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		q = *I(p.Add(a, v(u(l0))+76))
		e = q
		f = o
		for {
			g = i(u(f) >> 1)
			r = e + g<<4
			l = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
			t = base.B2i32(v(l) < v(k))
			if v(l) < v(k) {
				b = r + 16
			} else {
				b = e
			}
			if v(l) < v(k) {
				h = f + (g ^ -1)
			} else {
				h = g
			}
			if h != 0 {
				e = b
				f = h
				continue
			}
			break
			break
		}
		if b == q {
			c = n
		} else {
			s = *D(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 8)))
			c = s
		}
	}
	return c
}
func Fn18856(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var n, s, c d
	var o, q, e, f, g, r, t, b, h i
	var k, l j
	_ = t
	n = d(0)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if o == 0 {
		c = n
	} else {
		k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		q = *I(p.Add(a, v(u(l0))+76))
		e = q
		f = o
		for {
			g = i(u(f) >> 1)
			r = e + g<<4
			l = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
			t = base.B2i32(l < k)
			if l < k {
				b = r + 16
			} else {
				b = e
			}
			if l < k {
				h = f + (g ^ -1)
			} else {
				h = g
			}
			if h != 0 {
				e = b
				f = h
				continue
			}
			break
			break
		}
		if b == q {
			c = n
		} else {
			s = *D(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 8)))
			c = s
		}
	}
	return c
}
func Fn18887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, C, R, D, h, S, ak, q, r, al, am, an, T, U, V, j i
	var k, W, X, E, ao, d, ap, s, b, F, G, aq, e, ar, t, H i
	var c, J, f, Y, as, K, g, Z, at, w, L, au, aa, ab, l, ac i
	var n, ad, x, y, z, o, av, ae, af, aw, N, ag, ax, ah, ai, O i
	var P, Q, aj i
	if l1 == l0 {
		aj = l0
		goto f
	}
	A = l0
	C = (l1 - l0) >> 6
g:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	D = i(u(C) >> 1)
	h = A + D<<6
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if R != S {
		goto h
	}
	ak = *I(p.Add(a, v(u(h))+4))
	q = 8
	r = 9
	al = base.I32_div_s(ak+q, r)
	am = *I(p.Add(a, v(u(l2))+4))
	an = base.I32_div_s(am+q, r)
	T = *I(p.Add(a, u(h)))
	U = base.I32_div_s(T+q, r)
	V = 2
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	W = *I(p.Add(a, u(l2)))
	X = base.I32_div_s(W+q, r)
	E = k + X<<(uint(V)%32)
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if ao != 0 {
		b = k
		F = X
		goto i
	}
	if W < 1 {
		s = k
		goto b
	}
	d = k + 4
j:
	if u(E) <= u(d) {
		s = d
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if ap == 0 {
		d = d + 4
		goto j
	}
	s = d
b:
	b = s
	F = (E - s) >> 2
i:
	G = j + U<<(uint(V)%32)
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if aq != 0 {
		H = U
		c = j
		goto k
	}
	if T < 1 {
		t = j
		goto c
	}
	e = j + 4
l:
	if u(G) <= u(e) {
		t = e
		goto c
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if ar == 0 {
		e = e + 4
		goto l
	}
	t = e
c:
	H = (G - t) >> 2
	c = t
k:
	if H <= F {
		goto m
	}
	N = 1
d:
	ag = N
n:
	ax = i(*B(p.Add(a, v(u(l2))+12)))
	if ax == ag {
		goto o
	}
	ah = -1
p:
	ai = ah
q:
	O = i(u(ai) >> 31)
r:
	if O != 0 {
		goto s
	}
	P = h + 64
t:
	if O != 0 {
		goto u
	}
	Q = C + (D ^ -1)
v:
	if Q != 0 {
		A = P
		C = Q
		goto g
	}
	aj = P
f:
	return aj
h:
	O = base.B2i32(u(S) < u(R))
	goto r
m:
	if H != F {
		goto e
	}
	J = an<<2 + -4
w:
	f = E + J
	Y = base.B2i32(u(f) < u(b))
	if u(f) < u(b) {
		goto x
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if as == 0 {
		J = J + -4
		goto w
	}
x:
	K = al<<2 + -4
y:
	g = G + K
	Z = base.B2i32(u(g) < u(c))
	if u(g) < u(c) {
		goto z
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if at == 0 {
		K = K + -4
		goto y
	}
z:
	if u(b) <= u(f) {
		goto A
	}
	x = b
	y = c
	z = Y
	o = Z
a:
	if z != 0 {
		goto B
	}
	if o != 0 {
		goto e
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ae = x
	af = av
C:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	N = base.B2i32(aw < af)
	goto d
e:
	ag = 0
	goto n
B:
	if o != 0 {
		goto D
	}
	N = 1
	goto d
A:
	if u(g) < u(c) {
		x = b
		y = c
		z = Y
		o = Z
		goto a
	}
	w = b
	L = c
E:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if au != aa {
		ae = w
		af = aa
		goto C
	}
	ab = 4
	l = L + ab
	ac = base.B2i32(u(g) < u(l))
	n = w + ab
	ad = base.B2i32(u(f) < u(n))
	if u(f) < u(n) {
		x = n
		y = l
		z = ad
		o = ac
		goto a
	}
	if u(l) <= u(g) {
		w = n
		L = l
		goto E
	}
	x = n
	y = l
	z = ad
	o = ac
	goto a
D:
	ai = 0
	goto q
o:
	ah = 1
	goto p
s:
	P = A
	goto t
u:
	Q = D
	goto v
}
func Fn18916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var K, d, l, q, j, f, c, g, r, n, o, s, L, N, O, t i
	var w, x, y, z, P, A, C, D, h, e, E, Q, R, k, S, F i
	var T, U, V, G, H i
	K = m.G0
	d = K - 16
	m.G0 = d
	l = l1 + 4
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if q != 0 {
		goto e
	}
	h = l
	e = l
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = h
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if E != 0 {
		G = E
		H = 0
		goto f
	}
	Fn18929(m, d, l1, l3, l4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto g
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	k = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = R
	*I(p.Add(a, u(e))) = k
	S = *I(p.Add(a, u(l1)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if F == 0 {
		goto h
	}
	*I(p.Add(a, u(l1))) = F
h:
	T = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, T, k)
	a = m.M
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = U + 1
	V = *I(p.Add(a, u(d)))
	G = V
	H = 1
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(H)
	*I(p.Add(a, u(l0))) = G
	m.G0 = d + 16
	return
e:
	f = l
	g = q
	j = f
	c = g
b:
	r = c + 16
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if n == o {
		goto i
	}
	if u(n) <= u(o) {
		t = n
		w = o
		goto c
	}
j:
	D = *I(p.Add(a, u(c)))
	if D != 0 {
		f = c
		g = D
		j = f
		c = g
		goto b
	}
	h = c
	e = c
	goto a
c:
	x = 255
	y = w & x
	z = t & x
	if y == z {
		goto k
	}
	if u(z) < u(y) {
		goto d
	}
	h = c
	e = j
	goto a
i:
	s = 0
	L = Fn52037(m, l2, r, s)
	a = m.M
	if L < s {
		goto j
	}
	N = i(*B(p.Add(a, v(u(l2))+12)))
	O = i(*B(p.Add(a, v(u(c))+28)))
	t = N
	w = O
	goto c
d:
	A = c + 4
	C = *I(p.Add(a, v(u(c))+4))
	if C != 0 {
		f = A
		g = C
		j = f
		c = g
		goto b
	}
	h = c
	e = A
	goto a
k:
	P = Fn52037(m, r, l2, 0)
	a = m.M
	if -1 < P {
		h = c
		e = j
		goto a
	}
	goto d
g:
	return
}
func Fn19013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var z, A, S, C, D, T, E, al, o, q, am, an, ao, U, V, W i
	var h, j, X, Y, F, ap, d, aq, r, b, G, H, ar, e, as, s i
	var J, c, K, f, Z, at, L, g, aa, au, t, N, av, ab, ac, k i
	var ad, l, ae, w, x, y, n, aw, af, ag, ax, O, ah, ay, ai, aj i
	var P, Q, R, ak i
	if l1 == l0 {
		ak = l0
		goto f
	}
	z = l0
	A = (l1 - l0) >> 7
g:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	C = i(u(A) >> 1)
	D = z + C<<7
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 68, 1))))
	if S != T {
		goto h
	}
	E = D + 56
	al = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	o = 8
	q = 9
	am = base.I32_div_s(al+o, q)
	an = *I(p.Add(a, v(u(l2))+4))
	ao = base.I32_div_s(an+o, q)
	U = *I(p.Add(a, u(E)))
	V = base.I32_div_s(U+o, q)
	W = 2
	h = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	X = *I(p.Add(a, u(l2)))
	Y = base.I32_div_s(X+o, q)
	F = j + Y<<(uint(W)%32)
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if ap != 0 {
		b = j
		G = Y
		goto i
	}
	if X < 1 {
		r = j
		goto b
	}
	d = j + 4
j:
	if u(F) <= u(d) {
		r = d
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if aq == 0 {
		d = d + 4
		goto j
	}
	r = d
b:
	b = r
	G = (F - r) >> 2
i:
	H = h + V<<(uint(W)%32)
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if ar != 0 {
		J = V
		c = h
		goto k
	}
	if U < 1 {
		s = h
		goto c
	}
	e = h + 4
l:
	if u(H) <= u(e) {
		s = e
		goto c
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if as == 0 {
		e = e + 4
		goto l
	}
	s = e
c:
	J = (H - s) >> 2
	c = s
k:
	if J <= G {
		goto m
	}
	O = 1
d:
	ah = O
n:
	ay = i(*B(p.Add(a, v(u(l2))+12)))
	if ay == ah {
		goto o
	}
	ai = -1
p:
	aj = ai
q:
	P = i(u(aj) >> 31)
r:
	if P != 0 {
		goto s
	}
	Q = D + 128
t:
	if P != 0 {
		goto u
	}
	R = A + (C ^ -1)
v:
	if R != 0 {
		z = Q
		A = R
		goto g
	}
	ak = Q
f:
	return ak
h:
	P = base.B2i32(u(T) < u(S))
	goto r
m:
	if J != G {
		goto e
	}
	K = ao<<2 + -4
w:
	f = F + K
	Z = base.B2i32(u(f) < u(b))
	if u(f) < u(b) {
		goto x
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if at == 0 {
		K = K + -4
		goto w
	}
x:
	L = am<<2 + -4
y:
	g = H + L
	aa = base.B2i32(u(g) < u(c))
	if u(g) < u(c) {
		goto z
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if au == 0 {
		L = L + -4
		goto y
	}
z:
	if u(b) <= u(f) {
		goto A
	}
	w = b
	x = c
	y = Z
	n = aa
a:
	if y != 0 {
		goto B
	}
	if n != 0 {
		goto e
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	af = w
	ag = aw
C:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	O = base.B2i32(ax < ag)
	goto d
e:
	ah = 0
	goto n
B:
	if n != 0 {
		goto D
	}
	O = 1
	goto d
A:
	if u(g) < u(c) {
		w = b
		x = c
		y = Z
		n = aa
		goto a
	}
	t = b
	N = c
E:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if av != ab {
		af = t
		ag = ab
		goto C
	}
	ac = 4
	k = N + ac
	ad = base.B2i32(u(g) < u(k))
	l = t + ac
	ae = base.B2i32(u(f) < u(l))
	if u(f) < u(l) {
		w = l
		x = k
		y = ae
		n = ad
		goto a
	}
	if u(k) <= u(g) {
		t = l
		N = k
		goto E
	}
	w = l
	x = k
	y = ae
	n = ad
	goto a
D:
	aj = 0
	goto q
o:
	ai = 1
	goto p
s:
	Q = z
	goto t
u:
	R = C
	goto v
}
func Fn19058(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var d, e, b, f, g, n, c, h, o, k, l i
	var q j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	b = e
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if g == 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(f))+4))
	c = n
	h = g << 2
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if l1 == o {
		goto e
	}
	k = h + -4
	if k == 0 {
		goto b
	}
	c = c + 4
	h = k
	goto d
a:
	return 0
b:
	l = b + 16
	if l != e+d<<4 {
		b = l
		goto c
	}
	goto a
e:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	return q
}
func Fn19066(m *base.Module, l0 int32) {
	a := m.M
	var e, b, h, j, k, l, n, c, o, q, f, r, g, s, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e == 0 {
		goto a
	}
	b = e
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = 0
	c = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	f = 2
	r = *I(p.Add(a, v(u(c))+36))
	g = n + r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(o+q<<(uint(f)%32)+i(u(g)>>6)&67108860)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s+g&255<<(uint(f)%32))), 0, 4)))
	*I(p.Add(a, u(l0))) = d
	if d != 0 {
		b = d
		goto b
	}
a:
	return
c:
	return
}
func Fn20230(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, j, d, e, f, k, c, g, l, h, n, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = j + -1
	*I(p.Add(a, u(b))) = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1032, 4)))
	f = *I(p.Add(a, v(u(b))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	c = *I(p.Add(a, u(f)))
	g = base.I32_div_s(k-c, i(24))
	if u(g) <= u(e) {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c+e*24)), 8, 4)))
	*I(p.Add(a, v(u(b))+1032)) = l
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+d<<2)), 8, 4)))
	if !(u(g) <= u(h)) {
		n = *I(p.Add(a, v(u(l0))+284))
		*I(p.Add(a, base.MemoryEA(m, v(u(c+h*24)), 20, 4))) = n
		return 0
	}
a:
	Fn20231(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn20343(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, d, h, j, k i
	c = Fn12006(m, l0, l1, 0, -1, 1, 5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if c != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 16043876
	f = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(f)
	g = *I(p.Add(a, base.MemoryEA(m, 88, 16043876, 4)))
	d = g * 11
	*I(p.Add(a, v(u(l0))+80)) = d
	if 65535 < u(d) {
		goto c
	}
	h = 15
	*B(p.Add(a, v(u(l0))+98)) = b(h)
	return c
a:
	return c
b:
	return 0
c:
	if !(16777215 < u(d)) {
		j = 250
		*B(p.Add(a, v(u(l0))+98)) = b(j)
		return c
	}
	k = 251
	*B(p.Add(a, v(u(l0))+98)) = b(k)
	goto a
}
func Fn20345(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, d, j, k, l i
	c = Fn12006(m, l0, l1, 0, -1, 1, 5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if c != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 16043876
	f = 287
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 2))) = h(f)
	g = *I(p.Add(a, base.MemoryEA(m, 88, 16043876, 4)))
	d = g * 11
	*I(p.Add(a, v(u(l0))+80)) = d
	if 65535 < u(d) {
		goto c
	}
	j = 15
	*B(p.Add(a, v(u(l0))+98)) = b(j)
	return c
a:
	return c
b:
	return 0
c:
	if !(16777215 < u(d)) {
		k = 250
		*B(p.Add(a, v(u(l0))+98)) = b(k)
		return c
	}
	l = 251
	*B(p.Add(a, v(u(l0))+98)) = b(l)
	goto a
}
func Fn20413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, c, j, l, d, n, o, q, r, s, t, e, k, w i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	if f == 0 {
		goto a
	}
	g = 0
	h = f
	c = g
	j = g
c:
	l = *I(p.Add(a, v(u(l0))+112))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l+c)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))))
	if n != 243 {
		e = h
		goto b
	}
	o = *I(p.Add(a, u(d)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i) i)(m, d, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	if r == 0 {
		goto e
	}
	return 1
a:
	w = 6
	*B(p.Add(a, v(u(l0))+98)) = b(w)
	return 0
b:
	k = j + 1
	if u(k) < u(e) {
		h = e
		c = c + 4
		j = k
		goto c
	}
	goto a
e:
	t = *I(p.Add(a, v(u(l0))+136))
	e = t
	goto b
d:
	return 0
}
func Fn20482(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var a, d, e, h, f, g, j i
	a = l2
	if 10 < u(a) {
		goto a
	}
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(a)
	f = l0
b:
	g = a + 1
	if g == 0 {
		goto c
	}
	base.MemoryCopy(m, f, l1, g)
c:
	return
d:
	Fn20479(m)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if 2147483640 <= u(a) {
		goto d
	}
	d = a | 7
	e = Fn9012(m, d+1)
	c = m.M
	h = m.ExcPending
	if h == 0 {
		*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4))) = d + -2147483647
		*I(p.Add(c, u(l0))) = e
		*I(p.Add(c, v(u(l0))+4)) = a
		f = e
		goto b
	}
e:
	return
}
func Fn20611(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var h, k, c, l, b, d, n, e, f, g i
	var o, q, r, s j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 524, 4)))
	if k == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
		if c == 0 {
		} else {
			l = *I(p.Add(a, v(u(l0))+8))
			b = l + 88
			d = c
			for {
				n = *I(p.Add(a, base.MemoryEA(m, v(u(b+-84)), 0, 4)))
				e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 524, 4)))
				if e == 0 {
				} else {
					f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 520, 4)))
					o = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 8)))
					q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8)))
					if o&q == 0 {
					} else {
						r = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
						s = *J(p.Add(a, v(u(f))+32))
						*J(p.Add(a, u(b))) = r | l2&(s^-1)
					}
				}
				g = d + -1
				if g != 0 {
					b = b + 136
					d = g
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn20755(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, g, h, j, e, k, l, n, o, q, r, s, t, w i
	var x, b i
	f = m.G0
	c = f - 16
	m.G0 = c
	d = 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = Fn16390(m, g, 20000, c+15)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		b = d
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	k = *I(p.Add(a, v(u(l1))+4))
	l = Fn26136(m, e, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		b = d
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	q = Fn10178(m, o, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		b = d
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+24))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = t
	w = Fn26139(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = base.B2i32(w == 0)
b:
	m.G0 = c + 16
	return b
a:
	return 0
}
func Fn20765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, j, k, d, l, n, o, q, r, s, t, w i
	var x, y, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	if e != f {
		goto d
	}
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
d:
	d = 1
	l = Fn20796(m, l0, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		c = d
		goto b
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = d
		goto b
	}
	t = Fn20700(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn20703(m, b, t)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
b:
	return c
a:
	return 0
}
func Fn20850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, j, k, d, l, n, o, q, r, s, t, w i
	var x, y, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	if e != f {
		goto d
	}
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
d:
	d = 1
	l = Fn20851(m, l0, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		c = d
		goto b
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = d
		goto b
	}
	t = Fn20700(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn20703(m, b, t)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
b:
	return c
a:
	return 0
}
func Fn21218(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, j, k, d, l, n, o, q, r, s, t, w i
	var x, y, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	if e != f {
		goto d
	}
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
d:
	d = 1
	l = Fn21219(m, l0, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		c = d
		goto b
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = d
		goto b
	}
	t = Fn20700(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn20703(m, b, t)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
b:
	return c
a:
	return 0
}
func Fn21322(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, j, k, d, l, n, o, q, r, s, t, w i
	var x, y, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	if e != f {
		goto d
	}
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
d:
	d = 1
	l = Fn21323(m, l0, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		c = d
		goto b
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = d
		goto b
	}
	t = Fn20700(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn20703(m, b, t)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
b:
	return c
a:
	return 0
}
func Fn22116(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, d, l, e, n, f, g, o, b, c, q, h, j i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	d = i(u(k+31)>>3) & 536870908
	if d == 0 {
	} else {
		l = *I(p.Add(a, v(u(l0))+132))
		base.MemoryFill(m, l, i(0), d)
	}
	e = Fn22115(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	if e != 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
		if u(g) < u(f) {
		} else {
			o = *I(p.Add(a, v(u(l0))+132))
			b = o
			c = f
			for {
				q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = q
				h = 4
				j = c + h
				if u(j) <= u(g) {
					b = b + h
					c = j
					continue
				}
				break
				break
			}
		}
	}
	return e
}
func Fn22589(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, e, k, b, l, n, c, o, f, g, q, h, r, s, t, d i
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if j != 1 {
		d = 0
		goto a
	}
	e = 0
	k = *I(p.Add(a, v(u(l0))+8))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 476, 4)))
	c = m.T0[n].(func(*base.Module, i, i) i)(m, b, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 260, 4))) = f
	if c != 0 {
		goto c
	}
	g = 2
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 288, 4))) = g
	if c == 0 {
		d = e
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+8))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 4)))
	m.T0[s].(func(*base.Module, i, i, i))(m, h, c, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	d = 1
a:
	return d
b:
	return 0
c:
	g = f
	goto d
}
func Fn22614(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g, h, j, k i
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 == c {
		goto a
	}
	if u(l1) <= u(c) {
		goto c
	}
	e = Fn22626(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+8))
	if l1 == g {
		goto a
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	h = Fn22627(m, l0, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+8))
	if l1 != k {
		goto d
	}
a:
	m.G0 = b + 16
	return
c:
	*I(p.Add(a, v(u(l0))+8)) = l1
	goto a
b:
	return
}
func Fn22651(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, n, b, f, o, q, r, s, t, c, w, x, d, g, h i
	var y, j i
	_ = x
	l = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
	if e == n {
		j = l
		goto a
	}
	b = e
	f = 0
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	s = i(*B(p.Add(a, u(b))))
	t = i(*B(p.Add(a, u(l1))))
	c = Fn22637(m, o, q, r, s, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if c != 0 {
		goto d
	}
	return b
a:
	return j
e:
	j = d
	goto a
d:
	x = base.B2i32(c < 0)
	if c < 0 {
		goto f
	}
	d = f
g:
	if c < 0 {
		goto h
	}
	g = 20
i:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 4)))
	y = *I(p.Add(a, k[21]))
	if h != y {
		b = h
		f = d
		goto b
	}
	goto e
c:
	return 0
f:
	d = b
	goto g
h:
	g = 24
	goto i
}
func Fn22900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, b, l, d, n, o, q, e, f, g, h i
	var r, s, t j
	k = m.G0
	c = k - 32
	m.G0 = c
	b = Fn22898(m, c+16, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = r
	s = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = s
	d = 0
	n = Fn22872(m, b, d, c, d, l0, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if g == 0 {
		goto c
	}
	Fn9058(m, g)
	a = m.M
c:
	h = *I(p.Add(a, u(b)))
	*J(p.Add(a, u(b))) = 0
	if h == 0 {
		goto d
	}
	Fn22866(m, b, h)
	a = m.M
d:
	m.G0 = c + 32
	return n
a:
	return 0
b:
	q = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if e == 0 {
		goto e
	}
	Fn9058(m, e)
	a = m.M
e:
	f = *I(p.Add(a, u(b)))
	*J(p.Add(a, u(b))) = 0
	if f == 0 {
		goto f
	}
	Fn22866(m, b, f)
	a = m.M
f:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn23240(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g, h, j, k i
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 == c {
		goto a
	}
	if u(l1) <= u(c) {
		goto c
	}
	e = Fn23206(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+8))
	if l1 == g {
		goto a
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	h = Fn23241(m, l0, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+8))
	if l1 != k {
		goto d
	}
a:
	m.G0 = b + 16
	return
c:
	*I(p.Add(a, v(u(l0))+8)) = l1
	goto a
b:
	return
}
func Fn23510(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, h, b, e, f j
	var g i
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	c = d | 2199023255552
	*J(p.Add(a, v(u(l0))+16)) = c
	g = *I(p.Add(a, v(u(l0))+8))
	if g == 0 {
		b = c
	} else {
		if d&8 != 0 {
			b = c
		} else {
			Fn9058(m, g+-9)
			a = m.M
			h = *J(p.Add(a, v(u(l0))+16))
			b = h
		}
	}
	*I(p.Add(a, v(u(l0))+8)) = l1
	e = 9
	if base.I32_wrap_i64(j(v(b)>>(uint(e)%64)))&1073741823 == l2 {
		f = b
	} else {
		f = b&-4947802324489 | base.I64_extend_i32_u(l2)<<(uint(e)%64)
	}
	*J(p.Add(a, v(u(l0))+16)) = f | 8
	return
}
func Fn23517(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, e, g, h, j, k, l, n, o, q, r, s, c i
	var t, w d
	f = m.G0
	b = f - 16
	m.G0 = b
	e = 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, l0, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		c = e
		goto b
	}
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 4)))
	o = m.T0[n].(func(*base.Module, i, i) i)(m, l0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		c = e
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = t
	s = *I(p.Add(a, v(u(l0))+8))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = w
	c = 0
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn23751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, d, e, n, f, g, c, o, q, r, s, h, t, w, j, k i
	l = m.G0
	d = l - 16
	m.G0 = d
	e = Fn23805(m, l1, d+12, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f != 0 {
		j = f
		k = 0
		goto b
	}
	g = 1
	c = Fn23806(m, l1+8, g, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*J(p.Add(a, u(c))) = 0
	*I(p.Add(a, v(u(c))+8)) = r
	*I(p.Add(a, u(e))) = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if h == 0 {
		goto c
	}
	*I(p.Add(a, u(l1))) = h
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn13373(m, t, c)
	a = m.M
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = w + 1
	j = c
	k = g
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(k)
	*I(p.Add(a, u(l0))) = j
	m.G0 = d + 16
	return
a:
	return
}
func Fn23913(m *base.Module, l0 int32) {
	a := m.M
	var d, j, e, f, g, b, k, h, l, n, c, o, q, r, s, t i
	var w, x, y i
	_, _ = r, w
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if d == 0 {
		goto c
	}
	j = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	g = e + f<<2
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	h = k + -1
	*I(p.Add(a, v(u(b))+44)) = h
	if h != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4)))
	if f == l {
		goto b
	}
	Fn16379(m, b)
	a = m.M
	*I(p.Add(a, u(g))) = 0
b:
	*I(p.Add(a, v(u(l0))+24)) = 0
c:
	Fn23914(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	if c == 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	t = *I(p.Add(a, v(u(l0))+4))
	if t == 0 {
		goto e
	}
	w = Fn28100(m, l0, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	Fn14756(m, l0)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		Fn9058(m, l0)
		a = m.M
		return
	}
a:
	return
}
func Fn23927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, f, c, g, d, h, j, k, e, l, n, o, q, r, s, t i
	_, _ = j, o
	b = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 320, 4)))
	if c == b {
		d = b
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	d = g
b:
	Fn23914(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn28100(m, l1, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l3 == 0 {
		goto c
	}
	e = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 212, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 4)))
	o = Fn23928(m, l0, d, l, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	if l2 == 0 {
		goto d
	}
	r = *I(p.Add(a, u(l1)))
	Fn28089(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14756(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn9058(m, l1)
	a = m.M
d:
	return
a:
	return
}
func Fn23933(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, e, c, h, t, J, d, j, f, w, x, K, L, N, k, l i
	var y, g, z, O, P, n, o, q, A, C, D, E, F, r, G, s i
	H = m.G0
	e = H - 400
	m.G0 = e
	c = 0
d:
	h = e + c
	if c == 192 {
		goto e
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(t)
	if t != 0 {
		c = c + 1
		goto d
	}
f:
	d = 0
	j = -10 - c
g:
	f = h + d
	if d == 192 {
		goto h
	}
	w = 1
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+w)), 0, 1))) = b(x)
	if x != 0 {
		d = d + w
		j = j + -1
		goto g
	}
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+2)), 0, 4))) = L
	N = *I(p.Add(a, v(u(l0))+1712))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+6)), 0, 4))) = N
	k = 0 - j
	l = 0
	y = *I(p.Add(a, v(u(l0))+52))
	if y == l {
		s = l
		goto a
	}
	g = y
j:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 192, 4)))
	if O != k {
		goto b
	}
	P = *I(p.Add(a, v(u(z))+188))
	n = 0
	if k == n {
		r = n
		goto c
	}
	o = P
	q = e
	A = k
k:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if C != D {
		goto l
	}
	E = 1
	F = A + -1
	if F != 0 {
		o = o + E
		q = q + E
		A = F
		goto k
	}
	r = n
c:
	if r != 0 {
		goto b
	}
	s = g
a:
	m.G0 = e + 400
	return s
e:
	J = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(J)
	goto f
h:
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f+1)), 0, 1))) = b(K)
	goto i
m:
	s = l
	goto a
b:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if G != 0 {
		g = G
		goto j
	}
	goto m
l:
	r = C - D
	goto c
}
func Fn23967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, r i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	if l3 != c {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if e == 1 {
		goto c
	}
b:
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	Fn23111(m, l1, l2, l4+348, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, u(l2)))
	k = *I(p.Add(a, v(u(l3))+20))
	Fn23243(m, l4, l1, l2+8, j, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 1428, 4)))
	*I(p.Add(a, v(u(l2))+48)) = n | o
	q = i(*B(p.Add(a, v(u(l4))+5)))
	if q&32 == 0 {
		goto d
	}
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 57, 1))) = b(r)
d:
	return 0
a:
	return 0
}
func Fn24153(m *base.Module, l0 int32) {
	a := m.M
	var g, d, h, c, l, n, e, f, o, q i
	var r j
	g = m.G0
	d = Fn9012(m, 672)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn24064(m, d, l0, 0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10283404
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5848, 4))) = c
		e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		f = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6232, 1))) = b(f)
		o = *I(p.Add(a, v(u(l0))+v(k[22])))
		*I(p.Add(a, base.MemoryEA(m, v(u(o)), 204, 4))) = f
		q = *I(p.Add(a, v(u(e))+1024))
		*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = 160
		return
	}
	n = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	Fn9018(m, d, 672)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn24297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, d, h, k, l, e i
	var n, f j
	c = Fn11999(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))) = b(d)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	h = 8
	*B(p.Add(a, v(u(c))+98)) = b(h)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = d
	*I(p.Add(a, u(c))) = 10006780
	k = i(*B(p.Add(a, v(u(c))+111)))
	l = k | 32
	*B(p.Add(a, v(u(c))+111)) = b(l)
	n = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	f = n * 21
	if base.I32_wrap_i64(j(v(f)>>32)) != 0 {
		e = -1
	} else {
		e = base.I32_wrap_i64(f)
	}
	*I(p.Add(a, v(u(c))+80)) = e
	return c
}
func Fn24333(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, q, c, g, k j
	var r, l, d, s, t, e, w, n, f, x i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = o
	r = 12
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(l0))+44)) = l
	d = 0
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = l
	*I(p.Add(a, v(u(l0))+28)) = d
	c = 0
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	s = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(s)
	t = 256
	*H(p.Add(a, v(u(l0))+96)) = h(t)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	w = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if w&4096 != 0 {
		n = e
	} else {
		n = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = n
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = g
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = k
	f = 1
	*I(p.Add(a, v(u(l0))+136)) = f
	*B(p.Add(a, v(u(l0))+132)) = b(f)
	*I(p.Add(a, v(u(l0))+128)) = f
	*I(p.Add(a, v(u(l0))+112)) = 0
	*I(p.Add(a, v(u(l0))+120)) = l2
	x = 8
	*B(p.Add(a, v(u(l0))+98)) = b(x)
	*I(p.Add(a, u(l0))) = 9785276
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = k
	return l0
}
func Fn24340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, r, g, d, s, t, e, w, k, f, l, x i
	var y, z, c, n, o j
	q = l4
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = y
	r = 12
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 8))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	g = 15060140
	*I(p.Add(a, v(u(l0))+44)) = g
	d = 0
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = g
	*I(p.Add(a, v(u(l0))+28)) = d
	c = 0
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	s = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(s)
	t = 256
	*H(p.Add(a, v(u(l0))+96)) = h(t)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	w = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if w&4096 != 0 {
		k = e
	} else {
		k = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = k
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = n
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = o
	f = 1
	*I(p.Add(a, v(u(l0))+136)) = f
	*B(p.Add(a, v(u(l0))+132)) = b(f)
	*I(p.Add(a, v(u(l0))+128)) = f
	l = 0
	*I(p.Add(a, v(u(l0))+112)) = l
	*I(p.Add(a, v(u(l0))+120)) = l2
	x = 12
	*B(p.Add(a, v(u(l0))+98)) = b(x)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 1))) = b(q)
	*I(p.Add(a, v(u(l0))+164)) = l3
	*I(p.Add(a, v(u(l0))+160)) = l
	*I(p.Add(a, u(l0))) = 9800160
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = o
	return l0
}
func Fn24343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*I(p.Add(a, v(u(l0))+128)) = d
	*I(p.Add(a, v(u(l0))+112)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = d
	*I(p.Add(a, v(u(l0))+120)) = l2
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*I(p.Add(a, u(l0))) = 9840824
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = k
	return l0
}
func Fn24889(m *base.Module, l0 int32, l1 float64, l2 int32) {
	b := m.M
	var d, a, e, f, g, k, l, n, o i
	var c, q j
	_, _ = k, n
	d = m.G0
	a = d - 32
	m.G0 = a
	c = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = c
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = c
	*D(p.Add(b, v(u(a))+8)) = l1
	e = 534
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 30, 2))) = h(e)
	Fn24887(m, l0, 1, a+8, l2, 0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	n = Fn17561(m, a+8)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.G0 = a + 32
	return
b:
	g = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	k = Fn17561(m, a+8)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
a:
	return
}
func Fn25405(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, c, g, h, j, k, l, d, n, e, o, q, r, s, t i
	_, _ = j, r
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 216, 4)))
	if b == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if f == 0 {
		d = b
		goto c
	}
	c = *I(p.Add(a, v(u(l1))+4))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 260, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, c, 38)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(l1))+216))
	d = l
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if n == 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l1))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 260, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, e, 39)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	Fn28170(m, l1, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return
	}
b:
	return
}
func Fn25532(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w, x, y i
	_, _ = f, x
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	f = Fn28764(m, l2, 1476154, 8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	Fn26873(m, l1, l2, n, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn28764(m, l2, 1554748, 2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn25575(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, d, e, j, k, f, l, g, n, b i
	c = 0
	h = m.G0
	d = h - 16
	m.G0 = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 24 {
		b = c
		goto a
	}
	if e == 102 {
		b = c
		goto a
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 1))))
	if j != 1 {
		b = c
		goto a
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if k&1 != 0 {
		b = c
		goto a
	}
	f = 1
	l = *I(p.Add(a, v(u(l0))+92))
	if l == f {
		goto b
	}
	g = 983370
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = g
	Fn52178(m, 6037, 0, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	b = f
a:
	m.G0 = d + 16
	return b
b:
	g = 381181
	goto c
d:
	return 0
}
func Fn25708(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, h, j, d, k, l, n, o, q, r, s, t, w, x, e i
	var f, c i
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g != 0 {
		c = b
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if h != 3 {
		c = b
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+12))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 116, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 2 {
		c = b
		goto a
	}
	q = *I(p.Add(a, u(d)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 672, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 8 {
		c = b
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+12))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	e = x
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 196, 4)))
	if f != 0 {
		e = f
		goto c
	}
	c = e
a:
	return c
b:
	return 0
}
func Fn25734(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, e, k, f, g, l, h, n, o, d i
	j = m.G0
	c = j - 16
	m.G0 = c
	e = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 932, 4)))
	if f == 0 {
		d = e
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
		if g == 0 {
			d = e
		} else {
			l = 0
			*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(l)
			*I(p.Add(a, v(u(c))+8)) = c + 15
			Fn25735(m, l1, c+8)
			a = m.M
			h = 1
			n = i(*B(p.Add(a, v(u(c))+15)))
			if n != h {
				d = h
			} else {
				o = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 400, 1))))
				d = base.B2i32(o&8 == 0)
			}
		}
	}
	m.G0 = c + 16
	return d
}
func Fn25908(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, n, r, c, o, s, t, w, x, y, z, A, d, q, B, C i
	var D, E i
	var e, f, F, G, H, K, g, L, h, N, O, P, Q, k, R, l j
	b = l0
	e = 0
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	switch n {
	case 0, 3:
		goto e
	case 1, 2:
		goto f
	case 4:
		goto g
	default:
	}
	if n != 101 {
		goto h
	}
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	c = r
	f = 0
i:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	switch o {
	case 0, 3:
		goto j
	case 1, 2:
		goto k
	case 4:
		goto l
	default:
	}
	if o != 101 {
		goto m
	}
j:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	F = Fn25908(m, s)
	a = m.M
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	c = t
	f = F | f
	goto i
a:
	return l | e
g:
	R = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	l = R
	goto a
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	A = *I(p.Add(a, v(u(b))+32))
	d = A
	h = 0
n:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	switch q {
	case 0, 3:
		goto o
	case 1, 2:
		goto p
	case 4:
		goto q
	default:
	}
	if q != 101 {
		goto r
	}
o:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	N = Fn25908(m, B)
	a = m.M
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	d = C
	h = N | h
	goto n
h:
	l = 0
	goto a
s:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	b = y
	e = g | f | e
	goto d
b:
	goto s
l:
	K = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	g = K
	goto b
k:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	x = *I(p.Add(a, v(u(c))+32))
	H = Fn25908(m, x)
	a = m.M
	g = G | H
	goto b
m:
	g = 0
	goto b
t:
	l = L | (k | h)
	goto a
c:
	goto t
q:
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	k = Q
	goto c
p:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	O = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 8)))
	E = *I(p.Add(a, v(u(d))+32))
	P = Fn25908(m, E)
	a = m.M
	k = O | P
	goto c
r:
	k = 0
	goto c
}
func Fn25916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, q, c, r, e, k, g, l, n, o, s, t, w, x, y i
	var f j
	_ = t
	d = Fn9798(m, 296)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	c = Fn10571(m, d, l0, l1)
	a = m.M
	r = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(r)
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(e)
	*B(p.Add(a, v(u(c))+104)) = b(e)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	k = 1
	*I(p.Add(a, v(u(c))+80)) = k
	*I(p.Add(a, u(c))) = 9758276
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(e)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = f
	*B(p.Add(a, v(u(c))+272)) = b(e)
	*I(p.Add(a, v(u(c))+268)) = e
	g = 15060140
	*I(p.Add(a, v(u(c))+264)) = g
	*J(p.Add(a, v(u(c))+256)) = f
	*B(p.Add(a, v(u(c))+252)) = b(e)
	*I(p.Add(a, v(u(c))+248)) = e
	*I(p.Add(a, v(u(c))+244)) = g
	*J(p.Add(a, v(u(c))+236)) = f
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = g
	*I(p.Add(a, v(u(c))+220)) = e
	*B(p.Add(a, v(u(c))+216)) = b(k)
	l = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = f
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = f
	*I(p.Add(a, v(u(c))+172)) = l + 4
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = n
	*I(p.Add(a, v(u(c))+136)) = n
	*I(p.Add(a, u(c))) = 9757524
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4)))
	s = i(*B(p.Add(a, v(u(d))+105)))
	t = Fn9831(m, d+168, d, o, o+4, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn12015(m, d)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 292, 4))) = l2
		y = 1
		*B(p.Add(a, v(u(d))+103)) = b(y)
		return d
	}
a:
	return 0
}
func Fn26136(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, j, k, l, n, d, o i
	_ = l
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	h = *I(p.Add(a, v(u(l0))+336))
	c = Fn28126(m, f, 1427790, g, h, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	if c == 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+336))
	l = Fn26137(m, k, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(l0))+340)) = d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 520, 4)))
	*I(p.Add(a, v(u(l0))+336)) = o
b:
	m.G0 = b + 16
	return base.B2i32(c == 0)
a:
	return 0
}
func Fn26195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, d, h, j, k, e, l, n, o, c i
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	d = m.T0[g].(func(*base.Module, i, i, i) i)(m, l0, b+12, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != 0 {
		c = d
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	k = *I(p.Add(a, v(u(l0))+56))
	e = m.T0[k].(func(*base.Module, i, i) i)(m, l0, b+8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	o = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = n*j + o
	c = 0
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn26208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, n, o, q, r, d, e, s, b, c, f, t, g, h i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	Fn26252(m, j, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+60))
	q = m.T0[o].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+76))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if e == 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+112))
	b = s
	c = d + 4
	f = e
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = t
	g = 4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if h != 0 {
		b = b + g
		c = c + g
		f = h
		goto c
	}
b:
	return q
a:
	return 0
}
func Fn26243(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, t, e, f, g, h, j, k, l, n, o, q, w, r i
	var s i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	c = 1
	if u(c) < u(b) {
		d = b
	} else {
		d = c
	}
	t = *I(p.Add(a, v(u(l0))+248))
	e = 0
	f = l0
	for {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(h)), 68, 4))) = l1
		if t == 0 {
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
			k = 1
			if u(k) < u(j) {
				l = j
			} else {
				l = k
			}
			n = h
			o = l
			for {
				q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
				w = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(w)), 68, 4))) = l1
				r = o + -1
				if r != 0 {
					n = q
					o = r
					continue
				}
				break
				break
			}
		}
		s = e + 1
		if s != d {
			e = s
			f = g
			continue
		}
		break
		break
	}
	return
}
func Fn26543(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, j, c, f, k, g, l, n, h, o i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	e = *I(p.Add(a, v(u(l0))+36))
	if d == e {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 364, 4)))
	c = j
	f = d - e
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if k == l1 {
		goto c
	}
	g = f + -1
	if g != 0 {
		c = c + 4
		f = g
		goto b
	}
a:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4)))
	*I(p.Add(a, v(u(l2))+92)) = l + 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	h = n + -1
	*I(p.Add(a, v(u(l1))+92)) = h
	if h != 0 {
		goto a
	}
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 1))) = b(o)
	return
c:
	*I(p.Add(a, u(c))) = l2
	goto a
}
func Fn26574(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, h, j, d, s, t, k, w, x, e, c, l, n, f, y, z i
	var o, A, B, g, q, r i
	if l1 != 0 {
		b = l1
	} else {
		b = l0 + 304
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if h == j {
	} else {
		d = h
		for {
			s = *I(p.Add(a, u(b)))
			t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
			k = 2
			w = *I(p.Add(a, base.MemoryEA(m, v(u(s+t<<(uint(k)%32)+i(u(d)>>6)&67108860)), 0, 4)))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(w+d&255<<(uint(k)%32))), 0, 4)))
			e = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 520, 4)))
			if e == 0 {
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4))) = 0
				if e != 0 {
					c = e
				} else {
					c = l0 + 304
				}
				l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
				n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
				if l == n {
				} else {
					f = l
					for {
						y = *I(p.Add(a, u(c)))
						z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
						o = 2
						A = *I(p.Add(a, base.MemoryEA(m, v(u(y+z<<(uint(o)%32)+i(u(f)>>6)&67108860)), 0, 4)))
						B = *I(p.Add(a, base.MemoryEA(m, v(u(A+f&255<<(uint(o)%32))), 0, 4)))
						g = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 520, 4)))
						if g == 0 {
						} else {
							*I(p.Add(a, base.MemoryEA(m, v(u(g)), 60, 4))) = 0
							Fn26574(m, l0, g)
							a = m.M
						}
						q = f + 1
						if n != q {
							f = q
							continue
						}
						break
						break
					}
				}
			}
			r = d + 1
			if j != r {
				d = r
				continue
			}
			break
			break
		}
	}
	return
}
func Fn26631(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, g, h, k, d, e, l, n, o i
	var q j
	_, _ = h, n
	f = m.G0
	c = f - 32
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == 0 {
		goto b
	}
	h = Fn28764(m, l2, 1533579, 6)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(d)
	*I(p.Add(a, v(u(c))+24)) = d
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+20)) = e
	q = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(c))+12)) = q
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = Fn44023(m, l, e, c+12, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
a:
	return
}
func Fn26720(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, h, c, n, k, d, o, q, r, s, t, w, e, l i
	var x j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	f = *I(p.Add(a, v(u(l0))+68))
	if u(f) <= u(b) {
		goto a
	}
	g = b
	h = f
	c = b << 2
c:
	n = *I(p.Add(a, v(u(l0))+16))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(n+c)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4)))
	if o != 4 {
		e = h
		goto b
	}
	q = *I(p.Add(a, v(u(d))+12))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 152, 8)))
	s = Fn26721(m, l0, k, r, x)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	if s == 0 {
		goto e
	}
	return 1
a:
	return 0
b:
	l = g + 1
	if u(l) < u(e) {
		g = l
		h = e
		c = c + 4
		goto c
	}
	goto a
e:
	w = *I(p.Add(a, v(u(l0))+68))
	e = w
	goto b
d:
	return 0
}
func Fn26885(m *base.Module) {
	a := m.M
	var h, l, c, f, d, e, g, n i
	var o j
	_ = n
	h = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	f = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 17906812, 1))) = b(f)
	d = *I(p.Add(a, k[23]))
	e = *I(p.Add(a, k[24]))
	if e == d {
		g = h
	} else {
		g = 62 - base.I32_clz((e-d)>>4)<<(uint(f)%32)
	}
	Fn26881(m, d, e, c+15, g, 1)
	a = m.M
	n = 0
	o = *J(p.Add(a, base.MemoryEA(m, 0, 17906816, 8)))
	*J(p.Add(a, k[25])) = o + 1
	m.G0 = c + 16
	return
}
func Fn26974(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, a, e, c, f, g, h i
	b = 0
	a = -40
a:
	e = *I(p.Add(d, base.MemoryEA(m, v(u(a+i(k[19]))), 0, 4)))
	c = *I(p.Add(d, base.MemoryEA(m, v(u(a+i(k[20]))), 0, 4)))
	if l0 < c {
		goto b
	}
	if l0 < e+c {
		goto c
	}
b:
	f = a + 4
	if f != 0 {
		b = e + b
		a = f
		goto a
	}
d:
	return 1081172
c:
	g = b + l0 - c
	if g < 0 {
		goto d
	}
	h = *I(p.Add(d, base.MemoryEA(m, v(u(g*24+i(k[26]))), 0, 4)))
	return h
}
func Fn26975(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, a, e, c, f, g, h, l, j i
	b = 0
	a = -40
a:
	e = *I(p.Add(d, base.MemoryEA(m, v(u(a+i(k[19]))), 0, 4)))
	c = *I(p.Add(d, base.MemoryEA(m, v(u(a+i(k[20]))), 0, 4)))
	if l0 < c {
		goto b
	}
	if l0 < e+c {
		goto c
	}
b:
	f = a + 4
	if f != 0 {
		b = e + b
		a = f
		goto a
	}
	return 0
c:
	g = 0
	h = b + l0 - c
	if h < g {
		j = g
		goto d
	}
	l = *I(p.Add(d, base.MemoryEA(m, v(u(h*24)), 14892680, 4)))
	j = l
d:
	return j
}
func Fn27105(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g, h, j i
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 == c {
		goto a
	}
	if u(l1) <= u(c) {
		goto c
	}
	e = Fn21308(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+8))
	if l1 == g {
		goto a
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	Fn27103(m, l0, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+8))
	if l1 != j {
		goto d
	}
a:
	m.G0 = b + 16
	return
c:
	*I(p.Add(a, v(u(l0))+8)) = l1
	goto a
b:
	return
}
func Fn27154(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g, h, j, k i
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 == c {
		goto a
	}
	if u(l1) <= u(c) {
		goto c
	}
	e = Fn21302(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+8))
	if l1 == g {
		goto a
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	h = Fn20923(m, l0, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+8))
	if l1 != k {
		goto d
	}
a:
	m.G0 = b + 16
	return
c:
	*I(p.Add(a, v(u(l0))+8)) = l1
	goto a
b:
	return
}
func Fn27180(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, g, l, e, f, h, n, o, q, j, r, k, b i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1684, 4)))
	if d == c {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if g == 0 {
		b = c
		goto a
	}
	l = *I(p.Add(a, v(u(d))+4))
	e = l
	f = g*28 + -28
b:
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 112, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 4)))
	j = m.T0[q].(func(*base.Module, i, i, i) i)(m, h, n, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	k = base.B2i32(j == 0)
	if j == 0 {
		b = k
		goto a
	}
	if f != 0 {
		e = e + 28
		f = f + -28
		goto b
	}
	b = k
a:
	return b
c:
	return 0
}
func Fn27202(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, d, h, j, e, k, l, n, c i
	f = m.G0
	b = f - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if g == 0 {
		goto c
	}
	d = 0
	Fn52178(m, 1192, d, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 1
b:
	m.G0 = b + 16
	return c
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5852, 4)))
	if j == 0 {
		goto d
	}
	e = 0
	Fn52178(m, 1223, e, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		c = 1
		goto b
	}
a:
	return 0
d:
	l = Fn27210(m, l0, b+8, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
	goto b
}
func Fn27269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, b, d, g, c, h, j, l, n i
	if l0 != 0 {
		b = l0
		goto a
	}
	e = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+384)), 0, 4)))
	b = f
a:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4316, 4))) = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4320, 4)))
	*I(p.Add(a, v(u(b))+v(k[27]))) = l1
	c = *I(p.Add(a, v(u(b))+v(k[28])))
	if c == d {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 108, 4)))
	l = m.T0[j].(func(*base.Module, i) i)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(3300), 4))), u(l))
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 6096, 4))) = 0
	return g
c:
	return 0
}
func Fn27629(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, a, f, c, g, h, j, k, d i
	e = m.G0
	a = e - 16
	m.G0 = a
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if 1 < u(f) {
		goto a
	}
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	Fn15659(m, a+14, c, 859068, 23)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 14, 1))))
	if h != 0 {
		goto a
	}
	Fn15659(m, a+12, c, 859149, 22)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = i(*B(p.Add(b, v(u(a))+12)))
	if k == 0 {
		d = 1
		goto c
	}
a:
	d = 0
c:
	m.G0 = a + 16
	return d
b:
	return 0
}
func Fn27674(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, f, g, h, c, j, l, n, o, d, q, r, s, t, w i
	if u(l2+-2) < 3 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4288, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 1 {
		goto c
	}
	c = *I(p.Add(a, v(u(l1))+v(k[28])))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	d = 0
	Fn52178(m, 3130, d, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 1
b:
	return 0
c:
	r = *I(p.Add(a, v(u(l1))+1544))
	s = Fn24124(m, l1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		w = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(w)), 5280, 4))) = r
		goto b
	}
a:
	return 0
}
func Fn27905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, c, g, h, k, l, n, d i
	var e j
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 6088, 4)))
	if c == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if g == 0 {
		goto a
	}
	d = c + 48
b:
	m.G0 = b + 16
	return d
a:
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = e
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 128, 4)))
	*J(p.Add(a, u(b))) = e
	l = m.T0[k].(func(*base.Module, i, i, i) i)(m, l0, l1, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto b
	}
	return 0
}
func Fn28105(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, G, c, o, q, H, h, J, d, e, j, r, s, t, w, x i
	var K, y, z, L, k, N, f, g, l, A, C, D, E, F, O, P i
	var Q i
	n = 0
	G = m.G0
	c = G - 1056
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = n
	o = c + 544
	q = 16
	H = m.G0
	h = H - q
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = c + q
	if l0 == n {
		x = o
	} else {
		J = *I(p.Add(a, v(u(h))+12))
		d = o
		e = l0
		j = J
		for {
			r = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(r)
			if r == 0 {
			} else {
				s = 1
				d = d + s
				e = e + s
				continue
			}
			t = j + 4
			*I(p.Add(a, v(u(h))+12)) = t
			w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
			if w != 0 {
				e = w
				j = t
				continue
			}
			break
			break
		}
		x = d
	}
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(K)
	y = 0
	*I(p.Add(a, v(u(c))+4)) = y
	*I(p.Add(a, u(c))) = l2
	z = c + 32
	L = m.G0
	k = L - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = c
	if l1 == y {
		F = z
	} else {
		N = *I(p.Add(a, v(u(k))+12))
		f = z
		g = l1
		l = N
		for {
			A = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(A)
			if A == 0 {
			} else {
				C = 1
				f = f + C
				g = g + C
				continue
			}
			D = l + 4
			*I(p.Add(a, v(u(k))+12)) = D
			E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
			if E != 0 {
				g = E
				l = D
				continue
			}
			break
			break
		}
		F = f
	}
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(O)
	P = Fn52219(m, c+544, c+32, 16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		return 0
	}
	m.G0 = c + 1056
	return P
}
func Fn28205(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, d, h, j, k, l, n, o, q, r, g i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		goto b
	}
	c = f
	d = e + 4
c:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 1))))
	if h&16 != 0 {
		goto d
	}
	j = *I(p.Add(a, u(c)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 376, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	if l == 0 {
		goto a
	}
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	if o == 0 {
		goto a
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 1))))
	if q&1 != 0 {
		goto a
	}
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 1))) = b(r)
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if g != 0 {
		c = g
		d = d + 4
		goto c
	}
b:
	return
e:
	return
}
func Fn28304(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, e, j, k, c i
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l0 + 7) & -8
	if u(h-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c == 0 {
		goto a
	}
	if l0 == 0 {
		goto a
	}
	base.MemoryFill(m, c, i(0), l0)
a:
	return c
b:
	j = Fn52150(m, b, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		c = j
		goto c
	}
	return 0
}
func Fn28307(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, e, j, k, c i
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+380)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1 + 7) & -8
	if u(h-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	base.MemoryCopy(m, c, l0, l1)
a:
	return c
b:
	j = Fn52150(m, b, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		c = j
		goto c
	}
	return 0
}
func Fn28310(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, c, h, j, d, k, l, e i
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4584, 4)))
	if g == 0 {
		goto c
	}
	c = 0
	Fn52178(m, 1422, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	e = 1
d:
	m.G0 = b + 16
	return e
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5844, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 204, 4)))
	if d != 0 {
		goto e
	}
	e = 0
	goto d
a:
	return 0
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d<<2)), 14841520, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = k
	Fn52178(m, 1399, 0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn28465(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, h, j, l, d, n, o, q, r, s, t i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	c = Fn45883(m, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	Fn45884(m, l1, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	Fn44975(m, h, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6588, 4)))
	*I(p.Add(a, v(u(l1))+v(k[29]))) = l & -21
	d = l1 + 776
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn15023(m, d, 0, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn15023(m, d, 1, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 38, 1))) = b(s)
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 216, 1))) = b(t)
b:
	return c
a:
	return 0
}
func Fn28510(m *base.Module) int32 {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18365932))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18365932)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn28505(m, 18365848)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 15953, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18365932)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return 18365848
a:
	return 0
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18365932)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn28558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var b, h, f, d, e, j, g, a i
	b = 1
	if l0 == 0 {
		a = b
	} else {
		if l1 == 0 {
			a = b
		} else {
			if l3 == 0 {
				a = b
			} else {
				h = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 2054, 1))))
				if h == 0 {
					a = b
				} else {
					f = l0 + 4
					d = Fn9478(m, f)
					c = m.M
					if u(l2) < u(d) {
						a = b
					} else {
						e = l0 + 1029
						j = Fn9478(m, e)
						c = m.M
						if u(l4) < u(j) {
							a = b
						} else {
							if d == 0 {
							} else {
								base.MemoryCopy(m, l1, f, d)
							}
							g = Fn9478(m, e)
							c = m.M
							if g == 0 {
							} else {
								base.MemoryCopy(m, l3, e, g)
							}
							a = 0
						}
					}
				}
			}
		}
	}
	return a
}
func Fn28591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, d, g, h, j, e, k, l, n, o, q, r, s, b i
	c = 1
	if l1 == 12 {
		b = c
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if f&1 == 0 {
		b = c
		goto a
	}
	d = 1
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18366144, 4)))
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g+l1<<2, i(48), 4)))))
	if h < d {
		b = d
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = l1 << 3
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 14841664, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j+k<<2)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 14841668, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i) i)(m, l, n, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	b = base.B2i32(r != 0)
a:
	return b
b:
	return 0
}
func Fn28634(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, c, b, d, j, k, e, l, n i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if f == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
		Fn9058(m, g)
		a = m.M
		h = *I(p.Add(a, v(u(l0))+68))
		if h == 0 {
		} else {
			c = 0
			b = c
			d = c
			for {
				j = *I(p.Add(a, v(u(l0))+72))
				k = *I(p.Add(a, base.MemoryEA(m, v(u(j+b)), 0, 4)))
				Fn9058(m, k)
				a = m.M
				e = d + 1
				l = *I(p.Add(a, v(u(l0))+68))
				if u(e) < u(l) {
					b = b + 4
					d = e
					continue
				}
				break
				break
			}
		}
		n = *I(p.Add(a, v(u(l0))+72))
		Fn9058(m, n)
		a = m.M
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+68)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+76)), 0, 4))) = 0
	return
}
func Fn28754(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	var d, a, e, f, b, g, h, c, j, k i
	d = m.G0
	a = d - 368
	m.G0 = a
	if u(l2) < 31 {
		goto b
	}
	e = Fn65639(m, l1, 1, 22, a+16, 0)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = e
c:
	j = Fn28755(m, l0, a+16, c, 15078284, l3, a+12)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.G0 = a + 368
	return j
b:
	b = 0
	g = Fn65636(m, l1, l2, b, a+16, b)
	h = m.ExcPending
	if h == 0 {
		c = g
		goto c
	}
a:
	return 0
}
func Fn28856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, d, l, q, n, e, o, f, c, g, r, D, s, E, t, w i
	var j, h, x, F, G, k, H, y, K, L, N, z, A i
	C = m.G0
	d = C - 16
	m.G0 = d
	l = l1 + 4
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if q != 0 {
		goto c
	}
	j = l
	h = l
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = j
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if x != 0 {
		z = x
		A = 0
		goto d
	}
	Fn28969(m, d, l1, l3, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	k = *I(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = G
	*I(p.Add(a, u(h))) = k
	H = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if y == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = y
f:
	K = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, K, k)
	a = m.M
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = L + 1
	N = *I(p.Add(a, u(d)))
	z = N
	A = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(A)
	*I(p.Add(a, u(l0))) = z
	m.G0 = d + 16
	return
c:
	e = l1
	f = l
	g = q
	n = e
	o = f
	c = g
b:
	r = c + 16
	D = Fn28863(m, n, l2, r)
	a = m.M
	if D == 0 {
		goto g
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if s != 0 {
		e = c
		f = c
		g = s
		n = e
		o = f
		c = g
		goto b
	}
	j = c
	h = c
	goto a
h:
	j = c
	h = t
	goto a
g:
	E = Fn28863(m, c, r, l2)
	a = m.M
	if E == 0 {
		j = c
		h = o
		goto a
	}
	t = c + 4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if w != 0 {
		e = c
		f = t
		g = w
		n = e
		o = f
		c = g
		goto b
	}
	goto h
e:
	return
}
func Fn28972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, b, e, f, g, h, k, l, n, o i
	var q, r j
	_ = l
	c = m.G0
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if d < 0 {
		goto c
	}
	q = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = q
	b = 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4))) = e
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = 0
a:
	return
c:
	f = *I(p.Add(a, u(l2)))
	g = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, l1, f, g)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto d
	}
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	if k == 0 {
		goto e
	}
	m.ExcPending = 1
b:
	return
e:
	m.G0 = c
	l = Fn9042(m, i(r))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn28991(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, e, q, j, f, g, r, h, s, d i
	_ = o
	k = Fn9813(m, l1, 36)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		d = 1
		goto a
	}
	b = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	o = base.B2i32(c < b)
	if c < b {
		goto c
	}
	e = c
d:
	if e == 0 {
		d = b
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+8))
	if c < b {
		goto e
	}
	j = l0 + 8
f:
	f = j
	g = e<<2 + -4
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = Fn28985(m, r, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if h != 0 {
		d = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -4
		goto g
	}
	d = h
a:
	return d
b:
	return 0
c:
	e = n
	goto d
e:
	j = q
	goto f
}
func Fn29159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, f, a, g, h, e, j, k, d i
	c = 0
	f = m.G0
	a = f - 32
	m.G0 = a
	if l0 == c {
		d = c
		goto a
	}
	g = Fn24184(m, l0, 8, l1, 1)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		d = c
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l3
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l1
	*I(p.Add(b, v(u(a))+16)) = 0
	e = 8
	*I(p.Add(b, v(u(a))+8)) = e
	*I(p.Add(b, v(u(a))+12)) = a + 20
	j = Fn24186(m, l0, a+e)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
a:
	m.G0 = a + 32
	return d
b:
	return 0
}
func Fn29443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, w, x, f, c, g, n, o, y, e, z, A, k, h, q, j i
	var r, s, t i
	var C, E d
	l = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	f = l
	c = w
	g = l
a:
	if c != x {
		goto b
	}
	s = f
	t = g
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(s)
	*B(p.Add(a, u(l0))) = b(t)
	return
d:
	s = n
	t = r
	goto c
b:
	n = 1
	o = 0
	y = m.G0
	e = y - 16
	m.G0 = e
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = C
	E = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, u(e))) = E
	z = Fn29370(m, e+8, e)
	a = m.M
	if z == o {
		k = o
		goto e
	}
	A = Fn29440(m, l1, c)
	a = m.M
	k = A
e:
	m.G0 = e + 16
	if k != 0 {
		goto f
	}
	h = n
g:
	q = c + 24
	if k != 0 {
		goto h
	}
	j = g
i:
	if j&1 == 0 {
		f = h
		c = q
		g = j
		goto a
	}
	r = 1
	if h&r == 0 {
		f = h
		c = q
		g = j
		goto a
	}
	goto d
f:
	h = f
	goto g
h:
	j = 1
	goto i
}
func Fn29599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	a := m.M
	var h, Y, d, Z, c, aa, y, e, z, ab, A, C, f, D, ac, k i
	var E, F, G, l, H, K, n, L, ad, o, N, ae, q, O, P, Q i
	var r, R, S, s, T, af, t, U, ag, w, V, W, X, x i
	var g j
	_, _, _, _, _, _ = ab, ac, ad, ae, af, ag
	h = l3
	Y = m.G0
	d = Y - 160
	m.G0 = d
	Fn29603(m, d+8, l1, l2, h, l4, l5, l6, l7, l8, l9, l10, l11)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	c = l0 + 152
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = g
	*B(p.Add(a, v(u(c))+1)) = b(h)
	aa = 99
	*B(p.Add(a, u(c))) = b(aa)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+164)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+172)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+180)), 0, 8))) = g
	y = 1
	e = l7 & -3
	if e != y {
		goto e
	}
	z = 0
f:
	ab = base.B2i32(l7 == 2)
	if l7 == 2 {
		goto g
	}
	A = z
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = A
	C = 1
	f = l5 & -3
	if f != C {
		goto i
	}
	D = 0
j:
	ac = base.B2i32(l5 == 2)
	if l5 == 2 {
		goto k
	}
	k = D
l:
	*I(p.Add(a, v(u(c))+36)) = k
	E = -4
	F = l6 + E
	G = -3
	l = base.B2i32(u(F) < u(G))
	H = 1
	K = base.B2i32(l6&G != H)
	n = l | K ^ H
	if l7 == 2 {
		goto m
	}
	L = l
n:
	ad = base.B2i32(e == 1)
	if e == 1 {
		goto o
	}
	o = L
p:
	if e == 1 {
		goto q
	}
	N = n
r:
	ae = base.B2i32(u(l7+-1) < 3)
	if u(l7+-1) < 3 {
		goto s
	}
	q = n
t:
	O = -4
	P = l4 + O
	Q = -3
	r = base.B2i32(u(P) < u(Q))
	R = 1
	S = base.B2i32(l4&Q != R)
	s = r | S ^ R
	if l5 == 2 {
		goto u
	}
	T = r
v:
	af = base.B2i32(f == 1)
	if f == 1 {
		goto w
	}
	t = T
x:
	if f == 1 {
		goto y
	}
	U = s
z:
	ag = base.B2i32(u(l5+-1) < 3)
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
	V = base.B2i32(t == 0)
D:
	if V == 0 {
		goto a
	}
	if u(l7+-1) < 3 {
		goto E
	}
	W = base.B2i32(o == 0)
F:
	if W == 0 {
		goto a
	}
	if h != 0 {
		goto G
	}
	x = 97
b:
	*B(p.Add(a, u(c))) = b(x)
c:
	base.MemoryCopy(m, l0, d+8, i(152))
	m.G0 = d + 160
	return
d:
	return
e:
	z = -1
	goto f
g:
	A = y
	goto h
i:
	D = -1
	goto j
k:
	k = C
	goto l
m:
	L = K & base.B2i32(u(E) < u(F))
	goto n
o:
	o = n
	goto p
q:
	N = o + 1
	goto r
s:
	q = N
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
	T = S & base.B2i32(u(O) < u(P))
	goto v
w:
	t = s
	goto x
y:
	U = t + 1
	goto z
A:
	w = U
	goto B
C:
	V = r
	goto D
E:
	W = l
	goto F
G:
	if k != 0 {
		goto H
	}
	X = 116
I:
	x = X
	goto b
H:
	X = 102
	goto I
}
func Fn29800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var d, e, a, f, g, h, k, l, n, o, q i
	var r j
	_, _ = k, o
	d = 0
	e = m.G0
	a = e - 16
	m.G0 = a
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 1))) = b(d)
	*I(p.Add(c, v(u(a))+8)) = l0
	if l3 == d {
		goto c
	}
	Fn29804(m, l0, l3)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn29805(m, l0, l1, l2, l3)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	n = 1
	*B(p.Add(c, v(u(a))+12)) = b(n)
	o = Fn29806(m, a+8)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.G0 = a + 16
	return
a:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	k = Fn29806(m, a+8)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
b:
	return
}
func Fn29845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, w, x, e, c, f, k, y, l, d, n, o, g, q, h, r i
	var s, t i
	j = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	e = j
	c = w
	f = j
a:
	if c != x {
		goto b
	}
	s = e
	t = f
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(s)
	*B(p.Add(a, u(l0))) = b(t)
	return
d:
	s = k
	t = r
	goto c
b:
	k = 1
	y = m.G0
	l = 32
	d = y - l
	m.G0 = d
	n = d + 16
	Fn29839(m, l1, n)
	a = m.M
	Fn29839(m, c, d)
	a = m.M
	o = Fn29840(m, n, d)
	a = m.M
	m.G0 = d + l
	if o != 0 {
		goto e
	}
	g = k
f:
	q = c + 24
	if o != 0 {
		goto g
	}
	h = f
h:
	if h&1 == 0 {
		e = g
		c = q
		f = h
		goto a
	}
	r = 1
	if g&r == 0 {
		e = g
		c = q
		f = h
		goto a
	}
	goto d
e:
	g = e
	goto f
g:
	h = 1
	goto h
}
func Fn29936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, g, c, h, k, l, e, n, o, f, q i
	var r j
	d = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(d)
	*I(p.Add(a, v(u(c))+8)) = l0
	if l3 == d {
		goto b
	}
	Fn29939(m, l0, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn29940(m, l0, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	o = 1
	*B(p.Add(a, v(u(c))+12)) = b(o)
	f = c + 8
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
	if q != 0 {
		goto c
	}
	Fn29938(m, f)
	a = m.M
c:
	m.G0 = c + 16
	return
a:
	l = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e = c + 8
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	if n != 0 {
		goto d
	}
	Fn29938(m, e)
	a = m.M
d:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	return
}
func Fn30054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	a := m.M
	var h, Y, d, Z, c, aa, y, e, z, ab, A, C, f, D, ac, k i
	var E, F, G, l, H, K, n, L, ad, o, N, ae, q, O, P, Q i
	var r, R, S, s, T, af, t, U, ag, w, V, W, X, x i
	var g j
	_, _, _, _, _, _ = ab, ac, ad, ae, af, ag
	h = l3
	Y = m.G0
	d = Y - 160
	m.G0 = d
	Fn30064(m, d+8, l1, l2, h, l4, l5, l6, l7, l8, l9, l10, l11)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	c = l0 + 152
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = g
	*B(p.Add(a, v(u(c))+1)) = b(h)
	aa = 99
	*B(p.Add(a, u(c))) = b(aa)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+164)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+172)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+180)), 0, 8))) = g
	y = 1
	e = l7 & -3
	if e != y {
		goto e
	}
	z = 0
f:
	ab = base.B2i32(l7 == 2)
	if l7 == 2 {
		goto g
	}
	A = z
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = A
	C = 1
	f = l5 & -3
	if f != C {
		goto i
	}
	D = 0
j:
	ac = base.B2i32(l5 == 2)
	if l5 == 2 {
		goto k
	}
	k = D
l:
	*I(p.Add(a, v(u(c))+36)) = k
	E = -4
	F = l6 + E
	G = -3
	l = base.B2i32(u(F) < u(G))
	H = 1
	K = base.B2i32(l6&G != H)
	n = l | K ^ H
	if l7 == 2 {
		goto m
	}
	L = l
n:
	ad = base.B2i32(e == 1)
	if e == 1 {
		goto o
	}
	o = L
p:
	if e == 1 {
		goto q
	}
	N = n
r:
	ae = base.B2i32(u(l7+-1) < 3)
	if u(l7+-1) < 3 {
		goto s
	}
	q = n
t:
	O = -4
	P = l4 + O
	Q = -3
	r = base.B2i32(u(P) < u(Q))
	R = 1
	S = base.B2i32(l4&Q != R)
	s = r | S ^ R
	if l5 == 2 {
		goto u
	}
	T = r
v:
	af = base.B2i32(f == 1)
	if f == 1 {
		goto w
	}
	t = T
x:
	if f == 1 {
		goto y
	}
	U = s
z:
	ag = base.B2i32(u(l5+-1) < 3)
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
	V = base.B2i32(t == 0)
D:
	if V == 0 {
		goto a
	}
	if u(l7+-1) < 3 {
		goto E
	}
	W = base.B2i32(o == 0)
F:
	if W == 0 {
		goto a
	}
	if h != 0 {
		goto G
	}
	x = 97
b:
	*B(p.Add(a, u(c))) = b(x)
c:
	base.MemoryCopy(m, l0, d+8, i(152))
	m.G0 = d + 160
	return
d:
	return
e:
	z = -1
	goto f
g:
	A = y
	goto h
i:
	D = -1
	goto j
k:
	k = C
	goto l
m:
	L = K & base.B2i32(u(E) < u(F))
	goto n
o:
	o = n
	goto p
q:
	N = o + 1
	goto r
s:
	q = N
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
	T = S & base.B2i32(u(O) < u(P))
	goto v
w:
	t = s
	goto x
y:
	U = t + 1
	goto z
A:
	w = U
	goto B
C:
	V = r
	goto D
E:
	W = l
	goto F
G:
	if k != 0 {
		goto H
	}
	X = 116
I:
	x = X
	goto b
H:
	X = 102
	goto I
}
func Fn30378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var d, e, a, f, g, h, k, l, n, o, q i
	var r j
	_, _ = k, o
	d = 0
	e = m.G0
	a = e - 16
	m.G0 = a
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 1))) = b(d)
	*I(p.Add(c, v(u(a))+8)) = l0
	if l3 == d {
		goto c
	}
	Fn30383(m, l0, l3)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn30384(m, l0, l1, l2, l3)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	n = 1
	*B(p.Add(c, v(u(a))+12)) = b(n)
	o = Fn30385(m, a+8)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.G0 = a + 16
	return
a:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	k = Fn30385(m, a+8)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
b:
	return
}
func Fn30443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var d, e, a, f, g, h, k, l, n, o, q i
	var r j
	_, _ = k, o
	d = 0
	e = m.G0
	a = e - 16
	m.G0 = a
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 1))) = b(d)
	*I(p.Add(c, v(u(a))+8)) = l0
	if l3 == d {
		goto c
	}
	Fn30444(m, l0, l3)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn30445(m, l0, l1, l2, l3)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	n = 1
	*B(p.Add(c, v(u(a))+12)) = b(n)
	o = Fn30446(m, a+8)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.G0 = a + 16
	return
a:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	k = Fn30446(m, a+8)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
b:
	return
}
func Fn30460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var d, e, a, f, g, h, k, l, n, o, q i
	var r j
	_, _ = k, o
	d = 0
	e = m.G0
	a = e - 16
	m.G0 = a
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 1))) = b(d)
	*I(p.Add(c, v(u(a))+8)) = l0
	if l3 == d {
		goto c
	}
	Fn30476(m, l0, l3)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn30477(m, l0, l1, l2, l3)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	n = 1
	*B(p.Add(c, v(u(a))+12)) = b(n)
	o = Fn30478(m, a+8)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.G0 = a + 16
	return
a:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	k = Fn30478(m, a+8)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
b:
	return
}
func Fn30462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var d, e, a, f, g, h, k, l, n, o, q i
	var r j
	_, _ = k, o
	d = 0
	e = m.G0
	a = e - 16
	m.G0 = a
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 1))) = b(d)
	*I(p.Add(c, v(u(a))+8)) = l0
	if l3 == d {
		goto c
	}
	Fn30463(m, l0, l3)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn30464(m, l0, l1, l2, l3)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	n = 1
	*B(p.Add(c, v(u(a))+12)) = b(n)
	o = Fn30465(m, a+8)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.G0 = a + 16
	return
a:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	k = Fn30465(m, a+8)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
b:
	return
}
func Fn30496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var d, e, a, f, g, h, k, l, n, o, q i
	var r j
	_, _ = k, o
	d = 0
	e = m.G0
	a = e - 16
	m.G0 = a
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 1))) = b(d)
	*I(p.Add(c, v(u(a))+8)) = l0
	if l3 == d {
		goto c
	}
	Fn30497(m, l0, l3)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn30498(m, l0, l1, l2, l3)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	n = 1
	*B(p.Add(c, v(u(a))+12)) = b(n)
	o = Fn30499(m, a+8)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.G0 = a + 16
	return
a:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	k = Fn30499(m, a+8)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
b:
	return
}
func Fn30513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var d, e, a, f, g, h, k, l, n, o, q i
	var r j
	_, _ = k, o
	d = 0
	e = m.G0
	a = e - 16
	m.G0 = a
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 1))) = b(d)
	*I(p.Add(c, v(u(a))+8)) = l0
	if l3 == d {
		goto c
	}
	Fn30529(m, l0, l3)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn30530(m, l0, l1, l2, l3)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	n = 1
	*B(p.Add(c, v(u(a))+12)) = b(n)
	o = Fn30531(m, a+8)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.G0 = a + 16
	return
a:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	k = Fn30531(m, a+8)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
b:
	return
}
func Fn30515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var d, e, a, f, g, h, k, l, n, o, q i
	var r j
	_, _ = k, o
	d = 0
	e = m.G0
	a = e - 16
	m.G0 = a
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 1))) = b(d)
	*I(p.Add(c, v(u(a))+8)) = l0
	if l3 == d {
		goto c
	}
	Fn30516(m, l0, l3)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn30517(m, l0, l1, l2, l3)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	n = 1
	*B(p.Add(c, v(u(a))+12)) = b(n)
	o = Fn30518(m, a+8)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.G0 = a + 16
	return
a:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	k = Fn30518(m, a+8)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
b:
	return
}
func Fn31353(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, d, g, h, c i
	var k, l j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(e) <= u(b) {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10842776
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(b))) = f
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = k
	d = 24
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8))) = l
	*I(p.Add(a, v(u(b))+8)) = 10841320
	c = b + 32
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -32
a:
	g = Fn31364(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		c = g
		goto b
	}
	return 0
}
func Fn31567(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, o, b, c, f, q, g, h, j, k, l, r, n, d i
	e = 0
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 1))))
	if o != 0 {
		d = e
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	c = *I(p.Add(a, v(u(l1))+40))
	if c != 3 {
		goto b
	}
	if b == 3 {
		d = e
		goto a
	}
b:
	f = 0
	q = *I(p.Add(a, v(u(l1))+32))
	if f < q {
		goto c
	}
	g = 1
	h = *I(p.Add(a, v(u(l1))+144))
	j = *I(p.Add(a, v(u(l1))+40))
	if j != g {
		goto d
	}
	if h == 1 {
		l = g
		goto e
	}
d:
	k = 2
	l = base.B2i32(j == k) & base.B2i32(h == k)
e:
	return l ^ 1
a:
	return d
c:
	r = base.B2i32(c != 2)
	if c != 2 {
		goto f
	}
	if b == 2 {
		d = f
		goto a
	}
f:
	n = 1
	d = (r | base.B2i32(b != n)) & (base.B2i32(c != n) | base.B2i32(b != 2))
	goto a
}
func Fn31836(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b j
	var d i
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*I(p.Add(a, v(u(l0))+8)) = -1
	*J(p.Add(a, u(l0))) = -1
	b = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = b
	*J(p.Add(a, v(u(l0))+40)) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8))) = b
	*J(p.Add(a, v(u(l0))+64)) = b
	d = 10841320
	*I(p.Add(a, v(u(l0))+32)) = d
	*I(p.Add(a, v(u(l0))+56)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = c
	return l0
}
func Fn32022(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, o, b, c, f, q, g, h, j, k, l, r, n, d i
	e = 0
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 1))))
	if o != 0 {
		d = e
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	c = *I(p.Add(a, v(u(l1))+40))
	if c != 3 {
		goto b
	}
	if b == 3 {
		d = e
		goto a
	}
b:
	f = 0
	q = *I(p.Add(a, v(u(l1))+32))
	if f < q {
		goto c
	}
	g = 1
	h = *I(p.Add(a, v(u(l1))+144))
	j = *I(p.Add(a, v(u(l1))+40))
	if j != g {
		goto d
	}
	if h == 1 {
		l = g
		goto e
	}
d:
	k = 2
	l = base.B2i32(j == k) & base.B2i32(h == k)
e:
	return l ^ 1
a:
	return d
c:
	r = base.B2i32(c != 2)
	if c != 2 {
		goto f
	}
	if b == 2 {
		d = f
		goto a
	}
f:
	n = 1
	d = (r | base.B2i32(b != n)) & (base.B2i32(c != n) | base.B2i32(b != 2))
	goto a
}
func Fn32183(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, q, c, r, s, t, w, Q, b, x, R, y, S, T, z, A i
	var B, C, E, F, U, f i
	var V, W, X, Y, G, H, h, e, k, K, l, Z, g, n, L, N d
	var o d
	var O j
	P = m.G0
	q = 48
	c = P - q
	m.G0 = c
	r = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	V = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = V
	W = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = W
	*I(p.Add(a, u(c))) = r
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	X = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*D(p.Add(a, v(u(c))+8)) = X
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8)))
	*D(p.Add(a, v(u(c))+16)) = Y
	w = c + 24
	Q = m.G0
	b = Q - q
	m.G0 = b
	O = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = O
	*J(p.Add(a, v(u(b))+24)) = O
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	H = *D(p.Add(a, v(u(l1))+8))
	h = *D(p.Add(a, v(u(c))+8))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	if base.F64_ge(h, e) == 0 {
		goto b
	}
	k = base.F64_sub(H, e)
	K = base.F64_sub(h, e)
	l = base.F64_sub(G, e)
c:
	*D(p.Add(a, v(u(b))+32)) = k
	*D(p.Add(a, v(u(b))+8)) = K
	*D(p.Add(a, v(u(b))+16)) = l
	x = 0
	*I(p.Add(a, v(u(b))+4)) = x
	R = Fn32190(m, b+8, b+4)
	a = m.M
	if R == x {
		L = k
		N = l
		goto d
	}
	y = 0
	*I(p.Add(a, v(u(b))+4)) = y
	S = Fn32190(m, b+32, b+4)
	a = m.M
	if S == y {
		goto e
	}
	*J(p.Add(a, v(u(b))+32)) = -4616189618054758400
e:
	*I(p.Add(a, v(u(b))+4)) = 0
	T = Fn32190(m, b+16, b+4)
	a = m.M
	if T != 0 {
		goto f
	}
	Z = *D(p.Add(a, v(u(b))+16))
	g = Z
g:
	z = 1
	n = *D(p.Add(a, v(u(b))+32))
	if base.F64_lt(n, d(0)) != 0 {
		goto h
	}
	A = 0
i:
	if base.F64_gt(n, d(0)) != 0 {
		goto j
	}
	B = A
k:
	if base.F64_lt(g, d(0)) != 0 {
		goto l
	}
	C = 0
m:
	if base.F64_gt(g, d(0)) != 0 {
		goto n
	}
	E = C
o:
	if 0 < B*E {
		f = z
		goto a
	}
	L = n
	N = g
d:
	F = 1
	o = *D(p.Add(a, v(u(b))+8))
	if base.F64_gt(L, o) != 0 {
		f = F
		goto a
	}
	if base.F64_lt(N, d(0)) != 0 {
		f = F
		goto a
	}
	*D(p.Add(a, v(u(b))+40)) = o
	*D(p.Add(a, v(u(b))+24)) = o
	U = Fn32191(m, w, c, l1, b+32, b+16)
	a = m.M
	f = U
a:
	m.G0 = b + 48
	m.G0 = c + 48
	return f
b:
	k = base.F64_sub(e, G)
	K = base.F64_sub(e, h)
	l = base.F64_sub(e, H)
	goto c
f:
	*J(p.Add(a, v(u(b))+16)) = 4607182418800017408
	g = d(1)
	goto g
h:
	A = -1
	goto i
j:
	B = z
	goto k
l:
	C = -1
	goto m
n:
	E = 1
	goto o
}
func Fn32265(m *base.Module, l0 int32) {
	a := m.M
	var f, d, g, h, j, c, e, k, l, n, o, q, r i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = f
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == g {
		goto a
	}
	h = Fn32266(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	c = *I(p.Add(a, u(l0)))
	if h == 0 {
		goto b
	}
	e = c + 20
	*I(p.Add(a, u(l0))) = e
	d = e
	goto c
a:
	return
b:
	k = *I(p.Add(a, v(u(l0))+4))
	if c == k {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	n = *I(p.Add(a, u(c)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(base.B2i32(u(q) < 2))
		goto a
	}
d:
	return
	goto b
}
func Fn32330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var d, e, a, f, g, h, k, l, n, o, q i
	var r j
	_, _ = k, o
	d = 0
	e = m.G0
	a = e - 16
	m.G0 = a
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 1))) = b(d)
	*I(p.Add(c, v(u(a))+8)) = l0
	if l3 == d {
		goto c
	}
	Fn32331(m, l0, l3)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn32332(m, l0, l1, l2, l3)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	n = 1
	*B(p.Add(c, v(u(a))+12)) = b(n)
	o = Fn32333(m, a+8)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.G0 = a + 16
	return
a:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	k = Fn32333(m, a+8)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
b:
	return
}
func Fn32513(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, o, b, c, f, q, g, h, j, k, l, r, n, d i
	e = 0
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 1))))
	if o != 0 {
		d = e
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	c = *I(p.Add(a, v(u(l1))+40))
	if c != 3 {
		goto b
	}
	if b == 3 {
		d = e
		goto a
	}
b:
	f = 0
	q = *I(p.Add(a, v(u(l1))+32))
	if f < q {
		goto c
	}
	g = 1
	h = *I(p.Add(a, v(u(l1))+144))
	j = *I(p.Add(a, v(u(l1))+40))
	if j != g {
		goto d
	}
	if h == 1 {
		l = g
		goto e
	}
d:
	k = 2
	l = base.B2i32(j == k) & base.B2i32(h == k)
e:
	return l ^ 1
a:
	return d
c:
	r = base.B2i32(c != 2)
	if c != 2 {
		goto f
	}
	if b == 2 {
		d = f
		goto a
	}
f:
	n = 1
	d = (r | base.B2i32(b != n)) & (base.B2i32(c != n) | base.B2i32(b != 2))
	goto a
}
func Fn32659(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, o, b, c, f, q, g, h, j, k, l, r, n, d i
	e = 0
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 1))))
	if o != 0 {
		d = e
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	c = *I(p.Add(a, v(u(l1))+40))
	if c != 3 {
		goto b
	}
	if b == 3 {
		d = e
		goto a
	}
b:
	f = 0
	q = *I(p.Add(a, v(u(l1))+32))
	if f < q {
		goto c
	}
	g = 1
	h = *I(p.Add(a, v(u(l1))+144))
	j = *I(p.Add(a, v(u(l1))+40))
	if j != g {
		goto d
	}
	if h == 1 {
		l = g
		goto e
	}
d:
	k = 2
	l = base.B2i32(j == k) & base.B2i32(h == k)
e:
	return l ^ 1
a:
	return d
c:
	r = base.B2i32(c != 2)
	if c != 2 {
		goto f
	}
	if b == 2 {
		d = f
		goto a
	}
f:
	n = 1
	d = (r | base.B2i32(b != n)) & (base.B2i32(c != n) | base.B2i32(b != 2))
	goto a
}
func Fn32853(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, c, e, f, h i
	var j, k, l, n d
	g = m.G0
	b = g - 48
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = j
	k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = k
	e = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = e
	*I(p.Add(a, u(b))) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = l
	n = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = n
	Fn32867(m, b, b+24, l0, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn32872(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, c, e, f, h i
	var j, k, l, n d
	g = m.G0
	b = g - 48
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = j
	k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = k
	e = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = e
	*I(p.Add(a, u(b))) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = l
	n = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = n
	Fn32868(m, l2, b, b+24, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn33344(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, d, g, h, c i
	var k, l j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(e) <= u(b) {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10842776
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(b))) = f
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = k
	d = 24
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8))) = l
	*I(p.Add(a, v(u(b))+8)) = 10841392
	c = b + 32
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -32
a:
	g = Fn33349(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		c = g
		goto b
	}
	return 0
}
func Fn33505(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, o, b, c, f, q, g, h, j, k, l, r, n, d i
	e = 0
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 1))))
	if o != 0 {
		d = e
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	c = *I(p.Add(a, v(u(l1))+40))
	if c != 3 {
		goto b
	}
	if b == 3 {
		d = e
		goto a
	}
b:
	f = 0
	q = *I(p.Add(a, v(u(l1))+32))
	if f < q {
		goto c
	}
	g = 1
	h = *I(p.Add(a, v(u(l1))+144))
	j = *I(p.Add(a, v(u(l1))+40))
	if j != g {
		goto d
	}
	if h == 1 {
		l = g
		goto e
	}
d:
	k = 2
	l = base.B2i32(j == k) & base.B2i32(h == k)
e:
	return l ^ 1
a:
	return d
c:
	r = base.B2i32(c != 2)
	if c != 2 {
		goto f
	}
	if b == 2 {
		d = f
		goto a
	}
f:
	n = 1
	d = (r | base.B2i32(b != n)) & (base.B2i32(c != n) | base.B2i32(b != 2))
	goto a
}
func Fn33723(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, n, c, o, q, r, f, b, g, h, j d
	var k, l i
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	c = base.F64_mul(e, n)
	o = *D(p.Add(a, v(u(l1))+24))
	q = *D(p.Add(a, v(u(l1))+16))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	f = base.F64_mul(base.F64_mul(o, q), r)
	if base.F64_gt(base.F64_abs(base.F64_div(f, c)), d(0.01)) != 0 {
		b = c
	} else {
		b = base.F64_add(c, f)
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if k&1 == 0 {
		j = b
	} else {
		l = 1
		g = base.F64_sub(base.F64_mul(base.F64_mul(e, d(6.283185307179586)), base.F64_convert_i32_u(i(u(k)>>(uint(l)%32))+l)), base.F64_abs(b))
		if base.F64_gt(b, d(0)) != 0 {
			h = base.F64_neg(g)
		} else {
			h = g
		}
		j = h
	}
	return j
}
func Fn33793(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b j
	var d i
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*I(p.Add(a, v(u(l0))+8)) = -1
	*J(p.Add(a, u(l0))) = -1
	b = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = b
	*J(p.Add(a, v(u(l0))+40)) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8))) = b
	*J(p.Add(a, v(u(l0))+64)) = b
	d = 10841392
	*I(p.Add(a, v(u(l0))+32)) = d
	*I(p.Add(a, v(u(l0))+56)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = c
	return l0
}
func Fn33798(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var e, f, a, d, g i
	var h, k, l, n j
	e = 0
	f = m.G0
	a = f - 48
	m.G0 = a
	d = l0 + 8
	h = *J(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a+40)), 0, 8))) = h
	k = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 32, 8))) = k
	l = *J(p.Add(c, u(d)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a+24)), 0, 8))) = l
	n = *J(p.Add(c, u(l0)))
	*J(p.Add(c, v(u(a))+16)) = n
	*B(p.Add(c, v(u(a))+15)) = b(e)
	Fn33799(m, l1, l2, a+32, a+16, a+15)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = a + 48
	return
}
func Fn33827(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, g, e, h, c, f, j i
	var r, s, t, k, l, n, w, x, y, o, z, A d
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = r
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = s
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*D(p.Add(a, v(u(b))+8)) = t
	g = b + 24
	e = b + 16
	h = b + 8
	c = 1
	k = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	if base.F64_ge(k, l)^c|(base.F64_le(k, n)^c) != c {
		f = c
	} else {
		if base.F64_ge(base.F64_sub(n, l), d(6.283185307179586)) != 0 {
			f = c
		} else {
			w = Fn29993(m, e, g)
			a = m.M
			x = *D(p.Add(a, u(e)))
			y = *D(p.Add(a, u(h)))
			f = base.F64_le(base.F64_add(w, x), y)
		}
	}
	if f == 0 {
		j = 0
	} else {
		o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		z = *D(p.Add(a, v(u(l1))+16))
		A = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
		j = base.F64_ge(o, z) & base.F64_le(o, A)
	}
	m.G0 = b + 32
	return j
}
func Fn33972(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, o, b, c, f, q, g, h, j, k, l, r, n, d i
	e = 0
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 1))))
	if o != 0 {
		d = e
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	c = *I(p.Add(a, v(u(l1))+40))
	if c != 3 {
		goto b
	}
	if b == 3 {
		d = e
		goto a
	}
b:
	f = 0
	q = *I(p.Add(a, v(u(l1))+32))
	if f < q {
		goto c
	}
	g = 1
	h = *I(p.Add(a, v(u(l1))+144))
	j = *I(p.Add(a, v(u(l1))+40))
	if j != g {
		goto d
	}
	if h == 1 {
		l = g
		goto e
	}
d:
	k = 2
	l = base.B2i32(j == k) & base.B2i32(h == k)
e:
	return l ^ 1
a:
	return d
c:
	r = base.B2i32(c != 2)
	if c != 2 {
		goto f
	}
	if b == 2 {
		d = f
		goto a
	}
f:
	n = 1
	d = (r | base.B2i32(b != n)) & (base.B2i32(c != n) | base.B2i32(b != 2))
	goto a
}
func Fn34125(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, c, e, f, h i
	var j, k, l, n d
	g = m.G0
	b = g - 48
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = j
	k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = k
	e = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = e
	*I(p.Add(a, u(b))) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = l
	n = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = n
	Fn34126(m, b, b+24, l0, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn34225(m *base.Module, l0 int32) {
	a := m.M
	var f, d, g, h, j, c, e, k, l, n, o, q, r i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = f
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == g {
		goto a
	}
	h = Fn34226(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	c = *I(p.Add(a, u(l0)))
	if h == 0 {
		goto b
	}
	e = c + 20
	*I(p.Add(a, u(l0))) = e
	d = e
	goto c
a:
	return
b:
	k = *I(p.Add(a, v(u(l0))+4))
	if c == k {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	n = *I(p.Add(a, u(c)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(base.B2i32(u(q) < 2))
		goto a
	}
d:
	return
	goto b
}
func Fn34252(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, d, e, f, h, k, c i
	var l, n, o, q j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(g) <= u(b) {
		goto a
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = l
	d = 24
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8))) = n
	e = 16
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = o
	f = 8
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8))) = q
	c = b + 32
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -32
a:
	h = Fn34264(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		c = h
		goto b
	}
	return 0
}
func Fn34253(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var e, f, a, d, g i
	var h, k, l, n j
	e = 0
	f = m.G0
	a = f - 48
	m.G0 = a
	d = l0 + 8
	h = *J(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a+40)), 0, 8))) = h
	k = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 32, 8))) = k
	l = *J(p.Add(c, u(d)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a+24)), 0, 8))) = l
	n = *J(p.Add(c, u(l0)))
	*J(p.Add(c, v(u(a))+16)) = n
	*B(p.Add(c, v(u(a))+15)) = b(e)
	Fn34279(m, l1, l2, a+32, a+16, a+15)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = a + 48
	return
}
func Fn34254(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var e, f, a, d, g i
	var h, k, l, n j
	e = 0
	f = m.G0
	a = f - 48
	m.G0 = a
	d = l0 + 8
	h = *J(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a+40)), 0, 8))) = h
	k = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 32, 8))) = k
	l = *J(p.Add(c, u(d)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a+24)), 0, 8))) = l
	n = *J(p.Add(c, u(l0)))
	*J(p.Add(c, v(u(a))+16)) = n
	*B(p.Add(c, v(u(a))+15)) = b(e)
	Fn34256(m, l1, l2, a+32, a+16, a+15)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = a + 48
	return
}
func Fn34263(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, c, e, f, h i
	var j, k, l, n d
	g = m.G0
	b = g - 48
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = j
	k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = k
	e = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = e
	*I(p.Add(a, u(b))) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = l
	n = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = n
	Fn34260(m, l2, b, b+24, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn34307(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, g, e, h, c, f, j i
	var r, s, t, k, l, n, w, x, y, o, z, A d
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = r
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, v(u(b))+16)) = s
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, v(u(b))+8)) = t
	g = b + 24
	e = b + 16
	h = b + 8
	c = 1
	k = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	if base.F64_ge(k, l)^c|(base.F64_le(k, n)^c) != c {
		f = c
	} else {
		if base.F64_ge(base.F64_sub(n, l), d(6.283185307179586)) != 0 {
			f = c
		} else {
			w = Fn29993(m, e, g)
			a = m.M
			x = *D(p.Add(a, u(e)))
			y = *D(p.Add(a, u(h)))
			f = base.F64_le(base.F64_add(w, x), y)
		}
	}
	if f == 0 {
		j = 0
	} else {
		o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		z = *D(p.Add(a, v(u(l1))+8))
		A = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
		j = base.F64_ge(o, z) & base.F64_le(o, A)
	}
	m.G0 = b + 32
	return j
}
func Fn34318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var d, e, a, f, g, h, k, l, n, o, q i
	var r j
	_, _ = k, o
	d = 0
	e = m.G0
	a = e - 16
	m.G0 = a
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 1))) = b(d)
	*I(p.Add(c, v(u(a))+8)) = l0
	if l3 == d {
		goto c
	}
	Fn34319(m, l0, l3)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn34320(m, l0, l1, l2, l3)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	n = 1
	*B(p.Add(c, v(u(a))+12)) = b(n)
	o = Fn34321(m, a+8)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.G0 = a + 16
	return
a:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	k = Fn34321(m, a+8)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
b:
	return
}
func Fn34497(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, o, b, c, f, q, g, h, j, k, l, r, n, d i
	e = 0
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 1))))
	if o != 0 {
		d = e
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	c = *I(p.Add(a, v(u(l1))+40))
	if c != 3 {
		goto b
	}
	if b == 3 {
		d = e
		goto a
	}
b:
	f = 0
	q = *I(p.Add(a, v(u(l1))+32))
	if f < q {
		goto c
	}
	g = 1
	h = *I(p.Add(a, v(u(l1))+144))
	j = *I(p.Add(a, v(u(l1))+40))
	if j != g {
		goto d
	}
	if h == 1 {
		l = g
		goto e
	}
d:
	k = 2
	l = base.B2i32(j == k) & base.B2i32(h == k)
e:
	return l ^ 1
a:
	return d
c:
	r = base.B2i32(c != 2)
	if c != 2 {
		goto f
	}
	if b == 2 {
		d = f
		goto a
	}
f:
	n = 1
	d = (r | base.B2i32(b != n)) & (base.B2i32(c != n) | base.B2i32(b != 2))
	goto a
}
func Fn34643(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, o, b, c, f, q, g, h, j, k, l, r, n, d i
	e = 0
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 1))))
	if o != 0 {
		d = e
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	c = *I(p.Add(a, v(u(l1))+40))
	if c != 3 {
		goto b
	}
	if b == 3 {
		d = e
		goto a
	}
b:
	f = 0
	q = *I(p.Add(a, v(u(l1))+32))
	if f < q {
		goto c
	}
	g = 1
	h = *I(p.Add(a, v(u(l1))+144))
	j = *I(p.Add(a, v(u(l1))+40))
	if j != g {
		goto d
	}
	if h == 1 {
		l = g
		goto e
	}
d:
	k = 2
	l = base.B2i32(j == k) & base.B2i32(h == k)
e:
	return l ^ 1
a:
	return d
c:
	r = base.B2i32(c != 2)
	if c != 2 {
		goto f
	}
	if b == 2 {
		d = f
		goto a
	}
f:
	n = 1
	d = (r | base.B2i32(b != n)) & (base.B2i32(c != n) | base.B2i32(b != 2))
	goto a
}
func Fn37395(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, f, g, h i
	var k, l, n, o j
	d = m.G0
	c = d - 48
	m.G0 = c
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 1))))
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, u(l0)))
	Fn37396(m, c, f, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(l0))+16)) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	*J(p.Add(a, v(u(l0))+40)) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = o
	h = 1
	*B(p.Add(a, v(u(l0))+56)) = b(h)
a:
	m.G0 = c + 48
	return l0 + 8
b:
	return 0
}
func Fn37463(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, f, g, h i
	var k, l, n, o j
	d = m.G0
	c = d - 48
	m.G0 = c
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 1))))
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, u(l0)))
	Fn37396(m, c, f, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(l0))+16)) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	*J(p.Add(a, v(u(l0))+40)) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = o
	h = 1
	*B(p.Add(a, v(u(l0))+56)) = b(h)
a:
	m.G0 = c + 48
	return l0 + 8
b:
	return 0
}
func Fn37540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, g, c, h, k, l, e, n, o, f, q i
	var r j
	d = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(d)
	*I(p.Add(a, v(u(c))+8)) = l0
	if l3 == d {
		goto b
	}
	Fn37543(m, l0, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn37544(m, l0, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	o = 1
	*B(p.Add(a, v(u(c))+12)) = b(o)
	f = c + 8
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
	if q != 0 {
		goto c
	}
	Fn37542(m, f)
	a = m.M
c:
	m.G0 = c + 16
	return
a:
	l = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e = c + 8
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	if n != 0 {
		goto d
	}
	Fn37542(m, e)
	a = m.M
d:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	return
}
func Fn38066(m *base.Module, l0 int32, l1 int32) {
	var l, f, b, a, c, g, n, o, h, q, j, d, r, k, e i
	l = m.G0
	f = l - 16
	m.G0 = f
	if l0 == l1 {
		goto a
	}
	b = l0
c:
	a = b
d:
	c = a + 168
	if c == l1 {
		goto b
	}
	g = 0
	n = Fn29684(m, a+36, a+204)
	if n == g {
		h = g
		goto e
	}
	o = Fn29687(m, a+56, a+224)
	h = o
e:
	if h != 0 {
		a = c
		goto d
	}
	q = m.G0
	j = 16
	d = q - j
	m.G0 = d
	Fn38143(m, b, c, d+15)
	m.G0 = d + j
	b = c
	goto c
a:
	m.G0 = f + 16
	return
b:
	r = m.G0
	k = 16
	e = r - k
	m.G0 = e
	Fn38143(m, b, a+168, e+15)
	m.G0 = e + k
	goto a
	goto b
}
func Fn38282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, c, f, g i
	var h, k j
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1+108)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = e
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1+100)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = k
	c = l2
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = c
	if l3 <= c {
		goto b
	}
	Fn38309(m, l0, b+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(b))+16))
	c = g + 1
	goto a
b:
	m.G0 = b + 32
	return
c:
	return
}
func Fn38375(m *base.Module, l0 int32, l1 int32) {
	var l, f, b, a, c, g, n, o, h, q, j, d, r, k, e i
	l = m.G0
	f = l - 16
	m.G0 = f
	if l0 == l1 {
		goto a
	}
	b = l0
c:
	a = b
d:
	c = a + 168
	if c == l1 {
		goto b
	}
	g = 0
	n = Fn29684(m, a+36, a+204)
	if n == g {
		h = g
		goto e
	}
	o = Fn29687(m, a+56, a+224)
	h = o
e:
	if h != 0 {
		a = c
		goto d
	}
	q = m.G0
	j = 16
	d = q - j
	m.G0 = d
	Fn38450(m, b, c, d+15)
	m.G0 = d + j
	b = c
	goto c
a:
	m.G0 = f + 16
	return
b:
	r = m.G0
	k = 16
	e = r - k
	m.G0 = e
	Fn38450(m, b, a+168, e+15)
	m.G0 = e + k
	goto a
	goto b
}
func Fn38596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, c, f, g i
	var h, k j
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1+108)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = e
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1+100)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = k
	c = l2
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = c
	if l3 <= c {
		goto b
	}
	Fn38618(m, l0, b+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(b))+16))
	c = g + 1
	goto a
b:
	m.G0 = b + 32
	return
c:
	return
}
func Fn38663(m *base.Module, l0 int32, l1 int32) {
	var l, f, b, a, c, g, n, o, h, q, j, d, r, k, e i
	l = m.G0
	f = l - 16
	m.G0 = f
	if l0 == l1 {
		goto a
	}
	b = l0
c:
	a = b
d:
	c = a + 168
	if c == l1 {
		goto b
	}
	g = 0
	n = Fn29684(m, a+36, a+204)
	if n == g {
		h = g
		goto e
	}
	o = Fn29687(m, a+56, a+224)
	h = o
e:
	if h != 0 {
		a = c
		goto d
	}
	q = m.G0
	j = 16
	d = q - j
	m.G0 = d
	Fn38735(m, b, c, d+15)
	m.G0 = d + j
	b = c
	goto c
a:
	m.G0 = f + 16
	return
b:
	r = m.G0
	k = 16
	e = r - k
	m.G0 = e
	Fn38735(m, b, a+168, e+15)
	m.G0 = e + k
	goto a
	goto b
}
func Fn38906(m *base.Module, l0 int32, l1 int32) {
	var l, f, b, a, c, g, n, o, h, q, j, d, r, k, e i
	l = m.G0
	f = l - 16
	m.G0 = f
	if l0 == l1 {
		goto a
	}
	b = l0
c:
	a = b
d:
	c = a + 168
	if c == l1 {
		goto b
	}
	g = 0
	n = Fn29684(m, a+36, a+204)
	if n == g {
		h = g
		goto e
	}
	o = Fn29687(m, a+56, a+224)
	h = o
e:
	if h != 0 {
		a = c
		goto d
	}
	q = m.G0
	j = 16
	d = q - j
	m.G0 = d
	Fn38978(m, b, c, d+15)
	m.G0 = d + j
	b = c
	goto c
a:
	m.G0 = f + 16
	return
b:
	r = m.G0
	k = 16
	e = r - k
	m.G0 = e
	Fn38978(m, b, a+168, e+15)
	m.G0 = e + k
	goto a
	goto b
}
func Fn39898(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c j
	var d i
	b = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = b
	*J(p.Add(a, v(u(l0))+24)) = b
	*I(p.Add(a, v(u(l0))+8)) = 0
	c = 0
	*J(p.Add(a, u(l0))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = b
	*J(p.Add(a, v(u(l0))+48)) = b
	d = 10841320
	*I(p.Add(a, v(u(l0))+16)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = c
	*I(p.Add(a, v(u(l0))+40)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+70)), 0, 8))) = c
	return l0
}
func Fn39966(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, O, k, b, P, c, Q, R, S, T, U, V, W, X, Y, Z i
	var e, l, n, o, f, g, q, r, s, t, w, x, y, z, aa, ab i
	var h, A, B, C, E, ac, F, ad, G, H, ae, J, af, K, ag, ah i
	var ai, aj, L, N d
	j = 0
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = 4
	b = O + k
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	c = P + k
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if Q != R {
		e = j
	} else {
		S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
		T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
		if S != T {
			e = j
		} else {
			U = *I(p.Add(a, v(u(b))+8))
			V = *I(p.Add(a, v(u(c))+8))
			if U != V {
				e = j
			} else {
				W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
				X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
				if W != X {
					e = j
				} else {
					Y = *I(p.Add(a, v(u(b))+4))
					Z = *I(p.Add(a, v(u(c))+4))
					e = base.B2i32(Y == Z)
				}
			}
		}
	}
	l = *I(p.Add(a, v(u(l1))+16))
	n = *I(p.Add(a, v(u(l0))+16))
	if e != 0 {
		A = 24
		B = n + A
		C = l + A
		E = 0
		ai = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 8)))
		aj = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 8)))
		if base.F64_lt(base.F64_abs(base.F64_sub(ai, aj)), d(50)) == E {
			F = E
		} else {
			ac = Fn29690(m, B, C)
			a = m.M
			F = ac
		}
		if F != 0 {
			ag = *I(p.Add(a, u(l0)))
			ah = *I(p.Add(a, u(l1)))
			return base.B2i32(u(ag) < u(ah))
		}
		ad = *I(p.Add(a, v(u(l0))+16))
		G = 24
		H = ad + G
		ae = *I(p.Add(a, v(u(l1))+16))
		J = ae + G
		L = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 8)))
		N = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 8)))
		if base.F64_lt(base.F64_abs(base.F64_sub(L, N)), d(50)) == 0 {
			K = base.F64_lt(L, N)
		} else {
			af = Fn29607(m, H, J)
			a = m.M
			K = af
		}
		return K
	}
	o = 4
	f = n + o
	g = l + o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if q == r {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
		t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
		if s == t {
			w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
			if w == x {
				y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
				z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
				if y == z {
					aa = *I(p.Add(a, v(u(f))+12))
					ab = *I(p.Add(a, v(u(g))+12))
					h = base.B2i32(aa < ab)
				} else {
					h = base.B2i32(y < z)
				}
			} else {
				h = base.B2i32(w < x)
			}
		} else {
			h = base.B2i32(s < t)
		}
	} else {
		h = base.B2i32(q < r)
	}
	return h
}
func Fn40022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, b, r, s i
	if l2 != 0 {
		goto d
	}
	c = l0 + 4
	Fn40023(m, l1, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if l3 != 0 {
		b = c
		goto c
	}
b:
	return
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn31897(m, r, s)
	a = m.M
	goto b
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = *I(p.Add(a, v(u(l1))+4))
	g = base.I32_div_s(e-f, i(24))
	if u(g) < 4 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	j = *I(p.Add(a, v(u(l0))+28))
	k = base.I32_div_s(h-j, i(24))
	Fn31895(m, l0+28, k+1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+32))
	Fn40023(m, l1, n+-24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+32))
	b = q + -24
	goto c
a:
	return
}
func Fn40085(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c j
	var d i
	b = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = b
	*J(p.Add(a, v(u(l0))+24)) = b
	*I(p.Add(a, v(u(l0))+8)) = 0
	c = 0
	*J(p.Add(a, u(l0))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = b
	*J(p.Add(a, v(u(l0))+48)) = b
	d = 10841392
	*I(p.Add(a, v(u(l0))+16)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = c
	*I(p.Add(a, v(u(l0))+40)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+70)), 0, 8))) = c
	return l0
}
func Fn40136(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var a, f, e, b d
	a = *D(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if base.F64_ne(a, d(0)) != 0 {
		if base.F64_gt(a, d(0)) == 0 {
			b = base.F64_sub(d(-3.141592653589793), a)
		} else {
			b = base.F64_sub(d(3.141592653589793), a)
		}
	} else {
		f = *D(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 8)))
		if base.F64_ge(f, d(0)) != 0 {
			e = d(3.141592653589793)
		} else {
			e = d(-3.141592653589793)
		}
		b = e
	}
	*D(p.Add(c, u(l0))) = b
	return
}
func Fn40221(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, O, k, b, P, c, Q, R, S, T, U, V, W, X, Y, Z i
	var e, l, n, o, f, g, q, r, s, t, w, x, y, z, aa, ab i
	var h, A, B, C, E, ac, F, ad, G, H, ae, J, af, K, ag, ah i
	var ai, aj, L, N d
	j = 0
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = 4
	b = O + k
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	c = P + k
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if Q != R {
		e = j
	} else {
		S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
		T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
		if S != T {
			e = j
		} else {
			U = *I(p.Add(a, v(u(b))+8))
			V = *I(p.Add(a, v(u(c))+8))
			if U != V {
				e = j
			} else {
				W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
				X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
				if W != X {
					e = j
				} else {
					Y = *I(p.Add(a, v(u(b))+4))
					Z = *I(p.Add(a, v(u(c))+4))
					e = base.B2i32(Y == Z)
				}
			}
		}
	}
	l = *I(p.Add(a, v(u(l1))+16))
	n = *I(p.Add(a, v(u(l0))+16))
	if e != 0 {
		A = 24
		B = n + A
		C = l + A
		E = 0
		ai = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 8)))
		aj = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 8)))
		if base.F64_lt(base.F64_abs(base.F64_sub(ai, aj)), d(50)) == E {
			F = E
		} else {
			ac = Fn29690(m, B, C)
			a = m.M
			F = ac
		}
		if F != 0 {
			ag = *I(p.Add(a, u(l0)))
			ah = *I(p.Add(a, u(l1)))
			return base.B2i32(u(ag) < u(ah))
		}
		ad = *I(p.Add(a, v(u(l0))+16))
		G = 24
		H = ad + G
		ae = *I(p.Add(a, v(u(l1))+16))
		J = ae + G
		L = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 8)))
		N = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 8)))
		if base.F64_lt(base.F64_abs(base.F64_sub(L, N)), d(50)) == 0 {
			K = base.F64_lt(L, N)
		} else {
			af = Fn29607(m, H, J)
			a = m.M
			K = af
		}
		return K
	}
	o = 4
	f = n + o
	g = l + o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if q == r {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
		t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
		if s == t {
			w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
			if w == x {
				y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
				z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
				if y == z {
					aa = *I(p.Add(a, v(u(f))+12))
					ab = *I(p.Add(a, v(u(g))+12))
					h = base.B2i32(aa < ab)
				} else {
					h = base.B2i32(y < z)
				}
			} else {
				h = base.B2i32(w < x)
			}
		} else {
			h = base.B2i32(s < t)
		}
	} else {
		h = base.B2i32(q < r)
	}
	return h
}
func Fn40279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, b, r, s i
	if l2 != 0 {
		goto d
	}
	c = l0 + 4
	Fn40280(m, l1, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if l3 != 0 {
		b = c
		goto c
	}
b:
	return
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn33858(m, r, s)
	a = m.M
	goto b
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = *I(p.Add(a, v(u(l1))+4))
	g = base.I32_div_s(e-f, i(24))
	if u(g) < 4 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	j = *I(p.Add(a, v(u(l0))+28))
	k = base.I32_div_s(h-j, i(24))
	Fn33856(m, l0+28, k+1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+32))
	Fn40280(m, l1, n+-24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+32))
	b = q + -24
	goto c
a:
	return
}
func Fn40348(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var h, j, k, l, n, o, c, e, q, r i
	var b, f, g d
	Fn40306(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn40347(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = d(0)
	c = 0
	e = n
b:
	if e != 0 {
		goto c
	}
	return b
a:
	return d(0)
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = Fn40343(m, l0, q+c, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if base.F64_gt(f, b) != 0 {
		goto d
	}
	g = b
e:
	b = g
	c = c + 20
	e = e + -1
	goto b
d:
	g = f
	goto e
}
func Fn40423(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, o, g, q, b, r, s, t, h, d, j, k, w, x, y i
	var z, A, B, C, D, e, l, f, E, F i
	n = m.G0
	c = n - 32
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, u(l0)))
	if u(l1) <= u((o-g)>>4) {
		goto a
	}
	if 268435456 <= u(l1) {
		goto c
	}
	q = *I(p.Add(a, v(u(l0))+4))
	b = Fn40911(m, c+12, l1, (q-g)>>4, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	t = *I(p.Add(a, v(u(l0))+4))
	h = *I(p.Add(a, u(l0)))
	d = t - h
	j = s - d
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, j, h, d)
d:
	*I(p.Add(a, v(u(b))+4)) = j
	k = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = k
	w = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = w
	*I(p.Add(a, v(u(b))+4)) = k
	x = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = y
	*I(p.Add(a, v(u(b))+8)) = x
	z = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = A
	*I(p.Add(a, v(u(b))+12)) = z
	B = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = B
	C = *I(p.Add(a, v(u(b))+8))
	D = *I(p.Add(a, v(u(b))+4))
	e = C
e:
	if e == D {
		goto f
	}
	l = e + -16
	*I(p.Add(a, v(u(b))+8)) = l
	e = l
	goto e
c:
	Fn40914(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 32
	return
b:
	return
f:
	f = *I(p.Add(a, u(b)))
	if f == 0 {
		goto g
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, f, E-f)
	a = m.M
g:
	goto a
}
func Fn40439(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, d, n, e, f, o, b, c, q, r, s, g, t, h, j i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	d = m.T0[l].(func(*base.Module, i) i)(m, l0+4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = d + -1
	if u(d) < u(e) {
		goto b
	}
	f = e
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	b = o
	c = f
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b != q {
		goto e
	}
	return c
a:
	return 0
b:
	f = 0
	goto c
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	g = m.T0[s].(func(*base.Module, i) i)(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = g + -1
	if u(g) < u(h) {
		goto f
	}
	j = h
g:
	b = b + 24
	c = j + c
	goto d
f:
	j = 0
	goto g
}
func Fn40462(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, o, g, q, b, r, s, t, h, d, j, k, w, x, y i
	var z, A, B, C, D, e, l, f, E, F i
	n = m.G0
	c = n - 32
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, u(l0)))
	if u(l1) <= u((o-g)>>4) {
		goto a
	}
	if 268435456 <= u(l1) {
		goto c
	}
	q = *I(p.Add(a, v(u(l0))+4))
	b = Fn40657(m, c+12, l1, (q-g)>>4, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	t = *I(p.Add(a, v(u(l0))+4))
	h = *I(p.Add(a, u(l0)))
	d = t - h
	j = s - d
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, j, h, d)
d:
	*I(p.Add(a, v(u(b))+4)) = j
	k = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = k
	w = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = w
	*I(p.Add(a, v(u(b))+4)) = k
	x = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = y
	*I(p.Add(a, v(u(b))+8)) = x
	z = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = A
	*I(p.Add(a, v(u(b))+12)) = z
	B = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = B
	C = *I(p.Add(a, v(u(b))+8))
	D = *I(p.Add(a, v(u(b))+4))
	e = C
e:
	if e == D {
		goto f
	}
	l = e + -16
	*I(p.Add(a, v(u(b))+8)) = l
	e = l
	goto e
c:
	Fn40660(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 32
	return
b:
	return
f:
	f = *I(p.Add(a, u(b)))
	if f == 0 {
		goto g
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, f, E-f)
	a = m.M
g:
	goto a
}
func Fn40478(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, d, n, e, f, o, b, c, q, r, s, g, t, h, j i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	d = m.T0[l].(func(*base.Module, i) i)(m, l0+4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = d + -1
	if u(d) < u(e) {
		goto b
	}
	f = e
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	b = o
	c = f
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b != q {
		goto e
	}
	return c
a:
	return 0
b:
	f = 0
	goto c
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	g = m.T0[s].(func(*base.Module, i) i)(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = g + -1
	if u(g) < u(h) {
		goto f
	}
	j = h
g:
	b = b + 24
	c = j + c
	goto d
f:
	j = 0
	goto g
}
func Fn40821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) float64 {
	a := m.M
	var h, c, e, k, f, b i
	var l, n j
	var o, q, r, s, t, w, x, y, z, A, B, C, E, g d
	h = m.G0
	c = h - 16
	m.G0 = c
	e = 8
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l4+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	if base.F64_le(o, q) == 0 {
		k = m.G0
		f = 80
		b = k - f
		m.G0 = b
		x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = x
		y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		*D(p.Add(a, v(u(b))+40)) = y
		z = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		*D(p.Add(a, v(u(b))+32)) = z
		A = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
		*D(p.Add(a, v(u(b))+24)) = A
		B = *D(p.Add(a, u(l3)))
		*D(p.Add(a, v(u(b))+16)) = B
		C = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
		*D(p.Add(a, v(u(b))+8)) = C
		Fn40731(m, b+56, b+48, b+40, b+32, b+24, b+16, b+8, c)
		a = m.M
		E = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
		m.G0 = b + f
		g = E
	} else {
		r = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
		s = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
		t = Fn40155(m, s, c)
		a = m.M
		w = Fn40155(m, r, c)
		a = m.M
		g = base.F64_abs(base.F64_abs(base.F64_sub(t, w)))
	}
	m.G0 = c + 16
	return g
}
func Fn40824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) float64 {
	a := m.M
	var h, c, e, k, f, b i
	var l, n j
	var o, q, r, s, t, w, x, y, z, A, B, C, E, g d
	h = m.G0
	c = h - 16
	m.G0 = c
	e = 8
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l4+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	if base.F64_ge(o, q) == 0 {
		k = m.G0
		f = 80
		b = k - f
		m.G0 = b
		x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = x
		y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		*D(p.Add(a, v(u(b))+40)) = y
		z = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		*D(p.Add(a, v(u(b))+32)) = z
		A = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
		*D(p.Add(a, v(u(b))+24)) = A
		B = *D(p.Add(a, u(l3)))
		*D(p.Add(a, v(u(b))+16)) = B
		C = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
		*D(p.Add(a, v(u(b))+8)) = C
		Fn40731(m, b+56, b+48, b+40, b+32, b+24, b+16, b+8, c)
		a = m.M
		E = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
		m.G0 = b + f
		g = E
	} else {
		r = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
		s = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
		t = Fn40155(m, s, c)
		a = m.M
		w = Fn40155(m, r, c)
		a = m.M
		g = base.F64_abs(base.F64_abs(base.F64_sub(t, w)))
	}
	m.G0 = c + 16
	return g
}
func Fn40837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, e i
	var f, g, h, k d
	var l, n j
	c = m.G0
	b = c - 48
	m.G0 = b
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = f
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = g
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = h
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = n
	Fn40839(m, b+32, b, b+16, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn40898(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, d, f, k, g, e i
	var l, n j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = l1 + 8
	c = 0
	for {
		if h*24 == c {
			break
		}
		d = l0 + c
		f = d + 8
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 10842776
		g = 16
		l = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 8))) = l
		e = 24
		n = *J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 8))) = n
		*I(p.Add(a, u(f))) = 10841392
		b = b + e
		c = c + e
		continue
		break
	}
	k = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = k
	return
}
func Fn41803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, f, g, h, j, k, l, n, o, q, b, c, r, s, e i
	_, _ = f, r
	d = 4
	f = Fn41855(m, l0, l1, l2, l3, l4+d, l5+d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	j = *I(p.Add(a, v(u(l4))+28))
	k = base.I32_div_s(h-j, i(24))
	Fn31895(m, l5+28, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 28, 4)))
	o = *I(p.Add(a, v(u(l4))+32))
	q = *I(p.Add(a, v(u(l4))+28))
	b = q
	c = n
b:
	if b == o {
		goto c
	}
	r = Fn41855(m, l0, l1, l2, l3, b, c)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		e = 24
		b = b + e
		c = c + e
		goto b
	}
a:
	return
c:
	return
}
func Fn41811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, f, g, h, j, k, l, n, o, q, b, c, r, s, e i
	_, _ = f, r
	d = 4
	f = Fn41853(m, l0, l1, l2, l3, l4+d, l5+d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	j = *I(p.Add(a, v(u(l4))+28))
	k = base.I32_div_s(h-j, i(24))
	Fn33856(m, l5+28, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 28, 4)))
	o = *I(p.Add(a, v(u(l4))+32))
	q = *I(p.Add(a, v(u(l4))+28))
	b = q
	c = n
b:
	if b == o {
		goto c
	}
	r = Fn41853(m, l0, l1, l2, l3, b, c)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		e = 24
		b = b + e
		c = c + e
		goto b
	}
a:
	return
c:
	return
}
func Fn42589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var x, t, k, y, f, r, z, A, g, s, B, C i
	var h, E, l, n, F, G, H, I, b, w, c, J, o, q, K, L d
	var N, O, e, P d
	x = m.G0
	t = 16
	k = x - t
	m.G0 = k
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	y = m.G0
	f = y - t
	m.G0 = f
	r = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(r) {
		if u(r) < 2146435072 {
			z = Fn11984(m, h, f)
			a = m.M
			l = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			n = *D(p.Add(a, u(f)))
			switch z & 3 {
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
			b = base.F64_sub(h, h)
		}
	} else {
		if u(r) < 1044816030 {
			b = d(1)
		} else {
			E = Fn11982(m, h, d(0))
			a = m.M
			b = E
		}
	}
	m.G0 = f + 16
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(base.F64_add(w, w), base.F64_add(b, d(1)))
	c = *D(p.Add(a, u(l3)))
	A = m.G0
	g = A - 16
	m.G0 = g
	s = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(s) {
		if u(s) < 2146435072 {
			B = Fn11984(m, c, g)
			a = m.M
			o = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
			q = *D(p.Add(a, u(g)))
			switch B & 3 {
			default:
				K = Fn11985(m, q, o, 1)
				a = m.M
				e = K
			case 1:
				L = Fn11982(m, q, o)
				a = m.M
				e = L
			case 2:
				N = Fn11985(m, q, o, 1)
				a = m.M
				e = base.F64_neg(N)
			case 3:
				O = Fn11982(m, q, o)
				a = m.M
				e = base.F64_neg(O)
			}
		} else {
			e = base.F64_sub(c, c)
		}
	} else {
		if u(s) < 1045430272 {
			e = c
		} else {
			J = Fn11985(m, c, d(0), 0)
			a = m.M
			e = J
		}
	}
	m.G0 = g + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = base.F64_mul(base.F64_add(c, e), d(0.5))
	P = Fn42012(m, k+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		return
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = P
	m.G0 = k + 16
	return
}
func Fn42955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, n, o, q, r, c, h, s i
	var k, t, w, e, x, f, g, y, z, A, B, b, C d
	l = base.AtomicLoad32_8u(m, i(0), i(18376400))
	if l&1 != 0 {
		goto b
	}
	n = Fn8947(m, 18376400)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if n == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18376392, 8))) = 4604180019048437077
	Fn8949(m, 18376400)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
b:
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = k
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, 0, 18376392, 8)))
	e = base.F64_mul(k, w)
	r = m.G0
	c = r - 16
	m.G0 = c
	h = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(h) {
		goto d
	}
	if u(h) < 1044816030 {
		b = d(1)
		goto a
	}
	x = Fn11982(m, e, d(0))
	a = m.M
	b = x
a:
	m.G0 = c + 16
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(C, base.F64_mul(t, b))
	return
c:
	return
d:
	if !(u(h) < 2146435072) {
		b = base.F64_sub(e, e)
		goto a
	}
	s = Fn11984(m, e, c)
	a = m.M
	f = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	g = *D(p.Add(a, u(c)))
	switch s & 3 {
	default:
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	}
	y = Fn11982(m, g, f)
	a = m.M
	b = y
	goto a
g:
	B = Fn11985(m, g, f, 1)
	a = m.M
	b = B
	goto a
f:
	A = Fn11982(m, g, f)
	a = m.M
	b = base.F64_neg(A)
	goto a
e:
	z = Fn11985(m, g, f, 1)
	a = m.M
	b = base.F64_neg(z)
	goto a
}
func Fn43036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, q, r, s, d, b, t, e, f, g, w, h, j, x, k i
	var c, y, z, A, l i
	_, _, _ = q, t, y
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, v(u(l0))+4))
	q = Fn43037(m, l0, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return 0
	}
	s = *I(p.Add(a, v(u(l0))+8))
	d = l0 + 8
	b = *I(p.Add(a, v(u(l0))+4))
	t = base.B2i32(b < 0)
	if b < 0 {
		e = s
	} else {
		e = d
	}
	if o < 0 {
		f = n
	} else {
		f = d
	}
	g = l1 - f
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b < 0 {
		h = w
	} else {
		h = b
	}
	j = e + h<<2
	x = m.G0
	k = 16
	c = x - k
	m.G0 = c
	Fn43039(m, c+8, e+g, j+-4, j)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	m.G0 = c + k
	z = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, v(u(l0))+4))
	if A < 0 {
		l = z
	} else {
		l = d
	}
	return l + g
}
func Fn43744(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, d, e, x, b, o, q, r, y, s, f, g, z i
	var h, t, w, A, B, C, j i
	_ = x
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if k != 0 {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		l = l0 + 4
		n = l
		d = k
		for {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
			x = base.B2i32(u(e) < u(c))
			if u(e) < u(c) {
				b = n
			} else {
				b = d
			}
			if u(e) < u(c) {
				o = 4
			} else {
				o = 0
			}
			q = *I(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 4)))
			if q != 0 {
				n = b
				d = q
				continue
			}
			break
			break
		}
		r = 0
		if b == l {
			j = r
		} else {
			y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
			if u(c) < u(y) {
				j = r
			} else {
				s = *I(p.Add(a, v(u(b))+4))
				if s != 0 {
					h = s
					for {
						t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
						if t != 0 {
							h = t
							continue
						}
						break
						break
					}
					w = h
				} else {
					f = b
					for {
						g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
						z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
						if f != z {
							f = g
							continue
						}
						break
						break
					}
					w = g
				}
				A = *I(p.Add(a, u(l0)))
				if A != b {
				} else {
					*I(p.Add(a, u(l0))) = w
				}
				B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				*I(p.Add(a, v(u(l0))+8)) = B + -1
				C = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, C, b)
				a = m.M
				Fn9018(m, b, 20)
				a = m.M
				j = 1
			}
		}
		return j
	}
	return 0
}
func Fn44410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, k, f, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 4)))
	if b == 254 {
		h = 254
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4))) = h
		*I(p.Add(a, u(l1))) = 0
		j = h
	} else {
		if b < 1 {
		} else {
			c = l0 + 264
			d = l1
			e = b
			for {
				k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = k
				f = 4
				g = e + -1
				if g != 0 {
					c = c + f
					d = d + f
					e = g
					continue
				}
				break
				break
			}
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4))) = b
		j = b
	}
	return j & 255
}
func Fn44411(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, k, f, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	if b == 254 {
		h = 254
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4))) = h
		*I(p.Add(a, u(l1))) = 0
		j = h
	} else {
		if b < 1 {
		} else {
			c = l0 + 136
			d = l1
			e = b
			for {
				k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = k
				f = 4
				g = e + -1
				if g != 0 {
					c = c + f
					d = d + f
					e = g
					continue
				}
				break
				break
			}
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4))) = b
		j = b
	}
	return j & 255
}
func Fn44663(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var j, k, l, n, c, b, d, o, e, f, g, h i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, l1+8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	if k == 0 {
		h = 0
	} else {
		n = *I(p.Add(a, u(l1)))
		c = 0
		b = c
		d = c
		for {
			o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+b)), 0, 1))))
			e = 1
			f = d + i(u((32-base.I32_clz(o))&255*575)>>12) + e
			g = b + e
			if g != 16 {
				b = g
				d = f
				continue
			}
			break
			break
		}
		h = i(u((64-base.I32_wrap_i64(base.I64_clz(l0)))*575)>>12) + f + 1
	}
	return h
}
func Fn44729(m *base.Module) int32 {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18380608))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18380608)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn44730(m, 18380432)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 18760, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18380608)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return 18380432
a:
	return 0
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18380608)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn44766(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, b, d, e, h, g i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = l1 + 4
	if f == c {
	} else {
		b = f
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			e = *I(p.Add(a, u(b)))
			if e == 0 {
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = d
			}
			if d == 0 {
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = e
			}
			*J(p.Add(a, u(b))) = 0
			h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
			Fn9058(m, h)
			a = m.M
			Fn9018(m, b, 12)
			a = m.M
			g = *I(p.Add(a, u(l1)))
			if g != c {
				b = g
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, u(l1))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = l1
	return
}
func Fn44815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, d, e, b, f, j, k, l, n, o, g, q, c i
	if l1 == 0 {
		c = l1
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 4)))
	d = l0 + 516
	if h == d {
		c = l1
		goto a
	}
	e = l0 + 512
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if b == d {
		c = l1
		goto a
	}
	if b == 0 {
		c = l1
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17710968, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i) i)(m, f, j, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if n != 0 {
		e = b + 4
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	q = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = q
	c = g
a:
	return c
c:
	return 0
}
func Fn44962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var o u
	a := m.M
	var j, q, r, s, t, k, f, w, d, c, x, l, g, n, h, y i
	var z, e, A i
	_, _ = s, z
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if j != 0 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = q + l1<<2 + -4
a:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	return A
c:
	if l2 == 0 {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		e = r + l1<<2 + -4
		goto a
	}
	s = Fn9559(m, j+4, 0)
	a = m.M
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = t + l1<<2 + -4
	f = *I(p.Add(a, u(l0)))
	if f == 0 {
		e = k
		goto a
	}
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(w)
	d = f + 4
d:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	l = 0
	g = c & 2147483647
	if g == 1 {
		goto e
	}
	n = c + -1
f:
	if g == 2147483647 {
		goto g
	}
	h = n
h:
	y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c), base.Ui32(h)))
	if c != y {
		goto d
	}
	if h != 0 {
		goto b
	}
	if x != 0 {
		goto i
	}
	if -1 < c {
		goto b
	}
i:
	z = Fn9368(m, d, g)
	a = m.M
b:
	e = k
	goto a
e:
	n = l
	goto f
g:
	h = l
	goto h
}
func Fn44988(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, j, d, e, k, l, n, f, o, g i
	h = m.G0
	c = h - 16
	m.G0 = c
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 540, 4)))
	d = *I(p.Add(a, v(u(l0))+532))
	if d < 0 {
		goto c
	}
	e = d
d:
	if u(l1+1) <= u(e) {
		g = 0
		goto e
	}
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(k)
	l = Fn44989(m, l0+528, c+15)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	f = 0
	Fn52178(m, 1041, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 2
e:
	m.G0 = c + 16
	return g
c:
	e = j
	goto d
a:
	return 0
}
func Fn45050(m *base.Module, l0 int32) {
	a := m.M
	var K, L, N, k, O, P, Q, c, l, R, n, o, q, d, S, r i
	var T, s, e, U, f, t, w, x, y, z, V, A, W, g, h, X i
	var C, D, E, F, Y, Z i
	var G, H j
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if K == -2147483648 {
		goto c
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 30, 1))))
	N = L + -1
	*B(p.Add(a, v(u(l0))+30)) = b(N)
	k = *I(p.Add(a, v(u(l0))+12))
	if k == 0 {
		goto d
	}
	O = *I(p.Add(a, v(u(l0))+16))
	Fn9018(m, k, O<<3)
	a = m.M
	*I(p.Add(a, v(u(l0))+12)) = 0
d:
	*J(p.Add(a, v(u(l0))+16)) = 0
	Fn43699(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = m.G0
	c = Q - 16
	m.G0 = c
	l = *I(p.Add(a, v(u(l0))+12))
	if l == 0 {
		goto b
	}
	R = *I(p.Add(a, v(u(l0))+16))
	n = R << 3
	if n == 0 {
		goto b
	}
	base.MemoryFill(m, l, i(0), n)
b:
	o = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, u(l0)))
	if o == q {
		goto e
	}
	d = 0
f:
	S = *I(p.Add(a, u(l0)))
	Fn43797(m, c+8, l0, S+d<<4)
	a = m.M
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	T = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = T + s<<3
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if U != 0 {
		goto g
	}
	C = e
	D = r
	E = d
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = base.I64_extend_i32_u(E)<<32 | base.I64_extend_i32_u(D)
	F = d + 1
	if F != (o-q)>>4 {
		d = F
		goto f
	}
e:
	m.G0 = c + 16
	return
c:
	Y = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = Y + -16
	Fn16609(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	f = e
	t = r
	w = s
	x = d
i:
	G = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	H = 32
	*J(p.Add(a, u(f))) = base.I64_extend_i32_u(x)<<(uint(H)%64) | base.I64_extend_i32_u(t)
	y = base.I32_wrap_i64(G) + 256
	z = base.I32_wrap_i64(j(v(G) >> (uint(H) % 64)))
	V = *I(p.Add(a, v(u(l0))+12))
	A = w + 1
	W = *I(p.Add(a, v(u(l0))+16))
	if A == W {
		goto j
	}
	g = A
k:
	h = V + g<<3
	X = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if X != 0 {
		f = h
		t = y
		w = g
		x = z
		goto i
	}
	C = h
	D = y
	E = z
	goto h
j:
	g = 0
	goto k
}
func Fn45064(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, q, A, l, B, r, s, g, h, C, o, D, t, c i
	var E, w, j, F, G, k, H, x, y, J, f, K, z, n i
	b = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == b {
		c = b
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = base.I32_popcnt(d)
	if 1 < u(q) {
		goto e
	}
	l = (d + -1) & e
c:
	B = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(B+l<<2)), 0, 4)))
	if r == 0 {
		c = b
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		c = b
		goto a
	}
	g = s
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if h == e {
		goto g
	}
	if 1 < u(q) {
		goto h
	}
	o = h & (d + -1)
d:
	if o != l {
		c = b
		goto a
	}
i:
	t = *I(p.Add(a, u(g)))
	if t != 0 {
		g = t
		goto f
	}
	c = b
a:
	if c == 0 {
		n = b
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = c
j:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if j == 0 {
		goto k
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	if F == E {
		w = j
		goto j
	}
k:
	if c == j {
		n = b
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = c
l:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if H == G {
		goto m
	}
	x = *I(p.Add(a, u(k)))
	if x != j {
		k = x
		goto l
	}
	n = b
b:
	return n
e:
	if u(e) < u(d) {
		l = e
		goto c
	}
	A = base.I32_rem_u_s(e, d)
	l = A
	goto c
g:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if D != e {
		goto i
	}
	c = g
	goto a
h:
	if u(h) < u(d) {
		o = h
		goto d
	}
	C = base.I32_rem_u_s(h, d)
	o = C
	goto d
m:
	y = 0
	J = m.G0
	f = J - 16
	m.G0 = f
	K = *I(p.Add(a, u(k)))
	Fn45081(m, f+4, l0, k)
	a = m.M
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(f))+4)) = y
	if z == y {
		goto n
	}
	Fn45079(m, f+8, z)
	a = m.M
n:
	m.G0 = f + 16
	n = K
	goto b
}
func Fn45232(m *base.Module) int32 {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18381652))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18381652)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn45233(m, 18381604)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 18863, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18381652)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return 18381604
a:
	return 0
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18381652)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn45322(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11015732
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+36))
		d = *I(p.Add(a, v(u(l0))+44))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(l0))+31)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(l0))+20))
		g = *I(p.Add(a, v(u(l0))+28))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	h = i(*S(p.Add(a, v(u(l0))+19)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+8))
		k = *I(p.Add(a, v(u(l0))+16))
		Fn9018(m, j, k&2147483647)
		a = m.M
	}
	return l0
}
func Fn45374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, c, k, l, n, d, b, o, q, r, s, t, w, x, y, z i
	var A, B, C, e, f, g i
	var D j
	h = m.G0
	if l1 == l2 {
		g = l3
		goto a
	}
	c = 0
b:
	k = Fn45317(m, l3+c, l1+c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	f = c + 56
	if l1+f != l2 {
		c = f
		goto b
	}
	g = k + 56
a:
	return g
c:
	n = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	if c == 0 {
		goto d
	}
	d = c
e:
	b = l3 + -56 + d
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 55, 1))))
	if -1 < o {
		goto f
	}
	q = *I(p.Add(a, v(u(b))+44))
	r = *I(p.Add(a, v(u(b))+52))
	Fn9018(m, q, r&2147483647)
	a = m.M
f:
	s = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < s {
		goto g
	}
	t = *I(p.Add(a, v(u(b))+28))
	w = *I(p.Add(a, v(u(b))+36))
	Fn9018(m, t, w&2147483647)
	a = m.M
g:
	x = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < x {
		goto h
	}
	y = *I(p.Add(a, v(u(b))+12))
	z = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, y, z&2147483647)
	a = m.M
h:
	A = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < A {
		goto i
	}
	B = *I(p.Add(a, u(b)))
	C = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, B, C&2147483647)
	a = m.M
i:
	e = d + -56
	if e != 0 {
		d = e
		goto e
	}
d:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	return 0
}
func Fn45501(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, g, h, j, l, n, c, o i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if d != 1 {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 5172, 1))))
	if e != 1 {
		goto b
	}
	f = 0
	*B(p.Add(a, v(u(l1))+v(k[30]))) = b(f)
b:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 5173, 1))))
	if g != 1 {
		goto c
	}
	h = 0
	*B(p.Add(a, v(u(l1))+v(k[31]))) = b(h)
c:
	j = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	m.T0[l].(func(*base.Module, i))(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	c = 0
	*B(p.Add(a, v(u(l0))+8)) = b(c)
	o = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4))) = c
a:
	return
d:
	return
}
func Fn45640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, c, f, d, g, h, j, k, l, n i
	_, _, _ = h, j, n
	e = m.G0
	b = e - 16
	m.G0 = b
	c = l0 + 4
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if f&15 != 0 {
		goto b
	}
	d = 0
	g = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if g == d {
		goto c
	}
b:
	h = Fn9547(m, c, 0)
	a = m.M
c:
	if l1 != 1 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l3
	*I(p.Add(a, u(b))) = 1023
	j = Fn9423(m, l0+36, 1024, 172435, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn45625(m, l0+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	n = Fn9550(m, c)
	a = m.M
	m.G0 = b + 16
	return
a:
	return
}
func Fn45647(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var c, d, e, b, f, g, h, l, n, o i
	var q j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 14200, 4)))
	*I(p.Add(a, v(u(l0))+v(k[32]))) = c & -2
	d = *I(p.Add(a, v(u(l0))+v(k[33])))
	if d == 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+v(k[37])))
	if e == 0 {
		goto c
	}
b:
	b = *I(p.Add(a, v(u(l0))+1492))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1442, 1))))
	if f&16 != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 6544, 4)))
	h = *I(p.Add(a, v(u(l0))+v(k[36])))
	if g|h != 0 {
		goto a
	}
d:
	n = Fn45642(m, l0, l1, 1, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	return n
a:
	q = *J(p.Add(a, v(u(l0))+v(k[34])))
	*J(p.Add(a, v(u(l0))+v(k[35]))) = q
	return 0
c:
	l = *I(p.Add(a, v(u(l0))+v(k[36])))
	if l == 0 {
		goto d
	}
	goto a
e:
	return 0
}
func Fn45701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, C, d, D, l, E, c, n, F, e, f, G, H, o, K i
	var q, L, r, N, s, t, O, P, Q, g, R, w i
	var h, x, y, S j
	_, _, _ = F, Q, R
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(14804), 4)))))
	if z == 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 14256, 4)))
	C = *I(p.Add(a, v(u(l0))+v(k[38])))
	if C < 0 {
		goto c
	}
	d = l0 + 14256
d:
	if d == 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 14800, 4)))
	l = 536
	base.MemoryCopy(m, l1, d+D*l, l)
e:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16080, 4)))
	if E != 3 {
		goto f
	}
	c = *I(p.Add(a, v(u(l0))+v(k[39])))
	n = c + 8500
	F = Fn9546(m, n)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if e == 0 {
		goto g
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8560, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	H = *I(p.Add(a, v(u(f))+4))
	if H < 0 {
		goto h
	}
	o = f + 8
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	q = o + K*136 + 40
j:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16084, 1))))
	if L != 0 {
		goto k
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12916, 4)))
	N = *I(p.Add(a, v(u(c))+v(k[33])))
	if u(N) <= u(r) {
		goto l
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 12920, 8)))
	if v(h) < v(x) {
		goto m
	}
	y = h
n:
	*J(p.Add(a, v(u(c))+v(k[40]))) = y
l:
	s = 1
	*B(p.Add(a, v(u(l0))+v(k[41]))) = b(s)
	*I(p.Add(a, v(u(c))+v(k[42]))) = r + s
k:
	if e == 0 {
		goto o
	}
	t = 0
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12916, 4)))
	P = *I(p.Add(a, v(u(c))+v(k[33])))
	if O != P {
		g = t
		goto b
	}
	S = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 12920, 8)))
	if v(h) <= v(S) {
		g = t
		goto b
	}
o:
	*I(p.Add(a, v(u(l0))+v(k[43]))) = 4
	Q = Fn9517(m, l0+14852)
	a = m.M
	g = 1
b:
	R = Fn9550(m, n)
	a = m.M
	if g != 0 {
		w = 1
		goto p
	}
f:
	w = 0
p:
	return w
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
	goto e
c:
	d = A
	goto d
g:
	q = l0 + 14944
	goto j
h:
	o = G
	goto i
m:
	y = x
	goto n
}
func Fn45709(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, h, j, d, k, l, n, o, q, e, r, s, t, w i
	var b i
	c = 0
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1496, 1))))
	if f != 1 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 14904, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 5248, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 10272, 1))))
	if j != 0 {
		b = c
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+1508))
	k = *I(p.Add(a, base.MemoryEA(m, 0, 17708152, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = k
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 36, 4)))
	o = m.T0[n].(func(*base.Module, i, i) i)(m, l0, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o != 0 {
		b = 1
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+1508))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	t = m.T0[s].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	b = base.B2i32(t != 0)
a:
	return b
b:
	return 0
}
func Fn46585(m *base.Module) int32 {
	a := m.M
	var d, e, f, b, g, h, l i
	var c j
	_ = g
	d = base.AtomicLoad32_8u(m, i(0), i(18385320))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18385320)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	b = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18385312, 8))) = c
	*J(p.Add(a, k[44])) = c
	*I(p.Add(a, k[45])) = 18385312
	*I(p.Add(a, k[46])) = b
	g = Fn9255(m, 19171, b, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn8949(m, 18385320)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	return 18385296
a:
	return 0
}
func Fn46588(m *base.Module) int32 {
	a := m.M
	var d, e, f, b, g, h, l i
	var c j
	_ = g
	d = base.AtomicLoad32_8u(m, i(0), i(18385348))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18385348)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	b = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18385340, 8))) = c
	*J(p.Add(a, k[47])) = c
	*I(p.Add(a, k[48])) = 18385340
	*I(p.Add(a, k[49])) = b
	g = Fn9255(m, 19172, b, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn8949(m, 18385348)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	return 18385324
a:
	return 0
}
func Fn46591(m *base.Module) int32 {
	a := m.M
	var d, e, f, b, g, h, l i
	var c j
	_ = g
	d = base.AtomicLoad32_8u(m, i(0), i(18385376))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18385376)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	b = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18385368, 8))) = c
	*J(p.Add(a, k[50])) = c
	*I(p.Add(a, k[51])) = 18385368
	*I(p.Add(a, k[52])) = b
	g = Fn9255(m, 19173, b, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn8949(m, 18385376)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	return 18385352
a:
	return 0
}
func Fn46663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var af, l, j, N, e, n, O, w, ag, x, y, ah, z, P, A, ai i
	var C, D, Q, c, o, E, q, R, S, T, U, F, G, H, aj, K i
	var V, r, ak, W, d, s, L, t, X, Y, Z, aa, f, g, h, ab i
	var k, al, am, an, ao, ac, ap, aq, ad, ae i
	af = m.G0
	l = af - 16
	m.G0 = l
	j = l + 12
	N = l + 8
	e = l1 + 4
	if l2 == e {
		goto f
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if u(O) <= u(n) {
		goto g
	}
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if l2 == ag {
		D = l2
		goto h
	}
	if w != 0 {
		goto i
	}
	x = l2
j:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if x == ah {
		x = y
		goto j
	}
	A = y
k:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if u(C) <= u(ai) {
		goto l
	}
	D = A
h:
	if w != 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = l2
	h = l2
b:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if ab != 0 {
		ad = ab
		ae = 0
		goto n
	}
	k = Fn9012(m, 20)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto o
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4))) = am
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	*J(p.Add(a, u(k))) = 0
	*I(p.Add(a, v(u(k))+8)) = an
	*I(p.Add(a, u(h))) = k
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if ac == 0 {
		goto p
	}
	*I(p.Add(a, u(l1))) = ac
p:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn13373(m, ap, k)
	a = m.M
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = aq + 1
	ad = k
	ae = 1
n:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(ae)
	*I(p.Add(a, u(l0))) = ad
	m.G0 = l + 16
	return
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = f
	h = g
	goto b
c:
	f = e
	g = e
	goto a
g:
	if u(n) <= u(O) {
		goto q
	}
	F = *I(p.Add(a, v(u(l2))+4))
	if F != 0 {
		goto r
	}
	G = l2
s:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if G != aj {
		G = H
		goto s
	}
	r = H
t:
	if r == e {
		goto u
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	if u(ak) <= u(n) {
		goto v
	}
u:
	if F != 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = l2
	h = l2 + 4
	goto b
l:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if Q == 0 {
		goto c
	}
	o = Q
	q = e
	c = o
	E = q
d:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(R) <= u(C) {
		goto x
	}
	S = *I(p.Add(a, u(c)))
	if S != 0 {
		o = S
		q = c
		c = o
		E = q
		goto d
	}
	f = c
	g = c
	goto a
i:
	z = w
y:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if P != 0 {
		z = P
		goto y
	}
	A = z
	goto k
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = D
	h = D + 4
	goto b
x:
	if u(C) <= u(R) {
		f = c
		g = E
		goto a
	}
	T = c + 4
	U = *I(p.Add(a, v(u(c))+4))
	if U != 0 {
		o = U
		q = T
		c = o
		E = q
		goto d
	}
	f = c
	g = T
	goto a
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = l2
	h = N
	goto b
r:
	K = F
z:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if V != 0 {
		K = V
		goto z
	}
	r = K
	goto t
v:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if W == 0 {
		goto c
	}
	s = W
	t = e
	d = s
	L = t
e:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if u(X) <= u(n) {
		goto A
	}
	Y = *I(p.Add(a, u(d)))
	if Y == 0 {
		f = d
		g = d
		goto a
	}
	s = Y
	t = d
	d = s
	L = t
	goto e
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = r
	h = r
	goto b
A:
	if u(n) <= u(X) {
		f = d
		g = L
		goto a
	}
	Z = d + 4
	aa = *I(p.Add(a, v(u(d))+4))
	if aa == 0 {
		f = d
		g = Z
		goto a
	}
	s = aa
	t = Z
	d = s
	L = t
	goto e
o:
	return
}
func Fn46911(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q i
	var r j
	e = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1764, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(b))+1764)) = f
	d = Fn47907(m, b, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 144, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn46912(m, l0, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*I(p.Add(a, v(u(b))+1764)) = c
	return d
a:
	q = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1764, 4))) = c
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	return 0
}
func Fn46929(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q i
	var r j
	e = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1764, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(b))+1764)) = f
	d = Fn47912(m, b, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 192, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn46930(m, l0, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*I(p.Add(a, v(u(b))+1764)) = c
	return d
a:
	q = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1764, 4))) = c
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	return 0
}
func Fn46949(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q i
	var r j
	e = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1764, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(b))+1764)) = f
	d = Fn47881(m, b, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 76, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn46950(m, l0, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*I(p.Add(a, v(u(b))+1764)) = c
	return d
a:
	q = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1764, 4))) = c
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	return 0
}
func Fn46962(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q i
	var r j
	e = m.G0
	b = *I(p.Add(a, base.MemoryEA32(m, u(l0), 132, 136)))
	c = *I(p.Add(a, base.MemoryEA32(m, u(b), 1764, 1768)))
	f = *I(p.Add(a, base.MemoryEA32(m, 0, 14841516, 14841520)))
	*I(p.Add(a, v(u(b))+1764)) = f
	d = Fn47861(m, b, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA32(m, u(l1), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA32(m, u(h), 412, 416)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn46963(m, l0, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*I(p.Add(a, v(u(b))+1764)) = c
	return d
a:
	q = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA32(m, u(b), 1764, 1768))) = c
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	return 0
}
func Fn46987(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q i
	var r j
	e = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1764, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(b))+1764)) = f
	d = Fn47916(m, b, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 112, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn46988(m, l0, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*I(p.Add(a, v(u(b))+1764)) = c
	return d
a:
	q = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1764, 4))) = c
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	return 0
}
func Fn46998(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q i
	var r j
	e = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1764, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(b))+1764)) = f
	d = Fn47865(m, b, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 236, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn46999(m, l0, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*I(p.Add(a, v(u(b))+1764)) = c
	return d
a:
	q = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1764, 4))) = c
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	return 0
}
func Fn47019(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q i
	var r j
	e = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1764, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(b))+1764)) = f
	d = Fn47887(m, b, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 276, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn47020(m, l0, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*I(p.Add(a, v(u(b))+1764)) = c
	return d
a:
	q = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1764, 4))) = c
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	return 0
}
func Fn47033(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q i
	var r j
	e = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1764, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(b))+1764)) = f
	d = Fn47901(m, b, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 292, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn47034(m, l0, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*I(p.Add(a, v(u(b))+1764)) = c
	return d
a:
	q = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1764, 4))) = c
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	return 0
}
func Fn47039(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q i
	var r j
	e = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1764, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(b))+1764)) = f
	d = Fn47903(m, b, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 204, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn47040(m, l0, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*I(p.Add(a, v(u(b))+1764)) = c
	return d
a:
	q = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1764, 4))) = c
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	return 0
}
func Fn47067(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q i
	var r j
	e = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1764, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(b))+1764)) = f
	d = Fn47893(m, b, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 80, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn47068(m, l0, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*I(p.Add(a, v(u(b))+1764)) = c
	return d
a:
	q = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1764, 4))) = c
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	return 0
}
func Fn47183(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, c, k, t, b, l, n, o, q, d, e, w, f, r, s i
	var x, y, z, g i
	_ = t
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		j = l0 + 4
		c = h
		k = j
		for {
			t = base.B2i32(u(c+16) < u(l1))
			if u(c+16) < u(l1) {
				b = k
			} else {
				b = c
			}
			if u(c+16) < u(l1) {
				l = 4
			} else {
				l = 0
			}
			n = *I(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 4)))
			if n != 0 {
				c = n
				k = b
				continue
			}
			break
			break
		}
		o = 0
		if b == j {
			g = o
		} else {
			if u(l1) < u(b+16) {
				g = o
			} else {
				q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
				if q != 0 {
					f = q
					for {
						r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
						if r != 0 {
							f = r
							continue
						}
						break
						break
					}
					s = f
				} else {
					d = b
					for {
						e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
						w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
						if d != w {
							d = e
							continue
						}
						break
						break
					}
					s = e
				}
				x = *I(p.Add(a, u(l0)))
				if x != b {
				} else {
					*I(p.Add(a, u(l0))) = s
				}
				y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				*I(p.Add(a, v(u(l0))+12)) = y + -1
				z = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, z, b)
				a = m.M
				Fn9058(m, b)
				a = m.M
				g = 1
			}
		}
		return g
	}
	return 0
}
func Fn47195(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, c, k, t, b, l, n, o, q, d, e, w, f, r, s i
	var x, y, z, g i
	_ = t
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		j = l0 + 4
		c = h
		k = j
		for {
			t = base.B2i32(u(c+16) < u(l1))
			if u(c+16) < u(l1) {
				b = k
			} else {
				b = c
			}
			if u(c+16) < u(l1) {
				l = 4
			} else {
				l = 0
			}
			n = *I(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 4)))
			if n != 0 {
				c = n
				k = b
				continue
			}
			break
			break
		}
		o = 0
		if b == j {
			g = o
		} else {
			if u(l1) < u(b+16) {
				g = o
			} else {
				q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
				if q != 0 {
					f = q
					for {
						r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
						if r != 0 {
							f = r
							continue
						}
						break
						break
					}
					s = f
				} else {
					d = b
					for {
						e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
						w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
						if d != w {
							d = e
							continue
						}
						break
						break
					}
					s = e
				}
				x = *I(p.Add(a, u(l0)))
				if x != b {
				} else {
					*I(p.Add(a, u(l0))) = s
				}
				y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				*I(p.Add(a, v(u(l0))+12)) = y + -1
				z = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, z, b)
				a = m.M
				Fn9058(m, b)
				a = m.M
				g = 1
			}
		}
		return g
	}
	return 0
}
func Fn47207(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, c, k, t, b, l, n, o, q, d, e, w, f, r, s i
	var x, y, z, g i
	_ = t
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		j = l0 + 4
		c = h
		k = j
		for {
			t = base.B2i32(u(c+16) < u(l1))
			if u(c+16) < u(l1) {
				b = k
			} else {
				b = c
			}
			if u(c+16) < u(l1) {
				l = 4
			} else {
				l = 0
			}
			n = *I(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 4)))
			if n != 0 {
				c = n
				k = b
				continue
			}
			break
			break
		}
		o = 0
		if b == j {
			g = o
		} else {
			if u(l1) < u(b+16) {
				g = o
			} else {
				q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
				if q != 0 {
					f = q
					for {
						r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
						if r != 0 {
							f = r
							continue
						}
						break
						break
					}
					s = f
				} else {
					d = b
					for {
						e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
						w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
						if d != w {
							d = e
							continue
						}
						break
						break
					}
					s = e
				}
				x = *I(p.Add(a, u(l0)))
				if x != b {
				} else {
					*I(p.Add(a, u(l0))) = s
				}
				y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				*I(p.Add(a, v(u(l0))+12)) = y + -1
				z = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, z, b)
				a = m.M
				Fn9058(m, b)
				a = m.M
				g = 1
			}
		}
		return g
	}
	return 0
}
func Fn47219(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, c, k, t, b, l, n, o, q, d, e, w, f, r, s i
	var x, y, z, g i
	_ = t
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		j = l0 + 4
		c = h
		k = j
		for {
			t = base.B2i32(u(c+16) < u(l1))
			if u(c+16) < u(l1) {
				b = k
			} else {
				b = c
			}
			if u(c+16) < u(l1) {
				l = 4
			} else {
				l = 0
			}
			n = *I(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 4)))
			if n != 0 {
				c = n
				k = b
				continue
			}
			break
			break
		}
		o = 0
		if b == j {
			g = o
		} else {
			if u(l1) < u(b+16) {
				g = o
			} else {
				q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
				if q != 0 {
					f = q
					for {
						r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
						if r != 0 {
							f = r
							continue
						}
						break
						break
					}
					s = f
				} else {
					d = b
					for {
						e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
						w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
						if d != w {
							d = e
							continue
						}
						break
						break
					}
					s = e
				}
				x = *I(p.Add(a, u(l0)))
				if x != b {
				} else {
					*I(p.Add(a, u(l0))) = s
				}
				y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				*I(p.Add(a, v(u(l0))+12)) = y + -1
				z = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, z, b)
				a = m.M
				Fn9058(m, b)
				a = m.M
				g = 1
			}
		}
		return g
	}
	return 0
}
func Fn47231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, c, k, t, b, l, n, o, q, d, e, w, f, r, s i
	var x, y, z, g i
	_ = t
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		j = l0 + 4
		c = h
		k = j
		for {
			t = base.B2i32(u(c+16) < u(l1))
			if u(c+16) < u(l1) {
				b = k
			} else {
				b = c
			}
			if u(c+16) < u(l1) {
				l = 4
			} else {
				l = 0
			}
			n = *I(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 4)))
			if n != 0 {
				c = n
				k = b
				continue
			}
			break
			break
		}
		o = 0
		if b == j {
			g = o
		} else {
			if u(l1) < u(b+16) {
				g = o
			} else {
				q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
				if q != 0 {
					f = q
					for {
						r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
						if r != 0 {
							f = r
							continue
						}
						break
						break
					}
					s = f
				} else {
					d = b
					for {
						e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
						w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
						if d != w {
							d = e
							continue
						}
						break
						break
					}
					s = e
				}
				x = *I(p.Add(a, u(l0)))
				if x != b {
				} else {
					*I(p.Add(a, u(l0))) = s
				}
				y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				*I(p.Add(a, v(u(l0))+12)) = y + -1
				z = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, z, b)
				a = m.M
				Fn9058(m, b)
				a = m.M
				g = 1
			}
		}
		return g
	}
	return 0
}
func Fn47243(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, c, k, t, b, l, n, o, q, d, e, w, f, r, s i
	var x, y, z, g i
	_ = t
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		j = l0 + 4
		c = h
		k = j
		for {
			t = base.B2i32(u(c+16) < u(l1))
			if u(c+16) < u(l1) {
				b = k
			} else {
				b = c
			}
			if u(c+16) < u(l1) {
				l = 4
			} else {
				l = 0
			}
			n = *I(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 4)))
			if n != 0 {
				c = n
				k = b
				continue
			}
			break
			break
		}
		o = 0
		if b == j {
			g = o
		} else {
			if u(l1) < u(b+16) {
				g = o
			} else {
				q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
				if q != 0 {
					f = q
					for {
						r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
						if r != 0 {
							f = r
							continue
						}
						break
						break
					}
					s = f
				} else {
					d = b
					for {
						e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
						w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
						if d != w {
							d = e
							continue
						}
						break
						break
					}
					s = e
				}
				x = *I(p.Add(a, u(l0)))
				if x != b {
				} else {
					*I(p.Add(a, u(l0))) = s
				}
				y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				*I(p.Add(a, v(u(l0))+12)) = y + -1
				z = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, z, b)
				a = m.M
				Fn9058(m, b)
				a = m.M
				g = 1
			}
		}
		return g
	}
	return 0
}
func Fn47255(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, c, k, t, b, l, n, o, q, d, e, w, f, r, s i
	var x, y, z, g i
	_ = t
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		j = l0 + 4
		c = h
		k = j
		for {
			t = base.B2i32(u(c+16) < u(l1))
			if u(c+16) < u(l1) {
				b = k
			} else {
				b = c
			}
			if u(c+16) < u(l1) {
				l = 4
			} else {
				l = 0
			}
			n = *I(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 4)))
			if n != 0 {
				c = n
				k = b
				continue
			}
			break
			break
		}
		o = 0
		if b == j {
			g = o
		} else {
			if u(l1) < u(b+16) {
				g = o
			} else {
				q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
				if q != 0 {
					f = q
					for {
						r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
						if r != 0 {
							f = r
							continue
						}
						break
						break
					}
					s = f
				} else {
					d = b
					for {
						e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
						w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
						if d != w {
							d = e
							continue
						}
						break
						break
					}
					s = e
				}
				x = *I(p.Add(a, u(l0)))
				if x != b {
				} else {
					*I(p.Add(a, u(l0))) = s
				}
				y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				*I(p.Add(a, v(u(l0))+12)) = y + -1
				z = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, z, b)
				a = m.M
				Fn9058(m, b)
				a = m.M
				g = 1
			}
		}
		return g
	}
	return 0
}
func Fn47267(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, c, k, t, b, l, n, o, q, d, e, w, f, r, s i
	var x, y, z, g i
	_ = t
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		j = l0 + 4
		c = h
		k = j
		for {
			t = base.B2i32(u(c+16) < u(l1))
			if u(c+16) < u(l1) {
				b = k
			} else {
				b = c
			}
			if u(c+16) < u(l1) {
				l = 4
			} else {
				l = 0
			}
			n = *I(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 4)))
			if n != 0 {
				c = n
				k = b
				continue
			}
			break
			break
		}
		o = 0
		if b == j {
			g = o
		} else {
			if u(l1) < u(b+16) {
				g = o
			} else {
				q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
				if q != 0 {
					f = q
					for {
						r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
						if r != 0 {
							f = r
							continue
						}
						break
						break
					}
					s = f
				} else {
					d = b
					for {
						e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
						w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
						if d != w {
							d = e
							continue
						}
						break
						break
					}
					s = e
				}
				x = *I(p.Add(a, u(l0)))
				if x != b {
				} else {
					*I(p.Add(a, u(l0))) = s
				}
				y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				*I(p.Add(a, v(u(l0))+12)) = y + -1
				z = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, z, b)
				a = m.M
				Fn9058(m, b)
				a = m.M
				g = 1
			}
		}
		return g
	}
	return 0
}
func Fn47279(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, c, k, t, b, l, n, o, q, d, e, w, f, r, s i
	var x, y, z, g i
	_ = t
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		j = l0 + 4
		c = h
		k = j
		for {
			t = base.B2i32(u(c+16) < u(l1))
			if u(c+16) < u(l1) {
				b = k
			} else {
				b = c
			}
			if u(c+16) < u(l1) {
				l = 4
			} else {
				l = 0
			}
			n = *I(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 4)))
			if n != 0 {
				c = n
				k = b
				continue
			}
			break
			break
		}
		o = 0
		if b == j {
			g = o
		} else {
			if u(l1) < u(b+16) {
				g = o
			} else {
				q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
				if q != 0 {
					f = q
					for {
						r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
						if r != 0 {
							f = r
							continue
						}
						break
						break
					}
					s = f
				} else {
					d = b
					for {
						e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
						w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
						if d != w {
							d = e
							continue
						}
						break
						break
					}
					s = e
				}
				x = *I(p.Add(a, u(l0)))
				if x != b {
				} else {
					*I(p.Add(a, u(l0))) = s
				}
				y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				*I(p.Add(a, v(u(l0))+12)) = y + -1
				z = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, z, b)
				a = m.M
				Fn9058(m, b)
				a = m.M
				g = 1
			}
		}
		return g
	}
	return 0
}
func Fn47287(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47288(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47291(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, n, f, E, g, F, q, G, h, H, r, K, c, L, d i
	var s, t, w, k, x, y, z, o, l, A, B i
	var C, D j
	_, _ = F, H
	if l2 == 0 {
		B = l3
	} else {
		e = l1 + 12
		b = l2
		n = l3
		for {
			C = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
			D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
			if v(D) <= v(C) {
				if v(C) <= v(D) {
					f = b + 28
					E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					g = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
					F = base.B2i32(g < 0)
					if g < 0 {
						q = E
					} else {
						q = f
					}
					G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
					h = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
					H = base.B2i32(h < 0)
					if h < 0 {
						r = G
					} else {
						r = e
					}
					K = *I(p.Add(a, v(u(e))+4))
					if h < 0 {
						c = K
					} else {
						c = h
					}
					L = *I(p.Add(a, v(u(f))+4))
					if g < 0 {
						d = L
					} else {
						d = g
					}
					if u(c) < u(d) {
						s = c
					} else {
						s = d
					}
					t = Fn9463(m, q, r, s)
					a = m.M
					if t != 0 {
						k = t
					} else {
						if d == c {
							k = 0
						} else {
							if u(d) < u(c) {
								w = -1
							} else {
								w = 1
							}
							k = w
						}
					}
					x = 0
					y = base.I32_extend8_s(base.B2i32(x < k) - base.B2i32(k < x))
					if y < 0 {
						z = n
					} else {
						z = b
					}
					o = b + i(u(y)>>29)&4
					l = z
				} else {
					o = b
					l = b
				}
			} else {
				o = b + 4
				l = n
			}
			A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
			if A != 0 {
				b = A
				n = l
				continue
			}
			break
			break
		}
		B = l
	}
	return B
}
func Fn47295(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47314(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47315(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47318(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47319(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47333(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47334(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47337(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47338(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47352(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47353(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47356(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47357(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47371(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47428(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47429(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47432(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47433(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47466(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47467(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47470(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47471(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, L, N, aM, O, al, P, aN, aO, Q, am, an, R, ao, t, ap i
	var aP, S, T, aq, e, w, x, ar, as, aQ, y, U, aR, A, aS, at i
	var V, aT, au, W, n, g, av, c, o, aU, aw, q, X, C, aV, ax i
	var ay, aW, Y, d, h, aX, Z, aY, aZ, D, a0, a1, aa, a2, az, a3 i
	var aA, ab, E, a4, aB, ac, k, a5, aC, r, ad, F, a6, a7, aD, ae i
	var G, a8, aE, aF, a9, af, f, z, ba, j, bb, bc, H, bd, be, bf i
	var bg, aG, ag, J, bh, aH, ah, aI, bi, aJ, bj, bk, aK, ai, l, bl i
	var aL, s, aj, K, bm i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aM {
		L = N
		goto l
	}
	P = N
m:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aN != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = P
n:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aO + -1
	Q = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, u(l1)))
	if am == 0 {
		t = l1
		goto o
	}
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		S = l1
		T = am
		goto c
	}
	R = an
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ao != 0 {
		R = ao
		goto p
	}
	t = R
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ap != 0 {
		S = t
		T = ap
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aP
	ar = 1
q:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != as {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != Q {
		goto s
	}
	y = w
	U = 0
d:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aS {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4))) = e
	*I(p.Add(a, u(e))) = at
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	if y == l1 {
		goto x
	}
	au = y
y:
	W = au
t:
	if W == 0 {
		goto b
	}
	if aR&1 == 0 {
		goto b
	}
	if ar == 0 {
		goto z
	}
	n = W
	g = U
A:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if av&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aU = 1
	*B(p.Add(a, v(u(g))+12)) = b(aU)
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aw)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == aw {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aV {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ax = *I(p.Add(a, u(g)))
	if n == ax {
		goto G
	}
	ay = n
H:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	Y = ay
	d = aW
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aX != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aY != 1 {
		az = Z
		goto e
	}
K:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aZ)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a0 != 0 {
		aH = Y
		ah = D
		goto f
	}
L:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a1)
a:
	return P
k:
	O = ak
M:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto M
	}
	P = O
	goto m
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aq
	e = S
	w = T
	x = aq
	ar = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = Q
	U = as
	goto d
s:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = Q
	U = aQ
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	au = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bl)
	aL = 1
	*B(p.Add(a, v(u(l))+12)) = b(aL)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(aL)
	if aj == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
N:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bm {
		goto O
	}
	*I(p.Add(a, u(K))) = s
P:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aK = z
	ai = f
	goto g
b:
	goto a
z:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bk)
	goto b
f:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ah == bi {
		goto Q
	}
	aJ = 0
R:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI+aJ)), 0, 4)))
	n = aH
	g = bj
	goto A
B:
	if av&1 != 0 {
		af = n
		f = g
		goto S
	}
	a7 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a7)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aD)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aD {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
T:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a8 {
		goto U
	}
	*I(p.Add(a, u(G))) = o
V:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aE = *I(p.Add(a, v(u(g))+4))
	if n == aE {
		goto W
	}
	aF = n
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	af = aF
	f = a9
S:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Y
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if ba != 1 {
		goto h
	}
Y:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bb != 1 {
		goto aa
	}
Z:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bc)
	H = *I(p.Add(a, v(u(f))+8))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if bd != 1 {
		goto ab
	}
	if H != af {
		aH = af
		ah = H
		goto f
	}
ab:
	be = 1
	*B(p.Add(a, v(u(H))+12)) = b(be)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	ay = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a5)
	aC = 1
	*B(p.Add(a, v(u(k))+12)) = b(aC)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(aC)
	if ad == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ac:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a6 {
		goto ad
	}
	*I(p.Add(a, u(F))) = r
ae:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a3 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a3)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aA)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aA {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
af:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a4 {
		goto ag
	}
	*I(p.Add(a, u(E))) = h
ah:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aB = d
	ac = h
	goto i
e:
	aB = az
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a2 == 1 {
		goto j
	}
	az = aa
	goto e
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ah
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto ae
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto V
W:
	aF = g
	goto X
aa:
	if z == 0 {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bf != 1 {
		goto h
	}
ai:
	bg = 1
	*B(p.Add(a, v(u(j))+12)) = b(bg)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aG)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aG {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
aj:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bh {
		goto ak
	}
	*I(p.Add(a, u(J))) = j
al:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aK = f
	ai = j
	goto g
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto al
Q:
	aJ = 4
	goto R
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto P
}
func Fn47778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, n, f, E, g, F, q, G, h, H, r, K, c, L, d i
	var s, t, w, k, x, y, z, o, l, A, B i
	var C, D j
	_, _ = F, H
	if l2 == 0 {
		B = l3
	} else {
		e = l1 + 12
		b = l2
		n = l3
		for {
			C = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
			D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
			if v(D) <= v(C) {
				if v(C) <= v(D) {
					f = b + 28
					E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					g = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
					F = base.B2i32(g < 0)
					if g < 0 {
						q = E
					} else {
						q = f
					}
					G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
					h = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
					H = base.B2i32(h < 0)
					if h < 0 {
						r = G
					} else {
						r = e
					}
					K = *I(p.Add(a, v(u(e))+4))
					if h < 0 {
						c = K
					} else {
						c = h
					}
					L = *I(p.Add(a, v(u(f))+4))
					if g < 0 {
						d = L
					} else {
						d = g
					}
					if u(c) < u(d) {
						s = c
					} else {
						s = d
					}
					t = Fn9463(m, q, r, s)
					a = m.M
					if t != 0 {
						k = t
					} else {
						if d == c {
							k = 0
						} else {
							if u(d) < u(c) {
								w = -1
							} else {
								w = 1
							}
							k = w
						}
					}
					x = 0
					y = base.I32_extend8_s(base.B2i32(x < k) - base.B2i32(k < x))
					if y < 0 {
						z = n
					} else {
						z = b
					}
					o = b + i(u(y)>>29)&4
					l = z
				} else {
					o = b
					l = b
				}
			} else {
				o = b + 4
				l = n
			}
			A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
			if A != 0 {
				b = A
				n = l
				continue
			}
			break
			break
		}
		B = l
	}
	return B
}
func Fn47833(m *base.Module) int32 {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18388384))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18388384)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn47834(m, 18385984)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19242, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18388384)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return 18385984
a:
	return 0
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18388384)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn47844(m *base.Module) int32 {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18388480))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18388480)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn47853(m, 18388412)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19243, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18388480)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return 18388412
a:
	return 0
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18388480)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48039(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18388536))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18388536)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18388524, 793932)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19331, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18388536)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18388536)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48046(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18388560))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18388560)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18388548, 792805)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19335, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18388560)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18388560)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g i
	c = l1
	if 2147483640 <= u(c) {
		goto a
	}
	if 10 < u(c) {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(c)
	return l0
a:
	Fn11140(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = c | 7
	e = Fn11139(m, l0, d+1, 0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
		*I(p.Add(a, u(l0))) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d + -2147483647
		return l0
	}
c:
	return 0
}
func Fn48055(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18388584))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18388584)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18388572, 799097)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19339, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18388584)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18388584)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48062(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18388608))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18388608)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18388596, 749432)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19343, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18388608)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18388608)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48069(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18388632))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18388632)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18388620, 799667)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19347, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18388632)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18388632)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48081(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18388672))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18388672)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18388660, 809483)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19355, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18388672)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18388672)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48093(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18388704))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18388704)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18388692, 793072)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19362, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18388704)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18388704)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48100(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18388728))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18388728)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18388716, 803680)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19366, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18388728)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18388728)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48107(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18388752))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18388752)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18388740, 803669)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19370, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18388752)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18388752)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48114(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18388776))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18388776)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18388764, 860809)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19374, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18388776)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18388776)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48121(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18388800))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18388800)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18388788, 800465)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19378, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18388800)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18388800)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48128(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18388824))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18388824)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18388812, 807806)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19382, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18388824)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18388824)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48135(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18388848))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18388848)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18388836, 905564)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19386, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18388848)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18388848)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48142(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18388872))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18388872)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18388860, 945871)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19390, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18388872)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18388872)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48149(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18388896))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18388896)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18388884, 807333)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19394, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18388896)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18388896)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48156(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18388920))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18388920)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18388908, 796287)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19398, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18388920)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18388920)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48163(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18388944))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18388944)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18388932, 798204)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19402, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18388944)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18388944)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48170(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18388968))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18388968)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18388956, 792781)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19406, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18388968)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18388968)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48177(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18388992))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18388992)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18388980, 796657)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19410, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18388992)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18388992)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48199(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18389040))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18389040)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18389028, 802796)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19423, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18389040)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18389040)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48206(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18389064))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18389064)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18389052, 1009076)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19427, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18389064)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18389064)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48213(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18389088))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18389088)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18389076, 799363)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19431, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18389088)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18389088)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48222(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18389120))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18389120)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18389108, 809605)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19436, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18389120)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18389120)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48225(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18389136))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18389136)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18389124, 809374)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19437, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18389136)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18389136)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48241(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18389160))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18389160)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18389148, 800079)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19449, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18389160)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18389160)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48248(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18389184))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18389184)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18389172, 919956)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19453, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18389184)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18389184)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48256(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18389208))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18389208)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18389196, 799416)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19457, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18389208)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18389208)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48263(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18389232))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18389232)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18389220, 804932)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19461, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18389232)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18389232)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48277(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18389272))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18389272)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18389260, 792844)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19471, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18389272)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18389272)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48294(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18389328))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18389328)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18389316, 796551)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19483, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18389328)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18389328)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48301(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18389352))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18389352)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18389340, 945933)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19487, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18389352)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18389352)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48308(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18389376))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18389376)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18389364, 945952)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19491, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18389376)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18389376)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48315(m *base.Module) {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18389400))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18389400)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18389388, 790531)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19495, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18389400)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18389400)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48888(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11060948
	b = l0 + -32
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11060784
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	if -1 < c {
	} else {
		d = *I(p.Add(a, v(u(l0))+8))
		Fn9058(m, d)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 11060364
	*I(p.Add(a, u(b))) = 11060236
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0+-5)), 0, 1))))
	if -1 < e {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-16)), 0, 4)))
		Fn9058(m, f)
		a = m.M
	}
	Fn9058(m, b)
	a = m.M
	return
}
func Fn50454(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11080912
	b = l0 + -32
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11080740
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 15, 1))))
	if -1 < c {
	} else {
		d = *I(p.Add(a, v(u(l0))+4))
		Fn9058(m, d)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 11081208
	*I(p.Add(a, u(b))) = 11081080
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0+-5)), 0, 1))))
	if -1 < e {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-16)), 0, 4)))
		Fn9058(m, f)
		a = m.M
	}
	Fn9058(m, b)
	a = m.M
	return
}
func Fn51050(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, k, l, n i
	var o j
	_, _, _ = f, g, l
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, v(u(l0))+8)) = l0
	*I(p.Add(a, v(u(l0))+4)) = l0
	if b == 0 {
	} else {
		f = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(1))))
	}
	c = 20
	g = Fn29655(m, l0+c, l1+c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		k = i(m.ExcTag)
		o = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = d
		l = Fn15203(m, l0+16)
		a = m.M
		n = m.ExcPending
		if n != 0 {
		} else {
			{
				m.ExcTag = u(k)
				m.ExcVals[0] = v(o)
				m.ExcPending = 1
			}
		}
		return 0
	}
	return l0
}
func Fn51153(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, d, k, e, f, l, c, n, g, o, q, h i
	j = m.G0
	b = j - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if k == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
b:
	c = 11089750
	n = Fn51155(m, l, e, f, c, c, c)
	a = m.M
	if n != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = b + 31
	g = 16
	o = Fn51156(m, d+g, e, f, b+g, b+15)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if o != 0 {
		h = 0
		goto d
	}
a:
	h = 1
d:
	m.G0 = b + 32
	return h
c:
	return 0
}
func Fn51172(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, d, k, e, f, l, c, n, g, o, q, h i
	j = m.G0
	b = j - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if k == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
b:
	c = 11089750
	n = Fn51155(m, l, e, f, c, c, c)
	a = m.M
	if n != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = b + 31
	g = 16
	o = Fn51156(m, d+g, e, f, b+g, b+15)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if o != 0 {
		h = 0
		goto d
	}
a:
	h = 1
d:
	m.G0 = b + 32
	return h
c:
	return 0
}
func Fn51179(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, d, k, e, f, l, c, n, g, o, q, h i
	j = m.G0
	b = j - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if k == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
b:
	c = 11089750
	n = Fn51155(m, l, e, f, c, c, c)
	a = m.M
	if n != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = b + 31
	g = 16
	o = Fn51156(m, d+g, e, f, b+g, b+15)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if o != 0 {
		h = 0
		goto d
	}
a:
	h = 1
d:
	m.G0 = b + 32
	return h
c:
	return 0
}
func Fn51185(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, d, k, e, f, l, c, n, g, o, q, h i
	j = m.G0
	b = j - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if k == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
b:
	c = 11089750
	n = Fn51155(m, l, e, f, c, c, c)
	a = m.M
	if n != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = b + 31
	g = 16
	o = Fn51156(m, d+g, e, f, b+g, b+15)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if o != 0 {
		h = 0
		goto d
	}
a:
	h = 1
d:
	m.G0 = b + 32
	return h
c:
	return 0
}
func Fn51191(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, d, k, e, f, l, c, n, g, o, q, h i
	j = m.G0
	b = j - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if k == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
b:
	c = 11089750
	n = Fn51155(m, l, e, f, c, c, c)
	a = m.M
	if n != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = b + 31
	g = 16
	o = Fn51156(m, d+g, e, f, b+g, b+15)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if o != 0 {
		h = 0
		goto d
	}
a:
	h = 1
d:
	m.G0 = b + 32
	return h
c:
	return 0
}
func Fn51195(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, d, k, e, f, l, c, n, g, o, q, h i
	j = m.G0
	b = j - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if k == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
b:
	c = 11089750
	n = Fn51155(m, l, e, f, c, c, c)
	a = m.M
	if n != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = b + 31
	g = 16
	o = Fn51156(m, d+g, e, f, b+g, b+15)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if o != 0 {
		h = 0
		goto d
	}
a:
	h = 1
d:
	m.G0 = b + 32
	return h
c:
	return 0
}
func Fn51199(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, d, k, e, f, l, c, n, g, o, q, h i
	j = m.G0
	b = j - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if k == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
b:
	c = 11089750
	n = Fn51155(m, l, e, f, c, c, c)
	a = m.M
	if n != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = b + 31
	g = 16
	o = Fn51156(m, d+g, e, f, b+g, b+15)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if o != 0 {
		h = 0
		goto d
	}
a:
	h = 1
d:
	m.G0 = b + 32
	return h
c:
	return 0
}
func Fn51206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, d, k, e, f, l, c, n, g, o, q, h i
	j = m.G0
	b = j - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if k == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
b:
	c = 11089750
	n = Fn51155(m, l, e, f, c, c, c)
	a = m.M
	if n != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = b + 31
	g = 16
	o = Fn51156(m, d+g, e, f, b+g, b+15)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if o != 0 {
		h = 0
		goto d
	}
a:
	h = 1
d:
	m.G0 = b + 32
	return h
c:
	return 0
}
func Fn51212(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, d, k, e, f, l, c, n, g, o, q, h i
	j = m.G0
	b = j - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if k == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
b:
	c = 11089750
	n = Fn51155(m, l, e, f, c, c, c)
	a = m.M
	if n != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = b + 31
	g = 16
	o = Fn51156(m, d+g, e, f, b+g, b+15)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if o != 0 {
		h = 0
		goto d
	}
a:
	h = 1
d:
	m.G0 = b + 32
	return h
c:
	return 0
}
func Fn51229(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, d, k, e, f, l, c, n, g, o, q, h i
	j = m.G0
	b = j - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if k == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
b:
	c = 11089750
	n = Fn51155(m, l, e, f, c, c, c)
	a = m.M
	if n != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = b + 31
	g = 16
	o = Fn51156(m, d+g, e, f, b+g, b+15)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if o != 0 {
		h = 0
		goto d
	}
a:
	h = 1
d:
	m.G0 = b + 32
	return h
c:
	return 0
}
func Fn51233(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, d, k, e, f, l, c, n, g, o, q, h i
	j = m.G0
	b = j - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if k == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
b:
	c = 11089750
	n = Fn51155(m, l, e, f, c, c, c)
	a = m.M
	if n != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = b + 31
	g = 16
	o = Fn51156(m, d+g, e, f, b+g, b+15)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if o != 0 {
		h = 0
		goto d
	}
a:
	h = 1
d:
	m.G0 = b + 32
	return h
c:
	return 0
}
func Fn51996(m *base.Module, l0 int32) {
	a := m.M
	var g, c, d, h, e, b, f, j, k i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = 0
		c = *I(p.Add(a, v(u(l0))+4))
		d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		h = *I(p.Add(a, u(l0)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = d
		if c == l0 {
		} else {
			b = c
			for {
				f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
				j = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
				if -1 < j {
				} else {
					k = *I(p.Add(a, v(u(b))+8))
					Fn9058(m, k)
					a = m.M
				}
				Fn9018(m, b, 20)
				a = m.M
				if f != l0 {
					b = f
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn52180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, g, d, c, h, j, f i
	e = 16
	b = Fn52206(m, e, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	if b == 0 {
		f = 1
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	*I(p.Add(a, v(u(b))+8)) = l1
	*I(p.Add(a, v(u(b))+4)) = l0
	d = 14844552
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if h <= l1 {
		d = c
		goto d
	}
	j = *I(p.Add(a, v(u(c))+8))
	if l2 < j {
		goto b
	}
	Fn9058(m, b)
	a = m.M
	return 1
a:
	return f
c:
	return 0
b:
	*I(p.Add(a, u(b))) = c
	*I(p.Add(a, u(d))) = b
	f = 0
	goto a
}
func Fn52426(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, d, e, f, c, l, g, b, h, n, o, j i
	k = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18402792, 4)))
	if d == k {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = 18402792
	c = d
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	g = Fn9471(m, l, e)
	a = m.M
	if g < 0 {
		goto c
	}
	b = c
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(u(g)>>29)&4)), 0, 4)))
	if h != 0 {
		f = b
		c = h
		goto b
	}
	if b == 18402792 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	o = Fn9471(m, e, n)
	a = m.M
	if -1 < o {
		j = b
		goto e
	}
a:
	j = 18402792
e:
	return j
c:
	b = f
	goto d
}
func Fn52457(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, h, k, l, n, o, q, r, g, s, b i
	var t j
	_ = o
	c = 0
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	e = 1
	if l0 == c {
		b = e
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if f == 18402792 {
		b = e
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	k = Fn52499(m, h, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	g = k
d:
	b = g
b:
	return b
a:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	if n != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = d
	o = Fn9042(m, i(t))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 1
	goto d
e:
	return 0
}
func Fn52541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, k, h, c, a, d, l, r, n, s, o, q, e, f i
	g = l0 + 4
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if j != 0 {
		goto d
	}
	e = g
	f = g
a:
	*I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4))) = e
	return f
d:
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
	d = j
	h = c
	a = d
b:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
	r = Fn9471(m, k, l)
	b = m.M
	if -1 < r {
		goto e
	}
	n = *I(p.Add(b, u(a)))
	if n != 0 {
		c = a
		d = n
		h = c
		a = d
		goto b
	}
	e = a
	f = a
	goto a
c:
	e = a
	f = o
	goto a
e:
	s = Fn9471(m, l, k)
	b = m.M
	if -1 < s {
		e = a
		f = h
		goto a
	}
	o = a + 4
	q = *I(p.Add(b, v(u(a))+4))
	if q != 0 {
		c = o
		d = q
		h = c
		a = d
		goto b
	}
	goto c
	goto c
}
func Fn52581(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, e j
	var d, f, c, h, k, l i
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	d = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, u(l0)))
	if u(d) < u(f) {
		e = 0
	} else {
		e = g - base.I64_extend_i32_s(d-f)
	}
	if v(base.I64_extend_i32_u(l1)) <= v(e) {
		c = Fn52206(m, l1+1, 16)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return 0
		}
		if c == 0 {
		} else {
			if l1 == 0 {
			} else {
				base.MemoryCopy(m, c, d, l1)
			}
			k = 0
			*B(p.Add(a, base.MemoryEA(m, v(u(c+l1)), 0, 1))) = b(k)
		}
		l = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, v(u(l0))+4)) = l + l1
		return c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 163899
	return 0
}
func Fn52626(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, e j
	var d, f, c, h, k, l i
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	d = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, u(l0)))
	if u(d) < u(f) {
		e = 0
	} else {
		e = g - base.I64_extend_i32_s(d-f)
	}
	if v(base.I64_extend_i32_u(l1)) <= v(e) {
		c = Fn52206(m, l1+1, 16)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return 0
		}
		if c == 0 {
		} else {
			if l1 == 0 {
			} else {
				base.MemoryCopy(m, c, d, l1)
			}
			k = 0
			*B(p.Add(a, base.MemoryEA(m, v(u(c+l1)), 0, 1))) = b(k)
		}
		l = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, v(u(l0))+4)) = l + l1
		return c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 163899
	return 0
}
func Fn52629(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, n, b, o, d, B, q, c, r, e, C, s, D, f, t i
	var E, w, g, x, F, h, y, G, z, j, A i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11144928
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if k == 0 {
	} else {
		Fn9058(m, k)
		a = m.M
	}
	l = 0
	*I(p.Add(a, v(u(l0))+92)) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if n == l {
	} else {
		Fn9058(m, n)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+104)) = 0
	b = l0 + 112
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if o == b {
	} else {
		d = o
		for {
			B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
			Fn9058(m, B)
			a = m.M
			q = *I(p.Add(a, v(u(d))+4))
			if q != b {
				d = q
				continue
			}
			break
			break
		}
	}
	Fn52627(m, b)
	a = m.M
	c = l0 + 124
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if r == c {
	} else {
		e = r
		for {
			C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
			Fn9058(m, C)
			a = m.M
			s = *I(p.Add(a, v(u(e))+4))
			if s != c {
				e = s
				continue
			}
			break
			break
		}
	}
	Fn52627(m, c)
	a = m.M
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if D == 0 {
	} else {
		*I(p.Add(a, v(u(c))+8)) = 0
		f = *I(p.Add(a, v(u(c))+4))
		t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		E = *I(p.Add(a, u(c)))
		w = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = w
		*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = t
		if f == c {
		} else {
			g = f
			for {
				x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
				Fn9018(m, g, 12)
				a = m.M
				if x != c {
					g = x
					continue
				}
				break
				break
			}
		}
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if F == 0 {
	} else {
		*I(p.Add(a, v(u(b))+8)) = 0
		h = *I(p.Add(a, v(u(b))+4))
		y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
		G = *I(p.Add(a, u(b)))
		z = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = z
		*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = y
		if h == b {
		} else {
			j = h
			for {
				A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
				Fn9018(m, j, 12)
				a = m.M
				if A != b {
					j = A
					continue
				}
				break
				break
			}
		}
	}
	return l0
}
func Fn52702(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, j, c, k, l, n, o, q, r, s, d i
	e = Fn52701(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		d = e
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	c = m.T0[j].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	switch c + -1 {
	case 0:
		d = c
		goto b
	case 1:
		goto c
	default:
	}
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(r)
	if c != 0 {
		d = c
		goto b
	}
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))) = b(s)
	d = 0
b:
	return d
a:
	return 0
c:
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	m.T0[n].(func(*base.Module, i))(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
	q = 256
	*H(p.Add(a, v(u(l0))+4)) = h(q)
	return 2
}
func Fn52716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ag, e, A, f, C, E, F, G, H, k, ah, J, K, l, L, N i
	var O, P, n, Q, ai, R, S, o, T, c, U, q, V, g, r, W i
	var s, t, X, Y, Z, h, aa, ab, ac, ad, w, ae, x, y, aj, af i
	var ak, al, z i
	var j d
	ag = m.G0
	e = ag - 16
	m.G0 = e
	A = e + 8
	f = l0 + 40
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if C != -1 {
		L = C
		goto d
	}
	E = 0
	F = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, v(u(l0))+12))
	if F == G {
		l = E
		goto e
	}
	H = E
	k = F
f:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4)))
	J = ah + H
	K = k + 12
	if K != G {
		H = J
		k = K
		goto f
	}
	l = J
e:
	*I(p.Add(a, v(u(l0))+16)) = l
	L = l
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if N != -1 {
		T = N
		goto g
	}
	O = *I(p.Add(a, v(u(l0))+24))
	P = *I(p.Add(a, v(u(l0))+28))
	if O != P {
		goto h
	}
	o = 0
i:
	*I(p.Add(a, v(u(l0))+32)) = o
	T = o
g:
	c = T + L
	if u(l1) < u(c) {
		goto j
	}
	U = l1
k:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if u(U) <= u(q) {
		goto l
	}
	x = 0
	y = 1
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = x
	*B(p.Add(a, u(A))) = b(y)
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))))
	if aj == 0 {
		goto m
	}
	z = 1
b:
	m.G0 = e + 16
	return z
h:
	n = O
	Q = 0
n:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 4)))
	R = ai + Q
	S = n + 12
	if S != P {
		n = S
		Q = R
		goto n
	}
	o = R
	goto i
l:
	if u(c) < u(l1) {
		goto o
	}
	x = c
	y = 0
	goto a
j:
	U = c
	goto k
o:
	V = 0
	j = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_le(j, d(0)) != 0 {
		g = V
		goto c
	}
	if base.F64_gt(j, d(1)) == 0 {
		goto p
	}
	if u(base.I32_trunc_sat_f64_u(base.F64_div(d(4.294967295e+09), j))) < u(c) {
		g = -1
		goto c
	}
p:
	g = base.I32_trunc_sat_f64_u(base.F64_mul(j, base.F64_convert_i32_u(c)))
c:
	r = -1
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	if u(g) < u(l1) {
		goto q
	}
	s = g
r:
	t = *I(p.Add(a, v(u(f))+16))
	X = t + c
	if u(X) < u(s) {
		goto s
	}
	Y = X
t:
	if u(t^-1) < u(c) {
		goto u
	}
	Z = Y
v:
	if t == -1 {
		goto w
	}
	h = Z
x:
	aa = base.I32_rem_u_s(h, W)
	ab = W - aa
	ac = ab + h
	if u(ac) < u(ab) {
		goto y
	}
	ad = ac
z:
	if aa != 0 {
		goto A
	}
	w = h
B:
	if u(q) < u(w) {
		goto C
	}
	ae = w
D:
	x = ae
	y = V
	goto a
q:
	s = l1
	goto r
s:
	Y = s
	goto t
u:
	Z = r
	goto v
w:
	h = r
	goto x
y:
	ad = r
	goto z
A:
	w = ad
	goto B
C:
	ae = q
	goto D
m:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if u(af) <= u(c) {
		goto E
	}
	ak = Fn52718(m, l0, af-c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto F
	}
	if ak != 0 {
		z = 2
		goto b
	}
E:
	z = 0
	goto b
F:
	return 0
}
func Fn52724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, d, b, c, f, g i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if e != d {
		b = e - d
		if u(b) < u(l3) {
			c = b
		} else {
			c = l3
		}
		if c == 0 {
		} else {
			f = *I(p.Add(a, v(u(l1))+4))
			base.MemoryCopy(m, l2, f+d, c)
		}
		g = *I(p.Add(a, v(u(l1))+12))
		*I(p.Add(a, v(u(l1))+12)) = g + c
		if u(l3) <= u(b) {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l3
			*I(p.Add(a, u(l0))) = 0
			return
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		*I(p.Add(a, u(l0))) = 3
		return
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 5
	return
}
func Fn52768(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g i
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8))) = 4607182418800017408
	c = -1
	*I(p.Add(b, v(u(l0))+4)) = c
	*I(p.Add(b, u(l0))) = 11015256
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 8))) = 4295098887
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if a == c {
		goto a
	}
	if 4278255359 < u(a) {
		goto b
	}
	d = 131072
	if u(a) < u(d) {
		goto c
	}
	e = 0
d:
	f = i(u(a)>>8) + a + e
	if f != 0 {
		g = f
		goto e
	}
b:
	g = -72
e:
	*I(p.Add(b, v(u(l0))+4)) = g
a:
	return
c:
	e = i(u(d-a) >> 11)
	goto d
}
func Fn52801(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, b, d i
	var h j
	c = 0
	e = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = c
	*J(p.Add(a, u(l0))) = 0
	if l1 == c {
		goto a
	}
	Fn52802(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+4))
	if l1 == 0 {
		goto c
	}
	base.MemoryFill(m, d, i(0), l1)
c:
	*I(p.Add(a, v(u(l0))+4)) = d + l1
a:
	return l0
b:
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	Fn9058(m, b)
	a = m.M
d:
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
	return 0
}
func Fn52871(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, f, g i
	var e, h, k, l j
	_ = g
	b = 0
	for {
		e = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(16), 8)))))
		if e&1 == 0 {
		} else {
			c = b + 1
			if c&7 != 0 {
				b = c
				continue
			}
			d = Fn9143(m)
			a = m.M
			if d != 0 {
				f = m.G1
				*I(p.Add(a, base.MemoryEA(m, v(u(f+28)), 0, 4))) = d
			} else {
			}
			b = c
			continue
			continue
		}
		h = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(0), 8)))))
		k = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(8), 8)))))
		g = base.AtomicFence(m)
		l = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(16), 8)))))
		if e != l {
			continue
		}
		break
		break
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = k
	*J(p.Add(a, u(l0))) = h
	return
}
func Fn53002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) float64 {
	a := m.M
	var f, g, h, k, l, n, o, q, r i
	var b, c d
	var e j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 444, 4)))
	if l1 != h {
		return base.F64_convert_i64_u(l3 + base.I64_extend_i32_u(l2))
	}
	if !(2 < v(l3)) {
		return base.F64_convert_i64_u(l3)
	}
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 64, 4)))
	b = m.T0[l].(func(*base.Module, i) d)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 136, 4)))
	e = m.T0[q].(func(*base.Module, i) j)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if v(e) < v(l3) {
		c = b
		goto b
	}
	c = base.F64_add(base.F64_mul(base.F64_div(base.F64_convert_i64_u(l3), base.F64_convert_i64_u(e)), b), base.F64_convert_i32_u(l2))
b:
	return c
a:
	return d(0)
}
func Fn53075(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, d, g, h, b, j, k, l i
	_ = k
	e = 0
	f = m.G0
	c = f - 160
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18411668, 4)))
	if d == e {
		goto b
	}
	g = Fn57191(m, d, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 10 {
		goto b
	}
	b = Fn52838(m, c, 1, 13398)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4))) = 5069
	*I(p.Add(a, v(u(b))+152)) = 518332
	*I(p.Add(a, u(b))) = 11200404
	k = Fn59017(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 160
	return
a:
	return
}
func Fn53172(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, j, k, l, n, o, q i
	_, _, _ = h, k, n
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+28))
	m.T0[b].(func(*base.Module, i))(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
b:
	h = Fn8028(m, l0+24)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn53173(m, l0+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn8033(m, l0+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn53170(m, l0, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn9018(m, l0, 56)
	a = m.M
	return
c:
	m.ExcPending = 0
	m.G0 = c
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
	return
}
func Fn53224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, b, j, k i
	var e, c, f d
	g = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, 0, 14870496, 8)))
	if base.F64_gt(e, c) == g {
		f = e
		goto b
	}
	Fn25222(m, l0, 1, 1210, 1135841, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	Fn25222(m, l0, 1, 1210, 357706, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = c
b:
	*D(p.Add(a, base.MemoryEA(m, 0, 18459592, 8))) = f
	m.G0 = b + 16
	return
a:
	return
}
func Fn53582(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, j, k, l, n, o, q i
	_, _, _ = h, k, n
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+28))
	m.T0[b].(func(*base.Module, i))(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
b:
	h = Fn8028(m, l0+24)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn53173(m, l0+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn8033(m, l0+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn53170(m, l0, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn9018(m, l0, 68)
	a = m.M
	return
c:
	m.ExcPending = 0
	m.G0 = c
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
	return
}
func Fn53700(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var c, d, e, b, f i
	var g, h, k, l, n j
	_, _, _, _, _ = g, h, k, l, n
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, u(c))) = d + 1
	e = *I(p.Add(a, u(l0)))
	b = e + d<<6 + 56
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4096, 4)))
	switch f + -1 {
	case 0, 1:
		h = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, b, i(0), 8))), base.Ui64(l1)))
		return
	case 2:
		k = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, b, i(0), 8))), base.Ui64(l1)))
		return
	case 3:
		l = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, b, i(0), 8))), base.Ui64(l1)))
		return
	case 4:
		n = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, b, i(0), 8))), base.Ui64(l1)))
		return
	default:
		g = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, b, i(0), 8))), base.Ui64(l1)))
		return
	}
}
func Fn53972(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var o, c, d i
	var e, f, g, h, k, l, n j
	o = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = 56
	f = 65280
	g = 40
	h = 16711680
	k = 24
	l = 4278190080
	n = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = l1<<(uint(e)%64) | l1&f<<(uint(g)%64) | (l1&h<<(uint(k)%64) | l1&l<<(uint(n)%64)) | (j(v(l1)>>(uint(n)%64))&l | j(v(l1)>>(uint(k)%64))&h | (j(v(l1)>>(uint(g)%64))&f | j(v(l1)>>(uint(e)%64))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 8
	*B(p.Add(a, v(u(c))+4)) = b(o)
	*I(p.Add(a, u(c))) = d
	return
}
func Fn53990(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, l, n, o, c, d, e, q, f, g, h, r i
	_ = o
	j = m.G0
	b = j - 16
	l = *I(p.Add(a, base.MemoryEA(m, 0, 14853772, 4)))
	if l != 0 {
		n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(452), 4)))))
		o = 0
		c = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
		d = c - n
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
		e = 100
		q = *I(p.Add(a, k[53]))
		f = base.I32_div_u_s(c*(e-q), e)
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
		if u(d) < u(f) {
			g = b + 12
		} else {
			g = b + 8
		}
		h = g
	} else {
		h = 14870640
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	return r
}
func Fn54050(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, b, k, d, e, l, f i
	var g j
	h = m.G0
	c = 16
	b = h - c
	m.G0 = b
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = g
	Fn54049(m, b+12, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	d = *I(p.Add(a, u(l0)))
	if d == -1 {
	} else {
		e = Fn9118(m, d)
		a = m.M
		if e != 0 {
			l = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(l+28)), 0, 4))) = e
		} else {
		}
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, u(l0))) = f
	m.G0 = b + 16
	return base.B2i32(f != -1)
}
func Fn54141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, c, d, b, e, f, l, g, n, o, q, r, s, t, w, x i
	var h, j i
	_ = w
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 112, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if d == 0 {
		goto b
	}
	b = d
	e = c
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	if f == 0 {
		goto a
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 102, 1))))
	if l&32 == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	n = *I(p.Add(a, v(u(b))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i) i)(m, g, l1, n)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if r != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(b))+4))
	w = Fn7951(m, l2, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	return 1
b:
	return 0
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if j != 0 {
		b = j
		e = h
		goto d
	}
	goto b
c:
	return 0
}
func Fn54436(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var a, f, d, b, g, h, k, l, n, o i
	var e j
	_ = l
	a = 0
	f = m.G0
	d = 16
	b = f - d
	m.G0 = b
	e = 0
	g = Fn54390(m, b+12, 1, l0, d, a, e, e, a, l1, a, a)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(c, base.MemoryEA(m, v(u(b)), 12, 4)))
	if k != 10 {
		goto b
	}
	if g != 0 {
		goto c
	}
	l = Fn54382(m, l0, 0, l1)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
a:
	return
b:
	Fn58989(m, 795263, 515972, 1583)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e j
	var f, g, h, b, c, k, l, d, n, o, q i
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 8)))
	*J(p.Add(a, v(u(l1))+232)) = e + 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	g = Fn54443(m, l0, 4, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 184, 4)))
	if f&512 == 0 {
		goto b
	}
	c = 74
	k = *I(p.Add(a, v(u(l1))+184))
	Fn54503(m, b+c, k+c, l3)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
b:
	if u(l2+1) < 2 {
		goto c
	}
	d = 84
d:
	n = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, v(u(l1))+4))
	Fn53320(m, b+d, n, o, base.B2i32(l2 != -1), l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
c:
	d = 74
	goto d
}
func Fn54821(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, e, h, f, c, j, k, l, n, o i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 1))))
	if g != 1 {
		Fn58989(m, 833131, 513599, 55)
		a = m.M
		o = m.ExcPending
		if o != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		e = *I(p.Add(a, v(u(d))+20))
		if e == -1 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
			f = h + -1
			if u(e) < u(f) {
				c = e
			} else {
				c = f
			}
			if c == 0 {
			} else {
				j = *I(p.Add(a, u(l1)))
				k = *I(p.Add(a, v(u(d))+12))
				base.MemoryCopy(m, j, k, c)
			}
			*I(p.Add(a, v(u(l1))+4)) = c
			l = *I(p.Add(a, u(l1)))
			n = 0
			*B(p.Add(a, base.MemoryEA(m, v(u(l+c)), 0, 1))) = b(n)
		}
		return 1
	}
}
func Fn54823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, f, c, g, d, h, k, l i
	var n j
	e = m.G0
	b = e - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 1
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18408164, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = c
	n = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(b))+16)) = n
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	*I(p.Add(a, v(u(b))+8)) = g
	d = Fn54822(m, l2, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn54820(m, l0, b+8, d, l3)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		Fn9058(m, d)
		a = m.M
		m.G0 = b + 48
		return k
	}
a:
	return 0
}
func Fn54825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, f, c, g, d, h, k, l i
	var n j
	e = m.G0
	b = e - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 1
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18408164, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = c
	n = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(b))+16)) = n
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	*I(p.Add(a, v(u(b))+8)) = g
	d = Fn54822(m, l2, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn54824(m, l0, b+8, d, l3)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		Fn9058(m, d)
		a = m.M
		m.G0 = b + 48
		return k
	}
a:
	return 0
}
func Fn55095(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, c, f, g, h, b, j, k, l i
	_, _ = f, k
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn9058(m, e)
	a = m.M
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if c == -1 {
		goto b
	}
	f = Fn57604(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+40)) = -1
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4))) = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	Fn9018(m, b, j-b)
	a = m.M
d:
	k = Fn54977(m, l0+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return l0
c:
	m.ExcPending = 0
	m.G0 = d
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
func Fn55100(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, g, h, j, k, d, e, l, n, o i
	b = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	if f != 0 {
		d = c
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+8))
	m.T0[g].(func(*base.Module, i))(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+12))
	d = k
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if e == 0 {
		goto d
	}
	l = *I(p.Add(a, u(l0)))
	m.T0[e].(func(*base.Module, i))(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
d:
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
}
func Fn55215(m *base.Module, l0 int32) {
	a := m.M
	var c, b, f, d, j, k, g, l, e, h, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if b == f {
		e = b
		h = c
		goto b
	}
	d = f + -4
c:
	j = Fn8048(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	if b != j {
		d = d + -4
		goto c
	}
	g = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	e = l
	h = g
b:
	*I(p.Add(a, v(u(c))+4)) = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	Fn9018(m, e, n-e)
	a = m.M
a:
	return
d:
	return
}
func Fn55654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, t, b, f, g, q, w, x, h, c, d, e, k, l, n, r i
	var y, z, s i
	var A j
	o = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	f = b + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if u(q) < 24 {
		n = o
		goto a
	}
	w = Fn55512(m, f, g, q)
	a = m.M
	if w == 0 {
		n = o
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if x != 2 {
		n = o
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	c = 24
	d = 65280
	e = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = h<<(uint(c)%32) | h&d<<(uint(e)%32) | (i(u(h)>>(uint(e)%32))&d | i(u(h)>>(uint(c)%32)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = k<<(uint(c)%32) | k&d<<(uint(e)%32) | (i(u(k)>>(uint(e)%32))&d | i(u(k)>>(uint(c)%32)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = l<<(uint(c)%32) | l&d<<(uint(e)%32) | (i(u(l)>>(uint(e)%32))&d | i(u(l)>>(uint(c)%32)))
	n = 1
a:
	if n != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 208140
	r = 3863
	Fn52178(m, r, 0, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	s = r
d:
	m.G0 = b + 32
	return s
b:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = A
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4))) = z
	s = 0
	goto d
c:
	return 0
}
func Fn56008(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var e, f, g, h, c, b, l, n, o, q, r, s, t i
	var d, w j
	_ = s
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn53896(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = l1 + 1
	h = *I(p.Add(a, v(u(l0))+504))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 8)))
	if v(d) <= v(w) {
		goto b
	}
	*J(p.Add(a, v(u(c))+288)) = d
b:
	b = *I(p.Add(a, v(u(c))+284))
	l = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), u(l))
	n = base.AtomicLoad32_8u(m, b, i(28))
	if n != 1 {
		goto c
	}
	o = 0
	base.AtomicStore32_8(m, b, i(28), o)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn57688(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[54])) = t + 1
c:
	return
a:
	return
}
func Fn56083(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, Q, e, R, c, x, f, y, g, h, z, j, k, A, l, C i
	var n, D, E, F, G, H, S, T, J, o, q, K, r, L, s, N i
	var O, t, U, V, d, P, W, X, Y i
	w = 0
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 564, 4)))
	e = Q + 132
	R = m.G0
	c = R - 16
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if u(f) <= u(x) {
		H = w
		goto b
	}
	y = 0
	g = x
	h = -1
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if z == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = z
	j = 0
	k = c + 8
g:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if A == 0 {
		goto h
	}
	l = 0
	C = h - j
i:
	n = 1
	D = C + n
	if i(u(A)>>(uint(l)%32))&n == 0 {
		l = l + n
		C = D
		goto i
	}
	t = D
c:
	if t == -1 {
		return 0
	}
	U = Fn53019(m, l0, l1, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto j
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 704, 4)))
	P = *I(p.Add(a, v(u(l0))+700))
	W = *I(p.Add(a, v(u(l0))+504))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 1))))
	if X&1 == 0 {
		goto k
	}
	if d == 0 {
		goto a
	}
	base.MemoryFill(m, P, i(255), d)
a:
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 732, 1))) = b(Y)
	return U
d:
	t = -1
	goto c
b:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	T = *I(p.Add(a, v(u(e))+8))
	J = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = S & (T ^ J)
	o = w
	q = H + J
l:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+o)), 0, 1))))
	if K == 0 {
		goto m
	}
	r = 0
	L = q
n:
	s = 1
	N = L + s
	if i(u(K)>>(uint(r)%32))&s == 0 {
		r = r + s
		L = N
		goto n
	}
	t = N
	goto c
o:
	H = F << 5
	goto b
f:
	F = y + 1
	G = g + 4
	if u(G) < u(f) {
		y = F
		g = G
		h = h + 32
		goto e
	}
	goto o
h:
	E = j + -8
	if E != -32 {
		j = E
		k = k + 1
		goto g
	}
	goto d
m:
	O = o + 1
	if O != 4 {
		o = O
		q = q + 8
		goto l
	}
	goto d
j:
	return 0
k:
	if d == 0 {
		goto a
	}
	base.MemoryFill(m, P, i(0), d)
	goto a
}
func Fn56425(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, b, g, h, d, j i
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 1
	b = Fn56433(m, c+4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = h
	*I(p.Add(a, v(u(b))+4)) = l0
	d = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(b))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = b
	*I(p.Add(a, u(l0))) = b
	j = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = j + 1
	m.G0 = c + 16
	return
}
func Fn56426(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, b, g, h, d, j i
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 1
	b = Fn56433(m, c+4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = h
	*I(p.Add(a, u(b))) = l0
	d = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(b))+4)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = b
	*I(p.Add(a, v(u(l0))+4)) = b
	j = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = j + 1
	m.G0 = c + 16
	return
}
func Fn56562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, f, d, g, h, k, l, n, o, q, r, s i
	var t, w, x, y j
	_ = r
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, e, i(464), 8)))))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	f = base.B2i32(w == base.I64_extend_i32_u(e)) & base.B2i32(t == x) & base.B2i32(y == base.I64_extend_i32_u(l1))
	if f != 1 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = Fn56561(m, g, k, l1, n, base.B2i32(q == 32), -1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	return f
b:
	return 0
}
func Fn56821(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, g, h, j, d, k, l, n, o, b, q, e, r, f, s, t i
	var w, x i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	h = *I(p.Add(a, v(u(c))+8))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = Fn56642(m, h, j, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1168, 4)))
	Fn57541(m, g+k+16, n, 4, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if q == 3 {
		goto b
	}
	e = *I(p.Add(a, v(u(b))+20))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4)))
	if r != 0 {
		goto c
	}
	f = 0
d:
	s = *I(p.Add(a, v(u(b))+12))
	t = *I(p.Add(a, v(u(b))+8))
	w = *I(p.Add(a, v(u(b))+16))
	Fn57764(m, f, s, t, w, d, l0+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	f = e + 64
	goto d
}
func Fn57224(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var d, h, b, k, e, l, f, g, o, c, n i
	var q, r j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = l0 + 8
	if d == h {
		n = d
		goto a
	}
	b = d
b:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	if v(l1) < v(q) {
		goto c
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	if v(l1) < v(r) {
		n = b
		goto a
	}
c:
	k = *I(p.Add(a, v(u(b))+4))
	if k == 0 {
		goto d
	}
	e = k
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if l != 0 {
		e = l
		goto e
	}
	c = e
f:
	if c != h {
		b = c
		goto b
	}
	return c
a:
	return n
d:
	f = b
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if f != o {
		f = g
		goto g
	}
	c = g
	goto f
}
func Fn57233(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, k, d, e, l, f, n, g, h, r, b, o, q i
	var s, t j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = l0 + 8
	if c == k {
		q = c
	} else {
		d = c
		e = c
		for {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
			if l == 0 {
				g = e
				for {
					h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
					r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
					if g != r {
						g = h
						continue
					}
					break
					break
				}
				b = h
			} else {
				f = l
				for {
					n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					if n != 0 {
						f = n
						continue
					}
					break
					break
				}
				b = f
			}
			if b == k {
				q = d
				break
			}
			s = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
			t = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
			if v(s) < v(t) {
				o = b
			} else {
				o = d
			}
			d = o
			e = b
			continue
			break
		}
	}
	return q
}
func Fn57460(m *base.Module, l0 int32) {
	a := m.M
	var g, h, j, b, d, l, e, c, f i
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18416352, 4)))
	if h == g {
	} else {
		j = 0
		*I(p.Add(a, k[55])) = j
		b = *I(p.Add(a, k[56]))
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		l = *I(p.Add(a, k[57]))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = d
		if b == 18416344 {
		} else {
			c = b
			for {
				f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
				Fn9018(m, c, 12)
				a = m.M
				if f != 18416344 {
					c = f
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn57643(m *base.Module) {
	a := m.M
	var e, b, f, g, h, c, j, l, n, o, d, q i
	e = m.G0
	b = e - 16
	m.G0 = b
	f = i(*B(p.Add(a, base.MemoryEA(m, 0, 18469344, 1))))
	if f != 0 {
		goto a
	}
	g = 0
	h = *I(p.Add(a, k[58]))
	if h == g {
		goto a
	}
	c = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	j = Fn57583(m, b+12, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(b))+12))
	Fn57644(m, n, c, j)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = c + 1
	q = *I(p.Add(a, k[58]))
	if u(d) < u(q) {
		c = d
		goto c
	}
a:
	m.G0 = b + 16
	return
b:
	return
}
func Fn57802(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, g, c, h, d, n, o, e, f, b, q i
	var r j
	k = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18425300, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	r = j(*U(p.Add(a, v(u(c))+28)))
	if v(base.I64_extend_i32_u(h)+48) <= v(r) {
		e = c
		f = h
		goto a
	}
	d = Fn59052(m, g, 44)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if d == 0 {
		b = k
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	e = d
	f = o
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4))) = f + 48
	b = e + f
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = l0
	*I(p.Add(a, u(b))) = 27
	Fn57792(m, 0, l0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = l1
		return b
	}
b:
	return 0
}
func Fn57824(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, h, e, k, l, o, q, f, g, n, c, r, s, t, w i
	var x j
	d = l2
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	x = j(*U(p.Add(a, v(u(e))+28)))
	if v(base.I64_extend_i32_u(k)+8) <= v(x) {
		f = e
		g = k
		goto a
	}
	l = Fn59052(m, h, 4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	f = l
	g = q
a:
	n = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4))) = g + n
	c = f + g
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(d)
	r = i(u(d) >> (uint(n) % 32))
	*B(p.Add(a, v(u(c))+2)) = b(r)
	s = i(u(d) >> 16)
	*B(p.Add(a, v(u(c))+1)) = b(s)
	t = i(u(d) >> 24)
	*B(p.Add(a, u(c))) = b(t)
	Fn57818(m, l0, l1, c, 4, 6, 0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return
	}
b:
	return
}
func Fn58146(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, j, c, b, k, l, d, e, f i
	g = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if h != 0 {
		f = 1
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, 0, 14870568, 4)))
	c = (j + 8191) & -4096
	b = Fn53790(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = 0
	if b == d {
		e = d
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 16
	*I(p.Add(a, u(b))) = c
	e = b + 4096
c:
	*I(p.Add(a, u(l0))) = e
	f = base.B2i32(b != 0)
a:
	return f
b:
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn58283(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, b, h, k, l, n, o, q, r, s, d, e, t, w, f i
	var x j
	_ = x
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if g != 1 {
		f = 10
		goto b
	}
	c = 10
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if h == c {
		goto c
	}
	k = *I(p.Add(a, v(u(b))+8))
	Fn57688(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(b))+12))
	return n
b:
	return f
c:
	o = *I(p.Add(a, v(u(b))+4))
	Fn57679(m, o, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(b))+4))
	x = Fn57690(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if d == 10 {
		goto d
	}
	e = d
e:
	*I(p.Add(a, v(u(b))+12)) = e
	t = *I(p.Add(a, v(u(b))+8))
	Fn57688(m, t)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		f = c
		goto b
	}
a:
	return 0
d:
	e = 1502
	goto e
}
func Fn58891(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, c, f, g i
	var h, d, k j
	e = m.G0
	a = e - 32
	m.G0 = a
	h = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = h
	*I(p.Add(b, v(u(a))+12)) = l1
	c = a + 16
	Fn58937(m, a+24, l0, c, c, a+12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = *J(p.Add(b, v(u(a))+16))
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if g == 1 {
		goto b
	}
	k = j(atomic.LoadUint64(V(p.Add(b, base.AtomicEA(m, l0, i(24), 8)))))
	if v(k) <= v(d) {
		goto c
	}
b:
	atomic.StoreUint64(V(p.Add(b, base.AtomicEA(m, l0, i(24), 8))), v(d))
c:
	m.G0 = a + 32
	return
a:
	return
}
func Fn59010(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, f, g, c, h, j, d, k, l, n i
	e = m.G0
	a = e - 576
	m.G0 = a
	f = Fn9478(m, l2)
	b = m.M
	if l1 != 0 {
		goto b
	}
	c = 0
c:
	h = Fn52823(m, a, 576, l2, f, c)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = h - a
	k = Fn9405(m, a, 1, d, l0)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == d {
		goto d
	}
	Fn9413(m, 373441)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	m.G0 = a + 576
	return
b:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 264, 4)))
	c = g
	goto c
a:
	return
}
func Fn59019(m *base.Module) {
	b := m.M
	var d, a, c, e, f, g, h i
	var k j
	_, _ = e, g
	d = m.G0
	a = d - 112
	m.G0 = a
	base.MemoryCopy(m, a+8, i(11200260), i(96))
	c = 8
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4))) = c
	*I(p.Add(b, v(u(a))+104)) = a + c
	k = *J(p.Add(b, v(u(a))+104))
	*J(p.Add(b, u(a))) = k
	e = Fn52780(m, 18516964, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 24276, 0, 1024)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = a + 112
		return
	}
a:
	return
}
func Fn59030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, f, g, h, j, l, d, n, o, q, e i
	if l1 != l2 {
		e = 0
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4)))
	f = m.T0[c].(func(*base.Module, i, i) i)(m, b+4, 22)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, k[59]))
	j = m.T0[c].(func(*base.Module, i, i) i)(m, b+38, h+-46)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = f ^ j
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	m.T0[o].(func(*base.Module, i, i, i, i, i))(m, l0, l1, l1, d, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = base.B2i32(l1 == d)
b:
	return e
a:
	return 0
}
func Fn59036(m *base.Module) {
	b := m.M
	var d, a, c, e, f, g, h i
	var k j
	_, _ = e, g
	d = m.G0
	a = d - 112
	m.G0 = a
	base.MemoryCopy(m, a+8, i(11200436), i(96))
	c = 8
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4))) = c
	*I(p.Add(b, v(u(a))+104)) = a + c
	k = *J(p.Add(b, v(u(a))+104))
	*J(p.Add(b, u(a))) = k
	e = Fn52780(m, 18516984, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 24280, 0, 1024)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = a + 112
		return
	}
a:
	return
}
func Fn59039(m *base.Module) {
	b := m.M
	var d, a, c, e, f, g, h i
	var k j
	_, _ = e, g
	d = m.G0
	a = d - 112
	m.G0 = a
	base.MemoryCopy(m, a+8, i(11200556), i(96))
	c = 8
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4))) = c
	*I(p.Add(b, v(u(a))+104)) = a + c
	k = *J(p.Add(b, v(u(a))+104))
	*J(p.Add(b, u(a))) = k
	e = Fn52780(m, 18517008, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 24281, 0, 1024)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = a + 112
		return
	}
a:
	return
}
func Fn59060(m *base.Module) {
	b := m.M
	var d, a, c, e, f, g, h i
	var k j
	_, _ = e, g
	d = m.G0
	a = d - 112
	m.G0 = a
	base.MemoryCopy(m, a+8, i(11200748), i(96))
	c = 8
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4))) = c
	*I(p.Add(b, v(u(a))+104)) = a + c
	k = *J(p.Add(b, v(u(a))+104))
	*J(p.Add(b, u(a))) = k
	e = Fn52780(m, 18517104, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 24284, 0, 1024)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = a + 112
		return
	}
a:
	return
}
func Fn59085(m *base.Module) {
	b := m.M
	var d, a, c, e, f, g, h i
	var k j
	_, _ = e, g
	d = m.G0
	a = d - 112
	m.G0 = a
	base.MemoryCopy(m, a+8, i(11201132), i(96))
	c = 8
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4))) = c
	*I(p.Add(b, v(u(a))+104)) = a + c
	k = *J(p.Add(b, v(u(a))+104))
	*J(p.Add(b, u(a))) = k
	e = Fn52780(m, 18517132, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 24289, 0, 1024)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = a + 112
		return
	}
a:
	return
}
func Fn59091(m *base.Module) {
	b := m.M
	var d, a, c, e, f, g, h i
	var k j
	_, _ = e, g
	d = m.G0
	a = d - 112
	m.G0 = a
	base.MemoryCopy(m, a+8, i(11201244), i(96))
	c = 8
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4))) = c
	*I(p.Add(b, v(u(a))+104)) = a + c
	k = *J(p.Add(b, v(u(a))+104))
	*J(p.Add(b, u(a))) = k
	e = Fn52780(m, 18517152, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 24290, 0, 1024)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = a + 112
		return
	}
a:
	return
}
func Fn59290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, b, d, f, g, h, j, c i
	e = m.G0
	b = e - 16
	m.G0 = b
	if l1 < 1 {
		goto b
	}
	if l1 <= l4 {
		goto c
	}
b:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = d
	c = d
a:
	m.G0 = b + 16
	return c
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = Fn59304(m, f, l1, l2, l5, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	j = *I(p.Add(a, v(u(b))+12))
	if j < 1 {
		c = g
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = l4
	c = l3
	goto a
d:
	return 0
}
func Fn59436(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, q, e, c, r, f, g, h, s, l, n, t i
	var k j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if 0 < o {
		goto a
	}
	d = l0 + 8
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if 4294967295 < v(k) {
		goto b
	}
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(q)
	return l0
a:
	return l0
b:
	e = base.I32_wrap_i64(k)
	c = base.I32_wrap_i64(j(v(k) >> 32))
	if -1 < c {
		f = c
		goto c
	}
	r = Fn9478(m, e)
	a = m.M
	f = r
c:
	if 6 < u(f+-2) {
		goto d
	}
	g = e
	h = f + -1
e:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	l = s&-33 + -65
	if 25 < u(l&255) {
		goto f
	}
	if h != 0 {
		g = g + 1
		h = h + -1
		goto e
	}
f:
	if u(l&255) < 26 {
		n = 1
		goto g
	}
d:
	n = 0
g:
	if n == 0 {
		goto h
	}
	if c == 0 {
		goto i
	}
	base.MemoryCopy(m, d, e, c)
i:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+c)), 0, 1))) = b(t)
	return l0
h:
	*I(p.Add(a, v(u(l0))+4)) = 1
	goto a
}
func Fn59437(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, e, o, f, c, q, h, d, r, k, l, s i
	var g j
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if 0 < n {
		goto a
	}
	e = l0 + 17
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if 4294967295 < v(g) {
		goto b
	}
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(o)
	return l0
a:
	return l0
b:
	f = base.I32_wrap_i64(g)
	c = base.I32_wrap_i64(j(v(g) >> 32))
	if -1 < c {
		h = c
		goto c
	}
	q = Fn9478(m, f)
	a = m.M
	h = q
c:
	if h != 4 {
		goto d
	}
	d = 0
e:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+d)), 0, 1))))
	k = r&-33 + -65
	if 25 < u(k&255) {
		goto f
	}
	if d != 3 {
		d = d + 1
		goto e
	}
f:
	if u(k&255) < 26 {
		l = 1
		goto g
	}
d:
	l = 0
g:
	if l == 0 {
		goto h
	}
	if c == 0 {
		goto i
	}
	base.MemoryCopy(m, e, f, c)
i:
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+c)), 0, 1))) = b(s)
	return l0
h:
	*I(p.Add(a, v(u(l0))+4)) = 1
	goto a
}
func Fn59559(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, c, f, g, h i
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11255472
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 11206224 {
		goto a
	}
	e = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if c == e {
		goto b
	}
	f = *I(p.Add(a, k[60]))
	m.T0[c].(func(*base.Module, i, i))(m, f, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
a:
	Fn9018(m, l0, 16)
	a = m.M
	return
b:
	Fn9058(m, b)
	a = m.M
	goto a
c:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return
}
func Fn59776(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, e, a, f, c, g, h, k, l, n i
	var o j
	_ = k
	d = 0
	e = m.G0
	a = e - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = d
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = Fn60458(m, f, a+12, d, l2)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+8)) = c
	h = *I(p.Add(b, v(u(a))+12))
	k = Fn60344(m, l0, 1, a+8, h)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*I(p.Add(b, u(a))) = c
	m.G0 = a + 16
	return
a:
	return
b:
	n = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = c
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn59797(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, k, l i
	var n, b j
	_, _ = e, k
	c = m.G0
	d = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 2))) = h(d)
	*I(p.Add(a, v(u(l0))+4)) = 0
	*I(p.Add(a, v(u(l0))+8)) = 11515044
	*I(p.Add(a, u(l0))) = 11294872
	e = Fn60348(m, l0+8, l1, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		g = i(m.ExcTag)
		n = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		k = Fn59869(m, l0)
		a = m.M
		l = m.ExcPending
		if l != 0 {
		} else {
			{
				m.ExcTag = u(g)
				m.ExcVals[0] = v(n)
				m.ExcPending = 1
			}
		}
		return 0
	}
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = b
	return l0
}
func Fn59931(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, s, t, w, x, y, c, g, h, j, k, z, d, e, l, n i
	var o, q, r, f i
	if l0 == l1 {
		return 1
	}
	if l0 != l1 {
		goto c
	}
	g = 1
d:
	if g == 0 {
		return 0
	}
	h = 1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if j < h {
		f = h
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	d = k
	e = z
e:
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	o = base.B2i32(l == n)
	if l != n {
		f = o
		goto a
	}
	q = 2
	r = d + q
	if u(r) < u(k+j<<1) {
		d = r
		e = e + q
		goto e
	}
	f = o
a:
	return f
c:
	b = 0
	s = Fn59961(m, l0, l1)
	a = m.M
	if s == b {
		c = b
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if t != w {
		c = b
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	c = base.B2i32(x == y)
b:
	g = c
	goto d
}
func Fn59994(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, f, g, h, j, k, l, n, o, q, r, s, t, w i
	var x, y, b i
	if l0 != l1 {
		c = 0
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		d = -4
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e+d)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		j = *I(p.Add(a, base.MemoryEA(m, v(u(h+d)), 0, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
		if g != k {
			b = c
		} else {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
			if l != n {
				b = c
			} else {
				o = *I(p.Add(a, v(u(l0))+4))
				q = *I(p.Add(a, v(u(l1))+4))
				if o != q {
					b = c
				} else {
					r = *I(p.Add(a, v(u(l0))+8))
					s = *I(p.Add(a, v(u(l1))+8))
					if r != s {
						b = c
					} else {
						t = *I(p.Add(a, v(u(l0))+12))
						w = *I(p.Add(a, v(u(l1))+12))
						if t != w {
							b = c
						} else {
							x = *I(p.Add(a, v(u(l0))+16))
							y = *I(p.Add(a, v(u(l1))+16))
							b = base.B2i32(x == y)
						}
					}
				}
			}
		}
		return b
	}
	return 1
}
func Fn60007(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e <= d {
		c = 65535
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		b = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+d<<1)), 0, 2))))
		if b&64512 != 55296 {
			c = b
		} else {
			g = d + 1
			if g == e {
				c = b
			} else {
				h = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+g<<1)), 0, 2))))
				if h&64512 != 56320 {
					c = b
				} else {
					c = b<<10 + h + -56613888
				}
			}
		}
	}
	return c
}
func Fn60015(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, k, l, b, c, e, f, d, g i
	switch l2 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = h
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c < e {
		d = e
		goto f
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if c <= f {
		g = c
		goto g
	}
	d = f
f:
	*I(p.Add(a, v(u(l0))+8)) = d
	g = d
g:
	return g
a:
	*I(p.Add(a, v(u(l0))+8)) = b
	c = b
	goto e
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = l + l1
	goto a
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = k + l1
	goto a
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = j + l1
	goto a
}
func Fn60038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, f, g, h, j, k, d, l, e, n, c i
	b = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	if b < f {
		c = b
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if g != 218 {
		goto b
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))))
	if h != 39 {
		goto b
	}
	if l1 == 0 {
		goto d
	}
	j = m.T0[l1].(func(*base.Module, i, i, i, i) i)(m, l2, l3, l4, l0+4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if j == 0 {
		goto b
	}
d:
	d = Fn60047(m, l6)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	e = 0
	n = *I(p.Add(a, u(l6)))
	if e < n {
		c = e
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l0
	return d
a:
	return c
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 3
	c = b
	goto a
c:
	return 0
}
func Fn60120(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var g, a, b, c, h, d, e i
	if -1 < l1 {
		a = l1
		goto a
	}
	g = Fn9478(m, l0)
	f = m.M
	a = g
a:
	if 6 < u(a+-2) {
		goto b
	}
	b = l0
	c = a + -1
c:
	h = i(*B(p.Add(f, base.MemoryEA(m, v(u(b)), 0, 1))))
	d = h&-33 + -65
	if 25 < u(d&255) {
		goto d
	}
	if c != 0 {
		b = b + 1
		c = c + -1
		goto c
	}
d:
	if u(d&255) < 26 {
		e = 1
		goto e
	}
b:
	e = 0
e:
	return e
}
func Fn60157(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, h, j, d, k, b, l i
	if u(l1) < 1114112 {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
		if l1 < e {
			c = i(u(l1) >> 4)
			f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 52, 1))))
			if f != 0 {
				h = *I(p.Add(a, v(u(l0))+12))
				j = *I(p.Add(a, u(l0)))
				d = 2
				k = *I(p.Add(a, base.MemoryEA(m, v(u(j+c<<(uint(d)%32))), 0, 4)))
				b = h + k<<(uint(d)%32) + l1&15<<(uint(d)%32)
			} else {
				g = *I(p.Add(a, u(l0)))
				b = g + c<<2
			}
		} else {
			b = l0 + 44
		}
	} else {
		b = l0 + 36
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	return l
}
func Fn60172(m *base.Module) int32 {
	a := m.M
	var g, h, j, l, n, o, q, c, b, r, s, t, d, e, f i
	_, _, _ = h, n, s
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18526260, 4)))
	h = Fn8038(m, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18526268, 4)))
	n = Fn8004(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = 0
	c = *I(p.Add(a, k[61]))
	if c == q {
		goto b
	}
	b = c
c:
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(24), 4)))))
	s = Fn8038(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(24), 4))), u(d))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	*I(p.Add(a, v(u(b))+28)) = d
	if e != 0 {
		b = e
		goto c
	}
b:
	f = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18526272, 4))) = f
	*I(p.Add(a, k[61])) = f
	return 1
a:
	return 0
}
func Fn60300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var f, n, o, h, a, j, k, g, q, b, c, l, d i
	_ = q
	f = *I(p.Add(e, base.MemoryEA(m, v(u(l0)), 848, 4)))
	n = *I(p.Add(e, base.MemoryEA(m, v(u(f+l2<<2)), 0, 4)))
	if n <= l1 {
		if l3 <= l2 {
			d = l3
		} else {
			o = *I(p.Add(e, base.MemoryEA(m, v(u(f+l3<<2+-4)), 0, 4)))
			if o <= l1 {
				d = l3
			} else {
				h = (l3 + l2) >> 1
				if h == l2 {
					d = l3
				} else {
					a = h
					j = l2
					k = l3
					for {
						g = *I(p.Add(e, base.MemoryEA(m, v(u(f+a<<2)), 0, 4)))
						q = base.B2i32(l1 < g)
						if l1 < g {
							b = j
						} else {
							b = a
						}
						if l1 < g {
							c = a
						} else {
							c = k
						}
						l = (b + c) >> 1
						if b != l {
							a = l
							j = b
							k = c
							continue
						}
						break
						break
					}
					d = c
				}
			}
		}
		return d
	}
	return l2
}
func Fn60339(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, g, j, b, l, d, n, o, q i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if e&4 == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = 1
	g = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f+-4, i(0), 4))), base.Ui32(c)))
	if g != c {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+16))
	b = j + -4
	if b == 11206224 {
		goto a
	}
	l = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if d == l {
		goto b
	}
	n = *I(p.Add(a, k[60]))
	m.T0[d].(func(*base.Module, i, i))(m, n, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
a:
	q = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(q)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = 0
	return
b:
	Fn9058(m, b)
	a = m.M
	goto a
c:
	return
}
func Fn60628(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, q, f, r, g, h, c, s, j, k, t, l, w, n, o i
	var d i
	b = 0
	if l1 < b {
		d = b
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if e <= l1 {
			d = b
		} else {
			q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
			f = l1 << 2
			r = *I(p.Add(a, base.MemoryEA(m, v(u(q+f)), 0, 4)))
			g = e + -1
			if u(g) <= u(l1) {
				o = g
			} else {
				h = l1
				c = f
				for {
					s = *I(p.Add(a, v(u(l0))+12))
					j = s + c
					k = 4
					t = *I(p.Add(a, base.MemoryEA(m, v(u(j+k)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = t
					l = h + 1
					w = *I(p.Add(a, v(u(l0))+4))
					n = w + -1
					if l < n {
						h = l
						c = c + k
						continue
					}
					break
					break
				}
				o = n
			}
			*I(p.Add(a, v(u(l0))+4)) = o
			d = r
		}
	}
	return d
}
func Fn60633(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, d, e, f, j, k, c, g, l i
	if l2 < 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h <= l2 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = l2 << 2
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 4)))
	if e == 0 {
		c = b
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if f == 0 {
		c = b
		goto b
	}
	m.T0[f].(func(*base.Module, i))(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+12))
	c = k
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 4))) = l1
	return
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if g == 0 {
		goto d
	}
	m.T0[g].(func(*base.Module, i))(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
d:
	return
c:
	return
}
func Fn60645(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h i
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11535592
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if b == 11206224 {
		goto a
	}
	e = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if c == e {
		goto b
	}
	f = *I(p.Add(a, k[60]))
	m.T0[c].(func(*base.Module, i, i))(m, f, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
a:
	*I(p.Add(a, v(u(l0))+16)) = 0
	return l0
b:
	Fn9058(m, b)
	a = m.M
	goto a
c:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn60653(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h i
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11535644
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if b == 11206224 {
		goto a
	}
	e = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if c == e {
		goto b
	}
	f = *I(p.Add(a, k[60]))
	m.T0[c].(func(*base.Module, i, i))(m, f, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
a:
	*I(p.Add(a, v(u(l0))+16)) = 0
	return l0
b:
	Fn9058(m, b)
	a = m.M
	goto a
c:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn60666(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, h, k, l, e, n, c, o, q, f, g, r i
	var s j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 668, 4)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 680, 8)))
	Fn60667(m, h, s, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+508))
	e = Fn52214(m, l+4, 335544321, 16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+508))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 672, 4))) = e
	if e != -1 {
		goto b
	}
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 676, 1))) = b(o)
	q = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q+496)), 0, 4)))
	if f != 0 {
		goto c
	}
	g = -1
d:
	return g
a:
	return 0
b:
	r = 1
	*B(p.Add(a, v(u(c))+665)) = b(r)
	return 0
c:
	g = f
	goto d
}
func Fn60806(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, e, l, n, o, f, c, g, q, r, h, b, s, j, t i
	var w, x, y, z, A i
	_, _, _ = n, w, A
	d = 18400760
	k = i(*B(p.Add(a, base.MemoryEA(m, 18400760, 0, 1))))
	if k&15 != 0 {
		goto d
	}
	e = 0
	l = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if l == e {
		goto e
	}
d:
	n = Fn9547(m, d, 0)
	a = m.M
e:
	o = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18527560, 4)))
	if f == o {
		goto a
	}
	c = f
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 164, 4)))
	r = Fn9471(m, l0, q)
	a = m.M
	if r == 0 {
		goto g
	}
	h = *I(p.Add(a, v(u(c))+4))
	if h == 0 {
		goto a
	}
	c = h
	goto f
b:
	A = Fn9550(m, 18400760)
	a = m.M
	return 0
c:
	if b == 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18527564, 4)))
	j = Fn52209(m, s, l1, 16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto h
	}
	if j != 0 {
		goto i
	}
	w = Fn9550(m, 18400760)
	a = m.M
	x = m.G1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+496)), 0, 4)))
	return y
a:
	b = 0
	goto c
g:
	b = g
	goto c
i:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	Fn9058(m, z)
	a = m.M
	*I(p.Add(a, v(u(b))+164)) = j
	goto b
h:
	return 0
}
func Fn60849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, d, g, h, e, k, l, f, n, o i
	var q j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
		if b == 0 {
		} else {
			q = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 2072, 8)))
			*J(p.Add(a, v(u(b))+2072)) = q + 1
		}
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 412, 4)))
	e = *I(p.Add(a, v(u(l0))+276))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+e*68)), 6, 1))))
	if k&128 == 0 {
		n = Fn61144(m, d, l1, e, l2, l3, l4)
		a = m.M
		o = m.ExcPending
		if o != 0 {
			return 0
		}
		return n
	}
	l = m.G1
	f = 120
	*I(p.Add(a, base.MemoryEA(m, v(u(l+496)), 0, 4))) = f
	return f
}
func Fn60850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, b, d, f, g, h, k, l, e, n, o i
	var q j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
		if b == 0 {
		} else {
			q = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 2072, 8)))
			*J(p.Add(a, v(u(b))+2072)) = q + 1
		}
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 412, 4)))
	h = *I(p.Add(a, v(u(l0))+276))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+h*68)), 6, 1))))
	if k&128 == 0 {
		n = Fn61144(m, d, l1, l2, l3, l4, l5)
		a = m.M
		o = m.ExcPending
		if o != 0 {
			return 0
		}
		return n
	}
	l = m.G1
	e = 120
	*I(p.Add(a, base.MemoryEA(m, v(u(l+496)), 0, 4))) = e
	return e
}
func Fn60851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, d, g, h, e, k, l, f, n, o i
	var q j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
		if b == 0 {
		} else {
			q = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 2072, 8)))
			*J(p.Add(a, v(u(b))+2072)) = q + 1
		}
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 412, 4)))
	e = *I(p.Add(a, v(u(l0))+276))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+e*68)), 6, 1))))
	if k&128 == 0 {
		n = Fn61144(m, d, l1, e, l2, l3, 6)
		a = m.M
		o = m.ExcPending
		if o != 0 {
			return 0
		}
		return n
	}
	l = m.G1
	f = 120
	*I(p.Add(a, base.MemoryEA(m, v(u(l+496)), 0, 4))) = f
	return f
}
func Fn60960(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, d, g, h, j, e, k, l, n, c i
	f = m.G0
	b = f - 16
	m.G0 = b
	if l0 != 0 {
		goto b
	}
	c = 1
a:
	m.G0 = b + 16
	return c
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l0
	d = Fn9478(m, l0)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 14887992, 4)))
	if u(d) < u(h) {
		c = g
		goto a
	}
	j = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18527588, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 296, 4)))
	l = Fn52312(m, e, b+8, j, k)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		c = base.B2i32(l == 0)
		goto a
	}
	return 0
}
func Fn61317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, d, k, l, n, o, e, q, c i
	var f, g j
	h = m.G0
	b = h - 16
	m.G0 = b
	d = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 168, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 168, 4)))
	e = Fn55796(m, l0, l, o, 2224, d, b+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	if 0 <= e {
		if e != 0 {
			c = d
		} else {
			f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
			g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
			c = base.B2i32(v(g) < v(f)) - base.B2i32(v(f) < v(g))
		}
	} else {
		c = -1
	}
	m.G0 = b + 16
	return c
}
func Fn61391(m *base.Module, l0 int32) {
	a := m.M
	var d, c, g, b, h, e, j, q, k, l, r, n, s, f, o, t i
	_ = q
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		if c == g {
			f = c
			o = d
		} else {
			b = g + -20
			for {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
				if h == 0 {
				} else {
					e = h
					for {
						j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
						q = Fn61377(m, e+12)
						a = m.M
						Fn9018(m, e, 32)
						a = m.M
						if j != 0 {
							e = j
							continue
						}
						break
						break
					}
				}
				k = *I(p.Add(a, u(b)))
				l = 0
				*I(p.Add(a, u(b))) = l
				if k == l {
				} else {
					r = *I(p.Add(a, v(u(b))+4))
					Fn9018(m, k, r<<2)
					a = m.M
				}
				if c != b {
					b = b + -20
					continue
				}
				break
				break
			}
			n = *I(p.Add(a, u(l0)))
			s = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
			f = s
			o = n
		}
		*I(p.Add(a, v(u(d))+4)) = c
		t = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
		Fn9018(m, f, t-f)
		a = m.M
	}
	return
}
func Fn61446(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, k, b, l, d, c, g, n, o, h, q, r, e i
	var s j
	_ = n
	if l0 != 0 {
		c = l0
		goto b
	}
	f = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	*I(p.Add(a, v(u(b))+8)) = f
	*I(p.Add(a, v(u(b))+4)) = 18574840
c:
	l = *I(p.Add(a, v(u(b))+4))
	d = Fn61826(m, l, b+8, b+12)
	a = m.M
	if d == 0 {
		goto d
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 504, 8)))
	if s != l1 {
		goto c
	}
d:
	m.G0 = b + 16
	c = d
b:
	g = 1
	if u(l3+-193) < 4294967104 {
		e = g
		goto a
	}
	if c == 0 {
		e = g
		goto a
	}
	n = 1408
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(1408), 4)))))
	h = o & -4
	q = h | 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1408), 4))), u(q))
	if l3 == 0 {
		goto e
	}
	base.MemoryCopy(m, c+1968, l2, l3)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2180, 4))) = l4
	*I(p.Add(a, v(u(c))+2160)) = l3
	r = h + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1408), 4))), u(r))
	e = 0
a:
	return e
}
func Fn61764(m *base.Module) {
	var c, a, h, d, j, k, e, b, l, n, f, g i
	_ = h
	c = 0
b:
	a = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, c<<2, i(18565232), 4)))))
	if a == 0 {
		goto a
	}
	h = 68
	d = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(68), 4)))))
	j = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(68), 4)))))
	k = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(72), 4)))))
	e = j + k*9216
	if u(e) <= u(d) {
		goto a
	}
	b = d
c:
	l = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, b+8, i(0), 4)))))
	if l&3 != 2 {
		goto d
	}
	Fn61846(m, b)
	n = m.ExcPending
	if n != 0 {
		goto e
	}
d:
	f = b + 9216
	if u(f) < u(e) {
		b = f
		goto c
	}
a:
	g = c + 1
	if g != 1024 {
		c = g
		goto b
	}
	return
e:
	return
}
func Fn61765(m *base.Module) {
	var c, a, h, d, j, k, e, b, l, n, f, g i
	_ = h
	c = 0
b:
	a = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, c<<2, i(18565232), 4)))))
	if a == 0 {
		goto a
	}
	h = 68
	d = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(68), 4)))))
	j = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(68), 4)))))
	k = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(72), 4)))))
	e = j + k*9216
	if u(e) <= u(d) {
		goto a
	}
	b = d
c:
	l = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, b+8, i(0), 4)))))
	if l&3 != 2 {
		goto d
	}
	Fn61850(m, b)
	n = m.ExcPending
	if n != 0 {
		goto e
	}
d:
	f = b + 9216
	if u(f) < u(e) {
		b = f
		goto c
	}
a:
	g = c + 1
	if g != 1024 {
		c = g
		goto b
	}
	return
e:
	return
}
func Fn61766(m *base.Module) {
	var c, a, h, d, j, k, e, b, l, n, f, g i
	_ = h
	c = 0
b:
	a = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, c<<2, i(18565232), 4)))))
	if a == 0 {
		goto a
	}
	h = 68
	d = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(68), 4)))))
	j = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(68), 4)))))
	k = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(72), 4)))))
	e = j + k*9216
	if u(e) <= u(d) {
		goto a
	}
	b = d
c:
	l = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, b+8, i(0), 4)))))
	if l&3 != 2 {
		goto d
	}
	Fn61851(m, b)
	n = m.ExcPending
	if n != 0 {
		goto e
	}
d:
	f = b + 9216
	if u(f) < u(e) {
		b = f
		goto c
	}
a:
	g = c + 1
	if g != 1024 {
		c = g
		goto b
	}
	return
e:
	return
}
func Fn61866(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, d, c, b, e, f i
	var r, g, s, t, w, x, h, y, k, z, A, B, C, D, E, F j
	var G, H, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y j
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao j
	var ap, l, aq, n, ar, as, at, o j
	q = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	if d == q {
	} else {
		c = l0
		b = l1
		for {
			r = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
			if r == 0 {
			} else {
				g = *J(p.Add(a, u(c)))
				if g == 0 {
				} else {
					s = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
					*J(p.Add(a, u(b))) = s + g
					t = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
					w = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
					*J(p.Add(a, v(u(b))+8)) = t + w
					x = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
					h = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
					if v(x) <= v(h) {
					} else {
						*J(p.Add(a, v(u(b))+16)) = h
					}
					y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
					k = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
					if v(k) <= v(y) {
					} else {
						*J(p.Add(a, v(u(b))+24)) = k
					}
					z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
					A = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
					*J(p.Add(a, v(u(b))+32)) = z + A
					B = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
					C = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
					*J(p.Add(a, v(u(b))+40)) = B + C
					D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
					E = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
					*J(p.Add(a, v(u(b))+48)) = D + E
					F = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
					G = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
					*J(p.Add(a, v(u(b))+56)) = F + G
					H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
					K = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
					*J(p.Add(a, v(u(b))+64)) = H + K
					L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
					N = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8)))
					*J(p.Add(a, v(u(b))+72)) = L + N
					O = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8)))
					P = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
					*J(p.Add(a, v(u(b))+80)) = O + P
					Q = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8)))
					R = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8)))
					*J(p.Add(a, v(u(b))+88)) = Q + R
					S = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8)))
					T = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8)))
					*J(p.Add(a, v(u(b))+96)) = S + T
					U = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8)))
					V = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8)))
					*J(p.Add(a, v(u(b))+104)) = U + V
					W = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
					X = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8)))
					*J(p.Add(a, v(u(b))+112)) = W + X
					Y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8)))
					Z = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8)))
					*J(p.Add(a, v(u(b))+120)) = Y + Z
					aa = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8)))
					ab = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8)))
					*J(p.Add(a, v(u(b))+128)) = aa + ab
					ac = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8)))
					ad = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8)))
					*J(p.Add(a, v(u(b))+136)) = ac + ad
					ae = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 8)))
					af = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8)))
					*J(p.Add(a, v(u(b))+144)) = ae + af
					ag = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 8)))
					ah = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 8)))
					*J(p.Add(a, v(u(b))+152)) = ag + ah
					ai = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 8)))
					aj = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8)))
					*J(p.Add(a, v(u(b))+160)) = ai + aj
					ak = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 8)))
					al = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8)))
					*J(p.Add(a, v(u(b))+168)) = ak + al
					am = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8)))
					an = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8)))
					*J(p.Add(a, v(u(b))+176)) = am + an
					ao = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8)))
					ap = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8)))
					*J(p.Add(a, v(u(b))+184)) = ao + ap
					l = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8)))
					aq = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 8)))
					if v(l) <= v(aq) {
					} else {
						*J(p.Add(a, v(u(b))+192)) = l
					}
					n = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8)))
					ar = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 8)))
					if v(n) <= v(ar) {
					} else {
						*J(p.Add(a, v(u(b))+200)) = n
					}
					as = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 8)))
					at = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 8)))
					*J(p.Add(a, v(u(b))+208)) = as + at
				}
				o = 0
				*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = o
				*J(p.Add(a, u(c))) = o
				*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = -1
				base.MemoryFill(m, c+24, i(0), i(192))
			}
			e = 216
			f = c + e
			if u(f) < u(l0+d*216) {
				c = f
				b = b + e
				continue
			}
			break
			break
		}
	}
	return
}
func Fn61895(m *base.Module) {
	var f u
	a := m.M
	var g, e, z, h, A, C, j, c, D, d, E, F, G, H, I, J i
	var K, L, N, O, l, n, o, q, r, s, t, w, x, y i
	_, _ = z, F
	g = 0
	for {
		f++
		if f&4095 == 0 {
			base.SpinRelax()
		}
		e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g<<2, i(18574988), 4)))))
		if e == 0 {
		} else {
			z = 68
			h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
			A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
			C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
			j = A + C*3904
			if u(j) <= u(h) {
			} else {
				c = h
				for {
					f++
					if f&4095 == 0 {
						base.SpinRelax()
					}
					D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c+464, i(0), 4)))))
					if D&3 != 2 {
					} else {
						d = 0
						E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 437, 1))))
						if E != 1 {
							l = d
							n = d
							o = d
							q = d
							r = d
							s = d
							t = d
							w = d
						} else {
							F = 0
							G = i(*B(p.Add(a, base.MemoryEA(m, 0, 18690752, 1))))
							H = i(*B(p.Add(a, k[62])))
							I = i(*B(p.Add(a, k[63])))
							J = i(*B(p.Add(a, k[64])))
							K = i(*B(p.Add(a, k[65])))
							L = i(*B(p.Add(a, k[66])))
							N = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691328, 1))))
							O = i(*B(p.Add(a, k[67])))
							l = O
							n = N
							o = L
							q = K
							r = J
							s = I
							t = H
							w = G
						}
						*B(p.Add(a, base.MemoryEA(m, v(u(c)), 445, 1))) = b(w)
						*B(p.Add(a, v(u(c))+444)) = b(t)
						*B(p.Add(a, v(u(c))+443)) = b(s)
						*B(p.Add(a, v(u(c))+442)) = b(r)
						*B(p.Add(a, v(u(c))+441)) = b(q)
						*B(p.Add(a, v(u(c))+440)) = b(o)
						*B(p.Add(a, v(u(c))+439)) = b(n)
						*B(p.Add(a, v(u(c))+438)) = b(l)
					}
					x = c + 3904
					if u(x) < u(j) {
						c = x
						continue
					}
					break
					break
				}
			}
		}
		y = g + 1
		if y != 256 {
			g = y
			continue
		}
		break
		break
	}
	return
}
func Fn61902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, e, b, f, c, g, j i
	base.MemoryFill(m, l0, i(0), i(172))
	Fn61900(m, l0+24, l6, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l4
	*I(p.Add(a, v(u(l0))+12)) = l3 & 4096
	*I(p.Add(a, v(u(l0))+8)) = l3
	e = 257
	*H(p.Add(a, v(u(l0))+4)) = h(e)
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4))) = b
	*I(p.Add(a, u(l0))) = l6
	if l5 == b {
		goto b
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if f == 0 {
		goto b
	}
	c = 0
	g = Fn52209(m, c, l5, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+168)) = g
b:
	return
a:
	return
}
func Fn61989(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, h, j, d, k, l, n, o, q, f, r, g, c i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == 0 {
		goto c
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if h&j == 0 {
		goto a
	}
	c = 1
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))) = b(c)
	return
a:
	q = *I(p.Add(a, v(u(l0))+4))
	f = i(*T(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if r != 0 {
		goto d
	}
	g = f
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g
	c = 0
	goto b
c:
	d = 1
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if k != d {
		goto f
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if l == 0 {
		goto a
	}
	c = d
	goto b
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1690, 1))))
	if o != 0 {
		c = d
		goto b
	}
	goto a
d:
	g = f & 65535
	goto e
}
func Fn61990(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, h, j, d, k, l, n, o, q, f, r, g, c i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == 0 {
		goto c
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if h&j == 0 {
		goto a
	}
	c = 1
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))) = b(c)
	return
a:
	q = *I(p.Add(a, v(u(l0))+4))
	f = i(*T(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if r != 0 {
		goto d
	}
	g = f
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g
	c = 0
	goto b
c:
	d = 1
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if k != d {
		goto f
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if l == 0 {
		goto a
	}
	c = d
	goto b
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1690, 1))))
	if o != 0 {
		c = d
		goto b
	}
	goto a
d:
	g = f & 65535
	goto e
}
func Fn62108(m *base.Module) int32 {
	b := m.M
	var e, a, f, c, g, d i
	e = m.G0
	a = e - 16
	m.G0 = a
	f = m.G1
	c = *I(p.Add(b, base.MemoryEA(m, v(u(f+544)), 0, 4)))
	if c != 0 {
		goto a
	}
	d = 128
b:
	m.G0 = a + 16
	return d
a:
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = c
	*I(p.Add(b, v(u(a))+8)) = 11541288
	Fn61628(m, 18540956, a+8)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		d = 0
		goto b
	}
	return 0
}
func Fn62166(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var o u
	a := m.M
	var q, r, s, t, f, c, w, g, d, h, e, x, y, z, l, n i
	var A, C, D i
	var E j
	_, _, _, _ = q, s, y, A
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1003272, 4))) = l1
	q = Fn9559(m, 17820816, 0)
	a = m.M
	E = *J(p.Add(a, base.MemoryEA(m, 0, 17902160, 8)))
	*J(p.Add(a, v(u(l0))+v(k[68]))) = E
	r = *I(p.Add(a, v(u(l0))+v(k[69])))
	s = Fn22984(m, 1, r, l2, l0+921652)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	f = 17820816
c:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, 17820816, 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, 17820816, 4, 4)))
	g = 0
	d = c & 2147483647
	if d == 1 {
		goto d
	}
	h = c + -1
e:
	if d == 2147483647 {
		goto f
	}
	e = h
g:
	x = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(c), base.Ui32(e)))
	if c != x {
		goto c
	}
	if e != 0 {
		goto a
	}
	if w != 0 {
		goto h
	}
	if -1 < c {
		goto a
	}
h:
	y = Fn9368(m, f, d)
	a = m.M
a:
	z = *I(p.Add(a, v(u(l0))+v(k[70])))
	l = *I(p.Add(a, v(u(l0))+v(k[71])))
	if l < 0 {
		goto i
	}
	n = l
j:
	A = Fn62167(m, l0+32, n)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = 1
		*B(p.Add(a, v(u(l0))+v(k[72]))) = b(D)
		return
	}
b:
	return
d:
	h = g
	goto e
f:
	e = g
	goto g
i:
	n = z
	goto j
}
func Fn62253(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, h, b i
	var d, k, l, n, o, e, q, f j
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if g != 1 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		if c == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
			b = c + h<<5
			d = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
			if d == 0 {
			} else {
				k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
				*J(p.Add(a, v(u(l0))+8)) = k + d
				l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
				n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
				*J(p.Add(a, v(u(l0))+16)) = l + n
				o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
				e = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
				if v(o) <= v(e) {
				} else {
					*J(p.Add(a, v(u(l0))+24)) = e
				}
				q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
				f = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
				if v(f) <= v(q) {
				} else {
					*J(p.Add(a, v(u(l0))+32)) = f
				}
			}
		}
	}
	return
}
func Fn62254(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, h, b i
	var d, k, l, n, o, e, q, f j
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if g != 1 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		if c == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
			b = c + h<<5
			d = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
			if d == 0 {
			} else {
				k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
				*J(p.Add(a, v(u(l0))+8)) = k + d
				l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
				n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
				*J(p.Add(a, v(u(l0))+16)) = l + n
				o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
				e = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
				if v(o) <= v(e) {
				} else {
					*J(p.Add(a, v(u(l0))+24)) = e
				}
				q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
				f = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
				if v(f) <= v(q) {
				} else {
					*J(p.Add(a, v(u(l0))+32)) = f
				}
			}
		}
	}
	return
}
func Fn62255(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, h, b i
	var d, k, l, n, o, e, q, f j
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if g != 1 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		if c == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
			b = c + h<<5
			d = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
			if d == 0 {
			} else {
				k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
				*J(p.Add(a, v(u(l0))+8)) = k + d
				l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
				n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
				*J(p.Add(a, v(u(l0))+16)) = l + n
				o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
				e = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
				if v(o) <= v(e) {
				} else {
					*J(p.Add(a, v(u(l0))+24)) = e
				}
				q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
				f = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
				if v(f) <= v(q) {
				} else {
					*J(p.Add(a, v(u(l0))+32)) = f
				}
			}
		}
	}
	return
}
func Fn62256(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, h, b i
	var d, k, l, n, o, e, q, f j
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if g != 1 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		if c == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
			b = c + h<<5
			d = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
			if d == 0 {
			} else {
				k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
				*J(p.Add(a, v(u(l0))+8)) = k + d
				l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
				n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
				*J(p.Add(a, v(u(l0))+16)) = l + n
				o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
				e = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
				if v(o) <= v(e) {
				} else {
					*J(p.Add(a, v(u(l0))+24)) = e
				}
				q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
				f = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
				if v(f) <= v(q) {
				} else {
					*J(p.Add(a, v(u(l0))+32)) = f
				}
			}
		}
	}
	return
}
func Fn62260(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, h, b i
	var d, k, l, n, o, e, q, f j
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	if g != 1 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		if c == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
			b = c + h<<5
			d = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
			if d == 0 {
			} else {
				k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
				*J(p.Add(a, v(u(l0))+8)) = k + d
				l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
				n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
				*J(p.Add(a, v(u(l0))+16)) = l + n
				o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
				e = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
				if v(o) <= v(e) {
				} else {
					*J(p.Add(a, v(u(l0))+24)) = e
				}
				q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
				f = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
				if v(f) <= v(q) {
				} else {
					*J(p.Add(a, v(u(l0))+32)) = f
				}
			}
		}
	}
	return
}
func Fn62261(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, h, b i
	var d, k, l, n, o, e, q, f j
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	if g != 1 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		if c == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
			b = c + h<<5
			d = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
			if d == 0 {
			} else {
				k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
				*J(p.Add(a, v(u(l0))+8)) = k + d
				l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
				n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
				*J(p.Add(a, v(u(l0))+16)) = l + n
				o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
				e = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
				if v(o) <= v(e) {
				} else {
					*J(p.Add(a, v(u(l0))+24)) = e
				}
				q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
				f = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
				if v(f) <= v(q) {
				} else {
					*J(p.Add(a, v(u(l0))+32)) = f
				}
			}
		}
	}
	return
}
func Fn62262(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, h, b i
	var d, k, l, n, o, e, q, f j
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	if g != 1 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		if c == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
			b = c + h<<5
			d = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
			if d == 0 {
			} else {
				k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
				*J(p.Add(a, v(u(l0))+8)) = k + d
				l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
				n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
				*J(p.Add(a, v(u(l0))+16)) = l + n
				o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
				e = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
				if v(o) <= v(e) {
				} else {
					*J(p.Add(a, v(u(l0))+24)) = e
				}
				q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
				f = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
				if v(f) <= v(q) {
				} else {
					*J(p.Add(a, v(u(l0))+32)) = f
				}
			}
		}
	}
	return
}
func Fn62263(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, h, b i
	var d, k, l, n, o, e, q, f j
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	if g != 1 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		if c == 0 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
			b = c + h<<5
			d = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
			if d == 0 {
			} else {
				k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
				*J(p.Add(a, v(u(l0))+8)) = k + d
				l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
				n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
				*J(p.Add(a, v(u(l0))+16)) = l + n
				o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
				e = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
				if v(o) <= v(e) {
				} else {
					*J(p.Add(a, v(u(l0))+24)) = e
				}
				q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
				f = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
				if v(f) <= v(q) {
				} else {
					*J(p.Add(a, v(u(l0))+32)) = f
				}
			}
		}
	}
	return
}
func Fn62280(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b i
	var c, d, k, l, n, e, f, o j
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18699972, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = g + h<<5
	c = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	if c|d == 0 {
	} else {
		k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		*J(p.Add(a, v(u(l0))+16)) = k + c
		l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		*J(p.Add(a, v(u(l0))+24)) = l + d
		n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
		e = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
		if v(n+-1) < v(e) {
		} else {
			*J(p.Add(a, v(u(l0))+32)) = e
		}
		f = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
		o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		if v(f) <= v(o) {
		} else {
			*J(p.Add(a, v(u(l0))+40)) = f
		}
	}
	return
}
func Fn62368(m *base.Module, l0 int32, l1 int32) {
	var g u
	a := m.M
	var b, h, t, c, w, l, x, y, z, n, d, e, j, A, f, B i
	var o, C, D, E, q, k, r, F, G, s, H, J, K i
	_, _ = w, B
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6932), 4)))))
	h = 0
e:
	g++
	if g&8191 == 0 {
		base.SpinRelax()
	}
	t = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18574988+h, i(0), 4)))))
	if c == t {
		goto a
	}
	w = 68
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	if u(b) < u(l) {
		goto a
	}
	if u(x+y*3904) <= u(b) {
		goto a
	}
	z = base.I32_rem_u_s(b-l, i(3904))
	if z == 0 {
		d = b
		goto f
	}
a:
	n = h + 4
	if n != 1024 {
		h = n
		goto e
	}
	d = 0
f:
	if d == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 3768, 4)))
	j = 0
g:
	g++
	if g&8191 == 0 {
		base.SpinRelax()
	}
	A = 0
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18541104+j, i(0), 4)))))
	if f == A {
		goto c
	}
	B = 68
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	if u(e) < u(o) {
		goto c
	}
	if u(C+D*896) <= u(e) {
		goto c
	}
	E = base.I32_rem_u_s(e-o, i(896))
	if E == 0 {
		k = e
		goto h
	}
c:
	q = j + 4
	if q != 512 {
		j = q
		goto g
	}
	k = 0
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if k == 0 {
		goto i
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 808, 4)))
	if F == r {
		goto d
	}
b:
	return
d:
	s = *I(p.Add(a, v(u(l0))+4))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 28, 4)))
	m.T0[J].(func(*base.Module, i, i))(m, s, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto j
	}
	goto b
i:
	G = *I(p.Add(a, v(u(d))+3760))
	if G != r {
		goto b
	}
	goto d
j:
	return
}
func Fn62370(m *base.Module, l0 int32, l1 int32) {
	var g u
	a := m.M
	var b, h, t, c, w, l, x, y, z, n, d, e, j, A, f, B i
	var o, C, D, E, q, k, r, F, G, s, H, J, K i
	_, _ = w, B
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6932), 4)))))
	h = 0
e:
	g++
	if g&8191 == 0 {
		base.SpinRelax()
	}
	t = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18574988+h, i(0), 4)))))
	if c == t {
		goto a
	}
	w = 68
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	if u(b) < u(l) {
		goto a
	}
	if u(x+y*3904) <= u(b) {
		goto a
	}
	z = base.I32_rem_u_s(b-l, i(3904))
	if z == 0 {
		d = b
		goto f
	}
a:
	n = h + 4
	if n != 1024 {
		h = n
		goto e
	}
	d = 0
f:
	if d == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 3768, 4)))
	j = 0
g:
	g++
	if g&8191 == 0 {
		base.SpinRelax()
	}
	A = 0
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18541104+j, i(0), 4)))))
	if f == A {
		goto c
	}
	B = 68
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	if u(e) < u(o) {
		goto c
	}
	if u(C+D*896) <= u(e) {
		goto c
	}
	E = base.I32_rem_u_s(e-o, i(896))
	if E == 0 {
		k = e
		goto h
	}
c:
	q = j + 4
	if q != 512 {
		j = q
		goto g
	}
	k = 0
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if k == 0 {
		goto i
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 804, 4)))
	if F == r {
		goto d
	}
b:
	return
d:
	s = *I(p.Add(a, v(u(l0))+4))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 28, 4)))
	m.T0[J].(func(*base.Module, i, i))(m, s, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto j
	}
	goto b
i:
	G = *I(p.Add(a, v(u(d))+3764))
	if G != r {
		goto b
	}
	goto d
j:
	return
}
func Fn62454(m *base.Module) {
	a := m.M
	var d, c, k, e, l, n, f, b, o, g, q, r, s, t, h, j i
	_ = k
	d = 0
	for {
		c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d<<2, i(18542488), 4)))))
		if c == 0 {
		} else {
			k = 68
			e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
			l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
			n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
			f = l + n*768
			if u(f) <= u(e) {
			} else {
				b = e
				for {
					o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b+436, i(0), 4)))))
					if o&3 != 2 {
					} else {
						g = 1
						q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
						if q != g {
						} else {
							r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 732, 4)))
							if r == 0 {
							} else {
								s = Fn61783(m, b)
								a = m.M
								t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18695460), 4)))))
								Fn61875(m, g, s, t)
								a = m.M
							}
						}
					}
					h = b + 768
					if u(h) < u(f) {
						b = h
						continue
					}
					break
					break
				}
			}
		}
		j = d + 1
		if j != 128 {
			d = j
			continue
		}
		break
		break
	}
	return
}
func Fn62470(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, g, h, d, k, e, l, n, o i
	var q, r, s, t j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < f {
	} else {
		g = *I(p.Add(a, u(c)))
		h = *I(p.Add(a, v(u(c))+8))
		Fn9018(m, g, h&2147483647)
		a = m.M
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(c))) = q
	d = 8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 4))) = k
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))) = b(e)
	*B(p.Add(a, u(l1))) = b(e)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = r
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = s
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = t
	return
}
func Fn62596(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d i
	var e j
	a = Fn9012(m, 448)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	e = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 8))) = e
	*I(p.Add(c, v(u(a))+4)) = 15041972
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 120, 4))) = d
	*I(p.Add(c, u(a))) = 11550340
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 380, 4))) = d
	*B(p.Add(c, v(u(a))+24)) = b(d)
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 424, 8))) = e
	*B(p.Add(c, v(u(a))+124)) = b(d)
	*I(p.Add(c, v(u(a))+8)) = a + 424
	*J(p.Add(c, base.MemoryEA(m, v(u(a+432)), 0, 8))) = e
	*I(p.Add(c, base.MemoryEA(m, v(u(a+440)), 0, 4))) = d
	return a
}
func Fn62780(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, e, h, j, c, d, k, l, n, f, o, b i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	if e == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, h, l1, e)
b:
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18695452, 4)))
	if j == 0 {
		return 137
	}
	c = 134
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if d == 0 {
		b = c
		goto a
	}
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701404), 4)))))
	if u(k) < u(d) {
		b = c
		goto a
	}
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18701340, 4)))
	f = n + d<<8 + -256
	if f == l {
		b = c
		goto a
	}
	Fn62779(m, l0, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	b = 0
a:
	return b
c:
	return 0
}
func Fn62793(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, d, h, e, l, n, o, b, q, r, s, c i
	var t j
	_ = l
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18666888, 4)))
	if f == 0 {
		return 137
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	if d == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, h, l1, d)
b:
	e = 134
	l = 0
	n = *I(p.Add(a, k[73]))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 7560, 4)))
	b = n + o*4160
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if q&3 != 2 {
		c = e
		goto a
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 544, 8)))
	if t == 0 {
		c = e
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 7564, 4)))
	Fn62792(m, l0, b, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	c = 0
a:
	return c
c:
	return 0
}
func Fn62848(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11553964
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 592, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+588)) = c
		*B(p.Add(a, v(u(l0))+592)) = b(c)
		f = *I(p.Add(a, v(u(l0))+576))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, v(u(l0))+576)) = 0
	}
	g = i(*B(p.Add(a, v(u(l0))+308)))
	if g != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+304)) = d
		*B(p.Add(a, v(u(l0))+308)) = b(d)
		h = *I(p.Add(a, v(u(l0))+292))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+292)) = 0
	}
	return l0
}
func Fn62849(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11553964
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 592, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+588)) = c
		*B(p.Add(a, v(u(l0))+592)) = b(c)
		f = *I(p.Add(a, v(u(l0))+576))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, v(u(l0))+576)) = 0
	}
	g = i(*B(p.Add(a, v(u(l0))+308)))
	if g != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+304)) = d
		*B(p.Add(a, v(u(l0))+308)) = b(d)
		h = *I(p.Add(a, v(u(l0))+292))
		Fn9058(m, h)
		a = m.M
	}
	Fn9018(m, l0, 632)
	a = m.M
	return
}
func Fn62918(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, e, h, j, c, d, k, l, n, f, o, q, b i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	if e == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, h, l1, e)
b:
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18695456, 4)))
	if j == 0 {
		return 137
	}
	c = 134
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 4)))
	if d == 0 {
		b = c
		goto a
	}
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701412), 4)))))
	if u(k) < u(d) {
		b = c
		goto a
	}
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18701344, 4)))
	f = n + d*192 + -192
	if f == l {
		b = c
		goto a
	}
	o = Fn62917(m, l0, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	b = o
a:
	return b
c:
	return 0
}
func Fn63069(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11556612
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 476, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+472)) = c
		*B(p.Add(a, v(u(l0))+476)) = b(c)
		f = *I(p.Add(a, v(u(l0))+460))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, v(u(l0))+460)) = 0
	}
	g = i(*B(p.Add(a, v(u(l0))+188)))
	if g != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+184)) = d
		*B(p.Add(a, v(u(l0))+188)) = b(d)
		h = *I(p.Add(a, v(u(l0))+172))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+172)) = 0
	}
	return l0
}
func Fn63076(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, c i
	var d j
	a = Fn9012(m, 480)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	c = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 284, 4))) = c
	*J(p.Add(b, v(u(a))+276)) = 4294967295
	*I(p.Add(b, v(u(a))+16)) = c
	*I(p.Add(b, v(u(a))+4)) = 15046092
	*I(p.Add(b, v(u(a))+12)) = 18718720
	d = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 456, 8))) = d
	*I(p.Add(b, u(a))) = 11557252
	*I(p.Add(b, v(u(a))+8)) = a + 456
	*J(p.Add(b, base.MemoryEA(m, v(u(a+464)), 0, 8))) = d
	*I(p.Add(b, base.MemoryEA(m, v(u(a+472)), 0, 4))) = c
	return a
}
func Fn63384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, c, d, a, g, e i
	f = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if f != 1 {
		goto b
	}
	a = l1 ^ 1
a:
	g = *I(p.Add(b, v(u(l0))+8))
	switch g {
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
	default:
		e = 0
	}
h:
	return e
b:
	c = -1
	if l1 != 0 {
		a = c
		goto a
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if u(l2) < u(d) {
		a = c
		goto a
	}
	a = base.B2i32(u(d) < u(l2))
	goto a
f:
	e = base.B2i32(0 < a)
	goto h
g:
	return i(u(a) >> 31)
e:
	return base.B2i32(a < 1)
d:
	return base.B2i32(-1 < a)
c:
	return base.B2i32(a == 0)
}
func Fn63385(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	b := m.M
	var f, c, a, g, d i
	var e j
	f = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if f != 1 {
		goto b
	}
	a = l1 ^ 1
a:
	g = *I(p.Add(b, v(u(l0))+8))
	switch g {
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
	default:
		d = 0
	}
h:
	return d
b:
	c = -1
	if l1 != 0 {
		a = c
		goto a
	}
	e = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if v(l2) < v(e) {
		a = c
		goto a
	}
	a = base.B2i32(v(e) < v(l2))
	goto a
f:
	d = base.B2i32(0 < a)
	goto h
g:
	return i(u(a) >> 31)
e:
	return base.B2i32(a < 1)
d:
	return base.B2i32(-1 < a)
c:
	return base.B2i32(a == 0)
}
func Fn63387(m *base.Module, l0 int32, l1 int32) int32 {
	var t u
	a := m.M
	var d, g, w, e, x, l, y, z, A, n, h, k, C, D, E, o i
	var b, F, q, c, r i
	var f, s j
	_ = x
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = 0
d:
	t++
	if t&8191 == 0 {
		base.SpinRelax()
	}
	w = 0
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18574988+g, i(0), 4)))))
	if e == w {
		goto b
	}
	x = 68
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	if u(d) < u(l) {
		goto b
	}
	if u(y+z*3904) <= u(d) {
		goto b
	}
	A = base.I32_rem_u_s(d-l, i(3904))
	if A == 0 {
		h = d
		goto e
	}
b:
	n = g + 4
	if n != 1024 {
		g = n
		goto d
	}
	h = 0
e:
	if h != 0 {
		goto f
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	C = *I(p.Add(a, v(u(l0))+8))
	switch C {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
		r = 0
	case 4:
		goto j
	}
k:
	return r
f:
	f = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 504, 8)))
	D = base.B2i32(f == 0)
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if E != 1 {
		goto l
	}
	b = D ^ 1
c:
	F = *I(p.Add(a, v(u(l0))+8))
	switch F {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	default:
		q = 0
	}
r:
	c = q
a:
	r = c
	goto k
j:
	return base.B2i32(k&255 == 0)
i:
	return 1
h:
	return base.B2i32(k&255 != 0)
g:
	return base.B2i32(k&255 != 0)
l:
	o = -1
	if f == 0 {
		b = o
		goto c
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if v(f) < v(s) {
		b = o
		goto c
	}
	b = base.B2i32(v(s) < v(f))
	goto c
p:
	q = base.B2i32(0 < b)
	goto r
q:
	c = i(u(b) >> 31)
	goto a
o:
	c = base.B2i32(b < 1)
	goto a
n:
	c = base.B2i32(-1 < b)
	goto a
m:
	c = base.B2i32(b == 0)
	goto a
}
func Fn63404(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, j, k, s, l, e, n, g, h, o, q, t, w, c, f i
	var d i
	r = m.G0
	b = r - 64
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4)))
	if j != 0 {
		goto d
	}
	l = 0
	e = 1
e:
	n = l0 + 13
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 656, 4)))
	h = i(*B(p.Add(a, v(u(l0))+12)))
	o = *I(p.Add(a, v(u(l0))+8))
	if o != 0 {
		goto f
	}
	q = e & h
	if e != 0 {
		f = q
		goto b
	}
	if h != 0 {
		f = q
		goto b
	}
	if g == l {
		goto g
	}
	d = 0
a:
	m.G0 = b + 64
	return d
d:
	k = Fn61772(m, b, 47, b+60, l1+32, j)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		l = k
		e = base.B2i32(k == 0)
		goto e
	}
	return 0
b:
	d = f
	goto a
f:
	if h == 0 {
		goto h
	}
	c = e ^ 1
c:
	switch o + -1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
		f = 0
		goto b
	}
g:
	t = Fn9479(m, b, n, g)
	a = m.M
	d = base.B2i32(t == 0)
	goto a
h:
	if e != 0 {
		c = -1
		goto c
	}
	w = Fn9479(m, b, n, g)
	a = m.M
	c = w
	goto c
k:
	f = base.B2i32(0 < c)
	goto b
l:
	d = i(u(c) >> 31)
	goto a
j:
	d = base.B2i32(c < 1)
	goto a
i:
	d = base.B2i32(-1 < c)
	goto a
}
func Fn63406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, c, d, a, g, e i
	f = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if f != 1 {
		goto b
	}
	a = l1 ^ 1
a:
	g = *I(p.Add(b, v(u(l0))+8))
	switch g {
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
	default:
		e = 0
	}
h:
	return e
b:
	c = -1
	if l1 != 0 {
		a = c
		goto a
	}
	d = i(*S(p.Add(b, base.MemoryEA(m, v(u(l0)), 13, 1))))
	if l2 < d {
		a = c
		goto a
	}
	a = base.B2i32(d < l2)
	goto a
f:
	e = base.B2i32(0 < a)
	goto h
g:
	return i(u(a) >> 31)
e:
	return base.B2i32(a < 1)
d:
	return base.B2i32(-1 < a)
c:
	return base.B2i32(a == 0)
}
func Fn63408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, c, d, a, g, e i
	f = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if f != 1 {
		goto b
	}
	a = l1 ^ 1
a:
	g = *I(p.Add(b, v(u(l0))+8))
	switch g {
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
	default:
		e = 0
	}
h:
	return e
b:
	c = -1
	if l1 != 0 {
		a = c
		goto a
	}
	d = i(*S(p.Add(b, base.MemoryEA(m, v(u(l0)), 13, 1))))
	if l2 < d {
		a = c
		goto a
	}
	a = base.B2i32(d < l2)
	goto a
f:
	e = base.B2i32(0 < a)
	goto h
g:
	return i(u(a) >> 31)
e:
	return base.B2i32(a < 1)
d:
	return base.B2i32(-1 < a)
c:
	return base.B2i32(a == 0)
}
func Fn63502(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d i
	var e j
	a = Fn9012(m, 464)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 8))) = 0
	*I(p.Add(c, v(u(a))+4)) = 15048884
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 116, 4))) = d
	*I(p.Add(c, u(a))) = 11563348
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 376, 4))) = d
	*B(p.Add(c, v(u(a))+20)) = b(d)
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 460, 4))) = d
	e = 4294967296
	*J(p.Add(c, v(u(a))+452)) = e
	*J(p.Add(c, v(u(a))+444)) = e
	*B(p.Add(c, v(u(a))+120)) = b(d)
	*I(p.Add(c, v(u(a))+8)) = a + 444
	return a
}
func Fn63842(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, g, h, f i
	var c j
	b = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = c
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4284, 4))) = b
	*I(p.Add(a, u(l0))) = 11568636
	d = l0 + 20
	*I(p.Add(a, v(u(l0))+8)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = c
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18695420, 4)))
	if e == b {
		f = b
		goto a
	}
	g = Fn52206(m, e, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	f = g
a:
	*I(p.Add(a, v(u(l0))+v(k[74]))) = 0
	*I(p.Add(a, v(u(l0))+v(k[75]))) = f
	return l0
b:
	return 0
}
func Fn63988(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, e, j, c, d, k, l, n, f, b i
	g = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691457, 1))))
	if g != 1 {
		b = 137
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
		if e == 0 {
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			base.MemoryCopy(m, j, l1, e)
		}
		c = 134
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
		if d == 0 {
			b = c
		} else {
			k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701376), 4)))))
			if u(k) < u(d) {
				b = c
			} else {
				l = 0
				n = *I(p.Add(a, base.MemoryEA(m, 0, 18701332, 4)))
				f = n + d<<8 + -256
				if f == l {
					b = c
				} else {
					*I(p.Add(a, v(u(l0))+20)) = f
					b = 0
				}
			}
		}
	}
	return b
}
func Fn64194(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d i
	var e j
	a = Fn9012(m, 896)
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
	*I(p.Add(c, v(u(a))+4)) = 15054656
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 152, 4))) = d
	*I(p.Add(c, u(a))) = 11574224
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 412, 4))) = d
	*B(p.Add(c, v(u(a))+56)) = b(d)
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 608, 4))) = d
	*B(p.Add(c, v(u(a))+156)) = b(d)
	*B(p.Add(c, v(u(a))+416)) = b(d)
	*I(p.Add(c, v(u(a))+8)) = a + 20
	return a
}
func Fn64369(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, j, k i
	d = m.G0
	b = d - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11576896
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 784
	Fn45313(m, b+12)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 768, 1))))
	if f != 1 {
		goto a
	}
	g = i(*B(p.Add(a, v(u(l0))+748)))
	if g&1 != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+744))
	if c == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	m.T0[j].(func(*base.Module, i))(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return l0
b:
	return 0
}
func Fn64513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var d, a, b, e, f, g, h i
	var k j
	_ = f
	d = m.G0
	a = d - 16
	m.G0 = a
	b = Fn64500(m, l0, l1, l2)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(b)), 0, 4))) = 11578412
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4))) = b
	*I(p.Add(c, v(u(a))+8)) = b
	f = Fn64514(m, b+400, 1024, a+12, a+8, l3)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	m.G0 = a + 16
	return b
a:
	return 0
b:
	h = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(b)), 0, 4))) = 11578324
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
	goto a
}
func Fn64527(m *base.Module, l0 int32) {
	a := m.M
	var h, c, b, d, j, e, f, g, k i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if h == 0 {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+24))
	if c == 0 {
		goto c
	}
	b = c
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn64520(m, l0+28, b, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	if d != 0 {
		b = d
		goto d
	}
c:
	e = 0
	*I(p.Add(a, v(u(l0))+24)) = e
	f = *I(p.Add(a, v(u(l0))+4))
	if f == e {
		goto a
	}
	g = f << 2
	if g == 0 {
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	base.MemoryFill(m, k, i(0), g)
a:
	*I(p.Add(a, v(u(l0))+44)) = 0
b:
	return
e:
	return
}
func Fn64530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var d, a, b, e, f, g, h i
	var k j
	_ = f
	d = m.G0
	a = d - 16
	m.G0 = a
	b = Fn64500(m, l0, l1, l2)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(b)), 0, 4))) = 11578456
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4))) = b
	*I(p.Add(c, v(u(a))+8)) = b
	f = Fn64531(m, b+400, 1024, a+12, a+8, l3)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	m.G0 = a + 16
	return b
a:
	return 0
b:
	h = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(b)), 0, 4))) = 11578324
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
	goto a
}
func Fn64647(m *base.Module, l0 int32) {
	var t u
	a := m.M
	var b, g, h, j, l, d, w, n, o, c, x, q, e, r, f, y i
	var z, s i
	_, _ = w, z
	if l0 == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto a
	}
	g = 0
	*I(p.Add(a, u(l0))) = g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if h == g {
		goto c
	}
	j = h
d:
	l = j + -1
	*I(p.Add(a, v(u(b))+4)) = l
	d = b + 16 + l*144
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8))) = 0
	Fn64568(m, d+8)
	a = m.M
	Fn64568(m, d+48)
	a = m.M
	w = Fn9556(m, d+104)
	a = m.M
	n = *I(p.Add(a, v(u(b))+4))
	if n != 0 {
		j = n
		goto d
	}
c:
	s = b + i(k[76])
	o = b + 73744
e:
	t++
	if t&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	q = 0
	e = c & 2147483647
	if e == 1 {
		goto f
	}
	r = c + -1
g:
	if e == 2147483647 {
		goto h
	}
	f = r
i:
	y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), base.Ui32(c), base.Ui32(f)))
	if c != y {
		goto e
	}
	if f != 0 {
		goto b
	}
	if x != 0 {
		goto j
	}
	if -1 < c {
		goto b
	}
j:
	z = Fn9368(m, o, e)
	a = m.M
b:
	Fn9058(m, b)
	a = m.M
a:
	return
f:
	r = q
	goto g
h:
	f = q
	goto i
}
func Fn64706(m *base.Module) {
	a := m.M
	var c, d, e i
	_ = d
	c = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 23987992, 4))) = 11579480
	*J(p.Add(a, base.MemoryEA(m, 0, 23988036, 8))) = 0
	*I(p.Add(a, k[77])) = 23988036
	*B(p.Add(a, k[78])) = b(c)
	d = Fn9255(m, 27839, c, 1024)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn65369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, f, g, h, c, j, o, k, l, n, e i
	if u(l3) <= u(l2) {
		e = -101
		goto a
	}
	d = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == d {
		e = d
		goto a
	}
	h = g
	c = f
d:
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	if u(l1) < u(j) {
		goto b
	}
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+2)), 0, 2))))
	if u(o) < u(l1) {
		goto b
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+(l1-j))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(k)
	l = 0
	return base.B2i32(l1 == l) | base.B2i32(k != l)
a:
	return e
c:
	e = d
	goto a
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	if n != 0 {
		h = n
		c = c + 8
		goto d
	}
	goto c
	goto c
}
func Fn65541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, r, e, s, c, f i
	var g, h, d, b, t, k, l, n, o j
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	e = m.T0[r].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		return
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	if e == 0 {
		n = g
		o = h
	} else {
		c = l1
		d = g
		b = h
		for {
			t = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
			k = (d+b&63)*t + b<<8 ^ b
			l = d + 3
			f = c + 1
			if u(f) < u(l1+e) {
				c = f
				d = l
				b = k
				continue
			}
			break
			break
		}
		n = l
		o = k
	}
	*J(p.Add(a, u(l3))) = o
	*J(p.Add(a, u(l4))) = n
	return
}
func Fn65730(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, c, y, e, z, k, l, n, f, A, g, o, d, q, h, r i
	var s, C, t, w j
	x = m.G0
	c = x - 16
	m.G0 = c
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(y)
	e = Fn65743(m, l0+4, l1, l2, c+7)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	k = l1 + e
	l = l2 - e
	n = c + 8
	f = 0
	A = m.G0
	g = A - 16
	if l == f {
		h = f
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	d = base.I32_ctz(o ^ -1)
	if u(l) <= u(d) {
		h = f
		goto a
	}
	q = d + 1
	s = base.I64_extend_i32_u(i(u(o) >> (uint(q) % 32)))
	if d != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = s
	r = 1
d:
	t = *J(p.Add(a, v(u(c))+8))
	w = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = j(v(t)>>(uint(w)%64)) ^ (0 - t&w)
	m.G0 = c + 16
	return r + e
b:
	return 0
a:
	r = h
	goto d
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = 0
	if d == 0 {
		goto e
	}
	base.MemoryCopy(m, g+8, k+1, d)
e:
	C = *J(p.Add(a, v(u(g))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = C<<(uint(base.I64_extend_i32_u(i(u(d+8)>>4)-d+7))%64) | s
	h = q
	goto a
}
func Fn65775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var O, d, e, P, b, s, t, w, x, f, Q, g, R, y, z, S i
	var c, h, o, A, T, U, B, C, q, V, D, E, F, G, r, H i
	var W, X i
	var l, K, L, N, n, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai j
	var aj, ak j
	O = m.G0
	d = O - 48
	m.G0 = d
	l = base.I64_extend_i32_u(l4)
	if l5 != 0 {
		goto b
	}
	e = 0
c:
	P = m.G0
	b = P - 64
	m.G0 = b
	K = -1
	if l != K {
		goto d
	}
	if e == 0 {
		n = K
		goto e
	}
d:
	if e != 0 {
		goto f
	}
	L = 0
g:
	if l == -1 {
		goto h
	}
	N = 0
i:
	n = l + base.I64_extend_i32_u(e) + N
e:
	s = base.B2i32(v(n) < 262145) + base.B2i32(v(n) < 131073) + base.B2i32(v(n) < 16385)
	if l7 != 0 {
		goto j
	}
	x = 3
k:
	f = s*644 + x*28
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[79]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = Q
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(f+i(k[80]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(f+i(k[81]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 14723296, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aa
l:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = S
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = af
	ag = *J(p.Add(a, v(u(b))+32))
	*J(p.Add(a, u(b))) = ag
	Fn65754(m, d+8, b, l, e, 0, 0)
	a = m.M
	m.G0 = b + 64
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8))) = 0
	c = l0 + 372
	h = d + 8
	if l7 != 0 {
		goto m
	}
	o = 3
n:
	base.MemoryFill(m, c, i(0), i(180))
	A = d + 32
	T = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+400)), 0, 4))) = T
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+392)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+384)), 0, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aj
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d+44)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+412)), 0, 4))) = U
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = ak
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = o
	B = *I(p.Add(a, u(A)))
	if 4294967292 < u(B+-6) {
		goto o
	}
	C = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4))) = C
	if 6 < u(B) {
		goto p
	}
	*I(p.Add(a, v(u(c))+128)) = 2
	r = C
a:
	*I(p.Add(a, v(u(c))+136)) = 131072
	*I(p.Add(a, v(u(c))+84)) = r
	if o < 10 {
		goto q
	}
	H = 1
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 4))) = H
	W = Fn65774(m, l0, l1, l2, l3, l4, l5, l6, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto s
	}
	m.G0 = d + 48
	return W
b:
	e = l6
	goto c
f:
	L = 500
	goto g
h:
	N = L
	goto i
t:
	g = s * 644
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(g+i(k[80]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = ab
	R = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[79]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = R
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(g+i(k[81]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 14723296, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = ad
	y = -131072
	if u(y) < u(l7) {
		goto u
	}
	z = y
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = 0 - z
	goto l
j:
	if l7 < 0 {
		goto t
	}
	t = 22
	if u(l7) < u(t) {
		goto w
	}
	w = t
x:
	x = w
	goto k
w:
	w = l7
	goto x
u:
	z = l7
	goto v
m:
	o = l7
	goto n
p:
	E = *I(p.Add(a, u(h)))
	if 16 < u(E) {
		goto y
	}
	F = 2
z:
	*I(p.Add(a, v(u(c))+128)) = F
	if 26 < u(E) {
		goto A
	}
	G = 2
B:
	r = G
	goto a
o:
	q = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = q
	V = *I(p.Add(a, u(h)))
	if 14 < u(V) {
		goto C
	}
	D = q
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4))) = D
	r = q
	goto a
C:
	D = 1
	goto D
y:
	F = 1
	goto z
A:
	G = 1
	goto B
q:
	H = 2
	goto r
s:
	return 0
}
func Fn65969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, g, o, q, h, k, l j
	var b, c, d, n i
	e = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 4096, 4))))
	f = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 4096, 4))))
	b = l0
	c = l1
	g = 0
	d = 1
	for {
		o = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))))
		q = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))))
		h = o*e - q*f
		k = h >> 63
		l = h ^ k - k + g
		n = 4
		if i(u(d)>>(uint(l3)%32)) == 0 {
			b = b + n
			c = c + n
			g = l
			d = d + 1
			continue
		}
		break
		break
	}
	return base.B2i32(v(j(v(f*base.I64_extend_i32_s(l2+14)*e)>>4)) <= v(l))
}
func Fn66015(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var h, e, a, f, g, k i
	var c j
	h = m.G0
	e = h - 16
	c = *J(p.Add(d, base.MemoryEA(m, v(u(l1)), 0, 8)))
	a = i(u((64-base.I32_wrap_i64(base.I64_clz(c)))*575) >> 12)
	f = a + 1
	g = -1
	k = base.I32_wrap_i64(c<<(uint(base.I64_extend_i32_u(f))%64)) | i(j(g<<(uint(a)%32))^j(g))
	*B(p.Add(d, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(k)
	if v(c) < 128 {
	} else {
		*J(p.Add(d, base.MemoryEA(m, v(u(e)), 8, 8))) = j(v(c) >> (uint(base.I64_extend_i32_u(i(u(a+8)>>4)-a+7)) % 64))
		if a == 0 {
		} else {
			base.MemoryCopy(m, l0+1, e+8, a)
		}
	}
	return f
}
func Fn66139(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, b, o, q, c, r, e, d, f, g, s, h, j, k, t i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	n = i(*H(p.Add(a, v(u(l1))+22)))
	b = l + l1 + n<<3
	o = *I(p.Add(a, v(u(l1))+16))
	q = base.I32_div_s(l2-(o+l1), i(12))
	c = q + 1
	r = i(*H(p.Add(a, v(u(l1))+20)))
	e = (r + 8) & 131064
	if c == 0 {
		k = e
	} else {
		d = b
		f = c
		g = e
		for {
			s = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
			h = g + s
			j = f + -1
			if j != 0 {
				d = d + 1
				f = j
				g = h
				continue
			}
			break
			break
		}
		k = h
	}
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = t
	*I(p.Add(a, u(l0))) = b + k
	return
}
func Fn66228(m *base.Module) {
	a := m.M
	var b, c, d, e, f, g, h, k, l i
	var n j
	b = m.G0
	c = base.AtomicLoad32_8u(m, i(0), i(23988328))
	if c&1 != 0 {
		goto b
	}
	d = Fn8947(m, 23988328)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 23988312, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 23988320, 4))) = f
	Fn66282(m, 28842, 23988312)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	Fn8949(m, 23988328)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	h = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 23988328)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	goto a
}
func Fn66253(m *base.Module, l0 int32) int32 {
	b := m.M
	var t, d, c, w, x, a, y, h, z, k, A, l, C, n i
	var e, f, D, E, F, g, o, q, r, s j
	t = m.G0
	d = t - 16
	m.G0 = d
	e = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	c = *I(p.Add(b, u(l0)))
	if c != 0 {
		goto c
	}
	w = Fn25781(m, d+15, e)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	n = w
e:
	m.G0 = d + 16
	return n
c:
	f = base.I64_extend_i32_u(i(14735408))
	a = base.I32_wrap_i64(e)
	if u(a) < 9 {
		goto f
	}
	if u(a) < 1025 {
		goto g
	}
	D = Fn66367(m, f, c, a)
	b = m.M
	r = D
h:
	s = (r + e&4294967295) * 3432918353
	n = base.I32_wrap_i64(j(v(s)>>32) ^ s)
	goto e
d:
	return 0
b:
	r = q
	goto h
a:
	o = (g + f) * 3432918353
	q = j(v(o)>>32) ^ o
	goto b
f:
	if u(a) < 4 {
		goto i
	}
	E = j(*U(p.Add(b, base.MemoryEA(m, v(u(c+a+-4)), 0, 4))))
	F = j(*U(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4))))
	g = E<<(uint(base.I64_extend_i32_u(a<<3+-32))%64) | F
	goto a
g:
	y = Fn66368(m, c, a)
	b = m.M
	g = base.I64_extend_i32_u(y)
	goto a
i:
	if a == 0 {
		q = f
		goto b
	}
	h = i(u(a) >> 1)
	z = i(*B(p.Add(b, base.MemoryEA(m, v(u(c+h)), 0, 1))))
	k = 3
	A = i(*B(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 1))))
	l = a + -1
	C = i(*B(p.Add(b, base.MemoryEA(m, v(u(c+l)), 0, 1))))
	g = base.I64_extend_i32_u(i(j(i(j(z<<(uint(h<<(uint(k)%32))%32))|j(A))) | j(C<<(uint(l<<(uint(k)%32))%32))))
	goto a
}
func Fn66299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, F, b, l, n, o, q, c, e, r, s, f, t, w, x, d i
	var G, y, z, g, h, A, H, C, D, J, K, E i
	_ = G
	k = 0
	F = m.G0
	b = F - 16
	m.G0 = b
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	n = l & 255
	if l < k {
		goto b
	}
	C = l1 + 1
	D = n
c:
	J = Fn66132(m, l2, C, D, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	E = J
e:
	m.G0 = b + 16
	return E
b:
	o = b + 8
	q = n
	c = l1 + 2
	e = 7
f:
	r = -1
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+r)), 0, 1))))
	f = i(j((s&255+r)<<(uint(e)%32)) + j(q))
	if 0 <= s {
		g = f
		h = c
		goto a
	}
	t = e + 7
	if t != 28 {
		q = f
		c = c + 1
		e = t
		goto f
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if u(w) <= 7 {
		goto g
	}
	x = 0
	g = x
	h = x
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = g
	*I(p.Add(a, u(o))) = h
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if A == 0 {
		E = k
		goto e
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	C = A
	D = H
	goto c
g:
	d = f + w<<28 + -268435456
	G = base.B2i32(2147483631 < u(d))
	if 2147483631 < u(d) {
		goto h
	}
	y = d
i:
	if 2147483631 < u(d) {
		goto j
	}
	z = l1 + 5
k:
	g = y
	h = z
	goto a
h:
	y = 0
	goto i
j:
	z = 0
	goto k
d:
	return 0
}
func Fn66363(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, j, k, b, c, l, d, n, e, o, f, g, q, r, s i
	_ = r
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(23988364), 4)))))
	if h == 221 {
		goto b
	}
	Fn66364(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 79, 1))))
	if b < 0 {
		goto c
	}
	c = b
d:
	if c == 0 {
		goto e
	}
	l = *I(p.Add(a, v(u(l1))+68))
	if b < 0 {
		goto f
	}
	d = l1 + 68
g:
	f = d
	g = c
h:
	q = *I(p.Add(a, base.MemoryEA(m, 0, 9720776, 4)))
	r = Fn9405(m, f, g, 1, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
i:
	return
a:
	return
e:
	n = *I(p.Add(a, v(u(l1))+52))
	e = n + -1
	if e == 0 {
		goto i
	}
	o = *I(p.Add(a, v(u(l1))+48))
	f = o
	g = e
	goto h
c:
	c = k
	goto d
f:
	d = l
	goto g
}
func Fn66364(m *base.Module) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_ = g
	b = 0
	c = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(23988364), 4))), base.Ui32(b), base.Ui32(i(1707250555))))
	if c == b {
		goto b
	}
	d = Fn66507(m, 23988364, 3, 14735232, 1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
b:
	f = *I(p.Add(a, base.MemoryEA(m, 0, 9720776, 4)))
	g = Fn9405(m, 14735280, 87, 1, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, i(0), i(23988364), 4))), base.Ui32(i(221))))
	if j == 94570706 {
	}
c:
	return
a:
	return
}
func Fn66439(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var j, a, e, d, f, k, g, h, l, n, o, q, r, s i
	_, _ = o, r
	j = m.G0
	a = j - 128
	m.G0 = a
	e = a + 16
	d = Fn9253(m, l1)
	c = m.M
	f = Fn9478(m, d)
	c = m.M
	if u(f) < 100 {
		goto b
	}
	base.MemoryCopy(m, e, d, i(99))
	k = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a+115)), 0, 1))) = b(k)
	h = 68
c:
	if h == 0 {
		goto d
	}
	l = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 1))) = b(l)
e:
	*I(p.Add(c, u(a))) = l1
	o = Fn9423(m, a+16, 100, 494519, a)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
f:
	r = Fn9646(m, l0, a+16)
	c = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = a + 128
	return
d:
	n = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 1))))
	if n != 0 {
		goto f
	}
	goto e
g:
	h = 0
	goto c
b:
	g = f + 1
	if g == 0 {
		goto h
	}
	base.MemoryCopy(m, e, d, g)
h:
	goto g
a:
	return
}
