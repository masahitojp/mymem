package p231

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p230"
	"math"
	"sync/atomic"
	p "unsafe"
)

func Fn2112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var g, x, a, n, d, o, y, z, h, A, C, q, r, j, e, k i
	var l, D, E, F, G, H, s, t, w, J, K, L, N, f i
	g = 0
	x = m.G0
	a = x - 176
	m.G0 = a
	if l4 < 1 {
		h = g
		goto c
	}
	n = 128
	if u(l4) < u(n) {
		goto d
	}
	d = n
e:
	if d == 0 {
		goto f
	}
	o = 32
	base.MemoryFill(m, a+o, o, d)
f:
	y = Fn1274(m, l0, a+32, d)
	c = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 1 {
		f = g
		goto b
	}
	h = d
c:
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 4))) = l1
	A = Fn1302(m, l0, 202486, a+16)
	c = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A < 1 {
		f = g
		goto b
	}
	q = h + 4
	r = 0
	j = l2
	e = l3
	k = r
	l = r
g:
	D = base.I32_div_u_s(l, i(15))
	if e == 0 {
		goto h
	}
	if k+D*15 != 0 {
		goto i
	}
	E = 10
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 32, 1))) = b(E)
	if q == 0 {
		goto j
	}
	base.MemoryFill(m, a+32|1, i(32), q)
j:
	F = Fn1274(m, l0, a+32, h+5)
	c = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F < 1 {
		goto k
	}
i:
	H = i(*B(p.Add(c, base.MemoryEA(m, v(u(j)), 0, 1))))
	*I(p.Add(c, u(a))) = H
	if e == 1 {
		goto l
	}
	s = 1028868
m:
	*I(p.Add(c, v(u(a))+4)) = s
	t = 1
	w = -1
	J = Fn1302(m, l0, 172533, a)
	c = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if 1 <= J {
		j = j + t
		e = e + w
		k = k + w
		l = l + t
		goto g
	}
k:
	f = 0
b:
	m.G0 = a + 176
	return f
d:
	d = l4
	goto e
a:
	return 0
h:
	L = Fn1274(m, l0, 9359890, 1)
	c = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = base.B2i32(0 < L)
	goto b
l:
	s = 9359917
	goto m
}
func Fn2163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var y, e, z, c, h, j, A, B, C, D, E, k, l, F, G, n i
	var H, J, K, L, N, o, q, O, P, f, Q, R, S, T, g, r i
	var U, V, W, X, d, s, t, w, Y, Z, aa, x, ab, ac, b, ad i
	if l5 != 0 {
		c = l5
		h = 0
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	e = Fn1416(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e != 0 {
		c = e
		h = e
		goto d
	}
	return 0
d:
	if l2 == 0 {
		goto e
	}
	j = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	C = Fn1440(m, A, l2, B, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		b = j
		goto b
	}
	E = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 144, 4)))
	if k == 0 {
		goto e
	}
	l = *I(p.Add(a, v(u(l1))+8))
	F = m.T0[k].(func(*base.Module, i, i, i, i) i)(m, l0, l, l, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		b = j
		goto b
	}
e:
	if l3 == 0 {
		goto f
	}
	n = 0
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	K = Fn1440(m, H, l3, J, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		b = n
		goto b
	}
	N = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 144, 4)))
	if o == 0 {
		goto f
	}
	q = *I(p.Add(a, v(u(l1))+12))
	O = m.T0[o].(func(*base.Module, i, i, i, i) i)(m, l0, q, q, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		b = n
		goto b
	}
f:
	if l4 == 0 {
		b = 1
		goto b
	}
	f = 0
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	S = Fn1440(m, Q, l4, R, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		b = f
		goto b
	}
	g = *I(p.Add(a, v(u(l1))+16))
	r = 0
	U = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if U != 1 {
		d = r
		goto g
	}
	V = *I(p.Add(a, u(g)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if W != 1 {
		d = r
		goto g
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	d = base.B2i32(X == 0)
g:
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 144, 4)))
	if t == 0 {
		goto c
	}
	if d == 0 {
		goto h
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 152, 4)))
	if w == 0 {
		goto h
	}
	Y = *I(p.Add(a, v(u(l1))+16))
	Z = m.T0[w].(func(*base.Module, i, i, i) i)(m, l0, Y, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto c
	}
	b = f
b:
	Fn1420(m, h)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		return b
	}
a:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))) = d
	b = 1
	goto b
h:
	x = *I(p.Add(a, v(u(l1))+16))
	ab = m.T0[t].(func(*base.Module, i, i, i, i) i)(m, l0, x, x, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		b = f
		goto b
	}
	goto c
	goto c
}
func Fn2200(m *base.Module, l0 int32) {
	a := m.M
	var G, H, n, I, K, L, o, d, q, N, f, r, s, t, w, x j
	var g, y, O, h, P, l, z, A j
	var e, C, D, b, E, c, F i
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	n = j(v(H) >> 56)
	*J(p.Add(a, v(u(l0))+32)) = G + n
	e = 0
	for {
		if e == -56 {
			break
		}
		C = l0 + e
		D = C + 56
		I = j(*B(p.Add(a, base.MemoryEA(m, v(u(C+55)), 0, 1))))
		K = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
		*J(p.Add(a, u(D))) = I + K&72057594037927935
		e = e + -8
		continue
		break
	}
	L = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = L&72057594037927935 + n
	o = 0
	d = o
	b = 0
	q = o
	for {
		if b == 64 {
			break
		}
		E = l0 + b
		N = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
		f = d + N
		r = *J(p.Add(a, base.MemoryEA(m, v(u(b+i(k[0]))), 0, 8)))
		s = f - r
		*J(p.Add(a, u(E))) = s & 72057594037927935
		t = 56
		w = q + base.I64_extend_i32_u(base.B2i32(v(f) < v(d))) - base.I64_extend_i32_u(base.B2i32(v(f) < v(r)))
		d = j(v(s)>>(uint(t)%64)) | w<<8
		b = b + 8
		q = w >> (uint(t) % 64)
		continue
		break
	}
	x = 0
	c = 0
	g = x
	y = x
	for {
		if c == 64 {
			break
		}
		F = l0 + c
		O = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
		h = g + O
		P = *J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[0]))), 0, 8)))
		l = h + P&d
		*J(p.Add(a, u(F))) = l & 72057594037927935
		z = 56
		A = y + base.I64_extend_i32_u(base.B2i32(v(h) < v(g))) + base.I64_extend_i32_u(base.B2i32(v(l) < v(h)))
		c = c + 8
		g = j(v(l)>>(uint(z)%64)) | A<<8
		y = j(v(A) >> (uint(z) % 64))
		continue
		break
	}
	return
}
func Fn2633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, f, q, g, r, c, s, h, t, w, x, y, k i
	var z, A, j, B, C, D, d, e i
	l = m.G0
	b = l - 48
	m.G0 = b
	base.MemoryFill(m, b, i(0), i(40))
	if l0 != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 522186, 896, 305052)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 6, 786690, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = f
b:
	m.G0 = b + 48
	return e
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == 0 {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 64, 4)))
	if r == 0 {
		goto g
	}
f:
	switch l1 + -2 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	if l1 != 29 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = -1
	*I(p.Add(a, v(u(b))+12)) = l2
	*I(p.Add(a, v(u(b))+8)) = l3
	*I(p.Add(a, v(u(b))+4)) = 5
	*I(p.Add(a, u(b))) = 133935
k:
	x = Fn2619(m, l0, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
c:
	if 0 < d {
		e = d
		goto b
	}
j:
	e = 0
	goto b
a:
	return 0
g:
	k = *I(p.Add(a, v(u(g))+48))
	if k != 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 522186, 930, 305052)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 6, 132, j, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = j
	goto b
h:
	if l2 != 0 {
		goto m
	}
	c = 9999
n:
	if l3 == 0 {
		h = c
		goto d
	}
	if c != 0 {
		h = c
		goto d
	}
	s = Fn9478(m, l3)
	a = m.M
	h = s
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = -1
	*I(p.Add(a, v(u(b))+12)) = h
	*I(p.Add(a, v(u(b))+8)) = l3
	*I(p.Add(a, v(u(b))+4)) = 4
	*I(p.Add(a, u(b))) = 354806
	t = Fn2630(m, l0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = t
	goto c
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = l2
	*J(p.Add(a, v(u(b))+12)) = -4294967292
	*I(p.Add(a, v(u(b))+8)) = b + 44
	*I(p.Add(a, v(u(b))+4)) = 2
	*I(p.Add(a, u(b))) = 294363
	goto k
m:
	c = l2
	goto n
l:
	C = m.T0[k].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = C
	goto c
}
func Fn2699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, g, q, e, r, j, k, s, t, l, w, h, n, f, x, y i
	var z, A, B, C, D, E, c, o, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	g = Fn2793(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l2 != 0 {
		goto e
	}
	return 0
a:
	return 0
e:
	e = -1
	if l3 == 0 {
		d = e
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+8))
	if r != 0 {
		goto f
	}
	if u(l3) < 16 {
		d = e
		goto b
	}
	if l3&7 == 0 {
		goto c
	}
	d = e
b:
	return d
c:
	j = 0
	k = l1 - l2
	if base.B2i32(l1 != l2)&base.B2i32(j < l3)&(base.B2i32(u(k) < u(l3))|base.B2i32(u(j-l3) < u(k))) == 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 523884, 3722, 232543)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 6, 162, l, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
f:
	if l3&7 == 0 {
		goto c
	}
	if g != 4 {
		d = e
		goto b
	}
	goto c
g:
	h = *I(p.Add(a, v(u(l0))+8))
	if l1 != 0 {
		goto h
	}
	if h == 0 {
		goto i
	}
	if g == 4 {
		goto j
	}
	n = l3
k:
	return n + 8
h:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 248, 4)))
	if g != 4 {
		goto l
	}
	if h == 0 {
		goto m
	}
	x = Fn4111(m, b, f, l1, l2, l3, 793)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
d:
	if c != 0 {
		goto n
	}
	o = -1
o:
	d = o
	goto b
i:
	return l3 + -8
j:
	n = (l3 + 7) & -8
	goto k
l:
	if h == 0 {
		goto p
	}
	B = Fn4108(m, b, f, l1, l2, l3, 793)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
	goto d
m:
	z = Fn4112(m, b, f, l1, l2, l3, 794)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
	goto d
p:
	D = Fn4109(m, b, f, l1, l2, l3, 794)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = D
	goto d
n:
	o = c
	goto o
}
func Fn3569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var h, e, t, c, w, x, f, y, j, z, A, B, k, C, D, E i
	var l, F, n, b, G, H, J, K, L, N, o, O, P, q, Q, r i
	var R, s, S, T, d, U, V, g i
	_, _ = S, V
	h = -1
	e = Fn3500(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e == 0 {
		g = h
		goto c
	}
	c = Fn3568(m, e, l1, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		g = h
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if x != 0 {
		goto d
	}
	f = Fn4780(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = f
	j = 0
	if f == j {
		k = j
		goto e
	}
	z = Fn4792(m, f, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto d
	}
	B = *I(p.Add(a, u(c)))
	k = B
e:
	Fn4778(m, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = 0
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 531843, 175, 37395)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 15, 524303, l, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = -1
b:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	V = Fn9562(m, U)
	a = m.M
	g = d
c:
	return g
a:
	return 0
d:
	n = -1
	b = Fn3730(m, 24, 531843, 180)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b == 0 {
		d = n
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l5
	*I(p.Add(a, v(u(b))+12)) = l4
	*I(p.Add(a, v(u(b))+4)) = l3
	*I(p.Add(a, u(b))) = l2
	*I(p.Add(a, v(u(b))+16)) = l6
	*I(p.Add(a, v(u(b))+8)) = l7
	H = *I(p.Add(a, u(c)))
	J = Fn4792(m, H, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2573(m, 531843, 191, 37395)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 15, 524303, o, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn3734(m, b, 531843, 192)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = n
	goto b
f:
	q = *I(p.Add(a, u(c)))
	if q != 0 {
		goto g
	}
	r = -1
h:
	R = *I(p.Add(a, u(c)))
	s = r + -1
	S = Fn4799(m, R, s, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = s
	goto b
g:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = Q
	goto h
}
func Fn4719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, z, b, A, o, B, C, q, D, E, f, F, G, H, r, g i
	var s, c, d, J, K, L, N, O, h, P, t, w, Q, x, y, j i
	var k, l, R, n i
	e = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	*I(p.Add(a, v(u(b))+8)) = e
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	if o == e {
		goto f
	}
	B = m.T0[o].(func(*base.Module, i, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = base.B2i32(0 < B)
c:
	m.G0 = b + 16
	return n
f:
	if l0 != 114 {
		goto g
	}
	q = 36
	if l2 == q {
		s = l1
		c = q
		d = 0
		goto d
	}
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 525281, 307, 292155)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 4, 131, f, f)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		n = f
		goto c
	}
a:
	return 0
b:
	Fn3736(m, l, k, 525281, 331)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = j
	goto c
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = w
	j = t
	k = c
	l = d
	goto b
e:
	j = 0
	k = x
	l = y
	goto b
d:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	K = Fn1358(m, J)
	a = m.M
	L = base.I32_div_s(K+7, i(8))
	if u(c+11) <= u(L) {
		goto i
	}
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2573(m, 525281, 319, 292155)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 4, 112, h, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = h
	k = c
	l = d
	goto b
g:
	G = Fn4720(m, b+8, b+12, l0, l1, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(b))+12))
	g = *I(p.Add(a, v(u(b))+8))
	if G == 0 {
		x = r
		y = g
		goto e
	}
	s = g
	c = r
	d = g
	goto d
i:
	t = 1
	w = Fn4592(m, c, s, l3, l5, t)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if 1 <= w {
		goto h
	}
	x = c
	y = d
	goto e
}
func Fn4773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, q, t j
	var e, h, r, f, w, d, b, g, k, s, l, c, n i
	if l2 == 0 {
		goto a
	}
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8)))
	q = o + base.I64_extend_i32_u(l2)<<3
	if v(o) <= v(q) {
		goto e
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	*J(p.Add(a, v(u(l0))+72)) = t + 1
e:
	e = l0 + 80
	*J(p.Add(a, v(u(l0))+64)) = q
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	if h == 0 {
		d = l1
		b = l2
		goto b
	}
	r = e + h
	f = 128 - h
	if u(f) <= u(l2) {
		goto f
	}
	if l2 == 0 {
		goto g
	}
	base.MemoryCopy(m, r, l1, l2)
g:
	w = *I(p.Add(a, v(u(l0))+208))
	n = w + l2
c:
	*I(p.Add(a, v(u(l0))+208)) = n
a:
	return 1
b:
	if 128 <= u(b) {
		goto h
	}
	l = d
	c = b
d:
	if c == 0 {
		goto a
	}
	if c == 0 {
		n = c
		goto c
	}
	base.MemoryCopy(m, e, l, c)
	n = c
	goto c
f:
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, r, l1, f)
i:
	*I(p.Add(a, v(u(l0))+208)) = 0
	Fn4771(m, l0, e, 1)
	a = m.M
	d = l1 + f
	b = l2 - f
	goto b
h:
	if d&7 == 0 {
		goto j
	}
	g = d
	k = b
k:
	if !(u(k) < 128) {
		base.MemoryCopy(m, e, g, i(128))
		Fn4771(m, l0, e, 1)
		a = m.M
		g = g + 128
		k = k + -128
		goto k
	}
	l = g
	c = b & 127
	goto d
j:
	Fn4771(m, l0, d, i(u(b)>>7))
	a = m.M
	s = b & 127
	l = d + b - s
	c = s
	goto d
}
func Fn5034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, c, b, f, t, o, h, w, x, y, g, z, e, A, B, C i
	var q, D, j, E, F, G, d, H, J, K, L, N, O, r, k, P i
	var Q, R, S, T, U, V, W, l, X, n i
	_, _ = J, R
	s = m.G0
	c = s - 96
	m.G0 = c
	b = 0
	f = l2
f:
	if l1 != 0 {
		goto g
	}
	o = -1
h:
	if o <= b {
		goto i
	}
	h = 0
	if l1 == h {
		g = h
		goto b
	}
	if b < 0 {
		g = h
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if w <= b {
		g = 0
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+b<<2)), 0, 4)))
	g = y
b:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	e = Fn5236(m, l0, z, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn2573(m, 524861, 76, 795442)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 34, 524301, q, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = f
k:
	if l2 != 0 {
		goto d
	}
	if l == 0 {
		goto d
	}
	Fn4796(m, l, 459)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	n = 0
e:
	m.G0 = c + 96
	return n
i:
	if l2|f != 0 {
		n = f
		goto e
	}
	V = Fn4780(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	n = V
	goto e
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = t
	goto h
j:
	j = 0
	if e == j {
		d = j
		goto c
	}
	if b < 0 {
		d = j
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if E <= b {
		d = 0
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+b<<2)), 0, 4)))
	d = G
c:
	H = *I(p.Add(a, u(g)))
	J = Fn1105(m, c+16, 80, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn9478(m, c+16)
	a = m.M
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	O = Fn9478(m, N)
	a = m.M
	r = L + O + 4
	k = Fn3730(m, r, 524861, 83)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if k != 0 {
		goto l
	}
	l = e
	goto k
a:
	return 0
l:
	Q = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = Q
	*I(p.Add(a, u(c))) = c + 16
	R = Fn1308(m, k, r, 201624, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(d))+4))
	Fn3734(m, T, 524861, 87)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = k
	b = b + 1
	f = e
	goto f
}
func Fn5059(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.M
	var d, x, y, a, k, b, o, z, q, r, A, l, n, g, s, t i
	var j, h, c, w, e i
	d = 0
d:
	if l2 != d {
		goto e
	}
	a = l2
f:
	k = l2
	b = l2 + -1
g:
	o = 1
	if o <= b+o {
		goto h
	}
	l = -1
	n = 0
c:
	if a < l {
		e = -1
		goto a
	}
	if a < n {
		goto i
	}
	return a << 3
e:
	x = i(*B(p.Add(f, base.MemoryEA(m, v(u(l0+d)), 0, 1))))
	y = i(*B(p.Add(f, base.MemoryEA(m, v(u(l1+d)), 0, 1))))
	if x != y {
		a = d
		goto f
	}
	d = d + 1
	goto d
j:
	l = b
	n = b + 1
	goto c
h:
	z = i(*B(p.Add(f, base.MemoryEA(m, v(u(l0+b)), 0, 1))))
	if z != 0 {
		goto j
	}
	q = -1
	r = k + q
	A = i(*B(p.Add(f, base.MemoryEA(m, v(u(l1+b)), 0, 1))))
	if A == 255 {
		k = r
		b = b + q
		goto g
	}
	l = r
	n = k
	goto c
a:
	return e
i:
	g = -1
	s = i(*B(p.Add(f, base.MemoryEA(m, v(u(l1+a)), 0, 1))))
	t = i(*B(p.Add(f, base.MemoryEA(m, v(u(l0+a)), 0, 1))))
	j = s ^ t
	h = j & 255
	switch h + g {
	case 0:
		c = 7
		goto b
	case 1, 3, 4, 5:
		e = g
		goto a
	case 2:
		goto k
	case 6:
		goto l
	default:
	}
	if h == 15 {
		goto m
	}
	if h == 31 {
		goto n
	}
	if h == 63 {
		goto o
	}
	if h != 127 {
		e = g
		goto a
	}
	c = 1
b:
	if j&t&255 != 0 {
		e = g
		goto a
	}
	w = 255
	if j&s&w != j&w {
		e = g
		goto a
	}
	e = c | a<<3
	goto a
o:
	c = 2
	goto b
n:
	c = 3
	goto b
m:
	c = 4
	goto b
l:
	c = 5
	goto b
k:
	c = 6
	goto b
}
func Fn8720(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, E, y, g, l, F, n, G, q, r, s, K, t, z, o i
	var L, A, w, x, d, N, C, D, O, P, e, Q i
	var R j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == f {
		g = c
		goto b
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if E != 110 {
		g = c
		goto b
	}
	y = c + 1
	*I(p.Add(a, u(l0))) = y
	g = y
b:
	l = 0
	if f == g {
		e = l
		goto a
	}
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 9 < u(F+-48) {
		e = l
		goto a
	}
	n = g
d:
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if u(G+-48) <= 9 {
		goto e
	}
	r = n
	s = n
f:
	if s == c {
		e = l
		goto a
	}
	if r == f {
		e = l
		goto a
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if K != 69 {
		e = l
		goto a
	}
	*I(p.Add(a, u(l0))) = r + 1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if u(z+-4056) <= 4294963207 {
		goto g
	}
	w = t
	x = z
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = x + 32
	d = w + x
	N = 77
	*B(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 1))) = b(N)
	*I(p.Add(a, base.MemoryEA(m, v(u(d+28)), 0, 4))) = s - c
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = c
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = R
	C = d + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = 9698456
	D = d + 13
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 2))))
	P = O&61440 | 1344
	*H(p.Add(a, u(D))) = h(P)
	e = C
a:
	return e
i:
	Fn8954(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	r = q
	s = f
	goto f
e:
	q = n + 1
	*I(p.Add(a, u(l0))) = q
	if q != f {
		n = q
		goto d
	}
	goto j
g:
	o = Fn9055(m, 4096)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	if o == 0 {
		goto i
	}
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = A
	*I(p.Add(a, u(o))) = t
	*I(p.Add(a, v(u(l0))+v(k[1]))) = o
	w = o
	x = A
	goto h
c:
	return 0
}
func Fn8939(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, L, l, N, d, e, n, o, q, r, s, t, w, O, P, Q i
	var R, x, S, f, y, T, U, V, W, z, g, A, C, D, h, k i
	var X, Y, E, F, Z, aa, G, ab, ac, ad, ae i
	var K j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	if L != 11 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 1))))
	if N != 8 {
		goto c
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	if K&-4294967296 != 47244640256 {
		goto c
	}
	d = base.I32_wrap_i64(K)
	e = 97910
	n = 11
e:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if o != q {
		goto f
	}
	r = 1
	s = n + -1
	if s != 0 {
		d = d + r
		e = e + r
		n = s
		goto e
	}
	t = 0
g:
	if t == 0 {
		goto h
	}
c:
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	switch i(u(w)>>8) & 3 {
	case 0:
		goto b
	default:
		f = c
		y = i(u(w) >> 10)
	case 2:
		goto i
	}
j:
	switch y & 3 {
	case 0:
		goto b
	default:
	case 2:
		goto k
	}
d:
	G = *I(p.Add(a, v(u(l0))+8))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 20, 4)))
	m.T0[ac].(func(*base.Module, i, i))(m, G, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
h:
	return
l:
	Fn9185(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = o - q
	goto g
b:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(g+1) <= u(A) {
		E = z
		F = g
		goto m
	}
	C = A << 1
	D = g + 993
	if u(D) < u(C) {
		goto n
	}
	h = D
o:
	*I(p.Add(a, v(u(l1))+8)) = h
	k = Fn9061(m, z, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = k
	if k == 0 {
		goto l
	}
	Y = *I(p.Add(a, v(u(l1))+4))
	E = k
	F = Y
m:
	Z = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(E+F)), 0, 1))) = b(Z)
	aa = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = aa + 1
	goto d
i:
	O = *I(p.Add(a, u(c)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	Q = m.T0[P].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+8))
	S = i(*H(p.Add(a, base.MemoryEA(m, v(u(x)), 5, 2))))
	f = x
	y = i(u(S) >> 10)
	goto j
a:
	return
k:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, f, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto d
	}
	goto b
n:
	h = C
	goto o
}
func Fn9438(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	b := m.M
	var r, a, f, g, h, k, c i
	var l, n, s, t, o, q, w, x, d, e, y, z j
	r = m.G0
	a = r - 80
	m.G0 = a
	if l3 < 16384 {
		if -16383 < l3 {
			d = l1
			e = l2
			c = l3
		} else {
			Fn9602(m, a+64, l1, l2, 0, 32088147345014784)
			b = m.M
			o = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 72, 8)))
			q = *J(p.Add(b, v(u(a))+64))
			if u(l3) <= 4294934644 {
				Fn9602(m, a+48, q, o, 0, 32088147345014784)
				b = m.M
				h = -48920
				if u(h) < u(l3) {
					k = l3
				} else {
					k = h
				}
				w = *J(p.Add(b, v(u(a))+56))
				x = *J(p.Add(b, v(u(a))+48))
				d = x
				e = w
				c = k + 32538
			} else {
				d = q
				e = o
				c = l3 + 16269
			}
		}
	} else {
		Fn9602(m, a+32, l1, l2, 0, 9222809086901354496)
		b = m.M
		l = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 40, 8)))
		n = *J(p.Add(b, v(u(a))+32))
		if 32767 <= u(l3) {
			Fn9602(m, a+16, n, l, 0, 9222809086901354496)
			b = m.M
			f = 49149
			if u(l3) < u(f) {
				g = l3
			} else {
				g = f
			}
			s = *J(p.Add(b, v(u(a))+24))
			t = *J(p.Add(b, v(u(a))+16))
			d = t
			e = s
			c = g + -32766
		} else {
			d = n
			e = l
			c = l3 + -16383
		}
	}
	Fn9602(m, a, d, e, 0, base.I64_extend_i32_u(c+16383)<<48)
	b = m.M
	y = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8))) = y
	z = *J(p.Add(b, u(a)))
	*J(p.Add(b, u(l0))) = z
	m.G0 = a + 80
	return
}
func Fn9489(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, c, y, ak, b, l, n, z, al, A, C, D, o, E, F i
	var G, H, J, K, L, am, N, O, an, P, Q, R, q, T, U, V i
	var W, X, Y, ao, ap, Z, r, s, aa, aq, ar, t, as, w, ab, e i
	var ac, ad, ae, af, f, x, ag, ah, ai, g, h, aj, at, d i
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	k = j & 255
	if k == 0 {
		return l0
	}
	c = 0
	y = Fn9470(m, l0, j)
	a = m.M
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if ak == j&255 {
		goto c
	}
	b = c
d:
	if b == 0 {
		d = c
		goto a
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if l != 0 {
		goto e
	}
	return b
a:
	return d
c:
	b = y
	goto d
e:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if n == 0 {
		d = c
		goto a
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	if z != 0 {
		goto f
	}
	al = i(*B(p.Add(a, u(b))))
	A = 8
	C = al<<(uint(A)%32) | n
	D = k<<(uint(A)%32) | l
	if C != D {
		goto g
	}
	return b
f:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	if L == 0 {
		d = c
		goto a
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))))
	if am != 0 {
		goto h
	}
	N = 8
	O = 16
	an = i(*B(p.Add(a, u(b))))
	P = 24
	Q = L<<(uint(N)%32) | n<<(uint(O)%32) | an<<(uint(P)%32)
	R = l<<(uint(O)%32) | k<<(uint(P)%32) | z<<(uint(N)%32)
	if Q != R {
		goto i
	}
	return b
g:
	o = b
	E = C
j:
	F = o + 1
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+2)), 0, 1))))
	H = G & 255
	if H == 0 {
		goto k
	}
	J = E<<8&65280 | H
	if J != D {
		o = F
		E = J
		goto j
	}
k:
	if G&255 != 0 {
		goto l
	}
	K = 0
m:
	return K
l:
	K = F
	goto m
h:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	if ao == 0 {
		d = c
		goto a
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if ap != 0 {
		goto n
	}
	Z = 0
	r = b + 3
	s = i(*B(p.Add(a, v(u(b))+3)))
	aa = base.B2i32(s != Z)
	if s == Z {
		g = r
		h = aa
		goto b
	}
	aq = i(*B(p.Add(a, v(u(b))+1)))
	ar = i(*B(p.Add(a, u(b))))
	t = 24
	as = i(*B(p.Add(a, v(u(b))+2)))
	w = 8
	ab = aq<<16 | ar<<(uint(t)%32) | as<<(uint(w)%32) | s
	e = *I(p.Add(a, u(l1)))
	ac = 65280
	ad = e<<(uint(t)%32) | e&ac<<(uint(w)%32) | (i(u(e)>>(uint(w)%32))&ac | i(u(e)>>(uint(t)%32)))
	if ab == ad {
		g = r
		h = aa
		goto b
	}
	ae = r
	af = ab
o:
	f = ae + 1
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	ag = 0
	ah = base.B2i32(x != ag)
	if x == ag {
		g = f
		h = ah
		goto b
	}
	ai = af<<8 | x
	if ai != ad {
		ae = f
		af = ai
		goto o
	}
	g = f
	h = ah
b:
	if h != 0 {
		goto p
	}
	aj = 0
q:
	return aj
i:
	q = b
	T = Q
r:
	U = q + 1
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+3)), 0, 1))))
	W = V & 255
	if W == 0 {
		goto s
	}
	X = (T | W) << 8
	if X != R {
		q = U
		T = X
		goto r
	}
s:
	if V&255 != 0 {
		goto t
	}
	Y = 0
u:
	return Y
t:
	Y = U
	goto u
n:
	at = Fn9491(m, b, l1)
	a = m.M
	d = at
	goto a
p:
	aj = g + -3
	goto q
}
func Fn9581(m *base.Module, l0 int64, l1 int32) int64 {
	B := m.M
	var C, e, f, o, q, r, g, s, t, a, w, D, x, b, c, y i
	var d, h, k i
	var l, z, A, n j
	C = m.G0
	if 136 < v(l0+-2) {
		goto d
	}
	e = base.I32_wrap_i64(l0)
	f = (e + -68) >> 2
	if e&3 != 0 {
		goto e
	}
	o = f + -1
	if l1 == 0 {
		g = o
		goto a
	}
	q = o
	r = 1
f:
	*I(p.Add(B, base.MemoryEA(m, v(u(l1)), 0, 4))) = r
	g = q
a:
	return base.I64_extend_i32_s(e*31536000 + g*86400 + 2087447296)
d:
	l = l0 + -100
	z = 400
	A = base.I64_div_s(l, z)
	n = l - A*z
	if l1 != 0 {
		goto g
	}
	s = C - 16 + 12
h:
	t = base.I32_wrap_i64(n)
	if n < 0 {
		goto i
	}
	a = t
j:
	if a != 0 {
		goto k
	}
	w = 0
	d = 1
	h = w
	k = w
b:
	*I(p.Add(B, base.MemoryEA(m, v(u(s)), 0, 4))) = d
	return l*31536000 + base.I64_extend_i32_s(h*24+(base.I32_wrap_i64(n>>63)+base.I32_wrap_i64(A))*97+k-d)*86400 + 946771200
e:
	if l1 == 0 {
		g = f
		goto a
	}
	q = f
	r = 0
	goto f
g:
	s = l1
	goto h
k:
	if a < 200 {
		goto l
	}
	if u(a) < 300 {
		goto m
	}
	b = a + -300
	c = 3
c:
	if b != 0 {
		goto n
	}
	y = 0
	d = y
	h = c
	k = y
	goto b
i:
	a = t + 400
	goto j
l:
	D = base.B2i32(99 < a)
	if 99 < a {
		goto o
	}
	x = a
p:
	b = x
	c = D
	goto c
m:
	b = a + -200
	c = 2
	goto c
o:
	x = a + -100
	goto p
n:
	d = base.B2i32(b&3 == 0)
	h = c
	k = i(u(b) >> 2)
	goto b
}
func Fn10159(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, w, x, y j
	var b, e, f, z, c, d, A, B, g, C, h, D, E, k, F, G i
	var l, H, K, L, N, O, P, Q, R, S, n, T, U, V, W, o i
	var X, Y, q, r, Z, aa, ab, s i
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
	if t&(w^-1)&-2305843009213693953 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 520, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 4)))
	if e == f {
		goto b
	}
	z = m.G1
	c = e
	d = 0
d:
	A = *I(p.Add(a, v(u(b))+128))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 148, 4)))
	g = 2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A+B<<(uint(g)%32)+i(u(c)>>6)&67108860)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(C+c&255<<(uint(g)%32))), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 280, 4)))
	k = m.T0[E].(func(*base.Module, i) i)(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+116))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 280, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 80, 4)))
	Q = m.T0[P].(func(*base.Module, i, i, i) i)(m, k, L, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = *I(p.Add(a, v(u(l0))+116))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 188, 4)))
	x = m.T0[U].(func(*base.Module, i) j)(m, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = *J(p.Add(a, v(u(l1))+64))
	if x&(y^-1) == 0 {
		goto c
	}
	W = *I(p.Add(a, v(u(l0))+116))
	o = W + 4
	X = *I(p.Add(a, v(u(l1))+520))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 272, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(Y+d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(z+384)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 5884, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 16, 4)))
	if aa == 3 {
		goto e
	}
	Fn24138(m, r, o, q)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = q
c:
	s = c + 1
	if f != s {
		c = s
		d = d + 4
		goto d
	}
b:
	return l0
a:
	return 0
}
func Fn10861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, d, w, x, y, k, z, f, l, A, C, D, E, F, n, G i
	var H, J, K, e, o, L, N, q, O, g i
	var c, r, s, h j
	_ = A
	t = m.G0
	d = t - 16
	m.G0 = d
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 100, 4)))
	c = m.T0[x].(func(*base.Module, i, i, i, i, i, i) j)(m, l3, l1, l2, 0, d+12, d+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c < 0 {
		goto b
	}
	if 2155 < v(c) {
		goto b
	}
	if v(c+-100) < 1801 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if k != 34 {
		goto e
	}
b:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(f)
	l = 1
	A = Fn10626(m, l0, l, 1264, l, f, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 3
c:
	m.G0 = d + 16
	return g
e:
	D = m.G1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+384)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 6244, 4)))
	if F != 0 {
		goto f
	}
	if k != 0 {
		goto g
	}
	n = 0
h:
	e = n
i:
	if e != 0 {
		goto j
	}
	q = e
k:
	if l2 != 4 {
		goto l
	}
	r = 0
	if c == r {
		h = r
		goto d
	}
l:
	if 69 < v(c) {
		goto m
	}
	h = c + 100
d:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(h)
	g = q
	goto c
a:
	return 0
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	H = *I(p.Add(a, v(u(d))+8))
	J = Fn10625(m, l0, l3, l1, l2, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = J
	goto i
g:
	n = 7
	goto h
j:
	o = 7
	if e == o {
		L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		N = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(N)
		g = o
		goto c
	}
	q = 3
	goto k
m:
	if 1900 < v(c) {
		goto n
	}
	s = c
o:
	h = s
	goto d
n:
	s = c + -1900
	goto o
}
func Fn11016(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, x, c, y, z, k, o, A, q, d, r, e, f, s, t, C i
	var w, D, E, F, G, g, H, K, L, N, l, O, P, Q, h, R i
	var S, T, U, V j
	_ = H
	n = 0
	x = m.G0
	c = x - 80
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))) = b(n)
	*I(p.Add(a, v(u(c))+72)) = n
	*I(p.Add(a, v(u(c))+68)) = 15060140
	*J(p.Add(a, v(u(c))+60)) = 0
	y = Fn10971(m, l0, c, c+60)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	o = *I(p.Add(a, v(u(c))+64))
	if o != 0 {
		goto e
	}
	A = 6
	*B(p.Add(a, v(u(c))+52)) = b(A)
	*I(p.Add(a, v(u(c))+32)) = 0
f:
	T = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = T
	U = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = U
	V = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, u(c))) = V
	g = 0
	*B(p.Add(a, v(u(c))+24)) = b(g)
	H = Fn28887(m, l1, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	L = i(*B(p.Add(a, v(u(c))+24)))
	if L != 1 {
		h = g
		goto a
	}
	N = i(*B(p.Add(a, v(u(c))+4)))
	if N&1 != 0 {
		h = g
		goto a
	}
	l = *I(p.Add(a, u(c)))
	if l == 0 {
		h = g
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	m.T0[P].(func(*base.Module, i))(m, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	h = g
a:
	R = i(*B(p.Add(a, v(u(c))+76)))
	if R != 1 {
		goto g
	}
	Fn9058(m, k)
	a = m.M
g:
	m.G0 = c + 80
	return h
c:
	E = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))))
	if F != 1 {
		goto h
	}
	G = *I(p.Add(a, v(u(c))+60))
	Fn9058(m, G)
	a = m.M
h:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
d:
	return 0
e:
	q = 1
	d = c + 32
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	e = k + q
	f = o + -1
	switch r {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
	}
	Fn28795(m, d, r, e, f)
	a = m.M
b:
	C = i(*B(p.Add(a, v(u(c))+52)))
	if C != 10 {
		goto f
	}
	w = 0
	Fn52178(m, 3142, w, w)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	h = q
	goto a
l:
	t = 1
	Fn28798(m, d, t, e, f, t)
	a = m.M
	goto b
k:
	Fn28798(m, d, 1, e, f, 0)
	a = m.M
	goto b
j:
	Fn28798(m, d, 0, e, f, 1)
	a = m.M
	goto b
i:
	s = 0
	Fn28798(m, d, s, e, f, s)
	a = m.M
	goto b
}
func Fn11618(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, q, c, r, f, e, s, h, t, w, g, x, y, l, z, A i
	var C, D, E, F, G, H, K, L, N, O, P i
	var Q, n, o, R j
	_ = O
	d = 0
	q = m.G0
	c = q - 96
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 1))) = b(d)
	*I(p.Add(a, v(u(c))+84)) = d
	*J(p.Add(a, v(u(c))+40)) = 0
	*B(p.Add(a, v(u(c))+48)) = b(d)
	*I(p.Add(a, v(u(c))+32)) = -2
	r = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(r+384)), 0, 4)))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 4528, 8)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	if e == 0 {
		g = d
		goto b
	}
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6326, 1))) = b(s)
	h = *I(p.Add(a, v(u(f))+v(k[2])))
	t = *I(p.Add(a, base.MemoryEA(m, v(u((6-e)<<3)), 14720976, 4)))
	w = base.I32_rem_s(h, t)
	g = h - w
b:
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 732, 4)))
	l = m.T0[y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	m.T0[C].(func(*base.Module, i, i, j))(m, l, c, Q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*B(p.Add(a, v(u(c))+88)) = b(e)
	E = *I(p.Add(a, v(u(c))+12))
	F = *I(p.Add(a, v(u(c))+16))
	G = *I(p.Add(a, v(u(c))+20))
	H = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, v(u(c))+4))
	L = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+24)) = g
	n = base.I64_extend_i32_u(G|(F<<6|E<<12))<<24 | base.I64_extend_i32_u(L|(K+H*13)<<5)<<41 + base.I64_extend_i32_u(g)
	N = i(*B(p.Add(a, v(u(c))+28)))
	if N != 0 {
		goto c
	}
	o = n
d:
	*J(p.Add(a, v(u(c))+40)) = o
	O = Fn65686(m, c, c+48, e)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		R = *J(p.Add(a, v(u(c))+40))
		m.G0 = c + 96
		return R
	}
a:
	return 0
c:
	o = 0 - n
	goto d
}
func Fn13450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, f, q, r, s, e, t, g, w, x, y, d, h, z, c, j i
	var A, C, D, E, F, G, H, J, K, l, n, L, N, O, P, Q i
	var R, S i
	_ = r
	o = m.G0
	f = Fn9798(m, 116)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	r = Fn13451(m, f, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	g = *I(p.Add(a, v(u(e))+4))
	if u(t-g) < 8 {
		goto e
	}
	*I(p.Add(a, v(u(e))+4)) = g + 8
	d = g
f:
	if d == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l2
	*I(p.Add(a, u(d))) = f
g:
	h = Fn13018(m, l0, 856179, d, 2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if 19 < u(c) {
		goto h
	}
	if i(1)<<(uint(c)%32)&933888 != 0 {
		goto b
	}
h:
	if c != 255 {
		goto b
	}
	if u(c) < 17 {
		goto i
	}
	j = c + -226
j:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j<<2+i(k[3]))), 0, 4)))
	if A != 0 {
		goto b
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 98, 1))))
	if C != 255 {
		goto k
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	E = *I(p.Add(a, u(l2)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 608, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if D == G {
		goto b
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4))) = 0
b:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	if J != 0 {
		l = 1
		goto l
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 105, 1))))
	l = K
l:
	n = 1
	L = l & n
	*B(p.Add(a, v(u(l0))+105)) = b(L)
	N = i(*B(p.Add(a, v(u(l0))+98)))
	if u(n) < u((N+9)&255) {
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	if O != 0 {
		goto c
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 108, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+112)) = R
c:
	return h
a:
	return 0
e:
	w = Fn52150(m, e, 8)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		d = w
		goto f
	}
	m.ExcPending = 0
	m.G0 = o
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
	j = c
	goto j
}
func Fn13897(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, x, c, d, f, y, z, e, n, A, o, q, C, r, D, E i
	var h, s, t, F, g, G, H, K, L, N, O, P, Q, w, R, l i
	var S j
	k = 0
	x = m.G0
	c = x - 80
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 300, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 603, 1))) = b(k)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 616, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if y == 6 {
		l = k
		goto c
	}
	z = m.G0
	e = z - 16
	m.G0 = e
	n = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 932, 4)))
	if o == 0 {
		h = n
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if q == 0 {
		h = n
		goto b
	}
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))) = b(C)
	*I(p.Add(a, v(u(e))+8)) = e + 15
	Fn25735(m, f, e+8)
	a = m.M
	r = 1
	D = i(*B(p.Add(a, v(u(e))+15)))
	if D != r {
		h = r
		goto b
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 400, 1))))
	h = base.B2i32(E&8 == 0)
b:
	m.G0 = e + 16
	if h == 0 {
		l = k
		goto c
	}
	s = *I(p.Add(a, v(u(l0))+1024))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 76, 4)))
	*I(p.Add(a, v(u(s))+76)) = l1
	Fn13898(m, f, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = g
	*J(p.Add(a, v(u(c))+60)) = 0
	G = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(c))+56)) = G
	*I(p.Add(a, v(u(c))+52)) = g
	*I(p.Add(a, v(u(c))+48)) = g
	*B(p.Add(a, v(u(c))+47)) = b(g)
	*B(p.Add(a, v(u(c))+46)) = b(g)
	*I(p.Add(a, v(u(c))+20)) = d
	*I(p.Add(a, v(u(c))+16)) = l1
	*I(p.Add(a, v(u(c))+12)) = l0
	*I(p.Add(a, v(u(c))+40)) = c + 46
	*I(p.Add(a, v(u(c))+36)) = c + 47
	*I(p.Add(a, v(u(c))+32)) = c + 48
	*I(p.Add(a, v(u(c))+28)) = c + 52
	*I(p.Add(a, v(u(c))+24)) = c + 56
	Fn13899(m, f, d, c+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = i(*B(p.Add(a, v(u(c))+47)))
	if K != 0 {
		w = 1
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = l0
	*I(p.Add(a, v(u(c))+72)) = d
	*I(p.Add(a, v(u(c))+16)) = c + 72
	*I(p.Add(a, v(u(c))+12)) = c + 76
	Fn13900(m, f, d, c+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn25671(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	w = N
d:
	R = *I(p.Add(a, v(u(l0))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 76, 4))) = t
	l = w
c:
	m.G0 = c + 80
	return l
a:
	P = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 76, 4))) = t
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
	return 0
}
func Fn14714(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, A, f, C, n, o, D, E, F, G, H, g, K, L, N i
	var O, P, Q, R, h, q, r, b, c, S, d, T, V, s, W, k i
	var t i
	var X, w, l, x, e j
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if y&1 != 0 {
		X = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = X
		return 0
	}
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 476, 4)))
	f = m.T0[A].(func(*base.Module, i, i) i)(m, l0, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = n
	if f != 0 {
		goto g
	}
	o = 2
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4))) = o
	if f != 0 {
		h = f
		x = 0
		goto c
	}
	w = -1
	D = *I(p.Add(a, v(u(l0))+8))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 44, 4)))
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, E, i(6288), 4)))))
	if F != 0 {
		r = 0
		goto d
	}
	l = 0
e:
	G = *I(p.Add(a, v(u(l0))+8))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 56, 4)))
	g = Fn14704(m, l0, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g != 134 {
		goto i
	}
	L = *I(p.Add(a, v(u(l0))+8))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 44, 4)))
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, N, i(6288), 4)))))
	if O == 0 {
		goto e
	}
	b = 0
	e = w
	c = 134
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = e
	S = *I(p.Add(a, v(u(l0))+288))
	if S != 0 {
		goto j
	}
	k = 0
f:
	if b != 0 {
		goto k
	}
	t = c
l:
	return t
a:
	return 0
g:
	o = n
	goto h
d:
	b = r
	e = w
	c = 0
	goto b
c:
	q = 137
	if h != q {
		goto m
	}
	b = 1
	e = x
	c = q
	goto b
n:
	r = 0
	goto d
i:
	if g != 0 {
		h = g
		x = l
		goto c
	}
	P = *I(p.Add(a, v(u(l0))+8))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 44, 4)))
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q, i(6288), 4)))))
	if R == 0 {
		l = l + 1
		goto e
	}
	goto n
m:
	b = 0
	e = -1
	c = h
	goto b
j:
	d = 0
	*I(p.Add(a, v(u(l0))+260)) = d
	*I(p.Add(a, v(u(l0))+288)) = d
	*I(p.Add(a, v(u(l0))+220)) = d
	T = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 480, 4)))
	s = m.T0[V].(func(*base.Module, i) i)(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if s == 0 {
		k = d
		goto f
	}
	*J(p.Add(a, u(l1))) = -1
	k = s
	goto f
k:
	t = k
	goto l
}
func Fn14715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, D, o, E, F, q, G, r, s, t, H, K, L, N, g, O i
	var P, Q, R, S, T, V, w, c, x, d, e, h, W, y, X, k i
	var z i
	var Y, A, l, n, f j
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if C&1 != 0 {
		Y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = Y
		return 0
	}
	D = *I(p.Add(a, v(u(l0))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 56, 4)))
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 468, 4)))
	q = m.T0[F].(func(*base.Module, i, i, i) i)(m, l0, l2, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if q == 0 {
		goto g
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = r
	*B(p.Add(a, v(u(l0))+177)) = b(r)
	c = q
	n = 0
c:
	x = 137
	if c != x {
		goto h
	}
	d = x
	e = 1
	f = n
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = f
	h = 0
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4)))
	if W == h {
		k = h
		goto d
	}
	y = Fn14703(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if y == 0 {
		k = h
		goto d
	}
	*J(p.Add(a, u(l1))) = -1
	k = y
d:
	if e != 0 {
		goto i
	}
	z = d
j:
	return z
g:
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = s
	*B(p.Add(a, v(u(l0))+177)) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4))) = 1
	t = Fn14716(m, l0, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if t != 0 {
		c = t
		n = 0
		goto c
	}
	A = -1
	K = *I(p.Add(a, v(u(l0))+8))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 44, 4)))
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, L, i(6288), 4)))))
	if N != 0 {
		w = 0
		goto e
	}
	l = 1
f:
	g = Fn14717(m, l0, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if g != 134 {
		goto k
	}
	P = *I(p.Add(a, v(u(l0))+8))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 44, 4)))
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q, i(6288), 4)))))
	if R == 0 {
		goto f
	}
	d = 134
	e = 0
	f = A
	goto b
a:
	return 0
e:
	d = 0
	e = w
	f = A
	goto b
l:
	w = 0
	goto e
k:
	if g != 0 {
		c = g
		n = l
		goto c
	}
	S = *I(p.Add(a, v(u(l0))+8))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 44, 4)))
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, T, i(6288), 4)))))
	if V == 0 {
		l = l + 1
		goto f
	}
	goto l
h:
	d = c
	e = 0
	f = -1
	goto b
i:
	z = k
	goto j
}
func Fn15038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, h, k, e, z, l, A, g, C, n, d, f, c, D, o i
	var E, F, G, J, K, L, N, O, P, q, Q, R, S, T, W, X i
	var Y, r, s, Z, aa, ab, ac, ad, ae, af, ag, t, ah, ai, aj, w i
	var ak j
	_, _, _, _, _, _, _, _ = F, J, O, R, S, af, ai, aj
	x = Fn14988(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		w = 1
		goto f
	}
	h = l1 + 6
g:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	switch k {
	case 0:
		e = 124
		goto a
	case 1:
		goto l
	default:
	}
	switch k + -9 {
	case 0:
		goto m
	default:
	case 4:
		goto n
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	g = Fn52062(m, 17821624, l, h, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if 1 < u(g) {
		d = g
		f = 1
		goto h
	}
	n = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(8), 4))), u(n))
	d = g
	f = n
h:
	switch d {
	case 0:
		goto i
	case 1:
		goto o
	default:
	}
	c = d + 396
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if D&15 != 0 {
		goto p
	}
	o = 0
	E = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(o), base.Ui32(i(10))))
	if E == o {
		goto q
	}
p:
	F = Fn9547(m, c, 0)
	a = m.M
q:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 468, 4)))
	*I(p.Add(a, v(u(d))+468)) = G + 1
	J = Fn9550(m, c)
	a = m.M
	ak = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(528), 8)))))
	if ak&4611686018427387904 == 0 {
		goto r
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))))
	if K != 1 {
		goto s
	}
	L = 0
	*B(p.Add(a, v(u(c))+80)) = b(L)
	N = *I(p.Add(a, v(u(c))+76))
	if N != 0 {
		goto j
	}
c:
	S = Fn9550(m, c)
	a = m.M
	if f == 0 {
		goto g
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	W = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, T, i(8), 4))), u(W))
	goto g
f:
	return w
b:
	return 0
o:
	w = 1
	goto f
i:
	return 0
r:
	if f == 0 {
		goto t
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	Y = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, X, i(8), 4))), u(Y))
t:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 492, 4)))
	if r == 0 {
		goto k
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	if s == 0 {
		goto k
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	m.T0[aa].(func(*base.Module, i, i))(m, l2, s)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
k:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))))
	if ac != 1 {
		goto u
	}
	ad = 0
	*B(p.Add(a, v(u(c))+80)) = b(ad)
	ae = *I(p.Add(a, v(u(c))+76))
	if ae != 0 {
		goto d
	}
e:
	aj = Fn9550(m, c)
	a = m.M
	goto i
a:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 17821624, 4)))
	d = z
	f = 0
	goto h
l:
	e = 136
	goto a
n:
	e = 132
	goto a
m:
	e = 128
	goto a
j:
	R = Fn9517(m, d+420)
	a = m.M
	goto c
s:
	O = Fn9546(m, c)
	a = m.M
	P = *I(p.Add(a, v(u(c))+72))
	q = P + -1
	*I(p.Add(a, v(u(c))+72)) = q
	if q != 0 {
		goto c
	}
	Q = *I(p.Add(a, v(u(c))+76))
	if Q == 0 {
		goto c
	}
	goto j
d:
	ai = Fn9517(m, d+420)
	a = m.M
	goto e
u:
	af = Fn9546(m, c)
	a = m.M
	ag = *I(p.Add(a, v(u(c))+72))
	t = ag + -1
	*I(p.Add(a, v(u(c))+72)) = t
	if t != 0 {
		goto e
	}
	ah = *I(p.Add(a, v(u(c))+76))
	if ah == 0 {
		goto e
	}
	goto d
	goto d
}
func Fn15053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, w f
	var R, c, x, y, z, S, T, b, A, U, e, V, C, D, g, j i
	var h, d, W, k, E, G, l, X, n, o, q, J, K, L, N, O i
	var r, s, P, Q i
	t = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	R = *I(p.Add(a, v(u(l0))+12))
	w = base.F32_convert_i32_u(R + 1)
	c = *I(p.Add(a, v(u(l0))+4))
	if c == 0 {
		goto f
	}
	if base.F32_lt(base.F32_mul(t, base.F32_convert_i32_u(c)), w) == 0 {
		b = c
		goto g
	}
f:
	x = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	y = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(w, t)))
	if u(y) < u(x) {
		goto h
	}
	z = y
i:
	Fn15013(m, l0, z)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto j
	}
	T = *I(p.Add(a, v(u(l0))+4))
	b = T
g:
	A = base.I32_popcnt(b)
	if 1 < u(A) {
		goto k
	}
	e = (b + -1) & l1
a:
	V = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(V+e<<2)), 0, 4)))
	if C != 0 {
		goto l
	}
	return 0
h:
	z = x
	goto i
j:
	return 0
k:
	if u(l1) < u(b) {
		e = l1
		goto a
	}
	U = base.I32_rem_u_s(l1, b)
	e = U
	goto a
l:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = 0
	j = C
m:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if h == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if 1 < u(A) {
		goto n
	}
	k = d & (b + -1)
c:
	if k != e {
		goto b
	}
	E = 0
	if d != l1 {
		s = E
		goto d
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))))
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 2))))
	if l != X {
		s = E
		goto d
	}
	n = 0
	if l == n {
		r = n
		goto e
	}
	o = G + 6
	q = D + 6
	J = l
o:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if K != L {
		goto p
	}
	N = 1
	O = J + -1
	if O != 0 {
		o = o + N
		q = q + N
		J = O
		goto o
	}
	r = n
e:
	s = base.B2i32(r == 0)
d:
	P = 1
	Q = base.B2i32(s != g&P)
	if g&Q != P {
		g = g | Q
		j = h
		goto m
	}
b:
	return j
n:
	if u(d) < u(b) {
		k = d
		goto c
	}
	W = base.I32_rem_u_s(d, b)
	k = W
	goto c
p:
	r = K - L
	goto e
}
func Fn15086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, f, Y, Z, aa, ab, c, ac, ad, ae, C, D, e, E, af, ag i
	var q, ah, N, ai, O, aj, r, ak, P, al, Q, am, an, ao, h, g i
	var R, ap, l, s, t, d, w, aq, n, T, U, ar, o, V, x, as i
	var F, y, at, G, au, H, K, z, av, A, aw, L, W, ax, ay, az i
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR i
	var aS j
	_, _ = ah, ak
	X = m.G0
	f = X - 64
	m.G0 = f
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	c = Fn15509(m, f+28, Y, Z, aa, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 17822320, 4)))
	Fn15089(m, f+8, ad, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	D = *I(p.Add(a, v(u(f))+8))
	e = D
	E = 0
j:
	if e == C {
		goto c
	}
	if E&1 != 0 {
		goto c
	}
	if l3 == 0 {
		goto k
	}
	Fn15063(m, l3, e+44)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
k:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 67, 1))))
	ah = base.B2i32(q < 0)
	if q < 0 {
		goto l
	}
	N = q
m:
	ai = *I(p.Add(a, v(u(e))+56))
	if q < 0 {
		goto n
	}
	O = e + 56
o:
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = base.I64_extend_i32_u(N)<<32 | base.I64_extend_i32_u(O)
	aj = *I(p.Add(a, v(u(e))+48))
	r = i(*S(p.Add(a, v(u(e))+55)))
	ak = base.B2i32(r < 0)
	if r < 0 {
		goto p
	}
	P = r
q:
	al = *I(p.Add(a, v(u(e))+44))
	if r < 0 {
		goto r
	}
	Q = e + 44
s:
	*J(p.Add(a, v(u(f))+8)) = base.I64_extend_i32_u(P)<<32 | base.I64_extend_i32_u(Q)
	am = Fn16263(m, l0, l1, l2, f+8, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, u(e)))
	e = ao
	E = am
	goto j
b:
	return 0
a:
	aI = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < aJ {
		goto t
	}
	aK = *I(p.Add(a, v(u(c))+24))
	aL = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
t:
	aM = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < aM {
		goto u
	}
	aN = *I(p.Add(a, v(u(c))+12))
	aO = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aN, aO&2147483647)
	a = m.M
u:
	aP = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aP {
		goto v
	}
	aQ = *I(p.Add(a, u(c)))
	aR = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aQ, aR&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto b
c:
	if D == C {
		goto w
	}
	h = *I(p.Add(a, k[4]))
	g = D
x:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ap = m.G0
	l = ap - 16
	m.G0 = l
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	t = *I(p.Add(a, u(g)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	w = base.I32_popcnt(d)
	if 1 < u(w) {
		goto y
	}
	n = (d + -1) & s
d:
	T = *I(p.Add(a, u(h)))
	U = T + n<<2
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	o = ar
z:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if V != g {
		o = V
		goto z
	}
	if o == h+8 {
		goto A
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if 1 < u(w) {
		goto B
	}
	F = x & (d + -1)
e:
	if F == n {
		H = t
		goto C
	}
A:
	if t == 0 {
		goto D
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if 1 < u(w) {
		goto E
	}
	G = y & (d + -1)
f:
	if G == n {
		K = t
		goto g
	}
D:
	*I(p.Add(a, u(U))) = 0
	au = *I(p.Add(a, u(g)))
	H = au
C:
	if H != 0 {
		K = H
		goto g
	}
	L = 0
h:
	*I(p.Add(a, u(o))) = L
	W = 0
	*I(p.Add(a, u(g))) = W
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	*I(p.Add(a, v(u(h))+12)) = ax + -1
	ay = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))) = b(ay)
	*I(p.Add(a, v(u(l))+8)) = h
	*I(p.Add(a, v(u(l))+4)) = W
	Fn15106(m, l+8, g)
	a = m.M
	m.G0 = l + 16
	if R != C {
		g = R
		goto x
	}
w:
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < az {
		goto F
	}
	aA = *I(p.Add(a, v(u(c))+24))
	aB = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
F:
	aC = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < aC {
		goto G
	}
	aD = *I(p.Add(a, v(u(c))+12))
	aE = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aD, aE&2147483647)
	a = m.M
G:
	aF = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aF {
		goto H
	}
	aG = *I(p.Add(a, u(c)))
	aH = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
H:
	m.G0 = f + 64
	return E & 1
l:
	N = ag
	goto m
n:
	O = ai
	goto o
p:
	P = aj
	goto q
r:
	Q = al
	goto s
y:
	if u(s) < u(d) {
		n = s
		goto d
	}
	aq = base.I32_rem_u_s(s, d)
	n = aq
	goto d
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if 1 < u(w) {
		goto I
	}
	A = z & (d + -1)
i:
	if A == n {
		L = K
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T+A<<2)), 0, 4))) = o
	aw = *I(p.Add(a, u(g)))
	L = aw
	goto h
B:
	if u(x) < u(d) {
		F = x
		goto e
	}
	as = base.I32_rem_u_s(x, d)
	F = as
	goto e
E:
	if u(y) < u(d) {
		G = y
		goto f
	}
	at = base.I32_rem_u_s(y, d)
	G = at
	goto f
I:
	if u(z) < u(d) {
		A = z
		goto i
	}
	av = base.I32_rem_u_s(z, d)
	A = av
	goto i
}
func Fn15261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var f, a, d, g, h, k, l, n, o, q, r, s, t, w, e, x i
	var y, z, A i
	var C, D, E, F, G, H, K, L, N j
	f = m.G0
	a = f - 80
	m.G0 = a
	d = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 72, 1))) = b(d)
	*I(p.Add(c, v(u(a))+68)) = 1
	g = m.G1
	h = *I(p.Add(c, base.MemoryEA(m, v(u(g+384)), 0, 4)))
	*I(p.Add(c, v(u(a))+64)) = h
	k = Fn15792(m, a+64, 0)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		e = d
		goto c
	}
	C = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(c, v(u(a))+56)) = C
	D = *J(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(c, v(u(a))+48)) = D
	E = *J(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(c, v(u(a))+40)) = E
	F = *J(p.Add(c, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(c, v(u(a))+32)) = F
	G = *J(p.Add(c, v(u(a))+56))
	*J(p.Add(c, v(u(a))+24)) = G
	H = *J(p.Add(c, v(u(a))+48))
	*J(p.Add(c, v(u(a))+16)) = H
	K = *J(p.Add(c, v(u(a))+40))
	*J(p.Add(c, v(u(a))+8)) = K
	L = *J(p.Add(c, v(u(a))+32))
	*J(p.Add(c, u(a))) = L
	n = Fn15247(m, a+24, a+16, a+8, a)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
c:
	x = i(*B(p.Add(c, v(u(a))+72)))
	if x != 1 {
		goto d
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 76, 4))) = 9969724
	y = *I(p.Add(c, v(u(a))+64))
	Fn15035(m, y+776, a+76)
	c = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
d:
	m.G0 = a + 80
	return e
a:
	q = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	r = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 72, 1))))
	if r != 1 {
		goto f
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 76, 4))) = 9969724
	s = *I(p.Add(c, v(u(a))+64))
	Fn15035(m, s+776, a+76)
	c = m.M
	t = m.ExcPending
	if t != 0 {
		goto g
	}
f:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
b:
	return 0
g:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	c = m.M
	w = m.ExcPending
	if w != 0 {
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
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dH, dI, bM, bN, bO, dJ, b, D, E, bP, dK, aK, bQ, F, aL, aM i
	var dL, bR, G, H, bS, dM, dN, bT, aN, dO, aO, bU, bV, aP, aQ, aR i
	var k, K, bW, bX, dP, L, N, bY, bZ, b0, b1, dQ, b2, w, dR, dS i
	var b3, b4, b5, dT, c, O, P, b6, dU, aS, b7, Q, aT, aU, dV, b8 i
	var R, S, b9, dW, dX, ca, aV, dY, aW, cb, cc, aX, aY, aZ, l, T i
	var cd, ce, dZ, U, V, cf, cg, ch, ci, d0, cj, n, d1, d2, d3, d4 i
	var ck, cl, cm, d5, d, W, X, cn, d6, a0, co, Y, a1, a2, d7, cp i
	var Z, aa, cq, d8, d9, cr, a3, ea, a4, cs, ct, a5, a6, a7, o, ab i
	var cu, cv, eb, ac, ad, cw, cx, cy, cz, ec, cA, x, ed, ee, a8, ef i
	var eg, eh, cB, cC, cD, ei, e, ae, af, cE, ej, a9, cF, ag, ba, bb i
	var ek, cG, ah, ai, cH, el, em, cI, bc, en, bd, cJ, cK, be, bf, bg i
	var q, aj, cL, cM, eo, ak, al, cN, cO, cP, cQ, ep, cR, y, eq, er i
	var es, et, cS, cT, cU, eu, f, am, an, cV, ev, bh, cW, ao, bi, bj i
	var ew, cX, ap, aq, cY, ex, ey, cZ, bk, ez, bl, c0, c1, bm, bn, bo i
	var r, ar, c2, c3, eA, as, at, c4, c5, c6, c7, eB, c8, z, eC, eD i
	var eE, eF, c9, da, db, eG, g, au, av, dc, eH, bp, dd, aw, bq, br i
	var eI, de, ax, ay, df, eJ, eK, dg, bs, eL, bt, dh, di, bu, bv, bw i
	var s, az, dj, dk, eM, aA, aB, dl, dm, dn, do, eN, dp, A, eO, eP i
	var eQ, eR, dq, dr, ds, eS, h, aC, aD, dt, eT, bx, du, aE, by, bz i
	var eU, dv, aF, aG, dw, eV, eW, dx, bA, eX, bB, dy, dz, bC, bD, bE i
	var t, aH, dA, dB, eY, aI, aJ, dC, dD, dE, dF, eZ, dG, C, e0, e1 i
	var bF, bG, bH, bI, bJ, bK, bL j
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bM = 4
	bN = dI + bM
	bO = dH + bM
	dJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 1))))
	bF = *J(p.Add(a, u(l4)))
	if v(bF) < 4294967296 {
		bZ = bO
		b0 = bN
		goto x
	}
	b = base.I32_wrap_i64(bF) + 16
	D = bO
	E = bN
	bP = base.I32_wrap_i64(j(v(bF)>>32)) * 20
y:
	dK = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+2)), 0, 1))))
	if dK != 1 {
		G = D
		H = E
		goto j
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if aK != bQ {
		goto z
	}
	F = 1
	aL = E + F
	aM = D + F
	if u(F) < u((aK+F)&255) {
		G = aM
		H = aL
		goto j
	}
	dL = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+1)), 0, 1))))
	if dL != 0 {
		L = aM
		N = aL
		goto k
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	L = aM + bR
	N = aL + bR
k:
	bY = bP + -20
	if bY != 0 {
		b = b + 20
		D = L
		E = N
		bP = bY
		goto y
	}
	bZ = L
	b0 = N
x:
	b1 = 0
	if dJ&1 == b1 {
		b2 = b1
		goto A
	}
	dQ = Fn9463(m, bZ, b0, 8)
	a = m.M
	b2 = i(u(dQ) >> 31)
A:
	w = b2
b:
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	dS = *I(p.Add(a, u(l1)))
	b3 = 4
	b4 = dS + b3
	b5 = dR + b3
	dT = i(*B(p.Add(a, v(u(l4))+8)))
	bG = *J(p.Add(a, u(l4)))
	if v(bG) < 4294967296 {
		cg = b5
		ch = b4
		goto B
	}
	c = base.I32_wrap_i64(bG) + 16
	O = b5
	P = b4
	b6 = base.I32_wrap_i64(j(v(bG)>>32)) * 20
C:
	dU = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+2)), 0, 1))))
	if dU != 1 {
		R = O
		S = P
		goto l
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if aS != b7 {
		goto D
	}
	Q = 1
	aT = P + Q
	aU = O + Q
	if u(Q) < u((aS+Q)&255) {
		R = aU
		S = aT
		goto l
	}
	dV = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+1)), 0, 1))))
	if dV != 0 {
		U = aU
		V = aT
		goto m
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 4)))
	U = aU + b8
	V = aT + b8
m:
	cf = b6 + -20
	if cf != 0 {
		c = c + 20
		O = U
		P = V
		b6 = cf
		goto C
	}
	cg = U
	ch = V
B:
	ci = 0
	if dT&1 == ci {
		cj = ci
		goto E
	}
	d0 = Fn9463(m, cg, ch, 8)
	a = m.M
	cj = i(u(d0) >> 31)
E:
	n = cj
c:
	if w != 0 {
		goto F
	}
	if n == 0 {
		goto a
	}
	d1 = *I(p.Add(a, u(l1)))
	d2 = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = d2
	*I(p.Add(a, u(l2))) = d1
	d3 = *I(p.Add(a, u(l1)))
	d4 = *I(p.Add(a, u(l0)))
	ck = 4
	cl = d4 + ck
	cm = d3 + ck
	d5 = i(*B(p.Add(a, v(u(l4))+8)))
	bH = *J(p.Add(a, u(l4)))
	if v(bH) < 4294967296 {
		cx = cm
		cy = cl
		goto G
	}
	d = base.I32_wrap_i64(bH) + 16
	W = cm
	X = cl
	cn = base.I32_wrap_i64(j(v(bH)>>32)) * 20
H:
	d6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+2)), 0, 1))))
	if d6 != 1 {
		Z = W
		aa = X
		goto n
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if a0 != co {
		goto I
	}
	Y = 1
	a1 = X + Y
	a2 = W + Y
	if u(Y) < u((a0+Y)&255) {
		Z = a2
		aa = a1
		goto n
	}
	d7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+1)), 0, 1))))
	if d7 != 0 {
		ac = a2
		ad = a1
		goto o
	}
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(d+-12)), 0, 4)))
	ac = a2 + cp
	ad = a1 + cp
o:
	cw = cn + -20
	if cw != 0 {
		d = d + 20
		W = ac
		X = ad
		cn = cw
		goto H
	}
	cx = ac
	cy = ad
G:
	cz = 0
	if d5&1 == cz {
		cA = cz
		goto J
	}
	ec = Fn9463(m, cx, cy, 8)
	a = m.M
	cA = i(u(ec) >> 31)
J:
	x = cA
d:
	if x == 0 {
		goto a
	}
	ed = *I(p.Add(a, u(l0)))
	ee = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = ee
	*I(p.Add(a, u(l1))) = ed
a:
	es = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	et = *I(p.Add(a, u(l2)))
	cS = 4
	cT = et + cS
	cU = es + cS
	eu = i(*B(p.Add(a, v(u(l4))+8)))
	bJ = *J(p.Add(a, u(l4)))
	if v(bJ) < 4294967296 {
		c5 = cU
		c6 = cT
		goto K
	}
	f = base.I32_wrap_i64(bJ) + 16
	am = cU
	an = cT
	cV = base.I32_wrap_i64(j(v(bJ)>>32)) * 20
L:
	ev = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+2)), 0, 1))))
	if ev != 1 {
		ap = am
		aq = an
		goto p
	}
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	cW = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	if bh != cW {
		goto M
	}
	ao = 1
	bi = an + ao
	bj = am + ao
	if u(ao) < u((bh+ao)&255) {
		ap = bj
		aq = bi
		goto p
	}
	ew = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+1)), 0, 1))))
	if ew != 0 {
		as = bj
		at = bi
		goto q
	}
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(f+-12)), 0, 4)))
	as = bj + cX
	at = bi + cX
q:
	c4 = cV + -20
	if c4 != 0 {
		f = f + 20
		am = as
		an = at
		cV = c4
		goto L
	}
	c5 = as
	c6 = at
K:
	c7 = 0
	if eu&1 == c7 {
		c8 = c7
		goto N
	}
	eB = Fn9463(m, c5, c6, 8)
	a = m.M
	c8 = i(u(eB) >> 31)
N:
	z = c8
e:
	if z == 0 {
		goto i
	}
	eC = *I(p.Add(a, u(l2)))
	eD = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = eD
	*I(p.Add(a, u(l3))) = eC
	eE = *I(p.Add(a, u(l2)))
	eF = *I(p.Add(a, u(l1)))
	c9 = 4
	da = eF + c9
	db = eE + c9
	eG = i(*B(p.Add(a, v(u(l4))+8)))
	bK = *J(p.Add(a, u(l4)))
	if v(bK) < 4294967296 {
		dm = db
		dn = da
		goto O
	}
	g = base.I32_wrap_i64(bK) + 16
	au = db
	av = da
	dc = base.I32_wrap_i64(j(v(bK)>>32)) * 20
P:
	eH = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+2)), 0, 1))))
	if eH != 1 {
		ax = au
		ay = av
		goto r
	}
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if bp != dd {
		goto Q
	}
	aw = 1
	bq = av + aw
	br = au + aw
	if u(aw) < u((bp+aw)&255) {
		ax = br
		ay = bq
		goto r
	}
	eI = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+1)), 0, 1))))
	if eI != 0 {
		aA = br
		aB = bq
		goto s
	}
	de = *I(p.Add(a, base.MemoryEA(m, v(u(g+-12)), 0, 4)))
	aA = br + de
	aB = bq + de
s:
	dl = dc + -20
	if dl != 0 {
		g = g + 20
		au = aA
		av = aB
		dc = dl
		goto P
	}
	dm = aA
	dn = aB
O:
	do = 0
	if eG&1 == do {
		dp = do
		goto R
	}
	eN = Fn9463(m, dm, dn, 8)
	a = m.M
	dp = i(u(eN) >> 31)
R:
	A = dp
f:
	if A == 0 {
		goto i
	}
	eO = *I(p.Add(a, u(l1)))
	eP = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = eP
	*I(p.Add(a, u(l2))) = eO
	eQ = *I(p.Add(a, u(l1)))
	eR = *I(p.Add(a, u(l0)))
	dq = 4
	dr = eR + dq
	ds = eQ + dq
	eS = i(*B(p.Add(a, v(u(l4))+8)))
	bL = *J(p.Add(a, u(l4)))
	if v(bL) < 4294967296 {
		dD = ds
		dE = dr
		goto S
	}
	h = base.I32_wrap_i64(bL) + 16
	aC = ds
	aD = dr
	dt = base.I32_wrap_i64(j(v(bL)>>32)) * 20
T:
	eT = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+2)), 0, 1))))
	if eT != 1 {
		aF = aC
		aG = aD
		goto t
	}
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	du = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))))
	if bx != du {
		goto U
	}
	aE = 1
	by = aD + aE
	bz = aC + aE
	if u(aE) < u((bx+aE)&255) {
		aF = bz
		aG = by
		goto t
	}
	eU = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+1)), 0, 1))))
	if eU != 0 {
		aI = bz
		aJ = by
		goto u
	}
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(h+-12)), 0, 4)))
	aI = bz + dv
	aJ = by + dv
u:
	dC = dt + -20
	if dC != 0 {
		h = h + 20
		aC = aI
		aD = aJ
		dt = dC
		goto T
	}
	dD = aI
	dE = aJ
S:
	dF = 0
	if eS&1 == dF {
		dG = dF
		goto V
	}
	eZ = Fn9463(m, dD, dE, 8)
	a = m.M
	dG = i(u(eZ) >> 31)
V:
	C = dG
g:
	if C == 0 {
		goto i
	}
	e0 = *I(p.Add(a, u(l0)))
	e1 = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = e1
	*I(p.Add(a, u(l1))) = e0
i:
	return
W:
	L = aQ + k
	N = aR + k
	goto k
z:
	w = base.B2i32(u(aK) < u(bQ))
	goto b
j:
	bS = 1
	dM = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+bS)), 0, 1))))
	if dM != bS {
		goto X
	}
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	bT = -4
	aN = dN + bT
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aO = dO + bT
	if u(aN) < u(aO) {
		goto Y
	}
	bU = aO
Z:
	bV = 4
	aQ = G + bV
	aR = H + bV
	k = aO
	K = aN
	bW = bU
aa:
	bX = Fn9463(m, aQ, aR, bW)
	a = m.M
	if bX == 0 {
		goto ab
	}
	w = i(u(bX) >> 31)
	goto b
X:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	aQ = G
	aR = H
	k = aP
	K = aP
	bW = aP
	goto aa
Y:
	bU = aN
	goto Z
ab:
	if k == K {
		goto W
	}
	dP = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if dP == 1 {
		w = base.B2i32(u(K) < u(k))
		goto b
	}
	w = base.B2i32(u(k) < u(K))
	goto b
ac:
	U = aY + l
	V = aZ + l
	goto m
D:
	n = base.B2i32(u(aS) < u(b7))
	goto c
l:
	b9 = 1
	dW = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+b9)), 0, 1))))
	if dW != b9 {
		goto ad
	}
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	ca = -4
	aV = dX + ca
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aW = dY + ca
	if u(aV) < u(aW) {
		goto ae
	}
	cb = aW
af:
	cc = 4
	aY = R + cc
	aZ = S + cc
	l = aW
	T = aV
	cd = cb
ag:
	ce = Fn9463(m, aY, aZ, cd)
	a = m.M
	if ce == 0 {
		goto ah
	}
	n = i(u(ce) >> 31)
	goto c
ad:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 4)))
	aY = R
	aZ = S
	l = aX
	T = aX
	cd = aX
	goto ag
ae:
	cb = aV
	goto af
ah:
	if l == T {
		goto ac
	}
	dZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if dZ == 1 {
		n = base.B2i32(u(T) < u(l))
		goto c
	}
	n = base.B2i32(u(l) < u(T))
	goto c
F:
	a8 = *I(p.Add(a, u(l0)))
	if n == 0 {
		goto ai
	}
	ef = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l0))) = ef
	*I(p.Add(a, u(l2))) = a8
	goto a
aj:
	ac = a6 + o
	ad = a7 + o
	goto o
I:
	x = base.B2i32(u(a0) < u(co))
	goto d
n:
	cq = 1
	d8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+cq)), 0, 1))))
	if d8 != cq {
		goto ak
	}
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	cr = -4
	a3 = d9 + cr
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	a4 = ea + cr
	if u(a3) < u(a4) {
		goto al
	}
	cs = a4
am:
	ct = 4
	a6 = Z + ct
	a7 = aa + ct
	o = a4
	ab = a3
	cu = cs
an:
	cv = Fn9463(m, a6, a7, cu)
	a = m.M
	if cv == 0 {
		goto ao
	}
	x = i(u(cv) >> 31)
	goto d
ak:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(d+-12)), 0, 4)))
	a6 = Z
	a7 = aa
	o = a5
	ab = a5
	cu = a5
	goto an
al:
	cs = a3
	goto am
ao:
	if o == ab {
		goto aj
	}
	eb = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if eb == 1 {
		x = base.B2i32(u(ab) < u(o))
		goto d
	}
	x = base.B2i32(u(o) < u(ab))
	goto d
ai:
	eg = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = eg
	*I(p.Add(a, u(l1))) = a8
	eh = *I(p.Add(a, u(l2)))
	cB = 4
	cC = a8 + cB
	cD = eh + cB
	ei = i(*B(p.Add(a, v(u(l4))+8)))
	bI = *J(p.Add(a, u(l4)))
	if v(bI) < 4294967296 {
		cO = cD
		cP = cC
		goto ap
	}
	e = base.I32_wrap_i64(bI) + 16
	ae = cD
	af = cC
	cE = base.I32_wrap_i64(j(v(bI)>>32)) * 20
aq:
	ej = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+2)), 0, 1))))
	if ej != 1 {
		ah = ae
		ai = af
		goto v
	}
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	if a9 != cF {
		goto ar
	}
	ag = 1
	ba = af + ag
	bb = ae + ag
	if u(ag) < u((a9+ag)&255) {
		ah = bb
		ai = ba
		goto v
	}
	ek = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+1)), 0, 1))))
	if ek != 0 {
		ak = bb
		al = ba
		goto w
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(e+-12)), 0, 4)))
	ak = bb + cG
	al = ba + cG
w:
	cN = cE + -20
	if cN != 0 {
		e = e + 20
		ae = ak
		af = al
		cE = cN
		goto aq
	}
	cO = ak
	cP = al
ap:
	cQ = 0
	if ei&1 == cQ {
		cR = cQ
		goto as
	}
	ep = Fn9463(m, cO, cP, 8)
	a = m.M
	cR = i(u(ep) >> 31)
as:
	y = cR
h:
	if y == 0 {
		goto a
	}
	eq = *I(p.Add(a, u(l1)))
	er = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = er
	*I(p.Add(a, u(l2))) = eq
	goto a
at:
	ak = bf + q
	al = bg + q
	goto w
ar:
	y = base.B2i32(u(a9) < u(cF))
	goto h
v:
	cH = 1
	el = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+cH)), 0, 1))))
	if el != cH {
		goto au
	}
	em = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	cI = -4
	bc = em + cI
	en = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bd = en + cI
	if u(bc) < u(bd) {
		goto av
	}
	cJ = bd
aw:
	cK = 4
	bf = ah + cK
	bg = ai + cK
	q = bd
	aj = bc
	cL = cJ
ax:
	cM = Fn9463(m, bf, bg, cL)
	a = m.M
	if cM == 0 {
		goto ay
	}
	y = i(u(cM) >> 31)
	goto h
au:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(e+-12)), 0, 4)))
	bf = ah
	bg = ai
	q = be
	aj = be
	cL = be
	goto ax
av:
	cJ = bc
	goto aw
ay:
	if q == aj {
		goto at
	}
	eo = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if eo == 1 {
		y = base.B2i32(u(aj) < u(q))
		goto h
	}
	y = base.B2i32(u(q) < u(aj))
	goto h
az:
	as = bn + r
	at = bo + r
	goto q
M:
	z = base.B2i32(u(bh) < u(cW))
	goto e
p:
	cY = 1
	ex = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+cY)), 0, 1))))
	if ex != cY {
		goto aA
	}
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	cZ = -4
	bk = ey + cZ
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	bl = ez + cZ
	if u(bk) < u(bl) {
		goto aB
	}
	c0 = bl
aC:
	c1 = 4
	bn = ap + c1
	bo = aq + c1
	r = bl
	ar = bk
	c2 = c0
aD:
	c3 = Fn9463(m, bn, bo, c2)
	a = m.M
	if c3 == 0 {
		goto aE
	}
	z = i(u(c3) >> 31)
	goto e
aA:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(f+-12)), 0, 4)))
	bn = ap
	bo = aq
	r = bm
	ar = bm
	c2 = bm
	goto aD
aB:
	c0 = bk
	goto aC
aE:
	if r == ar {
		goto az
	}
	eA = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if eA == 1 {
		z = base.B2i32(u(ar) < u(r))
		goto e
	}
	z = base.B2i32(u(r) < u(ar))
	goto e
aF:
	aA = bv + s
	aB = bw + s
	goto s
Q:
	A = base.B2i32(u(bp) < u(dd))
	goto f
r:
	df = 1
	eJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+df)), 0, 1))))
	if eJ != df {
		goto aG
	}
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	dg = -4
	bs = eK + dg
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	bt = eL + dg
	if u(bs) < u(bt) {
		goto aH
	}
	dh = bt
aI:
	di = 4
	bv = ax + di
	bw = ay + di
	s = bt
	az = bs
	dj = dh
aJ:
	dk = Fn9463(m, bv, bw, dj)
	a = m.M
	if dk == 0 {
		goto aK
	}
	A = i(u(dk) >> 31)
	goto f
aG:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(g+-12)), 0, 4)))
	bv = ax
	bw = ay
	s = bu
	az = bu
	dj = bu
	goto aJ
aH:
	dh = bs
	goto aI
aK:
	if s == az {
		goto aF
	}
	eM = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if eM == 1 {
		A = base.B2i32(u(az) < u(s))
		goto f
	}
	A = base.B2i32(u(s) < u(az))
	goto f
aL:
	aI = bD + t
	aJ = bE + t
	goto u
U:
	C = base.B2i32(u(bx) < u(du))
	goto g
t:
	dw = 1
	eV = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+dw)), 0, 1))))
	if eV != dw {
		goto aM
	}
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	dx = -4
	bA = eW + dx
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	bB = eX + dx
	if u(bA) < u(bB) {
		goto aN
	}
	dy = bB
aO:
	dz = 4
	bD = aF + dz
	bE = aG + dz
	t = bB
	aH = bA
	dA = dy
aP:
	dB = Fn9463(m, bD, bE, dA)
	a = m.M
	if dB == 0 {
		goto aQ
	}
	C = i(u(dB) >> 31)
	goto g
aM:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(h+-12)), 0, 4)))
	bD = aF
	bE = aG
	t = bC
	aH = bC
	dA = bC
	goto aP
aN:
	dy = bA
	goto aO
aQ:
	if t == aH {
		goto aL
	}
	eY = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if eY == 1 {
		C = base.B2i32(u(aH) < u(t))
		goto g
	}
	C = base.B2i32(u(t) < u(aH))
	goto g
}
func Fn16447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, e, C, D, E, F, G, H, J, K, L, aP, aQ, f, g, h i
	var N, O, P, Q, R, S, T, U, V, aR, aS, c, aT, aU, j, k i
	var W, X, Y, Z, aa, ab, ac, ad, ae, aV, aW, l, aX, aY, b, aZ i
	var a0, n, af, ag, ah, ai, aj, ak, al, am, an, a1, a2, o, a3, a4 i
	var q, r, ao, ap, aq, ar, as, at, au, av, aw, a5, a6, s, a7, a8 i
	var t, w, ax, ay, az, aA, aB, aC, aD, aE, aF, a9, ba, x, bb, bc i
	var y, z, aG, aH, aI, aJ, aK, aL, aM, aN, aO, bd, be, A, bf, bg i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if C == D {
		E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		F = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
		if E == F {
			G = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
			H = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
			if G == H {
				J = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
				K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
				if J == K {
					L = 4
					aP = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
					aQ = Fn9463(m, d+L, e+L, aP+-4)
					a = m.M
					f = i(u(aQ) >> 31)
				} else {
					f = base.B2i32(u(J) < u(K))
				}
			} else {
				f = base.B2i32(u(G) < u(H))
			}
		} else {
			f = base.B2i32(u(E) < u(F))
		}
	} else {
		f = base.B2i32(u(C) < u(D))
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	h = *I(p.Add(a, u(l1)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if N == O {
		P = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
		Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 1))))
		if P == Q {
			R = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
			S = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))))
			if R == S {
				T = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))))
				U = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 3, 1))))
				if T == U {
					V = 4
					aR = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
					aS = Fn9463(m, g+V, h+V, aR+-4)
					a = m.M
					c = i(u(aS) >> 31)
				} else {
					c = base.B2i32(u(T) < u(U))
				}
			} else {
				c = base.B2i32(u(R) < u(S))
			}
		} else {
			c = base.B2i32(u(P) < u(Q))
		}
	} else {
		c = base.B2i32(u(N) < u(O))
	}
	if f != 0 {
		b = *I(p.Add(a, u(l0)))
		if c == 0 {
			a0 = *I(p.Add(a, u(l1)))
			*I(p.Add(a, u(l0))) = a0
			*I(p.Add(a, u(l1))) = b
			n = *I(p.Add(a, u(l2)))
			af = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
			ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
			if af == ag {
				ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))))
				ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
				if ah == ai {
					aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 1))))
					ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
					if aj == ak {
						al = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 3, 1))))
						am = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
						if al == am {
							an = 4
							a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
							a2 = Fn9463(m, n+an, b+an, a1+-4)
							a = m.M
							o = i(u(a2) >> 31)
						} else {
							o = base.B2i32(u(al) < u(am))
						}
					} else {
						o = base.B2i32(u(aj) < u(ak))
					}
				} else {
					o = base.B2i32(u(ah) < u(ai))
				}
			} else {
				o = base.B2i32(u(af) < u(ag))
			}
			if o == 0 {
			} else {
				a3 = *I(p.Add(a, u(l1)))
				a4 = *I(p.Add(a, u(l2)))
				*I(p.Add(a, u(l1))) = a4
				*I(p.Add(a, u(l2))) = a3
			}
		} else {
			aZ = *I(p.Add(a, u(l2)))
			*I(p.Add(a, u(l0))) = aZ
			*I(p.Add(a, u(l2))) = b
		}
	} else {
		if c == 0 {
		} else {
			aT = *I(p.Add(a, u(l1)))
			aU = *I(p.Add(a, u(l2)))
			*I(p.Add(a, u(l1))) = aU
			*I(p.Add(a, u(l2))) = aT
			j = *I(p.Add(a, u(l1)))
			k = *I(p.Add(a, u(l0)))
			W = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
			X = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
			if W == X {
				Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1, 1))))
				Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))))
				if Y == Z {
					aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 2, 1))))
					ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))))
					if aa == ab {
						ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 3, 1))))
						ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 3, 1))))
						if ac == ad {
							ae = 4
							aV = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
							aW = Fn9463(m, j+ae, k+ae, aV+-4)
							a = m.M
							l = i(u(aW) >> 31)
						} else {
							l = base.B2i32(u(ac) < u(ad))
						}
					} else {
						l = base.B2i32(u(aa) < u(ab))
					}
				} else {
					l = base.B2i32(u(Y) < u(Z))
				}
			} else {
				l = base.B2i32(u(W) < u(X))
			}
			if l == 0 {
			} else {
				aX = *I(p.Add(a, u(l0)))
				aY = *I(p.Add(a, u(l1)))
				*I(p.Add(a, u(l0))) = aY
				*I(p.Add(a, u(l1))) = aX
			}
		}
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	r = *I(p.Add(a, u(l2)))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if ao == ap {
		aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
		ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1, 1))))
		if aq == ar {
			as = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 1))))
			at = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 2, 1))))
			if as == at {
				au = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 3, 1))))
				av = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 3, 1))))
				if au == av {
					aw = 4
					a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
					a6 = Fn9463(m, q+aw, r+aw, a5+-4)
					a = m.M
					s = i(u(a6) >> 31)
				} else {
					s = base.B2i32(u(au) < u(av))
				}
			} else {
				s = base.B2i32(u(as) < u(at))
			}
		} else {
			s = base.B2i32(u(aq) < u(ar))
		}
	} else {
		s = base.B2i32(u(ao) < u(ap))
	}
	if s == 0 {
	} else {
		a7 = *I(p.Add(a, u(l2)))
		a8 = *I(p.Add(a, u(l3)))
		*I(p.Add(a, u(l2))) = a8
		*I(p.Add(a, u(l3))) = a7
		t = *I(p.Add(a, u(l2)))
		w = *I(p.Add(a, u(l1)))
		ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
		ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
		if ax == ay {
			az = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 1, 1))))
			aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))))
			if az == aA {
				aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 2, 1))))
				aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 2, 1))))
				if aB == aC {
					aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 3, 1))))
					aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 3, 1))))
					if aD == aE {
						aF = 4
						a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
						ba = Fn9463(m, t+aF, w+aF, a9+-4)
						a = m.M
						x = i(u(ba) >> 31)
					} else {
						x = base.B2i32(u(aD) < u(aE))
					}
				} else {
					x = base.B2i32(u(aB) < u(aC))
				}
			} else {
				x = base.B2i32(u(az) < u(aA))
			}
		} else {
			x = base.B2i32(u(ax) < u(ay))
		}
		if x == 0 {
		} else {
			bb = *I(p.Add(a, u(l1)))
			bc = *I(p.Add(a, u(l2)))
			*I(p.Add(a, u(l1))) = bc
			*I(p.Add(a, u(l2))) = bb
			y = *I(p.Add(a, u(l1)))
			z = *I(p.Add(a, u(l0)))
			aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
			aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
			if aG == aH {
				aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 1, 1))))
				aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 1, 1))))
				if aI == aJ {
					aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 2, 1))))
					aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 2, 1))))
					if aK == aL {
						aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 3, 1))))
						aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 3, 1))))
						if aM == aN {
							aO = 4
							bd = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
							be = Fn9463(m, y+aO, z+aO, bd+-4)
							a = m.M
							A = i(u(be) >> 31)
						} else {
							A = base.B2i32(u(aM) < u(aN))
						}
					} else {
						A = base.B2i32(u(aK) < u(aL))
					}
				} else {
					A = base.B2i32(u(aI) < u(aJ))
				}
			} else {
				A = base.B2i32(u(aG) < u(aH))
			}
			if A == 0 {
			} else {
				bf = *I(p.Add(a, u(l0)))
				bg = *I(p.Add(a, u(l1)))
				*I(p.Add(a, u(l0))) = bg
				*I(p.Add(a, u(l1))) = bf
			}
		}
	}
	return
}
func Fn16562(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, q, f, c, r, g, s, t, w, x, y, h, z, A, j, C i
	var D, E, F, G, k, l, n, H, K, L, d, o, N, O, P, Q i
	var R, S i
	_, _, _, _ = s, D, F, P
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1624, 4)))
	if e == 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+1620))
	f = e
	c = q + 8
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if r == 0 {
		goto d
	}
	*I(p.Add(a, u(c))) = 0
d:
	g = f + -1
	if g != 0 {
		f = g
		c = c + 16
		goto c
	}
	*I(p.Add(a, v(u(l0))+1624)) = 0
b:
	s = Fn18643(m, l0+1056)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+1036))
	if w == 0 {
		goto e
	}
	Fn14374(m, l0+1028, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	y = i(*B(p.Add(a, v(u(l0))+1024)))
	if y != 1 {
		goto f
	}
	h = 0
	*I(p.Add(a, v(u(l0))+1020)) = h
	*B(p.Add(a, v(u(l0))+1024)) = b(h)
	z = *I(p.Add(a, v(u(l0))+1008))
	Fn9058(m, z)
	a = m.M
	*J(p.Add(a, v(u(l0))+1008)) = 0
f:
	A = i(*B(p.Add(a, v(u(l0))+992)))
	if A != 1 {
		goto g
	}
	j = 0
	*I(p.Add(a, v(u(l0))+988)) = j
	*B(p.Add(a, v(u(l0))+992)) = b(j)
	C = *I(p.Add(a, v(u(l0))+976))
	Fn9058(m, C)
	a = m.M
	*J(p.Add(a, v(u(l0))+976)) = 0
g:
	D = Fn13942(m, l0+592)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn13942(m, l0+224)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = l0 + 192
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, u(k))) = l
	if n == l {
		goto h
	}
	H = Fn16565(m, n)
	a = m.M
	Fn9018(m, H, 36)
	a = m.M
h:
	Fn16467(m, l0+180, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+72))
	if L == 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+72)) = 0
i:
	d = *I(p.Add(a, v(u(l0))+28))
	o = 0
	*I(p.Add(a, v(u(l0))+28)) = o
	if d == o {
		goto j
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
j:
	R = *I(p.Add(a, v(u(l0))+20))
	if R == 0 {
		goto k
	}
	Fn16468(m, l0+12)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
k:
	return l0
a:
	return 0
}
func Fn16616(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, q, f, c, r, g, s, t, w, x, y, h, z, A, j, C i
	var D, E, F, G, k, l, n, H, K, L, d, o, N, O, P, Q i
	var R, S i
	_, _, _, _ = s, D, F, P
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1536, 4)))
	if e == 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+1532))
	f = e
	c = q + 8
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if r == 0 {
		goto d
	}
	*I(p.Add(a, u(c))) = 0
d:
	g = f + -1
	if g != 0 {
		f = g
		c = c + 16
		goto c
	}
	*I(p.Add(a, v(u(l0))+1536)) = 0
b:
	s = Fn18643(m, l0+968)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+948))
	if w == 0 {
		goto e
	}
	Fn14374(m, l0+940, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	y = i(*B(p.Add(a, v(u(l0))+936)))
	if y != 1 {
		goto f
	}
	h = 0
	*I(p.Add(a, v(u(l0))+932)) = h
	*B(p.Add(a, v(u(l0))+936)) = b(h)
	z = *I(p.Add(a, v(u(l0))+920))
	Fn9058(m, z)
	a = m.M
	*J(p.Add(a, v(u(l0))+920)) = 0
f:
	A = i(*B(p.Add(a, v(u(l0))+904)))
	if A != 1 {
		goto g
	}
	j = 0
	*I(p.Add(a, v(u(l0))+900)) = j
	*B(p.Add(a, v(u(l0))+904)) = b(j)
	C = *I(p.Add(a, v(u(l0))+888))
	Fn9058(m, C)
	a = m.M
	*J(p.Add(a, v(u(l0))+888)) = 0
g:
	D = Fn13942(m, l0+504)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn13942(m, l0+136)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = l0 + 104
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, u(k))) = l
	if n == l {
		goto h
	}
	H = Fn16565(m, n)
	a = m.M
	Fn9018(m, H, 36)
	a = m.M
h:
	Fn16467(m, l0+92, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+72))
	if L == 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+72)) = 0
i:
	d = *I(p.Add(a, v(u(l0))+28))
	o = 0
	*I(p.Add(a, v(u(l0))+28)) = o
	if d == o {
		goto j
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
j:
	R = *I(p.Add(a, v(u(l0))+20))
	if R == 0 {
		goto k
	}
	Fn16468(m, l0+12)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
k:
	return l0
a:
	return 0
}
func Fn17350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, d, g, z, A, C, D, E, F, G, H, J, K, L, N i
	var O, n, P, h, j, k, o, q, e, Q, R, S, T, r, s, U i
	var V, W, f, t, X, Y, Z, aa, ab, l, ac, w, c i
	x = l2
	y = m.G0
	d = y - 16
	m.G0 = d
	if l0 == l1 {
		goto d
	}
	g = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 116, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 2 {
		c = g
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	if E != F {
		c = g
		goto b
	}
	G = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 664, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn9471(m, 98645, J)
	a = m.M
	if L != 0 {
		c = g
		goto b
	}
	N = *I(p.Add(a, v(u(l1))+116))
	O = *I(p.Add(a, v(u(l0))+116))
	n = *I(p.Add(a, v(u(l0))+128))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(x)
	if n == 0 {
		goto d
	}
	P = i(*B(p.Add(a, v(u(d))+15)))
	h = n<<2 + -4
	j = N
	k = O
e:
	o = 1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if P&o != 0 {
		f = o
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 116, 4)))
	S = m.T0[R].(func(*base.Module, i) i)(m, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 5 {
		f = 0
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	if r == s {
		f = 1
		goto c
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	W = Fn9471(m, U, V)
	a = m.M
	f = base.B2i32(W == 0)
c:
	t = Fn13483(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn13483(m, q)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 80, 4)))
	l = m.T0[ab].(func(*base.Module, i, i, i) i)(m, t, Y, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if l == 0 {
		c = l
		goto b
	}
	w = 4
	if h != 0 {
		h = h + -4
		j = j + w
		k = k + w
		goto e
	}
	c = l
b:
	m.G0 = d + 16
	return c
d:
	c = 1
	goto b
a:
	return 0
}
func Fn18239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, g, x, y, z, A, h, C, D, c, E, F, G, k, H, J i
	var K, d, L, N, l, n, O, P, Q, R, o, S, T, q, V, f i
	var e, r, s, W, t, X j
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 132, 4)))
	e = m.T0[y].(func(*base.Module, i) j)(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+116))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 106, 1))))
	if C != 1 {
		goto d
	}
	D = 1
	*B(p.Add(a, v(u(l0))+106)) = b(D)
	return 0
a:
	return 0
d:
	c = *I(p.Add(a, v(u(l0))+44))
	E = 0
	*B(p.Add(a, v(u(l0))+106)) = b(E)
	if e == 0 {
		goto b
	}
	if -1 < e {
		goto e
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 107, 1))))
	if F&1 == 0 {
		goto b
	}
e:
	r = 2147483647
	if v(e) < v(r) {
		goto f
	}
	s = r
g:
	W = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))))
	t = s * W
	G = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(G+384)), 0, 4)))
	X = j(*U(p.Add(a, base.MemoryEA(m, v(u(k)), 1504, 4))))
	if v(X) < v(t) {
		goto h
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = base.I32_wrap_i64(t)
	if u(d) < u(K) {
		goto c
	}
	L = Fn28750(m, l1, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto c
	}
	l = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	n = 0
	if l == n {
		goto b
	}
	o = n
i:
	return o
b:
	S = *I(p.Add(a, v(u(l0))+44))
	T = i(*B(p.Add(a, v(u(l0))+40)))
	if T != 1 {
		goto j
	}
	q = 0
	*I(p.Add(a, v(u(l0))+36)) = q
	*B(p.Add(a, v(u(l0))+40)) = b(q)
	V = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, V)
	a = m.M
j:
	f = 0
	*B(p.Add(a, v(u(l0))+40)) = b(f)
	*I(p.Add(a, v(u(l0))+36)) = f
	*I(p.Add(a, v(u(l0))+28)) = f
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = S
	return l0 + 24
f:
	s = e
	goto g
h:
	H = Fn18164(m, l0, k, 440935)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return H
c:
	*I(p.Add(a, v(u(l1))+8)) = c
	*I(p.Add(a, v(u(l1))+4)) = d
	O = *I(p.Add(a, u(l1)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 72, 4)))
	m.T0[Q].(func(*base.Module, i, i, i, i))(m, c, O, d, 32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = l1
	goto i
}
func Fn18581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, b, w, x, h, y, z, A, k, B, l, C, c, D, E, n i
	var o, F, G, H, K, e, L, f, g, N, q, d, r, O, s i
	var P j
	t = m.G0
	b = t - 16
	m.G0 = b
	w = Fn18580(m, l0, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	if w == 0 {
		goto f
	}
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h
	*J(p.Add(a, v(u(b))+4)) = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	z = Fn18589(m, l0, l1, l2, 0, y, b+4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		f = h
		g = 1
		goto c
	}
	k = *I(p.Add(a, v(u(b))+4))
	B = *I(p.Add(a, v(u(b))+8))
	if k != B {
		goto g
	}
	l = 0
	q = l
	d = k
	r = l
h:
	if d == 0 {
		goto i
	}
	*I(p.Add(a, v(u(b))+8)) = d
	O = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, d, O-d)
	a = m.M
i:
	if q == 0 {
		s = r
		goto j
	}
f:
	s = 0
j:
	m.G0 = b + 16
	return s
e:
	return 0
c:
	N = *I(p.Add(a, v(u(b))+4))
	q = f
	d = N
	r = g
	goto h
b:
	K = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if e == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9018(m, e, L-e)
	a = m.M
k:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto e
g:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if 42 < c {
		goto l
	}
	if c == 9 {
		goto a
	}
	if c != 37 {
		goto d
	}
a:
	o = 0
	F = *I(p.Add(a, v(u(l0))+12))
	G = Fn18590(m, l0, l1, l2, b+4, o, l3, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	f = o
	g = G
	goto c
d:
	D = Fn18586(m, l0, b+4, l3, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	n = 1
	f = D ^ n
	g = n
	goto c
l:
	if c == 43 {
		goto a
	}
	if c == 103 {
		goto a
	}
	if c == 116 {
		goto a
	}
	goto d
	goto d
}
func Fn18933(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, c, t, h, w, x, y, k, e, z, l, n, A, C, E i
	var o, F, f, G, H, K, L, q, g, N, O i
	var P, Q j
	var R, S, T d
	_ = H
	r = 0
	s = m.G0
	c = s - 48
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(r)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = *I(p.Add(a, v(u(l1))+4))
	if u(t-h) < 88 {
		goto d
	}
	*I(p.Add(a, v(u(l1))+4)) = h + 88
	k = h
e:
	if k != 0 {
		goto f
	}
	g = 0
a:
	m.G0 = c + 48
	return g
d:
	w = Fn52150(m, l1, 88)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		k = w
		goto e
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
c:
	N = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 4)))
	if O == 0 {
		goto g
	}
	*I(p.Add(a, v(u(e))+80)) = 0
g:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto b
f:
	e = Fn18716(m, k, l1, l0, c+15)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 76, 8))) = 0
	*I(p.Add(a, v(u(e))+72)) = l1
	*I(p.Add(a, u(e))) = 10110600
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 4))) = l
	n = e + 72
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	C = Fn18934(m, n, A)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if C != 0 {
		g = l
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+76))
	F = *I(p.Add(a, v(u(l0))+80))
	f = o
h:
	if f == o+F<<5 {
		goto i
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = P
	R = *D(p.Add(a, v(u(f))+16))
	*D(p.Add(a, v(u(c))+32)) = R
	S = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, v(u(c))+24)) = S
	T = *D(p.Add(a, u(f)))
	*D(p.Add(a, v(u(c))+16)) = T
	G = i(*B(p.Add(a, v(u(c))+15)))
	if G != 0 {
		g = l
		goto a
	}
	H = Fn18935(m, n, c+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	f = f + 32
	goto h
i:
	L = i(*B(p.Add(a, v(u(c))+15)))
	if L != 0 {
		goto j
	}
	q = e
k:
	g = q
	goto a
j:
	q = 0
	goto k
}
func Fn18963(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, c, t, h, w, x, y, k, e, z, l, n, A, C, E i
	var o, F, f, G, H, K, L, q, g, N, O i
	var P, Q, R, S j
	var T d
	_ = H
	r = 0
	s = m.G0
	c = s - 48
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(r)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = *I(p.Add(a, v(u(l1))+4))
	if u(t-h) < 88 {
		goto d
	}
	*I(p.Add(a, v(u(l1))+4)) = h + 88
	k = h
e:
	if k != 0 {
		goto f
	}
	g = 0
a:
	m.G0 = c + 48
	return g
d:
	w = Fn52150(m, l1, 88)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		k = w
		goto e
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
c:
	N = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 4)))
	if O == 0 {
		goto g
	}
	*I(p.Add(a, v(u(e))+80)) = 0
g:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
	goto b
f:
	e = Fn18716(m, k, l1, l0, c+15)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 76, 8))) = 0
	*I(p.Add(a, v(u(e))+72)) = l1
	*I(p.Add(a, u(e))) = 10110680
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 4))) = l
	n = e + 72
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	C = Fn18964(m, n, A)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if C != 0 {
		g = l
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+76))
	F = *I(p.Add(a, v(u(l0))+80))
	f = o
h:
	if f == o+F<<5 {
		goto i
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = P
	T = *D(p.Add(a, v(u(f))+16))
	*D(p.Add(a, v(u(c))+32)) = T
	Q = *J(p.Add(a, v(u(f))+8))
	*J(p.Add(a, v(u(c))+24)) = Q
	R = *J(p.Add(a, u(f)))
	*J(p.Add(a, v(u(c))+16)) = R
	G = i(*B(p.Add(a, v(u(c))+15)))
	if G != 0 {
		g = l
		goto a
	}
	H = Fn18965(m, n, c+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	f = f + 32
	goto h
i:
	L = i(*B(p.Add(a, v(u(c))+15)))
	if L != 0 {
		goto j
	}
	q = e
k:
	g = q
	goto a
j:
	q = 0
	goto k
}
func Fn18977(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, c, t, h, w, x, y, k, e, z, l, n, A, C, E i
	var o, F, f, G, H, K, L, q, g, N, O i
	var P, Q, R, S j
	var T d
	_ = H
	r = 0
	s = m.G0
	c = s - 48
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(r)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = *I(p.Add(a, v(u(l1))+4))
	if u(t-h) < 88 {
		goto d
	}
	*I(p.Add(a, v(u(l1))+4)) = h + 88
	k = h
e:
	if k != 0 {
		goto f
	}
	g = 0
a:
	m.G0 = c + 48
	return g
d:
	w = Fn52150(m, l1, 88)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		k = w
		goto e
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
c:
	N = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 4)))
	if O == 0 {
		goto g
	}
	*I(p.Add(a, v(u(e))+80)) = 0
g:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
	goto b
f:
	e = Fn18716(m, k, l1, l0, c+15)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 76, 8))) = 0
	*I(p.Add(a, v(u(e))+72)) = l1
	*I(p.Add(a, u(e))) = 10110720
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 4))) = l
	n = e + 72
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	C = Fn18978(m, n, A)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if C != 0 {
		g = l
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+76))
	F = *I(p.Add(a, v(u(l0))+80))
	f = o
h:
	if f == o+F<<5 {
		goto i
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = P
	T = *D(p.Add(a, v(u(f))+16))
	*D(p.Add(a, v(u(c))+32)) = T
	Q = *J(p.Add(a, v(u(f))+8))
	*J(p.Add(a, v(u(c))+24)) = Q
	R = *J(p.Add(a, u(f)))
	*J(p.Add(a, v(u(c))+16)) = R
	G = i(*B(p.Add(a, v(u(c))+15)))
	if G != 0 {
		g = l
		goto a
	}
	H = Fn18979(m, n, c+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	f = f + 32
	goto h
i:
	L = i(*B(p.Add(a, v(u(c))+15)))
	if L != 0 {
		goto j
	}
	q = e
k:
	g = q
	goto a
j:
	q = 0
	goto k
}
func Fn19138(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, H, c, l, K, L, N, O, P, Q, R, S, q, h, n, d i
	var T, U, t, w, V, W, X, e, x, Y, Z, aa, r, y, ab, z i
	var A, ac, ad, C, D, o, ae, af, ag, f, ah, ai, aj, s, E, ak i
	var k i
	var F, G j
	g = 0
	H = m.G0
	c = H - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 189, 1))) = b(g)
	l = *I(p.Add(a, v(u(l0))+184))
	if 4 < u(l) {
		k = g
		goto a
	}
	if i(base.Ui32(i(27))>>(uint(l&255)%32))&1 == 0 {
		k = g
		goto a
	}
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 672, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto f
	}
	if N == 1 {
		goto b
	}
	if i(base.Ui32(i(18))>>(uint(l&255)%32))&1 == 0 {
		goto b
	}
	P = *I(p.Add(a, v(u(l0))+164))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 105, 1))))
	if Q != 0 {
		k = g
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+120))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = S + 32
	q = c + 12
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	F = 32
	G = base.I64_extend_i32_u(h)
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = base.I64_extend_i32_u(n)<<(uint(F)%64) | G
	d = *I(p.Add(a, v(u(h))+4))
	*J(p.Add(a, u(q))) = base.I64_extend_i32_u(d)<<(uint(F)%64) | G
	if d == n {
		goto d
	}
	T = *I(p.Add(a, u(h)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	t = 2
	w = T + U<<(uint(t)%32)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(d)>>6)&67108860)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+d&255<<(uint(t)%32))), 0, 4)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 109, 1))))
	if X != 1 {
		r = d
		goto c
	}
	e = d + 1
g:
	if n == e {
		goto h
	}
	x = 1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(e)>>6)&67108860)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+e&255<<2)), 0, 4)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 109, 1))))
	if aa != x {
		goto i
	}
	e = e + x
	goto g
a:
	m.G0 = c + 32
	return k
b:
	E = 1
	ak = l & E
	*B(p.Add(a, v(u(l0))+189)) = b(ak)
	k = E
	goto a
f:
	return 0
j:
	y = *I(p.Add(a, v(u(c))+16))
	ab = *I(p.Add(a, v(u(c))+28))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4)))
	if y == z {
		goto b
	}
	A = *I(p.Add(a, v(u(c))+12))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	C = ac + ad<<2
	D = *I(p.Add(a, v(u(c))+24))
	o = y
k:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(u(o)>>6)&67108860)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+o&255<<2)), 0, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 105, 1))))
	if ag != 0 {
		k = g
		goto a
	}
	f = o + 1
l:
	if D != f {
		goto m
	}
	s = D
n:
	if s != z {
		o = s
		goto k
	}
	goto b
d:
	goto j
c:
	*I(p.Add(a, v(u(q))+4)) = r
	goto d
i:
	r = e + 0
	goto c
h:
	r = n
	goto c
e:
	s = f + 0
	goto n
m:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(u(f)>>6)&67108860)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+f&255<<2)), 0, 4)))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 109, 1))))
	if aj != 0 {
		f = f + 1
		goto l
	}
	goto e
	goto e
}
func Fn19472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, C, o, q, r, D, E, c, F, s, G, K, t, w, L i
	var N, O, x, f, P, Q, g, R, y, k, S, T, l i
	var e, U, V, z, n j
	A = m.G0
	d = A - 32
	m.G0 = d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	q = *I(p.Add(a, v(u(l3))+24))
	if o == q {
		goto a
	}
	if u(o-q) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = C
	r = 0
	Fn52178(m, 1582, r, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	l = r
c:
	m.G0 = d + 32
	return l
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 176, E, 9685386)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if c == 0 {
		l = c
		goto c
	}
	s = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	G = *I(p.Add(a, v(u(l3))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	t = 2
	w = *I(p.Add(a, v(u(l3))+24))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(G+K<<(uint(t)%32)+i(u(w)>>6)&67108860)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+w&255<<(uint(t)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = U
	O = 12
	V = *J(p.Add(a, u(s)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	x = 15060140
	*I(p.Add(a, v(u(c))+44)) = x
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = x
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
	y = 3
f:
	*I(p.Add(a, v(u(c))+52)) = y
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = z
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = n
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = N
	S = 31
	*B(p.Add(a, v(u(c))+104)) = b(S)
	T = 5
	*B(p.Add(a, v(u(c))+98)) = b(T)
	*I(p.Add(a, v(u(c))+80)) = 23
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = n
	*J(p.Add(a, v(u(c))+160)) = 4633260481411531256
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, u(c))) = 10125252
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = n
	l = c
	goto c
b:
	return 0
e:
	y = g
	goto f
}
func Fn19694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, C, o, q, r, D, E, c, F, s, G, K, t, w, L i
	var N, O, x, f, P, Q, g, R, y, k, S, T, l i
	var e, U, V, z, n j
	A = m.G0
	d = A - 32
	m.G0 = d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	q = *I(p.Add(a, v(u(l3))+24))
	if o == q {
		goto a
	}
	if u(o-q) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = C
	r = 0
	Fn52178(m, 1582, r, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	l = r
c:
	m.G0 = d + 32
	return l
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 176, E, 9685386)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if c == 0 {
		l = c
		goto c
	}
	s = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	G = *I(p.Add(a, v(u(l3))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	t = 2
	w = *I(p.Add(a, v(u(l3))+24))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(G+K<<(uint(t)%32)+i(u(w)>>6)&67108860)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+w&255<<(uint(t)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = U
	O = 12
	V = *J(p.Add(a, u(s)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	x = 15060140
	*I(p.Add(a, v(u(c))+44)) = x
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = x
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
	y = 3
f:
	*I(p.Add(a, v(u(c))+52)) = y
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = z
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = n
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = N
	S = 31
	*B(p.Add(a, v(u(c))+104)) = b(S)
	T = 5
	*B(p.Add(a, v(u(c))+98)) = b(T)
	*I(p.Add(a, v(u(c))+80)) = 23
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = n
	*J(p.Add(a, v(u(c))+160)) = 4580687790476533049
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, u(c))) = 10143108
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = n
	l = c
	goto c
b:
	return 0
e:
	y = g
	goto f
}
func Fn20316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, O, ah, d, ai, l, P, E, Q, R, aj, c, ak, n, S, F i
	var T, U, V, al, e, am, o, W, G, X, Y, an, f, ao, q, Z i
	var K, aa, ab, ap, g, aq, r, ac, L, ad, ae, ar, k, as, s, af i
	var N, ag, t i
	var x, y, z, A, C, D j
	w = 0
	switch l0 + -60 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	switch l0 + -74 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	if l0 != 33 {
		t = w
		goto a
	}
	O = Fn9798(m, 296)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if O == 0 {
		t = w
		goto a
	}
	d = Fn10571(m, O, l1, l2)
	a = m.M
	ai = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(ai)
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 1))) = b(l)
	*B(p.Add(a, v(u(d))+104)) = b(l)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	P = 1
	*I(p.Add(a, v(u(d))+80)) = P
	*I(p.Add(a, u(d))) = 9758276
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 200, 8))) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 1))) = b(l)
	*I(p.Add(a, v(u(d))+284)) = -1
	*J(p.Add(a, v(u(d))+276)) = x
	*B(p.Add(a, v(u(d))+272)) = b(l)
	*I(p.Add(a, v(u(d))+268)) = l
	E = 15060140
	*I(p.Add(a, v(u(d))+264)) = E
	*J(p.Add(a, v(u(d))+256)) = x
	*B(p.Add(a, v(u(d))+252)) = b(l)
	*I(p.Add(a, v(u(d))+248)) = l
	*I(p.Add(a, v(u(d))+244)) = E
	*J(p.Add(a, v(u(d))+236)) = x
	*J(p.Add(a, v(u(d))+228)) = 12884901889
	*I(p.Add(a, v(u(d))+224)) = E
	*I(p.Add(a, v(u(d))+220)) = l
	*B(p.Add(a, v(u(d))+216)) = b(P)
	Q = *I(p.Add(a, v(u(d))+116))
	*I(p.Add(a, v(u(d))+168)) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(d+184)), 0, 8))) = x
	*H(p.Add(a, base.MemoryEA(m, v(u(d+192)), 0, 2))) = h(l)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+208)), 0, 8))) = x
	*I(p.Add(a, v(u(d))+172)) = Q + 4
	*I(p.Add(a, u(d))) = 9742324
	*I(p.Add(a, v(u(d))+136)) = 0
	return d
a:
	return t
c:
	ae = Fn9798(m, 296)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if ae == 0 {
		t = w
		goto a
	}
	k = Fn10571(m, ae, l1, l2)
	a = m.M
	as = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 98, 1))) = b(as)
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 160, 1))) = b(s)
	*B(p.Add(a, v(u(k))+104)) = b(s)
	*J(p.Add(a, v(u(k))+48)) = 4294967301
	*I(p.Add(a, v(u(k))+44)) = 15078284
	af = 1
	*I(p.Add(a, v(u(k))+80)) = af
	*I(p.Add(a, u(k))) = 9758276
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 176, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 200, 8))) = D
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 288, 1))) = b(s)
	*I(p.Add(a, v(u(k))+284)) = -1
	*J(p.Add(a, v(u(k))+276)) = D
	*B(p.Add(a, v(u(k))+272)) = b(s)
	*I(p.Add(a, v(u(k))+268)) = s
	N = 15060140
	*I(p.Add(a, v(u(k))+264)) = N
	*J(p.Add(a, v(u(k))+256)) = D
	*B(p.Add(a, v(u(k))+252)) = b(s)
	*I(p.Add(a, v(u(k))+248)) = s
	*I(p.Add(a, v(u(k))+244)) = N
	*J(p.Add(a, v(u(k))+236)) = D
	*J(p.Add(a, v(u(k))+228)) = 12884901889
	*I(p.Add(a, v(u(k))+224)) = N
	*I(p.Add(a, v(u(k))+220)) = s
	*B(p.Add(a, v(u(k))+216)) = b(af)
	ag = *I(p.Add(a, v(u(k))+116))
	*I(p.Add(a, v(u(k))+168)) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(k+184)), 0, 8))) = D
	*H(p.Add(a, base.MemoryEA(m, v(u(k+192)), 0, 2))) = h(s)
	*J(p.Add(a, base.MemoryEA(m, v(u(k+208)), 0, 8))) = D
	*I(p.Add(a, v(u(k))+172)) = ag + 4
	*I(p.Add(a, u(k))) = 9741544
	*I(p.Add(a, v(u(k))+136)) = 0
	t = k
	goto a
e:
	ab = Fn9798(m, 296)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ab == 0 {
		t = w
		goto a
	}
	g = Fn10571(m, ab, l1, l2)
	a = m.M
	aq = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 98, 1))) = b(aq)
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 160, 1))) = b(r)
	*B(p.Add(a, v(u(g))+104)) = b(r)
	*J(p.Add(a, v(u(g))+48)) = 4294967301
	*I(p.Add(a, v(u(g))+44)) = 15078284
	ac = 1
	*I(p.Add(a, v(u(g))+80)) = ac
	*I(p.Add(a, u(g))) = 9758276
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 176, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 200, 8))) = C
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 288, 1))) = b(r)
	*I(p.Add(a, v(u(g))+284)) = -1
	*J(p.Add(a, v(u(g))+276)) = C
	*B(p.Add(a, v(u(g))+272)) = b(r)
	*I(p.Add(a, v(u(g))+268)) = r
	L = 15060140
	*I(p.Add(a, v(u(g))+264)) = L
	*J(p.Add(a, v(u(g))+256)) = C
	*B(p.Add(a, v(u(g))+252)) = b(r)
	*I(p.Add(a, v(u(g))+248)) = r
	*I(p.Add(a, v(u(g))+244)) = L
	*J(p.Add(a, v(u(g))+236)) = C
	*J(p.Add(a, v(u(g))+228)) = 12884901889
	*I(p.Add(a, v(u(g))+224)) = L
	*I(p.Add(a, v(u(g))+220)) = r
	*B(p.Add(a, v(u(g))+216)) = b(ac)
	ad = *I(p.Add(a, v(u(g))+116))
	*I(p.Add(a, v(u(g))+168)) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(g+184)), 0, 8))) = C
	*H(p.Add(a, base.MemoryEA(m, v(u(g+192)), 0, 2))) = h(r)
	*J(p.Add(a, base.MemoryEA(m, v(u(g+208)), 0, 8))) = C
	*I(p.Add(a, v(u(g))+172)) = ad + 4
	*I(p.Add(a, u(g))) = 9739208
	*I(p.Add(a, v(u(g))+136)) = 0
	return g
f:
	Y = Fn9798(m, 296)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if Y == 0 {
		t = w
		goto a
	}
	f = Fn10571(m, Y, l1, l2)
	a = m.M
	ao = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 98, 1))) = b(ao)
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 1))) = b(q)
	*B(p.Add(a, v(u(f))+104)) = b(q)
	*J(p.Add(a, v(u(f))+48)) = 4294967301
	*I(p.Add(a, v(u(f))+44)) = 15078284
	Z = 1
	*I(p.Add(a, v(u(f))+80)) = Z
	*I(p.Add(a, u(f))) = 9758276
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 176, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 200, 8))) = A
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 288, 1))) = b(q)
	*I(p.Add(a, v(u(f))+284)) = -1
	*J(p.Add(a, v(u(f))+276)) = A
	*B(p.Add(a, v(u(f))+272)) = b(q)
	*I(p.Add(a, v(u(f))+268)) = q
	K = 15060140
	*I(p.Add(a, v(u(f))+264)) = K
	*J(p.Add(a, v(u(f))+256)) = A
	*B(p.Add(a, v(u(f))+252)) = b(q)
	*I(p.Add(a, v(u(f))+248)) = q
	*I(p.Add(a, v(u(f))+244)) = K
	*J(p.Add(a, v(u(f))+236)) = A
	*J(p.Add(a, v(u(f))+228)) = 12884901889
	*I(p.Add(a, v(u(f))+224)) = K
	*I(p.Add(a, v(u(f))+220)) = q
	*B(p.Add(a, v(u(f))+216)) = b(Z)
	aa = *I(p.Add(a, v(u(f))+116))
	*I(p.Add(a, v(u(f))+168)) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(f+184)), 0, 8))) = A
	*H(p.Add(a, base.MemoryEA(m, v(u(f+192)), 0, 2))) = h(q)
	*J(p.Add(a, base.MemoryEA(m, v(u(f+208)), 0, 8))) = A
	*I(p.Add(a, v(u(f))+172)) = aa + 4
	*I(p.Add(a, u(f))) = 9739988
	*I(p.Add(a, v(u(f))+136)) = 0
	return f
g:
	V = Fn9798(m, 296)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if V == 0 {
		t = w
		goto a
	}
	e = Fn10571(m, V, l1, l2)
	a = m.M
	am = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 98, 1))) = b(am)
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 1))) = b(o)
	*B(p.Add(a, v(u(e))+104)) = b(o)
	*J(p.Add(a, v(u(e))+48)) = 4294967301
	*I(p.Add(a, v(u(e))+44)) = 15078284
	W = 1
	*I(p.Add(a, v(u(e))+80)) = W
	*I(p.Add(a, u(e))) = 9758276
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 176, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 200, 8))) = z
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 288, 1))) = b(o)
	*I(p.Add(a, v(u(e))+284)) = -1
	*J(p.Add(a, v(u(e))+276)) = z
	*B(p.Add(a, v(u(e))+272)) = b(o)
	*I(p.Add(a, v(u(e))+268)) = o
	G = 15060140
	*I(p.Add(a, v(u(e))+264)) = G
	*J(p.Add(a, v(u(e))+256)) = z
	*B(p.Add(a, v(u(e))+252)) = b(o)
	*I(p.Add(a, v(u(e))+248)) = o
	*I(p.Add(a, v(u(e))+244)) = G
	*J(p.Add(a, v(u(e))+236)) = z
	*J(p.Add(a, v(u(e))+228)) = 12884901889
	*I(p.Add(a, v(u(e))+224)) = G
	*I(p.Add(a, v(u(e))+220)) = o
	*B(p.Add(a, v(u(e))+216)) = b(W)
	X = *I(p.Add(a, v(u(e))+116))
	*I(p.Add(a, v(u(e))+168)) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(e+184)), 0, 8))) = z
	*H(p.Add(a, base.MemoryEA(m, v(u(e+192)), 0, 2))) = h(o)
	*J(p.Add(a, base.MemoryEA(m, v(u(e+208)), 0, 8))) = z
	*I(p.Add(a, v(u(e))+172)) = X + 4
	*I(p.Add(a, u(e))) = 9738428
	*I(p.Add(a, v(u(e))+136)) = 0
	return e
d:
	R = Fn9798(m, 296)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if R == 0 {
		t = w
		goto a
	}
	c = Fn10571(m, R, l1, l2)
	a = m.M
	ak = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(ak)
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(n)
	*B(p.Add(a, v(u(c))+104)) = b(n)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	S = 1
	*I(p.Add(a, v(u(c))+80)) = S
	*I(p.Add(a, u(c))) = 9758276
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = y
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(n)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = y
	*B(p.Add(a, v(u(c))+272)) = b(n)
	*I(p.Add(a, v(u(c))+268)) = n
	F = 15060140
	*I(p.Add(a, v(u(c))+264)) = F
	*J(p.Add(a, v(u(c))+256)) = y
	*B(p.Add(a, v(u(c))+252)) = b(n)
	*I(p.Add(a, v(u(c))+248)) = n
	*I(p.Add(a, v(u(c))+244)) = F
	*J(p.Add(a, v(u(c))+236)) = y
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = F
	*I(p.Add(a, v(u(c))+220)) = n
	*B(p.Add(a, v(u(c))+216)) = b(S)
	T = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = y
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(n)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = y
	*I(p.Add(a, v(u(c))+172)) = T + 4
	U = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = U
	*I(p.Add(a, v(u(c))+136)) = U
	*I(p.Add(a, u(c))) = 9757524
	return c
b:
	return 0
}
func Fn20509(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, k, b, l, n, o, q, f, g, r, c, s, t, w, x, y i
	var h, z, A, B, C, D, E, F, G, H, J, K, L, N, O, P i
	var d i
	var Q, R j
	e = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = Fn44923(m, n+168, b+44, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if 0 <= o {
		goto e
	}
	d = 1
b:
	Fn9058(m, f)
	a = m.M
	m.G0 = b + 48
	return d
a:
	return 0
e:
	*I(p.Add(a, v(u(b))+24)) = 9823728
	*I(p.Add(a, v(u(b))+28)) = 0
	g = Fn9646(m, b+32, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = Fn9646(m, b+12, 462395)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(b))+24))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, b+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	h = Fn28845(m, l, c, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < J {
		goto f
	}
	K = *I(p.Add(a, u(c)))
	L = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
f:
	N = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < N {
		d = h
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	P = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, O, P&2147483647)
	a = m.M
	d = h
	goto b
c:
	E = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < F {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	H = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, G, H&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto a
d:
	A = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, u(c)))
	D = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto c
}
func Fn20561(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, C, b, e, h, c, D, q, E, F, d, G, f, H, r, k i
	var J, s, l, n, K, L, N, O, P, Q, R, S, t, w, T, g i
	var V, x, W, y, z, X, A i
	var Y j
	_, _, _, _, _, _ = F, H, Q, S, V, X
	o = 0
	C = m.G0
	b = C - 16
	m.G0 = b
	e = o
	h = o
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 325
	*I(p.Add(a, v(u(b))+8)) = 509096
	c = l0 + 6408 + e*28
	*I(p.Add(a, v(u(b))+4)) = c
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if D&15 != 0 {
		goto b
	}
	q = 0
	E = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(q), base.Ui32(i(10))))
	if E == q {
		goto c
	}
b:
	F = Fn9547(m, c, 0)
	a = m.M
c:
	d = l0 + e*248
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	H = base.B2i32(f < 0)
	if f < 0 {
		goto d
	}
	r = f
e:
	if r == 0 {
		z = h
		goto f
	}
	k = d + 8
	J = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if f < 0 {
		goto g
	}
	s = k
h:
	l = h
	n = s
i:
	if l2 == l {
		goto j
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	m.T0[N].(func(*base.Module, i, i))(m, l1, K)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto k
	}
	t = l + 1
	w = n + 4
	T = *I(p.Add(a, v(u(d))+8))
	g = *I(p.Add(a, v(u(d))+4))
	V = base.B2i32(g < 0)
	if g < 0 {
		goto l
	}
	x = k
m:
	W = *I(p.Add(a, v(u(d))+12))
	if g < 0 {
		goto n
	}
	y = g
o:
	if w != x+y<<2 {
		l = t
		n = w
		goto i
	}
	z = t
f:
	X = Fn9550(m, c)
	a = m.M
	A = e + 1
	if A != 8 {
		e = A
		h = z
		goto a
	}
p:
	m.G0 = b + 16
	return
d:
	r = G
	goto e
g:
	s = J
	goto h
j:
	S = Fn9550(m, c)
	a = m.M
	goto p
k:
	P = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = Fn12971(m, b+4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto q
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
q:
	return
l:
	x = T
	goto m
n:
	y = W
	goto o
}
func Fn20663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, e, f, g, l, n, o, q, r, s, t, w, x, y i
	var z, A, C, D, E, F, G, H, J, K, L, N, c, O, h, d i
	var P i
	_, _, _, _ = k, t, E, L
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	b = *I(p.Add(a, v(u(l0))+24))
	k = base.B2i32(b < 0)
	if b < 0 {
		goto d
	}
	e = l0 + 28
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b < 0 {
		goto f
	}
	g = b
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e+g<<2+-4)), 0, 4)))
	*I(p.Add(a, v(u(l0))+16)) = l
	if b < 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+24)) = b + -1
i:
	n = *I(p.Add(a, v(u(l0))+4))
	if n != 0 {
		goto a
	}
	Fn20664(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	r = *I(p.Add(a, v(u(l0))+92))
	if u(q) < u(r) {
		goto j
	}
	s = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, v(u(l0))+96)) = s + 1
k:
	if l1 == 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+12))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 220, 1))))
	if z&1 == 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+112))
	C = *I(p.Add(a, v(u(l0))+92))
	if u(A) < u(C) {
		goto l
	}
	D = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, v(u(l0))+96)) = D + 4
m:
	Fn20665(m, l0+92, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *I(p.Add(a, v(u(l0))+112))
	J = *I(p.Add(a, v(u(l0))+92))
	if u(H) < u(J) {
		goto n
	}
	K = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, v(u(l0))+96)) = K + 3
a:
	if l2 == 0 {
		goto c
	}
	c = *I(p.Add(a, v(u(l0))+12))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(c))+4)) = O + -1
	h = *I(p.Add(a, u(c)))
	if h == 0 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if d == 0 {
		goto c
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(d))+4)) = P + -1
c:
	return
d:
	e = j
	goto e
f:
	g = f
	goto g
h:
	*I(p.Add(a, v(u(l0))+32)) = f + -1
	goto i
b:
	return
j:
	t = Fn9813(m, l0+100, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto k
l:
	E = Fn28764(m, l0+100, 1553893, 4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto m
n:
	L = Fn28764(m, l0+100, 1089851, 3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn20847(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, g, y, z, A, o, q, B, C, f, h, c, r, D, E i
	var F, G, d, k, s, t, H, w, K, l, e i
	var L, N, n j
	x = m.G0
	b = x - 32
	m.G0 = b
	g = 1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	z = Fn16390(m, y, 20000, b+31)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z != 0 {
		e = g
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 136, 8)))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, v(u(o))+136)) = L | N
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if q != 0 {
		f = q
		goto e
	}
	B = *I(p.Add(a, v(u(l1))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 1748, 4)))
	f = C
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if h != 0 {
		goto f
	}
	c = f
g:
	if f == c {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	E = Fn9471(m, r, D)
	a = m.M
	if E == 0 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = r
	*I(p.Add(a, v(u(b))+16)) = F
	Fn52178(m, 1253, 0, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	e = g
b:
	m.G0 = b + 32
	return e
c:
	return 0
d:
	d = *I(p.Add(a, v(u(l1))+48))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8)))
	if n&512 == 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(d))+4))
	if k == c {
		goto a
	}
	if c == 0 {
		goto a
	}
	if k == 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	H = Fn9471(m, s, t)
	a = m.M
	if H == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = t
	w = 1529782
	*I(p.Add(a, v(u(b))+8)) = w
	*I(p.Add(a, v(u(b))+4)) = s
	*I(p.Add(a, u(b))) = w
	Fn52178(m, 1302, 0, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	e = g
	goto b
f:
	c = h
	goto g
a:
	*I(p.Add(a, u(d))) = c
	*I(p.Add(a, v(u(d))+4)) = c
	*J(p.Add(a, v(u(d))+112)) = n | 768
	l = 0
	if h == l {
		e = l
		goto b
	}
	*J(p.Add(a, v(u(d))+112)) = n | 268436224
	e = l
	goto b
}
func Fn22151(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, d, e, r, s, t, f, w, g, x, y, z, c, A, B i
	var C, l, D, E, n, h, o, F, G, j, k i
	q = m.G0
	b = q - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = Fn28304(m, 24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	s = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+380)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	g = *I(p.Add(a, v(u(f))+4))
	if u(w-g) < 8 {
		goto d
	}
	*I(p.Add(a, v(u(f))+4)) = g + 8
	c = g
e:
	if c != 0 {
		goto f
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 24
	Fn52178(m, 1037, 1024, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 1
b:
	m.G0 = b + 32
	return k
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = e
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, v(u(d))+16)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = c
	l = 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	*I(p.Add(a, v(u(d))+20)) = D + l
	E = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 200, 4)))
	if n != 0 {
		goto g
	}
	h = 16
h:
	o = Fn28304(m, h*20)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if o != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = h * 24
	Fn52178(m, 1037, 1024, b+16)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		k = l
		goto b
	}
a:
	return 0
d:
	x = Fn52150(m, f, 8)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		c = x
		goto e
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
i:
	j = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = j
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = j
	*I(p.Add(a, v(u(l0))+12)) = e
	k = j
	goto b
g:
	h = n
	goto h
}
func Fn22692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var s, b, k, t, w, x, l, y, z, A, f, n, B, c, C, g i
	var D, o, E, F, G, H, d, K, L, e, N, q, O, r, P, Q i
	var R, T, U, V, h, W, X, Y i
	var Z j
	_, _ = C, N
	s = m.G0
	b = s - 16
	m.G0 = b
	k = Fn9012(m, 1536)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = -9223368738319891714
	base.MemoryFill(m, k, i(0), i(1534))
	w = Fn22687(m, l2, b+4, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 0
	if w != 0 {
		h = l
		goto c
	}
	y = Fn22689(m, l0, l1, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		h = l
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17902004, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 15, 1))))
	C = base.B2i32(c < f)
	if c < f {
		goto d
	}
	g = l0 + 4
e:
	D = *I(p.Add(a, v(u(l0))+8))
	if c < f {
		goto f
	}
	o = c
g:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	G = m.T0[F].(func(*base.Module, i, i, i, i) i)(m, n, g, g+o<<1, l3+-1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = Fn22666(m, A, b+4, i(u(G)>>1), l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	N = base.B2i32(e < 0)
	if e < 0 {
		goto h
	}
	q = d
i:
	O = *I(p.Add(a, v(u(d))+4))
	if e < 0 {
		goto j
	}
	r = e
k:
	P = Fn22693(m, b, q, r<<1, l5)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = P
c:
	W = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < W {
		goto l
	}
	X = *I(p.Add(a, v(u(b))+4))
	Y = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, X, Y<<1)
	a = m.M
l:
	m.G0 = b + 16
	return h
b:
	return 0
a:
	R = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < T {
		goto m
	}
	U = *I(p.Add(a, v(u(b))+4))
	V = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, U, V<<1)
	a = m.M
m:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto b
d:
	g = B
	goto e
f:
	o = D
	goto g
h:
	q = L
	goto i
j:
	r = O
	goto k
}
func Fn22707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, b, f, q, r, c, s, k, t, w, x, y, z, A, B, C i
	var D, E, F, G, H, J, K, L, N, d, l, g, O, e, n, h i
	var P i
	var Q, R, T j
	_ = K
	o = m.G0
	b = o - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l4
	f = Fn9013(m, 72, 9685386)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = Fn9646(m, b+16, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	k = Fn22708(m, f, c, l2, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < C {
		goto g
	}
	D = *I(p.Add(a, u(c)))
	E = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, D, E&2147483647)
	a = m.M
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4))) = l5
	F = *I(p.Add(a, v(u(b))+28))
	Fn22709(m, k+20, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn22698(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn22710(m, H, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
h:
	e = *I(p.Add(a, v(u(b))+28))
	n = 0
	*I(p.Add(a, v(u(b))+28)) = n
	if e == n {
		goto c
	}
	if e == 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if h == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = h
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, h, P-h)
	a = m.M
i:
	Fn9018(m, e, 12)
	a = m.M
c:
	m.G0 = b + 32
	return f
a:
	N = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	l = 0
	*I(p.Add(a, v(u(b))+28)) = l
	if d == l {
		goto d
	}
	if d == 0 {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if g == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = g
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn9018(m, g, O-g)
	a = m.M
j:
	Fn9018(m, d, 12)
	a = m.M
d:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	return 0
e:
	*I(p.Add(a, u(b))) = 0
	Fn52178(m, 1037, 1024, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto h
b:
	A = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9016(m, f)
	a = m.M
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto a
f:
	w = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < x {
		goto k
	}
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, y, z&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto b
}
func Fn23602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, l, z, A, d, C, n, D, o, g, q, r, E, F, c, G i
	var H, K, h, s, L, k, N, O, P, Q, R, S, T, t, w, x i
	var e i
	var U, y j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	l = 1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	d = m.T0[A].(func(*base.Module, i) i)(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if d == -1 {
		e = l
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	D = *I(p.Add(a, v(u(l2))+4))
	if f != 0 {
		goto c
	}
	o = 18
d:
	g = d + o
	if u(D+g) <= u(n) {
		goto e
	}
	q = 512
	if u(q) < u(g) {
		goto f
	}
	r = q
g:
	E = Fn28751(m, l2, r+n+-1, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		e = l
		goto b
	}
e:
	c = *I(p.Add(a, u(l2)))
	if f != 0 {
		h = f
		s = 0
		goto h
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 8))) = 7
	H = 1
	*B(p.Add(a, v(u(c))+4)) = b(H)
	*I(p.Add(a, u(c))) = G
	K = *I(p.Add(a, v(u(l1))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = K
	U = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = U | 35184372088832
	h = 13
	s = 9
h:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 9, 4)))
	*I(p.Add(a, v(u(c))+9)) = L + 1
	k = c + h
	N = *I(p.Add(a, u(l1)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 4))) = R
	S = 1
	*B(p.Add(a, u(k))) = b(S)
	if d == 0 {
		goto i
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	base.MemoryCopy(m, k+5, T, d)
i:
	t = d + h
	*I(p.Add(a, v(u(l2))+4)) = t + 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = c + 9
	w = 0
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	x = t + s + -4
	if base.I32_wrap_i64(j(v(y)>>9))&1073741823 == x {
		e = w
		goto b
	}
	*J(p.Add(a, v(u(l0))+16)) = y&-4947802324481 | base.I64_extend_i32_u(x&1073741823)<<9
	e = w
b:
	return e
a:
	return 0
c:
	o = 5
	goto d
f:
	r = g
	goto g
}
func Fn23939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, x, e, c, y, l, z, A, B, C, D, d, E, b, n, g i
	var o, q, r, s, t, w, h, k, F, G, H i
	var J j
	f = 0
	x = m.G0
	e = x - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = f
	c = Fn9782(m, e+4, l2, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	l = Fn23946(m, l0+28, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if l == 0 {
		k = f
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, u(l4))) = E
	b = *I(p.Add(a, v(u(d))+4))
	if b == 0 {
		k = f
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	g = *I(p.Add(a, v(u(b))+16))
	if g == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4))) = n
d:
	o = b + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = g
	q = *I(p.Add(a, v(u(b))+8))
	r = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = q
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if b != s {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if b == t {
		goto f
	}
	w = t
g:
	*I(p.Add(a, v(u(l0))+48)) = w
e:
	h = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = h
	if h == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4))) = o
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = l1
	*I(p.Add(a, v(u(b))+20)) = d
	*I(p.Add(a, u(d))) = b
	k = b
a:
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < F {
		goto i
	}
	G = *I(p.Add(a, u(c)))
	H = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
i:
	m.G0 = e + 16
	return k
c:
	A = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < B {
		goto j
	}
	C = *I(p.Add(a, u(c)))
	D = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, C, D&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
b:
	return 0
f:
	w = 0
	goto g
}
func Fn23994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aQ, b, aR, X, Y, Z, z, aa, A, ab, aS, c, ac, aT, aU, q i
	var ad, ae, aV, af, aW, ag, aX, aY, aZ, B, ah, a0, d, ai, a1, a2 i
	var r, C, aj, a3, ak, a4, al, a5, a6, a7, D, E, am, an, s, k i
	var F, t, G, w, H, ao, K, ap, L, a8, a9, N, aq, f, ba, bb i
	var h, O, P, Q, ar, as, bc, at, au, bd, av, be, aw, R, ax, bf i
	var bg, ay, az, bh, bi, l, x, aA, aB, bj, aC, aD, aE, bk, aF, bl i
	var aG, bm, aH i
	var e, bn, g, aI, S, T, aJ, aK, y, n, U, o, aL, bo, bp, aM j
	var aN, V, W, aO, aP, bq j
	aQ = m.G0
	b = aQ - 96
	m.G0 = b
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if aR != X {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = e
	*J(p.Add(a, u(l0))) = e
b:
	m.G0 = b + 96
	return
d:
	Y = base.I32_wrap_i64(j(v(e) >> 32))
	if X == Y {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = e
		bn = *J(p.Add(a, u(l1)))
		*J(p.Add(a, u(l0))) = bn
		goto b
	}
	g = *J(p.Add(a, u(l1)))
	aI = 32
	S = *J(p.Add(a, u(l2)))
	Z = base.I32_wrap_i64(j(v(S) >> (uint(aI) % 64)))
	if base.I32_wrap_i64(j(v(g)>>(uint(aI)%64)))+1 != Z {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = g
	*J(p.Add(a, v(u(b))+16)) = g
	*J(p.Add(a, v(u(b))+8)) = e
	z = 64
	aa = 16
	A = b + aa
	ab = 8
	aS = m.G0
	c = aS - z
	m.G0 = c
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 20, 4)))
	q = 2
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	ae = 67108860
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aT+aU<<(uint(q)%32)+i(u(ad)>>6)&ae)), 0, 4)))
	af = 255
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV+ad&af<<(uint(q)%32))), 0, 4)))
	T = *J(p.Add(a, u(A)))
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(b+ab)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aJ
	*J(p.Add(a, u(c))) = T
	aK = T + 4294967296
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = aK
	*J(p.Add(a, v(u(c))+16)) = aK
	*J(p.Add(a, v(u(c))+48)) = aJ
	*J(p.Add(a, v(u(c))+40)) = T
	Fn24040(m, c+24, c+aa, c+ab, c)
	a = m.M
	y = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+z)), 0, 8))) = y
	ag = base.I32_wrap_i64(y)
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 20, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aX+aY<<(uint(q)%32)+base.I32_wrap_i64(j(v(y)>>38))&ae)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aZ+base.I32_wrap_i64(j(v(y)>>32))&af<<(uint(q)%32))), 0, 4))) = aW
	m.G0 = c + z
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = e
	bq = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, u(l0))) = bq
	goto b
e:
	if Z+1 == Y {
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = g
		*J(p.Add(a, v(u(b))+32)) = g
		*J(p.Add(a, v(u(b))+24)) = e
		B = 64
		ah = 24
		a0 = m.G0
		d = a0 - B
		m.G0 = d
		n = *J(p.Add(a, base.MemoryEA(m, v(u(b+ah)), 0, 8)))
		ai = base.I32_wrap_i64(n)
		a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
		a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 20, 4)))
		r = 2
		U = 32
		C = base.I32_wrap_i64(j(v(n)>>(uint(U)%64))) + -1
		aj = 67108860
		a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a1+a2<<(uint(r)%32)+i(u(C)>>6)&aj)), 0, 4)))
		ak = 255
		a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3+C&ak<<(uint(r)%32))), 0, 4)))
		o = *J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = o
		aL = base.I64_extend_i32_u(C)<<(uint(U)%64) | n&4294967295
		*J(p.Add(a, v(u(d))+8)) = aL
		*J(p.Add(a, u(d))) = n
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8))) = o
		*J(p.Add(a, v(u(d))+48)) = aL
		*J(p.Add(a, v(u(d))+40)) = n
		Fn24041(m, d+ah, d+16, d+8, d)
		a = m.M
		bo = *J(p.Add(a, v(u(d))+32))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+B)), 0, 8))) = bo
		al = base.I32_wrap_i64(o)
		a5 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
		a6 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 20, 4)))
		a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a5+a6<<(uint(r)%32)+base.I32_wrap_i64(j(v(o)>>38))&aj)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(a7+base.I32_wrap_i64(j(v(o)>>(uint(U)%64)))&ak<<(uint(r)%32))), 0, 4))) = a4
		m.G0 = d + B
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = g
	*J(p.Add(a, v(u(b))+72)) = e
	*J(p.Add(a, v(u(b))+56)) = g
	*J(p.Add(a, v(u(b))+48)) = S
	*J(p.Add(a, v(u(b))+40)) = e
	D = b + 64
	E = b + 56
	am = b + 48
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	k = an - s
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8)))
	aM = 32
	aN = j(v(bp) >> (uint(aM) % 64))
	F = base.I32_wrap_i64(aN)
	V = *J(p.Add(a, u(am)))
	W = j(v(V) >> (uint(aM) % 64))
	t = base.I32_wrap_i64(W)
	G = F - t
	if k == G {
		goto f
	}
	H = G
	K = k
	w = H
	ao = K
g:
	ap = base.I32_rem_s(ao, w)
	if ap != 0 {
		H = ap
		K = w
		w = H
		ao = K
		goto g
	}
	L = *I(p.Add(a, u(E)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 20, 4)))
	N = a8 + a9<<2
	aq = w + s
h:
	f = aq + -1
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(N+i(u(f)>>6)&67108860)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba+f&255<<2)), 0, 4)))
	O = f + k
	Q = f
	h = O
	P = Q
i:
	ar = 6
	as = 67108860
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(N+i(u(P)>>(uint(ar)%32))&as)), 0, 4)))
	at = 255
	au = 2
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(N+i(u(h)>>(uint(ar)%32))&as)), 0, 4)))
	av = bd + h&at<<(uint(au)%32)
	be = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bc+P&at<<(uint(au)%32))), 0, 4))) = be
	aw = F - h
	if k < aw {
		goto j
	}
	R = an - aw
k:
	if R != f {
		O = R
		Q = h
		h = O
		P = Q
		goto i
	}
	*I(p.Add(a, u(av))) = bb
	if f != s {
		aq = f
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = G + s
l:
	goto c
f:
	if W == aN {
		goto a
	}
	aO = *J(p.Add(a, u(E)))
	aP = j(v(aO) >> 32)
	if aP == W {
		goto a
	}
	ax = base.I32_wrap_i64(V)
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 20, 4)))
	ay = 2
	az = base.I32_wrap_i64(aO)
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 20, 4)))
	l = base.I32_wrap_i64(aP)
	x = 0
m:
	aA = 6
	aB = 67108860
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bh+bi<<(uint(ay)%32)+i(u(l)>>(uint(aA)%32))&aB)), 0, 4)))
	aC = 255
	aD = 2
	aE = bj + l&aC<<(uint(aD)%32)
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	aF = t + x
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bf+bg<<(uint(ay)%32)+i(u(aF)>>(uint(aA)%32))&aB)), 0, 4)))
	aG = bl + aF&aC<<(uint(aD)%32)
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	*I(p.Add(a, u(aE))) = bm
	*I(p.Add(a, u(aG))) = bk
	if t+-1 == l {
		goto a
	}
	aH = 1
	if t-F+1+x != 0 {
		l = l + aH
		x = x + aH
		goto m
	}
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = V
	goto l
j:
	R = h + k
	goto k
}
func Fn24363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, l, n, o, q, r, s, t, w, f, b, x, y, z, A, B i
	var C, D, E, c, F, g, h, G, H, J, K, L, j, N, k, O i
	var e, P, Q i
	_, _ = K, P
	d = 0
	if l2 == d {
		e = d
		goto b
	}
	if l3 == 0 {
		e = d
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 116, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 12 {
		b = 0
		goto f
	}
	r = *I(p.Add(a, u(l2)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 672, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 15 {
		goto g
	}
	f = 0
h:
	b = f
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 116, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 12 {
		goto i
	}
	B = *I(p.Add(a, u(l3)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 672, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 15 {
		goto j
	}
	c = 0
k:
	if b == 0 {
		goto l
	}
	if c == 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	if F == 14814388 {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = h
	if h != 14814388 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 168, 4))) = g
m:
	G = *I(p.Add(a, v(u(b))+164))
	*I(p.Add(a, v(u(c))+164)) = G
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4)))
	*I(p.Add(a, v(u(c))+172)) = H + J
d:
	return l3
c:
	P = Fn19079(m, b, l3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return l2
b:
	return e
a:
	return 0
g:
	f = l2
	goto h
e:
	j = Fn9693(m, 184, l0, 9685386)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if j != 0 {
		goto n
	}
	return 0
i:
	if b != 0 {
		goto c
	}
	goto e
j:
	c = l3
	goto k
l:
	if c == 0 {
		goto e
	}
	K = Fn24404(m, l3, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
n:
	k = Fn24405(m, j, l1, l2, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 9760504
	e = k
	goto b
}
func Fn25227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var z, c, h, e, A, l, C, D, E, F, f, d, j, G, n, o i
	var q, r, k, H, g, J, s, t, K, L, w, x, y i
	_ = J
	z = m.G0
	c = z - 16
	m.G0 = c
	h = l1 + -1
	if l2 == 0 {
		goto c
	}
	if l2 == 15060140 {
		goto c
	}
	if l5 != l2 {
		goto e
	}
c:
	if u(l4) < u(h) {
		goto f
	}
	e = h
g:
	if e == 0 {
		goto h
	}
	base.MemoryCopy(m, l0, l3, e)
h:
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 1))) = b(A)
	y = e
i:
	m.G0 = c + 16
	return y
e:
	l = l0 + h
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 108, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 36, 4)))
	f = l3
	d = l0
j:
	j = m.T0[D].(func(*base.Module, i, i, i, i) i)(m, l5, c+12, f, l3+l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if j < 1 {
		goto k
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if n != 0 {
		q = j
		r = n
		goto d
	}
b:
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = x
	y = d - l0
	goto i
f:
	e = l4
	goto g
d:
	k = m.T0[F].(func(*base.Module, i, i, i, i) i)(m, l2, r, d, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if 0 < k {
		w = k
		goto l
	}
	if k != 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(c))+12))
	J = base.B2i32(u(g) < 65536)
	if u(g) < 65536 {
		goto m
	}
	s = 9
n:
	if u(l) <= u(d+s) {
		goto b
	}
	*I(p.Add(a, u(c))) = g
	if u(g) < 65536 {
		goto o
	}
	t = 763943
p:
	K = Fn9423(m, d, 9, t, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	w = K
l:
	f = f + q
	d = d + w
	goto j
k:
	if j != 0 {
		goto b
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = o
	q = 1
	r = o
	goto d
a:
	return 0
m:
	s = 6
	goto n
o:
	t = 763956
	goto p
}
func Fn25247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, e, s, f, t, w, x, c, d, y, z, A, C, n, D, E i
	var o, F, G, K i
	var g, k, q, l j
	r = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = *I(p.Add(a, v(u(e))+4))
	if u(s-f) < 136 {
		goto a
	}
	*I(p.Add(a, v(u(e))+4)) = f + 136
	c = f
b:
	if c == 0 {
		goto c
	}
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(d)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = d
	g = -4436860832214679552
	*J(p.Add(a, v(u(c))+88)) = g
	k = 0
	*J(p.Add(a, v(u(c))+80)) = k
	*J(p.Add(a, v(u(c))+72)) = g
	*J(p.Add(a, v(u(c))+64)) = g
	q = -4616189618054758400
	*J(p.Add(a, v(u(c))+56)) = q
	*I(p.Add(a, v(u(c))+48)) = d
	*J(p.Add(a, v(u(c))+40)) = k
	l = 1
	*J(p.Add(a, v(u(c))+32)) = l
	*J(p.Add(a, v(u(c))+24)) = l
	*J(p.Add(a, v(u(c))+16)) = q
	*J(p.Add(a, v(u(c))+4)) = k
	y = 255
	*B(p.Add(a, v(u(c))+3)) = b(y)
	*I(p.Add(a, v(u(c))+104)) = d
	*H(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 2))) = h(d)
	z = i(*B(p.Add(a, v(u(c))+2)))
	A = z & 252
	*B(p.Add(a, v(u(c))+2)) = b(A)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = l
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = l3
	*I(p.Add(a, v(u(c))+100)) = l2
	*I(p.Add(a, v(u(c))+96)) = l1
	C = 25
	*B(p.Add(a, u(c))) = b(C)
	n = 2
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	if D&n != 0 {
		o = n
		goto d
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
	o = E & 2
d:
	F = base.B2i32(u(l3) < 2) & l4
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))) = b(F)
	G = i(*B(p.Add(a, v(u(c))+2)))
	K = G&253 | o
	*B(p.Add(a, v(u(c))+2)) = b(K)
	return c
a:
	t = Fn52150(m, e, 136)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		c = t
		goto b
	}
	m.ExcPending = 0
	m.G0 = r
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
}
func Fn25678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, w, x, y, n, t, z, A, c, B, C, f, g, d, b, O i
	var P, D, Q, E, R, F, S, T, U, G, o, h, k, H, l, q i
	var K, r, V, W, X, Y, L, Z, aa i
	var N, s, ab j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 520, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	x = *I(p.Add(a, v(u(e))+4))
	N = 0
	y = 0
	n = e
	t = w
	z = w
	A = e
	c = x
	B = x
e:
	C = 2
	s = N
	f = y
	g = z
	d = A
	b = B
b:
	if b == g {
		goto f
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	D = 2
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(O+P<<(uint(D)%32)+i(u(b)>>6)&67108860)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(Q+b&255<<(uint(D)%32))), 0, 4)))
	if E != 0 {
		o = f
		h = g
		k = d
		H = b
		l = E
		goto g
	}
f:
	if f&1 == 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(e))+8))
	if c == R {
		goto a
	}
	if c == t {
		goto a
	}
	F = 0
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(S+T<<2+i(u(c)>>8)<<(uint(C)%32))), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(U+c&255<<(uint(C)%32))), 0, 4)))
	if G == F {
		goto a
	}
	o = F
	h = t
	k = n
	H = c
	l = G
g:
	q = H + 1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1060, 4)))
	r = *I(p.Add(a, v(u(l))+520))
	if r == 0 {
		goto h
	}
	if K != 0 {
		goto i
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	W = *I(p.Add(a, v(u(r))+4))
	N = s
	y = 1
	n = k
	t = h
	z = V
	A = r
	c = q
	B = W
	goto e
c:
	return 1
j:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 1060, 4)))
	if L == 0 {
		goto k
	}
	Z = Fn25677(m, l0, l1, l3, l4, L, s, l5)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	if Z != 0 {
		goto c
	}
k:
	return 0
a:
	goto j
h:
	if K != 0 {
		f = o
		g = h
		d = k
		b = q
		goto b
	}
	ab = *J(p.Add(a, v(u(l))+48))
	s = ab | s
	f = o
	g = h
	d = k
	b = q
	goto b
i:
	X = Fn25678(m, l0, l1, l, l3, l4, l5)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	if X == 0 {
		f = o
		g = h
		d = k
		b = q
		goto b
	}
	goto c
d:
	return 0
}
func Fn25729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, y, f, h, q, z, e, A, k, C, l, r, D, s, E, F i
	var G, g, n, t, H, J, K, L, N, O, w, P, o, Q, R, S i
	var T, U, V, W, X, Y, Z, aa, x, ab, ac, c i
	var ad j
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(d)
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 148, 4)))
	if y != 0 {
		c = d
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1708, 4)))
	if q == 0 {
		c = d
		goto a
	}
	z = i(*B(p.Add(a, v(u(h))+1695)))
	if z != 0 {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 116, 4)))
	if A == 9 {
		c = d
		goto a
	}
	k = *I(p.Add(a, v(u(e))+44))
	if k == 0 {
		goto b
	}
	C = *I(p.Add(a, v(u(e))+72))
	l = C
	r = k
d:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if D != 0 {
		goto b
	}
	s = r + -1
	if s != 0 {
		l = l + 4
		r = s
		goto d
	}
	E = *I(p.Add(a, v(u(h))+160))
	F = *I(p.Add(a, v(u(e))+52))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E+F*112)), 52, 4)))
	g = G
	n = 0
	t = k
e:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	J = *I(p.Add(a, u(f)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 100, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, f, H)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L == 0 {
		goto f
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+18)), 0, 1))))
	if O&4 == 0 {
		goto g
	}
f:
	w = t + -1
	if w != 0 {
		g = g + 24
		n = n + 4
		t = w
		goto e
	}
b:
	c = 0
a:
	return c
g:
	P = *I(p.Add(a, v(u(e))+68))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(P+n)), 0, 4)))
	if o == 0 {
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 80, 4)))
	S = m.T0[R].(func(*base.Module, i, i, i) i)(m, o, l2, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	if S == 0 {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 188, 4)))
	ad = m.T0[V].(func(*base.Module, i) j)(m, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if ad&-2305843009213693953 != 0 {
		x = 0
		goto h
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 76, 4)))
	Z = Fn25698(m, l2, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	x = Z
h:
	ab = Fn25728(m, l0, f, l2, x, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if ab != 0 {
		c = 1
		goto a
	}
	goto b
c:
	return 0
}
func Fn25961(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var r, n, s, o, t, g, d, b, w, x, y, z, A, B, C, D i
	var E, f, F, h, G, H, J, c, K, L, N, O, P, Q, k, q i
	var e, R, S, T, l j
	r = m.G0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if n == o {
		goto d
	}
	t = m.G1
	g = n
	d = 0
	e = 0
e:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 188, 4)))
	R = m.T0[x].(func(*base.Module, i) j)(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if R&l1 == 0 {
		k = d
		l = e
		goto b
	}
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 188, 4)))
	S = m.T0[A].(func(*base.Module, i) j)(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if S&e != 0 {
		k = d
		l = e
		goto b
	}
	if d == 0 {
		goto c
	}
	C = Fn25916(m, d, b, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(t+380)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	h = *I(p.Add(a, v(u(f))+4))
	if u(F-h) < 8 {
		goto f
	}
	*I(p.Add(a, v(u(f))+4)) = h + 8
	c = h
g:
	if c != 0 {
		goto h
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 0
c:
	O = *I(p.Add(a, u(b)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 188, 4)))
	T = m.T0[P].(func(*base.Module, i) j)(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = b
	l = T | e
b:
	q = *I(p.Add(a, u(g)))
	if q != o {
		g = q
		d = k
		e = l
		goto e
	}
d:
	return
a:
	return
f:
	G = Fn52150(m, f, 8)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		c = G
		goto g
	}
	m.ExcPending = 0
	m.G0 = r
	Fn8954(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = C
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, v(u(l2))+4)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = c
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, v(u(l2))+8)) = N + 1
	goto c
}
func Fn26093(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, A, c, q, C, D, E, F, d, G, H, K, L, e, r, s i
	var N, f, O, g, h, t, w, x, P, Q, R, S, k i
	var l, y, T, z, n, U, V j
	o = 0
	A = m.G0
	c = A - 48
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 84, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 2 {
		k = o
		goto b
	}
	d = *I(p.Add(a, u(l1)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))))
	if G != 11 {
		k = o
		goto b
	}
	H = *I(p.Add(a, u(d)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 140, 4)))
	l = m.T0[K].(func(*base.Module, i) j)(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 2
	*I(p.Add(a, v(u(c))+16)) = 0
	*J(p.Add(a, v(u(c))+8)) = 0
	y = 63
	T = j(v(l) >> (uint(y) % 64))
	*B(p.Add(a, v(u(c))+36)) = b(T)
	z = l >> (uint(y) % 64)
	n = l ^ z - z
	*I(p.Add(a, v(u(c))+32)) = base.I32_wrap_i64(n) & 16777215
	e = base.I32_wrap_i64(j(v(n) >> 24))
	r = 63
	*I(p.Add(a, v(u(c))+28)) = e & r
	s = 6
	*I(p.Add(a, v(u(c))+24)) = i(u(e)>>(uint(s)%32)) & r
	*I(p.Add(a, v(u(c))+20)) = i(u(e)>>12) & 1023
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = Fn9693(m, 256, N, 9685386)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	g = 14720984
	h = s
d:
	U = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	V = base.I64_rem_u_s(n&16777215, U)
	if V != 0 {
		w = h
		goto e
	}
	t = h + -1
	if t != 0 {
		g = g + 8
		h = t
		goto d
	}
	w = 0
e:
	x = Fn19395(m, f, c+8, w)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5884, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4)))
	if R == 3 {
		goto f
	}
	Fn24138(m, l0, l1, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	*I(p.Add(a, u(l1))) = x
c:
	k = base.B2i32(f == 0)
b:
	m.G0 = c + 48
	return k
a:
	return 0
}
func Fn26171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, d, k, l, e, z, A, n, b, f, c, o, g, q, r, B i
	var s, t, C, h, w, D, E, F, G, H, J, K, L, N, O, j i
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, x i
	var ae i
	_, _, _ = N, U, Y
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	l = k << 2
	e = (l + 7) & -8
	if u(y-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = d + e
	b = d
	f = k
	c = l
c:
	o = b + c
	if f == 0 {
		goto d
	}
	g = 0
	q = l2
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 4))) = B
	s = g + 4
	if c != s {
		g = s
		q = r
		goto e
	}
	t = 1
	Fn26175(m, b, o, 62-base.I32_clz(f)<<(uint(t)%32), t)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = b
	w = c
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 88, 4)))
	m.T0[E].(func(*base.Module, i))(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l4 == 0 {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 48, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i, i) i)(m, l1, G, H, J)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
g:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	S = *I(p.Add(a, u(l1)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 48, 4)))
	U = m.T0[T].(func(*base.Module, i, i, i, i) i)(m, l1, P, Q, R)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 48, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i) i)(m, l1, l3, 1, 15078284)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, u(l1)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 92, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto h
	}
	x = w + -4
	if x != 0 {
		h = h + 4
		w = x
		goto f
	}
	return 0
b:
	z = Fn52150(m, l0, e)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		n = *I(p.Add(a, v(u(l2))+8))
		b = z
		f = n
		c = n << 2
		goto c
	}
a:
	return 0
d:
	Fn26175(m, b, o, 0, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	return 0
h:
	return -1
}
func Fn26442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, n, o, q, r, g, s, t, w, x, y, h, z, A, B, C i
	var D, E, b, F, G, H, J, c, K, L, N, O, j, l, P, Q i
	var R, S, d, T, V, W, e, X, Y, Z i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4288, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 1 {
		goto d
	}
	g = *I(p.Add(a, v(u(l0))+v(k[6])))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		j = 0
		goto e
	}
d:
	y = *I(p.Add(a, v(u(l0))+v(k[5])))
	h = Fn24176(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 76, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4))) = C
	E = *I(p.Add(a, v(u(l0))+v(k[6])))
	b = *I(p.Add(a, v(u(l0))+v(k[5])))
	*I(p.Add(a, v(u(l0))+v(k[6]))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = E
	F = *I(p.Add(a, u(b)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 84, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.AtomicStore32_8(m, l0, i(3296), H)
	c = *I(p.Add(a, v(u(l0))+v(k[6])))
	if c == 0 {
		goto f
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 108, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(3300), 4))), u(N))
f:
	j = 1
e:
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 572, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9076, 4))) = 1
	P = Fn26443(m, l3, l0, l1, l2, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto g
	}
	Fn24149(m, l0+3304, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
g:
	if j == 0 {
		goto h
	}
	Fn24177(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	d = *I(p.Add(a, v(u(l0))+v(k[7])))
	if d == 0 {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, 0, 17708196, 4)))
	if u(T) <= u(V) {
		goto b
	}
	Fn23191(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	e = *I(p.Add(a, v(u(l0))+v(k[8])))
	if e == 0 {
		goto c
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 17708196, 4)))
	if u(X) <= u(Y) {
		goto c
	}
	Fn23191(m, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	return
a:
	return
}
func Fn26497(m *base.Module, l0 float64) float64 {
	a := m.M
	var c, g, G, h j
	var b, q, r, H, s i
	var I, K, t, w, e, l, L, N, O, P, Q, R, n, x, y, o d
	var z, f, A, B, C, E, F d
	_ = H
	c = base.I64_reinterpret_f64(l0)
	b = base.I32_wrap_i64(j(v(c)>>52)) & 2047
	if u(b+-969) < 63 {
		r = b
		goto a
	}
	if 969 <= u(b) {
		goto c
	}
	return d(1)
a:
	H = 0
	t = *D(p.Add(a, base.MemoryEA(m, 0, 9729448, 8)))
	w = base.F64_add(l0, t)
	e = base.F64_sub(l0, base.F64_sub(w, t))
	l = base.F64_mul(e, e)
	L = *D(p.Add(a, base.MemoryEA(m, 0, 9729488, 8)))
	N = *D(p.Add(a, k[9]))
	O = *D(p.Add(a, k[10]))
	P = *D(p.Add(a, k[11]))
	Q = *D(p.Add(a, k[12]))
	g = base.I64_reinterpret_f64(w)
	s = base.I32_wrap_i64(g) << 4 & 2032
	R = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 9729496, 8)))
	n = base.F64_add(base.F64_mul(base.F64_mul(l, l), base.F64_add(base.F64_mul(e, L), N)), base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(e, O), P)), base.F64_add(base.F64_mul(e, Q), R)))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(s+i(k[13]))), 0, 8)))
	h = g<<45 + G
	if r != 0 {
		goto d
	}
	if g&2147483648 != 0 {
		goto e
	}
	x = base.F64_reinterpret_i64(h + -4503599627370496)
	y = base.F64_add(base.F64_mul(x, n), x)
	E = base.F64_add(y, y)
f:
	return E
c:
	if u(b) < 1033 {
		goto b
	}
	if c != -4503599627370496 {
		goto g
	}
	return d(0)
b:
	if 9302747980287180800 < v(c<<1) {
		goto h
	}
	q = b
i:
	r = q
	goto a
g:
	if b == 2047 {
		return base.F64_add(l0, d(1))
	}
	if !(c < 0) {
		I = Fn9790(m, 0, d(3.105036184601418e+231))
		a = m.M
		return I
	}
	if v(c) < 13875814752300564480 {
		goto b
	}
	K = Fn9790(m, 0, d(1.2882297539194267e-231))
	a = m.M
	return K
h:
	q = 0
	goto i
d:
	F = base.F64_reinterpret_i64(h)
	return base.F64_add(base.F64_mul(F, n), F)
e:
	o = base.F64_reinterpret_i64(h + 4602678819172646912)
	z = base.F64_mul(o, n)
	f = base.F64_add(z, o)
	if base.F64_lt(f, d(1)) == 0 {
		C = f
		goto j
	}
	A = d(1)
	B = base.F64_add(f, A)
	C = base.F64_add(base.F64_add(B, base.F64_add(base.F64_add(z, base.F64_sub(o, f)), base.F64_add(f, base.F64_sub(A, B)))), d(-1))
j:
	E = base.F64_mul(C, d(2.2250738585072014e-308))
	goto f
}
func Fn26796(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, c, y, z, h, A, C, D, l, g, E, F, d, e, G, H i
	var K, n, L, N, O, P, o, Q, q, R, S, T, r, U, V, W i
	var s, X, t, w, Y, Z, f i
	var aa j
	x = m.G0
	c = x - 1232
	m.G0 = c
	y = Fn15245(m, l1, 32768)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		f = 1
		goto b
	}
	h = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1500, 4)))
	C = Fn23878(m, l1, 0, h, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		f = h
		goto b
	}
	l = 305464
	g = 118652
	E = Fn9478(m, l)
	a = m.M
	F = Fn9478(m, g)
	a = m.M
	d = Fn15140(m, c+32, l, E, g, F, g, 11)
	a = m.M
	e = Fn23976(m, l1, d, 11, 2048)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = e
	if e == 0 {
		goto d
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 32, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 224, 4)))
	if n == 0 {
		t = e
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	O = m.T0[n].(func(*base.Module, i, i, i) i)(m, L, N, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+16))
	if O != 0 {
		t = o
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 32, 4)))
	if q != 0 {
		goto e
	}
	s = 842672
f:
	aa = *J(p.Add(a, v(u(d))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aa
	*I(p.Add(a, u(c))) = s
	Fn52178(m, 1726, 0, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	f = 1
b:
	m.G0 = c + 1232
	return f
a:
	return 0
c:
	w = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = w
	*I(p.Add(a, v(u(c))+24)) = l1
	*I(p.Add(a, v(u(c))+16)) = 10809340
	*B(p.Add(a, v(u(c))+20)) = b(w)
	Y = Fn28112(m, c+16, l1, t, 10812328)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = Y
	goto b
e:
	R = 0
	S = *I(p.Add(a, base.MemoryEA(m, 0, 17821000, 4)))
	T = *I(p.Add(a, k[14]))
	if T < R {
		goto g
	}
	r = 17821000
h:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(r+U<<2)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	s = W
	goto f
g:
	r = S
	goto h
}
func Fn27298(m *base.Module, l0 int32) {
	a := m.M
	var o, c, d, q, f, r, s, e, t, w, x, y, g, z, A, C i
	var D, E, F, h, G, k, l, n, H, J, K, L, N i
	var O j
	_, _, _, _, _, _, _ = s, A, G, H, J, K, N
	o = m.G0
	c = o - 16
	m.G0 = c
	d = l0 + 8
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if q&15 != 0 {
		goto d
	}
	f = 0
	r = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if r == f {
		goto e
	}
d:
	s = Fn9547(m, d, 0)
	a = m.M
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 10213128
	e = l0 + -4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = t
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(w)
	x = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20564(m, c, x, c+4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	g = *I(p.Add(a, u(c)))
	if g != 0 {
		goto f
	}
	*I(p.Add(a, u(e))) = 0
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	A = Fn9550(m, d)
	a = m.M
	if z != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	return
b:
	return
a:
	Fn52411(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9058(m, e)
	a = m.M
	goto c
f:
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(6288), 4)))))
	if C == 1053 {
		goto g
	}
	D = *I(p.Add(a, u(c)))
	Fn24131(m, D, 3024)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto h
	}
g:
	k = 0
	*I(p.Add(a, u(e))) = k
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	n = *I(p.Add(a, u(c)))
	if n == k {
		goto i
	}
	H = Fn9550(m, n+3128)
	a = m.M
	K = Fn9550(m, d)
	a = m.M
	if l&1 == 0 {
		goto c
	}
	goto a
h:
	F = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if h == 0 {
		goto j
	}
	G = Fn9550(m, h+3128)
	a = m.M
j:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto b
i:
	J = Fn9550(m, d)
	a = m.M
	if l&1 == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn27532(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, d, c, h, k, l, e, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G i
	var H, K, L j
	_, _, _, _ = h, l, q, x
	f = m.G0
	b = f - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	g = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17907324, 4)))
	if d == g {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	h = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(132), 4))), base.Ui32(i(1))))
	k = 0
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if e == k {
		goto c
	}
	Fn27522(m, b, e, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
e:
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < r {
		goto f
	}
	s = *I(p.Add(a, v(u(b))+16))
	t = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, s, t&2147483647)
	a = m.M
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = w
	K = *J(p.Add(a, u(b)))
	*J(p.Add(a, v(u(b))+16)) = K
	x = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(132), 4))), base.Ui32(i(1))))
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 3
	y = Fn7977(m, b+16, 0, 10)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = y
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < E {
		goto g
	}
	F = *I(p.Add(a, v(u(b))+16))
	G = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, F, G&2147483647)
	a = m.M
g:
	m.G0 = b + 32
	return
a:
	A = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+16))
	D = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, u(b))) = 0
	goto e
d:
	o = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(132), 4))), base.Ui32(i(1))))
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto a
}
func Fn28952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, e, f, g, h, j, c, k, l, n, o, q, r, s, t, w i
	var b, x, y, z, A, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q, R, S, T, U, V, W, X i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = Fn28878(m, l4, d, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, u(l1)))
	c = Fn28878(m, l4, h, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	if c == 0 {
		goto b
	}
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = n
	*I(p.Add(a, u(l2))) = l
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, u(l0)))
	r = Fn28878(m, l4, o, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = w
	*I(p.Add(a, u(l1))) = t
b:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	F = *I(p.Add(a, u(l2)))
	G = Fn28878(m, l4, E, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto c
	}
	J = *I(p.Add(a, u(l2)))
	K = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = K
	*I(p.Add(a, u(l3))) = J
	L = *I(p.Add(a, u(l2)))
	N = *I(p.Add(a, u(l1)))
	O = Fn28878(m, l4, L, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = *I(p.Add(a, u(l1)))
	R = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = R
	*I(p.Add(a, u(l2))) = Q
	S = *I(p.Add(a, u(l1)))
	T = *I(p.Add(a, u(l0)))
	U = Fn28878(m, l4, S, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto c
	}
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = X
	*I(p.Add(a, u(l1))) = W
c:
	return
a:
	return
d:
	b = *I(p.Add(a, u(l0)))
	if c != 0 {
		x = *I(p.Add(a, u(l2)))
		*I(p.Add(a, u(l0))) = x
		*I(p.Add(a, u(l2))) = b
		goto b
	}
	y = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = y
	*I(p.Add(a, u(l1))) = b
	z = *I(p.Add(a, u(l2)))
	A = Fn28878(m, l4, z, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	C = *I(p.Add(a, u(l1)))
	D = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = D
	*I(p.Add(a, u(l2))) = C
	goto b
}
func Fn28962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, e, f, g, h, j, c, k, l, n, o, q, r, s, t, w i
	var b, x, y, z, A, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q, R, S, T, U, V, W, X i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = Fn28961(m, l4, d, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, u(l1)))
	c = Fn28961(m, l4, h, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	if c == 0 {
		goto b
	}
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = n
	*I(p.Add(a, u(l2))) = l
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, u(l0)))
	r = Fn28961(m, l4, o, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = w
	*I(p.Add(a, u(l1))) = t
b:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	F = *I(p.Add(a, u(l2)))
	G = Fn28961(m, l4, E, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto c
	}
	J = *I(p.Add(a, u(l2)))
	K = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = K
	*I(p.Add(a, u(l3))) = J
	L = *I(p.Add(a, u(l2)))
	N = *I(p.Add(a, u(l1)))
	O = Fn28961(m, l4, L, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = *I(p.Add(a, u(l1)))
	R = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = R
	*I(p.Add(a, u(l2))) = Q
	S = *I(p.Add(a, u(l1)))
	T = *I(p.Add(a, u(l0)))
	U = Fn28961(m, l4, S, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto c
	}
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = X
	*I(p.Add(a, u(l1))) = W
c:
	return
a:
	return
d:
	b = *I(p.Add(a, u(l0)))
	if c != 0 {
		x = *I(p.Add(a, u(l2)))
		*I(p.Add(a, u(l0))) = x
		*I(p.Add(a, u(l2))) = b
		goto b
	}
	y = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = y
	*I(p.Add(a, u(l1))) = b
	z = *I(p.Add(a, u(l2)))
	A = Fn28961(m, l4, z, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	C = *I(p.Add(a, u(l1)))
	D = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = D
	*I(p.Add(a, u(l2))) = C
	goto b
}
func Fn29050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var U, c, V, W, d, X, Y, Z, aa, ab, ac, j, e, x, l, ad i
	var y, ae, z, n, af, ag, A, o, f, C, q, D, E, ah, F, G i
	var ai, aj, ak, H, al, am, an, ao, ap, aq, ar, as, r, g, J, s i
	var at, K, au, L, t, N, av, O, w, aw, P, Q, R, ax, S, h i
	var T, ay, az i
	_, _, _, _ = af, aj, aw, az
	U = m.G0
	c = U - 1168
	m.G0 = c
	if l1 == 0 {
		goto b
	}
	if l3 == 0 {
		goto f
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	d = m.T0[W].(func(*base.Module, i) i)(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	Y = Fn28729(m, c+48, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto g
	}
	aa = 0
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 52, 4)))
	j = aa
	e = -40
h:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[15]))), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[16]))), 0, 4)))
	if l1 < l {
		goto c
	}
	if x+l <= l1 {
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	y = 2
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+(l1-l)<<(uint(y)%32)+j<<(uint(y)%32))), 0, 4)))
	n = ae
i:
	if l2 == 0 {
		A = n
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l2
	af = Fn9423(m, c+656, 512, n, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	A = c + 656
j:
	o = 0
	f = -40
k:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[15]))), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[16]))), 0, 4)))
	if l1 < q {
		goto l
	}
	if l1 < C+q {
		goto m
	}
l:
	D = f + 4
	if D != 0 {
		o = C + o
		f = D
		goto k
	}
n:
	F = 1081172
o:
	G = 0
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 17710132, 4)))
	aj = Fn22351(m, c+48, l1, A, F, G, G, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 652, 4)))
	if H == 0 {
		goto p
	}
	Fn52169(m, H+52)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
p:
	am = *I(p.Add(a, v(u(c))+52))
	Fn9058(m, am)
	a = m.M
	*I(p.Add(a, v(u(c))+52)) = 0
g:
	an = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 1))) = b(an)
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
	m.T0[ao].(func(*base.Module, i))(m, d)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	m.G0 = c + 1168
	return
f:
	aq = 0
	ar = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 52, 4)))
	r = aq
	g = -40
q:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[15]))), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[16]))), 0, 4)))
	if l1 < s {
		goto d
	}
	if J+s <= l1 {
		goto d
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	K = 2
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at+(l1-s)<<(uint(K)%32)+r<<(uint(K)%32))), 0, 4)))
	t = au
r:
	if l2 == 0 {
		P = t
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = l2
	N = c + 32
	av = m.G0
	O = 16
	w = av - O
	m.G0 = w
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4))) = N
	aw = Fn52292(m, c+656, 512, t, N)
	a = m.M
	m.G0 = w + O
	P = c + 656
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = P
	Q = 16
	R = c + Q
	ax = m.G0
	S = 528
	h = ax - S
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = R
	T = h + Q
	ay = Fn52292(m, T, 512, 1561920, R)
	a = m.M
	az = Fn9108(m, 2, T, ay)
	a = m.M
	m.G0 = h + S
	goto b
a:
	return
t:
	n = 433701
	goto i
c:
	z = e + 4
	if z != 0 {
		j = x + j
		e = z
		goto h
	}
	goto t
m:
	E = o + l1 - q
	if E < 0 {
		goto n
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(E*24+i(k[17]))), 0, 4)))
	F = ah
	goto o
e:
	t = 433701
	goto r
d:
	L = g + 4
	if L != 0 {
		r = J + r
		g = L
		goto q
	}
	goto e
	goto e
}
func Fn29139(m *base.Module, l0 int32) {
	a := m.M
	var w, b, x, c, y, f, z, h, g, l, A, B, n, C, o, q i
	var D, E, F, d, G, e, H, r, K, s, L, N, O, P, Q, R i
	var S, T i
	var t, U j
	_, _, _ = y, E, H
	w = m.G0
	b = w - 32
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6472, 4)))
	c = *I(p.Add(a, v(u(l0))+v(k[18])))
	y = base.B2i32(c < 0)
	if c < 0 {
		goto d
	}
	f = c
e:
	if f == 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+v(k[19])))
	if c < 0 {
		goto f
	}
	h = l0 + 6468
g:
	g = h
	l = f << 2
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	if n == 0 {
		goto i
	}
	m.T0[n].(func(*base.Module, i))(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
i:
	o = l + -4
	if o != 0 {
		g = g + 4
		l = o
		goto h
	}
	q = b + 24
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = t
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[20]))), 0, 4)))
	*I(p.Add(a, v(u(b))+12)) = D
	E = Fn29140(m, b+12, l0+6460)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	d = 0
	G = *I(p.Add(a, v(u(b))+20))
	e = *I(p.Add(a, v(u(b))+16))
	H = base.B2i32(e < d)
	if e < d {
		goto j
	}
	r = b + 20
k:
	K = *I(p.Add(a, u(q)))
	if e < d {
		goto l
	}
	s = e
m:
	Fn26329(m, d, r, s)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6484, 4)))
	if N < 0 {
		goto n
	}
	*I(p.Add(a, v(u(l0))+v(k[21]))) = 0
o:
	*I(p.Add(a, v(u(b))+8)) = 0
	Fn29141(m, l0+6480, 13, b+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	S = *I(p.Add(a, v(u(b))+16))
	if -1 < S {
		goto a
	}
	T = *I(p.Add(a, v(u(b))+20))
	Fn9058(m, T)
	a = m.M
a:
	m.G0 = b + 32
	return
d:
	f = x
	goto e
f:
	h = z
	goto g
b:
	return
c:
	P = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if -1 < Q {
		goto p
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn9058(m, R)
	a = m.M
p:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto b
j:
	r = G
	goto k
l:
	s = K
	goto m
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6492, 4))) = 0
	goto o
}
func Fn29140(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = Fn29138(m, l0, 2)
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
	D = Fn29165(m, l0, e)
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
func Fn29604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	a := m.M
	var t, W, w, c, x, X, y, z, d, A, Y, f, C, D, E, g i
	var F, G, h, H, Z, k, K, aa, l, L, N, O, n, P, Q, o i
	var R, ab, q, S, ac, r, T, U, V, s i
	var e j
	_, _, _, _, _, _ = X, Y, Z, aa, ab, ac
	t = l3
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = e
	*B(p.Add(a, v(u(l0))+1)) = b(t)
	W = 99
	*B(p.Add(a, u(l0))) = b(W)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = e
	w = 1
	c = l7 & -3
	if c != w {
		goto d
	}
	x = 0
e:
	X = base.B2i32(l7 == 2)
	if l7 == 2 {
		goto f
	}
	y = x
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = y
	z = 1
	d = l5 & -3
	if d != z {
		goto h
	}
	A = 0
i:
	Y = base.B2i32(l5 == 2)
	if l5 == 2 {
		goto j
	}
	f = A
k:
	*I(p.Add(a, v(u(l0))+36)) = f
	C = -4
	D = l6 + C
	E = -3
	g = base.B2i32(u(D) < u(E))
	F = 1
	G = base.B2i32(l6&E != F)
	h = g | G ^ F
	if l7 == 2 {
		goto l
	}
	H = g
m:
	Z = base.B2i32(c == 1)
	if c == 1 {
		goto n
	}
	k = H
o:
	if c == 1 {
		goto p
	}
	K = h
q:
	aa = base.B2i32(u(l7+-1) < 3)
	if u(l7+-1) < 3 {
		goto r
	}
	l = h
s:
	L = -4
	N = l4 + L
	O = -3
	n = base.B2i32(u(N) < u(O))
	P = 1
	Q = base.B2i32(l4&O != P)
	o = n | Q ^ P
	if l5 == 2 {
		goto t
	}
	R = n
u:
	ab = base.B2i32(d == 1)
	if d == 1 {
		goto v
	}
	q = R
w:
	if d == 1 {
		goto x
	}
	S = o
y:
	ac = base.B2i32(u(l5+-1) < 3)
	if u(l5+-1) < 3 {
		goto z
	}
	r = o
A:
	if r != 1 {
		goto a
	}
	if l != 1 {
		goto a
	}
	if u(l5+-1) < 3 {
		goto B
	}
	T = base.B2i32(q == 0)
C:
	if T == 0 {
		goto a
	}
	if u(l7+-1) < 3 {
		goto D
	}
	U = base.B2i32(k == 0)
E:
	if U == 0 {
		goto a
	}
	if t != 0 {
		goto F
	}
	s = 97
b:
	*B(p.Add(a, u(l0))) = b(s)
c:
	return
d:
	x = -1
	goto e
f:
	y = w
	goto g
h:
	A = -1
	goto i
j:
	f = z
	goto k
l:
	H = G & base.B2i32(u(C) < u(D))
	goto m
n:
	k = h
	goto o
p:
	K = k + 1
	goto q
r:
	l = K
	goto s
a:
	if r != 2 {
		goto c
	}
	if l != 2 {
		goto c
	}
	s = 101
	goto b
t:
	R = Q & base.B2i32(u(L) < u(N))
	goto u
v:
	q = o
	goto w
x:
	S = q + 1
	goto y
z:
	r = S
	goto A
B:
	T = n
	goto C
D:
	U = g
	goto E
F:
	if f != 0 {
		goto G
	}
	V = 116
H:
	s = V
	goto b
G:
	V = 102
	goto H
}
func Fn29681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, c, C, k, e, D, E, F, T, U, V, l, n, o, G, H i
	var W, X, Y, q, f, r, J, K, Z, aa, ab, s, h, d, g, L i
	var N, t, w, O, P, ac, ad, ae, x, y, z, Q, R, af, ag, ah i
	var A, j i
	S = m.G0
	c = S - 320
	m.G0 = c
	base.MemoryCopy(m, c, l1, i(160))
	C = 0
g:
	k = C + 160
	e = k + l1
	D = 36
	E = e + D
	F = c + D
	T = Fn29683(m, E, F)
	a = m.M
	if T == 0 {
		goto h
	}
	l = 1
a:
	if l != 0 {
		C = k
		goto g
	}
	if k == 160 {
		goto i
	}
	n = l2
j:
	o = n + -160
	G = n + -124
	H = c + 36
	W = Fn29683(m, G, H)
	a = m.M
	if W == 0 {
		goto k
	}
	q = 1
b:
	if q == 0 {
		n = o
		goto j
	}
	h = o
c:
	d = e
	g = h
l:
	if u(g) <= u(d) {
		goto m
	}
	L = 160
	base.MemoryCopy(m, c+L, d, L)
	base.MemoryCopy(m, d, g, i(160))
	N = 160
	base.MemoryCopy(m, g, c+N, N)
	t = d
n:
	w = t + 160
	O = t + 196
	P = c + 36
	ac = Fn29683(m, O, P)
	a = m.M
	if ac == 0 {
		goto o
	}
	x = 1
d:
	if x != 0 {
		t = w
		goto n
	}
	y = g
p:
	z = y + -160
	Q = y + -124
	R = c + 36
	af = Fn29683(m, Q, R)
	a = m.M
	if af == 0 {
		goto q
	}
	A = 1
e:
	if A == 0 {
		y = z
		goto p
	}
	d = w
	g = z
	goto l
h:
	U = Fn29684(m, E, F)
	a = m.M
	if U == 0 {
		l = 0
		goto a
	}
	V = Fn29685(m, e, c)
	a = m.M
	l = V
	goto a
i:
	f = l2
r:
	if u(f) <= u(e) {
		h = f
		goto c
	}
	r = f + -160
	J = f + -124
	K = c + 36
	Z = Fn29683(m, J, K)
	a = m.M
	if Z == 0 {
		goto s
	}
	s = 1
f:
	if s == 0 {
		f = r
		goto r
	}
	h = r
	goto c
k:
	X = Fn29684(m, G, H)
	a = m.M
	if X == 0 {
		q = 0
		goto b
	}
	Y = Fn29685(m, o, c)
	a = m.M
	q = Y
	goto b
s:
	aa = Fn29684(m, J, K)
	a = m.M
	if aa == 0 {
		s = 0
		goto f
	}
	ab = Fn29685(m, r, c)
	a = m.M
	s = ab
	goto f
m:
	j = d + -160
	if l1 == j {
		goto t
	}
	base.MemoryCopy(m, l1, j, i(160))
t:
	base.MemoryCopy(m, j, c, i(160))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(h) <= u(e)))
	*I(p.Add(a, u(l0))) = j
	m.G0 = c + 320
	return
o:
	ad = Fn29684(m, O, P)
	a = m.M
	if ad == 0 {
		x = 0
		goto d
	}
	ae = Fn29685(m, w, c)
	a = m.M
	x = ae
	goto d
q:
	ag = Fn29684(m, Q, R)
	a = m.M
	if ag == 0 {
		A = 0
		goto e
	}
	ah = Fn29685(m, z, c)
	a = m.M
	A = ah
	goto e
}
func Fn29721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, c, C, k, e, D, E, F, T, U, V, l, n, o, G, H i
	var W, X, Y, q, f, r, J, K, Z, aa, ab, s, h, d, g, L i
	var N, t, w, O, P, ac, ad, ae, x, y, z, Q, R, af, ag, ah i
	var A, j i
	S = m.G0
	c = S - 320
	m.G0 = c
	base.MemoryCopy(m, c, l1, i(160))
	C = 0
g:
	k = C + 160
	e = k + l1
	D = 100
	E = e + D
	F = c + D
	T = Fn29683(m, E, F)
	a = m.M
	if T == 0 {
		goto h
	}
	l = 1
a:
	if l != 0 {
		C = k
		goto g
	}
	if k == 160 {
		goto i
	}
	n = l2
j:
	o = n + -160
	G = n + -60
	H = c + 100
	W = Fn29683(m, G, H)
	a = m.M
	if W == 0 {
		goto k
	}
	q = 1
b:
	if q == 0 {
		n = o
		goto j
	}
	h = o
c:
	d = e
	g = h
l:
	if u(g) <= u(d) {
		goto m
	}
	L = 160
	base.MemoryCopy(m, c+L, d, L)
	base.MemoryCopy(m, d, g, i(160))
	N = 160
	base.MemoryCopy(m, g, c+N, N)
	t = d
n:
	w = t + 160
	O = t + 260
	P = c + 100
	ac = Fn29683(m, O, P)
	a = m.M
	if ac == 0 {
		goto o
	}
	x = 1
d:
	if x != 0 {
		t = w
		goto n
	}
	y = g
p:
	z = y + -160
	Q = y + -60
	R = c + 100
	af = Fn29683(m, Q, R)
	a = m.M
	if af == 0 {
		goto q
	}
	A = 1
e:
	if A == 0 {
		y = z
		goto p
	}
	d = w
	g = z
	goto l
h:
	U = Fn29684(m, E, F)
	a = m.M
	if U == 0 {
		l = 0
		goto a
	}
	V = Fn29723(m, e, c)
	a = m.M
	l = V
	goto a
i:
	f = l2
r:
	if u(f) <= u(e) {
		h = f
		goto c
	}
	r = f + -160
	J = f + -60
	K = c + 100
	Z = Fn29683(m, J, K)
	a = m.M
	if Z == 0 {
		goto s
	}
	s = 1
f:
	if s == 0 {
		f = r
		goto r
	}
	h = r
	goto c
k:
	X = Fn29684(m, G, H)
	a = m.M
	if X == 0 {
		q = 0
		goto b
	}
	Y = Fn29723(m, o, c)
	a = m.M
	q = Y
	goto b
s:
	aa = Fn29684(m, J, K)
	a = m.M
	if aa == 0 {
		s = 0
		goto f
	}
	ab = Fn29723(m, r, c)
	a = m.M
	s = ab
	goto f
m:
	j = d + -160
	if l1 == j {
		goto t
	}
	base.MemoryCopy(m, l1, j, i(160))
t:
	base.MemoryCopy(m, j, c, i(160))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(h) <= u(e)))
	*I(p.Add(a, u(l0))) = j
	m.G0 = c + 320
	return
o:
	ad = Fn29684(m, O, P)
	a = m.M
	if ad == 0 {
		x = 0
		goto d
	}
	ae = Fn29723(m, w, c)
	a = m.M
	x = ae
	goto d
q:
	ag = Fn29684(m, Q, R)
	a = m.M
	if ag == 0 {
		A = 0
		goto e
	}
	ah = Fn29723(m, z, c)
	a = m.M
	A = ah
	goto e
}
func Fn29828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, b, E, F, G, H, q, k, K, r, ac, c, ad, ae, s, L i
	var N, n, O, af, e, ag, ah, P, Q, t, w, h, x, y, z, R i
	var S, T, A, l, U, B, ai, f, aj, ak, C, V, W, o, X, Y i
	var Z, al, g, am, an, aa i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD d
	var aE, aF, aG, aH, aI, aJ j
	ab = m.G0
	b = ab - 32
	m.G0 = b
	E = base.I32_div_s(l3-l0, i(24))
	if l2 < 2 {
		goto a
	}
	F = i(u(l2+-2) >> 1)
	if F < E {
		goto a
	}
	G = 1
	H = E << (uint(G) % 32)
	q = H | G
	k = l0 + q*24
	K = H + 2
	if l2 <= K {
		n = k
		O = q
		goto b
	}
	r = k + 24
	ac = m.G0
	c = ac - 16
	m.G0 = c
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ao
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*D(p.Add(a, u(c))) = ap
	ad = Fn29370(m, c+8, c)
	a = m.M
	if ad == 0 {
		goto c
	}
	ae = Fn29595(m, k, r)
	a = m.M
	s = ae
d:
	m.G0 = c + 16
	if s != 0 {
		goto e
	}
	L = k
f:
	if s != 0 {
		goto g
	}
	N = q
h:
	n = L
	O = N
b:
	af = m.G0
	e = af - 16
	m.G0 = e
	as = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = as
	at = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*D(p.Add(a, u(e))) = at
	ag = Fn29370(m, e+8, e)
	a = m.M
	if ag == 0 {
		goto i
	}
	ah = Fn29595(m, n, l3)
	a = m.M
	P = ah
j:
	m.G0 = e + 16
	if P != 0 {
		goto a
	}
	Q = 16
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(l3+Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = aE
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	aF = *J(p.Add(a, v(u(l3))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = aF
	w = l3
	x = n
	z = O
	t = w
	h = x
	y = z
k:
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = aG
	R = 16
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(h+R)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+R)), 0, 8))) = aH
	if F < y {
		goto l
	}
	S = 1
	T = y << (uint(S) % 32)
	A = T | S
	l = l0 + A*24
	U = T + 2
	if l2 <= U {
		o = l
		X = A
		goto m
	}
	B = l + 24
	ai = m.G0
	f = ai - 16
	m.G0 = f
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = aw
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	*D(p.Add(a, u(f))) = ax
	aj = Fn29370(m, f+8, f)
	a = m.M
	if aj == 0 {
		goto n
	}
	ak = Fn29595(m, l, B)
	a = m.M
	C = ak
o:
	m.G0 = f + 16
	if C != 0 {
		goto p
	}
	V = l
q:
	if C != 0 {
		goto r
	}
	W = A
s:
	o = V
	X = W
m:
	Y = 8
	Z = b + Y
	al = m.G0
	g = al - 16
	m.G0 = g
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aA
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 8)))
	*D(p.Add(a, u(g))) = aB
	am = Fn29370(m, g+Y, g)
	a = m.M
	if am == 0 {
		goto t
	}
	an = Fn29595(m, o, Z)
	a = m.M
	aa = an
u:
	m.G0 = g + 16
	if aa == 0 {
		w = h
		x = o
		z = X
		t = w
		h = x
		y = z
		goto k
	}
l:
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(b+Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8))) = aI
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 8))) = aJ
a:
	m.G0 = b + 32
	return
c:
	aq = *D(p.Add(a, v(u(c))+8))
	ar = *D(p.Add(a, u(c)))
	s = base.F64_lt(aq, ar)
	goto d
e:
	L = r
	goto f
g:
	N = K
	goto h
i:
	au = *D(p.Add(a, v(u(e))+8))
	av = *D(p.Add(a, u(e)))
	P = base.F64_lt(au, av)
	goto j
n:
	ay = *D(p.Add(a, v(u(f))+8))
	az = *D(p.Add(a, u(f)))
	C = base.F64_lt(ay, az)
	goto o
p:
	V = B
	goto q
r:
	W = U
	goto s
t:
	aC = *D(p.Add(a, v(u(g))+8))
	aD = *D(p.Add(a, u(g)))
	aa = base.F64_lt(aC, aD)
	goto u
}
func Fn30065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	a := m.M
	var t, W, w, c, x, X, y, z, d, A, Y, f, C, D, E, g i
	var F, G, h, H, Z, k, K, aa, l, L, N, O, n, P, Q, o i
	var R, ab, q, S, ac, r, T, U, V, s i
	var e j
	_, _, _, _, _, _ = X, Y, Z, aa, ab, ac
	t = l3
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = e
	*B(p.Add(a, v(u(l0))+1)) = b(t)
	W = 99
	*B(p.Add(a, u(l0))) = b(W)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = e
	w = 1
	c = l7 & -3
	if c != w {
		goto d
	}
	x = 0
e:
	X = base.B2i32(l7 == 2)
	if l7 == 2 {
		goto f
	}
	y = x
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = y
	z = 1
	d = l5 & -3
	if d != z {
		goto h
	}
	A = 0
i:
	Y = base.B2i32(l5 == 2)
	if l5 == 2 {
		goto j
	}
	f = A
k:
	*I(p.Add(a, v(u(l0))+36)) = f
	C = -4
	D = l6 + C
	E = -3
	g = base.B2i32(u(D) < u(E))
	F = 1
	G = base.B2i32(l6&E != F)
	h = g | G ^ F
	if l7 == 2 {
		goto l
	}
	H = g
m:
	Z = base.B2i32(c == 1)
	if c == 1 {
		goto n
	}
	k = H
o:
	if c == 1 {
		goto p
	}
	K = h
q:
	aa = base.B2i32(u(l7+-1) < 3)
	if u(l7+-1) < 3 {
		goto r
	}
	l = h
s:
	L = -4
	N = l4 + L
	O = -3
	n = base.B2i32(u(N) < u(O))
	P = 1
	Q = base.B2i32(l4&O != P)
	o = n | Q ^ P
	if l5 == 2 {
		goto t
	}
	R = n
u:
	ab = base.B2i32(d == 1)
	if d == 1 {
		goto v
	}
	q = R
w:
	if d == 1 {
		goto x
	}
	S = o
y:
	ac = base.B2i32(u(l5+-1) < 3)
	if u(l5+-1) < 3 {
		goto z
	}
	r = o
A:
	if r != 1 {
		goto a
	}
	if l != 1 {
		goto a
	}
	if u(l5+-1) < 3 {
		goto B
	}
	T = base.B2i32(q == 0)
C:
	if T == 0 {
		goto a
	}
	if u(l7+-1) < 3 {
		goto D
	}
	U = base.B2i32(k == 0)
E:
	if U == 0 {
		goto a
	}
	if t != 0 {
		goto F
	}
	s = 97
b:
	*B(p.Add(a, u(l0))) = b(s)
c:
	return
d:
	x = -1
	goto e
f:
	y = w
	goto g
h:
	A = -1
	goto i
j:
	f = z
	goto k
l:
	H = G & base.B2i32(u(C) < u(D))
	goto m
n:
	k = h
	goto o
p:
	K = k + 1
	goto q
r:
	l = K
	goto s
a:
	if r != 2 {
		goto c
	}
	if l != 2 {
		goto c
	}
	s = 101
	goto b
t:
	R = Q & base.B2i32(u(L) < u(N))
	goto u
v:
	q = o
	goto w
x:
	S = q + 1
	goto y
z:
	r = S
	goto A
B:
	T = n
	goto C
D:
	U = g
	goto E
F:
	if f != 0 {
		goto G
	}
	V = 116
H:
	s = V
	goto b
G:
	V = 102
	goto H
}
func Fn30124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, c, C, k, e, D, E, F, T, U, V, l, n, o, G, H i
	var W, X, Y, q, f, r, J, K, Z, aa, ab, s, h, d, g, L i
	var N, t, w, O, P, ac, ad, ae, x, y, z, Q, R, af, ag, ah i
	var A, j i
	S = m.G0
	c = S - 320
	m.G0 = c
	base.MemoryCopy(m, c, l1, i(160))
	C = 0
g:
	k = C + 160
	e = k + l1
	D = 36
	E = e + D
	F = c + D
	T = Fn29683(m, E, F)
	a = m.M
	if T == 0 {
		goto h
	}
	l = 1
a:
	if l != 0 {
		C = k
		goto g
	}
	if k == 160 {
		goto i
	}
	n = l2
j:
	o = n + -160
	G = n + -124
	H = c + 36
	W = Fn29683(m, G, H)
	a = m.M
	if W == 0 {
		goto k
	}
	q = 1
b:
	if q == 0 {
		n = o
		goto j
	}
	h = o
c:
	d = e
	g = h
l:
	if u(g) <= u(d) {
		goto m
	}
	L = 160
	base.MemoryCopy(m, c+L, d, L)
	base.MemoryCopy(m, d, g, i(160))
	N = 160
	base.MemoryCopy(m, g, c+N, N)
	t = d
n:
	w = t + 160
	O = t + 196
	P = c + 36
	ac = Fn29683(m, O, P)
	a = m.M
	if ac == 0 {
		goto o
	}
	x = 1
d:
	if x != 0 {
		t = w
		goto n
	}
	y = g
p:
	z = y + -160
	Q = y + -124
	R = c + 36
	af = Fn29683(m, Q, R)
	a = m.M
	if af == 0 {
		goto q
	}
	A = 1
e:
	if A == 0 {
		y = z
		goto p
	}
	d = w
	g = z
	goto l
h:
	U = Fn29684(m, E, F)
	a = m.M
	if U == 0 {
		l = 0
		goto a
	}
	V = Fn30126(m, e, c)
	a = m.M
	l = V
	goto a
i:
	f = l2
r:
	if u(f) <= u(e) {
		h = f
		goto c
	}
	r = f + -160
	J = f + -124
	K = c + 36
	Z = Fn29683(m, J, K)
	a = m.M
	if Z == 0 {
		goto s
	}
	s = 1
f:
	if s == 0 {
		f = r
		goto r
	}
	h = r
	goto c
k:
	X = Fn29684(m, G, H)
	a = m.M
	if X == 0 {
		q = 0
		goto b
	}
	Y = Fn30126(m, o, c)
	a = m.M
	q = Y
	goto b
s:
	aa = Fn29684(m, J, K)
	a = m.M
	if aa == 0 {
		s = 0
		goto f
	}
	ab = Fn30126(m, r, c)
	a = m.M
	s = ab
	goto f
m:
	j = d + -160
	if l1 == j {
		goto t
	}
	base.MemoryCopy(m, l1, j, i(160))
t:
	base.MemoryCopy(m, j, c, i(160))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(h) <= u(e)))
	*I(p.Add(a, u(l0))) = j
	m.G0 = c + 320
	return
o:
	ad = Fn29684(m, O, P)
	a = m.M
	if ad == 0 {
		x = 0
		goto d
	}
	ae = Fn30126(m, w, c)
	a = m.M
	x = ae
	goto d
q:
	ag = Fn29684(m, Q, R)
	a = m.M
	if ag == 0 {
		A = 0
		goto e
	}
	ah = Fn30126(m, z, c)
	a = m.M
	A = ah
	goto e
}
func Fn30159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, c, C, k, e, D, E, F, T, U, V, l, n, o, G, H i
	var W, X, Y, q, f, r, J, K, Z, aa, ab, s, h, d, g, L i
	var N, t, w, O, P, ac, ad, ae, x, y, z, Q, R, af, ag, ah i
	var A, j i
	S = m.G0
	c = S - 320
	m.G0 = c
	base.MemoryCopy(m, c, l1, i(160))
	C = 0
g:
	k = C + 160
	e = k + l1
	D = 100
	E = e + D
	F = c + D
	T = Fn29683(m, E, F)
	a = m.M
	if T == 0 {
		goto h
	}
	l = 1
a:
	if l != 0 {
		C = k
		goto g
	}
	if k == 160 {
		goto i
	}
	n = l2
j:
	o = n + -160
	G = n + -60
	H = c + 100
	W = Fn29683(m, G, H)
	a = m.M
	if W == 0 {
		goto k
	}
	q = 1
b:
	if q == 0 {
		n = o
		goto j
	}
	h = o
c:
	d = e
	g = h
l:
	if u(g) <= u(d) {
		goto m
	}
	L = 160
	base.MemoryCopy(m, c+L, d, L)
	base.MemoryCopy(m, d, g, i(160))
	N = 160
	base.MemoryCopy(m, g, c+N, N)
	t = d
n:
	w = t + 160
	O = t + 260
	P = c + 100
	ac = Fn29683(m, O, P)
	a = m.M
	if ac == 0 {
		goto o
	}
	x = 1
d:
	if x != 0 {
		t = w
		goto n
	}
	y = g
p:
	z = y + -160
	Q = y + -60
	R = c + 100
	af = Fn29683(m, Q, R)
	a = m.M
	if af == 0 {
		goto q
	}
	A = 1
e:
	if A == 0 {
		y = z
		goto p
	}
	d = w
	g = z
	goto l
h:
	U = Fn29684(m, E, F)
	a = m.M
	if U == 0 {
		l = 0
		goto a
	}
	V = Fn30161(m, e, c)
	a = m.M
	l = V
	goto a
i:
	f = l2
r:
	if u(f) <= u(e) {
		h = f
		goto c
	}
	r = f + -160
	J = f + -60
	K = c + 100
	Z = Fn29683(m, J, K)
	a = m.M
	if Z == 0 {
		goto s
	}
	s = 1
f:
	if s == 0 {
		f = r
		goto r
	}
	h = r
	goto c
k:
	X = Fn29684(m, G, H)
	a = m.M
	if X == 0 {
		q = 0
		goto b
	}
	Y = Fn30161(m, o, c)
	a = m.M
	q = Y
	goto b
s:
	aa = Fn29684(m, J, K)
	a = m.M
	if aa == 0 {
		s = 0
		goto f
	}
	ab = Fn30161(m, r, c)
	a = m.M
	s = ab
	goto f
m:
	j = d + -160
	if l1 == j {
		goto t
	}
	base.MemoryCopy(m, l1, j, i(160))
t:
	base.MemoryCopy(m, j, c, i(160))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(h) <= u(e)))
	*I(p.Add(a, u(l0))) = j
	m.G0 = c + 320
	return
o:
	ad = Fn29684(m, O, P)
	a = m.M
	if ad == 0 {
		x = 0
		goto d
	}
	ae = Fn30161(m, w, c)
	a = m.M
	x = ae
	goto d
q:
	ag = Fn29684(m, Q, R)
	a = m.M
	if ag == 0 {
		A = 0
		goto e
	}
	ah = Fn30161(m, z, c)
	a = m.M
	A = ah
	goto e
}
func Fn30313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, c, C, k, e, D, E, F, T, U, V, l, n, o, G, H i
	var W, X, Y, q, f, r, J, K, Z, aa, ab, s, h, d, g, L i
	var N, t, w, O, P, ac, ad, ae, x, y, z, Q, R, af, ag, ah i
	var A, j i
	S = m.G0
	c = S - 288
	m.G0 = c
	base.MemoryCopy(m, c, l1, i(144))
	C = 0
g:
	k = C + 144
	e = k + l1
	D = 36
	E = e + D
	F = c + D
	T = Fn29683(m, E, F)
	a = m.M
	if T == 0 {
		goto h
	}
	l = 1
a:
	if l != 0 {
		C = k
		goto g
	}
	if k == 144 {
		goto i
	}
	n = l2
j:
	o = n + -144
	G = n + -108
	H = c + 36
	W = Fn29683(m, G, H)
	a = m.M
	if W == 0 {
		goto k
	}
	q = 1
b:
	if q == 0 {
		n = o
		goto j
	}
	h = o
c:
	d = e
	g = h
l:
	if u(g) <= u(d) {
		goto m
	}
	L = 144
	base.MemoryCopy(m, c+L, d, L)
	base.MemoryCopy(m, d, g, i(144))
	N = 144
	base.MemoryCopy(m, g, c+N, N)
	t = d
n:
	w = t + 144
	O = t + 180
	P = c + 36
	ac = Fn29683(m, O, P)
	a = m.M
	if ac == 0 {
		goto o
	}
	x = 1
d:
	if x != 0 {
		t = w
		goto n
	}
	y = g
p:
	z = y + -144
	Q = y + -108
	R = c + 36
	af = Fn29683(m, Q, R)
	a = m.M
	if af == 0 {
		goto q
	}
	A = 1
e:
	if A == 0 {
		y = z
		goto p
	}
	d = w
	g = z
	goto l
h:
	U = Fn29684(m, E, F)
	a = m.M
	if U == 0 {
		l = 0
		goto a
	}
	V = Fn30315(m, e, c)
	a = m.M
	l = V
	goto a
i:
	f = l2
r:
	if u(f) <= u(e) {
		h = f
		goto c
	}
	r = f + -144
	J = f + -108
	K = c + 36
	Z = Fn29683(m, J, K)
	a = m.M
	if Z == 0 {
		goto s
	}
	s = 1
f:
	if s == 0 {
		f = r
		goto r
	}
	h = r
	goto c
k:
	X = Fn29684(m, G, H)
	a = m.M
	if X == 0 {
		q = 0
		goto b
	}
	Y = Fn30315(m, o, c)
	a = m.M
	q = Y
	goto b
s:
	aa = Fn29684(m, J, K)
	a = m.M
	if aa == 0 {
		s = 0
		goto f
	}
	ab = Fn30315(m, r, c)
	a = m.M
	s = ab
	goto f
m:
	j = d + -144
	if l1 == j {
		goto t
	}
	base.MemoryCopy(m, l1, j, i(144))
t:
	base.MemoryCopy(m, j, c, i(144))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(h) <= u(e)))
	*I(p.Add(a, u(l0))) = j
	m.G0 = c + 288
	return
o:
	ad = Fn29684(m, O, P)
	a = m.M
	if ad == 0 {
		x = 0
		goto d
	}
	ae = Fn30315(m, w, c)
	a = m.M
	x = ae
	goto d
q:
	ag = Fn29684(m, Q, R)
	a = m.M
	if ag == 0 {
		A = 0
		goto e
	}
	ah = Fn30315(m, z, c)
	a = m.M
	A = ah
	goto e
}
func Fn30346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, c, C, k, e, D, E, F, T, U, V, l, n, o, G, H i
	var W, X, Y, q, f, r, J, K, Z, aa, ab, s, h, d, g, L i
	var N, t, w, O, P, ac, ad, ae, x, y, z, Q, R, af, ag, ah i
	var A, j i
	S = m.G0
	c = S - 288
	m.G0 = c
	base.MemoryCopy(m, c, l1, i(144))
	C = 0
g:
	k = C + 144
	e = k + l1
	D = 92
	E = e + D
	F = c + D
	T = Fn29683(m, E, F)
	a = m.M
	if T == 0 {
		goto h
	}
	l = 1
a:
	if l != 0 {
		C = k
		goto g
	}
	if k == 144 {
		goto i
	}
	n = l2
j:
	o = n + -144
	G = n + -52
	H = c + 92
	W = Fn29683(m, G, H)
	a = m.M
	if W == 0 {
		goto k
	}
	q = 1
b:
	if q == 0 {
		n = o
		goto j
	}
	h = o
c:
	d = e
	g = h
l:
	if u(g) <= u(d) {
		goto m
	}
	L = 144
	base.MemoryCopy(m, c+L, d, L)
	base.MemoryCopy(m, d, g, i(144))
	N = 144
	base.MemoryCopy(m, g, c+N, N)
	t = d
n:
	w = t + 144
	O = t + 236
	P = c + 92
	ac = Fn29683(m, O, P)
	a = m.M
	if ac == 0 {
		goto o
	}
	x = 1
d:
	if x != 0 {
		t = w
		goto n
	}
	y = g
p:
	z = y + -144
	Q = y + -52
	R = c + 92
	af = Fn29683(m, Q, R)
	a = m.M
	if af == 0 {
		goto q
	}
	A = 1
e:
	if A == 0 {
		y = z
		goto p
	}
	d = w
	g = z
	goto l
h:
	U = Fn29684(m, E, F)
	a = m.M
	if U == 0 {
		l = 0
		goto a
	}
	V = Fn30348(m, e, c)
	a = m.M
	l = V
	goto a
i:
	f = l2
r:
	if u(f) <= u(e) {
		h = f
		goto c
	}
	r = f + -144
	J = f + -52
	K = c + 92
	Z = Fn29683(m, J, K)
	a = m.M
	if Z == 0 {
		goto s
	}
	s = 1
f:
	if s == 0 {
		f = r
		goto r
	}
	h = r
	goto c
k:
	X = Fn29684(m, G, H)
	a = m.M
	if X == 0 {
		q = 0
		goto b
	}
	Y = Fn30348(m, o, c)
	a = m.M
	q = Y
	goto b
s:
	aa = Fn29684(m, J, K)
	a = m.M
	if aa == 0 {
		s = 0
		goto f
	}
	ab = Fn30348(m, r, c)
	a = m.M
	s = ab
	goto f
m:
	j = d + -144
	if l1 == j {
		goto t
	}
	base.MemoryCopy(m, l1, j, i(144))
t:
	base.MemoryCopy(m, j, c, i(144))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(h) <= u(e)))
	*I(p.Add(a, u(l0))) = j
	m.G0 = c + 288
	return
o:
	ad = Fn29684(m, O, P)
	a = m.M
	if ad == 0 {
		x = 0
		goto d
	}
	ae = Fn30348(m, w, c)
	a = m.M
	x = ae
	goto d
q:
	ag = Fn29684(m, Q, R)
	a = m.M
	if ag == 0 {
		A = 0
		goto e
	}
	ah = Fn30348(m, z, c)
	a = m.M
	A = ah
	goto e
}
func Fn30409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, b, s, t, w, x, f, d, y, z, A, S, B, C, g, D i
	var T, U, E, h, k, c, l, n, o, F, G, H, q, e, K, L i
	var N, V, O, P, r, Q, W, X i
	var Y, Z, aa, ab, ac, ad j
	R = m.G0
	b = R - 32
	m.G0 = b
	s = base.I32_div_s(l3-l0, i(24))
	if l2 < 2 {
		goto b
	}
	t = i(u(l2+-2) >> 1)
	if t < s {
		goto b
	}
	w = 1
	x = s << (uint(w) % 32)
	f = x | w
	d = l0 + f*24
	y = x + 2
	if l2 <= y {
		g = d
		D = f
		goto c
	}
	z = d + 24
	A = Fn30381(m, d, z)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if A != 0 {
		goto d
	}
	B = d
e:
	if A != 0 {
		goto f
	}
	C = f
g:
	g = B
	D = C
c:
	T = Fn30381(m, g, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto b
	}
	E = 16
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l3+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = Y
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = Z
	k = l3
	l = g
	o = D
	h = k
	c = l
	n = o
h:
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = aa
	F = 16
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(c+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+F)), 0, 8))) = ab
	if t < n {
		goto i
	}
	G = 1
	H = n << (uint(G) % 32)
	q = H | G
	e = l0 + q*24
	K = H + 2
	if l2 <= K {
		r = e
		Q = q
		goto j
	}
	L = e + 24
	N = Fn30381(m, e, L)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if N != 0 {
		goto k
	}
	O = e
l:
	if N != 0 {
		goto m
	}
	P = q
n:
	r = O
	Q = P
j:
	W = Fn30381(m, r, b+8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		k = c
		l = r
		o = Q
		h = k
		c = l
		n = o
		goto h
	}
i:
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(b+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = ad
b:
	m.G0 = b + 32
	return
a:
	return
d:
	B = z
	goto e
f:
	C = y
	goto g
k:
	O = L
	goto l
m:
	P = K
	goto n
}
func Fn30759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, c, C, k, e, D, E, F, T, U, V, l, n, o, G, H i
	var W, X, Y, q, f, r, J, K, Z, aa, ab, s, h, d, g, L i
	var N, t, w, O, P, ac, ad, ae, x, y, z, Q, R, af, ag, ah i
	var A, j i
	S = m.G0
	c = S - 320
	m.G0 = c
	base.MemoryCopy(m, c, l1, i(160))
	C = 0
g:
	k = C + 160
	e = k + l1
	D = 36
	E = e + D
	F = c + D
	T = Fn29683(m, E, F)
	a = m.M
	if T == 0 {
		goto h
	}
	l = 1
a:
	if l != 0 {
		C = k
		goto g
	}
	if k == 160 {
		goto i
	}
	n = l2
j:
	o = n + -160
	G = n + -124
	H = c + 36
	W = Fn29683(m, G, H)
	a = m.M
	if W == 0 {
		goto k
	}
	q = 1
b:
	if q == 0 {
		n = o
		goto j
	}
	h = o
c:
	d = e
	g = h
l:
	if u(g) <= u(d) {
		goto m
	}
	L = 160
	base.MemoryCopy(m, c+L, d, L)
	base.MemoryCopy(m, d, g, i(160))
	N = 160
	base.MemoryCopy(m, g, c+N, N)
	t = d
n:
	w = t + 160
	O = t + 196
	P = c + 36
	ac = Fn29683(m, O, P)
	a = m.M
	if ac == 0 {
		goto o
	}
	x = 1
d:
	if x != 0 {
		t = w
		goto n
	}
	y = g
p:
	z = y + -160
	Q = y + -124
	R = c + 36
	af = Fn29683(m, Q, R)
	a = m.M
	if af == 0 {
		goto q
	}
	A = 1
e:
	if A == 0 {
		y = z
		goto p
	}
	d = w
	g = z
	goto l
h:
	U = Fn29684(m, E, F)
	a = m.M
	if U == 0 {
		l = 0
		goto a
	}
	V = Fn30761(m, e, c)
	a = m.M
	l = V
	goto a
i:
	f = l2
r:
	if u(f) <= u(e) {
		h = f
		goto c
	}
	r = f + -160
	J = f + -124
	K = c + 36
	Z = Fn29683(m, J, K)
	a = m.M
	if Z == 0 {
		goto s
	}
	s = 1
f:
	if s == 0 {
		f = r
		goto r
	}
	h = r
	goto c
k:
	X = Fn29684(m, G, H)
	a = m.M
	if X == 0 {
		q = 0
		goto b
	}
	Y = Fn30761(m, o, c)
	a = m.M
	q = Y
	goto b
s:
	aa = Fn29684(m, J, K)
	a = m.M
	if aa == 0 {
		s = 0
		goto f
	}
	ab = Fn30761(m, r, c)
	a = m.M
	s = ab
	goto f
m:
	j = d + -160
	if l1 == j {
		goto t
	}
	base.MemoryCopy(m, l1, j, i(160))
t:
	base.MemoryCopy(m, j, c, i(160))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(h) <= u(e)))
	*I(p.Add(a, u(l0))) = j
	m.G0 = c + 320
	return
o:
	ad = Fn29684(m, O, P)
	a = m.M
	if ad == 0 {
		x = 0
		goto d
	}
	ae = Fn30761(m, w, c)
	a = m.M
	x = ae
	goto d
q:
	ag = Fn29684(m, Q, R)
	a = m.M
	if ag == 0 {
		A = 0
		goto e
	}
	ah = Fn30761(m, z, c)
	a = m.M
	A = ah
	goto e
}
func Fn30780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, b, n, o, q, r, s, t, w, x, y, z, A, B, C, D i
	var E, F, G, H, K, L, N, c, O, P, d, Q, R, S, T, g i
	var e, U, V, f, W, X, k i
	var h, Y, Z j
	_, _, _, _, _ = A, G, R, S, X
	l = m.G0
	b = l - 64
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		k = l3
		goto c
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = h
	Fn30781(m, 0, l0, 1, l1, l4, l2, b+40, b+39)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+32)) = 0
	t = Fn30782(m, l0, l1, l4, b+40, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto f
	}
	x = *I(p.Add(a, v(u(b))+32))
	if -1 < x {
		g = l3
		goto d
	}
	*I(p.Add(a, v(u(b))+12)) = 10842864
	*J(p.Add(a, v(u(b))+16)) = 0
	y = 0
	*I(p.Add(a, v(u(b))+24)) = y
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(b))+28)) = z
	A = Fn30716(m, b+16, l0+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 28, 4)))
	m.T0[D].(func(*base.Module, i, i))(m, l3, b+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	S = Fn30458(m, b+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	g = l3
d:
	e = b + 40
	Fn30798(m, e)
	a = m.M
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	V = *I(p.Add(a, v(u(e))+4))
	f = V
g:
	if f == U {
		goto h
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9018(m, W, 4032)
	a = m.M
	f = f + 4
	goto g
c:
	m.G0 = b + 64
	return k
b:
	return 0
a:
	N = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c = b + 40
	Fn30798(m, c)
	a = m.M
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	P = *I(p.Add(a, v(u(c))+4))
	d = P
i:
	if d == O {
		goto j
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9018(m, Q, 4032)
	a = m.M
	d = d + 4
	goto i
f:
	K = Fn30783(m, l0, l1, 2, b+40, l2, l3, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = K
	goto d
e:
	F = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	G = Fn30458(m, b+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
k:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto b
j:
	R = Fn30799(m, c)
	a = m.M
	goto k
l:
	k = g
	goto c
h:
	X = Fn30799(m, e)
	a = m.M
	goto l
}
func Fn31044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, b, n, o, q, r, s, t, w, x, y, z, A, B, C, D i
	var E, F, G, H, K, L, N, c, O, P, d, Q, R, S, T, g i
	var e, U, V, f, W, X, k i
	var h, Y, Z j
	_, _, _, _, _ = A, G, R, S, X
	l = m.G0
	b = l - 64
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		k = l3
		goto c
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = h
	Fn31045(m, 0, l0, 1, l1, l4, l2, b+40, b+39)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+32)) = 0
	t = Fn31046(m, l0, l1, l4, b+40, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto f
	}
	x = *I(p.Add(a, v(u(b))+32))
	if -1 < x {
		g = l3
		goto d
	}
	*I(p.Add(a, v(u(b))+12)) = 10842864
	*J(p.Add(a, v(u(b))+16)) = 0
	y = 0
	*I(p.Add(a, v(u(b))+24)) = y
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(b))+28)) = z
	A = Fn30716(m, b+16, l0+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 28, 4)))
	m.T0[D].(func(*base.Module, i, i))(m, l3, b+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	S = Fn30458(m, b+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	g = l3
d:
	e = b + 40
	Fn30798(m, e)
	a = m.M
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	V = *I(p.Add(a, v(u(e))+4))
	f = V
g:
	if f == U {
		goto h
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9018(m, W, 4032)
	a = m.M
	f = f + 4
	goto g
c:
	m.G0 = b + 64
	return k
b:
	return 0
a:
	N = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c = b + 40
	Fn30798(m, c)
	a = m.M
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	P = *I(p.Add(a, v(u(c))+4))
	d = P
i:
	if d == O {
		goto j
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9018(m, Q, 4032)
	a = m.M
	d = d + 4
	goto i
f:
	K = Fn31047(m, l0, l1, 2, b+40, l2, l3, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = K
	goto d
e:
	F = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	G = Fn30458(m, b+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
k:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto b
j:
	R = Fn30799(m, c)
	a = m.M
	goto k
l:
	k = g
	goto c
h:
	X = Fn30799(m, e)
	a = m.M
	goto l
}
func Fn31304(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, t, R, c, w, h, f, S, T, d, U, e, x, V, j i
	var k, W, y, X, z, Y, A, Z, l, n, aa, B, ab, ac, ad, C i
	var ae, D, E, F, G, H, af, g, K, ag, o, q, ah, L, N, ai i
	var r, s, aj, O, P, ak i
	_ = Y
	Q = m.G0
	b = Q - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	t = b + 8
	*I(p.Add(a, v(u(b))+4)) = t
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = R
b:
	if c == l1+4 {
		goto c
	}
	w = c + 24
	h = c + 20
	f = b + 4
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn31411(m, f, S)
	a = m.M
	*I(p.Add(a, u(f))) = b + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8))) = 0
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	d = T
d:
	if d != w {
		goto e
	}
	U = *I(p.Add(a, v(u(b))+4))
	e = U
f:
	if e != t {
		goto g
	}
	x = *I(p.Add(a, v(u(c))+4))
	if x == 0 {
		goto h
	}
	V = Fn31424(m, x)
	a = m.M
	y = V
i:
	c = y
	goto b
c:
	P = b + 4
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	Fn31411(m, P, ak)
	a = m.M
	m.G0 = b + 16
	return
e:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	C = ac + ad
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ab+i(u(C)>>2)&1073741820)), 0, 4)))
	D = ae + C&15*248
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4)))
	F = 1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 144, 4)))
	H = base.B2i32(G == F)
	if base.B2i32(E == F)&(H|base.B2i32(G == 3)) != 0 {
		goto j
	}
	if base.B2i32(E == 3)&H == 0 {
		goto a
	}
j:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	g = af
k:
	if g == w {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if K == 0 {
		goto l
	}
	ag = Fn31424(m, K)
	a = m.M
	L = ag
m:
	g = L
	goto k
g:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*I(p.Add(a, u(b))) = X
	z = Fn31447(m, h, b)
	a = m.M
	if z != c+24 {
		goto n
	}
o:
	A = *I(p.Add(a, v(u(e))+4))
	if A == 0 {
		goto p
	}
	Z = Fn31424(m, A)
	a = m.M
	B = Z
q:
	e = B
	goto f
h:
	j = c
r:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != W {
		j = k
		goto r
	}
	y = k
	goto i
n:
	Y = Fn31315(m, h, z)
	a = m.M
	goto o
p:
	l = e
s:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != aa {
		l = n
		goto s
	}
	B = n
	goto q
a:
	N = *I(p.Add(a, v(u(d))+4))
	if N == 0 {
		goto t
	}
	ai = Fn31424(m, N)
	a = m.M
	O = ai
u:
	d = O
	goto d
l:
	o = g
v:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if o != ah {
		o = q
		goto v
	}
	L = q
	goto m
t:
	r = d
w:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if r != aj {
		r = s
		goto w
	}
	O = s
	goto u
}
func Fn32796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, c, C, k, e, D, E, F, T, U, V, l, n, o, G, H i
	var W, X, Y, q, f, r, J, K, Z, aa, ab, s, h, d, g, L i
	var N, t, w, O, P, ac, ad, ae, x, y, z, Q, R, af, ag, ah i
	var A, j i
	S = m.G0
	c = S - 320
	m.G0 = c
	base.MemoryCopy(m, c, l1, i(160))
	C = 0
g:
	k = C + 160
	e = k + l1
	D = 36
	E = e + D
	F = c + D
	T = Fn29683(m, E, F)
	a = m.M
	if T == 0 {
		goto h
	}
	l = 1
a:
	if l != 0 {
		C = k
		goto g
	}
	if k == 160 {
		goto i
	}
	n = l2
j:
	o = n + -160
	G = n + -124
	H = c + 36
	W = Fn29683(m, G, H)
	a = m.M
	if W == 0 {
		goto k
	}
	q = 1
b:
	if q == 0 {
		n = o
		goto j
	}
	h = o
c:
	d = e
	g = h
l:
	if u(g) <= u(d) {
		goto m
	}
	L = 160
	base.MemoryCopy(m, c+L, d, L)
	base.MemoryCopy(m, d, g, i(160))
	N = 160
	base.MemoryCopy(m, g, c+N, N)
	t = d
n:
	w = t + 160
	O = t + 196
	P = c + 36
	ac = Fn29683(m, O, P)
	a = m.M
	if ac == 0 {
		goto o
	}
	x = 1
d:
	if x != 0 {
		t = w
		goto n
	}
	y = g
p:
	z = y + -160
	Q = y + -124
	R = c + 36
	af = Fn29683(m, Q, R)
	a = m.M
	if af == 0 {
		goto q
	}
	A = 1
e:
	if A == 0 {
		y = z
		goto p
	}
	d = w
	g = z
	goto l
h:
	U = Fn29684(m, E, F)
	a = m.M
	if U == 0 {
		l = 0
		goto a
	}
	V = Fn32798(m, e, c)
	a = m.M
	l = V
	goto a
i:
	f = l2
r:
	if u(f) <= u(e) {
		h = f
		goto c
	}
	r = f + -160
	J = f + -124
	K = c + 36
	Z = Fn29683(m, J, K)
	a = m.M
	if Z == 0 {
		goto s
	}
	s = 1
f:
	if s == 0 {
		f = r
		goto r
	}
	h = r
	goto c
k:
	X = Fn29684(m, G, H)
	a = m.M
	if X == 0 {
		q = 0
		goto b
	}
	Y = Fn32798(m, o, c)
	a = m.M
	q = Y
	goto b
s:
	aa = Fn29684(m, J, K)
	a = m.M
	if aa == 0 {
		s = 0
		goto f
	}
	ab = Fn32798(m, r, c)
	a = m.M
	s = ab
	goto f
m:
	j = d + -160
	if l1 == j {
		goto t
	}
	base.MemoryCopy(m, l1, j, i(160))
t:
	base.MemoryCopy(m, j, c, i(160))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(h) <= u(e)))
	*I(p.Add(a, u(l0))) = j
	m.G0 = c + 320
	return
o:
	ad = Fn29684(m, O, P)
	a = m.M
	if ad == 0 {
		x = 0
		goto d
	}
	ae = Fn32798(m, w, c)
	a = m.M
	x = ae
	goto d
q:
	ag = Fn29684(m, Q, R)
	a = m.M
	if ag == 0 {
		A = 0
		goto e
	}
	ah = Fn32798(m, z, c)
	a = m.M
	A = ah
	goto e
}
func Fn32817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, b, n, o, q, r, s, t, w, x, y, z, A, B, C, D i
	var E, F, G, H, K, L, N, c, O, P, d, Q, R, S, T, g i
	var e, U, V, f, W, X, k i
	var h, Y, Z j
	_, _, _, _, _ = A, G, R, S, X
	l = m.G0
	b = l - 64
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		k = l3
		goto c
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = h
	Fn32818(m, 0, l0, 1, l1, l4, l2, b+40, b+39)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+32)) = 0
	t = Fn32819(m, l0, l1, l4, b+40, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto f
	}
	x = *I(p.Add(a, v(u(b))+32))
	if -1 < x {
		g = l3
		goto d
	}
	*I(p.Add(a, v(u(b))+12)) = 10843052
	*J(p.Add(a, v(u(b))+16)) = 0
	y = 0
	*I(p.Add(a, v(u(b))+24)) = y
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(b))+28)) = z
	A = Fn32755(m, b+16, l0+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 28, 4)))
	m.T0[D].(func(*base.Module, i, i))(m, l3, b+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	S = Fn30511(m, b+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	g = l3
d:
	e = b + 40
	Fn32835(m, e)
	a = m.M
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	V = *I(p.Add(a, v(u(e))+4))
	f = V
g:
	if f == U {
		goto h
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9018(m, W, 4032)
	a = m.M
	f = f + 4
	goto g
c:
	m.G0 = b + 64
	return k
b:
	return 0
a:
	N = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c = b + 40
	Fn32835(m, c)
	a = m.M
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	P = *I(p.Add(a, v(u(c))+4))
	d = P
i:
	if d == O {
		goto j
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9018(m, Q, 4032)
	a = m.M
	d = d + 4
	goto i
f:
	K = Fn32820(m, l0, l1, 2, b+40, l2, l3, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = K
	goto d
e:
	F = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	G = Fn30511(m, b+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
k:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto b
j:
	R = Fn32836(m, c)
	a = m.M
	goto k
l:
	k = g
	goto c
h:
	X = Fn32836(m, e)
	a = m.M
	goto l
}
func Fn33077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, b, n, o, q, r, s, t, w, x, y, z, A, B, C, D i
	var E, F, G, H, K, L, N, c, O, P, d, Q, R, S, T, g i
	var e, U, V, f, W, X, k i
	var h, Y, Z j
	_, _, _, _, _ = A, G, R, S, X
	l = m.G0
	b = l - 64
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		k = l3
		goto c
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = h
	Fn33078(m, 0, l0, 1, l1, l4, l2, b+40, b+39)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+32)) = 0
	t = Fn33079(m, l0, l1, l4, b+40, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto f
	}
	x = *I(p.Add(a, v(u(b))+32))
	if -1 < x {
		g = l3
		goto d
	}
	*I(p.Add(a, v(u(b))+12)) = 10843052
	*J(p.Add(a, v(u(b))+16)) = 0
	y = 0
	*I(p.Add(a, v(u(b))+24)) = y
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(b))+28)) = z
	A = Fn32755(m, b+16, l0+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 28, 4)))
	m.T0[D].(func(*base.Module, i, i))(m, l3, b+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	S = Fn30511(m, b+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	g = l3
d:
	e = b + 40
	Fn32835(m, e)
	a = m.M
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	V = *I(p.Add(a, v(u(e))+4))
	f = V
g:
	if f == U {
		goto h
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9018(m, W, 4032)
	a = m.M
	f = f + 4
	goto g
c:
	m.G0 = b + 64
	return k
b:
	return 0
a:
	N = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c = b + 40
	Fn32835(m, c)
	a = m.M
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	P = *I(p.Add(a, v(u(c))+4))
	d = P
i:
	if d == O {
		goto j
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9018(m, Q, 4032)
	a = m.M
	d = d + 4
	goto i
f:
	K = Fn33080(m, l0, l1, 2, b+40, l2, l3, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = K
	goto d
e:
	F = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	G = Fn30511(m, b+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
k:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto b
j:
	R = Fn32836(m, c)
	a = m.M
	goto k
l:
	k = g
	goto c
h:
	X = Fn32836(m, e)
	a = m.M
	goto l
}
func Fn33321(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, t, R, c, w, h, f, S, T, d, U, e, x, V, j i
	var k, W, y, X, z, Y, A, Z, l, n, aa, B, ab, ac, ad, C i
	var ae, D, E, F, G, H, af, g, K, ag, o, q, ah, L, N, ai i
	var r, s, aj, O, P, ak i
	_ = Y
	Q = m.G0
	b = Q - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	t = b + 8
	*I(p.Add(a, v(u(b))+4)) = t
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = R
b:
	if c == l1+4 {
		goto c
	}
	w = c + 24
	h = c + 20
	f = b + 4
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn31411(m, f, S)
	a = m.M
	*I(p.Add(a, u(f))) = b + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8))) = 0
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	d = T
d:
	if d != w {
		goto e
	}
	U = *I(p.Add(a, v(u(b))+4))
	e = U
f:
	if e != t {
		goto g
	}
	x = *I(p.Add(a, v(u(c))+4))
	if x == 0 {
		goto h
	}
	V = Fn31424(m, x)
	a = m.M
	y = V
i:
	c = y
	goto b
c:
	P = b + 4
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	Fn31411(m, P, ak)
	a = m.M
	m.G0 = b + 16
	return
e:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	C = ac + ad
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ab+i(u(C)>>2)&1073741820)), 0, 4)))
	D = ae + C&15*248
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4)))
	F = 1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 144, 4)))
	H = base.B2i32(G == F)
	if base.B2i32(E == F)&(H|base.B2i32(G == 3)) != 0 {
		goto j
	}
	if base.B2i32(E == 3)&H == 0 {
		goto a
	}
j:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	g = af
k:
	if g == w {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if K == 0 {
		goto l
	}
	ag = Fn31424(m, K)
	a = m.M
	L = ag
m:
	g = L
	goto k
g:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*I(p.Add(a, u(b))) = X
	z = Fn31447(m, h, b)
	a = m.M
	if z != c+24 {
		goto n
	}
o:
	A = *I(p.Add(a, v(u(e))+4))
	if A == 0 {
		goto p
	}
	Z = Fn31424(m, A)
	a = m.M
	B = Z
q:
	e = B
	goto f
h:
	j = c
r:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != W {
		j = k
		goto r
	}
	y = k
	goto i
n:
	Y = Fn31315(m, h, z)
	a = m.M
	goto o
p:
	l = e
s:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != aa {
		l = n
		goto s
	}
	B = n
	goto q
a:
	N = *I(p.Add(a, v(u(d))+4))
	if N == 0 {
		goto t
	}
	ai = Fn31424(m, N)
	a = m.M
	O = ai
u:
	d = O
	goto d
l:
	o = g
v:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if o != ah {
		o = q
		goto v
	}
	L = q
	goto m
t:
	r = d
w:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if r != aj {
		r = s
		goto w
	}
	O = s
	goto u
}
func Fn33469(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, ad, E, F, G, n, w, ae, f, af, ag, ah, ai, c, H, o i
	var x, y, aj, g, ak, al, am, an, e, ao, ap, J, aq, ar, as, K i
	var at, L, N, O, P, Q, au, z, av, aw, ax, ay, az, aA, aB, aC i
	var R, q, A, aD, h, aE, aF, aG, aH, j, S, T, U, V, W, aI i
	var B, r, X, s, aJ, k, aK, aL, aM, aN, l, Y, Z, aa, ab, ac i
	var aO, C, b i
	var aP, aQ, aR, aS, aT, aU, aV, aW d
	t = 0
	ad = m.G0
	E = 16
	F = ad - E
	m.G0 = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, v(u(l0))+4))
	ae = m.G0
	f = ae - E
	m.G0 = f
	af = Fn29296(m, l1, n)
	a = m.M
	if af != 0 {
		c = t
		goto c
	}
	ag = Fn29296(m, l1, w)
	a = m.M
	if ag != 0 {
		c = t
		goto c
	}
	ah = Fn29296(m, n, w)
	a = m.M
	if ah != 0 {
		c = t
		goto c
	}
	aP = Fn30095(m, n, l1, G)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = aP
	aQ = Fn30095(m, n, w, G)
	a = m.M
	*D(p.Add(a, u(f))) = aQ
	ai = Fn30049(m, f+8, f)
	a = m.M
	c = ai
c:
	m.G0 = f + 16
	H = *I(p.Add(a, v(u(l0))+8))
	o = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, v(u(l0))+4))
	y = 0
	aj = m.G0
	g = aj - 16
	m.G0 = g
	ak = Fn29296(m, l2, o)
	a = m.M
	if ak != 0 {
		e = y
		goto d
	}
	al = Fn29296(m, l2, x)
	a = m.M
	if al != 0 {
		e = y
		goto d
	}
	am = Fn29296(m, o, x)
	a = m.M
	if am != 0 {
		e = y
		goto d
	}
	aR = Fn30095(m, o, l2, H)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aR
	aS = Fn30095(m, o, x, H)
	a = m.M
	*D(p.Add(a, u(g))) = aS
	an = Fn30049(m, g+8, g)
	a = m.M
	e = an
d:
	m.G0 = g + 16
	if c|e != 0 {
		goto k
	}
	ao = *I(p.Add(a, u(l0)))
	ap = *I(p.Add(a, v(u(l0))+4))
	J = Fn30036(m, ao, ap, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = *I(p.Add(a, u(l0)))
	as = *I(p.Add(a, v(u(l0))+4))
	K = Fn30036(m, ar, as, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if J == K {
		goto l
	}
	b = base.B2i32(J < K)
a:
	m.G0 = F + 16
	return b
k:
	if c != 0 {
		goto g
	}
	av = *I(p.Add(a, u(l0)))
	aw = *I(p.Add(a, v(u(l0))+4))
	ax = Fn30036(m, av, aw, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax != -1 {
		goto g
	}
	b = 1
	goto a
l:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if L == N {
		goto m
	}
	z = base.B2i32(L < N)
h:
	b = z
	goto a
b:
	return 0
m:
	O = *I(p.Add(a, v(u(l1))+32))
	P = *I(p.Add(a, v(u(l2))+32))
	if O != P {
		z = base.B2i32(O < P)
		goto h
	}
	Q = 56
	au = Fn29683(m, l1+Q, l2+Q)
	a = m.M
	z = au
	goto h
g:
	if e != 0 {
		goto n
	}
	az = *I(p.Add(a, u(l0)))
	aA = *I(p.Add(a, v(u(l0))+4))
	aB = Fn30036(m, az, aA, l2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if aB == -1 {
		b = 0
		goto a
	}
n:
	if c != e {
		b = base.B2i32(c < e)
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+8))
	q = *I(p.Add(a, v(u(l0))+4))
	A = 0
	aD = m.G0
	h = aD - 16
	m.G0 = h
	aE = Fn29296(m, l2, q)
	a = m.M
	if aE != 0 {
		j = A
		goto e
	}
	aF = Fn29296(m, l2, l1)
	a = m.M
	if aF != 0 {
		j = A
		goto e
	}
	aG = Fn29296(m, q, l1)
	a = m.M
	if aG != 0 {
		j = A
		goto e
	}
	aT = Fn30095(m, q, l2, R)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = aT
	aU = Fn30095(m, q, l1, R)
	a = m.M
	*D(p.Add(a, u(h))) = aU
	aH = Fn30049(m, h+8, h)
	a = m.M
	j = aH
e:
	m.G0 = h + 16
	if j != 0 {
		goto o
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if S == T {
		goto p
	}
	B = base.B2i32(S < T)
i:
	b = B
	goto a
o:
	r = 0
	X = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, v(u(l0))+4))
	aJ = m.G0
	k = aJ - 16
	m.G0 = k
	aK = Fn29296(m, l1, s)
	a = m.M
	if aK != 0 {
		l = r
		goto f
	}
	aL = Fn29296(m, l1, l2)
	a = m.M
	if aL != 0 {
		l = r
		goto f
	}
	aM = Fn29296(m, s, l2)
	a = m.M
	if aM != 0 {
		l = r
		goto f
	}
	aV = Fn30095(m, s, l1, X)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = aV
	aW = Fn30095(m, s, l2, X)
	a = m.M
	*D(p.Add(a, u(k))) = aW
	aN = Fn30049(m, k+8, k)
	a = m.M
	l = aN
f:
	m.G0 = k + 16
	if j == r-l {
		goto q
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if Y == Z {
		goto r
	}
	C = base.B2i32(Y < Z)
j:
	b = C
	goto a
p:
	U = *I(p.Add(a, v(u(l1))+32))
	V = *I(p.Add(a, v(u(l2))+32))
	if U != V {
		B = base.B2i32(U < V)
		goto i
	}
	W = 56
	aI = Fn29683(m, l1+W, l2+W)
	a = m.M
	B = aI
	goto i
q:
	b = base.B2i32(l < j)
	goto a
r:
	aa = *I(p.Add(a, v(u(l1))+32))
	ab = *I(p.Add(a, v(u(l2))+32))
	if aa != ab {
		C = base.B2i32(aa < ab)
		goto j
	}
	ac = 56
	aO = Fn29683(m, l1+ac, l2+ac)
	a = m.M
	C = aO
	goto j
}
func Fn35203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var U, l, V, n, W, o, q, r, X, s, t, w, x, Y, y, z i
	var A, B, Z, C, b, aa, g, E, F, ab, c, ac, G, H, h, I i
	var K, ad, e, ae, L, N, k, O, P, af, f, ag, Q, R, S, T i
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw j
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI j
	var aJ, aK, aL, aM, aN, aO, aP, aQ d
	U = m.G0
	l = U - 80
	m.G0 = l
	V = m.G0
	n = V - 64
	m.G0 = n
	Fn35205(m, l0, l1, l2)
	a = m.M
	W = Fn35199(m, l3, l2)
	a = m.M
	if W == 0 {
	} else {
		ah = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
		ai = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
		*J(p.Add(a, v(u(l2))+8)) = ai
		o = 16
		q = l2 + o
		aj = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
		r = l3 + o
		ak = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
		*J(p.Add(a, u(q))) = ak
		*J(p.Add(a, v(u(l3))+8)) = ah
		*J(p.Add(a, u(r))) = aj
		X = Fn35199(m, l2, l1)
		a = m.M
		if X == 0 {
		} else {
			al = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
			s = l2 + 8
			am = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
			*J(p.Add(a, v(u(l1))+8)) = am
			t = 16
			w = l1 + t
			an = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
			x = l2 + t
			ao = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
			*J(p.Add(a, u(w))) = ao
			*J(p.Add(a, u(s))) = al
			*J(p.Add(a, u(x))) = an
			Y = Fn35199(m, l1, l0)
			a = m.M
			if Y == 0 {
			} else {
				ap = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
				y = l1 + 8
				aq = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
				*J(p.Add(a, v(u(l0))+8)) = aq
				z = 16
				A = l0 + z
				ar = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
				B = l1 + z
				as = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
				*J(p.Add(a, u(A))) = as
				*J(p.Add(a, u(y))) = ap
				*J(p.Add(a, u(B))) = ar
			}
		}
	}
	m.G0 = n + 64
	Z = m.G0
	C = 16
	b = Z - C
	m.G0 = b
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = aJ
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*D(p.Add(a, u(b))) = aK
	aa = Fn29584(m, b+8, b)
	a = m.M
	m.G0 = b + C
	if aa == 0 {
	} else {
		at = *J(p.Add(a, v(u(l3))+8))
		au = *J(p.Add(a, v(u(l4))+8))
		*J(p.Add(a, v(u(l3))+8)) = au
		g = 16
		E = l3 + g
		av = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
		F = l4 + g
		aw = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
		*J(p.Add(a, u(E))) = aw
		*J(p.Add(a, v(u(l4))+8)) = at
		*J(p.Add(a, u(F))) = av
		ab = m.G0
		c = ab - g
		m.G0 = c
		aL = *D(p.Add(a, v(u(l3))+8))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aL
		aM = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
		*D(p.Add(a, u(c))) = aM
		ac = Fn29584(m, c+8, c)
		a = m.M
		m.G0 = c + g
		if ac == 0 {
		} else {
			ax = *J(p.Add(a, v(u(l2))+8))
			G = 8
			H = l3 + G
			ay = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
			*J(p.Add(a, v(u(l2))+8)) = ay
			h = 16
			I = l2 + h
			az = *J(p.Add(a, base.MemoryEA(m, v(u(I)), 0, 8)))
			K = l3 + h
			aA = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
			*J(p.Add(a, u(I))) = aA
			*J(p.Add(a, u(H))) = ax
			*J(p.Add(a, u(K))) = az
			ad = m.G0
			e = ad - h
			m.G0 = e
			aN = *D(p.Add(a, v(u(l2))+8))
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aN
			aO = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
			*D(p.Add(a, u(e))) = aO
			ae = Fn29584(m, e+G, e)
			a = m.M
			m.G0 = e + h
			if ae == 0 {
			} else {
				aB = *J(p.Add(a, v(u(l1))+8))
				L = 8
				N = l2 + L
				aC = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
				*J(p.Add(a, v(u(l1))+8)) = aC
				k = 16
				O = l1 + k
				aD = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
				P = l2 + k
				aE = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
				*J(p.Add(a, u(O))) = aE
				*J(p.Add(a, u(N))) = aB
				*J(p.Add(a, u(P))) = aD
				af = m.G0
				f = af - k
				m.G0 = f
				aP = *D(p.Add(a, v(u(l1))+8))
				*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = aP
				aQ = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
				*D(p.Add(a, u(f))) = aQ
				ag = Fn29584(m, f+L, f)
				a = m.M
				m.G0 = f + k
				if ag == 0 {
				} else {
					aF = *J(p.Add(a, v(u(l0))+8))
					Q = l1 + 8
					aG = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
					*J(p.Add(a, v(u(l0))+8)) = aG
					R = 16
					S = l0 + R
					aH = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
					T = l1 + R
					aI = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
					*J(p.Add(a, u(S))) = aI
					*J(p.Add(a, u(Q))) = aF
					*J(p.Add(a, u(T))) = aH
				}
			}
		}
	}
	m.G0 = l + 80
	return
}
func Fn35204(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ac, b, z, A, B, C, n, k, E, F, ad, G, c, H, K, L i
	var o, N, ae, O, e, af, P, q, r, f, s, t, w, Q, R, S i
	var x, l, T, U, ag, V, g, W, X, Y, y, Z, aa, ah, ab, h i
	var ai i
	var aj, ak, al, am, an, ao, ap, aq d
	var ar, as, at, au, av, aw j
	ac = m.G0
	b = ac - 32
	m.G0 = b
	z = base.I32_div_s(l2-l0, i(24))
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
	k = l0 + n*24
	E = C + 2
	if l1 <= E {
		o = k
		N = n
		goto b
	}
	F = k + 24
	ad = m.G0
	G = 16
	c = ad - G
	m.G0 = c
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aj
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	*D(p.Add(a, u(c))) = ak
	H = Fn29584(m, c+8, c)
	a = m.M
	m.G0 = c + G
	if H != 0 {
		goto c
	}
	K = k
d:
	if H != 0 {
		goto e
	}
	L = n
f:
	o = K
	N = L
b:
	ae = m.G0
	O = 16
	e = ae - O
	m.G0 = e
	al = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = al
	am = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, u(e))) = am
	af = Fn29584(m, e+8, e)
	a = m.M
	m.G0 = e + O
	if af != 0 {
		goto a
	}
	P = 16
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l2+P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = ar
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	as = *J(p.Add(a, v(u(l2))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = as
	r = l2
	s = o
	w = N
	q = r
	f = s
	t = w
g:
	at = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = at
	Q = 16
	au = *J(p.Add(a, base.MemoryEA(m, v(u(f+Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+Q)), 0, 8))) = au
	if A < t {
		goto h
	}
	R = 1
	S = t << (uint(R) % 32)
	x = S | R
	l = l0 + x*24
	T = S + 2
	if l1 <= T {
		y = l
		Z = x
		goto i
	}
	U = l + 24
	ag = m.G0
	V = 16
	g = ag - V
	m.G0 = g
	an = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = an
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 8)))
	*D(p.Add(a, u(g))) = ao
	W = Fn29584(m, g+8, g)
	a = m.M
	m.G0 = g + V
	if W != 0 {
		goto j
	}
	X = l
k:
	if W != 0 {
		goto l
	}
	Y = x
m:
	y = X
	Z = Y
i:
	aa = 8
	ah = m.G0
	ab = 16
	h = ah - ab
	m.G0 = h
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = ap
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(b+aa)), 8, 8)))
	*D(p.Add(a, u(h))) = aq
	ai = Fn29584(m, h+aa, h)
	a = m.M
	m.G0 = h + ab
	if ai == 0 {
		r = f
		s = y
		w = Z
		q = r
		f = s
		t = w
		goto g
	}
h:
	av = *J(p.Add(a, base.MemoryEA(m, v(u(b+P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = av
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = aw
a:
	m.G0 = b + 32
	return
c:
	K = F
	goto d
e:
	L = E
	goto f
j:
	X = U
	goto k
l:
	Y = T
	goto m
}
func Fn36420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, ad, E, F, G, n, w, ae, f, af, ag, ah, ai, c, H, o i
	var x, y, aj, g, ak, al, am, an, e, ao, ap, J, aq, ar, as, K i
	var at, L, N, O, P, Q, au, z, av, aw, ax, ay, az, aA, aB, aC i
	var R, q, A, aD, h, aE, aF, aG, aH, j, S, T, U, V, W, aI i
	var B, r, X, s, aJ, k, aK, aL, aM, aN, l, Y, Z, aa, ab, ac i
	var aO, C, b i
	var aP, aQ, aR, aS, aT, aU, aV, aW d
	t = 0
	ad = m.G0
	E = 16
	F = ad - E
	m.G0 = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, v(u(l0))+4))
	ae = m.G0
	f = ae - E
	m.G0 = f
	af = Fn29296(m, l1, n)
	a = m.M
	if af != 0 {
		c = t
		goto c
	}
	ag = Fn29296(m, l1, w)
	a = m.M
	if ag != 0 {
		c = t
		goto c
	}
	ah = Fn29296(m, n, w)
	a = m.M
	if ah != 0 {
		c = t
		goto c
	}
	aP = Fn30095(m, n, l1, G)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = aP
	aQ = Fn30095(m, n, w, G)
	a = m.M
	*D(p.Add(a, u(f))) = aQ
	ai = Fn30049(m, f+8, f)
	a = m.M
	c = ai
c:
	m.G0 = f + 16
	H = *I(p.Add(a, v(u(l0))+8))
	o = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, v(u(l0))+4))
	y = 0
	aj = m.G0
	g = aj - 16
	m.G0 = g
	ak = Fn29296(m, l2, o)
	a = m.M
	if ak != 0 {
		e = y
		goto d
	}
	al = Fn29296(m, l2, x)
	a = m.M
	if al != 0 {
		e = y
		goto d
	}
	am = Fn29296(m, o, x)
	a = m.M
	if am != 0 {
		e = y
		goto d
	}
	aR = Fn30095(m, o, l2, H)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aR
	aS = Fn30095(m, o, x, H)
	a = m.M
	*D(p.Add(a, u(g))) = aS
	an = Fn30049(m, g+8, g)
	a = m.M
	e = an
d:
	m.G0 = g + 16
	if c|e != 0 {
		goto k
	}
	ao = *I(p.Add(a, u(l0)))
	ap = *I(p.Add(a, v(u(l0))+4))
	J = Fn30036(m, ao, ap, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = *I(p.Add(a, u(l0)))
	as = *I(p.Add(a, v(u(l0))+4))
	K = Fn30036(m, ar, as, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if J == K {
		goto l
	}
	b = base.B2i32(J < K)
a:
	m.G0 = F + 16
	return b
k:
	if c != 0 {
		goto g
	}
	av = *I(p.Add(a, u(l0)))
	aw = *I(p.Add(a, v(u(l0))+4))
	ax = Fn30036(m, av, aw, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax != -1 {
		goto g
	}
	b = 1
	goto a
l:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if L == N {
		goto m
	}
	z = base.B2i32(L < N)
h:
	b = z
	goto a
b:
	return 0
m:
	O = *I(p.Add(a, v(u(l1))+32))
	P = *I(p.Add(a, v(u(l2))+32))
	if O != P {
		z = base.B2i32(O < P)
		goto h
	}
	Q = 56
	au = Fn29683(m, l1+Q, l2+Q)
	a = m.M
	z = au
	goto h
g:
	if e != 0 {
		goto n
	}
	az = *I(p.Add(a, u(l0)))
	aA = *I(p.Add(a, v(u(l0))+4))
	aB = Fn30036(m, az, aA, l2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if aB == -1 {
		b = 0
		goto a
	}
n:
	if c != e {
		b = base.B2i32(e < c)
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+8))
	q = *I(p.Add(a, v(u(l0))+4))
	A = 0
	aD = m.G0
	h = aD - 16
	m.G0 = h
	aE = Fn29296(m, l2, q)
	a = m.M
	if aE != 0 {
		j = A
		goto e
	}
	aF = Fn29296(m, l2, l1)
	a = m.M
	if aF != 0 {
		j = A
		goto e
	}
	aG = Fn29296(m, q, l1)
	a = m.M
	if aG != 0 {
		j = A
		goto e
	}
	aT = Fn30095(m, q, l2, R)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = aT
	aU = Fn30095(m, q, l1, R)
	a = m.M
	*D(p.Add(a, u(h))) = aU
	aH = Fn30049(m, h+8, h)
	a = m.M
	j = aH
e:
	m.G0 = h + 16
	if j != 0 {
		goto o
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if S == T {
		goto p
	}
	B = base.B2i32(S < T)
i:
	b = B
	goto a
o:
	r = 0
	X = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, v(u(l0))+4))
	aJ = m.G0
	k = aJ - 16
	m.G0 = k
	aK = Fn29296(m, l1, s)
	a = m.M
	if aK != 0 {
		l = r
		goto f
	}
	aL = Fn29296(m, l1, l2)
	a = m.M
	if aL != 0 {
		l = r
		goto f
	}
	aM = Fn29296(m, s, l2)
	a = m.M
	if aM != 0 {
		l = r
		goto f
	}
	aV = Fn30095(m, s, l1, X)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = aV
	aW = Fn30095(m, s, l2, X)
	a = m.M
	*D(p.Add(a, u(k))) = aW
	aN = Fn30049(m, k+8, k)
	a = m.M
	l = aN
f:
	m.G0 = k + 16
	if j == r-l {
		goto q
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if Y == Z {
		goto r
	}
	C = base.B2i32(Y < Z)
j:
	b = C
	goto a
p:
	U = *I(p.Add(a, v(u(l1))+32))
	V = *I(p.Add(a, v(u(l2))+32))
	if U != V {
		B = base.B2i32(U < V)
		goto i
	}
	W = 56
	aI = Fn29683(m, l1+W, l2+W)
	a = m.M
	B = aI
	goto i
q:
	b = base.B2i32(j < l)
	goto a
r:
	aa = *I(p.Add(a, v(u(l1))+32))
	ab = *I(p.Add(a, v(u(l2))+32))
	if aa != ab {
		C = base.B2i32(aa < ab)
		goto j
	}
	ac = 56
	aO = Fn29683(m, l1+ac, l2+ac)
	a = m.M
	C = aO
	goto j
}
func Fn37237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, c, C, k, e, D, E, F, T, U, V, l, n, o, G, H i
	var W, X, Y, q, f, r, J, K, Z, aa, ab, s, h, d, g, L i
	var N, t, w, O, P, ac, ad, ae, x, y, z, Q, R, af, ag, ah i
	var A, j i
	S = m.G0
	c = S - 288
	m.G0 = c
	base.MemoryCopy(m, c, l1, i(144))
	C = 0
g:
	k = C + 144
	e = k + l1
	D = 36
	E = e + D
	F = c + D
	T = Fn29683(m, E, F)
	a = m.M
	if T == 0 {
		goto h
	}
	l = 1
a:
	if l != 0 {
		C = k
		goto g
	}
	if k == 144 {
		goto i
	}
	n = l2
j:
	o = n + -144
	G = n + -108
	H = c + 36
	W = Fn29683(m, G, H)
	a = m.M
	if W == 0 {
		goto k
	}
	q = 1
b:
	if q == 0 {
		n = o
		goto j
	}
	h = o
c:
	d = e
	g = h
l:
	if u(g) <= u(d) {
		goto m
	}
	L = 144
	base.MemoryCopy(m, c+L, d, L)
	base.MemoryCopy(m, d, g, i(144))
	N = 144
	base.MemoryCopy(m, g, c+N, N)
	t = d
n:
	w = t + 144
	O = t + 180
	P = c + 36
	ac = Fn29683(m, O, P)
	a = m.M
	if ac == 0 {
		goto o
	}
	x = 1
d:
	if x != 0 {
		t = w
		goto n
	}
	y = g
p:
	z = y + -144
	Q = y + -108
	R = c + 36
	af = Fn29683(m, Q, R)
	a = m.M
	if af == 0 {
		goto q
	}
	A = 1
e:
	if A == 0 {
		y = z
		goto p
	}
	d = w
	g = z
	goto l
h:
	U = Fn29684(m, E, F)
	a = m.M
	if U == 0 {
		l = 0
		goto a
	}
	V = Fn37239(m, e, c)
	a = m.M
	l = V
	goto a
i:
	f = l2
r:
	if u(f) <= u(e) {
		h = f
		goto c
	}
	r = f + -144
	J = f + -108
	K = c + 36
	Z = Fn29683(m, J, K)
	a = m.M
	if Z == 0 {
		goto s
	}
	s = 1
f:
	if s == 0 {
		f = r
		goto r
	}
	h = r
	goto c
k:
	X = Fn29684(m, G, H)
	a = m.M
	if X == 0 {
		q = 0
		goto b
	}
	Y = Fn37239(m, o, c)
	a = m.M
	q = Y
	goto b
s:
	aa = Fn29684(m, J, K)
	a = m.M
	if aa == 0 {
		s = 0
		goto f
	}
	ab = Fn37239(m, r, c)
	a = m.M
	s = ab
	goto f
m:
	j = d + -144
	if l1 == j {
		goto t
	}
	base.MemoryCopy(m, l1, j, i(144))
t:
	base.MemoryCopy(m, j, c, i(144))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(h) <= u(e)))
	*I(p.Add(a, u(l0))) = j
	m.G0 = c + 288
	return
o:
	ad = Fn29684(m, O, P)
	a = m.M
	if ad == 0 {
		x = 0
		goto d
	}
	ae = Fn37239(m, w, c)
	a = m.M
	x = ae
	goto d
q:
	ag = Fn29684(m, Q, R)
	a = m.M
	if ag == 0 {
		A = 0
		goto e
	}
	ah = Fn37239(m, z, c)
	a = m.M
	A = ah
	goto e
}
func Fn37259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, c, C, k, e, D, E, F, T, U, V, l, n, o, G, H i
	var W, X, Y, q, f, r, J, K, Z, aa, ab, s, h, d, g, L i
	var N, t, w, O, P, ac, ad, ae, x, y, z, Q, R, af, ag, ah i
	var A, j i
	S = m.G0
	c = S - 288
	m.G0 = c
	base.MemoryCopy(m, c, l1, i(144))
	C = 0
g:
	k = C + 144
	e = k + l1
	D = 92
	E = e + D
	F = c + D
	T = Fn29683(m, E, F)
	a = m.M
	if T == 0 {
		goto h
	}
	l = 1
a:
	if l != 0 {
		C = k
		goto g
	}
	if k == 144 {
		goto i
	}
	n = l2
j:
	o = n + -144
	G = n + -52
	H = c + 92
	W = Fn29683(m, G, H)
	a = m.M
	if W == 0 {
		goto k
	}
	q = 1
b:
	if q == 0 {
		n = o
		goto j
	}
	h = o
c:
	d = e
	g = h
l:
	if u(g) <= u(d) {
		goto m
	}
	L = 144
	base.MemoryCopy(m, c+L, d, L)
	base.MemoryCopy(m, d, g, i(144))
	N = 144
	base.MemoryCopy(m, g, c+N, N)
	t = d
n:
	w = t + 144
	O = t + 236
	P = c + 92
	ac = Fn29683(m, O, P)
	a = m.M
	if ac == 0 {
		goto o
	}
	x = 1
d:
	if x != 0 {
		t = w
		goto n
	}
	y = g
p:
	z = y + -144
	Q = y + -52
	R = c + 92
	af = Fn29683(m, Q, R)
	a = m.M
	if af == 0 {
		goto q
	}
	A = 1
e:
	if A == 0 {
		y = z
		goto p
	}
	d = w
	g = z
	goto l
h:
	U = Fn29684(m, E, F)
	a = m.M
	if U == 0 {
		l = 0
		goto a
	}
	V = Fn37261(m, e, c)
	a = m.M
	l = V
	goto a
i:
	f = l2
r:
	if u(f) <= u(e) {
		h = f
		goto c
	}
	r = f + -144
	J = f + -52
	K = c + 92
	Z = Fn29683(m, J, K)
	a = m.M
	if Z == 0 {
		goto s
	}
	s = 1
f:
	if s == 0 {
		f = r
		goto r
	}
	h = r
	goto c
k:
	X = Fn29684(m, G, H)
	a = m.M
	if X == 0 {
		q = 0
		goto b
	}
	Y = Fn37261(m, o, c)
	a = m.M
	q = Y
	goto b
s:
	aa = Fn29684(m, J, K)
	a = m.M
	if aa == 0 {
		s = 0
		goto f
	}
	ab = Fn37261(m, r, c)
	a = m.M
	s = ab
	goto f
m:
	j = d + -144
	if l1 == j {
		goto t
	}
	base.MemoryCopy(m, l1, j, i(144))
t:
	base.MemoryCopy(m, j, c, i(144))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(h) <= u(e)))
	*I(p.Add(a, u(l0))) = j
	m.G0 = c + 288
	return
o:
	ad = Fn29684(m, O, P)
	a = m.M
	if ad == 0 {
		x = 0
		goto d
	}
	ae = Fn37261(m, w, c)
	a = m.M
	x = ae
	goto d
q:
	ag = Fn29684(m, Q, R)
	a = m.M
	if ag == 0 {
		A = 0
		goto e
	}
	ah = Fn37261(m, z, c)
	a = m.M
	A = ah
	goto e
}
func Fn37635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var X, l, Y, n, Z, o, q, r, aa, s, t, w, x, ab, y, z i
	var A, B, ac, b, ad, ae, C, g, E, F, af, c, ag, ah, G, H i
	var I, h, K, L, ai, e, aj, ak, N, O, P, k, Q, R, al, f i
	var am, an, S, T, U, V, W i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD j
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP j
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 d
	X = m.G0
	l = X - 80
	m.G0 = l
	Y = m.G0
	n = Y - 64
	m.G0 = n
	Fn37637(m, l0, l1, l2)
	a = m.M
	Z = Fn29593(m, l3, l2)
	a = m.M
	if Z == 0 {
	} else {
		ao = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
		ap = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
		*J(p.Add(a, v(u(l2))+8)) = ap
		o = 16
		q = l2 + o
		aq = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
		r = l3 + o
		ar = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
		*J(p.Add(a, u(q))) = ar
		*J(p.Add(a, v(u(l3))+8)) = ao
		*J(p.Add(a, u(r))) = aq
		aa = Fn29593(m, l2, l1)
		a = m.M
		if aa == 0 {
		} else {
			as = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
			s = l2 + 8
			at = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
			*J(p.Add(a, v(u(l1))+8)) = at
			t = 16
			w = l1 + t
			au = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
			x = l2 + t
			av = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
			*J(p.Add(a, u(w))) = av
			*J(p.Add(a, u(s))) = as
			*J(p.Add(a, u(x))) = au
			ab = Fn29593(m, l1, l0)
			a = m.M
			if ab == 0 {
			} else {
				aw = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
				y = l1 + 8
				ax = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
				*J(p.Add(a, v(u(l0))+8)) = ax
				z = 16
				A = l0 + z
				ay = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
				B = l1 + z
				az = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
				*J(p.Add(a, u(A))) = az
				*J(p.Add(a, u(y))) = aw
				*J(p.Add(a, u(B))) = ay
			}
		}
	}
	m.G0 = n + 64
	ac = m.G0
	b = ac - 16
	m.G0 = b
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = aQ
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*D(p.Add(a, u(b))) = aR
	ad = Fn29370(m, b+8, b)
	a = m.M
	if ad == 0 {
		aS = *D(p.Add(a, v(u(b))+8))
		aT = *D(p.Add(a, u(b)))
		C = base.F64_lt(aS, aT)
	} else {
		ae = Fn29595(m, l4, l3)
		a = m.M
		C = ae
	}
	m.G0 = b + 16
	if C == 0 {
	} else {
		aA = *J(p.Add(a, v(u(l3))+8))
		aB = *J(p.Add(a, v(u(l4))+8))
		*J(p.Add(a, v(u(l3))+8)) = aB
		g = 16
		E = l3 + g
		aC = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
		F = l4 + g
		aD = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
		*J(p.Add(a, u(E))) = aD
		*J(p.Add(a, v(u(l4))+8)) = aA
		*J(p.Add(a, u(F))) = aC
		af = m.G0
		c = af - g
		m.G0 = c
		aU = *D(p.Add(a, v(u(l3))+8))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aU
		aV = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
		*D(p.Add(a, u(c))) = aV
		ag = Fn29370(m, c+8, c)
		a = m.M
		if ag == 0 {
			aW = *D(p.Add(a, v(u(c))+8))
			aX = *D(p.Add(a, u(c)))
			G = base.F64_lt(aW, aX)
		} else {
			ah = Fn29595(m, l3, l2)
			a = m.M
			G = ah
		}
		m.G0 = c + 16
		if G == 0 {
		} else {
			aE = *J(p.Add(a, v(u(l2))+8))
			H = 8
			I = l3 + H
			aF = *J(p.Add(a, base.MemoryEA(m, v(u(I)), 0, 8)))
			*J(p.Add(a, v(u(l2))+8)) = aF
			h = 16
			K = l2 + h
			aG = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
			L = l3 + h
			aH = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
			*J(p.Add(a, u(K))) = aH
			*J(p.Add(a, u(I))) = aE
			*J(p.Add(a, u(L))) = aG
			ai = m.G0
			e = ai - h
			m.G0 = e
			aY = *D(p.Add(a, v(u(l2))+8))
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aY
			aZ = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
			*D(p.Add(a, u(e))) = aZ
			aj = Fn29370(m, e+H, e)
			a = m.M
			if aj == 0 {
				a0 = *D(p.Add(a, v(u(e))+8))
				a1 = *D(p.Add(a, u(e)))
				N = base.F64_lt(a0, a1)
			} else {
				ak = Fn29595(m, l2, l1)
				a = m.M
				N = ak
			}
			m.G0 = e + 16
			if N == 0 {
			} else {
				aI = *J(p.Add(a, v(u(l1))+8))
				O = 8
				P = l2 + O
				aJ = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
				*J(p.Add(a, v(u(l1))+8)) = aJ
				k = 16
				Q = l1 + k
				aK = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
				R = l2 + k
				aL = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
				*J(p.Add(a, u(Q))) = aL
				*J(p.Add(a, u(P))) = aI
				*J(p.Add(a, u(R))) = aK
				al = m.G0
				f = al - k
				m.G0 = f
				a2 = *D(p.Add(a, v(u(l1))+8))
				*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = a2
				a3 = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
				*D(p.Add(a, u(f))) = a3
				am = Fn29370(m, f+O, f)
				a = m.M
				if am == 0 {
					a4 = *D(p.Add(a, v(u(f))+8))
					a5 = *D(p.Add(a, u(f)))
					S = base.F64_lt(a4, a5)
				} else {
					an = Fn29595(m, l1, l0)
					a = m.M
					S = an
				}
				m.G0 = f + 16
				if S == 0 {
				} else {
					aM = *J(p.Add(a, v(u(l0))+8))
					T = l1 + 8
					aN = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
					*J(p.Add(a, v(u(l0))+8)) = aN
					U = 16
					V = l0 + U
					aO = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
					W = l1 + U
					aP = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
					*J(p.Add(a, u(V))) = aP
					*J(p.Add(a, u(T))) = aM
					*J(p.Add(a, u(W))) = aO
				}
			}
		}
	}
	m.G0 = l + 80
	return
}
func Fn37636(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, b, E, F, G, H, q, k, K, r, ac, c, ad, ae, s, L i
	var N, n, O, af, e, ag, ah, P, Q, t, w, h, x, y, z, R i
	var S, T, A, l, U, B, ai, f, aj, ak, C, V, W, o, X, Y i
	var Z, al, g, am, an, aa i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD d
	var aE, aF, aG, aH, aI, aJ j
	ab = m.G0
	b = ab - 32
	m.G0 = b
	E = base.I32_div_s(l2-l0, i(24))
	if l1 < 2 {
		goto a
	}
	F = i(u(l1+-2) >> 1)
	if F < E {
		goto a
	}
	G = 1
	H = E << (uint(G) % 32)
	q = H | G
	k = l0 + q*24
	K = H + 2
	if l1 <= K {
		n = k
		O = q
		goto b
	}
	r = k + 24
	ac = m.G0
	c = ac - 16
	m.G0 = c
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ao
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*D(p.Add(a, u(c))) = ap
	ad = Fn29370(m, c+8, c)
	a = m.M
	if ad == 0 {
		goto c
	}
	ae = Fn29595(m, k, r)
	a = m.M
	s = ae
d:
	m.G0 = c + 16
	if s != 0 {
		goto e
	}
	L = k
f:
	if s != 0 {
		goto g
	}
	N = q
h:
	n = L
	O = N
b:
	af = m.G0
	e = af - 16
	m.G0 = e
	as = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = as
	at = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, u(e))) = at
	ag = Fn29370(m, e+8, e)
	a = m.M
	if ag == 0 {
		goto i
	}
	ah = Fn29595(m, n, l2)
	a = m.M
	P = ah
j:
	m.G0 = e + 16
	if P != 0 {
		goto a
	}
	Q = 16
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(l2+Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = aE
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	aF = *J(p.Add(a, v(u(l2))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = aF
	w = l2
	x = n
	z = O
	t = w
	h = x
	y = z
k:
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = aG
	R = 16
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(h+R)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+R)), 0, 8))) = aH
	if F < y {
		goto l
	}
	S = 1
	T = y << (uint(S) % 32)
	A = T | S
	l = l0 + A*24
	U = T + 2
	if l1 <= U {
		o = l
		X = A
		goto m
	}
	B = l + 24
	ai = m.G0
	f = ai - 16
	m.G0 = f
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = aw
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	*D(p.Add(a, u(f))) = ax
	aj = Fn29370(m, f+8, f)
	a = m.M
	if aj == 0 {
		goto n
	}
	ak = Fn29595(m, l, B)
	a = m.M
	C = ak
o:
	m.G0 = f + 16
	if C != 0 {
		goto p
	}
	V = l
q:
	if C != 0 {
		goto r
	}
	W = A
s:
	o = V
	X = W
m:
	Y = 8
	Z = b + Y
	al = m.G0
	g = al - 16
	m.G0 = g
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aA
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 8)))
	*D(p.Add(a, u(g))) = aB
	am = Fn29370(m, g+Y, g)
	a = m.M
	if am == 0 {
		goto t
	}
	an = Fn29595(m, o, Z)
	a = m.M
	aa = an
u:
	m.G0 = g + 16
	if aa == 0 {
		w = h
		x = o
		z = X
		t = w
		h = x
		y = z
		goto k
	}
l:
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(b+Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8))) = aI
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 8))) = aJ
a:
	m.G0 = b + 32
	return
c:
	aq = *D(p.Add(a, v(u(c))+8))
	ar = *D(p.Add(a, u(c)))
	s = base.F64_lt(aq, ar)
	goto d
e:
	L = r
	goto f
g:
	N = K
	goto h
i:
	au = *D(p.Add(a, v(u(e))+8))
	av = *D(p.Add(a, u(e)))
	P = base.F64_lt(au, av)
	goto j
n:
	ay = *D(p.Add(a, v(u(f))+8))
	az = *D(p.Add(a, u(f)))
	C = base.F64_lt(ay, az)
	goto o
p:
	V = B
	goto q
r:
	W = U
	goto s
t:
	aC = *D(p.Add(a, v(u(g))+8))
	aD = *D(p.Add(a, u(g)))
	aa = base.F64_lt(aC, aD)
	goto u
}
func Fn37709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, b, y, z, A, c, d, e, B, C, f, g, h, k, D, E i
	var l, n, o, q, F, G, r, s, t, w i
	var H, I, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y j
	x = m.G0
	b = x - 80
	m.G0 = b
	Fn37708(m, l0, l1, l2, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn30381(m, l4, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	I = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	*J(p.Add(a, v(u(l3))+8)) = I
	c = 16
	d = l3 + c
	K = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	e = l4 + c
	L = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(d))) = L
	*J(p.Add(a, v(u(l4))+8)) = H
	*J(p.Add(a, u(e))) = K
	B = Fn30381(m, l3, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	f = l3 + 8
	O = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, v(u(l2))+8)) = O
	g = 16
	h = l2 + g
	P = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	k = l3 + g
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(h))) = Q
	*J(p.Add(a, u(f))) = N
	*J(p.Add(a, u(k))) = P
	D = Fn30381(m, l2, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	l = l2 + 8
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, v(u(l1))+8)) = S
	n = 16
	o = l1 + n
	T = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	q = l2 + n
	U = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(o))) = U
	*J(p.Add(a, u(l))) = R
	*J(p.Add(a, u(q))) = T
	F = Fn30381(m, l1, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	r = l1 + 8
	W = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = W
	s = 16
	t = l0 + s
	X = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	w = l1 + s
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, u(t))) = Y
	*J(p.Add(a, u(r))) = V
	*J(p.Add(a, u(w))) = X
b:
	m.G0 = b + 80
	return
a:
	return
}
func Fn37710(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var R, b, s, t, w, x, f, d, y, z, A, S, B, C, g, D i
	var T, U, E, h, k, c, l, n, o, F, G, H, q, e, K, L i
	var N, V, O, P, r, Q, W, X i
	var Y, Z, aa, ab, ac, ad j
	R = m.G0
	b = R - 32
	m.G0 = b
	s = base.I32_div_s(l2-l0, i(24))
	if l1 < 2 {
		goto b
	}
	t = i(u(l1+-2) >> 1)
	if t < s {
		goto b
	}
	w = 1
	x = s << (uint(w) % 32)
	f = x | w
	d = l0 + f*24
	y = x + 2
	if l1 <= y {
		g = d
		D = f
		goto c
	}
	z = d + 24
	A = Fn30381(m, d, z)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if A != 0 {
		goto d
	}
	B = d
e:
	if A != 0 {
		goto f
	}
	C = f
g:
	g = B
	D = C
c:
	T = Fn30381(m, g, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto b
	}
	E = 16
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l2+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = Y
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = Z
	k = l2
	l = g
	o = D
	h = k
	c = l
	n = o
h:
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = aa
	F = 16
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(c+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+F)), 0, 8))) = ab
	if t < n {
		goto i
	}
	G = 1
	H = n << (uint(G) % 32)
	q = H | G
	e = l0 + q*24
	K = H + 2
	if l1 <= K {
		r = e
		Q = q
		goto j
	}
	L = e + 24
	N = Fn30381(m, e, L)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if N != 0 {
		goto k
	}
	O = e
l:
	if N != 0 {
		goto m
	}
	P = q
n:
	r = O
	Q = P
j:
	W = Fn30381(m, r, b+8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		k = c
		l = r
		o = Q
		h = k
		c = l
		n = o
		goto h
	}
i:
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(b+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = ad
b:
	m.G0 = b + 32
	return
a:
	return
d:
	B = z
	goto e
f:
	C = y
	goto g
k:
	O = L
	goto l
m:
	P = K
	goto n
}
func Fn38185(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var s, c, h, a, j, e, n, t, o, w, k, l, f, g, q, x i
	var r, d i
	s = m.G0
	c = s - 160
	m.G0 = c
	if l0 == l1 {
		goto a
	}
	h = 0
	a = l0
d:
	j = a + 168
	if j == l1 {
		goto a
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 272, 4)))
	n = *I(p.Add(b, v(u(a))+104))
	if n <= e {
		goto e
	}
	t = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 276, 4)))
	k = t
f:
	base.MemoryCopy(m, c+56, j, i(104))
	base.MemoryCopy(m, c, a+280, i(56))
	l = a
	f = h
g:
	g = l0 + f
	base.MemoryCopy(m, g+168, g, i(164))
	if f != 0 {
		goto h
	}
	d = l0
b:
	base.MemoryCopy(m, d, c+56, i(104))
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 108, 4))) = k
	*I(p.Add(b, v(u(d))+104)) = e
	base.MemoryCopy(m, d+112, c, i(52))
c:
	h = h + 168
	a = j
	goto d
a:
	m.G0 = c + 160
	return
e:
	if e != n {
		goto c
	}
	o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 276, 4)))
	w = *I(p.Add(b, v(u(a))+108))
	if w <= o {
		goto c
	}
	k = o
	goto f
h:
	q = *I(p.Add(b, base.MemoryEA(m, v(u(g+-64)), 0, 4)))
	if e < q {
		goto i
	}
	if e != q {
		d = g
		goto b
	}
	x = *I(p.Add(b, base.MemoryEA(m, v(u(l0+f+-60)), 0, 4)))
	if !(k < x) {
		d = l
		goto b
	}
i:
	r = -168
	l = l + r
	f = f + r
	goto g
}
func Fn38487(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var s, c, h, a, j, e, n, t, o, w, k, l, f, g, q, x i
	var r, d i
	s = m.G0
	c = s - 160
	m.G0 = c
	if l0 == l1 {
		goto a
	}
	h = 0
	a = l0
d:
	j = a + 168
	if j == l1 {
		goto a
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 272, 4)))
	n = *I(p.Add(b, v(u(a))+104))
	if n <= e {
		goto e
	}
	t = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 276, 4)))
	k = t
f:
	base.MemoryCopy(m, c+56, j, i(104))
	base.MemoryCopy(m, c, a+280, i(56))
	l = a
	f = h
g:
	g = l0 + f
	base.MemoryCopy(m, g+168, g, i(164))
	if f != 0 {
		goto h
	}
	d = l0
b:
	base.MemoryCopy(m, d, c+56, i(104))
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 108, 4))) = k
	*I(p.Add(b, v(u(d))+104)) = e
	base.MemoryCopy(m, d+112, c, i(52))
c:
	h = h + 168
	a = j
	goto d
a:
	m.G0 = c + 160
	return
e:
	if e != n {
		goto c
	}
	o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 276, 4)))
	w = *I(p.Add(b, v(u(a))+108))
	if w <= o {
		goto c
	}
	k = o
	goto f
h:
	q = *I(p.Add(b, base.MemoryEA(m, v(u(g+-64)), 0, 4)))
	if e < q {
		goto i
	}
	if e != q {
		d = g
		goto b
	}
	x = *I(p.Add(b, base.MemoryEA(m, v(u(l0+f+-60)), 0, 4)))
	if !(k < x) {
		d = l
		goto b
	}
i:
	r = -168
	l = l + r
	f = f + r
	goto g
}
func Fn38765(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var s, c, h, a, j, e, n, t, o, w, k, l, f, g, q, x i
	var r, d i
	s = m.G0
	c = s - 160
	m.G0 = c
	if l0 == l1 {
		goto a
	}
	h = 0
	a = l0
d:
	j = a + 168
	if j == l1 {
		goto a
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 272, 4)))
	n = *I(p.Add(b, v(u(a))+104))
	if n <= e {
		goto e
	}
	t = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 276, 4)))
	k = t
f:
	base.MemoryCopy(m, c+56, j, i(104))
	base.MemoryCopy(m, c, a+280, i(56))
	l = a
	f = h
g:
	g = l0 + f
	base.MemoryCopy(m, g+168, g, i(164))
	if f != 0 {
		goto h
	}
	d = l0
b:
	base.MemoryCopy(m, d, c+56, i(104))
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 108, 4))) = k
	*I(p.Add(b, v(u(d))+104)) = e
	base.MemoryCopy(m, d+112, c, i(52))
c:
	h = h + 168
	a = j
	goto d
a:
	m.G0 = c + 160
	return
e:
	if e != n {
		goto c
	}
	o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 276, 4)))
	w = *I(p.Add(b, v(u(a))+108))
	if w <= o {
		goto c
	}
	k = o
	goto f
h:
	q = *I(p.Add(b, base.MemoryEA(m, v(u(g+-64)), 0, 4)))
	if e < q {
		goto i
	}
	if e != q {
		d = g
		goto b
	}
	x = *I(p.Add(b, base.MemoryEA(m, v(u(l0+f+-60)), 0, 4)))
	if !(k < x) {
		d = l
		goto b
	}
i:
	r = -168
	l = l + r
	f = f + r
	goto g
}
func Fn38823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, c, C, k, e, D, E, F, T, U, V, l, n, o, G, H i
	var W, X, Y, q, f, r, J, K, Z, aa, ab, s, h, d, g, L i
	var N, t, w, O, P, ac, ad, ae, x, y, z, Q, R, af, ag, ah i
	var A, j i
	S = m.G0
	c = S - 320
	m.G0 = c
	base.MemoryCopy(m, c, l1, i(160))
	C = 0
g:
	k = C + 160
	e = k + l1
	D = 36
	E = e + D
	F = c + D
	T = Fn29683(m, E, F)
	a = m.M
	if T == 0 {
		goto h
	}
	l = 1
a:
	if l != 0 {
		C = k
		goto g
	}
	if k == 160 {
		goto i
	}
	n = l2
j:
	o = n + -160
	G = n + -124
	H = c + 36
	W = Fn29683(m, G, H)
	a = m.M
	if W == 0 {
		goto k
	}
	q = 1
b:
	if q == 0 {
		n = o
		goto j
	}
	h = o
c:
	d = e
	g = h
l:
	if u(g) <= u(d) {
		goto m
	}
	L = 160
	base.MemoryCopy(m, c+L, d, L)
	base.MemoryCopy(m, d, g, i(160))
	N = 160
	base.MemoryCopy(m, g, c+N, N)
	t = d
n:
	w = t + 160
	O = t + 196
	P = c + 36
	ac = Fn29683(m, O, P)
	a = m.M
	if ac == 0 {
		goto o
	}
	x = 1
d:
	if x != 0 {
		t = w
		goto n
	}
	y = g
p:
	z = y + -160
	Q = y + -124
	R = c + 36
	af = Fn29683(m, Q, R)
	a = m.M
	if af == 0 {
		goto q
	}
	A = 1
e:
	if A == 0 {
		y = z
		goto p
	}
	d = w
	g = z
	goto l
h:
	U = Fn29684(m, E, F)
	a = m.M
	if U == 0 {
		l = 0
		goto a
	}
	V = Fn38825(m, e, c)
	a = m.M
	l = V
	goto a
i:
	f = l2
r:
	if u(f) <= u(e) {
		h = f
		goto c
	}
	r = f + -160
	J = f + -124
	K = c + 36
	Z = Fn29683(m, J, K)
	a = m.M
	if Z == 0 {
		goto s
	}
	s = 1
f:
	if s == 0 {
		f = r
		goto r
	}
	h = r
	goto c
k:
	X = Fn29684(m, G, H)
	a = m.M
	if X == 0 {
		q = 0
		goto b
	}
	Y = Fn38825(m, o, c)
	a = m.M
	q = Y
	goto b
s:
	aa = Fn29684(m, J, K)
	a = m.M
	if aa == 0 {
		s = 0
		goto f
	}
	ab = Fn38825(m, r, c)
	a = m.M
	s = ab
	goto f
m:
	j = d + -160
	if l1 == j {
		goto t
	}
	base.MemoryCopy(m, l1, j, i(160))
t:
	base.MemoryCopy(m, j, c, i(160))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(h) <= u(e)))
	*I(p.Add(a, u(l0))) = j
	m.G0 = c + 320
	return
o:
	ad = Fn29684(m, O, P)
	a = m.M
	if ad == 0 {
		x = 0
		goto d
	}
	ae = Fn38825(m, w, c)
	a = m.M
	x = ae
	goto d
q:
	ag = Fn29684(m, Q, R)
	a = m.M
	if ag == 0 {
		A = 0
		goto e
	}
	ah = Fn38825(m, z, c)
	a = m.M
	A = ah
	goto e
}
func Fn39008(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var s, c, h, a, j, e, n, t, o, w, k, l, f, g, q, x i
	var r, d i
	s = m.G0
	c = s - 160
	m.G0 = c
	if l0 == l1 {
		goto a
	}
	h = 0
	a = l0
d:
	j = a + 168
	if j == l1 {
		goto a
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 272, 4)))
	n = *I(p.Add(b, v(u(a))+104))
	if n <= e {
		goto e
	}
	t = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 276, 4)))
	k = t
f:
	base.MemoryCopy(m, c+56, j, i(104))
	base.MemoryCopy(m, c, a+280, i(56))
	l = a
	f = h
g:
	g = l0 + f
	base.MemoryCopy(m, g+168, g, i(164))
	if f != 0 {
		goto h
	}
	d = l0
b:
	base.MemoryCopy(m, d, c+56, i(104))
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 108, 4))) = k
	*I(p.Add(b, v(u(d))+104)) = e
	base.MemoryCopy(m, d+112, c, i(52))
c:
	h = h + 168
	a = j
	goto d
a:
	m.G0 = c + 160
	return
e:
	if e != n {
		goto c
	}
	o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 276, 4)))
	w = *I(p.Add(b, v(u(a))+108))
	if w <= o {
		goto c
	}
	k = o
	goto f
h:
	q = *I(p.Add(b, base.MemoryEA(m, v(u(g+-64)), 0, 4)))
	if e < q {
		goto i
	}
	if e != q {
		d = g
		goto b
	}
	x = *I(p.Add(b, base.MemoryEA(m, v(u(l0+f+-60)), 0, 4)))
	if !(k < x) {
		d = l
		goto b
	}
i:
	r = -168
	l = l + r
	f = f + r
	goto g
}
func Fn39073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, c, C, k, e, D, E, F, T, U, V, l, n, o, G, H i
	var W, X, Y, q, f, r, J, K, Z, aa, ab, s, h, d, g, L i
	var N, t, w, O, P, ac, ad, ae, x, y, z, Q, R, af, ag, ah i
	var A, j i
	S = m.G0
	c = S - 320
	m.G0 = c
	base.MemoryCopy(m, c, l1, i(160))
	C = 0
g:
	k = C + 160
	e = k + l1
	D = 36
	E = e + D
	F = c + D
	T = Fn29683(m, E, F)
	a = m.M
	if T == 0 {
		goto h
	}
	l = 1
a:
	if l != 0 {
		C = k
		goto g
	}
	if k == 160 {
		goto i
	}
	n = l2
j:
	o = n + -160
	G = n + -124
	H = c + 36
	W = Fn29683(m, G, H)
	a = m.M
	if W == 0 {
		goto k
	}
	q = 1
b:
	if q == 0 {
		n = o
		goto j
	}
	h = o
c:
	d = e
	g = h
l:
	if u(g) <= u(d) {
		goto m
	}
	L = 160
	base.MemoryCopy(m, c+L, d, L)
	base.MemoryCopy(m, d, g, i(160))
	N = 160
	base.MemoryCopy(m, g, c+N, N)
	t = d
n:
	w = t + 160
	O = t + 196
	P = c + 36
	ac = Fn29683(m, O, P)
	a = m.M
	if ac == 0 {
		goto o
	}
	x = 1
d:
	if x != 0 {
		t = w
		goto n
	}
	y = g
p:
	z = y + -160
	Q = y + -124
	R = c + 36
	af = Fn29683(m, Q, R)
	a = m.M
	if af == 0 {
		goto q
	}
	A = 1
e:
	if A == 0 {
		y = z
		goto p
	}
	d = w
	g = z
	goto l
h:
	U = Fn29684(m, E, F)
	a = m.M
	if U == 0 {
		l = 0
		goto a
	}
	V = Fn39075(m, e, c)
	a = m.M
	l = V
	goto a
i:
	f = l2
r:
	if u(f) <= u(e) {
		h = f
		goto c
	}
	r = f + -160
	J = f + -124
	K = c + 36
	Z = Fn29683(m, J, K)
	a = m.M
	if Z == 0 {
		goto s
	}
	s = 1
f:
	if s == 0 {
		f = r
		goto r
	}
	h = r
	goto c
k:
	X = Fn29684(m, G, H)
	a = m.M
	if X == 0 {
		q = 0
		goto b
	}
	Y = Fn39075(m, o, c)
	a = m.M
	q = Y
	goto b
s:
	aa = Fn29684(m, J, K)
	a = m.M
	if aa == 0 {
		s = 0
		goto f
	}
	ab = Fn39075(m, r, c)
	a = m.M
	s = ab
	goto f
m:
	j = d + -160
	if l1 == j {
		goto t
	}
	base.MemoryCopy(m, l1, j, i(160))
t:
	base.MemoryCopy(m, j, c, i(160))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(h) <= u(e)))
	*I(p.Add(a, u(l0))) = j
	m.G0 = c + 320
	return
o:
	ad = Fn29684(m, O, P)
	a = m.M
	if ad == 0 {
		x = 0
		goto d
	}
	ae = Fn39075(m, w, c)
	a = m.M
	x = ae
	goto d
q:
	ag = Fn29684(m, Q, R)
	a = m.M
	if ag == 0 {
		A = 0
		goto e
	}
	ah = Fn39075(m, z, c)
	a = m.M
	A = ah
	goto e
}
func Fn39706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, c, C, k, e, D, E, F, T, U, V, l, n, o, G, H i
	var W, X, Y, q, f, r, J, K, Z, aa, ab, s, h, d, g, L i
	var N, t, w, O, P, ac, ad, ae, x, y, z, Q, R, af, ag, ah i
	var A, j i
	S = m.G0
	c = S - 320
	m.G0 = c
	base.MemoryCopy(m, c, l1, i(160))
	C = 0
g:
	k = C + 160
	e = k + l1
	D = 36
	E = e + D
	F = c + D
	T = Fn29683(m, E, F)
	a = m.M
	if T == 0 {
		goto h
	}
	l = 1
a:
	if l != 0 {
		C = k
		goto g
	}
	if k == 160 {
		goto i
	}
	n = l2
j:
	o = n + -160
	G = n + -124
	H = c + 36
	W = Fn29683(m, G, H)
	a = m.M
	if W == 0 {
		goto k
	}
	q = 1
b:
	if q == 0 {
		n = o
		goto j
	}
	h = o
c:
	d = e
	g = h
l:
	if u(g) <= u(d) {
		goto m
	}
	L = 160
	base.MemoryCopy(m, c+L, d, L)
	base.MemoryCopy(m, d, g, i(160))
	N = 160
	base.MemoryCopy(m, g, c+N, N)
	t = d
n:
	w = t + 160
	O = t + 196
	P = c + 36
	ac = Fn29683(m, O, P)
	a = m.M
	if ac == 0 {
		goto o
	}
	x = 1
d:
	if x != 0 {
		t = w
		goto n
	}
	y = g
p:
	z = y + -160
	Q = y + -124
	R = c + 36
	af = Fn29683(m, Q, R)
	a = m.M
	if af == 0 {
		goto q
	}
	A = 1
e:
	if A == 0 {
		y = z
		goto p
	}
	d = w
	g = z
	goto l
h:
	U = Fn29684(m, E, F)
	a = m.M
	if U == 0 {
		l = 0
		goto a
	}
	V = Fn39708(m, e, c)
	a = m.M
	l = V
	goto a
i:
	f = l2
r:
	if u(f) <= u(e) {
		h = f
		goto c
	}
	r = f + -160
	J = f + -124
	K = c + 36
	Z = Fn29683(m, J, K)
	a = m.M
	if Z == 0 {
		goto s
	}
	s = 1
f:
	if s == 0 {
		f = r
		goto r
	}
	h = r
	goto c
k:
	X = Fn29684(m, G, H)
	a = m.M
	if X == 0 {
		q = 0
		goto b
	}
	Y = Fn39708(m, o, c)
	a = m.M
	q = Y
	goto b
s:
	aa = Fn29684(m, J, K)
	a = m.M
	if aa == 0 {
		s = 0
		goto f
	}
	ab = Fn39708(m, r, c)
	a = m.M
	s = ab
	goto f
m:
	j = d + -160
	if l1 == j {
		goto t
	}
	base.MemoryCopy(m, l1, j, i(160))
t:
	base.MemoryCopy(m, j, c, i(160))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(h) <= u(e)))
	*I(p.Add(a, u(l0))) = j
	m.G0 = c + 320
	return
o:
	ad = Fn29684(m, O, P)
	a = m.M
	if ad == 0 {
		x = 0
		goto d
	}
	ae = Fn39708(m, w, c)
	a = m.M
	x = ae
	goto d
q:
	ag = Fn29684(m, Q, R)
	a = m.M
	if ag == 0 {
		A = 0
		goto e
	}
	ah = Fn39708(m, z, c)
	a = m.M
	A = ah
	goto e
}
func Fn39725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, c, C, k, e, D, E, F, T, U, V, l, n, o, G, H i
	var W, X, Y, q, f, r, J, K, Z, aa, ab, s, h, d, g, L i
	var N, t, w, O, P, ac, ad, ae, x, y, z, Q, R, af, ag, ah i
	var A, j i
	S = m.G0
	c = S - 320
	m.G0 = c
	base.MemoryCopy(m, c, l1, i(160))
	C = 0
g:
	k = C + 160
	e = k + l1
	D = 100
	E = e + D
	F = c + D
	T = Fn29683(m, E, F)
	a = m.M
	if T == 0 {
		goto h
	}
	l = 1
a:
	if l != 0 {
		C = k
		goto g
	}
	if k == 160 {
		goto i
	}
	n = l2
j:
	o = n + -160
	G = n + -60
	H = c + 100
	W = Fn29683(m, G, H)
	a = m.M
	if W == 0 {
		goto k
	}
	q = 1
b:
	if q == 0 {
		n = o
		goto j
	}
	h = o
c:
	d = e
	g = h
l:
	if u(g) <= u(d) {
		goto m
	}
	L = 160
	base.MemoryCopy(m, c+L, d, L)
	base.MemoryCopy(m, d, g, i(160))
	N = 160
	base.MemoryCopy(m, g, c+N, N)
	t = d
n:
	w = t + 160
	O = t + 260
	P = c + 100
	ac = Fn29683(m, O, P)
	a = m.M
	if ac == 0 {
		goto o
	}
	x = 1
d:
	if x != 0 {
		t = w
		goto n
	}
	y = g
p:
	z = y + -160
	Q = y + -60
	R = c + 100
	af = Fn29683(m, Q, R)
	a = m.M
	if af == 0 {
		goto q
	}
	A = 1
e:
	if A == 0 {
		y = z
		goto p
	}
	d = w
	g = z
	goto l
h:
	U = Fn29684(m, E, F)
	a = m.M
	if U == 0 {
		l = 0
		goto a
	}
	V = Fn39727(m, e, c)
	a = m.M
	l = V
	goto a
i:
	f = l2
r:
	if u(f) <= u(e) {
		h = f
		goto c
	}
	r = f + -160
	J = f + -60
	K = c + 100
	Z = Fn29683(m, J, K)
	a = m.M
	if Z == 0 {
		goto s
	}
	s = 1
f:
	if s == 0 {
		f = r
		goto r
	}
	h = r
	goto c
k:
	X = Fn29684(m, G, H)
	a = m.M
	if X == 0 {
		q = 0
		goto b
	}
	Y = Fn39727(m, o, c)
	a = m.M
	q = Y
	goto b
s:
	aa = Fn29684(m, J, K)
	a = m.M
	if aa == 0 {
		s = 0
		goto f
	}
	ab = Fn39727(m, r, c)
	a = m.M
	s = ab
	goto f
m:
	j = d + -160
	if l1 == j {
		goto t
	}
	base.MemoryCopy(m, l1, j, i(160))
t:
	base.MemoryCopy(m, j, c, i(160))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(h) <= u(e)))
	*I(p.Add(a, u(l0))) = j
	m.G0 = c + 320
	return
o:
	ad = Fn29684(m, O, P)
	a = m.M
	if ad == 0 {
		x = 0
		goto d
	}
	ae = Fn39727(m, w, c)
	a = m.M
	x = ae
	goto d
q:
	ag = Fn29684(m, Q, R)
	a = m.M
	if ag == 0 {
		A = 0
		goto e
	}
	ah = Fn39727(m, z, c)
	a = m.M
	A = ah
	goto e
}
func Fn39766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, C, b, E, y, z, q, F, G, H, K, A, L, N, O, P i
	var Q, g, r, R, S, h, s, T, U, V, W, X, Y, Z i
	var B, t, w, c, aa, k, l, ab, ac, ad, ae, e, af, ag, n, o d
	var ah, ai, aj, ak, f, al d
	var am, an, ao j
	_, _, _, _, _ = G, L, O, U, X
	x = 0
	C = m.G0
	b = C - 48
	m.G0 = b
	Fn39791(m, l1, x)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 0
	*J(p.Add(a, v(u(b))+12)) = 0
	B = d(0)
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	if base.F64_lt(t, B) != 0 {
		goto e
	}
	w = t
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	z = y
	q = x
	c = B
g:
	if u(q) < u(z) {
		goto h
	}
	F = *I(p.Add(a, v(u(b))+12))
	G = Fn32201(m, b+12, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	Fn39895(m, l1, 4, b+12, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+-16)), 0, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+-8)), 0, 8))) = an
	L = Fn39794(m, l1, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	O = Fn29799(m, b+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	m.G0 = b + 48
	return
d:
	return
e:
	w = base.F64_abs(t)
	goto f
i:
	Z = *I(p.Add(a, u(l3)))
	z = Z
	q = q + 1
	c = base.F64_sub(c, base.F64_div(d(6.283185307179586), base.F64_convert_i32_u(y)))
	goto g
c:
	W = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = Fn29799(m, b+12)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto d
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 10841320
	Q = m.G0
	g = Q - 16
	m.G0 = g
	r = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(r) {
		goto j
	}
	if u(r) < 1044816030 {
		e = d(1)
		goto a
	}
	aa = Fn11982(m, c, d(0))
	a = m.M
	e = aa
a:
	m.G0 = g + 16
	af = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = base.F64_add(base.F64_mul(w, e), af)
	S = m.G0
	h = S - 16
	m.G0 = h
	s = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(s) {
		goto k
	}
	if u(s) < 1045430272 {
		f = c
		goto b
	}
	ag = Fn11985(m, c, d(0), 0)
	a = m.M
	f = ag
b:
	m.G0 = h + 16
	al = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = base.F64_add(base.F64_mul(w, f), al)
	U = Fn32201(m, b+12, b+24)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	goto i
j:
	if !(u(r) < 2146435072) {
		e = base.F64_sub(c, c)
		goto a
	}
	R = Fn11984(m, c, g)
	a = m.M
	k = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	l = *D(p.Add(a, u(g)))
	switch R & 3 {
	default:
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	}
	ab = Fn11982(m, l, k)
	a = m.M
	e = ab
	goto a
n:
	ae = Fn11985(m, l, k, 1)
	a = m.M
	e = ae
	goto a
m:
	ad = Fn11982(m, l, k)
	a = m.M
	e = base.F64_neg(ad)
	goto a
l:
	ac = Fn11985(m, l, k, 1)
	a = m.M
	e = base.F64_neg(ac)
	goto a
k:
	if !(u(s) < 2146435072) {
		f = base.F64_sub(c, c)
		goto b
	}
	T = Fn11984(m, c, h)
	a = m.M
	n = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	o = *D(p.Add(a, u(h)))
	switch T & 3 {
	default:
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	}
	ah = Fn11985(m, o, n, 1)
	a = m.M
	f = ah
	goto b
q:
	ak = Fn11982(m, o, n)
	a = m.M
	f = base.F64_neg(ak)
	goto b
p:
	aj = Fn11985(m, o, n, 1)
	a = m.M
	f = base.F64_neg(aj)
	goto b
o:
	ai = Fn11982(m, o, n)
	a = m.M
	f = ai
	goto b
}
func Fn39967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var U, g, V, h, W, X, k, l, n, Y, o, Z, aa, q, ab, ac i
	var ad, ae, d, r, b, af, s, ag, t, c, w, ah, x, ai, aj, y i
	var z, A, ak, B, al, am, C, an, ao, ap, aq, e, D, ar, as, E i
	var at, F, au, av, G, H, K, aw, L, ax, ay, N, az, aA, aB, aC i
	var f, O, P, aD, Q, aE, R, S, T i
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ j
	U = m.G0
	g = U - 80
	m.G0 = g
	Fn39970(m, l0, l1, l2)
	a = m.M
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	h = 4
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	X = Fn29684(m, V+h, W+h)
	a = m.M
	k = *I(p.Add(a, v(u(l2))+16))
	l = *I(p.Add(a, v(u(l3))+16))
	if X != 0 {
		o = 24
		Z = Fn29687(m, l+o, k+o)
		a = m.M
		if Z != 0 {
			ad = *I(p.Add(a, u(l3)))
			ae = *I(p.Add(a, u(l2)))
			d = base.B2i32(u(ad) < u(ae))
		} else {
			aa = *I(p.Add(a, v(u(l3))+16))
			q = 24
			ab = *I(p.Add(a, v(u(l2))+16))
			ac = Fn29606(m, aa+q, ab+q)
			a = m.M
			d = ac
		}
	} else {
		n = 4
		Y = Fn29683(m, l+n, k+n)
		a = m.M
		d = Y
	}
	if d == 0 {
	} else {
		aF = *J(p.Add(a, u(l2)))
		aG = *J(p.Add(a, u(l3)))
		*J(p.Add(a, u(l2))) = aG
		r = 16
		b = l2 + r
		af = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		s = l3 + r
		ag = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
		*I(p.Add(a, u(b))) = ag
		t = 8
		c = l2 + t
		aH = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		w = l3 + t
		aI = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
		*J(p.Add(a, u(c))) = aI
		*J(p.Add(a, u(l3))) = aF
		*I(p.Add(a, u(s))) = af
		*J(p.Add(a, u(w))) = aH
		ah = *I(p.Add(a, v(u(l2))+16))
		x = 4
		ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
		aj = Fn29684(m, ah+x, ai+x)
		a = m.M
		y = *I(p.Add(a, v(u(l1))+16))
		z = *I(p.Add(a, v(u(l2))+16))
		if aj != 0 {
			B = 24
			al = Fn29687(m, z+B, y+B)
			a = m.M
			if al != 0 {
				ap = *I(p.Add(a, u(l2)))
				aq = *I(p.Add(a, u(l1)))
				e = base.B2i32(u(ap) < u(aq))
			} else {
				am = *I(p.Add(a, v(u(l2))+16))
				C = 24
				an = *I(p.Add(a, v(u(l1))+16))
				ao = Fn29606(m, am+C, an+C)
				a = m.M
				e = ao
			}
		} else {
			A = 4
			ak = Fn29683(m, z+A, y+A)
			a = m.M
			e = ak
		}
		if e == 0 {
		} else {
			aJ = *J(p.Add(a, u(l1)))
			aK = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l1))) = aK
			D = l1 + 16
			ar = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
			as = *I(p.Add(a, u(b)))
			*I(p.Add(a, u(D))) = as
			E = l1 + 8
			aL = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
			aM = *J(p.Add(a, u(c)))
			*J(p.Add(a, u(E))) = aM
			*J(p.Add(a, u(l2))) = aJ
			*I(p.Add(a, u(b))) = ar
			*J(p.Add(a, u(c))) = aL
			at = *I(p.Add(a, v(u(l1))+16))
			F = 4
			au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
			av = Fn29684(m, at+F, au+F)
			a = m.M
			G = *I(p.Add(a, v(u(l0))+16))
			H = *I(p.Add(a, v(u(l1))+16))
			if av != 0 {
				L = 24
				ax = Fn29687(m, H+L, G+L)
				a = m.M
				if ax != 0 {
					aB = *I(p.Add(a, u(l1)))
					aC = *I(p.Add(a, u(l0)))
					f = base.B2i32(u(aB) < u(aC))
				} else {
					ay = *I(p.Add(a, v(u(l1))+16))
					N = 24
					az = *I(p.Add(a, v(u(l0))+16))
					aA = Fn29606(m, ay+N, az+N)
					a = m.M
					f = aA
				}
			} else {
				K = 4
				aw = Fn29683(m, H+K, G+K)
				a = m.M
				f = aw
			}
			if f == 0 {
			} else {
				aN = *J(p.Add(a, u(l0)))
				aO = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = aO
				O = 16
				P = l0 + O
				aD = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
				Q = l1 + O
				aE = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
				*I(p.Add(a, u(P))) = aE
				R = 8
				S = l0 + R
				aP = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
				T = l1 + R
				aQ = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
				*J(p.Add(a, u(S))) = aQ
				*J(p.Add(a, u(l1))) = aN
				*I(p.Add(a, u(Q))) = aD
				*J(p.Add(a, u(T))) = aP
			}
		}
	}
	m.G0 = g + 80
	return
}
func Fn40222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var U, g, V, h, W, X, k, l, n, Y, o, Z, aa, q, ab, ac i
	var ad, ae, d, r, b, af, s, ag, t, c, w, ah, x, ai, aj, y i
	var z, A, ak, B, al, am, C, an, ao, ap, aq, e, D, ar, as, E i
	var at, F, au, av, G, H, K, aw, L, ax, ay, N, az, aA, aB, aC i
	var f, O, P, aD, Q, aE, R, S, T i
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ j
	U = m.G0
	g = U - 80
	m.G0 = g
	Fn40225(m, l0, l1, l2)
	a = m.M
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	h = 4
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	X = Fn29684(m, V+h, W+h)
	a = m.M
	k = *I(p.Add(a, v(u(l2))+16))
	l = *I(p.Add(a, v(u(l3))+16))
	if X != 0 {
		o = 24
		Z = Fn29687(m, l+o, k+o)
		a = m.M
		if Z != 0 {
			ad = *I(p.Add(a, u(l3)))
			ae = *I(p.Add(a, u(l2)))
			d = base.B2i32(u(ad) < u(ae))
		} else {
			aa = *I(p.Add(a, v(u(l3))+16))
			q = 24
			ab = *I(p.Add(a, v(u(l2))+16))
			ac = Fn29606(m, aa+q, ab+q)
			a = m.M
			d = ac
		}
	} else {
		n = 4
		Y = Fn29683(m, l+n, k+n)
		a = m.M
		d = Y
	}
	if d == 0 {
	} else {
		aF = *J(p.Add(a, u(l2)))
		aG = *J(p.Add(a, u(l3)))
		*J(p.Add(a, u(l2))) = aG
		r = 16
		b = l2 + r
		af = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		s = l3 + r
		ag = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
		*I(p.Add(a, u(b))) = ag
		t = 8
		c = l2 + t
		aH = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		w = l3 + t
		aI = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
		*J(p.Add(a, u(c))) = aI
		*J(p.Add(a, u(l3))) = aF
		*I(p.Add(a, u(s))) = af
		*J(p.Add(a, u(w))) = aH
		ah = *I(p.Add(a, v(u(l2))+16))
		x = 4
		ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
		aj = Fn29684(m, ah+x, ai+x)
		a = m.M
		y = *I(p.Add(a, v(u(l1))+16))
		z = *I(p.Add(a, v(u(l2))+16))
		if aj != 0 {
			B = 24
			al = Fn29687(m, z+B, y+B)
			a = m.M
			if al != 0 {
				ap = *I(p.Add(a, u(l2)))
				aq = *I(p.Add(a, u(l1)))
				e = base.B2i32(u(ap) < u(aq))
			} else {
				am = *I(p.Add(a, v(u(l2))+16))
				C = 24
				an = *I(p.Add(a, v(u(l1))+16))
				ao = Fn29606(m, am+C, an+C)
				a = m.M
				e = ao
			}
		} else {
			A = 4
			ak = Fn29683(m, z+A, y+A)
			a = m.M
			e = ak
		}
		if e == 0 {
		} else {
			aJ = *J(p.Add(a, u(l1)))
			aK = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l1))) = aK
			D = l1 + 16
			ar = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
			as = *I(p.Add(a, u(b)))
			*I(p.Add(a, u(D))) = as
			E = l1 + 8
			aL = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
			aM = *J(p.Add(a, u(c)))
			*J(p.Add(a, u(E))) = aM
			*J(p.Add(a, u(l2))) = aJ
			*I(p.Add(a, u(b))) = ar
			*J(p.Add(a, u(c))) = aL
			at = *I(p.Add(a, v(u(l1))+16))
			F = 4
			au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
			av = Fn29684(m, at+F, au+F)
			a = m.M
			G = *I(p.Add(a, v(u(l0))+16))
			H = *I(p.Add(a, v(u(l1))+16))
			if av != 0 {
				L = 24
				ax = Fn29687(m, H+L, G+L)
				a = m.M
				if ax != 0 {
					aB = *I(p.Add(a, u(l1)))
					aC = *I(p.Add(a, u(l0)))
					f = base.B2i32(u(aB) < u(aC))
				} else {
					ay = *I(p.Add(a, v(u(l1))+16))
					N = 24
					az = *I(p.Add(a, v(u(l0))+16))
					aA = Fn29606(m, ay+N, az+N)
					a = m.M
					f = aA
				}
			} else {
				K = 4
				aw = Fn29683(m, H+K, G+K)
				a = m.M
				f = aw
			}
			if f == 0 {
			} else {
				aN = *J(p.Add(a, u(l0)))
				aO = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = aO
				O = 16
				P = l0 + O
				aD = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
				Q = l1 + O
				aE = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
				*I(p.Add(a, u(P))) = aE
				R = 8
				S = l0 + R
				aP = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
				T = l1 + R
				aQ = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
				*J(p.Add(a, u(S))) = aQ
				*J(p.Add(a, u(l1))) = aN
				*I(p.Add(a, u(Q))) = aD
				*J(p.Add(a, u(T))) = aP
			}
		}
	}
	m.G0 = g + 80
	return
}
func Fn40437(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var z, A, B, C, D, E, c, k, F, G, H, J, K, L, e, N i
	var O, P, Q, R, S, T, U, V, f, W, X, Y, Z, aa i
	var b, g, l, n, o, q, r, h, s, t, w, x, y, j d
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 7 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	E = *I(p.Add(a, v(u(l1))+4))
	c = E
	b = math.Float64frombits(v(0x7ff0000000000000))
e:
	if c == D {
		j = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 7 {
		goto f
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	L = *I(p.Add(a, v(u(l2))+4))
	g = b
	e = L
g:
	if e == K {
		r = g
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = Fn40437(m, l0, k, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if base.F64_lt(l, g) != 0 {
		goto h
	}
	n = g
i:
	g = n
	e = e + 4
	goto g
b:
	return j
d:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	S = m.T0[R].(func(*base.Module, i) i)(m, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 7 {
		goto j
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	V = *I(p.Add(a, v(u(l2))+4))
	h = math.Float64frombits(v(0x7ff0000000000000))
	f = V
k:
	if f == U {
		j = h
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = Fn40437(m, l0, l1, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if base.F64_lt(s, h) != 0 {
		goto l
	}
	t = h
m:
	h = t
	f = f + 4
	goto k
a:
	return d(0)
c:
	c = c + 4
	b = r
	goto e
f:
	o = Fn40437(m, l0, k, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if base.F64_lt(o, b) != 0 {
		goto n
	}
	q = b
o:
	r = q
	goto c
h:
	n = l
	goto i
n:
	q = o
	goto o
j:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	w = m.T0[Z].(func(*base.Module, i, i, i) d)(m, l0, l1, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	x = math.Float64frombits(v(0x7ff0000000000000))
	if base.F64_lt(w, x) != 0 {
		goto p
	}
	y = x
q:
	j = y
	goto b
l:
	t = s
	goto m
p:
	y = w
	goto q
}
func Fn40476(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var z, A, B, C, D, E, c, k, F, G, H, J, K, L, e, N i
	var O, P, Q, R, S, T, U, V, f, W, X, Y, Z, aa i
	var b, g, l, n, o, q, r, h, s, t, w, x, y, j d
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 7 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	E = *I(p.Add(a, v(u(l1))+4))
	c = E
	b = math.Float64frombits(v(0x7ff0000000000000))
e:
	if c == D {
		j = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 7 {
		goto f
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	L = *I(p.Add(a, v(u(l2))+4))
	g = b
	e = L
g:
	if e == K {
		r = g
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = Fn40476(m, l0, k, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if base.F64_lt(l, g) != 0 {
		goto h
	}
	n = g
i:
	g = n
	e = e + 4
	goto g
b:
	return j
d:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	S = m.T0[R].(func(*base.Module, i) i)(m, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 7 {
		goto j
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	V = *I(p.Add(a, v(u(l2))+4))
	h = math.Float64frombits(v(0x7ff0000000000000))
	f = V
k:
	if f == U {
		j = h
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = Fn40476(m, l0, l1, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if base.F64_lt(s, h) != 0 {
		goto l
	}
	t = h
m:
	h = t
	f = f + 4
	goto k
a:
	return d(0)
c:
	c = c + 4
	b = r
	goto e
f:
	o = Fn40476(m, l0, k, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if base.F64_lt(o, b) != 0 {
		goto n
	}
	q = b
o:
	r = q
	goto c
h:
	n = l
	goto i
n:
	q = o
	goto o
j:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	w = m.T0[Z].(func(*base.Module, i, i, i) d)(m, l0, l1, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	x = math.Float64frombits(v(0x7ff0000000000000))
	if base.F64_lt(w, x) != 0 {
		goto p
	}
	y = x
q:
	j = y
	goto b
l:
	t = s
	goto m
p:
	y = w
	goto q
}
func Fn40999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32, l6 int32) int32 {
	a := m.M
	var k, l, c, n, o, q, r, e, s, t, w, x, y, f, z, A i
	var C, E, F, G, H, J, K, L, N, O, g, P i
	var Q, R, S j
	var h d
	_ = K
	k = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))) = b(k)
	if l0 == 0 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 100, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	e = Fn9036(m, 20)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn41000(m, e, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	Fn9040(m, e, 10755152, 16196)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 16
	return g
a:
	J = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	if J == 0 {
		goto h
	}
	m.ExcPending = 1
	goto c
d:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = l4
	*I(p.Add(a, u(c))) = 10891008
	h = Fn40990(m, c, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = h
	if base.F64_ne(base.F64_abs(h), math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		g = 0
		goto e
	}
	f = Fn9036(m, 8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = Fn16610(m, f, 749339)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto i
	}
	Fn9040(m, A, 9707132, 3546)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
f:
	w = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9037(m, e)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		{
			m.ExcTag = u(w)
			m.ExcVals[0] = v(Q)
			m.ExcPending = 1
		}
		goto a
	}
b:
	return 0
i:
	E = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9037(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto a
h:
	m.G0 = c
	K = Fn9042(m, i(S))
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	Fn25233(m, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	Fn9043(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	g = 1
	goto e
}
func Fn41499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, b, y, z, A, c, d, e, B, C, f, g, h, k, D, E i
	var l, n, o, q, F, G, r, s, t, w i
	var H, I, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y j
	x = m.G0
	b = x - 80
	m.G0 = b
	Fn41498(m, l0, l1, l2, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn30381(m, l4, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	I = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	*J(p.Add(a, v(u(l3))+8)) = I
	c = 16
	d = l3 + c
	K = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	e = l4 + c
	L = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(d))) = L
	*J(p.Add(a, v(u(l4))+8)) = H
	*J(p.Add(a, u(e))) = K
	B = Fn30381(m, l3, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	f = l3 + 8
	O = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, v(u(l2))+8)) = O
	g = 16
	h = l2 + g
	P = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	k = l3 + g
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(h))) = Q
	*J(p.Add(a, u(f))) = N
	*J(p.Add(a, u(k))) = P
	D = Fn30381(m, l2, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	l = l2 + 8
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, v(u(l1))+8)) = S
	n = 16
	o = l1 + n
	T = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	q = l2 + n
	U = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(o))) = U
	*J(p.Add(a, u(l))) = R
	*J(p.Add(a, u(q))) = T
	F = Fn30381(m, l1, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	r = l1 + 8
	W = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = W
	s = 16
	t = l0 + s
	X = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	w = l1 + s
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, u(t))) = Y
	*J(p.Add(a, u(r))) = V
	*J(p.Add(a, u(w))) = X
b:
	m.G0 = b + 80
	return
a:
	return
}
func Fn41500(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var R, b, s, t, w, x, f, d, y, z, A, S, B, C, g, D i
	var T, U, E, h, k, c, l, n, o, F, G, H, q, e, K, L i
	var N, V, O, P, r, Q, W, X i
	var Y, Z, aa, ab, ac, ad j
	R = m.G0
	b = R - 32
	m.G0 = b
	s = base.I32_div_s(l2-l0, i(24))
	if l1 < 2 {
		goto b
	}
	t = i(u(l1+-2) >> 1)
	if t < s {
		goto b
	}
	w = 1
	x = s << (uint(w) % 32)
	f = x | w
	d = l0 + f*24
	y = x + 2
	if l1 <= y {
		g = d
		D = f
		goto c
	}
	z = d + 24
	A = Fn30381(m, d, z)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if A != 0 {
		goto d
	}
	B = d
e:
	if A != 0 {
		goto f
	}
	C = f
g:
	g = B
	D = C
c:
	T = Fn30381(m, g, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto b
	}
	E = 16
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l2+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = Y
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = Z
	k = l2
	l = g
	o = D
	h = k
	c = l
	n = o
h:
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = aa
	F = 16
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(c+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+F)), 0, 8))) = ab
	if t < n {
		goto i
	}
	G = 1
	H = n << (uint(G) % 32)
	q = H | G
	e = l0 + q*24
	K = H + 2
	if l1 <= K {
		r = e
		Q = q
		goto j
	}
	L = e + 24
	N = Fn30381(m, e, L)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if N != 0 {
		goto k
	}
	O = e
l:
	if N != 0 {
		goto m
	}
	P = q
n:
	r = O
	Q = P
j:
	W = Fn30381(m, r, b+8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		k = c
		l = r
		o = Q
		h = k
		c = l
		n = o
		goto h
	}
i:
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(b+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = ad
b:
	m.G0 = b + 32
	return
a:
	return
d:
	B = z
	goto e
f:
	C = y
	goto g
k:
	O = L
	goto l
m:
	P = K
	goto n
}
func Fn42227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, h, l, c, n, e, o, q, r, s, t, w, x, y, z i
	var f, A, B, C, E, F, G, H, K i
	var L, g d
	var N, O, P, Q j
	_, _, _ = E, F, H
	k = m.G0
	b = k - 32
	m.G0 = b
	h = Fn9012(m, 312)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	c = Fn41958(m, h, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10915840
	e = Fn9646(m, b+16, 298090)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	L = Fn41896(m, l1, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 8))) = L
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < x {
		goto e
	}
	y = *I(p.Add(a, u(e)))
	z = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, y, z&2147483647)
	a = m.M
e:
	g = *D(p.Add(a, v(u(c))+296))
	if base.F64_lt(g, d(0)) != 0 {
		goto f
	}
	if base.F64_gt(g, d(1)) == 0 {
		goto g
	}
f:
	f = Fn41819(m, b+16, -40)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 373662154876
	*I(p.Add(a, v(u(b))+4)) = 564298
	*I(p.Add(a, u(b))) = 243473
	Fn41820(m, f, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*J(p.Add(a, v(u(c))+32)) = 0
	*I(p.Add(a, u(c))) = 10915368
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 8))) = base.F64_sub(d(1), g)
	m.G0 = b + 32
	return c
b:
	K = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, h, 312)
	a = m.M
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
c:
	return 0
a:
	G = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10893948
	H = Fn41872(m, c+8)
	a = m.M
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto b
d:
	r = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < s {
		goto i
	}
	t = *I(p.Add(a, u(e)))
	w = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, t, w&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
h:
	C = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 10891920
	E = Fn8971(m, f+8)
	a = m.M
	F = Fn8959(m, f)
	a = m.M
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto a
}
func Fn42740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var q, b, g, f, r, s, t, w, x, y, l, h, c i
	var z, n, A, B, e, C, E, F, G, H, K, L, N, o, O d
	var P j
	_, _ = w, x
	q = m.G0
	b = q - 32
	m.G0 = b
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	n = base.F64_abs(z)
	g = base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_mul(n, d(11.459155902616464))))
	if -1 < g {
		goto b
	}
	f = Fn41819(m, b+16, -20)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 412316860571
	*I(p.Add(a, v(u(b))+4)) = 582309
	*I(p.Add(a, u(b))) = 244222
	Fn41820(m, f, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = Fn41949(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	l = 17
	if u(g) < u(l) {
		goto d
	}
	h = l
e:
	e = base.F64_mul(A, base.F64_add(base.F64_mul(base.F64_convert_i32_u(h), d(-0.08726646259971647)), n))
	c = h << 5
	C = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 10959800, 8)))
	E = *D(p.Add(a, v(u(c))+v(k[22])))
	F = *D(p.Add(a, v(u(c))+v(k[23])))
	G = *D(p.Add(a, v(u(c))+v(k[24])))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(B, base.F64_mul(base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, C), E)), F)), G), d(0.8487)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 10960408, 8)))
	K = *D(p.Add(a, v(u(c))+v(k[25])))
	L = *D(p.Add(a, v(u(c))+v(k[26])))
	N = *D(p.Add(a, v(u(c))+v(k[27])))
	o = base.F64_mul(base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, H), K)), L)), N), d(1.3523))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = o
	O = *D(p.Add(a, u(l3)))
	if base.F64_lt(O, d(0)) == 0 {
		goto f
	}
	*D(p.Add(a, u(l5))) = base.F64_neg(o)
f:
	m.G0 = b + 32
	return
a:
	return
c:
	t = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 10891920
	w = Fn8971(m, f+8)
	a = m.M
	x = Fn8959(m, f)
	a = m.M
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
d:
	h = g
	goto e
}
func Fn44199(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, r, s, d, e, f, t, b, j, g, k, w, x, y, l, c i
	var z, A, C, D, n, o, q, E i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = h
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h+-12)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 4))) = s
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	if d == 0 {
		goto c
	}
	if d == l0+236 {
		goto d
	}
	Fn9058(m, d)
	a = m.M
d:
	*I(p.Add(a, v(u(l0))+140)) = 0
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if f == 0 {
		b = e
		goto a
	}
	if f == e {
		b = e
		goto a
	}
	Fn9058(m, f)
	a = m.M
	*I(p.Add(a, v(u(l0))+220)) = 0
	t = *I(p.Add(a, v(u(l0))+156))
	b = t
a:
	if b == 0 {
		goto e
	}
	Fn9058(m, b)
	a = m.M
	*I(p.Add(a, v(u(l0))+156)) = 0
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 4)))
	if j == 0 {
		goto f
	}
	Fn9058(m, j)
	a = m.M
	*I(p.Add(a, v(u(l0))+328)) = 0
f:
	g = *I(p.Add(a, v(u(l0))+324))
	k = 0
	*I(p.Add(a, v(u(l0))+324)) = k
	if g == k {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	m.T0[x].(func(*base.Module, i))(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
g:
	l = l0 + 300
	c = *I(p.Add(a, v(u(l0))+304))
	if c == 0 {
		goto h
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn44195(m, l, z)
	a = m.M
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn44195(m, l, A)
	a = m.M
	Fn9018(m, c, 20)
	a = m.M
h:
	C = *I(p.Add(a, v(u(l0))+184))
	Fn44197(m, l0+172, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+172))
	o = 0
	*I(p.Add(a, v(u(l0))+172)) = o
	if n == o {
		goto i
	}
	Fn9058(m, n)
	a = m.M
i:
	*I(p.Add(a, u(l0))) = 11011844
	q = *I(p.Add(a, v(u(l0))+4))
	if q == 0 {
		goto j
	}
	E = i(*B(p.Add(a, v(u(l0))+8)))
	if E != 1 {
		goto k
	}
	Fn9058(m, q)
	a = m.M
k:
	*I(p.Add(a, v(u(l0))+4)) = 0
j:
	return l0
b:
	return 0
}
func Fn44798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, c, f, g, h, k, l, n, d, A, C, o, D, q, e, E i
	var F, r, G, H, K, L, N, O, s, P, Q, R, t, S, T, w i
	var U, x, y i
	var V j
	z = m.G0
	c = z - 32
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if f == g {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	l = 1
	n = l0 + k>>(uint(l)%32)
	d = f
c:
	A = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	o = 2
	D = *I(p.Add(a, base.MemoryEA(m, v(u(A+C<<(uint(o)%32)+i(u(d)>>6)&67108860)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(D+d&255<<(uint(o)%32))), 0, 4)))
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(e)
	*I(p.Add(a, v(u(c))+24)) = e
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	if k&l == e {
		r = h
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+h)), 0, 4)))
	r = F
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 144, 4)))
	K = m.T0[H].(func(*base.Module, i, i) i)(m, q, c+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9694(m, K)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = m.T0[r].(func(*base.Module, i, i) i)(m, n, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	T = i(*B(p.Add(a, v(u(c))+28)))
	if T != 1 {
		goto e
	}
	w = 0
	*I(p.Add(a, v(u(c))+24)) = w
	*B(p.Add(a, v(u(c))+28)) = b(w)
	U = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, U)
	a = m.M
e:
	if s != 0 {
		y = s
		goto f
	}
	x = d + 1
	if g != x {
		d = x
		goto c
	}
b:
	y = 0
f:
	m.G0 = c + 32
	return y
a:
	Q = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if R != 1 {
		goto g
	}
	t = 0
	*I(p.Add(a, v(u(c))+24)) = t
	*B(p.Add(a, v(u(c))+28)) = b(t)
	S = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, S)
	a = m.M
g:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	return 0
}
func Fn44921(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, y, c, z, k, e, l, A, f, C, D, n, o, q, E, F i
	var G, H, r, J, s, K, L, t, g, w, d, N, O, x, P, Q i
	var R, S, T, U i
	var V j
	_, _ = Q, T
	h = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	k = *I(p.Add(a, v(u(l1))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(h)
	if k < h {
		goto d
	}
	e = k
e:
	l = *I(p.Add(a, v(u(l1))+32))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if l == A {
		goto f
	}
	f = 1
g:
	if e < f {
		goto c
	}
	C = *I(p.Add(a, v(u(l1))+44))
	D = *I(p.Add(a, v(u(l1))+40))
	if D < 0 {
		goto h
	}
	n = l1 + 44
i:
	o = f << 2
	q = n + o + -4
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if E == 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(l0))+32))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+o+-4)), 0, 4)))
	r = Fn43565(m, F+20, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 36, 4)))
	if s == 0 {
		goto b
	}
	Fn44918(m, l0, s, q, c+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	f = f + 1
	goto g
d:
	e = z
	goto e
a:
	S = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = Fn43801(m, c+8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto j
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
j:
	return
c:
	Q = Fn43801(m, c+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.G0 = c + 16
	return
f:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	t = *I(p.Add(a, v(u(l0))+40))
	if t < 0 {
		goto k
	}
	g = t
l:
	if g < e {
		goto m
	}
	w = e
n:
	d = 1
o:
	if w < d {
		goto c
	}
	N = *I(p.Add(a, v(u(l1))+44))
	O = *I(p.Add(a, v(u(l1))+40))
	if O < 0 {
		goto p
	}
	x = l1 + 44
q:
	Fn44918(m, l0, d, x+d<<2+-4, c+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = d + 1
	goto o
h:
	n = C
	goto i
k:
	g = L
	goto l
m:
	w = g
	goto n
p:
	x = N
	goto q
}
func Fn45545(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, s, c, t, d, e, w, x, y, z, f, A, g, C, D i
	var E, F, h, G, H, K, L, N, k, l, n, o i
	var O, P, Q, R j
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < q {
	} else {
		r = *I(p.Add(a, u(l0)))
		s = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, r, s&2147483647)
		a = m.M
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l0))) = O
	c = 8
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = t
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))) = b(d)
	*B(p.Add(a, u(l1))) = b(d)
	e = 12
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < w {
	} else {
		x = *I(p.Add(a, v(u(l0))+12))
		y = *I(p.Add(a, v(u(l0))+20))
		Fn9018(m, x, y&2147483647)
		a = m.M
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8))) = P
	l = 20
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+l)), 0, 4))) = z
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))) = b(f)
	*B(p.Add(a, v(u(l1))+12)) = b(f)
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = A
	g = 28
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 39, 1))))
	if -1 < C {
	} else {
		D = *I(p.Add(a, v(u(l0))+28))
		E = *I(p.Add(a, v(u(l0))+36))
		Fn9018(m, D, E&2147483647)
		a = m.M
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8))) = Q
	n = 36
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+n)), 0, 4))) = F
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 39, 1))) = b(h)
	*B(p.Add(a, v(u(l1))+28)) = b(h)
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = G
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 55, 1))))
	if -1 < H {
	} else {
		K = *I(p.Add(a, v(u(l0))+44))
		L = *I(p.Add(a, v(u(l0))+52))
		Fn9018(m, K, L&2147483647)
		a = m.M
	}
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 8))) = R
	o = 52
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 4))) = N
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 55, 1))) = b(k)
	*B(p.Add(a, v(u(l1))+44)) = b(k)
	return
}
func Fn45744(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, d, b, s, f, t, w, g, x, y, z, A, C, D, e i
	var E, h, F, G, l, H, K, L, N, O, P, Q, R, S, T, V i
	var n, W, X, Y, Z, aa, ab, ac, ad, ae, o i
	var q j
	_, _, _, _, _, _, _ = w, P, Q, X, aa, ab, ad
	r = m.G0
	c = r - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1492, 4)))
	o = l0 + i(k[28])
	b = l0 + 14824
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if s&15 != 0 {
		goto f
	}
	f = 0
	t = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if t == f {
		goto g
	}
f:
	w = Fn9547(m, b, 0)
	a = m.M
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
	g = l0 + 14852
h:
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(6288), 4)))))
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16080, 4)))
	if y == 1 {
		goto i
	}
	z = *I(p.Add(a, v(u(l0))+v(k[29])))
	if z != 3 {
		goto a
	}
i:
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = q
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(14804), 4)))))
	if A == 0 {
		goto d
	}
	C = *I(p.Add(a, v(u(l0))+v(k[30])))
	D = *I(p.Add(a, v(u(l0))+v(k[31])))
	if D < 0 {
		goto j
	}
	e = l0 + 14256
k:
	if e == 0 {
		goto d
	}
	E = *I(p.Add(a, v(u(l0))+v(k[32])))
	h = 536
	base.MemoryCopy(m, l1, e+E*h, h)
l:
	F = *I(p.Add(a, v(u(l0))+v(k[29])))
	if F != 3 {
		goto m
	}
	G = Fn45700(m, l0, l1)
	a = m.M
	if G != 0 {
		l = 1
		goto n
	}
m:
	l = 0
n:
	if l != 0 {
		goto a
	}
	H = *I(p.Add(a, u(l1)))
	if H != 0 {
		goto b
	}
	K = *I(p.Add(a, v(u(l0))+v(k[33])))
	*I(p.Add(a, v(u(l0))+v(k[33]))) = K + 1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	m.T0[N].(func(*base.Module, i, i, i, i, i, i, i, i))(m, d, g, b, 14769124, c, 302380, 518300, 2373)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	P = Fn9520(m, g, b, 0)
	a = m.M
	Q = Fn9550(m, b)
	a = m.M
	R = *I(p.Add(a, u(d)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	m.T0[S].(func(*base.Module, i, i, i, i, i))(m, d, c, 302380, 518300, 2376)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	V = i(*B(p.Add(a, u(o))))
	if V&15 != 0 {
		goto o
	}
	n = 0
	W = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if W == n {
		goto p
	}
o:
	X = Fn9547(m, b, 0)
	a = m.M
p:
	Y = *I(p.Add(a, u(l1)))
	if Y != 0 {
		goto b
	}
	goto h
e:
	ab = Fn9550(m, b)
	a = m.M
	ac = *I(p.Add(a, v(u(l0))+1492))
	ad = Fn27269(m, ac, 78760, 302380, 518300, 2384)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	m.G0 = c + 16
	return l1
b:
	aa = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(14964), 4))), base.Ui32(i(1))))
	goto e
a:
	Z = *I(p.Add(a, u(l1)))
	if Z == 0 {
		goto e
	}
	goto b
d:
	*I(p.Add(a, u(l1))) = 0
	goto l
j:
	e = C
	goto k
c:
	return 0
}
func Fn47834(m *base.Module, l0 int32) int32 {
	var b, a, c, d, e, f, g, h, k, l, n, o, q, r, s, t i
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L i
	var M, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab i
	var ac, ad, ae, af, ag, ah, ai, aj, ak j
	_, _, _, _, _, _, _, _, _, _ = z, C, F, I, L, O, R, U, X, aa
	b = m.G0
	a = Fn47496(m, l0)
	c = m.ExcPending
	if c != 0 {
		goto i
	}
	d = Fn47534(m, a+240)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn47561(m, a+480)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = Fn47585(m, a+720)
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = Fn47612(m, a+960)
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	o = Fn47750(m, a+1200)
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	r = Fn47639(m, a+1440)
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	t = Fn47669(m, a+1680)
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	x = Fn47696(m, a+1920)
	y = m.ExcPending
	if y != 0 {
		goto h
	}
	z = Fn47721(m, a+2160)
	A = m.ExcPending
	if A != 0 {
		goto j
	}
	return a
a:
	Z = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aa = Fn47498(m, a)
	ab = m.ExcPending
	if ab != 0 {
		goto i
	}
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
i:
	return 0
b:
	W = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = Fn47536(m, d)
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto a
c:
	T = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	U = Fn47563(m, f)
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto b
d:
	Q = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = Fn47587(m, h)
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto c
e:
	N = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = Fn47614(m, l)
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto d
f:
	K = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = Fn47752(m, o)
	M = m.ExcPending
	if M != 0 {
		goto e
	}
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto e
g:
	H = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	I = Fn47641(m, r)
	J = m.ExcPending
	if J != 0 {
		goto f
	}
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto f
h:
	E = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = Fn47671(m, t)
	G = m.ExcPending
	if G != 0 {
		goto g
	}
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto g
j:
	B = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	C = Fn47698(m, x)
	D = m.ExcPending
	if D != 0 {
		goto h
	}
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto h
}
func Fn48772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, n, d, V, W, o, X, Y, Z, q, aa, ab, r, ac, ad, ae i
	var s, af, t, w, ag, ah, ai, x, aj, y, ak, al, am, z, A, an i
	var C, D, ao, ap, E, aq, F, b, ar, G, as, at, au, av, K, aw i
	var c, ax, L, ay, N, az, aA, f, O, e, aB, P, aC, g, k, aD i
	var aE, Q, aF, aG, aH, aI, aJ, aK, aL i
	var aM, aN, aO, aP, R, S, l j
	_, _ = V, ao
	T = m.G0
	n = 16
	d = T - n
	m.G0 = d
	V = Fn48773(m, l0+n, l2, 406314)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = 455618
	X = Fn17637(m, l2, o)
	a = m.M
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	Z = *I(p.Add(a, u(l2)))
	if X == Y+Z*48 {
		goto c
	}
	q = Fn25611(m, l2, o)
	a = m.M
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 22, 1))))
	if aa&64 == 0 {
		goto c
	}
	ab = *I(p.Add(a, u(q)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 4))) = ab
c:
	r = 469094
	ac = Fn17637(m, l2, r)
	a = m.M
	ad = *I(p.Add(a, v(u(l2))+16))
	ae = *I(p.Add(a, u(l2)))
	if ac != ad+ae*48 {
		goto d
	}
e:
	t = 48
	w = 472638
	ag = Fn17637(m, l2, w)
	a = m.M
	ah = *I(p.Add(a, v(u(l2))+16))
	ai = *I(p.Add(a, u(l2)))
	if ag != ah+ai*t {
		goto f
	}
g:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 0
	y = 296120
	ak = Fn17637(m, l2, y)
	a = m.M
	al = *I(p.Add(a, v(u(l2))+16))
	am = *I(p.Add(a, u(l2)))
	if ak != al+am*48 {
		goto h
	}
	D = 1
i:
	if D != 0 {
		goto j
	}
	aP = *J(p.Add(a, v(u(d))+8))
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = u(aP)
j:
	ao = Fn48776(m, l0+60, l2, 125390)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	E = 131001
	aq = m.G0
	F = 32
	b = aq - F
	m.G0 = b
	ar = Fn9478(m, E)
	a = m.M
	G = b + 24
	R = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = R
	*I(p.Add(a, u(G))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = R
	as = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 30, 2))) = h(as)
	*J(p.Add(a, v(u(b))+8)) = base.I64_extend_i32_u(ar)
	Fn17639(m, b+4, l2, b+8)
	a = m.M
	at = *I(p.Add(a, v(u(b))+4))
	m.G0 = b + F
	au = *I(p.Add(a, v(u(l2))+16))
	av = *I(p.Add(a, u(l2)))
	if at == au+av*48 {
		goto b
	}
	K = 131001
	aw = m.G0
	c = aw - 32
	m.G0 = c
	ax = Fn9478(m, K)
	a = m.M
	L = c + 16
	S = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = S
	*I(p.Add(a, u(L))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = S
	ay = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 2))) = h(ay)
	*J(p.Add(a, u(c))) = base.I64_extend_i32_u(ax)
	Fn17639(m, c+28, l2, c)
	a = m.M
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	az = *I(p.Add(a, v(u(l2))+16))
	aA = *I(p.Add(a, u(l2)))
	if N == az+aA*48 {
		goto k
	}
	e = N + 24
l:
	m.G0 = c + 32
	aB = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 2))))
	if aB != 4 {
		goto b
	}
	P = *I(p.Add(a, u(e)))
	if P == 0 {
		goto b
	}
	aC = *I(p.Add(a, v(u(e))+16))
	g = aC
	k = P*24 + -24
m:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 136, 4)))
	Q = m.T0[aE].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 340, 4)))
	aI = m.T0[aH].(func(*base.Module, i, i, i) i)(m, Q, l1, g)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto b
	}
	if k != 0 {
		g = g + 24
		k = k + -24
		goto m
	}
b:
	aK = Fn48777(m, l1, l0+120, l2, 358393)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		m.G0 = d + 16
		return aK
	}
a:
	return 0
d:
	s = Fn25611(m, l2, r)
	a = m.M
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 23, 1))))
	if af&1 == 0 {
		goto n
	}
	aM = *J(p.Add(a, u(s)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = aM
n:
	goto e
f:
	x = Fn25611(m, l2, w)
	a = m.M
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 23, 1))))
	if aj&1 == 0 {
		goto o
	}
	aN = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8))) = aN
o:
	goto g
h:
	z = 1
	A = Fn25611(m, l2, y)
	a = m.M
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 23, 1))))
	if an&z == 0 {
		C = z
		goto p
	}
	aO = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = aO
	C = 0
p:
	D = C
	goto i
k:
	f = m.G1
	O = f + 400
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(f+416)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(f+408)), 0, 8))) = l
	e = O
	goto l
}
func Fn51972(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, d, f, w, x, y, l, n, z, A, B, C, o, q, D, E i
	var g, F, h, G, H, K, c, L, N, b, O, r, k, P, Q, e i
	var R, S, s j
	t = m.G0
	d = t - 16
	m.G0 = d
	f = 1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	n = Fn52155(m, x, y, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if n == 0 {
		e = f
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+4))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	q = Fn52155(m, B, C, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if q == 0 {
		e = f
		goto b
	}
	E = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	h = *I(p.Add(a, v(u(g))+4))
	if u(F-h) < 24 {
		goto c
	}
	*I(p.Add(a, v(u(g))+4)) = h + 24
	c = h
d:
	if c == 0 {
		e = f
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = o
	*I(p.Add(a, v(u(c))+8)) = q
	*I(p.Add(a, v(u(c))+4)) = l
	*I(p.Add(a, u(c))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = 0
	L = *I(p.Add(a, v(u(l0))+4))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	b = Fn13828(m, 44, N, 9685386)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if b == 0 {
		e = f
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9941168
	r = *I(p.Add(a, u(l0)))
	R = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 0
	*I(p.Add(a, u(b))) = 10228300
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = c
	k = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 8))) = S
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b
	P = Fn24365(m, l0+k, d+k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = P
b:
	m.G0 = d + 16
	return e
a:
	return 0
c:
	G = Fn52150(m, g, 24)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		c = G
		goto d
	}
	m.ExcPending = 0
	m.G0 = d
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
func Fn51973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, U, V, e, W, t, X, D, w, Y, Z, x, aa, E, ab, q i
	var ac, y, ad, ae, n, F, af, ag, ah, G, ai, aj, ak, d, al, K i
	var am, L, z, an, ao, A, ap, N, aq, O, ar, as, P, at, au, c i
	var av, f, Q, C, R, aw, l i
	var ax, ay, r, S, az, aA, aB, aC, s, T, aD, g j
	o = 0
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	e = Fn9693(m, 128, V, 9685386)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if e == 0 {
		l = o
		goto b
	}
	t = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9941168
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8))) = ax
	X = 12
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(t+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+X)), 0, 8))) = ay
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4))) = 4
	D = 15060140
	*I(p.Add(a, v(u(e))+44)) = D
	w = 0
	*B(p.Add(a, v(u(e))+40)) = b(w)
	*I(p.Add(a, v(u(e))+36)) = w
	*I(p.Add(a, v(u(e))+32)) = D
	*I(p.Add(a, v(u(e))+28)) = w
	r = 0
	*J(p.Add(a, v(u(e))+20)) = r
	*I(p.Add(a, u(e))) = 9948048
	Y = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 98, 1))) = b(Y)
	Z = 256
	*H(p.Add(a, v(u(e))+96)) = h(Z)
	*J(p.Add(a, v(u(e))+88)) = 4294967295
	*J(p.Add(a, v(u(e))+80)) = r
	x = 1
	*B(p.Add(a, v(u(e))+76)) = b(x)
	*J(p.Add(a, v(u(e))+68)) = r
	*B(p.Add(a, v(u(e))+64)) = b(x)
	*J(p.Add(a, v(u(e))+56)) = r
	aa = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aa&4096 != 0 {
		goto c
	}
	E = 3
d:
	*I(p.Add(a, v(u(e))+52)) = E
	S = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+104)), 0, 8))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 99, 8))) = S
	*I(p.Add(a, u(e))) = 10245848
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8))) = aA
	ab = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	y = *I(p.Add(a, v(u(q))+4))
	if u(ac-y) < 8 {
		goto e
	}
	*I(p.Add(a, v(u(q))+4)) = y + 8
	n = y
f:
	if n == 0 {
		l = o
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = F
	af = *I(p.Add(a, v(u(l0))+4))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 12, 4)))
	ah = *I(p.Add(a, u(l2)))
	G = Fn52155(m, ag, ah, F)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, u(n))) = G
	if G == 0 {
		l = o
		goto b
	}
	aj = *I(p.Add(a, v(u(l0))+4))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	d = Fn9693(m, 136, ak, 9685386)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if d == 0 {
		l = o
		goto b
	}
	K = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9941168
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = aB
	am = 12
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(K+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+am)), 0, 8))) = aC
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4))) = 4
	L = 15060140
	*I(p.Add(a, v(u(d))+44)) = L
	z = 0
	*B(p.Add(a, v(u(d))+40)) = b(z)
	*I(p.Add(a, v(u(d))+36)) = z
	*I(p.Add(a, v(u(d))+32)) = L
	*I(p.Add(a, v(u(d))+28)) = z
	s = 0
	*J(p.Add(a, v(u(d))+20)) = s
	*I(p.Add(a, u(d))) = 9948048
	an = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(an)
	ao = 256
	*H(p.Add(a, v(u(d))+96)) = h(ao)
	*J(p.Add(a, v(u(d))+88)) = 4294967295
	*J(p.Add(a, v(u(d))+80)) = s
	A = 1
	*B(p.Add(a, v(u(d))+76)) = b(A)
	*J(p.Add(a, v(u(d))+68)) = s
	*B(p.Add(a, v(u(d))+64)) = b(A)
	*J(p.Add(a, v(u(d))+56)) = s
	ap = *I(p.Add(a, k[34]))
	if ap&4096 != 0 {
		goto g
	}
	N = 3
h:
	*I(p.Add(a, v(u(d))+52)) = N
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+104)), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 99, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8))) = 0
	aq = 15
	*B(p.Add(a, v(u(d))+98)) = b(aq)
	O = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 2))) = h(O)
	*I(p.Add(a, u(d))) = 10228332
	aD = *J(p.Add(a, u(n)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 124, 8))) = aD
	*I(p.Add(a, u(d))) = 10252320
	ar = *I(p.Add(a, v(u(l0))+4))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 12, 4)))
	P = Fn9693(m, 296, as, 9685386)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if P == 0 {
		l = O
		goto b
	}
	au = *I(p.Add(a, u(l0)))
	c = Fn17296(m, P, au, e, d)
	a = m.M
	av = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(av)
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(f)
	*B(p.Add(a, v(u(c))+104)) = b(f)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	Q = 1
	*I(p.Add(a, v(u(c))+80)) = Q
	*I(p.Add(a, u(c))) = 9758276
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(f)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = g
	*B(p.Add(a, v(u(c))+272)) = b(f)
	*I(p.Add(a, v(u(c))+268)) = f
	C = 15060140
	*I(p.Add(a, v(u(c))+264)) = C
	*J(p.Add(a, v(u(c))+256)) = g
	*B(p.Add(a, v(u(c))+252)) = b(f)
	*I(p.Add(a, v(u(c))+248)) = f
	*I(p.Add(a, v(u(c))+244)) = C
	*J(p.Add(a, v(u(c))+236)) = g
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = C
	*I(p.Add(a, v(u(c))+220)) = f
	*B(p.Add(a, v(u(c))+216)) = b(Q)
	R = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = g
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = g
	*I(p.Add(a, v(u(c))+172)) = R + 4
	aw = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 289, 2))) = h(aw)
	*I(p.Add(a, u(c))) = 9751424
	l = c
b:
	return l
a:
	return 0
c:
	E = x
	goto d
e:
	ad = Fn52150(m, q, 8)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	n = ad
	goto f
g:
	N = A
	goto h
}
func Fn52083(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, E, F, G, H, K, L, N j
	var O, q, r, P, Q, s, d, R, t, S, T, f, g, V, w, W i
	var X, h, Y, Z, aa, x, ab, e, o, k, y, ac, c, ad, ae, l i
	var af, ag, ah, z, A, n, ai, aj, C i
	_, _, _ = ac, ag, ah
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	E = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))))
	F = *J(p.Add(a, v(u(l0))+8))
	if !(v(D+E) <= v(F)) {
		O = m.G4
		q = 22
		*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = q
		r = -1
		*I(p.Add(a, v(u(l0))+144)) = r
		P = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(P+496)), 0, 4))) = q
		return r
	}
	Q = *I(p.Add(a, v(u(l0))+44))
	s = *I(p.Add(a, v(u(l0))+40))
	d = Q - s
	if d == 0 {
		goto e
	}
	base.MemoryCopy(m, s, l1, d)
e:
	R = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+40)) = R + d
	t = 1
	S = Fn52085(m, l0, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		C = t
		goto b
	}
	f = l1 + d
	g = l2 - d
	if u(g) < 4096 {
		A = f
		n = g
		goto c
	}
	V = i(*B(p.Add(a, v(u(l0))+140)))
	if V != 1 {
		goto d
	}
	G = *J(p.Add(a, u(l0)))
	w = 0
	H = Fn52078(m, l0, G, w, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if H == 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+144)) = -1
	return 1
b:
	return C
a:
	return 0
c:
	if n == 0 {
		goto g
	}
	ai = *I(p.Add(a, v(u(l0))+40))
	base.MemoryCopy(m, ai, A, n)
g:
	aj = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+40)) = aj + n
	C = 0
	goto b
d:
	h = g & -4096
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	Z = Fn52087(m, l0, f, h, Y|4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto h
	}
	x = -1
	*I(p.Add(a, v(u(l0))+144)) = x
	return x
f:
	X = 0
	*B(p.Add(a, v(u(l0))+140)) = b(X)
	goto d
h:
	ab = *I(p.Add(a, v(u(l0))+84))
	if ab == 0 {
		goto i
	}
	e = *I(p.Add(a, v(u(l0))+84))
	o = f
	k = h
j:
	y = *I(p.Add(a, v(u(l0))+148))
	K = *J(p.Add(a, u(l0)))
	ac = Fn52089(m, l0, K)
	a = m.M
	if u(y) < u(k) {
		goto k
	}
	c = k
l:
	if c == 0 {
		goto m
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 148, 4)))
	base.MemoryCopy(m, ad, o, c)
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 164, 4))) = 0
	L = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(e))+136)) = L
	ae = *I(p.Add(a, v(u(e))+148))
	*I(p.Add(a, v(u(e))+152)) = ae + c
	l = *I(p.Add(a, v(u(l0))+84))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 160, 4)))
	*I(p.Add(a, v(u(l))+156)) = af
	ag = Fn9514(m, l+28)
	a = m.M
	ah = Fn9550(m, l)
	a = m.M
	z = k - c
	if z != 0 {
		o = o + c
		k = z
		goto j
	}
i:
	N = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = N + base.I64_extend_i32_u(h)
	A = f + h
	n = g & 4095
	goto c
k:
	c = y
	goto l
}
func Fn52238(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, K, c, t, L, w, l, N, x, h, n, y, O, P, Q, z i
	var f, A, R, C, S, o, q, T, U, d, V, D, W, j, r, s i
	var E, F, X, Y, Z, aa, g, G, ab, H, ac, ad, e i
	_ = Y
	J = 0
	K = m.G0
	c = K - 144
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18400696, 4)))
	if t == J {
		goto f
	}
	m.T0[t].(func(*base.Module))(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	w = m.G4
g:
	l = Fn9119(m, l0)
	a = m.M
	if l != 0 {
		goto h
	}
	h = 0
i:
	if h == -1 {
		goto j
	}
	if h != 0 {
		goto c
	}
	n = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18400700, 4)))
	if y == n {
		e = n
		goto b
	}
	m.T0[y].(func(*base.Module))(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = n
b:
	m.G0 = c + 144
	return e
a:
	return 0
c:
	Q = m.G1
	z = Q + 496
	f = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if f != 0 {
		goto k
	}
	A = -1
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = A
	R = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18400700, 4)))
	if C == R {
		goto m
	}
	m.T0[C].(func(*base.Module))(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
m:
	if l1&32 == 0 {
		goto n
	}
	o = 0
	if f == 8 {
		e = o
		goto b
	}
	if f == 28 {
		e = o
		goto b
	}
	if f == 69 {
		e = o
		goto b
	}
n:
	if l1&16 == 0 {
		goto o
	}
	q = *I(p.Add(a, u(z)))
	T = Fn52187(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = c + 16
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(V)
	D = q + -120
	if 89 < u(D) {
		goto p
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(D<<2)), 11141184, 4)))
	j = d
	r = W
	s = 127
q:
	if s == 0 {
		goto r
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(E)
	F = 1
	if E != 0 {
		j = j + F
		r = r + F
		s = s + -1
		goto q
	}
d:
	Z = i(*B(p.Add(a, u(d))))
	if Z == 0 {
		goto s
	}
	aa = Fn9471(m, d, 276951)
	a = m.M
	if aa != 0 {
		goto e
	}
s:
	g = 0
t:
	G = d + g
	if 127 == g {
		goto u
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[35]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(ab)
	H = g + 1
	if H != 14 {
		g = H
		goto t
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	*I(p.Add(a, v(u(c))+4)) = q
	*I(p.Add(a, u(c))) = T
	Fn52178(m, 27, 0, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
o:
	e = h
	goto b
j:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if P == 27 {
		goto g
	}
	goto c
h:
	N = m.G1
	if l == 76 {
		goto v
	}
	x = l
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(N+28)), 0, 4))) = x
	h = -1
	goto i
v:
	x = 8
	goto w
k:
	A = f
	goto l
p:
	Y = Fn9475(m, q, d, 128)
	a = m.M
	goto d
r:
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(X)
	goto d
u:
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(ac)
	goto e
}
func Fn52582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, e, o, k, d, l, n, q, r, s, t, w, x, y, z, f i
	var A, C i
	var c, D j
	_, _ = q, x
	g = l1
	e = 0
	o = m.G0
	k = 16
	d = o - k
	m.G0 = d
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = c
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 2))) = h(e)
	*J(p.Add(a, v(u(l0))+72)) = c
	*I(p.Add(a, v(u(l0))+64)) = e
	*I(p.Add(a, v(u(l0))+56)) = 15
	*J(p.Add(a, v(u(l0))+40)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 8))) = 1095216660480
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4))) = e
	*J(p.Add(a, v(u(l0))+160)) = c
	*B(p.Add(a, v(u(l0))+156)) = b(e)
	*J(p.Add(a, v(u(l0))+96)) = c
	*I(p.Add(a, u(l0))) = 11147356
	*H(p.Add(a, v(u(l0))+104)) = h(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = c
	if g != 4 {
		goto b
	}
	l = l0 + 160
	n = l0 + 106
	base.MemoryFill(m, n, i(0), i(50))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l2
	*I(p.Add(a, u(d))) = 49
	q = Fn9423(m, n, 50, 172435, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 42
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 175, 1))) = b(s)
	t = 19
	*B(p.Add(a, v(u(l0))+157)) = b(t)
	w = *I(p.Add(a, v(u(l0))+160))
	x = Fn52583(m, l, w, 14845264, 14845306, 42)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
b:
	Fn52584(m, l0)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		m.G0 = d + 16
		return l0
	}
a:
	return 0
c:
	z = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if f == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4))) = f
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	Fn9018(m, f, A-f)
	a = m.M
d:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
}
func Fn52635(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, d, c, t, h, w, f, e, x, y, k, g, z, l, n, o i
	var A, C, D, E, F, G, H, q, K, L, N, O, P, Q, R, S i
	var r, T, U j
	_ = y
	s = m.G0
	d = s - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l1
	c = Fn52576(m, l0, d+12, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 8))) = r
	*I(p.Add(a, u(c))) = 11010248
	*J(p.Add(a, base.MemoryEA(m, v(u(c+100)), 0, 8))) = r
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 4))) = h
	w = i(*B(p.Add(a, v(u(c))+82)))
	if w != 1 {
		goto c
	}
	f = *I(p.Add(a, v(u(c))+56))
	e = Fn9012(m, 8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		q = h
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 0
	y = base.B2i32(f == 40)
	if f == 40 {
		goto d
	}
	k = 11144684
e:
	*I(p.Add(a, u(e))) = k
	g = *I(p.Add(a, v(u(c))+12))
	z = *I(p.Add(a, v(u(c))+24))
	l = *I(p.Add(a, v(u(c))+8))
	if u(g) < u(l) {
		goto f
	}
	n = z - g + l
g:
	if f == 40 {
		goto h
	}
	o = 11144676
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	m.T0[A].(func(*base.Module, i, i, i, i, i))(m, d+4, e, g, n, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto j
	}
	O = i(*B(p.Add(a, v(u(d))+8)))
	P = O ^ 1
	*B(p.Add(a, v(u(c))+82)) = b(P)
	Q = *I(p.Add(a, u(e)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	m.T0[R].(func(*base.Module, i))(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	return c
a:
	return 0
b:
	K = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	if -1 < base.I32_extend8_s(q) {
		goto k
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	Fn9018(m, L, N&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
d:
	k = 11144484
	goto e
j:
	D = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	m.T0[F].(func(*base.Module, i))(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 103, 1))))
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	q = H
	goto b
f:
	n = 0
	goto g
h:
	o = 11144476
	goto i
	goto a
}
func Fn52818(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, l, c, n, o, q, r, s, t, w, x, y, z, A i
	var d, e, C, D, E, f, F, G, H, K, L, N, O i
	var P, Q j
	_, _ = y, N
	g = m.G0
	b = g - 32
	m.G0 = b
	h = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if h != 0 {
		goto b
	}
	if l1 == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 1471
	*I(p.Add(a, v(u(b))+24)) = 337518
	P = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = P
	Fn52839(m, l0, b+8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if c < 0 {
		goto c
	}
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4)))))
	if u(n) < 2 {
		goto c
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 425, 1))))
	if o != 1 {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 428, 4)))
	if q == 0 {
		goto c
	}
e:
	*I(p.Add(a, v(u(l0))+36)) = c | 536870912
c:
	r = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(r))
	s = base.AtomicLoad32_8u(m, l0, i(28))
	if s != 1 {
		goto d
	}
	t = 0
	base.AtomicStore32_8(m, l0, i(28), t)
	w = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[36])) = z + 1
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	d = 1
	e = A + d
	*I(p.Add(a, v(u(l0))+32)) = e
	if u(d) < u(e) {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 1495
	*I(p.Add(a, v(u(b))+16)) = 337518
	Q = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = Q
	Fn52839(m, l0, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn53120(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	f = 1
	*I(p.Add(a, v(u(l0))+36)) = E + f
	F = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(F))
	G = base.AtomicLoad32_8u(m, l0, i(28))
	if G != f {
		goto b
	}
	H = 0
	base.AtomicStore32_8(m, l0, i(28), H)
	K = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[36])) = O + 1
b:
	m.G0 = b + 32
	return
a:
	return
}
func Fn52885(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, H, K, e, d, t, w, f, x, L, y, n, c, z, o, g i
	var A, N, q, C, b, h, r, s, O, P, Q, R, D, S, T, E i
	var U, W, X i
	var F, G, Y j
	_ = U
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 284, 1))))
	if H != 1 {
		goto b
	}
	K = *I(p.Add(a, v(u(l))+4))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 408, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = *I(p.Add(a, u(e)))
	w = (d - t) >> 2
	if w == 0 {
		goto c
	}
	f = t
	x = w
g:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if L != l {
		goto h
	}
	n = f
i:
	if n != 0 {
		goto j
	}
	c = d
k:
	if d == c {
		b = c
		goto d
	}
	z = c + 4
	if z == d {
		b = c
		goto d
	}
	o = z
	g = c
l:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	N = *I(p.Add(a, v(u(l0))+504))
	if A == N {
		q = g
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = A
	q = g + 4
m:
	C = o + 4
	if C != d {
		o = C
		g = q
		goto l
	}
	b = q
d:
	h = *I(p.Add(a, v(u(e))+4))
	if b == h {
		goto b
	}
	r = b + (h - b)
	s = h - r
	if h == r {
		goto e
	}
	if s == 0 {
		goto e
	}
	base.MemoryCopy(m, b, r, s)
e:
	*I(p.Add(a, v(u(e))+4)) = b + s
b:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 4)))
	Fn52876(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(l0))+504))
	Fn58087(m, Q, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 516, 4)))
	if D == 0 {
		goto n
	}
	Fn9058(m, D)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 516, 8))) = 0
n:
	S = 0
	T = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427020, 1))))
	if T&8 == S {
		goto f
	}
	E = 0
	U = 18427384
	F = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, E, i(18427384), 8)))))
	G = F + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, E, i(18427384), 8))), v(G))
	Y = *J(p.Add(a, base.MemoryEA(m, 0, 18427392, 8)))
	if F < Y {
		goto f
	}
	*J(p.Add(a, k[37])) = G
f:
	W = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if W != 0 {
		goto o
	}
	Fn58504(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
o:
	return 0
c:
	n = 0
	goto i
h:
	y = x + -1
	if y != 0 {
		f = f + 4
		x = y
		goto g
	}
	goto c
j:
	c = n
	goto k
a:
	return 0
}
func Fn52977(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, d, w, x, e, y, z, A, f, B, C, D, E, g, c i
	var F, h, G, H, J, K, k, L, N, l, O, P, Q, R, S, T i
	var n, U, V, o, W, X, Y, Z, aa, q, ab, ac, ad, ae, r, s i
	var af j
	_, _ = Y, ac
	t = m.G0
	b = t - 48
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	e = m.T0[x].(func(*base.Module, i) i)(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+-48)), 0, 4)))
	f = e + A
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto c
	}
	g = *I(p.Add(a, u(l0)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
	base.MemoryFill(m, b+4, i(0), i(40))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = F
	*I(p.Add(a, v(u(c))+184)) = b
	h = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+8))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	l = m.T0[N].(func(*base.Module, i) i)(m, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 232, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = *I(p.Add(a, v(u(l0))+8))
	if R != 0 {
		goto d
	}
	n = 0
e:
	U = *I(p.Add(a, v(u(l0))+4))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = Fn54106(m, g, c, J, n, U, l1, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	ac = Fn46843(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if o != 0 {
		s = o
		goto f
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = ae
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = r
	s = 0
f:
	m.G0 = b + 48
	return s
c:
	aa = *I(p.Add(a, v(u(l0))+4))
	q = Fn52955(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = q
		r = q
		goto g
	}
a:
	return 0
b:
	X = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = Fn46843(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto a
d:
	n = T
	goto e
}
func Fn53471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, l, q, O, r, P, n, Q, s, t, z, A, R, B, C, D i
	var E, w, d, S, F, e, b, f, G, T, o, V, H, J, g, h i
	var W, x, X, K, c, L, Y, y, Z, aa, ab, ac, ad, ae, af, j i
	_ = ae
	N = m.G0
	l = N - 16
	m.G0 = l
	q = 106
	if l0 == 0 {
		j = q
		goto b
	}
	if u(l0+51200015) < 399999 {
		j = q
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if l0 == O {
		j = q
		goto b
	}
	r = *I(p.Add(a, k[38]))
	if 50799999 < u(l0+50800016) {
		goto h
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	w = P + l0&3<<2 + 256
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Fn53366(m, d, 8955)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = l0
	F = d + 4
	e = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if b == e {
		c = e
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l+12)), 0, 4)))
	G = base.I32_popcnt(b)
	if 1 < u(G) {
		goto i
	}
	o = (b + -1) & f
e:
	V = *I(p.Add(a, u(F)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(V+o<<2)), 0, 4)))
	if H == 0 {
		c = e
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if J == 0 {
		c = e
		goto a
	}
	g = J
j:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if f == h {
		goto k
	}
	if 1 < u(G) {
		goto l
	}
	x = h & (b + -1)
f:
	if x != o {
		c = e
		goto a
	}
m:
	K = *I(p.Add(a, u(g)))
	if K != 0 {
		g = K
		goto j
	}
	c = e
a:
	if c == 0 {
		goto g
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if L == 0 {
		goto g
	}
	Fn57676(m, l1, l2, l3, L+212)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	y = 10
n:
	Z = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(88), 4))), u(Z))
	aa = base.AtomicLoad32_8u(m, d, i(116))
	if aa != 1 {
		j = y
		goto b
	}
	ab = 0
	base.AtomicStore32_8(m, d, i(116), ab)
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 92, 4)))
	Fn57688(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	ae = 0
	af = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[36])) = af + 1
	j = y
b:
	m.G0 = l + 16
	return j
h:
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if n == 0 {
		Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
		w = Q + l0&63<<2
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	t = *I(p.Add(a, u(n)))
	if s != t {
		goto o
	}
	B = 0
p:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	D = 2
	if B != 0 {
		goto q
	}
	E = C + l0&63<<(uint(D)%32)
r:
	w = E
	goto d
o:
	z = Fn9494(m, t, l0, (s-t)>>2)
	a = m.M
	if z != 0 {
		goto s
	}
	A = s
t:
	R = *I(p.Add(a, v(u(n))+4))
	B = base.B2i32(A != R)
	goto p
s:
	A = z
	goto t
q:
	E = C + l0&3<<(uint(D)%32) + 256
	goto r
c:
	return 0
g:
	y = 1504
	goto n
i:
	if u(f) < u(b) {
		o = f
		goto e
	}
	T = base.I32_rem_u_s(f, b)
	o = T
	goto e
k:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if X != f {
		goto m
	}
	c = g
	goto a
l:
	if u(h) < u(b) {
		x = h
		goto f
	}
	W = base.I32_rem_u_s(h, b)
	x = W
	goto f
}
func Fn53527(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, al, h, N, r, O, j, P, am, an, d, ao, ap, A, Q, C i
	var R, e, k, D, T, aq, s, U, V, t, ar, w, W, X, x, as i
	var y, Y, Z, aa, z, at, ab, f, b, c, au, E, H, av, ac, ad i
	var ae, J, K, F, l, n, G, af, aw, ag, o, ax, ah, ai, aj, q i
	var ay, az, aA, ak, aB, aC, aD, aE, aF, aG, g i
	_ = ap
	L = 0
	al = m.G0
	h = al - 160
	m.G0 = h
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if r < L {
		goto h
	}
	O = l0
i:
	j = L
j:
	P = O + j
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if am == 47 {
		goto k
	}
	an = i(*B(p.Add(a, u(P))))
	if an != 46 {
		goto l
	}
k:
	j = j + 1
	goto j
h:
	O = N
	goto i
l:
	d = 0
	ao = *I(p.Add(a, v(u(l0))+4))
	ap = base.B2i32(r < d)
	if r < d {
		goto m
	}
	A = r
n:
	if u(A) < u(j) {
		g = d
		goto b
	}
	Q = A - j
	if Q < 4 {
		g = d
		goto b
	}
	if r < d {
		goto o
	}
	C = l0
p:
	R = C + A
	e = C + j
	k = Q
q:
	D = k + -3
	T = 0
	if e&3 == T {
		goto e
	}
	if D == 0 {
		goto e
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if aq != 47 {
		goto r
	}
	l = e
	n = D
c:
	G = l
	af = n
s:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if aw != 47 {
		goto t
	}
	o = G
u:
	if o == 0 {
		g = d
		goto b
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if ax == 791555631 {
		goto v
	}
	ah = o + 1
	ai = R - ah
	if 4 <= ai {
		e = ah
		k = ai
		goto q
	}
	g = d
b:
	m.G0 = h + 160
	return g
m:
	A = ao
	goto n
o:
	C = N
	goto p
v:
	if o == R {
		g = d
		goto b
	}
	aj = o - C
	if aj == -1 {
		g = d
		goto b
	}
	q = Fn7955(m, h+4, l0, 0, aj, h+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto f
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if aA < 0 {
		goto w
	}
	ak = q
x:
	aB = Fn9214(m, ak, h+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto f
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	aE = i(*S(p.Add(a, v(u(q))+11)))
	if -1 < aE {
		goto y
	}
	aF = *I(p.Add(a, u(q)))
	aG = *I(p.Add(a, v(u(q))+8))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
y:
	g = base.B2i32(aB != 0) | base.B2i32(aD&57344 != 40960)
	goto b
d:
	o = 0
	goto u
a:
	if f == 0 {
		goto d
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if au == 47 {
		K = b
		F = c
		goto g
	}
	if u(c) < 4 {
		K = b
		F = c
		goto g
	}
	E = b
	H = c
z:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ac = av ^ 791621423
	ad = -2139062144
	if (16843008-ac|ac)&ad != ad {
		l = E
		n = H
		goto c
	}
	ae = E + 4
	J = H + -4
	if 3 < u(J) {
		E = ae
		H = J
		goto z
	}
	K = ae
	F = J
g:
	if F == 0 {
		goto d
	}
	l = K
	n = F
	goto c
e:
	f = base.B2i32(D != T)
	b = e
	c = D
	goto a
r:
	s = k + -4
	U = 0
	V = base.B2i32(s != U)
	t = e + 1
	if t&3 == U {
		f = V
		b = t
		c = s
		goto a
	}
	if s == 0 {
		f = V
		b = t
		c = s
		goto a
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if ar == 47 {
		l = t
		n = s
		goto c
	}
	w = k + -5
	W = 0
	X = base.B2i32(w != W)
	x = e + 2
	if x&3 == W {
		f = X
		b = x
		c = w
		goto a
	}
	if w == 0 {
		f = X
		b = x
		c = w
		goto a
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if as == 47 {
		l = x
		n = w
		goto c
	}
	y = k + -6
	Y = 0
	Z = base.B2i32(y != Y)
	aa = 3
	z = e + aa
	if z&aa == Y {
		f = Z
		b = z
		c = y
		goto a
	}
	if y == 0 {
		f = Z
		b = z
		c = y
		goto a
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if at == 47 {
		l = z
		n = y
		goto c
	}
	ab = k + -7
	f = base.B2i32(ab != 0)
	b = e + 4
	c = ab
	goto a
t:
	ag = af + -1
	if ag != 0 {
		G = G + 1
		af = ag
		goto s
	}
	goto d
f:
	return 0
w:
	ak = az
	goto x
}
func Fn53945(m *base.Module, l0 int32) {
	a := m.M
	var l, n, b, o, q, r, s, t, w, x, y, z, g, e, A, B i
	var h, f, C, c, D, E, F, G, H, K, L, N, d, O i
	var P, Q j
	_, _ = r, H
	l = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l
	*J(p.Add(a, u(l0))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 2864
	*I(p.Add(a, v(u(b))+8)) = 505635
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	P = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = P
	Fn52839(m, o, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	s = *I(p.Add(a, k[39]))
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(96), 4)))))
	w = *I(p.Add(a, k[39]))
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(108), 4)))))
	Fn22822(m, l0, t+x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, k[39]))
	g = z + 88
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if e == 0 {
		goto c
	}
	Fn22829(m, l0, e+8)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		g = e + 116
		goto b
	}
a:
	N = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = d
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9018(m, d, O-d)
	a = m.M
d:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	return
c:
	B = *I(p.Add(a, k[39]))
	h = B + 100
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if f != 0 {
		goto f
	}
	C = 0
	c = *I(p.Add(a, k[39]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(C))
	D = base.AtomicLoad32_8u(m, c, i(28))
	if D != 1 {
		goto g
	}
	E = 0
	base.AtomicStore32_8(m, c, i(28), E)
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57688(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[36])) = K + 1
g:
	m.G0 = b + 16
	return
f:
	Fn22829(m, l0, f+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = f + 116
	goto e
}
func Fn53957(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, d, W, e, y, z, A, f, b, X, g, Y, Z, h, j, k i
	var C, D, E, F, G, l, H, n, o, J, K, L, N, O, P, aa i
	var q, ab, ac, ad, Q, c, R, r, S, s, t, ae, w, af, ag, x i
	var T, U i
	V = m.G0
	d = V - 16
	m.G0 = d
	if l0 == 0 {
		goto d
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	e = Fn9478(m, W)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	z = l0 + 180
	if y != z {
		goto e
	}
	x = 0
f:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	m.G0 = d + 16
	if u(x) < u(T) {
		goto g
	}
	U = x
h:
	return U
i:
	Fn58989(m, 454127, 505635, 3748)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 418209, 505635, 3732)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	A = e + 6
	f = y
	b = 0
j:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	Y = Fn9478(m, g)
	a = m.M
	if u(Y) <= u(A) {
		c = b
		goto a
	}
	Z = *I(p.Add(a, v(u(l0))+20))
	h = 0
	if e == h {
		l = h
		goto c
	}
	j = g
	k = Z
	C = e
k:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if D != E {
		goto l
	}
	F = 1
	G = C + -1
	if G != 0 {
		j = j + F
		k = k + F
		C = G
		goto k
	}
	l = h
c:
	if l != 0 {
		c = b
		goto a
	}
	H = g + e
	n = H
	o = 14853752
	J = 6
m:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if K != L {
		goto n
	}
	N = 1
	O = J + -1
	if O != 0 {
		n = n + N
		o = o + N
		J = O
		goto m
	}
	P = 0
o:
	if P != 0 {
		c = b
		goto a
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+A)), 0, 1))))
	if aa == 48 {
		c = b
		goto a
	}
	q = Fn9460(m, H+6, d+12, 10)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	if ad != 0 {
		c = b
		goto a
	}
	if q == b {
		goto i
	}
	if u(b) < u(q) {
		goto p
	}
	Q = b
q:
	c = Q
a:
	R = *I(p.Add(a, v(u(f))+4))
	if R == 0 {
		goto r
	}
	r = R
s:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if S != 0 {
		r = S
		goto s
	}
	w = r
t:
	if w == z {
		x = c
		goto f
	}
	f = w
	b = c
	goto j
l:
	l = D - E
	goto c
n:
	P = K - L
	goto o
b:
	return 0
p:
	Q = q
	goto q
r:
	s = f
u:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if s != ae {
		s = t
		goto u
	}
	w = t
	goto t
g:
	U = T
	goto h
}
func Fn54365(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, F, G, J, K, L, N, b, q, r, s, c, t, w, x, y i
	var z, g, h, A, k, l, n, d, o, C, e, O, P, Q, R, D i
	var f, S i
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 48, 1))))
	if F&1 == 0 {
		goto f
	}
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	K = i(*H(p.Add(a, v(u(l1))+2)))
	L = Fn57935(m, l0, G&7, J, K, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	return L
f:
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))))
	if b != 0 {
		goto g
	}
	q = 0
	d = q
	o = q
c:
	C = b << (uint(base.B2i32(127 < u(d))|o) % 32)
	e = i(j(C) + j(i(6)))
	O = i(*B(p.Add(a, u(l1))))
	if O&3 != 0 {
		f = e
		goto a
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if P&64 == 0 {
		f = e
		goto a
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if Q&6 == 0 {
		f = e
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+40))
	if u(i(u(R)>>10)&1023) <= u(b) {
		goto h
	}
	D = e
i:
	f = D
a:
	return f + d
b:
	return 0
d:
	Fn58989(m, 0, 501469, 476)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	s = 0
	c = r + 16
	t = b
j:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 4)))
	if w != -1 {
		g = w
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	y = x & 255
	if 16 < u(y) {
		goto d
	}
	z = i(1) << (uint(y) % 32)
	if z&42828 == 0 {
		goto k
	}
	g = i(u(x)>>8) & 65535
e:
	h = g + s
	A = t + -1
	if A != 0 {
		s = h
		c = c + 20
		t = A
		goto j
	}
	k = r + 4
	l = b + -1
l:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if n != 0 {
		d = h
		o = n
		goto c
	}
	if l != 0 {
		k = k + 20
		l = l + -1
		goto l
	}
	d = h
	o = n
	goto c
k:
	if z&88114 == 0 {
		goto d
	}
	g = 0
	goto e
h:
	D = i(j(C) + j(i(7)))
	goto i
}
func Fn54366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, c, e, o, x, y, z, A, C, D, E, F, G, l, H, g i
	var q, K, L, r, N, h, s, n, O, P, Q, R, f, k i
	var S, t, d, T, U, V, W, X, Y j
	_, _ = O, P
	w = m.G0
	c = w - 48
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if l0&2 != 0 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 33, 1))))
	if x&16 == 0 {
		goto f
	}
	Fn54416(m, l2, c+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = 0
	*I(p.Add(a, v(u(c))+40)) = c + 8
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	A = Fn56893(m, l0, o, z, e, l3, l4, c+40)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(D)
	l = A
g:
	if l != 10 {
		k = l
		goto b
	}
e:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if H&576 != 64 {
		k = 10
		goto b
	}
	g = 0
	q = Fn58753(m, l0, 1, l3, e, l2, g, g, g, g, c+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if q != 10 {
		k = q
		goto b
	}
	if l0&4 != 0 {
		goto c
	}
	L = *I(p.Add(a, v(u(e))+20))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 48, 4)))
	if r&32768 != 0 {
		goto c
	}
	if r&524288 != 0 {
		goto h
	}
	S = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	d = S
i:
	T = j(v(d) >> 32)
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	R = Fn54282(m, e, 2)
	a = m.M
	f = *I(p.Add(a, base.MemoryEA(m, v(u(Q+R*20)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6, 1))) = b(d)
	U = j(v(d) >> 16)
	V = j(v(d) >> 24)
	W = j(v(d) >> 40)
	X = j(v(d) >> 48)
	Y = j(v(d) >> 8)
	*B(p.Add(a, v(u(f))+5)) = b(Y)
	*B(p.Add(a, v(u(f))+4)) = b(U)
	*B(p.Add(a, v(u(f))+3)) = b(V)
	*B(p.Add(a, v(u(f))+2)) = b(T)
	*B(p.Add(a, v(u(f))+1)) = b(W)
	*B(p.Add(a, u(f))) = b(X)
c:
	k = 10
b:
	m.G0 = c + 48
	return k
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	F = Fn57004(m, l0, o, E, e, l3, l4, l5)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		l = F
		goto g
	}
a:
	return 0
h:
	N = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if h == N {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	n = *I(p.Add(a, u(h)))
	if s != n {
		goto j
	}
d:
	t = 36028797018963968
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = t
	d = t
	goto i
j:
	O = Fn9494(m, n, 0, (s-n)>>2)
	a = m.M
	P = *I(p.Add(a, v(u(h))+4))
	goto d
}
func Fn54427(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, F, G, J, K, L, N, b, q, r, s, c, t, w, x, y i
	var z, g, h, A, k, l, n, d, o, C, e, O, P, Q, R, D i
	var f, S i
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 48, 1))))
	if F&1 == 0 {
		goto f
	}
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	K = i(*H(p.Add(a, v(u(l1))+2)))
	L = Fn57935(m, l0, G&7, J, K, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	return L
f:
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))))
	if b != 0 {
		goto g
	}
	q = 0
	d = q
	o = q
c:
	C = b << (uint(base.B2i32(127 < u(d))|o) % 32)
	e = i(j(C) + j(i(6)))
	O = i(*B(p.Add(a, u(l1))))
	if O&3 != 0 {
		f = e
		goto a
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if P&64 == 0 {
		f = e
		goto a
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if Q&6 == 0 {
		f = e
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+40))
	if u(i(u(R)>>10)&1023) <= u(b) {
		goto h
	}
	D = e
i:
	f = D
a:
	return f + d
b:
	return 0
d:
	Fn58989(m, 0, 501469, 476)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	s = 0
	c = r + 16
	t = b
j:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 4)))
	if w != -1 {
		g = w
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	y = x & 255
	if 16 < u(y) {
		goto d
	}
	z = i(1) << (uint(y) % 32)
	if z&42828 == 0 {
		goto k
	}
	g = i(u(x)>>8) & 65535
e:
	h = g + s
	A = t + -1
	if A != 0 {
		s = h
		c = c + 20
		t = A
		goto j
	}
	k = r + 4
	l = b + -1
l:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if n != 0 {
		d = h
		o = n
		goto c
	}
	if l != 0 {
		k = k + 20
		l = l + -1
		goto l
	}
	d = h
	o = n
	goto c
k:
	if z&88114 == 0 {
		goto d
	}
	g = 0
	goto e
h:
	D = i(j(C) + j(i(7)))
	goto i
}
func Fn54471(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, F, G, J, K, L, N, b, q, r, s, c, t, w, x, y i
	var z, g, h, A, k, l, n, d, o, C, e, O, P, Q, R, D i
	var f, S i
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 48, 1))))
	if F&1 == 0 {
		goto f
	}
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	K = i(*H(p.Add(a, v(u(l1))+2)))
	L = Fn57935(m, l0, G&7, J, K, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	return L
f:
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))))
	if b != 0 {
		goto g
	}
	q = 0
	d = q
	o = q
c:
	C = b << (uint(base.B2i32(127 < u(d))|o) % 32)
	e = i(j(C) + j(i(6)))
	O = i(*B(p.Add(a, u(l1))))
	if O&3 != 0 {
		f = e
		goto a
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if P&64 == 0 {
		f = e
		goto a
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if Q&6 == 0 {
		f = e
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+40))
	if u(i(u(R)>>10)&1023) <= u(b) {
		goto h
	}
	D = e
i:
	f = D
a:
	return f + d
b:
	return 0
d:
	Fn58989(m, 0, 501469, 476)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	s = 0
	c = r + 16
	t = b
j:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 4)))
	if w != -1 {
		g = w
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	y = x & 255
	if 16 < u(y) {
		goto d
	}
	z = i(1) << (uint(y) % 32)
	if z&42828 == 0 {
		goto k
	}
	g = i(u(x)>>8) & 65535
e:
	h = g + s
	A = t + -1
	if A != 0 {
		s = h
		c = c + 20
		t = A
		goto j
	}
	k = r + 4
	l = b + -1
l:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if n != 0 {
		d = h
		o = n
		goto c
	}
	if l != 0 {
		k = k + 20
		l = l + -1
		goto l
	}
	d = h
	o = n
	goto c
k:
	if z&88114 == 0 {
		goto d
	}
	g = 0
	goto e
h:
	D = i(j(C) + j(i(7)))
	goto i
}
func Fn54517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, F, G, J, K, L, N, b, q, r, s, c, t, w, x, y i
	var z, g, h, A, k, l, n, d, o, C, e, O, P, Q, R, D i
	var f, S i
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 48, 1))))
	if F&1 == 0 {
		goto f
	}
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	K = i(*H(p.Add(a, v(u(l1))+2)))
	L = Fn57935(m, l0, G&7, J, K, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	return L
f:
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))))
	if b != 0 {
		goto g
	}
	q = 0
	d = q
	o = q
c:
	C = b << (uint(base.B2i32(127 < u(d))|o) % 32)
	e = i(j(C) + j(i(6)))
	O = i(*B(p.Add(a, u(l1))))
	if O&3 != 0 {
		f = e
		goto a
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if P&64 == 0 {
		f = e
		goto a
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if Q&6 == 0 {
		f = e
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+40))
	if u(i(u(R)>>10)&1023) <= u(b) {
		goto h
	}
	D = e
i:
	f = D
a:
	return f + d
b:
	return 0
d:
	Fn58989(m, 0, 501469, 476)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	s = 0
	c = r + 16
	t = b
j:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 4)))
	if w != -1 {
		g = w
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	y = x & 255
	if 16 < u(y) {
		goto d
	}
	z = i(1) << (uint(y) % 32)
	if z&42828 == 0 {
		goto k
	}
	g = i(u(x)>>8) & 65535
e:
	h = g + s
	A = t + -1
	if A != 0 {
		s = h
		c = c + 20
		t = A
		goto j
	}
	k = r + 4
	l = b + -1
l:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if n != 0 {
		d = h
		o = n
		goto c
	}
	if l != 0 {
		k = k + 20
		l = l + -1
		goto l
	}
	d = h
	o = n
	goto c
k:
	if z&88114 == 0 {
		goto d
	}
	g = 0
	goto e
h:
	D = i(j(C) + j(i(7)))
	goto i
}
func Fn54524(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var k, z, f, a, g, l, d, A, h, n, o, b, j, q, c, r i
	var s, t, w, B, x, y i
	k = 3
	z = *I(p.Add(e, base.MemoryEA(m, v(u(l0)), 4, 4)))
	switch z + k {
	case 0, 2:
		y = k
		goto c
	default:
	}
	f = *I(p.Add(e, u(l0)))
	a = *I(p.Add(e, base.MemoryEA(m, v(u(f)), 12, 4)))
	if l1 != 0 {
		goto d
	}
	g = 5
e:
	if a != 0 {
		d = g
		goto a
	}
	t = 0
	w = g
f:
	B = *I(p.Add(e, base.MemoryEA(m, v(u(f)), 20, 4)))
	if B != 0 {
		goto g
	}
	x = 0
h:
	y = x + w
c:
	return y
a:
	A = *I(p.Add(e, v(u(f))+4))
	h = A
	n = d
	o = a
i:
	b = *I(p.Add(e, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = 2
	if l1 == 0 {
		c = j
		goto b
	}
	if 128 <= u(b) {
		goto j
	}
	c = 1
b:
	r = b + n + c
	s = o + -1
	if s != 0 {
		h = h + 4
		n = r
		o = s
		goto i
	}
	t = i(u(a+7) >> 3)
	w = r
	goto f
k:
	if u(a) < 16384 {
		d = 5
		goto a
	}
	if u(a) < 2097152 {
		d = 6
		goto a
	}
	if u(a) < 268435456 {
		d = 7
		goto a
	}
	if 4294966271 < u(a) {
		d = 5
		goto a
	}
	if 4294836223 < u(a) {
		d = 6
		goto a
	}
	if 4278190079 < u(a) {
		goto l
	}
	l = 8
m:
	d = l
	goto a
d:
	if 128 <= u(a) {
		goto k
	}
	g = 4
	goto e
l:
	l = 7
	goto m
j:
	if u(b) < 16384 {
		c = j
		goto b
	}
	if !(2097152 <= u(b)) {
		c = 3
		goto b
	}
	if !(268435456 <= u(b)) {
		c = 4
		goto b
	}
	if 4294966271 < u(b) {
		c = j
		goto b
	}
	if 4294836223 < u(b) {
		c = 3
		goto b
	}
	if 4278190079 < u(b) {
		goto n
	}
	q = 5
o:
	c = q
	goto b
n:
	q = 4
	goto o
g:
	x = t
	goto h
}
func Fn54802(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, d, B, C, e, c, f, D, l, n, o, E, q, r i
	var F, G, H, K, g, h, L, N, s, t, w, x, y, O, P, Q i
	var R, S, T, V, W i
	var X j
	_ = V
	z = m.G0
	b = z - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 5336
	*I(p.Add(a, v(u(b))+8)) = 505868
	X = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = X
	Fn52839(m, l0+176, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4)))
	if d == 0 {
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if B == 0 {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	e = d
	c = C
	f = 0
c:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	l = *I(p.Add(a, v(u(e))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(c) < u(n) {
		g = c
		goto d
	}
	o = *I(p.Add(a, u(l1)))
	E = *I(p.Add(a, v(u(l1))+4))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	r = n << 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	G = m.T0[F].(func(*base.Module, i, i, i, i) i)(m, o, E, q*c, q*r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+12)) = r
	*I(p.Add(a, v(u(l1))+4)) = G
	K = *I(p.Add(a, v(u(l1))+8))
	g = K
d:
	if l == 0 {
		s = g
		goto e
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if h == 0 {
		goto f
	}
	L = *I(p.Add(a, v(u(l1))+4))
	base.MemoryCopy(m, L+h*g, l+D*f, h)
f:
	N = *I(p.Add(a, v(u(l1))+8))
	s = N
e:
	t = 1
	w = s + t
	*I(p.Add(a, v(u(l1))+8)) = w
	x = f + t
	y = *I(p.Add(a, v(u(l0))+240))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if u(x) < u(O) {
		e = y
		c = w
		f = x
		goto c
	}
b:
	P = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(176), 4))), u(P))
	Q = base.AtomicLoad32_8u(m, l0, i(204))
	if Q != 1 {
		goto g
	}
	R = 0
	base.AtomicStore32_8(m, l0, i(204), R)
	S = *I(p.Add(a, v(u(l0))+180))
	Fn57688(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	V = 0
	W = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[36])) = W + 1
g:
	m.G0 = b + 16
	return
a:
	return
}
func Fn54862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, d, e, f, n, o, q, r, c, s, t, w, x, y, z i
	var A, B, C, g, h, D, E, F, G, H, K i
	var k, L j
	_, _ = n, q
	l = m.G0
	b = l - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if d == 0 {
		goto b
	}
	Fn9058(m, d)
	a = m.M
	e = 0
	*I(p.Add(a, v(u(l0))+4)) = e
	*I(p.Add(a, v(u(l0))+56)) = e
b:
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = f
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = f
	*J(p.Add(a, u(b))) = k
	if l1 == 0 {
		goto c
	}
	n = Fn7951(m, b+16, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	if l2 == 0 {
		goto d
	}
	q = Fn7951(m, b, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	c = Fn53440(m, b+16, b, l3, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+56)) = c
	if c == 0 {
		goto e
	}
	C = Fn9478(m, c)
	a = m.M
	g = Fn9485(m, c, 47, C+1)
	a = m.M
	if g != 0 {
		goto f
	}
	h = c
g:
	*I(p.Add(a, v(u(l0))+4)) = h
e:
	D = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < D {
		goto h
	}
	E = *I(p.Add(a, u(b)))
	F = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
h:
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < G {
		goto i
	}
	H = *I(p.Add(a, v(u(b))+16))
	K = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, H, K&2147483647)
	a = m.M
i:
	m.G0 = b + 32
	return
a:
	t = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < w {
		goto j
	}
	x = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
j:
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < z {
		goto k
	}
	A = *I(p.Add(a, v(u(b))+16))
	B = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, A, B&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	return
f:
	h = g + 1
	goto g
}
func Fn55079(m *base.Module) {
	a := m.M
	var g, c, h, f, l, n, o, d, q, r, s, t, w, x, y, z i
	var A, C, D, E, F, G, H, K, L, N, O i
	var e, P, Q, R j
	_, _, _, _, _, _ = r, w, G, K, N, Q
	g = m.G0
	c = g - 272
	m.G0 = c
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 8))) = e
	base.MemoryFill(m, c+216, i(0), i(52))
	*I(p.Add(a, v(u(c))+200)) = -1
	*J(p.Add(a, v(u(c))+168)) = 9223372036854775807
	h = 0
	*B(p.Add(a, v(u(c))+167)) = b(h)
	f = 1
c:
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18408980, 4)))
	n = Fn55132(m, l, f&1, c+176, c+168, c+167)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	d = Fn52838(m, c+12, 3, 11838)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150376
	r = Fn9639(m, d+4, 225284, 20)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	K = Fn59015(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = Fn54977(m, c+176)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	m.G0 = c + 272
	return
a:
	F = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	G = Fn54977(m, c+176)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
b:
	return
d:
	y = i(*B(p.Add(a, v(u(c))+167)))
	if y != 1 {
		f = 0
		goto c
	}
	z = *I(p.Add(a, k[40]))
	Fn57679(m, z, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = 0
	D = *I(p.Add(a, k[40]))
	Q = Fn57690(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = C
	goto c
e:
	t = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = Fn59015(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
}
func Fn55080(m *base.Module) int32 {
	a := m.M
	var x, c, y, z, A, C, D, E, F, G, H, J, K, L, e, N i
	var O, P, Q, R, S, T, V, W, h, d, X, n, Y, g, j, l i
	var o, q, Z, aa, ab, ac, f, r, ad, s, ae, t, af, w i
	_, _, _, _ = H, K, S, aa
	x = m.G0
	c = x - 160
	m.G0 = c
	y = Fn57588(m, 11158448, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto e
	}
	A = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18514992, 4)))
	Fn54945(m, c+16, C, A, 23327)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *I(p.Add(a, k[41]))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, k[41])) = G
	*I(p.Add(a, v(u(c))+16)) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = F
	H = Fn8033(m, c+156)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn54681(m, 18514628, c+20)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(c))+24))
	if e == 0 {
		goto b
	}
	N = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(-1))))
	if N != 0 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	m.T0[P].(func(*base.Module, i))(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn7929(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	S = Fn8033(m, c+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn59063(m, 18514624)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = 0
f:
	m.G0 = c + 160
	return w
e:
	W = m.G4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	d = c + 16
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(X)
	n = h + -120
	if 89 < u(n) {
		goto g
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2)), 11141184, 4)))
	g = d
	j = Y
	l = 127
h:
	if l == 0 {
		goto i
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(o)
	q = 1
	if o != 0 {
		g = g + q
		j = j + q
		l = l + -1
		goto h
	}
c:
	ab = i(*B(p.Add(a, u(d))))
	if ab == 0 {
		goto j
	}
	ac = Fn9471(m, d, 276951)
	a = m.M
	if ac != 0 {
		goto d
	}
j:
	f = 0
k:
	r = d + f
	if 127 == f {
		goto l
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[35]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(ad)
	s = f + 1
	if s != 14 {
		f = s
		goto k
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	*I(p.Add(a, v(u(c))+4)) = h
	*I(p.Add(a, u(c))) = 11158448
	t = 1004
	Fn52178(m, t, 0, c)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		w = t
		goto f
	}
a:
	return 0
g:
	aa = Fn9475(m, h, d, 128)
	a = m.M
	goto c
i:
	Z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(Z)
	goto c
l:
	ae = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(ae)
	goto d
}
func Fn55464(m *base.Module, l0 int32) {
	a := m.M
	var l, c, n, o, f, b, q, r, s, t, w, x, g, y, z, d i
	var A, h, B, C, D, E, e, F, G, H, J, K, L, N, O, P i
	var Q, R, k, T, U, V, W, X, Y i
	var Z, aa j
	_, _, _, _, _, _, _ = B, G, K, O, Q, V, X
	l = m.G0
	c = l - 352
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if o < 0 {
		goto e
	}
	f = l0
f:
	b = Fn55485(m, c+164, f, 16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	if r == 0 {
		goto g
	}
	s = Fn8160(m, b+4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		goto c
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+-12)), 0, 4)))
	g = b + x
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	Fn8069(m, g, y|4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
c:
	k = *I(p.Add(a, base.MemoryEA(m, 0, 9687840, 4)))
	*I(p.Add(a, u(b))) = k
	T = *I(p.Add(a, base.MemoryEA(m, v(u(k+-12)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, 12, 9687840, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+T)), 0, 4))) = U
	V = Fn8158(m, b+4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn8075(m, b+104)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.G0 = c + 352
	return
h:
	Q = Fn59015(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
b:
	N = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = Fn24842(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
a:
	return
g:
	d = Fn52838(m, c+12, 1, 11976)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150416
	h = d + 4
	B = Fn9639(m, h, 1549372, 22)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	D = *I(p.Add(a, u(l0)))
	E = i(*S(p.Add(a, v(u(l0))+11)))
	if E < 0 {
		goto i
	}
	e = l0
j:
	F = Fn9478(m, e)
	a = m.M
	G = Fn9639(m, h, e, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	goto h
e:
	f = n
	goto f
d:
	J = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	K = Fn59015(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	{
		m.ExcTag = u(J)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto b
i:
	e = D
	goto j
}
func Fn55552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, n, b, o, f, g, c, q, h, r, d, s, l, t, w, x i
	var y, z, A, B, C, D, E, F, G, H, K, L, N, O i
	var P, Q j
	_, _, _, _ = w, D, K, N
	e = 0
	n = m.G0
	b = n - 176
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4))) = e
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18409556, 4)))
	f = e
	g = 1
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o+f<<2)), 0, 4)))
	if c == 0 {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if q == 1 {
		goto f
	}
e:
	h = 1
	if g&h != 0 {
		f = h
		g = 0
		goto d
	}
b:
	N = Fn55545(m, b+172)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	m.G0 = b + 176
	return
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4)))
	*I(p.Add(a, v(u(c))+168)) = r + 1
	*I(p.Add(a, v(u(b))+172)) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 6952, 4)))
	if d == 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	if l3 == s {
		goto g
	}
	l = Fn52838(m, b+20, 1, 11974)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 11150416
	w = Fn59015(m, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	y = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(32), 4))), u(y))
	z = base.AtomicLoad32_8u(m, l0, i(60))
	if z != 1 {
		goto h
	}
	A = 0
	base.AtomicStore32_8(m, l0, i(60), A)
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Fn57688(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[36])) = E + 1
h:
	Fn55638(m, d, l1, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+16)) = 638
	*I(p.Add(a, v(u(b))+12)) = 514833
	P = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(b))) = P
	Fn52839(m, l0+32, b)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto b
	}
a:
	H = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = Fn55545(m, b+172)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
c:
	return
}
func Fn55735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, e, c, w, x, d, k, y, z, A, C, D, E, F, G, H i
	var K, f, L, N, O, P, Q, R, S, T, g, U, W, X, l, Y i
	var n, Z, o, q, aa, ab, r, s, h i
	var ac, ad, ae j
	_, _, _ = N, Q, S
	t = m.G0
	e = t - 160
	m.G0 = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	k = base.AtomicLoad32_8u(m, d, i(86))
	if x != 1 {
		goto f
	}
	if k == 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	ad = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(32), 8)))))
	if v(ad) < v(ac) {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if A != 1 {
		goto b
	}
	C = base.AtomicLoad32_8u(m, d, i(40))
	if C == 0 {
		goto b
	}
c:
	F = base.AtomicLoad32_8u(m, d, i(86))
	if F != 1 {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	Fn57688(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
g:
	K = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(K)
	if l1 == 0 {
		goto d
	}
	f = Fn52838(m, e+8, 3, 11975)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150376
	N = Fn9639(m, f+4, 490788, 29)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto h
	}
	S = Fn59015(m, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 1))))
	if W != 0 {
		goto d
	}
	X = *I(p.Add(a, v(u(g))+8))
	l = m.T0[X].(func(*base.Module, i) i)(m, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if l != 0 {
		h = l
		goto e
	}
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = Z + 1
	*I(p.Add(a, u(n))) = o
	if 15 < u(o) {
		goto i
	}
	q = 0
j:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	if ab != 0 {
		goto k
	}
	r = 0
l:
	h = r
e:
	m.G0 = e + 160
	return h
b:
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(s)
	h = s
	goto e
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if E == k {
		goto b
	}
	goto c
a:
	return 0
h:
	P = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Q = Fn59015(m, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto a
i:
	q = 3024
	goto j
k:
	r = q
	goto l
}
func Fn55835(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, e, o, z, q, d, c, r, G, A, C, H, D, s, J, K i
	var L, h, N, j, O, t, P, w, Q, R, S, l, T, U, x, V i
	var W, f, g, n, y, E i
	_ = V
	F = m.G0
	e = F - 16
	m.G0 = e
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if o != 0 {
		goto d
	}
	z = 0
	n = z
	y = z
c:
	m.G0 = e + 16
	if n != 0 {
		goto e
	}
	E = y
f:
	return E
d:
	q = 0
	d = q
	c = q
	r = q
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	A = *I(p.Add(a, u(l1)))
	C = Fn52889(m, G, A+r, A+o, e+4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if C == 0 {
		n = d
		y = c
		goto c
	}
	D = C + r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if s == 0 {
		f = d
		g = c
		goto b
	}
	J = 0
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18408204, 4)))
	if base.B2i32(c != J)&base.B2i32(u(s) < u(K)) != 0 {
		f = d
		g = c
		goto b
	}
	L = *I(p.Add(a, k[42]))
	if u(L) < u(s) {
		f = d
		g = c
		goto b
	}
	h = Fn9060(m, 1, 56)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 2
	j = *I(p.Add(a, v(u(e))+8))
	O = *I(p.Add(a, v(u(e))+4))
	t = Fn9055(m, 8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	w = Fn9055(m, j+1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = j
	*I(p.Add(a, u(t))) = w
	if j == 0 {
		goto h
	}
	base.MemoryCopy(m, w, O, j)
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = t
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w+j)), 0, 1))) = b(R)
	Fn55834(m, l0, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
	f = d
	g = h
b:
	if u(D) < u(o) {
		d = f
		c = g
		r = D
		goto g
	}
	n = f
	y = g
	goto c
a:
	return 0
i:
	if d != 0 {
		x = d
		goto j
	}
	l = Fn9060(m, 1, 56)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4))) = c
	*I(p.Add(a, u(l))) = 5
	*I(p.Add(a, v(u(l))+24)) = c
	Fn55834(m, l0, l)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = l
j:
	V = Fn55836(m, x, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = x
	g = c
	goto b
e:
	E = n
	goto f
}
func Fn56409(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, J, l, e, n, o, q, r, K, s, d, t, w, x, y i
	var L, f, g, N, c, z, O, P, h, A, B, C, j, D, E, F i
	var Q, R, T, U i
	_ = R
	G = m.G0
	b = G - 32
	m.G0 = b
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if J == 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(l0))+28))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	n = 24
	o = 65280
	q = 8
	if e<<(uint(n)%32)|e&o<<(uint(q)%32)|(i(u(e)>>(uint(q)%32))&o|i(u(e)>>(uint(n)%32))) != -1 {
		goto d
	}
	r = 0
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 42, 1))))
	if K < r {
		goto e
	}
	s = 101
f:
	d = l + s
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	w = 8
	x = t<<(uint(w)%32) | i(u(t)>>(uint(w)%32))
	y = x & 65535
	L = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	g = d & (L - f)
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 42, 1))))
	if N <= -1 {
		goto g
	}
	c = y
b:
	if u(f) <= u(c) {
		goto h
	}
	if c != 0 {
		goto i
	}
	z = 0
j:
	Fn54480(m, z, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	return
h:
	h = *I(p.Add(a, v(u(g))+34))
	A = 24
	B = 65280
	C = 8
	j = *I(p.Add(a, v(u(g))+4))
	D = 24
	E = 65280
	F = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = j<<(uint(D)%32) | j&E<<(uint(F)%32) | (i(u(j)>>(uint(F)%32))&E | i(u(j)>>(uint(D)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h<<(uint(A)%32) | h&B<<(uint(C)%32) | (i(u(h)>>(uint(C)%32))&B | i(u(h)>>(uint(A)%32)))
	*I(p.Add(a, u(b))) = c
	*I(p.Add(a, v(u(b))+8)) = d
	*I(p.Add(a, v(u(b))+4)) = (f + -1) & d
	Q = *I(p.Add(a, k[43]))
	R = Fn9386(m, Q, 1557723, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 869645, 518209, 1927)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	s = 99
	goto f
g:
	if x&65535 == 0 {
		c = r
		goto b
	}
	c = (f + -1) & (d + y)
	goto b
i:
	z = g + c
	goto j
a:
	return
}
func Fn56419(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, b, A, j, d, e, B, k, C, l, D, E, n, f, o, g i
	var q, r, F, G, h, H, s, J, K, L, N, t, w, O, x, y i
	var P, Q, R, S, c i
	z = m.G0
	b = z - 32
	m.G0 = b
	Fn56420(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if d != e {
		goto d
	}
	c = 10
b:
	m.G0 = b + 32
	return c
a:
	return 0
d:
	if l1 == 0 {
		n = e
		f = d
		goto e
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = B
	k = 1
	Fn56421(m, d, e, b+28, 62-base.I32_clz((e-d)>>2)<<(uint(k)%32), k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	n = E
	f = D
e:
	if u(n-f) < 5 {
		goto c
	}
	o = 1
	g = 4
	q = f
f:
	r = q + g
	F = *I(p.Add(a, base.MemoryEA(m, v(u(r+-4)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	h = Fn56422(m, F, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if h == 10 {
		goto g
	}
	s = 19
	if h != s {
		goto h
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = K
	*I(p.Add(a, v(u(b))+16)) = 9359917
	Fn52178(m, 1586, 0, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = s
	goto b
c:
	y = Fn56423(m, l0, b+28)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if y != 10 {
		c = y
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	R = Fn56424(m, l0, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = R
	goto b
g:
	t = o + 1
	w = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	x = *I(p.Add(a, u(w)))
	if u(t) < u((O-x)>>2) {
		o = t
		g = g + 4
		q = x
		goto f
	}
	goto c
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9359917
	Fn52178(m, 4133, 0, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = h
	goto b
}
func Fn56437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, e, f, g, h, j, c, k, l, n, o, q, r, s, t, w i
	var b, x, y, z, A, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q, R, S, T, U, V, W, X i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = Fn56411(m, l4, d, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, u(l1)))
	c = Fn56411(m, l4, h, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	if c == 0 {
		goto b
	}
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = n
	*I(p.Add(a, u(l2))) = l
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, u(l0)))
	r = Fn56411(m, l4, o, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = w
	*I(p.Add(a, u(l1))) = t
b:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	F = *I(p.Add(a, u(l2)))
	G = Fn56411(m, l4, E, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto c
	}
	J = *I(p.Add(a, u(l2)))
	K = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = K
	*I(p.Add(a, u(l3))) = J
	L = *I(p.Add(a, u(l2)))
	N = *I(p.Add(a, u(l1)))
	O = Fn56411(m, l4, L, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = *I(p.Add(a, u(l1)))
	R = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = R
	*I(p.Add(a, u(l2))) = Q
	S = *I(p.Add(a, u(l1)))
	T = *I(p.Add(a, u(l0)))
	U = Fn56411(m, l4, S, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto c
	}
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = X
	*I(p.Add(a, u(l1))) = W
c:
	return
a:
	return
d:
	b = *I(p.Add(a, u(l0)))
	if c != 0 {
		x = *I(p.Add(a, u(l2)))
		*I(p.Add(a, u(l0))) = x
		*I(p.Add(a, u(l2))) = b
		goto b
	}
	y = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = y
	*I(p.Add(a, u(l1))) = b
	z = *I(p.Add(a, u(l2)))
	A = Fn56411(m, l4, z, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	C = *I(p.Add(a, u(l1)))
	D = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = D
	*I(p.Add(a, u(l2))) = C
	goto b
}
func Fn56600(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, A, b, o, C, D, E, e, F, q, r, G, c, f, s, g i
	var t, w, x, h, d, H, J, y, K, z, L, N, j, O, k, l i
	_ = H
	n = 0
	A = m.G0
	b = A - 16
	m.G0 = b
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-3)), 0, 1))))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-4)), 0, 1))))
	D = Fn57956(m, n, l0, 3, b+4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = 0
	Fn56601(m, l0, e, e, b, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = 8
	r = C << (uint(q) % 32)
	if (o|r)&2046 == q {
		l = n
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	c = l0 + D + G
	f = 5 - i(u(r+o)>>1)&1023
c:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+1)), 0, 1))))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if base.I32_extend8_s(g) < 0 {
		goto d
	}
	t = s
e:
	w = t | g&64<<8
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))))
	if x < 0 {
		goto f
	}
	h = w
g:
	d = g & 63
	H = base.B2i32(u(d) < 6)
	if u(d) < 6 {
		goto h
	}
	if 1 < u(d+-12) {
		j = h
		goto i
	}
h:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+5)), 0, 1))))
	y = x<<8&32512 | J
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18407348, 4)))
	if y != 0 {
		goto j
	}
	z = K
k:
	L = Fn54297(m, h, z)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = L
i:
	if u(d) < 6 {
		goto l
	}
	if 1 < u(d+-12) {
		goto m
	}
l:
	Fn52803(m, i(u(j)>>16), b+12, b+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
m:
	k = i(u(j&16384) >> 14)
	if k != 0 {
		l = k
		goto b
	}
	if f != 0 {
		c = c + 6
		f = f + 1
		goto c
	}
	l = k
b:
	m.G0 = b + 16
	return l
a:
	return 0
d:
	t = s | 1024
	goto e
f:
	h = w | 256
	goto g
j:
	z = y
	goto k
}
func Fn56607(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, N, c, l, o, e, q, O, P, f, r, s, t, Q, w, x i
	var y, z, g, R, d, A, C, D, h, E, F, G, j, J, K, L i
	var T, U, V, W i
	_ = U
	n = 0
	N = m.G0
	c = N - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))) = b(n)
	l = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	o = l + -1
	e = *I(p.Add(a, v(u(l0))+8))
	q = o & e
	if q&-5 != 112 {
		goto c
	}
	O = *I(p.Add(a, v(u(l0))+16))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 184, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	r = 24
	s = 65280
	t = 8
	if f<<(uint(r)%32)|f&s<<(uint(t)%32)|(i(u(f)>>(uint(t)%32))&s|i(u(f)>>(uint(r)%32))) == -1 {
		D = n
		goto d
	}
	Fn54336(m, l0, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	D = 1
d:
	m.G0 = c + 32
	return D
f:
	h = *I(p.Add(a, v(u(g))+34))
	E = 24
	F = 65280
	G = 8
	j = *I(p.Add(a, v(u(g))+4))
	J = 24
	K = 65280
	L = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = j<<(uint(J)%32) | j&K<<(uint(L)%32) | (i(u(j)>>(uint(L)%32))&K | i(u(j)>>(uint(J)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = h<<(uint(E)%32) | h&F<<(uint(G)%32) | (i(u(h)>>(uint(G)%32))&F | i(u(h)>>(uint(E)%32)))
	*I(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, v(u(c))+4)) = q
	*I(p.Add(a, u(c))) = d
	T = *I(p.Add(a, k[43]))
	U = Fn9386(m, T, 1557723, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+-2)), 0, 2))))
	x = 8
	y = w<<(uint(x)%32) | i(u(w)>>(uint(x)%32))
	z = y & 65535
	g = (0 - l) & e
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 42, 1))))
	if -1 < R {
		d = z
		goto b
	}
	if y&65535 != 0 {
		goto g
	}
	d = 0
b:
	if u(l) <= u(d) {
		goto f
	}
	A = 0
	*B(p.Add(a, v(u(l0))+92)) = b(A)
	if d != 0 {
		goto h
	}
	C = A
i:
	*I(p.Add(a, v(u(l0))+8)) = C
	goto e
a:
	return 0
g:
	d = o & (e + z)
	goto b
h:
	C = g + d
	goto i
}
func Fn56615(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, F, G, J, K, L, N, b, q, r, s, c, t, w, x, y i
	var z, g, h, A, k, l, n, d, o, C, e, O, P, Q, R, D i
	var f, S i
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 48, 1))))
	if F&1 == 0 {
		goto f
	}
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	K = i(*H(p.Add(a, v(u(l1))+2)))
	L = Fn57935(m, l0, G&7, J, K, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	return L
f:
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))))
	if b != 0 {
		goto g
	}
	q = 0
	d = q
	o = q
c:
	C = b << (uint(base.B2i32(127 < u(d))|o) % 32)
	e = i(j(C) + j(i(6)))
	O = i(*B(p.Add(a, u(l1))))
	if O&3 != 0 {
		f = e
		goto a
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if P&64 == 0 {
		f = e
		goto a
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if Q&6 == 0 {
		f = e
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+40))
	if u(i(u(R)>>10)&1023) <= u(b) {
		goto h
	}
	D = e
i:
	f = D
a:
	return f + d
b:
	return 0
d:
	Fn58989(m, 0, 501469, 476)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	s = 0
	c = r + 16
	t = b
j:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 4)))
	if w != -1 {
		g = w
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	y = x & 255
	if 16 < u(y) {
		goto d
	}
	z = i(1) << (uint(y) % 32)
	if z&42828 == 0 {
		goto k
	}
	g = i(u(x)>>8) & 65535
e:
	h = g + s
	A = t + -1
	if A != 0 {
		s = h
		c = c + 20
		t = A
		goto j
	}
	k = r + 4
	l = b + -1
l:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if n != 0 {
		d = h
		o = n
		goto c
	}
	if l != 0 {
		k = k + 20
		l = l + -1
		goto l
	}
	d = h
	o = n
	goto c
k:
	if z&88114 == 0 {
		goto d
	}
	g = 0
	goto e
h:
	D = i(j(C) + j(i(7)))
	goto i
}
func Fn56734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var z, b, A, h, B, C, D, E, F, G, H, K, L, N, d, k i
	var l, n, O, P, o, q, Q, r, R, s, S, T, e, t, w, x i
	var f, c, U, V, g, W, X, y i
	var Y j
	z = m.G0
	b = z - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l5
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = A
	h = Fn56755(m, b+4, l5, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 184, 4)))
	E = *I(p.Add(a, v(u(b))+4))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 184, 4)))
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	Fn56715(m, b+4, Y)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(b))+4))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 184, 4)))
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 184, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 54, 4)))
	k = 24
	l = 65280
	n = 8
	O = *I(p.Add(a, v(u(b))+8))
	Fn57541(m, K+39, d<<(uint(k)%32)|d&l<<(uint(n)%32)|(i(u(d)>>(uint(n)%32))&l|i(u(d)>>(uint(k)%32))), 4, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = F + 49
	q = D + 696
	Fn57543(m, o, q, l2, l5)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = o + l2
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	S = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 184, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 54, 4)))
	t = 24
	w = 65280
	x = 8
	f = e<<(uint(t)%32) | e&w<<(uint(x)%32) | (i(u(e)>>(uint(x)%32))&w | i(u(e)>>(uint(t)%32))) - l2
	if u(s) < u(f) {
		goto c
	}
	c = f
d:
	Fn57543(m, r, R, c, l5)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l3))) = V + c
	g = *I(p.Add(a, u(l4)))
	if u(f) <= u(g) {
		y = g
		goto e
	}
	Fn57543(m, r+c, q+l2+c, f-g, l5)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, u(l4)))
	y = X
e:
	*I(p.Add(a, u(l4))) = y - c
b:
	m.G0 = b + 16
	return h
a:
	return 0
c:
	c = s
	goto d
}
func Fn56735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, s, c, t, w, f, x, y, z, A, B, C, D, E, F i
	var G, K, d, g, L, N, O, k, P, Q, l, R, S, T, U, e i
	var n, V, W, X, o, Y, Z, aa, ab, ac, q i
	var ad j
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = Fn56804(m, s, l1, -1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = c
	if c != 0 {
		goto b
	}
	q = 0
c:
	m.G0 = b + 16
	return q
a:
	return 0
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	f = 24
	x = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, w+f, f, 2, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 184, 4)))
	B = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, A+38, 0, 1, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 184, 4)))
	F = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, E+54, 0, 4, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	K = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 184, 4)))
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 58, 4))) = g
	*H(p.Add(a, base.MemoryEA(m, v(u(d+62)), 0, 2))) = h(g)
	L = *I(p.Add(a, v(u(l0))+4))
	Fn57544(m, d+58, 6, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 184, 4)))
	P = *I(p.Add(a, v(u(l0))+4))
	Fn56736(m, k+64, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = k + 80
	R = *I(p.Add(a, v(u(l0))+4))
	Fn56736(m, l, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, u(l0)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 184, 4)))
	e = 96
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	ad = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, v(u(b))+4)) = ad
	n = U + e
	*I(p.Add(a, u(b))) = n
	Fn56737(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(l0))+4))
	Fn54500(m, l, n, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = e + 60
	if o != 696 {
		e = o
		goto d
	}
	Y = *I(p.Add(a, u(l0)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 184, 4)))
	aa = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, Z+12, -1, 4, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, u(l0)))
	q = ac
	goto c
}
func Fn57477(m *base.Module) {
	a := m.M
	var B, c, l, n, o, q, e, f, r, C, h, s, D, t, E, F i
	var w, b, x, G, y, H, d, K, L, g, N, O, P, z, Q, R i
	var A j
	_ = O
	B = m.G0
	c = B - 176
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18416396, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 164, 4)))
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, v(u(l))+160))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if q == 0 {
		b = o
		goto c
	}
	e = q
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if f == 0 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	Fn59059(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	h = r
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	Fn59057(m, f, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if s != 0 {
		h = s
		goto g
	}
f:
	*I(p.Add(a, v(u(e))+12)) = 0
e:
	t = *I(p.Add(a, u(e)))
	if t != 0 {
		e = t
		goto d
	}
	E = 0
	F = *I(p.Add(a, k[44]))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 160, 4)))
	if w == E {
		goto h
	}
	b = w
c:
	x = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn57495(m, b, G)
	a = m.M
	y = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = x
	if y == x {
		goto i
	}
	H = *I(p.Add(a, v(u(b))+4))
	Fn9018(m, y, H<<2)
	a = m.M
i:
	Fn9058(m, b)
	a = m.M
h:
	d = Fn9055(m, 20)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if d != 0 {
		A = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = A
		*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = A
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = 1065353216
		L = *I(p.Add(a, k[44]))
		*I(p.Add(a, base.MemoryEA(m, v(u(L)), 160, 4))) = d
		m.G0 = c + 176
		return
	}
	z = Fn9036(m, 4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = 9706628
	Fn9040(m, z, 9706744, 3542)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.I64_extend_i32_u(n)
	g = Fn53203(m, c+16, 1, 12524, c+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 156, 4))) = 598
	*I(p.Add(a, v(u(g))+152)) = 503985
	*I(p.Add(a, u(g))) = 11200404
	O = Fn59017(m, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn57840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, o, h, j, b, q, r, s, t, k, w, x, y, e, f, g i
	var z, A, B, C, D, E, F, G, H, J, K, l, n, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4)))
	if u(d+-341) < 4 {
		goto e
	}
	if u(d+-60) < 3 {
		goto e
	}
	if 2 <= u(d+-268) {
		goto g
	}
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 68, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(o+l4*424)), 0, 4)))
	if l0 != 1 {
		goto h
	}
	if u(d+-341) < 2 {
		goto b
	}
	if d == 61 {
		goto b
	}
	c = 0
a:
	return c
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = n
	c = l
	goto a
i:
	K = *I(p.Add(a, v(u(l2))+36))
	l = k
	n = K
	goto f
g:
	Fn58989(m, 1446761, 504821, 158)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if q != 14 {
		e = b
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	if r != 96 {
		e = b
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4)))
	if s != h {
		e = b
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	if t != l1 {
		e = b
		goto d
	}
	k = *I(p.Add(a, v(u(b))+8))
	w = Fn57841(m, k, l3, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if w != 0 {
		goto i
	}
	y = *I(p.Add(a, v(u(l2))+44))
	e = y
d:
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if z != 14 {
		c = f
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 68, 4)))
	if A != 96 {
		c = f
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 4)))
	if B != h {
		c = f
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 84, 4)))
	if C != l1 {
		c = f
		goto a
	}
	D = Fn57841(m, e, l3, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if D == 0 {
		c = f
		goto a
	}
	F = *I(p.Add(a, v(u(l2))+36))
	G = Fn57838(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	l = e
	n = G
	goto f
h:
	j = 0
	switch d + -60 {
	case 0, 2:
		goto b
	case 1:
		c = j
		goto a
	default:
	}
	if u(d+-342) < 2 {
		goto b
	}
	if 1 < u(d+-268) {
		c = j
		goto a
	}
	goto b
c:
	return 0
}
func Fn58036(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, q, r, s, t, f, w, x, y, z, A, C, D, E, F i
	var g, l, G, K, L, N, d, O, P, e, Q, n, R, S, T, V i
	var W, X, Y, Z j
	_ = T
	o = m.G0
	c = o - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 677
	*I(p.Add(a, v(u(c))+8)) = 506572
	W = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = W
	Fn52839(m, 18514244, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18514276, 4)))
	Fn9420(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	f = *I(p.Add(a, k[45]))
	w = Fn9383(m, f)
	a = m.M
	x = Fn9401(m, f)
	a = m.M
	y = Fn9100(m, w, base.I64_extend_i32_s(x))
	a = m.M
	if base.B2i32(y == t) == 0 {
		goto b
	}
	z = *I(p.Add(a, k[45]))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	Fn59010(m, z, l0, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	E = *I(p.Add(a, k[45]))
	Fn53956(m, E, l0, l1, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 492, 4)))
	l = *I(p.Add(a, k[45]))
	Fn9420(m, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	K = Fn9393(m, g, 1, 255, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g+K)), 0, 1))) = b(N)
c:
	e = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18514244), 4))), u(e))
	Q = base.AtomicLoad32_8u(m, e, i(18514272))
	if Q != 1 {
		goto d
	}
	n = 0
	base.AtomicStore32_8(m, n, i(18514272), n)
	R = *I(p.Add(a, k[46]))
	Fn57688(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 0
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[36])) = V + 1
d:
	m.G0 = c + 16
	return
a:
	return
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 492, 4)))
	O = 0
	X = *J(p.Add(a, k[47]))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = X
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 26, 1))) = b(O)
	P = i(*H(p.Add(a, k[48])))
	*H(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 2))) = h(P)
	Y = *J(p.Add(a, k[49]))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = Y
	Z = *J(p.Add(a, k[50]))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = Z
	goto c
}
func Fn58097(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, D, r, E, F, G, K, s, L, e, t, f, w, g, x, k i
	var N, O, l, n, d, y, o, z, A, P, C, Q i
	var R, q j
	c = Fn58422(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = r
	*H(p.Add(a, v(u(c))+36)) = h(r)
	E = 1
	*B(p.Add(a, v(u(c))+38)) = b(E)
	F = Fn58098(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = l0
	*I(p.Add(a, v(u(c))+56)) = F
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	s = 1023
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	e = i(u(K)>>10)&s + L&s
	t = e * 96
	f = t + 36
	w = (t + 43) & 524264
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	R = j(*U(p.Add(a, v(u(g))+28)))
	if v(base.I64_extend_i32_u(w)+base.I64_extend_i32_u(x)) <= v(R) {
		l = g
		n = x
		goto b
	}
	k = Fn59052(m, l1, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if k == 0 {
		d = 0
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	l = k
	n = O
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4))) = n + w
	d = l + n
c:
	if f == 0 {
		goto d
	}
	base.MemoryFill(m, d, i(0), f)
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = d + 36
	*I(p.Add(a, v(u(d))+24)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = e
	y = 0
	*I(p.Add(a, v(u(d))+4)) = y
	*I(p.Add(a, u(d))) = l1
	if e == y {
		goto e
	}
	o = d + 124
	z = e
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = l1
	A = z + -1
	if A != 0 {
		o = o + 96
		z = A
		goto f
	}
e:
	*I(p.Add(a, v(u(d))+16)) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = d
	P = *I(p.Add(a, v(u(l0))+52))
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = q
	C = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 4))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = q
	*I(p.Add(a, v(u(c))+88)) = C
	Q = 1
	*B(p.Add(a, v(u(c))+84)) = b(Q)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = q
	*I(p.Add(a, v(u(c))+68)) = i(u(P)>>10) & 1023
	return c
a:
	return 0
}
func Fn58380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, o, q, r, s, t, w, h, c, x, k, e, y, z, A, C i
	var D, d i
	var f, g, l j
	_ = C
	n = l3
	o = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l1
	*J(p.Add(a, v(u(l0))+32)) = 4294967296
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 1))) = b(o)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = f
	q = i(*B(p.Add(a, v(u(l0))+17)))
	r = q & 252
	*B(p.Add(a, v(u(l0))+17)) = b(r)
	s = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = s & -536870912
	base.MemoryFill(m, l0+88, i(0), i(63))
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+160)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 8))) = g
	t = 1
	*B(p.Add(a, v(u(l0))+168)) = b(t)
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+180)), 0, 1))) = b(w)
	base.MemoryFill(m, l0+184, i(0), i(60))
	h = 0
	c = Fn59055(m, h, 256, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	k = c + 16
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = l
	e = c + 24
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = y
	*I(p.Add(a, u(k))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = c
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	A = z + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(A))
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 1))) = b(n)
	*I(p.Add(a, v(u(l0))+284)) = c
	C = Fn58381(m, l0+296, l1)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		d = 0
		*I(p.Add(a, v(u(l0))+228)) = d
		*B(p.Add(a, v(u(l0))+180)) = b(d)
		*I(p.Add(a, v(u(l0))+172)) = d
		*I(p.Add(a, v(u(l0))+4)) = l2
		*I(p.Add(a, u(l0))) = 10
		*I(p.Add(a, v(u(l0))+184)) = d
		*J(p.Add(a, v(u(l0))+236)) = 0
		*I(p.Add(a, v(u(l0))+164)) = d
		*I(p.Add(a, v(u(l0))+196)) = d
		return l0
	}
a:
	return 0
}
func Fn58512(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, r, s, c, e, l, t, w, f, n, x, d, y, g, o i
	var z, A, C, D, E, F, G, K, L, N i
	var O j
	_ = G
	q = m.G0
	b = q - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 930
	*I(p.Add(a, v(u(b))+8)) = 503904
	O = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = O
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18459480, 4)))
	Fn52839(m, r+44, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = *I(p.Add(a, k[51]))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	switch l0 + -1 {
	default:
	case 1:
		goto c
	case 2:
		d = e
		goto b
	}
	l = e + 80
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 1))))
	if t == 1 {
		goto d
	}
	d = l
b:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	if y == 1 {
		goto e
	}
	*I(p.Add(a, u(d))) = l0
	g = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))) = h(g)
	o = c + l0<<2
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 84, 4)))
	*I(p.Add(a, v(u(o))+84)) = z + g
	A = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(44), 4))), u(A))
	C = base.AtomicLoad32_8u(m, c, i(72))
	if C != g {
		goto f
	}
	D = 0
	base.AtomicStore32_8(m, c, i(72), D)
	E = *I(p.Add(a, v(u(c))+48))
	Fn57688(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[36])) = K + 1
f:
	m.G0 = b + 16
	return d
a:
	return 0
e:
	Fn58989(m, 381851, 503904, 954)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 557833, 503904, 946)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = e + 40
	goto b
d:
	w = *I(p.Add(a, v(u(c))+76))
	f = l
h:
	if u(e+w*40) <= u(f) {
		goto g
	}
	n = f + 40
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+44)), 0, 1))))
	if x != 0 {
		f = n
		goto h
	}
	d = n
	goto b
}
func Fn58583(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, y, z, A, B, C, D, c, h, g, E, l, d, n i
	var o, F, f, q, e, G, r, s, H, t, K, L, N, O, P, Q i
	var R j
	_, _ = B, P
	w = m.G0
	b = w - 32
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = Fn53374(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 88, 4)))
	if A == 5 {
		goto c
	}
	B = Fn58577(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 192
	*I(p.Add(a, v(u(b))+20)) = 339256
	R = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = R
	Fn52839(m, l0+16, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if h == c {
		d = h
		goto b
	}
	g = h
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if E == l1 {
		d = g
		goto b
	}
	l = *I(p.Add(a, v(u(g))+4))
	if l != c {
		g = l
		goto d
	}
	d = l
b:
	if d == c {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = n
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(c))+8)) = F + -1
	Fn9058(m, d)
	a = m.M
e:
	f = *I(p.Add(a, v(u(l0))+8))
	q = 1
	*I(p.Add(a, v(u(b))+24)) = q
	e = Fn58582(m, b+20, q, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = l1
	r = 0
	*I(p.Add(a, u(e))) = r
	*I(p.Add(a, v(u(e))+4)) = f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(e))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = e
	*I(p.Add(a, u(f))) = e
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	t = 1
	*I(p.Add(a, v(u(f))+8)) = H + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4))), u(r))
	K = base.AtomicLoad32_8u(m, l0, i(44))
	if K != t {
		goto f
	}
	L = 0
	base.AtomicStore32_8(m, l0, i(44), L)
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn57688(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[36])) = Q + 1
f:
	m.G0 = b + 32
	return
a:
	return
}
func Fn58706(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, R, c, g, h, w, x, S, y, j, T, z, A, l, B i
	var C, D, U, V, n, W, d, e, o, E, F, X, q, G, Y, H i
	var J, f, Z, aa, ab, K, L, r, N, O, P, Q, ac, ad, ae, af i
	var ag, b i
	_, _ = T, ab
	s = l0 + 50800016
	if u(s) < 50800000 {
		goto g
	}
	t = 1
	R = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if c == R {
		b = t
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	h = *I(p.Add(a, u(c)))
	if g != h {
		goto h
	}
	y = 0
i:
	if y == 0 {
		b = t
		goto a
	}
g:
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18516456, 4)))
	if j != 0 {
		goto j
	}
	T = 0
	z = *I(p.Add(a, k[52]))
	A = *I(p.Add(a, k[53]))
	if z == A {
		goto c
	}
	l = z
k:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	C = base.B2i32(B != l0)
	if B == l0 {
		b = C
		goto a
	}
	D = l + 4
	if D != A {
		l = D
		goto k
	}
	b = C
a:
	return b
c:
	return 1
h:
	w = Fn9494(m, h, l0, (g-h)>>2)
	a = m.M
	if w != 0 {
		goto l
	}
	x = g
m:
	S = *I(p.Add(a, v(u(c))+4))
	y = base.B2i32(x != S)
	goto i
l:
	x = w
	goto m
j:
	if l1 == 0 {
		n = j
		goto n
	}
	Fn52827(m, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *I(p.Add(a, k[54]))
	n = V
n:
	if 50799999 < u(s) {
		d = l0
		goto o
	}
	W = base.I32_rem_u_s(-17-l0, i(127))
	d = W + 1
o:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if e == o {
		goto d
	}
	E = d + -1
	if u((o-e)>>2) <= u(E) {
		goto p
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e+E<<2)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if X == d {
		J = F
		goto e
	}
p:
	q = e
q:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if Y == d {
		J = G
		goto e
	}
	H = q + 4
	if H == o {
		goto d
	}
	q = H
	goto q
b:
	return 0
r:
	if l1 != 0 {
		goto s
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	if Q != 0 {
		goto t
	}
	return 0
f:
	if f != 0 {
		goto r
	}
	if l1 == 0 {
		goto u
	}
	Z = *I(p.Add(a, k[54]))
	Fn52836(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
u:
	ab = 0
	K = *I(p.Add(a, k[52]))
	L = *I(p.Add(a, k[53]))
	if K == L {
		goto c
	}
	r = K
v:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	O = base.B2i32(N != l0)
	if N == l0 {
		b = O
		goto a
	}
	P = r + 4
	if P != L {
		r = P
		goto v
	}
	b = O
	goto a
d:
	f = 0
	goto f
e:
	f = J
	goto f
s:
	ad = Fn53145(m, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = *I(p.Add(a, k[54]))
	Fn52836(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	b = ad
	goto a
t:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4)))
	return base.B2i32(ac == 1)
}
func Fn59230(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, F, c, r, G, H, s, d, e, k, K, l, t, w, x, L i
	var N, n, O, b, y, z, P, f, o, g, A, Q, h, B, C, D i
	var E j
	q = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	r = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if q < G {
		goto d
	}
	E = 117440512
e:
	Fn60658(m, c, E, l1, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if s < 1 {
		goto f
	}
	d = q
	e = s
	k = 0
g:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(K+d)), 0, 4)))
	t = i(u(l) >> 24)
	if l&-33554432 == 469762048 {
		goto h
	}
	w = t + -6
	if 30 < u(w) {
		b = e
		goto a
	}
	if i(1)<<(uint(w)%32)&1107300993 == 0 {
		b = e
		goto a
	}
h:
	x = l & 16777215
	if x <= l1 {
		b = e
		goto a
	}
	L = Fn59225(m, l0, t, x+1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(c))+4))
	if n <= k {
		b = n
		goto a
	}
	O = *I(p.Add(a, v(u(c))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(O+d)), 0, 8))) = base.I64_extend_i32_s(L)
	b = n
a:
	y = k + 1
	if y < b {
		d = d + 8
		e = b
		k = y
		goto g
	}
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 356, 4)))
	if z < 1 {
		goto i
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 368, 4)))
	f = P
	o = 0
	g = z
j:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if A <= l1 {
		h = g
		goto c
	}
	if g <= o {
		h = g
		goto c
	}
	*I(p.Add(a, u(f))) = A + 1
	Q = *I(p.Add(a, v(u(l0))+356))
	h = Q
c:
	B = o + 1
	if B < h {
		f = f + 4
		o = B
		g = h
		goto j
	}
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 4)))
	if C <= l1 {
		goto k
	}
	*I(p.Add(a, v(u(l0))+376)) = C + 1
k:
	D = *I(p.Add(a, v(u(l0))+372))
	if D <= l1 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+372)) = D + 1
l:
	return
d:
	E = 0
	goto e
b:
	return
}
func Fn59660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, F, d, G, J, K, L, N, O, P, g, Q, r, e, R, s i
	var S, T, U, b, V, t, w, f, W, X, Y, Z, aa, ab, ac, j i
	var ad, l, n, c, x, ae, o, af, ag, y, z, ah, ai, A, aj, B i
	var ak, C, al, D, E, am, k i
	q = 0
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))))
	if l1 < F {
		k = q
		goto a
	}
	if l1&-1024 == 55296 {
		r = 1
		goto e
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 65535 < u(l1) {
		goto f
	}
	J = *I(p.Add(a, u(d)))
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(J+i(u(l1)>>5)&134217726)), 0, 2))))
	g = l1&63 + K
b:
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(G+g<<1)), 0, 2))))
	r = Q
e:
	e = r & 65535
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 30, 2))))
	if u(R) <= u(e) {
		k = q
		goto a
	}
	s = 0
	S = i(*H(p.Add(a, v(u(l0))+22)))
	if u(e) < u(S) {
		l = l1
		n = s
		c = e
		goto d
	}
	T = i(*H(p.Add(a, v(u(l0))+26)))
	if u(T&65535) <= u(e) {
		l = l1
		n = s
		c = e
		goto d
	}
	U = i(*H(p.Add(a, v(u(l0))+24)))
	b = l1 + i(u(e)>>3) - U
	if 65535 < u(b) {
		goto g
	}
	t = 1
	w = b
h:
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(w)
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = t
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if 65535 < u(b) {
		goto i
	}
	X = *I(p.Add(a, u(f)))
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(X+i(u(b)>>5)&134217726)), 0, 2))))
	j = b&63 + Y
c:
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(W+j<<1)), 0, 2))))
	l = b
	n = l2
	c = ad
d:
	x = i(*H(p.Add(a, v(u(l0))+10)))
	if u(c) < u(x) {
		k = n
		goto a
	}
	if c == x {
		goto j
	}
	ae = i(*H(p.Add(a, v(u(l0))+12)))
	if c != ae|1 {
		goto k
	}
j:
	o = l + -44032
	af = base.I32_div_s(o, i(588))
	ag = af + 4352
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(ag)
	y = 28
	z = base.I32_div_s(o, y)
	ah = base.I32_rem_s(z, i(21))
	ai = ah + 4449
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 2))) = h(ai)
	A = o - z*y
	if A != 0 {
		goto l
	}
	B = 2
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = B
	return l2
a:
	return k
f:
	if 1114111 < u(l1) {
		goto n
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if l1 < L {
		goto o
	}
	N = *I(p.Add(a, v(u(d))+12))
	g = N + -2
	goto b
n:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	g = P + -1
	goto b
o:
	O = Fn60021(m, d, l1)
	a = m.M
	g = O
	goto b
g:
	V = b&1023 | 56320
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 2))) = h(V)
	t = 2
	w = i(u(b)>>10) + -10304
	goto h
i:
	if 1114111 < u(b) {
		goto p
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if b < Z {
		goto q
	}
	aa = *I(p.Add(a, v(u(f))+12))
	j = aa + -2
	goto c
p:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	j = ac + -1
	goto c
q:
	ab = Fn60021(m, f, b)
	a = m.M
	j = ab
	goto c
k:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	C = i(*H(p.Add(a, v(u(l0))+26)))
	al = i(*H(p.Add(a, v(u(l0))+22)))
	if u(c) < u(C) {
		goto r
	}
	D = c - C + al
s:
	E = ak + D&65534
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = am & 31
	k = E + 2
	goto a
l:
	aj = A + 4519
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 2))) = h(aj)
	B = 3
	goto m
r:
	D = c
	goto s
}
func Fn59706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, c, aa, E, ab, n, F, G, ac, ad, ae, K, L, af, ag, ah i
	var N, O, ai, aj, ak, al, P, d, am, o, q, an, Q, f, ao, g i
	var r, ap, z, A, R, s, S, aq, U, e, ar, t, w, as, V, k i
	var at, l, x, au, C, D, W, y, X, av, aw i
	var Y, ax j
	Z = m.G0
	c = Z - 48
	m.G0 = c
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 1 <= aa {
		goto h
	}
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
	if E&17 != 0 {
		goto b
	}
	if l2 == l1 {
		goto b
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if E&2 != 0 {
		goto i
	}
	n = ab
j:
	if n != 0 {
		goto k
	}
b:
	*I(p.Add(a, u(l3))) = 1
h:
	Fn60339(m, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto l
	}
c:
	m.G0 = c + 48
	return l2
k:
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 2))))
	if F&1 != 0 {
		goto m
	}
	G = F & 30
n:
	*H(p.Add(a, v(u(l2))+4)) = h(G)
	Y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = Y
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 1))) = b(ac)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = Y
	*I(p.Add(a, v(u(c))+16)) = l2
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = ad
	ae = *I(p.Add(a, v(u(l1))+8))
	K = i(*T(p.Add(a, v(u(l1))+4)))
	if K < 0 {
		goto o
	}
	L = K >> 5
p:
	af = Fn59628(m, c+12, L, l3)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	if af == 0 {
		goto q
	}
	ah = *I(p.Add(a, v(u(l1))+8))
	N = i(*T(p.Add(a, v(u(l1))+4)))
	if N < 0 {
		goto r
	}
	O = N >> 5
s:
	ai = *I(p.Add(a, u(l0)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 72, 4)))
	m.T0[aj].(func(*base.Module, i, i, i, i, i))(m, l0, n, n+O<<1, c+12, l3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
q:
	U = *I(p.Add(a, v(u(c))+20))
	if U == 0 {
		goto c
	}
	e = *I(p.Add(a, v(u(c))+16))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	t = (ar - U) >> 1
	if t < -1 {
		goto e
	}
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 2))))
	if w&16 == 0 {
		goto e
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	V = w & 2
	if V != 0 {
		goto t
	}
	k = as
u:
	if t != -1 {
		goto v
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if V != 0 {
		goto w
	}
	l = at
x:
	if k < 1 {
		D = l
		goto f
	}
	x = l
y:
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 2))))
	if au == 0 {
		D = x
		goto f
	}
	C = x + 2
	if u(C) < u(l+k<<1) {
		x = C
		goto y
	}
	D = C
f:
	y = (D - l) >> 1
z:
	if 1023 < y {
		goto A
	}
	X = y<<5 | w&31
B:
	av = X & 65519
	*H(p.Add(a, v(u(e))+4)) = h(av)
e:
	goto c
i:
	n = l1 + 6
	goto j
m:
	G = 2
	goto n
d:
	al = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if P == 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(c))+16))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	o = (am - P) >> 1
	if o < -1 {
		goto a
	}
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))))
	if q&16 == 0 {
		goto a
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	Q = q & 2
	if Q != 0 {
		goto C
	}
	f = an
D:
	if o != -1 {
		goto E
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if Q != 0 {
		goto F
	}
	g = ao
G:
	if f < 1 {
		A = g
		goto g
	}
	r = g
H:
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))))
	if ap == 0 {
		A = r
		goto g
	}
	z = r + 2
	if u(z) < u(g+f<<1) {
		r = z
		goto H
	}
	A = z
g:
	s = (A - g) >> 1
I:
	if 1023 < s {
		goto J
	}
	S = s<<5 | q&31
K:
	aq = S & 65519
	*H(p.Add(a, v(u(d))+4)) = h(aq)
a:
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
l:
	return 0
o:
	L = ae
	goto p
r:
	O = ah
	goto s
C:
	f = 29
	goto D
E:
	if o < f {
		goto L
	}
	R = f
M:
	s = R
	goto I
F:
	g = d + 6
	goto G
L:
	R = o
	goto M
J:
	*I(p.Add(a, v(u(d))+8)) = s
	S = q | -32
	goto K
t:
	k = 29
	goto u
v:
	if t < k {
		goto N
	}
	W = k
O:
	y = W
	goto z
w:
	l = e + 6
	goto x
N:
	W = t
	goto O
A:
	*I(p.Add(a, v(u(e))+8)) = y
	X = w | -32
	goto B
}
func Fn59867(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, c, V, C, W, b, X, D, s, Y, t, d, k, E, g, Z i
	var l, w, aa, F, n, o, G, J, ab, ac, x, y, ad, q, z, K i
	var L, N, O, P, Q, f, ae, af, ag, ah, A, B, ai, R, r, aj i
	var S, ak, e, al, am i
	var an j
	_, _ = af, al
	U = m.G0
	c = U - 64
	m.G0 = c
	V = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))) = h(V)
	*I(p.Add(a, u(c))) = 11515044
	C = Fn60348(m, c, l1, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	b = Fn59788(m, C)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 2))))
	if D&1 == 0 {
		goto e
	}
	e = 0
a:
	al = Fn60353(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	m.G0 = c + 64
	return e
f:
	if f != 0 {
		e = 0
		goto a
	}
	ah = *I(p.Add(a, v(u(b))+8))
	A = i(*T(p.Add(a, v(u(c))+4)))
	if A < 0 {
		goto g
	}
	B = A >> 5
h:
	ai = *I(p.Add(a, v(u(l0))+80))
	R = i(*T(p.Add(a, v(u(l0))+76)))
	if R < 0 {
		goto i
	}
	r = R >> 5
j:
	if B == r {
		e = 1
		goto a
	}
	if u(B) <= u(r) {
		e = 0
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if A&2 != 0 {
		goto k
	}
	S = aj
l:
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(S+r<<1)), 0, 2))))
	e = base.B2i32(ak == 95)
	goto a
d:
	ae = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	af = Fn60353(m, C)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
c:
	return 0
e:
	s = 0
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	t = base.I32_extend16_s(D)
	if t < s {
		goto m
	}
	d = t >> 5
n:
	if d < 0 {
		e = s
		goto a
	}
	k = d >> 31 & d
	E = d - k
	if u(d) < u(E) {
		goto o
	}
	g = E
p:
	if g == 0 {
		e = s
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if t&2 != 0 {
		goto q
	}
	l = Z
r:
	w = 0
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	F = i(*T(p.Add(a, v(u(c))+4)))
	if F < w {
		goto s
	}
	n = F >> 5
t:
	o = -1
	if g == 0 {
		f = o
		goto b
	}
	if k < 0 {
		f = o
		goto b
	}
	if l == 0 {
		f = o
		goto b
	}
	G = i(*H(p.Add(a, v(u(b))+4)))
	if G&1 != 0 {
		f = o
		goto b
	}
	J = -1
	if J < g {
		goto u
	}
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+k<<1)), 0, 2))))
	if ab == 0 {
		f = J
		goto b
	}
u:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	x = base.I32_extend16_s(G)
	if x&2 != 0 {
		goto v
	}
	y = ac
w:
	ad = *I(p.Add(a, v(u(b))+8))
	if x < 0 {
		goto x
	}
	q = x >> 5
y:
	if w < q {
		goto z
	}
	z = q
A:
	K = q - z
	if n < K {
		goto B
	}
	L = K
C:
	if n < 0 {
		goto D
	}
	N = L
E:
	O = 1
	P = Fn60547(m, y+z<<1, N, l+k<<(uint(O)%32), g)
	a = m.M
	if P != 0 {
		goto F
	}
	Q = -1
G:
	f = Q
b:
	goto f
m:
	d = Y
	goto n
o:
	g = d
	goto p
q:
	l = l0 + 78
	goto r
s:
	n = aa
	goto t
v:
	y = b + 6
	goto w
x:
	q = ad
	goto y
z:
	z = w
	goto A
B:
	L = n
	goto C
D:
	N = 0
	goto E
F:
	Q = (P - y) >> (uint(O) % 32)
	goto G
g:
	B = ah
	goto h
i:
	r = ai
	goto j
k:
	S = b + 6
	goto l
}
func Fn60369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var q, B, r, s, d, k, f, C, e, a, t, D, w, x, j, E i
	var y, l, z, n, g, o, F, G, A, h, c i
	q = 0
	B = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = i(*H(p.Add(b, v(u(l0))+4)))
	s = base.I32_extend16_s(r)
	if s < q {
		goto d
	}
	d = s >> 5
e:
	if l1 < d {
		goto f
	}
	k = d
g:
	if l1 < 0 {
		goto h
	}
	f = k
i:
	C = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if r&2 != 0 {
		goto j
	}
	e = C
k:
	if l2 < 1 {
		goto l
	}
	a = f
	t = l2 + 1
m:
	if d <= a {
		goto n
	}
	D = i(*H(p.Add(b, base.MemoryEA(m, v(u(e+a<<1)), 0, 2))))
	x = D
o:
	j = a + 1
	if x&64512 != 55296 {
		goto b
	}
	if j == d {
		goto b
	}
	E = i(*H(p.Add(b, base.MemoryEA(m, v(u(e+j<<1)), 0, 2))))
	if E&64512 == 56320 {
		goto p
	}
	y = j
q:
	l = y
r:
	z = t + -1
	if 1 < z {
		a = l
		t = z
		goto m
	}
	c = l
a:
	return c
d:
	d = B
	goto e
f:
	k = l1
	goto g
h:
	f = q
	goto i
j:
	e = l0 + 6
	goto k
l:
	if l2 == 0 {
		c = f
		goto a
	}
	if f < 1 {
		c = f
		goto a
	}
	n = 0 - l2
	g = k
s:
	o = g + -1
	F = i(*H(p.Add(b, base.MemoryEA(m, v(u(e+o<<1)), 0, 2))))
	if F&64512 != 56320 {
		goto c
	}
	if u(g) < 2 {
		goto c
	}
	G = i(*H(p.Add(b, base.MemoryEA(m, v(u(e+-4+g<<1)), 0, 2))))
	if G&64512 == 55296 {
		goto t
	}
	A = o
u:
	h = A
v:
	if n < 2 {
		c = h
		goto a
	}
	if 0 < h {
		n = n + -1
		g = h
		goto s
	}
	c = h
	goto a
n:
	if -1 < d {
		c = a
		goto a
	}
	w = i(*H(p.Add(b, base.MemoryEA(m, v(u(e+a<<1)), 0, 2))))
	if w == 0 {
		c = a
		goto a
	}
	x = w
	goto o
b:
	l = j
	goto r
p:
	y = a + 2
	goto q
c:
	h = o
	goto v
t:
	A = g + -2
	goto u
}
func Fn60401(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, c, A, B, C, D, h, d, E, j, F, G, H, J, K, l i
	var e, L, N, O, P, n, Q, R, o, q, S, f, b, r, T, s i
	var t, U, V, W, w, g, x, X, y i
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < z {
		goto b
	}
	switch l0 + -17 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	Q = Fn60402(m, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	o = l0 + -12
	if 2 < u(o) {
		y = 1
		goto c
	}
	q = 2
	S = *I(p.Add(a, base.MemoryEA(m, v(u(o<<(uint(q)%32))), 11516956, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if f == 0 {
		y = q
		goto c
	}
	b = 0
	r = Fn60027(m, f, b, b, b, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if r < 0 {
		goto b
	}
	s = 0
	t = r
f:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	m.T0[V].(func(*base.Module, i, i))(m, U, s)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = t + 1
	g = 0
	x = Fn60027(m, f, w, g, g, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if -1 < x {
		s = w
		t = x
		goto f
	}
b:
	return
e:
	e = -72
g:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[55]))), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	m.T0[O].(func(*base.Module, i, i))(m, L, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = e + 4
	if n != 0 {
		e = n
		goto g
	}
	goto b
d:
	c = -40
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[56]))), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	m.T0[C].(func(*base.Module, i, i))(m, A, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = c + 4
	if h != 0 {
		c = h
		goto h
	}
	d = -52
i:
	E = *I(p.Add(a, u(l1)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[57]))), 0, 4)))
	F = *I(p.Add(a, v(u(l1))+4))
	m.T0[F].(func(*base.Module, i, i))(m, E, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, u(l1)))
	J = *I(p.Add(a, v(u(l1))+4))
	m.T0[J].(func(*base.Module, i, i))(m, H, j+1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = d + 4
	if l != 0 {
		d = l
		goto i
	}
	goto b
a:
	return
c:
	*I(p.Add(a, u(l2))) = y
	goto b
}
func Fn61257(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, c, D, e, r, E, F, s, d, t, k, w, x, l, G, n i
	var H, f, K, L, g, N, O, P, Q, R, S, h, T, U, y, V i
	var z, A, C, W, X i
	var o j
	_, _ = V, X
	q = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if D == q {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4)))
		if e == 0 {
		} else {
			r = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(e)), 644, 4))) = r
			*I(p.Add(a, v(u(e))+100)) = r
			E = *I(p.Add(a, v(u(l0))+8))
			F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 44, 4)))
			s = e + 4
			d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 4)))
			if s == d {
			} else {
				t = s
				for {
					k = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
					w = 0
					*I(p.Add(a, base.MemoryEA(m, v(u(k)), 644, 4))) = w
					*I(p.Add(a, v(u(k))+100)) = w
					x = k + 4
					if x != d {
						t = x
						continue
					}
					break
					break
				}
			}
			l = *I(p.Add(a, v(u(e))+8))
			if l != 0 {
				n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
				H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
				if H == 0 {
					f = n
				} else {
					*I(p.Add(a, u(l))) = n
					f = n
				}
			} else {
				G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
				f = G
			}
			if f == 0 {
			} else {
				K = *I(p.Add(a, v(u(l0))+532))
				L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = L
			}
			g = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 1024, 4)))
			N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
			if N != d {
			} else {
				O = *I(p.Add(a, v(u(l0))+532))
				P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
				*I(p.Add(a, v(u(g))+12)) = P
			}
			Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
			if Q != d {
			} else {
				R = *I(p.Add(a, v(u(l0))+532))
				S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
				*I(p.Add(a, v(u(g))+16)) = S
			}
			h = 0
			*I(p.Add(a, u(d))) = h
			*I(p.Add(a, v(u(l0))+536)) = h
			T = *I(p.Add(a, v(u(l0))+532))
			*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = h
			*I(p.Add(a, v(u(l0))+532)) = h
		}
		U = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 1))))
		if U != 1 {
		} else {
			y = c + 116
			V = Fn9546(m, y)
			a = m.M
			z = *I(p.Add(a, v(u(c))+48))
			if z == 0 {
			} else {
				A = 0
				*B(p.Add(a, v(u(c))+64)) = b(A)
				C = z << 4
				if C == A {
				} else {
					W = *I(p.Add(a, u(c)))
					base.MemoryFill(m, W, i(0), C)
				}
			}
			o = 0
			*J(p.Add(a, v(u(c))+16)) = o
			*I(p.Add(a, v(u(c))+52)) = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = o
			*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = o
			X = Fn9550(m, y)
			a = m.M
		}
	}
	return q
}
func Fn61597(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, h, j, k, l, b, r, s, t, w, x, y, z, A, n, o i
	var c, C, D, E, F, G, H, J, K, d, L, N, O, e, P, Q i
	var R, f, S, T, V, g, W, X, Y i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = r, s, t, w, x, y, C, D, E, F, G, H, L, N, O, P
	_, _, _, _, _, _, _, _ = Q, R, S, T, V, W, X, Y
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if q != 1 {
	} else {
		h = 1
		j = 0
		base.AtomicStore32_8(m, l1, j, h)
		base.AtomicStore32_8(m, l2, j, h)
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		l = *I(p.Add(a, v(u(l0))+4))
		if u(k) < u(l) {
			b = k
		} else {
			b = l
		}
		if b == 0 {
		} else {
			r = 4
			s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(b)))
			t = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(4), 4))), base.Ui32(b)))
			w = 8
			x = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(8), 4))), base.Ui32(b)))
			y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(8), 4))), base.Ui32(b)))
			z = *I(p.Add(a, v(u(l0))+4))
			*I(p.Add(a, v(u(l0))+4)) = z - b
			A = *I(p.Add(a, v(u(l0))+8))
			*I(p.Add(a, v(u(l0))+8)) = A - b
		}
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		o = *I(p.Add(a, v(u(l0))+12))
		if u(n) < u(o) {
			c = n
		} else {
			c = o
		}
		if c == 0 {
		} else {
			C = 12
			D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(12), 4))), base.Ui32(c)))
			E = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(12), 4))), base.Ui32(c)))
			F = 16
			G = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(16), 4))), base.Ui32(c)))
			H = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(16), 4))), base.Ui32(c)))
			J = *I(p.Add(a, v(u(l0))+12))
			*I(p.Add(a, v(u(l0))+12)) = J - c
			K = *I(p.Add(a, v(u(l0))+16))
			*I(p.Add(a, v(u(l0))+16)) = K - c
		}
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		if d == 0 {
		} else {
			L = 20
			N = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(20), 4))), base.Ui32(d)))
			O = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(20), 4))), base.Ui32(d)))
			*I(p.Add(a, v(u(l0))+20)) = 0
		}
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
		if e == 0 {
		} else {
			P = 24
			Q = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(24), 4))), base.Ui32(e)))
			R = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(24), 4))), base.Ui32(e)))
			*I(p.Add(a, v(u(l0))+24)) = 0
		}
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		if f == 0 {
		} else {
			S = 28
			T = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(28), 4))), base.Ui32(f)))
			V = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(28), 4))), base.Ui32(f)))
			*I(p.Add(a, v(u(l0))+28)) = 0
		}
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
		if g == 0 {
		} else {
			W = 32
			X = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(32), 4))), base.Ui32(g)))
			Y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(32), 4))), base.Ui32(g)))
			*I(p.Add(a, v(u(l0))+32)) = 0
		}
	}
	return
}
func Fn61598(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var o, g, h, j, k, a, q, r, s, t, v, w, x, y, l, n i
	var b, z, A, B, C, D, E, F, G, c, H, I, J, K, d, L i
	var N, O, P, e, Q, R, S, T, f, V, W, X, Y i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = q, r, s, t, v, w, x, y, z, A, B, C, D, E, F, G
	_, _, _, _, _, _, _, _, _, _, _, _ = H, I, J, L, N, O, Q, R, S, V, W, X
	o = base.AtomicLoad32_8u(m, l0, i(0))
	if o != 1 {
	} else {
		g = 1
		h = 0
		base.AtomicStore32_8(m, l1, h, g)
		base.AtomicStore32_8(m, l2, h, g)
		j = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(4), 4)))))
		k = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(8), 4)))))
		if u(k) < u(j) {
			a = k
		} else {
			a = j
		}
		if a == 0 {
		} else {
			q = 4
			r = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(a)))
			s = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l2, i(4), 4))), base.Ui32(a)))
			t = 8
			v = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(8), 4))), base.Ui32(a)))
			w = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l2, i(8), 4))), base.Ui32(a)))
			x = i(base.AtomicRmwSubU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(a)))
			y = i(base.AtomicRmwSubU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(8), 4))), base.Ui32(a)))
		}
		l = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(12), 4)))))
		n = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(16), 4)))))
		if u(n) < u(l) {
			b = n
		} else {
			b = l
		}
		if b == 0 {
		} else {
			z = 12
			A = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(12), 4))), base.Ui32(b)))
			B = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l2, i(12), 4))), base.Ui32(b)))
			C = 16
			D = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(16), 4))), base.Ui32(b)))
			E = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l2, i(16), 4))), base.Ui32(b)))
			F = i(base.AtomicRmwSubU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(12), 4))), base.Ui32(b)))
			G = i(base.AtomicRmwSubU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(16), 4))), base.Ui32(b)))
		}
		c = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(20), 4)))))
		if c == 0 {
		} else {
			H = 20
			I = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(20), 4))), base.Ui32(c)))
			J = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l2, i(20), 4))), base.Ui32(c)))
			K = 0
			atomic.StoreUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(20), 4))), u(K))
		}
		d = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(24), 4)))))
		if d == 0 {
		} else {
			L = 24
			N = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(24), 4))), base.Ui32(d)))
			O = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l2, i(24), 4))), base.Ui32(d)))
			P = 0
			atomic.StoreUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(24), 4))), u(P))
		}
		e = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(28), 4)))))
		if e == 0 {
		} else {
			Q = 28
			R = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(28), 4))), base.Ui32(e)))
			S = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l2, i(28), 4))), base.Ui32(e)))
			T = 0
			atomic.StoreUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(28), 4))), u(T))
		}
		f = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(32), 4)))))
		if f == 0 {
		} else {
			V = 32
			W = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(32), 4))), base.Ui32(f)))
			X = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l2, i(32), 4))), base.Ui32(f)))
			Y = 0
			atomic.StoreUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(32), 4))), u(Y))
		}
	}
	return
}
func Fn61869(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, r, s, t, w, f, x, g, y, d, z, A, B, C, h j
	var D, k, E, F, G, H, I, K, l, b j
	var n, o, q i
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	c = *J(p.Add(a, u(l0)))
	if e == 0-c {
	} else {
		if c == 0 {
			d = e
		} else {
			r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			*J(p.Add(a, u(l1))) = r + c
			s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
			t = *J(p.Add(a, v(u(l0))+8))
			*J(p.Add(a, v(u(l1))+8)) = s + t
			w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
			f = *J(p.Add(a, v(u(l0))+16))
			if v(w) <= v(f) {
			} else {
				*J(p.Add(a, v(u(l1))+16)) = f
			}
			x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
			g = *J(p.Add(a, v(u(l0))+24))
			if v(g) <= v(x) {
			} else {
				*J(p.Add(a, v(u(l1))+24)) = g
			}
			y = *J(p.Add(a, v(u(l0))+32))
			d = y
		}
		if d == 0 {
		} else {
			z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
			*J(p.Add(a, v(u(l1))+32)) = z + d
			A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
			B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
			*J(p.Add(a, v(u(l1))+40)) = A + B
			C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
			h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
			if v(C) <= v(h) {
			} else {
				*J(p.Add(a, v(u(l1))+48)) = h
			}
			D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
			k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
			if v(k) <= v(D) {
			} else {
				*J(p.Add(a, v(u(l1))+56)) = k
			}
		}
		E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
		n = l0 + 64
		F = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
		*J(p.Add(a, v(u(l1))+64)) = E + F
		G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
		o = l0 + 72
		H = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
		*J(p.Add(a, v(u(l1))+72)) = G + H
		I = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8)))
		q = l0 + 80
		K = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
		*J(p.Add(a, v(u(l1))+80)) = I + K
		l = -1
		*J(p.Add(a, v(u(l0))+16)) = l
		b = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = b
		*J(p.Add(a, u(l0))) = b
		*J(p.Add(a, v(u(l0))+24)) = b
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = b
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = b
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = b
		*J(p.Add(a, u(n))) = b
		*J(p.Add(a, u(o))) = b
		*J(p.Add(a, u(q))) = b
		*J(p.Add(a, v(u(l0))+48)) = l
	}
	return
}
func Fn61898(m *base.Module, l0 int32) {
	a := m.M
	var b, h, F, j, l, c, n, o, q, r, d, s, G, t, w, e i
	var x, H, y, z, f, A, B, C, D, g, E i
	b = 408
	for {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+b+208)), 0, 4))) = 0
		h = b + 136
		if u(h) < 1224 {
			b = h
			continue
		}
		break
		break
	}
	F = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18695448, 4)))
	if j == F {
	} else {
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1368, 4)))
		c = l
		for {
			*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
			n = c + 136
			if u(n) < u(l+j*136) {
				c = n
				continue
			}
			break
			break
		}
	}
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3320, 4))) = o
	q = *I(p.Add(a, k[58]))
	if q == o {
	} else {
		r = *I(p.Add(a, v(u(l0))+1380))
		d = r
		for {
			*I(p.Add(a, base.MemoryEA(m, v(u(d+72)), 0, 4))) = 0
			s = d + 96
			if u(s) < u(r+q*96) {
				d = s
				continue
			}
			break
			break
		}
	}
	G = 0
	t = *I(p.Add(a, k[59]))
	if t == G {
	} else {
		w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3348, 4)))
		e = w
		for {
			*I(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 4))) = 0
			x = e + 1456
			if u(x) < u(w+t*1456) {
				e = x
				continue
			}
			break
			break
		}
	}
	H = 0
	y = *I(p.Add(a, k[60]))
	if y == H {
	} else {
		z = *I(p.Add(a, v(u(l0))+1392))
		f = z
		for {
			*I(p.Add(a, base.MemoryEA(m, v(u(f+72)), 0, 4))) = 0
			A = f + 1456
			if u(A) < u(z+y*1456) {
				f = A
				continue
			}
			break
			break
		}
	}
	B = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3424, 4))) = B
	C = *I(p.Add(a, k[61]))
	if C == B {
	} else {
		D = *I(p.Add(a, v(u(l0))+1404))
		g = D
		for {
			*I(p.Add(a, base.MemoryEA(m, v(u(g+72)), 0, 4))) = 0
			E = g + 400
			if u(E) < u(D+C*400) {
				g = E
				continue
			}
			break
			break
		}
	}
	return
}
func Fn63377(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, k j
	var l, n, o, q, r, s, t, w, x, y, z, A, B, C, D, E i
	var F, G, H, J, K, L, N, O, P, Q, R, S, T, V, W, X i
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj i
	_, _, _, _, _, _, _, _, _, _ = o, t, z, D, H, P, T, Y, ae, ai
	switch l1 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 7:
		goto i
	case 8:
		goto j
	case 9:
		goto k
	default:
	}
l:
	return
k:
	k = j(*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 32, 4)))
	ai = m.T0[ah].(func(*base.Module, i, j, i) i)(m, l2, k, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto l
j:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 32, 4)))
	ae = m.T0[ad].(func(*base.Module, i, j, i) i)(m, l2, base.I64_extend_i32_s(aa-ab), 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return
i:
	h = j(*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 32, 4)))
	Y = m.T0[X].(func(*base.Module, i, j, i) i)(m, l2, h, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return
h:
	g = j(*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 32, 4)))
	T = m.T0[S].(func(*base.Module, i, j, i) i)(m, l2, g, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return
g:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 32, 4)))
	P = m.T0[O].(func(*base.Module, i, j, i) i)(m, l2, base.I64_extend_i32_s(K-L), 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
f:
	f = j(*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 32, 4)))
	H = m.T0[G].(func(*base.Module, i, j, i) i)(m, l2, f, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
e:
	e = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 32, 4)))
	D = m.T0[C].(func(*base.Module, i, j, i) i)(m, l2, e, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
d:
	d = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	z = m.T0[y].(func(*base.Module, i, j, i) i)(m, l2, d, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
c:
	c = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	t = m.T0[s].(func(*base.Module, i, j, i) i)(m, l2, c, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
b:
	b = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	o = m.T0[n].(func(*base.Module, i, j, i) i)(m, l2, b, 1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
a:
	return
}
func Fn63761(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, z, A, d, C, D, q, h, r, E, s, l, n, t, F i
	var G, f, o, e, H, K, L, w, x i
	var g j
	y = m.G0
	c = y - 5840
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if z == 0 {
		goto c
	}
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5812, 1))) = b(A)
	g = 0
	*J(p.Add(a, v(u(c))+v(k[62]))) = g
	d = 0
	*I(p.Add(a, v(u(c))+v(k[63]))) = d
	*I(p.Add(a, v(u(c))+v(k[64]))) = d
	*I(p.Add(a, v(u(c))+v(k[65]))) = d
	*J(p.Add(a, v(u(c))+v(k[66]))) = g
	*I(p.Add(a, v(u(c))+v(k[67]))) = d
	*J(p.Add(a, v(u(c))+v(k[68]))) = g
	*I(p.Add(a, v(u(c))+3932)) = d
	*I(p.Add(a, v(u(c))+3412)) = d
	*I(p.Add(a, v(u(c))+2896)) = d
	*I(p.Add(a, v(u(c))+2380)) = d
	*I(p.Add(a, v(u(c))+1864)) = d
	*I(p.Add(a, v(u(c))+1348)) = d
	*I(p.Add(a, v(u(c))+824)) = d
	*I(p.Add(a, v(u(c))+564)) = d
	*J(p.Add(a, v(u(c))+460)) = g
	*I(p.Add(a, v(u(c))+200)) = d
	C = Fn9646(m, c+5816, 9359917)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 5828, 8))) = 8589934594
	q = l1 + 1516
	h = Fn9478(m, q)
	a = m.M
	*I(p.Add(a, v(u(c))+200)) = h
	if h == 0 {
		goto e
	}
	base.MemoryCopy(m, c+8, q, h)
e:
	r = c + 8
	E = *I(p.Add(a, v(u(c))+200))
	s = l0 + 49
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 4)))
	n = i(*B(p.Add(a, v(u(l0))+48)))
	t = *I(p.Add(a, v(u(l0))+44))
	if t != 0 {
		goto f
	}
	if n != 0 {
		o = 0 & n
		goto b
	}
	if l == E {
		goto g
	}
	e = 0
a:
	H = i(*S(p.Add(a, v(u(c))+v(k[69]))))
	if -1 < H {
		goto h
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	L = *I(p.Add(a, v(u(c))+v(k[70])))
	Fn9018(m, K, L&2147483647)
	a = m.M
h:
	w = 0
	if e == w {
		x = w
		goto i
	}
c:
	x = 1
i:
	m.G0 = c + 5840
	return x
d:
	return 0
b:
	e = o
	goto a
f:
	if n == 0 {
		goto j
	}
	f = 1
k:
	switch t + -1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	default:
		o = 0
		goto b
	}
g:
	F = Fn9479(m, r, s, l)
	a = m.M
	e = base.B2i32(F == 0)
	goto a
j:
	G = Fn9479(m, r, s, l)
	a = m.M
	f = G
	goto k
n:
	o = base.B2i32(0 < f)
	goto b
o:
	e = i(u(f) >> 31)
	goto a
m:
	e = base.B2i32(f < 1)
	goto a
l:
	e = base.B2i32(-1 < f)
	goto a
}
func Fn64318(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, t, w, e, f, l, x, y, b, z, A, B, n, C, c, D i
	var o, E, g, q, r, F, s, G, h, H, K, L, N i
	var O j
	_ = D
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8072, 4)))
	*I(p.Add(a, v(u(l0))+v(k[71]))) = d
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8076, 4)))
	*I(p.Add(a, v(u(l0))+v(k[72]))) = t
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if u(w) <= u(d) {
		goto b
	}
	e = d
c:
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(e)>>6)&67108860, i(18574988), 4)))))
	if f == 0 {
		goto b
	}
	l = e & 255
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	if u(x) <= u(l) {
		goto b
	}
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	b = y + l*3904
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(464), 4)))))
	if z&3 != 2 {
		goto a
	}
	A = Fn64319(m, l0, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	if A != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+v(k[72])))
	C = *I(p.Add(a, v(u(l0))+52))
	c = *I(p.Add(a, v(u(l0))+44))
	D = base.B2i32(c < 0)
	if c < 0 {
		goto e
	}
	o = c
f:
	if u(o) <= u(n) {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+48))
	if c < 0 {
		goto g
	}
	g = l0 + 48
h:
	if g == 0 {
		goto a
	}
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(464), 4)))))
	r = g + n*80
	*I(p.Add(a, v(u(l0))+v(k[73]))) = r
	O = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 504, 8)))
	*J(p.Add(a, v(u(l0))+v(k[74]))) = O
	*I(p.Add(a, v(u(l0))+v(k[75]))) = r + 72
	if q&3 != 2 {
		goto a
	}
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(464), 4)))))
	if q == F {
		goto i
	}
a:
	s = 0
	*I(p.Add(a, v(u(l0))+v(k[72]))) = s
	G = *I(p.Add(a, v(u(l0))+v(k[71])))
	h = G + 1
	*I(p.Add(a, v(u(l0))+v(k[71]))) = h
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(18574848), 4)))))
	if !(u(H) <= u(h)) {
		e = h
		goto c
	}
b:
	*I(p.Add(a, v(u(l0))+v(k[72]))) = 0
	N = *I(p.Add(a, v(u(l0))+v(k[71])))
	*I(p.Add(a, v(u(l0))+v(k[71]))) = N + 1
	return 137
i:
	K = *I(p.Add(a, v(u(l0))+v(k[71])))
	*I(p.Add(a, v(u(l0))+v(k[76]))) = K
	L = *I(p.Add(a, v(u(l0))+v(k[72])))
	*I(p.Add(a, v(u(l0))+v(k[77]))) = L + 1
	return 0
d:
	return 0
e:
	o = C
	goto f
g:
	g = E
	goto h
}
func Fn64451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, J, t, w, k, h, K, c, L, l, N, O, P, x, n, y i
	var z, A, C, Q, o, R, S, T, U, f, D, V, g, W, X, Y i
	var Z, aa, ab, d, e, ac, E, ad, ae, q, j, r, af, F, G i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 124, 4)))
	t = *I(p.Add(a, v(u(s))+120))
	w = l2 + l1*24
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 2))))
	if u((J-t)>>4) <= u(k) {
		goto e
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	K = i(*B(p.Add(a, v(u(l3))+4)))
	if K != 1 {
		goto f
	}
	c = t + k<<4
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if L != 1 {
		goto g
	}
	l = 0
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+N)), 0, 1))))
	P = i(*B(p.Add(a, v(u(c))+2)))
	x = O & P & 255
	n = base.B2i32(x != l)
	y = i(*B(p.Add(a, v(u(c))+3)))
	if y == l {
		C = n
		goto c
	}
	if x != 0 {
		d = l
		e = n
		goto a
	}
	f = n
	D = y
h:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	g = h + V
	switch D + -1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
	}
	Fn52199(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = q
	af = r & 1
	*B(p.Add(a, u(l0))) = b(af)
	F = *I(p.Add(a, base.MemoryEA(m, v(u(w+12)), 4, 4)))
	if u(F) < u(j) {
		goto m
	}
	G = j
n:
	*I(p.Add(a, v(u(l0))+4)) = G
	return
a:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	E = h + ac
	ad = i(*B(p.Add(a, v(u(c))+1)))
	if ad != 1 {
		q = E
		j = d
		r = e
		goto b
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	q = ae
	j = d
	r = e
	goto b
e:
	Fn64454(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	o = h + k*12
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 1))))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	T = *I(p.Add(a, v(u(o))+8))
	q = S
	j = T
	r = R
	goto b
c:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = Q
	e = C
	goto a
g:
	z = 0
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	if A != 0 {
		f = z
		D = A
		goto h
	}
	C = z
	goto c
d:
	return
i:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	d = ab
	e = f
	goto a
l:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	d = Z
	e = f
	goto a
k:
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	d = X | Y<<16
	e = f
	goto a
j:
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	d = W
	e = f
	goto a
m:
	G = F
	goto n
}
func Fn66239(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, c, s, k, d, e, t, w, f, x, l, y, n, z, A i
	var B, C, g, D, E, h, F, o, G, q, H, K, L, N, O, P i
	var Q, R, T i
	var U, V, W j
	_, _, _, _, _ = x, B, F, L, Q
	r = m.G0
	b = r - 64
	m.G0 = b
	if l1 < 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if k < 0 {
		goto d
	}
	d = k
e:
	if u(l1) <= u(d) {
		goto f
	}
	e = Fn66326(m, base.I64_extend_i32_u(l1), base.I64_extend_i32_u(d), 1468613)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	x = base.B2i32(f < 0)
	if f < 0 {
		goto g
	}
	l = f
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = l
	y = *I(p.Add(a, u(e)))
	if f < 0 {
		goto i
	}
	n = e
j:
	*I(p.Add(a, v(u(b))+32)) = n
	U = *J(p.Add(a, v(u(b))+32))
	*J(p.Add(a, v(u(b))+24)) = U
	z = Fn66344(m, b+56, 514314, 175, b+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn66345(m, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn7968(m, c, d-l1, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.G0 = b + 64
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 15
	*I(p.Add(a, v(u(b))+40)) = 878726
	W = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+16)) = W
	O = Fn66344(m, b+56, 514314, 174, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn66345(m, O)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = Fn66324(m, base.I64_extend_i32_s(l1), 0, 1084803)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	F = base.B2i32(h < 0)
	if h < 0 {
		goto k
	}
	o = h
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = o
	G = *I(p.Add(a, u(g)))
	if h < 0 {
		goto m
	}
	q = g
n:
	*I(p.Add(a, v(u(b))+48)) = q
	V = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(b))+8)) = V
	H = Fn66344(m, b+56, 514314, 173, b+8)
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
d:
	d = s
	goto e
a:
	return
g:
	l = w
	goto h
i:
	n = y
	goto j
k:
	o = E
	goto l
m:
	q = G
	goto n
}
func Fn66423(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, F, d, G, r, s, ae, k, H, t, w, K, L, f, l, x j
	var y, N, O, af, P, Q, ag, ah j
	var ai, c, z, R, g, S, A, e, h, T, V, aj, W, n, X, C i
	var o, Y, q, Z, aa, ab, ac, ak, D, al, am, ad, an i
	E = 0
	ai = m.G0
	c = ai - 96
	m.G0 = c
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	z = 32
	R = c + z
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	A = base.I32_div_s(S, z)
	e = S - A<<5
	h = z - e
	if h&64 == 0 {
		if h == 0 {
			r = d
			s = E
		} else {
			G = base.I64_extend_i32_u(h)
			r = d << (uint(G) % 64)
			s = j(v(d)>>(uint(base.I64_extend_i32_u(64-h))%64)) | E<<(uint(G)%64)
		}
	} else {
		r = 0
		s = d << (uint(base.I64_extend_i32_u(h+-64)) % 64)
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8))) = s
	T = base.I32_wrap_i64(F)
	V = T + A<<2
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = aj
	ae = j(v(F) >> 32)
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = u(ae)
	*I(p.Add(a, v(u(c))+64)) = T
	*I(p.Add(a, v(u(c))+60)) = A + 1
	W = c + 16
	k = *J(p.Add(a, v(u(g))+24))
	if e&64 == 0 {
		if e == 0 {
			t = d
			w = k
		} else {
			H = base.I64_extend_i32_u(e)
			t = k<<(uint(base.I64_extend_i32_u(64-e))%64) | j(v(d)>>(uint(H)%64))
			w = j(v(k) >> (uint(H) % 64))
		}
	} else {
		t = j(v(k) >> (uint(base.I64_extend_i32_u(e+-64)) % 64))
		w = 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8))) = w
	K = *J(p.Add(a, v(u(c))+16))
	L = *J(p.Add(a, v(u(c))+24))
	if K|L == 0 {
	} else {
		n = V + -4
		f = L
		l = K
		for {
			*U(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = u(l)
			x = 32
			y = j(v(l)>>(uint(x)%64)) | f<<(uint(x)%64)
			X = n + -4
			N = j(v(f) >> (uint(x) % 64))
			if 4294967295 < v(f) {
				n = X
				f = N
				l = y
				continue
			}
			if y != 0 {
				n = X
				f = N
				l = y
				continue
			}
			break
			break
		}
	}
	C = c + 56
	o = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if o != 0 {
		Y = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
		q = o<<2 + Y + -4
		O = 0
		Z = o
		for {
			af = j(*U(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))))
			P = af*10 + O
			*U(p.Add(a, u(q))) = u(P)
			Q = j(v(P) >> 32)
			aa = Z + -1
			if aa != 0 {
				q = q + -4
				O = Q
				Z = aa
				continue
			}
			break
			break
		}
		ab = base.I32_wrap_i64(Q)
		ac = o + -1
		ak = *I(p.Add(a, base.MemoryEA(m, v(u(Y+ac<<2)), 0, 4)))
		if ak != 0 {
			D = ab
		} else {
			*I(p.Add(a, v(u(C))+4)) = ac
			D = ab
		}
	} else {
		D = 0
	}
	al = base.I32_extend8_s(D)
	*B(p.Add(a, v(u(c))+56)) = b(al)
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = ag
	ah = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = ah
	am = *I(p.Add(a, v(u(g))+4))
	ad = *I(p.Add(a, u(g)))
	*I(p.Add(a, v(u(c))+12)) = ad
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = ad
	m.T0[am].(func(*base.Module, i, i))(m, c+12, c+72)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		return
	}
	m.G0 = c + 96
	return
}
