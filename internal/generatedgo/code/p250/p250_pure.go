package p250

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p249"
	"sync/atomic"
	p "unsafe"
)

func Fn178(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, k, q, l, r, s, t, f, w, x, y, c, g, n, z i
	var d, A, o, C, D, E, F, G, H, J, K, e i
	_ = D
	h = l1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 116, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 1))))
	if q&8 != 0 {
		goto b
	}
	l = *I(p.Add(a, u(j)))
	if l < 772 {
		goto b
	}
	if l != 65536 {
		goto c
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if u(r+-1) < 4 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1840, 4)))
	if s != 1 {
		goto g
	}
c:
	if l2 == 109 {
		f = l2
		goto d
	}
	if l2 == 116 {
		f = l2
		goto d
	}
	t = Fn484(m, l2)
	a = m.M
	f = t
d:
	c = f
h:
	g = -1
	if c == 70 {
		goto i
	}
	n = c
j:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if z == 768 {
		goto k
	}
	d = c
l:
	if d < 0 {
		e = g
		goto a
	}
	if d == 0 {
		goto m
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if A&1 != 0 {
		e = g
		goto a
	}
m:
	if h != 2 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	if o == 0 {
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2264, 4)))
	D = Fn467(m, C, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto f
	}
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 313, 1))) = b(d)
	*B(p.Add(a, v(u(l0))+312)) = b(h)
	*I(p.Add(a, v(u(l0))+308)) = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0+2312)), 52, 4)))
	if F != 0 {
		e = g
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 80, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	e = J
a:
	return e
g:
	w = *I(p.Add(a, v(u(k))+32))
	x = m.T0[w].(func(*base.Module, i) i)(m, l2)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		c = x
		goto h
	}
f:
	return 0
i:
	n = 40
	goto j
k:
	d = n
	goto l
}
func Fn214(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, o, d, q, r, s, t, b, w, x, y, z, k, A, B i
	var C, D, j, l, f, E, F, G, H, J, K, L, N, g, O, h i
	var P, n, Q, R i
	_ = Q
	c = 0
	e = Fn4808(m, l1, c, c, c, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		h = c
		goto b
	}
	d = 1
d:
	q = Fn4811(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto e
	}
	s = Fn4813(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto e
	}
	b = Fn4810(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	switch x + -1 {
	case 0:
		goto g
	default:
		g = d
	case 4:
		goto h
	}
c:
	Fn4807(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = g
	goto d
f:
	Q = Fn4814(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return n
b:
	Fn4807(m, h)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		n = c
		goto f
	}
a:
	return 0
e:
	Fn2549(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = d
	goto f
h:
	C = *I(p.Add(a, u(b)))
	if C != 5 {
		j = 0
		goto i
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	j = D
i:
	if j == 0 {
		h = b
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 40, 4)))
	if l == 0 {
		h = b
		goto b
	}
	f = Fn5605(m, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if f == 0 {
		h = b
		goto b
	}
	F = Fn4789(m, l0, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F < 0 {
		goto j
	}
	Fn5604(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = d
	goto c
g:
	if l2 == 0 {
		g = d
		goto c
	}
	y = *I(p.Add(a, u(b)))
	if y != 1 {
		k = 0
		goto k
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	k = z
k:
	A = Fn214(m, l0, k, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = A
	goto c
j:
	J = Fn4792(m, l0, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		g = d
		goto c
	}
	Fn5604(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = b
	goto b
}
func Fn241(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, d, r, s, k, l, n, e, t, o, f, g, h, w, c i
	var x, y, z, q, A, B i
	b = 0
	j = l0
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if d == 0 {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if r == 0 {
		n = b
		goto d
	}
	s = *I(p.Add(a, u(d)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 56, 4)))
	if b < k {
		goto e
	}
	l = b
f:
	n = l
d:
	b = n
	j = d + 12
	goto b
c:
	e = Fn3731(m, b<<2+4, 527806, 929)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e != 0 {
		goto g
	}
	return 0
e:
	l = k
	goto f
g:
	o = l0
h:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if f != 0 {
		goto i
	}
	g = b
	h = e + b<<2
j:
	if g < 0 {
		goto k
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if w < 1 {
		goto l
	}
	c = 0
	Fn240(m, c, c, c, c, c, c, c, 4, g, l0, l1)
	a = m.M
l:
	g = g + -1
	h = h + -4
	goto j
a:
	return 0
k:
	Fn3734(m, e, 527806, 951)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 1
i:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if x == 0 {
		goto m
	}
	y = *I(p.Add(a, u(f)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 56, 4)))
	q = e + z<<2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, u(q))) = A + 1
m:
	o = f + 12
	goto h
}
func Fn294(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, f, q, r, s, t, k, w, l, x, y, z, A, C, D i
	var g, E, F, h, d, G, H, K, e, L, N, O, P, Q, R, S i
	var T, b i
	var n j
	_ = C
	o = m.G0
	c = o - 32
	m.G0 = c
	f = -1
	if l0 == 0 {
		b = f
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 0 {
		b = f
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if r != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 531362, 4963, 420539)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 20, 144, k, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = f
b:
	m.G0 = c + 32
	return b
g:
	l = -1
	x = Fn868(m, l0, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		b = l
		goto b
	}
	z = *I(p.Add(a, v(u(l0))+12))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 68, 4)))
	C = m.T0[A].(func(*base.Module, i, i) i)(m, l0, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = 0
	if l0 == g {
		h = g
		goto d
	}
	E = *I(p.Add(a, u(l0)))
	if E != 0 {
		h = g
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	h = F
d:
	if h != 0 {
		goto e
	}
	d = 0
	if l0 == d {
		e = d
		goto c
	}
	G = *I(p.Add(a, u(l0)))
	if G != 0 {
		e = d
		goto c
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	if H != 0 {
		e = d
		goto c
	}
	K = *I(p.Add(a, v(u(l0))+96))
	e = base.B2i32(K == 0)
c:
	if e != 0 {
		goto e
	}
	b = 1
	goto b
a:
	return 0
e:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1993, 1))))
	if L&1 == 0 {
		goto f
	}
	N = Fn1238(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto f
	}
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = n
	*I(p.Add(a, v(u(c))+12)) = l0
	P = Fn296(m, l0, c+12, 64)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	b = P
	goto b
f:
	R = *I(p.Add(a, v(u(l0))+56))
	S = m.T0[R].(func(*base.Module, i) i)(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	b = S
	goto b
}
func Fn306(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, d, k, l, n, o, g, q, e, r, s, f, t, w, x i
	var y, z, A, C, D, E, F, G, H, K, h, L, c i
	j = m.G0
	b = j - 32
	m.G0 = b
	d = -1
	if l0 == 0 {
		c = d
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k != 0 {
		c = d
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if l != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 531362, 2788, 258470)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 20, 276, g, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = d
b:
	m.G0 = b + 32
	return c
e:
	e = 0
	if l0 == e {
		f = e
		goto c
	}
	r = *I(p.Add(a, u(l0)))
	if r != 0 {
		f = e
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	f = s
c:
	if f != 0 {
		goto f
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1993, 1))))
	if t&1 == 0 {
		goto d
	}
	w = Fn1238(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 2
	*I(p.Add(a, v(u(b))+12)) = l0
	*J(p.Add(a, v(u(b))+16)) = 0
	y = *I(p.Add(a, v(u(l0))+12))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = z
	A = Fn296(m, l0, b+12, 66)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		c = A
		goto b
	}
a:
	return 0
f:
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2573(m, 531362, 2806, 258470)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 20, 407, h, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = d
	goto b
d:
	D = *I(p.Add(a, v(u(l0))+12))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 60, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = F
	goto b
}
func Fn809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, k, b, c, d, y, z, l, A, C, D, E, n, F, e, f i
	var g, o, q, r, s, t, h, G, H, w, J, x i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if j == 0 {
		goto c
	}
	k = *I(p.Add(a, u(l1)))
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	c = j + -1
	*I(p.Add(a, v(u(l1))+4)) = c
	d = k + 1
	*I(p.Add(a, u(l1))) = d
	if u(b) <= u(c) {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 523925, 53, 376171)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = 0
	Fn863(m, l0, 50, 336, l, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
d:
	*I(p.Add(a, v(u(l1))+4)) = c - b
	*I(p.Add(a, u(l1))) = d + b
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 816, 4)))
	if C == b {
		goto e
	}
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 523925, 59, 376171)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	Fn863(m, l0, 40, 337, n, n)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		return 0
	}
a:
	return 0
e:
	e = 0
	if b == e {
		h = e
		goto b
	}
	f = d
	g = l0 + 752
	o = b
f:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if q != r {
		goto g
	}
	s = 1
	t = o + -1
	if t != 0 {
		f = f + s
		g = g + s
		o = t
		goto f
	}
	h = e
b:
	if h == 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 523925, 73, 376171)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	w = 0
	Fn863(m, l0, 40, 337, w, w)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return 0
h:
	x = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 888, 4))) = x
	return x
g:
	h = q - r
	goto b
}
func Fn1102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, g, x, n, h, o, y, j, e, z, q, k, r, s, A, t i
	var w, C, D, d, f, E, F, c i
	l = 0
	if l1 < l {
		c = l
		goto a
	}
	g = 0
	if l0 == g {
		c = g
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = x & -16
	n = *I(p.Add(a, u(l0)))
	h = i(u(l1) >> 3)
	if n <= h {
		goto d
	}
	o = *I(p.Add(a, v(u(l0))+8))
	if o != 0 {
		r = o
		goto b
	}
d:
	if l2 != 0 {
		goto e
	}
	c = 1
a:
	return c
b:
	s = r + h
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	t = (l1 ^ -1) & 7
	if l2 != 0 {
		goto f
	}
	w = 0
g:
	C = A&base.I32_rotl(i(-2), t) | w
	*B(p.Add(a, u(s))) = b(C)
	D = *I(p.Add(a, u(l0)))
	d = D + -1
h:
	f = 1
	if d+f < f {
		c = f
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+8))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+d)), 0, 1))))
	if F != 0 {
		c = f
		goto a
	}
	*I(p.Add(a, u(l0))) = d
	d = d + -1
	goto h
e:
	y = *I(p.Add(a, v(u(l0))+8))
	j = h + 1
	e = Fn3735(m, y, n, j, 524003, 170)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto i
	}
	if e == 0 {
		c = g
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	k = j - q
	if k < 1 {
		goto c
	}
	if k == 0 {
		goto c
	}
	base.MemoryFill(m, e+q, i(0), k)
c:
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, v(u(l0))+8)) = e
	r = e
	goto b
i:
	return 0
f:
	w = i(1) << (uint(t) % 32)
	goto g
}
func Fn1126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var G, W, g, X, d, Y, r, f, Z, s, c, J, K, L, l, aa i
	var ab, t, n, N, w, j, O, ac, e, ad, k, x, ae, y, o, z i
	var af, ag, ah, ai, P, aj, Q, A, R, S, C, T, D, E, q, U i
	var V, F i
	_, _ = Z, ag
	G = 0
	W = m.G0
	g = W - 16
	m.G0 = g
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = X
	d = Fn1128(m, l0, G, g+12, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if d == -1 {
		F = G
		goto b
	}
	r = *I(p.Add(a, v(u(g))+12))
	if l3 == -1 {
		goto f
	}
	f = l3
g:
	Z = base.B2i32(d == -2)
	if d == -2 {
		goto h
	}
	s = 0
i:
	if d == -2 {
		goto j
	}
	c = d
k:
	if l1 == 0 {
		goto c
	}
	J = r + 3
	if 20 < u(J) {
		goto l
	}
	if i(1)<<(uint(J)%32)&1572865 != 0 {
		goto m
	}
l:
	if d == -2 {
		goto n
	}
	K = 0
o:
	L = l4&192 | K
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 30 < f {
		goto p
	}
	aa = L | f&31
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(aa)
	e = l + 1
q:
	if s != 2 {
		goto r
	}
	ad = 128
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(ad)
	z = e + 1
d:
	*I(p.Add(a, u(l1))) = z
m:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ag = Fn1128(m, l0, af, g+12, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if d != -2 {
		goto s
	}
	ai = 0
	P = *I(p.Add(a, u(l1)))
	*H(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 2))) = h(ai)
	*I(p.Add(a, u(l1))) = P + 2
c:
	Q = r + 3
	if 20 < u(Q) {
		goto t
	}
	if i(1)<<(uint(Q)%32)&1572865 != 0 {
		F = c
		goto b
	}
t:
	if 0 <= c {
		goto u
	}
	V = -1
v:
	F = V
b:
	m.G0 = g + 16
	return F
a:
	return 0
f:
	f = r
	goto g
h:
	s = 2
	goto i
j:
	c = 0
	goto k
n:
	K = 32
	goto o
p:
	ab = L | 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(ab)
	t = f
	n = 0
w:
	if 0 < t {
		goto x
	}
	N = l + n
	w = f
	j = 0
y:
	if n+j < 1 {
		goto z
	}
	if j != 0 {
		goto A
	}
	O = 0
B:
	ac = w&127 | O
	*B(p.Add(a, base.MemoryEA(m, v(u(N+j)), 0, 1))) = b(ac)
	w = i(u(w) >> 7)
	j = j + -1
	goto y
x:
	t = i(u(t) >> 7)
	n = n + 1
	goto w
z:
	e = N + 1
	goto q
A:
	O = -128
	goto B
r:
	if c < 128 {
		goto C
	}
	k = 0
	x = c
D:
	if x == 0 {
		goto E
	}
	k = k + 1
	x = i(u(x) >> 8)
	goto D
C:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(c)
	z = e + 1
	goto d
E:
	ae = k | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(ae)
	y = c
	o = k
F:
	if !(o < 1) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e+o)), 0, 1))) = b(y)
		y = i(u(y) >> 8)
		o = o + -1
		goto F
	}
	z = e + k + 1
	goto d
s:
	aj = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = aj + d
	goto c
u:
	if f < 31 {
		C = 1
		goto G
	}
	A = f
	R = 1
H:
	S = R + 1
	if 127 < u(A) {
		A = i(u(A) >> 7)
		R = S
		goto H
	}
	C = S
G:
	if s != 2 {
		goto I
	}
	q = C + 3
e:
	if q < c^2147483647 {
		goto J
	}
	U = -1
K:
	V = U
	goto v
I:
	T = C + 1
	if u(c) < 128 {
		q = T
		goto e
	}
	D = c
	E = T
L:
	if D < 1 {
		q = E
		goto e
	}
	D = i(u(D) >> 8)
	E = E + 1
	goto L
J:
	U = q + c
	goto K
}
func Fn1282(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, f, g, h, r, s, j, t, w, x, d, k, y, z, A i
	var B, l, n, o, C, D, E, e, F, G, c i
	q = m.G0
	b = q - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	f = -2
	if l0 == 0 {
		c = f
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == 0 {
		goto c
	}
	if l1 != 14 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	if h != 0 {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 531277, 690, 304918)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 32, 121, j, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = f
b:
	m.G0 = b + 16
	return c
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if w != 0 {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if x == 0 {
		l = h
		n = l2
		goto f
	}
e:
	d = 0
	k = Fn1261(m, l0, 6, b+12, d, 14, d, 1, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if k < 1 {
		c = k
		goto b
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 44, 4)))
	B = *I(p.Add(a, v(u(b))+12))
	l = A
	n = B
f:
	o = m.T0[l].(func(*base.Module, i, i, i) i)(m, l0, 14, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+8))
	if D != 0 {
		goto g
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if E == 0 {
		c = o
		goto b
	}
g:
	e = 0
	F = Fn1261(m, l0, 134, b+12, e, 14, e, o, e)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		c = F
		goto b
	}
a:
	return 0
}
func Fn2140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, n, d, o, q, r, e, s, c, f, t, w, x, y, z i
	var A, B, C, D, E, F, G, H, J, K, L, b, j, g, h, N i
	if l1 == 0 {
		goto g
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	l = Fn1369(m, l1, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
g:
	d = 0
	if l2|l3 == d {
		b = d
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 148, 4)))
	if q == 0 {
		goto h
	}
	if l4 != 0 {
		c = 0
		f = l4
		goto i
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	e = Fn1416(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	c = e
	f = e
i:
	if l2 == 0 {
		goto j
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 148, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i, i) i)(m, l0, l2, t, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
j:
	if l3 == 0 {
		b = c
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	B = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 148, 4)))
	D = m.T0[C].(func(*base.Module, i, i, i, i) i)(m, l0, l3, A, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto d
	}
	b = c
b:
	g = b
	h = 1
e:
	Fn1420(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return h
c:
	return 0
a:
	return 0
d:
	g = c
	h = 0
	goto e
f:
	g = 0
	h = j
	goto e
h:
	if l2 == 0 {
		goto k
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	G = Fn1369(m, l2, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		j = 0
		goto f
	}
k:
	if l3 == 0 {
		b = d
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	K = Fn1369(m, l3, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		j = 0
		goto f
	}
	b = 0
	goto b
}
func Fn3342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, c, o, q, d, r, s, e, t, w, x, f, y, g, z, A i
	var B, b, h, C, D, E, F, j, G, k, H, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if n == 0 {
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if c != 0 {
		goto e
	}
d:
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 527170, 176, 368856)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 16, 140, d, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	e = Fn3130(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 527170, 181, 368856)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 16, 140, f, f)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return 0
	}
a:
	return 0
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if g != 0 {
		b = g
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+72))
	A = Fn3130(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = A
g:
	if l1 != 0 {
		goto h
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if h != 0 {
		goto i
	}
	return 0
b:
	return l
c:
	l = 1
	goto b
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	j = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = Fn2029(m, l1, G, F, b, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if k < 1 {
		l = j
		goto b
	}
	*I(p.Add(a, u(l2))) = k
	goto c
i:
	C = Fn2058(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = base.I32_div_s(C+7, i(8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = E
	goto c
}
func Fn3529(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, c, n, A, B, C, D, d, o, b, E, g, F, G, q, h i
	var r, s, t, H, K, e, k, f i
	var w, L, x, l, N, O, P, y j
	_ = G
	z = m.G0
	c = z - 16
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	B = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, v(u(l0))+8))
	w = m.T0[C].(func(*base.Module, i, i) j)(m, A, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0+32, i(0), 4)))))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	x = w & L
	l = x
e:
	o = base.I32_wrap_i64(l) << 6
	b = 0
f:
	if b == 64 {
		goto g
	}
	E = *I(p.Add(a, u(d)))
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, E+o+b+8, i(0), 4)))))
	if g != 0 {
		goto h
	}
	if n == 0 {
		goto a
	}
	f = 0
b:
	m.G0 = c + 16
	return f
d:
	return 0
g:
	k = 0
	if n == k {
		f = k
		goto b
	}
	P = *J(p.Add(a, v(u(d))+8))
	y = P & (l + 1)
	if y != x {
		l = y
		goto e
	}
	f = k
	goto b
a:
	b = b + 16
	goto f
h:
	F = *I(p.Add(a, u(d)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	N = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, F+o+b, i(0), 8)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = N
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	if w != O {
		goto a
	}
	q = g + 8
	h = 1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if r == 0 {
		e = h
		goto c
	}
	s = *I(p.Add(a, v(u(l1))+4))
	if s == 0 {
		e = h
		goto c
	}
	t = *I(p.Add(a, u(q)))
	H = *I(p.Add(a, u(l1)))
	if t != H {
		e = h
		goto c
	}
	K = Fn9463(m, r, s, t)
	a = m.M
	e = base.B2i32(K == 0)
c:
	if e != 0 {
		f = g
		goto b
	}
	goto a
	goto a
}
func Fn4166(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, o, q, d, r, s, c, t, e, w, x, f, y, g i
	var h, z, j, k, A, C i
	if l0 == 0 {
		goto b
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if l&1 != 0 {
		goto e
	}
	return l0
c:
	return b
b:
	return 0
e:
	b = Fn1110(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 531376, 28, 241055)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 8, 524301, d, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = s | 13
	c = *I(p.Add(a, v(u(l0))+12))
	if c < 1 {
		f = c
		goto g
	}
	t = *I(p.Add(a, v(u(l0))+16))
	e = Fn3750(m, t, c, 531376, 36)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+16)) = e
	if e == 0 {
		goto d
	}
	x = *I(p.Add(a, v(u(l0))+12))
	f = x
g:
	*I(p.Add(a, v(u(b))+12)) = f
	y = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(b))+8)) = y
	g = *I(p.Add(a, v(u(l0))+4))
	if g == 0 {
		goto h
	}
	h = Fn3747(m, g, 531376, 42)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = h
	if h == 0 {
		goto d
	}
h:
	j = *I(p.Add(a, u(l0)))
	if j == 0 {
		goto c
	}
	k = Fn3747(m, j, 531376, 45)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = k
	if k != 0 {
		goto c
	}
d:
	Fn1109(m, b)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto b
	}
a:
	return 0
}
func Fn4284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, d, b, l, n, o, q, e, g, h, f, j, r, s, t, w i
	var x, y, z, A, c i
	k = m.G0
	d = k - 16
	m.G0 = d
	b = l1
f:
	if b < 21 {
		goto g
	}
	l = Fn1274(m, l0, 9583744, 20)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 20 {
		goto d
	}
	b = b + -20
	goto f
b:
	m.G0 = d + 16
	return c
d:
	c = 0
	goto b
g:
	o = Fn1274(m, l0, 9583744, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != b {
		goto d
	}
	e = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	h = base.B2i32(l2 != e) & base.B2i32(g&64 == e)
	f = base.B2i32(l3 != e) & base.B2i32(g&256 == e)
	if f != 0 {
		goto e
	}
	if h != 0 {
		goto e
	}
	c = 1
	goto b
a:
	return 0
e:
	if h == 0 {
		goto h
	}
	j = 0
	r = Fn1278(m, l0, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r < 1 {
		c = j
		goto b
	}
	if f == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = l3
	t = Fn1302(m, l0, 1422430, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if !(1 <= t) {
		c = j
		goto b
	}
c:
	z = Fn1274(m, l0, 1550077, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = base.B2i32(z == 2)
	goto b
h:
	if f == 0 {
		goto c
	}
	x = Fn1278(m, l0, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x < 1 {
		goto d
	}
	goto c
	goto c
}
func Fn4323(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, c, g, o, e, q, r, k, s, d, t, w, h, x, j, y i
	var z, l, f, A, C, D, E, F, G, H, J, K, L, N, O, b i
	n = m.G0
	c = n - 16
	m.G0 = c
	g = Fn4321(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if g == 0 {
		goto d
	}
	e = Fn1862(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if e != 0 {
		goto e
	}
	b = 0
a:
	m.G0 = c + 16
	return b
d:
	d = 0
	t = Fn4320(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t == 0 {
		b = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if h == 0 {
		b = d
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if x != 16 {
		b = d
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if j == 0 {
		b = d
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if y < 1 {
		b = d
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = z
	l = 0
	f = Fn1145(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if f == 0 {
		b = l
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+20))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	F = Fn1062(m, c+12, c+8, c+4, c, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 32 {
		goto c
	}
	H = *I(p.Add(a, v(u(c))+4))
	if H != 16 {
		goto c
	}
	J = *I(p.Add(a, v(u(c))+12))
	K = *I(p.Add(a, v(u(c))+8))
	L = Fn1864(m, f, J, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		goto c
	}
	b = f
	goto a
b:
	return 0
e:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	if r&16 == 0 {
		b = e
		goto a
	}
	k = 0
	Fn1074(m, e, k, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	b = e
	goto a
c:
	Fn1146(m, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	b = l
	goto a
}
func Fn4745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, R, c, X, Y, ax, Z, w, S, aa, x, y, d, ay, ab i
	var o, z, e, ac, ad, az, ae, A, T, af, B, C, f, aA, ag, q i
	var aB, aC, g, ah, ai, aD, aj, D, U, ak, E, F, h, aE, al, r i
	var G, j, am, an, aF, ao, H, V, ap, K, L, k, aG, aq, s, l i
	var ar, as, aH, at, N, W, au, O, P, n, aI, av, t, aJ, Q i
	_ = aB
	aw = m.G0
	b = aw - 80
	m.G0 = b
	if l1 != 29 {
		Q = -2
		goto a
	}
	R = 0
	if l0 == R {
		Q = R
		goto a
	}
	if l2 != 48 {
		Q = R
		goto a
	}
	c = 48
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Y = X + 384
	*I(p.Add(a, v(u(l0))+20)) = Y
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Z = 0
	*I(p.Add(a, v(u(l0))+24)) = ax + base.B2i32(u(Y) < u(X)) + Z
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if w == Z {
		y = l3
		d = c
		goto h
	}
	S = l0 + 28
	aa = S + w
	if u(w+c|c) < 64 {
		goto i
	}
	x = 64 - w
	if x == 0 {
		goto j
	}
	base.MemoryCopy(m, aa, l3, x)
j:
	Fn4741(m, l0, S, 1)
	a = m.M
	base.MemoryFill(m, S, i(0), i(68))
	y = l3 + x
	d = c - x
h:
	if 64 <= u(d) {
		goto k
	}
	ab = y
	o = d
l:
	if o == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+92)) = o
	if o == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+28, ab, o)
b:
	base.MemoryFill(m, b+32, i(54), i(40))
	z = b + 32
	e = 40
	ac = *I(p.Add(a, v(u(l0))+20))
	ad = ac + 320
	*I(p.Add(a, v(u(l0))+20)) = ad
	az = *I(p.Add(a, v(u(l0))+24))
	ae = 0
	*I(p.Add(a, v(u(l0))+24)) = az + base.B2i32(u(ad) < u(ac)) + ae
	A = *I(p.Add(a, v(u(l0))+92))
	if A == ae {
		C = z
		f = e
		goto m
	}
	T = l0 + 28
	af = T + A
	if u(A+e|e) < 64 {
		goto n
	}
	B = 64 - A
	if B == 0 {
		goto o
	}
	base.MemoryCopy(m, af, z, B)
o:
	Fn4741(m, l0, T, 1)
	a = m.M
	base.MemoryFill(m, T, i(0), i(68))
	C = z + B
	f = e - B
m:
	if 64 <= u(f) {
		goto p
	}
	ag = C
	q = f
q:
	if q == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+92)) = q
	if q == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+28, ag, q)
c:
	aB = Fn4743(m, b, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto g
	}
	base.MemoryFill(m, l0+20, i(0), i(76))
	*I(p.Add(a, v(u(l0))+16)) = -1009589776
	*J(p.Add(a, v(u(l0))+8)) = 1167088121787636990
	*J(p.Add(a, u(l0))) = -1167088121787636991
	g = 48
	ah = *I(p.Add(a, v(u(l0))+20))
	ai = ah + 384
	*I(p.Add(a, v(u(l0))+20)) = ai
	aD = *I(p.Add(a, v(u(l0))+24))
	aj = 0
	*I(p.Add(a, v(u(l0))+24)) = aD + base.B2i32(u(ai) < u(ah)) + aj
	D = *I(p.Add(a, v(u(l0))+92))
	if D == aj {
		F = l3
		h = g
		goto r
	}
	U = l0 + 28
	ak = U + D
	if u(D+g|g) < 64 {
		goto s
	}
	E = 64 - D
	if E == 0 {
		goto t
	}
	base.MemoryCopy(m, ak, l3, E)
t:
	Fn4741(m, l0, U, 1)
	a = m.M
	base.MemoryFill(m, U, i(0), i(68))
	F = l3 + E
	h = g - E
r:
	if 64 <= u(h) {
		goto u
	}
	al = F
	r = h
v:
	if r == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+92)) = r
	if r == 0 {
		goto d
	}
	base.MemoryCopy(m, l0+28, al, r)
d:
	base.MemoryFill(m, b+32, i(92), i(40))
	G = b + 32
	j = 40
	am = *I(p.Add(a, v(u(l0))+20))
	an = am + 320
	*I(p.Add(a, v(u(l0))+20)) = an
	aF = *I(p.Add(a, v(u(l0))+24))
	ao = 0
	*I(p.Add(a, v(u(l0))+24)) = aF + base.B2i32(u(an) < u(am)) + ao
	H = *I(p.Add(a, v(u(l0))+92))
	if H == ao {
		L = G
		k = j
		goto w
	}
	V = l0 + 28
	ap = V + H
	if u(H+j|j) < 64 {
		goto x
	}
	K = 64 - H
	if K == 0 {
		goto y
	}
	base.MemoryCopy(m, ap, G, K)
y:
	Fn4741(m, l0, V, 1)
	a = m.M
	base.MemoryFill(m, V, i(0), i(68))
	L = G + K
	k = j - K
w:
	if 64 <= u(k) {
		goto z
	}
	aq = L
	s = k
A:
	if s == 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+92)) = s
	if s == 0 {
		goto e
	}
	base.MemoryCopy(m, l0+28, aq, s)
e:
	l = 20
	ar = *I(p.Add(a, v(u(l0))+20))
	as = ar + 160
	*I(p.Add(a, v(u(l0))+20)) = as
	aH = *I(p.Add(a, v(u(l0))+24))
	at = 0
	*I(p.Add(a, v(u(l0))+24)) = aH + base.B2i32(u(as) < u(ar)) + at
	N = *I(p.Add(a, v(u(l0))+92))
	if N == at {
		P = b
		n = l
		goto B
	}
	W = l0 + 28
	au = W + N
	if u(N+l|l) < 64 {
		goto C
	}
	O = 64 - N
	if O == 0 {
		goto D
	}
	base.MemoryCopy(m, au, b, O)
D:
	Fn4741(m, l0, W, 1)
	a = m.M
	base.MemoryFill(m, W, i(0), i(68))
	P = b + O
	n = l - O
B:
	if 64 <= u(n) {
		goto E
	}
	av = P
	t = n
F:
	if t == 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+92)) = t
	if t == 0 {
		goto f
	}
	base.MemoryCopy(m, l0+28, av, t)
f:
	Fn3737(m, b, 20)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto g
	}
	Q = 1
a:
	m.G0 = b + 80
	return Q
k:
	Fn4741(m, l0, y, i(u(d)>>6))
	a = m.M
	ab = y + d&-64
	o = d & 63
	goto l
i:
	base.MemoryCopy(m, aa, l3, c)
	ay = *I(p.Add(a, v(u(l0))+92))
	*I(p.Add(a, v(u(l0))+92)) = ay + c
	goto b
p:
	Fn4741(m, l0, C, i(u(f)>>6))
	a = m.M
	ag = C + f&-64
	q = f & 63
	goto q
n:
	base.MemoryCopy(m, af, z, e)
	aA = *I(p.Add(a, v(u(l0))+92))
	*I(p.Add(a, v(u(l0))+92)) = aA + e
	goto c
g:
	return 0
u:
	Fn4741(m, l0, F, i(u(h)>>6))
	a = m.M
	al = F + h&-64
	r = h & 63
	goto v
s:
	base.MemoryCopy(m, ak, l3, g)
	aE = *I(p.Add(a, v(u(l0))+92))
	*I(p.Add(a, v(u(l0))+92)) = aE + g
	goto d
z:
	Fn4741(m, l0, L, i(u(k)>>6))
	a = m.M
	aq = L + k&-64
	s = k & 63
	goto A
x:
	base.MemoryCopy(m, ap, G, j)
	aG = *I(p.Add(a, v(u(l0))+92))
	*I(p.Add(a, v(u(l0))+92)) = aG + j
	goto e
E:
	Fn4741(m, l0, P, i(u(n)>>6))
	a = m.M
	av = P + n&-64
	t = n & 63
	goto F
C:
	base.MemoryCopy(m, au, b, l)
	aI = *I(p.Add(a, v(u(l0))+92))
	*I(p.Add(a, v(u(l0))+92)) = aI + l
	goto f
}
func Fn6383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, b, f, g, h, j, k, a, l, n, o, q, c, r i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1477, 431043)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	g = Fn6368(m, l0, l1, l2, 116, 757177, 0, 2284, l5, l6, 2290, 2291)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	if l4&2 == 0 {
		goto d
	}
	j = Fn6368(m, l0, l1, l2, 116, 757351, 0, 2284, l5, l6, 2290, 2292)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
d:
	if l4&132 == 0 {
		goto e
	}
	a = 0
	l = Fn6368(m, l0, l1, l2, 116, 796268, a, 2284, a, a, a, 2293)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return l
e:
	Fn2571(m)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 520283, 1477, 431043)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
}
func Fn6413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, b, f, g, h, j, k, a, l, n, o, q, c, r i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1496, 432630)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	g = Fn6368(m, l0, l1, l2, 116, 757177, 0, 2297, l5, l6, 2290, 2291)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	if l4&2 == 0 {
		goto d
	}
	j = Fn6368(m, l0, l1, l2, 116, 757351, 0, 2298, l5, l6, 2290, 2292)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
d:
	if l4&132 == 0 {
		goto e
	}
	a = 0
	l = Fn6368(m, l0, l1, l2, 116, 796268, a, 2299, a, a, a, 2293)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return l
e:
	Fn2571(m)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 520283, 1496, 432630)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
}
func Fn6700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, b, f, g, h, j, k, a, l, n, o, q, c, r i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1704, 431197)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	g = Fn6368(m, l0, l1, l2, 116, 757177, 0, 2284, l5, l6, 2290, 2291)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	if l4&2 == 0 {
		goto d
	}
	j = Fn6368(m, l0, l1, l2, 116, 757351, 0, 2284, l5, l6, 2290, 2292)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
d:
	if l4&132 == 0 {
		goto e
	}
	a = 0
	l = Fn6368(m, l0, l1, l2, 116, 796268, a, 2284, a, a, a, 2293)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return l
e:
	Fn2571(m)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 520283, 1704, 431197)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
}
func Fn6704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var d, e, b, f, g, h, j, k, a, l, n, o, q, c, r i
	if l3 == 0 {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 520283, 1705, 432784)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	if l4&1 == 0 {
		goto c
	}
	g = Fn6368(m, l0, l1, l2, 116, 757177, 0, 2297, l5, l6, 2290, 2291)
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	if l4&2 == 0 {
		goto d
	}
	j = Fn6368(m, l0, l1, l2, 116, 757351, 0, 2298, l5, l6, 2290, 2292)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
d:
	if l4&132 == 0 {
		goto e
	}
	a = 0
	l = Fn6368(m, l0, l1, l2, 116, 796268, a, 2299, a, a, a, 2293)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return l
e:
	Fn2571(m)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 520283, 1705, 432784)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524550, c, c)
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
}
func Fn7414(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, A, c, o, B, C, D, q, r, E, j, e, s, F, f, k i
	var t, G, H, J, K, l, g, w, L, h, x, y, N, O, P, Q i
	var R, S, b, z, T, d i
	_ = T
	n = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = n
	B = Fn7347(m, l0, l1, c+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		d = n
		goto b
	}
	D = *I(p.Add(a, v(u(c))+12))
	if D != 0 {
		d = 1
		goto b
	}
	q = *I(p.Add(a, u(l0)))
	if q == 0 {
		goto f
	}
	r = 0
	E = Fn9558(m, q)
	a = m.M
	if base.B2i32(E == r) == 0 {
		d = r
		goto b
	}
f:
	j = 0
	if l1 == j {
		f = j
		goto d
	}
	e = l1
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if s == 0 {
		f = j
		goto d
	}
	F = Fn9471(m, 520139, s)
	a = m.M
	if F != 0 {
		goto h
	}
	f = e
d:
	if f == 0 {
		goto i
	}
	k = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if t == k {
		b = k
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	J = Fn3859(m, f, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		b = k
		goto c
	}
i:
	l = 0
	if l1 == l {
		h = l
		goto e
	}
	g = l1
j:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if w == 0 {
		h = l
		goto e
	}
	L = Fn9471(m, 66308, w)
	a = m.M
	if L != 0 {
		goto k
	}
	h = g
e:
	if h == 0 {
		goto l
	}
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	if y == 0 {
		b = x
		goto c
	}
	N = Fn2817(m, y)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn3859(m, h, N)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		b = x
		goto c
	}
l:
	R = Fn7346(m, l0, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	b = R
c:
	z = *I(p.Add(a, u(l0)))
	if z == 0 {
		d = b
		goto b
	}
	T = Fn9562(m, z)
	a = m.M
	d = b
b:
	m.G0 = c + 16
	return d
a:
	return 0
h:
	e = e + 20
	goto g
k:
	g = g + 20
	goto j
}
func Fn7630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, h, w, x, j, y, z, k, A, l, B, C, e, f, n, D i
	var E, F, g, o, q, G, H, r, s, b, J, K, L, N, O, t i
	var P, Q, R, S, c i
	_ = A
	d = 0
	if l0 == d {
		c = d
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l2|h != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 528173, 141, 85729)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 57, 114, j, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
b:
	return c
c:
	if l2 == 0 {
		e = h
		goto d
	}
	z = Fn5691(m)
	a = m.M
	if z != 0 {
		goto e
	}
	l = 0
f:
	if l == 0 {
		c = d
		goto b
	}
	B = *I(p.Add(a, v(u(l0))+8))
	Fn7209(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = l2
	e = l2
d:
	f = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if n == f {
		g = e
		o = f
		goto g
	}
	D = Fn2799(m, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+8))
	g = F
	o = D
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	if q == 0 {
		r = f
		s = g
		goto h
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	H = *I(p.Add(a, v(u(l0))+8))
	r = G
	s = H
h:
	b = 0
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	L = Fn5721(m, J, b, o, l1, r, K, b, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		c = b
		goto b
	}
	O = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, v(u(l0))+8))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	R = Fn3072(m, O, P, Q, l3)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		c = base.B2i32(R != 0)
		goto b
	}
a:
	return 0
e:
	k = 1
	A = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(4), 4))), base.Ui32(k)))
	l = k
	goto f
}
func Fn7803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var C, D, d, s, t, h, j, k, l, g, n, a, o, f, w, E i
	var x, q, e, y, F, G, z, H, I, J, r, A i
	C = 0
	D = m.G0
	d = D - 16
	m.G0 = d
	*B(p.Add(c, base.MemoryEA(m, v(u(d)), 14, 1))) = b(C)
	s = 134217728
	if u(l3) < u(s) {
		t = l3
	} else {
		t = s
	}
	j = l1
	l = l2
	n = l3
	o = t
	h = j
	k = l
	g = n
	a = o
	for {
		if g == 0 {
			break
		}
		if u(g) < u(a) {
			break
		}
		f = 0
		for {
			if a<<3 == f {
				break
			}
			w = i(u(f) >> 3)
			E = i(*B(p.Add(c, base.MemoryEA(m, v(u(k+w)), 0, 1))))
			x = 7
			q = f & x
			e = 1
			y = 128
			F = (0 - i(u(E)>>(uint(q^x)%32))&e) & y
			*B(p.Add(c, base.MemoryEA(m, v(u(d)), 15, 1))) = b(F)
			G = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 80, 1))))
			Fn3615(m, d+15, d+14, e, e, l0+128, l0+32, i(u(G)>>(uint(e)%32))&e)
			c = m.M
			z = h + w
			H = i(*B(p.Add(c, v(u(d))+14)))
			I = i(*B(p.Add(c, base.MemoryEA(m, v(u(z)), 0, 1))))
			J = i(u(H&y)>>(uint(q)%32)) | i(-129)>>(uint(q)%32)&I
			*B(p.Add(c, u(z))) = b(J)
			f = f + e
			continue
			break
		}
		r = g - a
		if u(r) < u(a) {
			A = r
		} else {
			A = a
		}
		j = h + a
		l = k + a
		n = r
		o = A
		h = j
		k = l
		g = n
		a = o
		continue
		break
	}
	m.G0 = d + 16
	return 1
}
func Fn8158(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, h, k, l, n, c, o, q, r, s, d, t, w, x, y i
	var z, A, C, D, E, f, F, g, G, H i
	var J, K j
	_, _, _, _, _, _ = h, l, r, w, z, G
	e = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9686648
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if b == 0 {
		goto a
	}
	h = Fn8159(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		d = b
		goto b
	}
	l = Fn9373(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		d = b
		goto b
	}
	c = 0
	*I(p.Add(a, v(u(l0))+64)) = c
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i) i)(m, l0, c, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		d = c
		goto b
	}
a:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 1))))
	if E != 1 {
		goto e
	}
	f = *I(p.Add(a, v(u(l0))+32))
	if f != 0 {
		Fn9016(m, f)
		a = m.M
	}
e:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if F != 1 {
		goto f
	}
	g = *I(p.Add(a, v(u(l0))+56))
	if g != 0 {
		Fn9016(m, g)
		a = m.M
	}
f:
	*I(p.Add(a, u(l0))) = 9686480
	G = Fn8423(m, l0+4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	return l0
b:
	t = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	if d == 0 {
		goto g
	}
	w = Fn9373(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
g:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	y = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	if y == 0 {
		goto h
	}
	m.ExcPending = 1
d:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
h:
	m.G0 = e
	z = Fn9042(m, i(K))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	Fn9043(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn8201(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, k, e, l, n, o, f, q, g, d, r, s, t, w, x i
	var y, z, A, C, D, E, F, G i
	var H j
	_, _, _ = k, D, F
	h = m.G0
	c = h - 16
	m.G0 = c
	k = Fn8422(m, c, l1+28)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 17640472
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640472), 4)))))
	if l == -1 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = c + 4
	*I(p.Add(a, v(u(c))+8)) = c + 12
	Fn7918(m, 17640472, c+8, 3642)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	o = *I(p.Add(a, base.MemoryEA(m, 4, 17640472, 4)))
	f = o + -1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	g = *I(p.Add(a, v(u(e))+8))
	if u((q-g)>>2) <= u(f) {
		goto e
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g+f<<2)), 0, 4)))
	if d != 0 {
		goto f
	}
e:
	Fn8163(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = Fn8423(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	m.G0 = c + 16
	return
a:
	C = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = Fn8423(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
c:
	return
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(w)
	y = *I(p.Add(a, u(d)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	m.T0[z].(func(*base.Module, i, i))(m, l0, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8237(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, d, k, l, n, e, o, f, c, q, r, s, t, w i
	var x, y, z, A, B, C, D, E i
	var F j
	_, _, _ = h, B, D
	g = m.G0
	b = g - 16
	m.G0 = b
	h = Fn8422(m, b, l1+28)
	a = m.M
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 17640480
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640480), 4)))))
	if k == -1 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 4
	*I(p.Add(a, v(u(b))+8)) = b + 12
	Fn7918(m, 17640480, b+8, 3642)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	n = *I(p.Add(a, base.MemoryEA(m, 4, 17640480, 4)))
	e = n + -1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	f = *I(p.Add(a, v(u(d))+8))
	if u((o-f)>>2) <= u(e) {
		goto e
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f+e<<2)), 0, 4)))
	if c != 0 {
		goto f
	}
e:
	Fn8163(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = Fn8423(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	m.G0 = b + 16
	return
a:
	A = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	B = Fn8423(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
c:
	return
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = t
	x = *I(p.Add(a, u(c)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	m.T0[y].(func(*base.Module, i, i))(m, l0, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8741(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, C, g, b, c, d, j, k, l, n, o, e, f, D, E, q i
	var r, F, G, s, t, w, J, K, L, x, y, z, A, N, O i
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if B == 0 {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = 0
	b = C
	c = g
	d = 1
	j = g
c:
	if d&1 != 0 {
		t = b
		goto d
	}
	k = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(l) < u(b+2) {
		goto e
	}
	q = k
	r = b
f:
	F = 8236
	*H(p.Add(a, base.MemoryEA(m, v(u(q+r)), 0, 2))) = h(F)
	G = *I(p.Add(a, v(u(l1))+4))
	s = G + 2
	*I(p.Add(a, v(u(l1))+4)) = s
	t = s
d:
	w = 0
	J = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J+c)), 0, 4)))
	Fn8730(m, K, l1, 18, w)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l1))+4))
	if t != x {
		y = w
		z = x
		goto g
	}
	*I(p.Add(a, v(u(l1))+4)) = b
	y = d
	z = b
g:
	A = j + 1
	N = *I(p.Add(a, v(u(l0))+4))
	if A != N {
		b = z
		c = c + 4
		d = y
		j = A
		goto c
	}
b:
	return
h:
	Fn9185(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = l << 1
	o = b + 994
	if u(o) < u(n) {
		goto i
	}
	e = o
j:
	*I(p.Add(a, v(u(l1))+8)) = e
	f = Fn9061(m, k, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = f
	if f == 0 {
		goto h
	}
	E = *I(p.Add(a, v(u(l1))+4))
	q = f
	r = E
	goto f
i:
	e = n
	goto j
a:
	return
}
func Fn9023(m *base.Module, l0 int32) {
	var a i
	if u(l0) < 17642080 {
		goto a
	}
	if 17642592 <= u(l0) {
		goto a
	}
	Fn9024(m, l0)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	return
a:
	Fn9058(m, l0)
	return
b:
	return
}
func Fn9393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var h u
	a := m.M
	var O, P, Q, R, j, x, d, y, S, z, A, B, b, C, T, D i
	var V, E, k, F, l, e, G, f, H, J, c, K, n, o, g, W i
	var X, Y, q, Z, r, s, aa, ab, ac, ad, L, N, t, w, ae, af i
	var ag i
	_, _ = ac, ag
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 72, 4)))
	if 0 <= O {
		goto f
	}
	l = 1
g:
	e = l2 * l1
	G = *I(p.Add(a, v(u(l3))+68))
	*I(p.Add(a, v(u(l3))+68)) = G + -1 | G
	f = *I(p.Add(a, v(u(l3))+4))
	H = *I(p.Add(a, v(u(l3))+8))
	if f != H {
		goto h
	}
	K = l0
	n = e
i:
	if n == 0 {
		goto a
	}
	o = K
	g = n
j:
	W = Fn9378(m, l3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W != 0 {
		goto k
	}
	Y = *I(p.Add(a, v(u(l3))+28))
	q = m.T0[Y].(func(*base.Module, i, i, i) i)(m, l3, o, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if q != 0 {
		goto l
	}
k:
	if l != 0 {
		goto c
	}
	r = l3 + 72
m:
	h++
	if h&16383 == 0 {
		base.SpinRelax()
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aa = 0
	ab = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4))), base.Ui32(s), base.Ui32(aa)))
	if s != ab {
		goto m
	}
	if s&1073741824 == 0 {
		goto c
	}
	ac = Fn9368(m, r, 1)
	a = m.M
c:
	ad = base.I32_div_u_s(e-g, l1)
	return ad
f:
	P = *I(p.Add(a, v(u(l3))+72))
	Q = m.G1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+376)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 20, 4)))
	if P&-1073741825 != j {
		goto n
	}
	F = 0
o:
	l = base.B2i32(F == 0)
	goto g
n:
	x = 1
	d = l3 + 72
	y = 0
	S = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(y), base.Ui32(j)))
	if S == y {
		k = x
		goto d
	}
	z = 0
	A = j | 1073741824
	B = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(z), base.Ui32(A)))
	if B == z {
		k = x
		goto d
	}
	b = B
p:
	if b&1073741824 == 0 {
		goto q
	}
	D = b
r:
	Fn9503(m, d, 0, D, 1)
	a = m.M
s:
	V = 0
	E = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(V), base.Ui32(A)))
	if E != 0 {
		b = E
		goto p
	}
	k = 1
d:
	F = k
	goto o
q:
	C = b | 1073741824
	T = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(b), base.Ui32(C)))
	if T != b {
		goto s
	}
	D = C
	goto r
h:
	J = H - f
	if u(J) < u(e) {
		goto t
	}
	c = e
u:
	if c == 0 {
		goto v
	}
	base.MemoryCopy(m, l0, f, c)
v:
	*I(p.Add(a, v(u(l3))+4)) = f + c
	K = l0 + c
	n = e - c
	goto i
t:
	c = J
	goto u
a:
	if l1 != 0 {
		goto w
	}
	N = 0
x:
	if l != 0 {
		goto e
	}
	t = l3 + 72
y:
	h++
	if h&16383 == 0 {
		base.SpinRelax()
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ae = 0
	af = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, t, i(0), 4))), base.Ui32(w), base.Ui32(ae)))
	if w != af {
		goto y
	}
	if w&1073741824 == 0 {
		goto e
	}
	ag = Fn9368(m, t, 1)
	a = m.M
e:
	return N
l:
	L = g - q
	if L != 0 {
		o = o + q
		g = L
		goto j
	}
	goto a
b:
	return 0
w:
	N = l2
	goto x
}
func Fn9838(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, e, q, r, s, f, t, g, w, x, y, z, A, C, D, h i
	var E, F, G, H, J, K, L, N, O, P, Q, R, k, l, S, T i
	var U, c i
	var d, n j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 132, 4)))
	d = m.T0[r].(func(*base.Module, i) j)(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	f = 0
	t = m.G1
	g = t + 384
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8964, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 72, 4)))
	if y == 3 {
		c = f
		goto a
	}
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 106, 1))))
	if C != 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 132, 4)))
	n = m.T0[F].(func(*base.Module, i) j)(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *I(p.Add(a, u(g)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8964, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 72, 4)))
	if K == 3 {
		c = f
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+4))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 106, 1))))
	if O != 0 {
		goto c
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if P != 1 {
		goto d
	}
	Q = *I(p.Add(a, v(u(l0))+16))
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 106, 1))) = b(R)
d:
	k = -1
	if d < 0 {
		c = k
		goto a
	}
	if v(d) < v(n) {
		c = k
		goto a
	}
	return base.B2i32(d != n)
b:
	return 0
a:
	return c
c:
	l = -1
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if S != 1 {
		c = l
		goto a
	}
	T = *I(p.Add(a, v(u(l0))+16))
	U = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 106, 1))) = b(U)
	c = l
	goto a
}
func Fn11603(m *base.Module, l0 int32) int64 {
	a := m.M
	var e, h, c, k, f, l, n, o, q, g, r, s, t, w, d, x i
	var y, z, A, C i
	var D, E j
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
		E = *J(p.Add(a, v(u(c))+40))
		m.G0 = c + 96
		return E
	}
a:
	return 0
}
func Fn11642(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, b, f, g, h, k, l, d, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _ = q, t
	e = m.G0
	c = e - 16
	m.G0 = c
	b = Fn9646(m, c+4, 404805)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 664, 4)))
	k = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = Fn52206(m, 20, 16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	q = Fn9646(m, d+8, k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
d:
	t = Fn28845(m, l1, b, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < B {
		goto f
	}
	C = *I(p.Add(a, u(b)))
	D = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, C, D&2147483647)
	a = m.M
f:
	m.G0 = c + 16
	return
b:
	return
a:
	x = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < y {
		goto g
	}
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto b
c:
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
e:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto a
}
func Fn12003(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, k, l, n, o, q, c, e, f, r, s, t, w, x, y i
	var z, A, g, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S, T j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 103, 1))))
	if h != 0 {
		c = d
		goto c
	}
	k = *I(p.Add(a, u(d)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i) i)(m, d, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	q = *I(p.Add(a, u(l2)))
	c = q
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	if f == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, c, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto b
	}
e:
	z = i(*B(p.Add(a, v(u(l0))+105)))
	if z != 0 {
		g = 1
		goto f
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 105, 1))))
	g = A
f:
	C = g & 1
	*B(p.Add(a, v(u(l0))+105)) = b(C)
	D = *I(p.Add(a, u(c)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 188, 4)))
	Q = m.T0[E].(func(*base.Module, i) j)(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	*J(p.Add(a, v(u(l0))+144)) = Q | R
	G = i(*B(p.Add(a, v(u(l0))+132)))
	if G != 1 {
		goto g
	}
	H = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 192, 4)))
	S = m.T0[K].(func(*base.Module, i) j)(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	*J(p.Add(a, v(u(l0))+152)) = S | T
g:
	N = i(*B(p.Add(a, v(u(l0))+111)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 111, 1))))
	P = N | O
	*B(p.Add(a, v(u(l0))+111)) = b(P)
	return 0
b:
	return 1
a:
	return 0
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 532, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+136)) = x
	goto e
}
func Fn12108(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, y, c, z, h, A, C, d, D, E, F, k, G, H, l, e i
	var K, n, o, L, q, r, N, s, O, P, f, Q, R, t, w, x i
	var S j
	g = 0
	y = m.G0
	c = y - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = g
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(g)
	*J(p.Add(a, v(u(c))+8)) = 1
	*I(p.Add(a, v(u(c))+24)) = c + 28
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 152, 4)))
	d = m.T0[C].(func(*base.Module, i, i) i)(m, h, c+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+116))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(k)
	if k != 0 {
		x = g
		goto b
	}
	if l1 == d {
		goto c
	}
	S = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = S
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = G
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(H)
	l = 20
	e = l
d:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4))) = K
	n = e + 4
	if n != 56 {
		e = n
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = l1 + l
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	L = *I(p.Add(a, u(l1)))
	q = 8
	r = 9
	N = base.I32_div_s(L+q, r)
	s = 2
	O = *I(p.Add(a, v(u(l1))+4))
	P = base.I32_div_s(O+q, r)
	f = o
e:
	if u(o+N<<(uint(s)%32)+P<<(uint(s)%32)) <= u(f) {
		goto f
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if Q == 0 {
		f = f + 4
		goto e
	}
	R = i(*B(p.Add(a, v(u(l1))+12)))
	t = l1 + 12
	w = R ^ 1
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(w)
	x = l1
b:
	m.G0 = c + 64
	return x
a:
	return 0
f:
	t = l1 + 12
	w = 0
	goto g
}
func Fn13055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, j, k, l, c, e, z, A, n, o, q, d, f, g, C i
	var D, E, r, F, G, s, t, h, w, H, x i
	y = m.G0
	b = y - 16
	m.G0 = b
	if l2 != 0 {
		goto e
	}
	j = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = j
	if l1 != 0 {
		goto f
	}
	k = j
g:
	*I(p.Add(a, u(l0))) = k
a:
	m.G0 = b + 16
	return
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 36, 4)))
	if l == 0 {
		o = l1
		q = l2
		goto b
	}
	c = l1
	e = l2
h:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+1+z)), 0, 1))))
	if A&23 != 0 {
		o = c
		q = e
		goto b
	}
	n = e + -1
	if n != 0 {
		c = c + 1
		e = n
		goto h
	}
	d = 0
	f = l1 + l2
i:
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	if l3 == g {
		goto c
	}
	C = *I(p.Add(a, v(u(l3))+16))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	E = Fn9471(m, C, D)
	a = m.M
	if E == 0 {
		goto c
	}
	r = Fn28308(m, f, d, l3, 256, g, b+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = r
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if r != 0 {
		goto j
	}
	s = 0
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = s
	goto a
f:
	k = 9359917
	goto g
b:
	d = q
	f = o
	goto i
c:
	t = 256
	if u(d) < u(t) {
		goto l
	}
	h = t
m:
	w = Fn28306(m, f, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = w
	if w != 0 {
		goto n
	}
	x = 0
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = x
	goto a
d:
	return
j:
	s = G
	goto k
l:
	h = d
	goto m
n:
	x = h
	goto o
}
func Fn13131(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, q, r, g, f, c, s, k, d, t, w, l, x, y, z, A i
	var n, C i
	var o, D j
	e = 0
	q = m.G0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	c = Fn12990(m, l0)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = 0
	*I(p.Add(a, v(u(c))+140)) = f
	*I(p.Add(a, v(u(c))+136)) = g
	*I(p.Add(a, v(u(c))+132)) = e
	*I(p.Add(a, v(u(c))+128)) = e
	*B(p.Add(a, v(u(c))+124)) = b(e)
	*I(p.Add(a, v(u(c))+120)) = f
	*I(p.Add(a, v(u(c))+116)) = g
	*I(p.Add(a, v(u(c))+112)) = e
	*I(p.Add(a, u(c))) = 9927408
	if f == e {
		k = e
	} else {
		s = Fn9478(m, f)
		a = m.M
		k = s
	}
	*I(p.Add(a, v(u(c))+60)) = k
	*I(p.Add(a, v(u(c))+56)) = f
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = o
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 4))) = d
	*I(p.Add(a, u(c))) = 9921212
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 2))) = h(d)
	*I(p.Add(a, v(u(c))+204)) = d
	*B(p.Add(a, v(u(c))+200)) = b(d)
	*I(p.Add(a, v(u(c))+196)) = d
	t = 65535
	*H(p.Add(a, v(u(c))+192)) = h(t)
	*I(p.Add(a, v(u(c))+188)) = d
	*B(p.Add(a, v(u(c))+184)) = b(d)
	*I(p.Add(a, v(u(c))+180)) = d
	*J(p.Add(a, v(u(c))+172)) = -1
	w = *I(p.Add(a, v(u(l1))+24))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 220, 4)))
	if l == d {
	} else {
		x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 168, 4)))
		*I(p.Add(a, v(u(c))+128)) = x + 256
	}
	Fn13124(m, c, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		z = i(m.ExcTag)
		D = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = q
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9948048
		A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
		if A != 1 {
		} else {
			n = 0
			*I(p.Add(a, v(u(c))+36)) = n
			*B(p.Add(a, v(u(c))+40)) = b(n)
			C = *I(p.Add(a, v(u(c))+24))
			Fn9058(m, C)
			a = m.M
			*J(p.Add(a, v(u(c))+24)) = 0
		}
		{
			m.ExcTag = u(z)
			m.ExcVals[0] = v(D)
			m.ExcPending = 1
		}
		return 0
	}
	return c
}
func Fn13374(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, j, c, k, l, n, o, q, r, s, t, d, w, x i
	var y, z, e, A, C, D, E, f, F, G, H, J, K, L, N, O i
	var P, Q i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if g == 0 {
		goto b
	}
	h = i(*B(p.Add(a, v(u(l0))+103)))
	if h&1 == 0 {
		goto b
	}
	b = *I(p.Add(a, v(u(l0))+156))
	j = *I(p.Add(a, v(u(l0))+152))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	n = *I(p.Add(a, u(b)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 256, 4)))
	m.T0[o].(func(*base.Module, i, i))(m, b, k-l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+156))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 68, 4)))
	*I(p.Add(a, v(u(l0))+216)) = t
	d = *I(p.Add(a, v(u(l0))+212))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 280, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+156))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 168, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 252 {
		goto c
	}
	f = *I(p.Add(a, v(u(l0))+156))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 168, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 255 {
		goto d
	}
c:
	K = m.G1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+384)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 1024, 4)))
	O = *I(p.Add(a, v(u(l0))+156))
	Fn13372(m, N, y, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	Q = *I(p.Add(a, v(u(l0))+156))
	*I(p.Add(a, v(u(l0))+160)) = Q
b:
	return
a:
	return
}
func Fn13800(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, h, j, c, k, d, l, n, o, b, q, r, s, t, w i
	var x, e, y, z, A, C i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 168, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 6 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 7786
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l1
	*I(p.Add(a, v(u(l0))+28)) = l2
	c = Fn13802(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = c
	d = *I(p.Add(a, v(u(l0))+28))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if l != 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1688, 1))))
	if o != 1 {
		goto c
	}
b:
	b = *I(p.Add(a, v(u(l0))+32))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if q != 0 {
		goto d
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 1))))
	if r != 1 {
		goto e
	}
d:
	*I(p.Add(a, v(u(l0))+20)) = 7787
	return
a:
	return
c:
	A = *I(p.Add(a, v(u(l0))+32))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	if C == 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+20)) = 7791
	return
e:
	s = *I(p.Add(a, u(b)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 168, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 7 {
		*I(p.Add(a, v(u(l0))+20)) = 7788
		return
	}
	e = *I(p.Add(a, v(u(l0))+32))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 168, 4)))
	if e == z {
		*I(p.Add(a, v(u(l0))+20)) = 7789
		return
	}
	*I(p.Add(a, v(u(l0))+20)) = 7790
	return
f:
	*I(p.Add(a, v(u(l0))+20)) = c
	return
}
func Fn13863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, e, f, g, h, j, c, k, d, l, n, o, q, r, s, t i
	var w, x, y, z, A, C, D, E, F, G, H, J, K, L, N, O i
	var P, Q i
	_, _, _, _, _, _, _ = h, o, s, z, D, J, P
	if l4 != 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	Fn26873(m, l1, l2, e, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return
b:
	h = Fn9813(m, l2, 40)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if c == 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 56, 4)))
	l = Fn9478(m, d)
	a = m.M
	Fn26873(m, l1, l2, d, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn9813(m, l2, 32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	r = *I(p.Add(a, v(u(l0))+4))
	if r == 0 {
		goto d
	}
	s = Fn28764(m, l2, 1529334, 13)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	Fn22032(m, l1, l2, x, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn9813(m, l2, 32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	C = *I(p.Add(a, v(u(l0))+8))
	if C == 0 {
		goto e
	}
	D = Fn28764(m, l2, 1529324, 9)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	Fn22032(m, l1, l2, G, l3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = Fn9813(m, l2, 32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	L = *I(p.Add(a, v(u(l0))+16))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 36, 1))))
	if N != 0 {
		goto f
	}
	Fn13862(m, l0, l1, l2, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	P = Fn28764(m, l2, 1554748, 2)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		return
	}
a:
	return
}
func Fn14362(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, e, o, q, r, s, t, w, x, y, z, A i
	var C, c, f, D, E, F, G, d, g, H, K, L, N i
	_, _, _, _, _, _, _ = h, k, w, y, A, F, L
	h = Fn18643(m, l0+2056)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn18643(m, l0+1496)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1472, 1))))
	if n != 1 {
		goto b
	}
	e = 0
	*I(p.Add(a, v(u(l0))+1468)) = e
	*B(p.Add(a, v(u(l0))+1472)) = b(e)
	o = *I(p.Add(a, v(u(l0))+1456))
	Fn9058(m, o)
	a = m.M
	*J(p.Add(a, v(u(l0))+1456)) = 0
b:
	q = *I(p.Add(a, v(u(l0))+1416))
	if q == 0 {
		goto c
	}
	Fn14374(m, l0+1408, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	s = *I(p.Add(a, v(u(l0))+1244))
	if -1 < s {
		goto d
	}
	t = *I(p.Add(a, v(u(l0))+1248))
	Fn9058(m, t)
	a = m.M
d:
	w = Fn18653(m, l0+752)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn13942(m, l0+392)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn13942(m, l0+40)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+28))
	f = 0
	*I(p.Add(a, v(u(l0))+28)) = f
	if c == f {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	d = *I(p.Add(a, v(u(l0))+24))
	g = 0
	*I(p.Add(a, v(u(l0))+24)) = g
	if d == g {
		goto f
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
f:
	return l0
a:
	return 0
}
func Fn14606(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, k, D, l, f, c, E, F, G, H, n, J, K, o, q, L i
	var r, g, h, N, O, P, s, d, Q, R, j, S, t, w, T, U i
	var V, W, x, X, Y, y, z, A, Z, aa, ab, ac, ad, C, ae, af i
	var ag i
	_ = F
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = e
	k = *I(p.Add(a, v(u(l0))+24))
	if k == e {
		A = e
		goto d
	}
	D = *I(p.Add(a, v(u(l0))+20))
	l = k << 2
	f = D
e:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	F = Fn13846(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(c))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 284, 4)))
	if n == 0 {
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 168, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 76, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if q == r {
		goto b
	}
	g = q
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 196, 4)))
	if N != 0 {
		goto c
	}
	O = *I(p.Add(a, v(u(h))+188))
	if O != n {
		goto c
	}
	P = 0
	*B(p.Add(a, v(u(h))+172)) = b(P)
g:
	d = *I(p.Add(a, v(u(c))+4))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 476, 4)))
	j = m.T0[R].(func(*base.Module, i, i) i)(m, d, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 260, 4))) = t
	if j != 0 {
		goto h
	}
	w = 2
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4))) = w
	if j != 0 {
		goto j
	}
	T = i(*B(p.Add(a, v(u(l0))+37)))
	if T != 0 {
		goto k
	}
	U = *I(p.Add(a, v(u(l0))+40))
	x = U
l:
	X = *I(p.Add(a, v(u(c))+4))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 280, 4)))
	y = Y + x
	*I(p.Add(a, v(u(l0))+40)) = y
	z = l + -4
	if z != 0 {
		l = z
		f = f + 4
		goto e
	}
	A = y
d:
	Z = *I(p.Add(a, v(u(l0))+32))
	if Z != 0 {
		goto m
	}
	aa = *I(p.Add(a, v(u(l0))+4))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	ac = Fn11118(m, ab, A)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = ac
m:
	return 0
j:
	C = *I(p.Add(a, v(u(c))+4))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 48, 4)))
	m.T0[af].(func(*base.Module, i, i, i))(m, C, j, 0)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		return 1
	}
a:
	return 0
b:
	goto g
c:
	s = *I(p.Add(a, u(g)))
	if s != r {
		g = s
		goto f
	}
	goto b
h:
	w = t
	goto i
k:
	V = *I(p.Add(a, v(u(l0))+40))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1688, 1))))
	x = V + W
	goto l
}
func Fn14612(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, k, F, l, f, c, G, H, J, K, n, L, N, o, q, O i
	var r, g, h, P, Q, R, s, d, S, T, j, U, t, w, V, W i
	var X, Y, x, Z, aa, y, z, A, C, D, ab, E, ac, ad, ae i
	_ = H
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = e
	k = *I(p.Add(a, v(u(l0))+20))
	if k == e {
		A = e
		goto d
	}
	F = *I(p.Add(a, v(u(l0))+16))
	l = k << 2
	f = F
e:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	H = Fn13846(m, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *I(p.Add(a, v(u(c))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 284, 4)))
	if n == 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 168, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 76, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if q == r {
		goto a
	}
	g = q
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 196, 4)))
	if P != 0 {
		goto c
	}
	Q = *I(p.Add(a, v(u(h))+188))
	if Q != n {
		goto c
	}
	R = 0
	*B(p.Add(a, v(u(h))+172)) = b(R)
g:
	d = *I(p.Add(a, v(u(c))+4))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 476, 4)))
	j = m.T0[T].(func(*base.Module, i, i) i)(m, d, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 260, 4))) = t
	if j != 0 {
		goto h
	}
	w = 2
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4))) = w
	if j != 0 {
		goto j
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 45, 1))))
	if V != 0 {
		goto k
	}
	W = *I(p.Add(a, v(u(l0))+28))
	x = W
l:
	Z = *I(p.Add(a, v(u(c))+4))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 280, 4)))
	y = aa + x
	*I(p.Add(a, v(u(l0))+28)) = y
	z = l + -4
	if z != 0 {
		l = z
		f = f + 4
		goto e
	}
	A = y
d:
	C = *I(p.Add(a, v(u(l0))+8))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = D
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = D + A*ab
	return 0
j:
	E = *I(p.Add(a, v(u(c))+4))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 48, 4)))
	m.T0[ad].(func(*base.Module, i, i, i))(m, E, j, 0)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		return 1
	}
b:
	return 0
a:
	goto g
c:
	s = *I(p.Add(a, u(g)))
	if s != r {
		g = s
		goto f
	}
	goto a
h:
	w = t
	goto i
k:
	X = *I(p.Add(a, v(u(l0))+28))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1688, 1))))
	x = X + Y
	goto l
}
func Fn15042(m *base.Module, l0 int32) {
	a := m.M
	var j, e, f, d, k, l, n, o, q, b, r, c, s, g, t, w i
	var x, h, y i
	j = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = j
	e = *I(p.Add(a, v(u(l0))+16))
	f = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+16)) = f
	*I(p.Add(a, v(u(l0))+8)) = e
	d = l0 + 16
	if f == j {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = d
	}
	if e == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = l0 + 8
	}
	k = 0
	l = 1
	for {
		n = l0 + k<<3
		o = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = o
		q = *I(p.Add(a, u(n)))
		if q == o {
		} else {
			b = q
			for {
				r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
				c = *I(p.Add(a, v(u(b))+4))
				if c == 0 {
				} else {
					*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = r
				}
				*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = c
				s = b + 4
				g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = g
				if g == 0 {
				} else {
					*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = s
				}
				*I(p.Add(a, v(u(b))+8)) = d
				*I(p.Add(a, u(d))) = b
				if c != 0 {
					b = c
					continue
				}
				break
				break
			}
		}
		t = 1
		if l&t != 0 {
			k = t
			l = 0
			continue
		}
		break
		break
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if w == 0 {
	} else {
		x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
		if x == 0 {
		} else {
			h = x
			for {
				*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = 2
				y = *I(p.Add(a, u(h)))
				if y != 0 {
					h = y
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn15245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, c, s, t, w, d, E, F, G, J, K, L, N, O, n, P i
	var Q, R, o, f, q, e, r, T, g, U, k, V, x, W, y, z i
	var X, l, A, C, Y, Z i
	var aa j
	_ = V
	D = m.G0
	c = D - 144
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	t = *I(p.Add(a, v(u(l0))+1072))
	if t != 0 {
		goto c
	}
	w = 9359917
d:
	d = Fn9646(m, c+16, w)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l1&233258047 == 0 {
		goto e
	}
	F = Fn15645(m, s, l1, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto f
	}
	if F != l1 {
		n = 0
		goto g
	}
e:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 824, 4)))
	n = base.B2i32(O&l1 != 0)
g:
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < P {
		goto h
	}
	Q = *I(p.Add(a, u(d)))
	R = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, Q, R&2147483647)
	a = m.M
h:
	if n != 0 {
		goto i
	}
	o = c + 16
	if l1 == 0 {
		C = o
		goto j
	}
	f = l1
	q = 0
	e = o
k:
	if f&1 == 0 {
		l = e
		goto b
	}
	r = 0
	T = *I(p.Add(a, base.MemoryEA(m, 0, 17823956, 4)))
	g = T + q
	U = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(g+11)), 0, 1))))
	V = base.B2i32(k < r)
	if k < r {
		goto l
	}
	x = k
m:
	if 127 <= u(e-o+x) {
		l = e
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if k < r {
		goto n
	}
	y = g
o:
	z = Fn9465(m, e, y)
	a = m.M
	X = 8236
	*H(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 2))) = h(X)
	l = z + 2
b:
	A = 1
	if u(A) < u(f) {
		f = i(u(f) >> (uint(A) % 32))
		q = q + 12
		e = l
		goto k
	}
	C = l + -2
j:
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(Y)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = c + 16
	Fn52178(m, 1227, 0, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
i:
	m.G0 = c + 144
	return n ^ 1
c:
	w = t
	goto d
a:
	return 0
f:
	J = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < K {
		goto p
	}
	L = *I(p.Add(a, u(d)))
	N = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(J)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto a
l:
	x = U
	goto m
n:
	y = W
	goto o
}
func Fn15515(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, r, c, s, d, t, g, w, h, x, y, z, k, A, e, C i
	var l, D, n, E, F, G, H, K, L, o, N, O, q, P i
	var Q j
	_, _, _, _ = t, y, C, G
	f = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(f)
	*I(p.Add(a, v(u(c))+24)) = f
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	t = base.B2i32(d < 0)
	if d < 0 {
		goto b
	}
	g = l1
c:
	w = *I(p.Add(a, v(u(l1))+4))
	if d < 0 {
		goto d
	}
	h = d
e:
	Fn26874(m, c+12, g, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9813(m, c+12, 64)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 12
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	C = base.B2i32(e < 0)
	if e < 0 {
		goto f
	}
	l = l1 + k
g:
	D = *I(p.Add(a, v(u(l1))+16))
	if e < 0 {
		goto h
	}
	n = e
i:
	Fn26874(m, c+k, l, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(c))+12))
	G = Fn9646(m, l0, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	O = i(*B(p.Add(a, v(u(c))+28)))
	if O != 1 {
		goto j
	}
	q = 0
	*I(p.Add(a, v(u(c))+24)) = q
	*B(p.Add(a, v(u(c))+28)) = b(q)
	P = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, P)
	a = m.M
j:
	m.G0 = c + 32
	return
a:
	K = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if L != 1 {
		goto k
	}
	o = 0
	*I(p.Add(a, v(u(c))+24)) = o
	*B(p.Add(a, v(u(c))+28)) = b(o)
	N = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, N)
	a = m.M
k:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	return
b:
	g = s
	goto c
d:
	h = w
	goto e
f:
	l = A
	goto g
h:
	n = D
	goto i
}
func Fn16043(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var f, g j
	var l, n, o, q, h, k, b, c, d, e i
	switch l1 + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = 0
	goto a
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 4))) = c
	e = b
	goto c
d:
	b = 52
	c = k
	d = 48
	goto b
f:
	if base.I32_wrap_i64(l2)&1 == 0 {
		goto g
	}
	e = 60
	goto c
e:
	if base.I32_wrap_i64(l2)&1 != 0 {
		e = 48
		goto c
	}
	f = l2 + -2
	if 4 < v(f) {
		goto a
	}
	switch base.I32_wrap_i64(f) {
	default:
	case 1, 3:
		goto a
	case 2:
		goto h
	case 4:
		goto i
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	k = l
	goto d
i:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = n
	b = 56
	c = l0 + 36
	d = 52
	goto b
h:
	k = l0 + 36
	goto d
g:
	g = l2 + -2
	if 4 < v(g) {
		goto a
	}
	switch base.I32_wrap_i64(g) {
	default:
	case 1, 3:
		goto a
	case 2:
		goto j
	case 4:
		goto k
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	h = o
l:
	b = 64
	c = h
	d = 60
	goto b
k:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = q
	b = 68
	c = l0 + 36
	d = 64
	goto b
j:
	h = l0 + 36
	goto l
}
func Fn16178(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, j, b, k, l, n, o, q, r, s, e, t, w, x, y, z i
	var A, f, C, D, E, F, g, G, H, h, J, K, L, N, O, P i
	var c i
	_ = N
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if k&64 == d {
		c = d
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+12))
	switch l {
	case 0:
		goto c
	case 1:
		goto d
	default:
		c = d
	}
a:
	m.G0 = b + 16
	return c
c:
	q = *I(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 364, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 188, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if u(s) <= u(x) {
		goto e
	}
	z = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 48, 4)))
	f = *I(p.Add(a, v(u(l0))+44))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 188, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(A+E<<2)), 0, 4)))
	G = *I(p.Add(a, v(u(l0))+24))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 35, 1))))
	if H != 0 {
		goto f
	}
	h = 862720
g:
	J = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i, i) i)(m, g, h, 1, J)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	c = 0
	goto a
d:
	n = *I(p.Add(a, v(u(l0))+24))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 34, 1))))
	if o != 1 {
		c = d
		goto a
	}
	goto c
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 228279
	*I(p.Add(a, u(b))) = 481920
	Fn52178(m, 1054, 0, b)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		c = 1
		goto a
	}
b:
	return 0
f:
	h = 758812
	goto g
}
func Fn16231(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, P, x, b, y, Q, g, R, z, A, c, e, T, k, h, B i
	var U, l, n, V, o, C, W, D, X, E, Y, F, G, f, j, H i
	var Z, q, r, aa, s, J, ab, K, ac, L, ad, N, O, t, w i
	d = Fn12247(m, l1, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	x = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if b == x {
		goto a
	}
	y = base.I32_popcnt(b)
	if 1 < u(y) {
		goto f
	}
	g = (b + -1) & d
b:
	R = *I(p.Add(a, u(l1)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(R+g<<2)), 0, 4)))
	if z == 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if A == 0 {
		goto a
	}
	c = A
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if e == d {
		goto h
	}
	if 1 < u(y) {
		goto i
	}
	k = e & (b + -1)
c:
	if k != g {
		goto a
	}
j:
	O = *I(p.Add(a, u(c)))
	if O != 0 {
		c = O
		goto g
	}
a:
	t = x
	w = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = t
	*I(p.Add(a, u(l0))) = w
	return
e:
	return
f:
	if u(d) < u(b) {
		g = d
		goto b
	}
	Q = base.I32_rem_u_s(d, b)
	g = Q
	goto b
h:
	h = c + 8
	B = 0
	U = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if l < B {
		goto k
	}
	n = l
l:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if o < 0 {
		goto m
	}
	C = o
n:
	if n != C {
		F = B
		goto o
	}
	W = *I(p.Add(a, u(h)))
	if l < 0 {
		goto p
	}
	D = h
q:
	X = *I(p.Add(a, u(l2)))
	if o < 0 {
		goto r
	}
	E = l2
s:
	Y = Fn9463(m, D, E, n)
	a = m.M
	F = base.B2i32(Y == 0)
o:
	if F == 0 {
		goto j
	}
	G = c
t:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if f == 0 {
		t = f
		w = c
		goto d
	}
	j = f + 8
	H = 0
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	if q < H {
		goto u
	}
	r = q
v:
	aa = *I(p.Add(a, v(u(l2))+4))
	s = i(*S(p.Add(a, v(u(l2))+11)))
	if s < 0 {
		goto w
	}
	J = s
x:
	if r != J {
		N = H
		goto y
	}
	ab = *I(p.Add(a, u(j)))
	if q < 0 {
		goto z
	}
	K = j
A:
	ac = *I(p.Add(a, u(l2)))
	if s < 0 {
		goto B
	}
	L = l2
C:
	ad = Fn9463(m, K, L, r)
	a = m.M
	N = base.B2i32(ad == 0)
y:
	if N != 0 {
		G = f
		goto t
	}
	t = f
	w = c
	goto d
i:
	if u(e) < u(b) {
		k = e
		goto c
	}
	T = base.I32_rem_u_s(e, b)
	k = T
	goto c
k:
	n = U
	goto l
m:
	C = V
	goto n
p:
	D = W
	goto q
r:
	E = X
	goto s
u:
	r = Z
	goto v
w:
	J = aa
	goto x
z:
	K = ab
	goto A
B:
	L = ac
	goto C
}
func Fn16243(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, c, J, g, K, L, k, s, l, N, O, P, t, Q, d, R i
	var T, V, W, w, h, e, x, y, n, z, X, o, A, Y, C, j i
	var f, D, E, q, F, Z, r, G, aa i
	_ = K
	H = m.G0
	c = H - 16
	m.G0 = c
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if J != 1 {
		goto a
	}
	g = 0
	K = 17822456
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(17822456), 4)))))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(17822456), 4))), u(g))
	Fn9058(m, L)
	a = m.M
	*B(p.Add(a, v(u(l0))+48)) = b(g)
a:
	k = *I(p.Add(a, v(u(l0))+36))
	s = *I(p.Add(a, v(u(l0))+40))
	if k == s {
		d = k
		goto b
	}
	l = k
c:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn26325(m, 0, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	t = l + 4
	if t != s {
		l = t
		goto c
	}
	Q = *I(p.Add(a, v(u(l0))+36))
	d = Q
b:
	*I(p.Add(a, v(u(l0))+40)) = d
	if d == 0 {
		goto e
	}
	R = *I(p.Add(a, v(u(l0))+44))
	Fn9018(m, d, R-d)
	a = m.M
e:
	T = i(*S(p.Add(a, v(u(l0))+35)))
	if -1 < T {
		goto f
	}
	V = *I(p.Add(a, v(u(l0))+24))
	W = *I(p.Add(a, v(u(l0))+32))
	Fn9018(m, V, W&2147483647)
	a = m.M
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l0 + 12
	w = c + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if e == 0 {
		goto g
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if e == x {
		o = e
		A = h
		goto h
	}
	y = x
i:
	n = y + -24
	Fn16156(m, n)
	a = m.M
	if n != e {
		y = n
		goto i
	}
	z = *I(p.Add(a, u(w)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	o = X
	A = z
h:
	*I(p.Add(a, v(u(h))+4)) = e
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	Fn9018(m, o, Y-o)
	a = m.M
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
	C = c + 12
	j = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if f == 0 {
		goto j
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if f == D {
		r = f
		G = j
		goto k
	}
	E = D
l:
	q = E + -24
	Fn16156(m, q)
	a = m.M
	if q != f {
		E = q
		goto l
	}
	F = *I(p.Add(a, u(C)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	r = Z
	G = F
k:
	*I(p.Add(a, v(u(j))+4)) = f
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	Fn9018(m, r, aa-r)
	a = m.M
j:
	m.G0 = c + 16
	return l0
d:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	return 0
}
func Fn16857(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, q, r, s, t, w, x, g, c, h, y, j, d, z, A i
	var C, D, E, F, G, e, k, H, J, K, L, l, N, O, P, Q i
	var R, S, T, U, f i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if n == 0 {
		goto c
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 1))))
	if o != 0 {
		goto c
	}
	q = Fn13831(m, l1, l0, l0+164)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	s = 1
	*B(p.Add(a, v(u(l0))+168)) = b(s)
c:
	t = Fn16660(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+128))
	if x == 0 {
		goto e
	}
	g = 0
	c = g
	h = g
f:
	y = *I(p.Add(a, v(u(l0))+116))
	j = y + c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 103, 1))))
	if z != 0 {
		e = d
		goto g
	}
	A = *I(p.Add(a, u(d)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	D = m.T0[C].(func(*base.Module, i, i, i) i)(m, d, l1, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(l0))+116))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+c)), 0, 4)))
	e = G
g:
	k = 1
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 544, 4)))
	K = m.T0[J].(func(*base.Module, i, i) i)(m, e, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		f = k
		goto d
	}
	l = h + 1
	N = *I(p.Add(a, v(u(l0))+128))
	if u(l) < u(N) {
		c = c + 4
		h = l
		goto f
	}
e:
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 660, 4)))
	Q = m.T0[P].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
	S = Fn16661(m, l0, l1, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		f = 1
		goto d
	}
	U = 1
	*B(p.Add(a, v(u(l0))+103)) = b(U)
	f = 0
d:
	return f
b:
	return 1
a:
	return 0
}
func Fn16960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, q, r, c, f, d, e, g, s, t, w, k i
	var l, n j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	c = Fn12992(m, l0, l2)
	a = m.M
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = l
	f = 1
	*I(p.Add(a, v(u(c))+136)) = f
	*B(p.Add(a, v(u(c))+132)) = b(f)
	*I(p.Add(a, v(u(c))+128)) = 2
	d = 0
	*I(p.Add(a, v(u(c))+112)) = d
	*I(p.Add(a, v(u(c))+124)) = q
	*I(p.Add(a, v(u(c))+120)) = o
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 210, 1))) = b(d)
	*H(p.Add(a, v(u(c))+208)) = h(d)
	*B(p.Add(a, v(u(c))+198)) = b(f)
	*I(p.Add(a, v(u(c))+180)) = d
	*B(p.Add(a, v(u(c))+170)) = b(d)
	*H(p.Add(a, v(u(c))+168)) = h(d)
	*I(p.Add(a, v(u(c))+164)) = r
	*I(p.Add(a, v(u(c))+160)) = d
	*I(p.Add(a, u(c))) = 9978124
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4))) = l1
	e = 0
	*B(p.Add(a, v(u(c))+248)) = b(e)
	*I(p.Add(a, v(u(c))+244)) = e
	g = 15060140
	*I(p.Add(a, v(u(c))+240)) = g
	n = 0
	*J(p.Add(a, v(u(c))+232)) = n
	*B(p.Add(a, v(u(c))+228)) = b(e)
	*I(p.Add(a, v(u(c))+224)) = e
	*I(p.Add(a, v(u(c))+220)) = g
	*J(p.Add(a, v(u(c))+212)) = n
	*I(p.Add(a, u(c))) = 9985016
	s = 245
	*B(p.Add(a, v(u(c))+98)) = b(s)
	*I(p.Add(a, v(u(c))+48)) = 2
	*I(p.Add(a, v(u(c))+44)) = 16044356
	t = 31
	*B(p.Add(a, v(u(c))+104)) = b(t)
	*I(p.Add(a, v(u(c))+80)) = -1
	w = *I(p.Add(a, base.MemoryEA(m, 12, 16044356, 4)))
	if w&4096 != 0 {
		k = 1
	} else {
		k = 3
	}
	*I(p.Add(a, v(u(c))+52)) = k
	return c
}
func Fn17267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, f, g, l, o, q, b, c, j, r, s, t, w, x, y, z i
	var A, B, d, e, h i
	n = m.G0
	f = n - 16
	m.G0 = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g != 15060140 {
		goto d
	}
	l = 1
	if l4 == 0 {
		h = l
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, 16, 15060140, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = o
	Fn52178(m, 3144, 0, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	h = l
b:
	m.G0 = f + 16
	return h
d:
	b = *I(p.Add(a, v(u(l0))+4))
	c = *I(p.Add(a, u(l0)))
	if g == 16044356 {
		d = c
		e = b
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, 16, 16044356, 4)))
	s = Fn9471(m, j, r)
	a = m.M
	if g == 16044116 {
		d = c
		e = b
		goto a
	}
	if s == 0 {
		d = c
		e = b
		goto a
	}
	t = *I(p.Add(a, k[0]))
	w = Fn9471(m, j, t)
	a = m.M
	if w == 0 {
		d = c
		e = b
		goto a
	}
	x = Fn9471(m, j, 323578)
	a = m.M
	if x == 0 {
		d = c
		e = b
		goto a
	}
	y = Fn28755(m, l1, c, b, g, 16044356, f+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y == 0 {
		goto e
	}
	h = 1
	goto b
c:
	return 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	h = 0
	goto b
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	B = *I(p.Add(a, u(l1)))
	d = B
	e = A
	goto a
}
func Fn17976(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, c, r, s, t, w, d, x, y, k, e, z, A, l, B i
	var C, n, f, D, o, g, E, F, G, H, K, L, N i
	var h, O, P j
	_, _ = H, L
	q = m.G0
	b = q - 64
	m.G0 = b
	c = l0 + 104
	Fn17996(m, l0, c, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn17997(m, l0, c, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = 0
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = h
	Fn17998(m, l0, c, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	e = b + 32
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if z == 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	Fn9058(m, A)
	a = m.M
c:
	l = *I(p.Add(a, v(u(e))+4))
	if l == 0 {
		goto d
	}
	Fn9018(m, l, 1)
	a = m.M
d:
	B = Fn18062(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if n != 0 {
		o = n
		goto e
	}
	f = Fn9012(m, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = f
	o = f
e:
	g = Fn17691(m, b+8, B, o, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn17990(m, l0, g, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	L = Fn17561(m, g)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		m.G0 = b + 64
		return
	}
a:
	return
b:
	w = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d = b + 32
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if x == 0 {
		goto g
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	Fn9058(m, y)
	a = m.M
g:
	k = *I(p.Add(a, v(u(d))+4))
	if k == 0 {
		goto h
	}
	Fn9018(m, k, 1)
	a = m.M
h:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto a
f:
	G = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = Fn17561(m, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn18599(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, n, c, o, q, r, s, t, w, x, y, z, d, A, C i
	var D, E, g, h, e, F, G, H, K, f, L, N, O, P i
	var Q, R, S, T j
	_ = o
	k = m.G0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn23920(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = *I(p.Add(a, u(l0)))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1432, 8))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 8)))
	*J(p.Add(a, v(u(c))+48)) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 8)))
	*J(p.Add(a, v(u(c))+56)) = S
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 8)))
	*J(p.Add(a, v(u(c))+64)) = T
	o = Fn24070(m, c+24, l0+20)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1024, 4)))
	Fn18603(m, s, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 1024, 4)))
	Fn18604(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 1024, 4)))
	Fn25478(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1084, 4)))
	Fn23201(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = 0
	*I(p.Add(a, v(u(d))+1084)) = g
	h = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1024, 4)))
	if e == g {
		f = h
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	m.T0[G].(func(*base.Module, i))(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	K = *I(p.Add(a, u(l0)))
	f = K
c:
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6324, 1))) = b(L)
	N = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(f))+1024)) = N
	O = *I(p.Add(a, v(u(l0))+24))
	if -1 < O {
		goto d
	}
	P = *I(p.Add(a, v(u(l0))+28))
	Fn9058(m, P)
	a = m.M
d:
	return l0
a:
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn19072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, c, k, l, n, d, o, q, r, s, t, e, w, x, y i
	var z, f, A, C, D, E, F, G, b i
	var H, J, K j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 536, 4)))
	c = m.T0[h].(func(*base.Module, i, i) i)(m, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 116, 4)))
	d = m.T0[n].(func(*base.Module, i) i)(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 188, 4)))
	H = m.T0[r].(func(*base.Module, i) j)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if H != 0 {
		b = 1
		goto a
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 191, 1))))
	if t != 0 {
		goto c
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 105, 1))))
	if d != 15 {
		b = e
		goto a
	}
	if e&1 != 0 {
		b = e
		goto a
	}
d:
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 196, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	f = y ^ 1
	if d != 15 {
		b = f
		goto a
	}
	if f != 0 {
		b = f
		goto a
	}
	A = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 188, 4)))
	J = m.T0[C].(func(*base.Module, i) j)(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if J&4611686018427387904 == 0 {
		goto e
	}
	b = 1
a:
	return b & 1
b:
	return 0
c:
	if d == 15 {
		goto d
	}
	b = 0
	goto a
e:
	E = *I(p.Add(a, u(l1)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 188, 4)))
	K = m.T0[F].(func(*base.Module, i) j)(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	b = base.B2i32(K&2305843009213693951 != 0)
	goto a
}
func Fn19283(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, n, A, o, g, c, C, D, E, F, h, G, q, H, r, d i
	var s, t, e, K, L, w, N, x, O, P, Q, y, f, k, l i
	var R j
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if z != 1 {
		l = -1
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 344, 4)))
	if o == 0 {
		r = n
		goto c
	}
	g = o
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 100, 4)))
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1690, 1))) = b(C)
	D = i(*B(p.Add(a, v(u(c))+1689)))
	E = D | 32
	*B(p.Add(a, v(u(c))+1689)) = b(E)
	F = *I(p.Add(a, u(c)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 356, 4)))
	if h == 0 {
		goto b
	}
	if h == 0 {
		goto b
	}
	G = *I(p.Add(a, v(u(c))+236))
	base.MemoryFill(m, G, i(255), h)
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 212, 4)))
	if q != 0 {
		g = q
		goto d
	}
	H = *I(p.Add(a, v(u(l0))+12))
	r = H
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 224, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if s == t {
		goto e
	}
	e = s
f:
	K = *I(p.Add(a, u(d)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	w = 2
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+L<<(uint(w)%32)+i(u(e)>>6)&67108860)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(N+e&255<<(uint(w)%32))), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 268, 4)))
	m.T0[P].(func(*base.Module, i))(m, x)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto g
	}
	y = e + 1
	if t != y {
		e = y
		goto f
	}
e:
	f = 0
	*B(p.Add(a, v(u(l0))+8)) = b(f)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if k == f {
		l = f
		goto a
	}
	R = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(k))) = R + 1
	l = f
a:
	return l
g:
	return 0
}
func Fn20154(m *base.Module, l0 int32) int64 {
	a := m.M
	var e, c, f, g, h, k, l, n, o, q, r, s, t, w, x, y i
	var z, A, C, D, E, F, G, H i
	var J, d j
	e = m.G0
	c = e - 32
	m.G0 = c
	f = Fn20147(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(h)
b:
	d = 0
e:
	m.G0 = c + 32
	return d
c:
	Fn10997(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	l = *I(p.Add(a, v(u(l0))+116))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn20152(m, c+20, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if q == 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(c))+20))
	Fn20153(m, c+12, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = i(*B(p.Add(a, v(u(c))+16)))
	if t == 0 {
		goto c
	}
	w = *I(p.Add(a, v(u(c))+12))
	Fn22690(m, c+30, k, n, r, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = m.G1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+384)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8964, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 72, 4)))
	if C != 3 {
		goto f
	}
	D = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(D)
	goto b
a:
	return 0
f:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if E == 1 {
		F = 0
		*B(p.Add(a, v(u(l0))+106)) = b(F)
		J = j(*B(p.Add(a, v(u(c))+30)))
		d = J
		goto e
	}
	G = 1
	*B(p.Add(a, v(u(l0))+106)) = b(G)
	goto b
}
func Fn21436(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, J, K, L, N, O i
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, b i
	c = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		b = c
		goto b
	}
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		b = c
		goto b
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		b = c
		goto b
	}
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		b = c
		goto b
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 28, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		b = c
		goto b
	}
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		b = c
		goto b
	}
	G = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 36, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		b = c
		goto b
	}
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		b = c
		goto b
	}
	Q = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 52, 4)))
	S = m.T0[R].(func(*base.Module, i) i)(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		b = c
		goto b
	}
	U = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 44, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		b = c
		goto b
	}
	Y = *I(p.Add(a, u(l0)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 48, 4)))
	aa = m.T0[Z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	b = aa
b:
	return b
a:
	return 0
}
func Fn21561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, f, g, c, s, t, w, x, y, z i
	var A, h, C, D, E, F, G, k, H, K, L, l i
	var N j
	_ = z
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if o == 14814388 {
		goto c
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e == d {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if q == 0 {
		goto b
	}
	Fn20658(m, b, l0, 0, l2, 128)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	f = l1
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if c == 0 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, c, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	if w == 0 {
		f = g
		goto d
	}
e:
	h = 1
	C = i(*B(p.Add(a, u(b))))
	if C&h == 0 {
		goto g
	}
	D = *I(p.Add(a, v(u(b))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	F = i(*B(p.Add(a, v(u(b))+2)))
	G = i(*B(p.Add(a, v(u(b))+1)))
	if G != 0 {
		goto h
	}
	k = 2
i:
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 10214465, 1))))
	Fn20663(m, D, E, F, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto j
	}
g:
	if c != 0 {
		l = h
		goto k
	}
c:
	l = 0
k:
	m.G0 = b + 16
	return l
a:
	return 0
f:
	y = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn10058(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
j:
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
h:
	k = 3
	goto i
}
func Fn21696(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, k, f, l, n, g, o, q, r, s, t, d, w, e, x i
	var y, z, b, c, A, B, C i
	h = m.G0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+-16)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 268, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	g = m.T0[n].(func(*base.Module, i, i) i)(m, l1, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f != g {
		goto b
	}
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+-16)), 0, 4)))
	s = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	if u(w-e) < 8 {
		goto c
	}
	*I(p.Add(a, v(u(d))+4)) = e + 8
	b = e
d:
	c = l0 + r
	if b != 0 {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 276, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 0
b:
	return base.B2i32(f == g)
a:
	return 0
c:
	x = Fn52150(m, d, 8)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		b = x
		goto d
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
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 276, 4)))
	*I(p.Add(a, v(u(c))+276)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4))) = b
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 4)))
	*I(p.Add(a, v(u(c))+280)) = C + 1
	goto b
}
func Fn21967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, d, o, q, r, e, s, t, f, w, x, y, z, A, g i
	var B, h, C, D, E, F, G, k, H, l, K, L, N, O, P, c i
	var Q j
	n = m.G0
	b = n - 16
	m.G0 = b
	d = 1
	o = Fn13023(m, l0, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		c = d
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	e = l0 + 112
	s = Fn10068(m, r, l1, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		c = d
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	if f == 0 {
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 1024, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if y != 102 {
		h = f
		goto d
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = Q
	z = Fn28111(m, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+124))
	if z == 0 {
		h = g
		goto d
	}
	*I(p.Add(a, u(b))) = g
	Fn52178(m, 1166, 0, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = d
c:
	m.G0 = b + 16
	return c
a:
	return 0
b:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = P
	c = 0
	goto c
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 56, 4)))
	if H != 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+116))
	K = *I(p.Add(a, v(u(l0))+120))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 1736, 4)))
	Fn13055(m, k+56, l, K-l, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
d:
	C = *I(p.Add(a, v(u(l0))+112))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	E = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	Fn13056(m, C+56, h, D, F, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22127(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, f, b, x, d, g, h, j, l, y, z, A, B, C, D i
	var n, E, o, F, G, H, J, K, q, L, N, O, P, Q, r, R i
	var s, t, w i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = -1
	e = l0
	c = 0
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	if x == 0 {
		goto e
	}
	d = 0
	g = b
f:
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 112, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 4)))
	B = m.T0[A].(func(*base.Module, i, i, i) i)(m, h, y, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	t = D*c + d
	w = l
h:
	*I(p.Add(a, u(l2))) = t
	return w
b:
	return s
i:
	s = 0
	goto b
c:
	r = c + 1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	if u(r) < u(R) {
		e = f
		c = r
		goto d
	}
	goto i
e:
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 112, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 32, 4)))
	P = m.T0[O].(func(*base.Module, i, i, i) i)(m, q, L, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		t = c
		w = b
		goto h
	}
	goto c
j:
	o = *I(p.Add(a, k[1]))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 112, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	J = m.T0[H].(func(*base.Module, i, i, i) i)(m, o, F, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		s = b
		goto b
	}
	goto c
g:
	n = d + 1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	if u(n) < u(E) {
		d = n
		g = j
		goto f
	}
	goto j
a:
	return 0
}
func Fn22191(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32) {
	a := m.M
	var l, n, d, o, q, r, s, t, w, x, y, z, A, C, D, E i
	var F, G, e, H, K, L, f, N, O, P, Q, c, R, S, T, V i
	var W i
	var h, g, X, k j
	_, _, _ = z, F, V
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	d = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if q != 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 332, 4)))
	if t != 0 {
		goto b
	}
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 33, 1))) = b(w)
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	z = Fn9546(m, y)
	a = m.M
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 1))))
	if C != 0 {
		goto f
	}
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 52, 4)))
	F = m.T0[E].(func(*base.Module, i, i) i)(m, l0, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
	e = 0
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(18379848), 4)))))
	if H == 1 {
		f = e
		goto c
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1442, 1))))
	if K&4 == 0 {
		f = e
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1640, 4)))
	f = base.B2i32(u(L+-4) < 4294967294)
c:
	N = i(*B(p.Add(a, v(u(l0))+32)))
	if N != 0 {
		goto d
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1024, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	if f^1|base.B2i32(P == 5) != 0 {
		goto d
	}
	Q = 1
	*B(p.Add(a, v(u(l0))+32)) = b(Q)
d:
	c = *I(p.Add(a, v(u(l0))+128))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, u(l3))) = h
	g = h + l2*l1
	*J(p.Add(a, v(u(c))+16)) = g
	X = *J(p.Add(a, u(l3)))
	if v(g) < v(X) {
		goto g
	}
	k = g
h:
	*J(p.Add(a, v(u(c))+16)) = k
	R = i(*B(p.Add(a, v(u(l0))+33)))
	if R != 1 {
		goto e
	}
	S = i(*B(p.Add(a, v(u(l0))+32)))
	if S&1 != 0 {
		goto e
	}
	T = *I(p.Add(a, v(u(c))+8))
	V = Fn9550(m, T)
	a = m.M
	W = 0
	*B(p.Add(a, v(u(l0))+33)) = b(W)
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = l2
	return
a:
	return
g:
	k = -1
	goto h
}
func Fn22242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, c, h, d, k, l, n, e, o, q, r, s, t, w, f i
	var x, y, z i
	var A j
	g = m.G0
	b = g - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 10267392
	*I(p.Add(a, v(u(b))+20)) = 13269
	c = Fn9012(m, 12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l2
	*I(p.Add(a, v(u(c))+4)) = l1
	*I(p.Add(a, u(c))) = l0
	*I(p.Add(a, v(u(b))+12)) = c
	d = 0
	Fn12352(m, b+30, l2+24, l1, b+12, d, d, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 30, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	w = *I(p.Add(a, v(u(b))+24))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if f == 0 {
		goto c
	}
	x = *I(p.Add(a, v(u(b))+12))
	m.T0[f].(func(*base.Module, i))(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
c:
	m.G0 = b + 32
	return (t ^ -1 | s) & 1
a:
	return 0
b:
	l = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if e == 0 {
		goto e
	}
	o = *I(p.Add(a, v(u(b))+12))
	m.T0[e].(func(*base.Module, i))(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
e:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
f:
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
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22322(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, c, s, t, f, g, w, d, x, h, y, z, A, C, k i
	var D, l, E, e, F, n, G, H, K, L, o, N i
	var O, P, Q, R j
	q = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))) = b(q)
	s = Fn52373(m, l0, c+31)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		return 0
	}
	f = i(*B(p.Add(a, v(u(c))+31)))
	if f != 0 {
	} else {
		if s == 0 {
			l = 0
			*B(p.Add(a, v(u(c))+24)) = b(l)
			*I(p.Add(a, v(u(c))+20)) = l
			*I(p.Add(a, v(u(c))+12)) = 3
			*I(p.Add(a, v(u(c))+8)) = 905298
			E = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
			*I(p.Add(a, v(u(c))+16)) = E
			e = c + 8
			if e == l1 {
			} else {
				F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
				if F != 1 {
				} else {
					n = 0
					*I(p.Add(a, v(u(l1))+12)) = n
					*B(p.Add(a, v(u(l1))+16)) = b(n)
					G = *I(p.Add(a, u(l1)))
					Fn9058(m, G)
					a = m.M
					*J(p.Add(a, u(l1))) = 0
				}
				H = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
				*B(p.Add(a, v(u(l1))+16)) = b(H)
				Q = *J(p.Add(a, u(e)))
				*J(p.Add(a, u(l1))) = Q
				R = *J(p.Add(a, v(u(e))+8))
				*J(p.Add(a, v(u(l1))+8)) = R
				K = 0
				*B(p.Add(a, v(u(e))+16)) = b(K)
			}
			L = i(*B(p.Add(a, v(u(c))+24)))
			if L != 1 {
			} else {
				o = 0
				*I(p.Add(a, v(u(c))+20)) = o
				*B(p.Add(a, v(u(c))+24)) = b(o)
				N = *I(p.Add(a, v(u(c))+8))
				Fn9058(m, N)
				a = m.M
			}
		} else {
			g = 0
			*B(p.Add(a, v(u(c))+24)) = b(g)
			*I(p.Add(a, v(u(c))+20)) = g
			*I(p.Add(a, v(u(c))+12)) = 2
			*I(p.Add(a, v(u(c))+8)) = 856898
			w = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
			*I(p.Add(a, v(u(c))+16)) = w
			d = c + 8
			if d == l1 {
			} else {
				x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
				if x != 1 {
				} else {
					h = 0
					*I(p.Add(a, v(u(l1))+12)) = h
					*B(p.Add(a, v(u(l1))+16)) = b(h)
					y = *I(p.Add(a, u(l1)))
					Fn9058(m, y)
					a = m.M
					*J(p.Add(a, u(l1))) = 0
				}
				z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
				*B(p.Add(a, v(u(l1))+16)) = b(z)
				O = *J(p.Add(a, u(d)))
				*J(p.Add(a, u(l1))) = O
				P = *J(p.Add(a, v(u(d))+8))
				*J(p.Add(a, v(u(l1))+8)) = P
				A = 0
				*B(p.Add(a, v(u(d))+16)) = b(A)
			}
			C = i(*B(p.Add(a, v(u(c))+24)))
			if C != 1 {
			} else {
				k = 0
				*I(p.Add(a, v(u(c))+20)) = k
				*B(p.Add(a, v(u(c))+24)) = b(k)
				D = *I(p.Add(a, v(u(c))+8))
				Fn9058(m, D)
				a = m.M
			}
		}
	}
	m.G0 = c + 32
	return f
}
func Fn22580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var q, f, d, g, e, k, r, s, t, w, l, x, n, y, z, A i
	var o, c j
	q = l9
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l2
	*I(p.Add(a, v(u(l0))+4)) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = o
	f = 0
	*B(p.Add(a, v(u(l0))+32)) = b(f)
	*I(p.Add(a, v(u(l0))+28)) = l6
	*I(p.Add(a, v(u(l0))+24)) = l3
	*D(p.Add(a, v(u(l0))+16)) = l4
	*I(p.Add(a, v(u(l0))+12)) = l5
	*I(p.Add(a, u(l0))) = 10270732
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 1))) = b(q)
	*I(p.Add(a, v(u(l0))+76)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 8))) = o
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*J(p.Add(a, v(u(l0))+56)) = c
	*I(p.Add(a, v(u(l0))+52)) = l7 | 72
	if v(c) < 4294967296 {
	} else {
		d = base.I32_wrap_i64(c)
		g = base.I32_wrap_i64(j(v(c)>>30)) & -4
		for {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			k = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 2))))
			if k&32 == 0 {
			} else {
				r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
				s = *I(p.Add(a, base.MemoryEA(m, v(u(r+l5*112)), 0, 4)))
				t = i(*H(p.Add(a, v(u(e))+10)))
				if s == t {
				} else {
					w = k & 65503
					*H(p.Add(a, v(u(e))+12)) = h(w)
				}
			}
			l = g + -4
			if l != 0 {
				d = d + 4
				g = l
				continue
			}
			break
			break
		}
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
	n = x + l5*112
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 52, 4)))
	*I(p.Add(a, v(u(l0))+84)) = y
	z = *I(p.Add(a, v(u(n))+4))
	A = i(u(z)>>19) & 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 89, 1))) = b(A)
	return l0
}
func Fn23002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, d, k, l, n, e, o, g, q, h, j, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, J, K, L, N, O i
	var c i
	_ = F
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if f == 4 {
		c = 0
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, v(u(b))+4))
	if k == 0 {
		goto d
	}
	l = Fn22954(m, l2, d, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	c = 1
b:
	return c
c:
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 52, 4)))
	m.T0[B].(func(*base.Module, i, i))(m, l2, 10)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, u(l2)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 56, 4)))
	F = m.T0[E].(func(*base.Module, i, i) i)(m, l2, 9359917)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, u(l2)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 80, 4)))
	m.T0[J].(func(*base.Module, i, i))(m, l2, z)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, u(l2)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 84, 4)))
	m.T0[N].(func(*base.Module, i))(m, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = 0
	goto b
d:
	e = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = 112
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	if q&1023 == e {
		goto e
	}
	h = 108
f:
	if u(f+-2) < 3 {
		goto g
	}
	j = h
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o+j)), 0, 4)))
	m.T0[r].(func(*base.Module, i, i, i))(m, l2, d, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn22957(m, l2, d, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		c = e
		goto b
	}
	x = Fn22954(m, l2, d, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		c = e
		goto b
	}
	goto c
a:
	return 0
e:
	h = g
	goto f
g:
	j = g
	goto h
}
func Fn23015(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, j, k, l, c, n, o, q, d, r, s, t, w, e, x i
	var y, z, A, C, D, E, F, G, f, H, J, K, L, g, N, O i
	var P i
	_, _, _, _, _, _, _ = k, t, A, D, F, J, O
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if h == 0 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if j == 0 {
		goto b
	}
	k = Fn28764(m, l2, 1529997, 13)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn26873(m, l1, l2, n, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+4))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if r == 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if s == 0 {
		goto c
	}
	t = Fn28764(m, l2, 1015363, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	Fn26873(m, l1, l2, x, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = Fn28764(m, l2, 1021240, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	F = Fn28764(m, l2, 1017055, 8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+4))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 1))))
	if H != 1 {
		g = f
		goto e
	}
	J = Fn28764(m, l2, 1016980, 17)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+4))
	g = L
e:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 25, 1))))
	if N != 1 {
		goto f
	}
	O = Fn28764(m, l2, 954829, 24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
f:
	return 1
b:
	D = Fn28764(m, l2, 1020606, 28)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto d
	}
a:
	return 0
}
func Fn23234(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int64) {
	a := m.M
	var d, o, e, q, r, b, f, s, g, h, k, t, w, x, l, c i
	var n, y, z, A, B i
	var C, D, E j
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 8))) = l2
	*J(p.Add(a, v(u(l0))+312)) = l1
	d = l0 + 1300
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1308, 4)))
	e = *I(p.Add(a, v(u(l0))+1304))
	if u(o-e) < 32 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+1304)) = e + 32
	b = e
c:
	if b == 0 {
		goto d
	}
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = C
	f = 24
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 4))) = s
	g = 16
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l3+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8))) = D
	h = 8
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l3+h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 8))) = E
d:
	*I(p.Add(a, v(u(l0))+216)) = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if k != 0 {
		goto e
	}
	*I(p.Add(a, v(u(b))+20)) = 0
	c = b
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if n != 0 {
		goto g
	}
	*I(p.Add(a, u(c))) = 0
h:
	*J(p.Add(a, v(u(l0))+232)) = l4
	return
b:
	q = Fn52150(m, d, 32)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = q
		goto c
	}
a:
	return
e:
	t = *I(p.Add(a, v(u(b))+20))
	w = Fn52155(m, d, t, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+216))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4))) = w
	c = l
	goto f
g:
	y = *I(p.Add(a, u(c)))
	z = Fn52155(m, d, y, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, v(u(l0))+216))
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4))) = z
	goto h
}
func Fn23284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, q, r, g, s, t, d, w, x, y, z, l, h, A, e i
	var C, D, j, E, F, f, G, H, J, K, n, k, L, N i
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(o)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1352, 4)))
	if u(q) <= u(c) {
		h = c
		goto b
	}
	r = *I(p.Add(a, v(u(l1))+1348))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(r+c<<2)), 0, 4)))
	if g == 0 {
		h = c
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	d = m.T0[t].(func(*base.Module, i, i, i) i)(m, g, l1, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+108)) = d
	x = *I(p.Add(a, v(u(l1))+1352))
	if u(x) <= u(d) {
		l = 0
		goto d
	}
	y = *I(p.Add(a, v(u(l1))+1348))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+d<<2)), 0, 4)))
	l = z
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4))) = l
	h = d
b:
	Fn23242(m, l1, h, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	C = *I(p.Add(a, v(u(l1))+1352))
	if u(C) <= u(e) {
		k = e
		goto c
	}
	D = *I(p.Add(a, v(u(l1))+1348))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(D+e<<2)), 0, 4)))
	if j == 0 {
		k = e
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 28, 4)))
	f = m.T0[F].(func(*base.Module, i, i, i) i)(m, j, l1, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+112)) = f
	H = *I(p.Add(a, v(u(l1))+1352))
	if u(H) <= u(f) {
		n = 0
		goto e
	}
	J = *I(p.Add(a, v(u(l1))+1348))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J+f<<2)), 0, 4)))
	n = K
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))) = n
	k = f
c:
	Fn23242(m, l1, k, l2)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = *I(p.Add(a, v(u(l0))+28))
		return N + 1
	}
a:
	return 0
}
func Fn23747(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, b, l, C, n, D, E, o, F, q, G, g, r, h, s, c i
	var H, f, K, t, L, w, N, x, O, d, P, Q, R, T, V, W i
	var X, e, Y, Z, k i
	var y, z j
	_, _, _ = E, K, P
	A = m.G0
	b = A - 64
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = 0
	l = 17820852
	C = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if C&15 != 0 {
		goto d
	}
	n = 0
	D = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if D == n {
		goto e
	}
d:
	E = Fn9547(m, l, 0)
	a = m.M
e:
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8)))
	*J(p.Add(a, v(u(b))+44)) = y
	*J(p.Add(a, v(u(b))+24)) = y
	o = b + 24
	F = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 14775900, 4)))
	if q == 14775904 {
		d = F
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if g != 0 {
		goto f
	}
	r = 84561
g:
	if g != 0 {
		goto h
	}
	h = 7
i:
	s = 0
	c = q
j:
	if c == 0 {
		d = s
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	K = base.B2i32(f < 0)
	if f < 0 {
		goto k
	}
	t = f
l:
	if h != t {
		goto m
	}
	L = *I(p.Add(a, v(u(c))+8))
	if f < 0 {
		goto n
	}
	w = c + 8
o:
	N = Fn9463(m, w, r, h)
	a = m.M
	if N == 0 {
		goto p
	}
m:
	x = *I(p.Add(a, v(u(c))+4))
	if x != 14775904 {
		c = x
		goto j
	}
	d = s
a:
	P = Fn9550(m, 17820852)
	a = m.M
	if d != 0 {
		goto q
	}
	Q = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, u(b))) = Q
	Fn52178(m, 1284, 0, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	k = 1
c:
	m.G0 = b + 64
	return k
f:
	r = G
	goto g
h:
	h = g
	goto i
p:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	d = O
	goto a
k:
	t = H
	goto l
n:
	w = L
	goto o
q:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if T != 0 {
		goto r
	}
	V = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(b))+16)) = V
	Fn52178(m, 1284, 0, b+16)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		k = 1
		goto c
	}
b:
	return 0
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = d
	X = *I(p.Add(a, v(u(l0))+16))
	z = 4294967600
	*J(p.Add(a, v(u(b))+8)) = z
	*J(p.Add(a, v(u(b))+36)) = z
	e = 0
	Y = Fn23748(m, l1, l2, b+52, 421423, 5, e, e, e, e, b+8, e, X, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	k = Y
	goto c
}
func Fn24149(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, h, d, l, b, n, o, q, r, s, t, w, x, y, z i
	var A, C, D, e, E, f, F, G, H, J, K i
	var L j
	_, _, _, _, _ = o, C, G, H, K
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if l1 != h {
		goto c
	}
	*I(p.Add(a, v(u(l0))+72)) = 0
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 596, 4)))
	if d == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 600, 4)))
	b = Fn9782(m, c+4, d, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn24143(m, l0+28, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < x {
		goto b
	}
	y = *I(p.Add(a, u(b)))
	z = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, y, z&2147483647)
	a = m.M
b:
	A = *I(p.Add(a, v(u(l1))+556))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = A
	C = Fn24144(m, l0, c+4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = 17706348
	E = i(*B(p.Add(a, base.MemoryEA(m, 17706348, 0, 1))))
	if E&15 != 0 {
		goto e
	}
	f = 0
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if F == f {
		goto f
	}
e:
	G = Fn9547(m, e, 0)
	a = m.M
f:
	H = 0
	J = *I(p.Add(a, base.MemoryEA(m, 0, 17704336, 4)))
	*I(p.Add(a, k[2])) = J + -1
	K = Fn9550(m, 17706348)
	a = m.M
	m.G0 = c + 16
	return
d:
	r = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < s {
		goto g
	}
	t = *I(p.Add(a, u(b)))
	w = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, t, w&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn24216(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, n, o, q, e, E, r, s, f, t, g, b, w, h, x i
	var F, y, z, k, A, B, C, l, D i
	var G j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if n != -1 {
		t = n
	} else {
		o = 0
		if d == c {
			f = o
		} else {
			q = o
			e = d
			for {
				E = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
				r = E + q
				s = e + 12
				if s != c {
					q = r
					e = s
					continue
				}
				break
				break
			}
			f = r
		}
		*I(p.Add(a, v(u(l0))+12)) = f
		t = f
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = *I(p.Add(a, v(u(l1))+4))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if w != -1 {
		A = w
	} else {
		if b != g {
			h = b
			x = 0
			for {
				F = *I(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 4)))
				y = F + x
				z = h + 12
				if z != g {
					h = z
					x = y
					continue
				}
				break
				break
			}
			k = y
		} else {
			k = 0
		}
		*I(p.Add(a, v(u(l1))+12)) = k
		A = k
	}
	B = -8
	C = c + B
	G = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+B)), 0, 8))) = G
	*J(p.Add(a, u(C))) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
	D = -12
	*I(p.Add(a, v(u(l0))+8)) = c + D
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, v(u(l0))+12)) = t - l
	*I(p.Add(a, v(u(l1))+12)) = l + A
	*I(p.Add(a, v(u(l1))+8)) = g
	*I(p.Add(a, v(u(l1))+4)) = b + D
	return l
}
func Fn24406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, t, w, g, x, y, e, z, k, A, f, l, C, n, D, E i
	var F, o, q, G, K, L, N, O, P, Q, r, R, S, T, U i
	var V, W, c, s, X, Y j
	_ = D
	d = 0
	t = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = V
	w = 12
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+w)), 0, 8))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	g = 15060140
	*I(p.Add(a, v(u(l0))+44)) = g
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = g
	*I(p.Add(a, v(u(l0))+28)) = d
	c = 0
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	x = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(x)
	y = 256
	*H(p.Add(a, v(u(l0))+96)) = h(y)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	z = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if z&4096 != 0 {
		goto b
	}
	k = 3
c:
	*I(p.Add(a, v(u(l0))+52)) = k
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = s
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 1))) = b(A)
	*I(p.Add(a, u(l0))) = 9947380
	*J(p.Add(a, v(u(l0))+112)) = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if f != 0 {
		goto d
	}
	l = 9359917
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if f != 0 {
		goto f
	}
	n = 0
g:
	D = Fn28760(m, l0+24, l, n, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 15
	*B(p.Add(a, v(u(l0))+98)) = b(F)
	*J(p.Add(a, v(u(l0))+48)) = 12884901892
	*I(p.Add(a, v(u(l0))+44)) = l4
	o = *I(p.Add(a, v(u(l0))+32))
	q = *I(p.Add(a, v(u(l0))+24))
	G = *I(p.Add(a, v(u(l0))+28))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 108, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i) i)(m, o, q, q+G)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	S = 7937
	*H(p.Add(a, v(u(l0))+103)) = h(S)
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 88, 4)))
	U = 1
	*B(p.Add(a, v(u(l0))+64)) = b(U)
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(l0))+56)) = Y
	*I(p.Add(a, v(u(l0))+80)) = T * N
	return l0
b:
	k = e
	goto c
a:
	P = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = t
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9948048
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if Q != 1 {
		goto h
	}
	r = 0
	*I(p.Add(a, v(u(l0))+36)) = r
	*B(p.Add(a, v(u(l0))+40)) = b(r)
	R = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, R)
	a = m.M
	*J(p.Add(a, v(u(l0))+24)) = 0
h:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	return 0
d:
	l = f
	goto e
f:
	n = C
	goto g
}
func Fn24900(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, c, r, s, t, w, d, x, y, k, e, z, A, l, B i
	var C, n, f, D, o, g, E, F, G, H, K, L, N i
	var h, O, P j
	_, _ = H, L
	q = m.G0
	b = q - 64
	m.G0 = b
	c = l0 + 104
	Fn24919(m, l0, c, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn24920(m, l0, c, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = 0
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = h
	Fn24921(m, l0, c, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	e = b + 32
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if z == 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	Fn9058(m, A)
	a = m.M
c:
	l = *I(p.Add(a, v(u(e))+4))
	if l == 0 {
		goto d
	}
	Fn9018(m, l, 1)
	a = m.M
d:
	B = Fn18062(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if n != 0 {
		o = n
		goto e
	}
	f = Fn9012(m, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = f
	o = f
e:
	g = Fn17691(m, b+8, B, o, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn24913(m, l0, g, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	L = Fn17561(m, g)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		m.G0 = b + 64
		return
	}
a:
	return
b:
	w = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d = b + 32
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if x == 0 {
		goto g
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	Fn9058(m, y)
	a = m.M
g:
	k = *I(p.Add(a, v(u(d))+4))
	if k == 0 {
		goto h
	}
	Fn9018(m, k, 1)
	a = m.M
h:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto a
f:
	G = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = Fn17561(m, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn25226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, e, f, c, g, h, k, n, s, t, j, l, d, w, x, y i
	var z, o, A, q i
	r = m.G0
	e = r - 16
	m.G0 = e
	f = l1 + -1
	if l4 != 15060140 {
		goto b
	}
	if f == 0 {
		d = l0
		goto a
	}
	if l3 == 0 {
		d = l0
		goto a
	}
	c = l0
	g = 1
	h = 0
c:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+g+-1)), 0, 1))))
	if 94 < u((k+-32)&255) {
		goto d
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(k)
	n = 1
	j = c + n
	l = h + n
e:
	if u(l3) <= u(g) {
		d = j
		goto a
	}
	if u(l) < u(f) {
		c = j
		g = g + 1
		h = l
		goto c
	}
	d = j
a:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(w)
	q = d
f:
	m.G0 = e + 16
	return q - l0
b:
	x = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	y = Fn65624(m, l0, f, x, l2, l3, l4, e+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto g
	}
	o = l0 + y
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(A)
	q = o
	goto f
d:
	if u(f) <= u(h+4) {
		d = c
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = k
	s = Fn9423(m, c, 5, 763962, e)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		j = c + 4
		l = s + h
		goto e
	}
g:
	return 0
}
func Fn25429(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, e, f, s, t, g, c, w, x, y, h, j, k, l, n, o i
	var z, A, C, D, E, F, q, r, G, H, J, K, d, L, N, O i
	var P, Q, R, S, T, U i
	_, _, _ = J, P, T
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if e == f {
		goto b
	}
	s = *I(p.Add(a, u(b)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	g = 0
	c = e
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(s+t<<2+i(u(c)>>6)&67108860)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+c&255<<2)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 109, 1))))
	h = 1
	j = g + (y ^ h)
	k = c + h
	if f != k {
		g = j
		c = k
		goto d
	}
	if j == 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+28))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 304, 4)))
	if o == 0 {
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 4)))
	A = *I(p.Add(a, v(u(n))+128))
	base.MemoryCopy(m, z, A, o)
e:
	C = *I(p.Add(a, v(u(l0))+28))
	D = Fn25404(m, l1, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto c
	}
	F = *I(p.Add(a, v(u(l0))+32))
	q = *I(p.Add(a, v(u(l0))+28))
	r = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 364, 4)))
	J = Fn23999(m, l1, l0+48, F, l2, q, r, H, 1, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	R = *I(p.Add(a, v(u(l0))+28))
	S = *I(p.Add(a, v(u(l0))+24))
	T = Fn25411(m, l1, R, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return
b:
	d = *I(p.Add(a, v(u(l0))+28))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	N = *I(p.Add(a, u(d)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 364, 4)))
	P = Fn24002(m, l1, L, l2, d, 0, O)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto c
	}
a:
	return
}
func Fn25569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, s, b, g, h, k, l, c, t, w, n, x, o, d, y, z i
	var A, B, q, C, D, r, e i
	var E, F j
	f = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g == h {
		e = f
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = *I(p.Add(a, u(l1)))
	c = g
d:
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = 2
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t+w<<(uint(n)%32)+i(u(c)>>6)&67108860)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(x+c&255<<(uint(n)%32))), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 4)))
	if d == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = k
	*I(p.Add(a, v(u(b))+24)) = l
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 300, 4)))
	E = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+16)) = E
	A = m.T0[z].(func(*base.Module, i, i, i, i) i)(m, d, b+16, l2, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 0 {
		goto c
	}
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 520, 4)))
	if q == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = k
	*I(p.Add(a, v(u(b))+24)) = l
	F = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = F
	C = Fn25569(m, q, b+8, l2, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		goto c
	}
f:
	r = c + 1
	if h != r {
		c = r
		goto d
	}
	e = f
a:
	m.G0 = b + 32
	return e
c:
	e = 1
	goto a
b:
	return 0
}
func Fn25580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, B, l, n, c, d, C, h, k, D, E, e, F, o, f, q i
	var r, G, s, t, w, x, y, g, H, z, A i
	var K, L, N, O j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != B {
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
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	h = *I(p.Add(a, v(u(d))+4))
	k = c << 4
	if u(C-h) < u(k) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = h + k
	e = h
e:
	if e != 0 {
		goto f
	}
	return 1
a:
	*I(p.Add(a, v(u(l0))+8)) = g + 1
	H = *I(p.Add(a, v(u(l0))+4))
	z = H + g<<4
	A = 8
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l1+A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z+A)), 0, 8))) = N
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = O
	return 0
b:
	c = l
	goto c
d:
	D = Fn52150(m, d, k)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		e = D
		goto e
	}
	return 0
f:
	F = *I(p.Add(a, v(u(l0))+8))
	if F != 0 {
		goto g
	}
	y = 0
h:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	g = y
	goto a
g:
	o = 0
	f = o
	q = o
i:
	r = e + f
	G = *I(p.Add(a, v(u(l0))+4))
	s = G + f
	K = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = K
	t = 8
	L = *J(p.Add(a, base.MemoryEA(m, v(u(s+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+t)), 0, 8))) = L
	w = q + 1
	x = *I(p.Add(a, v(u(l0))+8))
	if u(w) < u(x) {
		f = f + 16
		q = w
		goto i
	}
	y = x
	goto h
}
func Fn26355(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, f, g, b, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C i
	var D j
	_, _ = k, s
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		goto b
	}
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, v(u(l0))+4))
	b = Fn9782(m, c+4, f, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18699064), 4))), base.Ui32(i(1))))
	Fn61897(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	s = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18699064), 4))), base.Ui32(i(1))))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < t {
		goto d
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
d:
	y = m.G4
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = 52
	z = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(z+424)), 0, 4))) = 1
b:
	A = *I(p.Add(a, u(l0)))
	Fn9058(m, A)
	a = m.M
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if B == 267 {
		goto e
	}
	C = *I(p.Add(a, v(u(l0))+12))
	Fn9058(m, C)
	a = m.M
e:
	m.G0 = c + 16
	return
a:
	return
c:
	n = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < o {
		goto f
	}
	q = *I(p.Add(a, u(b)))
	r = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, q, r&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
}
func Fn26402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, e, s, g, t, w, x, b, y, l, n, c, d, h, z, j i
	var o, A, q, B, C, D, k, E, F, G, H, f i
	r = m.G0
	e = r - 16
	m.G0 = e
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	g = Fn26397(m, l0, l1, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, v(u(l2))+4))
	if w == 0 {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 4)))
	d = x
	h = l2 + 16
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if z&32895 != 32773 {
		goto g
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if j == 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17901660, 4)))
	q = Fn52209(m, A, j, 16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*I(p.Add(a, v(u(e))+12)) = q
	if q != 0 {
		goto d
	}
	f = 1
c:
	m.G0 = e + 16
	return f
b:
	return 0
e:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = y & 383
	switch l + -1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	default:
	}
	switch l + -257 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	default:
		n = 0
	}
x:
	c = n
a:
	d = b
	h = c
	goto f
w:
	n = b + 24
	goto x
t:
	c = b + 24
	goto a
p:
	c = b + 24
	goto a
v:
	c = b + 24
	goto a
u:
	c = b + 24
	goto a
s:
	c = b + 24
	goto a
r:
	c = b + 24
	goto a
q:
	c = b + 24
	goto a
o:
	c = b + 24
	goto a
l:
	c = b + 24
	goto a
h:
	c = b + 24
	goto a
n:
	c = b + 24
	goto a
m:
	c = b + 24
	goto a
k:
	c = b + 24
	goto a
j:
	c = b + 24
	goto a
i:
	c = b + 24
	goto a
g:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	m.T0[E].(func(*base.Module, i, i, i, i))(m, l1, d, g, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 72, 4)))
	f = base.B2i32(H == 3)
	goto c
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	m.T0[C].(func(*base.Module, i, i, i, i))(m, l1, d, g, e+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	k = 0
	if o == k {
		f = k
		goto c
	}
	Fn9058(m, o)
	a = m.M
	f = k
	goto c
}
func Fn26408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, c, K, L, N, b, f, e, O, P, Q, R, h, S, k, l i
	var T, V, W, X, n, Y, o, q, r, Z, s, aa, ab, t, ac, w i
	var ad, x, ae, y, af, ag, ah, ai, aj, ak, al i
	var g, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA j
	var aB, aC, aD, aE, aF, aG, aH, z, aI, aJ, aK, aL, aM, aN, aO, aP j
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 j
	var a6, a7, a8, a9, ba, bb, bc, A, bd, be, bf, C, E, bg, F, bh j
	var G, bi j
	var bj, bk d
	_ = L
	H = m.G0
	c = H - 96
	m.G0 = c
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, l3, c+80)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	b = c + 8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = f & 511
	if 256 < e {
		goto c
	}
	switch e + -1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	default:
	}
	switch e + -130 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
a:
	r = i(u(f^-1)>>11) & 2
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = r
	Z = *I(p.Add(a, u(l1)))
	if Z&8192 != 0 {
		goto o
	}
	s = r
p:
	*I(p.Add(a, v(u(b))+28)) = s
	aa = *I(p.Add(a, u(l1)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	t = m.T0[ab].(func(*base.Module, i) i)(m, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if aa&128 == 0 {
		goto q
	}
	C = 0
	w = base.B2i32(t == 0) & base.B2i32(g < C)
	if w != 0 {
		goto r
	}
	E = g
s:
	bg = Fn52375(m, E, c+8, c+95)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	G = bg
	y = w
t:
	*U(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = u(G)
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 95, 1))))
	ah = *I(p.Add(a, v(u(l3))+16))
	ai = m.T0[ah].(func(*base.Module, i) i)(m, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	bi = *J(p.Add(a, v(u(c))+80))
	ak = Fn22962(m, l0, af, (y|ag)&1, base.B2i32(ai != 0), bi)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		m.G0 = c + 96
		return ak
	}
b:
	return 0
u:
	bf = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = bf
	if f&32768 != 0 {
		goto v
	}
	q = 9
w:
	*I(p.Add(a, v(u(b))+24)) = q
	goto a
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 2
	be = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = be
	goto a
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 13
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 0
	*J(p.Add(a, v(u(b))+40)) = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, v(u(b))+20)) = o
	bc = *J(p.Add(a, v(u(l1))+24))
	*J(p.Add(a, v(u(b))+32)) = bc
	A = -1
	bd = j(*U(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))))
	*J(p.Add(a, v(u(b))+48)) = A<<(uint(bd)%64) ^ A
	goto a
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 12
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 0
	*J(p.Add(a, v(u(b))+40)) = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, v(u(b))+20)) = n
	bb = j(*U(p.Add(a, v(u(l1))+24)))
	*J(p.Add(a, v(u(b))+32)) = bb
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*J(p.Add(a, v(u(b))+48)) = base.I64_extend_i32_u(Y + -1)
	goto a
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 14
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = a8
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = a9
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = ba
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = base.I32_trunc_sat_f64_s(bk)
	goto a
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 8
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = a4
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = a5
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = a6
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = u(a7)
	goto a
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 7
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = a0
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = a1
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = a2
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = u(a3)
	goto a
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 6
	aX = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aX
	aY = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aY
	aZ = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aZ
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = X
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 5
	aU = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aU
	aV = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aV
	aW = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aW
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = W
	goto a
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 4
	aR = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aR
	aS = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aS
	aT = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aT
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = V
	goto a
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 3
	aO = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aO
	aP = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aP
	aQ = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aQ
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = T
	goto a
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 14
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aL
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aM
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aN
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = base.I32_trunc_sat_f64_s(bj)
	goto a
h:
	aK = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aK
	if f&32768 != 0 {
		goto H
	}
	l = 9
I:
	*I(p.Add(a, v(u(b))+24)) = l
	goto a
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 2
	aJ = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aJ
	goto a
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 13
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 0
	*J(p.Add(a, v(u(b))+40)) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, v(u(b))+20)) = k
	aH = *J(p.Add(a, v(u(l1))+24))
	*J(p.Add(a, v(u(b))+32)) = aH
	z = -1
	aI = j(*U(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))))
	*J(p.Add(a, v(u(b))+48)) = z<<(uint(aI)%64) ^ z
	goto a
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 12
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 0
	*J(p.Add(a, v(u(b))+40)) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	*I(p.Add(a, v(u(b))+20)) = h
	aG = j(*U(p.Add(a, v(u(l1))+24)))
	*J(p.Add(a, v(u(b))+32)) = aG
	S = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*J(p.Add(a, v(u(b))+48)) = base.I64_extend_i32_u(S + -1)
	goto a
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 8
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aD
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aE
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = u(aF)
	goto a
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 7
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aA
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = u(aB)
	goto a
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 6
	av = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = av
	aw = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aw
	ax = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = ax
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = R
	goto a
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 5
	as = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = as
	at = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = at
	au = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = au
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = Q
	goto a
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 4
	ap = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = ap
	aq = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aq
	ar = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = ar
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = P
	goto a
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 3
	am = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = am
	an = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = an
	ao = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = ao
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = O
	goto a
c:
	switch e + -257 {
	case 0:
		goto x
	case 1:
		goto G
	case 2:
		goto E
	case 3:
		goto C
	case 4:
		goto u
	case 5:
		goto z
	case 6:
		goto y
	case 7:
		goto A
	default:
	}
	switch e + -386 {
	case 0:
		goto F
	case 1:
		goto D
	case 2:
		goto B
	default:
		goto a
	}
H:
	l = 10
	goto I
v:
	q = 10
	goto w
o:
	s = 1
	goto p
q:
	x = base.B2i32(t != 0) & base.B2i32(g < 0)
	if x != 0 {
		goto J
	}
	F = g
K:
	bh = Fn52374(m, F, c+8, c+95)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	G = bh
	y = x
	goto t
r:
	E = C
	goto s
J:
	F = 9223372036854775807
	goto K
}
func Fn26410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, c, K, L, N, b, f, e, O, P, Q, R, h, S, k, l i
	var T, V, W, X, n, Y, o, q, r, Z, s, aa, ab, t, ac, w i
	var ad, x, ae, y, af, ag, ah, ai, aj, ak, al i
	var g, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA j
	var aB, aC, aD, aE, aF, aG, aH, z, aI, aJ, aK, aL, aM, aN, aO, aP j
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 j
	var a6, a7, a8, a9, ba, bb, bc, A, bd, be, bf, C, E, bg, F, bh j
	var G, bi j
	var bj, bk d
	_ = L
	H = m.G0
	c = H - 96
	m.G0 = c
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, l3, c+80)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	b = c + 8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = f & 511
	if 256 < e {
		goto c
	}
	switch e + -1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	default:
	}
	switch e + -130 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
a:
	r = i(u(f^-1)>>11) & 2
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = r
	Z = *I(p.Add(a, u(l1)))
	if Z&8192 != 0 {
		goto o
	}
	s = r
p:
	*I(p.Add(a, v(u(b))+28)) = s
	aa = *I(p.Add(a, u(l1)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	t = m.T0[ab].(func(*base.Module, i) i)(m, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if aa&128 == 0 {
		goto q
	}
	C = 0
	w = base.B2i32(t == 0) & base.B2i32(g < C)
	if w != 0 {
		goto r
	}
	E = g
s:
	bg = Fn52375(m, E, c+8, c+95)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	G = bg
	y = w
t:
	*U(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = u(G)
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 95, 1))))
	ah = *I(p.Add(a, v(u(l3))+16))
	ai = m.T0[ah].(func(*base.Module, i) i)(m, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	bi = *J(p.Add(a, v(u(c))+80))
	ak = Fn22962(m, l0, af, (y|ag)&1, base.B2i32(ai != 0), bi)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		m.G0 = c + 96
		return ak
	}
b:
	return 0
u:
	bf = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = bf
	if f&32768 != 0 {
		goto v
	}
	q = 9
w:
	*I(p.Add(a, v(u(b))+24)) = q
	goto a
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 2
	be = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = be
	goto a
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 13
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 0
	*J(p.Add(a, v(u(b))+40)) = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, v(u(b))+20)) = o
	bc = *J(p.Add(a, v(u(l1))+24))
	*J(p.Add(a, v(u(b))+32)) = bc
	A = -1
	bd = j(*U(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))))
	*J(p.Add(a, v(u(b))+48)) = A<<(uint(bd)%64) ^ A
	goto a
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 12
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 0
	*J(p.Add(a, v(u(b))+40)) = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, v(u(b))+20)) = n
	bb = j(*U(p.Add(a, v(u(l1))+24)))
	*J(p.Add(a, v(u(b))+32)) = bb
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*J(p.Add(a, v(u(b))+48)) = base.I64_extend_i32_u(Y + -1)
	goto a
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 14
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = a8
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = a9
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = ba
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = base.I32_trunc_sat_f64_s(bk)
	goto a
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 8
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = a4
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = a5
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = a6
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = u(a7)
	goto a
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 7
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = a0
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = a1
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = a2
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = u(a3)
	goto a
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 6
	aX = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aX
	aY = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aY
	aZ = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aZ
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = X
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 5
	aU = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aU
	aV = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aV
	aW = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aW
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = W
	goto a
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 4
	aR = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aR
	aS = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aS
	aT = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aT
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = V
	goto a
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 3
	aO = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aO
	aP = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aP
	aQ = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aQ
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = T
	goto a
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 14
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aL
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aM
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aN
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = base.I32_trunc_sat_f64_s(bj)
	goto a
h:
	aK = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aK
	if f&32768 != 0 {
		goto H
	}
	l = 9
I:
	*I(p.Add(a, v(u(b))+24)) = l
	goto a
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 2
	aJ = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aJ
	goto a
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 13
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 0
	*J(p.Add(a, v(u(b))+40)) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, v(u(b))+20)) = k
	aH = *J(p.Add(a, v(u(l1))+24))
	*J(p.Add(a, v(u(b))+32)) = aH
	z = -1
	aI = j(*U(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))))
	*J(p.Add(a, v(u(b))+48)) = z<<(uint(aI)%64) ^ z
	goto a
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 12
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 0
	*J(p.Add(a, v(u(b))+40)) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	*I(p.Add(a, v(u(b))+20)) = h
	aG = j(*U(p.Add(a, v(u(l1))+24)))
	*J(p.Add(a, v(u(b))+32)) = aG
	S = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*J(p.Add(a, v(u(b))+48)) = base.I64_extend_i32_u(S + -1)
	goto a
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 8
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aD
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aE
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = u(aF)
	goto a
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 7
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aA
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = u(aB)
	goto a
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 6
	av = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = av
	aw = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aw
	ax = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = ax
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = R
	goto a
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 5
	as = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = as
	at = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = at
	au = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = au
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = Q
	goto a
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 4
	ap = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = ap
	aq = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aq
	ar = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = ar
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = P
	goto a
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 3
	am = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = am
	an = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = an
	ao = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = ao
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = O
	goto a
c:
	switch e + -257 {
	case 0:
		goto x
	case 1:
		goto G
	case 2:
		goto E
	case 3:
		goto C
	case 4:
		goto u
	case 5:
		goto z
	case 6:
		goto y
	case 7:
		goto A
	default:
	}
	switch e + -386 {
	case 0:
		goto F
	case 1:
		goto D
	case 2:
		goto B
	default:
		goto a
	}
H:
	l = 10
	goto I
v:
	q = 10
	goto w
o:
	s = 1
	goto p
q:
	x = base.B2i32(t != 0) & base.B2i32(g < 0)
	if x != 0 {
		goto J
	}
	F = g
K:
	bh = Fn52374(m, F, c+8, c+95)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	G = bh
	y = x
	goto t
r:
	E = C
	goto s
J:
	F = 9223372036854775807
	goto K
}
func Fn26411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, c, K, L, N, b, f, e, O, P, Q, R, h, S, k, l i
	var T, V, W, X, n, Y, o, q, r, Z, s, aa, ab, t, ac, w i
	var ad, x, ae, y, af, ag, ah, ai, aj, ak, al i
	var g, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA j
	var aB, aC, aD, aE, aF, aG, aH, z, aI, aJ, aK, aL, aM, aN, aO, aP j
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 j
	var a6, a7, a8, a9, ba, bb, bc, A, bd, be, bf, C, E, bg, F, bh j
	var G, bi j
	var bj, bk d
	_ = L
	H = m.G0
	c = H - 96
	m.G0 = c
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, l3, c+80)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	b = c + 8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = f & 511
	if 256 < e {
		goto c
	}
	switch e + -1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	default:
	}
	switch e + -130 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
a:
	r = i(u(f^-1)>>11) & 2
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = r
	Z = *I(p.Add(a, u(l1)))
	if Z&8192 != 0 {
		goto o
	}
	s = r
p:
	*I(p.Add(a, v(u(b))+28)) = s
	aa = *I(p.Add(a, u(l1)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	t = m.T0[ab].(func(*base.Module, i) i)(m, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if aa&128 == 0 {
		goto q
	}
	C = 0
	w = base.B2i32(t == 0) & base.B2i32(g < C)
	if w != 0 {
		goto r
	}
	E = g
s:
	bg = Fn52375(m, E, c+8, c+95)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	G = bg
	y = w
t:
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = G
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 95, 1))))
	ah = *I(p.Add(a, v(u(l3))+16))
	ai = m.T0[ah].(func(*base.Module, i) i)(m, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	bi = *J(p.Add(a, v(u(c))+80))
	ak = Fn22962(m, l0, af, (y|ag)&1, base.B2i32(ai != 0), bi)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		m.G0 = c + 96
		return ak
	}
b:
	return 0
u:
	bf = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = bf
	if f&32768 != 0 {
		goto v
	}
	q = 9
w:
	*I(p.Add(a, v(u(b))+24)) = q
	goto a
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 2
	be = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = be
	goto a
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 13
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 0
	*J(p.Add(a, v(u(b))+40)) = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, v(u(b))+20)) = o
	bc = *J(p.Add(a, v(u(l1))+24))
	*J(p.Add(a, v(u(b))+32)) = bc
	A = -1
	bd = j(*U(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))))
	*J(p.Add(a, v(u(b))+48)) = A<<(uint(bd)%64) ^ A
	goto a
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 12
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 0
	*J(p.Add(a, v(u(b))+40)) = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, v(u(b))+20)) = n
	bb = j(*U(p.Add(a, v(u(l1))+24)))
	*J(p.Add(a, v(u(b))+32)) = bb
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*J(p.Add(a, v(u(b))+48)) = base.I64_extend_i32_u(Y + -1)
	goto a
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 14
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = a8
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = a9
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = ba
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = base.I32_trunc_sat_f64_s(bk)
	goto a
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 8
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = a4
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = a5
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = a6
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = u(a7)
	goto a
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 7
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = a0
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = a1
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = a2
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = u(a3)
	goto a
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 6
	aX = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aX
	aY = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aY
	aZ = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aZ
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = X
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 5
	aU = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aU
	aV = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aV
	aW = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aW
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = W
	goto a
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 4
	aR = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aR
	aS = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aS
	aT = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aT
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = V
	goto a
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 3
	aO = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aO
	aP = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aP
	aQ = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aQ
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = T
	goto a
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 14
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aL
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aM
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aN
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = base.I32_trunc_sat_f64_s(bj)
	goto a
h:
	aK = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aK
	if f&32768 != 0 {
		goto H
	}
	l = 9
I:
	*I(p.Add(a, v(u(b))+24)) = l
	goto a
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 2
	aJ = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aJ
	goto a
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 13
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 0
	*J(p.Add(a, v(u(b))+40)) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, v(u(b))+20)) = k
	aH = *J(p.Add(a, v(u(l1))+24))
	*J(p.Add(a, v(u(b))+32)) = aH
	z = -1
	aI = j(*U(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))))
	*J(p.Add(a, v(u(b))+48)) = z<<(uint(aI)%64) ^ z
	goto a
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 12
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 0
	*J(p.Add(a, v(u(b))+40)) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	*I(p.Add(a, v(u(b))+20)) = h
	aG = j(*U(p.Add(a, v(u(l1))+24)))
	*J(p.Add(a, v(u(b))+32)) = aG
	S = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*J(p.Add(a, v(u(b))+48)) = base.I64_extend_i32_u(S + -1)
	goto a
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 8
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aD
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aE
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = u(aF)
	goto a
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 7
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aA
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = u(aB)
	goto a
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 6
	av = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = av
	aw = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aw
	ax = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = ax
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = R
	goto a
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 5
	as = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = as
	at = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = at
	au = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = au
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = Q
	goto a
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 4
	ap = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = ap
	aq = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = aq
	ar = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = ar
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = P
	goto a
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 3
	am = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = am
	an = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = an
	ao = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = ao
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = O
	goto a
c:
	switch e + -257 {
	case 0:
		goto x
	case 1:
		goto G
	case 2:
		goto E
	case 3:
		goto C
	case 4:
		goto u
	case 5:
		goto z
	case 6:
		goto y
	case 7:
		goto A
	default:
	}
	switch e + -386 {
	case 0:
		goto F
	case 1:
		goto D
	case 2:
		goto B
	default:
		goto a
	}
H:
	l = 10
	goto I
v:
	q = 10
	goto w
o:
	s = 1
	goto p
q:
	x = base.B2i32(t != 0) & base.B2i32(g < 0)
	if x != 0 {
		goto J
	}
	F = g
K:
	bh = Fn52374(m, F, c+8, c+95)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	G = bh
	y = x
	goto t
r:
	E = C
	goto s
J:
	F = 9223372036854775807
	goto K
}
func Fn26711(m *base.Module, l0 int32) {
	a := m.M
	var n, c, o, g, q, r, h, b, s, t, e, k, w, x, y, d i
	var z, f, A, l, B, C, D, E, F, G, H, J i
	var K j
	_, _ = z, B
	n = m.G0
	c = n - 32
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if -1 < o {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if g == q {
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, v(u(l0))+8))
	b = Fn26713(m, c+8, r, h, h+g<<2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+12))
	e = *I(p.Add(a, v(u(l0))+4))
	if e < 0 {
		goto d
	}
	k = e
e:
	if 4 < u(k) {
		goto f
	}
	if -1 < e {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, w)
	a = m.M
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	z = base.B2i32(d < 0)
	if d < 0 {
		goto h
	}
	f = b + 8
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if d < 0 {
		goto j
	}
	l = d
k:
	B = Fn26713(m, l0, x, f, f+l<<2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
l:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if -1 < H {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn9058(m, J)
	a = m.M
a:
	m.G0 = c + 32
	return
b:
	return
c:
	E = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if -1 < F {
		goto m
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn9058(m, G)
	a = m.M
m:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto b
f:
	Fn26714(m, l0, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	goto l
d:
	k = t
	goto e
h:
	f = y
	goto i
j:
	l = A
	goto k
}
func Fn26712(m *base.Module, l0 int32) {
	a := m.M
	var n, c, o, g, q, r, h, b, s, t, e, k, w, x, y, d i
	var z, f, A, l, B, C, D, E, F, G, H, J i
	var K j
	_, _ = z, B
	n = m.G0
	c = n - 32
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if -1 < o {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if g == q {
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, v(u(l0))+8))
	b = Fn26715(m, c+8, r, h, h+g<<2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+12))
	e = *I(p.Add(a, v(u(l0))+4))
	if e < 0 {
		goto d
	}
	k = e
e:
	if 4 < u(k) {
		goto f
	}
	if -1 < e {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, w)
	a = m.M
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	z = base.B2i32(d < 0)
	if d < 0 {
		goto h
	}
	f = b + 8
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if d < 0 {
		goto j
	}
	l = d
k:
	B = Fn26715(m, l0, x, f, f+l<<2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
l:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if -1 < H {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn9058(m, J)
	a = m.M
a:
	m.G0 = c + 32
	return
b:
	return
c:
	E = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if -1 < F {
		goto m
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn9058(m, G)
	a = m.M
m:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto b
f:
	Fn26716(m, l0, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	goto l
d:
	k = t
	goto e
h:
	f = y
	goto i
j:
	l = A
	goto k
}
func Fn27309(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, c, l, n, o, e, q, r, s, t, w, x, y, f, z i
	var A, g, C i
	var h, D j
	d = 0
	k = m.G0
	c = k - 112
	m.G0 = c
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1440, 8)))
	*J(p.Add(a, v(u(l0))+1440)) = h & -2049
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(d)
	*I(p.Add(a, v(u(c))+24)) = 80
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+12)) = c + 29
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 220, 4)))
	m.T0[n].(func(*base.Module, i, i, i, i))(m, l1, l0, c+12, 8208)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+1440)) = h
	e = Fn11009(m, c+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+12))
	s = Fn9478(m, e)
	a = m.M
	t = Fn52155(m, r, e, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	A = i(*B(p.Add(a, v(u(c))+28)))
	if A != 1 {
		goto b
	}
	g = 0
	*I(p.Add(a, v(u(c))+24)) = g
	*B(p.Add(a, v(u(c))+28)) = b(g)
	C = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, C)
	a = m.M
b:
	m.G0 = c + 112
	return t
a:
	x = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if y != 1 {
		goto c
	}
	f = 0
	*I(p.Add(a, v(u(c))+24)) = f
	*B(p.Add(a, v(u(c))+28)) = b(f)
	z = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, z)
	a = m.M
c:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	return 0
}
func Fn27439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, n, f, D, o, E, F, G, H, K, q, b, g, L, N, O i
	var P, r, Q, R, S, T, d, h, U, s, t, w, x, y, e, k i
	var V, l, W, X, Y, z, c i
	var A j
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4)))
	if C == 0 {
		o = l2
		goto i
	}
	n = l2
j:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 184, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 144, 4)))
	if D != 0 {
		n = f
		goto j
	}
	o = f
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 140, 4)))
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 352, 4)))
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 100, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 20, 1))))
	if K&64 != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 528, 4)))
	if q == 0 {
		goto a
	}
	b = q
k:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4)))
	if g == 0 {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 672, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	if O == 2 {
		goto l
	}
	r = *I(p.Add(a, v(u(b))+112))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 672, 4)))
	S = m.T0[R].(func(*base.Module, i) i)(m, r)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	if S != 1 {
		goto b
	}
l:
	d = 1
	h = *I(p.Add(a, v(u(b))+12))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 72, 4)))
	if U == 0 {
		goto m
	}
	e = 7
e:
	if e == 1 {
		c = d
		goto c
	}
	if e == 7 {
		c = d
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 224, 4)))
	if k == 0 {
		goto f
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 100, 4)))
	if V != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 104, 4)))
	if l == 0 {
		goto f
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 1))))
	if W != 0 {
		c = d
		goto c
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 36, 4)))
	if X == 0 {
		goto b
	}
f:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1393, 1))))
	if Y&8 != 0 {
		c = d
		goto c
	}
b:
	z = *I(p.Add(a, u(b)))
	if z != 0 {
		b = z
		goto k
	}
a:
	c = 0
c:
	return c
d:
	return 0
m:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 224, 4)))
	if s == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 100, 4)))
	if t == 0 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 36, 4)))
	if w != 0 {
		y = w
		goto h
	}
g:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1392, 8)))
	if base.B2i32(A&1024 == 0) == 0 {
		goto n
	}
	e = 6
	goto e
h:
	e = y
	goto e
n:
	if A&32768 == 0 {
		goto o
	}
	x = 1
p:
	y = x
	goto h
o:
	x = 7
	goto p
}
func Fn28199(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, f, c, d, k, e, l, g, n, r, s, t, w, x, o i
	var y, q, z, A, C i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if h == 0 {
		goto c
	}
	j = *I(p.Add(a, v(u(l0))+52))
	f = j
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if c == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if d == k {
		goto e
	}
	e = k + -92
f:
	l = e + 88
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = 0
	*I(p.Add(a, u(l))) = n
	if g == n {
		goto g
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	m.T0[s].(func(*base.Module, i))(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
g:
	w = Fn17281(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if d != w {
		e = e + -92
		goto f
	}
e:
	*I(p.Add(a, v(u(c))+4)) = d
a:
	o = f + 4
	if o != j+h<<2 {
		f = o
		goto d
	}
c:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))))
	if y != 1 {
		goto h
	}
	q = 0
	*I(p.Add(a, v(u(l0))+76)) = q
	*B(p.Add(a, v(u(l0))+80)) = b(q)
	z = *I(p.Add(a, v(u(l0))+64))
	Fn9058(m, z)
	a = m.M
	*J(p.Add(a, v(u(l0))+64)) = 0
h:
	A = *I(p.Add(a, v(u(l0))+56))
	if A == 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+56)) = 0
i:
	C = *I(p.Add(a, v(u(l0))+40))
	if C == 0 {
		goto j
	}
	*I(p.Add(a, v(u(l0))+40)) = 0
j:
	return l0
b:
	return 0
}
func Fn28321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, g, n, o, e, q, r, h, s, t, d, w, x, y, z i
	var A, C, D, E, c i
	var f j
	l = m.G0
	b = l - 48
	m.G0 = b
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = f
	*J(p.Add(a, v(u(b))+32)) = f
	g = base.I32_wrap_i64(f)
	n = Fn28319(m, l0, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if e != 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(b))) = 774517
	Fn52178(m, 1305, 0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	c = 1
a:
	m.G0 = b + 48
	return c
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5844, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 204, 4)))
	if 2 < u(h+-2) {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 14841520, 4)))
	*I(p.Add(a, v(u(b))+16)) = s
	Fn52178(m, 1399, 0, b+16)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		c = 1
		goto a
	}
b:
	return 0
d:
	d = Fn14692(m, l0, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+v(k[3])))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = y
	z = *I(p.Add(a, v(u(l0))+v(k[4])))
	if z != 2 {
		c = d
		goto a
	}
	A = i(*B(p.Add(a, v(u(l0))+1442)))
	if A&4 == 0 {
		c = d
		goto a
	}
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18379848), 4)))))
	if C == 1 {
		c = d
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+v(k[3])))
	Fn22836(m, D+320, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	c = d
	goto a
}
func Fn28331(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, b, q, r, s, t i
	var w, x, y, z, A, B, C, D, E, F, G, H, J, K, L, N i
	var O i
	c = Fn28764(m, l2, 1534354, 7)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn26877(m, l1, l2, l0+64, l0+72)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn28764(m, l2, 1530220, 8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	Fn26873(m, l1, l2, h, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn9813(m, l2, 32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+108))
	b = o << 3
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 10831680, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 10831684, 4)))
	s = Fn28764(m, l2, q, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn9813(m, l2, 32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+104))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y<<3)), 10831696, 4)))
	A = Fn28764(m, l2, z, 6)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn28764(m, l2, 1531814, 4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+20))
	F = *I(p.Add(a, v(u(l0))+24))
	Fn26873(m, l1, l2, E, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn28764(m, l2, 1529463, 14)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+28))
	L = *I(p.Add(a, v(u(l0))+32))
	N = Fn28764(m, l2, K, L)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		return (C | (A | (w | (s | (l | (c | f))))) | H | N) & 1
	}
a:
	return 0
}
func Fn28416(m *base.Module, l0 int32) {
	a := m.M
	var j, B, k, l, e, b, n, o, q, f, g, C, D, r, E, F i
	var G, H, J, K, L, N, s, d, O, P, t, w, Q, R, S, T i
	var U, V, W, X, x, c, h, y, z, Y, A, Z i
	j = 0
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	l = (B - k) >> 2
	e = k
	b = j
	n = j
b:
	o = 1
	q = b << (uint(o) % 32)
	f = q + 2
	g = q | o
	if u(l) <= u(g) {
		d = n
		goto c
	}
	C = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	r = 2
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e+b<<(uint(r)%32))), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e+g<<(uint(r)%32))), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	J = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	L = m.T0[K].(func(*base.Module, i, i, i) i)(m, D, F, H)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 < L {
		goto d
	}
	s = b
e:
	d = s
c:
	if u(l) <= u(f) {
		c = d
		goto f
	}
	O = *I(p.Add(a, v(u(l0))+4))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	t = *I(p.Add(a, v(u(l0))+8))
	w = 2
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(t+d<<(uint(w)%32))), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(t+f<<(uint(w)%32))), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	U = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	W = m.T0[V].(func(*base.Module, i, i, i) i)(m, P, R, T)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 < W {
		goto g
	}
	x = d
h:
	c = x
f:
	if c != b {
		h = *I(p.Add(a, v(u(l0))+8))
		y = 2
		z = h + b<<(uint(y)%32)
		Y = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
		A = h + c<<(uint(y)%32)
		Z = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
		*I(p.Add(a, u(z))) = Z
		*I(p.Add(a, u(A))) = Y
		e = h
		b = c
		n = c
		goto b
	}
i:
	return
a:
	return
d:
	s = g
	goto e
g:
	x = f
	goto h
	goto i
}
func Fn28570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, k, l, n, o, q, r, d i
	var s, t j
	_ = n
	e = m.G0
	b = e - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = l0
	*I(p.Add(a, v(u(b))+36)) = l2
	*I(p.Add(a, v(u(b))+32)) = l3
	*I(p.Add(a, v(u(b))+28)) = l4
	*I(p.Add(a, v(u(b))+24)) = 10835244
	*I(p.Add(a, v(u(b))+20)) = 15968
	c = Fn9012(m, 20)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b + 32
	*I(p.Add(a, v(u(c))+12)) = b + 36
	*I(p.Add(a, v(u(c))+8)) = b + 40
	*I(p.Add(a, v(u(c))+4)) = b + 28
	*I(p.Add(a, u(c))) = b + 44
	*I(p.Add(a, v(u(b))+12)) = c
	g = Fn28545(m, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	Fn9018(m, c, 20)
	a = m.M
	d = g
d:
	m.G0 = b + 48
	return d
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	if l == 0 {
		goto f
	}
	m.ExcPending = 1
	goto a
c:
	k = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 20)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto b
f:
	m.G0 = b
	n = Fn9042(m, i(t))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 1
	goto d
e:
	return 0
}
func Fn28751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, k, r, s, t, w, l, x, d, y, e, n, z, A, g i
	var C, D, h, o, q, f i
	j = 1
	c = l1&-8 + 8
	if u(c) <= u(l1) {
		f = j
		goto a
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if l2 == 0 {
		goto f
	}
	if k&1 == 0 {
		goto g
	}
f:
	r = *I(p.Add(a, v(u(l0))+12))
	if u(r) < u(c) {
		goto h
	}
	s = *I(p.Add(a, u(l0)))
	o = s
i:
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o+l1)), 0, 1))) = b(q)
	f = q
a:
	return f
b:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, u(l0))) = h
	o = h
	goto i
c:
	d = Fn52206(m, c, 16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if d == 0 {
		f = j
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	if u(e) <= u(l1|7) {
		goto j
	}
	n = 0
	*I(p.Add(a, v(u(l0))+4)) = n
	g = n
e:
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 1))) = b(C)
	D = 1
	*B(p.Add(a, v(u(l0))+16)) = b(D)
	h = d
	goto b
g:
	*I(p.Add(a, v(u(l0))+12)) = 0
	goto c
h:
	if k&1 == 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18366836, 4)))
	w = *I(p.Add(a, u(l0)))
	l = Fn52207(m, t, w, c, 16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	if l != 0 {
		h = l
		goto b
	}
	f = 1
	goto a
d:
	return 0
j:
	if e == 0 {
		g = 0
		goto e
	}
	if e == 0 {
		goto k
	}
	z = *I(p.Add(a, u(l0)))
	base.MemoryCopy(m, d, z, e)
k:
	A = *I(p.Add(a, v(u(l0))+4))
	g = A
	goto e
}
func Fn28910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, e, f, g, r, s, h, l, t, w, d, c, x, y, z i
	var A, n, B, C, D, E, o, F, G, H i
	var J j
	q = m.G0
	b = q - 16
	m.G0 = b
	e = 10838892
	f = 16046
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if g == r {
		d = e
		c = f
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if 5 < u(h) {
		d = e
		c = f
		goto a
	}
	l = h << 2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 10839152, 4)))
	w = *I(p.Add(a, v(u(l))+v(k[5])))
	d = t
	c = w
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	*I(p.Add(a, v(u(b))+8)) = c
	x = m.T0[c].(func(*base.Module, i, i, i, i) i)(m, b, l0, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	E = *I(p.Add(a, v(u(b))+12))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if o == 0 {
		goto d
	}
	F = *I(p.Add(a, u(b)))
	m.T0[o].(func(*base.Module, i))(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
d:
	m.G0 = b + 16
	return x
c:
	z = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if n == 0 {
		goto f
	}
	B = *I(p.Add(a, u(b)))
	m.T0[n].(func(*base.Module, i))(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
f:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
b:
	return 0
g:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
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
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn29087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, f, g, h, s, t, w, k, x, l, y, z, A, n, C i
	var D, E, F, o, G, c, H, q, K, L, N, r i
	var O j
	_, _ = L, N
	d = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	g = (e+f)<<(uint(d)%32) + 14
	h = Fn13858(m, l0+4, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h == 0 {
		r = d
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if w != 1 {
		goto c
	}
	k = 0
	*I(p.Add(a, v(u(l1))+12)) = k
	*B(p.Add(a, v(u(l1))+16)) = b(k)
	x = *I(p.Add(a, u(l1)))
	Fn9058(m, x)
	a = m.M
c:
	l = 0
	*B(p.Add(a, v(u(l1))+16)) = b(l)
	*I(p.Add(a, v(u(l1))+12)) = g
	*I(p.Add(a, u(l1))) = h
	*I(p.Add(a, v(u(l1))+8)) = t
	*I(p.Add(a, v(u(l1))+4)) = l
	y = Fn28764(m, l1, 792306, 20)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, u(l2)))
	n = 0
	Fn26823(m, l0, l1, A, e, n, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn9813(m, l1, 46)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, u(l3)))
	o = 0
	Fn26823(m, l0, l1, F, f, o, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	O = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, i(0), i(14770832), 8))), base.Ui64(j(1))))
	c = l0 + 3128
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if H&15 != 0 {
		goto d
	}
	q = 0
	K = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(q), base.Ui32(i(10))))
	if K == q {
		goto e
	}
d:
	L = Fn9547(m, c, 0)
	a = m.M
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6184, 8))) = O + 1
	N = Fn9550(m, c)
	a = m.M
	r = y | D
b:
	return r
a:
	return 0
}
func Fn29675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var t, f, b, u, a, v, g, w, x, h, j, k, y, z, A, c i
	var l, n, o, B, C, D, d, q, r, s, E, F, G, e i
	t = m.G0
	f = 160
	b = t - f
	m.G0 = b
	u = m.G0
	a = u - f
	m.G0 = a
	v = Fn29673(m, l4, l1, l0)
	g = Fn29673(m, l4, l2, l1)
	if v != 0 {
		if g == 0 {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l1, i(160))
			base.MemoryCopy(m, l1, a, i(160))
			x = Fn29673(m, l4, l2, l1)
			if x == 0 {
			} else {
				base.MemoryCopy(m, a, l1, i(160))
				base.MemoryCopy(m, l1, l2, i(160))
				base.MemoryCopy(m, l2, a, i(160))
			}
		} else {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
		}
	} else {
		if g == 0 {
		} else {
			base.MemoryCopy(m, a, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
			w = Fn29673(m, l4, l1, l0)
			if w == 0 {
			} else {
				base.MemoryCopy(m, a, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, a, i(160))
			}
		}
	}
	m.G0 = a + 160
	h = 36
	j = l3 + h
	k = l2 + h
	y = Fn29683(m, j, k)
	if y == 0 {
		z = Fn29684(m, j, k)
		if z != 0 {
			A = Fn29685(m, l3, l2)
			c = A
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, b, l2, i(160))
		base.MemoryCopy(m, l2, l3, i(160))
		base.MemoryCopy(m, l3, b, i(160))
		l = 36
		n = l2 + l
		o = l1 + l
		B = Fn29683(m, n, o)
		if B == 0 {
			C = Fn29684(m, n, o)
			if C != 0 {
				D = Fn29685(m, l2, l1)
				d = D
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, b, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, b, i(160))
			q = 36
			r = l1 + q
			s = l0 + q
			E = Fn29683(m, r, s)
			if E == 0 {
				F = Fn29684(m, r, s)
				if F != 0 {
					G = Fn29685(m, l1, l0)
					e = G
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, b, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, b, i(160))
			}
		}
	}
	m.G0 = b + 160
	return
}
func Fn29715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var t, f, b, u, a, v, g, w, x, h, j, k, y, z, A, c i
	var l, n, o, B, C, D, d, q, r, s, E, F, G, e i
	t = m.G0
	f = 160
	b = t - f
	m.G0 = b
	u = m.G0
	a = u - f
	m.G0 = a
	v = Fn29713(m, l4, l1, l0)
	g = Fn29713(m, l4, l2, l1)
	if v != 0 {
		if g == 0 {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l1, i(160))
			base.MemoryCopy(m, l1, a, i(160))
			x = Fn29713(m, l4, l2, l1)
			if x == 0 {
			} else {
				base.MemoryCopy(m, a, l1, i(160))
				base.MemoryCopy(m, l1, l2, i(160))
				base.MemoryCopy(m, l2, a, i(160))
			}
		} else {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
		}
	} else {
		if g == 0 {
		} else {
			base.MemoryCopy(m, a, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
			w = Fn29713(m, l4, l1, l0)
			if w == 0 {
			} else {
				base.MemoryCopy(m, a, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, a, i(160))
			}
		}
	}
	m.G0 = a + 160
	h = 100
	j = l3 + h
	k = l2 + h
	y = Fn29683(m, j, k)
	if y == 0 {
		z = Fn29684(m, j, k)
		if z != 0 {
			A = Fn29723(m, l3, l2)
			c = A
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, b, l2, i(160))
		base.MemoryCopy(m, l2, l3, i(160))
		base.MemoryCopy(m, l3, b, i(160))
		l = 100
		n = l2 + l
		o = l1 + l
		B = Fn29683(m, n, o)
		if B == 0 {
			C = Fn29684(m, n, o)
			if C != 0 {
				D = Fn29723(m, l2, l1)
				d = D
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, b, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, b, i(160))
			q = 100
			r = l1 + q
			s = l0 + q
			E = Fn29683(m, r, s)
			if E == 0 {
				F = Fn29684(m, r, s)
				if F != 0 {
					G = Fn29723(m, l1, l0)
					e = G
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, b, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, b, i(160))
			}
		}
	}
	m.G0 = b + 160
	return
}
func Fn30118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var t, f, b, u, a, v, g, w, x, h, j, k, y, z, A, c i
	var l, n, o, B, C, D, d, q, r, s, E, F, G, e i
	t = m.G0
	f = 160
	b = t - f
	m.G0 = b
	u = m.G0
	a = u - f
	m.G0 = a
	v = Fn30116(m, l4, l1, l0)
	g = Fn30116(m, l4, l2, l1)
	if v != 0 {
		if g == 0 {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l1, i(160))
			base.MemoryCopy(m, l1, a, i(160))
			x = Fn30116(m, l4, l2, l1)
			if x == 0 {
			} else {
				base.MemoryCopy(m, a, l1, i(160))
				base.MemoryCopy(m, l1, l2, i(160))
				base.MemoryCopy(m, l2, a, i(160))
			}
		} else {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
		}
	} else {
		if g == 0 {
		} else {
			base.MemoryCopy(m, a, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
			w = Fn30116(m, l4, l1, l0)
			if w == 0 {
			} else {
				base.MemoryCopy(m, a, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, a, i(160))
			}
		}
	}
	m.G0 = a + 160
	h = 36
	j = l3 + h
	k = l2 + h
	y = Fn29683(m, j, k)
	if y == 0 {
		z = Fn29684(m, j, k)
		if z != 0 {
			A = Fn30126(m, l3, l2)
			c = A
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, b, l2, i(160))
		base.MemoryCopy(m, l2, l3, i(160))
		base.MemoryCopy(m, l3, b, i(160))
		l = 36
		n = l2 + l
		o = l1 + l
		B = Fn29683(m, n, o)
		if B == 0 {
			C = Fn29684(m, n, o)
			if C != 0 {
				D = Fn30126(m, l2, l1)
				d = D
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, b, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, b, i(160))
			q = 36
			r = l1 + q
			s = l0 + q
			E = Fn29683(m, r, s)
			if E == 0 {
				F = Fn29684(m, r, s)
				if F != 0 {
					G = Fn30126(m, l1, l0)
					e = G
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, b, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, b, i(160))
			}
		}
	}
	m.G0 = b + 160
	return
}
func Fn30153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var t, f, b, u, a, v, g, w, x, h, j, k, y, z, A, c i
	var l, n, o, B, C, D, d, q, r, s, E, F, G, e i
	t = m.G0
	f = 160
	b = t - f
	m.G0 = b
	u = m.G0
	a = u - f
	m.G0 = a
	v = Fn30151(m, l4, l1, l0)
	g = Fn30151(m, l4, l2, l1)
	if v != 0 {
		if g == 0 {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l1, i(160))
			base.MemoryCopy(m, l1, a, i(160))
			x = Fn30151(m, l4, l2, l1)
			if x == 0 {
			} else {
				base.MemoryCopy(m, a, l1, i(160))
				base.MemoryCopy(m, l1, l2, i(160))
				base.MemoryCopy(m, l2, a, i(160))
			}
		} else {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
		}
	} else {
		if g == 0 {
		} else {
			base.MemoryCopy(m, a, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
			w = Fn30151(m, l4, l1, l0)
			if w == 0 {
			} else {
				base.MemoryCopy(m, a, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, a, i(160))
			}
		}
	}
	m.G0 = a + 160
	h = 100
	j = l3 + h
	k = l2 + h
	y = Fn29683(m, j, k)
	if y == 0 {
		z = Fn29684(m, j, k)
		if z != 0 {
			A = Fn30161(m, l3, l2)
			c = A
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, b, l2, i(160))
		base.MemoryCopy(m, l2, l3, i(160))
		base.MemoryCopy(m, l3, b, i(160))
		l = 100
		n = l2 + l
		o = l1 + l
		B = Fn29683(m, n, o)
		if B == 0 {
			C = Fn29684(m, n, o)
			if C != 0 {
				D = Fn30161(m, l2, l1)
				d = D
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, b, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, b, i(160))
			q = 100
			r = l1 + q
			s = l0 + q
			E = Fn29683(m, r, s)
			if E == 0 {
				F = Fn29684(m, r, s)
				if F != 0 {
					G = Fn30161(m, l1, l0)
					e = G
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, b, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, b, i(160))
			}
		}
	}
	m.G0 = b + 160
	return
}
func Fn30256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, o, q, b, r, s, t, c, w, x, y, z, A, B, C, E i
	var F, G, H, K, L, N, O, P, Q, R, e i
	var S, T, f, U, V, g, h, W, X, j, Y, Z, k, l, aa d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = w, x, y, z, A, B, C, E, F, G, H, K, L, N, O, P
	_, _ = Q, R
	if 2 < u(l3) {
		h = d(0)
	} else {
		switch l3 {
		default:
			q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			b = q
		case 1:
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
			b = n
		case 2:
			o = Fn30263(m, l0)
			a = m.M
			b = o
		}
		S = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
		T = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
		f = base.F64_sub(S, T)
		U = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
		V = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
		g = base.F64_sub(U, V)
		h = base.F64_add(base.F64_mul(f, f), base.F64_mul(g, g))
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 80, 8))) = h
	if u(l4) < 3 {
		switch l4 {
		default:
			t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
			c = t
		case 1:
			r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
			c = r
		case 2:
			s = Fn30263(m, l1)
			a = m.M
			c = s
		}
		W = *D(p.Add(a, u(l5)))
		X = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		j = base.F64_sub(W, X)
		Y = *D(p.Add(a, v(u(l5))+8))
		Z = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		k = base.F64_sub(Y, Z)
		l = base.F64_add(base.F64_mul(j, j), base.F64_mul(k, k))
		*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 136, 8))) = l
		if 2 < u(l3) {
		} else {
			aa = *D(p.Add(a, v(u(l5))+80))
			if base.F64_lt(aa, l) == 0 {
				switch l3 + -1 {
				default:
					K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					H = Fn30263(m, l0)
					a = m.M
				}
				switch l3 {
				default:
					O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					N = Fn30263(m, l0)
					a = m.M
				}
				switch l4 {
				default:
					R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					Q = Fn30263(m, l1)
					a = m.M
				}
			} else {
				switch l4 + -1 {
				default:
					y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					x = Fn30263(m, l1)
					a = m.M
				}
				switch l4 {
				default:
					B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					A = Fn30263(m, l1)
					a = m.M
				}
				switch l3 {
				default:
					F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					E = Fn30263(m, l0)
					a = m.M
				}
			}
		}
	} else {
		*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 136, 8))) = 0
	}
	e = 4
	*I(p.Add(a, v(u(l5))+88)) = e
	*I(p.Add(a, v(u(l5))+32)) = e
	return
}
func Fn30257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, o, q, b, r, s, t, c, w, x, y, z, A, B, C, E i
	var F, G, H, K, L, N, O, P, Q, R, e i
	var S, T, f, U, V, g, h, W, X, j, Y, Z, k, l, aa d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = w, x, y, z, A, B, C, E, F, G, H, K, L, N, O, P
	_, _ = Q, R
	if 2 < u(l3) {
		h = d(0)
	} else {
		switch l3 {
		default:
			q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			b = q
		case 1:
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
			b = n
		case 2:
			o = Fn30263(m, l0)
			a = m.M
			b = o
		}
		S = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
		T = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
		f = base.F64_sub(S, T)
		U = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
		V = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
		g = base.F64_sub(U, V)
		h = base.F64_add(base.F64_mul(f, f), base.F64_mul(g, g))
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 136, 8))) = h
	if u(l4) < 3 {
		switch l4 {
		default:
			t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
			c = t
		case 1:
			r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
			c = r
		case 2:
			s = Fn30263(m, l1)
			a = m.M
			c = s
		}
		W = *D(p.Add(a, u(l5)))
		X = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		j = base.F64_sub(W, X)
		Y = *D(p.Add(a, v(u(l5))+8))
		Z = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		k = base.F64_sub(Y, Z)
		l = base.F64_add(base.F64_mul(j, j), base.F64_mul(k, k))
		*D(p.Add(a, v(u(l5))+80)) = l
		if 2 < u(l3) {
		} else {
			aa = *D(p.Add(a, v(u(l5))+136))
			if base.F64_lt(aa, l) == 0 {
				switch l3 + -1 {
				default:
					K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					H = Fn30263(m, l0)
					a = m.M
				}
				switch l3 {
				default:
					O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					N = Fn30263(m, l0)
					a = m.M
				}
				switch l4 {
				default:
					R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					Q = Fn30263(m, l1)
					a = m.M
				}
			} else {
				switch l4 + -1 {
				default:
					y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					x = Fn30263(m, l1)
					a = m.M
				}
				switch l4 {
				default:
					B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					A = Fn30263(m, l1)
					a = m.M
				}
				switch l3 {
				default:
					F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					E = Fn30263(m, l0)
					a = m.M
				}
			}
		}
	} else {
		*J(p.Add(a, v(u(l5))+80)) = 0
	}
	e = 4
	*I(p.Add(a, v(u(l5))+88)) = e
	*I(p.Add(a, v(u(l5))+32)) = e
	return
}
func Fn30307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var t, f, b, u, a, v, g, w, x, h, j, k, y, z, A, c i
	var l, n, o, B, C, D, d, q, r, s, E, F, G, e i
	t = m.G0
	f = 144
	b = t - f
	m.G0 = b
	u = m.G0
	a = u - f
	m.G0 = a
	v = Fn30305(m, l4, l1, l0)
	g = Fn30305(m, l4, l2, l1)
	if v != 0 {
		if g == 0 {
			base.MemoryCopy(m, a, l0, i(144))
			base.MemoryCopy(m, l0, l1, i(144))
			base.MemoryCopy(m, l1, a, i(144))
			x = Fn30305(m, l4, l2, l1)
			if x == 0 {
			} else {
				base.MemoryCopy(m, a, l1, i(144))
				base.MemoryCopy(m, l1, l2, i(144))
				base.MemoryCopy(m, l2, a, i(144))
			}
		} else {
			base.MemoryCopy(m, a, l0, i(144))
			base.MemoryCopy(m, l0, l2, i(144))
			base.MemoryCopy(m, l2, a, i(144))
		}
	} else {
		if g == 0 {
		} else {
			base.MemoryCopy(m, a, l1, i(144))
			base.MemoryCopy(m, l1, l2, i(144))
			base.MemoryCopy(m, l2, a, i(144))
			w = Fn30305(m, l4, l1, l0)
			if w == 0 {
			} else {
				base.MemoryCopy(m, a, l0, i(144))
				base.MemoryCopy(m, l0, l1, i(144))
				base.MemoryCopy(m, l1, a, i(144))
			}
		}
	}
	m.G0 = a + 144
	h = 36
	j = l3 + h
	k = l2 + h
	y = Fn29683(m, j, k)
	if y == 0 {
		z = Fn29684(m, j, k)
		if z != 0 {
			A = Fn30315(m, l3, l2)
			c = A
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, b, l2, i(144))
		base.MemoryCopy(m, l2, l3, i(144))
		base.MemoryCopy(m, l3, b, i(144))
		l = 36
		n = l2 + l
		o = l1 + l
		B = Fn29683(m, n, o)
		if B == 0 {
			C = Fn29684(m, n, o)
			if C != 0 {
				D = Fn30315(m, l2, l1)
				d = D
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, b, l1, i(144))
			base.MemoryCopy(m, l1, l2, i(144))
			base.MemoryCopy(m, l2, b, i(144))
			q = 36
			r = l1 + q
			s = l0 + q
			E = Fn29683(m, r, s)
			if E == 0 {
				F = Fn29684(m, r, s)
				if F != 0 {
					G = Fn30315(m, l1, l0)
					e = G
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, b, l0, i(144))
				base.MemoryCopy(m, l0, l1, i(144))
				base.MemoryCopy(m, l1, b, i(144))
			}
		}
	}
	m.G0 = b + 144
	return
}
func Fn30340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var t, f, b, u, a, v, g, w, x, h, j, k, y, z, A, c i
	var l, n, o, B, C, D, d, q, r, s, E, F, G, e i
	t = m.G0
	f = 144
	b = t - f
	m.G0 = b
	u = m.G0
	a = u - f
	m.G0 = a
	v = Fn30338(m, l4, l1, l0)
	g = Fn30338(m, l4, l2, l1)
	if v != 0 {
		if g == 0 {
			base.MemoryCopy(m, a, l0, i(144))
			base.MemoryCopy(m, l0, l1, i(144))
			base.MemoryCopy(m, l1, a, i(144))
			x = Fn30338(m, l4, l2, l1)
			if x == 0 {
			} else {
				base.MemoryCopy(m, a, l1, i(144))
				base.MemoryCopy(m, l1, l2, i(144))
				base.MemoryCopy(m, l2, a, i(144))
			}
		} else {
			base.MemoryCopy(m, a, l0, i(144))
			base.MemoryCopy(m, l0, l2, i(144))
			base.MemoryCopy(m, l2, a, i(144))
		}
	} else {
		if g == 0 {
		} else {
			base.MemoryCopy(m, a, l1, i(144))
			base.MemoryCopy(m, l1, l2, i(144))
			base.MemoryCopy(m, l2, a, i(144))
			w = Fn30338(m, l4, l1, l0)
			if w == 0 {
			} else {
				base.MemoryCopy(m, a, l0, i(144))
				base.MemoryCopy(m, l0, l1, i(144))
				base.MemoryCopy(m, l1, a, i(144))
			}
		}
	}
	m.G0 = a + 144
	h = 92
	j = l3 + h
	k = l2 + h
	y = Fn29683(m, j, k)
	if y == 0 {
		z = Fn29684(m, j, k)
		if z != 0 {
			A = Fn30348(m, l3, l2)
			c = A
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, b, l2, i(144))
		base.MemoryCopy(m, l2, l3, i(144))
		base.MemoryCopy(m, l3, b, i(144))
		l = 92
		n = l2 + l
		o = l1 + l
		B = Fn29683(m, n, o)
		if B == 0 {
			C = Fn29684(m, n, o)
			if C != 0 {
				D = Fn30348(m, l2, l1)
				d = D
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, b, l1, i(144))
			base.MemoryCopy(m, l1, l2, i(144))
			base.MemoryCopy(m, l2, b, i(144))
			q = 92
			r = l1 + q
			s = l0 + q
			E = Fn29683(m, r, s)
			if E == 0 {
				F = Fn29684(m, r, s)
				if F != 0 {
					G = Fn30348(m, l1, l0)
					e = G
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, b, l0, i(144))
				base.MemoryCopy(m, l0, l1, i(144))
				base.MemoryCopy(m, l1, b, i(144))
			}
		}
	}
	m.G0 = b + 144
	return
}
func Fn30753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var t, f, b, u, a, v, g, w, x, h, j, k, y, z, A, c i
	var l, n, o, B, C, D, d, q, r, s, E, F, G, e i
	t = m.G0
	f = 160
	b = t - f
	m.G0 = b
	u = m.G0
	a = u - f
	m.G0 = a
	v = Fn30751(m, l4, l1, l0)
	g = Fn30751(m, l4, l2, l1)
	if v != 0 {
		if g == 0 {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l1, i(160))
			base.MemoryCopy(m, l1, a, i(160))
			x = Fn30751(m, l4, l2, l1)
			if x == 0 {
			} else {
				base.MemoryCopy(m, a, l1, i(160))
				base.MemoryCopy(m, l1, l2, i(160))
				base.MemoryCopy(m, l2, a, i(160))
			}
		} else {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
		}
	} else {
		if g == 0 {
		} else {
			base.MemoryCopy(m, a, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
			w = Fn30751(m, l4, l1, l0)
			if w == 0 {
			} else {
				base.MemoryCopy(m, a, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, a, i(160))
			}
		}
	}
	m.G0 = a + 160
	h = 36
	j = l3 + h
	k = l2 + h
	y = Fn29683(m, j, k)
	if y == 0 {
		z = Fn29684(m, j, k)
		if z != 0 {
			A = Fn30761(m, l3, l2)
			c = A
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, b, l2, i(160))
		base.MemoryCopy(m, l2, l3, i(160))
		base.MemoryCopy(m, l3, b, i(160))
		l = 36
		n = l2 + l
		o = l1 + l
		B = Fn29683(m, n, o)
		if B == 0 {
			C = Fn29684(m, n, o)
			if C != 0 {
				D = Fn30761(m, l2, l1)
				d = D
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, b, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, b, i(160))
			q = 36
			r = l1 + q
			s = l0 + q
			E = Fn29683(m, r, s)
			if E == 0 {
				F = Fn29684(m, r, s)
				if F != 0 {
					G = Fn30761(m, l1, l0)
					e = G
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, b, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, b, i(160))
			}
		}
	}
	m.G0 = b + 160
	return
}
func Fn30825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, z, e, f, g, k, l, n, o, q, r, s, t, w i
	var x, A, y i
	var B, C, D, E, F, G, K, L, N j
	c = l1
	b = l3
	for {
		if c == l2 {
			break
		}
		B = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = B
		d = 16
		z = *I(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 4))) = z
		e = 8
		C = *J(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = C
		f = b + 24
		g = 10842776
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = g
		k = 32
		D = *J(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 8))) = D
		l = 40
		E = *J(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8))) = E
		n = b + 48
		*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = g
		o = 10841320
		*I(p.Add(a, u(f))) = o
		q = 56
		F = *J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 8))) = F
		r = 64
		G = *J(p.Add(a, base.MemoryEA(m, v(u(c+r)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 8))) = G
		*I(p.Add(a, u(n))) = o
		s = 72
		K = *J(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+s)), 0, 8))) = K
		t = 80
		L = *J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8))) = L
		w = 88
		N = *J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+w)), 0, 8))) = N
		x = 96
		A = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(b+x)), 0, 2))) = h(A)
		y = 104
		c = c + y
		b = b + y
		continue
		break
	}
	return
}
func Fn31384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, e, n, F, o, q, G, H, f, b, r, ai, aj, K, L, N i
	var O, P, s, g, Q, R, S, T, t, U, ak, h, w, c, x, y i
	var z, al, V, W, X, A, k, Y, Z, aa, ab, B, ac, C, l, ad i
	var ae i
	var am, an, ao, ap, aq, E, ar, as, at d
	var af, au, ag, av, aw, ax, ay j
	ah = m.G0
	e = ah - 32
	m.G0 = e
	if l0 != l1 {
		goto c
	}
	ad = l2
d:
	m.G0 = e + 32
	return ad
c:
	n = (l1 - l0) >> 5
	if n < 2 {
		goto b
	}
	F = i(u(n+-2) >> 1)
	o = F
	q = l0 + F<<5
e:
	if o < 0 {
		goto b
	}
	Fn31386(m, l0, l3, n, q)
	a = m.M
	o = o + -1
	q = q + -32
	goto e
f:
	G = 16
	H = l0 + G
	f = (l1 - l0) >> 5
	b = l1
g:
	if b == l2 {
		goto h
	}
	r = b + 24
	am = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	an = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if base.F64_gt(am, an) == 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aj = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(b))) = aj
	af = *J(p.Add(a, u(r)))
	ae = 24
	K = l0 + ae
	au = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	*J(p.Add(a, u(r))) = au
	L = b + 16
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	av = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, u(L))) = av
	*J(p.Add(a, base.MemoryEA(m, v(u(e+G)), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ae)), 0, 8))) = af
	*I(p.Add(a, u(l0))) = ai
	*J(p.Add(a, u(K))) = af
	*J(p.Add(a, u(H))) = ag
	if f < 2 {
		goto a
	}
	N = i(u(f+-2) >> 1)
	O = l0 - l0
	if N < O>>5 {
		goto a
	}
	P = O >> 4
	s = P + 1
	g = l0 + s<<5
	Q = P + 2
	if f <= Q {
		t = g
		U = s
		goto i
	}
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8)))
	R = base.F64_gt(ao, ap)
	if R != 0 {
		goto j
	}
	S = s
k:
	if R != 0 {
		goto l
	}
	T = 0
m:
	t = g + T
	U = S
i:
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8)))
	E = *D(p.Add(a, v(u(l0))+24))
	if base.F64_gt(aq, E) != 0 {
		goto a
	}
	aw = *J(p.Add(a, v(u(l0))+16))
	ak = *I(p.Add(a, u(l0)))
	w = l0
	x = t
	z = U
	h = w
	c = x
	y = z
n:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = al
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8))) = ax
	V = 24
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(c+V)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+V)), 0, 8))) = ay
	if N < y {
		goto o
	}
	W = 1
	X = y << (uint(W) % 32)
	A = X | W
	k = l0 + A<<5
	Y = X + 2
	if f <= Y {
		B = k
		ac = A
		goto p
	}
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8)))
	as = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 56, 8)))
	Z = base.F64_gt(ar, as)
	if Z != 0 {
		goto q
	}
	aa = A
r:
	if Z != 0 {
		goto s
	}
	ab = 0
t:
	B = k + ab
	ac = aa
p:
	at = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 24, 8)))
	if base.F64_gt(at, E) == 0 {
		w = c
		x = B
		z = ac
		h = w
		c = x
		y = z
		goto n
	}
o:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = E
	*J(p.Add(a, v(u(c))+16)) = aw
	*I(p.Add(a, u(c))) = ak
a:
	b = b + 32
	goto g
b:
	goto f
h:
	C = l1
	l = (l1 - l0) >> 5
u:
	if 1 < l {
		goto v
	}
	ad = b
	goto d
j:
	S = Q
	goto k
l:
	T = 32
	goto m
q:
	aa = Y
	goto r
s:
	ab = 32
	goto t
v:
	Fn31388(m, l0, C, l3, l)
	a = m.M
	C = C + -32
	l = l + -1
	goto u
}
func Fn31502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aK, b, E, e, d, aL, F, aM, aN, G, H, K, aO, L, aP, aQ i
	var N, aR, aS, O, P, Q, R, S, s, T, aT, U, V, t, W, X i
	var aU, w, aV, aW, aX, Y, o, Z, aa, ab, ac, ad, k, ae, af, ag i
	var f, aY, q, x, y, z, c, A, ah, aZ, ai, aj, g, l, a0, ak i
	var a1, a2, al, am, an, a3, ao, a4, a5, ap, a6, a7, aq, ar, as, at i
	var au, B, av, a8, aw, ax, C, ay, az, a9, D, ba, bb, bc, aA, r i
	var aB, aC, aD, aE, aF, n, aG, aH, aI, h, aJ, bd i
	var be, bf, bg, bh, bi, bj j
	aK = m.G0
	b = aK - 32
	m.G0 = b
	if l3 < 2 {
		goto c
	}
	E = i(u(l3+-2) >> 1)
	e = l0 + E*20
	d = l1 + -20
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	F = 4
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	aN = Fn29684(m, aL+F, aM+F)
	a = m.M
	G = *I(p.Add(a, v(u(d))+16))
	H = *I(p.Add(a, v(u(e))+16))
	if aN != 0 {
		goto d
	}
	K = 4
	aO = Fn29683(m, H+K, G+K)
	a = m.M
	f = aO
a:
	if f == 0 {
		goto c
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aY
	be = *J(p.Add(a, base.MemoryEA(m, v(u(l1+-12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = be
	bf = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = bf
	x = d
	z = E
	A = e
	q = x
	y = z
	c = A
e:
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = bg
	ah = 16
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c+ah)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+ah)), 0, 4))) = aZ
	ai = 8
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(c+ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+ai)), 0, 8))) = bh
	if y == 0 {
		goto f
	}
	aj = i(u(y+-1) >> 1)
	g = l0 + aj*20
	l = b + 8
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	ak = 4
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	a2 = Fn29684(m, a0+ak, a1+ak)
	a = m.M
	al = *I(p.Add(a, v(u(l))+16))
	am = *I(p.Add(a, v(u(g))+16))
	if a2 != 0 {
		goto g
	}
	an = 4
	a3 = Fn29683(m, am+an, al+an)
	a = m.M
	h = a3
b:
	if h != 0 {
		x = c
		z = aj
		A = g
		q = x
		y = z
		c = A
		goto e
	}
f:
	bi = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(c))) = bi
	aJ = 16
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aJ)), 0, 4))) = bd
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(b+aJ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = bj
c:
	m.G0 = b + 32
	return
d:
	L = 24
	aP = Fn29687(m, H+L, G+L)
	a = m.M
	if aP == 0 {
		aQ = *I(p.Add(a, v(u(e))+16))
		N = 24
		aR = *I(p.Add(a, v(u(d))+16))
		aS = Fn29606(m, aQ+N, aR+N)
		a = m.M
		f = aS
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	Q = *I(p.Add(a, u(d)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	S = Q + R
	s = 2
	T = 1073741820
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(S)>>(uint(s)%32))&T)), 0, 4)))
	U = 15
	V = 248
	t = aT + S&U*V
	W = *I(p.Add(a, u(e)))
	X = R + W
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(X)>>(uint(s)%32))&T)), 0, 4)))
	w = aU + X&U*V
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if aV != s {
		goto h
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if aW == 2 {
		aX = Fn31489(m, l2, e, d)
		a = m.M
		f = aX
		goto a
	}
h:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	o = 3
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	aa = base.B2i32(Y == o) & base.B2i32(Z == o)
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	ad = base.B2i32(ab != o) | base.B2i32(ac != o)
	if ad != 0 {
		goto i
	}
	if aa == 0 {
		f = 1
		goto a
	}
i:
	if ad&aa != 0 {
		f = 0
		goto a
	}
	k = 1
	ae = base.B2i32(Y == k) & base.B2i32(Z == k)
	af = base.B2i32(ab != k) | base.B2i32(ac != k)
	if af != 0 {
		goto j
	}
	if ae == 0 {
		ag = k
		goto k
	}
j:
	ag = base.B2i32(u(W) < u(Q)) & (af&ae ^ 1)
k:
	f = ag
	goto a
g:
	ao = 24
	a4 = Fn29687(m, am+ao, al+ao)
	a = m.M
	if a4 == 0 {
		a5 = *I(p.Add(a, v(u(g))+16))
		ap = 24
		a6 = *I(p.Add(a, v(u(l))+16))
		a7 = Fn29606(m, a5+ap, a6+ap)
		a = m.M
		h = a7
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	as = *I(p.Add(a, u(l)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 16, 4)))
	au = as + at
	B = 2
	av = 1073741820
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(au)>>(uint(B)%32))&av)), 0, 4)))
	aw = 15
	ax = 248
	C = a8 + au&aw*ax
	ay = *I(p.Add(a, u(g)))
	az = at + ay
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(az)>>(uint(B)%32))&av)), 0, 4)))
	D = a9 + az&aw*ax
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	if ba != B {
		goto l
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 4)))
	if bb == 2 {
		bc = Fn31489(m, l2, g, l)
		a = m.M
		h = bc
		goto b
	}
l:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	r = 3
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 144, 4)))
	aC = base.B2i32(aA == r) & base.B2i32(aB == r)
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 144, 4)))
	aF = base.B2i32(aD != r) | base.B2i32(aE != r)
	if aF != 0 {
		goto m
	}
	if aC == 0 {
		h = 1
		goto b
	}
m:
	if aF&aC != 0 {
		h = 0
		goto b
	}
	n = 1
	aG = base.B2i32(aA == n) & base.B2i32(aB == n)
	aH = base.B2i32(aD != n) | base.B2i32(aE != n)
	if aH != 0 {
		goto n
	}
	if aG == 0 {
		aI = n
		goto o
	}
n:
	aI = base.B2i32(u(ay) < u(as)) & (aH&aG ^ 1)
o:
	h = aI
	goto b
}
func Fn32006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aK, b, E, e, d, aL, F, aM, aN, G, H, K, aO, L, aP, aQ i
	var N, aR, aS, O, P, Q, R, S, s, T, aT, U, V, t, W, X i
	var aU, w, aV, aW, aX, Y, o, Z, aa, ab, ac, ad, k, ae, af, ag i
	var f, aY, q, x, y, z, c, A, ah, aZ, ai, aj, g, l, a0, ak i
	var a1, a2, al, am, an, a3, ao, a4, a5, ap, a6, a7, aq, ar, as, at i
	var au, B, av, a8, aw, ax, C, ay, az, a9, D, ba, bb, bc, aA, r i
	var aB, aC, aD, aE, aF, n, aG, aH, aI, h, aJ, bd i
	var be, bf, bg, bh, bi, bj j
	aK = m.G0
	b = aK - 32
	m.G0 = b
	if l3 < 2 {
		goto c
	}
	E = i(u(l3+-2) >> 1)
	e = l0 + E*20
	d = l1 + -20
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	F = 4
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	aN = Fn29684(m, aL+F, aM+F)
	a = m.M
	G = *I(p.Add(a, v(u(d))+16))
	H = *I(p.Add(a, v(u(e))+16))
	if aN != 0 {
		goto d
	}
	K = 4
	aO = Fn29683(m, H+K, G+K)
	a = m.M
	f = aO
a:
	if f == 0 {
		goto c
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aY
	be = *J(p.Add(a, base.MemoryEA(m, v(u(l1+-12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = be
	bf = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = bf
	x = d
	z = E
	A = e
	q = x
	y = z
	c = A
e:
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = bg
	ah = 16
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c+ah)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+ah)), 0, 4))) = aZ
	ai = 8
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(c+ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+ai)), 0, 8))) = bh
	if y == 0 {
		goto f
	}
	aj = i(u(y+-1) >> 1)
	g = l0 + aj*20
	l = b + 8
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	ak = 4
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	a2 = Fn29684(m, a0+ak, a1+ak)
	a = m.M
	al = *I(p.Add(a, v(u(l))+16))
	am = *I(p.Add(a, v(u(g))+16))
	if a2 != 0 {
		goto g
	}
	an = 4
	a3 = Fn29683(m, am+an, al+an)
	a = m.M
	h = a3
b:
	if h != 0 {
		x = c
		z = aj
		A = g
		q = x
		y = z
		c = A
		goto e
	}
f:
	bi = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(c))) = bi
	aJ = 16
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aJ)), 0, 4))) = bd
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(b+aJ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = bj
c:
	m.G0 = b + 32
	return
d:
	L = 24
	aP = Fn29687(m, H+L, G+L)
	a = m.M
	if aP == 0 {
		aQ = *I(p.Add(a, v(u(e))+16))
		N = 24
		aR = *I(p.Add(a, v(u(d))+16))
		aS = Fn29606(m, aQ+N, aR+N)
		a = m.M
		f = aS
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	Q = *I(p.Add(a, u(d)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	S = Q + R
	s = 2
	T = 1073741820
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(S)>>(uint(s)%32))&T)), 0, 4)))
	U = 15
	V = 248
	t = aT + S&U*V
	W = *I(p.Add(a, u(e)))
	X = R + W
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(X)>>(uint(s)%32))&T)), 0, 4)))
	w = aU + X&U*V
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if aV != s {
		goto h
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if aW == 2 {
		aX = Fn31996(m, l2, e, d)
		a = m.M
		f = aX
		goto a
	}
h:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	o = 3
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	aa = base.B2i32(Y == o) & base.B2i32(Z == o)
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	ad = base.B2i32(ab != o) | base.B2i32(ac != o)
	if ad != 0 {
		goto i
	}
	if aa == 0 {
		f = 1
		goto a
	}
i:
	if ad&aa != 0 {
		f = 0
		goto a
	}
	k = 1
	ae = base.B2i32(Y == k) & base.B2i32(Z == k)
	af = base.B2i32(ab != k) | base.B2i32(ac != k)
	if af != 0 {
		goto j
	}
	if ae == 0 {
		ag = k
		goto k
	}
j:
	ag = base.B2i32(u(W) < u(Q)) & (af&ae ^ 1)
k:
	f = ag
	goto a
g:
	ao = 24
	a4 = Fn29687(m, am+ao, al+ao)
	a = m.M
	if a4 == 0 {
		a5 = *I(p.Add(a, v(u(g))+16))
		ap = 24
		a6 = *I(p.Add(a, v(u(l))+16))
		a7 = Fn29606(m, a5+ap, a6+ap)
		a = m.M
		h = a7
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	as = *I(p.Add(a, u(l)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 16, 4)))
	au = as + at
	B = 2
	av = 1073741820
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(au)>>(uint(B)%32))&av)), 0, 4)))
	aw = 15
	ax = 248
	C = a8 + au&aw*ax
	ay = *I(p.Add(a, u(g)))
	az = at + ay
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(az)>>(uint(B)%32))&av)), 0, 4)))
	D = a9 + az&aw*ax
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	if ba != B {
		goto l
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 4)))
	if bb == 2 {
		bc = Fn31996(m, l2, g, l)
		a = m.M
		h = bc
		goto b
	}
l:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	r = 3
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 144, 4)))
	aC = base.B2i32(aA == r) & base.B2i32(aB == r)
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 144, 4)))
	aF = base.B2i32(aD != r) | base.B2i32(aE != r)
	if aF != 0 {
		goto m
	}
	if aC == 0 {
		h = 1
		goto b
	}
m:
	if aF&aC != 0 {
		h = 0
		goto b
	}
	n = 1
	aG = base.B2i32(aA == n) & base.B2i32(aB == n)
	aH = base.B2i32(aD != n) | base.B2i32(aE != n)
	if aH != 0 {
		goto n
	}
	if aG == 0 {
		aI = n
		goto o
	}
n:
	aI = base.B2i32(u(ay) < u(as)) & (aH&aG ^ 1)
o:
	h = aI
	goto b
}
func Fn32497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aK, b, E, e, d, aL, F, aM, aN, G, H, K, aO, L, aP, aQ i
	var N, aR, aS, O, P, Q, R, S, s, T, aT, U, V, t, W, X i
	var aU, w, aV, aW, aX, Y, o, Z, aa, ab, ac, ad, k, ae, af, ag i
	var f, aY, q, x, y, z, c, A, ah, aZ, ai, aj, g, l, a0, ak i
	var a1, a2, al, am, an, a3, ao, a4, a5, ap, a6, a7, aq, ar, as, at i
	var au, B, av, a8, aw, ax, C, ay, az, a9, D, ba, bb, bc, aA, r i
	var aB, aC, aD, aE, aF, n, aG, aH, aI, h, aJ, bd i
	var be, bf, bg, bh, bi, bj j
	aK = m.G0
	b = aK - 32
	m.G0 = b
	if l3 < 2 {
		goto c
	}
	E = i(u(l3+-2) >> 1)
	e = l0 + E*20
	d = l1 + -20
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	F = 4
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	aN = Fn29684(m, aL+F, aM+F)
	a = m.M
	G = *I(p.Add(a, v(u(d))+16))
	H = *I(p.Add(a, v(u(e))+16))
	if aN != 0 {
		goto d
	}
	K = 4
	aO = Fn29683(m, H+K, G+K)
	a = m.M
	f = aO
a:
	if f == 0 {
		goto c
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aY
	be = *J(p.Add(a, base.MemoryEA(m, v(u(l1+-12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = be
	bf = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = bf
	x = d
	z = E
	A = e
	q = x
	y = z
	c = A
e:
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = bg
	ah = 16
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c+ah)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+ah)), 0, 4))) = aZ
	ai = 8
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(c+ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+ai)), 0, 8))) = bh
	if y == 0 {
		goto f
	}
	aj = i(u(y+-1) >> 1)
	g = l0 + aj*20
	l = b + 8
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	ak = 4
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	a2 = Fn29684(m, a0+ak, a1+ak)
	a = m.M
	al = *I(p.Add(a, v(u(l))+16))
	am = *I(p.Add(a, v(u(g))+16))
	if a2 != 0 {
		goto g
	}
	an = 4
	a3 = Fn29683(m, am+an, al+an)
	a = m.M
	h = a3
b:
	if h != 0 {
		x = c
		z = aj
		A = g
		q = x
		y = z
		c = A
		goto e
	}
f:
	bi = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(c))) = bi
	aJ = 16
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aJ)), 0, 4))) = bd
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(b+aJ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = bj
c:
	m.G0 = b + 32
	return
d:
	L = 24
	aP = Fn29687(m, H+L, G+L)
	a = m.M
	if aP == 0 {
		aQ = *I(p.Add(a, v(u(e))+16))
		N = 24
		aR = *I(p.Add(a, v(u(d))+16))
		aS = Fn29606(m, aQ+N, aR+N)
		a = m.M
		f = aS
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	Q = *I(p.Add(a, u(d)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	S = Q + R
	s = 2
	T = 1073741820
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(S)>>(uint(s)%32))&T)), 0, 4)))
	U = 15
	V = 248
	t = aT + S&U*V
	W = *I(p.Add(a, u(e)))
	X = R + W
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(X)>>(uint(s)%32))&T)), 0, 4)))
	w = aU + X&U*V
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if aV != s {
		goto h
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if aW == 2 {
		aX = Fn32487(m, l2, e, d)
		a = m.M
		f = aX
		goto a
	}
h:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	o = 3
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	aa = base.B2i32(Y == o) & base.B2i32(Z == o)
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	ad = base.B2i32(ab != o) | base.B2i32(ac != o)
	if ad != 0 {
		goto i
	}
	if aa == 0 {
		f = 1
		goto a
	}
i:
	if ad&aa != 0 {
		f = 0
		goto a
	}
	k = 1
	ae = base.B2i32(Y == k) & base.B2i32(Z == k)
	af = base.B2i32(ab != k) | base.B2i32(ac != k)
	if af != 0 {
		goto j
	}
	if ae == 0 {
		ag = k
		goto k
	}
j:
	ag = base.B2i32(u(W) < u(Q)) & (af&ae ^ 1)
k:
	f = ag
	goto a
g:
	ao = 24
	a4 = Fn29687(m, am+ao, al+ao)
	a = m.M
	if a4 == 0 {
		a5 = *I(p.Add(a, v(u(g))+16))
		ap = 24
		a6 = *I(p.Add(a, v(u(l))+16))
		a7 = Fn29606(m, a5+ap, a6+ap)
		a = m.M
		h = a7
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	as = *I(p.Add(a, u(l)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 16, 4)))
	au = as + at
	B = 2
	av = 1073741820
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(au)>>(uint(B)%32))&av)), 0, 4)))
	aw = 15
	ax = 248
	C = a8 + au&aw*ax
	ay = *I(p.Add(a, u(g)))
	az = at + ay
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(az)>>(uint(B)%32))&av)), 0, 4)))
	D = a9 + az&aw*ax
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	if ba != B {
		goto l
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 4)))
	if bb == 2 {
		bc = Fn32487(m, l2, g, l)
		a = m.M
		h = bc
		goto b
	}
l:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	r = 3
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 144, 4)))
	aC = base.B2i32(aA == r) & base.B2i32(aB == r)
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 144, 4)))
	aF = base.B2i32(aD != r) | base.B2i32(aE != r)
	if aF != 0 {
		goto m
	}
	if aC == 0 {
		h = 1
		goto b
	}
m:
	if aF&aC != 0 {
		h = 0
		goto b
	}
	n = 1
	aG = base.B2i32(aA == n) & base.B2i32(aB == n)
	aH = base.B2i32(aD != n) | base.B2i32(aE != n)
	if aH != 0 {
		goto n
	}
	if aG == 0 {
		aI = n
		goto o
	}
n:
	aI = base.B2i32(u(ay) < u(as)) & (aH&aG ^ 1)
o:
	h = aI
	goto b
}
func Fn32643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aK, b, E, e, d, aL, F, aM, aN, G, H, K, aO, L, aP, aQ i
	var N, aR, aS, O, P, Q, R, S, s, T, aT, U, V, t, W, X i
	var aU, w, aV, aW, aX, Y, o, Z, aa, ab, ac, ad, k, ae, af, ag i
	var f, aY, q, x, y, z, c, A, ah, aZ, ai, aj, g, l, a0, ak i
	var a1, a2, al, am, an, a3, ao, a4, a5, ap, a6, a7, aq, ar, as, at i
	var au, B, av, a8, aw, ax, C, ay, az, a9, D, ba, bb, bc, aA, r i
	var aB, aC, aD, aE, aF, n, aG, aH, aI, h, aJ, bd i
	var be, bf, bg, bh, bi, bj j
	aK = m.G0
	b = aK - 32
	m.G0 = b
	if l3 < 2 {
		goto c
	}
	E = i(u(l3+-2) >> 1)
	e = l0 + E*20
	d = l1 + -20
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	F = 4
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	aN = Fn29684(m, aL+F, aM+F)
	a = m.M
	G = *I(p.Add(a, v(u(d))+16))
	H = *I(p.Add(a, v(u(e))+16))
	if aN != 0 {
		goto d
	}
	K = 4
	aO = Fn29683(m, H+K, G+K)
	a = m.M
	f = aO
a:
	if f == 0 {
		goto c
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aY
	be = *J(p.Add(a, base.MemoryEA(m, v(u(l1+-12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = be
	bf = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = bf
	x = d
	z = E
	A = e
	q = x
	y = z
	c = A
e:
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = bg
	ah = 16
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c+ah)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+ah)), 0, 4))) = aZ
	ai = 8
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(c+ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+ai)), 0, 8))) = bh
	if y == 0 {
		goto f
	}
	aj = i(u(y+-1) >> 1)
	g = l0 + aj*20
	l = b + 8
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	ak = 4
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	a2 = Fn29684(m, a0+ak, a1+ak)
	a = m.M
	al = *I(p.Add(a, v(u(l))+16))
	am = *I(p.Add(a, v(u(g))+16))
	if a2 != 0 {
		goto g
	}
	an = 4
	a3 = Fn29683(m, am+an, al+an)
	a = m.M
	h = a3
b:
	if h != 0 {
		x = c
		z = aj
		A = g
		q = x
		y = z
		c = A
		goto e
	}
f:
	bi = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(c))) = bi
	aJ = 16
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aJ)), 0, 4))) = bd
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(b+aJ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = bj
c:
	m.G0 = b + 32
	return
d:
	L = 24
	aP = Fn29687(m, H+L, G+L)
	a = m.M
	if aP == 0 {
		aQ = *I(p.Add(a, v(u(e))+16))
		N = 24
		aR = *I(p.Add(a, v(u(d))+16))
		aS = Fn29606(m, aQ+N, aR+N)
		a = m.M
		f = aS
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	Q = *I(p.Add(a, u(d)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	S = Q + R
	s = 2
	T = 1073741820
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(S)>>(uint(s)%32))&T)), 0, 4)))
	U = 15
	V = 248
	t = aT + S&U*V
	W = *I(p.Add(a, u(e)))
	X = R + W
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(X)>>(uint(s)%32))&T)), 0, 4)))
	w = aU + X&U*V
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if aV != s {
		goto h
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if aW == 2 {
		aX = Fn32634(m, l2, e, d)
		a = m.M
		f = aX
		goto a
	}
h:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	o = 3
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	aa = base.B2i32(Y == o) & base.B2i32(Z == o)
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	ad = base.B2i32(ab != o) | base.B2i32(ac != o)
	if ad != 0 {
		goto i
	}
	if aa == 0 {
		f = 1
		goto a
	}
i:
	if ad&aa != 0 {
		f = 0
		goto a
	}
	k = 1
	ae = base.B2i32(Y == k) & base.B2i32(Z == k)
	af = base.B2i32(ab != k) | base.B2i32(ac != k)
	if af != 0 {
		goto j
	}
	if ae == 0 {
		ag = k
		goto k
	}
j:
	ag = base.B2i32(u(W) < u(Q)) & (af&ae ^ 1)
k:
	f = ag
	goto a
g:
	ao = 24
	a4 = Fn29687(m, am+ao, al+ao)
	a = m.M
	if a4 == 0 {
		a5 = *I(p.Add(a, v(u(g))+16))
		ap = 24
		a6 = *I(p.Add(a, v(u(l))+16))
		a7 = Fn29606(m, a5+ap, a6+ap)
		a = m.M
		h = a7
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	as = *I(p.Add(a, u(l)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 16, 4)))
	au = as + at
	B = 2
	av = 1073741820
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(au)>>(uint(B)%32))&av)), 0, 4)))
	aw = 15
	ax = 248
	C = a8 + au&aw*ax
	ay = *I(p.Add(a, u(g)))
	az = at + ay
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(az)>>(uint(B)%32))&av)), 0, 4)))
	D = a9 + az&aw*ax
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	if ba != B {
		goto l
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 4)))
	if bb == 2 {
		bc = Fn32634(m, l2, g, l)
		a = m.M
		h = bc
		goto b
	}
l:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	r = 3
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 144, 4)))
	aC = base.B2i32(aA == r) & base.B2i32(aB == r)
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 144, 4)))
	aF = base.B2i32(aD != r) | base.B2i32(aE != r)
	if aF != 0 {
		goto m
	}
	if aC == 0 {
		h = 1
		goto b
	}
m:
	if aF&aC != 0 {
		h = 0
		goto b
	}
	n = 1
	aG = base.B2i32(aA == n) & base.B2i32(aB == n)
	aH = base.B2i32(aD != n) | base.B2i32(aE != n)
	if aH != 0 {
		goto n
	}
	if aG == 0 {
		aI = n
		goto o
	}
n:
	aI = base.B2i32(u(ay) < u(as)) & (aH&aG ^ 1)
o:
	h = aI
	goto b
}
func Fn32790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var t, f, b, u, a, v, g, w, x, h, j, k, y, z, A, c i
	var l, n, o, B, C, D, d, q, r, s, E, F, G, e i
	t = m.G0
	f = 160
	b = t - f
	m.G0 = b
	u = m.G0
	a = u - f
	m.G0 = a
	v = Fn32788(m, l4, l1, l0)
	g = Fn32788(m, l4, l2, l1)
	if v != 0 {
		if g == 0 {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l1, i(160))
			base.MemoryCopy(m, l1, a, i(160))
			x = Fn32788(m, l4, l2, l1)
			if x == 0 {
			} else {
				base.MemoryCopy(m, a, l1, i(160))
				base.MemoryCopy(m, l1, l2, i(160))
				base.MemoryCopy(m, l2, a, i(160))
			}
		} else {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
		}
	} else {
		if g == 0 {
		} else {
			base.MemoryCopy(m, a, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
			w = Fn32788(m, l4, l1, l0)
			if w == 0 {
			} else {
				base.MemoryCopy(m, a, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, a, i(160))
			}
		}
	}
	m.G0 = a + 160
	h = 36
	j = l3 + h
	k = l2 + h
	y = Fn29683(m, j, k)
	if y == 0 {
		z = Fn29684(m, j, k)
		if z != 0 {
			A = Fn32798(m, l3, l2)
			c = A
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, b, l2, i(160))
		base.MemoryCopy(m, l2, l3, i(160))
		base.MemoryCopy(m, l3, b, i(160))
		l = 36
		n = l2 + l
		o = l1 + l
		B = Fn29683(m, n, o)
		if B == 0 {
			C = Fn29684(m, n, o)
			if C != 0 {
				D = Fn32798(m, l2, l1)
				d = D
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, b, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, b, i(160))
			q = 36
			r = l1 + q
			s = l0 + q
			E = Fn29683(m, r, s)
			if E == 0 {
				F = Fn29684(m, r, s)
				if F != 0 {
					G = Fn32798(m, l1, l0)
					e = G
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, b, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, b, i(160))
			}
		}
	}
	m.G0 = b + 160
	return
}
func Fn32864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, z, e, f, g, k, l, n, o, q, r, s, t, w i
	var x, A, y i
	var B, C, D, E, F, G, K, L, N j
	c = l1
	b = l3
	for {
		if c == l2 {
			break
		}
		B = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = B
		d = 16
		z = *I(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 4))) = z
		e = 8
		C = *J(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = C
		f = b + 24
		g = 10842776
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = g
		k = 32
		D = *J(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 8))) = D
		l = 40
		E = *J(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8))) = E
		n = b + 48
		*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = g
		o = 10841392
		*I(p.Add(a, u(f))) = o
		q = 56
		F = *J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 8))) = F
		r = 64
		G = *J(p.Add(a, base.MemoryEA(m, v(u(c+r)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 8))) = G
		*I(p.Add(a, u(n))) = o
		s = 72
		K = *J(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+s)), 0, 8))) = K
		t = 80
		L = *J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8))) = L
		w = 88
		N = *J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+w)), 0, 8))) = N
		x = 96
		A = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(b+x)), 0, 2))) = h(A)
		y = 104
		c = c + y
		b = b + y
		continue
		break
	}
	return
}
func Fn33180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, o, q, b, r, s, t, c, w, x, y, z, A, B, C, E i
	var F, G, H, K, L, N, O, P, Q, R, e i
	var S, T, f, U, V, g, h, W, X, j, Y, Z, k, l, aa d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = w, x, y, z, A, B, C, E, F, G, H, K, L, N, O, P
	_, _ = Q, R
	if 2 < u(l3) {
		h = d(0)
	} else {
		switch l3 {
		default:
			q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			b = q
		case 1:
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
			b = n
		case 2:
			o = Fn32953(m, l0)
			a = m.M
			b = o
		}
		S = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
		T = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
		f = base.F64_sub(S, T)
		U = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8)))
		V = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
		g = base.F64_sub(U, V)
		h = base.F64_add(base.F64_mul(f, f), base.F64_mul(g, g))
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 88, 8))) = h
	if u(l4) < 3 {
		switch l4 {
		default:
			t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
			c = t
		case 1:
			r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
			c = r
		case 2:
			s = Fn33194(m, l1)
			a = m.M
			c = s
		}
		W = *D(p.Add(a, v(u(l5))+8))
		X = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		j = base.F64_sub(W, X)
		Y = *D(p.Add(a, v(u(l5))+16))
		Z = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		k = base.F64_sub(Y, Z)
		l = base.F64_add(base.F64_mul(j, j), base.F64_mul(k, k))
		*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 192, 8))) = l
		if 2 < u(l3) {
		} else {
			aa = *D(p.Add(a, v(u(l5))+88))
			if base.F64_lt(aa, l) == 0 {
				switch l3 + -1 {
				default:
					K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					H = Fn32953(m, l0)
					a = m.M
				}
				switch l3 {
				default:
					O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					N = Fn32953(m, l0)
					a = m.M
				}
				switch l4 {
				default:
					R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					Q = Fn33194(m, l1)
					a = m.M
				}
			} else {
				switch l4 + -1 {
				default:
					y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					x = Fn33194(m, l1)
					a = m.M
				}
				switch l4 {
				default:
					B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					A = Fn33194(m, l1)
					a = m.M
				}
				switch l3 {
				default:
					F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					E = Fn32953(m, l0)
					a = m.M
				}
			}
		}
	} else {
		*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 192, 8))) = 0
	}
	e = 4
	*I(p.Add(a, v(u(l5))+144)) = e
	*I(p.Add(a, v(u(l5))+40)) = e
	return
}
func Fn33187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, o, q, b, r, s, t, c, w, x, y, z, A, B, C, E i
	var F, G, H, K, L, N, O, P, Q, R, e i
	var S, T, f, U, V, g, h, W, X, j, Y, Z, k, l, aa d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = w, x, y, z, A, B, C, E, F, G, H, K, L, N, O, P
	_, _ = Q, R
	if 2 < u(l3) {
		h = d(0)
	} else {
		switch l3 {
		default:
			q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			b = q
		case 1:
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
			b = n
		case 2:
			o = Fn33194(m, l0)
			a = m.M
			b = o
		}
		S = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
		T = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
		f = base.F64_sub(S, T)
		U = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8)))
		V = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
		g = base.F64_sub(U, V)
		h = base.F64_add(base.F64_mul(f, f), base.F64_mul(g, g))
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 192, 8))) = h
	if u(l4) < 3 {
		switch l4 {
		default:
			t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
			c = t
		case 1:
			r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
			c = r
		case 2:
			s = Fn32953(m, l1)
			a = m.M
			c = s
		}
		W = *D(p.Add(a, v(u(l5))+8))
		X = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		j = base.F64_sub(W, X)
		Y = *D(p.Add(a, v(u(l5))+16))
		Z = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		k = base.F64_sub(Y, Z)
		l = base.F64_add(base.F64_mul(j, j), base.F64_mul(k, k))
		*D(p.Add(a, v(u(l5))+88)) = l
		if 2 < u(l3) {
		} else {
			aa = *D(p.Add(a, v(u(l5))+192))
			if base.F64_lt(aa, l) == 0 {
				switch l3 + -1 {
				default:
					K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					H = Fn33194(m, l0)
					a = m.M
				}
				switch l3 {
				default:
					O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					N = Fn33194(m, l0)
					a = m.M
				}
				switch l4 {
				default:
					R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					Q = Fn32953(m, l1)
					a = m.M
				}
			} else {
				switch l4 + -1 {
				default:
					y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					x = Fn32953(m, l1)
					a = m.M
				}
				switch l4 {
				default:
					B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					A = Fn32953(m, l1)
					a = m.M
				}
				switch l3 {
				default:
					F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					E = Fn33194(m, l0)
					a = m.M
				}
			}
		}
	} else {
		*J(p.Add(a, v(u(l5))+88)) = 0
	}
	e = 4
	*I(p.Add(a, v(u(l5))+144)) = e
	*I(p.Add(a, v(u(l5))+40)) = e
	return
}
func Fn33260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, o, q, b, r, s, t, c, w, x, y, z, A, B, C, E i
	var F, G, H, K, L, N, O, P, Q, R, e i
	var S, T, f, U, V, g, h, W, X, j, Y, Z, k, l, aa d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = w, x, y, z, A, B, C, E, F, G, H, K, L, N, O, P
	_, _ = Q, R
	if 2 < u(l3) {
		h = d(0)
	} else {
		switch l3 {
		default:
			q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			b = q
		case 1:
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
			b = n
		case 2:
			o = Fn32953(m, l0)
			a = m.M
			b = o
		}
		S = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
		T = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
		f = base.F64_sub(S, T)
		U = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8)))
		V = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
		g = base.F64_sub(U, V)
		h = base.F64_add(base.F64_mul(f, f), base.F64_mul(g, g))
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 88, 8))) = h
	if u(l4) < 3 {
		switch l4 {
		default:
			t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
			c = t
		case 1:
			r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
			c = r
		case 2:
			s = Fn32953(m, l1)
			a = m.M
			c = s
		}
		W = *D(p.Add(a, v(u(l5))+8))
		X = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		j = base.F64_sub(W, X)
		Y = *D(p.Add(a, v(u(l5))+16))
		Z = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		k = base.F64_sub(Y, Z)
		l = base.F64_add(base.F64_mul(j, j), base.F64_mul(k, k))
		*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 192, 8))) = l
		if 2 < u(l3) {
		} else {
			aa = *D(p.Add(a, v(u(l5))+88))
			if base.F64_lt(aa, l) == 0 {
				switch l3 + -1 {
				default:
					K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					H = Fn32953(m, l0)
					a = m.M
				}
				switch l3 {
				default:
					O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					N = Fn32953(m, l0)
					a = m.M
				}
				switch l4 {
				default:
					R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					Q = Fn32953(m, l1)
					a = m.M
				}
			} else {
				switch l4 + -1 {
				default:
					y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					x = Fn32953(m, l1)
					a = m.M
				}
				switch l4 {
				default:
					B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					A = Fn32953(m, l1)
					a = m.M
				}
				switch l3 {
				default:
					F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					E = Fn32953(m, l0)
					a = m.M
				}
			}
		}
	} else {
		*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 192, 8))) = 0
	}
	e = 4
	*I(p.Add(a, v(u(l5))+144)) = e
	*I(p.Add(a, v(u(l5))+40)) = e
	return
}
func Fn33261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, o, q, b, r, s, t, c, w, x, y, z, A, B, C, E i
	var F, G, H, K, L, N, O, P, Q, R, e i
	var S, T, f, U, V, g, h, W, X, j, Y, Z, k, l, aa d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = w, x, y, z, A, B, C, E, F, G, H, K, L, N, O, P
	_, _ = Q, R
	if 2 < u(l3) {
		h = d(0)
	} else {
		switch l3 {
		default:
			q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			b = q
		case 1:
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
			b = n
		case 2:
			o = Fn32953(m, l0)
			a = m.M
			b = o
		}
		S = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
		T = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
		f = base.F64_sub(S, T)
		U = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8)))
		V = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
		g = base.F64_sub(U, V)
		h = base.F64_add(base.F64_mul(f, f), base.F64_mul(g, g))
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 192, 8))) = h
	if u(l4) < 3 {
		switch l4 {
		default:
			t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
			c = t
		case 1:
			r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
			c = r
		case 2:
			s = Fn32953(m, l1)
			a = m.M
			c = s
		}
		W = *D(p.Add(a, v(u(l5))+8))
		X = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		j = base.F64_sub(W, X)
		Y = *D(p.Add(a, v(u(l5))+16))
		Z = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		k = base.F64_sub(Y, Z)
		l = base.F64_add(base.F64_mul(j, j), base.F64_mul(k, k))
		*D(p.Add(a, v(u(l5))+88)) = l
		if 2 < u(l3) {
		} else {
			aa = *D(p.Add(a, v(u(l5))+192))
			if base.F64_lt(aa, l) == 0 {
				switch l3 + -1 {
				default:
					K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					H = Fn32953(m, l0)
					a = m.M
				}
				switch l3 {
				default:
					O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					N = Fn32953(m, l0)
					a = m.M
				}
				switch l4 {
				default:
					R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					Q = Fn32953(m, l1)
					a = m.M
				}
			} else {
				switch l4 + -1 {
				default:
					y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					x = Fn32953(m, l1)
					a = m.M
				}
				switch l4 {
				default:
					B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					A = Fn32953(m, l1)
					a = m.M
				}
				switch l3 {
				default:
					F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					E = Fn32953(m, l0)
					a = m.M
				}
			}
		}
	} else {
		*J(p.Add(a, v(u(l5))+88)) = 0
	}
	e = 4
	*I(p.Add(a, v(u(l5))+144)) = e
	*I(p.Add(a, v(u(l5))+40)) = e
	return
}
func Fn33305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, o, q, b, r, s, t, c, w, x, y, z, A, B, C, E i
	var F, G, H, K, L, N, O, P, Q, R, e i
	var S, T, f, U, V, g, h, W, X, j, Y, Z, k, l, aa d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = w, x, y, z, A, B, C, E, F, G, H, K, L, N, O, P
	_, _ = Q, R
	if 2 < u(l3) {
		h = d(0)
	} else {
		switch l3 {
		default:
			q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			b = q
		case 1:
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
			b = n
		case 2:
			o = Fn33194(m, l0)
			a = m.M
			b = o
		}
		S = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
		T = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
		f = base.F64_sub(S, T)
		U = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8)))
		V = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
		g = base.F64_sub(U, V)
		h = base.F64_add(base.F64_mul(f, f), base.F64_mul(g, g))
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 88, 8))) = h
	if u(l4) < 3 {
		switch l4 {
		default:
			t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
			c = t
		case 1:
			r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
			c = r
		case 2:
			s = Fn33194(m, l1)
			a = m.M
			c = s
		}
		W = *D(p.Add(a, v(u(l5))+8))
		X = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		j = base.F64_sub(W, X)
		Y = *D(p.Add(a, v(u(l5))+16))
		Z = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		k = base.F64_sub(Y, Z)
		l = base.F64_add(base.F64_mul(j, j), base.F64_mul(k, k))
		*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 192, 8))) = l
		if 2 < u(l3) {
		} else {
			aa = *D(p.Add(a, v(u(l5))+88))
			if base.F64_lt(aa, l) == 0 {
				switch l3 + -1 {
				default:
					K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					H = Fn33194(m, l0)
					a = m.M
				}
				switch l3 {
				default:
					O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					N = Fn33194(m, l0)
					a = m.M
				}
				switch l4 {
				default:
					R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					Q = Fn33194(m, l1)
					a = m.M
				}
			} else {
				switch l4 + -1 {
				default:
					y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					x = Fn33194(m, l1)
					a = m.M
				}
				switch l4 {
				default:
					B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					A = Fn33194(m, l1)
					a = m.M
				}
				switch l3 {
				default:
					F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					E = Fn33194(m, l0)
					a = m.M
				}
			}
		}
	} else {
		*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 192, 8))) = 0
	}
	e = 4
	*I(p.Add(a, v(u(l5))+144)) = e
	*I(p.Add(a, v(u(l5))+40)) = e
	return
}
func Fn33306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, o, q, b, r, s, t, c, w, x, y, z, A, B, C, E i
	var F, G, H, K, L, N, O, P, Q, R, e i
	var S, T, f, U, V, g, h, W, X, j, Y, Z, k, l, aa d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = w, x, y, z, A, B, C, E, F, G, H, K, L, N, O, P
	_, _ = Q, R
	if 2 < u(l3) {
		h = d(0)
	} else {
		switch l3 {
		default:
			q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			b = q
		case 1:
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
			b = n
		case 2:
			o = Fn33194(m, l0)
			a = m.M
			b = o
		}
		S = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
		T = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
		f = base.F64_sub(S, T)
		U = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8)))
		V = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
		g = base.F64_sub(U, V)
		h = base.F64_add(base.F64_mul(f, f), base.F64_mul(g, g))
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 192, 8))) = h
	if u(l4) < 3 {
		switch l4 {
		default:
			t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
			c = t
		case 1:
			r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
			c = r
		case 2:
			s = Fn33194(m, l1)
			a = m.M
			c = s
		}
		W = *D(p.Add(a, v(u(l5))+8))
		X = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		j = base.F64_sub(W, X)
		Y = *D(p.Add(a, v(u(l5))+16))
		Z = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		k = base.F64_sub(Y, Z)
		l = base.F64_add(base.F64_mul(j, j), base.F64_mul(k, k))
		*D(p.Add(a, v(u(l5))+88)) = l
		if 2 < u(l3) {
		} else {
			aa = *D(p.Add(a, v(u(l5))+192))
			if base.F64_lt(aa, l) == 0 {
				switch l3 + -1 {
				default:
					K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					H = Fn33194(m, l0)
					a = m.M
				}
				switch l3 {
				default:
					O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					N = Fn33194(m, l0)
					a = m.M
				}
				switch l4 {
				default:
					R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					Q = Fn33194(m, l1)
					a = m.M
				}
			} else {
				switch l4 + -1 {
				default:
					y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					x = Fn33194(m, l1)
					a = m.M
				}
				switch l4 {
				default:
					B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					A = Fn33194(m, l1)
					a = m.M
				}
				switch l3 {
				default:
					F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					E = Fn33194(m, l0)
					a = m.M
				}
			}
		}
	} else {
		*J(p.Add(a, v(u(l5))+88)) = 0
	}
	e = 4
	*I(p.Add(a, v(u(l5))+144)) = e
	*I(p.Add(a, v(u(l5))+40)) = e
	return
}
func Fn33369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, e, n, F, o, q, G, H, f, b, r, ai, aj, K, L, N i
	var O, P, s, g, Q, R, S, T, t, U, ak, h, w, c, x, y i
	var z, al, V, W, X, A, k, Y, Z, aa, ab, B, ac, C, l, ad i
	var ae i
	var am, an, ao, ap, aq, E, ar, as, at d
	var af, au, ag, av, aw, ax, ay j
	ah = m.G0
	e = ah - 32
	m.G0 = e
	if l0 != l1 {
		goto c
	}
	ad = l2
d:
	m.G0 = e + 32
	return ad
c:
	n = (l1 - l0) >> 5
	if n < 2 {
		goto b
	}
	F = i(u(n+-2) >> 1)
	o = F
	q = l0 + F<<5
e:
	if o < 0 {
		goto b
	}
	Fn33371(m, l0, l3, n, q)
	a = m.M
	o = o + -1
	q = q + -32
	goto e
f:
	G = 16
	H = l0 + G
	f = (l1 - l0) >> 5
	b = l1
g:
	if b == l2 {
		goto h
	}
	r = b + 24
	am = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	an = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if base.F64_gt(am, an) == 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aj = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(b))) = aj
	af = *J(p.Add(a, u(r)))
	ae = 24
	K = l0 + ae
	au = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	*J(p.Add(a, u(r))) = au
	L = b + 16
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	av = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, u(L))) = av
	*J(p.Add(a, base.MemoryEA(m, v(u(e+G)), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ae)), 0, 8))) = af
	*I(p.Add(a, u(l0))) = ai
	*J(p.Add(a, u(K))) = af
	*J(p.Add(a, u(H))) = ag
	if f < 2 {
		goto a
	}
	N = i(u(f+-2) >> 1)
	O = l0 - l0
	if N < O>>5 {
		goto a
	}
	P = O >> 4
	s = P + 1
	g = l0 + s<<5
	Q = P + 2
	if f <= Q {
		t = g
		U = s
		goto i
	}
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8)))
	R = base.F64_gt(ao, ap)
	if R != 0 {
		goto j
	}
	S = s
k:
	if R != 0 {
		goto l
	}
	T = 0
m:
	t = g + T
	U = S
i:
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8)))
	E = *D(p.Add(a, v(u(l0))+24))
	if base.F64_gt(aq, E) != 0 {
		goto a
	}
	aw = *J(p.Add(a, v(u(l0))+16))
	ak = *I(p.Add(a, u(l0)))
	w = l0
	x = t
	z = U
	h = w
	c = x
	y = z
n:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = al
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8))) = ax
	V = 24
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(c+V)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+V)), 0, 8))) = ay
	if N < y {
		goto o
	}
	W = 1
	X = y << (uint(W) % 32)
	A = X | W
	k = l0 + A<<5
	Y = X + 2
	if f <= Y {
		B = k
		ac = A
		goto p
	}
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8)))
	as = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 56, 8)))
	Z = base.F64_gt(ar, as)
	if Z != 0 {
		goto q
	}
	aa = A
r:
	if Z != 0 {
		goto s
	}
	ab = 0
t:
	B = k + ab
	ac = aa
p:
	at = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 24, 8)))
	if base.F64_gt(at, E) == 0 {
		w = c
		x = B
		z = ac
		h = w
		c = x
		y = z
		goto n
	}
o:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = E
	*J(p.Add(a, v(u(c))+16)) = aw
	*I(p.Add(a, u(c))) = ak
a:
	b = b + 32
	goto g
b:
	goto f
h:
	C = l1
	l = (l1 - l0) >> 5
u:
	if 1 < l {
		goto v
	}
	ad = b
	goto d
j:
	S = Q
	goto k
l:
	T = 32
	goto m
q:
	aa = Y
	goto r
s:
	ab = 32
	goto t
v:
	Fn33373(m, l0, C, l3, l)
	a = m.M
	C = C + -32
	l = l + -1
	goto u
}
func Fn33443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aK, b, E, e, d, aL, F, aM, aN, G, H, K, aO, L, aP, aQ i
	var N, aR, aS, O, P, Q, R, S, s, T, aT, U, V, t, W, X i
	var aU, w, aV, aW, aX, Y, o, Z, aa, ab, ac, ad, k, ae, af, ag i
	var f, aY, q, x, y, z, c, A, ah, aZ, ai, aj, g, l, a0, ak i
	var a1, a2, al, am, an, a3, ao, a4, a5, ap, a6, a7, aq, ar, as, at i
	var au, B, av, a8, aw, ax, C, ay, az, a9, D, ba, bb, bc, aA, r i
	var aB, aC, aD, aE, aF, n, aG, aH, aI, h, aJ, bd i
	var be, bf, bg, bh, bi, bj j
	aK = m.G0
	b = aK - 32
	m.G0 = b
	if l3 < 2 {
		goto c
	}
	E = i(u(l3+-2) >> 1)
	e = l0 + E*20
	d = l1 + -20
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	F = 4
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	aN = Fn29684(m, aL+F, aM+F)
	a = m.M
	G = *I(p.Add(a, v(u(d))+16))
	H = *I(p.Add(a, v(u(e))+16))
	if aN != 0 {
		goto d
	}
	K = 4
	aO = Fn29683(m, H+K, G+K)
	a = m.M
	f = aO
a:
	if f == 0 {
		goto c
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aY
	be = *J(p.Add(a, base.MemoryEA(m, v(u(l1+-12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = be
	bf = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = bf
	x = d
	z = E
	A = e
	q = x
	y = z
	c = A
e:
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = bg
	ah = 16
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c+ah)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+ah)), 0, 4))) = aZ
	ai = 8
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(c+ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+ai)), 0, 8))) = bh
	if y == 0 {
		goto f
	}
	aj = i(u(y+-1) >> 1)
	g = l0 + aj*20
	l = b + 8
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	ak = 4
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	a2 = Fn29684(m, a0+ak, a1+ak)
	a = m.M
	al = *I(p.Add(a, v(u(l))+16))
	am = *I(p.Add(a, v(u(g))+16))
	if a2 != 0 {
		goto g
	}
	an = 4
	a3 = Fn29683(m, am+an, al+an)
	a = m.M
	h = a3
b:
	if h != 0 {
		x = c
		z = aj
		A = g
		q = x
		y = z
		c = A
		goto e
	}
f:
	bi = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(c))) = bi
	aJ = 16
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aJ)), 0, 4))) = bd
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(b+aJ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = bj
c:
	m.G0 = b + 32
	return
d:
	L = 24
	aP = Fn29687(m, H+L, G+L)
	a = m.M
	if aP == 0 {
		aQ = *I(p.Add(a, v(u(e))+16))
		N = 24
		aR = *I(p.Add(a, v(u(d))+16))
		aS = Fn29606(m, aQ+N, aR+N)
		a = m.M
		f = aS
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	Q = *I(p.Add(a, u(d)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	S = Q + R
	s = 2
	T = 1073741820
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(S)>>(uint(s)%32))&T)), 0, 4)))
	U = 15
	V = 248
	t = aT + S&U*V
	W = *I(p.Add(a, u(e)))
	X = R + W
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(X)>>(uint(s)%32))&T)), 0, 4)))
	w = aU + X&U*V
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if aV != s {
		goto h
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if aW == 2 {
		aX = Fn33430(m, l2, e, d)
		a = m.M
		f = aX
		goto a
	}
h:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	o = 3
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	aa = base.B2i32(Y == o) & base.B2i32(Z == o)
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	ad = base.B2i32(ab != o) | base.B2i32(ac != o)
	if ad != 0 {
		goto i
	}
	if aa == 0 {
		f = 1
		goto a
	}
i:
	if ad&aa != 0 {
		f = 0
		goto a
	}
	k = 1
	ae = base.B2i32(Y == k) & base.B2i32(Z == k)
	af = base.B2i32(ab != k) | base.B2i32(ac != k)
	if af != 0 {
		goto j
	}
	if ae == 0 {
		ag = k
		goto k
	}
j:
	ag = base.B2i32(u(W) < u(Q)) & (af&ae ^ 1)
k:
	f = ag
	goto a
g:
	ao = 24
	a4 = Fn29687(m, am+ao, al+ao)
	a = m.M
	if a4 == 0 {
		a5 = *I(p.Add(a, v(u(g))+16))
		ap = 24
		a6 = *I(p.Add(a, v(u(l))+16))
		a7 = Fn29606(m, a5+ap, a6+ap)
		a = m.M
		h = a7
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	as = *I(p.Add(a, u(l)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 16, 4)))
	au = as + at
	B = 2
	av = 1073741820
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(au)>>(uint(B)%32))&av)), 0, 4)))
	aw = 15
	ax = 248
	C = a8 + au&aw*ax
	ay = *I(p.Add(a, u(g)))
	az = at + ay
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(az)>>(uint(B)%32))&av)), 0, 4)))
	D = a9 + az&aw*ax
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	if ba != B {
		goto l
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 4)))
	if bb == 2 {
		bc = Fn33430(m, l2, g, l)
		a = m.M
		h = bc
		goto b
	}
l:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	r = 3
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 144, 4)))
	aC = base.B2i32(aA == r) & base.B2i32(aB == r)
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 144, 4)))
	aF = base.B2i32(aD != r) | base.B2i32(aE != r)
	if aF != 0 {
		goto m
	}
	if aC == 0 {
		h = 1
		goto b
	}
m:
	if aF&aC != 0 {
		h = 0
		goto b
	}
	n = 1
	aG = base.B2i32(aA == n) & base.B2i32(aB == n)
	aH = base.B2i32(aD != n) | base.B2i32(aE != n)
	if aH != 0 {
		goto n
	}
	if aG == 0 {
		aI = n
		goto o
	}
n:
	aI = base.B2i32(u(ay) < u(as)) & (aH&aG ^ 1)
o:
	h = aI
	goto b
}
func Fn33672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, o, q, b, r, s, t, c, w, x, y, z, A, B, C, E i
	var F, G, H, K, L, N, O, P, Q, R, e i
	var S, T, f, U, V, g, h, W, X, j, Y, Z, k, l, aa d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = w, x, y, z, A, B, C, E, F, G, H, K, L, N, O, P
	_, _ = Q, R
	if 2 < u(l3) {
		h = d(0)
	} else {
		switch l3 {
		default:
			q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			b = q
		case 1:
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
			b = n
		case 2:
			o = Fn33194(m, l0)
			a = m.M
			b = o
		}
		S = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
		T = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
		f = base.F64_sub(S, T)
		U = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8)))
		V = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
		g = base.F64_sub(U, V)
		h = base.F64_add(base.F64_mul(f, f), base.F64_mul(g, g))
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 88, 8))) = h
	if u(l4) < 3 {
		switch l4 {
		default:
			t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
			c = t
		case 1:
			r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
			c = r
		case 2:
			s = Fn33194(m, l1)
			a = m.M
			c = s
		}
		W = *D(p.Add(a, v(u(l5))+8))
		X = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		j = base.F64_sub(W, X)
		Y = *D(p.Add(a, v(u(l5))+16))
		Z = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		k = base.F64_sub(Y, Z)
		l = base.F64_add(base.F64_mul(j, j), base.F64_mul(k, k))
		*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 144, 8))) = l
		if 2 < u(l3) {
		} else {
			aa = *D(p.Add(a, v(u(l5))+88))
			if base.F64_lt(aa, l) == 0 {
				switch l3 + -1 {
				default:
					K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					H = Fn33194(m, l0)
					a = m.M
				}
				switch l3 {
				default:
					O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					N = Fn33194(m, l0)
					a = m.M
				}
				switch l4 {
				default:
					R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					Q = Fn33194(m, l1)
					a = m.M
				}
			} else {
				switch l4 + -1 {
				default:
					y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					x = Fn33194(m, l1)
					a = m.M
				}
				switch l4 {
				default:
					B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					A = Fn33194(m, l1)
					a = m.M
				}
				switch l3 {
				default:
					F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					E = Fn33194(m, l0)
					a = m.M
				}
			}
		}
	} else {
		*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 144, 8))) = 0
	}
	e = 4
	*I(p.Add(a, v(u(l5))+96)) = e
	*I(p.Add(a, v(u(l5))+40)) = e
	return
}
func Fn33673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, o, q, b, r, s, t, c, w, x, y, z, A, B, C, E i
	var F, G, H, K, L, N, O, P, Q, R, e i
	var S, T, f, U, V, g, h, W, X, j, Y, Z, k, l, aa d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = w, x, y, z, A, B, C, E, F, G, H, K, L, N, O, P
	_, _ = Q, R
	if 2 < u(l3) {
		h = d(0)
	} else {
		switch l3 {
		default:
			q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			b = q
		case 1:
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
			b = n
		case 2:
			o = Fn33194(m, l0)
			a = m.M
			b = o
		}
		S = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
		T = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
		f = base.F64_sub(S, T)
		U = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8)))
		V = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
		g = base.F64_sub(U, V)
		h = base.F64_add(base.F64_mul(f, f), base.F64_mul(g, g))
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 144, 8))) = h
	if u(l4) < 3 {
		switch l4 {
		default:
			t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
			c = t
		case 1:
			r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
			c = r
		case 2:
			s = Fn33194(m, l1)
			a = m.M
			c = s
		}
		W = *D(p.Add(a, v(u(l5))+8))
		X = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		j = base.F64_sub(W, X)
		Y = *D(p.Add(a, v(u(l5))+16))
		Z = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		k = base.F64_sub(Y, Z)
		l = base.F64_add(base.F64_mul(j, j), base.F64_mul(k, k))
		*D(p.Add(a, v(u(l5))+88)) = l
		if 2 < u(l3) {
		} else {
			aa = *D(p.Add(a, v(u(l5))+144))
			if base.F64_lt(aa, l) == 0 {
				switch l3 + -1 {
				default:
					K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					H = Fn33194(m, l0)
					a = m.M
				}
				switch l3 {
				default:
					O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					N = Fn33194(m, l0)
					a = m.M
				}
				switch l4 {
				default:
					R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					Q = Fn33194(m, l1)
					a = m.M
				}
			} else {
				switch l4 + -1 {
				default:
					y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					x = Fn33194(m, l1)
					a = m.M
				}
				switch l4 {
				default:
					B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					A = Fn33194(m, l1)
					a = m.M
				}
				switch l3 {
				default:
					F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					E = Fn33194(m, l0)
					a = m.M
				}
			}
		}
	} else {
		*J(p.Add(a, v(u(l5))+88)) = 0
	}
	e = 4
	*I(p.Add(a, v(u(l5))+96)) = e
	*I(p.Add(a, v(u(l5))+40)) = e
	return
}
func Fn33956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aK, b, E, e, d, aL, F, aM, aN, G, H, K, aO, L, aP, aQ i
	var N, aR, aS, O, P, Q, R, S, s, T, aT, U, V, t, W, X i
	var aU, w, aV, aW, aX, Y, o, Z, aa, ab, ac, ad, k, ae, af, ag i
	var f, aY, q, x, y, z, c, A, ah, aZ, ai, aj, g, l, a0, ak i
	var a1, a2, al, am, an, a3, ao, a4, a5, ap, a6, a7, aq, ar, as, at i
	var au, B, av, a8, aw, ax, C, ay, az, a9, D, ba, bb, bc, aA, r i
	var aB, aC, aD, aE, aF, n, aG, aH, aI, h, aJ, bd i
	var be, bf, bg, bh, bi, bj j
	aK = m.G0
	b = aK - 32
	m.G0 = b
	if l3 < 2 {
		goto c
	}
	E = i(u(l3+-2) >> 1)
	e = l0 + E*20
	d = l1 + -20
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	F = 4
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	aN = Fn29684(m, aL+F, aM+F)
	a = m.M
	G = *I(p.Add(a, v(u(d))+16))
	H = *I(p.Add(a, v(u(e))+16))
	if aN != 0 {
		goto d
	}
	K = 4
	aO = Fn29683(m, H+K, G+K)
	a = m.M
	f = aO
a:
	if f == 0 {
		goto c
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aY
	be = *J(p.Add(a, base.MemoryEA(m, v(u(l1+-12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = be
	bf = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = bf
	x = d
	z = E
	A = e
	q = x
	y = z
	c = A
e:
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = bg
	ah = 16
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c+ah)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+ah)), 0, 4))) = aZ
	ai = 8
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(c+ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+ai)), 0, 8))) = bh
	if y == 0 {
		goto f
	}
	aj = i(u(y+-1) >> 1)
	g = l0 + aj*20
	l = b + 8
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	ak = 4
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	a2 = Fn29684(m, a0+ak, a1+ak)
	a = m.M
	al = *I(p.Add(a, v(u(l))+16))
	am = *I(p.Add(a, v(u(g))+16))
	if a2 != 0 {
		goto g
	}
	an = 4
	a3 = Fn29683(m, am+an, al+an)
	a = m.M
	h = a3
b:
	if h != 0 {
		x = c
		z = aj
		A = g
		q = x
		y = z
		c = A
		goto e
	}
f:
	bi = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(c))) = bi
	aJ = 16
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aJ)), 0, 4))) = bd
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(b+aJ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = bj
c:
	m.G0 = b + 32
	return
d:
	L = 24
	aP = Fn29687(m, H+L, G+L)
	a = m.M
	if aP == 0 {
		aQ = *I(p.Add(a, v(u(e))+16))
		N = 24
		aR = *I(p.Add(a, v(u(d))+16))
		aS = Fn29606(m, aQ+N, aR+N)
		a = m.M
		f = aS
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	Q = *I(p.Add(a, u(d)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	S = Q + R
	s = 2
	T = 1073741820
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(S)>>(uint(s)%32))&T)), 0, 4)))
	U = 15
	V = 248
	t = aT + S&U*V
	W = *I(p.Add(a, u(e)))
	X = R + W
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(X)>>(uint(s)%32))&T)), 0, 4)))
	w = aU + X&U*V
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if aV != s {
		goto h
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if aW == 2 {
		aX = Fn33946(m, l2, e, d)
		a = m.M
		f = aX
		goto a
	}
h:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	o = 3
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	aa = base.B2i32(Y == o) & base.B2i32(Z == o)
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	ad = base.B2i32(ab != o) | base.B2i32(ac != o)
	if ad != 0 {
		goto i
	}
	if aa == 0 {
		f = 1
		goto a
	}
i:
	if ad&aa != 0 {
		f = 0
		goto a
	}
	k = 1
	ae = base.B2i32(Y == k) & base.B2i32(Z == k)
	af = base.B2i32(ab != k) | base.B2i32(ac != k)
	if af != 0 {
		goto j
	}
	if ae == 0 {
		ag = k
		goto k
	}
j:
	ag = base.B2i32(u(W) < u(Q)) & (af&ae ^ 1)
k:
	f = ag
	goto a
g:
	ao = 24
	a4 = Fn29687(m, am+ao, al+ao)
	a = m.M
	if a4 == 0 {
		a5 = *I(p.Add(a, v(u(g))+16))
		ap = 24
		a6 = *I(p.Add(a, v(u(l))+16))
		a7 = Fn29606(m, a5+ap, a6+ap)
		a = m.M
		h = a7
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	as = *I(p.Add(a, u(l)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 16, 4)))
	au = as + at
	B = 2
	av = 1073741820
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(au)>>(uint(B)%32))&av)), 0, 4)))
	aw = 15
	ax = 248
	C = a8 + au&aw*ax
	ay = *I(p.Add(a, u(g)))
	az = at + ay
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(az)>>(uint(B)%32))&av)), 0, 4)))
	D = a9 + az&aw*ax
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	if ba != B {
		goto l
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 4)))
	if bb == 2 {
		bc = Fn33946(m, l2, g, l)
		a = m.M
		h = bc
		goto b
	}
l:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	r = 3
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 144, 4)))
	aC = base.B2i32(aA == r) & base.B2i32(aB == r)
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 144, 4)))
	aF = base.B2i32(aD != r) | base.B2i32(aE != r)
	if aF != 0 {
		goto m
	}
	if aC == 0 {
		h = 1
		goto b
	}
m:
	if aF&aC != 0 {
		h = 0
		goto b
	}
	n = 1
	aG = base.B2i32(aA == n) & base.B2i32(aB == n)
	aH = base.B2i32(aD != n) | base.B2i32(aE != n)
	if aH != 0 {
		goto n
	}
	if aG == 0 {
		aI = n
		goto o
	}
n:
	aI = base.B2i32(u(ay) < u(as)) & (aH&aG ^ 1)
o:
	h = aI
	goto b
}
func Fn34426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, o, q, b, r, s, t, c, w, x, y, z, A, B, C, E i
	var F, G, H, K, L, N, O, P, Q, R, e i
	var S, T, f, U, V, g, h, W, X, j, Y, Z, k, l, aa d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = w, x, y, z, A, B, C, E, F, G, H, K, L, N, O, P
	_, _ = Q, R
	if 2 < u(l3) {
		h = d(0)
	} else {
		switch l3 {
		default:
			q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			b = q
		case 1:
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
			b = n
		case 2:
			o = Fn33194(m, l0)
			a = m.M
			b = o
		}
		S = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
		T = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
		f = base.F64_sub(S, T)
		U = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8)))
		V = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
		g = base.F64_sub(U, V)
		h = base.F64_add(base.F64_mul(f, f), base.F64_mul(g, g))
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 88, 8))) = h
	if u(l4) < 3 {
		switch l4 {
		default:
			t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
			c = t
		case 1:
			r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
			c = r
		case 2:
			s = Fn32953(m, l1)
			a = m.M
			c = s
		}
		W = *D(p.Add(a, v(u(l5))+8))
		X = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		j = base.F64_sub(W, X)
		Y = *D(p.Add(a, v(u(l5))+16))
		Z = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		k = base.F64_sub(Y, Z)
		l = base.F64_add(base.F64_mul(j, j), base.F64_mul(k, k))
		*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 192, 8))) = l
		if 2 < u(l3) {
		} else {
			aa = *D(p.Add(a, v(u(l5))+88))
			if base.F64_lt(aa, l) == 0 {
				switch l3 + -1 {
				default:
					K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					H = Fn33194(m, l0)
					a = m.M
				}
				switch l3 {
				default:
					O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					N = Fn33194(m, l0)
					a = m.M
				}
				switch l4 {
				default:
					R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					Q = Fn32953(m, l1)
					a = m.M
				}
			} else {
				switch l4 + -1 {
				default:
					y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					x = Fn32953(m, l1)
					a = m.M
				}
				switch l4 {
				default:
					B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					A = Fn32953(m, l1)
					a = m.M
				}
				switch l3 {
				default:
					F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					E = Fn33194(m, l0)
					a = m.M
				}
			}
		}
	} else {
		*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 192, 8))) = 0
	}
	e = 4
	*I(p.Add(a, v(u(l5))+144)) = e
	*I(p.Add(a, v(u(l5))+40)) = e
	return
}
func Fn34427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, o, q, b, r, s, t, c, w, x, y, z, A, B, C, E i
	var F, G, H, K, L, N, O, P, Q, R, e i
	var S, T, f, U, V, g, h, W, X, j, Y, Z, k, l, aa d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = w, x, y, z, A, B, C, E, F, G, H, K, L, N, O, P
	_, _ = Q, R
	if 2 < u(l3) {
		h = d(0)
	} else {
		switch l3 {
		default:
			q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			b = q
		case 1:
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
			b = n
		case 2:
			o = Fn32953(m, l0)
			a = m.M
			b = o
		}
		S = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
		T = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
		f = base.F64_sub(S, T)
		U = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8)))
		V = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
		g = base.F64_sub(U, V)
		h = base.F64_add(base.F64_mul(f, f), base.F64_mul(g, g))
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 192, 8))) = h
	if u(l4) < 3 {
		switch l4 {
		default:
			t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
			c = t
		case 1:
			r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
			c = r
		case 2:
			s = Fn33194(m, l1)
			a = m.M
			c = s
		}
		W = *D(p.Add(a, v(u(l5))+8))
		X = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		j = base.F64_sub(W, X)
		Y = *D(p.Add(a, v(u(l5))+16))
		Z = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		k = base.F64_sub(Y, Z)
		l = base.F64_add(base.F64_mul(j, j), base.F64_mul(k, k))
		*D(p.Add(a, v(u(l5))+88)) = l
		if 2 < u(l3) {
		} else {
			aa = *D(p.Add(a, v(u(l5))+192))
			if base.F64_lt(aa, l) == 0 {
				switch l3 + -1 {
				default:
					K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					H = Fn32953(m, l0)
					a = m.M
				}
				switch l3 {
				default:
					O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					N = Fn32953(m, l0)
					a = m.M
				}
				switch l4 {
				default:
					R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					Q = Fn33194(m, l1)
					a = m.M
				}
			} else {
				switch l4 + -1 {
				default:
					y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					x = Fn33194(m, l1)
					a = m.M
				}
				switch l4 {
				default:
					B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				case 1:
					z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				case 2:
					A = Fn33194(m, l1)
					a = m.M
				}
				switch l3 {
				default:
					F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					E = Fn32953(m, l0)
					a = m.M
				}
			}
		}
	} else {
		*J(p.Add(a, v(u(l5))+88)) = 0
	}
	e = 4
	*I(p.Add(a, v(u(l5))+144)) = e
	*I(p.Add(a, v(u(l5))+40)) = e
	return
}
func Fn34481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aK, b, E, e, d, aL, F, aM, aN, G, H, K, aO, L, aP, aQ i
	var N, aR, aS, O, P, Q, R, S, s, T, aT, U, V, t, W, X i
	var aU, w, aV, aW, aX, Y, o, Z, aa, ab, ac, ad, k, ae, af, ag i
	var f, aY, q, x, y, z, c, A, ah, aZ, ai, aj, g, l, a0, ak i
	var a1, a2, al, am, an, a3, ao, a4, a5, ap, a6, a7, aq, ar, as, at i
	var au, B, av, a8, aw, ax, C, ay, az, a9, D, ba, bb, bc, aA, r i
	var aB, aC, aD, aE, aF, n, aG, aH, aI, h, aJ, bd i
	var be, bf, bg, bh, bi, bj j
	aK = m.G0
	b = aK - 32
	m.G0 = b
	if l3 < 2 {
		goto c
	}
	E = i(u(l3+-2) >> 1)
	e = l0 + E*20
	d = l1 + -20
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	F = 4
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	aN = Fn29684(m, aL+F, aM+F)
	a = m.M
	G = *I(p.Add(a, v(u(d))+16))
	H = *I(p.Add(a, v(u(e))+16))
	if aN != 0 {
		goto d
	}
	K = 4
	aO = Fn29683(m, H+K, G+K)
	a = m.M
	f = aO
a:
	if f == 0 {
		goto c
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aY
	be = *J(p.Add(a, base.MemoryEA(m, v(u(l1+-12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = be
	bf = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = bf
	x = d
	z = E
	A = e
	q = x
	y = z
	c = A
e:
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = bg
	ah = 16
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c+ah)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+ah)), 0, 4))) = aZ
	ai = 8
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(c+ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+ai)), 0, 8))) = bh
	if y == 0 {
		goto f
	}
	aj = i(u(y+-1) >> 1)
	g = l0 + aj*20
	l = b + 8
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	ak = 4
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	a2 = Fn29684(m, a0+ak, a1+ak)
	a = m.M
	al = *I(p.Add(a, v(u(l))+16))
	am = *I(p.Add(a, v(u(g))+16))
	if a2 != 0 {
		goto g
	}
	an = 4
	a3 = Fn29683(m, am+an, al+an)
	a = m.M
	h = a3
b:
	if h != 0 {
		x = c
		z = aj
		A = g
		q = x
		y = z
		c = A
		goto e
	}
f:
	bi = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(c))) = bi
	aJ = 16
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aJ)), 0, 4))) = bd
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(b+aJ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = bj
c:
	m.G0 = b + 32
	return
d:
	L = 24
	aP = Fn29687(m, H+L, G+L)
	a = m.M
	if aP == 0 {
		aQ = *I(p.Add(a, v(u(e))+16))
		N = 24
		aR = *I(p.Add(a, v(u(d))+16))
		aS = Fn29606(m, aQ+N, aR+N)
		a = m.M
		f = aS
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	Q = *I(p.Add(a, u(d)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	S = Q + R
	s = 2
	T = 1073741820
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(S)>>(uint(s)%32))&T)), 0, 4)))
	U = 15
	V = 248
	t = aT + S&U*V
	W = *I(p.Add(a, u(e)))
	X = R + W
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(X)>>(uint(s)%32))&T)), 0, 4)))
	w = aU + X&U*V
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if aV != s {
		goto h
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if aW == 2 {
		aX = Fn34471(m, l2, e, d)
		a = m.M
		f = aX
		goto a
	}
h:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	o = 3
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	aa = base.B2i32(Y == o) & base.B2i32(Z == o)
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	ad = base.B2i32(ab != o) | base.B2i32(ac != o)
	if ad != 0 {
		goto i
	}
	if aa == 0 {
		f = 1
		goto a
	}
i:
	if ad&aa != 0 {
		f = 0
		goto a
	}
	k = 1
	ae = base.B2i32(Y == k) & base.B2i32(Z == k)
	af = base.B2i32(ab != k) | base.B2i32(ac != k)
	if af != 0 {
		goto j
	}
	if ae == 0 {
		ag = k
		goto k
	}
j:
	ag = base.B2i32(u(W) < u(Q)) & (af&ae ^ 1)
k:
	f = ag
	goto a
g:
	ao = 24
	a4 = Fn29687(m, am+ao, al+ao)
	a = m.M
	if a4 == 0 {
		a5 = *I(p.Add(a, v(u(g))+16))
		ap = 24
		a6 = *I(p.Add(a, v(u(l))+16))
		a7 = Fn29606(m, a5+ap, a6+ap)
		a = m.M
		h = a7
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	as = *I(p.Add(a, u(l)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 16, 4)))
	au = as + at
	B = 2
	av = 1073741820
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(au)>>(uint(B)%32))&av)), 0, 4)))
	aw = 15
	ax = 248
	C = a8 + au&aw*ax
	ay = *I(p.Add(a, u(g)))
	az = at + ay
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(az)>>(uint(B)%32))&av)), 0, 4)))
	D = a9 + az&aw*ax
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	if ba != B {
		goto l
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 4)))
	if bb == 2 {
		bc = Fn34471(m, l2, g, l)
		a = m.M
		h = bc
		goto b
	}
l:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	r = 3
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 144, 4)))
	aC = base.B2i32(aA == r) & base.B2i32(aB == r)
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 144, 4)))
	aF = base.B2i32(aD != r) | base.B2i32(aE != r)
	if aF != 0 {
		goto m
	}
	if aC == 0 {
		h = 1
		goto b
	}
m:
	if aF&aC != 0 {
		h = 0
		goto b
	}
	n = 1
	aG = base.B2i32(aA == n) & base.B2i32(aB == n)
	aH = base.B2i32(aD != n) | base.B2i32(aE != n)
	if aH != 0 {
		goto n
	}
	if aG == 0 {
		aI = n
		goto o
	}
n:
	aI = base.B2i32(u(ay) < u(as)) & (aH&aG ^ 1)
o:
	h = aI
	goto b
}
func Fn34627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aK, b, E, e, d, aL, F, aM, aN, G, H, K, aO, L, aP, aQ i
	var N, aR, aS, O, P, Q, R, S, s, T, aT, U, V, t, W, X i
	var aU, w, aV, aW, aX, Y, o, Z, aa, ab, ac, ad, k, ae, af, ag i
	var f, aY, q, x, y, z, c, A, ah, aZ, ai, aj, g, l, a0, ak i
	var a1, a2, al, am, an, a3, ao, a4, a5, ap, a6, a7, aq, ar, as, at i
	var au, B, av, a8, aw, ax, C, ay, az, a9, D, ba, bb, bc, aA, r i
	var aB, aC, aD, aE, aF, n, aG, aH, aI, h, aJ, bd i
	var be, bf, bg, bh, bi, bj j
	aK = m.G0
	b = aK - 32
	m.G0 = b
	if l3 < 2 {
		goto c
	}
	E = i(u(l3+-2) >> 1)
	e = l0 + E*20
	d = l1 + -20
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	F = 4
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	aN = Fn29684(m, aL+F, aM+F)
	a = m.M
	G = *I(p.Add(a, v(u(d))+16))
	H = *I(p.Add(a, v(u(e))+16))
	if aN != 0 {
		goto d
	}
	K = 4
	aO = Fn29683(m, H+K, G+K)
	a = m.M
	f = aO
a:
	if f == 0 {
		goto c
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aY
	be = *J(p.Add(a, base.MemoryEA(m, v(u(l1+-12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = be
	bf = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = bf
	x = d
	z = E
	A = e
	q = x
	y = z
	c = A
e:
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = bg
	ah = 16
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c+ah)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+ah)), 0, 4))) = aZ
	ai = 8
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(c+ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+ai)), 0, 8))) = bh
	if y == 0 {
		goto f
	}
	aj = i(u(y+-1) >> 1)
	g = l0 + aj*20
	l = b + 8
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	ak = 4
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	a2 = Fn29684(m, a0+ak, a1+ak)
	a = m.M
	al = *I(p.Add(a, v(u(l))+16))
	am = *I(p.Add(a, v(u(g))+16))
	if a2 != 0 {
		goto g
	}
	an = 4
	a3 = Fn29683(m, am+an, al+an)
	a = m.M
	h = a3
b:
	if h != 0 {
		x = c
		z = aj
		A = g
		q = x
		y = z
		c = A
		goto e
	}
f:
	bi = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(c))) = bi
	aJ = 16
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aJ)), 0, 4))) = bd
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(b+aJ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = bj
c:
	m.G0 = b + 32
	return
d:
	L = 24
	aP = Fn29687(m, H+L, G+L)
	a = m.M
	if aP == 0 {
		aQ = *I(p.Add(a, v(u(e))+16))
		N = 24
		aR = *I(p.Add(a, v(u(d))+16))
		aS = Fn29606(m, aQ+N, aR+N)
		a = m.M
		f = aS
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	Q = *I(p.Add(a, u(d)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	S = Q + R
	s = 2
	T = 1073741820
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(S)>>(uint(s)%32))&T)), 0, 4)))
	U = 15
	V = 248
	t = aT + S&U*V
	W = *I(p.Add(a, u(e)))
	X = R + W
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(X)>>(uint(s)%32))&T)), 0, 4)))
	w = aU + X&U*V
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if aV != s {
		goto h
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if aW == 2 {
		aX = Fn34618(m, l2, e, d)
		a = m.M
		f = aX
		goto a
	}
h:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	o = 3
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	aa = base.B2i32(Y == o) & base.B2i32(Z == o)
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	ad = base.B2i32(ab != o) | base.B2i32(ac != o)
	if ad != 0 {
		goto i
	}
	if aa == 0 {
		f = 1
		goto a
	}
i:
	if ad&aa != 0 {
		f = 0
		goto a
	}
	k = 1
	ae = base.B2i32(Y == k) & base.B2i32(Z == k)
	af = base.B2i32(ab != k) | base.B2i32(ac != k)
	if af != 0 {
		goto j
	}
	if ae == 0 {
		ag = k
		goto k
	}
j:
	ag = base.B2i32(u(W) < u(Q)) & (af&ae ^ 1)
k:
	f = ag
	goto a
g:
	ao = 24
	a4 = Fn29687(m, am+ao, al+ao)
	a = m.M
	if a4 == 0 {
		a5 = *I(p.Add(a, v(u(g))+16))
		ap = 24
		a6 = *I(p.Add(a, v(u(l))+16))
		a7 = Fn29606(m, a5+ap, a6+ap)
		a = m.M
		h = a7
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	as = *I(p.Add(a, u(l)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 16, 4)))
	au = as + at
	B = 2
	av = 1073741820
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(au)>>(uint(B)%32))&av)), 0, 4)))
	aw = 15
	ax = 248
	C = a8 + au&aw*ax
	ay = *I(p.Add(a, u(g)))
	az = at + ay
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(az)>>(uint(B)%32))&av)), 0, 4)))
	D = a9 + az&aw*ax
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	if ba != B {
		goto l
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 4)))
	if bb == 2 {
		bc = Fn34618(m, l2, g, l)
		a = m.M
		h = bc
		goto b
	}
l:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	r = 3
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 144, 4)))
	aC = base.B2i32(aA == r) & base.B2i32(aB == r)
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 144, 4)))
	aF = base.B2i32(aD != r) | base.B2i32(aE != r)
	if aF != 0 {
		goto m
	}
	if aC == 0 {
		h = 1
		goto b
	}
m:
	if aF&aC != 0 {
		h = 0
		goto b
	}
	n = 1
	aG = base.B2i32(aA == n) & base.B2i32(aB == n)
	aH = base.B2i32(aD != n) | base.B2i32(aE != n)
	if aH != 0 {
		goto n
	}
	if aG == 0 {
		aI = n
		goto o
	}
n:
	aI = base.B2i32(u(ay) < u(as)) & (aH&aG ^ 1)
o:
	h = aI
	goto b
}
func Fn36216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aK, b, E, e, d, aL, F, aM, aN, G, H, K, aO, L, aP, aQ i
	var N, aR, aS, O, P, Q, R, S, s, T, aT, U, V, t, W, X i
	var aU, w, aV, aW, aX, Y, o, Z, aa, ab, ac, ad, k, ae, af, ag i
	var f, aY, q, x, y, z, c, A, ah, aZ, ai, aj, g, l, a0, ak i
	var a1, a2, al, am, an, a3, ao, a4, a5, ap, a6, a7, aq, ar, as, at i
	var au, B, av, a8, aw, ax, C, ay, az, a9, D, ba, bb, bc, aA, r i
	var aB, aC, aD, aE, aF, n, aG, aH, aI, h, aJ, bd i
	var be, bf, bg, bh, bi, bj j
	aK = m.G0
	b = aK - 32
	m.G0 = b
	if l3 < 2 {
		goto c
	}
	E = i(u(l3+-2) >> 1)
	e = l0 + E*20
	d = l1 + -20
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	F = 4
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	aN = Fn29684(m, aL+F, aM+F)
	a = m.M
	G = *I(p.Add(a, v(u(d))+16))
	H = *I(p.Add(a, v(u(e))+16))
	if aN != 0 {
		goto d
	}
	K = 4
	aO = Fn29683(m, H+K, G+K)
	a = m.M
	f = aO
a:
	if f == 0 {
		goto c
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aY
	be = *J(p.Add(a, base.MemoryEA(m, v(u(l1+-12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = be
	bf = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = bf
	x = d
	z = E
	A = e
	q = x
	y = z
	c = A
e:
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = bg
	ah = 16
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c+ah)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+ah)), 0, 4))) = aZ
	ai = 8
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(c+ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+ai)), 0, 8))) = bh
	if y == 0 {
		goto f
	}
	aj = i(u(y+-1) >> 1)
	g = l0 + aj*20
	l = b + 8
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	ak = 4
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	a2 = Fn29684(m, a0+ak, a1+ak)
	a = m.M
	al = *I(p.Add(a, v(u(l))+16))
	am = *I(p.Add(a, v(u(g))+16))
	if a2 != 0 {
		goto g
	}
	an = 4
	a3 = Fn29683(m, am+an, al+an)
	a = m.M
	h = a3
b:
	if h != 0 {
		x = c
		z = aj
		A = g
		q = x
		y = z
		c = A
		goto e
	}
f:
	bi = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(c))) = bi
	aJ = 16
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aJ)), 0, 4))) = bd
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(b+aJ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = bj
c:
	m.G0 = b + 32
	return
d:
	L = 24
	aP = Fn29687(m, H+L, G+L)
	a = m.M
	if aP == 0 {
		aQ = *I(p.Add(a, v(u(e))+16))
		N = 24
		aR = *I(p.Add(a, v(u(d))+16))
		aS = Fn29606(m, aQ+N, aR+N)
		a = m.M
		f = aS
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	Q = *I(p.Add(a, u(d)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	S = Q + R
	s = 2
	T = 1073741820
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(S)>>(uint(s)%32))&T)), 0, 4)))
	U = 15
	V = 248
	t = aT + S&U*V
	W = *I(p.Add(a, u(e)))
	X = R + W
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(X)>>(uint(s)%32))&T)), 0, 4)))
	w = aU + X&U*V
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if aV != s {
		goto h
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if aW == 2 {
		aX = Fn36207(m, l2, e, d)
		a = m.M
		f = aX
		goto a
	}
h:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	o = 3
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	aa = base.B2i32(Y == o) & base.B2i32(Z == o)
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	ad = base.B2i32(ab != o) | base.B2i32(ac != o)
	if ad != 0 {
		goto i
	}
	if aa == 0 {
		f = 1
		goto a
	}
i:
	if ad&aa != 0 {
		f = 0
		goto a
	}
	k = 1
	ae = base.B2i32(Y == k) & base.B2i32(Z == k)
	af = base.B2i32(ab != k) | base.B2i32(ac != k)
	if af != 0 {
		goto j
	}
	if ae == 0 {
		ag = k
		goto k
	}
j:
	ag = base.B2i32(u(W) < u(Q)) & (af&ae ^ 1)
k:
	f = ag
	goto a
g:
	ao = 24
	a4 = Fn29687(m, am+ao, al+ao)
	a = m.M
	if a4 == 0 {
		a5 = *I(p.Add(a, v(u(g))+16))
		ap = 24
		a6 = *I(p.Add(a, v(u(l))+16))
		a7 = Fn29606(m, a5+ap, a6+ap)
		a = m.M
		h = a7
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	as = *I(p.Add(a, u(l)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 16, 4)))
	au = as + at
	B = 2
	av = 1073741820
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(au)>>(uint(B)%32))&av)), 0, 4)))
	aw = 15
	ax = 248
	C = a8 + au&aw*ax
	ay = *I(p.Add(a, u(g)))
	az = at + ay
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(az)>>(uint(B)%32))&av)), 0, 4)))
	D = a9 + az&aw*ax
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	if ba != B {
		goto l
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 4)))
	if bb == 2 {
		bc = Fn36207(m, l2, g, l)
		a = m.M
		h = bc
		goto b
	}
l:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	r = 3
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 144, 4)))
	aC = base.B2i32(aA == r) & base.B2i32(aB == r)
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 144, 4)))
	aF = base.B2i32(aD != r) | base.B2i32(aE != r)
	if aF != 0 {
		goto m
	}
	if aC == 0 {
		h = 1
		goto b
	}
m:
	if aF&aC != 0 {
		h = 0
		goto b
	}
	n = 1
	aG = base.B2i32(aA == n) & base.B2i32(aB == n)
	aH = base.B2i32(aD != n) | base.B2i32(aE != n)
	if aH != 0 {
		goto n
	}
	if aG == 0 {
		aI = n
		goto o
	}
n:
	aI = base.B2i32(u(ay) < u(as)) & (aH&aG ^ 1)
o:
	h = aI
	goto b
}
func Fn36307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aK, b, E, e, d, aL, F, aM, aN, G, H, K, aO, L, aP, aQ i
	var N, aR, aS, O, P, Q, R, S, s, T, aT, U, V, t, W, X i
	var aU, w, aV, aW, aX, Y, o, Z, aa, ab, ac, ad, k, ae, af, ag i
	var f, aY, q, x, y, z, c, A, ah, aZ, ai, aj, g, l, a0, ak i
	var a1, a2, al, am, an, a3, ao, a4, a5, ap, a6, a7, aq, ar, as, at i
	var au, B, av, a8, aw, ax, C, ay, az, a9, D, ba, bb, bc, aA, r i
	var aB, aC, aD, aE, aF, n, aG, aH, aI, h, aJ, bd i
	var be, bf, bg, bh, bi, bj j
	aK = m.G0
	b = aK - 32
	m.G0 = b
	if l3 < 2 {
		goto c
	}
	E = i(u(l3+-2) >> 1)
	e = l0 + E*20
	d = l1 + -20
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	F = 4
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	aN = Fn29684(m, aL+F, aM+F)
	a = m.M
	G = *I(p.Add(a, v(u(d))+16))
	H = *I(p.Add(a, v(u(e))+16))
	if aN != 0 {
		goto d
	}
	K = 4
	aO = Fn29683(m, H+K, G+K)
	a = m.M
	f = aO
a:
	if f == 0 {
		goto c
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aY
	be = *J(p.Add(a, base.MemoryEA(m, v(u(l1+-12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = be
	bf = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = bf
	x = d
	z = E
	A = e
	q = x
	y = z
	c = A
e:
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = bg
	ah = 16
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c+ah)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+ah)), 0, 4))) = aZ
	ai = 8
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(c+ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+ai)), 0, 8))) = bh
	if y == 0 {
		goto f
	}
	aj = i(u(y+-1) >> 1)
	g = l0 + aj*20
	l = b + 8
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	ak = 4
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	a2 = Fn29684(m, a0+ak, a1+ak)
	a = m.M
	al = *I(p.Add(a, v(u(l))+16))
	am = *I(p.Add(a, v(u(g))+16))
	if a2 != 0 {
		goto g
	}
	an = 4
	a3 = Fn29683(m, am+an, al+an)
	a = m.M
	h = a3
b:
	if h != 0 {
		x = c
		z = aj
		A = g
		q = x
		y = z
		c = A
		goto e
	}
f:
	bi = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(c))) = bi
	aJ = 16
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aJ)), 0, 4))) = bd
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(b+aJ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = bj
c:
	m.G0 = b + 32
	return
d:
	L = 24
	aP = Fn29687(m, H+L, G+L)
	a = m.M
	if aP == 0 {
		aQ = *I(p.Add(a, v(u(e))+16))
		N = 24
		aR = *I(p.Add(a, v(u(d))+16))
		aS = Fn29606(m, aQ+N, aR+N)
		a = m.M
		f = aS
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	Q = *I(p.Add(a, u(d)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	S = Q + R
	s = 2
	T = 1073741820
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(S)>>(uint(s)%32))&T)), 0, 4)))
	U = 15
	V = 248
	t = aT + S&U*V
	W = *I(p.Add(a, u(e)))
	X = R + W
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(X)>>(uint(s)%32))&T)), 0, 4)))
	w = aU + X&U*V
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if aV != s {
		goto h
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if aW == 2 {
		aX = Fn36298(m, l2, e, d)
		a = m.M
		f = aX
		goto a
	}
h:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	o = 3
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	aa = base.B2i32(Y == o) & base.B2i32(Z == o)
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	ad = base.B2i32(ab != o) | base.B2i32(ac != o)
	if ad != 0 {
		goto i
	}
	if aa == 0 {
		f = 1
		goto a
	}
i:
	if ad&aa != 0 {
		f = 0
		goto a
	}
	k = 1
	ae = base.B2i32(Y == k) & base.B2i32(Z == k)
	af = base.B2i32(ab != k) | base.B2i32(ac != k)
	if af != 0 {
		goto j
	}
	if ae == 0 {
		ag = k
		goto k
	}
j:
	ag = base.B2i32(u(W) < u(Q)) & (af&ae ^ 1)
k:
	f = ag
	goto a
g:
	ao = 24
	a4 = Fn29687(m, am+ao, al+ao)
	a = m.M
	if a4 == 0 {
		a5 = *I(p.Add(a, v(u(g))+16))
		ap = 24
		a6 = *I(p.Add(a, v(u(l))+16))
		a7 = Fn29606(m, a5+ap, a6+ap)
		a = m.M
		h = a7
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	as = *I(p.Add(a, u(l)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 16, 4)))
	au = as + at
	B = 2
	av = 1073741820
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(au)>>(uint(B)%32))&av)), 0, 4)))
	aw = 15
	ax = 248
	C = a8 + au&aw*ax
	ay = *I(p.Add(a, u(g)))
	az = at + ay
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(az)>>(uint(B)%32))&av)), 0, 4)))
	D = a9 + az&aw*ax
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	if ba != B {
		goto l
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 4)))
	if bb == 2 {
		bc = Fn36298(m, l2, g, l)
		a = m.M
		h = bc
		goto b
	}
l:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	r = 3
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 144, 4)))
	aC = base.B2i32(aA == r) & base.B2i32(aB == r)
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 144, 4)))
	aF = base.B2i32(aD != r) | base.B2i32(aE != r)
	if aF != 0 {
		goto m
	}
	if aC == 0 {
		h = 1
		goto b
	}
m:
	if aF&aC != 0 {
		h = 0
		goto b
	}
	n = 1
	aG = base.B2i32(aA == n) & base.B2i32(aB == n)
	aH = base.B2i32(aD != n) | base.B2i32(aE != n)
	if aH != 0 {
		goto n
	}
	if aG == 0 {
		aI = n
		goto o
	}
n:
	aI = base.B2i32(u(ay) < u(as)) & (aH&aG ^ 1)
o:
	h = aI
	goto b
}
func Fn36348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aK, b, E, e, d, aL, F, aM, aN, G, H, K, aO, L, aP, aQ i
	var N, aR, aS, O, P, Q, R, S, s, T, aT, U, V, t, W, X i
	var aU, w, aV, aW, aX, Y, o, Z, aa, ab, ac, ad, k, ae, af, ag i
	var f, aY, q, x, y, z, c, A, ah, aZ, ai, aj, g, l, a0, ak i
	var a1, a2, al, am, an, a3, ao, a4, a5, ap, a6, a7, aq, ar, as, at i
	var au, B, av, a8, aw, ax, C, ay, az, a9, D, ba, bb, bc, aA, r i
	var aB, aC, aD, aE, aF, n, aG, aH, aI, h, aJ, bd i
	var be, bf, bg, bh, bi, bj j
	aK = m.G0
	b = aK - 32
	m.G0 = b
	if l3 < 2 {
		goto c
	}
	E = i(u(l3+-2) >> 1)
	e = l0 + E*20
	d = l1 + -20
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	F = 4
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	aN = Fn29684(m, aL+F, aM+F)
	a = m.M
	G = *I(p.Add(a, v(u(d))+16))
	H = *I(p.Add(a, v(u(e))+16))
	if aN != 0 {
		goto d
	}
	K = 4
	aO = Fn29683(m, H+K, G+K)
	a = m.M
	f = aO
a:
	if f == 0 {
		goto c
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aY
	be = *J(p.Add(a, base.MemoryEA(m, v(u(l1+-12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = be
	bf = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = bf
	x = d
	z = E
	A = e
	q = x
	y = z
	c = A
e:
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = bg
	ah = 16
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c+ah)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+ah)), 0, 4))) = aZ
	ai = 8
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(c+ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+ai)), 0, 8))) = bh
	if y == 0 {
		goto f
	}
	aj = i(u(y+-1) >> 1)
	g = l0 + aj*20
	l = b + 8
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	ak = 4
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	a2 = Fn29684(m, a0+ak, a1+ak)
	a = m.M
	al = *I(p.Add(a, v(u(l))+16))
	am = *I(p.Add(a, v(u(g))+16))
	if a2 != 0 {
		goto g
	}
	an = 4
	a3 = Fn29683(m, am+an, al+an)
	a = m.M
	h = a3
b:
	if h != 0 {
		x = c
		z = aj
		A = g
		q = x
		y = z
		c = A
		goto e
	}
f:
	bi = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(c))) = bi
	aJ = 16
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aJ)), 0, 4))) = bd
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(b+aJ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = bj
c:
	m.G0 = b + 32
	return
d:
	L = 24
	aP = Fn29687(m, H+L, G+L)
	a = m.M
	if aP == 0 {
		aQ = *I(p.Add(a, v(u(e))+16))
		N = 24
		aR = *I(p.Add(a, v(u(d))+16))
		aS = Fn29606(m, aQ+N, aR+N)
		a = m.M
		f = aS
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	Q = *I(p.Add(a, u(d)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	S = Q + R
	s = 2
	T = 1073741820
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(S)>>(uint(s)%32))&T)), 0, 4)))
	U = 15
	V = 248
	t = aT + S&U*V
	W = *I(p.Add(a, u(e)))
	X = R + W
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(X)>>(uint(s)%32))&T)), 0, 4)))
	w = aU + X&U*V
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if aV != s {
		goto h
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if aW == 2 {
		aX = Fn36339(m, l2, e, d)
		a = m.M
		f = aX
		goto a
	}
h:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	o = 3
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	aa = base.B2i32(Y == o) & base.B2i32(Z == o)
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	ad = base.B2i32(ab != o) | base.B2i32(ac != o)
	if ad != 0 {
		goto i
	}
	if aa == 0 {
		f = 1
		goto a
	}
i:
	if ad&aa != 0 {
		f = 0
		goto a
	}
	k = 1
	ae = base.B2i32(Y == k) & base.B2i32(Z == k)
	af = base.B2i32(ab != k) | base.B2i32(ac != k)
	if af != 0 {
		goto j
	}
	if ae == 0 {
		ag = k
		goto k
	}
j:
	ag = base.B2i32(u(W) < u(Q)) & (af&ae ^ 1)
k:
	f = ag
	goto a
g:
	ao = 24
	a4 = Fn29687(m, am+ao, al+ao)
	a = m.M
	if a4 == 0 {
		a5 = *I(p.Add(a, v(u(g))+16))
		ap = 24
		a6 = *I(p.Add(a, v(u(l))+16))
		a7 = Fn29606(m, a5+ap, a6+ap)
		a = m.M
		h = a7
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	as = *I(p.Add(a, u(l)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 16, 4)))
	au = as + at
	B = 2
	av = 1073741820
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(au)>>(uint(B)%32))&av)), 0, 4)))
	aw = 15
	ax = 248
	C = a8 + au&aw*ax
	ay = *I(p.Add(a, u(g)))
	az = at + ay
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(az)>>(uint(B)%32))&av)), 0, 4)))
	D = a9 + az&aw*ax
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	if ba != B {
		goto l
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 4)))
	if bb == 2 {
		bc = Fn36339(m, l2, g, l)
		a = m.M
		h = bc
		goto b
	}
l:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	r = 3
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 144, 4)))
	aC = base.B2i32(aA == r) & base.B2i32(aB == r)
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 144, 4)))
	aF = base.B2i32(aD != r) | base.B2i32(aE != r)
	if aF != 0 {
		goto m
	}
	if aC == 0 {
		h = 1
		goto b
	}
m:
	if aF&aC != 0 {
		h = 0
		goto b
	}
	n = 1
	aG = base.B2i32(aA == n) & base.B2i32(aB == n)
	aH = base.B2i32(aD != n) | base.B2i32(aE != n)
	if aH != 0 {
		goto n
	}
	if aG == 0 {
		aI = n
		goto o
	}
n:
	aI = base.B2i32(u(ay) < u(as)) & (aH&aG ^ 1)
o:
	h = aI
	goto b
}
func Fn36390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aK, b, E, e, d, aL, F, aM, aN, G, H, K, aO, L, aP, aQ i
	var N, aR, aS, O, P, Q, R, S, s, T, aT, U, V, t, W, X i
	var aU, w, aV, aW, aX, Y, o, Z, aa, ab, ac, ad, k, ae, af, ag i
	var f, aY, q, x, y, z, c, A, ah, aZ, ai, aj, g, l, a0, ak i
	var a1, a2, al, am, an, a3, ao, a4, a5, ap, a6, a7, aq, ar, as, at i
	var au, B, av, a8, aw, ax, C, ay, az, a9, D, ba, bb, bc, aA, r i
	var aB, aC, aD, aE, aF, n, aG, aH, aI, h, aJ, bd i
	var be, bf, bg, bh, bi, bj j
	aK = m.G0
	b = aK - 32
	m.G0 = b
	if l3 < 2 {
		goto c
	}
	E = i(u(l3+-2) >> 1)
	e = l0 + E*20
	d = l1 + -20
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	F = 4
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	aN = Fn29684(m, aL+F, aM+F)
	a = m.M
	G = *I(p.Add(a, v(u(d))+16))
	H = *I(p.Add(a, v(u(e))+16))
	if aN != 0 {
		goto d
	}
	K = 4
	aO = Fn29683(m, H+K, G+K)
	a = m.M
	f = aO
a:
	if f == 0 {
		goto c
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aY
	be = *J(p.Add(a, base.MemoryEA(m, v(u(l1+-12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = be
	bf = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = bf
	x = d
	z = E
	A = e
	q = x
	y = z
	c = A
e:
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = bg
	ah = 16
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c+ah)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+ah)), 0, 4))) = aZ
	ai = 8
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(c+ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+ai)), 0, 8))) = bh
	if y == 0 {
		goto f
	}
	aj = i(u(y+-1) >> 1)
	g = l0 + aj*20
	l = b + 8
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	ak = 4
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	a2 = Fn29684(m, a0+ak, a1+ak)
	a = m.M
	al = *I(p.Add(a, v(u(l))+16))
	am = *I(p.Add(a, v(u(g))+16))
	if a2 != 0 {
		goto g
	}
	an = 4
	a3 = Fn29683(m, am+an, al+an)
	a = m.M
	h = a3
b:
	if h != 0 {
		x = c
		z = aj
		A = g
		q = x
		y = z
		c = A
		goto e
	}
f:
	bi = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(c))) = bi
	aJ = 16
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aJ)), 0, 4))) = bd
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(b+aJ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = bj
c:
	m.G0 = b + 32
	return
d:
	L = 24
	aP = Fn29687(m, H+L, G+L)
	a = m.M
	if aP == 0 {
		aQ = *I(p.Add(a, v(u(e))+16))
		N = 24
		aR = *I(p.Add(a, v(u(d))+16))
		aS = Fn29606(m, aQ+N, aR+N)
		a = m.M
		f = aS
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	Q = *I(p.Add(a, u(d)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	S = Q + R
	s = 2
	T = 1073741820
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(S)>>(uint(s)%32))&T)), 0, 4)))
	U = 15
	V = 248
	t = aT + S&U*V
	W = *I(p.Add(a, u(e)))
	X = R + W
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(X)>>(uint(s)%32))&T)), 0, 4)))
	w = aU + X&U*V
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if aV != s {
		goto h
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if aW == 2 {
		aX = Fn36381(m, l2, e, d)
		a = m.M
		f = aX
		goto a
	}
h:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	o = 3
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	aa = base.B2i32(Y == o) & base.B2i32(Z == o)
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	ad = base.B2i32(ab != o) | base.B2i32(ac != o)
	if ad != 0 {
		goto i
	}
	if aa == 0 {
		f = 1
		goto a
	}
i:
	if ad&aa != 0 {
		f = 0
		goto a
	}
	k = 1
	ae = base.B2i32(Y == k) & base.B2i32(Z == k)
	af = base.B2i32(ab != k) | base.B2i32(ac != k)
	if af != 0 {
		goto j
	}
	if ae == 0 {
		ag = k
		goto k
	}
j:
	ag = base.B2i32(u(W) < u(Q)) & (af&ae ^ 1)
k:
	f = ag
	goto a
g:
	ao = 24
	a4 = Fn29687(m, am+ao, al+ao)
	a = m.M
	if a4 == 0 {
		a5 = *I(p.Add(a, v(u(g))+16))
		ap = 24
		a6 = *I(p.Add(a, v(u(l))+16))
		a7 = Fn29606(m, a5+ap, a6+ap)
		a = m.M
		h = a7
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	as = *I(p.Add(a, u(l)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 16, 4)))
	au = as + at
	B = 2
	av = 1073741820
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(au)>>(uint(B)%32))&av)), 0, 4)))
	aw = 15
	ax = 248
	C = a8 + au&aw*ax
	ay = *I(p.Add(a, u(g)))
	az = at + ay
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(az)>>(uint(B)%32))&av)), 0, 4)))
	D = a9 + az&aw*ax
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	if ba != B {
		goto l
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 4)))
	if bb == 2 {
		bc = Fn36381(m, l2, g, l)
		a = m.M
		h = bc
		goto b
	}
l:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	r = 3
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 144, 4)))
	aC = base.B2i32(aA == r) & base.B2i32(aB == r)
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 144, 4)))
	aF = base.B2i32(aD != r) | base.B2i32(aE != r)
	if aF != 0 {
		goto m
	}
	if aC == 0 {
		h = 1
		goto b
	}
m:
	if aF&aC != 0 {
		h = 0
		goto b
	}
	n = 1
	aG = base.B2i32(aA == n) & base.B2i32(aB == n)
	aH = base.B2i32(aD != n) | base.B2i32(aE != n)
	if aH != 0 {
		goto n
	}
	if aG == 0 {
		aI = n
		goto o
	}
n:
	aI = base.B2i32(u(ay) < u(as)) & (aH&aG ^ 1)
o:
	h = aI
	goto b
}
func Fn36481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aK, b, E, e, d, aL, F, aM, aN, G, H, K, aO, L, aP, aQ i
	var N, aR, aS, O, P, Q, R, S, s, T, aT, U, V, t, W, X i
	var aU, w, aV, aW, aX, Y, o, Z, aa, ab, ac, ad, k, ae, af, ag i
	var f, aY, q, x, y, z, c, A, ah, aZ, ai, aj, g, l, a0, ak i
	var a1, a2, al, am, an, a3, ao, a4, a5, ap, a6, a7, aq, ar, as, at i
	var au, B, av, a8, aw, ax, C, ay, az, a9, D, ba, bb, bc, aA, r i
	var aB, aC, aD, aE, aF, n, aG, aH, aI, h, aJ, bd i
	var be, bf, bg, bh, bi, bj j
	aK = m.G0
	b = aK - 32
	m.G0 = b
	if l3 < 2 {
		goto c
	}
	E = i(u(l3+-2) >> 1)
	e = l0 + E*20
	d = l1 + -20
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	F = 4
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	aN = Fn29684(m, aL+F, aM+F)
	a = m.M
	G = *I(p.Add(a, v(u(d))+16))
	H = *I(p.Add(a, v(u(e))+16))
	if aN != 0 {
		goto d
	}
	K = 4
	aO = Fn29683(m, H+K, G+K)
	a = m.M
	f = aO
a:
	if f == 0 {
		goto c
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aY
	be = *J(p.Add(a, base.MemoryEA(m, v(u(l1+-12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = be
	bf = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = bf
	x = d
	z = E
	A = e
	q = x
	y = z
	c = A
e:
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = bg
	ah = 16
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c+ah)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+ah)), 0, 4))) = aZ
	ai = 8
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(c+ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+ai)), 0, 8))) = bh
	if y == 0 {
		goto f
	}
	aj = i(u(y+-1) >> 1)
	g = l0 + aj*20
	l = b + 8
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	ak = 4
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	a2 = Fn29684(m, a0+ak, a1+ak)
	a = m.M
	al = *I(p.Add(a, v(u(l))+16))
	am = *I(p.Add(a, v(u(g))+16))
	if a2 != 0 {
		goto g
	}
	an = 4
	a3 = Fn29683(m, am+an, al+an)
	a = m.M
	h = a3
b:
	if h != 0 {
		x = c
		z = aj
		A = g
		q = x
		y = z
		c = A
		goto e
	}
f:
	bi = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(c))) = bi
	aJ = 16
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aJ)), 0, 4))) = bd
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(b+aJ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = bj
c:
	m.G0 = b + 32
	return
d:
	L = 24
	aP = Fn29687(m, H+L, G+L)
	a = m.M
	if aP == 0 {
		aQ = *I(p.Add(a, v(u(e))+16))
		N = 24
		aR = *I(p.Add(a, v(u(d))+16))
		aS = Fn29606(m, aQ+N, aR+N)
		a = m.M
		f = aS
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	Q = *I(p.Add(a, u(d)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	S = Q + R
	s = 2
	T = 1073741820
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(S)>>(uint(s)%32))&T)), 0, 4)))
	U = 15
	V = 248
	t = aT + S&U*V
	W = *I(p.Add(a, u(e)))
	X = R + W
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(X)>>(uint(s)%32))&T)), 0, 4)))
	w = aU + X&U*V
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if aV != s {
		goto h
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if aW == 2 {
		aX = Fn36472(m, l2, e, d)
		a = m.M
		f = aX
		goto a
	}
h:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	o = 3
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	aa = base.B2i32(Y == o) & base.B2i32(Z == o)
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	ad = base.B2i32(ab != o) | base.B2i32(ac != o)
	if ad != 0 {
		goto i
	}
	if aa == 0 {
		f = 1
		goto a
	}
i:
	if ad&aa != 0 {
		f = 0
		goto a
	}
	k = 1
	ae = base.B2i32(Y == k) & base.B2i32(Z == k)
	af = base.B2i32(ab != k) | base.B2i32(ac != k)
	if af != 0 {
		goto j
	}
	if ae == 0 {
		ag = k
		goto k
	}
j:
	ag = base.B2i32(u(W) < u(Q)) & (af&ae ^ 1)
k:
	f = ag
	goto a
g:
	ao = 24
	a4 = Fn29687(m, am+ao, al+ao)
	a = m.M
	if a4 == 0 {
		a5 = *I(p.Add(a, v(u(g))+16))
		ap = 24
		a6 = *I(p.Add(a, v(u(l))+16))
		a7 = Fn29606(m, a5+ap, a6+ap)
		a = m.M
		h = a7
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	as = *I(p.Add(a, u(l)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 16, 4)))
	au = as + at
	B = 2
	av = 1073741820
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(au)>>(uint(B)%32))&av)), 0, 4)))
	aw = 15
	ax = 248
	C = a8 + au&aw*ax
	ay = *I(p.Add(a, u(g)))
	az = at + ay
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(az)>>(uint(B)%32))&av)), 0, 4)))
	D = a9 + az&aw*ax
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	if ba != B {
		goto l
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 4)))
	if bb == 2 {
		bc = Fn36472(m, l2, g, l)
		a = m.M
		h = bc
		goto b
	}
l:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	r = 3
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 144, 4)))
	aC = base.B2i32(aA == r) & base.B2i32(aB == r)
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 144, 4)))
	aF = base.B2i32(aD != r) | base.B2i32(aE != r)
	if aF != 0 {
		goto m
	}
	if aC == 0 {
		h = 1
		goto b
	}
m:
	if aF&aC != 0 {
		h = 0
		goto b
	}
	n = 1
	aG = base.B2i32(aA == n) & base.B2i32(aB == n)
	aH = base.B2i32(aD != n) | base.B2i32(aE != n)
	if aH != 0 {
		goto n
	}
	if aG == 0 {
		aI = n
		goto o
	}
n:
	aI = base.B2i32(u(ay) < u(as)) & (aH&aG ^ 1)
o:
	h = aI
	goto b
}
func Fn36522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aK, b, E, e, d, aL, F, aM, aN, G, H, K, aO, L, aP, aQ i
	var N, aR, aS, O, P, Q, R, S, s, T, aT, U, V, t, W, X i
	var aU, w, aV, aW, aX, Y, o, Z, aa, ab, ac, ad, k, ae, af, ag i
	var f, aY, q, x, y, z, c, A, ah, aZ, ai, aj, g, l, a0, ak i
	var a1, a2, al, am, an, a3, ao, a4, a5, ap, a6, a7, aq, ar, as, at i
	var au, B, av, a8, aw, ax, C, ay, az, a9, D, ba, bb, bc, aA, r i
	var aB, aC, aD, aE, aF, n, aG, aH, aI, h, aJ, bd i
	var be, bf, bg, bh, bi, bj j
	aK = m.G0
	b = aK - 32
	m.G0 = b
	if l3 < 2 {
		goto c
	}
	E = i(u(l3+-2) >> 1)
	e = l0 + E*20
	d = l1 + -20
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	F = 4
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	aN = Fn29684(m, aL+F, aM+F)
	a = m.M
	G = *I(p.Add(a, v(u(d))+16))
	H = *I(p.Add(a, v(u(e))+16))
	if aN != 0 {
		goto d
	}
	K = 4
	aO = Fn29683(m, H+K, G+K)
	a = m.M
	f = aO
a:
	if f == 0 {
		goto c
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aY
	be = *J(p.Add(a, base.MemoryEA(m, v(u(l1+-12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = be
	bf = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = bf
	x = d
	z = E
	A = e
	q = x
	y = z
	c = A
e:
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = bg
	ah = 16
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c+ah)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+ah)), 0, 4))) = aZ
	ai = 8
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(c+ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+ai)), 0, 8))) = bh
	if y == 0 {
		goto f
	}
	aj = i(u(y+-1) >> 1)
	g = l0 + aj*20
	l = b + 8
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	ak = 4
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	a2 = Fn29684(m, a0+ak, a1+ak)
	a = m.M
	al = *I(p.Add(a, v(u(l))+16))
	am = *I(p.Add(a, v(u(g))+16))
	if a2 != 0 {
		goto g
	}
	an = 4
	a3 = Fn29683(m, am+an, al+an)
	a = m.M
	h = a3
b:
	if h != 0 {
		x = c
		z = aj
		A = g
		q = x
		y = z
		c = A
		goto e
	}
f:
	bi = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(c))) = bi
	aJ = 16
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aJ)), 0, 4))) = bd
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(b+aJ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = bj
c:
	m.G0 = b + 32
	return
d:
	L = 24
	aP = Fn29687(m, H+L, G+L)
	a = m.M
	if aP == 0 {
		aQ = *I(p.Add(a, v(u(e))+16))
		N = 24
		aR = *I(p.Add(a, v(u(d))+16))
		aS = Fn29606(m, aQ+N, aR+N)
		a = m.M
		f = aS
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	Q = *I(p.Add(a, u(d)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	S = Q + R
	s = 2
	T = 1073741820
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(S)>>(uint(s)%32))&T)), 0, 4)))
	U = 15
	V = 248
	t = aT + S&U*V
	W = *I(p.Add(a, u(e)))
	X = R + W
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(X)>>(uint(s)%32))&T)), 0, 4)))
	w = aU + X&U*V
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if aV != s {
		goto h
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if aW == 2 {
		aX = Fn36513(m, l2, e, d)
		a = m.M
		f = aX
		goto a
	}
h:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	o = 3
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	aa = base.B2i32(Y == o) & base.B2i32(Z == o)
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	ad = base.B2i32(ab != o) | base.B2i32(ac != o)
	if ad != 0 {
		goto i
	}
	if aa == 0 {
		f = 1
		goto a
	}
i:
	if ad&aa != 0 {
		f = 0
		goto a
	}
	k = 1
	ae = base.B2i32(Y == k) & base.B2i32(Z == k)
	af = base.B2i32(ab != k) | base.B2i32(ac != k)
	if af != 0 {
		goto j
	}
	if ae == 0 {
		ag = k
		goto k
	}
j:
	ag = base.B2i32(u(W) < u(Q)) & (af&ae ^ 1)
k:
	f = ag
	goto a
g:
	ao = 24
	a4 = Fn29687(m, am+ao, al+ao)
	a = m.M
	if a4 == 0 {
		a5 = *I(p.Add(a, v(u(g))+16))
		ap = 24
		a6 = *I(p.Add(a, v(u(l))+16))
		a7 = Fn29606(m, a5+ap, a6+ap)
		a = m.M
		h = a7
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	as = *I(p.Add(a, u(l)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 16, 4)))
	au = as + at
	B = 2
	av = 1073741820
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(au)>>(uint(B)%32))&av)), 0, 4)))
	aw = 15
	ax = 248
	C = a8 + au&aw*ax
	ay = *I(p.Add(a, u(g)))
	az = at + ay
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(az)>>(uint(B)%32))&av)), 0, 4)))
	D = a9 + az&aw*ax
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	if ba != B {
		goto l
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 4)))
	if bb == 2 {
		bc = Fn36513(m, l2, g, l)
		a = m.M
		h = bc
		goto b
	}
l:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	r = 3
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 144, 4)))
	aC = base.B2i32(aA == r) & base.B2i32(aB == r)
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 144, 4)))
	aF = base.B2i32(aD != r) | base.B2i32(aE != r)
	if aF != 0 {
		goto m
	}
	if aC == 0 {
		h = 1
		goto b
	}
m:
	if aF&aC != 0 {
		h = 0
		goto b
	}
	n = 1
	aG = base.B2i32(aA == n) & base.B2i32(aB == n)
	aH = base.B2i32(aD != n) | base.B2i32(aE != n)
	if aH != 0 {
		goto n
	}
	if aG == 0 {
		aI = n
		goto o
	}
n:
	aI = base.B2i32(u(ay) < u(as)) & (aH&aG ^ 1)
o:
	h = aI
	goto b
}
func Fn36537(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, r, s, j, g, t, k, w, x, l, h, y, n, e, f d
	var z, A, o, C, E, F, G, H, J, K, q, L, N i
	b = Fn36600(m, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = Fn36600(m, l1, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(b)&9223372036854775807 {
		goto c
	}
	if 9218868437227405312 <= base.I64_reinterpret_f64(c)&9223372036854775807 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 34, 1))))
	if C != 1 {
		goto d
	}
	E = *I(p.Add(a, v(u(l1))+8))
	if E != 1 {
		g = c
		goto e
	}
	r = *D(p.Add(a, v(u(l1))+16))
	s = *D(p.Add(a, v(u(l1))+24))
	F = i(*B(p.Add(a, v(u(l1))+33)))
	if F != 0 {
		goto f
	}
	j = base.F64_neg(c)
g:
	g = base.F64_mul(r, base.F64_add(s, j))
e:
	if o == 1 {
		goto h
	}
	e = b
	f = g
b:
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = e
	*D(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, u(l0))) = 10841320
	return
a:
	return
c:
	q = Fn9036(m, 4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 9706668
	Fn9040(m, q, 9706680, 3542)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = *I(p.Add(a, v(u(l1))+8))
	if H != 1 {
		h = b
		goto i
	}
	w = *D(p.Add(a, v(u(l1))+16))
	x = *D(p.Add(a, v(u(l1))+24))
	J = i(*B(p.Add(a, v(u(l1))+33)))
	if J != 0 {
		goto j
	}
	l = base.F64_neg(b)
k:
	h = base.F64_mul(w, base.F64_add(x, l))
i:
	if o != 1 {
		e = c
		f = h
		goto b
	}
	y = *D(p.Add(a, v(u(l1))+16))
	K = i(*B(p.Add(a, v(u(l1))+32)))
	if K != 0 {
		goto l
	}
	n = base.F64_neg(c)
m:
	e = base.F64_mul(y, n)
	f = h
	goto b
f:
	j = c
	goto g
h:
	t = *D(p.Add(a, v(u(l1))+16))
	G = i(*B(p.Add(a, v(u(l1))+32)))
	if G != 0 {
		goto n
	}
	k = base.F64_neg(b)
o:
	e = base.F64_mul(t, k)
	f = g
	goto b
n:
	k = b
	goto o
j:
	l = b
	goto k
l:
	n = c
	goto m
}
func Fn36546(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, r, s, j, g, t, k, w, x, l, h, y, n, e, f d
	var z, A, o, C, E, F, G, H, J, K, q, L, N i
	b = Fn36607(m, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = Fn36607(m, l1, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(b)&9223372036854775807 {
		goto c
	}
	if 9218868437227405312 <= base.I64_reinterpret_f64(c)&9223372036854775807 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 34, 1))))
	if C != 1 {
		goto d
	}
	E = *I(p.Add(a, v(u(l1))+8))
	if E != 1 {
		g = c
		goto e
	}
	r = *D(p.Add(a, v(u(l1))+16))
	s = *D(p.Add(a, v(u(l1))+24))
	F = i(*B(p.Add(a, v(u(l1))+33)))
	if F != 0 {
		goto f
	}
	j = base.F64_neg(c)
g:
	g = base.F64_mul(r, base.F64_add(s, j))
e:
	if o == 1 {
		goto h
	}
	e = b
	f = g
b:
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = e
	*D(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, u(l0))) = 10841392
	return
a:
	return
c:
	q = Fn9036(m, 4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 9706668
	Fn9040(m, q, 9706680, 3542)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = *I(p.Add(a, v(u(l1))+8))
	if H != 1 {
		h = b
		goto i
	}
	w = *D(p.Add(a, v(u(l1))+16))
	x = *D(p.Add(a, v(u(l1))+24))
	J = i(*B(p.Add(a, v(u(l1))+33)))
	if J != 0 {
		goto j
	}
	l = base.F64_neg(b)
k:
	h = base.F64_mul(w, base.F64_add(x, l))
i:
	if o != 1 {
		e = c
		f = h
		goto b
	}
	y = *D(p.Add(a, v(u(l1))+16))
	K = i(*B(p.Add(a, v(u(l1))+32)))
	if K != 0 {
		goto l
	}
	n = base.F64_neg(c)
m:
	e = base.F64_mul(y, n)
	f = h
	goto b
f:
	j = c
	goto g
h:
	t = *D(p.Add(a, v(u(l1))+16))
	G = i(*B(p.Add(a, v(u(l1))+32)))
	if G != 0 {
		goto n
	}
	k = base.F64_neg(b)
o:
	e = base.F64_mul(t, k)
	f = g
	goto b
n:
	k = b
	goto o
j:
	l = b
	goto k
l:
	n = c
	goto m
}
func Fn37231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var t, f, b, u, a, v, g, w, x, h, j, k, y, z, A, c i
	var l, n, o, B, C, D, d, q, r, s, E, F, G, e i
	t = m.G0
	f = 144
	b = t - f
	m.G0 = b
	u = m.G0
	a = u - f
	m.G0 = a
	v = Fn37229(m, l4, l1, l0)
	g = Fn37229(m, l4, l2, l1)
	if v != 0 {
		if g == 0 {
			base.MemoryCopy(m, a, l0, i(144))
			base.MemoryCopy(m, l0, l1, i(144))
			base.MemoryCopy(m, l1, a, i(144))
			x = Fn37229(m, l4, l2, l1)
			if x == 0 {
			} else {
				base.MemoryCopy(m, a, l1, i(144))
				base.MemoryCopy(m, l1, l2, i(144))
				base.MemoryCopy(m, l2, a, i(144))
			}
		} else {
			base.MemoryCopy(m, a, l0, i(144))
			base.MemoryCopy(m, l0, l2, i(144))
			base.MemoryCopy(m, l2, a, i(144))
		}
	} else {
		if g == 0 {
		} else {
			base.MemoryCopy(m, a, l1, i(144))
			base.MemoryCopy(m, l1, l2, i(144))
			base.MemoryCopy(m, l2, a, i(144))
			w = Fn37229(m, l4, l1, l0)
			if w == 0 {
			} else {
				base.MemoryCopy(m, a, l0, i(144))
				base.MemoryCopy(m, l0, l1, i(144))
				base.MemoryCopy(m, l1, a, i(144))
			}
		}
	}
	m.G0 = a + 144
	h = 36
	j = l3 + h
	k = l2 + h
	y = Fn29683(m, j, k)
	if y == 0 {
		z = Fn29684(m, j, k)
		if z != 0 {
			A = Fn37239(m, l3, l2)
			c = A
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, b, l2, i(144))
		base.MemoryCopy(m, l2, l3, i(144))
		base.MemoryCopy(m, l3, b, i(144))
		l = 36
		n = l2 + l
		o = l1 + l
		B = Fn29683(m, n, o)
		if B == 0 {
			C = Fn29684(m, n, o)
			if C != 0 {
				D = Fn37239(m, l2, l1)
				d = D
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, b, l1, i(144))
			base.MemoryCopy(m, l1, l2, i(144))
			base.MemoryCopy(m, l2, b, i(144))
			q = 36
			r = l1 + q
			s = l0 + q
			E = Fn29683(m, r, s)
			if E == 0 {
				F = Fn29684(m, r, s)
				if F != 0 {
					G = Fn37239(m, l1, l0)
					e = G
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, b, l0, i(144))
				base.MemoryCopy(m, l0, l1, i(144))
				base.MemoryCopy(m, l1, b, i(144))
			}
		}
	}
	m.G0 = b + 144
	return
}
func Fn37253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var t, f, b, u, a, v, g, w, x, h, j, k, y, z, A, c i
	var l, n, o, B, C, D, d, q, r, s, E, F, G, e i
	t = m.G0
	f = 144
	b = t - f
	m.G0 = b
	u = m.G0
	a = u - f
	m.G0 = a
	v = Fn37251(m, l4, l1, l0)
	g = Fn37251(m, l4, l2, l1)
	if v != 0 {
		if g == 0 {
			base.MemoryCopy(m, a, l0, i(144))
			base.MemoryCopy(m, l0, l1, i(144))
			base.MemoryCopy(m, l1, a, i(144))
			x = Fn37251(m, l4, l2, l1)
			if x == 0 {
			} else {
				base.MemoryCopy(m, a, l1, i(144))
				base.MemoryCopy(m, l1, l2, i(144))
				base.MemoryCopy(m, l2, a, i(144))
			}
		} else {
			base.MemoryCopy(m, a, l0, i(144))
			base.MemoryCopy(m, l0, l2, i(144))
			base.MemoryCopy(m, l2, a, i(144))
		}
	} else {
		if g == 0 {
		} else {
			base.MemoryCopy(m, a, l1, i(144))
			base.MemoryCopy(m, l1, l2, i(144))
			base.MemoryCopy(m, l2, a, i(144))
			w = Fn37251(m, l4, l1, l0)
			if w == 0 {
			} else {
				base.MemoryCopy(m, a, l0, i(144))
				base.MemoryCopy(m, l0, l1, i(144))
				base.MemoryCopy(m, l1, a, i(144))
			}
		}
	}
	m.G0 = a + 144
	h = 92
	j = l3 + h
	k = l2 + h
	y = Fn29683(m, j, k)
	if y == 0 {
		z = Fn29684(m, j, k)
		if z != 0 {
			A = Fn37261(m, l3, l2)
			c = A
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, b, l2, i(144))
		base.MemoryCopy(m, l2, l3, i(144))
		base.MemoryCopy(m, l3, b, i(144))
		l = 92
		n = l2 + l
		o = l1 + l
		B = Fn29683(m, n, o)
		if B == 0 {
			C = Fn29684(m, n, o)
			if C != 0 {
				D = Fn37261(m, l2, l1)
				d = D
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, b, l1, i(144))
			base.MemoryCopy(m, l1, l2, i(144))
			base.MemoryCopy(m, l2, b, i(144))
			q = 92
			r = l1 + q
			s = l0 + q
			E = Fn29683(m, r, s)
			if E == 0 {
				F = Fn29684(m, r, s)
				if F != 0 {
					G = Fn37261(m, l1, l0)
					e = G
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, b, l0, i(144))
				base.MemoryCopy(m, l0, l1, i(144))
				base.MemoryCopy(m, l1, b, i(144))
			}
		}
	}
	m.G0 = b + 144
	return
}
func Fn37689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, x, y, z, g, c, h, A, C, E, j, k, F, G, H, K i
	var e, L, N, O, l, P, Q, R, S, T, U, V, W, X, Y, Z i
	var aa, ab, ac, ad, ae, af, n i
	var ag, ah, o, ai, aj, q, r, ak, al, s, am, an, t, w, ao d
	_, _, _, _, _, _, _, _, _, _, _, _ = F, S, T, U, V, W, X, Y, Z, aa, ab, af
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 97, 1))))
	if x != 1 {
		c = 3
	} else {
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		z = *I(p.Add(a, v(u(f))+76))
		if y+1 < z {
			g = 3
		} else {
			g = 2
		}
		c = g
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 97, 1))))
	if A != 1 {
		k = 3
	} else {
		C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		E = *I(p.Add(a, v(u(h))+76))
		if C+1 < E {
			j = 3
		} else {
			j = 2
		}
		k = j
	}
	F = base.B2i32(u(c) <= u(l2))
	if u(c) <= u(l2) {
		r = d(0)
	} else {
		switch l2 {
		default:
			G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			e = G
		case 1:
			H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
			e = H
		case 2:
			K = Fn32973(m, l0)
			a = m.M
			e = K
		}
		ag = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
		ah = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
		o = base.F64_sub(ag, ah)
		ai = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
		aj = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
		q = base.F64_sub(ai, aj)
		r = base.F64_add(base.F64_mul(o, o), base.F64_mul(q, q))
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 88, 8))) = r
	if 2 < u(k) {
		L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
		if L != 0 {
		} else {
			N = *I(p.Add(a, v(u(l1))+12))
			Fn32984(m, l1, N, l1+16)
			a = m.M
			O = 1
			*B(p.Add(a, v(u(l1))+32)) = b(O)
		}
		l = *I(p.Add(a, v(u(l1))+16))
		ak = *D(p.Add(a, v(u(l3))+8))
		al = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
		s = base.F64_sub(ak, al)
		am = *D(p.Add(a, v(u(l3))+16))
		an = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
		t = base.F64_sub(am, an)
		w = base.F64_add(base.F64_mul(s, s), base.F64_mul(t, t))
		*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 144, 8))) = w
		if u(c) <= u(l2) {
		} else {
			ao = *D(p.Add(a, v(u(l3))+88))
			if base.F64_lt(ao, w) == 0 {
				switch l2 + -1 {
				default:
					W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					Y = Fn32973(m, l0)
					a = m.M
				}
				switch l2 {
				default:
					Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					ab = Fn32973(m, l0)
					a = m.M
				}
				ac = i(*B(p.Add(a, v(u(l1))+32)))
				if ac != 0 {
				} else {
					ad = *I(p.Add(a, v(u(l1))+12))
					Fn32984(m, l1, ad, l1+16)
					a = m.M
					ae = 1
					*B(p.Add(a, v(u(l1))+32)) = b(ae)
				}
				af = *I(p.Add(a, v(u(l1))+16))
			} else {
				P = i(*B(p.Add(a, v(u(l1))+32)))
				if P != 0 {
				} else {
					Q = *I(p.Add(a, v(u(l1))+12))
					Fn32984(m, l1, Q, l1+16)
					a = m.M
					R = 1
					*B(p.Add(a, v(u(l1))+32)) = b(R)
				}
				S = *I(p.Add(a, v(u(l1))+16))
				switch l2 {
				default:
					T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				case 1:
					U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				case 2:
					V = Fn32973(m, l0)
					a = m.M
				}
			}
		}
	} else {
		*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 144, 8))) = 0
	}
	n = 4
	*I(p.Add(a, v(u(l3))+96)) = n
	*I(p.Add(a, v(u(l3))+40)) = n
	return
}
func Fn38272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, l, q, n, w, x, y, z, h, c, A, j, C, D, E, F i
	var G, H, J, K, L, N, e, O, P, r, Q, o, f, k, R, S i
	var T, U, V, W, X, Y, Z, aa, g, s, t, ab, ac, ad, ae i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	if u(d+-5) < 4294967292 {
		goto j
	}
	l = l2 + 36
	q = 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if n == 0 {
		h = q
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if w != x {
		h = q
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	h = base.B2i32(y != z)
d:
	*I(p.Add(a, u(l0))) = l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == 0 {
		goto e
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 13, 1))))
	if A != 1 {
		goto k
	}
	if h != 0 {
		goto l
	}
	j = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if C != D {
		e = j
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if E != F {
		e = j
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if G == H {
		goto m
	}
	J = Fn29699(m, l2+56)
	a = m.M
	if J == 0 {
		e = j
		goto a
	}
	K = *I(p.Add(a, v(u(c))+48))
	L = *I(p.Add(a, v(u(l2))+48))
	if K+1 != L {
		e = j
		goto a
	}
m:
	N = Fn29651(m, c, l2)
	a = m.M
	e = N
a:
	if e != 0 {
		goto n
	}
l:
	Fn38230(m, l1)
	a = m.M
	Fn37907(m, l1)
	a = m.M
f:
	O = 0
	*B(p.Add(a, v(u(l0))+13)) = b(O)
k:
	P = i(*B(p.Add(a, v(u(l0))+12)))
	if P == 0 {
		goto e
	}
	r = l0 + 12
	if h == 0 {
		o = r
		goto g
	}
	s = r
o:
	Fn38299(m, l1)
	a = m.M
	Fn37905(m, l1)
	a = m.M
	Fn37992(m, l1)
	a = m.M
	t = s
p:
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(ab)
e:
	switch d + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	*I(p.Add(a, v(u(l0))+4)) = l2
j:
	return
i:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if ad == 2 {
		goto c
	}
	ae = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(ae)
	goto c
h:
	ac = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 13, 1))) = b(ac)
	goto c
q:
	if d == 2 {
		goto i
	}
	t = o
	goto p
g:
	f = *I(p.Add(a, v(u(l0))+4))
	k = 0
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if R != S {
		g = k
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if T != U {
		g = k
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if V == W {
		goto r
	}
	X = Fn29699(m, l2+56)
	a = m.M
	if X == 0 {
		g = k
		goto b
	}
	Y = *I(p.Add(a, v(u(f))+48))
	Z = *I(p.Add(a, v(u(l2))+48))
	if Y+1 != Z {
		g = k
		goto b
	}
r:
	aa = Fn29651(m, f, l2)
	a = m.M
	g = aa
b:
	if g != 0 {
		goto q
	}
	s = o
	goto o
s:
	Q = i(*B(p.Add(a, v(u(l0))+12)))
	if Q == 0 {
		goto h
	}
	o = l0 + 12
	goto g
n:
	if d == 1 {
		goto s
	}
	goto f
	goto f
}
func Fn38278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, l, q, n, w, x, y, z, h, c, A, j, C, D, E, F i
	var G, H, J, K, L, N, e, O, P, r, Q, o, f, k, R, S i
	var T, U, V, W, X, Y, Z, aa, g, s, t, ab, ac, ad, ae i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if u(d+-5) < 4294967292 {
		goto j
	}
	l = l2 + 92
	q = 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if n == 0 {
		h = q
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if w != x {
		h = q
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	h = base.B2i32(y != z)
d:
	*I(p.Add(a, u(l0))) = l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == 0 {
		goto e
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 13, 1))))
	if A != 1 {
		goto k
	}
	if h != 0 {
		goto l
	}
	j = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if C != D {
		e = j
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 100, 4)))
	if E != F {
		e = j
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if G == H {
		goto m
	}
	J = Fn29699(m, l2+112)
	a = m.M
	if J == 0 {
		e = j
		goto a
	}
	K = *I(p.Add(a, v(u(c))+104))
	L = *I(p.Add(a, v(u(l2))+104))
	if K+1 != L {
		e = j
		goto a
	}
m:
	N = Fn29651(m, c, l2)
	a = m.M
	e = N
a:
	if e != 0 {
		goto n
	}
l:
	Fn37992(m, l1)
	a = m.M
	Fn37919(m, l1)
	a = m.M
f:
	O = 0
	*B(p.Add(a, v(u(l0))+13)) = b(O)
k:
	P = i(*B(p.Add(a, v(u(l0))+12)))
	if P == 0 {
		goto e
	}
	r = l0 + 12
	if h == 0 {
		o = r
		goto g
	}
	s = r
o:
	Fn38299(m, l1)
	a = m.M
	Fn38103(m, l1)
	a = m.M
	Fn38230(m, l1)
	a = m.M
	t = s
p:
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(ab)
e:
	switch d + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	*I(p.Add(a, v(u(l0))+4)) = l2
j:
	return
i:
	ad = *I(p.Add(a, v(u(l2))+32))
	if ad == 2 {
		goto c
	}
	ae = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(ae)
	goto c
h:
	ac = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 13, 1))) = b(ac)
	goto c
q:
	if d == 2 {
		goto i
	}
	t = o
	goto p
g:
	f = *I(p.Add(a, v(u(l0))+4))
	k = 0
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if R != S {
		g = k
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 100, 4)))
	if T != U {
		g = k
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if V == W {
		goto r
	}
	X = Fn29699(m, l2+112)
	a = m.M
	if X == 0 {
		g = k
		goto b
	}
	Y = *I(p.Add(a, v(u(f))+104))
	Z = *I(p.Add(a, v(u(l2))+104))
	if Y+1 != Z {
		g = k
		goto b
	}
r:
	aa = Fn29651(m, f, l2)
	a = m.M
	g = aa
b:
	if g != 0 {
		goto q
	}
	s = o
	goto o
s:
	Q = i(*B(p.Add(a, v(u(l0))+12)))
	if Q == 0 {
		goto h
	}
	o = l0 + 12
	goto g
n:
	if d == 1 {
		goto s
	}
	goto f
	goto f
}
func Fn38586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, l, q, n, w, x, y, z, h, c, A, j, C, D, E, F i
	var G, H, J, K, L, N, e, O, P, r, Q, o, f, k, R, S i
	var T, U, V, W, X, Y, Z, aa, g, s, t, ab, ac, ad, ae i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	if u(d+-5) < 4294967292 {
		goto j
	}
	l = l2 + 36
	q = 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if n == 0 {
		h = q
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if w != x {
		h = q
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	h = base.B2i32(y != z)
d:
	*I(p.Add(a, u(l0))) = l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == 0 {
		goto e
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 13, 1))))
	if A != 1 {
		goto k
	}
	if h != 0 {
		goto l
	}
	j = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if C != D {
		e = j
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if E != F {
		e = j
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if G == H {
		goto m
	}
	J = Fn29699(m, l2+56)
	a = m.M
	if J == 0 {
		e = j
		goto a
	}
	K = *I(p.Add(a, v(u(c))+48))
	L = *I(p.Add(a, v(u(l2))+48))
	if K+1 != L {
		e = j
		goto a
	}
m:
	N = Fn30112(m, c, l2)
	a = m.M
	e = N
a:
	if e != 0 {
		goto n
	}
l:
	Fn38230(m, l1)
	a = m.M
	Fn37907(m, l1)
	a = m.M
f:
	O = 0
	*B(p.Add(a, v(u(l0))+13)) = b(O)
k:
	P = i(*B(p.Add(a, v(u(l0))+12)))
	if P == 0 {
		goto e
	}
	r = l0 + 12
	if h == 0 {
		o = r
		goto g
	}
	s = r
o:
	Fn38299(m, l1)
	a = m.M
	Fn37905(m, l1)
	a = m.M
	Fn37992(m, l1)
	a = m.M
	t = s
p:
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(ab)
e:
	switch d + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	*I(p.Add(a, v(u(l0))+4)) = l2
j:
	return
i:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if ad == 2 {
		goto c
	}
	ae = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(ae)
	goto c
h:
	ac = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 13, 1))) = b(ac)
	goto c
q:
	if d == 2 {
		goto i
	}
	t = o
	goto p
g:
	f = *I(p.Add(a, v(u(l0))+4))
	k = 0
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if R != S {
		g = k
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if T != U {
		g = k
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if V == W {
		goto r
	}
	X = Fn29699(m, l2+56)
	a = m.M
	if X == 0 {
		g = k
		goto b
	}
	Y = *I(p.Add(a, v(u(f))+48))
	Z = *I(p.Add(a, v(u(l2))+48))
	if Y+1 != Z {
		g = k
		goto b
	}
r:
	aa = Fn30112(m, f, l2)
	a = m.M
	g = aa
b:
	if g != 0 {
		goto q
	}
	s = o
	goto o
s:
	Q = i(*B(p.Add(a, v(u(l0))+12)))
	if Q == 0 {
		goto h
	}
	o = l0 + 12
	goto g
n:
	if d == 1 {
		goto s
	}
	goto f
	goto f
}
func Fn38592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, l, q, n, w, x, y, z, h, c, A, j, C, D, E, F i
	var G, H, J, K, L, N, e, O, P, r, Q, o, f, k, R, S i
	var T, U, V, W, X, Y, Z, aa, g, s, t, ab, ac, ad, ae i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if u(d+-5) < 4294967292 {
		goto j
	}
	l = l2 + 92
	q = 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if n == 0 {
		h = q
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if w != x {
		h = q
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	h = base.B2i32(y != z)
d:
	*I(p.Add(a, u(l0))) = l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == 0 {
		goto e
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 13, 1))))
	if A != 1 {
		goto k
	}
	if h != 0 {
		goto l
	}
	j = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if C != D {
		e = j
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 100, 4)))
	if E != F {
		e = j
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if G == H {
		goto m
	}
	J = Fn29699(m, l2+112)
	a = m.M
	if J == 0 {
		e = j
		goto a
	}
	K = *I(p.Add(a, v(u(c))+104))
	L = *I(p.Add(a, v(u(l2))+104))
	if K+1 != L {
		e = j
		goto a
	}
m:
	N = Fn30112(m, c, l2)
	a = m.M
	e = N
a:
	if e != 0 {
		goto n
	}
l:
	Fn37992(m, l1)
	a = m.M
	Fn37919(m, l1)
	a = m.M
f:
	O = 0
	*B(p.Add(a, v(u(l0))+13)) = b(O)
k:
	P = i(*B(p.Add(a, v(u(l0))+12)))
	if P == 0 {
		goto e
	}
	r = l0 + 12
	if h == 0 {
		o = r
		goto g
	}
	s = r
o:
	Fn38299(m, l1)
	a = m.M
	Fn38103(m, l1)
	a = m.M
	Fn38230(m, l1)
	a = m.M
	t = s
p:
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(ab)
e:
	switch d + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	*I(p.Add(a, v(u(l0))+4)) = l2
j:
	return
i:
	ad = *I(p.Add(a, v(u(l2))+32))
	if ad == 2 {
		goto c
	}
	ae = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(ae)
	goto c
h:
	ac = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 13, 1))) = b(ac)
	goto c
q:
	if d == 2 {
		goto i
	}
	t = o
	goto p
g:
	f = *I(p.Add(a, v(u(l0))+4))
	k = 0
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if R != S {
		g = k
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 100, 4)))
	if T != U {
		g = k
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if V == W {
		goto r
	}
	X = Fn29699(m, l2+112)
	a = m.M
	if X == 0 {
		g = k
		goto b
	}
	Y = *I(p.Add(a, v(u(f))+104))
	Z = *I(p.Add(a, v(u(l2))+104))
	if Y+1 != Z {
		g = k
		goto b
	}
r:
	aa = Fn30112(m, f, l2)
	a = m.M
	g = aa
b:
	if g != 0 {
		goto q
	}
	s = o
	goto o
s:
	Q = i(*B(p.Add(a, v(u(l0))+12)))
	if Q == 0 {
		goto h
	}
	o = l0 + 12
	goto g
n:
	if d == 1 {
		goto s
	}
	goto f
	goto f
}
func Fn38817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var t, f, b, u, a, v, g, w, x, h, j, k, y, z, A, c i
	var l, n, o, B, C, D, d, q, r, s, E, F, G, e i
	t = m.G0
	f = 160
	b = t - f
	m.G0 = b
	u = m.G0
	a = u - f
	m.G0 = a
	v = Fn38815(m, l4, l1, l0)
	g = Fn38815(m, l4, l2, l1)
	if v != 0 {
		if g == 0 {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l1, i(160))
			base.MemoryCopy(m, l1, a, i(160))
			x = Fn38815(m, l4, l2, l1)
			if x == 0 {
			} else {
				base.MemoryCopy(m, a, l1, i(160))
				base.MemoryCopy(m, l1, l2, i(160))
				base.MemoryCopy(m, l2, a, i(160))
			}
		} else {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
		}
	} else {
		if g == 0 {
		} else {
			base.MemoryCopy(m, a, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
			w = Fn38815(m, l4, l1, l0)
			if w == 0 {
			} else {
				base.MemoryCopy(m, a, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, a, i(160))
			}
		}
	}
	m.G0 = a + 160
	h = 36
	j = l3 + h
	k = l2 + h
	y = Fn29683(m, j, k)
	if y == 0 {
		z = Fn29684(m, j, k)
		if z != 0 {
			A = Fn38825(m, l3, l2)
			c = A
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, b, l2, i(160))
		base.MemoryCopy(m, l2, l3, i(160))
		base.MemoryCopy(m, l3, b, i(160))
		l = 36
		n = l2 + l
		o = l1 + l
		B = Fn29683(m, n, o)
		if B == 0 {
			C = Fn29684(m, n, o)
			if C != 0 {
				D = Fn38825(m, l2, l1)
				d = D
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, b, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, b, i(160))
			q = 36
			r = l1 + q
			s = l0 + q
			E = Fn29683(m, r, s)
			if E == 0 {
				F = Fn29684(m, r, s)
				if F != 0 {
					G = Fn38825(m, l1, l0)
					e = G
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, b, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, b, i(160))
			}
		}
	}
	m.G0 = b + 160
	return
}
func Fn39067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var t, f, b, u, a, v, g, w, x, h, j, k, y, z, A, c i
	var l, n, o, B, C, D, d, q, r, s, E, F, G, e i
	t = m.G0
	f = 160
	b = t - f
	m.G0 = b
	u = m.G0
	a = u - f
	m.G0 = a
	v = Fn39065(m, l4, l1, l0)
	g = Fn39065(m, l4, l2, l1)
	if v != 0 {
		if g == 0 {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l1, i(160))
			base.MemoryCopy(m, l1, a, i(160))
			x = Fn39065(m, l4, l2, l1)
			if x == 0 {
			} else {
				base.MemoryCopy(m, a, l1, i(160))
				base.MemoryCopy(m, l1, l2, i(160))
				base.MemoryCopy(m, l2, a, i(160))
			}
		} else {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
		}
	} else {
		if g == 0 {
		} else {
			base.MemoryCopy(m, a, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
			w = Fn39065(m, l4, l1, l0)
			if w == 0 {
			} else {
				base.MemoryCopy(m, a, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, a, i(160))
			}
		}
	}
	m.G0 = a + 160
	h = 36
	j = l3 + h
	k = l2 + h
	y = Fn29683(m, j, k)
	if y == 0 {
		z = Fn29684(m, j, k)
		if z != 0 {
			A = Fn39075(m, l3, l2)
			c = A
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, b, l2, i(160))
		base.MemoryCopy(m, l2, l3, i(160))
		base.MemoryCopy(m, l3, b, i(160))
		l = 36
		n = l2 + l
		o = l1 + l
		B = Fn29683(m, n, o)
		if B == 0 {
			C = Fn29684(m, n, o)
			if C != 0 {
				D = Fn39075(m, l2, l1)
				d = D
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, b, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, b, i(160))
			q = 36
			r = l1 + q
			s = l0 + q
			E = Fn29683(m, r, s)
			if E == 0 {
				F = Fn29684(m, r, s)
				if F != 0 {
					G = Fn39075(m, l1, l0)
					e = G
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, b, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, b, i(160))
			}
		}
	}
	m.G0 = b + 160
	return
}
func Fn39480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, q, c, d, r, s, t, j, w, e, k, x, y, z, A, C i
	var f, l, D, E, F, g, G, n, H, J, o, K i
	if l2 < l3 {
		goto c
	}
	h = l2
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	c = l2
	d = l2 * 24
e:
	if h == c {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r == 7 {
		goto a
	}
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	j = t + q*44
	if -1 < c {
		goto g
	}
	e = j + 4
h:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if k == x {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, v(u(l0))+16))
	A = Fn30703(m, k, y, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto i
	}
	f = *I(p.Add(a, v(u(l0))+12))
	if A < 1 {
		goto j
	}
	l = 5
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if 247 < u((D+-58)&255) {
		g = l
		goto b
	}
	E = 50
	*B(p.Add(a, u(f))) = b(E)
	g = l
b:
	G = *I(p.Add(a, v(u(l0))+20))
	n = G | g
	*I(p.Add(a, v(u(l0))+20)) = n
	if n == 7 {
		o = 1
		goto k
	}
	H = *I(p.Add(a, v(u(l0))+12))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 9, 1))))
	o = J
k:
	K = o & 1
	*B(p.Add(a, v(u(l0))+8)) = b(K)
a:
	c = c + 1
	d = d + 24
	goto e
c:
	h = l3
	goto d
f:
	return
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	e = w + d
	goto h
i:
	return
j:
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 9, 1))) = b(F)
	g = 2
	goto b
}
func Fn39493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, q, c, d, r, s, t, j, w, e, k, x, y, z, A, C i
	var f, l, D, E, F, g, G, n, H, J, o, K i
	if l2 < l3 {
		goto c
	}
	h = l2
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	c = l2
	d = l2 * 24
e:
	if h == c {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r == 7 {
		goto a
	}
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	j = t + q*44
	if -1 < c {
		goto g
	}
	e = j + 4
h:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if k == x {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, v(u(l0))+16))
	A = Fn30711(m, k, y, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto i
	}
	f = *I(p.Add(a, v(u(l0))+12))
	if A < 1 {
		goto j
	}
	l = 5
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if 247 < u((D+-58)&255) {
		g = l
		goto b
	}
	E = 50
	*B(p.Add(a, u(f))) = b(E)
	g = l
b:
	G = *I(p.Add(a, v(u(l0))+20))
	n = G | g
	*I(p.Add(a, v(u(l0))+20)) = n
	if n == 7 {
		o = 1
		goto k
	}
	H = *I(p.Add(a, v(u(l0))+12))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 9, 1))))
	o = J
k:
	K = o & 1
	*B(p.Add(a, v(u(l0))+8)) = b(K)
a:
	c = c + 1
	d = d + 24
	goto e
c:
	h = l3
	goto d
f:
	return
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	e = w + d
	goto h
i:
	return
j:
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 9, 1))) = b(F)
	g = 2
	goto b
}
func Fn39612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, q, c, d, r, s, t, j, w, e, k, x, y, z, A, C i
	var f, l, D, E, F, g, G, n, H, J, o, K i
	if l2 < l3 {
		goto c
	}
	h = l2
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	c = l2
	d = l2 * 24
e:
	if h == c {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r == 7 {
		goto a
	}
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	j = t + q*44
	if -1 < c {
		goto g
	}
	e = j + 4
h:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if k == x {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, v(u(l0))+16))
	A = Fn29357(m, k, y, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto i
	}
	f = *I(p.Add(a, v(u(l0))+12))
	if A < 1 {
		goto j
	}
	l = 5
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if 247 < u((D+-58)&255) {
		g = l
		goto b
	}
	E = 50
	*B(p.Add(a, u(f))) = b(E)
	g = l
b:
	G = *I(p.Add(a, v(u(l0))+20))
	n = G | g
	*I(p.Add(a, v(u(l0))+20)) = n
	if n == 7 {
		o = 1
		goto k
	}
	H = *I(p.Add(a, v(u(l0))+12))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 9, 1))))
	o = J
k:
	K = o & 1
	*B(p.Add(a, v(u(l0))+8)) = b(K)
a:
	c = c + 1
	d = d + 24
	goto e
c:
	h = l3
	goto d
f:
	return
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	e = w + d
	goto h
i:
	return
j:
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 9, 1))) = b(F)
	g = 2
	goto b
}
func Fn39625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, q, c, d, r, s, t, j, w, e, k, x, y, z, A, C i
	var f, l, D, E, F, g, G, n, H, J, o, K i
	if l2 < l3 {
		goto c
	}
	h = l2
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	c = l2
	d = l2 * 24
e:
	if h == c {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r == 7 {
		goto a
	}
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	j = t + q*44
	if -1 < c {
		goto g
	}
	e = j + 4
h:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if k == x {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, v(u(l0))+16))
	A = Fn30373(m, k, y, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto i
	}
	f = *I(p.Add(a, v(u(l0))+12))
	if A < 1 {
		goto j
	}
	l = 5
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if 247 < u((D+-58)&255) {
		g = l
		goto b
	}
	E = 50
	*B(p.Add(a, u(f))) = b(E)
	g = l
b:
	G = *I(p.Add(a, v(u(l0))+20))
	n = G | g
	*I(p.Add(a, v(u(l0))+20)) = n
	if n == 7 {
		o = 1
		goto k
	}
	H = *I(p.Add(a, v(u(l0))+12))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 9, 1))))
	o = J
k:
	K = o & 1
	*B(p.Add(a, v(u(l0))+8)) = b(K)
a:
	c = c + 1
	d = d + 24
	goto e
c:
	h = l3
	goto d
f:
	return
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	e = w + d
	goto h
i:
	return
j:
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 9, 1))) = b(F)
	g = 2
	goto b
}
func Fn39700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var t, f, b, u, a, v, g, w, x, h, j, k, y, z, A, c i
	var l, n, o, B, C, D, d, q, r, s, E, F, G, e i
	t = m.G0
	f = 160
	b = t - f
	m.G0 = b
	u = m.G0
	a = u - f
	m.G0 = a
	v = Fn39698(m, l4, l1, l0)
	g = Fn39698(m, l4, l2, l1)
	if v != 0 {
		if g == 0 {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l1, i(160))
			base.MemoryCopy(m, l1, a, i(160))
			x = Fn39698(m, l4, l2, l1)
			if x == 0 {
			} else {
				base.MemoryCopy(m, a, l1, i(160))
				base.MemoryCopy(m, l1, l2, i(160))
				base.MemoryCopy(m, l2, a, i(160))
			}
		} else {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
		}
	} else {
		if g == 0 {
		} else {
			base.MemoryCopy(m, a, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
			w = Fn39698(m, l4, l1, l0)
			if w == 0 {
			} else {
				base.MemoryCopy(m, a, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, a, i(160))
			}
		}
	}
	m.G0 = a + 160
	h = 36
	j = l3 + h
	k = l2 + h
	y = Fn29683(m, j, k)
	if y == 0 {
		z = Fn29684(m, j, k)
		if z != 0 {
			A = Fn39708(m, l3, l2)
			c = A
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, b, l2, i(160))
		base.MemoryCopy(m, l2, l3, i(160))
		base.MemoryCopy(m, l3, b, i(160))
		l = 36
		n = l2 + l
		o = l1 + l
		B = Fn29683(m, n, o)
		if B == 0 {
			C = Fn29684(m, n, o)
			if C != 0 {
				D = Fn39708(m, l2, l1)
				d = D
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, b, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, b, i(160))
			q = 36
			r = l1 + q
			s = l0 + q
			E = Fn29683(m, r, s)
			if E == 0 {
				F = Fn29684(m, r, s)
				if F != 0 {
					G = Fn39708(m, l1, l0)
					e = G
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, b, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, b, i(160))
			}
		}
	}
	m.G0 = b + 160
	return
}
func Fn39719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var t, f, b, u, a, v, g, w, x, h, j, k, y, z, A, c i
	var l, n, o, B, C, D, d, q, r, s, E, F, G, e i
	t = m.G0
	f = 160
	b = t - f
	m.G0 = b
	u = m.G0
	a = u - f
	m.G0 = a
	v = Fn39717(m, l4, l1, l0)
	g = Fn39717(m, l4, l2, l1)
	if v != 0 {
		if g == 0 {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l1, i(160))
			base.MemoryCopy(m, l1, a, i(160))
			x = Fn39717(m, l4, l2, l1)
			if x == 0 {
			} else {
				base.MemoryCopy(m, a, l1, i(160))
				base.MemoryCopy(m, l1, l2, i(160))
				base.MemoryCopy(m, l2, a, i(160))
			}
		} else {
			base.MemoryCopy(m, a, l0, i(160))
			base.MemoryCopy(m, l0, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
		}
	} else {
		if g == 0 {
		} else {
			base.MemoryCopy(m, a, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, a, i(160))
			w = Fn39717(m, l4, l1, l0)
			if w == 0 {
			} else {
				base.MemoryCopy(m, a, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, a, i(160))
			}
		}
	}
	m.G0 = a + 160
	h = 100
	j = l3 + h
	k = l2 + h
	y = Fn29683(m, j, k)
	if y == 0 {
		z = Fn29684(m, j, k)
		if z != 0 {
			A = Fn39727(m, l3, l2)
			c = A
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, b, l2, i(160))
		base.MemoryCopy(m, l2, l3, i(160))
		base.MemoryCopy(m, l3, b, i(160))
		l = 100
		n = l2 + l
		o = l1 + l
		B = Fn29683(m, n, o)
		if B == 0 {
			C = Fn29684(m, n, o)
			if C != 0 {
				D = Fn39727(m, l2, l1)
				d = D
			} else {
				d = 0
			}
		} else {
			d = 1
		}
		if d == 0 {
		} else {
			base.MemoryCopy(m, b, l1, i(160))
			base.MemoryCopy(m, l1, l2, i(160))
			base.MemoryCopy(m, l2, b, i(160))
			q = 100
			r = l1 + q
			s = l0 + q
			E = Fn29683(m, r, s)
			if E == 0 {
				F = Fn29684(m, r, s)
				if F != 0 {
					G = Fn39727(m, l1, l0)
					e = G
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, b, l0, i(160))
				base.MemoryCopy(m, l0, l1, i(160))
				base.MemoryCopy(m, l1, b, i(160))
			}
		}
	}
	m.G0 = b + 160
	return
}
func Fn39964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var z, c, A, C, h, g, E, F, e, G, H, l, f, J i
	var n, o, K, L, q, r, N, O, P, Q, s, t, R, j, S, T d
	var U, k, w, x, y, V d
	z = m.G0
	c = z - 64
	m.G0 = c
	if l3 != 0 {
		if l3 == 1 {
			J = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
			*I(p.Add(a, v(u(l4))+8)) = J + 1
		} else {
			C = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
			*I(p.Add(a, v(u(l4))+12)) = C + 1
			h = 32
			g = c + h
			E = 0
			F = m.G0
			e = F - h
			m.G0 = e
			Fn29646(m, e, l1, l2)
			a = m.M
			*B(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 1))) = b(E)
			n = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			*D(p.Add(a, u(g))) = n
			o = *D(p.Add(a, u(e)))
			*D(p.Add(a, v(u(g))+8)) = base.F64_neg(o)
			K = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
			L = *D(p.Add(a, v(u(l1))+8))
			*D(p.Add(a, v(u(g))+16)) = base.F64_sub(base.F64_mul(o, K), base.F64_mul(n, L))
			m.G0 = e + h
			G = 0
			H = m.G0
			l = 32
			f = H - l
			m.G0 = f
			Fn29646(m, f, l2, l1)
			a = m.M
			*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(G)
			q = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			*D(p.Add(a, u(c))) = q
			r = *D(p.Add(a, u(f)))
			*D(p.Add(a, v(u(c))+8)) = base.F64_neg(r)
			N = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
			O = *D(p.Add(a, v(u(l2))+8))
			*D(p.Add(a, v(u(c))+16)) = base.F64_sub(base.F64_mul(r, N), base.F64_mul(q, O))
			m.G0 = f + l
			P = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
			Q = *D(p.Add(a, v(u(c))+32))
			s = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
			t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
			R = *D(p.Add(a, v(u(c))+40))
			j = base.F64_add(P, base.F64_add(base.F64_mul(Q, s), base.F64_mul(t, R)))
			if base.F64_ge(j, d(0)) == 0 {
			} else {
				S = *D(p.Add(a, v(u(c))+16))
				T = *D(p.Add(a, u(c)))
				U = *D(p.Add(a, v(u(c))+8))
				k = base.F64_add(S, base.F64_add(base.F64_mul(T, s), base.F64_mul(t, U)))
				if base.F64_ge(k, d(0)) == 0 {
				} else {
					w = base.F64_add(j, k)
					if base.F64_gt(w, d(0)) == 0 {
					} else {
						if l3 == 2 {
							x = k
						} else {
							x = j
						}
						y = base.F64_div(x, w)
						V = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 8)))
						if base.F64_lt(y, V) == 0 {
						} else {
							*D(p.Add(a, v(u(l4))+16)) = y
						}
					}
				}
			}
		}
	} else {
		A = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
		*I(p.Add(a, v(u(l4))+4)) = A + 1
	}
	m.G0 = c + 64
	return
}
func Fn40217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, c, w, x, e, y, z, A i
	var C, E, h, F, G, j, H, J, K, L, k, N, O, l, P, Q d
	var R, S, n, o, T, f, U, V, W, g, q, r, s, X d
	t = m.G0
	c = t - 64
	m.G0 = c
	if l3 != 0 {
		if l3 == 1 {
			A = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
			*I(p.Add(a, v(u(l4))+8)) = A + 1
		} else {
			x = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
			*I(p.Add(a, v(u(l4))+12)) = x + 1
			e = c + 32
			y = 0
			*B(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 1))) = b(y)
			C = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
			E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
			h = base.F64_sub(C, E)
			*D(p.Add(a, u(e))) = h
			F = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
			G = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
			j = base.F64_sub(F, G)
			*D(p.Add(a, v(u(e))+8)) = base.F64_neg(j)
			H = *D(p.Add(a, v(u(l1))+16))
			J = *D(p.Add(a, v(u(l1))+8))
			*D(p.Add(a, v(u(e))+16)) = base.F64_sub(base.F64_mul(j, H), base.F64_mul(h, J))
			z = 0
			*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(z)
			K = *D(p.Add(a, v(u(l1))+8))
			L = *D(p.Add(a, v(u(l2))+8))
			k = base.F64_sub(K, L)
			*D(p.Add(a, u(c))) = k
			N = *D(p.Add(a, v(u(l2))+16))
			O = *D(p.Add(a, v(u(l1))+16))
			l = base.F64_sub(N, O)
			*D(p.Add(a, v(u(c))+8)) = base.F64_neg(l)
			P = *D(p.Add(a, v(u(l2))+16))
			Q = *D(p.Add(a, v(u(l2))+8))
			*D(p.Add(a, v(u(c))+16)) = base.F64_sub(base.F64_mul(l, P), base.F64_mul(k, Q))
			R = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
			S = *D(p.Add(a, v(u(c))+32))
			n = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
			o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
			T = *D(p.Add(a, v(u(c))+40))
			f = base.F64_add(R, base.F64_add(base.F64_mul(S, n), base.F64_mul(o, T)))
			if base.F64_ge(f, d(0)) == 0 {
			} else {
				U = *D(p.Add(a, v(u(c))+16))
				V = *D(p.Add(a, u(c)))
				W = *D(p.Add(a, v(u(c))+8))
				g = base.F64_add(U, base.F64_add(base.F64_mul(V, n), base.F64_mul(o, W)))
				if base.F64_ge(g, d(0)) == 0 {
				} else {
					q = base.F64_add(f, g)
					if base.F64_gt(q, d(0)) == 0 {
					} else {
						if l3 == 2 {
							r = g
						} else {
							r = f
						}
						s = base.F64_div(r, q)
						X = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 8)))
						if base.F64_lt(s, X) == 0 {
						} else {
							*D(p.Add(a, v(u(l4))+16)) = s
						}
					}
				}
			}
		}
	} else {
		w = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
		*I(p.Add(a, v(u(l4))+4)) = w + 1
	}
	m.G0 = c + 64
	return
}
func Fn40433(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, w, h, e, x, y, z, j, A, B, C, f, b, S, k, E i
	var T, F, G, H, J, U, l, n, o, q, c, r, V, K, L, N i
	var O, W, X, Y, Z, P, s, Q, t, R d
	g = (l1 - l0) >> 4
	if g < 2 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	O = *D(p.Add(a, u(l0)))
	h = 0
	e = l0
d:
	x = 1
	y = h << (uint(x) % 32)
	z = y | x
	j = e + h<<4
	A = j + 16
	B = y + 2
	if B < g {
		goto e
	}
	f = z
	b = A
b:
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = Y
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = S
	if f <= i(u(g+-2)>>1) {
		h = f
		e = b
		goto d
	}
	k = l1 + -16
	if b != k {
		goto f
	}
	*I(p.Add(a, v(u(b))+8)) = w
	*D(p.Add(a, u(b))) = O
	return
a:
	return
e:
	W = *D(p.Add(a, base.MemoryEA(m, v(u(j+16)), 0, 8)))
	C = j + 32
	X = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	if base.F64_lt(W, X) == 0 {
		f = z
		b = A
		goto b
	}
	f = B
	b = C
	goto b
f:
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*D(p.Add(a, u(b))) = Z
	E = l1 + -8
	T = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = T
	*D(p.Add(a, u(k))) = O
	*I(p.Add(a, u(E))) = w
	F = (b + 16 - l0) >> 4
	if F < 2 {
		goto c
	}
	G = i(u(F+-2) >> 1)
	H = l0 + G<<4
	P = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	N = 0
	J = b + N
	s = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 8)))
	if base.F64_lt(P, s) == N {
		goto c
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	n = J
	q = G
	r = H
	t = P
	l = n
	o = q
	c = r
	Q = t
g:
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = Q
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = V
	if o == 0 {
		goto h
	}
	K = i(u(o+-1) >> 1)
	L = l0 + K<<4
	R = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	if base.F64_lt(R, s) != 0 {
		n = c
		q = K
		r = L
		t = R
		l = n
		o = q
		c = r
		Q = t
		goto g
	}
h:
	*I(p.Add(a, v(u(c))+8)) = U
	*D(p.Add(a, u(c))) = s
c:
	goto a
	goto a
}
func Fn40472(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, w, h, e, x, y, z, j, A, B, C, f, b, S, k, E i
	var T, F, G, H, J, U, l, n, o, q, c, r, V, K, L, N i
	var O, W, X, Y, Z, P, s, Q, t, R d
	g = (l1 - l0) >> 4
	if g < 2 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	O = *D(p.Add(a, u(l0)))
	h = 0
	e = l0
d:
	x = 1
	y = h << (uint(x) % 32)
	z = y | x
	j = e + h<<4
	A = j + 16
	B = y + 2
	if B < g {
		goto e
	}
	f = z
	b = A
b:
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = Y
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = S
	if f <= i(u(g+-2)>>1) {
		h = f
		e = b
		goto d
	}
	k = l1 + -16
	if b != k {
		goto f
	}
	*I(p.Add(a, v(u(b))+8)) = w
	*D(p.Add(a, u(b))) = O
	return
a:
	return
e:
	W = *D(p.Add(a, base.MemoryEA(m, v(u(j+16)), 0, 8)))
	C = j + 32
	X = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	if base.F64_lt(W, X) == 0 {
		f = z
		b = A
		goto b
	}
	f = B
	b = C
	goto b
f:
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*D(p.Add(a, u(b))) = Z
	E = l1 + -8
	T = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = T
	*D(p.Add(a, u(k))) = O
	*I(p.Add(a, u(E))) = w
	F = (b + 16 - l0) >> 4
	if F < 2 {
		goto c
	}
	G = i(u(F+-2) >> 1)
	H = l0 + G<<4
	P = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	N = 0
	J = b + N
	s = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 8)))
	if base.F64_lt(P, s) == N {
		goto c
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	n = J
	q = G
	r = H
	t = P
	l = n
	o = q
	c = r
	Q = t
g:
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = Q
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = V
	if o == 0 {
		goto h
	}
	K = i(u(o+-1) >> 1)
	L = l0 + K<<4
	R = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	if base.F64_lt(R, s) != 0 {
		n = c
		q = K
		r = L
		t = R
		l = n
		o = q
		c = r
		Q = t
		goto g
	}
h:
	*I(p.Add(a, v(u(c))+8)) = U
	*D(p.Add(a, u(c))) = s
c:
	goto a
	goto a
}
func Fn42068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, h, c, k, l, n, o, q, e, r, s, t, w, x, g i
	var y d
	var z, A, B, C j
	_, _ = o, w
	f = m.G0
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	b = Fn9012(m, 368)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if base.F64_eq(y, d(0)) != 0 {
		goto d
	}
	c = Fn41958(m, b, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10901412
	Fn42069(m, l1, c+8, c+296)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	g = 10900940
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = g
	return b
a:
	return 0
d:
	e = Fn41958(m, b, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10901900
	Fn42069(m, l1, e+8, e+296)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	g = 10901436
	goto f
b:
	q = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, b, 368)
	a = m.M
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
e:
	n = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10893948
	o = Fn41872(m, c+8)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto b
c:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, b, 368)
	a = m.M
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
g:
	t = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10893948
	w = Fn41872(m, e+8)
	a = m.M
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto c
}
func Fn42081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, h, c, k, l, n, o, q, e, r, s, t, w, x, g i
	var y d
	var z, A, B, C j
	_, _ = o, w
	f = m.G0
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	b = Fn9012(m, 352)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if base.F64_eq(y, d(0)) != 0 {
		goto d
	}
	c = Fn41958(m, b, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10902528
	Fn42082(m, l1, c+8, c+296)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	g = 10902064
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = g
	return b
a:
	return 0
d:
	e = Fn41958(m, b, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10903016
	Fn42082(m, l1, e+8, e+296)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	g = 10902552
	goto f
b:
	q = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, b, 352)
	a = m.M
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
e:
	n = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10893948
	o = Fn41872(m, c+8)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto b
c:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, b, 352)
	a = m.M
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
g:
	t = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10893948
	w = Fn41872(m, e+8)
	a = m.M
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto c
}
func Fn42101(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, h, c, k, l, n, o, q, e, r, s, t, w, x, g i
	var y d
	var z, A, B, C j
	_, _ = o, w
	f = m.G0
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	b = Fn9012(m, 328)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if base.F64_eq(y, d(0)) != 0 {
		goto d
	}
	c = Fn41958(m, b, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10904232
	Fn42102(m, l1, c+8, c+296)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	g = 10903768
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = g
	return b
a:
	return 0
d:
	e = Fn41958(m, b, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10904712
	Fn42102(m, l1, e+8, e+296)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	g = 10904256
	goto f
b:
	q = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, b, 328)
	a = m.M
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
e:
	n = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10893948
	o = Fn41872(m, c+8)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto b
c:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, b, 328)
	a = m.M
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
g:
	t = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10893948
	w = Fn41872(m, e+8)
	a = m.M
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto c
}
func Fn42244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, h, c, k, l, n, o, q, e, r, s, t, w, x, g i
	var y d
	var z, A, B, C j
	_, _ = o, w
	f = m.G0
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	b = Fn9012(m, 360)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if base.F64_eq(y, d(0)) != 0 {
		goto d
	}
	c = Fn41958(m, b, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10917684
	Fn42245(m, l1, c+8, c+296)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	g = 10917220
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = g
	return b
a:
	return 0
d:
	e = Fn41958(m, b, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10918172
	Fn42245(m, l1, e+8, e+296)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	g = 10917708
	goto f
b:
	q = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, b, 360)
	a = m.M
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
e:
	n = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10893948
	o = Fn41872(m, c+8)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto b
c:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, b, 360)
	a = m.M
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
g:
	t = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10893948
	w = Fn41872(m, e+8)
	a = m.M
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto c
}
func Fn42310(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32) {
	a := m.M
	var S, T, U, V, W, l, F, X, L, N, Y, n, G, Z, aa, o i
	var H, ab, ac, q, I, ad, ae, r, K, af i
	var ag, ah, s, t, ai, aj, ak, al, e, b, am, w, x, an, ao, ap d
	var aq, f, ar, y, z, as, at, au, av, g, O, P, Q, R, c, aw d
	var ax, ay, A, B, az, aA, aB, aC, h, aD, aE, C, E, aF, aG, aH d
	var aI, k d
	S = base.AtomicLoad32_8u(m, i(0), i(18373136))
	if S&1 != 0 {
		goto f
	}
	T = Fn8947(m, 18373136)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto g
	}
	if T == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18373128, 8))) = 4609753056924675352
	Fn8949(m, 18373136)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto g
	}
f:
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	W = m.G0
	l = W - 16
	m.G0 = l
	F = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l2))>>32)) & 2147483647
	if 1072243195 < u(F) {
		goto h
	}
	if u(F) < 1045430272 {
		e = l2
		goto a
	}
	ah = Fn11985(m, l2, d(0), 0)
	a = m.M
	e = ah
a:
	m.G0 = l + 16
	b = l2
	L = -11
i:
	N = L + 1
	if N == 0 {
		goto j
	}
	Y = m.G0
	n = Y - 16
	m.G0 = n
	G = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(G) {
		goto k
	}
	if u(G) < 1044816030 {
		f = d(1)
		goto b
	}
	am = Fn11982(m, b, d(0))
	a = m.M
	f = am
b:
	m.G0 = n + 16
	aa = m.G0
	o = aa - 16
	m.G0 = o
	H = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(H) {
		goto l
	}
	if u(H) < 1045430272 {
		g = b
		goto c
	}
	ar = Fn11985(m, b, d(0), 0)
	a = m.M
	g = ar
c:
	m.G0 = o + 16
	O = base.F64_div(base.F64_sub(base.F64_add(b, g), base.F64_mul(ag, e)), base.F64_add(f, d(1)))
	P = base.F64_sub(b, O)
	if base.F64_lt(base.F64_abs(O), d(1e-07)) == 0 {
		b = P
		L = N
		goto i
	}
	c = base.F64_mul(P, d(0.5))
m:
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	ax = *D(p.Add(a, u(l0)))
	ac = m.G0
	q = ac - 16
	m.G0 = q
	I = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(I) {
		goto n
	}
	if u(I) < 1044816030 {
		h = d(1)
		goto d
	}
	ay = Fn11982(m, c, d(0))
	a = m.M
	h = ay
d:
	m.G0 = q + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = base.F64_mul(h, base.F64_mul(ax, aw))
	aD = *D(p.Add(a, v(u(l0))+8))
	ae = m.G0
	r = ae - 16
	m.G0 = r
	K = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(K) {
		goto o
	}
	if u(K) < 1045430272 {
		k = c
		goto e
	}
	aE = Fn11985(m, c, d(0), 0)
	a = m.M
	k = aE
e:
	m.G0 = r + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(aD, k)
	return
g:
	return
h:
	if !(u(F) < 2146435072) {
		e = base.F64_sub(l2, l2)
		goto a
	}
	X = Fn11984(m, l2, l)
	a = m.M
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	t = *D(p.Add(a, u(l)))
	switch X & 3 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	}
	ai = Fn11985(m, t, s, 1)
	a = m.M
	e = ai
	goto a
r:
	al = Fn11982(m, t, s)
	a = m.M
	e = base.F64_neg(al)
	goto a
q:
	ak = Fn11985(m, t, s, 1)
	a = m.M
	e = base.F64_neg(ak)
	goto a
p:
	aj = Fn11982(m, t, s)
	a = m.M
	e = aj
	goto a
j:
	Q = *D(p.Add(a, base.MemoryEA(m, 0, 18373128, 8)))
	if base.F64_lt(b, d(0)) != 0 {
		goto s
	}
	R = Q
t:
	c = R
	goto m
k:
	if !(u(G) < 2146435072) {
		f = base.F64_sub(b, b)
		goto b
	}
	Z = Fn11984(m, b, n)
	a = m.M
	w = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	x = *D(p.Add(a, u(n)))
	switch Z & 3 {
	default:
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	}
	an = Fn11982(m, x, w)
	a = m.M
	f = an
	goto b
w:
	aq = Fn11985(m, x, w, 1)
	a = m.M
	f = aq
	goto b
v:
	ap = Fn11982(m, x, w)
	a = m.M
	f = base.F64_neg(ap)
	goto b
u:
	ao = Fn11985(m, x, w, 1)
	a = m.M
	f = base.F64_neg(ao)
	goto b
l:
	if !(u(H) < 2146435072) {
		g = base.F64_sub(b, b)
		goto c
	}
	ab = Fn11984(m, b, o)
	a = m.M
	y = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	z = *D(p.Add(a, u(o)))
	switch ab & 3 {
	default:
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	}
	as = Fn11985(m, z, y, 1)
	a = m.M
	g = as
	goto c
z:
	av = Fn11982(m, z, y)
	a = m.M
	g = base.F64_neg(av)
	goto c
y:
	au = Fn11985(m, z, y, 1)
	a = m.M
	g = base.F64_neg(au)
	goto c
x:
	at = Fn11982(m, z, y)
	a = m.M
	g = at
	goto c
s:
	R = base.F64_neg(Q)
	goto t
n:
	if !(u(I) < 2146435072) {
		h = base.F64_sub(c, c)
		goto d
	}
	ad = Fn11984(m, c, q)
	a = m.M
	A = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	B = *D(p.Add(a, u(q)))
	switch ad & 3 {
	default:
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	}
	az = Fn11982(m, B, A)
	a = m.M
	h = az
	goto d
C:
	aC = Fn11985(m, B, A, 1)
	a = m.M
	h = aC
	goto d
B:
	aB = Fn11982(m, B, A)
	a = m.M
	h = base.F64_neg(aB)
	goto d
A:
	aA = Fn11985(m, B, A, 1)
	a = m.M
	h = base.F64_neg(aA)
	goto d
o:
	if !(u(K) < 2146435072) {
		k = base.F64_sub(c, c)
		goto e
	}
	af = Fn11984(m, c, r)
	a = m.M
	C = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	E = *D(p.Add(a, u(r)))
	switch af & 3 {
	default:
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	}
	aF = Fn11985(m, E, C, 1)
	a = m.M
	k = aF
	goto e
F:
	aI = Fn11982(m, E, C)
	a = m.M
	k = base.F64_neg(aI)
	goto e
E:
	aH = Fn11985(m, E, C, 1)
	a = m.M
	k = base.F64_neg(aH)
	goto e
D:
	aG = Fn11982(m, E, C)
	a = m.M
	k = aG
	goto e
}
func Fn42356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, h, c, k, l, n, o, q, e, r, s, t, w, x, g i
	var y d
	var z, A, B, C j
	_, _ = o, w
	f = m.G0
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	b = Fn9012(m, 336)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if base.F64_eq(y, d(0)) != 0 {
		goto d
	}
	c = Fn41958(m, b, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10926260
	Fn42357(m, l1, c+8, c+296)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	g = 10925776
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = g
	return b
a:
	return 0
d:
	e = Fn41958(m, b, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10927004
	Fn42357(m, l1, e+8, e+296)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	g = 10926520
	goto f
b:
	q = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, b, 336)
	a = m.M
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
e:
	n = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10893948
	o = Fn41872(m, c+8)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto b
c:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, b, 336)
	a = m.M
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
g:
	t = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10893948
	w = Fn41872(m, e+8)
	a = m.M
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto c
}
func Fn42628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ad, h, ae, q, K, af, ag, r, L, ah, ai, s, N, aj, ak, t i
	var O, al, P, U, V, y, w, z, am, Q, an, ao, ap i
	var c, W, e, aq, A, B, ar, as, at, au, k, X, av, C, E, aw d
	var ax, ay, az, g, aA, F, G, aB, aC, aD, aE, l, aF, H, J, aG d
	var aH, aI, aJ, n, f, o, aK, aL, aM, x, aN, R, b, aO, Y, Z d
	var S, aa, ab, aP d
	var ac, T j
	ad = m.G0
	h = ad - 32
	m.G0 = h
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	W = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	ae = m.G0
	q = ae - 16
	m.G0 = q
	K = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(K) {
		goto h
	}
	if u(K) < 1045430272 {
		k = e
		goto b
	}
	aq = Fn11985(m, e, d(0), 0)
	a = m.M
	k = aq
b:
	m.G0 = q + 16
	X = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 8)))
	ag = m.G0
	r = ag - 16
	m.G0 = r
	L = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(L) {
		goto i
	}
	if u(L) < 1044816030 {
		g = d(1)
		goto c
	}
	av = Fn11982(m, e, d(0))
	a = m.M
	g = av
c:
	m.G0 = r + 16
	ai = m.G0
	s = ai - 16
	m.G0 = s
	N = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(N) {
		goto j
	}
	if u(N) < 1044816030 {
		l = d(1)
		goto d
	}
	aA = Fn11982(m, c, d(0))
	a = m.M
	l = aA
d:
	m.G0 = s + 16
	ak = m.G0
	t = ak - 16
	m.G0 = t
	O = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(O) {
		goto k
	}
	if u(O) < 1045430272 {
		n = c
		goto e
	}
	aF = Fn11985(m, c, d(0), 0)
	a = m.M
	n = aF
e:
	m.G0 = t + 16
	f = base.F64_mul(g, n)
	o = base.F64_add(base.F64_mul(l, base.F64_mul(g, X)), base.F64_mul(k, W))
	if base.F64_eq(o, o)&base.F64_eq(f, f) != 0 {
		goto l
	}
	b = base.F64_add(f, o)
a:
	aO = *D(p.Add(a, v(u(l0))+304))
	if base.F64_lt(base.F64_abs(o), d(1e-50)) != 0 {
		goto m
	}
	Y = b
n:
	if base.F64_lt(base.F64_abs(f), d(1e-50)) != 0 {
		goto o
	}
	Z = b
p:
	S = base.F64_add(aO, Z)
	if base.F64_le(base.F64_abs(S), d(3.141592653589793)) != 0 {
		ab = S
		goto q
	}
	aa = base.F64_add(S, d(3.141592653589793))
	ab = base.F64_add(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(aa, d(6.283185307179586))), d(-6.283185307179586)), aa), d(-3.141592653589793))
q:
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = ab
	*D(p.Add(a, v(u(h))+8)) = base.F64_sub(base.F64_mul(X, k), base.F64_mul(l, base.F64_mul(g, W)))
	aP = Fn42012(m, h+8)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto f
	}
	*D(p.Add(a, v(u(h))+16)) = aP
	Q = *I(p.Add(a, v(u(l0))+296))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 4)))
	m.T0[ao].(func(*base.Module, i, i, i, i, i, i))(m, Q, Q+8, h+24, h+16, l4, l5)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto f
	}
	m.G0 = h + 32
	return
h:
	if !(u(K) < 2146435072) {
		k = base.F64_sub(e, e)
		goto b
	}
	af = Fn11984(m, e, q)
	a = m.M
	A = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	B = *D(p.Add(a, u(q)))
	switch af & 3 {
	default:
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	}
	ar = Fn11985(m, B, A, 1)
	a = m.M
	k = ar
	goto b
t:
	au = Fn11982(m, B, A)
	a = m.M
	k = base.F64_neg(au)
	goto b
s:
	at = Fn11985(m, B, A, 1)
	a = m.M
	k = base.F64_neg(at)
	goto b
r:
	as = Fn11982(m, B, A)
	a = m.M
	k = as
	goto b
i:
	if !(u(L) < 2146435072) {
		g = base.F64_sub(e, e)
		goto c
	}
	ah = Fn11984(m, e, r)
	a = m.M
	C = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	E = *D(p.Add(a, u(r)))
	switch ah & 3 {
	default:
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	}
	aw = Fn11982(m, E, C)
	a = m.M
	g = aw
	goto c
w:
	az = Fn11985(m, E, C, 1)
	a = m.M
	g = az
	goto c
v:
	ay = Fn11982(m, E, C)
	a = m.M
	g = base.F64_neg(ay)
	goto c
u:
	ax = Fn11985(m, E, C, 1)
	a = m.M
	g = base.F64_neg(ax)
	goto c
j:
	if !(u(N) < 2146435072) {
		l = base.F64_sub(c, c)
		goto d
	}
	aj = Fn11984(m, c, s)
	a = m.M
	F = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	G = *D(p.Add(a, u(s)))
	switch aj & 3 {
	default:
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	}
	aB = Fn11982(m, G, F)
	a = m.M
	l = aB
	goto d
z:
	aE = Fn11985(m, G, F, 1)
	a = m.M
	l = aE
	goto d
y:
	aD = Fn11982(m, G, F)
	a = m.M
	l = base.F64_neg(aD)
	goto d
x:
	aC = Fn11985(m, G, F, 1)
	a = m.M
	l = base.F64_neg(aC)
	goto d
k:
	if !(u(O) < 2146435072) {
		n = base.F64_sub(c, c)
		goto e
	}
	al = Fn11984(m, c, t)
	a = m.M
	H = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	J = *D(p.Add(a, u(t)))
	switch al & 3 {
	default:
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	}
	aG = Fn11985(m, J, H, 1)
	a = m.M
	n = aG
	goto e
C:
	aJ = Fn11982(m, J, H)
	a = m.M
	n = base.F64_neg(aJ)
	goto e
B:
	aI = Fn11985(m, J, H, 1)
	a = m.M
	n = base.F64_neg(aI)
	goto e
A:
	aH = Fn11982(m, J, H)
	a = m.M
	n = aH
	goto e
l:
	ac = base.I64_reinterpret_f64(o)
	P = base.I32_wrap_i64(j(v(ac) >> 32))
	U = base.I32_wrap_i64(ac)
	if P+-1072693248|U == 0 {
		aK = Fn11980(m, f)
		a = m.M
		b = aK
		goto a
	}
	V = i(u(P)>>30) & 2
	T = base.I64_reinterpret_f64(f)
	y = V | base.I32_wrap_i64(j(v(T)>>63))
	w = base.I32_wrap_i64(j(v(T)>>32)) & 2147483647
	if w|base.I32_wrap_i64(T) != 0 {
		goto D
	}
	switch y {
	default:
		R = f
	case 2:
		goto E
	case 3:
		goto F
	}
g:
	b = R
	goto a
D:
	z = P & 2147483647
	if z|U != 0 {
		goto G
	}
	b = base.F64_copysign(d(1.5707963267948966), f)
	goto a
F:
	b = d(-3.141592653589793)
	goto a
E:
	b = d(3.141592653589793)
	goto a
G:
	if z != 2146435072 {
		goto H
	}
	if w == 2146435072 {
		aL = *D(p.Add(a, base.MemoryEA(m, v(u(y<<3)), 9826144, 8)))
		b = aL
		goto a
	}
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(y<<3)), 9826176, 8)))
	R = aN
	goto g
H:
	if w == 2146435072 {
		goto I
	}
	if u(w) <= u(z+67108864) {
		goto J
	}
I:
	b = base.F64_copysign(d(1.5707963267948966), f)
	goto a
J:
	if V == 0 {
		goto K
	}
	if u(w+67108864) < u(z) {
		x = d(0)
		goto L
	}
K:
	aM = Fn11980(m, base.F64_abs(base.F64_div(f, o)))
	a = m.M
	x = aM
L:
	switch y {
	default:
		R = x
		goto g
	case 1:
		goto M
	case 2:
		goto N
	case 3:
	}
	b = base.F64_add(base.F64_add(x, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
N:
	b = base.F64_sub(d(3.141592653589793), base.F64_add(x, d(-1.2246467991473532e-16)))
	goto a
M:
	b = base.F64_neg(x)
	goto a
m:
	Y = d(0)
	goto n
o:
	Z = Y
	goto p
f:
	return
}
func Fn42641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ad, ae, af, ag, ah, s, O, ai, aj, t, P, ak, al, w, Q, am i
	var l, x, V, an, y, R, ao, ap, z, S, aq i
	var q, ar, C, E, as, at, au, av, f, aw, ax, r, ay, az, aA, aB d
	var F, A, aC, G, H, aD, aE, aF, aG, g, h, k, c, T, e, W d
	var X, aH, aI, Y, Z, U, B, aJ, aa, ab, aK, aL, b, aM, I, K d
	var aN, aO, aP, aQ, n, aR, aS, L, N, aT, aU, aV, aW, o, aX, aY d
	var ac j
	ad = base.AtomicLoad32_8u(m, i(0), i(18375440))
	if ad&1 != 0 {
		goto h
	}
	ae = Fn8947(m, 18375440)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto i
	}
	if ae == 0 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375432, 8))) = 4614256656552045848
	Fn8949(m, 18375440)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto i
	}
h:
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	ah = m.G0
	s = ah - 16
	m.G0 = s
	O = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(q))>>32)) & 2147483647
	if 1072243195 < u(O) {
		goto k
	}
	if u(O) < 1045430272 {
		f = q
		goto a
	}
	ar = Fn11985(m, q, d(0), 0)
	a = m.M
	f = ar
a:
	m.G0 = s + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = f
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 8)))
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	aj = m.G0
	t = aj - 16
	m.G0 = t
	P = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(r))>>32)) & 2147483647
	if 1072243195 < u(P) {
		goto l
	}
	if u(P) < 1044381696 {
		F = r
		goto f
	}
	ay = Fn11988(m, r, d(0), 0)
	a = m.M
	F = ay
f:
	m.G0 = t + 16
	A = *D(p.Add(a, u(l2)))
	al = m.G0
	w = al - 16
	m.G0 = w
	Q = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(A))>>32)) & 2147483647
	if 1072243195 < u(Q) {
		goto m
	}
	if u(Q) < 1044816030 {
		g = d(1)
		goto b
	}
	aC = Fn11982(m, A, d(0))
	a = m.M
	g = aC
b:
	m.G0 = w + 16
	h = base.F64_div(base.F64_add(base.F64_mul(ax, F), base.F64_mul(f, aw)), g)
	ac = base.I64_reinterpret_f64(h)
	l = base.I32_wrap_i64(j(v(ac)>>32)) & 2147483647
	if u(l) < 1141899264 {
		goto n
	}
	if base.F64_ne(h, h) != 0 {
		U = h
		goto g
	}
	B = base.F64_copysign(d(1.5707963267948966), h)
j:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = B
	if base.F64_lt(g, d(0)) == 0 {
		ab = B
		goto o
	}
	aJ = *D(p.Add(a, base.MemoryEA(m, 0, 18375432, 8)))
	aa = base.F64_add(B, aJ)
	*D(p.Add(a, u(l4))) = aa
	ab = aa
o:
	aK = *D(p.Add(a, v(u(l0))+304))
	*D(p.Add(a, u(l4))) = base.F64_mul(ab, aK)
	aL = *D(p.Add(a, v(u(l0))+312))
	b = *D(p.Add(a, u(l3)))
	an = m.G0
	y = an - 16
	m.G0 = y
	R = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(R) {
		goto p
	}
	if u(R) < 1045430272 {
		n = b
		goto c
	}
	aM = Fn11985(m, b, d(0), 0)
	a = m.M
	n = aM
c:
	m.G0 = y + 16
	aR = *D(p.Add(a, v(u(l0))+320))
	ap = m.G0
	z = ap - 16
	m.G0 = z
	S = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(S) {
		goto q
	}
	if u(S) < 1044816030 {
		o = d(1)
		goto d
	}
	aS = Fn11982(m, b, d(0))
	a = m.M
	o = aS
d:
	m.G0 = z + 16
	aX = *D(p.Add(a, v(u(l0))+296))
	aY = *D(p.Add(a, u(l5)))
	*D(p.Add(a, u(l5))) = base.F64_mul(aX, base.F64_sub(base.F64_mul(aL, n), base.F64_mul(base.F64_mul(aR, o), aY)))
	return
i:
	return
k:
	if !(u(O) < 2146435072) {
		f = base.F64_sub(q, q)
		goto a
	}
	ai = Fn11984(m, q, s)
	a = m.M
	C = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	E = *D(p.Add(a, u(s)))
	switch ai & 3 {
	default:
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	}
	as = Fn11985(m, E, C, 1)
	a = m.M
	f = as
	goto a
t:
	av = Fn11982(m, E, C)
	a = m.M
	f = base.F64_neg(av)
	goto a
s:
	au = Fn11985(m, E, C, 1)
	a = m.M
	f = base.F64_neg(au)
	goto a
r:
	at = Fn11982(m, E, C)
	a = m.M
	f = at
	goto a
l:
	if !(u(P) < 2146435072) {
		F = base.F64_sub(r, r)
		goto f
	}
	ak = Fn11984(m, r, t)
	a = m.M
	az = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	aB = Fn11988(m, az, aA, ak&1)
	a = m.M
	F = aB
	goto f
m:
	if !(u(Q) < 2146435072) {
		g = base.F64_sub(A, A)
		goto b
	}
	am = Fn11984(m, A, w)
	a = m.M
	G = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	H = *D(p.Add(a, u(w)))
	switch am & 3 {
	default:
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	}
	aD = Fn11982(m, H, G)
	a = m.M
	g = aD
	goto b
w:
	aG = Fn11985(m, H, G, 1)
	a = m.M
	g = aG
	goto b
v:
	aF = Fn11982(m, H, G)
	a = m.M
	g = base.F64_neg(aF)
	goto b
u:
	aE = Fn11985(m, H, G, 1)
	a = m.M
	g = base.F64_neg(aE)
	goto b
g:
	B = U
	goto j
n:
	if 1071382527 < u(l) {
		goto x
	}
	if 1044381696 <= u(l) {
		c = h
		x = -1
		goto e
	}
	U = h
	goto g
e:
	T = base.F64_mul(c, c)
	e = base.F64_mul(T, T)
	W = base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	X = base.F64_mul(T, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(l) {
		goto y
	}
	B = base.F64_sub(c, base.F64_mul(c, base.F64_add(W, X)))
	goto j
x:
	k = base.F64_abs(h)
	if 1072889855 < u(l) {
		goto z
	}
	if 1072037887 < u(l) {
		goto A
	}
	c = base.F64_div(base.F64_add(base.F64_add(k, k), d(-1)), base.F64_add(k, d(2)))
	x = 0
	goto e
z:
	if 1073971199 < u(l) {
		goto B
	}
	c = base.F64_div(base.F64_add(k, d(-1.5)), base.F64_add(base.F64_mul(k, d(1.5)), d(1)))
	x = 2
	goto e
A:
	c = base.F64_div(base.F64_add(k, d(-1)), base.F64_add(k, d(1)))
	x = 1
	goto e
B:
	c = base.F64_div(d(-1), k)
	x = 3
	goto e
y:
	V = x << 3
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 9826080, 8)))
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 9826112, 8)))
	Y = base.F64_sub(aH, base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_add(W, X)), aI), c))
	if ac < 0 {
		goto C
	}
	Z = Y
D:
	U = Z
	goto g
C:
	Z = base.F64_neg(Y)
	goto D
p:
	if !(u(R) < 2146435072) {
		n = base.F64_sub(b, b)
		goto c
	}
	ao = Fn11984(m, b, y)
	a = m.M
	I = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	K = *D(p.Add(a, u(y)))
	switch ao & 3 {
	default:
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	}
	aN = Fn11985(m, K, I, 1)
	a = m.M
	n = aN
	goto c
G:
	aQ = Fn11982(m, K, I)
	a = m.M
	n = base.F64_neg(aQ)
	goto c
F:
	aP = Fn11985(m, K, I, 1)
	a = m.M
	n = base.F64_neg(aP)
	goto c
E:
	aO = Fn11982(m, K, I)
	a = m.M
	n = aO
	goto c
q:
	if !(u(S) < 2146435072) {
		o = base.F64_sub(b, b)
		goto d
	}
	aq = Fn11984(m, b, z)
	a = m.M
	L = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	N = *D(p.Add(a, u(z)))
	switch aq & 3 {
	default:
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	}
	aT = Fn11982(m, N, L)
	a = m.M
	o = aT
	goto d
J:
	aW = Fn11985(m, N, L, 1)
	a = m.M
	o = aW
	goto d
I:
	aV = Fn11982(m, N, L)
	a = m.M
	o = base.F64_neg(aV)
	goto d
H:
	aU = Fn11985(m, N, L, 1)
	a = m.M
	o = base.F64_neg(aU)
	goto d
}
func Fn42815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, h, c, k, l, n, o, q, e, r, s, t, w, x, g i
	var y d
	var z, A, B, C j
	_, _ = o, w
	f = m.G0
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	b = Fn9012(m, 336)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if base.F64_eq(y, d(0)) != 0 {
		goto d
	}
	c = Fn41958(m, b, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10967216
	Fn42816(m, l1, c+8, c+296)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	g = 10966744
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = g
	return b
a:
	return 0
d:
	e = Fn41958(m, b, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10967704
	Fn42816(m, l1, e+8, e+296)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	g = 10967240
	goto f
b:
	q = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, b, 336)
	a = m.M
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
e:
	n = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10893948
	o = Fn41872(m, c+8)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto b
c:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, b, 336)
	a = m.M
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
g:
	t = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10893948
	w = Fn41872(m, e+8)
	a = m.M
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto c
}
func Fn42834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, h, c, k, l, n, o, q, e, r, s, t, w, x, g i
	var y d
	var z, A, B, C j
	_, _ = o, w
	f = m.G0
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	b = Fn9012(m, 336)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if base.F64_eq(y, d(0)) != 0 {
		goto d
	}
	c = Fn41958(m, b, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10968236
	Fn42835(m, l1, c+8, c+296)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	g = 10967868
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = g
	return b
a:
	return 0
d:
	e = Fn41958(m, b, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10968624
	Fn42835(m, l1, e+8, e+296)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	g = 10968260
	goto f
b:
	q = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, b, 336)
	a = m.M
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
e:
	n = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10893948
	o = Fn41872(m, c+8)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto b
c:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, b, 336)
	a = m.M
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
g:
	t = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10893948
	w = Fn41872(m, e+8)
	a = m.M
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto c
}
func Fn43223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, n, c, e, d, B, C, D, E, f, g, k, o, q, F, r i
	var s, t, h, j, l, w, x, G, y, z, A i
	b = l1
	n = l2
	c = (l2 - l1) >> 4
b:
	if c == 0 {
		goto d
	}
	e = i(u(c) >> 1)
	d = b + e<<4
	B = Fn30197(m, d, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto e
	}
	b = d + 16
	c = c + (e ^ -1)
	goto b
c:
	*I(p.Add(a, u(l0))) = A
	return
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	A = b
	goto c
f:
	f = b
	g = e
g:
	if g == 0 {
		goto h
	}
	k = i(u(g) >> 1)
	o = f + k<<4
	q = Fn30197(m, o, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if q != 0 {
		goto i
	}
	r = k
j:
	if q != 0 {
		goto k
	}
	s = f
l:
	f = s
	g = r
	goto g
e:
	D = Fn30197(m, l3, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		n = d
		c = e
		goto b
	}
	goto f
a:
	return
h:
	t = d + 16
	h = t
	j = (n - t) >> 4
m:
	if j == 0 {
		goto n
	}
	l = i(u(j) >> 1)
	w = h + l<<4
	x = Fn30197(m, l3, w)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if x != 0 {
		goto o
	}
	y = j + (l ^ -1)
p:
	if x != 0 {
		goto q
	}
	z = w + 16
r:
	h = z
	j = y
	goto m
i:
	r = g + (k ^ -1)
	goto j
k:
	s = o + 16
	goto l
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = h
	A = f
	goto c
o:
	y = l
	goto p
q:
	z = h
	goto r
}
func Fn43746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, d, r, e, s, t, w, x, y, z, A, C, b, D, E, F i
	var G, H, f, J, K, g, h, L, k, N, l, O, P, n, o, Q i
	var c i
	var R j
	_, _ = H, N
	q = m.G0
	d = q - 3456
	m.G0 = d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5176, 4)))
	if r == 2 {
		c = 0
		goto b
	}
	e = 1
	s = *I(p.Add(a, v(u(l0))+64))
	if e < s {
		goto e
	}
	t = Fn43649(m, l0, 1, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		c = e
		goto b
	}
e:
	x = i(*B(p.Add(a, v(u(l0))+1442)))
	if x&4 == 0 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6340, 4)))
	if y != 0 {
		goto c
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6368, 1))))
	if z&1 != 0 {
		goto c
	}
	Fn43747(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	switch l1 {
	case 0:
		goto f
	case 1:
		goto d
	default:
		c = 0
	}
b:
	m.G0 = d + 3456
	return c
a:
	return 0
d:
	b = Fn44047(m, d+8, l0, l2, l3, l4, l5, l6, l7, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn43648(m, 18376512, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto g
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5188, 4))) = k
	N = 11010312
	l = *I(p.Add(a, base.MemoryEA(m, 11010312, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l+-12)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, 11010312, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+O)), 0, 4))) = P
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	if n == k {
		goto h
	}
	Fn9058(m, n)
	a = m.M
h:
	*I(p.Add(a, u(b))) = 11011844
	o = *I(p.Add(a, v(u(b))+4))
	if o == 0 {
		goto i
	}
	Q = i(*B(p.Add(a, v(u(b))+8)))
	if Q != 1 {
		goto j
	}
	Fn9058(m, o)
	a = m.M
j:
	*I(p.Add(a, v(u(b))+4)) = 0
i:
	c = E
	goto b
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5180, 4)))
	if C == 2 {
		c = 0
		goto b
	}
	goto d
g:
	G = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	H = 11010312
	f = *I(p.Add(a, base.MemoryEA(m, 11010312, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = f
	J = *I(p.Add(a, base.MemoryEA(m, v(u(f+-12)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, 11010312, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+J)), 0, 4))) = K
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	if g == 0 {
		goto k
	}
	Fn9058(m, g)
	a = m.M
k:
	*I(p.Add(a, u(b))) = 11011844
	h = *I(p.Add(a, v(u(b))+4))
	if h == 0 {
		goto l
	}
	L = i(*B(p.Add(a, v(u(b))+8)))
	if L != 1 {
		goto m
	}
	Fn9058(m, h)
	a = m.M
m:
	*I(p.Add(a, v(u(b))+4)) = 0
l:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn44080(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, F, c, G, K, L, N, O, P, r, Q, f, R, e, s, g i
	var t, S, k, w, l, T, U, x, V, W, X, y, Y, Z, aa, ab i
	var ac, ad, ae, af, ag i
	var n, d, z, A, C, o, D, E, ah j
	_, _, _, _ = L, O, W, ab
	q = 0
	F = m.G0
	c = F - 320
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(q)
	*I(p.Add(a, v(u(c))+24)) = 256
	*I(p.Add(a, v(u(c))+20)) = 15078284
	*I(p.Add(a, v(u(c))+16)) = q
	*I(p.Add(a, v(u(c))+12)) = c + 64
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	L = Fn28764(m, c+12, G, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn28764(m, c+12, 1018518, 5)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	r = c + 32
	Q = m.G0
	f = Q - 16
	m.G0 = f
	if -1 < n {
		d = n
		e = r
		goto b
	}
	R = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(R)
	d = 0 - n
	e = c + 33
b:
	s = Fn65655(m, f+15, d)
	a = m.M
	g = e + s
	if s&1 != 0 {
		goto c
	}
	k = g
	C = d
d:
	if u(k) <= u(e) {
		goto e
	}
	w = k
	o = C
f:
	l = w + -2
	D = 100
	E = base.I64_div_u_s(o, D)
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(o-E*D)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))) = h(T)
	if u(e) < u(l) {
		w = l
		o = E
		goto f
	}
e:
	U = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(U)
	m.G0 = f + 16
	x = c + 32
	V = Fn9478(m, x)
	a = m.M
	W = Fn28764(m, c+12, x, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(c))+12))
	Y = *I(p.Add(a, v(u(c))+16))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 48, 4)))
	ab = m.T0[aa].(func(*base.Module, i, i, i, i) i)(m, l1, y, Y, 15060140)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ag = i(*B(p.Add(a, v(u(c))+28)))
	if ag != 1 {
		goto g
	}
	Fn9058(m, y)
	a = m.M
g:
	m.G0 = c + 320
	return 0
a:
	ad = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if ae != 1 {
		goto h
	}
	af = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, af)
	a = m.M
h:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	return 0
c:
	t = g + -1
	z = 10
	A = base.I64_div_u_s(d, z)
	S = base.I32_wrap_i64(d-A*z) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(S)
	k = t
	C = A
	goto d
}
func Fn44093(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, c, t, R, w, g, T, x, y, z, d, e, A, U, V, W i
	var C, D, X, n, Y, k, E, l, F, Z, o, G, q, aa, ab, ac i
	var ad, ae, af i
	var r, f, K, L, N, s, O, P j
	_ = ae
	Q = m.G0
	c = Q - 272
	m.G0 = c
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))))
	if 2 < u(t) {
		w = 842672
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t<<2)), 11011928, 4)))
	w = R
a:
	g = Fn9646(m, c+4, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if y < 0 {
		goto c
	}
	z = g
d:
	d = 0
e:
	e = c + 16 + d
	if d == 233 {
		goto f
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(A)
	if A != 0 {
		d = d + 1
		goto e
	}
g:
	if -1 < y {
		goto h
	}
	V = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, x, V&2147483647)
	a = m.M
h:
	W = 61
	*B(p.Add(a, u(e))) = b(W)
	C = 16
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	D = e + 1
	X = m.G0
	n = X - C
	m.G0 = n
	if -1 < r {
		f = r
		k = D
		goto i
	}
	Y = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(Y)
	f = 0 - r
	k = e + 2
i:
	E = Fn65655(m, n+15, f)
	a = m.M
	l = k + E
	if E&1 != 0 {
		goto j
	}
	o = l
	N = f
k:
	if u(o) <= u(k) {
		goto l
	}
	G = o
	s = N
m:
	q = G + -2
	O = 100
	P = base.I64_div_u_s(s, O)
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(s-P*O)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))) = h(aa)
	if u(k) < u(q) {
		G = q
		s = P
		goto m
	}
l:
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(ab)
	m.G0 = n + 16
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 48, 4)))
	ae = m.T0[ad].(func(*base.Module, i, i, i, i) i)(m, l1, c+C, l-(c+16), 15060140)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		m.G0 = c + 272
		return 0
	}
b:
	return 0
c:
	z = x
	goto d
f:
	U = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(U)
	goto g
j:
	F = l + -1
	K = 10
	L = base.I64_div_u_s(f, K)
	Z = base.I32_wrap_i64(f-L*K) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(Z)
	o = F
	N = L
	goto k
}
func Fn44765(m *base.Module, l0 int32) {
	a := m.M
	var n, c, o, g, q, r, h, b, s, t, e, k, w, x, y, d i
	var z, f, A, l, B, C, D, E, F, G, H, J i
	var K j
	_, _ = z, B
	n = m.G0
	c = n - 80
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if -1 < o {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if g == q {
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, v(u(l0))+8))
	b = Fn44804(m, c+8, r, h, h+g<<2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+12))
	e = *I(p.Add(a, v(u(l0))+4))
	if e < 0 {
		goto d
	}
	k = e
e:
	if 16 < u(k) {
		goto f
	}
	if -1 < e {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, w)
	a = m.M
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	z = base.B2i32(d < 0)
	if d < 0 {
		goto h
	}
	f = b + 8
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if d < 0 {
		goto j
	}
	l = d
k:
	B = Fn44804(m, l0, x, f, f+l<<2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
l:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if -1 < H {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn9058(m, J)
	a = m.M
a:
	m.G0 = c + 80
	return
b:
	return
c:
	E = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if -1 < F {
		goto m
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn9058(m, G)
	a = m.M
m:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto b
f:
	Fn44805(m, l0, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	goto l
d:
	k = t
	goto e
h:
	f = y
	goto i
j:
	l = A
	goto k
}
func Fn45069(m *base.Module, l0 int32) {
	a := m.M
	var n, c, o, g, q, r, h, b, s, t, e, k, w, x, y, d i
	var z, f, A, l, B, C, D, E, F, G, H, J i
	var K j
	_, _ = z, B
	n = m.G0
	c = n - 144
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if -1 < o {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if g == q {
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, v(u(l0))+8))
	b = Fn45070(m, c+8, r, h, h+g<<2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+12))
	e = *I(p.Add(a, v(u(l0))+4))
	if e < 0 {
		goto d
	}
	k = e
e:
	if 32 < u(k) {
		goto f
	}
	if -1 < e {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, w)
	a = m.M
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	z = base.B2i32(d < 0)
	if d < 0 {
		goto h
	}
	f = b + 8
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if d < 0 {
		goto j
	}
	l = d
k:
	B = Fn45070(m, l0, x, f, f+l<<2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
l:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if -1 < H {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn9058(m, J)
	a = m.M
a:
	m.G0 = c + 144
	return
b:
	return
c:
	E = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if -1 < F {
		goto m
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn9058(m, G)
	a = m.M
m:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto b
f:
	Fn45071(m, l0, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	goto l
d:
	k = t
	goto e
h:
	f = y
	goto i
j:
	l = A
	goto k
}
func Fn45122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, c, t, e, f, w, x, y, g, h, j, z, l, A, C, D i
	var n, E, o, d, q, r, F i
	_, _ = w, A
	s = m.G0
	c = s - 8208
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if t == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == 0 {
		g = l1
		h = e
		goto c
	}
	*I(p.Add(a, v(u(c))+4)) = l1
	*I(p.Add(a, u(c))) = f
	w = Fn9423(m, c+16, 8192, 1490367, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *I(p.Add(a, v(u(l0))+4))
	g = c + 16
	h = y
c:
	j = Fn9444(m, h, 8192, g, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if u(j) < 8192 {
		n = j
		goto d
	}
	l = *I(p.Add(a, v(u(l0))+4))
	A = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 1018315, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8185, 4))) = C
	D = *I(p.Add(a, base.MemoryEA(m, 0, 1018318, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[6]))), 0, 4))) = D
	n = 8191
d:
	E = *I(p.Add(a, u(l0)))
	o = 0
	d = Fn64572(m, E, 524288, o, 2)
	a = m.M
	if d == o {
		goto e
	}
	q = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = n
	if q != 0 {
		goto f
	}
	r = 9359917
g:
	*I(p.Add(a, u(d))) = r
e:
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(F)
a:
	m.G0 = c + 8208
	return l0
b:
	return 0
f:
	r = q
	goto g
}
func Fn45251(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) {
	a := m.M
	var r, c, b, s, t, w, f, g, h, x, d, k, l, n, o, y i
	var e, q i
	var z j
	r = m.G0
	c = r - 2352
	m.G0 = c
	b = Fn45268(m, c+8, l0, l1, l2, l3, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn45269(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 620, 4)))
	if l == 0 {
		goto c
	}
	n = 0
	*I(p.Add(a, v(u(b))+620)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 644, 4))) = n
	o = 18399584
	*I(p.Add(a, v(u(b))+628)) = o
	*I(p.Add(a, v(u(b))+624)) = o
	y = *I(p.Add(a, v(u(b))+636))
	*I(p.Add(a, v(u(b))+632)) = y
	e = l
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn9058(m, e)
	a = m.M
	if q != 0 {
		e = q
		goto d
	}
c:
	m.G0 = c + 2352
	return
b:
	w = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 620, 4)))
	if f == 0 {
		goto e
	}
	g = 0
	*I(p.Add(a, v(u(b))+620)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 644, 4))) = g
	h = 18399584
	*I(p.Add(a, v(u(b))+628)) = h
	*I(p.Add(a, v(u(b))+624)) = h
	x = *I(p.Add(a, v(u(b))+636))
	*I(p.Add(a, v(u(b))+632)) = x
	d = f
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9058(m, d)
	a = m.M
	if k != 0 {
		d = k
		goto f
	}
e:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn45740(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, R, c, j, S, x, T, l, y, z, U, n, V, W, A, o i
	var X, Y, C, q, D, E, d, F, e, G, H, Z, r, aa, ab, J i
	var s, ac, ad, K, t, L, N, f, O, ae, af, ag, P, ah, w, ai i
	var aj, Q, ak, al, am, g, an i
	h = 0
	R = m.G0
	c = R - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(h)
	j = 1
	S = base.AtomicLoad32_8u(m, l1, i(16104))
	if S != j {
		e = h
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8964, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 72, 4)))
	if T != 3 {
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 600, 4)))
	y = c + 15
	z = 0
	U = i(*B(p.Add(a, v(u(l2))+v(k[7]))))
	if U != 0 {
		d = z
		goto a
	}
	n = *I(p.Add(a, v(u(l2))+v(k[8])))
	if l != 0 {
		goto f
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 72, 4)))
	if V != 3 {
		d = z
		goto a
	}
f:
	if l != 0 {
		A = l
		goto g
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 600, 4)))
	A = W
g:
	o = 1
	X = 0
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 17708168, 4)))
	if Y == X {
		goto h
	}
	if A&-9 == 1205 {
		d = o
		goto a
	}
h:
	C = n + 52
i:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if q != 0 {
		goto j
	}
	F = 0
k:
	if F == 0 {
		e = h
		goto d
	}
e:
	e = 1213
d:
	G = c + 15
	H = 0
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 6323, 1))))
	if Z != 0 {
		f = H
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8964, 4)))
	if e != 0 {
		goto l
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 72, 4)))
	if aa != 3 {
		f = H
		goto b
	}
l:
	if e != 0 {
		J = e
		goto m
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 600, 4)))
	J = ab
m:
	s = 1
	ac = 0
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 17708168, 4)))
	if ad == ac {
		goto n
	}
	if J&-9 == 1205 {
		f = s
		goto b
	}
n:
	K = r + 52
o:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if t != 0 {
		goto p
	}
	O = 0
q:
	if O == 0 {
		g = j
		goto c
	}
	ae = *I(p.Add(a, v(u(l2))+v(k[3])))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+36)), 0, 4)))
	if af != 0 {
		g = j
		goto c
	}
	ag = 0
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 7084, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 17708168, 4)))
	if u(P) < u(ah) {
		g = ag
		goto c
	}
	w = 1
	*B(p.Add(a, v(u(l2))+v(k[7]))) = b(w)
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8964, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 600, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 14904, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	*I(p.Add(a, u(c))) = P
	m.T0[al].(func(*base.Module, i, i, i, i, i))(m, Q, w, aj, 1290367, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto r
	}
	g = w
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	an = i(*B(p.Add(a, v(u(c))+15)))
	*B(p.Add(a, v(u(l0))+1)) = b(an)
	m.G0 = c + 16
	return
a:
	F = d
	goto k
s:
	if y == 0 {
		d = o
		goto a
	}
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(E)
	d = E
	goto a
j:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 220, 4)))
	if D == 1297 {
		d = o
		goto a
	}
	if D != 1806 {
		C = q + 236
		goto i
	}
	goto s
b:
	O = f
	goto q
t:
	if G == 0 {
		f = s
		goto b
	}
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(N)
	f = N
	goto b
p:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 220, 4)))
	if L == 1297 {
		f = s
		goto b
	}
	if L != 1806 {
		K = t + 236
		goto o
	}
	goto t
r:
	return
}
func Fn45918(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, n, b, f, o, q, r, g, c, s, t, w, x, y, z, A i
	var B, C, D, E, F i
	var k, l, G, d j
	_, _, _ = o, A, E
	e = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = e
	*I(p.Add(a, v(u(b))+20)) = 11014632
	f = l1 + 128
	*I(p.Add(a, v(u(b))+24)) = f
	o = Fn45173(m, f, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn45919(m, b+12, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(b))+16))
	c = *I(p.Add(a, v(u(b))+12))
	s = Fn45914(m, l1+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))) = h(w)
	k = 0
	if c == -1 {
		d = k
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	l = Fn45905(m, x+c*56)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if g != -1 {
		goto d
	}
	d = l
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = d
	*I(p.Add(a, u(l0))) = c
	*I(p.Add(a, v(u(b))+20)) = 11014632
	E = Fn45176(m, b+20)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
b:
	z = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 11014632
	A = Fn45176(m, b+20)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
d:
	C = *I(p.Add(a, v(u(l1))+20))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+g*56)), 52, 4)))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, D, i(0), 8))), v(l))
	d = k
	goto c
}
func Fn45976(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, r, s, t, w, d, g, x, y, z, A, C, D, E, F, c i
	var G, h, j, H, o, k, e, q, f, l i
	n = 1
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if r != n {
		l = n
		goto c
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if s != 0 {
		l = 0
		goto c
	}
	t = *I(p.Add(a, v(u(l0))+4))
	switch t {
	case 0, 1:
		goto f
	case 2, 3:
		goto g
	default:
	}
	H = 1
	*B(p.Add(a, v(u(l0))+9)) = b(H)
	o = l0 + 3084
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3084, 4)))
	if k == 120 {
		e = o
		goto a
	}
	if k == 137 {
		e = o
		goto a
	}
	f = k
b:
	l = base.B2i32(f != 0)
c:
	return l
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = c
	f = c
	goto b
a:
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = q
	f = q
	goto b
h:
	if c != 0 {
		goto d
	}
	e = h
	goto a
e:
	G = 1
	*B(p.Add(a, v(u(l0))+9)) = b(G)
	h = l0 + 3084
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3084, 4)))
	if j == 137 {
		goto h
	}
	if c != 0 {
		goto i
	}
	if j == 120 {
		e = h
		goto a
	}
i:
	if c == 0 {
		f = j
		goto b
	}
	goto d
g:
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	E = Fn14703(m, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto j
	}
	c = E
	goto e
f:
	w = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4))) = g
	*I(p.Add(a, v(u(d))+260)) = g
	*I(p.Add(a, v(u(d))+220)) = g
	x = *I(p.Add(a, u(d)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 480, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, d)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		c = z
		goto e
	}
j:
	return 0
}
func Fn46334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, D, c, E, q, F, G, K, L, N, r, O, d, s, P, e i
	var Q, f, t, w, R, l, g, x, y, z, S, T, V, W, A, n i
	var X, Y, o i
	var Z j
	_, _ = F, L
	C = 0
	D = m.G0
	c = D - 640
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if E != 2 {
		r = l1
		goto c
	}
	q = c + 432
	F = Fn9465(m, q, l1)
	a = m.M
	G = *I(p.Add(a, base.MemoryEA(m, 108, 16043996, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 48, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, 16043996, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	r = q
c:
	O = m.G0
	d = O - 432
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 416, 8))) = 0
	base.MemoryFill(m, d, i(0), i(413))
	Fn12245(m, d+20, 3, r, 9359917)
	a = m.M
	*I(p.Add(a, v(u(d))+420)) = 4414
	*I(p.Add(a, v(u(d))+416)) = 512374
	s = 0
	*I(p.Add(a, v(u(d))+16)) = s
	*I(p.Add(a, v(u(d))+4)) = 1
	*I(p.Add(a, u(d))) = 0
	Fn15005(m, d+424, l0+860, d)
	a = m.M
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 428, 4)))
	m.G0 = d + 432
	if P != s {
		o = C
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 424, 8))) = 0
	base.MemoryFill(m, c+8, i(0), i(413))
	e = c + 28
	Q = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))) = b(Q)
	f = 0
d:
	t = e + f
	if f == 192 {
		goto e
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t+7)), 0, 1))) = b(w)
	if w != 0 {
		f = f + 1
		goto d
	}
f:
	*H(p.Add(a, v(u(e))+2)) = h(f)
	l = 0
	g = f + 8
g:
	x = e + g
	if l == 192 {
		goto h
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[9]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(y)
	z = 1
	if y != 0 {
		l = l + z
		g = g + z
		goto g
	}
i:
	T = g + -5
	*H(p.Add(a, u(e))) = h(T)
	V = i(*H(p.Add(a, v(u(e))+2)))
	W = g - V + -8
	*H(p.Add(a, v(u(e))+4)) = h(W)
	*I(p.Add(a, v(u(c))+428)) = 109
	*I(p.Add(a, v(u(c))+424)) = 518775
	A = 0
	*I(p.Add(a, v(u(c))+24)) = A
	*I(p.Add(a, v(u(c))+12)) = l2
	*I(p.Add(a, v(u(c))+8)) = A
	Z = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1500, 4))))
	n = Fn15017(m, l0+776, c+8, Z)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if l3 == 0 {
		o = n
		goto a
	}
	if n != 0 {
		o = n
		goto a
	}
	Y = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = Y
	o = n
a:
	m.G0 = c + 640
	return o
b:
	return 0
e:
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t+7)), 0, 1))) = b(R)
	goto f
h:
	S = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(S)
	goto i
}
func Fn46702(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, f, k, l, n, g, o, q, r, c, s, t, w, d, x i
	var y, z, A, B, C, D, E, e, F, G i
	var H, J j
	_, _ = D, F
	h = m.G0
	b = h - 64
	m.G0 = b
	f = Fn46700(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+-148)), 0, 4)))
	g = l1 + n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 4)))
	H = m.T0[q].(func(*base.Module, i) j)(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = c
	base.MemoryFill(m, b+20, i(0), i(40))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = s
	*I(p.Add(a, v(u(c))+184)) = b + 16
	*I(p.Add(a, v(u(b))+12)) = 0
	t = Fn46898(m, c, H, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(b))+12))
	if t|base.B2i32(d == 0) != 0 {
		e = 1
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 248, 4)))
	if x == 0 {
		goto d
	}
	y = Fn46749(m, l0, f, l1, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	e = y
c:
	F = Fn46843(m, b+16)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		m.G0 = b + 64
		return e
	}
a:
	return 0
b:
	C = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn46843(m, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
d:
	A = Fn46735(m, l1, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	e = A
	goto c
}
func Fn47863(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, c, n, o, q, r, s, t, e, w, x, f, y, z, A i
	var B, C, b, D, E, F, G, H, J, g, K, L, N, O, P, Q i
	var R, S, T, h, U, V, d i
	var W j
	_, _ = S, U
	k = 0
	l = m.G0
	c = l - 256
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if 3 < n {
		goto d
	}
	o = Fn47844(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn47864(m, o, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = k
c:
	m.G0 = c + 256
	return d
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-48)), 0, 4)))
	e = l1 + t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 4)))
	f = m.T0[x].(func(*base.Module, i) i)(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		d = 1
		goto c
	}
	b = Fn47148(m, c+8, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn51702(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = Fn47146(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		h = 1
		goto e
	}
	H = *I(p.Add(a, u(l1)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H+-48)), 0, 4)))
	g = l1 + J
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 32, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = Fn51878(m, N, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	h = P
e:
	U = Fn47150(m, b)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		d = h
		goto c
	}
a:
	return 0
b:
	R = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	S = Fn47150(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn47897(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, c, n, o, q, r, s, t, e, w, x, f, y, z, A i
	var B, C, b, D, E, F, G, H, J, g, K, L, N, O, P, Q i
	var R, S, T, h, U, V, d i
	var W j
	_, _ = S, U
	k = 0
	l = m.G0
	c = l - 256
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if 3 < n {
		goto d
	}
	o = Fn47844(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn47898(m, o, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = k
c:
	m.G0 = c + 256
	return d
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-48)), 0, 4)))
	e = l1 + t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 4)))
	f = m.T0[x].(func(*base.Module, i) i)(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		d = 1
		goto c
	}
	b = Fn47148(m, c+8, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn50490(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = Fn47146(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		h = 1
		goto e
	}
	H = *I(p.Add(a, u(l1)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H+-48)), 0, 4)))
	g = l1 + J
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 32, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = Fn51878(m, N, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	h = P
e:
	U = Fn47150(m, b)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		d = h
		goto c
	}
a:
	return 0
b:
	R = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	S = Fn47150(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn47915(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, c, n, o, q, r, s, t, e, w, x, f, y, z, A i
	var B, C, b, D, E, F, G, H, J, g, K, L, N, O, P, Q i
	var R, S, T, h, U, V, d i
	var W j
	_, _ = S, U
	k = 0
	l = m.G0
	c = l - 256
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if 3 < n {
		goto d
	}
	o = Fn47844(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn47845(m, o, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = k
c:
	m.G0 = c + 256
	return d
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-48)), 0, 4)))
	e = l1 + t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 4)))
	f = m.T0[x].(func(*base.Module, i) i)(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		d = 1
		goto c
	}
	b = Fn47148(m, c+8, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn51562(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = Fn47146(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		h = 1
		goto e
	}
	H = *I(p.Add(a, u(l1)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H+-48)), 0, 4)))
	g = l1 + J
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 32, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = Fn51878(m, N, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	h = P
e:
	U = Fn47150(m, b)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		d = h
		goto c
	}
a:
	return 0
b:
	R = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	S = Fn47150(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn47938(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, n, e, d, o, q, r, s, t, w, f, x, y, z, A, C i
	var D, g, E, F, G, H, K, h, c, L, k, l, N, O i
	var P, Q j
	_, _ = z, G
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = n + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 4))) = e
	*I(p.Add(a, v(u(b))+340)) = e
	d = *I(p.Add(a, v(u(b))+4))
	if d == 0 {
		goto b
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1706, 1))))
	if o&1 == 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 152, 4)))
	m.T0[r].(func(*base.Module, i))(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *I(p.Add(a, v(u(b))+48))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t+w<<2)), 0, 4)))
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	z = m.T0[y].(func(*base.Module, i, j, i) i)(m, f, P, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(b))+48))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(C+D<<2)), 0, 4)))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 32, 4)))
	G = m.T0[F].(func(*base.Module, i, j, i) i)(m, g, Q, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(b))+160))
	h = *I(p.Add(a, v(u(l0))+4))
	c = Fn9013(m, 3084, 9685386)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3080, 4))) = -1
	*I(p.Add(a, v(u(c))+3072)) = h
	k = K + h*112
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, v(u(c))+3076)) = l
	N = *I(p.Add(a, v(u(b))+56))
	Fn16211(m, c, N, k, l)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		return c
	}
a:
	return 0
}
func Fn49022(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, n, o, q, r, s, t, w, x, f, y, z, A, B i
	var d, g, C, D, E, e, F, G, H, h, K, c i
	var L j
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	if l != 0 {
		goto d
	}
	d = 1284881
c:
	g = Fn48384(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	e = m.T0[E].(func(*base.Module, i) i)(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = d
	if H < 0 {
		goto e
	}
	h = e
f:
	*I(p.Add(a, u(b))) = h
	Fn52178(m, 3506, 0, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = 1
b:
	m.G0 = b + 16
	return c
d:
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 8)))
	if L == -1 {
		d = 91628
		goto c
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 100, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 22 {
		goto g
	}
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 100, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 22 {
		c = 0
		goto b
	}
g:
	f = 0
	y = *I(p.Add(a, v(u(l0))+264))
	z = *I(p.Add(a, v(u(l0))+268))
	if y != z {
		c = f
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+276))
	B = *I(p.Add(a, v(u(l0))+280))
	if A != B {
		c = f
		goto b
	}
	d = 1332213
	goto c
a:
	return 0
e:
	h = G
	goto f
}
func Fn49031(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, D, e, h, E, j, F, k, f, G, H, l, J, n, g, o i
	var K, q, r, L, s, t, w, x, d, y, z, A, C, N i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	e = *I(p.Add(a, v(u(c))+12))
	h = D - e
	if l1 == 0 {
		goto b
	}
	if 3 < h {
		k = c
		f = e
		goto c
	}
	Fn17613(m, c, 4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = j
	f = F
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = f + 1
	G = 116
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(G)
	s = 117
	t = 114
d:
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	d = 1
	*I(p.Add(a, v(u(w))+12)) = x + d
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(t)
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	*I(p.Add(a, v(u(y))+12)) = z + d
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(s)
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	*I(p.Add(a, v(u(A))+12)) = C + d
	N = 101
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(N)
	return d
b:
	if 4 < h {
		n = c
		g = e
		goto e
	}
	Fn17613(m, c, 5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = *I(p.Add(a, u(l0)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	n = l
	g = J
e:
	o = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = g + o
	K = 102
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(K)
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	*I(p.Add(a, v(u(q))+12)) = r + o
	L = 97
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(L)
	s = 115
	t = 108
	goto d
a:
	return 0
}
func Fn49216(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, q, r, s, t, w, c, d, e, f, x, y i
	var g, z, A, B, h, C i
	var D, E j
	_ = x
	k = m.G0
	b = k - 1072
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 27, 1))))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 87, 1))))
	D = *J(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 1))))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 111, 1))))
	if w < 0 {
		goto b
	}
	c = l0 + 100
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4))) = c
	if s < 0 {
		goto d
	}
	d = l0 + 88
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = D
	if q < 0 {
		goto f
	}
	e = l0 + 76
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	if n < 0 {
		goto h
	}
	f = l0 + 16
i:
	*I(p.Add(a, v(u(b))+8)) = f
	x = Fn9424(m, b+48, 185130, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = Fn11138(m, b+36, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < A {
		goto j
	}
	B = *I(p.Add(a, u(l1)))
	Fn9058(m, B)
	a = m.M
j:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(l1))) = E
	h = 8
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 4))) = C
	m.G0 = b + 1072
	return
b:
	c = t
	goto c
d:
	d = r
	goto e
f:
	e = o
	goto g
h:
	f = l
	goto i
a:
	return
}
func Fn51895(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, D, d, h, E, j, F, k, e, G, H, l, J, n, f, o i
	var K, q, r, L, s, t, w, x, g, y, z, A, C, N i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	d = *I(p.Add(a, v(u(c))+12))
	h = D - d
	if l1 == 0 {
		goto b
	}
	if 3 < h {
		k = c
		e = d
		goto c
	}
	Fn17613(m, c, 4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = j
	e = F
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = e + 1
	G = 116
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(G)
	s = 117
	t = 114
d:
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	g = 1
	*I(p.Add(a, v(u(w))+12)) = x + g
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(t)
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	*I(p.Add(a, v(u(y))+12)) = z + g
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(s)
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	*I(p.Add(a, v(u(A))+12)) = C + g
	N = 101
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(N)
	return
b:
	if 4 < h {
		n = c
		f = d
		goto e
	}
	Fn17613(m, c, 5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = *I(p.Add(a, u(l0)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	n = l
	f = J
e:
	o = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = f + o
	K = 102
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(K)
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	*I(p.Add(a, v(u(q))+12)) = r + o
	L = 97
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(L)
	s = 115
	t = 108
	goto d
a:
	return
}
func Fn52573(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var q, a, f, g, h, e, j, k, r, l, n, o, s, t, w, x i
	var d i
	q = m.G0
	a = q - 80
	m.G0 = a
	f = 255
	if u(l1) < 77 {
		d = f
		goto a
	}
	g = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 75, 1))))
	if u(l1) < u(g+52) {
		d = f
		goto a
	}
	base.MemoryCopy(m, a+16, l0+g+2, i(50))
	h = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 65, 1))) = b(h)
	e = h
	j = a + 16
c:
	k = Fn9460(m, j, a+76, 10)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	if 255 < u(k) {
		goto b
	}
	l = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 76, 4)))
	n = i(*B(p.Add(c, base.MemoryEA(m, v(u(l)), 0, 1))))
	if e != 0 {
		goto e
	}
	if n&255 != 46 {
		goto b
	}
e:
	*B(p.Add(c, base.MemoryEA(m, v(u(a+13+e)), 0, 1))) = b(k)
	o = e + 1
	if o != 3 {
		e = o
		j = l + base.B2i32(n&255 == 46)
		goto c
	}
	s = i(*B(p.Add(c, v(u(a))+14)))
	t = i(*B(p.Add(c, v(u(a))+13)))
	w = i(*B(p.Add(c, v(u(a))+15)))
	if u(s<<8|t<<16|w) < 329217 {
		d = 255
		goto a
	}
	x = i(*S(p.Add(c, base.MemoryEA(m, v(u(l0+l1+-5)), 0, 1))))
	d = x
a:
	m.G0 = a + 80
	return d
b:
	d = 255
	goto a
d:
	return 0
}
func Fn52619(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, E, q, d, r, F, h, s, b, t, k, e, G, w, x, l i
	var H, K, L, N, O, P, Q, g, R, n, T, y, U, z, A, f i
	var C, V, o, D j
	_, _, _ = H, N, R
	c = 0
	E = m.G0
	q = 16
	d = E - q
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 0
	r = d + 8
	F = m.G0
	h = F - q
	if l1 == c {
		k = c
		goto c
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	b = base.I32_ctz(s ^ -1)
	if u(l1) <= u(b) {
		k = c
		goto c
	}
	t = b + 1
	C = base.I64_extend_i32_u(i(u(s) >> (uint(t) % 32)))
	if b != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = C
	e = 1
e:
	if e == 0 {
		f = c
		goto a
	}
	o = *J(p.Add(a, v(u(d))+8))
	if 32 < v(o) {
		f = c
		goto a
	}
	if v(base.I64_extend_i32_u(l1)) < v(o+base.I64_extend_i32_u(e)) {
		f = c
		goto a
	}
	Fn7968(m, l2, base.I32_wrap_i64(o), 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto f
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	R = base.B2i32(g < 0)
	if g < 0 {
		goto g
	}
	n = g
h:
	if n == 0 {
		goto i
	}
	T = *I(p.Add(a, u(l2)))
	if g < 0 {
		goto j
	}
	y = l2
k:
	base.MemoryCopy(m, y, l0+e, n)
i:
	U = *I(p.Add(a, v(u(l2))+4))
	z = i(*S(p.Add(a, v(u(l2))+11)))
	if z < 0 {
		goto l
	}
	A = z
m:
	f = A + e
a:
	m.G0 = d + 16
	return f
c:
	e = k
	goto e
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = 0
	if b == 0 {
		goto n
	}
	base.MemoryCopy(m, h+8, l0+1, b)
n:
	V = *J(p.Add(a, v(u(h))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = V<<(uint(base.I64_extend_i32_u(i(u(b+8)>>4)-b+7))%64) | C
	k = t
	goto c
f:
	w = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	if w == 0 {
		goto o
	}
	m.ExcPending = 1
b:
	return 0
o:
	x = i(D)
	m.G0 = d
	l = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = 11144824
	*I(p.Add(a, u(l))) = 0
	H = Fn9026(m, x)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if L != 1 {
		goto p
	}
	N = Fn9042(m, x)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	f = 0
	goto a
p:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto b
g:
	n = Q
	goto h
j:
	y = T
	goto k
l:
	A = U
	goto m
}
func Fn53292(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, c, d, e, f, g, n, h, l, k, r, b, s, t, w, x i
	var y, z, A, B, C, D, E, F, G, H, J, o i
	var K j
	_, _, _, _, _, _, _ = s, w, y, A, C, F, H
	q = m.G0
	c = q - 160
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 34, 4)))
	e = 24
	f = 65280
	g = 8
	n = d<<(uint(e)%32) | d&f<<(uint(g)%32) | (i(u(d)>>(uint(g)%32))&f | i(u(d)>>(uint(e)%32)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0+38)), 0, 4)))
	l = h<<(uint(e)%32) | h&f<<(uint(g)%32) | (i(u(h)>>(uint(g)%32))&f | i(u(h)>>(uint(e)%32)))
	if n == l {
		o = l
		goto c
	}
	k = Fn52838(m, c+8, 1, 12239)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 11150416
	b = k + 4
	s = Fn9639(m, b, 1513075, 26)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn8119(m, b, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9639(m, b, 1512813, 31)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn8119(m, b, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9639(m, b, 1409169, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	H = Fn59015(m, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	o = -1
c:
	m.G0 = c + 160
	return o
b:
	return 0
a:
	E = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	F = Fn59015(m, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto b
}
func Fn53509(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, J, d, s, K, L, N, l, f, O, g, t, P, w, x, y i
	var z, Q, A, n, C, R, e, S, T, j, o, q, D, E, U, F i
	var V, W, G, X, Y, c i
	r = 0
	J = m.G0
	d = J - 16
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(r)
	s = 10
	if l1 == r {
		l = s
		goto b
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if K == 0 {
		l = s
		goto b
	}
	L = Fn52807(m, l1, d+15)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	l = L
b:
	f = Fn53374(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if f != 0 {
		goto d
	}
	c = 1504
a:
	m.G0 = d + 16
	return c
c:
	return 0
d:
	g = d + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+10)), 0, 1))))
	w = i(u(t)>>6) & 15
	if w != 0 {
		goto e
	}
	x = 16384
f:
	y = x & 130560
	z = P<<16&-131072 | y
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	A = i(u(t)>>1) & 15
	if A != 0 {
		goto g
	}
	n = z & 16645632
	C = y
h:
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 2))) = h(n)
	R = i(u(n) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(d+10)), 0, 1))) = b(R)
	*I(p.Add(a, u(g))) = C | Q&-131072
	e = 104
	if u(l0+50800016) < 50800000 {
		c = e
		goto a
	}
	if l0 == 0 {
		c = e
		goto a
	}
	S = *I(p.Add(a, v(u(f))+112))
	if S&2048 != 0 {
		c = e
		goto a
	}
	T = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if j == T {
		goto i
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	q = *I(p.Add(a, u(j)))
	if o != q {
		goto j
	}
	F = 0
k:
	if F != 0 {
		c = e
		goto a
	}
i:
	if u(l0+51200015) < 399999 {
		c = e
		goto a
	}
	V = *I(p.Add(a, k[10]))
	if l0 == V {
		c = e
		goto a
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6, 1))))
	if W&2 != 0 {
		c = e
		goto a
	}
	G = i(*B(p.Add(a, v(u(d))+15)))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 209, 1))) = b(G)
	if G == 0 {
		goto l
	}
	X = *I(p.Add(a, v(u(f))+76))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 80, 1))))
	if Y != 1 {
		c = 103
		goto a
	}
l:
	c = l
	goto a
e:
	x = i(512) << (uint(w) % 32)
	goto f
g:
	n = z | 131072
	C = i(512) << (uint(A) % 32) & 130048
	goto h
j:
	D = Fn9494(m, q, l0, (o-q)>>2)
	a = m.M
	if D != 0 {
		goto m
	}
	E = o
n:
	U = *I(p.Add(a, v(u(j))+4))
	F = base.B2i32(E != U)
	goto k
m:
	E = D
	goto n
}
func Fn53728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, k, c, l, n, o, e, f, d, x, y, q, z, r, A i
	var s, t, w, C, D i
	var E j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto d
	}
	h = l1 + 4
	e = h
	f = h
b:
	d = Fn9055(m, 24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	*I(p.Add(a, v(u(d))+8)) = e
	y = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if q == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = q
f:
	z = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, z, d)
	a = m.M
	r = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = A + r
	s = d
	t = r
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(t)
	*I(p.Add(a, u(l0))) = s
	return
e:
	w = Fn9036(m, 4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 9706628
	Fn9040(m, w, 9706744, 3542)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(l) <= u(k) {
		goto h
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
		goto c
	}
	e = c
	f = c
	goto b
i:
	e = c
	f = c + 4
	goto b
h:
	if !(u(l) < u(k)) {
		s = c
		t = 0
		goto g
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto c
	}
	goto i
a:
	return
}
func Fn53859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, c, r, d, s, t, w, g, e, h, k, l, b, x, n, f i
	var y, z, A, B, C i
	var o j
	q = m.G0
	c = q - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
	switch l3 {
	case 0, 3:
		goto b
	default:
	}
	Fn58989(m, 889717, 518808, 48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = Fn53860(m, 0, c+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if l2 != 0 {
		goto c
	}
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	g = -56
	e = i(u(w&-8+g)>>1) + g
	h = 4096
	if u(e) < u(h) {
		goto d
	}
	k = h
e:
	if e != 0 {
		goto f
	}
	l = 64
g:
	b = Fn59055(m, t, l, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	n = b + 16
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = o
	f = b + 24
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = y
	*I(p.Add(a, u(n))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	A = z + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), u(A))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4))) = b
i:
	m.G0 = c + 16
	return d
a:
	return 0
c:
	Fn53871(m, d, l1, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4))) = 0
	Fn58989(m, 252360, 518808, 63)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = e
	goto e
f:
	l = k
	goto g
}
func Fn53903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, b, z, d, e, f, c, A, k, l, n, o, q, B, r, C i
	var D, s, t, g, E, w, h, j, x, F i
	y = m.G0
	b = y - 16
	m.G0 = b
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if z != 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	e = 0
	if d == e {
		x = e
		goto c
	}
	f = d
	c = e
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	if A&65472 != 2048 {
		h = c
		goto e
	}
	k = *I(p.Add(a, v(u(l1))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(c) < u(l) {
		s = c
		t = k
		goto f
	}
	n = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	q = l << 1
	B = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	r = m.T0[B].(func(*base.Module, i, i, i, i) i)(m, n, k, o*c, o*q)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+12)) = q
	*I(p.Add(a, v(u(l1))+4)) = r
	D = *I(p.Add(a, v(u(l1))+8))
	s = D
	t = r
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if g == 0 {
		goto g
	}
	base.MemoryCopy(m, t+g*s, b+12, g)
g:
	E = *I(p.Add(a, v(u(l1))+8))
	w = E + 1
	*I(p.Add(a, v(u(l1))+8)) = w
	h = w
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 348, 4)))
	*I(p.Add(a, v(u(b))+12)) = j
	if j != 0 {
		f = j
		c = h
		goto d
	}
	x = h
c:
	m.G0 = b + 16
	return x
b:
	Fn58989(m, 1087761, 505635, 817)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn54937(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var y, b, l, z, d, n, o, e, f, q, r, s, A, B, t, C i
	var g, D, w, c, x, E, F, G, h, j i
	_ = F
	y = m.G0
	b = y - 16
	m.G0 = b
	if l2 == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
b:
	l = -2
	z = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if l0 == l {
		o = l
		goto c
	}
	n = base.I32_div_u_s(l0, d)
	o = n + base.B2i32(l0-n*d != 0)
c:
	if d != 0 {
		goto d
	}
	h = z
	j = 1
a:
	if l2 == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = h
e:
	m.G0 = b + 16
	return j
d:
	e = 0
	f = e
	q = e
	r = 1
	s = e
f:
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = A
	B = *I(p.Add(a, k[11]))
	t = Fn54935(m, B+f, 1, o, l1, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	g = t & r
	D = *I(p.Add(a, v(u(b))+12))
	if t != 0 {
		goto h
	}
	w = 0
i:
	c = w + q
	x = s + 1
	E = *I(p.Add(a, k[12]))
	if u(x) < u(E) {
		f = f + 9120
		q = c
		r = g
		s = x
		goto f
	}
	if c != 0 {
		goto j
	}
	h = 0
	j = g
	goto a
g:
	return 0
h:
	w = D
	goto i
j:
	F = 0
	G = *I(p.Add(a, k[13]))
	*I(p.Add(a, k[13])) = G + c
	h = c
	j = g
	goto a
}
func Fn54994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, b, n, o, q, r, s, c, t, e, f, w, g, x, y, z i
	var d, A, B, C, D, E, F, G i
	var K, L, N j
	_ = F
	l = m.G0
	b = l - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 1641
	*I(p.Add(a, v(u(b))+8)) = 339915
	K = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = K
	Fn52839(m, l0+88, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if l1 != o {
		d = 0
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(q+(r+-1)&s<<2)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))))
	f = 8
	w = e<<(uint(f)%32) | i(u(e)>>(uint(f)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(t)), 6, 2))) = h(w)
	g = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if x == g {
		d = g
		goto a
	}
	L = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	if L != N {
		d = 0
		goto a
	}
	if l3 == 0 {
		goto c
	}
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	base.MemoryCopy(m, l4, y+z, l3)
c:
	d = 1
a:
	A = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(A))
	B = base.AtomicLoad32_8u(m, l0, i(116))
	if B != 1 {
		goto d
	}
	C = 0
	base.AtomicStore32_8(m, l0, i(116), C)
	D = *I(p.Add(a, v(u(l0))+92))
	Fn57688(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[14])) = G + 1
d:
	m.G0 = b + 16
	return d
b:
	return 0
}
func Fn55087(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, c, g, b, s, e, h, d, t, k, l, w, n, x, y, o i
	var z, A, C, D, q, f i
	var E, F j
	r = m.G0
	c = r - 32
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if g == 0 {
		goto c
	}
	b = g
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if s == 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+12))
	h = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = h
	d = Fn55005(m, c+20, h, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 0
	k = *I(p.Add(a, v(u(b))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = k
	*I(p.Add(a, v(u(d))+4)) = e + 36
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	*I(p.Add(a, u(d))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = d
	*I(p.Add(a, v(u(e))+36)) = d
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	n = 1
	*I(p.Add(a, v(u(e))+44)) = w + n
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 1))))
	if x != n {
		goto a
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 34, 1))))
	E = *J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = E
	F = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	*J(p.Add(a, u(c))) = F
	o = Fn54984(m, k, c, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if o != 10 {
		f = o
		goto d
	}
	A = *I(p.Add(a, v(u(l0))+12))
	C = Fn55038(m, A, b+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == 0 {
		goto a
	}
	f = 11
d:
	m.G0 = c + 32
	return f
c:
	f = 10
	goto d
a:
	q = *I(p.Add(a, u(b)))
	if q != 0 {
		b = q
		goto e
	}
	goto c
b:
	return 0
}
func Fn55227(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, c, d, f, w, g, h, k, e, l, n, o, q, b, x, r i
	var y, z, A, B, C, D, E, F, G, s i
	var H j
	_, _ = B, F
	t = m.G0
	c = t - 32
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(f) <= u(d) {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = w
	g = d + 4
	*I(p.Add(a, v(u(l0))+4)) = g
	*I(p.Add(a, u(l1))) = 0
	s = g
c:
	*I(p.Add(a, v(u(l0))+4)) = s
	m.G0 = c + 32
	return
b:
	h = *I(p.Add(a, u(l0)))
	k = (d - h) >> 2
	e = k + 1
	if 1073741824 <= u(e) {
		goto d
	}
	l = f - h
	n = l >> 1
	if u(e) < u(n) {
		goto e
	}
	o = e
f:
	if u(l) < 2147483644 {
		goto g
	}
	q = 1073741823
h:
	b = Fn55228(m, c+12, q, k, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = y
	*I(p.Add(a, u(l1))) = 0
	*I(p.Add(a, v(u(b))+8)) = r + 4
	Fn55229(m, l0, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto i
	}
	E = *I(p.Add(a, v(u(l0))+4))
	F = Fn55230(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = E
	goto c
d:
	Fn55231(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = n
	goto f
g:
	q = o
	goto h
a:
	return
i:
	A = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	B = Fn55230(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto a
}
func Fn55514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, A, t, B, C, w, D, E, x, y, z, h, k, b, c, d i
	var l, n, F, o, e, f, g, G, q, H, r i
	var J j
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = s
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if A != 0 {
		h = A
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	C = (s + 7) & -8
	J = j(*U(p.Add(a, v(u(t))+28)))
	if v(base.I64_extend_i32_u(B)+base.I64_extend_i32_u(C)) <= v(J) {
		x = t
		y = B
		goto a
	}
	w = Fn59052(m, l3, s)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	if w != 0 {
		goto d
	}
	z = 0
e:
	*I(p.Add(a, u(l1))) = z
	h = z
b:
	k = *I(p.Add(a, u(l0)))
	b = 24
	c = 65280
	d = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = k<<(uint(b)%32) | k&c<<(uint(d)%32) | (i(u(k)>>(uint(d)%32))&c | i(u(k)>>(uint(b)%32)))
	l = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = l<<(uint(b)%32) | l&c<<(uint(d)%32) | (i(u(l)>>(uint(d)%32))&c | i(u(l)>>(uint(b)%32)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = n<<(uint(b)%32) | n&c<<(uint(d)%32) | (i(u(n)>>(uint(d)%32))&c | i(u(n)>>(uint(b)%32)))
	F = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = 24
	f = 65280
	g = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4))) = o<<(uint(e)%32) | o&f<<(uint(g)%32) | (i(u(o)>>(uint(g)%32))&f | i(u(o)>>(uint(e)%32)))
	G = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4))) = q<<(uint(e)%32) | q&f<<(uint(g)%32) | (i(u(q)>>(uint(g)%32))&f | i(u(q)>>(uint(e)%32)))
	H = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 20, 4))) = r<<(uint(e)%32) | r&f<<(uint(g)%32) | (i(u(r)>>(uint(g)%32))&f | i(u(r)>>(uint(e)%32)))
	return
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4))) = y + C
	z = x + y
	goto e
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	x = w
	y = E
	goto a
c:
	return
}
func Fn55676(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, k, c, l, e, n, o, q, r, s, t, d, w, f i
	var x, y, z, A, B, C, D, E, F, G i
	var H, J j
	_, _, _, _, _, _, _ = h, o, s, y, B, D, F
	g = m.G0
	b = g - 160
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4))) = l2
	h = Fn9444(m, 18459704, 4128, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	switch l0 + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.G0 = b + 160
	return
a:
	return
e:
	F = Fn59015(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
d:
	d = Fn52838(m, b+4, 1, 11945)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150416
	f = 18459704
	x = Fn9478(m, f)
	a = m.M
	y = Fn9639(m, d+4, f, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto f
	}
	D = Fn59015(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
c:
	c = Fn52838(m, b+4, 3, 11944)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11150376
	e = 18459704
	n = Fn9478(m, e)
	a = m.M
	o = Fn9639(m, c+4, e, n)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto e
	}
	r = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	s = Fn59015(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto a
f:
	A = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	B = Fn59015(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn55677(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, k, c, l, e, n, o, q, r, s, t, d, w, f i
	var x, y, z, A, B, C, D, E, F, G i
	var H, J j
	_, _, _, _, _, _, _ = h, o, s, y, B, D, F
	g = m.G0
	b = g - 160
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4))) = l2
	h = Fn9444(m, 18463832, 4128, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	switch l0 + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.G0 = b + 160
	return
a:
	return
e:
	F = Fn59015(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
d:
	d = Fn52838(m, b+4, 1, 11947)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150416
	f = 18463832
	x = Fn9478(m, f)
	a = m.M
	y = Fn9639(m, d+4, f, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto f
	}
	D = Fn59015(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
c:
	c = Fn52838(m, b+4, 3, 11946)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11150376
	e = 18463832
	n = Fn9478(m, e)
	a = m.M
	o = Fn9639(m, c+4, e, n)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto e
	}
	r = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	s = Fn59015(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto a
f:
	A = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	B = Fn59015(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn55896(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, d, t, w, x, y, c, z, A, B, C, D, E, F, G, e i
	var h, H, f, l, n, o, q, J, r, K, g, L, N, O, b i
	var P j
	s = m.G0
	d = s - 16
	m.G0 = d
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 72, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = Fn11138(m, d+4, 459957)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = Fn46405(m, x, c, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < F {
		goto e
	}
	G = *I(p.Add(a, u(c)))
	Fn9058(m, G)
	a = m.M
e:
	if A != 0 {
		b = 11
		goto a
	}
	e = 10
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if u(h+50800016) < 50800000 {
		b = e
		goto a
	}
	H = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if f == H {
		g = h
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	n = *I(p.Add(a, u(f)))
	if l != n {
		goto g
	}
	r = 0
h:
	if r != 0 {
		b = e
		goto a
	}
	K = *I(p.Add(a, u(l1)))
	g = K
f:
	if u(g+51200015) < 399999 {
		b = e
		goto a
	}
	L = *I(p.Add(a, k[10]))
	if g == L {
		b = e
		goto a
	}
	N = Fn53331(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	b = N
a:
	m.G0 = d + 16
	return b
d:
	C = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < D {
		goto i
	}
	E = *I(p.Add(a, u(c)))
	Fn9058(m, E)
	a = m.M
i:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
c:
	return 0
b:
	goto c
g:
	o = Fn9494(m, n, h, (l-n)>>2)
	a = m.M
	if o != 0 {
		goto j
	}
	q = l
k:
	J = *I(p.Add(a, v(u(f))+4))
	r = base.B2i32(q != J)
	goto h
j:
	q = o
	goto k
}
func Fn56299(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, C, D, f, g, E, o, b, c, q, d, h, r, F, s, G i
	var t, j, w, x, k, e, l, H, J, y, z, A, K i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if n == 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	f = 0
d:
	g = D + f*12
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 1))))
	if E != 1 {
		goto a
	}
	o = 0
	b = C + 112
	c = o
	q = o
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if h == 0 {
		j = q
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 88, 4)))
	if r == 0 {
		b = d
		goto b
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 1))))
	if F != 0 {
		b = d
		goto b
	}
	s = *I(p.Add(a, u(g)))
	G = base.B2i32(c != s)
	t = *I(p.Add(a, v(u(h))+72))
	if c != s {
		b = d
		c = c + G
		q = t
		goto b
	}
	j = t
e:
	if j == 0 {
		goto f
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if x == 0 {
		goto a
	}
	k = w + 4
	e = x
	l = 0
g:
	if e != j {
		goto h
	}
	*I(p.Add(a, u(g))) = l
a:
	A = f + 1
	if A != n {
		f = A
		goto d
	}
c:
	return
f:
	Fn58989(m, 0, 508076, 4186)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto a
h:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 1))))
	J = *I(p.Add(a, v(u(e))+132))
	if J != 0 {
		goto k
	}
	y = 0
l:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if z != 0 {
		k = k + 4
		e = z
		l = y + l
		goto g
	}
	goto j
k:
	y = H ^ 1
	goto l
i:
	return
}
func Fn56986(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, h, b, k, d, l, e, n, f, o, g, q, r, s, t, w i
	var x, y, z, A, C, D, E, F i
	var G, H j
	_, _, _ = l, t, A
	c = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 3233
	*I(p.Add(a, v(u(b))+16)) = 512797
	k = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u((c-k)&l1)), 42, 1))))
	l = base.B2i32(d < c)
	if d < c {
		goto b
	}
	e = -4
c:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 1))))
	if d < c {
		goto d
	}
	f = -5
e:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 1))))
	G = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = G
	g = Fn54415(m, b+24, b+8, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn56970(m, l0, l0, 0, i(u(n|o<<8)>>3))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	A = Fn56864(m, g+4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, D+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto g
	}
	m.G0 = b + 32
	return
b:
	e = -3
	goto c
d:
	f = -4
	goto e
a:
	return
f:
	s = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = Fn56864(m, g+4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, x+64)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		{
			m.ExcTag = u(s)
			m.ExcVals[0] = v(H)
			m.ExcPending = 1
		}
		goto a
	}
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
g:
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
}
func Fn56987(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, h, b, k, d, l, e, n, f, o, g, q, r, s, t, w i
	var x, y, z, A, C, D, E, F i
	var G, H j
	_, _, _ = l, t, A
	c = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 3250
	*I(p.Add(a, v(u(b))+12)) = 512797
	k = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u((c-k)&l1)), 42, 1))))
	l = base.B2i32(d < c)
	if d < c {
		goto b
	}
	e = -4
c:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 1))))
	if d < c {
		goto d
	}
	f = -5
e:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 1))))
	G = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(b))) = G
	g = Fn56901(m, b+20, b, l0, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn56970(m, l0, l2, i(u(n|o<<8)>>3), 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	A = Fn56872(m, g+4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, D+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto g
	}
	m.G0 = b + 32
	return
b:
	e = -3
	goto c
d:
	f = -4
	goto e
a:
	return
f:
	s = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = Fn56872(m, g+4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, x+64)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		{
			m.ExcTag = u(s)
			m.ExcVals[0] = v(H)
			m.ExcPending = 1
		}
		goto a
	}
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
g:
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
}
func Fn57040(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, c, d, q, D, r, s, h, t, w, x, y, e, E, F, f i
	var j, G, b, H, g, k, l, n, o, J, z, A, K, L, N, O i
	var P, Q, R, B, S i
	C = m.G0
	c = C - 32
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(q) <= u(d) {
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = D
	B = d + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = B
	m.G0 = c + 32
	return
d:
	Fn57043(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = *I(p.Add(a, u(l0)))
	s = d - r
	h = s>>2 + 1
	if 1073741824 <= u(h) {
		goto d
	}
	t = l0 + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = t
	w = q - r
	x = w >> 1
	if u(h) < u(x) {
		goto e
	}
	y = h
f:
	if u(w) < 2147483644 {
		goto g
	}
	e = 1073741823
h:
	if e != 0 {
		goto i
	}
	f = 0
j:
	*I(p.Add(a, v(u(c))+12)) = f
	j = f + s
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = G
	*I(p.Add(a, v(u(c))+24)) = f + e<<2
	*I(p.Add(a, v(u(c))+16)) = j
	*I(p.Add(a, v(u(c))+20)) = j + 4
	b = c + 12
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	g = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = H + (g - k)
	if g == k {
		goto k
	}
	n = g
	o = l
l:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = J
	z = 4
	A = n + z
	if A != k {
		n = A
		o = o + z
		goto l
	}
k:
	*I(p.Add(a, v(u(b))+4)) = l
	*I(p.Add(a, v(u(l0))+4)) = g
	K = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = l
	*I(p.Add(a, v(u(b))+4)) = K
	L = *I(p.Add(a, v(u(l0))+4))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = N
	*I(p.Add(a, v(u(b))+8)) = L
	O = *I(p.Add(a, v(u(l0))+8))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = P
	*I(p.Add(a, v(u(b))+12)) = O
	Q = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = Q
	R = *I(p.Add(a, v(u(l0))+4))
	B = R
	goto c
i:
	E = Fn57044(m, t, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = E
	goto j
e:
	y = x
	goto f
g:
	e = y
	goto h
a:
	return
}
func Fn57249(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, e, f, c, g, d, o, b, h, j, q, r, k, s, t i
	var w, x, y, z, A, C i
	_ = o
	l = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if l == 1 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1660, 4)))
	if n == 0 {
		goto d
	}
	e = *I(p.Add(a, v(u(l0))+1656))
	if e == 0 {
		goto b
	}
	f = l0 + 1656
	c = e
	g = f
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	o = base.B2i32(u(d) < u(l1))
	if u(d) < u(l1) {
		goto f
	}
	b = c
g:
	if u(d) < u(l1) {
		goto h
	}
	h = 0
i:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 4)))
	if j != 0 {
		c = j
		g = b
		goto e
	}
	if b == f {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if u(l1) < u(q) {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if r != l1 {
		goto j
	}
	k = Fn57303(m, l0+1632, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if k != 10 {
		goto k
	}
	Fn57222(m, l0+1648, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1896, 4)))
	Fn57688(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
k:
	return k
j:
	Fn58989(m, 456165, 507661, 933)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 1470454, 507661, 932)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1464681, 507661, 930)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 427958, 507661, 679)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b = g
	goto g
h:
	h = 4
	goto i
a:
	return 0
}
func Fn57580(m *base.Module) int32 {
	a := m.M
	var h, s, e, t, w, x, f, j, y, l, z, A, n, C, o, q i
	var r, D, c, E, F, G, g, H, J, K i
	h = 0
	s = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18424760, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	w = *I(p.Add(a, u(e)))
	x = base.I32_div_s(t-w, i(76))
	f = h
	j = h
b:
	y = *I(p.Add(a, u(e)))
	l = 1
	z = i(base.AtomicRmwXchgLane(p.Add(a, base.AtomicEA(m, y+f*76, i(72), 1)), 255, base.Ui32(l)))
	if z&l != 0 {
		goto c
	}
	A = *I(p.Add(a, u(e)))
	g = A + f*76
d:
	H = base.AtomicLoad32_8u(m, g, i(72))
	if H != 0 {
		goto e
	}
	Fn58989(m, 381785, 515009, 1018)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	D = *I(p.Add(a, k[15]))
	c = Fn9055(m, base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(D), d(1.3)))+76)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 1))) = b(F)
	*I(p.Add(a, u(c))) = c + 76
	G = 1
	base.AtomicStore32_8(m, c, i(72), G)
	g = c
	goto d
c:
	n = Fn9143(m)
	a = m.M
	if n != 0 {
		goto h
	}
i:
	o = f + 1
	if o == x {
		goto j
	}
	q = o
k:
	r = j + 1
	if r != 384 {
		f = q
		j = r
		goto b
	}
	goto g
h:
	C = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(C+28)), 0, 4))) = n
	goto i
j:
	q = 0
	goto k
a:
	return 0
e:
	return g
f:
	m.ExcPending = 0
	m.G0 = s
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
func Fn57836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, k, e, l, n, f, g, o, h, j, q, c, r, d, s i
	if l2 == 0 {
		goto a
	}
	b = l2
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if k != 16 {
		goto f
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if e == 265 {
		goto g
	}
	switch e + -266 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	j = Fn57840(m, l0, l1, b, l3, l4, l5)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if j == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 52, 1))))
	if r != 1 {
		goto j
	}
	if c == 60 {
		goto a
	}
	if c != 269 {
		goto c
	}
	d = 0
d:
	return d
a:
	return 0
f:
	Fn58989(m, 1003254, 504821, 240)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	g = Fn57836(m, l0, l1, f, l3, l4, l5)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if g != 0 {
		d = g
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if h == 0 {
		goto a
	}
	b = h
	goto e
i:
	Fn58989(m, 861909, 504821, 242)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 861945, 504821, 241)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
c:
	d = j
	goto d
j:
	if c == 62 {
		goto a
	}
	if c == 268 {
		d = 0
		goto d
	}
	goto c
	goto c
}
func Fn58203(m *base.Module, l0 int32) {
	a := m.M
	var w, e, x, y, z, c, k, g, l, n, A, C, D, o, q, E i
	var F, G, d, r, K, L, N, s, O, P, t, Q, R, S, T, V i
	var W, X i
	var f, Y j
	_, _, _ = A, E, R
	w = m.G0
	e = w - 16
	m.G0 = e
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 104, 4)))
	if y == 1 {
		goto c
	}
	Fn58989(m, 844580, 517356, 403)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = e + 16
	return
a:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto f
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
		goto g
	}
	*I(p.Add(a, v(u(d))+1100)) = 2
g:
	if r != 2 {
		t = d
		goto h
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
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 409
	*I(p.Add(a, v(u(e))+8)) = 517356
	Q = *I(p.Add(a, v(u(l0))+4))
	Y = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(e))) = Y
	R = Fn54335(m, Q, 1, t, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(l0))+4))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 128, 4)))
	if V != 2 {
		goto e
	}
	Fn58989(m, 374342, 517356, 416)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto d
f:
	return
}
func Fn58455(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, s, g, t, j, k, K, w, L, N, l, x, O, d, y, P i
	var Q, z, A, R, C, S, D, T, U, V, W, e, X, Y, h, E i
	var Z, n, aa, o, ab, ac, ad, f, F, ae, q, r, G, J, b i
	c = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if s == c {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 1828, 4)))
	if g != 0 {
		goto d
	}
	l = 0
c:
	if l == 0 {
		b = c
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if x == 0 {
		b = c
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	d = O
	y = x
e:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+41)), 0, 1))))
	if P&32 != 0 {
		goto f
	}
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	if Q == l1 {
		goto g
	}
f:
	z = y + -1
	if z != 0 {
		d = d + 96
		y = z
		goto e
	}
	b = c
a:
	return b
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if u(j) <= u(t) {
		goto h
	}
	k = t
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if K != 0 {
		goto j
	}
	w = k + 4
	if !(u(j) <= u(w)) {
		k = w
		goto i
	}
h:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	N = *I(p.Add(a, v(u(g))+8))
	l = base.B2i32(L&(N^-1) != 0)
	goto c
j:
	l = 1
	goto c
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d+52)), 0, 4)))
	if A == 0 {
		b = c
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+20))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 1828, 4)))
	if C == 0 {
		b = c
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(A)), 104, 2))))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S+i(u(D)>>3))), 0, 1))))
	if i(u(T)>>(uint(D&7)%32))&1 == 0 {
		b = c
		goto a
	}
	U = *I(p.Add(a, v(u(l0))+16))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 48, 1))))
	if V&32 != 0 {
		return 1
	}
	W = *I(p.Add(a, v(u(l0))+28))
	e = W
k:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+41)), 0, 1))))
	if X&32 != 0 {
		goto l
	}
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	if Y == l1 {
		goto m
	}
l:
	e = e + 96
	goto k
n:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if F == 0 {
		b = 1
		goto a
	}
	ae = *I(p.Add(a, v(u(f))+4))
	q = ae
	r = F<<3 + -8
o:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	J = base.B2i32(767 < u(G))
	if u(G) < 768 {
		b = J
		goto a
	}
	if r != 0 {
		q = q + 8
		r = r + -8
		goto o
	}
	b = J
	goto a
m:
	h = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e+52)), 0, 4)))
	if E == h {
		f = h
		goto b
	}
	Z = *I(p.Add(a, v(u(l0))+20))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 1828, 4)))
	if n == 0 {
		f = h
		goto b
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 104, 2))))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa+i(u(o)>>3))), 0, 1))))
	if i(u(ab)>>(uint(o&7)%32))&1 == 0 {
		f = h
		goto b
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 36, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+o<<2)), 0, 4)))
	f = ad
b:
	goto n
}
func Fn58962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var e, c, f, g, d, j, k, l, n, o, q i
	e = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(i(u(e)>>4)) <= u(l1) {
		goto b
	}
	c = Fn9055(m, 248)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = l3
	g = 0
	*B(p.Add(a, v(u(c))+12)) = b(g)
	*I(p.Add(a, v(u(c))+8)) = 1
	*I(p.Add(a, v(u(c))+4)) = l2
	*I(p.Add(a, u(c))) = l1
	base.MemoryCopy(m, c+24, l4, i(140))
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 1))) = b(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 4))) = d
	*I(p.Add(a, v(u(c))+212)) = l5
	*J(p.Add(a, v(u(c))+204)) = 4294967297
	*I(p.Add(a, v(u(c))+200)) = l5
	*I(p.Add(a, v(u(c))+196)) = l6
	*I(p.Add(a, v(u(c))+192)) = l5
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 2))))
	*H(p.Add(a, v(u(c))+188)) = h(j)
	k = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, v(u(c))+180)) = k
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+50)), 0, 1))))
	n = l & 3
	*B(p.Add(a, base.MemoryEA(m, v(u(c+190)), 0, 1))) = b(n)
	o = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, v(u(c))+184)) = o & 131071
c:
	return c
b:
	Fn58989(m, 792547, 510481, 1468)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn59153(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, d, q, r, s, D, t, E, F, G, c, b, K, L, N, O i
	var P, Q, R, S, w, T, U, V, W, g, X, x, e, Y, f, k i
	var Z, n, o, y, l, z, aa, A i
	var B, ab, ac j
	_, _ = N, V
	C = m.G0
	d = C - 16
	m.G0 = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if q != 0 {
		A = q
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 0
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	r = *I(p.Add(a, v(u(l0))+16))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 52, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	if D != 0 {
		goto e
	}
	c = base.I32_wrap_i64(B)
f:
	b = Fn60392(m, 64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 2))) = h(L)
	*I(p.Add(a, u(b))) = 11515044
	N = Fn60340(m, b, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto g
	}
	R = Fn60357(m, b, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+16))
	ac = *J(p.Add(a, v(u(l0))+24))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 52, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	V = m.T0[U].(func(*base.Module, i, j, j, i, i, i) i)(m, w, 0, ac, R, c, d+12)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if c < -1 {
		goto b
	}
	g = i(*H(p.Add(a, v(u(b))+4)))
	if g&16 == 0 {
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	x = g & 2
	if x != 0 {
		goto h
	}
	e = X
i:
	if c != -1 {
		goto j
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if x != 0 {
		goto k
	}
	f = Y
l:
	if e < 1 {
		o = f
		goto c
	}
	k = f
m:
	Z = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	if Z == 0 {
		o = k
		goto c
	}
	n = k + 2
	if u(n) < u(f+e<<1) {
		k = n
		goto m
	}
	o = n
c:
	l = (o - f) >> 1
n:
	if 1023 < l {
		goto o
	}
	z = l<<5 | g&31
p:
	aa = z & 65519
	*H(p.Add(a, v(u(b))+4)) = h(aa)
b:
	*I(p.Add(a, v(u(l0))+12)) = b
	A = b
d:
	m.G0 = d + 16
	return A
e:
	t = 0
	E = *I(p.Add(a, v(u(s))+28))
	F = m.T0[E].(func(*base.Module, i, j, j, i, i, i) i)(m, r, 0, B, t, t, d+12)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		*I(p.Add(a, v(u(d))+12)) = 0
		c = F
		goto f
	}
a:
	return 0
g:
	P = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn60393(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto a
h:
	e = 29
	goto i
j:
	if c < e {
		goto q
	}
	y = e
r:
	l = y
	goto n
k:
	f = b + 6
	goto l
q:
	y = c
	goto r
o:
	*I(p.Add(a, v(u(b))+8)) = l
	z = g | -32
	goto p
}
func Fn59168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, c, f, g, k, l, d, n, o, q, r, s, t, w, x i
	var y, z, A, B i
	var C j
	_, _, _, _, _ = k, r, t, x, A
	e = m.G0
	b = e - 224
	m.G0 = b
	c = 112
	base.MemoryFill(m, b+c, i(0), c)
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = 112
	*I(p.Add(a, v(u(b))+112)) = 878368812
	base.MemoryFill(m, b, i(0), i(112))
	f = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(f)
	*I(p.Add(a, u(l0))) = 11515044
	*I(p.Add(a, v(u(b))+12)) = 112
	*I(p.Add(a, u(b))) = 878368812
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < g {
		goto b
	}
	k = Fn60590(m, b+112, l2, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = Fn60590(m, b, l0, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, u(l3)))
	if 0 < o {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, v(u(d))+8)) = q | 8
c:
	r = Fn59169(m, l1, b+112, b, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn60589(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn60589(m, b+112)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = b + 224
	return
a:
	z = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = Fn60353(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
d:
	return
}
func Fn59314(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, h, c, d, n, j, o, q, r, s, t, e, w, f, k i
	var x, l, y i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, u(l0)))
	if g != l0+24 {
		goto b
	}
	c = 2000
c:
	if 4 < c-b {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 8
	return 0
b:
	if b == 2147483647 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 8
		return 0
	}
	if 1073741822 < b {
		goto e
	}
	h = b << 1
f:
	c = h
	goto c
e:
	h = 2147483647
	goto f
d:
	d = c << 1
	if d != 0 {
		goto g
	}
	f = 11206224
	k = g
h:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = x << 1
	if l == 0 {
		goto i
	}
	base.MemoryCopy(m, f, k, l)
i:
	Fn59311(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = c
	*I(p.Add(a, u(l0))) = f
	return 1
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 7
	return 0
g:
	n = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if j == n {
		goto k
	}
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	q = m.T0[j].(func(*base.Module, i, i) i)(m, o, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
l:
	if e == 0 {
		goto j
	}
	w = *I(p.Add(a, u(l0)))
	f = e
	k = w
	goto h
k:
	s = Fn9055(m, d)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		e = s
		goto l
	}
a:
	return 0
}
func Fn59341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, k, b, l, d, n, o, c, q, r, s, t, g, w, x, y i
	var z, A, B, C, e i
	var D j
	f = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if f < l {
		e = f
		goto b
	}
	d = Fn60392(m, 64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	o = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))) = h(o)
	*I(p.Add(a, u(d))) = 11515044
	c = Fn60348(m, d, l1, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	t = *I(p.Add(a, u(l2)))
	if 0 < t {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	g = l0 + 4
	w = Fn60636(m, g, b+8, 0, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w < 0 {
		goto f
	}
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	m.T0[z].(func(*base.Module, i))(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = 0
b:
	m.G0 = b + 16
	return e
c:
	*I(p.Add(a, u(l2))) = 7
	e = f
	goto b
a:
	return 0
d:
	r = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn60393(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
f:
	*I(p.Add(a, v(u(b))+4)) = c
	*I(p.Add(a, v(u(b))+12)) = c
	Fn60640(m, g, b+4, 24427, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, u(l2)))
	e = base.B2i32(C < 1)
	goto b
}
func Fn59360(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, h, k, d, l, n, o, e, c, q, r, s, g, t, w, x i
	var y, z, A, C, D, E, F, G i
	var H, J j
	_, _, _, _ = l, w, z, F
	f = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < h {
		goto b
	}
	if l0 == 0 {
		goto c
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if k != 0 {
		goto d
	}
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d == 0 {
		goto e
	}
	l = Fn59114(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn60393(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
e:
	*I(p.Add(a, u(l1))) = 0
	return
f:
	*I(p.Add(a, u(l1))) = c
	return
g:
	*I(p.Add(a, u(l2))) = 7
	*I(p.Add(a, u(l1))) = 0
	return
b:
	return
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if e != 0 {
		goto h
	}
	c = Fn60392(m, 56)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	r = Fn9478(m, l0)
	a = m.M
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(s)
	*I(p.Add(a, v(u(c))+4)) = 40
	*I(p.Add(a, u(c))) = c + 9
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = g
	t = *I(p.Add(a, u(c)))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(g)
	w = Fn59301(m, c, l0, r, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto i
	}
	goto f
a:
	return
h:
	E = Fn9478(m, l0)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4))) = 0
	F = Fn59301(m, e, l0, E, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
j:
	C = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn60393(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
i:
	y = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	z = Fn59114(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto j
	goto a
}
func Fn59452(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, l, n, c, o, q, r, d, f, g, e, h, s, t, w i
	var j, x, y, z, A, B, C, D, E, F, G, H i
	_, _, _ = o, y, A
	b = m.G0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn60451(m, k, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == 0 {
		goto c
	}
	o = Fn59114(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn60393(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	if d == 0 {
		goto d
	}
	f = d + -4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		goto e
	}
	e = g * 28
f:
	h = d + e
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h+-16)), 0, 4)))
	if s == 0 {
		goto g
	}
	Fn59466(m, h+-28)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto h
	}
g:
	j = e + -28
	if j != 0 {
		e = j
		goto f
	}
e:
	Fn60395(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	y = Fn59446(m, l0+268)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn59458(m, l0+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+12))
	Fn60054(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto i
	}
	F = *I(p.Add(a, v(u(l0))+8))
	Fn60054(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto j
	}
	return l0
b:
	m.ExcPending = 0
	m.G0 = b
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
h:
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
i:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn59669(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, O, P, Q, R, S, T, U, j, V, y, b, W, z, X i
	var l, Y, Z, aa, ab, ac, n, ad, ae, c, o, q, A, B, C, D i
	var E, r, s, t, F, G, J, d, k, K, w, x, L, N, af, h i
	var e i
	f = -1
	if l1&-1024 == 55296 {
		y = 1
		goto g
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if 65535 < u(l1) {
		goto h
	}
	P = *I(p.Add(a, u(g)))
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(P+i(u(l1)>>5)&134217726)), 0, 2))))
	j = l1&63 + Q
d:
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(O+j<<1)), 0, 2))))
	y = V
g:
	b = y & 65535
	if b == 1 {
		e = f
		goto a
	}
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 2))))
	if u(W) <= u(b) {
		goto i
	}
	if b != 2 {
		goto j
	}
	if 20 < u(l2+-4449) {
		e = f
		goto a
	}
	return (l1*21+l2)*28 + -2639516
a:
	return e
h:
	if 1114111 < u(l1) {
		goto k
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if l1 < R {
		goto l
	}
	S = *I(p.Add(a, v(u(g))+12))
	j = S + -2
	goto d
k:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	j = U + -1
	goto d
l:
	T = Fn60021(m, g, l1)
	a = m.M
	j = T
	goto d
c:
	if 1114111 < u(l2) {
		e = f
		goto a
	}
	if 13311 < l2 {
		goto m
	}
	o = l2 << 1 & 65534
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	if u(o) <= u(q) {
		s = c
		t = q
		goto n
	}
	A = c
	B = q
o:
	C = 1
	D = A + B&C<<(uint(C)%32)
	E = D + 4
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 2))))
	if u(r) < u(o) {
		A = E
		B = r
		goto o
	}
	s = E
	t = r
n:
	if o != t&32766 {
		h = -1
		goto b
	}
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 2, 2))))
	if t&1 == 0 {
		h = F
		goto b
	}
	L = s
	N = F << 16
p:
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 2))))
	h = N | af
b:
	e = h >> 1
	goto a
i:
	if 64511 < u(b) {
		e = f
		goto a
	}
	Z = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 2))))
	if u(b) < u(Z&65535) {
		e = f
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	ab = i(*H(p.Add(a, v(u(l0))+26)))
	ac = i(*H(p.Add(a, v(u(l0))+22)))
	n = aa + (b-ab+ac)&-2
	ad = i(*H(p.Add(a, v(u(l0))+30)))
	if u(ad) <= u(b) {
		c = n
		goto c
	}
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	c = n + ae&31<<1 + 2
	goto c
j:
	z = i(*H(p.Add(a, v(u(l0))+10)))
	if b != z {
		goto q
	}
	if 26 < u(l2+-4520) {
		e = f
		goto a
	}
	return l1 + l2 + -4519
q:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	l = X + b&65534
	if u(b) <= u(z) {
		c = l
		goto c
	}
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	c = l + Y&31<<1 + 2
	goto c
m:
	G = l2 << 6 & 65472
	J = (i(u(l2)>>9) + 13312) & 65534
	d = c
e:
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	if u(J) <= u(k) {
		goto r
	}
	K = 1
	d = d + k&K<<(uint(K)%32) + 4
	goto e
f:
	if G != x&65472 {
		h = w
		goto b
	}
	L = d
	N = x << 16 & 4128768
	goto p
r:
	w = -1
	if J != k&32766 {
		h = w
		goto b
	}
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 2))))
	if u(G) <= u(x) {
		goto f
	}
	if base.I32_extend16_s(k) < 0 {
		h = w
		goto b
	}
	d = d + 6
	goto e
	goto f
}
func Fn60184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, k, l, n, o, q, r, s, t, w i
	var x, y j
	_, _ = r, t
	c = m.G0
	b = c - 112
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if 0 < d {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if e|f == 0 {
		goto e
	}
	*I(p.Add(a, u(l5))) = 30
b:
	m.G0 = b + 112
	return l0
e:
	g = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 2))) = h(g)
	*I(p.Add(a, v(u(b))+48)) = 11515044
	*J(p.Add(a, v(u(b))+40)) = 0
	*I(p.Add(a, v(u(b))+36)) = l4
	*I(p.Add(a, v(u(b))+32)) = l2
	*I(p.Add(a, v(u(b))+28)) = l1
	*I(p.Add(a, v(u(b))+24)) = 0
	*I(p.Add(a, v(u(b))+20)) = 24837
	x = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = x
	Fn60313(m, l0, b+28, l4, b+48, l3, b+8, 0, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = *I(p.Add(a, u(l5)))
	if 0 < l {
		goto a
	}
	n = *I(p.Add(a, v(u(b))+40))
	if n == 0 {
		goto f
	}
	*I(p.Add(a, u(l5))) = 65538
a:
	t = Fn60353(m, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	goto b
c:
	q = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	r = Fn60353(m, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
d:
	return 0
f:
	Fn60186(m, l0, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn60465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, d, F, G, s, J, K, l, h, t, o, w, L, N, b, f i
	var x, q, O, y, P, Q, R, z, S, r, T, e, g, c, U, A i
	var V, n, B, W, X, Y, C, j, k, D i
	_ = F
	E = m.G0
	d = E - 128
	m.G0 = d
	base.MemoryFill(m, d+16, i(0), i(112))
	F = Fn60466(m, l0, l1, d+16, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	if l3 == 0 {
		c = 0
		goto c
	}
	s = 0
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if s < J {
		c = s
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	l = K + 20
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	t = d + 12
	if h&-268435456 != 1610612736 {
		goto e
	}
	o = h & 268435455
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	if w <= o {
		goto f
	}
	L = *I(p.Add(a, v(u(l))+24))
	b = L + o<<1
g:
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	if f&64512 == 56320 {
		goto h
	}
	if f == 0 {
		y = b
		goto i
	}
	x = b
j:
	q = x + 2
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	if O != 0 {
		x = q
		goto j
	}
	y = q
i:
	e = b
	g = (y - b) >> 1
a:
	if t == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = g
k:
	if e != 0 {
		c = e
		goto c
	}
	*I(p.Add(a, u(l3))) = 17
	c = 0
c:
	Fn60451(m, d+16, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	A = 0
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if A < V {
		D = A
		goto l
	}
	n = 3
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if B == n {
		goto m
	}
	j = B
	k = c
b:
	if l2 == 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = j
n:
	D = k
l:
	m.G0 = d + 128
	return D
d:
	return 0
e:
	z = 0
	if 268435455 < u(h) {
		e = z
		g = z
		goto a
	}
	if h != 0 {
		goto o
	}
	r = 11533088
p:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	e = r + 4
	g = T
	goto a
f:
	N = *I(p.Add(a, v(u(l))+8))
	b = N + (o-w)<<1
	goto g
h:
	if !(57326 < u(f)) {
		e = b + 2
		g = f & 1023
		goto a
	}
	if !(57342 < u(f)) {
		P = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 2))))
		e = b + 4
		g = f<<16 | P + 537985024
		goto a
	}
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 2))))
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 2))))
	e = b + 6
	g = Q<<16 | R
	goto a
o:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	r = S + h<<2
	goto p
m:
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	if W != 8709 {
		j = n
		k = c
		goto b
	}
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))))
	if X != 8709 {
		j = n
		k = c
		goto b
	}
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))))
	if Y != 8709 {
		j = n
		k = c
		goto b
	}
	*I(p.Add(a, u(l3))) = 2
	C = 0
	j = C
	k = C
	goto b
}
func Fn60505(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, l, h, n, o, q, r, j, s, t, d, k, w i
	var x, y, z, A, B, c i
	b = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = e & 268435455
	if f == b {
		c = b
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+4))
	if 268435455 < u(e) {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = l + e<<2
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if n != 3 {
		c = b
		goto a
	}
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 2))))
	if o != 8709 {
		c = b
		goto a
	}
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 6, 2))))
	if q != 8709 {
		c = b
		goto a
	}
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 2))))
	return base.B2i32(r == 8709)
a:
	return c
b:
	if e&-268435456 != 1610612736 {
		c = b
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	if j <= f {
		goto c
	}
	s = *I(p.Add(a, v(u(g))+24))
	d = s + f<<1
d:
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	if k == 56323 {
		goto e
	}
	if k != 8709 {
		c = b
		goto a
	}
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 2))))
	if w != 8709 {
		c = b
		goto a
	}
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))))
	if x != 8709 {
		c = b
		goto a
	}
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 2))))
	return base.B2i32(y == 0)
c:
	t = *I(p.Add(a, v(u(g))+8))
	d = t + (f-j)<<1
	goto d
e:
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 2))))
	if z != 8709 {
		c = b
		goto a
	}
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))))
	if A != 8709 {
		c = b
		goto a
	}
	B = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 2))))
	c = base.B2i32(B == 8709)
	goto a
}
func Fn60660(m *base.Module, l0 int32, l1 int32, l2 int64) int64 {
	a := m.M
	var V, b, c, d, y, k, z, l, A, e, n, o, C, D, q, f i
	var g, E, r, s, F, G i
	var W, X, Y, Z, aa, ab, H, ac, I, K, L, t, N, ad, O, P j
	var w, ae, x, Q, af, R, h, S, T j
	V = m.G0
	b = V - 32
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	if u(l1) < 32 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = l2 + 7046029288634856825
	*J(p.Add(a, v(u(b))+8)) = l2 + -4417276706812531889
	*J(p.Add(a, u(b))) = l2 + 6983438078262162902
	c = l0
	d = 0
b:
	y = b + d<<3
	W = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, u(y))) = base.I64_rotl(W*-4417276706812531889+X, j(31)) * -7046029288634856825
	k = c + 8
	z = d + 1
	if z != 4 {
		c = k
		d = z
		goto b
	}
	if u(k) < u(l0+l1+-31) {
		c = k
		d = 0
		goto b
	}
	Y = *J(p.Add(a, v(u(b))+8))
	Z = *J(p.Add(a, u(b)))
	aa = *J(p.Add(a, v(u(b))+16))
	ab = *J(p.Add(a, v(u(b))+24))
	H = base.I64_rotl(Y, j(7)) + base.I64_rotl(Z, j(1)) + base.I64_rotl(aa, j(12)) + base.I64_rotl(ab, j(18))
	l = 0
d:
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8)))
	I = -7046029288634856825
	K = (base.I64_rotl(ac*-4417276706812531889, j(31))*I^H)*I + -8796714831421723037
	A = l + 8
	if A != 32 {
		H = K
		l = A
		goto d
	}
	e = c + 8
	L = K
e:
	t = L + base.I64_extend_i32_u(l1)
	if e == 0 {
		h = t
		goto c
	}
	n = l1 & 31
	if 8 <= u(n) {
		goto f
	}
	w = t
	f = n
	g = e
g:
	if 4 <= u(f) {
		goto h
	}
	x = w
	E = g
	r = f
i:
	if r == 0 {
		h = x
		goto c
	}
	Q = x
	s = E
	F = r
j:
	af = j(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	R = base.I64_rotl(af*2870177450012600261^Q, j(11)) * -7046029288634856825
	G = F + -1
	if G != 0 {
		Q = R
		s = s + 1
		F = G
		goto j
	}
	h = R
c:
	S = (j(v(h)>>33) ^ h) * -4417276706812531889
	T = (j(v(S)>>29) ^ S) * 1609587929392839161
	m.G0 = b + 32
	return j(v(T)>>32) ^ T
a:
	e = l0
	L = l2 + 2870177450012600261
	goto e
f:
	N = t
	o = e
	C = n
k:
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	O = -7046029288634856825
	P = base.I64_rotl(base.I64_rotl(ad*-4417276706812531889, j(31))*O^N, j(27))*O + -8796714831421723037
	D = o + 8
	q = C + -8
	if 7 < u(q) {
		N = P
		o = D
		C = q
		goto k
	}
	w = P
	f = q
	g = D
	goto g
h:
	ae = j(*U(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))))
	x = base.I64_rotl(ae*-7046029288634856825^w, j(23))*-4417276706812531889 + 1609587929392839161
	E = g + 4
	r = f + -4
	goto i
}
func Fn61100(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, w, g, j, x, y, d, z, k, A, l, C, f, n, o i
	var D, E, e, q, r, s, F, G i
	t = m.G0
	c = t - 32
	m.G0 = c
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(w)
	g = i(*H(p.Add(a, v(u(l1))+18)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(g)
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 21, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(j)
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 22, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(x)
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))) = b(y)
	d = 8
	z = i(u(g) >> (uint(d) % 32))
	*B(p.Add(a, v(u(c))+4)) = b(z)
	k = i(*H(p.Add(a, v(u(l1))+14)))
	A = k<<(uint(d)%32) | i(u(k)>>(uint(d)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 2))) = h(A)
	l = i(*H(p.Add(a, v(u(l1))+16)))
	C = l<<(uint(d)%32) | i(u(l)>>(uint(d)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 2))) = h(C)
	f = *I(p.Add(a, v(u(l1))+4))
	n = 24
	o = 65280
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 4))) = f<<(uint(n)%32) | f&o<<(uint(d)%32) | (i(u(f)>>(uint(d)%32))&o | i(u(f)>>(uint(n)%32)))
	if j == 0 {
		E = i(*H(p.Add(a, v(u(l1))+12)))
		e = E
	} else {
		D = *I(p.Add(a, v(u(l1))+8))
		e = D
	}
	q = 24
	r = 65280
	s = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 4))) = e<<(uint(q)%32) | e&r<<(uint(s)%32) | (i(u(e)>>(uint(s)%32))&r | i(u(e)>>(uint(q)%32)))
	F = Fn52246(m, l0, c, 18, 4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		return 0
	}
	m.G0 = c + 32
	return base.B2i32(F != 0)
}
func Fn61117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var au, av, aw, G, bt, r, ax, ay, az, aA, aB, n, J, aC, s, bu i
	var aD, bv, K, bw, t, aE, aF, aG, aH, bx, aI, aJ, w, aK, L, aL i
	var aM, N, by, x, y, bz, o, bA, bB, bC, bD, bE, aN, aO, O, P i
	var aP, aQ, Q, aR, aS, R, z, A, bF, bG, bH, aT, aU, S, c, U i
	var e, aV, V, aW, W, aX, X, aY, Y, aZ, a0, Z, a1, a2, aa, a3 i
	var ab, a4, a5, ac, f, g, ad, a6, a7, a8, ae, bI, C, D, bJ, q i
	var bK, bL, bM, bN, bO, a9, ba, af, ag, bb, bc, ah, bd, be, ai, E i
	var F, bP, bQ, bR, bf, bg, aj, d, ak, h, bh, al, bi, am, bj, an i
	var bk, ao, bl, bm, ap, bn, bo, aq, bp, ar, bq, br, as, k, l, at i
	var bs i
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if au == 0 {
		goto e
	}
	av = *I(p.Add(a, u(l1)))
	aw = au + -1
	n = aw
	J = av
	aC = av & (i(1) << (uint(aw) % 32))
f:
	*I(p.Add(a, v(u(l1))+4)) = n
	if aC == 0 {
		goto g
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if u(n) < u(s) {
		goto h
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(s<<2)), 11538256, 4)))
	aD = n - s
	w = bu & i(u(J)>>(uint(aD)%32))
	aK = aD
i:
	*I(p.Add(a, v(u(l1))+4)) = aK
	L = l2 + w
	if u(L) <= u(l3) {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
	return
e:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(G) < u(bt) {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
	aA = 0
l:
	*I(p.Add(a, u(l1))) = aA
	aB = *I(p.Add(a, u(l1)))
	n = 31
	J = aB
	aC = aB & -2147483648
	goto f
k:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, v(u(l1))+8)) = G + 4
	ax = 24
	ay = 65280
	az = 8
	aA = r<<(uint(ax)%32) | r&ay<<(uint(az)%32) | (i(u(r)>>(uint(az)%32))&ay | i(u(r)>>(uint(ax)%32)))
	goto l
c:
	return
g:
	a7 = -1
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 4, 4)))
	bI = *I(p.Add(a, v(u(l1))+4))
	C = l2
	D = bI
m:
	if u(D) < u(ae) {
		goto n
	}
	bJ = *I(p.Add(a, u(l1)))
	af = D
	ag = bJ
o:
	bb = *I(p.Add(a, u(a8)))
	bc = af - ae
	ah = i(*H(p.Add(a, base.MemoryEA(m, v(u(bb+i(u(ag)>>(uint(bc)%32))&i(j(a7<<(uint(ae)%32))^j(a7))<<1)), 0, 2))))
	bd = base.I32_extend16_s(ah)
	if -1 < bd {
		goto p
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(bd)
	at = af - i(u(ah)>>8)&31
q:
	bs = C + 1
	if bs != l3 {
		C = bs
		D = at
		goto m
	}
	*I(p.Add(a, v(u(l1))+4)) = at
r:
	goto c
h:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2)), 11538256, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(K) < u(bw) {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
	aH = 0
t:
	*I(p.Add(a, u(l1))) = aH
	bx = *I(p.Add(a, u(l1)))
	aI = s - n
	aJ = 32 - aI
	w = i(j(i(u(bx)>>(uint(aJ)%32))) | j(bv&J<<(uint(aI)%32)))
	aK = aJ
	goto i
s:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	*I(p.Add(a, v(u(l1))+8)) = K + 4
	aE = 24
	aF = 65280
	aG = 8
	aH = t<<(uint(aE)%32) | t&aF<<(uint(aG)%32) | (i(u(t)>>(uint(aG)%32))&aF | i(u(t)>>(uint(aE)%32)))
	goto t
j:
	if w == 0 {
		goto u
	}
	base.MemoryFill(m, l2, i(32), w)
u:
	if L == l3 {
		goto c
	}
	aL = -1
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	by = *I(p.Add(a, v(u(l1))+4))
	x = L
	y = by
v:
	if u(y) < u(N) {
		goto w
	}
	bz = *I(p.Add(a, u(l1)))
	O = y
	P = bz
x:
	aP = *I(p.Add(a, u(aM)))
	aQ = O - N
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(aP+i(u(P)>>(uint(aQ)%32))&i(j(aL<<(uint(N)%32))^j(aL))<<1)), 0, 2))))
	aR = base.I32_extend16_s(Q)
	if -1 < aR {
		goto y
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(aR)
	ad = O - i(u(Q)>>8)&31
z:
	a6 = x + 1
	if a6 != l3 {
		x = a6
		y = ad
		goto v
	}
	*I(p.Add(a, v(u(l1))+4)) = ad
A:
	return
w:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if !(u(o) <= u(bA+1)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
		goto A
	}
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 1))))
	bD = i(*B(p.Add(a, v(u(o))+1)))
	*I(p.Add(a, v(u(l1))+8)) = o + 3
	bE = *I(p.Add(a, u(l1)))
	aN = 24
	aO = bC | bE<<(uint(aN)%32) | bD<<8 | bB<<16
	*I(p.Add(a, u(l1))) = aO
	O = y + aN
	P = aO
	goto x
y:
	aS = aP + Q<<1
	R = P
	z = aQ
B:
	if u(z) <= 7 {
		goto C
	}
	S = R
	c = z
D:
	U = c + -8
	e = i(u(S) >> (uint(U) % 32))
	aV = aS + i(u(e)>>6)&2
	V = i(*T(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 2))))
	if -1 < V {
		goto E
	}
	f = V
	g = c + -1
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(f)
	ad = g
	goto z
F:
	f = ac
	g = U
	goto a
C:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 1, 1))))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 2, 1))))
	*I(p.Add(a, v(u(l1))+8)) = A + 3
	aT = 24
	aU = bG<<8 | (bH | R<<(uint(aT)%32)) | bF<<16
	*I(p.Add(a, u(l1))) = aU
	S = aU
	c = z | aT
	goto D
E:
	aW = aV + V<<1 + i(u(e)>>5)&2
	W = i(*T(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 2))))
	if !(-1 < W) {
		f = W
		g = c + -2
		goto a
	}
	aX = aW + W<<1 + i(u(e)>>4)&2
	X = i(*T(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 2))))
	if !(-1 < X) {
		f = X
		g = c + -3
		goto a
	}
	aY = aX + X<<1 + i(u(e)>>3)&2
	Y = i(*T(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 2))))
	if !(-1 < Y) {
		f = Y
		g = c + -4
		goto a
	}
	aZ = 2
	a0 = aY + Y<<1 + i(u(e)>>(uint(aZ)%32))&aZ
	Z = i(*T(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 2))))
	if !(-1 < Z) {
		f = Z
		g = c + -5
		goto a
	}
	a1 = 1
	a2 = a0 + Z<<(uint(a1)%32) + i(u(e)>>(uint(a1)%32))&2
	aa = i(*T(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 2))))
	if !(-1 < aa) {
		f = aa
		g = c + -6
		goto a
	}
	a3 = a2 + aa<<1 + e&2
	ab = i(*T(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 2))))
	if !(-1 < ab) {
		f = ab
		g = c + -7
		goto a
	}
	a4 = 1
	a5 = a3 + ab<<(uint(a4)%32) + e<<(uint(a4)%32)&2
	ac = i(*T(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 2))))
	if ac < 0 {
		goto F
	}
	aS = a5 + ac<<1
	R = S
	z = U
	goto B
n:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if !(u(q) <= u(bK+1)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
		goto r
	}
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 1))))
	bN = i(*B(p.Add(a, v(u(q))+1)))
	*I(p.Add(a, v(u(l1))+8)) = q + 3
	bO = *I(p.Add(a, u(l1)))
	a9 = 24
	ba = bM | bO<<(uint(a9)%32) | bN<<8 | bL<<16
	*I(p.Add(a, u(l1))) = ba
	af = D + a9
	ag = ba
	goto o
p:
	be = bb + ah<<1
	ai = ag
	E = bc
G:
	if u(E) <= 7 {
		goto H
	}
	aj = ai
	d = E
I:
	ak = d + -8
	h = i(u(aj) >> (uint(ak) % 32))
	bh = be + i(u(h)>>6)&2
	al = i(*T(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 2))))
	if -1 < al {
		goto J
	}
	k = al
	l = d + -1
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(k)
	at = l
	goto q
d:
	k = as
	l = ak
	goto b
H:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 1, 1))))
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 2, 1))))
	*I(p.Add(a, v(u(l1))+8)) = F + 3
	bf = 24
	bg = bQ<<8 | (bR | ai<<(uint(bf)%32)) | bP<<16
	*I(p.Add(a, u(l1))) = bg
	aj = bg
	d = E | bf
	goto I
J:
	bi = bh + al<<1 + i(u(h)>>5)&2
	am = i(*T(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 2))))
	if !(-1 < am) {
		k = am
		l = d + -2
		goto b
	}
	bj = bi + am<<1 + i(u(h)>>4)&2
	an = i(*T(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 2))))
	if !(-1 < an) {
		k = an
		l = d + -3
		goto b
	}
	bk = bj + an<<1 + i(u(h)>>3)&2
	ao = i(*T(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 2))))
	if !(-1 < ao) {
		k = ao
		l = d + -4
		goto b
	}
	bl = 2
	bm = bk + ao<<1 + i(u(h)>>(uint(bl)%32))&bl
	ap = i(*T(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 2))))
	if !(-1 < ap) {
		k = ap
		l = d + -5
		goto b
	}
	bn = 1
	bo = bm + ap<<(uint(bn)%32) + i(u(h)>>(uint(bn)%32))&2
	aq = i(*T(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 2))))
	if !(-1 < aq) {
		k = aq
		l = d + -6
		goto b
	}
	bp = bo + aq<<1 + h&2
	ar = i(*T(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 2))))
	if !(-1 < ar) {
		k = ar
		l = d + -7
		goto b
	}
	bq = 1
	br = bp + ar<<(uint(bq)%32) + h<<(uint(bq)%32)&2
	as = i(*T(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 2))))
	if as < 0 {
		goto d
	}
	be = br + as<<1
	ai = aj
	E = ak
	goto G
	goto d
}
func Fn61194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, c, s, t, d, w, x, e, y, z, A, C, g, k, D, l i
	var E, F, G, K, L, N, O, P, Q, n, o i
	var q, f j
	r = m.G0
	c = r - 48
	m.G0 = c
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	if q == -1 {
		d = 0
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 300, 4)))
	d = t
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	Fn61157(m, l0, w+2, q)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l1, d, e, e, e, l2, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+164))
	g = d + 2
	k = z + g
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 1, 1))) = b(k)
	D = *I(p.Add(a, v(u(l0))+164))
	if d != 0 {
		goto c
	}
	l = 0
d:
	E = i(u(k+l) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(E)
	F = *I(p.Add(a, v(u(l0))+164))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	m.T0[G].(func(*base.Module, i, i, i))(m, l1, g+F, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 257
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 563, 2))) = h(L)
	f = Fn61136(m, l0, l1, 3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*J(p.Add(a, u(l3))) = f
	if f != -1 {
		goto e
	}
	o = -1
f:
	m.G0 = c + 48
	return o
a:
	return 0
c:
	l = 32768
	goto d
e:
	O = *I(p.Add(a, v(u(l0))+164))
	P = Fn61134(m, l0, l1, f, 3, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto g
	}
	n = 0
h:
	o = n
	goto f
g:
	n = -1
	goto h
}
func Fn61606(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, r, g, d, s, h, t, k, l, w, x, y, n, z, A i
	var c, o, q i
	var e, B, C, D j
	b = 0
	f = 1
	base.AtomicStore32_8(m, l0, i(4), f)
	base.AtomicStore32_8(m, l0, i(5), f)
	r = 16384
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(r))
	g = 128
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(g))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(144), 4))), u(g))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(76), 4))), u(b))
	d = b
	for {
		s = 0
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0+148+d, i(0), 4))), u(s))
		h = d + 4
		if h != 512 {
			d = h
			continue
		}
		break
		break
	}
	if l1 != 0 {
		if l1 < 1 {
			z = 0
			base.AtomicStore32_8(m, l0, i(5), z)
		} else {
			k = i(u(l1) >> 7)
			l = l1 & 127
			if l != 0 {
				w = k + 1
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(w))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(144), 4))), u(l))
			} else {
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(k))
			}
			x = 0
			base.AtomicStore32_8(m, l0, i(5), x)
			y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4)))))
			if u(y) < 129 {
			} else {
				n = 128
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(n))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(144), 4))), u(n))
			}
		}
	} else {
		t = 0
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(t))
	}
	A = m.G0
	c = A - 32
	o = c + 16
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = e
	q = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = e
	B = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+664)), 0, 8))) = B
	C = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+672)), 0, 8))) = C
	D = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+680)), 0, 8))) = D
	return 0
}
func Fn61773(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, r, g, d, s, h, t, k, l, w, x, y, n, z, A i
	var c, o, q i
	var e, B, C, D j
	b = 0
	f = 1
	base.AtomicStore32_8(m, l0, i(4), f)
	base.AtomicStore32_8(m, l0, i(5), f)
	r = 16384
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(r))
	g = 128
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(g))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(144), 4))), u(g))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(76), 4))), u(b))
	d = b
	for {
		s = 0
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0+148+d, i(0), 4))), u(s))
		h = d + 4
		if h != 512 {
			d = h
			continue
		}
		break
		break
	}
	if l1 != 0 {
		if l1 < 1 {
			z = 0
			base.AtomicStore32_8(m, l0, i(5), z)
		} else {
			k = i(u(l1) >> 7)
			l = l1 & 127
			if l != 0 {
				w = k + 1
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(w))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(144), 4))), u(l))
			} else {
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(k))
			}
			x = 0
			base.AtomicStore32_8(m, l0, i(5), x)
			y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4)))))
			if u(y) < 129 {
			} else {
				n = 128
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(n))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(144), 4))), u(n))
			}
		}
	} else {
		t = 0
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(t))
	}
	A = m.G0
	c = A - 32
	o = c + 16
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = e
	q = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = e
	B = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+664)), 0, 8))) = B
	C = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+672)), 0, 8))) = C
	D = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+680)), 0, 8))) = D
	return 0
}
func Fn62062(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, s, g, d, t, h, w, l, n, x, y, z, o, A, B i
	var c, q, r i
	var e, C, D, E j
	b = 0
	f = 1
	base.AtomicStore32_8(m, l0, i(4), f)
	base.AtomicStore32_8(m, l0, i(5), f)
	s = 1048576
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(s))
	g = 1024
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(g))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(144), 4))), u(g))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(76), 4))), u(b))
	d = b
	for {
		t = 0
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0+148+d, i(0), 4))), u(t))
		h = d + 4
		if h != 4096 {
			d = h
			continue
		}
		break
		break
	}
	if l1 != 0 {
		if l1 < 1 {
			A = 0
			base.AtomicStore32_8(m, l0, i(5), A)
		} else {
			l = i(u(l1) >> 10)
			n = l1 & 1023
			if n != 0 {
				x = l + 1
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(x))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(144), 4))), u(n))
			} else {
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(l))
			}
			y = 0
			base.AtomicStore32_8(m, l0, i(5), y)
			z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4)))))
			if u(z) < 1025 {
			} else {
				o = 1024
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(o))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(144), 4))), u(o))
			}
		}
	} else {
		w = 0
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(w))
	}
	B = m.G0
	c = B - 32
	q = c + 16
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = e
	r = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = e
	C = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[16]))), 0, 8))) = C
	D = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[17]))), 0, 8))) = D
	E = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[18]))), 0, 8))) = E
	return 0
}
func Fn62068(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, s, g, d, t, h, w, l, n, x, y, z, o, A, B i
	var c, q, r i
	var e, C, D, E j
	b = 0
	f = 1
	base.AtomicStore32_8(m, l0, i(4), f)
	base.AtomicStore32_8(m, l0, i(5), f)
	s = 1048576
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(s))
	g = 1024
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(g))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(144), 4))), u(g))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(76), 4))), u(b))
	d = b
	for {
		t = 0
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0+148+d, i(0), 4))), u(t))
		h = d + 4
		if h != 4096 {
			d = h
			continue
		}
		break
		break
	}
	if l1 != 0 {
		if l1 < 1 {
			A = 0
			base.AtomicStore32_8(m, l0, i(5), A)
		} else {
			l = i(u(l1) >> 10)
			n = l1 & 1023
			if n != 0 {
				x = l + 1
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(x))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(144), 4))), u(n))
			} else {
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(l))
			}
			y = 0
			base.AtomicStore32_8(m, l0, i(5), y)
			z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4)))))
			if u(z) < 1025 {
			} else {
				o = 1024
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(o))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(144), 4))), u(o))
			}
		}
	} else {
		w = 0
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(w))
	}
	B = m.G0
	c = B - 32
	q = c + 16
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = e
	r = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = e
	C = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[16]))), 0, 8))) = C
	D = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[17]))), 0, 8))) = D
	E = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[18]))), 0, 8))) = E
	return 0
}
func Fn62098(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, q, r, s, d, t, g, w, h, l, x, y, z, A, B i
	var C, D, c, n, o i
	var e, E, F, G j
	b = 0
	f = 1
	base.AtomicStore32_8(m, l0, i(4), f)
	base.AtomicStore32_8(m, l0, i(5), f)
	q = 131072
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(q))
	r = 1024
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(r))
	s = 128
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(144), 4))), u(s))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(76), 4))), u(b))
	d = b
	for {
		t = 0
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0+148+d, i(0), 4))), u(t))
		g = d + 4
		if g != 4096 {
			d = g
			continue
		}
		break
		break
	}
	if l1 != 0 {
		if l1 < 1 {
			C = 0
			base.AtomicStore32_8(m, l0, i(5), C)
		} else {
			h = i(u(l1) >> 7)
			l = l1 & 127
			if l != 0 {
				x = h + 1
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(x))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(144), 4))), u(l))
			} else {
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(h))
			}
			y = 0
			base.AtomicStore32_8(m, l0, i(5), y)
			z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4)))))
			if u(z) < 1025 {
			} else {
				A = 1024
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(A))
				B = 128
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(144), 4))), u(B))
			}
		}
	} else {
		w = 0
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(w))
	}
	D = m.G0
	c = D - 32
	n = c + 16
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = e
	o = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = e
	E = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[16]))), 0, 8))) = E
	F = *J(p.Add(a, u(n)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[17]))), 0, 8))) = F
	G = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[18]))), 0, 8))) = G
	return 0
}
func Fn62116(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, q, r, s, d, t, g, w, h, l, x, y, z, A, B i
	var C, D, c, n, o i
	var e, E, F, G j
	b = 0
	f = 1
	base.AtomicStore32_8(m, l0, i(4), f)
	base.AtomicStore32_8(m, l0, i(5), f)
	q = 131072
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(q))
	r = 1024
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(r))
	s = 128
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(144), 4))), u(s))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(76), 4))), u(b))
	d = b
	for {
		t = 0
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0+148+d, i(0), 4))), u(t))
		g = d + 4
		if g != 4096 {
			d = g
			continue
		}
		break
		break
	}
	if l1 != 0 {
		if l1 < 1 {
			C = 0
			base.AtomicStore32_8(m, l0, i(5), C)
		} else {
			h = i(u(l1) >> 7)
			l = l1 & 127
			if l != 0 {
				x = h + 1
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(x))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(144), 4))), u(l))
			} else {
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(h))
			}
			y = 0
			base.AtomicStore32_8(m, l0, i(5), y)
			z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4)))))
			if u(z) < 1025 {
			} else {
				A = 1024
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(A))
				B = 128
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(144), 4))), u(B))
			}
		}
	} else {
		w = 0
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(w))
	}
	D = m.G0
	c = D - 32
	n = c + 16
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = e
	o = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = e
	E = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[16]))), 0, 8))) = E
	F = *J(p.Add(a, u(n)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[17]))), 0, 8))) = F
	G = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[18]))), 0, 8))) = G
	return 0
}
func Fn62146(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, r, g, d, s, h, t, k, l, w, x, y, n, z, A i
	var c, o, q i
	var e, B, C, D j
	b = 0
	f = 1
	base.AtomicStore32_8(m, l0, i(4), f)
	base.AtomicStore32_8(m, l0, i(5), f)
	r = 16384
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(r))
	g = 128
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(g))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(144), 4))), u(g))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(76), 4))), u(b))
	d = b
	for {
		s = 0
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0+148+d, i(0), 4))), u(s))
		h = d + 4
		if h != 512 {
			d = h
			continue
		}
		break
		break
	}
	if l1 != 0 {
		if l1 < 1 {
			z = 0
			base.AtomicStore32_8(m, l0, i(5), z)
		} else {
			k = i(u(l1) >> 7)
			l = l1 & 127
			if l != 0 {
				w = k + 1
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(w))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(144), 4))), u(l))
			} else {
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(k))
			}
			x = 0
			base.AtomicStore32_8(m, l0, i(5), x)
			y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4)))))
			if u(y) < 129 {
			} else {
				n = 128
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(n))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(144), 4))), u(n))
			}
		}
	} else {
		t = 0
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(t))
	}
	A = m.G0
	c = A - 32
	o = c + 16
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = e
	q = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = e
	B = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+664)), 0, 8))) = B
	C = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+672)), 0, 8))) = C
	D = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+680)), 0, 8))) = D
	return 0
}
func Fn62317(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, o, D, E, F, b, c, g, q, r, s, t, w, G, h, d j
	var e, i, x, y, z, A, B, H, k, l, n, C, I, K, L, N j
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 552, 8)))
	if base.B2i32(f == 0) == 0 {
		D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 576, 8)))
		E = *J(p.Add(a, v(u(l1))+568))
		F = *J(p.Add(a, v(u(l1))+560))
		b = E
		c = D
		g = F
	} else {
		o = 0
		b = -1
		c = o
		g = o
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 592, 8)))
	if q == 0 {
		h = f
		d = b
		e = c
		i = g
	} else {
		r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 616, 8)))
		if v(r) < v(c) {
			s = c
		} else {
			s = r
		}
		t = *J(p.Add(a, v(u(l1))+608))
		if v(b) < v(t) {
			w = b
		} else {
			w = t
		}
		G = *J(p.Add(a, v(u(l1))+600))
		h = q + f
		d = w
		e = s
		i = G + g
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 632, 8)))
	if x == 0 {
		k = h
		l = d
		n = e
		C = i
	} else {
		y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 656, 8)))
		if v(y) < v(e) {
			z = e
		} else {
			z = y
		}
		A = *J(p.Add(a, v(u(l1))+648))
		if v(d) < v(A) {
			B = d
		} else {
			B = A
		}
		H = *J(p.Add(a, v(u(l1))+640))
		k = x + h
		l = B
		n = z
		C = H + i
	}
	if k == 0 {
	} else {
		I = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		*J(p.Add(a, v(u(l0))+8)) = I + k
		K = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		*J(p.Add(a, v(u(l0))+16)) = K + C
		L = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		if v(L) <= v(l) {
		} else {
			*J(p.Add(a, v(u(l0))+24)) = l
		}
		N = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
		if v(n) <= v(N) {
		} else {
			*J(p.Add(a, v(u(l0))+32)) = n
		}
	}
	return
}
func Fn62747(m *base.Module, l0 int32) int32 {
	var H u
	a := m.M
	var g, K, L, h, k, t, N, O, d, P, l, Q, R, w, c, x i
	var S, n, T, V, W, X, b, y, o, Y, Z, aa, z, A, ab, ac i
	var B, ad, ae, C, af, ag, q, D, ah i
	var ai, r, s, E, F, e, G, aj, f j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	*I(p.Add(a, v(u(l0))+80)) = g
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	*I(p.Add(a, v(u(l0))+84)) = K
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if u(L) <= u(g) {
		goto a
	}
	h = g
f:
	H++
	if H&4095 == 0 {
		base.SpinRelax()
	}
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(h)>>6)&67108860, i(18574988), 4)))))
	if k == 0 {
		goto a
	}
	t = h & 255
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(72), 4)))))
	if u(N) <= u(t) {
		goto a
	}
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(68), 4)))))
	d = O + t*3904
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(464), 4)))))
	if P&3 != 2 {
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+84))
	if l == 0 {
		goto b
	}
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701404), 4)))))
	if u(Q) < u(l) {
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, 0, 18701340, 4)))
	w = R + l<<8
	c = w + -256
	if c != 0 {
		goto g
	}
b:
	x = 1
	*I(p.Add(a, v(u(l0))+84)) = x
	S = *I(p.Add(a, v(u(l0))+80))
	n = S + x
	*I(p.Add(a, v(u(l0))+80)) = n
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if !(u(T) <= u(n)) {
		h = n
		goto f
	}
a:
	D = 1
	*I(p.Add(a, v(u(l0))+84)) = D
	ah = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, v(u(l0))+80)) = ah + D
	return 137
g:
	V = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, v(u(l0))+88)) = V
	W = *I(p.Add(a, v(u(l0))+84))
	*I(p.Add(a, v(u(l0))+92)) = W + 1
	X = m.G0
	b = X - 48
	m.G0 = b
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(464), 4)))))
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 504, 8)))
	*J(p.Add(a, v(u(l0))+24)) = ai
	o = w + -232
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	if Y != 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+32)) = o
c:
	B = 128
i:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(o+B)), 0, 4)))
	*I(p.Add(a, v(u(l0))+36)) = ad
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = r
	*I(p.Add(a, v(u(b))+8)) = 11545108
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = r
	*J(p.Add(a, v(u(b))+32)) = -1
	ae = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(b))+12)) = ae
	Fn62263(m, b+8, d)
	a = m.M
	C = 134
	if y&3 != 2 {
		q = C
		goto d
	}
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(464), 4)))))
	if y != af {
		q = C
		goto d
	}
	s = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(l0))+40)) = s
	if s == 0 {
		goto e
	}
	E = *J(p.Add(a, v(u(b))+32))
	F = *J(p.Add(a, v(u(b))+40))
	if v(F) < v(E) {
		goto e
	}
	ag = *I(p.Add(a, v(u(l0))+12))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 8)))
	*J(p.Add(a, v(u(l0))+72)) = e * F
	*J(p.Add(a, v(u(l0))+56)) = e * E
	G = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(l0))+48)) = e * G
	aj = base.I64_div_u_s(G, s)
	*J(p.Add(a, v(u(l0))+64)) = e * aj
j:
	q = 0
d:
	m.G0 = b + 48
	return q
h:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	aa = Fn27273(m)
	a = m.M
	z = *I(p.Add(a, v(u(c))+156))
	if u(aa+-1) < u(Z) {
		goto k
	}
	A = o
l:
	*I(p.Add(a, v(u(l0))+32)) = A
	if z == 0 {
		goto c
	}
	ab = *I(p.Add(a, v(u(c))+164))
	ac = Fn27273(m)
	a = m.M
	if u(ac+-1) < u(ab) {
		B = 136
		goto i
	}
	goto c
k:
	A = z
	goto l
e:
	f = 0
	*J(p.Add(a, v(u(l0))+48)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = f
	goto j
}
func Fn63800(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f i
	_ = e
	c = 0
	d = m.G0
	b = d - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 556, 4))) = c
	*I(p.Add(a, v(u(l0))+476)) = c
	*I(p.Add(a, v(u(l0))+216)) = c
	base.MemoryFill(m, l0+516, i(0), i(36))
	base.MemoryFill(m, l0+652, i(0), i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 27195
	*I(p.Add(a, v(u(b))+56)) = 27196
	*I(p.Add(a, v(u(b))+52)) = 27197
	*I(p.Add(a, v(u(b))+48)) = 27198
	*I(p.Add(a, v(u(b))+44)) = 27199
	*I(p.Add(a, v(u(b))+40)) = 27200
	*I(p.Add(a, v(u(b))+36)) = 27201
	*I(p.Add(a, v(u(b))+32)) = 27202
	*I(p.Add(a, v(u(b))+28)) = 27203
	*I(p.Add(a, v(u(b))+24)) = 27204
	*I(p.Add(a, v(u(b))+20)) = 27205
	*I(p.Add(a, v(u(b))+16)) = 27206
	*I(p.Add(a, v(u(b))+12)) = 27207
	*I(p.Add(a, v(u(b))+8)) = l0 + 24
	e = Fn23816(m, l1, b+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn64130(m *base.Module, l0 int32) int32 {
	a := m.M
	var ak, c, q, D, E, e, f, F, r, al, l, G, am, H, K, L i
	var N, O, an, P, Q, s, t, ao, ap, R, g, S, aq, ar, as, at i
	var T, n, w, d, au, x, av, aw, ax, V, W, ay, az, X, aA, aB i
	var Y, Z, aC, aa, h, aD, aE, ab, y, aF, o, ac, aG, ad, ae, af i
	var ag, ah, aH, ai, aj, z, A, aI, aJ, C i
	var aK, aL j
	ak = m.G0
	c = ak - 32
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	*I(p.Add(a, v(u(l0))+56)) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = q & 16777215
	D = 24
	*I(p.Add(a, v(u(c))+16)) = i(u(q) >> (uint(D) % 32))
	*I(p.Add(a, v(u(c))+12)) = 18543032
	E = 16
	e = c + E
	f = c + 20
	F = c + 28
	r = c + D
	al = m.G0
	l = al - E
	m.G0 = l
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if 1 < u(G) {
		goto c
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	H = G
	K = am
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(H<<2+i(k[19]))), 0, 4)))
	*I(p.Add(a, v(u(l))+8)) = L
	N = Fn62382(m, L, l+12, r)
	a = m.M
	O = *I(p.Add(a, u(e)))
	if N == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = O
	an = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(f))) = an + 1
	t = N
i:
	m.G0 = l + 16
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	ap = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, v(u(l0))+56)) = ao<<24 + ap
	R = 137
	if t == 0 {
		C = R
		goto d
	}
	g = t
j:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	as = m.T0[ar].(func(*base.Module, i, i) i)(m, S, g)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto k
	}
	if as == 0 {
		goto e
	}
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4)))))
	n = 134
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18699164, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	if u(d) < u(w) {
		h = n
		goto a
	}
	au = *I(p.Add(a, k[20]))
	if u(w+au<<8) <= u(d) {
		h = n
		goto a
	}
	if d == 0 {
		h = n
		goto a
	}
	if (d-w)&255 != 0 {
		h = n
		goto a
	}
	x = d + 24
	av = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4)))
	if av != 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+24)) = x
f:
	X = 128
m:
	aK = *J(p.Add(a, v(u(g))+16))
	*J(p.Add(a, v(u(l0))+32)) = aK
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(x+X)), 0, 4)))
	*I(p.Add(a, v(u(l0))+28)) = aA
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 64, 4)))
	Y = Fn61831(m, 18574840, aB)
	a = m.M
	if Y != 0 {
		goto n
	}
	Z = 0
o:
	*B(p.Add(a, v(u(l0))+40)) = b(Z)
	if T&3 != 2 {
		h = n
		goto a
	}
	aC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4)))))
	if T == aC {
		goto p
	}
	aa = 134
q:
	h = aa
a:
	if h != 0 {
		goto e
	}
	aD = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, v(u(l0))+60)) = aD + 1
	C = 0
d:
	m.G0 = c + 32
	return C
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = 2
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = s
	t = s
	goto i
h:
	*I(p.Add(a, u(e))) = O + 1
	P = 0
	*I(p.Add(a, u(f))) = P
	Q = *I(p.Add(a, u(e)))
	if u(Q) < 2 {
		H = Q
		K = P
		goto g
	}
	goto c
r:
	C = R
	goto d
e:
	aE = *I(p.Add(a, v(u(c))+12))
	ab = c + 28
	y = c + 24
	aF = m.G0
	o = aF - 16
	m.G0 = o
	ac = *I(p.Add(a, u(e)))
	if 1 < u(ac) {
		goto b
	}
	aG = *I(p.Add(a, u(f)))
	ad = ac
	ae = aG
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = ae
	af = *I(p.Add(a, base.MemoryEA(m, v(u(aE+ad<<2)), 0, 4)))
	*I(p.Add(a, v(u(o))+8)) = af
	ag = Fn62382(m, af, o+12, y)
	a = m.M
	ah = *I(p.Add(a, u(e)))
	if ag == 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = ah
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, u(f))) = aH + 1
	A = ag
u:
	m.G0 = o + 16
	aI = *I(p.Add(a, v(u(c))+28))
	aJ = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, v(u(l0))+56)) = aI<<24 + aJ
	if A != 0 {
		g = A
		goto j
	}
	goto r
k:
	return 0
l:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 164, 4)))
	ax = Fn27273(m)
	a = m.M
	V = *I(p.Add(a, v(u(d))+156))
	if u(ax+-1) < u(aw) {
		goto v
	}
	W = x
w:
	*I(p.Add(a, v(u(l0))+24)) = W
	if V == 0 {
		goto f
	}
	ay = *I(p.Add(a, v(u(d))+164))
	az = Fn27273(m)
	a = m.M
	if u(az+-1) < u(ay) {
		X = 136
		goto m
	}
	goto f
v:
	W = V
	goto w
n:
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 504, 8)))
	*J(p.Add(a, v(u(l0))+48)) = aL
	Z = 1
	goto o
p:
	aa = 0
	goto q
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = 2
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = z
	*I(p.Add(a, u(f))) = z
	A = z
	goto u
t:
	*I(p.Add(a, u(e))) = ah + 1
	ai = 0
	*I(p.Add(a, u(f))) = ai
	aj = *I(p.Add(a, u(e)))
	if u(aj) < 2 {
		ad = aj
		ae = ai
		goto s
	}
	goto b
	goto b
}
func Fn65071(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, c, n, o, d, q, e, r, s, f, t, w, x, y i
	var z, A, g, B, h i
	var C, D j
	_ = y
	k = m.G0
	b = k - 32
	m.G0 = b
	if l0 != 0 {
		goto d
	}
	h = 0
e:
	m.G0 = b + 32
	return h
d:
	l = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if 1 < u(c+-1) {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+384)), 0, 4)))
	o = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18366152, 4)))
	if d == o {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = q
	e = Fn28599(m, d, b+28)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if e == 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	f = s
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = f
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8)))
	*J(p.Add(a, v(u(b))+16)) = C
	t = Fn65069(m, n, 8, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	g = t
h:
	h = g
	goto e
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	if x == 0 {
		goto j
	}
	m.ExcPending = 1
	goto a
b:
	f = 34
	goto g
j:
	m.G0 = b
	y = Fn9042(m, i(D))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 1
	goto h
i:
	return 0
}
func Fn65107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	a := m.M
	var k, l, c, d, g, h, f, n, o, j, q, r, s, t, w, x i
	var e i
	_ = s
	k = l9
	l = m.G0
	c = l - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l11
	*B(p.Add(a, v(u(c))+36)) = b(k)
	*I(p.Add(a, v(u(c))+28)) = l7
	*I(p.Add(a, v(u(c))+24)) = l6
	*I(p.Add(a, v(u(c))+16)) = l4
	*I(p.Add(a, v(u(c))+12)) = l3
	*I(p.Add(a, v(u(c))+8)) = l2
	d = 1
	if l12 != 0 {
		goto c
	}
	g = d
d:
	*I(p.Add(a, v(u(c))+40)) = g
	h = base.I32_wrap_i64(l8)
	*I(p.Add(a, v(u(c))+32)) = h
	*I(p.Add(a, v(u(c))+20)) = l5
	if 23 < u(l5) {
		e = d
		goto a
	}
	if 9999 < u(l2) {
		e = d
		goto a
	}
	if 12 < u(l3) {
		e = d
		goto a
	}
	if 31 < u(l4) {
		e = d
		goto a
	}
	if 59 < u(l6) {
		e = d
		goto a
	}
	if 59 < u(l7) {
		e = d
		goto a
	}
	if 999999 < u(h) {
		e = d
		goto a
	}
	f = Fn9798(m, 256)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if f == 0 {
		goto e
	}
	o = m.G1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 6328, 1))) = b(q)
	r = *I(p.Add(a, v(u(j))+1764))
	s = Fn19394(m, f, c+8, l10, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
e:
	w = Fn65102(m, l0, f, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	e = w
a:
	m.G0 = c + 48
	return e
c:
	g = 3
	goto d
b:
	return 0
}
func Fn65147(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, f, d, c, r, k, s, t, l, w, x, y, z, e, n, A i
	var o, g, B, C, D, E, F, G, H, J, h, j, K, b i
	q = m.G0
	f = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if d == 0 {
		b = f
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4)))
	if c == 0 {
		b = f
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if r == 0 {
		b = f
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	s = *I(p.Add(a, v(u(c))+12))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if k != t {
		h = k
		goto c
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l
	w = *I(p.Add(a, u(d)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 0 {
		b = l
		goto a
	}
	e = 0
	n = Fn8999(m, d, 10271448, 10271476, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 220, 4)))
	if o == 0 {
		b = e
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	if g == 0 {
		b = e
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == 0 {
		b = e
		goto a
	}
	F = Fn22756(m, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		b = 1
		goto a
	}
	J = *I(p.Add(a, v(u(c))+16))
	h = J
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = h
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = j
	*I(p.Add(a, v(u(c))+16)) = j
	K = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = K
	b = 0
a:
	return b
b:
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn65295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var h, j, g, a, k, d, l, n, o, q, r, s, e, f, c i
	*I(p.Add(b, base.MemoryEA(m, v(u(l4)), 0, 4))) = 0
	if u(l2) <= u(l1) {
		c = l1
		goto b
	}
	if l3 == 0 {
		c = l1
		goto b
	}
	h = -1
	j = l2 + h
	g = l3 + h
	a = l1
f:
	k = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 1))))
	if -1 < k {
		e = 1
		goto c
	}
	d = k & 255
	if u(j) <= u(a) {
		goto d
	}
	if d == 128 {
		goto d
	}
	if d == 255 {
		goto d
	}
	l = 2
	n = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 1, 1))))
	if n < -1 {
		e = l
		goto c
	}
	if 192 < u((n+-127)&255) {
		e = l
		goto c
	}
d:
	o = a + 2
	if u(j) <= u(o) {
		goto a
	}
	if d == 128 {
		goto a
	}
	if d == 255 {
		goto a
	}
	q = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 1, 1))))
	if 9 < u((q+-48)&255) {
		goto a
	}
	r = i(*B(p.Add(b, base.MemoryEA(m, v(u(o)), 0, 1))))
	if u((r+1)&255) < 130 {
		goto a
	}
	s = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 3, 1))))
	if u((s+-48)&255) < 10 {
		e = 4
		goto c
	}
a:
	*I(p.Add(b, u(l4))) = 1
	c = a
b:
	return c - l1
e:
	c = f
	goto b
c:
	f = a + e
	if g == 0 {
		c = f
		goto b
	}
	if u(f) < u(l2) {
		g = g + -1
		a = f
		goto f
	}
	goto e
	goto e
}
func Fn65579(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, f, N, O, d, g, l, h, n, w, x, o, q, y, r, z i
	var A, e, k, P, s, C, D, c, Q, t, E, R, F, G, J, K i
	var T, j, U i
	L = m.G0
	f = L - 16
	m.G0 = f
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if N == 0 {
		j = l1
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	d = l1
	g = l1
d:
	l = f + 12
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	n = h & 255
	if h < 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = n
	k = 1
c:
	if k == 0 {
		j = d
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(s)>>6)&1020)), 0, 4)))
	if C == 0 {
		c = s
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+s&255*12)), 0, 4)))
	*I(p.Add(a, v(u(f))+12)) = D
	c = D
f:
	if u(c) < 128 {
		F = c
		G = 1
		goto g
	}
	if u(c) < 2048 {
		t = c
		E = 2
		goto h
	}
	if 65535 < u(c) {
		j = d
		goto b
	}
	Q = c&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(Q)
	t = i(u(c)>>6) | 2048
	E = 3
h:
	R = t&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(R)
	F = i(u(t)>>6) | 192
	G = E
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(F)
	J = d + G
	K = g + k
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if T != 0 {
		d = J
		g = K
		goto d
	}
	j = J
b:
	U = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(U)
	m.G0 = f + 16
	return j - l1
e:
	if 4294967263 < u(h) {
		goto i
	}
	w = 0
	if u(h) < 4294967234 {
		e = w
		goto a
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	if x&192 != 128 {
		e = w
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = x&63 | n<<6&1984
	k = 2
	goto c
a:
	k = e
	goto c
i:
	o = 0
	if 4294967279 < u(h) {
		e = o
		goto a
	}
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 2))))
	if q&49344 != 32896 {
		e = o
		goto a
	}
	y = n << 12 & 61440
	r = y | q<<6&4032
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = r | i(u(q)>>8)&63
	if u(r) < 2048 {
		e = o
		goto a
	}
	if u(y) < 57344 {
		goto j
	}
	z = 3
k:
	if 55295 < u(r) {
		goto l
	}
	A = 3
m:
	e = A
	goto a
j:
	z = 0
	goto k
l:
	A = z
	goto m
}
func Fn65581(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, f, N, O, d, g, l, h, n, w, x, o, q, y, r, z i
	var A, e, k, P, s, C, D, c, Q, t, E, R, F, G, J, K i
	var T, j, U i
	L = m.G0
	f = L - 16
	m.G0 = f
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if N == 0 {
		j = l1
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	d = l1
	g = l1
d:
	l = f + 12
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	n = h & 255
	if h < 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = n
	k = 1
c:
	if k == 0 {
		j = d
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(s)>>6)&1020)), 0, 4)))
	if C == 0 {
		c = s
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+s&255*12)), 4, 4)))
	*I(p.Add(a, v(u(f))+12)) = D
	c = D
f:
	if u(c) < 128 {
		F = c
		G = 1
		goto g
	}
	if u(c) < 2048 {
		t = c
		E = 2
		goto h
	}
	if 65535 < u(c) {
		j = d
		goto b
	}
	Q = c&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(Q)
	t = i(u(c)>>6) | 2048
	E = 3
h:
	R = t&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(R)
	F = i(u(t)>>6) | 192
	G = E
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(F)
	J = d + G
	K = g + k
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if T != 0 {
		d = J
		g = K
		goto d
	}
	j = J
b:
	U = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(U)
	m.G0 = f + 16
	return j - l1
e:
	if 4294967263 < u(h) {
		goto i
	}
	w = 0
	if u(h) < 4294967234 {
		e = w
		goto a
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	if x&192 != 128 {
		e = w
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = x&63 | n<<6&1984
	k = 2
	goto c
a:
	k = e
	goto c
i:
	o = 0
	if 4294967279 < u(h) {
		e = o
		goto a
	}
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 2))))
	if q&49344 != 32896 {
		e = o
		goto a
	}
	y = n << 12 & 61440
	r = y | q<<6&4032
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = r | i(u(q)>>8)&63
	if u(r) < 2048 {
		e = o
		goto a
	}
	if u(y) < 57344 {
		goto j
	}
	z = 3
k:
	if 55295 < u(r) {
		goto l
	}
	A = 3
m:
	e = A
	goto a
j:
	z = 0
	goto k
l:
	A = z
	goto m
}
func Fn65752(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, o, q, e, f, b, r, g, h, k, l, c, n i
	var s, t, w, x j
	base.MemoryFill(m, l0, i(0), i(180))
	d = l1 + 24
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 4))) = o
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = s
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = t
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = w
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 4))) = q
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = l2
	e = *I(p.Add(a, u(d)))
	if 4294967292 < u(e+-6) {
		b = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))) = b
		r = *I(p.Add(a, u(l1)))
		if 14 < u(r) {
			g = 1
		} else {
			g = b
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = g
		c = b
	} else {
		f = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = f
		if 6 < u(e) {
			h = *I(p.Add(a, u(l1)))
			if 16 < u(h) {
				k = 1
			} else {
				k = 2
			}
			*I(p.Add(a, v(u(l0))+128)) = k
			if 26 < u(h) {
				l = 1
			} else {
				l = 2
			}
			c = l
		} else {
			*I(p.Add(a, v(u(l0))+128)) = 2
			c = f
		}
	}
	*I(p.Add(a, v(u(l0))+136)) = 131072
	*I(p.Add(a, v(u(l0))+84)) = c
	if l2 < 10 {
		n = 2
	} else {
		n = 1
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4))) = n
	return
}
func Fn65974(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, h, l, n, o, q, r, b, c, s, g i
	var e, t j
	d = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if base.B2i32(f == d)^base.B2i32(h == d) != 0 {
		g = d
		goto a
	}
	if f == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = m.T0[f].(func(*base.Module, i, i) i)(m, l, 95808)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	b = n
d:
	if b == 0 {
		g = d
		goto a
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 30108, 4))) = c
	*I(p.Add(a, v(u(b))+v(k[21]))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 30164, 4))) = c
	*I(p.Add(a, v(u(b))+v(k[22]))) = c
	e = 0
	*J(p.Add(a, v(u(b))+v(k[23]))) = e
	*I(p.Add(a, v(u(b))+v(k[24]))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 95804, 4))) = c
	*J(p.Add(a, v(u(b))+v(k[25]))) = e
	*J(p.Add(a, v(u(b))+v(k[26]))) = e
	*I(p.Add(a, v(u(b))+v(k[27]))) = c
	*J(p.Add(a, v(u(b))+v(k[28]))) = 1
	*I(p.Add(a, v(u(b))+v(k[29]))) = c
	*I(p.Add(a, v(u(b))+v(k[30]))) = 134217729
	t = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(b))+v(k[31]))) = t
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[32]))), 0, 4))) = s
	*I(p.Add(a, v(u(b))+v(k[33]))) = c
	*J(p.Add(a, v(u(b))+v(k[34]))) = e
	*I(p.Add(a, v(u(b))+v(k[35]))) = c
	g = b
a:
	return g
b:
	q = Fn9055(m, 95808)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = q
		goto d
	}
c:
	return 0
}
func Fn66381(m *base.Module, l0 int32) {
	b := m.M
	var a, c, k, l, n, o, d, q, r, s, t, w, x, e, y, f i
	var g, h i
	_, _ = x, y
	a = l0
b:
	c = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 1))))
	if c == 1 {
		goto c
	}
	switch c + -2 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	default:
	}
	x = base.B2i32(u(c) < 187)
	if u(c) < 187 {
		goto h
	}
	e = 12
i:
	y = base.B2i32(u(c) < 67)
	if u(c) < 67 {
		goto j
	}
	f = e
k:
	if u(c) < 187 {
		goto l
	}
	g = -753664
m:
	if u(c) < 67 {
		goto n
	}
	h = g
o:
	Fn9018(m, a, i(j(c<<(uint(f)%32))+j(h)))
	b = m.M
p:
	return
d:
	Fn66393(m, a)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
c:
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
	Fn9018(m, a, 20)
	b = m.M
	q = 4
	r = i(atomic.LoadUint32(U(p.Add(b, base.AtomicEA(m, d, i(4), 4)))))
	if r == q {
		a = d
		goto b
	}
	s = 4
	t = i(base.AtomicRmwSubU32(U(p.Add(b, base.AtomicEA(m, d, i(4), 4))), base.Ui32(s)))
	if t&-7 == 0 {
		a = d
		goto b
	}
	goto p
g:
	n = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
	m.T0[n].(func(*base.Module, i))(m, a)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
f:
	Fn66395(m, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
e:
	Fn66387(m, a)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
h:
	e = 6
	goto i
j:
	f = 3
	goto k
l:
	g = -3712
	goto m
n:
	h = -16
	goto o
}
func Fn66393(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, g, c, d, h, j i
	_ = j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
		goto a
	}
	e = 4
	f = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(e)))
	if f&-7 != 0 {
		goto a
	}
	Fn66381(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = 1
	h = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(d)))
	if h != d {
		goto c
	}
	j = Fn66377(m, c+12)
	a = m.M
	Fn9018(m, c, 36)
	a = m.M
c:
	Fn9018(m, l0, 20)
	a = m.M
	return
b:
	return
}
func Fn66540(m *base.Module, l0 int32) {
	a := m.M
	var F, d, e, f, g, G, l, J, K, n, o, c, q, r, s, L i
	var t, N, O, P, Q, w, x, y, z, R, S, A, T, U, C, D i
	var V, W, X, Y, E i
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 5816, 2))))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5820, 4)))
	e = i(j(F) | j(i(2)<<(uint(d)%32)))
	*H(p.Add(a, v(u(l0))+v(k[36]))) = h(e)
	if d < 14 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+20))
	g = 1
	*I(p.Add(a, v(u(l0))+20)) = f + g
	G = *I(p.Add(a, v(u(l0))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+G)), 0, 1))) = b(e)
	l = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = l + g
	J = *I(p.Add(a, v(u(l0))+8))
	K = i(*B(p.Add(a, v(u(l0))+v(k[37]))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l+J)), 0, 1))) = b(K)
	n = *I(p.Add(a, v(u(l0))+v(k[38])))
	o = i(base.Ui32(i(2)) >> (uint(16-n) % 32))
	*H(p.Add(a, v(u(l0))+v(k[36]))) = h(o)
	c = n + -13
	q = o
b:
	*I(p.Add(a, v(u(l0))+v(k[38]))) = c
	if c < 10 {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+20))
	s = 1
	*I(p.Add(a, v(u(l0))+20)) = r + s
	L = *I(p.Add(a, v(u(l0))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+L)), 0, 1))) = b(q)
	t = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = t + s
	N = *I(p.Add(a, v(u(l0))+8))
	O = i(*B(p.Add(a, v(u(l0))+v(k[37]))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t+N)), 0, 1))) = b(O)
	P = 0
	*H(p.Add(a, v(u(l0))+v(k[36]))) = h(P)
	Q = *I(p.Add(a, v(u(l0))+v(k[38])))
	w = Q + -9
d:
	*I(p.Add(a, v(u(l0))+v(k[38]))) = w
	x = *I(p.Add(a, v(u(l0))+v(k[38])))
	if x != 16 {
		goto e
	}
	y = *I(p.Add(a, v(u(l0))+20))
	z = 1
	*I(p.Add(a, v(u(l0))+20)) = y + z
	R = *I(p.Add(a, v(u(l0))+8))
	S = i(*B(p.Add(a, v(u(l0))+v(k[36]))))
	*B(p.Add(a, base.MemoryEA(m, v(u(y+R)), 0, 1))) = b(S)
	A = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = A + z
	T = *I(p.Add(a, v(u(l0))+8))
	U = i(*B(p.Add(a, v(u(l0))+v(k[37]))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A+T)), 0, 1))) = b(U)
	C = 0
	*H(p.Add(a, v(u(l0))+v(k[36]))) = h(C)
	E = C
f:
	*I(p.Add(a, v(u(l0))+v(k[38]))) = E
g:
	return
a:
	c = d + 3
	q = e
	goto b
c:
	w = c + 7
	goto d
e:
	if x < 8 {
		goto g
	}
	D = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = D + 1
	V = *I(p.Add(a, v(u(l0))+8))
	W = i(*B(p.Add(a, v(u(l0))+v(k[36]))))
	*B(p.Add(a, base.MemoryEA(m, v(u(D+V)), 0, 1))) = b(W)
	X = i(*B(p.Add(a, v(u(l0))+v(k[37]))))
	*H(p.Add(a, v(u(l0))+v(k[36]))) = h(X)
	Y = *I(p.Add(a, v(u(l0))+v(k[38])))
	E = Y + -8
	goto f
}
