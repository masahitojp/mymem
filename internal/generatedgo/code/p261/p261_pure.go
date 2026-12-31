package p261

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p260"
	"sync/atomic"
	p "unsafe"
)

func Fn365(m *base.Module, l0 int32, l1 int64) int64 {
	a := m.M
	var e, g, f, h, k, l, d j
	var n, b, o, c, q, r, s, t, w, x, y, z, A, B, C i
	_, _ = w, B
	e = 0
	n = m.G0
	b = n - 80
	m.G0 = b
	if l0 == 0 {
		d = e
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if o != 0 {
		d = e
		goto a
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1984, 8)))
	*J(p.Add(a, v(u(l0))+1984)) = g | l1
	c = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = -4294967288
	*I(p.Add(a, v(u(c))+8)) = l0 + 1984
	*I(p.Add(a, v(u(c))+4)) = 2
	*I(p.Add(a, u(c))) = 125390
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = f
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = q
	h = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = k
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2332, 4)))
	s = *I(p.Add(a, v(u(l0))+2324))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 72, 4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, r, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2336, 4)))
	z = *I(p.Add(a, v(u(l0))+2328))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 72, 4)))
	B = m.T0[A].(func(*base.Module, i, i) i)(m, y, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	l = *J(p.Add(a, v(u(l0))+1984))
	d = l
a:
	m.G0 = b + 80
	return d
b:
	return 0
}
func Fn407(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, o, q, r, s, g, h, d, t, w, x, y, b, e, z, A i
	var C, j, D, E, k, F, G, l, H, n, c i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if f != 0 {
		goto d
	}
	g = 1
	h = 0
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if d == 0 {
		b = g
		e = h
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if t != 0 {
		goto c
	}
	w = Fn437(m, d, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1768, 4)))
	b = w
	e = y
f:
	if b < 1 {
		c = b
		goto a
	}
	if e == 0 {
		c = b
		goto a
	}
	z = i(*B(p.Add(a, u(l0))))
	if z&64 == 0 {
		c = b
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	j = base.I32_div_s(A-C, i(20))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if u(D) <= u(j) {
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+24))
	k = E + j<<2
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn3734(m, F, 528562, 463)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	l = Fn3747(m, l1, 528562, 464)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*I(p.Add(a, u(k))) = l
	if l != 0 {
		goto g
	}
	n = 0
h:
	c = n
a:
	return base.B2i32(0 < c)
d:
	o = Fn435(m, f, l1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *I(p.Add(a, v(u(l0))+12))
		s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 216, 4)))
		g = o
		h = s
		goto e
	}
b:
	return 0
c:
	c = 0
	goto a
g:
	n = b
	goto h
}
func Fn1955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, H, J, K, g, f, z, L, N, h, b, j, k, O, l, A i
	var P, c, n, o, q, Q, B, C, R, D, S, T, E, U, V, W i
	var X, Y, Z, aa, ab, ac, r, F, s, t, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, w, G, x, y, an, ao, d i
	e = 0
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	J = Fn1369(m, H, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		d = e
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+40))
	f = l0 + 44
	z = 6
	L = Fn1406(m, g)
	a = m.M
	if L == 0 {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = N
	b = 0
e:
	j = h
	k = h<<5 + -1
f:
	if j < 1 {
		goto g
	}
	O = *I(p.Add(a, u(g)))
	l = j + -1
	A = O + l<<2
	P = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if P == 0 {
		j = l
		k = k + -32
		goto f
	}
	c = b
	n = 31
	o = k
	q = -2147483648
h:
	if n < 0 {
		h = l
		b = c
		goto e
	}
	Q = *I(p.Add(a, u(A)))
	if Q&q == 0 {
		B = c
		goto i
	}
	if z <= c {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f+c<<2)), 0, 4))) = o
j:
	B = c + 1
i:
	C = -1
	c = B
	n = n + C
	o = o + C
	q = i(u(q) >> 1)
	goto h
b:
	return d
a:
	return 0
k:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	W = Fn1939(m, V, l2, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		d = e
		goto b
	}
	Y = *I(p.Add(a, v(u(l0))+68))
	Z = *I(p.Add(a, v(u(l0))+44))
	aa = base.I32_div_s(Z+31, i(32))
	ab = Fn1370(m, Y, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		d = e
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+68))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	s = F
	t = F << 2
l:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if ad <= s {
		goto m
	}
	ae = *I(p.Add(a, u(r)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae+t)), 0, 4))) = 0
	s = s + 1
	t = t + 4
	goto l
n:
	Fn2571(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn2573(m, 526315, 110, 367500)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	E = 0
	Fn2574(m, 16, 131, E, E)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return 0
d:
	switch D + -4 {
	case 0, 2:
		goto k
	default:
		goto n
	}
c:
	D = 0
	goto d
g:
	if b < 1 {
		goto o
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if 661 < R {
		goto c
	}
o:
	if z <= b {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f+b<<2)), 0, 4))) = -1
p:
	D = b + 1
	goto d
m:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	ag = Fn1939(m, af, l3, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		d = e
		goto b
	}
	ai = *I(p.Add(a, v(u(l0))+72))
	aj = *I(p.Add(a, v(u(l0))+44))
	ak = base.I32_div_s(aj+31, i(32))
	al = Fn1370(m, ai, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		d = e
		goto b
	}
	w = *I(p.Add(a, v(u(l0))+72))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	x = G
	y = G << 2
q:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if !(an <= x) {
		ao = *I(p.Add(a, u(w)))
		*I(p.Add(a, base.MemoryEA(m, v(u(ao+y)), 0, 4))) = 0
		x = x + 1
		y = y + 4
		goto q
	}
r:
	d = 1
	goto b
	goto r
}
func Fn2089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, d, k, l, n, e, o, q, r, f, g, h, c, s, t, j i
	var w, x, y, z, A, C, D, E, F i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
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
	Fn2573(m, 523090, 29, 144947)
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
	Fn2573(m, 523090, 33, 144947)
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
	z = Fn2132(m, l0, l1, l2, l3, l4)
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
	C = Fn2086(m, l0, l1, l2, l3, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return C
}
func Fn2260(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, h, j, k, l, n, o, q, r, e, s, t, w, x i
	var y, z, A, B, C, D, d, E, b i
	c = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	switch f {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	default:
		b = c
	}
b:
	return b
f:
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, v(u(l0))+68))
	z = *I(p.Add(a, v(u(l0))+4))
	A = Fn2253(m, x, l0+9, y, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		b = c
		goto b
	}
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 530096, 47, 374213)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 16, 166, d, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	b = d
	goto b
d:
	t = *I(p.Add(a, v(u(l0))+68))
	Fn2245(m, l0+9, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 1
e:
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, v(u(l0))+68))
	l = *I(p.Add(a, v(u(l0))+4))
	n = Fn2190(m, j, l0+9, k, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		b = c
		goto b
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 530096, 37, 374213)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 16, 166, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
c:
	g = *I(p.Add(a, v(u(l0))+68))
	Fn2193(m, l0+9, g)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return 1
	}
a:
	return 0
}
func Fn3235(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, l, n, o, q, r, e, s, t, w, x, d, f, g, y i
	var z, h, j, A, B, b i
	if l0 == l1 {
		return 1
	}
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	if l1 == 0 {
		b = c
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if k != 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if l == 0 {
		goto d
	}
c:
	n = Fn2967(m, l0, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		goto e
	}
	q = Fn2967(m, l1, 2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		e = 6
		goto f
	}
e:
	e = 7
f:
	s = Fn3234(m, l0, l1, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	return s
a:
	return b
d:
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, u(l1)))
	if w == x {
		goto g
	}
	return -1
b:
	return 0
g:
	d = *I(p.Add(a, v(u(l0))+8))
	if d == 0 {
		b = -2
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	if f == 0 {
		h = d
		goto h
	}
	g = m.T0[f].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if g < 1 {
		b = g
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+8))
	h = z
h:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	if j == 0 {
		b = -2
		goto a
	}
	A = m.T0[j].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	b = A
	goto a
}
func Fn5008(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g, h, j, k, l, n, o, c, q, r, s, t i
	var w, x i
	_, _, _, _, _, _ = f, j, l, q, s, w
	d = m.G0
	b = d - 64
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if e != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 9359917
	*I(p.Add(a, u(b))) = l2
	f = Fn1302(m, l0, 9325753, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = Fn5323(m, l0, h, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn1278(m, l0, 9359890)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	m.G0 = b + 64
	return
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = o
	c = 9359917
	*I(p.Add(a, v(u(b))+20)) = c
	*I(p.Add(a, v(u(b))+28)) = c
	*I(p.Add(a, v(u(b))+16)) = l2
	*I(p.Add(a, v(u(b))+24)) = l2 + 2
	q = Fn1302(m, l0, 172451, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn4272(m, l0, b+44, 0, 8520479)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn1278(m, l0, 9359890)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto c
	}
a:
	return
}
func Fn5525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, f, n, o, q, g, r, b, s, h, c, t, w, x, d i
	var e, y, z, A, B, C, D, j i
	if l0 != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 525528, 355, 156783)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 11, 786690, f, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Fn4796(m, o, 1468)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l1 != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+40)) = 0
e:
	j = 1
f:
	return j
a:
	return 0
d:
	g = Fn4780(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+40)) = g
	if g == 0 {
		return 0
	}
	b = 0
g:
	if l1 != 0 {
		goto h
	}
	h = -1
i:
	if h <= b {
		goto j
	}
	c = 0
	if l1 == c {
		d = c
		goto b
	}
	if b < 0 {
		d = c
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if t <= b {
		d = 0
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+b<<2)), 0, 4)))
	d = x
b:
	e = Fn4166(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		j = c
		goto f
	}
	z = *I(p.Add(a, v(u(l0))+40))
	A = Fn4792(m, z, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		b = b + 1
		goto g
	}
	Fn1109(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
j:
	D = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = D | 128
	goto e
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = s
	goto i
}
func Fn5832(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, d, r, y, b, z, k, A, s, C, D, E, l, e, t, F i
	var f, G, H, w, n, g, x, J, h, K, L, N, c, O, P, o i
	var Q, q i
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
	k = 195
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 408, 1))))
	s = 5
	if A&s != s {
		c = k
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if C != 16 {
		c = k
		goto b
	}
	D = Fn3861(m, b, l0+108, 16)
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
	G = Fn3848(m, f, 16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto f
	}
	c = 201
b:
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2573(m, 521775, c, 132946)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 57, 104, o, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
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
	J = Fn9471(m, 293991, x)
	a = m.M
	if J != 0 {
		goto n
	}
	h = g
h:
	if h == 0 {
		q = w
		goto g
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	L = Fn3848(m, h, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		q = w
		goto g
	}
	c = 206
	goto b
l:
	e = e + 20
	goto k
n:
	g = g + 20
	goto m
}
func Fn6031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, f, aD, c, r, s, t, g, h, k, ac, ad, aE, ae, aF, d i
	var aG, af, F, G, H, l, K, w, x, ag, aH, ah, aI, aJ, aK, aL i
	var aM, ai, aN, aj, aO, L, N, O, P, n, Q, y, z, ak, aP, al i
	var aQ, aR, aS, aT, aU, am, aV, aW, an, R, ao, ap, aq, aX, ar, aY i
	var e, aZ, as, S, T, U, o, V, A, C, at, a0, au, a1, a2, a3 i
	var a4, a5, av, a6, aw, a7, W, X, Y, Z, q, aa, D, E, ax, a8 i
	var ay, a9, ba, bb, bc, bd, az, be, bf, aA, ab, aB, bg i
	var bh, bi, bj, bk j
	aC = m.G0
	f = aC - 16
	m.G0 = f
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = aD
	c = l0 + 32
	r = l0 + 384
	s = l0 + 256
	t = l0 + 128
	g = l1
	h = l2
	k = l3
	for {
		if u(k) < 1073741824 {
			break
		}
		ac = 1073741824
		ad = f + 12
		aE = i(*B(p.Add(a, v(u(l0))+80)))
		ae = 1
		aF = m.G0
		d = aF - 16
		m.G0 = d
		aG = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
		af = aG & 7
		if i(u(aE)>>(uint(ae)%32))&ae != 0 {
			N = h
			O = g
			P = ac
			n = af
			for {
				if P == 0 {
					ao = n
					break
				}
				if n != 0 {
				} else {
					bi = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = bi
					Q = 8
					Fn3608(m, d+Q, t, s, r)
					a = m.M
					y = *I(p.Add(a, v(u(d))+12))
					*B(p.Add(a, v(u(c))+4)) = b(y)
					z = *I(p.Add(a, v(u(d))+8))
					*B(p.Add(a, u(c))) = b(z)
					ak = 24
					aP = i(u(y) >> (uint(ak) % 32))
					*B(p.Add(a, v(u(c))+7)) = b(aP)
					al = 16
					aQ = i(u(y) >> (uint(al) % 32))
					*B(p.Add(a, v(u(c))+6)) = b(aQ)
					aR = i(u(y) >> (uint(Q) % 32))
					*B(p.Add(a, v(u(c))+5)) = b(aR)
					aS = i(u(z) >> (uint(ak) % 32))
					*B(p.Add(a, v(u(c))+3)) = b(aS)
					aT = i(u(z) >> (uint(al) % 32))
					*B(p.Add(a, v(u(c))+2)) = b(aT)
					aU = i(u(z) >> (uint(Q) % 32))
					*B(p.Add(a, v(u(c))+1)) = b(aU)
				}
				am = c + n
				aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
				aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
				an = aV ^ aW
				*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(an)
				*B(p.Add(a, u(am))) = b(an)
				R = 1
				N = N + R
				O = O + R
				P = P + -1
				n = (n + R) & 7
				continue
				break
			}
		} else {
			F = h
			G = g
			H = ac
			l = af
			for {
				if H == 0 {
					ao = l
					break
				}
				if l != 0 {
				} else {
					bh = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = bh
					K = 8
					Fn3608(m, d+K, t, s, r)
					a = m.M
					w = *I(p.Add(a, v(u(d))+12))
					*B(p.Add(a, v(u(c))+4)) = b(w)
					x = *I(p.Add(a, v(u(d))+8))
					*B(p.Add(a, u(c))) = b(x)
					ag = 24
					aH = i(u(w) >> (uint(ag) % 32))
					*B(p.Add(a, v(u(c))+7)) = b(aH)
					ah = 16
					aI = i(u(w) >> (uint(ah) % 32))
					*B(p.Add(a, v(u(c))+6)) = b(aI)
					aJ = i(u(w) >> (uint(K) % 32))
					*B(p.Add(a, v(u(c))+5)) = b(aJ)
					aK = i(u(x) >> (uint(ag) % 32))
					*B(p.Add(a, v(u(c))+3)) = b(aK)
					aL = i(u(x) >> (uint(ah) % 32))
					*B(p.Add(a, v(u(c))+2)) = b(aL)
					aM = i(u(x) >> (uint(K) % 32))
					*B(p.Add(a, v(u(c))+1)) = b(aM)
				}
				ai = c + l
				aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
				aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
				*B(p.Add(a, u(ai))) = b(aj)
				aO = aN ^ aj
				*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(aO)
				L = 1
				F = F + L
				G = G + L
				H = H + -1
				l = (l + L) & 7
				continue
				break
			}
		}
		*I(p.Add(a, u(ad))) = ao
		m.G0 = d + 16
		ap = 1073741824
		g = g + ap
		h = h + ap
		k = k + -1073741824
		continue
		break
	}
	if k == 0 {
	} else {
		aq = f + 12
		aX = i(*B(p.Add(a, v(u(l0))+80)))
		ar = 1
		aY = m.G0
		e = aY - 16
		m.G0 = e
		aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
		as = aZ & 7
		if i(u(aX)>>(uint(ar)%32))&ar != 0 {
			X = h
			Y = g
			Z = k
			q = as
			for {
				if Z == 0 {
					aB = q
					break
				}
				if q != 0 {
				} else {
					bk = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = bk
					aa = 8
					Fn3608(m, e+aa, t, s, r)
					a = m.M
					D = *I(p.Add(a, v(u(e))+12))
					*B(p.Add(a, v(u(c))+4)) = b(D)
					E = *I(p.Add(a, v(u(e))+8))
					*B(p.Add(a, u(c))) = b(E)
					ax = 24
					a8 = i(u(D) >> (uint(ax) % 32))
					*B(p.Add(a, v(u(c))+7)) = b(a8)
					ay = 16
					a9 = i(u(D) >> (uint(ay) % 32))
					*B(p.Add(a, v(u(c))+6)) = b(a9)
					ba = i(u(D) >> (uint(aa) % 32))
					*B(p.Add(a, v(u(c))+5)) = b(ba)
					bb = i(u(E) >> (uint(ax) % 32))
					*B(p.Add(a, v(u(c))+3)) = b(bb)
					bc = i(u(E) >> (uint(ay) % 32))
					*B(p.Add(a, v(u(c))+2)) = b(bc)
					bd = i(u(E) >> (uint(aa) % 32))
					*B(p.Add(a, v(u(c))+1)) = b(bd)
				}
				az = c + q
				be = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
				bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
				aA = be ^ bf
				*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))) = b(aA)
				*B(p.Add(a, u(az))) = b(aA)
				ab = 1
				X = X + ab
				Y = Y + ab
				Z = Z + -1
				q = (q + ab) & 7
				continue
				break
			}
		} else {
			S = h
			T = g
			U = k
			o = as
			for {
				if U == 0 {
					aB = o
					break
				}
				if o != 0 {
				} else {
					bj = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = bj
					V = 8
					Fn3608(m, e+V, t, s, r)
					a = m.M
					A = *I(p.Add(a, v(u(e))+12))
					*B(p.Add(a, v(u(c))+4)) = b(A)
					C = *I(p.Add(a, v(u(e))+8))
					*B(p.Add(a, u(c))) = b(C)
					at = 24
					a0 = i(u(A) >> (uint(at) % 32))
					*B(p.Add(a, v(u(c))+7)) = b(a0)
					au = 16
					a1 = i(u(A) >> (uint(au) % 32))
					*B(p.Add(a, v(u(c))+6)) = b(a1)
					a2 = i(u(A) >> (uint(V) % 32))
					*B(p.Add(a, v(u(c))+5)) = b(a2)
					a3 = i(u(C) >> (uint(at) % 32))
					*B(p.Add(a, v(u(c))+3)) = b(a3)
					a4 = i(u(C) >> (uint(au) % 32))
					*B(p.Add(a, v(u(c))+2)) = b(a4)
					a5 = i(u(C) >> (uint(V) % 32))
					*B(p.Add(a, v(u(c))+1)) = b(a5)
				}
				av = c + o
				a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
				aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
				*B(p.Add(a, u(av))) = b(aw)
				a7 = a6 ^ aw
				*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(a7)
				W = 1
				S = S + W
				T = T + W
				U = U + -1
				o = (o + W) & 7
				continue
				break
			}
		}
		*I(p.Add(a, u(aq))) = aB
		m.G0 = e + 16
	}
	bg = *I(p.Add(a, v(u(f))+12))
	*I(p.Add(a, v(u(l0))+108)) = bg
	m.G0 = f + 16
	return 1
}
func Fn6176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, j, k, c, l, n, o, q, e, f, r, b, s, g i
	_ = o
	if l2 == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 4)))
	if d == 0 {
		e = l1
		f = l2
		goto b
	}
	h = l0 + 200
	j = h + d
	k = *I(p.Add(a, v(u(l0))+368))
	c = k - d
	if u(c) <= u(l2) {
		goto d
	}
	if l2 == 0 {
		goto e
	}
	base.MemoryCopy(m, j, l1, l2)
e:
	l = *I(p.Add(a, v(u(l0))+376))
	g = l + l2
c:
	*I(p.Add(a, v(u(l0))+376)) = g
a:
	return 1
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 4)))
	b = m.T0[r].(func(*base.Module, i, i, i) i)(m, l0, e, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	if b == 0 {
		goto a
	}
	if b == 0 {
		g = b
		goto c
	}
	base.MemoryCopy(m, l0+200, e+f-b, b)
	g = b
	goto c
d:
	if c == 0 {
		goto g
	}
	base.MemoryCopy(m, j, l1, c)
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i) i)(m, l0, h, k)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		*I(p.Add(a, v(u(l0))+376)) = 0
		e = l1 + c
		f = l2 - c
		goto b
	}
f:
	return 0
}
func Fn6363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, k, l, b, n i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1471, 429830)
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
	f = Fn6368(m, l0, l1, l2, 6, 757161, 2283, 2284, l5, l6, 2285, 2286)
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
	h = Fn6368(m, l0, l1, l2, 6, 757336, 2283, 2284, l5, l6, 2285, 2287)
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
	Fn2573(m, 520283, 1471, 429830)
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
func Fn6398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, k, l, b, n i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1490, 431417)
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
	f = Fn6368(m, l0, l1, l2, 6, 757161, 2283, 2297, l5, l6, 2285, 2286)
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
	h = Fn6368(m, l0, l1, l2, 6, 757336, 2283, 2298, l5, l6, 2285, 2287)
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
	Fn2573(m, 520283, 1490, 431417)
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
func Fn6676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, k, l, b, n i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1695, 431175)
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
	f = Fn6368(m, l0, l1, l2, 6, 757161, 2283, 2284, l5, l6, 2285, 2286)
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
	h = Fn6368(m, l0, l1, l2, 6, 757336, 2283, 2284, l5, l6, 2285, 2287)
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
	Fn2573(m, 520283, 1695, 431175)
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
func Fn6680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, k, l, b, n i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1696, 432762)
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
	f = Fn6368(m, l0, l1, l2, 6, 757161, 2283, 2297, l5, l6, 2285, 2286)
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
	h = Fn6368(m, l0, l1, l2, 6, 757336, 2283, 2298, l5, l6, 2285, 2287)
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
	Fn2573(m, 520283, 1696, 432762)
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
func Fn6716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, k, l, b, n i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1717, 431316)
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
	f = Fn6368(m, l0, l1, l2, 6, 757161, 2283, 2284, l5, l6, 2285, 2286)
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
	h = Fn6368(m, l0, l1, l2, 6, 757336, 2283, 2284, l5, l6, 2285, 2287)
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
	Fn2573(m, 520283, 1717, 431316)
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
func Fn6720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, j, k, l, b, n i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 520283, 1718, 432903)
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
	f = Fn6368(m, l0, l1, l2, 6, 757161, 2283, 2297, l5, l6, 2285, 2286)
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
	h = Fn6368(m, l0, l1, l2, 6, 757336, 2283, 2298, l5, l6, 2285, 2287)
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
	Fn2573(m, 520283, 1718, 432903)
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
func Fn7390(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, j, b, c, d, k, l, n, g, h, o i
	_ = o
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	f = *I(p.Add(a, u(l0)))
	if f == 0 {
		goto b
	}
	j = Fn9558(m, f)
	a = m.M
	if j != 0 {
		return 0
	}
b:
	b = 0
c:
	if b != 111 {
		goto d
	}
	c = 0
e:
	if c != 111 {
		goto f
	}
	d = 0
g:
	if d == 111 {
		g = 1
		goto h
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+242+d)), 0, 1))))
	if k == 0 {
		d = d + 1
		goto g
	}
a:
	g = 0
h:
	h = *I(p.Add(a, u(l0)))
	if h != 0 {
		o = Fn9562(m, h)
		a = m.M
	}
	return g
d:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+20+b)), 0, 1))))
	if n == 0 {
		b = b + 1
		goto c
	}
	goto a
f:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+131+c)), 0, 1))))
	if l == 0 {
		c = c + 1
		goto e
	}
	goto a
	goto a
}
func Fn8470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, z, f, d, g, h, j, A, q, r, s, l, b, t, w, B i
	var C, x, n, o, y, c i
	_ = C
	e = 0
	z = m.G0
	f = z - 16
	m.G0 = f
	if l4 == e {
		c = e
		goto a
	}
	if l2 == l3 {
		c = e
		goto a
	}
	d = l2
	g = 0
	h = 1
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	A = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17643488, 4)))
	if j == A {
		goto d
	}
	if j == -1 {
		goto e
	}
	r = j
f:
	*I(p.Add(a, k[0])) = r
d:
	s = -1
	if q != 0 {
		goto g
	}
	l = s
h:
	if l == 17643464 {
		goto i
	}
	b = l
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b
	if l1 != 0 {
		goto k
	}
	t = 17643892
l:
	w = Fn9295(m, 0, d, l3-d, t)
	a = m.M
	if b == 0 {
		goto b
	}
	B = 0
	C = *I(p.Add(a, k[0]))
	if b == B {
		goto b
	}
	if b == -1 {
		goto m
	}
	x = b
n:
	*I(p.Add(a, k[0])) = x
b:
	switch w + 2 {
	case 0, 1:
		c = g
		goto a
	case 2:
		n = 1
		goto o
	default:
	}
	n = w
o:
	o = n + g
	if u(l4) <= u(h) {
		c = o
		goto a
	}
	y = d + n
	if y != l3 {
		d = y
		g = o
		h = h + 1
		goto c
	}
	c = o
a:
	m.G0 = f + 16
	return c
e:
	r = 17643464
	goto f
g:
	l = q
	goto h
i:
	b = s
	goto j
k:
	t = l1
	goto l
m:
	x = 17643464
	goto n
}
func Fn8707(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, j, d, q, l, f, g, c, n, r, s, t, o, w, x, y i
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
	n = c + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 9698344
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = 9
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 1511576
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = s
	t = 60
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))) = b(t)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = 0
	o = c + 13
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	x = r&63 | w&61440 | 1344
	*H(p.Add(a, u(o))) = h(x)
	return n
d:
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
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
	*I(p.Add(a, v(u(l0))+v(k[1]))) = d
	f = l
	g = d
	goto c
a:
	return 0
}
func Fn8782(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, r, s, t, c, h, w, x, y, z, j, d, k, l, n, e i
	var f, A, C, o, q, D, E, F i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	m.T0[s].(func(*base.Module, i, i))(m, g, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+12))
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if base.I32_extend8_s(h) < -64 {
		goto d
	}
	if 64 <= u(h&255) {
		goto b
	}
c:
	return
a:
	return
e:
	Fn9185(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(d+1) <= u(k) {
		o = j
		q = d
		goto f
	}
	l = k << 1
	n = d + 993
	if u(n) < u(l) {
		goto g
	}
	e = n
h:
	*I(p.Add(a, v(u(l1))+8)) = e
	f = Fn9061(m, j, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = f
	if f == 0 {
		goto e
	}
	C = *I(p.Add(a, v(u(l1))+4))
	o = f
	q = C
f:
	D = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(o+q)), 0, 1))) = b(D)
	E = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = E + 1
	goto c
d:
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	goto b
g:
	e = l
	goto h
}
func Fn8827(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, g, j, k, d, e, q, r, l, n, o, s, t, w, x i
	var b, y, z, A, B, C, D, E, F i
	_ = s
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(c+6) <= u(g) {
		l = f
		n = c
		goto b
	}
	j = g << 1
	k = c + 998
	if u(k) < u(j) {
		goto c
	}
	d = k
d:
	*I(p.Add(a, v(u(l1))+8)) = d
	e = Fn9061(m, f, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = e
	if e == 0 {
		goto e
	}
	r = *I(p.Add(a, v(u(l1))+4))
	l = e
	n = r
b:
	o = l + n
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 1511102, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = t
	w = i(*H(p.Add(a, base.MemoryEA(m, 0, 1511106, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 2))) = h(w)
	x = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = x + 6
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	m.T0[z].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 2))))
	if B&192 == 64 {
		goto f
	}
	C = *I(p.Add(a, u(b)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	m.T0[D].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	return
e:
	Fn9185(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = j
	goto d
a:
	return
}
func Fn8834(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, d, h, k, l, e, f, r, s, n, o, q, t, w, x, c i
	var y, z, A, C, D, E, F, G i
	var K j
	_ = t
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(d+9) <= u(h) {
		n = g
		o = d
		goto b
	}
	k = h << 1
	l = d + 1001
	if u(l) < u(k) {
		goto c
	}
	e = l
d:
	*I(p.Add(a, v(u(l1))+8)) = e
	f = Fn9061(m, g, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = f
	if f == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l1))+4))
	n = f
	o = s
b:
	q = n + o
	t = 0
	K = *J(p.Add(a, base.MemoryEA(m, 0, 1514123, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = K
	w = i(*B(p.Add(a, base.MemoryEA(m, 0, 1514131, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 1))) = b(w)
	x = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = x + 9
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	m.T0[z].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if C&192 == 64 {
		goto f
	}
	D = *I(p.Add(a, u(c)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 4)))
	m.T0[E].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	return
e:
	Fn9185(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = k
	goto d
a:
	return
}
func Fn8836(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, g, h, k, d, e, q, r, l, n, o, s, t, w, b i
	var x, y, z, A, B, C, D, E i
	var F j
	_ = s
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(c+11) <= u(g) {
		l = f
		n = c
		goto b
	}
	h = g << 1
	k = c + 1003
	if u(k) < u(h) {
		goto c
	}
	d = k
d:
	*I(p.Add(a, v(u(l1))+8)) = d
	e = Fn9061(m, f, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = e
	if e == 0 {
		goto e
	}
	r = *I(p.Add(a, v(u(l1))+4))
	l = e
	n = r
b:
	o = l + n
	s = 0
	F = *J(p.Add(a, base.MemoryEA(m, 0, 1555354, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = F
	t = *I(p.Add(a, base.MemoryEA(m, 0, 1555361, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+7)), 0, 4))) = t
	w = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = w + 11
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	m.T0[y].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 2))))
	if A&192 == 64 {
		goto f
	}
	B = *I(p.Add(a, u(b)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 20, 4)))
	m.T0[C].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	return
e:
	Fn9185(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = h
	goto d
a:
	return
}
func Fn8883(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, d, h, j, k, e, f, q, r, l, n, o, s, t, w, x i
	var c, y, z, A, C, D, E, F, G i
	_ = s
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(d+5) <= u(h) {
		l = g
		n = d
		goto b
	}
	j = h << 1
	k = d + 997
	if u(k) < u(j) {
		goto c
	}
	e = k
d:
	*I(p.Add(a, v(u(l1))+8)) = e
	f = Fn9061(m, g, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = f
	if f == 0 {
		goto e
	}
	r = *I(p.Add(a, v(u(l1))+4))
	l = f
	n = r
b:
	o = l + n
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 1512738, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = t
	w = i(*B(p.Add(a, base.MemoryEA(m, 0, 1512742, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 1))) = b(w)
	x = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = x + 5
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	m.T0[z].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if C&192 == 64 {
		goto f
	}
	D = *I(p.Add(a, u(c)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 4)))
	m.T0[E].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	return
e:
	Fn9185(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = j
	goto d
a:
	return
}
func Fn8915(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, g, j, k, d, e, q, r, l, n, o, s, t, w, x i
	var b, y, z, A, B, C, D, E, F i
	_ = s
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(c+6) <= u(g) {
		l = f
		n = c
		goto b
	}
	j = g << 1
	k = c + 998
	if u(k) < u(j) {
		goto c
	}
	d = k
d:
	*I(p.Add(a, v(u(l1))+8)) = d
	e = Fn9061(m, f, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = e
	if e == 0 {
		goto e
	}
	r = *I(p.Add(a, v(u(l1))+4))
	l = e
	n = r
b:
	o = l + n
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 99096, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = t
	w = i(*H(p.Add(a, base.MemoryEA(m, 0, 99100, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 2))) = h(w)
	x = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = x + 6
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	m.T0[z].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 2))))
	if B&192 == 64 {
		goto f
	}
	C = *I(p.Add(a, u(b)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	m.T0[D].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	return
e:
	Fn9185(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = j
	goto d
a:
	return
}
func Fn9185(m *base.Module) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n i
	_, _ = e, l
	b = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+376)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	e = Fn9156(m, d, 6)
	a = m.M
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+376)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 108, 8))) = -1
	Fn9501(m, 17643176)
	a = m.M
	h = m.G1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+376)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	l = Fn9156(m, k, 6)
	a = m.M
	Fn9074(m, 127)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9765(m *base.Module, l0 int32, l1 int32) {
	var q u
	a := m.M
	var r, s, j, t, b, w, l, x, y, d, z, A, C, e, D, n i
	var E, F, G, f, H, o, J, K, c, L, N, O, g, h, P, Q i
	var R, S, T, V i
	_, _, _, _, _, _, _, _ = y, F, K, N, Q, S, T, V
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if r != 0 {
		goto b
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6321, 1))))
	if s != 0 {
		goto c
	}
	j = *I(p.Add(a, v(u(l1))+v(k[2])))
	if j == 30 {
		goto d
	}
	if j != 18 {
		goto b
	}
d:
	t = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = t + 1
	return
c:
	return
b:
	b = l1 + 3128
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if w&15 != 0 {
		goto e
	}
	l = 0
	x = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(l), base.Ui32(i(10))))
	if x == l {
		goto f
	}
e:
	y = Fn9547(m, b, 0)
	a = m.M
f:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6296, 4)))
	if d == 0 {
		goto g
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = 1053
a:
	V = Fn9550(m, b)
	a = m.M
	goto c
g:
	A = 1053
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4))), u(A))
	C = i(*B(p.Add(a, v(u(l1))+v(k[3]))))
	if C != 1 {
		goto a
	}
	e = l1 + 4408
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+i(k[4]))), 0, 1))))
	if D&15 != 0 {
		goto h
	}
	n = 0
	E = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if E == n {
		goto i
	}
h:
	F = Fn9547(m, e, 0)
	a = m.M
i:
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(4440), 4)))))
	if G == 0 {
		goto j
	}
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(4436), 4)))))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if H&15 != 0 {
		goto k
	}
	o = 0
	J = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(o), base.Ui32(i(10))))
	if J == o {
		goto l
	}
k:
	K = Fn9547(m, f, 0)
	a = m.M
l:
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(4440), 4)))))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if L != 0 {
		goto m
	}
	N = Fn9521(m, c, -1)
	a = m.M
n:
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(4436), 4)))))
	S = Fn9550(m, R)
	a = m.M
j:
	T = Fn9550(m, e)
	a = m.M
	goto a
m:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if O == 0 {
		goto o
	}
	g = c + 8
p:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	P = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(h), base.Ui32(h+1)))
	if h != P {
		goto p
	}
	Q = Fn9368(m, g, 2147483647)
	a = m.M
o:
	goto n
}
func Fn9943(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, o, q, h, r, s, t, w, x, y, z, j, A i
	var C, k, D, c, E, l, F, G, H, J, K, L, N, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	e = 1
	f = l0 + d>>(uint(e)%32) + 168
	g = *I(p.Add(a, v(u(l0))+176))
	if d&e == 0 {
		h = g
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+g)), 0, 4)))
	h = q
c:
	r = m.T0[h].(func(*base.Module, i) i)(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		t = 1
		*B(p.Add(a, v(u(l0))+106)) = b(t)
		return 0
	}
	w = m.G1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+384)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8964, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 72, 4)))
	if z != 3 {
		goto d
	}
	j = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(j)
	if j != 0 {
		n = 0
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+44))
	C = i(*B(p.Add(a, v(u(l0))+40)))
	if C != 1 {
		goto e
	}
	k = 0
	*I(p.Add(a, v(u(l0))+36)) = k
	*B(p.Add(a, v(u(l0))+40)) = b(k)
	D = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, D)
	a = m.M
e:
	c = 0
	*B(p.Add(a, v(u(l0))+40)) = b(c)
	*I(p.Add(a, v(u(l0))+36)) = c
	*I(p.Add(a, v(u(l0))+28)) = c
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = A
	return l0 + 24
a:
	return 0
b:
	return n
d:
	E = *I(p.Add(a, v(u(l0))+116))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 144, 4)))
	H = m.T0[G].(func(*base.Module, i, i) i)(m, l, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+116))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(N)
	n = H
	goto b
}
func Fn10033(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, n, o, q, r, s, e, t, f, d, c, w, g, x i
	var y, z, A, C, D, E, F, G, H, J, K, L, N, h, O i
	j = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))) = b(j)
	k = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 552, 4)))
	m.T0[l].(func(*base.Module, i))(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = i(*B(p.Add(a, v(u(l1))+106)))
	if o != 1 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	m.T0[r].(func(*base.Module, i, i))(m, l0, 1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
b:
	e = 0
	*B(p.Add(a, v(u(l1))+106)) = b(e)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if t == e {
		goto c
	}
	f = 0
	d = f
	c = f
d:
	w = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(w+d)), 0, 4)))
	x = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 536, 4)))
	z = m.T0[y].(func(*base.Module, i, i) i)(m, l1, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	m.T0[D].(func(*base.Module, i, i))(m, g, z)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 536, 4)))
	H = m.T0[G].(func(*base.Module, i, i) i)(m, l1, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = i(*B(p.Add(a, v(u(l1))+106)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 106, 1))))
	N = K | L
	*B(p.Add(a, v(u(l1))+106)) = b(N)
	h = c + 1
	O = *I(p.Add(a, v(u(l0))+8))
	if u(h) < u(O) {
		d = d + 4
		c = h
		goto d
	}
c:
	return
}
func Fn10623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var k, l, d, c, n, e i
	var f, g j
	k = l4
	l = l5
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = f
	d = 0
	*H(p.Add(a, v(u(l0))+16)) = h(d)
	*I(p.Add(a, v(u(l0))+12)) = l3
	*I(p.Add(a, v(u(l0))+8)) = 1
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = 9766920
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l6
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 4))) = d
	base.MemoryFill(m, l0+56, i(0), i(40))
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = c
	n = 1
	*B(p.Add(a, v(u(l0))+136)) = b(n)
	*J(p.Add(a, v(u(l0))+128)) = 0
	g = *J(p.Add(a, base.MemoryEA(m, 0, 9767312, 8)))
	*J(p.Add(a, v(u(l0))+120)) = g
	*J(p.Add(a, v(u(l0))+112)) = g
	*H(p.Add(a, v(u(l0))+108)) = h(c)
	*B(p.Add(a, v(u(l0))+107)) = b(l)
	*B(p.Add(a, v(u(l0))+106)) = b(k)
	*I(p.Add(a, v(u(l0))+100)) = c
	*I(p.Add(a, v(u(l0))+96)) = l2
	if l3 != 0 {
	} else {
		*I(p.Add(a, v(u(l0))+100)) = 1
	}
	e = 0
	*H(p.Add(a, v(u(l0))+104)) = h(e)
	*I(p.Add(a, v(u(l0))+48)) = e
	*I(p.Add(a, v(u(l0))+44)) = 9767320
	return l0
}
func Fn10650(m *base.Module, l0 int32, l1 int32) int32 {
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
	s = Fn27293(m, f, l1)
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
func Fn10654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, k, c, l, e, n, o, q, r, s, f, t, w, x, g, y i
	var z, A i
	var d j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 252, 4)))
	c = m.T0[k].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
		if e == 0 {
		} else {
			n = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1688, 1))))
			if n != 1 {
			} else {
				o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
				*I(p.Add(a, v(u(c))+100)) = o & -2
			}
		}
		q = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 109, 1))) = b(q)
		*I(p.Add(a, v(u(c))+24)) = l2
		d = 0
		*J(p.Add(a, v(u(c))+56)) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = d
		r = *I(p.Add(a, v(u(c))+28))
		if r != 0 {
		} else {
			s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
			f = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 220, 4)))
			if f == 0 {
			} else {
				t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
				*I(p.Add(a, v(u(c))+28)) = t
			}
		}
		w = *I(p.Add(a, v(u(c))+32))
		if w != 0 {
		} else {
			x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
			g = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 220, 4)))
			if g == 0 {
			} else {
				y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
				*I(p.Add(a, v(u(c))+32)) = y
			}
		}
		z = 0
		*B(p.Add(a, v(u(c))+107)) = b(z)
		A = *I(p.Add(a, v(u(c))+100))
		*I(p.Add(a, v(u(c))+100)) = A & 536873457
	}
	return c
}
func Fn10670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, e, o, q, d, f, F, r, s, G, g, t, w, l, x, y i
	var K, z, A, n, L, C, N i
	var D, E j
	c = l4
	e = l5
	o = 0
	if l2 != 0 {
		q = 14770904
	} else {
		q = o
	}
	d = 0
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = D
	*H(p.Add(a, v(u(l0))+16)) = h(d)
	*I(p.Add(a, v(u(l0))+12)) = q
	*I(p.Add(a, v(u(l0))+8)) = 1
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, u(l0))) = 9766920
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l3
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 4))) = d
	base.MemoryFill(m, l0+56, i(0), i(40))
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = f
	F = 1
	*B(p.Add(a, v(u(l0))+136)) = b(F)
	*J(p.Add(a, v(u(l0))+128)) = 0
	E = *J(p.Add(a, base.MemoryEA(m, 0, 9767312, 8)))
	*J(p.Add(a, v(u(l0))+120)) = E
	*J(p.Add(a, v(u(l0))+112)) = E
	*H(p.Add(a, v(u(l0))+108)) = h(f)
	*B(p.Add(a, v(u(l0))+107)) = b(d)
	*B(p.Add(a, v(u(l0))+106)) = b(d)
	*I(p.Add(a, v(u(l0))+100)) = f
	*I(p.Add(a, v(u(l0))+96)) = l1
	if l2 != 0 {
	} else {
		*I(p.Add(a, v(u(l0))+100)) = 1
	}
	r = 0
	*H(p.Add(a, v(u(l0))+104)) = h(r)
	*I(p.Add(a, v(u(l0))+48)) = r
	*I(p.Add(a, v(u(l0))+44)) = 9767320
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 146, 1))) = b(s)
	*B(p.Add(a, v(u(l0))+145)) = b(c)
	*B(p.Add(a, v(u(l0))+144)) = b(e)
	if e == s {
	} else {
		G = *I(p.Add(a, v(u(l0))+100))
		*I(p.Add(a, v(u(l0))+100)) = G | 32
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 147, 1))) = b(g)
	*I(p.Add(a, u(l0))) = 9767732
	t = l1 - base.B2i32(c != g) - base.B2i32(l1 != g)&(e^1)
	w = 65
	if u(t) < u(w) {
		l = t
	} else {
		l = w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l
	x = l - c
	y = 9
	K = base.I32_div_s(base.I32_extend16_s(x), y)
	z = base.I32_extend16_s(K)
	A = -9
	n = 2
	L = *I(p.Add(a, base.MemoryEA(m, v(u((z*A+x)<<(uint(n)%32)+i(k[5]))), 0, 4)))
	C = base.I32_div_u_s(c, y)
	N = *I(p.Add(a, base.MemoryEA(m, v(u((C*A+c)<<(uint(n)%32)+i(k[5]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4))) = L + (z+C)<<(uint(n)%32) + N
	return l0
}
func Fn10779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, s i
	var g, l, n, o, q d
	var h, e, t, w, x, y, z, A, C, k, f, E, F, G, H, J j
	var K, L j
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	if 7 < u(l2) {
		o = d(0)
		if base.F64_eq(g, o) != 0 {
			q = o
		} else {
			q = g
		}
		k = base.I64_reinterpret_f64(q)
		f = k>>63 ^ k
		*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 7, 1))) = b(f)
		E = j(v(f) >> 8)
		*B(p.Add(a, v(u(l1))+6)) = b(E)
		F = j(v(f) >> 48)
		*B(p.Add(a, v(u(l1))+1)) = b(F)
		G = j(v(f) >> 16)
		*B(p.Add(a, v(u(l1))+5)) = b(G)
		H = j(v(f) >> 40)
		*B(p.Add(a, v(u(l1))+2)) = b(H)
		J = j(v(f) >> 24)
		*B(p.Add(a, v(u(l1))+4)) = b(J)
		K = j(v(f) >> 32)
		*B(p.Add(a, v(u(l1))+3)) = b(K)
		L = j(v(f|(k^-1)&j(-9223372036854775807-1)) >> 56)
		*B(p.Add(a, u(l1))) = b(L)
	} else {
		l = d(0)
		if base.F64_eq(g, l) != 0 {
			n = l
		} else {
			n = g
		}
		h = base.I64_reinterpret_f64(n)
		e = h>>63 ^ h
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(e)
		t = j(v(e) >> 8)
		*B(p.Add(a, v(u(c))+14)) = b(t)
		w = j(v(e) >> 48)
		*B(p.Add(a, v(u(c))+9)) = b(w)
		x = j(v(e) >> 16)
		*B(p.Add(a, v(u(c))+13)) = b(x)
		y = j(v(e) >> 40)
		*B(p.Add(a, v(u(c))+10)) = b(y)
		z = j(v(e) >> 24)
		*B(p.Add(a, v(u(c))+12)) = b(z)
		A = j(v(e) >> 32)
		*B(p.Add(a, v(u(c))+11)) = b(A)
		C = j(v(e|(h^-1)&j(-9223372036854775807-1)) >> 56)
		*B(p.Add(a, v(u(c))+8)) = b(C)
		if l2 == 0 {
		} else {
			base.MemoryCopy(m, l1, c+8, l2)
		}
	}
	m.G0 = c + 16
	return 8
}
func Fn10874(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, j, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, C, d i
	e = m.G0
	b = e - 48
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
		goto d
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if f&g != 0 {
		goto a
	}
c:
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 412, 4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, l0, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		goto e
	}
	base.MemoryFill(m, b+8, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 1
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 64, 4)))
	A = m.T0[z].(func(*base.Module, i, i) i)(m, l1, b+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	d = A
f:
	m.G0 = b + 48
	return d
a:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	d = q
	goto f
d:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if h != 1 {
		goto g
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if j == 0 {
		goto c
	}
	goto a
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1690, 1))))
	if l != 1 {
		goto c
	}
	goto a
b:
	return 0
}
func Fn10897(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, c, z, k, A, C, D, E, F, G, J, K, L, N, O, d i
	var g, P, l, n, o, Q, R, q, r, S, s i
	var T, t, e, w, f, V, W, X, x, Y, Z, aa j
	y = m.G0
	c = y - 48
	m.G0 = c
	base.MemoryCopy(m, c+8, l1, i(40))
	z = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(z+384)), 0, 4)))
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 6328, 1))) = b(A)
	C = *I(p.Add(a, v(u(k))+1764))
	D = Fn28349(m, C, c+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if D != 0 {
		s = 7
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	G = *I(p.Add(a, v(u(c))+20))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	K = *I(p.Add(a, v(u(c))+8))
	L = *I(p.Add(a, v(u(c))+12))
	N = *I(p.Add(a, v(u(c))+16))
	T = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))))
	t = base.I64_extend_i32_u(F<<6|G<<12|J)<<24 | base.I64_extend_i32_u((K*13+L)<<5|N)<<41 + T
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	if O != 0 {
		goto e
	}
	e = t
f:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	w = 24
	f = e >> (uint(w) % 64)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))) = b(f)
	V = j(v(f) >> 8)
	*B(p.Add(a, v(u(d))+3)) = b(V)
	W = j(v(f) >> 16)
	*B(p.Add(a, v(u(d))+2)) = b(W)
	X = j(v(f) >> (uint(w) % 64))
	*B(p.Add(a, v(u(d))+1)) = b(X)
	P = base.I32_wrap_i64(j(v(f)>>32)) ^ 128
	*B(p.Add(a, u(d))) = b(P)
	if 6 < u(g) {
		goto a
	}
	l = i(1) << (uint(g) % 32)
	if l&6 != 0 {
		goto g
	}
	if l&24 != 0 {
		goto h
	}
	if i(1)<<(uint(g)%32)&96 == 0 {
		goto a
	}
	x = base.I64_rem_s(e, j(16777216))
	Y = j(v(x) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))) = b(Y)
	n = base.I32_wrap_i64(x)
	o = 8
	Q = n<<(uint(o)%32) | i(u(n&65280)>>(uint(o)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 2))) = h(Q)
b:
	s = 0
d:
	m.G0 = c + 48
	return s
c:
	return 0
e:
	e = 0 - t
	goto f
a:
	goto b
h:
	aa = base.I64_rem_s(e, j(16777216))
	q = base.I32_div_s(base.I32_wrap_i64(aa), i(100))
	r = 8
	S = q<<(uint(r)%32) | i(u(q&65280)>>(uint(r)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 2))) = h(S)
	goto a
g:
	Z = base.I64_rem_s(e, j(16777216))
	R = base.I32_div_s(base.I32_wrap_i64(Z), i(10000))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))) = b(R)
	goto b
}
func Fn10969(m *base.Module, l0 int32) float64 {
	a := m.M
	var j, e, k, l, f, n, o, g, q, b, r, s, t, w, x, y i
	var c, z, A, C i
	var D, h d
	j = m.G0
	e = j - 16
	m.G0 = e
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k+l)), 0, 4)))
	if f != 0 {
		goto b
	}
	h = d(0)
c:
	m.G0 = e + 16
	return h
b:
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 308, 4)))
	g = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	b = *I(p.Add(a, v(u(l0))+4))
	r = *I(p.Add(a, v(u(l0))+156))
	switch r + -1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	default:
		c = 0
	}
a:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 108, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 92, 4)))
	D = m.T0[A].(func(*base.Module, i, i, i, i, i) d)(m, g, f, c, e+8, e+12)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		h = D
		goto c
	}
d:
	return d(0)
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	c = y
	goto a
g:
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	c = w | x<<16
	goto a
f:
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	c = t
	goto a
e:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	c = s
	goto a
}
func Fn10986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, q, e, r, f, s, w, x, g, d, y, z, j, t, c, k i
	var A, C, l, n i
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	switch q + -1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	default:
		l = o
		n = q
	}
b:
	return l1 + n + l
a:
	k = *I(p.Add(a, v(u(l0))+156))
	if c == 0 {
		l = o
		n = k
		goto b
	}
	if c == 0 {
		goto g
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2+k)), 0, 4)))
	base.MemoryCopy(m, l1+k, A, c)
g:
	C = *I(p.Add(a, v(u(l0))+156))
	l = c
	n = C
	goto b
f:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(l3) < u(j) {
		goto h
	}
	t = j
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = t
	c = j
	goto a
e:
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
	g = w | x<<16
	if u(l3) < u(g) {
		goto j
	}
	d = g
k:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(d)
	y = i(u(d) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))) = b(y)
	z = i(u(d) >> 8)
	*B(p.Add(a, v(u(l1))+1)) = b(z)
	c = g
	goto a
d:
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))))
	if u(l3) < u(f) {
		goto l
	}
	s = f
m:
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))) = h(s)
	c = f
	goto a
c:
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if u(l3) < u(e) {
		goto n
	}
	r = e
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(r)
	c = e
	goto a
n:
	r = l3
	goto o
l:
	s = l3
	goto m
j:
	d = l3
	goto k
h:
	t = l3
	goto i
}
func Fn11517(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, c, F, G, f, H, K, L, N, g, h, O, P, Q, k, e i
	var R, d, S, l, n, o, q, T, U, r, s, t, w, x, y, V i
	var W, z, A, C, D, X j
	E = m.G0
	c = E - 48
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 732, 4)))
	f = m.T0[G].(func(*base.Module, i, i, i) i)(m, l0, c+8, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if f != 0 {
		goto b
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if K == 11 {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	if L != 2 {
		goto d
	}
c:
	N = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(N+384)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1764, 4)))
	W = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 4528, 8)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	m.T0[P].(func(*base.Module, i, i, j))(m, h, l1, W)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 8))) = z
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+20)), 0, 8))) = z
	e = c + 8
	R = m.G0
	d = R - 16
	m.G0 = d
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 1))))
	if S == k {
		goto e
	}
	n = 1
f:
	o = 8
	q = 4
	T = Fn65711(m, l1, e, n, d+o, d+q)
	a = m.M
	*B(p.Add(a, v(u(l1))+28)) = b(T)
	*I(p.Add(a, v(u(l1))+8)) = 0
	*J(p.Add(a, u(l1))) = 0
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(l1))+24)) = U
	A = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	C = 86400
	D = base.I64_div_s(A, C)
	r = base.I32_wrap_i64(A - D*C)
	s = 3600
	t = base.I32_div_s(r, s)
	*I(p.Add(a, v(u(l1))+12)) = t
	w = r - t*s
	x = 60
	y = base.I32_div_s(base.I32_extend16_s(w), x)
	*I(p.Add(a, v(u(l1))+16)) = base.I32_extend16_s(y)
	*I(p.Add(a, v(u(l1))+20)) = base.I32_extend16_s(w - y*x)
	Fn65706(m, base.I64_extend32_s(D), l1, l1+q, l1+o)
	a = m.M
g:
	*I(p.Add(a, v(u(l1))+32)) = 1
	m.G0 = d + 16
b:
	m.G0 = c + 48
	return f
a:
	return 0
d:
	base.MemoryCopy(m, l1, c+8, i(40))
	goto b
h:
	*I(p.Add(a, v(u(l1))+12)) = l
	V = *I(p.Add(a, v(u(e))+16))
	*I(p.Add(a, v(u(l1))+16)) = V
	X = *J(p.Add(a, v(u(e))+20))
	*J(p.Add(a, v(u(l1))+20)) = X
	goto g
e:
	l = *I(p.Add(a, v(u(e))+12))
	if u(l) <= 23 {
		goto h
	}
	n = -1
	goto f
}
func Fn12046(m *base.Module, l0 int32) {
	a := m.M
	var G, l, H, K, n, L, N, o, O, P, q, Q, R, r, s, t i
	var f, w, x, c, y, d, g, z, S, A, C, h, j, D, e, k i
	var T, U, V, E, F, W, X, Y, Z, aa, ab, ac, ad, ae i
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 88, 4)))
	n = m.T0[K].(func(*base.Module, i) i)(m, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l0))+116))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 88, 4)))
	q = m.T0[P].(func(*base.Module, i) i)(m, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if n == 1 {
		goto c
	}
	if q != 1 {
		goto d
	}
c:
	R = *I(p.Add(a, v(u(l0))+116))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if r != 0 {
		goto e
	}
	s = 0
	e = s
	k = s
f:
	T = 31
	*B(p.Add(a, v(u(l0))+104)) = b(T)
	U = 0
	*B(p.Add(a, v(u(l0))+107)) = b(U)
	*I(p.Add(a, v(u(l0))+80)) = 23
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	V = 5
	*B(p.Add(a, v(u(l0))+98)) = b(V)
	if e == 31 {
		goto g
	}
	*B(p.Add(a, v(u(l0))+104)) = b(e)
	E = k + e
	if u(E) < u(k) {
		goto h
	}
	F = E
i:
	*I(p.Add(a, v(u(l0))+80)) = F
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = 1
	return
a:
	return
d:
	if n == 4 {
		goto j
	}
	if q != 4 {
		goto k
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = 4
	W = 246
	*B(p.Add(a, v(u(l0))+98)) = b(W)
	X = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 760, 4)))
	m.T0[Y].(func(*base.Module, i))(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return
e:
	t = 0
	f = R
	w = r
	x = t
	c = t
l:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 104, 1))))
	if d == 31 {
		goto b
	}
	g = x & 255
	if g == 31 {
		goto b
	}
	if u(d) < u(g) {
		goto m
	}
	z = d
n:
	S = *I(p.Add(a, v(u(y))+80))
	A = S - d
	if u(A) < u(c) {
		goto o
	}
	C = A
p:
	h = z
	j = C
q:
	D = w + -1
	if D != 0 {
		f = f + 4
		w = D
		x = h
		c = j
		goto l
	}
	e = h
	k = j
	goto f
b:
	h = 31
	j = c
	goto q
m:
	z = g
	goto n
o:
	C = c
	goto p
h:
	F = -1
	goto i
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = 2
	aa = 0
	*B(p.Add(a, v(u(l0))+104)) = b(aa)
	ab = 8
	*B(p.Add(a, v(u(l0))+98)) = b(ab)
	ac = *I(p.Add(a, u(l0)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 760, 4)))
	m.T0[ad].(func(*base.Module, i))(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	return
}
func Fn12125(m *base.Module, l0 int32) float64 {
	a := m.M
	var V, E, W, X, Y, F, Z, G, aa, H, ab, ac, ad, ae, af, J i
	var w, K, L, r, l, s, ag, k, n, N i
	var c, O, o, ah, ai, aj, q, ak, x, e, h, f, y, g, P, Q d
	var al, am, R, S, z, A, t d
	var T, C, U j
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 128, 4)))
	c = m.T0[X].(func(*base.Module, i) d)(m, E)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto e
	}
	F = *I(p.Add(a, v(u(l0))+116))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(G)
	O = d(0)
	if G != 0 {
		t = O
		goto c
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if aa != 2 {
		goto h
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 128, 4)))
	o = m.T0[ac].(func(*base.Module, i) d)(m, H)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto e
	}
	ae = *I(p.Add(a, v(u(l0))+116))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(J)
	if J != 0 {
		t = O
		goto c
	}
	if base.F64_eq(o, o)&base.F64_eq(c, c) != 0 {
		goto i
	}
	e = base.F64_add(c, o)
a:
	if base.I64_reinterpret_f64(e)&9223372036854775807 < 9218868437227405312 {
		t = e
		goto c
	}
	Fn13471(m, l0, 936065)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		return d(0)
	}
e:
	return d(0)
c:
	return t
h:
	U = base.I64_reinterpret_f64(c)
	k = base.I32_wrap_i64(j(v(U)>>32)) & 2147483647
	if u(k) < 1141899264 {
		goto j
	}
	if base.F64_ne(c, c) != 0 {
		z = c
		goto d
	}
	A = base.F64_copysign(d(1.5707963267948966), c)
f:
	t = A
	goto c
i:
	T = base.I64_reinterpret_f64(o)
	w = base.I32_wrap_i64(j(v(T) >> 32))
	K = base.I32_wrap_i64(T)
	if w+-1072693248|K == 0 {
		ah = Fn11980(m, c)
		a = m.M
		e = ah
		goto a
	}
	L = i(u(w)>>30) & 2
	C = base.I64_reinterpret_f64(c)
	r = L | base.I32_wrap_i64(j(v(C)>>63))
	l = base.I32_wrap_i64(j(v(C)>>32)) & 2147483647
	if l|base.I32_wrap_i64(C) != 0 {
		goto k
	}
	switch r {
	default:
		x = c
	case 2:
		goto l
	case 3:
		goto m
	}
g:
	e = x
	goto a
k:
	s = w & 2147483647
	if s|K != 0 {
		goto n
	}
	e = base.F64_copysign(d(1.5707963267948966), c)
	goto a
m:
	e = d(-3.141592653589793)
	goto a
l:
	e = d(3.141592653589793)
	goto a
n:
	if s != 2146435072 {
		goto o
	}
	if l == 2146435072 {
		ai = *D(p.Add(a, base.MemoryEA(m, v(u(r<<3)), 9826144, 8)))
		e = ai
		goto a
	}
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(r<<3)), 9826176, 8)))
	x = ak
	goto g
o:
	if l == 2146435072 {
		goto p
	}
	if u(l) <= u(s+67108864) {
		goto q
	}
p:
	e = base.F64_copysign(d(1.5707963267948966), c)
	goto a
q:
	if L == 0 {
		goto r
	}
	if u(l+67108864) < u(s) {
		q = d(0)
		goto s
	}
r:
	aj = Fn11980(m, base.F64_abs(base.F64_div(c, o)))
	a = m.M
	q = aj
s:
	switch r {
	default:
		x = q
		goto g
	case 1:
		goto t
	case 2:
		goto u
	case 3:
	}
	e = base.F64_add(base.F64_add(q, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
u:
	e = base.F64_sub(d(3.141592653589793), base.F64_add(q, d(-1.2246467991473532e-16)))
	goto a
t:
	e = base.F64_neg(q)
	goto a
d:
	A = z
	goto f
j:
	if 1071382527 < u(k) {
		goto v
	}
	if 1044381696 <= u(k) {
		f = c
		n = -1
		goto b
	}
	z = c
	goto d
b:
	y = base.F64_mul(f, f)
	g = base.F64_mul(y, y)
	P = base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	Q = base.F64_mul(y, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(k) {
		goto w
	}
	A = base.F64_sub(f, base.F64_mul(f, base.F64_add(P, Q)))
	goto f
v:
	h = base.F64_abs(c)
	if 1072889855 < u(k) {
		goto x
	}
	if 1072037887 < u(k) {
		goto y
	}
	f = base.F64_div(base.F64_add(base.F64_add(h, h), d(-1)), base.F64_add(h, d(2)))
	n = 0
	goto b
x:
	if 1073971199 < u(k) {
		goto z
	}
	f = base.F64_div(base.F64_add(h, d(-1.5)), base.F64_add(base.F64_mul(h, d(1.5)), d(1)))
	n = 2
	goto b
y:
	f = base.F64_div(base.F64_add(h, d(-1)), base.F64_add(h, d(1)))
	n = 1
	goto b
z:
	f = base.F64_div(d(-1), h)
	n = 3
	goto b
w:
	N = n << 3
	al = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 9826080, 8)))
	am = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 9826112, 8)))
	R = base.F64_sub(al, base.F64_sub(base.F64_sub(base.F64_mul(f, base.F64_add(P, Q)), am), f))
	if U < 0 {
		goto A
	}
	S = R
B:
	z = S
	goto d
A:
	S = base.F64_neg(R)
	goto B
}
func Fn12246(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, B, c, b, q, C, h, D, r, s, f, g, E, k, j, t i
	var F, l, n, G, o, w, H, x, J, y, K, z, A, d i
	e = Fn12247(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	q = base.I32_popcnt(b)
	if 1 < u(q) {
		goto e
	}
	h = (b + -1) & e
b:
	D = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D+h<<2)), 0, 4)))
	if r == 0 {
		d = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		d = c
		goto a
	}
	f = s
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == e {
		goto g
	}
	if 1 < u(q) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	A = *I(p.Add(a, u(f)))
	if A != 0 {
		f = A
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
	C = base.I32_rem_u_s(e, b)
	h = C
	goto b
g:
	j = f + 8
	t = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	if l < t {
		goto j
	}
	n = l
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto l
	}
	w = o
m:
	if n != w {
		z = t
		goto n
	}
	H = *I(p.Add(a, u(j)))
	if l < 0 {
		goto o
	}
	x = j
p:
	J = *I(p.Add(a, u(l1)))
	if o < 0 {
		goto q
	}
	y = l1
r:
	K = Fn9463(m, x, y, n)
	a = m.M
	z = base.B2i32(K == 0)
n:
	if z == 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	E = base.I32_rem_u_s(g, b)
	k = E
	goto c
j:
	n = F
	goto k
l:
	w = G
	goto m
o:
	x = H
	goto p
q:
	y = J
	goto r
}
func Fn12430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, h, k, l, n, c, g, o, q, r, s, t, w, x i
	var y i
	var z, A j
	_, _ = r, x
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4))) = 0
	e = 9687496
	*I(p.Add(a, v(u(l0))+56)) = e
	f = *I(p.Add(a, base.MemoryEA(m, 4, 9687504, 4)))
	*I(p.Add(a, u(l0))) = f
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f+-12)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, 8, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 4))) = k
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+-12)), 0, 4)))
	c = l0 + n
	g = l0 + 4
	Fn8070(m, c, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(q)
	*J(p.Add(a, v(u(c))+72)) = -4294967296
	*I(p.Add(a, v(u(l0))+56)) = e
	*I(p.Add(a, u(l0))) = 9687476
	r = Fn12431(m, g, l1, l2|16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	return l0
a:
	w = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	x = Fn8075(m, l0+56)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
c:
	return 0
b:
	t = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto a
}
func Fn12431(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, k, l, n, o, q, r, s i
	var b, t, w j
	_ = r
	e = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9686480
	f = Fn8421(m, l0+4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = b
	*I(p.Add(a, u(l0))) = 9686584
	c = l1 + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 4))) = h
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = t
	*J(p.Add(a, u(l1))) = b
	d = 0
	*I(p.Add(a, u(c))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = l2
	*I(p.Add(a, v(u(l0))+44)) = d
	Fn12986(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	return l0
a:
	return 0
b:
	l = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	if -1 < n {
		goto c
	}
	o = *I(p.Add(a, v(u(l0))+32))
	q = *I(p.Add(a, v(u(l0))+40))
	Fn9018(m, o, q&2147483647)
	a = m.M
c:
	*I(p.Add(a, u(l0))) = 9686480
	r = Fn8423(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto a
}
func Fn13016(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, k, e, l, n, o, q, r, s, d, t, w, x, y i
	var z, A, C, D, E, F, f i
	var G j
	g = m.G0
	c = g - 48
	m.G0 = c
	h = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h+384)), 0, 4)))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 1432, 8)))
	if G&33554432 == 0 {
		goto c
	}
	e = 65
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 232, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i) i)(m, l0, c+8, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
	r = Fn13798(m, l1, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = r
f:
	m.G0 = c + 48
	return f
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if d == 0 {
		goto g
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	x = t & (w ^ -1)
	*B(p.Add(a, u(d))) = b(x)
b:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	C = *I(p.Add(a, u(l1)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 44, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i) i)(m, l1, c+8, A)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = E
	goto f
c:
	e = 1
	goto d
a:
	return 0
g:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if y != 1 {
		goto b
	}
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(z)
	goto b
}
func Fn13021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, n, f, o, q, c, r, d, g, s, D, t, w, h, j, x i
	var e, k, E, F, y, z, A, C i
	if l3 != 0 {
		goto b
	}
	l = 0
	e = l
	k = l
c:
	E = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(E)
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))) = b(F)
	*I(p.Add(a, v(u(l0))+80)) = 23
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	y = 4
	if l1 == y {
		goto d
	}
	z = 5
e:
	*B(p.Add(a, v(u(l0))+98)) = b(z)
	if e == 31 {
		goto f
	}
	*B(p.Add(a, v(u(l0))+104)) = b(e)
	A = k + e
	if u(A) < u(k) {
		goto g
	}
	C = A
h:
	*I(p.Add(a, v(u(l0))+80)) = C
f:
	return
b:
	n = 0
	f = l2
	o = l3
	q = n
	c = n
i:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 104, 1))))
	if d == 31 {
		goto a
	}
	g = q & 255
	if g == 31 {
		goto a
	}
	if u(d) < u(g) {
		goto j
	}
	s = d
k:
	D = *I(p.Add(a, v(u(r))+80))
	t = D - d
	if u(t) < u(c) {
		goto l
	}
	w = t
m:
	h = s
	j = w
n:
	x = o + -1
	if x != 0 {
		f = f + 4
		o = x
		q = h
		c = j
		goto i
	}
	e = h
	k = j
	goto c
a:
	h = 31
	j = c
	goto n
j:
	s = g
	goto k
l:
	w = c
	goto m
d:
	z = y
	goto e
g:
	C = -1
	goto h
}
func Fn13075(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, k, l, n, o, q, r, s, t, w, x, y, z i
	var A, C, c i
	var D d
	var E j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	switch g + -1 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	case 3:
		goto d
	}
	c = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(c)
	return c
c:
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 132, 4)))
	E = m.T0[x].(func(*base.Module, i) j)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if z != 1 {
		goto e
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	return 1
d:
	s = Fn13074(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return s
b:
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 128, 4)))
	D = m.T0[l].(func(*base.Module, i) d)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if o != 1 {
		goto f
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	return 1
a:
	return 0
f:
	q = Fn27289(m, D, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
e:
	A = Fn27290(m, E, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return A
}
func Fn13189(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, t, n, o, c, d, w, g, h, x, y, e, j, z, k, l i
	var q, A, r, s, f, B, C i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != t {
		f = b
		goto a
	}
	n = b << 1
	o = 20
	if u(o) < u(n) {
		goto b
	}
	c = o
c:
	if u(c) <= u(b) {
		f = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = c << 2
	if u(w-g) < u(h) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	e = g
e:
	if e != 0 {
		goto f
	}
	return 1
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+f<<2)), 0, 4))) = C
	return 0
b:
	c = n
	goto c
d:
	x = Fn52150(m, d, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto e
	}
	return 0
f:
	j = *I(p.Add(a, v(u(l0))+8))
	if j == 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+4))
	k = z
	l = e
	q = j
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = A
	r = 4
	s = q + -1
	if s != 0 {
		k = k + r
		l = l + r
		q = s
		goto h
	}
g:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	f = j
	goto a
}
func Fn14672(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, q, r, h, f, s, g, t, c, w, d, e, x, j, y, l i
	var z, A, n i
	_ = w
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17821076, 4)))
	r = *I(p.Add(a, k[6]))
	if -1 < r {
		goto b
	}
	h = q
c:
	if u(l0) <= u(h) {
		n = o
		goto a
	}
	f = Fn52206(m, l0, 16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	if f != 0 {
		goto e
	}
	return 1
a:
	return n
b:
	h = 15
	goto c
e:
	g = 0
	t = *I(p.Add(a, k[7]))
	c = *I(p.Add(a, k[6]))
	w = base.B2i32(c < g)
	if c < g {
		goto f
	}
	d = c
g:
	if d == 0 {
		goto h
	}
	e = 0
i:
	x = *I(p.Add(a, k[8]))
	if c < g {
		goto j
	}
	j = 17821068
k:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+e)), 0, 1))) = b(y)
	l = e + 1
	if d != l {
		e = l
		goto i
	}
h:
	if -1 < c {
		goto l
	}
	z = *I(p.Add(a, k[8]))
	Fn9058(m, z)
	a = m.M
l:
	A = 0
	*I(p.Add(a, k[9])) = l0
	*I(p.Add(a, k[8])) = f
	*I(p.Add(a, k[6])) = -1
	*I(p.Add(a, k[7])) = d
	n = A
	goto a
d:
	return 0
f:
	d = t
	goto g
j:
	j = x
	goto k
}
func Fn14719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, e, n, o, f, q, g, r, s, t, w, x, y, z, A i
	var C, D, E, F, G, H, J, K, L, h, c, d, j, N i
	k = *I(p.Add(a, base.MemoryEA32(m, u(l0), 8, 12)))
	l = *I(p.Add(a, base.MemoryEA32(m, u(k), 176, 180)))
	*B(p.Add(a, base.MemoryEA32(m, u(l0), 464, 465))) = b(base.B2i32(l != 0))
	e = 2
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA32(m, u(n), 176, 180)))
	f = m.T0[o].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f != 0 {
		c = f
		d = e
		goto b
	}
	g = 1
	r = i(*B(p.Add(a, v(u(l0))+464)))
	if r != g {
		goto d
	}
	s = *I(p.Add(a, v(u(l0))+8))
	t = *I(p.Add(a, v(u(l0))+276))
	w = Fn28181(m, l1, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	*B(p.Add(a, v(u(l0))+464)) = b(y)
	if w != 0 {
		c = g
		d = e
		goto b
	}
d:
	z = i(*B(p.Add(a, v(u(l0))+177)))
	if z != 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA32(m, u(l0), 468, 472)))
	if A == 0 {
		goto c
	}
	C = *I(p.Add(a, v(u(l0))+8))
	D = *I(p.Add(a, base.MemoryEA32(m, u(C), 56, 60)))
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA32(m, u(E), 248, 252)))
	m.T0[F].(func(*base.Module, i, i))(m, l0, D)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+468))
	J = *I(p.Add(a, v(u(l0))+36))
	K = Fn28417(m, H, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		c = 120
		d = e
		goto b
	}
c:
	h = 0
	c = h
	d = h
b:
	j = *I(p.Add(a, v(u(l0))+8))
	N = 0
	*B(p.Add(a, base.MemoryEA32(m, u(j), 1690, 1691))) = b(N)
	*B(p.Add(a, v(u(j))+1689)) = b(d)
	return c
a:
	return 0
}
func Fn15043(m *base.Module, l0 int32) {
	a := m.M
	var f, d, e, b, j, c, k, g, l, n, h, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+16)) = d
	*I(p.Add(a, v(u(l0))+8)) = f
	e = l0 + 8
	if f == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = e
	}
	if d != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l0 + 16
		b = d
		for {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
			c = *I(p.Add(a, v(u(b))+4))
			if c == 0 {
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = j
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = c
			k = b + 4
			g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = g
			if g == 0 {
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = k
			}
			*I(p.Add(a, v(u(b))+8)) = e
			*I(p.Add(a, u(e))) = b
			if c != 0 {
				b = c
				continue
			}
			break
			break
		}
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if l == 0 {
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
		if n == 0 {
		} else {
			h = n
			for {
				*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = 1
				o = *I(p.Add(a, u(h)))
				if o != 0 {
					h = o
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn15069(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, B, c, b, q, C, h, D, r, s, f, g, E, k, j, t i
	var F, l, n, G, o, w, H, x, J, y, K, z, A, d i
	e = Fn12247(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	q = base.I32_popcnt(b)
	if 1 < u(q) {
		goto e
	}
	h = (b + -1) & e
b:
	D = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D+h<<2)), 0, 4)))
	if r == 0 {
		d = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		d = c
		goto a
	}
	f = s
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == e {
		goto g
	}
	if 1 < u(q) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	A = *I(p.Add(a, u(f)))
	if A != 0 {
		f = A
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
	C = base.I32_rem_u_s(e, b)
	h = C
	goto b
g:
	j = f + 8
	t = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	if l < t {
		goto j
	}
	n = l
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto l
	}
	w = o
m:
	if n != w {
		z = t
		goto n
	}
	H = *I(p.Add(a, u(j)))
	if l < 0 {
		goto o
	}
	x = j
p:
	J = *I(p.Add(a, u(l1)))
	if o < 0 {
		goto q
	}
	y = l1
r:
	K = Fn9463(m, x, y, n)
	a = m.M
	z = base.B2i32(K == 0)
n:
	if z == 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	E = base.I32_rem_u_s(g, b)
	k = E
	goto c
j:
	n = F
	goto k
l:
	w = G
	goto m
o:
	x = H
	goto p
q:
	y = J
	goto r
}
func Fn15171(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, B, c, b, q, C, h, D, r, s, f, g, E, k, j, t i
	var F, l, n, G, o, w, H, x, J, y, K, z, A, d i
	e = Fn12247(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	q = base.I32_popcnt(b)
	if 1 < u(q) {
		goto e
	}
	h = (b + -1) & e
b:
	D = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D+h<<2)), 0, 4)))
	if r == 0 {
		d = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		d = c
		goto a
	}
	f = s
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == e {
		goto g
	}
	if 1 < u(q) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	A = *I(p.Add(a, u(f)))
	if A != 0 {
		f = A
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
	C = base.I32_rem_u_s(e, b)
	h = C
	goto b
g:
	j = f + 8
	t = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	if l < t {
		goto j
	}
	n = l
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto l
	}
	w = o
m:
	if n != w {
		z = t
		goto n
	}
	H = *I(p.Add(a, u(j)))
	if l < 0 {
		goto o
	}
	x = j
p:
	J = *I(p.Add(a, u(l1)))
	if o < 0 {
		goto q
	}
	y = l1
r:
	K = Fn9463(m, x, y, n)
	a = m.M
	z = base.B2i32(K == 0)
n:
	if z == 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	E = base.I32_rem_u_s(g, b)
	k = E
	goto c
j:
	n = F
	goto k
l:
	w = G
	goto m
o:
	x = H
	goto p
q:
	y = J
	goto r
}
func Fn15326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, e, c, n, o, d, q, f, r, s, t, w, x, g, y, z i
	var A, C, h, k, D, E, F, G, H, J, K, L, N, O, P, Q i
	var R, T, U, V, W, X, Y, Z, aa i
	var ab j
	_, _, _ = r, w, z
	l = m.G0
	e = l - 48
	m.G0 = e
	if l3 < 2 {
		goto b
	}
	c = Fn15512(m, e+8, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))) = b(o)
	d = Fn15327(m, l0, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = l1 + -40
	if d != f {
		goto e
	}
	r = Fn15324(m, d, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = i(*B(p.Add(a, v(u(c))+36)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 1))) = b(t)
d:
	R = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < R {
		goto f
	}
	T = *I(p.Add(a, v(u(c))+24))
	U = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, T, U&2147483647)
	a = m.M
f:
	V = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < V {
		goto g
	}
	W = *I(p.Add(a, v(u(c))+12))
	X = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, W, X&2147483647)
	a = m.M
g:
	Y = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < Y {
		goto b
	}
	Z = *I(p.Add(a, u(c)))
	aa = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
b:
	m.G0 = e + 48
	return
c:
	return
a:
	F = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < G {
		goto h
	}
	H = *I(p.Add(a, v(u(c))+24))
	J = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, H, J&2147483647)
	a = m.M
h:
	K = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < K {
		goto i
	}
	L = *I(p.Add(a, v(u(c))+12))
	N = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, L, N&2147483647)
	a = m.M
i:
	O = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < O {
		goto j
	}
	P = *I(p.Add(a, u(c)))
	Q = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, P, Q&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto c
e:
	w = Fn15324(m, d, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = l1 + -4
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 1))) = b(y)
	z = Fn15324(m, f, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = i(*B(p.Add(a, v(u(c))+36)))
	*B(p.Add(a, u(g))) = b(C)
	h = 40
	k = d + h
	D = base.I32_div_s(k-l0, h)
	Fn15328(m, l0, k, l2, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn15337(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, B, c, b, q, C, h, D, r, s, f, g, E, k, j, t i
	var F, l, n, G, o, w, H, x, J, y, K, z, A, d i
	e = Fn12247(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	q = base.I32_popcnt(b)
	if 1 < u(q) {
		goto e
	}
	h = (b + -1) & e
b:
	D = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D+h<<2)), 0, 4)))
	if r == 0 {
		d = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		d = c
		goto a
	}
	f = s
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if e == g {
		goto g
	}
	if 1 < u(q) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	A = *I(p.Add(a, u(f)))
	if A != 0 {
		f = A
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
	C = base.I32_rem_u_s(e, b)
	h = C
	goto b
g:
	j = f + 8
	t = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	if l < t {
		goto j
	}
	n = l
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto l
	}
	w = o
m:
	if n != w {
		z = t
		goto n
	}
	H = *I(p.Add(a, u(j)))
	if l < 0 {
		goto o
	}
	x = j
p:
	J = *I(p.Add(a, u(l1)))
	if o < 0 {
		goto q
	}
	y = l1
r:
	K = Fn9463(m, x, y, n)
	a = m.M
	z = base.B2i32(K == 0)
n:
	if z == 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	E = base.I32_rem_u_s(g, b)
	k = E
	goto c
j:
	n = F
	goto k
l:
	w = G
	goto m
o:
	x = H
	goto p
q:
	y = J
	goto r
}
func Fn15680(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, B, c, b, q, C, h, D, r, s, f, g, E, k, j, t i
	var F, l, n, G, o, w, H, x, J, y, K, z, A, d i
	e = Fn12247(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	q = base.I32_popcnt(b)
	if 1 < u(q) {
		goto e
	}
	h = (b + -1) & e
b:
	D = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D+h<<2)), 0, 4)))
	if r == 0 {
		d = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		d = c
		goto a
	}
	f = s
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == e {
		goto g
	}
	if 1 < u(q) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	A = *I(p.Add(a, u(f)))
	if A != 0 {
		f = A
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
	C = base.I32_rem_u_s(e, b)
	h = C
	goto b
g:
	j = f + 8
	t = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	if l < t {
		goto j
	}
	n = l
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto l
	}
	w = o
m:
	if n != w {
		z = t
		goto n
	}
	H = *I(p.Add(a, u(j)))
	if l < 0 {
		goto o
	}
	x = j
p:
	J = *I(p.Add(a, u(l1)))
	if o < 0 {
		goto q
	}
	y = l1
r:
	K = Fn9463(m, x, y, n)
	a = m.M
	z = base.B2i32(K == 0)
n:
	if z == 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	E = base.I32_rem_u_s(g, b)
	k = E
	goto c
j:
	n = F
	goto k
l:
	w = G
	goto m
o:
	x = H
	goto p
q:
	y = J
	goto r
}
func Fn15684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, B, c, b, q, C, h, D, r, s, f, g, E, k, j, t i
	var F, l, n, G, o, w, H, x, J, y, K, z, A, d i
	e = Fn12247(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	q = base.I32_popcnt(b)
	if 1 < u(q) {
		goto e
	}
	h = (b + -1) & e
b:
	D = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D+h<<2)), 0, 4)))
	if r == 0 {
		d = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		d = c
		goto a
	}
	f = s
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if e == g {
		goto g
	}
	if 1 < u(q) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	A = *I(p.Add(a, u(f)))
	if A != 0 {
		f = A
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
	C = base.I32_rem_u_s(e, b)
	h = C
	goto b
g:
	j = f + 8
	t = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	if l < t {
		goto j
	}
	n = l
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto l
	}
	w = o
m:
	if n != w {
		z = t
		goto n
	}
	H = *I(p.Add(a, u(j)))
	if l < 0 {
		goto o
	}
	x = j
p:
	J = *I(p.Add(a, u(l1)))
	if o < 0 {
		goto q
	}
	y = l1
r:
	K = Fn9463(m, x, y, n)
	a = m.M
	z = base.B2i32(K == 0)
n:
	if z == 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	E = base.I32_rem_u_s(g, b)
	k = E
	goto c
j:
	n = F
	goto k
l:
	w = G
	goto m
o:
	x = H
	goto p
q:
	y = J
	goto r
}
func Fn15789(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, B, c, b, q, C, h, D, r, s, f, g, E, k, j, t i
	var F, l, n, G, o, w, H, x, J, y, K, z, A, d i
	e = Fn12247(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	q = base.I32_popcnt(b)
	if 1 < u(q) {
		goto e
	}
	h = (b + -1) & e
b:
	D = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D+h<<2)), 0, 4)))
	if r == 0 {
		d = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		d = c
		goto a
	}
	f = s
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == e {
		goto g
	}
	if 1 < u(q) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	A = *I(p.Add(a, u(f)))
	if A != 0 {
		f = A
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
	C = base.I32_rem_u_s(e, b)
	h = C
	goto b
g:
	j = f + 8
	t = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	if l < t {
		goto j
	}
	n = l
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto l
	}
	w = o
m:
	if n != w {
		z = t
		goto n
	}
	H = *I(p.Add(a, u(j)))
	if l < 0 {
		goto o
	}
	x = j
p:
	J = *I(p.Add(a, u(l1)))
	if o < 0 {
		goto q
	}
	y = l1
r:
	K = Fn9463(m, x, y, n)
	a = m.M
	z = base.B2i32(K == 0)
n:
	if z == 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	E = base.I32_rem_u_s(g, b)
	k = E
	goto c
j:
	n = F
	goto k
l:
	w = G
	goto m
o:
	x = H
	goto p
q:
	y = J
	goto r
}
func Fn15810(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, B, c, b, q, C, h, D, r, s, f, g, E, k, j, t i
	var F, l, n, G, o, w, H, x, J, y, K, z, A, d i
	e = Fn12247(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	q = base.I32_popcnt(b)
	if 1 < u(q) {
		goto e
	}
	h = (b + -1) & e
b:
	D = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D+h<<2)), 0, 4)))
	if r == 0 {
		d = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		d = c
		goto a
	}
	f = s
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if e == g {
		goto g
	}
	if 1 < u(q) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	A = *I(p.Add(a, u(f)))
	if A != 0 {
		f = A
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
	C = base.I32_rem_u_s(e, b)
	h = C
	goto b
g:
	j = f + 8
	t = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	if l < t {
		goto j
	}
	n = l
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto l
	}
	w = o
m:
	if n != w {
		z = t
		goto n
	}
	H = *I(p.Add(a, u(j)))
	if l < 0 {
		goto o
	}
	x = j
p:
	J = *I(p.Add(a, u(l1)))
	if o < 0 {
		goto q
	}
	y = l1
r:
	K = Fn9463(m, x, y, n)
	a = m.M
	z = base.B2i32(K == 0)
n:
	if z == 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	E = base.I32_rem_u_s(g, b)
	k = E
	goto c
j:
	n = F
	goto k
l:
	w = G
	goto m
o:
	x = H
	goto p
q:
	y = J
	goto r
}
func Fn15858(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, B, c, b, q, C, h, D, r, s, f, g, E, k, j, t i
	var F, l, n, G, o, w, H, x, J, y, K, z, A, d i
	e = Fn12247(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	q = base.I32_popcnt(b)
	if 1 < u(q) {
		goto e
	}
	h = (b + -1) & e
b:
	D = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D+h<<2)), 0, 4)))
	if r == 0 {
		d = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		d = c
		goto a
	}
	f = s
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == e {
		goto g
	}
	if 1 < u(q) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	A = *I(p.Add(a, u(f)))
	if A != 0 {
		f = A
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
	C = base.I32_rem_u_s(e, b)
	h = C
	goto b
g:
	j = f + 8
	t = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	if l < t {
		goto j
	}
	n = l
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto l
	}
	w = o
m:
	if n != w {
		z = t
		goto n
	}
	H = *I(p.Add(a, u(j)))
	if l < 0 {
		goto o
	}
	x = j
p:
	J = *I(p.Add(a, u(l1)))
	if o < 0 {
		goto q
	}
	y = l1
r:
	K = Fn9463(m, x, y, n)
	a = m.M
	z = base.B2i32(K == 0)
n:
	if z == 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	E = base.I32_rem_u_s(g, b)
	k = E
	goto c
j:
	n = F
	goto k
l:
	w = G
	goto m
o:
	x = H
	goto p
q:
	y = J
	goto r
}
func Fn15873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, k, c, e, l, n, o, d, q, r, s, t, f, w, x, y i
	var z, A, C, g j
	_, _ = s, x
	h = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l0
	e = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(h)
	l = i(*B(p.Add(a, base.MemoryEA(m, 0, 17822428, 1))))
	if l != e {
		goto a
	}
	n = Fn15792(m, c+4, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		goto a
	}
	d = Fn15790(m, l2, l1, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 36, 8))) = A
	f = 44
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3+52)), 0, 4))) = w
	C = *J(p.Add(a, base.MemoryEA(m, v(u(d+36)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+f)), 0, 8))) = C
d:
	x = Fn15793(m, c+4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	m.G0 = c + 16
	return
a:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 36, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l3+52)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+44)), 0, 8))) = g
	goto d
b:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	s = Fn15793(m, c+4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
c:
	return
}
func Fn15938(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, e, g, h, w, x, j, k, y, z, l, n, o, b, c i
	var q, A, d, B, r i
	var C f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if s == 0 {
	} else {
		t = *I(p.Add(a, v(u(l0))+8))
		Fn15409(m, l0, t)
		a = m.M
		e = 0
		*I(p.Add(a, v(u(l0))+8)) = e
		g = *I(p.Add(a, v(u(l0))+4))
		if g == e {
		} else {
			h = g << 2
			if h == 0 {
			} else {
				w = *I(p.Add(a, u(l0)))
				base.MemoryFill(m, w, i(0), h)
			}
		}
		*I(p.Add(a, v(u(l0))+12)) = 0
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = 0
	*I(p.Add(a, u(l1))) = j
	k = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = x
	if k == j {
	} else {
		y = *I(p.Add(a, v(u(l0))+4))
		Fn9018(m, k, y<<2)
		a = m.M
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = z
	l = 0
	*I(p.Add(a, v(u(l1))+4)) = l
	C = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*F(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = C
	n = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l0))+8)) = n
	o = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l0))+12)) = o
	if o == l {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
		c = *I(p.Add(a, v(u(l0))+4))
		q = c + -1
		if c&q != 0 {
			if u(b) < u(c) {
				d = b
			} else {
				A = base.I32_rem_u_s(b, c)
				d = A
			}
		} else {
			d = q & b
		}
		B = *I(p.Add(a, u(l0)))
		*I(p.Add(a, base.MemoryEA(m, v(u(B+d<<2)), 0, 4))) = l0 + 8
		r = 0
		*I(p.Add(a, v(u(l1))+12)) = r
		*I(p.Add(a, v(u(l1))+8)) = r
	}
	return
}
func Fn16015(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, B, c, b, q, C, h, D, r, s, f, g, E, k, j, t i
	var F, l, n, G, o, w, H, x, J, y, K, z, A, d i
	e = Fn12247(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	q = base.I32_popcnt(b)
	if 1 < u(q) {
		goto e
	}
	h = (b + -1) & e
b:
	D = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D+h<<2)), 0, 4)))
	if r == 0 {
		d = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		d = c
		goto a
	}
	f = s
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == e {
		goto g
	}
	if 1 < u(q) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	A = *I(p.Add(a, u(f)))
	if A != 0 {
		f = A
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
	C = base.I32_rem_u_s(e, b)
	h = C
	goto b
g:
	j = f + 8
	t = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	if l < t {
		goto j
	}
	n = l
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto l
	}
	w = o
m:
	if n != w {
		z = t
		goto n
	}
	H = *I(p.Add(a, u(j)))
	if l < 0 {
		goto o
	}
	x = j
p:
	J = *I(p.Add(a, u(l1)))
	if o < 0 {
		goto q
	}
	y = l1
r:
	K = Fn9463(m, x, y, n)
	a = m.M
	z = base.B2i32(K == 0)
n:
	if z == 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	E = base.I32_rem_u_s(g, b)
	k = E
	goto c
j:
	n = F
	goto k
l:
	w = G
	goto m
o:
	x = H
	goto p
q:
	y = J
	goto r
}
func Fn16285(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, B, c, b, q, C, h, D, r, s, f, g, E, k, j, t i
	var F, l, n, G, o, w, H, x, J, y, K, z, A, d i
	e = Fn12247(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	q = base.I32_popcnt(b)
	if 1 < u(q) {
		goto e
	}
	h = (b + -1) & e
b:
	D = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D+h<<2)), 0, 4)))
	if r == 0 {
		d = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		d = c
		goto a
	}
	f = s
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == e {
		goto g
	}
	if 1 < u(q) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	A = *I(p.Add(a, u(f)))
	if A != 0 {
		f = A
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
	C = base.I32_rem_u_s(e, b)
	h = C
	goto b
g:
	j = f + 8
	t = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	if l < t {
		goto j
	}
	n = l
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto l
	}
	w = o
m:
	if n != w {
		z = t
		goto n
	}
	H = *I(p.Add(a, u(j)))
	if l < 0 {
		goto o
	}
	x = j
p:
	J = *I(p.Add(a, u(l1)))
	if o < 0 {
		goto q
	}
	y = l1
r:
	K = Fn9463(m, x, y, n)
	a = m.M
	z = base.B2i32(K == 0)
n:
	if z == 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	E = base.I32_rem_u_s(g, b)
	k = E
	goto c
j:
	n = F
	goto k
l:
	w = G
	goto m
o:
	x = H
	goto p
q:
	y = J
	goto r
}
func Fn16337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, q, c, d, e, r, g, s, t, w, x, y, z, A, C, h i
	var k, f, l, n i
	var D, E j
	_ = z
	o = 0
	q = m.G0
	c = q - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l3
	*I(p.Add(a, v(u(c))+24)) = l3
	*B(p.Add(a, v(u(c))+20)) = b(o)
	*I(p.Add(a, v(u(c))+8)) = l0
	*I(p.Add(a, v(u(c))+16)) = c + 28
	*I(p.Add(a, v(u(c))+12)) = c + 24
	if l1 == l2 {
		n = l3
		goto a
	}
	d = l1
	e = l3
b:
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(d+11)), 0, 1))))
	if r < 0 {
		goto c
	}
	D = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = D
	g = 8
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+g)), 0, 4))) = s
	h = e
d:
	k = 12
	f = h + k
	*I(p.Add(a, v(u(c))+28)) = f
	l = d + k
	if l != l2 {
		d = l
		e = f
		goto b
	}
	n = f
a:
	m.G0 = c + 32
	return n
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	Fn7948(m, e, t, w)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		C = *I(p.Add(a, v(u(c))+28))
		h = C
		goto d
	}
	y = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = Fn16338(m, c+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
e:
	return 0
}
func Fn16760(m *base.Module, l0 int32) int64 {
	a := m.M
	var f, c, g, h, k, l, n, o, q, r, s, t, w, x, y, z i
	var A, C, d, D, E, F, G, H i
	var J, e j
	_ = t
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if f != 1 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 369, 1))))
	if g != 0 {
		goto f
	}
	h = i(*B(p.Add(a, v(u(c))+272)))
	if h != 1 {
		goto c
	}
	k = i(*B(p.Add(a, v(u(c))+57)))
	if k != 0 {
		goto c
	}
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 776, 4)))
	m.T0[n].(func(*base.Module, i))(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 230, 1))))
	if q != 0 {
		goto g
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 780, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	C = i(*B(p.Add(a, v(u(l0))+106)))
	if C != 0 {
		e = 0
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 132, 4)))
	J = m.T0[E].(func(*base.Module, i) j)(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+212))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(H)
	return J
d:
	return e
e:
	e = 0
	goto d
f:
	A = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(A)
	goto e
a:
	return 0
g:
	x = Fn16758(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	z = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(z)
	goto e
}
func Fn16905(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, q, r, s, d, t, e, f, w, g, h i
	var x, y, z, A, C, D i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 369, 1))))
	if j != 0 {
		goto d
	}
	k = i(*B(p.Add(a, v(u(c))+272)))
	if k != 1 {
		goto b
	}
	l = i(*B(p.Add(a, v(u(c))+57)))
	if l != 0 {
		goto b
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 776, 4)))
	m.T0[o].(func(*base.Module, i))(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = Fn16899(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
	d = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(d)
	if d != 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = e
	*B(p.Add(a, v(u(l1))+12)) = b(e)
	*J(p.Add(a, u(l1))) = 1
	return l1
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 152, 4)))
	z = m.T0[y].(func(*base.Module, i, i) i)(m, h, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+220))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(D)
	return z
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = g
	*B(p.Add(a, v(u(l1))+12)) = b(g)
	*J(p.Add(a, u(l1))) = 1
	return l1
c:
	return 0
d:
	f = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(f)
	if f == 0 {
		goto f
	}
	goto c
a:
	return 0
}
func Fn16916(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, q, r, s, d, t, e, f, w, g, h i
	var x, y, z, A, C, D i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 369, 1))))
	if j != 0 {
		goto d
	}
	k = i(*B(p.Add(a, v(u(c))+272)))
	if k != 1 {
		goto b
	}
	l = i(*B(p.Add(a, v(u(c))+57)))
	if l != 0 {
		goto b
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 776, 4)))
	m.T0[o].(func(*base.Module, i))(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = Fn16913(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
	d = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(d)
	if d != 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = e
	*B(p.Add(a, v(u(l1))+12)) = b(e)
	*J(p.Add(a, u(l1))) = 1
	return l1
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 152, 4)))
	z = m.T0[y].(func(*base.Module, i, i) i)(m, h, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+236))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(D)
	return z
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = g
	*B(p.Add(a, v(u(l1))+12)) = b(g)
	*J(p.Add(a, u(l1))) = 1
	return l1
c:
	return 0
d:
	f = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(f)
	if f == 0 {
		goto f
	}
	goto c
a:
	return 0
}
func Fn17635(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, e, r, c, b, k, s, h, t, l, n, w, f, g, x, j i
	var y, o, d i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = Fn17636(m, q)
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
	if y != w {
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
func Fn18206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, j, l, n, o, q, c, d, r, s, t, w, x, e i
	var y, z, A, B, C, D, f, E, F, G, H, J i
	_, _, _, _, _ = j, n, s, B, H
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g<<2+i(k[10]))), 0, 4)))
	h = Fn9478(m, b)
	a = m.M
	j = Fn28764(m, l2, b, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9813(m, l2, 40)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+200))
	c = q + -1
	if 2 < u(c) {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c<<2)), 10108180, 4)))
	r = Fn9478(m, d)
	a = m.M
	s = Fn28764(m, l2, d, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	w = *I(p.Add(a, v(u(l0))+128))
	if w != 2 {
		goto c
	}
	x = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 220, 4)))
	m.T0[z].(func(*base.Module, i, i, i, i))(m, e, l1, l2, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn28764(m, l2, 1518618, 6)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	D = *I(p.Add(a, v(u(l0))+116))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 220, 4)))
	m.T0[F].(func(*base.Module, i, i, i, i))(m, f, l1, l2, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9813(m, l2, 41)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		return
	}
a:
	return
}
func Fn18676(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, c, g, d, h, k, l, e, n, o, q, r, s, t, w i
	var x, y i
	var z j
	_, _ = n, r
	f = m.G0
	b = f - 272
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	c = Fn9444(m, b+16, 256, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c < 256 {
		goto b
	}
	d = c + 1
	Fn7968(m, l0, d, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = l2
	k = *I(p.Add(a, u(l0)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if l < 0 {
		goto c
	}
	e = l0
d:
	n = Fn9444(m, e, d, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn7968(m, l0, c, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	m.G0 = b + 272
	return
a:
	t = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < w {
		goto f
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	return
b:
	r = Fn7950(m, l0, b+16, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
c:
	e = k
	goto d
}
func Fn19320(m *base.Module, l0 int32) {
	a := m.M
	var q, g, r, s, t, w, c, h, j, k, x, d, l, e, n, y i
	var z, A, C, f, o, D, E, F, G i
	_, _, _ = s, A, F
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 1))))
	if q != 1 {
		goto b
	}
	g = 0
	*I(p.Add(a, v(u(l0))+444)) = g
	*B(p.Add(a, v(u(l0))+448)) = b(g)
	r = *I(p.Add(a, v(u(l0))+432))
	Fn9058(m, r)
	a = m.M
	*J(p.Add(a, v(u(l0))+432)) = 0
b:
	s = Fn13942(m, l0+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+68))
	if w == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+68)) = 0
c:
	c = l0 + 20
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
	e = *I(p.Add(a, v(u(l0))+16))
	n = 0
	*I(p.Add(a, v(u(l0))+16)) = n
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
	f = *I(p.Add(a, v(u(l0))+12))
	o = 0
	*I(p.Add(a, v(u(l0))+12)) = o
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
	Fn9018(m, l0, 488)
	a = m.M
	return
a:
	return
}
func Fn19356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32 {
	a := m.M
	var q, r, s, t, f, w, x, b, d, g, y, z, e, A, B, h i
	var k, l, C, D, n i
	var o, c, E j
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	if q == 0 {
		goto e
	}
	Fn13859(m, l5)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	s = Fn25240(m, l1, l0, 3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l3))+8))
	if f != 0 {
		goto f
	}
	return 0
a:
	return 0
c:
	return n
b:
	n = 1
	goto c
f:
	w = *I(p.Add(a, v(u(l3))+4))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	b = 0
	d = w
	g = f << 3
g:
	o = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	if o == 0 {
		h = b
		goto h
	}
	c = l4 - o
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 264, 8))) = c
	if c < 1 {
		e = b
		goto d
	}
	E = *J(p.Add(a, v(u(l5))+216))
	if E < c {
		e = b
		goto d
	}
	y = Fn19353(m, l0, l5, c, 5, b+x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	e = b + 1
d:
	A = Fn25240(m, l1, l0, 3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto b
	}
	h = e
h:
	k = g + -8
	if k != 0 {
		b = h
		d = d + 8
		g = k
		goto g
	}
	l = 0
	C = Fn19353(m, l0, l5, l4, 1, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		n = l
		goto c
	}
	goto b
	goto b
}
func Fn19380(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, B, c, b, q, C, h, D, r, s, f, g, E, k, j, t i
	var F, l, n, G, o, w, H, x, J, y, K, z, A, d i
	e = Fn12247(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	q = base.I32_popcnt(b)
	if 1 < u(q) {
		goto e
	}
	h = (b + -1) & e
b:
	D = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D+h<<2)), 0, 4)))
	if r == 0 {
		d = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		d = c
		goto a
	}
	f = s
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if e == g {
		goto g
	}
	if 1 < u(q) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	A = *I(p.Add(a, u(f)))
	if A != 0 {
		f = A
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
	C = base.I32_rem_u_s(e, b)
	h = C
	goto b
g:
	j = f + 8
	t = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	if l < t {
		goto j
	}
	n = l
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto l
	}
	w = o
m:
	if n != w {
		z = t
		goto n
	}
	H = *I(p.Add(a, u(j)))
	if l < 0 {
		goto o
	}
	x = j
p:
	J = *I(p.Add(a, u(l1)))
	if o < 0 {
		goto q
	}
	y = l1
r:
	K = Fn9463(m, x, y, n)
	a = m.M
	z = base.B2i32(K == 0)
n:
	if z == 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	E = base.I32_rem_u_s(g, b)
	k = E
	goto c
j:
	n = F
	goto k
l:
	w = G
	goto m
o:
	x = H
	goto p
q:
	y = J
	goto r
}
func Fn19425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, d, x, k, l, n, y, z, e, A, C, D, o, q, E, F i
	var c, g, r, G, s, h i
	var f, H, t j
	w = m.G0
	d = w - 32
	m.G0 = d
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	l = *I(p.Add(a, v(u(l3))+24))
	if k == l {
		goto a
	}
	if u(k-l) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = x
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	h = n
c:
	m.G0 = d + 32
	return h
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 160, z, 9685386)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	C = *I(p.Add(a, v(u(l3))+20))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C+D<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = F
	G = 8
	*B(p.Add(a, v(u(c))+98)) = b(G)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	H = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	t = H * 21
	if base.I32_wrap_i64(j(v(t)>>32)) != 0 {
		goto e
	}
	s = base.I32_wrap_i64(t)
f:
	*I(p.Add(a, v(u(c))+80)) = s
	*I(p.Add(a, u(c))) = 9865828
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn19442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, d, n, o, q, h, r, s, e, t, c, w, f, x, g i
	var k j
	l = m.G0
	d = l - 32
	m.G0 = d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	q = *I(p.Add(a, v(u(l3))+24))
	if 1 < u(o-q) {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = n
	h = 0
	Fn52178(m, 1582, h, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = h
b:
	m.G0 = d + 32
	return g
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 184, s, 9685386)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e == 0 {
		g = e
		goto b
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = k
	c = Fn11999(m, e, d+16, l3)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10106684
		f = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(f)
		*I(p.Add(a, v(u(c))+172)) = f
		*I(p.Add(a, v(u(c))+164)) = f
		*I(p.Add(a, v(u(c))+160)) = 9359917
		*B(p.Add(a, v(u(c))+132)) = b(f)
		x = *I(p.Add(a, v(u(c))+44))
		*I(p.Add(a, v(u(c))+168)) = x
		g = e
		goto b
	}
a:
	return 0
}
func Fn19466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, d, x, k, l, n, y, z, e, A, C, D, o, q, E, F i
	var c, g, r, G, s, h i
	var f, H, t j
	w = m.G0
	d = w - 32
	m.G0 = d
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	l = *I(p.Add(a, v(u(l3))+24))
	if k == l {
		goto a
	}
	if u(k-l) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = x
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	h = n
c:
	m.G0 = d + 32
	return h
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 160, z, 9685386)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	C = *I(p.Add(a, v(u(l3))+20))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C+D<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = F
	G = 8
	*B(p.Add(a, v(u(c))+98)) = b(G)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	H = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	t = H * 21
	if base.I32_wrap_i64(j(v(t)>>32)) != 0 {
		goto e
	}
	s = base.I32_wrap_i64(t)
f:
	*I(p.Add(a, v(u(c))+80)) = s
	*I(p.Add(a, u(c))) = 9784500
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn19470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, d, x, k, l, n, y, z, e, A, C, D, o, q, E, F i
	var c, g, r, G, s, h i
	var f, H, t j
	w = m.G0
	d = w - 32
	m.G0 = d
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	l = *I(p.Add(a, v(u(l3))+24))
	if k == l {
		goto a
	}
	if u(k-l) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = x
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	h = n
c:
	m.G0 = d + 32
	return h
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 160, z, 9685386)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	C = *I(p.Add(a, v(u(l3))+20))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C+D<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = F
	G = 8
	*B(p.Add(a, v(u(c))+98)) = b(G)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	H = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	t = H * 21
	if base.I32_wrap_i64(j(v(t)>>32)) != 0 {
		goto e
	}
	s = base.I32_wrap_i64(t)
f:
	*I(p.Add(a, v(u(c))+80)) = s
	*I(p.Add(a, u(c))) = 9786824
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn19518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, d, x, k, l, n, y, z, e, A, C, D, o, q, E, F i
	var c, g, r, G, s, h i
	var f, H, t j
	w = m.G0
	d = w - 32
	m.G0 = d
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	l = *I(p.Add(a, v(u(l3))+24))
	if k == l {
		goto a
	}
	if u(k-l) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = x
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	h = n
c:
	m.G0 = d + 32
	return h
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 160, z, 9685386)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	C = *I(p.Add(a, v(u(l3))+20))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C+D<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = F
	G = 8
	*B(p.Add(a, v(u(c))+98)) = b(G)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	H = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	t = H * 21
	if base.I32_wrap_i64(j(v(t)>>32)) != 0 {
		goto e
	}
	s = base.I32_wrap_i64(t)
f:
	*I(p.Add(a, v(u(c))+80)) = s
	*I(p.Add(a, u(c))) = 10205268
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn19571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, c, n, o, q, g, r, s, e, t, d, w, h, f i
	var k j
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	q = *I(p.Add(a, v(u(l3))+24))
	if 2 < u(o-q) {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = n
	g = 0
	Fn52178(m, 1582, g, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = g
b:
	m.G0 = c + 32
	return f
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l3
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 976, s, 9685386)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e == 0 {
		f = e
		goto b
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = k
	*J(p.Add(a, v(u(c))+8)) = k
	d = Fn19572(m, e, l1, c+8, c+28)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 960, 4))) = 4
		h = 0
		*B(p.Add(a, v(u(d))+956)) = b(h)
		*I(p.Add(a, v(u(d))+952)) = h
		*I(p.Add(a, v(u(d))+948)) = 15060140
		*J(p.Add(a, v(u(d))+940)) = 0
		*I(p.Add(a, u(d))) = 10032988
		f = e
		goto b
	}
a:
	return 0
}
func Fn19598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, d, x, k, l, n, y, z, e, A, C, D, o, q, E, F i
	var c, g, r, G, s, h i
	var f, H, t j
	w = m.G0
	d = w - 32
	m.G0 = d
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	l = *I(p.Add(a, v(u(l3))+24))
	if k == l {
		goto a
	}
	if u(k-l) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = x
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	h = n
c:
	m.G0 = d + 32
	return h
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 160, z, 9685386)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	C = *I(p.Add(a, v(u(l3))+20))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C+D<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = F
	G = 8
	*B(p.Add(a, v(u(c))+98)) = b(G)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	H = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	t = H * 21
	if base.I32_wrap_i64(j(v(t)>>32)) != 0 {
		goto e
	}
	s = base.I32_wrap_i64(t)
f:
	*I(p.Add(a, v(u(c))+80)) = s
	*I(p.Add(a, u(c))) = 10028980
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn19600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, d, x, k, l, n, y, z, e, A, C, D, o, q, E, F i
	var c, g, r, G, s, h i
	var f, H, t j
	w = m.G0
	d = w - 32
	m.G0 = d
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	l = *I(p.Add(a, v(u(l3))+24))
	if k == l {
		goto a
	}
	if u(k-l) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = x
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	h = n
c:
	m.G0 = d + 32
	return h
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 160, z, 9685386)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	C = *I(p.Add(a, v(u(l3))+20))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C+D<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = F
	G = 8
	*B(p.Add(a, v(u(c))+98)) = b(G)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	H = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	t = H * 21
	if base.I32_wrap_i64(j(v(t)>>32)) != 0 {
		goto e
	}
	s = base.I32_wrap_i64(t)
f:
	*I(p.Add(a, v(u(c))+80)) = s
	*I(p.Add(a, u(c))) = 10028196
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn19635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, d, w, l, n, o, x, y, g, z, A, C, q, r, D, E i
	var c, h, e, s, k i
	var f j
	t = m.G0
	d = t - 32
	m.G0 = d
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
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
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = w
	o = 0
	Fn52178(m, 1582, o, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	k = o
c:
	m.G0 = d + 32
	return k
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = Fn9693(m, 208, y, 9685386)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if g == 0 {
		k = g
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	A = *I(p.Add(a, v(u(l3))+20))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	q = 2
	r = *I(p.Add(a, v(u(l3))+24))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(A+C<<(uint(q)%32)+i(u(r)>>6)&67108860)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+r&255<<(uint(q)%32))), 0, 4)))
	c = Fn12992(m, g, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	h = 1
	*I(p.Add(a, v(u(c))+136)) = h
	*B(p.Add(a, v(u(c))+132)) = b(h)
	*I(p.Add(a, v(u(c))+128)) = h
	e = 0
	*I(p.Add(a, v(u(c))+112)) = e
	*I(p.Add(a, v(u(c))+120)) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4))) = 4
	*B(p.Add(a, v(u(c))+196)) = b(e)
	*I(p.Add(a, v(u(c))+192)) = e
	s = 15060140
	*I(p.Add(a, v(u(c))+188)) = s
	*J(p.Add(a, v(u(c))+180)) = f
	*B(p.Add(a, v(u(c))+176)) = b(e)
	*I(p.Add(a, v(u(c))+172)) = e
	*I(p.Add(a, v(u(c))+168)) = s
	*J(p.Add(a, v(u(c))+160)) = f
	*I(p.Add(a, u(c))) = 10061672
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 1))) = b(h)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 205, 1))) = b(e)
	*I(p.Add(a, u(c))) = 10139172
	k = g
	goto c
b:
	return 0
}
func Fn19705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, c, n, o, q, g, r, s, e, t, d, w, x, h, f i
	var k j
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	q = *I(p.Add(a, v(u(l3))+24))
	if (o-q)&-2 == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = n
	g = 0
	Fn52178(m, 1582, g, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = g
b:
	m.G0 = c + 32
	return f
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 168, s, 9685386)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e == 0 {
		f = e
		goto b
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = k
	d = Fn11999(m, e, c+16, l3)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = 8
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(x)
		*I(p.Add(a, u(d))) = 10180772
		h = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4))) = h
		*B(p.Add(a, v(u(d))+104)) = b(h)
		*J(p.Add(a, v(u(d))+48)) = 4294967301
		*I(p.Add(a, v(u(d))+44)) = 15078284
		*I(p.Add(a, v(u(d))+80)) = 1
		f = e
		goto b
	}
a:
	return 0
}
func Fn19724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, d, w, l, n, o, x, y, g, z, A, C, q, r, D, E i
	var c, h, e, s, k i
	var f j
	t = m.G0
	d = t - 32
	m.G0 = d
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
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
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = w
	o = 0
	Fn52178(m, 1582, o, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	k = o
c:
	m.G0 = d + 32
	return k
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = Fn9693(m, 208, y, 9685386)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if g == 0 {
		k = g
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	A = *I(p.Add(a, v(u(l3))+20))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	q = 2
	r = *I(p.Add(a, v(u(l3))+24))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(A+C<<(uint(q)%32)+i(u(r)>>6)&67108860)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+r&255<<(uint(q)%32))), 0, 4)))
	c = Fn12992(m, g, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	h = 1
	*I(p.Add(a, v(u(c))+136)) = h
	*B(p.Add(a, v(u(c))+132)) = b(h)
	*I(p.Add(a, v(u(c))+128)) = h
	e = 0
	*I(p.Add(a, v(u(c))+112)) = e
	*I(p.Add(a, v(u(c))+120)) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4))) = 5
	*B(p.Add(a, v(u(c))+196)) = b(e)
	*I(p.Add(a, v(u(c))+192)) = e
	s = 15060140
	*I(p.Add(a, v(u(c))+188)) = s
	*J(p.Add(a, v(u(c))+180)) = f
	*B(p.Add(a, v(u(c))+176)) = b(e)
	*I(p.Add(a, v(u(c))+172)) = e
	*I(p.Add(a, v(u(c))+168)) = s
	*J(p.Add(a, v(u(c))+160)) = f
	*I(p.Add(a, u(c))) = 10061672
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 1))) = b(e)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 205, 1))) = b(h)
	*I(p.Add(a, u(c))) = 10145452
	k = g
	goto c
b:
	return 0
}
func Fn19733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, d, x, k, l, n, y, z, e, A, C, D, o, q, E, F i
	var c, g, r, G, s, h i
	var f, H, t j
	w = m.G0
	d = w - 32
	m.G0 = d
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	l = *I(p.Add(a, v(u(l3))+24))
	if k == l {
		goto a
	}
	if u(k-l) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = x
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	h = n
c:
	m.G0 = d + 32
	return h
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 160, z, 9685386)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	C = *I(p.Add(a, v(u(l3))+20))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C+D<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = F
	G = 8
	*B(p.Add(a, v(u(c))+98)) = b(G)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	H = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	t = H * 21
	if base.I32_wrap_i64(j(v(t)>>32)) != 0 {
		goto e
	}
	s = base.I32_wrap_i64(t)
f:
	*I(p.Add(a, v(u(c))+80)) = s
	*I(p.Add(a, u(c))) = 9856424
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn19737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, d, x, k, l, n, y, z, e, A, C, D, o, q, E, F i
	var c, g, r, G, s, h i
	var f, H, t j
	w = m.G0
	d = w - 32
	m.G0 = d
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	l = *I(p.Add(a, v(u(l3))+24))
	if k == l {
		goto a
	}
	if u(k-l) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = x
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	h = n
c:
	m.G0 = d + 32
	return h
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 160, z, 9685386)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	C = *I(p.Add(a, v(u(l3))+20))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C+D<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = F
	G = 8
	*B(p.Add(a, v(u(c))+98)) = b(G)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	H = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	t = H * 21
	if base.I32_wrap_i64(j(v(t)>>32)) != 0 {
		goto e
	}
	s = base.I32_wrap_i64(t)
f:
	*I(p.Add(a, v(u(c))+80)) = s
	*I(p.Add(a, u(c))) = 9869812
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn19978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, d, x, k, l, n, y, z, e, A, C, D, o, q, E, F i
	var c, g, r, G, s, h i
	var f, H, t j
	w = m.G0
	d = w - 32
	m.G0 = d
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	l = *I(p.Add(a, v(u(l3))+24))
	if k == l {
		goto a
	}
	if u(k-l) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = x
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	h = n
c:
	m.G0 = d + 32
	return h
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 160, z, 9685386)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	C = *I(p.Add(a, v(u(l3))+20))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C+D<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = F
	G = 8
	*B(p.Add(a, v(u(c))+98)) = b(G)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	H = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	t = H * 21
	if base.I32_wrap_i64(j(v(t)>>32)) != 0 {
		goto e
	}
	s = base.I32_wrap_i64(t)
f:
	*I(p.Add(a, v(u(c))+80)) = s
	*I(p.Add(a, u(c))) = 9796144
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn19982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, d, x, k, l, n, y, z, e, A, C, D, o, q, E, F i
	var c, g, r, G, s, h i
	var f, H, t j
	w = m.G0
	d = w - 32
	m.G0 = d
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	l = *I(p.Add(a, v(u(l3))+24))
	if k == l {
		goto a
	}
	if u(k-l) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = x
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	h = n
c:
	m.G0 = d + 32
	return h
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 160, z, 9685386)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	C = *I(p.Add(a, v(u(l3))+20))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C+D<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = F
	G = 8
	*B(p.Add(a, v(u(c))+98)) = b(G)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	H = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	t = H * 21
	if base.I32_wrap_i64(j(v(t)>>32)) != 0 {
		goto e
	}
	s = base.I32_wrap_i64(t)
f:
	*I(p.Add(a, v(u(c))+80)) = s
	*I(p.Add(a, u(c))) = 9782952
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn19984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, d, x, k, l, n, y, z, e, A, C, D, o, q, E, F i
	var c, g, r, G, s, h i
	var f, H, t j
	w = m.G0
	d = w - 32
	m.G0 = d
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	l = *I(p.Add(a, v(u(l3))+24))
	if k == l {
		goto a
	}
	if u(k-l) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = x
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	h = n
c:
	m.G0 = d + 32
	return h
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 160, z, 9685386)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	C = *I(p.Add(a, v(u(l3))+20))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C+D<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = F
	G = 8
	*B(p.Add(a, v(u(c))+98)) = b(G)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	H = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	t = H * 21
	if base.I32_wrap_i64(j(v(t)>>32)) != 0 {
		goto e
	}
	s = base.I32_wrap_i64(t)
f:
	*I(p.Add(a, v(u(c))+80)) = s
	*I(p.Add(a, u(c))) = 9783724
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn20004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, d, x, k, l, n, y, z, e, A, C, D, o, q, E, F i
	var c, g, r, G, s, h i
	var f, H, t j
	w = m.G0
	d = w - 32
	m.G0 = d
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	l = *I(p.Add(a, v(u(l3))+24))
	if k == l {
		goto a
	}
	if u(k-l) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = x
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	h = n
c:
	m.G0 = d + 32
	return h
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 160, z, 9685386)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	C = *I(p.Add(a, v(u(l3))+20))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C+D<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = F
	G = 8
	*B(p.Add(a, v(u(c))+98)) = b(G)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	H = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	t = H * 21
	if base.I32_wrap_i64(j(v(t)>>32)) != 0 {
		goto e
	}
	s = base.I32_wrap_i64(t)
f:
	*I(p.Add(a, v(u(c))+80)) = s
	*I(p.Add(a, u(c))) = 9861168
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn20122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, e, o, f, q, r, s, t, g, w, x, c, y, z i
	var A, d i
	var h j
	l = m.G0
	b = l - 48
	m.G0 = b
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if n != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l1))+v(k[11])))
	if e == 512 {
		goto a
	}
	if e == 1024 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = o
	f = 0
	Fn52178(m, 3566, f, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	d = f
c:
	m.G0 = b + 48
	return d
a:
	if l3 == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	s = *I(p.Add(a, v(u(l3))+24))
	if u(r-s) < 2 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = t
	g = 0
	Fn52178(m, 1582, g, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		d = g
		goto c
	}
b:
	return 0
d:
	x = *I(p.Add(a, v(u(l1))+12))
	c = Fn9693(m, 160, x, 9685386)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if c == 0 {
		d = c
		goto c
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = h
	z = Fn11999(m, c, b+32, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = 10100820
	d = c
	goto c
}
func Fn20124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, e, o, f, q, r, s, t, g, w, x, c, y, z i
	var A, d i
	var h j
	l = m.G0
	b = l - 48
	m.G0 = b
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if n != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l1))+v(k[11])))
	if e == 512 {
		goto a
	}
	if e == 1024 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = o
	f = 0
	Fn52178(m, 3566, f, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	d = f
c:
	m.G0 = b + 48
	return d
a:
	if l3 == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	s = *I(p.Add(a, v(u(l3))+24))
	if u(r-s) < 2 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = t
	g = 0
	Fn52178(m, 1582, g, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		d = g
		goto c
	}
b:
	return 0
d:
	x = *I(p.Add(a, v(u(l1))+12))
	c = Fn9693(m, 160, x, 9685386)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if c == 0 {
		d = c
		goto c
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = h
	z = Fn11999(m, c, b+32, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = 10101608
	d = c
	goto c
}
func Fn20158(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, e, l, n, o, q, r, c, s, t, f, w, x, y, z i
	var A, C, D, h, E, F, G, g, H, J, K, L, d i
	j = Fn20142(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		d = 1
		goto b
	}
	e = 1
	l = Fn12006(m, l0, l1, 2, 4, e, 8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		d = e
		goto b
	}
	o = Fn12007(m, l0, 4, 5)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		d = e
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	if t == 5 {
		goto d
	}
	f = s
e:
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 84, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		h = f
		goto f
	}
	A = *I(p.Add(a, v(u(c))+44))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 88, 4)))
	D = base.I32_div_u_s(f, C)
	h = D
f:
	E = 31
	*B(p.Add(a, v(u(l0))+104)) = b(E)
	F = *I(p.Add(a, v(u(l0))+44))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 88, 4)))
	g = G * h
	*I(p.Add(a, v(u(l0))+80)) = g
	if 65535 < u(g) {
		goto g
	}
	H = 15
	*B(p.Add(a, v(u(l0))+98)) = b(H)
c:
	L = 1
	*B(p.Add(a, v(u(l0))+105)) = b(L)
	d = 0
b:
	return d
a:
	return 0
d:
	f = 22
	goto e
g:
	if !(16777215 < u(g)) {
		J = 250
		*B(p.Add(a, v(u(l0))+98)) = b(J)
		goto c
	}
	K = 251
	*B(p.Add(a, v(u(l0))+98)) = b(K)
	goto c
}
func Fn20239(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, h, j, e, k, c, l, n, f, o i
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))))
	if g != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+212)) = d
		*B(p.Add(a, v(u(l0))+216)) = b(d)
		h = *I(p.Add(a, v(u(l0))+200))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+200)) = 0
	}
	*I(p.Add(a, u(l0))) = 10183180
	j = i(*B(p.Add(a, v(u(l0))+196)))
	if j != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+192)) = e
		*B(p.Add(a, v(u(l0))+196)) = b(e)
		k = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, k)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	c = *I(p.Add(a, v(u(l0))+160))
	if c == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+164)) = c
		l = *I(p.Add(a, v(u(l0))+168))
		Fn9018(m, c, l-c)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 9948048
	n = i(*B(p.Add(a, v(u(l0))+40)))
	if n != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l0))+36)) = f
		*B(p.Add(a, v(u(l0))+40)) = b(f)
		o = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, o)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn20242(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, h, j, e, k, c, l, n, f, o i
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))))
	if g != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+212)) = d
		*B(p.Add(a, v(u(l0))+216)) = b(d)
		h = *I(p.Add(a, v(u(l0))+200))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+200)) = 0
	}
	*I(p.Add(a, u(l0))) = 10183180
	j = i(*B(p.Add(a, v(u(l0))+196)))
	if j != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+192)) = e
		*B(p.Add(a, v(u(l0))+196)) = b(e)
		k = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, k)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	c = *I(p.Add(a, v(u(l0))+160))
	if c == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+164)) = c
		l = *I(p.Add(a, v(u(l0))+168))
		Fn9018(m, c, l-c)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 9948048
	n = i(*B(p.Add(a, v(u(l0))+40)))
	if n != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l0))+36)) = f
		*B(p.Add(a, v(u(l0))+40)) = b(f)
		o = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, o)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn20287(m *base.Module, l0 int32) int64 {
	a := m.M
	var q, b, r, e, s, t, w, x, d, y, z, c, f, g, h, k i
	var A, B i
	var C, l, n, o j
	q = m.G0
	b = q - 16
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 732, 4)))
	m.T0[t].(func(*base.Module, i, i))(m, e, b+4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(b))+8))
	c = *I(p.Add(a, v(u(b))+4))
	f = z - c
	if f != 12 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	h = 1
	if u(h) < u(g) {
		goto c
	}
	k = h
d:
	n = base.I64_extend_i32_u(k)
e:
	*I(p.Add(a, v(u(b))+8)) = c
	B = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, c, B-c)
	a = m.M
	o = n
f:
	m.G0 = b + 16
	return o
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if d == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9018(m, d, y-d)
	a = m.M
g:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return 0
b:
	A = base.I32_div_s(f, i(12))
	l = base.I64_extend_i32_u(A)
	if c == 0 {
		o = l
		goto f
	}
	n = l
	goto e
c:
	k = g
	goto d
}
func Fn20614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, o, q, r, e, s, f, c, g i
	var t, d, w, x, h, y, z, A, k, C, l, D, b j
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, l0, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q == 0 {
		goto d
	}
	e = l0 + l3*24 + -304
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	d = j(1) << (uint(base.I64_extend_i32_u(l3)) % 64)
	if t&d != 0 {
		g = l0
		goto e
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3<<3)), 14775924, 1))))
	if s != 1 {
		goto b
	}
	f = l0
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if w&d == 0 {
		f = c
		goto f
	}
	g = c
e:
	x = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	if x&d == 0 {
		goto b
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	if h != 0 {
		goto g
	}
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	b = y | z
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = b
d:
	return
c:
	return
b:
	l = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	if base.B2i32(l == 0) == 0 {
		goto h
	}
	b = 0
	goto a
g:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	k = A | h
	*J(p.Add(a, u(l1))) = k
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	b = C & k
	goto a
h:
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	b = D & (l ^ -1)
	goto a
}
func Fn21663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, h, j, k, c, l, d, n, o, q, b, r, s, t i
	e = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	if l1 == f {
		goto b
	}
	g = Fn21541(m, l0, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
b:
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
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 0
	return 1
a:
	return 0
c:
	n = Fn52150(m, c, 8)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = n
		goto d
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	*I(p.Add(a, v(u(l0))+144)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	*I(p.Add(a, v(u(l0))+148)) = t + 1
	return 0
}
func Fn21977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, j, k, l, n, o, b, q, r, s, t, f, g, w i
	var x, y, z, A, C, D, E, F, G, H, J, K, L, N, d i
	_ = s
	h = m.G0
	c = h - 16
	m.G0 = c
	e = 1
	j = Fn13023(m, l0, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		d = e
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	n = Fn10068(m, l, l1, c+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		d = e
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	q = *I(p.Add(a, v(u(l0))+124))
	r = *I(p.Add(a, v(u(l0))+128))
	s = Fn28764(m, b+24, q, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	g = *I(p.Add(a, v(u(b))+24))
	w = *I(p.Add(a, v(u(b))+28))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i) i)(m, f, g, g+w)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 88, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = z * D
	E = i(*B(p.Add(a, v(u(b))+52)))
	if E&2 != 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 1752, 4)))
	H = *I(p.Add(a, v(u(l0))+124))
	J = *I(p.Add(a, v(u(l0))+128))
	K = Fn65623(m, G, H, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(b))+52))
	*I(p.Add(a, v(u(b))+52)) = K | N
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = b
	d = 0
b:
	m.G0 = c + 16
	return d
a:
	return 0
}
func Fn22312(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, B, c, b, q, C, h, D, r, s, f, g, E, k, j, t i
	var F, l, n, G, o, w, H, x, J, y, K, z, A, d i
	e = Fn12247(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	q = base.I32_popcnt(b)
	if 1 < u(q) {
		goto e
	}
	h = (b + -1) & e
b:
	D = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D+h<<2)), 0, 4)))
	if r == 0 {
		d = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		d = c
		goto a
	}
	f = s
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == e {
		goto g
	}
	if 1 < u(q) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	A = *I(p.Add(a, u(f)))
	if A != 0 {
		f = A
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
	C = base.I32_rem_u_s(e, b)
	h = C
	goto b
g:
	j = f + 8
	t = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	if l < t {
		goto j
	}
	n = l
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto l
	}
	w = o
m:
	if n != w {
		z = t
		goto n
	}
	H = *I(p.Add(a, u(j)))
	if l < 0 {
		goto o
	}
	x = j
p:
	J = *I(p.Add(a, u(l1)))
	if o < 0 {
		goto q
	}
	y = l1
r:
	K = Fn9463(m, x, y, n)
	a = m.M
	z = base.B2i32(K == 0)
n:
	if z == 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	E = base.I32_rem_u_s(g, b)
	k = E
	goto c
j:
	n = F
	goto k
l:
	w = G
	goto m
o:
	x = H
	goto p
q:
	y = J
	goto r
}
func Fn22318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, q, c, d, e, r, g, s, t, w, x, y, z, A, C, h i
	var k, f, l, n i
	var D, E j
	_ = z
	o = 0
	q = m.G0
	c = q - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l3
	*I(p.Add(a, v(u(c))+24)) = l3
	*B(p.Add(a, v(u(c))+20)) = b(o)
	*I(p.Add(a, v(u(c))+8)) = l0
	*I(p.Add(a, v(u(c))+16)) = c + 28
	*I(p.Add(a, v(u(c))+12)) = c + 24
	if l1 == l2 {
		n = l3
		goto a
	}
	d = l1
	e = l3
b:
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(d+11)), 0, 1))))
	if r < 0 {
		goto c
	}
	D = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = D
	g = 8
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+g)), 0, 4))) = s
	h = e
d:
	k = 12
	f = h + k
	*I(p.Add(a, v(u(c))+28)) = f
	l = d + k
	if l != l2 {
		d = l
		e = f
		goto b
	}
	n = f
a:
	m.G0 = c + 32
	return n
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	Fn7948(m, e, t, w)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		C = *I(p.Add(a, v(u(c))+28))
		h = C
		goto d
	}
	y = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = Fn16338(m, c+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
e:
	return 0
}
func Fn22590(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, o, g, q, r, s, h, t, w, x, y, z, A, C, D i
	var j, E, c, d, k, F, G, e, H, f i
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if l != 0 {
		goto c
	}
	n = *I(p.Add(a, v(u(l0))+36))
	if n != 0 {
		goto e
	}
	o = *I(p.Add(a, v(u(l0))+8))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	m.T0[r].(func(*base.Module, i, i, i))(m, g, 128, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
f:
	return 1
b:
	return f
d:
	D = 1
	*B(p.Add(a, v(u(l0))+33)) = b(D)
	j = *I(p.Add(a, v(u(l0))+20))
	if j != 0 {
		goto g
	}
	return 0
c:
	z = i(*B(p.Add(a, v(u(l0))+33)))
	if z != 0 {
		goto d
	}
	A = Fn22589(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A == 0 {
		goto d
	}
	goto f
e:
	h = 1
	t = i(*B(p.Add(a, v(u(l0))+34)))
	if t != h {
		goto h
	}
	w = Fn22589(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		f = h
		goto b
	}
h:
	y = 1
	*B(p.Add(a, v(u(l0))+40)) = b(y)
	goto c
a:
	return 0
g:
	E = *I(p.Add(a, v(u(l0))+16))
	c = E
	d = j<<2 + -4
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	e = m.T0[G].(func(*base.Module, i) i)(m, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if e != 0 {
		f = e
		goto b
	}
	if d != 0 {
		c = c + 4
		d = d + -4
		goto i
	}
	f = e
	goto b
}
func Fn22801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, h, j, e, f, k, o, q, r, s, d, l, g, t, w, x i
	var y, c i
	n = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4))) = l1
	h = l0 + 12
	j = *I(p.Add(a, v(u(l0))+20))
	e = *I(p.Add(a, v(u(l0))+16))
	f = l1 * 40
	if u(j-e) < u(f) {
		goto a
	}
	k = e + f
	*I(p.Add(a, v(u(l0))+16)) = k
	d = k
	l = j
	g = e
b:
	t = 1
	*B(p.Add(a, v(u(l0))+80)) = b(t)
	*I(p.Add(a, v(u(l0))+76)) = g
	*I(p.Add(a, v(u(l0))+72)) = g
	if u(l-d) < 16 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+16)) = d + 16
	c = d
d:
	if c == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 0
	*I(p.Add(a, v(u(c))+4)) = c
e:
	*I(p.Add(a, v(u(l0))+56)) = c
	return 0
a:
	o = Fn52150(m, h, f)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *I(p.Add(a, v(u(l0))+20))
		s = *I(p.Add(a, v(u(l0))+16))
		d = s
		l = r
		g = o
		goto b
	}
f:
	return 0
c:
	w = Fn52150(m, h, 16)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		c = w
		goto d
	}
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn23131(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, B, c, b, q, C, h, D, r, s, f, g, E, k, j, t i
	var F, l, n, G, o, w, H, x, J, y, K, z, A, d i
	e = Fn12247(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	q = base.I32_popcnt(b)
	if 1 < u(q) {
		goto e
	}
	h = (b + -1) & e
b:
	D = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D+h<<2)), 0, 4)))
	if r == 0 {
		d = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		d = c
		goto a
	}
	f = s
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == e {
		goto g
	}
	if 1 < u(q) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	A = *I(p.Add(a, u(f)))
	if A != 0 {
		f = A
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
	C = base.I32_rem_u_s(e, b)
	h = C
	goto b
g:
	j = f + 8
	t = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	if l < t {
		goto j
	}
	n = l
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto l
	}
	w = o
m:
	if n != w {
		z = t
		goto n
	}
	H = *I(p.Add(a, u(j)))
	if l < 0 {
		goto o
	}
	x = j
p:
	J = *I(p.Add(a, u(l1)))
	if o < 0 {
		goto q
	}
	y = l1
r:
	K = Fn9463(m, x, y, n)
	a = m.M
	z = base.B2i32(K == 0)
n:
	if z == 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	E = base.I32_rem_u_s(g, b)
	k = E
	goto c
j:
	n = F
	goto k
l:
	w = G
	goto m
o:
	x = H
	goto p
q:
	y = J
	goto r
}
func Fn23177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, d, n, e, o, c, j, k, q, r, f, l, s, g, t, w i
	var x i
	_ = n
	if l1 == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = i(*S(p.Add(a, v(u(l0))+11)))
	n = base.B2i32(d < 0)
	if d < 0 {
		goto b
	}
	e = 10
c:
	o = *I(p.Add(a, v(u(l0))+4))
	if d < 0 {
		goto d
	}
	c = d
e:
	if u(e-c) < u(l1) {
		goto f
	}
	f = c + l1
	l = i(u(h) >> 24)
g:
	s = *I(p.Add(a, u(l0)))
	if base.I32_extend8_s(l) < 0 {
		goto h
	}
	g = l0
i:
	if l1 == 0 {
		goto j
	}
	base.MemoryFill(m, g+c, l2, l1)
j:
	t = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < t {
		goto k
	}
	*I(p.Add(a, v(u(l0))+4)) = f
l:
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g+f)), 0, 1))) = b(x)
a:
	return l0
f:
	j = c + l1
	k = 0
	Fn23176(m, l0, e, j-e, c, c, k, k)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto m
	}
	*I(p.Add(a, v(u(l0))+4)) = c
	r = i(*B(p.Add(a, v(u(l0))+11)))
	f = j
	l = r
	goto g
b:
	e = h&2147483647 + -1
	goto c
d:
	c = o
	goto e
m:
	return 0
h:
	g = s
	goto i
k:
	w = f & 127
	*B(p.Add(a, v(u(l0))+11)) = b(w)
	goto l
}
func Fn23242(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, h, d, j, k, l, c, n, e, o, q, r, b, s, t i
	var w i
	f = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1352, 4)))
	if u(g) <= u(l1) {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+1348))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h+l1<<2)), 0, 4)))
	if d == 0 {
		goto a
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 1))))
	if j != 0 {
		goto a
	}
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = *I(p.Add(a, v(u(c))+4))
	if u(n-e) < 8 {
		goto b
	}
	*I(p.Add(a, v(u(c))+4)) = e + 8
	b = e
c:
	if b == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = d
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(b))) = s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if t != l2 {
		goto d
	}
	*I(p.Add(a, v(u(l2))+4)) = b
d:
	*I(p.Add(a, u(l2))) = b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, v(u(l2))+8)) = w + 1
a:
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
	m.G0 = f
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return
}
func Fn23301(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, o, q, P, Q, R, r, S, s, T, t, V, W, e, X, Y i
	var w, Z, aa, x, ab, ac, y, z, A, ad, f, ae, g, C, d, D i
	var af, k, E, l, ag, ah, ai i
	var aj, c, F, G, K, n, L, N j
	_ = Z
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	o = *I(p.Add(a, v(u(l2))+4))
	q = o + 25
	if u(q) <= u(O) {
		r = o
		goto a
	}
	P = Fn28751(m, l2, q, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P != 0 {
		goto c
	}
	R = *I(p.Add(a, v(u(l2))+4))
	r = R
a:
	S = *I(p.Add(a, u(l2)))
	s = S + r
	T = 0
	aj = *J(p.Add(a, base.MemoryEA(m, 0, 1516292, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = aj
	t = 8
	V = i(*B(p.Add(a, base.MemoryEA(m, 0, 1516300, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(s+t)), 0, 1))) = b(V)
	W = *I(p.Add(a, v(u(l2))+4))
	e = W + t
	*I(p.Add(a, v(u(l2))+4)) = e
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if X == T {
		goto d
	}
	Y = *I(p.Add(a, u(l2)))
	w = Y + e
	Z = 0
	aa = i(*H(p.Add(a, base.MemoryEA(m, 0, 1550292, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))) = h(aa)
	x = 2
	ab = i(*B(p.Add(a, base.MemoryEA(m, 0, 1550294, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(w+x)), 0, 1))) = b(ab)
	ac = *I(p.Add(a, v(u(l2))+4))
	y = ac + x
	*I(p.Add(a, v(u(l2))+4)) = y
	z = l0 + 40
	A = y
e:
	c = j(*U(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))))
	ad = *I(p.Add(a, u(l2)))
	f = ad + A
	ae = m.G0
	g = ae - 16
	m.G0 = g
	if !(-1 < c) {
	}
	C = Fn65655(m, g+15, c)
	a = m.M
	d = f + C
	if C&1 != 0 {
		goto f
	}
	k = d
	K = c
g:
	if u(k) <= u(f) {
		goto h
	}
	E = k
	n = K
i:
	l = E + -2
	L = 100
	N = base.I64_div_u_s(n, L)
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(n-N*L)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))) = h(ag)
	if u(f) < u(l) {
		E = l
		n = N
		goto i
	}
h:
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(ah)
	m.G0 = g + 16
	ai = *I(p.Add(a, u(l2)))
	*I(p.Add(a, v(u(l2))+4)) = d - ai
c:
	return
b:
	return
d:
	z = l0 + 48
	A = e
	goto e
f:
	D = d + -1
	F = 10
	G = base.I64_div_u_s(c, F)
	af = base.I32_wrap_i64(c-G*F) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(af)
	k = D
	K = G
	goto g
}
func Fn23904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, B, c, b, q, C, h, D, r, s, f, g, E, k, j, t i
	var F, l, n, G, o, w, H, x, J, y, K, z, A, d i
	e = Fn12247(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	q = base.I32_popcnt(b)
	if 1 < u(q) {
		goto e
	}
	h = (b + -1) & e
b:
	D = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D+h<<2)), 0, 4)))
	if r == 0 {
		d = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		d = c
		goto a
	}
	f = s
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == e {
		goto g
	}
	if 1 < u(q) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	A = *I(p.Add(a, u(f)))
	if A != 0 {
		f = A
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
	C = base.I32_rem_u_s(e, b)
	h = C
	goto b
g:
	j = f + 8
	t = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	if l < t {
		goto j
	}
	n = l
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto l
	}
	w = o
m:
	if n != w {
		z = t
		goto n
	}
	H = *I(p.Add(a, u(j)))
	if l < 0 {
		goto o
	}
	x = j
p:
	J = *I(p.Add(a, u(l1)))
	if o < 0 {
		goto q
	}
	y = l1
r:
	K = Fn9463(m, x, y, n)
	a = m.M
	z = base.B2i32(K == 0)
n:
	if z == 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	E = base.I32_rem_u_s(g, b)
	k = E
	goto c
j:
	n = F
	goto k
l:
	w = G
	goto m
o:
	x = H
	goto p
q:
	y = J
	goto r
}
func Fn23911(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, B, c, b, q, C, h, D, r, s, f, g, E, k, j, t i
	var F, l, n, G, o, w, H, x, J, y, K, z, A, d i
	e = Fn12247(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	q = base.I32_popcnt(b)
	if 1 < u(q) {
		goto e
	}
	h = (b + -1) & e
b:
	D = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D+h<<2)), 0, 4)))
	if r == 0 {
		d = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		d = c
		goto a
	}
	f = s
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if e == g {
		goto g
	}
	if 1 < u(q) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	A = *I(p.Add(a, u(f)))
	if A != 0 {
		f = A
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
	C = base.I32_rem_u_s(e, b)
	h = C
	goto b
g:
	j = f + 8
	t = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	if l < t {
		goto j
	}
	n = l
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto l
	}
	w = o
m:
	if n != w {
		z = t
		goto n
	}
	H = *I(p.Add(a, u(j)))
	if l < 0 {
		goto o
	}
	x = j
p:
	J = *I(p.Add(a, u(l1)))
	if o < 0 {
		goto q
	}
	y = l1
r:
	K = Fn9463(m, x, y, n)
	a = m.M
	z = base.B2i32(K == 0)
n:
	if z == 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	E = base.I32_rem_u_s(g, b)
	k = E
	goto c
j:
	n = F
	goto k
l:
	w = G
	goto m
o:
	x = H
	goto p
q:
	y = J
	goto r
}
func Fn23946(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, B, c, b, q, C, h, D, r, s, f, g, E, k, j, t i
	var F, l, n, G, o, w, H, x, J, y, K, z, A, d i
	e = Fn12247(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	q = base.I32_popcnt(b)
	if 1 < u(q) {
		goto e
	}
	h = (b + -1) & e
b:
	D = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D+h<<2)), 0, 4)))
	if r == 0 {
		d = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		d = c
		goto a
	}
	f = s
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == e {
		goto g
	}
	if 1 < u(q) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	A = *I(p.Add(a, u(f)))
	if A != 0 {
		f = A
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
	C = base.I32_rem_u_s(e, b)
	h = C
	goto b
g:
	j = f + 8
	t = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	if l < t {
		goto j
	}
	n = l
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto l
	}
	w = o
m:
	if n != w {
		z = t
		goto n
	}
	H = *I(p.Add(a, u(j)))
	if l < 0 {
		goto o
	}
	x = j
p:
	J = *I(p.Add(a, u(l1)))
	if o < 0 {
		goto q
	}
	y = l1
r:
	K = Fn9463(m, x, y, n)
	a = m.M
	z = base.B2i32(K == 0)
n:
	if z == 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	E = base.I32_rem_u_s(g, b)
	k = E
	goto c
j:
	n = F
	goto k
l:
	w = G
	goto m
o:
	x = H
	goto p
q:
	y = J
	goto r
}
func Fn24160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, t, w, x, d, h, y, z, A, B, C, D, E i
	var F, e, f, c, j, g, G, l, H, n, o, J i
	_ = C
	q = m.G0
	b = q - 1040
	m.G0 = b
	r = Fn16390(m, l0, 20000, b+528)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
	d = 9359917
	h = 1
f:
	y = Fn9478(m, d)
	a = m.M
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1736, 4)))
	A = Fn25226(m, b+12, 512, d, y, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 524, 4))) = A
	C = Fn9444(m, b+528, 512, l2, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 52, 4)))
	e = 1064
	f = 0
	c = -40
g:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[12]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[13]))), 0, 4)))
	if e < g {
		goto b
	}
	if j+g <= e {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	l = 2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+(e-g)<<(uint(l)%32)+f<<(uint(l)%32))), 0, 4)))
	o = H
h:
	*I(p.Add(a, v(u(b))+8)) = h
	*I(p.Add(a, v(u(b))+4)) = b + 12
	*I(p.Add(a, u(b))) = b + 528
	Fn52179(m, 1064, o, 0, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	m.G0 = b + 1040
	return
a:
	return
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6384, 4)))
	w = Fn25489(m, t+4, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = l1
	h = w
	goto f
c:
	o = 433701
	goto h
b:
	n = c + 4
	if n != 0 {
		f = j + f
		c = n
		goto g
	}
	goto c
	goto c
}
func Fn24269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, t, n, o, c, d, w, g, h, x, y, e, j, z, k, l i
	var q, A, r, s, f, B, C i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != t {
		f = b
		goto a
	}
	n = b << 1
	o = 20
	if u(o) < u(n) {
		goto b
	}
	c = o
c:
	if u(c) <= u(b) {
		f = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = c << 2
	if u(w-g) < u(h) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	e = g
e:
	if e != 0 {
		goto f
	}
	return 1
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+f<<2)), 0, 4))) = C
	return 0
b:
	c = n
	goto c
d:
	x = Fn52150(m, d, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto e
	}
	return 0
f:
	j = *I(p.Add(a, v(u(l0))+8))
	if j == 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+4))
	k = z
	l = e
	q = j
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = A
	r = 4
	s = q + -1
	if s != 0 {
		k = k + r
		l = l + r
		q = s
		goto h
	}
g:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	f = j
	goto a
}
func Fn24271(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, w, o, q, c, d, x, g, h, y, z, e, k, A, l, n i
	var r, s, t, f, B i
	var C, D j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != w {
		f = b
		goto a
	}
	o = b << 1
	q = 20
	if u(q) < u(o) {
		goto b
	}
	c = q
c:
	if u(c) <= u(b) {
		f = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = c << 3
	if u(x-g) < u(h) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	e = g
e:
	if e != 0 {
		goto f
	}
	return 1
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	B = *I(p.Add(a, v(u(l0))+4))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(B+f<<3)), 0, 8))) = D
	return 0
b:
	c = o
	goto c
d:
	y = Fn52150(m, d, h)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		e = y
		goto e
	}
	return 0
f:
	k = *I(p.Add(a, v(u(l0))+8))
	if k == 0 {
		goto g
	}
	A = *I(p.Add(a, v(u(l0))+4))
	l = A
	n = e
	r = k
h:
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = C
	s = 8
	t = r + -1
	if t != 0 {
		l = l + s
		n = n + s
		r = t
		goto h
	}
g:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	f = k
	goto a
}
func Fn24286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, t, n, o, c, d, w, g, h, x, y, e, j, z, k, l i
	var q, A, r, s, f, B, C i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != t {
		f = b
		goto a
	}
	n = b << 1
	o = 20
	if u(o) < u(n) {
		goto b
	}
	c = o
c:
	if u(c) <= u(b) {
		f = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = c << 2
	if u(w-g) < u(h) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	e = g
e:
	if e != 0 {
		goto f
	}
	return 1
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+f<<2)), 0, 4))) = C
	return 0
b:
	c = n
	goto c
d:
	x = Fn52150(m, d, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto e
	}
	return 0
f:
	j = *I(p.Add(a, v(u(l0))+8))
	if j == 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+4))
	k = z
	l = e
	q = j
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = A
	r = 4
	s = q + -1
	if s != 0 {
		k = k + r
		l = l + r
		q = s
		goto h
	}
g:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	f = j
	goto a
}
func Fn24287(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, t, n, o, c, d, w, g, h, x, y, e, j, z, k, l i
	var q, A, r, s, f, B, C i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != t {
		f = b
		goto a
	}
	n = b << 1
	o = 20
	if u(o) < u(n) {
		goto b
	}
	c = o
c:
	if u(c) <= u(b) {
		f = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = c << 2
	if u(w-g) < u(h) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	e = g
e:
	if e != 0 {
		goto f
	}
	return 1
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+f<<2)), 0, 4))) = C
	return 0
b:
	c = n
	goto c
d:
	x = Fn52150(m, d, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto e
	}
	return 0
f:
	j = *I(p.Add(a, v(u(l0))+8))
	if j == 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+4))
	k = z
	l = e
	q = j
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = A
	r = 4
	s = q + -1
	if s != 0 {
		k = k + r
		l = l + r
		q = s
		goto h
	}
g:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	f = j
	goto a
}
func Fn24293(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, t, n, o, c, d, w, g, h, x, y, e, j, z, k, l i
	var q, A, r, s, f, B, C i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != t {
		f = b
		goto a
	}
	n = b << 1
	o = 20
	if u(o) < u(n) {
		goto b
	}
	c = o
c:
	if u(c) <= u(b) {
		f = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = c << 2
	if u(w-g) < u(h) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	e = g
e:
	if e != 0 {
		goto f
	}
	return 1
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+f<<2)), 0, 4))) = C
	return 0
b:
	c = n
	goto c
d:
	x = Fn52150(m, d, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto e
	}
	return 0
f:
	j = *I(p.Add(a, v(u(l0))+8))
	if j == 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+4))
	k = z
	l = e
	q = j
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = A
	r = 4
	s = q + -1
	if s != 0 {
		k = k + r
		l = l + r
		q = s
		goto h
	}
g:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	f = j
	goto a
}
func Fn24364(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, t, n, o, c, d, w, g, h, x, y, e, j, z, k, l i
	var q, A, r, s, f, B, C i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != t {
		f = b
		goto a
	}
	n = b << 1
	o = 20
	if u(o) < u(n) {
		goto b
	}
	c = o
c:
	if u(c) <= u(b) {
		f = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = c << 2
	if u(w-g) < u(h) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	e = g
e:
	if e != 0 {
		goto f
	}
	return 1
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+f<<2)), 0, 4))) = C
	return 0
b:
	c = n
	goto c
d:
	x = Fn52150(m, d, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto e
	}
	return 0
f:
	j = *I(p.Add(a, v(u(l0))+8))
	if j == 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+4))
	k = z
	l = e
	q = j
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = A
	r = 4
	s = q + -1
	if s != 0 {
		k = k + r
		l = l + r
		q = s
		goto h
	}
g:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	f = j
	goto a
}
func Fn24369(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, t, n, o, c, d, w, g, h, x, y, e, j, z, k, l i
	var q, A, r, s, f, B, C i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != t {
		f = b
		goto a
	}
	n = b << 1
	o = 20
	if u(o) < u(n) {
		goto b
	}
	c = o
c:
	if u(c) <= u(b) {
		f = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = c << 2
	if u(w-g) < u(h) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	e = g
e:
	if e != 0 {
		goto f
	}
	return 1
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+f<<2)), 0, 4))) = C
	return 0
b:
	c = n
	goto c
d:
	x = Fn52150(m, d, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto e
	}
	return 0
f:
	j = *I(p.Add(a, v(u(l0))+8))
	if j == 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+4))
	k = z
	l = e
	q = j
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = A
	r = 4
	s = q + -1
	if s != 0 {
		k = k + r
		l = l + r
		q = s
		goto h
	}
g:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	f = j
	goto a
}
func Fn24370(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, t, n, o, c, d, w, g, h, x, y, e, j, z, k, l i
	var q, A, r, s, f, B, C i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != t {
		f = b
		goto a
	}
	n = b << 1
	o = 20
	if u(o) < u(n) {
		goto b
	}
	c = o
c:
	if u(c) <= u(b) {
		f = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = c << 2
	if u(w-g) < u(h) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	e = g
e:
	if e != 0 {
		goto f
	}
	return 1
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+f<<2)), 0, 4))) = C
	return 0
b:
	c = n
	goto c
d:
	x = Fn52150(m, d, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto e
	}
	return 0
f:
	j = *I(p.Add(a, v(u(l0))+8))
	if j == 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+4))
	k = z
	l = e
	q = j
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = A
	r = 4
	s = q + -1
	if s != 0 {
		k = k + r
		l = l + r
		q = s
		goto h
	}
g:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	f = j
	goto a
}
func Fn24380(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, t, n, o, c, d, w, g, h, x, y, e, j, z, k, l i
	var q, A, r, s, f, B, C i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != t {
		f = b
		goto a
	}
	n = b << 1
	o = 20
	if u(o) < u(n) {
		goto b
	}
	c = o
c:
	if u(c) <= u(b) {
		f = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = c << 2
	if u(w-g) < u(h) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	e = g
e:
	if e != 0 {
		goto f
	}
	return 1
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+f<<2)), 0, 4))) = C
	return 0
b:
	c = n
	goto c
d:
	x = Fn52150(m, d, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto e
	}
	return 0
f:
	j = *I(p.Add(a, v(u(l0))+8))
	if j == 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+4))
	k = z
	l = e
	q = j
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = A
	r = 4
	s = q + -1
	if s != 0 {
		k = k + r
		l = l + r
		q = s
		goto h
	}
g:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	f = j
	goto a
}
func Fn24386(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, t, n, o, c, d, w, g, h, x, y, e, j, z, k, l i
	var q, A, r, s, f, B, C i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != t {
		f = b
		goto a
	}
	n = b << 1
	o = 20
	if u(o) < u(n) {
		goto b
	}
	c = o
c:
	if u(c) <= u(b) {
		f = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = c << 2
	if u(w-g) < u(h) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	e = g
e:
	if e != 0 {
		goto f
	}
	return 1
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+f<<2)), 0, 4))) = C
	return 0
b:
	c = n
	goto c
d:
	x = Fn52150(m, d, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto e
	}
	return 0
f:
	j = *I(p.Add(a, v(u(l0))+8))
	if j == 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+4))
	k = z
	l = e
	q = j
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = A
	r = 4
	s = q + -1
	if s != 0 {
		k = k + r
		l = l + r
		q = s
		goto h
	}
g:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	f = j
	goto a
}
func Fn24387(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, t, n, o, c, d, w, g, h, x, y, e, j, z, k, l i
	var q, A, r, s, f, B, C i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != t {
		f = b
		goto a
	}
	n = b << 1
	o = 20
	if u(o) < u(n) {
		goto b
	}
	c = o
c:
	if u(c) <= u(b) {
		f = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = c << 2
	if u(w-g) < u(h) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	e = g
e:
	if e != 0 {
		goto f
	}
	return 1
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+f<<2)), 0, 4))) = C
	return 0
b:
	c = n
	goto c
d:
	x = Fn52150(m, d, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto e
	}
	return 0
f:
	j = *I(p.Add(a, v(u(l0))+8))
	if j == 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+4))
	k = z
	l = e
	q = j
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = A
	r = 4
	s = q + -1
	if s != 0 {
		k = k + r
		l = l + r
		q = s
		goto h
	}
g:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	f = j
	goto a
}
func Fn24389(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, t, n, o, c, d, w, g, h, x, y, e, j, z, k, l i
	var q, A, r, s, f, B, C i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != t {
		f = b
		goto a
	}
	n = b << 1
	o = 20
	if u(o) < u(n) {
		goto b
	}
	c = o
c:
	if u(c) <= u(b) {
		f = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = c << 2
	if u(w-g) < u(h) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	e = g
e:
	if e != 0 {
		goto f
	}
	return 1
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+f<<2)), 0, 4))) = C
	return 0
b:
	c = n
	goto c
d:
	x = Fn52150(m, d, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto e
	}
	return 0
f:
	j = *I(p.Add(a, v(u(l0))+8))
	if j == 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+4))
	k = z
	l = e
	q = j
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = A
	r = 4
	s = q + -1
	if s != 0 {
		k = k + r
		l = l + r
		q = s
		goto h
	}
g:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	f = j
	goto a
}
func Fn24390(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, t, n, o, c, d, w, g, h, x, y, e, j, z, k, l i
	var q, A, r, s, f, B, C i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != t {
		f = b
		goto a
	}
	n = b << 1
	o = 20
	if u(o) < u(n) {
		goto b
	}
	c = o
c:
	if u(c) <= u(b) {
		f = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = c << 2
	if u(w-g) < u(h) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	e = g
e:
	if e != 0 {
		goto f
	}
	return 1
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+f<<2)), 0, 4))) = C
	return 0
b:
	c = n
	goto c
d:
	x = Fn52150(m, d, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto e
	}
	return 0
f:
	j = *I(p.Add(a, v(u(l0))+8))
	if j == 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+4))
	k = z
	l = e
	q = j
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = A
	r = 4
	s = q + -1
	if s != 0 {
		k = k + r
		l = l + r
		q = s
		goto h
	}
g:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	f = j
	goto a
}
func Fn24391(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, t, n, o, c, d, w, g, h, x, y, e, j, z, k, l i
	var q, A, r, s, f, B, C i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != t {
		f = b
		goto a
	}
	n = b << 1
	o = 20
	if u(o) < u(n) {
		goto b
	}
	c = o
c:
	if u(c) <= u(b) {
		f = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = c << 2
	if u(w-g) < u(h) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	e = g
e:
	if e != 0 {
		goto f
	}
	return 1
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+f<<2)), 0, 4))) = C
	return 0
b:
	c = n
	goto c
d:
	x = Fn52150(m, d, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto e
	}
	return 0
f:
	j = *I(p.Add(a, v(u(l0))+8))
	if j == 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+4))
	k = z
	l = e
	q = j
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = A
	r = 4
	s = q + -1
	if s != 0 {
		k = k + r
		l = l + r
		q = s
		goto h
	}
g:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	f = j
	goto a
}
func Fn24392(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, t, n, o, c, d, w, g, h, x, y, e, j, z, k, l i
	var q, A, r, s, f, B, C i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != t {
		f = b
		goto a
	}
	n = b << 1
	o = 20
	if u(o) < u(n) {
		goto b
	}
	c = o
c:
	if u(c) <= u(b) {
		f = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = c << 2
	if u(w-g) < u(h) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	e = g
e:
	if e != 0 {
		goto f
	}
	return 1
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+f<<2)), 0, 4))) = C
	return 0
b:
	c = n
	goto c
d:
	x = Fn52150(m, d, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto e
	}
	return 0
f:
	j = *I(p.Add(a, v(u(l0))+8))
	if j == 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+4))
	k = z
	l = e
	q = j
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = A
	r = 4
	s = q + -1
	if s != 0 {
		k = k + r
		l = l + r
		q = s
		goto h
	}
g:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	f = j
	goto a
}
func Fn24393(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, t, n, o, c, d, w, g, h, x, y, e, j, z, k, l i
	var q, A, r, s, f, B, C i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != t {
		f = b
		goto a
	}
	n = b << 1
	o = 20
	if u(o) < u(n) {
		goto b
	}
	c = o
c:
	if u(c) <= u(b) {
		f = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = c << 2
	if u(w-g) < u(h) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	e = g
e:
	if e != 0 {
		goto f
	}
	return 1
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	B = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B+f<<2)), 0, 4))) = C
	return 0
b:
	c = n
	goto c
d:
	x = Fn52150(m, d, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto e
	}
	return 0
f:
	j = *I(p.Add(a, v(u(l0))+8))
	if j == 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+4))
	k = z
	l = e
	q = j
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = A
	r = 4
	s = q + -1
	if s != 0 {
		k = k + r
		l = l + r
		q = s
		goto h
	}
g:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	f = j
	goto a
}
func Fn24397(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, q, r, f, s, g, h, j, t, e, k, w, l, x i
	var y, z, n, o, A, B, C i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1084, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1108, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4)))
	if d != 14814388 {
		goto b
	}
	g = 0
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if j == 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1352, 4)))
	e = j
	k = h
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if w != g {
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	m.T0[y].(func(*base.Module, i, i))(m, l, t)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if o != 0 {
		e = o
		k = n
		goto e
	}
d:
	if l1 == 0 {
		goto g
	}
	A = *I(p.Add(a, v(u(b))+56))
	*I(p.Add(a, v(u(b))+56)) = A + -1
g:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1352, 4)))
	Fn23249(m, c+148, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, v(u(b))+112)) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4)))
	f = r + -1
	*I(p.Add(a, v(u(b))+120)) = f
	if f != 0 {
		goto h
	}
	*I(p.Add(a, v(u(b))+116)) = b + 112
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	g = s
	goto c
a:
	return
}
func Fn24867(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, f, o, g, q, k, r, l, s, t, n, w, x, c, y, d i
	var z i
	var e j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = b + 1
	*I(p.Add(a, u(l1))) = f
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if o != 97 {
		d = f
		goto a
	}
	g = b + 2
	*I(p.Add(a, u(l1))) = g
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	if q != 108 {
		d = g
		goto a
	}
	k = b + 3
	*I(p.Add(a, u(l1))) = k
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	if r != 115 {
		d = k
		goto a
	}
	l = b + 4
	*I(p.Add(a, u(l1))) = l
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	if s != 101 {
		d = l
		goto a
	}
	*I(p.Add(a, u(l1))) = b + 5
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	n = *I(p.Add(a, v(u(l2))+44))
	if 23 < t-n {
		c = n
		goto b
	}
	Fn17616(m, l2+32, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	x = *I(p.Add(a, v(u(l2))+44))
	c = x
b:
	*I(p.Add(a, v(u(l2))+44)) = c + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = e
	y = 9
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 2))) = h(y)
	return
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 3
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = d - z
	return
c:
	return
}
func Fn25027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var d, h, a, k, l, n, o, e, q, r, s, t, w, f, x, g i
	var y i
	var z j
	d = 0
	h = m.G0
	a = h - 112
	m.G0 = a
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 1))) = b(d)
	*I(p.Add(c, v(u(a))+24)) = 83
	*I(p.Add(c, v(u(a))+20)) = 15060140
	*I(p.Add(c, v(u(a))+16)) = d
	*I(p.Add(c, v(u(a))+12)) = a + 29
	k = Fn28812(m, 30, l1, l2, l3, a+12)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		f = 1
		goto b
	}
	r = *I(p.Add(c, v(u(a))+12))
	s = *I(p.Add(c, v(u(a))+16))
	t = Fn25021(m, l0, r, s)
	c = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	f = t
b:
	x = i(*B(p.Add(c, v(u(a))+28)))
	if x != 1 {
		goto d
	}
	g = 0
	*I(p.Add(c, v(u(a))+24)) = g
	*B(p.Add(c, v(u(a))+28)) = b(g)
	y = *I(p.Add(c, v(u(a))+12))
	Fn9058(m, y)
	c = m.M
d:
	m.G0 = a + 112
	return f
a:
	n = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	o = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 1))))
	if o != 1 {
		goto e
	}
	e = 0
	*I(p.Add(c, v(u(a))+24)) = e
	*B(p.Add(c, v(u(a))+28)) = b(e)
	q = *I(p.Add(c, v(u(a))+12))
	Fn9058(m, q)
	c = m.M
e:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
c:
	return 0
}
func Fn25163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, q, b, g, l, r, s, t, w, x, y, c, z, A, B, C i
	var d, n, o i
	var e j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if f == 0 {
		return 0
	}
	q = *I(p.Add(a, v(u(l2))+4))
	b = q
	g = 0
	l = f << 2
a:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8))) = e
	s = *I(p.Add(a, v(u(l1))+56))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 260, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 7856, 4))) = l1 + 4014
	*I(p.Add(a, v(u(l1))+v(k[14]))) = l1 + 176
	*J(p.Add(a, v(u(l1))+108)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 7860, 8))) = e
	w = 0
	*H(p.Add(a, v(u(l1))+124)) = h(w)
	*I(p.Add(a, v(u(l1))+120)) = 14765
	x = *I(p.Add(a, v(u(l1))+100))
	*I(p.Add(a, v(u(l1))+104)) = x
	y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if c != 0 {
		goto b
	}
	return -1
c:
	return o
b:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	B = Fn25162(m, l0, l1, z, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	d = B | g
	if d == -1 {
		o = -1
		goto e
	}
	n = l + -4
	if n != 0 {
		b = b + 4
		g = d
		l = n
		goto a
	}
	o = d
e:
	goto c
d:
	return 0
}
func Fn25389(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, r, b, f, d, s, e, t, g, w, j, l, c, x, y, z i
	var n, A, C, o, D, E, q i
	_, _ = t, A
	h = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 10757008
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = h
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6944, 4)))
	if f == h {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = f
a:
	*I(p.Add(a, v(u(l0))+v(k[15]))) = b + 4
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	t = base.B2i32(e < 0)
	if e < 0 {
		goto b
	}
	g = e
c:
	if g == 0 {
		q = f
		goto d
	}
	w = *I(p.Add(a, v(u(d))+8))
	if e < 0 {
		goto e
	}
	j = d + 8
f:
	l = g * 52
	c = j + 16
g:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 1))))
	if x != 1 {
		goto h
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+11)), 0, 1))))
	if z < 0 {
		goto i
	}
	n = c
j:
	A = Fn52175(m, n, 8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto k
	}
h:
	o = l + -52
	if o != 0 {
		l = o
		c = c + 52
		goto g
	}
	D = *I(p.Add(a, v(u(l0))+v(k[15])))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	q = E
d:
	*I(p.Add(a, v(u(l0))+v(k[15]))) = q
	m.G0 = b + 16
	return
b:
	g = s
	goto c
e:
	j = w
	goto f
i:
	n = y
	goto j
k:
	return
}
func Fn25610(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, B, c, b, q, C, h, D, r, s, f, g, E, k, j, t i
	var F, l, n, G, o, w, H, x, J, y, K, z, A, d i
	e = Fn12247(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	q = base.I32_popcnt(b)
	if 1 < u(q) {
		goto e
	}
	h = (b + -1) & e
b:
	D = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D+h<<2)), 0, 4)))
	if r == 0 {
		d = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		d = c
		goto a
	}
	f = s
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if e == g {
		goto g
	}
	if 1 < u(q) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	A = *I(p.Add(a, u(f)))
	if A != 0 {
		f = A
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
	C = base.I32_rem_u_s(e, b)
	h = C
	goto b
g:
	j = f + 8
	t = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	if l < t {
		goto j
	}
	n = l
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto l
	}
	w = o
m:
	if n != w {
		z = t
		goto n
	}
	H = *I(p.Add(a, u(j)))
	if l < 0 {
		goto o
	}
	x = j
p:
	J = *I(p.Add(a, u(l1)))
	if o < 0 {
		goto q
	}
	y = l1
r:
	K = Fn9463(m, x, y, n)
	a = m.M
	z = base.B2i32(K == 0)
n:
	if z == 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	E = base.I32_rem_u_s(g, b)
	k = E
	goto c
j:
	n = F
	goto k
l:
	w = G
	goto m
o:
	x = H
	goto p
q:
	y = J
	goto r
}
func Fn25704(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, y, e, o, z, f, b, q, A, C, r, g, s, t, c i
	var w, D, E, F, h, d, G, j, x, H, k i
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	if y != -2 {
		k = l
		goto a
	}
	e = *I(p.Add(a, v(u(n))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 372, 4)))
	if z == 0 {
		k = l
		goto a
	}
	f = o
	b = 0
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 444, 4)))
	if b == A {
		goto e
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+b*112)), 4, 1))))
	if C&1 == 0 {
		j = f
		goto c
	}
e:
	r = q + b*112
	g = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 52, 4)))
	s = *I(p.Add(a, v(u(r))+12))
	t = g + s*24
	if s == 0 {
		d = g
		goto b
	}
	c = g
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	if D != 0 {
		d = c
		goto b
	}
	E = m.T0[l1].(func(*base.Module, i, i) i)(m, w, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto g
	}
	if E == 0 {
		d = c
		goto b
	}
	h = c + 24
	if u(h) < u(t) {
		c = h
		goto f
	}
	d = h
b:
	if d != t {
		goto h
	}
	return 1
a:
	return k
i:
	k = 0
	goto a
c:
	x = b + 1
	H = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 372, 4)))
	if u(x) < u(H) {
		f = j
		b = x
		goto d
	}
	goto i
g:
	return 0
h:
	G = *I(p.Add(a, u(e)))
	j = G
	goto c
}
func Fn25770(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, e, r, c, b, k, s, h, t, l, n, w, f, g, x, j i
	var y, o, d i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = Fn25764(m, q)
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
	if y != w {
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
func Fn25952(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var o, e, k, q, l, f, c, b, r, s, t, w, x, y, z, A i
	var B, C, D, E, F, g, n i
	var d, G, H, J, h j
	_ = B
	o = m.G0
	e = o - 16
	m.G0 = e
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if k == l {
		goto c
	}
	f = k
	c = 0
	d = 0
d:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 188, 4)))
	G = m.T0[s].(func(*base.Module, i) j)(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if G&l1 == 0 {
		g = c
		h = d
		goto b
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 188, 4)))
	H = m.T0[x].(func(*base.Module, i) j)(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if H&d != 0 {
		g = c
		h = d
		goto b
	}
	if c == 0 {
		goto e
	}
	z = Fn25916(m, c, b, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = z
	B = Fn13924(m, l2, e+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	D = *I(p.Add(a, u(b)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 188, 4)))
	J = m.T0[E].(func(*base.Module, i) j)(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = b
	h = J | d
b:
	n = *I(p.Add(a, u(f)))
	if n != l {
		f = n
		c = g
		d = h
		goto d
	}
c:
	m.G0 = e + 16
	return
a:
	return
}
func Fn25953(m *base.Module, l0 int32) int64 {
	a := m.M
	var t, S, w, h, d, T, U, V, W, X, Y, Z, aa, ab, ac, ad i
	var ae, b, e, af, ag, ah, x, ai, k, y, aj, z, ak, c, f, al i
	var am, an, A, ao, l, B, ap, C, D i
	var E, g, n, aq, ar, F, as, G, o, q, at, au, H, av, K, r j
	var L, N, O, P, s, Q, R j
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if t != 0 {
		goto i
	}
	R = 0
j:
	return R
i:
	S = *I(p.Add(a, v(u(l0))+60))
	E = 0
	w = t << 2
	h = S
k:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 188, 4)))
	g = m.T0[U].(func(*base.Module, i) j)(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, u(d)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 116, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 2 {
		s = g
		goto b
	}
	aa = *I(p.Add(a, u(d)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 672, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 19 {
		s = g
		goto b
	}
	ae = *I(p.Add(a, v(u(l0))+32))
	b = ae
	n = 0
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if u(e+-2) < 2 {
		goto l
	}
	if u(e) <= 4 {
		goto m
	}
n:
	switch e + -100 {
	case 0:
		goto o
	case 1:
		goto d
	case 2:
		goto p
	default:
	}
q:
	o = 0
e:
	ak = *I(p.Add(a, v(u(l0))+36))
	c = ak
	q = 0
f:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if u(f+-2) < 2 {
		goto r
	}
	if u(f) <= 4 {
		goto s
	}
t:
	switch f + -100 {
	case 0:
		goto u
	case 1:
		goto g
	case 2:
		goto v
	default:
	}
w:
	r = 0
h:
	L = (r | q) & g
	if base.I64_popcnt(L) == 1 {
		goto x
	}
	N = 0
y:
	O = (o | n) & g
	if base.I64_popcnt(O) == 1 {
		goto z
	}
	P = 0
A:
	s = N | P
b:
	Q = s | E
	D = w + -4
	if D != 0 {
		E = Q
		w = D
		h = h + 4
		goto k
	}
	R = Q
	goto j
a:
	return 0
p:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	if x == 0 {
		goto q
	}
	ai = *I(p.Add(a, v(u(b))+44))
	k = ai
	y = x << 2
	F = 0
B:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	as = Fn25898(m, aj)
	a = m.M
	G = as | F
	z = y + -4
	if z != 0 {
		k = k + 4
		y = z
		F = G
		goto B
	}
	o = G
	goto e
d:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	ar = Fn25898(m, ag)
	a = m.M
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	b = ah
	n = ar | n
	goto c
m:
	if i(1)<<(uint(e)%32)&19 != 0 {
		goto d
	}
	goto n
l:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	b = af
	goto c
o:
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	o = aq
	goto e
v:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if A == 0 {
		goto w
	}
	ao = *I(p.Add(a, v(u(c))+44))
	l = ao
	B = A << 2
	H = 0
C:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	av = Fn25898(m, ap)
	a = m.M
	K = av | H
	C = B + -4
	if C != 0 {
		l = l + 4
		B = C
		H = K
		goto C
	}
	r = K
	goto h
g:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	au = Fn25898(m, am)
	a = m.M
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	c = an
	q = au | q
	goto f
s:
	if i(1)<<(uint(f)%32)&19 != 0 {
		goto g
	}
	goto t
r:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	c = al
	goto f
u:
	at = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	r = at
	goto h
x:
	N = L
	goto y
z:
	P = O
	goto A
}
func Fn26037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, h, j, f, k, l, o, c, d, q, b, r, s, t, w, x i
	var y, z, A, B, C, e, D, E, F, n, G i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if l2 == 0 {
		goto c
	}
	h = l2
	j = 0
d:
	f = j + 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if k != 0 {
		h = k
		j = f
		goto d
	}
	l = Fn25997(m, g, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = l
	c = l
	d = l2
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if l3 == 0 {
		e = b
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 116, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 2 {
		e = b
		goto b
	}
	x = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 672, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 54 {
		e = b
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	e = C
b:
	D = Fn25983(m, l4, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = D
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4))) = F
	n = *I(p.Add(a, u(d)))
	if n != 0 {
		c = c + 8
		d = n
		goto e
	}
f:
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, u(l0))) = G
	goto f
a:
	return
}
func Fn26165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, j, c, k, l, n, d, o, q, r, s, t, w, x, e, y i
	var z, A, f, C, D, E, F, G, g i
	_, _, _ = l, w, z
	b = Fn9798(m, 296)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	c = Fn9798(m, 212)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	l = Fn13131(m, c, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	d = Fn9798(m, 128)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 308, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11994(m, d, l1, l2, s, 4, 3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	e = Fn9798(m, 128)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	z = Fn11994(m, e, 747412, 1, 15078284, 4, 3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	f = Fn17370(m, b, c, d, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 289, 2))) = h(D)
	*I(p.Add(a, u(f))) = 9751424
b:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6323, 1))))
	if E != 0 {
		g = 0
		goto f
	}
	F = Fn26172(m, l0, b, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = F
f:
	return g
a:
	return 0
}
func Fn26196(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, r, c, g, h, n, j, k, s, t, d, l, e, w, x i
	var o, y, z, q i
	_ = t
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	c = r + -1
	if c != 0 {
		goto c
	}
	e = 0
d:
	if e != c {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
b:
	y = Fn26249(m, f+c*b*20, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if -1 < y {
		q = 160
		goto f
	}
g:
	q = 0
f:
	return q
c:
	g = c
	h = 0
h:
	n = 1
	j = i(u(g+h+n) >> (uint(n) % 32))
	k = Fn26249(m, f+j*b*20, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = base.B2i32(-1 < k)
	if -1 < k {
		goto i
	}
	d = j + -1
j:
	if -1 < k {
		goto k
	}
	l = h
l:
	if u(l) < u(d) {
		g = d
		h = l
		goto h
	}
	e = d
	goto d
a:
	return 0
i:
	d = g
	goto j
k:
	l = j + 1
	goto l
e:
	w = Fn26249(m, f+e*b*20, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = e + i(u(w^-1)>>31)
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
	if o != c {
		goto g
	}
	goto b
	goto b
}
func Fn26249(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, c, f, e, g, o, b, h, q, r, s, t, w, x, y i
	var z, A, C, D, E, j, F, k, d i
	if l1 == 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 68, 4)))
	c = l0
	f = l1 << 2
	e = n
f:
	g = -1
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 1))))
	if o != 0 {
		d = g
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if h == 0 {
		goto g
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 106, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if q&r != 0 {
		goto b
	}
d:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+17)), 0, 1))))
	if z == 0 {
		goto h
	}
	return 1
a:
	return d
c:
	d = 0
	goto a
e:
	k = f + -4
	if k != 0 {
		c = c + 20
		f = k
		e = e + 4
		goto f
	}
	goto c
b:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+17)), 0, 1))))
	if y != 0 {
		goto e
	}
	d = g
	goto a
g:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 1))))
	if s != 1 {
		goto i
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 17, 1))))
	if t == 0 {
		goto d
	}
	goto b
i:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1690, 1))))
	if x != 1 {
		goto d
	}
	goto b
h:
	A = *I(p.Add(a, v(u(b))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	D = *I(p.Add(a, u(b)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 184, 4)))
	j = m.T0[E].(func(*base.Module, i, i, i) i)(m, b, A, C)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto j
	}
	if j != 0 {
		d = j
		goto a
	}
	goto e
j:
	return 0
}
func Fn26311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, k, w, x, l, y, b, n, z, o i
	var e, g, q, r, A, C, h, j, s, t d
	var E f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if u(c) < u(c+l1) {
		k = *I(p.Add(a, v(u(l0))+4))
		w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 1024, 4)))
		x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 97, 1))))
		if x != 0 {
			l = 9000
		} else {
			l = 8988
		}
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
		b = y + c*176
		n = l1
		e = d(1)
		g = d(0)
		for {
			q = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
			if base.F64_gt(q, d(0)) == 0 {
				h = e
				j = g
			} else {
				r = base.F64_mul(e, q)
				E = *F(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4)))
				A = *D(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
				z = *I(p.Add(a, base.MemoryEA(m, v(u(k+l)), 8, 4)))
				C = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
				h = base.F64_mul(r, base.F64_promote_f32(E))
				j = base.F64_add(g, base.F64_add(A, base.F64_mul(r, C)))
			}
			o = n + -1
			if o != 0 {
				b = b + 176
				n = o
				e = h
				g = j
				continue
			}
			break
			break
		}
		s = h
		t = j
	} else {
		s = d(1)
		t = d(0)
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = t
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = s
	return
}
func Fn26423(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, B, c, b, q, C, h, D, r, s, f, g, E, k, j, t i
	var F, l, n, G, o, w, H, x, J, y, K, z, A, d i
	e = Fn12247(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	q = base.I32_popcnt(b)
	if 1 < u(q) {
		goto e
	}
	h = (b + -1) & e
b:
	D = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D+h<<2)), 0, 4)))
	if r == 0 {
		d = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		d = c
		goto a
	}
	f = s
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == e {
		goto g
	}
	if 1 < u(q) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	A = *I(p.Add(a, u(f)))
	if A != 0 {
		f = A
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
	C = base.I32_rem_u_s(e, b)
	h = C
	goto b
g:
	j = f + 8
	t = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	if l < t {
		goto j
	}
	n = l
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto l
	}
	w = o
m:
	if n != w {
		z = t
		goto n
	}
	H = *I(p.Add(a, u(j)))
	if l < 0 {
		goto o
	}
	x = j
p:
	J = *I(p.Add(a, u(l1)))
	if o < 0 {
		goto q
	}
	y = l1
r:
	K = Fn9463(m, x, y, n)
	a = m.M
	z = base.B2i32(K == 0)
n:
	if z == 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	E = base.I32_rem_u_s(g, b)
	k = E
	goto c
j:
	n = F
	goto k
l:
	w = G
	goto m
o:
	x = H
	goto p
q:
	y = J
	goto r
}
func Fn26481(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, l, f, n, e, g, o, q, r, b, s, t, w, h, x i
	var y, z, A, c i
	var B j
	k = m.G0
	d = k - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 10282656
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if l == 0 {
		goto c
	}
	f = 0
	Fn52178(m, 1192, f, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 1
b:
	m.G0 = d + 16
	return c
c:
	e = 1
	g = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1500, 4)))
	q = Fn23949(m, l0, l1, g, o, 4096, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		c = e
		goto b
	}
	if l1 == 0 {
		goto d
	}
	b = l1
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	Fn23896(m, l0, 2, s, t, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 644, 4))) = 0
	h = *I(p.Add(a, v(u(b))+4))
	if h != 0 {
		b = h
		goto e
	}
d:
	x = Fn23974(m, l0, l1, 4096, d+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		c = e
		goto b
	}
	z = Fn23833(m, l0+6388, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		c = e
		goto b
	}
	B = *J(p.Add(a, v(u(l0))+1440))
	*J(p.Add(a, v(u(l0))+1440)) = B | 2097152
	c = 0
	goto b
a:
	return 0
}
func Fn26597(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, e, r, c, b, k, s, h, t, l, n, w, f, g, x, j i
	var y, o, d i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = Fn26612(m, q)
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
	if y != w {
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
func Fn27075(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c i
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4))) = d
	*I(p.Add(a, v(u(l0))+168)) = d
	*I(p.Add(a, v(u(l0))+56)) = d
	*J(p.Add(a, v(u(l0))+48)) = 0
	base.MemoryFill(m, l0+68, i(0), i(97))
	base.MemoryFill(m, l0+184, i(0), i(106))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 8))) = 0
	b = 0
	*I(p.Add(a, v(u(l0))+8)) = b
	*I(p.Add(a, v(u(l0))+296)) = 16843009
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+308)), 0, 2))) = h(b)
	*I(p.Add(a, v(u(l0))+20)) = b
	c = 14814388
	*I(p.Add(a, u(l0))) = c
	*I(p.Add(a, v(u(l0))+32)) = b
	*I(p.Add(a, v(u(l0))+16)) = l0 + 12
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+44)) = b
	*I(p.Add(a, v(u(l0))+28)) = l0 + 24
	*I(p.Add(a, v(u(l0))+24)) = c
	*I(p.Add(a, v(u(l0))+40)) = l0 + 36
	*I(p.Add(a, v(u(l0))+36)) = c
	*I(p.Add(a, v(u(l0))+4)) = l0
	return l0
}
func Fn27216(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, o, d, q, e, r, b, f, s, g, t, w, x, y, z i
	var A, C, h, k, D, E, l i
	var F j
	_, _ = A, D
	n = m.G0
	c = n - 32
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if o != 0 {
		goto d
	}
	l = 0
e:
	m.G0 = c + 32
	return l
d:
	d = Fn27221(m, c+12, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = *I(p.Add(a, u(l1)))
	if e == 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = r
	f = e
f:
	if b != 0 {
		goto g
	}
	g = 0
h:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 26, 1))))
	if t != 4 {
		goto c
	}
	w = *I(p.Add(a, v(u(b))+16))
	x = Fn15027(m, l0+776, w, 10, 31536000)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto i
	}
	if x == 0 {
		goto c
	}
	k = 1
j:
	D = Fn27222(m, d)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		l = k
		goto e
	}
a:
	return 0
b:
	k = 0
	goto j
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	g = s
	goto h
c:
	h = f + -1
	if h != 0 {
		b = g
		f = h
		goto f
	}
	goto b
i:
	z = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	A = Fn27222(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
}
func Fn27603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, E, c, o, b, d, q, e, r, f, F, G, H i
	var J, s, t, w, K, g, h, x, y, z, A, C, D i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if k != 0 {
		goto a
	}
	l = 0
	y = l
	z = l
b:
	if y != 0 {
		goto c
	}
	A = 0
d:
	if l3 != 0 {
		goto e
	}
	C = 0
f:
	D = C
g:
	return D
a:
	n = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	c = k
	o = n
	b = 1
	d = n
h:
	if l2 == 0 {
		w = c
		goto i
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 44, 4)))
	e = c
	r = l2
	f = l1
j:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 1))))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+H)), 0, 1))))
	if G != J {
		g = o
		h = d
		goto k
	}
	s = 1
	t = r + -1
	if t != 0 {
		e = e + s
		r = t
		f = f + s
		goto j
	}
	w = c + l2
i:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if K == 0 {
		D = b
		goto g
	}
	g = b
	h = d + 1
k:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(j+b<<2)), 0, 4)))
	if x != 0 {
		c = x
		o = g
		b = b + 1
		d = h
		goto h
	}
	y = base.B2i32(h == 1)
	z = g
	goto b
c:
	A = z
	goto d
e:
	C = A
	goto f
}
func Fn27709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, d, o, q, r, s, f, t, w, c, x, g, e, y, z, A i
	var C i
	var D, h, l j
	n = m.G0
	d = n - 16
	m.G0 = d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	switch o {
	case 0:
		f = 1
		goto b
	case 1:
		goto c
	default:
	}
d:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6216, 1))))
	if r&1 != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l1))+v(k[16])))
	if s != 0 {
		goto a
	}
	f = 0
b:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	t = base.B2i32(h != 0)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6232, 1))) = b(t)
	w = *I(p.Add(a, v(u(l1))+1880))
	if w == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 9028, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if h != 0 {
		goto e
	}
	g = 2
f:
	if f != 0 {
		goto g
	}
	e = 0
h:
	if x == e {
		goto a
	}
	*I(p.Add(a, v(u(c))+20)) = e
	y = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = y | 2
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = l
	z = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 4)))
	*J(p.Add(a, u(d))) = l
	m.T0[A].(func(*base.Module, i, i, i))(m, c, l1, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto i
	}
a:
	m.G0 = d + 16
	return 0
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+q+1336)), 0, 1))) = b(base.B2i32(D != 0))
	goto d
e:
	g = 1
	goto f
g:
	e = g
	goto h
i:
	return 0
}
func Fn27779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, q, r, s, t, w, d, e, x, f, y, g, h, z, A, C i
	var D, k, l, E, n, F, G, b i
	var c j
	_, _, _ = x, z, G
	o = 0
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	q = i(*B(p.Add(a, base.MemoryEA(m, 0, 18380704, 1))))
	if q != 1 {
		goto a
	}
	r = 0
	s = i(*B(p.Add(a, base.MemoryEA(m, 0, 18380706, 1))))
	if s&1 == r {
		goto a
	}
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18380716, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, 0, 18380723, 1))))
	if d < t {
		goto d
	}
	e = d
e:
	if e != 0 {
		goto f
	}
a:
	if c == 0 {
		b = o
		goto b
	}
	x = Fn9550(m, 17820852)
	a = m.M
g:
	A = Fn45017(m, 18380704, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	k = A
h:
	l = 17820852
	E = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if E&15 != 0 {
		goto i
	}
	n = 0
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if F == n {
		goto j
	}
i:
	G = Fn9547(m, l, 0)
	a = m.M
j:
	b = k
b:
	return b
k:
	Fn45019(m, 18380704, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	k = 0
	goto h
f:
	f = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18380728, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, 0, 18380735, 1))))
	if g < f {
		goto l
	}
	h = g
m:
	if base.B2i32(c != 0) == base.B2i32(h != 0) {
		b = f
		goto b
	}
	z = Fn9550(m, 17820852)
	a = m.M
	if c == 0 {
		goto k
	}
	goto g
d:
	e = w
	goto e
l:
	h = y
	goto m
c:
	return 0
}
func Fn28075(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, e, r, c, b, k, s, h, t, l, n, w, f, g, x, j i
	var y, o, d i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = Fn28072(m, q)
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
	if y != w {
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
func Fn28314(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, d, h, l, n, o, b, q, r, s, t, c, w, x, y i
	var z, A, B, C, D, e i
	var E j
	f = Fn28310(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		e = 1
		goto b
	}
	d = l0 + 9084
	Fn24191(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6216, 4)))
	*I(p.Add(a, v(u(l0))+v(k[17]))) = l & -8194
	n = Fn14683(m, l0, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6236, 4))) = b
	q = *I(p.Add(a, v(u(l0))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 1012, 4))) = b
	E = *J(p.Add(a, v(u(l0))+1440))
	*J(p.Add(a, v(u(l0))+1440)) = E & -1048577
	r = *I(p.Add(a, v(u(l0))+v(k[18])))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+36)), 0, 4))) = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9028, 4)))
	Fn22889(m, s, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+v(k[19])))
	if c == 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
c:
	A = *I(p.Add(a, v(u(l0))+1028))
	Fn47115(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	C = *I(p.Add(a, v(u(l0))+v(k[20])))
	*I(p.Add(a, v(u(l0))+v(k[21]))) = C
	Fn24107(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = base.B2i32(n != 0)
b:
	return e
a:
	return 0
}
func Fn28378(m *base.Module, l0 int32) int32 {
	b := m.M
	var l, a, c, n, s, h, e, t, o, q, f, g, w, j, x, r i
	var d i
	l = 0
	a = *I(p.Add(b, base.MemoryEA(m, 0, 18365780, 4)))
	if a == l {
		d = l
		goto a
	}
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = base.I32_popcnt(a)
	if 1 < u(n) {
		goto d
	}
	h = (a + -1) & c
b:
	e = 0
	t = *I(p.Add(b, k[22]))
	o = *I(p.Add(b, base.MemoryEA(m, v(u(t+h<<2)), 0, 4)))
	if o == e {
		d = e
		goto a
	}
	q = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 0, 4)))
	if q == 0 {
		d = e
		goto a
	}
	f = q
e:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == c {
		goto f
	}
	if 1 < u(n) {
		goto g
	}
	j = g & (a + -1)
c:
	if j != h {
		d = e
		goto a
	}
h:
	r = *I(p.Add(b, u(f)))
	if r != 0 {
		f = r
		goto e
	}
	d = e
a:
	return d
d:
	if u(c) < u(a) {
		h = c
		goto b
	}
	s = base.I32_rem_u_s(c, a)
	h = s
	goto b
f:
	x = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	if x != c {
		goto h
	}
	d = f
	goto a
g:
	if u(g) < u(a) {
		j = g
		goto c
	}
	w = base.I32_rem_u_s(g, a)
	j = w
	goto c
}
func Fn28511(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, B, c, b, q, C, h, D, r, s, f, g, E, k, j, t i
	var F, l, n, G, o, w, H, x, J, y, K, z, A, d i
	e = Fn12247(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	q = base.I32_popcnt(b)
	if 1 < u(q) {
		goto e
	}
	h = (b + -1) & e
b:
	D = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D+h<<2)), 0, 4)))
	if r == 0 {
		d = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		d = c
		goto a
	}
	f = s
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == e {
		goto g
	}
	if 1 < u(q) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	A = *I(p.Add(a, u(f)))
	if A != 0 {
		f = A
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
	C = base.I32_rem_u_s(e, b)
	h = C
	goto b
g:
	j = f + 8
	t = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	if l < t {
		goto j
	}
	n = l
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto l
	}
	w = o
m:
	if n != w {
		z = t
		goto n
	}
	H = *I(p.Add(a, u(j)))
	if l < 0 {
		goto o
	}
	x = j
p:
	J = *I(p.Add(a, u(l1)))
	if o < 0 {
		goto q
	}
	y = l1
r:
	K = Fn9463(m, x, y, n)
	a = m.M
	z = base.B2i32(K == 0)
n:
	if z == 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	E = base.I32_rem_u_s(g, b)
	k = E
	goto c
j:
	n = F
	goto k
l:
	w = G
	goto m
o:
	x = H
	goto p
q:
	y = J
	goto r
}
func Fn28522(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, B, c, b, q, C, h, D, r, s, f, g, E, k, j, t i
	var F, l, n, G, o, w, H, x, J, y, K, z, A, d i
	e = Fn12247(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	q = base.I32_popcnt(b)
	if 1 < u(q) {
		goto e
	}
	h = (b + -1) & e
b:
	D = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D+h<<2)), 0, 4)))
	if r == 0 {
		d = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		d = c
		goto a
	}
	f = s
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if e == g {
		goto g
	}
	if 1 < u(q) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	A = *I(p.Add(a, u(f)))
	if A != 0 {
		f = A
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
	C = base.I32_rem_u_s(e, b)
	h = C
	goto b
g:
	j = f + 8
	t = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	if l < t {
		goto j
	}
	n = l
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto l
	}
	w = o
m:
	if n != w {
		z = t
		goto n
	}
	H = *I(p.Add(a, u(j)))
	if l < 0 {
		goto o
	}
	x = j
p:
	J = *I(p.Add(a, u(l1)))
	if o < 0 {
		goto q
	}
	y = l1
r:
	K = Fn9463(m, x, y, n)
	a = m.M
	z = base.B2i32(K == 0)
n:
	if z == 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	E = base.I32_rem_u_s(g, b)
	k = E
	goto c
j:
	n = F
	goto k
l:
	w = G
	goto m
o:
	x = H
	goto p
q:
	y = J
	goto r
}
func Fn28599(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, e, r, c, b, k, s, h, t, l, n, w, f, g, x, j i
	var y, o, d i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = Fn28600(m, l0, q)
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
	if y != w {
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
func Fn28638(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, B, c, b, q, C, h, D, r, s, f, g, E, k, j, t i
	var F, l, n, G, o, w, H, x, J, y, K, z, A, d i
	e = Fn12247(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	q = base.I32_popcnt(b)
	if 1 < u(q) {
		goto e
	}
	h = (b + -1) & e
b:
	D = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D+h<<2)), 0, 4)))
	if r == 0 {
		d = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		d = c
		goto a
	}
	f = s
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == e {
		goto g
	}
	if 1 < u(q) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	A = *I(p.Add(a, u(f)))
	if A != 0 {
		f = A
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
	C = base.I32_rem_u_s(e, b)
	h = C
	goto b
g:
	j = f + 8
	t = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	if l < t {
		goto j
	}
	n = l
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto l
	}
	w = o
m:
	if n != w {
		z = t
		goto n
	}
	H = *I(p.Add(a, u(j)))
	if l < 0 {
		goto o
	}
	x = j
p:
	J = *I(p.Add(a, u(l1)))
	if o < 0 {
		goto q
	}
	y = l1
r:
	K = Fn9463(m, x, y, n)
	a = m.M
	z = base.B2i32(K == 0)
n:
	if z == 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	E = base.I32_rem_u_s(g, b)
	k = E
	goto c
j:
	n = F
	goto k
l:
	w = G
	goto m
o:
	x = H
	goto p
q:
	y = J
	goto r
}
func Fn28690(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, x, f, l, n, y, c, o, q, r, z, h, s, g, A, e i
	var b, t, C, D, E, F, G, d, J, w, K, L, N, j i
	k = 0
	x = m.G0
	f = x - 16
	m.G0 = f
	l = 1
	n = Fn28611(m, l0, k, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if n == -1 {
		j = l
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 652, 4)))
	if c == 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if o == 0 {
		goto d
	}
	q = 0
	*I(p.Add(a, u(c))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = q
	r = 18399584
	*I(p.Add(a, v(u(c))+8)) = r
	*I(p.Add(a, v(u(c))+4)) = r
	z = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+12)) = z
	h = o
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn9058(m, h)
	a = m.M
	if s != 0 {
		h = s
		goto e
	}
d:
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 716, 4))) = g
	*I(p.Add(a, v(u(l0))+704)) = g
	*I(p.Add(a, v(u(l0))+648)) = g
	*I(p.Add(a, v(u(l0))+636)) = g
	A = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = A
	e = f + 12
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if 250 < u(t) {
		goto f
	}
	*I(p.Add(a, u(e))) = b + 1
	C = i(*B(p.Add(a, u(b))))
	d = C
a:
	if d != 0 {
		goto g
	}
	Fn28604(m, l0, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
h:
	j = 0
c:
	m.G0 = f + 16
	return j
b:
	return 0
g:
	w = *I(p.Add(a, v(u(l0))+708))
	if w&2 != 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+708)) = w | 1
i:
	K = *I(p.Add(a, v(u(f))+12))
	L = Fn28691(m, l0, K, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		j = l
		goto c
	}
	*I(p.Add(a, v(u(l0))+704)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4))) = 1
	goto h
f:
	switch t + -251 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	*I(p.Add(a, u(e))) = b + 9
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 4)))
	d = G
	goto a
l:
	*I(p.Add(a, u(e))) = b + 4
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 2))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	d = E | F<<16
	goto a
k:
	*I(p.Add(a, u(e))) = b + 3
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 2))))
	d = D
	goto a
j:
	*I(p.Add(a, u(e))) = b + 1
	d = -1
	goto a
}
func Fn28739(m *base.Module, l0 int32) {
	a := m.M
	var f, n, b, c, d, g, o, h, e, j, q, r, k, s, t, l i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	if f != 0 {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		b = n
	} else {
		b = 0
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if c == 0 {
	} else {
		if c == b+64 {
		} else {
			Fn9058(m, c)
			a = m.M
		}
		*I(p.Add(a, v(u(b))+40)) = 0
	}
	d = *I(p.Add(a, v(u(b))+36))
	if d == 0 {
	} else {
		if d == b+52 {
		} else {
			Fn9058(m, d)
			a = m.M
		}
		*I(p.Add(a, v(u(b))+36)) = 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 8))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	if g == 0 {
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
		if o == 0 {
			l = g
		} else {
			h = 0
			e = h
			j = h
			for {
				q = *I(p.Add(a, v(u(b))+88))
				r = *I(p.Add(a, base.MemoryEA(m, v(u(q+e)), 0, 4)))
				Fn9058(m, r)
				a = m.M
				k = j + 1
				s = *I(p.Add(a, v(u(b))+92))
				if u(k) < u(s) {
					e = e + 4
					j = k
					continue
				}
				break
				break
			}
			t = *I(p.Add(a, v(u(b))+88))
			l = t
		}
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(b))+88)) = 0
	}
	return
}
func Fn28771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, s, t, j, k, l, n, o, e, d, q, r, w, f, x i
	var c, y, z, g i
	h = -1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(l2) < u(b) {
		g = h
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(s) < u(l2) {
		g = h
		goto a
	}
	if b != 0 {
		goto c
	}
	return l2
a:
	return g
c:
	t = *I(p.Add(a, u(l1)))
	j = t + b
	k = -2
	l = *I(p.Add(a, u(l0)))
	n = l + b + k
	o = -1
	e = l + l2 + o
d:
	d = e
	q = n - e
e:
	if d != n {
		goto f
	}
	return -1
b:
	g = 0 - r
	goto a
g:
	c = 0
h:
	if 1-b == c {
		goto b
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+c)), 0, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+k+c)), 0, 1))))
	if y == z {
		c = c + -1
		goto h
	}
	e = f
	goto d
f:
	r = q + 1
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	f = d + -1
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+o)), 0, 1))))
	if w != x {
		d = f
		q = r
		goto e
	}
	goto g
	goto b
}
func Fn28781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, c, n, o, q, r, s, t, g, e, h, w, x, d, j, y i
	var k, f i
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if u(n) < 2 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l1+l2, l2, c+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = r
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	g = base.B2i32(t != 0)
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(g)
	f = g
c:
	m.G0 = c + 16
	return f
d:
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(e)
	if l2 == e {
		goto a
	}
	h = l1 + l2
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 4)))
	d = l1
e:
	j = m.T0[x].(func(*base.Module, i, i, i, i) i)(m, l0, c+8, d, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if 0 < j {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = d - l1
	f = 1
	goto c
b:
	return 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = l2
	f = e
	goto c
f:
	k = d + j
	if u(k) < u(h) {
		d = k
		goto e
	}
	goto a
	goto a
}
func Fn28797(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, h, j, e, k, l, n, f, w, x, o, c, q, r, s, t i
	var g i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(l2) < u(d) {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	g = 10
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(g)
	return
c:
	h = 6
	j = *I(p.Add(a, u(l1)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 21, 1))))
	if e != 0 {
		goto d
	}
	k = 4
e:
	if e != 0 {
		goto f
	}
	l = 4
g:
	n = k*l2 + l
	f = j + n
	if e == 0 {
		goto h
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = h
	c = w
	q = 4
	r = 5
i:
	if u(c) < u(r*d+n+o*(d-l2)) {
		goto b
	}
	s = *I(p.Add(a, v(u(l1))+12))
	if u(s) < u(c) {
		goto b
	}
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+q)), 0, 2))))
	if u(t) <= u(s-c) {
		goto j
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	g = 10
	goto a
d:
	k = h
	goto e
f:
	l = 8
	goto g
h:
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	o = 4
	c = x
	q = 2
	r = 3
	goto i
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = t
	*I(p.Add(a, u(l0))) = j + c
	g = 2
	goto a
}
func Fn29109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, c, k, l, n, o, d, q, r, s, e, t, w, x, y i
	var f, g j
	_, _ = r, y
	h = m.G0
	c = h - 32
	m.G0 = c
	k = 77885
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4))), u(k))
	l = 250
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(120), 4))), u(l))
	n = 1
	base.AtomicStore32_8(m, l0, i(137), n)
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if o&15 != 0 {
		goto a
	}
	d = 0
	q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if q == d {
		goto b
	}
a:
	r = Fn9547(m, l0, 0)
	a = m.M
b:
	s = 9359917
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4))), u(s))
	e = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(120), 4))), u(e))
	base.AtomicStore32_8(m, l0, i(137), e)
	t = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 1))) = b(t)
	*I(p.Add(a, v(u(l0))+112)) = 250
	*I(p.Add(a, v(u(l0))+124)) = 77885
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, u(c))) = g
	*J(p.Add(a, v(u(c))+8)) = f
	*J(p.Add(a, v(u(c))+16)) = g
	Fn29107(m, l0, c+8, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = 0
		*B(p.Add(a, v(u(l0))+136)) = b(x)
		*I(p.Add(a, v(u(l0))+116)) = 253
		*I(p.Add(a, v(u(l0))+128)) = 77885
		y = Fn9550(m, l0)
		a = m.M
		m.G0 = c + 32
		return
	}
	return
}
func Fn29336(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, d, l, n, e, o, q, f, r, s, t, w, x, y, z i
	var A, g, C, D, E, F, G, h i
	var H, K j
	k = m.G0
	c = k - 32
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 4)))
	e = m.T0[n].(func(*base.Module, i) i)(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
	h = 0
c:
	m.G0 = c + 32
	return h
b:
	q = i(*B(p.Add(a, u(l0))))
	if q != 0 {
		goto d
	}
	f = l0 + 4
	Fn30178(m, f, e<<1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+16))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn30179(m, s, t, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, v(u(l0))+8))
	Fn30180(m, x, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 1
	*B(p.Add(a, u(l0))) = b(A)
d:
	g = 8
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = K
	C = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+8))
	Fn30181(m, c+g, C, D, c+16)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = *I(p.Add(a, v(u(c))+12))
		G = *I(p.Add(a, v(u(c))+8))
		h = i(u((F-G)&16) >> 4)
		goto c
	}
a:
	return 0
}
func Fn29383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, c, g, r, s, h, t, w, k, x, y, z, A, C, D, E i
	var l, e, F, f, n, G, H, K, d, L, N, o i
	var O, P j
	q = m.G0
	c = q - 32
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	h = m.T0[s].(func(*base.Module, i) i)(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h != 0 {
		goto b
	}
	o = 0
c:
	m.G0 = c + 32
	return o
b:
	w = i(*B(p.Add(a, u(l0))))
	if w != 0 {
		goto d
	}
	k = l0 + 4
	Fn29740(m, k, h<<1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+16))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn29741(m, y, z, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+8))
	E = m.G0
	l = 16
	e = E - l
	m.G0 = e
	Fn29749(m, C, D, e+15)
	a = m.M
	m.G0 = e + l
	F = 1
	*B(p.Add(a, u(l0))) = b(F)
d:
	f = 16
	n = 8
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = O
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = P
	G = *I(p.Add(a, v(u(l0))+4))
	H = *I(p.Add(a, v(u(l0))+8))
	K = m.G0
	d = K - f
	m.G0 = d
	Fn29750(m, c+n, G, H, c+f, d+15, d+14)
	a = m.M
	m.G0 = d + f
	L = *I(p.Add(a, v(u(c))+12))
	N = *I(p.Add(a, v(u(c))+8))
	o = i(u((L-N)&16) >> 4)
	goto c
a:
	return 0
}
func Fn29677(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var u, a, e, b, c, j, k, v, w, x, f, d, l, n, o, g i
	var q, r, s, y, z, A, h, t i
	u = m.G0
	a = u - 160
	m.G0 = a
	if l0 == l1 {
		goto a
	}
	e = 0
	b = l0
d:
	c = b + 160
	if c == l1 {
		goto a
	}
	j = b + 196
	k = b + 36
	v = Fn29683(m, j, k)
	if v == 0 {
		goto e
	}
	f = 1
b:
	if f == 0 {
		goto f
	}
	base.MemoryCopy(m, a, c, i(160))
	d = e
g:
	l = l0 + d
	n = 160
	base.MemoryCopy(m, l+n, l, n)
	if d != 0 {
		goto h
	}
	t = l0
i:
	base.MemoryCopy(m, t, a, i(160))
f:
	e = e + 160
	b = c
	goto d
a:
	m.G0 = a + 160
	return
e:
	w = Fn29684(m, j, k)
	if w == 0 {
		f = 0
		goto b
	}
	x = Fn29685(m, c, b)
	f = x
	goto b
j:
	t = g + 160
	goto i
h:
	o = d + -160
	g = o + l0
	q = 36
	r = a + q
	s = g + q
	y = Fn29683(m, r, s)
	if y == 0 {
		goto k
	}
	h = 1
c:
	if h != 0 {
		d = o
		goto g
	}
	goto j
k:
	z = Fn29684(m, r, s)
	if z == 0 {
		h = 0
		goto c
	}
	A = Fn29685(m, a, g)
	h = A
	goto c
}
func Fn29717(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var u, a, e, b, c, j, k, v, w, x, f, d, l, n, o, g i
	var q, r, s, y, z, A, h, t i
	u = m.G0
	a = u - 160
	m.G0 = a
	if l0 == l1 {
		goto a
	}
	e = 0
	b = l0
d:
	c = b + 160
	if c == l1 {
		goto a
	}
	j = b + 260
	k = b + 100
	v = Fn29683(m, j, k)
	if v == 0 {
		goto e
	}
	f = 1
b:
	if f == 0 {
		goto f
	}
	base.MemoryCopy(m, a, c, i(160))
	d = e
g:
	l = l0 + d
	n = 160
	base.MemoryCopy(m, l+n, l, n)
	if d != 0 {
		goto h
	}
	t = l0
i:
	base.MemoryCopy(m, t, a, i(160))
f:
	e = e + 160
	b = c
	goto d
a:
	m.G0 = a + 160
	return
e:
	w = Fn29684(m, j, k)
	if w == 0 {
		f = 0
		goto b
	}
	x = Fn29723(m, c, b)
	f = x
	goto b
j:
	t = g + 160
	goto i
h:
	o = d + -160
	g = o + l0
	q = 100
	r = a + q
	s = g + q
	y = Fn29683(m, r, s)
	if y == 0 {
		goto k
	}
	h = 1
c:
	if h != 0 {
		d = o
		goto g
	}
	goto j
k:
	z = Fn29684(m, r, s)
	if z == 0 {
		h = 0
		goto c
	}
	A = Fn29723(m, a, g)
	h = A
	goto c
}
func Fn29882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 float64, l6 int32) {
	a := m.M
	var n, b, o, q i
	var c, e, r, g, s, t, w, h, x, y, z, A, B, f, j, k d
	var l d
	n = m.G0
	b = n - 32
	m.G0 = b
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = l5
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = l4
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, v(u(b))+8)) = c
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	if base.F64_gt(c, e) == 0 {
	} else {
		*D(p.Add(a, u(l1))) = e
		*D(p.Add(a, u(l3))) = c
		*D(p.Add(a, v(u(b))+8)) = e
		*D(p.Add(a, v(u(b))+24)) = l5
		*D(p.Add(a, v(u(b))+16)) = l4
	}
	o = Fn29883(m, b+24, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return
	}
	if o == 0 {
	} else {
		r = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 8, 8)))
		g = *D(p.Add(a, u(l6)))
		s = *D(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
		t = Fn11989(m, s)
		a = m.M
		w = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
		h = base.F64_sub(d(1), base.F64_div(base.F64_sub(g, r), g))
		x = Fn11980(m, base.F64_mul(t, h))
		a = m.M
		y = Fn11986(m, x)
		a = m.M
		z = Fn11987(m, w)
		a = m.M
		A = Fn11978(m, base.F64_abs(base.F64_mul(y, z)))
		a = m.M
		B = Fn11989(m, A)
		a = m.M
		f = Fn11980(m, base.F64_div(B, h))
		a = m.M
		j = *D(p.Add(a, u(l1)))
		k = *D(p.Add(a, u(l3)))
		if base.F64_lt(base.F64_add(j, k), d(0)) == 0 {
			if base.F64_lt(k, f) == 0 {
			} else {
				*D(p.Add(a, u(l3))) = f
			}
		} else {
			l = base.F64_neg(f)
			if base.F64_gt(j, l) == 0 {
			} else {
				*D(p.Add(a, u(l1))) = l
			}
		}
	}
	m.G0 = b + 32
	return
}
func Fn30120(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var u, a, e, b, c, j, k, v, w, x, f, d, l, n, o, g i
	var q, r, s, y, z, A, h, t i
	u = m.G0
	a = u - 160
	m.G0 = a
	if l0 == l1 {
		goto a
	}
	e = 0
	b = l0
d:
	c = b + 160
	if c == l1 {
		goto a
	}
	j = b + 196
	k = b + 36
	v = Fn29683(m, j, k)
	if v == 0 {
		goto e
	}
	f = 1
b:
	if f == 0 {
		goto f
	}
	base.MemoryCopy(m, a, c, i(160))
	d = e
g:
	l = l0 + d
	n = 160
	base.MemoryCopy(m, l+n, l, n)
	if d != 0 {
		goto h
	}
	t = l0
i:
	base.MemoryCopy(m, t, a, i(160))
f:
	e = e + 160
	b = c
	goto d
a:
	m.G0 = a + 160
	return
e:
	w = Fn29684(m, j, k)
	if w == 0 {
		f = 0
		goto b
	}
	x = Fn30126(m, c, b)
	f = x
	goto b
j:
	t = g + 160
	goto i
h:
	o = d + -160
	g = o + l0
	q = 36
	r = a + q
	s = g + q
	y = Fn29683(m, r, s)
	if y == 0 {
		goto k
	}
	h = 1
c:
	if h != 0 {
		d = o
		goto g
	}
	goto j
k:
	z = Fn29684(m, r, s)
	if z == 0 {
		h = 0
		goto c
	}
	A = Fn30126(m, a, g)
	h = A
	goto c
}
func Fn30155(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var u, a, e, b, c, j, k, v, w, x, f, d, l, n, o, g i
	var q, r, s, y, z, A, h, t i
	u = m.G0
	a = u - 160
	m.G0 = a
	if l0 == l1 {
		goto a
	}
	e = 0
	b = l0
d:
	c = b + 160
	if c == l1 {
		goto a
	}
	j = b + 260
	k = b + 100
	v = Fn29683(m, j, k)
	if v == 0 {
		goto e
	}
	f = 1
b:
	if f == 0 {
		goto f
	}
	base.MemoryCopy(m, a, c, i(160))
	d = e
g:
	l = l0 + d
	n = 160
	base.MemoryCopy(m, l+n, l, n)
	if d != 0 {
		goto h
	}
	t = l0
i:
	base.MemoryCopy(m, t, a, i(160))
f:
	e = e + 160
	b = c
	goto d
a:
	m.G0 = a + 160
	return
e:
	w = Fn29684(m, j, k)
	if w == 0 {
		f = 0
		goto b
	}
	x = Fn30161(m, c, b)
	f = x
	goto b
j:
	t = g + 160
	goto i
h:
	o = d + -160
	g = o + l0
	q = 100
	r = a + q
	s = g + q
	y = Fn29683(m, r, s)
	if y == 0 {
		goto k
	}
	h = 1
c:
	if h != 0 {
		d = o
		goto g
	}
	goto j
k:
	z = Fn29684(m, r, s)
	if z == 0 {
		h = 0
		goto c
	}
	A = Fn30161(m, a, g)
	h = A
	goto c
}
func Fn30309(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var u, a, e, b, c, j, k, v, w, x, f, d, l, n, o, g i
	var q, r, s, y, z, A, h, t i
	u = m.G0
	a = u - 144
	m.G0 = a
	if l0 == l1 {
		goto a
	}
	e = 0
	b = l0
d:
	c = b + 144
	if c == l1 {
		goto a
	}
	j = b + 180
	k = b + 36
	v = Fn29683(m, j, k)
	if v == 0 {
		goto e
	}
	f = 1
b:
	if f == 0 {
		goto f
	}
	base.MemoryCopy(m, a, c, i(144))
	d = e
g:
	l = l0 + d
	n = 144
	base.MemoryCopy(m, l+n, l, n)
	if d != 0 {
		goto h
	}
	t = l0
i:
	base.MemoryCopy(m, t, a, i(144))
f:
	e = e + 144
	b = c
	goto d
a:
	m.G0 = a + 144
	return
e:
	w = Fn29684(m, j, k)
	if w == 0 {
		f = 0
		goto b
	}
	x = Fn30315(m, c, b)
	f = x
	goto b
j:
	t = g + 144
	goto i
h:
	o = d + -144
	g = o + l0
	q = 36
	r = a + q
	s = g + q
	y = Fn29683(m, r, s)
	if y == 0 {
		goto k
	}
	h = 1
c:
	if h != 0 {
		d = o
		goto g
	}
	goto j
k:
	z = Fn29684(m, r, s)
	if z == 0 {
		h = 0
		goto c
	}
	A = Fn30315(m, a, g)
	h = A
	goto c
}
func Fn30342(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var u, a, e, b, c, j, k, v, w, x, f, d, l, n, o, g i
	var q, r, s, y, z, A, h, t i
	u = m.G0
	a = u - 144
	m.G0 = a
	if l0 == l1 {
		goto a
	}
	e = 0
	b = l0
d:
	c = b + 144
	if c == l1 {
		goto a
	}
	j = b + 236
	k = b + 92
	v = Fn29683(m, j, k)
	if v == 0 {
		goto e
	}
	f = 1
b:
	if f == 0 {
		goto f
	}
	base.MemoryCopy(m, a, c, i(144))
	d = e
g:
	l = l0 + d
	n = 144
	base.MemoryCopy(m, l+n, l, n)
	if d != 0 {
		goto h
	}
	t = l0
i:
	base.MemoryCopy(m, t, a, i(144))
f:
	e = e + 144
	b = c
	goto d
a:
	m.G0 = a + 144
	return
e:
	w = Fn29684(m, j, k)
	if w == 0 {
		f = 0
		goto b
	}
	x = Fn30348(m, c, b)
	f = x
	goto b
j:
	t = g + 144
	goto i
h:
	o = d + -144
	g = o + l0
	q = 92
	r = a + q
	s = g + q
	y = Fn29683(m, r, s)
	if y == 0 {
		goto k
	}
	h = 1
c:
	if h != 0 {
		d = o
		goto g
	}
	goto j
k:
	z = Fn29684(m, r, s)
	if z == 0 {
		h = 0
		goto c
	}
	A = Fn30348(m, a, g)
	h = A
	goto c
}
func Fn30755(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var u, a, e, b, c, j, k, v, w, x, f, d, l, n, o, g i
	var q, r, s, y, z, A, h, t i
	u = m.G0
	a = u - 160
	m.G0 = a
	if l0 == l1 {
		goto a
	}
	e = 0
	b = l0
d:
	c = b + 160
	if c == l1 {
		goto a
	}
	j = b + 196
	k = b + 36
	v = Fn29683(m, j, k)
	if v == 0 {
		goto e
	}
	f = 1
b:
	if f == 0 {
		goto f
	}
	base.MemoryCopy(m, a, c, i(160))
	d = e
g:
	l = l0 + d
	n = 160
	base.MemoryCopy(m, l+n, l, n)
	if d != 0 {
		goto h
	}
	t = l0
i:
	base.MemoryCopy(m, t, a, i(160))
f:
	e = e + 160
	b = c
	goto d
a:
	m.G0 = a + 160
	return
e:
	w = Fn29684(m, j, k)
	if w == 0 {
		f = 0
		goto b
	}
	x = Fn30761(m, c, b)
	f = x
	goto b
j:
	t = g + 160
	goto i
h:
	o = d + -160
	g = o + l0
	q = 36
	r = a + q
	s = g + q
	y = Fn29683(m, r, s)
	if y == 0 {
		goto k
	}
	h = 1
c:
	if h != 0 {
		d = o
		goto g
	}
	goto j
k:
	z = Fn29684(m, r, s)
	if z == 0 {
		h = 0
		goto c
	}
	A = Fn30761(m, a, g)
	h = A
	goto c
}
func Fn31505(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, af, ag, r, b, s, ah, t, l, ai, aj, ak, w, c, x, al i
	var y, n, am, z, an, g, ao, A, B, C, ap, E, aq, h, ar, F i
	var G, H, as, K, at, j, au, L, N, O, av, P, aw, k, ax, Q i
	var R, S, ay, az, T, e, U, aA, V, o, W, aB, aC, X, f, Y i
	var aD, Z, q i
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aa, aN, aO, aP, aQ, aR, ab d
	var aS, aT, aU, aV, aW, ac, aX, aY, aZ, a0, a1, ad, a2, a3, a4, a5 d
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ag = m.G0
	r = 32
	b = ag - r
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	s = b + 24
	aE = Fn29585(m, ae, af, l1, s)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = aE
	*J(p.Add(a, v(u(b))+8)) = 0
	ah = Fn29574(m, b+16, b+8, s)
	a = m.M
	aF = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + r
	if base.F64_gt(aF, d(0)) != 0 {
		goto c
	}
	t = -1
d:
	if ah != 0 {
		goto e
	}
	l = t
f:
	ai = *I(p.Add(a, u(l0)))
	aj = *I(p.Add(a, v(u(l0))+4))
	ak = m.G0
	w = 32
	c = ak - w
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 4607182418800017408
	x = c + 24
	aG = Fn29585(m, ai, aj, l2, x)
	a = m.M
	*D(p.Add(a, v(u(c))+16)) = aG
	*J(p.Add(a, v(u(c))+8)) = 0
	al = Fn29574(m, c+16, c+8, x)
	a = m.M
	aH = *D(p.Add(a, v(u(c))+16))
	m.G0 = c + w
	if base.F64_gt(aH, d(0)) != 0 {
		goto g
	}
	y = -1
h:
	if al != 0 {
		goto i
	}
	n = y
j:
	if l|n != 0 {
		goto k
	}
	am = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, v(u(l0))+4))
	an = m.G0
	g = an - 32
	m.G0 = g
	Fn29647(m, g, am, z, z)
	a = m.M
	ao = Fn29648(m, g)
	a = m.M
	if ao != 0 {
		C = 0
		goto l
	}
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	aJ = *D(p.Add(a, u(g)))
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	aM = *D(p.Add(a, v(u(g))+8))
	aa = base.F64_add(aI, base.F64_add(base.F64_mul(aJ, aK), base.F64_mul(aL, aM)))
	if base.F64_gt(aa, d(0)) != 0 {
		goto m
	}
	A = -1
n:
	if base.F64_eq(aa, d(0)) != 0 {
		goto o
	}
	B = A
p:
	C = B
l:
	m.G0 = g + 32
	ap = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, v(u(l0))+4))
	aq = m.G0
	h = aq - 32
	m.G0 = h
	Fn29647(m, h, ap, E, E)
	a = m.M
	ar = Fn29648(m, h)
	a = m.M
	if ar != 0 {
		H = 0
		goto q
	}
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	aO = *D(p.Add(a, u(h)))
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	aR = *D(p.Add(a, v(u(h))+8))
	ab = base.F64_add(aN, base.F64_add(base.F64_mul(aO, aP), base.F64_mul(aQ, aR)))
	if base.F64_gt(ab, d(0)) != 0 {
		goto r
	}
	F = -1
s:
	if base.F64_eq(ab, d(0)) != 0 {
		goto t
	}
	G = F
u:
	H = G
q:
	m.G0 = h + 32
	return base.B2i32(C < H)
k:
	if l != 0 {
		goto a
	}
	as = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, v(u(l0))+4))
	at = m.G0
	j = at - 32
	m.G0 = j
	Fn29647(m, j, as, K, K)
	a = m.M
	au = Fn29648(m, j)
	a = m.M
	if au != 0 {
		O = 0
		goto v
	}
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	aT = *D(p.Add(a, u(j)))
	aU = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	aW = *D(p.Add(a, v(u(j))+8))
	ac = base.F64_add(aS, base.F64_add(base.F64_mul(aT, aU), base.F64_mul(aV, aW)))
	if base.F64_gt(ac, d(0)) != 0 {
		goto w
	}
	L = -1
x:
	if base.F64_eq(ac, d(0)) != 0 {
		goto y
	}
	N = L
z:
	O = N
v:
	m.G0 = j + 32
	if O != -1 {
		goto a
	}
	return 1
c:
	t = 1
	goto d
e:
	l = 0
	goto f
g:
	y = 1
	goto h
i:
	n = 0
	goto j
m:
	A = 1
	goto n
o:
	B = 0
	goto p
r:
	F = 1
	goto s
t:
	G = 0
	goto u
a:
	if n != 0 {
		goto A
	}
	av = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, v(u(l0))+4))
	aw = m.G0
	k = aw - 32
	m.G0 = k
	Fn29647(m, k, av, P, P)
	a = m.M
	ax = Fn29648(m, k)
	a = m.M
	if ax != 0 {
		S = 0
		goto B
	}
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	aY = *D(p.Add(a, u(k)))
	aZ = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	a1 = *D(p.Add(a, v(u(k))+8))
	ad = base.F64_add(aX, base.F64_add(base.F64_mul(aY, aZ), base.F64_mul(a0, a1)))
	if base.F64_gt(ad, d(0)) != 0 {
		goto C
	}
	Q = -1
D:
	if base.F64_eq(ad, d(0)) != 0 {
		goto E
	}
	R = Q
F:
	S = R
B:
	m.G0 = k + 32
	if S == -1 {
		goto b
	}
A:
	if l == n {
		goto G
	}
	return base.B2i32(l < n)
w:
	L = 1
	goto x
y:
	N = 0
	goto z
b:
	return 0
C:
	Q = 1
	goto D
E:
	R = 0
	goto F
G:
	ay = *I(p.Add(a, v(u(l0))+4))
	az = m.G0
	T = 32
	e = az - T
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = 4607182418800017408
	U = e + 24
	a2 = Fn29585(m, ay, l1, l2, U)
	a = m.M
	*D(p.Add(a, v(u(e))+16)) = a2
	*J(p.Add(a, v(u(e))+8)) = 0
	aA = Fn29574(m, e+16, e+8, U)
	a = m.M
	a3 = *D(p.Add(a, v(u(e))+16))
	m.G0 = e + T
	if base.F64_gt(a3, d(0)) != 0 {
		goto H
	}
	V = -1
I:
	if aA != 0 {
		goto J
	}
	o = V
K:
	if o == 0 {
		goto b
	}
	W = 0
	aB = *I(p.Add(a, v(u(l0))+4))
	aC = m.G0
	X = 32
	f = aC - X
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = 4607182418800017408
	Y = f + 24
	a4 = Fn29585(m, aB, l2, l1, Y)
	a = m.M
	*D(p.Add(a, v(u(f))+16)) = a4
	*J(p.Add(a, v(u(f))+8)) = 0
	aD = Fn29574(m, f+16, f+8, Y)
	a = m.M
	a5 = *D(p.Add(a, v(u(f))+16))
	m.G0 = f + X
	if base.F64_gt(a5, d(0)) != 0 {
		goto L
	}
	Z = -1
M:
	if aD != 0 {
		goto N
	}
	q = Z
O:
	return base.B2i32(o == W-q) & base.B2i32(q < o)
H:
	V = 1
	goto I
J:
	o = 0
	goto K
L:
	Z = 1
	goto M
N:
	q = W
	goto O
}
func Fn31561(m *base.Module, l0 int32) {
	a := m.M
	var q, F, b, f, r, G, H, c, e, J, K, L, s, g, t, N i
	var h, j, O, w, x, P, y, Q, R, z, S, d, k, A, T, U i
	var V, B, C, W, l, D, X, n, o, Y, E i
	q = l0 + 32
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	b = F
f:
	if b != q {
		goto g
	}
	f = 0
	r = 1
h:
	if r&1 == 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if u(G) <= u(f) {
		goto c
	}
	H = *I(p.Add(a, v(u(l0))+28))
	c = H
	e = 0
i:
	if c == q {
		f = f + 1
		r = e
		goto h
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if J != 0 {
		g = e
		goto d
	}
	K = Fn31573(m, l0, c+20)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto j
	}
	if K == 0 {
		g = e
		goto d
	}
	s = 1
	*I(p.Add(a, v(u(c))+24)) = s
	g = s
d:
	t = *I(p.Add(a, v(u(c))+4))
	if t == 0 {
		goto k
	}
	N = Fn31424(m, t)
	a = m.M
	w = N
l:
	c = w
	e = g
	goto i
c:
	return
g:
	x = 1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	switch P {
	case 0:
		l = x
		goto a
	case 1:
		goto m
	default:
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 20, 4)))
	d = S
	k = 0
	A = 1
n:
	T = base.B2i32(d == b+44)
	if d == b+44 {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if U != 1 {
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	if A&1 == 0 {
		goto o
	}
	C = B
p:
	W = Fn31077(m, d)
	a = m.M
	d = W
	k = C
	A = 0
	goto n
j:
	return
k:
	h = c
q:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if h != O {
		h = j
		goto q
	}
	w = j
	goto l
e:
	D = *I(p.Add(a, v(u(b))+4))
	if D == 0 {
		goto r
	}
	X = Fn31424(m, D)
	a = m.M
	E = X
s:
	b = E
	goto f
a:
	*I(p.Add(a, v(u(b))+24)) = l
	goto e
m:
	y = 2
	Q = *I(p.Add(a, v(u(b))+40))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 4)))
	if u(R) < u(y) {
		goto t
	}
	z = y
u:
	l = z
	goto a
t:
	z = 1
	goto u
v:
	if T == 0 {
		goto e
	}
	l = x
	goto a
b:
	goto v
o:
	if k != B {
		goto b
	}
	C = k
	goto p
r:
	n = b
w:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n != Y {
		n = o
		goto w
	}
	E = o
	goto s
}
func Fn32016(m *base.Module, l0 int32) {
	a := m.M
	var q, F, b, f, r, G, H, c, e, J, K, L, s, g, t, N i
	var h, j, O, w, x, P, y, Q, R, z, S, d, k, A, T, U i
	var V, B, C, W, l, D, X, n, o, Y, E i
	q = l0 + 32
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	b = F
f:
	if b != q {
		goto g
	}
	f = 0
	r = 1
h:
	if r&1 == 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if u(G) <= u(f) {
		goto c
	}
	H = *I(p.Add(a, v(u(l0))+28))
	c = H
	e = 0
i:
	if c == q {
		f = f + 1
		r = e
		goto h
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if J != 0 {
		g = e
		goto d
	}
	K = Fn32026(m, l0, c+20)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto j
	}
	if K == 0 {
		g = e
		goto d
	}
	s = 1
	*I(p.Add(a, v(u(c))+24)) = s
	g = s
d:
	t = *I(p.Add(a, v(u(c))+4))
	if t == 0 {
		goto k
	}
	N = Fn31424(m, t)
	a = m.M
	w = N
l:
	c = w
	e = g
	goto i
c:
	return
g:
	x = 1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	switch P {
	case 0:
		l = x
		goto a
	case 1:
		goto m
	default:
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 20, 4)))
	d = S
	k = 0
	A = 1
n:
	T = base.B2i32(d == b+44)
	if d == b+44 {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if U != 1 {
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	if A&1 == 0 {
		goto o
	}
	C = B
p:
	W = Fn31077(m, d)
	a = m.M
	d = W
	k = C
	A = 0
	goto n
j:
	return
k:
	h = c
q:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if h != O {
		h = j
		goto q
	}
	w = j
	goto l
e:
	D = *I(p.Add(a, v(u(b))+4))
	if D == 0 {
		goto r
	}
	X = Fn31424(m, D)
	a = m.M
	E = X
s:
	b = E
	goto f
a:
	*I(p.Add(a, v(u(b))+24)) = l
	goto e
m:
	y = 2
	Q = *I(p.Add(a, v(u(b))+40))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 4)))
	if u(R) < u(y) {
		goto t
	}
	z = y
u:
	l = z
	goto a
t:
	z = 1
	goto u
v:
	if T == 0 {
		goto e
	}
	l = x
	goto a
b:
	goto v
o:
	if k != B {
		goto b
	}
	C = k
	goto p
r:
	n = b
w:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n != Y {
		n = o
		goto w
	}
	E = o
	goto s
}
func Fn32507(m *base.Module, l0 int32) {
	a := m.M
	var q, F, b, f, r, G, H, c, e, J, K, L, s, g, t, N i
	var h, j, O, w, x, P, y, Q, R, z, S, d, k, A, T, U i
	var V, B, C, W, l, D, X, n, o, Y, E i
	q = l0 + 32
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	b = F
f:
	if b != q {
		goto g
	}
	f = 0
	r = 1
h:
	if r&1 == 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if u(G) <= u(f) {
		goto c
	}
	H = *I(p.Add(a, v(u(l0))+28))
	c = H
	e = 0
i:
	if c == q {
		f = f + 1
		r = e
		goto h
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if J != 0 {
		g = e
		goto d
	}
	K = Fn32517(m, l0, c+20)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto j
	}
	if K == 0 {
		g = e
		goto d
	}
	s = 1
	*I(p.Add(a, v(u(c))+24)) = s
	g = s
d:
	t = *I(p.Add(a, v(u(c))+4))
	if t == 0 {
		goto k
	}
	N = Fn31424(m, t)
	a = m.M
	w = N
l:
	c = w
	e = g
	goto i
c:
	return
g:
	x = 1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	switch P {
	case 0:
		l = x
		goto a
	case 1:
		goto m
	default:
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 20, 4)))
	d = S
	k = 0
	A = 1
n:
	T = base.B2i32(d == b+44)
	if d == b+44 {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if U != 1 {
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	if A&1 == 0 {
		goto o
	}
	C = B
p:
	W = Fn31077(m, d)
	a = m.M
	d = W
	k = C
	A = 0
	goto n
j:
	return
k:
	h = c
q:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if h != O {
		h = j
		goto q
	}
	w = j
	goto l
e:
	D = *I(p.Add(a, v(u(b))+4))
	if D == 0 {
		goto r
	}
	X = Fn31424(m, D)
	a = m.M
	E = X
s:
	b = E
	goto f
a:
	*I(p.Add(a, v(u(b))+24)) = l
	goto e
m:
	y = 2
	Q = *I(p.Add(a, v(u(b))+40))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 4)))
	if u(R) < u(y) {
		goto t
	}
	z = y
u:
	l = z
	goto a
t:
	z = 1
	goto u
v:
	if T == 0 {
		goto e
	}
	l = x
	goto a
b:
	goto v
o:
	if k != B {
		goto b
	}
	C = k
	goto p
r:
	n = b
w:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n != Y {
		n = o
		goto w
	}
	E = o
	goto s
}
func Fn32653(m *base.Module, l0 int32) {
	a := m.M
	var q, F, b, f, r, G, H, c, e, J, K, L, s, g, t, N i
	var h, j, O, w, x, P, y, Q, R, z, S, d, k, A, T, U i
	var V, B, C, W, l, D, X, n, o, Y, E i
	q = l0 + 32
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	b = F
f:
	if b != q {
		goto g
	}
	f = 0
	r = 1
h:
	if r&1 == 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if u(G) <= u(f) {
		goto c
	}
	H = *I(p.Add(a, v(u(l0))+28))
	c = H
	e = 0
i:
	if c == q {
		f = f + 1
		r = e
		goto h
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if J != 0 {
		g = e
		goto d
	}
	K = Fn32663(m, l0, c+20)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto j
	}
	if K == 0 {
		g = e
		goto d
	}
	s = 1
	*I(p.Add(a, v(u(c))+24)) = s
	g = s
d:
	t = *I(p.Add(a, v(u(c))+4))
	if t == 0 {
		goto k
	}
	N = Fn31424(m, t)
	a = m.M
	w = N
l:
	c = w
	e = g
	goto i
c:
	return
g:
	x = 1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	switch P {
	case 0:
		l = x
		goto a
	case 1:
		goto m
	default:
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 20, 4)))
	d = S
	k = 0
	A = 1
n:
	T = base.B2i32(d == b+44)
	if d == b+44 {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if U != 1 {
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	if A&1 == 0 {
		goto o
	}
	C = B
p:
	W = Fn31077(m, d)
	a = m.M
	d = W
	k = C
	A = 0
	goto n
j:
	return
k:
	h = c
q:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if h != O {
		h = j
		goto q
	}
	w = j
	goto l
e:
	D = *I(p.Add(a, v(u(b))+4))
	if D == 0 {
		goto r
	}
	X = Fn31424(m, D)
	a = m.M
	E = X
s:
	b = E
	goto f
a:
	*I(p.Add(a, v(u(b))+24)) = l
	goto e
m:
	y = 2
	Q = *I(p.Add(a, v(u(b))+40))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 4)))
	if u(R) < u(y) {
		goto t
	}
	z = y
u:
	l = z
	goto a
t:
	z = 1
	goto u
v:
	if T == 0 {
		goto e
	}
	l = x
	goto a
b:
	goto v
o:
	if k != B {
		goto b
	}
	C = k
	goto p
r:
	n = b
w:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n != Y {
		n = o
		goto w
	}
	E = o
	goto s
}
func Fn32792(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var u, a, e, b, c, j, k, v, w, x, f, d, l, n, o, g i
	var q, r, s, y, z, A, h, t i
	u = m.G0
	a = u - 160
	m.G0 = a
	if l0 == l1 {
		goto a
	}
	e = 0
	b = l0
d:
	c = b + 160
	if c == l1 {
		goto a
	}
	j = b + 196
	k = b + 36
	v = Fn29683(m, j, k)
	if v == 0 {
		goto e
	}
	f = 1
b:
	if f == 0 {
		goto f
	}
	base.MemoryCopy(m, a, c, i(160))
	d = e
g:
	l = l0 + d
	n = 160
	base.MemoryCopy(m, l+n, l, n)
	if d != 0 {
		goto h
	}
	t = l0
i:
	base.MemoryCopy(m, t, a, i(160))
f:
	e = e + 160
	b = c
	goto d
a:
	m.G0 = a + 160
	return
e:
	w = Fn29684(m, j, k)
	if w == 0 {
		f = 0
		goto b
	}
	x = Fn32798(m, c, b)
	f = x
	goto b
j:
	t = g + 160
	goto i
h:
	o = d + -160
	g = o + l0
	q = 36
	r = a + q
	s = g + q
	y = Fn29683(m, r, s)
	if y == 0 {
		goto k
	}
	h = 1
c:
	if h != 0 {
		d = o
		goto g
	}
	goto j
k:
	z = Fn29684(m, r, s)
	if z == 0 {
		h = 0
		goto c
	}
	A = Fn32798(m, a, g)
	h = A
	goto c
}
func Fn33499(m *base.Module, l0 int32) {
	a := m.M
	var q, F, b, f, r, G, H, c, e, J, K, L, s, g, t, N i
	var h, j, O, w, x, P, y, Q, R, z, S, d, k, A, T, U i
	var V, B, C, W, l, D, X, n, o, Y, E i
	q = l0 + 32
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	b = F
f:
	if b != q {
		goto g
	}
	f = 0
	r = 1
h:
	if r&1 == 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if u(G) <= u(f) {
		goto c
	}
	H = *I(p.Add(a, v(u(l0))+28))
	c = H
	e = 0
i:
	if c == q {
		f = f + 1
		r = e
		goto h
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if J != 0 {
		g = e
		goto d
	}
	K = Fn33509(m, l0, c+20)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto j
	}
	if K == 0 {
		g = e
		goto d
	}
	s = 1
	*I(p.Add(a, v(u(c))+24)) = s
	g = s
d:
	t = *I(p.Add(a, v(u(c))+4))
	if t == 0 {
		goto k
	}
	N = Fn31424(m, t)
	a = m.M
	w = N
l:
	c = w
	e = g
	goto i
c:
	return
g:
	x = 1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	switch P {
	case 0:
		l = x
		goto a
	case 1:
		goto m
	default:
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 20, 4)))
	d = S
	k = 0
	A = 1
n:
	T = base.B2i32(d == b+44)
	if d == b+44 {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if U != 1 {
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	if A&1 == 0 {
		goto o
	}
	C = B
p:
	W = Fn31077(m, d)
	a = m.M
	d = W
	k = C
	A = 0
	goto n
j:
	return
k:
	h = c
q:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if h != O {
		h = j
		goto q
	}
	w = j
	goto l
e:
	D = *I(p.Add(a, v(u(b))+4))
	if D == 0 {
		goto r
	}
	X = Fn31424(m, D)
	a = m.M
	E = X
s:
	b = E
	goto f
a:
	*I(p.Add(a, v(u(b))+24)) = l
	goto e
m:
	y = 2
	Q = *I(p.Add(a, v(u(b))+40))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 4)))
	if u(R) < u(y) {
		goto t
	}
	z = y
u:
	l = z
	goto a
t:
	z = 1
	goto u
v:
	if T == 0 {
		goto e
	}
	l = x
	goto a
b:
	goto v
o:
	if k != B {
		goto b
	}
	C = k
	goto p
r:
	n = b
w:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n != Y {
		n = o
		goto w
	}
	E = o
	goto s
}
func Fn33731(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, g, d, n, c, o, q, r, s, t, w, h, x, y, e i
	var z, A, B, k, f, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q j
	_, _, _, _ = r, t, x, D
	l = m.G0
	b = l - 32
	m.G0 = b
	if l0 != 0 {
		goto d
	}
	g = 1498951
e:
	d = Fn9646(m, b+20, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	c = Fn9646(m, b+8, 1516507)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	Fn33735(m, d, 1498986, 412659)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn33736(m, c, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn7966(m, c, 1550077)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l1 != 0 {
		goto f
	}
	h = 258344
g:
	x = Fn7966(m, c, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = Fn33737(m, b, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn33738(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = l0
	goto e
b:
	return
c:
	J = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < K {
		goto i
	}
	L = *I(p.Add(a, u(d)))
	N = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(J)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto b
a:
	E = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < F {
		goto j
	}
	G = *I(p.Add(a, u(c)))
	H = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto c
f:
	h = l1
	goto g
h:
	B = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9706800
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	f = -1
	C = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, k+-4, i(0), 4))), base.Ui32(f)))
	if f < C+f {
		goto k
	}
	Fn9016(m, k+-12)
	a = m.M
k:
	D = Fn8959(m, e)
	a = m.M
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto a
}
func Fn33733(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, g, d, n, c, o, q, r, s, t, w, h, x, y, e i
	var z, A, B, k, f, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q j
	_, _, _, _ = r, t, x, D
	l = m.G0
	b = l - 32
	m.G0 = b
	if l0 != 0 {
		goto d
	}
	g = 1498951
e:
	d = Fn9646(m, b+20, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	c = Fn9646(m, b+8, 1516507)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	Fn33735(m, d, 1498986, 412654)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn33736(m, c, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn7966(m, c, 1550077)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l1 != 0 {
		goto f
	}
	h = 258344
g:
	x = Fn7966(m, c, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = Fn33737(m, b, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn33738(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = l0
	goto e
b:
	return
c:
	J = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < K {
		goto i
	}
	L = *I(p.Add(a, u(d)))
	N = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(J)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto b
a:
	E = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < F {
		goto j
	}
	G = *I(p.Add(a, u(c)))
	H = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto c
f:
	h = l1
	goto g
h:
	B = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9706800
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	f = -1
	C = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, k+-4, i(0), 4))), base.Ui32(f)))
	if f < C+f {
		goto k
	}
	Fn9016(m, k+-12)
	a = m.M
k:
	D = Fn8959(m, e)
	a = m.M
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto a
}
func Fn33966(m *base.Module, l0 int32) {
	a := m.M
	var q, F, b, f, r, G, H, c, e, J, K, L, s, g, t, N i
	var h, j, O, w, x, P, y, Q, R, z, S, d, k, A, T, U i
	var V, B, C, W, l, D, X, n, o, Y, E i
	q = l0 + 32
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	b = F
f:
	if b != q {
		goto g
	}
	f = 0
	r = 1
h:
	if r&1 == 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if u(G) <= u(f) {
		goto c
	}
	H = *I(p.Add(a, v(u(l0))+28))
	c = H
	e = 0
i:
	if c == q {
		f = f + 1
		r = e
		goto h
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if J != 0 {
		g = e
		goto d
	}
	K = Fn33976(m, l0, c+20)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto j
	}
	if K == 0 {
		g = e
		goto d
	}
	s = 1
	*I(p.Add(a, v(u(c))+24)) = s
	g = s
d:
	t = *I(p.Add(a, v(u(c))+4))
	if t == 0 {
		goto k
	}
	N = Fn31424(m, t)
	a = m.M
	w = N
l:
	c = w
	e = g
	goto i
c:
	return
g:
	x = 1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	switch P {
	case 0:
		l = x
		goto a
	case 1:
		goto m
	default:
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 20, 4)))
	d = S
	k = 0
	A = 1
n:
	T = base.B2i32(d == b+44)
	if d == b+44 {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if U != 1 {
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	if A&1 == 0 {
		goto o
	}
	C = B
p:
	W = Fn31077(m, d)
	a = m.M
	d = W
	k = C
	A = 0
	goto n
j:
	return
k:
	h = c
q:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if h != O {
		h = j
		goto q
	}
	w = j
	goto l
e:
	D = *I(p.Add(a, v(u(b))+4))
	if D == 0 {
		goto r
	}
	X = Fn31424(m, D)
	a = m.M
	E = X
s:
	b = E
	goto f
a:
	*I(p.Add(a, v(u(b))+24)) = l
	goto e
m:
	y = 2
	Q = *I(p.Add(a, v(u(b))+40))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 4)))
	if u(R) < u(y) {
		goto t
	}
	z = y
u:
	l = z
	goto a
t:
	z = 1
	goto u
v:
	if T == 0 {
		goto e
	}
	l = x
	goto a
b:
	goto v
o:
	if k != B {
		goto b
	}
	C = k
	goto p
r:
	n = b
w:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n != Y {
		n = o
		goto w
	}
	E = o
	goto s
}
func Fn34491(m *base.Module, l0 int32) {
	a := m.M
	var q, F, b, f, r, G, H, c, e, J, K, L, s, g, t, N i
	var h, j, O, w, x, P, y, Q, R, z, S, d, k, A, T, U i
	var V, B, C, W, l, D, X, n, o, Y, E i
	q = l0 + 32
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	b = F
f:
	if b != q {
		goto g
	}
	f = 0
	r = 1
h:
	if r&1 == 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if u(G) <= u(f) {
		goto c
	}
	H = *I(p.Add(a, v(u(l0))+28))
	c = H
	e = 0
i:
	if c == q {
		f = f + 1
		r = e
		goto h
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if J != 0 {
		g = e
		goto d
	}
	K = Fn34501(m, l0, c+20)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto j
	}
	if K == 0 {
		g = e
		goto d
	}
	s = 1
	*I(p.Add(a, v(u(c))+24)) = s
	g = s
d:
	t = *I(p.Add(a, v(u(c))+4))
	if t == 0 {
		goto k
	}
	N = Fn31424(m, t)
	a = m.M
	w = N
l:
	c = w
	e = g
	goto i
c:
	return
g:
	x = 1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	switch P {
	case 0:
		l = x
		goto a
	case 1:
		goto m
	default:
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 20, 4)))
	d = S
	k = 0
	A = 1
n:
	T = base.B2i32(d == b+44)
	if d == b+44 {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if U != 1 {
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	if A&1 == 0 {
		goto o
	}
	C = B
p:
	W = Fn31077(m, d)
	a = m.M
	d = W
	k = C
	A = 0
	goto n
j:
	return
k:
	h = c
q:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if h != O {
		h = j
		goto q
	}
	w = j
	goto l
e:
	D = *I(p.Add(a, v(u(b))+4))
	if D == 0 {
		goto r
	}
	X = Fn31424(m, D)
	a = m.M
	E = X
s:
	b = E
	goto f
a:
	*I(p.Add(a, v(u(b))+24)) = l
	goto e
m:
	y = 2
	Q = *I(p.Add(a, v(u(b))+40))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 4)))
	if u(R) < u(y) {
		goto t
	}
	z = y
u:
	l = z
	goto a
t:
	z = 1
	goto u
v:
	if T == 0 {
		goto e
	}
	l = x
	goto a
b:
	goto v
o:
	if k != B {
		goto b
	}
	C = k
	goto p
r:
	n = b
w:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n != Y {
		n = o
		goto w
	}
	E = o
	goto s
}
func Fn34637(m *base.Module, l0 int32) {
	a := m.M
	var q, F, b, f, r, G, H, c, e, J, K, L, s, g, t, N i
	var h, j, O, w, x, P, y, Q, R, z, S, d, k, A, T, U i
	var V, B, C, W, l, D, X, n, o, Y, E i
	q = l0 + 32
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	b = F
f:
	if b != q {
		goto g
	}
	f = 0
	r = 1
h:
	if r&1 == 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if u(G) <= u(f) {
		goto c
	}
	H = *I(p.Add(a, v(u(l0))+28))
	c = H
	e = 0
i:
	if c == q {
		f = f + 1
		r = e
		goto h
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if J != 0 {
		g = e
		goto d
	}
	K = Fn34647(m, l0, c+20)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto j
	}
	if K == 0 {
		g = e
		goto d
	}
	s = 1
	*I(p.Add(a, v(u(c))+24)) = s
	g = s
d:
	t = *I(p.Add(a, v(u(c))+4))
	if t == 0 {
		goto k
	}
	N = Fn31424(m, t)
	a = m.M
	w = N
l:
	c = w
	e = g
	goto i
c:
	return
g:
	x = 1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	switch P {
	case 0:
		l = x
		goto a
	case 1:
		goto m
	default:
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 20, 4)))
	d = S
	k = 0
	A = 1
n:
	T = base.B2i32(d == b+44)
	if d == b+44 {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if U != 1 {
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	if A&1 == 0 {
		goto o
	}
	C = B
p:
	W = Fn31077(m, d)
	a = m.M
	d = W
	k = C
	A = 0
	goto n
j:
	return
k:
	h = c
q:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if h != O {
		h = j
		goto q
	}
	w = j
	goto l
e:
	D = *I(p.Add(a, v(u(b))+4))
	if D == 0 {
		goto r
	}
	X = Fn31424(m, D)
	a = m.M
	E = X
s:
	b = E
	goto f
a:
	*I(p.Add(a, v(u(b))+24)) = l
	goto e
m:
	y = 2
	Q = *I(p.Add(a, v(u(b))+40))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 4)))
	if u(R) < u(y) {
		goto t
	}
	z = y
u:
	l = z
	goto a
t:
	z = 1
	goto u
v:
	if T == 0 {
		goto e
	}
	l = x
	goto a
b:
	goto v
o:
	if k != B {
		goto b
	}
	C = k
	goto p
r:
	n = b
w:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n != Y {
		n = o
		goto w
	}
	E = o
	goto s
}
func Fn34737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, l, n, o, q, d, r, s, t, w, e, f, g, x, y i
	var z, h, A, B, C, D, E, j, F, G, H, J, K, L, N, O i
	var b i
	c = l0 + 20
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, l1, c)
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
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	t = m.T0[s].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		b = 1
		goto c
	}
	e = 24
	f = 0
d:
	g = f + 1
	x = *I(p.Add(a, v(u(l0))+8))
	y = *I(p.Add(a, v(u(l0))+4))
	z = base.I32_div_s(x-y, i(24))
	if u(z) <= u(g) {
		goto b
	}
	h = 1
	A = *I(p.Add(a, u(l1)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 72, 4)))
	C = m.T0[B].(func(*base.Module, i, i) i)(m, l1, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		b = h
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+4))
	j = E + e
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	H = m.T0[G].(func(*base.Module, i, i) i)(m, j, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 0 {
		e = e + 24
		f = g
		goto d
	}
	b = h
c:
	return b
b:
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 120, 4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, l1, c)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		b = N
		goto c
	}
a:
	return 0
}
func Fn34739(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, l, n, o, q, d, r, s, t, w, e, f, g, x, y i
	var z, h, A, B, C, D, E, j, F, G, H, J, K, L, N, O i
	var b i
	c = l0 + 20
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, l1, c)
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
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	t = m.T0[s].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		b = 1
		goto c
	}
	e = 24
	f = 0
d:
	g = f + 1
	x = *I(p.Add(a, v(u(l0))+8))
	y = *I(p.Add(a, v(u(l0))+4))
	z = base.I32_div_s(x-y, i(24))
	if u(z) <= u(g) {
		goto b
	}
	h = 1
	A = *I(p.Add(a, u(l1)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 72, 4)))
	C = m.T0[B].(func(*base.Module, i, i) i)(m, l1, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		b = h
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+4))
	j = E + e
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	H = m.T0[G].(func(*base.Module, i, i) i)(m, j, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 0 {
		e = e + 24
		f = g
		goto d
	}
	b = h
c:
	return b
b:
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 120, 4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, l1, c)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		b = N
		goto c
	}
a:
	return 0
}
func Fn35346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, A, g, C, e, D, E, F, l, n, G, o, H, J, K, L i
	var c, h, N, j, O, f, P, Q, R, q, r, S, s, T, U, V i
	var W, d, t, X, Y, w, Z, aa, x, ab, y, ac, ad, z i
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
	Fn35345(m, l2, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	Fn35345(m, l2, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
h:
	if t == 0 {
		z = h
		goto i
	}
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(x)
	ab = 0
	*B(p.Add(a, v(u(l0))+92)) = b(ab)
	y = 3
	*I(p.Add(a, v(u(l0))+96)) = y
	*I(p.Add(a, v(u(l0))+32)) = 2
	*I(p.Add(a, v(u(l0))+16)) = y
	Fn35345(m, l2, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	Fn35345(m, l2, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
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
func Fn35745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, l, n, c, o, q, r, e, s, t, f, w, x, g, y i
	var h, z, A, j i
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
	Fn35744(m, l2, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	Fn35744(m, l2, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	if e == 0 {
		j = c
		goto g
	}
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(g)
	y = 0
	*B(p.Add(a, v(u(l0))+92)) = b(y)
	h = 3
	*I(p.Add(a, v(u(l0))+96)) = h
	*I(p.Add(a, v(u(l0))+32)) = 2
	*I(p.Add(a, v(u(l0))+16)) = h
	Fn35744(m, l2, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	Fn35744(m, l2, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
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
func Fn36242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, af, ag, r, b, s, ah, t, l, ai, aj, ak, w, c, x, al i
	var y, n, am, z, an, g, ao, A, B, C, ap, E, aq, h, ar, F i
	var G, H, as, K, at, j, au, L, N, O, av, P, aw, k, ax, Q i
	var R, S, ay, az, T, e, U, aA, V, o, W, aB, aC, X, f, Y i
	var aD, Z, q i
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aa, aN, aO, aP, aQ, aR, ab d
	var aS, aT, aU, aV, aW, ac, aX, aY, aZ, a0, a1, ad, a2, a3, a4, a5 d
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ag = m.G0
	r = 32
	b = ag - r
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	s = b + 24
	aE = Fn29585(m, ae, af, l1, s)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = aE
	*J(p.Add(a, v(u(b))+8)) = 0
	ah = Fn29574(m, b+16, b+8, s)
	a = m.M
	aF = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + r
	if base.F64_gt(aF, d(0)) != 0 {
		goto c
	}
	t = -1
d:
	if ah != 0 {
		goto e
	}
	l = t
f:
	ai = *I(p.Add(a, u(l0)))
	aj = *I(p.Add(a, v(u(l0))+4))
	ak = m.G0
	w = 32
	c = ak - w
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 4607182418800017408
	x = c + 24
	aG = Fn29585(m, ai, aj, l2, x)
	a = m.M
	*D(p.Add(a, v(u(c))+16)) = aG
	*J(p.Add(a, v(u(c))+8)) = 0
	al = Fn29574(m, c+16, c+8, x)
	a = m.M
	aH = *D(p.Add(a, v(u(c))+16))
	m.G0 = c + w
	if base.F64_gt(aH, d(0)) != 0 {
		goto g
	}
	y = -1
h:
	if al != 0 {
		goto i
	}
	n = y
j:
	if l|n != 0 {
		goto k
	}
	am = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, v(u(l0))+4))
	an = m.G0
	g = an - 32
	m.G0 = g
	Fn29647(m, g, am, z, z)
	a = m.M
	ao = Fn29648(m, g)
	a = m.M
	if ao != 0 {
		C = 0
		goto l
	}
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	aJ = *D(p.Add(a, u(g)))
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	aM = *D(p.Add(a, v(u(g))+8))
	aa = base.F64_add(aI, base.F64_add(base.F64_mul(aJ, aK), base.F64_mul(aL, aM)))
	if base.F64_gt(aa, d(0)) != 0 {
		goto m
	}
	A = -1
n:
	if base.F64_eq(aa, d(0)) != 0 {
		goto o
	}
	B = A
p:
	C = B
l:
	m.G0 = g + 32
	ap = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, v(u(l0))+4))
	aq = m.G0
	h = aq - 32
	m.G0 = h
	Fn29647(m, h, ap, E, E)
	a = m.M
	ar = Fn29648(m, h)
	a = m.M
	if ar != 0 {
		H = 0
		goto q
	}
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	aO = *D(p.Add(a, u(h)))
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	aR = *D(p.Add(a, v(u(h))+8))
	ab = base.F64_add(aN, base.F64_add(base.F64_mul(aO, aP), base.F64_mul(aQ, aR)))
	if base.F64_gt(ab, d(0)) != 0 {
		goto r
	}
	F = -1
s:
	if base.F64_eq(ab, d(0)) != 0 {
		goto t
	}
	G = F
u:
	H = G
q:
	m.G0 = h + 32
	return base.B2i32(C < H)
k:
	if l != 0 {
		goto a
	}
	as = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, v(u(l0))+4))
	at = m.G0
	j = at - 32
	m.G0 = j
	Fn29647(m, j, as, K, K)
	a = m.M
	au = Fn29648(m, j)
	a = m.M
	if au != 0 {
		O = 0
		goto v
	}
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	aT = *D(p.Add(a, u(j)))
	aU = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	aW = *D(p.Add(a, v(u(j))+8))
	ac = base.F64_add(aS, base.F64_add(base.F64_mul(aT, aU), base.F64_mul(aV, aW)))
	if base.F64_gt(ac, d(0)) != 0 {
		goto w
	}
	L = -1
x:
	if base.F64_eq(ac, d(0)) != 0 {
		goto y
	}
	N = L
z:
	O = N
v:
	m.G0 = j + 32
	if O != -1 {
		goto a
	}
	return 1
c:
	t = 1
	goto d
e:
	l = 0
	goto f
g:
	y = 1
	goto h
i:
	n = 0
	goto j
m:
	A = 1
	goto n
o:
	B = 0
	goto p
r:
	F = 1
	goto s
t:
	G = 0
	goto u
a:
	if n != 0 {
		goto A
	}
	av = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, v(u(l0))+4))
	aw = m.G0
	k = aw - 32
	m.G0 = k
	Fn29647(m, k, av, P, P)
	a = m.M
	ax = Fn29648(m, k)
	a = m.M
	if ax != 0 {
		S = 0
		goto B
	}
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	aY = *D(p.Add(a, u(k)))
	aZ = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	a1 = *D(p.Add(a, v(u(k))+8))
	ad = base.F64_add(aX, base.F64_add(base.F64_mul(aY, aZ), base.F64_mul(a0, a1)))
	if base.F64_gt(ad, d(0)) != 0 {
		goto C
	}
	Q = -1
D:
	if base.F64_eq(ad, d(0)) != 0 {
		goto E
	}
	R = Q
F:
	S = R
B:
	m.G0 = k + 32
	if S == -1 {
		goto b
	}
A:
	if l == n {
		goto G
	}
	return base.B2i32(n < l)
w:
	L = 1
	goto x
y:
	N = 0
	goto z
b:
	return 0
C:
	Q = 1
	goto D
E:
	R = 0
	goto F
G:
	ay = *I(p.Add(a, v(u(l0))+4))
	az = m.G0
	T = 32
	e = az - T
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = 4607182418800017408
	U = e + 24
	a2 = Fn29585(m, ay, l1, l2, U)
	a = m.M
	*D(p.Add(a, v(u(e))+16)) = a2
	*J(p.Add(a, v(u(e))+8)) = 0
	aA = Fn29574(m, e+16, e+8, U)
	a = m.M
	a3 = *D(p.Add(a, v(u(e))+16))
	m.G0 = e + T
	if base.F64_gt(a3, d(0)) != 0 {
		goto H
	}
	V = -1
I:
	if aA != 0 {
		goto J
	}
	o = V
K:
	if o == 0 {
		goto b
	}
	W = 0
	aB = *I(p.Add(a, v(u(l0))+4))
	aC = m.G0
	X = 32
	f = aC - X
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = 4607182418800017408
	Y = f + 24
	a4 = Fn29585(m, aB, l2, l1, Y)
	a = m.M
	*D(p.Add(a, v(u(f))+16)) = a4
	*J(p.Add(a, v(u(f))+8)) = 0
	aD = Fn29574(m, f+16, f+8, Y)
	a = m.M
	a5 = *D(p.Add(a, v(u(f))+16))
	m.G0 = f + X
	if base.F64_gt(a5, d(0)) != 0 {
		goto L
	}
	Z = -1
M:
	if aD != 0 {
		goto N
	}
	q = Z
O:
	return base.B2i32(o == W-q) & base.B2i32(o < q)
H:
	V = 1
	goto I
J:
	o = 0
	goto K
L:
	Z = 1
	goto M
N:
	q = W
	goto O
}
func Fn37233(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var u, a, e, b, c, j, k, v, w, x, f, d, l, n, o, g i
	var q, r, s, y, z, A, h, t i
	u = m.G0
	a = u - 144
	m.G0 = a
	if l0 == l1 {
		goto a
	}
	e = 0
	b = l0
d:
	c = b + 144
	if c == l1 {
		goto a
	}
	j = b + 180
	k = b + 36
	v = Fn29683(m, j, k)
	if v == 0 {
		goto e
	}
	f = 1
b:
	if f == 0 {
		goto f
	}
	base.MemoryCopy(m, a, c, i(144))
	d = e
g:
	l = l0 + d
	n = 144
	base.MemoryCopy(m, l+n, l, n)
	if d != 0 {
		goto h
	}
	t = l0
i:
	base.MemoryCopy(m, t, a, i(144))
f:
	e = e + 144
	b = c
	goto d
a:
	m.G0 = a + 144
	return
e:
	w = Fn29684(m, j, k)
	if w == 0 {
		f = 0
		goto b
	}
	x = Fn37239(m, c, b)
	f = x
	goto b
j:
	t = g + 144
	goto i
h:
	o = d + -144
	g = o + l0
	q = 36
	r = a + q
	s = g + q
	y = Fn29683(m, r, s)
	if y == 0 {
		goto k
	}
	h = 1
c:
	if h != 0 {
		d = o
		goto g
	}
	goto j
k:
	z = Fn29684(m, r, s)
	if z == 0 {
		h = 0
		goto c
	}
	A = Fn37239(m, a, g)
	h = A
	goto c
}
func Fn37255(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var u, a, e, b, c, j, k, v, w, x, f, d, l, n, o, g i
	var q, r, s, y, z, A, h, t i
	u = m.G0
	a = u - 144
	m.G0 = a
	if l0 == l1 {
		goto a
	}
	e = 0
	b = l0
d:
	c = b + 144
	if c == l1 {
		goto a
	}
	j = b + 236
	k = b + 92
	v = Fn29683(m, j, k)
	if v == 0 {
		goto e
	}
	f = 1
b:
	if f == 0 {
		goto f
	}
	base.MemoryCopy(m, a, c, i(144))
	d = e
g:
	l = l0 + d
	n = 144
	base.MemoryCopy(m, l+n, l, n)
	if d != 0 {
		goto h
	}
	t = l0
i:
	base.MemoryCopy(m, t, a, i(144))
f:
	e = e + 144
	b = c
	goto d
a:
	m.G0 = a + 144
	return
e:
	w = Fn29684(m, j, k)
	if w == 0 {
		f = 0
		goto b
	}
	x = Fn37261(m, c, b)
	f = x
	goto b
j:
	t = g + 144
	goto i
h:
	o = d + -144
	g = o + l0
	q = 92
	r = a + q
	s = g + q
	y = Fn29683(m, r, s)
	if y == 0 {
		goto k
	}
	h = 1
c:
	if h != 0 {
		d = o
		goto g
	}
	goto j
k:
	z = Fn29684(m, r, s)
	if z == 0 {
		h = 0
		goto c
	}
	A = Fn37261(m, a, g)
	h = A
	goto c
}
func Fn37592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, Q, B, C, b, c, R, f, S, n, T, g, U, t, e, w i
	var r, x, y, z, V, W, E, X, h, Y, F, G, H, Z, o, aa i
	var ab, K, ac, k, L, ad, N, O, ae, l, af, A, ag, ah, P, q i
	var ai, aj, ak, al, am j
	var an, ao d
	s = 0
	Q = m.G0
	B = 16
	C = Q - B
	m.G0 = C
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	R = m.G0
	f = R - B
	m.G0 = f
	if c == b {
		n = b
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = l2
	*I(p.Add(a, v(u(f))+8)) = c
	ai = *J(p.Add(a, v(u(f))+8))
	*J(p.Add(a, u(f))) = ai
	S = Fn37143(m, c+24, b, f)
	a = m.M
	n = S
b:
	m.G0 = f + 16
	if b == n {
		q = s
		goto a
	}
	T = m.G0
	g = T - 16
	m.G0 = g
	if n == b {
		t = b
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = l2
	*I(p.Add(a, v(u(g))+8)) = n
	aj = *J(p.Add(a, v(u(g))+8))
	*J(p.Add(a, u(g))) = aj
	U = Fn37143(m, n+24, b, g)
	a = m.M
	t = U
c:
	m.G0 = g + 16
	if t == b {
		q = s
		goto a
	}
	w = t
	x = n
	z = c
	e = w
	r = x
	y = z
d:
	if e == b {
		goto e
	}
	V = Fn29558(m, e, r, y)
	a = m.M
	if V != 0 {
		E = 0
		goto f
	}
	W = Fn29555(m, e, r, y)
	a = m.M
	E = base.B2i32(W < 1)
f:
	if E == 0 {
		goto g
	}
	q = 1
a:
	m.G0 = C + 16
	return q
e:
	G = b + -24
	H = 0
	Z = m.G0
	o = Z - 16
	m.G0 = o
	an = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = an
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	*D(p.Add(a, u(o))) = ao
	aa = Fn29370(m, o+8, o)
	a = m.M
	if aa == H {
		K = H
		goto h
	}
	ab = Fn29440(m, c, G)
	a = m.M
	K = ab
h:
	m.G0 = o + 16
	if K == 0 {
		q = s
		goto a
	}
	ac = m.G0
	k = ac - 16
	m.G0 = k
	if b == c {
		N = c
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = l2
	L = b + -24
	*I(p.Add(a, v(u(k))+8)) = L
	al = *J(p.Add(a, v(u(k))+8))
	*J(p.Add(a, u(k))) = al
	ad = Fn37145(m, L, c, k)
	a = m.M
	N = ad
i:
	m.G0 = k + 16
	O = N + -24
	ae = m.G0
	l = ae - 16
	m.G0 = l
	if c == b {
		A = b
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = l2
	*I(p.Add(a, v(u(l))+8)) = c
	am = *J(p.Add(a, v(u(l))+8))
	*J(p.Add(a, u(l))) = am
	af = Fn37143(m, c+24, b, l)
	a = m.M
	A = af
j:
	m.G0 = l + 16
	ag = Fn29558(m, A, c, O)
	a = m.M
	if ag != 0 {
		P = 0
		goto k
	}
	ah = Fn29555(m, A, c, O)
	a = m.M
	P = base.B2i32(ah < 1)
k:
	q = P
	goto a
g:
	X = m.G0
	h = X - 16
	m.G0 = h
	if e == b {
		F = b
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = l2
	*I(p.Add(a, v(u(h))+8)) = e
	ak = *J(p.Add(a, v(u(h))+8))
	*J(p.Add(a, u(h))) = ak
	Y = Fn37143(m, e+24, b, h)
	a = m.M
	F = Y
l:
	m.G0 = h + 16
	w = F
	x = e
	z = r
	e = w
	r = x
	y = z
	goto d
}
func Fn38238(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, V, l, b, c, n, o, q, r, s, t, w, x, W, X, f i
	var h, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, g, y, j, k, z i
	var ai, A, B, aj, e, ak, al, C, E, F, G, am, an, H, ao, J i
	var K, ap, L, N, aq, O, P, ar, Q, as, R, at, au i
	var av, aw, ax, ay, S, T d
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if U != V {
		goto d
	}
	l = 36
	b = l0 + l
	c = l1 + l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if n == o {
		goto e
	}
	f = base.B2i32(n < o)
a:
	if f == 0 {
		goto f
	}
	return 1
d:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	return base.B2i32(at < au)
f:
	h = 0
	Y = *I(p.Add(a, u(b)))
	Z = *I(p.Add(a, u(c)))
	if Y != Z {
		g = h
		goto b
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if aa != ab {
		g = h
		goto b
	}
	ac = *I(p.Add(a, v(u(b))+8))
	ad = *I(p.Add(a, v(u(c))+8))
	if ac != ad {
		g = h
		goto b
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if ae != af {
		g = h
		goto b
	}
	ag = *I(p.Add(a, v(u(b))+4))
	ah = *I(p.Add(a, v(u(c))+4))
	g = base.B2i32(ag == ah)
b:
	if g != 0 {
		goto g
	}
	return 0
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if q != r {
		f = base.B2i32(q < r)
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if s != t {
		f = base.B2i32(s < t)
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if w != x {
		f = base.B2i32(w < x)
		goto a
	}
	W = *I(p.Add(a, v(u(b))+12))
	X = *I(p.Add(a, v(u(c))+12))
	f = base.B2i32(W < X)
	goto a
g:
	y = 56
	j = l0 + y
	k = l1 + y
	z = 0
	av = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(av, aw)), d(50)) == z {
		A = z
		goto h
	}
	ai = Fn29690(m, j, k)
	a = m.M
	A = ai
h:
	if A == 0 {
		goto c
	}
	B = 0
	aj = m.G0
	e = aj - 16
	m.G0 = e
	ax = *D(p.Add(a, u(l0)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = ax
	ay = *D(p.Add(a, u(l1)))
	*D(p.Add(a, u(e))) = ay
	ak = Fn29370(m, e+8, e)
	a = m.M
	if ak == B {
		C = B
		goto i
	}
	al = Fn29652(m, l0, l1)
	a = m.M
	C = al
i:
	m.G0 = e + 16
	if C == 0 {
		goto c
	}
	E = 32
	F = l1 + E
	G = l0 + E
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if am != an {
		goto j
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if 5 < u(H) {
		J = -1
		goto k
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(H<<2)), 10841544, 4)))
	J = ao
k:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if 5 < u(K) {
		L = -1
		goto l
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(K<<2)), 10841544, 4)))
	L = ap
l:
	return base.B2i32(J < L)
c:
	S = *D(p.Add(a, v(u(j))+16))
	T = *D(p.Add(a, v(u(k))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(S, T)), d(50)) == 0 {
		goto m
	}
	as = Fn29607(m, j, k)
	a = m.M
	R = as
n:
	return R
j:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if 5 < u(N) {
		O = -1
		goto o
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(N<<2)), 10889148, 4)))
	O = aq
o:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if 5 < u(P) {
		Q = -1
		goto p
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(P<<2)), 10889148, 4)))
	Q = ar
p:
	return base.B2i32(O < Q)
m:
	R = base.F64_lt(S, T)
	goto n
}
func Fn38551(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, V, l, b, c, n, o, q, r, s, t, w, x, W, X, e i
	var h, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, f, y, j, k, z i
	var ai, A, aj, B, g, C, ak, E, F, G, al, am, H, an, J, K i
	var ao, L, N, ap, O, P, aq, Q, ar, R, as, at i
	var au, av, S, T d
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if U != V {
		goto d
	}
	l = 36
	b = l0 + l
	c = l1 + l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if n == o {
		goto e
	}
	e = base.B2i32(n < o)
a:
	if e == 0 {
		goto f
	}
	return 1
d:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	return base.B2i32(as < at)
f:
	h = 0
	Y = *I(p.Add(a, u(b)))
	Z = *I(p.Add(a, u(c)))
	if Y != Z {
		f = h
		goto b
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if aa != ab {
		f = h
		goto b
	}
	ac = *I(p.Add(a, v(u(b))+8))
	ad = *I(p.Add(a, v(u(c))+8))
	if ac != ad {
		f = h
		goto b
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if ae != af {
		f = h
		goto b
	}
	ag = *I(p.Add(a, v(u(b))+4))
	ah = *I(p.Add(a, v(u(c))+4))
	f = base.B2i32(ag == ah)
b:
	if f != 0 {
		goto g
	}
	return 0
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if q != r {
		e = base.B2i32(q < r)
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if s != t {
		e = base.B2i32(s < t)
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if w != x {
		e = base.B2i32(w < x)
		goto a
	}
	W = *I(p.Add(a, v(u(b))+12))
	X = *I(p.Add(a, v(u(c))+12))
	e = base.B2i32(W < X)
	goto a
g:
	y = 56
	j = l0 + y
	k = l1 + y
	z = 0
	au = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(au, av)), d(50)) == z {
		A = z
		goto h
	}
	ai = Fn29690(m, j, k)
	a = m.M
	A = ai
h:
	if A == 0 {
		goto c
	}
	aj = m.G0
	B = 32
	g = aj - B
	m.G0 = g
	C = g + 16
	Fn29877(m, l0, C)
	a = m.M
	Fn29877(m, l1, g)
	a = m.M
	ak = Fn29840(m, C, g)
	a = m.M
	m.G0 = g + B
	if ak == 0 {
		goto c
	}
	E = 32
	F = l1 + E
	G = l0 + E
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if al != am {
		goto i
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if 5 < u(H) {
		J = -1
		goto j
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(H<<2)), 10841544, 4)))
	J = an
j:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if 5 < u(K) {
		L = -1
		goto k
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(K<<2)), 10841544, 4)))
	L = ao
k:
	return base.B2i32(J < L)
c:
	S = *D(p.Add(a, v(u(j))+16))
	T = *D(p.Add(a, v(u(k))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(S, T)), d(50)) == 0 {
		goto l
	}
	ar = Fn29607(m, j, k)
	a = m.M
	R = ar
m:
	return R
i:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if 5 < u(N) {
		O = -1
		goto n
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(N<<2)), 10889148, 4)))
	O = ap
n:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if 5 < u(P) {
		Q = -1
		goto o
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(P<<2)), 10889148, 4)))
	Q = aq
o:
	return base.B2i32(O < Q)
l:
	R = base.F64_lt(S, T)
	goto m
}
func Fn38819(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var u, a, e, b, c, j, k, v, w, x, f, d, l, n, o, g i
	var q, r, s, y, z, A, h, t i
	u = m.G0
	a = u - 160
	m.G0 = a
	if l0 == l1 {
		goto a
	}
	e = 0
	b = l0
d:
	c = b + 160
	if c == l1 {
		goto a
	}
	j = b + 196
	k = b + 36
	v = Fn29683(m, j, k)
	if v == 0 {
		goto e
	}
	f = 1
b:
	if f == 0 {
		goto f
	}
	base.MemoryCopy(m, a, c, i(160))
	d = e
g:
	l = l0 + d
	n = 160
	base.MemoryCopy(m, l+n, l, n)
	if d != 0 {
		goto h
	}
	t = l0
i:
	base.MemoryCopy(m, t, a, i(160))
f:
	e = e + 160
	b = c
	goto d
a:
	m.G0 = a + 160
	return
e:
	w = Fn29684(m, j, k)
	if w == 0 {
		f = 0
		goto b
	}
	x = Fn38825(m, c, b)
	f = x
	goto b
j:
	t = g + 160
	goto i
h:
	o = d + -160
	g = o + l0
	q = 36
	r = a + q
	s = g + q
	y = Fn29683(m, r, s)
	if y == 0 {
		goto k
	}
	h = 1
c:
	if h != 0 {
		d = o
		goto g
	}
	goto j
k:
	z = Fn29684(m, r, s)
	if z == 0 {
		h = 0
		goto c
	}
	A = Fn38825(m, a, g)
	h = A
	goto c
}
func Fn39069(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var u, a, e, b, c, j, k, v, w, x, f, d, l, n, o, g i
	var q, r, s, y, z, A, h, t i
	u = m.G0
	a = u - 160
	m.G0 = a
	if l0 == l1 {
		goto a
	}
	e = 0
	b = l0
d:
	c = b + 160
	if c == l1 {
		goto a
	}
	j = b + 196
	k = b + 36
	v = Fn29683(m, j, k)
	if v == 0 {
		goto e
	}
	f = 1
b:
	if f == 0 {
		goto f
	}
	base.MemoryCopy(m, a, c, i(160))
	d = e
g:
	l = l0 + d
	n = 160
	base.MemoryCopy(m, l+n, l, n)
	if d != 0 {
		goto h
	}
	t = l0
i:
	base.MemoryCopy(m, t, a, i(160))
f:
	e = e + 160
	b = c
	goto d
a:
	m.G0 = a + 160
	return
e:
	w = Fn29684(m, j, k)
	if w == 0 {
		f = 0
		goto b
	}
	x = Fn39075(m, c, b)
	f = x
	goto b
j:
	t = g + 160
	goto i
h:
	o = d + -160
	g = o + l0
	q = 36
	r = a + q
	s = g + q
	y = Fn29683(m, r, s)
	if y == 0 {
		goto k
	}
	h = 1
c:
	if h != 0 {
		d = o
		goto g
	}
	goto j
k:
	z = Fn29684(m, r, s)
	if z == 0 {
		h = 0
		goto c
	}
	A = Fn39075(m, a, g)
	h = A
	goto c
}
func Fn39702(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var u, a, e, b, c, j, k, v, w, x, f, d, l, n, o, g i
	var q, r, s, y, z, A, h, t i
	u = m.G0
	a = u - 160
	m.G0 = a
	if l0 == l1 {
		goto a
	}
	e = 0
	b = l0
d:
	c = b + 160
	if c == l1 {
		goto a
	}
	j = b + 196
	k = b + 36
	v = Fn29683(m, j, k)
	if v == 0 {
		goto e
	}
	f = 1
b:
	if f == 0 {
		goto f
	}
	base.MemoryCopy(m, a, c, i(160))
	d = e
g:
	l = l0 + d
	n = 160
	base.MemoryCopy(m, l+n, l, n)
	if d != 0 {
		goto h
	}
	t = l0
i:
	base.MemoryCopy(m, t, a, i(160))
f:
	e = e + 160
	b = c
	goto d
a:
	m.G0 = a + 160
	return
e:
	w = Fn29684(m, j, k)
	if w == 0 {
		f = 0
		goto b
	}
	x = Fn39708(m, c, b)
	f = x
	goto b
j:
	t = g + 160
	goto i
h:
	o = d + -160
	g = o + l0
	q = 36
	r = a + q
	s = g + q
	y = Fn29683(m, r, s)
	if y == 0 {
		goto k
	}
	h = 1
c:
	if h != 0 {
		d = o
		goto g
	}
	goto j
k:
	z = Fn29684(m, r, s)
	if z == 0 {
		h = 0
		goto c
	}
	A = Fn39708(m, a, g)
	h = A
	goto c
}
func Fn39721(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var u, a, e, b, c, j, k, v, w, x, f, d, l, n, o, g i
	var q, r, s, y, z, A, h, t i
	u = m.G0
	a = u - 160
	m.G0 = a
	if l0 == l1 {
		goto a
	}
	e = 0
	b = l0
d:
	c = b + 160
	if c == l1 {
		goto a
	}
	j = b + 260
	k = b + 100
	v = Fn29683(m, j, k)
	if v == 0 {
		goto e
	}
	f = 1
b:
	if f == 0 {
		goto f
	}
	base.MemoryCopy(m, a, c, i(160))
	d = e
g:
	l = l0 + d
	n = 160
	base.MemoryCopy(m, l+n, l, n)
	if d != 0 {
		goto h
	}
	t = l0
i:
	base.MemoryCopy(m, t, a, i(160))
f:
	e = e + 160
	b = c
	goto d
a:
	m.G0 = a + 160
	return
e:
	w = Fn29684(m, j, k)
	if w == 0 {
		f = 0
		goto b
	}
	x = Fn39727(m, c, b)
	f = x
	goto b
j:
	t = g + 160
	goto i
h:
	o = d + -160
	g = o + l0
	q = 100
	r = a + q
	s = g + q
	y = Fn29683(m, r, s)
	if y == 0 {
		goto k
	}
	h = 1
c:
	if h != 0 {
		d = o
		goto g
	}
	goto j
k:
	z = Fn29684(m, r, s)
	if z == 0 {
		h = 0
		goto c
	}
	A = Fn39727(m, a, g)
	h = A
	goto c
}
func Fn39817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn40080(m, l1, e, c, l2, l3)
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
	o = Fn40081(m, l1, c, e, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = o
	goto b
}
func Fn39821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	l = Fn40080(m, l1, e, c, l2, l3)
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
	Fn39766(m, r, l1, l2, l4)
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
	o = Fn40081(m, l1, c, e, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = o
	goto b
}
func Fn39823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	l = Fn40076(m, l1, e, c, l2, l3)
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
	Fn39766(m, r, l1, l2, l4)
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
	o = Fn40077(m, l1, c, e, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = o
	goto b
}
func Fn39994(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, d, e, n, f, g, c, b, o, q, r, s, h, t, w, x i
	var y, z, j, k i
	_ = r
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, u(l0)))
	n = base.I32_div_s(d-e, i(-24))
	f = l + n*24
	g = f
	c = e
a:
	if c != d {
		goto b
	}
	b = e
c:
	if b == d {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	b = b + 24
	goto c
b:
	j = Fn31909(m, g, c)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4))) = 10843264
	*I(p.Add(a, u(j))) = 10843180
	k = 24
	g = g + k
	c = c + k
	goto a
d:
	*I(p.Add(a, v(u(l1))+4)) = f
	h = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = h
	*I(p.Add(a, u(l0))) = f
	*I(p.Add(a, v(u(l1))+4)) = h
	t = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = w
	*I(p.Add(a, v(u(l1))+8)) = t
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = y
	*I(p.Add(a, v(u(l1))+12)) = x
	z = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = z
	return
e:
	return
}
func Fn40208(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, t, b, h, w, j, x, y, q, c, g, k, z, e, l, A i
	var r, n, B, C, E, s, f i
	var F, G, H, I, K, L, N, O d
	o = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = F
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = G
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, v(u(b))+8)) = H
	I = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, u(b))) = I
	h = 16
	w = m.G0
	j = w - h
	m.G0 = j
	x = Fn29441(m, b+24, b+h, j+15)
	a = m.M
	m.G0 = j + h
	if x != 0 {
		f = o
		goto a
	}
	y = m.G0
	q = 16
	c = y - q
	m.G0 = c
	K = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.F64_abs(K)
	*J(p.Add(a, u(c))) = 4614256656552045848
	g = Fn29370(m, c+8, c)
	a = m.M
	m.G0 = c + q
	k = 16
	z = m.G0
	e = z - k
	m.G0 = e
	L = *D(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = base.F64_abs(L)
	*J(p.Add(a, u(e))) = 4614256656552045848
	l = Fn29370(m, e+8, e)
	a = m.M
	m.G0 = e + k
	if g == 0 {
		goto c
	}
	if l != 0 {
		f = o
		goto a
	}
c:
	A = m.G0
	r = 16
	n = A - r
	m.G0 = n
	B = Fn29441(m, b+8, b, n+15)
	a = m.M
	m.G0 = n + r
	if B == 0 {
		goto d
	}
	C = Fn40137(m, b+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	s = g | C
	if l|s == 0 {
		goto b
	}
	f = s ^ 1
a:
	m.G0 = b + 32
	return f
b:
	N = *D(p.Add(a, v(u(b))+24))
	O = *D(p.Add(a, v(u(b))+16))
	f = base.F64_lt(N, O)
	goto a
d:
	if g|l == 0 {
		goto b
	}
	f = g ^ 1
	goto a
e:
	return 0
}
func Fn40250(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, d, e, n, f, g, c, b, o, q, r, s, h, t, w, x i
	var y, z, j, k i
	_ = r
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, u(l0)))
	n = base.I32_div_s(d-e, i(-24))
	f = l + n*24
	g = f
	c = e
a:
	if c != d {
		goto b
	}
	b = e
c:
	if b == d {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	b = b + 24
	goto c
b:
	j = Fn33870(m, g, c)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4))) = 10843528
	*I(p.Add(a, u(j))) = 10843444
	k = 24
	g = g + k
	c = c + k
	goto a
d:
	*I(p.Add(a, v(u(l1))+4)) = f
	h = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = h
	*I(p.Add(a, u(l0))) = f
	*I(p.Add(a, v(u(l1))+4)) = h
	t = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = w
	*I(p.Add(a, v(u(l1))+8)) = t
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = y
	*I(p.Add(a, v(u(l1))+12)) = x
	z = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = z
	return
e:
	return
}
func Fn40500(m *base.Module, l0 int32) {
	a := m.M
	var r, c, s, f, t, w, x, y, z, h, A, C, D, k, E, F i
	var l, n, G, g, H, K, e, d, L, o, N, O, P, Q, q, R i
	var S, T i
	var U, V j
	r = m.G0
	c = r - 96
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = s
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == t {
		goto a
	}
	Fn40479(m, c+48, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	Fn40480(m, c, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	z = *I(p.Add(a, u(c)))
	if y != z {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	A = *I(p.Add(a, v(u(c))+32))
	if h != A {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4)))
	if h != C {
		goto f
	}
	D = *I(p.Add(a, u(l0)))
	l = D
g:
	n = l + 44
	*I(p.Add(a, u(l0))) = n
	f = n
	goto e
a:
	m.G0 = c + 96
	return
d:
	H = *I(p.Add(a, v(u(l0))+4))
	if g == H {
		goto a
	}
	Fn40479(m, c+48, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	e = l0 + 8
	d = c + 48
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(c+53)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+13)), 0, 8))) = V
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = L
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = o
	N = *I(p.Add(a, v(u(d))+16))
	if o == N {
		goto h
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = O
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+76)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 1))) = b(P)
h:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))) = Q
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4))) = q
	R = *I(p.Add(a, v(u(d))+32))
	if q == R {
		goto i
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4))) = S
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+92)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 1))) = b(T)
i:
	goto a
j:
	G = *I(p.Add(a, u(l0)))
	g = G
	goto d
b:
	return
c:
	goto j
f:
	k = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	F = *I(p.Add(a, v(u(c))+40))
	if E != F {
		g = k
		goto d
	}
	l = k
	goto g
}
func Fn40753(m *base.Module, l0 int32) {
	a := m.M
	var r, c, s, f, t, w, x, y, z, h, A, C, D, k, E, F i
	var l, n, G, g, H, K, e, d, L, o, N, O, P, Q, q, R i
	var S, T i
	var U, V j
	r = m.G0
	c = r - 96
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = s
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == t {
		goto a
	}
	Fn40440(m, c+48, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	Fn40441(m, c, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	z = *I(p.Add(a, u(c)))
	if y != z {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	A = *I(p.Add(a, v(u(c))+32))
	if h != A {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4)))
	if h != C {
		goto f
	}
	D = *I(p.Add(a, u(l0)))
	l = D
g:
	n = l + 44
	*I(p.Add(a, u(l0))) = n
	f = n
	goto e
a:
	m.G0 = c + 96
	return
d:
	H = *I(p.Add(a, v(u(l0))+4))
	if g == H {
		goto a
	}
	Fn40440(m, c+48, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	e = l0 + 8
	d = c + 48
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(c+53)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+13)), 0, 8))) = V
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = L
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = o
	N = *I(p.Add(a, v(u(d))+16))
	if o == N {
		goto h
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = O
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+76)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 1))) = b(P)
h:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))) = Q
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4))) = q
	R = *I(p.Add(a, v(u(d))+32))
	if q == R {
		goto i
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4))) = S
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+92)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 1))) = b(T)
i:
	goto a
j:
	G = *I(p.Add(a, u(l0)))
	g = G
	goto d
b:
	return
c:
	goto j
f:
	k = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	F = *I(p.Add(a, v(u(c))+40))
	if E != F {
		g = k
		goto d
	}
	l = k
	goto g
}
func Fn40762(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, k, c, l, n, o, q, g, d, e, r, s, t i
	var w, h j
	_, _ = o, s
	f = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = f
	*J(p.Add(a, u(l0))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(f)
	*I(p.Add(a, v(u(c))+8)) = l0
	Fn30383(m, l0, 2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+4))
	d = f
c:
	if d == 48 {
		goto d
	}
	e = g + d
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = 0
	h = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = h
	*I(p.Add(a, u(e))) = 10841392
	d = d + 24
	goto c
b:
	n = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = Fn30385(m, c+8)
	a = m.M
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
d:
	*I(p.Add(a, v(u(l0))+4)) = g + 48
	r = 1
	*B(p.Add(a, v(u(c))+12)) = b(r)
	s = Fn30385(m, c+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.G0 = c + 16
	return l0
}
func Fn42012(m *base.Module, l0 int32) float64 {
	e := m.M
	var C, f, l, E, F, G, H, K, h i
	var a, s, c, t, b, w, g, x, y, k, z, o, A, B, n, q d
	var L, r j
	_, _ = H, K
	C = m.G0
	f = C - 32
	m.G0 = f
	a = *D(p.Add(e, base.MemoryEA(m, v(u(l0)), 0, 8)))
	s = base.F64_abs(a)
	if base.F64_ge(s, d(1)) == 0 {
		goto e
	}
	if base.F64_gt(s, d(1.00000000000001)) == 0 {
		goto f
	}
	l = Fn41819(m, f+16, -19)
	e = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	*J(p.Add(e, base.MemoryEA(m, v(u(f)), 8, 8))) = 377957122123
	*I(p.Add(e, v(u(f))+4)) = 560456
	*I(p.Add(e, u(f))) = 243109
	Fn41820(m, l, f)
	e = m.M
	F = m.ExcPending
	if F != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = f + 32
	return q
e:
	r = base.I64_reinterpret_f64(a)
	h = base.I32_wrap_i64(j(v(r)>>32)) & 2147483647
	if u(h) < 1072693248 {
		goto h
	}
	if h+-1072693248|base.I32_wrap_i64(r) != 0 {
		goto i
	}
	n = base.F64_add(base.F64_mul(a, d(1.5707963267948966)), d(7.52316384526264e-37))
b:
	q = n
	goto a
f:
	if base.F64_lt(a, d(0)) != 0 {
		q = d(-1.5707963267948966)
		goto a
	}
	q = d(1.5707963267948966)
	goto a
c:
	return d(0)
g:
	G = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(e, base.MemoryEA(m, v(u(l)), 0, 4))) = 10891920
	H = Fn8971(m, l+8)
	e = m.M
	K = Fn8959(m, l)
	e = m.M
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto c
h:
	if 1071644671 < u(h) {
		goto j
	}
	if u(h+-1048576) < 1044381696 {
		B = a
		goto d
	}
	c = base.F64_mul(a, a)
	n = base.F64_add(base.F64_mul(a, base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), a)
	goto b
i:
	n = base.F64_div(d(0), base.F64_sub(a, a))
	goto b
d:
	n = B
	goto b
j:
	t = d(1)
	b = base.F64_mul(base.F64_sub(t, base.F64_abs(a)), d(0.5))
	w = base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), t))
	g = base.F64_sqrt(b)
	if u(h) < 1072640819 {
		goto k
	}
	x = base.F64_add(base.F64_mul(g, w), g)
	o = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(x, x), d(-6.123233995736766e-17)))
l:
	if r < 0 {
		goto m
	}
	A = o
n:
	B = A
	goto d
k:
	y = d(0.7853981633974483)
	k = base.F64_reinterpret_i64(base.I64_reinterpret_f64(g) & -4294967296)
	z = base.F64_div(base.F64_sub(b, base.F64_mul(k, k)), base.F64_add(g, k))
	o = base.F64_add(base.F64_sub(base.F64_sub(y, base.F64_add(k, k)), base.F64_sub(base.F64_mul(base.F64_add(g, g), w), base.F64_sub(d(6.123233995736766e-17), base.F64_add(z, z)))), y)
	goto l
m:
	A = base.F64_neg(o)
	goto n
}
func Fn42122(m *base.Module, l0 int32) float64 {
	f := m.M
	var E, g, k, F, G, H, K, L, l i
	var b, s, t, w, e, x, c, y, z, A, a, q, n, B, C, h d
	var r d
	var N, o j
	_, _ = K, L
	E = m.G0
	g = E - 32
	m.G0 = g
	b = *D(p.Add(f, base.MemoryEA(m, v(u(l0)), 0, 8)))
	s = base.F64_abs(b)
	if base.F64_ge(s, d(1)) == 0 {
		goto e
	}
	if base.F64_gt(s, d(1.00000000000001)) == 0 {
		goto f
	}
	k = Fn41819(m, g+16, -19)
	f = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	*J(p.Add(f, base.MemoryEA(m, v(u(g)), 8, 8))) = 377957122140
	*I(p.Add(f, v(u(g))+4)) = 560386
	*I(p.Add(f, u(g))) = 243109
	Fn41820(m, k, g)
	f = m.M
	G = m.ExcPending
	if G != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = g + 32
	return r
e:
	o = base.I64_reinterpret_f64(b)
	l = base.I32_wrap_i64(j(v(o)>>32)) & 2147483647
	if u(l) < 1072693248 {
		goto h
	}
	if l+-1072693248|base.I32_wrap_i64(o) != 0 {
		goto i
	}
	if -1 < o {
		goto j
	}
	w = d(3.141592653589793)
k:
	h = w
a:
	r = h
	goto b
f:
	t = d(0)
	if base.F64_lt(b, t) == 0 {
		r = t
		goto b
	}
	r = d(3.141592653589793)
	goto b
c:
	return d(0)
g:
	H = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	*I(p.Add(f, base.MemoryEA(m, v(u(k)), 0, 4))) = 10891920
	K = Fn8971(m, k+8)
	f = m.M
	L = Fn8959(m, k)
	f = m.M
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto c
h:
	if 1071644671 < u(l) {
		goto l
	}
	if u(l) < 1012924417 {
		C = d(1.5707963267948966)
		goto d
	}
	e = base.F64_mul(b, b)
	h = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(b, base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), b), d(1.5707963267948966))
	goto a
i:
	h = base.F64_div(d(0), base.F64_sub(b, b))
	goto a
j:
	w = d(0)
	goto k
d:
	h = C
	goto a
l:
	if !(-1 < o) {
		x = d(1)
		c = base.F64_mul(base.F64_add(b, x), d(0.5))
		y = base.F64_sqrt(c)
		z = base.F64_sub(d(1.5707963267948966), base.F64_add(y, base.F64_add(base.F64_mul(y, base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), x))), d(-6.123233995736766e-17))))
		h = base.F64_add(z, z)
		goto a
	}
	A = d(1)
	a = base.F64_mul(base.F64_sub(A, b), d(0.5))
	q = base.F64_sqrt(a)
	n = base.F64_reinterpret_i64(base.I64_reinterpret_f64(q) & -4294967296)
	B = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), A)), q), base.F64_div(base.F64_sub(a, base.F64_mul(n, n)), base.F64_add(q, n))), n)
	C = base.F64_add(B, B)
	goto d
}
func Fn42729(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32) {
	a := m.M
	var y, z, f, g, A, B, C, E, b, o, q, c, h, F, r, s d
	var t, G, H, I, w, k, J d
	var K, e, l, L, x, n i
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	K = m.G0
	e = K - 16
	m.G0 = e
	l = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l2))>>32)) & 2147483647
	if 1072243195 < u(l) {
		goto b
	}
	if u(l) < 1045430272 {
		b = l2
		goto a
	}
	z = Fn11985(m, l2, d(0), 0)
	a = m.M
	b = z
a:
	m.G0 = e + 16
	o = base.F64_mul(y, b)
	q = *D(p.Add(a, v(u(l0))+16))
	c = base.F64_mul(l2, d(1.10265779))
	x = -11
c:
	n = x + 1
	if n == 0 {
		t = c
		goto d
	}
	h = base.F64_sqrt(base.F64_add(base.F64_mul(c, c), d(1)))
	F = Fn9283(m, base.F64_add(c, h))
	a = m.M
	r = base.F64_div(base.F64_sub(base.F64_sub(base.F64_mul(base.F64_sub(q, h), c), F), o), base.F64_sub(q, base.F64_add(h, h)))
	s = base.F64_sub(c, r)
	if base.F64_lt(base.F64_abs(r), d(1e-10)) == 0 {
		c = s
		x = n
		goto c
	}
	t = s
d:
	G = *D(p.Add(a, u(l0)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	I = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if base.F64_lt(o, d(0)) != 0 {
		goto e
	}
	w = d(1.732050807568877)
f:
	if n != 0 {
		goto g
	}
	k = w
h:
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = base.F64_mul(base.F64_mul(G, H), base.F64_sub(I, base.F64_sqrt(base.F64_add(base.F64_mul(k, k), d(1)))))
	J = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(k, J)
	return
b:
	if !(u(l) < 2146435072) {
		b = base.F64_sub(l2, l2)
		goto a
	}
	L = Fn11984(m, l2, e)
	a = m.M
	f = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	g = *D(p.Add(a, u(e)))
	switch L & 3 {
	default:
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	}
	A = Fn11985(m, g, f, 1)
	a = m.M
	b = A
	goto a
k:
	E = Fn11982(m, g, f)
	a = m.M
	b = base.F64_neg(E)
	goto a
j:
	C = Fn11985(m, g, f, 1)
	a = m.M
	b = base.F64_neg(C)
	goto a
i:
	B = Fn11982(m, g, f)
	a = m.M
	b = B
	goto a
e:
	w = d(-1.732050807568877)
	goto f
g:
	k = t
	goto h
}
func Fn43636(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, j, k, l, n, o, q, r, s i
	_, _ = n, q
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 171, 1))))
	if -1 < c {
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+160))
	e = *I(p.Add(a, v(u(l0))+168))
	Fn9018(m, d, e&2147483647)
	a = m.M
b:
	b = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, v(u(l0))+12)) = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+12+f)), 0, 4))) = g
	*I(p.Add(a, v(u(l0))+24)) = 9686584
	h = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(l0))+20)) = h
	j = i(*S(p.Add(a, v(u(l0))+67)))
	if -1 < j {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+56))
	l = *I(p.Add(a, v(u(l0))+64))
	Fn9018(m, k, l&2147483647)
	a = m.M
c:
	*I(p.Add(a, v(u(l0))+24)) = 9686480
	n = Fn8423(m, l0+28)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn8075(m, l0+76)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn43557(m, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return l0
	}
a:
	return 0
}
func Fn43654(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, c, r, s, f, t, g, w, x, d, y, z, h, e, A, j i
	var k, C, D, E, F, l, n, o, G, H, J, K, L i
	_, _, _ = x, F, G
	q = m.G0
	c = q - 16
	m.G0 = c
	r = Fn44725(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if t&15 != 0 {
		goto b
	}
	g = 0
	w = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(g), base.Ui32(i(10))))
	if w == g {
		goto c
	}
b:
	x = Fn9547(m, f, 0)
	a = m.M
c:
	d = Fn44725(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = d + 4
	z = *I(p.Add(a, v(u(d))+4))
	h = 0
	*I(p.Add(a, v(u(d))+4)) = h
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(h))
	e = Fn44725(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4))) = e + 68
	j = *I(p.Add(a, v(u(e))+68))
	k = 0
	*I(p.Add(a, v(u(e))+68)) = k
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(76), 4))), u(k))
	C = Fn44725(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	F = Fn9550(m, E)
	a = m.M
	if l0 == 0 {
		goto d
	}
	if j == 0 {
		goto e
	}
d:
	l = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(l)
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = n
	*I(p.Add(a, v(u(c))+8)) = 15016
	o = 8
	G = Fn26360(m, n, c+o, l, o, c+7)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	J = Fn44725(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn44723(m, J, j)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		m.G0 = c + 16
		return z
	}
a:
	return 0
}
func Fn43731(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var c, t, n, w, x, o, q, d, e, r, f, s, g, h, y, k i
	var z i
	var l j
	_, _ = x, z
	c = l0 + 3344
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if t&15 != 0 {
		goto a
	}
	n = 0
	w = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if w == n {
		goto b
	}
a:
	x = Fn9547(m, c, 0)
	a = m.M
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3372, 4)))
	q = l0 + 3376
	if o == q {
		goto c
	}
	d = o
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 512, 8)))
	if v(l1) <= v(l) {
		goto e
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 536, 1))) = b(base.B2i32(l != 0))
f:
	r = *I(p.Add(a, v(u(d))+4))
	if r == 0 {
		goto g
	}
	f = r
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if s != 0 {
		f = s
		goto h
	}
	k = f
i:
	if k != q {
		d = k
		goto d
	}
c:
	z = Fn9550(m, c)
	a = m.M
	return
e:
	*J(p.Add(a, v(u(e))+512)) = l - l1
	goto f
g:
	g = d
j:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if g != y {
		g = h
		goto j
	}
	k = h
	goto i
}
func Fn43889(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, c, d, k, l, n, o, e, f, q, r, s, t, w, g i
	var x, y, z i
	var A, B, C j
	b = m.G0
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = A
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto b
	}
	k = *I(p.Add(a, u(l1)))
	l = m.T0[d].(func(*base.Module, i) i)(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = l
b:
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = B
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = o
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		goto c
	}
	q = *I(p.Add(a, u(l2)))
	r = m.T0[f].(func(*base.Module, i) i)(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+16)) = r
c:
	return l0
a:
	return 0
d:
	t = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if g == 0 {
		goto e
	}
	x = *I(p.Add(a, u(l0)))
	m.T0[g].(func(*base.Module, i))(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
e:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
f:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn43952(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, h, k, l, n, o, q, r, s, f i
	var e j
	c = Fn9012(m, 192)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10999728
	base.MemoryFill(m, c+8, i(0), i(56))
	base.MemoryFill(m, c+88, i(0), i(52))
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4))) = d
	*B(p.Add(a, v(u(c))+148)) = b(d)
	*J(p.Add(a, v(u(c))+140)) = 4294967295
	e = 0
	*J(p.Add(a, v(u(c))+152)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 1))) = b(d)
	*J(p.Add(a, v(u(c))+172)) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c+180)), 0, 1))) = b(d)
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17708584, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, 0, 17709704, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18376508, 4)))
	n = Fn43923(m, c, h, k, l1, 144, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		f = c
		goto b
	}
	q = *I(p.Add(a, u(c)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[r].(func(*base.Module, i))(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
b:
	return f
a:
	return 0
}
func Fn43953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, h, k, l, n, o, q, r, s, f i
	var e j
	c = Fn9012(m, 192)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10999728
	base.MemoryFill(m, c+8, i(0), i(56))
	base.MemoryFill(m, c+88, i(0), i(52))
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4))) = d
	*B(p.Add(a, v(u(c))+148)) = b(d)
	*J(p.Add(a, v(u(c))+140)) = 4294967295
	e = 0
	*J(p.Add(a, v(u(c))+152)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 1))) = b(d)
	*J(p.Add(a, v(u(c))+172)) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c+180)), 0, 1))) = b(d)
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17702536, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, 0, 17702540, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18376508, 4)))
	n = Fn43923(m, c, h, k, l1, 144, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		f = c
		goto b
	}
	q = *I(p.Add(a, u(c)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[r].(func(*base.Module, i))(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
b:
	return f
a:
	return 0
}
func Fn45215(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, c, d, k, l, n, o, e, f, q, r, s, t, w, g i
	var x, y, z i
	var A, B, C j
	b = m.G0
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = A
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto b
	}
	k = *I(p.Add(a, u(l1)))
	l = m.T0[d].(func(*base.Module, i) i)(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = l
b:
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = B
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = o
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		goto c
	}
	q = *I(p.Add(a, v(u(l1))+16))
	r = m.T0[f].(func(*base.Module, i) i)(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+16)) = r
c:
	return l0
a:
	return 0
d:
	t = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if g == 0 {
		goto e
	}
	x = *I(p.Add(a, u(l0)))
	m.T0[g].(func(*base.Module, i))(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
e:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
f:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn45720(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, B, c, b, q, C, h, D, r, s, f, g, E, k, j, t i
	var F, l, n, G, o, w, H, x, J, y, K, z, A, d i
	e = Fn12247(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	q = base.I32_popcnt(b)
	if 1 < u(q) {
		goto e
	}
	h = (b + -1) & e
b:
	D = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D+h<<2)), 0, 4)))
	if r == 0 {
		d = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		d = c
		goto a
	}
	f = s
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if e == g {
		goto g
	}
	if 1 < u(q) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	A = *I(p.Add(a, u(f)))
	if A != 0 {
		f = A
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
	C = base.I32_rem_u_s(e, b)
	h = C
	goto b
g:
	j = f + 8
	t = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	if l < t {
		goto j
	}
	n = l
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto l
	}
	w = o
m:
	if n != w {
		z = t
		goto n
	}
	H = *I(p.Add(a, u(j)))
	if l < 0 {
		goto o
	}
	x = j
p:
	J = *I(p.Add(a, u(l1)))
	if o < 0 {
		goto q
	}
	y = l1
r:
	K = Fn9463(m, x, y, n)
	a = m.M
	z = base.B2i32(K == 0)
n:
	if z == 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	E = base.I32_rem_u_s(g, b)
	k = E
	goto c
j:
	n = F
	goto k
l:
	w = G
	goto m
o:
	x = H
	goto p
q:
	y = J
	goto r
}
func Fn46321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var k, l, n, o, q, r, s, t, b, w, x, y, z, A, B, c i
	var C, d, e, D, E, f, F, G, H, J, g, K, L, N, O, h i
	var P j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 196, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn29064(m, l8, l0, n)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		h = 1
		goto b
	}
	if l3 == 0 {
		c = l2
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-48)), 0, 4)))
	b = l3 + t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	P = m.T0[x].(func(*base.Module, i) j)(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 52, 4)))
	m.T0[A].(func(*base.Module, i, j))(m, l1, P)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = l3
c:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l4)), 11, 1))))
	if d < 0 {
		goto d
	}
	e = d
e:
	if e != 0 {
		g = l4
		goto f
	}
	D = *I(p.Add(a, u(l1)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+-48)), 0, 4)))
	f = l1 + E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = H
f:
	Fn46319(m, l0, c, l1, g, l5, l6, l7, l8, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	N = Fn47021(m, L, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = N
b:
	return h
a:
	return 0
d:
	e = C
	goto e
}
func Fn46428(m *base.Module) int32 {
	c := m.M
	var g, a, h, j, k, d, e, l, f i
	g = m.G0
	a = Fn52206(m, 120, 16)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		m.ExcPending = 0
		m.G0 = g
		Fn8954(m)
		c = m.M
		j = m.ExcPending
		if j != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if a == 0 {
		} else {
			*J(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 8))) = 0
			*J(p.Add(c, v(u(a))+8)) = -1
			k = 1
			*B(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 1))) = b(k)
			*I(p.Add(c, base.MemoryEA(m, v(u(a)), 32, 4))) = 11065952
			*I(p.Add(c, u(a))) = 11065772
			*I(p.Add(c, base.MemoryEA(m, v(u(a+24)), 0, 4))) = 0
			base.MemoryFill(m, a+76, i(0), i(40))
			*J(p.Add(c, base.MemoryEA(m, v(u(a)), 56, 8))) = 0
			*J(p.Add(c, v(u(a))+48)) = 1099511628032
			d = 18399584
			*I(p.Add(c, v(u(a))+44)) = d
			*I(p.Add(c, v(u(a))+40)) = d
			e = 0
			*I(p.Add(c, v(u(a))+36)) = e
			*B(p.Add(c, base.MemoryEA(m, v(u(a+64)), 0, 1))) = b(e)
			*I(p.Add(c, base.MemoryEA(m, v(u(a)), 68, 4))) = 4192
			l = *I(p.Add(c, base.MemoryEA(m, 0, 17901492, 4)))
			*I(p.Add(c, base.MemoryEA(m, v(u(a)), 72, 4))) = l
		}
		if a != 0 {
			f = a + 32
		} else {
			f = 0
		}
		return f
	}
}
func Fn47094(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var k, b, l, c, n, o, q, d, r, s, t, e, f, g, w, h i
	var x i
	_ = r
	k = m.G0
	b = k - 32
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	if 8191 < u(l-c) {
		goto b
	}
	Fn22829(m, l0, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = o
c:
	*I(p.Add(a, v(u(l0))+12)) = f + 1
	g = b + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = g
	Fn47096(m, b+24, l0+16, g, 9958345, b+20, b+19)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	*I(p.Add(a, v(u(h))+16)) = i(j(x) | j(i(1)<<(uint(l2)%32)))
	m.G0 = b + 32
	return
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = q & 1023
	*I(p.Add(a, v(u(l0))+12)) = d
	r = Fn47095(m, l0+16, c+d<<3)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *I(p.Add(a, u(l0)))
		e = *I(p.Add(a, v(u(l0))+12))
		*J(p.Add(a, base.MemoryEA(m, v(u(t+e<<3)), 0, 8))) = l1
		f = e
		goto c
	}
a:
	return
}
func Fn47624(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, s, b, n, c, d, e, f, t, g, o, w, q, r, h i
	var j i
	k = 0
	l = Fn47014(m, l0+64, l1)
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
func Fn47734(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, s, b, n, c, d, e, f, t, g, o, w, q, r, h i
	var j i
	k = 0
	l = Fn46970(m, l0+64, l1)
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
func Fn48390(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, a, h, j, k, d, e, l, f i
	g = m.G0
	a = Fn52206(m, 120, 16)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		m.ExcPending = 0
		m.G0 = g
		Fn8954(m)
		c = m.M
		j = m.ExcPending
		if j != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if a == 0 {
		} else {
			*J(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 8))) = 0
			*J(p.Add(c, v(u(a))+8)) = -1
			k = 1
			*B(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 1))) = b(k)
			*I(p.Add(c, base.MemoryEA(m, v(u(a)), 32, 4))) = 11065952
			*I(p.Add(c, u(a))) = 11065772
			*I(p.Add(c, base.MemoryEA(m, v(u(a+24)), 0, 4))) = 0
			base.MemoryFill(m, a+76, i(0), i(40))
			*J(p.Add(c, base.MemoryEA(m, v(u(a)), 56, 8))) = 0
			*J(p.Add(c, v(u(a))+48)) = 1099511628032
			d = 18399584
			*I(p.Add(c, v(u(a))+44)) = d
			*I(p.Add(c, v(u(a))+40)) = d
			e = 0
			*I(p.Add(c, v(u(a))+36)) = e
			*B(p.Add(c, base.MemoryEA(m, v(u(a+64)), 0, 1))) = b(e)
			*I(p.Add(c, base.MemoryEA(m, v(u(a)), 68, 4))) = 4192
			l = *I(p.Add(c, base.MemoryEA(m, 0, 17901492, 4)))
			*I(p.Add(c, base.MemoryEA(m, v(u(a)), 72, 4))) = l
		}
		if a != 0 {
			f = a + 32
		} else {
			f = 0
		}
		return f
	}
}
func Fn48459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, k, c, l, n, o, q, r, s, t, w i
	var x, y, z j
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l2
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = 11027856
	b = l0 + 12
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if e < 0 {
		goto a
	}
	x = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = x
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4))) = f
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l4
	c = l0 + 28
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l5)), 11, 1))))
	if l < 0 {
		goto c
	}
	y = *J(p.Add(a, u(l5)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = y
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 4))) = n
	return l0
a:
	g = *I(p.Add(a, u(l3)))
	h = *I(p.Add(a, v(u(l3))+4))
	Fn16351(m, b, g, h)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
d:
	return 0
c:
	o = *I(p.Add(a, u(l5)))
	q = *I(p.Add(a, v(u(l5))+4))
	Fn16351(m, c, o, q)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return l0
	}
	s = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < t {
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn9058(m, w)
	a = m.M
e:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto d
}
func Fn48533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, k, c, l, n, o, q, r, s, t, w i
	var x, y, z j
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l2
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = 11027656
	b = l0 + 12
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if e < 0 {
		goto a
	}
	x = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = x
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4))) = f
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l4
	c = l0 + 28
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l5)), 11, 1))))
	if l < 0 {
		goto c
	}
	y = *J(p.Add(a, u(l5)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = y
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 4))) = n
	return l0
a:
	g = *I(p.Add(a, u(l3)))
	h = *I(p.Add(a, v(u(l3))+4))
	Fn16351(m, b, g, h)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
d:
	return 0
c:
	o = *I(p.Add(a, u(l5)))
	q = *I(p.Add(a, v(u(l5))+4))
	Fn16351(m, c, o, q)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return l0
	}
	s = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < t {
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn9058(m, w)
	a = m.M
e:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto d
}
func Fn49023(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, w, x, g, y, z, A, h, B, e, k, d, l, C, n i
	var b, o, D, f, E, q, F, G, H, c, K, L, N, r i
	var O j
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 100, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w&-2 != 22 {
		r = 0
		goto c
	}
	g = Fn48396(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	h = m.T0[A].(func(*base.Module, i) i)(m, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = l1 + 16
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1+12)), 4, 4)))
	if k == 0 {
		goto b
	}
	d = k
	l = e
d:
	C = Fn25398(m, d+16, h)
	a = m.M
	n = base.I32_extend8_s(C)
	if n < 0 {
		goto e
	}
	b = d
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(u(n)>>29)&4)), 0, 4)))
	if o != 0 {
		d = o
		l = b
		goto d
	}
	if b == e {
		goto b
	}
	D = Fn25398(m, h, b+16)
	a = m.M
	if -1 < base.I32_extend8_s(D) {
		f = b
		goto g
	}
b:
	f = e
g:
	if f != l1+16 {
		goto h
	}
	q = 0
i:
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 60, 4)))
	O = m.T0[G].(func(*base.Module, i) j)(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = Fn9013(m, 24, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = O
	*J(p.Add(a, v(u(c))+4)) = 0
	*I(p.Add(a, u(c))) = 11027352
j:
	L = Fn46051(m, l0+264, l0, l1, q, c, 19970)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = L
c:
	return r
a:
	return 0
h:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	q = E
	goto i
e:
	b = l
	goto f
}
func Fn49799(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, k, l, n, o, q, r, e, s, t, w, x, y, z, f i
	var c, A, C, D, E, g i
	var F j
	h = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 148, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 76, 4)))
	e = m.T0[r].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 100, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(z+x<<2+-4)), 0, 4)))
	c = Fn52206(m, 32, 16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 11072748
	*I(p.Add(a, u(c))) = 11072604
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = l1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(c))+8)) = D
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8)))
	*J(p.Add(a, v(u(c))+12)) = F
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	*B(p.Add(a, v(u(c))+20)) = b(E)
	if f != 0 {
		goto d
	}
	g = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = g
c:
	return c
a:
	return 0
b:
	m.ExcPending = 0
	m.G0 = h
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
	g = f + 32
	goto e
}
func Fn49987(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, w, x, g, y, z, A, h, B, e, k, d, l, C, n i
	var b, o, D, f, E, q, F, G, H, c, K, L, N, r i
	var O j
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 112, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w&-2 != 22 {
		r = 0
		goto c
	}
	g = Fn48485(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	h = m.T0[A].(func(*base.Module, i) i)(m, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = l1 + 16
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1+12)), 4, 4)))
	if k == 0 {
		goto b
	}
	d = k
	l = e
d:
	C = Fn25398(m, d+16, h)
	a = m.M
	n = base.I32_extend8_s(C)
	if n < 0 {
		goto e
	}
	b = d
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(u(n)>>29)&4)), 0, 4)))
	if o != 0 {
		d = o
		l = b
		goto d
	}
	if b == e {
		goto b
	}
	D = Fn25398(m, h, b+16)
	a = m.M
	if -1 < base.I32_extend8_s(D) {
		f = b
		goto g
	}
b:
	f = e
g:
	if f != l1+16 {
		goto h
	}
	q = 0
i:
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 60, 4)))
	O = m.T0[G].(func(*base.Module, i) j)(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = Fn9013(m, 24, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = O
	*J(p.Add(a, v(u(c))+4)) = 0
	*I(p.Add(a, u(c))) = 11027352
j:
	L = Fn46083(m, l0+100, l0, l1, q, c, 20907)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = L
c:
	return r
a:
	return 0
h:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	q = E
	goto i
e:
	b = l
	goto f
}
func Fn50591(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, b, c, g, h, j, k, l, n, o, q, r, s i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 11083824
	*I(p.Add(a, u(l0))) = 11083540
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if d != 1 {
		goto a
	}
	e = i(*S(p.Add(a, v(u(l0))+107)))
	if -1 < e {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+96))
	Fn9058(m, f)
	a = m.M
a:
	b = *I(p.Add(a, v(u(l0))+92))
	c = 0
	*I(p.Add(a, v(u(l0))+92)) = c
	if b == c {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	m.T0[h].(func(*base.Module, i))(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
c:
	k = i(*S(p.Add(a, v(u(l0))+91)))
	if -1 < k {
		goto e
	}
	l = *I(p.Add(a, v(u(l0))+80))
	Fn9058(m, l)
	a = m.M
e:
	n = i(*B(p.Add(a, v(u(l0))+68)))
	if n != 1 {
		goto b
	}
	o = i(*S(p.Add(a, v(u(l0))+67)))
	if -1 < o {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+56))
	Fn9058(m, q)
	a = m.M
b:
	*I(p.Add(a, v(u(l0))+32)) = 11082972
	*I(p.Add(a, u(l0))) = 11082844
	r = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < r {
		goto f
	}
	s = *I(p.Add(a, v(u(l0))+16))
	Fn9058(m, s)
	a = m.M
f:
	Fn9058(m, l0)
	a = m.M
	return
d:
	return
}
func Fn51557(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, b, f, g, h, k, l i
	var d j
	e = m.G0
	c = e - 16
	m.G0 = c
	b = Fn52206(m, 60, 16)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = d
	*I(p.Add(a, v(u(b))+4)) = 11105296
	*I(p.Add(a, u(b))) = 11105176
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = d
	*I(p.Add(a, v(u(b))+24)) = 11021644
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = l0
	*I(p.Add(a, v(u(b))+52)) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = d
	*I(p.Add(a, v(u(b))+28)) = b + 32
	*I(p.Add(a, v(u(b))+40)) = b + 44
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	k = *I(p.Add(a, v(u(l0))+136))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = (h-k)>>2 + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b
	Fn46113(m, l0+136, c+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.G0 = c + 16
	return b + 4
b:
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
	return 0
}
func Fn52087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, d, r, f, e, g, h, j, b, s, t, w, x, y, k, z i
	var l, n, o, A, B, C, c i
	q = m.G0
	d = q - 8192
	m.G0 = d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if r == 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	c = 0
a:
	m.G0 = d + 8192
	return c
c:
	A = *I(p.Add(a, v(u(l0))+132))
	B = Fn52246(m, A, l1, l2, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	c = B
	goto a
d:
	f = l1
	e = l2
	g = 0
e:
	h = *I(p.Add(a, v(u(l0))+164))
	j = 8192
	if u(e) < u(j) {
		goto f
	}
	b = j
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i, i) i)(m, h, d, f, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		c = -1
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+132))
	k = Fn52246(m, y, d, b, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if k == -1 {
		c = -1
		goto a
	}
	if l3&6 != 0 {
		goto h
	}
	l = k
i:
	n = l + g
	o = e - b
	if o != 0 {
		f = f + b
		e = o
		g = n
		goto e
	}
	c = n
	goto a
f:
	b = e
	goto g
b:
	return 0
h:
	l = 0
	goto i
}
func Fn52124(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, B, c, b, q, C, h, D, r, s, f, g, E, k, j, t i
	var F, l, n, G, o, w, H, x, J, y, K, z, A, d i
	e = Fn12247(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	q = base.I32_popcnt(b)
	if 1 < u(q) {
		goto e
	}
	h = (b + -1) & e
b:
	D = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D+h<<2)), 0, 4)))
	if r == 0 {
		d = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		d = c
		goto a
	}
	f = s
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == e {
		goto g
	}
	if 1 < u(q) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	A = *I(p.Add(a, u(f)))
	if A != 0 {
		f = A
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
	C = base.I32_rem_u_s(e, b)
	h = C
	goto b
g:
	j = f + 8
	t = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	if l < t {
		goto j
	}
	n = l
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto l
	}
	w = o
m:
	if n != w {
		z = t
		goto n
	}
	H = *I(p.Add(a, u(j)))
	if l < 0 {
		goto o
	}
	x = j
p:
	J = *I(p.Add(a, u(l1)))
	if o < 0 {
		goto q
	}
	y = l1
r:
	K = Fn9463(m, x, y, n)
	a = m.M
	z = base.B2i32(K == 0)
n:
	if z == 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	E = base.I32_rem_u_s(g, b)
	k = E
	goto c
j:
	n = F
	goto k
l:
	w = G
	goto m
o:
	x = H
	goto p
q:
	y = J
	goto r
}
func Fn52497(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, B, c, b, q, C, h, D, r, s, f, g, E, k, j, t i
	var F, l, n, G, o, w, H, x, J, y, K, z, A, d i
	e = Fn12247(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	q = base.I32_popcnt(b)
	if 1 < u(q) {
		goto e
	}
	h = (b + -1) & e
b:
	D = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D+h<<2)), 0, 4)))
	if r == 0 {
		d = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		d = c
		goto a
	}
	f = s
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == e {
		goto g
	}
	if 1 < u(q) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	A = *I(p.Add(a, u(f)))
	if A != 0 {
		f = A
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
	C = base.I32_rem_u_s(e, b)
	h = C
	goto b
g:
	j = f + 8
	t = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	if l < t {
		goto j
	}
	n = l
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto l
	}
	w = o
m:
	if n != w {
		z = t
		goto n
	}
	H = *I(p.Add(a, u(j)))
	if l < 0 {
		goto o
	}
	x = j
p:
	J = *I(p.Add(a, u(l1)))
	if o < 0 {
		goto q
	}
	y = l1
r:
	K = Fn9463(m, x, y, n)
	a = m.M
	z = base.B2i32(K == 0)
n:
	if z == 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	E = base.I32_rem_u_s(g, b)
	k = E
	goto c
j:
	n = F
	goto k
l:
	w = G
	goto m
o:
	x = H
	goto p
q:
	y = J
	goto r
}
func Fn52624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, c, q, r, s, f, t, g, h, w, k, e i
	var x, l, n j
	o = m.G0
	d = o - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l1
	c = Fn52576(m, l0, d+12, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11144912
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 82, 1))))
	if r != 1 {
		goto c
	}
	s = *I(p.Add(a, v(u(c))+12))
	f = *I(p.Add(a, v(u(c))+8))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
	x = j(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 34, 1))))
	l = base.I64_extend_i32_s(s-f) + x
	n = *J(p.Add(a, v(u(c))+24))
	if v(l) < v(n) {
		goto d
	}
	*I(p.Add(a, v(u(c))+32)) = 163862
e:
	e = 0
a:
	*B(p.Add(a, v(u(c))+82)) = b(e)
c:
	m.G0 = d + 16
	return c
b:
	return 0
d:
	g = base.I32_wrap_i64(l)
	h = f + g
	*I(p.Add(a, v(u(c))+12)) = h
	w = *I(p.Add(a, v(u(c))+32))
	if w != 0 {
		e = 0
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = h
	k = base.I32_wrap_i64(n) - g
	*I(p.Add(a, v(u(c))+92)) = k
	if 7 < u(k) {
		e = 1
		goto a
	}
	*I(p.Add(a, v(u(c))+32)) = 276916
	goto e
}
func Fn53233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, c, j, k, l, n, o, q, d, e, r, s, t, f i
	var w, x i
	g = m.G0
	b = g - 96
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 80
	if l2 == 0 {
		goto c
	}
	if l3 == 0 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	c = m.T0[h].(func(*base.Module, i, i, i) i)(m, l3, b+16, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	k = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	n = *I(p.Add(a, v(u(b))+12))
	o = Fn28781(m, l, c, n, b+8, b+7)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	d = 0
	e = Fn52209(m, d, c, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn53162(m, l2, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		f = k
		goto e
	}
	Fn9058(m, e)
	a = m.M
b:
	f = 1
e:
	m.G0 = b + 96
	return f
d:
	Fn58989(m, 206350, 518332, 21296)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 206334, 518332, 21295)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn53280(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var d, a, e, l, g, f, n, h, o, j, q, k, r, s, t, w i
	d = l1
	a = l2
	if a == 0 {
		goto b
	}
	if 10 < u(a&28) {
		goto a
	}
	if 32767 < u(a) {
		goto a
	}
	if (a^i(u(a&32)>>5))&1 != 0 {
		goto a
	}
	e = i(u(a)>>6) & 15
	if e == 0 {
		goto c
	}
	if u(e) < 3 {
		goto a
	}
	l = *I(p.Add(c, base.MemoryEA(m, 0, 14870608, 4)))
	if u(l+-9) < u(e) {
		goto a
	}
c:
	g = 12288
	if a&g == g {
		goto a
	}
	f = 0
	if base.B2i32(a&1024 != f)&base.B2i32(a&6144 != f) == f {
		goto b
	}
a:
	Fn58989(m, 1419010, 509650, 814)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 57, 1))) = b(a)
	*B(p.Add(c, v(u(l0))+41)) = b(d)
	h = 8
	o = i(u(a) >> (uint(h) % 32))
	*B(p.Add(c, v(u(l0))+56)) = b(o)
	j = 16
	q = i(u(a) >> (uint(j) % 32))
	*B(p.Add(c, v(u(l0))+55)) = b(q)
	k = 24
	r = i(u(a) >> (uint(k) % 32))
	*B(p.Add(c, v(u(l0))+54)) = b(r)
	s = i(u(d) >> (uint(h) % 32))
	*B(p.Add(c, v(u(l0))+40)) = b(s)
	t = i(u(d) >> (uint(j) % 32))
	*B(p.Add(c, v(u(l0))+39)) = b(t)
	w = i(u(d) >> (uint(k) % 32))
	*B(p.Add(c, v(u(l0))+38)) = b(w)
	return
d:
	return
}
func Fn53659(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, b, h, j, l, n, o, q, r, s, t, w i
	var x, y, z i
	_, _, _, _ = n, r, x, y
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if c != 0 {
		goto c
	}
	d = 0
	base.AtomicStore32_8(m, l0, i(5), d)
c:
	e = 0
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if f == e {
		goto d
	}
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if g != -268435456 {
		goto e
	}
d:
	b = 536870912
	h = 0
	j = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(b)))
	if j+b <= h {
		goto f
	}
	l = base.AtomicLoad32_8u(m, l0, i(4))
	if l != 1 {
		goto a
	}
	n = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, l0, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn57688(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[23])) = s + 1
	return
f:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if t == -536870912 {
		goto g
	}
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if w != -805306368 {
		goto h
	}
g:
	x = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(i(536870912))))
	return
b:
	return
h:
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(i(1))))
	goto a
}
func Fn54007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, l, d, n, o, q, c, r, s, t, w, x, y, e i
	var z, A, f, B, C i
	var D j
	_, _, _ = n, x, z
	g = m.G0
	b = g - 16
	m.G0 = b
	if l2 == 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 5950
	*I(p.Add(a, v(u(b))+8)) = 505635
	D = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = D
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, h, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	n = Fn54086(m, l0, d, d, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = 0
	c = *I(p.Add(a, k[24]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(q))
	r = base.AtomicLoad32_8u(m, c, i(28))
	if r != 1 {
		goto b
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
	*I(p.Add(a, k[23])) = y + 1
b:
	f = 0
	B = Fn54112(m, base.I64_extend_i32_u(l0)|-4294967296, f, f, l1, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.G0 = b + 16
	return B
c:
	e = 0
	z = Fn54086(m, l0, e, e, 1)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto b
	}
a:
	return 0
}
func Fn54100(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, k, l, n, o, q, c, r, s, t, w, x, y, z i
	var A, d, e, B, f i
	var C j
	_ = s
	g = m.G0
	b = g - 16
	m.G0 = b
	h = Fn54098(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h == 0 {
		f = -1
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = -1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 276, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	c = Fn11138(m, b, 486622)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = Fn46405(m, o, c, b+12)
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
	d = *I(p.Add(a, v(u(b))+12))
	e = -65
	if u(e) < u(d+e) {
		f = d
		goto b
	}
	Fn58989(m, 1427532, 517148, 176)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return f
a:
	return 0
d:
	w = i(m.ExcTag)
	C = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
c:
	goto a
}
func Fn54101(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, k, l, n, o, q, c, r, s, t, w, x, y, z i
	var A, d, e, B, f i
	var C j
	_ = s
	g = m.G0
	b = g - 16
	m.G0 = b
	h = Fn54099(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h == 0 {
		f = -1
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = -1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 276, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	c = Fn11138(m, b, 473157)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = Fn46405(m, o, c, b+12)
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
	d = *I(p.Add(a, v(u(b))+12))
	e = -65
	if u(e) < u(d+e) {
		f = d
		goto b
	}
	Fn58989(m, 1427532, 517148, 188)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return f
a:
	return 0
d:
	w = i(m.ExcTag)
	C = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
c:
	goto a
}
func Fn54546(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, k, d, e, l, n, f, o, q, r, s, t i
	var w, g j
	h = m.G0
	c = h - 48
	m.G0 = c
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	g = *J(p.Add(a, v(u(l0))+16))
	if v(base.I64_extend_i32_u(l2)) <= v(w-g) {
		goto b
	}
	Fn58989(m, 69554, 507107, 980)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c + 48
	return
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = d
	*J(p.Add(a, v(u(c))+36)) = 0
	*I(p.Add(a, v(u(c))+20)) = d
	*B(p.Add(a, v(u(c))+16)) = b(d)
	*J(p.Add(a, v(u(c))+8)) = 300647711232
	e = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))))
	if n < d {
		goto f
	}
	f = e + 4
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	q = Fn57650(m, c+8, f, o, l1, g, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 10 {
		goto d
	}
	Fn58989(m, 795263, 507107, 987)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
f:
	f = l
	goto g
e:
	return
}
func Fn54714(m *base.Module, l0 int32) {
	a := m.M
	var b, n, o, q, r, s, t, w, x, c, y, z, A, B, d, h i
	var C, e, j, D, f, k, E, g, l, F i
	_ = o
	b = Fn58607(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn58607(m, b+72)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn53150(m, b+144)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn53150(m, b+176)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn53150(m, b+208)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 264, 4)))
	Fn57691(m, w+60)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 320, 4)))
	if c != 0 {
		y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		z = *I(p.Add(a, u(c)))
		Fn58995(m, y, z)
		a = m.M
		A = *I(p.Add(a, u(c)))
		Fn9058(m, A)
		a = m.M
		Fn9058(m, c)
		a = m.M
	}
	B = *I(p.Add(a, v(u(b))+268))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 12, 4)))
	if d == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	Fn59059(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	e = h
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn59057(m, d, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if j != 0 {
		e = j
		goto c
	}
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 328, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	Fn59059(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	g = k
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	Fn59057(m, f, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l != 0 {
		g = l
		goto e
	}
d:
	return
a:
	return
}
func Fn54955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, o, f, g, c, d, q, r, e, h, l, s, t, w, x i
	var y, z, A i
	var B j
	_ = z
	n = m.G0
	b = n - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 3711
	*I(p.Add(a, v(u(b))+8)) = 504076
	B = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = B
	Fn52839(m, l0+8816, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8872, 4)))
	if g == f {
		l = f
		goto d
	}
	c = 0
	d = g
e:
	if l2 == 0 {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	if l2 == q {
		goto a
	}
	e = c
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if h != 0 {
		c = e
		d = h
		goto e
	}
	l = e
d:
	s = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8816), 4))), u(s))
	t = base.AtomicLoad32_8u(m, l0, i(8844))
	if t != 1 {
		goto g
	}
	w = 0
	base.AtomicStore32_8(m, l0, i(8844), w)
	x = *I(p.Add(a, v(u(l0))+v(k[25])))
	Fn57688(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[23])) = A + 1
g:
	m.G0 = b + 16
	return l
b:
	return 0
a:
	e = c + 1
	goto c
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if l1 != r {
		e = c
		goto c
	}
	goto a
	goto a
}
func Fn55332(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, h, j, k, l, n, o, q, r, c, b i
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if f == 10 {
		goto b
	}
	b = 8
a:
	base.AtomicStore32_8(m, l0, i(4), b)
c:
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = base.AtomicLoad32_8u(m, l0, i(4))
	switch g {
	case 0:
		b = 1
		goto a
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4, 5:
		goto h
	case 6:
		goto i
	case 7, 8:
		goto j
	default:
		goto c
	}
k:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 1))))
	if r&64 != 0 {
		goto l
	}
	c = 2
m:
	b = c
	goto a
j:
	Fn58989(m, 0, 509275, 2146)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto n
	}
	goto d
i:
	b = 7
	goto a
h:
	b = 6
	goto a
g:
	b = 4
	goto a
f:
	b = 3
	goto a
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 33, 1))))
	if j&8 != 0 {
		b = 5
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+8))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 1))))
	if l == 1 {
		goto k
	}
	b = 2
	goto a
n:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	return
l:
	c = 6
	goto m
}
func Fn55534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, c, e, q, f, g, b, r, s, h, k, l, t, d i
	var w, x, y, n, z j
	o = m.G0
	c = o - 48
	m.G0 = c
	if l1 != 0 {
		goto c
	}
	d = 0
b:
	m.G0 = c + 48
	return d
c:
	e = 0
	Fn55521(m, c, l1, l2, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	x = *J(p.Add(a, v(u(c))+16))
	f = 1
	g = e
e:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0+g<<2)), 0, 4)))
	if b == 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if r == 1 {
		goto a
	}
	s = *I(p.Add(a, u(b)))
	if s != l3 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 6952, 4)))
	if h != 0 {
		goto f
	}
	n = 0
g:
	z = *J(p.Add(a, v(u(b))+160))
	if x != z {
		goto a
	}
	if w == n {
		goto h
	}
a:
	k = 1
	l = 0
	if f&k != 0 {
		f = l
		g = k
		goto e
	}
	d = l
	goto b
d:
	return 0
h:
	t = *I(p.Add(a, v(u(b))+168))
	*I(p.Add(a, v(u(b))+168)) = t + 1
	d = b
	goto b
f:
	y = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	n = y
	goto g
}
func Fn55571(m *base.Module, l0 int32) {
	a := m.M
	var h, b, e, f, l, n, o, q, c, r, s, t, w, x, y, z i
	var g, d, A, B i
	var C j
	_, _ = o, y
	h = m.G0
	b = h - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6772, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 353
	*I(p.Add(a, v(u(b))+8)) = 338043
	C = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = C
	Fn52839(m, e+20, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(e))+76))
	o = Fn55516(m, l0+32, f, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+v(k[26])))
	r = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), u(r))
	s = base.AtomicLoad32_8u(m, c, i(48))
	if s != 1 {
		goto b
	}
	t = 0
	base.AtomicStore32_8(m, c, i(48), t)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	Fn57688(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[23])) = z + 1
b:
	g = l0 + 44
	d = *I(p.Add(a, v(u(l0))+48))
	if d == 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn44265(m, g, A)
	a = m.M
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn44265(m, g, B)
	a = m.M
	Fn9018(m, d, 24)
	a = m.M
c:
	*J(p.Add(a, v(u(l0))+60)) = 1
	*I(p.Add(a, v(u(l0))+44)) = l0 + 48
	*J(p.Add(a, v(u(l0))+48)) = 0
	*I(p.Add(a, v(u(l0))+56)) = f
	m.G0 = b + 16
	return
a:
	return
}
func Fn57145(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, e, r, c, b, k, s, h, t, l, n, w, f, g, x, j i
	var y, o, d i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = Fn57144(m, q)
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
	if y != w {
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
func Fn57396(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, q, r, s, c, d, t, e, g, f, w, x, h, y, z, j i
	var l, n i
	_ = y
	if l1 == 0 {
		goto a
	}
	o = 0
	q = i(*B(p.Add(a, base.MemoryEA(m, 0, 18416168, 1))))
	if q&1 == o {
		goto a
	}
	r = 0
	s = *I(p.Add(a, k[27]))
	c = s
	d = r
b:
	if u(c) < 3585 {
		g = c
		goto c
	}
	Fn57389(m, 18416108, 18412000)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	e = 0
	*I(p.Add(a, k[27])) = e
	*B(p.Add(a, k[28])) = b(e)
	base.MemoryFill(m, i(18412000), i(0), i(4097))
	g = e
c:
	f = l0 + d
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 1))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+5)), 0, 1))))
	h = w<<8 | x
	if h == 0 {
		goto a
	}
	base.MemoryCopy(m, g+18412001, f, i(512))
	if h != 512 {
		goto a
	}
	y = 0
	z = *I(p.Add(a, k[27]))
	j = 512
	l = z + j
	*I(p.Add(a, k[27])) = l
	n = d + j
	if u(n) < u(l1) {
		c = l
		d = n
		goto b
	}
a:
	return
d:
	return
}
func Fn57615(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var o, b, f, g, h, q, d, k, r, s, c, t, e, w, x, y i
	var z, A, B, C, D, E, F, G, H, l i
	var n, J, K, L, N j
	_, _, _, _, _, _ = w, z, B, E, G, L
	o = m.G0
	b = o - 160
	m.G0 = b
	f = 1
	n = 0
	J = Fn9101(m, l1, n, f)
	a = m.M
	K = Fn9101(m, l1, n, 2)
	a = m.M
	L = Fn9101(m, l1, J, 0)
	a = m.M
	if v(K) <= v(l2) {
		l = f
		goto d
	}
	if 0 <= l2 {
		goto e
	}
	h = 28
f:
	q = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(q+28)), 0, 4))) = h
	d = -1
g:
	if d != -1 {
		goto c
	}
	k = 0
	r = Fn57589(m, l0, 378265, k, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	c = Fn52838(m, b+8, 2, 12608)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11150336
	e = c + 4
	w = Fn9639(m, e, 1495959, 21)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = Fn9478(m, l0)
	a = m.M
	z = Fn9639(m, e, l0, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = Fn9639(m, e, 1498852, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	G = Fn59015(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	l = base.B2i32(d == 0)
d:
	m.G0 = b + 160
	return l
e:
	g = Fn9123(m, l1, l2)
	a = m.M
	if g != 0 {
		h = g
		goto f
	}
	d = 0
	goto g
a:
	return 0
b:
	D = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = Fn59015(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
}
func Fn57805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, q, h, c, k, d, r, s, e, f, b, t, w, x, l, g i
	var n, y i
	var z j
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18425300, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	z = j(*U(p.Add(a, v(u(c))+28)))
	if v(base.I64_extend_i32_u(k)+56) <= v(z) {
		e = c
		f = k
		goto b
	}
	d = Fn59052(m, h, 56)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		b = o
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	e = d
	f = s
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4))) = f + 56
	b = e + f
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 1049
	Fn57792(m, 0, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn57792(m, 0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn57792(m, 0, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = l
	if l == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = l3
	*I(p.Add(a, v(u(b))+44)) = l2
	*I(p.Add(a, v(u(b))+40)) = l1
	if l3 == 0 {
		goto e
	}
	g = l3
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if n != 0 {
		g = n
		goto f
	}
e:
	return b
a:
	return 0
d:
	Fn58989(m, 269560, 506371, 1420)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57889(m *base.Module, l0 int32) {
	a := m.M
	var h, d, l, c, n, o, e, q, r, f, g, s, t, w, x, y i
	var z, A, C i
	var D j
	_ = A
	h = m.G0
	d = h - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 693
	*I(p.Add(a, v(u(d))+8)) = 513991
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 4)))
	D = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, u(d))) = D
	Fn52839(m, c, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if o != 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 4)))
	if e == 10 {
		goto b
	}
	if e == 16 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+48)) = 2
c:
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))) = b(q)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	f = -1
	*I(p.Add(a, v(u(c))+96)) = r + f
	g = *I(p.Add(a, v(u(l0))+44))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	*I(p.Add(a, v(u(g))+44)) = s + f
b:
	t = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(t))
	w = base.AtomicLoad32_8u(m, c, i(28))
	if w != 1 {
		goto d
	}
	x = 0
	base.AtomicStore32_8(m, c, i(28), x)
	y = *I(p.Add(a, v(u(c))+4))
	Fn57688(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[23])) = C + 1
d:
	m.G0 = d + 16
	return
a:
	return
}
func Fn58979(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, h, k, l, n, d, o, q, c, r, s, t, e, w i
	var x j
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(g) < u(i(u(h)>>4)) {
		goto b
	}
	Fn58989(m, 792541, 510481, 1889)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l
	n = *I(p.Add(a, v(u(l1))+180))
	*I(p.Add(a, v(u(b))+16)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 127
	*I(p.Add(a, v(u(b))+24)) = 501171
	x = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = x
	d = 0
	o = Fn53750(m, b+16, l1+184, 2, d, d, b+8, l2, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 184, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 58, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	Fn58965(m, l0, c+r<<8+s, l1, l2, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 7
	*I(p.Add(a, v(u(l1))+8)) = e
	Fn57541(m, c+56, e, 2, l2)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn59766(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, j, d, l, n, e, f, o, q, c, r, g, s, t, w i
	var x, y i
	_ = x
	h = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 11206224 {
		goto c
	}
	j = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if d == j {
		goto e
	}
	l = *I(p.Add(a, k[29]))
	m.T0[d].(func(*base.Module, i, i))(m, l, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
c:
	e = 0
	*I(p.Add(a, v(u(l0))+24)) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if f == e {
		goto f
	}
	Fn60048(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	x = Fn60353(m, l0+36)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	return l0
g:
	Fn9058(m, c)
	a = m.M
	goto a
b:
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9058(m, b)
	a = m.M
	goto c
f:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 1))))
	if q != 0 {
		goto a
	}
	c = *I(p.Add(a, u(l0)))
	if c == 11206224 {
		goto a
	}
	r = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if g == r {
		goto g
	}
	s = *I(p.Add(a, k[29]))
	m.T0[g].(func(*base.Module, i, i))(m, s, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
d:
	return 0
}
func Fn59903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, h, b, j, l, d i
	if 2 < l1 {
		d = 0
	} else {
		if 55295 < u(l0) {
			if 65535 < u(l0) {
				if 1114111 < u(l0) {
					b = 5364
				} else {
					g = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11407600, 2))))
					h = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+g<<1)), 11403440, 2))))
					b = h<<2 + l0&31
				}
			} else {
				if u(l0) < 56320 {
					c = 640
				} else {
					c = 0
				}
				f = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+i(u(l0)>>4)&268435454)), 11403440, 2))))
				b = f<<2 + l0&31
			}
		} else {
			e = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11403440, 2))))
			b = e<<2 + l0&31
		}
		j = i(*H(p.Add(a, base.MemoryEA(m, v(u(b<<1)), 11403440, 2))))
		l = *I(p.Add(a, base.MemoryEA(m, v(u((l1+j)<<2+i(k[30]))), 0, 4)))
		d = l
	}
	return d
}
func Fn60306(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, P, Q, x, y, z, A, d, b, r, R, S, C, g, D, E i
	var s, T, h, j, F, k, G, e, c, t, U, V, H, l, J, K i
	var w, W, n, o, L, q, N, f i
	_, _ = T, W
	if 255 < u(l1) {
		goto d
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+l1)), 4, 1))))
	f = O
a:
	return base.I32_extend8_s(f)
d:
	if !(2047 < u(l1)) {
		P = *I(p.Add(a, base.MemoryEA(m, v(u(l0+l1&63<<2)), 264, 4)))
		f = i(u(P)>>(uint(i(u(l1)>>6))%32)) & 1
		goto a
	}
	if u(l1) < 55296 {
		goto e
	}
	if l1&-8192 != 57344 {
		goto f
	}
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(u(l1)>>4)&252)), 520, 4)))
	x = i(u(l1) >> 12)
	y = i(u(Q)>>(uint(x)%32)) & 65537
	if u(y) <= 1 {
		f = y
		goto a
	}
	z = 2
	A = l0 + x<<(uint(z)%32)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(A+776)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(A+780)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r+d<<(uint(z)%32))), 0, 4)))
	if R <= l1 {
		goto g
	}
	G = d
h:
	f = G & 1
	goto a
f:
	if 1114111 < u(l1) {
		f = 0
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 828, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 844, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t+e<<2)), 0, 4)))
	if U <= l1 {
		goto i
	}
	N = e
j:
	f = N & 1
	goto a
g:
	if b <= d {
		k = b
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r+b<<2+-4)), 0, 4)))
	if S <= l1 {
		k = b
		goto b
	}
	C = (b + d) >> 1
	if C == d {
		k = b
		goto b
	}
	g = C
	D = d
	E = b
k:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+g<<2)), 0, 4)))
	T = base.B2i32(l1 < s)
	if l1 < s {
		goto l
	}
	h = g
m:
	if l1 < s {
		goto n
	}
	j = E
o:
	F = (h + j) >> 1
	if h != F {
		g = F
		D = h
		E = j
		goto k
	}
	k = j
b:
	G = k
	goto h
l:
	h = D
	goto m
n:
	j = g
	goto o
i:
	if c <= e {
		q = c
		goto c
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t+c<<2+-4)), 0, 4)))
	if V <= l1 {
		q = c
		goto c
	}
	H = (c + e) >> 1
	if H == e {
		q = c
		goto c
	}
	l = H
	J = e
	K = c
p:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+l<<2)), 0, 4)))
	W = base.B2i32(l1 < w)
	if l1 < w {
		goto q
	}
	n = l
r:
	if l1 < w {
		goto s
	}
	o = K
t:
	L = (n + o) >> 1
	if n != L {
		l = L
		J = n
		K = o
		goto p
	}
	q = o
c:
	N = q
	goto j
q:
	n = J
	goto r
s:
	o = l
	goto t
}
func Fn60514(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, c, b, y, z, A, B, f, g, C, h, S, T, j, k, D i
	var l, n, E, U, F, o, q, d, r, V, W, s, G, t, w, J i
	var e, K, L, x, N, X, O, Y, Z, P, Q i
	R = m.G0
	c = R - 16
	m.G0 = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if y == 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if z < 1 {
		goto b
	}
	A = 0
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	f = z
	g = A
c:
	C = g + f
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(y+C&-2)), 0, 2))))
	if B <= h {
		goto d
	}
	S = *I(p.Add(a, v(u(b))+4))
	j = S + h
e:
	k = i(u(C) >> 1)
	D = Fn9471(m, l1, j)
	a = m.M
	if 0 <= D {
		goto f
	}
	l = k
	n = g
g:
	if n < l {
		f = l
		g = n
		goto c
	}
b:
	E = -1
h:
	e = E
i:
	K = 0
	if e < K {
		Q = K
		goto j
	}
	L = *I(p.Add(a, v(u(l0))+8))
	if L == 0 {
		goto k
	}
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(L+e<<1)), 0, 2))))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if x < N {
		O = x
		goto l
	}
	X = *I(p.Add(a, v(u(b))+28))
	O = x - N + X
l:
	P = O | 1610612736
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4))) = P
	Q = 1
j:
	m.G0 = c + 16
	return Q
a:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if F < 1 {
		goto n
	}
	o = F
	q = 0
o:
	d = i(u(q+o) >> 1)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(U+d<<2)), 0, 4)))
	if r < 0 {
		goto p
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	s = V + r
q:
	G = Fn9471(m, l1, s)
	a = m.M
	if 0 <= G {
		goto r
	}
	t = d
	w = q
s:
	if w < t {
		o = t
		q = w
		goto o
	}
n:
	J = -1
t:
	e = J
	goto i
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = j
	E = k
	goto h
d:
	T = *I(p.Add(a, v(u(b))+12))
	j = T + h + (A - B)
	goto e
f:
	if D == 0 {
		goto u
	}
	l = f
	n = k + 1
	goto g
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = s
	J = d
	goto t
p:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	s = W + r&2147483647
	goto q
r:
	if G == 0 {
		goto v
	}
	t = o
	w = d + 1
	goto s
k:
	Y = *I(p.Add(a, v(u(l0))+12))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+e<<2)), 0, 4)))
	P = Z
	goto m
}
func Fn60581(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, o, q, r, s, t, w, d, h, e, k, b, x, y, z, A i
	var B, C, D, f, l, n, c i
	var E, F j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if g < o {
		d = g
		goto b
	}
	E = *J(p.Add(a, v(u(l0))+16))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	s = m.T0[r].(func(*base.Module, i, j, i) i)(m, l0, E, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s != 0 {
		goto d
	}
	return -1
b:
	h = 1
	e = d + h
	*I(p.Add(a, v(u(l0))+40)) = e
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+d<<(uint(h)%32))), 0, 2))))
	if b&64512 != 55296 {
		c = b
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+44))
	if e < x {
		f = e
		l = k
		goto e
	}
	F = *J(p.Add(a, v(u(l0))+16))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	A = m.T0[z].(func(*base.Module, i, j, i) i)(m, l0, F, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if A == 0 {
		c = b
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+40))
	D = *I(p.Add(a, v(u(l0))+48))
	f = C
	l = D
e:
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+f<<1)), 0, 2))))
	if n&64512 != 56320 {
		c = b
		goto a
	}
	*I(p.Add(a, v(u(l0))+40)) = f + 1
	c = b<<10 + n + -56613888
a:
	return c
d:
	w = *I(p.Add(a, v(u(l0))+40))
	d = w
	goto b
c:
	return 0
}
func Fn61423(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, g, h, j, c, d, l, n, b, o, q, r, s, t, w i
	var x, y, z i
	_ = s
	if l0 == 0 {
		goto a
	}
	if l2 < 0 {
		goto a
	}
	e = 0
	f = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691392, 1))))
	if f&1 == e {
		goto a
	}
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701396), 4)))))
	if u(g) < u(l0) {
		goto a
	}
	h = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	c = j + l0*320
	d = c + -320
	if d == h {
		goto a
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-316)), 0, 1))))
	if l != 1 {
		goto a
	}
	n = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(n+544)), 0, 4)))
	if b == 0 {
		goto a
	}
	o = i(*B(p.Add(a, k[31])))
	if o != 1 {
		goto b
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 436, 1))))
	if q != 1 {
		goto a
	}
b:
	r = *I(p.Add(a, k[32]))
	if l2 < r {
		goto c
	}
	s = 0
	t = *I(p.Add(a, k[33]))
	*I(p.Add(a, k[33])) = t + 1
	return
a:
	return
c:
	w = Fn9478(m, l1)
	a = m.M
	x = Fn61837(m, b, d, l1, w, 1)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *I(p.Add(a, k[34]))
		*I(p.Add(a, base.MemoryEA(m, v(u(z+l2<<2)), 0, 4))) = x
		goto a
	}
	return
}
func Fn61813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var t u
	a := m.M
	var w, c, x, d, h, k, e, f, l, n, g, b, o, y, q, r i
	var z i
	var s j
	w = base.AtomicLoad32_8u(m, l0, i(0))
	if w != 0 {
		goto b
	}
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(72), 4)))))
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(68), 4)))))
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(1))))
	h = d + c
	if u(d) < u(h) {
		e = d
		f = h
		goto d
	}
	k = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), u(k))
	e = k
	f = c
d:
	if u(f) <= u(e) {
		goto a
	}
	l = e
e:
	t++
	if t&8191 == 0 {
		base.SpinRelax()
	}
	n = base.I32_rem_u_s(l, c)
	g = x + n*72
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4)))))
	if b&3 != 0 {
		goto c
	}
	o = b | 1
	y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(b), base.Ui32(o)))
	if y != b {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
	if l4 == 0 {
		goto f
	}
	s = 16
	q = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = (base.I64_extend_i32_u(l3)<<(uint(s)%64)|base.I64_extend_i32_u(l2)<<32|base.I64_extend_i32_u(n&q))<<(uint(s)%64) | base.I64_extend_i32_u(i(u(b)>>2)&q)
f:
	return g
b:
	return 0
a:
	z = 1
	base.AtomicStore32_8(m, l0, i(0), z)
	goto b
c:
	r = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(1))))
	if u(r) < u(f) {
		l = r
		goto e
	}
	goto a
	goto a
}
func Fn61826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var e u
	a := m.M
	var f, h, b, x, c, y, z, j, k, l, A, B, n, g, d, C i
	var D, o, q, r, s, E, t, w i
	_ = y
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 65535 < u(f) {
		goto a
	}
	h = f & 255
	b = i(u(f) >> 8)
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
	j = 3904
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
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d+464, i(0), 4)))))
	if C&3 != 2 {
		goto e
	}
	D = base.I32_div_s(g, i(3904))
	o = D + b<<8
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
	if s != 256 {
		h = 0
		b = s
		goto c
	}
	goto a
e:
	q = 3904
	r = d + q
	if u(r) < u(n) {
		g = g + q
		d = r
		goto d
	}
	goto b
	goto b
}
func Fn61845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var t u
	a := m.M
	var w, c, x, d, h, k, e, f, l, n, g, b, o, y, q, r i
	var z i
	var s j
	w = base.AtomicLoad32_8u(m, l0, i(0))
	if w != 0 {
		goto b
	}
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(72), 4)))))
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(68), 4)))))
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(1))))
	h = d + c
	if u(d) < u(h) {
		e = d
		f = h
		goto d
	}
	k = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), u(k))
	e = k
	f = c
d:
	if u(f) <= u(e) {
		goto a
	}
	l = e
e:
	t++
	if t&8191 == 0 {
		base.SpinRelax()
	}
	n = base.I32_rem_u_s(l, c)
	g = x + n*9216
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(8), 4)))))
	if b&3 != 0 {
		goto c
	}
	o = b | 1
	y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(8), 4))), base.Ui32(b), base.Ui32(o)))
	if y != b {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
	if l4 == 0 {
		goto f
	}
	s = 16
	q = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = (base.I64_extend_i32_u(l3)<<(uint(s)%64)|base.I64_extend_i32_u(l2)<<32|base.I64_extend_i32_u(n&q))<<(uint(s)%64) | base.I64_extend_i32_u(i(u(b)>>2)&q)
f:
	return g
b:
	return 0
a:
	z = 1
	base.AtomicStore32_8(m, l0, i(0), z)
	goto b
c:
	r = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(1))))
	if u(r) < u(f) {
		l = r
		goto e
	}
	goto a
	goto a
}
func Fn61854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var t u
	a := m.M
	var w, c, x, d, h, k, e, f, l, n, g, b, o, y, q, r i
	var z i
	var s j
	w = base.AtomicLoad32_8u(m, l0, i(0))
	if w != 0 {
		goto b
	}
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(72), 4)))))
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(68), 4)))))
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(1))))
	h = d + c
	if u(d) < u(h) {
		e = d
		f = h
		goto d
	}
	k = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), u(k))
	e = k
	f = c
d:
	if u(f) <= u(e) {
		goto a
	}
	l = e
e:
	t++
	if t&8191 == 0 {
		base.SpinRelax()
	}
	n = base.I32_rem_u_s(l, c)
	g = x + n*224
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4)))))
	if b&3 != 0 {
		goto c
	}
	o = b | 1
	y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(b), base.Ui32(o)))
	if y != b {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
	if l4 == 0 {
		goto f
	}
	s = 16
	q = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = (base.I64_extend_i32_u(l3)<<(uint(s)%64)|base.I64_extend_i32_u(l2)<<32|base.I64_extend_i32_u(n&q))<<(uint(s)%64) | base.I64_extend_i32_u(i(u(b)>>2)&q)
f:
	return g
b:
	return 0
a:
	z = 1
	base.AtomicStore32_8(m, l0, i(0), z)
	goto b
c:
	r = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(1))))
	if u(r) < u(f) {
		l = r
		goto e
	}
	goto a
	goto a
}
func Fn61889(m *base.Module) {
	var s u
	a := m.M
	var f, e, t, l, w, x, y, n, z, g, A, d, o, c, C, D i
	var E, h, j, q, r i
	_, _ = t, z
	f = 0
d:
	s++
	if s&4095 == 0 {
		base.SpinRelax()
	}
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f<<2, i(18543188), 4)))))
	if e == 0 {
		goto b
	}
	t = 68
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	x = 72
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	n = w + y*x
	if u(n) <= u(l) {
		goto b
	}
	z = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18699168, 4)))
	A = *I(p.Add(a, k[35]))
	d = l
e:
	o = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4)))
	if u(c) < u(g) {
		goto a
	}
	if u(g+A<<8) <= u(c) {
		goto a
	}
	if c == 0 {
		goto a
	}
	if (c-g)&255 != 0 {
		h = o
		j = 0
		goto c
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	D = i(*B(p.Add(a, k[36])))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	h = C & D & 1
	j = E
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(h)
	*B(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 1))) = b(j)
	q = d + 72
	if u(q) < u(n) {
		d = q
		goto e
	}
b:
	r = f + 1
	if r != 1024 {
		f = r
		goto d
	}
	return
a:
	h = o
	j = 0
	goto c
}
func Fn61890(m *base.Module) {
	var s u
	a := m.M
	var f, e, t, l, w, x, n, y, g, z, d, o, c, A, C, D i
	var h, j, q, r i
	_, _ = t, y
	f = 0
d:
	s++
	if s&4095 == 0 {
		base.SpinRelax()
	}
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f<<2, i(18547464), 4)))))
	if e == 0 {
		goto b
	}
	t = 68
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	n = w + x<<6
	if u(n) <= u(l) {
		goto b
	}
	y = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18699172, 4)))
	z = *I(p.Add(a, k[37]))
	d = l
e:
	o = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4)))
	if u(c) < u(g) {
		goto a
	}
	if u(g+z<<8) <= u(c) {
		goto a
	}
	if c == 0 {
		goto a
	}
	if (c-g)&255 != 0 {
		h = o
		j = 0
		goto c
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	C = i(*B(p.Add(a, k[36])))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	h = A & C & 1
	j = D
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(h)
	*B(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 1))) = b(j)
	q = d + 64
	if u(q) < u(n) {
		d = q
		goto e
	}
b:
	r = f + 1
	if r != 256 {
		f = r
		goto d
	}
	return
a:
	h = o
	j = 0
	goto c
}
func Fn61899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var t u
	a := m.M
	var w, c, x, d, h, k, e, f, l, n, g, b, o, y, q, r i
	var z i
	var s j
	w = base.AtomicLoad32_8u(m, l0, i(0))
	if w != 0 {
		goto b
	}
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(72), 4)))))
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(68), 4)))))
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(1))))
	h = d + c
	if u(d) < u(h) {
		e = d
		f = h
		goto d
	}
	k = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), u(k))
	e = k
	f = c
d:
	if u(f) <= u(e) {
		goto a
	}
	l = e
e:
	t++
	if t&8191 == 0 {
		base.SpinRelax()
	}
	n = base.I32_rem_u_s(l, c)
	g = x + n*72
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4)))))
	if b&3 != 0 {
		goto c
	}
	o = b | 1
	y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(b), base.Ui32(o)))
	if y != b {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
	if l4 == 0 {
		goto f
	}
	s = 16
	q = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = (base.I64_extend_i32_u(l3)<<(uint(s)%64)|base.I64_extend_i32_u(l2)<<32|base.I64_extend_i32_u(n&q))<<(uint(s)%64) | base.I64_extend_i32_u(i(u(b)>>2)&q)
f:
	return g
b:
	return 0
a:
	z = 1
	base.AtomicStore32_8(m, l0, i(0), z)
	goto b
c:
	r = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(1))))
	if u(r) < u(f) {
		l = r
		goto e
	}
	goto a
	goto a
}
func Fn61927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var t u
	a := m.M
	var w, c, x, d, h, k, e, f, l, n, g, b, o, y, q, r i
	var z i
	var s j
	w = base.AtomicLoad32_8u(m, l0, i(0))
	if w != 0 {
		goto b
	}
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(72), 4)))))
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(68), 4)))))
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(1))))
	h = d + c
	if u(d) < u(h) {
		e = d
		f = h
		goto d
	}
	k = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), u(k))
	e = k
	f = c
d:
	if u(f) <= u(e) {
		goto a
	}
	l = e
e:
	t++
	if t&8191 == 0 {
		base.SpinRelax()
	}
	n = base.I32_rem_u_s(l, c)
	g = x + n*336
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	if b&3 != 0 {
		goto c
	}
	o = b | 1
	y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(b), base.Ui32(o)))
	if y != b {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
	if l4 == 0 {
		goto f
	}
	s = 16
	q = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = (base.I64_extend_i32_u(l3)<<(uint(s)%64)|base.I64_extend_i32_u(l2)<<32|base.I64_extend_i32_u(n&q))<<(uint(s)%64) | base.I64_extend_i32_u(i(u(b)>>2)&q)
f:
	return g
b:
	return 0
a:
	z = 1
	base.AtomicStore32_8(m, l0, i(0), z)
	goto b
c:
	r = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(1))))
	if u(r) < u(f) {
		l = r
		goto e
	}
	goto a
	goto a
}
func Fn61930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var t u
	a := m.M
	var w, c, x, d, h, k, e, f, l, n, g, b, o, y, q, r i
	var z i
	var s j
	w = base.AtomicLoad32_8u(m, l0, i(0))
	if w != 0 {
		goto b
	}
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(72), 4)))))
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(68), 4)))))
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(1))))
	h = d + c
	if u(d) < u(h) {
		e = d
		f = h
		goto d
	}
	k = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), u(k))
	e = k
	f = c
d:
	if u(f) <= u(e) {
		goto a
	}
	l = e
e:
	t++
	if t&8191 == 0 {
		base.SpinRelax()
	}
	n = base.I32_rem_u_s(l, c)
	g = x + n*344
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	if b&3 != 0 {
		goto c
	}
	o = b | 1
	y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(b), base.Ui32(o)))
	if y != b {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
	if l4 == 0 {
		goto f
	}
	s = 16
	q = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = (base.I64_extend_i32_u(l3)<<(uint(s)%64)|base.I64_extend_i32_u(l2)<<32|base.I64_extend_i32_u(n&q))<<(uint(s)%64) | base.I64_extend_i32_u(i(u(b)>>2)&q)
f:
	return g
b:
	return 0
a:
	z = 1
	base.AtomicStore32_8(m, l0, i(0), z)
	goto b
c:
	r = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(1))))
	if u(r) < u(f) {
		l = r
		goto e
	}
	goto a
	goto a
}
func Fn62107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var t u
	a := m.M
	var w, c, x, d, h, k, e, f, l, n, g, b, o, y, q, r i
	var z i
	var s j
	w = base.AtomicLoad32_8u(m, l0, i(0))
	if w != 0 {
		goto b
	}
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(72), 4)))))
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(68), 4)))))
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(1))))
	h = d + c
	if u(d) < u(h) {
		e = d
		f = h
		goto d
	}
	k = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), u(k))
	e = k
	f = c
d:
	if u(f) <= u(e) {
		goto a
	}
	l = e
e:
	t++
	if t&8191 == 0 {
		base.SpinRelax()
	}
	n = base.I32_rem_u_s(l, c)
	g = x + n<<9
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	if b&3 != 0 {
		goto c
	}
	o = b | 1
	y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(b), base.Ui32(o)))
	if y != b {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
	if l4 == 0 {
		goto f
	}
	s = 16
	q = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = (base.I64_extend_i32_u(l3)<<(uint(s)%64)|base.I64_extend_i32_u(l2)<<32|base.I64_extend_i32_u(n&q))<<(uint(s)%64) | base.I64_extend_i32_u(i(u(b)>>2)&q)
f:
	return g
b:
	return 0
a:
	z = 1
	base.AtomicStore32_8(m, l0, i(0), z)
	goto b
c:
	r = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(1))))
	if u(r) < u(f) {
		l = r
		goto e
	}
	goto a
	goto a
}
func Fn62124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var t u
	a := m.M
	var w, c, x, d, h, k, e, f, l, n, g, b, o, y, q, r i
	var z i
	var s j
	w = base.AtomicLoad32_8u(m, l0, i(0))
	if w != 0 {
		goto b
	}
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(72), 4)))))
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(68), 4)))))
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(1))))
	h = d + c
	if u(d) < u(h) {
		e = d
		f = h
		goto d
	}
	k = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), u(k))
	e = k
	f = c
d:
	if u(f) <= u(e) {
		goto a
	}
	l = e
e:
	t++
	if t&8191 == 0 {
		base.SpinRelax()
	}
	n = base.I32_rem_u_s(l, c)
	g = x + n*448
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	if b&3 != 0 {
		goto c
	}
	o = b | 1
	y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(b), base.Ui32(o)))
	if y != b {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
	if l4 == 0 {
		goto f
	}
	s = 16
	q = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = (base.I64_extend_i32_u(l3)<<(uint(s)%64)|base.I64_extend_i32_u(l2)<<32|base.I64_extend_i32_u(n&q))<<(uint(s)%64) | base.I64_extend_i32_u(i(u(b)>>2)&q)
f:
	return g
b:
	return 0
a:
	z = 1
	base.AtomicStore32_8(m, l0, i(0), z)
	goto b
c:
	r = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(1))))
	if u(r) < u(f) {
		l = r
		goto e
	}
	goto a
	goto a
}
func Fn62196(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, f, d, t, w, e, b, c, g, h, x, y, k, l, n i
	var o, z, q, A i
	var B, C j
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	s = *I(p.Add(a, v(u(l0))+4))
	if -1 < s {
		goto b
	}
	f = r
c:
	if u(l1) <= u(f) {
		goto a
	}
	d = Fn52206(m, l1<<4, 16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	if d != 0 {
		goto e
	}
	return 1
a:
	return 0
b:
	f = 200
	goto c
e:
	w = *I(p.Add(a, v(u(l0))+12))
	e = *I(p.Add(a, v(u(l0))+4))
	if e < 0 {
		goto f
	}
	b = e
g:
	if b == 0 {
		q = e
		goto h
	}
	c = 0
	g = b
i:
	h = d + c
	x = *I(p.Add(a, v(u(l0))+8))
	y = *I(p.Add(a, v(u(l0))+4))
	if y < 0 {
		goto j
	}
	k = l0 + 8
k:
	l = k + c
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = B
	n = 8
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+n)), 0, 8))) = C
	o = g + -1
	if o != 0 {
		c = c + 16
		g = o
		goto i
	}
	z = *I(p.Add(a, v(u(l0))+4))
	q = z
h:
	if -1 < q {
		goto l
	}
	A = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, A)
	a = m.M
l:
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, v(u(l0))+12)) = b
	goto a
d:
	return 0
f:
	b = w
	goto g
j:
	k = x
	goto k
}
func Fn62231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var e u
	a := m.M
	var f, h, b, x, c, y, z, j, k, l, A, B, n, g, d, C i
	var D, o, q, r, s, E, t, w i
	_ = y
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 16383 < u(f) {
		goto a
	}
	h = f & 127
	b = i(u(f) >> 7)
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
	j = 768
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
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d+436, i(0), 4)))))
	if C&3 != 2 {
		goto e
	}
	D = base.I32_div_s(g, i(768))
	o = D + b<<7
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
	if s != 128 {
		h = 0
		b = s
		goto c
	}
	goto a
e:
	q = 768
	r = d + q
	if u(r) < u(n) {
		g = g + q
		d = r
		goto d
	}
	goto b
	goto b
}
func Fn62232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var e u
	a := m.M
	var f, h, b, x, c, y, z, j, k, l, A, B, n, g, d, C i
	var D, o, q, r, s, E, t, w i
	_ = y
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 16383 < u(f) {
		goto a
	}
	h = f & 127
	b = i(u(f) >> 7)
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
	j = 576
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
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d+436, i(0), 4)))))
	if C&3 != 2 {
		goto e
	}
	D = base.I32_div_s(g, i(576))
	o = D + b<<7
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
	if s != 128 {
		h = 0
		b = s
		goto c
	}
	goto a
e:
	q = 576
	r = d + q
	if u(r) < u(n) {
		g = g + q
		d = r
		goto d
	}
	goto b
	goto b
}
func Fn62233(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var e u
	a := m.M
	var f, h, b, x, c, y, z, j, k, l, A, B, n, g, d, C i
	var D, o, q, r, s, E, t, w i
	_ = y
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 16383 < u(f) {
		goto a
	}
	h = f & 127
	b = i(u(f) >> 7)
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
	j = 896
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
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d+436, i(0), 4)))))
	if C&3 != 2 {
		goto e
	}
	D = base.I32_div_s(g, i(896))
	o = D + b<<7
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
	if s != 128 {
		h = 0
		b = s
		goto c
	}
	goto a
e:
	q = 896
	r = d + q
	if u(r) < u(n) {
		g = g + q
		d = r
		goto d
	}
	goto b
	goto b
}
func Fn62236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var c u
	a := m.M
	var V, b, W, X, Y, w, d, l, x, e, Z, f, aa, ab, y, z i
	var A, ac, ad, B, n, g, ae, af, C, D, E, F, ag, G, o, q i
	var ah, ai, aj, ak, H, r, J, h, al, j, am, an, K, L, N, ao i
	var ap, O, s, k, aq, ar, P, Q, R, S, as, T, t, at, au i
	_, _ = aa, am
	V = m.G0
	b = V - 16
	m.G0 = b
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 4)))
	m.T0[X].(func(*base.Module, i, i))(m, l3, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if l1 == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 0
	w = 18574840
	*I(p.Add(a, u(b))) = w
	d = b + 4
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if 65535 < u(l) {
		goto b
	}
	x = l & 255
	e = i(u(l) >> 8)
g:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	Z = 0
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18574988+e<<2, i(0), 4)))))
	if f == Z {
		goto b
	}
	aa = 68
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	y = 3904
	z = x * y
	A = ab + z
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	B = ac + ad*y
	if u(B) <= u(A) {
		goto f
	}
	n = z
	g = A
h:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g+464, i(0), 4)))))
	if ae&3 != 2 {
		goto i
	}
	af = base.I32_div_s(n, i(3904))
	C = af + e<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = C
	G = C + 1
	o = g
j:
	*I(p.Add(a, u(d))) = G
	if o == 0 {
		goto e
	}
	q = o
k:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 3768, 4)))
	if ah != l0 {
		goto l
	}
	ai = *I(p.Add(a, u(l3)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 24, 4)))
	m.T0[aj].(func(*base.Module, i, i))(m, l3, q)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
l:
	H = *I(p.Add(a, u(b)))
	r = *I(p.Add(a, u(d)))
	if 65535 < u(r) {
		goto c
	}
	J = r & 255
	h = i(u(r) >> 8)
m:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	al = 0
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, H+148+h<<2, i(0), 4)))))
	if j == al {
		goto c
	}
	am = 68
	an = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	K = 3904
	L = J * K
	N = an + L
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(72), 4)))))
	O = ao + ap*K
	if u(O) <= u(N) {
		goto d
	}
	s = L
	k = N
n:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k+464, i(0), 4)))))
	if aq&3 != 2 {
		goto o
	}
	ar = base.I32_div_s(s, i(3904))
	P = ar + h<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = P
	T = P + 1
	t = k
p:
	*I(p.Add(a, u(d))) = T
	if t != 0 {
		q = t
		goto k
	}
e:
	if l2 == 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l0
	*I(p.Add(a, v(u(b))+4)) = l3
	*I(p.Add(a, u(b))) = 11546736
	at = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20560(m, at, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
q:
	m.G0 = b + 16
	return
a:
	return
b:
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(8), 4)))))
	G = ag
	o = 0
	goto j
f:
	F = e + 1
	if F != 256 {
		x = 0
		e = F
		goto g
	}
	goto b
i:
	D = 3904
	E = g + D
	if u(E) < u(B) {
		n = n + D
		g = E
		goto h
	}
	goto f
c:
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, H, i(8), 4)))))
	T = as
	t = 0
	goto p
d:
	S = h + 1
	if S != 256 {
		J = 0
		h = S
		goto m
	}
	goto c
o:
	Q = 3904
	R = k + Q
	if u(R) < u(O) {
		s = s + Q
		k = R
		goto n
	}
	goto d
	goto d
}
func Fn62459(m *base.Module) int32 {
	a := m.M
	var f, b, g, c, h, k, d, l, n, o, q, r, s, t, w, x i
	var e, y j
	f = m.G0
	b = f - 16
	m.G0 = b
	Fn8039(m, 18733512)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = Fn9012(m, 24)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 0
	e = 0
	*J(p.Add(a, v(u(c))+12)) = e
	*I(p.Add(a, u(c))) = 11547860
	*J(p.Add(a, v(u(c))+4)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = c + 12
	Fn62460(m, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(b))+12))
	if d == 0 {
		goto c
	}
	l = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(-1))))
	if l != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	m.T0[o].(func(*base.Module, i))(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn7929(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
c:
	Fn43857(m, 18379904)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn8040(m, 18733512)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = b + 16
		return 0
	}
a:
	return 0
b:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8040(m, 18733512)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn62862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, c, d, l, n, o, e, q, h, j, r, s, t, w, x i
	var y, z, A, k i
	_ = y
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if g == f {
		goto c
	}
	c = g
	d = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	h = l
f:
	j = h & 65535
	switch j {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	Fn63370(m, l0+296, j+-2, c)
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
	h = e
	goto f
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4)))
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
	Fn63352(m, c, l0+24)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto a
	}
b:
	return 0
}
func Fn62906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, c, d, l, n, o, e, q, h, j, r, s, t, w, x i
	var y, z, A, k i
	_ = y
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if g == f {
		goto c
	}
	c = g
	d = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	h = l
f:
	j = h & 65535
	switch j {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	Fn63370(m, l0+136, j+-2, c)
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
	h = e
	goto f
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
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
	Fn63353(m, c, l0+24)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto a
	}
b:
	return 0
}
func Fn62953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, c, d, l, n, o, e, q, h, j, r, s, t, w, x i
	var y, z, A, k i
	_ = y
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if g == f {
		goto c
	}
	c = g
	d = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	h = l
f:
	j = h & 65535
	switch j {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	Fn63371(m, l0+296, j+-2, c)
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
	h = e
	goto f
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4)))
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
	Fn63352(m, c, l0+24)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto a
	}
b:
	return 0
}
func Fn62983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, c, d, l, n, o, e, q, h, j, r, s, t, w, x i
	var y, z, A, k i
	_ = y
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if g == f {
		goto c
	}
	c = g
	d = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	h = l
f:
	j = h & 65535
	switch j {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	Fn63371(m, l0+136, j+-2, c)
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
	h = e
	goto f
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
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
	Fn63353(m, c, l0+24)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto a
	}
b:
	return 0
}
func Fn63528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, c, d, l, n, o, e, q, h, j, r, s, t, w, x i
	var y, z, A, k i
	_ = y
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if g == f {
		goto c
	}
	c = g
	d = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	h = l
f:
	j = h & 65535
	switch j {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	Fn63377(m, l0+288, j+-2, c)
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
	h = e
	goto f
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4)))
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
	Fn63352(m, c, l0+20)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto a
	}
b:
	return 0
}
func Fn64060(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, r, J, s, j, t, K, L, w, N, c, l, O, P, x, Q i
	var f, R, y, S, n, d, z, A, T, e, C, o, D, V, W, E i
	var F, X, g, Y, G, q, h i
	_ = R
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 20, 4)))
	if r == 0 {
		goto e
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, J, l1, r)
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297576, 4)))
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(s)>>5)&134217724, i(18541104), 4)))))
	if j == 0 {
		goto f
	}
	t = s & 127
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(72), 4)))))
	if u(K) <= u(t) {
		c = 0
		goto b
	}
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	w = L + t*896
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(436), 4)))))
	if N&3 == 2 {
		c = w
		goto b
	}
f:
	c = 0
b:
	l = 134
	O = Fn62192(m, l0+24, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto g
	}
	if O != 0 {
		h = l
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297580, 4)))
	Q = *I(p.Add(a, v(u(l0))+68))
	f = *I(p.Add(a, v(u(l0))+60))
	R = base.B2i32(f < 0)
	if f < 0 {
		goto h
	}
	y = f
i:
	if u(y) <= u(x) {
		h = l
		goto a
	}
	S = *I(p.Add(a, v(u(l0))+64))
	if f < 0 {
		goto j
	}
	n = l0 + 64
k:
	if n == 0 {
		h = l
		goto a
	}
	d = n + x*1056
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(436), 4)))))
	A = 134
	T = Fn63356(m, l0+296112, c)
	a = m.M
	if T != 0 {
		q = A
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	C = 64
	if u(e) < u(C) {
		goto l
	}
	o = C
m:
	*I(p.Add(a, v(u(l0))+v(k[38]))) = o
	D = l0 + 296472
	if e == 0 {
		E = o
		goto n
	}
	if e == 0 {
		goto o
	}
	V = *I(p.Add(a, u(d)))
	base.MemoryCopy(m, D, V, e)
o:
	W = *I(p.Add(a, v(u(l0))+v(k[38])))
	E = W
n:
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(D+E)), 0, 1))) = b(F)
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1048, 4)))
	g = *I(p.Add(a, v(u(d))+1036))
	if g == F {
		goto d
	}
	if g == 0 {
		goto d
	}
	base.MemoryCopy(m, l0+296544, d+8, g)
d:
	*I(p.Add(a, v(u(l0))+v(k[39]))) = X
	*I(p.Add(a, v(u(l0))+v(k[40]))) = g
	if z&3 != 2 {
		q = A
		goto c
	}
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(436), 4)))))
	if z == Y {
		goto p
	}
	G = 134
q:
	q = G
c:
	h = q
a:
	return h
g:
	return 0
h:
	y = Q
	goto i
j:
	n = S
	goto k
l:
	o = e
	goto m
p:
	G = 0
	goto q
}
func Fn64077(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, r, L, s, l, t, N, O, w, P, c, n, Q, R, x, S i
	var f, T, y, V, o, d, z, A, C, g, e, D, q, E, W, X i
	var F, G, Y, h, Z, H, J, j i
	_ = T
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 20, 4)))
	if r == 0 {
		goto e
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, L, l1, r)
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297476, 4)))
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(s)>>5)&134217724, i(18542488), 4)))))
	if l == 0 {
		goto f
	}
	t = s & 127
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(72), 4)))))
	if u(N) <= u(t) {
		c = 0
		goto c
	}
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(68), 4)))))
	w = O + t*768
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(436), 4)))))
	if P&3 == 2 {
		c = w
		goto c
	}
f:
	c = 0
c:
	n = 134
	Q = Fn62190(m, l0+24, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto g
	}
	if Q != 0 {
		j = n
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297480, 4)))
	S = *I(p.Add(a, v(u(l0))+68))
	f = *I(p.Add(a, v(u(l0))+60))
	T = base.B2i32(f < 0)
	if f < 0 {
		goto h
	}
	y = f
i:
	if u(y) <= u(x) {
		j = n
		goto a
	}
	V = *I(p.Add(a, v(u(l0))+64))
	if f < 0 {
		goto j
	}
	o = l0 + 64
k:
	if o == 0 {
		j = n
		goto a
	}
	d = o + x*1056
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(436), 4)))))
	A = l0 + 296112
	C = c + 440
	if A == C {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 696, 4)))
	if 254 < u(g+-1) {
		goto l
	}
	*I(p.Add(a, v(u(l0))+v(k[41]))) = g
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, A, C, g)
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	D = 64
	if u(e) < u(D) {
		goto m
	}
	q = D
n:
	*I(p.Add(a, v(u(l0))+v(k[42]))) = q
	E = l0 + 296372
	if e == 0 {
		F = q
		goto o
	}
	if e == 0 {
		goto p
	}
	W = *I(p.Add(a, u(d)))
	base.MemoryCopy(m, E, W, e)
p:
	X = *I(p.Add(a, v(u(l0))+v(k[42])))
	F = X
o:
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(E+F)), 0, 1))) = b(G)
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1048, 4)))
	h = *I(p.Add(a, v(u(d))+1036))
	if h == G {
		goto d
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, l0+296444, d+8, h)
d:
	*I(p.Add(a, v(u(l0))+v(k[43]))) = Y
	*I(p.Add(a, v(u(l0))+v(k[44]))) = h
	if z&3 != 2 {
		J = 134
		goto q
	}
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(436), 4)))))
	if z == Z {
		goto r
	}
	H = 134
s:
	J = H
q:
	j = J
a:
	return j
g:
	return 0
h:
	y = S
	goto i
j:
	o = V
	goto k
l:
	*I(p.Add(a, v(u(l0))+v(k[41]))) = 0
	goto b
m:
	q = e
	goto n
r:
	H = 0
	goto s
}
func Fn64094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, s, h, c, l, e, n, t, w, o, q, x, d, y, r, f i
	var z j
	g = 134
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1052, 1))))
	if s != 1 {
		f = g
	} else {
		h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(464), 4)))))
		z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 504, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 296112, 8))) = z
		c = *I(p.Add(a, v(u(l2))+4))
		l = 64
		if u(c) < u(l) {
			e = c
		} else {
			e = l
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296188, 4))) = e
		n = l0 + 296120
		if c == 0 {
			o = e
		} else {
			if c == 0 {
			} else {
				t = *I(p.Add(a, u(l2)))
				base.MemoryCopy(m, n, t, c)
			}
			w = *I(p.Add(a, v(u(l0))+v(k[45])))
			o = w
		}
		q = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(n+o)), 0, 1))) = b(q)
		x = *I(p.Add(a, v(u(l2))+1048))
		d = *I(p.Add(a, v(u(l2))+1036))
		if d == q {
		} else {
			if d == 0 {
			} else {
				base.MemoryCopy(m, l0+296192, l2+8, d)
			}
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297220, 4))) = x
		*I(p.Add(a, v(u(l0))+v(k[46]))) = d
		if h&3 != 2 {
			f = g
		} else {
			y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(464), 4)))))
			if h == y {
				r = 0
			} else {
				r = 134
			}
			f = r
		}
	}
	return f
}
func Fn64095(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, s, L, t, l, w, N, O, x, P, c, n, Q, R, y, S i
	var f, T, z, V, o, d, A, W, C, e, D, q, E, X, Y, F i
	var G, Z, g, aa, H, r, h i
	var ab j
	_ = T
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 20, 4)))
	if s == 0 {
		goto e
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, L, l1, s)
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297224, 4)))
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(t)>>6)&67108860, i(18574988), 4)))))
	if l == 0 {
		goto f
	}
	w = t & 255
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(72), 4)))))
	if u(N) <= u(w) {
		c = 0
		goto b
	}
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(68), 4)))))
	x = O + w*3904
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(464), 4)))))
	if P&3 == 2 {
		c = x
		goto b
	}
f:
	c = 0
b:
	n = 134
	Q = Fn64093(m, l0+24, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto g
	}
	if Q != 0 {
		h = n
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297228, 4)))
	S = *I(p.Add(a, v(u(l0))+68))
	f = *I(p.Add(a, v(u(l0))+60))
	T = base.B2i32(f < 0)
	if f < 0 {
		goto h
	}
	z = f
i:
	if u(z) <= u(y) {
		h = n
		goto a
	}
	V = *I(p.Add(a, v(u(l0))+64))
	if f < 0 {
		goto j
	}
	o = l0 + 64
k:
	if o == 0 {
		h = n
		goto a
	}
	d = o + y*1056
	A = 134
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1052, 1))))
	if W != 1 {
		r = A
		goto c
	}
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(464), 4)))))
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 504, 8)))
	*J(p.Add(a, v(u(l0))+v(k[47]))) = ab
	e = *I(p.Add(a, v(u(d))+4))
	D = 64
	if u(e) < u(D) {
		goto l
	}
	q = D
m:
	*I(p.Add(a, v(u(l0))+v(k[45]))) = q
	E = l0 + 296120
	if e == 0 {
		F = q
		goto n
	}
	if e == 0 {
		goto o
	}
	X = *I(p.Add(a, u(d)))
	base.MemoryCopy(m, E, X, e)
o:
	Y = *I(p.Add(a, v(u(l0))+v(k[45])))
	F = Y
n:
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(E+F)), 0, 1))) = b(G)
	Z = *I(p.Add(a, v(u(d))+1048))
	g = *I(p.Add(a, v(u(d))+1036))
	if g == G {
		goto d
	}
	if g == 0 {
		goto d
	}
	base.MemoryCopy(m, l0+296192, d+8, g)
d:
	*I(p.Add(a, v(u(l0))+v(k[48]))) = Z
	*I(p.Add(a, v(u(l0))+v(k[46]))) = g
	if C&3 != 2 {
		r = A
		goto c
	}
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(464), 4)))))
	if C == aa {
		goto p
	}
	H = 134
q:
	r = H
c:
	h = r
a:
	return h
g:
	return 0
h:
	z = S
	goto i
j:
	o = V
	goto k
l:
	q = e
	goto m
p:
	H = 0
	goto q
}
func Fn64112(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, r, L, s, l, t, N, O, w, P, c, n, Q, R, x, S i
	var f, T, y, V, o, d, z, A, C, g, e, D, q, E, W, X i
	var F, G, Y, h, Z, H, J, j i
	_ = T
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 20, 4)))
	if r == 0 {
		goto e
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, L, l1, r)
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297316, 4)))
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(s)>>5)&134217724, i(18541796), 4)))))
	if l == 0 {
		goto f
	}
	t = s & 127
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(72), 4)))))
	if u(N) <= u(t) {
		c = 0
		goto c
	}
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(68), 4)))))
	w = O + t*576
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(436), 4)))))
	if P&3 == 2 {
		c = w
		goto c
	}
f:
	c = 0
c:
	n = 134
	Q = Fn62186(m, l0+24, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto g
	}
	if Q != 0 {
		j = n
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297320, 4)))
	S = *I(p.Add(a, v(u(l0))+68))
	f = *I(p.Add(a, v(u(l0))+60))
	T = base.B2i32(f < 0)
	if f < 0 {
		goto h
	}
	y = f
i:
	if u(y) <= u(x) {
		j = n
		goto a
	}
	V = *I(p.Add(a, v(u(l0))+64))
	if f < 0 {
		goto j
	}
	o = l0 + 64
k:
	if o == 0 {
		j = n
		goto a
	}
	d = o + x*1056
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(436), 4)))))
	A = l0 + 296112
	C = c + 440
	if A == C {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 536, 4)))
	if 95 < u(g+-1) {
		goto l
	}
	*I(p.Add(a, v(u(l0))+v(k[49]))) = g
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, A, C, g)
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	D = 64
	if u(e) < u(D) {
		goto m
	}
	q = D
n:
	*I(p.Add(a, v(u(l0))+v(k[50]))) = q
	E = l0 + 296212
	if e == 0 {
		F = q
		goto o
	}
	if e == 0 {
		goto p
	}
	W = *I(p.Add(a, u(d)))
	base.MemoryCopy(m, E, W, e)
p:
	X = *I(p.Add(a, v(u(l0))+v(k[50])))
	F = X
o:
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(E+F)), 0, 1))) = b(G)
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1048, 4)))
	h = *I(p.Add(a, v(u(d))+1036))
	if h == G {
		goto d
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, l0+296284, d+8, h)
d:
	*I(p.Add(a, v(u(l0))+v(k[51]))) = Y
	*I(p.Add(a, v(u(l0))+v(k[52]))) = h
	if z&3 != 2 {
		J = 134
		goto q
	}
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(436), 4)))))
	if z == Z {
		goto r
	}
	H = 134
s:
	J = H
q:
	j = J
a:
	return j
g:
	return 0
h:
	y = S
	goto i
j:
	o = V
	goto k
l:
	*I(p.Add(a, v(u(l0))+v(k[49]))) = 0
	goto b
m:
	q = e
	goto n
r:
	H = 0
	goto s
}
func Fn64392(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, B, c, b, q, C, h, D, r, s, f, g, E, k, j, t i
	var F, l, n, G, o, w, H, x, J, y, K, z, A, d i
	e = Fn12247(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	q = base.I32_popcnt(b)
	if 1 < u(q) {
		goto e
	}
	h = (b + -1) & e
b:
	D = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D+h<<2)), 0, 4)))
	if r == 0 {
		d = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		d = c
		goto a
	}
	f = s
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == e {
		goto g
	}
	if 1 < u(q) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	A = *I(p.Add(a, u(f)))
	if A != 0 {
		f = A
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
	C = base.I32_rem_u_s(e, b)
	h = C
	goto b
g:
	j = f + 8
	t = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	if l < t {
		goto j
	}
	n = l
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto l
	}
	w = o
m:
	if n != w {
		z = t
		goto n
	}
	H = *I(p.Add(a, u(j)))
	if l < 0 {
		goto o
	}
	x = j
p:
	J = *I(p.Add(a, u(l1)))
	if o < 0 {
		goto q
	}
	y = l1
r:
	K = Fn9463(m, x, y, n)
	a = m.M
	z = base.B2i32(K == 0)
n:
	if z == 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	E = base.I32_rem_u_s(g, b)
	k = E
	goto c
j:
	n = F
	goto k
l:
	w = G
	goto m
o:
	x = H
	goto p
q:
	y = J
	goto r
}
func Fn64786(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, e, q, r, c, s, t, d, w, f, x, g, y, z i
	var A, C, D, E, F, G, h, H, l i
	var J j
	_, _, _, _ = q, r, w, D
	n = m.G0
	b = n - 16
	m.G0 = b
	if l1 == 0 {
		l = 1
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	if l1 == o {
		goto d
	}
	e = l0 + 3240
	q = Fn9546(m, e)
	a = m.M
	*I(p.Add(a, v(u(l0))+v(k[53]))) = l1
	r = Fn9550(m, e)
	a = m.M
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 872, 4))) = l0
	c = 0
	s = *I(p.Add(a, v(u(l0))+v(k[53])))
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17821784, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, 0, 17821795, 1))))
	w = base.B2i32(d < c)
	if d < c {
		goto e
	}
	f = 17821784
f:
	x = *I(p.Add(a, k[54]))
	if d < c {
		goto g
	}
	g = d
h:
	Fn15659(m, b+14, s, f, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 14, 1))))
	base.AtomicStore32_8(m, l0, i(9081), z)
	Fn15518(m, l0, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	h = c
i:
	l = h
c:
	m.G0 = b + 16
	return l
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	if C == 0 {
		goto k
	}
	m.ExcPending = 1
	goto a
e:
	f = t
	goto f
g:
	g = x
	goto h
k:
	m.G0 = b
	D = Fn9042(m, i(J))
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn52473(m, 93010)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 1
	goto i
j:
	return 0
}
func Fn64885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, c, j, l, n, o, d, q, r, s, t, e, w, x i
	var y, z, A, f i
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 32, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i) i)(m, c, 11581624, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	e = 16
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+l2<<2)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = y
	f = 0
d:
	m.G0 = b + 16
	return f
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l1
	Fn52178(m, 3938, 0, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 1
	goto d
b:
	d = *I(p.Add(a, k[55]))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i) i)(m, d, 11581636, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto f
	}
	e = 20
	goto c
e:
	return 0
}
func Fn65228(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, B, c, b, q, C, h, D, r, s, f, g, E, k, j, t i
	var F, l, n, G, o, w, H, x, J, y, K, z, A, d i
	e = Fn12247(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		d = c
		goto a
	}
	q = base.I32_popcnt(b)
	if 1 < u(q) {
		goto e
	}
	h = (b + -1) & e
b:
	D = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D+h<<2)), 0, 4)))
	if r == 0 {
		d = c
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		d = c
		goto a
	}
	f = s
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if e == g {
		goto g
	}
	if 1 < u(q) {
		goto h
	}
	k = g & (b + -1)
c:
	if k != h {
		d = c
		goto a
	}
i:
	A = *I(p.Add(a, u(f)))
	if A != 0 {
		f = A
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
	C = base.I32_rem_u_s(e, b)
	h = C
	goto b
g:
	j = f + 8
	t = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	if l < t {
		goto j
	}
	n = l
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto l
	}
	w = o
m:
	if n != w {
		z = t
		goto n
	}
	H = *I(p.Add(a, u(j)))
	if l < 0 {
		goto o
	}
	x = j
p:
	J = *I(p.Add(a, u(l1)))
	if o < 0 {
		goto q
	}
	y = l1
r:
	K = Fn9463(m, x, y, n)
	a = m.M
	z = base.B2i32(K == 0)
n:
	if z == 0 {
		goto i
	}
	d = f
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto c
	}
	E = base.I32_rem_u_s(g, b)
	k = E
	goto c
j:
	n = F
	goto k
l:
	w = G
	goto m
o:
	x = H
	goto p
q:
	y = J
	goto r
}
func Fn65292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, g, j, d, k, n, e, o, q, l, r, s, f i
	c = l1
	if 127 < c {
		goto c
	}
	if u(l2) < u(l3) {
		goto d
	}
	return -101
c:
	g = 0
	if 65535 < u(c) {
		f = g
		goto a
	}
	j = c << 1
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 12426592, 2))))
	if d == 0 {
		goto e
	}
	if u(l3) < u(l2+2) {
		goto b
	}
	k = 8
	n = d<<(uint(k)%32) | i(u(d)>>(uint(k)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(n)
	return 2
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(c)
	return 1
b:
	return -102
a:
	return f
e:
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 12557664, 2))))
	if e == 0 {
		goto f
	}
	if u(l2+3) <= u(l3) {
		goto g
	}
	return -103
f:
	if 62 < u(c+-65377) {
		f = g
		goto a
	}
	l = 2
	if u(l3) < u(l2+l) {
		goto b
	}
	r = 142
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(r)
	s = c + 64
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))) = b(s)
	f = l
	goto a
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))) = b(e)
	o = 143
	*B(p.Add(a, u(l2))) = b(o)
	q = i(u(e) >> 8)
	*B(p.Add(a, v(u(l2))+1)) = b(q)
	return 3
}
func Fn65569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, g, j, d, k, n, e, o, q, l, r, s, f i
	c = l1
	if 127 < c {
		goto c
	}
	if u(l2) < u(l3) {
		goto d
	}
	return -101
c:
	g = 0
	if 65535 < u(c) {
		f = g
		goto a
	}
	j = c << 1
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 14342336, 2))))
	if d == 0 {
		goto e
	}
	if u(l3) < u(l2+2) {
		goto b
	}
	k = 8
	n = d<<(uint(k)%32) | i(u(d)>>(uint(k)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(n)
	return 2
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(c)
	return 1
b:
	return -102
a:
	return f
e:
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 14473408, 2))))
	if e == 0 {
		goto f
	}
	if u(l2+3) <= u(l3) {
		goto g
	}
	return -103
f:
	if 62 < u(c+-65377) {
		f = g
		goto a
	}
	l = 2
	if u(l3) < u(l2+l) {
		goto b
	}
	r = 142
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(r)
	s = c + 64
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))) = b(s)
	f = l
	goto a
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))) = b(e)
	o = 143
	*B(p.Add(a, u(l2))) = b(o)
	q = i(u(e) >> 8)
	*B(p.Add(a, v(u(l2))+1)) = b(q)
	return 3
}
func Fn65589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var a, g, d, h, e, j, f i
	if !(u(l2) < u(l3)) {
		return -101
	}
	if 128 <= u(l1) {
		goto d
	}
	a = 1
a:
	if u(l2+a) <= u(l3) {
		goto e
	}
	return -100 - a
d:
	if !(2048 <= u(l1)) {
		a = 2
		goto a
	}
	if !(65536 <= u(l1)) {
		a = 3
		goto a
	}
	if !(u(l1) <= 2097151) {
		return 0
	}
	a = 4
	goto a
e:
	switch a + -1 {
	default:
		f = l1
	case 1:
		e = l1
		goto b
	case 2:
		d = l1
		goto c
	case 3:
		goto f
	}
g:
	*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(f)
	return a
b:
	j = e&63 | 128
	*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 1, 1))) = b(j)
	f = i(u(e)>>6) | 192
	goto g
c:
	h = d&63 | 128
	*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 2, 1))) = b(h)
	e = i(u(d)>>6) | 2048
	goto b
f:
	g = l1&63 | 128
	*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 3, 1))) = b(g)
	d = i(u(l1)>>6) | 65536
	goto c
}
func Fn65930(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, f, n, d, e, g, w, b, o, h, j, q, k, l, r, x i
	var s, t i
	if l1 == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(f) < u(c) {
		goto b
	}
	n = f
c:
	d = l1
	e = c
	g = c*12 + 16
d:
	if n == e {
		goto a
	}
	w = *I(p.Add(a, u(l0)))
	b = w + g
	o = b + -12
	h = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if u(h) < u(d) {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4))) = h - d
	return
a:
	return
b:
	n = c
	goto c
e:
	*I(p.Add(a, u(o))) = 0
	j = d - h
	q = b + -8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if u(k) <= u(j) {
		goto f
	}
	l = k - j
	*I(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 4))) = l
	if u(l2) <= u(l) {
		goto a
	}
	r = e + 1
	if u(f) <= u(r) {
		goto g
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = x + l
g:
	*I(p.Add(a, v(u(l0))+4)) = r
	return
f:
	*I(p.Add(a, u(q))) = 0
	s = e + 1
	*I(p.Add(a, v(u(l0))+4)) = s
	t = j - k
	if t != 0 {
		d = t
		e = s
		g = g + 12
		goto d
	}
	goto a
	goto a
}
func Fn66115(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, l, c, d, n, o, q, r, s, t, w, f, x, y, z i
	var g, A, B, C, b, D, h, E, F, j, G i
	_, _ = r, A
	e = 0
	k = m.G0
	l = 16
	c = k - l
	m.G0 = c
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4)))))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if n == e {
		f = e
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		*I(p.Add(a, v(u(d))+4)) = o
		q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
		r = 20
		s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4)))))
		t = q - d + s + -16
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(t))
		w = *I(p.Add(a, v(u(d))+8))
		f = w
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	Fn66116(m, c+8, y&-8, f, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		return 0
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	A = 24
	B = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(24), 4)))))
	C = g + B
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(24), 4))), u(C))
	b = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = g
	D = 0
	*I(p.Add(a, v(u(b))+4)) = D
	*I(p.Add(a, u(b))) = d
	h = 16
	E = b + h
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(E))
	F = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+4)) = b + F&-8
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4))), u(b))
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	G = j + l1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(G))
	m.G0 = c + h
	return j
}
