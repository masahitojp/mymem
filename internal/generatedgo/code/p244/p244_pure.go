package p244

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p243"
	"sync/atomic"
	p "unsafe"
)

func Fn160(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, n, g, o, q, d, r, s, t, e, h, j, w, x, y, z i
	var A, B, C, D, c, E, F, G, H, k, J, l, K, b i
	_, _ = w, G
	f = 0
	n = m.G0
	g = n - 16
	m.G0 = g
	if l0 == f {
		b = f
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if o != 0 {
		b = f
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if q != 0 {
		goto h
	}
	d = 0
	if l0 == d {
		e = d
		goto b
	}
	r = *I(p.Add(a, u(l0)))
	if r != 0 {
		e = d
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	if s != 0 {
		e = d
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+96))
	e = base.B2i32(t == 0)
b:
	if e == 0 {
		goto i
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = 3
j:
	b = 1
a:
	m.G0 = g + 16
	return b
e:
	b = -1
	goto a
f:
	b = 0
	goto a
i:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if h&1 != 0 {
		goto k
	}
	j = 1
	*I(p.Add(a, v(u(l0))+72)) = h | j
	w = Fn178(m, l0, j, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 4)))
	if y <= 0 {
		goto d
	}
	goto e
g:
	if l != 3 {
		goto f
	}
	K = *I(p.Add(a, v(u(l0))+308))
	if K != 0 {
		goto f
	}
	goto j
d:
	J = *I(p.Add(a, v(u(l0))+72))
	l = J
	goto g
k:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 4)))
	if z < 1 {
		goto l
	}
	A = *I(p.Add(a, v(u(l0))+12))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 80, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	if C == -1 {
		b = -1
		goto a
	}
	goto d
c:
	return 0
l:
	if h&2 != 0 {
		goto d
	}
	c = 0
	E = *I(p.Add(a, v(u(l0))+12))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 72, 4)))
	G = m.T0[F].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l0, c, c, c, c, c, g+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+72))
	if k&2 == 0 {
		goto e
	}
	l = k
	goto g
}
func Fn552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, c, o, l, d, e, f, q, r, b, s, t, w, n, x, y i
	var z, A, B, g i
	j = 0
	if l2&1 != 0 {
		g = j
		goto b
	}
	c = Fn3730(m, l2, 531720, 3868)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		g = j
		goto b
	}
	l = i(u(l2) >> 1)
	d = l1
	e = 0
	f = c
c:
	if u(l2) <= u(e) {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	r = *I(p.Add(a, u(d)))
	b = -1560
e:
	if b == 0 {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[0]))), 0, 4)))
	if s != r {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[1]))), 0, 4)))
	if t == q {
		goto h
	}
g:
	b = b + 60
	goto e
b:
	return g
a:
	return 0
f:
	Fn3734(m, c, 531720, 3901)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = 0
	goto b
d:
	if l3 == 0 {
		goto i
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	Fn3734(m, x, 531720, 3889)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = l
	*I(p.Add(a, v(u(l0))+44)) = c
	return 1
h:
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+i(k[2]))), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))) = h(w)
	n = 2
	d = d + 8
	e = e + n
	f = f + n
	goto c
i:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Fn3734(m, z, 531720, 3893)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l
	*I(p.Add(a, v(u(l0))+36)) = c
	return 1
}
func Fn587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, b, r, s, j, t, e, f, d, w, x, y, k, l, z, A i
	var g, n, B, C, D, E, h, F, G, H, J, o, K, L, N, O i
	var P, Q, R, c, S i
	q = m.G0
	b = q - 208
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = Fn167(m, l0)
	a = m.M
	j = s & 255
	if 13 < u(j) {
		e = 0
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r+j<<2)), 716, 4)))
	e = t
c:
	f = 0
	d = Fn2607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if d == 0 {
		c = f
		goto a
	}
	if e == 0 {
		c = f
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 884, 4)))
	if x != 0 {
		goto d
	}
	k = 0
e:
	if k == 0 {
		c = f
		goto a
	}
	l = 0
	z = Fn2614(m, d, e, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z < 1 {
		c = l
		goto a
	}
	g = 0
	if l7 != 0 {
		goto f
	}
	n = g
g:
	B = Fn2615(m, d, l5, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B < 1 {
		c = g
		goto a
	}
	D = Fn2617(m, d, b+80, b+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D < 1 {
		c = g
		goto a
	}
	h = 0
	F = Fn2614(m, d, e, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F < 1 {
		c = h
		goto a
	}
	H = Fn2617(m, d, b+16, b+8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if H < 1 {
		c = h
		goto a
	}
	o = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	N = Fn571(m, l0, e, l0+1640, l3, l4, b+16, K, b+144, L, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == 0 {
		c = o
		goto a
	}
	P = *I(p.Add(a, v(u(b))+12))
	Q = Fn571(m, l0, e, b+144, 9372822, 8, b+80, P, l1, l2, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	c = Q
a:
	Fn2608(m, d)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 208
		return c
	}
b:
	return 0
d:
	y = *I(p.Add(a, v(u(l0))+116))
	k = base.B2i32(y != 40)
	goto e
f:
	n = l6
	goto g
}
func Fn608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, q, c, r, s, t, g, w, h, j, x, k, y, z, e, A i
	var C, D, E, F, l, n, G, H, J, K, L, f, N, d i
	o = l1
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 4)))
	if r < 1 {
		goto d
	}
	s = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 80, 4)))
	g = m.T0[t].(func(*base.Module, i) i)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g < 1 {
		d = g
		goto b
	}
d:
	if l3 != 0 {
		goto e
	}
	d = 0
b:
	m.G0 = c + 16
	return d
a:
	return 0
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	if h == 0 {
		goto c
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 760, 1))))
	if 3 < u((j+-1)&255) {
		goto c
	}
	k = i(256) << (uint(j) % 32)
f:
	if u(l3) <= u(k) {
		goto g
	}
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 532414, 645, 373599)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
	Fn863(m, l0, 80, 194, e, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = e
	goto b
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(o)
	C = *I(p.Add(a, v(u(l0))+12))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if D != 131071 {
		goto h
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2000, 4)))
	if E != 256 {
		l = 65279
		goto i
	}
h:
	F = *I(p.Add(a, v(u(l0))+36))
	l = F
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l3
	*I(p.Add(a, v(u(c))+8)) = l2
	*I(p.Add(a, v(u(c))+4)) = l
	n = 1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2336, 4)))
	H = *I(p.Add(a, v(u(l0))+2328))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 24, 4)))
	K = m.T0[J].(func(*base.Module, i, i, i) i)(m, G, c, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = Fn614(m, l0, n, K, 532414, 664)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if f < 1 {
		d = f
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l3
	d = f
	goto b
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2020, 4)))
	k = x
	goto f
}
func Fn671(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, l, b, n, o, g, q, h, r, s, j, t, w, x, y, z i
	var A, e, C, c, D, k, E, F, G, H, d i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2436, 4)))
	l = *I(p.Add(a, v(u(l0))+2432))
	if u(l) <= u(f) {
		goto c
	}
	b = l0 + f*44 + 1020
	if l1 == b {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 525115, 1173, 442456)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	Fn654(m, l0, 80, 317, g, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return -2
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if u(l2) <= u(h) {
		goto e
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 525115, 1179, 442456)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 0
	Fn654(m, l0, 80, 786691, j, j)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return -2
	}
a:
	return 0
e:
	w = i(*B(p.Add(a, v(u(l0))+48)))
	if w&2 == 0 {
		e = h
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	y = *I(p.Add(a, v(u(b))+16))
	Fn3737(m, x+y, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(b))+8))
	e = A
f:
	*I(p.Add(a, v(u(b))+8)) = e - l2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, v(u(b))+16)) = C + l2
	if e != l2 {
		d = 1
		goto b
	}
	c = 1
	D = *I(p.Add(a, v(u(l0))+2436))
	k = D + c
	*I(p.Add(a, v(u(l0))+2436)) = k
	E = *I(p.Add(a, v(u(l0))+2432))
	if E != k {
		d = c
		goto b
	}
	F = i(*B(p.Add(a, v(u(l0))+56)))
	if F&16 == 0 {
		d = c
		goto b
	}
	G = *I(p.Add(a, v(u(l0))+1008))
	if G != 0 {
		d = c
		goto b
	}
	Fn661(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = c
b:
	return d
}
func Fn686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, z, A, C, D, E, F, G, H, J, K, c, L, k, N i
	var O, l, d, n, P, Q, e, R, S, o, T, q, f, r, s, g i
	var U, V, W, X, h, t, w, x, j i
	y = m.G0
	b = y - 16
	m.G0 = b
	if l1 == 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2584, 4)))
	if z != 0 {
		goto b
	}
	A = Fn3770(m, l2, l1, b+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A == 0 {
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2684, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	G = m.T0[F].(func(*base.Module, i, i, i, i) i)(m, l0, l3, D, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto b
	}
f:
	Fn2571(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn2573(m, 525115, 1661, 84310)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = 0
	Fn654(m, l0, 80, 786691, c, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = c
d:
	m.G0 = b + 16
	return j
b:
	k = 0
	N = Fn3771(m, l2, 80-l1, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto g
	}
	l = b + 12
	d = 0
	if l == d {
		e = d
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if n == 0 {
		e = d
		goto e
	}
	P = *I(p.Add(a, v(u(l2))+12))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = P - Q
	e = 1
e:
	if e != 0 {
		goto h
	}
g:
	Fn2571(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2573(m, 525115, 1678, 84310)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = 0
	Fn654(m, l0, 80, 786691, o, o)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		j = k
		goto d
	}
a:
	return 0
h:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if q != 0 {
		g = q
		goto i
	}
	f = 0
	r = *I(p.Add(a, u(l2)))
	if r == f {
		h = f
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if s == 0 {
		h = f
		goto c
	}
	g = s
i:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 1))))
	if U&1 == 0 {
		goto j
	}
	V = *I(p.Add(a, v(u(l2))+16))
	W = *I(p.Add(a, v(u(l2))+8))
	t = g + V - W
k:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = w
	x = t - w
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4))) = x
	*I(p.Add(a, v(u(l3))+20)) = x
	j = 1
	goto d
c:
	t = h
	goto k
j:
	X = *I(p.Add(a, v(u(l2))+8))
	h = g + X
	goto c
}
func Fn757(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, Q, b, R, c, S, T, k, C, D, d, l, U, V, W, e i
	var X, Y, Z, aa, f, ab, ac, E, F, ad, ae, af, g, n, o, q i
	var ag, ah, G, ai, r, s, aj, ak, al, J, t, w, am, x, K, an i
	var L, N, ao, ap, aq, O, h, ar, as, at, au, av, y, z, P, aw i
	var ax, ay, j i
	A = 0
	Q = m.G0
	b = Q - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = A
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if R == 768 {
		j = A
		goto c
	}
	c = Fn314(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if c != 0 {
		goto j
	}
	k = -1
k:
	C = 0
	if C < k {
		goto l
	}
	D = C
m:
	d = 0
n:
	if D == d {
		goto o
	}
	l = 0
	if c == l {
		e = l
		goto d
	}
	if d < 0 {
		e = l
		goto d
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if U <= d {
		e = 0
		goto d
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+d<<2)), 0, 4)))
	e = W
d:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if X&132 != 0 {
		goto e
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 1))))
	if Y&8 != 0 {
		goto e
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if Z < 772 {
		d = d + 1
		goto n
	}
e:
	Fn4778(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = b + 12
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab)), 18, 2))))
	switch ac & 3 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2132, 4)))
	if E != 0 {
		goto s
	}
	F = *I(p.Add(a, v(u(l0))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 392, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = ad
	ae = *I(p.Add(a, v(u(F))+388))
	g = ae
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = g
	n = 0
	o = n
	q = n
t:
	ag = *I(p.Add(a, v(u(b))+8))
	if u(ag) <= u(o) {
		j = n
		goto c
	}
	ah = *I(p.Add(a, v(u(b))+12))
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(ah+q)), 0, 2))))
	ai = *I(p.Add(a, v(u(l0))+4))
	r = Fn495(m, ai, G)
	a = m.M
	if r != 0 {
		goto u
	}
	P = 0
v:
	if P == 0 {
		goto f
	}
	aw = Fn502(m, l0, G, 131076)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto f
	}
	j = 1
c:
	m.G0 = b + 16
	return j
a:
	return 0
j:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = T
	goto k
l:
	D = k
	goto m
o:
	Fn4778(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	j = 0
	goto c
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9370446
	g = 1
	goto b
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9370444
	g = 1
	goto b
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9370444
	g = 2
	goto b
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = E
	af = *I(p.Add(a, v(u(l0))+2128))
	g = af
	goto b
f:
	o = o + 1
	q = q + 2
	goto t
u:
	s = 0
	aj = *I(p.Add(a, v(u(l0))+12))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 116, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 40, 4)))
	J = r + al&8
	t = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 20, 4)))
	if t < s {
		z = s
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 24, 4)))
	if w < 0 {
		z = s
		goto g
	}
	if w != 0 {
		goto w
	}
	x = 1
x:
	if t == 0 {
		N = x
		goto y
	}
	K = 0
	an = Fn934(m, l0, l2, t)
	a = m.M
	if an < K {
		goto z
	}
	L = x
A:
	N = L
y:
	ao = *I(p.Add(a, v(u(l0))+12))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 116, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 40, 1))))
	if aq&8 == 0 {
	}
	O = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if ar != 69 {
		goto h
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 1))))
	if as != 67 {
		goto h
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))))
	if at == 0 {
		y = O
		goto i
	}
h:
	au = Fn9471(m, h, 1030762)
	a = m.M
	if au == 0 {
		y = O
		goto i
	}
	av = Fn9471(m, h, 1034541)
	a = m.M
	y = base.B2i32(av == 0)
i:
	z = y & N
g:
	P = z
	goto v
w:
	am = Fn934(m, l0, l1, w)
	a = m.M
	x = base.B2i32(am < 1)
	goto x
z:
	L = K
	goto A
}
func Fn1246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, E, F, h, j, k, e, G, H, l, d, q, r, s, n, t i
	var o, w, f, x, J, y, z, K, L, N, O, g, P, A, Q, R i
	var S, T, C, D i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	E = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = E & -16
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	h = l1
	j = F
	k = l2 + -1
	e = 0
a:
	if j < 1 {
		goto b
	}
	G = *I(p.Add(a, v(u(c))+8))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	l = j
	d = 0
c:
	q = h + d
	r = base.B2i32(d < l) & base.B2i32(d < k)
	if r != 1 {
		goto d
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+H+d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(s)
	n = d + 1
	t = *I(p.Add(a, v(u(c))+12))
	if s != 10 {
		l = t
		d = n
		goto c
	}
	o = h + n
	w = t
	f = n
e:
	x = w - f
	*I(p.Add(a, v(u(c))+12)) = x
	J = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+16)) = J + f
	y = f + e
	z = k - f
	if r|base.B2i32(z == 0) != 1 {
		h = o
		j = x
		k = z
		e = y
		goto a
	}
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(K)
	return y
b:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	N = *I(p.Add(a, v(u(c))+8))
	O = *I(p.Add(a, u(c)))
	g = Fn1271(m, L, N, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto f
	}
	if 0 < g {
		goto g
	}
	A = *I(p.Add(a, v(u(l0))+44))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 32, 4)))
	*I(p.Add(a, v(u(l0))+32)) = Q
	R = *I(p.Add(a, v(u(l0))+28))
	S = *I(p.Add(a, v(u(A))+28))
	*I(p.Add(a, v(u(l0))+28)) = R | S&15
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(T)
	if -1 < g {
		D = e
		goto h
	}
	if 0 < e {
		goto i
	}
	C = g
j:
	D = C
h:
	return D
d:
	o = q
	w = l
	f = d
	goto e
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 0
	*I(p.Add(a, v(u(c))+12)) = g
	j = g
	goto a
f:
	return 0
i:
	C = e
	goto j
}
func Fn1532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, s, d, t, e, w, f, g, h, j, k, l, n, b, c, x i
	var y, z, A, o, B, C, D, E, q, F i
	if l3 != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 531510, 340, 441226)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 14, 786690, d, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
b:
	e = Fn1531(m, l0, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	return 0
a:
	return 0
c:
	if l0 != 0 {
		goto d
	}
	l = 440
	n = 441
e:
	b = 0
	c = e
f:
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	y = m.T0[n].(func(*base.Module, i, i) i)(m, l0, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto g
	}
	A = i(*S(p.Add(a, u(c))))
	o = m.T0[l].(func(*base.Module, i, i) i)(m, l0, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = base.I32_div_u_s(o^2147483647, i(10))
	if b <= C {
		goto h
	}
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 531510, 359, 441226)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 14, 121, q, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 0
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	if g != 0 {
		goto i
	}
	h = 440
j:
	j = *I(p.Add(a, v(u(f))+28))
	if j != 0 {
		goto k
	}
	k = 441
l:
	l = h
	n = k
	goto e
i:
	h = g
	goto j
k:
	k = j
	goto l
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = b
	return 1
h:
	b = o + b*10
	c = c + 1
	goto f
}
func Fn1892(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, o, q, g, r, s, t, d, b, w, c, e, x, h, j, y i
	var z, A, B, C, D, E, k, F, G, H, l, J, n i
	if l0 == 0 {
		goto e
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if f != 0 {
		goto f
	}
e:
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 532309, 1151, 30384)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 16, 786690, g, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
f:
	s = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	d = 0
	b = Fn2091(m, s, f, t, d, d, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if b == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c != 0 {
		h = c
		goto c
	}
	e = Fn3730(m, b, 532309, 1163)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = e
	if e != 0 {
		h = e
		goto c
	}
	return 0
a:
	return 0
d:
	return n
b:
	n = b
	goto d
c:
	j = 0
	y = *I(p.Add(a, v(u(l0))+12))
	z = *I(p.Add(a, v(u(l0))+16))
	A = *I(p.Add(a, v(u(l0))+28))
	B = Fn2091(m, y, z, A, h, b, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 532309, 1169, 30384)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 16, 524304, k, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c != 0 {
		n = j
		goto d
	}
	G = *I(p.Add(a, u(l1)))
	Fn3734(m, G, 532309, 1171)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = 0
	*I(p.Add(a, u(l1))) = l
	return l
g:
	if c == 0 {
		goto b
	}
	J = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = J + b
	goto b
}
func Fn2688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, af, aJ, d, q, e, f, g, r, s, L, t, N, w, O, ag i
	var P, Q, h, o, R, aK, aL, ah, aM, aN, aO, S, aP, ai, aQ, aj i
	var ak, x, y, z, A, C, al, D, am, an, ao, ap, k, T, j, U i
	var aR, aS, aT, aU, aV, V, W, X, Y, aW, aq, ar, E, F, G, H i
	var J, as, K, at, au, av, aw, l, Z, c, aa, aX, aY, aZ, a0, a1 i
	var ab, ac, ad, n, ae, a2, a3, a4, a5, a6, ax, a7, ay, a8, az, aA i
	var aB, a9, ba, aC, aD, bb, bc, aE, bd, be, aF, bf, bg, bh, bi, aG i
	var bj, aH, aI i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if l1|l2 == 0 {
		aI = 1
		goto d
	}
	if l1 == 0 {
		goto h
	}
	af = Fn2814(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if af < 1 {
		goto i
	}
	d = af << 3
	if l1 == 0 {
		goto b
	}
	if b == 0 {
		goto b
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
j:
	aB = b + 256
	Fn4083(m, aB, b, 793)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 720, 4))) = 0
	if l2 != 0 {
		aD = l2
		goto k
	}
	ba = *I(p.Add(a, v(u(b))+252))
	if ba == 0 {
		goto e
	}
	aC = *I(p.Add(a, v(u(b))+688))
	if aC == 0 {
		goto e
	}
	aD = aC
k:
	bb = *I(p.Add(a, v(u(b))+692))
	Fn4084(m, aB, aD, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+252)) = 1
e:
	aE = 1
	*I(p.Add(a, v(u(b))+248)) = aE
	return aE
d:
	return aI
h:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 248, 4)))
	if bg == 0 {
		goto l
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 692, 4)))
	Fn4084(m, b+256, l2, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 700, 4))) = 0
	aH = 1
	*I(p.Add(a, v(u(b))+252)) = aH
	aI = aH
	goto d
i:
	Fn2571(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn2573(m, 523884, 2806, 27271)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aF = 0
	Fn2574(m, 6, 130, aF, aF)
	a = m.M
	bf = m.ExcPending
	if bf == 0 {
		return 0
	}
a:
	return 0
b:
	goto j
c:
	if d != 128 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 4))) = 10
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = 24
	f = 65280
	g = 8
	r = q<<(uint(e)%32) | q&f<<(uint(g)%32) | (i(u(q)>>(uint(g)%32))&f | i(u(q)>>(uint(e)%32)))
	*I(p.Add(a, u(b))) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	L = s<<(uint(e)%32) | s&f<<(uint(g)%32) | (i(u(s)>>(uint(g)%32))&f | i(u(s)>>(uint(e)%32)))
	*I(p.Add(a, v(u(b))+4)) = L
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	N = t<<(uint(e)%32) | t&f<<(uint(g)%32) | (i(u(t)>>(uint(g)%32))&f | i(u(t)>>(uint(e)%32)))
	*I(p.Add(a, v(u(b))+8)) = N
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	O = w<<(uint(e)%32) | w&f<<(uint(g)%32) | (i(u(w)>>(uint(g)%32))&f | i(u(w)>>(uint(e)%32)))
	*I(p.Add(a, v(u(b))+12)) = O
	if d != 128 {
		goto n
	}
	ag = r
	P = 9479440
	Q = -160
o:
	h = b + Q
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h+172)), 0, 4)))
	R = 1020
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>14)&R)), 9475347, 1))))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>6)&R)), 9476370, 1))))
	ah = 16
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(o&255<<2)), 9477393, 1))))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>22)&R)), 9478416, 1))))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	S = aK<<24 ^ ag ^ aL<<(uint(ah)%32) ^ aM<<8 ^ aN ^ aO
	*I(p.Add(a, base.MemoryEA(m, v(u(h+176)), 0, 4))) = S
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(h+164)), 0, 4)))
	ai = aP ^ S
	*I(p.Add(a, base.MemoryEA(m, v(u(h+180)), 0, 4))) = ai
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(h+168)), 0, 4)))
	aj = aQ ^ ai
	*I(p.Add(a, base.MemoryEA(m, v(u(h+184)), 0, 4))) = aj
	*I(p.Add(a, base.MemoryEA(m, v(u(h+188)), 0, 4))) = aj ^ o
	ak = Q + ah
	if ak != 0 {
		ag = S
		P = P + 4
		Q = ak
		goto o
	}
p:
	goto b
m:
	if d == 192 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 4))) = 12
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 4))) = 14
	goto g
n:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	y = 24
	z = 65280
	A = 8
	*I(p.Add(a, v(u(b))+16)) = x<<(uint(y)%32) | x&z<<(uint(A)%32) | (i(u(x)>>(uint(A)%32))&z | i(u(x)>>(uint(y)%32)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	al = C<<(uint(y)%32) | C&z<<(uint(A)%32) | (i(u(C)>>(uint(A)%32))&z | i(u(C)>>(uint(y)%32)))
	*I(p.Add(a, v(u(b))+20)) = al
	if d != 192 {
		goto q
	}
	D = -168
	am = r
	an = O
	ao = L
	ap = N
	k = al
	T = 9479440
r:
	j = b + D
	U = 1020
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(k)>>14)&U)), 9475347, 1))))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(k)>>6)&U)), 9476370, 1))))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(k&255<<2)), 9477393, 1))))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(k)>>22)&U)), 9478416, 1))))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	V = aR<<24 ^ am ^ aS<<16 ^ aT<<8 ^ aU ^ aV
	*I(p.Add(a, base.MemoryEA(m, v(u(j+192)), 0, 4))) = V
	W = ao ^ V
	*I(p.Add(a, base.MemoryEA(m, v(u(j+196)), 0, 4))) = W
	X = ap ^ W
	*I(p.Add(a, base.MemoryEA(m, v(u(j+200)), 0, 4))) = X
	Y = an ^ X
	*I(p.Add(a, base.MemoryEA(m, v(u(j+204)), 0, 4))) = Y
	if D == 0 {
		goto p
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(j+184)), 0, 4)))
	aq = aW ^ Y
	*I(p.Add(a, base.MemoryEA(m, v(u(j+208)), 0, 4))) = aq
	ar = aq ^ k
	*I(p.Add(a, base.MemoryEA(m, v(u(j+212)), 0, 4))) = ar
	D = D + 24
	am = V
	an = Y
	ao = W
	ap = X
	k = ar
	T = T + 4
	goto r
q:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	F = 24
	G = 65280
	H = 8
	*I(p.Add(a, v(u(b))+24)) = E<<(uint(F)%32) | E&G<<(uint(H)%32) | (i(u(E)>>(uint(H)%32))&G | i(u(E)>>(uint(F)%32)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	as = J<<(uint(F)%32) | J&G<<(uint(H)%32) | (i(u(J)>>(uint(H)%32))&G | i(u(J)>>(uint(F)%32)))
	*I(p.Add(a, v(u(b))+28)) = as
	if d != 256 {
		goto b
	}
	K = -192
	at = r
	au = O
	av = L
	aw = N
	l = as
	Z = 9479440
s:
	c = b + K
	aa = 1020
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>14)&aa)), 9475347, 1))))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>6)&aa)), 9476370, 1))))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l&255<<2)), 9477393, 1))))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>22)&aa)), 9478416, 1))))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	ab = aX<<24 ^ at ^ aY<<16 ^ aZ<<8 ^ a0 ^ a1
	*I(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 4))) = ab
	ac = av ^ ab
	*I(p.Add(a, base.MemoryEA(m, v(u(c+228)), 0, 4))) = ac
	ad = aw ^ ac
	*I(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 4))) = ad
	n = au ^ ad
	*I(p.Add(a, base.MemoryEA(m, v(u(c+236)), 0, 4))) = n
	if K == 0 {
		goto b
	}
	ae = 1020
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>22)&ae)), 9475347, 1))))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 4)))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>14)&ae)), 9476370, 1))))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>6)&ae)), 9477393, 1))))
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n&255<<2)), 9478416, 1))))
	ax = a2<<24 ^ a3 ^ a4<<16 ^ a5<<8 ^ a6
	*I(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 4))) = ax
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(c+212)), 0, 4)))
	ay = a7 ^ ax
	*I(p.Add(a, base.MemoryEA(m, v(u(c+244)), 0, 4))) = ay
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 4)))
	az = a8 ^ ay
	*I(p.Add(a, base.MemoryEA(m, v(u(c+248)), 0, 4))) = az
	aA = az ^ l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+252)), 0, 4))) = aA
	K = K + 32
	at = ab
	au = n
	av = ac
	aw = ad
	l = aA
	Z = Z + 4
	goto s
l:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 692, 4)))
	if aG == 0 {
		goto f
	}
	bj = *I(p.Add(a, v(u(b))+688))
	base.MemoryCopy(m, bj, l2, aG)
	goto f
}
func Fn4172(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, t, b, n, w, x, y, o, z, A, B, C, h, D, E, q i
	var d, F, j, l, G, H, J, e, f, K, L, N, r, s, O, P i
	var c i
	_ = N
	g = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = b + 4
	if l2 == g {
		c = g
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	*I(p.Add(a, v(u(b))+8)) = l1
	n = Fn4146(m, b, 9580544, 48, 4, 1216)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if n != 0 {
		r = n
		goto d
	}
	x = Fn4171(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		c = g
		goto b
	}
	o = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17638436, 4)))
	A = Fn9558(m, z)
	a = m.M
	if A == o {
		goto f
	}
	Fn2571(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn2573(m, 528705, 127, 140562)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 8, 786703, h, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = h
b:
	m.G0 = b + 16
	return c
d:
	s = 1
	if l0 == 0 {
		c = s
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = P
	c = s
	goto b
a:
	return 0
f:
	E = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17638440, 4)))
	if q == E {
		f = o
		goto e
	}
	d = Fn4789(m, q, b+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if d < 0 {
		f = 0
		goto e
	}
	j = 0
	l = *I(p.Add(a, k[3]))
	if l == j {
		e = j
		goto c
	}
	if d < 0 {
		e = j
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if G <= d {
		e = 0
		goto c
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H+d<<2)), 0, 4)))
	e = J
c:
	*I(p.Add(a, u(b))) = e
	f = b
e:
	K = 0
	L = *I(p.Add(a, k[4]))
	N = Fn9562(m, L)
	a = m.M
	if f == 0 {
		c = K
		goto b
	}
	r = f
	goto d
}
func Fn4335(m *base.Module, l0 int32) {
	a := m.M
	var A, q, r, s, B, C, D, E, F, G, t, H, J, b, w, f i
	var K, g, L, c, N, x, d, O, y, e, P, z, l, Q, R, S i
	var h, n, T, U, V, j, W, X, Y, o, Z, aa, ab, k, ac, ad i
	_, _ = X, ac
	if l0 == 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if A == 0 {
		goto b
	}
	q = 24
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	s = *I(p.Add(a, v(u(l0))+24))
	B = *I(p.Add(a, v(u(l0))+16))
	C = Fn4149(m, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 24 {
		t = q
		goto f
	}
	E = *I(p.Add(a, v(u(l0))+16))
	F = Fn4149(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 23 {
		b = 0
		goto g
	}
	t = 4
f:
	H = *I(p.Add(a, v(u(l0))+20))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H+t)), 0, 4)))
	b = J
g:
	if l0 != 0 {
		goto h
	}
	w = 0
i:
	f = Fn4336(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = Fn4334(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = 0
j:
	if g != 0 {
		goto k
	}
	x = -1
l:
	if c < x {
		goto m
	}
	d = 0
n:
	if b != 0 {
		goto o
	}
	y = -1
p:
	if d < y {
		goto q
	}
	e = 0
r:
	if f != 0 {
		goto s
	}
	z = -1
t:
	if z <= e {
		goto b
	}
	l = 0
	if f == l {
		h = l
		goto c
	}
	if e < 0 {
		h = l
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if Q <= e {
		h = 0
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+e<<2)), 0, 4)))
	h = S
c:
	if h == 0 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4))) = w
u:
	e = e + 1
	goto r
b:
	return
a:
	return
h:
	w = l0 + q
	goto i
m:
	o = 0
	if g == o {
		k = o
		goto d
	}
	if c < 0 {
		k = o
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if Z <= c {
		k = 0
		goto d
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+c<<2)), 0, 4)))
	k = ab
d:
	ac = Fn5660(m, k, s, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = c + 1
	goto j
k:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = N
	goto l
q:
	n = 0
	if b == n {
		j = n
		goto e
	}
	if d < 0 {
		j = n
		goto e
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if T <= d {
		j = 0
		goto e
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+d<<2)), 0, 4)))
	j = V
e:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	X = Fn5660(m, W, s, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = d + 1
	goto n
o:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	y = O
	goto p
s:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	z = P
	goto t
}
func Fn4357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, s, b, t, c, n, o, d, e, w, h, x, q, r, y i
	var k, f, g j
	l = 0
	s = m.G0
	b = s - 128
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = l
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, u(b))) = t
	k = 0
	c = l
b:
	n = c << 2
	o = b + 64 + n
	f = k
a:
	if c < 0 {
		goto e
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if e < 16 {
		goto f
	}
	if l1 == 0 {
		goto c
	}
	if d == 0 {
		goto c
	}
	m.T0[l1].(func(*base.Module, i))(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
c:
	k = j(v(f) >> 4)
	c = c + -1
	goto b
e:
	m.G0 = b + 128
	return
f:
	*I(p.Add(a, u(o))) = e + 1
	if d == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d+e<<2)), 0, 4)))
	if h == 0 {
		goto a
	}
	g = f&-16 | base.I64_extend_i32_s(e)
	x = *I(p.Add(a, u(l0)))
	if x+-1 <= c {
		goto g
	}
	q = c + 1
	r = q << 2
	*I(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(b+64+r)), 0, 4))) = 0
	k = g << 4
	c = q
	goto b
d:
	return
g:
	if l2 == 0 {
		f = g
		goto a
	}
	m.T0[l2].(func(*base.Module, j, i, i))(m, g, h, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	f = g
	goto a
}
func Fn4693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, b, c, q, k, r, l, f, s, t, w, d, x, y, z, A i
	var B, C, D, E, F, g, G, H, e, J, h, K, n, L, N, O i
	var j i
	o = m.G0
	b = o - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	q = *I(p.Add(a, v(u(l0))+72))
	k = Fn3127(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = -1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	switch f + l {
	case 0:
		goto d
	default:
		g = f
	case 3:
		goto e
	}
b:
	G = Fn4593(m, l4, l3, l1, k, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = G
f:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	h = e >> 31
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h
	K = *I(p.Add(a, v(u(b))+12))
	n = h ^ -1
	*I(p.Add(a, v(u(b))+12)) = n
	L = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, u(l2))) = L&e | K&J
	*I(p.Add(a, v(u(b))+12)) = h
	N = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(b))+12)) = n
	O = *I(p.Add(a, v(u(b))+12))
	j = O&1 | N&e
c:
	m.G0 = b + 16
	return j
a:
	return 0
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if F != 0 {
		g = f
		goto b
	}
	g = 8
	goto b
e:
	s = Fn4689(m, c, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		j = l
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = Fn4593(m, l4, l3, w, k, 3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d < 1 {
		j = d
		goto c
	}
	y = *I(p.Add(a, v(u(c))+40))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	B = *I(p.Add(a, v(u(c))+24))
	C = *I(p.Add(a, v(u(c))+28))
	D = Fn4657(m, l1, d, y, d, d, z, A, B, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = D
	goto f
}
func Fn5458(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, q, k, d, r, l, h, s, t, w, b, x, y, z, A, B i
	var C, D, g, E, n, j, F, G, c, H, J, K, L, N, O, P i
	var Q, R, o, S, T, U, V, e, W i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if l1 != 0 {
		goto g
	}
	k = -1
h:
	if k == 0 {
		goto c
	}
	d = 0
i:
	if l1 != 0 {
		goto j
	}
	l = -1
k:
	if d < l {
		goto l
	}
	e = 1
b:
	Fn4796(m, l1, 1570)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return e
c:
	e = -1
	goto b
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = q
	goto h
l:
	h = 0
	if l1 == h {
		b = h
		goto d
	}
	if d < 0 {
		b = h
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if s <= d {
		b = 0
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+d<<2)), 0, 4)))
	b = w
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	y = Fn4149(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 746 {
		goto c
	}
	A = *I(p.Add(a, u(b)))
	B = Fn4149(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 746 {
		goto c
	}
	D = *I(p.Add(a, u(b)))
	g = Fn5463(m, f, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g != 0 {
		goto m
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if n == 0 {
		goto e
	}
	j = 0
	F = *I(p.Add(a, u(b)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	c = Fn5457(m, j, F, G&16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c == 0 {
		e = j
		goto b
	}
	J = *I(p.Add(a, u(f)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = K
	L = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = L | 6
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	O = Fn4792(m, N, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		o = c
		goto f
	}
	Fn5456(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = j
	goto b
j:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = r
	goto k
a:
	return 0
e:
	d = d + 1
	goto i
f:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	T = *I(p.Add(a, v(u(b))+4))
	U = Fn4792(m, S, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto n
	}
	e = 0
	goto b
m:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, u(g))) = R | 1
	o = g
	goto f
n:
	*I(p.Add(a, v(u(b))+4)) = 0
	goto e
}
func Fn5481(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, l, x, d, n, y, o, q, c, h, j, z, A, B i
	var e, C, D, E, F, G, r, s, H, J, K, L, N, t, w, O i
	var P, Q, R, S, k i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if g == 0 {
		goto b
	}
	l = b + 52
	if g != 0 {
		goto g
	}
	d = -1
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	if n == 0 {
		goto i
	}
	Fn3734(m, n, 520340, 917)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 0
i:
	o = 0
	if o < d {
		goto j
	}
	q = o
k:
	c = 0
l:
	if q == c {
		goto m
	}
	h = *I(p.Add(a, v(u(b))+44))
	j = 0
	if h == j {
		e = j
		goto c
	}
	if c < 0 {
		e = j
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if z <= c {
		e = 0
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A+c<<2)), 0, 4)))
	e = B
c:
	C = *I(p.Add(a, v(u(b))+48))
	D = Fn5306(m, f, e, 0, C, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D <= 0 {
		c = c + 1
		goto l
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	if r == 0 {
		goto e
	}
	s = 0
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	J = Fn5313(m, f, r, H, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if 0 < J {
		goto e
	}
	L = Fn5520(m, l0, 63)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		k = s
		goto d
	}
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	if t == 0 {
		goto f
	}
	w = 0
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	P = Fn5314(m, f, t, O, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if 0 < P {
		goto f
	}
	R = Fn5520(m, l0, 64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		k = w
		goto d
	}
f:
	return 1
d:
	return k
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	d = x
	goto h
a:
	return 0
j:
	q = d
	goto k
m:
	if d == 0 {
		goto b
	}
	F = Fn5520(m, l0, 62)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto b
	}
	k = 0
	goto d
}
func Fn7145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, n, g, h, o, q, r, s, c, t, w, x, y, d, z i
	var A, e, j, B, C, f, D, k i
	if l1&135 != 0 {
		goto h
	}
	return 1
c:
	return k
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	b = Fn1416(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		k = 0
		goto c
	}
	if l1&4 == 0 {
		c = 1
		goto d
	}
	g = *I(p.Add(a, v(u(l0))+36))
	h = *I(p.Add(a, v(u(l0))+12))
	if g&8192 == 0 {
		goto i
	}
	o = Fn1919(m, h, i(u(g)>>14)&1, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = base.B2i32(0 < o)
d:
	if l1&2 == 0 {
		d = c
		goto b
	}
	if l2 != 1 {
		goto j
	}
	if c == 0 {
		goto e
	}
	t = Fn1996(m, l0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = base.B2i32(t != 0)
b:
	if l1&1 == 0 {
		e = d
		goto k
	}
	if d == 0 {
		goto f
	}
	z = Fn1998(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = base.B2i32(z != 0)
k:
	j = 3
	if l1&j != j {
		f = e
		goto g
	}
	if e == 0 {
		goto f
	}
	B = Fn1999(m, l0, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = base.B2i32(B != 0)
g:
	Fn1420(m, b)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		k = f
		goto c
	}
a:
	return 0
i:
	r = Fn1920(m, h, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = base.B2i32(r != 0)
	goto d
e:
	d = 0
	goto b
j:
	if c == 0 {
		goto e
	}
	x = Fn1997(m, l0, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = base.B2i32(x != 0)
	goto b
f:
	f = 0
	goto g
}
func Fn8755(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, l, b, o, n, e, q, g, r, h, k, s i
	var f j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 336, 4)))
	c = *I(p.Add(a, v(u(l1))+332))
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 8))) = f
	*I(p.Add(a, u(l0))) = l1
	*I(p.Add(a, v(u(l0))+16)) = l0 + 52
	l = l0 + 20
	*I(p.Add(a, v(u(l0))+12)) = l
	*I(p.Add(a, v(u(l0))+8)) = l
	b = d - c
	*I(p.Add(a, v(u(l0))+4)) = b >> 2
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	if d != o {
		k = d
		goto d
	}
	n = b << 1
	if c != l1+344 {
		goto e
	}
	e = Fn9055(m, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	if d == c {
		goto c
	}
	if b == 0 {
		goto c
	}
	base.MemoryCopy(m, e, c, b)
c:
	*I(p.Add(a, v(u(l1))+332)) = e
	h = e
f:
	*I(p.Add(a, v(u(l1))+340)) = h + b>>1<<2
	k = h + b
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = l0 + 8
	*I(p.Add(a, v(u(l1))+336)) = k + 4
	return l0
b:
	Fn9185(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = Fn9061(m, c, n)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+332)) = g
	if g == 0 {
		goto b
	}
	h = g
	goto f
a:
	return 0
}
func Fn8786(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, s, t, w, x, y, z, A, B, g, d, k, l, n, e, f i
	var C, D, o, q, r, E, F, G, c, K, L, N, O, P, Q, R i
	var S i
	var T j
	_ = E
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	m.T0[t].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 2))))
	if x&192 == 64 {
		goto c
	}
	y = *I(p.Add(a, u(b)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	m.T0[z].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if B == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(d+10) <= u(k) {
		o = g
		q = d
		goto d
	}
	l = k << 1
	n = d + 1002
	if u(n) < u(l) {
		goto e
	}
	e = n
f:
	*I(p.Add(a, v(u(l1))+8)) = e
	f = Fn9061(m, g, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = f
	if f == 0 {
		goto g
	}
	D = *I(p.Add(a, v(u(l1))+4))
	o = f
	q = D
d:
	r = o + q
	E = 0
	T = *J(p.Add(a, base.MemoryEA(m, 0, 1513764, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = T
	F = i(*H(p.Add(a, base.MemoryEA(m, 0, 1513772, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 2))) = h(F)
	G = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = G + 10
	c = *I(p.Add(a, v(u(l0))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	m.T0[L].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if O&192 == 64 {
		goto b
	}
	P = *I(p.Add(a, u(c)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 20, 4)))
	m.T0[Q].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	return
a:
	return
g:
	Fn9185(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = l
	goto f
}
func Fn8794(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, d, l, n, o, e, f, E, F, q, r, G, J, s, t, K i
	var L, N, c, w, x, y, z, g, j, O, P, A, C, D, Q, R i
	var S, T, U i
	_ = Q
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(d+2) <= u(l) {
		q = k
		r = d
		goto c
	}
	n = l << 1
	o = d + 994
	if u(o) < u(n) {
		goto d
	}
	e = o
e:
	*I(p.Add(a, v(u(l1))+8)) = e
	f = Fn9061(m, k, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = f
	if f == 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(l1))+4))
	q = f
	r = F
c:
	G = 23899
	*H(p.Add(a, base.MemoryEA(m, v(u(q+r)), 0, 2))) = h(G)
	J = *I(p.Add(a, v(u(l1))+4))
	s = J + 2
	*I(p.Add(a, v(u(l1))+4)) = s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 1))))
	if K != 52 {
		c = s
		goto f
	}
	Fn8792(m, t, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l1))+4))
	c = N
f:
	w = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, v(u(l1))+8))
	if u(c+5) <= u(x) {
		A = c
		C = w
		goto g
	}
	y = x << 1
	z = c + 997
	if u(z) < u(y) {
		goto h
	}
	g = z
i:
	*I(p.Add(a, v(u(l1))+8)) = g
	j = Fn9061(m, w, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = j
	if j == 0 {
		goto b
	}
	P = *I(p.Add(a, v(u(l1))+4))
	A = P
	C = j
g:
	D = C + A
	Q = 0
	R = *I(p.Add(a, base.MemoryEA(m, 0, 10466, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = R
	S = i(*B(p.Add(a, base.MemoryEA(m, 0, 10470, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(D+4)), 0, 1))) = b(S)
	T = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = T + 5
	return
b:
	Fn9185(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = n
	goto e
a:
	return
h:
	g = y
	goto i
}
func Fn8887(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, s, t, w, e, j, x, y, z, A, k, f, l, n, o, g i
	var h, C, D, q, r, E, F, c, G, J, K, L, N, O, P, Q i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	m.T0[t].(func(*base.Module, i, i))(m, d, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+8))
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 2))))
	if base.I32_extend8_s(j) < -64 {
		goto d
	}
	if 64 <= u(j&255) {
		goto c
	}
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	m.T0[J].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if L&192 == 64 {
		goto e
	}
	N = *I(p.Add(a, u(c)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 4)))
	m.T0[O].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	return
f:
	Fn9185(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(f+1) <= u(l) {
		q = k
		r = f
		goto g
	}
	n = l << 1
	o = f + 993
	if u(o) < u(n) {
		goto h
	}
	g = o
i:
	*I(p.Add(a, v(u(l1))+8)) = g
	h = Fn9061(m, k, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = h
	if h == 0 {
		goto f
	}
	D = *I(p.Add(a, v(u(l1))+4))
	q = h
	r = D
g:
	E = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(q+r)), 0, 1))) = b(E)
	F = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = F + 1
	goto b
d:
	x = *I(p.Add(a, u(e)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	z = m.T0[y].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
	goto c
h:
	g = n
	goto i
}
func Fn9045(m *base.Module) {
	a := m.M
	var l, d, b, e, n, o, q, r, s, c, f, g, h, t, w, x i
	var y, z i
	var A, k, B j
	_ = q
	l = m.G1
	d = l + 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b == 0 {
		goto b
	}
	e = b + 48
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	k = A & -256
	if k != 4849336966747728640 {
		goto c
	}
	n = *I(p.Add(a, v(u(b))+20))
	*I(p.Add(a, v(u(b))+20)) = 0 - n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(d))+4)) = o + 1
d:
	q = Fn9027(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	B = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	s = m.G1
	c = s + 0
	if B&-256 != 4849336966747728640 {
		goto e
	}
	f = *I(p.Add(a, v(u(b))+20))
	g = f >> 31
	*I(p.Add(a, v(u(b))+20)) = f ^ g - g + 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == h {
		goto f
	}
	*I(p.Add(a, u(c))) = b
	*I(p.Add(a, v(u(b))+16)) = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(c))+4)) = t + -1
g:
	if k == 4849336966747728640 {
		goto h
	}
b:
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
	y = *I(p.Add(a, v(u(b))+12))
	Fn8955(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*I(p.Add(a, u(d))) = 0
	goto d
a:
	return
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if w != 0 {
		goto b
	}
	*I(p.Add(a, u(c))) = b
	goto g
}
func Fn9050(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var r, b, f, h, c, d, g, l, e, n, s, o, t, q, w, x i
	var y, z, A, B, C, D, E, F, G i
	_, _ = A, D
	r = m.G0
	b = r - 16
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	f = l2 & 15
	h = 0
	c = h
	d = l1 + (base.I32_wrap_i64(l0) ^ -1)
	g = h
b:
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	e = i(j(l&127<<(uint(c)%32)) | j(g))
	n = d + 1
	if l < 0 {
		c = c + 7
		d = n
		g = e
		goto b
	}
	if e == 0 {
		goto e
	}
	if 12 < u(f) {
		goto c
	}
	if i(base.Ui32(i(7197))>>(uint(f)%32))&1 == 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2+i(k[5]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1 + s*e
	o = Fn9049(m, b+12, l2, l6)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = l4
	q = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i) i)(m, o, l3, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		c = q
		d = n
		g = q
		goto b
	}
e:
	m.G0 = b + 16
	return base.B2i32(e == 0)
c:
	D = Fn9042(m, l5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l5+-36)), 0, 4)))
	Fn8955(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	A = Fn9042(m, l5)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn8954(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn9247(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, l, n, o, F, q, r, G, H, J, K, s, e, t, w i
	var f, g, x, h, y, z, c, L, A, C, D, N, E, j i
	_ = N
	if 131071 < u(l0) {
		goto a
	}
	d = 255
	b = l0 & d
	l = 3
	n = base.I32_div_u_s(b, l)
	o = 2
	F = *I(p.Add(a, base.MemoryEA(m, v(u((l0-n*l)&d<<(uint(o)%32))), 9708836, 4)))
	q = 8
	r = i(u(l0) >> (uint(q) % 32))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 9710208, 1))))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G*86+n)), 9710208, 1))))
	J = base.I32_rem_u_s(i(u(F*H)>>11), i(6))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 9712880, 1))))
	s = *I(p.Add(a, base.MemoryEA(m, v(u((J+K)<<(uint(o)%32))), 9708848, 4)))
	e = s >> (uint(q) % 32)
	t = s & d
	if 1 < u(t) {
		goto b
	}
	return e&(0-(t^l1)) + l0
a:
	return l0
b:
	w = e & 255
	if w == 0 {
		goto a
	}
	f = w
	g = i(u(e) >> 8)
c:
	x = 1
	h = i(u(f) >> (uint(x) % 32))
	y = h + g
	z = y << (uint(x) % 32)
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 9709808, 1))))
	if b != c {
		goto d
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(k[6]))), 1, 1))))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(L<<2)), 9708848, 4)))
	C = A & 255
	if 1 < u(C) {
		goto e
	}
	return A>>8&(0-(C^l1)) + l0
d:
	N = base.B2i32(u(b) < u(c))
	if u(b) < u(c) {
		goto f
	}
	E = y
g:
	if u(b) < u(c) {
		goto h
	}
	j = f - h
i:
	if j != 0 {
		f = j
		g = E
		goto c
	}
	goto a
e:
	if l1 != 0 {
		goto j
	}
	D = 1
k:
	return D + l0
j:
	D = -1
	goto k
f:
	E = g
	goto g
h:
	j = h
	goto i
}
func Fn9326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, q, c, r, j, s, k, t, l, w, f, n, x, d, y, z i
	var A, C, D, e, g, o, E, F, G i
	h = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = h
	*I(p.Add(a, v(u(c))+8)) = h
	r = 1
	j = c + 4
	s = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(s+376)), 0, 4)))
	if j == 0 {
		goto c
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = t
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 1))) = b(r)
	l = Fn9324(m, l0, l1, l2, c+12, c+8, l5)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	f = *I(p.Add(a, v(u(c))+8))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if n == 0 {
		goto a
	}
	if u(f) <= u(l4) {
		goto a
	}
	*I(p.Add(a, u(l5))) = 0
	x = *I(p.Add(a, v(u(c))+12))
	e = 68
	g = x
b:
	Fn9058(m, g)
	a = m.M
	o = *I(p.Add(a, v(u(c))+4))
	if 2 < u(o) {
		goto e
	}
	E = m.G1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+376)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 36, 1))) = b(o)
e:
	if e == 0 {
		goto f
	}
	G = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(G+28)), 0, 4))) = e
f:
	m.G0 = c + 16
	return e
d:
	return 0
a:
	d = *I(p.Add(a, v(u(c))+12))
	if n == 0 {
		e = l
		g = d
		goto b
	}
	if f == 0 {
		goto g
	}
	base.MemoryCopy(m, l3, d, f)
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = l3 + (y - d)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, v(u(l2))+4)) = l3 + (z - d)
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, v(u(l2))+16)) = l3 + (A - d)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	*I(p.Add(a, v(u(l2))+20)) = l3 + (C - d)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	*I(p.Add(a, v(u(l2))+24)) = l3 + (D - d)
	e = l
	g = d
	goto b
}
func Fn9799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, k, l, t, w, x, n, y, d, o, g, q i
	var r, z, s, e j
	f = 0
	r = 0
	c = Fn12990(m, l0)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = r
	*B(p.Add(a, v(u(c))+111)) = b(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = r
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(k)
	l = 1
	*I(p.Add(a, v(u(c))+136)) = l
	*B(p.Add(a, v(u(c))+132)) = b(l)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = f
	*I(p.Add(a, v(u(c))+124)) = l2
	*I(p.Add(a, v(u(c))+120)) = l1
	t = 8
	*B(p.Add(a, v(u(c))+98)) = b(t)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(f)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 111, 1))))
	x = k | w
	*B(p.Add(a, v(u(c))+111)) = b(x)
	z = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	s = z * 21
	if base.I32_wrap_i64(j(v(s)>>32)) != 0 {
		n = -1
	} else {
		n = base.I32_wrap_i64(s)
	}
	*I(p.Add(a, v(u(c))+80)) = n
	y = 8
	*B(p.Add(a, v(u(c))+98)) = b(y)
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(d)
	*B(p.Add(a, v(u(c))+104)) = b(d)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	o = 1
	*I(p.Add(a, v(u(c))+80)) = o
	*I(p.Add(a, u(c))) = 9758276
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(d)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = e
	*B(p.Add(a, v(u(c))+272)) = b(d)
	*I(p.Add(a, v(u(c))+268)) = d
	g = 15060140
	*I(p.Add(a, v(u(c))+264)) = g
	*J(p.Add(a, v(u(c))+256)) = e
	*B(p.Add(a, v(u(c))+252)) = b(d)
	*I(p.Add(a, v(u(c))+248)) = d
	*I(p.Add(a, v(u(c))+244)) = g
	*J(p.Add(a, v(u(c))+236)) = e
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = g
	*I(p.Add(a, v(u(c))+220)) = d
	*B(p.Add(a, v(u(c))+216)) = b(o)
	q = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = e
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+172)) = q + 4
	return c
}
func Fn9850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d j
	var o, b, e, q, r, s, f, g, t, w, x, h, y, z, k, A i
	var l, B, C, D, E, F, G, H, n i
	c = 0
	o = m.G0
	b = o - 592
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b+536)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 528, 8))) = c
	e = 1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	r = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, v(u(l1))+4))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1432, 8)))
	if d&8388608 == c {
		goto c
	}
	f = 17
d:
	g = i(u(base.I32_wrap_i64(d)) >> 19)
	t = Fn27275(m, q, r, s, l4, f|g&32|base.I32_wrap_i64(j(v(d)>>30))&4|g&64, b+528)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn27277(m, l0, b+528)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	if 3 < u(h) {
		goto b
	}
	if h != 2 {
		goto e
	}
b:
	*I(p.Add(a, v(u(b))+528)) = 1
	l = e
f:
	B = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, v(u(l1))+4))
	D = *I(p.Add(a, v(u(l1))+8))
	E = Fn25226(m, b+12, 512, B, C, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+524)) = E
	G = Fn27278(m, l0, 1, b+12, l2, l3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = l | G
g:
	m.G0 = b + 592
	return n
c:
	f = e
	goto d
a:
	return 0
e:
	y = *I(p.Add(a, v(u(l1))+8))
	Fn25231(m, l0, y, b+528)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	A = *I(p.Add(a, v(u(b))+528))
	if A < 1 {
		n = k
		goto g
	}
	l = k
	goto f
}
func Fn9961(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, c, k, l, n, o, q, b, r, s, d, t, w, x, e i
	var y, z, A, B, C, D, E, F, G, H, J, f, K, L, N, O i
	var P, Q, R, S, T, U, V, W, X, Y, Z, g i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 532, 4)))
	c = m.T0[j].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 544, 4)))
	o = m.T0[n].(func(*base.Module, i, i) i)(m, l1, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	return 1
b:
	return 0
a:
	return 0
c:
	b = 0
d:
	r = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 536, 4)))
	d = m.T0[s].(func(*base.Module, i, i) i)(m, l1, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 536, 4)))
	e = m.T0[x].(func(*base.Module, i, i) i)(m, l0, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 532, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 544, 4)))
	F = m.T0[E].(func(*base.Module, i, i) i)(m, d, B)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto b
	}
	H = *I(p.Add(a, u(l0)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 536, 4)))
	f = m.T0[J].(func(*base.Module, i, i) i)(m, l0, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 84, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 3 {
		goto e
	}
	Q = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 536, 4)))
	S = m.T0[R].(func(*base.Module, i, i) i)(m, l0, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, u(l1)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 536, 4)))
	W = m.T0[V].(func(*base.Module, i, i) i)(m, l1, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn9961(m, S, W)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto b
	}
e:
	g = b + 1
	if c != g {
		b = g
		goto d
	}
	return 1
}
func Fn10675(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, t, c, w, x, l, n, y, z, f, h, A, C, D, d, E i
	var F, G, j, g, H, K, L, o, N, q, O, r, P, Q, R, S i
	var T, s, e i
	_, _ = y, S
	k = 0
	t = m.G0
	c = t - 64
	m.G0 = c
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if w != 1 {
		f = l1
		h = k
		goto c
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if x != 1 {
		f = l1
		h = k
		goto c
	}
	l = 1
	n = 0
	y = Fn10626(m, l0, l, 1264, l, n, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 17704176
	h = 3
c:
	A = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	D = i(*B(p.Add(a, v(u(l0))+145)))
	d = Fn28814(m, 28, f, A, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn10630(m, l0, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto d
	}
	j = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = j
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(j)
	*J(p.Add(a, v(u(c))+8)) = 1
	*I(p.Add(a, v(u(c))+24)) = c + 28
	g = c + 8
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))))
	K = *I(p.Add(a, v(u(l0))+148))
	L = i(*B(p.Add(a, v(u(l0))+145)))
	Fn52017(m, K, L, g)
	a = m.M
	if H == j {
		goto e
	}
	o = 1
	N = i(*B(p.Add(a, v(u(l0))+144)))
	if N != o {
		r = o
		goto f
	}
	q = 0
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = q
	*J(p.Add(a, u(g))) = 1
	r = q
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))) = b(r)
e:
	P = *I(p.Add(a, v(u(l0))+4))
	Q = *I(p.Add(a, v(u(l0))+148))
	R = i(*B(p.Add(a, v(u(l0))+145)))
	S = Fn28814(m, 30, c+8, P, Q, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	if d == 0 {
		e = h
		goto b
	}
	if d&16 == 0 {
		goto g
	}
	e = 8
b:
	m.G0 = c + 64
	return e
a:
	return 0
g:
	if d&12 != 0 {
		e = 7
		goto b
	}
	if d&1 != 0 {
		e = 2
		goto b
	}
	if d&2 != 0 {
		goto h
	}
	s = 7
i:
	e = s
	goto b
h:
	s = 3
	goto i
}
func Fn10678(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var g, s, c, h, j, t, w, e, x, y, k, f, l, n, z, o i
	var q, A, r, C, D, d, E, F, G, H i
	g = 0
	s = m.G0
	c = s - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = g
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(g)
	*J(p.Add(a, v(u(c))+8)) = 1
	h = 28
	*I(p.Add(a, v(u(c))+24)) = c + h
	j = c + 8
	t = Fn52026(m, l1, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	e = Fn28811(m, j, h, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = i(*B(p.Add(a, v(u(c))+20)))
	if e&2 == 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+8)) = 65
	k = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 99
	f = 4
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+f)), 0, 4))) = 999999999
	l = f + 4
	if l != 32 {
		f = l
		goto d
	}
	*I(p.Add(a, v(u(c))+12)) = 0
c:
	if e == 4 {
		goto a
	}
	if y&1 == 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(c))+24))
	z = *I(p.Add(a, v(u(c))+8))
	o = 8
	q = 9
	A = base.I32_div_s(z+o, q)
	r = 2
	C = *I(p.Add(a, v(u(c))+12))
	D = base.I32_div_s(C+o, q)
	d = n
e:
	if u(n+A<<(uint(r)%32)+D<<(uint(r)%32)) <= u(d) {
		goto f
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if E == 0 {
		d = d + 4
		goto e
	}
a:
	G = Fn10677(m, l0, e, c+8)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		m.G0 = c + 64
		return G
	}
b:
	return 0
f:
	F = 0
	*B(p.Add(a, v(u(c))+20)) = b(F)
	goto a
}
func Fn10926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, n, x, y, z, A, j, C, o, k, f, D, l, E, g, F i
	var q, G, H, J, K, d, r, s, c, t, w, L, e i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	n = *I(p.Add(a, v(u(l0))+96))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 88, 4)))
	y = base.I32_div_u_s(n, x)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 108, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	j = m.T0[A].(func(*base.Module, i, i, i, i) i)(m, h, l2, l2+n, y)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	o = *I(p.Add(a, v(u(l0))+96))
	if 255 < u(o) {
		goto d
	}
	k = 1
e:
	f = *I(p.Add(a, v(u(l0))+144))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 4)))
	if D != 1 {
		goto f
	}
	l = 0
	if j == l {
		d = l
		goto a
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 1))))
	g = j
g:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+-1+g)), 0, 1))))
	if F == E&255 {
		goto h
	}
	d = g
a:
	r = l3 - k
	if u(d) < u(r) {
		goto i
	}
	s = r
j:
	if u(l3) < u(k) {
		goto k
	}
	c = s
l:
	if l3 != 0 {
		goto m
	}
	e = l1
b:
	if c == 0 {
		goto n
	}
	base.MemoryCopy(m, e, l2, c)
n:
	return e + c
c:
	return 0
d:
	k = 2
	goto e
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 4)))
	J = m.T0[H].(func(*base.Module, i, i, i) i)(m, f, l2, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	d = J
	goto a
h:
	q = g + -1
	if q != 0 {
		g = q
		goto g
	}
	d = l
	goto a
i:
	s = d
	goto j
k:
	c = 0
	goto l
m:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(c)
	t = 1
	w = l1 + t
	if l3 == t {
		e = w
		goto b
	}
	if u(o) < 256 {
		e = w
		goto b
	}
	L = i(u(c) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))) = b(L)
	e = l1 + 2
	goto b
}
func Fn11668(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, f, r, s, g, t, w, x, h, d, e, c, y, z, A, C i
	var D, E, F, j, G, H, k, J, l, n, K, o i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 148, 4)))
	g = m.T0[s].(func(*base.Module, i, i) i)(m, f, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+116))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(h)
	if h != 0 {
		o = 0
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	e = 1010863
	c = 9781312
e:
	y = Fn9478(m, e)
	a = m.M
	if d != y {
		goto c
	}
	z = *I(p.Add(a, u(g)))
	A = *I(p.Add(a, base.MemoryEA(m, 112, 15078284, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	D = m.T0[C].(func(*base.Module, i, i, i, i, i, i) i)(m, 15078284, z, d, e, d, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c+F<<2+-12)), 0, 4)))
	G = Fn9478(m, j)
	a = m.M
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if H != 1 {
		goto f
	}
	k = 0
	*I(p.Add(a, v(u(l1))+12)) = k
	*B(p.Add(a, v(u(l1))+16)) = b(k)
	J = *I(p.Add(a, u(l1)))
	Fn9058(m, J)
	a = m.M
f:
	l = 0
	*B(p.Add(a, v(u(l1))+16)) = b(l)
	*I(p.Add(a, v(u(l1))+12)) = l
	*I(p.Add(a, v(u(l1))+4)) = G
	*I(p.Add(a, u(l1))) = j
	*I(p.Add(a, v(u(l1))+8)) = 15078284
	return l1
a:
	return 0
b:
	return o
d:
	K = 1
	*B(p.Add(a, v(u(l0))+106)) = b(K)
	o = 0
	goto b
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if n != 0 {
		e = n
		c = c + 16
		goto e
	}
	goto d
	goto d
}
func Fn11674(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, s, h, t, w, l, x, f, n, y, z, g, A, C, D i
	var E, F, G, d, H, K, o, e i
	var q j
	r = m.G0
	c = r - 528
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 232, 4)))
	l = m.T0[w].(func(*base.Module, i, i, i) i)(m, h, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	if l != 0 {
		e = 1
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f != 0 {
		goto d
	}
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = n
	y = Fn65686(m, l1, c+12, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 524, 4))) = y
	g = 1
	A = m.G1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A+384)), 0, 4)))
	D = Fn27278(m, C, g, c+12, -1, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		e = g
		goto c
	}
	F = 1
	*B(p.Add(a, v(u(l0))+106)) = b(F)
	e = g
c:
	m.G0 = c + 528
	return e
b:
	return 0
d:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[7]))), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = G
	if f != 2 {
		goto a
	}
	d = *I(p.Add(a, u(l1)))
	if d&3 != 0 {
		goto a
	}
	H = base.I32_rem_u_s(d, i(100))
	if H != 0 {
		goto e
	}
	K = base.I32_rem_u_s(d, i(400))
	if d == 0 {
		goto a
	}
	if K != 0 {
		goto a
	}
e:
	*I(p.Add(a, v(u(l1))+8)) = 29
a:
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 8))) = q
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+20)), 0, 8))) = q
	e = o
	goto c
}
func Fn12000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, s, f, t, g, w, k, x, y, z, A, C, D, E, F, G i
	var K, L, N, O, P, Q, d, R, e, S, T, U, l, V, n, o i
	var q, W i
	var r, X, Y, Z, aa, ab, ac, ad, ae j
	c = 0
	s = m.G0
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = c
	*I(p.Add(a, u(l0))) = 9948048
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))) = b(c)
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(a, v(u(l0))+24)) = X
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 8)))
	*J(p.Add(a, v(u(l0))+32)) = Y
	f = 52
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))) = t
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 8))) = Z
	g = 64
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2+g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 4))) = w
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = aa
	k = 76
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2+k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 4))) = x
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 68, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 8))) = ab
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 4)))
	*I(p.Add(a, v(u(l0))+80)) = y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	*I(p.Add(a, v(u(l0))+88)) = z
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 2))) = h(c)
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 98, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 4))) = c
	*B(p.Add(a, v(u(l0))+98)) = b(A)
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 103, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 103, 1))) = b(C)
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(D)
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(E)
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(F)
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 107, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))) = b(G)
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 1))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 109, 2))) = h(c)
	*B(p.Add(a, v(u(l0))+108)) = b(K)
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 111, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 111, 1))) = b(L)
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = l0
	*I(p.Add(a, v(u(l0))+20)) = N
	*I(p.Add(a, u(l0))) = 9915788
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = O
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 132, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 1))) = b(P)
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 136, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4))) = Q
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 152, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8))) = ad
	d = *I(p.Add(a, v(u(l2))+128))
	if u(d) < 3 {
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn11998(m, R, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+116)) = e
	if e == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+128)) = d
	o = e
e:
	q = d << 2
	if q == 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(l2))+116))
	base.MemoryCopy(m, o, W, q)
a:
	return l0
b:
	*I(p.Add(a, v(u(l0))+128)) = d
	n = l0 + 120
	*I(p.Add(a, v(u(l0))+116)) = n
	if d == 0 {
		goto a
	}
	o = n
	goto e
c:
	T = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = s
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9948048
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if U != 1 {
		goto f
	}
	l = 0
	*I(p.Add(a, v(u(l0))+36)) = l
	*B(p.Add(a, v(u(l0))+40)) = b(l)
	V = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, V)
	a = m.M
	*J(p.Add(a, v(u(l0))+24)) = 0
f:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	return 0
d:
	*I(p.Add(a, v(u(l0))+128)) = 0
	return l0
}
func Fn12171(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, c, x, y, h, z, k, d, l, e, A, C, D, E, F, n i
	var G, o, H, q, K, r i
	var f, s, g, t j
	w = m.G0
	c = w - 16
	m.G0 = c
	x = m.G1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if y != 0 {
		goto c
	}
	t = 0
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = t
	r = 0
e:
	m.G0 = c + 16
	return r
a:
	r = 1
	goto e
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(x+384)), 0, 4)))
	z = *I(p.Add(a, v(u(l0))+116))
	k = 0
	d = k
	f = 0
	l = z
	e = k
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l + d
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	s = Fn9826(m, h, c+12, 0, A, c+11)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8964, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 72, 4)))
	if E != 3 {
		goto h
	}
	F = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(F)
	goto a
b:
	t = g
	goto d
g:
	return 0
h:
	n = *I(p.Add(a, v(u(l0))+116))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n+d)), 0, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(o)
	if o != 0 {
		goto a
	}
	if e == 0 {
		goto i
	}
	H = i(*B(p.Add(a, v(u(l0))+164)))
	if H != base.B2i32(s < f) {
		g = f
		goto j
	}
i:
	g = s
j:
	q = e + 1
	K = *I(p.Add(a, v(u(l0))+128))
	if u(q) < u(K) {
		d = d + 4
		f = g
		l = n
		e = q
		goto f
	}
	goto b
	goto b
}
func Fn12972(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var n, c, f, o, g, q, r, s, t, d, w, h, k, x, y, z i
	var A, C, D, l, E, F i
	var G, H, K, L, e j
	_, _, _, _ = r, w, A, D
	n = m.G0
	c = n - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 7201
	*I(p.Add(a, v(u(c))+16)) = 517868
	*I(p.Add(a, v(u(c))+12)) = 17820852
	f = 17820852
	o = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if o&15 != 0 {
		goto a
	}
	g = 0
	q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(g), base.Ui32(i(10))))
	if q == g {
		goto b
	}
a:
	r = Fn9547(m, f, 0)
	a = m.M
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4)))
	d = *I(p.Add(a, v(u(l0))+220))
	w = base.B2i32(d == 1)
	if d == 1 {
		goto c
	}
	h = 0
d:
	if d == 1 {
		goto e
	}
	k = 0
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = base.I64_extend_i32_u(h)<<32 | base.I64_extend_i32_u(k)
	G = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = G
	x = Fn22958(m, l2, l1, l1, s, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto g
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	D = Fn9550(m, 17820852)
	a = m.M
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6184, 8)))
	*J(p.Add(a, v(u(l0))+208)) = L
	l = i(*B(p.Add(a, v(u(l0))+106)))
	*B(p.Add(a, v(u(l0))+204)) = b(l)
	E = i(*B(p.Add(a, v(u(l0))+216)))
	F = E | 1
	*B(p.Add(a, v(u(l0))+216)) = b(F)
	if l != 0 {
		goto h
	}
	e = K
i:
	*J(p.Add(a, v(u(l0))+168)) = e
	m.G0 = c + 32
	return e
c:
	h = t
	goto d
e:
	k = l0 + 236
	goto f
g:
	z = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	A = Fn12971(m, c+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto j
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
j:
	return 0
h:
	e = 0
	goto i
}
func Fn12973(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var n, c, f, o, g, q, r, s, t, d, w, h, k, x, y, z i
	var A, C, D, l, E, F i
	var G, H, K, L, e j
	_, _, _, _ = r, w, A, D
	n = m.G0
	c = n - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 7201
	*I(p.Add(a, v(u(c))+16)) = 517868
	*I(p.Add(a, v(u(c))+12)) = 17820852
	f = 17820852
	o = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if o&15 != 0 {
		goto a
	}
	g = 0
	q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(g), base.Ui32(i(10))))
	if q == g {
		goto b
	}
a:
	r = Fn9547(m, f, 0)
	a = m.M
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4)))
	d = *I(p.Add(a, v(u(l0))+220))
	w = base.B2i32(d == 1)
	if d == 1 {
		goto c
	}
	h = 0
d:
	if d == 1 {
		goto e
	}
	k = 0
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = base.I64_extend_i32_u(h)<<32 | base.I64_extend_i32_u(k)
	G = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = G
	x = Fn22958(m, l2, l1, l1, s, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto g
	}
	K = j(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	D = Fn9550(m, 17820852)
	a = m.M
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6184, 8)))
	*J(p.Add(a, v(u(l0))+208)) = L
	l = i(*B(p.Add(a, v(u(l0))+106)))
	*B(p.Add(a, v(u(l0))+204)) = b(l)
	E = i(*B(p.Add(a, v(u(l0))+216)))
	F = E | 1
	*B(p.Add(a, v(u(l0))+216)) = b(F)
	if l != 0 {
		goto h
	}
	e = K
i:
	*J(p.Add(a, v(u(l0))+168)) = e
	m.G0 = c + 32
	return e
c:
	h = t
	goto d
e:
	k = l0 + 236
	goto f
g:
	z = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	A = Fn12971(m, c+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto j
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
j:
	return 0
h:
	e = 0
	goto i
}
func Fn12993(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, c, t, w, x, y, z, A, C, h, D, E, g, F, k, G i
	var l, n, H, o, K, L, q, f, r, N, O, P, Q, e i
	var R j
	var S d
	s = m.G0
	c = s - 64
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 84, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	switch x {
	case 0, 1:
		goto c
	case 2:
		goto d
	default:
		e = 0
	case 4:
		goto e
	}
a:
	m.G0 = c + 64
	return e
c:
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 128, 4)))
	S = m.T0[P].(func(*base.Module, i) d)(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	e = base.F64_ne(S, d(0))
	goto a
e:
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = h
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(h)
	*J(p.Add(a, v(u(c))+8)) = 1
	*I(p.Add(a, v(u(c))+24)) = c + 28
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 152, 4)))
	g = m.T0[E].(func(*base.Module, i, i) i)(m, l0, c+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if g == 0 {
		e = h
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	G = *I(p.Add(a, u(g)))
	l = 8
	n = 9
	H = base.I32_div_s(G+l, n)
	o = 2
	K = *I(p.Add(a, v(u(g))+4))
	L = base.I32_div_s(K+l, n)
	q = k + H<<(uint(o)%32) + L<<(uint(o)%32)
	f = k
f:
	r = base.B2i32(u(f) < u(q))
	if u(q) <= u(f) {
		e = r
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if N == 0 {
		f = f + 4
		goto f
	}
	e = r
	goto a
d:
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 132, 4)))
	R = m.T0[A].(func(*base.Module, i) j)(m, l0)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		e = base.B2i32(R != 0)
		goto a
	}
b:
	return 0
}
func Fn13882(m *base.Module, l0 int32) int32 {
	a := m.M
	var aS, b1, l, aT, b2, b3, c, b4, al, b5, G, b6, b7, am, b8, aU i
	var aV, s, an, h, d, b9, aW, ca, aX, q, e, aY, H, t, f, ao i
	var ap, g, aZ, a0, aq, a1, ar, a2, as, cb, cc, a3, a4, a5, a6, a7 i
	var cd, n, a8, o, a9, at, ba, au, ce, bb, bc, av, cf, bd, K, be i
	var cg, aw, ax, ch, r, bf, ay, bg, bh, bi, bj, bk, bl, bm, az, y i
	var U, ci, bn, bo, bp, cj, aA, bq, br, bs, bt, aB, L, bu, ck, aC i
	var aD, V, bv, aE, bw, aF, aG, cl, W, bx, aH, by, bz, bA, bB, bC i
	var bD, aI, N, O, z, bE, bF, cm, cn, bG, bH, X, Y, Z, co, cp i
	var cq, aJ, bI, cr, bJ, cs, ct, aa, cu, ab, ac, cv, cw, cx, bK, bL i
	var bM, P, Q, bN, bO, aK, cy, A, cz, ad, w, aL, aM, cA, C, cB i
	var ae, aN, x, aO, D, bP, cC, aP, E, bQ, cD, af, aQ, cE, bR, bS i
	var R, bT, S, bU, ag, ah, ai, T, cF, bV, bW, cG, aR, bX, cH, bY i
	var bZ, cI, F, cJ, cK, aj, cL, b0, ak i
	var cM j
	_, _ = ci, cj
	aS = 0
	b1 = m.G0
	l = b1 - 64
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4))) = aS
	*I(p.Add(a, v(u(l))+16)) = 9
	*B(p.Add(a, v(u(l))+20)) = b(aS)
	*J(p.Add(a, v(u(l))+8)) = 1
	*I(p.Add(a, v(u(l))+24)) = l + 28
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 152, 4)))
	c = m.T0[b3].(func(*base.Module, i, i) i)(m, aT, l+8)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto k
	}
	al = *I(p.Add(a, v(u(l0))+4))
	if c == 0 {
		aJ = al
		goto l
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 104, 1))))
	if b5 <= G {
		aJ = al
		goto l
	}
	if G < 1 {
		goto v
	}
	b6 = base.I32_div_u_s(G+8, i(9))
	am = b6
w:
	b8 = *I(p.Add(a, v(u(c))+4))
	aU = 8
	aV = 9
	s = base.I32_div_s(b8+aU, aV)
	an = *I(p.Add(a, u(c)))
	h = base.I32_div_s(an+aU, aV)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	switch i(2) {
	case 0:
		goto x
	case 1, 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	default:
		q = 0
	}
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aY = d - h
	H = h + am
	t = base.B2i32(d < H)
	if d < H {
		goto B
	}
	f = G
C:
	if -1 < f+an {
		goto D
	}
	ao = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = ao
	*B(p.Add(a, v(u(c))+12)) = b(ao)
	*J(p.Add(a, u(c))) = 1
	Z = ao
e:
	co = Fn28811(m, c, 30, Z)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto k
	}
	if co != 0 {
		goto m
	}
	cq = *I(p.Add(a, v(u(l0))+4))
	aJ = cq
l:
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 106, 1))))
	if cr != 1 {
		goto E
	}
	if bI&1 != 0 {
		goto m
	}
	bJ = 1
	*B(p.Add(a, v(u(l0))+8)) = b(bJ)
	ak = bJ
f:
	m.G0 = l + 64
	return ak
k:
	return 0
m:
	ak = 0
	goto f
v:
	b7 = base.I32_div_s(G+1, i(9))
	am = b7
	goto w
x:
	q = 10
	goto b
A:
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	if ca != 0 {
		goto F
	}
	aX = 10
G:
	q = aX
	goto b
z:
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	if b9 != 0 {
		goto H
	}
	aW = 0
I:
	q = aW
	goto b
y:
	q = 5
	goto b
H:
	aW = 10
	goto I
F:
	aX = 0
	goto G
D:
	ap = *I(p.Add(a, v(u(c))+16))
	if d < H {
		goto J
	}
	g = am
K:
	if c == c {
		a4 = ap
		goto L
	}
	if g < s {
		goto M
	}
	aZ = g
N:
	a0 = 2
	aq = aZ<<(uint(a0)%32) + h<<(uint(a0)%32)
	if aq < 1 {
		goto O
	}
	a1 = aq + ap
	ar = aq + e + -4
P:
	a2 = -4
	as = a1 + a2
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4))) = cb
	if u(ap) < u(as) {
		a1 = as
		ar = ar + a2
		goto P
	}
O:
	cc = i(*B(p.Add(a, v(u(c))+12)))
	*B(p.Add(a, v(u(c))+12)) = b(cc)
	if d < h {
		goto Q
	}
	a3 = h
R:
	*I(p.Add(a, u(c))) = a3 * 9
	a4 = e
L:
	if g <= s {
		goto S
	}
	if d < H {
		goto T
	}
	a5 = H
U:
	a6 = (a5 - (h + s)) << 2
	if a6 == 0 {
		X = t
		Y = f
		goto g
	}
	a7 = 2
	base.MemoryFill(m, e+h<<(uint(a7)%32)+s<<(uint(a7)%32), i(0), a6)
	X = t
	Y = f
g:
	*I(p.Add(a, v(u(c))+4)) = Y
	Z = X
	goto e
B:
	f = aY * 9
	goto C
J:
	g = aY
	goto K
M:
	aZ = s
	goto N
Q:
	a3 = d
	goto R
S:
	cd = *I(p.Add(a, v(u(c))+4))
	if cd <= f {
		X = t
		Y = f
		goto g
	}
	n = g + h
	a8 = n<<2 + -4
	o = e + a8
	a9 = g * 9
	if f != a9 {
		goto V
	}
	at = a4 + a8
	if q == 5 {
		goto W
	}
	if q != 0 {
		goto c
	}
	ba = s - g
	if ba < 1 {
		goto c
	}
	au = at + ba<<2
X:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if ce != 0 {
		goto h
	}
	bb = au + -4
	if u(bb) <= u(at) {
		goto c
	}
	au = bb
	goto X
T:
	a5 = d
	goto U
d:
	if s <= g {
		goto i
	}
	if u(an+16) < 17 {
		goto Y
	}
	bf = n
Z:
	if f != 0 {
		goto aa
	}
	ay = bf
ab:
	if d <= ay {
		goto i
	}
	bg = 2
	bh = ay << (uint(bg) % 32)
	bi = e + bh
	bj = bi + 4
	bk = d<<(uint(bg)%32) + e
	if u(bk) < u(bj) {
		goto ac
	}
	bl = bk
ad:
	bm = (e^-1-bh+bl)&-4 + 4
	if bm == 0 {
		goto i
	}
	base.MemoryFill(m, bi, i(0), bm)
i:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if 999999999 < az {
		goto ae
	}
	if az != 0 {
		N = r
		O = t
		z = f
		goto a
	}
	aF = r
af:
	if aF == e {
		goto ag
	}
	aG = aF + -4
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	if cl != 0 {
		N = aG
		O = t
		z = f
		goto a
	}
	aF = aG
	goto af
ah:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, u(o))) = ch + 1
	r = o
	goto d
h:
	if 1 <= n {
		goto ah
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 1000000000
	r = o + 4
	goto d
V:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u((a9+(f^-1))<<2+i(k[8]))), 0, 4)))
	K = base.I32_div_s(cf, bd)
	be = 10
	cg = base.I32_div_s(K, be)
	aw = K - cg*be
	if q < aw {
		goto ai
	}
	if q != 5 {
		ax = K
		goto n
	}
	if aw != 5 {
		ax = K
		goto n
	}
ai:
	ax = K + 10
n:
	*I(p.Add(a, u(o))) = (ax - aw) * bd
	r = o
	goto d
c:
	if g != 0-h {
		r = o
		goto d
	}
	av = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = av
	*B(p.Add(a, v(u(c))+12)) = b(av)
	*J(p.Add(a, u(c))) = 1
	Z = av
	goto e
W:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	if 599999999 < bc {
		goto h
	}
	if 99999999 < u(bc+-500000000) {
		goto c
	}
	goto h
Y:
	bf = 1
	goto Z
aa:
	ay = n
	goto ab
ac:
	bl = bj
	goto ad
a:
	bE = *I(p.Add(a, u(c)))
	bF = base.I32_rem_s(bE, i(9))
	if bF == 0 {
		goto o
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(bF<<2+i(k[8]))), 0, 4)))
	if cm < cn {
		goto o
	}
	*I(p.Add(a, u(c))) = bE + 1
o:
	bG = 0
	if bG < z {
		goto aj
	}
	bH = bG
ak:
	X = O
	Y = bH
	goto g
ae:
	*I(p.Add(a, u(r))) = az + -1000000000
	y = r + -4
al:
	if u(y) < u(e) {
		goto am
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ci = base.B2i32(999999998 < U)
	if 999999998 < U {
		goto an
	}
	bn = 1
ao:
	*I(p.Add(a, u(y))) = bn + U
	if 999999998 < U {
		y = y + -4
		goto al
	}
	N = y + 0
	O = t
	z = f
	goto a
am:
	bo = h << 2
	bp = g + -1
	cj = base.B2i32(n < d)
	if n < d {
		goto ap
	}
	aA = bp
aq:
	bq = 0
	if bq < aA {
		goto ar
	}
	br = bq
as:
	bs = br << 2
	bt = e + bo + bs
	if n < d {
		goto at
	}
	aB = 1
au:
	if 1 <= bs+bo {
		goto av
	}
	V = bt
	bv = aB
aw:
	if n < d {
		goto ax
	}
	aE = bp * 9
ay:
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = 1
	bw = *I(p.Add(a, u(c)))
	if bw < d*9 {
		goto az
	}
	N = V
	O = 2
	z = aE
	goto a
an:
	bn = -999999999
	goto ao
ap:
	aA = g
	goto aq
ar:
	br = aA
	goto as
at:
	aB = t
	goto au
av:
	L = bt
	bu = aB
aA:
	if u(e+d<<2) <= u(L) {
		aC = 2
		goto aB
	}
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(L+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = ck
	aC = bu
aB:
	aD = L + -4
	if u(e) < u(aD) {
		L = aD
		bu = aC
		goto aA
	}
	V = aD
	bv = aC
	goto aw
ax:
	aE = f
	goto ay
az:
	*I(p.Add(a, u(c))) = bw + 1
	N = V
	O = bv
	z = aE
	goto a
ag:
	W = 0
	*B(p.Add(a, v(u(c))+12)) = b(W)
	*I(p.Add(a, u(c))) = 1
	if W < f {
		goto aC
	}
	bx = W
aD:
	*I(p.Add(a, v(u(c))+4)) = bx
	if g < 0 {
		aI = W
		goto p
	}
	aH = 0
	by = 2
	bz = n << (uint(by) % 32)
	bA = h << (uint(by) % 32)
	bB = bz - bA
	if u(e-bA+bz) < u(bB) {
		goto aE
	}
	bC = bB
aF:
	bD = bC + 4
	if bD == 0 {
		aI = aH
		goto p
	}
	base.MemoryFill(m, e, i(0), bD)
	aI = aH
p:
	Z = aI
	goto e
aC:
	bx = f
	goto aD
aE:
	bC = aH
	goto aF
aj:
	bH = z
	goto ak
E:
	if bI&1 != 0 {
		goto q
	}
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	if cs != ct {
		goto q
	}
	aa = l0 + 12
	cu = *I(p.Add(a, v(u(c))+4))
	ab = 8
	ac = 9
	cv = base.I32_div_s(cu+ab, ac)
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	cx = base.I32_div_s(cw+ab, ac)
	bK = *I(p.Add(a, u(c)))
	bL = base.I32_div_s(bK+ab, ac)
	bM = 2
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 16, 4)))
	bN = *I(p.Add(a, u(aa)))
	bO = base.I32_div_s(bN+ab, ac)
	aK = Q + bO<<(uint(bM)%32)
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if cy != 0 {
		w = Q
		aL = bO
		goto aG
	}
	if bN < 1 {
		ad = Q
		goto r
	}
	A = Q + 4
aH:
	if u(aK) <= u(A) {
		ad = A
		goto r
	}
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if cz == 0 {
		A = A + 4
		goto aH
	}
	ad = A
r:
	w = ad
	aL = (aK - ad) >> 2
aG:
	aM = P + bL<<(uint(bM)%32)
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if cA != 0 {
		aN = bL
		x = P
		goto aI
	}
	if bK < 1 {
		ae = P
		goto s
	}
	C = P + 4
aJ:
	if u(aM) <= u(C) {
		ae = C
		goto s
	}
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if cB == 0 {
		C = C + 4
		goto aJ
	}
	ae = C
s:
	aN = (aM - ae) >> 2
	x = ae
aI:
	if aN <= aL {
		goto aK
	}
	aR = 1
t:
	bX = aR
aL:
	cH = i(*B(p.Add(a, v(u(aa))+12)))
	if cH == bX {
		goto aM
	}
	bY = -1
aN:
	bZ = bY
aO:
	if bZ == 0 {
		ak = 0
		goto f
	}
q:
	cI = 0
	*B(p.Add(a, v(u(l0))+8)) = b(cI)
	F = l0 + 12
	if F == c {
		goto aP
	}
	cM = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = cM
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4))) = cJ
	cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 1))) = b(cK)
	aj = 20
aQ:
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(c+aj)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(F+aj)), 0, 4))) = cL
	b0 = aj + 4
	if b0 != 56 {
		aj = b0
		goto aQ
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4))) = l0 + 32
aP:
	ak = 1
	goto f
aK:
	if aN != aL {
		goto u
	}
	aO = cx<<2 + -4
aR:
	D = aK + aO
	bP = base.B2i32(u(D) < u(w))
	if u(D) < u(w) {
		goto aS
	}
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if cC == 0 {
		aO = aO + -4
		goto aR
	}
aS:
	aP = cv<<2 + -4
aT:
	E = aM + aP
	bQ = base.B2i32(u(E) < u(x))
	if u(E) < u(x) {
		goto aU
	}
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if cD == 0 {
		aP = aP + -4
		goto aT
	}
aU:
	if u(w) <= u(D) {
		goto aV
	}
	ag = w
	ah = x
	ai = bP
	T = bQ
j:
	if ai != 0 {
		goto aW
	}
	if T != 0 {
		goto u
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bV = ag
	bW = cF
aX:
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 4)))
	aR = base.B2i32(cG < bW)
	goto t
u:
	bX = 0
	goto aL
aW:
	if T != 0 {
		goto aY
	}
	aR = 1
	goto t
aV:
	if u(E) < u(x) {
		ag = w
		ah = x
		ai = bP
		T = bQ
		goto j
	}
	af = w
	aQ = x
aZ:
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	if cE != bR {
		bV = af
		bW = bR
		goto aX
	}
	bS = 4
	R = aQ + bS
	bT = base.B2i32(u(E) < u(R))
	S = af + bS
	bU = base.B2i32(u(D) < u(S))
	if u(D) < u(S) {
		ag = S
		ah = R
		ai = bU
		T = bT
		goto j
	}
	if u(R) <= u(E) {
		af = S
		aQ = R
		goto aZ
	}
	ag = S
	ah = R
	ai = bU
	T = bT
	goto j
aY:
	bZ = 0
	goto aO
aM:
	bY = 1
	goto aN
}
func Fn14811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, h, r, d, j, s, e, f, k, l, n, t, w, c, x, g i
	var y, z, A, b, B, C, D, o i
	q = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if r != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 252, 4)))
	if d == 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if j == 0 {
		goto a
	}
	s = m.G1
	e = d
	f = j
c:
	k = l2
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if n == 0 {
		goto e
	}
	t = Fn9471(m, n, f)
	a = m.M
	if t != 0 {
		k = l
		goto d
	}
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if o != 0 {
		e = e + 4
		f = o
		goto c
	}
a:
	return 0
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(s+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	g = *I(p.Add(a, v(u(c))+4))
	if u(x-g) < 8 {
		goto f
	}
	*I(p.Add(a, v(u(c))+4)) = g + 8
	b = g
g:
	if b != 0 {
		goto h
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4))) = 0
	goto b
f:
	y = Fn52150(m, c, 8)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		b = y
		goto g
	}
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
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = f
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, v(u(l2))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = b
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, v(u(l2))+8)) = D + 1
	goto b
}
func Fn15865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	O := m.M
	var P, a, z, k, A, l, n, Q, B, R, b, o, C, g, D, E i
	var h, q, F, r, G, H, c, d, s, J, t, K, L, w, j, x i
	var y, N, e, f i
	P = m.G0
	a = P - 240
	m.G0 = a
	if l1 == l2 {
		f = l3
		goto a
	}
	if l2 != l3 {
		goto d
	}
	f = l1
a:
	*I(p.Add(O, base.MemoryEA(m, v(u(l0)), 4, 4))) = l3
	*I(p.Add(O, u(l0))) = f
	m.G0 = a + 240
	return
d:
	z = l1 + 232
	if z != l2 {
		goto e
	}
	base.MemoryCopy(m, a+8, l1, i(232))
	k = l3 - l2
	if k == 0 {
		goto f
	}
	base.MemoryCopy(m, l1, z, k)
f:
	A = l1 + k
	base.MemoryCopy(m, A, a+8, i(232))
	f = A
	goto a
e:
	if l2+232 != l3 {
		goto g
	}
	l = l3 + -232
	base.MemoryCopy(m, a+8, l, i(232))
	n = l - l1
	Q = base.I32_div_s(n, i(-232))
	B = l3 + Q*232
	if l == l1 {
		goto c
	}
	if n == 0 {
		goto c
	}
	base.MemoryCopy(m, B, l1, n)
c:
	base.MemoryCopy(m, l1, a+8, i(232))
	f = B
	goto a
g:
	R = m.G0
	b = R - 240
	m.G0 = b
	o = l2 - l1
	C = 232
	g = base.I32_div_s(o, C)
	D = l3 - l2
	E = base.I32_div_s(D, C)
	if g == E {
		goto h
	}
	q = E
	r = g
	h = q
	F = r
i:
	G = base.I32_rem_s(F, h)
	if G != 0 {
		q = G
		r = h
		h = q
		F = r
		goto i
	}
	H = l1 + h*232
j:
	c = H + -232
	base.MemoryCopy(m, b+8, c, i(232))
	s = c + o
	t = c
	d = s
	J = t
k:
	base.MemoryCopy(m, J, d, i(232))
	K = 232
	L = base.I32_div_s(l3-d, K)
	if g < L {
		goto l
	}
	w = l1 + (g-L)*K
m:
	if w != c {
		s = w
		t = d
		d = s
		J = t
		goto k
	}
	base.MemoryCopy(m, d, b+8, i(232))
	if c != l1 {
		H = c
		goto j
	}
	e = l1 + D
b:
	m.G0 = b + 240
	f = e
	goto a
h:
	if l1 == l2 {
		e = l2
		goto b
	}
	if l2 == l3 {
		e = l2
		goto b
	}
	j = 0
n:
	x = l1 + j
	base.MemoryCopy(m, b+8, x, i(232))
	y = l2 + j
	base.MemoryCopy(m, x, y, i(232))
	base.MemoryCopy(m, y, b+8, i(232))
	if x+232 == l2 {
		e = l2
		goto b
	}
	N = 232
	if y+N != l3 {
		j = j + N
		goto n
	}
	e = l2
	goto b
l:
	w = d + o
	goto m
}
func Fn15968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, b, w, e, x, y, c, z, l, n, o, q, f, g, h i
	var A, B, C, r, D, E, F, G, H, J, d, j, k, K i
	s = 0
	t = m.G0
	b = t - 96
	m.G0 = b
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17822460, 4)))
	e = Fn15949(m, w, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 684, 4))) = e
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 724, 4)))
	q = s
	f = e
	g = l2 + 724
	h = y
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 4)))
	r = m.T0[C].(func(*base.Module, i, i) i)(m, l2, l2+20)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if q == 0 {
		d = g
		j = h
		k = r
		goto b
	}
	Fn26325(m, l0, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = g
	j = h
	k = r
b:
	if j != 2 {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if K != 2 {
		goto c
	}
	*I(p.Add(a, u(d))) = 1
c:
	m.G0 = b + 96
	return k
f:
	base.MemoryFill(m, b+12, i(0), i(84))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 756, 4)))
	Fn16014(m, F, b+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(b))) = H
	Fn52178(m, 1524, 0, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = n
	j = o
	k = l
	goto b
d:
	c = Fn26321(m, l0, l1, 7)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 684, 4))) = c
	l = 0
	n = l2 + 724
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 724, 4)))
	if c == l {
		goto f
	}
	q = base.B2i32(c != 0)
	f = c
	g = n
	h = o
	goto e
a:
	return 0
}
func Fn16895(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, q, r, j, s, t, k, e, w, x, y, z, A, C i
	var D, g, d, E, F, G, H, J, K, L, N, O, h, P, Q, R i
	var S, f, T, U, V, W, X, Y, Z, aa, ab, ac, c i
	_ = Y
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if l == 0 {
		goto c
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 1))))
	if n != 0 {
		goto c
	}
	o = Fn13831(m, l1, l0, l0+164)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		c = 1
		goto b
	}
	r = 1
	*B(p.Add(a, v(u(l0))+168)) = b(r)
c:
	j = 1
	s = Fn16660(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		c = j
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 103, 1))))
	if w != 0 {
		g = e
		goto d
	}
	x = *I(p.Add(a, u(e)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 44, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i) i)(m, e, l1, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		c = j
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+116))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	g = D
d:
	d = 1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 544, 4)))
	G = m.T0[F].(func(*base.Module, i, i) i)(m, g, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		c = d
		goto b
	}
	J = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 660, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		c = d
		goto b
	}
	O = *I(p.Add(a, v(u(l0))+116))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 84, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = Fn13322(m, h, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4))) = f
	if f == 0 {
		c = d
		goto b
	}
	U = *I(p.Add(a, v(u(l0))+116))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 664, 4)))
	Y = m.T0[X].(func(*base.Module, i, i) i)(m, f, V)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn16661(m, l0, l1, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		c = d
		goto b
	}
	ac = 1
	*B(p.Add(a, v(u(l0))+103)) = b(ac)
	c = 0
b:
	return c
a:
	return 0
}
func Fn16925(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, o, q, b, r, s, t, w, x, y, z, A, C, D, E i
	var F, G, H, K, e, L, N, f i
	var O, g, P, h, d, k, l j
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if u(o) < 2 {
		goto c
	}
	q = *I(p.Add(a, v(u(l0))+116))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 188, 4)))
	O = m.T0[s].(func(*base.Module, i) j)(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if O&-2305843009213693953 != 0 {
		goto b
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 84, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 2 {
		goto b
	}
	A = *I(p.Add(a, u(b)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 132, 4)))
	g = m.T0[C].(func(*base.Module, i) j)(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8))) = g
	if g < 0 {
		goto b
	}
	E = *I(p.Add(a, u(b)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 244, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto b
	}
	P = *J(p.Add(a, v(u(l0))+224))
	d = P
d:
	N = i(*B(p.Add(a, v(u(l0))+216)))
	if N != 1 {
		l = d
		goto e
	}
	k = 0 - d
	*J(p.Add(a, v(u(l0))+224)) = k
	l = k
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = l
	f = 0
f:
	m.G0 = c + 16
	return f
c:
	h = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8))) = h
	d = h
	goto d
b:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))))
	if K != 0 {
		goto g
	}
	e = 356468
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = e
	Fn52178(m, 1210, 0, c)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		f = 1
		goto f
	}
a:
	return 0
g:
	e = 492514
	goto h
}
func Fn17370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var a, l, n, d, g, f, k i
	var e j
	a = Fn17569(m, l0, l1, l2, l3)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	n = 8
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 98, 1))) = b(n)
	d = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 160, 1))) = b(d)
	*B(p.Add(c, v(u(a))+104)) = b(d)
	*J(p.Add(c, v(u(a))+48)) = 4294967301
	*I(p.Add(c, v(u(a))+44)) = 15078284
	g = 1
	*I(p.Add(c, v(u(a))+80)) = g
	*I(p.Add(c, u(a))) = 9758276
	e = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 176, 8))) = e
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 200, 8))) = e
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 288, 1))) = b(d)
	*I(p.Add(c, v(u(a))+284)) = -1
	*J(p.Add(c, v(u(a))+276)) = e
	*B(p.Add(c, v(u(a))+272)) = b(d)
	*I(p.Add(c, v(u(a))+268)) = d
	f = 15060140
	*I(p.Add(c, v(u(a))+264)) = f
	*J(p.Add(c, v(u(a))+256)) = e
	*B(p.Add(c, v(u(a))+252)) = b(d)
	*I(p.Add(c, v(u(a))+248)) = d
	*I(p.Add(c, v(u(a))+244)) = f
	*J(p.Add(c, v(u(a))+236)) = e
	*J(p.Add(c, v(u(a))+228)) = 12884901889
	*I(p.Add(c, v(u(a))+224)) = f
	*I(p.Add(c, v(u(a))+220)) = d
	*B(p.Add(c, v(u(a))+216)) = b(g)
	k = *I(p.Add(c, v(u(a))+116))
	*I(p.Add(c, v(u(a))+168)) = k
	*J(p.Add(c, base.MemoryEA(m, v(u(a+184)), 0, 8))) = e
	*H(p.Add(c, base.MemoryEA(m, v(u(a+192)), 0, 2))) = h(d)
	*J(p.Add(c, base.MemoryEA(m, v(u(a+208)), 0, 8))) = e
	*I(p.Add(c, v(u(a))+172)) = k + 4
	return a
}
func Fn17402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, c, h, l, n, o, q, r, d, s, t, w, x, y, z, A i
	var C, D, E, F, e, G, H, J, f, K, L, g, N, O, P i
	var Q j
	k = m.G0
	c = k - 32
	m.G0 = c
	h = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(h)
	*B(p.Add(a, v(u(c))+4)) = b(h)
	*I(p.Add(a, u(c))) = 0
	l = Fn17393(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		f = 7
		goto d
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if o != 1 {
		goto g
	}
	q = Fn13797(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = q
d:
	K = i(*B(p.Add(a, v(u(c))+24)))
	if K != 1 {
		goto b
	}
	L = i(*B(p.Add(a, v(u(c))+4)))
	if L&1 != 0 {
		goto b
	}
	g = *I(p.Add(a, u(c)))
	if g == 0 {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	m.T0[O].(func(*base.Module, i))(m, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
b:
	m.G0 = c + 32
	return f
a:
	D = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if E != 1 {
		goto c
	}
	F = i(*B(p.Add(a, v(u(c))+4)))
	if F&1 != 0 {
		goto c
	}
	e = *I(p.Add(a, u(c)))
	if e == 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	m.T0[H].(func(*base.Module, i))(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto e
	}
c:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
e:
	return 0
g:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if d == 0 {
		goto h
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	w = s & (t ^ -1)
	*B(p.Add(a, u(d))) = b(w)
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	A = Fn11111(m, l1, c, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = A
	goto d
h:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if x != 1 {
		goto f
	}
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(y)
	goto f
}
func Fn17414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, w, x, l, y, z, g, A, n, o, C, D, d, E, k, F i
	var G, K, L, q, N, c, r i
	var O, P, e, s, t, Q j
	f = 0
	w = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = O
	x = 12
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+x)), 0, 8))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(l0))+44)) = l
	*B(p.Add(a, v(u(l0))+40)) = b(f)
	*I(p.Add(a, v(u(l0))+36)) = f
	*I(p.Add(a, v(u(l0))+32)) = l
	*I(p.Add(a, v(u(l0))+28)) = f
	e = 0
	*J(p.Add(a, v(u(l0))+20)) = e
	*I(p.Add(a, u(l0))) = 9948048
	y = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(y)
	z = 256
	*H(p.Add(a, v(u(l0))+96)) = h(z)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = e
	g = 1
	*B(p.Add(a, v(u(l0))+76)) = b(g)
	*J(p.Add(a, v(u(l0))+68)) = e
	*B(p.Add(a, v(u(l0))+64)) = b(g)
	*J(p.Add(a, v(u(l0))+56)) = e
	A = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if A&4096 != 0 {
		goto a
	}
	n = 3
b:
	*I(p.Add(a, v(u(l0))+52)) = n
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = s
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = t
	o = 1
	*I(p.Add(a, v(u(l0))+136)) = o
	*B(p.Add(a, v(u(l0))+132)) = b(o)
	*I(p.Add(a, u(l0))) = 9915788
	*I(p.Add(a, v(u(l0))+112)) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = t
	C = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	k = *I(p.Add(a, v(u(d))+4))
	if u(E-k) < 16 {
		goto c
	}
	*I(p.Add(a, v(u(d))+4)) = k + 16
	c = k
d:
	if c != 0 {
		goto e
	}
	r = 0
f:
	*I(p.Add(a, v(u(l0))+128)) = r
	*I(p.Add(a, v(u(l0))+116)) = c
	return l0
a:
	n = g
	goto b
c:
	F = Fn52150(m, d, 16)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		c = F
		goto d
	}
	K = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = w
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9948048
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if L != 1 {
		goto g
	}
	q = 0
	*I(p.Add(a, v(u(l0))+36)) = q
	*B(p.Add(a, v(u(l0))+40)) = b(q)
	N = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, N)
	a = m.M
	*J(p.Add(a, v(u(l0))+24)) = 0
g:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l5
	*I(p.Add(a, v(u(c))+8)) = l4
	*I(p.Add(a, v(u(c))+4)) = l3
	*I(p.Add(a, u(c))) = l2
	r = 4
	goto f
}
func Fn17822(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, n, o, g, q, r, h, s, t, j, k, w, x, l, d i
	var y, z, A, e, C, D, E, b i
	if l1 == l2 {
		b = l1
		goto b
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if 99 < c {
		goto c
	}
	switch c + -83 {
	case 0:
		goto d
	case 1, 2, 3:
		b = l1
		goto b
	case 4:
		goto e
	default:
	}
	if c != 68 {
		b = l1
		goto b
	}
	f = Fn17825(m, l0, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 4)))
	*I(p.Add(a, v(u(f))+80)) = o | 64
	return l1 + 1
b:
	return b
e:
	e = Fn17825(m, l0, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 4)))
	*I(p.Add(a, v(u(e))+80)) = D | 96
	Fn17826(m, e, 95)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	b = l1 + 1
	goto b
f:
	d = Fn17825(m, l0, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 4)))
	*I(p.Add(a, v(u(d))+80)) = z | 96
	Fn17826(m, d, 95)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return l1 + 1
d:
	k = Fn17825(m, l0, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 80, 4)))
	l = 1
	*I(p.Add(a, v(u(k))+80)) = x | l
	return l1 + l
c:
	switch c + -115 {
	case 0:
		goto g
	case 1, 2, 3:
		b = l1
		goto b
	case 4:
		goto f
	default:
	}
	if c != 100 {
		b = l1
		goto b
	}
	g = Fn17825(m, l0, 0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 4)))
		*I(p.Add(a, v(u(g))+80)) = r | 64
		return l1 + 1
	}
a:
	return 0
g:
	h = Fn17825(m, l0, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 80, 4)))
	j = 1
	*I(p.Add(a, v(u(h))+80)) = t | j
	return l1 + j
}
func Fn18736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, c, n, q, o, g, d, h, r, F, s, G, t, w, l, k i
	var x, e, H, y, z, K, L, N, O, P, Q, R, T, U, V, W i
	var X, Y, Z, aa, ab, f, ac, ad, A, ae, af, C, D i
	var ag, ah, ai j
	_ = R
	E = m.G0
	c = E - 16
	m.G0 = c
	n = l1 + 4
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if q != 0 {
		goto f
	}
	l = n
	k = n
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = l
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if x != 0 {
		C = x
		D = 0
		goto g
	}
	e = Fn18759(m, l1, 1, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(y)
	*I(p.Add(a, v(u(c))+4)) = l1
	*I(p.Add(a, u(c))) = e
	z = e + 16
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if K < y {
		goto h
	}
	ag = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = ag
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4))) = L
i:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = ab
	f = e
j:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = ac
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = f
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if A == 0 {
		goto k
	}
	*I(p.Add(a, u(l1))) = A
k:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn13373(m, ae, f)
	a = m.M
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = af + 1
	C = f
	D = 1
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(D)
	*I(p.Add(a, u(l0))) = C
	m.G0 = c + 16
	return
f:
	g = n
	h = q
	o = g
	d = h
e:
	r = d + 16
	F = Fn15126(m, l2, r)
	a = m.M
	if -1 < base.I32_extend8_s(F) {
		goto l
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if s != 0 {
		g = d
		h = s
		o = g
		d = h
		goto e
	}
	l = d
	k = d
	goto a
m:
	l = d
	k = t
	goto a
l:
	G = Fn15126(m, r, l2)
	a = m.M
	if -1 < base.I32_extend8_s(G) {
		l = d
		k = o
		goto a
	}
	t = d + 4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if w != 0 {
		g = t
		h = w
		o = g
		d = h
		goto e
	}
	goto m
d:
	return
h:
	N = *I(p.Add(a, u(l3)))
	O = *I(p.Add(a, v(u(l3))+4))
	Fn7948(m, z, N, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto n
	}
	goto i
b:
	W = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 0
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 4, 1))))
	if X != 1 {
		goto o
	}
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 27, 1))))
	if -1 < Y {
		goto c
	}
	Z = *I(p.Add(a, v(u(e))+16))
	aa = *I(p.Add(a, v(u(e))+24))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
c:
	Fn9058(m, e)
	a = m.M
p:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto d
n:
	Q = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	if Q != 0 {
		m.ExcPending = 1
		goto b
	}
	m.G0 = c
	R = Fn9042(m, i(ah))
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = V
	goto j
o:
	if e == 0 {
		goto p
	}
	goto c
	goto c
}
func Fn18751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, c, n, q, o, g, d, h, r, F, s, G, t, w, l, k i
	var x, e, H, y, z, K, L, N, O, P, Q, R, T, U, V, W i
	var X, Y, Z, aa, ab, f, ac, ad, A, ae, af, C, D i
	var ag, ah, ai j
	_ = R
	E = m.G0
	c = E - 16
	m.G0 = c
	n = l1 + 4
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if q != 0 {
		goto f
	}
	l = n
	k = n
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = l
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if x != 0 {
		C = x
		D = 0
		goto g
	}
	e = Fn18759(m, l1, 1, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(y)
	*I(p.Add(a, v(u(c))+4)) = l1
	*I(p.Add(a, u(c))) = e
	z = e + 16
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if K < y {
		goto h
	}
	ag = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = ag
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4))) = L
i:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = ab
	f = e
j:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = ac
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = f
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if A == 0 {
		goto k
	}
	*I(p.Add(a, u(l1))) = A
k:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn13373(m, ae, f)
	a = m.M
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = af + 1
	C = f
	D = 1
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(D)
	*I(p.Add(a, u(l0))) = C
	m.G0 = c + 16
	return
f:
	g = n
	h = q
	o = g
	d = h
e:
	r = d + 16
	F = Fn15126(m, l2, r)
	a = m.M
	if -1 < base.I32_extend8_s(F) {
		goto l
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if s != 0 {
		g = d
		h = s
		o = g
		d = h
		goto e
	}
	l = d
	k = d
	goto a
m:
	l = d
	k = t
	goto a
l:
	G = Fn15126(m, r, l2)
	a = m.M
	if -1 < base.I32_extend8_s(G) {
		l = d
		k = o
		goto a
	}
	t = d + 4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if w != 0 {
		g = t
		h = w
		o = g
		d = h
		goto e
	}
	goto m
d:
	return
h:
	N = *I(p.Add(a, u(l3)))
	O = *I(p.Add(a, v(u(l3))+4))
	Fn7948(m, z, N, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto n
	}
	goto i
b:
	W = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 0
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 4, 1))))
	if X != 1 {
		goto o
	}
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 27, 1))))
	if -1 < Y {
		goto c
	}
	Z = *I(p.Add(a, v(u(e))+16))
	aa = *I(p.Add(a, v(u(e))+24))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
c:
	Fn9058(m, e)
	a = m.M
p:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto d
n:
	Q = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	if Q != 0 {
		m.ExcPending = 1
		goto b
	}
	m.G0 = c
	R = Fn9042(m, i(ah))
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = V
	goto j
o:
	if e == 0 {
		goto p
	}
	goto c
	goto c
}
func Fn19168(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, w, x, d, n, b, e, o, f, g, q, r, c, y, z, h i
	var j, s, k, l, A, B i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if w != x {
		goto c
	}
	d = *I(p.Add(a, v(u(l1))+4))
	n = *I(p.Add(a, v(u(l1))+8))
	if u(n) <= u(d) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = l0
	l = d + 4
b:
	*I(p.Add(a, v(u(l1))+4)) = l
c:
	return 0
e:
	Fn9770(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn19169(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b = *I(p.Add(a, u(l1)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto f
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto g
	}
	r = f
h:
	if u(g) < 2147483644 {
		goto i
	}
	c = 1073741823
j:
	if c != 0 {
		goto k
	}
	h = 0
l:
	j = h + e
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = l0
	s = j - o<<2
	if e == 0 {
		goto m
	}
	base.MemoryCopy(m, s, b, e)
m:
	*I(p.Add(a, v(u(l1))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l1))+4)) = k
	*I(p.Add(a, u(l1))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
k:
	if 1073741824 <= u(c) {
		goto e
	}
	y = Fn9012(m, c<<2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = y
	goto l
g:
	r = q
	goto h
i:
	c = r
	goto j
a:
	return 0
}
func Fn19449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, c, y, z, A, r, C, D, e, E, F, G, d, g, f, k i
	var l, K, n, L, s, N, O, t, P, Q, o, R, S, T, q i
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
	r = 0
	Fn52178(m, 1582, r, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = r
b:
	m.G0 = c + 32
	return q
d:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 176, D, 9685386)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if e == 0 {
		q = e
		goto b
	}
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = w
	F = *I(p.Add(a, v(u(l3))+20))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	d = 2
	g = F + G<<(uint(d)%32)
	f = *I(p.Add(a, v(u(l3))+24))
	k = 6
	l = 67108860
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(f)>>(uint(k)%32))&l)), 0, 4)))
	n = 255
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+f&n<<(uint(d)%32))), 0, 4)))
	s = f + 1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(s)>>(uint(k)%32))&l)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+s&n<<(uint(d)%32))), 0, 4)))
	t = f + d
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(t)>>(uint(k)%32))&l)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+t&n<<(uint(d)%32))), 0, 4)))
	o = Fn19406(m, e, c+16, L, O, Q)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		S = 0
		*H(p.Add(a, base.MemoryEA(m, v(u(o)), 160, 2))) = h(S)
		*I(p.Add(a, u(o))) = 9808828
		T = 12
		*B(p.Add(a, v(u(o))+98)) = b(T)
		q = e
		goto b
	}
a:
	return 0
}
func Fn19641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, c, x, y, z, q, A, C, e, D, E, F, d, g, f, h i
	var k, G, l, H, r, K, L, s, N, O, n, P, Q, R, o i
	var t j
	w = m.G0
	c = w - 32
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	z = *I(p.Add(a, v(u(l3))+24))
	if y-z == 3 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = x
	q = 0
	Fn52178(m, 1582, q, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = q
b:
	m.G0 = c + 32
	return o
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 160, C, 9685386)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e == 0 {
		o = e
		goto b
	}
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = t
	E = *I(p.Add(a, v(u(l3))+20))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	d = 2
	g = E + F<<(uint(d)%32)
	f = *I(p.Add(a, v(u(l3))+24))
	h = 6
	k = 67108860
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(f)>>(uint(h)%32))&k)), 0, 4)))
	l = 255
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+f&l<<(uint(d)%32))), 0, 4)))
	r = f + 1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(r)>>(uint(h)%32))&k)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+r&l<<(uint(d)%32))), 0, 4)))
	s = f + d
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(s)>>(uint(h)%32))&k)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+s&l<<(uint(d)%32))), 0, 4)))
	n = Fn19406(m, e, c+16, H, L, O)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		Q = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(n)), 105, 1))) = b(Q)
		*I(p.Add(a, u(n))) = 9814376
		R = 11
		*B(p.Add(a, v(u(n))+98)) = b(R)
		o = e
		goto b
	}
a:
	return 0
}
func Fn19650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var g, s, k, e j
	var a, l, n, t, o, w, d, q, f, r i
	g = 0
	a = Fn12992(m, l0, l1)
	c = m.M
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 144, 8))) = g
	l = 1
	*I(p.Add(c, v(u(a))+136)) = l
	*B(p.Add(c, v(u(a))+132)) = b(l)
	*I(p.Add(c, v(u(a))+128)) = 2
	n = 0
	*I(p.Add(c, v(u(a))+112)) = n
	*I(p.Add(c, v(u(a))+124)) = l3
	*I(p.Add(c, v(u(a))+120)) = l2
	t = 8
	*B(p.Add(c, v(u(a))+98)) = b(t)
	*I(p.Add(c, u(a))) = 9918340
	*B(p.Add(c, v(u(a))+104)) = b(n)
	*J(p.Add(c, v(u(a))+48)) = 4294967301
	*I(p.Add(c, v(u(a))+44)) = 15078284
	*I(p.Add(c, v(u(a))+116)) = a + 120
	*J(p.Add(c, base.MemoryEA(m, v(u(a+152)), 0, 8))) = g
	s = j(*U(p.Add(c, base.MemoryEA(m, 88, 15078284, 4))))
	k = s * 21
	if base.I32_wrap_i64(j(v(k)>>32)) != 0 {
		o = -1
	} else {
		o = base.I32_wrap_i64(k)
	}
	*I(p.Add(c, v(u(a))+80)) = o
	w = 8
	*B(p.Add(c, v(u(a))+98)) = b(w)
	d = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 160, 1))) = b(d)
	*B(p.Add(c, v(u(a))+104)) = b(d)
	*J(p.Add(c, v(u(a))+48)) = 4294967301
	*I(p.Add(c, v(u(a))+44)) = 15078284
	q = 1
	*I(p.Add(c, v(u(a))+80)) = q
	*I(p.Add(c, u(a))) = 9758276
	e = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 176, 8))) = e
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 200, 8))) = e
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 288, 1))) = b(d)
	*I(p.Add(c, v(u(a))+284)) = -1
	*J(p.Add(c, v(u(a))+276)) = e
	*B(p.Add(c, v(u(a))+272)) = b(d)
	*I(p.Add(c, v(u(a))+268)) = d
	f = 15060140
	*I(p.Add(c, v(u(a))+264)) = f
	*J(p.Add(c, v(u(a))+256)) = e
	*B(p.Add(c, v(u(a))+252)) = b(d)
	*I(p.Add(c, v(u(a))+248)) = d
	*I(p.Add(c, v(u(a))+244)) = f
	*J(p.Add(c, v(u(a))+236)) = e
	*J(p.Add(c, v(u(a))+228)) = 12884901889
	*I(p.Add(c, v(u(a))+224)) = f
	*I(p.Add(c, v(u(a))+220)) = d
	*B(p.Add(c, v(u(a))+216)) = b(q)
	r = *I(p.Add(c, v(u(a))+116))
	*I(p.Add(c, v(u(a))+168)) = r
	*J(p.Add(c, base.MemoryEA(m, v(u(a+184)), 0, 8))) = e
	*H(p.Add(c, base.MemoryEA(m, v(u(a+192)), 0, 2))) = h(d)
	*J(p.Add(c, base.MemoryEA(m, v(u(a+208)), 0, 8))) = e
	*I(p.Add(c, v(u(a))+172)) = r + 4
	return a
}
func Fn19727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, C, n, o, q, D, E, c, F, r, G, K, s, t, L i
	var N, O, w, f, P, Q, g, R, x, k, S, l i
	var e, T, U, y, z j
	A = m.G0
	d = A - 32
	m.G0 = d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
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
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = C
	q = 0
	Fn52178(m, 1582, q, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	l = q
c:
	m.G0 = d + 32
	return l
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, E, 9685386)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if c == 0 {
		l = c
		goto c
	}
	r = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	G = *I(p.Add(a, v(u(l3))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	t = *I(p.Add(a, v(u(l3))+24))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(G+K<<(uint(s)%32)+i(u(t)>>6)&67108860)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+t&255<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	T = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = T
	O = 12
	U = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	w = 15060140
	*I(p.Add(a, v(u(c))+44)) = w
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = w
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	P = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(P)
	Q = 256
	*H(p.Add(a, v(u(c))+96)) = h(Q)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
	*J(p.Add(a, v(u(c))+56)) = e
	R = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if R&4096 != 0 {
		goto e
	}
	x = 3
f:
	*I(p.Add(a, v(u(c))+52)) = x
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = y
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = z
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = N
	S = 11
	*B(p.Add(a, v(u(c))+98)) = b(S)
	*I(p.Add(a, u(c))) = 9809604
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = z
	l = c
	goto c
b:
	return 0
e:
	x = g
	goto f
}
func Fn20675(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, A, c, B, k, l, f, C, g, D, d, E, e, n, h i
	var o, F, q, G, r, H, J, s, t, w, x, y, K, z i
	_, _ = A, E
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	A = base.B2i32(b < 0)
	if b < 0 {
		goto b
	}
	c = b
c:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < b {
		goto d
	}
	k = B
e:
	if c != k {
		goto a
	}
	l = 1
	if c < l {
		goto a
	}
	f = Fn52206(m, c<<3, 16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto f
	}
	if f == 0 {
		z = l
		goto g
	}
	g = 0
	D = *I(p.Add(a, v(u(l0))+12))
	d = *I(p.Add(a, v(u(l0))+4))
	E = base.B2i32(d < g)
	if d < g {
		goto h
	}
	e = d
i:
	if e == 0 {
		goto j
	}
	n = l0 + 8
	h = g
	o = e
k:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if d < g {
		goto l
	}
	q = n
m:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+h)), 0, 4))) = G
	r = o + -1
	if r != 0 {
		h = h + 4
		o = r
		goto k
	}
j:
	if -1 < d {
		goto n
	}
	H = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, H)
	a = m.M
n:
	*I(p.Add(a, v(u(l0))+16)) = c << 1
	*I(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, v(u(l0))+4)) = -1
	w = e
	x = f + e<<2
o:
	*I(p.Add(a, v(u(l0))+12)) = w + 1
	y = x
p:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = K
	z = 0
g:
	return z
a:
	J = *I(p.Add(a, v(u(l0))+8))
	if b < 0 {
		goto q
	}
	s = l0 + 8
r:
	t = s + c<<2
	if b < 0 {
		w = j
		x = t
		goto o
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
	y = t
	goto p
b:
	c = j
	goto c
d:
	k = 16
	goto e
f:
	return 0
h:
	e = D
	goto i
l:
	q = F
	goto m
q:
	s = J
	goto r
}
func Fn20860(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, d, b, o, j, q, r, s, t, w, g, x, y, z, A, B i
	var k, l, e, C, h, D, E, F, c, f i
	n = m.G0
	d = n - 16
	m.G0 = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 46
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1084, 4)))
	if o == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 886021
	j = 0
	Fn52178(m, 1314, j, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = j
b:
	m.G0 = d + 16
	return f
c:
	r = *I(p.Add(a, v(u(b))+512))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	*I(p.Add(a, v(u(b))+512)) = r | s
	t = *I(p.Add(a, v(u(b))+516))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	*I(p.Add(a, v(u(b))+516)) = t | w
	g = 0
	x = *I(p.Add(a, v(u(b))+76))
	y = *I(p.Add(a, v(u(l0))+216))
	z = Fn25499(m, x, l1, y, 1, g, 3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		f = g
		goto b
	}
	B = *I(p.Add(a, v(u(l1))+1024))
	k = 24
	l = l0 + k
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 1048, 4))) = l
	e = *I(p.Add(a, v(u(l1))+12))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	h = *I(p.Add(a, v(u(e))+4))
	if u(C-h) < u(k) {
		goto d
	}
	*I(p.Add(a, v(u(e))+4)) = h + 24
	c = h
e:
	if c == 0 {
		f = g
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l
	*I(p.Add(a, v(u(c))+12)) = 0
	*J(p.Add(a, v(u(c))+4)) = 281474976710656
	*I(p.Add(a, u(c))) = 10280616
	f = c
	goto b
a:
	return 0
d:
	D = Fn52150(m, e, 24)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		c = D
		goto e
	}
	m.ExcPending = 0
	m.G0 = d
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
func Fn21474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, o, q, g, e, h, r, s, c, t, w, x, y, z i
	var A, d, B, f, C, D, E, b, F, G, H, j i
	k = m.G0
	if l2 == 0 {
		goto a
	}
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 160, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+l1*112)), 52, 4)))
	g = l2
	e = q
c:
	h = *I(p.Add(a, v(u(l0))+20))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	c = m.T0[s].(func(*base.Module, i) i)(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = Fn11142(m, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if u(B-f) < 8 {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = f + 8
	b = f
e:
	if b != 0 {
		goto f
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = 0
	return 1
a:
	return 0
b:
	return 0
d:
	C = Fn52150(m, d, 8)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		b = C
		goto e
	}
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
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = y
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4)))
	*I(p.Add(a, v(u(c))+288)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = b
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4)))
	*I(p.Add(a, v(u(c))+292)) = H + 1
	j = g + -1
	if j != 0 {
		g = j
		e = e + 24
		goto c
	}
	goto a
	goto a
}
func Fn22235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, e, f, g, h, k, l, n, o, q, r, s, t, w, x, y i
	var z, A, C, D, E, F, G i
	var c, H j
	_, _, _, _ = f, h, l, o
	d = l6
	e = m.G0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = c
	f = Fn9696(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn9696(m, l0+12, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+24)) = l3
	l = Fn9696(m, l0+32, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn9696(m, l0+44, l5)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 1))) = b(d)
		return l0
	}
a:
	r = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 55, 1))))
	if -1 < s {
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+44))
	w = *I(p.Add(a, v(u(l0))+52))
	Fn9018(m, t, w&2147483647)
	a = m.M
b:
	x = i(*S(p.Add(a, v(u(l0))+43)))
	if -1 < x {
		goto c
	}
	y = *I(p.Add(a, v(u(l0))+32))
	z = *I(p.Add(a, v(u(l0))+40))
	Fn9018(m, y, z&2147483647)
	a = m.M
c:
	A = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < A {
		goto d
	}
	C = *I(p.Add(a, v(u(l0))+12))
	D = *I(p.Add(a, v(u(l0))+20))
	Fn9018(m, C, D&2147483647)
	a = m.M
d:
	E = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < E {
		goto e
	}
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
e:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	return 0
}
func Fn22351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var L, ah, c, ai, q, aj, ak, N, d, al, O, P, r, s, Q, R i
	var t, w, S, x, y, z, T, U, f, e, k, V, A, W, X, Y i
	var Z, C, l, aa, j, D, n, E, ab, ac, F, ad, o, G, J, am i
	var an, ao, ap, aq, g, ae, af, ar, ag, as, at, K i
	_ = ap
	L = l1
	ah = m.G0
	c = ah - 1072
	m.G0 = c
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if ai != 0 {
		goto g
	}
	q = 0
	if l4 == q {
		K = q
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l2
	*I(p.Add(a, u(c))) = L
	Fn52183(m, 1, 61, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	K = q
c:
	m.G0 = c + 1072
	return K
g:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 2))) = h(L)
	if l5&512 != 0 {
		goto h
	}
	J = c + 16 | 2
i:
	am = 0
	an = Fn9478(m, l2)
	a = m.M
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ap = Fn25227(m, c+544, 512, l6, l2, an, ao, c+1068)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	g = am
j:
	ae = J + g
	if g == 511 {
		goto k
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+544+g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))) = b(af)
	if af != 0 {
		g = g + 1
		goto j
	}
l:
	ag = c + 16
	as = Fn28740(m, l0, 255, 9359917, 0, ag, J-ag+g)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		K = as
		goto c
	}
d:
	return 0
h:
	ak = 35
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 18, 1))) = b(ak)
	N = 3
	d = c + 16 | N
	if (l3^d)&N == 0 {
		goto m
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	j = d
	D = l3
	n = al
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(n)
	if n&255 != 0 {
		goto n
	}
	G = j
f:
	J = G
	goto i
b:
	G = o
	goto f
m:
	if l3&3 == 0 {
		f = d
		e = l3
		goto a
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(O)
	if O != 0 {
		goto o
	}
	G = d
	goto f
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	V = -2139062144
	if (16843008-k|k)&V != V {
		j = f
		D = e
		n = k
		goto e
	}
	A = f
	W = e
	X = k
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = X
	Y = 4
	Z = A + Y
	C = W + Y
	l = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aa = -2139062144
	if (16843008-l|l)&aa == aa {
		A = Z
		W = C
		X = l
		goto p
	}
	j = Z
	D = C
	n = l
	goto e
o:
	P = 1
	r = d + P
	s = l3 + P
	if s&3 == 0 {
		f = r
		e = s
		goto a
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(Q)
	if Q == 0 {
		o = r
		goto b
	}
	R = 2
	t = d + R
	w = l3 + R
	if w&3 == 0 {
		f = t
		e = w
		goto a
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(S)
	if S == 0 {
		o = t
		goto b
	}
	x = 3
	y = d + x
	z = l3 + x
	if z&x == 0 {
		f = y
		e = z
		goto a
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(T)
	if T == 0 {
		o = y
		goto b
	}
	U = 4
	f = d + U
	e = l3 + U
	goto a
n:
	E = D + 1
	ab = j
q:
	ac = 1
	F = ab + ac
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(ad)
	if ad != 0 {
		E = E + ac
		ab = F
		goto q
	}
	o = F
	goto b
k:
	ar = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))) = b(ar)
	goto l
}
func Fn22503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, q, r, s, e, f, c, g, h, t, w, x, y, z, A, d i
	var B, C, k, D, l, E, F, G, H, K, n, L, N, O, P, Q i
	var R, b i
	var S, T, U, V j
	_ = G
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 116, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 12 {
		goto d
	}
	e = l2 + 164
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	g = 0
	h = base.B2i32(c != g)
	if c == g {
		b = h
		goto b
	}
	t = Fn22503(m, l0, l1, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		e = f
		goto e
	}
	b = h
b:
	return b
d:
	x = *I(p.Add(a, u(l2)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 188, 4)))
	S = m.T0[y].(func(*base.Module, i) j)(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 4)))
	T = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 48, 8)))
	if base.B2i32(S&T == 0) == 0 {
		goto f
	}
	return 0
a:
	return 0
f:
	d = 0
	B = *I(p.Add(a, u(l2)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 672, 4)))
	k = m.T0[C].(func(*base.Module, i) i)(m, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	switch k + -4 {
	case 0, 1:
		goto g
	case 2, 3:
		l = d
		goto c
	default:
	}
	if k != 17 {
		b = d
		goto b
	}
h:
	P = *I(p.Add(a, u(l2)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 132, 4)))
	V = m.T0[Q].(func(*base.Module, i) j)(m, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	b = base.B2i32(V == 0)
	goto b
c:
	E = *I(p.Add(a, u(l2)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 668, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 116, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 188, 4)))
	U = m.T0[N].(func(*base.Module, i) j)(m, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if l0 == l^base.B2i32(U&-2305843009213693953 != 0) {
		b = d
		goto b
	}
	goto h
g:
	l = 1
	goto c
}
func Fn22681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, b, h, z, l, A, e, c, f, B, C, D, E, F, n, G i
	var o, H, q, K, r, L, s, N, t, O, P, w, d, Q, R, x i
	var S, g i
	var T j
	_ = D
	y = m.G0
	b = y - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l0
	if l0 != 0 {
		goto f
	}
	g = 0
c:
	m.G0 = b + 48
	return g
f:
	h = b + 28
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = h
	Fn22682(m, b+40, 17901984, h, 9958345, b+36, b+35)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	l = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	c = *I(p.Add(a, v(u(b))+28))
	if l < c {
		goto g
	}
	if e == 0 {
		g = l
		goto c
	}
	f = 0
	B = m.G1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B+384)), 0, 4)))
	D = Fn24115(m, C, e, f, f, f, f)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		g = f
		goto c
	}
b:
	return 0
g:
	if e != 0 {
		goto h
	}
	if 31 < u(c) {
		goto i
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c<<2)), 11534864, 4)))
	d = F
a:
	*I(p.Add(a, u(b))) = d
	Fn52178(m, 1139, 0, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
d:
	g = 1
	goto c
h:
	if l1 == 0 {
		goto e
	}
	if e != 3688 {
		goto e
	}
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(b))+16)) = T
	Fn52178(m, 3688, 0, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto d
i:
	n = c + 128
	if !(8 < u(n)) {
		G = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2)), 11534992, 4)))
		d = G
		goto a
	}
	o = c + -65536
	if !(34 < u(o)) {
		H = *I(p.Add(a, base.MemoryEA(m, v(u(o<<2)), 11535040, 4)))
		d = H
		goto a
	}
	q = c + -65792
	if !(32 < u(q)) {
		K = *I(p.Add(a, base.MemoryEA(m, v(u(q<<2)), 11535184, 4)))
		d = K
		goto a
	}
	r = c + -66048
	if !(13 < u(r)) {
		L = *I(p.Add(a, base.MemoryEA(m, v(u(r<<2)), 11535328, 4)))
		d = L
		goto a
	}
	s = c + -66304
	if !(21 < u(s)) {
		N = *I(p.Add(a, base.MemoryEA(m, v(u(s<<2)), 11535392, 4)))
		d = N
		goto a
	}
	t = c + -66560
	if !(8 < u(t)) {
		O = *I(p.Add(a, base.MemoryEA(m, v(u(t<<2)), 11535488, 4)))
		d = O
		goto a
	}
	if c&-2 != 66816 {
		w = 568652
		goto j
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c<<2+i(k[9]))), 0, 4)))
	w = P
j:
	d = w
	goto a
e:
	x = 0
	Fn52178(m, e, x, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn22950(m *base.Module) {
	a := m.M
	var E, e, j, b, l, F, G, H, n, o, q, f, r, c, s, J i
	var K, L, t, w, x, g, y, d, z, N, O, P, A, B, Q, C i
	var h, R, T, U, D i
	E = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17902172, 4)))
	if e == E {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if j == 0 {
		goto b
	}
	b = j
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < F {
		goto d
	}
	G = *I(p.Add(a, v(u(b))+8))
	H = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, G, H&2147483647)
	a = m.M
d:
	Fn9058(m, b)
	a = m.M
	if l != 0 {
		b = l
		goto c
	}
b:
	n = *I(p.Add(a, u(e)))
	o = 0
	*I(p.Add(a, u(e))) = o
	if n == o {
		goto e
	}
	Fn9058(m, n)
	a = m.M
e:
	Fn9018(m, e, 44)
	a = m.M
a:
	q = 0
	*I(p.Add(a, k[10])) = q
	f = *I(p.Add(a, k[11]))
	if f == q {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if r == 0 {
		goto g
	}
	c = r
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < J {
		goto i
	}
	K = *I(p.Add(a, v(u(c))+8))
	L = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, K, L&2147483647)
	a = m.M
i:
	Fn9058(m, c)
	a = m.M
	if s != 0 {
		c = s
		goto h
	}
g:
	t = *I(p.Add(a, u(f)))
	w = 0
	*I(p.Add(a, u(f))) = w
	if t == w {
		goto j
	}
	Fn9058(m, t)
	a = m.M
j:
	Fn9018(m, f, 44)
	a = m.M
f:
	x = 0
	*I(p.Add(a, k[11])) = x
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17902176, 4)))
	if g == x {
		goto k
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if y == 0 {
		goto l
	}
	d = y
m:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 19, 1))))
	if -1 < N {
		goto n
	}
	O = *I(p.Add(a, v(u(d))+8))
	P = *I(p.Add(a, v(u(d))+16))
	Fn9018(m, O, P&2147483647)
	a = m.M
n:
	Fn9058(m, d)
	a = m.M
	if z != 0 {
		d = z
		goto m
	}
l:
	A = *I(p.Add(a, u(g)))
	B = 0
	*I(p.Add(a, u(g))) = B
	if A == B {
		goto o
	}
	Fn9058(m, A)
	a = m.M
o:
	Fn9018(m, g, 44)
	a = m.M
k:
	Q = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 17902200, 4)))
	if C == Q {
		goto p
	}
	h = C
q:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	m.T0[T].(func(*base.Module, i))(m, h)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto r
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if D != 0 {
		h = D
		goto q
	}
p:
	return
r:
	return
}
func Fn22964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, L, c, d, l, y, z, n, N, o, O, P, Q, R, A, S i
	var q, f, g, T, k, C, V, W, X, r, s, t, Y, D, Z, w i
	var aa, ab, ac, E, F, ad, G i
	var e, ae, K, af j
	_, _, _ = N, P, aa
	x = 0
	L = m.G0
	c = L - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4))) = l2
	*B(p.Add(a, v(u(l0))+12)) = b(x)
	*B(p.Add(a, v(u(l0))+4)) = b(x)
	*I(p.Add(a, u(l0))) = 1
	d = l0 + 16
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if l != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+236)) = 0
	y = base.I32_wrap_i64(j(v(e) >> 32))
	z = 217
	if u(y) < u(z) {
		goto c
	}
	n = z
d:
	N = Fn9466(m, d, base.I32_wrap_i64(e), n)
	a = m.M
	o = d + n
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(O)
	if v(e) < 936302870528 {
		goto a
	}
	P = 0
	Q = i(*H(p.Add(a, base.MemoryEA(m, 0, 1378229, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(o+-3)), 0, 2))) = h(Q)
	R = i(*B(p.Add(a, base.MemoryEA(m, 0, 1378231, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o+-1)), 0, 1))) = b(R)
a:
	m.G0 = c + 32
	return l0
b:
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = u(e)
	ae = j(v(e) >> 32)
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = u(ae)
	K = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = K
	*J(p.Add(a, v(u(c))+8)) = K
	af = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(c))) = af
	A = c + 8
	S = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	f = 217
	if u(q) < u(f) {
		goto e
	}
	g = f
f:
	T = Fn9482(m, d, S, g)
	a = m.M
	k = T + g
	if u(f) < u(q) {
		goto g
	}
	C = f - g
	if 2 < u(C) {
		goto h
	}
g:
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(V)
	w = k
i:
	aa = 0
	ab = i(*H(p.Add(a, base.MemoryEA(m, 0, 1378229, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(w+-3)), 0, 2))) = h(ab)
	ac = i(*B(p.Add(a, base.MemoryEA(m, 0, 1378231, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(w+-1)), 0, 1))) = b(ac)
j:
	if 192 < u(l) {
		goto k
	}
	*I(p.Add(a, v(u(l0))+236)) = l
	goto a
c:
	n = y
	goto d
e:
	g = q
	goto f
h:
	W = 46
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(W)
	X = *I(p.Add(a, u(c)))
	r = *I(p.Add(a, v(u(c))+4))
	s = C + -1
	if u(r) < u(s) {
		goto l
	}
	t = s
m:
	Y = Fn9482(m, k+1, X, t)
	a = m.M
	D = Y + t
	Z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(Z)
	if u(r) <= u(s) {
		goto j
	}
	w = D
	goto i
l:
	t = r
	goto m
k:
	E = 46
	F = Fn9470(m, d, E)
	a = m.M
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if ad == E {
		goto n
	}
	G = 0
o:
	*I(p.Add(a, v(u(l0))+236)) = G - d
	goto a
n:
	G = F
	goto o
}
func Fn23014(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, k, l, n, o, d, q, r, s, t, w, x, e i
	var y, z, A, C, D, E, F, G, H, K, L, N, O, P, Q, R i
	var T i
	var U j
	f = m.G0
	c = f - 16
	m.G0 = c
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if g != 1 {
		goto b
	}
	h = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4276, 1))) = b(h)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
	k = *I(p.Add(a, v(u(l1))+1948))
	Fn16133(m, c, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, u(c)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if o < 0 {
		goto c
	}
	d = c
d:
	q = *I(p.Add(a, v(u(l1))+12))
	r = Fn9478(m, d)
	a = m.M
	s = Fn52155(m, q, d, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = s
	w = *I(p.Add(a, u(c)))
	x = i(*S(p.Add(a, v(u(c))+11)))
	if x < 0 {
		goto e
	}
	e = c
f:
	y = *I(p.Add(a, v(u(l1))+12))
	z = Fn9478(m, e)
	a = m.M
	A = Fn52155(m, y, e, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = A
	H = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < H {
		goto b
	}
	K = *I(p.Add(a, u(c)))
	L = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
b:
	N = *I(p.Add(a, v(u(l0))+4))
	O = *I(p.Add(a, v(u(l0))+8))
	P = *I(p.Add(a, v(u(l0))+12))
	Q = i(*B(p.Add(a, v(u(l0))+16)))
	R = Fn16142(m, l1, N, O, P, Q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto g
	}
	m.G0 = c + 16
	return R
a:
	D = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < E {
		goto h
	}
	F = *I(p.Add(a, u(c)))
	G = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
g:
	return 0
c:
	d = n
	goto d
e:
	e = w
	goto f
}
func Fn23438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, d, k, f, l, n, o, b, q, r, e, s, g, t, w, x i
	var c, y, z, A i
	var B j
	h = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if u(k-f) < 24 {
		goto c
	}
	*I(p.Add(a, v(u(d))+4)) = f + 24
	b = f
d:
	if b == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, v(u(b))+12)) = 0
	*I(p.Add(a, v(u(b))+8)) = l3
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, u(b))) = B
	q = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+380)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	g = *I(p.Add(a, v(u(e))+4))
	if u(s-g) < 8 {
		goto e
	}
	*I(p.Add(a, v(u(e))+4)) = g + 8
	c = g
f:
	if c == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = b
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	*I(p.Add(a, u(c))) = y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	if z != l0+112 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+116)) = c
g:
	*I(p.Add(a, v(u(l0))+112)) = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	*I(p.Add(a, v(u(l0))+120)) = A + 1
a:
	return b
c:
	l = Fn52150(m, d, 24)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = l
		goto d
	}
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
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
e:
	t = Fn52150(m, e, 8)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		c = t
		goto f
	}
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn23458(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, f, k, g, l, n, o, c, d, q, r, s, t, w, x, y i
	var z, A i
	var e j
	_ = z
	h = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	g = *I(p.Add(a, v(u(f))+4))
	if u(k-g) < 200 {
		goto d
	}
	*I(p.Add(a, v(u(f))+4)) = g + 200
	c = g
e:
	if c == 0 {
		goto b
	}
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(d)
	*I(p.Add(a, v(u(c))+28)) = l2
	*I(p.Add(a, v(u(c))+24)) = d
	e = 0
	*J(p.Add(a, v(u(c))+16)) = e
	*I(p.Add(a, v(u(c))+12)) = l1
	*B(p.Add(a, v(u(c))+4)) = b(d)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4584, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+116)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+124)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+188)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+196)), 0, 4))) = d
	*B(p.Add(a, v(u(c))+33)) = b(base.B2i32(q != d))
	r = Fn23459(m, c, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
	t = Fn23460(m, c, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto c
	}
	x = Fn23461(m, c, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto c
	}
	return c
d:
	l = Fn52150(m, f, 200)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		c = l
		goto e
	}
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	return 0
c:
	z = Fn23455(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23708(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, f, g, c, w, h, e, j, k, l, n, d, o, q, x, r i
	var s, y, z, A, C, D, E, F, G, H, J i
	_, _ = w, x
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 1))))
	if t != 1 {
		goto c
	}
	f = *I(p.Add(a, v(u(l0))+12))
	g = l0 + 12
	c = *I(p.Add(a, v(u(l0))+8))
	w = base.B2i32(c < 0)
	if c < 0 {
		goto d
	}
	h = g
e:
	e = *I(p.Add(a, v(u(l0))+16))
	if c < 0 {
		goto f
	}
	j = c
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h+j<<2+-4)), 0, 4)))
	if c < 0 {
		goto h
	}
	l = c + -1
	*I(p.Add(a, v(u(l0))+8)) = l
	d = l
	o = e
i:
	*I(p.Add(a, v(u(l0))+52)) = l1
	switch k + -2 {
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
	}
a:
	*I(p.Add(a, v(u(l0))+44)) = k
c:
	return
d:
	h = f
	goto e
f:
	j = e
	goto g
h:
	n = e + -1
	*I(p.Add(a, v(u(l0))+16)) = n
	d = c
	o = n
	goto i
n:
	H = *I(p.Add(a, v(u(l0))+44))
	if H == 3 {
		goto a
	}
	J = 0
	*B(p.Add(a, v(u(l0))+56)) = b(J)
	goto a
m:
	F = *I(p.Add(a, v(u(l0))+44))
	if F == 2 {
		goto a
	}
	G = 0
	*B(p.Add(a, v(u(l0))+56)) = b(G)
	goto a
l:
	D = *I(p.Add(a, v(u(l0))+44))
	if D == 1 {
		goto a
	}
	E = 0
	*B(p.Add(a, v(u(l0))+56)) = b(E)
	goto a
k:
	A = *I(p.Add(a, v(u(l0))+44))
	if A == 2 {
		goto a
	}
	C = 0
	*B(p.Add(a, v(u(l0))+56)) = b(C)
	goto a
j:
	q = *I(p.Add(a, v(u(l0))+48))
	if q < 2 {
		goto o
	}
	x = base.B2i32(d < 0)
	if d < 0 {
		goto p
	}
	r = g
q:
	if d < 0 {
		goto r
	}
	s = d
s:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(r+s<<2+-4)), 0, 4)))
	if y != 3 {
		goto b
	}
	if 3 < u(q) {
		goto b
	}
o:
	z = 0
	*B(p.Add(a, v(u(l0))+56)) = b(z)
b:
	*I(p.Add(a, v(u(l0))+48)) = 0
	goto a
p:
	r = f
	goto q
r:
	s = o
	goto s
}
func Fn23945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, c, f, k, g, l, n, h, o, q, b, r, s, t, w, x i
	var y, e, z, A, C, D, E, F, G, H, J, K, L, N, d i
	_, _, _, _, _ = n, s, y, E, N
	j = m.G0
	c = j - 16
	m.G0 = c
	f = 17903192
	k = i(*B(p.Add(a, base.MemoryEA(m, 17903192, 0, 1))))
	if k&15 != 0 {
		goto c
	}
	g = 0
	l = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(g), base.Ui32(i(10))))
	if l == g {
		goto d
	}
c:
	n = Fn9547(m, f, 0)
	a = m.M
d:
	h = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	b = Fn23903(m, l0, o, q, l2, l3, h, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	s = Fn9550(m, 17903192)
	a = m.M
	d = h
b:
	m.G0 = c + 16
	return d
e:
	t = Fn23941(m, l0, l1, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto f
	}
	Fn23910(m, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = Fn9550(m, 17903192)
		a = m.M
		d = 1
		goto b
	}
a:
	return 0
f:
	e = 1
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 479, 1))))
	if z != e {
		goto g
	}
	A = Fn27492(m, l0, b, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn23910(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn9550(m, 17903192)
	a = m.M
	if A != 0 {
		d = e
		goto b
	}
	F = Fn27494(m, l0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = F
	goto b
g:
	H = *I(p.Add(a, v(u(b))+196))
	J = *I(p.Add(a, v(u(b))+204))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 765051
	*I(p.Add(a, v(u(c))+4)) = J
	*I(p.Add(a, u(c))) = H
	Fn52178(m, 1347, 0, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn23910(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9550(m, 17903192)
	a = m.M
	d = e
	goto b
}
func Fn25075(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, c, j, l, n, o, q, r, s, t, f, e, w, x, y i
	var z, A, B, g, C, D, E, d i
	h = m.G0
	b = h - 32
	m.G0 = b
	c = Fn52007(m, l1, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17710128, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, 112, 15078284, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i) i)(m, 15078284, n, o)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto d
	}
c:
	f = 1
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17710128, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 4)))
	if w == f {
		goto e
	}
	x = *I(p.Add(a, v(u(e))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = x
	*I(p.Add(a, u(b))) = 82633
	Fn52178(m, 1231, 0, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = f
b:
	m.G0 = b + 32
	return d
d:
	g = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4)))
	if C == g {
		goto f
	}
	D = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = D
	*I(p.Add(a, v(u(b))+16)) = 82633
	Fn52178(m, 1231, 0, b+16)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		d = g
		goto b
	}
a:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1736, 4))) = e
	z = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17710144, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1752, 4))) = A
	B = *I(p.Add(a, k[12]))
	*I(p.Add(a, v(u(l0))+1740)) = B
	d = z
	goto b
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1752, 4))) = c
	*I(p.Add(a, v(u(l0))+1736)) = c
	*I(p.Add(a, v(u(l0))+1740)) = c
	d = 0
	goto b
}
func Fn26034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, n, o, q, g, e, h, x, y, f, z, k, A, C, D, c i
	var r, E, F, l, s, t i
	var d j
	w = m.G0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if n != 0 {
		goto a
	}
	t = 0
b:
	return t
a:
	o = *I(p.Add(a, u(l2)))
	q = 0
	g = q
	e = o
	h = q
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	k = *I(p.Add(a, v(u(f))+4))
	if u(z-k) < 64 {
		goto d
	}
	*I(p.Add(a, v(u(f))+4)) = k + 64
	c = k
e:
	if c == 0 {
		goto f
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = d
	r = 0
	*B(p.Add(a, v(u(c))+24)) = b(r)
	*I(p.Add(a, v(u(c))+16)) = r
	*J(p.Add(a, u(c))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+49)), 0, 8))) = d
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = x
	*I(p.Add(a, v(u(c))+12)) = c + 8
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+y*12)), 0, 4)))
	*I(p.Add(a, v(u(c))+8)) = F
	if h == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = c
g:
	if g != 0 {
		goto h
	}
	l = c
i:
	s = e + 8
	if s != o+n<<3 {
		g = l
		e = s
		h = c
		goto c
	}
	t = l
	goto b
d:
	A = Fn52150(m, f, 64)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		c = A
		goto e
	}
	m.ExcPending = 0
	m.G0 = w
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	return 0
h:
	l = g
	goto i
}
func Fn26078(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, e, c, k, d, y, z, A, C, l, n, D, o, f i
	var E, q, F, G, g, h, j, r, s, t i
	_ = A
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if x == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+32)) = 0
b:
	if l2 <= l1 {
		goto a
	}
	e = l1
	c = l1 << 2
c:
	k = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	y = *I(p.Add(a, v(u(l0))+16))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+y)), 0, 1))))
	if z != 1 {
		goto d
	}
	A = Fn24399(m, l0+24, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
f:
	o = e + 1
	if l2 != o {
		e = o
		c = c + 4
		goto c
	}
	f = *I(p.Add(a, v(u(l0))+32))
	if f == 0 {
		goto a
	}
	E = *I(p.Add(a, u(l0)))
	q = 2
	F = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, v(u(l0))+28))
	g = G
	h = E + (l2<<(uint(q)%32) - f<<(uint(q)%32))
	j = 0 - f
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(F+r<<2)), 0, 4))) = l2 + j
	s = 4
	t = j + 1
	if t != 0 {
		g = g + s
		h = h + s
		j = t
		goto g
	}
a:
	m.G0 = b + 16
	return
d:
	l = *I(p.Add(a, v(u(l0))+32))
	n = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(k-l<<(uint(n)%32)+c)), 0, 4))) = d
	D = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(D+d<<(uint(n)%32))), 0, 4))) = e - l
	goto f
e:
	return
}
func Fn26109(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, k, f, g, w, x, l, n, d, o, y, q, j, c, e i
	var z, A, h, C, r, D, E, F i
	_, _ = E, F
	if l2 != 0 {
		goto b
	}
	j = l1
	c = 0
a:
	e = Fn13858(m, l0+4, c+1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if e == 0 {
		goto d
	}
	if c == 0 {
		goto e
	}
	base.MemoryCopy(m, e, j, c)
e:
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+c)), 0, 1))) = b(A)
	h = l0 + 3156
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if C&15 != 0 {
		goto f
	}
	r = 0
	D = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(r), base.Ui32(i(10))))
	if D == r {
		goto g
	}
f:
	E = Fn9547(m, h, 0)
	a = m.M
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1036, 4))) = c
	*I(p.Add(a, v(u(l0))+1032)) = e
	F = Fn9550(m, h)
	a = m.M
d:
	return base.B2i32(e == 0)
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1736, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	k = t + 1
	f = 0 - l2
	g = l1
h:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+w)), 0, 1))))
	if x&8 == 0 {
		goto i
	}
	l = 1
	n = f + l
	if n != 0 {
		f = n
		g = g + l
		goto h
	}
	j = l1 + l2
	c = 0
	goto a
i:
	d = 0
j:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+l2+-1+d)), 0, 1))))
	if o == 59 {
		goto k
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+o)), 0, 1))))
	if y&8 == 0 {
		goto l
	}
k:
	if base.B2i32(f+1 == d) == 0 {
		d = d + -1
		goto j
	}
	q = 0
m:
	j = g
	c = q
	goto a
l:
	q = d - f
	goto m
c:
	return 0
}
func Fn26257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, w, c, x, y, q, z, A, C, e, D, E, F, G, H, f i
	var g, r, d, K, h, k, s, l i
	var L, N, n, o j
	t = l2
	w = m.G0
	c = w - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(t)
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 4)))
	y = *I(p.Add(a, v(u(l0))+168))
	q = *I(p.Add(a, v(u(l0))+120))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 124, 4)))
	L = m.T0[A].(func(*base.Module, i, i, i) j)(m, q, l1, c+15)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+120))
	N = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 107, 1))))
	D = i(*B(p.Add(a, v(u(e))+106)))
	if D != 1 {
		goto b
	}
	E = *I(p.Add(a, u(e)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 120, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	switch G + -2 {
	case 0, 2:
		goto b
	default:
		l = 0
	}
c:
	m.G0 = c + 16
	return l
a:
	return 0
b:
	n = N<<63 ^ L
	f = 0
	g = x + -1
d:
	r = f + g
	d = i(u(r) >> 1)
	o = *J(p.Add(a, base.MemoryEA(m, v(u(y+d<<4)), 0, 8)))
	if n <= o {
		goto e
	}
	h = d + 1
	k = g
f:
	if u(h) <= u(k) {
		f = h
		g = k
		goto d
	}
	s = base.B2i32(o < n)
g:
	l = d + s
	goto c
e:
	if o <= n {
		goto h
	}
	if !(2 <= u(r)) {
		s = 0
		goto g
	}
	h = f
	k = d + -1
	goto f
h:
	K = i(*B(p.Add(a, v(u(c))+15)))
	l = d + base.B2i32(K != l1)
	goto c
}
func Fn26757(m *base.Module, l0 int32) {
	a := m.M
	var c, g, d, D, E, k, e, l, F, G, H, f, n, o, q, h i
	var r, J, s, K, b, j, t, L, w, x, y, z, A, C i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if g == d {
	} else {
		D = *I(p.Add(a, u(c)))
		E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
		k = D + E<<2
		e = d
		l = 0
		for {
			F = *I(p.Add(a, base.MemoryEA(m, v(u(k+i(u(e)>>6)&67108860)), 0, 4)))
			G = *I(p.Add(a, base.MemoryEA(m, v(u(F+e&255<<2)), 0, 4)))
			H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 109, 1))))
			f = l + H
			n = e + 1
			if g != n {
				e = n
				l = f
				continue
			}
			break
			break
		}
		o = *I(p.Add(a, u(l0)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
		h = g - d
		r = 0
		J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 556, 4)))
		s = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 24, 4)))
		K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 364, 4)))
		b = r
		j = q ^ -1 + h
		for {
			t = d + b
			L = *I(p.Add(a, base.MemoryEA(m, v(u(k+i(u(t)>>6)&67108860)), 0, 4)))
			w = *I(p.Add(a, base.MemoryEA(m, v(u(L+t&255<<2)), 0, 4)))
			if u(b) < u(f) {
				z = j
			} else {
				x = r - f + b
				if u(x) < u(h-(f+q)) {
					y = x
				} else {
					y = b
				}
				z = y
			}
			A = z << 2
			*I(p.Add(a, base.MemoryEA(m, v(u(K+A)), 0, 4))) = w
			if s == 0 {
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(s+A)), 0, 4))) = w
			}
			C = b + 1
			if h != C {
				b = C
				j = j + -1
				continue
			}
			break
			break
		}
	}
	return
}
func Fn26891(m *base.Module) {
	a := m.M
	var B, e, b, g, C, n, c, t, f, h, w, D, o, x, d, q i
	var r, E, y, z, s, l, A, F i
	var G, H j
	_ = B
	B = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17906800, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17906804, 4)))
	if e == b {
		c = e
		goto a
	}
	g = e
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	if C == 0 {
		c = g
		goto a
	}
	n = g + 16
	if n != b {
		g = n
		goto d
	}
	c = n
a:
	if c == b {
		d = c
		goto b
	}
	t = c + 16
	if t == b {
		d = c
		goto b
	}
	f = c
	h = t
e:
	w = h + 8
	D = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if D == 0 {
		o = f
		goto f
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = H
	o = f + 16
f:
	x = h + 16
	if x != b {
		f = o
		h = x
		goto e
	}
	d = o
b:
	if d == b {
		s = e
		l = b
		goto g
	}
	q = d + (b - d)
	r = b - q
	if b == q {
		y = e
		goto h
	}
	if r == 0 {
		goto i
	}
	base.MemoryCopy(m, d, q, r)
i:
	E = *I(p.Add(a, k[13]))
	y = E
h:
	z = d + r
	*I(p.Add(a, k[14])) = z
	s = y
	l = z
g:
	if s != l {
		goto c
	}
	A = 0
	*J(p.Add(a, k[13])) = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 17906808, 4)))
	*I(p.Add(a, k[15])) = A
	if l == A {
		goto c
	}
	Fn9018(m, s, F-l)
	a = m.M
c:
	return
}
func Fn27384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, w, g, h, x, y, z, A, j, C, D, E, F, k, n, G i
	var H, l, J, K, o, L, N, O, P, Q, q, e, R, r, S, d i
	var s, T, U, V, W, t, c i
	f = 0
	w = m.G0
	g = w - 16
	m.G0 = g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	z = Fn24001(m, l1, h, x+y<<2, l2, f, f, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
	c = 1
b:
	m.G0 = g + 16
	return c
d:
	j = *I(p.Add(a, v(u(l0))+128))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 200, 4)))
	if C != 0 {
		k = j
		goto c
	}
	D = Fn25290(m, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto e
	}
	c = 0
	goto b
a:
	return 0
c:
	n = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 56, 4)))
	l = Fn14820(m, G, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l == 0 {
		c = n
		goto b
	}
	K = *I(p.Add(a, v(u(l0))+128))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 116, 4)))
	O = m.T0[N].(func(*base.Module, i, i) i)(m, o, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		c = n
		goto b
	}
	Q = *I(p.Add(a, v(u(l0))+128))
	q = 1
	e = Fn27328(m, l1, Q, l, q, q, g+15)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+128))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 184, 4)))
	if S == 0 {
		c = e
		goto b
	}
	d = *I(p.Add(a, v(u(r))+4))
	s = 0
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 468, 4)))
	V = m.T0[U].(func(*base.Module, i, i, i) i)(m, d, s, s)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4))) = 1
f:
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 260, 4))) = t
	*B(p.Add(a, v(u(d))+177)) = b(t)
	c = e
	goto b
e:
	F = *I(p.Add(a, v(u(l0))+128))
	k = F
	goto c
}
func Fn27529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, c, h, k, d, l, n, o, q, e, r, s, t, w, x i
	var y, z, A, B, C, D, E, f, F, G i
	var H, K, L j
	_ = F
	g = m.G0
	b = g - 16
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	c = Fn9012(m, 172)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if k < 0 {
		goto e
	}
	d = 8
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 4))) = l
	H = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = H
f:
	e = Fn27517(m, c, b, l2, 0, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < z {
		goto h
	}
	A = *I(p.Add(a, u(b)))
	B = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, A, B&2147483647)
	a = m.M
h:
	if l4 != 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if C == 0 {
		goto c
	}
	D = Fn27521(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	Fn9018(m, D, 172)
	a = m.M
a:
	m.G0 = b + 16
	return
b:
	return
d:
	y = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 172)
	a = m.M
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto b
e:
	n = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, b, n, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	goto f
g:
	s = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto d
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if f == 0 {
		goto a
	}
	F = Fn27526(m, f, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn28118(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, q, r, s, t, d, g, w, x, y, z, A, C, D, k i
	var l, n, E, F, G, e, o, K, L, N, O, P, Q, R, S i
	var T j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1168, 4)))
	if c == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto b
	}
d:
	d = *I(p.Add(a, v(u(f))+4))
	if d == 12 {
		goto b
	}
	if d == 102 {
		goto b
	}
	if d != 24 {
		k = 0
		goto e
	}
b:
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17710968, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 204, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 4)))
	C = m.T0[A].(func(*base.Module, i, i, i) i)(m, g, x, y)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = base.B2i32(C != 0)
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1702, 1))) = b(k)
	l = *I(p.Add(a, v(u(l0))+232))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	E = Fn9471(m, l, n)
	a = m.M
	if E == 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, 0, 17901596, 4)))
	G = Fn9478(m, n)
	a = m.M
	e = G + 1
	o = Fn52207(m, F, l, e, 16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+232)) = o
	if e == 0 {
		goto c
	}
	L = *I(p.Add(a, v(u(l2))+20))
	base.MemoryCopy(m, o, L, e)
c:
	N = 3
	*H(p.Add(a, v(u(l0))+1689)) = h(N)
	*I(p.Add(a, v(u(l0))+220)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 100, 4))) = l0
	O = *I(p.Add(a, u(l0)))
	T = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 272, 8)))
	*J(p.Add(a, v(u(l0))+104)) = T
	Fn28119(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(l0))+220))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 568, 1))))
	if R != 0 {
		goto f
	}
	Fn28120(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	return
a:
	return
}
func Fn28124(m *base.Module, l0 int32) {
	a := m.M
	var e, l, f, n, E, o, b, F, G, H, q, r, g, s, t, h i
	var J, w, c, K, L, N, x, y, j, z, k, A, O, B, d, P i
	var Q, R, C, D i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	if e == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if l == 0 {
		goto b
	}
	f = e
	n = l
e:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 140, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	if o == 0 {
		goto f
	}
	b = o
g:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 28, 4)))
	m.T0[G].(func(*base.Module, i))(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if q != 0 {
		b = q
		goto g
	}
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if r != 0 {
		f = f + 4
		n = r
		goto e
	}
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1684, 4)))
	if g == 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if s == 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(g))+4))
	h = t
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 4)))
	if w == 0 {
		goto i
	}
	c = w
j:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 28, 4)))
	m.T0[L].(func(*base.Module, i))(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if x != 0 {
		c = x
		goto j
	}
i:
	y = h + 28
	if y != t+s*28 {
		h = y
		goto h
	}
c:
	j = *I(p.Add(a, v(u(l0))+176))
	if j == 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if z == 0 {
		goto d
	}
	k = j
	A = z
k:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 132, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	if B == 0 {
		goto l
	}
	d = B
m:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 28, 4)))
	m.T0[Q].(func(*base.Module, i))(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if C != 0 {
		d = C
		goto m
	}
l:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if D != 0 {
		k = k + 4
		A = D
		goto k
	}
d:
	return
a:
	return
}
func Fn28200(m *base.Module, l0 int32) {
	a := m.M
	var b, l, E, d, n, e, F, o, q, r, G, H, f, g, J, s i
	var t, w, K, h, x, c, L, N, y, z, A, B, O, P, j, k i
	var Q, C, D i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1828, 4)))
	if b == 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if l == 0 {
		goto c
	}
	E = *I(p.Add(a, v(u(b))+36))
	d = E
	n = l << 2
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if e == 0 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if F == 0 {
		goto b
	}
	*I(p.Add(a, v(u(e))+8)) = 0
b:
	o = n + -4
	if o != 0 {
		d = d + 4
		n = o
		goto d
	}
c:
	q = *I(p.Add(a, u(b)))
	r = *I(p.Add(a, v(u(b))+12))
	if u(r) < u(q) {
		goto e
	}
	G = *I(p.Add(a, v(u(l0))+1824))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	f = q
	g = H
f:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = J
	s = 4
	t = f + s
	if u(t) <= u(r) {
		f = t
		g = g + s
		goto f
	}
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	if w == 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(b))+52))
	h = K
	x = w << 2
g:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if c == 0 {
		goto h
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn28824(m, c, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 0
h:
	y = x + -4
	if y != 0 {
		h = h + 4
		x = y
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+1828))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 28, 4)))
	if u(B) < u(A) {
		goto a
	}
	O = *I(p.Add(a, v(u(l0))+1824))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	j = A
	k = P
j:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = Q
	C = 4
	D = j + C
	if u(D) <= u(B) {
		j = D
		k = k + C
		goto j
	}
a:
	return
i:
	return
}
func Fn28483(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, e, d, C, q, D, r, E, F, f, g, n, G, H, s, K i
	var t, L, N, h, w, O, P, Q, x, c, y, R, o, S, l i
	var z j
	A = m.G0
	e = A - 16
	m.G0 = e
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if C == 0 {
		goto e
	}
	q = 0
	Fn52178(m, 1398, q, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
a:
	x = 1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if y == 3 {
		l = x
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 204, 4)))
	if R != 2 {
		l = x
		goto c
	}
	*J(p.Add(a, v(u(l1))+v(k[16]))) = 0
	if u(y+-3) < 2 {
		l = 0
		goto c
	}
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = z
	o = 0
	*I(p.Add(a, v(u(c))+588)) = o
	*B(p.Add(a, v(u(c))+76)) = b(o)
	*I(p.Add(a, v(u(c))+72)) = 1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 4)))
	*I(p.Add(a, v(u(c))+624)) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = z
	l = o
c:
	m.G0 = e + 16
	return l
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 204, 4)))
	switch r + -1 {
	case 0, 3:
		goto f
	default:
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r<<2)), 14841520, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = E
	Fn52178(m, 1399, 0, e)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto a
	}
b:
	return 0
f:
	f = d + 40
	g = *I(p.Add(a, v(u(l0))+16))
	n = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if G != H {
		h = n
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if s != K {
		h = n
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if t != L {
		h = n
		goto d
	}
	N = Fn9463(m, g+12, d+52, t+s)
	a = m.M
	h = base.B2i32(N == 0)
d:
	if h != 0 {
		goto g
	}
	w = 0
	Fn52178(m, 1397, w, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto a
g:
	P = Fn28440(m, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+204)) = 2
	goto a
}
func Fn28581(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, e, g, q, r, s, t, w, x, y, z, h, A, C, D i
	var E, j, F, f, l, G, H, J, K, L, N, O, P, Q, R, n i
	var S, T, d i
	o = m.G0
	c = o - 16
	m.G0 = c
	e = 1
	g = l0 + 4
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, 311127, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		d = e
		goto b
	}
	w = *I(p.Add(a, k[17]))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, 421839, l0+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		d = e
		goto b
	}
	h = l0 + 12
	A = *I(p.Add(a, k[17]))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	D = m.T0[C].(func(*base.Module, i, i) i)(m, 63136, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		d = e
		goto b
	}
	j = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = j
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18365952, 4)))
	if F == j {
		goto c
	}
	f = 18365952
d:
	l = 1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	J = m.T0[H].(func(*base.Module, i, i) i)(m, f, c+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		d = l
		goto b
	}
	L = *I(p.Add(a, v(u(c))+12))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	P = m.T0[O].(func(*base.Module, i, i) i)(m, L, 223539)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		d = l
		goto b
	}
	Fn28582(m, l0+36, c+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = f + 24
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if S != 0 {
		f = n
		goto d
	}
c:
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(T)
	d = 0
b:
	m.G0 = c + 16
	return d
a:
	return 0
}
func Fn28818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, s, l, e, t, d, w, f, x, n, g, o, y, z, A, C i
	var h, q, D, E, F, G, H, r i
	var k, K j
	_, _, _ = w, z, G
	c = 0
	s = m.G0
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 8))) = k
	*J(p.Add(a, v(u(l0))+4)) = k
	*J(p.Add(a, v(u(l0))+52)) = 1099511628032
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+68)), 0, 1))) = b(c)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = k
	l = 18399584
	*I(p.Add(a, v(u(l0))+48)) = l
	*I(p.Add(a, v(u(l0))+44)) = l
	*I(p.Add(a, v(u(l0))+40)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = l3
	*I(p.Add(a, v(u(l0))+84)) = l2
	*I(p.Add(a, v(u(l0))+72)) = 4192
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(l0))+76)) = e
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+80)) = e
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = *I(p.Add(a, v(u(l1))+4))
	w = base.B2i32(d < c)
	if d < c {
		goto b
	}
	f = d
c:
	if f == 0 {
		goto d
	}
	x = *I(p.Add(a, v(u(l1))+8))
	if d < c {
		goto e
	}
	n = l1 + 8
f:
	g = n
	o = f << 2
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	z = Fn18712(m, l0, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto h
	}
	r = o + -4
	if r != 0 {
		g = g + 4
		o = r
		goto g
	}
d:
	return l0
b:
	f = t
	goto c
e:
	n = x
	goto f
h:
	C = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = s
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	q = 0
	*I(p.Add(a, v(u(l0))+88)) = q
	if h == q {
		goto i
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	m.T0[E].(func(*base.Module, i))(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	G = Fn17281(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn28923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, c, f, s, g, t, w, e, h, x, y, z, A, C, D, E i
	var F, G, H, k i
	var d, l, K, n, o, q j
	r = m.G0
	c = r - 64
	m.G0 = c
	f = Fn28892(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f == 5 {
		goto e
	}
	if f != 10 {
		goto b
	}
	base.MemoryFill(m, l3, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4))) = 2
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if t != 1 {
		goto f
	}
	base.MemoryCopy(m, l3, g+8, i(40))
d:
	k = 0
g:
	m.G0 = c + 64
	return k
b:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	m.T0[G].(func(*base.Module, i, i, i))(m, l1, 836655, 3156)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 1
	goto g
e:
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = q
	base.MemoryFill(m, l3, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4))) = 2
	x = Fn28897(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn28898(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = Fn65676(m, x, z, l3, c, 128)
	a = m.M
	if C != 0 {
		goto b
	}
	D = *I(p.Add(a, u(c)))
	if D != 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	m.T0[E].(func(*base.Module, i, i))(m, l2, c)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto d
	}
a:
	return 0
f:
	w = *I(p.Add(a, v(u(l0))+16))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	switch w + -7 {
	case 0, 5:
		goto h
	default:
	case 3:
		goto i
	case 4:
		goto j
	}
	base.MemoryFill(m, l3, i(0), i(40))
	*I(p.Add(a, v(u(l3))+32)) = -1
c:
	goto d
h:
	Fn65700(m, l3, d)
	a = m.M
	goto c
i:
	Fn65700(m, l3, d)
	a = m.M
	*I(p.Add(a, v(u(l3))+32)) = 0
	goto c
j:
	*I(p.Add(a, v(u(l3))+32)) = 2
	*I(p.Add(a, v(u(l3))+8)) = 0
	*J(p.Add(a, u(l3))) = 0
	l = 63
	K = j(v(d) >> (uint(l) % 64))
	*B(p.Add(a, v(u(l3))+28)) = b(K)
	n = d >> (uint(l) % 64)
	o = d ^ n - n
	*I(p.Add(a, v(u(l3))+24)) = base.I32_wrap_i64(o) & 16777215
	e = base.I32_wrap_i64(j(v(o) >> 24))
	h = 63
	*I(p.Add(a, v(u(l3))+20)) = e & h
	*I(p.Add(a, v(u(l3))+16)) = i(u(e)>>6) & h
	*I(p.Add(a, v(u(l3))+12)) = i(u(e)>>12) & 1023
	goto c
}
func Fn29204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var x u
	a := m.M
	var e, y, b, l, z, f, A, n, o, g, B, C, D, E, F, G i
	var H, J, K, L, q, c, r, d, N, s, h, t, k, O, P i
	var w, Q j
	_, _, _, _ = B, E, K, P
	e = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	l = l0 + 16
	z = Fn9563(m, l, e)
	a = m.M
	if z != 0 {
		goto c
	}
	f = l
d:
	*I(p.Add(a, v(u(b))+8)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b + 12
	Fn29205(m, b+24, l0, b+12, 9958345, b+20, b+19)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4))) = l3
	*I(p.Add(a, v(u(q))+20)) = l2
	c = f
	r = e
f:
	if c == 0 {
		goto b
	}
g:
	x++
	if x&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	s = 0
	h = d & 2147483647
	if h == 1 {
		goto h
	}
	t = d + -1
i:
	if h == 2147483647 {
		goto j
	}
	k = t
k:
	O = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(d), base.Ui32(k)))
	if d != O {
		goto g
	}
	if k != 0 {
		goto b
	}
	if N != 0 {
		goto l
	}
	if -1 < d {
		goto b
	}
l:
	P = Fn9368(m, c, h)
	a = m.M
b:
	m.G0 = b + 32
	return r
c:
	f = e
	goto d
a:
	J = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = Fn22857(m, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto m
	}
	{
		m.ExcTag = u(J)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
m:
	return 0
e:
	n = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	if n != 0 {
		m.ExcPending = 1
		goto a
	}
	o = i(w)
	m.G0 = b
	g = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = 10840396
	*I(p.Add(a, u(g))) = 0
	B = Fn9026(m, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if D != 1 {
		goto n
	}
	E = Fn9042(m, o)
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
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = H
	r = 1
	goto f
n:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto a
h:
	t = s
	goto i
j:
	k = s
	goto k
}
func Fn31302(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, b, n, o, q, r, N, O, s, t, P, Q, w, x, R, S i
	var y, T, U, V, e, g, f, z, W, c, X, d, A, Y, h, j i
	var Z, B, aa, ab, ac, C, ad, ae, D, af, k, l, ag, E, F, G i
	var ah, H, J, K i
	L = m.G0
	b = L - 16
	m.G0 = b
	n = b + 8
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = o + i(u(q)>>2)&1073741820
	N = *I(p.Add(a, v(u(l0))+8))
	if N != o {
		goto a
	}
	s = 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = s
	*I(p.Add(a, u(n))) = r
	t = *I(p.Add(a, v(u(l0))+4))
	P = *I(p.Add(a, v(u(l0))+16))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	w = P + Q
	x = t + i(u(w)>>2)&1073741820
	R = *I(p.Add(a, v(u(l0))+8))
	if R != t {
		goto c
	}
	y = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = y
	*I(p.Add(a, u(b))) = x
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	V = *I(p.Add(a, v(u(b))+4))
	e = T
	g = U
e:
	f = g
	z = g + -3968
f:
	if f != V {
		goto g
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = W
h:
	if c == l1+4 {
		goto i
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	d = X
j:
	if d != c+24 {
		goto k
	}
	A = *I(p.Add(a, v(u(c))+4))
	if A == 0 {
		goto l
	}
	Y = Fn31424(m, A)
	a = m.M
	B = Y
m:
	c = B
	goto h
a:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = O + q&15*248
	goto b
c:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	y = S + w&15*248
	goto d
n:
	J = e + 4
	*I(p.Add(a, v(u(b))+8)) = J
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = K
	e = J
	g = K
	goto e
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(f+32)), 0, 4))) = -1
	F = 248
	G = f + F
	*I(p.Add(a, v(u(b))+12)) = G
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	H = z + F
	if ah != H {
		f = G
		z = H
		goto f
	}
	goto n
i:
	m.G0 = b + 16
	return
k:
	aa = *I(p.Add(a, v(u(l0))+4))
	ab = *I(p.Add(a, v(u(l0))+16))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	C = ab + ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aa+i(u(C)>>2)&1073741820)), 0, 4)))
	ae = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad+C&15*248)), 32, 4))) = ae
	D = *I(p.Add(a, v(u(d))+4))
	if D == 0 {
		goto o
	}
	af = Fn31424(m, D)
	a = m.M
	E = af
p:
	d = E
	goto j
l:
	h = c
q:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if h != Z {
		h = j
		goto q
	}
	B = j
	goto m
o:
	k = d
r:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if k != ag {
		k = l
		goto r
	}
	E = l
	goto p
}
func Fn31386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, w, x, g, c, y, z, A, B, h, C, P, e, k, b, l i
	var n, o, Q, E, F, G, q, f, H, K, L, N, r, O i
	var R, S, T, s, U, V, W d
	var X, Y, Z j
	if l2 < 2 {
		goto a
	}
	t = i(u(l2+-2) >> 1)
	w = l3 - l0
	if t < w>>5 {
		goto a
	}
	x = w >> 4
	g = x + 1
	c = l0 + g<<5
	y = x + 2
	if l2 <= y {
		h = c
		C = g
		goto b
	}
	R = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	S = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	z = base.F64_gt(R, S)
	if z != 0 {
		goto c
	}
	A = g
d:
	if z != 0 {
		goto e
	}
	B = 0
f:
	h = c + B
	C = A
b:
	T = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 8)))
	if base.F64_gt(T, s) != 0 {
		goto a
	}
	X = *J(p.Add(a, v(u(l3))+16))
	P = *I(p.Add(a, u(l3)))
	k = l3
	l = h
	o = C
	e = k
	b = l
	n = o
g:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = Q
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = Y
	E = 24
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(b+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+E)), 0, 8))) = Z
	if t < n {
		goto h
	}
	F = 1
	G = n << (uint(F) % 32)
	q = G | F
	f = l0 + q<<5
	H = G + 2
	if l2 <= H {
		r = f
		O = q
		goto i
	}
	U = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	V = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	K = base.F64_gt(U, V)
	if K != 0 {
		goto j
	}
	L = q
k:
	if K != 0 {
		goto l
	}
	N = 0
m:
	r = f + N
	O = L
i:
	W = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8)))
	if base.F64_gt(W, s) == 0 {
		k = b
		l = r
		o = O
		e = k
		b = l
		n = o
		goto g
	}
h:
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = s
	*J(p.Add(a, v(u(b))+16)) = X
	*I(p.Add(a, u(b))) = P
a:
	return
c:
	A = y
	goto d
e:
	B = 32
	goto f
j:
	L = H
	goto k
l:
	N = 32
	goto m
}
func Fn33319(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, b, n, o, q, r, N, O, s, t, P, Q, w, x, R, S i
	var y, T, U, V, e, g, f, z, W, c, X, d, A, Y, h, j i
	var Z, B, aa, ab, ac, C, ad, ae, D, af, k, l, ag, E, F, G i
	var ah, H, J, K i
	L = m.G0
	b = L - 16
	m.G0 = b
	n = b + 8
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = o + i(u(q)>>2)&1073741820
	N = *I(p.Add(a, v(u(l0))+8))
	if N != o {
		goto a
	}
	s = 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = s
	*I(p.Add(a, u(n))) = r
	t = *I(p.Add(a, v(u(l0))+4))
	P = *I(p.Add(a, v(u(l0))+16))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	w = P + Q
	x = t + i(u(w)>>2)&1073741820
	R = *I(p.Add(a, v(u(l0))+8))
	if R != t {
		goto c
	}
	y = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = y
	*I(p.Add(a, u(b))) = x
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	V = *I(p.Add(a, v(u(b))+4))
	e = T
	g = U
e:
	f = g
	z = g + -3968
f:
	if f != V {
		goto g
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = W
h:
	if c == l1+4 {
		goto i
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	d = X
j:
	if d != c+24 {
		goto k
	}
	A = *I(p.Add(a, v(u(c))+4))
	if A == 0 {
		goto l
	}
	Y = Fn31424(m, A)
	a = m.M
	B = Y
m:
	c = B
	goto h
a:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = O + q&15*248
	goto b
c:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	y = S + w&15*248
	goto d
n:
	J = e + 4
	*I(p.Add(a, v(u(b))+8)) = J
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = K
	e = J
	g = K
	goto e
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(f+32)), 0, 4))) = -1
	F = 248
	G = f + F
	*I(p.Add(a, v(u(b))+12)) = G
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	H = z + F
	if ah != H {
		f = G
		z = H
		goto f
	}
	goto n
i:
	m.G0 = b + 16
	return
k:
	aa = *I(p.Add(a, v(u(l0))+4))
	ab = *I(p.Add(a, v(u(l0))+16))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	C = ab + ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aa+i(u(C)>>2)&1073741820)), 0, 4)))
	ae = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad+C&15*248)), 32, 4))) = ae
	D = *I(p.Add(a, v(u(d))+4))
	if D == 0 {
		goto o
	}
	af = Fn31424(m, D)
	a = m.M
	E = af
p:
	d = E
	goto j
l:
	h = c
q:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if h != Z {
		h = j
		goto q
	}
	B = j
	goto m
o:
	k = d
r:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if k != ag {
		k = l
		goto r
	}
	E = l
	goto p
}
func Fn33371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, w, x, g, c, y, z, A, B, h, C, P, e, k, b, l i
	var n, o, Q, E, F, G, q, f, H, K, L, N, r, O i
	var R, S, T, s, U, V, W d
	var X, Y, Z j
	if l2 < 2 {
		goto a
	}
	t = i(u(l2+-2) >> 1)
	w = l3 - l0
	if t < w>>5 {
		goto a
	}
	x = w >> 4
	g = x + 1
	c = l0 + g<<5
	y = x + 2
	if l2 <= y {
		h = c
		C = g
		goto b
	}
	R = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	S = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	z = base.F64_gt(R, S)
	if z != 0 {
		goto c
	}
	A = g
d:
	if z != 0 {
		goto e
	}
	B = 0
f:
	h = c + B
	C = A
b:
	T = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 8)))
	if base.F64_gt(T, s) != 0 {
		goto a
	}
	X = *J(p.Add(a, v(u(l3))+16))
	P = *I(p.Add(a, u(l3)))
	k = l3
	l = h
	o = C
	e = k
	b = l
	n = o
g:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = Q
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = Y
	E = 24
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(b+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+E)), 0, 8))) = Z
	if t < n {
		goto h
	}
	F = 1
	G = n << (uint(F) % 32)
	q = G | F
	f = l0 + q<<5
	H = G + 2
	if l2 <= H {
		r = f
		O = q
		goto i
	}
	U = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	V = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	K = base.F64_gt(U, V)
	if K != 0 {
		goto j
	}
	L = q
k:
	if K != 0 {
		goto l
	}
	N = 0
m:
	r = f + N
	O = L
i:
	W = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8)))
	if base.F64_gt(W, s) == 0 {
		k = b
		l = r
		o = O
		e = k
		b = l
		n = o
		goto g
	}
h:
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = s
	*J(p.Add(a, v(u(b))+16)) = X
	*I(p.Add(a, u(b))) = P
a:
	return
c:
	A = y
	goto d
e:
	B = 32
	goto f
j:
	L = H
	goto k
l:
	N = 32
	goto m
}
func Fn35175(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, f, c, g, h, k, l, n, q, r, s i
	var e j
	var t, w, x, y d
	o = m.G0
	b = o - 160
	m.G0 = b
	f = 0
b:
	c = b + f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10841468
	e = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = e
	g = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = g
	h = f + 56
	if h != 112 {
		f = h
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8))) = t
	w = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = w
	l = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 4))) = l
	*I(p.Add(a, v(u(b))+112)) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 8))) = x
	y = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 8))) = y
	Fn35174(m, l2, b+112, b+136, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn35182(m, l0, b+56)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn35183(m, b, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = b + 160
		return
	}
a:
	return
}
func Fn36598(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, t, w, x, y, j, z, A, C, k, E, F, G, l, H i
	var J, K, L, N, n, O, P, Q, R, S, o, T, U, V, e i
	var W, X, Y, q, f, h, r, s, Z d
	c = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == c {
		e = c
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 104, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		e = c
		goto b
	}
	W = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	j = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 132, 4)))
	X = m.T0[A].(func(*base.Module, i) d)(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 128, 4)))
	Y = m.T0[F].(func(*base.Module, i) d)(m, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = base.F64_sub(W, base.F64_mul(X, Y))
	l = *I(p.Add(a, v(u(l0))+4))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 136, 4)))
	K = m.T0[J].(func(*base.Module, i) i)(m, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto c
	}
	f = base.F64_neg(q)
d:
	if base.F64_le(f, d(-3.141592653589793)) != 0 {
		goto e
	}
	if base.F64_gt(f, d(3.141592653589793)) == 0 {
		goto f
	}
e:
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(N)
	s = f
g:
	o = *I(p.Add(a, v(u(l0))+4))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 152, 4)))
	Z = m.T0[U].(func(*base.Module, i, d) d)(m, o, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = Z
	e = 1
b:
	return e
a:
	return 0
f:
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	n = *I(p.Add(a, v(u(l0))+4))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 140, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if base.F64_gt(base.F64_abs(h), d(1.5707963267948966)) == 0 {
		e = c
		goto b
	}
	S = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))) = b(S)
	if Q != 0 {
		goto h
	}
	r = base.F64_neg(h)
i:
	s = r
	goto g
c:
	f = q
	goto d
h:
	r = h
	goto i
}
func Fn37014(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, b, B, h, C, k, d, l, D, e, E, F, G, H, n, K i
	var o, q, r, s, t, f, w, L, g, x, y, N, O, P, Q, c i
	var R, S, z i
	var T, U, V j
	A = m.G0
	b = A - 16
	m.G0 = b
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = B
	h = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = 4294967295
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, v(u(l0))+12)) = C
	k = *I(p.Add(a, u(l2)))
	*I(p.Add(a, v(u(l0))+8)) = k
	d = h
	l = k
c:
	if d == l {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	D = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = D
	e = Fn36726(m, b+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	T = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*J(p.Add(a, v(u(e))+16)) = T | 2199023255552
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	G = Fn36726(m, b+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 28, 4)))
	if n != 0 {
		goto d
	}
	o = -1
e:
	if F != 0 {
		goto f
	}
	q = -1
g:
	if o != q {
		goto h
	}
	r = -1
	s = *I(p.Add(a, u(l0)))
	if s < r {
		y = r
		goto i
	}
	t = s + 1
	f = *I(p.Add(a, v(u(l0))+4))
	U = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*J(p.Add(a, v(u(f))+16)) = U | 2199023255552
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	if w != 0 {
		goto j
	}
	g = 0
k:
	if t < g {
		goto l
	}
	x = g
m:
	y = x
i:
	*I(p.Add(a, u(l0))) = y
	N = *I(p.Add(a, v(u(l0))+8))
	O = *I(p.Add(a, u(l0)))
	d = O
	l = N
	goto c
a:
	m.G0 = b + 16
	return l0
h:
	P = *I(p.Add(a, u(l0)))
	Q = *I(p.Add(a, v(u(l0))+8))
	if P == Q {
		goto a
	}
	c = Fn36726(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	V = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, v(u(c))+16)) = V | 2199023255552
	*I(p.Add(a, v(u(l0))+20)) = c
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if S != 0 {
		goto n
	}
	z = -1
o:
	*I(p.Add(a, v(u(l0))+16)) = z
	goto a
b:
	return 0
d:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	o = K
	goto e
f:
	q = 0
	goto g
j:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	g = L
	goto k
l:
	x = t
	goto m
n:
	z = 0
	goto o
}
func Fn37291(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, g, d, F, c, e, h, s, G, t, w, H, x, y, k, b i
	var K, z, L, A, B, l, n, o, N, C, O, P, q, D, r, Q i
	var R, f, S i
	var T, U, V, W j
	E = m.G0
	g = E - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != F {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	s = 2
	G = base.I32_div_s((c-e)>>(uint(s)%32)+1, i(-2))
	t = G << (uint(s) % 32)
	w = c + t
	if d == c {
		x = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, w, c, h)
d:
	H = *I(p.Add(a, v(u(l0))+4))
	x = H
c:
	*I(p.Add(a, v(u(l0))+4)) = x + t
	f = w + h
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = S
	m.G0 = g + 32
	return
b:
	y = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(y) % 32)
f:
	b = Fn37292(m, g+12, k, i(u(k)>>2), l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+4))
	L = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	B = L - z
	l = z
	n = B
	o = A
h:
	if n == 0 {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = N
	C = 4
	l = l + C
	n = n + -4
	o = o + C
	goto h
e:
	k = y
	goto f
g:
	return
j:
	T = *J(p.Add(a, u(l0)))
	U = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(l0))) = U
	*J(p.Add(a, u(b))) = T
	V = *J(p.Add(a, v(u(l0))+8))
	W = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = W
	*J(p.Add(a, v(u(b))+8)) = V
	O = *I(p.Add(a, v(u(b))+8))
	P = *I(p.Add(a, v(u(b))+4))
	q = O
k:
	if q == P {
		goto l
	}
	D = q + -4
	*I(p.Add(a, v(u(b))+8)) = D
	q = D
	goto k
i:
	*I(p.Add(a, v(u(b))+8)) = A + B
	goto j
m:
	R = *I(p.Add(a, v(u(l0))+8))
	f = R
	goto a
l:
	r = *I(p.Add(a, u(b)))
	if r == 0 {
		goto n
	}
	Q = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, r, Q-r)
	a = m.M
n:
	goto m
}
func Fn37335(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, c, d, r, k, s, e, l, t, w, x, y, z, f, A, C i
	var D, g, E, n, F, G, H, o, J, h, K, L, q, N i
	if l1 < l2 {
		goto b
	}
	j = l1
c:
	c = l1
	d = l1 * 24
d:
	if j == c {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r == 7 {
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	if -1 < c {
		goto f
	}
	e = k + 4
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if l == t {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, v(u(l0))+16))
	y = Fn30703(m, l, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	if y < 1 {
		goto i
	}
	f = *I(p.Add(a, v(u(l0))+12))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if 247 < u((A+-58)&255) {
		g = f
		goto j
	}
	C = 50
	*B(p.Add(a, u(f))) = b(C)
	D = *I(p.Add(a, v(u(l0))+12))
	g = D
j:
	E = *I(p.Add(a, v(u(l0))+20))
	n = E | 1
	*I(p.Add(a, v(u(l0))+20)) = n
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))))
	if 246 < u((F+-58)&255) {
		o = n
		goto k
	}
	G = 49
	*B(p.Add(a, v(u(g))+3)) = b(G)
	H = *I(p.Add(a, v(u(l0))+20))
	o = H
k:
	h = o | 4
l:
	*I(p.Add(a, v(u(l0))+20)) = h
	if h == 7 {
		q = 1
		goto m
	}
	K = *I(p.Add(a, v(u(l0))+12))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 9, 1))))
	q = L
m:
	N = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(N)
a:
	c = c + 1
	d = d + 24
	goto d
b:
	j = l2
	goto c
e:
	return
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	e = s + d
	goto g
i:
	J = *I(p.Add(a, v(u(l0))+20))
	h = J | 2
	goto l
h:
	return
}
func Fn37339(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, c, d, r, k, s, e, l, t, w, x, y, z, f, A, C i
	var D, g, E, n, F, G, H, o, J, h, K, L, q, N i
	if l1 < l2 {
		goto b
	}
	j = l1
c:
	c = l1
	d = l1 * 24
d:
	if j == c {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r == 7 {
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	if -1 < c {
		goto f
	}
	e = k + 4
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if l == t {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, v(u(l0))+16))
	y = Fn30703(m, l, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	if y < 1 {
		goto i
	}
	f = *I(p.Add(a, v(u(l0))+12))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if 247 < u((A+-58)&255) {
		g = f
		goto j
	}
	C = 50
	*B(p.Add(a, u(f))) = b(C)
	D = *I(p.Add(a, v(u(l0))+12))
	g = D
j:
	E = *I(p.Add(a, v(u(l0))+20))
	n = E | 1
	*I(p.Add(a, v(u(l0))+20)) = n
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	if 246 < u((F+-58)&255) {
		o = n
		goto k
	}
	G = 49
	*B(p.Add(a, v(u(g))+1)) = b(G)
	H = *I(p.Add(a, v(u(l0))+20))
	o = H
k:
	h = o | 4
l:
	*I(p.Add(a, v(u(l0))+20)) = h
	if h == 7 {
		q = 1
		goto m
	}
	K = *I(p.Add(a, v(u(l0))+12))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 9, 1))))
	q = L
m:
	N = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(N)
a:
	c = c + 1
	d = d + 24
	goto d
b:
	j = l2
	goto c
e:
	return
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	e = s + d
	goto g
i:
	J = *I(p.Add(a, v(u(l0))+20))
	h = J | 2
	goto l
h:
	return
}
func Fn37442(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, g, d, F, c, e, h, s, G, t, w, H, x, y, k, b i
	var K, z, L, A, B, l, n, o, N, C, O, P, q, D, r, Q i
	var R, f, S i
	var T, U, V, W j
	E = m.G0
	g = E - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != F {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	s = 2
	G = base.I32_div_s((c-e)>>(uint(s)%32)+1, i(-2))
	t = G << (uint(s) % 32)
	w = c + t
	if d == c {
		x = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, w, c, h)
d:
	H = *I(p.Add(a, v(u(l0))+4))
	x = H
c:
	*I(p.Add(a, v(u(l0))+4)) = x + t
	f = w + h
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = S
	m.G0 = g + 32
	return
b:
	y = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(y) % 32)
f:
	b = Fn37443(m, g+12, k, i(u(k)>>2), l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+4))
	L = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	B = L - z
	l = z
	n = B
	o = A
h:
	if n == 0 {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = N
	C = 4
	l = l + C
	n = n + -4
	o = o + C
	goto h
e:
	k = y
	goto f
g:
	return
j:
	T = *J(p.Add(a, u(l0)))
	U = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(l0))) = U
	*J(p.Add(a, u(b))) = T
	V = *J(p.Add(a, v(u(l0))+8))
	W = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = W
	*J(p.Add(a, v(u(b))+8)) = V
	O = *I(p.Add(a, v(u(b))+8))
	P = *I(p.Add(a, v(u(b))+4))
	q = O
k:
	if q == P {
		goto l
	}
	D = q + -4
	*I(p.Add(a, v(u(b))+8)) = D
	q = D
	goto k
i:
	*I(p.Add(a, v(u(b))+8)) = A + B
	goto j
m:
	R = *I(p.Add(a, v(u(l0))+8))
	f = R
	goto a
l:
	r = *I(p.Add(a, u(b)))
	if r == 0 {
		goto n
	}
	Q = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, r, Q-r)
	a = m.M
n:
	goto m
}
func Fn37486(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, c, d, r, k, s, e, l, t, w, x, y, z, f, A, C i
	var D, g, E, n, F, G, H, o, J, h, K, L, q, N i
	if l1 < l2 {
		goto b
	}
	j = l1
c:
	c = l1
	d = l1 * 24
d:
	if j == c {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r == 7 {
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	if -1 < c {
		goto f
	}
	e = k + 4
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if l == t {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, v(u(l0))+16))
	y = Fn29357(m, l, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	if y < 1 {
		goto i
	}
	f = *I(p.Add(a, v(u(l0))+12))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if 247 < u((A+-58)&255) {
		g = f
		goto j
	}
	C = 50
	*B(p.Add(a, u(f))) = b(C)
	D = *I(p.Add(a, v(u(l0))+12))
	g = D
j:
	E = *I(p.Add(a, v(u(l0))+20))
	n = E | 1
	*I(p.Add(a, v(u(l0))+20)) = n
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))))
	if 246 < u((F+-58)&255) {
		o = n
		goto k
	}
	G = 49
	*B(p.Add(a, v(u(g))+3)) = b(G)
	H = *I(p.Add(a, v(u(l0))+20))
	o = H
k:
	h = o | 4
l:
	*I(p.Add(a, v(u(l0))+20)) = h
	if h == 7 {
		q = 1
		goto m
	}
	K = *I(p.Add(a, v(u(l0))+12))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 9, 1))))
	q = L
m:
	N = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(N)
a:
	c = c + 1
	d = d + 24
	goto d
b:
	j = l2
	goto c
e:
	return
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	e = s + d
	goto g
i:
	J = *I(p.Add(a, v(u(l0))+20))
	h = J | 2
	goto l
h:
	return
}
func Fn37490(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, c, d, r, k, s, e, l, t, w, x, y, z, f, A, C i
	var D, g, E, n, F, G, H, o, J, h, K, L, q, N i
	if l1 < l2 {
		goto b
	}
	j = l1
c:
	c = l1
	d = l1 * 24
d:
	if j == c {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r == 7 {
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	if -1 < c {
		goto f
	}
	e = k + 4
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if l == t {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, v(u(l0))+16))
	y = Fn29357(m, l, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	if y < 1 {
		goto i
	}
	f = *I(p.Add(a, v(u(l0))+12))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if 247 < u((A+-58)&255) {
		g = f
		goto j
	}
	C = 50
	*B(p.Add(a, u(f))) = b(C)
	D = *I(p.Add(a, v(u(l0))+12))
	g = D
j:
	E = *I(p.Add(a, v(u(l0))+20))
	n = E | 1
	*I(p.Add(a, v(u(l0))+20)) = n
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	if 246 < u((F+-58)&255) {
		o = n
		goto k
	}
	G = 49
	*B(p.Add(a, v(u(g))+1)) = b(G)
	H = *I(p.Add(a, v(u(l0))+20))
	o = H
k:
	h = o | 4
l:
	*I(p.Add(a, v(u(l0))+20)) = h
	if h == 7 {
		q = 1
		goto m
	}
	K = *I(p.Add(a, v(u(l0))+12))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 9, 1))))
	q = L
m:
	N = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(N)
a:
	c = c + 1
	d = d + 24
	goto d
b:
	j = l2
	goto c
e:
	return
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	e = s + d
	goto g
i:
	J = *I(p.Add(a, v(u(l0))+20))
	h = J | 2
	goto l
h:
	return
}
func Fn37894(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, w, x, y, g, z, A, C, D, h, E, c, F, j, G, H i
	var J, K, k, L, N, O, l, n, o, q, P, Q, R, S, T, U i
	var V, W, d, X, Y, Z, aa, ab, ac, r, ad, ae, af, ag, ah, ai i
	var s, aj, e, ak, al, f i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if u(x) < 2 {
		f = 1
		goto b
	}
	g = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if z == 15 {
		f = g
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, v(u(l0))+8))
	h = Fn30711(m, A, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	if h < 1 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if j == 70 {
		goto e
	}
	if j != 48 {
		goto f
	}
e:
	G = 1
	*B(p.Add(a, v(u(c))+9)) = b(G)
g:
	l = 1
h:
	n = *I(p.Add(a, v(u(l0))+16))
	o = n | l
	*I(p.Add(a, v(u(l0))+16)) = o
	q = 12
	if n&q == q {
		e = o
		goto c
	}
	P = *I(p.Add(a, v(u(l0))+12))
	Q = *I(p.Add(a, v(u(l1))+4))
	R = Fn29384(m, P, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto i
	}
	T = *I(p.Add(a, v(u(l0))+12))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	V = Fn29384(m, T, U+-24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto j
	}
i:
	d = *I(p.Add(a, v(u(l0))+4))
	if h < 1 {
		goto k
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 1, 1))))
	if Y != 70 {
		goto l
	}
	Z = 1
	*B(p.Add(a, v(u(d))+9)) = b(Z)
m:
	ac = *I(p.Add(a, v(u(l0))+16))
	r = ac | 4
	*I(p.Add(a, v(u(l0))+16)) = r
	e = r
c:
	if e == 15 {
		f = g
		goto b
	}
	ak = *I(p.Add(a, v(u(l0))+4))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 9, 1))))
	f = al ^ 1
b:
	return f & 1
a:
	return 0
d:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 6, 1))))
	if k == 70 {
		goto n
	}
	if k != 48 {
		goto o
	}
n:
	L = 1
	*B(p.Add(a, v(u(c))+9)) = b(L)
p:
	l = 2
	goto h
f:
	H = i(*B(p.Add(a, u(c))))
	if 246 < u((H+-58)&255) {
		goto q
	}
	J = 49
	*B(p.Add(a, u(c))) = b(J)
q:
	goto g
o:
	N = i(*B(p.Add(a, v(u(c))+6)))
	if 246 < u((N+-58)&255) {
		goto r
	}
	O = 49
	*B(p.Add(a, v(u(c))+6)) = b(O)
r:
	goto p
j:
	aj = *I(p.Add(a, v(u(l0))+16))
	e = aj
	goto c
k:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 7, 1))))
	if ae != 70 {
		goto s
	}
	af = 1
	*B(p.Add(a, v(u(d))+9)) = b(af)
t:
	ai = *I(p.Add(a, v(u(l0))+16))
	s = ai | 8
	*I(p.Add(a, v(u(l0))+16)) = s
	e = s
	goto c
l:
	aa = i(*B(p.Add(a, v(u(d))+1)))
	if 245 < u((aa+-58)&255) {
		goto u
	}
	ab = 48
	*B(p.Add(a, v(u(d))+1)) = b(ab)
u:
	goto m
s:
	ag = i(*B(p.Add(a, v(u(d))+7)))
	if 245 < u((ag+-58)&255) {
		goto v
	}
	ah = 48
	*B(p.Add(a, v(u(d))+7)) = b(ah)
v:
	goto t
}
func Fn37922(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, w, x, y, g, z, A, C, D, h, E, c, F, j, G, H i
	var J, K, k, L, N, O, l, n, o, q, P, Q, R, S, T, U i
	var V, W, d, X, Y, Z, aa, ab, ac, r, ad, ae, af, ag, ah, ai i
	var s, aj, e, ak, al, f i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if u(x) < 2 {
		f = 1
		goto b
	}
	g = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if z == 15 {
		f = g
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, v(u(l0))+8))
	h = Fn30703(m, A, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	if h < 1 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if j == 70 {
		goto e
	}
	if j != 48 {
		goto f
	}
e:
	G = 1
	*B(p.Add(a, v(u(c))+9)) = b(G)
g:
	l = 1
h:
	n = *I(p.Add(a, v(u(l0))+16))
	o = n | l
	*I(p.Add(a, v(u(l0))+16)) = o
	q = 12
	if n&q == q {
		e = o
		goto c
	}
	P = *I(p.Add(a, v(u(l0))+12))
	Q = *I(p.Add(a, v(u(l1))+4))
	R = Fn29384(m, P, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto i
	}
	T = *I(p.Add(a, v(u(l0))+12))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	V = Fn29384(m, T, U+-24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto j
	}
i:
	d = *I(p.Add(a, v(u(l0))+4))
	if h < 1 {
		goto k
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 1, 1))))
	if Y != 70 {
		goto l
	}
	Z = 1
	*B(p.Add(a, v(u(d))+9)) = b(Z)
m:
	ac = *I(p.Add(a, v(u(l0))+16))
	r = ac | 4
	*I(p.Add(a, v(u(l0))+16)) = r
	e = r
c:
	if e == 15 {
		f = g
		goto b
	}
	ak = *I(p.Add(a, v(u(l0))+4))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 9, 1))))
	f = al ^ 1
b:
	return f & 1
a:
	return 0
d:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 6, 1))))
	if k == 70 {
		goto n
	}
	if k != 48 {
		goto o
	}
n:
	L = 1
	*B(p.Add(a, v(u(c))+9)) = b(L)
p:
	l = 2
	goto h
f:
	H = i(*B(p.Add(a, u(c))))
	if 246 < u((H+-58)&255) {
		goto q
	}
	J = 49
	*B(p.Add(a, u(c))) = b(J)
q:
	goto g
o:
	N = i(*B(p.Add(a, v(u(c))+6)))
	if 246 < u((N+-58)&255) {
		goto r
	}
	O = 49
	*B(p.Add(a, v(u(c))+6)) = b(O)
r:
	goto p
j:
	aj = *I(p.Add(a, v(u(l0))+16))
	e = aj
	goto c
k:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 7, 1))))
	if ae != 70 {
		goto s
	}
	af = 1
	*B(p.Add(a, v(u(d))+9)) = b(af)
t:
	ai = *I(p.Add(a, v(u(l0))+16))
	s = ai | 8
	*I(p.Add(a, v(u(l0))+16)) = s
	e = s
	goto c
l:
	aa = i(*B(p.Add(a, v(u(d))+1)))
	if 245 < u((aa+-58)&255) {
		goto u
	}
	ab = 48
	*B(p.Add(a, v(u(d))+1)) = b(ab)
u:
	goto m
s:
	ag = i(*B(p.Add(a, v(u(d))+7)))
	if 245 < u((ag+-58)&255) {
		goto v
	}
	ah = 48
	*B(p.Add(a, v(u(d))+7)) = b(ah)
v:
	goto t
}
func Fn37946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, z, d, h, A, C, D, l, E, j, n, F, G, H, J, K i
	var c, L, N, o, O, P, Q, R, e, S, q, T, U, V, f, W i
	var X, r, Y, Z, aa, ab, s, ac, ad, ae, g, af, ag, t, ah, ai i
	var aj, w, ak, x, al, am, y, an i
	if l2 < l3 {
		goto e
	}
	k = l2
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	d = l2
	h = l2 * 24
g:
	if k == d {
		goto h
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if A == 7 {
		goto a
	}
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	l = D + z*44
	if -1 < d {
		goto i
	}
	j = l + 4
j:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	if n == F {
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+4))
	H = *I(p.Add(a, v(u(l0))+16))
	J = Fn30703(m, n, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto k
	}
	c = *I(p.Add(a, v(u(l0))+12))
	if J < 1 {
		goto l
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	o = N + -48
	if 22 < u(o) {
		goto b
	}
	if i(1)<<(uint(o)%32)&4194307 == 0 {
		goto b
	}
	O = 1
	*B(p.Add(a, v(u(c))+9)) = b(O)
m:
	R = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = R | 1
	e = *I(p.Add(a, v(u(l0))+12))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 1, 1))))
	if q == 70 {
		goto n
	}
	if q != 48 {
		goto o
	}
n:
	T = 1
	*B(p.Add(a, v(u(e))+9)) = b(T)
p:
	f = *I(p.Add(a, v(u(l0))+12))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 2, 1))))
	r = X + -48
	if 22 < u(r) {
		goto c
	}
	if i(1)<<(uint(r)%32)&4194307 == 0 {
		goto c
	}
	Y = 1
	*B(p.Add(a, v(u(f))+9)) = b(Y)
q:
	w = 4
r:
	ak = *I(p.Add(a, v(u(l0))+20))
	x = ak | w
	*I(p.Add(a, v(u(l0))+20)) = x
	if x == 7 {
		y = 1
		goto s
	}
	al = *I(p.Add(a, v(u(l0))+12))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 9, 1))))
	y = am
s:
	an = y & 1
	*B(p.Add(a, v(u(l0))+8)) = b(an)
a:
	d = d + 1
	h = h + 24
	goto g
e:
	k = l3
	goto f
h:
	return
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	j = E + h
	goto j
k:
	return
l:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 7, 1))))
	if s == 70 {
		goto t
	}
	if s != 48 {
		goto u
	}
t:
	ac = 1
	*B(p.Add(a, v(u(c))+9)) = b(ac)
v:
	g = *I(p.Add(a, v(u(l0))+12))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 6, 1))))
	t = ag + -48
	if 22 < u(t) {
		goto d
	}
	if i(1)<<(uint(t)%32)&4194307 == 0 {
		goto d
	}
	ah = 1
	*B(p.Add(a, v(u(g))+9)) = b(ah)
w:
	w = 2
	goto r
b:
	P = i(*B(p.Add(a, u(c))))
	if 247 < u((P+-58)&255) {
		goto x
	}
	Q = 50
	*B(p.Add(a, u(c))) = b(Q)
x:
	goto m
o:
	U = i(*B(p.Add(a, v(u(e))+1)))
	if 246 < u((U+-58)&255) {
		goto y
	}
	V = 49
	*B(p.Add(a, v(u(e))+1)) = b(V)
y:
	goto p
c:
	Z = i(*B(p.Add(a, v(u(f))+2)))
	if 247 < u((Z+-58)&255) {
		goto z
	}
	aa = 50
	*B(p.Add(a, v(u(f))+2)) = b(aa)
z:
	goto q
u:
	ad = i(*B(p.Add(a, v(u(c))+7)))
	if 246 < u((ad+-58)&255) {
		goto A
	}
	ae = 49
	*B(p.Add(a, v(u(c))+7)) = b(ae)
A:
	goto v
d:
	ai = i(*B(p.Add(a, v(u(g))+6)))
	if 247 < u((ai+-58)&255) {
		goto B
	}
	aj = 50
	*B(p.Add(a, v(u(g))+6)) = b(aj)
B:
	goto w
}
func Fn38117(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, w, x, y, g, z, A, C, D, h, E, c, F, j, G, H i
	var J, K, k, L, N, O, l, n, o, q, P, Q, R, S, T, U i
	var V, W, d, X, Y, Z, aa, ab, ac, r, ad, ae, af, ag, ah, ai i
	var s, aj, e, ak, al, f i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if u(x) < 2 {
		f = 1
		goto b
	}
	g = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if z == 15 {
		f = g
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, v(u(l0))+8))
	h = Fn30711(m, A, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	if h < 1 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if j == 70 {
		goto e
	}
	if j != 48 {
		goto f
	}
e:
	G = 1
	*B(p.Add(a, v(u(c))+9)) = b(G)
g:
	l = 1
h:
	n = *I(p.Add(a, v(u(l0))+16))
	o = n | l
	*I(p.Add(a, v(u(l0))+16)) = o
	q = 12
	if n&q == q {
		e = o
		goto c
	}
	P = *I(p.Add(a, v(u(l0))+12))
	Q = *I(p.Add(a, v(u(l1))+4))
	R = Fn29384(m, P, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto i
	}
	T = *I(p.Add(a, v(u(l0))+12))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	V = Fn29384(m, T, U+-24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto j
	}
i:
	d = *I(p.Add(a, v(u(l0))+4))
	if h < 1 {
		goto k
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 3, 1))))
	if Y != 70 {
		goto l
	}
	Z = 1
	*B(p.Add(a, v(u(d))+9)) = b(Z)
m:
	ac = *I(p.Add(a, v(u(l0))+16))
	r = ac | 4
	*I(p.Add(a, v(u(l0))+16)) = r
	e = r
c:
	if e == 15 {
		f = g
		goto b
	}
	ak = *I(p.Add(a, v(u(l0))+4))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 9, 1))))
	f = al ^ 1
b:
	return f & 1
a:
	return 0
d:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 2, 1))))
	if k == 70 {
		goto n
	}
	if k != 48 {
		goto o
	}
n:
	L = 1
	*B(p.Add(a, v(u(c))+9)) = b(L)
p:
	l = 2
	goto h
f:
	H = i(*B(p.Add(a, u(c))))
	if 246 < u((H+-58)&255) {
		goto q
	}
	J = 49
	*B(p.Add(a, u(c))) = b(J)
q:
	goto g
o:
	N = i(*B(p.Add(a, v(u(c))+2)))
	if 246 < u((N+-58)&255) {
		goto r
	}
	O = 49
	*B(p.Add(a, v(u(c))+2)) = b(O)
r:
	goto p
j:
	aj = *I(p.Add(a, v(u(l0))+16))
	e = aj
	goto c
k:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 5, 1))))
	if ae != 70 {
		goto s
	}
	af = 1
	*B(p.Add(a, v(u(d))+9)) = b(af)
t:
	ai = *I(p.Add(a, v(u(l0))+16))
	s = ai | 8
	*I(p.Add(a, v(u(l0))+16)) = s
	e = s
	goto c
l:
	aa = i(*B(p.Add(a, v(u(d))+3)))
	if 245 < u((aa+-58)&255) {
		goto u
	}
	ab = 48
	*B(p.Add(a, v(u(d))+3)) = b(ab)
u:
	goto m
s:
	ag = i(*B(p.Add(a, v(u(d))+5)))
	if 245 < u((ag+-58)&255) {
		goto v
	}
	ah = 48
	*B(p.Add(a, v(u(d))+5)) = b(ah)
v:
	goto t
}
func Fn38424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, w, x, y, g, z, A, C, D, h, E, c, F, j, G, H i
	var J, K, k, L, N, O, l, n, o, q, P, Q, R, S, T, U i
	var V, W, d, X, Y, Z, aa, ab, ac, r, ad, ae, af, ag, ah, ai i
	var s, aj, e, ak, al, f i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if u(x) < 2 {
		f = 1
		goto b
	}
	g = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if z == 15 {
		f = g
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, v(u(l0))+8))
	h = Fn30373(m, A, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	if h < 1 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if j == 70 {
		goto e
	}
	if j != 48 {
		goto f
	}
e:
	G = 1
	*B(p.Add(a, v(u(c))+9)) = b(G)
g:
	l = 1
h:
	n = *I(p.Add(a, v(u(l0))+16))
	o = n | l
	*I(p.Add(a, v(u(l0))+16)) = o
	q = 12
	if n&q == q {
		e = o
		goto c
	}
	P = *I(p.Add(a, v(u(l0))+12))
	Q = *I(p.Add(a, v(u(l1))+4))
	R = Fn29337(m, P, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto i
	}
	T = *I(p.Add(a, v(u(l0))+12))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	V = Fn29337(m, T, U+-24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto j
	}
i:
	d = *I(p.Add(a, v(u(l0))+4))
	if h < 1 {
		goto k
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 3, 1))))
	if Y != 70 {
		goto l
	}
	Z = 1
	*B(p.Add(a, v(u(d))+9)) = b(Z)
m:
	ac = *I(p.Add(a, v(u(l0))+16))
	r = ac | 4
	*I(p.Add(a, v(u(l0))+16)) = r
	e = r
c:
	if e == 15 {
		f = g
		goto b
	}
	ak = *I(p.Add(a, v(u(l0))+4))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 9, 1))))
	f = al ^ 1
b:
	return f & 1
a:
	return 0
d:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 2, 1))))
	if k == 70 {
		goto n
	}
	if k != 48 {
		goto o
	}
n:
	L = 1
	*B(p.Add(a, v(u(c))+9)) = b(L)
p:
	l = 2
	goto h
f:
	H = i(*B(p.Add(a, u(c))))
	if 246 < u((H+-58)&255) {
		goto q
	}
	J = 49
	*B(p.Add(a, u(c))) = b(J)
q:
	goto g
o:
	N = i(*B(p.Add(a, v(u(c))+2)))
	if 246 < u((N+-58)&255) {
		goto r
	}
	O = 49
	*B(p.Add(a, v(u(c))+2)) = b(O)
r:
	goto p
j:
	aj = *I(p.Add(a, v(u(l0))+16))
	e = aj
	goto c
k:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 5, 1))))
	if ae != 70 {
		goto s
	}
	af = 1
	*B(p.Add(a, v(u(d))+9)) = b(af)
t:
	ai = *I(p.Add(a, v(u(l0))+16))
	s = ai | 8
	*I(p.Add(a, v(u(l0))+16)) = s
	e = s
	goto c
l:
	aa = i(*B(p.Add(a, v(u(d))+3)))
	if 245 < u((aa+-58)&255) {
		goto u
	}
	ab = 48
	*B(p.Add(a, v(u(d))+3)) = b(ab)
u:
	goto m
s:
	ag = i(*B(p.Add(a, v(u(d))+5)))
	if 245 < u((ag+-58)&255) {
		goto v
	}
	ah = 48
	*B(p.Add(a, v(u(d))+5)) = b(ah)
v:
	goto t
}
func Fn38521(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, w, x, y, g, z, A, C, D, h, E, c, F, j, G, H i
	var J, K, k, L, N, O, l, n, o, q, P, Q, R, S, T, U i
	var V, W, d, X, Y, Z, aa, ab, ac, r, ad, ae, af, ag, ah, ai i
	var s, aj, e, ak, al, f i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if u(x) < 2 {
		f = 1
		goto b
	}
	g = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if z == 15 {
		f = g
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, v(u(l0))+8))
	h = Fn30373(m, A, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	if h < 1 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if j == 70 {
		goto e
	}
	if j != 48 {
		goto f
	}
e:
	G = 1
	*B(p.Add(a, v(u(c))+9)) = b(G)
g:
	l = 1
h:
	n = *I(p.Add(a, v(u(l0))+16))
	o = n | l
	*I(p.Add(a, v(u(l0))+16)) = o
	q = 12
	if n&q == q {
		e = o
		goto c
	}
	P = *I(p.Add(a, v(u(l0))+12))
	Q = *I(p.Add(a, v(u(l1))+4))
	R = Fn29337(m, P, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto i
	}
	T = *I(p.Add(a, v(u(l0))+12))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	V = Fn29337(m, T, U+-24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto j
	}
i:
	d = *I(p.Add(a, v(u(l0))+4))
	if h < 1 {
		goto k
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 1, 1))))
	if Y != 70 {
		goto l
	}
	Z = 1
	*B(p.Add(a, v(u(d))+9)) = b(Z)
m:
	ac = *I(p.Add(a, v(u(l0))+16))
	r = ac | 4
	*I(p.Add(a, v(u(l0))+16)) = r
	e = r
c:
	if e == 15 {
		f = g
		goto b
	}
	ak = *I(p.Add(a, v(u(l0))+4))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 9, 1))))
	f = al ^ 1
b:
	return f & 1
a:
	return 0
d:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 6, 1))))
	if k == 70 {
		goto n
	}
	if k != 48 {
		goto o
	}
n:
	L = 1
	*B(p.Add(a, v(u(c))+9)) = b(L)
p:
	l = 2
	goto h
f:
	H = i(*B(p.Add(a, u(c))))
	if 246 < u((H+-58)&255) {
		goto q
	}
	J = 49
	*B(p.Add(a, u(c))) = b(J)
q:
	goto g
o:
	N = i(*B(p.Add(a, v(u(c))+6)))
	if 246 < u((N+-58)&255) {
		goto r
	}
	O = 49
	*B(p.Add(a, v(u(c))+6)) = b(O)
r:
	goto p
j:
	aj = *I(p.Add(a, v(u(l0))+16))
	e = aj
	goto c
k:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 7, 1))))
	if ae != 70 {
		goto s
	}
	af = 1
	*B(p.Add(a, v(u(d))+9)) = b(af)
t:
	ai = *I(p.Add(a, v(u(l0))+16))
	s = ai | 8
	*I(p.Add(a, v(u(l0))+16)) = s
	e = s
	goto c
l:
	aa = i(*B(p.Add(a, v(u(d))+1)))
	if 245 < u((aa+-58)&255) {
		goto u
	}
	ab = 48
	*B(p.Add(a, v(u(d))+1)) = b(ab)
u:
	goto m
s:
	ag = i(*B(p.Add(a, v(u(d))+7)))
	if 245 < u((ag+-58)&255) {
		goto v
	}
	ah = 48
	*B(p.Add(a, v(u(d))+7)) = b(ah)
v:
	goto t
}
func Fn39042(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, w, x, y, g, z, A, C, D, h, E, c, F, j, G, H i
	var J, K, k, L, N, O, l, n, o, q, P, Q, R, S, T, U i
	var V, W, d, X, Y, Z, aa, ab, ac, r, ad, ae, af, ag, ah, ai i
	var s, aj, e, ak, al, f i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if u(x) < 2 {
		f = 1
		goto b
	}
	g = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if z == 15 {
		f = g
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, v(u(l0))+8))
	h = Fn29357(m, A, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	if h < 1 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if j == 70 {
		goto e
	}
	if j != 48 {
		goto f
	}
e:
	G = 1
	*B(p.Add(a, v(u(c))+9)) = b(G)
g:
	l = 1
h:
	n = *I(p.Add(a, v(u(l0))+16))
	o = n | l
	*I(p.Add(a, v(u(l0))+16)) = o
	q = 12
	if n&q == q {
		e = o
		goto c
	}
	P = *I(p.Add(a, v(u(l0))+12))
	Q = *I(p.Add(a, v(u(l1))+4))
	R = Fn29337(m, P, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto i
	}
	T = *I(p.Add(a, v(u(l0))+12))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	V = Fn29337(m, T, U+-24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto j
	}
i:
	d = *I(p.Add(a, v(u(l0))+4))
	if h < 1 {
		goto k
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 1, 1))))
	if Y != 70 {
		goto l
	}
	Z = 1
	*B(p.Add(a, v(u(d))+9)) = b(Z)
m:
	ac = *I(p.Add(a, v(u(l0))+16))
	r = ac | 4
	*I(p.Add(a, v(u(l0))+16)) = r
	e = r
c:
	if e == 15 {
		f = g
		goto b
	}
	ak = *I(p.Add(a, v(u(l0))+4))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 9, 1))))
	f = al ^ 1
b:
	return f & 1
a:
	return 0
d:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 6, 1))))
	if k == 70 {
		goto n
	}
	if k != 48 {
		goto o
	}
n:
	L = 1
	*B(p.Add(a, v(u(c))+9)) = b(L)
p:
	l = 2
	goto h
f:
	H = i(*B(p.Add(a, u(c))))
	if 246 < u((H+-58)&255) {
		goto q
	}
	J = 49
	*B(p.Add(a, u(c))) = b(J)
q:
	goto g
o:
	N = i(*B(p.Add(a, v(u(c))+6)))
	if 246 < u((N+-58)&255) {
		goto r
	}
	O = 49
	*B(p.Add(a, v(u(c))+6)) = b(O)
r:
	goto p
j:
	aj = *I(p.Add(a, v(u(l0))+16))
	e = aj
	goto c
k:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 7, 1))))
	if ae != 70 {
		goto s
	}
	af = 1
	*B(p.Add(a, v(u(d))+9)) = b(af)
t:
	ai = *I(p.Add(a, v(u(l0))+16))
	s = ai | 8
	*I(p.Add(a, v(u(l0))+16)) = s
	e = s
	goto c
l:
	aa = i(*B(p.Add(a, v(u(d))+1)))
	if 245 < u((aa+-58)&255) {
		goto u
	}
	ab = 48
	*B(p.Add(a, v(u(d))+1)) = b(ab)
u:
	goto m
s:
	ag = i(*B(p.Add(a, v(u(d))+7)))
	if 245 < u((ag+-58)&255) {
		goto v
	}
	ah = 48
	*B(p.Add(a, v(u(d))+7)) = b(ah)
v:
	goto t
}
func Fn39108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, z, d, h, A, C, D, l, E, j, n, F, G, H, J, K i
	var c, L, N, o, O, P, Q, R, e, S, q, T, U, V, f, W i
	var X, r, Y, Z, aa, ab, s, ac, ad, ae, g, af, ag, t, ah, ai i
	var aj, w, ak, x, al, am, y, an i
	if l2 < l3 {
		goto e
	}
	k = l2
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	d = l2
	h = l2 * 24
g:
	if k == d {
		goto h
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if A == 7 {
		goto a
	}
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	l = D + z*44
	if -1 < d {
		goto i
	}
	j = l + 4
j:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	if n == F {
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+4))
	H = *I(p.Add(a, v(u(l0))+16))
	J = Fn29357(m, n, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto k
	}
	c = *I(p.Add(a, v(u(l0))+12))
	if J < 1 {
		goto l
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	o = N + -48
	if 22 < u(o) {
		goto b
	}
	if i(1)<<(uint(o)%32)&4194307 == 0 {
		goto b
	}
	O = 1
	*B(p.Add(a, v(u(c))+9)) = b(O)
m:
	R = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = R | 1
	e = *I(p.Add(a, v(u(l0))+12))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 1, 1))))
	if q == 70 {
		goto n
	}
	if q != 48 {
		goto o
	}
n:
	T = 1
	*B(p.Add(a, v(u(e))+9)) = b(T)
p:
	f = *I(p.Add(a, v(u(l0))+12))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 2, 1))))
	r = X + -48
	if 22 < u(r) {
		goto c
	}
	if i(1)<<(uint(r)%32)&4194307 == 0 {
		goto c
	}
	Y = 1
	*B(p.Add(a, v(u(f))+9)) = b(Y)
q:
	w = 4
r:
	ak = *I(p.Add(a, v(u(l0))+20))
	x = ak | w
	*I(p.Add(a, v(u(l0))+20)) = x
	if x == 7 {
		y = 1
		goto s
	}
	al = *I(p.Add(a, v(u(l0))+12))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 9, 1))))
	y = am
s:
	an = y & 1
	*B(p.Add(a, v(u(l0))+8)) = b(an)
a:
	d = d + 1
	h = h + 24
	goto g
e:
	k = l3
	goto f
h:
	return
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	j = E + h
	goto j
k:
	return
l:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 7, 1))))
	if s == 70 {
		goto t
	}
	if s != 48 {
		goto u
	}
t:
	ac = 1
	*B(p.Add(a, v(u(c))+9)) = b(ac)
v:
	g = *I(p.Add(a, v(u(l0))+12))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 6, 1))))
	t = ag + -48
	if 22 < u(t) {
		goto d
	}
	if i(1)<<(uint(t)%32)&4194307 == 0 {
		goto d
	}
	ah = 1
	*B(p.Add(a, v(u(g))+9)) = b(ah)
w:
	w = 2
	goto r
b:
	P = i(*B(p.Add(a, u(c))))
	if 247 < u((P+-58)&255) {
		goto x
	}
	Q = 50
	*B(p.Add(a, u(c))) = b(Q)
x:
	goto m
o:
	U = i(*B(p.Add(a, v(u(e))+1)))
	if 246 < u((U+-58)&255) {
		goto y
	}
	V = 49
	*B(p.Add(a, v(u(e))+1)) = b(V)
y:
	goto p
c:
	Z = i(*B(p.Add(a, v(u(f))+2)))
	if 247 < u((Z+-58)&255) {
		goto z
	}
	aa = 50
	*B(p.Add(a, v(u(f))+2)) = b(aa)
z:
	goto q
u:
	ad = i(*B(p.Add(a, v(u(c))+7)))
	if 246 < u((ad+-58)&255) {
		goto A
	}
	ae = 49
	*B(p.Add(a, v(u(c))+7)) = b(ae)
A:
	goto v
d:
	ai = i(*B(p.Add(a, v(u(g))+6)))
	if 247 < u((ai+-58)&255) {
		goto B
	}
	aj = 50
	*B(p.Add(a, v(u(g))+6)) = b(aj)
B:
	goto w
}
func Fn39460(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, w, g, x, h, y, z, A, j, C, e, D, E, F i
	var f, k, l, n, G, H, J, K, L, N, O, P, Q, o, R, S i
	var T, q, U, c, V, W, d i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if u(t) < 2 {
		d = 1
		goto b
	}
	g = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if x == 15 {
		d = g
		goto b
	}
	h = 1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, v(u(l0))+8))
	j = Fn30703(m, y, z, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	if j < 1 {
		goto e
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if 246 < u((D+-58)&255) {
		f = h
		goto d
	}
	E = 49
	*B(p.Add(a, u(e))) = b(E)
	f = h
d:
	k = *I(p.Add(a, v(u(l0))+16))
	l = k | f
	*I(p.Add(a, v(u(l0))+16)) = l
	n = 12
	if k&n == n {
		c = l
		goto c
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = *I(p.Add(a, v(u(l1))+4))
	J = Fn29384(m, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto f
	}
	L = *I(p.Add(a, v(u(l0))+12))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	O = Fn29384(m, L, N+-24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto g
	}
f:
	if j < 1 {
		goto h
	}
	Q = *I(p.Add(a, v(u(l0))+16))
	o = Q | 4
	*I(p.Add(a, v(u(l0))+16)) = o
	c = o
c:
	if c == 15 {
		d = g
		goto b
	}
	V = *I(p.Add(a, v(u(l0))+4))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 9, 1))))
	d = W ^ 1
b:
	return d & 1
a:
	return 0
e:
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 9, 1))) = b(F)
	f = 2
	goto d
g:
	U = *I(p.Add(a, v(u(l0))+16))
	c = U
	goto c
h:
	R = *I(p.Add(a, v(u(l0))+4))
	S = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 9, 1))) = b(S)
	T = *I(p.Add(a, v(u(l0))+16))
	q = T | 8
	*I(p.Add(a, v(u(l0))+16)) = q
	c = q
	goto c
}
func Fn39471(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, w, g, x, h, y, z, A, j, C, e, D, E, F i
	var f, k, l, n, G, H, J, K, L, N, O, P, Q, o, R, S i
	var T, q, U, c, V, W, d i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if u(t) < 2 {
		d = 1
		goto b
	}
	g = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if x == 15 {
		d = g
		goto b
	}
	h = 1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, v(u(l0))+8))
	j = Fn30711(m, y, z, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	if j < 1 {
		goto e
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if 246 < u((D+-58)&255) {
		f = h
		goto d
	}
	E = 49
	*B(p.Add(a, u(e))) = b(E)
	f = h
d:
	k = *I(p.Add(a, v(u(l0))+16))
	l = k | f
	*I(p.Add(a, v(u(l0))+16)) = l
	n = 12
	if k&n == n {
		c = l
		goto c
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = *I(p.Add(a, v(u(l1))+4))
	J = Fn29384(m, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto f
	}
	L = *I(p.Add(a, v(u(l0))+12))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	O = Fn29384(m, L, N+-24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto g
	}
f:
	if j < 1 {
		goto h
	}
	Q = *I(p.Add(a, v(u(l0))+16))
	o = Q | 4
	*I(p.Add(a, v(u(l0))+16)) = o
	c = o
c:
	if c == 15 {
		d = g
		goto b
	}
	V = *I(p.Add(a, v(u(l0))+4))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 9, 1))))
	d = W ^ 1
b:
	return d & 1
a:
	return 0
e:
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 9, 1))) = b(F)
	f = 2
	goto d
g:
	U = *I(p.Add(a, v(u(l0))+16))
	c = U
	goto c
h:
	R = *I(p.Add(a, v(u(l0))+4))
	S = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 9, 1))) = b(S)
	T = *I(p.Add(a, v(u(l0))+16))
	q = T | 8
	*I(p.Add(a, v(u(l0))+16)) = q
	c = q
	goto c
}
func Fn39592(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, w, g, x, h, y, z, A, j, C, e, D, E, F i
	var f, k, l, n, G, H, J, K, L, N, O, P, Q, o, R, S i
	var T, q, U, c, V, W, d i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if u(t) < 2 {
		d = 1
		goto b
	}
	g = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if x == 15 {
		d = g
		goto b
	}
	h = 1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, v(u(l0))+8))
	j = Fn29357(m, y, z, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	if j < 1 {
		goto e
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if 246 < u((D+-58)&255) {
		f = h
		goto d
	}
	E = 49
	*B(p.Add(a, u(e))) = b(E)
	f = h
d:
	k = *I(p.Add(a, v(u(l0))+16))
	l = k | f
	*I(p.Add(a, v(u(l0))+16)) = l
	n = 12
	if k&n == n {
		c = l
		goto c
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = *I(p.Add(a, v(u(l1))+4))
	J = Fn29337(m, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto f
	}
	L = *I(p.Add(a, v(u(l0))+12))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	O = Fn29337(m, L, N+-24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto g
	}
f:
	if j < 1 {
		goto h
	}
	Q = *I(p.Add(a, v(u(l0))+16))
	o = Q | 4
	*I(p.Add(a, v(u(l0))+16)) = o
	c = o
c:
	if c == 15 {
		d = g
		goto b
	}
	V = *I(p.Add(a, v(u(l0))+4))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 9, 1))))
	d = W ^ 1
b:
	return d & 1
a:
	return 0
e:
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 9, 1))) = b(F)
	f = 2
	goto d
g:
	U = *I(p.Add(a, v(u(l0))+16))
	c = U
	goto c
h:
	R = *I(p.Add(a, v(u(l0))+4))
	S = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 9, 1))) = b(S)
	T = *I(p.Add(a, v(u(l0))+16))
	q = T | 8
	*I(p.Add(a, v(u(l0))+16)) = q
	c = q
	goto c
}
func Fn39603(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, w, g, x, h, y, z, A, j, C, e, D, E, F i
	var f, k, l, n, G, H, J, K, L, N, O, P, Q, o, R, S i
	var T, q, U, c, V, W, d i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if u(t) < 2 {
		d = 1
		goto b
	}
	g = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if x == 15 {
		d = g
		goto b
	}
	h = 1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, v(u(l0))+8))
	j = Fn30373(m, y, z, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	if j < 1 {
		goto e
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if 246 < u((D+-58)&255) {
		f = h
		goto d
	}
	E = 49
	*B(p.Add(a, u(e))) = b(E)
	f = h
d:
	k = *I(p.Add(a, v(u(l0))+16))
	l = k | f
	*I(p.Add(a, v(u(l0))+16)) = l
	n = 12
	if k&n == n {
		c = l
		goto c
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = *I(p.Add(a, v(u(l1))+4))
	J = Fn29337(m, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto f
	}
	L = *I(p.Add(a, v(u(l0))+12))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	O = Fn29337(m, L, N+-24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto g
	}
f:
	if j < 1 {
		goto h
	}
	Q = *I(p.Add(a, v(u(l0))+16))
	o = Q | 4
	*I(p.Add(a, v(u(l0))+16)) = o
	c = o
c:
	if c == 15 {
		d = g
		goto b
	}
	V = *I(p.Add(a, v(u(l0))+4))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 9, 1))))
	d = W ^ 1
b:
	return d & 1
a:
	return 0
e:
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 9, 1))) = b(F)
	f = 2
	goto d
g:
	U = *I(p.Add(a, v(u(l0))+16))
	c = U
	goto c
h:
	R = *I(p.Add(a, v(u(l0))+4))
	S = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 9, 1))) = b(S)
	T = *I(p.Add(a, v(u(l0))+16))
	q = T | 8
	*I(p.Add(a, v(u(l0))+16)) = q
	c = q
	goto c
}
func Fn39976(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, w, x, g, c, y, z, A, B, h, C, P, e, k, b, l i
	var n, o, Q, E, F, G, q, f, H, K, L, N, r, O i
	var R, S, T, s, U, V, W d
	var X, Y, Z j
	if l1 < 2 {
		goto a
	}
	t = i(u(l1+-2) >> 1)
	w = l2 - l0
	if t < w>>5 {
		goto a
	}
	x = w >> 4
	g = x + 1
	c = l0 + g<<5
	y = x + 2
	if l1 <= y {
		h = c
		C = g
		goto b
	}
	R = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	S = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	z = base.F64_gt(R, S)
	if z != 0 {
		goto c
	}
	A = g
d:
	if z != 0 {
		goto e
	}
	B = 0
f:
	h = c + B
	C = A
b:
	T = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	if base.F64_gt(T, s) != 0 {
		goto a
	}
	X = *J(p.Add(a, v(u(l2))+16))
	P = *I(p.Add(a, u(l2)))
	k = l2
	l = h
	o = C
	e = k
	b = l
	n = o
g:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = Q
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = Y
	E = 24
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(b+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+E)), 0, 8))) = Z
	if t < n {
		goto h
	}
	F = 1
	G = n << (uint(F) % 32)
	q = G | F
	f = l0 + q<<5
	H = G + 2
	if l1 <= H {
		r = f
		O = q
		goto i
	}
	U = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	V = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	K = base.F64_gt(U, V)
	if K != 0 {
		goto j
	}
	L = q
k:
	if K != 0 {
		goto l
	}
	N = 0
m:
	r = f + N
	O = L
i:
	W = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8)))
	if base.F64_gt(W, s) == 0 {
		k = b
		l = r
		o = O
		e = k
		b = l
		n = o
		goto g
	}
h:
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = s
	*J(p.Add(a, v(u(b))+16)) = X
	*I(p.Add(a, u(b))) = P
a:
	return
c:
	A = y
	goto d
e:
	B = 32
	goto f
j:
	L = H
	goto k
l:
	N = 32
	goto m
}
func Fn40231(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, w, x, g, c, y, z, A, B, h, C, P, e, k, b, l i
	var n, o, Q, E, F, G, q, f, H, K, L, N, r, O i
	var R, S, T, s, U, V, W d
	var X, Y, Z j
	if l1 < 2 {
		goto a
	}
	t = i(u(l1+-2) >> 1)
	w = l2 - l0
	if t < w>>5 {
		goto a
	}
	x = w >> 4
	g = x + 1
	c = l0 + g<<5
	y = x + 2
	if l1 <= y {
		h = c
		C = g
		goto b
	}
	R = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	S = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	z = base.F64_gt(R, S)
	if z != 0 {
		goto c
	}
	A = g
d:
	if z != 0 {
		goto e
	}
	B = 0
f:
	h = c + B
	C = A
b:
	T = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	if base.F64_gt(T, s) != 0 {
		goto a
	}
	X = *J(p.Add(a, v(u(l2))+16))
	P = *I(p.Add(a, u(l2)))
	k = l2
	l = h
	o = C
	e = k
	b = l
	n = o
g:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = Q
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = Y
	E = 24
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(b+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+E)), 0, 8))) = Z
	if t < n {
		goto h
	}
	F = 1
	G = n << (uint(F) % 32)
	q = G | F
	f = l0 + q<<5
	H = G + 2
	if l1 <= H {
		r = f
		O = q
		goto i
	}
	U = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	V = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	K = base.F64_gt(U, V)
	if K != 0 {
		goto j
	}
	L = q
k:
	if K != 0 {
		goto l
	}
	N = 0
m:
	r = f + N
	O = L
i:
	W = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8)))
	if base.F64_gt(W, s) == 0 {
		k = b
		l = r
		o = O
		e = k
		b = l
		n = o
		goto g
	}
h:
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = s
	*J(p.Add(a, v(u(b))+16)) = X
	*I(p.Add(a, u(b))) = P
a:
	return
c:
	A = y
	goto d
e:
	B = 32
	goto f
j:
	L = H
	goto k
l:
	N = 32
	goto m
}
func Fn40343(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var w, b, x, y, z, A, B, C, e, E, F, l, n, G, H, K i
	var L, g, o, h, N, q i
	var f, c, O, P, Q, R, k, r, s, t d
	var S, T j
	w = m.G0
	b = w - 16
	m.G0 = b
	Fn40306(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn40306(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 44, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = d(0)
	e = 0
b:
	if e == B {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn40306(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = 8
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l2+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8))) = S
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = T
	n = E + e*24
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 44, 4)))
	K = m.T0[H].(func(*base.Module, i) i)(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = K
	c = d(0)
	o = 1
	h = 0
d:
	if g == 0 {
		goto e
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = N + h
	O = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	R = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	k = Fn40216(m, O, P, Q, R, b)
	a = m.M
	if base.F64_lt(k, c) != 0 {
		goto f
	}
	r = c
g:
	if o&1 != 0 {
		goto h
	}
	s = r
i:
	g = g + -1
	c = s
	o = 0
	h = h + 24
	goto d
a:
	return d(0)
c:
	m.G0 = b + 16
	return f
e:
	if base.F64_gt(c, f) != 0 {
		goto j
	}
	t = f
k:
	f = t
	e = e + 1
	goto b
f:
	r = k
	goto g
h:
	s = k
	goto i
j:
	t = c
	goto k
}
func Fn40998(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, h d
	var b, j, k, c, l, n i
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if base.F64_gt(e, d(-180)) == 0 {
		goto b
	}
	if base.F64_le(e, d(180)) == 0 {
		goto b
	}
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	if base.F64_le(base.F64_abs(f), d(90)) != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10841392
		g = d(3.141592653589793)
		h = d(180)
		*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = base.F64_div(base.F64_mul(f, g), h)
		*D(p.Add(a, v(u(l0))+8)) = base.F64_div(base.F64_mul(e, g), h)
		return
	}
	c = Fn9036(m, 32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 4636033603912859648
	*J(p.Add(a, v(u(c))+16)) = -4587338432941916160
	*D(p.Add(a, v(u(c))+8)) = f
	*I(p.Add(a, u(c))) = 10891084
	Fn9040(m, c, 10755100, 3542)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = Fn9036(m, 32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4640537203540230144
	*J(p.Add(a, v(u(b))+16)) = -4582834833314545664
	*D(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, u(b))) = 10891064
	Fn9040(m, b, 10755044, 3542)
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
}
func Fn41963(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var P, c, Q, R, k, A, S, H, o, T, U, V, W, X, Y, l i
	var C, Z, aa, n, E, ab i
	var ac, h, ad, q, r, ae, af, ag, ah, e, ai, s, F, G, t, aj d
	var ak, K, al, L, N, am, O, an, b, ao, w, x, ap, aq, ar, as d
	var f, at, y, z, au, av, aw, ax, g, ay d
	var az j
	_, _ = W, X
	P = m.G0
	c = P - 32
	m.G0 = c
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	ac = *D(p.Add(a, v(u(l0))+16))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	R = m.G0
	k = R - 16
	m.G0 = k
	A = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(A) {
		goto e
	}
	if u(A) < 1045430272 {
		e = h
		goto a
	}
	ad = Fn11985(m, h, d(0), 0)
	a = m.M
	e = ad
a:
	m.G0 = k + 16
	if Q != 1 {
		goto f
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = e
	ai = *D(p.Add(a, v(u(l0))+8))
	H = 16
	s = *D(p.Add(a, base.MemoryEA(m, v(u(c+H)), 0, 8)))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l1+H)), 0, 8)))
	if base.F64_ge(F, d(1e-07)) == 0 {
		goto g
	}
	G = d(1)
	t = base.F64_mul(F, s)
	aj = Fn9283(m, base.F64_div(base.F64_sub(G, t), base.F64_add(t, G)))
	a = m.M
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(l1+32)), 0, 8)))
	K = base.F64_mul(base.F64_add(base.F64_mul(base.F64_div(d(-0.5), F), aj), base.F64_div(s, base.F64_sub(G, base.F64_mul(t, t)))), ak)
h:
	L = base.F64_mul(ai, K)
i:
	N = base.F64_sub(ac, L)
	if base.F64_lt(N, d(0)) == 0 {
		goto j
	}
	o = Fn41819(m, c+16, -20)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 412316860547
	*I(p.Add(a, v(u(c))+4)) = 575345
	*I(p.Add(a, u(c))) = 247782
	Fn41820(m, o, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if !(u(A) < 2146435072) {
		e = base.F64_sub(h, h)
		goto a
	}
	S = Fn11984(m, h, k)
	a = m.M
	q = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	r = *D(p.Add(a, u(k)))
	switch S & 3 {
	default:
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	}
	ae = Fn11985(m, r, q, 1)
	a = m.M
	e = ae
	goto a
n:
	ah = Fn11982(m, r, q)
	a = m.M
	e = base.F64_neg(ah)
	goto a
m:
	ag = Fn11985(m, r, q, 1)
	a = m.M
	e = base.F64_neg(ag)
	goto a
l:
	af = Fn11982(m, r, q)
	a = m.M
	e = af
	goto a
f:
	al = *D(p.Add(a, v(u(l0))+32))
	L = base.F64_mul(e, al)
	goto i
g:
	K = base.F64_add(s, s)
	goto h
j:
	am = *D(p.Add(a, v(u(l0))+24))
	O = base.F64_mul(base.F64_sqrt(N), am)
	an = *D(p.Add(a, v(u(l0))+8))
	b = base.F64_mul(l2, an)
	Y = m.G0
	l = Y - 16
	m.G0 = l
	C = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(C) {
		goto o
	}
	if u(C) < 1045430272 {
		f = b
		goto b
	}
	ao = Fn11985(m, b, d(0), 0)
	a = m.M
	f = ao
b:
	m.G0 = l + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(O, f)
	aa = m.G0
	n = aa - 16
	m.G0 = n
	E = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(E) {
		goto p
	}
	if u(E) < 1044816030 {
		g = d(1)
		goto c
	}
	at = Fn11982(m, b, d(0))
	a = m.M
	g = at
c:
	m.G0 = n + 16
	ay = *D(p.Add(a, v(u(l0))+40))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_sub(ay, base.F64_mul(O, g))
	m.G0 = c + 32
	return
d:
	return
k:
	V = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 10891920
	W = Fn8971(m, o+8)
	a = m.M
	X = Fn8959(m, o)
	a = m.M
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto d
o:
	if !(u(C) < 2146435072) {
		f = base.F64_sub(b, b)
		goto b
	}
	Z = Fn11984(m, b, l)
	a = m.M
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	x = *D(p.Add(a, u(l)))
	switch Z & 3 {
	default:
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	}
	ap = Fn11985(m, x, w, 1)
	a = m.M
	f = ap
	goto b
s:
	as = Fn11982(m, x, w)
	a = m.M
	f = base.F64_neg(as)
	goto b
r:
	ar = Fn11985(m, x, w, 1)
	a = m.M
	f = base.F64_neg(ar)
	goto b
q:
	aq = Fn11982(m, x, w)
	a = m.M
	f = aq
	goto b
p:
	if !(u(E) < 2146435072) {
		g = base.F64_sub(b, b)
		goto c
	}
	ab = Fn11984(m, b, n)
	a = m.M
	y = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	z = *D(p.Add(a, u(n)))
	switch ab & 3 {
	default:
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	}
	au = Fn11982(m, z, y)
	a = m.M
	g = au
	goto c
v:
	ax = Fn11985(m, z, y, 1)
	a = m.M
	g = ax
	goto c
u:
	aw = Fn11982(m, z, y)
	a = m.M
	g = base.F64_neg(aw)
	goto c
t:
	av = Fn11985(m, z, y, 1)
	a = m.M
	g = base.F64_neg(av)
	goto c
}
func Fn42594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var I, K, L, N, y, z, O, g, t, P, Q, h, w, R, S, k i
	var x, T i
	var U, A, V, l, b, W, X, Y, Z, n, aa, o, q, ab, ac, ad d
	var ae, c, B, e, af, r, s, ag, ah, ai, aj, f, C, E, F, G d
	var H d
	I = base.AtomicLoad32_8u(m, i(0), i(18375328))
	if I&1 != 0 {
		goto d
	}
	K = Fn8947(m, 18375328)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto e
	}
	if K == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375320, 8))) = 4609753056924675352
	Fn8949(m, 18375328)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
d:
	U = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	A = base.F64_mul(U, d(0.5))
	V = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	y = -10
	l = V
f:
	z = y + 1
	if z == 0 {
		goto g
	}
	b = base.F64_mul(l, d(0.5))
	O = m.G0
	g = O - 16
	m.G0 = g
	t = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(t) {
		goto h
	}
	if u(t) < 1044381696 {
		n = b
		goto c
	}
	W = Fn11988(m, b, d(0), 0)
	a = m.M
	n = W
c:
	m.G0 = g + 16
	Q = m.G0
	h = Q - 16
	m.G0 = h
	w = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(w) {
		goto i
	}
	if u(w) < 1044816030 {
		c = d(1)
		goto a
	}
	aa = Fn11982(m, b, d(0))
	a = m.M
	c = aa
a:
	m.G0 = h + 16
	B = base.F64_div(base.F64_sub(base.F64_sub(l, n), A), base.F64_sub(d(1), base.F64_div(d(0.5), base.F64_mul(c, c))))
	e = base.F64_sub(l, B)
	if base.F64_lt(base.F64_abs(B), d(1e-07)) == 0 {
		y = z
		l = e
		goto f
	}
	*D(p.Add(a, u(l5))) = e
	S = m.G0
	k = S - 16
	m.G0 = k
	x = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(x) {
		goto j
	}
	if u(x) < 1044816030 {
		f = d(1)
		goto b
	}
	af = Fn11982(m, e, d(0))
	a = m.M
	f = af
b:
	m.G0 = k + 16
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	H = base.F64_div(base.F64_add(C, C), base.F64_add(f, d(1)))
k:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = H
	return
e:
	return
g:
	E = *D(p.Add(a, base.MemoryEA(m, 0, 18375320, 8)))
	if base.F64_lt(A, d(0)) != 0 {
		goto l
	}
	F = E
m:
	*D(p.Add(a, u(l5))) = F
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	H = base.F64_add(G, G)
	goto k
h:
	if !(u(t) < 2146435072) {
		n = base.F64_sub(b, b)
		goto c
	}
	P = Fn11984(m, b, g)
	a = m.M
	X = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	Z = Fn11988(m, X, Y, P&1)
	a = m.M
	n = Z
	goto c
i:
	if !(u(w) < 2146435072) {
		c = base.F64_sub(b, b)
		goto a
	}
	R = Fn11984(m, b, h)
	a = m.M
	o = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	q = *D(p.Add(a, u(h)))
	switch R & 3 {
	default:
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	}
	ab = Fn11982(m, q, o)
	a = m.M
	c = ab
	goto a
p:
	ae = Fn11985(m, q, o, 1)
	a = m.M
	c = ae
	goto a
o:
	ad = Fn11982(m, q, o)
	a = m.M
	c = base.F64_neg(ad)
	goto a
n:
	ac = Fn11985(m, q, o, 1)
	a = m.M
	c = base.F64_neg(ac)
	goto a
j:
	if !(u(x) < 2146435072) {
		f = base.F64_sub(e, e)
		goto b
	}
	T = Fn11984(m, e, k)
	a = m.M
	r = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	s = *D(p.Add(a, u(k)))
	switch T & 3 {
	default:
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	}
	ag = Fn11982(m, s, r)
	a = m.M
	f = ag
	goto b
s:
	aj = Fn11985(m, s, r, 1)
	a = m.M
	f = aj
	goto b
r:
	ai = Fn11982(m, s, r)
	a = m.M
	f = base.F64_neg(ai)
	goto b
q:
	ah = Fn11985(m, s, r, 1)
	a = m.M
	f = base.F64_neg(ah)
	goto b
l:
	F = base.F64_neg(E)
	goto m
}
func Fn43651(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, c, x, n, y, e, z, A, C, D, E, F, h, d, G, o i
	var H, g, j, l, q, r, J, K, L, N, f, s, O, t, P, Q i
	_ = K
	w = m.G0
	c = w - 144
	m.G0 = c
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 741, 1))) = b(x)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 72, 4)))
	if y != 3 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 600, 4)))
	if 1597 < e {
		goto f
	}
	if e == 1026 {
		goto a
	}
	if e != 1197 {
		goto b
	}
a:
	m.G0 = c + 144
	return
b:
	z = m.G1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+496)), 0, 4)))
	if A != 22 {
		goto g
	}
	if l2 == 0 {
		goto h
	}
	Fn52178(m, 1197, 16, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	goto a
f:
	if e == 1598 {
		goto a
	}
	if e == 1705 {
		goto a
	}
	goto b
g:
	E = *I(p.Add(a, v(u(l0))+32))
	F = m.G4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	d = c + 16
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(G)
	o = h + -120
	if 89 < u(o) {
		goto i
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(o<<2)), 11141184, 4)))
	g = d
	j = H
	l = 127
j:
	if l == 0 {
		goto k
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(q)
	r = 1
	if q != 0 {
		g = g + r
		j = j + r
		l = l + -1
		goto j
	}
d:
	L = i(*B(p.Add(a, u(d))))
	if L == 0 {
		goto l
	}
	N = Fn9471(m, d, 276951)
	a = m.M
	if N != 0 {
		goto e
	}
l:
	f = 0
m:
	s = d + f
	if 127 == f {
		goto n
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[18]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(O)
	t = f + 1
	if t != 14 {
		f = t
		goto m
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	*I(p.Add(a, v(u(c))+4)) = h
	*I(p.Add(a, u(c))) = E
	Fn52178(m, 1026, 16, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	goto a
h:
	Fn52178(m, 1705, 16, 0)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto a
	}
c:
	return
i:
	K = Fn9475(m, h, d, 128)
	a = m.M
	goto d
k:
	J = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(J)
	goto d
n:
	P = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(P)
	goto e
}
func Fn43763(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, P, q, c, r, s, h, t, w, e, x, y, Q, R, d, S i
	var T, k, z, l, A, C, n, V, W, D, X, E, F, G, Y, H i
	var K, L, N, o, Z, O, f, aa, ab, ac, ad, ae, af, ag, b i
	var ah j
	g = 1
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18379848), 4)))))
	if P == g {
		b = g
		goto a
	}
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1440, 8)))
	if ah&262144 == 0 {
		b = g
		goto a
	}
	q = 1
	c = *I(p.Add(a, v(u(l0))+1024))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if r == q {
		goto d
	}
	s = 0
	H = r
	K = q
	L = c
	N = s
	o = s
e:
	if H != 9 {
		O = 0
		goto f
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 1026, 1))))
	O = Z
f:
	f = 1
	if (K|o|N)&f != 0 {
		goto g
	}
	aa = Fn43762(m, l0, 1786, 13099)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	return aa
a:
	return b
d:
	h = 1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 524, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 156, 4)))
	if w&h != 0 {
		A = h
		goto h
	}
	e = *I(p.Add(a, v(u(c))+68))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	if x == y {
		l = 1
		goto c
	}
	Q = *I(p.Add(a, v(u(e))+32))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	d = x
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(Q+R<<2+i(u(d)>>6)&67108860)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+d&255<<2)), 0, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 109, 1))))
	if y+-1 == d {
		l = k
		goto c
	}
	z = 1
	if k&z != 0 {
		d = d + z
		goto i
	}
	l = k
c:
	A = l & 1
h:
	C = *I(p.Add(a, v(u(t))+144))
	if C != 0 {
		E = h
		F = c
		G = C
		goto j
	}
	n = 0
	V = Fn14664(m, l0, n, n, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	D = *I(p.Add(a, v(u(l0))+1024))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	E = X
	F = D
	G = V
j:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 193, 1))))
	H = E
	K = A
	L = F
	N = i(u(Y&16) >> 4)
	o = w
	goto e
b:
	return 0
g:
	if (o|O)&1 == 0 {
		b = f
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1640, 4)))
	if ac != 1 {
		b = f
		goto a
	}
	ad = i(*B(p.Add(a, v(u(l0))+1442)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4584, 4)))
	if ad&24|ae == 0 {
		b = f
		goto a
	}
	af = Fn43762(m, l0, 3748, 13229)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	b = af
	goto a
}
func Fn43871(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, d, c, z, A, g, C, o, l, q, h, r, s, e, t, w i
	var D, n, E, F, x, G, H, k, J, K, L, f, N i
	var O j
	y = m.G0
	d = y - 32
	m.G0 = d
	c = Fn43876(m, d, l1, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	g = *I(p.Add(a, v(u(c))+4))
	if A != g {
		goto e
	}
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))) = b(C)
	f = g
f:
	*I(p.Add(a, u(c))) = 10998240
	if f == 0 {
		goto g
	}
	*I(p.Add(a, v(u(c))+8)) = f
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn9018(m, f, N-f)
	a = m.M
g:
	m.G0 = d + 32
	return
e:
	o = l0 + 140
	l = l0 + 144
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if q == 0 {
		goto b
	}
	h = q
	r = l
h:
	s = Fn28424(m, h+16, g)
	a = m.M
	if s != 0 {
		goto i
	}
	e = h
j:
	if s != 0 {
		goto k
	}
	t = 0
l:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 4)))
	if w != 0 {
		h = w
		r = e
		goto h
	}
	if e == l {
		goto b
	}
	D = Fn28424(m, g, e+16)
	a = m.M
	if D == 0 {
		n = e
		goto m
	}
b:
	n = l
m:
	if n == l0+144 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 156, 4)))
	if E == 1 {
		goto c
	}
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))) = b(F)
n:
	L = *I(p.Add(a, v(u(c))+4))
	f = L
	goto f
a:
	return
d:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 156, 4))) = l2
	goto n
o:
	H = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10998240
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if k == 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = k
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn9018(m, k, J-k)
	a = m.M
p:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto a
i:
	e = r
	goto j
k:
	t = 4
	goto l
c:
	x = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = x
	Fn14837(m, d+24, o, x, 9958345, d+20, d+19)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto o
	}
	goto d
	goto d
}
func Fn44209(m *base.Module, l0 int32) {
	a := m.M
	var b, h, j, k, l, e, f, n, o, q, d, r, s, t, w, x i
	var y, z, g, A, c, C, D i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 84, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 8))) = 64
	*I(p.Add(a, v(u(l0))+200)) = 1
	if k == 30 {
		goto c
	}
	e = l0 + 156
	f = Fn44210(m, b, e, 6)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+292)) = f
	if f == 64 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+200)) = 2
	c = f
b:
	C = *I(p.Add(a, v(u(l0))+136))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 160, 4)))
	*I(p.Add(a, v(u(l0))+296)) = D + c*112
c:
	return
a:
	return
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 21, 1))))
	if q&1 != 0 {
		goto e
	}
	d = Fn44210(m, b, e, 14)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+200)) = 4
	*I(p.Add(a, v(u(l0))+292)) = d
	if 63 < u(d) {
		c = d
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+64))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+d*112)), 0, 4)))
	x = Fn13858(m, s+4, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4))) = x
	z = *I(p.Add(a, v(u(l0))+292))
	c = z
	goto b
e:
	*I(p.Add(a, v(u(l0))+292)) = 64
	g = Fn44210(m, b, e, 6)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+292)) = g
	if g != 64 {
		*I(p.Add(a, v(u(l0))+200)) = 2
		c = g
		goto b
	}
	*I(p.Add(a, v(u(l0))+200)) = 3
	c = 64
	goto b
}
func Fn44715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var aq, ar, as, n, E, F, at, c, G, H, K, L, N, au, d, O i
	var P, Q, R, S, av, e, T, U, V, W, X, aw, f, Y, Z, aa i
	var ab, ac, w, ax, o, ad, ae, af, ay, q, ag, ah, ai, az, r, aj i
	var ak, al, aA, s, am, an, aB, t, ao, ap i
	var x, aC, aD, aE, g, aF, aG, aH, aI, aJ, aK, h, aL, aM, aN, aO j
	var aP, aQ, k, aR, aS, aT, aU, aV, aW, l, aX, aY, aZ, a0, a1, a2 j
	var y, a3, a4, a5, z, a6, a7, a8, A, a9, ba, bb, C, bc, bd, be j
	var D, bf, bg, bh j
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if aq != 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4))) = 0
		ar = 1
		*B(p.Add(a, u(l0))) = b(ar)
		as = m.G0
		n = as - 32
		E = n + 16
		x = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = x
		F = n + 24
		*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = x
		*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = x
		aC = *J(p.Add(a, v(u(n))+8))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+240)), 0, 8))) = aC
		aD = *J(p.Add(a, u(E)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+248)), 0, 8))) = aD
		aE = *J(p.Add(a, u(F)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+256)), 0, 8))) = aE
		*I(p.Add(a, v(u(l0))+184)) = 0
		at = m.G0
		c = at - 48
		G = c + 8
		g = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = g
		H = c + 16
		*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = g
		K = c + 24
		*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = g
		L = c + 32
		*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = g
		N = c + 40
		*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = g
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = g
		aF = *J(p.Add(a, u(c)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+136)), 0, 8))) = aF
		aG = *J(p.Add(a, u(G)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+144)), 0, 8))) = aG
		aH = *J(p.Add(a, u(H)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = aH
		aI = *J(p.Add(a, u(K)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+160)), 0, 8))) = aI
		aJ = *J(p.Add(a, u(L)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+168)), 0, 8))) = aJ
		aK = *J(p.Add(a, u(N)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+176)), 0, 8))) = aK
		*I(p.Add(a, v(u(l0))+236)) = 0
		au = m.G0
		d = au - 48
		O = d + 8
		h = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = h
		P = d + 16
		*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = h
		Q = d + 24
		*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = h
		R = d + 32
		*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = h
		S = d + 40
		*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = h
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = h
		aL = *J(p.Add(a, u(d)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+188)), 0, 8))) = aL
		aM = *J(p.Add(a, u(O)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+196)), 0, 8))) = aM
		aN = *J(p.Add(a, u(P)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+204)), 0, 8))) = aN
		aO = *J(p.Add(a, u(Q)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+212)), 0, 8))) = aO
		aP = *J(p.Add(a, u(R)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+220)), 0, 8))) = aP
		aQ = *J(p.Add(a, u(S)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+228)), 0, 8))) = aQ
		*I(p.Add(a, v(u(l0))+132)) = 0
		av = m.G0
		e = av - 48
		T = e + 8
		k = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = k
		U = e + 16
		*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = k
		V = e + 24
		*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = k
		W = e + 32
		*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = k
		X = e + 40
		*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = k
		*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = k
		aR = *J(p.Add(a, u(e)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+84)), 0, 8))) = aR
		aS = *J(p.Add(a, u(T)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+92)), 0, 8))) = aS
		aT = *J(p.Add(a, u(U)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+100)), 0, 8))) = aT
		aU = *J(p.Add(a, u(V)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+108)), 0, 8))) = aU
		aV = *J(p.Add(a, u(W)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+116)), 0, 8))) = aV
		aW = *J(p.Add(a, u(X)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+124)), 0, 8))) = aW
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 428, 4))) = 0
		aw = m.G0
		f = aw - 48
		Y = f + 8
		l = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = l
		Z = f + 16
		*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = l
		aa = f + 24
		*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = l
		ab = f + 32
		*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = l
		ac = f + 40
		*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = l
		*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = l
		aX = *J(p.Add(a, u(f)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+380)), 0, 8))) = aX
		aY = *J(p.Add(a, u(Y)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+388)), 0, 8))) = aY
		aZ = *J(p.Add(a, u(Z)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+396)), 0, 8))) = aZ
		a0 = *J(p.Add(a, u(aa)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+404)), 0, 8))) = a0
		a1 = *J(p.Add(a, u(ab)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+412)), 0, 8))) = a1
		a2 = *J(p.Add(a, u(ac)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+420)), 0, 8))) = a2
		*I(p.Add(a, v(u(l0))+292)) = 0
		w = l0 + 268
		ax = m.G0
		o = ax - 32
		ad = o + 16
		y = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = y
		ae = o + 24
		*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = y
		*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = y
		a3 = *J(p.Add(a, v(u(o))+8))
		*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = a3
		a4 = *J(p.Add(a, u(ad)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+276)), 0, 8))) = a4
		a5 = *J(p.Add(a, u(ae)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+284)), 0, 8))) = a5
		*I(p.Add(a, v(u(l0))+320)) = 0
		af = l0 + 296
		ay = m.G0
		q = ay - 32
		ag = q + 16
		z = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8))) = z
		ah = q + 24
		*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = z
		*J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = z
		a6 = *J(p.Add(a, v(u(q))+8))
		*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = a6
		a7 = *J(p.Add(a, u(ag)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+304)), 0, 8))) = a7
		a8 = *J(p.Add(a, u(ah)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+312)), 0, 8))) = a8
		*I(p.Add(a, v(u(l0))+348)) = 0
		ai = l0 + 324
		az = m.G0
		r = az - 32
		aj = r + 16
		A = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = A
		ak = r + 24
		*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8))) = A
		*J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = A
		a9 = *J(p.Add(a, v(u(r))+8))
		*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = a9
		ba = *J(p.Add(a, u(aj)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+332)), 0, 8))) = ba
		bb = *J(p.Add(a, u(ak)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+340)), 0, 8))) = bb
		*I(p.Add(a, v(u(l0))+376)) = 0
		al = l0 + 352
		aA = m.G0
		s = aA - 32
		am = s + 16
		C = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = C
		an = s + 24
		*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = C
		*J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = C
		bc = *J(p.Add(a, v(u(s))+8))
		*J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8))) = bc
		bd = *J(p.Add(a, u(am)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+360)), 0, 8))) = bd
		be = *J(p.Add(a, u(an)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+368)), 0, 8))) = be
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4))) = 0
		aB = m.G0
		t = aB - 32
		ao = t + 16
		D = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = D
		ap = t + 24
		*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = D
		*J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = D
		bf = *J(p.Add(a, v(u(t))+8))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+432)), 0, 8))) = bf
		bg = *J(p.Add(a, u(ao)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+440)), 0, 8))) = bg
		bh = *J(p.Add(a, u(ap)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+448)), 0, 8))) = bh
		*I(p.Add(a, v(u(l0))+80)) = w
		*I(p.Add(a, v(u(l0))+64)) = al
		*I(p.Add(a, v(u(l0))+48)) = ai
		*I(p.Add(a, v(u(l0))+32)) = af
		*I(p.Add(a, v(u(l0))+16)) = w
	}
	return
}
func Fn45010(m *base.Module, l0 int32) {
	a := m.M
	var f, c, b, g, h, k, l, n, d, o, q, r, s, t, w, x i
	var e, y, z, A, B, C, D, E, F, G i
	var H j
	_, _, _, _ = q, w, D, F
	f = m.G0
	c = f - 144
	m.G0 = c
	b = Fn15420(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn9639(m, b, 30223, 19)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = Fn9639(m, h, 545311, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	d = 17711136
	o = Fn9478(m, d)
	a = m.M
	q = Fn9639(m, l, d, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	Fn15195(m, l0, b+4, c+143)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e+-12)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+y)), 0, 4))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 9686584
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if -1 < A {
		goto c
	}
	B = *I(p.Add(a, v(u(b))+36))
	C = *I(p.Add(a, v(u(b))+44))
	Fn9018(m, B, C&2147483647)
	a = m.M
c:
	*I(p.Add(a, v(u(b))+4)) = 9686480
	D = Fn8423(m, b+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn8075(m, b+56)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.G0 = c + 144
	return
b:
	t = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = Fn15421(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn45042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var K, c, e, f, k, d, b, x, g, q, L, y, z, N, A, r i
	var l, s, n, C, O, t, D, P, E, w, Q, F, o i
	var R, S, T, U, V, h, G j
	K = m.G0
	c = K - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
	e = c + 12
	f = c + 8
	k = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		g = k
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if 250 < u(x) {
		goto f
	}
	*I(p.Add(a, u(f))) = d + -1
	*I(p.Add(a, u(e))) = b + 1
	R = j(*B(p.Add(a, u(b))))
	h = R
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = h
	g = 0
a:
	if g != 0 {
		goto g
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	if v(G) < 2 {
		goto h
	}
g:
	q = 0
	Fn52178(m, 1610, q, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	o = q
c:
	m.G0 = c + 16
	return o
h:
	if G == 0 {
		goto i
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	if y != -1 {
		D = y
		goto j
	}
	z = *I(p.Add(a, u(l2)))
	if z != 0 {
		goto k
	}
	t = 0
l:
	*I(p.Add(a, v(u(l2))+28)) = t
	D = t
j:
	P = *I(p.Add(a, v(u(c))+8))
	E = i(u(D+7) >> 3)
	if u(E) <= u(P) {
		goto m
	}
	w = 0
	Fn52178(m, 1610, w, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	o = w
	goto c
f:
	switch x + -251 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
	}
	if u(d) < 9 {
		g = k
		goto a
	}
	*I(p.Add(a, u(f))) = d + -9
	*I(p.Add(a, u(e))) = b + 9
	V = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 8)))
	h = V
	goto b
p:
	if u(d) < 4 {
		g = k
		goto a
	}
	*I(p.Add(a, u(f))) = d + -4
	*I(p.Add(a, u(e))) = b + 4
	T = j(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 2))))
	U = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	h = T | U<<16
	goto b
o:
	if u(d) < 3 {
		g = k
		goto a
	}
	*I(p.Add(a, u(f))) = d + -3
	*I(p.Add(a, u(e))) = b + 3
	S = j(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 2))))
	h = S
	goto b
n:
	*I(p.Add(a, u(f))) = d + -1
	*I(p.Add(a, u(e))) = b + 1
	h = 4294967295
	goto b
d:
	return 0
i:
	O = *I(p.Add(a, v(u(c))+12))
	o = O
	goto c
k:
	N = *I(p.Add(a, v(u(l2))+4))
	A = z
	r = N
	l = 0
q:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if s == 10 {
		n = l
		goto e
	}
	if s == 254 {
		n = l
		goto e
	}
	n = l + base.B2i32(s == 245)
e:
	C = A + -1
	if C == 0 {
		t = n
		goto l
	}
	A = C
	r = r + 1
	l = n
	goto q
m:
	F = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = F
	o = F + E
	goto c
}
func Fn45307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, d, l, n, o, q, r, s, t, w, x, y, z, A, B i
	var C, D, e, E, F, G, H, c, f, g, J, K, L, N, O, P i
	var Q, R, S, h i
	_, _, _, _ = o, x, L, R
	j = m.G0
	b = j - 16
	m.G0 = b
	if l1 != 0 {
		goto c
	}
	h = 1
d:
	m.G0 = b + 16
	return h
c:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	*I(p.Add(a, v(u(b))+8)) = d
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = m.T0[n].(func(*base.Module, i, i) i)(m, 1069588, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(b))+12))
	if r != 0 {
		goto e
	}
	c = 0
b:
	f = 0
	g = c
f:
	J = *I(p.Add(a, k[17]))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 8, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(b))+12))
	P = *I(p.Add(a, k[17]))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, O)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		h = f
		goto d
	}
a:
	return 0
e:
	s = 0
	t = *I(p.Add(a, k[17]))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, 446716, b+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(b))+8))
	if z == 0 {
		c = s
		goto b
	}
	A = *I(p.Add(a, v(u(b))+12))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	C = m.T0[B].(func(*base.Module) i)(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(b))+8))
	if C == 0 {
		c = e
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	F = m.T0[E].(func(*base.Module, i, i, i) i)(m, l1, l2, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(b))+8))
	f = base.B2i32(F != 0)
	g = H
	goto f
}
func Fn45350(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, g, n, c, o, q, d, r, s, t, w, f, x, y, z i
	var A, h, B, C, D, E, F, G, H, J, K, k, L, N, O, P i
	var Q, R, S, T, e, U, V, W, X i
	var Y, Z j
	_, _, _, _ = P, S, U, W
	l = m.G0
	b = l - 176
	m.G0 = b
	g = l0 + 8
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	c = Fn45978(m, b+92, g, l0+36, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+32))
	d = Fn45978(m, b+8, g, l0+20, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = *I(p.Add(a, v(u(l0))+4))
	t = Fn45984(m, c, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = 1
	if t != 0 {
		e = f
		goto d
	}
	x = Fn45988(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn45992(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = x | z
	B = Fn45980(m, c, h, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h|B != 0 {
		e = f
		goto d
	}
	D = *I(p.Add(a, v(u(l0))+4))
	E = Fn45984(m, d, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		e = f
		goto d
	}
	G = Fn45988(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = Fn45992(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = G | J
	L = Fn45980(m, d, k, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = k | L
d:
	U = Fn45979(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = Fn45979(m, c)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		m.G0 = b + 176
		return e
	}
b:
	return 0
c:
	R = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	S = Fn45979(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto b
a:
	O = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	P = Fn45979(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto c
}
func Fn45543(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, t, w, x, y, z, A j
	var b, c, B, d, C, e, f, D, g, E, F, G, h, k, H, l i
	var K, L, N, n, o, O, q, P i
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l0))) = s
	b = 8
	c = l0 + b
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = l1 + b
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, u(c))) = C
	*J(p.Add(a, u(l1))) = r
	*I(p.Add(a, u(d))) = B
	e = 20
	f = l0 + e
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = l1 + e
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, u(f))) = E
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8)))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 8)))
	*J(p.Add(a, v(u(l0))+12)) = w
	*J(p.Add(a, v(u(l1))+12)) = t
	*I(p.Add(a, u(g))) = D
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, v(u(l0))+24)) = G
	*I(p.Add(a, v(u(l1))+24)) = F
	h = 36
	k = l0 + h
	H = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = l1 + h
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(k))) = K
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8)))
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 8)))
	*J(p.Add(a, v(u(l0))+28)) = y
	*J(p.Add(a, v(u(l1))+28)) = x
	*I(p.Add(a, u(l))) = H
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = N
	*I(p.Add(a, v(u(l1))+40)) = L
	n = 52
	o = l0 + n
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = l1 + n
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, u(o))) = P
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 8)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 8)))
	*J(p.Add(a, v(u(l0))+44)) = A
	*J(p.Add(a, v(u(l1))+44)) = z
	*I(p.Add(a, u(q))) = O
	return
}
func Fn45646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, d, g, c, e, o, t, w, x, h, y, j, z, q, A, C i
	var D, k, f, l, r, n, E i
	s = m.G0
	d = s - 528
	m.G0 = d
	g = Fn9478(m, l2)
	a = m.M
	c = 0
c:
	e = l1 + c
	if c == 511 {
		goto d
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(o)
	if o != 0 {
		c = c + 1
		goto c
	}
e:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1516, 1))))
	if w == 0 {
		goto a
	}
	if g == 511 {
		j = e
		goto b
	}
	x = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(x)
	h = e + 1
	if g == 510 {
		j = h
		goto b
	}
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(y)
	q = h
f:
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	C = Fn27606(m, A, l0+1516, 16043552, d+16, 192, d+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	k = C + g + -511
	f = q
	l = d + 16
h:
	if k == 0 {
		goto i
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(r)
	n = 1
	if r != 0 {
		k = k + n
		f = f + n
		l = l + n
		goto h
	}
a:
	m.G0 = d + 528
	return l1
d:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))) = b(t)
	goto e
b:
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(z)
	q = j
	goto f
g:
	return 0
i:
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(E)
	goto a
}
func Fn46326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, d, k, l, n, e, f, o, q, g, r, s, t, w, x i
	var y, z, A, B, C, D, E, F, G, H, J, K, c, L, N i
	var O j
	_, _, _, _ = z, B, J, L
	h = m.G0
	b = h - 64
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = d
	base.MemoryFill(m, b+20, i(0), i(40))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = k
	*I(p.Add(a, v(u(d))+184)) = b + 16
	*I(p.Add(a, v(u(b))+12)) = 0
	l = Fn47061(m, d, l1, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 1
	if l != 0 {
		c = e
		goto b
	}
	f = *I(p.Add(a, v(u(b))+12))
	if f != 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if q < 0 {
		goto e
	}
	g = l1
f:
	*I(p.Add(a, u(b))) = g
	Fn52178(m, 3651, 0, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = e
b:
	L = Fn46843(m, b+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	m.G0 = b + 64
	return c
a:
	H = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	J = Fn46843(m, b+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
c:
	return 0
d:
	Fn46325(m, f, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+1028))
	w = *I(p.Add(a, v(u(b))+12))
	x = Fn47071(m, t, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto g
	}
	z = Fn28317(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn28314(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = e
	goto b
e:
	g = o
	goto f
g:
	D = Fn28316(m, l0, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		c = e
		goto b
	}
	F = Fn28312(m, l0, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = F
	goto b
}
func Fn46530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var G, b, n, H, s, t, o, c, q, d, w, x, y, z, h, l i
	var A, C, J, D, e, K, f, L, N, O, E, P, Q, R, T, U i
	var V, W, F, r, X, Y, Z, aa, g i
	var ab, ac j
	G = m.G0
	b = G - 32
	m.G0 = b
	n = 1
	H = *I(p.Add(a, base.MemoryEA(m, 0, 14840792, 4)))
	if l4 != H {
		g = n
		goto a
	}
	s = *I(p.Add(a, k[19]))
	if l4 != 0 {
		goto f
	}
	D = 0
g:
	if l1 != 0 {
		g = n
		goto a
	}
	if D != 0 {
		g = n
		goto a
	}
	e = Fn11138(m, b+20, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	f = Fn11138(m, b+8, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	N = Fn46585(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	E = Fn46347(m, N, e, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	if E != 0 {
		goto h
	}
	r = 1
i:
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < X {
		goto j
	}
	Y = *I(p.Add(a, u(f)))
	Fn9058(m, Y)
	a = m.M
j:
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < Z {
		g = r
		goto a
	}
	aa = *I(p.Add(a, u(e)))
	Fn9058(m, aa)
	a = m.M
	g = r
a:
	m.G0 = b + 32
	return g
f:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if t != 0 {
		goto k
	}
	A = s
	C = 0
l:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	D = C - J
	goto g
k:
	o = l3 + 1
	c = s
	q = l4 + -1
	d = t
m:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if d&255 != w {
		h = c
		l = d
		goto b
	}
	if w == 0 {
		h = c
		l = d
		goto b
	}
	if q == 0 {
		h = c
		l = d
		goto b
	}
	x = 1
	y = c + x
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if z != 0 {
		o = o + x
		c = y
		q = q + -1
		d = z
		goto m
	}
	h = y
	l = 0
b:
	A = h
	C = l & 255
	goto l
c:
	return 0
d:
	U = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < V {
		goto n
	}
	W = *I(p.Add(a, u(e)))
	Fn9058(m, W)
	a = m.M
n:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto c
e:
	Q = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < R {
		goto o
	}
	T = *I(p.Add(a, u(f)))
	Fn9058(m, T)
	a = m.M
o:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto d
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	r = (l2^-1)&base.B2i32(F == 4) | base.B2i32(F == 6)
	goto i
}
func Fn46538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, c, l, n, o, d, q, r, s, t, w, x, y, z, e i
	var g, h, A, B, C, D, E, F, G i
	var f, H j
	_, _, _, _ = q, s, D, F
	k = m.G0
	b = k - 48
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
	base.MemoryFill(m, b+4, i(0), i(40))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1440, 8)))
	*J(p.Add(a, v(u(l0))+1440)) = f&-524545 | 524288
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = l
	*I(p.Add(a, v(u(c))+184)) = b
	if l1 == 0 {
		d = l2
		goto b
	}
	if l2 != 0 {
		d = l2
		goto b
	}
	n = Fn46989(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
b:
	if d == 0 {
		goto d
	}
	q = Fn28317(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn28314(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	e = 1
f:
	if l3 == 0 {
		goto g
	}
	if e != 0 {
		goto h
	}
g:
	g = l0 + 776
	h = 0
	Fn15023(m, g, h, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15023(m, g, 1, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
h:
	*J(p.Add(a, v(u(l0))+1440)) = f
	F = Fn46843(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	m.G0 = b + 48
	return e
a:
	C = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1440, 8))) = f
	D = Fn46843(m, b)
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
	return 0
d:
	w = Fn28316(m, l0, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto e
	}
	y = Fn28312(m, l0, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = y
	goto f
}
func Fn47868(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, c, o, q, r, s, t, w, e, x, y, f, z, A, B i
	var C, D, b, E, g, F, G, H, J, K, L, N, O, P, Q, h i
	var R, S, T, U, V, W, X, Y, Z, k, aa, ab, d i
	var ac j
	_, _ = Y, aa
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
	Fn47869(m, q, l0, l1)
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
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-48)), 0, 4)))
	e = l1 + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	f = m.T0[y].(func(*base.Module, i) i)(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		d = 1
		goto c
	}
	b = Fn47148(m, c+8, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = Fn48325(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	Fn47144(m, b, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = Fn47146(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N != 0 {
		k = 1
		goto e
	}
	P = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+-48)), 0, 4)))
	h = l1 + Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 32, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, h)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = Fn51878(m, T, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	k = V
e:
	aa = Fn47150(m, b)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		d = k
		goto c
	}
a:
	return 0
b:
	X = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = Fn47150(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto a
}
func Fn47873(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, c, o, q, r, s, t, w, e, x, y, f, z, A, B i
	var C, D, b, E, g, F, G, H, J, K, L, N, O, P, Q, h i
	var R, S, T, U, V, W, X, Y, Z, k, aa, ab, d i
	var ac j
	_, _ = Y, aa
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
	Fn47874(m, q, l0, l1)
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
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-48)), 0, 4)))
	e = l1 + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	f = m.T0[y].(func(*base.Module, i) i)(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		d = 1
		goto c
	}
	b = Fn47148(m, c+8, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = Fn48375(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	Fn47144(m, b, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = Fn47146(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N != 0 {
		k = 1
		goto e
	}
	P = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+-48)), 0, 4)))
	h = l1 + Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 32, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, h)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = Fn51878(m, T, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	k = V
e:
	aa = Fn47150(m, b)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		d = k
		goto c
	}
a:
	return 0
b:
	X = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = Fn47150(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto a
}
func Fn47885(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, c, o, q, r, s, t, w, e, x, y, f, z, A, B i
	var C, D, b, E, g, F, G, H, J, K, L, N, O, P, Q, h i
	var R, S, T, U, V, W, X, Y, Z, k, aa, ab, d i
	var ac j
	_, _ = Y, aa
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
	Fn47886(m, q, l0, l1)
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
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-48)), 0, 4)))
	e = l1 + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	f = m.T0[y].(func(*base.Module, i) i)(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		d = 1
		goto c
	}
	b = Fn47148(m, c+8, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = Fn48421(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	Fn47144(m, b, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = Fn47146(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N != 0 {
		k = 1
		goto e
	}
	P = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+-48)), 0, 4)))
	h = l1 + Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 32, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, h)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = Fn51878(m, T, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	k = V
e:
	aa = Fn47150(m, b)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		d = k
		goto c
	}
a:
	return 0
b:
	X = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = Fn47150(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto a
}
func Fn47891(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, c, o, q, r, s, t, w, e, x, y, f, z, A, B i
	var C, D, b, E, g, F, G, H, J, K, L, N, O, P, Q, h i
	var R, S, T, U, V, W, X, Y, Z, k, aa, ab, d i
	var ac j
	_, _ = Y, aa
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
	Fn47892(m, q, l0, l1)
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
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-48)), 0, 4)))
	e = l1 + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	f = m.T0[y].(func(*base.Module, i) i)(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		d = 1
		goto c
	}
	b = Fn47148(m, c+8, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = Fn48490(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	Fn47144(m, b, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = Fn47146(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N != 0 {
		k = 1
		goto e
	}
	P = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+-48)), 0, 4)))
	h = l1 + Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 32, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, h)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = Fn51878(m, T, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	k = V
e:
	aa = Fn47150(m, b)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		d = k
		goto c
	}
a:
	return 0
b:
	X = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = Fn47150(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto a
}
func Fn47906(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, c, o, q, r, s, t, w, e, x, y, f, z, A, B i
	var C, D, b, E, g, F, G, H, J, K, L, N, O, P, Q, h i
	var R, S, T, U, V, W, X, Y, Z, k, aa, ab, d i
	var ac j
	_, _ = Y, aa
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
	Fn47847(m, q, l0, l1)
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
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-48)), 0, 4)))
	e = l1 + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	f = m.T0[y].(func(*base.Module, i) i)(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		d = 1
		goto c
	}
	b = Fn47148(m, c+8, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = Fn48507(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	Fn47144(m, b, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = Fn47146(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N != 0 {
		k = 1
		goto e
	}
	P = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+-48)), 0, 4)))
	h = l1 + Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 32, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, h)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = Fn51878(m, T, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	k = V
e:
	aa = Fn47150(m, b)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		d = k
		goto c
	}
a:
	return 0
b:
	X = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = Fn47150(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto a
}
func Fn47910(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, c, o, q, r, s, t, w, e, x, y, f, z, A, B i
	var C, D, b, E, g, F, G, H, J, K, L, N, O, P, Q, h i
	var R, S, T, U, V, W, X, Y, Z, k, aa, ab, d i
	var ac j
	_, _ = Y, aa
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
	Fn47911(m, q, l0, l1)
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
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-48)), 0, 4)))
	e = l1 + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	f = m.T0[y].(func(*base.Module, i) i)(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		d = 1
		goto c
	}
	b = Fn47148(m, c+8, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = Fn48515(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	Fn47144(m, b, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = Fn47146(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N != 0 {
		k = 1
		goto e
	}
	P = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+-48)), 0, 4)))
	h = l1 + Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 32, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, h)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = Fn51878(m, T, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	k = V
e:
	aa = Fn47150(m, b)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		d = k
		goto c
	}
a:
	return 0
b:
	X = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = Fn47150(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto a
}
func Fn47996(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, s, j, t, c, w, x, k, y, e, z, l, A, C, D, f i
	var n, o, q, g, E, F, G, H, J, d, K, r, L, N, O i
	h = *I(p.Add(a, base.MemoryEA32(m, u(l0), 4, 8)))
	if h != 0 {
		goto c
	}
	j = 0
d:
	t = *I(p.Add(a, u(l0)))
	c = *I(p.Add(a, base.MemoryEA32(m, u(t), 4, 8)))
	w = *I(p.Add(a, base.MemoryEA32(m, u(c), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA32(m, u(w), 468, 472)))
	k = m.T0[x].(func(*base.Module, i, i, i) i)(m, c, j, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	e = 0
	*I(p.Add(a, base.MemoryEA32(m, u(c), 260, 264))) = e
	*B(p.Add(a, v(u(c))+177)) = b(e)
	z = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA32(m, u(z), 4, 8)))
	A = *I(p.Add(a, base.MemoryEA32(m, u(l), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA32(m, u(A), 48, 52)))
	m.T0[C].(func(*base.Module, i, i, i))(m, l, k, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 1
c:
	s = *I(p.Add(a, base.MemoryEA32(m, u(h), 3072, 3076)))
	j = s
	goto d
e:
	f = 0
	*I(p.Add(a, base.MemoryEA32(m, u(c), 260, 264))) = f
	*B(p.Add(a, v(u(c))+177)) = b(f)
	*I(p.Add(a, base.MemoryEA32(m, u(c), 288, 292))) = 1
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA32(m, u(n), 56, 60)))
	q = *I(p.Add(a, v(u(n))+4))
	g = *I(p.Add(a, v(u(l0))+4))
	if g == f {
		goto f
	}
	E = *I(p.Add(a, base.MemoryEA32(m, u(g), 3080, 3084)))
	F = Fn14719(m, q, o, g, E, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = F
g:
	if d == 0 {
		goto h
	}
	if d == 120 {
		goto b
	}
	if d == 137 {
		goto b
	}
	K = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA32(m, u(K), 4, 8)))
	L = *I(p.Add(a, base.MemoryEA32(m, u(r), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA32(m, u(L), 48, 52)))
	m.T0[N].(func(*base.Module, i, i, i))(m, r, d, 0)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		return 1
	}
a:
	return 0
f:
	H = Fn14716(m, q, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = H
	goto g
b:
	return 0
h:
	*I(p.Add(a, base.MemoryEA32(m, u(l0), 8, 12))) = l0
	goto b
}
func Fn49835(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, l, n, o, q, r, s, t, f, w, x, y, z, A, C i
	var D, E i
	var c, F, g, d j
	_, _ = n, t
	e = 0
	k = m.G0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = -1
	l = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))) = b(l)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*H(p.Add(a, v(u(l0))+36)) = h(e)
	*I(p.Add(a, v(u(l0))+32)) = 11073180
	*I(p.Add(a, u(l0))) = 11072892
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = c
	n = Fn49834(m, l0+56)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		q = i(m.ExcTag)
		F = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = k
		r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 55, 1))))
		if -1 < r {
		} else {
			s = *I(p.Add(a, v(u(l0))+44))
			Fn9058(m, s)
			a = m.M
		}
		t = 11073376
		f = *I(p.Add(a, base.MemoryEA(m, 11073376, 0, 4)))
		*I(p.Add(a, u(l0))) = f
		w = *I(p.Add(a, base.MemoryEA(m, v(u(f+-24)), 0, 4)))
		x = *I(p.Add(a, base.MemoryEA(m, 11073376, 12, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+w)), 0, 4))) = x
		y = *I(p.Add(a, u(l0)))
		z = *I(p.Add(a, base.MemoryEA(m, v(u(y+-20)), 0, 4)))
		A = *I(p.Add(a, base.MemoryEA(m, 11073376, 16, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+z)), 0, 4))) = A
		C = i(*S(p.Add(a, v(u(l0))+27)))
		if -1 < C {
		} else {
			D = *I(p.Add(a, v(u(l0))+16))
			Fn9058(m, D)
			a = m.M
		}
		{
			m.ExcTag = u(q)
			m.ExcVals[0] = v(F)
			m.ExcPending = 1
		}
		return 0
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8))) = g
	*I(p.Add(a, v(u(l0))+88)) = 11021644
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 8))) = g
	E = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 2))) = h(E)
	*I(p.Add(a, v(u(l0))+124)) = 2
	*J(p.Add(a, v(u(l0))+116)) = 12884901888
	*I(p.Add(a, v(u(l0))+92)) = l0 + 96
	*I(p.Add(a, v(u(l0))+104)) = l0 + 108
	base.MemoryFill(m, l0+132, i(0), i(36))
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 8))) = d
	*I(p.Add(a, v(u(l0))+168)) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+180)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+188)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8))) = -1
	return l0
}
func Fn50451(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, d, n, o, c, q, f, r, s, t, w, x, y, z, g, A i
	var C, D, E, F, G, H, K, L, N, h, O, k, l i
	var P, Q, R j
	_ = z
	e = m.G0
	d = Fn52206(m, 192, 16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = 11081532
	c = Fn48790(m, d, 11081004, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+32)) = 11080912
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11080740
	f = c + 36
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if r < 0 {
		goto e
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = P
	l = 44
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0+l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 4))) = s
f:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = L
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 1))) = b(N)
	h = 56
	base.MemoryCopy(m, c+h, l0+h, i(128))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4))) = O
d:
	if d != 0 {
		goto g
	}
	k = 0
h:
	return k
c:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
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
a:
	K = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto b
e:
	t = *I(p.Add(a, v(u(l0))+36))
	w = *I(p.Add(a, v(u(l0))+40))
	Fn16351(m, f, t, w)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto f
	}
	y = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	z = 11081004
	g = *I(p.Add(a, base.MemoryEA(m, 11081004, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = g
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g+-24)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, 11081004, 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+A)), 0, 4))) = C
	D = *I(p.Add(a, u(c)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+-20)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, 11081004, 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+E)), 0, 4))) = F
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < G {
		goto i
	}
	H = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, H)
	a = m.M
i:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto a
g:
	k = d + 32
	goto h
}
func Fn52000(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, b, g, d, h, k, l, n, o, e, q, r, s, t, w i
	var x, y, z, A, B, C, D, E i
	var F j
	_, _, _, _, _ = n, r, x, B, D
	f = m.G0
	c = f - 160
	m.G0 = c
	b = Fn23158(m, c+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if d == 0 {
		goto c
	}
	h = Fn9478(m, d)
	a = m.M
	k = Fn9639(m, b+8, d, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = Fn9639(m, k, 1409169, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	q = Fn9478(m, e)
	a = m.M
	r = Fn9639(m, b+8, e, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn23159(m, l0, b+12, c+159)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	z = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < z {
		goto d
	}
	A = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, A)
	a = m.M
d:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	B = Fn8423(m, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn8075(m, b+64)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		m.G0 = c + 160
		return
	}
a:
	return
b:
	w = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = Fn23160(m, b)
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
func Fn52029(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, d, r, e, s, f, F, G, g, h, t, w, k, x, H i
	var y, l i
	var n, z, A, b, C, D, c, E j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	q = *I(p.Add(a, u(l0)))
	if q < 1 {
		goto f
	}
	d = o
	r = q + 9
	n = 0
g:
	if n < -9223372036 {
		goto b
	}
	z = n * 1000000000
	A = j(*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))))
	if z < A|j(-9223372036854775807-1) {
		goto b
	}
	b = z - A
	e = d + 4
	s = r + -9
	if 9 < s {
		d = e
		r = s
		n = b
		goto g
	}
	f = i(*B(p.Add(a, v(u(l0))+12)))
	if f != 0 {
		g = e
		h = f
		c = b
		goto c
	}
	if b == j(-9223372036854775807-1) {
		D = 9223372036854775807
		goto d
	}
	g = e
	h = f
	c = b
c:
	if h&1 != 0 {
		goto h
	}
	E = 0 - c
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = E
	t = 0
	w = *I(p.Add(a, v(u(l0))+4))
	if w < 1 {
		l = t
		goto a
	}
	k = g
	x = w + 9
j:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if H == 0 {
		goto k
	}
	return 1
a:
	return l
f:
	G = i(*B(p.Add(a, v(u(l0))+12)))
	g = o
	h = G
	c = 0
	goto c
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = D
	l = 2
	goto a
b:
	F = i(*B(p.Add(a, v(u(l0))+12)))
	if F != 0 {
		goto l
	}
	C = 9223372036854775807
m:
	D = C
	goto d
l:
	C = j(-9223372036854775807 - 1)
	goto m
h:
	E = c
	goto i
e:
	l = t
	goto a
k:
	y = x + -9
	if 9 < y {
		k = k + 4
		x = y
		goto j
	}
	goto e
	goto e
}
func Fn52129(m *base.Module, l0 int32, l1 int32) {
	var s u
	a := m.M
	var t, b, w, x, l, c, e, y, z, n, A, B, C, f, D, E i
	var F, G, H, J, K, L, N, O, o, d, P, q, g, r, h, Q i
	var R i
	var T j
	_, _, _ = w, E, R
	t = m.G0
	b = t - 16
	m.G0 = b
	w = Fn9563(m, 18399512, 0)
	a = m.M
	x = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18399580, 4)))
	if l == x {
		goto c
	}
	c = l
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	y = *I(p.Add(a, v(u(c))+8))
	if y != l0 {
		goto a
	}
	z = *I(p.Add(a, k[20]))
	if l1 != z {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = e
	if e == 0 {
		goto f
	}
	A = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4))) = n
f:
	B = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, v(u(c))+4))
	f = Fn9782(m, b+4, B, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	E = Fn52126(m, 18399548, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto h
	}
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < L {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	O = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, N, O&2147483647)
	a = m.M
a:
	if e != 0 {
		c = e
		goto d
	}
c:
	o = 18399512
i:
	s++
	if s&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, 18399512, 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, 18399512, 4, 4)))
	q = 0
	g = d & 2147483647
	if g == 1 {
		goto j
	}
	r = d + -1
k:
	if g == 2147483647 {
		goto l
	}
	h = r
m:
	Q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), base.Ui32(d), base.Ui32(h)))
	if d != Q {
		goto i
	}
	if h != 0 {
		goto b
	}
	if P != 0 {
		goto n
	}
	if -1 < d {
		goto b
	}
n:
	R = Fn9368(m, o, g)
	a = m.M
b:
	m.G0 = b + 16
	return
e:
	*I(p.Add(a, v(u(c))+8)) = l1
	goto a
h:
	G = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < H {
		goto o
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, J, K&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
g:
	return
j:
	r = q
	goto k
l:
	h = q
	goto m
}
func Fn52418(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, s, t, w, x, y, z, d, A, e, f, c, B, C, D i
	var g, h, E, F, G, l, H, b, K, L, N, O, P, Q, R, S i
	var T, U, V, n i
	var o j
	_, _, _, _, _ = s, y, F, P, U
	Fn52419(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18402732, 4)))
	s = Fn52514(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18402744, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i) i)(m, 18402808, 514941, 81)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if A == 0 {
		goto b
	}
	e = d
	f = 0
	c = 12
e:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	C = Fn52516(m, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		n = 1
		goto c
	}
	g = *I(p.Add(a, v(u(l1))+4))
	h = f + 1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g+c)), 0, 4)))
	if E != 0 {
		e = g + h<<3
		f = h
		c = c + 8
		goto e
	}
b:
	if l0 == 0 {
		goto f
	}
	F = Fn52514(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
	l = 0
	H = *I(p.Add(a, k[21]))
	if H == l {
		goto d
	}
	b = 14845072
g:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	L = Fn52516(m, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	if O == 0 {
		goto d
	}
	b = b + 8
	goto g
a:
	return 0
c:
	return n
d:
	P = 0
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 18402920, 4)))
	Fn52534(m, 18402916, Q)
	a = m.M
	*I(p.Add(a, k[22])) = 18402920
	o = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18402920, 8))) = o
	R = *I(p.Add(a, base.MemoryEA(m, 0, 18402932, 4)))
	Fn52535(m, 18402928, R)
	a = m.M
	*I(p.Add(a, k[23])) = 18402932
	*J(p.Add(a, base.MemoryEA(m, 0, 18402932, 8))) = o
	S = *I(p.Add(a, k[24]))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	U = m.T0[T].(func(*base.Module, i, i, i) i)(m, 18402880, 503009, 86)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	n = l
	goto c
h:
	return 1
}
func Fn52671(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, g, c, t, w, h, e, o, x, d, y, q, z, f, A, r i
	var k i
	var l, n j
	_ = z
	s = m.G0
	g = s - 16
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = l1
	c = Fn52576(m, l0, g+12, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = 0
	*I(p.Add(a, u(c))) = 11009564
	w = i(*B(p.Add(a, v(u(c))+82)))
	if w != 1 {
		goto c
	}
	h = *I(p.Add(a, v(u(c))+12))
	e = *I(p.Add(a, v(u(c))+8))
	if u(h) < u(e) {
		goto d
	}
	l = *J(p.Add(a, v(u(c))+24))
	if 3 < v(l-base.I64_extend_i32_s(h-e)) {
		goto e
	}
d:
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = o
	*I(p.Add(a, v(u(c))+32)) = 163899
	k = o
a:
	*B(p.Add(a, v(u(c))+82)) = b(k)
c:
	m.G0 = g + 16
	return c
b:
	return 0
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	d = h + 4
	*I(p.Add(a, v(u(c))+12)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = x
	y = *I(p.Add(a, v(u(c))+32))
	if y != 0 {
		k = 0
		goto a
	}
	q = 0
	z = base.B2i32(u(d) < u(e))
	if u(d) < u(e) {
		goto f
	}
	f = base.I32_wrap_i64(l) + e - d
g:
	*I(p.Add(a, v(u(c))+96)) = f
	if u(d) < u(e) {
		goto h
	}
	n = l - base.I64_extend_i32_s(d-e)
i:
	A = base.B2i32(v(base.I64_extend_i32_u(f)) <= v(n))
	if v(base.I64_extend_i32_u(f)) <= v(n) {
		goto j
	}
	*I(p.Add(a, v(u(c))+32)) = 163862
	r = q
k:
	*I(p.Add(a, v(u(c))+92)) = r
	k = A
	goto a
f:
	f = q
	goto g
j:
	*I(p.Add(a, v(u(c))+12)) = d + f
	r = d
	goto k
h:
	n = 0
	goto i
}
func Fn52687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int32, l8 int32, l9 int32, l10 int64, l11 int32) int32 {
	a := m.M
	var e, f, g, k, c, l, n i
	var d j
	e = l7
	f = l8
	g = l9
	k = l11
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = d
	c = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 2))) = h(c)
	*J(p.Add(a, v(u(l0))+72)) = d
	*I(p.Add(a, v(u(l0))+64)) = c
	*I(p.Add(a, v(u(l0))+56)) = 2
	*J(p.Add(a, v(u(l0))+40)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 8))) = 1095216660480
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 8))) = d
	*I(p.Add(a, v(u(l0))+100)) = l2
	*I(p.Add(a, v(u(l0))+96)) = l3
	*I(p.Add(a, v(u(l0))+92)) = l1
	*I(p.Add(a, u(l0))) = 11147688
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 4))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+116)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3288, 4))) = -65536
	*J(p.Add(a, v(u(l0))+3280)) = -1
	*B(p.Add(a, v(u(l0))+204)) = b(c)
	*I(p.Add(a, v(u(l0))+200)) = c
	*J(p.Add(a, v(u(l0))+192)) = l10
	*H(p.Add(a, v(u(l0))+190)) = h(c)
	*H(p.Add(a, v(u(l0))+188)) = h(g)
	*I(p.Add(a, v(u(l0))+180)) = c
	*H(p.Add(a, v(u(l0))+170)) = h(f)
	*H(p.Add(a, v(u(l0))+168)) = h(e)
	*J(p.Add(a, v(u(l0))+160)) = l6
	l = 1
	*B(p.Add(a, v(u(l0))+150)) = b(l)
	n = 257
	*H(p.Add(a, v(u(l0))+148)) = h(n)
	*I(p.Add(a, v(u(l0))+144)) = l4
	*H(p.Add(a, v(u(l0))+142)) = h(c)
	*H(p.Add(a, v(u(l0))+140)) = h(k)
	*I(p.Add(a, v(u(l0))+136)) = c
	*I(p.Add(a, v(u(l0))+128)) = l5
	return l0
}
func Fn52769(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, o, f, c, g, q, r, s, t, h, k, w, x, y, z i
	var A, l, C, D, E i
	var n, F, G, H j
	d = 0
	e = m.G0
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = n
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 1))) = b(d)
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = F
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = o
	*I(p.Add(a, u(l0))) = 11148884
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = f
	c = l0 + 24
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == d {
		goto b
	}
	q = *I(p.Add(a, u(l1)))
	r = m.T0[g].(func(*base.Module, i) i)(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = r
b:
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = G
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = t
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = h
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if k == 0 {
		goto c
	}
	w = *I(p.Add(a, v(u(l1))+16))
	x = m.T0[k].(func(*base.Module, i) i)(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+40)) = x
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = c
	*I(p.Add(a, v(u(l0))+60)) = 22745
	*I(p.Add(a, v(u(l0))+56)) = 22746
	return l0
a:
	return 0
d:
	z = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if l == 0 {
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	m.T0[l].(func(*base.Module, i))(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto f
	}
e:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto a
f:
	m.ExcPending = 0
	m.G0 = e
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
func Fn52876(m *base.Module, l0 int32) {
	a := m.M
	var G, b, l, H, n, K, L, N, o, O, P, q, Q, R, r, s i
	var S, f, g, T, V, W, X i
	var d, h, t, c, w, x, e, y, z, A, C, D, k, Y, E, F j
	_, _ = L, X
	G = m.G0
	b = G - 48
	m.G0 = b
	l = 18404932
	H = i(*B(p.Add(a, base.MemoryEA(m, 18404932, 0, 1))))
	if H&15 != 0 {
		goto b
	}
	n = 0
	K = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if K == n {
		goto c
	}
b:
	L = Fn9547(m, l, 0)
	a = m.M
c:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = N + -1
	*I(p.Add(a, v(u(l0))+4)) = o
	if o != 0 {
		goto d
	}
	O = *I(p.Add(a, u(l0)))
	d = Fn52870(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18404960, 4)))
	Fn52871(m, b+24, q+16, b+47)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	t = 0
	c = 32
	w = j(v(d) >> (uint(c) % 64))
	x = j(v(h) >> (uint(c) % 64))
	e = 4294967295
	y = d & e
	z = h & e
	A = y * z
	C = j(v(A)>>(uint(c)%64)) + y*x
	D = C&e + w*z
	*J(p.Add(a, v(u(b))+8)) = t*h + t*d + w*x + j(v(C)>>(uint(c)%64)) + j(v(D)>>(uint(c)%64))
	*J(p.Add(a, u(b))) = D<<(uint(c)%64) | A&e
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	k = *J(p.Add(a, v(u(b))+24))
	Y = *J(p.Add(a, v(u(b))+8))
	E = d - k*Y
	if v(E) < v(k) {
		goto e
	}
	F = k
f:
	r = R + base.I32_wrap_i64(E-F)<<2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s != l0 {
		goto g
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, u(r))) = S
h:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn9058(m, W)
	a = m.M
	Fn9058(m, l0)
	a = m.M
d:
	X = Fn9550(m, 18404932)
	a = m.M
	m.G0 = b + 48
	return
a:
	return
g:
	f = s
i:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if g == l0 {
		goto j
	}
	if g != 0 {
		f = g
		goto i
	}
	Fn58989(m, 1059465, 518332, 19683)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	F = 0
	goto f
j:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(f))+8)) = V
	goto h
}
func Fn53322(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, o, b, q, r, s, f, g, t, w, c, x, e, h, k, l i
	var y, z, A, n, B, C, D, E, F i
	var G j
	d = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = d
	*I(p.Add(a, v(u(b))+16)) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 204
	*I(p.Add(a, v(u(b))+24)) = 509650
	G = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = G
	r = Fn53750(m, b+16, l1, 4, d, d, b+8, l2, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 184, 4)))
	g = f + 38
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = Fn53289(m, g, t, w, l2, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	h = 24
	k = 65280
	l = 8
	switch e<<(uint(h)%32) | e&k<<(uint(l)%32) | (i(u(e)>>(uint(l)%32))&k | i(u(e)>>(uint(h)%32))) {
	case 0, 1:
		goto c
	case 2, 3, 4:
		goto d
	case 5:
		goto e
	default:
	}
b:
	m.G0 = b + 32
	return
e:
	Fn53290(m, c, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn53291(m, g, c, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
c:
	Fn58989(m, 0, 509650, 1943)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn53290(m, c, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn54500(m, f+62, c+8, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, u(l0)))
	n = Fn53374(m, A)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 104, 4)))
		*I(p.Add(a, v(u(n))+104)) = C + 1
		goto b
	}
a:
	return
}
func Fn53405(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, y, c, z, e, f, n, o, A, q, r, s, t, g, b, B i
	var w, C, D, x, E, h, j, F, l, G, H, J, K, L, N, O i
	_ = N
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	if 50799999 < u(l0+50800016) {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = y + l0&3<<2 + 256
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn53366(m, b, 3465)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	w = Fn53401(m, b, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if w == 0 {
		l = 0
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 76, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	E = Fn9478(m, x)
	a = m.M
	h = E + 1
	j = Fn9055(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if h == 0 {
		l = j
		goto c
	}
	base.MemoryCopy(m, j, x, h)
	l = j
c:
	G = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(88), 4))), u(G))
	H = base.AtomicLoad32_8u(m, b, i(116))
	if H != 1 {
		goto e
	}
	J = 0
	base.AtomicStore32_8(m, b, i(116), J)
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	Fn57688(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[25])) = O + 1
e:
	return l
d:
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if c == 0 {
		z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		g = z + l0&63<<2
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	f = *I(p.Add(a, u(c)))
	if e != f {
		goto f
	}
	q = 0
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = 2
	if q != 0 {
		goto h
	}
	t = r + l0&63<<(uint(s)%32)
i:
	g = t
	goto b
f:
	n = Fn9494(m, f, l0, (e-f)>>2)
	a = m.M
	if n != 0 {
		goto j
	}
	o = e
k:
	A = *I(p.Add(a, v(u(c))+4))
	q = base.B2i32(o != A)
	goto g
j:
	o = n
	goto k
h:
	t = r + l0&3<<(uint(s)%32) + 256
	goto i
a:
	return 0
}
func Fn53486(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, d, b, x, y, z, A, C, h, e, n, o, q, c, D, f i
	var j, l, r, s, E, t, F, G, H, J, K, g i
	w = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	b = *I(p.Add(a, v(u(l0))+76))
	x = base.I32_div_s(d-b, i(96))
	if u(x) < 2 {
		goto f
	}
	y = *I(p.Add(a, v(u(l0))+20))
	if y == 0 {
		goto d
	}
	z = i(*B(p.Add(a, v(u(l0))+73)))
	if z&255 == 1 {
		goto d
	}
	Fn58989(m, 751923, 512239, 11781)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return g
c:
	g = 0
	goto b
a:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if u(K) < u(J) {
		g = b
		goto b
	}
	goto c
e:
	if u(c+51200015) < 399999 {
		goto a
	}
	G = *I(p.Add(a, k[26]))
	if c == G {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if H == 0 {
		g = b
		goto b
	}
	goto a
h:
	if t != 0 {
		goto a
	}
	goto e
g:
	m.ExcPending = 0
	m.G0 = w
	Fn8954(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if b == d {
		goto c
	}
	c = *I(p.Add(a, v(u(l0))+20))
	if c == 0 {
		goto a
	}
	if u(c+50800016) < 50800000 {
		goto a
	}
	D = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if f == D {
		goto e
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	l = *I(p.Add(a, u(f)))
	if j != l {
		goto j
	}
	t = 0
k:
	goto h
d:
	if b == d {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = C
	e = b
l:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4)))
	if u(h) < u(n) {
		g = e
		goto b
	}
	o = h - n
	*I(p.Add(a, u(l1))) = o
	q = e + 96
	if q != d {
		h = o
		e = q
		goto l
	}
	goto c
j:
	r = Fn9494(m, l, c, (j-l)>>2)
	a = m.M
	if r != 0 {
		goto m
	}
	s = j
n:
	E = *I(p.Add(a, v(u(f))+4))
	t = base.B2i32(s != E)
	goto k
m:
	s = r
	goto n
i:
	return 0
}
func Fn53564(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, W, w, x, y, d, e, z, X, o, A, B, c, b, q, Y i
	var C, D, E, g, h, G, Z, r, H, aa, K, s, L, N, k, l i
	var O, ab, t, P, Q, R, ac, S, T, U, ad i
	var ae, af, ag f
	var ah, V, ai j
	n = 0
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = W
	w = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = n
	*I(p.Add(a, v(u(l1))+4)) = n
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = x
	ae = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*F(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = ae
	*I(p.Add(a, u(l0))) = w
	y = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l0))+12)) = y
	if y == n {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
		e = *I(p.Add(a, v(u(l0))+4))
		z = e + -1
		if e&z != 0 {
			if u(d) < u(e) {
				o = d
			} else {
				X = base.I32_rem_u_s(d, e)
				o = X
			}
		} else {
			o = z & d
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(w+o<<2)), 0, 4))) = l0 + 8
		A = 0
		*I(p.Add(a, v(u(l1))+12)) = A
		*I(p.Add(a, v(u(l1))+8)) = A
	}
	B = 20
	c = l0 + B
	b = l1 + B
	q = 0
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = Y
	C = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = q
	*I(p.Add(a, v(u(b))+4)) = q
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = D
	af = *F(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*F(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = af
	*I(p.Add(a, u(c))) = C
	E = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(c))+12)) = E
	if E == q {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
		h = *I(p.Add(a, v(u(c))+4))
		G = h + -1
		if h&G != 0 {
			if u(g) < u(h) {
				r = g
			} else {
				Z = base.I32_rem_u_s(g, h)
				r = Z
			}
		} else {
			r = G & g
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(C+r<<2)), 0, 4))) = l0 + 28
		H = 0
		*I(p.Add(a, v(u(b))+12)) = H
		*I(p.Add(a, v(u(b))+8)) = H
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = aa
	K = *I(p.Add(a, v(u(l1))+40))
	s = 0
	*I(p.Add(a, v(u(l1))+40)) = s
	*I(p.Add(a, v(u(l1))+44)) = s
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = L
	ag = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	*F(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = ag
	*I(p.Add(a, v(u(l0))+40)) = K
	N = *I(p.Add(a, v(u(l1))+52))
	*I(p.Add(a, v(u(l0))+52)) = N
	if N == s {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
		l = *I(p.Add(a, v(u(l0))+44))
		O = l + -1
		if l&O != 0 {
			if u(k) < u(l) {
				t = k
			} else {
				ab = base.I32_rem_u_s(k, l)
				t = ab
			}
		} else {
			t = O & k
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(K+t<<2)), 0, 4))) = l0 + 48
		P = 0
		*I(p.Add(a, v(u(l1))+52)) = P
		*I(p.Add(a, v(u(l1))+48)) = P
	}
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 8))) = ah
	Q = 68
	R = l1 + Q
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+Q)), 0, 4))) = ac
	V = 0
	*J(p.Add(a, v(u(l1))+60)) = V
	S = 0
	*I(p.Add(a, u(R))) = S
	T = 80
	U = l1 + T
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+T)), 0, 4))) = ad
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8))) = ai
	*J(p.Add(a, v(u(l1))+72)) = V
	*I(p.Add(a, u(U))) = S
	return l0
}
func Fn53661(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, b, n, F, G, o, H, K, c, L, N, q, g, O, P, h i
	var Q, R, k, r, e, d, s, t, f, w, x, y, z, A, l, S j
	var C, D j
	E = m.G0
	b = E - 48
	m.G0 = b
	Q = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))))
	R = j(*U(p.Add(a, u(l1))))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	Fn52871(m, b+24, n+16, b+47)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	r = 0
	e = Q + R*1048577 ^ 1653893711
	d = 32
	s = j(v(e) >> (uint(d) % 64))
	t = j(v(k) >> (uint(d) % 64))
	f = 4294967295
	w = e & f
	x = k & f
	y = w * x
	z = j(v(y)>>(uint(d)%64)) + w*t
	A = z&f + s*x
	*J(p.Add(a, v(u(b))+8)) = r*k + r*e + s*t + j(v(z)>>(uint(d)%64)) + j(v(A)>>(uint(d)%64))
	*J(p.Add(a, u(b))) = A<<(uint(d)%64) | y&f
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	l = *J(p.Add(a, v(u(b))+24))
	S = *J(p.Add(a, v(u(b))+8))
	C = e - l*S
	if v(C) < v(l) {
		goto d
	}
	D = l
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(G+base.I32_wrap_i64(C-D)<<2)), 0, 4)))
	if o == 0 {
		goto c
	}
	H = *I(p.Add(a, v(u(l1))+4))
	K = *I(p.Add(a, u(l1)))
	c = o
f:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if L != K {
		goto g
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if N == H {
		goto h
	}
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if q == 0 {
		goto c
	}
	c = q
	goto f
a:
	return 0
b:
	m.G0 = b + 48
	return h
c:
	h = 0
	goto b
d:
	D = 0
	goto e
h:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 21, 1))))
	if u(g+-1) < 2 {
		h = c
		goto b
	}
	if g == 5 {
		h = c
		goto b
	}
	if g == 0 {
		goto i
	}
	Fn58989(m, 1434845, 501420, 867)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 0, 501420, 351)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53734(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, b, n, F, G, o, H, K, c, L, N, q, g, O, P, h i
	var Q, R, k, r, e, d, s, t, f, w, x, y, z, A, l, S j
	var C, D j
	E = m.G0
	b = E - 48
	m.G0 = b
	Q = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))))
	R = j(*U(p.Add(a, u(l1))))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	Fn52871(m, b+24, n+16, b+47)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	r = 0
	e = Q + R*1048577 ^ 1653893711
	d = 32
	s = j(v(e) >> (uint(d) % 64))
	t = j(v(k) >> (uint(d) % 64))
	f = 4294967295
	w = e & f
	x = k & f
	y = w * x
	z = j(v(y)>>(uint(d)%64)) + w*t
	A = z&f + s*x
	*J(p.Add(a, v(u(b))+8)) = r*k + r*e + s*t + j(v(z)>>(uint(d)%64)) + j(v(A)>>(uint(d)%64))
	*J(p.Add(a, u(b))) = A<<(uint(d)%64) | y&f
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	l = *J(p.Add(a, v(u(b))+24))
	S = *J(p.Add(a, v(u(b))+8))
	C = e - l*S
	if v(C) < v(l) {
		goto d
	}
	D = l
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(G+base.I32_wrap_i64(C-D)<<2)), 0, 4)))
	if o == 0 {
		goto c
	}
	H = *I(p.Add(a, v(u(l1))+4))
	K = *I(p.Add(a, u(l1)))
	c = o
f:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if L != K {
		goto g
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if N == H {
		goto h
	}
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if q == 0 {
		goto c
	}
	c = q
	goto f
a:
	return 0
b:
	m.G0 = b + 48
	return h
c:
	h = 0
	goto b
d:
	D = 0
	goto e
h:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 21, 1))))
	if u(g+-1) < 2 {
		h = c
		goto b
	}
	if g == 5 {
		h = c
		goto b
	}
	if g == 0 {
		goto i
	}
	Fn58989(m, 1434845, 501420, 867)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 0, 501420, 351)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53745(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, e, n, o, q, c, r, s, t, f, w, x, g, y, h i
	var z, A, C, D, E, d i
	var F, G j
	_ = D
	l = m.G0
	b = l - 16
	m.G0 = b
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 21, 1))))
	if u(e+-1) < 2 {
		goto d
	}
	if e != 0 {
		goto e
	}
	Fn58989(m, 0, 501420, 387)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return d
f:
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[25])) = E + 1
	d = h
	goto b
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 5425
	*I(p.Add(a, v(u(b))+8)) = 513838
	F = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = F
	Fn53641(m, c, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = base.AtomicLoad32_8u(m, l1, i(20))
	if s != 0 {
		goto h
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	if G == 0 {
		goto i
	}
	Fn54926(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
i:
	f = 1
	w = Fn53646(m, l1, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		d = f
		goto b
	}
h:
	g = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(g))
	y = base.AtomicLoad32_8u(m, c, i(16))
	if y != 1 {
		d = g
		goto b
	}
	h = 0
	base.AtomicStore32_8(m, c, i(16), h)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57688(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto f
e:
	c = l1 + 240
	goto c
d:
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	c = o + q*9120 + 192
	goto c
g:
	return 0
}
func Fn53767(m *base.Module) {
	a := m.M
	var r, s, c, t, f, w, x, b, g, y, l, z, A, B, n, C i
	var D, E, F, G, H, d, h, K, o, L, N, q, O i
	var P, Q, e, R j
	_ = G
	r = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if t == r {
		goto b
	}
	f = 0
c:
	w = 0
	x = *I(p.Add(a, k[27]))
	b = x + f*9120
	g = w
d:
	Fn54934(m, b, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = g + 1
	if l != 3 {
		g = l
		goto d
	}
e:
	z = Fn53645(m, b, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 6147
	*I(p.Add(a, v(u(c))+8)) = 513838
	P = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = P
	Fn52839(m, b+32, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 9020, 8))) = 0
	n = 0
	*I(p.Add(a, v(u(b))+v(k[28]))) = n
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(32), 4))), u(n))
	C = base.AtomicLoad32_8u(m, b, i(60))
	if C != 1 {
		goto f
	}
	D = 0
	base.AtomicStore32_8(m, b, i(60), D)
	E = *I(p.Add(a, v(u(b))+36))
	Fn57688(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[25])) = H + 1
f:
	d = b + 448
	h = 0
g:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4096, 4)))
	switch K + -3 {
	default:
	}
	Q = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, b+504+h, i(0), 8))), v(Q))
	o = h + 64
	if o != 4096 {
		h = o
		goto g
	}
	e = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, d, i(4104), 8))), v(e))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, d, i(4112), 8))), v(e))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, d, i(4120), 8))), v(e))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, d, i(4128), 8))), v(e))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, d, i(4136), 8))), v(e))
	base.MemoryFill(m, b+4592, i(0), i(40))
	R = Fn7923(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*J(p.Add(a, v(u(b))+272)) = R
	Fn53768(m, b+4632, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = f + 1
	O = *I(p.Add(a, k[29]))
	if u(q) < u(O) {
		f = q
		goto c
	}
b:
	m.G0 = c + 16
	return
a:
	return
}
func Fn53778(m *base.Module) {
	var E u
	a := m.M
	var F, b, e, f, l, G, n, o, q, g, H, K, L, r, s, N i
	var t, O, P, w, x, Q, y, z, R, S, T, A, B, C, d, V i
	var c, W, X, Y i
	var h, D, Z j
	_, _ = H, S
	F = m.G0
	b = F - 176
	m.G0 = b
	e = 100
	f = 0
c:
	l = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if G == l {
		t = l
		goto d
	}
	n = 0
	o = n
	q = n
	g = 260
e:
	E++
	if E&16383 == 0 {
		base.SpinRelax()
	}
	H = 0
	K = *I(p.Add(a, k[27]))
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, K+g, i(0), 4)))))
	r = L + o
	s = q + 1
	N = *I(p.Add(a, k[29]))
	if u(s) < u(N) {
		o = r
		q = s
		g = g + 9120
		goto e
	}
	t = r
d:
	O = Fn53777(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	w = O + t
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4))) = w
	if w == 0 {
		goto f
	}
	if u(f) < 60000000 {
		A = f
		goto g
	}
	x = 0
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(18515076), 4)))))
	if Q != 0 {
		goto h
	}
	y = 12931
i:
	z = Fn53779(m, b+12, 3, y, b+164)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = 11150376
	S = Fn59015(m, z)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	A = x
g:
	B = e << 1
	C = 1000000
	if u(B) < u(C) {
		goto j
	}
	d = C
k:
	if e == 0 {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 8))) = base.I64_extend_i32_u(d * 1000)
	V = m.G0
	c = V - 16
	m.G0 = c
	h = *J(p.Add(a, base.MemoryEA(m, v(u(b+168)), 0, 8)))
	if h < 1 {
		goto b
	}
	D = base.I64_div_u_s(h, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = D
	Z = D*3294967296 + h
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = u(Z)
	W = m.G1
m:
	X = Fn9094(m, c, c)
	a = m.M
	if X != -1 {
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(W+28)), 0, 4)))
	if Y == 27 {
		goto m
	}
b:
	m.G0 = c + 16
l:
	e = d
	f = A + d
	goto c
f:
	m.G0 = b + 176
	return
a:
	return
h:
	y = 13077
	goto i
j:
	d = B
	goto k
}
func Fn53870(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, d, c, e, n, b, o, f, q, r, s, g, t, w, h, x i
	var y, z, A, B, C, D, E, F, G, H, j, J, K i
	_, _, _, _ = z, C, G, H
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if l == 0 {
		goto c
	}
	d = 0
	c = d
	e = d
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	b = n + c
	if b == l1 {
		goto a
	}
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if o != 0 {
		goto e
	}
	f = 0
	base.AtomicStore32_8(m, b+5, f, f)
e:
	q = 0
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if r == q {
		goto f
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if s != -268435456 {
		goto g
	}
f:
	g = 536870912
	t = 0
	w = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(g)))
	if w+g <= t {
		goto h
	}
	h = b + 4
	x = base.AtomicLoad32_8u(m, h, i(0))
	if x != 1 {
		goto a
	}
	y = 0
	z = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, h, i(0), 1)), 255, base.Ui32(i(1)), base.Ui32(y)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	Fn57688(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[25])) = D + 1
a:
	j = e + 1
	J = *I(p.Add(a, v(u(l0))+44))
	if u(j) < u(J) {
		c = c + 72
		e = j
		goto d
	}
c:
	return
h:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if E == -536870912 {
		goto i
	}
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if F != -805306368 {
		goto j
	}
i:
	G = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(536870912))))
	goto a
b:
	return
j:
	H = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(1))))
	goto a
}
func Fn53988(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, q, c, r, s, t, w, x, y, z, A, C, d, D, E, e i
	var F, G, f, H, g, K i
	var h, l, L, n, o, N j
	_, _, _, _, _ = t, z, D, G, K
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	q = *I(p.Add(a, v(u(l0))+8))
	c = b + q
	if u(c) < 128 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+8)) = 0
	r = base.I32_div_u_s(b*100, c)
	if u(r) <= u(l1) {
		goto c
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4)))))
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 14853776, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	y = base.I32_div_u_s(w*x, i(100))
	if u(y) <= u(s+128) {
		goto b
	}
	z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(128))))
	A = 0
	C = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427050, 1))))
	if C&8 == A {
		goto b
	}
	d = 0
	D = 18450424
	h = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(18450424), 8)))))
	l = h + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, d, i(18450424), 8))), v(l))
	L = *J(p.Add(a, base.MemoryEA(m, 0, 18450432, 8)))
	if h < L {
		goto b
	}
	*J(p.Add(a, k[31])) = l
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 0
	return
a:
	return
c:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	e = E + 1
	*I(p.Add(a, v(u(l0))+16)) = e
	if u(e) < 5 {
		goto a
	}
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4)))))
	if F == 0 {
		goto a
	}
	G = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(128))))
	f = 0
	*I(p.Add(a, v(u(l0))+16)) = f
	H = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427050, 1))))
	if H&16 == f {
		goto a
	}
	g = 0
	K = 18450520
	n = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, g, i(18450520), 8)))))
	o = n + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, g, i(18450520), 8))), v(o))
	N = *J(p.Add(a, base.MemoryEA(m, 0, 18450528, 8)))
	if n < N {
		goto a
	}
	*J(p.Add(a, k[30])) = o
	goto a
}
func Fn54193(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, c, l, n, f, o, q, d, r, s, t, w, x, y, z, A i
	var C, D, g, e, E, F, G, H, J, K, L, N, O, h i
	var P, Q j
	_ = F
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 192, 4)))
	f = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(q)
	d = Fn11138(m, c, 443252)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, f, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < C {
		goto c
	}
	D = *I(p.Add(a, u(d)))
	Fn9058(m, D)
	a = m.M
c:
	g = 0
	if w == g {
		h = g
		goto d
	}
	e = Fn11138(m, c, 443252)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn46402(m, f, e, c+15)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < L {
		goto f
	}
	N = *I(p.Add(a, u(e)))
	Fn9058(m, N)
	a = m.M
f:
	O = i(*B(p.Add(a, v(u(c))+15)))
	h = O
d:
	m.G0 = c + 16
	return h & 1
a:
	return 0
b:
	y = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < z {
		goto g
	}
	A = *I(p.Add(a, u(d)))
	Fn9058(m, A)
	a = m.M
g:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
e:
	H = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < J {
		goto h
	}
	K = *I(p.Add(a, u(e)))
	Fn9058(m, K)
	a = m.M
h:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn54201(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, c, l, n, f, o, q, d, r, s, t, w, x, y, z, A i
	var C, D, g, e, E, F, G, H, J, K, L, N, O, h i
	var P, Q j
	_ = F
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 100, 4)))
	f = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(q)
	d = Fn11138(m, c, 443252)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, f, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < C {
		goto c
	}
	D = *I(p.Add(a, u(d)))
	Fn9058(m, D)
	a = m.M
c:
	g = 0
	if w == g {
		h = g
		goto d
	}
	e = Fn11138(m, c, 443252)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn46402(m, f, e, c+15)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < L {
		goto f
	}
	N = *I(p.Add(a, u(e)))
	Fn9058(m, N)
	a = m.M
f:
	O = i(*B(p.Add(a, v(u(c))+15)))
	h = O
d:
	m.G0 = c + 16
	return h & 1
a:
	return 0
b:
	y = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < z {
		goto g
	}
	A = *I(p.Add(a, u(d)))
	Fn9058(m, A)
	a = m.M
g:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
e:
	H = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < J {
		goto h
	}
	K = *I(p.Add(a, u(e)))
	Fn9058(m, K)
	a = m.M
h:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn54377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) {
	a := m.M
	var c, f, F, ao, ap, G, aq, K, ar, L, as, N, at, au, av, aw j
	var ax, ay, az, aA, g, O, aB, P, aC, Q, aD, R, aE, S, aF, aG j
	var aH, aI, aJ, aK, aL j
	var l, aM, n, aN, T, aO, U, aP, V, aQ, o, aR, h, q, aS, aT i
	var W, X, aU, r, s, Y, aV, aW, Z, t, aX, aY, aZ, aa, d, ab i
	var ac, ad, ae, a0, af, w, a1, x, a2, ag, a3, ah, a4, ai, a5, y i
	var a6, k, z, a7, a8, aj, ak, a9, A, C, ba, bb, al, bc, am, bd i
	var an, D, be, E, e i
	c = l5
	if l1 == 0 {
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 49, 1))))
	if aM&128 != 0 {
		goto g
	}
	n = -3
h:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 52, 4)))
	T = i(u(aN)>>10) & 1023
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 1))))
	if aO&64 == 0 {
		goto i
	}
	U = -1
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	V = aP & 1023
	if V == 0 {
		r = U
		goto a
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 64, 4)))
	o = 24
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	h = aR
	q = 0
j:
	aS = i(*H(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 2))))
	if aS&4095 != 0 {
		goto c
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if aT != aQ+n*o+T*o+o {
		goto c
	}
	s = q
k:
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 48, 8)))
	Y = 0
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-3)), 0, 1))))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-4)), 0, 1))))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 9, 1))))
	t = *I(p.Add(a, u(l1)))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 43, 1))))
	aY = i(*B(p.Add(a, v(u(t))+42)))
	if s == Y {
		aa = Y
		goto l
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l3+s<<2)), 8, 4)))
	aa = aZ & 268435455
l:
	d = l0 + aa
	F = 40
	ao = j(v(c) >> (uint(F) % 64))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 7, 1))) = b(ao)
	ap = j(v(c) >> 48)
	*B(p.Add(a, v(u(d))+6)) = b(ap)
	G = 8
	aq = j(v(f) >> (uint(G) % 64))
	*B(p.Add(a, v(u(d))+4)) = b(aq)
	K = 16
	ar = j(v(f) >> (uint(K) % 64))
	*B(p.Add(a, v(u(d))+3)) = b(ar)
	L = 24
	as = j(v(f) >> (uint(L) % 64))
	*B(p.Add(a, v(u(d))+2)) = b(as)
	N = 32
	at = j(v(f) >> (uint(N) % 64))
	*B(p.Add(a, v(u(d))+1)) = b(at)
	au = j(v(f) >> (uint(F) % 64))
	*B(p.Add(a, u(d))) = b(au)
	ab = d + 5
	*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))) = b(f)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(c)
	av = j(v(c) >> (uint(G) % 64))
	*B(p.Add(a, v(u(d))+11)) = b(av)
	aw = j(v(c) >> (uint(K) % 64))
	*B(p.Add(a, v(u(d))+10)) = b(aw)
	ax = j(v(c) >> (uint(L) % 64))
	*B(p.Add(a, v(u(d))+9)) = b(ax)
	ay = j(v(c) >> (uint(N) % 64))
	*B(p.Add(a, v(u(d))+8)) = b(ay)
	if Z != 0 {
		goto m
	}
	ac = 0
n:
	ad = 8
	ae = ac - (aX|aY<<(uint(ad)%32)&32512)<<1 + t + i(u(aW<<(uint(ad)%32)|aV)>>3)*-13
	az = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae+17)), 0, 8))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae+22)), 0, 8))) = aA
	return
f:
	a0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 34, 2))))
	af = a0 & 4095
	if af != 0 {
		E = af
		goto d
	}
	w = *I(p.Add(a, v(u(l2))+20))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 49, 1))))
	if a1&128 != 0 {
		goto o
	}
	x = -3
p:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 52, 4)))
	ag = i(u(a2)>>10) & 1023
	a3 = i(*B(p.Add(a, v(u(l2))+32)))
	if a3&64 == 0 {
		goto q
	}
	ah = -1
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	ai = a4 & 1023
	if ai == 0 {
		A = ah
		goto b
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 64, 4)))
	y = 24
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	k = a6
	z = 0
r:
	a7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 2))))
	if a7&4095 != 0 {
		goto e
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if a8 != a5+x*y+ag*y+y {
		goto e
	}
	C = z
s:
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 47, 1))))
	if ba&4 == 0 {
		D = C
		goto t
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	al = bb + C*12
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 16, 4)))
	bd = i(*H(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 2))))
	if bd&4095 != 0 {
		goto u
	}
	an = am & 32767
v:
	D = an
t:
	if D != 0 {
		goto w
	}
	E = 0
d:
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 48, 8)))
	e = l0 + E
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(c)
	O = 8
	aB = j(v(c) >> (uint(O) % 64))
	*B(p.Add(a, v(u(e))+11)) = b(aB)
	P = 16
	aC = j(v(c) >> (uint(P) % 64))
	*B(p.Add(a, v(u(e))+10)) = b(aC)
	Q = 24
	aD = j(v(c) >> (uint(Q) % 64))
	*B(p.Add(a, v(u(e))+9)) = b(aD)
	R = 32
	aE = j(v(c) >> (uint(R) % 64))
	*B(p.Add(a, v(u(e))+8)) = b(aE)
	S = 40
	aF = j(v(c) >> (uint(S) % 64))
	*B(p.Add(a, v(u(e))+7)) = b(aF)
	aG = j(v(c) >> 48)
	*B(p.Add(a, v(u(e))+6)) = b(aG)
	*B(p.Add(a, v(u(e))+5)) = b(g)
	aH = j(v(g) >> (uint(O) % 64))
	*B(p.Add(a, v(u(e))+4)) = b(aH)
	aI = j(v(g) >> (uint(P) % 64))
	*B(p.Add(a, v(u(e))+3)) = b(aI)
	aJ = j(v(g) >> (uint(Q) % 64))
	*B(p.Add(a, v(u(e))+2)) = b(aJ)
	aK = j(v(g) >> (uint(R) % 64))
	*B(p.Add(a, v(u(e))+1)) = b(aK)
	aL = j(v(g) >> (uint(S) % 64))
	*B(p.Add(a, u(e))) = b(aL)
	return
g:
	n = -2
	goto h
a:
	s = r
	goto k
i:
	X = 0
	aU = Fn54283(m, l2, T+1+n, X, X)
	a = m.M
	r = aU
	goto a
c:
	W = q + 1
	if V != W {
		h = h + 12
		q = W
		goto j
	}
	r = U
	goto a
m:
	ac = i(512) << (uint(Z) % 32)
	goto n
o:
	x = -2
	goto p
b:
	C = A
	goto s
q:
	ak = 0
	a9 = Fn54283(m, l2, ag+1+x, ak, ak)
	a = m.M
	A = a9
	goto b
e:
	aj = z + 1
	if ai != aj {
		k = k + 12
		z = aj
		goto r
	}
	A = ah
	goto b
u:
	an = i(u(am) >> 16)
	goto v
w:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l3+D<<2)), 8, 4)))
	E = be & 268435455
	goto d
}
func Fn54418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 float64) {
	a := m.M
	var f, c, g, d, h, e, l, n, o, q, r, s, t, w, x, y i
	var z j
	_ = w
	f = m.G0
	c = f - 48
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	d = Fn9055(m, 160)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 140, 4))) = e
	*B(p.Add(a, v(u(d))+92)) = b(e)
	*I(p.Add(a, v(u(d))+84)) = e
	*I(p.Add(a, v(u(d))+96)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 8))) = 0
	*I(p.Add(a, v(u(d))+76)) = e
	*I(p.Add(a, v(u(d))+108)) = e
	*I(p.Add(a, v(u(d))+16)) = l4
	*I(p.Add(a, v(u(d))+8)) = l5
	*I(p.Add(a, u(d))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 144
	*I(p.Add(a, v(u(c))+16)) = 501571
	z = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+8)) = z
	Fn52839(m, l0+396, c+8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 428, 4)))
	o = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(396), 4))), u(o))
	q = base.AtomicLoad32_8u(m, l0, i(424))
	if q != 1 {
		goto b
	}
	r = 0
	base.AtomicStore32_8(m, l0, i(424), r)
	s = *I(p.Add(a, v(u(l0))+400))
	Fn57688(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[25])) = x + 1
b:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = l6
	*I(p.Add(a, v(u(c))+32)) = d
	*I(p.Add(a, v(u(c))+28)) = l3
	*I(p.Add(a, v(u(c))+24)) = l2
	*I(p.Add(a, v(u(c))+20)) = n
	*I(p.Add(a, v(u(c))+16)) = g
	Fn54402(m, l1, c+16)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = c + 48
		return
	}
a:
	return
}
func Fn54729(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, z, b, A, o, q, g, h, B, k, C, c, r, s, t, d i
	var l, e, D, E, F, G, w, H, n, x, f i
	var K j
	y = 0
	z = m.G0
	b = z - 704
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = l1
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, v(u(b))+16)) = K
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(b))+8)) = A
	o = *I(p.Add(a, base.MemoryEA(m, 0, 14854016, 4)))
	if o == y {
		goto d
	}
	q = o
	g = 14854020
	h = 10
e:
	*I(p.Add(a, v(u(b))+32)) = q
	Fn54699(m, b+8, b+48, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = Fn54733(m, l0, b+48, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k == 10 {
		c = h
		goto c
	}
	if k == 1000 {
		c = h
		goto c
	}
	c = k
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if r != 0 {
		q = r
		g = g + 4
		h = c
		goto e
	}
	if c != 10 {
		f = c
		goto b
	}
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 320, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 52, 4)))
	if t != 0 {
		goto f
	}
	f = 10
b:
	m.G0 = b + 704
	return f
a:
	return 0
f:
	d = 0
	l = 10
	e = t
g:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if u(D) <= u(d) {
		f = l
		goto b
	}
	E = *I(p.Add(a, v(u(e))+4))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E+F*d)), 0, 4)))
	w = Fn54732(m, l0, G, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if w == 10 {
		goto h
	}
	n = w
i:
	x = *I(p.Add(a, v(u(s))+52))
	if x != 0 {
		d = d + 1
		l = n
		e = x
		goto g
	}
	f = n
	goto b
h:
	n = l
	goto i
}
func Fn54826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, k, e, l, d, n, c, o, q, f, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, J, K, L, N, O i
	var P j
	_, _, _, _, _, _, _ = o, t, x, A, C, F, L
	g = m.G0
	b = g - 176
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = 1024
	h = Fn9055(m, 1025)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+164)) = h
	e = Fn54820(m, l0, l1, l2, b+164)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 10 {
		goto c
	}
	d = Fn52838(m, b+12, 1, 12284)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150416
	c = d + 4
	o = Fn9639(m, c, 1476967, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	f = Fn59013(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = Fn9478(m, f)
	a = m.M
	t = Fn9639(m, c, f, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = Fn9639(m, c, 545033, 11)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = Fn9478(m, l2)
	a = m.M
	A = Fn9639(m, c, l2, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = Fn9639(m, c, 1498852, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	L = Fn59015(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	O = *I(p.Add(a, v(u(b))+164))
	Fn9058(m, O)
	a = m.M
	m.G0 = b + 176
	return e
a:
	return 0
c:
	H = *I(p.Add(a, v(u(b))+164))
	J = Fn9460(m, H, 0, 10)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = J
	goto d
b:
	E = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = Fn59015(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
}
func Fn55073(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) {
	a := m.M
	var l, b, f, n, o, g, h, j, c, d, e, q, r, s, k, t i
	var w, x, y i
	_, _, _, _ = o, r, t, x
	l = m.G0
	b = l - 64
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l3 != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = n
	h = f
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = g - j
	d = h + j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e != 0 {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	*I(p.Add(a, u(b))) = q
	r = Fn9423(m, d, c, 50679, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	m.G0 = b + 64
	return
c:
	o = Fn9466(m, l3, f, l4)
	a = m.M
	g = l4
	h = l3
	goto d
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if l2 != 9223372036854775807 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	*I(p.Add(a, v(u(b))+24)) = k
	*I(p.Add(a, v(u(b))+20)) = 47
	*I(p.Add(a, v(u(b))+16)) = e
	t = Fn9423(m, d, c, 50675, b+16)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto a
	}
b:
	return
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 4))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = 47
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = l2
	*I(p.Add(a, v(u(b))+32)) = e
	x = Fn9423(m, d, c, 50662, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn55549(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var e, l, a, n, o, f, q, r, s, g, t, w, x, y, h, z i
	var A, C, D, k, E, d i
	var F j
	e = 0
	l = m.G0
	a = l - 32
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4))) = l1
	n = *I(p.Add(c, base.MemoryEA(m, 0, 18409548, 4)))
	if n == e {
		d = e
		goto a
	}
	o = 0
	*B(p.Add(c, v(u(a))+27)) = b(o)
	*I(p.Add(c, v(u(a))+20)) = 11163348
	*I(p.Add(c, v(u(a))+16)) = 23451
	*I(p.Add(c, v(u(a))+8)) = a + 28
	f = Fn55003(m, 100, 300, 5, a+8, l0+32, a+27)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	y = *I(p.Add(c, v(u(a))+20))
	h = *I(p.Add(c, base.MemoryEA(m, v(u(y)), 4, 4)))
	if h == 0 {
		goto d
	}
	z = *I(p.Add(c, v(u(a))+8))
	m.T0[h].(func(*base.Module, i))(m, z)
	c = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
d:
	if f != 0 {
		d = f
		goto a
	}
	D = i(*B(p.Add(c, v(u(a))+27)))
	if D != 1 {
		d = 0
		goto a
	}
	*I(p.Add(c, u(a))) = 269378
	k = 1815
	Fn52178(m, k, 0, a)
	c = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	d = k
a:
	m.G0 = a + 32
	return d
c:
	r = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	s = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 20, 4)))
	g = *I(p.Add(c, base.MemoryEA(m, v(u(s)), 4, 4)))
	if g == 0 {
		goto f
	}
	t = *I(p.Add(c, v(u(a))+8))
	m.T0[g].(func(*base.Module, i))(m, t)
	c = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
f:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
b:
	return 0
g:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	c = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	c = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, d, g, s, t, w, k, x, l, n, y, e, z, A, h, C i
	var o, q, f, D, E, F, G, H, J, K, L, c i
	var N j
	_, _, _ = E, H, K
	r = m.G0
	d = r - 160
	m.G0 = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 6724, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(base.B2i32(t != 0))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if k != 0 {
		n = k
		goto d
	}
	x = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(x+384)), 0, 4)))
	if l == 0 {
		goto c
	}
	n = l
d:
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(6288), 4)))))
	if y == 0 {
		goto c
	}
	c = 1317
a:
	m.G0 = d + 160
	return c
c:
	e = 0
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(18409552), 4)))))
	if z == 2 {
		c = 3633
		goto a
	}
	if l1 == 0 {
		c = e
		goto a
	}
	A = i(*B(p.Add(a, u(l2))))
	if A&1 == 0 {
		c = e
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	o = C + 1
	*I(p.Add(a, u(h))) = o
	if o != 12 {
		c = e
		goto a
	}
	q = 0
	*I(p.Add(a, u(h))) = q
	f = Fn52838(m, d+8, 3, 11975)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150376
	E = Fn9639(m, f+4, 136432, 46)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	K = Fn59015(m, f)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		c = q
		goto a
	}
b:
	return 0
e:
	G = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	H = Fn59015(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto b
}
func Fn55822(m *base.Module, l0 int32) {
	a := m.M
	var w, b, x, y, z, k, A, l, B, C, n, c, f, D, d, o i
	var E, F, q, r, s, G, g, e, H, h, t, j, J, K, L i
	_ = E
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if w == 0 {
		goto c
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b != 0 {
		x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		y = *I(p.Add(a, u(b)))
		Fn58995(m, x, y)
		a = m.M
		z = *I(p.Add(a, u(b)))
		Fn9058(m, z)
		a = m.M
		Fn9058(m, b)
		a = m.M
	}
	k = Fn58997(m, 24, 23517)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+4))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	n = C
	c = 0
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if f != B {
		n = f
		c = f
		goto d
	}
	if c == 0 {
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if D != 0 {
		goto e
	}
	d = c
f:
	o = d + 16
	E = Fn58998(m, k, o, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if q != s {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	g = d
h:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if e == G {
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if g == H {
		g = e
		goto h
	}
	j = e
i:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	if J == 0 {
		d = j
		goto f
	}
e:
	Fn58989(m, 203745, 513946, 3863)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*I(p.Add(a, v(u(l0))+8)) = k
	*I(p.Add(a, u(l0))) = 0
	return
c:
	Fn58989(m, 206968, 513946, 3848)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	h = q
j:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if t != s {
		h = t
		goto j
	}
	j = h
	goto i
}
func Fn55983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, g, h, j, k, l, n, o, d, q, r, s, t, w, e i
	var f i
	_, _ = g, t
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 296, 4)))
	if c == 10 {
		goto c
	}
	b = c
f:
	*I(p.Add(a, v(u(l1))+296)) = 10
	if b == 16 {
		goto g
	}
	switch b + -32 {
	case 0:
		goto h
	case 1, 8, 9, 10, 11, 12, 16, 17, 18:
		goto i
	case 2, 4, 5, 6, 14, 15:
		goto d
	case 3:
		goto j
	case 7, 19:
		goto b
	case 13:
		goto e
	default:
	}
	switch b + -14 {
	case 0, 5:
		goto d
	default:
	case 3:
		goto e
	}
i:
	Fn58989(m, 0, 517607, 127)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *I(p.Add(a, v(u(l1))+296))
	if e == 10 {
		goto k
	}
	f = e
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
	*I(p.Add(a, v(u(l1))+296)) = 10
	return 0
e:
	t = Fn58780(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
h:
	Fn58989(m, 0, 517607, 121)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 16
	return 1
c:
	Fn58989(m, 795399, 517607, 72)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	goto c
g:
	Fn57064(m, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l1))+296))
	if n == 10 {
		goto m
	}
	Fn57889(m, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l1))+296))
	if d != 10 {
		b = d
		goto f
	}
	goto n
d:
	if l3 == 0 {
		goto b
	}
	Fn58913(m, l1, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn58777(m, l1, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
j:
	if l4 != 0 {
		goto b
	}
	g = Fn58780(m, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto b
	}
a:
	return 0
k:
	f = b
	goto l
}
func Fn56219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, r, s, t, w, d, g, e, f, x, h, y, j, z, A, C i
	var D, E, F, G, H, J, K, L, N, O, P, Q, R, k, l, n i
	var o, S, T, U, V, W, X, Y, Z, q i
	_ = E
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	r = *I(p.Add(a, u(l3)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 108, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if 16 < u(d) {
		goto c
	}
	g = i(1) << (uint(d) % 32)
	if g&4114 != 0 {
		goto e
	}
	if g&81952 != 0 {
		goto f
	}
	if d != 6 {
		goto c
	}
	if l2 == 0 {
		goto g
	}
	e = l2
	f = l1
h:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+-1+e)), 0, 1))) = b(x)
	h = e + -1
	if h != 0 {
		e = h
		f = f + 1
		goto h
	}
g:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 100, 1))))
	if y&32 != 0 {
		goto b
	}
	j = c + l2 + -1
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	A = z ^ 128
	*B(p.Add(a, u(j))) = b(A)
	return
a:
	return
b:
	return
d:
	base.MemoryCopy(m, q, l1, l2)
	goto b
c:
	if l2 == 0 {
		goto b
	}
	q = c
	goto d
f:
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	if n == l {
		goto i
	}
	o = n + l
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 106, 1))))
	U = S | T
	*B(p.Add(a, u(o))) = b(U)
j:
	return
e:
	C = *I(p.Add(a, u(l3)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 136, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, u(l3)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 168, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 15 {
		k = c
		goto k
	}
	L = *I(p.Add(a, u(l3)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 164, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn58080(m, c, l2, t-O)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = Q
k:
	if l2 != 0 {
		q = k
		goto d
	}
	goto b
i:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 1))))
	if V != 1 {
		goto l
	}
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 17, 1))) = b(W)
	X = m.G1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+384)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4))) = Z
l:
	goto j
}
func Fn56414(m *base.Module, l0 int32) {
	a := m.M
	var g, b, d, h, e, k, l, c, n, f, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E i
	var F, G, H j
	_, _, _ = s, y, C
	g = m.G0
	b = g - 16
	m.G0 = b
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
	f = Fn9533(m, b+4, 0, 23752, c)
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
	y = Fn56416(m, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if A != 0 {
		goto f
	}
	B = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = B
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
	s = Fn56416(m, b+8)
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
func Fn56643(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, h, x, g, c, d, y, z, k, A, l, C, n, e, D i
	var E, o, F, q, f, G, K, r, L, s, t, N i
	var O j
	w = m.G0
	b = w - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if x == 0 {
		goto d
	}
	g = h
	c = 0
e:
	d = *I(p.Add(a, v(u(l0))+8))
	if d == 0 {
		e = c
		goto a
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if y&4 == 0 {
		e = c
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	k = z + c*12
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 2))))
	if C&4095 != 0 {
		goto f
	}
	n = l & 32767
g:
	e = n
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 156
	*I(p.Add(a, v(u(b))+8)) = 340804
	O = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = O
	Fn57954(m, d, g, e, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g+e<<2+12)), 0, 4)))
	if E&1073741824 == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if o == 0 {
		goto h
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	q = o
	f = F
i:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+41)), 0, 1))))
	if G&32 != 0 {
		goto j
	}
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	if K == c {
		goto c
	}
j:
	r = q + -1
	if r != 0 {
		q = r
		f = f + 96
		goto i
	}
h:
	Fn54378(m, l0, c, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
c:
	s = c + 1
	t = *I(p.Add(a, v(u(l0))+16))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if u(s) < u(N) {
		g = t
		c = s
		goto e
	}
d:
	m.G0 = b + 16
	return
f:
	n = i(u(l) >> 16)
	goto g
b:
	return
}
func Fn56727(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var y, z, A, C, e, D, f, g, h, k, l, n, o, q, r, s i
	var t, d, w, E, F, c, x i
	y = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 48, 4)))
	e = i(u(C)>>1) & 15
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18514668, 4)))
	if e != 0 {
		f = i(512) << (uint(e) % 32) & 130048
	} else {
		f = D & 131071
	}
	g = f + -47
	if u(g) < 66 {
	} else {
		h = base.I32_div_u_s(g, i(66))
		k = 1
		if u(k) < u(h) {
			l = h
		} else {
			l = k
		}
		n = base.I32_wrap_i64(j(v(l1) >> 8))
		o = base.I32_wrap_i64(j(v(l1) >> 16))
		q = base.I32_wrap_i64(j(v(l1) >> 24))
		r = base.I32_wrap_i64(j(v(l1) >> 32))
		s = base.I32_wrap_i64(j(v(l1) >> 40))
		t = base.I32_wrap_i64(l1)
		d = y
		w = l
		for {
			E = *I(p.Add(a, u(l0)))
			F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 184, 4)))
			c = F + d
			*B(p.Add(a, base.MemoryEA(m, v(u(c+78)), 0, 1))) = b(t)
			*B(p.Add(a, base.MemoryEA(m, v(u(c+77)), 0, 1))) = b(n)
			*B(p.Add(a, base.MemoryEA(m, v(u(c+76)), 0, 1))) = b(o)
			*B(p.Add(a, base.MemoryEA(m, v(u(c+75)), 0, 1))) = b(q)
			*B(p.Add(a, base.MemoryEA(m, v(u(c+74)), 0, 1))) = b(r)
			*B(p.Add(a, base.MemoryEA(m, v(u(c+73)), 0, 1))) = b(s)
			*B(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 1))) = b(t)
			*B(p.Add(a, base.MemoryEA(m, v(u(c+71)), 0, 1))) = b(n)
			*B(p.Add(a, base.MemoryEA(m, v(u(c+70)), 0, 1))) = b(o)
			*B(p.Add(a, base.MemoryEA(m, v(u(c+69)), 0, 1))) = b(q)
			*B(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 1))) = b(r)
			*B(p.Add(a, base.MemoryEA(m, v(u(c+67)), 0, 1))) = b(s)
			x = w + -1
			if x != 0 {
				d = d + 66
				w = x
				continue
			}
			break
			break
		}
	}
	return
}
func Fn56991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, n, d, c, o, h, e, q, r, s, t, w, k, x, y, z i
	var b, A, B, f, C, D, E, F, G, H, K, L i
	var l j
	g = 0
	n = m.G0
	d = n - 16
	m.G0 = d
	c = Fn59055(m, g, 512, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	h = c + 16
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = l
	e = c + 24
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = q
	*I(p.Add(a, u(h))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = c
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	s = r + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(s))
c:
	t = Fn58323(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = Fn57815(m, t, l1, c, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 52, 4))) = 1
	z = *I(p.Add(a, v(u(k))+4))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 60, 4)))
	Fn57890(m, b, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = B
	*I(p.Add(a, v(u(b))+56)) = b
	f = Fn56988(m, 0, l0, l2, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 296, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = f
	if f != 10 {
		goto e
	}
	Fn57891(m, b, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	H = *I(p.Add(a, v(u(b))+44))
	Fn57887(m, H)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		*I(p.Add(a, v(u(l1))+216)) = 9359917
		L = *I(p.Add(a, v(u(d))+12))
		m.G0 = d + 16
		return L
	}
a:
	return 0
e:
	Fn57889(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn58085(m, d+12, l1, b, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn57000(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, c, k, l, n, o, q, r, s, t, w, d i
	var x, y, z, A, B i
	var C, D, E, F, G j
	_, _, _, _, _ = f, k, q, s, z
	e = m.G0
	b = e - 32
	m.G0 = b
	f = Fn9405(m, 1409360, 3, 1, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn58910(m, l0, l1, 3000)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	if c == 1 {
		goto d
	}
	if c == 0 {
		goto b
	}
	if c&1 != 0 {
		goto b
	}
	C = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = D
	*J(p.Add(a, v(u(b))+16)) = C
	k = Fn9386(m, l0, 1556788, b+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	if n != 1 {
		goto e
	}
	E = Fn7920(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	G = base.I64_div_s(E-F, j(1000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = G
	q = Fn9386(m, l0, 9326256, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 116
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(116), 4)))))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 4)))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(116), 4)))))
	if w&240 != 32 {
		goto f
	}
	Fn57001(m, l0, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	z = Fn9405(m, 9330376, 19, 1, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	m.G0 = b + 32
	return
a:
	return
d:
	Fn58989(m, 1453806, 340703, 81)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn57002(m, l0, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn57273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, k, b, c, l, n, d, o, q, r, s, t, e, f, w, x i
	var y, z, A, C, D i
	var E j
	_ = C
	g = 0
	k = m.G0
	b = k - 160
	m.G0 = b
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 2))) = h(g)
	*I(p.Add(a, v(u(l0))+12)) = l5
	*I(p.Add(a, v(u(l0))+8)) = l4
	*I(p.Add(a, v(u(l0))+4)) = l3
	*I(p.Add(a, u(l0))) = l2
	c = l0 + 20
	if l5 != 1 {
		goto d
	}
	Fn57274(m, c, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
e:
	d = Fn57276(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if d == 10 {
		goto c
	}
	q = i(*B(p.Add(a, v(u(l0))+16)))
	if q != 1 {
		goto f
	}
	Fn58989(m, 293578, 510431, 241)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn57275(m, c, l1, l2)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto e
	}
a:
	return 0
c:
	m.G0 = b + 160
	return l0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150416
	C = Fn59015(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
b:
	x = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 31, 1))))
	if -1 < y {
		goto h
	}
	z = *I(p.Add(a, v(u(l0))+20))
	A = *I(p.Add(a, v(u(l0))+28))
	Fn9018(m, z, A&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto a
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 31, 1))))
	if t < 0 {
		goto i
	}
	e = c
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = e
	*I(p.Add(a, u(b))) = d
	f = Fn57277(m, b+8, 1, 12894, b+4, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto g
i:
	e = s
	goto j
}
func Fn57296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B i
	var C, D j
	c = m.G0
	a = c - 32
	m.G0 = a
	if l1 == l2 {
		goto c
	}
	Fn57274(m, a+20, l0, l1)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn57274(m, a+8, l0, l2)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = Fn57297(m, a+20, a+8, 13903)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	w = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
	if -1 < w {
		goto e
	}
	x = *I(p.Add(b, v(u(a))+8))
	y = *I(p.Add(b, v(u(a))+16))
	Fn9018(m, x, y&2147483647)
	b = m.M
e:
	z = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 31, 1))))
	if -1 < z {
		goto f
	}
	A = *I(p.Add(b, v(u(a))+20))
	B = *I(p.Add(b, v(u(a))+28))
	Fn9018(m, A, B&2147483647)
	b = m.M
f:
	m.G0 = a + 32
	return f
c:
	Fn58989(m, 456108, 510431, 869)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	o = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	q = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 31, 1))))
	if -1 < q {
		goto g
	}
	r = *I(p.Add(b, v(u(a))+20))
	s = *I(p.Add(b, v(u(a))+28))
	Fn9018(m, r, s&2147483647)
	b = m.M
g:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
d:
	h = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	k = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
	if -1 < k {
		goto h
	}
	l = *I(p.Add(b, v(u(a))+8))
	n = *I(p.Add(b, v(u(a))+16))
	Fn9018(m, l, n&2147483647)
	b = m.M
h:
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto b
}
func Fn57334(m *base.Module, l0 int32) {
	a := m.M
	var q, c, b, r, e, s, g, h, f, j, l, n, t, w, d, o i
	var x, y i
	q = m.G0
	c = q - 16
	m.G0 = c
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18469264, 4)))
	if u(b) <= 262143 {
		goto d
	}
	r = *I(p.Add(a, k[32]))
	if u(b) < u(r<<2) {
		goto e
	}
	e = Fn9055(m, b+512)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = e + 1
	*I(p.Add(a, v(u(c))+8)) = b + 511
	g = c + 12
	h = c + 8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if u(f) < u(b) {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	l = (j + 511) & -512
	n = l - j
	if u(f-b) < u(n) {
		goto c
	}
	*I(p.Add(a, u(g))) = l
	*I(p.Add(a, u(h))) = f - n
c:
	d = *I(p.Add(a, v(u(c))+12))
	if d == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d+-8)), 0, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 4))) = d - e
	if b == 0 {
		goto f
	}
	base.MemoryFill(m, d, i(0), b)
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))) = d
	m.G0 = c + 16
	return
b:
	o = Fn9036(m, 4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9706628
	Fn9040(m, o, 9706744, 3542)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 858654, 513418, 1360)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 909847, 513418, 1362)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn57441(m *base.Module) int64 {
	a := m.M
	var w, x, b, c, y, l, n, o, d, q, e, r, f, g, z, h i
	var s, A, B, C, D, E, F, G, H i
	var K, t j
	_ = G
	w = 0
	x = m.G0
	b = x - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 235
	*I(p.Add(a, v(u(b))+8)) = 506742
	K = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = K
	Fn52839(m, c+1600, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1652, 4)))
	n = c + 1656
	if l != n {
		goto b
	}
	t = 0
c:
	A = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1600), 4))), u(A))
	B = base.AtomicLoad32_8u(m, c, i(1628))
	if B != 1 {
		goto d
	}
	C = 0
	base.AtomicStore32_8(m, c, i(1628), C)
	D = *I(p.Add(a, v(u(c))+1604))
	Fn57688(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	G = 0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[25])) = H + 1
d:
	m.G0 = b + 16
	return t
a:
	return 0
b:
	o = w
	d = l
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if q == 0 {
		goto g
	}
	e = q
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if r != 0 {
		e = r
		goto h
	}
	h = e
i:
	s = o + 1
	if h != n {
		o = s
		d = h
		goto f
	}
	t = base.I64_extend_i32_u(s)
	goto c
g:
	f = d
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if f != z {
		f = g
		goto j
	}
	h = g
	goto i
e:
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
func Fn57619(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32) int32 {
	c := m.M
	var e, n, a, g, o, f, q, w, r, x, s, h i
	var d, k, l, t j
	e = 0
	d = 0
	n = m.G0
	a = (n - 2560) & -512
	m.G0 = a
	*J(p.Add(c, base.MemoryEA(m, v(u(a+492)), 0, 8))) = d
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 508, 4))) = e
	*J(p.Add(c, v(u(a))+500)) = d
	*B(p.Add(c, v(u(a))+480)) = b(e)
	*J(p.Add(c, v(u(a))+472)) = 2203318223360
	*J(p.Add(c, v(u(a))+484)) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+452)), 0, 8))) = d
	*I(p.Add(c, v(u(a))+468)) = e
	*J(p.Add(c, v(u(a))+460)) = d
	*B(p.Add(c, v(u(a))+440)) = b(e)
	*J(p.Add(c, v(u(a))+432)) = 2207613190656
	*J(p.Add(c, v(u(a))+444)) = d
	if l4 == e {
		goto c
	}
	k = l1
	l = l3
	g = l4
d:
	o = 2048
	if u(g) < u(o) {
		goto e
	}
	f = o
f:
	q = Fn57617(m, a+472, 0, l0, a+512, k, f, 0, 1)
	c = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if q != 10 {
		h = q
		goto b
	}
	r = Fn57613(m, a+432, 23416, l2, a+512, l, f)
	c = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if r != 10 {
		h = r
		goto b
	}
	t = base.I64_extend_i32_u(f)
	s = g - f
	if s != 0 {
		k = k + t
		l = l + t
		g = s
		goto d
	}
c:
	h = 10
b:
	m.G0 = n
	return h
e:
	f = g
	goto f
a:
	return 0
}
func Fn58254(m *base.Module, l0 int32) {
	a := m.M
	var g, k, f, t, w, l, x, n, o, y, d, z, h, j, q, e i
	var A, r, C, c, D, s, E, F, G, H i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, v(u(l0))+56)) = k
	f = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 296, 4)))
	if f == 0 {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if t == 0 {
		goto f
	}
	*I(p.Add(a, v(u(f))+8)) = 0
	w = *I(p.Add(a, v(u(f))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = *I(p.Add(a, u(f)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = l
f:
	o = 0
	*I(p.Add(a, v(u(g))+296)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = o
e:
	y = 1
	*B(p.Add(a, v(u(g))+272)) = b(y)
	if k == 0 {
		goto g
	}
	d = *I(p.Add(a, v(u(g))+100))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	h = d + z
	j = 0
	q = *I(p.Add(a, v(u(d))+20))
	if q == j {
		c = j
		goto c
	}
	e = q
h:
	if u(h) < u(e) {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	if u(e+A) < u(h) {
		goto d
	}
	c = e
c:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	if h == c+D {
		goto b
	}
	s = h - c
	*I(p.Add(a, v(u(c))+40)) = s
	if d == c {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if s != E {
		goto b
	}
	Fn59057(m, d, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	Fn59059(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
g:
	Fn58989(m, 206855, 515677, 1204)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c = j
	goto c
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn59057(m, d, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if r != 0 {
		e = r
		goto h
	}
	goto i
a:
	return
}
func Fn58345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var d, t, f, g, k, e, w, l, x, b, y, n, z, A, B, C i
	var o, c, D, q, h, E, F, G, r, H, K i
	var s j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 188, 4)))
	if d == 0 {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	f = d + t
	g = 0
	k = *I(p.Add(a, v(u(d))+20))
	if k == g {
		b = g
		goto c
	}
	e = k
f:
	if u(f) < u(e) {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	if u(e+w) < u(f) {
		goto d
	}
	b = e
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if f == b+y {
		goto b
	}
	n = f - b
	*I(p.Add(a, v(u(b))+40)) = n
	if d == b {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if n != z {
		goto b
	}
	Fn59057(m, d, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	Fn59059(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l2))+188))
	r = C
g:
	H = Fn58477(m, l3, l8, l1, l4, l0, l5, r, l6, l7, l9)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return H
e:
	o = 0
	c = Fn59055(m, o, 200, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	q = c + 16
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = s
	h = c + 24
	E = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = E
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = c
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4)))))
	G = F + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), u(G))
h:
	*I(p.Add(a, v(u(l2))+188)) = c
	r = c
	goto g
i:
	b = g
	goto c
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn59057(m, d, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l != 0 {
		e = l
		goto f
	}
	goto i
a:
	return 0
}
func Fn58590(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, e, f, o, g, b, k, l, q, r i
	var c, d, n j
	h = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = c
	*I(p.Add(a, v(u(l0))+8)) = h
	*J(p.Add(a, u(l0))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8))) = c
	*J(p.Add(a, v(u(l0))+52)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+41)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+60)), 0, 8))) = c
	if l1 == h {
		goto b
	}
	e = l1 * 48
	f = Fn9055(m, e+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = e
	if e == 0 {
		goto c
	}
	g = 0
d:
	b = f + g
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+29)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = d
	k = 48
	*J(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = d
	l = g + k
	if u(l) < u(e) {
		g = l
		goto d
	}
c:
	*I(p.Add(a, v(u(l0))+64)) = -1
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, v(u(l0))+8)) = f + 16
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 8))) = n
	*I(p.Add(a, v(u(l0))+52)) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+41)), 0, 8))) = n
	Fn54027(m, l0+12, 86, 507439, 131)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return l0
b:
	Fn58989(m, 1082949, 507439, 121)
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
}
func Fn59014(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, c, b, w, x, d, q, y, e, r, z, f, s, A, g, h i
	var B, C, D, k, l, n, o, E, F, G i
	var H, K j
	_ = F
	t = m.G0
	c = t - 16
	m.G0 = c
	b = Fn9626(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = 0
	q = Fn64572(m, x, 1, d, d)
	a = m.M
	if q == d {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = 1
b:
	H = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))))
	y = *I(p.Add(a, u(b)))
	e = 0
	r = Fn64572(m, y, 65536, e, e)
	a = m.M
	if r == e {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = H
c:
	K = j(*I(p.Add(a, v(u(l0))+144)))
	z = *I(p.Add(a, u(b)))
	f = 0
	s = Fn64572(m, z, 2, f, f)
	a = m.M
	if s == f {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = K
d:
	A = *I(p.Add(a, u(b)))
	g = 0
	h = Fn64572(m, A, 512, g, g)
	a = m.M
	if h == g {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = 6
	*I(p.Add(a, u(h))) = 1007706
e:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	D = *I(p.Add(a, u(b)))
	k = 0
	l = Fn64572(m, D, 524288, k, k)
	a = m.M
	if l == k {
		goto f
	}
	if C < 0 {
		goto g
	}
	n = l1
h:
	if n != 0 {
		goto i
	}
	o = 9359917
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = o
	E = Fn9478(m, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = E
f:
	F = Fn9629(m, b)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		m.G0 = c + 16
		return
	}
a:
	return
g:
	n = B
	goto h
i:
	o = n
	goto j
}
func Fn59046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var c, q, b, r, d, w, x, y, e, g, h, s, t, k, z, A i
	var l, n, f, o, B, C, D, E i
	var F j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	q = 1023
	b = (c + 1) & q
	*I(p.Add(a, v(u(l0))+52)) = b | c&-1024
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	*I(p.Add(a, v(u(l0))+56)) = (r+1024)&1047552 | r&-1047553
	d = c & q
	if l2 == 0 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	x = *I(p.Add(a, v(u(l0))+136))
	if b != w+i(u(c)>>10)&1023-x {
		e = l1
		goto e
	}
	y = *I(p.Add(a, v(u(l0))+16))
	e = y
e:
	g = *I(p.Add(a, v(u(l0))+76))
	if d == 0 {
		o = g
		goto b
	}
	if g != 0 {
		o = g
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	t = (b + 7) & 2040
	F = j(*U(p.Add(a, v(u(h))+28)))
	if v(base.I64_extend_i32_u(s)+base.I64_extend_i32_u(t)) <= v(F) {
		l = h
		n = s
		goto c
	}
	k = Fn59052(m, e, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if k != 0 {
		goto f
	}
	f = 0
g:
	if b == 0 {
		goto h
	}
	base.MemoryFill(m, f, i(0), b)
h:
	*I(p.Add(a, v(u(l0))+76)) = f
	o = f
b:
	B = Fn59041(m, o, d, l2, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+76)) = B
d:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	Fn59047(m, D+d*24, d, l3, l4, l5, l6, l7, l8, l9)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4))) = n + t
	f = l + n
	goto g
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	l = k
	n = A
	goto c
a:
	return
}
func Fn59792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, J, b, K, L, N, O, c, P, s, Q, e, t, R, f, g i
	var S, k, w, T, x, U, y, z, l, n, o, A, C, D, E, F i
	var q, V, W, X, Y, Z, aa, ab, ac, d, ad, ae, G i
	var af j
	_, _ = ab, ad
	r = 0
	J = m.G0
	b = J - 64
	m.G0 = b
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if r < K {
		G = r
		goto f
	}
	L = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 2))) = h(L)
	*I(p.Add(a, u(b))) = 11515044
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 4)))
	c = m.T0[O].(func(*base.Module, i, i) i)(m, l1, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 2))))
	if s&1 == 0 {
		goto g
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	if Q&1 != 0 {
		goto c
	}
	d = 0
a:
	ad = Fn60353(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	G = d
f:
	m.G0 = b + 64
	return G
b:
	aa = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ab = Fn60353(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
d:
	return 0
c:
	V = *I(p.Add(a, v(u(l0))+4))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 56, 4)))
	Y = m.T0[X].(func(*base.Module, i, i) i)(m, l2, V)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	d = Y
	goto a
g:
	e = 0
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))))
	if t&1 != 0 {
		d = e
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = base.I32_extend16_s(s)
	if f < 0 {
		goto h
	}
	g = f >> 5
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = base.I32_extend16_s(t)
	if k < 0 {
		goto j
	}
	w = k >> 5
k:
	if g != w {
		d = e
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if f&2 != 0 {
		goto l
	}
	x = T
m:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if k&2 != 0 {
		goto n
	}
	y = U
o:
	z = g << 1
	l = 0
	if z == l {
		q = l
		goto e
	}
	n = x
	o = y
	A = z
p:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if C != D {
		goto q
	}
	E = 1
	F = A + -1
	if F != 0 {
		n = n + E
		o = o + E
		A = F
		goto p
	}
	q = l
e:
	if q != 0 {
		d = e
		goto a
	}
	goto c
h:
	g = R
	goto i
j:
	w = S
	goto k
l:
	x = l0 + 14
	goto m
n:
	y = c + 6
	goto o
q:
	q = C - D
	goto e
}
func Fn60060(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, d, o, q, r, s, c, t, h, w, x, e, j, k, y i
	var l, f, z, g, A, B, C i
	n = m.G0
	b = n - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(b))+16)) = d
	*I(p.Add(a, v(u(b))+24)) = d
	q = m.T0[o].(func(*base.Module, i) i)(m, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, v(u(b))+12)) = s
	c = Fn60056(m, l1, b+12, q)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = h
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if w < h {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, v(u(l1))+24)) = x + -1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	j = *I(p.Add(a, v(u(l1))+16))
	if j == 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if k == 0 {
		goto c
	}
	m.T0[j].(func(*base.Module, i))(m, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	l = *I(p.Add(a, v(u(l1))+20))
	if l != 0 {
		goto e
	}
	g = e
d:
	*J(p.Add(a, u(c))) = 2147483648
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 0
	*I(p.Add(a, u(l0))) = g
	A = *I(p.Add(a, v(u(l1))+24))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if B <= A {
		goto b
	}
	*I(p.Add(a, v(u(b))+20)) = 0
	Fn60055(m, l1, b+20)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
e:
	f = 0
	if e == f {
		g = f
		goto d
	}
	m.T0[l].(func(*base.Module, i))(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = f
	goto d
}
func Fn60181(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aY, aZ, a0, ac, L, a1, a2, a3, a4, a5, ad, a6, ae, a7, af, ag i
	var N, a8, a9, ah, ba, l, bb, ai, bc, aj, b5, n, b6, b7, b8, s i
	var ak, d, e, al, O, t, bd, am, an, w, be, bf, bg, bh, ao, ap i
	var aq, ar, P, bi, x, bj, b9, bk, y, bl, ca, bm, bn, cb, as, at i
	var au, bo, av, aw, Q, cc, R, S, ax, bp, bq, b, br, ay, z, bs i
	var bt, f, cd, bu, ce, cf, A, bv, T, bw, bx, cg, ch, az, U, by i
	var bz, ci, bA, bB, aA, aB, bC, o, cj, bD, aC, aD, bE, aE, aF, ck i
	var q, cl, cm, cn, C, aG, g, j, aH, V, D, bF, aI, aJ, E, bG i
	var bH, bI, bJ, aK, aL, aM, aN, W, bK, F, bL, co, bM, G, bN, cp i
	var bO, bP, cq, aO, aP, aQ, bQ, aR, aS, X, cr, Y, Z, aT, bR, bS i
	var c, bT, aU, J, bU, bV, k, cs, bW, ct, cu, K, bX, aa, bY, bZ i
	var cv, cw, aV, ab, b0, b1, cx, b2, b3, aW, aX, b4, r, cy i
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aZ = l0 + aY
	a0 = 2
	ac = aZ + a0
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 2))))
	if u(L) < u(a0) {
		N = 0
		goto m
	}
	a1 = 0
	a2 = L
	a3 = a1
	a4 = L
	a5 = a1
n:
	ad = i(u(a3+a2) >> 1)
	a6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ac+ad*6)), 0, 2))))
	if a6 != 0 {
		goto o
	}
	ae = a4
p:
	a7 = ae & 65535
	if a6 != 0 {
		goto q
	}
	af = ad
r:
	ag = af & 65535
	if ag < a7+-1 {
		a2 = a7
		a3 = ag
		a4 = ae
		a5 = af
		goto n
	}
	N = ag * 6
m:
	a8 = L * 6
	if u(a8) <= u(N) {
		goto c
	}
	a9 = ac + N
	ah = i(*H(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 2))))
	if 34814 < u(ah) {
		bE = ah
		aE = a9
		goto s
	}
	ba = ah
	l = N + aY + l0 + 8
t:
	bb = l + -6
	ai = ba << 5 & 2097120
	bc = ai | 31
	aj = 0
	b5 = m.G0
	n = b5 - 160
	m.G0 = n
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(bb)), 2, 2))))
	b8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(bb)), 4, 2))))
	s = aj
	ak = l0 + b6 + b7<<16 + b8
	d = n + 80
	e = n
	al = aj
	O = aj
u:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	if u(al&65535) < 12 {
		goto v
	}
	bd = 4
	am = i(u(t&240)>>(uint(bd)%32)) | al<<(uint(bd)%32)&48 + 12
w:
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))) = h(am)
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(s)
	an = am + s
	w = t & 15
	if u(w) <= 11 {
		goto x
	}
	be = 2
	ao = an
	ap = d + be
	aq = e + be
	ar = w
	P = O + 1
g:
	bi = ak + 1
	if u(P&65535) < 32 {
		s = ao
		ak = bi
		d = ap
		e = aq
		al = ar
		O = P
		goto u
	}
	if bc < ai {
		aC = 1
		goto h
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bj = l0 + 18
	b9 = *I(p.Add(a, u(l0)))
	bk = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 2))))
	y = ai
y:
	bl = y << 1 & 62
	ca = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+80+bl)), 0, 2))))
	bm = bi + ca
	bn = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+bl)), 0, 2))))
	if l2&-3 == 0 {
		ax = bn
		bp = bm
		goto z
	}
	if u(bk&65535) < 60 {
		goto A
	}
	cb = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 2))))
	if cb != 65535 {
		o = x
		goto a
	}
A:
	as = bn
	at = l2
	au = bm
B:
	if as&65535 != 0 {
		goto C
	}
	R = 0
	S = au
i:
	if 1 < at {
		as = R
		at = at + -1
		au = S
		goto B
	}
	ax = R
	bp = S
z:
	if ax&65535 == 0 {
		o = x
		goto a
	}
	bq = ax
	b = x
	br = bp
D:
	ay = bq
	z = br
E:
	bs = z + 1
	bt = ay + -1
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if u(f) < u(bk&65535) {
		goto F
	}
	if f == 59 {
		o = b
		goto a
	}
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if f != cd {
		goto d
	}
	bA = bt
	bB = bs
G:
	aA = b + 1
	aB = bA
	bC = bB
H:
	if aB&65535 != 0 {
		bq = aB
		b = aA
		br = bC
		goto D
	}
	o = aA
a:
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if cj != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = y
	aC = 0
h:
	m.G0 = n + 160
	if aC == 0 {
		goto c
	}
	if u(ac+a8) <= u(l) {
		goto c
	}
	aD = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	if u(aD) <= 34814 {
		ba = aD
		l = l + 6
		goto t
	}
	bE = aD
	aE = l + 0
s:
	if bE != 34815 {
		goto c
	}
	aF = 0
	ck = m.G0
	q = ck - 160
	m.G0 = q
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	cm = i(*H(p.Add(a, base.MemoryEA(m, v(u(aE)), 2, 2))))
	cn = i(*H(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 2))))
	C = aF
	aG = l0 + cl + cm<<16 + cn
	g = q + 80
	j = q
	aH = aF
	V = aF
I:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	if u(aH&65535) < 12 {
		goto J
	}
	bF = 4
	aI = i(u(D&240)>>(uint(bF)%32)) | aH<<(uint(bF)%32)&48 + 12
K:
	*H(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 2))) = h(aI)
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))) = h(C)
	aJ = aI + C
	E = D & 15
	if u(E) <= 11 {
		goto L
	}
	bG = 2
	aK = aJ
	aL = g + bG
	aM = j + bG
	aN = E
	W = V + 1
j:
	bK = aG + 1
	if u(W&65535) < 32 {
		C = aK
		aG = bK
		g = aL
		j = aM
		aH = aN
		V = W
		goto I
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bL = l0 + 18
	co = *I(p.Add(a, u(l0)))
	bM = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 2))))
	G = 1114080
M:
	bN = G << 1 & 62
	cp = i(*H(p.Add(a, base.MemoryEA(m, v(u(q+80+bN)), 0, 2))))
	bO = bK + cp
	bP = i(*H(p.Add(a, base.MemoryEA(m, v(u(q+bN)), 0, 2))))
	if l2&-3 == 0 {
		aT = bP
		bR = bO
		goto N
	}
	if u(bM&65535) < 60 {
		goto O
	}
	cq = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 2))))
	if cq != 65535 {
		r = F
		goto b
	}
O:
	aO = bP
	aP = l2
	aQ = bO
P:
	if aO&65535 != 0 {
		goto Q
	}
	Y = 0
	Z = aQ
k:
	if 1 < aP {
		aO = Y
		aP = aP + -1
		aQ = Z
		goto P
	}
	aT = Y
	bR = Z
N:
	if aT&65535 == 0 {
		r = F
		goto b
	}
	bS = aT
	c = F
	bT = bR
R:
	aU = bS
	J = bT
S:
	bU = J + 1
	bV = aU + -1
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	if u(k) < u(bM&65535) {
		goto T
	}
	if k == 59 {
		r = c
		goto b
	}
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if k != cs {
		goto e
	}
	b2 = bV
	b3 = bU
U:
	aW = c + 1
	aX = b2
	b4 = b3
V:
	if aX&65535 != 0 {
		bS = aX
		c = aW
		bT = b4
		goto R
	}
	r = aW
b:
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if cy != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = G
W:
	m.G0 = q + 160
c:
	return
o:
	ae = ad
	goto p
q:
	af = a5
	goto r
X:
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(s)
	bg = t&63 + 12
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))) = h(bg)
	bh = 2
	ao = s + bg
	ap = d + bh
	aq = e + bh
	ar = 0
	P = O + 1
	goto g
v:
	if 191 < u(t&255) {
		goto X
	}
	am = i(u(t&240) >> 4)
	goto w
x:
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 2))) = h(w)
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 2))) = h(an)
	bf = 4
	ao = an + w
	ap = d + bf
	aq = e + bf
	ar = w
	P = O + 2
	goto g
Y:
	aC = bD
	goto h
d:
	bD = 1
	if y != bc {
		y = y + bD
		goto y
	}
	goto Y
C:
	bo = as
	av = au
Z:
	aw = av + 1
	Q = bo + -1
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if cc == 59 {
		R = Q
		S = aw
		goto i
	}
	if Q&65535 != 0 {
		bo = Q
		av = aw
		goto Z
	}
	R = Q
	S = aw
	goto i
l:
	o = x
	goto a
aa:
	az = l0 + b9 + bx
	U = b
ab:
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if by == 0 {
		aA = U
		aB = A
		bC = T
		goto H
	}
	bz = 1
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if by == ci {
		az = az + bz
		U = U + bz
		goto ab
	}
	goto d
F:
	bu = i(*H(p.Add(a, base.MemoryEA(m, v(u(bj+f<<1)), 0, 2))))
	if bu != 65534 {
		A = bt
		bv = bu
		T = bs
		goto ac
	}
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 1, 1))))
	cf = i(*H(p.Add(a, base.MemoryEA(m, v(u(bj+f<<9+ce<<1)), 0, 2))))
	A = ay + -2
	bv = cf
	T = z + 2
ac:
	bw = 65535
	bx = bv & bw
	if bx != bw {
		goto aa
	}
	if f == 59 {
		goto ad
	}
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if f == cg {
		bA = A
		bB = T
		goto G
	}
	goto d
ad:
	if base.B2i32(l2 == 2)&base.B2i32(b == x) == 0 {
		o = b
		goto a
	}
	ch = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 2))))
	if ch != 65535 {
		goto l
	}
	if A&65535 != 0 {
		ay = A
		z = T
		goto E
	}
	goto l
ae:
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))) = h(C)
	bI = D&63 + 12
	*H(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 2))) = h(bI)
	bJ = 2
	aK = C + bI
	aL = g + bJ
	aM = j + bJ
	aN = 0
	W = V + 1
	goto j
J:
	if 191 < u(D&255) {
		goto ae
	}
	aI = i(u(D&240) >> 4)
	goto K
L:
	*H(p.Add(a, base.MemoryEA(m, v(u(j)), 2, 2))) = h(E)
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 2))) = h(aJ)
	bH = 4
	aK = aJ + E
	aL = g + bH
	aM = j + bH
	aN = E
	W = V + 2
	goto j
e:
	if G != 1114111 {
		G = G + 1
		goto M
	}
	goto W
Q:
	bQ = aO
	aR = aQ
af:
	aS = aR + 1
	X = bQ + -1
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 1))))
	if cr == 59 {
		Y = X
		Z = aS
		goto k
	}
	if X&65535 != 0 {
		bQ = X
		aR = aS
		goto af
	}
	Y = X
	Z = aS
	goto k
f:
	r = F
	goto b
ag:
	aV = l0 + co + bZ
	ab = c
ah:
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 1))))
	if b0 == 0 {
		aW = ab
		aX = K
		b4 = aa
		goto V
	}
	b1 = 1
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	if b0 == cx {
		aV = aV + b1
		ab = ab + b1
		goto ah
	}
	goto e
T:
	bW = i(*H(p.Add(a, base.MemoryEA(m, v(u(bL+k<<1)), 0, 2))))
	if bW != 65534 {
		K = bV
		bX = bW
		aa = bU
		goto ai
	}
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 1, 1))))
	cu = i(*H(p.Add(a, base.MemoryEA(m, v(u(bL+k<<9+ct<<1)), 0, 2))))
	K = aU + -2
	bX = cu
	aa = J + 2
ai:
	bY = 65535
	bZ = bX & bY
	if bZ != bY {
		goto ag
	}
	if k == 59 {
		goto aj
	}
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if k == cv {
		b2 = K
		b3 = aa
		goto U
	}
	goto e
aj:
	if base.B2i32(l2 == 2)&base.B2i32(c == F) == 0 {
		r = c
		goto b
	}
	cw = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 2))))
	if cw != 65535 {
		goto f
	}
	if K&65535 != 0 {
		aU = K
		J = aa
		goto S
	}
	goto f
	goto f
}
func Fn60274(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, s, j, l, n, d, f, t, o, w, x, y, z, A, g i
	var C, D, E, q, e, F, r, G, H i
	h = 1114113
	if l1 < h {
		goto d
	}
	c = h
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if c <= s {
		goto f
	}
	if 24 < l1 {
		goto g
	}
	d = c + 25
c:
	f = d << 2
	if f != 0 {
		goto h
	}
	q = 11206224
i:
	e = *I(p.Add(a, v(u(l0))+28))
	if e == l0+52 {
		goto a
	}
	if e == 11206224 {
		goto a
	}
	F = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if r == F {
		goto j
	}
	G = *I(p.Add(a, k[33]))
	m.T0[r].(func(*base.Module, i, i))(m, G, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
a:
	*I(p.Add(a, v(u(l0))+32)) = d
	*I(p.Add(a, v(u(l0))+28)) = q
f:
	return 1
d:
	c = l1
	goto e
g:
	if !(2500 < u(l1)) {
		d = c * 5
		goto c
	}
	j = c << 1
	l = 1114113
	if u(j) < u(l) {
		goto k
	}
	n = l
l:
	d = n
	goto c
k:
	n = j
	goto l
h:
	t = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if o == t {
		goto m
	}
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	x = m.T0[o].(func(*base.Module, i, i) i)(m, w, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	g = x
n:
	if g != 0 {
		q = g
		goto i
	}
	C = Fn60243(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 1))) = b(E)
	return 0
m:
	z = Fn9055(m, f)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		g = z
		goto n
	}
b:
	return 0
j:
	Fn9058(m, e)
	a = m.M
	goto a
}
func Fn60460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ag, h, ah, ai, j, o, C, D, n, k, q, aj, E, ak, al i
	var am, F, an, r, G, ao, J, f, K, L, ap, aq, ar, as, at, au i
	var av, b, g, e, l, N, O, s, P, t, Q, w, aw, R, ax, ay i
	var S, T, U, V, x, az, aA, W, X, y, Y, aB, Z, aa, ab, ac i
	var ad, z, aC, ae, af, aD, d, A, aE, aF, aG, aH, aI, aJ, c i
	B = 0
	ag = m.G0
	h = ag - 16
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = B
	if l3 == B {
		c = l2
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < ah {
		c = l2
		goto a
	}
	if l0 != 0 {
		goto g
	}
	*I(p.Add(a, u(l3))) = 1
	c = l2
a:
	m.G0 = h + 16
	return c
g:
	if l1 < 0 {
		goto e
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if ai <= l1 {
		goto e
	}
	j = *I(p.Add(a, v(u(l0))+88))
	o = i(u(j) >> 28)
	if 14 < u(o) {
		c = l2
		goto a
	}
	C = i(1) << (uint(o) % 32)
	if C&16579 != 0 {
		goto h
	}
	if C&52 != 0 {
		goto i
	}
	if i(1)<<(uint(o)%32)&768 == 0 {
		c = l2
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+4))
	n = D + 20
	k = -1
	if l1 < 0 {
		f = k
		goto c
	}
	q = j & 268435455
	switch i(u(j)>>28) + -8 {
	case 0:
		goto j
	case 1:
		goto k
	default:
		f = k
	}
c:
	K = f
l:
	L = 0
	ap = *I(p.Add(a, v(u(l0))+12))
	aq = *I(p.Add(a, v(u(l0))+16))
	ar = Fn60462(m, D, K, L, l1, ap, aq, L, l2, l3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	c = ar
	goto a
e:
	*I(p.Add(a, u(l3))) = 2
	c = l2
	goto a
i:
	av = *I(p.Add(a, v(u(l0))+4))
	b = av + 20
	g = h + 12
	e = -1
	if l1 < 0 {
		d = e
		goto b
	}
	l = j & 268435455
	switch i(u(j)>>28) + -2 {
	case 0:
		goto m
	default:
		d = e
	case 2:
		goto n
	case 3:
		goto o
	}
b:
	A = d
f:
	aE = *I(p.Add(a, v(u(l0))+4))
	aF = *I(p.Add(a, v(u(h))+12))
	aG = *I(p.Add(a, v(u(l0))+12))
	aH = *I(p.Add(a, v(u(l0))+16))
	aI = Fn60462(m, aE, A, aF, l1, aG, aH, 0, l2, l3)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto d
	}
	c = aI
	goto a
h:
	at = Fn60453(m, l2, l0, l3)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	c = at
	goto a
k:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	F = am + q<<1
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))))
	if u(an) <= u(l1) {
		f = k
		goto c
	}
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(F+l1<<1)), 2, 2))))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	if r < G {
		J = r
		goto p
	}
	ao = *I(p.Add(a, v(u(n))+28))
	J = r - G + ao
p:
	f = J | 1610612736
	goto c
j:
	if q == 0 {
		f = k
		goto c
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	E = aj + q<<2
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if ak <= l1 {
		f = k
		goto c
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(E+l1<<2)), 4, 4)))
	K = al
	goto l
d:
	return 0
n:
	if l == 0 {
		d = e
		goto b
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	ab = aa + l<<2
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if ac <= l1 {
		d = e
		goto b
	}
	ad = ab + 4
	if g == 0 {
		goto q
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ad+l1<<2)), 0, 4)))
	if z < 0 {
		goto r
	}
	ae = aa + z
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = ae
q:
	af = 2
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(ad+ac<<(uint(af)%32)+l1<<(uint(af)%32))), 0, 4)))
	d = aD
	goto b
o:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	S = ay + l<<1
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 2))))
	if u(T) <= u(l1) {
		d = e
		goto b
	}
	U = S + 2
	if g == 0 {
		goto t
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(U+l1<<1)), 0, 2))))
	if V <= x {
		goto u
	}
	az = *I(p.Add(a, v(u(b))+4))
	W = az + x
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = W
t:
	X = 1
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(U+l1<<(uint(X)%32)+T<<(uint(X)%32))), 0, 2))))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if y < Y {
		Z = y
		goto w
	}
	aB = *I(p.Add(a, v(u(b))+28))
	Z = y - Y + aB
w:
	A = Z | 1610612736
	goto f
m:
	if l == 0 {
		d = e
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	O = N + l<<2
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 2))))
	if u(s) <= u(l1) {
		d = e
		goto b
	}
	P = O + 2
	t = 1
	if g == 0 {
		goto x
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(P+l1<<1)), 0, 2))))
	if Q <= w {
		goto y
	}
	R = N + w
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = R
x:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(P+s<<(uint(t)%32)+(s^-1)&t<<(uint(t)%32)+l1<<2)), 0, 4)))
	A = ax
	goto f
y:
	aw = *I(p.Add(a, v(u(b))+12))
	R = aw + w - Q
	goto z
u:
	aA = *I(p.Add(a, v(u(b))+12))
	W = aA + x - V
	goto v
r:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	ae = aC + z&2147483647
	goto s
}
func Fn60463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aq, r, y, ar, s, as, c, at, t, z, O, au, av, b, h i
	var P, A, aw, Q, ax, ay, az, R, aA, B, aB, j, k, aC, d, l i
	var g, o, S, T, C, U, D, V, E, aD, W, aE, aF, X, Y, Z i
	var aa, F, aG, aH, ab, ac, G, ad, aI, ae, af, ag, ah, ai, J, aJ i
	var aj, ak, aK, f, K, aL, aM, aN, w, q, L, aO, al, aP, aQ, aR i
	var am, aS, N, an, aT, ao, n, ap, aU, aV, aW, aX, e i
	x = 0
	aq = m.G0
	r = aq - 16
	m.G0 = r
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = x
	if l3 == x {
		e = x
		goto a
	}
	y = 0
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if y < ar {
		e = y
		goto a
	}
	if l0 != 0 {
		goto h
	}
	*I(p.Add(a, u(l3))) = 1
	e = y
a:
	m.G0 = r + 16
	return e
h:
	s = 0
	if l1 < s {
		goto f
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if as <= l1 {
		goto f
	}
	c = *I(p.Add(a, v(u(l0))+88))
	switch i(u(c) >> 28) {
	case 0, 6:
		goto i
	case 1, 7, 14:
		goto j
	case 2, 4, 5:
		goto k
	case 3:
		goto l
	case 8, 9:
		goto m
	default:
	}
	*I(p.Add(a, u(l3))) = 5
	e = s
	goto a
f:
	*I(p.Add(a, u(l3))) = 2
	e = s
	goto a
j:
	*I(p.Add(a, u(l3))) = 17
	e = s
	goto a
l:
	aW = Fn60459(m, l0, c, l1, l2, l3)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto e
	}
	e = aW
	goto a
m:
	aN = *I(p.Add(a, v(u(l0))+4))
	w = aN + 20
	q = -1
	if l1 < 0 {
		n = q
		goto c
	}
	L = c & 268435455
	switch i(u(c)>>28) + -8 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		n = q
	}
c:
	ap = n
p:
	aU = Fn60459(m, l0, ap, l1, l2, l3)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto e
	}
	e = aU
	goto a
k:
	aC = *I(p.Add(a, v(u(l0))+4))
	d = aC + 20
	l = r + 12
	g = -1
	if l1 < 0 {
		f = g
		goto b
	}
	o = c & 268435455
	switch i(u(c)>>28) + -2 {
	case 0:
		goto q
	default:
		f = g
	case 2:
		goto r
	case 3:
		goto s
	}
b:
	K = f
g:
	aL = Fn60459(m, l0, K, l1, l2, l3)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto e
	}
	e = aL
	goto a
i:
	at = *I(p.Add(a, v(u(l0))+4))
	t = at + 20
	if c&-268435456 != 1610612736 {
		goto t
	}
	z = c & 268435455
	O = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4)))
	if O <= z {
		goto u
	}
	au = *I(p.Add(a, v(u(t))+24))
	b = au + z<<1
v:
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	if h&64512 == 56320 {
		goto w
	}
	if h == 0 {
		Q = b
		goto x
	}
	P = b
y:
	A = P + 2
	aw = i(*H(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 2))))
	if aw != 0 {
		P = A
		goto y
	}
	Q = A
x:
	j = b
	k = (Q - b) >> 1
d:
	if l2 == 0 {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = k
z:
	e = j
	goto a
t:
	R = 0
	if 268435455 < u(c) {
		j = R
		k = R
		goto d
	}
	if c != 0 {
		goto A
	}
	B = 11533088
B:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	j = B + 4
	k = aB
	goto d
u:
	av = *I(p.Add(a, v(u(t))+8))
	b = av + (z-O)<<1
	goto v
w:
	if !(57326 < u(h)) {
		j = b + 2
		k = h & 1023
		goto d
	}
	if !(57342 < u(h)) {
		ax = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 2))))
		j = b + 4
		k = h<<16 | ax + 537985024
		goto d
	}
	ay = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 2))))
	az = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 2))))
	j = b + 6
	k = ay<<16 | az
	goto d
A:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	B = aA + c<<2
	goto B
r:
	if o == 0 {
		f = g
		goto b
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	ag = af + o<<2
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if ah <= l1 {
		f = g
		goto b
	}
	ai = ag + 4
	if l == 0 {
		goto C
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(ai+l1<<2)), 0, 4)))
	if J < 0 {
		goto D
	}
	aj = af + J
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = aj
C:
	ak = 2
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(ai+ah<<(uint(ak)%32)+l1<<(uint(ak)%32))), 0, 4)))
	f = aK
	goto b
s:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	X = aF + o<<1
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 2))))
	if u(Y) <= u(l1) {
		f = g
		goto b
	}
	Z = X + 2
	if l == 0 {
		goto F
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(Z+l1<<1)), 0, 2))))
	if aa <= F {
		goto G
	}
	aG = *I(p.Add(a, v(u(d))+4))
	ab = aG + F
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = ab
F:
	ac = 1
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(Z+l1<<(uint(ac)%32)+Y<<(uint(ac)%32))), 0, 2))))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if G < ad {
		ae = G
		goto I
	}
	aI = *I(p.Add(a, v(u(d))+28))
	ae = G - ad + aI
I:
	K = ae | 1610612736
	goto g
q:
	if o == 0 {
		f = g
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	T = S + o<<2
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 2))))
	if u(C) <= u(l1) {
		f = g
		goto b
	}
	U = T + 2
	D = 1
	if l == 0 {
		goto J
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(U+l1<<1)), 0, 2))))
	if V <= E {
		goto K
	}
	W = S + E
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = W
J:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(U+C<<(uint(D)%32)+(C^-1)&D<<(uint(D)%32)+l1<<2)), 0, 4)))
	K = aE
	goto g
K:
	aD = *I(p.Add(a, v(u(d))+12))
	W = aD + E - V
	goto L
G:
	aH = *I(p.Add(a, v(u(d))+12))
	ab = aH + F - aa
	goto H
D:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	aj = aJ + J&2147483647
	goto E
e:
	return 0
o:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	am = aR + L<<1
	aS = i(*H(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 2))))
	if u(aS) <= u(l1) {
		n = q
		goto c
	}
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(am+l1<<1)), 2, 2))))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 4)))
	if N < an {
		ao = N
		goto M
	}
	aT = *I(p.Add(a, v(u(w))+28))
	ao = N - an + aT
M:
	n = ao | 1610612736
	goto c
n:
	if L == 0 {
		n = q
		goto c
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	al = aO + L<<2
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if aP <= l1 {
		n = q
		goto c
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(al+l1<<2)), 4, 4)))
	ap = aQ
	goto p
}
func Fn60963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var W, c, t, X, Y, w, x, Z, y, aa, ab, l, z, ac, ad, ae i
	var af, d, A, h, C, D, ag, ah, ai, f, E, F, aj, ak, G, K i
	var al, am, an, ao, ap, n, aq, ar, o, L, as, at, au, av, aw, e i
	var N, k, O, P, ax, ay, az, g, Q, R, aA, aB, S, T, aC, aD i
	var aE, aF, aG, q, aH, aI, r, U i
	var V, s j
	W = m.G0
	c = W - 32
	m.G0 = c
	t = c + 16
	V = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = V
	*I(p.Add(a, u(t))) = l3
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = V
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 412, 4)))
	w = l2 * 68
	x = Y + w
	Z = i(*H(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 2))))
	*I(p.Add(a, v(u(c))+4)) = Z
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	*I(p.Add(a, v(u(c))+12)) = y
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if ab != 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4))) = 25217
	l = 0
	*I(p.Add(a, v(u(l0))+288)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4))) = aa
	*I(p.Add(a, v(u(l0))+12)) = -2147483648
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 8))) = s
	*J(p.Add(a, v(u(l0))+4)) = s
	*B(p.Add(a, v(u(l0))+340)) = b(l)
	*J(p.Add(a, v(u(l0))+280)) = 20
	*J(p.Add(a, v(u(l0))+272)) = s
	*I(p.Add(a, v(u(l0))+332)) = l
	*J(p.Add(a, v(u(l0))+312)) = 35184372097024
	z = 18399584
	*I(p.Add(a, v(u(l0))+308)) = z
	*I(p.Add(a, v(u(l0))+304)) = z
	*I(p.Add(a, v(u(l0))+300)) = l
	*J(p.Add(a, v(u(l0))+320)) = s
	*I(p.Add(a, u(l0))) = l0 + 4
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+328)), 0, 1))) = b(l)
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 18399624, 4)))
	*I(p.Add(a, v(u(l0))+336)) = ac
k:
	ad = *I(p.Add(a, u(l1)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 412, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+w)), 40, 4)))
	d = c + 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if A != 0 {
		goto l
	}
	o = 0
a:
	if o == 0 {
		goto e
	}
m:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if L == 0 {
		goto f
	}
	as = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4))) = 25230
	*I(p.Add(a, u(l4))) = 25231
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4))) = 0
	*I(p.Add(a, v(u(l4))+24)) = as
	*I(p.Add(a, v(u(l4))+20)) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = l0
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4)))
	*I(p.Add(a, v(u(l4))+16)) = at
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l5
	*I(p.Add(a, v(u(l4))+12)) = c + 24
	au = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	av = m.T0[au].(func(*base.Module, i) i)(m, l4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto n
	}
	if av == 0 {
		goto f
	}
	U = 1
o:
	m.G0 = c + 32
	return U
e:
	U = 0
	goto o
l:
	*I(p.Add(a, u(d))) = A + -1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if h == 0 {
		goto g
	}
	*I(p.Add(a, v(u(d))+8)) = h + -28
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+-7)), 0, 1))))
	if D == 0 {
		goto h
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(h+-20)), 0, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+ag)), 0, 1))))
	if ah&D == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = 0
	o = 1
	goto a
g:
	o = 1
	goto a
h:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(h+-24)), 0, 4)))
	f = C + ai
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = f
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(h+-14)), 0, 2))))
	if E&8 == 0 {
		goto p
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+-6)), 0, 1))))
	if F != 1 {
		goto q
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	G = aj
r:
	*I(p.Add(a, v(u(d))+4)) = G
	*I(p.Add(a, v(u(d))+16)) = f + F
	o = 1
	goto a
p:
	if E&32 == 0 {
		goto s
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+-6)), 0, 1))))
	switch K + -1 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	default:
		n = 0
	}
b:
	*I(p.Add(a, v(u(d))+4)) = n
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(f+K)), 0, 4)))
	*I(p.Add(a, v(u(d))+16)) = aq
	o = 1
	goto a
q:
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	G = ak
	goto r
s:
	ar = i(*H(p.Add(a, base.MemoryEA(m, v(u(h+-12)), 0, 2))))
	*I(p.Add(a, v(u(d))+4)) = ar
	goto g
w:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = ap
	goto b
v:
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	n = an | ao<<16
	goto b
u:
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	n = am
	goto b
t:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	n = al
	goto b
f:
	e = c + 4
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if N != 0 {
		goto x
	}
	r = 0
c:
	if r != 0 {
		goto m
	}
	goto e
n:
	return 0
x:
	*I(p.Add(a, u(e))) = N + -1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if k == 0 {
		goto i
	}
	*I(p.Add(a, v(u(e))+8)) = k + -28
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+-7)), 0, 1))))
	if P == 0 {
		goto j
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(k+-20)), 0, 4)))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+ax)), 0, 1))))
	if ay&P == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 0
	r = 1
	goto c
i:
	r = 1
	goto c
j:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(k+-24)), 0, 4)))
	g = O + az
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = g
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+-14)), 0, 2))))
	if Q&8 == 0 {
		goto y
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+-6)), 0, 1))))
	if R != 1 {
		goto z
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	S = aA
A:
	*I(p.Add(a, v(u(e))+4)) = S
	*I(p.Add(a, v(u(e))+16)) = g + R
	r = 1
	goto c
y:
	if Q&32 == 0 {
		goto B
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+-6)), 0, 1))))
	switch T + -1 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	default:
		q = 0
	}
d:
	*I(p.Add(a, v(u(e))+4)) = q
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(g+T)), 0, 4)))
	*I(p.Add(a, v(u(e))+16)) = aH
	r = 1
	goto c
z:
	aB = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	S = aB
	goto A
B:
	aI = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+-12)), 0, 2))))
	*I(p.Add(a, v(u(e))+4)) = aI
	goto i
F:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	q = aG
	goto d
E:
	aE = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	q = aE | aF<<16
	goto d
D:
	aD = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	q = aD
	goto d
C:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	q = aC
	goto d
}
func Fn61398(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, t, d, g, w, h, j, c, k, e, f, l, x i
	var y, z, n, A, o i
	q = m.G0
	b = q - 144
	m.G0 = b
	r = Fn61399(m, 14892468, l0, b+16, b+12)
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
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 0
	h = g + -1
	if 1 < u(h) {
		d = d + 20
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
	c = l1
	k = l2 + 1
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
	x = Fn61942(m, b+16, l, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = x
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = n
	o = k + -1
	if 1 < o {
		c = c + 20
		k = o
		goto f
	}
	goto b
a:
	return
g:
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(b))) = l0
	Fn61771(m, 1861412, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	goto i
}
func Fn61401(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, t, d, g, w, h, j, c, k, e, f, l, x i
	var y, z, n, A, o i
	q = m.G0
	b = q - 144
	m.G0 = b
	r = Fn61399(m, 14892500, l0, b+16, b+12)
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
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 0
	h = g + -1
	if 1 < u(h) {
		d = d + 20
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
	c = l1
	k = l2 + 1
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
	x = Fn61944(m, b+16, l, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = x
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = n
	o = k + -1
	if 1 < o {
		c = c + 20
		k = o
		goto f
	}
	goto b
a:
	return
g:
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(b))) = l0
	Fn61771(m, 1861412, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	goto i
}
func Fn61402(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, t, d, g, w, h, j, c, k, e, f, l, x i
	var y, z, n, A, o i
	q = m.G0
	b = q - 144
	m.G0 = b
	r = Fn61399(m, 14892548, l0, b+16, b+12)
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
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 0
	h = g + -1
	if 1 < u(h) {
		d = d + 24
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
	c = l1
	k = l2 + 1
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
	x = Fn61945(m, b+16, l, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = x
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = n
	o = k + -1
	if 1 < o {
		c = c + 24
		k = o
		goto f
	}
	goto b
a:
	return
g:
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(b))) = l0
	Fn61771(m, 1861412, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	goto i
}
func Fn61404(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, t, d, g, w, h, j, c, k, e, f, l, x i
	var y, z, n, A, o i
	q = m.G0
	b = q - 144
	m.G0 = b
	r = Fn61399(m, 14892508, l0, b+16, b+12)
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
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 0
	h = g + -1
	if 1 < u(h) {
		d = d + 20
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
	c = l1
	k = l2 + 1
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
	x = Fn61946(m, b+16, l, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = x
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = n
	o = k + -1
	if 1 < o {
		c = c + 20
		k = o
		goto f
	}
	goto b
a:
	return
g:
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(b))) = l0
	Fn61771(m, 1861412, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	goto i
}
func Fn61405(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, w, c, j, x, k, d, e, l, f, g, h, n i
	var y, z, A, o, q i
	r = m.G0
	b = r - 144
	m.G0 = b
	s = Fn61399(m, 14892556, l0, b+16, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691457, 1))))
	if w&1 != 0 {
		goto d
	}
c:
	if l2 < 1 {
		goto b
	}
	c = l1
	j = l2 + 1
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 0
	k = j + -1
	if 1 < u(k) {
		c = c + 4
		j = k
		goto e
	}
b:
	m.G0 = b + 144
	return
d:
	if l2 < 1 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	e = l1
	l = l2 + 1
f:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	h = Fn9478(m, g)
	a = m.M
	n = h + d
	if 128 < u(n) {
		goto g
	}
	if h == 0 {
		goto h
	}
	base.MemoryCopy(m, b+16+d, g, h)
h:
	y = Fn61947(m, b+16, d, n, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = y
i:
	*I(p.Add(a, u(f))) = o
	q = l + -1
	if 1 < q {
		e = e + 4
		l = q
		goto f
	}
	goto b
a:
	return
g:
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(b))) = l0
	Fn61771(m, 1861368, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 0
	goto i
}
func Fn61407(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, t, d, g, w, h, j, c, k, e, f, l, x i
	var y, z, n, A, o i
	q = m.G0
	b = q - 144
	m.G0 = b
	r = Fn61399(m, 14892524, l0, b+16, b+12)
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
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 0
	h = g + -1
	if 1 < u(h) {
		d = d + 20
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
	c = l1
	k = l2 + 1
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
	x = Fn61949(m, b+16, l, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = x
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = n
	o = k + -1
	if 1 < o {
		c = c + 20
		k = o
		goto f
	}
	goto b
a:
	return
g:
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(b))) = l0
	Fn61771(m, 1861412, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	goto i
}
func Fn61539(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, q, r, g, s, t, w, h, c, e, x, y, k, z, l, n i
	var d, A, C, D, E, f, F i
	var G, H, K, L j
	_, _ = s, x
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if o&8 == 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	r = *I(p.Add(a, v(u(l1))+4))
	g = l1 + 8
	s = Fn2624(m, q, r, g, 0, 9491072, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4))) = l1
	w = *I(p.Add(a, v(u(l0))+8))
	h = 14
	if w&h != h {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+56))
	e = *I(p.Add(a, v(u(l0))+20))
	x = 2200
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(2200), 4)))))
	k = y & -4
	z = k | 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(2200), 4))), u(z))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 932, 4)))
	n = *I(p.Add(a, v(u(l1))+4))
	if u(l) < u(n) {
		goto c
	}
	d = n
d:
	if d == 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+888)) = d
	A = i(*B(p.Add(a, u(l1))))
	*B(p.Add(a, v(u(c))+884)) = b(A)
	C = *I(p.Add(a, v(u(l1))+40))
	*I(p.Add(a, v(u(c))+924)) = C
	if d == 0 {
		goto f
	}
	D = *I(p.Add(a, v(u(c))+928))
	E = *I(p.Add(a, v(u(l1))+44))
	base.MemoryCopy(m, D, E, d)
f:
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+916)), 0, 8))) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+908)), 0, 8))) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+900)), 0, 8))) = K
	L = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, v(u(c))+892)) = L
g:
	F = k + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(2200), 4))), u(F))
a:
	return
b:
	return
e:
	f = 0
	*I(p.Add(a, v(u(c))+924)) = f
	*I(p.Add(a, v(u(c))+888)) = f
	*B(p.Add(a, v(u(c))+884)) = b(f)
	goto g
c:
	d = l
	goto d
}
func Fn61549(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, t, d, g, w, h, j, c, k, e, f, l, x i
	var y, z, n, A, o i
	q = m.G0
	b = q - 144
	m.G0 = b
	r = Fn61399(m, 14892588, l0, b+16, b+12)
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
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 0
	h = g + -1
	if 1 < u(h) {
		d = d + 20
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
	c = l1
	k = l2 + 1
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
	x = Fn61950(m, b+16, l, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = x
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = n
	o = k + -1
	if 1 < o {
		c = c + 20
		k = o
		goto f
	}
	goto b
a:
	return
g:
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(b))) = l0
	Fn61771(m, 1861412, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	goto i
}
func Fn61712(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, l, n, o, q, c, A, r, s, B, C, D, t, f, w, E i
	var F, d, x, G, g, h, y, z i
	var e j
	_, _ = A, E
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if b != 0 {
		goto b
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18689416, 4))) = l
	*I(p.Add(a, k[34])) = l
a:
	g = 14892676
	h = 0
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if y == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y<<2)), 18667152, 4))) = h
d:
	z = h + 1
	if z != 6193 {
		g = g + 24
		h = z
		goto c
	}
	return 0
b:
	n = 1779
	if u(b) < u(n) {
		goto e
	}
	o = n
f:
	*I(p.Add(a, base.MemoryEA(m, 0, 18689416, 4))) = o
	q = 5566
	if u(b) < u(q) {
		goto g
	}
	c = q
h:
	*I(p.Add(a, k[34])) = c
	A = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18699968, 4))) = c
	r = 32
	s = Fn61769(m, 18650752, c, r, r)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18699972, 4))) = s
	if s == 0 {
		goto a
	}
	C = 0
	D = *I(p.Add(a, k[35]))
	if D == C {
		goto a
	}
	t = 0
	f = t
	w = t
j:
	E = 0
	F = *I(p.Add(a, k[36]))
	d = F + f
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = e
	x = w + 1
	G = *I(p.Add(a, k[35]))
	if u(x) < u(G) {
		f = f + 32
		w = x
		goto j
	}
	goto a
e:
	o = b
	goto f
g:
	c = b
	goto h
i:
	return 0
}
func Fn61892(m *base.Module) {
	var d u
	a := m.M
	var j, e, E, s, F, G, t, c, f, l, H, g, J, w, K, L i
	var N, x, h, n, y, z, O, P, o, Q, A, R, S, T, V, W i
	var X, q, r, Y, Z, aa, C, D i
	_, _ = E, J
	j = 0
e:
	d++
	if d&2047 == 0 {
		base.SpinRelax()
	}
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j<<2, i(18565232), 4)))))
	if e == 0 {
		goto b
	}
	E = 68
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	t = F + G*9216
	if u(t) <= u(s) {
		goto b
	}
	c = s
f:
	d++
	if d&2047 == 0 {
		base.SpinRelax()
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	l = 0
g:
	d++
	if d&8191 == 0 {
		base.SpinRelax()
	}
	H = 0
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18576192+l, i(0), 4)))))
	if g == H {
		goto a
	}
	J = 68
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(72), 4)))))
	if u(f) < u(w) {
		goto a
	}
	if u(K+L*704) <= u(f) {
		goto a
	}
	N = base.I32_rem_u_s(f-w, i(704))
	if N == 0 {
		h = f
		goto h
	}
a:
	x = l + 4
	if x != 16384 {
		l = x
		goto g
	}
	h = 0
h:
	if h == 0 {
		goto i
	}
	n = 0
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 1))))
	if y != 1 {
		o = n
		goto c
	}
	z = 0
	O = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691392, 1))))
	if O&1 == z {
		o = z
		goto c
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700036, 1))))
	o = P
c:
	Q = o & 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(Q)
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 5, 1))))
	R = 0
	S = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700037, 1))))
	T = A & S
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2)), 0, 1))) = b(T)
	if y == R {
		q = n
		goto d
	}
	V = 0
	W = i(*B(p.Add(a, k[37])))
	if W&1 == V {
		q = n
		goto d
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700228, 1))))
	q = X
d:
	r = 1
	Y = q & r
	*B(p.Add(a, base.MemoryEA(m, v(u(c+r)), 0, 1))) = b(Y)
	Z = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700229, 1))))
	aa = A & Z & r
	*B(p.Add(a, base.MemoryEA(m, v(u(c+3)), 0, 1))) = b(aa)
j:
	C = c + 9216
	if u(C) < u(t) {
		c = C
		goto f
	}
b:
	D = j + 1
	if D != 1024 {
		j = D
		goto e
	}
	return
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 0
	goto j
}
func Fn62603(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, o, q, c, d, g, r, s, h, t, j, w, l, x, y, z i
	var e, A, n, B, f, C, D, E, F i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 4)))
	*I(p.Add(a, v(u(l0))+424)) = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 436, 4)))
	*I(p.Add(a, v(u(l0))+428)) = o
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18540964), 4)))))
	if u(q) <= u(b) {
		goto a
	}
	c = b
c:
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
	j = *I(p.Add(a, v(u(l0))+428))
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18689416, 4)))
	if u(w) <= u(j) {
		goto b
	}
	l = j
d:
	x = Fn62604(m, l0, h, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	if x == 0 {
		goto f
	}
	z = *I(p.Add(a, v(u(l0))+428))
	e = z + 1
	*I(p.Add(a, v(u(l0))+428)) = e
	A = *I(p.Add(a, k[38]))
	if u(e) < u(A) {
		l = e
		goto d
	}
b:
	n = 0
	*I(p.Add(a, v(u(l0))+428)) = n
	B = *I(p.Add(a, v(u(l0))+424))
	f = B + 1
	*I(p.Add(a, v(u(l0))+424)) = f
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(18540964), 4)))))
	if !(u(C) <= u(f)) {
		c = f
		goto c
	}
a:
	*I(p.Add(a, v(u(l0))+428)) = 0
	F = *I(p.Add(a, v(u(l0))+424))
	*I(p.Add(a, v(u(l0))+424)) = F + 1
	return 137
f:
	D = *I(p.Add(a, v(u(l0))+424))
	*I(p.Add(a, v(u(l0))+432)) = D
	E = *I(p.Add(a, v(u(l0))+428))
	*I(p.Add(a, v(u(l0))+436)) = E + 1
	return 0
e:
	return 0
}
func Fn62621(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, o, q, c, d, g, r, s, h, t, j, w, l, x, y, z i
	var e, A, n, B, f, C, D, E, F i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	*I(p.Add(a, v(u(l0))+328)) = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	*I(p.Add(a, v(u(l0))+332)) = o
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542348), 4)))))
	if u(q) <= u(b) {
		goto a
	}
	c = b
c:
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
	j = *I(p.Add(a, v(u(l0))+332))
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18689416, 4)))
	if u(w) <= u(j) {
		goto b
	}
	l = j
d:
	x = Fn62622(m, l0, h, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	if x == 0 {
		goto f
	}
	z = *I(p.Add(a, v(u(l0))+332))
	e = z + 1
	*I(p.Add(a, v(u(l0))+332)) = e
	A = *I(p.Add(a, k[38]))
	if u(e) < u(A) {
		l = e
		goto d
	}
b:
	n = 0
	*I(p.Add(a, v(u(l0))+332)) = n
	B = *I(p.Add(a, v(u(l0))+328))
	f = B + 1
	*I(p.Add(a, v(u(l0))+328)) = f
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(18542348), 4)))))
	if !(u(C) <= u(f)) {
		c = f
		goto c
	}
a:
	*I(p.Add(a, v(u(l0))+332)) = 0
	F = *I(p.Add(a, v(u(l0))+328))
	*I(p.Add(a, v(u(l0))+328)) = F + 1
	return 137
f:
	D = *I(p.Add(a, v(u(l0))+328))
	*I(p.Add(a, v(u(l0))+336)) = D
	E = *I(p.Add(a, v(u(l0))+332))
	*I(p.Add(a, v(u(l0))+340)) = E + 1
	return 0
e:
	return 0
}
func Fn62653(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, o, q, c, d, g, r, s, h, t, j, w, l, x, y, z i
	var e, A, n, B, f, C, D, E, F i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	*I(p.Add(a, v(u(l0))+168)) = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	*I(p.Add(a, v(u(l0))+172)) = o
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541656), 4)))))
	if u(q) <= u(b) {
		goto a
	}
	c = b
c:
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
	j = *I(p.Add(a, v(u(l0))+172))
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18689416, 4)))
	if u(w) <= u(j) {
		goto b
	}
	l = j
d:
	x = Fn62654(m, l0, h, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	if x == 0 {
		goto f
	}
	z = *I(p.Add(a, v(u(l0))+172))
	e = z + 1
	*I(p.Add(a, v(u(l0))+172)) = e
	A = *I(p.Add(a, k[38]))
	if u(e) < u(A) {
		l = e
		goto d
	}
b:
	n = 0
	*I(p.Add(a, v(u(l0))+172)) = n
	B = *I(p.Add(a, v(u(l0))+168))
	f = B + 1
	*I(p.Add(a, v(u(l0))+168)) = f
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(18541656), 4)))))
	if !(u(C) <= u(f)) {
		c = f
		goto c
	}
a:
	*I(p.Add(a, v(u(l0))+172)) = 0
	F = *I(p.Add(a, v(u(l0))+168))
	*I(p.Add(a, v(u(l0))+168)) = F + 1
	return 137
f:
	D = *I(p.Add(a, v(u(l0))+168))
	*I(p.Add(a, v(u(l0))+176)) = D
	E = *I(p.Add(a, v(u(l0))+172))
	*I(p.Add(a, v(u(l0))+180)) = E + 1
	return 0
e:
	return 0
}
func Fn63775(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, c, A, g, h, s, t, k, l, C, w, n, o, x, D, E i
	var e, q, d, y i
	var f, r j
	z = m.G0
	c = z - 1616
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if A == 0 {
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8))) = f
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1360, 8))) = f
	*I(p.Add(a, v(u(c))+1356)) = g
	h = 1
	*B(p.Add(a, v(u(c))+296)) = b(h)
	*J(p.Add(a, v(u(c))+288)) = f
	*B(p.Add(a, v(u(c))+280)) = b(h)
	*B(p.Add(a, v(u(c))+44)) = b(h)
	*J(p.Add(a, v(u(c))+304)) = f
	base.MemoryFill(m, c+1460, i(0), i(36))
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1612)), 0, 4))) = s
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1604)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1596)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1588, 8))) = r
	t = l1 + 1516
	k = Fn9478(m, t)
	a = m.M
	*I(p.Add(a, v(u(c))+240)) = k
	l = c + 45
	if k == s {
		goto d
	}
	base.MemoryCopy(m, l, t, k)
d:
	C = *I(p.Add(a, v(u(c))+240))
	w = l0 + 49
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 4)))
	o = i(*B(p.Add(a, v(u(l0))+48)))
	x = *I(p.Add(a, v(u(l0))+44))
	if x != 0 {
		goto e
	}
	if o != 0 {
		q = 0 & o
		goto b
	}
	if n == C {
		goto f
	}
	d = 0
a:
	if d == 0 {
		y = g
		goto g
	}
c:
	y = 1
g:
	m.G0 = c + 1616
	return y
b:
	d = q
	goto a
e:
	if o == 0 {
		goto h
	}
	e = 1
i:
	switch x + -1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	default:
		q = 0
		goto b
	}
f:
	D = Fn9479(m, l, w, n)
	a = m.M
	d = base.B2i32(D == 0)
	goto a
h:
	E = Fn9479(m, l, w, n)
	a = m.M
	e = E
	goto i
l:
	q = base.B2i32(0 < e)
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
func Fn63892(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, b, j, c, k, l, d, q, r, n, o i
	e = l0 + 20
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	g = l0 + 280
	h = l1 + 4
	if g == h {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
		if 95 < u(b+-1) {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 4))) = 0
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 4))) = b
			if b == 0 {
			} else {
				base.MemoryCopy(m, g, h, b)
			}
		}
	}
	j = l1 + 104
	if e == j {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 360, 4)))
		if 254 < u(c+-1) {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4))) = 0
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4))) = c
			if c == 0 {
			} else {
				base.MemoryCopy(m, e, j, c)
			}
		}
	}
	k = l0 + 380
	l = l1 + 364
	if k == l {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 460, 4)))
		if 95 < u(d+-1) {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 476, 4))) = 0
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 476, 4))) = d
			if d == 0 {
			} else {
				base.MemoryCopy(m, k, l, d)
			}
		}
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 484, 4))) = l1 + 465
	*I(p.Add(a, v(u(l0))+480)) = l1 + 464
	if f&3 != 2 {
		o = 134
	} else {
		q = 0
		r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
		if f == r {
			n = q
		} else {
			n = 134
		}
		o = n
	}
	return o
}
func Fn64127(m *base.Module, l0 int32, l1 int32) int32 {
	var F u
	a := m.M
	var q, e, h, c, G, l, H, K, L, r, N, s, t, w, O, P i
	var x, Q, y, z, R, f, n, S, g, T, A, V, W, X, C, o i
	var D, Y, E, d i
	var Z, aa j
	_ = T
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4)))))
	e = 134
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18699164, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if u(c) < u(h) {
		d = e
		goto a
	}
	G = *I(p.Add(a, k[39]))
	if u(h+G<<8) <= u(c) {
		d = e
		goto a
	}
	if c == 0 {
		d = e
		goto a
	}
	if (c-h)&255 != 0 {
		d = e
		goto a
	}
	l = c + 24
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	if H != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l
c:
	z = 128
e:
	Z = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = Z
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l+z)), 0, 4)))
	*I(p.Add(a, v(u(l0))+28)) = R
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	n = 0
f:
	F++
	if F&8191 == 0 {
		base.SpinRelax()
	}
	S = 0
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18574988+n, i(0), 4)))))
	if g == S {
		goto b
	}
	T = 68
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(72), 4)))))
	if u(f) < u(A) {
		goto b
	}
	if u(V+W*3904) <= u(f) {
		goto b
	}
	X = base.I32_rem_u_s(f-A, i(3904))
	if X == 0 {
		o = f
		goto g
	}
b:
	C = n + 4
	if C != 1024 {
		n = C
		goto f
	}
	o = 0
g:
	if o != 0 {
		goto h
	}
	D = 0
i:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))) = b(D)
	if q&3 != 2 {
		d = e
		goto a
	}
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4)))))
	if q == Y {
		goto j
	}
	E = 134
k:
	d = E
a:
	return d
d:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	L = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(L+384)), 0, 4)))
	if r != 0 {
		goto l
	}
	s = 0
m:
	t = *I(p.Add(a, v(u(c))+156))
	if u(s+-1) < u(K) {
		goto n
	}
	w = l
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = w
	if t == 0 {
		goto c
	}
	O = *I(p.Add(a, v(u(c))+164))
	P = m.G1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(P+384)), 0, 4)))
	if x != 0 {
		goto p
	}
	y = 0
q:
	if u(y+-1) < u(O) {
		z = 136
		goto e
	}
	goto c
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1968, 4)))
	s = N
	goto m
n:
	w = t
	goto o
p:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 1968, 4)))
	y = Q
	goto q
h:
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 504, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = aa
	D = 1
	goto i
j:
	E = 0
	goto k
}
func Fn64143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, c, d, q, r, s, e, t, h, w, x, y, z, A, C i
	var D, E, F, G, K, L, N, O, P, k, l, n, Q, R, S, T i
	var V, W, X, Y, Z, aa, ab, ac, o i
	var ad, ae, af j
	_, _, _, _ = A, F, O, ab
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
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	h = q
f:
	switch h & 65535 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	default:
	}
a:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if o != 0 {
		c = o
		d = d + 4
		goto d
	}
c:
	return 0
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(u(e)>>3))), 0, 1))))
	if i(u(t)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	h = e
	goto f
j:
	af = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))))
	Z = *I(p.Add(a, u(c)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 32, 4)))
	ab = m.T0[aa].(func(*base.Module, i, j, i) i)(m, c, af, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto a
i:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if K != 1 {
		goto k
	}
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	L = *I(p.Add(a, u(c)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	O = m.T0[N].(func(*base.Module, i, j, i) i)(m, c, ae, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto a
h:
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	D = *I(p.Add(a, u(c)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 32, 4)))
	F = m.T0[E].(func(*base.Module, i, j, i) i)(m, c, ad, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i, i) i)(m, c, w, x, 16044356)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto a
	}
b:
	return 0
k:
	k = 0
	l = *I(p.Add(a, v(u(c))+12))
	if l == k {
		goto l
	}
	n = l + k
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	S = Q | R
	*B(p.Add(a, u(n))) = b(S)
m:
	goto a
l:
	T = i(*B(p.Add(a, v(u(c))+16)))
	if T != 1 {
		goto n
	}
	V = 1
	*B(p.Add(a, v(u(c))+17)) = b(V)
	W = m.G1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+384)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = Y
n:
	goto m
}
func Fn64362(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, d, b, G, H, K, L, N, O, P, Q, R, T, U, V, W i
	var e, f, s, t, k, X, l, Y, Z, n, w, h, g, x, y, o i
	var z, aa, q, A, ab, r, C, D, c, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, E, ar, as, at, au, av, aw, ax i
	var ay, az i
	var aA, aB j
	F = m.G0
	d = F - 80
	m.G0 = d
	b = Fn45321(m, d+24, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn45364(m, d+8, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))))
	e = l0 + 948
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if f == s {
		l = f
		goto d
	}
	t = s
e:
	k = t + -56
	Fn45325(m, k)
	a = m.M
	if k != f {
		t = k
		goto e
	}
	X = *I(p.Add(a, u(e)))
	l = X
d:
	*I(p.Add(a, v(u(e))+4)) = f
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, l, Y-l)
	a = m.M
	*I(p.Add(a, v(u(e))+8)) = 0
	*J(p.Add(a, u(e))) = 0
c:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 948, 4))) = Z
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 952, 8))) = aB
	n = 0
	*I(p.Add(a, v(u(d))+20)) = n
	*J(p.Add(a, v(u(d))+12)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4))) = d + 12
	w = d + 76
	h = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if g == n {
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if g == x {
		q = g
		A = h
		goto g
	}
	y = x
h:
	o = y + -56
	Fn45325(m, o)
	a = m.M
	if o != g {
		y = o
		goto h
	}
	z = *I(p.Add(a, u(w)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	q = aa
	A = z
g:
	*I(p.Add(a, v(u(h))+4)) = g
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	Fn9018(m, q, ab-q)
	a = m.M
f:
	if W != 1 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18744664, 8))) = 0
	r = *I(p.Add(a, v(u(l0))+948))
	C = *I(p.Add(a, v(u(l0))+952))
	if r == C {
		goto j
	}
	D = C
k:
	c = D + -56
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < ac {
		goto l
	}
	ad = *I(p.Add(a, v(u(c))+44))
	ae = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
l:
	af = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < af {
		goto m
	}
	ag = *I(p.Add(a, v(u(c))+28))
	ah = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, ag, ah&2147483647)
	a = m.M
m:
	ai = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < ai {
		goto n
	}
	aj = *I(p.Add(a, v(u(c))+12))
	ak = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
n:
	al = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < al {
		goto o
	}
	am = *I(p.Add(a, u(c)))
	an = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, am, an&2147483647)
	a = m.M
o:
	if c != r {
		D = c
		goto k
	}
j:
	*I(p.Add(a, v(u(l0))+952)) = r
	E = 122
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11015732
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if -1 < ar {
		goto q
	}
	as = *I(p.Add(a, v(u(b))+36))
	at = *I(p.Add(a, v(u(b))+44))
	Fn9018(m, as, at&2147483647)
	a = m.M
q:
	au = i(*S(p.Add(a, v(u(b))+31)))
	if -1 < au {
		goto r
	}
	av = *I(p.Add(a, v(u(b))+20))
	aw = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, av, aw&2147483647)
	a = m.M
r:
	ax = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < ax {
		goto s
	}
	ay = *I(p.Add(a, v(u(b))+8))
	az = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, ay, az&2147483647)
	a = m.M
s:
	m.G0 = d + 80
	return E
b:
	K = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11015732
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if -1 < L {
		goto t
	}
	N = *I(p.Add(a, v(u(b))+36))
	O = *I(p.Add(a, v(u(b))+44))
	Fn9018(m, N, O&2147483647)
	a = m.M
t:
	P = i(*S(p.Add(a, v(u(b))+31)))
	if -1 < P {
		goto u
	}
	Q = *I(p.Add(a, v(u(b))+20))
	R = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, Q, R&2147483647)
	a = m.M
u:
	T = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < T {
		goto v
	}
	U = *I(p.Add(a, v(u(b))+8))
	V = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, U, V&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
a:
	return 0
i:
	ao = *I(p.Add(a, v(u(l0))+952))
	ap = *I(p.Add(a, v(u(l0))+948))
	aq = base.I32_div_s(ao-ap, i(56))
	*J(p.Add(a, base.MemoryEA(m, 0, 18744664, 8))) = base.I64_extend_i32_u(aq)
	E = n
	goto p
}
func Fn64378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, n, o, q, f, d, c, r, s, t, e, w, g, x, y i
	var z, A, C, D, E, F, G, J, K, h, j i
	_, _, _, _ = y, C, F, J
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(k)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 776, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 788, 4)))
	o = *I(p.Add(a, v(u(l0))+784))
	q = base.I32_div_s(n-o, i(72))
	if u(q) <= u(l) {
		j = 137
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if f == 0 {
		goto d
	}
	d = l3 + 4
	c = f
e:
	if l4 == 0 {
		goto f
	}
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	g = r
g:
	switch g & 65535 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
	}
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h != 0 {
		d = d + 4
		c = h
		goto e
	}
d:
	j = 0
c:
	return j
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(u(e)>>3))), 0, 1))))
	if i(u(w)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	g = e
	goto g
k:
	J = Fn11014(m, c, l0+744)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
j:
	E = *I(p.Add(a, v(u(l0))+736))
	F = Fn10906(m, c, l0+480, E, 16044356)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
i:
	A = *I(p.Add(a, v(u(l0))+476))
	C = Fn10906(m, c, l0+220, A, 16044356)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
h:
	x = *I(p.Add(a, v(u(l0))+216))
	y = Fn10906(m, c, l0+24, x, 16044356)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto a
	}
b:
	return 0
}
func Fn64515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, g, n, o, q, h, k, r, s, t, w, x, c, d, l i
	var y, e, z, A, B, C, D i
	var E, F j
	_, _, _, _ = n, o, q, z
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if b != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*I(p.Add(a, v(u(l0))+8)) = f
	*J(p.Add(a, u(l0))) = 0
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = E
	c = l3 + 12
	d = l3 + 8
a:
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l
	y = *I(p.Add(a, u(l3)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = y
	e = *I(p.Add(a, v(u(l3))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = e
	if e == l {
		goto c
	}
	z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(1))))
c:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = A
	*I(p.Add(a, v(u(l0))+44)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = 1065353216
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, v(u(l0))+36)) = B
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, v(u(l0))+40)) = C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = D
	return l0
b:
	g = 1
	n = 4
	o = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(g)))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	q = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(g)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = F
	*I(p.Add(a, v(u(l0))+12)) = b
	*I(p.Add(a, v(u(l0))+8)) = f
	*J(p.Add(a, u(l0))) = 0
	h = l3 + 12
	k = l3 + 8
	r = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(-1))))
	if r != 0 {
		c = h
		d = k
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	m.T0[t].(func(*base.Module, i))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	Fn7929(m, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		c = h
		d = k
		goto a
	}
d:
	return 0
}
func Fn64770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var r, c, g, h, j, k, l, s, d, t, w, n, x, y, z, A i
	var e, C, D, o, f, E, F, q i
	r = m.G0
	c = r - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if u(g) <= u(h) {
		q = 1815
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 12, 4)))
	l = k + (g - h)
	Fn64768(m, l8, l)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = k
d:
	if u(d) <= u(l+-1) {
		goto e
	}
	f = 0
b:
	Fn64768(m, l8, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = f
c:
	m.G0 = c + 16
	return q
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = 0
	*B(p.Add(a, v(u(c))+11)) = b(t)
	w = *I(p.Add(a, u(l3)))
	n = Fn64771(m, l0, j, l2, w, c+12, l5, l6, l7, l8, d, 1, c+11, l9)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if n != 1074 {
		e = n
		goto g
	}
	y = *I(p.Add(a, u(l3)))
	z = Fn64771(m, l0, j, l2, y, c+12, l5, l6, l7, l8, d, 0, c+11, l9)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = z
g:
	if e != 0 {
		f = e
		goto b
	}
	C = i(*B(p.Add(a, v(u(c))+11)))
	if C&1 == 0 {
		f = e
		goto b
	}
	D = *I(p.Add(a, u(l3)))
	o = 1
	*I(p.Add(a, u(l3))) = D + o
	d = d + o
	goto d
f:
	return 0
}
func Fn64778(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, l, b, c, w, f, n, o, q, r, d, x, y, g, h, z i
	var s, t, j, k, A, B i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(l) <= u(e) {
		goto c
	}
	base.MemoryCopy(m, e, l1, i(36))
	k = e + 36
b:
	*I(p.Add(a, v(u(l0))+4)) = k
	return
d:
	Fn9770(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn64779(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	c = e - b
	w = base.I32_div_s(c, i(36))
	f = w + 1
	if 119304648 <= u(f) {
		goto e
	}
	n = l - b
	o = base.I32_div_s(n, i(36))
	q = o << 1
	if u(f) < u(q) {
		goto f
	}
	r = f
g:
	if u(o) < 59652323 {
		goto h
	}
	d = 119304647
i:
	if d != 0 {
		goto j
	}
	g = 0
k:
	h = g + c
	base.MemoryCopy(m, h, l1, i(36))
	z = base.I32_div_s(c, i(-36))
	s = h + z*36
	if c == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, c)
l:
	t = 36
	*I(p.Add(a, v(u(l0))+8)) = g + d*t
	j = h + t
	*I(p.Add(a, v(u(l0))+4)) = j
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		k = j
		goto b
	}
	Fn9018(m, b, n)
	a = m.M
	k = j
	goto b
j:
	if 119304648 <= u(d) {
		goto d
	}
	x = Fn9012(m, d*36)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = x
	goto k
f:
	r = q
	goto g
h:
	d = r
	goto i
a:
	return
}
func Fn64854(m *base.Module, l0 int32) {
	a := m.M
	var g, h, j, l, n, o, q, r, s, t, w, x, y, z, c, A i
	var C, D, E, F, G, H, d, J, K, L, e, f, N, O, P, Q i
	var R, S i
	_, _ = l, w
	g = m.G0
	if l0 == 0 {
		goto d
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if h != 1 {
		goto e
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	l = Fn28317(m, j)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn23920(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818920, 1))))
	if r != 0 {
		goto f
	}
	s = *I(p.Add(a, v(u(l0))+24))
	t = *I(p.Add(a, u(l0)))
	w = Fn23894(m, s, t, 0, 31536000)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	y = *I(p.Add(a, v(u(l0))+24))
	Fn24123(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+20))
	if c == 0 {
		goto g
	}
	A = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(A+384)), 0, 4))) = c
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4404, 1))) = b(C)
	D = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(D+380)), 0, 4))) = c + 12
	E = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 6204, 4))) = E
g:
	F = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	G = *I(p.Add(a, v(u(l0))+24))
	Fn20548(m, F, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+24))
	if d == 0 {
		goto h
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	m.T0[K].(func(*base.Module, i))(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
h:
	e = *I(p.Add(a, u(l0)))
	if e != 0 {
		Fn9016(m, e)
		a = m.M
	}
	f = *I(p.Add(a, v(u(l0))+4))
	if f != 0 {
		Fn9016(m, f)
		a = m.M
	}
	N = i(*B(p.Add(a, v(u(l0))+18)))
	if N != 1 {
		goto c
	}
	O = *I(p.Add(a, v(u(l0))+20))
	if O != 0 {
		goto c
	}
	P = *I(p.Add(a, k[40]))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 92, 4)))
	m.T0[Q].(func(*base.Module))(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	Fn9018(m, l0, 28)
	a = m.M
d:
	return
a:
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn65099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var h, c, k, l, n, f, o, d, q, r, g, s, t, w, x, y i
	var z, A, C, D, E, F, G, H, e i
	var K j
	_ = x
	h = m.G0
	c = h - 48
	m.G0 = c
	if l0 != 0 {
		f = l0
		goto c
	}
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+384)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 6340, 4)))
	f = n
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o+l1<<2)), 0, 4)))
	if d != 0 {
		goto d
	}
	e = 1
a:
	m.G0 = c + 48
	return e
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 244, 4)))
	g = m.T0[r].(func(*base.Module, i) i)(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))) = b(g)
	if g == 0 {
		goto e
	}
	e = 0
	goto a
b:
	return 0
e:
	base.MemoryFill(m, c+8, i(0), i(40))
	t = *I(p.Add(a, u(d)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 236, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, d, c+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = A
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = F
	K = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8))) = K
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 1))) = b(G)
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4))) = H
	e = 0
	goto a
}
func Fn65141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, q, O, aC, c, P, d, Q, C, e, D, k, R, T, U, V i
	var r, s, W, X, aD, Y, aE, Z, aa, E, f, F, l, ab, ac, ad i
	var ae, t, w, af, ag, aF, ah, aG, ai, aj, G, g, H, n, ak, al i
	var am, an, x, y, ao, ap, aH, aq, aI, ar, as, K, h, L, o, at i
	var au, av, aw, z, A, ax, ay, aJ, az, aK, aL, aA, aM, aN, aO, aP i
	var aQ, aR, N i
	var aS j
	aB = m.G0
	q = aB - 16
	m.G0 = q
	O = 1
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if aC != 0 {
		N = O
		goto f
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	P = 13037
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if d != 0 {
		goto g
	}
	Y = 0
h:
	if Y != 0 {
		goto i
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l0))) = aE
a:
	N = 0
f:
	m.G0 = q + 16
	return N
i:
	Z = 101672
	if d != 0 {
		goto j
	}
	ah = 0
k:
	if ah != 0 {
		goto l
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(l0))+4)) = aG
	goto a
g:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if Q != 0 {
		goto m
	}
	W = P
	X = 0
n:
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	Y = X - aD
	goto h
m:
	C = c + 1
	e = P
	D = d + -1
	k = Q
o:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if k&255 != R {
		r = e
		s = k
		goto b
	}
	if R == 0 {
		r = e
		s = k
		goto b
	}
	if D == 0 {
		r = e
		s = k
		goto b
	}
	T = 1
	U = e + T
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if V != 0 {
		C = C + T
		e = U
		D = D + -1
		k = V
		goto o
	}
	r = U
	s = 0
b:
	W = r
	X = s & 255
	goto n
l:
	ai = 306887
	if d != 0 {
		goto p
	}
	aq = 0
q:
	if aq != 0 {
		goto r
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	*B(p.Add(a, v(u(l0))+8)) = b(aI)
	goto a
j:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if aa != 0 {
		goto s
	}
	af = Z
	ag = 0
t:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	ah = ag - aF
	goto k
s:
	E = c + 1
	f = Z
	F = d + -1
	l = aa
u:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if l&255 != ab {
		t = f
		w = l
		goto c
	}
	if ab == 0 {
		t = f
		w = l
		goto c
	}
	if F == 0 {
		t = f
		w = l
		goto c
	}
	ac = 1
	ad = f + ac
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if ae != 0 {
		E = E + ac
		f = ad
		F = F + -1
		l = ae
		goto u
	}
	t = ad
	w = 0
c:
	af = t
	ag = w & 255
	goto t
r:
	ar = 403332
	if d != 0 {
		goto v
	}
	az = 0
w:
	if az != 0 {
		N = O
		goto f
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	aA = Fn9782(m, q+4, aK, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto x
	}
	aO = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < aO {
		goto y
	}
	aP = *I(p.Add(a, v(u(l0))+12))
	aQ = *I(p.Add(a, v(u(l0))+20))
	Fn9018(m, aP, aQ&2147483647)
	a = m.M
y:
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = aS
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aA+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4))) = aR
	goto a
p:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if aj != 0 {
		goto z
	}
	ao = ai
	ap = 0
A:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))))
	aq = ap - aH
	goto q
z:
	G = c + 1
	g = ai
	H = d + -1
	n = aj
B:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if n&255 != ak {
		x = g
		y = n
		goto d
	}
	if ak == 0 {
		x = g
		y = n
		goto d
	}
	if H == 0 {
		x = g
		y = n
		goto d
	}
	al = 1
	am = g + al
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if an != 0 {
		G = G + al
		g = am
		H = H + -1
		n = an
		goto B
	}
	x = am
	y = 0
d:
	ao = x
	ap = y & 255
	goto A
v:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if as != 0 {
		goto C
	}
	ax = ar
	ay = 0
D:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	az = ay - aJ
	goto w
C:
	K = c + 1
	h = ar
	L = d + -1
	o = as
E:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if o&255 != at {
		z = h
		A = o
		goto e
	}
	if at == 0 {
		z = h
		A = o
		goto e
	}
	if L == 0 {
		z = h
		A = o
		goto e
	}
	au = 1
	av = h + au
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if aw != 0 {
		K = K + au
		h = av
		L = L + -1
		o = aw
		goto E
	}
	z = av
	A = 0
e:
	ax = z
	ay = A & 255
	goto D
x:
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	return 0
}
func Fn65192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, c, w, x, g, y, z, A, b, e, d, l, C, D, E, F i
	var G, K, L, N, O, P, Q, R, n, o, q, r, S, T, U, V i
	var f i
	var W, s j
	t = m.G0
	c = t - 96
	m.G0 = c
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if w != 1 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))) = 16
	x = 1
	*H(p.Add(a, v(u(l0))+80)) = h(x)
	*I(p.Add(a, v(u(l0))+84)) = 16777343
	g = 0
	y = i(*H(p.Add(a, base.MemoryEA(m, 0, 1075612, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 2))) = h(y)
	W = *J(p.Add(a, k[41]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = W
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(g)
	f = g
d:
	m.G0 = c + 96
	return f
h:
	base.MemoryFill(m, c+16, i(0), i(48))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 48
	z = *I(p.Add(a, u(l0)))
	A = Fn9080(m, z, c+16, c+12)
	a = m.M
	if A != 0 {
		goto i
	}
	b = c + 16
	e = *I(p.Add(a, v(u(c))+12))
	d = l0 + 80
	l = l0 + 128
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	switch C + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
e:
	n = 0
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 2))))
	if o == 2 {
		goto l
	}
	q = n
m:
	if o == 1 {
		goto n
	}
	r = q
o:
	S = Fn9304(m, d, r, l1, l3, c+64, 32, 3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	if S == 0 {
		goto p
	}
i:
	f = 1
	goto d
p:
	U = Fn9461(m, c+64, 0, 10)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(U)
	f = n
	goto d
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = e
	goto e
g:
	base.MemoryCopy(m, d, b, e)
	goto b
k:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if E != 0 {
		goto a
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 1))))
	if F != 0 {
		goto c
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 17, 1))))
	if G != 0 {
		goto c
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 18, 1))))
	if K != 255 {
		goto c
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if L == 255 {
		goto q
	}
c:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if N != 0 {
		goto a
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if u(O) < 2 {
		goto a
	}
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 16
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 8))) = s
	P = 1
	*H(p.Add(a, u(d))) = h(P)
	Q = i(*H(p.Add(a, v(u(b))+2)))
	*H(p.Add(a, v(u(d))+2)) = h(Q)
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	*I(p.Add(a, v(u(d))+4)) = R
	goto e
j:
	if e != 0 {
		goto g
	}
	goto b
a:
	if e == 0 {
		goto b
	}
	goto g
l:
	q = 32
	goto m
n:
	r = 16
	goto o
f:
	return 0
}
func Fn65551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	s := m.M
	var h, j, k, t, a, b, c, d, w, e, x, y, z, A, B, C i
	var D, l, N, n, o, q, r, f, E, F, G, H, J, K, L, g i
	_ = N
	if u(l4) < u(l2) {
		goto b
	}
	h = l2
c:
	if h == 0 {
		C = l3
		D = l1
		goto d
	}
	j = l3
	k = l1
	t = h
e:
	a = *I(p.Add(s, base.MemoryEA(m, v(u(k)), 0, 4)))
	b = 24
	c = 65280
	d = 8
	w = a<<(uint(b)%32) | a&c<<(uint(d)%32) | (i(u(a)>>(uint(d)%32))&c | i(u(a)>>(uint(b)%32)))
	e = *I(p.Add(s, base.MemoryEA(m, v(u(j)), 0, 4)))
	x = e<<(uint(b)%32) | e&c<<(uint(d)%32) | (i(u(e)>>(uint(d)%32))&c | i(u(e)>>(uint(b)%32)))
	if w != x {
		goto f
	}
	y = 4
	z = k + y
	A = j + y
	B = t + -4
	if B != 0 {
		j = A
		k = z
		t = B
		goto e
	}
	C = A
	D = z
d:
	l = 0
	if l2 == l4 {
		g = l
		goto a
	}
	N = base.B2i32(u(l2) < u(l4))
	if u(l2) < u(l4) {
		goto g
	}
	n = D
h:
	if u(l2) < u(l4) {
		goto i
	}
	o = l1 + l2
j:
	if u(o) <= u(n) {
		g = l
		goto a
	}
	if u(l2) < u(l4) {
		goto k
	}
	q = 1
l:
	r = n
m:
	f = *I(p.Add(s, base.MemoryEA(m, v(u(r)), 0, 4)))
	E = 24
	F = 65280
	G = 8
	H = f<<(uint(E)%32) | f&F<<(uint(G)%32) | (i(u(f)>>(uint(G)%32))&F | i(u(f)>>(uint(E)%32)))
	if H != 32 {
		goto n
	}
	J = r + 4
	if u(o) <= u(J) {
		g = l
		goto a
	}
	r = J
	goto m
a:
	return g
f:
	if u(x) < u(w) {
		goto o
	}
	L = -1
p:
	g = L
	goto a
b:
	h = l4
	goto c
g:
	n = C
	goto h
i:
	o = l3 + l4
	goto j
k:
	q = -1
	goto l
n:
	if u(H) < 32 {
		goto q
	}
	K = q
r:
	return K
q:
	K = 0 - q
	goto r
o:
	L = 1
	goto p
}
func Fn66437(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, e, g, h, k, l, n, o, q, r, s, t, b, w, f i
	var x, y, z, A, B, C i
	var D, E, F j
	d = m.G0
	c = m.G4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = base.AtomicLoad32_8u(m, i(0), i(23988384))
	if g&1 != 0 {
		goto c
	}
	h = Fn8947(m, 23988384)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	l = Fn66438(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 23988380, 4))) = l
	Fn8949(m, 23988384)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	if 134 < u(l1) {
		goto e
	}
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 23988380, 4)))
	b = t + l1*12
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if w < s {
		goto f
	}
	E = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = E
	f = 8
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))) = x
b:
	*I(p.Add(a, u(c))) = e
	return
a:
	C = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = e
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	return
d:
	o = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn8950(m, 23988384)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
e:
	Fn66439(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
f:
	y = *I(p.Add(a, u(b)))
	z = *I(p.Add(a, v(u(b))+4))
	Fn7948(m, l0, y, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
